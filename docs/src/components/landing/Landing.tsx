import type { ComponentType, ReactNode } from "react";
import { MotionConfig, useReducedMotion } from "motion/react";
import { withBase } from "@rspress/core/runtime";
import {
  UiArrowRight,
  UiChecks,
  UiCopy,
  UiGitPr,
  UiKey,
  UiBraces,
  UiLogoEslint,
  UiLogoGithub,
  UiLogoGo,
  UiLogoJest,
  UiLogoMarkdown,
  UiLogoOxc,
  UiLogoPlaywright,
  UiLogoRuff,
  UiLogoTypescript,
  UiLogoVitest,
  UiRepeat,
  UiSealCheck,
  UiBeaker,
  UiPencilSimpleLine,
} from "@flanksource/clicky-ui/icons";
import "@fontsource-variable/inter";
import "@fontsource-variable/fira-code";
import { AnimatedGridPattern } from "@/components/magicui/animated-grid-pattern";
import { AnimatedShinyText } from "@/components/magicui/animated-shiny-text";
import { BorderBeam } from "@/components/magicui/border-beam";
import { MagicCard } from "@/components/magicui/magic-card";
import { Marquee } from "@/components/magicui/marquee";
import { ShimmerButton } from "@/components/magicui/shimmer-button";
import { cn } from "@/lib/utils";
import { DiagramFrame } from "./DiagramFrame";
import { ReportCommand } from "./ReportCommand";
import { RunExample } from "./RunExample";

type Glyph = ComponentType<{ className?: string }>;
type ToolKind = "test" | "lint" | "fixture";

const QUICK_START = "/docs/getting-started";

const KIND_TILE: Record<ToolKind, string> = {
  test: "bg-night-green text-night",
  lint: "bg-night-orange text-night",
  fixture: "bg-night-purple text-night",
};

const TOOLS: { name: string; kind: ToolKind; icon: Glyph; logo?: boolean }[] = [
  { name: "go test", kind: "test", icon: UiLogoGo, logo: true },
  { name: "ginkgo", kind: "test", icon: UiBeaker },
  { name: "jest", kind: "test", icon: UiLogoJest, logo: true },
  { name: "vitest", kind: "test", icon: UiLogoVitest, logo: true },
  { name: "playwright", kind: "test", icon: UiLogoPlaywright, logo: true },
  { name: "golangci-lint", kind: "lint", icon: UiSealCheck },
  { name: "ruff", kind: "lint", icon: UiLogoRuff, logo: true },
  { name: "pyright", kind: "lint", icon: UiBraces },
  { name: "eslint", kind: "lint", icon: UiLogoEslint, logo: true },
  { name: "oxlint", kind: "lint", icon: UiLogoOxc, logo: true },
  { name: "tsc", kind: "lint", icon: UiLogoTypescript, logo: true },
  { name: "vale", kind: "lint", icon: UiPencilSimpleLine },
  { name: "jscpd", kind: "lint", icon: UiCopy },
  { name: "betterleaks", kind: "lint", icon: UiKey },
  { name: "markdown fixtures", kind: "fixture", icon: UiLogoMarkdown, logo: true },
];


