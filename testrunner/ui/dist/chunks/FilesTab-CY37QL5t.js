import { a as e, r as t } from "./rolldown-runtime-DUcC5eAW.js";
import { n, t as r } from "./jsx-runtime-x7lXiKn0.js";
import { t as i } from "./react-dom-Btt9x39b.js";
import { A as a, F as o, G as s, H as c, I as l, K as u, P as d, R as f, V as p, d as m, j as h, k as g, l as _, n as v, o as y, x as b } from "./TabButton-CgBdXdFR.js";
import { c as x, o as S, s as C, t as w } from "./Icon-1TqAK9JI.js";
import { t as T } from "./UiEllipsis-CFi9j7JC.js";
import { v as E } from "./WorkloadPicker-DpURbLOB.js";
import { t as D } from "./FilterBar-3AMWUBdz.js";
import { a as ee, c as O, o as k, t as A } from "./Markdown-DAMG-1X4.js";
import { C as te, T as j, d as ne, f as M, w as re, x as N, y as P } from "./UiLogoHuggingface-BcHeZaOI.js";
import { a as ie, c as F, n as ae, r as oe, t as se } from "./SplitButton-CN9HMxGY.js";
import { $ as ce, Q as le, R as ue, m as de, x as fe } from "./locations-C1R0_B7c.js";
import { a as pe, c as me, f as he, i as ge, l as I, n as _e, o as L, r as ve, s as ye, t as be, u as R } from "./ProblemActions-sB-zsOGk.js";
import { t as xe } from "./UiWarningTriangle-BAtZESM7.js";
import { t as Se } from "./UiInfo-36EsBCZP.js";
import { a as Ce, n as we, o as Te, r as Ee, t as De } from "./CodeDiff-DOcAen9V.js";
import { a as Oe } from "./CodeBlock-ob_Vsg7z.js";
import { a as z, t as ke } from "./button-C_EhpA5z.js";
import { n as Ae } from "./use-theme-CgzVVLF4.js";
import { a as je, l as Me, n as Ne, o as Pe } from "./floating-ui.react-dom-D-Vx7E7T.js";
import { c as B, i as V, n as Fe, o as Ie, p as H, r as U, s as Le, t as Re } from "./ContextMeter.model-DGAiYgTx.js";
import { a as ze, d as Be, i as Ve, o as He, s as Ue, t as We } from "./adapters-CHakxIbj.js";
import { t as Ge } from "./Tabs-zxp9XZEf.js";
import { $t as Ke, A as qe, B as Je, Bt as Ye, Ct as Xe, D as Ze, Dt as W, F as Qe, Ft as $e, H as et, I as tt, Lt as nt, M as rt, Rt as it, St as at, X as ot, Y as st, Z as ct, _t as lt, at as ut, bn as dt, c as ft, cn as pt, ct as mt, dt as ht, f as gt, fn as G, gt as _t, i as vt, j as yt, jt as K, k as bt, l as xt, ln as St, mn as Ct, mt as wt, n as Tt, rt as q, s as Et, t as Dt, v as Ot, vn as kt, wt as At, yn as jt } from "./LexicalErrorBoundary.prod-Bbi0nUIS.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/lib/palette.js
function Mt(e) {
	let t = 2166136261;
	for (let n = 0; n < e.length; n++) t ^= e.charCodeAt(n), t = Math.imul(t, 16777619);
	return t >>> 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/Avatar.js
var J = /* @__PURE__ */ e(n(), 1), Y = r();
function Nt(e) {
	return Mt(e) % 360;
}
function Pt(e, t, n) {
	if (t?.trim()) return t.trim().slice(0, n).toUpperCase();
	let r = e.replace(/^@/, "").trim(), i = (r.split(/[\\/]/).filter(Boolean).at(-1) ?? r).replace(/[^a-zA-Z0-9]+/g, " ").trim().split(/\s+/).filter(Boolean).map((e) => e.match(/[a-zA-Z0-9]/)?.[0] ?? "").filter(Boolean).slice(0, n).join("");
	return i ? i.toUpperCase() : (r.replace(/[^a-zA-Z0-9]+/g, "").slice(0, n) || "?").toUpperCase();
}
function Ft(e, t, n) {
	if (t === "group") switch (e) {
		case "solid": return {
			background: "#d8d4cc",
			borderColor: "#d8d4cc",
			color: "#5a574e"
		};
		case "stamp": return {
			background: "#fafaf7",
			borderColor: "#8d8778",
			color: "#5a574e",
			shadow: "2px 2px 0 rgba(90, 87, 78, 0.08)"
		};
		case "mono": return {
			background: "#f5f2eb",
			borderColor: "#8d8778",
			color: "#5a574e"
		};
		default: return {
			background: "#f0ede6",
			borderColor: "#b8b3a7",
			borderStyle: "dashed",
			color: "#5a574e"
		};
	}
	switch (e) {
		case "solid": return {
			background: `oklch(0.55 0.12 ${n})`,
			borderColor: `oklch(0.55 0.12 ${n})`,
			color: "#fff"
		};
		case "stamp": return {
			background: "#fafaf7",
			borderColor: `oklch(0.42 0.15 ${n})`,
			color: `oklch(0.42 0.15 ${n})`,
			shadow: "2px 2px 0 rgba(26, 26, 26, 0.08)"
		};
		case "mono": return {
			background: "#fff",
			borderColor: "#1a1a1a",
			color: "#1a1a1a"
		};
		default: return {
			background: `oklch(0.93 0.04 ${n})`,
			borderColor: `oklch(0.55 0.14 ${n} / 0.25)`,
			color: `oklch(0.35 0.14 ${n})`
		};
	}
}
function It(e, t) {
	let n = t <= 16 ? 7 : t <= 20 ? 8 : 9;
	switch (e) {
		case "stamp": return Math.max(n, Math.round(t * .34));
		case "mono": return Math.max(n, Math.round(t * .36));
		default: return Math.max(n, Math.round(t * .38));
	}
}
function Lt({ src: e, alt: t, initials: n, size: r = "sm", rounded: i, kind: a = "user", variant: o = "duotone", title: s, href: c, colorKey: l, onError: u, className: d }) {
	let [f, p] = (0, J.useState)(), m = S(), h = C(r, m), g = (i ?? (a === "group" ? "md" : "full")) === "full" ? "rounded-full" : "rounded-md", _ = Ft(o, a, Nt(l ?? t)), v = Pt(t, n, r === "xs" || r === "sm" ? 1 : 2), y = z("inline-flex shrink-0 select-none items-center justify-center overflow-hidden border", g), b = {
		width: h,
		height: h,
		borderColor: _.borderColor,
		borderStyle: _.borderStyle ?? "solid"
	};
	o === "stamp" && (b.transform = "rotate(-4deg)", b.boxShadow = _.shadow);
	let x = (e) => e === "stamp" ? 700 : r === "sm" ? 500 : 600, w = e && e !== f ? /* @__PURE__ */ (0, Y.jsx)("img", {
		src: e,
		alt: t,
		title: s ?? t,
		width: h,
		height: h,
		"data-avatar-kind": a,
		"data-avatar-variant": o,
		"data-avatar-size": r,
		className: z(y, "bg-muted object-cover", d),
		style: b,
		loading: "lazy",
		onError: (t) => {
			p(e), u?.(t);
		}
	}) : /* @__PURE__ */ (0, Y.jsx)("span", {
		role: "img",
		"aria-label": t,
		"data-avatar-kind": a,
		"data-avatar-variant": o,
		"data-avatar-size": r,
		className: z(y, o === "mono" || o === "stamp" ? "font-mono" : void 0, o === "mono" ? "tracking-[-0.05em]" : "tracking-[-0.02em]", d),
		style: {
			...b,
			background: _.background,
			color: _.color,
			fontSize: It(o, h),
			fontWeight: x(o)
		},
		title: s ?? t,
		children: v
	});
	return c ? /* @__PURE__ */ (0, Y.jsx)("a", {
		href: c,
		target: "_blank",
		rel: "noopener noreferrer",
		className: "inline-flex shrink-0",
		onClick: (e) => e.stopPropagation(),
		children: w
	}) : w;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ImagePreview.js
var Rt = {
	backgroundImage: "conic-gradient(color-mix(in srgb, var(--muted-foreground) 14%, transparent) 25%, transparent 0 50%, color-mix(in srgb, var(--muted-foreground) 14%, transparent) 0 75%, transparent 0)",
	backgroundSize: "16px 16px"
};
function zt({ src: e, alt: t, className: n }) {
	let [r, i] = (0, J.useState)(!1), [a, o] = (0, J.useState)(!1), s = t || e;
	return (0, J.useEffect)(() => {
		i(!1), o(!1);
	}, [e]), r ? /* @__PURE__ */ (0, Y.jsxs)("div", {
		role: "alert",
		className: z("m-density-4 rounded-md border border-destructive/40 p-3 text-sm text-destructive", n),
		children: ["Could not load ", s]
	}) : /* @__PURE__ */ (0, Y.jsx)("div", {
		"data-image-preview": "",
		className: z("flex size-full min-h-0 items-center justify-center overflow-auto bg-muted/30 p-density-4", n),
		style: Rt,
		children: /* @__PURE__ */ (0, Y.jsx)("img", {
			src: e,
			alt: s,
			"data-size": a ? "actual" : "fit",
			onClick: () => o((e) => !e),
			onError: () => i(!0),
			className: z("rounded-sm bg-background shadow-sm", a ? "max-w-none cursor-zoom-out" : "max-h-full max-w-full cursor-zoom-in object-contain")
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/git/DiffStat.js
var Bt = 5;
function Vt(e, t) {
	return `${e} ${t}${e === 1 ? "" : "s"}`;
}
function Ht({ additions: e, deletions: t, files: n, bars: r = !0, className: i }) {
	let a = e + t, o = a > 0 ? Math.round(e / a * Bt) : 0, s = [
		n === void 0 ? void 0 : Vt(n, "changed file"),
		Vt(e, "addition"),
		Vt(t, "deletion")
	].filter(Boolean).join(", ");
	return /* @__PURE__ */ (0, Y.jsxs)("span", {
		role: "img",
		"aria-label": s,
		title: s,
		className: z("inline-flex items-center gap-1 whitespace-nowrap tabular-nums", i),
		children: [
			n !== void 0 && /* @__PURE__ */ (0, Y.jsx)("span", {
				"aria-hidden": !0,
				className: "text-muted-foreground",
				children: n
			}),
			/* @__PURE__ */ (0, Y.jsxs)("span", {
				"aria-hidden": !0,
				className: "text-emerald-600 dark:text-emerald-400",
				children: ["+", e]
			}),
			/* @__PURE__ */ (0, Y.jsxs)("span", {
				"aria-hidden": !0,
				className: "text-rose-600 dark:text-rose-400",
				children: ["-", t]
			}),
			r && /* @__PURE__ */ (0, Y.jsx)("span", {
				className: "inline-flex gap-px",
				"aria-hidden": !0,
				children: Array.from({ length: a === 0 ? 1 : Bt }, (e, t) => {
					let n = a === 0 ? "empty" : t < o ? "add" : "del";
					return /* @__PURE__ */ (0, Y.jsx)("span", {
						"data-diff-bar": n,
						className: z("inline-block h-2 w-1.5 rounded-sm", n === "add" && "bg-emerald-500", n === "del" && "bg-rose-500", n === "empty" && "bg-muted-foreground/30")
					}, t);
				})
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/git/GitChangeList.js
function Ut({ loading: e, payload: t, error: n, emptyLabel: r = "No text diff available", className: i, maxHeightClassName: a = "max-h-[520px]", onLineAction: o, lineWidgets: s, lineSelection: c }) {
	if (e) return /* @__PURE__ */ (0, Y.jsx)("div", {
		className: z("border-t border-border bg-muted/40 px-3 py-3 text-xs text-muted-foreground", i),
		children: "Loading diff..."
	});
	if (n) return /* @__PURE__ */ (0, Y.jsx)("div", {
		className: z("border-t border-border bg-rose-50 px-3 py-3 text-xs text-rose-700 dark:bg-rose-950/30 dark:text-rose-300", i),
		children: n
	});
	if (t?.binary) return /* @__PURE__ */ (0, Y.jsx)("div", {
		className: z("border-t border-border bg-muted/40 px-3 py-3 text-xs text-muted-foreground", i),
		children: "Binary file not shown."
	});
	if (!t?.diff) return /* @__PURE__ */ (0, Y.jsx)("div", {
		className: z("border-t border-border bg-muted/40 px-3 py-3 text-xs text-muted-foreground", i),
		children: r
	});
	let l = Te(t.path);
	return /* @__PURE__ */ (0, Y.jsxs)("div", {
		className: z("border-t border-border", i),
		children: [t.truncated && /* @__PURE__ */ (0, Y.jsx)("div", {
			className: "border-b border-border bg-amber-100/70 px-3 py-1.5 text-xs text-amber-800 [[data-theme=dark]_&]:bg-amber-950/40 [[data-theme=dark]_&]:text-amber-200",
			children: "Diff truncated."
		}), /* @__PURE__ */ (0, Y.jsx)(De, {
			bare: !0,
			unified: t.diff,
			className: z("overflow-auto px-1 py-2", a),
			...l ? { language: l } : {},
			...o ? { onLineAction: o } : {},
			...s ? { lineWidgets: s } : {},
			...c ? { lineSelection: c } : {}
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/ActionError.js
function Wt({ error: e, title: t = "Error", context: n = [], actions: r, className: i }) {
	let a = oe(e) ?? {
		message: String(e),
		context: []
	};
	return /* @__PURE__ */ (0, Y.jsx)("div", {
		role: "alert",
		className: i,
		children: /* @__PURE__ */ (0, Y.jsx)(ae, {
			title: t,
			diagnostics: {
				...a,
				context: [...n, ...a.context]
			},
			...r ? { actions: r } : {}
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/comment-persistence.js
var Gt = (0, J.createContext)(null);
function Kt(e) {
	let t = `clicky.comment.${encodeURIComponent(e)}.`, n = /* @__PURE__ */ new Set(), r = /* @__PURE__ */ new Map(), i = null, a = 0, o = () => {
		a++, n.forEach((e) => e()), window.dispatchEvent(new Event("playground-comment-state"));
	};
	return {
		discardDraft(e) {
			let t = e.replace(/:body$/, "");
			this.write(`${t}:body`, ""), this.write(`${t}:facets`, {}), this.write(`${t}:target`, void 0), this.write(`${t}:mentions`, []), this.write(`${t}:open`, !1);
		},
		get version() {
			return a;
		},
		drafts() {
			let e = new Set(r.keys());
			try {
				for (let n = 0; n < sessionStorage.length; n++) {
					let r = sessionStorage.key(n);
					r?.startsWith(t) && e.add(r.slice(t.length));
				}
			} catch (e) {
				i = `Comment recovery unavailable: ${String(e)}`;
			}
			return [...e].filter((e) => e.startsWith("draft:") && e.endsWith(":body")).flatMap((e) => {
				let t = this.read(e, "");
				return typeof t == "string" && t.trim() ? [{
					key: e,
					body: t
				}] : [];
			});
		},
		get error() {
			return i;
		},
		subscribe(e) {
			return n.add(e), () => {
				n.delete(e);
			};
		},
		read(e, n) {
			if (!r.has(e)) try {
				let i = sessionStorage.getItem(t + e);
				r.set(e, i === null ? n : JSON.parse(i));
			} catch (t) {
				i = `Comment recovery unavailable: ${String(t)}`, r.set(e, n);
			}
			return r.get(e);
		},
		write(e, n) {
			r.set(e, n);
			try {
				for (let [e, n] of r) n === void 0 ? sessionStorage.removeItem(t + e) : sessionStorage.setItem(t + e, JSON.stringify(n));
				i = null;
			} catch (e) {
				i = `Comment recovery unavailable: ${String(e)}`;
			}
			o();
		}
	};
}
function qt() {
	let e = (0, J.useContext)(Gt);
	return (t) => e?.discardDraft(`draft:create:${t}:body`);
}
function X(e, t) {
	let n = (0, J.useContext)(Gt), [r, i] = (0, J.useState)(t);
	return [(0, J.useSyncExternalStore)(n?.subscribe ?? (() => () => {}), () => n ? n.read(e, r) : r), (0, J.useCallback)((r) => {
		if (!n) {
			i(r);
			return;
		}
		let a = typeof r == "function" ? r(n.read(e, t)) : r;
		n.write(e, a);
	}, [
		n,
		e,
		t
	])];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/anchoring/markdown-anchor.js
var Jt = "[data-annotated-markdown]", Yt = "[data-source-start]", Z = "li,tr", Xt = /^h([1-6])$/, Zt = .6;
function Qt(e) {
	return (e ?? "").replace(/\s+/g, " ").trim();
}
function $t(e) {
	return Qt(e.textContent).slice(0, 200);
}
function en(e) {
	let t = [];
	return [...e.querySelectorAll(Yt)].filter((e) => !e.parentElement?.closest(Yt)).map((e) => {
		let n = Xt.exec(e.tagName.toLowerCase())?.[1];
		if (n) {
			for (; t.length > 0 && (t.at(-1)?.level ?? 0) >= Number(n);) t.pop();
			t.push({
				level: Number(n),
				text: $t(e)
			});
		}
		return {
			block: e,
			path: t.map((e) => e.text),
			line: Number(e.dataset.sourceStart)
		};
	});
}
function tn(e) {
	return en(e).flatMap(({ block: e, path: t, line: n }) => [{
		element: e,
		path: t,
		line: n
	}, ...[...e.querySelectorAll(Z)].map((e) => ({
		element: e,
		path: t,
		line: n
	}))]);
}
function nn(e, t) {
	return e.length === t.length && e.every((e, n) => e === t[n]);
}
function rn(e) {
	let t = e.closest(Jt), n = e.closest(Yt);
	if (!t || !n || !t.contains(n)) return null;
	let r = e.closest(Z), i = r && n.contains(r) ? r : n;
	if ($t(i) !== "") return {
		root: t,
		block: i
	};
	let a = en(t), o = a.findIndex((e) => e.block === n || e.block.contains(n)), s = a.slice(0, o + 1).reverse().find((e) => Xt.test(e.block.tagName.toLowerCase()));
	return s ? {
		root: t,
		block: s.block
	} : null;
}
function an(e, t) {
	let n = tn(t).find((t) => t.element === e);
	if (!n) throw Error("markdownLocator: the block is not part of the rendered markdown");
	return {
		kind: "markdown",
		path: n.path,
		tag: e.tagName.toLowerCase(),
		text: $t(e),
		...Number.isInteger(n.line) && n.line > 0 ? { line: n.line } : {}
	};
}
function on(e) {
	return new Set(e.toLowerCase().match(/[\p{L}\p{N}]+/gu) ?? []);
}
function sn(e, t) {
	let n = on(e), r = on(t), i = [...n].filter((e) => r.has(e)).length, a = n.size + r.size - i;
	return a === 0 ? 0 : i / a;
}
function cn(e, t) {
	if (e.length <= 1) return e[0]?.element ?? null;
	if (t === void 0) return null;
	let n = (e) => Math.abs(e.line - t), [r, i] = [...e].sort((e, t) => n(e) - n(t));
	return r && i && n(r) === n(i) ? null : r?.element ?? null;
}
function ln(e, t) {
	let n = tn(e).filter((e) => e.element.tagName.toLowerCase() === t.tag), r = n.filter((e) => nn(e.path, t.path)), i = (e) => $t(e.element) === t.text, a = cn(r.filter(i), t.line);
	if (a) return {
		element: a,
		how: "exact"
	};
	let [o, s] = r.map((e) => ({
		candidate: e,
		score: sn($t(e.element), t.text)
	})).filter(({ score: e }) => e >= Zt).sort((e, t) => t.score - e.score);
	if (o && o.score !== s?.score) return {
		element: o.candidate.element,
		how: "edited"
	};
	let c = cn(n.filter(i), t.line);
	return c ? {
		element: c,
		how: "relocated"
	} : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/anchoring/frame-anchor.js
var un = "[data-page-agent],[data-react-grab],[data-react-grab-ignore]";
function dn(e) {
	return e.localName !== "iframe" || e.closest(un) ? null : e.contentDocument;
}
function fn(e) {
	let t = new URL(e.URL);
	return t.username = "", t.password = "", t.hash = "", t.href;
}
function pn(e, t) {
	let n = [];
	for (let r = e; r.ownerDocument !== t.ownerDocument;) {
		let e = r.ownerDocument, i = e.defaultView?.frameElement, a = e.body;
		if (!a?.contains(r) || r.closest(un) || !i || dn(i) !== e) return null;
		let o = i.ownerDocument === t.ownerDocument ? t : i.ownerDocument.body;
		if (!o?.contains(i)) return null;
		n.unshift({
			frame: i,
			parent: o,
			body: a,
			url: fn(e)
		}), r = i;
	}
	return n.length ? n : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@medv/finder/4.0.2/ffbf122184a50ce99735645cc3be9745a4a3ab74f5aedeb1f96d3135154e2178/node_modules/@medv/finder/finder.js
var mn = /* @__PURE__ */ new Set([
	"role",
	"name",
	"aria-label",
	"rel",
	"href"
]);
function hn(e, t) {
	let n = mn.has(e);
	n ||= e.startsWith("data-") && xn(e);
	let r = xn(t) && t.length < 100;
	return r ||= t.startsWith("#") && xn(t.slice(1)), n && r;
}
function gn(e) {
	return xn(e);
}
function _n(e) {
	return xn(e);
}
function vn(e) {
	return !0;
}
function yn(e, t) {
	if (e.nodeType !== Node.ELEMENT_NODE) throw Error("Can't generate CSS selector for non-element node type.");
	if (e.tagName.toLowerCase() === "html") return "html";
	let n = {
		root: document.body,
		idName: gn,
		className: _n,
		tagName: vn,
		attr: hn,
		timeoutMs: 1e3,
		seedMinLength: 3,
		optimizedMinLength: 2,
		maxNumberOfPathChecks: Infinity
	}, r = /* @__PURE__ */ new Date(), i = {
		...n,
		...t
	}, a = jn(i.root, n), o, s = 0;
	for (let t of bn(e, i, a)) {
		if ((/* @__PURE__ */ new Date()).getTime() - r.getTime() > i.timeoutMs || s >= i.maxNumberOfPathChecks) {
			let t = Dn(e, a);
			if (!t) throw Error(`Timeout: Can't find a unique selector after ${i.timeoutMs}ms`);
			return Cn(t);
		}
		if (s++, Mn(t, a)) {
			o = t;
			break;
		}
	}
	if (!o) throw Error("Selector was not found.");
	let c = [...Nn(o, e, i, a, r)];
	return c.sort(Tn), c.length > 0 ? Cn(c[0]) : Cn(o);
}
function* bn(e, t, n) {
	let r = [], i = [], a = e, o = 0;
	for (; a && a !== n;) {
		let e = Sn(a, t);
		for (let t of e) t.level = o;
		if (r.push(e), a = a.parentElement, o++, i.push(...An(r)), o >= t.seedMinLength) {
			i.sort(Tn);
			for (let e of i) yield e;
			i = [];
		}
	}
	i.sort(Tn);
	for (let e of i) yield e;
}
function xn(e) {
	if (/^[a-z\-]{3,}$/i.test(e)) {
		let t = e.split(/-|[A-Z]/);
		for (let e of t) if (e.length <= 2 || /[^aeiou]{4,}/i.test(e)) return !1;
		return !0;
	}
	return !1;
}
function Sn(e, t) {
	let n = [], r = e.getAttribute("id");
	r && t.idName(r) && n.push({
		name: "#" + CSS.escape(r),
		penalty: 0
	});
	for (let r = 0; r < e.classList.length; r++) {
		let i = e.classList[r];
		t.className(i) && n.push({
			name: "." + CSS.escape(i),
			penalty: 1
		});
	}
	for (let r = 0; r < e.attributes.length; r++) {
		let i = e.attributes[r];
		t.attr(i.name, i.value) && n.push({
			name: `[${CSS.escape(i.name)}="${CSS.escape(i.value)}"]`,
			penalty: 2
		});
	}
	let i = e.tagName.toLowerCase();
	if (t.tagName(i)) {
		n.push({
			name: i,
			penalty: 5
		});
		let t = En(e, i);
		t !== void 0 && n.push({
			name: kn(i, t),
			penalty: 10
		});
	}
	let a = En(e);
	return a !== void 0 && n.push({
		name: On(i, a),
		penalty: 50
	}), n;
}
function Cn(e) {
	let t = e[0], n = t.name;
	for (let r = 1; r < e.length; r++) {
		let i = e[r].level || 0;
		n = t.level === i - 1 ? `${e[r].name} > ${n}` : `${e[r].name} ${n}`, t = e[r];
	}
	return n;
}
function wn(e) {
	return e.map((e) => e.penalty).reduce((e, t) => e + t, 0);
}
function Tn(e, t) {
	return wn(e) - wn(t);
}
function En(e, t) {
	let n = e.parentNode;
	if (!n) return;
	let r = n.firstChild;
	if (!r) return;
	let i = 0;
	for (; r && (r.nodeType === Node.ELEMENT_NODE && (t === void 0 || r.tagName.toLowerCase() === t) && i++, r !== e);) r = r.nextSibling;
	return i;
}
function Dn(e, t) {
	let n = 0, r = e, i = [];
	for (; r && r !== t;) {
		let e = r.tagName.toLowerCase(), t = En(r, e);
		if (t === void 0) return;
		i.push({
			name: kn(e, t),
			penalty: NaN,
			level: n
		}), r = r.parentElement, n++;
	}
	if (Mn(i, t)) return i;
}
function On(e, t) {
	return e === "html" ? "html" : `${e}:nth-child(${t})`;
}
function kn(e, t) {
	return e === "html" ? "html" : `${e}:nth-of-type(${t})`;
}
function* An(e, t = []) {
	if (e.length > 0) for (let n of e[0]) yield* An(e.slice(1, e.length), t.concat(n));
	else yield t;
}
function jn(e, t) {
	return e.nodeType === Node.DOCUMENT_NODE ? e : e === t.root ? e.ownerDocument : e;
}
function Mn(e, t) {
	let n = Cn(e);
	switch (t.querySelectorAll(n).length) {
		case 0: throw Error(`Can't select any node with this selector: ${n}`);
		case 1: return !0;
		default: return !1;
	}
}
function* Nn(e, t, n, r, i) {
	if (e.length > 2 && e.length > n.optimizedMinLength) for (let a = 1; a < e.length - 1; a++) {
		if ((/* @__PURE__ */ new Date()).getTime() - i.getTime() > n.timeoutMs) return;
		let o = [...e];
		o.splice(a, 1), Mn(o, r) && r.querySelector(Cn(o)) === t && (yield o, yield* Nn(o, t, n, r, i));
	}
}
// ../../../../../.local/share/pnpm/store/v11/links/@/dom-accessibility-api/0.6.3/939b8cb1c72add2493e9017fdfa095253404db9c2f38dbbcfd4032c21ba2fdbe/node_modules/dom-accessibility-api/dist/polyfills/array.from.mjs
var Pn = Object.prototype.toString;
function Fn(e) {
	return typeof e == "function" || Pn.call(e) === "[object Function]";
}
function In(e) {
	var t = Number(e);
	return isNaN(t) ? 0 : t === 0 || !isFinite(t) ? t : (t > 0 ? 1 : -1) * Math.floor(Math.abs(t));
}
var Ln = 2 ** 53 - 1;
function Rn(e) {
	var t = In(e);
	return Math.min(Math.max(t, 0), Ln);
}
function zn(e, t) {
	var n = Array, r = Object(e);
	if (e == null) throw TypeError("Array.from requires an array-like object - not null or undefined");
	if (t !== void 0 && !Fn(t)) throw TypeError("Array.from: when provided, the second argument must be a function");
	for (var i = Rn(r.length), a = Fn(n) ? Object(new n(i)) : Array(i), o = 0, s; o < i;) s = r[o], t ? a[o] = t(s, o) : a[o] = s, o += 1;
	return a.length = i, a;
}
// ../../../../../.local/share/pnpm/store/v11/links/@/dom-accessibility-api/0.6.3/939b8cb1c72add2493e9017fdfa095253404db9c2f38dbbcfd4032c21ba2fdbe/node_modules/dom-accessibility-api/dist/polyfills/SetLike.mjs
function Bn(e) {
	"@babel/helpers - typeof";
	return Bn = typeof Symbol == "function" && typeof Symbol.iterator == "symbol" ? function(e) {
		return typeof e;
	} : function(e) {
		return e && typeof Symbol == "function" && e.constructor === Symbol && e !== Symbol.prototype ? "symbol" : typeof e;
	}, Bn(e);
}
function Vn(e, t) {
	if (!(e instanceof t)) throw TypeError("Cannot call a class as a function");
}
function Hn(e, t) {
	for (var n = 0; n < t.length; n++) {
		var r = t[n];
		r.enumerable = r.enumerable || !1, r.configurable = !0, "value" in r && (r.writable = !0), Object.defineProperty(e, Gn(r.key), r);
	}
}
function Un(e, t, n) {
	return t && Hn(e.prototype, t), n && Hn(e, n), Object.defineProperty(e, "prototype", { writable: !1 }), e;
}
function Wn(e, t, n) {
	return t = Gn(t), t in e ? Object.defineProperty(e, t, {
		value: n,
		enumerable: !0,
		configurable: !0,
		writable: !0
	}) : e[t] = n, e;
}
function Gn(e) {
	var t = Kn(e, "string");
	return Bn(t) === "symbol" ? t : String(t);
}
function Kn(e, t) {
	if (Bn(e) !== "object" || e === null) return e;
	var n = e[Symbol.toPrimitive];
	if (n !== void 0) {
		var r = n.call(e, t || "default");
		if (Bn(r) !== "object") return r;
		throw TypeError("@@toPrimitive must return a primitive value.");
	}
	return (t === "string" ? String : Number)(e);
}
var qn = typeof Set > "u" ? Set : /* @__PURE__ */ function() {
	function e() {
		var t = arguments.length > 0 && arguments[0] !== void 0 ? arguments[0] : [];
		Vn(this, e), Wn(this, "items", void 0), this.items = t;
	}
	return Un(e, [
		{
			key: "add",
			value: function(e) {
				return this.has(e) === !1 && this.items.push(e), this;
			}
		},
		{
			key: "clear",
			value: function() {
				this.items = [];
			}
		},
		{
			key: "delete",
			value: function(e) {
				var t = this.items.length;
				return this.items = this.items.filter(function(t) {
					return t !== e;
				}), t !== this.items.length;
			}
		},
		{
			key: "forEach",
			value: function(e) {
				var t = this;
				this.items.forEach(function(n) {
					e(n, n, t);
				});
			}
		},
		{
			key: "has",
			value: function(e) {
				return this.items.indexOf(e) !== -1;
			}
		},
		{
			key: "size",
			get: function() {
				return this.items.length;
			}
		}
	]), e;
}();
// ../../../../../.local/share/pnpm/store/v11/links/@/dom-accessibility-api/0.6.3/939b8cb1c72add2493e9017fdfa095253404db9c2f38dbbcfd4032c21ba2fdbe/node_modules/dom-accessibility-api/dist/getRole.mjs
function Q(e) {
	return e.localName ?? e.tagName.toLowerCase();
}
var Jn = {
	article: "article",
	aside: "complementary",
	button: "button",
	datalist: "listbox",
	dd: "definition",
	details: "group",
	dialog: "dialog",
	dt: "term",
	fieldset: "group",
	figure: "figure",
	form: "form",
	footer: "contentinfo",
	h1: "heading",
	h2: "heading",
	h3: "heading",
	h4: "heading",
	h5: "heading",
	h6: "heading",
	header: "banner",
	hr: "separator",
	html: "document",
	legend: "legend",
	li: "listitem",
	math: "math",
	main: "main",
	menu: "list",
	nav: "navigation",
	ol: "list",
	optgroup: "group",
	option: "option",
	output: "status",
	progress: "progressbar",
	section: "region",
	summary: "button",
	table: "table",
	tbody: "rowgroup",
	textarea: "textbox",
	tfoot: "rowgroup",
	td: "cell",
	th: "columnheader",
	thead: "rowgroup",
	tr: "row",
	ul: "list"
}, Yn = {
	caption: /* @__PURE__ */ new Set(["aria-label", "aria-labelledby"]),
	code: /* @__PURE__ */ new Set(["aria-label", "aria-labelledby"]),
	deletion: /* @__PURE__ */ new Set(["aria-label", "aria-labelledby"]),
	emphasis: /* @__PURE__ */ new Set(["aria-label", "aria-labelledby"]),
	generic: /* @__PURE__ */ new Set([
		"aria-label",
		"aria-labelledby",
		"aria-roledescription"
	]),
	insertion: /* @__PURE__ */ new Set(["aria-label", "aria-labelledby"]),
	none: /* @__PURE__ */ new Set(["aria-label", "aria-labelledby"]),
	paragraph: /* @__PURE__ */ new Set(["aria-label", "aria-labelledby"]),
	presentation: /* @__PURE__ */ new Set(["aria-label", "aria-labelledby"]),
	strong: /* @__PURE__ */ new Set(["aria-label", "aria-labelledby"]),
	subscript: /* @__PURE__ */ new Set(["aria-label", "aria-labelledby"]),
	superscript: /* @__PURE__ */ new Set(["aria-label", "aria-labelledby"])
};
function Xn(e, t) {
	return [
		"aria-atomic",
		"aria-busy",
		"aria-controls",
		"aria-current",
		"aria-description",
		"aria-describedby",
		"aria-details",
		"aria-dropeffect",
		"aria-flowto",
		"aria-grabbed",
		"aria-hidden",
		"aria-keyshortcuts",
		"aria-label",
		"aria-labelledby",
		"aria-live",
		"aria-owns",
		"aria-relevant",
		"aria-roledescription"
	].some(function(n) {
		var r;
		return e.hasAttribute(n) && !((r = Yn[t]) != null && r.has(n));
	});
}
function Zn(e, t) {
	return Xn(e, t);
}
function Qn(e) {
	var t = er(e);
	if (t === null || tr.indexOf(t) !== -1) {
		var n = $n(e);
		if (tr.indexOf(t || "") === -1 || Zn(e, n || "")) return n;
	}
	return t;
}
function $n(e) {
	var t = Jn[Q(e)];
	if (t !== void 0) return t;
	switch (Q(e)) {
		case "a":
		case "area":
		case "link":
			if (e.hasAttribute("href")) return "link";
			break;
		case "img": return e.getAttribute("alt") === "" && !Zn(e, "img") ? "presentation" : "img";
		case "input":
			var n = e.type;
			switch (n) {
				case "button":
				case "image":
				case "reset":
				case "submit": return "button";
				case "checkbox":
				case "radio": return n;
				case "range": return "slider";
				case "email":
				case "tel":
				case "text":
				case "url": return e.hasAttribute("list") ? "combobox" : "textbox";
				case "search": return e.hasAttribute("list") ? "combobox" : "searchbox";
				case "number": return "spinbutton";
				default: return null;
			}
		case "select": return e.hasAttribute("multiple") || e.size > 1 ? "listbox" : "combobox";
	}
	return null;
}
function er(e) {
	var t = e.getAttribute("role");
	if (t !== null) {
		var n = t.trim().split(" ")[0];
		if (n.length > 0) return n;
	}
	return null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@/dom-accessibility-api/0.6.3/939b8cb1c72add2493e9017fdfa095253404db9c2f38dbbcfd4032c21ba2fdbe/node_modules/dom-accessibility-api/dist/util.mjs
var tr = ["presentation", "none"];
function $(e) {
	return e !== null && e.nodeType === e.ELEMENT_NODE;
}
function nr(e) {
	return $(e) && Q(e) === "caption";
}
function rr(e) {
	return $(e) && Q(e) === "input";
}
function ir(e) {
	return $(e) && Q(e) === "optgroup";
}
function ar(e) {
	return $(e) && Q(e) === "select";
}
function or(e) {
	return $(e) && Q(e) === "table";
}
function sr(e) {
	return $(e) && Q(e) === "textarea";
}
function cr(e) {
	var t = (e.ownerDocument === null ? e : e.ownerDocument).defaultView;
	if (t === null) throw TypeError("no window available");
	return t;
}
function lr(e) {
	return $(e) && Q(e) === "fieldset";
}
function ur(e) {
	return $(e) && Q(e) === "legend";
}
function dr(e) {
	return $(e) && Q(e) === "slot";
}
function fr(e) {
	return $(e) && e.ownerSVGElement !== void 0;
}
function pr(e) {
	return $(e) && Q(e) === "svg";
}
function mr(e) {
	return fr(e) && Q(e) === "title";
}
function hr(e, t) {
	if ($(e) && e.hasAttribute(t)) {
		var n = e.getAttribute(t).split(" "), r = e.getRootNode ? e.getRootNode() : e.ownerDocument;
		return n.map(function(e) {
			return r.getElementById(e);
		}).filter(function(e) {
			return e !== null;
		});
	}
	return [];
}
function gr(e, t) {
	return $(e) ? t.indexOf(Qn(e)) !== -1 : !1;
}
// ../../../../../.local/share/pnpm/store/v11/links/@/dom-accessibility-api/0.6.3/939b8cb1c72add2493e9017fdfa095253404db9c2f38dbbcfd4032c21ba2fdbe/node_modules/dom-accessibility-api/dist/accessible-name-and-description.mjs
function _r(e) {
	return e.trim().replace(/\s\s+/g, " ");
}
function vr(e, t) {
	if (!$(e)) return !1;
	if (e.hasAttribute("hidden") || e.getAttribute("aria-hidden") === "true") return !0;
	var n = t(e);
	return n.getPropertyValue("display") === "none" || n.getPropertyValue("visibility") === "hidden";
}
function yr(e) {
	return gr(e, [
		"button",
		"combobox",
		"listbox",
		"textbox"
	]) || br(e, "range");
}
function br(e, t) {
	if (!$(e)) return !1;
	switch (t) {
		case "range": return gr(e, [
			"meter",
			"progressbar",
			"scrollbar",
			"slider",
			"spinbutton"
		]);
		default: throw TypeError(`No knowledge about abstract role '${t}'. This is likely a bug :(`);
	}
}
function xr(e, t) {
	var n = zn(e.querySelectorAll(t));
	return hr(e, "aria-owns").forEach(function(e) {
		n.push.apply(n, zn(e.querySelectorAll(t)));
	}), n;
}
function Sr(e) {
	return ar(e) ? e.selectedOptions || xr(e, "[selected]") : xr(e, "[aria-selected=\"true\"]");
}
function Cr(e) {
	return gr(e, tr);
}
function wr(e) {
	return nr(e);
}
function Tr(e) {
	return gr(e, [
		"button",
		"cell",
		"checkbox",
		"columnheader",
		"gridcell",
		"heading",
		"label",
		"legend",
		"link",
		"menuitem",
		"menuitemcheckbox",
		"menuitemradio",
		"option",
		"radio",
		"row",
		"rowheader",
		"switch",
		"tab",
		"tooltip",
		"treeitem"
	]);
}
function Er(e) {
	return !1;
}
function Dr(e) {
	return rr(e) || sr(e) ? e.value : e.textContent || "";
}
function Or(e) {
	var t = e.getPropertyValue("content");
	return /^["'].*["']$/.test(t) ? t.slice(1, -1) : "";
}
function kr(e) {
	var t = Q(e);
	return t === "button" || t === "input" && e.getAttribute("type") !== "hidden" || t === "meter" || t === "output" || t === "progress" || t === "select" || t === "textarea";
}
function Ar(e) {
	if (kr(e)) return e;
	var t = null;
	return e.childNodes.forEach(function(e) {
		if (t === null && $(e)) {
			var n = Ar(e);
			n !== null && (t = n);
		}
	}), t;
}
function jr(e) {
	if (e.control !== void 0) return e.control;
	var t = e.getAttribute("for");
	return t === null ? Ar(e) : e.ownerDocument.getElementById(t);
}
function Mr(e) {
	var t = e.labels;
	if (t === null) return t;
	if (t !== void 0) return zn(t);
	if (!kr(e)) return null;
	var n = e.ownerDocument;
	return zn(n.querySelectorAll("label")).filter(function(t) {
		return jr(t) === e;
	});
}
function Nr(e) {
	var t = e.assignedNodes();
	return t.length === 0 ? zn(e.childNodes) : t;
}
function Pr(e) {
	var t = arguments.length > 1 && arguments[1] !== void 0 ? arguments[1] : {}, n = new qn(), r = cr(e), i = t.compute, a = i === void 0 ? "name" : i, o = t.computedStyleSupportsPseudoElements, s = o === void 0 ? t.getComputedStyle !== void 0 : o, c = t.getComputedStyle, l = c === void 0 ? r.getComputedStyle.bind(r) : c, u = t.hidden, d = u !== void 0 && u;
	function f(e, t) {
		var n = "";
		if ($(e) && s && (n = `${Or(l(e, "::before"))} ${n}`), (dr(e) ? Nr(e) : zn(e.childNodes).concat(hr(e, "aria-owns"))).forEach(function(e) {
			var r = g(e, {
				isEmbeddedInLabel: t.isEmbeddedInLabel,
				isReferenced: !1,
				recursion: !0
			}), i = ($(e) ? l(e).getPropertyValue("display") : "inline") === "inline" ? "" : " ";
			n += `${i}${r}${i}`;
		}), $(e) && s) {
			var r = Or(l(e, "::after"));
			n = `${n} ${r}`;
		}
		return n.trim();
	}
	function p(e, t) {
		var r = e.getAttributeNode(t);
		return r !== null && !n.has(r) && r.value.trim() !== "" ? (n.add(r), r.value) : null;
	}
	function m(e) {
		return $(e) ? p(e, "title") : null;
	}
	function h(e) {
		if (!$(e)) return null;
		if (lr(e)) {
			n.add(e);
			for (var t = zn(e.childNodes), r = 0; r < t.length; r += 1) {
				var i = t[r];
				if (ur(i)) return g(i, {
					isEmbeddedInLabel: !1,
					isReferenced: !1,
					recursion: !1
				});
			}
		} else if (or(e)) {
			n.add(e);
			for (var a = zn(e.childNodes), o = 0; o < a.length; o += 1) {
				var s = a[o];
				if (nr(s)) return g(s, {
					isEmbeddedInLabel: !1,
					isReferenced: !1,
					recursion: !1
				});
			}
		} else if (pr(e)) {
			n.add(e);
			for (var c = zn(e.childNodes), l = 0; l < c.length; l += 1) {
				var u = c[l];
				if (mr(u)) return u.textContent;
			}
			return null;
		} else if (Q(e) === "img" || Q(e) === "area") {
			var d = p(e, "alt");
			if (d !== null) return d;
		} else if (ir(e)) {
			var m = p(e, "label");
			if (m !== null) return m;
		}
		if (rr(e) && (e.type === "button" || e.type === "submit" || e.type === "reset")) {
			var h = p(e, "value");
			if (h !== null) return h;
			if (e.type === "submit") return "Submit";
			if (e.type === "reset") return "Reset";
		}
		var _ = Mr(e);
		if (_ !== null && _.length !== 0) return n.add(e), zn(_).map(function(e) {
			return g(e, {
				isEmbeddedInLabel: !0,
				isReferenced: !1,
				recursion: !0
			});
		}).filter(function(e) {
			return e.length > 0;
		}).join(" ");
		if (rr(e) && e.type === "image") {
			var v = p(e, "alt");
			if (v !== null) return v;
			var y = p(e, "title");
			return y === null ? "Submit Query" : y;
		}
		if (gr(e, ["button"])) {
			var b = f(e, {
				isEmbeddedInLabel: !1,
				isReferenced: !1
			});
			if (b !== "") return b;
		}
		return null;
	}
	function g(e, t) {
		if (n.has(e)) return "";
		if (!d && vr(e, l) && !t.isReferenced) return n.add(e), "";
		var r = $(e) ? e.getAttributeNode("aria-labelledby") : null, i = r !== null && !n.has(r) ? hr(e, "aria-labelledby") : [];
		if (a === "name" && !t.isReferenced && i.length > 0) return n.add(r), i.map(function(e) {
			return g(e, {
				isEmbeddedInLabel: t.isEmbeddedInLabel,
				isReferenced: !0,
				recursion: !1
			});
		}).join(" ");
		var o = t.recursion && yr(e) && a === "name";
		if (!o) {
			var s = ($(e) && e.getAttribute("aria-label") || "").trim();
			if (s !== "" && a === "name") return n.add(e), s;
			if (!Cr(e)) {
				var c = h(e);
				if (c !== null) return n.add(e), c;
			}
		}
		if (gr(e, ["menu"])) return n.add(e), "";
		if (o || t.isEmbeddedInLabel || t.isReferenced) {
			if (gr(e, ["combobox", "listbox"])) {
				n.add(e);
				var u = Sr(e);
				return u.length === 0 ? rr(e) ? e.value : "" : zn(u).map(function(e) {
					return g(e, {
						isEmbeddedInLabel: t.isEmbeddedInLabel,
						isReferenced: !1,
						recursion: !0
					});
				}).join(" ");
			}
			if (br(e, "range")) return n.add(e), e.hasAttribute("aria-valuetext") ? e.getAttribute("aria-valuetext") : e.hasAttribute("aria-valuenow") ? e.getAttribute("aria-valuenow") : e.getAttribute("value") || "";
			if (gr(e, ["textbox"])) return n.add(e), Dr(e);
		}
		if (Tr(e) || $(e) && t.isReferenced || wr(e) || Er(e)) {
			var p = f(e, {
				isEmbeddedInLabel: t.isEmbeddedInLabel,
				isReferenced: !1
			});
			if (p !== "") return n.add(e), p;
		}
		if (e.nodeType === e.TEXT_NODE) return n.add(e), e.textContent || "";
		if (t.recursion) return n.add(e), f(e, {
			isEmbeddedInLabel: t.isEmbeddedInLabel,
			isReferenced: !1
		});
		var _ = m(e);
		return _ === null ? (n.add(e), "") : (n.add(e), _);
	}
	return _r(g(e, {
		isEmbeddedInLabel: !1,
		isReferenced: a === "description",
		recursion: !1
	}));
}
// ../../../../../.local/share/pnpm/store/v11/links/@/dom-accessibility-api/0.6.3/939b8cb1c72add2493e9017fdfa095253404db9c2f38dbbcfd4032c21ba2fdbe/node_modules/dom-accessibility-api/dist/accessible-name.mjs
function Fr(e) {
	return gr(e, [
		"caption",
		"code",
		"deletion",
		"emphasis",
		"generic",
		"insertion",
		"none",
		"paragraph",
		"presentation",
		"strong",
		"subscript",
		"superscript"
	]);
}
function Ir(e) {
	var t = arguments.length > 1 && arguments[1] !== void 0 ? arguments[1] : {};
	return Fr(e) ? "" : Pr(e, t);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/anchoring/dom-anchor.js
var Lr = ":scope", Rr = "data-comment-anchor", zr = /* @__PURE__ */ new Set([Rr, "data-testid"]), Br = /* @__PURE__ */ new Set([
	"role",
	"aria-label",
	"name"
]), Vr = /^data-(?:react-grab|review|comment|show-rejected)/;
function Hr(e, t) {
	return e.startsWith("data-") && t === "" && !Vr.test(e);
}
var Ur = /* @__PURE__ */ new Set([
	"generic",
	"presentation",
	"none"
]), Wr = [
	"h1",
	"h2",
	"h3",
	"h4",
	"h5",
	"h6",
	"[role=\"heading\"]",
	"figcaption",
	"legend"
], Gr = Wr.join(","), Kr = "figcaption,legend", qr = "section,article,figure,li", Jr = [
	/^(?::r[0-9a-z]+:|«r[0-9a-z]+»|_r_[0-9a-z]+_)/i,
	/^r[0-9a-v]{1,5}(?:-|$)/,
	/^(?:radix|headlessui|react-aria)[-:]/,
	/^mui-\d/
];
function Yr(e) {
	return Jr.some((t) => t.test(e));
}
function Xr(e, t) {
	if (e === t) return Lr;
	let n = e.getAttribute(Rr);
	if (n) {
		let e = `[${Rr}="${CSS.escape(n)}"]`;
		if (mi(t, e).length === 1) return e;
	}
	return yn(e, {
		root: t,
		idName: (e) => !Yr(e),
		className: () => !1,
		attr: (e, t) => zr.has(e) || Hr(e, t) || Br.has(e) && hn(e, t)
	});
}
function Zr(e) {
	return (e ?? "").replace(/\s+/g, " ").trim();
}
function Qr(e) {
	return e !== "" && e.length <= 200;
}
function $r(e) {
	return e.length === 1 ? e[0] ?? null : null;
}
function ei(e) {
	let t = Wr.find((t) => e.matches(t)), n = Zr(e.textContent);
	return t && Qr(n) ? {
		selector: t,
		text: n
	} : null;
}
function ti(e, t) {
	for (let n = e; n && n !== t; n = n.parentElement) {
		for (let e = n.previousElementSibling; e; e = e.previousElementSibling) {
			let t = e.firstElementChild, n = e.matches(Gr) ? e : !e.matches(qr) && t?.matches(Gr) ? t : null, r = n && ei(n);
			if (r) return r;
		}
		let e = n.parentElement ? [...n.parentElement.children].find((e) => e !== n && e.matches(Kr)) : void 0, t = e && ei(e);
		if (t) return t;
	}
	return null;
}
function ni(e, t) {
	for (let n = e.parentElement; n && n !== t; n = n.parentElement) {
		let e = n.getAttribute("id");
		if (!e || Yr(e)) continue;
		let r = `#${CSS.escape(e)}`;
		if (mi(t, r).length === 1) return r;
	}
	return null;
}
function ri(e, t, n) {
	return [e, ...mi(e, t)].filter((e) => e.tagName.toLowerCase() === t && Zr(e.textContent) === n);
}
function ii(e, t) {
	switch (t.kind) {
		case "css": return hi(e, t.selector);
		case "role": return $r(mi(e, t.tag).filter((e) => Qn(e) === t.role && Ir(e) === t.name));
		case "text": {
			let n = t.scope ? hi(e, t.scope) : e;
			if (!n) return null;
			let { heading: r } = t;
			if (!r) return $r(ri(n, t.tag, t.text));
			for (let e = $r(mi(n, r.selector).filter((e) => Zr(e.textContent) === r.text)); e && n.contains(e); e = e.parentElement) {
				let n = ri(e, t.tag, t.text);
				if (n.length > 0) return $r(n);
			}
			return null;
		}
		case "markdown": {
			let n = ai(e);
			return n ? ln(n, t)?.element ?? null : null;
		}
	}
}
function ai(e) {
	return e.matches("[data-annotated-markdown]") ? e : e.querySelector(Jt);
}
function oi(e, t, n) {
	if (n?.frames && e.ownerDocument !== t.ownerDocument) {
		let n = pn(e, t)?.at(-1);
		if (!n) return [];
		t = n.body;
	}
	if (e === t || !t.contains(e)) return [];
	let r = rn(e);
	if (r) return [an(r.block, r.root)];
	let i = e.tagName.toLowerCase(), a = [], o = Xr(e, t);
	o.length <= 1024 && a.push({
		kind: "css",
		selector: o
	});
	let s = Qn(e), c = Ir(e);
	s && !Ur.has(s) && Qr(c) && a.push({
		kind: "role",
		tag: i,
		role: s,
		name: c
	});
	let l = Zr(e.textContent);
	if (Qr(l)) {
		let n = ti(e, t);
		n && a.push({
			kind: "text",
			tag: i,
			text: l,
			heading: n
		});
		let r = ni(e, t);
		r && a.push({
			kind: "text",
			tag: i,
			text: l,
			scope: r
		}), a.push({
			kind: "text",
			tag: i,
			text: l
		});
	}
	return a.filter((n) => ii(t, n) === e);
}
function si(e, t) {
	return t.flatMap((t) => {
		let n = ii(e, t);
		return n ? [{
			by: t,
			element: n
		}] : [];
	});
}
function ci(e) {
	if (e.length === 0) throw Error("an element anchor needs at least one locator");
	return `e:${JSON.stringify(e)}`;
}
function li(e) {
	return e.startsWith("e:");
}
function ui(e) {
	if (!li(e)) throw Error(`expected an "e:" element anchor, got ${JSON.stringify(e.slice(0, 40))}`);
	let t;
	try {
		t = JSON.parse(e.slice(2));
	} catch (e) {
		throw Error(`element anchor is not valid JSON: ${e instanceof Error ? e.message : String(e)}`);
	}
	if (!Array.isArray(t) || t.length === 0 || t.some((e) => typeof e != "object" || !e || typeof e.kind != "string")) throw Error("element anchor is not a non-empty list of locators");
	return t;
}
function di(e, t) {
	return fi(e, ui(t));
}
function fi(e, t) {
	return pi(si(e, t));
}
function pi(e) {
	let t = e[0];
	if (!t) return null;
	let n = /* @__PURE__ */ new Map();
	for (let { element: t } of e) n.set(t, (n.get(t) ?? 0) + 1);
	let r = e.reduce((e, t) => (n.get(t.element) ?? 0) > (n.get(e.element) ?? 0) ? t : e, t);
	return {
		element: r.element,
		matchedBy: r.by,
		conflict: n.size > 1
	};
}
function mi(e, t) {
	try {
		return [...e.querySelectorAll(t)];
	} catch {
		return [];
	}
}
function hi(e, t) {
	return $r(mi(e, t));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/anchoring/drift.js
var gi = {
	moved: "Moved",
	ambiguous: "Ambiguous",
	outdated: "Outdated",
	orphaned: "Orphaned"
};
function _i(e) {
	return e.state === "matched" ? null : e.state;
}
function vi(e) {
	return e ? e.conflict ? "moved" : null : "orphaned";
}
var yi = "Its element was found somewhere other than where it was written; check it before relying on it.", bi = {
	lines: {
		outdated: "The lines this was written on have changed or been removed.",
		ambiguous: "The lines this was written on appear more than once in the file."
	},
	element: {
		orphaned: "The element this was written on is no longer in the document.",
		moved: yi
	},
	text: {
		orphaned: "The words this was written on are no longer in the document.",
		moved: yi,
		ambiguous: "The words this was written on appear more than once where it was written."
	}
};
function xi(e, t) {
	let n = bi[t][e];
	if (!n) throw Error(`an anchor on ${t} cannot be ${e}`);
	return n;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/anchoring/patch-anchor.js
var Si = 3, Ci = (e) => e.replaceAll("\r\n", "\n").split("\n");
function wi(e, t, n) {
	let r = Ci(e);
	if (t < 1 || n < t || n > r.length) throw Error("Source selection is outside the file");
	return {
		version: 1,
		startLine: t,
		endLine: n,
		before: r.slice(Math.max(0, t - 1 - Si), t - 1),
		lines: r.slice(t - 1, n),
		after: r.slice(n, n + Si)
	};
}
var Ti = (e) => Array.isArray(e) && e.every((e) => typeof e == "string");
function Ei(e) {
	let t = e;
	if (!(typeof t == "object" && t && typeof t.version == "number" && typeof t.startLine == "number" && typeof t.endLine == "number" && Ti(t.before) && Ti(t.lines) && Ti(t.after))) throw Error("patch anchor is not a patch: expected {version, startLine, endLine, before, lines, after}");
}
function Di(e) {
	return e.startsWith("r:");
}
function Oi(e) {
	return `r:${JSON.stringify(e)}`;
}
function ki(e) {
	if (!Di(e)) throw Error(`expected an "r:" patch anchor, got ${JSON.stringify(e.slice(0, 40))}`);
	let t;
	try {
		t = JSON.parse(e.slice(2));
	} catch (e) {
		throw Error(`patch anchor is not valid JSON: ${e instanceof Error ? e.message : String(e)}`);
	}
	return Ei(t), t;
}
function Ai(e) {
	return e.startLine === e.endLine ? `Line ${e.startLine}` : `Lines ${e.startLine}–${e.endLine}`;
}
function ji(e, t) {
	if (!(t.version === 1 && t.lines.length > 0 && t.startLine >= 1 && t.endLine - t.startLine + 1 === t.lines.length && t.before.length <= Si && t.after.length <= Si)) return { state: "outdated" };
	let n = Ci(e), r = [
		...t.before,
		...t.lines,
		...t.after
	], i = (e) => e >= 0 && e + r.length <= n.length && r.every((t, r) => n[e + r] === t), a = (e) => {
		let n = e + t.before.length + 1;
		return {
			state: "matched",
			startLine: n,
			endLine: n + t.lines.length - 1
		};
	}, o = t.startLine - 1 - t.before.length;
	if (i(o)) return a(o);
	let s = -1;
	for (let e = 0; e + r.length <= n.length; e++) if (i(e)) {
		if (s >= 0) return { state: "ambiguous" };
		s = e;
	}
	return s >= 0 ? a(s) : { state: "outdated" };
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/ElementOutline.js
function Mi({ element: e, root: t }) {
	let n = e.getBoundingClientRect(), r = t.getBoundingClientRect();
	return /* @__PURE__ */ (0, Y.jsx)("div", {
		"data-element-outline": "",
		className: "pointer-events-none absolute z-30 border-2 border-primary",
		style: {
			left: n.left - r.left,
			top: n.top - r.top,
			width: n.width,
			height: n.height
		}
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/element-picker.js
var Ni = 80;
function Pi(e) {
	return (e.getAttribute("aria-label") || e.textContent?.trim() || e.localName).slice(0, Ni);
}
function Fi({ root: e, onPick: t, accepts: n }) {
	let [r, i] = (0, J.useState)(!1), [o, s] = (0, J.useState)(null), c = () => {
		i(!1), s(null);
	};
	a(r, c);
	let l = (e) => e instanceof Element && (n?.(e) ?? !0);
	return {
		picking: r,
		setPicking: (e) => e ? i(!0) : c(),
		rootProps: {
			onPointerOver: (e) => {
				r && l(e.target) && s(e.target);
			},
			onClickCapture: (n) => {
				r && e.current && l(n.target) && (n.preventDefault(), n.stopPropagation(), t(n.target), c());
			}
		},
		outline: r && o && e.current ? (0, J.createElement)(Mi, {
			element: o,
			root: e.current
		}) : null
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/comment-types.js
var Ii = "__document__", Li = [
	{
		value: "open",
		label: "Open",
		tone: "info",
		unresolved: !0,
		stage: "active"
	},
	{
		value: "in_progress",
		label: "In progress",
		tone: "warning",
		unresolved: !0,
		stage: "active"
	},
	{
		value: "resolved",
		label: "Resolved",
		tone: "success",
		stage: "resolved"
	},
	{
		value: "closed",
		label: "Closed",
		tone: "neutral",
		stage: "closed"
	}
], Ri = [
	"open",
	"in_progress",
	"done"
];
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/comment-utils.js
function zi(e) {
	let t = e?.name?.trim() || "Unknown";
	return e?.kind === "agent" && Re(t) ? Fe(t) : t;
}
function Bi(e) {
	switch (e) {
		case "success": return "success";
		case "danger": return "danger";
		case "warning": return "warning";
		case "info": return "info";
		default: return "neutral";
	}
}
function Vi(e, t) {
	if (t != null) return e.statuses.find((e) => e.value === t);
}
function Hi(e, t) {
	if (t != null) return e.options.find((e) => e.value === t);
}
function Ui(e) {
	return e.filter((e) => !e.parentId);
}
function Wi(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) {
		if (!n.parentId) continue;
		let e = t.get(n.parentId) ?? [];
		e.push(n), t.set(n.parentId, e);
	}
	return t;
}
function Gi(e, t) {
	let n = e.filter((e) => !e.parentId && (e.anchor ?? "__document__") === t), r = new Set(n.map((e) => String(e.id))), i = [];
	for (let t = !0; t;) {
		t = !1;
		for (let n of e) n.parentId && !r.has(String(n.id)) && r.has(String(n.parentId)) && (r.add(String(n.id)), i.push(n), t = !0);
	}
	return [...n, ...i];
}
function Ki(e) {
	return [...e].sort((e, t) => e.createdAt === t.createdAt ? String(e.id).localeCompare(String(t.id)) : e.createdAt.localeCompare(t.createdAt));
}
function qi(e) {
	let t = {};
	for (let n of e) {
		let e = n.anchor ?? "__document__";
		t[e] = (t[e] ?? 0) + 1;
	}
	return t;
}
function Ji(e) {
	let t = {};
	for (let n of e) {
		let e = n.anchor ?? "__document__";
		(t[e] ??= []).push(n);
	}
	let n = {};
	for (let [e, r] of Object.entries(t)) {
		let t = [...new Set(r.map((e) => e.author?.name).filter((e) => !!e))], i = r.reduce((e, t) => (e.updatedAt ?? e.createdAt) > (t.updatedAt ?? t.createdAt) ? e : t);
		n[e] = {
			count: r.length,
			authors: t,
			...i.status == null ? {} : { latestStatus: i.status }
		};
	}
	return n;
}
function Yi(e, t = Ri) {
	let n = t.indexOf(e);
	return n === -1 ? t[0] ?? e : t[(n + 1) % t.length] ?? e;
}
function Xi(e, t = 80) {
	let n = e.replace(/[#*_`~>[\]()!]/g, "").trim();
	return n.length > t ? `${n.slice(0, t)}…` : n;
}
function Zi(e, t) {
	let n = e.toLowerCase();
	return t.filter((e) => n.includes(`@${e.name.toLowerCase()}`)).map((e) => ({
		id: e.id,
		name: e.name,
		kind: e.kind
	}));
}
function Qi(e, t, n) {
	let r = {};
	if (n.onUpdateStatus && (r.onUpdateStatus = n.onUpdateStatus), n.onClose && (r.onClose = n.onClose), n.onAcknowledge && (r.onAcknowledge = n.onAcknowledge), n.onAssign && (r.onAssign = n.onAssign), n.onDelete && (r.onDelete = n.onDelete), n.onEdit && (r.onEdit = n.onEdit), n.onEditReply && (r.onEditReply = n.onEditReply), n.onDeleteReply && (r.onDeleteReply = n.onDeleteReply), n.onCreateTodo && (r.onCreateTodo = n.onCreateTodo), n.onChecklistToggle) {
		let i = n.onChecklistToggle;
		r.onChecklistToggle = (n, r) => {
			let a = e.find((e) => e.id === n)?.checklist?.[r];
			a && i(n, r, Yi(a.status, t.checklistStatusCycle));
		};
	}
	if (n.onReply) {
		let e = n.onReply, i = n.onMention;
		r.onReply = async (n, r) => {
			let a = Zi(r, t.mentionables ?? []);
			await e({
				parentId: n.id,
				body: r,
				anchor: n.anchor ?? null,
				...a.length > 0 ? { mentions: a } : {}
			});
			for (let e of a) i?.(e, { body: r });
		};
	}
	return r;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/lib/comment-stage.js
function $i(e, t) {
	if (t == null) return "active";
	let n = Vi(e, t);
	if (n) return n.stage ? n.stage : n.unresolved ? "active" : n.value.toLowerCase() === "closed" || n.label.toLowerCase() === "closed" ? "closed" : "resolved";
}
function ea(e, t) {
	return e.statuses.find((n) => $i(e, n.value) === t);
}
function ta(e, t, n) {
	let r = new Set(Ui(e).filter((e) => $i(t, e.status) === n).map((e) => String(e.id)));
	return e.filter((e) => r.has(String(e.parentId ?? e.id)));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/comment-vocabulary.js
function na(e) {
	return `/?vocabulary=${encodeURIComponent(`${e.catalog}:${e.id}`)}`;
}
function ra(e, t) {
	let n = t.toLowerCase().replace(/^lines(?=\/|$)/, "line");
	return n.includes("/") ? e.filter((e) => `${e.id} ${e.label}`.toLowerCase().includes(n)).map((e) => ({
		label: e.label,
		item: e
	})) : [...new Set(e.map((e) => e.type))].filter((e) => e.includes(n)).map((e) => ({
		label: e,
		query: `${e}/`
	}));
}
function ia(e, t) {
	let n = /* @__PURE__ */ new Map(), r = e.replace(/```[\s\S]*?(?:```|$)|`[^`\n]*`/g, "");
	for (let e of r.matchAll(/\[[^\]\n]*\]\((\/\?vocabulary=[^)\s]+)\)/g)) {
		let r = e[1], i = t.find((e) => na(e) === r);
		if (!i) throw Error(`Unknown vocabulary reference: ${r}`);
		n.set(`${i.catalog}:${i.id}`, i);
	}
	return [...n.values()];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/VocabularyChip.js
function aa({ item: e, vocabulary: t }) {
	return /* @__PURE__ */ (0, Y.jsx)(v, {
		placement: "top",
		trigger: /* @__PURE__ */ (0, Y.jsxs)("span", {
			tabIndex: 0,
			className: "inline-flex max-w-full items-center gap-1 rounded border border-border bg-muted px-1 align-middle text-xs",
			"aria-label": e.id,
			children: [t && /* @__PURE__ */ (0, Y.jsx)("span", {
				"aria-hidden": !0,
				className: "pointer-events-none relative inline-flex h-5 w-8 overflow-hidden",
				children: /* @__PURE__ */ (0, Y.jsx)("span", {
					className: "absolute left-0 top-0 origin-top-left scale-[0.2]",
					children: t.renderPreview(e)
				})
			}), /* @__PURE__ */ (0, Y.jsx)("span", { children: e.label })]
		}),
		children: /* @__PURE__ */ (0, Y.jsxs)("div", {
			className: "max-w-80 space-y-2 p-2",
			children: [
				t?.renderPreview(e),
				/* @__PURE__ */ (0, Y.jsx)("strong", {
					className: "text-xs",
					children: e.id
				}),
				/* @__PURE__ */ (0, Y.jsx)("p", {
					className: "text-xs",
					children: e.description
				}),
				/* @__PURE__ */ (0, Y.jsx)("a", {
					href: na(e),
					target: "_blank",
					rel: "noreferrer",
					className: "text-xs text-primary underline",
					children: "Open reference"
				}),
				e.references.map((e) => /* @__PURE__ */ (0, Y.jsx)("div", {
					className: "break-all font-mono text-[10px] text-muted-foreground",
					children: e
				}, e))
			]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/react/0.35.0/d1f3909afeeb0e6f4e6b64f79ec8f16a14101737907db044f1316be2259638d7/node_modules/@lexical/react/LexicalComposer.prod.mjs
var oa = typeof window < "u" && window.document !== void 0 && window.document.createElement !== void 0, sa = oa ? J.useLayoutEffect : J.useEffect, ca = { tag: ut };
function la({ initialConfig: e, children: t }) {
	let n = (0, J.useMemo)((() => {
		let { theme: t, namespace: n, nodes: r, onError: i, editorState: a, html: o } = e, s = dt(null, t), c = ot({
			editable: e.editable,
			html: o,
			namespace: n,
			nodes: r,
			onError: (e) => i(e, c),
			theme: t
		});
		return function(e, t) {
			if (t !== null) {
				if (t === void 0) e.update((() => {
					let t = _t();
					if (t.isEmpty()) {
						let n = et();
						t.append(n);
						let r = oa ? document.activeElement : null;
						(G() !== null || r !== null && r === e.getRootElement()) && n.select();
					}
				}), ca);
				else if (t !== null) switch (typeof t) {
					case "string": {
						let n = e.parseEditorState(t);
						e.setEditorState(n, ca);
						break;
					}
					case "object":
						e.setEditorState(t, ca);
						break;
					case "function": e.update((() => {
						_t().isEmpty() && t(e);
					}), ca);
				}
			}
		}(c, a), [c, s];
	}), []);
	return sa((() => {
		let t = e.editable, [r] = n;
		r.setEditable(t === void 0 || t);
	}), []), (0, Y.jsx)(jt.Provider, {
		value: n,
		children: t
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/plain-text/0.35.0/99d5166c3b076cd3a36ba484d5054d9a26330669daa144857abdda6e866a8666/node_modules/@lexical/plain-text/LexicalPlainText.prod.mjs
var ua = typeof window < "u" && window.document !== void 0 && window.document.createElement !== void 0, da = ua && "documentMode" in document ? document.documentMode : null, fa = !(!ua || !("InputEvent" in window) || da) && "getTargetRanges" in new window.InputEvent("input"), pa = ua && /Version\/[\d.]+.*Safari/.test(navigator.userAgent), ma = ua && /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream, ha = ua && /^(?=.*Chrome).*/i.test(navigator.userAgent), ga = ua && /AppleWebKit\/[\d.]+/.test(navigator.userAgent) && !ha;
function _a(e, t) {
	t.update((() => {
		if (e !== null) {
			let n = gt(e, KeyboardEvent) ? null : e.clipboardData, r = G();
			if (r !== null && n != null) {
				e.preventDefault();
				let i = Et(t);
				i !== null && n.setData("text/html", i), n.setData("text/plain", r.getTextContent());
			}
		}
	}));
}
function va(e) {
	return Ot(e.registerCommand(pt, ((e) => {
		let t = G();
		return !!W(t) && (t.deleteCharacter(e), !0);
	}), 0), e.registerCommand(Ke, ((e) => {
		let t = G();
		return !!W(t) && (t.deleteWord(e), !0);
	}), 0), e.registerCommand(Ct, ((e) => {
		let t = G();
		return !!W(t) && (t.deleteLine(e), !0);
	}), 0), e.registerCommand(it, ((e) => {
		let t = G();
		if (!W(t)) return !1;
		if (typeof e == "string") t.insertText(e);
		else {
			let n = e.dataTransfer;
			if (n != null) ft(n, t);
			else {
				let n = e.data;
				n && t.insertText(n);
			}
		}
		return !0;
	}), 0), e.registerCommand(Xe, (() => {
		let e = G();
		return !!W(e) && (e.removeText(), !0);
	}), 0), e.registerCommand($e, ((e) => {
		let t = G();
		return !!W(t) && (t.insertLineBreak(e), !0);
	}), 0), e.registerCommand(K, (() => {
		let e = G();
		return !!W(e) && (e.insertLineBreak(), !0);
	}), 0), e.registerCommand(lt, ((e) => {
		let t = G();
		if (!W(t)) return !1;
		let n = e, r = n.shiftKey;
		return !!Ze(t, !0) && (n.preventDefault(), bt(t, r, !0), !0);
	}), 0), e.registerCommand(St, ((e) => {
		let t = G();
		if (!W(t)) return !1;
		let n = e, r = n.shiftKey;
		return !!Ze(t, !1) && (n.preventDefault(), bt(t, r, !1), !0);
	}), 0), e.registerCommand(q, ((t) => {
		let n = G();
		return !!W(n) && (!ma || navigator.language !== "ko-KR") && (t.preventDefault(), e.dispatchCommand(pt, !0));
	}), 0), e.registerCommand(mt, ((t) => {
		let n = G();
		return !!W(n) && (t.preventDefault(), e.dispatchCommand(pt, !1));
	}), 0), e.registerCommand(Je, ((t) => {
		let n = G();
		if (!W(n)) return !1;
		if (t !== null) {
			if ((ma || pa || ga) && fa) return !1;
			t.preventDefault();
		}
		return e.dispatchCommand($e, !1);
	}), 0), e.registerCommand(Ye, (() => (tt(), !0)), 0), e.registerCommand(st, ((t) => {
		let n = G();
		return !!W(n) && (_a(t, e), !0);
	}), 0), e.registerCommand(rt, ((t) => {
		let n = G();
		return !!W(n) && (function(e, t) {
			_a(e, t), t.update((() => {
				let e = G();
				W(e) && e.removeText();
			}));
		}(t, e), !0);
	}), 0), e.registerCommand(nt, ((t) => {
		let n = G();
		return !!W(n) && (function(e, t) {
			e.preventDefault(), t.update((() => {
				let t = G(), n = gt(e, ClipboardEvent) ? e.clipboardData : null;
				n != null && W(t) && ft(n, t);
			}), { tag: "paste" });
		}(t, e), !0);
	}), 0), e.registerCommand(ct, ((e) => {
		let t = G();
		return !!W(t) && (e.preventDefault(), !0);
	}), 0), e.registerCommand(Qe, ((e) => {
		let t = G();
		return !!W(t) && (e.preventDefault(), !0);
	}), 0));
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/react/0.35.0/d1f3909afeeb0e6f4e6b64f79ec8f16a14101737907db044f1316be2259638d7/node_modules/@lexical/react/LexicalPlainTextPlugin.prod.mjs
var ya = /* @__PURE__ */ e(i(), 1), ba = typeof window < "u" && window.document !== void 0 && window.document.createElement !== void 0 ? J.useLayoutEffect : J.useEffect;
function xa(e) {
	return e.getEditorState().read(qe(e.isComposing()));
}
function Sa({ contentEditable: e, placeholder: t = null, ErrorBoundary: n }) {
	let [r] = kt(), i = function(e, t) {
		let [n, r] = (0, J.useState)((() => e.getDecorators()));
		return ba((() => e.registerDecoratorListener(((e) => {
			(0, ya.flushSync)((() => {
				r(e);
			}));
		}))), [e]), (0, J.useEffect)((() => {
			r(e.getDecorators());
		}), [e]), (0, J.useMemo)((() => {
			let r = [], i = Object.keys(n);
			for (let a = 0; a < i.length; a++) {
				let o = i[a], s = (0, Y.jsx)(t, {
					onError: (t) => e._onError(t),
					children: (0, Y.jsx)(J.Suspense, {
						fallback: null,
						children: n[o]
					})
				}), c = e.getElementByKey(o);
				c !== null && r.push((0, ya.createPortal)(s, c, o));
			}
			return r;
		}), [
			t,
			n,
			e
		]);
	}(r, n);
	return function(e) {
		ba((() => Ot(va(e), xt(e))), [e]);
	}(r), (0, Y.jsxs)(Y.Fragment, { children: [
		e,
		(0, Y.jsx)(Ca, { content: t }),
		i
	] });
}
function Ca({ content: e }) {
	let [t] = kt(), n = function(e) {
		let [t, n] = (0, J.useState)((() => xa(e)));
		return ba((() => {
			function t() {
				let t = xa(e);
				n(t);
			}
			return t(), Ot(e.registerUpdateListener((() => {
				t();
			})), e.registerEditableListener((() => {
				t();
			})));
		}), [e]), t;
	}(t), r = yt();
	return n ? typeof e == "function" ? e(r) : e : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentEditor.js
var wa = class e extends At {
	__item;
	static getType() {
		return "comment-vocabulary";
	}
	static clone(t) {
		return new e(t.__item, t.__key);
	}
	constructor(e, t) {
		super(t), this.__item = e;
	}
	createDOM() {
		return document.createElement("span");
	}
	exportDOM() {
		let e = document.createElement("a");
		return e.href = na(this.__item), e.textContent = this.__item.label, { element: e };
	}
	updateDOM() {
		return !1;
	}
	isInline() {
		return !0;
	}
	getTextContent() {
		return `[${this.__item.label}](${na(this.__item)})`;
	}
	exportJSON() {
		return {
			...super.exportJSON(),
			item: this.__item
		};
	}
	static importJSON(t) {
		return new e(t.item);
	}
	decorate() {
		return /* @__PURE__ */ (0, Y.jsx)(Ea, { item: this.__item });
	}
}, Ta = (0, J.createContext)(void 0);
function Ea({ item: e }) {
	let t = (0, J.useContext)(Ta);
	return /* @__PURE__ */ (0, Y.jsx)(aa, {
		item: e,
		...t ? { vocabulary: t } : {}
	});
}
function Da(e, t) {
	if (!t) return [ht(e)];
	let n = [], r = ia(e, t?.items ?? []), i = 0, a = e.replace(/```[\s\S]*?(?:```|$)|`[^`\n]*`/g, (e) => " ".repeat(e.length));
	for (let t of a.matchAll(/\[[^\]\n]+\]\((\/\?vocabulary=[^)\s]+)\)/g)) {
		let a = r.find((e) => na(e) === t[1]);
		a && (n.push(ht(e.slice(i, t.index)), new wa(a)), i = t.index + t[0].length);
	}
	return n.push(ht(e.slice(i))), n;
}
function Oa(e, t) {
	_t().clear().append(et().append(...Da(e, t)));
}
function ka(e) {
	let [t] = kt(), n = (0, J.useRef)(e.value), [r, i] = (0, J.useState)({
		query: null,
		activeIndex: 0
	}), { query: a, activeIndex: o } = r, s = (e) => i((t) => t.query === e ? t : {
		query: e,
		activeIndex: 0
	}), c = (e) => i((t) => ({
		...t,
		activeIndex: e
	})), l = (0, J.useId)(), u = h(), { refs: d, floatingStyles: f } = b({
		strategy: "fixed",
		middleware: [
			je(6),
			Ne(),
			Pe({ padding: 8 })
		],
		whileElementsMounted: Me
	}), p = e.vocabulary?.items, { choices: m, results: g } = (0, J.useMemo)(() => {
		let t = a === null ? [] : ra(p ?? [], a), n = a === null || a.includes("/") ? [] : e.mentionables.filter((e) => e.name.toLowerCase().includes(a.toLowerCase()));
		return {
			choices: t,
			results: [...t, ...n.map((e) => ({
				label: `@${e.name}`,
				person: e
			}))]
		};
	}, [
		a,
		p,
		e.mentionables
	]), _ = a !== null;
	(0, J.useEffect)(() => {
		t.setEditable(!e.disabled);
	}, [t, e.disabled]), (0, J.useEffect)(() => {
		e.value !== n.current && (n.current = e.value, t.update(() => Oa(e.value, e.vocabulary), { discrete: !0 }));
	}, [
		t,
		e.value,
		e.vocabulary
	]), (0, J.useEffect)(() => {
		e.autoFocus && (t.update(() => _t().selectEnd(), { discrete: !0 }), t.getRootElement()?.focus());
	}, [t, e.autoFocus]), (0, J.useEffect)(() => t.registerCommand(nt, (t) => {
		if (!(t instanceof ClipboardEvent)) return !1;
		let n = t.clipboardData?.getData("text/plain");
		if (!n?.includes("/?vocabulary=")) return !1;
		let r = G();
		return W(r) ? (r.insertNodes(Da(n, e.vocabulary)), t.preventDefault(), !0) : !1;
	}, 3), [t, e.vocabulary]), (0, J.useEffect)(() => {
		let e = () => s(null), n = t.registerRootListener((t, n) => {
			n?.removeEventListener("blur", e), t?.addEventListener("blur", e);
		});
		return () => {
			t.getRootElement()?.removeEventListener("blur", e), n();
		};
	}, [t]), (0, J.useEffect)(() => t.registerUpdateListener(({ editorState: t }) => {
		t.read(() => {
			let t = _t().getTextContent();
			t !== n.current && (n.current = t, e.onChange(t));
			let r = G(), i = W(r) && r.isCollapsed() ? r.anchor.getNode() : null, a = (at(i) && W(r) ? i.getTextContent().slice(0, r.anchor.offset).match(/(?:^|\s)@([\w./-]*)$/) : null)?.[1] ?? null;
			s(a);
			let o = window.getSelection();
			if (a !== null && o?.rangeCount && o.getRangeAt(0).getBoundingClientRect) {
				let e = o.getRangeAt(0).getBoundingClientRect();
				d.setPositionReference({ getBoundingClientRect: () => e });
			}
		});
	}), [
		t,
		e.onChange,
		d
	]);
	function v(n) {
		let r = g[n];
		r && a !== null && t.update(() => {
			let t = G();
			if (!W(t)) return;
			let n = t.anchor.getNode();
			if (!at(n)) return;
			let i = t.anchor.offset, o = n.select(i - a.length - 1, i);
			"person" in r ? (o.insertText(`@${r.person.name} `), e.onMentionSelect?.(r.person)) : r.item ? o.insertNodes([new wa(r.item), ht(" ")]) : o.insertText(`@${r.query}`);
		});
	}
	(0, J.useEffect)(() => t.registerCommand(wt, (t) => {
		if (t.isComposing) return !1;
		if (_) {
			if (t.key === "Escape") return t.preventDefault(), t.stopPropagation(), s(null), !0;
			if ([
				"ArrowUp",
				"ArrowDown",
				"Enter",
				"Tab"
			].includes(t.key)) {
				if (t.preventDefault(), t.stopPropagation(), t.key === "ArrowUp" || t.key === "ArrowDown") {
					let e = t.key === "ArrowDown" ? 1 : -1;
					i((t) => ({
						...t,
						activeIndex: (t.activeIndex + e + g.length) % Math.max(1, g.length)
					}));
				} else v(o);
				return !0;
			}
		}
		return t.key === "Enter" && !t.shiftKey ? (t.preventDefault(), e.onSubmit?.(), !0) : t.key === "Escape" && (t.preventDefault(), e.onCancel?.(), !0);
	}, 3), [
		t,
		_,
		o,
		a,
		g,
		e.onSubmit,
		e.onCancel
	]), (0, J.useEffect)(() => {
		let e = t.getRootElement();
		e?.setAttribute("aria-expanded", String(_)), _ ? e?.setAttribute("aria-controls", l) : e?.removeAttribute("aria-controls"), _ && g.length ? e?.setAttribute("aria-activedescendant", `${l}-${o}`) : e?.removeAttribute("aria-activedescendant"), document.getElementById(`${l}-${o}`)?.scrollIntoView?.({ block: "nearest" });
	}, [
		t,
		_,
		o,
		l,
		g.length
	]);
	let y = m[o]?.item;
	return _ && (0, ya.createPortal)(/* @__PURE__ */ (0, Y.jsxs)("div", {
		ref: d.setFloating,
		style: {
			...f,
			zIndex: u
		},
		className: "flex max-h-80 w-[min(36rem,calc(100vw-1rem))] overflow-hidden rounded-lg border border-border bg-popover text-popover-foreground shadow-lg",
		onMouseDown: (e) => e.preventDefault(),
		children: [/* @__PURE__ */ (0, Y.jsxs)("div", {
			role: "listbox",
			"aria-label": "Vocabulary and mentions",
			id: l,
			className: "min-w-0 flex-1 overflow-auto p-1",
			children: [g.length === 0 && /* @__PURE__ */ (0, Y.jsx)("p", {
				role: "status",
				className: "p-2 text-xs",
				children: "No matching items"
			}), g.map((e, t) => /* @__PURE__ */ (0, Y.jsx)("button", {
				id: `${l}-${t}`,
				role: "option",
				"aria-selected": t === o,
				type: "button",
				onMouseEnter: () => c(t),
				onClick: () => v(t),
				className: `block w-full rounded px-2 py-1.5 text-left text-xs ${t === o ? "bg-accent text-accent-foreground" : ""}`,
				children: e.label
			}, `${e.label}-${t}`))]
		}), y && /* @__PURE__ */ (0, Y.jsxs)("div", {
			className: "w-1/2 overflow-auto border-l border-border p-3 text-xs",
			children: [/* @__PURE__ */ (0, Y.jsx)("div", {
				className: "overflow-hidden",
				children: e.vocabulary?.renderPreview(y)
			}), /* @__PURE__ */ (0, Y.jsx)("p", {
				className: "mt-2",
				children: y.description
			})]
		})]
	}), document.body);
}
function Aa(e) {
	return /* @__PURE__ */ (0, Y.jsx)(Ta.Provider, {
		value: e.vocabulary,
		children: /* @__PURE__ */ (0, Y.jsxs)(la, {
			initialConfig: {
				namespace: "comment",
				nodes: [wa],
				onError: (e) => {
					throw e;
				},
				editorState: () => Oa(e.value, e.vocabulary)
			},
			children: [
				/* @__PURE__ */ (0, Y.jsx)("div", {
					className: "relative",
					children: /* @__PURE__ */ (0, Y.jsx)(Sa, {
						contentEditable: /* @__PURE__ */ (0, Y.jsx)(vt, {
							role: "textbox",
							"aria-label": e.placeholder ?? "Comment",
							"aria-describedby": e["aria-describedby"],
							"aria-multiline": !0,
							"data-testid": e["data-testid"],
							className: `w-full whitespace-pre-wrap bg-transparent text-sm outline-none [@media(pointer:coarse)]:text-base ${e.className ?? ""}`
						}),
						placeholder: /* @__PURE__ */ (0, Y.jsx)("span", {
							className: "pointer-events-none absolute left-0 top-0 text-sm text-placeholder",
							children: e.placeholder
						}),
						ErrorBoundary: Dt
					})
				}),
				/* @__PURE__ */ (0, Y.jsx)(Tt, {}),
				/* @__PURE__ */ (0, Y.jsx)(ka, { ...e })
			]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/DefaultDeliveryLine.js
function ja({ delivery: e, className: t }) {
	return e ? /* @__PURE__ */ (0, Y.jsx)("p", {
		"data-testid": "default-delivery",
		...e.description ? { title: e.description } : {},
		className: t ?? "text-[11px] leading-4 text-muted-foreground",
		children: `Comments without an @target go to ${e.label}${e.layer ? ` (rule from ${e.layer})` : ""}`
	}) : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentComposer.js
var Ma = {
	neutral: "bg-muted-foreground",
	success: "bg-green-500",
	danger: "bg-red-500",
	warning: "bg-yellow-500",
	info: "bg-blue-500"
};
function Na({ facet: e, value: t, onChange: n }) {
	let r = e.options.find((e) => e.value === t);
	return /* @__PURE__ */ (0, Y.jsx)(m, {
		align: "left",
		menuClassName: "min-w-[150px]",
		trigger: /* @__PURE__ */ (0, Y.jsxs)("span", {
			role: "button",
			tabIndex: 0,
			className: z("inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[10px] font-medium transition-colors", r ? "bg-muted text-foreground" : "text-muted-foreground hover:bg-muted/60"),
			children: [r ? r.label : e.label, r && /* @__PURE__ */ (0, Y.jsx)("span", {
				role: "presentation",
				className: "ml-0.5 cursor-pointer hover:text-foreground",
				onClick: (e) => {
					e.stopPropagation(), n(void 0);
				},
				children: "×"
			})]
		}),
		children: (r) => /* @__PURE__ */ (0, Y.jsx)("div", {
			className: "py-1",
			children: e.options.map((e) => /* @__PURE__ */ (0, Y.jsxs)("button", {
				type: "button",
				onClick: () => {
					n(e.value === t ? void 0 : e.value), r();
				},
				className: z("flex w-full items-center gap-2 px-3 py-1.5 text-left text-[11px] text-popover-foreground hover:bg-accent hover:text-accent-foreground", e.value === t && "bg-muted font-semibold"),
				children: [/* @__PURE__ */ (0, Y.jsx)("span", { className: z("inline-block size-2 rounded-full", Ma[Bi(e.tone)]) }), e.label]
			}, e.value))
		})
	});
}
function Pa(e) {
	return e === void 0 ? {
		text: "Send to…",
		label: "Send to…",
		title: "Send this comment to an agent, or type @ and its name"
	} : e === null ? {
		text: "Not delivered",
		label: "Send to… (not delivered by default)",
		title: "No agent rule covers this page, so the comment is only posted. Pick a target, or type @ and its name, to deliver it"
	} : {
		text: `Auto: ${e.label}`,
		label: `Send to… (default: ${e.label})`,
		title: e.description ?? `New comments here are delivered to ${e.label}. Pick a target to send this one elsewhere`
	};
}
function Fa({ targets: e, target: t, defaultDelivery: n, onPick: r, onClear: i }) {
	let a = Pa(n);
	return /* @__PURE__ */ (0, Y.jsxs)("span", {
		className: "inline-flex items-center",
		children: [/* @__PURE__ */ (0, Y.jsx)(m, {
			align: "left",
			menuClassName: "min-w-[150px]",
			menuLabel: "Comment targets",
			items: e.map((e) => ({
				label: `@${e.name}`,
				onSelect: () => r(e)
			})),
			trigger: /* @__PURE__ */ (0, Y.jsx)("button", {
				type: "button",
				"aria-label": t ? `Send to @${t.name}` : a.label,
				title: t ? `This comment is sent to @${t.name}` : a.title,
				className: z("inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-medium transition-colors [@media(pointer:coarse)]:min-h-11", t ? "bg-primary/10 text-primary" : "text-muted-foreground hover:bg-muted/60", !t && n && "bg-muted/60 text-foreground"),
				children: t ? `@${t.name}` : a.text
			})
		}), t && /* @__PURE__ */ (0, Y.jsx)("button", {
			type: "button",
			"aria-label": "Clear target",
			onClick: i,
			className: "inline-flex items-center justify-center rounded-full p-1 text-muted-foreground hover:bg-muted hover:text-foreground [@media(pointer:coarse)]:size-11",
			children: /* @__PURE__ */ (0, Y.jsx)(w, {
				icon: x,
				className: "text-[10px]"
			})
		})]
	});
}
function Ia({ config: e, anchor: t, collapsible: n = !0, autoFocus: r = !1, placeholder: i = "Add a comment…", onCreate: a, createActions: o, onMention: s, onCancel: c }) {
	let l = `draft:create:${t ?? "general"}`, [u, d] = X(`${l}:open`, !n || r), [f, p] = X(`${l}:body`, ""), [m, h] = X(`${l}:facets`, {}), [g, _] = X(`${l}:target`, void 0), v = e.targets ?? [], y = v.find((e) => e.id === g), [b, S] = (0, J.useState)(!1), [C, T] = (0, J.useState)(null), E = (0, J.useRef)(!1), D = (0, J.useRef)(!0);
	(0, J.useEffect)(() => (D.current = !0, () => {
		D.current = !1;
	}), []);
	let [ee, O] = X(`${l}:mentions`, []), k = (0, J.useRef)(new Map(ee.map((e) => [e.id, e])));
	function A() {
		p(""), h({}), _(void 0), k.current.clear(), O([]);
	}
	function te(e, t) {
		h((n) => {
			if (t === void 0) {
				let { [e]: t, ...r } = n;
				return r;
			}
			return {
				...n,
				[e]: t
			};
		});
	}
	async function j(e) {
		let r = f.trim();
		if (!r || E.current) return;
		E.current = !0, S(!0), T(null);
		let i = [...k.current.values()].filter((e) => e.id !== y?.id && f.toLowerCase().includes(`@${e.name.toLowerCase()}`)), o = {
			body: f,
			facets: m,
			pickedTargetId: g,
			mentions: [...k.current.values()]
		};
		A();
		try {
			let o = {
				body: r,
				anchor: t ?? null,
				...Object.keys(m).length > 0 ? { facets: m } : {},
				...i.length > 0 ? { mentions: i } : {},
				...y ? { target: {
					id: y.id,
					name: y.name,
					kind: y.kind
				} } : {}
			};
			e === void 0 ? await a?.(o) : await a?.(o, e);
			for (let e of i) s?.(e, { body: r });
			n && d(!1);
		} catch (e) {
			if (!D.current) return;
			p(o.body), h(o.facets), _(o.pickedTargetId), k.current = new Map(o.mentions.map((e) => [e.id, e])), O(o.mentions), d(!0), T(e);
		} finally {
			E.current = !1, S(!1);
		}
	}
	return n && !u && f.trim().length === 0 ? /* @__PURE__ */ (0, Y.jsx)("button", {
		type: "button",
		onClick: () => d(!0),
		className: "w-full rounded-full border border-border bg-muted/25 px-4 py-2 text-left text-sm text-muted-foreground/70 shadow-sm transition-colors hover:border-primary/30 hover:bg-muted/40",
		children: i
	}) : /* @__PURE__ */ (0, Y.jsxs)("div", {
		"data-testid": "comment-compose-box",
		"aria-busy": b,
		className: "relative rounded-2xl border border-border bg-muted/25 px-3 pt-3 pb-10 shadow-sm transition-[border-color,box-shadow] focus-within:border-primary/40 focus-within:shadow-md [@media(pointer:coarse)]:pb-2",
		children: [
			/* @__PURE__ */ (0, Y.jsx)(Aa, {
				disabled: b,
				...e.vocabulary ? { vocabulary: e.vocabulary } : {},
				value: f,
				onChange: p,
				mentionables: [...e.mentionables ?? [], ...v.filter((t) => !e.mentionables?.some((e) => e.name.toLowerCase() === t.name.toLowerCase()))],
				onMentionSelect: (e) => {
					k.current.set(e.id, e), O([...k.current.values()]);
				},
				onSubmit: () => void j(o?.[0]?.id),
				onCancel: () => {
					E.current || (A(), n && d(!1), c?.());
				},
				placeholder: i,
				autoFocus: r || n && u,
				"data-testid": "comment-compose-input",
				className: "min-h-[48px] pr-10 [@media(pointer:coarse)]:pr-12"
			}),
			C !== null && /* @__PURE__ */ (0, Y.jsx)(Wt, {
				error: C,
				context: [["Operation", "Post comment"], ["Anchor", t ?? "Whole page"]]
			}),
			n && /* @__PURE__ */ (0, Y.jsx)("button", {
				type: "button",
				onClick: () => {
					A(), d(!1);
				},
				"aria-label": "Close composer",
				className: "absolute right-3 top-3 inline-flex items-center justify-center rounded-full p-1 text-muted-foreground hover:bg-muted hover:text-foreground [@media(pointer:coarse)]:right-1 [@media(pointer:coarse)]:top-1 [@media(pointer:coarse)]:size-11",
				children: /* @__PURE__ */ (0, Y.jsx)(w, {
					icon: x,
					className: "text-xs"
				})
			}),
			/* @__PURE__ */ (0, Y.jsxs)("div", {
				"data-comment-actions": !0,
				className: "absolute inset-x-3 bottom-2.5 flex items-center gap-1.5 [@media(pointer:coarse)]:static [@media(pointer:coarse)]:mt-2 [@media(pointer:coarse)]:flex-wrap [@media(pointer:coarse)]:gap-2",
				children: [
					v.length > 0 && /* @__PURE__ */ (0, Y.jsx)(Fa, {
						targets: v,
						target: y,
						defaultDelivery: e.defaultDelivery,
						onPick: (e) => _(e.id),
						onClear: () => _(void 0)
					}),
					(e.facets ?? []).map((e) => /* @__PURE__ */ (0, Y.jsx)(Na, {
						facet: e,
						value: m[e.key],
						onChange: (t) => te(e.key, t)
					}, e.key)),
					/* @__PURE__ */ (0, Y.jsx)("div", {
						className: "flex min-w-0 flex-1 items-center overflow-hidden",
						children: e.renderDeliveryPreview ? e.renderDeliveryPreview({
							body: f,
							...y ? { target: y } : {}
						}) : /* @__PURE__ */ (0, Y.jsx)(ja, {
							delivery: e.defaultDelivery,
							className: "truncate text-[11px] leading-4 text-muted-foreground"
						})
					}),
					/* @__PURE__ */ (0, Y.jsx)(se, {
						className: "ml-auto shrink-0 [@media(pointer:coarse)]:min-h-11",
						size: "sm",
						label: /* @__PURE__ */ (0, Y.jsx)("span", {
							className: "sr-only",
							children: o?.[0]?.label ?? "Post comment"
						}),
						icon: he,
						loading: b,
						title: "Send options",
						disabled: b || !f.trim(),
						onClick: () => void j(o?.[0]?.id),
						items: (o?.slice(1) ?? []).map((e) => ({
							label: e.label,
							onSelect: () => {
								j(e.id);
							}
						}))
					})
				]
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentReplyInput.js
function La({ parentId: e, config: t, onSubmit: n, onCancel: r, pinned: i = !1 }) {
	let a = (0, J.useId)(), [o, s] = X(`draft:reply:${e}:body`, ""), [c, l] = (0, J.useState)(!1), [u, d] = (0, J.useState)(null), f = (0, J.useRef)(!1);
	async function p() {
		if (o.trim() && !f.current) {
			f.current = !0, l(!0), d(null);
			try {
				await n(o.trim()), s("");
			} catch (e) {
				d(e);
			} finally {
				f.current = !1, l(!1);
			}
		}
	}
	return /* @__PURE__ */ (0, Y.jsxs)("div", {
		className: "space-y-1.5",
		"aria-busy": c,
		"data-comment-reply-bar": i || void 0,
		children: [
			i && /* @__PURE__ */ (0, Y.jsx)("label", {
				id: a,
				className: "block text-xs font-medium",
				children: "Reply to thread"
			}),
			/* @__PURE__ */ (0, Y.jsxs)("div", {
				className: "flex items-end gap-2 py-1",
				children: [/* @__PURE__ */ (0, Y.jsx)("div", {
					className: "min-w-0 flex-1",
					children: /* @__PURE__ */ (0, Y.jsx)(Aa, {
						...t.vocabulary ? { vocabulary: t.vocabulary } : {},
						mentionables: t.mentionables ?? [],
						autoFocus: !i,
						value: o,
						disabled: c,
						onChange: s,
						onSubmit: () => void p(),
						...i ? {} : { onCancel: r },
						placeholder: "Write a reply…",
						...i ? { "aria-describedby": a } : {},
						"data-testid": "comment-reply-input",
						className: "min-h-9 max-h-32 min-w-0 flex-1 overflow-y-auto rounded-md border border-border bg-background px-2 py-1 text-xs outline-none focus:border-primary/40 [@media(pointer:coarse)]:min-h-11 [@media(pointer:coarse)]:text-base"
					})
				}), /* @__PURE__ */ (0, Y.jsx)(ke, {
					size: "sm",
					disabled: c || !o.trim(),
					onClick: () => void p(),
					children: c ? "Sending…" : "Send"
				})]
			}),
			(t.mentionables?.length ?? 0) > 0 && /* @__PURE__ */ (0, Y.jsx)("p", {
				"data-testid": "reply-delivery",
				className: "text-[11px] leading-4 text-muted-foreground",
				children: "Replies are delivered only when they name an @target"
			}),
			u !== null && /* @__PURE__ */ (0, Y.jsx)(Wt, {
				error: u,
				context: [["Operation", "Send reply"], ["Thread", e]]
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/agent-delivery.js
function Ra(e) {
	return e.state === "error" ? "failed" : e.repliedAt || e.state === "done" ? "replied" : e.state === "sent" ? "sent" : "queued";
}
function za(e, t = Re(e)) {
	let n = U(t), r = V(t);
	return n ? {
		icon: n,
		...r ? { className: r } : {}
	} : { icon: N };
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/agent-identity-context.js
var Ba = (0, J.createContext)({});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/AgentIdentity.js
function Va({ model: e, provider: t, effort: n, label: r, identityId: i, showSession: a = !1, iconOnly: o = !1, hideIcon: s = !1, className: c }) {
	let l = (0, J.useContext)(Ba), u = i ? l[i] : void 0, d = u?.model ?? e, f = u?.provider ?? t, p = u?.effort ?? n, m = f ?? (d ? Re(d) : void 0), h = p ? Le(p) : void 0, g = (a ? u?.sessionName : void 0) ?? r;
	return /* @__PURE__ */ (0, Y.jsxs)("span", {
		className: z("inline-flex min-w-0 items-center gap-1.5", c),
		title: [
			g,
			a && i,
			d,
			f,
			p && `${p} effort`
		].filter(Boolean).join(" · "),
		children: [
			!s && /* @__PURE__ */ (0, Y.jsx)(w, {
				icon: U(m) ?? N,
				className: z("size-3.5 shrink-0", V(m))
			}),
			!o && /* @__PURE__ */ (0, Y.jsx)("span", {
				className: "truncate",
				children: g ?? (d ? Re(d) ? Fe(d) : d : f ?? "Agent")
			}),
			!o && a && i && g !== i && /* @__PURE__ */ (0, Y.jsx)("code", {
				className: "shrink-0 text-muted-foreground",
				children: H(i)
			}),
			p && /* @__PURE__ */ (0, Y.jsx)("span", {
				title: `${B(p)} effort`,
				"aria-label": `${B(p)} effort`,
				children: h ? /* @__PURE__ */ (0, Y.jsx)(h, { className: z("size-3.5", Ie(p)) }) : /* @__PURE__ */ (0, Y.jsx)("span", {
					className: "text-xs",
					children: p
				})
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentAuthor.js
function Ha({ author: e }) {
	return e?.kind === "agent" ? /* @__PURE__ */ (0, Y.jsx)(Va, {
		hideIcon: !0,
		showSession: !0,
		model: e.model ?? e.name,
		...e.model ? { label: e.name } : {},
		...e.effort ? { effort: e.effort } : {},
		...e.sessionId ? { identityId: e.sessionId } : {}
	}) : /* @__PURE__ */ (0, Y.jsx)(Y.Fragment, { children: zi(e) });
}
function Ua({ author: e, size: t = "sm", bare: n = !1 }) {
	let r = S(), i = e?.name ?? zi(e), a = e?.kind === "agent", o = a ? /* @__PURE__ */ (0, Y.jsx)(Wa, {
		author: e,
		size: C(t, r)
	}) : /* @__PURE__ */ (0, Y.jsx)(Lt, {
		alt: i,
		size: t,
		...e?.avatar ? { src: e.avatar } : {},
		title: i
	});
	return n ? o : /* @__PURE__ */ (0, Y.jsxs)(v, {
		trigger: o,
		placement: "top",
		children: [/* @__PURE__ */ (0, Y.jsx)("span", {
			className: "font-medium",
			children: i
		}), a && /* @__PURE__ */ (0, Y.jsx)("span", {
			className: "ml-1 text-muted-foreground",
			children: "· agent"
		})]
	});
}
function Wa({ author: e, size: t }) {
	let n = e.icon, r = (0, J.useContext)(Ba), i = e.sessionId ? r[e.sessionId] : void 0, a = za(i?.model ?? e.model ?? e.name, i?.provider);
	return /* @__PURE__ */ (0, Y.jsx)("span", {
		role: "img",
		"aria-label": e.name,
		className: "inline-flex shrink-0 items-center justify-center rounded-full border border-border bg-muted text-foreground",
		style: {
			width: t,
			height: t
		},
		children: /* @__PURE__ */ (0, Y.jsx)(w, {
			...typeof n == "string" ? { name: n } : { icon: n ?? a.icon },
			...a.className ? { className: a.className } : {},
			width: Math.max(10, Math.round(t * .6)),
			height: Math.max(10, Math.round(t * .6))
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentBodyEditor.js
function Ga({ comment: e, config: t, onSave: n, onDone: r }) {
	let [i, a] = (0, J.useState)(e.body), [o, s] = (0, J.useState)(!1), [c, l] = (0, J.useState)(null), u = (0, J.useRef)(!1);
	async function d() {
		let t = i.trim();
		if (t && !u.current) {
			if (t === e.body.trim()) return r();
			u.current = !0, s(!0), l(null);
			try {
				await n(t), r();
			} catch (e) {
				l(e);
			} finally {
				u.current = !1, s(!1);
			}
		}
	}
	return /* @__PURE__ */ (0, Y.jsxs)("div", {
		className: "space-y-1.5",
		"aria-busy": o,
		children: [
			/* @__PURE__ */ (0, Y.jsx)(Aa, {
				...t.vocabulary ? { vocabulary: t.vocabulary } : {},
				mentionables: t.mentionables ?? [],
				autoFocus: !0,
				value: i,
				disabled: o,
				onChange: a,
				onSubmit: () => void d(),
				onCancel: () => {
					u.current || r();
				},
				"data-testid": "comment-edit-input",
				className: "min-h-9 max-h-48 w-full overflow-y-auto rounded-md border border-border bg-background px-2 py-1 text-[13px] outline-none focus:border-primary/40 [@media(pointer:coarse)]:min-h-11 [@media(pointer:coarse)]:text-base"
			}),
			c !== null && /* @__PURE__ */ (0, Y.jsx)(Wt, {
				error: c,
				context: [
					["Operation", "Edit comment"],
					["Comment", e.id],
					["Anchor", e.anchor ?? "Whole page"]
				]
			}),
			/* @__PURE__ */ (0, Y.jsxs)("div", {
				className: "flex justify-end gap-1.5",
				children: [/* @__PURE__ */ (0, Y.jsx)(ke, {
					size: "sm",
					variant: "ghost",
					disabled: o,
					onClick: r,
					children: "Cancel"
				}), /* @__PURE__ */ (0, Y.jsx)(ke, {
					size: "sm",
					disabled: o || !i.trim(),
					onClick: () => void d(),
					children: o ? "Saving…" : "Save"
				})]
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentCardParts.js
function Ka({ decision: e }) {
	return e ? /* @__PURE__ */ (0, Y.jsx)(d, {
		variant: "soft",
		tone: e === "approved" ? "success" : e === "rejected" ? "danger" : "warning",
		size: "xs",
		children: e === "approved" ? "Approved" : e === "rejected" ? "Rejected" : "Revision requested"
	}) : null;
}
function qa({ rating: e }) {
	if (!e) return null;
	let t = e === "positive";
	return /* @__PURE__ */ (0, Y.jsx)(d, {
		variant: "soft",
		tone: t ? "success" : "danger",
		size: "xs",
		icon: t ? I : me,
		children: t ? "Positive rating" : "Negative rating"
	});
}
var Ja = {
	queued: {
		icon: P,
		className: "text-muted-foreground",
		label: "Queued"
	},
	sent: {
		icon: f,
		className: "text-muted-foreground",
		label: "Sent"
	},
	replied: {
		icon: R,
		className: "text-primary",
		label: "Replied"
	},
	failed: {
		icon: xe,
		className: "text-destructive",
		label: "Hand-off failed"
	}
};
function Ya(e, t, n) {
	let r = (e) => new Date(e).toLocaleString();
	return e === "failed" ? `Hand-off to ${n} failed: ${t.error ?? "no reason recorded"}` : e === "replied" ? t.repliedAt ? `${n} replied ${r(t.repliedAt)}` : `${n} handled this thread` : e === "sent" ? `Sent to ${n} ${r(t.requestedAt)}` : `Queued for ${n} since ${r(t.requestedAt)}`;
}
function Xa({ assignee: e, run: t }) {
	let n = (0, J.useContext)(Ba), r = t.sessionId ? n[t.sessionId] : void 0, i = Ra(t), a = za(r?.model ?? e.model ?? e.name), o = Ja[i], s = t.sessionId ? `@${(r?.sessionName ?? t.sessionId).replace(/^@/, "")}` : t.target?.label ?? e.name;
	return /* @__PURE__ */ (0, Y.jsx)(d, {
		variant: "soft",
		tone: i === "failed" ? "danger" : "neutral",
		size: "xs",
		children: /* @__PURE__ */ (0, Y.jsxs)("span", {
			"data-testid": "agent-delivery",
			"data-delivery": i,
			title: Ya(i, t, s),
			className: "inline-flex min-w-0 items-center gap-1",
			children: [
				/* @__PURE__ */ (0, Y.jsx)(w, {
					icon: a.icon,
					className: z("size-3 shrink-0", a.className)
				}),
				/* @__PURE__ */ (0, Y.jsx)("span", {
					className: "max-w-40 truncate",
					children: s
				}),
				/* @__PURE__ */ (0, Y.jsx)("span", {
					role: "img",
					"aria-label": o.label,
					className: "inline-flex shrink-0",
					children: /* @__PURE__ */ (0, Y.jsx)(w, {
						icon: o.icon,
						className: z("size-3.5", o.className)
					})
				})
			]
		})
	});
}
function Za({ comment: e, config: t }) {
	let n = Vi(t, e.status);
	if (!n) return null;
	let r = $i(t, e.status), i = r === "closed" ? e.closedBy : void 0, a = r === "active" ? e.assignee : void 0;
	if (a?.kind === "agent" && e.agentRun) return /* @__PURE__ */ (0, Y.jsx)(Xa, {
		assignee: a,
		run: e.agentRun
	});
	let o = a?.kind === "agent" ? N : n.icon, s = a ? e.acknowledgedAt ? `Acknowledged ${new Date(e.acknowledgedAt).toLocaleString()}` : "Assigned, not yet acknowledged" : e.closedAt ? new Date(e.closedAt).toLocaleString() : void 0;
	return /* @__PURE__ */ (0, Y.jsx)(d, {
		variant: "soft",
		tone: Bi(n.tone),
		size: "xs",
		...o ? { icon: o } : {},
		...s ? { title: s } : {},
		children: a ? `Assigned to ${a.name}` : i ? `Closed by ${i.name}` : n.label
	});
}
function Qa({ comment: e, config: t, compact: n }) {
	let r = (t.facets ?? []).flatMap((t) => {
		let r = Hi(t, e.facets?.[t.key]);
		return r ? [/* @__PURE__ */ (0, Y.jsx)(d, {
			variant: "soft",
			tone: Bi(r.tone),
			size: "xs",
			children: n ? r.short ?? r.label : r.label
		}, t.key)] : [];
	});
	return r.length > 0 ? /* @__PURE__ */ (0, Y.jsx)(Y.Fragment, { children: r }) : null;
}
function $a({ comment: e, onChecklistToggle: t }) {
	return e.checklist?.length ? /* @__PURE__ */ (0, Y.jsx)("div", {
		className: "flex flex-wrap gap-1",
		children: e.checklist.map((e, n) => {
			let r = /done|complete|resolved/i.test(e.status), i = /progress|doing/i.test(e.status);
			return /* @__PURE__ */ (0, Y.jsx)("button", {
				type: "button",
				onClick: () => t?.(n),
				disabled: !t,
				className: z("inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[10px] transition-opacity", t && "cursor-pointer hover:opacity-80", r ? "bg-green-100 text-green-800 line-through dark:bg-green-500/20 dark:text-green-300" : i ? "bg-yellow-100 text-yellow-800 dark:bg-yellow-500/20 dark:text-yellow-300" : "bg-muted text-muted-foreground"),
				children: e.label
			}, n);
		})
	}) : null;
}
function eo({ comment: e }) {
	return e.refs?.length ? /* @__PURE__ */ (0, Y.jsx)("div", {
		className: "flex flex-wrap gap-1.5",
		children: e.refs.map((e, t) => /* @__PURE__ */ (0, Y.jsxs)("span", {
			className: "inline-flex items-center gap-1 rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground",
			children: [/* @__PURE__ */ (0, Y.jsxs)("span", {
				className: "font-medium",
				children: [e.label, ":"]
			}), /* @__PURE__ */ (0, Y.jsx)("span", {
				className: e.mono ? "font-mono" : void 0,
				children: e.items.join(", ")
			})]
		}, t))
	}) : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentMarkdown.js
function to(e) {
	let t = e.trim();
	return t && (/^(https?:|mailto:)/i.test(t) || t.startsWith("/") && !t.startsWith("//")) ? t : null;
}
var no = /(\*\*[^*\n]+\*\*|`[^`\n]+`|\[[^\]\n]+\]\(([^)\s]+)\)|https?:\/\/[^\s<)]+|\*[^*\n]+\*)/g;
function ro(e) {
	let t = [], n = 0;
	for (let r of e.matchAll(no)) {
		let i = r.index ?? 0;
		i > n && t.push({
			type: "text",
			text: e.slice(n, i)
		});
		let a = r[0];
		if (a.startsWith("**") && a.endsWith("**")) t.push({
			type: "strong",
			text: a.slice(2, -2)
		});
		else if (a.startsWith("`") && a.endsWith("`")) t.push({
			type: "code",
			text: a.slice(1, -1)
		});
		else if (a.startsWith("[")) {
			let e = a.indexOf("]("), n = to(a.slice(e + 2, -1));
			t.push(n ? {
				type: "link",
				text: a.slice(1, e),
				href: n
			} : {
				type: "text",
				text: a
			});
		} else if (/^https?:\/\//i.test(a)) {
			let e = to(a);
			t.push(e ? {
				type: "link",
				text: a,
				href: e
			} : {
				type: "text",
				text: a
			});
		} else a.startsWith("*") && a.endsWith("*") ? t.push({
			type: "em",
			text: a.slice(1, -1)
		}) : t.push({
			type: "text",
			text: a
		});
		n = i + a.length;
	}
	return n < e.length && t.push({
		type: "text",
		text: e.slice(n)
	}), t;
}
function io({ text: e, vocabulary: t, vocabularyRefs: n }) {
	return /* @__PURE__ */ (0, Y.jsx)(Y.Fragment, { children: ro(e).map((e, r) => {
		let i = `${e.type}-${r}`;
		switch (e.type) {
			case "strong": return /* @__PURE__ */ (0, Y.jsx)("strong", {
				className: "font-semibold",
				children: e.text
			}, i);
			case "em": return /* @__PURE__ */ (0, Y.jsx)("em", { children: e.text }, i);
			case "code": return /* @__PURE__ */ (0, Y.jsx)("code", {
				className: "rounded bg-muted px-1 py-0.5 font-mono text-[0.9em]",
				children: e.text
			}, i);
			case "link": {
				let r = n?.find((t) => na(t) === e.href) ?? t?.items.find((t) => na(t) === e.href);
				return r ? /* @__PURE__ */ (0, Y.jsx)(aa, {
					item: r,
					...t ? { vocabulary: t } : {}
				}, i) : /* @__PURE__ */ (0, Y.jsx)("a", {
					href: e.href,
					target: "_blank",
					rel: "noreferrer",
					className: "text-primary underline underline-offset-2",
					children: e.text
				}, i);
			}
			default: return /* @__PURE__ */ (0, Y.jsx)(J.Fragment, { children: e.text }, i);
		}
	}) });
}
function ao(e, t, n) {
	return /* @__PURE__ */ (0, Y.jsx)("p", { children: e.map((e, t) => /* @__PURE__ */ (0, Y.jsxs)(J.Fragment, { children: [t > 0 && /* @__PURE__ */ (0, Y.jsx)("br", {}), /* @__PURE__ */ (0, Y.jsx)(io, {
		text: e,
		...n
	})] }, t)) }, t);
}
function oo(e, t) {
	return /* @__PURE__ */ (0, Y.jsx)("pre", {
		className: "overflow-auto rounded bg-muted p-2 text-xs",
		children: /* @__PURE__ */ (0, Y.jsx)("code", { children: e.join("\n") })
	}, t);
}
function so({ text: e, className: t, ...n }) {
	let r = String(e ?? "").replace(/\r\n?/g, "\n").split("\n"), i = [], a = [], o = [], s = null;
	function c() {
		a.length > 0 && (i.push(ao(a, `p-${i.length}`, n)), a = []);
	}
	function l() {
		o.length > 0 && (i.push(/* @__PURE__ */ (0, Y.jsx)("ul", {
			className: "list-disc space-y-0.5 pl-4",
			children: o.map((e, t) => /* @__PURE__ */ (0, Y.jsx)("li", { children: /* @__PURE__ */ (0, Y.jsx)(io, {
				text: e,
				...n
			}) }, t))
		}, `ul-${i.length}`)), o = []);
	}
	for (let e of r) {
		if (e.trim().startsWith("```")) {
			c(), l(), s ? (i.push(oo(s, `code-${i.length}`)), s = null) : s = [];
			continue;
		}
		if (s) {
			s.push(e);
			continue;
		}
		let t = e.trim();
		if (!t) {
			c(), l();
			continue;
		}
		let n = t.match(/^[-*]\s+(.+)$/);
		n?.[1] ? (c(), o.push(n[1])) : (l(), a.push(t.replace(/^#{1,6}\s+/, "")));
	}
	return c(), l(), s && i.push(oo(s, `code-${i.length}`)), /* @__PURE__ */ (0, Y.jsx)("div", {
		className: z("space-y-2 [&>*:first-child]:mt-0 [&>*:last-child]:mb-0", t),
		children: i.length > 0 ? i : null
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentPreview.js
function co({ id: e, lines: t, children: n }) {
	let r = (0, J.useRef)(null), [i, a] = X(`preview:${e}`, !1), [o, s] = (0, J.useState)(!1);
	return (0, J.useLayoutEffect)(() => {
		let e = r.current;
		if (!e) return;
		let n = () => {
			let n = Number.parseFloat(getComputedStyle(e).lineHeight);
			s(e.scrollHeight > n * t + 1);
		};
		n();
		let i = typeof ResizeObserver > "u" ? null : new ResizeObserver(n);
		return i?.observe(e), () => i?.disconnect();
	}, [n, t]), /* @__PURE__ */ (0, Y.jsxs)("div", { children: [/* @__PURE__ */ (0, Y.jsx)("div", {
		ref: r,
		"data-comment-preview": "",
		className: "overflow-hidden",
		style: i ? void 0 : {
			display: "-webkit-box",
			WebkitBoxOrient: "vertical",
			WebkitLineClamp: t,
			maxHeight: `${t * 1.25}rem`
		},
		children: n
	}), o && /* @__PURE__ */ (0, Y.jsx)("button", {
		type: "button",
		className: "mt-1 text-xs font-medium text-primary hover:underline",
		"aria-expanded": i,
		onClick: (e) => {
			e.stopPropagation(), a(!i);
		},
		children: i ? "Show less" : "Show more"
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/ProposalCard.js
var lo = {
	proposed: {
		label: "Proposed",
		tone: "info"
	},
	applied: {
		label: "Applied",
		tone: "success"
	},
	staged: {
		label: "Staged",
		tone: "success"
	},
	rejected: {
		label: "Rejected",
		tone: "danger"
	},
	revision_requested: {
		label: "Revision requested",
		tone: "warning"
	},
	superseded: {
		label: "Superseded",
		tone: "neutral"
	}
}, uo = "min-h-16 w-full resize-y rounded-md border border-border bg-background px-2 py-1.5 text-xs outline-none focus:border-primary/40 disabled:opacity-50 [@media(pointer:coarse)]:text-base";
function fo({ proposal: e }) {
	let { state: t, decidedBy: n, decidedAt: r, feedback: i } = e;
	if (t === "proposed") return null;
	let a = _(r), o = t === "revision_requested" ? "Revisions requested" : lo[t].label;
	return /* @__PURE__ */ (0, Y.jsxs)("div", {
		className: "space-y-1 text-xs text-muted-foreground",
		children: [t === "superseded" ? /* @__PURE__ */ (0, Y.jsx)("p", { children: "Replaced by a newer proposal." }) : /* @__PURE__ */ (0, Y.jsxs)("p", { children: [
			o,
			n && /* @__PURE__ */ (0, Y.jsxs)(Y.Fragment, { children: [" by ", /* @__PURE__ */ (0, Y.jsx)("span", {
				className: "font-medium text-foreground",
				children: /* @__PURE__ */ (0, Y.jsx)(Ha, { author: n })
			})] }),
			a && /* @__PURE__ */ (0, Y.jsxs)(Y.Fragment, { children: [" ", /* @__PURE__ */ (0, Y.jsx)("span", {
				title: a.toLocaleString(),
				children: y(a)
			})] })
		] }), i && /* @__PURE__ */ (0, Y.jsx)("blockquote", {
			className: "whitespace-pre-wrap border-l-2 border-border pl-2 text-foreground",
			children: i
		})]
	});
}
function po(e, t) {
	let [n, r] = (0, J.useState)(!1), [i, a] = (0, J.useState)({ status: "idle" });
	function o() {
		let o = !n;
		r(o), o && t && i.status !== "loading" && i.status !== "ready" && (a({ status: "loading" }), t(e).then((e) => a({
			status: "ready",
			payload: e
		}), (e) => a({
			status: "error",
			message: e instanceof Error ? e.message : String(e)
		})));
	}
	return {
		expanded: n,
		diff: i,
		toggle: o
	};
}
function mo({ commentId: e, proposal: t, callbacks: n = {}, className: r }) {
	let { onApplyProposal: i, onRejectProposal: a, onRequestRevision: o, loadProposalDiff: c } = n, { expanded: l, diff: f, toggle: p } = po(e, c), [m, h] = (0, J.useState)(null), [g, _] = (0, J.useState)(""), [v, y] = (0, J.useState)(null), [b, x] = (0, J.useState)(null), S = (0, J.useRef)(!1), C = (0, J.useId)(), T = lo[t.state], E = t.files.reduce((e, t) => e + t.additions, 0), D = t.files.reduce((e, t) => e + t.deletions, 0), ee = t.state === "proposed" && !!(i || a || o);
	async function O(e, t, n) {
		if (!S.current) {
			S.current = !0, y(e), x(null);
			try {
				await n(), h(null), _("");
			} catch (e) {
				x({
					error: e,
					title: t
				});
			} finally {
				S.current = !1, y(null);
			}
		}
	}
	function k(e) {
		x(null), _(""), h(m === e ? null : e);
	}
	let A = g.trim();
	return /* @__PURE__ */ (0, Y.jsxs)("div", {
		"data-testid": "proposal-card",
		"data-proposal-state": t.state,
		"aria-busy": v !== null,
		className: z("space-y-2 rounded-md border border-border bg-card p-2.5 text-xs", r),
		children: [
			/* @__PURE__ */ (0, Y.jsxs)("div", {
				className: "flex flex-wrap items-center gap-x-2 gap-y-1",
				children: [
					/* @__PURE__ */ (0, Y.jsx)(w, {
						icon: ye,
						className: "size-3.5 text-muted-foreground"
					}),
					/* @__PURE__ */ (0, Y.jsx)("span", {
						className: "font-semibold text-foreground",
						children: "Proposed change"
					}),
					/* @__PURE__ */ (0, Y.jsx)("code", {
						className: "font-mono text-[10px] text-muted-foreground",
						title: t.commit,
						children: t.commit.slice(0, 7)
					}),
					/* @__PURE__ */ (0, Y.jsx)(d, {
						variant: "soft",
						tone: T.tone,
						size: "xs",
						children: T.label
					}),
					/* @__PURE__ */ (0, Y.jsx)(Ht, {
						files: t.files.length,
						additions: E,
						deletions: D,
						className: "ml-auto text-[11px]"
					})
				]
			}),
			/* @__PURE__ */ (0, Y.jsx)("ul", {
				className: "space-y-0.5",
				children: t.files.map((e) => /* @__PURE__ */ (0, Y.jsxs)("li", {
					className: "flex items-center justify-between gap-2",
					children: [/* @__PURE__ */ (0, Y.jsx)("span", {
						className: "min-w-0 truncate font-mono text-[11px] text-foreground",
						title: e.path,
						children: e.path
					}), /* @__PURE__ */ (0, Y.jsx)(Ht, {
						additions: e.additions,
						deletions: e.deletions,
						className: "text-[11px]"
					})]
				}, e.path))
			}),
			c && /* @__PURE__ */ (0, Y.jsxs)("div", {
				className: "overflow-hidden rounded-md border border-border",
				children: [/* @__PURE__ */ (0, Y.jsxs)("button", {
					type: "button",
					"aria-expanded": l,
					onClick: p,
					className: "flex w-full items-center gap-1 px-2 py-1 text-left font-medium text-muted-foreground transition-colors hover:bg-muted/50 hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
					children: [/* @__PURE__ */ (0, Y.jsx)(w, {
						icon: l ? u : s,
						className: "size-3.5"
					}), l ? "Hide diff" : "Show diff"]
				}), l && /* @__PURE__ */ (0, Y.jsx)(Ut, {
					loading: f.status === "loading" || f.status === "idle",
					payload: f.status === "ready" ? f.payload : null,
					error: f.status === "error" ? f.message : "",
					maxHeightClassName: "max-h-80"
				})]
			}),
			/* @__PURE__ */ (0, Y.jsx)(fo, { proposal: t }),
			ee && /* @__PURE__ */ (0, Y.jsxs)("div", {
				className: "space-y-2",
				children: [
					/* @__PURE__ */ (0, Y.jsxs)("div", {
						className: "flex flex-wrap items-center gap-2",
						children: [
							i && /* @__PURE__ */ (0, Y.jsx)(se, {
								size: "sm",
								label: "Apply",
								title: "More ways to apply",
								loading: v === "apply" || v === "stage",
								disabled: v !== null,
								onClick: () => void O("apply", "Couldn't apply proposal", () => i(e, "apply")),
								items: [{
									label: "Stage",
									onSelect: () => void O("stage", "Couldn't stage proposal", () => i(e, "stage"))
								}]
							}),
							a && /* @__PURE__ */ (0, Y.jsx)(ke, {
								size: "sm",
								variant: "outline",
								disabled: v !== null,
								"aria-expanded": m === "reject",
								onClick: () => k("reject"),
								children: "Reject"
							}),
							o && /* @__PURE__ */ (0, Y.jsx)(ke, {
								size: "sm",
								variant: "outline",
								disabled: v !== null,
								"aria-expanded": m === "revise",
								onClick: () => k("revise"),
								children: "Ask for revisions"
							})
						]
					}),
					m === "reject" && a && /* @__PURE__ */ (0, Y.jsxs)("div", {
						className: "space-y-1.5",
						children: [
							/* @__PURE__ */ (0, Y.jsx)("label", {
								htmlFor: C,
								className: "block font-medium text-foreground",
								children: "Reason (optional)"
							}),
							/* @__PURE__ */ (0, Y.jsx)("textarea", {
								id: C,
								className: uo,
								value: g,
								disabled: v !== null,
								onChange: (e) => _(e.target.value)
							}),
							/* @__PURE__ */ (0, Y.jsxs)("div", {
								className: "flex gap-2",
								children: [/* @__PURE__ */ (0, Y.jsx)(ke, {
									size: "sm",
									variant: "destructive",
									loading: v === "reject",
									disabled: v !== null,
									onClick: () => void O("reject", "Couldn't reject proposal", () => a(e, A || void 0)),
									children: "Reject proposal"
								}), /* @__PURE__ */ (0, Y.jsx)(ke, {
									size: "sm",
									variant: "ghost",
									disabled: v !== null,
									onClick: () => h(null),
									children: "Cancel"
								})]
							})
						]
					}),
					m === "revise" && o && /* @__PURE__ */ (0, Y.jsxs)("div", {
						className: "space-y-1.5",
						children: [
							/* @__PURE__ */ (0, Y.jsx)("label", {
								htmlFor: C,
								className: "block font-medium text-foreground",
								children: "Revision feedback"
							}),
							/* @__PURE__ */ (0, Y.jsx)("textarea", {
								id: C,
								className: uo,
								value: g,
								disabled: v !== null,
								placeholder: "What should change?",
								onChange: (e) => _(e.target.value)
							}),
							/* @__PURE__ */ (0, Y.jsxs)("div", {
								className: "flex gap-2",
								children: [/* @__PURE__ */ (0, Y.jsx)(ke, {
									size: "sm",
									loading: v === "revise",
									disabled: v !== null || !A,
									onClick: () => void O("revise", "Couldn't request revisions", () => o(e, A)),
									children: "Send feedback"
								}), /* @__PURE__ */ (0, Y.jsx)(ke, {
									size: "sm",
									variant: "ghost",
									disabled: v !== null,
									onClick: () => h(null),
									children: "Cancel"
								})]
							})
						]
					})
				]
			}),
			b && /* @__PURE__ */ (0, Y.jsx)(Wt, {
				error: b.error,
				title: b.title,
				context: [["Comment", e], ["Proposal", t.commit]]
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/proposal-context.js
var ho = (0, J.createContext)({});
function go(e) {
	let { onApplyProposal: t, onRejectProposal: n, onRequestRevision: r, loadProposalDiff: i } = e;
	return (0, J.useMemo)(() => !t && !n && !r && !i ? null : {
		...t ? { onApplyProposal: t } : {},
		...n ? { onRejectProposal: n } : {},
		...r ? { onRequestRevision: r } : {},
		...i ? { loadProposalDiff: i } : {}
	}, [
		t,
		n,
		r,
		i
	]);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/comment-assign.js
function _o(e, t) {
	return e.name === t.name && (e.kind ?? "user") === (t.kind ?? "user");
}
function vo(e) {
	let { comment: t, config: n, onAssign: r, extraAssignItems: i, run: a } = e, o = [];
	if (r) {
		for (let { id: e, name: i, kind: s } of n.assignees ?? []) {
			let n = {
				id: e,
				name: i,
				kind: s
			}, c = t.assignee !== void 0 && _o(t.assignee, n);
			o.push({
				label: i,
				icon: s === "agent" ? N : ve,
				disabled: c,
				title: c ? `Already assigned to ${i}` : `Assign to ${i}`,
				onSelect: () => a("assign", () => r(n))
			});
		}
		t.assignee && o.push({
			label: "Unassign",
			icon: pe,
			onSelect: () => a("assign", () => r(null))
		});
	}
	return o.push(...i?.(t) ?? []), o;
}
function yo(e) {
	let { comment: t, config: n, onAcknowledge: r, run: i } = e;
	if (t.parentId || $i(n, t.status) !== "active") return [];
	let a = [];
	r && !t.assignee && a.push({
		label: "Acknowledge",
		icon: ge,
		onSelect: () => i("acknowledge", r)
	});
	let o = vo(e);
	return o.length > 0 && a.push({
		label: "Assign…",
		icon: L,
		onSelect: () => {},
		children: o
	}), a;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentCard.js
function bo(e, t) {
	let n = [];
	return t.onEdit && n.push({
		label: "Edit",
		icon: ne,
		onSelect: t.onEdit
	}), t.onDelete && n.push({
		label: "Delete",
		icon: o,
		onSelect: t.onDelete
	}), e || n.push(...t.statusActions ?? []), !e && t.onCreateTodo && n.push({
		label: "Create todo",
		icon: M,
		onSelect: t.onCreateTodo
	}), t.onCopy && n.push({
		label: "Copy",
		icon: l,
		onSelect: t.onCopy
	}), t.onMaximize && n.push({
		label: "Maximise",
		icon: c,
		onSelect: t.onMaximize
	}), n;
}
function xo(e, t) {
	let n = oe(e) ?? {
		message: String(e),
		context: []
	};
	return {
		...n,
		message: `${t}: ${n.message}`
	};
}
function So(e) {
	return (t, n) => {
		e(null), (async () => {
			try {
				await n();
			} catch (n) {
				e(xo(n, `Couldn't ${t} comment`));
			}
		})();
	};
}
function Co(e, t) {
	let { comment: n, config: r, onAcknowledge: i, onAssign: a, extraAssignItems: o } = e;
	return yo({
		comment: n,
		config: r,
		run: t,
		...i ? { onAcknowledge: i } : {},
		...a ? { onAssign: a } : {},
		...o ? { extraAssignItems: o } : {}
	});
}
function wo(e, t, n) {
	let { onEdit: r, onDelete: i, onCreateTodo: a } = e;
	return {
		...r ? { onEdit: n } : {},
		...i ? { onDelete: () => t("delete", i) } : {},
		...a ? { onCreateTodo: () => t("create todo from", a) } : {}
	};
}
function To(e) {
	let { comment: t, config: n, renderBody: r, onUpdateStatus: i, onClose: a, onEdit: o, editing: s, onEditingChange: c, onCopy: l, onReply: u, onChecklistToggle: d, onMaximize: h } = e, [g, v] = (0, J.useState)(null), b = !!t.parentId, x = _(t.createdAt), S = ea(n, "resolved"), C = ea(n, "active"), T = ea(n, "closed"), E = $i(n, t.status), D = async (e) => {
		v(null);
		try {
			await i?.(e);
		} catch (e) {
			v(xo(e, "Couldn't update comment"));
		}
	}, ee = async () => {
		v(null);
		try {
			await a?.();
		} catch (e) {
			v(xo(e, "Couldn't close comment"));
		}
	}, O = async () => {
		v(null);
		try {
			await l?.();
		} catch (e) {
			v(xo(e, "Couldn't copy comment"));
		}
	}, k = bo(b, {
		...wo(e, So(v), () => c(!0)),
		statusActions: [
			...Co(e, So(v)),
			...E === "active" && i && S ? [{
				label: "Resolve",
				icon: f,
				onSelect: () => void D(S.value)
			}] : [],
			...(E === "active" || E === "resolved") && a && T ? [{
				label: "Close",
				icon: F,
				onSelect: () => void ee()
			}] : [],
			...(E === "resolved" || E === "closed") && i && C ? [{
				label: "Reopen",
				icon: j,
				onSelect: () => void D(C.value)
			}] : []
		],
		...l ? { onCopy: () => void O() } : {},
		...h ? { onMaximize: h } : {}
	});
	return /* @__PURE__ */ (0, Y.jsxs)("div", {
		className: "space-y-2.5",
		children: [
			/* @__PURE__ */ (0, Y.jsxs)("div", {
				className: "flex items-start gap-2.5",
				children: [
					/* @__PURE__ */ (0, Y.jsx)(Ua, { author: t.author }),
					/* @__PURE__ */ (0, Y.jsx)("div", {
						className: "min-w-0 flex-1",
						children: /* @__PURE__ */ (0, Y.jsxs)("div", {
							className: "flex min-w-0 flex-wrap items-center gap-x-1.5 gap-y-1",
							children: [
								/* @__PURE__ */ (0, Y.jsx)("span", {
									className: "min-w-0 truncate text-xs font-semibold text-foreground",
									children: /* @__PURE__ */ (0, Y.jsx)(Ha, { author: t.author })
								}),
								x && /* @__PURE__ */ (0, Y.jsx)("span", {
									title: x.toLocaleString(),
									className: "shrink-0 text-[10px] text-muted-foreground",
									children: y(x)
								}),
								!b && /* @__PURE__ */ (0, Y.jsxs)(Y.Fragment, { children: [
									/* @__PURE__ */ (0, Y.jsx)(Za, {
										comment: t,
										config: n
									}),
									/* @__PURE__ */ (0, Y.jsx)(qa, { rating: t.rating }),
									/* @__PURE__ */ (0, Y.jsx)(Ka, { decision: t.reviewDecision }),
									/* @__PURE__ */ (0, Y.jsx)(Qa, {
										comment: t,
										config: n
									})
								] })
							]
						})
					}),
					/* @__PURE__ */ (0, Y.jsxs)("div", {
						className: "flex shrink-0 items-center gap-0.5",
						children: [
							!b && (E === "active" || E === "resolved") && a && T && /* @__PURE__ */ (0, Y.jsx)("button", {
								type: "button",
								"aria-label": "Close comment",
								title: "Close comment",
								onClick: () => void ee(),
								className: "inline-flex items-center justify-center rounded-full p-1.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring [@media(pointer:coarse)]:size-11",
								children: /* @__PURE__ */ (0, Y.jsx)(w, {
									icon: f,
									className: "text-sm"
								})
							}),
							!b && E === "closed" && i && C && /* @__PURE__ */ (0, Y.jsx)("button", {
								type: "button",
								"aria-label": "Reopen comment",
								title: "Reopen comment",
								onClick: () => void D(C.value),
								className: "inline-flex items-center justify-center rounded-full p-1.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring [@media(pointer:coarse)]:size-11",
								children: /* @__PURE__ */ (0, Y.jsx)(w, {
									icon: j,
									className: "text-sm"
								})
							}),
							k.length > 0 && /* @__PURE__ */ (0, Y.jsx)(m, {
								align: "right",
								menuClassName: "min-w-[150px]",
								trigger: /* @__PURE__ */ (0, Y.jsx)("span", {
									role: "button",
									tabIndex: 0,
									"aria-label": "Comment actions",
									className: "inline-flex items-center justify-center rounded-full p-1.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground [@media(pointer:coarse)]:size-11",
									children: /* @__PURE__ */ (0, Y.jsx)(w, {
										icon: p,
										className: "text-sm"
									})
								}),
								items: k
							})
						]
					})
				]
			}),
			s && o && /* @__PURE__ */ (0, Y.jsx)(Ga, {
				comment: t,
				config: n,
				onSave: o,
				onDone: () => c(!1)
			}),
			!s && t.body.trim() && /* @__PURE__ */ (0, Y.jsx)("div", {
				className: "text-[13px] leading-5 text-foreground",
				children: e.previewLines === void 0 ? /* @__PURE__ */ (0, Y.jsx)(Y.Fragment, { children: r ? r(t.body) : /* @__PURE__ */ (0, Y.jsx)(so, {
					...t.vocabularyRefs ? { vocabularyRefs: t.vocabularyRefs } : {},
					text: t.body,
					...n.vocabulary ? { vocabulary: n.vocabulary } : {}
				}) }) : /* @__PURE__ */ (0, Y.jsx)(co, {
					id: t.id,
					lines: e.previewLines,
					children: r ? r(t.body) : /* @__PURE__ */ (0, Y.jsx)(so, {
						text: t.body,
						...t.vocabularyRefs ? { vocabularyRefs: t.vocabularyRefs } : {},
						...n.vocabulary ? { vocabulary: n.vocabulary } : {}
					})
				})
			}),
			g !== null && /* @__PURE__ */ (0, Y.jsx)(Wt, {
				error: g,
				context: [["Comment", t.id], ["Anchor", t.anchor ?? "Whole page"]]
			}),
			!b && /* @__PURE__ */ (0, Y.jsx)($a, {
				comment: t,
				...d ? { onChecklistToggle: d } : {}
			}),
			!b && /* @__PURE__ */ (0, Y.jsx)(eo, { comment: t }),
			u && /* @__PURE__ */ (0, Y.jsx)("button", {
				type: "button",
				onClick: u,
				className: "-ml-2 rounded px-2 py-1 text-xs font-medium text-primary transition-colors hover:bg-primary/10 [@media(pointer:coarse)]:min-h-11 [@media(pointer:coarse)]:px-3 [@media(pointer:coarse)]:text-sm",
				children: "Reply"
			})
		]
	});
}
function Eo(e) {
	return e.comment.submission ? /* @__PURE__ */ (0, Y.jsxs)("div", {
		className: "space-y-2 rounded-lg border border-border bg-card p-3",
		children: [
			e.comment.submission.state === "failed" && /* @__PURE__ */ (0, Y.jsx)("p", {
				role: "status",
				children: "Comment could not be sent"
			}),
			/* @__PURE__ */ (0, Y.jsx)("p", {
				className: "whitespace-pre-wrap",
				children: e.comment.body
			}),
			e.comment.submission.error && /* @__PURE__ */ (0, Y.jsx)(Wt, { error: Error(e.comment.submission.error) })
		]
	}) : /* @__PURE__ */ (0, Y.jsx)(Do, { ...e });
}
function Do(e) {
	let { comment: t, config: n, compact: r, defaultExpanded: i } = e, [a, o] = X(`expanded:${t.id}`, i ?? !1), [s, c] = (0, J.useState)(null), [l, u] = (0, J.useState)(!1), d = (0, J.useContext)(ho), h = !!t.parentId, g = /* @__PURE__ */ (0, Y.jsx)(To, {
		...e,
		editing: l,
		onEditingChange: u
	}), _ = !a && !e.fullBody && e.previewLines === void 0 && !l, v = t.proposal ? /* @__PURE__ */ (0, Y.jsx)(mo, {
		commentId: t.id,
		proposal: t.proposal,
		callbacks: d,
		...h && _ ? { className: "ml-4" } : {}
	}) : null;
	async function y(t) {
		c(null);
		try {
			if (t === "close") {
				await e.onClose?.();
				return;
			}
			let r = ea(n, t === "resolve" ? "resolved" : "active");
			r && await e.onUpdateStatus?.(r.value);
		} catch (e) {
			c(xo(e, t === "close" ? "Couldn't close comment" : "Couldn't update comment"));
		}
	}
	async function b() {
		c(null);
		try {
			await e.onCopy?.();
		} catch (e) {
			c(xo(e, "Couldn't copy comment"));
		}
	}
	return _ ? /* @__PURE__ */ (0, Y.jsxs)(Y.Fragment, { children: [
		/* @__PURE__ */ (0, Y.jsxs)("div", {
			role: "button",
			tabIndex: 0,
			onClick: () => o(!0),
			onKeyDown: (e) => {
				(e.key === "Enter" || e.key === " ") && (e.preventDefault(), o(!0));
			},
			"data-testid": "comment-card",
			"data-comment-kind": h ? "reply" : "root",
			"data-comment-id": t.id,
			className: z("group/comment flex cursor-pointer items-center gap-2 rounded-lg px-2.5 py-1.5 text-xs transition-colors hover:bg-muted/50", !h && "border border-border bg-background shadow-sm", h && "ml-4 border-l-2 border-l-border bg-muted/30"),
			children: [
				/* @__PURE__ */ (0, Y.jsx)(Ua, {
					author: t.author,
					bare: !0
				}),
				/* @__PURE__ */ (0, Y.jsx)("span", {
					className: "min-w-0 truncate text-[11px] font-semibold text-foreground",
					children: /* @__PURE__ */ (0, Y.jsx)(Ha, { author: t.author })
				}),
				!h && /* @__PURE__ */ (0, Y.jsxs)(Y.Fragment, { children: [
					/* @__PURE__ */ (0, Y.jsx)(Za, {
						comment: t,
						config: n
					}),
					/* @__PURE__ */ (0, Y.jsx)(qa, { rating: t.rating }),
					/* @__PURE__ */ (0, Y.jsx)(Ka, { decision: t.reviewDecision }),
					/* @__PURE__ */ (0, Y.jsx)(Qa, {
						comment: t,
						config: n,
						compact: !0
					})
				] }),
				/* @__PURE__ */ (0, Y.jsx)("span", {
					className: "min-w-0 flex-1 truncate text-[12px] text-foreground/80",
					children: t.body.trim() ? t.vocabularyRefs?.length ? /* @__PURE__ */ (0, Y.jsx)(so, {
						text: t.body,
						vocabularyRefs: t.vocabularyRefs,
						...n.vocabulary ? { vocabulary: n.vocabulary } : {}
					}) : Xi(t.body) : t.rating === "positive" ? "Positive rating" : t.rating === "negative" ? "Negative rating" : t.reviewDecision === "approved" ? "Approved" : "Empty comment"
				}),
				/* @__PURE__ */ (0, Y.jsx)("span", {
					className: "shrink-0",
					role: "presentation",
					onClick: (e) => e.stopPropagation(),
					onKeyDown: (e) => e.stopPropagation(),
					children: /* @__PURE__ */ (0, Y.jsx)(m, {
						align: "right",
						trigger: /* @__PURE__ */ (0, Y.jsx)("span", {
							role: "button",
							tabIndex: 0,
							"aria-label": "Comment actions",
							className: "rounded p-0.5 text-muted-foreground opacity-0 transition-opacity hover:bg-muted hover:opacity-100 group-hover/comment:opacity-70 [@media(hover:none)]:opacity-70 [@media(pointer:coarse)]:p-2.5",
							children: /* @__PURE__ */ (0, Y.jsx)(w, {
								icon: p,
								className: "text-sm"
							})
						}),
						items: bo(h, {
							...wo(e, So(c), () => u(!0)),
							statusActions: [
								...Co(e, So(c)),
								...$i(n, t.status) === "active" && e.onUpdateStatus && ea(n, "resolved") ? [{
									label: "Resolve",
									icon: f,
									onSelect: () => void y("resolve")
								}] : [],
								...($i(n, t.status) === "active" || $i(n, t.status) === "resolved") && e.onClose && ea(n, "closed") ? [{
									label: "Close",
									icon: F,
									onSelect: () => void y("close")
								}] : [],
								...($i(n, t.status) === "resolved" || $i(n, t.status) === "closed") && e.onUpdateStatus && ea(n, "active") ? [{
									label: "Reopen",
									icon: j,
									onSelect: () => void y("reopen")
								}] : []
							],
							...e.onCopy ? { onCopy: () => void b() } : {},
							...e.onMaximize ? { onMaximize: e.onMaximize } : {}
						})
					})
				})
			]
		}),
		s !== null && /* @__PURE__ */ (0, Y.jsx)(Wt, {
			error: s,
			context: [["Comment", t.id], ["Anchor", t.anchor ?? "Whole page"]]
		}),
		v
	] }) : /* @__PURE__ */ (0, Y.jsx)(Y.Fragment, { children: /* @__PURE__ */ (0, Y.jsxs)("div", {
		"data-testid": "comment-card",
		"data-comment-kind": h ? "reply" : "root",
		"data-comment-id": t.id,
		className: z("group/comment rounded-xl bg-background px-3.5 py-3 text-xs", !h && "border border-border/80 shadow-sm transition-shadow hover:shadow-md", r && "px-2.5 py-2.5", h && "ml-4 border-l-2 border-l-border bg-muted/20 shadow-none"),
		children: [g, v && /* @__PURE__ */ (0, Y.jsx)("div", {
			className: "mt-2.5",
			children: v
		})]
	}) });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentThreadList.js
function Oo({ comments: e, config: t, compact: n = !1, defaultExpanded: r = !1, previewLines: i, detailTabs: a = [], renderMaximizedActions: o, onMaximizedChange: s, renderRootMeta: c, renderRootDetails: l, getThreadProps: u, renderBody: d, threadToMarkdown: f, onUpdateStatus: p, onClose: m, onAcknowledge: h, onAssign: _, extraAssignItems: v, onChecklistToggle: y, onDelete: b, onEdit: x, onEditReply: S, onDeleteReply: C, onCreateTodo: w, onReply: T }) {
	let [E, D] = X(`thread-list:${e[0]?.anchor ?? "general"}:replying`, null), [ee, O] = X(`thread-list:${e[0]?.anchor ?? "general"}:maximized`, null), [k, A] = X(`thread-list:${e[0]?.anchor ?? "general"}:tab`, "thread"), te = (0, J.useRef)(null), j = Ui(e), ne = Wi(e), M = j.find((e) => e.id === ee), re = !!M;
	if ((0, J.useEffect)(() => {
		if (re) return s?.(!0), () => s?.(!1);
	}, [re, s]), j.length === 0) return null;
	let N = M ? [M, ...Ki(ne.get(M.id) ?? [])] : [];
	function P() {
		O(null), A("thread");
	}
	function F(e, n) {
		let r = e.id, i = n[0], a = i.id, o = r !== a, s = o ? C : void 0, c = o ? S && ((e) => S(a, r, e)) : x && ((e) => x(r, e));
		return {
			...c && t.canEditThread?.(i) !== !1 ? { onEdit: c } : {},
			...!o && w ? { onCreateTodo: () => w(n) } : {},
			...p ? { onUpdateStatus: (e) => p(r, e) } : {},
			...m ? { onClose: () => m(r) } : {},
			...h ? { onAcknowledge: () => h(r) } : {},
			..._ ? { onAssign: (e) => _(r, e) } : {},
			...v ? { extraAssignItems: v } : {},
			...y ? { onChecklistToggle: (e) => y(r, e) } : {},
			...s ? { onDelete: () => s(a, r) } : b ? { onDelete: () => b(r) } : {}
		};
	}
	return /* @__PURE__ */ (0, Y.jsxs)(Y.Fragment, { children: [/* @__PURE__ */ (0, Y.jsx)("div", {
		className: "space-y-2",
		children: j.map((e) => {
			let a = Ki(ne.get(e.id) ?? []), o = [e, ...a], s = u?.(e) ?? {};
			return /* @__PURE__ */ (0, Y.jsxs)("div", {
				"data-testid": "comment-thread-block",
				"data-comment-id": e.id,
				...s,
				className: z("space-y-1.5 p-1", s.className),
				children: [
					c ? /* @__PURE__ */ (0, Y.jsx)("div", {
						className: "px-1",
						children: c(e)
					}) : null,
					/* @__PURE__ */ (0, Y.jsx)(Eo, {
						comment: e,
						config: t,
						compact: n,
						defaultExpanded: r,
						...i === void 0 ? {} : { previewLines: i },
						onMaximize: () => O(e.id),
						...f ? { onCopy: () => ie(f(o)) } : {},
						...d ? { renderBody: d } : {},
						...F(e, o),
						...T ? { onReply: () => D(e.id) } : {}
					}),
					l?.(e),
					a.length > 0 && /* @__PURE__ */ (0, Y.jsx)("div", {
						className: "space-y-1.5",
						children: a.map((a) => /* @__PURE__ */ (0, Y.jsx)(Eo, {
							comment: a,
							config: t,
							compact: n,
							defaultExpanded: r,
							...i === void 0 ? {} : { previewLines: i },
							onMaximize: () => O(e.id),
							...f ? { onCopy: () => ie(f(o)) } : {},
							...d ? { renderBody: d } : {},
							...F(a, o)
						}, a.id))
					}),
					T && E === e.id && /* @__PURE__ */ (0, Y.jsx)(La, {
						parentId: e.id,
						config: t,
						onCancel: () => D(null),
						onSubmit: async (t) => {
							await T(e, t), D(null);
						}
					})
				]
			}, e.id);
		})
	}), M && /* @__PURE__ */ (0, Y.jsx)(g, {
		open: !0,
		onClose: P,
		title: "Comment thread",
		size: "xl",
		className: "h-[min(800px,90dvh)]",
		headerSlot: o?.(N),
		footer: T && /* @__PURE__ */ (0, Y.jsx)("div", {
			ref: te,
			children: /* @__PURE__ */ (0, Y.jsx)(La, {
				pinned: !0,
				parentId: M.id,
				config: t,
				onCancel: () => {},
				onSubmit: (e) => T(M, e)
			}, M.id)
		}),
		children: /* @__PURE__ */ (0, Y.jsxs)("div", {
			className: "space-y-3",
			"data-testid": "comment-thread-modal",
			children: [a.length > 0 && /* @__PURE__ */ (0, Y.jsx)(Ge, {
				tabs: [{
					id: "thread",
					label: "Thread"
				}, ...a.map(({ id: e, label: t }) => ({
					id: e,
					label: t
				}))],
				value: k,
				onChange: A
			}), a.some((e) => e.id === k) ? a.find((e) => e.id === k)?.render(N) : /* @__PURE__ */ (0, Y.jsx)("div", {
				className: "space-y-2",
				children: N.map((e) => /* @__PURE__ */ (0, Y.jsxs)("div", {
					className: "space-y-1.5",
					children: [/* @__PURE__ */ (0, Y.jsx)(Eo, {
						comment: e,
						config: t,
						defaultExpanded: !0,
						fullBody: !0,
						...f ? { onCopy: () => ie(f(N)) } : {},
						...d ? { renderBody: d } : {},
						...F(e, N),
						...T ? { onReply: () => te.current?.querySelector("[role=\"textbox\"]")?.focus() } : {}
					}), e.id === M.id && l?.(M)]
				}, e.id))
			})]
		})
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentThread.js
function ko({ comments: e, config: t, anchor: n, compact: r = !1, autoFocusComposer: i = !1, defaultExpanded: a = !1, previewLines: o, detailTabs: s, renderMaximizedActions: c, onMaximizedChange: l, composerPlaceholder: u, hideComposer: d = !1, createActions: f, renderRootMeta: p, renderRootDetails: m, renderBody: h, threadToMarkdown: g, extraAssignItems: _, onCreate: v, onReply: y, onUpdateStatus: b, onClose: x, onAcknowledge: S, onAssign: C, onDelete: w, onEdit: T, onEditReply: E, onDeleteReply: D, onCreateTodo: ee, onChecklistToggle: O, onMention: k, onApplyProposal: A, onRejectProposal: te, onRequestRevision: j, loadProposalDiff: ne }) {
	let M = go({
		...A ? { onApplyProposal: A } : {},
		...te ? { onRejectProposal: te } : {},
		...j ? { onRequestRevision: j } : {},
		...ne ? { loadProposalDiff: ne } : {}
	}), re = Qi(e, t, {
		...b ? { onUpdateStatus: b } : {},
		...x ? { onClose: x } : {},
		...S ? { onAcknowledge: S } : {},
		...C ? { onAssign: C } : {},
		...w ? { onDelete: w } : {},
		...T ? { onEdit: T } : {},
		...E ? { onEditReply: E } : {},
		...D ? { onDeleteReply: D } : {},
		...ee ? { onCreateTodo: ee } : {},
		...O ? { onChecklistToggle: O } : {},
		...y ? { onReply: y } : {},
		...k ? { onMention: k } : {}
	}), N = /* @__PURE__ */ (0, Y.jsxs)("div", {
		className: z(r && "p-2"),
		children: [/* @__PURE__ */ (0, Y.jsx)(Oo, {
			comments: e,
			config: t,
			compact: r,
			defaultExpanded: a,
			...o === void 0 ? {} : { previewLines: o },
			...s ? { detailTabs: s } : {},
			...c ? { renderMaximizedActions: c } : {},
			...l ? { onMaximizedChange: l } : {},
			...p ? { renderRootMeta: p } : {},
			...m ? { renderRootDetails: m } : {},
			...h ? { renderBody: h } : {},
			...g ? { threadToMarkdown: g } : {},
			..._ ? { extraAssignItems: _ } : {},
			...re
		}), !d && v && /* @__PURE__ */ (0, Y.jsx)("div", {
			className: "pt-1",
			children: /* @__PURE__ */ (0, Y.jsx)(Ia, {
				config: t,
				anchor: n ?? null,
				autoFocus: i,
				...u ? { placeholder: u } : {},
				onCreate: v,
				...f ? { createActions: f } : {},
				...k ? { onMention: k } : {}
			})
		})]
	});
	return M ? /* @__PURE__ */ (0, Y.jsx)(ho.Provider, {
		value: M,
		children: N
	}) : N;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/layout/ResizeHandle.js
function Ao({ orientation: e, value: t, min: n, max: r, pointerFactor: i, label: a, testId: o, className: s, onChange: c }) {
	let l = (0, J.useRef)(null);
	(0, J.useEffect)(() => () => l.current?.(), []);
	let u = (e) => Math.max(n, Math.min(r, e));
	return /* @__PURE__ */ (0, Y.jsx)("div", {
		role: "separator",
		tabIndex: 0,
		"aria-label": a,
		"aria-orientation": e,
		"aria-valuemin": n,
		"aria-valuemax": r,
		"aria-valuenow": Math.round(t),
		"data-testid": o,
		className: z("absolute z-20 bg-border transition-colors hover:bg-primary focus-visible:bg-primary focus-visible:outline-none touch-none", e === "vertical" ? "top-0 h-full w-1 cursor-col-resize" : "left-0 h-1 w-full cursor-row-resize", s),
		onPointerDown: (n) => {
			if (n.button !== 0) return;
			n.preventDefault(), l.current?.();
			let r = e === "vertical" ? n.clientX : n.clientY, a = document.body.style.cursor, o = document.body.style.userSelect, s = (n) => c(u(t + ((e === "vertical" ? n.clientX : n.clientY) - r) * i)), d = () => {
				document.removeEventListener("pointermove", s), document.removeEventListener("pointerup", d), document.removeEventListener("pointercancel", d), document.body.style.cursor = a, document.body.style.userSelect = o, l.current = null;
			};
			l.current = d, n.currentTarget.setPointerCapture?.(n.pointerId), document.addEventListener("pointermove", s), document.addEventListener("pointerup", d), document.addEventListener("pointercancel", d), document.body.style.cursor = e === "vertical" ? "col-resize" : "row-resize", document.body.style.userSelect = "none";
		},
		onKeyDown: (a) => {
			let o = a.shiftKey ? 48 : 16;
			if (a.key === "Home") c(n);
			else if (a.key === "End") c(r);
			else if (a.key === (e === "vertical" ? "ArrowLeft" : "ArrowUp")) c(u(t - o * i));
			else if (a.key === (e === "vertical" ? "ArrowRight" : "ArrowDown")) c(u(t + o * i));
			else return;
			a.preventDefault();
		}
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/use-comment-rail-width.js
var jo = "clicky.comment-sidebar.width", Mo = "clicky.comment-sidebar.resize", No = (e) => (window.addEventListener(Mo, e), window.addEventListener("storage", e), () => {
	window.removeEventListener(Mo, e), window.removeEventListener("storage", e);
});
function Po(e = 320, t = jo) {
	return [(0, J.useSyncExternalStore)(No, () => {
		let n = localStorage.getItem(t);
		if (n === null) return e;
		let r = Number(n);
		if (!Number.isFinite(r) || r < 280 || r > 640) throw Error(`Invalid comment sidebar width: ${n}`);
		return r;
	}, () => e), (e) => {
		if (!Number.isFinite(e) || e < 280 || e > 640) throw Error(`Invalid comment sidebar width: ${e}`);
		localStorage.setItem(t, String(e)), window.dispatchEvent(new Event(Mo));
	}];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/comment-context.js
var Fo = (0, J.createContext)(null), Io = Object.freeze({
	meta: void 0,
	active: !1,
	highlighted: !1
});
function Lo(e, t) {
	return e === t ? !0 : !e || !t ? !1 : e.count === t.count && e.latestStatus === t.latestStatus && e.authors.length === t.authors.length && e.authors.every((e, n) => e === t.authors[n]);
}
function Ro(e, t) {
	return Lo(e.meta, t.meta) && e.active === t.active && e.highlighted === t.highlighted;
}
function zo() {
	let e = {}, t = "closed", n = null, r = null, i = /* @__PURE__ */ new Map(), a = /* @__PURE__ */ new Map();
	function o(i) {
		return {
			meta: e[i],
			active: t === "focused" && n === i,
			highlighted: r === i || t === "focused" && n === i
		};
	}
	return {
		update(s, c, l, u) {
			e = s, t = c, n = l, r = u;
			for (let [e, t] of a) {
				let n = i.get(e) ?? Io, r = o(e);
				if (!Ro(n, r)) {
					i.set(e, r);
					for (let e of t) e();
				}
			}
		},
		getSnapshot(e) {
			let t = i.get(e) ?? Io, n = o(e);
			return Ro(t, n) ? t : (i.set(e, n), n);
		},
		subscribe(e, t) {
			let n = a.get(e) ?? /* @__PURE__ */ new Set();
			return n.add(t), a.set(e, n), () => {
				n.delete(t), n.size === 0 && a.delete(e);
			};
		}
	};
}
var Bo = (0, J.createContext)(null), Vo = (0, J.createContext)(null);
function Ho(e, t) {
	return t.includes(e) ? e : t.includes("__document__") ? Ii : null;
}
function Uo() {
	let e = (0, J.useContext)(Fo);
	if (!e) throw Error("useCommentContext must be used within a CommentProvider");
	return e;
}
function Wo() {
	return (0, J.useContext)(Fo);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentRail.js
function Go({ children: e, className: t, style: n, width: r, onWidthChange: i, stacked: a, scrollRef: o, open: s = !0, onOpenChange: c, launcherLabel: l = "Open comments" }) {
	let u = Wo()?.railHeaderActions, d = (0, J.useRef)(null), f = (0, J.useRef)(null), p = (0, J.useRef)(s);
	(0, J.useEffect)(() => {
		p.current && !s && f.current?.focus(), p.current = s;
	}, [s]);
	let [m, _] = Po(), v = h(), [y, b] = (0, J.useState)(960);
	(0, J.useLayoutEffect)(() => {
		let e = d.current?.parentElement;
		if (!e) return;
		let t = () => b(e.clientWidth);
		t();
		let n = typeof ResizeObserver > "u" ? null : new ResizeObserver(t);
		return n?.observe(e), () => n?.disconnect();
	}, []);
	let x = a ?? y < 640, S = Math.max(280, Math.min(640, y - 320)), C = Math.max(280, Math.min(S, r ?? m));
	if (!s && !c) throw Error("A closed comment rail requires onOpenChange to restore it");
	return !s || x && c ? /* @__PURE__ */ (0, Y.jsx)("div", {
		ref: d,
		className: "contents",
		children: s ? /* @__PURE__ */ (0, Y.jsx)(g, {
			open: !0,
			title: "Comments",
			headerSlot: u,
			expandable: !1,
			onClose: () => c?.(!1),
			children: e
		}) : /* @__PURE__ */ (0, Y.jsxs)(ke, {
			ref: f,
			type: "button",
			"aria-label": l,
			title: l,
			onClick: () => c?.(!0),
			style: { zIndex: v },
			className: "fixed bottom-[calc(1rem+env(safe-area-inset-bottom))] right-4 h-12 gap-2 rounded-full px-4 shadow-lg",
			children: [/* @__PURE__ */ (0, Y.jsx)(le, { className: "size-5" }), l]
		})
	}) : /* @__PURE__ */ (0, Y.jsxs)("div", {
		ref: d,
		"data-comment-rail": "",
		className: z("relative flex min-h-0 shrink-0 flex-col border-border bg-background", x ? "w-full border-t" : "border-l", t),
		style: {
			...n,
			...x ? {} : { width: C }
		},
		children: [
			!x && /* @__PURE__ */ (0, Y.jsx)(Ao, {
				orientation: "vertical",
				value: C,
				min: 280,
				max: S,
				pointerFactor: -1,
				label: "Resize comment sidebar",
				className: "left-0",
				onChange: i ?? _
			}),
			u && /* @__PURE__ */ (0, Y.jsxs)("header", {
				className: "flex shrink-0 items-center justify-between gap-2 border-b border-border px-3 py-1.5",
				children: [/* @__PURE__ */ (0, Y.jsx)("span", {
					className: "text-xs font-semibold",
					children: "Comments"
				}), u]
			}),
			/* @__PURE__ */ (0, Y.jsx)("div", {
				ref: o,
				className: "min-h-0 flex-1 overflow-y-auto overscroll-contain",
				"data-comment-rail-scroll": "",
				children: e
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/findings-comments.js
function Ko(e) {
	return `line:${e}`;
}
function qo(e, t) {
	return `L${e}-${t}`;
}
var Jo = /^line:(\d+)$/, Yo = /^L(\d+)-(\d+)$/;
function Xo(e) {
	let t = Jo.exec(e);
	if (!t) throw Error(`file-findings: expected a "line:<n>" anchor, got ${JSON.stringify(e)}`);
	return Number(t[1]);
}
var Zo = (e, t) => {
	if (e === "__document__" || Yo.test(e)) return t.includes(e) ? e : null;
	let n = Xo(e), r = t.flatMap((e) => {
		let t = Yo.exec(e);
		return t ? [{
			anchor: e,
			start: Number(t[1]),
			end: Number(t[2])
		}] : [];
	}), i = r.filter((e) => e.start <= n && n <= e.end).sort((e, t) => e.end - e.start - (t.end - t.start) || t.start - e.start)[0];
	if (i) return i.anchor;
	let a = r.filter((e) => e.start <= n).sort((e, t) => t.start - e.start)[0];
	return a ? a.anchor : t.includes("__document__") ? Ii : null;
}, Qo = {
	statuses: [
		{
			value: "error",
			label: "Error",
			tone: "danger",
			stage: "active",
			unresolved: !0
		},
		{
			value: "warning",
			label: "Warning",
			tone: "warning",
			stage: "active",
			unresolved: !0
		},
		{
			value: "info",
			label: "Info",
			tone: "info",
			stage: "active",
			unresolved: !0
		}
	],
	facets: [{
		key: "severity",
		label: "Severity",
		options: [
			{
				value: "error",
				label: "Error",
				tone: "danger"
			},
			{
				value: "warning",
				label: "Warning",
				tone: "warning"
			},
			{
				value: "info",
				label: "Info",
				tone: "info"
			}
		]
	}, {
		key: "kind",
		label: "Kind",
		options: [{
			value: "lint",
			label: "Lint",
			tone: "neutral"
		}, {
			value: "test",
			label: "Test",
			tone: "neutral"
		}]
	}]
}, $o = "1970-01-01T00:00:00.000Z", es = 6;
function ts(e) {
	return e.map((e, t) => ({
		id: `finding-${String(t).padStart(es, "0")}`,
		body: e.rule ? `${e.message}\n\n\`${e.rule}\`` : e.message,
		createdAt: $o,
		author: {
			name: e.source,
			kind: "agent"
		},
		status: e.severity,
		anchor: Ko(e.line),
		facets: {
			severity: e.severity,
			source: e.source,
			kind: e.kind
		}
	}));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/LazyAnnotatedCode.js
var ns = (0, J.lazy)(() => import("./AnnotatedCode-B1lk521r.js").then((e) => ({ default: e.AnnotatedCode })));
function rs(e) {
	return /* @__PURE__ */ (0, Y.jsx)(J.Suspense, {
		fallback: /* @__PURE__ */ (0, Y.jsxs)("div", {
			className: "flex h-full items-center justify-center p-8 text-sm text-muted-foreground",
			children: [/* @__PURE__ */ (0, Y.jsx)(w, {
				icon: k,
				className: "mr-2 animate-spin"
			}), "Loading editor"]
		}),
		children: /* @__PURE__ */ (0, Y.jsx)(ns, { ...e })
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/mdx-source.js
var is = /^\s{0,3}(`{3,}|~{3,})/, as = /^(import|export)\s/;
function os(e) {
	let t = 0;
	for (let n of e) "{[(".includes(n) ? t += 1 : "}])".includes(n) && --t;
	return t;
}
function ss(e) {
	let t = e.split("\n"), n = t.slice(), r = 0;
	if (t[0] === "---") {
		let e = t.indexOf("---", 1);
		if (e !== -1) for (; r <= e; r += 1) n[r] = "";
	}
	let i = null;
	for (; r < t.length; r += 1) {
		let e = t[r], a = is.exec(e);
		if (i) {
			a && a[1][0] === i[0] && a[1].length >= i.length && (i = null);
			continue;
		}
		if (a) {
			i = a[1];
			continue;
		}
		if (!as.test(e)) continue;
		let o = os(e);
		for (n[r] = ""; o > 0 && r + 1 < t.length;) r += 1, o += os(t[r]), n[r] = "";
	}
	return n.join("\n");
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/table-cell.js
var cs = "[data-source-start]";
function ls(e) {
	let t = e.querySelectorAll("table");
	if (t.length !== 1) return [];
	let n = [...t[0].rows], { sourceStart: r, sourceEnd: i } = e.dataset, a = Number(r);
	return n.length === 0 || t[0].tHead?.rows.length !== 1 || n.length !== Number(i) - a ? [] : n.map((e, t) => ({
		row: e,
		index: t - 1,
		line: t === 0 ? a : a + 1 + t
	}));
}
var us = (e) => (e?.textContent ?? "").replace(/\s+/g, " ").trim();
function ds(e, t) {
	let n = null;
	for (let r = e instanceof Element ? e : e.parentElement; r && r !== t; r = r.parentElement) r.matches(cs) && (n = r);
	return n;
}
var fs = (e) => (e instanceof Element ? e : e.parentElement)?.closest("td, th") ?? null, ps = (e) => [...e[0].row.cells].map((e) => us(e)), ms = (e, t) => e.map((e) => us(e.row.cells[t]));
function hs(e) {
	let t = e.slice(1);
	for (let n = 0; n < e[0].row.cells.length; n++) {
		let e = ms(t, n);
		if (e.every(Boolean) && new Set(e).size === e.length) return n;
	}
}
function gs(e, t) {
	let n = fs(e.startContainer);
	if (!n || n !== fs(e.endContainer) || !t.contains(n)) return null;
	let r = ds(n, t), i = r ? ls(r) : [], a = i.find(({ row: e }) => e === n.parentElement);
	if (!a) return null;
	let o = a.index < 0 ? void 0 : hs(i), s = ps(i);
	return {
		cell: {
			keyColumn: o === void 0 ? "" : s[o],
			key: o === void 0 ? "" : us(a.row.cells[o]),
			column: s[n.cellIndex],
			row: a.index,
			col: n.cellIndex
		},
		line: a.line
	};
}
function _s(e, t) {
	if (!t) return;
	let n = e.flatMap((e, n) => e === t ? [n] : []);
	return n.length === 1 ? n[0] : void 0;
}
function vs(e, t) {
	let n = ls(e);
	if (n.length === 0) return null;
	let [r, ...i] = n, a = ps(n), o = _s(a, t.keyColumn), s = o === void 0 ? void 0 : _s(ms(i, o), t.key), c = t.row < 0 ? r : i[s ?? t.row], l = c?.row.cells[_s(a, t.column) ?? t.col];
	return c && l ? {
		cell: l,
		line: c.line
	} : null;
}
function ys(e) {
	return e.row < 0 && e.column ? `header[${e.column}]` : e.key && e.column ? `row[${e.key}][${e.column}]` : `cell[${e.row}][${e.col}]`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/quote-anchor.js
var bs = "[data-source-start]", xs = /^h([1-6])$/, Ss = 2;
function Cs(e) {
	return `q:${JSON.stringify([
		e.path,
		e.prefix,
		e.quote,
		e.suffix
	])}`;
}
function ws(e) {
	if (!e.startsWith("q:")) throw Error(`not a quote anchor: ${JSON.stringify(e)}`);
	let t = JSON.parse(e.slice(2)), [n, r, i, a] = Array.isArray(t) ? t : [];
	if (!Array.isArray(n) || !n.every((e) => typeof e == "string") || typeof r != "string" || typeof i != "string" || typeof a != "string") throw Error(`malformed quote anchor ${JSON.stringify(e)}`);
	return {
		path: n,
		prefix: r,
		quote: i,
		suffix: a
	};
}
function Ts(e) {
	let t = [];
	return [...e.querySelectorAll(bs)].filter((e) => !e.parentElement?.closest(bs)).map((e) => {
		let n = xs.exec(e.tagName.toLowerCase())?.[1];
		if (n) {
			for (; t.length > 0 && (t.at(-1)?.level ?? 0) >= Number(n);) t.pop();
			let r = Os(e).replace(/\s+/g, " ").trim().slice(0, 200);
			t.push({
				level: Number(n),
				text: r
			});
		}
		return {
			block: e,
			path: t.map((e) => e.text),
			line: Number(e.dataset.sourceStart)
		};
	});
}
var Es = (e) => Ts(e);
function Ds(e) {
	let t = document.createTreeWalker(e, NodeFilter.SHOW_TEXT), n = [];
	for (let e = t.nextNode(); e; e = t.nextNode()) e.parentElement?.closest("[data-comment-author]") || n.push(e);
	return n;
}
function Os(e) {
	return Ds(e).map((e) => e.data).join("");
}
function ks(e, t, n) {
	let r = document.createRange(), i = 0, a = !1;
	for (let o of Ds(e)) {
		if (!a && t < i + o.length && (r.setStart(o, t - i), a = !0), a && n <= i + o.length) return r.setEnd(o, n - i), r;
		i += o.length;
	}
	throw Error(`quote-anchor: offsets ${t}-${n} lie outside the block`);
}
function As(e) {
	return e.trim().split(/\s+/).filter(Boolean).map((e) => e.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")).join("\\s*");
}
function js(e, t, n) {
	let r = n.prefix && t.prefix.trim() ? `(?<=${As(t.prefix)}\\s*)` : "", i = n.suffix && t.suffix.trim() ? `(?=\\s*${As(t.suffix)})` : "", a = RegExp(`${r}${As(t.quote)}${i}`, "g");
	return e.flatMap(({ block: e }) => [...Os(e).matchAll(a)].map((t) => ({
		block: e,
		start: t.index,
		end: t.index + t[0].length
	})));
}
var Ms = (e, t) => e.length === t.length && e.every((e, n) => e === t[n]), Ns = [
	{
		prefix: !0,
		suffix: !0
	},
	{
		prefix: !0,
		suffix: !1
	},
	{
		prefix: !1,
		suffix: !0
	}
];
function Ps(e, t) {
	let n = Es(e), r = n.filter((e) => Ms(e.path, t.path));
	for (let e of Ns) {
		let n = js(r, t, e);
		if (n.length === 1) return ks(n[0].block, n[0].start, n[0].end);
	}
	let i = js(n, t, Ns[0]);
	return i.length === 1 ? ks(i[0].block, i[0].start, i[0].end) : null;
}
function Fs(e, t) {
	let n = Es(e), r = n.find(({ block: e }) => e.contains(t.startContainer) && e.contains(t.endContainer));
	if (!r) return null;
	let i = Os(r.block), a = document.createRange();
	a.setStart(r.block, 0), a.setEnd(t.startContainer, t.startOffset);
	let o = qs(t), s = qs(a).length + (o.length - o.trimStart().length), c = qs(a).length + o.trimEnd().length;
	if (c <= s) return null;
	let l = i.slice(0, s).split(/\s+/).filter(Boolean), u = i.slice(c).split(/\s+/).filter(Boolean), d = n.filter((e) => Ms(e.path, r.path));
	for (let e = Ss;; e++) {
		let t = {
			path: r.path,
			prefix: l.slice(-e).join(" "),
			quote: i.slice(s, c),
			suffix: u.slice(0, e).join(" ")
		}, n = js(d, t, Ns[0]);
		if (n.length === 1 && n[0].block === r.block && n[0].start === s) return t;
		if (e >= l.length && e >= u.length) return null;
	}
}
function Is(e, t) {
	let n = Fs(e, t);
	return n && {
		prefix: n.prefix,
		exact: n.quote,
		suffix: n.suffix
	};
}
var Ls = [...Ns, {
	prefix: !1,
	suffix: !1
}];
function Rs(e, t) {
	return Es(e).flatMap(({ block: e }) => {
		let { sourceStart: n, sourceEnd: r } = e.dataset;
		if (Number(n) > t.end || Number(r) < t.start) return [];
		let i = ls(e);
		return i.length > 0 ? i.filter(({ line: e }) => e >= t.start && e <= t.end).map(({ row: e }) => e) : [e];
	});
}
function zs(e, t) {
	let n = e.map((e) => ({
		block: e,
		path: []
	})), r = {
		path: [],
		prefix: t.prefix,
		quote: t.exact,
		suffix: t.suffix
	};
	for (let e of Ls) {
		let t = js(n, r, e);
		if (t.length === 1) return ks(t[0].block, t[0].start, t[0].end);
		if (t.length > 1) return null;
	}
	return null;
}
function Bs(e, t) {
	return e.exact !== "" && t.join("\n").includes(e.exact);
}
var Vs = /[*_`|>#~]|(?:^|\s)[-+](?=\s)/g;
function Hs(e) {
	return As(e.replace(Vs, " ")).replaceAll("\\s*", "[\\s*_`|>#~]*");
}
function Us(e, t) {
	return Es(e).map(({ block: e }) => {
		let n = Number(e.dataset.sourceStart), r = Number(e.dataset.sourceEnd);
		return {
			block: e,
			first: n,
			last: r,
			text: t.slice(n - 1, r).join("\n")
		};
	});
}
var Ws = (e, t) => [...e.matchAll(new RegExp(t, "g"))];
function Gs(e, t, n) {
	let r = t[n.line - 1]?.slice(n.start, n.end) ?? "";
	if (!r.replace(Vs, " ").trim()) return null;
	let i = Us(e, t).find((e) => n.line >= e.first && n.line <= e.last);
	if (!i) return null;
	let a = t.slice(i.first - 1, n.line - 1).reduce((e, t) => e + t.length + 1, 0) + n.start, o = Ws(i.text, Hs(r)).findIndex((e) => e.index + e[0].length > a && e.index < a + r.length), s = o < 0 ? void 0 : Ws(Os(i.block), As(r.replace(Vs, " ")))[o];
	return s ? Fs(e, ks(i.block, s.index, s.index + s[0].length)) : null;
}
function Ks(e, t, n) {
	let r = Ps(e, n), i = r && Us(e, t).find(({ block: e }) => e.contains(r.startContainer));
	if (!r || !i) return [];
	let a = document.createRange();
	a.setStart(i.block, 0), a.setEnd(r.startContainer, r.startOffset);
	let o = qs(a).length, s = Ws(Os(i.block), As(n.quote)).findIndex((e) => e.index === o), c = s < 0 ? void 0 : Ws(i.text, Hs(n.quote))[s];
	if (!c) return [];
	let l = [], u = 0;
	for (let e = i.first; e <= i.last; e++) {
		let n = t[e - 1] ?? "", r = Math.max(c.index, u) - u, i = Math.min(c.index + c[0].length, u + n.length) - u;
		i > r && l.push({
			line: e,
			start: r,
			end: i
		}), u += n.length + 1;
	}
	return l;
}
function qs(e) {
	let t = e.cloneContents();
	for (let e of t.querySelectorAll("[data-comment-author]")) e.remove();
	return t.textContent ?? "";
}
function Js(e) {
	let t = e.path.at(-1);
	return `${t ? `${t} › ` : ""}“${e.quote}”`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/geometry.js
var Ys = "[data-source-start]";
function Xs(e) {
	return (e instanceof Element ? e : e?.parentElement ?? null)?.closest(Ys) ?? null;
}
function Zs(e, t, n) {
	for (let r of e.querySelectorAll(Ys)) {
		if (Number(r.dataset.sourceStart) > t.end || Number(r.dataset.sourceEnd) < t.start) continue;
		let e = vs(r, n);
		if (e && e.line >= t.start && e.line <= t.end) return e.cell;
	}
	return null;
}
function Qs({ origin: e, markdown: t, anchors: n, mode: r, patchRanges: i }) {
	let a = e.getBoundingClientRect(), o = (e) => ({
		top: e.top - a.top,
		left: e.left - a.left,
		width: e.width,
		height: e.height
	}), s = /* @__PURE__ */ new Map();
	for (let e of t.querySelectorAll(Ys)) {
		let t = qo(Number(e.dataset.sourceStart), Number(e.dataset.sourceEnd));
		s.has(t) || s.set(t, e);
	}
	let c = (e) => {
		let t = document.createRange();
		t.selectNodeContents(e);
		let n = $s([...t.getClientRects()].filter((e) => e.width > 0).map(o));
		return n.length > 0 ? n : [o(e.getBoundingClientRect())];
	}, l = [];
	for (let e of n) {
		if (e.startsWith("q:")) {
			let n = Ps(t, ws(e));
			if (!n) continue;
			let i = [...n.getClientRects()].filter((e) => e.width > 0).map(o), a = Xs(n.startContainer), s = r === "text" ? i : a ? [o(a.getBoundingClientRect())] : [];
			s.length > 0 && l.push({
				anchor: e,
				boxes: s,
				at: i[0]?.top ?? s[0].top
			});
			continue;
		}
		if (e.startsWith("e:")) {
			let n = di(t, e)?.element, r = n && o(n.getBoundingClientRect());
			r && l.push({
				anchor: e,
				boxes: [r],
				at: r.top
			});
			continue;
		}
		if (Di(e)) {
			let n = i?.get(e);
			if (!n) continue;
			let a = r === "text" && n.cell ? Zs(t, n, n.cell) : null, s = a ? [a] : Rs(t, n), u = r === "text" && n.quote ? zs(s, n.quote) : null, d = u ? [...u.getClientRects()].filter((e) => e.width > 0).map(o) : [], f = d.length > 0 ? d : s.flatMap(c);
			f.length > 0 && l.push({
				anchor: e,
				boxes: f,
				at: f[0].top
			});
			continue;
		}
		let n = Zo(e, [...s.keys()]), a = n ? s.get(n) : void 0;
		if (a) {
			let t = c(a);
			l.push({
				anchor: e,
				boxes: t,
				at: t[0].top
			});
		}
	}
	return new Map(l.sort((e, t) => e.at - t.at).map(({ anchor: e, boxes: t }) => [e, t]));
}
function $s(e) {
	let t = [];
	for (let n of [...e].sort((e, t) => e.top - t.top || e.left - t.left)) {
		let e = t.find((e) => n.top < e.top + e.height && n.top + n.height > e.top);
		if (!e) {
			t.push({ ...n });
			continue;
		}
		let r = Math.max(e.left + e.width, n.left + n.width), i = Math.max(e.top + e.height, n.top + n.height);
		e.left = Math.min(e.left, n.left), e.top = Math.min(e.top, n.top), e.width = r - e.left, e.height = i - e.top;
	}
	return t;
}
function ec({ cards: e, focused: t, gap: n = 8 }) {
	let r = [...e].sort((e, t) => e.desired - t.desired || e.order - t.order), i = r.map((e) => e.desired), a = r.findIndex((e) => e.anchor === t);
	if (a >= 0) for (let e = a - 1; e >= 0; e--) i[e] = Math.min(i[e], i[e + 1] - n - r[e].height);
	for (let e = 0; e < r.length; e++) {
		let t = e === 0 ? 0 : i[e - 1] + r[e - 1].height + n;
		i[e] = Math.max(i[e], t);
	}
	return new Map(r.map((e, t) => [e.anchor, i[t]]));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/hooks.js
var tc = 640;
function nc() {
	let [e, t] = (0, J.useState)({}), n = (0, J.useRef)(null), r = (0, J.useRef)(/* @__PURE__ */ new Map());
	(0, J.useEffect)(() => () => n.current?.disconnect(), []);
	let i = () => n.current ??= new ResizeObserver((e) => t((t) => {
		let n = t;
		for (let r of e) {
			let e = r.target, i = e.dataset.cardAnchor ?? "";
			t[i] !== e.offsetHeight && (n = {
				...n,
				[i]: e.offsetHeight
			});
		}
		return n;
	}));
	return {
		heights: e,
		refFor: (e) => {
			let t = r.current.get(e);
			if (!t) {
				let n = null;
				t = (e) => {
					n && i().unobserve(n), n = e, e && i().observe(e);
				}, r.current.set(e, t);
			}
			return t;
		}
	};
}
function rc({ origin: e, markdown: t, anchors: n, mode: r, patchRanges: i, visible: a }) {
	let [o, s] = (0, J.useState)(/* @__PURE__ */ new Map()), [c, l] = (0, J.useState)(0), [u, d] = (0, J.useState)(0);
	return (0, J.useLayoutEffect)(() => {
		let o = e.current, c = t.current;
		if (!o || !c || !a) return;
		let u = () => {
			s(Qs({
				origin: o,
				markdown: c,
				anchors: n,
				mode: r,
				...i ? { patchRanges: i } : {}
			})), l(o.offsetHeight), d(o.offsetWidth);
		};
		u();
		let f = new MutationObserver(u);
		f.observe(c, {
			childList: !0,
			subtree: !0,
			characterData: !0
		});
		let p = new ResizeObserver(u);
		return p.observe(c), () => {
			f.disconnect(), p.disconnect();
		};
	}, [
		e,
		t,
		n,
		r,
		i,
		a
	]), {
		boxes: (0, J.useMemo)(() => {
			let e = new Set(n);
			return new Map([...o].filter(([t]) => e.has(t)));
		}, [o, n]),
		height: c,
		width: u
	};
}
function ic(e) {
	let [t, n] = (0, J.useState)(!1);
	return (0, J.useLayoutEffect)(() => {
		let t = e.current;
		if (!t) return;
		let r = new ResizeObserver(() => n(t.offsetWidth < tc));
		return r.observe(t), () => r.disconnect();
	}, [e]), t;
}
function ac({ markdown: e, anchors: t }) {
	let [n, r] = (0, J.useState)(/* @__PURE__ */ new Map());
	return (0, J.useLayoutEffect)(() => {
		let n = e.current, i = t.filter((e) => e.startsWith("e:"));
		if (!n || i.length === 0) return r((e) => e.size === 0 ? e : /* @__PURE__ */ new Map());
		let a = () => r((e) => {
			let t = new Map(i.map((e) => [e, vi(di(n, e))]));
			return t.size === e.size && [...t].every(([t, n]) => e.get(t) === n) ? e : t;
		});
		a();
		let o = new MutationObserver(a);
		return o.observe(n, {
			childList: !0,
			subtree: !0,
			characterData: !0
		}), () => o.disconnect();
	}, [e, t]), n;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/marks.js
var oc = {
	error: 3,
	warning: 2,
	info: 1
}, sc = {
	error: {
		icon: re,
		tone: "text-red-500",
		stroke: "#ef4444",
		tint: "bg-red-500/10"
	},
	warning: {
		icon: xe,
		tone: "text-amber-500",
		stroke: "#f59e0b",
		tint: "bg-amber-500/10"
	},
	info: {
		icon: Se,
		tone: "text-sky-500",
		stroke: "#0ea5e9",
		tint: "bg-sky-500/10"
	}
};
function cc(e) {
	if (e === "error" || e === "warning" || e === "info") return e;
	throw Error(`lint finding has severity ${JSON.stringify(e)}, expected error, warning or info`);
}
var lc = (e) => `url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='6' height='3' viewBox='0 0 6 3'%3E%3Cpath d='M0 2.5 1.5 0.5 3 2.5 4.5 0.5 6 2.5' fill='none' stroke='${encodeURIComponent(e)}' stroke-width='1'/%3E%3C/svg%3E")`, uc = (e) => ({
	backgroundImage: lc(e),
	backgroundRepeat: "repeat-x",
	backgroundPosition: "bottom",
	backgroundSize: "6px 3px",
	paddingBottom: 2
}), dc = (e, t) => oc[cc(t.severity)] - oc[cc(e.severity)] || e.line - t.line, fc = [
	"error",
	"warning",
	"info"
];
function pc(e) {
	let t = {
		error: 0,
		warning: 0,
		info: 0
	};
	for (let n of e) t[n.severity] += 1;
	return t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/problem-filters.js
function mc() {
	return {
		severity: /* @__PURE__ */ new Map(),
		type: /* @__PURE__ */ new Map()
	};
}
function hc(e) {
	return e.rule || e.source;
}
function gc(e, t) {
	return ue(e.severity, t.severity) && ue(hc(e), t.type);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/ProblemsList.js
var _c = {
	error: "Errors",
	warning: "Warnings",
	info: "Info"
};
function vc(e, t) {
	let n = /* @__PURE__ */ new Map();
	for (let r of e) n.set(t(r), (n.get(t(r)) ?? 0) + 1);
	return n;
}
function yc({ findings: e, shown: t, filters: n, onFiltersChange: r }) {
	let i = vc(e.filter((e) => ue(hc(e), n.type)), (e) => e.severity), a = vc(e.filter((e) => ue(e.severity, n.severity)), hc), o = [.../* @__PURE__ */ new Set([...e.map(hc), ...n.type.keys()])].sort(), s = n.severity.size + n.type.size;
	return /* @__PURE__ */ (0, Y.jsx)("div", {
		className: "border-b border-border p-1 text-xs",
		"data-problem-filters": "",
		children: /* @__PURE__ */ (0, Y.jsx)(D, {
			autoSubmit: !1,
			overflowMode: "wrap",
			leading: /* @__PURE__ */ (0, Y.jsxs)("span", {
				className: "px-1 text-muted-foreground",
				children: [
					t,
					" of ",
					e.length,
					" problems"
				]
			}),
			filters: [{
				key: "severity",
				kind: "multi",
				label: "Severity",
				options: fc.map((e) => ({
					value: e,
					label: _c[e],
					count: i.get(e) ?? 0
				})),
				value: Object.fromEntries(n.severity),
				onChange: (e) => r({
					...n,
					severity: new Map(Object.entries(e))
				})
			}, {
				key: "type",
				kind: "multi",
				label: "Issue Type",
				options: o.map((e) => ({
					value: e,
					label: e,
					count: a.get(e) ?? 0
				})),
				value: Object.fromEntries(n.type),
				onChange: (e) => r({
					...n,
					type: new Map(Object.entries(e))
				})
			}],
			trailing: s > 0 && /* @__PURE__ */ (0, Y.jsx)("button", {
				type: "button",
				className: "text-xs text-muted-foreground hover:text-foreground",
				onClick: () => r(mc()),
				children: "Clear filters"
			})
		})
	});
}
function bc({ source: e, tokens: t, findings: n, filters: r, onFiltersChange: i, onOpen: a, openLabel: o, getFindingActions: s }) {
	let c = (0, J.useMemo)(() => e.split("\n"), [e]), l = (0, J.useMemo)(() => {
		let e = He(n.map((e) => [
			e.workDir,
			e.file,
			e.source,
			e.rule,
			e.line,
			e.column,
			e.endLine,
			e.endColumn,
			e.message,
			e.severity,
			e.kind
		]));
		return n.map((t, n) => ({
			finding: t,
			key: e[n]
		}));
	}, [n]), u = (0, J.useMemo)(() => l.map((e) => e.key), [l]), [d, f] = Ue(u), p = l.filter(({ finding: e }) => gc(e, r)).sort((e, t) => dc(e.finding, t.finding));
	return /* @__PURE__ */ (0, Y.jsxs)(Y.Fragment, { children: [/* @__PURE__ */ (0, Y.jsx)(yc, {
		findings: n,
		shown: p.length,
		filters: r,
		onFiltersChange: i
	}), p.length === 0 ? /* @__PURE__ */ (0, Y.jsx)("p", {
		className: "p-6 text-center text-xs text-muted-foreground",
		children: n.length ? "No problems match the current filters." : "No problems in this file."
	}) : /* @__PURE__ */ (0, Y.jsx)("ul", { children: p.map(({ finding: e, key: n }) => {
		let r = Math.max(1, e.line - 3), i = Math.min(c.length, (e.endLine ?? e.line) + 3);
		return /* @__PURE__ */ (0, Y.jsx)("li", {
			"data-problem-line": e.line,
			children: /* @__PURE__ */ (0, Y.jsx)(Be, {
				message: e.message,
				severity: e.severity,
				metadata: `${e.source} ${e.rule ?? ""}`,
				location: `${e.line}${e.column ? `:${e.column}` : ""}`,
				expanded: d.includes(n),
				onExpandedChange: (e) => f((t) => {
					let r = new Set([...t].filter((e) => l.some((t) => t.key === e)));
					return e ? r.add(n) : r.delete(n), [...r];
				}),
				actions: [
					{
						label: o,
						onSelect: () => a(e)
					},
					{
						label: "Copy description",
						onSelect: () => {
							navigator.clipboard.writeText(e.message);
						}
					},
					...s?.(e) ?? []
				],
				children: e.line > c.length ? /* @__PURE__ */ (0, Y.jsx)("p", {
					role: "alert",
					children: "Source location is outside this file."
				}) : /* @__PURE__ */ (0, Y.jsx)("ol", {
					"data-problem-context": "block",
					className: "overflow-x-auto border-l border-border bg-muted/20 py-1 font-mono text-xs leading-5",
					children: c.slice(r - 1, i).map((n, i) => {
						let a = r + i;
						return /* @__PURE__ */ (0, Y.jsxs)("li", {
							className: "grid min-w-max grid-cols-[2.5rem_1fr] gap-2 pr-2",
							children: [/* @__PURE__ */ (0, Y.jsx)("span", {
								className: "select-none text-right text-muted-foreground",
								children: a
							}), /* @__PURE__ */ (0, Y.jsx)("code", {
								className: "whitespace-pre",
								style: a >= e.line && a <= (e.endLine ?? e.line) ? uc(sc[e.severity].stroke) : void 0,
								children: /* @__PURE__ */ (0, Y.jsx)(we, {
									tokens: t?.[a - 1],
									content: n || " "
								})
							})]
						}, a);
					})
				})
			})
		}, n);
	}) })] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/blame.js
var xc = (e) => /^0+$/.test(e.sha);
function Sc(e, t) {
	let n = e.map((e) => Date.parse(e.commit.date)), r = Math.min(...n), i = Math.max(...n) - r, a = /* @__PURE__ */ new Map();
	return e.forEach((e, o) => {
		let s = e.startLine + e.lineCount - 1;
		if (e.startLine < 1 || e.lineCount < 1 || s > t) throw Error(`blame covers lines ${e.startLine}-${s} but the source has ${t} lines`);
		let c = i > 0 ? (n[o] - r) / i : 1;
		for (let t = e.startLine; t <= s; t++) a.set(t, {
			commit: e.commit,
			first: t === e.startLine,
			recency: c
		});
	}), a;
}
var Cc = 864e5;
function wc(e, t = /* @__PURE__ */ new Date()) {
	let n = Math.floor((t.getTime() - Date.parse(e)) / Cc);
	return n < 1 ? "today" : n < 30 ? `${n}d` : n < 365 ? `${Math.floor(n / 30)}mo` : `${Math.floor(n / 365)}y`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/finding-message.js
function Tc({ message: e, path: t }) {
	let n = t ? `${t}: ` : "";
	return n && e.startsWith(n) ? e.slice(n.length) : e;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/FindingRow.js
function Ec({ finding: e, selected: t, onSelect: n, getFindingActions: r, truncate: i = !1 }) {
	let a = sc[cc(e.severity)];
	return /* @__PURE__ */ (0, Y.jsxs)("span", {
		"data-source-finding": e.line,
		className: z("flex items-center gap-2", i && "h-5"),
		children: [/* @__PURE__ */ (0, Y.jsxs)("button", {
			type: "button",
			"aria-pressed": t,
			onClick: () => n(e),
			className: z("flex min-w-0 flex-1 items-center gap-1.5 text-left font-sans text-[11px] hover:underline aria-pressed:font-semibold aria-pressed:underline", a.tone),
			children: [
				/* @__PURE__ */ (0, Y.jsx)(w, {
					icon: a.icon,
					className: "shrink-0"
				}),
				/* @__PURE__ */ (0, Y.jsx)("span", {
					className: z("text-foreground", i && "min-w-0 truncate"),
					children: Tc(e)
				}),
				/* @__PURE__ */ (0, Y.jsxs)("span", {
					className: "shrink-0 text-muted-foreground",
					children: [
						e.source,
						" ",
						e.rule
					]
				})
			]
		}), r && /* @__PURE__ */ (0, Y.jsx)(be, { items: r(e) })]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/source-marks.js
var Dc = (e) => JSON.parse(e.dataset.sourceComment);
function Oc(e, t, n, r) {
	let i = n.flatMap((e) => e.spans.filter((e) => e.line === t).map((t) => ({
		...t,
		anchor: e.anchor
	}))), a = 0, o = (r ?? []).map((e) => {
		let t = a;
		return a += e.content.length, {
			start: t,
			token: e
		};
	}), s = [.../* @__PURE__ */ new Set([
		0,
		e.length,
		...i.flatMap((e) => [e.start, e.end]),
		...o.map((e) => e.start)
	])].filter((t) => t <= e.length).sort((e, t) => e - t);
	return s.slice(0, -1).map((t, n) => {
		let r = o.filter((e) => e.start <= t).at(-1)?.token;
		return {
			start: t,
			text: e.slice(t, s[n + 1]),
			anchors: i.filter((e) => e.start <= t && e.end > t).map((e) => e.anchor),
			...r ? { token: r } : {}
		};
	});
}
function kc(e) {
	let t = (e) => (e instanceof Element ? e : e.parentElement)?.closest("[data-source-text]"), n = (e, n) => {
		let r = t(e);
		if (!r) return null;
		let i = document.createRange();
		return i.setStart(r, 0), i.setEnd(e, n), {
			line: Number(r.dataset.sourceText),
			column: i.toString().length
		};
	}, r = n(e.startContainer, e.startOffset), i = n(e.endContainer, e.endOffset);
	return r && i ? {
		start: r,
		end: i
	} : null;
}
function Ac(e) {
	let t = kc(e);
	return !t || t.start.line !== t.end.line ? null : {
		line: t.start.line,
		start: t.start.column,
		end: t.end.column
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/SourceView.js
function jc({ blame: e }) {
	if (!e) return /* @__PURE__ */ (0, Y.jsx)("span", {});
	let { commit: t, first: n, recency: r } = e, i = xc(t);
	return /* @__PURE__ */ (0, Y.jsxs)("span", {
		"data-blame-sha": n ? t.sha : void 0,
		title: i ? "Not committed yet" : `${t.sha.slice(0, 12)} · ${t.author} · ${t.date.slice(0, 10)}\n${t.summary}`,
		className: z("relative flex min-w-0 items-start gap-1.5 pl-2 pr-2 font-sans text-[11px] text-muted-foreground", n && "border-t border-border/60"),
		children: [/* @__PURE__ */ (0, Y.jsx)("span", {
			"aria-hidden": !0,
			className: z("absolute inset-y-0 left-0 w-[3px]", i ? "bg-amber-500" : "bg-sky-500"),
			style: { opacity: i ? 1 : .15 + .85 * r }
		}), n && (i ? /* @__PURE__ */ (0, Y.jsx)("span", {
			className: "italic",
			children: "Uncommitted"
		}) : /* @__PURE__ */ (0, Y.jsxs)(Y.Fragment, { children: [
			/* @__PURE__ */ (0, Y.jsx)("span", {
				className: "shrink-0 font-mono text-foreground/70",
				children: t.sha.slice(0, 7)
			}),
			/* @__PURE__ */ (0, Y.jsx)("span", {
				className: "min-w-0 flex-1 truncate",
				children: t.author
			}),
			/* @__PURE__ */ (0, Y.jsx)("span", {
				className: "shrink-0 tabular-nums",
				children: wc(t.date)
			})
		] }))]
	});
}
function Mc({ source: e, tokens: t, blame: n, findings: r, showFindings: i, marks: a, comments: o, selected: s, onSelect: c, onFocus: l, getFindingActions: u }) {
	return /* @__PURE__ */ (0, Y.jsx)("ol", {
		className: "py-2 font-mono text-xs leading-5",
		children: e.split("\n").map((e, d) => {
			let f = d + 1, p = r.filter((e) => e.line === f).sort(dc), m = p[0] ? sc[cc(p[0].severity)] : null, h = a.filter((e) => e.spans.at(-1)?.line === f), g = i || s === Ko(f) ? p : [];
			return /* @__PURE__ */ (0, Y.jsxs)("li", {
				"data-source-line": f,
				className: z("grid pr-3", n ? "grid-cols-[13rem_1.25rem_2.5rem_1fr]" : "grid-cols-[1.25rem_2.5rem_1fr]"),
				children: [
					n && /* @__PURE__ */ (0, Y.jsx)(jc, { blame: n.get(f) }),
					m && !i ? /* @__PURE__ */ (0, Y.jsx)("button", {
						type: "button",
						"data-source-mark": f,
						"aria-label": `${p.length} ${p.length === 1 ? "finding" : "findings"} on line ${f}`,
						"aria-pressed": s === Ko(f),
						onClick: () => s === Ko(f) ? l(null) : c(p[0]),
						className: z("flex h-5 items-center justify-center rounded-sm hover:bg-muted", m.tone),
						children: /* @__PURE__ */ (0, Y.jsx)(w, {
							icon: m.icon,
							className: "text-[13px]"
						})
					}) : /* @__PURE__ */ (0, Y.jsx)("span", {
						className: z("flex h-5 items-center justify-center", m?.tone),
						children: m && /* @__PURE__ */ (0, Y.jsx)(w, {
							icon: m.icon,
							className: "text-[13px]"
						})
					}),
					/* @__PURE__ */ (0, Y.jsx)("span", {
						className: "select-none pr-3 text-right text-muted-foreground tabular-nums",
						children: f
					}),
					/* @__PURE__ */ (0, Y.jsxs)("span", {
						className: "min-w-0 whitespace-pre-wrap break-words",
						children: [
							/* @__PURE__ */ (0, Y.jsx)("span", {
								"data-source-text": f,
								style: m ? uc(m.stroke) : void 0,
								children: e ? Oc(e, f, a, t?.[d]).map((e) => {
									let t = e.token ? Ee(e.token) : void 0;
									return e.anchors.length === 0 ? /* @__PURE__ */ (0, Y.jsx)("span", {
										style: t,
										children: e.text
									}, e.start) : /* @__PURE__ */ (0, Y.jsx)("mark", {
										"data-source-comment": JSON.stringify(e.anchors),
										onClick: () => window.getSelection()?.isCollapsed && l(e.anchors[0]),
										style: t,
										className: z("cursor-pointer rounded-sm text-inherit", e.anchors.includes(s ?? "") ? "bg-amber-300 [[data-theme=dark]_&]:bg-amber-400/50" : "bg-amber-200/60 [[data-theme=dark]_&]:bg-amber-400/25"),
										children: e.text
									}, e.start);
								}) : " "
							}),
							h.map(({ anchor: e }) => {
								let t = Gi(o, e), n = Ui(t)[0];
								return n ? /* @__PURE__ */ (0, Y.jsxs)("button", {
									type: "button",
									"data-source-thread": e,
									onClick: () => l(e),
									className: "flex w-full items-center gap-1.5 text-left font-sans text-[11px] text-amber-600 hover:underline [[data-theme=dark]_&]:text-amber-400",
									children: [
										/* @__PURE__ */ (0, Y.jsx)(Ua, {
											author: n.author ?? null,
											size: "xs",
											bare: !0
										}),
										/* @__PURE__ */ (0, Y.jsx)("span", {
											className: "shrink-0 font-medium text-foreground",
											title: n.author?.name,
											children: zi(n.author)
										}),
										/* @__PURE__ */ (0, Y.jsx)("span", {
											className: "truncate text-muted-foreground",
											children: n.body
										}),
										t.length > 1 && /* @__PURE__ */ (0, Y.jsxs)("span", {
											className: "shrink-0 text-muted-foreground",
											children: [
												"· ",
												t.length - 1,
												" ",
												t.length === 2 ? "reply" : "replies"
											]
										})
									]
								}, e) : null;
							}),
							g.map((e) => /* @__PURE__ */ (0, Y.jsx)(Ec, {
								finding: e,
								selected: s === Ko(e.line),
								onSelect: c,
								getFindingActions: u
							}, `${e.rule}:${e.message}`))
						]
					})
				]
			}, f);
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/source-anchor.js
var Nc = 24, Pc = 60;
function Fc(e) {
	return `s:${JSON.stringify([
		e.line,
		e.prefix,
		e.quote,
		e.suffix
	])}`;
}
function Ic(e) {
	if (!e.startsWith("s:")) throw Error(`not a source anchor: ${JSON.stringify(e)}`);
	let t = JSON.parse(e.slice(2)), [n, r, i, a] = Array.isArray(t) ? t : [];
	if (!Number.isInteger(n) || n < 1 || typeof r != "string" || typeof i != "string" || typeof a != "string") throw Error(`malformed source anchor ${JSON.stringify(e)}`);
	return {
		line: n,
		prefix: r,
		quote: i,
		suffix: a
	};
}
function Lc(e) {
	let t = [0];
	for (let n = e.indexOf("\n"); n !== -1; n = e.indexOf("\n", n + 1)) t.push(n + 1);
	return t;
}
function Rc(e, t, n) {
	let r = t[n.line - 1];
	if (r === void 0) throw Error(`line ${n.line} is outside the ${t.length}-line source`);
	let i = t[n.line] === void 0 ? e.length : t[n.line] - 1;
	return Math.min(r + n.column, i);
}
function zc(e, t) {
	let n = 1;
	for (; n < e.length && e[n] <= t;) n++;
	return n;
}
function Bc(e, t, n) {
	let r = Lc(e), i = Rc(e, r, t), a = Rc(e, r, n), o = e.slice(i, a);
	return o.trim() ? {
		line: zc(r, i),
		prefix: e.slice(Math.max(0, i - Nc), i),
		quote: o,
		suffix: e.slice(a, a + Nc)
	} : null;
}
function Vc(e, t) {
	let n = t.prefix + t.quote + t.suffix, r = Lc(e), i = null, a = Infinity;
	for (let o = e.indexOf(n); o !== -1; o = e.indexOf(n, o + 1)) {
		let e = o + t.prefix.length, n = Math.abs(zc(r, e) - t.line);
		n < a && (i = e, a = n);
	}
	if (i === null) return [];
	let o = i + t.quote.length, s = [];
	for (let t = zc(r, i); t <= r.length && r[t - 1] < o; t++) {
		let n = r[t - 1], a = r[t] === void 0 ? e.length : r[t] - 1, c = {
			line: t,
			start: Math.max(i, n) - n,
			end: Math.min(o, a) - n
		};
		c.end > c.start && s.push(c);
	}
	return s;
}
function Hc(e) {
	let t = e.quote.replace(/\s+/g, " ").trim();
	return `Line ${e.line} · “${t.length > Pc ? `${t.slice(0, Pc)}…` : t}”`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/InlineThread.js
var Uc = 340, Wc = 6;
function Gc({ anchor: e, label: t, boxes: n, containerWidth: r, thread: i, config: a, callbacks: o, pinned: s, onPin: c, onClose: l, onPointerEnter: u, onPointerLeave: d, seamless: f = !1, renderRootDetails: p, detailOptions: m }) {
	(0, J.useEffect)(() => {
		let e = (e) => e.key === "Escape" && l();
		return window.addEventListener("keydown", e), () => window.removeEventListener("keydown", e);
	}, [l]);
	let h = n[0], g = n.at(-1);
	if (!h || !g) return null;
	let _ = Math.min(Uc, r), v = Math.max(0, Math.min(h.left, r - _)), y = !!o.onCreate;
	return /* @__PURE__ */ (0, Y.jsxs)("div", {
		"data-inline-thread": e,
		role: "dialog",
		"aria-label": `Comments on ${t}`,
		onMouseEnter: u,
		onMouseLeave: d,
		onMouseDown: c,
		className: z("absolute z-30 bg-card", f ? "rounded-md font-sans shadow-[0_4px_16px_rgba(0,0,0,0.12)] ring-1 ring-border/60" : "rounded-lg border shadow-lg", !f && (s ? "border-primary/50" : "border-border")),
		style: {
			top: g.top + g.height + (f ? 2 : Wc),
			left: v,
			width: _
		},
		children: [!f && /* @__PURE__ */ (0, Y.jsxs)("div", {
			className: "flex items-center gap-1 border-b border-border px-2 py-1 text-[11px] text-muted-foreground",
			children: [
				/* @__PURE__ */ (0, Y.jsx)("span", {
					className: "min-w-0 flex-1 truncate",
					children: t
				}),
				!s && /* @__PURE__ */ (0, Y.jsx)("span", { children: "click to pin" }),
				/* @__PURE__ */ (0, Y.jsx)("button", {
					type: "button",
					"aria-label": "Close comments",
					onClick: l,
					className: "rounded p-0.5 hover:bg-muted hover:text-foreground [@media(pointer:coarse)]:min-h-11 [@media(pointer:coarse)]:min-w-11",
					children: /* @__PURE__ */ (0, Y.jsx)(w, {
						icon: x,
						className: "text-xs"
					})
				})
			]
		}), /* @__PURE__ */ (0, Y.jsx)("div", {
			className: "max-h-[360px] overflow-y-auto",
			children: /* @__PURE__ */ (0, Y.jsx)(ko, {
				...m,
				comments: i,
				config: a,
				anchor: e,
				compact: !0,
				defaultExpanded: !0,
				hideComposer: !y || i.length > 0 && !s,
				autoFocusComposer: i.length === 0,
				composerPlaceholder: i.length > 0 ? "Add another comment…" : "Add a comment…",
				...o,
				...p ? { renderRootDetails: p } : {}
			})
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/InlineAuthors.js
function Kc({ markdown: e, comments: t, focused: n, onFocus: r }) {
	let [i, a] = (0, J.useState)(/* @__PURE__ */ new Map());
	(0, J.useLayoutEffect)(() => {
		let n = e.current;
		if (!n) return;
		let r = /* @__PURE__ */ new Map(), i = () => {
			let e = !1;
			for (let i of Ui(t)) {
				let t = i.anchor;
				if (!t?.startsWith("q:") || r.get(i.id)?.isConnected) continue;
				let a = Ps(n, ws(t));
				if (!a) continue;
				let o = document.createElement("span");
				o.dataset.commentAuthor = i.id, o.className = "ml-1 inline-flex max-w-full align-middle leading-none", o.contentEditable = "false", a.collapse(!1), a.insertNode(o), r.set(i.id, o), e = !0;
			}
			e && a(new Map(r));
		};
		i();
		let o = new MutationObserver(i);
		return o.observe(n, {
			childList: !0,
			subtree: !0
		}), () => {
			o.disconnect();
			for (let e of r.values()) e.remove();
		};
	}, [e, t]);
	let o = Wi(t);
	return Ui(t).map((e) => {
		let t = i.get(e.id), a = e.anchor;
		if (!t || !a) return null;
		let s = o.get(e.id)?.length ?? 0;
		return (0, ya.createPortal)(/* @__PURE__ */ (0, Y.jsxs)("button", {
			type: "button",
			"aria-label": `Open comment by ${zi(e.author ?? null)}`,
			"aria-pressed": n === a,
			title: e.body,
			className: z("inline-flex max-w-[min(40ch,100%)] items-center gap-1 rounded-full border border-border bg-muted py-px pl-px pr-2 text-xs font-normal text-muted-foreground ring-offset-background hover:text-foreground hover:ring-2 hover:ring-primary/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary", n === a && "text-foreground ring-2 ring-primary"),
			onClick: () => r(a),
			children: [
				/* @__PURE__ */ (0, Y.jsx)(Ua, {
					author: e.author ?? null,
					size: "xs",
					bare: !0
				}),
				/* @__PURE__ */ (0, Y.jsx)("span", {
					className: "truncate",
					children: Xi(e.body)
				}),
				s > 0 && /* @__PURE__ */ (0, Y.jsxs)("span", {
					className: "shrink-0 tabular-nums",
					children: ["· ", s]
				})
			]
		}), t, e.id);
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentDraftCard.js
function qc({ label: e, onDiscard: t, onCreate: n, ...r }) {
	let [i, o] = (0, J.useState)(!1), s = (0, J.useRef)(!1), c = qt(), l = () => {
		s.current || (r.anchor && c(r.anchor), t());
	};
	return a(!0, l), /* @__PURE__ */ (0, Y.jsxs)(Y.Fragment, { children: [/* @__PURE__ */ (0, Y.jsxs)("div", {
		className: "flex items-center gap-1 border-b border-border px-2 py-1 text-[11px] text-muted-foreground",
		children: [
			/* @__PURE__ */ (0, Y.jsx)(w, {
				icon: te,
				className: "text-xs"
			}),
			/* @__PURE__ */ (0, Y.jsx)("span", {
				className: "min-w-0 flex-1 truncate",
				children: e
			}),
			/* @__PURE__ */ (0, Y.jsx)("button", {
				type: "button",
				"aria-label": "Discard comment",
				disabled: i,
				onClick: l,
				className: "rounded p-0.5 hover:bg-muted hover:text-foreground disabled:opacity-40 [@media(pointer:coarse)]:min-h-11 [@media(pointer:coarse)]:min-w-11",
				children: /* @__PURE__ */ (0, Y.jsx)(w, {
					icon: x,
					className: "text-xs"
				})
			})
		]
	}), /* @__PURE__ */ (0, Y.jsx)("div", {
		className: "p-2",
		children: /* @__PURE__ */ (0, Y.jsx)(Ia, {
			...r,
			collapsible: !1,
			autoFocus: !0,
			placeholder: "Add a comment…",
			onCancel: l,
			onCreate: async (e, t) => {
				if (!n) throw Error("Comment creation is not configured");
				s.current = !0, o(!0);
				try {
					t === void 0 ? await n(e) : await n(e, t);
				} finally {
					s.current = !1, o(!1);
				}
			}
		})
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/CommentDraft.js
var Jc = {
	width: 104,
	height: 28
}, Yc = 320, Xc = 190, Zc = 6;
function Qc({ anchor: e, label: t, position: n, containerWidth: r, expanded: i, config: a, onCreate: o, onExpand: s, onClose: c, createActions: l }) {
	let u = n.top - Jc.height - 8, d = n.top >= Xc, f = Math.min(Yc, r), p = Math.max(f / 2, Math.min(n.left, r - f / 2)), m = i ? {
		top: d ? u + Jc.height : n.bottom + Zc,
		left: p,
		width: f,
		transform: `translate(-50%, ${d ? "-100%" : "0"})`
	} : {
		top: u,
		left: n.left,
		width: Jc.width,
		transform: "translate(-50%, 0)"
	};
	return /* @__PURE__ */ (0, Y.jsx)("div", {
		"data-comment-draft": e,
		role: i ? "dialog" : void 0,
		"aria-label": i ? `New comment on ${t}` : void 0,
		onMouseDown: (e) => !i && e.preventDefault(),
		className: z("absolute z-30 overflow-hidden border bg-card shadow-md transition-[top,left,width,transform,border-radius,box-shadow] duration-200 ease-out", i ? "rounded-lg border-primary/50 shadow-lg" : "rounded-full border-border"),
		style: m,
		children: i ? /* @__PURE__ */ (0, Y.jsx)(qc, {
			label: t,
			config: a,
			anchor: e,
			onCreate: o,
			onDiscard: c,
			...l ? { createActions: l } : {}
		}) : /* @__PURE__ */ (0, Y.jsxs)("button", {
			type: "button",
			onClick: s,
			className: "inline-flex w-full items-center justify-center gap-1 px-2.5 text-xs font-medium hover:bg-muted",
			style: { height: Jc.height },
			children: [/* @__PURE__ */ (0, Y.jsx)(w, {
				icon: te,
				className: "text-sm"
			}), "Comment"]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/views.js
var $c = [
	"preview",
	"source",
	"problems"
];
function el(e) {
	return $c.includes(e);
}
var tl = "problems", nl = {
	moved: "warning",
	ambiguous: "warning",
	outdated: "danger",
	orphaned: "danger"
};
function rl({ state: e }) {
	return /* @__PURE__ */ (0, Y.jsx)("span", {
		"data-drift-badge": e,
		className: "inline-flex shrink-0",
		children: /* @__PURE__ */ (0, Y.jsx)(d, {
			tone: nl[e],
			variant: "soft",
			size: "xs",
			clickToCopy: !1,
			children: gi[e]
		})
	});
}
function il({ item: e, retarget: t }) {
	let [n, r] = (0, J.useState)({
		busy: !1,
		error: null
	});
	async function i() {
		r({
			busy: !0,
			error: null
		});
		try {
			let n = await t.pickAnchor(e.anchor);
			if (n) for (let r of e.ids) await (n.quote ? t.onRetarget(r, n.anchor, n.quote) : t.onRetarget(r, n.anchor));
			r({
				busy: !1,
				error: null
			});
		} catch (e) {
			r({
				busy: !1,
				error: `Could not re-anchor: ${e instanceof Error ? e.message : String(e)}`
			});
		}
	}
	return /* @__PURE__ */ (0, Y.jsxs)(Y.Fragment, { children: [/* @__PURE__ */ (0, Y.jsx)(ke, {
		type: "button",
		size: "sm",
		variant: "outline",
		loading: n.busy,
		onClick: () => void i(),
		className: "shrink-0",
		children: "Re-anchor"
	}), n.error && /* @__PURE__ */ (0, Y.jsx)("span", {
		role: "alert",
		className: "basis-full text-[11px] text-destructive",
		children: n.error
	})] });
}
function al({ items: e, retarget: t, onSelect: n, className: r }) {
	return e.length === 0 ? null : /* @__PURE__ */ (0, Y.jsxs)("section", {
		"data-drift-list": "",
		"aria-label": "Comments needing re-anchoring",
		className: z("rounded-md border border-border bg-card", r),
		children: [/* @__PURE__ */ (0, Y.jsxs)("h3", {
			className: "px-2 pt-2 text-xs font-medium text-muted-foreground",
			children: ["Needs re-anchoring · ", e.length]
		}), /* @__PURE__ */ (0, Y.jsx)("ul", {
			className: "space-y-1 p-2",
			children: e.map((e) => /* @__PURE__ */ (0, Y.jsxs)("li", {
				"data-drift-item": e.anchor,
				"data-drift-state": e.drift.state,
				className: "flex flex-wrap items-center gap-2 rounded-md px-1 py-1 text-xs",
				children: [
					/* @__PURE__ */ (0, Y.jsx)(rl, { state: e.drift.state }),
					n ? /* @__PURE__ */ (0, Y.jsx)("button", {
						type: "button",
						onClick: () => n(e),
						className: "min-w-0 flex-1 truncate text-left font-medium hover:underline",
						children: e.label
					}) : /* @__PURE__ */ (0, Y.jsx)("span", {
						className: "min-w-0 flex-1 truncate font-medium",
						children: e.label
					}),
					t && e.drift.reanchor !== !1 && /* @__PURE__ */ (0, Y.jsx)(il, {
						item: e,
						retarget: t
					}),
					e.drift.note && /* @__PURE__ */ (0, Y.jsx)("p", {
						"data-drift-note": "",
						className: "basis-full text-[11px] text-muted-foreground",
						children: e.drift.note
					})
				]
			}, e.anchor))
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/FileThreads.js
function ol({ entries: e, drafting: t, config: n, callbacks: r, options: i, renderRootDetails: a, composerActions: o, retarget: c, onCreate: l, onDiscardDraft: d }) {
	let [f, p] = (0, J.useState)(!1);
	return e.length === 0 && !t ? null : /* @__PURE__ */ (0, Y.jsxs)("section", {
		"data-file-threads": "",
		"aria-label": "File comments",
		className: "shrink-0 rounded-md border border-border bg-card",
		children: [/* @__PURE__ */ (0, Y.jsxs)("button", {
			type: "button",
			"aria-expanded": !f,
			onClick: () => p((e) => !e),
			className: "flex w-full items-center gap-1 px-2 py-1 text-left text-xs font-medium text-muted-foreground hover:text-foreground",
			children: [
				/* @__PURE__ */ (0, Y.jsx)(w, { icon: f ? s : u }),
				"File comments · ",
				e.length
			]
		}), !f && /* @__PURE__ */ (0, Y.jsxs)("div", {
			className: "max-h-72 space-y-2 overflow-y-auto border-t border-border p-2",
			children: [t && /* @__PURE__ */ (0, Y.jsx)("div", {
				className: "rounded-lg border border-primary/50 bg-card",
				children: /* @__PURE__ */ (0, Y.jsx)(sl, {
					config: n,
					composerActions: o,
					onCreate: l,
					onDiscard: d
				})
			}), e.map((e) => /* @__PURE__ */ (0, Y.jsx)("div", {
				"data-file-thread": e.anchor,
				className: "rounded-lg border border-border bg-card",
				children: /* @__PURE__ */ (0, Y.jsx)(cl, {
					entry: e,
					config: n,
					callbacks: r,
					options: i,
					renderRootDetails: a,
					retarget: c
				})
			}, e.anchor))]
		})]
	});
}
function sl({ config: e, composerActions: t, onCreate: n, onDiscard: r }) {
	return /* @__PURE__ */ (0, Y.jsx)(qc, {
		label: "Comment on file",
		anchor: Ii,
		config: e,
		onCreate: n,
		onDiscard: r,
		...t ? { createActions: t } : {}
	});
}
function cl({ entry: { anchor: e, label: t, drift: n, note: r, thread: i }, config: a, callbacks: o, options: s, renderRootDetails: c, retarget: l, defaultExpanded: u = !0 }) {
	return /* @__PURE__ */ (0, Y.jsxs)(Y.Fragment, { children: [/* @__PURE__ */ (0, Y.jsxs)("div", {
		className: "flex flex-wrap items-center gap-2 px-2 pt-2 text-[11px] text-muted-foreground",
		children: [
			n && /* @__PURE__ */ (0, Y.jsx)(rl, { state: n }),
			/* @__PURE__ */ (0, Y.jsx)("span", {
				className: "font-medium",
				children: t
			}),
			r && /* @__PURE__ */ (0, Y.jsxs)("span", {
				className: "min-w-0 flex-1",
				children: [" — ", r]
			}),
			n && l && /* @__PURE__ */ (0, Y.jsx)(il, {
				item: {
					ids: Ui(i).map((e) => e.id),
					anchor: e,
					label: t,
					drift: { state: n }
				},
				retarget: l
			})
		]
	}), /* @__PURE__ */ (0, Y.jsx)(ko, {
		...s,
		comments: i,
		config: a,
		anchor: e,
		compact: !0,
		defaultExpanded: u,
		hideComposer: i.length > 0,
		composerPlaceholder: "Add a comment…",
		...o,
		...c ? { renderRootDetails: c } : {}
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/EditThreads.js
function ll({ entries: e, draft: t, focused: n, config: r, callbacks: i, options: a, renderRootDetails: o, composerActions: s, onFocus: c, onCreate: l, onDiscardDraft: u, files: d }) {
	let f = (0, J.useRef)(null);
	return (0, J.useEffect)(() => {
		[...f.current?.querySelectorAll("[data-card-anchor]") ?? []].find((e) => e.dataset.cardAnchor === n)?.scrollIntoView?.({ block: "nearest" });
	}, [n]), e.length === 0 && !t && !d?.drafting && !d?.entries.length ? null : /* @__PURE__ */ (0, Y.jsxs)("aside", {
		ref: f,
		"data-edit-threads": "",
		"aria-label": "Comments on the source",
		className: "w-80 shrink-0 space-y-2 overflow-y-auto border-l border-border p-2",
		children: [
			t && /* @__PURE__ */ (0, Y.jsx)("div", {
				"data-comment-draft": t.anchor,
				className: "rounded-lg border border-primary/50 bg-card shadow-lg",
				children: /* @__PURE__ */ (0, Y.jsx)(qc, {
					label: t.label,
					anchor: t.anchor,
					config: r,
					onCreate: l,
					onDiscard: u,
					...s ? { createActions: s } : {}
				})
			}),
			d?.drafting && /* @__PURE__ */ (0, Y.jsx)("div", {
				"data-comment-draft": "__document__",
				className: "rounded-lg border border-primary/50 bg-card shadow-lg",
				children: /* @__PURE__ */ (0, Y.jsx)(sl, {
					config: r,
					composerActions: s,
					onCreate: d.onCreate,
					onDiscard: d.onDiscardDraft
				})
			}),
			d?.entries.map((e) => /* @__PURE__ */ (0, Y.jsx)("div", {
				"data-card-anchor": e.anchor,
				"data-file-thread": e.anchor,
				className: z("rounded-lg border bg-card", e.anchor === n ? "border-primary/50 shadow-lg" : "border-border shadow-sm"),
				children: /* @__PURE__ */ (0, Y.jsx)(cl, {
					entry: e,
					config: r,
					callbacks: i,
					options: a,
					renderRootDetails: o
				})
			}, e.anchor)),
			e.map((e) => /* @__PURE__ */ (0, Y.jsxs)("div", {
				"data-card-anchor": e.anchor,
				onClick: () => c(e),
				className: z("rounded-lg border bg-card", e.anchor === n ? "border-primary/50 shadow-lg" : "border-border shadow-sm"),
				children: [/* @__PURE__ */ (0, Y.jsx)("div", {
					className: "truncate px-2 pt-2 text-[11px] text-muted-foreground",
					children: e.label
				}), /* @__PURE__ */ (0, Y.jsx)(ko, {
					...a,
					comments: e.thread,
					config: r,
					anchor: e.anchor,
					compact: !0,
					defaultExpanded: e.anchor === n,
					hideComposer: e.thread.length > 0,
					composerPlaceholder: "Add a comment…",
					...i,
					...o ? { renderRootDetails: o } : {}
				})]
			}, e.anchor))
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/patch-comments.js
function ul(e, t) {
	return new Map(t.filter(Di).map((t) => {
		let n = ki(t);
		return [t, {
			anchor: t,
			patch: n,
			match: ji(e, n)
		}];
	}));
}
var dl = ({ quote: e, cell: t }) => ({
	...e ? { quote: e } : {},
	...t ? { cell: t } : {}
});
function fl(e, t = /* @__PURE__ */ new Map()) {
	let n = /* @__PURE__ */ new Map();
	for (let { anchor: r, match: i } of e.values()) i.state === "matched" && n.set(r, {
		start: i.startLine,
		end: i.endLine,
		...dl(t.get(r) ?? {})
	});
	return n;
}
function pl(e, t) {
	let n = e.split("\n");
	return [...fl(t)].map(([e, { start: t, end: r }]) => ({
		anchor: e,
		spans: Array.from({ length: r - t + 1 }, (e, r) => ({
			line: t + r,
			start: 0,
			end: n[t + r - 1]?.length ?? 0
		}))
	}));
}
function ml({ patch: e, match: t }) {
	return t.state === "matched" ? Ai({
		...e,
		startLine: t.startLine,
		endLine: t.endLine
	}) : `${t.state === "outdated" ? "Outdated" : "Ambiguous"} · ${Ai(e)}`;
}
function hl({ raw: e, lines: t, quote: n, cell: r }) {
	if (r && t.startLine !== t.endLine) throw Error(`a table cell lies on one line, not lines ${t.startLine}-${t.endLine}`);
	let i = wi(e, t.startLine, t.endLine);
	return {
		anchor: Oi(i),
		label: r ? ys(r) : Ai(i),
		...n && Bs(n, i.lines) ? { quote: n } : {},
		...r ? { cell: r } : {}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/annotation-screenshot.js
var gl, _l, vl, yl = 0, bl = 1e4;
function xl(e) {
	e.getTracks().forEach((e) => e.stop());
}
function Sl() {
	let e = navigator.mediaDevices;
	if (vl ??= crypto.randomUUID(), !e.setCaptureHandleConfig) throw Error("browser does not support capture handles");
	return e.setCaptureHandleConfig({
		handle: vl,
		exposeOrigin: !1,
		permittedOrigins: [window.location.origin]
	}), navigator.mediaDevices.getDisplayMedia({
		video: { displaySurface: "browser" },
		audio: !1,
		preferCurrentTab: !0,
		selfBrowserSurface: "include",
		monitorTypeSurfaces: "exclude"
	});
}
function Cl(e) {
	let t = e.getVideoTracks()[0];
	return t?.readyState === "live" && t.getSettings().displaySurface === "browser" && t.getCaptureHandle?.()?.handle === vl;
}
function wl(e) {
	let t = e.getVideoTracks()[0];
	if (!t || t.readyState !== "live") throw Error("selected display stream has no live video track");
	if (!Cl(e)) throw Error("select this tab to capture a playground element");
}
function Tl(e) {
	try {
		wl(e);
	} catch (t) {
		throw xl(e), t;
	}
	return gl = e, e.getTracks().forEach((t) => {
		t.addEventListener("ended", () => {
			gl === e && (gl = void 0);
		}, { once: !0 });
	}), e;
}
function El() {
	if (gl && Cl(gl)) return Promise.resolve(gl);
	if (gl && xl(gl), gl = void 0, _l) return _l;
	let e = yl, t = Sl().then((t) => {
		if (e !== yl) throw xl(t), Error("Screenshot capture session was closed");
		return Tl(t);
	});
	return _l = t, t.then(() => {
		_l === t && (_l = void 0);
	}, () => {
		_l === t && (_l = void 0);
	}), t;
}
function Dl() {
	return new Promise((e) => {
		requestAnimationFrame(() => requestAnimationFrame(() => e()));
	});
}
function Ol(e, t) {
	let n = "rect" in t ? t.rect : t.getBoundingClientRect();
	if (!("rect" in t ? t.isLive() : t.isConnected) || !Object.values({
		x: n.x,
		y: n.y,
		width: n.width,
		height: n.height
	}).every(Number.isFinite) || n.width <= 0 || n.height <= 0) throw Error("selected element is no longer visible");
	if (!e.videoWidth || !e.videoHeight) throw Error("captured tab has no video frame");
	let r = e.videoWidth / window.innerWidth, i = e.videoHeight / window.innerHeight;
	if (!Number.isFinite(r) || !Number.isFinite(i) || Math.abs(r - i) > Math.max(r, i) * .02) throw Error("captured tab has invalid viewport dimensions");
	let a = Math.max(0, Math.floor(n.x * r)), o = Math.max(0, Math.floor(n.y * i)), s = Math.min(e.videoWidth, Math.ceil((n.x + n.width) * r)), c = Math.min(e.videoHeight, Math.ceil((n.y + n.height) * i));
	if (s <= a || c <= o) throw Error("selected element is outside the captured viewport");
	return {
		x: a,
		y: o,
		width: s - a,
		height: c - o
	};
}
async function kl(e, t) {
	let n = document.createElement("video");
	n.muted = !0, n.playsInline = !0, n.srcObject = e;
	try {
		await n.play(), await Dl();
		let e = Ol(n, t), r = document.createElement("canvas");
		r.width = e.width, r.height = e.height;
		let i = r.getContext("2d");
		if (!i) throw Error("browser could not create a screenshot canvas");
		i.drawImage(n, e.x, e.y, e.width, e.height, 0, 0, r.width, r.height);
		let a = await new Promise((e, t) => {
			r.toBlob((n) => n ? e(n) : t(/* @__PURE__ */ Error("PNG encoding failed")), "image/png");
		});
		return await new Promise((e, t) => {
			let n = new FileReader();
			n.onerror = () => t(/* @__PURE__ */ Error("PNG serialization failed")), n.onload = () => e(String(n.result)), n.readAsDataURL(a);
		});
	} finally {
		n.pause(), n.srcObject = null;
	}
}
function Al(e) {
	return e instanceof DOMException && ["NotAllowedError", "AbortError"].includes(e.name) ? "cancelled" : "failed";
}
function jl() {
	let e = navigator.mediaDevices;
	return !!(e?.getDisplayMedia && e.setCaptureHandleConfig && crypto.randomUUID);
}
async function Ml(e) {
	if (!jl()) return {
		status: "unavailable",
		reason: "unsupported"
	};
	try {
		let t = await El();
		try {
			wl(t);
		} catch (e) {
			throw gl === t && (gl = void 0), xl(t), e;
		}
		let n = t.getVideoTracks()[0];
		if (!n) throw Error("selected display stream has no video track");
		let r = n.clone(), i = new MediaStream([r]), a;
		try {
			let n = kl(i, e), r = new Promise((e, n) => {
				a = setTimeout(() => {
					gl === t && (gl = void 0), xl(t), n(/* @__PURE__ */ Error("screenshot capture timed out"));
				}, bl);
			});
			return {
				status: "captured",
				dataUrl: await Promise.race([n, r])
			};
		} finally {
			clearTimeout(a), r.stop();
		}
	} catch (e) {
		return {
			status: "unavailable",
			reason: Al(e)
		};
	}
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/post-actions.js
var Nl = "screenshot";
function Pl({ host: e, screenshot: t }) {
	if (!t || !jl()) return e;
	if (e?.some((e) => e.id === "screenshot")) throw Error(`FileReview: the create action id "${Nl}" is reserved for "Post with screenshot"`);
	return [...e ?? [{
		id: "post",
		label: "Post comment"
	}], {
		id: Nl,
		label: "Post with screenshot"
	}];
}
async function Fl({ onCreate: e, input: t, action: n, hostActions: r, region: i }) {
	return n === "screenshot" ? e({
		...t,
		screenshot: await Ml(i())
	}) : n === void 0 || n === "post" && !r?.length ? e(t) : e(t, n);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/selection-lines.js
var Il = "[data-source-start]";
function Ll(e, t) {
	let n = document.createRange();
	return n.selectNodeContents(t), e.compareBoundaryPoints(Range.END_TO_START, n) < 0 && e.compareBoundaryPoints(Range.START_TO_END, n) > 0;
}
function Rl(e, t) {
	let n = [];
	for (let r of t.querySelectorAll(Il)) {
		if (r.parentElement?.closest(Il) || !Ll(e, r)) continue;
		let t = ls(r).filter(({ row: t }) => Ll(e, t));
		t.length > 0 ? n.push(...t.map(({ line: e }) => ({
			startLine: e,
			endLine: e
		}))) : n.push({
			startLine: Number(r.dataset.sourceStart),
			endLine: Number(r.dataset.sourceEnd)
		});
	}
	return n.length === 0 ? null : {
		startLine: Math.min(...n.map((e) => e.startLine)),
		endLine: Math.max(...n.map((e) => e.endLine))
	};
}
function zl(e) {
	let t = kc(e);
	if (!t) return null;
	let { start: n, end: r } = t, i = r.column === 0 && r.line > n.line ? r.line - 1 : r.line;
	return {
		startLine: n.line,
		endLine: i
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-review/FileReview.js
var Bl = { statuses: Li }, Vl = 96, Hl = "file-draft", Ul = 450, Wl = 300, Gl = 16, Kl = [], ql = [], Jl = {}, Yl = [], Xl = Ko(1).replace(/\d+$/, ""), Zl = (e) => e.startsWith(Xl), Ql = {
	top: 0,
	bottom: 0,
	left: 0
}, $l = (e) => /\.(md|mdx|markdown)$/i.test(e), eu = (e) => e.startsWith("q:") || e.startsWith("s:") || e.startsWith("r:"), tu = (e) => ({
	anchor: Cs(e),
	label: Js(e)
});
function nu({ mode: e, active: t }) {
	return e === "block" ? z("border-l-[3px] border-amber-400", t ? "bg-amber-200/50 [[data-theme=dark]_&]:bg-amber-400/20" : "bg-amber-100/30 [[data-theme=dark]_&]:bg-amber-400/5") : z("rounded-sm", t ? "bg-amber-300 [[data-theme=dark]_&]:bg-amber-400/50" : "bg-amber-200/60 [[data-theme=dark]_&]:bg-amber-400/25");
}
function ru({ anchor: e, found: t, placements: n, extras: r, raw: i }) {
	if (e === "__document__") return "File";
	if (e.startsWith("e:")) return t ? "Element" : "Element not found";
	if (e.startsWith("r:")) {
		let t = n.get(e) ?? ul(i, [e]).get(e), a = r.get(e)?.cell;
		return a && t.match.state === "matched" ? ys(a) : ml(t);
	}
	let a = e.startsWith("q:") ? Js(ws(e)) : e.startsWith("s:") ? Hc(Ic(e)) : e.replace("line:", "line ");
	return t ? a : `Text not found · ${a}`;
}
function iu({ anchor: e, placements: t, elements: n }) {
	return Di(e) ? _i(t.get(e)?.match ?? { state: "outdated" }) : e.startsWith("e:") ? n.has(e) ? n.get(e) : "orphaned" : null;
}
var au = /[\p{L}\p{N}'’-]/u;
function ou(e, t) {
	let n = document.caretRangeFromPoint?.(e, t), r = n?.startContainer;
	if (!n || !r || r.nodeType !== Node.TEXT_NODE) return null;
	let i = r.textContent ?? "", a = n.startOffset, o = n.startOffset;
	for (; a > 0 && au.test(i[a - 1]);) a--;
	for (; o < i.length && au.test(i[o]);) o++;
	if (a === o) return null;
	let s = document.createRange();
	return s.setStart(r, a), s.setEnd(r, o), s;
}
function su(e, t) {
	return e ? {
		...e.previewLines === void 0 ? {} : { previewLines: e.previewLines },
		...e.detailTabs ? { detailTabs: e.detailTabs } : {},
		...e.onMaximizedChange ? { onMaximizedChange: e.onMaximizedChange } : {},
		...t && e.createActions ? { createActions: e.createActions } : {},
		...t && e.extraAssignItems ? { extraAssignItems: e.extraAssignItems } : {}
	} : {};
}
var cu = [{
	id: "inline",
	label: "Inline comments"
}, {
	id: "margin",
	label: "Comment sidebar"
}], lu = [{
	id: "line",
	label: "Align to line"
}, {
	id: "stack",
	label: "Stacked list"
}], uu = 48;
function du({ sidebarWidth: e, onSidebarWidthChange: t, resolveUrl: n, path: r, source: i, imageUrl: o, view: s, onViewChange: c, findings: l, problemFilters: u, onProblemFiltersChange: d, comments: h, mode: g = "text", selectToComment: _ = !1, authorFilter: v = !1, layout: y = "margin", onLayoutChange: b, onSourceChange: x, blame: S, line: C, column: T, onLineChange: E, getFindingActions: D, tabs: ee = Yl, toolbar: k, preview: j, className: ne }) {
	let re = l !== void 0, N = l ?? Kl, P = $l(r);
	if (i === void 0 && !o) throw Error(`FileReview: ${r} needs \`source\` unless \`imageUrl\` is set`);
	if (o && P) throw Error(`FileReview: \`imageUrl\` is for image files, got markdown ${r}`);
	let ie = i !== void 0, F = i ?? "";
	for (let e of ee) if (el(e.id)) throw Error(`FileReview: host tab id ${JSON.stringify(e.id)} collides with a built-in tab`);
	let ae = ee.find((e) => e.id === s);
	if (!ae && !el(s)) throw Error(`FileReview: view ${JSON.stringify(s)} is neither a built-in tab nor one of \`tabs\` (${ee.map((e) => e.id).join(", ") || "none"})`);
	if ((s === "source" || s === "problems") && !ie) throw Error(`FileReview: view ${JSON.stringify(s)} needs \`source\`, ${r} is shown as an image only`);
	if (s === "problems" && !re) throw Error("FileReview: view \"problems\" needs `findings`");
	if (s === "problems" && (!u || !d)) throw Error("FileReview: view \"problems\" needs `problemFilters` and `onProblemFiltersChange`");
	if (s === "preview" && !P && !o && !j) throw Error(`FileReview: view "preview" needs a markdown file, got ${r}`);
	let [oe, se] = (0, J.useState)(!1), [ce, le] = (0, J.useState)(!0), [ue, de] = (0, J.useState)(!0), fe = oe && S !== void 0, pe = x !== void 0 && ue && !fe, me = h?.anchoring === "patch", he = h?.targets, ge = h?.items ?? ql, I = h?.callbacks ?? Jl, _e = h?.config ?? Bl, L = (0, J.useMemo)(() => ({
		..._e,
		statuses: [..._e.statuses, ...Qo.statuses],
		facets: [..._e.facets ?? [], ...(Qo.facets ?? []).filter((e) => e.key !== "severity")]
	}), [_e]), ve = _ && !!I.onCreate, R = (0, J.useMemo)(() => r.endsWith(".mdx") ? ss(F) : F, [r, F]), xe = (0, J.useMemo)(() => R.split("\n"), [R]), Se = (0, J.useMemo)(() => fe ? Sc(S, xe.length) : null, [
		fe,
		S,
		xe.length
	]), we = Ae(), Ee = s === "source" && !pe || s === "problems", [De, je] = (0, J.useState)(null);
	(0, J.useEffect)(() => {
		if (!Ee) return;
		let e = !0, t = we === "dark" ? "github-dark" : "github-light";
		return Ce(R, {
			lang: Te(r),
			theme: t
		}).then((t) => e && je({
			source: R,
			lines: t
		})), () => {
			e = !1;
		};
	}, [
		Ee,
		R,
		r,
		we
	]);
	let Me = De?.source === R ? De.lines : null, [Ne, Pe] = X(`file:${r}:align`, "line"), [B, V] = X(`file:${r}:focused`, null), [Fe, Ie] = (0, J.useState)(null), [H, U] = (0, J.useState)(null), [Le, Re] = (0, J.useState)(!1), ze = (0, J.useRef)(null), Be = (0, J.useRef)(null), [Ve, He] = (0, J.useState)(null), Ue = qt(), [We, Ke] = X(`file:${r}:selection`, null);
	(0, J.useEffect)(() => {
		if (H?.expanded && H.surface !== "edit") {
			let { position: e, ...t } = H;
			Ke(t);
		}
	}, [H, Ke]);
	let [qe, Je] = X(`file:${r}:filter`, "all"), [Ye, Xe] = (0, J.useState)(void 0), [Ze, W] = (0, J.useState)(null), Qe = (0, J.useRef)(null), $e = (0, J.useRef)(null), et = (0, J.useRef)(null), tt = (0, J.useRef)(null), nt = (0, J.useRef)(null), rt = (0, J.useRef)(null), it = ic(tt), { heights: at, refFor: ot } = nc(), st = (0, J.useMemo)(() => ts(N), [N]), ct = (0, J.useMemo)(() => [...st, ...ge], [st, ge]), lt = (0, J.useMemo)(() => new Map(st.map((e, t) => [e.id, N[t]])), [st, N]), ut = (0, J.useMemo)(() => new Map(N.map((e, t) => [e, st[t]])), [st, N]), [dt, ft] = (0, J.useState)(null), pt = !!I.onCreate && (L.assignees?.length ?? 0) > 0;
	function mt(e) {
		let t = xe[e.line - 1];
		if (t === void 0) throw Error(`line ${e.line} is outside ${r} (${xe.length} lines)`);
		let n = t.length - t.trimStart().length, i = t.trimEnd().length, a = e.column ? e.column - 1 : n, o = (e.endLine ?? e.line) === e.line && e.endColumn ? e.endColumn - 1 : i, [s, c] = o > a ? [a, o] : [n, i];
		if (P) {
			let t = rt.current && Gs(rt.current, xe, {
				line: e.line,
				start: s,
				end: c
			});
			if (!t) throw Error(`line ${e.line} of ${r} has no rendered text to anchor a thread on`);
			return Cs(t);
		}
		let l = Bc(R, {
			line: e.line,
			column: s
		}, {
			line: e.line,
			column: c
		});
		if (!l) throw Error(`line ${e.line} of ${r} is blank; there is no text to anchor a thread on`);
		return Fc(l);
	}
	let ht = (0, J.useMemo)(() => {
		let e = I.onCreate;
		if (!D && !(pt && e)) return;
		let t = (e, t) => {
			ft(null), Promise.resolve().then(t).catch((t) => ft(`Could not ${e}: ${t instanceof Error ? t.message : String(t)}`));
		};
		return (n) => [...pt && e ? yo({
			comment: ut.get(n),
			config: L,
			onAssign: async (t) => {
				if (!t) throw Error("a finding has no assignee to clear");
				await e({
					body: ut.get(n).body,
					anchor: mt(n),
					assignee: t
				});
			},
			run: t
		}) : [], ...D?.(n) ?? []];
	}, [
		D,
		pt,
		I.onCreate,
		ut,
		L,
		R,
		xe,
		P,
		r
	]), gt = h?.renderRootDetails, G = (0, J.useMemo)(() => {
		if (ht || gt) return (e) => {
			let t = lt.get(e.id);
			return t ? ht ? /* @__PURE__ */ (0, Y.jsx)(be, { items: ht(t) }) : null : gt?.(e) ?? null;
		};
	}, [
		ht,
		gt,
		lt
	]), _t = (0, J.useMemo)(() => su(h, !0), [h]), vt = (0, J.useMemo)(() => su(h, !1), [h]), yt = (0, J.useMemo)(() => ct.filter((e) => e.parentId || qe === "all" || (e.author?.kind ?? "user") === qe), [ct, qe]), K = (0, J.useMemo)(() => ta(yt, L, "active"), [yt, L]), bt = Ui(yt).filter((e) => $i(L, e.status) !== "active").length, xt = !!he?.document, St = (0, J.useMemo)(() => [...new Set(Ui(K).map((e) => e.anchor || (xt ? "__document__" : "")))].filter(Boolean), [K, xt]), Ct = H?.expanded ? H.anchor : We?.anchor ?? null, wt = Ct && !St.includes(Ct) ? Ct : null, Tt = (0, J.useMemo)(() => wt ? [...St, wt] : St, [St, wt]), q = (0, J.useMemo)(() => ul(F, Tt), [F, Tt]), Et = H?.expanded ? H : We, Dt = Et?.quote, Ot = Et?.cell, kt = (0, J.useMemo)(() => {
		let e = /* @__PURE__ */ new Map();
		for (let t of Ui(K)) t.anchor && (t.quote || t.cell) && e.set(t.anchor, dl(t));
		return wt && (Dt || Ot) && e.set(wt, dl({
			quote: Dt,
			cell: Ot
		})), e;
	}, [
		K,
		wt,
		Dt,
		Ot
	]), At = (0, J.useMemo)(() => fl(q, kt), [q, kt]), jt = ac({
		markdown: rt,
		anchors: Tt
	}), Mt = (0, J.useMemo)(() => new Map(St.map((e) => [e, iu({
		anchor: e,
		placements: q,
		elements: jt
	})])), [
		St,
		q,
		jt
	]), Nt = (0, J.useMemo)(() => new Set(St.filter((e) => e === "__document__" || Mt.get(e))), [St, Mt]), Pt = (0, J.useMemo)(() => Tt.filter((e) => !Nt.has(e)), [Tt, Nt]), Ft = (0, J.useMemo)(() => St.filter((e) => !Nt.has(e)), [St, Nt]), It = (0, J.useMemo)(() => St.filter((e) => Nt.has(e)).map((e) => {
		let t = Mt.get(e);
		return {
			anchor: e,
			label: ru({
				anchor: e,
				found: t !== "orphaned",
				placements: q,
				extras: kt,
				raw: F
			}),
			...t ? { drift: t } : {},
			note: t ? xi(t, Di(e) ? "lines" : "element") : null,
			thread: Gi(K, e)
		};
	}), [
		St,
		Nt,
		Mt,
		q,
		kt,
		F,
		K
	]), Lt = (0, J.useMemo)(() => {
		let e = /* @__PURE__ */ new Map();
		for (let t of Ui(K)) {
			if (!t.anchor || !Zl(t.anchor)) continue;
			let n = cc(t.status), r = e.get(t.anchor);
			(!r || oc[n] > oc[r]) && e.set(t.anchor, n);
		}
		return e;
	}, [K]), { boxes: Rt, height: Bt, width: Vt } = rc({
		origin: nt,
		markdown: rt,
		anchors: Pt,
		mode: g,
		patchRanges: At,
		visible: s === "preview"
	});
	(0, J.useEffect)(() => {
		if (H || !We || We.surface !== "preview") return;
		let e = Rt.get(We.anchor)?.[0];
		e && U({
			...We,
			position: {
				top: e.top,
				bottom: e.top + e.height,
				left: e.left + e.width / 2
			}
		});
	}, [
		Rt,
		H,
		We
	]);
	let Ht = (0, J.useRef)(null), [Ut, Wt] = (0, J.useState)(0), [Gt, Kt] = (0, J.useState)([]);
	(0, J.useEffect)(() => {
		if (H || !We || We.surface !== "source" || !Ht.current) return;
		let e = [...Ht.current.querySelectorAll("[data-source-comment]")].find((e) => Dc(e).includes(We.anchor));
		if (!e) return;
		let t = e.getBoundingClientRect(), n = Ht.current.getBoundingClientRect();
		U({
			...We,
			position: {
				top: t.top - n.top,
				bottom: t.bottom - n.top,
				left: t.left - n.left + t.width / 2
			}
		});
	}, [
		H,
		We,
		Gt
	]), (0, J.useLayoutEffect)(() => {
		if (s !== "source" || !Ht.current) return;
		let e = rt.current, t = () => Kt([...Pt.flatMap((t) => t.startsWith("s:") ? [{
			anchor: t,
			spans: Vc(R, Ic(t))
		}] : e && t.startsWith("q:") ? [{
			anchor: t,
			spans: Ks(e, xe, ws(t))
		}] : []).filter((e) => e.spans.length > 0), ...pl(F, q)]);
		t();
		let n = new MutationObserver(t);
		e && n.observe(e, {
			childList: !0,
			subtree: !0,
			characterData: !0
		});
		let r = Ht.current, i = new ResizeObserver(() => Wt(r.offsetWidth));
		return i.observe(r), () => {
			n.disconnect(), i.disconnect();
		};
	}, [
		s,
		Pt,
		R,
		xe,
		pe,
		F,
		q
	]);
	let Jt = (0, J.useRef)(null), Yt = (0, J.useRef)(null), Z = B ?? Fe;
	(0, J.useEffect)(() => () => clearTimeout(Jt.current ?? void 0), []);
	let [Xt, Zt] = (0, J.useState)(null);
	(0, J.useLayoutEffect)(() => {
		let e = Ht.current;
		if (s !== "source" || !e || !Z || !eu(Z)) return Zt(null);
		let t = e.getBoundingClientRect(), n = [...e.querySelectorAll("[data-source-comment]")].filter((e) => Dc(e).includes(Z)).flatMap((e) => [...e.getClientRects()]).map((e) => ({
			top: e.top - t.top,
			left: e.left - t.left,
			width: e.width,
			height: e.height
		}));
		Zt(n.length > 0 ? {
			anchor: Z,
			boxes: n
		} : null);
	}, [
		s,
		Z,
		Gt,
		Ut
	]);
	let Qt = Ze ? Rt.get(Ze)?.[0] : void 0;
	(0, J.useEffect)(() => {
		let e = (it ? Qe : $e).current;
		if (s !== "preview" || !Qt || !e || !nt.current) return;
		let t = nt.current.getBoundingClientRect().top - e.getBoundingClientRect().top + e.scrollTop + Qt.top;
		t >= e.scrollTop && t + Qt.height <= e.scrollTop + e.clientHeight || (e.scrollTop = t - uu), W(null);
	}, [
		s,
		Qt,
		it
	]), (0, J.useEffect)(() => {
		let e = Qe.current;
		if (s !== "source" || !Ze || !e) return;
		let t = q.get(Ze)?.match, n = Zl(Ze) ? Ze.slice(Xl.length) : t?.state === "matched" ? String(t.startLine) : null, r = n ? e.querySelector(`[data-source-line="${n}"]`) : null;
		if (r) {
			let t = r.getBoundingClientRect().top - e.getBoundingClientRect().top + e.scrollTop;
			t >= e.scrollTop && t + r.offsetHeight <= e.scrollTop + e.clientHeight || (e.scrollTop = t - uu);
		}
		W(null);
	}, [
		s,
		Ze,
		q
	]);
	let $t = y === "margin" && !it, en = () => {
		$t && Ne === "line" && et.current && $e.current && (et.current.scrollTop = $e.current.scrollTop);
	};
	(0, J.useEffect)(en, [
		B,
		Ne,
		$t
	]), (0, J.useEffect)(() => {
		let e = et.current;
		if (!$t || Ne !== "stack" || !B || !e) return;
		let t = [...e.querySelectorAll("[data-card-anchor]")].find((e) => e.dataset.cardAnchor === B);
		if (!t) return;
		let n = t.getBoundingClientRect().top - e.getBoundingClientRect().top + e.scrollTop;
		n >= e.scrollTop && n + t.offsetHeight <= e.scrollTop + e.clientHeight || (e.scrollTop = n - uu);
	}, [
		B,
		Ne,
		$t
	]);
	function tn(e) {
		V(e), W(e), Zl(e) && E?.(Number(e.slice(Xl.length)));
	}
	function nn(e) {
		let t = Ko(e.line);
		c(P ? "preview" : "source"), V(t), W(t), P || Xe(e.line), E?.(e.line);
	}
	(0, J.useEffect)(() => {
		if (C === void 0) return;
		let e = Ko(C);
		V(e), W(e), Xe(C);
	}, [C]);
	let rn = Le && !!I.onCreate, an = !!h && P && y === "margin" && s === "preview", on = pe && s === "source" && me, sn = an ? [...rn ? [Hl] : [], ...It.map((e) => e.anchor)] : [], cn = [...sn, ...Ft], ln = [...Rt.keys()], un = ec({
		cards: [...sn.map((e, t) => ({
			anchor: e,
			desired: 0,
			order: t - sn.length,
			height: at[e] ?? Vl
		})), ...Ft.map((e) => ({
			anchor: e,
			desired: Rt.get(e)?.[0]?.top ?? Bt,
			order: Rt.has(e) ? ln.indexOf(e) : ln.length,
			height: at[e] ?? Vl
		}))],
		focused: B
	}), dn = Math.max(Bt, ...cn.map((e) => (un.get(e) ?? 0) + (at[e] ?? Vl))), fn = [...cn].sort((e, t) => (un.get(e) ?? 0) - (un.get(t) ?? 0));
	function pn(e, t) {
		let n = e.currentTarget.getBoundingClientRect(), r = e.clientX - n.left, i = e.clientY - n.top, a = [...Rt].filter(([e, n]) => {
			if (e === wt) return !1;
			if (Zl(e)) {
				let e = n[n.length - 1];
				return r <= Gl && i >= n[0].top && i <= e.top + e.height || t === "click" && n.some((e) => i >= e.top && i <= e.top + e.height && r >= e.left && r <= e.left + e.width);
			}
			return n.some((e) => {
				if (i < e.top || i > e.top + e.height) return !1;
				let n = g === "text";
				return t === "click" || n ? r >= e.left - (n ? 0 : 12) && r <= e.left + e.width : r >= e.left - Gl && r <= e.left;
			});
		}).map(([e]) => e);
		return a.find((e) => e.startsWith("q:")) ?? a[0] ?? null;
	}
	let mn = (e) => e.target.closest("[data-inline-thread], [data-comment-draft], [data-source-thread]") !== null;
	function hn(e, t) {
		if (me) {
			let n = e === "preview" ? rt.current : null, r = n && gs(t, n), i = r ? {
				startLine: r.line,
				endLine: r.line
			} : e === "preview" ? n && Rl(t, n) : zl(t);
			return i ? hl({
				raw: F,
				lines: i,
				quote: n && Is(n, t),
				cell: r?.cell
			}) : null;
		}
		if (!P) {
			let e = kc(t), n = e && Bc(R, e.start, e.end);
			return n ? {
				anchor: Fc(n),
				label: Hc(n)
			} : null;
		}
		if (!rt.current) return null;
		if (e === "preview") {
			let e = Fs(rt.current, t);
			return e && tu(e);
		}
		let n = Ac(t), r = n && Gs(rt.current, xe, n);
		return r && tu(r);
	}
	let gn = (e) => (e === "preview" ? nt : Ht).current;
	function _n(e) {
		!window.getSelection()?.isCollapsed || mn(e) || e.target.closest("button, a") || V(pn(e, "click"));
	}
	function vn(e) {
		e !== Yt.current && (Yt.current = e, clearTimeout(Jt.current ?? void 0), Jt.current = setTimeout(() => Ie(e), e ? Ul : Wl));
	}
	function yn(e) {
		clearTimeout(Jt.current ?? void 0), Yt.current = e;
	}
	function bn() {
		clearTimeout(Jt.current ?? void 0), Yt.current = null, V(null), Ie(null);
	}
	function xn(e) {
		if (mn(e)) return;
		let t = e.buttons !== 0 || !window.getSelection()?.isCollapsed, n = e.target.closest("[data-source-comment]");
		vn(t || !n ? null : Dc(n)[0]);
	}
	function Sn(e) {
		mn(e) || e.target.closest("[data-source-comment], button, a") || B && eu(B) && window.getSelection()?.isCollapsed && bn();
	}
	function Cn(e) {
		y !== "inline" || mn(e) || vn(e.buttons !== 0 || !window.getSelection()?.isCollapsed ? null : pn(e, "hover"));
	}
	function wn(e, t) {
		let n = Be.current?.kind === "text";
		if (!(ve || n) || mn(e) || e.target.closest("[data-comment-author]")) return;
		let r = window.getSelection(), i = r && !r.isCollapsed && r.rangeCount > 0 ? r.getRangeAt(0) : null;
		if (n) {
			let e = i && hn(t, i);
			if (!e) return;
			r?.removeAllRanges(), Fn({
				anchor: e.anchor,
				...e.quote ? { quote: e.quote } : {}
			});
			return;
		}
		let a = i ? hn(t, i) : null;
		if (!i || !a) {
			U((e) => e?.expanded ? e : null);
			return;
		}
		let o = gn(t).getBoundingClientRect(), s = i.getBoundingClientRect();
		U({
			...a,
			position: {
				top: s.top - o.top,
				bottom: s.bottom - o.top,
				left: s.left - o.left + s.width / 2
			},
			expanded: !1,
			surface: t
		});
	}
	function Tn(e, t) {
		if (!ve || mn(e) || e.target.closest("[data-comment-author], button, a")) return;
		let n = window.getSelection(), r = n && !n.isCollapsed && n.rangeCount > 0 ? n.getRangeAt(0) : null, i = r && [...r.getClientRects()].some((t) => e.clientX >= t.left && e.clientX <= t.right && e.clientY >= t.top && e.clientY <= t.bottom), a = i ? r : ou(e.clientX, e.clientY), o = a ? hn(t, a) : null;
		if (!a || !o) return;
		e.preventDefault(), i || (n?.removeAllRanges(), n?.addRange(a));
		let s = gn(t).getBoundingClientRect(), c = a.getBoundingClientRect();
		U({
			...o,
			position: {
				top: c.top - s.top,
				bottom: c.bottom - s.top,
				left: e.clientX - s.left
			},
			expanded: !1,
			surface: t
		});
	}
	function En() {
		U((e) => e && {
			...e,
			expanded: !0
		}), window.getSelection()?.removeAllRanges();
	}
	let Dn = () => {
		H && Ue(H.anchor), ze.current = null, U(null), Ke(null);
	};
	function On(e) {
		let t = e.expanded && e.surface === "preview" ? Rt.get(e.anchor) : void 0, n = t?.[0], r = t?.at(-1);
		return !n || !r ? e.position : {
			top: n.top,
			bottom: r.top + r.height,
			left: n.left + n.width / 2
		};
	}
	let kn = _t.createActions, An = (0, J.useMemo)(() => Pl({
		host: kn,
		screenshot: !!he?.screenshot
	}), [kn, he?.screenshot]);
	function jn(e) {
		let t = ze.current;
		if (t?.isConnected && H?.anchor === e) return t;
		let n = nt.current, r = s === "preview" ? Rt.get(e) : void 0;
		if (n && r && r.length > 0) {
			let e = n.getBoundingClientRect(), t = Math.min(...r.map((e) => e.left)), i = Math.min(...r.map((e) => e.top)), a = Math.max(...r.map((e) => e.left + e.width)), o = Math.max(...r.map((e) => e.top + e.height));
			return {
				rect: {
					x: e.left + t,
					y: e.top + i,
					width: a - t,
					height: o - i
				},
				isLive: () => n.isConnected
			};
		}
		if (!Qe.current) throw Error("FileReview: there is nothing mounted to capture");
		return Qe.current;
	}
	async function Mn(e, t, n) {
		let r = I.onCreate;
		if (!r) throw Error("FileReview: comment creation is not configured");
		await Fl({
			onCreate: r,
			input: t,
			action: n,
			hostActions: kn,
			region: () => jn(e)
		});
	}
	async function Nn(e, t) {
		await Mn(Ii, e, t), Re(!1);
	}
	let Pn = Fi({
		root: nt,
		accepts: (e) => rt.current?.contains(e) ?? !1,
		onPick: (e) => {
			let t = rt.current;
			if (!t || !nt.current) return;
			let n = oi(e, t);
			if (n.length === 0) return Fn(null), ft("Could not use that element: it cannot be told apart from the rest of the page");
			if (Be.current) return Fn({ anchor: ci(n) });
			let r = nt.current.getBoundingClientRect(), i = e.getBoundingClientRect();
			ze.current = e, Re(!1), U({
				anchor: ci(n),
				label: Pi(e),
				position: {
					top: i.top - r.top,
					bottom: i.bottom - r.top,
					left: i.left - r.left + i.width / 2
				},
				expanded: !0,
				surface: "preview"
			});
		}
	});
	function Fn(e) {
		let t = Be.current;
		t && (Be.current = null, He(null), Pn.setPicking(!1), t.resolve(e));
	}
	function In(e) {
		Be.current?.resolve(null);
		let t = e.startsWith("e:") ? "element" : "text";
		return new Promise((e) => {
			Be.current = {
				kind: t,
				resolve: e
			}, He(t), U(null), Re(!1), t === "element" && (c("preview"), Pn.setPicking(!0));
		});
	}
	let Ln = h?.onRetarget ? {
		pickAnchor: In,
		onRetarget: h.onRetarget
	} : void 0;
	a(Ve === "text", () => Fn(null)), (0, J.useEffect)(() => {
		Ve === "element" && !Pn.picking && Fn(null);
	}, [Ve, Pn.picking]), (0, J.useEffect)(() => () => Be.current?.resolve(null), []);
	let Rn = [...he?.element && P ? [{
		label: "Comment on element",
		onSelect: () => {
			c("preview"), Pn.setPicking(!0);
		}
	}] : [], ...he?.document && ie ? [{
		label: "Comment on file",
		onSelect: () => {
			U(null), Re(!0);
		}
	}] : []], zn = (0, J.useMemo)(() => Ft.flatMap((e) => {
		let t = q.get(e);
		return t?.match.state === "matched" ? [{
			anchor: e,
			label: ml(t),
			startLine: t.match.startLine,
			thread: Gi(K, e)
		}] : [];
	}).sort((e, t) => e.startLine - t.startLine), [
		Ft,
		q,
		K
	]), Bn = (0, J.useMemo)(() => {
		if (me && pe) return {
			ranges: zn.map((e) => {
				let t = q.get(e.anchor).match;
				if (t.state !== "matched") throw Error(`FileReview: edit thread ${e.anchor} is not placed`);
				return {
					id: e.anchor,
					startLine: t.startLine,
					endLine: t.endLine
				};
			}),
			onSelect: V,
			...ve ? { onCreate: (e) => U({
				...hl({
					raw: F,
					lines: e
				}),
				position: Ql,
				expanded: !0,
				surface: "edit"
			}) } : {}
		};
	}, [
		me,
		pe,
		zn,
		q,
		ve,
		F,
		V
	]);
	function Vn(e, t) {
		if (!I.onCreate) return null;
		let { anchor: n, label: r } = e;
		return /* @__PURE__ */ (0, Y.jsx)(Qc, {
			anchor: n,
			label: r,
			position: On(e),
			containerWidth: t,
			expanded: e.expanded,
			config: L,
			onExpand: En,
			onClose: Dn,
			...An ? { createActions: An } : {},
			onCreate: async (t, r) => {
				await Mn(n, {
					...t,
					...dl(e)
				}, r), U(null), Ke(null), V(n);
			}
		}, n);
	}
	return /* @__PURE__ */ (0, Y.jsxs)("div", {
		ref: tt,
		"data-file-review": r,
		className: z("flex min-h-0 flex-col gap-2", ne ?? "h-[600px]"),
		children: [
			/* @__PURE__ */ (0, Y.jsxs)("div", {
				className: "flex shrink-0 flex-wrap items-center gap-2 text-xs text-muted-foreground",
				children: [
					k,
					dt && /* @__PURE__ */ (0, Y.jsx)("span", {
						role: "alert",
						className: "text-destructive",
						children: dt
					}),
					(h || re) && /* @__PURE__ */ (0, Y.jsxs)("span", { children: [
						Ui(K).length,
						" open · ",
						bt,
						" resolved (hidden)"
					] }),
					h && y === "inline" && /* @__PURE__ */ (0, Y.jsx)("span", { children: "· hover a highlight to view or reply" }),
					ve && /* @__PURE__ */ (0, Y.jsx)("span", { children: "· select or right-click text to comment" }),
					Pn.picking && !Ve && /* @__PURE__ */ (0, Y.jsx)("span", {
						role: "status",
						children: "· click an element to comment on it, Esc to cancel"
					}),
					Ve && /* @__PURE__ */ (0, Y.jsxs)("span", {
						role: "status",
						children: [
							"· ",
							Ve === "element" ? "click an element" : "select text",
							" to re-anchor, Esc to cancel"
						]
					}),
					v && /* @__PURE__ */ (0, Y.jsx)("div", {
						role: "radiogroup",
						"aria-label": "Authors",
						className: "ml-auto inline-flex rounded-md border border-border p-0.5",
						children: [
							"all",
							"user",
							"agent"
						].map((e) => /* @__PURE__ */ (0, Y.jsx)("button", {
							type: "button",
							role: "radio",
							"aria-checked": qe === e,
							onClick: () => Je(e),
							className: z("rounded px-2 py-0.5 font-medium", qe === e ? "bg-primary text-primary-foreground" : "hover:text-foreground"),
							children: e === "all" ? "All" : e === "user" ? "People" : "Tools"
						}, e))
					})
				]
			}),
			/* @__PURE__ */ (0, Y.jsxs)("div", {
				className: "flex shrink-0 items-center border-b border-border",
				children: [
					/* @__PURE__ */ (0, Y.jsx)(Ge, {
						className: "min-w-0 flex-1 border-b-0",
						value: s,
						onChange: (e) => {
							c(e), U(null);
						},
						tabs: [
							...P || o || j ? [{
								id: "preview",
								label: "Preview",
								icon: O
							}] : [],
							...ie ? [{
								id: "source",
								label: "Source",
								icon: Oe
							}] : [],
							...re && ie ? [{
								id: "problems",
								label: "Problems",
								icon: M,
								count: N.length
							}] : [],
							...ee.map(({ render: e, ...t }) => t)
						]
					}),
					x && ie && s === "source" && /* @__PURE__ */ (0, Y.jsx)("div", {
						role: "group",
						"aria-label": "Source mode",
						className: "mr-1 inline-flex shrink-0 rounded-md border border-border p-0.5 text-xs",
						children: ["edit", "review"].map((e) => /* @__PURE__ */ (0, Y.jsx)("button", {
							type: "button",
							"aria-pressed": pe === (e === "edit"),
							title: e === "edit" ? "Edit the source in the editor" : "Read the source and its comment threads",
							onClick: () => {
								de(e === "edit"), e === "edit" && se(!1);
							},
							className: z("rounded px-2 py-0.5 font-medium", pe === (e === "edit") ? "bg-primary text-primary-foreground" : "hover:text-foreground"),
							children: e === "edit" ? "Edit" : "Review"
						}, e))
					}),
					I.onCreate && Rn.length > 0 && /* @__PURE__ */ (0, Y.jsx)(m, {
						align: "right",
						icon: te,
						label: "Comment",
						hideChevron: !0,
						variant: "ghost",
						size: "sm",
						title: "Comment on an element or the whole file",
						menuLabel: "Comment",
						className: "shrink-0",
						items: Rn
					}),
					re && N.length > 0 && s === "source" && !pe && /* @__PURE__ */ (0, Y.jsxs)(ke, {
						size: "sm",
						variant: ce ? "secondary" : "ghost",
						"aria-pressed": ce,
						title: ce ? "Show only the gutter marks; pick one to read its findings" : "Show each line's findings underneath it",
						onClick: () => le((e) => !e),
						className: "shrink-0 gap-1.5",
						children: [/* @__PURE__ */ (0, Y.jsx)(w, { icon: M }), "Findings"]
					}),
					S && s === "source" && /* @__PURE__ */ (0, Y.jsxs)(ke, {
						size: "sm",
						variant: oe ? "secondary" : "ghost",
						"aria-pressed": oe,
						title: oe ? "Hide who last changed each line" : "Show who last changed each line",
						onClick: () => se((e) => !e),
						className: "shrink-0 gap-1.5",
						children: [/* @__PURE__ */ (0, Y.jsx)(w, { icon: ye }), "Blame"]
					}),
					h && b && P && s !== "problems" && /* @__PURE__ */ (0, Y.jsx)(m, {
						align: "right",
						icon: p,
						hideChevron: !0,
						variant: "ghost",
						size: "sm",
						title: "View options",
						menuLabel: "View options",
						className: "shrink-0",
						items: [...cu.map((e) => ({
							label: e.label,
							group: "Comments",
							icon: f,
							iconClassName: e.id === y ? void 0 : "invisible",
							onSelect: () => b(e.id)
						})), ...y === "margin" ? lu.map((e) => ({
							label: e.label,
							group: "Sidebar cards",
							icon: f,
							iconClassName: e.id === Ne ? void 0 : "invisible",
							onSelect: () => Pe(e.id)
						})) : []]
					})
				]
			}),
			h && !an && !on && /* @__PURE__ */ (0, Y.jsx)(ol, {
				entries: It,
				drafting: rn,
				config: L,
				callbacks: I,
				options: _t,
				renderRootDetails: G,
				composerActions: An,
				retarget: Ln,
				onCreate: Nn,
				onDiscardDraft: () => Re(!1)
			}),
			/* @__PURE__ */ (0, Y.jsxs)("div", {
				ref: Qe,
				className: z("relative min-h-0 flex-1 rounded-md border border-border bg-background", pe && s === "source" ? "overflow-hidden" : "overflow-y-auto"),
				children: [
					ae && /* @__PURE__ */ (0, Y.jsx)("div", {
						"data-file-review-tab": ae.id,
						className: "h-full",
						children: ae.render({
							path: r,
							source: F,
							findings: N,
							...x ? { onSourceChange: x } : {}
						})
					}),
					pe && s === "source" && /* @__PURE__ */ (0, Y.jsxs)("div", {
						className: "flex h-full min-h-0",
						children: [/* @__PURE__ */ (0, Y.jsx)("div", {
							className: "h-full min-w-0 flex-1",
							children: /* @__PURE__ */ (0, Y.jsx)(rs, {
								path: r,
								source: F,
								findings: N,
								line: Ye,
								column: Ye === C ? T : void 0,
								onLineChange: Xe,
								onChange: x,
								inlineFindings: !0,
								sourceComments: Bn
							})
						}), me && /* @__PURE__ */ (0, Y.jsx)(ll, {
							entries: zn,
							draft: H?.surface === "edit" ? H : null,
							focused: B,
							config: L,
							callbacks: I,
							options: _t,
							renderRootDetails: G,
							composerActions: An,
							onFocus: (e) => {
								V(e.anchor), Xe(e.startLine);
							},
							onCreate: async (e, t) => {
								if (!H) throw Error("FileReview: no edit-mode comment is being written");
								await Mn(H.anchor, e, t), V(H.anchor), U(null);
							},
							onDiscardDraft: Dn,
							files: {
								entries: It,
								drafting: rn,
								onCreate: Nn,
								onDiscardDraft: () => Re(!1)
							}
						})]
					}),
					!pe && s === "source" && /* @__PURE__ */ (0, Y.jsxs)("div", {
						ref: Ht,
						className: "relative",
						onMouseUp: (e) => e.button === 0 && wn(e, "source"),
						onContextMenu: (e) => Tn(e, "source"),
						onClick: Sn,
						onMouseMove: xn,
						onMouseLeave: () => vn(null),
						children: [
							/* @__PURE__ */ (0, Y.jsx)(Mc, {
								source: R,
								tokens: Me,
								blame: Se,
								findings: N,
								showFindings: ce,
								marks: Gt,
								comments: K,
								selected: Z ?? Ct,
								onSelect: (e) => {
									V(Ko(e.line)), E?.(e.line);
								},
								getFindingActions: ht,
								onFocus: V
							}),
							H?.surface === "source" && Vn(H, Ut),
							Xt && /* @__PURE__ */ (0, Y.jsx)(Gc, {
								seamless: !0,
								anchor: Xt.anchor,
								label: ru({
									anchor: Xt.anchor,
									found: !0,
									placements: q,
									extras: kt,
									raw: F
								}),
								boxes: Xt.boxes,
								containerWidth: Ut,
								thread: Gi(K, Xt.anchor),
								config: L,
								callbacks: I,
								renderRootDetails: G,
								detailOptions: _t,
								pinned: B === Xt.anchor,
								onPin: () => V(Xt.anchor),
								onClose: bn,
								onPointerEnter: () => yn(Xt.anchor),
								onPointerLeave: () => vn(null)
							}, Xt.anchor)
						]
					}),
					s === "problems" && u && d && /* @__PURE__ */ (0, Y.jsx)(bc, {
						source: R,
						tokens: Me,
						findings: N,
						filters: u,
						onFiltersChange: d,
						onOpen: nn,
						openLabel: P ? "Open in preview" : "Open in source",
						getFindingActions: ht
					}),
					o && s === "preview" && /* @__PURE__ */ (0, Y.jsx)(zt, {
						src: o,
						alt: r,
						className: "h-full"
					}),
					j && /* @__PURE__ */ (0, Y.jsxs)("div", {
						ref: nt,
						className: z("relative h-full", s !== "preview" && "hidden"),
						"data-file-review-preview": "custom",
						children: [
							j({
								path: r,
								source: F,
								findings: N,
								comments: K,
								focusedAnchor: B,
								onSelectElement: (e) => {
									ui(e.anchor), U({
										...e,
										expanded: !0,
										surface: "preview"
									});
								},
								onFocus: V,
								...x ? { onSourceChange: x } : {}
							}),
							H?.surface === "preview" && Vn(H, nt.current?.clientWidth ?? Vt),
							B && /* @__PURE__ */ (0, Y.jsxs)("div", {
								className: "absolute right-2 top-12 z-30 max-h-[80%] w-80 overflow-auto rounded border bg-card p-2 shadow",
								children: [/* @__PURE__ */ (0, Y.jsx)("button", {
									type: "button",
									onClick: () => V(null),
									children: "Close comments"
								}), /* @__PURE__ */ (0, Y.jsx)(ko, {
									comments: Gi(K, B),
									config: L,
									anchor: B,
									...I,
									..._t
								})]
							})
						]
					}),
					P && !j && /* @__PURE__ */ (0, Y.jsxs)("div", {
						className: z("flex", it ? "flex-col gap-4 p-4" : "h-full", s !== "preview" && "hidden"),
						children: [/* @__PURE__ */ (0, Y.jsx)("div", {
							ref: $e,
							onScroll: en,
							className: z("min-w-0 flex-1", !it && "overflow-y-auto p-4"),
							children: /* @__PURE__ */ (0, Y.jsxs)("div", {
								ref: nt,
								className: "relative",
								onMouseUp: (e) => e.button === 0 && wn(e, "preview"),
								onContextMenu: (e) => Tn(e, "preview"),
								onClick: _n,
								onMouseMove: Cn,
								onMouseLeave: () => y === "inline" && vn(null),
								...Pn.rootProps,
								children: [
									Pn.outline,
									[...Rt].flatMap(([e, t]) => {
										let n = e === B || e === Fe || e === Ct;
										if (Zl(e)) {
											let r = Lt.get(e);
											if (!r) throw Error(`lint anchor ${e} has no open finding`);
											let i = sc[r], a = t[0];
											return [/* @__PURE__ */ (0, Y.jsx)("span", {
												"data-lint-rail": r,
												"aria-hidden": !0,
												className: z("pointer-events-none absolute z-20 flex size-4 items-center justify-center rounded-sm", i.tone, n && i.tint),
												style: {
													top: a.top + a.height / 2 - 8,
													left: 0
												},
												children: /* @__PURE__ */ (0, Y.jsx)(w, {
													icon: i.icon,
													className: "text-[13px]"
												})
											}, `${e}:rail`), ...t.map((t, a) => /* @__PURE__ */ (0, Y.jsx)("div", {
												"data-anchor-box": e,
												"data-lint-squiggle": r,
												"aria-hidden": !0,
												className: z("pointer-events-none absolute z-0 transition-colors", n && i.tint),
												style: {
													top: t.top,
													left: t.left,
													width: t.width,
													height: t.height + 3
												},
												children: /* @__PURE__ */ (0, Y.jsx)("span", {
													className: "absolute inset-x-0 bottom-0 h-[3px]",
													style: {
														backgroundImage: lc(i.stroke),
														backgroundRepeat: "repeat-x",
														backgroundSize: "6px 3px"
													}
												})
											}, `${e}:${a}`))];
										}
										return t.map((t, r) => /* @__PURE__ */ (0, Y.jsx)("div", {
											"data-anchor-box": e,
											"aria-hidden": !0,
											className: z("pointer-events-none absolute z-0 transition-colors", nu({
												mode: g,
												active: n
											})),
											style: g === "text" ? {
												top: t.top,
												left: t.left,
												width: t.width,
												height: t.height
											} : {
												top: t.top - 2,
												left: t.left - 10,
												width: t.width + 10,
												height: t.height + 4
											}
										}, `${e}:${r}`));
									}),
									/* @__PURE__ */ (0, Y.jsx)("div", {
										ref: rt,
										"data-annotated-markdown": "",
										className: "relative z-10 pl-4",
										children: /* @__PURE__ */ (0, Y.jsx)(A, {
											sourceBlocks: !0,
											text: R,
											resolveUrl: n
										})
									}),
									h && y === "inline" && /* @__PURE__ */ (0, Y.jsx)(Kc, {
										markdown: rt,
										comments: K,
										focused: B,
										onFocus: V
									}),
									H?.surface === "preview" && Vn(H, Vt),
									y === "inline" && Z && /* @__PURE__ */ (0, Y.jsx)(Gc, {
										anchor: Z,
										label: ru({
											anchor: Z,
											found: !0,
											placements: q,
											extras: kt,
											raw: F
										}),
										boxes: Rt.get(Z) ?? [],
										containerWidth: Vt,
										thread: Gi(K, Z),
										config: L,
										callbacks: Zl(Z) ? Jl : I,
										renderRootDetails: G,
										detailOptions: Zl(Z) ? vt : _t,
										pinned: B === Z,
										onPin: () => V(Z),
										onClose: bn,
										onPointerEnter: () => yn(Z),
										onPointerLeave: () => vn(null)
									}, Z)
								]
							})
						}), y === "margin" && /* @__PURE__ */ (0, Y.jsx)(Go, {
							scrollRef: et,
							stacked: it,
							...e === void 0 ? {} : { width: e },
							...t ? { onWidthChange: t } : {},
							children: /* @__PURE__ */ (0, Y.jsx)("div", {
								"data-comment-sidebar": it ? "below" : Ne,
								className: z("relative mx-2 my-4", (it || Ne === "stack") && "space-y-2"),
								style: $t && Ne === "line" ? { height: dn } : void 0,
								children: fn.map((e) => {
									let t = Gi(K, e), n = e === B, r = $t && Ne === "line" ? { top: un.get(e) ?? 0 } : void 0, i = $t && Ne === "line" && "absolute inset-x-0";
									if (e === Hl) return /* @__PURE__ */ (0, Y.jsx)("div", {
										ref: ot(e),
										"data-comment-draft": "__document__",
										style: r,
										className: z("rounded-lg border border-primary/50 bg-card shadow-lg", i),
										children: /* @__PURE__ */ (0, Y.jsx)(sl, {
											config: L,
											composerActions: An,
											onCreate: Nn,
											onDiscard: () => Re(!1)
										})
									}, e);
									let a = It.find((t) => t.anchor === e);
									return a ? /* @__PURE__ */ (0, Y.jsx)("div", {
										ref: ot(e),
										"data-card-anchor": e,
										"data-file-thread": e,
										onClick: () => V(e),
										style: r,
										className: z("rounded-lg border bg-card", i, n ? "z-10 -translate-x-2 border-primary/50 shadow-lg" : "border-border shadow-sm"),
										children: /* @__PURE__ */ (0, Y.jsx)(cl, {
											entry: a,
											config: L,
											callbacks: I,
											options: _t,
											renderRootDetails: G,
											retarget: Ln
										})
									}, `${e}:${n}`) : /* @__PURE__ */ (0, Y.jsxs)("div", {
										ref: ot(e),
										"data-card-anchor": e,
										onMouseEnter: () => Ie(e),
										onMouseLeave: () => Ie(null),
										onClick: () => tn(e),
										className: z("rounded-lg border bg-card transition-[top,transform] duration-150", $t && Ne === "line" && "absolute inset-x-0", n ? "z-10 -translate-x-2 border-primary/50 shadow-lg" : "border-border shadow-sm"),
										style: $t && Ne === "line" ? { top: un.get(e) ?? 0 } : void 0,
										children: [/* @__PURE__ */ (0, Y.jsx)("div", {
											className: "truncate px-2 pt-2 text-[11px] text-muted-foreground",
											children: ru({
												anchor: e,
												found: Rt.has(e),
												placements: q,
												extras: kt,
												raw: F
											})
										}), /* @__PURE__ */ (0, Y.jsx)(ko, {
											...Zl(e) ? vt : _t,
											comments: t,
											config: L,
											anchor: e,
											compact: !0,
											defaultExpanded: n || Zl(e),
											hideComposer: t.length > 0,
											autoFocusComposer: t.length === 0,
											composerPlaceholder: "Add a comment…",
											...Zl(e) ? Jl : I,
											...G ? { renderRootDetails: G } : {}
										})]
									}, `${e}:${n}`);
								})
							})
						})]
					})
				]
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/file-urls.js
var fu = /\.(png|jpe?g|gif|webp|svg|avif|bmp|ico)$/i, pu = /^[a-z][a-z0-9+.-]*:/i;
function mu(e) {
	return fu.test(e);
}
function hu(e) {
	return mu(e) && !/\.svg$/i.test(e);
}
function gu(e) {
	let t = e.trim();
	if (!t || t.startsWith("/") || t.startsWith("#") || pu.test(t)) return null;
	let n = t.replace(/[?#].*$/s, "");
	if (!n) return null;
	try {
		return decodeURIComponent(n);
	} catch {
		return null;
	}
}
function _u(e) {
	let t = [];
	for (let n of e.split("/")) n && n !== "." && (n === ".." && t.length > 0 && t[t.length - 1] !== ".." ? t.pop() : t.push(n));
	return t.join("/");
}
function vu(e, t) {
	let n = gu(t);
	if (n === null) return null;
	let r = e.file.lastIndexOf("/"), i = r < 0 ? "" : e.file.slice(0, r), a = _u(i ? `${i}/${n}` : n);
	return e.workDir === void 0 ? { file: a } : {
		workDir: e.workDir,
		file: a
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/NodeActions.js
function yu({ items: e, label: t, className: n, variant: r = "header" }) {
	return e.length === 0 ? null : /* @__PURE__ */ (0, Y.jsx)("span", {
		className: z("inline-flex shrink-0", n),
		"data-node-actions": "",
		onClick: (e) => e.stopPropagation(),
		onKeyDown: (e) => e.stopPropagation(),
		children: r === "row" ? /* @__PURE__ */ (0, Y.jsx)(m, {
			align: "right",
			menuLabel: t,
			items: e,
			trigger: /* @__PURE__ */ (0, Y.jsx)("button", {
				type: "button",
				title: t,
				"aria-label": t,
				className: "inline-flex h-5 w-5 items-center justify-center rounded text-muted-foreground hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
				children: /* @__PURE__ */ (0, Y.jsx)(w, {
					icon: T,
					className: "text-sm"
				})
			})
		}) : /* @__PURE__ */ (0, Y.jsx)(m, {
			align: "right",
			icon: p,
			hideChevron: !0,
			variant: "ghost",
			size: "sm",
			title: t,
			menuLabel: t,
			items: e
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/SeverityCounts.js
function bu({ findings: e }) {
	let t = pc(e);
	return /* @__PURE__ */ (0, Y.jsx)("span", {
		className: "flex shrink-0 items-center gap-2 text-xs text-muted-foreground",
		children: fc.filter((e) => t[e] > 0).map((e) => /* @__PURE__ */ (0, Y.jsxs)("span", {
			className: "inline-flex items-center gap-0.5",
			title: `${t[e]} ${e}`,
			children: [/* @__PURE__ */ (0, Y.jsx)(de, { severity: e }), /* @__PURE__ */ (0, Y.jsx)("span", {
				className: "tabular-nums",
				children: t[e]
			})]
		}, e))
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/FolderFindings.js
function xu(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) {
		let e = {
			workDir: n.workDir,
			file: n.file
		}, r = Ve(e), i = t.get(r) ?? {
			ref: e,
			findings: []
		};
		i.findings.push(n), t.set(r, i);
	}
	return [...t.values()].map((e) => ({
		...e,
		findings: e.findings.sort(dc)
	}));
}
function Su({ findings: e, problemFilters: t, onProblemFiltersChange: n, onOpenFile: r, getFindingActions: i }) {
	let a = (0, J.useMemo)(() => e.filter((e) => gc(e, t)), [e, t]), o = (0, J.useMemo)(() => xu(a), [a]);
	return /* @__PURE__ */ (0, Y.jsxs)(Y.Fragment, { children: [/* @__PURE__ */ (0, Y.jsx)(yc, {
		findings: e,
		shown: a.length,
		filters: t,
		onFiltersChange: n
	}), o.length === 0 ? /* @__PURE__ */ (0, Y.jsx)("p", {
		className: "p-6 text-center text-xs text-muted-foreground",
		children: "No problems match the current filters."
	}) : o.map(({ ref: e, findings: t }) => /* @__PURE__ */ (0, Y.jsxs)("section", {
		"data-folder-file": e.file,
		children: [/* @__PURE__ */ (0, Y.jsxs)("button", {
			type: "button",
			onClick: () => r(e),
			title: `Open ${e.file}`,
			className: "flex w-full min-w-0 items-center gap-2 border-b border-border bg-muted/30 px-2 py-1 text-left text-xs font-medium hover:bg-muted",
			children: [
				/* @__PURE__ */ (0, Y.jsx)(w, {
					icon: Oe,
					className: "shrink-0 text-muted-foreground"
				}),
				/* @__PURE__ */ (0, Y.jsx)("span", {
					className: "min-w-0 flex-1 truncate font-mono",
					children: e.file
				}),
				/* @__PURE__ */ (0, Y.jsx)(bu, { findings: t })
			]
		}), /* @__PURE__ */ (0, Y.jsx)("ul", { children: t.map((t, n) => /* @__PURE__ */ (0, Y.jsx)("li", {
			"data-problem-line": t.line,
			children: /* @__PURE__ */ (0, Y.jsx)(Be, {
				message: t.message,
				severity: t.severity,
				metadata: `${t.source} ${t.rule ?? ""}`,
				location: `${t.line}${t.column ? `:${t.column}` : ""}`,
				actions: [
					{
						label: "Open in file",
						onSelect: () => r(e, t.line)
					},
					{
						label: "Copy description",
						onSelect: () => void navigator.clipboard.writeText(t.message)
					},
					...i?.(t) ?? []
				],
				children: null
			})
		}, `${t.line}:${t.column ?? 0}:${n}`)) })]
	}, Ve(e)))] });
}
function Cu({ folder: e, name: t, showPath: n = !0, findings: r, view: i, onViewChange: a, actions: o, tabs: s = [], ...c }) {
	let l = s.find((e) => e.id === i);
	if (!l && i !== "problems") throw Error(`FolderFindings: view ${JSON.stringify(i)} is neither "${tl}" nor one of \`tabs\` (${s.map((e) => e.id).join(", ") || "none"})`);
	return /* @__PURE__ */ (0, Y.jsxs)("div", {
		className: "flex h-full min-h-0 flex-col",
		"data-folder-findings": e.file,
		children: [
			/* @__PURE__ */ (0, Y.jsxs)("div", {
				className: "flex min-w-0 items-center gap-2 border-b border-border px-density-4 py-density-2",
				"data-file-header": "",
				children: [
					n && /* @__PURE__ */ (0, Y.jsx)("span", {
						className: "min-w-0 truncate font-mono text-sm",
						title: e.workDir ? `${e.workDir}/${e.file}` : e.file,
						children: t
					}),
					/* @__PURE__ */ (0, Y.jsx)(bu, { findings: r }),
					/* @__PURE__ */ (0, Y.jsx)("span", { className: "flex-1" }),
					/* @__PURE__ */ (0, Y.jsx)(yu, {
						items: o ?? [],
						label: "Folder actions"
					})
				]
			}),
			/* @__PURE__ */ (0, Y.jsx)(Ge, {
				className: "shrink-0 px-density-2",
				value: i,
				onChange: a,
				tabs: [{
					id: tl,
					label: "Problems",
					icon: M,
					count: r.length
				}, ...s.map(({ render: e, ...t }) => t)]
			}),
			/* @__PURE__ */ (0, Y.jsx)("div", {
				className: "min-h-0 flex-1 overflow-y-auto",
				children: l ? l.render({
					folder: e,
					findings: r
				}) : /* @__PURE__ */ (0, Y.jsx)(Su, {
					findings: r,
					...c
				})
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/FileFindingsView.js
function wu(e) {
	return /\.mdx?$/i.test(e);
}
function Tu(e, t, n) {
	return n.some((t) => t.id === e) ? e : t.raster ? "preview" : e === "source" || e === "problems" ? e : t.markdown || t.image ? "preview" : "source";
}
function Eu({ file: e, url: t, kind: n, fileUrl: r }) {
	let i = n === "image" ? vu(e, t) : null;
	return i ? r(i) : t;
}
function Du({ node: e, selected: t, slots: n, actions: r }) {
	let i = (r, i) => {
		let a = n?.[r];
		return a ? a({
			node: e,
			selected: t,
			default: i
		}) : i;
	}, [a, o] = (0, J.useState)(null), s = e.kind === "folder" ? "Folder actions" : "File actions";
	return /* @__PURE__ */ (0, Y.jsxs)(Y.Fragment, { children: [
		r.length > 0 && /* @__PURE__ */ (0, Y.jsx)("span", {
			hidden: !0,
			ref: (e) => o(e?.parentElement ?? null),
			onClick: (e) => e.stopPropagation(),
			onKeyDown: (e) => e.stopPropagation(),
			children: /* @__PURE__ */ (0, Y.jsx)(_e, {
				contextTarget: a,
				menuLabel: s,
				menuItems: r
			})
		}),
		i("icon", /* @__PURE__ */ (0, Y.jsx)(w, {
			icon: e.kind === "folder" ? ee : mu(e.ref.file) ? ce : Oe,
			className: "shrink-0 text-muted-foreground"
		})),
		i("name", /* @__PURE__ */ (0, Y.jsx)("span", {
			className: z("min-w-0 truncate text-foreground", t ? "font-semibold" : "font-medium"),
			title: e.name,
			children: e.name
		})),
		/* @__PURE__ */ (0, Y.jsx)("span", { className: "flex-1" }),
		i("badges", /* @__PURE__ */ (0, Y.jsx)(bu, { findings: e.findings })),
		/* @__PURE__ */ (0, Y.jsx)(yu, {
			variant: "row",
			items: r,
			label: s
		})
	] });
}
function Ou(e, t) {
	if (!t) return null;
	for (let n of e) {
		if (ze({
			kind: n.kind,
			ref: n.ref
		}, t)) return n;
		let e = Ou(n.children ?? [], t);
		if (e) return e;
	}
	return null;
}
function ku(e, t) {
	let [n, r] = (0, J.useState)(null), i = e ? Ve(e) : null, a = (0, J.useRef)({
		ref: e,
		loadFile: t
	});
	return (0, J.useEffect)(() => {
		a.current = {
			ref: e,
			loadFile: t
		};
	}), (0, J.useEffect)(() => {
		let { ref: e, loadFile: t } = a.current;
		if (!e || !i) {
			r(null);
			return;
		}
		let n = !0;
		return r({
			key: i,
			status: "loading"
		}), t(e).then((e) => n && r({
			key: i,
			status: "ready",
			text: e
		}), (e) => n && r({
			key: i,
			status: "error",
			message: e instanceof Error ? e.message : String(e)
		})), () => {
			n = !1;
		};
	}, [i]), {
		state: n?.key === i ? n : null,
		replaceText: (e) => r((t) => t?.key === i && t.status === "ready" ? {
			...t,
			text: e
		} : t)
	};
}
function Au({ children: e }) {
	return /* @__PURE__ */ (0, Y.jsx)("div", {
		className: "flex h-full items-center justify-center p-8 text-sm text-muted-foreground",
		children: e
	});
}
function ju({ file: e, showPath: t, findings: n, state: r, view: i, tabs: a, actions: o, toolbar: s, preview: c, comments: l, imageUrl: u, raster: d, resolveUrl: f, onSourceChange: p, selectToComment: m, authorFilter: h, layout: g, onLayoutChange: _, ...v }) {
	let y = r?.status === "ready" ? r : null, b;
	return b = !d && !y ? r?.status === "error" ? /* @__PURE__ */ (0, Y.jsxs)("div", {
		role: "alert",
		className: "m-density-4 rounded-md border border-destructive/40 p-3 text-sm text-destructive",
		children: [/* @__PURE__ */ (0, Y.jsxs)("div", {
			className: "font-semibold",
			children: ["Could not load ", e.file]
		}), /* @__PURE__ */ (0, Y.jsx)("pre", {
			className: "mt-1 whitespace-pre-wrap break-words font-mono text-xs",
			children: r.message
		})]
	}) : /* @__PURE__ */ (0, Y.jsxs)(Au, { children: [
		/* @__PURE__ */ (0, Y.jsx)(w, {
			icon: k,
			className: "mr-2 animate-spin"
		}),
		"Loading ",
		e.file
	] }) : /* @__PURE__ */ (0, Y.jsx)(du, {
		path: e.file,
		view: i,
		findings: n,
		tabs: a,
		toolbar: s,
		preview: c,
		...y ? { source: y.text } : {},
		...u ? { imageUrl: u } : {},
		...f ? { resolveUrl: f } : {},
		...y && p ? { onSourceChange: p } : {},
		...l ? { comments: l } : {},
		...m === void 0 ? {} : { selectToComment: m },
		...h === void 0 ? {} : { authorFilter: h },
		...g ? { layout: g } : {},
		..._ ? { onLayoutChange: _ } : {},
		...v,
		className: "h-full p-density-2"
	}, Ve(e)), /* @__PURE__ */ (0, Y.jsxs)("div", {
		className: "flex h-full min-h-0 flex-col",
		children: [/* @__PURE__ */ (0, Y.jsxs)("div", {
			className: "flex min-w-0 items-center gap-2 border-b border-border px-density-4 py-density-2",
			"data-file-header": "",
			children: [
				t && /* @__PURE__ */ (0, Y.jsx)("span", {
					className: "min-w-0 truncate font-mono text-sm",
					title: e.workDir ? `${e.workDir}/${e.file}` : e.file,
					children: e.file
				}),
				/* @__PURE__ */ (0, Y.jsx)(bu, { findings: n }),
				/* @__PURE__ */ (0, Y.jsx)("span", { className: "flex-1" }),
				/* @__PURE__ */ (0, Y.jsx)(yu, {
					items: o,
					label: "File actions"
				})
			]
		}), /* @__PURE__ */ (0, Y.jsx)("div", {
			className: "min-h-0 flex-1",
			children: b
		})]
	});
}
function Mu({ findings: e, files: t, folders: n, selected: r, onSelect: i, view: a, onViewChange: o, loadFile: s, onSourceChange: c, fileUrl: l, getFileActions: u, getFolderActions: d, fileToolbar: f, fileTabs: p, filePreview: m, folderTabs: h, comments: g, treeNode: _, treeActions: v, showPath: y = !0, defaultSplit: b = 28, className: x, ...S }) {
	let C = (0, J.useMemo)(() => We(e, t, n), [
		e,
		t,
		n
	]), w = (0, J.useMemo)(() => Ou(C, r), [C, r]), T = w?.kind === "file" ? w.ref : null, D = T ? Ve(T) : null, ee = (0, J.useMemo)(() => T && l && wu(T.file) ? (e, t) => Eu({
		file: T,
		url: e,
		kind: t,
		fileUrl: l
	}) : void 0, [D, l]), { state: O, replaceText: k } = ku(r?.kind === "file" && !(l && hu(r.ref.file)) ? r.ref : null, s), A = (e) => (e.kind === "folder" ? d : u)?.(e.ref) ?? [], te = /* @__PURE__ */ (0, Y.jsx)(E, {
		className: "min-h-0",
		roots: C,
		getKey: (e) => e.key,
		getChildren: (e) => e.children,
		selected: w,
		revealSelected: !0,
		onSelect: (e) => i({
			kind: e.kind,
			ref: e.ref
		}),
		defaultOpen: () => !0,
		showSearch: !0,
		searchLabel: "Filter files",
		getSearchText: (e) => e.name,
		...v ? { actions: v } : {},
		empty: /* @__PURE__ */ (0, Y.jsx)("div", {
			className: "p-8 text-center text-sm text-muted-foreground",
			children: "No lint violations or failed tests with a file location"
		}),
		renderRow: ({ node: e, selected: t }) => /* @__PURE__ */ (0, Y.jsx)(Du, {
			node: e,
			selected: t,
			slots: _,
			actions: A(e)
		})
	}), j;
	if (!r) j = /* @__PURE__ */ (0, Y.jsx)(Au, { children: "Select a file to see its findings in context." });
	else if (!w) j = /* @__PURE__ */ (0, Y.jsxs)(Au, { children: [r.ref.file || "This folder", " has no findings in this run."] });
	else if (w.kind === "folder") {
		let e = h?.(w.ref) ?? [];
		j = /* @__PURE__ */ (0, Y.jsx)(Cu, {
			folder: w.ref,
			name: w.name,
			showPath: y,
			findings: w.findings,
			view: e.some((e) => e.id === a) ? a : tl,
			onViewChange: o,
			problemFilters: S.problemFilters,
			onProblemFiltersChange: S.onProblemFiltersChange,
			onOpenFile: (e, t) => {
				i({
					kind: "file",
					ref: e
				}), t !== void 0 && S.onLineChange(t);
			},
			getFindingActions: S.getFindingActions,
			actions: A(w),
			tabs: e
		});
	} else {
		let e = w.ref, t = p?.(e) ?? [], n = m?.(e), r = wu(e.file), i = !!l && mu(e.file), s = !!l && hu(e.file);
		j = /* @__PURE__ */ (0, Y.jsx)(ju, {
			...S,
			file: e,
			showPath: y,
			findings: w.findings,
			state: O,
			view: Tu(a, {
				markdown: r || !!n,
				image: i,
				raster: s
			}, t),
			preview: n,
			onViewChange: o,
			tabs: t,
			actions: A(w),
			toolbar: f?.(e),
			comments: g?.(e),
			imageUrl: l && i ? l(e) : void 0,
			raster: s,
			resolveUrl: ee,
			onSourceChange: c && !s ? (t) => {
				k(t), c(e, t);
			} : void 0
		});
	}
	return /* @__PURE__ */ (0, Y.jsx)("div", {
		className: z("flex h-full min-h-0 flex-col bg-background", x),
		"data-file-findings": "",
		children: /* @__PURE__ */ (0, Y.jsx)(fe, {
			className: "min-h-0 flex-1",
			defaultSplit: b,
			minLeft: 15,
			minRight: 40,
			leftClass: "border-r-2 border-border bg-muted/30",
			left: te,
			right: j
		})
	});
}
// src/FilesTab.tsx
var Nu = /* @__PURE__ */ t({ default: () => Pu });
function Pu(e) {
	return /* @__PURE__ */ (0, Y.jsx)(Mu, { ...e });
}
export { gi as A, Wi as C, Ui as D, Ji as E, Kt as M, X as N, Gi as O, ta as S, qi as T, ko as _, Qo as a, go as b, Xo as c, Bo as d, Pu as default, Fo as f, Wo as g, Uo as h, dc as i, Gt as j, Ki as k, Zo as l, Ho as m, al as n, ts as o, zo as p, Ec as r, Ko as s, Nu as t, Vo as u, Oo as v, Qi as w, $i as x, ho as y };
