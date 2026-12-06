import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { l as n } from "./ErrorDetails-B4m_whN0.js";
import { t as r } from "./jsx-runtime-C0KsAkZQ.js";
import { n as i } from "./UiClose-BzvHrl_N.js";
import { t as a } from "./button-n0Hr0htD.js";
import { n as o, t as s, u as c } from "./SegmentedControl-DrPy82tQ.js";
import { t as l } from "./ActionError-CQKo-Ffw.js";
import { i as u, s as d } from "./query-CXVHmDjT.js";
import { t as f } from "./MonacoProvider-DENikeWg.js";
import { t as p } from "./MonacoEditor-BunG9twB.js";
import { t as m } from "./editor.worker-BOzqziMS.js";
// src/components/conflictMarkers.ts
var h = /* @__PURE__ */ e(t(), 1), g = n(), _ = (e, t) => e === t || e.startsWith(`${t} `), v = [
	"<<<<<<<",
	"|||||||",
	">>>>>>>"
];
function y(e) {
	return e.split("\n").findIndex((e) => {
		let t = e.replace(/\r$/, "");
		return v.some((e) => _(t, e));
	}) + 1;
}
function b(e) {
	let t = [], n = null;
	return e.split("\n").forEach((e, r) => {
		let i = e.replace(/\r$/, "");
		if (!n) _(i, "<<<<<<<") && (n = {
			start: r,
			end: r,
			ours: [],
			theirs: [],
			section: "ours"
		});
		else if (n.section === "ours" && _(i, "|||||||")) n.section = "base", n.base = [];
		else if (n.section !== "theirs" && i === "=======") n.section = "theirs";
		else if (n.section === "theirs" && _(i, ">>>>>>>")) {
			let { section: e, ...i } = n;
			t.push({
				...i,
				end: r
			}), n = null;
		} else (n.section === "base" ? n.base : n[n.section]).push(e);
	}), t;
}
var x = (e, t) => t === "ours" ? e.ours : t === "theirs" ? e.theirs : [...e.ours, ...e.theirs];
function S(e, t, n) {
	let r = e.split("\n");
	return b(e).map((e, t) => ({
		block: e,
		index: t
	})).reverse().forEach(({ block: e, index: i }) => {
		(n === void 0 || n === i) && r.splice(e.start, e.end - e.start + 1, ...x(e, t));
	}), r.join("\n");
}
// src/components/RebaseConflictResolver.tsx
var C = /* @__PURE__ */ e(r(), 1), w = () => new m(), T = {
	go: "go",
	ts: "typescript",
	tsx: "typescript",
	js: "javascript",
	jsx: "javascript",
	mjs: "javascript",
	json: "json",
	yaml: "yaml",
	yml: "yaml",
	md: "markdown",
	mdx: "markdown",
	py: "python",
	sql: "sql",
	sh: "shell",
	css: "css",
	html: "html",
	xml: "xml",
	toml: "ini",
	mod: "go",
	rs: "rust",
	java: "java"
}, E = (e) => T[e.split(".").pop()?.toLowerCase() ?? ""] ?? "plaintext";
function D({ projectName: e, operation: t, busy: n, onClose: r, onResolved: s, onContinue: l, continueError: u }) {
	let [d, p] = (0, h.useState)([]), m = [...t.conflicts, ...d.filter((e) => !t.conflicts.includes(e))], [g, _] = (0, h.useState)(t.conflicts[0] ?? ""), v = t.conflicts.includes(g) ? g : t.conflicts[0] ?? g, [y, b] = (0, h.useState)({}), x = t.conflicts.length, S = t.strategy === "merge" ? "merge" : "rebase", T = async (e) => {
		p((t) => t.includes(e) ? t : [...t, e]), b(({ [e]: t, ...n }) => n), await s();
	};
	return /* @__PURE__ */ (0, C.jsx)(o, {
		open: !0,
		onClose: r,
		title: `Resolve ${S} conflicts`,
		size: "full",
		scrollBody: !1,
		className: "h-[min(56rem,90dvh)]",
		error: u?.message.split("\n")[0],
		confirmClose: Object.keys(y).length > 0 && { message: "Unsaved resolutions will be lost." },
		footer: /* @__PURE__ */ (0, C.jsxs)(C.Fragment, { children: [
			/* @__PURE__ */ (0, C.jsx)("span", {
				className: "mr-auto text-xs text-muted-foreground",
				role: "status",
				children: x > 0 ? `${x} conflicted ${x === 1 ? "path" : "paths"} left` : `All conflicts staged; continue to finish the ${S}.`
			}),
			/* @__PURE__ */ (0, C.jsx)(a, {
				variant: "ghost",
				onClick: r,
				children: "Close"
			}),
			/* @__PURE__ */ (0, C.jsxs)(a, {
				disabled: n || x > 0,
				loading: n,
				onClick: l,
				children: ["Continue ", S]
			})
		] }),
		children: /* @__PURE__ */ (0, C.jsx)(f, {
			getWorker: w,
			children: /* @__PURE__ */ (0, C.jsxs)("div", {
				className: "flex h-full min-h-0 flex-col gap-2 md:flex-row",
				children: [/* @__PURE__ */ (0, C.jsx)("ul", {
					"aria-label": "Conflicted paths",
					className: "flex shrink-0 flex-col gap-0.5 overflow-auto md:w-64",
					children: m.map((e) => {
						let n = !t.conflicts.includes(e);
						return /* @__PURE__ */ (0, C.jsx)("li", { children: /* @__PURE__ */ (0, C.jsxs)("button", {
							type: "button",
							"aria-current": e === v,
							onClick: () => _(e),
							title: e,
							className: `flex w-full min-w-0 items-center gap-1.5 rounded px-2 py-1 text-left font-mono text-xs ${e === v ? "bg-accent text-accent-foreground" : "hover:bg-muted"}`,
							children: [n ? /* @__PURE__ */ (0, C.jsx)(c, {
								className: "shrink-0 text-green-600",
								"aria-label": "staged"
							}) : /* @__PURE__ */ (0, C.jsx)(i, {
								className: "shrink-0 text-amber-600",
								"aria-label": "conflicted"
							}), /* @__PURE__ */ (0, C.jsx)("span", {
								className: "truncate",
								children: e
							})]
						}) }, e);
					})
				}), /* @__PURE__ */ (0, C.jsx)("div", {
					className: "flex min-h-0 min-w-0 flex-1 flex-col",
					children: v ? t.conflicts.includes(v) ? /* @__PURE__ */ (0, C.jsx)(A, {
						projectName: e,
						operation: t,
						path: v,
						draft: y[v],
						onDraft: (e) => b(({ [v]: t, ...n }) => e === void 0 ? n : {
							...n,
							[v]: e
						}),
						onSaved: () => T(v)
					}, v) : /* @__PURE__ */ (0, C.jsxs)("p", {
						role: "status",
						className: "text-sm text-muted-foreground",
						children: [v, " is resolved and staged."]
					}) : /* @__PURE__ */ (0, C.jsx)("p", {
						className: "text-sm text-muted-foreground",
						children: "No conflicted paths."
					})
				})]
			})
		})
	});
}
var O = 32;
function k(e) {
	return e.length > O ? `${e.slice(0, 31).trimEnd()}…` : e;
}
function A({ projectName: e, operation: t, path: n, draft: r, onDraft: i, onSaved: o }) {
	let [c, f] = (0, h.useState)("result"), m = `/api/projects/${encodeURIComponent(e)}/branch/rebase`, _ = (0, g.useQuery)({
		queryKey: [
			"projects",
			e,
			"rebase-conflict",
			t.id,
			n
		],
		queryFn: ({ signal: e }) => u({
			url: `${m}/conflict?${new URLSearchParams({
				worktree: t.worktree,
				operation: t.id,
				path: n
			})}`,
			signal: e,
			context: `Load conflict in ${n}`
		}),
		retry: !1,
		staleTime: Infinity,
		gcTime: 0
	}), v = (0, g.useMutation)({
		mutationFn: (e) => d({
			url: `${m}/resolve`,
			method: "POST",
			context: e.delete ? `Delete ${n}` : `Save ${n}`,
			body: {
				worktree: t.worktree,
				operation: t.id,
				path: n,
				...e
			}
		}),
		onSuccess: o
	});
	if (_.error) return /* @__PURE__ */ (0, C.jsx)(l, {
		error: _.error,
		title: `Could not load ${n}`
	});
	if (!_.data) return /* @__PURE__ */ (0, C.jsxs)("p", {
		role: "status",
		className: "text-sm text-muted-foreground",
		children: [
			"Loading ",
			n,
			"…"
		]
	});
	let { ours: x, theirs: w } = _.data, T = r ?? _.data.content, D = b(T), O = y(T), A = [
		{
			choice: "ours",
			label: `Use ${x.label}`
		},
		{
			choice: "theirs",
			label: `Use ${w.label}`
		},
		{
			choice: "both",
			label: "Use both"
		}
	], j = {
		ours: x,
		theirs: w,
		base: _.data.base
	};
	return /* @__PURE__ */ (0, C.jsxs)("div", {
		className: "flex min-h-0 min-w-0 flex-1 flex-col gap-2",
		children: [
			/* @__PURE__ */ (0, C.jsxs)("div", {
				className: "flex flex-wrap items-center gap-2",
				children: [/* @__PURE__ */ (0, C.jsx)(s, {
					"aria-label": "Conflict version",
					size: "sm",
					value: c,
					onChange: f,
					options: [
						{
							id: "result",
							label: "Result (editable)"
						},
						{
							id: "ours",
							label: `Ours · ${k(x.label)}`,
							title: `Ours · ${x.label}`,
							disabled: !x.present
						},
						{
							id: "theirs",
							label: `Theirs · ${k(w.label)}`,
							title: `Theirs · ${w.label}`,
							disabled: !w.present
						},
						{
							id: "base",
							label: "Base",
							disabled: !_.data.base.present
						}
					]
				}), /* @__PURE__ */ (0, C.jsxs)("span", {
					className: "ml-auto flex items-center gap-2",
					children: [
						/* @__PURE__ */ (0, C.jsx)(a, {
							variant: "ghost",
							size: "sm",
							disabled: r === void 0,
							onClick: () => i(void 0),
							children: "Reset"
						}),
						(!x.present || !w.present) && /* @__PURE__ */ (0, C.jsx)(a, {
							variant: "outline",
							size: "sm",
							disabled: v.isPending,
							onClick: () => v.mutate({ delete: !0 }),
							children: "Delete file"
						}),
						/* @__PURE__ */ (0, C.jsx)(a, {
							size: "sm",
							disabled: O > 0,
							loading: v.isPending,
							title: O > 0 ? `Conflict markers remain at line ${O}` : void 0,
							onClick: () => v.mutate({ content: T }),
							children: "Save and stage"
						})
					]
				})]
			}),
			v.error && /* @__PURE__ */ (0, C.jsx)(l, {
				error: v.error,
				title: `Could not resolve ${n}`
			}),
			c === "result" && D.length > 0 && /* @__PURE__ */ (0, C.jsxs)("div", {
				className: "flex flex-col gap-1 rounded-md border border-border p-2 text-xs",
				children: [/* @__PURE__ */ (0, C.jsxs)("div", {
					className: "flex flex-wrap items-center gap-1.5",
					children: [/* @__PURE__ */ (0, C.jsxs)("span", {
						className: "font-medium",
						children: [
							D.length,
							" conflict ",
							D.length === 1 ? "block" : "blocks",
							" · all:"
						]
					}), A.map(({ choice: e, label: t }) => /* @__PURE__ */ (0, C.jsx)(a, {
						variant: "outline",
						size: "sm",
						className: "h-6 px-1.5 text-xs",
						onClick: () => i(S(T, e)),
						children: t
					}, e))]
				}), /* @__PURE__ */ (0, C.jsx)("ol", {
					"aria-label": "Conflict blocks",
					className: "flex max-h-28 flex-col gap-1 overflow-auto",
					children: D.map((e, t) => /* @__PURE__ */ (0, C.jsxs)("li", {
						className: "flex flex-wrap items-center gap-1.5",
						children: [/* @__PURE__ */ (0, C.jsxs)("span", {
							className: "tabular-nums text-muted-foreground",
							children: [
								"Lines ",
								e.start + 1,
								"–",
								e.end + 1
							]
						}), A.map(({ choice: n, label: r }) => /* @__PURE__ */ (0, C.jsx)(a, {
							variant: "ghost",
							size: "sm",
							className: "h-6 px-1.5 text-xs",
							"aria-label": `${r} for lines ${e.start + 1}–${e.end + 1}`,
							onClick: () => i(S(T, n, t)),
							children: r
						}, n))]
					}, `${e.start}-${e.end}`))
				})]
			}),
			/* @__PURE__ */ (0, C.jsx)("div", {
				className: "min-h-0 min-w-0 flex-1",
				children: c === "result" ? /* @__PURE__ */ (0, C.jsx)(p, {
					value: T,
					onChange: i,
					language: E(n),
					path: `conflict://${t.id}/result/${n}`,
					height: "100%"
				}) : /* @__PURE__ */ (0, C.jsx)(p, {
					value: j[c].content,
					readOnly: !0,
					language: E(n),
					path: `conflict://${t.id}/${c}/${n}`,
					height: "100%"
				})
			})
		]
	});
}
export { D as RebaseConflictResolver };
