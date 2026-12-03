// @live
// How gavel works, for the landing page at md and wider: fan-in / fan-out on the night theme.
// The test suites, linters and fixtures already in a repo feed gavel, which runs
// them in parallel and merges the results into one report.
// Render with: make diagrams (in docs/). Canvas width 1200 is passed to DiagramFrame.
import { Arrow, Diagram } from "@flanksource/facet";
import {
  UiCopy,
  UiFileJson,
  UiGavel,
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
  UiSealCheck,
  UiTerminal,
  UiBeaker,
  UiPencilSimpleLine,
} from "@flanksource/clicky-ui/icons";
import { Card, Chip, Hub, Line, NIGHT, Output, Tile, Title, canvas, column, row } from "./night";

const grid = (columns: number) => ({ display: "grid", gridTemplateColumns: `repeat(${columns}, minmax(0, 1fr))`, columnGap: 8, rowGap: 14 });
const flow = (color: string, strokeWidth = 2) => ({ color, strokeWidth, dashness: { animation: 1 } });

export default function HowGavelWorks() {
  return (
    <div style={{ ...canvas(1200), padding: "48px 40px" }}>
      <Diagram className="relative">
        {(id) => (
          <>
            <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
              <div style={column(34)}>
                <Card id={id("tests")} label="Tests" color={NIGHT.green} width={340}>
                  <Title>Your test suites, on their own engines</Title>
                  <div style={grid(3)}>
                    <Tile icon={UiLogoGo} label="go test" color={NIGHT.green} logo />
                    <Tile icon={UiBeaker} label="ginkgo" color={NIGHT.green} />
                    <Tile icon={UiLogoJest} label="jest" color={NIGHT.green} logo />
                    <Tile icon={UiLogoVitest} label="vitest" color={NIGHT.green} logo />
                    <Tile icon={UiLogoPlaywright} label="playwright" color={NIGHT.green} logo />
                  </div>
                </Card>
                <Card id={id("linters")} label="Linters" color={NIGHT.orange} width={340}>
                  <Title>Detected from your configs, run in parallel</Title>
                  <div style={grid(3)}>
                    <Tile icon={UiSealCheck} label="golangci-lint" color={NIGHT.orange} />
                    <Tile icon={UiLogoRuff} label="ruff" color={NIGHT.orange} logo />
                    <Tile icon={UiBraces} label="pyright" color={NIGHT.orange} />
                    <Tile icon={UiLogoEslint} label="eslint" color={NIGHT.orange} logo />
                    <Tile icon={UiLogoOxc} label="oxlint" color={NIGHT.orange} logo />
                    <Tile icon={UiLogoTypescript} label="tsc" color={NIGHT.orange} logo />
                    <Tile icon={UiPencilSimpleLine} label="vale" color={NIGHT.orange} />
                    <Tile icon={UiCopy} label="jscpd" color={NIGHT.orange} />
                    <Tile icon={UiKey} label="betterleaks" color={NIGHT.orange} />
                  </div>
                </Card>
                <Card id={id("fixtures")} label="Fixtures" color={NIGHT.purple} width={340}>
                  <div style={row(14)}>
                    <Tile icon={UiLogoMarkdown} label="markdown" color={NIGHT.purple} logo />
                    <div>
                      <Title>Checks written as documents</Title>
                      <Line>Tables and command blocks, verified with CEL assertions</Line>
                    </div>
                  </div>
                </Card>
              </div>

              <Hub id={id("gavel")} icon={UiGavel} width={300}>
                <div style={{ display: "flex", flexWrap: "wrap", justifyContent: "center", gap: 6 }}>
                  <Chip color={NIGHT.text}>discover</Chip>
                  <Chip color={NIGHT.text}>run in parallel</Chip>
                  <Chip color={NIGHT.text}>merge</Chip>
                </div>
                <div style={{ display: "flex", flexWrap: "wrap", justifyContent: "center", gap: 6 }}>
                  <Chip color={NIGHT.purple}>--changed</Chip>
                  <Chip color={NIGHT.purple}>--failed</Chip>
                  <Chip color={NIGHT.purple}>--baseline</Chip>
                </div>
              </Hub>

              <Card id={id("report")} label="One report" color={NIGHT.text} width={290}>
                <Title>Every result, merged</Title>
                <div style={column(10)}>
                  <Output icon={UiTerminal} title="Terminal" detail="One tree of results" />
                  <Output icon={UiFileJson} title="JSON and HTML" detail="CI artifacts and replay" />
                  <Output icon={UiLogoGithub} title="Pull request" detail="Sticky summary comment" />
                </div>
              </Card>
            </div>

            <Arrow from={id("tests")} to={id("gavel")} startAnchor="right" endAnchor={{ position: "left", offset: { y: -40 } }} {...flow(NIGHT.green)} />
            <Arrow from={id("linters")} to={id("gavel")} startAnchor="right" endAnchor="left" path="straight" {...flow(NIGHT.orange)} />
            <Arrow from={id("fixtures")} to={id("gavel")} startAnchor="right" endAnchor={{ position: "left", offset: { y: 40 } }} {...flow(NIGHT.purple)} />
            <Arrow from={id("gavel")} to={id("report")} startAnchor="right" endAnchor="left" path="straight" {...flow(NIGHT.rail, 3)} />
          </>
        )}
      </Diagram>
    </div>
  );
}