const FEATURES: { title: string; body: ReactNode; href: string; icon: Glyph; wide?: boolean }[] = [
  {
    title: "Native test discovery",
    body: "Finds Go, Ginkgo, Jest, Vitest and Playwright suites and runs each with its own engine, so your existing tests and flags keep working.",
    href: "/docs/test-execution",
    icon: UiBeaker,
    wide: true,
  },
  {
    title: "Lint in parallel",
    body: "Combine findings from your project’s linters in one report. Enable optional checks like jscpd when you want to look for duplicate code.",
    href: "/docs/lint-execution",
    icon: UiChecks,
  },
  {
    title: "Rerun only failures",
    body: (
      <>
        <Flag>--failed</Flag> replays the last failures, <Flag>--baseline</Flag> shows only new ones, <Flag>--changed</Flag> narrows to your edits.
      </>
    ),
    href: "/docs/change-selection",
    icon: UiRepeat,
  },
  {
    title: "Executable fixtures",
    body: "Turn YAML, JSON or Markdown into repeatable checks. Assert command output with CEL or add an AI review against a checklist.",
    href: "/docs/fixtures-overview",
    icon: UiLogoMarkdown,
    wide: true,
  },
  {
    title: "GitHub Action",
    body: "Runs test and lint in CI, uploads JSON and HTML reports, and posts a sticky summary on the pull request.",
    href: "/docs/github-action",
    icon: UiLogoGithub,
    wide: true,
  },
  {
    title: "AI-assisted PR fixes",
    body: (
      <>
        <Flag>gavel pr status --ai-fix</Flag> fixes failing checks, pushes, and polls until the PR is green.
      </>
    ),
    href: "/docs/pull-requests",
    icon: UiGitPr,
  },
];

function Flag({ children }: { children: ReactNode }) {
  return <code className="rounded bg-night px-1 py-0.5 font-mono text-[0.85em] whitespace-normal text-night-purple">{children}</code>;
}

function Eyebrow({ children, className }: { children: ReactNode; className?: string }) {
  return <div className={cn("mb-3 font-mono text-eyebrow text-night-purple uppercase", className)}>{children}</div>;
}

function Section({ id, eyebrow, title, muted, intro, children }: { id: string; eyebrow: string; title: string; muted?: string; intro?: ReactNode; children: ReactNode }) {
  return (
    <section aria-labelledby={id} className="border-b border-night-edge">
      <div className="mx-auto w-full max-w-6xl px-6 py-20 md:py-28">
        <div className="mb-12 max-w-4xl">
          <Eyebrow>{eyebrow}</Eyebrow>
          <h2 id={id} className="m-0 text-title text-night-text">
            {title} {muted ? <span className="text-night-muted">{muted}</span> : null}
          </h2>
          {intro ? <p className="mt-5 mb-0 max-w-2xl text-lead text-night-muted">{intro}</p> : null}
        </div>
        {children}
      </div>
    </section>
  );
}

function Hero({ animate }: { animate: boolean }) {
  return (
    <section aria-labelledby="hero-title" className="relative overflow-hidden border-b border-night-edge">
      <AnimatedGridPattern
        numSquares={animate ? 36 : 0}
        maxOpacity={0.18}
        duration={3}
        className="fill-night-rail/40 stroke-night-edge [mask-image:radial-gradient(900px_circle_at_top,white,transparent)]"
      />
      <div aria-hidden="true" className="pointer-events-none absolute -top-48 left-1/2 h-[480px] w-[880px] max-w-full -translate-x-1/2 rounded-full bg-night-rail/25 blur-[120px]" />
      <div className="relative mx-auto grid max-w-6xl items-center gap-10 px-5 py-14 sm:px-6 lg:grid-cols-[1.1fr_1fr] lg:gap-14 lg:py-24">
        <div className="min-w-0">
          <AnimatedShinyText>Gavel CLI for Go and TypeScript</AnimatedShinyText>
          <h1 id="hero-title" className="mt-5 mb-0 text-display text-balance text-night-text">
            Offload heavy checks.{" "}
            <span className="bg-linear-to-r from-night-purple to-night-green bg-clip-text text-transparent">Get one report.</span>
          </h1>
          <p className="mt-6 mb-0 max-w-xl text-lead text-night-muted">
            Keep fast tests local. Send expensive suites and linters to your own runners or Gavel Cloud. Inspect failures and rerun just the checks that failed.
          </p>
          <div className="mt-8 flex flex-wrap items-center gap-3">
            <ShimmerButton href={withBase(QUICK_START)} className="font-semibold">
              Install Gavel <UiArrowRight className="size-4" />
            </ShimmerButton>
            <a href={withBase("/docs/remote-runners")} className="inline-flex min-h-12 items-center rounded-control border border-night-control bg-night/70 px-5 py-3 font-medium text-night-text hover:border-night-purple focus-visible:outline-2 focus-visible:outline-night-purple">
              Set up a runner
            </a>
          </div>
        </div>
        <RunExample />
      </div>
    </section>
  );
}

