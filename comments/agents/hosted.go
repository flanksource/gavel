package agents

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/sandbox/agent"
	"github.com/flanksource/gavel/verify"
	"github.com/google/uuid"
)

// HostedDelivery only offers fresh runs. There is no bridge to local sessions.
type HostedDelivery struct {
	Server  context.Context
	Prepare func(context.Context, comments.Comment, api.Prompt, []api.ToolDefinition) (*agent.Runner, promptrun.Input, error)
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
func (h hosted) Mentionables(context.Context, comments.MentionQuery) ([]comments.Mentionable, error) {
	target := comments.DeliverTarget{Kind: "run", Prompt: verify.DefaultCommentAgentPrompt, Fresh: true}
	return []comments.Mentionable{{Name: comments.MentionAgent, ID: comments.MentionAgent, Kind: "agent", Route: comments.Route{Source: "mention:agent", Target: target}}}, nil
}

func (h hosted) NormalizeTarget(t comments.DeliverTarget) (comments.DeliverTarget, error) {
	if t.Kind != "run" || t.Prompt != verify.DefaultCommentAgentPrompt || t.SessionID != "" || t.GroupKey != "" || len(t.RunOptions) != 0 || t.Edits != "" {
		return t, fmt.Errorf("%w: hosted comments only support a fresh, read-only editor-comments run without overrides", comments.ErrInvalid)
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

func (h hosted) prepare(ctx context.Context, c comments.Comment, actor comments.Actor) (*agent.Runner, promptrun.Input, error) {
	if c.WorkflowID != comments.HumanReview().ID || c.Phase != comments.Active {
		return nil, promptrun.Input{}, comments.ErrInvalid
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
	return h.Prepare(ctx, c, prompt, tools)
}

func hostedSpecHash(runner *agent.Runner, in promptrun.Input) (string, error) {
	data, err := json.Marshal([]any{runner.SHA, in.Resolved.Spec, in.Config.Model})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(data)), nil
}

func (h hosted) Preview(ctx context.Context, c comments.Comment, _ comments.DeliverTarget) (json.RawMessage, error) {
	runner, in, err := h.prepare(ctx, c, previewAgent)
	if err != nil {
		return nil, err
	}
	hash, err := hostedSpecHash(runner, in)
	if err != nil {
		return nil, err
	}
	preview := RunPreview{Resolution: in.Resolved, Model: in.Config.Model.Name, Mode: string(in.Config.Model.Mode), SpecHash: hash}
	for _, tool := range in.Config.Tools {
		preview.Tools = append(preview.Tools, PreviewTool{Name: tool.Name, Description: tool.Description, Source: "thread"})
	}
	return json.Marshal(preview)
}

func (h hosted) Execute(ctx context.Context, op comments.Operation) (json.RawMessage, error) {
	return h.execute(ctx, op, h.send)
}

func (h hosted) send(ctx context.Context, threads []comments.Comment, target comments.DeliverOperation) (AgentRun, error) {
	if len(threads) != 1 || target.Edits != comments.EditsDirect {
		return AgentRun{}, comments.ErrInvalid
	}
	c := threads[0]
	actor := comments.Actor{Kind: "agent", ID: "gavel:" + uuid.NewString(), Label: "Gavel agent"}
	runner, in, err := h.prepare(ctx, c, actor)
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
	run := AgentRun{RequestedAt: time.Now().UTC(), State: "queued", SessionID: in.Record.Placement.AdmittedSessionID().String(), Target: AgentRunTarget{Label: "Sandbox · " + in.Config.Model.Name}}
	if _, err = h.setAgentRun(ctx, c.ID, run); err != nil {
		return run, err
	}
	if _, err = claimForAgent(ctx, h.service, c.ID, actor); err != nil {
		return run, err
	}
	server := context.WithValue(h.Server, hostedClaimKey{}, hostedClaim{thread: c.ID, actor: actor})
	_, err = agent.Start(ctx, server, in, func(runCtx context.Context, input promptrun.Input) (promptrun.Result, error) {
		sandbox.WatchStart(&input, func() {
			started := run
			started.State = "sent"
			if _, err := h.setAgentRun(context.WithoutCancel(ctx), c.ID, started); err != nil {
				logger.Errorf("record comment start %s: %v", input.Record.PromptRunID, err)
			}
		})
		result, err := runner.Execute(runCtx, agent.Task{ID: input.Record.PromptRunID, Input: input, Spec: sandbox.RunSpec{Step: "comment"}})
		final := run
		final.State = "done"
		if err != nil {
			final.State, final.Error = "error", "The sandbox run failed. Check the run log."
			if runCtx.Err() != nil {
				final.Error = "The sandbox run was cancelled."
			}
		} else if thread, readErr := h.service.Get(context.WithoutCancel(ctx), c.ID); readErr != nil {
			final.State, final.Error = "error", "Could not verify the agent's reply."
		} else if !hasReply(thread, actor) {
			final.State, final.Error = "error", "The agent finished without posting a reply."
		}
		if _, saveErr := h.setAgentRun(context.WithoutCancel(ctx), c.ID, final); saveErr != nil {
			logger.Errorf("record comment run %s: %v", input.Record.PromptRunID, saveErr)
		}
		return result, err
	})
	return run, err
}
