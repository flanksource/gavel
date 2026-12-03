import { useState } from "react";
import { UiCheck, UiCopy } from "@flanksource/clicky-ui/icons";
import { useTimeoutFlash } from "@/lib/useTimeoutFlash";
import { cn } from "@/lib/utils";

export const INSTALL_COMMAND = "go install github.com/flanksource/gavel/cmd/gavel@latest";

export function InstallCommand({ className }: { className?: string }) {
  const [copied, flashCopied] = useTimeoutFlash(false, 2000);
  const [blocked, setBlocked] = useState(false);

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(INSTALL_COMMAND);
      setBlocked(false);
      flashCopied(true);
    } catch (error) {
      setBlocked(true);
      console.error("copying the install command failed", error);
    }
  };

  return (
    <div className={cn("w-full max-w-xl text-left", className)}>
      <div className="flex items-center gap-3 rounded-control border border-night-edge bg-night-card py-1.5 pr-1.5 pl-4 font-mono text-[13px]">
        <span aria-hidden="true" className="text-night-green select-none">$</span>
        <code className="min-w-0 flex-1 overflow-x-auto bg-transparent p-0 whitespace-nowrap text-night-text">{INSTALL_COMMAND}</code>
        <button
          type="button"
          onClick={copy}
          aria-label={copied ? "Install command copied" : "Copy install command"}
          className="inline-flex h-10 w-10 shrink-0 cursor-pointer items-center justify-center rounded-control border border-night-control bg-night text-night-muted transition-colors hover:border-night-purple hover:text-night-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-night-purple"
        >
          {copied ? <UiCheck className="h-4 w-4 text-night-green" /> : <UiCopy className="h-4 w-4" />}
        </button>
      </div>
      <p role="status" className="mt-2 min-h-5 text-sm text-night-orange">
        {blocked ? "Copy blocked by the browser: select the command and copy it." : null}
      </p>
    </div>
  );
}
