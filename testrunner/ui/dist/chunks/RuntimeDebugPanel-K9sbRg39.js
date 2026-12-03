import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { n as t, t as n } from "./jsx-runtime-x7lXiKn0.js";
import { t as r } from "./Tabs-zxp9XZEf.js";
import { n as i, t as a } from "./BuildLog-BbPgoy2x.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/page-runtime/0.1.8/b472628a835828d6b2128653a59de0e3e3d89f77b798bf4358d328025284f2d4/node_modules/@flanksource/page-runtime/src/host/build-log.ts
var o = /* @__PURE__ */ e(t(), 1);
function s({ steps: e, load: t }) {
	let n = e[0]?.at;
	if (n === void 0) {
		if (t) throw Error(`buildLog: load ${t.id} has activity but no recorded build steps to time it against`);
		return [];
	}
	let r = e.map((t, r) => {
		let i = e[r + 1];
		return {
			label: t.label,
			source: t.source,
			offsetMs: t.at - n,
			durationMs: t.error ? 0 : i ? i.at - t.at : null,
			...t.error ? { error: t.error } : {}
		};
	});
	if (t && t.navigationStart >= n) {
		let e = t.navigationStart - n;
		t.timeline.forEach((n, i) => r.push({
			label: n.phase,
			source: "timeline",
			offsetMs: e + n.atMs,
			durationMs: n.atMs - (t.timeline[i - 1]?.atMs ?? 0)
		}));
		for (let n of t.tailwind) r.push({
			label: `Tailwind ${n.kind}${n.cacheHit ? " (cache)" : ""}`,
			source: "tailwind",
			offsetMs: e + n.startMs,
			durationMs: n.durationMs
		});
	}
	return r.sort((e, t) => e.offsetMs - t.offsetMs);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/page-runtime/0.1.8/b472628a835828d6b2128653a59de0e3e3d89f77b798bf4358d328025284f2d4/node_modules/@flanksource/page-runtime/src/host/RuntimeDebugPanel.tsx
var c = n();
function l({ source: e, page: t, origin: n }) {
	let l = (0, o.useSyncExternalStore)(e.subscribe, e.getSnapshot, e.getSnapshot), [u, d] = (0, o.useState)("activity");
	return /* @__PURE__ */ (0, c.jsxs)("section", {
		"aria-label": `Runtime diagnostics: ${t}`,
		className: "flex min-h-0 flex-1 flex-col overflow-hidden",
		children: [
			/* @__PURE__ */ (0, c.jsxs)("div", {
				className: "flex flex-wrap items-center gap-density-2 border-b border-border px-density-3 py-density-2 text-xs",
				children: [
					/* @__PURE__ */ (0, c.jsx)("strong", { children: t }),
					/* @__PURE__ */ (0, c.jsx)("span", { children: l.status }),
					/* @__PURE__ */ (0, c.jsx)("span", {
						className: "break-all text-muted-foreground",
						children: n
					})
				]
			}),
			l.error && /* @__PURE__ */ (0, c.jsx)("p", {
				role: "alert",
				className: "shrink-0 px-density-3 py-density-2 text-sm text-destructive",
				children: l.error
			}),
			l.dropped > 0 && /* @__PURE__ */ (0, c.jsxs)("p", {
				className: "px-density-3 text-xs text-muted-foreground",
				children: [l.dropped, " older requests dropped from this capture."]
			}),
			/* @__PURE__ */ (0, c.jsx)(r, {
				tabs: [{
					id: "activity",
					label: "Activity"
				}, {
					id: "build",
					label: "Build log"
				}],
				value: u,
				onChange: d
			}),
			u === "activity" ? /* @__PURE__ */ (0, c.jsx)(i, {
				activity: l.activity,
				className: "min-h-0 flex-1"
			}) : /* @__PURE__ */ (0, c.jsx)("div", {
				className: "min-h-0 flex-1 overflow-auto p-density-3",
				children: /* @__PURE__ */ (0, c.jsx)(a, {
					entries: s({
						steps: l.steps,
						load: l.activity.current
					}),
					live: !["ready", "failed"].includes(l.status),
					...l.steps[0] ? { startedAt: l.steps[0].at } : {}
				})
			})
		]
	});
}
export { l as default };
