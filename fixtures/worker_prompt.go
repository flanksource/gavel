package fixtures

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"sync"

	"github.com/flanksource/clicky/prompt"
)

// Prompt relay across the worker protocol: a form step in an isolated worker
// asks through workerPrompter, which emits a `prompt` event to the parent and
// blocks on the matching answer the parent writes to the worker's answer
// descriptor. The parent's promptRelay asks its own Prompter and writes that
// answer back; a worker that gives up on a prompt (its step timed out) emits
// `prompt_cancel`, which ends the parent's ask.

const (
	workerEventPrompt       = "prompt"
	workerEventPromptCancel = "prompt_cancel"
)

var workerEventKinds = []string{"progress", "result", workerEventPrompt, workerEventPromptCancel, workerEventLookupResult,
	workerEventPageExport, workerEventPageExportCancel, workerEventStarted, workerEventOutput}

// workerAnswer is a message on the answer descriptor: the parent's reply to
// one `prompt` or (PageExportID set) `page_export` event, (LookupID set) a
// lookup the worker resolves, or (Stop) the order to stop the background step
// a remote worker holds running and send its verdict.
type workerAnswer struct {
	Version      int            `json:"version"`
	PromptID     string         `json:"prompt_id,omitempty"`
	Answer       *prompt.Answer `json:"answer,omitempty"`
	Error        string         `json:"error,omitempty"`
	LookupID     string         `json:"lookup_id,omitempty"`
	Lookup       *workerLookup  `json:"lookup,omitempty"`
	PageExportID string         `json:"page_export_id,omitempty"`
	PageExport   []byte         `json:"page_export,omitempty"`
	Stop         bool           `json:"stop,omitempty"`
}

// relayHost is what the parent serves its worker's relayed requests with.
type relayHost struct {
	Prompter     Prompter
	PageExporter PageExporter
}

// workerPrompter is the Prompter a worker's form steps ask through, and what
// resolves the lookups the parent forwards to them.
type workerPrompter struct {
	ctx       context.Context
	send      func(workerEvent) error
	mu        sync.Mutex
	next      int
	pending   map[string]chan workerAnswer
	abandoned map[string]bool
	closed    error
	lookups   map[string]context.CancelFunc
	lookupWG  sync.WaitGroup
	// stopped closes once the parent sent Stop or its answers ended: either
	// way nothing keeps a background step running for it any longer.
	stopped  chan struct{}
	stopOnce sync.Once
}

func newWorkerPrompter(ctx context.Context, send func(workerEvent) error) *workerPrompter {
	return &workerPrompter{ctx: ctx, send: send, pending: map[string]chan workerAnswer{}, abandoned: map[string]bool{},
		lookups: map[string]context.CancelFunc{}, stopped: make(chan struct{})}
}

func (w *workerPrompter) stop() { w.stopOnce.Do(func() { close(w.stopped) }) }

// startWorkerPrompter relays the worker's prompts and page exports over send
// and reads the parent's answers and lookups from answers.
func startWorkerPrompter(ctx context.Context, send func(workerEvent) error, answers io.Reader) (*workerPrompter, error) {
	if answers == nil {
		return nil, fmt.Errorf("fixture worker relays requests to its parent but has no answer descriptor")
	}
	relay := newWorkerPrompter(ctx, send)
	go relay.read(answers)
	return relay, nil
}

func (w *workerPrompter) Ask(ctx context.Context, p prompt.Prompt) (prompt.Answer, error) {
	answer, err := w.call(ctx,
		func(id string) workerEvent {
			return workerEvent{Version: workerProtocolVersion, Kind: workerEventPrompt, PromptID: id, Prompt: &p}
		},
		func(id string) workerEvent {
			return workerEvent{Version: workerProtocolVersion, Kind: workerEventPromptCancel, PromptID: id}
		})
	if err != nil {
		return prompt.Answer{}, err
	}
	if answer.Answer == nil {
		return prompt.Answer{}, fmt.Errorf("fixture parent answered prompt %s with neither an answer nor an error", answer.PromptID)
	}
	return *answer.Answer, nil
}

// call sends the request event for a new id and waits for the parent's
// answer to it; when ctx ends first it sends the cancel event instead.
func (w *workerPrompter) call(ctx context.Context, request, cancel func(id string) workerEvent) (workerAnswer, error) {
	id, reply, err := w.register()
	if err != nil {
		return workerAnswer{}, err
	}
	event := request(id)
	if err := w.send(event); err != nil {
		w.abandon(id)
		return workerAnswer{}, fmt.Errorf("relay %s to the fixture parent: %w", event.Kind, err)
	}
	select {
	case answer := <-reply:
		if answer.Error != "" {
			return workerAnswer{}, errors.New(answer.Error)
		}
		return answer, nil
	case <-ctx.Done():
		w.abandon(id)
		cancelErr := w.send(cancel(id))
		return workerAnswer{}, errors.Join(context.Cause(ctx), cancelErr)
	}
}

func (w *workerPrompter) register() (string, chan workerAnswer, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed != nil {
		return "", nil, w.closed
	}
	w.next++
	id := strconv.Itoa(w.next)
	reply := make(chan workerAnswer, 1)
	w.pending[id] = reply
	return id, reply, nil
}

func (w *workerPrompter) abandon(id string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.pending[id]; ok {
		delete(w.pending, id)
		w.abandoned[id] = true
	}
}

