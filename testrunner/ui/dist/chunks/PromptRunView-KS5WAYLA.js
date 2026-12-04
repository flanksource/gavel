import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { n as t, t as n } from "./jsx-runtime-x7lXiKn0.js";
import { t as r } from "./react-dom-Btt9x39b.js";
import { F as i, I as a, K as o, L as s, P as c, R as l, V as u, d, n as f, o as p, t as m } from "./TabButton-CgBdXdFR.js";
import { c as h, o as g, t as _ } from "./Icon-1TqAK9JI.js";
import { t as v } from "./UiEllipsis-CFi9j7JC.js";
import { Q as y, Z as b, a as x, ht as S, i as C, r as w, t as T, ut as E, y as D } from "./JsonSchemaForm-DGzvjgWs.js";
import { B as O, I as k, L as A, R as j, T as M, k as N, v as ee } from "./WorkloadPicker-DpURbLOB.js";
import { a as te, c as ne, r as P, s as re, t as F } from "./Markdown-DAMG-1X4.js";
import { a as ie, i as ae } from "./Properties-CQ8qhim8.js";
import { c as oe, d as se, l as ce, o as le, r as ue, t as de, u as fe } from "./DataTable-DWjhoO-N.js";
import { C as pe, S as me, d as he, f as ge, x as I, y as _e } from "./UiLogoHuggingface-BcHeZaOI.js";
import { A as ve, B as ye, Ct as L, D as be, F as xe, G as Se, I as Ce, J as we, K as Te, L as Ee, M as De, N as Oe, O as ke, P as Ae, Q as je, R as Me, St as Ne, Tt as Pe, U as Fe, W as Ie, X as Le, Y as Re, Z as ze, _t as Be, a as Ve, bt as He, ct as Ue, et as We, g as Ge, gt as Ke, j as qe, k as Je, n as Ye, q as Xe, r as Ze, rt as Qe, t as $e, tt as et, vt as tt, yt as nt, z as rt } from "./CopyButton-BWvdZDad.js";
import { $ as it, E as at, I as ot, Q as st, Z as ct, _t as lt, bt as ut, dt, et as ft, it as pt, pt as mt, vt as ht, xt as gt, yt as _t } from "./locations-C1R0_B7c.js";
import { t as vt } from "./UiWarningTriangle-BAtZESM7.js";
import { o as yt } from "./Callout-DQqTF-7v.js";
import { l as bt, o as xt, s as St, t as Ct } from "./CodeDiff-DOcAen9V.js";
import { a as wt, t as R } from "./CodeBlock-ob_Vsg7z.js";
import { n as Tt } from "./Switch-CvVeI_VF.js";
import { n as Et, r as Dt } from "./ObjectGraph-WqYaNKUb.js";
import { a as z, t as B } from "./button-C_EhpA5z.js";
import { a as Ot, c as kt, d as V, f as At, h as jt, i as Mt, l as Nt, m as Pt, n as Ft, o as It, p as Lt, r as Rt, s as zt, u as Bt } from "./ContextMeter.model-DGAiYgTx.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/KeyValueList.js
var H = n();
function Vt({ items: e, className: t, rowClassName: n, labelClassName: r, valueClassName: i, emptyMessage: a = "No details" }) {
	let o = e.filter((e) => !e.hidden);
	return o.length === 0 ? /* @__PURE__ */ (0, H.jsx)("div", {
		className: "text-sm text-muted-foreground",
		children: a
	}) : /* @__PURE__ */ (0, H.jsx)("dl", {
		className: z("divide-y divide-border rounded-md border border-border", t),
		children: o.map((e) => /* @__PURE__ */ (0, H.jsxs)("div", {
			className: z("grid grid-cols-[minmax(7rem,12rem)_minmax(0,1fr)] gap-density-3 px-density-3 py-density-2", n),
			children: [/* @__PURE__ */ (0, H.jsx)("dt", {
				className: z("text-xs font-medium text-muted-foreground", r),
				children: e.label
			}), /* @__PURE__ */ (0, H.jsx)("dd", {
				className: z("min-w-0 text-sm text-foreground", i),
				children: e.value
			})]
		}, e.key))
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/types.js
function Ht(e) {
	return e.type === "dynamic-tool";
}
function Ut(e) {
	return Ht(e) ? e.toolName : e.type.slice(5);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SpecRuntimeEditor.sandbox-model.js
var Wt = [
	"default",
	"acceptEdits",
	"auto",
	"bypassPermissions",
	"dontAsk",
	"plan"
];
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/lib/tokens.js
function U(e) {
	return e ? e >= 1e6 ? `${(e / 1e6).toFixed(1)}M` : e >= 1e3 ? `${Math.round(e / 1e3)}k` : String(e) : "";
}
function W(e) {
	return e < .01 ? `$${e.toFixed(4)}` : `$${e.toFixed(2)}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/session-cost.js
function Gt(e) {
	return e ? e.totalTokens ?? (e.inputTokens ?? 0) + (e.outputTokens ?? 0) + (e.reasoningTokens ?? 0) + (e.cacheReadTokens ?? 0) + (e.cacheWriteTokens ?? 0) : 0;
}
function G(e) {
	return e ? (e.inputCost ?? 0) + (e.outputCost ?? 0) + (e.reasoningCost ?? 0) + (e.cacheReadCost ?? 0) + (e.cacheWriteCost ?? 0) : 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.files.js
var K = /* @__PURE__ */ e(t(), 1), Kt = [{
	access: "read",
	label: "Read"
}, {
	access: "written",
	label: "Written"
}];
function qt({ files: e }) {
	let [t, n] = (0, K.useState)(() => /* @__PURE__ */ new Set(["written"])), r = Xt(e);
	if (!r.length) return /* @__PURE__ */ (0, H.jsx)("div", {
		className: "rounded-md border border-dashed border-border p-density-6 text-center text-sm text-muted-foreground",
		children: "No changed-file summary."
	});
	let i = Zt(r, t), a = (e) => n((t) => {
		let n = new Set(t);
		return n.delete(e) || n.add(e), n;
	});
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "flex h-full min-h-0 flex-col overflow-hidden rounded-lg border border-border bg-background",
		children: [/* @__PURE__ */ (0, H.jsxs)("div", {
			className: "flex shrink-0 items-center justify-between gap-density-2 border-b border-border bg-muted/30 px-density-3 py-density-2 text-xs text-muted-foreground",
			children: [/* @__PURE__ */ (0, H.jsxs)("span", { children: [i.reduce((e, t) => e + en(t), 0), " files"] }), /* @__PURE__ */ (0, H.jsx)("span", {
				role: "group",
				"aria-label": "File access filter",
				className: "flex gap-density-1",
				children: Kt.map(({ access: e, label: n }) => /* @__PURE__ */ (0, H.jsxs)("button", {
					type: "button",
					"aria-pressed": t.has(e),
					onClick: () => a(e),
					className: "rounded border border-border px-density-2 py-0.5 text-xs text-muted-foreground hover:bg-muted aria-pressed:bg-muted aria-pressed:text-foreground",
					children: [
						n,
						" ",
						/* @__PURE__ */ (0, H.jsx)("span", {
							className: "tabular-nums opacity-70",
							children: Qt(r, e)
						})
					]
				}, e))
			})]
		}), i.length ? /* @__PURE__ */ (0, H.jsx)(ee, {
			roots: i,
			ariaLabel: "Session files",
			getChildren: (e) => e.children,
			getKey: (e) => e.key,
			getAriaLabel: (e) => e.key,
			getSearchText: (e) => e.key,
			defaultOpen: () => !0,
			renderRow: ({ node: e, hasChildren: t }) => /* @__PURE__ */ (0, H.jsx)(Jt, {
				node: e,
				directory: t
			}),
			rowClass: (e) => z("group min-h-6 border-l-2 border-transparent py-0 pr-density-3 text-xs hover:border-primary/40 hover:bg-muted/40", !e.children.length && $t(e) && "border-l-amber-500/60"),
			className: "min-h-0 flex-1 pb-1"
		}) : /* @__PURE__ */ (0, H.jsx)("div", {
			className: "p-density-4 text-center text-xs text-muted-foreground",
			children: "No files match the selected access filters."
		})]
	});
}
function Jt({ node: e, directory: t }) {
	let n = t ? te : tn(e.label);
	return /* @__PURE__ */ (0, H.jsxs)(H.Fragment, { children: [
		/* @__PURE__ */ (0, H.jsx)(_, {
			icon: n,
			className: z("size-4 shrink-0", t ? "text-sky-600 dark:text-sky-400" : "text-muted-foreground")
		}),
		/* @__PURE__ */ (0, H.jsx)("span", {
			className: z("min-w-0 flex-1 truncate", t ? "font-medium" : "font-mono"),
			children: e.label
		}),
		t ? null : /* @__PURE__ */ (0, H.jsx)(Yt, { node: e })
	] });
}
function Yt({ node: e }) {
	let t = e.items.some((e) => e.access === "read"), n = $t(e), r = t && n ? "RW" : n ? "W" : "R";
	return /* @__PURE__ */ (0, H.jsx)("span", {
		title: r === "RW" ? "Read and written" : r === "W" ? "Written" : "Read",
		className: z("w-6 shrink-0 text-right font-mono text-[11px] font-semibold", n ? "text-amber-600 dark:text-amber-400" : "text-muted-foreground"),
		children: r
	});
}
function Xt(e) {
	return [...(e?.read ?? []).map((e) => ({
		path: e,
		access: "read"
	})), ...(e?.written ?? []).map((e) => ({
		path: e,
		access: "written"
	}))];
}
function Zt(e, t) {
	let n = new Set(e.filter((e) => t.has(e.access)).map((e) => e.path)), r = e.filter((e) => n.has(e.path));
	return w(r, (e) => x(e.path, "/"), { compare: C });
}
function Qt(e, t) {
	return new Set(e.filter((e) => e.access === t).map((e) => e.path)).size;
}
function $t(e) {
	return e.items.some((e) => e.access === "written");
}
function en(e) {
	return e.children.length ? e.children.reduce((e, t) => e + en(t), 0) : 1;
}
function tn(e) {
	let t = e.toLowerCase().split(".").at(-1) ?? "";
	return ["md", "mdx"].includes(t) ? ze : ["json", "jsonl"].includes(t) ? je : [
		"csv",
		"xls",
		"xlsx"
	].includes(t) ? Le : [
		"png",
		"jpg",
		"jpeg",
		"gif",
		"svg",
		"webp"
	].includes(t) ? it : [
		"txt",
		"log",
		"rst"
	].includes(t) ? Et : [
		"ts",
		"tsx",
		"js",
		"jsx",
		"go",
		"py",
		"rs",
		"java",
		"css",
		"scss",
		"html",
		"yaml",
		"yml",
		"toml",
		"sh"
	].includes(t) ? wt : bt;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.plan.js
var nn = (0, K.lazy)(async () => ({ default: (await import("./MdxEditorField-DY2vTK4t.js")).MdxEditorField }));
function rn({ plan: e, onChange: t }) {
	let [n, r] = (0, K.useState)(!1), [i, a] = (0, K.useState)(e?.content ?? "");
	if ((0, K.useEffect)(() => a(e?.content ?? ""), [e?.content]), !e) return /* @__PURE__ */ (0, H.jsx)("div", {
		className: "rounded-md border border-dashed border-border p-density-6 text-center text-sm text-muted-foreground",
		children: "No plan metadata."
	});
	let o = (e) => {
		a(e), t?.(e);
	};
	return /* @__PURE__ */ (0, H.jsxs)("section", { children: [/* @__PURE__ */ (0, H.jsxs)("header", {
		className: "flex min-w-0 items-center gap-density-2 border-b border-border px-density-1 pb-density-2",
		children: [
			/* @__PURE__ */ (0, H.jsx)(_, {
				icon: Et,
				className: "size-4 shrink-0 text-muted-foreground"
			}),
			/* @__PURE__ */ (0, H.jsxs)("div", {
				className: "min-w-0 flex-1",
				children: [/* @__PURE__ */ (0, H.jsx)("div", {
					className: "truncate font-mono text-xs text-foreground",
					children: e.path || e.slug || "Session plan"
				}), /* @__PURE__ */ (0, H.jsxs)("div", {
					className: "text-[11px] text-muted-foreground",
					children: [
						e.events?.length ?? 0,
						" events",
						e.explicit ? " · explicit" : ""
					]
				})]
			}),
			/* @__PURE__ */ (0, H.jsxs)(B, {
				type: "button",
				variant: "ghost",
				size: "sm",
				"aria-label": n ? "Done editing plan" : "Edit plan",
				onClick: () => r((e) => !e),
				children: [/* @__PURE__ */ (0, H.jsx)(_, { icon: n ? l : S }), n ? "Done" : "Edit"]
			})
		]
	}), n ? /* @__PURE__ */ (0, H.jsx)("div", {
		className: "pt-density-3",
		children: /* @__PURE__ */ (0, H.jsx)(K.Suspense, {
			fallback: /* @__PURE__ */ (0, H.jsx)("textarea", {
				"aria-label": "Plan markdown",
				className: "min-h-80 w-full rounded-md border border-input bg-background p-density-2 font-mono text-sm",
				value: i,
				onChange: (e) => o(e.target.value)
			}),
			children: /* @__PURE__ */ (0, H.jsx)(nn, {
				value: i,
				onChange: o,
				"aria-label": "Plan markdown",
				toolbar: !0,
				headings: !0,
				lists: !0,
				links: !0,
				codeBlocks: !0,
				codeMirror: !0,
				className: "min-h-80"
			})
		})
	}) : i ? /* @__PURE__ */ (0, H.jsx)(F, {
		text: i,
		className: "px-density-1 py-density-4"
	}) : /* @__PURE__ */ (0, H.jsx)("div", {
		className: "p-density-6 text-center text-sm text-muted-foreground",
		children: "The plan is empty."
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/VerificationResults.js
var an = Ye();
function on(e) {
	return e.task_id ?? e.name;
}
function sn(e, t) {
	for (let n of e) {
		if (on(n) === t) return n;
		if (n.children) {
			let e = sn(n.children, t);
			if (e) return e;
		}
	}
	return null;
}
function cn({ report: e, done: t, title: n = null, className: r, adapters: i = an, emptyText: a = "No verification has run yet", selected: o, onSelect: s, activeAttempt: c, onAttemptChange: l, filters: u, onFiltersChange: d }) {
	let f = (0, K.useMemo)(() => e ? Ze(e) : [], [e]), [p, m] = (0, K.useState)(null), [h, g] = (0, K.useState)(() => ot()), [_, v] = (0, K.useState)(null), y = u !== void 0, b = y ? u : h, x = (e) => {
		y ? d?.(e) : g(e);
	}, S = o !== void 0, C = (0, K.useMemo)(() => p ? sn(f, p) : null, [f, p]), w = S ? o : C, T = (e) => {
		S ? s?.(e) : m(e ? on(e) : null);
	}, E = (0, K.useMemo)(() => at(f, b.status, b.framework), [f, b]), D = e?.started_at ? Date.parse(e.started_at) : void 0, O = e?.finished_at ? Date.parse(e.finished_at) : void 0, k = e && (e.reason || e.feedback) ? /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "shrink-0 space-y-2 border-b border-border px-3 py-2",
		children: [e.reason && /* @__PURE__ */ (0, H.jsx)("p", {
			className: "text-xs text-foreground",
			children: e.reason
		}), e.feedback && /* @__PURE__ */ (0, H.jsx)("pre", {
			className: "max-h-40 overflow-auto whitespace-pre-wrap rounded bg-muted p-2 font-mono text-[11px]",
			children: e.feedback
		})]
	}) : null;
	return !e || f.length === 0 ? /* @__PURE__ */ (0, H.jsxs)("div", {
		className: z("flex flex-col", r),
		children: [k, !k && /* @__PURE__ */ (0, H.jsx)("p", {
			className: "px-3 py-4 text-xs text-muted-foreground",
			children: a
		})]
	}) : /* @__PURE__ */ (0, H.jsxs)("div", {
		className: z("flex h-[30rem] min-h-80 flex-col", r),
		children: [k, /* @__PURE__ */ (0, H.jsx)(Ve, {
			className: "min-h-0 flex-1",
			tests: E,
			allTests: f,
			selected: w,
			filters: b,
			expandAll: _,
			done: t ?? e.state !== "running",
			status: { running: e.state === "running" },
			...e.state === "running" ? { statusText: "Running verification…" } : {},
			...D === void 0 ? {} : { startTime: D },
			...O === void 0 ? {} : { endTime: O },
			title: n,
			adapters: i,
			onSelect: T,
			...c === void 0 ? {} : { activeAttempt: c },
			...l ? { onAttemptChange: l } : {},
			onFiltersChange: x,
			onExpandAllChange: v
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.verification.js
function ln({ verifications: e }) {
	let [t, n] = (0, K.useState)(null);
	if (!e?.length) return /* @__PURE__ */ (0, H.jsx)("p", {
		className: "p-density-4 text-sm text-muted-foreground",
		children: "No verification has run yet."
	});
	let r = e.find((e) => `${e.sourceSessionId ?? ""}:${e.iteration}` === t) ?? e[e.length - 1];
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "flex h-full min-h-0 flex-col gap-density-3 p-density-3",
		children: [/* @__PURE__ */ (0, H.jsx)("div", {
			className: "flex shrink-0 flex-wrap gap-density-2",
			"aria-label": "Verification iterations",
			children: e.map(({ iteration: e, report: t, sourceSessionId: i }) => /* @__PURE__ */ (0, H.jsxs)("button", {
				type: "button",
				"aria-pressed": e === r.iteration && i === r.sourceSessionId,
				onClick: () => n(`${i ?? ""}:${e}`),
				className: "rounded border border-border px-density-2 py-1 text-xs text-foreground aria-pressed:bg-muted",
				children: [
					i ? `${i.slice(0, 8)} · ` : "",
					e,
					". ",
					t.kind,
					" · ",
					t.state
				]
			}, `${i ?? ""}:${e}`))
		}), /* @__PURE__ */ (0, H.jsx)(cn, {
			className: "min-h-0 flex-1",
			report: r.report,
			title: `${r.report.name || r.report.kind} · iteration ${r.iteration}`
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/tool-render/normalize.js
var un = /* @__PURE__ */ new Set(["output", "isError"]), dn = 4;
function fn(e) {
	return typeof e == "object" && !!e && !Array.isArray(e);
}
function pn(e) {
	if (!fn(e)) return !1;
	let t = Object.keys(e);
	return t.includes("output") && t.every((e) => un.has(e));
}
function mn(e) {
	let t = e.trim();
	if (!t.startsWith("{") && !t.startsWith("[")) return null;
	try {
		return { parsed: JSON.parse(t) };
	} catch {
		return null;
	}
}
function hn(e) {
	let t = e, n = !1;
	for (let e = 0; e < dn; e += 1) if (pn(t)) t.isError === !0 && (n = !0), t = t.output;
	else if (typeof t == "string") {
		let e = mn(t);
		if (!e) return {
			value: t,
			isError: n,
			text: t
		};
		t = e.parsed;
	} else break;
	return {
		value: t,
		isError: n
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/tool-render/adapter.js
var gn = class e {
	adapters;
	options;
	byName;
	constructor(e = [], t = {}) {
		this.adapters = e, this.options = t, this.byName = new Map((t.tools ?? []).map((e) => [e.name, e]));
	}
	tool(e) {
		return this.byName.get(e);
	}
	with(t) {
		return new e(this.adapters, {
			...this.options,
			...t
		});
	}
	resolve(e, t) {
		for (let n of this.adapters) {
			let r = t === "summary" ? n.renderSummary : t === "input" ? n.renderInput : n.renderOutput;
			if (r && n.match(e)) return r(e);
		}
		return null;
	}
	resolveSummary(e) {
		return this.resolve(e, "summary");
	}
	resolveInput(e) {
		return this.resolve(e, "input");
	}
	resolveOutput(e) {
		return this.resolve(e, "output");
	}
};
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/tool-render/schema.js
function _n(e) {
	let { type: t } = e;
	if (typeof t == "string") return t;
	if (Array.isArray(t)) return t.find((e) => e !== "null");
}
function vn(e) {
	let t = e["x-enum-labels"];
	return t && Object.keys(t).length > 0 ? t : void 0;
}
function yn(e) {
	let t = e?.properties;
	if (!t) return {};
	let n = new Set(e?.required ?? []), r = e?.["x-order"] ?? [], i = {};
	return Object.entries(t).forEach(([e, t], a) => {
		let o = r.indexOf(e), s = _n(t), c = vn(t);
		i[e] = {
			key: e,
			label: t.title ?? e,
			required: n.has(e),
			order: o >= 0 ? o : r.length + a,
			...t.description ? { description: t.description } : {},
			...s ? { type: s } : {},
			...t.format ? { format: t.format } : {},
			...c ? { enumLabels: c } : {}
		};
	}), i;
}
function bn(e, t) {
	return [...e].sort((e, n) => {
		let r = t[e]?.order, i = t[n]?.order;
		return r === void 0 && i === void 0 ? 0 : r === void 0 ? 1 : i === void 0 ? -1 : r - i;
	});
}
function xn(e) {
	if (!e) return;
	let t = e.properties?.data;
	return t?.items ? t.items : e.items;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/tool-render/ToolParams.js
var Sn = 200, Cn = /* @__PURE__ */ new Set([
	"markdown",
	"formula",
	"frontmatter",
	"patch",
	"diff",
	"draft",
	"expr",
	"expression",
	"file",
	"content",
	"body",
	"source",
	"sql",
	"query",
	"yaml",
	"json",
	"template",
	"script",
	"command"
]), wn = {
	sql: "sql",
	query: "sql",
	yaml: "yaml",
	json: "json",
	markdown: "markdown",
	frontmatter: "yaml",
	patch: "diff",
	diff: "diff",
	script: "bash",
	command: "bash"
};
function Tn(e) {
	return wn[e.toLowerCase()] ?? "text";
}
function En(e) {
	return typeof e == "object" && !!e && !Array.isArray(e);
}
function Dn(e) {
	return typeof e == "string" || typeof e == "number" || typeof e == "boolean";
}
function On({ items: e }) {
	return /* @__PURE__ */ (0, H.jsx)("span", {
		className: "flex flex-wrap gap-1",
		children: e.map((e, t) => /* @__PURE__ */ (0, H.jsx)("span", {
			className: "rounded border border-border bg-muted/40 px-1.5 py-0.5 text-[11px] text-foreground",
			children: String(e)
		}, `${String(e)}-${t}`))
	});
}
function kn({ fieldKey: e, value: t, field: n }) {
	if (typeof t == "boolean") return /* @__PURE__ */ (0, H.jsx)(_, {
		icon: t ? l : _t,
		title: String(t),
		className: z("size-3.5", t ? "text-emerald-600" : "text-muted-foreground")
	});
	if (typeof t == "number") return /* @__PURE__ */ (0, H.jsx)("span", {
		className: "tabular-nums",
		children: t
	});
	if (typeof t == "string") {
		let r = n?.enumLabels?.[t];
		return r ? /* @__PURE__ */ (0, H.jsxs)("span", { children: [
			r,
			" ",
			/* @__PURE__ */ (0, H.jsxs)("span", {
				className: "text-muted-foreground",
				children: [
					"(",
					t,
					")"
				]
			})
		] }) : Cn.has(e.toLowerCase()) || t.length > Sn || t.includes("\n") ? /* @__PURE__ */ (0, H.jsx)("div", {
			className: "overflow-x-auto",
			children: /* @__PURE__ */ (0, H.jsx)(R, {
				bare: !0,
				language: Tn(e),
				source: t
			})
		}) : /* @__PURE__ */ (0, H.jsx)("span", {
			className: "whitespace-pre-wrap break-words",
			children: t
		});
	}
	return Array.isArray(t) ? t.every(Dn) ? /* @__PURE__ */ (0, H.jsx)(On, { items: t }) : /* @__PURE__ */ (0, H.jsx)(N, {
		data: t,
		defaultOpenDepth: 0
	}) : En(t) ? /* @__PURE__ */ (0, H.jsx)(N, {
		data: t,
		defaultOpenDepth: 0
	}) : /* @__PURE__ */ (0, H.jsx)("span", {
		className: "text-muted-foreground",
		children: "—"
	});
}
function An(e, t) {
	return bn(Object.keys(e).filter((t) => {
		let n = e[t];
		return n != null && n !== "";
	}), t).map((n) => {
		let r = t[n];
		return {
			key: n,
			label: /* @__PURE__ */ (0, H.jsx)("span", {
				className: "font-mono text-[11px]",
				title: r?.description ?? n,
				children: r?.label ?? n
			}),
			value: /* @__PURE__ */ (0, H.jsx)(kn, {
				fieldKey: n,
				value: e[n],
				field: r
			})
		};
	});
}
function jn({ input: e, schema: t, emptyMessage: n = "No parameters", className: r }) {
	if (e == null) return /* @__PURE__ */ (0, H.jsx)("div", {
		className: z("text-xs text-muted-foreground", r),
		children: n
	});
	if (!En(e)) return /* @__PURE__ */ (0, H.jsx)("div", {
		className: z("text-xs text-foreground", r),
		children: /* @__PURE__ */ (0, H.jsx)(kn, {
			fieldKey: "input",
			value: e
		})
	});
	let i = An(e, yn(t));
	return i.length === 0 ? /* @__PURE__ */ (0, H.jsx)("div", {
		className: z("text-xs text-muted-foreground", r),
		children: n
	}) : /* @__PURE__ */ (0, H.jsx)(Vt, {
		items: i,
		className: z("text-xs", r),
		rowClassName: "px-density-2 py-density-1",
		valueClassName: "text-xs",
		emptyMessage: n
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/tool-render/shape.js
var Mn = 50, Nn = 8, Pn = 80, Fn = [
	"id",
	"code",
	"name",
	"title"
];
function In(e) {
	return typeof e == "object" && !!e && !Array.isArray(e);
}
function Ln(e) {
	return e.every(In) ? e : null;
}
function Rn(e, t) {
	let n = e[t];
	return typeof n == "number" ? n : void 0;
}
function zn(e) {
	let t = In(e.page) ? e.page : e, n = Rn(t, "limit"), r = Rn(t, "offset"), i = Rn(t, "total");
	return n === void 0 && r === void 0 && i === void 0 ? null : {
		...n === void 0 ? {} : { limit: n },
		...r === void 0 ? {} : { offset: r },
		...i === void 0 ? {} : { total: i }
	};
}
function Bn(e) {
	if (e == null) return { shape: "empty" };
	if (typeof e == "string") return e.trim() === "" ? { shape: "empty" } : {
		shape: "scalar",
		value: e
	};
	if (typeof e == "number" || typeof e == "boolean") return {
		shape: "scalar",
		value: e
	};
	if (Array.isArray(e)) return e.length === 0 ? { shape: "empty" } : {
		shape: "list",
		items: e,
		rows: Ln(e)
	};
	if (!In(e)) return { shape: "empty" };
	let t = Object.keys(e);
	if (t.length === 0) return { shape: "empty" };
	let n = e.data;
	if (Array.isArray(n)) {
		let t = zn(e);
		return t ? {
			shape: "paged",
			items: n,
			rows: Ln(n),
			page: t
		} : {
			shape: "list",
			items: n,
			rows: Ln(n)
		};
	}
	return t.every((t) => typeof e[t] == "number") ? {
		shape: "counts",
		record: e
	} : {
		shape: "record",
		record: e
	};
}
function Vn(e) {
	if (e == null) return "";
	if (typeof e == "string") return e;
	if (typeof e == "number" || typeof e == "boolean") return String(e);
	let t = JSON.stringify(e) ?? "";
	return t.length > Pn ? `${t.slice(0, Pn)}…` : t;
}
function Hn(e, t) {
	return t?.format === "date-time" || t?.format === "date" || /(_at|At|date|Date)$/.test(e);
}
function Un(e) {
	let t = Fn.indexOf(e);
	return t >= 0 ? t : Fn.length;
}
function Wn(e, t = {}) {
	let n = t.fields ?? {}, r = t.max ?? Nn, i = [];
	for (let t of e.slice(0, Mn)) for (let e of Object.keys(t)) i.includes(e) || i.push(e);
	return i.sort((e, t) => Un(e) - Un(t)).slice(0, r).map((t) => {
		let r = n[t], i = Hn(t, r), a = e.every((e) => e[t] === void 0 || typeof e[t] == "number");
		return {
			key: t,
			label: r?.label ?? t,
			...i ? { kind: "timestamp" } : { render: (e) => Vn(e) },
			...a ? { align: "right" } : {}
		};
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/tool-render/ToolValue.js
var Gn = 25, Kn = [
	"name",
	"title",
	"code",
	"reference"
], qn = [
	"id",
	"code",
	"key"
];
function Jn(e, t) {
	for (let n of t) {
		let t = e[n];
		if (typeof t == "string" && t.trim() !== "") return {
			key: n,
			value: t
		};
	}
	return null;
}
function Yn({ rows: e, fields: t, maxRows: n, page: r }) {
	let i = e.slice(0, n), a = r?.total ?? e.length, o = i.length < e.length || a > e.length;
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "space-y-1",
		children: [/* @__PURE__ */ (0, H.jsx)(de, {
			data: i,
			columns: Wn(e, { fields: t }),
			showGlobalFilter: !1,
			autoFilter: !1,
			scrollContainerClassName: "max-h-80",
			emptyMessage: "No rows"
		}), o && /* @__PURE__ */ (0, H.jsxs)("div", {
			className: "text-[11px] text-muted-foreground",
			children: [
				"Showing ",
				i.length,
				" of ",
				a
			]
		})]
	});
}
function Xn({ record: e }) {
	return /* @__PURE__ */ (0, H.jsx)("div", {
		className: "grid grid-cols-2 gap-density-2 sm:grid-cols-3",
		children: Object.entries(e).map(([e, t]) => /* @__PURE__ */ (0, H.jsxs)("div", {
			className: "rounded-md border border-border bg-muted/40 p-density-2",
			children: [/* @__PURE__ */ (0, H.jsx)("div", {
				className: "text-sm font-medium tabular-nums text-foreground",
				children: t
			}), /* @__PURE__ */ (0, H.jsx)("div", {
				className: "font-mono text-[11px] text-muted-foreground",
				children: e
			})]
		}, e))
	});
}
function Zn({ record: e, fields: t, entity: n, resolveEntityHref: r }) {
	let i = Jn(e, Kn), a = Jn(e, qn), o = n && a ? r?.(n, a.value) : void 0, s = new Set([i?.key, a?.key].filter((e) => !!e)), c = bn(Object.keys(e).filter((t) => {
		let n = e[t];
		return !s.has(t) && n != null && n !== "";
	}), t).map((n) => {
		let r = t[n];
		return {
			key: n,
			label: /* @__PURE__ */ (0, H.jsx)("span", {
				className: "font-mono text-[11px]",
				children: r?.label ?? n
			}),
			value: /* @__PURE__ */ (0, H.jsx)(kn, {
				fieldKey: n,
				value: e[n],
				field: r
			})
		};
	}), l = i?.value ?? a?.value;
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "space-y-1",
		children: [l && /* @__PURE__ */ (0, H.jsxs)("div", {
			className: "flex flex-wrap items-baseline gap-2",
			children: [o ? /* @__PURE__ */ (0, H.jsx)("a", {
				href: o,
				className: "text-sm font-medium text-foreground underline underline-offset-2",
				children: l
			}) : /* @__PURE__ */ (0, H.jsx)("span", {
				className: "text-sm font-medium text-foreground",
				children: l
			}), a && a.value !== l && /* @__PURE__ */ (0, H.jsx)("span", {
				className: "rounded border border-border bg-muted/40 px-1.5 py-0.5 font-mono text-[11px] text-muted-foreground",
				children: a.value
			})]
		}), c.length > 0 && /* @__PURE__ */ (0, H.jsx)(Vt, {
			items: c,
			className: "text-xs",
			rowClassName: "px-density-2 py-density-1",
			valueClassName: "text-xs"
		})]
	});
}
function Qn(e, t, n) {
	let { schema: r, entity: i, resolveEntityHref: a, emptyMessage: o = "No result" } = t;
	switch (e.shape) {
		case "empty": return /* @__PURE__ */ (0, H.jsx)("span", {
			className: "text-muted-foreground",
			children: o
		});
		case "scalar": return /* @__PURE__ */ (0, H.jsx)("p", {
			className: "whitespace-pre-wrap break-words text-sm text-foreground",
			children: String(e.value)
		});
		case "counts": return /* @__PURE__ */ (0, H.jsx)(Xn, { record: e.record });
		case "record": return /* @__PURE__ */ (0, H.jsx)(Zn, {
			record: e.record,
			fields: yn(r),
			...i ? { entity: i } : {},
			...a ? { resolveEntityHref: a } : {}
		});
		case "list":
		case "paged": return e.rows ? /* @__PURE__ */ (0, H.jsx)(Yn, {
			rows: e.rows,
			fields: yn(xn(r)),
			maxRows: n,
			...e.shape === "paged" ? { page: e.page } : {}
		}) : /* @__PURE__ */ (0, H.jsx)(kn, {
			fieldKey: "result",
			value: e.items
		});
	}
}
function $n(e) {
	let { value: t, isError: n, className: r, maxRows: i = Gn } = e, a = Bn(t);
	return n && a.shape !== "scalar" && a.shape !== "record" ? /* @__PURE__ */ (0, H.jsx)("div", {
		className: z("text-destructive", r),
		children: /* @__PURE__ */ (0, H.jsx)(N, {
			data: t,
			defaultOpenDepth: 1
		})
	}) : /* @__PURE__ */ (0, H.jsx)("div", {
		className: z(n ? "text-destructive" : void 0, r),
		children: Qn(a, e, i)
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/tool-render/ToolArgs.js
var er = 120;
function tr(e) {
	let t;
	if (typeof e == "string") t = e.replace(/\s+/g, " ").trim();
	else if (typeof e == "number" || typeof e == "boolean" || typeof e == "bigint") t = String(e);
	else {
		let n = JSON.stringify(e);
		if (n === void 0) throw Error(`Cannot render tool argument of type ${typeof e}.`);
		t = n;
	}
	return t.length > er ? `${t.slice(0, er)}…` : t;
}
function nr(e) {
	return e == null || e === "" ? [] : typeof e != "object" || Array.isArray(e) ? [{
		key: "input",
		value: tr(e)
	}] : Object.entries(e).flatMap(([e, t]) => t == null || t === "" ? [] : [{
		key: e,
		value: tr(t)
	}]);
}
function rr({ input: e }) {
	let t = nr(e);
	return t.length === 0 ? null : /* @__PURE__ */ (0, H.jsx)("span", {
		"data-slot": "tool-call-args",
		"data-testid": "tool-call-args",
		className: "min-w-0 flex-1 truncate font-mono text-xs",
		children: t.map((e) => /* @__PURE__ */ (0, H.jsxs)("span", {
			className: "[&:not(:first-child)]:ml-2",
			children: [/* @__PURE__ */ (0, H.jsx)("span", {
				className: "text-muted-foreground/60",
				children: e.key
			}), /* @__PURE__ */ (0, H.jsxs)("span", {
				className: "text-muted-foreground",
				children: [": ", e.value]
			})]
		}, e.key))
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/tool-render/summary.js
function ir(e) {
	return (0, K.createElement)(rr, { input: e.input });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/tool-render/known-tool-views.js
function ar(e) {
	return typeof e.input == "object" && e.input !== null && !Array.isArray(e.input) ? e.input : null;
}
function q(e, ...t) {
	for (let n of t) {
		let t = e[n];
		if (typeof t == "string" && t !== "") return t;
	}
	return "";
}
function or(e, t) {
	return Object.fromEntries(Object.entries(e).filter(([e, n]) => !t.includes(e) && n != null && n !== ""));
}
function sr({ ctx: e, consumed: t }) {
	let n = ar(e);
	if (!n) return null;
	let r = or(n, t);
	return Object.keys(r).length === 0 ? null : /* @__PURE__ */ (0, H.jsx)(jn, {
		input: r,
		...e.tool?.inputSchema ? { schema: e.tool.inputSchema } : {}
	});
}
function cr(e, t) {
	return typeof e.output == "string" ? /* @__PURE__ */ (0, H.jsx)("div", {
		"data-slot": t,
		children: /* @__PURE__ */ (0, H.jsx)(R, {
			bare: !0,
			language: "text",
			source: e.output
		})
	}) : e.defaultView;
}
function lr(e) {
	let t = ar(e);
	if (!t) return e.defaultView;
	let n = q(t, "command", "cmd");
	return n ? /* @__PURE__ */ (0, H.jsxs)("div", {
		"data-slot": "tool-render-shell-input",
		className: "space-y-1.5",
		children: [/* @__PURE__ */ (0, H.jsx)(R, {
			bare: !0,
			language: "bash",
			source: n
		}), /* @__PURE__ */ (0, H.jsx)(sr, {
			ctx: e,
			consumed: ["command", "cmd"]
		})]
	}) : e.defaultView;
}
function ur(e) {
	return cr(e, "tool-render-shell-output");
}
function dr(e) {
	return cr(e, "tool-render-text-output");
}
function fr(e) {
	if (typeof e.output != "string") return e.defaultView;
	let t = ar(e), n = t ? q(t, "file_path", "notebook_path", "path") : "", r = xt(n);
	return /* @__PURE__ */ (0, H.jsx)("div", {
		"data-slot": "tool-render-file-read",
		children: /* @__PURE__ */ (0, H.jsx)(R, {
			bare: !0,
			source: e.output,
			...r ? { language: r } : {}
		})
	});
}
function pr(e, t) {
	if (e === "Write") {
		let e = q(t, "content");
		return e ? [{
			original: "",
			modified: e
		}] : [];
	}
	if (e === "Edit" || e === "NotebookEdit") {
		let e = q(t, "old_string", "old_source"), n = q(t, "new_string", "new_source");
		return e || n ? [{
			original: e,
			modified: n
		}] : [];
	}
	return e !== "MultiEdit" || !Array.isArray(t.edits) ? [] : t.edits.flatMap((e) => {
		if (typeof e != "object" || !e || Array.isArray(e)) return [];
		let t = e, n = q(t, "old_string"), r = q(t, "new_string");
		return n || r ? [{
			original: n,
			modified: r
		}] : [];
	});
}
function mr(e) {
	let t = ar(e);
	if (!t) return e.defaultView;
	let n = q(t, "file_path", "notebook_path", "path"), r = e.toolName === "apply_patch" ? q(t, "patch") : "", i = pr(e.toolName, t);
	if (!r && i.length === 0) return e.defaultView;
	let a = xt(n);
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		"data-slot": "tool-render-file-edit",
		className: "space-y-1.5",
		children: [
			n && /* @__PURE__ */ (0, H.jsx)("div", {
				className: "truncate font-mono text-[11px] text-muted-foreground",
				children: n
			}),
			r ? /* @__PURE__ */ (0, H.jsx)(R, {
				bare: !0,
				language: "diff",
				source: r
			}) : i.map((e, t) => /* @__PURE__ */ (0, H.jsx)(Ct, {
				bare: !0,
				showLineNumbers: !1,
				original: e.original,
				modified: e.modified,
				...a ? { language: a } : {}
			}, t)),
			/* @__PURE__ */ (0, H.jsx)(sr, {
				ctx: e,
				consumed: [
					"file_path",
					"notebook_path",
					"path",
					"content",
					"old_string",
					"old_source",
					"new_string",
					"new_source",
					"edits",
					"patch"
				]
			})
		]
	});
}
function hr(e) {
	let t = ar(e);
	if (!t) return e.defaultView;
	let n = Array.isArray(t.plan) ? "plan" : Array.isArray(t.todos) ? "todos" : "";
	return n ? /* @__PURE__ */ (0, H.jsxs)("div", {
		"data-slot": "tool-render-plan",
		className: "space-y-1.5",
		children: [/* @__PURE__ */ (0, H.jsx)(sr, {
			ctx: e,
			consumed: [n]
		}), /* @__PURE__ */ (0, H.jsx)($n, {
			value: t[n],
			...e.options.maxRows === void 0 ? {} : { maxRows: e.options.maxRows }
		})]
	}) : e.defaultView;
}
function gr(e) {
	if (typeof e == "string") return e.trim() ? {
		heading: "",
		text: e.trim(),
		options: []
	} : null;
	if (typeof e != "object" || !e || Array.isArray(e)) return null;
	let t = e, n = q(t, "question", "text", "prompt", "label");
	if (!n) return null;
	let r = Array.isArray(t.options) ? t.options.flatMap((e) => {
		if (typeof e == "string") return e ? [{
			label: e,
			description: ""
		}] : [];
		if (typeof e != "object" || !e || Array.isArray(e)) return [];
		let t = e, n = q(t, "label", "value", "id");
		return n ? [{
			label: n,
			description: q(t, "description")
		}] : [];
	}) : [];
	return {
		heading: q(t, "header", "context", "description"),
		text: n,
		options: r
	};
}
function _r(e) {
	let t = ar(e);
	if (!t) return e.defaultView;
	let n = (Array.isArray(t.questions) ? t.questions : [t]).map(gr).filter((e) => e !== null);
	return n.length === 0 ? e.defaultView : /* @__PURE__ */ (0, H.jsx)("div", {
		"data-slot": "tool-render-question",
		className: "space-y-1.5",
		children: n.map((e, t) => /* @__PURE__ */ (0, H.jsxs)("div", {
			className: "rounded-md border border-sky-500/20 bg-sky-500/5 px-density-3 py-density-2",
			children: [
				e.heading && /* @__PURE__ */ (0, H.jsx)("div", {
					className: "text-[11px] font-medium uppercase text-muted-foreground",
					children: e.heading
				}),
				/* @__PURE__ */ (0, H.jsx)("div", {
					className: "whitespace-pre-wrap break-words text-sm text-foreground",
					children: e.text
				}),
				e.options.length > 0 && /* @__PURE__ */ (0, H.jsx)("div", {
					className: "mt-1.5 flex flex-wrap gap-1",
					children: e.options.map((e) => /* @__PURE__ */ (0, H.jsxs)("span", {
						className: "rounded border border-border bg-background px-1.5 py-0.5 text-[11px] text-muted-foreground",
						children: [/* @__PURE__ */ (0, H.jsx)("span", {
							className: "font-medium text-foreground",
							children: e.label
						}), e.description && /* @__PURE__ */ (0, H.jsx)("span", {
							className: "ml-1",
							children: e.description
						})]
					}, e.label))
				})
			]
		}, `${e.text}-${t}`))
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/tool-render/known-tools.js
var vr = /* @__PURE__ */ new Set([
	"Bash",
	"exec_command",
	"run_command",
	"shell"
]), yr = /* @__PURE__ */ new Set(["Read", "read_file"]), br = /* @__PURE__ */ new Set([
	"Write",
	"Edit",
	"MultiEdit",
	"NotebookEdit",
	"apply_patch"
]), xr = /* @__PURE__ */ new Set([
	"TodoWrite",
	"Plan",
	"update_plan"
]), Sr = /* @__PURE__ */ new Set(["AskUserQuestion", "request_user_input"]), Cr = /* @__PURE__ */ new Set([
	"Grep",
	"Glob",
	"ToolSearch",
	"WebFetch",
	"WebSearch",
	"list_dir",
	"web_search"
]), wr = [
	{
		id: "clicky:shell",
		match: (e) => vr.has(e.toolName),
		renderInput: lr,
		renderOutput: ur
	},
	{
		id: "clicky:file-read",
		match: (e) => yr.has(e.toolName),
		renderOutput: fr
	},
	{
		id: "clicky:file-edit",
		match: (e) => br.has(e.toolName),
		renderInput: mr
	},
	{
		id: "clicky:plan",
		match: (e) => xr.has(e.toolName),
		renderInput: hr
	},
	{
		id: "clicky:question",
		match: (e) => Sr.has(e.toolName),
		renderInput: _r
	},
	{
		id: "clicky:text-output",
		match: (e) => Cr.has(e.toolName),
		renderOutput: dr
	}
];
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/tool-render/defaults.js
function Tr(e) {
	return /* @__PURE__ */ (0, H.jsx)(jn, {
		input: e.input,
		...e.tool?.inputSchema ? { schema: e.tool.inputSchema } : {}
	});
}
function Er(e) {
	return /* @__PURE__ */ (0, H.jsx)($n, {
		value: e.output,
		isError: e.isError,
		...e.tool?.outputSchema ? { schema: e.tool.outputSchema } : {},
		...e.tool?.entity ? { entity: e.tool.entity } : {},
		...e.options.resolveEntityHref ? { resolveEntityHref: e.options.resolveEntityHref } : {},
		...e.options.maxRows === void 0 ? {} : { maxRows: e.options.maxRows }
	});
}
var Dr = [...wr, {
	id: "clicky:default",
	match: () => !0,
	renderSummary: (e) => ir(e),
	renderInput: Tr,
	renderOutput: Er
}];
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/tool-render/registry.js
function Or(e = [], t = {}) {
	return new gn([...e, ...Dr], t);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/tool-render/context.js
var kr = (0, K.createContext)(null);
kr.Provider;
var Ar = null;
function jr() {
	return (0, K.useContext)(kr) || (Ar ??= Or(), Ar);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/ToolCall.js
var Mr = {
	"approval-requested": "Awaiting approval",
	"approval-responded": "Responded",
	"input-streaming": "Pending",
	"input-available": "Running",
	"output-available": "Completed",
	"output-denied": "Denied",
	"output-error": "Error"
}, Nr = {
	"approval-requested": {
		icon: _e,
		className: "text-amber-600"
	},
	"approval-responded": {
		icon: l,
		className: "text-sky-600"
	},
	"input-streaming": {
		icon: re,
		className: "text-muted-foreground"
	},
	"input-available": {
		icon: _e,
		className: "text-muted-foreground animate-pulse"
	},
	"output-available": {
		icon: l,
		className: "text-emerald-600"
	},
	"output-denied": {
		icon: _t,
		className: "text-orange-600"
	},
	"output-error": {
		icon: _t,
		className: "text-destructive"
	}
};
function Pr({ part: e, defaultOpen: t = !1, onApprove: n, renderToolResult: r, tool: i, registry: a, subcalls: s = [], subcallsByParent: c, className: l }) {
	let u = e.state === "approval-requested", [d, f] = (0, K.useState)(t || u), p = d || u || Fr(s, c), m = jr(), h = a ?? m, g = Nr[e.state], v = Ut(e), y = i ?? h.tool(v), b = hn(e.state === "output-available" ? e.output : void 0), x = {
		part: e,
		toolName: v,
		tool: y,
		state: e.state,
		input: e.input,
		output: b.value,
		isError: b.isError || e.state === "output-error",
		options: h.options
	}, S = Tr(x), C = h.resolveSummary({
		...x,
		defaultView: null
	});
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: z("not-prose mb-1 w-full", l),
		children: [
			/* @__PURE__ */ (0, H.jsxs)("button", {
				type: "button",
				"aria-expanded": p,
				onClick: () => f((e) => !e),
				className: "flex w-full items-center justify-between gap-2 py-0.5 text-muted-foreground hover:text-foreground",
				children: [/* @__PURE__ */ (0, H.jsxs)("span", {
					className: "flex min-w-0 items-center gap-1.5",
					children: [
						/* @__PURE__ */ (0, H.jsx)(_, {
							icon: Te,
							className: "size-3 shrink-0"
						}),
						/* @__PURE__ */ (0, H.jsx)("span", {
							className: "truncate font-mono text-xs",
							children: v
						}),
						/* @__PURE__ */ (0, H.jsx)(_, {
							icon: g.icon,
							title: Mr[e.state],
							className: z("size-3 shrink-0", g.className)
						}),
						s.length > 0 ? /* @__PURE__ */ (0, H.jsx)("span", {
							className: "shrink-0 text-xs",
							children: Ir(s)
						}) : null,
						!p && C ? /* @__PURE__ */ (0, H.jsx)("span", {
							className: "min-w-0 flex-1 truncate text-xs",
							children: C
						}) : null
					]
				}), /* @__PURE__ */ (0, H.jsx)(_, {
					icon: o,
					className: z("size-3 shrink-0 transition-transform", p && "rotate-180")
				})]
			}),
			p && /* @__PURE__ */ (0, H.jsxs)("div", {
				"data-slot": "tool-call-details",
				className: "space-y-1 pl-4 pt-0.5",
				children: [
					h.resolveInput({
						...x,
						defaultView: S
					}) ?? S,
					/* @__PURE__ */ (0, H.jsx)(Rr, {
						part: e,
						base: x,
						registry: h,
						output: b.value,
						...r ? { renderToolResult: r } : {}
					}),
					s.length > 0 && /* @__PURE__ */ (0, H.jsx)("div", {
						"data-slot": "tool-call-subcalls",
						className: "border-l border-border pl-2",
						children: s.map((e) => /* @__PURE__ */ (0, H.jsx)(Pr, {
							part: e,
							subcalls: c?.get(e.toolCallId),
							subcallsByParent: c,
							onApprove: n,
							registry: h,
							...r ? { renderToolResult: r } : {}
						}, e.toolCallId))
					})
				]
			}),
			u && /* @__PURE__ */ (0, H.jsx)(Lr, {
				part: e,
				onApprove: n
			})
		]
	});
}
function Fr(e, t) {
	return e.some((e) => e.state === "approval-requested" || Fr(t?.get(e.toolCallId) ?? [], t));
}
function Ir(e) {
	let t = e.filter((e) => e.state === "input-streaming" || e.state === "input-available").length, n = `${e.length} ${e.length === 1 ? "call" : "calls"}`;
	return t > 0 ? `${n} · ${t} running` : n;
}
function Lr({ part: e, onApprove: t }) {
	let [n, r] = (0, K.useState)(), [i, a] = (0, K.useState)(), o = "approval" in e ? e.approval : void 0;
	if (!o || !t) return null;
	let s = async (e) => {
		r(e ? "approve" : "deny"), a(void 0);
		try {
			await t(o.id, e);
		} catch (t) {
			a(`Cannot ${e ? "approve" : "deny"} tool call: ${t instanceof Error ? t.message : String(t)}`);
		} finally {
			r(void 0);
		}
	};
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "mt-1.5 flex flex-wrap items-center gap-2 pl-4",
		children: [
			/* @__PURE__ */ (0, H.jsx)(B, {
				type: "button",
				size: "sm",
				loading: n === "approve",
				disabled: n !== void 0,
				onClick: () => void s(!0),
				children: "Approve"
			}),
			/* @__PURE__ */ (0, H.jsx)(B, {
				type: "button",
				size: "sm",
				variant: "outline",
				loading: n === "deny",
				disabled: n !== void 0,
				onClick: () => void s(!1),
				children: "Deny"
			}),
			i && /* @__PURE__ */ (0, H.jsx)("div", {
				role: "alert",
				className: "w-full text-xs text-destructive",
				children: i
			})
		]
	});
}
function Rr({ part: e, base: t, registry: n, output: r, renderToolResult: i }) {
	let a = e.state === "output-error" ? e.errorText : void 0, o = e.state === "output-available" && r !== void 0;
	if (!o && a === void 0) return null;
	let s = o ? Er(t) : null, c = o ? i?.({
		part: e,
		toolName: t.toolName,
		output: r
	}) : null, l = o ? n.resolveOutput({
		...t,
		defaultView: s
	}) : null;
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: z("overflow-x-auto text-xs", a ? "text-destructive" : "text-muted-foreground"),
		children: [a !== void 0 && /* @__PURE__ */ (0, H.jsx)("div", { children: a }), c ?? l ?? s]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.panel-parts.js
function zr({ children: e, compact: t = !1 }) {
	return /* @__PURE__ */ (0, H.jsx)("div", {
		className: z("rounded-md border border-dashed border-border text-sm text-muted-foreground", t ? "p-density-3" : "p-density-6 text-center"),
		children: e
	});
}
function Br({ title: e, rows: t }) {
	return /* @__PURE__ */ (0, H.jsxs)("section", { children: [/* @__PURE__ */ (0, H.jsx)("h3", {
		className: "mb-density-2 text-xs font-semibold uppercase text-muted-foreground",
		children: e
	}), /* @__PURE__ */ (0, H.jsx)("ul", {
		className: "divide-y divide-border rounded-md border border-border",
		children: t.map((e) => /* @__PURE__ */ (0, H.jsxs)("li", {
			className: "px-density-3 py-density-2",
			children: [/* @__PURE__ */ (0, H.jsx)("div", {
				className: "text-sm font-medium",
				children: e.title || e.key
			}), e.detail ? /* @__PURE__ */ (0, H.jsx)("div", {
				className: "mt-0.5 text-xs text-muted-foreground",
				children: e.detail
			}) : null]
		}, e.key))
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.panel-values.js
function Vr(e) {
	return /* @__PURE__ */ (0, H.jsx)("span", {
		className: "text-muted-foreground",
		children: e
	});
}
function J(e, t) {
	let n = t == null || t === "";
	return {
		key: String(e),
		label: e,
		value: n ? Vr("-") : t,
		hidden: n
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.approvals-model.js
function Hr(e) {
	return (e ?? []).filter((e) => e.state === "pending" && e.kind === "tool_approval");
}
function Ur(e) {
	let { answers: t, interrupt: n, scope: r, grants: i, content: a } = e, o = {
		...t ? { answers: t } : {},
		...n ? { interrupt: n } : {},
		...r ? { scope: r } : {},
		...i ? { grants: i } : {},
		...a ? { content: a } : {}
	};
	return Object.keys(o).length > 0 ? o : void 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/agent-action-icons.js
var Wr = {
	plan: {
		icon: Ee,
		tone: "sky",
		label: "Plan"
	},
	run: {
		icon: Pe,
		tone: "emerald",
		label: "Run"
	},
	verify: {
		icon: lt,
		tone: "teal",
		label: "Verify"
	}
}, Gr = {
	minimal: "slate",
	low: "sky",
	medium: "amber",
	high: "orange",
	xhigh: "orange",
	max: "rose",
	ultra: "fuchsia",
	adaptive: "indigo"
}, Kr = Object.fromEntries(Object.keys(Ot).map((e) => [e, {
	icon: Ot[e],
	tone: Gr[e],
	label: kt(e)
}]));
function qr(e) {
	let t = e.trim().toLowerCase();
	if (t in Kr) return Kr[t];
}
var Jr = {
	default: {
		icon: Ce,
		tone: "slate",
		label: "Manual"
	},
	plan: {
		icon: xe,
		tone: "teal",
		label: "Plan"
	},
	acceptEdits: {
		icon: Ae,
		tone: "violet",
		label: "Accept edits"
	},
	auto: {
		icon: Ae,
		tone: "violet",
		label: "Auto"
	},
	dontAsk: {
		icon: Oe,
		tone: "rose",
		label: "Don't ask"
	},
	bypassPermissions: {
		icon: Oe,
		tone: "rose",
		label: "Bypass permissions"
	}
}, Yr = {
	question: {
		icon: E,
		tone: "sky",
		label: "Question"
	},
	pending: {
		icon: st,
		tone: "amber",
		label: "Awaiting input"
	},
	approved: {
		icon: ht,
		tone: "emerald",
		label: "Approved"
	},
	denied: {
		icon: _t,
		tone: "rose",
		label: "Denied"
	},
	escalate: {
		icon: De,
		tone: "orange",
		label: "Escalate"
	}
};
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.model.js
function Xr(e, t) {
	return e.length <= t ? e : `${e.slice(0, t)}…`;
}
function Zr(e) {
	if (Array.isArray(e)) return e;
	let t = e.trim();
	if (!t) return [];
	try {
		let e = JSON.parse(t);
		return Array.isArray(e) ? e : [e];
	} catch {}
	return t.split("\n").map((e) => e.trim()).filter(Boolean).map((e) => {
		try {
			return JSON.parse(e);
		} catch {
			throw Error(`SessionViewer: invalid session JSON line: ${Xr(e, 80)}`);
		}
	});
}
function Qr(e) {
	return e === "system" || e === "user" || e === "assistant" || e === "verified" || e === "verify_failed" ? e : "assistant";
}
function $r(e, t, n, r, i, a = {}) {
	return {
		id: e,
		kind: "tool",
		tool: t,
		...n ? { toolInput: n } : {},
		...r ? { toolResponse: r } : {},
		...i ? { timestamp: i } : {},
		...a.model ? { model: a.model } : {},
		...a.reasoningEffort ? { reasoningEffort: a.reasoningEffort } : {},
		...a.source ? { source: a.source } : {},
		...a.cwd ? { cwd: a.cwd } : {},
		...a.turnId ? { turnId: a.turnId } : {},
		...a.agentId ? { agentId: a.agentId } : {},
		...a.toolState ? { toolState: a.toolState } : {},
		...a.estimatedCost ? { estimatedCost: a.estimatedCost } : {},
		...a.approval ? { approval: a.approval } : {},
		pending: a.pending ?? !1,
		...a.toolCallId ? { toolCallId: a.toolCallId } : {},
		...a.approvalId ? { approvalId: a.approvalId } : {},
		...a.sessionId ? { sessionId: a.sessionId } : {},
		...a.raw === void 0 ? {} : { raw: a.raw }
	};
}
function ei(e, t, n, r, i, a) {
	if (e.type === "tool_use" || e.name && e.input) return e.name ? $r(n, e.name, e.input, void 0, r, {
		...i ? { cwd: i } : {},
		...e.id ? { toolCallId: e.id } : {}
	}) : null;
	if (e.type === "thinking" || e.thinking) {
		let t = e.thinking ?? e.text;
		return t ? {
			id: n,
			kind: "thinking",
			text: t,
			...r ? { timestamp: r } : {}
		} : null;
	}
	return e.text ? {
		id: n,
		kind: t === "system" || a !== void 0 ? "system" : t === "user" ? "user" : "assistant",
		text: e.text,
		...r ? { timestamp: r } : {},
		...a === void 0 ? {} : {
			verifyPassed: a,
			tone: a ? "emerald" : "rose",
			icon: Wr.verify.icon
		}
	} : null;
}
function ti(e) {
	if (ai(e)) return di(e.messages ?? []);
	if (Array.isArray(e) && ii(e)) return di(e);
	let t = Zr(e), n = [];
	return t.forEach((e, t) => {
		let r = e.uuid ?? `e${t}`;
		if (e.isApiErrorMessage) {
			n.push({
				id: `${r}-err`,
				kind: "error",
				text: ri(e),
				...e.error ? { errorType: e.error } : {},
				...e.apiErrorStatus ? { errorStatus: e.apiErrorStatus } : {},
				...e.timestamp ? { timestamp: e.timestamp } : {},
				raw: e
			});
			return;
		}
		let i = e.tool_use;
		if (i?.tool) {
			let t = i.cwd ?? e.cwd;
			n.push($r(`${r}-tool`, i.tool, i.input, i.response, i.timestamp ?? e.timestamp, {
				...i.model ? { model: i.model } : {},
				...i.reasoning_effort ? { reasoningEffort: i.reasoning_effort } : {},
				...i.source ? { source: i.source } : {},
				...t ? { cwd: t } : {},
				...i.tool_use_id ? { toolCallId: i.tool_use_id } : {},
				...i.session_id ? { sessionId: i.session_id } : {},
				raw: e
			}));
			return;
		}
		let a = Qr(e.message?.role ?? e.type), o = a === "verified" || a !== "verify_failed" && void 0;
		for (let [t, i] of (e.message?.content ?? []).entries()) {
			let s = ei(i, a, `${r}-${t}`, e.timestamp, e.cwd, o);
			s && n.push(s);
		}
	}), n;
}
function ni(e) {
	if (!ai(e)) return;
	let t = {
		...e.id ? { sessionId: e.id } : {},
		...e.executionMode ? { executionMode: e.executionMode } : {},
		...e.turns ? { turns: e.turns } : {},
		...e.capabilities ? { capabilities: e.capabilities } : {},
		...e.budget ? { budget: e.budget } : {},
		...e.context ? { context: e.context } : {},
		...e.events ? { events: e.events } : {},
		...e.model ? { model: e.model } : {},
		...e.provider ? { provider: e.provider } : {},
		...e.reasoningEffort ? { reasoningEffort: e.reasoningEffort } : {},
		...e.permissionMode ? { permissionMode: e.permissionMode } : {},
		...e.usage ? { usage: e.usage } : {},
		...e.cost ? { cost: e.cost } : {}
	};
	return Object.keys(t).length > 0 ? t : void 0;
}
function ri(e) {
	let t = e.apiErrorStatus ? ` (HTTP ${e.apiErrorStatus})` : "";
	return `${e.error ?? "API error"}${t}`;
}
function ii(e) {
	let t = e[0];
	return typeof t == "object" && !!t && Array.isArray(t.parts);
}
function ai(e) {
	return typeof e == "object" && !!e && !Array.isArray(e) && ("messages" in e || "turns" in e || "capabilities" in e || "budget" in e || "context" in e);
}
function oi(e) {
	return !!e.toolName && (e.type === "dynamic-tool" || e.type.startsWith("tool-"));
}
function si(e) {
	if (e != null) return typeof e == "string" ? e : JSON.stringify(e);
}
function ci(e) {
	return typeof e == "object" && e && !Array.isArray(e) ? e : void 0;
}
function li(e, t, n, r) {
	if (oi(e)) {
		let t = ui(e);
		return $r(n, e.toolName, ci(e.input), si(e.output), r.timestamp, {
			...r.model ? { model: r.model } : {},
			...r.reasoningEffort ? { reasoningEffort: r.reasoningEffort } : {},
			...r.source ? { source: r.source } : {},
			...r.cwd ? { cwd: r.cwd } : {},
			...r.turnId ? { turnId: r.turnId } : {},
			...r.agentId ? { agentId: r.agentId } : {},
			...r.sessionId ? { sessionId: r.sessionId } : {},
			...e.state ? { toolState: e.state } : {},
			...e.approval ? { approval: e.approval } : {},
			pending: t,
			...e.toolCallId ? { toolCallId: e.toolCallId } : {},
			...e.estimatedCost ? { estimatedCost: e.estimatedCost } : {},
			...e.approval?.id ? { approvalId: e.approval.id } : {},
			...r.raw === void 0 ? {} : { raw: r.raw }
		});
	}
	return e.type === "reasoning" ? e.text ? {
		id: n,
		kind: "thinking",
		text: e.text,
		...r.timestamp ? { timestamp: r.timestamp } : {},
		...r.turnId ? { turnId: r.turnId } : {},
		...r.agentId ? { agentId: r.agentId } : {},
		...r.raw === void 0 ? {} : { raw: r.raw }
	} : null : e.type === "file" ? {
		id: n,
		kind: t,
		file: e,
		...r.timestamp ? { timestamp: r.timestamp } : {},
		...r.turnId ? { turnId: r.turnId } : {},
		...r.agentId ? { agentId: r.agentId } : {},
		...r.raw === void 0 ? {} : { raw: r.raw }
	} : e.type === "text" && e.text ? {
		id: n,
		kind: t,
		text: e.text,
		...r.timestamp ? { timestamp: r.timestamp } : {},
		...r.turnId ? { turnId: r.turnId } : {},
		...r.agentId ? { agentId: r.agentId } : {},
		...r.raw === void 0 ? {} : { raw: r.raw },
		...r.verifyPassed === void 0 ? {} : {
			verifyPassed: r.verifyPassed,
			tone: r.verifyPassed ? "emerald" : "rose",
			icon: Wr.verify.icon
		}
	} : null;
}
function ui(e) {
	return e.approval?.approved !== void 0 || [
		"approval-responded",
		"output-available",
		"output-denied"
	].includes(e.state ?? "") ? !1 : e.pending === !0 || e.approval?.pending === !0 || e.state === "approval-requested";
}
function di(e) {
	let t = [];
	return e.forEach((e, n) => {
		let r = e.provenance, i = e.id ?? r?.uuid ?? `m${n}`;
		if (r?.apiErrorStatus) {
			t.push({
				id: `${i}-err`,
				kind: "error",
				text: `API error (HTTP ${r.apiErrorStatus})`,
				errorStatus: r.apiErrorStatus,
				...r.timestamp ? { timestamp: r.timestamp } : {},
				...e.turnId ? { turnId: e.turnId } : {},
				...r.agentId ? { agentId: r.agentId } : {},
				...e.raw === void 0 ? {} : { raw: e.raw }
			});
			return;
		}
		let a = e.role === "verified" || e.role !== "verify_failed" && void 0, o = e.role === "system" || a !== void 0 ? "system" : e.role === "user" ? "user" : "assistant", s = {
			...r?.timestamp ? { timestamp: r.timestamp } : {},
			...r?.cwd ? { cwd: r.cwd } : {},
			...r?.model ? { model: r.model } : {},
			...r?.reasoningEffort ? { reasoningEffort: r.reasoningEffort } : {},
			...r?.source ? { source: r.source } : {},
			...e.turnId ? { turnId: e.turnId } : {},
			...r?.agentId ? { agentId: r.agentId } : {},
			...r?.sessionId ? { sessionId: r.sessionId } : {},
			...e.raw === void 0 ? {} : { raw: e.raw },
			...a === void 0 ? {} : { verifyPassed: a }
		}, c = ci(e.parts.find((e) => e.type === "data-verify")?.data)?.kind;
		e.parts.forEach((e, n) => {
			let r = li(a !== void 0 && e.type === "text" && typeof c == "string" && !e.text?.startsWith(`${c} ·`) ? {
				...e,
				text: `${c} · ${e.text ?? ""}`
			} : e, o, `${i}-${n}`, s);
			r && t.push(r);
		});
	}), t;
}
var fi = {
	Read: {
		icon: ne,
		tone: "sky",
		label: "Read file",
		summaryOnly: !0
	},
	Write: {
		icon: we,
		tone: "amber",
		label: "Write file",
		summaryOnly: !0
	},
	Edit: {
		icon: he,
		tone: "violet",
		label: "Edit file",
		summaryOnly: !0
	},
	MultiEdit: {
		icon: k,
		tone: "violet",
		label: "Multi-edit",
		summaryOnly: !0
	},
	NotebookEdit: {
		icon: he,
		tone: "violet",
		label: "Edit notebook",
		summaryOnly: !0
	},
	Grep: {
		icon: O,
		tone: "amber",
		label: "Grep"
	},
	Glob: {
		icon: y,
		tone: "sky",
		label: "Glob"
	},
	Bash: {
		icon: me,
		tone: "emerald",
		label: "Run command"
	},
	BashOutput: {
		icon: Tt,
		tone: "emerald",
		label: "Shell output"
	},
	KillShell: {
		icon: P,
		tone: "rose",
		label: "Kill shell"
	},
	KillBash: {
		icon: P,
		tone: "rose",
		label: "Kill shell"
	},
	Task: {
		icon: I,
		tone: "indigo",
		label: "Sub-agent task"
	},
	Agent: {
		icon: I,
		tone: "indigo",
		label: "Sub-agent task"
	},
	Skill: {
		icon: Ie,
		tone: "fuchsia",
		label: "Invoke skill"
	},
	TodoWrite: {
		icon: ge,
		tone: "sky",
		label: "Update todos"
	},
	Plan: {
		icon: Ee,
		tone: "sky",
		label: "Plan"
	},
	TaskCreate: {
		icon: We,
		tone: "sky",
		label: "Create task"
	},
	TaskUpdate: {
		icon: We,
		tone: "sky",
		label: "Update task"
	},
	TaskList: {
		icon: We,
		tone: "sky",
		label: "List tasks"
	},
	TaskGet: {
		icon: We,
		tone: "sky",
		label: "Get task"
	},
	TaskOutput: {
		icon: We,
		tone: "sky",
		label: "Task output"
	},
	TaskStop: {
		icon: P,
		tone: "rose",
		label: "Stop task"
	},
	ToolSearch: {
		icon: O,
		tone: "amber",
		label: "Search tools"
	},
	AskUserQuestion: {
		icon: E,
		tone: "sky",
		label: "Ask user"
	},
	EnterPlanMode: {
		icon: Ee,
		tone: "sky",
		label: "Enter plan mode"
	},
	ExitPlanMode: {
		icon: Ee,
		tone: "sky",
		label: "Exit plan mode"
	},
	WebFetch: {
		icon: Fe,
		tone: "sky",
		label: "Fetch URL"
	},
	WebSearch: {
		icon: ut,
		tone: "sky",
		label: "Web search"
	},
	browser_navigate: {
		icon: qe,
		tone: "sky",
		label: "Navigate"
	},
	browser_navigate_back: {
		icon: qe,
		tone: "sky",
		label: "Navigate back"
	},
	browser_click: {
		icon: ct,
		tone: "sky",
		label: "Click"
	},
	browser_triple_click: {
		icon: ve,
		tone: "sky",
		label: "Triple click"
	},
	browser_type: {
		icon: Je,
		tone: "emerald",
		label: "Type text"
	},
	browser_press_key: {
		icon: Xe,
		tone: "amber",
		label: "Press key"
	},
	browser_snapshot: {
		icon: ke,
		tone: "violet",
		label: "Snapshot"
	},
	browser_take_screenshot: {
		icon: Me,
		tone: "indigo",
		label: "Screenshot"
	},
	browser_evaluate: {
		icon: Tt,
		tone: "violet",
		label: "Evaluate JS"
	},
	browser_console_messages: {
		icon: be,
		tone: "slate",
		label: "Console"
	},
	browser_network_requests: {
		icon: rt,
		tone: "emerald",
		label: "Network"
	},
	browser_wait_for: {
		icon: ye,
		tone: "amber",
		label: "Wait"
	},
	Wait: {
		icon: ye,
		tone: "amber",
		label: "Wait"
	},
	browser_close: {
		icon: h,
		tone: "rose",
		label: "Close browser"
	}
}, pi = /* @__PURE__ */ new Set([
	"iconify",
	"icons8",
	"lucide",
	"react-icons"
]), mi = /* @__PURE__ */ new Set([
	"gemini",
	"openai",
	"anthropic"
]);
function hi(e) {
	let t = e.startsWith("mcp__") ? e.slice(5) : e, n = t.indexOf("__");
	return n < 0 ? null : {
		server: t.slice(0, n),
		name: t.slice(n + 2)
	};
}
function gi(e) {
	let t = fi[e];
	if (t) return t;
	let n = hi(e);
	if (n) {
		let e = `${n.server}: ${n.name.replace(/_/g, " ")}`;
		return pi.has(n.server) ? {
			icon: b,
			tone: "pink",
			label: e
		} : mi.has(n.server) ? {
			icon: mt,
			tone: "violet",
			label: e
		} : {
			icon: tt,
			tone: "violet",
			label: e
		};
	}
	return {
		icon: Te,
		tone: "slate",
		label: e
	};
}
function _i(e) {
	let t = 0, n = 0, r = /* @__PURE__ */ new Map();
	for (let i of e) i.kind === "tool" && (t += 1), (i.kind === "system" || i.kind === "user" || i.kind === "assistant") && (n += 1), i.model && r.set(i.model, (r.get(i.model) ?? 0) + 1);
	let i, a = 0;
	for (let [e, t] of r) t > a && (a = t, i = e);
	return {
		toolCount: t,
		messageCount: n,
		...i ? { model: i } : {}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.input.js
function vi(e, t) {
	if (!t) return e;
	let n = D(t);
	return e.startsWith(`${n}/`) ? e.slice(n.length + 1) : e;
}
function yi(e, t) {
	if (e !== "Bash") return;
	let n = t?.command;
	return typeof n == "string" && n ? n : void 0;
}
var bi = {
	Bash: ["command"],
	Read: [
		"file_path",
		"notebook_path",
		"path"
	],
	Write: [
		"file_path",
		"notebook_path",
		"path",
		"content"
	],
	Edit: [
		"file_path",
		"notebook_path",
		"path",
		"old_string",
		"new_string"
	],
	MultiEdit: [
		"file_path",
		"notebook_path",
		"path",
		"edits"
	],
	NotebookEdit: [
		"file_path",
		"notebook_path",
		"path"
	],
	AskUserQuestion: [
		"questions",
		"question",
		"prompt",
		"text",
		"header",
		"context",
		"description",
		"options"
	],
	ApplyPatch: [
		"input",
		"patch",
		"arguments",
		"files",
		"file_path",
		"operation",
		"to"
	]
}, xi = { Edit: { replace_all: !1 } };
function Si(e) {
	let t = e.files;
	return Array.isArray(t) ? t.filter((e) => typeof e == "object" && !!e) : [];
}
function Ci(e, t) {
	let n = Si(e);
	if (n.length > 1) {
		let e = n.map((e) => vi(e.path ?? "", t));
		return `${n.length} files: ${e.join(", ")}`;
	}
	let r = typeof e.file_path == "string" ? e.file_path : n[0]?.path;
	if (!r) return "";
	let i = typeof e.operation == "string" ? e.operation : n[0]?.op, a = typeof e.to == "string" ? e.to : n[0]?.move_to, o = a ? ` → ${vi(a, t)}` : "";
	return `${i ? `${i} ` : ""}${vi(r, t)}${o}`;
}
function wi(e, t, n) {
	let r = bi[e] ?? [], i = xi[e] ?? {};
	return Object.entries(t ?? {}).filter(([e, t]) => !r.includes(e) && !(e in i && i[e] === t) && t != null && t !== "").map(([e, t]) => ({
		name: e,
		value: Ti(t, n)
	}));
}
function Ti(e, t) {
	return Xr((typeof e == "string" ? vi(e, t) : JSON.stringify(e)).replace(/\s+/g, " ").trim(), 60);
}
function Ei(e) {
	let t = 0, n = 0;
	for (let { original: r, modified: i } of e) for (let e of St(r, i)) for (let r of e.lines) r.type === "add" ? t += 1 : r.type === "remove" && (n += 1);
	return {
		added: t,
		removed: n
	};
}
function Di(e, t) {
	if (!t) return;
	let n = (e) => typeof t[e] == "string" ? t[e] : "", r = Oi(e, t, n);
	if (!r || r.length === 0) return;
	let i = Ei(r);
	if (i.added === 0 && i.removed === 0) return;
	let a = xt(n("file_path") || n("notebook_path") || n("path") || (Si(t)[0]?.path ?? ""));
	return {
		...i,
		segments: r,
		...a ? { language: a } : {}
	};
}
function Oi(e, t, n) {
	if (e === "Write") {
		let e = n("content");
		return e ? [{
			original: "",
			modified: e
		}] : void 0;
	}
	if (e === "Edit" || e === "NotebookEdit") {
		let e = n("old_string"), t = n("new_string") || n("new_source");
		return e || t ? [{
			original: e,
			modified: t
		}] : void 0;
	}
	if (e === "ApplyPatch") return Si(t).map((e) => ({
		original: e.old ?? "",
		modified: e.new ?? e.content ?? ""
	})).filter((e) => e.original !== "" || e.modified !== "");
	if (e === "MultiEdit") {
		let e = t.edits;
		return Array.isArray(e) ? e.filter((e) => typeof e == "object" && !!e).map((e) => ({
			original: typeof e.old_string == "string" ? e.old_string : "",
			modified: typeof e.new_string == "string" ? e.new_string : ""
		})).filter((e) => e.original !== "" || e.modified !== "") : void 0;
	}
}
function ki(e, t, n) {
	if (!t) return "";
	let r = (e) => typeof t[e] == "string" ? t[e] : "", i = (...e) => {
		for (let t of e) {
			let e = r(t);
			if (e) return e;
		}
		return "";
	};
	if (hi(e)) {
		let e = i("url", "sql", "query", "element", "method");
		return e ? Xr(e, 80) : "";
	}
	switch (e) {
		case "Bash":
		case "browser_type": return r("command") || r("text");
		case "Read":
		case "Write":
		case "Edit":
		case "MultiEdit":
		case "NotebookEdit": return vi(i("file_path", "notebook_path", "path"), n);
		case "ApplyPatch": return Ci(t, n);
		case "Grep": return [r("pattern"), r("path")].filter(Boolean).join(" ");
		case "Glob": return r("pattern");
		case "Task":
		case "Agent": return i("description", "prompt");
		case "Skill": return i("skill", "command", "name");
		case "TaskCreate": return i("subject", "description");
		case "TaskUpdate": {
			let e = i("taskId", "task_id", "id"), t = r("status");
			return t ? `${e} ${t}`.trim() : e;
		}
		case "TaskGet":
		case "TaskOutput":
		case "TaskStop": return i("task_id", "taskId", "id");
		case "ToolSearch":
		case "WebSearch": return r("query");
		case "WebFetch":
		case "browser_navigate": return r("url");
		case "AskUserQuestion": {
			let e = ji(t), n = t.questions;
			return e.length > 1 ? `${e.length} questions` : e[0]?.text ? Xr(e[0].text, 80) : Array.isArray(n) && n.length > 0 ? `${n.length} questions` : "";
		}
		case "ExitPlanMode": return r("planFilePath");
		default: return "";
	}
}
function Ai(e) {
	return e.map((e) => ({
		id: e.id || e.text,
		text: e.text,
		...e.context ? { context: e.context } : {},
		...e.multiSelect ? { multiSelect: !0 } : {},
		options: (e.options ?? []).map((t) => {
			let n = e.optionDescriptions?.[t];
			return {
				value: t,
				label: t,
				...n ? { description: n } : {}
			};
		})
	}));
}
function ji(e) {
	if (!e) return [];
	let t = e.questions;
	if (Array.isArray(t)) return t.map((e, t) => Mi(e, t)).filter((e) => e !== null);
	let n = Y(e, "question") || Y(e, "prompt") || Y(e, "text");
	return n ? [{
		id: Y(e, "id") || "1",
		text: n,
		...Pi(e),
		multiSelect: Fi(e, "multiSelect") || Fi(e, "multi_select"),
		options: Ni(e.options)
	}] : [];
}
function Mi(e, t) {
	if (typeof e == "string") {
		let n = e.trim();
		return n ? {
			id: String(t + 1),
			text: n,
			options: []
		} : null;
	}
	if (!Hi(e)) return null;
	let n = Y(e, "question") || Y(e, "text") || Y(e, "prompt") || Y(e, "label");
	return n ? {
		id: Y(e, "id") || String(t + 1),
		text: n,
		...Pi(e),
		multiSelect: Fi(e, "multiSelect") || Fi(e, "multi_select"),
		...Fi(e, "isOther") || Fi(e, "is_other") ? { isOther: !0 } : {},
		options: Ni(e.options)
	} : null;
}
function Ni(e) {
	return Array.isArray(e) ? e.flatMap((e, t) => {
		if (typeof e == "string") {
			let t = e.trim();
			return t ? [{
				value: t,
				label: t
			}] : [];
		}
		if (!Hi(e)) return [];
		let n = Y(e, "label") || Y(e, "value") || Y(e, "id") || Y(e, "description");
		if (!n) return [];
		let r = Y(e, "value") || Y(e, "id") || n, i = Y(e, "description");
		return [{
			value: r || String(t + 1),
			label: n,
			...i && i !== n ? { description: i } : {}
		}];
	}) : [];
}
function Pi(e) {
	let t = Y(e, "header") || Y(e, "context") || Y(e, "description");
	return t ? { context: t } : {};
}
function Y(e, t) {
	let n = e[t];
	return typeof n == "string" ? n.trim() : "";
}
function Fi(e, t) {
	return e[t] === !0;
}
function Ii(e, t) {
	let n = /* @__PURE__ */ new Map();
	if (!e) return n;
	let r = Ri(e) ?? Bi(e);
	for (let e of t) {
		let t = r.get(e.id) ?? r.get(e.text);
		t?.length && n.set(e.id, t);
	}
	return n;
}
function Li(e) {
	return typeof e == "string" ? [e] : Array.isArray(e) ? e.filter((e) => typeof e == "string") : Hi(e) ? Li(e.answers ?? e.answer) : [];
}
function Ri(e) {
	let t = e.trim();
	if (!t.startsWith("{")) return null;
	let n;
	try {
		n = JSON.parse(t);
	} catch {
		return null;
	}
	return !Hi(n) || !Hi(n.answers) ? null : new Map(Object.entries(n.answers).map(([e, t]) => [e, Li(t)]));
}
var zi = /"((?:[^"\\]|\\.)*)"="((?:[^"\\]|\\.)*)"/g;
function Bi(e) {
	return new Map([...e.matchAll(zi)].map((e) => [e[1], [e[2]]]));
}
function Vi(e, t) {
	return t.some((t) => t === e.value || t === e.label || t.split(", ").includes(e.label));
}
function Hi(e) {
	return !!e && typeof e == "object" && !Array.isArray(e);
}
var Ui = /* @__PURE__ */ new Set([
	"body",
	"summary",
	"description",
	"comment"
]), Wi = { SubAgentHandback: /* @__PURE__ */ new Set(["message"]) };
function Gi(e, t) {
	let n = t ? Wi[t] : void 0, r = Object.entries(e ?? {}).flatMap(([e, t]) => {
		if (typeof t != "string" || t.trim() === "") return [];
		let r = e.toLowerCase();
		return r === "title" ? [{
			key: e,
			text: t,
			kind: "title"
		}] : Ui.has(r) || n?.has(r) || r.endsWith("markdown") ? [{
			key: e,
			text: t,
			kind: "markdown"
		}] : [];
	});
	return [...r.filter((e) => e.kind === "title"), ...r.filter((e) => e.kind === "markdown")];
}
function Ki(e) {
	let t = e?.trim() ?? "";
	if (!t.startsWith("{") || !t.endsWith("}")) return;
	let n;
	try {
		n = JSON.parse(t);
	} catch {
		return;
	}
	if (typeof n != "object" || !n || Array.isArray(n)) return;
	let r = n, i = Gi(r);
	return i.length > 0 ? {
		input: r,
		fields: i
	} : void 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/approval-request.js
var qi = /* @__PURE__ */ new Set([
	"command",
	"filesystem",
	"network",
	"permissions",
	"elicitation",
	"plan"
]);
function Ji(e) {
	return e !== void 0 && qi.has(e.kind);
}
function Yi(e) {
	let t = [];
	for (let n of e.filesystem?.writableRoots ?? []) t.push({
		key: `write:${n}`,
		label: `Write ${n}`,
		apply: (e) => {
			let t = e.filesystem ??= {};
			(t.writableRoots ??= []).push(n);
		}
	});
	for (let n of e.filesystem?.readableRoots ?? []) t.push({
		key: `read:${n}`,
		label: `Read ${n}`,
		apply: (e) => {
			let t = e.filesystem ??= {};
			(t.readableRoots ??= []).push(n);
		}
	});
	let n = e.network?.access;
	n && t.push({
		key: "network:access",
		label: `Network access: ${n}`,
		apply: (e) => {
			(e.network ??= {}).access = n;
		}
	});
	for (let n of e.network?.allowedDomains ?? []) t.push({
		key: `domain:${n}`,
		label: `Network domain ${n}`,
		apply: (e) => {
			let t = e.network ??= {};
			(t.allowedDomains ??= []).push(n);
		}
	});
	return t;
}
function Xi(e, t) {
	let n = {};
	for (let r of e) t.has(r.key) && r.apply(n);
	return n;
}
function Zi(e) {
	return (e?.supportedScopes ?? []).filter((e) => e !== "request");
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.decision.js
function Qi(e, t) {
	let [n, r] = (0, K.useState)(!1), [i, a] = (0, K.useState)("");
	return {
		busy: n,
		error: i,
		decide: async (n) => {
			r(!0), a("");
			try {
				await t({
					event: e,
					...n
				});
			} catch (e) {
				a(e instanceof Error ? e.message : String(e));
			} finally {
				r(!1);
			}
		}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.decision-controls.js
function $i({ message: e }) {
	return e ? /* @__PURE__ */ (0, H.jsx)("div", {
		role: "alert",
		className: "text-xs text-rose-600",
		children: e
	}) : null;
}
var ea = {
	request: "This request",
	turn: "This turn",
	session: "This session"
};
function ta({ request: e, busy: t, comment: n, allowLabel: r = "Allow", allowDisabled: i = !1, allowFields: a, denyLabel: o = "Reject", commentLabel: s = "Reject with comment", decide: c }) {
	let u = Zi(e), [d, f] = (0, K.useState)("request"), p = n?.trim(), m = (e) => ({
		...e,
		...p ? { message: p } : {}
	});
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "flex flex-wrap items-center gap-2",
		children: [
			/* @__PURE__ */ (0, H.jsxs)(B, {
				size: "sm",
				loading: t,
				disabled: i,
				onClick: () => c({
					allow: !0,
					...d === "request" ? {} : { scope: d },
					...a?.()
				}),
				children: [/* @__PURE__ */ (0, H.jsx)(_, { icon: l }), r]
			}),
			/* @__PURE__ */ (0, H.jsxs)(B, {
				size: "sm",
				variant: "outline",
				disabled: t,
				onClick: () => c({ allow: !1 }),
				children: [/* @__PURE__ */ (0, H.jsx)(_, { icon: Ke }), o]
			}),
			n !== void 0 && /* @__PURE__ */ (0, H.jsxs)(B, {
				size: "sm",
				variant: "outline",
				disabled: t || !p,
				onClick: () => c(m({ allow: !1 })),
				children: [/* @__PURE__ */ (0, H.jsx)(_, { icon: pe }), s]
			}),
			e?.interruptible && /* @__PURE__ */ (0, H.jsxs)(B, {
				size: "sm",
				variant: "outline",
				disabled: t,
				onClick: () => c(m({
					allow: !1,
					interrupt: !0
				})),
				children: [/* @__PURE__ */ (0, H.jsx)(_, { icon: yt }), "Cancel"]
			}),
			u.length > 0 && /* @__PURE__ */ (0, H.jsxs)("select", {
				"aria-label": "Approval scope",
				value: d,
				disabled: t,
				onChange: (e) => f(e.target.value),
				className: "h-8 rounded-md border border-input bg-background px-2 text-xs",
				children: [/* @__PURE__ */ (0, H.jsx)("option", {
					value: "request",
					children: ea.request
				}), u.map((e) => /* @__PURE__ */ (0, H.jsx)("option", {
					value: e,
					children: ea[e]
				}, e))]
			})
		]
	});
}
function na({ event: e, request: t, onDecision: n }) {
	let [r, i] = (0, K.useState)(""), { busy: a, error: o, decide: s } = Qi(e, n);
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "mt-2 space-y-2 rounded-md border border-amber-500/30 bg-amber-500/5 p-density-3",
		children: [
			/* @__PURE__ */ (0, H.jsx)("textarea", {
				"aria-label": "Decision comment",
				value: r,
				onChange: (e) => i(e.target.value),
				placeholder: "Optional rejection feedback",
				className: "min-h-16 w-full rounded-md border border-input bg-background px-2 py-1.5 text-sm"
			}),
			/* @__PURE__ */ (0, H.jsx)(ta, {
				request: t,
				busy: a,
				comment: r,
				decide: s
			}),
			/* @__PURE__ */ (0, H.jsx)($i, { message: o })
		]
	});
}
function ra({ event: e, request: t, onDecision: n }) {
	let [r, i] = (0, K.useState)(""), { busy: a, error: o, decide: s } = Qi(e, n);
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "mt-2 space-y-2 rounded-md border border-sky-500/25 bg-sky-500/5 p-density-3",
		children: [
			/* @__PURE__ */ (0, H.jsx)("textarea", {
				"aria-label": "Plan feedback",
				value: r,
				onChange: (e) => i(e.target.value),
				placeholder: "What should change before this plan is implemented?",
				className: "min-h-16 w-full rounded-md border border-input bg-background px-2 py-1.5 text-sm"
			}),
			/* @__PURE__ */ (0, H.jsx)(ta, {
				request: t,
				busy: a,
				comment: r,
				allowLabel: "Approve plan",
				denyLabel: "Keep planning",
				commentLabel: "Send feedback",
				decide: s
			}),
			/* @__PURE__ */ (0, H.jsx)($i, { message: o })
		]
	});
}
function ia({ event: e, request: t, questions: n, onDecision: r }) {
	let [i, a] = (0, K.useState)({}), [o, s] = (0, K.useState)({}), [c, l] = (0, K.useState)(""), { busy: u, error: d, decide: f } = Qi(e, r), p = (e) => {
		let t = i[e.id], n = o[e.id]?.trim();
		return e.options.length && e.isOther && n ? e.multiSelect ? [...Array.isArray(t) ? t : [], n] : n : t ?? "";
	}, m = n.length > 0 && n.every((e) => {
		let t = p(e);
		return Array.isArray(t) ? t.length > 0 && t.every((e) => e.trim() !== "") : t.trim() !== "";
	});
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "space-y-3 rounded-md border border-sky-500/25 bg-sky-500/5 p-density-3",
		children: [
			n.map((t) => /* @__PURE__ */ (0, H.jsxs)("fieldset", {
				className: "space-y-1.5",
				children: [
					/* @__PURE__ */ (0, H.jsx)("legend", {
						className: "text-sm font-medium text-foreground",
						children: t.text
					}),
					t.options.map((n) => t.multiSelect ? /* @__PURE__ */ (0, H.jsxs)("label", {
						className: "flex items-start gap-2 text-sm",
						children: [/* @__PURE__ */ (0, H.jsx)("input", {
							type: "checkbox",
							checked: Array.isArray(i[t.id]) && i[t.id].includes(n.value),
							onChange: (e) => a((r) => {
								let i = Array.isArray(r[t.id]) ? r[t.id] : [];
								return {
									...r,
									[t.id]: e.target.checked ? [...i, n.value] : i.filter((e) => e !== n.value)
								};
							})
						}), /* @__PURE__ */ (0, H.jsxs)("span", { children: [n.label, n.description && /* @__PURE__ */ (0, H.jsx)("span", {
							className: "ml-1 text-muted-foreground",
							children: n.description
						})] })]
					}, n.value) : /* @__PURE__ */ (0, H.jsxs)("label", {
						className: "flex items-start gap-2 text-sm",
						children: [/* @__PURE__ */ (0, H.jsx)("input", {
							type: "radio",
							name: `question-${e.id}-${t.id}`,
							value: n.value,
							checked: i[t.id] === n.value && !o[t.id]?.trim(),
							onChange: () => {
								s((e) => ({
									...e,
									[t.id]: ""
								})), a((e) => ({
									...e,
									[t.id]: n.value
								}));
							}
						}), /* @__PURE__ */ (0, H.jsxs)("span", { children: [n.label, n.description && /* @__PURE__ */ (0, H.jsx)("span", {
							className: "ml-1 text-muted-foreground",
							children: n.description
						})] })]
					}, n.value)),
					(!t.options.length || t.isOther) && /* @__PURE__ */ (0, H.jsx)("textarea", {
						"aria-label": `${t.text} ${t.options.length ? "other answer" : "answer"}`,
						value: t.options.length ? o[t.id] ?? "" : typeof i[t.id] == "string" ? i[t.id] : "",
						onChange: (e) => t.options.length ? s((n) => ({
							...n,
							[t.id]: e.target.value
						})) : a((n) => ({
							...n,
							[t.id]: e.target.value
						})),
						placeholder: t.options.length ? "Other answer" : "Your answer",
						className: "min-h-16 w-full rounded-md border border-input bg-background px-2 py-1.5 text-sm"
					})
				]
			}, t.id)),
			/* @__PURE__ */ (0, H.jsx)("textarea", {
				"aria-label": "Rejection comment",
				value: c,
				onChange: (e) => l(e.target.value),
				placeholder: "Optional rejection feedback",
				className: "min-h-16 w-full rounded-md border border-input bg-background px-2 py-1.5 text-sm"
			}),
			/* @__PURE__ */ (0, H.jsx)(ta, {
				request: t,
				busy: u,
				comment: c,
				allowLabel: "Send answer",
				allowDisabled: !m,
				allowFields: () => ({ answers: Object.fromEntries(n.map((e) => [e.id, p(e)])) }),
				decide: f
			}),
			/* @__PURE__ */ (0, H.jsx)($i, { message: d })
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.approval-forms.js
var aa = "mt-2 space-y-2 rounded-md border border-amber-500/30 bg-amber-500/5 p-density-3";
function oa({ event: e, request: t, onDecision: n }) {
	let r = (0, K.useMemo)(() => Yi(t.permissions ?? {}), [t]), [i, a] = (0, K.useState)(() => new Set(r.map((e) => e.key))), { busy: o, error: s, decide: c } = Qi(e, n), l = (e) => a((t) => {
		let n = new Set(t);
		return n.has(e) ? n.delete(e) : n.add(e), n;
	});
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: aa,
		children: [
			r.length === 0 ? /* @__PURE__ */ (0, H.jsx)("div", {
				role: "alert",
				className: "text-xs text-rose-600",
				children: "This permissions request lists no grantable filesystem or network entries."
			}) : /* @__PURE__ */ (0, H.jsx)("ul", {
				className: "space-y-1",
				children: r.map((e) => /* @__PURE__ */ (0, H.jsx)("li", { children: /* @__PURE__ */ (0, H.jsxs)("label", {
					className: "flex items-start gap-2 text-sm",
					children: [/* @__PURE__ */ (0, H.jsx)("input", {
						type: "checkbox",
						checked: i.has(e.key),
						onChange: () => l(e.key)
					}), /* @__PURE__ */ (0, H.jsx)("span", {
						className: "min-w-0 break-all font-mono text-xs",
						children: e.label
					})]
				}) }, e.key))
			}),
			/* @__PURE__ */ (0, H.jsx)(ta, {
				request: t,
				busy: o,
				allowLabel: "Allow selected",
				allowDisabled: i.size === 0,
				allowFields: () => ({ grants: Xi(r, i) }),
				decide: c
			}),
			/* @__PURE__ */ (0, H.jsx)($i, { message: s })
		]
	});
}
function sa(e) {
	let t = e.required;
	return Array.isArray(t) ? t.filter((e) => typeof e == "string") : [];
}
function ca(e) {
	return e != null && e !== "";
}
function la({ event: e, request: t, elicitation: n, onDecision: r }) {
	let [i, a] = (0, K.useState)({}), { busy: o, error: s, decide: c } = Qi(e, r), l = n.schema, u = l ? sa(l).filter((e) => !ca(i[e])) : [];
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: aa,
		children: [
			l ? /* @__PURE__ */ (0, H.jsx)(T, {
				schema: {
					type: "object",
					...l
				},
				value: i,
				onChange: a,
				idPrefix: `elicit-${e.id}`,
				size: "sm"
			}) : /* @__PURE__ */ (0, H.jsxs)("div", {
				role: "alert",
				className: "text-xs text-rose-600",
				children: [
					"This form elicitation from ",
					n.server,
					" carries no schema, so it cannot be filled in."
				]
			}),
			/* @__PURE__ */ (0, H.jsx)(ta, {
				request: t,
				busy: o,
				allowLabel: "Submit",
				allowDisabled: !l || u.length > 0,
				allowFields: () => ({ content: Object.fromEntries(Object.entries(i).filter(([, e]) => ca(e))) }),
				denyLabel: "Decline",
				decide: c
			}),
			/* @__PURE__ */ (0, H.jsx)($i, { message: s })
		]
	});
}
function ua(e) {
	try {
		let t = new URL(e);
		return t.protocol === "https:" || t.protocol === "http:" ? t.href : void 0;
	} catch {
		return;
	}
}
function da({ event: e, request: t, elicitation: n, onDecision: r }) {
	let { busy: i, error: a, decide: o } = Qi(e, r), s = n.url ?? "", c = ua(s);
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: aa,
		children: [
			c ? /* @__PURE__ */ (0, H.jsxs)("a", {
				href: c,
				target: "_blank",
				rel: "noopener noreferrer",
				className: "inline-flex max-w-full items-center gap-1 break-all text-sm text-primary underline",
				children: [/* @__PURE__ */ (0, H.jsx)(_, {
					icon: He,
					className: "size-3.5 shrink-0"
				}), c]
			}) : /* @__PURE__ */ (0, H.jsxs)("div", {
				role: "alert",
				className: "break-all text-xs text-rose-600",
				children: ["Not linked because it is not an http(s) url: ", s || "(no url)"]
			}),
			/* @__PURE__ */ (0, H.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "Finish at the link, then choose Done."
			}),
			/* @__PURE__ */ (0, H.jsx)(ta, {
				request: t,
				busy: i,
				allowLabel: "Done",
				denyLabel: "Decline",
				decide: o
			}),
			/* @__PURE__ */ (0, H.jsx)($i, { message: a })
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.tool-details.js
function fa({ question: e, index: t, answer: n }) {
	let r = e.context || (e.id ? `Question ${e.id}` : `Question ${t + 1}`), i = n?.filter((t) => !e.options.some((e) => Vi(e, [t]))) ?? [];
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "rounded-md border border-sky-500/20 bg-sky-500/5 px-density-3 py-density-2",
		"data-question-card": "",
		children: [
			/* @__PURE__ */ (0, H.jsx)("div", {
				className: "text-[11px] font-medium uppercase text-muted-foreground",
				children: r
			}),
			/* @__PURE__ */ (0, H.jsx)("div", {
				className: "mt-0.5 whitespace-pre-wrap break-words text-sm text-foreground",
				children: e.text
			}),
			e.options.length > 0 && /* @__PURE__ */ (0, H.jsx)("ul", {
				className: "mt-1.5 flex list-none flex-col gap-1 p-0",
				children: e.options.map((e) => {
					let t = !!n && Vi(e, n);
					return /* @__PURE__ */ (0, H.jsxs)("li", {
						"data-chosen": n ? String(t) : void 0,
						className: z("flex items-start gap-1.5 rounded border bg-background px-1.5 py-0.5 text-[11px] text-muted-foreground", t ? "border-sky-500/60" : "border-border", n && !t && "opacity-50"),
						children: [n && /* @__PURE__ */ (0, H.jsx)(_, {
							icon: t ? l : re,
							className: z("mt-0.5 size-3 shrink-0", t ? "text-sky-600 dark:text-sky-400" : "text-muted-foreground"),
							"aria-label": t ? "Chosen" : "Not chosen"
						}), /* @__PURE__ */ (0, H.jsxs)("span", {
							className: "min-w-0",
							children: [/* @__PURE__ */ (0, H.jsx)("span", {
								className: "font-medium text-foreground",
								children: e.label
							}), e.description && /* @__PURE__ */ (0, H.jsx)("span", {
								className: "ml-1",
								children: e.description
							})]
						})]
					}, e.value);
				})
			}),
			i.length > 0 && /* @__PURE__ */ (0, H.jsxs)("div", {
				className: "mt-1.5 whitespace-pre-wrap break-words text-xs text-foreground",
				"data-question-free-answer": "",
				children: [/* @__PURE__ */ (0, H.jsx)("span", {
					className: "mr-1 text-[11px] font-medium uppercase text-muted-foreground",
					children: "Answer"
				}), i.join(", ")]
			})
		]
	});
}
function pa({ params: e }) {
	return /* @__PURE__ */ (0, H.jsx)("span", {
		className: "min-w-0 flex-1 truncate font-mono text-xs",
		children: e.map((e) => /* @__PURE__ */ (0, H.jsxs)("span", {
			className: "[&:not(:first-child)]:ml-2",
			children: [/* @__PURE__ */ (0, H.jsxs)("span", {
				className: "text-muted-foreground/70",
				children: [e.name, ": "]
			}), /* @__PURE__ */ (0, H.jsx)("span", {
				className: "text-muted-foreground",
				children: e.value
			})]
		}, e.name))
	});
}
function ma({ diff: e }) {
	return /* @__PURE__ */ (0, H.jsx)("div", {
		className: "space-y-1.5",
		children: e.segments.map((t, n) => /* @__PURE__ */ (0, H.jsx)(Ct, {
			bare: !0,
			showLineNumbers: !1,
			original: t.original,
			modified: t.modified,
			...e.language ? { language: e.language } : {}
		}, n))
	});
}
function ha({ fields: e, input: t }) {
	let n = new Set(e.map((e) => e.key)), r = Object.fromEntries(Object.entries(t).filter(([e]) => !n.has(e))), i = e.filter((e) => e.kind === "markdown");
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "space-y-1.5",
		"data-tool-markdown-input": "",
		children: [
			e.filter((e) => e.kind === "title").map((e) => /* @__PURE__ */ (0, H.jsx)("div", {
				className: "text-sm font-semibold text-foreground",
				"data-tool-markdown-title": "",
				children: e.text
			}, e.key)),
			i.map((e) => /* @__PURE__ */ (0, H.jsxs)("div", {
				className: "rounded border border-border px-2 py-1.5",
				"data-tool-markdown-field": e.key,
				children: [i.length > 1 && /* @__PURE__ */ (0, H.jsx)("div", {
					className: "mb-1 text-[11px] font-medium uppercase text-muted-foreground",
					children: e.key
				}), /* @__PURE__ */ (0, H.jsx)(F, { text: e.text })]
			}, e.key)),
			Object.keys(r).length > 0 && /* @__PURE__ */ (0, H.jsx)(_a, {
				language: "json",
				source: JSON.stringify(r, null, 2)
			})
		]
	});
}
function ga({ response: e }) {
	let t = e.trim(), n = t.startsWith("{") || t.startsWith("[");
	return /* @__PURE__ */ (0, H.jsx)(_a, {
		language: n ? "json" : "text",
		source: e
	});
}
function _a({ language: e, source: t }) {
	return /* @__PURE__ */ (0, H.jsx)(le, {
		density: "compact",
		children: /* @__PURE__ */ (0, H.jsx)("div", {
			className: "overflow-x-auto text-xs",
			children: /* @__PURE__ */ (0, H.jsx)(R, {
				bare: !0,
				language: e,
				source: t,
				jsonFormat: "yaml"
			})
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.approval-body.js
function va({ tone: e, children: t }) {
	return /* @__PURE__ */ (0, H.jsx)("span", {
		className: z("rounded px-1.5 py-0.5 text-[11px] font-medium", e === "amber" && "bg-amber-500/15 text-amber-700 [[data-theme=dark]_&]:text-amber-300", e === "rose" && "bg-rose-500/15 text-rose-700 [[data-theme=dark]_&]:text-rose-300"),
		children: t
	});
}
function X({ label: e, children: t }) {
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "flex items-baseline gap-2 text-xs",
		children: [/* @__PURE__ */ (0, H.jsx)("dt", {
			className: "w-14 shrink-0 text-muted-foreground",
			children: e
		}), /* @__PURE__ */ (0, H.jsx)("dd", {
			className: "min-w-0 flex-1 break-all",
			children: t
		})]
	});
}
function Z({ children: e }) {
	return /* @__PURE__ */ (0, H.jsx)("code", {
		className: "font-mono text-foreground",
		children: e
	});
}
function ya({ request: e }) {
	let { command: t, filesystem: n, network: r, elicitation: i, plan: a } = e;
	return /* @__PURE__ */ (0, H.jsxs)("dl", {
		className: "space-y-1",
		children: [
			t?.command && /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Command",
				children: /* @__PURE__ */ (0, H.jsx)(Z, { children: t.command })
			}),
			t?.stdin && /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Stdin",
				children: /* @__PURE__ */ (0, H.jsxs)("span", { children: [
					"terminal ",
					t.stdin.terminal,
					": ",
					/* @__PURE__ */ (0, H.jsx)(Z, { children: JSON.stringify(t.stdin.chars) })
				] })
			}),
			t?.cwd && /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Cwd",
				children: /* @__PURE__ */ (0, H.jsx)(Z, { children: t.cwd })
			}),
			t?.proposedPolicy && t.proposedPolicy.length > 0 && /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Rule",
				children: /* @__PURE__ */ (0, H.jsxs)("span", {
					"data-approval-proposed-policy": !0,
					className: "text-muted-foreground",
					children: ["Proposed rule (not applied): ", t.proposedPolicy.join(" ")]
				})
			}),
			n && /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Action",
				children: /* @__PURE__ */ (0, H.jsx)("span", { children: n.operation })
			}),
			n?.paths?.map((e) => /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Path",
				children: /* @__PURE__ */ (0, H.jsx)(Z, { children: e })
			}, e)),
			n?.changes?.map((e) => /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Change",
				children: /* @__PURE__ */ (0, H.jsxs)("span", {
					className: "inline-flex gap-1.5",
					children: [/* @__PURE__ */ (0, H.jsx)("span", {
						className: "font-medium",
						children: e.kind
					}), /* @__PURE__ */ (0, H.jsx)(Z, { children: e.path })]
				})
			}, `${e.kind}:${e.path}`)),
			r?.host && /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Host",
				children: /* @__PURE__ */ (0, H.jsx)("span", { children: r.host })
			}),
			r?.protocol && /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Protocol",
				children: /* @__PURE__ */ (0, H.jsx)("span", { children: r.protocol })
			}),
			r?.url && /* @__PURE__ */ (0, H.jsx)(X, {
				label: "URL",
				children: /* @__PURE__ */ (0, H.jsx)(Z, { children: r.url })
			}),
			r?.command && /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Command",
				children: /* @__PURE__ */ (0, H.jsx)(Z, { children: r.command })
			}),
			i && /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Server",
				children: /* @__PURE__ */ (0, H.jsx)("span", { children: i.server })
			}),
			i?.message && /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Message",
				children: /* @__PURE__ */ (0, H.jsx)("span", { children: i.message })
			}),
			a?.path && /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Plan",
				children: /* @__PURE__ */ (0, H.jsx)(Z, { children: a.path })
			}),
			e.reason && /* @__PURE__ */ (0, H.jsx)(X, {
				label: "Reason",
				children: /* @__PURE__ */ (0, H.jsx)("span", { children: e.reason })
			})
		]
	});
}
function ba({ request: e }) {
	let t = e.command?.unsandboxed === !0;
	return !e.escalates && !t ? null : /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "flex flex-wrap gap-1.5",
		children: [e.escalates && /* @__PURE__ */ (0, H.jsx)(va, {
			tone: "amber",
			children: "Escalates sandbox"
		}), t && /* @__PURE__ */ (0, H.jsx)(va, {
			tone: "rose",
			children: "Unsandboxed"
		})]
	});
}
function xa({ event: e, request: t, onDecision: n }) {
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "mt-1.5 space-y-1.5",
		"data-approval-kind": t.kind,
		children: [
			/* @__PURE__ */ (0, H.jsx)(ba, { request: t }),
			/* @__PURE__ */ (0, H.jsx)(ya, { request: t }),
			t.kind === "tool" && t.input && /* @__PURE__ */ (0, H.jsx)(_a, {
				language: "json",
				source: JSON.stringify(t.input, null, 2)
			}),
			t.kind === "plan" && t.plan && /* @__PURE__ */ (0, H.jsx)("div", {
				"data-approval-plan": !0,
				className: "rounded-md border border-border bg-background p-density-3 text-sm",
				children: /* @__PURE__ */ (0, H.jsx)(F, { text: t.plan.content })
			}),
			t.kind === "question" && Ai(t.questions ?? []).map((e, t) => /* @__PURE__ */ (0, H.jsx)(fa, {
				question: e,
				index: t
			}, `${e.id}-${t}`)),
			n && /* @__PURE__ */ (0, H.jsx)(Sa, {
				event: e,
				request: t,
				onDecision: n
			})
		]
	});
}
function Sa({ event: e, request: t, onDecision: n }) {
	switch (t.kind) {
		case "permissions": return /* @__PURE__ */ (0, H.jsx)(oa, {
			event: e,
			request: t,
			onDecision: n
		});
		case "elicitation": return t.elicitation ? t.elicitation.mode === "url" ? /* @__PURE__ */ (0, H.jsx)(da, {
			event: e,
			request: t,
			elicitation: t.elicitation,
			onDecision: n
		}) : /* @__PURE__ */ (0, H.jsx)(la, {
			event: e,
			request: t,
			elicitation: t.elicitation,
			onDecision: n
		}) : /* @__PURE__ */ (0, H.jsx)(Ca, { request: t });
		case "plan": return t.plan ? /* @__PURE__ */ (0, H.jsx)(ra, {
			event: e,
			request: t,
			onDecision: n
		}) : /* @__PURE__ */ (0, H.jsx)(Ca, { request: t });
		case "question": return /* @__PURE__ */ (0, H.jsx)(ia, {
			event: e,
			request: t,
			questions: Ai(t.questions ?? []),
			onDecision: n
		});
		case "command":
		case "filesystem":
		case "network":
		case "tool": return /* @__PURE__ */ (0, H.jsx)(na, {
			event: e,
			request: t,
			onDecision: n
		});
	}
}
function Ca({ request: e }) {
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		role: "alert",
		className: "text-xs text-rose-600",
		children: [
			"This ",
			e.kind,
			" approval for ",
			e.tool,
			" is missing its ",
			e.kind,
			" payload."
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.approvals.js
function wa({ approvals: e, requests: t, onResolve: n }) {
	let r = Hr(t), i = !!(e && (e.approved || e.denied || e.cancelled || e.expired || e.denials?.length));
	return !r.length && !i ? /* @__PURE__ */ (0, H.jsx)(zr, { children: "No approval metadata." }) : /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "space-y-density-4",
		children: [r.length ? /* @__PURE__ */ (0, H.jsx)(Ea, {
			requests: r,
			...n ? { onResolve: n } : {}
		}) : null, i ? /* @__PURE__ */ (0, H.jsx)(Ta, { approvals: e }) : null]
	});
}
function Ta({ approvals: e }) {
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "space-y-density-4",
		children: [/* @__PURE__ */ (0, H.jsx)(Vt, { items: [
			J("Approved", e.approved ?? 0),
			J("Denied", e.denied ?? 0),
			J("Cancelled", e.cancelled ?? 0),
			J("Expired", e.expired ?? 0)
		] }), e.denials?.length ? /* @__PURE__ */ (0, H.jsx)(Br, {
			title: "Denials",
			rows: e.denials.map((e, t) => ({
				key: e.toolUseId || `${e.tool}-${t}`,
				title: [e.tool, e.toolUseId].filter(Boolean).join(" "),
				detail: e.reason
			}))
		}) : null]
	});
}
function Ea({ requests: e, onResolve: t }) {
	return /* @__PURE__ */ (0, H.jsxs)("section", { children: [/* @__PURE__ */ (0, H.jsxs)("h3", {
		className: "mb-density-2 flex items-center gap-1.5 text-xs font-semibold uppercase text-amber-600 dark:text-amber-400",
		children: [
			/* @__PURE__ */ (0, H.jsx)(_, {
				icon: _e,
				className: "size-3.5"
			}),
			"Awaiting approval (",
			e.length,
			")"
		]
	}), /* @__PURE__ */ (0, H.jsx)("ul", {
		className: "space-y-density-2",
		children: e.map((e) => /* @__PURE__ */ (0, H.jsx)("li", { children: /* @__PURE__ */ (0, H.jsx)(Da, {
			request: e,
			...t ? { onResolve: t } : {}
		}) }, e.id))
	})] });
}
function Da({ request: e, onResolve: t }) {
	let [n, r] = (0, K.useState)(void 0), i = {
		type: "dynamic-tool",
		toolName: e.tool,
		toolCallId: e.toolCallId || e.id,
		state: "approval-requested",
		input: e.input,
		approval: { id: e.id }
	}, a = e.request, o = t ? async (n) => {
		let r = Ur(n);
		await (r ? t(e.id, n.allow ? "approve" : "deny", n.message, r) : t(e.id, n.allow ? "approve" : "deny", n.message));
	} : void 0;
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "rounded-md border border-amber-300/60 bg-amber-50/40 p-density-3 dark:border-amber-800/60 dark:bg-amber-950/20",
		children: [
			/* @__PURE__ */ (0, H.jsxs)("div", {
				className: "mb-1 flex flex-wrap items-center justify-between gap-2 text-[11px] text-muted-foreground",
				children: [/* @__PURE__ */ (0, H.jsx)("span", { children: e.requestedBy ? `Requested by ${e.requestedBy}` : "Requested" }), /* @__PURE__ */ (0, H.jsxs)("span", {
					className: "flex gap-density-3",
					children: [e.createdAt ? /* @__PURE__ */ (0, H.jsxs)("span", {
						title: V(e.createdAt),
						children: [Oa(e.createdAt), " ago"]
					}) : null, e.expiresAt ? /* @__PURE__ */ (0, H.jsx)("span", {
						title: V(e.expiresAt),
						children: ka(e.expiresAt)
					}) : null]
				})]
			}),
			a ? /* @__PURE__ */ (0, H.jsxs)("div", {
				className: "not-prose",
				children: [/* @__PURE__ */ (0, H.jsx)("div", {
					className: "font-medium text-foreground",
					children: e.tool
				}), /* @__PURE__ */ (0, H.jsx)(xa, {
					event: {
						id: e.id,
						kind: "tool",
						tool: e.tool,
						pending: !0,
						approvalId: e.id,
						approvalKind: a.kind,
						approvalRequest: a
					},
					request: a,
					onDecision: o
				})]
			}) : /* @__PURE__ */ (0, H.jsx)(Pr, {
				part: i,
				defaultOpen: !0,
				onApprove: (e, n, i) => {
					if (t) return r(void 0), Promise.resolve(t(e, n ? "approve" : "deny", i)).catch((e) => {
						r(e instanceof Error ? e.message : String(e));
					});
				}
			}),
			n ? /* @__PURE__ */ (0, H.jsx)("p", {
				role: "alert",
				className: "mt-1.5 pl-4 text-xs text-destructive",
				children: n
			}) : null
		]
	});
}
function Oa(e) {
	return Bt(e) || "0s";
}
function ka(e) {
	let t = new Date(e).getTime();
	if (Number.isNaN(t)) return "";
	let n = Date.now();
	if (t <= n) return "expired";
	let r = Bt(new Date(n).toISOString(), e);
	return r ? `${r} left` : "";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.panels.js
function Aa({ tab: e, detail: t, session: n, onPlanChange: r, onResolveApproval: i }) {
	switch (e) {
		case "output": return /* @__PURE__ */ (0, H.jsx)(ja, { value: t?.structuredOutput });
		case "verification": return /* @__PURE__ */ (0, H.jsx)(ln, { verifications: t?.verifications });
		case "files": return /* @__PURE__ */ (0, H.jsx)(qt, { files: t?.files });
		case "plan": return /* @__PURE__ */ (0, H.jsx)(rn, {
			plan: t?.plan,
			...r ? { onChange: r } : {}
		});
		case "approvals": return /* @__PURE__ */ (0, H.jsx)(wa, {
			approvals: t?.approvals,
			requests: t?.requests,
			...i ? { onResolve: i } : {}
		});
		case "costs": return /* @__PURE__ */ (0, H.jsx)(Ma, {
			usage: t?.usage,
			cost: t?.cost,
			toolCosts: t?.toolCosts
		});
		case "metadata": return /* @__PURE__ */ (0, H.jsx)(Pa, { session: t });
		case "raw": return /* @__PURE__ */ (0, H.jsx)(Ra, { value: t ?? n });
		default: return null;
	}
}
function ja({ value: e }) {
	return e == null ? /* @__PURE__ */ (0, H.jsx)(zr, { children: "No structured output." }) : /* @__PURE__ */ (0, H.jsx)(R, {
		language: "json",
		source: Va(e),
		copyable: !0,
		jsonDefaultOpenDepth: 3
	});
}
function Ma({ usage: e, cost: t, toolCosts: n }) {
	return !e && !t && !n?.length ? /* @__PURE__ */ (0, H.jsx)(zr, { children: "No cost metadata." }) : /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "space-y-density-4",
		children: [/* @__PURE__ */ (0, H.jsx)(Vt, { items: [
			J("Tokens", Ha(e ?? t)),
			J("Cost", Ua(t)),
			J("Input", U((e ?? t)?.inputTokens)),
			J("Output", U((e ?? t)?.outputTokens)),
			J("Reasoning", U((e ?? t)?.reasoningTokens)),
			J("Cache Read", U((e ?? t)?.cacheReadTokens)),
			J("Cache Write", U((e ?? t)?.cacheWriteTokens))
		] }), n?.length ? /* @__PURE__ */ (0, H.jsx)(Na, { costs: n }) : null]
	});
}
function Na({ costs: e }) {
	return /* @__PURE__ */ (0, H.jsx)("div", {
		className: "overflow-auto rounded-md border border-border",
		children: /* @__PURE__ */ (0, H.jsxs)("table", {
			className: "w-full min-w-[560px] border-collapse text-left text-sm",
			children: [/* @__PURE__ */ (0, H.jsx)("thead", {
				className: "bg-muted/60 text-xs text-muted-foreground",
				children: /* @__PURE__ */ (0, H.jsxs)("tr", { children: [
					/* @__PURE__ */ (0, H.jsx)(za, { children: "Model" }),
					/* @__PURE__ */ (0, H.jsx)(za, { children: "Tokens" }),
					/* @__PURE__ */ (0, H.jsx)(za, { children: "Input" }),
					/* @__PURE__ */ (0, H.jsx)(za, { children: "Output" }),
					/* @__PURE__ */ (0, H.jsx)(za, { children: "Cache" }),
					/* @__PURE__ */ (0, H.jsx)(za, { children: "Cost" })
				] })
			}), /* @__PURE__ */ (0, H.jsx)("tbody", {
				className: "divide-y divide-border",
				children: e.map((e, t) => /* @__PURE__ */ (0, H.jsxs)("tr", { children: [
					/* @__PURE__ */ (0, H.jsx)(Ba, { children: e.model || Vr("unknown") }),
					/* @__PURE__ */ (0, H.jsx)(Ba, { children: U(Gt(e)) }),
					/* @__PURE__ */ (0, H.jsx)(Ba, { children: U(e.inputTokens) }),
					/* @__PURE__ */ (0, H.jsx)(Ba, { children: U(e.outputTokens) }),
					/* @__PURE__ */ (0, H.jsx)(Ba, { children: U((e.cacheReadTokens ?? 0) + (e.cacheWriteTokens ?? 0)) }),
					/* @__PURE__ */ (0, H.jsx)(Ba, { children: Ua(e) })
				] }, `${e.model || "model"}-${t}`))
			})]
		})
	});
}
function Pa({ session: e }) {
	if (!e) return /* @__PURE__ */ (0, H.jsx)(zr, { children: "No unified session metadata." });
	let t = [
		J("ID", e.id),
		J("Source", e.source),
		J("Project", e.project),
		J("CWD", e.cwd),
		J("History", e.historyFile),
		J("Model", e.model),
		J("Provider", e.provider),
		J("Mode", e.modelMode),
		J("Effort", e.reasoningEffort),
		J("Version", e.version),
		J("Git", Wa(e.git)),
		J("Started", V(e.startedAt)),
		J("Ended", V(e.endedAt)),
		J("Duration", Bt(e.startedAt, e.endedAt)),
		J("Live", Ga(e.live)),
		J("Health", Ka(e.health))
	];
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "space-y-density-4",
		children: [
			/* @__PURE__ */ (0, H.jsx)(Vt, { items: t }),
			/* @__PURE__ */ (0, H.jsx)(Q, {
				title: "Capabilities",
				value: e.capabilities
			}),
			/* @__PURE__ */ (0, H.jsx)(Q, {
				title: "Context",
				value: e.context
			}),
			/* @__PURE__ */ (0, H.jsx)(Q, {
				title: "Budget",
				value: e.budget
			}),
			/* @__PURE__ */ (0, H.jsx)(Q, {
				title: "Events",
				value: e.events
			}),
			/* @__PURE__ */ (0, H.jsx)(Q, {
				title: "Prompt",
				value: e.prompt
			}),
			e.hook ? /* @__PURE__ */ (0, H.jsx)(Fa, { hook: e.hook }) : null
		]
	});
}
function Fa({ hook: e }) {
	let t = [
		J("State file", e.stateFile),
		J("Process", [e.alive ? "alive" : "not running", e.pid ? `pid ${e.pid}` : ""].filter(Boolean).join(" - ")),
		J("Socket", e.socket ? "known" : "unknown"),
		J("Waiter", e.waiterArmed && e.waiter ? `armed until ${V(e.waiter.expiresAt)}` : "not armed"),
		J("Surface", Ia(e.surface)),
		J("Turns", e.turns ? [String(e.turns.count), e.turns.lastEvent ? `last ${e.turns.lastEvent}` : ""].filter(Boolean).join(" - ") : void 0),
		J("Inbox", La(e.inbox)),
		J("Updated", V(e.updatedAt)),
		J("Ended", e.endedAt ? V(e.endedAt) : void 0)
	];
	return /* @__PURE__ */ (0, H.jsxs)(H.Fragment, { children: [
		/* @__PURE__ */ (0, H.jsxs)("section", { children: [/* @__PURE__ */ (0, H.jsx)("h3", {
			className: "mb-density-2 text-xs font-semibold uppercase text-muted-foreground",
			children: "Captain hook"
		}), /* @__PURE__ */ (0, H.jsx)(Vt, { items: t })] }),
		/* @__PURE__ */ (0, H.jsx)(Q, {
			title: "Lineage",
			value: e.lineage
		}),
		/* @__PURE__ */ (0, H.jsx)(Q, {
			title: "Launch",
			value: e.launch
		}),
		/* @__PURE__ */ (0, H.jsx)(Q, {
			title: "Owner metadata",
			value: e.metadata
		})
	] });
}
function Ia(e) {
	let t = e?.surfaceRef || e?.surfaceId;
	if (!t) return;
	let n = e?.workspace || e?.workspaceId;
	return n ? `${t} (${n})` : t;
}
function La(e) {
	let t = [
		"queued",
		"delivered",
		"read"
	].filter((t) => e?.[t]).map((t) => `${e[t]} ${t}`);
	return t.length > 0 ? t.join(", ") : void 0;
}
function Ra({ value: e }) {
	return /* @__PURE__ */ (0, H.jsx)(R, {
		language: "json",
		source: Va(e),
		copyable: !0,
		jsonDefaultOpenDepth: 1
	});
}
function Q({ title: e, value: t }) {
	return t == null || Array.isArray(t) && t.length === 0 ? null : /* @__PURE__ */ (0, H.jsxs)("section", { children: [/* @__PURE__ */ (0, H.jsx)("h3", {
		className: "mb-density-2 text-xs font-semibold uppercase text-muted-foreground",
		children: e
	}), /* @__PURE__ */ (0, H.jsx)(R, {
		language: "json",
		source: Va(t),
		jsonDefaultOpenDepth: 1
	})] });
}
function za({ children: e }) {
	return /* @__PURE__ */ (0, H.jsx)("th", {
		className: "px-density-3 py-density-2 font-medium",
		children: e
	});
}
function Ba({ children: e }) {
	return /* @__PURE__ */ (0, H.jsx)("td", {
		className: "px-density-3 py-density-2",
		children: e
	});
}
function Va(e) {
	if (typeof e == "string") try {
		return JSON.stringify(JSON.parse(e), null, 2);
	} catch {
		return e;
	}
	try {
		return JSON.stringify(e, null, 2);
	} catch {
		return String(e);
	}
}
function Ha(e) {
	let t = Gt(e);
	return t ? `${U(t)} tokens` : Vr("-");
}
function Ua(e) {
	let t = G(e);
	return t ? W(t) : Vr("-");
}
function Wa(e) {
	return e ? [
		e.branch,
		e.commit,
		e.worktree,
		e.diff ? "diff" : ""
	].filter(Boolean).join(" ") : "";
}
function Ga(e) {
	return e ? [
		e.status || (e.active ? "active" : "inactive"),
		e.pid ? `pid ${e.pid}` : "",
		e.command
	].filter(Boolean).join(" - ") : "";
}
function Ka(e) {
	return e?.map((e) => `${e.severity}:${e.kind}`).join(", ") ?? "";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.composer-slot.js
function qa({ children: e }) {
	return /* @__PURE__ */ (0, H.jsx)("div", {
		className: "shrink-0 border-t border-border bg-background p-density-3 pb-[max(calc(var(--spacing-unit)*3),env(safe-area-inset-bottom))]",
		children: e
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/ContextMeter.bar.js
function Ja({ pct: e, provider: t, executionMode: n, model: r, modelIcon: i, modelIconClassName: a, effort: o, barClassName: s, textClassName: c, className: l }) {
	let u = i ?? Rt(t) ?? I, d = jt(n), f = o ? zt(o) : void 0;
	return /* @__PURE__ */ (0, H.jsxs)("span", {
		className: z("inline-flex items-center gap-1.5 rounded border border-border px-1.5 py-0.5 text-[11px] text-muted-foreground", l),
		"aria-label": e === void 0 ? "Context unavailable" : `Context ${e}% used`,
		children: [
			/* @__PURE__ */ (0, H.jsx)("span", {
				"data-context-identity": "provider",
				"data-context-provider": t ?? "unknown",
				title: t ? `Provider: ${t}` : "Provider",
				className: "inline-flex shrink-0",
				children: /* @__PURE__ */ (0, H.jsx)(_, {
					icon: u,
					className: z("size-3.5", a ?? Mt(t))
				})
			}),
			r ? /* @__PURE__ */ (0, H.jsx)("span", {
				"data-context-identity": "model",
				className: "min-w-0 max-w-32 truncate font-medium text-foreground",
				title: r,
				children: Ft(r)
			}) : null,
			d ? /* @__PURE__ */ (0, H.jsx)("span", {
				"data-context-identity": "mode",
				"data-context-mode": n,
				title: `Mode: ${n}`,
				className: "inline-flex shrink-0",
				children: /* @__PURE__ */ (0, H.jsx)(_, {
					icon: d,
					className: "size-3.5"
				})
			}) : null,
			f && o ? /* @__PURE__ */ (0, H.jsx)("span", {
				"data-context-identity": "effort",
				"data-context-effort": o,
				title: `${kt(o)} effort`,
				className: "inline-flex shrink-0",
				children: /* @__PURE__ */ (0, H.jsx)(_, {
					icon: f,
					className: z("size-3.5", It(o))
				})
			}) : null,
			/* @__PURE__ */ (0, H.jsxs)("span", {
				"data-context-identity": "progress",
				className: "inline-flex shrink-0 items-center",
				children: [/* @__PURE__ */ (0, H.jsx)("span", {
					"data-context-progress": "horizontal",
					"aria-hidden": "true",
					className: "h-1.5 w-16 overflow-hidden rounded-full bg-muted max-md:hidden @max-[48rem]:hidden",
					children: /* @__PURE__ */ (0, H.jsx)("span", {
						className: z("block h-full rounded-full transition-all", s),
						style: { width: `${e ?? 0}%` }
					})
				}), /* @__PURE__ */ (0, H.jsx)("span", {
					"data-context-progress": "vertical",
					"aria-hidden": "true",
					className: "relative hidden h-4 w-1.5 overflow-hidden rounded-full bg-muted max-md:inline-flex @max-[48rem]:inline-flex",
					children: /* @__PURE__ */ (0, H.jsx)("span", {
						className: z("absolute inset-x-0 bottom-0 block w-full rounded-full transition-all", s),
						style: { height: `${e ?? 0}%` }
					})
				})]
			}),
			/* @__PURE__ */ (0, H.jsx)("span", {
				"data-context-identity": "percentage",
				className: z("shrink-0 font-medium tabular-nums", c),
				children: e === void 0 ? "—" : `${e}%`
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/ContextMeter.styles.js
var Ya = 2e3, Xa = 2 * Math.PI * 15;
function Za(e) {
	return e > 80 ? "bg-red-600 [[data-theme=dark]_&]:bg-red-400" : e > 50 ? "bg-amber-700 [[data-theme=dark]_&]:bg-amber-400" : "bg-emerald-600 [[data-theme=dark]_&]:bg-emerald-400";
}
function Qa(e) {
	return e > 80 ? "text-red-600 [[data-theme=dark]_&]:text-red-400" : e > 50 ? "text-amber-700 [[data-theme=dark]_&]:text-amber-400" : "text-emerald-600 [[data-theme=dark]_&]:text-emerald-400";
}
function $a(e) {
	return e > 80 ? "text-red-700 [[data-theme=dark]_&]:text-red-400" : e > 50 ? "text-amber-700 [[data-theme=dark]_&]:text-amber-400" : "text-emerald-700 [[data-theme=dark]_&]:text-emerald-400";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/ContextMeter.js
function $({ label: e, value: t }) {
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "flex justify-between gap-4",
		children: [/* @__PURE__ */ (0, H.jsx)("span", {
			className: "text-muted-foreground",
			children: e
		}), /* @__PURE__ */ (0, H.jsx)("span", {
			className: "font-medium tabular-nums",
			children: t
		})]
	});
}
function eo(e, t) {
	return [
		{
			label: "Input",
			tokens: e?.input,
			cost: t?.input
		},
		{
			label: "Output",
			tokens: e?.output,
			cost: t?.output
		},
		{
			label: "Reasoning",
			tokens: e?.reasoning,
			cost: t?.reasoning
		},
		{
			label: "Cache read",
			tokens: e?.cacheRead,
			cost: t?.cacheRead
		},
		{
			label: "Cache write",
			tokens: e?.cacheWrite,
			cost: t?.cacheWrite
		}
	].filter((e) => (e.tokens ?? 0) > 0 || (e.cost ?? 0) > 0);
}
function to({ rows: e, totalTokens: t, totalCost: n, showTokens: r, showCost: i }) {
	let a = "px-1 py-0.5 text-right tabular-nums";
	return /* @__PURE__ */ (0, H.jsxs)("table", {
		className: "w-full border-collapse",
		children: [/* @__PURE__ */ (0, H.jsx)("thead", { children: /* @__PURE__ */ (0, H.jsxs)("tr", {
			className: "text-[10px] uppercase tracking-wide text-muted-foreground",
			children: [
				/* @__PURE__ */ (0, H.jsx)("th", { className: "px-1 py-0.5 text-left font-medium" }),
				r && /* @__PURE__ */ (0, H.jsx)("th", {
					className: "px-1 py-0.5 text-right font-medium",
					children: "Tokens"
				}),
				i && /* @__PURE__ */ (0, H.jsx)("th", {
					className: "px-1 py-0.5 text-right font-medium",
					children: "Cost"
				})
			]
		}) }), /* @__PURE__ */ (0, H.jsxs)("tbody", { children: [e.map((e) => /* @__PURE__ */ (0, H.jsxs)("tr", { children: [
			/* @__PURE__ */ (0, H.jsx)("td", {
				className: "px-1 py-0.5 text-left text-muted-foreground",
				children: e.label
			}),
			r && /* @__PURE__ */ (0, H.jsx)("td", {
				className: a,
				children: e.tokens ? U(e.tokens) : /* @__PURE__ */ (0, H.jsx)("span", {
					className: "text-muted-foreground/50",
					children: "—"
				})
			}),
			i && /* @__PURE__ */ (0, H.jsx)("td", {
				className: a,
				children: e.cost ? W(e.cost) : /* @__PURE__ */ (0, H.jsx)("span", {
					className: "text-muted-foreground/50",
					children: "—"
				})
			})
		] }, e.label)), /* @__PURE__ */ (0, H.jsxs)("tr", {
			className: "border-t border-border font-medium",
			children: [
				/* @__PURE__ */ (0, H.jsx)("td", {
					className: "px-1 py-0.5 text-left",
					children: "Total"
				}),
				r && /* @__PURE__ */ (0, H.jsx)("td", {
					className: a,
					children: U(t)
				}),
				i && /* @__PURE__ */ (0, H.jsx)("td", {
					className: a,
					children: W(n)
				})
			]
		})] })]
	});
}
function no({ mode: e = "bar", usedPercent: t, usedTokens: n, windowTokens: r, messageCount: i, sessionId: o, captainSessionId: s, providerSessionId: c, threadId: u, turnId: d, provider: p, executionMode: m, model: h, modelIcon: g, modelIconClassName: v, effort: y, tokens: b, cost: x, budget: S, className: C }) {
	let [w, T] = (0, K.useState)(), E = (0, K.useRef)(void 0);
	(0, K.useEffect)(() => () => {
		E.current !== void 0 && window.clearTimeout(E.current);
	}, []);
	let D = t === void 0 ? void 0 : Math.min(100, Math.max(0, Math.round(t))), O = D === void 0 ? "text-muted-foreground" : $a(D), k = D === void 0 ? "bg-muted" : Za(D), A = b?.total ?? 0, j = x?.total ?? 0, M = y ? zt(y) : void 0, N = y ? It(y) : void 0, ee = [
		o ? {
			key: "session",
			label: "Session",
			value: o
		} : void 0,
		s ? {
			key: "captain-session",
			label: "Captain session",
			value: s
		} : void 0,
		c ? {
			key: "provider-session",
			label: "Provider session",
			value: c
		} : void 0,
		u ? {
			key: "thread",
			label: "Thread",
			value: u
		} : void 0,
		d ? {
			key: "turn",
			label: "Turn",
			value: d
		} : void 0
	].filter((e) => e !== void 0), te = async (e) => {
		E.current !== void 0 && window.clearTimeout(E.current);
		try {
			await navigator.clipboard.writeText(e.value), T({
				identity: e.key,
				value: e.value,
				status: "copied"
			});
		} catch {
			T({
				identity: e.key,
				value: e.value,
				status: "failed"
			});
		}
		E.current = window.setTimeout(() => T(void 0), Ya);
	}, ne = e === "gauge" ? /* @__PURE__ */ (0, H.jsx)("span", {
		className: z("inline-flex items-center rounded-md px-2.5 py-1.5 text-xs text-muted-foreground transition-colors hover:bg-accent hover:text-foreground", C),
		"aria-label": D === void 0 ? "Context unavailable" : `Context ${D}% used`,
		children: /* @__PURE__ */ (0, H.jsxs)("span", {
			className: "relative inline-flex size-9 shrink-0 items-center justify-center",
			children: [/* @__PURE__ */ (0, H.jsxs)("svg", {
				"data-context-gauge-ring": !0,
				"aria-hidden": "true",
				width: "36",
				height: "36",
				viewBox: "0 0 36 36",
				className: z("absolute inset-0", D === void 0 ? "text-muted-foreground" : Qa(D)),
				children: [/* @__PURE__ */ (0, H.jsx)("circle", {
					cx: "18",
					cy: "18",
					r: 15,
					fill: "none",
					stroke: "currentColor",
					strokeWidth: "3",
					opacity: "0.15"
				}), /* @__PURE__ */ (0, H.jsx)("circle", {
					cx: "18",
					cy: "18",
					r: 15,
					fill: "none",
					stroke: "currentColor",
					strokeWidth: "3",
					strokeDasharray: Xa,
					strokeDashoffset: (1 - (D ?? 0) / 100) * Xa,
					strokeLinecap: "round",
					transform: "rotate(-90 18 18)"
				})]
			}), g ? /* @__PURE__ */ (0, H.jsx)(_, {
				icon: g,
				className: z("relative size-5", v)
			}) : /* @__PURE__ */ (0, H.jsx)("span", {
				className: z("relative text-[9px] font-semibold tabular-nums", O),
				children: D ?? "—"
			})]
		})
	}) : /* @__PURE__ */ (0, H.jsx)(Ja, {
		pct: D,
		barClassName: k,
		textClassName: O,
		...p ? { provider: p } : {},
		...m ? { executionMode: m } : {},
		...h ? { model: h } : {},
		...g ? { modelIcon: g } : {},
		...v ? { modelIconClassName: v } : {},
		...y ? { effort: y } : {},
		...C ? { className: C } : {}
	});
	return /* @__PURE__ */ (0, H.jsx)(f, {
		trigger: ne,
		placement: "bottom",
		delay: 200,
		cardClassName: "w-72 p-3",
		children: /* @__PURE__ */ (0, H.jsxs)("div", {
			className: "space-y-2.5 text-xs",
			children: [
				/* @__PURE__ */ (0, H.jsxs)("div", {
					className: "flex items-center justify-between gap-2",
					children: [/* @__PURE__ */ (0, H.jsx)("span", {
						className: "font-semibold",
						children: "Context usage"
					}), /* @__PURE__ */ (0, H.jsx)("span", {
						className: z("font-semibold tabular-nums", O),
						children: D === void 0 ? "Unavailable" : `${D}%`
					})]
				}),
				(h || y) && /* @__PURE__ */ (0, H.jsxs)("div", {
					className: "flex items-center justify-between gap-3 border-b border-border pb-2",
					children: [h ? /* @__PURE__ */ (0, H.jsxs)("div", {
						className: "flex min-w-0 items-center gap-2",
						children: [g && /* @__PURE__ */ (0, H.jsx)(_, {
							icon: g,
							className: z("size-4 shrink-0", v)
						}), /* @__PURE__ */ (0, H.jsx)("span", {
							className: "truncate font-medium",
							title: h,
							children: h
						})]
					}) : null, y ? /* @__PURE__ */ (0, H.jsxs)("span", {
						className: z("inline-flex shrink-0 items-center gap-1 font-medium", N),
						children: [
							M ? /* @__PURE__ */ (0, H.jsx)(M, { className: "size-3.5" }) : null,
							kt(y),
							" effort"
						]
					}) : null]
				}),
				(ee.length > 0 || p || m) && /* @__PURE__ */ (0, H.jsxs)("div", {
					className: "space-y-1.5 border-b border-border pb-2",
					children: [
						ee.map((e) => {
							let t = w?.identity === e.key && w.value === e.value ? w.status : void 0;
							return /* @__PURE__ */ (0, H.jsxs)("div", {
								className: "flex items-center justify-between gap-4",
								children: [/* @__PURE__ */ (0, H.jsx)("span", {
									className: "text-muted-foreground",
									children: e.label
								}), /* @__PURE__ */ (0, H.jsxs)("button", {
									type: "button",
									"aria-label": t === "copied" ? `${e.label} ID copied` : t === "failed" ? `${e.label} ID copy failed` : `Copy ${e.label.toLowerCase()} ID`,
									title: e.value,
									className: z("flex min-w-0 max-w-48 items-center gap-1.5 font-medium hover:text-foreground", t === "failed" && "text-destructive"),
									onClick: () => void te(e),
									children: [/* @__PURE__ */ (0, H.jsx)("span", {
										className: "truncate font-mono",
										children: e.value
									}), /* @__PURE__ */ (0, H.jsx)(_, {
										icon: t === "copied" ? l : a,
										className: "size-3.5 shrink-0"
									})]
								})]
							}, e.key);
						}),
						p ? /* @__PURE__ */ (0, H.jsx)($, {
							label: "Provider",
							value: p
						}) : null,
						m ? /* @__PURE__ */ (0, H.jsx)($, {
							label: "Mode",
							value: m
						}) : null
					]
				}),
				/* @__PURE__ */ (0, H.jsxs)("div", {
					className: "space-y-1.5",
					children: [
						/* @__PURE__ */ (0, H.jsx)("div", {
							className: "h-1.5 overflow-hidden rounded-full bg-muted",
							children: /* @__PURE__ */ (0, H.jsx)("div", {
								className: z("h-full rounded-full", k),
								style: { width: `${D ?? 0}%` }
							})
						}),
						r !== void 0 && n !== void 0 && D !== void 0 ? /* @__PURE__ */ (0, H.jsxs)(H.Fragment, { children: [/* @__PURE__ */ (0, H.jsx)($, {
							label: "Window",
							value: `${U(n)} / ${U(r)}`
						}), /* @__PURE__ */ (0, H.jsx)($, {
							label: "Free",
							value: `${100 - D}%`
						})] }) : /* @__PURE__ */ (0, H.jsx)($, {
							label: "Used",
							value: D === void 0 ? "Unavailable" : `${D}%`
						}),
						i == null ? null : /* @__PURE__ */ (0, H.jsx)($, {
							label: "Messages",
							value: String(i)
						})
					]
				}),
				(A > 0 || j > 0 || S) && /* @__PURE__ */ (0, H.jsxs)("div", {
					className: "space-y-1.5 border-t border-border pt-2",
					children: [(A > 0 || j > 0) && /* @__PURE__ */ (0, H.jsx)(to, {
						rows: eo(b, x),
						totalTokens: A,
						totalCost: j,
						showTokens: A > 0,
						showCost: j > 0
					}), S?.total != null && S.total > 0 ? /* @__PURE__ */ (0, H.jsx)($, {
						label: "Budget",
						value: `${W(S.used ?? 0)} / ${W(S.total)}`
					}) : S?.remaining == null ? S?.used != null && S.used > 0 ? /* @__PURE__ */ (0, H.jsx)($, {
						label: "Budget",
						value: W(S?.used ?? 0)
					}) : null : /* @__PURE__ */ (0, H.jsx)($, {
						label: "Budget left",
						value: W(S.remaining)
					})]
				})
			]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/session-tones.js
var ro = {
	sky: {
		text: "text-sky-700 [[data-theme=dark]_&]:text-sky-400",
		disc: "bg-sky-100 text-sky-700 [[data-theme=dark]_&]:bg-sky-500/15 [[data-theme=dark]_&]:text-sky-300",
		border: "border-sky-500 [[data-theme=dark]_&]:border-sky-400"
	},
	amber: {
		text: "text-amber-700 [[data-theme=dark]_&]:text-amber-400",
		disc: "bg-amber-100 text-amber-700 [[data-theme=dark]_&]:bg-amber-500/15 [[data-theme=dark]_&]:text-amber-300",
		border: "border-amber-500 [[data-theme=dark]_&]:border-amber-400"
	},
	violet: {
		text: "text-violet-700 [[data-theme=dark]_&]:text-violet-400",
		disc: "bg-violet-100 text-violet-700 [[data-theme=dark]_&]:bg-violet-500/15 [[data-theme=dark]_&]:text-violet-300",
		border: "border-violet-500 [[data-theme=dark]_&]:border-violet-400"
	},
	emerald: {
		text: "text-emerald-700 [[data-theme=dark]_&]:text-emerald-400",
		disc: "bg-emerald-100 text-emerald-700 [[data-theme=dark]_&]:bg-emerald-500/15 [[data-theme=dark]_&]:text-emerald-300",
		border: "border-emerald-500 [[data-theme=dark]_&]:border-emerald-400"
	},
	teal: {
		text: "text-teal-700 [[data-theme=dark]_&]:text-teal-400",
		disc: "bg-teal-100 text-teal-700 [[data-theme=dark]_&]:bg-teal-500/15 [[data-theme=dark]_&]:text-teal-300",
		border: "border-teal-500 [[data-theme=dark]_&]:border-teal-400"
	},
	orange: {
		text: "text-orange-700 [[data-theme=dark]_&]:text-orange-400",
		disc: "bg-orange-100 text-orange-700 [[data-theme=dark]_&]:bg-orange-500/15 [[data-theme=dark]_&]:text-orange-300",
		border: "border-orange-500 [[data-theme=dark]_&]:border-orange-400"
	},
	rose: {
		text: "text-rose-700 [[data-theme=dark]_&]:text-rose-400",
		disc: "bg-rose-100 text-rose-700 [[data-theme=dark]_&]:bg-rose-500/15 [[data-theme=dark]_&]:text-rose-300",
		border: "border-rose-500 [[data-theme=dark]_&]:border-rose-400"
	},
	indigo: {
		text: "text-indigo-700 [[data-theme=dark]_&]:text-indigo-400",
		disc: "bg-indigo-100 text-indigo-700 [[data-theme=dark]_&]:bg-indigo-500/15 [[data-theme=dark]_&]:text-indigo-300",
		border: "border-indigo-500 [[data-theme=dark]_&]:border-indigo-400"
	},
	fuchsia: {
		text: "text-fuchsia-700 [[data-theme=dark]_&]:text-fuchsia-400",
		disc: "bg-fuchsia-100 text-fuchsia-700 [[data-theme=dark]_&]:bg-fuchsia-500/15 [[data-theme=dark]_&]:text-fuchsia-300",
		border: "border-fuchsia-500 [[data-theme=dark]_&]:border-fuchsia-400"
	},
	pink: {
		text: "text-pink-700 [[data-theme=dark]_&]:text-pink-400",
		disc: "bg-pink-100 text-pink-700 [[data-theme=dark]_&]:bg-pink-500/15 [[data-theme=dark]_&]:text-pink-300",
		border: "border-pink-500 [[data-theme=dark]_&]:border-pink-400"
	},
	slate: {
		text: "text-muted-foreground",
		disc: "bg-muted text-muted-foreground",
		border: "border-border"
	}
};
function io(e) {
	return ro[e];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.header.js
function ao(e) {
	return !!(e.context || e.sessionId || e.model);
}
function oo({ metadata: e, mode: t, className: n }) {
	if (!ao(e)) return null;
	let r = e.context, i = e.provider ? Rt(e.provider) : void 0;
	return /* @__PURE__ */ (0, H.jsx)(no, {
		mode: t,
		...n ? { className: n } : {},
		usedPercent: r ? 100 - r.freePercent : void 0,
		...r ? {
			usedTokens: r.usedTokens,
			windowTokens: r.windowTokens
		} : {},
		...e.sessionId ? { sessionId: e.sessionId } : {},
		...e.executionMode ? { executionMode: e.executionMode } : {},
		...e.model ? { model: e.model } : {},
		...e.reasoningEffort ? { effort: e.reasoningEffort } : {},
		...i ? { modelIcon: i } : {},
		...e.provider ? {
			provider: e.provider,
			modelIconClassName: Mt(e.provider)
		} : {},
		...e.usage ? { tokens: {
			input: e.usage.inputTokens,
			output: e.usage.outputTokens,
			reasoning: e.usage.reasoningTokens,
			cacheRead: e.usage.cacheReadTokens,
			cacheWrite: e.usage.cacheWriteTokens,
			total: Gt(e.usage)
		} } : {},
		...e.cost ? { cost: {
			input: e.cost.inputCost,
			output: e.cost.outputCost,
			reasoning: e.cost.reasoningCost,
			cacheRead: e.cost.cacheReadCost,
			cacheWrite: e.cost.cacheWriteCost,
			total: G(e.cost)
		} } : {},
		...e.budget ? { budget: e.budget } : {}
	});
}
function so({ metadata: e, showContextMeter: t }) {
	let n = [
		lo("tool", e.capabilities?.tools),
		lo("mcp", e.capabilities?.pendingMcpServers),
		lo("agent", e.capabilities?.agents),
		lo("skill", e.capabilities?.skills)
	].filter(Boolean), r = [
		...e.turns?.length ? [{
			key: "turns",
			label: uo(e.turns.length, "turn")
		}] : [],
		...n,
		...!e.context && e.budget ? [{
			key: "budget",
			label: fo(e.budget)
		}] : [],
		...e.events?.length ? [{
			key: "events",
			label: uo(e.events.length, "event")
		}] : []
	], i = co(e.permissionMode), a = t && ao(e);
	return r.length === 0 && !i && !a ? null : /* @__PURE__ */ (0, H.jsxs)(H.Fragment, { children: [
		r.map((e) => /* @__PURE__ */ (0, H.jsx)("span", {
			title: e.title,
			className: "inline-flex max-w-40 items-center rounded border border-border px-1.5 py-0.5 text-[11px] text-muted-foreground",
			children: /* @__PURE__ */ (0, H.jsx)("span", {
				className: "truncate",
				children: e.label
			})
		}, e.key)),
		i && /* @__PURE__ */ (0, H.jsxs)("span", {
			title: `Permission mode: ${i.label}`,
			className: "inline-flex max-w-40 items-center gap-1 rounded border border-border px-1.5 py-0.5 text-[11px] text-muted-foreground",
			children: [i.icon && /* @__PURE__ */ (0, H.jsx)(_, {
				icon: i.icon,
				className: `size-3 shrink-0 ${io(i.tone).text}`
			}), /* @__PURE__ */ (0, H.jsx)("span", {
				className: "truncate",
				children: i.label
			})]
		}),
		a ? /* @__PURE__ */ (0, H.jsx)(oo, {
			metadata: e,
			mode: "bar"
		}) : null
	] });
}
function co(e) {
	if (!e) return;
	let t = Wt.find((t) => t === e), n = t ? Jr[t] : void 0;
	return {
		label: n?.label ?? e,
		icon: n?.icon,
		tone: n?.tone ?? "slate"
	};
}
function lo(e, t) {
	let n = t?.length ?? 0;
	return n ? {
		key: e,
		label: uo(n, e),
		title: t?.join(", ")
	} : null;
}
function uo(e, t) {
	return t === "mcp" ? `${e} mcp` : `${e} ${t}${e === 1 ? "" : "s"}`;
}
function fo(e) {
	return e.total !== void 0 && e.total > 0 ? `budget ${po(e.used ?? 0)}/${po(e.total)}` : e.remaining === void 0 ? e.used === void 0 ? "budget" : `budget ${po(e.used)} used` : `budget ${po(e.remaining)} left`;
}
function po(e) {
	return e < 1 || !Number.isInteger(e) ? `$${e.toFixed(2)}` : `$${e.toFixed(0)}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.summary.js
function mo({ session: e }) {
	let t = At(e.modelMode), n = e.provider || t?.family, r = Rt(n) ?? I, i = Mt(n), a = e.reasoningEffort?.trim(), o = a ? qr(a) : void 0, s = e.initialPrompt?.trim(), c = e.title?.trim() || s?.split(/\r?\n/, 1)[0]?.replace(/^#{1,6}\s+/, "").trim() || e.model || t?.family || e.provider || "Session", l = ni(e), u = !!l?.context;
	return /* @__PURE__ */ (0, H.jsx)("header", {
		className: "shrink-0 border-b border-border bg-muted/20 px-density-2 py-density-3",
		children: /* @__PURE__ */ (0, H.jsxs)("div", {
			className: "flex min-w-0 items-start gap-density-3",
			children: [u && l ? /* @__PURE__ */ (0, H.jsx)("div", {
				className: "-ml-1.5 shrink-0",
				children: /* @__PURE__ */ (0, H.jsx)(oo, {
					metadata: l,
					mode: "gauge"
				})
			}) : /* @__PURE__ */ (0, H.jsx)("span", {
				className: "mt-0.5 inline-flex size-9 shrink-0 items-center justify-center rounded-lg border border-border bg-background text-foreground shadow-sm",
				children: /* @__PURE__ */ (0, H.jsx)(_, {
					icon: r,
					size: "md",
					...i ? { className: i } : {}
				})
			}), /* @__PURE__ */ (0, H.jsxs)("div", {
				className: "min-w-0 flex-1",
				children: [
					/* @__PURE__ */ (0, H.jsxs)("div", {
						className: "flex flex-wrap items-center gap-density-2",
						children: [/* @__PURE__ */ (0, H.jsx)("h2", {
							className: "min-w-0 max-w-full truncate text-base font-semibold tracking-tight text-foreground",
							children: c
						}), a ? /* @__PURE__ */ (0, H.jsxs)("span", {
							className: "inline-flex shrink-0 items-center gap-1 rounded-full border border-border bg-background px-2 py-0.5 text-xs max-sm:basis-full max-sm:border-0 max-sm:bg-transparent max-sm:px-0",
							children: [o ? /* @__PURE__ */ (0, H.jsx)(_, {
								icon: o.icon,
								size: "xs"
							}) : null, kt(a)]
						}) : null]
					}),
					/* @__PURE__ */ (0, H.jsx)("div", {
						className: "mt-1 flex flex-wrap items-center gap-x-density-3 gap-y-1 text-xs text-muted-foreground",
						children: e.startedAt ? /* @__PURE__ */ (0, H.jsxs)("span", {
							className: "inline-flex items-center gap-1",
							children: [/* @__PURE__ */ (0, H.jsx)(_, {
								icon: gt,
								size: "xs"
							}), Bt(e.startedAt, e.endedAt)]
						}) : null
					}),
					s && /* @__PURE__ */ (0, H.jsxs)("details", {
						className: "mt-density-2 text-sm",
						children: [/* @__PURE__ */ (0, H.jsx)("summary", {
							className: "w-fit cursor-pointer text-muted-foreground hover:text-foreground",
							children: "Initial prompt"
						}), /* @__PURE__ */ (0, H.jsx)("div", {
							className: "mt-density-2 max-h-64 overflow-y-auto rounded-lg border border-border bg-background px-density-3 py-density-2 text-foreground",
							children: /* @__PURE__ */ (0, H.jsx)(F, { text: s })
						})]
					})
				]
			})]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.compact.js
function ho({ tabs: e, activeTab: t, metadata: n, toolbarActions: r, onSelect: i, onMenuHost: a }) {
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		role: "toolbar",
		"aria-label": "Session detail controls",
		className: "flex h-10 min-w-0 shrink-0 items-stretch overflow-hidden border-b border-border bg-card",
		children: [/* @__PURE__ */ (0, H.jsxs)("div", {
			role: "tablist",
			"aria-label": "Session detail view",
			className: "flex min-w-0 flex-1 items-stretch overflow-hidden px-0.5 @min-[60rem]:px-2",
			children: [e.map((e) => /* @__PURE__ */ (0, H.jsx)(m, {
				active: t === e.id,
				onClick: () => i(e.id),
				label: e.label,
				icon: e.icon,
				variant: "underline",
				...e.count === void 0 ? {} : { count: e.count },
				...e.countColor ? { countColor: e.countColor } : {},
				className: `h-full shrink-0 px-1 py-0 text-[11px] [&_svg]:size-3.5 [&_svg]:text-muted-foreground @min-[60rem]:px-2.5 ${t === e.id ? "" : "@max-[60rem]:hidden"}`
			}, e.id)), /* @__PURE__ */ (0, H.jsx)(d, {
				align: "left",
				className: "shrink-0 @min-[60rem]:hidden",
				menuLabel: "More session tabs",
				items: e.filter((e) => e.id !== t).map((e) => ({
					label: e.label,
					icon: e.icon,
					onSelect: () => i(e.id)
				})),
				trigger: /* @__PURE__ */ (0, H.jsx)(B, {
					variant: "ghost",
					size: "icon",
					type: "button",
					"aria-label": "More session tabs",
					title: "More session tabs",
					className: "h-full w-8 shrink-0 rounded-none text-muted-foreground hover:text-foreground",
					children: /* @__PURE__ */ (0, H.jsx)(v, { className: "size-4" })
				})
			})]
		}), /* @__PURE__ */ (0, H.jsxs)("div", {
			role: "group",
			"aria-label": "Session controls",
			className: "ml-auto flex shrink-0 items-center gap-1 border-l border-border bg-card pl-1 pr-2 @min-[60rem]:gap-2 @min-[60rem]:px-3",
			children: [
				n ? /* @__PURE__ */ (0, H.jsx)("div", {
					className: "shrink-0",
					children: /* @__PURE__ */ (0, H.jsx)(oo, {
						metadata: n,
						mode: "bar"
					})
				}) : null,
				r,
				/* @__PURE__ */ (0, H.jsx)("span", {
					ref: a,
					className: "inline-flex shrink-0"
				})
			]
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.tabs.js
function go({ tab: e, tabs: t, onSelect: n }) {
	return /* @__PURE__ */ (0, H.jsx)("div", {
		role: "tablist",
		"aria-label": "Session detail view",
		className: "flex shrink-0 overflow-x-auto border-b border-border px-density-2",
		children: t.map((t) => /* @__PURE__ */ (0, H.jsx)(m, {
			active: e === t.id,
			onClick: () => n(t.id),
			label: t.label,
			icon: t.icon,
			variant: "underline",
			...t.count === void 0 ? {} : { count: t.count },
			...t.countColor ? { countColor: t.countColor } : {},
			className: "shrink-0 py-density-2 [&_svg]:text-muted-foreground"
		}, t.id))
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.tabs.model.js
var _o = [
	{
		id: "transcript",
		label: "Transcript",
		icon: st
	},
	{
		id: "output",
		label: "Output",
		icon: je
	},
	{
		id: "verification",
		label: "Verification",
		icon: lt
	},
	{
		id: "files",
		label: "Files",
		icon: Et
	},
	{
		id: "plan",
		label: "Plan",
		icon: Ee
	},
	{
		id: "approvals",
		label: "Approvals",
		icon: lt
	},
	{
		id: "costs",
		label: "Costs",
		icon: L
	},
	{
		id: "metadata",
		label: "Metadata",
		icon: ie
	},
	{
		id: "raw",
		label: "Raw",
		icon: Dt
	}
];
function vo(e) {
	return _o.some((t) => t.id === e);
}
function yo(e, t, n) {
	return _o.filter((r) => (r.id !== "output" || e) && (r.id !== "verification" || (n?.verifications?.length ?? t?.verifications?.length ?? 0) > 0)).map((e) => {
		let r = xo(e.id, e.id === "verification" ? n ?? t : t);
		return {
			id: e.id,
			label: So(e.id, e.label, e.id === "costs" ? n : t),
			icon: e.icon,
			...r.count === void 0 ? {} : { count: r.count },
			...r.color ? { countColor: r.color } : {}
		};
	});
}
function bo(e) {
	return e?.structuredOutput !== void 0 && e.structuredOutput !== null;
}
function xo(e, t) {
	switch (e) {
		case "verification": return { count: t?.verifications?.length ?? 0 };
		case "files": return { count: (t?.files?.read?.length ?? 0) + (t?.files?.written?.length ?? 0) };
		case "approvals": {
			let e = Hr(t?.requests).length;
			return e ? {
				count: e,
				color: "bg-amber-500"
			} : { count: (t?.approvals?.approved ?? 0) + (t?.approvals?.denied ?? 0) };
		}
		default: return {};
	}
}
function So(e, t, n) {
	if (e !== "costs") return t;
	let r = G(n?.cost);
	return r ? `${t} ${W(r)}` : t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.grouping.js
function Co(e) {
	return e.kind === "wait-group";
}
function wo(e) {
	return e.kind === "tool" && e.tool === "Wait";
}
function To(e, t) {
	return e.sessionId === t.sessionId && e.source === t.source && e.turnId === t.turnId && e.agentId === t.agentId && e.model === t.model && e.reasoningEffort === t.reasoningEffort;
}
function Eo(e) {
	let t = [];
	for (let n = 0; n < e.length;) {
		let r = e[n];
		if (!wo(r)) {
			t.push(r), n += 1;
			continue;
		}
		let i = n + 1;
		for (; i < e.length && wo(e[i]) && To(r, e[i]);) i += 1;
		let a = e.slice(n, i);
		if (a.length === 1) t.push(r);
		else {
			let e = a[a.length - 1];
			t.push({
				kind: "wait-group",
				id: `wait-group:${r.id}:${e.id}`,
				count: a.length,
				representative: r,
				events: a
			});
		}
		n = i;
	}
	return t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.row-time.js
function Do(e) {
	let t = new Date(e);
	return Number.isNaN(t.getTime()) ? e : t.toLocaleString();
}
function Oo(e, t) {
	return e ? !t || t === e ? Do(e) : `${Do(e)} – ${Do(t)}` : t ? Do(t) : void 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.row-metadata.js
function ko({ event: e, align: t = "left", timestampLabel: n }) {
	let r = [
		n ?? (e.timestamp ? Do(e.timestamp) : ""),
		e.source,
		e.model,
		e.reasoningEffort,
		e.turnId ? `turn ${e.turnId}` : "",
		e.agentId ? `agent ${e.agentId}` : "",
		e.toolState,
		Ao(e)
	].filter(Boolean);
	return r.length === 0 ? null : /* @__PURE__ */ (0, H.jsx)("div", {
		className: z("mt-1 flex flex-wrap gap-x-2 gap-y-0.5 text-[11px] text-muted-foreground", t === "right" && "justify-end text-right"),
		children: r.map((e, t) => /* @__PURE__ */ (0, H.jsx)("span", {
			className: "min-w-0 truncate",
			children: e
		}, `${e}-${t}`))
	});
}
function Ao(e) {
	return e.approval?.approved === !0 ? "approved" : e.approval?.approved === !1 ? e.approval.reason ? `denied: ${e.approval.reason}` : "denied" : e.pending ? "approval pending" : e.toolState === "output-denied" ? "denied" : "";
}
function jo(e) {
	return e.approval?.approved === !0 ? {
		label: "Approved",
		icon: Yr.approved.icon,
		className: "border-emerald-500/30 bg-emerald-500/10 text-emerald-700 [[data-theme=dark]_&]:text-emerald-300"
	} : e.approval?.approved === !1 || e.toolState === "output-denied" ? {
		label: `Denied${e.approval?.reason ? `: ${e.approval.reason}` : ""}`,
		icon: Yr.denied.icon,
		className: "border-rose-500/30 bg-rose-500/10 text-rose-700 [[data-theme=dark]_&]:text-rose-300"
	} : e.pending ? {
		label: "Awaiting approval",
		icon: Yr.pending.icon,
		className: "border-amber-500/30 bg-amber-500/10 text-amber-700 [[data-theme=dark]_&]:text-amber-300"
	} : e.toolState === "approval-responded" ? {
		label: "Approval answered",
		icon: Yr.question.icon,
		className: "border-sky-500/30 bg-sky-500/10 text-sky-700 [[data-theme=dark]_&]:text-sky-300"
	} : null;
}
function Mo({ event: e }) {
	let t = jo(e);
	return t ? /* @__PURE__ */ (0, H.jsxs)("span", {
		className: z("inline-flex shrink-0 items-center gap-1 rounded border px-1.5 py-0.5 text-[10px] font-medium", t.className),
		children: [/* @__PURE__ */ (0, H.jsx)(_, {
			icon: t.icon,
			className: "size-3"
		}), t.label]
	}) : null;
}
function No({ raw: e, align: t = "left" }) {
	let n = Po(e);
	return /* @__PURE__ */ (0, H.jsxs)("details", {
		className: z("mt-1.5 text-left", t === "right" && "ml-auto max-w-full"),
		children: [/* @__PURE__ */ (0, H.jsx)("summary", {
			className: "cursor-pointer text-[11px] text-muted-foreground hover:text-foreground",
			children: "Raw"
		}), /* @__PURE__ */ (0, H.jsx)("div", {
			className: "mt-1",
			children: /* @__PURE__ */ (0, H.jsx)(R, {
				language: "json",
				source: n,
				jsonDefaultOpenDepth: 1
			})
		})]
	});
}
function Po(e) {
	if (typeof e == "string") try {
		return JSON.stringify(JSON.parse(e), null, 2);
	} catch {
		return e;
	}
	try {
		return JSON.stringify(e, null, 2);
	} catch {
		return String(e);
	}
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.tool-cost.js
var Fo = [
	[
		"inputTokens",
		"In",
		"Input",
		ce
	],
	[
		"outputTokens",
		"Out",
		"Output",
		oe
	],
	[
		"reasoningTokens",
		"Reasoning",
		"Reasoning",
		Se
	],
	[
		"cacheReadTokens",
		"Cache read",
		"Cache read",
		pt
	],
	[
		"cacheWriteTokens",
		"Cache write",
		"Cache write",
		dt
	]
];
function Io({ events: e, detailed: t = !1 }) {
	let n = e.flatMap((e) => e.estimatedCost ? [e.estimatedCost] : []);
	if (!n.length) return /* @__PURE__ */ (0, H.jsx)("span", {
		"aria-label": t ? "Estimated tool cost details" : "Estimate unavailable",
		title: "Estimate unavailable",
		className: "shrink-0 text-[11px] text-muted-foreground",
		children: t ? "Estimate unavailable" : "—"
	});
	let r = n.map((e) => e.cost), i = r.reduce((e, t) => e + G(t), 0), a = n[0]?.sharedCalls, o = `${e.length === 1 ? `Model request shared equally across ${a} tool call${a === 1 ? "" : "s"}.` : `Combined estimate for ${n.length} calls; each model request is shared equally across its tool calls.`} Includes conversation context and generating the calls. Reading tool results is accounted for in subsequent model requests. Estimated cost in USD.`;
	if (!t) {
		let e = r.reduce((e, t) => e + (t.cacheReadTokens ?? 0), 0), t = `Cache read delta: ${e.toLocaleString("en-US")} tokens`;
		return /* @__PURE__ */ (0, H.jsxs)("span", {
			role: "group",
			"aria-label": "Estimated tool cost",
			title: o,
			className: "inline-flex shrink-0 items-center gap-0.5 whitespace-nowrap text-[11px] tabular-nums text-muted-foreground",
			children: [
				/* @__PURE__ */ (0, H.jsx)(L, { className: "size-3 shrink-0" }),
				/* @__PURE__ */ (0, H.jsx)("span", { children: i > 0 ? `~${W(i)}` : "—" }),
				e > 0 && /* @__PURE__ */ (0, H.jsxs)("span", {
					role: "group",
					"aria-label": t,
					title: t,
					className: "ml-1 inline-flex items-center gap-0.5",
					children: [/* @__PURE__ */ (0, H.jsx)(pt, { className: "size-3 shrink-0" }), /* @__PURE__ */ (0, H.jsxs)("span", { children: ["+", U(e)] })]
				})
			]
		});
	}
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		role: "group",
		"aria-label": "Estimated tool cost details",
		title: o,
		className: "mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 border-t border-border pt-1.5 text-[11px] tabular-nums text-muted-foreground",
		children: [
			/* @__PURE__ */ (0, H.jsxs)("span", {
				role: "group",
				"aria-label": i > 0 ? `Estimated cost: ${W(i)} USD` : "Cost unavailable",
				className: "inline-flex items-center gap-1",
				children: [
					/* @__PURE__ */ (0, H.jsx)(L, { className: "size-3.5 shrink-0" }),
					/* @__PURE__ */ (0, H.jsx)("span", { children: "Est." }),
					/* @__PURE__ */ (0, H.jsx)("span", {
						className: "font-semibold text-foreground",
						children: i > 0 ? `~${W(i)}` : "Cost unavailable"
					}),
					i > 0 && /* @__PURE__ */ (0, H.jsx)("span", {
						className: "text-[9px] font-medium",
						children: "USD"
					})
				]
			}),
			Fo.map(([e, t, n, i]) => {
				let a = r.reduce((t, n) => t + (n[e] ?? 0), 0), o = `${n}: ${a.toLocaleString("en-US")} tokens`;
				return a > 0 ? /* @__PURE__ */ (0, H.jsxs)("span", {
					role: "group",
					"aria-label": o,
					title: o,
					className: "inline-flex items-center gap-1 whitespace-nowrap",
					children: [/* @__PURE__ */ (0, H.jsx)(i, { className: "size-3.5 shrink-0" }), /* @__PURE__ */ (0, H.jsxs)("span", { children: [
						t,
						" ",
						/* @__PURE__ */ (0, H.jsx)("span", {
							className: "font-medium text-foreground",
							children: U(a)
						})
					] })]
				}, e) : null;
			}),
			n.length < e.length && /* @__PURE__ */ (0, H.jsxs)("span", { children: [e.length - n.length, " unavailable"] })
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.tool-row.js
function Lo({ event: e, visual: t, defaultExpanded: n, showEstimatedToolCost: r = !1, onPendingToolDecision: i }) {
	let a = ki(e.tool ?? "", e.toolInput, e.cwd), s = yi(e.tool ?? "", e.toolInput), c = e.tool === "AskUserQuestion" || e.approvalKind === "question" || e.pending === !0 && Ji(e.approvalRequest), [l, u] = (0, K.useState)(n || c), d = r ? /* @__PURE__ */ (0, H.jsx)(Io, { events: [e] }) : null, f = r ? /* @__PURE__ */ (0, H.jsx)(Io, {
		events: [e],
		detailed: !0
	}) : null, p = e.toolResponse !== void 0 || s === void 0 && e.toolInput !== void 0 || r && e.estimatedCost !== void 0;
	if (e.tool === "AskUserQuestion" || e.approvalKind === "question") return /* @__PURE__ */ (0, H.jsx)(Ro, {
		event: e,
		visual: t,
		onDecision: i,
		cost: d,
		costFooter: f,
		open: l,
		onToggle: () => u((e) => !e)
	});
	if (e.pending && Ji(e.approvalRequest)) return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "not-prose",
		children: [/* @__PURE__ */ (0, H.jsx)("div", {
			"data-tool-header": !0,
			className: "flex items-center gap-1.5",
			children: /* @__PURE__ */ (0, H.jsxs)("button", {
				type: "button",
				"aria-label": "Toggle approval details",
				"aria-expanded": l,
				onClick: () => u((e) => !e),
				className: "flex min-w-0 flex-1 items-center gap-1.5 text-left hover:text-foreground",
				children: [
					/* @__PURE__ */ (0, H.jsx)("span", {
						className: "shrink-0 font-medium text-foreground",
						children: t.label
					}),
					/* @__PURE__ */ (0, H.jsx)(Mo, { event: e }),
					/* @__PURE__ */ (0, H.jsx)("span", {
						className: "ml-auto",
						children: d
					}),
					/* @__PURE__ */ (0, H.jsx)(_, {
						icon: o,
						className: z("size-3 shrink-0 text-muted-foreground transition-transform", l && "rotate-180")
					})
				]
			})
		}), l && /* @__PURE__ */ (0, H.jsxs)(H.Fragment, { children: [/* @__PURE__ */ (0, H.jsx)(xa, {
			event: e,
			request: e.approvalRequest,
			onDecision: i
		}), f] })]
	});
	if (s !== void 0) return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "not-prose",
		children: [
			/* @__PURE__ */ (0, H.jsxs)("div", {
				"data-tool-header": !0,
				role: p ? "button" : void 0,
				tabIndex: p ? 0 : void 0,
				"aria-expanded": p ? l : void 0,
				"aria-label": p ? "Toggle response" : void 0,
				onClick: p ? () => u((e) => !e) : void 0,
				onKeyDown: p ? (e) => {
					(e.key === "Enter" || e.key === " ") && (e.preventDefault(), u((e) => !e));
				} : void 0,
				className: z("flex items-start gap-1.5", p && "cursor-pointer rounded focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"),
				children: [
					/* @__PURE__ */ (0, H.jsx)("div", {
						"data-shell-command": !0,
						"data-clamped": p && !l,
						className: z("min-w-0 flex-1", p && !l && "max-h-12 overflow-hidden"),
						children: /* @__PURE__ */ (0, H.jsx)(R, {
							bare: !0,
							language: "bash",
							source: s
						})
					}),
					/* @__PURE__ */ (0, H.jsx)(Mo, { event: e }),
					d,
					p && /* @__PURE__ */ (0, H.jsx)(_, {
						icon: o,
						className: z("size-3 shrink-0 text-muted-foreground transition-transform", l && "rotate-180")
					})
				]
			}),
			l && p && /* @__PURE__ */ (0, H.jsxs)("div", {
				className: "mt-1.5",
				children: [e.toolResponse !== void 0 && /* @__PURE__ */ (0, H.jsx)(ga, { response: e.toolResponse }), f]
			}),
			e.pending && i && /* @__PURE__ */ (0, H.jsx)(na, {
				event: e,
				request: e.approvalRequest,
				onDecision: i
			})
		]
	});
	let m = wi(e.tool ?? "", e.toolInput, e.cwd), h = Di(e.tool ?? "", e.toolInput), g = Gi(e.toolInput, e.tool), v = /* @__PURE__ */ (0, H.jsxs)(H.Fragment, { children: [
		t.summaryOnly && a ? /* @__PURE__ */ (0, H.jsx)("span", {
			className: "min-w-0 truncate font-mono text-xs text-foreground ",
			children: a
		}) : /* @__PURE__ */ (0, H.jsx)("span", {
			className: "shrink-0 font-medium text-foreground",
			children: t.label
		}),
		h && /* @__PURE__ */ (0, H.jsxs)("span", {
			className: "shrink-0 font-mono text-xs",
			children: [h.added > 0 && /* @__PURE__ */ (0, H.jsxs)("span", {
				className: "text-emerald-600 [[data-theme=dark]_&]:text-emerald-400",
				children: ["+", h.added]
			}), h.removed > 0 && /* @__PURE__ */ (0, H.jsxs)("span", {
				className: "ml-1 text-rose-600 [[data-theme=dark]_&]:text-rose-400",
				children: ["-", h.removed]
			})]
		}),
		/* @__PURE__ */ (0, H.jsx)(Mo, { event: e }),
		m.length > 0 && /* @__PURE__ */ (0, H.jsx)(pa, { params: m })
	] });
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "not-prose",
		children: [
			/* @__PURE__ */ (0, H.jsxs)("div", {
				"data-tool-header": !0,
				className: "flex items-center gap-1.5",
				children: [p ? /* @__PURE__ */ (0, H.jsxs)("button", {
					type: "button",
					"aria-expanded": l,
					onClick: () => u((e) => !e),
					className: "flex min-w-0 flex-1 items-center gap-1.5 text-left hover:text-foreground",
					children: [v, /* @__PURE__ */ (0, H.jsx)(_, {
						icon: o,
						className: z("ml-auto size-3 shrink-0 text-muted-foreground transition-transform", l && "rotate-180")
					})]
				}) : /* @__PURE__ */ (0, H.jsx)("div", {
					className: "flex min-w-0 flex-1 items-center gap-1.5",
					children: v
				}), d]
			}),
			l && p && /* @__PURE__ */ (0, H.jsxs)("div", {
				className: "mt-1.5 space-y-1.5",
				children: [
					h ? /* @__PURE__ */ (0, H.jsx)(ma, { diff: h }) : g.length > 0 && e.toolInput ? /* @__PURE__ */ (0, H.jsx)(ha, {
						fields: g,
						input: e.toolInput
					}) : e.toolInput !== void 0 && /* @__PURE__ */ (0, H.jsx)(_a, {
						language: "json",
						source: JSON.stringify(e.toolInput, null, 2)
					}),
					e.toolResponse !== void 0 && /* @__PURE__ */ (0, H.jsx)(ga, { response: e.toolResponse }),
					f
				]
			}),
			e.pending && i && /* @__PURE__ */ (0, H.jsx)(na, {
				event: e,
				request: e.approvalRequest,
				onDecision: i
			})
		]
	});
}
function Ro({ event: e, visual: t, onDecision: n, cost: r, costFooter: i, open: a, onToggle: s }) {
	let c = e.approvalRequest?.questions, l = c?.length ? Ai(c) : ji(e.toolInput), u = Ii(e.toolResponse, l), d = ki(e.tool ?? "", e.toolInput, e.cwd);
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "not-prose",
		children: [/* @__PURE__ */ (0, H.jsx)("div", {
			"data-tool-header": !0,
			className: "flex items-center gap-1.5",
			children: /* @__PURE__ */ (0, H.jsxs)("button", {
				type: "button",
				"aria-label": "Toggle question details",
				"aria-expanded": a,
				onClick: s,
				className: "flex min-w-0 flex-1 items-center gap-1.5 text-left hover:text-foreground",
				children: [
					/* @__PURE__ */ (0, H.jsx)("span", {
						className: "shrink-0 font-medium text-foreground",
						children: t.label
					}),
					/* @__PURE__ */ (0, H.jsx)(Mo, { event: e }),
					d && l.length !== 1 && /* @__PURE__ */ (0, H.jsx)("span", {
						className: "min-w-0 flex-1 truncate text-xs text-muted-foreground",
						children: d
					}),
					/* @__PURE__ */ (0, H.jsx)("span", {
						className: "ml-auto",
						children: r
					}),
					/* @__PURE__ */ (0, H.jsx)(_, {
						icon: o,
						className: z("size-3 shrink-0 text-muted-foreground transition-transform", a && "rotate-180")
					})
				]
			})
		}), a && /* @__PURE__ */ (0, H.jsxs)("div", {
			className: "mt-1.5 space-y-1.5",
			children: [
				l.length > 0 ? l.map((e, t) => /* @__PURE__ */ (0, H.jsx)(fa, {
					question: e,
					index: t,
					answer: u.get(e.id)
				}, `${e.id}-${t}`)) : e.toolInput ? /* @__PURE__ */ (0, H.jsx)(_a, {
					language: "json",
					source: JSON.stringify(e.toolInput, null, 2)
				}) : null,
				e.toolResponse !== void 0 && (l.length === 0 || u.size < l.length) && /* @__PURE__ */ (0, H.jsxs)("div", {
					className: "space-y-1",
					children: [/* @__PURE__ */ (0, H.jsx)("div", {
						className: "text-[11px] font-medium uppercase text-muted-foreground",
						children: "Answer"
					}), /* @__PURE__ */ (0, H.jsx)(ga, { response: e.toolResponse })]
				}),
				e.pending && n && /* @__PURE__ */ (0, H.jsx)(ia, {
					event: e,
					request: e.approvalRequest,
					questions: l,
					onDecision: n
				}),
				i
			]
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/MessageFilePart.js
function zo({ part: e }) {
	let t = e.filename ?? e.mediaType ?? "file";
	if (e.mediaType?.startsWith("image/") && e.url) return /* @__PURE__ */ (0, H.jsx)("img", {
		src: e.url,
		alt: e.filename ?? "attachment",
		className: "max-h-48 max-w-full rounded-md border border-border"
	});
	let n = /* @__PURE__ */ (0, H.jsxs)(H.Fragment, { children: [/* @__PURE__ */ (0, H.jsx)(_, {
		icon: bt,
		className: "size-3.5 shrink-0"
	}), /* @__PURE__ */ (0, H.jsx)("span", {
		className: "truncate",
		children: t
	})] }), r = "flex items-center gap-1.5 rounded-md border border-border px-2 py-1 text-xs text-muted-foreground";
	return e.url ? /* @__PURE__ */ (0, H.jsx)("a", {
		href: e.url,
		target: "_blank",
		rel: "noopener noreferrer",
		className: `${r} hover:text-foreground`,
		children: n
	}) : /* @__PURE__ */ (0, H.jsx)("span", {
		className: r,
		children: n
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/use-session-token-sizing.js
var Bo = (0, K.createContext)(void 0);
function Vo(e, t, n) {
	let r = typeof e == "object" && !Array.isArray(e) && e !== null && "id" in e ? e : void 0, i = r?.id, a = r?.revision, o = JSON.stringify([
		i,
		a,
		r?.model,
		r?.modelMode
	]), s = (0, K.useMemo)(() => new Map(t.map((e) => [e.id, JSON.stringify([
		o,
		e.id,
		e.model,
		e.text,
		e.toolInput,
		e.toolResponse,
		e.file,
		e.raw
	])])), [t, o]), [c, l] = (0, K.useState)({}), u = (0, K.useRef)({
		scope: o,
		keys: s
	});
	u.current = {
		scope: o,
		keys: s
	};
	let d = (0, K.useRef)(/* @__PURE__ */ new Map()), f = (0, K.useRef)(/* @__PURE__ */ new Set());
	(0, K.useEffect)(() => {
		let e = new Set(s.values());
		for (let [t, n] of d.current) e.has(t) || (n.abort(), d.current.delete(t));
		l((t) => Object.keys(t).every((t) => e.has(t)) ? t : Object.fromEntries(Object.entries(t).filter(([t]) => e.has(t))));
	}, [s]), (0, K.useEffect)(() => () => {
		for (let e of f.current) e.abort();
	}, []);
	let p = (0, K.useCallback)((e, t) => {
		if (!n || !i) return;
		let r = e.flatMap((e) => {
			let n = s.get(e);
			if (!n || d.current.has(n)) return [];
			let r = c[n];
			return r?.size && (t === "estimate" || r.size.source !== "local-estimate") ? [] : [{
				rowId: e,
				key: n
			}];
		});
		if (r.length === 0) return;
		let p = new AbortController();
		f.current.add(p);
		for (let { key: e } of r) d.current.set(e, p);
		l((e) => ({
			...e,
			...Object.fromEntries(r.map(({ rowId: t, key: n }) => [n, {
				...e[n],
				rowId: t,
				attributed: !1,
				pending: !0
			}]))
		})), (async () => {
			try {
				let e = await n({
					sessionId: i,
					...a === void 0 ? {} : { revision: a },
					rowIds: r.map(({ rowId: e }) => e),
					method: t
				}, p.signal);
				if (p.signal.aborted || u.current.scope !== o) return;
				if (e.sessionId !== i || a !== void 0 && e.revision !== a) throw Error("Session changed while calculating tokens; retry on the current transcript.");
				let s = new Map(e.rows.map((e) => [e.rowId, e]));
				l((e) => ({
					...e,
					...Object.fromEntries(r.filter(({ rowId: e, key: t }) => u.current.keys.get(e) === t).map(({ rowId: e, key: t }) => [t, s.get(e) ?? {
						rowId: e,
						attributed: !1,
						error: "No token sizing result returned for this row."
					}]))
				}));
			} catch (e) {
				if (p.signal.aborted || u.current.scope !== o) return;
				let t = e instanceof Error ? e.message : String(e);
				l((e) => ({
					...e,
					...Object.fromEntries(r.filter(({ rowId: e, key: t }) => u.current.keys.get(e) === t).map(({ rowId: e, key: n }) => [n, {
						rowId: e,
						attributed: !1,
						error: t
					}]))
				}));
			} finally {
				f.current.delete(p);
				for (let { key: e } of r) d.current.get(e) === p && d.current.delete(e);
			}
		})();
	}, [
		s,
		a,
		o,
		i,
		n,
		c
	]), m = !!(n && i);
	return {
		context: m ? {
			state: (e) => {
				let t = s.get(e.id);
				return t ? c[t] : void 0;
			},
			calculate: p
		} : void 0,
		estimateAll: m ? () => p(t.filter((e) => !e.pending).map((e) => e.id), "estimate") : void 0,
		calculateMissing: m ? () => p(t.filter((e) => !e.estimatedCost && !e.pending).map((e) => e.id), "provider") : void 0,
		pending: Object.values(c).some((e) => e.pending)
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.tokens.js
function Ho({ event: e }) {
	let t = (0, K.useContext)(Bo);
	if (!t || e.pending) return null;
	let n = t.state(e), r = n?.size, i = r ? `${r.source} · ${r.model}. Input ${r.usage.inputTokens ?? 0}, output ${r.usage.outputTokens ?? 0}, reasoning ${r.usage.reasoningTokens ?? 0}. ${r.coverage.framingIncluded ? "Provider framing included. " : ""}Excluded: ${r.coverage.excluded?.join("; ") || "none"}. Content footprint; not historical billed usage.` : void 0;
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "flex min-w-0 flex-wrap items-center gap-1 text-xs text-muted-foreground",
		"data-row-tokens": e.id,
		children: [
			r && /* @__PURE__ */ (0, H.jsxs)("span", {
				"aria-label": "Calculated row footprint",
				title: i,
				children: [
					"Footprint ",
					r.source === "local-estimate" || r.source === "provider-estimate" ? "~" : "",
					U(r.totalTokens),
					" tokens · ",
					r.costUSD === void 0 ? "price unavailable" : `~${W(r.costUSD)}`,
					r.coverage.partial ? " · partial" : ""
				]
			}),
			n?.pending && /* @__PURE__ */ (0, H.jsx)("span", {
				role: "status",
				children: "Calculating tokens/cost…"
			}),
			n?.error && /* @__PURE__ */ (0, H.jsx)("span", {
				role: "alert",
				className: "text-destructive",
				children: n.error
			}),
			!e.estimatedCost && /* @__PURE__ */ (0, H.jsx)(d, {
				icon: u,
				hideChevron: !0,
				variant: "ghost",
				size: "icon",
				title: `Row options ${e.id}`,
				menuLabel: `Row options ${e.id}`,
				items: [{
					label: "Calculate tokens/cost",
					disabled: !!n?.pending,
					onSelect: () => t.calculate([e.id], "provider")
				}]
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.rows.js
function Uo({ event: e, initialPrompt: t = !1, initialPromptSummary: n, last: r, defaultExpanded: i, showRowMetadata: a = !1, showEstimatedToolCost: o = !1, showRaw: s = !1, renderMessageBadge: c, onPendingToolDecision: l }) {
	if (e.kind === "user") return /* @__PURE__ */ (0, H.jsx)(Ko, {
		event: e,
		initialPrompt: t,
		...n ? { initialPromptSummary: n } : {},
		showRowMetadata: a,
		showRaw: s
	});
	let u = Jo(e);
	return /* @__PURE__ */ (0, H.jsxs)("li", {
		"data-event-kind": e.kind,
		className: "relative flex gap-density-2 pb-density-3 last:pb-0 @min-[48rem]/session-viewer:gap-density-3 @min-[48rem]/session-viewer:pb-density-4",
		children: [
			!r && /* @__PURE__ */ (0, H.jsx)("span", {
				"aria-hidden": !0,
				className: "absolute bottom-0 left-[10px] top-[22px] w-px bg-border"
			}),
			/* @__PURE__ */ (0, H.jsx)("span", {
				className: z("relative z-[1] flex h-[21px] w-[21px] shrink-0 items-center justify-center rounded-full", ro[u.tone].disc),
				children: /* @__PURE__ */ (0, H.jsx)(_, {
					icon: u.icon,
					className: "h-3 w-3"
				})
			}),
			/* @__PURE__ */ (0, H.jsxs)("div", {
				className: "min-w-0 flex-1 pt-px",
				children: [
					/* @__PURE__ */ (0, H.jsx)(Yo, {
						event: e,
						visual: u,
						defaultExpanded: i,
						messageBadge: e.kind === "assistant" ? c?.(e) : void 0,
						onPendingToolDecision: l,
						showEstimatedToolCost: o
					}),
					a && /* @__PURE__ */ (0, H.jsx)(ko, { event: e }),
					/* @__PURE__ */ (0, H.jsx)(Ho, { event: e }),
					s && e.raw !== void 0 && /* @__PURE__ */ (0, H.jsx)(No, { raw: e.raw })
				]
			})
		]
	});
}
function Wo({ group: e, last: t, defaultExpanded: n, showRowMetadata: r = !1, showEstimatedToolCost: i = !1, showRaw: a = !1, renderMessageBadge: s, onPendingToolDecision: c }) {
	let [l, u] = (0, K.useState)(!1), d = gi("Wait"), f = e.representative, p = e.events[e.events.length - 1] ?? f, m = `Wait × ${e.count}`, h = { ...f };
	delete h.timestamp, delete h.toolState, delete h.approval, h.pending = !1;
	let g = Oo(f.timestamp, p.timestamp);
	return /* @__PURE__ */ (0, H.jsxs)("li", {
		"data-event-kind": "tool",
		"data-event-group": "wait",
		className: "relative flex gap-density-2 pb-density-3 last:pb-0 @min-[48rem]/session-viewer:gap-density-3 @min-[48rem]/session-viewer:pb-density-4",
		children: [
			!t && /* @__PURE__ */ (0, H.jsx)("span", {
				"aria-hidden": !0,
				className: "absolute bottom-0 left-[10px] top-[22px] w-px bg-border"
			}),
			/* @__PURE__ */ (0, H.jsx)("span", {
				className: z("relative z-[1] flex h-[21px] w-[21px] shrink-0 items-center justify-center rounded-full", ro[d.tone].disc),
				children: /* @__PURE__ */ (0, H.jsx)(_, {
					icon: d.icon,
					className: "h-3 w-3"
				})
			}),
			/* @__PURE__ */ (0, H.jsxs)("div", {
				className: "min-w-0 flex-1 pt-px",
				children: [
					/* @__PURE__ */ (0, H.jsxs)("div", {
						"data-tool-header": !0,
						className: "flex items-center gap-1.5",
						children: [/* @__PURE__ */ (0, H.jsxs)("button", {
							type: "button",
							"aria-expanded": l,
							"aria-label": `${l ? "Collapse" : "Expand"} ${m}`,
							onClick: () => u((e) => !e),
							className: "flex min-w-0 flex-1 items-center gap-1.5 text-left hover:text-foreground",
							children: [/* @__PURE__ */ (0, H.jsx)("span", {
								className: "font-medium text-foreground",
								children: m
							}), /* @__PURE__ */ (0, H.jsx)(_, {
								icon: o,
								className: z("ml-auto size-3 shrink-0 text-muted-foreground transition-transform", l && "rotate-180")
							})]
						}), i && !l && /* @__PURE__ */ (0, H.jsx)(Io, { events: e.events })]
					}),
					r && /* @__PURE__ */ (0, H.jsx)(ko, {
						event: h,
						...g ? { timestampLabel: g } : {}
					}),
					l && /* @__PURE__ */ (0, H.jsx)("ol", {
						className: "relative mt-density-3 border-l border-border pl-density-3",
						children: e.events.map((t, o) => /* @__PURE__ */ (0, H.jsx)(Uo, {
							event: t,
							last: o === e.events.length - 1,
							defaultExpanded: n,
							showRowMetadata: r,
							showEstimatedToolCost: i,
							showRaw: a,
							renderMessageBadge: s,
							onPendingToolDecision: c
						}, t.id))
					}),
					l && i && /* @__PURE__ */ (0, H.jsx)(Io, {
						events: e.events,
						detailed: !0
					})
				]
			})
		]
	});
}
function Go(e) {
	return e?.replace(/<!--[\s\S]*?-->/g, "").split("\n").map((e) => e.replace(/^\s*(?:#{1,6}\s+|>\s*|[-*+]\s+|\d+\.\s+)?/, "").trim()).find(Boolean) || void 0;
}
function Ko({ event: e, initialPrompt: t, initialPromptSummary: n, showRowMetadata: r, showRaw: i }) {
	let a = t ? n || Go(e.text) : void 0, [s, c] = (0, K.useState)(!a);
	return /* @__PURE__ */ (0, H.jsx)("li", {
		"data-event-kind": "user",
		className: "relative flex justify-end pb-density-4 last:pb-0",
		children: /* @__PURE__ */ (0, H.jsxs)("div", {
			className: z("flex max-w-full items-start gap-density-2 @min-[48rem]/session-viewer:gap-density-3", !t && "@min-[48rem]/session-viewer:max-w-[85%]"),
			children: [/* @__PURE__ */ (0, H.jsxs)("div", {
				className: "min-w-0",
				children: [
					a ? /* @__PURE__ */ (0, H.jsxs)("button", {
						type: "button",
						"aria-label": `Initial prompt · ${a}`,
						"aria-expanded": s,
						onClick: () => c((e) => !e),
						className: "block w-full min-w-0 max-w-full text-right",
						children: [/* @__PURE__ */ (0, H.jsx)("span", {
							className: "mb-0.5 block text-xs font-medium text-muted-foreground",
							children: "Initial prompt"
						}), /* @__PURE__ */ (0, H.jsxs)("span", {
							className: "flex items-center gap-2 rounded-lg px-density-3 py-density-2 text-left text-sm text-foreground hover:underline",
							children: [/* @__PURE__ */ (0, H.jsx)("span", {
								className: "min-w-0 flex-1 truncate font-medium",
								title: a,
								children: a
							}), /* @__PURE__ */ (0, H.jsx)(_, {
								icon: o,
								className: z("size-3.5 shrink-0 transition-transform", s && "rotate-180")
							})]
						})]
					}) : /* @__PURE__ */ (0, H.jsxs)("button", {
						type: "button",
						"aria-label": t ? "Toggle initial prompt message" : "Toggle user message",
						"aria-expanded": s,
						onClick: () => c((e) => !e),
						className: "mb-0.5 flex w-full items-center justify-end gap-1 text-right text-xs font-medium text-muted-foreground hover:text-foreground",
						children: [t ? "Initial prompt" : "You", /* @__PURE__ */ (0, H.jsx)(_, {
							icon: o,
							className: z("size-3 shrink-0 transition-transform", s && "rotate-180")
						})]
					}),
					s && /* @__PURE__ */ (0, H.jsx)("div", {
						className: z("min-w-0 break-words rounded-lg px-density-3 py-density-2 text-left text-sm leading-relaxed", t ? "text-foreground" : "bg-accent text-accent-foreground"),
						children: e.file ? /* @__PURE__ */ (0, H.jsx)(zo, { part: e.file }) : e.text && /* @__PURE__ */ (0, H.jsx)(F, { text: e.text })
					}),
					r && /* @__PURE__ */ (0, H.jsx)(ko, {
						event: e,
						align: "right"
					}),
					/* @__PURE__ */ (0, H.jsx)(Ho, { event: e }),
					i && e.raw !== void 0 && /* @__PURE__ */ (0, H.jsx)(No, {
						raw: e.raw,
						align: "right"
					})
				]
			}), /* @__PURE__ */ (0, H.jsx)("span", {
				className: z("relative z-[1] flex h-[21px] w-[21px] shrink-0 items-center justify-center rounded-full", ro.slate.disc),
				children: /* @__PURE__ */ (0, H.jsx)(_, {
					icon: Qe,
					className: "h-3 w-3"
				})
			})]
		})
	});
}
function qo(e) {
	switch (e.kind) {
		case "tool": {
			let t = gi(e.tool ?? "");
			return {
				icon: t.icon,
				tone: t.tone,
				label: t.label,
				summaryOnly: t.summaryOnly ?? !1
			};
		}
		case "user": return {
			icon: Qe,
			tone: "slate",
			label: "User",
			summaryOnly: !1
		};
		case "system": return {
			icon: mt,
			tone: "slate",
			label: "System",
			summaryOnly: !1
		};
		case "assistant": return {
			icon: mt,
			tone: "indigo",
			label: "Assistant",
			summaryOnly: !1
		};
		case "thinking": return {
			icon: Se,
			tone: "slate",
			label: "Thinking",
			summaryOnly: !1
		};
		case "error": return {
			icon: vt,
			tone: "rose",
			label: "Error",
			summaryOnly: !1
		};
	}
}
function Jo(e) {
	let t = qo(e);
	return {
		...t,
		icon: e.icon ?? t.icon,
		tone: e.tone ?? t.tone
	};
}
function Yo({ event: e, visual: t, defaultExpanded: n, messageBadge: r, onPendingToolDecision: i, showEstimatedToolCost: a }) {
	return e.kind === "tool" ? /* @__PURE__ */ (0, H.jsx)(Lo, {
		event: e,
		visual: t,
		defaultExpanded: n,
		onPendingToolDecision: i,
		showEstimatedToolCost: a
	}) : e.kind === "thinking" ? /* @__PURE__ */ (0, H.jsx)(Qo, { event: e }) : e.kind === "error" ? /* @__PURE__ */ (0, H.jsx)($o, { event: e }) : e.kind === "system" ? /* @__PURE__ */ (0, H.jsx)(Zo, { event: e }) : /* @__PURE__ */ (0, H.jsx)(Xo, {
		event: e,
		badge: r
	});
}
function Xo({ event: e, badge: t }) {
	let [n, r] = (0, K.useState)(!0), i = (0, K.useMemo)(() => Ki(e.text), [e.text]), a = i?.fields[0]?.text ?? e.text;
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "min-w-0",
		children: [/* @__PURE__ */ (0, H.jsxs)("button", {
			type: "button",
			"aria-label": "Toggle assistant message",
			"aria-expanded": n,
			onClick: () => r((e) => !e),
			className: "mb-0.5 flex w-full min-w-0 items-center gap-1.5 text-left text-xs font-medium text-muted-foreground hover:text-foreground",
			children: [
				t,
				/* @__PURE__ */ (0, H.jsx)("span", {
					className: "shrink-0",
					children: "Agent"
				}),
				!n && a && /* @__PURE__ */ (0, H.jsxs)("span", {
					className: "min-w-0 flex-1 truncate font-normal",
					children: [a.trim().split("\n", 1)[0], "…"]
				}),
				/* @__PURE__ */ (0, H.jsx)(_, {
					icon: o,
					className: z("ml-auto size-3 shrink-0 transition-transform", n && "rotate-180")
				})
			]
		}), n && /* @__PURE__ */ (0, H.jsxs)("div", {
			className: "min-w-0 whitespace-pre-wrap break-words text-sm font-medium leading-relaxed text-foreground",
			children: [e.file && /* @__PURE__ */ (0, H.jsx)(zo, { part: e.file }), i ? /* @__PURE__ */ (0, H.jsx)(ha, {
				fields: i.fields,
				input: i.input
			}) : e.text && /* @__PURE__ */ (0, H.jsx)(F, { text: e.text })]
		})]
	});
}
function Zo({ event: e }) {
	let [t, n] = (0, K.useState)(!1), r = e.text?.split("\n", 1)[0] ?? "System instructions";
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "not-prose text-xs text-muted-foreground",
		children: [/* @__PURE__ */ (0, H.jsxs)("button", {
			type: "button",
			"aria-expanded": t,
			onClick: () => n((e) => !e),
			className: "flex w-full items-start gap-1.5 text-left hover:text-foreground",
			children: [
				/* @__PURE__ */ (0, H.jsx)("span", {
					className: "shrink-0 font-medium text-foreground",
					children: "System"
				}),
				/* @__PURE__ */ (0, H.jsx)("span", {
					className: "min-w-0 flex-1 truncate",
					children: r
				}),
				/* @__PURE__ */ (0, H.jsx)(_, {
					icon: o,
					className: z("mt-0.5 size-3 shrink-0 transition-transform", t && "rotate-180")
				})
			]
		}), t && /* @__PURE__ */ (0, H.jsx)("div", {
			className: "mt-1.5 whitespace-pre-wrap break-words  bg-muted/20 px-density-3 py-density-2 leading-relaxed",
			children: e.text && /* @__PURE__ */ (0, H.jsx)(F, { text: e.text })
		})]
	});
}
function Qo({ event: e }) {
	let [t, n] = (0, K.useState)(!1);
	return /* @__PURE__ */ (0, H.jsx)("div", {
		className: "not-prose",
		children: /* @__PURE__ */ (0, H.jsxs)("button", {
			type: "button",
			"aria-expanded": t,
			onClick: () => n((e) => !e),
			className: "flex w-full items-start gap-1.5 text-left text-xs italic leading-relaxed text-muted-foreground hover:text-foreground",
			children: [/* @__PURE__ */ (0, H.jsx)("span", {
				className: z("min-w-0 flex-1", t ? "whitespace-pre-wrap break-words" : "truncate"),
				children: e.text
			}), /* @__PURE__ */ (0, H.jsx)(_, {
				icon: o,
				className: z("mt-0.5 size-3 shrink-0 transition-transform", t && "rotate-180")
			})]
		})
	});
}
function $o({ event: e }) {
	let [t, n] = (0, K.useState)(!0);
	return /* @__PURE__ */ (0, H.jsxs)("div", { children: [/* @__PURE__ */ (0, H.jsxs)("button", {
		type: "button",
		"aria-label": "Toggle error details",
		"aria-expanded": t,
		onClick: () => n((e) => !e),
		className: "mb-1 flex w-full items-center gap-1 text-left text-xs font-medium text-rose-700 [[data-theme=dark]_&]:text-rose-300",
		children: ["Error", /* @__PURE__ */ (0, H.jsx)(_, {
			icon: o,
			className: z("ml-auto size-3 shrink-0 transition-transform", t && "rotate-180")
		})]
	}), t && /* @__PURE__ */ (0, H.jsx)("div", {
		className: "rounded-md border border-rose-200 bg-rose-50 px-density-3 py-1.5 text-xs text-rose-700 [[data-theme=dark]_&]:border-rose-500/30 [[data-theme=dark]_&]:bg-rose-500/10 [[data-theme=dark]_&]:text-rose-300",
		children: e.text
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/session-categories.js
var es = {
	build: "Build",
	test: "Test",
	install: "Install",
	explore: "Explore",
	lint: "Lint",
	cleanup: "Cleanup",
	git: "Git",
	docker: "Docker",
	k8s: "Kubernetes",
	run: "Run",
	plan: "Plan",
	edit: "Edit",
	clarify: "Clarify",
	read: "Read",
	other: "Other"
}, ts = {
	build: nt,
	test: ft,
	install: Fe,
	explore: O,
	lint: Ue,
	cleanup: i,
	git: Re,
	docker: Be,
	k8s: et,
	run: Pe,
	plan: Ee,
	edit: he,
	clarify: E,
	read: ne,
	other: Te
}, ns = {
	install: 100,
	edit: 90,
	run: 80,
	test: 70,
	build: 60,
	cleanup: 50,
	docker: 40,
	k8s: 40,
	git: 30,
	explore: 20,
	lint: 20,
	plan: 20,
	read: 15,
	clarify: 10,
	other: 0
}, rs = [
	["build", {
		commands: [
			"go build",
			"make build",
			"make all",
			"cargo build",
			"npm run build",
			"yarn build",
			"task build",
			"gradle build",
			"mvn compile",
			"mvn package",
			"dotnet build",
			"pnpm build",
			"bun build",
			"mage",
			"bazel build",
			"nx build",
			"turbo build",
			"javac"
		],
		patterns: [
			".*gradle.*(build|compile|bootJar|jar).*",
			".*mvn.*(compile|package)",
			"^go build",
			"^make\\s*$",
			"^make\\s+(build|all)\\b",
			"^cargo build",
			"^task build"
		]
	}],
	["test", {
		commands: [
			"go test",
			"pytest",
			"npm test",
			"yarn test",
			"task test",
			"make test",
			"cargo test",
			"mvn test",
			"gradle test",
			"vitest",
			"jest",
			"bun test",
			"dotnet test",
			"ginkgo",
			"gotestsum",
			"zig test"
		],
		patterns: [
			".*gradle.*test",
			".*mvn.*test",
			"^go test",
			"^pytest",
			"^npm (run )?test",
			"^make\\s+test",
			"^vitest",
			"^jest",
			"^bun test",
			"^ginkgo",
			"^gotestsum"
		]
	}],
	["install", {
		commands: [
			"npm install",
			"npm i",
			"yarn install",
			"yarn add",
			"go mod tidy",
			"go mod download",
			"go get",
			"pip install",
			"pip3 install",
			"cargo add",
			"brew install",
			"apt install",
			"apt-get install",
			"pnpm install",
			"pnpm add",
			"bun install",
			"bun add",
			"poetry install",
			"poetry add",
			"uv pip install",
			"pdm install",
			"pdm add"
		],
		patterns: [
			"^npm (install|i)\\b",
			"^yarn (install|add)\\b",
			"^pip3? install",
			"^go (mod tidy|mod download|get)",
			"^pnpm (install|add)\\b",
			"^bun (install|add)\\b",
			"^poetry (install|add)\\b",
			"^uv pip install",
			"^pdm (install|add)\\b"
		]
	}],
	["explore", {
		tools: [
			"Read",
			"Grep",
			"Glob",
			"LSP",
			"WebFetch",
			"WebSearch"
		],
		commands: /* @__PURE__ */ "ls.md5.echo.find.grep.rg.ag.cat.head.tail.less.more.tree.wc.file.stat.du.df.pwd.which.whereis.type.fd.bat.exa.eza.fzf.jq.yq.ripgrep.sd.diff.go list.git status.git diff.git log.ps.printenv.sed".split("."),
		patterns: [
			"^ls\\b",
			"^find\\b",
			"^grep\\b",
			"^rg\\b",
			"^cat\\b",
			"^head\\b",
			"^tail\\b",
			"^tree\\b",
			"^fd\\b",
			"^bat\\b",
			"^exa\\b",
			"^eza\\b",
			"^jq\\b",
			"^yq\\b",
			"^diff\\b",
			"^go list\\b",
			"^git\\s+(status|diff|log)\\b"
		]
	}],
	["lint", {
		commands: [
			"golangci-lint",
			"eslint",
			"gofmt",
			"go fmt",
			"prettier",
			"black",
			"flake8",
			"pylint",
			"rubocop",
			"shellcheck",
			"task fmt",
			"make fmt",
			"make lint",
			"biome",
			"ruff",
			"mypy",
			"staticcheck",
			"buf lint",
			"deno lint",
			"oxlint"
		],
		patterns: [
			"lint",
			"^go fmt",
			"^gofmt",
			"^prettier",
			"^black\\b",
			"^biome\\b",
			"^ruff\\b",
			"^mypy\\b",
			"^staticcheck\\b"
		]
	}],
	["cleanup", {
		commands: [
			"rm",
			"rmdir",
			"git clean",
			"make clean",
			"cargo clean",
			"go clean",
			"npm cache clean",
			"docker prune",
			"docker system prune"
		],
		patterns: [
			"^rm\\b",
			"^rmdir\\b",
			"clean\\b",
			"prune\\b"
		]
	}],
	["git", {
		commands: [
			"git show",
			"git branch",
			"git checkout",
			"git switch",
			"git commit",
			"git push",
			"git pull",
			"git fetch",
			"git merge",
			"git rebase",
			"git stash",
			"git add",
			"git reset",
			"git clone",
			"git remote",
			"git tag"
		],
		patterns: ["^git\\b"]
	}],
	["docker", {
		commands: [
			"docker run",
			"docker build",
			"docker push",
			"docker pull",
			"docker ps",
			"docker images",
			"docker logs",
			"docker exec",
			"docker stop",
			"docker start",
			"docker rm",
			"docker rmi",
			"docker-compose",
			"podman"
		],
		patterns: [
			"^docker\\b",
			"^docker-compose\\b",
			"^podman\\b"
		]
	}],
	["k8s", {
		commands: [
			"kubectl",
			"helm",
			"k9s",
			"kubectx",
			"kubens",
			"kustomize",
			"minikube",
			"kind"
		],
		patterns: [
			"^kubectl\\b",
			"^helm\\b",
			"^k9s\\b",
			"^kubectx\\b",
			"^kubens\\b",
			"^kustomize\\b",
			"^minikube\\b",
			"^kind\\b"
		]
	}],
	["run", {
		tools: ["KillShell"],
		commands: [
			"go run",
			"python",
			"python3",
			"node",
			"bun run",
			"deno run",
			"ruby",
			"perl",
			"php",
			"java"
		],
		patterns: [
			".*gradle.*run.*",
			"^go run\\b",
			"^python3?\\b",
			"^node\\b",
			"^bun run\\b",
			"^deno run\\b",
			"^ruby\\b",
			"^perl\\b",
			"^php\\b",
			"^java\\s+-jar\\b",
			"^\\./[\\w.-]+\\.(sh|bash|py|rb|pl)$",
			"^bash\\s+\\S+\\.sh"
		]
	}],
	["plan", {
		tools: [
			"Task",
			"TodoWrite",
			"EnterPlanMode"
		],
		commands: [
			"task",
			"make help",
			"task explore",
			"task plan",
			"task todos",
			"task todo"
		],
		patterns: [
			"^task\\s*$",
			"^task\\s+--list",
			"^make\\s+help"
		]
	}],
	["edit", {
		tools: [
			"Edit",
			"Write",
			"NotebookEdit"
		],
		commands: ["mkdir"],
		patterns: ["sed.* -i"]
	}],
	["clarify", { tools: [
		"AskUserQuestion",
		"ExitPlanMode",
		"TaskOutput"
	] }]
], is = rs.map(([e, t]) => [e, (t.patterns ?? []).map((e) => new RegExp(e))]);
function as(e, t) {
	if (!t.matched || t.category === "other") return e;
	if (!e.matched || e.category === "other" || t.specificity > e.specificity) return t;
	if (t.specificity < e.specificity) return e;
	let n = ns[t.category], r = ns[e.category];
	return n > r ? t : n < r ? e : t.category < e.category ? t : e;
}
function os(e) {
	let t = e.trim();
	if (!t) return "other";
	let n = {
		category: "other",
		specificity: 0,
		matched: !1
	};
	for (let [e, r] of rs) for (let i of r.commands ?? []) (t === i || t.startsWith(`${i} `)) && (n = as(n, {
		category: e,
		specificity: i.length,
		matched: !0
	}));
	for (let [e, r] of is) for (let i of r) i.test(t) && (n = as(n, {
		category: e,
		specificity: i.source.length,
		matched: !0
	}));
	return n.category;
}
function ss(e) {
	for (let [t, n] of rs) if (n.tools?.includes(e)) return t;
	return "other";
}
function cs(e, t) {
	return typeof e?.[t] == "string" ? e[t] : "";
}
function ls(e, t) {
	if ((cs(t, "file_path") || cs(t, "notebook_path") || cs(t, "path")).includes("/.claude/plans/")) return "plan";
	let n = ss(e);
	return n === "other" && e === "Bash" ? os(cs(t, "command")) : n;
}
function us(e) {
	return e.kind === "thinking" && /^\d+ encrypted reasoning records? (?:at|over) \S/.test(e.text ?? "");
}
function ds(e, t) {
	if (e.pending) return !0;
	if (e.kind === "thinking") return t.showThinking;
	if (e.kind !== "tool") return !0;
	let n = e.tool ?? "";
	return !(t.hiddenTools.has(n) || t.hiddenCategories.has(ls(n, e.toolInput)) || e.source && t.hiddenSources.has(e.source));
}
function fs(e) {
	let t = /* @__PURE__ */ new Set(), n = /* @__PURE__ */ new Map(), r = /* @__PURE__ */ new Set();
	for (let i of e) {
		if (i.kind !== "tool") continue;
		let e = i.tool ?? "";
		t.add(ls(e, i.toolInput)), n.has(e) || n.set(e, gi(e).label), i.source && r.add(i.source);
	}
	return {
		categories: [...t].sort((e, t) => ns[t] - ns[e] || e.localeCompare(t)),
		tools: [...n].map(([e, t]) => ({
			key: e,
			label: t
		})).sort((e, t) => e.label.localeCompare(t.label)),
		sources: [...r].sort()
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewerMenu.js
var ps = [
	{
		value: void 0,
		icon: fe,
		label: "Use page density"
	},
	{
		value: "compact",
		icon: s,
		label: "Compact"
	},
	{
		value: "comfortable",
		icon: ae,
		label: "Comfortable"
	},
	{
		value: "spacious",
		icon: ie,
		label: "Spacious"
	}
], ms = [
	{
		value: void 0,
		icon: se,
		label: "Use page theme"
	},
	{
		value: "light",
		icon: A,
		label: "Light"
	},
	{
		value: "dark",
		icon: j,
		label: "Dark"
	}
];
function hs({ menuHeader: e, density: t, onDensityChange: n, theme: r, onThemeChange: i, filters: a, hiddenCategories: o, hiddenTools: s, hiddenSources: c, onToggleCategory: l, onToggleTool: f, onToggleSource: p, showThinking: m, onToggleThinking: h, hasThinking: g, hasEncryptedReasoning: _, showEncryptedReasoning: v, onToggleEncryptedReasoning: y, showEstimatedToolCost: b, onToggleEstimatedToolCost: x, onEstimateTokens: S, onCalculateMissingTokens: C, estimatingTokens: w }) {
	return /* @__PURE__ */ (0, H.jsx)(d, {
		icon: u,
		hideChevron: !0,
		variant: "ghost",
		size: "icon",
		align: "right",
		title: "Session options",
		menuLabel: "Session options",
		menuClassName: "min-w-[12rem] max-h-[70vh] overflow-auto px-1",
		header: e,
		children: () => /* @__PURE__ */ (0, H.jsxs)("div", {
			className: "text-popover-foreground",
			children: [
				/* @__PURE__ */ (0, H.jsx)(gs, {
					label: "Density",
					options: ps,
					value: t,
					onChange: n
				}),
				/* @__PURE__ */ (0, H.jsx)(gs, {
					label: "Theme",
					options: ms,
					value: r,
					onChange: i
				}),
				/* @__PURE__ */ (0, H.jsxs)(_s, { children: [
					S && /* @__PURE__ */ (0, H.jsx)("button", {
						type: "button",
						role: "menuitem",
						className: vs,
						disabled: w,
						onClick: S,
						children: "Estimate tokens/cost for all rows"
					}),
					C && /* @__PURE__ */ (0, H.jsx)("button", {
						type: "button",
						role: "menuitem",
						className: vs,
						disabled: w,
						onClick: C,
						children: "Calculate missing rows"
					}),
					/* @__PURE__ */ (0, H.jsx)(ys, {
						label: "Show estimated tool cost",
						checked: b,
						onToggle: x
					})
				] }),
				a.categories.length > 0 && /* @__PURE__ */ (0, H.jsx)(_s, {
					heading: "Categories",
					children: a.categories.map((e) => /* @__PURE__ */ (0, H.jsx)(ys, {
						label: es[e],
						icon: ts[e],
						checked: !o.has(e),
						onToggle: () => l(e)
					}, e))
				}),
				a.tools.length > 0 && /* @__PURE__ */ (0, H.jsx)(_s, {
					heading: "Tools",
					children: a.tools.map((e) => /* @__PURE__ */ (0, H.jsx)(ys, {
						label: e.label,
						icon: gi(e.key).icon,
						checked: !s.has(e.key),
						onToggle: () => f(e.key)
					}, e.key))
				}),
				a.sources.length > 1 && /* @__PURE__ */ (0, H.jsx)(_s, {
					heading: "Source",
					children: a.sources.map((e) => /* @__PURE__ */ (0, H.jsx)(ys, {
						label: e,
						checked: !c.has(e),
						onToggle: () => p(e)
					}, e))
				}),
				g && /* @__PURE__ */ (0, H.jsxs)(_s, { children: [/* @__PURE__ */ (0, H.jsx)(ys, {
					label: "Reasoning",
					checked: m,
					onToggle: h
				}), _ && /* @__PURE__ */ (0, H.jsx)(ys, {
					label: "Encrypted reasoning",
					checked: v,
					onToggle: y
				})] })
			]
		})
	});
}
function gs({ label: e, options: t, value: n, onChange: r }) {
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "flex items-center justify-between gap-2 px-2 py-1",
		children: [/* @__PURE__ */ (0, H.jsx)("span", {
			className: "text-xs text-muted-foreground",
			children: e
		}), /* @__PURE__ */ (0, H.jsx)("div", {
			className: "flex items-center gap-0.5 rounded-md border border-border p-0.5",
			children: t.map((e) => {
				let t = n === e.value;
				return /* @__PURE__ */ (0, H.jsx)("button", {
					type: "button",
					role: "menuitemradio",
					"aria-checked": t,
					"aria-label": e.label,
					title: e.label,
					onClick: () => r(e.value),
					className: z("flex h-5 w-5 items-center justify-center rounded transition-colors focus:outline-none", t ? "bg-accent text-foreground" : "text-muted-foreground hover:text-foreground focus:text-foreground"),
					children: /* @__PURE__ */ (0, H.jsx)(_, {
						icon: e.icon,
						className: "text-xs"
					})
				}, e.label);
			})
		})]
	});
}
function _s({ heading: e, children: t }) {
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "mt-1 border-t border-border pt-0.5",
		children: [e && /* @__PURE__ */ (0, H.jsx)("div", {
			className: "px-2 py-1 text-[11px] font-medium text-muted-foreground",
			children: e
		}), t]
	});
}
var vs = "flex w-full items-center gap-2 rounded-md px-2 py-1 text-left text-xs transition-colors hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:outline-none";
function ys({ label: e, checked: t, onToggle: n, icon: r }) {
	return /* @__PURE__ */ (0, H.jsxs)("button", {
		type: "button",
		role: "menuitemcheckbox",
		"aria-checked": t,
		className: z(vs, !t && "text-muted-foreground"),
		onClick: n,
		children: [
			/* @__PURE__ */ (0, H.jsx)("span", {
				"aria-hidden": !0,
				className: z("flex h-3.5 w-3.5 shrink-0 items-center justify-center rounded border", t ? "border-primary bg-primary text-primary-foreground" : "border-input"),
				children: t && /* @__PURE__ */ (0, H.jsx)(_, {
					icon: l,
					className: "text-[0.6rem]"
				})
			}),
			r && /* @__PURE__ */ (0, H.jsx)(_, {
				icon: r,
				className: "size-3.5 shrink-0 text-muted-foreground"
			}),
			/* @__PURE__ */ (0, H.jsx)("span", {
				className: "min-w-0 flex-1 truncate",
				children: e
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/use-session-scroll.js
function bs(e, t, n) {
	return Math.min(e + Math.max(1, t), n);
}
function xs(e, t) {
	return e.scrollHeight - e.scrollTop - e.clientHeight <= t;
}
function Ss(e, t) {
	return e <= t;
}
var Cs = 500, ws = /* @__PURE__ */ new Set([
	"ArrowUp",
	"ArrowDown",
	"PageUp",
	"PageDown",
	"Home",
	"End",
	" "
]);
function Ts(e) {
	let { total: t, enabled: n, windowSize: r, batchSize: i, resetKey: a } = e, o = e.bottomThreshold ?? 64, s = e.topThreshold ?? 600, c = (0, K.useRef)(null), [l, u] = (0, K.useState)(null), [d, f] = (0, K.useState)(null), p = (0, K.useCallback)((e) => {
		c.current = e, u(e);
	}, []), m = (0, K.useRef)(!0), h = (0, K.useRef)(0), g = (0, K.useRef)(null), _ = (0, K.useRef)(!1), v = (0, K.useRef)(!0), y = (0, K.useRef)(!1), b = e.firstKey, x = (0, K.useRef)({
		resetKey: a,
		total: t,
		firstKey: b
	}), S = (0, K.useRef)(null), C = (0, K.useRef)(e.onReachStart), [w, T] = (0, K.useState)(r), [E, D] = (0, K.useState)(!0), [O, k] = (0, K.useState)({
		resetKey: a,
		total: t,
		firstKey: b
	});
	(O.resetKey !== a || O.total !== t || O.firstKey !== b) && (n && O.resetKey === a && O.firstKey !== b && t > O.total && T((e) => e + t - O.total), k({
		resetKey: a,
		total: t,
		firstKey: b
	}));
	let A = Math.max(0, t - (n ? w : t)), j = n && A > 0, M = (0, K.useRef)(j), N = (0, K.useCallback)(() => {
		let e = c.current;
		e && (e.scrollTop = e.scrollHeight, h.current = e.scrollTop);
	}, []), ee = (0, K.useCallback)(() => {
		_.current = !1, m.current = !0, D(!0), N();
	}, [N]), te = (0, K.useCallback)(() => {
		m.current = !1, D(!1), g.current = null, v.current = !1, M.current ? (_.current = !0, T(t)) : c.current && (c.current.scrollTop = 0, h.current = 0);
	}, [t]), ne = (0, K.useCallback)(() => {
		if (y.current || !M.current) return;
		y.current = !0;
		let e = c.current;
		g.current = e ? e.scrollHeight : null, T((e) => bs(e, i, t));
	}, [i, t]), P = (0, K.useRef)(ne);
	return (0, K.useLayoutEffect)(() => {
		C.current = e.onReachStart, M.current = j, P.current = ne;
	}, [
		e.onReachStart,
		j,
		ne
	]), (0, K.useLayoutEffect)(() => {
		n && (T(r), m.current = !0, D(!0), y.current = !1, _.current = !1, v.current = !0);
	}, [
		n,
		a,
		r
	]), (0, K.useLayoutEffect)(() => {
		let e = x.current;
		if (x.current = {
			resetKey: a,
			total: t,
			firstKey: b
		}, !n) return;
		let r = e.resetKey === a && t > e.total, i = r && e.firstKey !== b;
		r && !i && !m.current && T((n) => n + t - e.total);
		let o = c.current;
		o && (_.current ? (_.current = !1, o.scrollTop = 0, h.current = 0) : v.current ? (v.current = !1, g.current = null, N()) : i && S.current != null ? (o.scrollTop += o.scrollHeight - S.current, h.current = o.scrollTop) : g.current == null ? m.current && N() : (o.scrollTop += o.scrollHeight - g.current, g.current = null, h.current = o.scrollTop), S.current = o.scrollHeight, y.current = !1);
	}, [
		n,
		w,
		t,
		b,
		a,
		N
	]), (0, K.useEffect)(() => {
		let e = l;
		if (!n || !e) return;
		let t = !1, r = 0, i = () => {
			r = performance.now() + Cs;
		}, a = () => t || performance.now() < r, c = (e) => {
			m.current = e, D(e);
		}, u = () => {
			let t = e.scrollTop < h.current, n = xs(e, o);
			m.current && a() && (t || !n) ? c(!1) : m.current && !n && N(), h.current = e.scrollTop, S.current = e.scrollHeight, t && Ss(e.scrollTop, s) && _();
		}, d = (t) => {
			if (i(), t.deltaY >= 0) return;
			let n = Ss(e.scrollTop, s), r = M.current || C.current !== void 0;
			(e.scrollHeight > e.clientHeight || n && r) && c(!1), n && _();
		}, f = (e) => {
			ws.has(e.key) && i();
		}, p = () => {
			t = !0;
		}, g = () => {
			t = !1, i();
		}, _ = () => {
			M.current ? P.current() : C.current?.();
		}, v = [
			[
				e,
				"scroll",
				u
			],
			[
				e,
				"wheel",
				d
			],
			[
				e,
				"touchmove",
				i
			],
			[
				e,
				"keydown",
				f
			],
			[
				e,
				"pointerdown",
				p
			],
			[
				window,
				"pointerup",
				g
			],
			[
				window,
				"pointercancel",
				g
			]
		], y = new AbortController();
		for (let [e, t, n] of v) e.addEventListener(t, n, {
			passive: !0,
			signal: y.signal
		});
		return () => y.abort();
	}, [
		n,
		l,
		o,
		s,
		N
	]), (0, K.useEffect)(() => {
		if (!n || !l || !d || typeof ResizeObserver > "u") return;
		let e = new ResizeObserver(() => {
			m.current && N();
		});
		return e.observe(d), e.observe(l), () => e.disconnect();
	}, [
		n,
		l,
		d,
		N
	]), {
		scrollRef: p,
		contentRef: f,
		startIndex: A,
		hasMore: j,
		following: E,
		jumpToStart: te,
		resumeFollowing: ee
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.pending-tools.js
function Es(e, t) {
	let n = [...e];
	for (let [e, r] of t.entries()) {
		let t = n.filter((e) => e.kind === "tool" && (r.toolCallId && e.toolCallId === r.toolCallId || r.approvalId && e.approvalId === r.approvalId || r.sessionId && e.sessionId === r.sessionId && e.tool === r.tool)), i = t.length === 1 ? t[0] : void 0;
		i ? Object.assign(i, {
			pending: !0,
			toolInput: r.input ?? i.toolInput,
			toolCallId: r.toolCallId ?? i.toolCallId,
			approvalId: r.approvalId ?? i.approvalId,
			sessionId: r.sessionId ?? i.sessionId,
			...Ds(r)
		}) : n.push({
			id: `pending-${r.approvalId ?? r.toolCallId ?? `${r.tool}-${e}`}`,
			kind: "tool",
			tool: r.tool,
			...r.input ? { toolInput: r.input } : {},
			...r.toolCallId ? { toolCallId: r.toolCallId } : {},
			...r.approvalId ? { approvalId: r.approvalId } : {},
			...r.sessionId ? { sessionId: r.sessionId } : {},
			...Ds(r),
			pending: !0
		});
	}
	return n;
}
function Ds(e) {
	let t = e.kind ?? e.request?.kind;
	return {
		...t ? { approvalKind: t } : {},
		...e.request ? { approvalRequest: e.request } : {}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionViewer.js
var Os = /* @__PURE__ */ e(r(), 1);
function ks(e, t) {
	let n = new Set(e);
	return n.has(t) ? n.delete(t) : n.add(t), n;
}
function As({ session: e, className: t, defaultExpanded: n = !1, showThinking: r = !0, showHeader: i = !0, showContextMeter: a = !0, showMenu: o = !0, headerActions: s, menuHeader: c, menuContainer: l, defaultDensity: u, defaultTheme: d, scrollable: f = !1, initialPromptSummary: p, scrollControls: m = "floating", windowSize: h = 60, batchSize: v = 40, scrollResetKey: y, onReachStart: b, loadingOlder: x = !1, showRowMetadata: S = !1, showRaw: C = !1, renderMessageBadge: w, pendingTools: T = [], onPendingToolDecision: E, sizeTokens: D }) {
	let O = (0, K.useMemo)(() => Es(ti(e), T), [e, T]), k = (0, K.useMemo)(() => Eo(O), [O]), A = (0, K.useMemo)(() => ni(e), [e]), j = Vo(e, O, D), M = g(), [N, ee] = (0, K.useState)(u), [te, ne] = (0, K.useState)(d), [P, re] = (0, K.useState)(() => /* @__PURE__ */ new Set()), [F, ie] = (0, K.useState)(() => /* @__PURE__ */ new Set()), [ae, se] = (0, K.useState)(() => /* @__PURE__ */ new Set()), [ce, ue] = (0, K.useState)(void 0), de = ce ?? r, [fe, pe] = (0, K.useState)(!1), [me, he] = (0, K.useState)(!1), ge = (0, K.useMemo)(() => fs(O), [O]), _e = (0, K.useMemo)(() => O.some((e) => e.kind === "thinking"), [O]), ve = (0, K.useMemo)(() => O.some(us), [O]), ye = {
		hiddenCategories: P,
		hiddenTools: F,
		hiddenSources: ae,
		showThinking: de
	}, L = k.filter((e) => {
		let t = Co(e) ? e.representative : e;
		return (fe || !us(t)) && ds(t, ye);
	}), be = O.find((e) => e.kind === "user")?.id, xe = y ?? O[0]?.id ?? "", { scrollRef: Se, contentRef: Ce, startIndex: we, following: Te, jumpToStart: Ee, resumeFollowing: De } = Ts({
		total: L.length,
		enabled: f,
		windowSize: h,
		batchSize: v,
		resetKey: xe,
		...O[0] ? { firstKey: O[0].id } : {},
		...b ? { onReachStart: b } : {}
	});
	if (O.length === 0) return /* @__PURE__ */ (0, H.jsx)("div", {
		className: z("rounded-md border border-dashed border-border p-density-4 text-center text-sm text-muted-foreground", t),
		children: "No session activity."
	});
	let Oe = _i(O), ke = N ?? M, Ae = {
		...N ? { "data-density": N } : {},
		...te ? { "data-theme": te } : {}
	}, je = o ? /* @__PURE__ */ (0, H.jsx)(hs, {
		menuHeader: c,
		density: N,
		onDensityChange: ee,
		theme: te,
		onThemeChange: ne,
		filters: ge,
		hiddenCategories: P,
		hiddenTools: F,
		hiddenSources: ae,
		onToggleCategory: (e) => re((t) => ks(t, e)),
		onToggleTool: (e) => ie((t) => ks(t, e)),
		onToggleSource: (e) => se((t) => ks(t, e)),
		showThinking: de,
		onToggleThinking: () => ue(!de),
		hasThinking: _e,
		hasEncryptedReasoning: ve,
		showEncryptedReasoning: fe,
		onToggleEncryptedReasoning: () => pe((e) => !e),
		showEstimatedToolCost: me,
		onToggleEstimatedToolCost: () => he((e) => !e),
		...j.estimateAll ? {
			onEstimateTokens: j.estimateAll,
			onCalculateMissingTokens: j.calculateMissing,
			estimatingTokens: j.pending
		} : {}
	}) : null, Me = je && !l, Ne = L.length === 0 ? /* @__PURE__ */ (0, H.jsx)("div", {
		className: "rounded-md border border-dashed border-border p-density-4 text-center text-sm text-muted-foreground",
		children: "All actions are hidden by the active filters."
	}) : /* @__PURE__ */ (0, H.jsx)("ol", {
		className: "relative",
		children: L.slice(we).map((e, t) => {
			let r = we + t === L.length - 1;
			return Co(e) ? /* @__PURE__ */ (0, H.jsx)(Wo, {
				group: e,
				last: r,
				showEstimatedToolCost: me,
				defaultExpanded: n,
				showRowMetadata: S,
				showRaw: C,
				renderMessageBadge: w,
				onPendingToolDecision: E
			}, e.id) : /* @__PURE__ */ (0, H.jsx)(Uo, {
				event: e,
				initialPrompt: e.id === be,
				...e.id === be && p ? { initialPromptSummary: p } : {},
				showEstimatedToolCost: me,
				last: r,
				defaultExpanded: n,
				showRowMetadata: S,
				showRaw: C,
				renderMessageBadge: w,
				onPendingToolDecision: E
			}, e.id);
		})
	});
	return /* @__PURE__ */ (0, H.jsx)("div", {
		className: z("@container/session-viewer min-w-0 bg-background text-sm text-foreground data-[theme=dark]:bg-[var(--clicky-bg-subtle)] [[data-theme=dark]_&]:bg-[var(--clicky-bg-subtle)]", f && "flex h-full min-h-0 flex-col", t),
		...Ae,
		children: /* @__PURE__ */ (0, H.jsx)(Bo.Provider, {
			value: j.context,
			children: /* @__PURE__ */ (0, H.jsxs)(le, {
				density: ke,
				children: [
					je && l && (0, Os.createPortal)(je, l),
					(i || s || Me) && /* @__PURE__ */ (0, H.jsxs)("div", {
						"data-session-viewer-header": !0,
						className: z("flex min-w-0 flex-wrap items-center justify-between gap-x-density-3 gap-y-density-2", f ? "shrink-0 border-b border-border px-density-3 py-density-2 @min-[48rem]/session-viewer:px-density-4" : "mb-density-3"),
						children: [i && /* @__PURE__ */ (0, H.jsxs)("div", {
							className: "flex min-w-0 flex-1 flex-wrap items-center gap-x-density-3 gap-y-1 text-xs text-muted-foreground",
							children: [
								Oe.model && /* @__PURE__ */ (0, H.jsxs)("span", {
									className: "inline-flex items-center gap-1 font-medium text-foreground",
									children: [/* @__PURE__ */ (0, H.jsx)(_, {
										icon: I,
										className: "size-3.5"
									}), Oe.model]
								}),
								/* @__PURE__ */ (0, H.jsxs)("span", { children: [Oe.toolCount, " actions"] }),
								/* @__PURE__ */ (0, H.jsxs)("span", { children: [Oe.messageCount, " messages"] }),
								A && /* @__PURE__ */ (0, H.jsx)(so, {
									metadata: A,
									showContextMeter: a
								})
							]
						}), (s || Me) && /* @__PURE__ */ (0, H.jsxs)("div", {
							role: "group",
							"aria-label": "Session viewer actions",
							className: "ml-auto flex min-w-0 shrink-0 items-center gap-density-2",
							children: [s, Me && je]
						})]
					}),
					f && m === "toolbar" && /* @__PURE__ */ (0, H.jsxs)("div", {
						className: "flex shrink-0 items-center justify-between gap-2 border-b border-border px-density-3 py-1.5 text-xs",
						children: [/* @__PURE__ */ (0, H.jsx)("span", {
							className: "text-muted-foreground",
							children: "Oldest → newest"
						}), /* @__PURE__ */ (0, H.jsxs)("div", {
							className: "flex items-center gap-1",
							children: [be && /* @__PURE__ */ (0, H.jsx)(B, {
								type: "button",
								variant: "ghost",
								size: "sm",
								onClick: Ee,
								className: "h-7 px-2 text-xs",
								children: "Initial prompt"
							}), /* @__PURE__ */ (0, H.jsxs)(B, {
								type: "button",
								variant: "ghost",
								size: "sm",
								onClick: De,
								className: "h-7 gap-1 px-2 text-xs",
								children: [/* @__PURE__ */ (0, H.jsx)(_, {
									icon: oe,
									className: "size-3.5"
								}), "Latest"]
							})]
						})]
					}),
					f ? /* @__PURE__ */ (0, H.jsxs)("div", {
						className: "relative min-h-0 flex-1",
						children: [/* @__PURE__ */ (0, H.jsx)("div", {
							ref: Se,
							className: "h-full overflow-y-auto",
							children: /* @__PURE__ */ (0, H.jsxs)("div", {
								ref: Ce,
								"data-session-viewer-content": !0,
								className: "p-density-3 @min-[48rem]/session-viewer:p-density-4",
								children: [x ? /* @__PURE__ */ (0, H.jsx)("p", {
									role: "status",
									className: "pb-density-2 text-center text-xs text-muted-foreground",
									children: "Loading earlier messages…"
								}) : null, Ne]
							})
						}), m === "floating" && !Te && /* @__PURE__ */ (0, H.jsxs)(B, {
							type: "button",
							variant: "secondary",
							size: "sm",
							onClick: De,
							className: "absolute bottom-density-3 left-1/2 -translate-x-1/2 shadow-md",
							children: [/* @__PURE__ */ (0, H.jsx)(_, {
								icon: oe,
								className: "size-4"
							}), "Scroll to bottom"]
						})]
					}) : Ne
				]
			})
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.transcript.js
var js = {
	sky: "border-sky-300 bg-sky-100 text-sky-800 [[data-theme=dark]_&]:border-sky-700 [[data-theme=dark]_&]:bg-sky-950/60 [[data-theme=dark]_&]:text-sky-300",
	violet: "border-violet-300 bg-violet-100 text-violet-800 [[data-theme=dark]_&]:border-violet-700 [[data-theme=dark]_&]:bg-violet-950/60 [[data-theme=dark]_&]:text-violet-300",
	emerald: "border-emerald-300 bg-emerald-100 text-emerald-800 [[data-theme=dark]_&]:border-emerald-700 [[data-theme=dark]_&]:bg-emerald-950/60 [[data-theme=dark]_&]:text-emerald-300",
	orange: "border-orange-300 bg-orange-100 text-orange-800 [[data-theme=dark]_&]:border-orange-700 [[data-theme=dark]_&]:bg-orange-950/60 [[data-theme=dark]_&]:text-orange-300",
	rose: "border-rose-300 bg-rose-100 text-rose-800 [[data-theme=dark]_&]:border-rose-700 [[data-theme=dark]_&]:bg-rose-950/60 [[data-theme=dark]_&]:text-rose-300",
	indigo: "border-indigo-300 bg-indigo-100 text-indigo-800 [[data-theme=dark]_&]:border-indigo-700 [[data-theme=dark]_&]:bg-indigo-950/60 [[data-theme=dark]_&]:text-indigo-300",
	teal: "border-teal-300 bg-teal-100 text-teal-800 [[data-theme=dark]_&]:border-teal-700 [[data-theme=dark]_&]:bg-teal-950/60 [[data-theme=dark]_&]:text-teal-300",
	fuchsia: "border-fuchsia-300 bg-fuchsia-100 text-fuchsia-800 [[data-theme=dark]_&]:border-fuchsia-700 [[data-theme=dark]_&]:bg-fuchsia-950/60 [[data-theme=dark]_&]:text-fuchsia-300"
};
function Ms({ session: e, viewerProps: t }) {
	let n = e.turns ?? [], r = (0, K.useMemo)(() => Nt(e.id, n.map((e) => e.id)), [e.id, n]), i = (0, K.useMemo)(() => Ns(n, r), [r, n]), a = (0, K.useMemo)(() => new Map(i.map((e) => [e.id, e])), [i]), o = z("min-h-0 flex-1", t?.className), s = e.id ?? t?.scrollResetKey;
	return e.detailAvailable === !1 && !e.messages?.length && !e.events?.length ? /* @__PURE__ */ (0, H.jsx)(zr, { children: "Transcript unavailable" }) : /* @__PURE__ */ (0, H.jsx)("div", {
		className: "flex h-full min-h-0 flex-col",
		children: /* @__PURE__ */ (0, H.jsx)(As, {
			session: e,
			scrollable: !0,
			...t,
			windowSize: t?.windowSize ?? 10,
			batchSize: t?.batchSize ?? 10,
			...s === void 0 ? {} : { scrollResetKey: s },
			className: o,
			showHeader: !1,
			showContextMeter: !1,
			showRowMetadata: !1,
			renderMessageBadge: (e) => {
				let t = e.turnId ? a.get(e.turnId) : void 0;
				return t ? /* @__PURE__ */ (0, H.jsx)(Ps, { badge: t }) : null;
			}
		})
	});
}
function Ns(e, t) {
	return e.map((e) => {
		let n = t[e.id] ?? "sky";
		return {
			id: e.id,
			label: Lt(e.id),
			color: n,
			className: js[n]
		};
	});
}
function Ps({ badge: e }) {
	return /* @__PURE__ */ (0, H.jsx)("span", {
		"data-testid": "message-turn-badge",
		"data-turn-color": e.color,
		title: `Turn ${e.id}`,
		className: z("mt-1 inline-flex shrink-0 rounded border px-1 py-px font-mono text-[9px] font-semibold leading-none", e.className),
		children: e.label
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.collection.js
function Fs(e) {
	return typeof e == "object" && !!e && !Array.isArray(e) && "kind" in e && e.kind === "session-collection";
}
function Is(e) {
	let t = e.sessions.find((t) => t.id === e.currentSessionId);
	if (!t) throw Error(`Session collection ${e.id} does not contain current session ${e.currentSessionId}`);
	if (!t.session) throw Error(`Current session ${e.currentSessionId} must be loaded`);
}
function Ls(e, t) {
	return e.session ?? t.get(e.id);
}
function Rs(e, t) {
	let n = /* @__PURE__ */ new Map();
	for (let r of e.sessions) n.set(r.id, zs(r, Ls(r, t)));
	let r = [];
	for (let t of e.sessions) {
		let e = n.get(t.id), i = t.parentId ? n.get(t.parentId) : void 0;
		i ? i.children.unshift(e) : r.push(e);
	}
	return r;
}
function zs(e, t) {
	let n = e.summary, r = t?.root ?? t?.agents?.find((e) => e.isRoot), i = t ? Bs(e.id, t, r?.id) : [], a = t ? t.turns?.filter((e) => !Ws(t, e.id) || Ws(t, e.id) === r?.id).map((n) => Us(e.id, n, t)) ?? [] : [];
	return {
		key: Gs(e.id),
		kind: "session",
		itemId: e.id,
		label: e.label || t?.title || t?.model || e.id,
		provider: n?.provider ?? t?.provider,
		model: n?.model ?? t?.model,
		effort: n?.effort ?? t?.reasoningEffort,
		mode: e.mode ?? n?.mode ?? t?.modelMode,
		status: e.status ?? n?.status ?? t?.live?.status,
		pid: n?.pid,
		durationMs: n?.durationMs,
		updatedAt: n?.updatedAt,
		cost: n?.cost ?? G(t?.cost),
		usage: t?.usage,
		costDetail: t?.cost,
		item: e,
		...r ? { agent: r } : {},
		children: [...i, ...a]
	};
}
function Bs(e, t, n) {
	let r = Vs(t), i = /* @__PURE__ */ new Map();
	for (let a of r) a.id && a.id !== n && !a.isRoot && i.set(a.id, Hs(e, t, a));
	let a = [];
	for (let e of r) {
		if (!e.id || !i.has(e.id)) continue;
		let t = i.get(e.id), n = e.parentId ? i.get(e.parentId) : void 0;
		n ? n.children.unshift(t) : a.push(t);
	}
	return a;
}
function Vs(e) {
	let t = /* @__PURE__ */ new Map(), n = (e) => {
		e.id && !t.has(e.id) && t.set(e.id, e), e.children?.forEach(n);
	};
	return e.root && n(e.root), e.agents?.forEach(n), [...t.values()];
}
function Hs(e, t, n) {
	let r = t.turns?.filter((e) => Ws(t, e.id) === n.id).map((n) => Us(e, n, t)) ?? [];
	return {
		key: `${e}:agent:${n.id}`,
		kind: "agent",
		itemId: e,
		label: n.desc || n.type || `Agent ${n.id}`,
		provider: t.provider,
		model: t.model,
		effort: t.reasoningEffort,
		mode: t.modelMode,
		status: void 0,
		pid: void 0,
		durationMs: void 0,
		updatedAt: void 0,
		cost: G(n.cost),
		usage: n.usage,
		costDetail: n.cost,
		agent: n,
		children: r
	};
}
function Us(e, t, n) {
	return {
		key: `${e}:turn:${t.id}`,
		kind: "turn",
		itemId: e,
		label: `Turn ${t.index}`,
		provider: n.provider,
		model: t.model || n.model,
		effort: t.reasoningEffort || n.reasoningEffort,
		mode: t.mode || n.modelMode,
		status: t.status,
		pid: void 0,
		durationMs: void 0,
		updatedAt: void 0,
		cost: G(t.cost),
		usage: t.usage,
		costDetail: t.cost,
		turn: t,
		children: []
	};
}
function Ws(e, t) {
	return e.messages?.find((e) => e.turnId === t)?.provenance?.agentId;
}
function Gs(e) {
	return `${e}:session`;
}
function Ks(e) {
	return [e.key, ...e.children.filter((e) => e.kind !== "session").flatMap(Ks)];
}
function qs(e, t) {
	let n = /* @__PURE__ */ new Set();
	for (let r of t) {
		let t = Qs(e, Gs(r));
		t && Ks(t).forEach((e) => n.add(e));
	}
	return n;
}
function Js(e, t, n, r) {
	let i = new Set(t), a = Qs(e, n);
	if (!a) return i;
	for (let e of Ks(a)) r ? i.add(e) : i.delete(e);
	return Ys(e, i), i;
}
function Ys(e, t) {
	let n = (e) => {
		e.children.filter((e) => e.kind === "session").forEach(n);
		let r = e.children.filter((e) => e.kind !== "session");
		if (r.length === 0) return t.has(e.key);
		let i = r.map(n).every(Boolean);
		return i ? t.add(e.key) : t.delete(e.key), i;
	};
	e.forEach(n);
}
function Xs(e, t) {
	return t.has(e.key) ? "checked" : e.children.some((e) => Zs(e, t)) ? "indeterminate" : "unchecked";
}
function Zs(e, t) {
	return t.has(e.key) || e.children.some((e) => Zs(e, t));
}
function Qs(e, t) {
	for (let n of e) {
		if (n.key === t) return n;
		let e = Qs(n.children, t);
		if (e) return e;
	}
}
function $s(e, t) {
	let n = [], r = (e) => {
		e.kind === "session" && Zs(e, t) && n.push(e.itemId), e.children.forEach(r);
	};
	return e.forEach(r), n;
}
function ec(e, t) {
	return $s(e, t).length;
}
function tc(e, t, n, r) {
	let i = Ls(e.sessions.find((t) => t.id === e.currentSessionId), t), a = e.sessions.flatMap((e) => {
		let i = Ls(e, t), a = Qs(n, Gs(e.id));
		return !i || !a || !Zs(a, r) ? [] : [{
			itemId: e.id,
			session: rc(i, a, r)
		}];
	}), o = a.map(({ itemId: e, session: t }) => a.length > 1 ? nc(t, e) : t), s = o.flatMap((e) => e.messages ?? []);
	s.sort((e, t) => (e.provenance?.timestamp || "").localeCompare(t.provenance?.timestamp || ""));
	let c = ac(o.map((e) => e.usage)), l = oc(o.map((e) => e.cost));
	return {
		...i,
		id: e.id,
		messages: s,
		turns: o.flatMap((e) => e.turns ?? []),
		events: o.flatMap((e) => e.events ?? []),
		verifications: a.flatMap(({ itemId: e, session: t }) => (t.verifications ?? []).map((t) => ({
			...t,
			sourceSessionId: e
		}))),
		...c ? { usage: c } : {},
		...l ? { cost: l } : {},
		toolCosts: o.flatMap((e) => e.toolCosts ?? [])
	};
}
function nc(e, t) {
	let n = (e) => `${t}:${e}`, r = new Set(e.messages?.flatMap((e) => e.id ? [e.id] : [])), i = e.messages?.map((e, t) => ({
		...e,
		id: n(e.id || `message-${t + 1}`),
		...e.turnId ? { turnId: n(e.turnId) } : {}
	})), a = e.turns?.map((e) => ({
		...e,
		id: n(e.id),
		...e.messageIds ? { messageIds: e.messageIds.map(n) } : {}
	})), o = e.events?.map((e) => ({
		...e,
		...e.turnId ? { turnId: n(e.turnId) } : {},
		...e.uuid && r.has(e.uuid) ? { uuid: n(e.uuid) } : {}
	}));
	return {
		...e,
		...i ? { messages: i } : {},
		...a ? { turns: a } : {},
		...o ? { events: o } : {}
	};
}
function rc(e, t, n) {
	if (n.has(t.key)) return e;
	let r = /* @__PURE__ */ new Set(), i = /* @__PURE__ */ new Set(), a = [], o = (e) => {
		e.kind !== "session" && (n.has(e.key) ? (a.push(e), e.kind === "turn" && e.turn && r.add(e.turn.id), e.kind === "agent" && e.agent?.id && ic(e, i)) : e.children.forEach(o));
	};
	t.children.forEach(o);
	let s = e.messages?.filter((e) => e.turnId && r.has(e.turnId) || e.provenance?.agentId && i.has(e.provenance.agentId)), c = new Set(s?.flatMap((e) => e.turnId ? [e.turnId] : []));
	r.forEach((e) => c.add(e));
	let l = e.events?.filter((e) => e.turnId && c.has(e.turnId) || e.uuid && s?.some((t) => t.id === e.uuid)), u = ac(a.map((e) => e.usage)), d = oc(a.map((e) => e.costDetail));
	return {
		...e,
		messages: s ?? [],
		turns: e.turns?.filter((e) => c.has(e.id)) ?? [],
		...l ? { events: l } : {},
		...u ? { usage: u } : {},
		...d ? { cost: d } : {},
		toolCosts: []
	};
}
function ic(e, t) {
	e.agent?.id && t.add(e.agent.id), e.children.forEach((e) => ic(e, t));
}
function ac(e) {
	let t = e.filter((e) => !!e);
	if (t.length) return sc(t);
}
function oc(e) {
	let t = e.filter((e) => !!e);
	if (!t.length) return;
	let n = [
		"inputCost",
		"outputCost",
		"reasoningCost",
		"cacheReadCost",
		"cacheWriteCost"
	], r = t.length === 1 ? t[0]?.model : void 0;
	return {
		...sc(t),
		...Object.fromEntries(n.map((e) => [e, t.reduce((t, n) => t + (n[e] ?? 0), 0)])),
		...r ? { model: r } : {}
	};
}
function sc(e) {
	return Object.fromEntries([
		"inputTokens",
		"outputTokens",
		"reasoningTokens",
		"cacheReadTokens",
		"cacheWriteTokens",
		"totalTokens"
	].map((t) => [t, e.reduce((e, n) => e + (n[t] ?? 0), 0)]));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.hierarchy.js
function cc({ collection: e, state: t, renderSessionActions: n }) {
	let r = ec(t.roots, t.checked), i = e.sessions.length, a = `${r} of ${i} session${i === 1 ? "" : "s"}`;
	return /* @__PURE__ */ (0, H.jsx)(d, {
		className: "shrink-0",
		align: "left",
		menuLabel: "Session content",
		menuClassName: "h-[min(58vh,34rem)] w-[min(42rem,calc(100vw-2rem))] overflow-hidden p-2",
		trigger: /* @__PURE__ */ (0, H.jsxs)("button", {
			type: "button",
			"aria-label": `Select session content: ${a}`,
			className: "flex h-control-h max-w-56 items-center gap-density-2 rounded-md border border-border bg-background px-density-2 text-left text-xs font-medium text-foreground shadow-sm transition-colors hover:bg-muted/40",
			children: [
				/* @__PURE__ */ (0, H.jsx)(_, {
					icon: I,
					className: "size-4 shrink-0 text-muted-foreground"
				}),
				/* @__PURE__ */ (0, H.jsx)("span", {
					className: "min-w-0 flex-1 truncate",
					children: a
				}),
				/* @__PURE__ */ (0, H.jsx)(_, {
					icon: o,
					className: "size-3.5 shrink-0 text-muted-foreground"
				})
			]
		}),
		children: () => /* @__PURE__ */ (0, H.jsx)(lc, {
			collection: e,
			state: t,
			...n ? { renderSessionActions: n } : {},
			className: "h-full"
		})
	});
}
function lc({ collection: e, state: t, renderSessionActions: n, className: r }) {
	return /* @__PURE__ */ (0, H.jsx)(ee, {
		roots: t.roots,
		ariaLabel: "Session content",
		...r ? { className: r } : {},
		showControls: !0,
		getKey: (e) => e.key,
		getChildren: (e) => e.children,
		getSearchText: (e) => [
			e.label,
			e.model,
			e.effort,
			e.mode
		].filter(Boolean).join(" "),
		defaultOpen: (t) => t.key === Gs(e.currentSessionId),
		hasMoreChildren: (n) => n.kind === "session" && !(!n.item || t.loadedSessionIds.has(n.item.id) || !n.item.src && !e.loadSession),
		loadChildren: t.loadChildren,
		renderRow: ({ node: e, loading: r, error: i }) => {
			let a = i ? String(i) : t.errors.get(e.itemId), o = e.kind === "session" && e.item ? n?.(e.item) : void 0;
			return /* @__PURE__ */ (0, H.jsx)(uc, {
				node: e,
				checkState: Xs(e, t.checked),
				loading: r || t.loading.has(e.itemId),
				onChecked: (n) => {
					t.setBranchChecked(e, n).catch(() => void 0);
				},
				...a ? { error: a } : {},
				...o ? { actions: o } : {}
			});
		}
	});
}
function uc({ node: e, checkState: t, loading: n, error: r, onChecked: i, actions: a }) {
	let o = e.kind === "session" ? Rt(e.provider) : void 0, s = e.effort ? qr(e.effort) : void 0, c = e.mode ? pc(e.mode) : void 0, l = e.kind === "turn" ? Ne : I, u = hc(e.updatedAt);
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "flex min-w-0 flex-1 items-center gap-density-2 py-1",
		children: [
			/* @__PURE__ */ (0, H.jsx)(gc, {
				label: `Include ${e.label}`,
				state: t,
				onChange: i
			}),
			/* @__PURE__ */ (0, H.jsx)(_, {
				icon: o ?? l,
				className: z("size-4 shrink-0 text-muted-foreground", o && Mt(e.provider))
			}),
			/* @__PURE__ */ (0, H.jsxs)("div", {
				className: "min-w-0 flex-1",
				children: [/* @__PURE__ */ (0, H.jsxs)("div", {
					className: "flex min-w-0 items-center gap-density-2",
					children: [/* @__PURE__ */ (0, H.jsx)("span", {
						className: "truncate text-xs font-medium text-foreground",
						children: e.label
					}), e.status ? /* @__PURE__ */ (0, H.jsxs)("span", {
						className: "inline-flex items-center gap-1 text-[10px] text-muted-foreground",
						children: [/* @__PURE__ */ (0, H.jsx)(ue, {
							status: mc(e.status),
							size: "xs"
						}), e.status]
					}) : null]
				}), /* @__PURE__ */ (0, H.jsxs)("div", {
					className: "flex min-w-0 flex-wrap gap-x-density-2 text-[10px] text-muted-foreground",
					children: [
						e.model ? /* @__PURE__ */ (0, H.jsx)("span", { children: e.model }) : null,
						e.effort ? /* @__PURE__ */ (0, H.jsxs)("span", {
							className: "inline-flex items-center gap-0.5",
							children: [
								s ? /* @__PURE__ */ (0, H.jsx)(_, {
									icon: s.icon,
									title: `${s.label} effort`,
									className: z("size-3", fc(s.tone))
								}) : null,
								e.effort,
								" effort"
							]
						}) : null,
						c?.icon ? /* @__PURE__ */ (0, H.jsx)(_, {
							icon: c.icon,
							title: `${c.label} mode`,
							className: "size-3 text-muted-foreground"
						}) : null,
						e.pid ? /* @__PURE__ */ (0, H.jsxs)("span", { children: ["pid ", e.pid] }) : null,
						e.durationMs === void 0 ? null : /* @__PURE__ */ (0, H.jsx)("span", { children: M(e.durationMs) }),
						u ? /* @__PURE__ */ (0, H.jsx)("span", {
							title: e.updatedAt,
							children: u
						}) : null,
						/* @__PURE__ */ (0, H.jsx)("span", { children: e.cost ? W(e.cost) : "-" }),
						n ? /* @__PURE__ */ (0, H.jsx)("span", { children: "Loading…" }) : null,
						r ? /* @__PURE__ */ (0, H.jsx)("span", {
							role: "alert",
							className: "text-destructive",
							children: r
						}) : null
					]
				})]
			}),
			a ? /* @__PURE__ */ (0, H.jsx)("span", {
				className: "shrink-0",
				onClick: (e) => e.stopPropagation(),
				children: a
			}) : null
		]
	});
}
var dc = {
	sky: "text-sky-600",
	amber: "text-amber-600",
	violet: "text-violet-600",
	emerald: "text-emerald-600",
	teal: "text-teal-600",
	orange: "text-orange-600",
	rose: "text-rose-600",
	indigo: "text-indigo-600",
	fuchsia: "text-fuchsia-600",
	pink: "text-pink-600",
	slate: "text-slate-500"
};
function fc(e) {
	return dc[e];
}
function pc(e) {
	let t = e.trim().toLowerCase();
	if (t in Wr) return Wr[t];
	for (let e of Pt) {
		let n = e.modes.find((e) => e.id === t);
		if (n) return {
			icon: n.icon,
			label: n.label
		};
	}
}
function mc(e) {
	switch (e.trim().toLowerCase()) {
		case "completed":
		case "succeeded": return "success";
		case "failed":
		case "cancelled":
		case "zombie": return "error";
		case "planning":
		case "ask":
		case "stopping": return "warning";
		default: return "info";
	}
}
function hc(e) {
	let [, t] = (0, K.useState)(0);
	if ((0, K.useEffect)(() => {
		if (!e) return;
		let n = window.setInterval(() => t((e) => e + 1), 3e4);
		return () => window.clearInterval(n);
	}, [e]), !e) return "";
	let n = new Date(e);
	return Number.isNaN(n.getTime()) ? "" : p(n);
}
function gc({ label: e, state: t, onChange: n }) {
	let r = (0, K.useRef)(null);
	return (0, K.useEffect)(() => {
		r.current && (r.current.indeterminate = t === "indeterminate");
	}, [t]), /* @__PURE__ */ (0, H.jsx)("input", {
		ref: r,
		type: "checkbox",
		"aria-label": e,
		checked: t === "checked",
		onClick: (e) => e.stopPropagation(),
		onChange: (e) => n(e.target.checked),
		className: "size-3.5 shrink-0 accent-primary"
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.remote.js
var _c = [
	"succeeded",
	"partial",
	"failed",
	"cancelled",
	"interrupted",
	"completed"
];
function vc(e) {
	return e !== void 0 && _c.includes(e);
}
function yc(e, t) {
	let n = e.indexOf("#"), r = n === -1 ? e : e.slice(0, n), i = n === -1 ? "" : e.slice(n), a = r.indexOf("?"), o = new URLSearchParams(a === -1 ? "" : r.slice(a + 1));
	for (let [e, n] of Object.entries(t)) o.set(e, String(n));
	return `${a === -1 ? r : r.slice(0, a)}?${o}${i}`;
}
async function bc(e, t) {
	let n = await fetch(e, {
		headers: { Accept: "application/json" },
		...t ? { signal: t } : {}
	}), r = await n.text();
	if (!n.ok) throw Error(`Failed to load session ${e} (HTTP ${n.status}): ${Oc(r)}`);
	let i;
	try {
		i = JSON.parse(r);
	} catch (t) {
		throw Error(`Session ${e} returned invalid JSON (${String(t)}): ${r.slice(0, 200)}`);
	}
	if (!Ac(i)) throw Error(`Session ${e} returned ${Array.isArray(i) ? "an array" : String(i)}, expected a session object`);
	return i;
}
function xc(e, t) {
	let n = t.some((e) => !e.placeholder), r = (e ?? []).filter((e) => !(n && e.placeholder));
	for (let e of t) {
		let t = r.findIndex((t) => t.id === e.id);
		t === -1 ? r.push(e) : r[t] = e;
	}
	return r;
}
function Sc(e, { follow: t, pageSize: n = 100, feed: r, eventSourceFactory: i, onChange: a }) {
	let o = yc(e, { follow: 1 }), s, c, l = new AbortController(), u = /* @__PURE__ */ new Map(), d = !1, f, p, m = { loading: !0 }, h, g, _ = 0, v = 0, y = (e) => {
		d || (m = e, a(e));
	}, b = () => {
		f?.close(), f = void 0, p?.(), p = void 0;
	}, x = () => r ? `the session feed for ${e}` : o, S = (e) => {
		b(), y({
			...m,
			loading: !1,
			error: e
		});
	}, C = async () => {
		let t = ++v, r = _, i = await bc(yc(e, { tail: n }), l.signal);
		if (d || t !== v) return;
		let a = new Set(i.messages?.map((e) => e.id)), o = [...u.values()].filter((e) => e.seq > r || !a.has(e.message.id)).map((e) => e.message), s = xc(m.session?.messages, i.messages ?? []), c = {
			...i,
			messages: xc(s, o)
		};
		typeof i.revision == "number" && (h = Math.max(h ?? i.revision, i.revision));
		let f = m.session === void 0 ? (i.window?.messages ?? 0) > (i.messages?.length ?? 0) : m.hasOlder;
		return y({
			...m,
			session: c,
			loading: !1,
			hasOlder: f ?? !1
		}), c;
	}, w = () => {
		let t = m.session?.messages?.[0]?.id;
		return d || s || !m.hasOlder || !t ? s ?? Promise.resolve() : (y({
			...m,
			loadingOlder: !0
		}), s = bc(yc(e, {
			before: t,
			limit: n
		}), l.signal).then((e) => {
			let t = e.messages ?? [], { error: r, ...i } = m, a = m.session;
			y({
				...i,
				...r !== void 0 && r !== c ? { error: r } : {},
				loadingOlder: !1,
				hasOlder: t.length === n,
				session: {
					...a,
					messages: xc(t, a.messages ?? [])
				}
			}), c = void 0;
		}).catch((e) => {
			d || (c = kc(e), y({
				...m,
				loadingOlder: !1,
				error: c
			}));
		}).finally(() => {
			s = void 0;
		}), s);
	}, T = (e) => {
		try {
			return JSON.parse(e.data);
		} catch (t) {
			S(`Unparseable ${e.type} frame from ${o}: ${String(t)}`);
			return;
		}
	}, E = (e, t) => {
		if (!Ac(e) || typeof e.id != "string" || !e.id) {
			S(`Entry frame from ${x()} has no message id: ${t}`);
			return;
		}
		let n = e;
		u.set(e.id, {
			message: n,
			seq: ++_
		});
		let r = m.session;
		r && y({
			...m,
			session: {
				...r,
				messages: xc(r.messages, [n])
			}
		});
	}, D = (e, t) => {
		if (!Ac(e) || typeof e.revision != "number" || typeof e.lifecycleStatus != "string" || typeof e.facets != "string") {
			S(`State frame from ${x()} lacks a numeric revision, a lifecycleStatus, and facets: ${t}`);
			return;
		}
		if (!m.session) return;
		let n = e;
		y({
			...m,
			session: {
				...m.session,
				lifecycleStatus: n.lifecycleStatus,
				...typeof n.activityState == "string" ? { activityState: n.activityState } : {}
			}
		});
		let r = h === void 0 || n.revision > h, i = g !== void 0 && n.facets !== g;
		g = n.facets, r && (h = n.revision), (r || i) && C().catch((e) => {
			d || S(kc(e));
		}), vc(n.lifecycleStatus) && b();
	}, O = (e) => {
		let t = T(e);
		t !== void 0 && E(t, String(e.data));
	}, k = (e) => {
		let t = T(e);
		t !== void 0 && D(t, String(e.data));
	}, A = (t) => {
		p = t({
			onEntry: (e) => E(e, JSON.stringify(e)),
			onState: (e) => D(e, JSON.stringify(e)),
			onError: (t) => S(`Session feed for ${e} reported an error: ${t}`)
		});
	}, j = () => {
		let t = m.session?.messages?.filter((e) => !e.placeholder).at(-1)?.id;
		o = yc(e, t ? {
			follow: 1,
			after: t
		} : { follow: 1 });
		let n = i(o);
		f = n;
		let r = !1;
		n.addEventListener("entry", (e) => {
			r = !0, O(e);
		}), n.addEventListener("state", (e) => {
			r = !0, k(e);
		}), n.addEventListener("error", (e) => {
			let t = e.data;
			if (typeof t == "string") {
				let n = T(e);
				if (n === void 0) return;
				let r = Ac(n) && typeof n.error == "string" ? n.error : t;
				S(`Session stream ${o} reported an error: ${r}`);
			} else r && n.readyState !== 2 || S(r ? `Lost the session stream ${o}` : `Could not connect to the session stream ${o}`);
		});
	};
	return r && t !== !1 && A(r), {
		loaded: C().then((n) => {
			if (!n) throw Error(`Session ${e} was closed before it loaded`);
			let i = n.lifecycleStatus, a = t ?? (i !== void 0 && !vc(i));
			return r ? a || b() : a && !d && j(), n;
		}, (e) => {
			throw d || S(kc(e)), e;
		}),
		loadOlder: w,
		close: () => {
			d = !0, l.abort(), b();
		}
	};
}
var Cc = { loading: !1 }, wc = { loading: !0 };
function Tc(e, { follow: t, pageSize: n, feed: r } = {}) {
	let i = Ge(), a = (0, K.useRef)(i), o = (0, K.useRef)(r);
	(0, K.useLayoutEffect)(() => {
		a.current = i, o.current = r;
	}, [i, r]);
	let s = r !== void 0, c = (0, K.useRef)(void 0), [l, u] = (0, K.useState)();
	(0, K.useEffect)(() => {
		if (e === void 0) return;
		u({
			src: e,
			state: wc
		});
		let r = Sc(e, {
			...t === void 0 ? {} : { follow: t },
			...n === void 0 ? {} : { pageSize: n },
			...s ? { feed: (t) => {
				let n = o.current;
				if (!n) throw Error(`The session feed for ${e} was removed while it was followed`);
				return n(t);
			} } : {},
			eventSourceFactory: a.current,
			onChange: (t) => u({
				src: e,
				state: t
			})
		});
		return c.current = r, r.loaded.catch(() => void 0), () => {
			r.close(), c.current === r && (c.current = void 0);
		};
	}, [
		e,
		t,
		n,
		s
	]);
	let d = (0, K.useCallback)(() => c.current?.loadOlder() ?? Promise.resolve(), []), f = e === void 0 ? Cc : l?.src === e ? l.state : wc;
	return (0, K.useMemo)(() => ({
		...f,
		loadOlder: d
	}), [f, d]);
}
function Ec({ state: e, enabled: t, onChange: n }) {
	let r = (0, K.useRef)(n);
	(0, K.useLayoutEffect)(() => {
		r.current = n;
	}, [n]);
	let { loading: i, error: a } = e;
	(0, K.useEffect)(() => {
		t && r.current?.(a === void 0 ? { status: i ? "loading" : "ready" } : {
			status: "error",
			error: Error(a)
		});
	}, [
		t,
		i,
		a
	]);
}
function Dc(e, t = {}) {
	let n = e?.sessions.find((t) => t.id === e.currentSessionId), r = n && !n.session ? n.src : void 0, i = Tc(r, t);
	return (0, K.useMemo)(() => {
		if (!e) return Cc;
		if (r === void 0 || !n) return {
			collection: e,
			loading: !1
		};
		let t = {
			loading: i.loading,
			...i.error ? { error: i.error } : {}
		};
		if (!i.session) return t;
		let a = i.session;
		return {
			...t,
			collection: {
				...e,
				sessions: e.sessions.map((e) => e === n ? {
					...e,
					session: a
				} : e)
			}
		};
	}, [
		e,
		n,
		r,
		i
	]);
}
function Oc(e) {
	let t = e.trim();
	if (!t) return "empty response body";
	try {
		let e = JSON.parse(t);
		if (Ac(e) && typeof e.error == "string") return e.error;
	} catch {}
	return t;
}
function kc(e) {
	return e instanceof Error ? e.message : String(e);
}
function Ac(e) {
	return typeof e == "object" && !!e && !Array.isArray(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.hierarchy-state.js
function jc(e, { selectedSessionIds: t, onSelectedSessionIdsChange: n, follow: r } = {}) {
	Is(e);
	let [i, a] = (0, K.useState)(/* @__PURE__ */ new Map()), [o, s] = (0, K.useState)(/* @__PURE__ */ new Set()), [c, l] = (0, K.useState)(/* @__PURE__ */ new Map()), u = Ge(), d = (0, K.useRef)(/* @__PURE__ */ new Map()), f = (e) => {
		d.current.get(e)?.handle.close(), d.current.delete(e);
	}, p = (e, t) => {
		let n = d.current.get(e.id);
		if (n?.src === t) return n.handle.loaded;
		f(e.id), s((t) => new Set(t).add(e.id));
		let i = Sc(t, {
			...r === void 0 ? {} : { follow: r },
			eventSourceFactory: u,
			onChange: ({ session: t, error: n, loading: r }) => {
				t && a((n) => new Map(n).set(e.id, t)), s((t) => Mc(t, e.id, r)), l((t) => Nc(t, e.id, n));
			}
		});
		return d.current.set(e.id, {
			src: t,
			handle: i
		}), i.loaded.catch(() => {
			d.current.get(e.id)?.handle === i && f(e.id);
		}), i.loaded;
	};
	(0, K.useEffect)(() => () => [...d.current.keys()].forEach(f), []), (0, K.useEffect)(() => {
		for (let [t, { src: n }] of d.current) {
			let r = e.sessions.find((e) => e.id === t);
			(!r || r.session || r.src !== n) && (f(t), a((e) => Nc(e, t, void 0)), s((e) => Mc(e, t, !1)), l((e) => Nc(e, t, void 0)));
		}
	}, [e]);
	let m = (0, K.useMemo)(() => Rs(e, i), [e, i]), h = t !== void 0, g = (t ?? []).filter((t) => e.sessions.some((e) => e.id === t)), _ = h ? g : e.defaultSelectedSessionIds?.length ? e.defaultSelectedSessionIds : [e.currentSessionId], [v, y] = (0, K.useState)(() => qs(m, _)), b = `${e.id}:${e.currentSessionId}${h ? "" : `:${_.join(",")}`}`, x = (0, K.useRef)(b);
	(0, K.useEffect)(() => {
		x.current !== b && (x.current = b, [...d.current.keys()].forEach(f), a(/* @__PURE__ */ new Map()), s(/* @__PURE__ */ new Set()), l(/* @__PURE__ */ new Map()), y(qs(Rs(e, /* @__PURE__ */ new Map()), _)));
	}, [e, b]), (0, K.useEffect)(() => {
		y((e) => Ic(m, e));
	}, [m]);
	let S = (0, K.useCallback)(async (t) => {
		let n = Ls(t, i);
		if (n) return n;
		if (t.src) return p(t, t.src);
		if (!e.loadSession) throw Error(`Session ${t.id} is not loaded and has neither a src nor a loader`);
		s((e) => new Set(e).add(t.id)), l((e) => {
			let n = new Map(e);
			return n.delete(t.id), n;
		});
		try {
			let n = await e.loadSession(t);
			if (!n.id) throw Error(`Loaded session ${t.id} has no id`);
			return a((e) => new Map(e).set(t.id, n)), n;
		} catch (e) {
			let n = e instanceof Error ? e.message : String(e);
			throw l((e) => new Map(e).set(t.id, n)), e;
		} finally {
			s((e) => {
				let n = new Set(e);
				return n.delete(t.id), n;
			});
		}
	}, [e, i]), C = h ? (t ?? []).join(",") : "";
	(0, K.useEffect)(() => {
		if (h) {
			g.length !== t.length && n?.(g), Pc(g, $s(m, v)) || y(qs(m, g));
			for (let t of g) {
				let n = e.sessions.find((e) => e.id === t);
				Ls(n, i) || o.has(t) || c.has(t) || S(n).catch(() => void 0);
			}
		}
	}, [
		h,
		C,
		e,
		m,
		i,
		o,
		c
	]);
	let w = (0, K.useCallback)(async (t) => {
		if (t.kind !== "session" || !t.item) return t.children;
		let n = await S(t.item), r = Fc(Rs(e, new Map(i).set(t.item.id, n)), t.key);
		if (!r) throw Error(`Loaded hierarchy is missing ${t.key}`);
		return v.has(t.key) && y((e) => {
			let t = new Set(e);
			return Ks(r).forEach((e) => t.add(e)), t;
		}), r.children;
	}, [
		v,
		e,
		S,
		i
	]), T = (0, K.useCallback)(async (t, r) => {
		let a = t, o = m;
		if (r && t.kind === "session" && t.item && !Ls(t.item, i)) {
			let n = await S(t.item);
			o = Rs(e, new Map(i).set(t.item.id, n)), a = Fc(o, t.key) ?? t;
		}
		let s = Js(o, v, a.key, r);
		y(s);
		let c = $s(o, s);
		Pc(c, $s(o, v)) || n?.(c);
	}, [
		v,
		e,
		S,
		i,
		n,
		m
	]);
	return {
		current: Ls(e.sessions.find((t) => t.id === e.currentSessionId), i),
		filtered: tc(e, i, m, v),
		roots: m,
		checked: v,
		setBranchChecked: T,
		loadChildren: w,
		loading: o,
		loadedSessionIds: /* @__PURE__ */ new Set([...e.sessions.filter((e) => !!e.session).map((e) => e.id), ...i.keys()]),
		errors: c
	};
}
function Mc(e, t, n) {
	if (e.has(t) === n) return e;
	let r = new Set(e);
	return n ? r.add(t) : r.delete(t), r;
}
function Nc(e, t, n) {
	if (n === void 0 ? !e.has(t) : e.get(t) === n) return e;
	let r = new Map(e);
	return n === void 0 ? r.delete(t) : r.set(t, n), r;
}
function Pc(e, t) {
	return e.length === t.length && e.every((e) => t.includes(e));
}
function Fc(e, t) {
	for (let n of e) {
		if (n.key === t) return n;
		let e = Fc(n.children, t);
		if (e) return e;
	}
}
function Ic(e, t) {
	let n = new Set(t), r = (e) => {
		t.has(e.key) ? (Ks(e).forEach((e) => n.add(e)), e.children.filter((e) => e.kind === "session").forEach(r)) : e.children.forEach(r);
	};
	return e.forEach(r), n;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.tab-state.js
function Lc(e, t, n, r) {
	let [i, a] = (0, K.useState)(e), o = n ?? i;
	return [o === "output" && !t ? "transcript" : o, (e) => {
		a(e), r?.(e);
	}];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.host-tabs.js
function Rc(e, t) {
	let n = e.findIndex((e) => e.id === "transcript") + 1;
	if (n === 0) throw Error("SessionInspector compact tabs have no transcript tab to place host tabs after");
	return [
		...e.slice(0, n),
		...t,
		...e.slice(n)
	];
}
function zc(e, t) {
	let [n, r] = (0, K.useState)();
	if (e?.length && !t) throw Error("SessionInspector hostTabs require layout=\"compact\"");
	for (let t of e ?? []) if (vo(t.id)) throw Error(`SessionInspector host tab id "${t.id}" collides with an inspector tab`);
	return {
		active: e?.find((e) => e.id === n),
		items: (e ?? []).map(({ id: e, label: t, icon: n }) => ({
			id: e,
			label: t,
			icon: n
		})),
		select: (t) => {
			let n = e?.some((e) => e.id === t) === !0;
			return r(n ? t : void 0), n;
		}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.legacy.js
function Bc({ session: e, className: t, defaultTab: n = "transcript", tab: r, onTabChange: i, transcriptProps: a, composer: o, layout: s = "default", metadata: c, toolbarActions: l, hostTabs: u }) {
	let d = s === "compact", f = zc(u, d), [p, m] = (0, K.useState)(null), [h, g] = Lc(n, !1, r, i), _ = z("h-full", a?.className), v = yo(!1), y = c ?? ni(e), b = d ? {
		...a,
		menuContainer: p,
		showMenu: p !== null && a?.showMenu !== !1
	} : a;
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: z("flex h-full min-h-0 w-full max-w-full flex-col overflow-hidden bg-background text-sm", d ? "@container rounded-none border-0 shadow-none" : "rounded-xl border border-border shadow-sm", t),
		children: [
			d ? /* @__PURE__ */ (0, H.jsx)(ho, {
				tabs: Rc(v, f.items),
				activeTab: f.active?.id ?? h,
				onSelect: (e) => {
					f.select(e) || g(e);
				},
				onMenuHost: m,
				...y ? { metadata: y } : {},
				...l ? { toolbarActions: l } : {}
			}) : /* @__PURE__ */ (0, H.jsx)(go, {
				tab: h,
				tabs: v,
				onSelect: g
			}),
			/* @__PURE__ */ (0, H.jsx)("main", {
				className: "flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden",
				children: d ? /* @__PURE__ */ (0, H.jsxs)(H.Fragment, { children: [/* @__PURE__ */ (0, H.jsx)("div", {
					className: z("min-h-0 flex-1 overflow-hidden", (f.active || h !== "transcript") && "hidden"),
					children: /* @__PURE__ */ (0, H.jsx)(As, {
						session: e,
						scrollable: !0,
						showRowMetadata: !0,
						...b,
						className: _,
						showHeader: !1,
						showContextMeter: !1
					})
				}), f.active ? /* @__PURE__ */ (0, H.jsx)("div", {
					className: "flex min-h-0 flex-1 flex-col overflow-auto",
					children: f.active.content
				}) : h === "transcript" ? null : /* @__PURE__ */ (0, H.jsx)("div", {
					className: "min-h-0 flex-1 overflow-auto p-density-4",
					children: /* @__PURE__ */ (0, H.jsx)(Aa, {
						tab: h,
						detail: void 0,
						session: e
					})
				})] }) : /* @__PURE__ */ (0, H.jsx)("div", {
					className: "min-h-0 flex-1 overflow-hidden",
					children: h === "transcript" ? /* @__PURE__ */ (0, H.jsx)(As, {
						session: e,
						scrollable: !0,
						showRowMetadata: !0,
						...a,
						className: _
					}) : /* @__PURE__ */ (0, H.jsx)(Aa, {
						tab: h,
						detail: void 0,
						session: e
					})
				})
			}),
			o ? /* @__PURE__ */ (0, H.jsx)(qa, { children: o }) : null
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.remote-view.js
function Vc({ loading: e, error: t, className: n, composer: r, children: i }) {
	let a = t ? /* @__PURE__ */ (0, H.jsx)("div", {
		role: "alert",
		className: "shrink-0 whitespace-pre-wrap break-words rounded-md border border-destructive/40 bg-destructive/5 px-density-3 py-density-2 text-xs text-destructive",
		children: t
	}) : null;
	return i ? /* @__PURE__ */ (0, H.jsxs)("div", {
		className: z("flex h-full min-h-0 w-full flex-col gap-density-2", n),
		children: [a, /* @__PURE__ */ (0, H.jsx)("div", {
			className: "min-h-0 flex-1",
			children: i
		})]
	}) : /* @__PURE__ */ (0, H.jsxs)("div", {
		"aria-busy": e,
		className: z("flex h-full min-h-0 w-full flex-col overflow-hidden rounded-xl border border-border bg-background text-sm shadow-sm", n),
		children: [/* @__PURE__ */ (0, H.jsx)("div", {
			className: "flex min-h-0 flex-1 flex-col gap-density-3 overflow-y-auto p-density-4",
			children: a ?? /* @__PURE__ */ (0, H.jsxs)(H.Fragment, { children: [
				/* @__PURE__ */ (0, H.jsx)("p", {
					className: "text-xs text-muted-foreground",
					children: "Loading session…"
				}),
				/* @__PURE__ */ (0, H.jsx)("div", { className: "h-control-h w-1/3 animate-pulse rounded-md bg-muted" }),
				/* @__PURE__ */ (0, H.jsx)("div", { className: "h-4 w-full animate-pulse rounded bg-muted" }),
				/* @__PURE__ */ (0, H.jsx)("div", { className: "h-4 w-5/6 animate-pulse rounded bg-muted" }),
				/* @__PURE__ */ (0, H.jsx)("div", { className: "h-4 w-2/3 animate-pulse rounded bg-muted" })
			] })
		}), r ? /* @__PURE__ */ (0, H.jsx)(qa, { children: r }) : null]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.js
function Hc({ session: e, src: t, follow: n, feed: r, className: i, onLoadStateChange: a, ...o }) {
	if (e !== void 0 && t !== void 0) throw Error("SessionInspector takes either `session` or `src`, not both");
	if (e === void 0 && t === void 0) throw Error("SessionInspector requires a `session` or a `src`");
	let s = n === void 0 ? {} : { follow: n }, c = Tc(t, {
		...s,
		...r ? { feed: r } : {}
	}), l = e !== void 0 && Fs(e) ? e : void 0, u = Dc(l, s), d = t === void 0 ? u : c, f = l?.sessions.find((e) => e.id === l.currentSessionId);
	Ec({
		state: d,
		enabled: t !== void 0 || f?.session === void 0 && f?.src !== void 0,
		onChange: a
	});
	let p = t === void 0 ? l ? u.collection : e : c.session, m = t !== void 0 && (c.hasOlder || c.loadingOlder) ? {
		...o,
		transcriptProps: {
			...o.transcriptProps,
			onReachStart: () => void c.loadOlder(),
			loadingOlder: c.loadingOlder === !0
		}
	} : o, h = t !== void 0 || l !== void 0 && u.collection !== l;
	return p && !h ? /* @__PURE__ */ (0, H.jsx)(Uc, {
		session: p,
		...s,
		...o,
		...i ? { className: i } : {}
	}) : /* @__PURE__ */ (0, H.jsx)(Vc, {
		loading: d.loading,
		...d.error ? { error: d.error } : {},
		...i ? { className: i } : {},
		...o.composer ? { composer: o.composer } : {},
		children: p ? /* @__PURE__ */ (0, H.jsx)(Uc, {
			session: p,
			...s,
			...m
		}) : null
	});
}
function Uc({ session: e, follow: t, className: n, defaultTab: r = "transcript", tab: i, onTabChange: a, selectedSessionIds: o, onSelectedSessionIdsChange: s, transcriptProps: c, renderSessionActions: l, onPlanChange: u, onResolveApproval: d, composer: f, layout: p = "default", metadata: m, toolbarActions: h, hostTabs: g }) {
	let _ = (0, K.useMemo)(() => Fs(e) ? void 0 : Kc(e), [e]), v = (0, K.useMemo)(() => Fs(e) ? e : _ ? Gc(_) : void 0, [_, e]), y = {
		...i ? { tab: i } : {},
		...a ? { onTabChange: a } : {}
	};
	if (v) {
		let e = {
			...y,
			...t === void 0 ? {} : { follow: t },
			...o ? { selectedSessionIds: o } : {},
			...s ? { onSelectedSessionIdsChange: s } : {},
			...n ? { className: n } : {},
			...c ? { transcriptProps: c } : {},
			...l ? { renderSessionActions: l } : {},
			...u ? { onPlanChange: u } : {},
			...d ? { onResolveApproval: d } : {},
			...f ? { composer: f } : {},
			...p === "compact" ? { layout: p } : {},
			...m ? { metadata: m } : {},
			...h ? { toolbarActions: h } : {},
			...g ? { hostTabs: g } : {}
		};
		return /* @__PURE__ */ (0, H.jsx)(Wc, {
			collection: v,
			defaultTab: r,
			...e
		});
	}
	return /* @__PURE__ */ (0, H.jsx)(Bc, {
		session: e,
		defaultTab: r,
		...y,
		...n ? { className: n } : {},
		...c ? { transcriptProps: c } : {},
		...f ? { composer: f } : {},
		...p === "compact" ? { layout: p } : {},
		...m ? { metadata: m } : {},
		...h ? { toolbarActions: h } : {},
		...g ? { hostTabs: g } : {}
	});
}
function Wc({ collection: e, follow: t, className: n, defaultTab: r = "transcript", tab: i, onTabChange: a, selectedSessionIds: o, onSelectedSessionIdsChange: s, transcriptProps: c, renderSessionActions: l, onPlanChange: u, onResolveApproval: d, composer: f, layout: p = "default", metadata: m, toolbarActions: h, hostTabs: g }) {
	let _ = jc(e, {
		...o ? { selectedSessionIds: o } : {},
		...s ? { onSelectedSessionIdsChange: s } : {},
		...t === void 0 ? {} : { follow: t }
	}), v = p === "compact", y = zc(g, v), [b, x] = (0, K.useState)(null), S = bo(_.current), [C, w] = Lc(r, S, i, a), T = z("h-full", c?.className), E = C === "costs" || C === "verification" ? _.filtered : _.current, D = m ?? ni(_.current), O = yo(S, _.current, _.filtered), k = /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "w-[min(38rem,calc(100vw-4rem))]",
		children: [
			/* @__PURE__ */ (0, H.jsx)("p", {
				className: "px-1 pb-1 text-[10px] font-semibold uppercase tracking-wide text-muted-foreground",
				children: "Session content"
			}),
			/* @__PURE__ */ (0, H.jsx)(lc, {
				collection: e,
				state: _,
				...l ? { renderSessionActions: l } : {},
				className: "h-[min(32rem,52vh)]"
			}),
			c?.menuHeader ? /* @__PURE__ */ (0, H.jsx)("div", {
				className: "mt-1 border-t border-border pt-1",
				children: c.menuHeader
			}) : null
		]
	}), A = v ? {
		...c,
		menuContainer: b,
		menuHeader: k,
		showMenu: b !== null && c?.showMenu !== !1
	} : c;
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: z("flex h-full min-h-0 w-full max-w-full flex-col overflow-hidden bg-background text-sm", v ? "@container rounded-none border-0 shadow-none" : "rounded-xl border border-border shadow-sm", n),
		children: [
			v ? /* @__PURE__ */ (0, H.jsx)(ho, {
				tabs: Rc(O, y.items),
				activeTab: y.active?.id ?? C,
				onSelect: (e) => {
					y.select(e) || w(e);
				},
				onMenuHost: x,
				...D ? { metadata: D } : {},
				...h ? { toolbarActions: h } : {}
			}) : /* @__PURE__ */ (0, H.jsxs)(H.Fragment, { children: [
				/* @__PURE__ */ (0, H.jsx)(mo, { session: _.current }),
				/* @__PURE__ */ (0, H.jsx)("div", {
					role: "toolbar",
					"aria-label": "Session content controls",
					className: "flex shrink-0 justify-start border-b border-border px-density-2 py-density-2",
					children: /* @__PURE__ */ (0, H.jsx)(cc, {
						collection: e,
						state: _,
						...l ? { renderSessionActions: l } : {}
					})
				}),
				/* @__PURE__ */ (0, H.jsx)(go, {
					tab: C,
					tabs: O,
					onSelect: w
				})
			] }),
			/* @__PURE__ */ (0, H.jsx)("main", {
				className: "flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden",
				children: v ? /* @__PURE__ */ (0, H.jsxs)(H.Fragment, { children: [/* @__PURE__ */ (0, H.jsx)("div", {
					className: z("min-h-0 flex-1 overflow-hidden", (y.active || C !== "transcript") && "hidden"),
					children: /* @__PURE__ */ (0, H.jsx)(Ms, {
						session: _.filtered,
						viewerProps: {
							...A,
							className: T
						}
					})
				}), y.active ? /* @__PURE__ */ (0, H.jsx)("div", {
					className: "flex min-h-0 flex-1 flex-col overflow-auto",
					children: y.active.content
				}) : C === "transcript" ? null : /* @__PURE__ */ (0, H.jsx)("div", {
					className: "min-h-0 flex-1 overflow-auto p-density-4",
					children: /* @__PURE__ */ (0, H.jsx)(Aa, {
						tab: C,
						detail: E,
						session: _.current,
						...u ? { onPlanChange: u } : {},
						...d ? { onResolveApproval: d } : {}
					})
				})] }) : /* @__PURE__ */ (0, H.jsx)("div", {
					className: z("min-h-0 flex-1", C === "transcript" ? "overflow-hidden" : "overflow-auto p-density-4"),
					children: C === "transcript" ? /* @__PURE__ */ (0, H.jsx)(Ms, {
						session: _.filtered,
						viewerProps: {
							...c,
							className: T
						}
					}) : /* @__PURE__ */ (0, H.jsx)(Aa, {
						tab: C,
						detail: E,
						session: _.current,
						...u ? { onPlanChange: u } : {},
						...d ? { onResolveApproval: d } : {}
					})
				})
			}),
			f ? /* @__PURE__ */ (0, H.jsx)(qa, { children: f }) : null
		]
	});
}
function Gc(e) {
	let t = e.id || "session";
	return {
		kind: "session-collection",
		id: t,
		currentSessionId: t,
		sessions: [{
			id: t,
			session: e
		}]
	};
}
function Kc(e) {
	if (typeof e == "object" && e && !Array.isArray(e)) return e;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/use-prompt-run-stream.js
var qc = {
	status: "idle",
	entries: []
}, Jc = {
	status: "running",
	entries: []
};
function Yc(e, t) {
	let n = t.id ? e.findIndex((e) => e.id === t.id) : -1;
	if (n < 0) return [...e, t];
	let r = e.slice();
	return r[n] = t, r;
}
function Xc(e) {
	return JSON.parse(e.data);
}
function Zc(e, t = {}) {
	let { baseUrl: n = "", onDone: r } = t, i = Ge(), [a, o] = (0, K.useState)(), s = (0, K.useRef)({ onDone: r });
	s.current = { onDone: r };
	let c = (0, K.useRef)(i);
	return c.current = i, (0, K.useEffect)(() => {
		if (!e) return;
		let t = !1, r = `${n}/api/captain/prompt/runs/${encodeURIComponent(e)}`, i = c.current(`${r}/stream`), a = (n) => {
			t || o((t) => ({
				runId: e,
				state: n(t?.runId === e ? t.state : Jc)
			}));
		}, l = (e, t = "The prompt run failed.") => {
			i.close(), a((n) => {
				let r = {
					entries: n.entries,
					...n.run ? { run: n.run } : {},
					...e.sessionId ? { sessionId: e.sessionId } : n.sessionId ? { sessionId: n.sessionId } : {},
					summary: e
				};
				return e.success ? {
					status: "succeeded",
					...r
				} : {
					status: "failed",
					...r,
					error: e.error || t
				};
			}), s.current.onDone?.(e);
		};
		return i.addEventListener("run", (e) => {
			let { runId: t, status: n, model: r, provider: i, mode: o, sessionId: s } = Xc(e), c = {
				...t ? { runId: t } : {},
				...n ? { status: n } : {},
				...r ? { model: r } : {},
				...i ? { provider: i } : {},
				...o ? { mode: o } : {},
				...s ? { sessionId: s } : {}
			};
			a((e) => ({
				...e,
				run: {
					...e.run,
					...c
				},
				...s ? { sessionId: s } : {}
			}));
		}), i.addEventListener("entry", (e) => {
			let t = Xc(e);
			a((e) => ({
				...e,
				entries: Yc(e.entries, t)
			}));
		}), i.addEventListener("done", (e) => {
			l(Xc(e), "The prompt run did not succeed.");
		}), i.addEventListener("error", (n) => {
			let i = n.data;
			i ? l({
				...JSON.parse(i),
				success: !1
			}) : fetch(r).then((e) => {
				e.status !== 404 || t || l({
					success: !1,
					error: "Captain no longer knows this prompt run; check its result before retrying."
				});
			}).catch((t) => {
				console.warn(`prompt run ${e}: snapshot probe after a dropped stream failed`, t);
			});
		}), () => {
			t = !0, i.close();
		};
	}, [e, n]), e ? a?.runId === e ? a.state : Jc : qc;
}
// src/PromptRunView.tsx
var Qc = {
	running: "info",
	succeeded: "success",
	failed: "danger",
	idle: "neutral"
};
function $c({ label: e, value: t }) {
	return /* @__PURE__ */ (0, H.jsxs)("span", {
		className: "inline-flex items-center gap-1",
		children: [
			/* @__PURE__ */ (0, H.jsx)("span", {
				className: "text-muted-foreground",
				children: e
			}),
			/* @__PURE__ */ (0, H.jsx)("code", {
				className: "select-all font-mono",
				children: t
			}),
			/* @__PURE__ */ (0, H.jsx)($e, {
				value: t,
				label: `Copy ${e.toLowerCase()} id`
			})
		]
	});
}
function el({ run: e, result: t }) {
	let n = [
		e.run?.model ?? e.summary?.model,
		e.run?.provider ?? e.summary?.provider,
		e.run?.mode ?? e.summary?.mode
	].filter(Boolean).join(" · "), r = e.sessionId ?? t.session_id;
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		role: "group",
		"aria-label": "Prompt run",
		className: "flex flex-wrap items-center gap-x-3 gap-y-1 text-xs",
		children: [
			/* @__PURE__ */ (0, H.jsx)(c, {
				tone: Qc[e.status],
				variant: "soft",
				size: "sm",
				children: e.status
			}),
			n && /* @__PURE__ */ (0, H.jsx)("span", {
				className: "text-muted-foreground",
				children: n
			}),
			t.run_id && /* @__PURE__ */ (0, H.jsx)($c, {
				label: "Run",
				value: t.run_id
			}),
			r && /* @__PURE__ */ (0, H.jsx)($c, {
				label: "Session",
				value: r
			}),
			e.summary?.duration && /* @__PURE__ */ (0, H.jsxs)("span", {
				className: "text-muted-foreground",
				children: ["Elapsed ", e.summary.duration]
			})
		]
	});
}
function tl({ result: e, baseUrl: t }) {
	let n = Zc(e.run_id, { baseUrl: t }), r = n.status === "running" ? "running" : n.status === "succeeded" ? "succeeded" : "failed";
	return /* @__PURE__ */ (0, H.jsxs)("div", {
		className: "flex h-[32rem] min-h-0 flex-col gap-2",
		children: [
			/* @__PURE__ */ (0, H.jsx)(el, {
				run: n,
				result: e
			}),
			n.status === "failed" && /* @__PURE__ */ (0, H.jsx)("p", {
				role: "alert",
				className: "text-sm text-red-600",
				children: n.error
			}),
			n.entries.length === 0 ? /* @__PURE__ */ (0, H.jsx)("p", {
				role: "status",
				className: "text-sm text-muted-foreground",
				children: n.status === "running" ? "Waiting for the prompt run to start…" : "The prompt run produced no transcript."
			}) : /* @__PURE__ */ (0, H.jsx)(Hc, {
				session: {
					...n.sessionId ? { id: n.sessionId } : {},
					lifecycleStatus: r,
					messages: n.entries
				},
				className: "min-h-0 flex-1 text-xs",
				layout: "compact",
				follow: !1
			})
		]
	});
}
export { tl as default };