function ToolStrip() {
  return (
    <section aria-label="Supported test runners, linters and fixtures" className="relative border-b border-night-edge py-10">
      <p className="mx-auto mt-0 mb-6 max-w-6xl px-6 text-center font-mono text-eyebrow text-night-muted uppercase">
        Runs the tools already in your repo
      </p>
      <div className="relative">
        <Marquee pauseOnHover className="[--duration:40s]">
          {TOOLS.map(({ name, kind, icon: Icon, logo }) => (
            <div key={name} className="flex items-center gap-3 rounded-xl border border-night-edge bg-night-card px-4 py-2.5">
              <span className={cn("flex h-8 w-8 items-center justify-center rounded-lg", logo ? "bg-night-text text-night" : KIND_TILE[kind])}>
                <Icon className="h-5 w-5" />
              </span>
              <span className="font-mono text-sm text-night-text">{name}</span>
              <span className="font-mono text-[11px] tracking-wider text-night-muted uppercase">{kind}</span>
            </div>
          ))}
        </Marquee>
        <div aria-hidden="true" className="pointer-events-none absolute inset-y-0 left-0 w-24 bg-linear-to-r from-night" />
        <div aria-hidden="true" className="pointer-events-none absolute inset-y-0 right-0 w-24 bg-linear-to-l from-night" />
      </div>
    </section>
  );
}

const DIAGRAM_TITLE =
  "Gavel combines test, lint and fixture results in the terminal, exported reports and pull request summaries.";

const WORKFLOW = [
  {
    title: "Point to the problem in Chrome",
    body: "Select a page element and send a comment to a live Claude or Codex session. Capture a TODO with a screenshot when you want to track the fix.",
    example: "“The Save button disappears on small screens.”",
    href: "/docs/chrome-extension",
    action: "Connect the Chrome extension",
  },
  {
    title: "Share test slots across worktrees",
    body: "Set a limit for the machine and a smaller one for each repository. See which checks are running and which are waiting while agents work in parallel.",
    example: "gavel slots --project",
    href: "/docs/test-slots",
    action: "Set up test slots",
  },
  {
    title: "Verify the fix independently",
    body: "Attach the regression check to the TODO. Rerun it outside the coding session and inspect the verdict and the revision Gavel checked.",
    example: "gavel todos check 90ec80f0",
    href: "/docs/verify-todo",
    action: "Write a verification fixture",
  },
];

function ReviewWorkflow() {
  return (
    <Section id="workflow" eyebrow="Working with agents" title="From browser feedback" muted="to a verified fix.">
      <ol className="m-0 grid list-none gap-8 p-0 md:grid-cols-3">
        {WORKFLOW.map(({ title, body, example, href, action }, index) => (
          <li key={href} className="flex min-w-0 flex-col border-t border-night-control pt-5">
            <span className="font-mono text-sm text-night-green">0{index + 1}</span>
            <h3 className="mt-3 mb-0 text-heading text-night-text">{title}</h3>
            <p className="mt-3 mb-5 leading-relaxed text-night-muted">{body}</p>
            <div className="mt-auto flex min-h-20 items-center rounded-control bg-night-card px-4 py-3 font-mono text-sm text-night-text">{example}</div>
            <a className="mt-4 inline-flex min-h-11 items-center gap-2 text-sm font-semibold text-night-purple hover:text-night-text" href={withBase(href)}>
              {action} <UiArrowRight className="size-4" />
            </a>
          </li>
        ))}
      </ol>
    </Section>
  );
}