// read delivers the parent's answers until the answer descriptor closes, then
// fails every prompt still pending.
func (w *workerPrompter) read(answers io.Reader) {
	decoder := json.NewDecoder(answers)
	for {
		var answer workerAnswer
		if err := decoder.Decode(&answer); err != nil {
			w.close(fmt.Errorf("fixture parent answer channel closed: %w", err))
			return
		}
		if err := w.receive(answer); err != nil {
			w.close(err)
			return
		}
	}
}

func (w *workerPrompter) receive(answer workerAnswer) error {
	if answer.Version != workerProtocolVersion {
		return fmt.Errorf("fixture parent answer version %d", answer.Version)
	}
	switch {
	case answer.Stop:
		w.stop()
		return nil
	case answer.LookupID != "":
		if answer.Lookup == nil {
			return fmt.Errorf("fixture parent sent lookup %s without a request", answer.LookupID)
		}
		return w.lookup(answer.LookupID, *answer.Lookup)
	case answer.PageExportID != "":
		return w.deliver(answer.PageExportID, answer)
	}
	return w.deliver(answer.PromptID, answer)
}

func (w *workerPrompter) deliver(id string, answer workerAnswer) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if reply, ok := w.pending[id]; ok {
		delete(w.pending, id)
		reply <- answer
		return nil
	}
	if w.abandoned[id] {
		delete(w.abandoned, id)
		return nil
	}
	return fmt.Errorf("fixture parent answered request %q, which the worker never sent", id)
}

func (w *workerPrompter) close(err error) {
	w.stop()
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closed = err
	for id, reply := range w.pending {
		delete(w.pending, id)
		reply <- workerAnswer{PromptID: id, Error: err.Error()}
	}
}

// promptRelay is the parent's side: it asks the run's Prompter for each prompt
// its worker relays and writes the answer back, and forwards the lookups of
// the prompt's fields to the worker while it is open. It serves the worker's
// page exports with the run's PageExporter the same way.
type promptRelay struct {
	host             relayHost
	answers          io.Writer
	ctx              context.Context
	stop             context.CancelFunc
	wg               sync.WaitGroup
	mu               sync.Mutex
	cancels          map[string]context.CancelFunc
	errs             []error
	nextLookup       int
	lookups          map[string]chan workerEvent
	abandonedLookups map[string]bool
}

func newPromptRelay(ctx context.Context, answers io.Writer, host relayHost) *promptRelay {
	ctx, stop := context.WithCancel(ctx)
	return &promptRelay{host: host, answers: answers, ctx: ctx, stop: stop, cancels: map[string]context.CancelFunc{},
		lookups: map[string]chan workerEvent{}, abandonedLookups: map[string]bool{}}
}

// handle routes a prompt, page_export, their cancels or a lookup_result
// event; any other kind is not its.
func (r *promptRelay) handle(event workerEvent) error {
	switch event.Kind {
	case workerEventPrompt:
		return r.ask(event)
	case workerEventPageExport:
		return r.export(event)
	case workerEventPromptCancel:
		r.cancel(event.PromptID)
	case workerEventPageExportCancel:
		r.cancel(event.PageExportID)
	case workerEventLookupResult:
		return r.deliverLookup(event)
	}
	return nil
}

// ask asks the event's prompt and writes its answer back, then releases its
// forwarded lookups.
func (r *promptRelay) ask(event workerEvent) error {
	if r.host.Prompter == nil {
		return fmt.Errorf("fixture worker asked prompt %s, but the run has no prompter", event.PromptID)
	}
	if event.Prompt == nil || event.PromptID == "" {
		return fmt.Errorf("fixture worker sent a prompt event without a prompt or id")
	}
	p := *event.Prompt
	release, err := r.forward(p)
	if err != nil {
		return err
	}
	r.serve(event.PromptID, func(ctx context.Context) workerAnswer {
		defer release()
		reply := workerAnswer{Version: workerProtocolVersion, PromptID: event.PromptID}
		if answer, err := r.host.Prompter.Ask(ctx, p); err != nil {
			reply.Error = err.Error()
		} else {
			reply.Answer = &answer
		}
		return reply
	})
	return nil
}

// serve runs request id until the worker cancels it and writes its reply back.
func (r *promptRelay) serve(id string, run func(ctx context.Context) workerAnswer) {
	ctx, cancel := context.WithCancel(r.ctx)
	r.mu.Lock()
	r.cancels[id] = cancel
	r.mu.Unlock()
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		defer cancel()
		reply := run(ctx)
		r.mu.Lock()
		delete(r.cancels, id)
		r.mu.Unlock()
		if err := r.send(reply); err != nil && r.ctx.Err() == nil {
			r.mu.Lock()
			r.errs = append(r.errs, fmt.Errorf("answer fixture worker request %s: %w", id, err))
			r.mu.Unlock()
		}
	}()
}

// cancel ends the request id the worker gave up on.
func (r *promptRelay) cancel(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if cancel, ok := r.cancels[id]; ok {
		cancel()
	}
}

// send writes message to the worker, refusing once the worker has exited.
func (r *promptRelay) send(message workerAnswer) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ctx.Err() != nil {
		return fmt.Errorf("the fixture worker has exited")
	}
	return json.NewEncoder(r.answers).Encode(message)
}

// stopWorker orders the worker to stop the background step it holds running.
func (r *promptRelay) stopWorker() error {
	return r.send(workerAnswer{Version: workerProtocolVersion, Stop: true})
}

// close ends every ask still open once the worker has exited and reports the
// answers that could not be written.
func (r *promptRelay) close() error {
	r.stop()
	r.wg.Wait()
	r.mu.Lock()
	defer r.mu.Unlock()
	return errors.Join(r.errs...)
}
