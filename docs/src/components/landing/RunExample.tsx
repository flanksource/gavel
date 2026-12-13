import { useState } from "react";
import { withBase } from "@rspress/core/runtime";
import { UiArrowRight, UiCheck } from "@flanksource/clicky-ui/icons";
import { cn } from "@/lib/utils";

const modes = [
  {
    label: "Split run",
    command: "gavel test --lint",
    destinations: ["local", "remote:builder", "remote:builder"],
    detail: "Repository rules send Go and golangci-lint to your builder. Vitest stays on your machine.",
  },
  {
    label: "Local only",
    command: "gavel test --lint --no-remote",
    destinations: ["local", "local", "local"],
    detail: "Ignore remote rules for this run. All three checks use your local toolchains.",
  },
  {
    label: "Gavel Cloud",
    command: "gavel test --lint --remote=cloud",
    destinations: ["remote:cloud", "remote:cloud", "remote:cloud"],
    detail: "Send all three checks to a Gavel Cloud runner configured as cloud.",
  },
] as const;

const checks = ["vitest", "go test", "golangci-lint"] as const;

export function RunExample() {
  const [mode, setMode] = useState<(typeof modes)[number]>(modes[0]);
  return (
    <section aria-label="Example run" className="min-w-0 rounded-card border border-night-control/60 bg-night-card shadow-2xl shadow-night/60">
      <div className="flex items-center justify-between px-4 py-4 font-mono text-xs text-night-muted sm:px-6">
        <span>Example run</span>
        <span className="inline-flex items-center gap-1.5 text-night-green"><UiCheck className="size-4" />3 passed</span>
      </div>
      <div role="group" aria-label="Where to run checks" className="mx-3 flex rounded-xl bg-night p-1 sm:mx-5">
        {modes.map((option) => (
          <button
            key={option.label}
            type="button"
            aria-pressed={mode === option}
            onClick={() => setMode(option)}
            className={cn(
              "min-h-11 flex-1 cursor-pointer rounded-control border-0 px-1 py-2 text-xs font-medium focus-visible:outline-2 focus-visible:outline-night-purple sm:text-sm",
              mode === option ? "bg-night-raised text-night-text ring-1 ring-night-control" : "bg-transparent text-night-muted hover:text-night-text",
            )}
          >
            {option.label}
          </button>
        ))}
      </div>
      <div aria-live="polite" className="px-4 sm:px-6">
        <div className="flex gap-2 py-5 font-mono text-[13px] sm:text-sm">
          <span aria-hidden="true" className="text-night-green">$</span>
          <code className="bg-transparent p-0 whitespace-normal text-night-text">{mode.command}</code>
        </div>
        <dl className="m-0 border-b border-night-edge font-mono text-xs sm:text-sm">
          {checks.map((check, index) => (
            <div className="flex flex-wrap items-center justify-between gap-2 border-t border-night-edge py-3" key={check}>
              <dt className="flex items-center gap-2"><UiCheck className="size-4 text-night-green" />{check}</dt>
              <dd className={cn("m-0", mode.destinations[index] === "local" ? "text-night-muted" : "text-night-purple")}>{mode.destinations[index]}</dd>
            </div>
          ))}
        </dl>
        <p className="my-4 min-h-[4.5em] text-sm leading-6 text-night-muted">{mode.detail}</p>
      </div>
      <a href={withBase("/docs/reporting#live-and-replayed-reports")} className="flex items-center gap-2 rounded-b-card bg-night/50 px-4 py-4 text-sm font-semibold text-night-purple hover:text-night-text sm:px-6">
        See a sample report <UiArrowRight className="size-4" />
      </a>
    </section>
  );
}
