package agents

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/comments/postgres"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/sandbox/agent"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/verify"
	"github.com/google/uuid"
)

// HostedDelivery only offers fresh runs. There is no bridge to local sessions.
type HostedDelivery struct {
	Server  context.Context
	Prepare func(context.Context, comments.Comment, api.Prompt, []api.ToolDefinition, string) (*agent.Runner, promptrun.Input, error)
}

func (h HostedDelivery) Bind(service *comments.Service) comments.Delivery {
	return hosted{HostedDelivery: h, delivery: delivery{service: service, exclusive: true}}
}

type hosted struct {
	HostedDelivery
	delivery
}

func (h hosted) Sessions(context.Context, comments.SessionQuery) ([]comments.AgentSession, error) {
	return nil, comments.ErrUnsupported
}
func (h hosted) StartSession(context.Context, comments.StartSessionRequest) (comments.AgentSession, error) {
	return comments.AgentSession{}, comments.ErrUnsupported
}

// Admit leaves a busy thread to the reservation send makes, which conflicts.
func (h hosted) Admit(context.Context, []comments.Comment, comments.DeliverTarget) error { return nil }

// Settle has nothing to do: FinishHostedRun records how every sandbox run ends.
func (h hosted) Settle(context.Context, string) error { return nil }

func (h hosted) Mentionables(context.Context, comments.MentionQuery) ([]comments.Mentionable, error) {
	target := comments.DeliverTarget{Kind: "run", Prompt: verify.DefaultCommentAgentPrompt, Fresh: true}
	return []comments.Mentionable{{Name: comments.MentionAgent, ID: comments.MentionAgent, Kind: "agent", Route: comments.Route{Source: "mention:agent", Target: target}}}, nil
}

// Decode only the model selector, never a client-provided prompt, tools or permissions.
func hostedModel(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "", nil
	}
	var options struct {
		Spec struct {
			Model string `json:"model"`
		} `json:"spec"`
	}
	if err := decodeStrict(raw, &options); err != nil || options.Spec.Model == "" {
		return "", fmt.Errorf("%w: hosted comments only accept runOptions.spec.model", comments.ErrInvalid)
	}
	return options.Spec.Model, nil
}

func (h hosted) NormalizeTarget(t comments.DeliverTarget) (comments.DeliverTarget, error) {
	if t.Kind != "run" || t.Prompt != verify.DefaultCommentAgentPrompt || t.SessionID != "" || t.GroupKey != "" || t.Edits != "" || t.Takeover {
		return t, fmt.Errorf("%w: hosted comments only support a fresh, read-only editor-comments run", comments.ErrInvalid)
	}
	if _, err := hostedModel(t.RunOptions); err != nil {
		return t, err
	}
	t.Fresh = true
	return t, nil
}

// Only in-process claim and tool calls carry this marker. In particular a
// request header naming an agent cannot impersonate a hosted assignee.
type hostedClaimKey struct{}
type hostedClaim struct {
	thread string
	actor  comments.Actor
}

func HostedActor(ctx context.Context) (comments.Actor, bool) {
	claim, ok := ctx.Value(hostedClaimKey{}).(hostedClaim)
	return claim.actor, ok
}

func (h hosted) prepare(ctx context.Context, c comments.Comment, actor comments.Actor, target comments.DeliverTarget) (*agent.Runner, promptrun.Input, error) {
	if c.WorkflowID != comments.HumanReview().ID || c.Phase != comments.Active {
		return nil, promptrun.Input{}, comments.ErrInvalid
	}
	model, err := hostedModel(target.RunOptions)
	if err != nil {
		return nil, promptrun.Input{}, err
	}
	message, err := sessionMessage([]comments.Comment{c}, messageOptions{})
	if err != nil {
		return nil, promptrun.Input{}, err
	}
	prompt := api.Prompt{User: message, System: fmt.Sprintf(`Answer the assigned thread using the repository's default branch. The checkout is read-only. Use comment ID %s for all thread tools. Post your findings with reply_to_thread. Only use resolve_thread after answering the request fully; a person reviews the resolution. If code changes are needed, describe them in your reply and leave the thread open.`, c.ID)}
	tools := threadTools(h.service, []comments.Comment{c}, actor, comments.EditsDirect)
	for i, tool := range tools {
		if tool.Name == "list_threads" {
			tools[i].Handler = func(ctx context.Context, _ map[string]any) (any, error) {
				thread, err := h.service.Get(ctx, c.ID)
				if err != nil {
					return nil, err
				}
				return []comments.Comment{thread}, nil
			}
		}
	}
	return h.Prepare(ctx, c, prompt, tools, model)
}

