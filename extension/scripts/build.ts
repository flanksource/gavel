import { execFileSync } from "node:child_process";
import { copyFile, mkdir, readFile, rm } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { build } from "vite";
import { developmentAliases } from "./dependencies";
import { writeExtensionIcons } from "./extension-icons";
import { reactDevtoolsHookScript } from "./react-devtools-hook";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const args = process.argv.slice(2);
if (args.some(arg => arg !== "--dev" && arg !== "--dashboard")) throw new Error("Usage: build.ts [--dev] [--dashboard]");
const alias = args.includes("--dev") ? developmentAliases(root) : [];
const define = { "process.env.NODE_ENV": JSON.stringify("production") };
const dashboard = args.includes("--dashboard");
const outDir = resolve(root, dashboard ? "../.tmp/dashboard-extension" : "dist");
await rm(outDir, { recursive: true, force: true });
await mkdir(outDir, { recursive: true });

await build({
  configFile: false, root, publicDir: false, logLevel: "warn",
  define,
  resolve: { dedupe: ["react", "react-dom"], alias },
  build: {
    outDir, emptyOutDir: false, sourcemap: true,
    lib: { entry: resolve(root, "src/grabber.ts"), name: "GavelGrabber", formats: ["iife"], fileName: () => "grabber.js" },
    rolldownOptions: { output: { codeSplitting: false } },
  },
});
const hook = `(function () {\n${reactDevtoolsHookScript(root)}\n})`;
for (const entry of ["background", "bridge", "early", "hub-worker"]) {
  await build({
    configFile: false, root, publicDir: false, logLevel: "warn",
    define: entry === "early" ? { ...define, __INSTALL_REACT_DEVTOOLS_HOOK__: hook } : define,
    resolve: { dedupe: ["react", "react-dom"], alias },
    build: { outDir, emptyOutDir: false, sourcemap: true, lib: { entry: resolve(root, `src/${entry}.ts`), name: `GavelGrabber_${entry.replaceAll("-", "_")}`, formats: ["iife"], fileName: () => `${entry}.js` } },
  });
}
await build({
  configFile: false, root: resolve(root, "src"), base: "./", publicDir: false, logLevel: "warn",
  plugins: [react(), tailwindcss()],
  define,
  resolve: { dedupe: ["react", "react-dom"], alias },
  build: {
    outDir, emptyOutDir: false, sourcemap: true,
    rolldownOptions: { input: Object.fromEntries(["popup", "panel", "todo-relay"].map(page => [page, resolve(root, `src/${page}.html`)])) },
  },
});
const worker = await readFile(resolve(outDir, "background.js"), "utf8");
if (worker.includes("process.env.NODE_ENV")) throw new Error("The Chrome service worker still references the Node environment");
await copyFile(resolve(root, "src/manifest.json"), resolve(outDir, "manifest.json"));
await writeExtensionIcons(outDir);
if (dashboard) {
  const review = resolve(root, "../pr/ui/public/review");
  await mkdir(review, { recursive: true });
  await rm(resolve(review, "assets"), { recursive: true, force: true });
  const archive = resolve(review, "gavel-extension.zip");
  await rm(archive, { force: true });
  execFileSync("zip", ["-q", "-r", archive, ".", "-x", "*.map"], { cwd: outDir });
  await build({
    configFile: false, root, publicDir: false, define,
    resolve: { dedupe: ["react", "react-dom"], alias },
    build: {
      outDir: review, emptyOutDir: false,
      lib: { entry: resolve(root, "src/bookmarklet.ts"), name: "GavelWebsite", formats: ["iife"], fileName: () => "bookmarklet.js" },
      rolldownOptions: { output: { codeSplitting: false } },
    },
  });
  await build({
    configFile: false, root: resolve(root, "src"), publicDir: false, base: "./", define,
    plugins: [react(), tailwindcss()],
    resolve: { dedupe: ["react", "react-dom"], alias },
    build: { outDir: review, emptyOutDir: false, rolldownOptions: { input: resolve(root, "src/web.html") } },
  });
} else console.log(`Gavel extension built. Load unpacked from ${outDir}`);
