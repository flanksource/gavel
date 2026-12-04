import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { n as t, t as n } from "./jsx-runtime-x7lXiKn0.js";
import { P as r } from "./TabButton-CgBdXdFR.js";
import { T as i, w as a } from "./WorkloadPicker-DpURbLOB.js";
import { t as o } from "./FilterBar-3AMWUBdz.js";
import { t as s } from "./Properties-CQ8qhim8.js";
import { t as c } from "./DataTable-DWjhoO-N.js";
import { t as l } from "./Tabs-zxp9XZEf.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/page-runtime/0.1.8/b472628a835828d6b2128653a59de0e3e3d89f77b798bf4358d328025284f2d4/node_modules/@flanksource/page-runtime/src/host/activity-state.ts
var u = /* @__PURE__ */ e(t(), 1), d = () => ({
	current: null,
	previous: null
});
function f(e) {
	return {
		requests: e.records.length,
		transferredBytes: e.records.reduce((e, t) => e + (t.transferredBytes ?? 0), 0),
		unknownTransfers: e.records.filter((e) => e.transferredBytes === null).length,
		unknownCompiles: e.records.filter((e) => e.unavailable.includes("compile")).length,
		decodedBytes: e.records.reduce((e, t) => e + (t.decodedBytes ?? 0), 0),
		outputBytes: e.records.reduce((e, t) => e + (t.outputBytes ?? 0), 0),
		cacheHits: e.records.filter((e) => e.source === "cache").length,
		compileMs: e.records.reduce((e, t) => e + t.compileMs, 0) + e.tailwind.reduce((e, t) => e + t.durationMs, 0),
		readyMs: e.timeline.find((e) => e.phase === "ready")?.atMs ?? null,
		versions: e.runtime?.versions ?? {}
	};
}
function p(e) {
	let { message: t, state: n } = e;
	if (n.current && t.navigationStart < n.current.navigationStart) return n;
	let r = n.current?.id === t.load, i = r ? n.current : {
		id: t.load,
		navigationStart: t.navigationStart,
		records: [],
		timeline: [],
		tailwind: []
	}, a = new Set(i.records.map((e) => e.id)), o = {
		...i,
		records: [...i.records, ...t.records.filter((e) => !a.has(e.id))],
		timeline: t.timeline.length ? t.timeline : i.timeline,
		tailwind: [...i.tailwind, ...t.tailwind],
		...t.runtime ? { runtime: t.runtime } : {}
	}, s = o.timeline.find((e) => e.phase === "visible");
	return s && e.editStartedAt !== void 0 && e.editStartedAt < o.navigationStart && (o.editToVisibleMs = o.navigationStart + s.atMs - e.editStartedAt), {
		current: o,
		previous: r ? n.previous : n.current ? f(n.current) : n.previous
	};
}
function m(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e.records) if (n.package) {
		let r = Object.entries(e.runtime?.base ?? {}).find(([, e]) => new URL(e, n.url).pathname === new URL(n.url).pathname), i = r?.[0].startsWith("@") ? r[0].split("/").slice(0, 2).join("/") : r?.[0].split("/")[0], a = i ? e.runtime?.versions[i] : void 0, o = a && i ? i : n.package.name, s = a ?? n.package.version, c = `${o}@${s}`, l = t.get(c);
		l ? l.records.push(n) : t.set(c, {
			name: o,
			version: s,
			records: [n],
			base: !!r
		});
	}
	return [...t].map(([t, { name: n, version: r, records: i, base: a }]) => {
		let o = i[0], s = o.package;
		return {
			id: t,
			name: n,
			version: r,
			origin: o.origin ? o.origin.slice(0, o.origin.length - s.path.length) : "",
			files: new Set(i.map((e) => e.package.path)).size,
			transferredBytes: i.reduce((e, t) => e + (t.transferredBytes ?? 0), 0),
			unknownTransfers: i.filter((e) => e.transferredBytes === null).length,
			decodedBytes: i.reduce((e, t) => e + (t.decodedBytes ?? 0), 0),
			cacheRatio: i.filter((e) => e.source === "cache").length / i.length,
			role: e.runtime?.managed.includes(n) ? "managed library" : a ? "base set" : "additional package"
		};
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/page-runtime/0.1.8/b472628a835828d6b2128653a59de0e3e3d89f77b798bf4358d328025284f2d4/node_modules/@flanksource/page-runtime/src/host/RuntimeActivity.tsx
var h = n(), g = (e) => e === null ? "Unavailable" : a(e), _ = [
	{
		key: "kind",
		label: "Kind",
		render: (e, t) => /* @__PURE__ */ (0, h.jsx)(r, { children: t.kind })
	},
	{
		key: "url",
		label: "File",
		render: (e, t) => /* @__PURE__ */ (0, h.jsx)("span", {
			title: t.url,
			children: t.package ? `${t.package.name}@${t.package.version}/${t.package.path}` : new URL(t.url).pathname
		})
	},
	{
		key: "source",
		label: "Source"
	},
	{
		key: "transferredBytes",
		label: "Transferred",
		align: "right",
		render: (e, t) => g(t.transferredBytes)
	},
	{
		key: "decodedBytes",
		label: "Decoded",
		align: "right",
		render: (e, t) => g(t.decodedBytes)
	},
	{
		key: "outputBytes",
		label: "Output",
		align: "right",
		render: (e, t) => g(t.outputBytes)
	},
	{
		key: "totalMs",
		label: "Time",
		align: "right",
		render: (e, t) => i(t.totalMs)
	},
	{
		key: "status",
		label: "Status",
		align: "right"
	}
], v = [
	{
		key: "id",
		label: "Package"
	},
	{
		key: "role",
		label: "Runtime set",
		render: (e, t) => /* @__PURE__ */ (0, h.jsx)(r, { children: t.role })
	},
	{
		key: "origin",
		label: "Origin",
		render: (e, t) => /* @__PURE__ */ (0, h.jsx)("span", {
			title: t.origin,
			children: t.origin
		})
	},
	{
		key: "files",
		label: "Files",
		align: "right"
	},
	{
		key: "transferredBytes",
		label: "Transferred",
		align: "right",
		render: (e, t) => `${a(t.transferredBytes)}${t.unknownTransfers ? " + unknown" : ""}`
	},
	{
		key: "decodedBytes",
		label: "Decoded",
		align: "right",
		render: (e, t) => a(t.decodedBytes)
	},
	{
		key: "cacheRatio",
		label: "Cache hits",
		align: "right",
		render: (e, t) => `${Math.round(t.cacheRatio * 100)}%`
	}
];
function y({ activity: e, className: t = "" }) {
	let [n, r] = (0, u.useState)("summary"), i = (0, u.useMemo)(() => e.current ? m(e.current) : [], [e.current]);
	return /* @__PURE__ */ (0, h.jsxs)("section", {
		"aria-label": "Runtime activity",
		className: `flex min-h-0 flex-col overflow-hidden bg-background text-foreground ${t}`,
		children: [/* @__PURE__ */ (0, h.jsx)(l, {
			value: n,
			onChange: r,
			tabs: [
				{
					id: "libraries",
					label: "Libraries",
					count: i.length
				},
				{
					id: "requests",
					label: "Requests",
					count: e.current?.records.length ?? 0
				},
				{
					id: "timeline",
					label: "Timeline"
				},
				{
					id: "summary",
					label: "Summary"
				}
			]
		}), e.current ? /* @__PURE__ */ (0, h.jsxs)("div", {
			role: "tabpanel",
			"aria-label": n,
			className: "flex min-h-0 flex-1 flex-col overflow-hidden",
			children: [
				n === "libraries" && /* @__PURE__ */ (0, h.jsx)(c, {
					data: i,
					columns: v,
					virtualize: !0,
					getRowId: (e) => e.id,
					className: "min-h-0 flex-1"
				}),
				n === "requests" && /* @__PURE__ */ (0, h.jsx)(b, { load: e.current }, e.current.id),
				n === "timeline" && /* @__PURE__ */ (0, h.jsx)(x, { load: e.current }),
				n === "summary" && /* @__PURE__ */ (0, h.jsxs)("div", {
					className: "overflow-auto p-density-3",
					children: [
						/* @__PURE__ */ (0, h.jsx)(S, {
							title: "Current load",
							summary: f(e.current)
						}),
						e.current.runtime && /* @__PURE__ */ (0, h.jsx)(s, { items: [
							{
								key: "Import map",
								value: a(e.current.runtime.importMapBytes)
							},
							{
								key: "Scopes",
								value: e.current.runtime.scopes
							},
							{
								key: "Base set",
								value: e.current.runtime.base
							}
						] }),
						e.previous && /* @__PURE__ */ (0, h.jsx)(S, {
							title: "Previous load",
							summary: e.previous
						})
					]
				})
			]
		}) : /* @__PURE__ */ (0, h.jsx)("p", {
			className: "p-density-3 text-sm text-muted-foreground",
			children: "Waiting for runtime activity. Open a page to inspect its requests and rendering."
		})]
	});
}
function b({ load: e }) {
	let [t, n] = (0, u.useState)(""), [r, i] = (0, u.useState)(""), [a, l] = (0, u.useState)(""), [d, f] = (0, u.useState)(null), p = (0, u.useMemo)(() => e.records.filter((e) => (!t || e.kind === t) && (!r || e.package?.name === r) && (!a || e.source === a)), [
		e.records,
		t,
		r,
		a
	]);
	return /* @__PURE__ */ (0, h.jsxs)(h.Fragment, { children: [/* @__PURE__ */ (0, h.jsx)(o, {
		filters: [
			{
				kind: "enum",
				key: "kind",
				label: "Kind",
				value: t,
				options: [
					"",
					"frame",
					"src",
					"npm",
					"link",
					"static"
				].map((e) => ({
					value: e,
					label: e || "All kinds"
				})),
				onChange: n
			},
			{
				kind: "enum",
				key: "package",
				label: "Package",
				value: r,
				options: ["", ...new Set(e.records.flatMap((e) => e.package ? [e.package.name] : []))].map((e) => ({
					value: e,
					label: e || "All packages"
				})),
				onChange: i
			},
			{
				kind: "enum",
				key: "source",
				label: "Source",
				value: a,
				options: [
					"",
					"cache",
					"network",
					"compiled",
					"generated"
				].map((e) => ({
					value: e,
					label: e || "All sources"
				})),
				onChange: l
			}
		],
		className: "shrink-0 p-density-2"
	}), /* @__PURE__ */ (0, h.jsxs)("div", {
		className: "flex min-h-0 flex-1 overflow-hidden",
		children: [/* @__PURE__ */ (0, h.jsx)(c, {
			data: p,
			columns: _,
			virtualize: !0,
			getRowId: (e) => e.id,
			onRowClick: f,
			className: "min-h-0 min-w-0 flex-1"
		}), d && /* @__PURE__ */ (0, h.jsx)("aside", {
			"aria-label": "Request details",
			className: "w-80 shrink-0 overflow-auto border-l border-border p-density-3",
			children: /* @__PURE__ */ (0, h.jsx)(s, {
				items: Object.entries(d).map(([e, t]) => ({
					key: e,
					value: t
				})),
				valueClassName: "break-all"
			})
		})]
	})] });
}
function x({ load: e }) {
	let t = e.timeline.map((t, n) => ({
		name: t.phase,
		start: e.timeline[n - 1]?.atMs ?? 0,
		end: t.atMs,
		detail: i(t.atMs)
	})), n = e.tailwind.map((e) => ({
		name: `Tailwind ${e.kind}${e.cacheHit ? " (cache)" : ""}`,
		start: e.startMs,
		end: e.startMs + e.durationMs,
		detail: `${e.candidates} candidates · ${a(e.cssBytes)} · ${i(e.durationMs)}`
	})), r = Math.max(1, ...t.map((e) => e.end), ...n.map((e) => e.end));
	return /* @__PURE__ */ (0, h.jsxs)("div", {
		className: "overflow-auto p-density-3 text-sm",
		children: [
			/* @__PURE__ */ (0, h.jsx)("p", {
				className: "mb-density-2 text-muted-foreground",
				children: "Durations from navigation start. Bars show boot phases and Tailwind work."
			}),
			[...t, ...n].map((e, t) => /* @__PURE__ */ (0, h.jsxs)("div", {
				className: "grid grid-cols-[10rem_1fr_15rem] items-center gap-density-2 py-1",
				children: [
					/* @__PURE__ */ (0, h.jsx)("span", { children: e.name }),
					/* @__PURE__ */ (0, h.jsx)("div", {
						className: "h-3 rounded bg-muted",
						children: /* @__PURE__ */ (0, h.jsx)("div", {
							className: "h-full min-w-0.5 rounded bg-primary",
							style: {
								marginLeft: `${e.start / r * 100}%`,
								width: `${Math.max(.1, (e.end - e.start) / r * 100)}%`
							}
						})
					}),
					/* @__PURE__ */ (0, h.jsx)("span", {
						className: "text-right tabular-nums",
						children: e.detail
					})
				]
			}, t)),
			/* @__PURE__ */ (0, h.jsxs)("p", {
				className: "mt-density-3",
				children: ["Last edit → visible reload: ", e.editToVisibleMs === void 0 ? "No edit in this load" : i(e.editToVisibleMs)]
			})
		]
	});
}
function S({ title: e, summary: t }) {
	return /* @__PURE__ */ (0, h.jsxs)("div", {
		className: "mb-density-3",
		children: [/* @__PURE__ */ (0, h.jsx)("h3", {
			className: "mb-density-2 text-sm font-medium",
			children: e
		}), /* @__PURE__ */ (0, h.jsx)(s, { items: [
			{
				key: "Requests",
				value: t.requests
			},
			{
				key: "Transferred",
				value: `${a(t.transferredBytes)}${t.unknownTransfers ? ` + ${t.unknownTransfers} unavailable sizes` : ""}`
			},
			{
				key: "Decoded",
				value: a(t.decodedBytes)
			},
			{
				key: "Output",
				value: a(t.outputBytes)
			},
			{
				key: "Cache hits",
				value: `${t.cacheHits} / ${t.requests}`
			},
			{
				key: "Compile",
				value: `${i(t.compileMs)}${t.unknownCompiles ? ` + ${t.unknownCompiles} unavailable timings` : ""}`
			},
			{
				key: "Time to ready",
				value: t.readyMs === null ? "Pending" : i(t.readyMs)
			},
			...Object.entries(t.versions).map(([e, t]) => ({
				key: e,
				value: t
			}))
		] })]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/page-runtime/0.1.8/b472628a835828d6b2128653a59de0e3e3d89f77b798bf4358d328025284f2d4/node_modules/@flanksource/page-runtime/src/host/BuildLog.tsx
var C = (e) => `+${(e / 1e3).toFixed(2)}s`;
function w({ entries: e, live: t, startedAt: n, className: a = "" }) {
	let [o, s] = (0, u.useState)(() => Date.now());
	return (0, u.useEffect)(() => {
		if (!t) return;
		let e = setInterval(() => s(Date.now()), 100);
		return () => clearInterval(e);
	}, [t]), /* @__PURE__ */ (0, h.jsx)("ol", {
		role: "log",
		"aria-live": "polite",
		"aria-label": "Build log",
		className: `space-y-0.5 font-mono text-xs ${a}`,
		children: e.map((e, a) => {
			let s = e.durationMs === null && t && n !== void 0, c = e.durationMs ?? (s ? Math.max(0, o - n - e.offsetMs) : null);
			return /* @__PURE__ */ (0, h.jsxs)("li", {
				className: `grid grid-cols-[4.5rem_5.5rem_1fr_auto] items-baseline gap-2 ${e.error ? "text-destructive" : ""}`,
				children: [
					/* @__PURE__ */ (0, h.jsx)("span", {
						className: "tabular-nums text-muted-foreground",
						children: C(e.offsetMs)
					}),
					/* @__PURE__ */ (0, h.jsx)("span", { children: /* @__PURE__ */ (0, h.jsx)(r, { children: e.source }) }),
					/* @__PURE__ */ (0, h.jsxs)("span", {
						className: "min-w-0 break-words",
						children: [e.label, e.error ? `: ${e.error}` : ""]
					}),
					/* @__PURE__ */ (0, h.jsx)("span", {
						className: "tabular-nums text-muted-foreground",
						children: c === null ? "" : s ? `${i(c)}…` : i(c)
					})
				]
			}, a);
		})
	});
}
export { d as i, y as n, p as r, w as t };