func hostedSpecHash(runner *agent.Runner, in promptrun.Input) (string, error) {
	data, err := json.Marshal([]any{runner.SHA, in.Resolved.Spec, in.Config.Model})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(data)), nil
}

func (h hosted) Preview(ctx context.Context, c comments.Comment, target comments.DeliverTarget) (json.RawMessage, error) {
	runner, in, err := h.prepare(ctx, c, previewAgent, target)
	if err != nil {
		return nil, err
	}
	hash, err := hostedSpecHash(runner, in)
	if err != nil {
		return nil, err
	}
	preview := RunPreview{Resolution: in.Resolved, Model: modelkeys.DisplayName(in.Config.Model.Name), Mode: string(in.Config.Model.Mode), SpecHash: hash}
	for _, tool := range in.Config.Tools {
		preview.Tools = append(preview.Tools, PreviewTool{Name: tool.Name, Description: tool.Description, Source: "thread"})
	}
	return json.Marshal(preview)
}

func (h hosted) Execute(ctx context.Context, op comments.Operation) (json.RawMessage, error) {
	return h.execute(ctx, op, h.send)
}

func (h hosted) send(admitted delivery, ctx context.Context, threads []comments.Comment, target comments.DeliverOperation) (AgentRun, error) {
	h.delivery = admitted
	if len(threads) != 1 || target.Edits != comments.EditsDirect {
		return AgentRun{}, comments.ErrInvalid
	}
	c := threads[0]
	actor := comments.Actor{Kind: "agent", ID: "gavel:" + uuid.NewString(), Label: "Gavel agent"}
	runner, in, err := h.prepare(ctx, c, actor, target.DeliverTarget)
	if err != nil {
		return AgentRun{}, err
	}
	if !target.Routed || target.SpecHash != "" {
		hash, err := hostedSpecHash(runner, in)
		if err != nil {
			return AgentRun{}, err
		}
		if target.SpecHash != hash {
			return AgentRun{}, fmt.Errorf("%w: preview the current sandbox settings again before starting", comments.ErrConflict)
		}
	}
	run := h.stamp(AgentRun{ActorID: actor.ID, RequestedAt: time.Now().UTC(), State: "queued", SessionID: in.Record.Placement.AdmittedSessionID().String(), Target: AgentRunTarget{Label: "Sandbox · " + modelkeys.DisplayName(in.Config.Model.Name)}})
	// Make the reservation visible only once its session can be stopped.
	in.Record.Metadata["agentId"] = actor.ID
	in.Record.Link = func(ctx context.Context, tx *captaindb.DB, _ *captaindb.PromptRun) error {
		store, err := postgres.New(tx.Gorm())
		if err != nil {
			return err
		}
		d := h.delivery
		d.service = h.service.WithStore(store)
		if _, err := d.setAgentRun(ctx, runUpdate{Thread: c.ID, Run: run}); err != nil {
			return err
		}
		_, err = claimForAgent(ctx, d.service, c.ID, actor)
		return err
	}
	scope, err := tenant.FromContext(ctx)
	if err != nil {
		return AgentRun{}, err
	}
	user := tenant.WithScope(h.Server, scope)
	server := context.WithValue(user, hostedClaimKey{}, hostedClaim{thread: c.ID, actor: actor})
	_, err = agent.Start(ctx, server, in, func(runCtx context.Context, input promptrun.Input) (promptrun.Result, error) {
		input.Record.Link = nil
		var replyError string
		input.Record.Outcome = func(result promptrun.Result, runErr error, stopped bool) (promptrun.Outcome, error) {
			out, err := promptrun.DefaultOutcome(result, runErr, stopped)
			if err != nil || stopped || runErr != nil {
				return out, err
			}
			read, cancel := context.WithTimeout(user, 10*time.Second)
			defer cancel()
			if thread, err := h.service.Get(read, c.ID); err != nil {
				replyError = "Could not verify the agent's reply."
			} else if !hasReply(thread, actor) {
				replyError = "The agent finished without posting a reply."
			} else {
				return out, nil
			}
			out.State, out.Error = captaindb.PromptRunStateFailed, replyError
			return out, errors.New(replyError)
		}
		var running atomic.Bool
		sandbox.WatchStart(&input, func() {
			running.Store(true)
			started := run
			started.State = "sent"
			write, cancel := context.WithTimeout(user, 10*time.Second)
			defer cancel()
			if _, err := h.setAgentRun(write, runUpdate{Thread: c.ID, Run: started}); err != nil {
				logger.Errorf("record comment start %s: %v", input.Record.PromptRunID, err)
			}
		})
		result, err := runner.Execute(runCtx, agent.Task{ID: input.Record.PromptRunID, Input: input, Spec: sandbox.RunSpec{Step: "comment"}})
		message := hostedFailure(runCtx, err, replyError, running.Load())
		if saveErr := FinishHostedRun(user, h.service, c.ID, run.SessionID, actor.ID, message); saveErr != nil {
			logger.Errorf("record comment run %s: %v", input.Record.PromptRunID, saveErr)
		}
		return result, err
	})
	if err != nil {
		return AgentRun{}, err
	}
	return run, nil
}