function HowItWorks() {
  return (
    <Section
      id="how-it-works"
      eyebrow="How it works"
      title="Every runner feeds one report."
      muted="Read it in your terminal, a browser or the PR."
      intro={
        <>
          Run <Flag>gavel test --lint --fixtures</Flag> in a trusted repository to include tests, enabled linters and fixtures.
          Use <Flag>--changed</Flag> to focus on edits or <Flag>--failed</Flag> to rerun failures.
        </>
      }
    >
      <DiagramFrame className="hidden md:block" src={withBase("/diagrams/how-gavel-works.html")} width={1200} title={DIAGRAM_TITLE} />
      <DiagramFrame className="md:hidden" src={withBase("/diagrams/how-gavel-works-narrow.html")} width={560} title={DIAGRAM_TITLE} />
    </Section>
  );
}

function Features() {
  return (
    <Section id="features" eyebrow="What it does" title="Run everything." muted="See only what's new.">
      <ul aria-label="Features" className="m-0 grid list-none gap-4 p-0 md:grid-cols-3">
        {FEATURES.map(({ title, body, href, icon: Icon, wide }) => (
          <li key={title} className={cn("m-0", wide && "md:col-span-2")}>
            <a
              href={withBase(href)}
              className="group block h-full rounded-card no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-night-purple"
            >
              <MagicCard className="h-full rounded-card">
                <div className="flex h-full flex-col gap-3 p-6">
                  <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-night-rail/15 text-night-purple">
                    <Icon className="h-5 w-5" />
                  </span>
                  <h3 className="m-0 text-heading text-night-text">{title}</h3>
                  <p className="m-0 leading-relaxed text-night-muted">{body}</p>
                  <span className="mt-auto inline-flex items-center gap-1.5 pt-2 text-sm font-medium text-night-purple">
                    Read the guide
                    <UiArrowRight className="h-4 w-4 transition-transform group-hover:translate-x-1" />
                  </span>
                </div>
              </MagicCard>
            </a>
          </li>
        ))}
      </ul>
    </Section>
  );
}

function CallToAction({ animate }: { animate: boolean }) {
  return (
    <section aria-labelledby="cta-title" className="mx-auto w-full max-w-6xl px-6 py-20 md:py-28">
      <div className="relative overflow-hidden rounded-3xl border border-night-edge bg-linear-to-br from-night-card to-night px-4 py-16 text-center sm:px-8">
        <div aria-hidden="true" className="pointer-events-none absolute -bottom-32 left-1/2 h-72 w-[640px] max-w-full -translate-x-1/2 rounded-full bg-night-rail-end/20 blur-[100px]" />
        <h2 id="cta-title" className="relative m-0 text-title text-night-text">
          Try it in your repository
        </h2>
        <p className="relative mx-auto mt-4 mb-0 max-w-xl text-lead text-night-muted">
          After installing Gavel, review the checks with <Flag>--dry-run</Flag>, then run them together.
        </p>
        <ReportCommand className="relative mx-auto mt-6" />
        <div className="relative mt-3 flex justify-center">
          <ShimmerButton href={withBase(QUICK_START)} className="text-base font-semibold">
            Run your first check
            <UiArrowRight className="h-4 w-4" />
          </ShimmerButton>
        </div>
        {animate ? <BorderBeam size={160} duration={12} colorFrom="var(--color-night-green)" colorTo="var(--color-night-rail)" /> : null}
      </div>
    </section>
  );
}

export function Landing() {
  const animate = !useReducedMotion();
  return (
    <MotionConfig reducedMotion="user">
      <div className="gavel-landing min-h-screen">
        <Hero animate={animate} />
        <ReviewWorkflow />
        <ToolStrip />
        <HowItWorks />
        <Features />
        <CallToAction animate={animate} />
      </div>
    </MotionConfig>
  );
}
