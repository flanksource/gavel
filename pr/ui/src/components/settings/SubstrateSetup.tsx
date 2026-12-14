import { useState } from 'react';
import { InputField } from '@flanksource/clicky-ui/components';

const endpoints = [
  ['env-api', 'Environment API'], ['control', 'Control API'], ['template', 'Template'],
] as const;
const options = [
  ['atespace', 'Atespace'], ['kubeconfig', 'Kubeconfig'], ['kube-context', 'Kube context'],
  ['namespace', 'Namespace'], ['issuer', 'Issuer'], ['service-account', 'Service account'],
  ['grant-as', 'Grant as (namespace/name)'], ['role', 'Role'], ['lifetime', 'Lifetime'],
] as const;

function shellArgument(value: string) {
  return /^[a-zA-Z0-9_./:@-]+$/.test(value) ? value : "'" + value.replaceAll("'", "'\\''") + "'";
}

export function SubstrateSetup({ backend }: { backend: string }) {
  const [values, setValues] = useState<Record<string, string>>({});
  const [create, setCreate] = useState(true);
  const validName = /^[a-zA-Z0-9_][a-zA-Z0-9_.-]*$/.test(backend);
  const fields = [...endpoints, ...options];
  const ready = endpoints.every(([key]) => values[key]?.trim());
  const args = fields.flatMap(([key]) => {
    const value = values[key]?.trim();
    return value ? [`--${key}=${shellArgument(value)}`] : [];
  });
  if (create) args.push('--create-service-account');

  return (
    <details className="space-y-density-2 rounded-md border border-border p-density-3 text-xs">
      <summary className="cursor-pointer font-medium">Configure with Captain</summary>
      <p>Already enrolled? Enter your Captain backend below. For a new backend, prepare the command here and run it on the machine that runs Gavel. Captain stores credentials locally. Gavel saves only the backend name.</p>
      <div className="grid gap-density-2 sm:grid-cols-3">
        {fields.map(([key, label], index) => (
          <label key={key} className="flex min-w-0 flex-col gap-1">
            {label}
            <InputField required={index < endpoints.length} value={values[key] ?? ''}
              onChange={value => setValues(current => ({ ...current, [key]: value }))} />
          </label>
        ))}
      </div>
      <label className="flex items-center gap-2">
        <input type="checkbox" checked={create} onChange={e => setCreate(e.currentTarget.checked)} />
        Create a service account for first enrollment
      </label>
      {!validName ? <p role="alert">Enter a backend name without spaces or path separators.</p>
        : !ready ? <p>Enter both API addresses (host:port) and the template to preview the command.</p>
        : <pre className="whitespace-pre-wrap break-all rounded-md bg-muted p-density-2 select-all">captain sandbox substrate configure {backend} {args.join(' ')}</pre>}
    </details>
  );
}
