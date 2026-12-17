import { useId, useRef, useState, type ReactNode } from "react";
import { Button, Field, InputField, Select } from "@flanksource/clicky-ui";
import { AgentIdentity, modelProvider } from "@flanksource/clicky-ui/chat";
import { parseTimestamp, Timestamp } from "@flanksource/clicky-ui/data";
import { UiArrowLeft, UiSearch } from "@flanksource/clicky-ui/icons";
import type { AgentPickerSession } from "./AgentPicker";

type ExistingSessionPickerProps = {
  busy: boolean;
  choices: AgentPickerSession[];
  state: "loading" | "ready" | "error";
  routeLabel: string;
  feedback: ReactNode;
  onBack: () => void;
  onSelect: (session: AgentPickerSession) => void;
};

const SORT_OPTIONS = [
  { value: "recent", label: "Last used" },
  { value: "oldest", label: "Oldest activity" },
  { value: "title", label: "Session name" },
  { value: "project", label: "Project" },
  { value: "model", label: "Model" },
] as const;
type SortOrder = (typeof SORT_OPTIONS)[number]["value"];
const labels = new Intl.Collator(undefined, { numeric: true, sensitivity: "base" });

function filterChoices(values: (string | undefined)[]) {
  return [...new Set(values.filter((value): value is string => Boolean(value)))]
    .sort(labels.compare)
    .map(value => ({ value, label: value }));
}

type Result = { session: AgentPickerSession; lastUsed: Date | null; detail: string };

function compareSessions(left: Result, right: Result, sort: SortOrder): number {
  if (sort === "recent" || sort === "oldest") {
    if (!left.lastUsed || !right.lastUsed) return Number(!left.lastUsed) - Number(!right.lastUsed);
    const elapsed = left.lastUsed.getTime() - right.lastUsed.getTime();
    return sort === "oldest" ? elapsed : -elapsed;
  }
  const a = left.session[sort];
  const b = right.session[sort];
  if (!a || !b) return Number(!a) - Number(!b);
  return labels.compare(a, b);
}

function sessionDetail(session: AgentPickerSession): string {
  const status = session.resumable ? "resumes" : (session.status ?? "running");
  return [session.project, session.cwd, session.model ?? session.source, status].filter(Boolean).join(" · ");
}

function SessionResult({ result, busy, onSelect }: { result: Result; busy: boolean; onSelect: ExistingSessionPickerProps["onSelect"] }) {
  const { session, lastUsed, detail } = result;
  const started = parseTimestamp(session.startedAt);
  const provider = session.provider ?? (session.model ? modelProvider(session.model) : undefined) ?? session.source;
  const title = [session.title, detail, started && `Started ${started.toLocaleString()}`,
    lastUsed && `Last used ${lastUsed.toLocaleString()}`, session.id, session.captainSessionId].filter(Boolean).join("\n");
  return (
    <li>
      <Button
        variant="ghost"
        className="grid h-auto w-full grid-cols-[auto_minmax(0,1fr)] items-start gap-2.5 whitespace-normal rounded-none px-4 py-3 text-left focus-visible:ring-inset"
        title={title}
        disabled={busy}
        onClick={() => onSelect(session)}
      >
        <span aria-hidden="true" className="mt-0.5 inline-flex">
          <AgentIdentity provider={provider} iconOnly />
        </span>
        <span className="flex min-w-0 flex-col gap-1">
          <span className="flex flex-wrap items-baseline justify-between gap-x-2 gap-y-0.5">
            <span className="min-w-0 font-semibold [overflow-wrap:anywhere]">{session.title}</span>
            {lastUsed && <span className="whitespace-nowrap text-xs font-normal text-muted-foreground">Last used <Timestamp value={lastUsed} format="relative" /></span>}
          </span>
          <span className="text-xs font-normal leading-4 text-muted-foreground [overflow-wrap:anywhere]">
            {detail}
            {started && <> · <span className="whitespace-nowrap">Started <Timestamp value={started} format="relative" /></span></>}
          </span>
        </span>
      </Button>
    </li>
  );
}

