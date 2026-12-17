// An LLM token's session limits: a summary for its card of what each run on it may do, and the
// dialog where an admin caps each run's cost, turns, the tokens each of its model calls writes and
// how long one request to the provider may take.
import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button, Modal } from '@flanksource/clicky-ui/components';
import { mutationJSON, queryKeys } from '../query';
import { count, errorText, usd } from './usage/format';
import type { ModelKey } from './ModelKeys';

// SessionLimits cap each run on a token; an absent one leaves it to the step.
export interface SessionLimits {
  cost?: number;
  maxTurns?: number;
  maxTokens?: number;
  // requestTimeout is a duration such as 2m.
  requestTimeout?: string;
}

const inputClass = 'rounded border border-border bg-background px-2 py-1.5 text-sm';

// sessionLimitsSummary says how key limits each run on it, for its card.
export function sessionLimitsSummary(key: ModelKey): string {
  const { cost, maxTurns, maxTokens, requestTimeout } = key.sessionLimits ?? {};
  const limits = [
    cost && usd.format(cost),
    maxTurns && `${count.format(maxTurns)} ${maxTurns === 1 ? 'turn' : 'turns'}`,
    maxTokens && `${count.format(maxTokens)} tokens a call`,
    requestTimeout && `${requestTimeout} a request`,
  ].filter(Boolean);
  return limits.length > 0 ? `Each run: up to ${limits.join(', ')}` : 'No limit on each run';
}

// KeySessionLimitsDialog sets key's session limits; an empty field takes that limit away.
export function KeySessionLimitsDialog({ modelKey: key, onClose }: { modelKey: ModelKey; onClose: () => void }) {
  const queryClient = useQueryClient();
  const initial = (value?: number) => (value ? String(value) : '');
  const [cost, setCost] = useState(initial(key.sessionLimits?.cost));
  const [maxTurns, setMaxTurns] = useState(initial(key.sessionLimits?.maxTurns));
  const [maxTokens, setMaxTokens] = useState(initial(key.sessionLimits?.maxTokens));
  const [requestTimeout, setRequestTimeout] = useState(key.sessionLimits?.requestTimeout ?? '');
  const save = useMutation({
    mutationFn: () => mutationJSON<ModelKey>({
      url: `/api/model-keys/${encodeURIComponent(key.id)}/session-limits`, method: 'PUT', context: `limit each run on ${key.name}`,
      body: { cost: Number(cost), maxTurns: Number(maxTurns), maxTokens: Number(maxTokens), requestTimeout: requestTimeout.trim() },
    }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.modelKeys('/api') });
      onClose();
    },
  });
  const fields: [string, string, (value: string) => void, string][] = [
    ['Cost (USD)', cost, setCost, 'any'],
    ['Turns', maxTurns, setMaxTurns, '1'],
    ['Tokens a model call writes', maxTokens, setMaxTokens, '1'],
  ];

  return (
    <Modal
      open
      onClose={onClose}
      title={`Limits on each run on ${key.name}`}
      size="md"
      footer={
        <div className="flex items-center justify-end gap-2">
          <Button variant="outline" onClick={onClose}>Cancel</Button>
          <Button onClick={() => save.mutate()} loading={save.isPending}>Save limits</Button>
        </div>
      }
    >
      <div className="flex flex-col gap-5 text-sm">
        <div className="flex flex-wrap gap-4">
          {fields.map(([label, value, set, step]) => (
            <label key={label} className="flex flex-1 basis-40 flex-col gap-1.5">
              <span className="font-semibold">{label}</span>
              <input className={inputClass} type="number" min="0" step={step} aria-label={label} value={value} onChange={event => set(event.target.value)} />
            </label>
          ))}
        </div>
        <label className="flex flex-col gap-1.5">
          <span className="font-semibold">Request timeout</span>
          <input className={inputClass} aria-label="Request timeout" placeholder="2m" value={requestTimeout} onChange={event => setRequestTimeout(event.target.value)} />
          <span className="text-xs text-muted-foreground">How long one request to the provider may take before the run gives it up and retries it, such as 2m or 90s. Codex runs don't apply it.</span>
        </label>
        <p className="text-muted-foreground">
          A step asking for less keeps its own; one asking for more, or none, is held to these. Empty leaves it to the step.
        </p>
        {save.error && <p role="alert" className="text-destructive">{errorText(save.error)}</p>}
      </div>
    </Modal>
  );
}
