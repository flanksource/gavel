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
import { InstallCommand } from "./InstallCommand";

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

const TERMINAL: { command: string; note: string }[] = [
  { command: "gavel test", note: "finds Go, Ginkgo, Jest, Vitest and Playwright suites" },
  { command: "gavel lint --changed", note: "lints only the files you edited" },
  { command: 'gavel test --lint --format "json=tests.json,html=tests.html"', note: "tests and linters, one JSON and HTML report" },
  { command: "gavel test --failed", note: "replays the last failures" },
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
    title: "Every linter at once",
    body: "golangci-lint, ruff, pyright, eslint, oxlint, tsc, vale, jscpd and betterleaks run in parallel into one report.",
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
    title: "Markdown fixtures",
    body: "Tables and command blocks in a Markdown file become checks, verified with CEL assertions and optional AI review.",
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
  return <code className="rounded bg-night px-1 py-0.5 font-mono text-[0.85em] whitespace-nowrap text-night-purple">{children}</code>;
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

function Terminal({ animate }: { animate: boolean }) {
  return (
    <div className="relative mx-auto mt-16 w-full max-w-3xl overflow-hidden rounded-card border border-night-edge bg-night-card text-left shadow-[0_0_80px_-20px] shadow-night-rail/40">
      <div className="flex items-center gap-2 border-b border-night-edge px-4 py-3">
        <span className="h-2.5 w-2.5 rounded-full bg-night-edge" />
        <span className="h-2.5 w-2.5 rounded-full bg-night-edge" />
        <span className="h-2.5 w-2.5 rounded-full bg-night-edge" />
        <span className="ml-2 font-mono text-xs text-night-muted">gavel · your repo</span>
      </div>
      <pre className="m-0 overflow-x-auto bg-transparent p-5 font-mono text-[13px] leading-7 md:p-6">
        {TERMINAL.map(({ command, note }) => (
          <div key={command} className="mb-2 last:mb-0">
            <div className="text-night-text">
              <span aria-hidden="true" className="mr-2 text-night-green select-none">$</span>
              {command}
            </div>
            <div className="text-night-muted"># {note}</div>
          </div>
        ))}
      </pre>
      {animate ? <BorderBeam size={120} duration={10} borderWidth={1.5} /> : null}
    </div>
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
      <div className="relative mx-auto flex max-w-6xl flex-col items-center px-6 pt-16 pb-20 text-center md:pt-24 md:pb-28">
        <div className="mb-6 inline-flex rounded-full border border-night-edge bg-night-card/80 px-4 py-1.5 text-sm">
          <AnimatedShinyText>Open-source CLI for Go and TypeScript repos</AnimatedShinyText>
        </div>
        <h1 id="hero-title" className="m-0 max-w-4xl text-display text-balance text-night-text">
          One CLI for{" "}
          <span className="bg-linear-to-r from-night-rail to-night-rail-end bg-clip-text text-transparent">tests, linters and fixtures.</span>
        </h1>
        <p className="mt-6 mb-0 max-w-xl text-lead text-night-muted">
          gavel discovers the tests, linters and Markdown fixtures in Go and TypeScript repos, runs them with one command, and merges every result into one report.
        </p>
        <div className="mt-10 flex flex-wrap items-center justify-center gap-4">
          <ShimmerButton href={withBase(QUICK_START)} className="text-base font-semibold">
            Run your first test
            <UiArrowRight className="h-4 w-4" />
          </ShimmerButton>
          <a
            href={withBase("/docs/")}
            className="inline-flex min-h-12 items-center rounded-control border border-night-control px-6 py-3 text-base font-medium text-night-text no-underline transition-colors hover:border-night-purple hover:bg-night-card focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-night-purple"
          >
            Browse the docs
          </a>
        </div>
        <InstallCommand className="mt-8" />
        <Terminal animate={animate} />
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
  "How gavel works: the test suites, linters and Markdown fixtures in your repo feed gavel, which runs them in parallel and merges the results into one report for the terminal, JSON and HTML files, and the pull request summary.";

function HowItWorks() {
  return (
    <Section
      id="how-it-works"
      eyebrow="How it works"
      title="Every runner feeds one report."
      muted="Read it in your terminal, a browser or the PR."
      intro={
        <>
          gavel detects each framework and linter from the files already in your repo and runs them in parallel with their own engines. <Flag>--changed</Flag> and{" "}
          <Flag>--failed</Flag> narrow what runs; <Flag>--baseline</Flag> hides the problems you already had.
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
      <div className="relative overflow-hidden rounded-3xl border border-night-edge bg-linear-to-br from-night-card to-night px-8 py-16 text-center">
        <div aria-hidden="true" className="pointer-events-none absolute -bottom-32 left-1/2 h-72 w-[640px] max-w-full -translate-x-1/2 rounded-full bg-night-rail-end/20 blur-[100px]" />
        <h2 id="cta-title" className="relative m-0 text-title text-night-text">
          Two commands to your first report
        </h2>
        <p className="relative mx-auto mt-4 mb-0 max-w-xl text-lead text-night-muted">
          Install the binary with Go, then run <Flag>gavel test</Flag> from the root of your repo.
        </p>
        <div className="relative mt-8 flex justify-center">
          <ShimmerButton href={withBase(QUICK_START)} className="text-base font-semibold">
            Run your first test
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
        <ToolStrip />
        <HowItWorks />
        <Features />
        <CallToAction animate={animate} />
      </div>
    </MotionConfig>
  );
}