export function ExistingSessionPicker({ busy, choices, state, routeLabel, feedback, onBack, onSelect }: ExistingSessionPickerProps) {
  const id = useId();
  const list = useRef<HTMLUListElement>(null);
  const search = useRef<HTMLInputElement | HTMLTextAreaElement>(null);
  const [query, setQuery] = useState("");
  const [liveOnly, setLiveOnly] = useState(false);
  const [project, setProject] = useState("");
  const [model, setModel] = useState("");
  const [sort, setSort] = useState<SortOrder>("recent");
  const text = query.trim().toLowerCase();
  const term = text.match(/^https?:\/\/[^/]+\/sessions\/([^/?#]+)\/?(?:[?#].*)?$/)?.[1] ?? text;
  const options = choices
    .filter(session => (!project || session.project === project) && (!model || session.model === model)
      && (!liveOnly || (!session.resumable && session.status !== "ended" && session.status !== "not live")))
    .map(session => ({ session, lastUsed: parseTimestamp(session.lastUsedAt), detail: sessionDetail(session) }))
    .filter(({ session, detail }) => !term || [session.title, detail, session.id, session.captainSessionId, session.provider, session.source]
      .some(value => value?.toLowerCase().includes(term)))
    .sort((left, right) => compareSessions(left, right, sort));
  const notice = state === "loading" ? "Loading sessions…"
    : state === "error" ? (!feedback ? "Sessions could not be loaded." : null)
    : choices.length === 0 ? "No sessions available."
    : options.length === 0 ? "No sessions match these filters." : null;

  return (
    <section aria-labelledby={`${id}-title`} className="flex min-w-0 flex-col text-xs" onKeyDown={event => {
      if (event.key === "Escape" && !busy) {
        event.preventDefault();
        event.stopPropagation();
        onBack();
      }
    }}>
      <div className="sticky top-0 z-10 shrink-0 border-b border-border bg-background">
        <header className="flex h-[52px] items-center gap-2 border-b border-border pl-2.5 pr-4">
          <Button size="icon" variant="ghost" className="size-8 shrink-0" aria-label="Back" disabled={busy} onClick={onBack}>
            <UiArrowLeft className="size-4" aria-hidden />
          </Button>
          <h1 id={`${id}-title`} className="min-w-0 flex-1 text-sm font-semibold">Existing sessions</h1>
          <span className="text-right text-muted-foreground">{routeLabel}</span>
        </header>
        <div className="space-y-3 px-4 py-3">
          <InputField ref={search} autoFocus type="search" aria-label="Search sessions" placeholder="Title, session ID, provider ID or URL" value={query}
            prefix={<UiSearch className="size-4 text-muted-foreground" aria-hidden />}
            onChange={setQuery}
            onKeyDown={event => {
              if (event.key === "ArrowDown") {
                event.preventDefault();
                list.current?.querySelector<HTMLButtonElement>("button:enabled")?.focus();
              }
            }} />
          <fieldset aria-label="Session filters" className="m-0 min-w-0 space-y-2 border-0 p-0">
            <label className="flex w-fit cursor-pointer items-center gap-1.5 font-medium">
              <input type="checkbox" className="size-4 accent-primary" checked={liveOnly} onChange={event => setLiveOnly(event.target.checked)} />
              Live only
            </label>
            <div className="grid grid-cols-[minmax(0,1.5fr)_minmax(0,1fr)_minmax(0,1fr)] gap-2">
              <Field label="Project" htmlFor={`${id}-project`} labelClassName="text-xs font-medium">
                <Select id={`${id}-project`} className="truncate text-xs" value={project} title={project || undefined}
                  options={[{ value: "", label: "All projects" }, ...filterChoices([project, ...choices.map(session => session.project)])]}
                  onChange={event => setProject(event.target.value)} />
              </Field>
              <Field label="Model" htmlFor={`${id}-model`} labelClassName="text-xs font-medium">
                <Select id={`${id}-model`} className="truncate text-xs" value={model} title={model || undefined}
                  options={[{ value: "", label: "All models" }, ...filterChoices([model, ...choices.map(session => session.model)])]}
                  onChange={event => setModel(event.target.value)} />
              </Field>
              <Field label="Sort by" htmlFor={`${id}-sort`} labelClassName="text-xs font-medium">
                <Select id={`${id}-sort`} className="truncate text-xs" value={sort}
                  options={[...SORT_OPTIONS]} onChange={event => setSort(event.target.value as SortOrder)} />
              </Field>
            </div>
          </fieldset>
        </div>
        {feedback}
      </div>
      {notice && (
        <div role="status" className="px-4 py-6 text-center text-muted-foreground">
          <p>{notice}</p>
          {state === "ready" && <p className="mt-2 text-xs">Only live sessions and sessions Gavel can resume for this project appear here.</p>}
        </div>
      )}
      {options.length > 0 && (
        <ul ref={list} aria-label="Available sessions" className="m-0 list-none divide-y divide-border p-0" onKeyDown={event => {
          if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
          const buttons = [...event.currentTarget.querySelectorAll<HTMLButtonElement>("button:enabled")];
          const index = buttons.findIndex(button => button === event.target);
          if (index === -1) return;
          event.preventDefault();
          if (event.key === "ArrowUp" && index === 0) search.current?.focus();
          else buttons[index + (event.key === "ArrowDown" ? 1 : -1)]?.focus();
        }}>
          {options.map(result => <SessionResult key={result.session.id} result={result} busy={busy} onSelect={onSelect} />)}
        </ul>
      )}
    </section>
  );
}
