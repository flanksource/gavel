// @live
// How gavel works, for the landing page below md: the same story as
// how-gavel-works.tsx as a top-to-bottom flow, so labels stay legible at phone width.
// Render with: make diagrams (in docs/). Canvas width 560 is passed to DiagramFrame.
import type { ReactNode } from "react";
import { Arrow, Diagram } from "@flanksource/facet";
import {
  UiBeaker,
  UiBraces,
  UiFileJson,
  UiGavel,
  UiLogoEslint,
  UiLogoGithub,
  UiLogoGo,
  UiLogoJest,
  UiLogoMarkdown,
  UiLogoPlaywright,
  UiLogoRuff,
  UiLogoTypescript,
  UiLogoVitest,
  UiSealCheck,
  UiTerminal,
} from "@flanksource/clicky-ui/icons";
import { Card, Chip, Hub, Line, NIGHT, Output, Tile, Title, canvas, column, row } from "./night";

const flow = (color: string, strokeWidth = 2) => ({ color, strokeWidth, dashness: { animation: 1 } });

function Group({ label, color, children }: { label: string; color: string; children: ReactNode }) {
  return (
    <div style={column(10)}>
      <span style={{ fontFamily: '"Fira Code", ui-monospace, monospace', fontSize: 13, fontWeight: 600, letterSpacing: "0.14em", textTransform: "uppercase", color }}>{label}</span>
      <div style={{ ...row(14), flexWrap: "wrap" }}>{children}</div>
    </div>
  );
}

export default function HowGavelWorksNarrow() {
  return (
    <div style={{ ...canvas(560), padding: "40px 28px" }}>
      <Diagram className="relative">
        {(id) => (
          <div style={{ ...column(64), alignItems: "center" }}>
            <Card id={id("repo")} label="Your repo" color={NIGHT.text} width="100%">
              <div style={column(20)}>
                <Group label="Tests" color={NIGHT.green}>
                  <Tile icon={UiLogoGo} label="go test" color={NIGHT.green} logo size={44} labelSize={13} />
                  <Tile icon={UiBeaker} label="ginkgo" color={NIGHT.green} size={44} labelSize={13} />
                  <Tile icon={UiLogoJest} label="jest" color={NIGHT.green} logo size={44} labelSize={13} />
                  <Tile icon={UiLogoVitest} label="vitest" color={NIGHT.green} logo size={44} labelSize={13} />
                  <Tile icon={UiLogoPlaywright} label="playwright" color={NIGHT.green} logo size={44} labelSize={13} />
                </Group>
                <Group label="Linters" color={NIGHT.orange}>
                  <Tile icon={UiSealCheck} label="golangci-lint" color={NIGHT.orange} size={44} labelSize={13} />
                  <Tile icon={UiLogoRuff} label="ruff" color={NIGHT.orange} logo size={44} labelSize={13} />
                  <Tile icon={UiBraces} label="pyright" color={NIGHT.orange} size={44} labelSize={13} />
                  <Tile icon={UiLogoEslint} label="eslint" color={NIGHT.orange} logo size={44} labelSize={13} />
                  <Tile icon={UiLogoTypescript} label="tsc" color={NIGHT.orange} logo size={44} labelSize={13} />
                  <Chip size={13}>+4 more</Chip>
                </Group>
                <Group label="Fixtures" color={NIGHT.purple}>
                  <Tile icon={UiLogoMarkdown} label="markdown" color={NIGHT.purple} logo size={44} labelSize={13} />
                  <Line size={16}>Tables and command blocks with CEL assertions</Line>
                </Group>
              </div>
            </Card>

            <Hub id={id("gavel")} icon={UiGavel} width={320}>
              <div style={{ display: "flex", flexWrap: "wrap", justifyContent: "center", gap: 6 }}>
                <Chip color={NIGHT.text} size={13}>discover</Chip>
                <Chip color={NIGHT.text} size={13}>run in parallel</Chip>
                <Chip color={NIGHT.text} size={13}>merge</Chip>
              </div>
            </Hub>

            <Card id={id("report")} label="One report" color={NIGHT.text} width="100%">
              <Title size={18}>Every result, merged</Title>
              <div style={column(10)}>
                <Output icon={UiTerminal} title="Terminal" detail="One tree of results" size={16} />
                <Output icon={UiFileJson} title="JSON and HTML" detail="CI artifacts and replay" size={16} />
                <Output icon={UiLogoGithub} title="Pull request" detail="Sticky summary comment" size={16} />
              </div>
            </Card>

            <Arrow from={id("repo")} to={id("gavel")} startAnchor="bottom" endAnchor="top" path="straight" {...flow(NIGHT.green)} />
            <Arrow from={id("gavel")} to={id("report")} startAnchor="bottom" endAnchor="top" path="straight" {...flow(NIGHT.rail, 3)} />
          </div>
        )}
      </Diagram>
    </div>
  );
}
