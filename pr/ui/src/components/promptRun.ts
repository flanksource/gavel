import { useEffect, useRef, useState } from 'react';
import { useEventSourceFactory } from '@flanksource/clicky-ui/hooks';
import { openEventStream } from '../eventHub';
import { mutationJSON } from '../query';

export type PromptRunState =
  | { status: 'idle' }
  | { status: 'starting' }
  | { status: 'running'; runId: string; sessionId?: string }
  | { status: 'failed'; runId?: string; sessionId?: string; error: string };

interface PromptRunStarted { runId: string }
interface PromptRunFrame { sessionId?: string }
interface PromptRunSummary { sessionId?: string; success: boolean; error?: string; structuredOutput?: Record<string, unknown> }

function parseFrame<T>(event: Event): T {
  return JSON.parse((event as MessageEvent<string>).data) as T;
}

/**
 * Runs a runtime-discovered library prompt through Captain
 * (`POST /api/v1/prompt/run?args=<prompt>`) and follows it on
 * `/api/captain/prompt/runs/{runId}/stream`: the `run` frame names the session
 * to tail, `done`/`error` end it. `label` names the run in error messages;
 * onSuccess gets a succeeded run's summary and onSettled fires after any terminal frame.
 */
export function usePromptRun({ prompt, label, onSuccess, onSettled }: {
  // Only `start` needs it; a consumer that `follow`s runs another endpoint launched has none.
  prompt?: string;
  label: string;
  onSuccess?: (summary: PromptRunSummary) => void;
  onSettled?: () => void;
}) {
  const [state, setState] = useState<PromptRunState>({ status: 'idle' });
  const openStream = useEventSourceFactory(openEventStream);
  // Callers pass fresh callbacks per render; the stream must not reopen for them.
  const callbacks = useRef({ onSuccess, onSettled, label });
  useEffect(() => {
    callbacks.current = { onSuccess, onSettled, label };
  });
  const runId = state.status === 'running' ? state.runId : '';

  // react-doctor-disable-next-line react-doctor/effect-needs-cleanup -- the cleanup closes the stream, which drops its listeners
  useEffect(() => {
    if (!runId) return;
    const settle = () => callbacks.current.onSettled?.();
    const stream = openStream(`/api/captain/prompt/runs/${encodeURIComponent(runId)}/stream`);
    let closed = false;
    const onRun = (event: Event) => {
      const { sessionId } = parseFrame<PromptRunFrame>(event);
      if (sessionId) setState(current => current.status === 'running' ? { ...current, sessionId } : current);
    };
    const onDone = (event: Event) => {
      stream.close();
      const summary = parseFrame<PromptRunSummary>(event);
      if (!summary.success) {
        setState({ status: 'failed', runId, sessionId: summary.sessionId, error: summary.error || `The ${callbacks.current.label} did not succeed.` });
      } else {
        setState({ status: 'idle' });
        callbacks.current.onSuccess?.(summary);
      }
      settle();
    };
    const onError = (event: Event) => {
      // A dropped connection is a data-less error the stream reconnects from
      // (the server replays the run) — unless Captain has already forgotten the
      // run, which only its snapshot route can tell; only the server's terminal
      // `error` frame carries a summary.
      const data = (event as MessageEvent<string>).data;
      if (!data) {
        void fetch(`/api/captain/prompt/runs/${encodeURIComponent(runId)}`).then(response => {
          if (closed || response.status !== 404) return;
          stream.close();
          setState({ status: 'failed', runId, error: `Captain no longer knows this ${callbacks.current.label}; check its result before retrying.` });
          settle();
        });
        return;
      }
      stream.close();
      const summary = JSON.parse(data) as PromptRunSummary;
      setState({ status: 'failed', runId, sessionId: summary.sessionId, error: summary.error || `The ${callbacks.current.label} failed.` });
      settle();
    };
    stream.addEventListener('run', onRun);
    stream.addEventListener('done', onDone);
    stream.addEventListener('error', onError);
    return () => {
      closed = true;
      stream.removeEventListener('run', onRun);
      stream.removeEventListener('done', onDone);
      stream.removeEventListener('error', onError);
      stream.close();
    };
  }, [openStream, runId]);

  // `spec` layers a Captain runtime (model, mode, effort…) over the prompt's frontmatter.
  const start = async (input: Record<string, unknown> | (() => Promise<Record<string, unknown>>), { spec }: { spec?: Record<string, unknown> } = {}) => {
    if (!prompt) throw new Error(`Could not start the ${label}: usePromptRun was given no prompt`);
    setState({ status: 'starting' });
    try {
      const variables = typeof input === 'function' ? await input() : input;
      const started = await mutationJSON<PromptRunStarted>({
        url: `/api/v1/prompt/run?args=${encodeURIComponent(prompt)}`,
        method: 'POST',
        body: { variables, ...(spec && Object.keys(spec).length > 0 && { spec }) },
        context: `Could not start the ${label}`,
      });
      if (!started.runId) throw new Error(`Could not start the ${label}: no run id in the response`);
      setState({ status: 'running', runId: started.runId });
    } catch (error) {
      setState({ status: 'failed', error: error instanceof Error ? error.message : String(error) });
    }
  };

  // Follows a run another endpoint already launched; its `run` frame names the session.
  const follow = (followed: string) => {
    if (!followed) throw new Error(`Could not follow the ${label}: no run id`);
    setState({ status: 'running', runId: followed });
  };

  // The run's terminal frame reports the stop; only a refused request lands here.
  const stop = () => mutationJSON<unknown>({
    url: `/api/captain/prompt/runs/${encodeURIComponent(runId)}/stop`,
    method: 'POST',
    context: `Could not stop the ${label}`,
  }).catch((error: unknown) => {
    setState({ status: 'failed', runId, error: error instanceof Error ? error.message : String(error) });
  });

  const active = state.status === 'starting' || state.status === 'running';
  return { state, active, start, follow, stop };
}