// The whole thread can see this message. Keep private backend details out of it.
func hostedFailure(ctx context.Context, err error, replyError string, started bool) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(ctx.Err(), context.DeadlineExceeded), errors.Is(err, context.DeadlineExceeded):
		return "The agent request timed out. Try again."
	case errors.Is(ctx.Err(), context.Canceled), errors.Is(err, context.Canceled):
		return "The sandbox run was cancelled."
	case replyError != "":
		return replyError
	case errors.Is(err, sandbox.ErrNoModelKey):
		return "The agent could not start. Add a personal model key in your profile or ask an admin to configure an organization key."
	case errors.Is(err, modelkeys.ErrInvalidKey):
		return "The agent could not start because the model key type is unsupported. Replace the key and try again."
	case errors.Is(err, sandbox.ErrBudgetUsedUp):
		return "The organization has reached its run budget. Ask an admin to review the limits."
	case errors.Is(err, sandbox.ErrPaymentPastDue):
		return "The organization's payment is overdue. Ask an admin to check billing."
	case errors.Is(err, sandbox.ErrQueueTimeout):
		return "No sandbox became available in time. Try again later."
	case !started:
		return "Gavel could not start the agent. Try again or ask an admin to check the sandbox configuration."
	default:
		return "The agent started but failed to finish. Try sending the comment again."
	}
}

// FinishHostedRun also repairs a reservation left by a crashed driver. Never
// release a human reassignment or overwrite a later delivery.
func FinishHostedRun(ctx context.Context, service *comments.Service, id, session, actor, message string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err := service.WithLatest(ctx, id, func(c comments.Comment) (comments.Comment, error) {
		var content struct {
			Run AgentRun `json:"agentRun"`
		}
		if err := json.Unmarshal(c.Content, &content); err != nil {
			return c, err
		}
		run := content.Run
		if run.SessionID != session || (run.State != "queued" && run.State != "sent") {
			return c, nil
		}
		run.State = "done"
		if message != "" {
			run.State, run.Error = "error", message
		}
		if c.Phase == comments.Active && c.Assignee != nil && c.Assignee.Kind == "agent" && c.Assignee.ID == actor {
			if _, err := service.Act(ctx, comments.ActionRequest{ID: id, ExpectedVersion: c.Version, Action: "assign"}); err != nil {
				return c, err
			}
		}
		return (delivery{service: service, exclusive: true}).setAgentRun(ctx, runUpdate{Thread: id, Run: run})
	})
	return err
}
