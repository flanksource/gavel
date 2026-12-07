import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { t as n } from "./react-dom-CRPOtg5J.js";
import { i as r, l as i, n as a, r as o } from "./ErrorDetails-B4m_whN0.js";
import { t as s } from "./jsx-runtime-C0KsAkZQ.js";
import { s as c } from "./use-theme-BGECYsRR.js";
import { i as l, n as u, r as d, t as f } from "./UiClose-BzvHrl_N.js";
import { a as p, c as m, d as h, f as g, i as _, l as v, n as y, o as b, p as x, r as S, s as C, t as w, u as T } from "./field-clear-button-C5ddA2ui.js";
import { n as E, o as D, t as O } from "./button-n0Hr0htD.js";
import { B as k, Gt as ee, H as A, Jt as te, K as j, Kt as ne, S as re, Tt as ie, U as ae, Ut as oe, V as se, Wt as ce, Xt as M, Yt as le, Z as N, _ as ue, at as de, b as fe, gt as pe, h as P, ht as me, i as he, it as ge, m as _e, mt as F, q as I, qt as ve, r as ye, rt as be, st as xe, v as L, w as Se, wt as Ce, x as we, y as Te } from "./Tabs-B3bnT8VR.js";
import { f as Ee, i as De, n as Oe, p as ke, t as Ae, u as je } from "./SegmentedControl-DrPy82tQ.js";
import { A as Me, C as Ne, D as Pe, E as Fe, F as Ie, I as R, L as Le, M as Re, N as z, O as ze, P as Be, R as Ve, S as He, T as Ue, _ as B, b as We, c as Ge, d as Ke, f as qe, g as Je, h as V, j as Ye, k as Xe, l as Ze, m as H, p as Qe, t as $e, u as et, v as tt, w as nt, x as rt, y as it, z as at } from "./Callout-CL0N7qa0.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/hooks/use-hotkey.js
var U = /* @__PURE__ */ e(s(), 1), W = /* @__PURE__ */ e(t(), 1), ot = [], st = null;
function ct(e) {
	let t = e.split("+").map((e) => e.trim().toLowerCase()).filter(Boolean), n = t[t.length - 1];
	if (!n) throw Error(`useHotkey: empty combo "${e}"`);
	return {
		key: n,
		mod: t.includes("mod") || t.includes("cmd") || t.includes("ctrl"),
		shift: t.includes("shift"),
		alt: t.includes("alt") || t.includes("option")
	};
}
function lt(e, t) {
	return e.key.toLowerCase() === t.key && t.mod === (e.metaKey || e.ctrlKey) && t.shift === e.shiftKey && t.alt === e.altKey;
}
function ut(e) {
	return e instanceof HTMLElement ? e.isContentEditable ? !0 : [
		"INPUT",
		"TEXTAREA",
		"SELECT"
	].includes(e.tagName) : !1;
}
function dt(e) {
	return e.composedPath?.()[0] ?? e.target;
}
function ft(e) {
	if (e.defaultPrevented || e.isComposing) return;
	let t = dt(e), n;
	for (let r of ot) lt(e, r.combo) && (r.enableOnFormElements || !ut(t)) && (!n || r.priority >= n.priority) && (n = r);
	n && (e.preventDefault(), n.run(e));
}
function pt() {
	st || typeof document > "u" || (st = document, st.addEventListener("keydown", ft));
}
function mt(e) {
	let t = ot.findIndex((t) => t.id === e);
	t !== -1 && ot.splice(t, 1), ot.length === 0 && st && (st.removeEventListener("keydown", ft), st = null);
}
function ht(e, t, n = {}) {
	let r = (0, W.useId)(), i = (0, W.useRef)(t);
	i.current = t;
	let { enabled: a = !0, priority: o = 0, enableOnFormElements: s } = n;
	(0, W.useEffect)(() => {
		if (!e || !a) return;
		let t = ct(e);
		return pt(), ot.push({
			id: r,
			combo: t,
			priority: o,
			enableOnFormElements: s ?? t.mod,
			run: (e) => i.current(e)
		}), () => mt(r);
	}, [
		e,
		a,
		o,
		s,
		r
	]);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/ErrorWrapper.js
var gt = class extends W.Component {
	state = {
		error: null,
		componentStack: null
	};
	static getDerivedStateFromError(e) {
		return { error: e };
	}
	componentDidCatch(e, t) {
		this.setState({ componentStack: t.componentStack ?? null }), this.props.onError?.(e, t);
	}
	render() {
		return this.state.error ? this.props.renderFallback ? /* @__PURE__ */ (0, U.jsx)(U.Fragment, { children: this.props.renderFallback({
			error: this.state.error,
			componentStack: this.state.componentStack,
			diagnostics: yt(this.state.error, this.state.componentStack),
			report: bt(this.state.error, this.state.componentStack),
			reset: () => this.setState({
				error: null,
				componentStack: null
			})
		}) }) : /* @__PURE__ */ (0, U.jsx)(vt, {
			error: this.state.error,
			componentStack: this.state.componentStack
		}) : /* @__PURE__ */ (0, U.jsx)(U.Fragment, { children: this.props.children });
	}
};
function _t(e) {
	return e === "copied" ? "Error details copied to clipboard." : e === "failed" ? "Clipboard access failed. Expand the error details to copy individual values." : "";
}
function vt({ error: e, componentStack: t }) {
	let [n, r] = (0, W.useState)("idle"), i = (0, W.useMemo)(() => yt(e, t), [t, e]), o = async () => {
		if (!navigator.clipboard?.writeText) r("failed");
		else try {
			await navigator.clipboard.writeText(bt(e, t)), r("copied");
		} catch {
			r("failed");
		}
	};
	return /* @__PURE__ */ (0, U.jsx)("main", {
		"data-slot": "error-wrapper",
		role: "alert",
		"aria-labelledby": "error-wrapper-title",
		className: "flex min-h-dvh w-full items-center justify-center bg-background p-density-6 text-foreground",
		children: /* @__PURE__ */ (0, U.jsxs)("div", {
			className: "w-full max-w-3xl",
			children: [
				/* @__PURE__ */ (0, U.jsxs)("div", {
					className: "mb-density-4 flex items-start gap-density-3",
					children: [/* @__PURE__ */ (0, U.jsx)("span", {
						className: "grid size-12 shrink-0 place-items-center rounded-full bg-destructive/10 text-destructive",
						children: /* @__PURE__ */ (0, U.jsx)(d, {
							icon: u,
							className: "size-6"
						})
					}), /* @__PURE__ */ (0, U.jsxs)("div", {
						className: "min-w-0 flex-1",
						children: [
							/* @__PURE__ */ (0, U.jsx)("p", {
								className: "text-xs font-semibold uppercase tracking-wide text-destructive",
								children: "Unexpected application error"
							}),
							/* @__PURE__ */ (0, U.jsx)("h1", {
								id: "error-wrapper-title",
								className: "mt-density-1 text-2xl font-semibold tracking-tight",
								children: "Something went wrong"
							}),
							/* @__PURE__ */ (0, U.jsx)("p", {
								className: "mt-density-2 break-words text-sm text-muted-foreground",
								children: i.message
							})
						]
					})]
				}),
				/* @__PURE__ */ (0, U.jsxs)("div", {
					className: "mb-density-3 flex items-center gap-density-2",
					children: [/* @__PURE__ */ (0, U.jsxs)(O, {
						type: "button",
						variant: "outline",
						onClick: () => void o(),
						children: [/* @__PURE__ */ (0, U.jsx)(d, { icon: n === "copied" ? je : Ee }), n === "copied" ? "Copied" : "Copy error report"]
					}), /* @__PURE__ */ (0, U.jsx)("span", {
						"aria-live": "polite",
						className: D("text-xs", n === "failed" ? "text-destructive" : "text-muted-foreground"),
						children: _t(n)
					})]
				}),
				/* @__PURE__ */ (0, U.jsx)(a, { diagnostics: i })
			]
		})
	});
}
function yt(e, t) {
	let n = o(e, "An unexpected error was thrown without a message.");
	if (!n) throw Error("ErrorWrapper could not normalize the captured error");
	let r = e.cause === void 0 ? [] : [["cause", String(e.cause)]], i = t?.trim();
	return {
		...n,
		context: [...n.context, ...r],
		...i ? { stacktrace: [
			n.stacktrace,
			"React component stack:",
			i
		].filter(Boolean).join("\n\n") } : {}
	};
}
function bt(e, t) {
	let n = [`Error: ${e.message || "An unexpected error was thrown without a message."}`];
	e.name !== "Error" && n.push(`Type: ${e.name}`), e.cause !== void 0 && n.push(`Cause: ${String(e.cause)}`);
	let i = r();
	return i && n.push(i), typeof navigator < "u" && navigator.userAgent && n.push(`User agent: ${navigator.userAgent}`), n.push(`Time: ${(/* @__PURE__ */ new Date()).toISOString()}`), e.stack && n.push("", "Stack trace:", e.stack), t?.trim() && n.push("", "React component stack:", t.trim()), n.join("\n");
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/InputField.js
var xt = (0, W.forwardRef)(function({ as: e = "input", value: t, onChange: n, prefix: r, suffix: i, shortcut: a, shortcutKey: o, hotkey: s, onShortcut: c, invalid: l, className: u, inputClassName: d, shortcutClassName: f, type: p = "text", clearable: m, onClear: h, clearLabel: g, ..._ }, v) {
	let y = (0, W.useRef)(null);
	(0, W.useImperativeHandle)(v, () => y.current, []);
	let b = o ?? (a ? a.slice(-1).toLowerCase() : void 0);
	return ht(s ?? (b ? `mod+${b}` : null), () => {
		c?.(), y.current?.focus();
	}, { enabled: !!c }), /* @__PURE__ */ (0, U.jsxs)("div", {
		"data-clearable-field": !0,
		"data-jsf-control": !0,
		className: D("flex w-full gap-density-2 rounded-md border border-border bg-background px-density-2", "focus-within:ring-2 focus-within:ring-ring", e === "textarea" ? "min-h-control-h items-start py-density-1" : "h-control-h items-center", l && "border-destructive focus-within:ring-destructive", "has-[:disabled]:cursor-not-allowed has-[:disabled]:opacity-50", u),
		children: [
			r && /* @__PURE__ */ (0, U.jsx)("span", {
				className: "inline-flex shrink-0 items-center",
				children: r
			}),
			e === "textarea" ? /* @__PURE__ */ (0, U.jsx)("textarea", {
				ref: y,
				value: t,
				onChange: (e) => n?.(e.target.value, e),
				className: D("min-w-0 flex-1 resize-y border-none bg-transparent text-sm text-foreground outline-none", "placeholder:text-placeholder", "disabled:cursor-not-allowed", d),
				...l ? { "aria-invalid": !0 } : {},
				..._
			}) : /* @__PURE__ */ (0, U.jsx)("input", {
				ref: y,
				type: p,
				value: t,
				onChange: (e) => n?.(e.target.value, e),
				className: D("min-w-0 flex-1 border-none bg-transparent text-sm text-foreground outline-none", "placeholder:text-placeholder", "disabled:cursor-not-allowed", p === "search" && "[&::-webkit-search-cancel-button]:appearance-none", d),
				...l ? { "aria-invalid": !0 } : {},
				..._
			}),
			i && /* @__PURE__ */ (0, U.jsx)("span", {
				className: "inline-flex shrink-0 items-center",
				children: i
			}),
			m && t !== void 0 && t !== "" && !_.disabled && !_.readOnly && /* @__PURE__ */ (0, U.jsx)(w, {
				...h ? { onClear: h } : {},
				...g ? { clearLabel: g } : {}
			}),
			a && /* @__PURE__ */ (0, U.jsx)("kbd", {
				className: D("shrink-0 rounded border border-border px-1 font-mono text-[10px] text-muted-foreground", f),
				children: a
			})
		]
	});
}), St = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M160 110h48a14 14 0 0 0 14-14V48a14 14 0 0 0-14-14h-48a14 14 0 0 0-14 14v18h-18a22 22 0 0 0-22 22v34H70v-10a14 14 0 0 0-14-14H24a14 14 0 0 0-14 14v32a14 14 0 0 0 14 14h32a14 14 0 0 0 14-14v-10h36v34a22 22 0 0 0 22 22h18v18a14 14 0 0 0 14 14h48a14 14 0 0 0 14-14v-48a14 14 0 0 0-14-14h-48a14 14 0 0 0-14 14v18h-18a10 10 0 0 1-10-10V88a10 10 0 0 1 10-10h18v18a14 14 0 0 0 14 14M58 144a2 2 0 0 1-2 2H24a2 2 0 0 1-2-2v-32a2 2 0 0 1 2-2h32a2 2 0 0 1 2 2Zm100 16a2 2 0 0 1 2-2h48a2 2 0 0 1 2 2v48a2 2 0 0 1-2 2h-48a2 2 0 0 1-2-2Zm0-112a2 2 0 0 1 2-2h48a2 2 0 0 1 2 2v48a2 2 0 0 1-2 2h-48a2 2 0 0 1-2-2Z"
	})
}), {
	__source: "ph:tree-structure-light",
	__viewBox: "0 0 256 256",
	__group: "trees-lists-tables",
	__consumerName: "list-tree",
	displayName: "UiListTree"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M144 96V80h-16a8 8 0 0 0-8 8v80a8 8 0 0 0 8 8h16v-16a16 16 0 0 1 16-16h48a16 16 0 0 1 16 16v48a16 16 0 0 1-16 16h-48a16 16 0 0 1-16-16v-16h-16a24 24 0 0 1-24-24v-32H72v8a16 16 0 0 1-16 16H24a16 16 0 0 1-16-16v-32a16 16 0 0 1 16-16h32a16 16 0 0 1 16 16v8h32V88a24 24 0 0 1 24-24h16V48a16 16 0 0 1 16-16h48a16 16 0 0 1 16 16v48a16 16 0 0 1-16 16h-48a16 16 0 0 1-16-16"
	})
}), {
	__source: "ph:tree-structure-fill",
	__viewBox: "0 0 256 256",
	__group: "trees-lists-tables",
	__consumerName: "list-tree",
	displayName: "UiListTreeFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiLoader.js
var Ct = Object.assign(({ size: e = "1em", className: t, title: n, style: r, ...i }) => {
	let a = typeof t == "string" && /\btext-/.test(t) || r && r.color != null ? r : {
		color: "#94a3b8",
		...r
	};
	return /* @__PURE__ */ (0, U.jsx)("svg", {
		xmlns: "http://www.w3.org/2000/svg",
		width: e,
		height: e,
		viewBox: "0 0 256 256",
		role: n ? "img" : "presentation",
		"aria-label": n,
		"aria-hidden": !n || void 0,
		className: t,
		style: a,
		...i,
		children: /* @__PURE__ */ (0, U.jsx)("path", {
			fill: "currentColor",
			d: "M134 32v32a6 6 0 0 1-12 0V32a6 6 0 0 1 12 0m39.25 56.75A6 6 0 0 0 177.5 87l22.62-22.63a6 6 0 0 0-8.48-8.48L169 78.5a6 6 0 0 0 4.24 10.25ZM224 122h-32a6 6 0 0 0 0 12h32a6 6 0 0 0 0-12m-46.5 47a6 6 0 0 0-8.5 8.5l22.63 22.62a6 6 0 0 0 8.48-8.48ZM128 186a6 6 0 0 0-6 6v32a6 6 0 0 0 12 0v-32a6 6 0 0 0-6-6m-49.5-17l-22.62 22.64a6 6 0 1 0 8.48 8.48L87 177.5a6 6 0 1 0-8.5-8.5M70 128a6 6 0 0 0-6-6H32a6 6 0 0 0 0 12h32a6 6 0 0 0 6-6m-5.64-72.12a6 6 0 0 0-8.48 8.48L78.5 87a6 6 0 1 0 8.5-8.5Z"
		})
	});
}, {
	__source: "ph:spinner-light",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "loader",
	__defaultColor: "#94a3b8",
	displayName: "UiLoader"
});
Object.assign(({ size: e = "1em", className: t, title: n, style: r, ...i }) => {
	let a = typeof t == "string" && /\btext-/.test(t) || r && r.color != null ? r : {
		color: "#94a3b8",
		...r
	};
	return /* @__PURE__ */ (0, U.jsx)("svg", {
		xmlns: "http://www.w3.org/2000/svg",
		width: e,
		height: e,
		viewBox: "0 0 256 256",
		role: n ? "img" : "presentation",
		"aria-label": n,
		"aria-hidden": !n || void 0,
		className: t,
		style: a,
		...i,
		children: /* @__PURE__ */ (0, U.jsx)("path", {
			fill: "currentColor",
			d: "M128 24a104 104 0 1 0 104 104A104.11 104.11 0 0 0 128 24m33.94 58.75l17-17a8 8 0 0 1 11.32 11.32l-17 17a8 8 0 0 1-11.31-11.31ZM48 136a8 8 0 0 1 0-16h24a8 8 0 0 1 0 16Zm46.06 37.25l-17 17a8 8 0 0 1-11.32-11.32l17-17a8 8 0 0 1 11.31 11.31Zm0-79.19a8 8 0 0 1-11.31 0l-17-17a8 8 0 0 1 11.34-11.29l17 17a8 8 0 0 1-.03 11.29M136 208a8 8 0 0 1-16 0v-24a8 8 0 0 1 16 0Zm0-136a8 8 0 0 1-16 0V48a8 8 0 0 1 16 0Zm54.23 118.23a8 8 0 0 1-11.32 0l-17-17a8 8 0 0 1 11.31-11.31l17 17a8 8 0 0 1 .01 11.31M208 136h-24a8 8 0 0 1 0-16h24a8 8 0 0 1 0 16"
		})
	});
}, {
	__source: "ph:spinner-fill",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "loader",
	__defaultColor: "#94a3b8",
	displayName: "UiLoaderFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiEye.js
var wt = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M245.48 125.57c-.34-.78-8.66-19.23-27.24-37.81C201 70.54 171.38 50 128 50S55 70.54 37.76 87.76c-18.58 18.58-26.9 37-27.24 37.81a6 6 0 0 0 0 4.88c.34.77 8.66 19.22 27.24 37.8C55 185.47 84.62 206 128 206s73-20.53 90.24-37.75c18.58-18.58 26.9-37 27.24-37.8a6 6 0 0 0 0-4.88M128 194c-31.38 0-58.78-11.42-81.45-33.93A134.8 134.8 0 0 1 22.69 128a134.6 134.6 0 0 1 23.86-32.06C69.22 73.42 96.62 62 128 62s58.78 11.42 81.45 33.94A134.6 134.6 0 0 1 233.31 128C226.94 140.21 195 194 128 194m0-112a46 46 0 1 0 46 46a46.06 46.06 0 0 0-46-46m0 80a34 34 0 1 1 34-34a34 34 0 0 1-34 34"
	})
}), {
	__source: "ph:eye-light",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "eye",
	displayName: "UiEye"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M247.31 124.76c-.35-.79-8.82-19.58-27.65-38.41C194.57 61.26 162.88 48 128 48S61.43 61.26 36.34 86.35C17.51 105.18 9 124 8.69 124.76a8 8 0 0 0 0 6.5c.35.79 8.82 19.57 27.65 38.4C61.43 194.74 93.12 208 128 208s66.57-13.26 91.66-38.34c18.83-18.83 27.3-37.61 27.65-38.4a8 8 0 0 0 0-6.5M128 168a40 40 0 1 1 40-40a40 40 0 0 1-40 40"
	})
}), {
	__source: "ph:eye-fill",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "eye",
	displayName: "UiEyeFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/DatePicker.js
var Tt = (0, W.forwardRef)(({ openButtonLabel: e = "Open date picker", dateMathPresets: t = I, ...n }, r) => /* @__PURE__ */ (0, U.jsx)(A, {
	...n,
	ref: r,
	openButtonLabel: e,
	dateMathPresets: t,
	withTime: !1
}));
Tt.displayName = "DatePicker";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/DateField.js
var Et = (0, W.forwardRef)(({ mode: e = "date", ...t }, n) => e === "datetime" ? /* @__PURE__ */ (0, U.jsx)(se, {
	ref: n,
	...t
}) : /* @__PURE__ */ (0, U.jsx)(Tt, {
	ref: n,
	...t
}));
Et.displayName = "DateField";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiLink.js
var Dt = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M238 88.18a52.42 52.42 0 0 1-15.4 35.66l-34.75 34.75A52.28 52.28 0 0 1 150.62 174h-.05A52.63 52.63 0 0 1 98 119.9a6 6 0 0 1 6-5.84h.17a6 6 0 0 1 5.83 6.16A40.62 40.62 0 0 0 150.58 162a40.4 40.4 0 0 0 28.73-11.9l34.75-34.74a40.63 40.63 0 0 0-57.43-57.46l-11 11a6 6 0 0 1-8.49-8.49l11-11a52.62 52.62 0 0 1 74.43 0A52.83 52.83 0 0 1 238 88.18m-127.62 98.9l-11 11A40.36 40.36 0 0 1 70.6 210a40.63 40.63 0 0 1-28.7-69.36l34.72-34.74A40.63 40.63 0 0 1 146 135.77a6 6 0 0 0 5.83 6.16h.17a6 6 0 0 0 6-5.84a52.63 52.63 0 0 0-89.86-38.67l-34.76 34.74A52.63 52.63 0 0 0 70.56 222a52.26 52.26 0 0 0 37.22-15.42l11-11a6 6 0 1 0-8.49-8.48Z"
	})
}), {
	__source: "ph:link-light",
	__viewBox: "0 0 256 256",
	__group: "navigation",
	__consumerName: "link",
	displayName: "UiLink"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M208 32H48a16 16 0 0 0-16 16v160a16 16 0 0 0 16 16h160a16 16 0 0 0 16-16V48a16 16 0 0 0-16-16m-92.3 160.49a43.31 43.31 0 0 1-55-66.43l25.37-25.37a43.35 43.35 0 0 1 61.25 0a42.9 42.9 0 0 1 9.95 15.43a8 8 0 1 1-15 5.6a27.33 27.33 0 0 0-44.9-9.72L72 137.37a27.32 27.32 0 0 0 34.68 41.91a8 8 0 1 1 9 13.21Zm79.61-62.55l-25.37 25.37A43 43 0 0 1 139.32 168a43.35 43.35 0 0 1-40.53-28.12a8 8 0 1 1 15-5.6A27.35 27.35 0 0 0 139.28 152a27.14 27.14 0 0 0 19.32-8l25.4-25.37a27.32 27.32 0 0 0-34.68-41.91a8 8 0 1 1-9-13.21a43.32 43.32 0 0 1 55 66.43Z"
	})
}), {
	__source: "ph:link-fill",
	__viewBox: "0 0 256 256",
	__group: "navigation",
	__consumerName: "link",
	displayName: "UiLinkFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiEdit.js
var Ot = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "m225.9 74.78l-44.69-44.69a14 14 0 0 0-19.8 0L38.1 153.41a13.94 13.94 0 0 0-4.1 9.9V208a14 14 0 0 0 14 14h44.69a13.94 13.94 0 0 0 9.9-4.1L225.9 94.58a14 14 0 0 0 0-19.8M94.1 209.41a2 2 0 0 1-1.41.59H48a2 2 0 0 1-2-2v-44.69a2 2 0 0 1 .59-1.41L136 72.48L183.51 120ZM217.41 86.1L192 111.51L144.49 64l25.41-25.42a2 2 0 0 1 2.83 0l44.68 44.69a2 2 0 0 1 0 2.83"
	})
}), {
	__source: "ph:pencil-simple-light",
	__viewBox: "0 0 256 256",
	__group: "forms-editing",
	__consumerName: "edit",
	displayName: "UiEdit"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "m227.31 73.37l-44.68-44.69a16 16 0 0 0-22.63 0L36.69 152A15.86 15.86 0 0 0 32 163.31V208a16 16 0 0 0 16 16h44.69a15.86 15.86 0 0 0 11.31-4.69L227.31 96a16 16 0 0 0 0-22.63M192 108.68L147.31 64l24-24L216 84.68Z"
	})
}), {
	__source: "ph:pencil-simple-fill",
	__viewBox: "0 0 256 256",
	__group: "forms-editing",
	__consumerName: "edit",
	displayName: "UiEditFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-filter-input.js
function kt({ value: e, onChange: t }) {
	let n = (0, W.useId)();
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "flex min-w-0 flex-col gap-1",
		children: [/* @__PURE__ */ (0, U.jsx)("label", {
			htmlFor: n,
			className: "text-xs text-muted-foreground",
			children: "Filter fields and values"
		}), /* @__PURE__ */ (0, U.jsxs)("div", {
			className: "relative",
			children: [
				/* @__PURE__ */ (0, U.jsx)(d, {
					icon: xe,
					className: "pointer-events-none absolute left-2 top-1/2 -translate-y-1/2 text-xs text-muted-foreground"
				}),
				/* @__PURE__ */ (0, U.jsx)("input", {
					id: n,
					type: "text",
					"aria-label": "Filter fields",
					placeholder: "Search names, values, or tags…",
					value: e,
					onChange: (e) => t(e.target.value),
					onKeyDown: (e) => e.stopPropagation(),
					className: "h-7 w-full rounded-md border border-input bg-background pl-7 pr-7 text-xs text-foreground outline-none placeholder:text-placeholder focus-visible:ring-2 focus-visible:ring-ring"
				}),
				e !== "" && /* @__PURE__ */ (0, U.jsx)("button", {
					type: "button",
					"aria-label": "Clear filter",
					onClick: () => t(""),
					className: "absolute right-1.5 top-1/2 inline-flex -translate-y-1/2 items-center justify-center text-muted-foreground hover:text-foreground",
					children: /* @__PURE__ */ (0, U.jsx)(d, {
						icon: f,
						className: "text-xs"
					})
				})
			]
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-schema-extensions.js
var At = "schema declares x-clicky-extensions but no extensionLoader was provided; render it with PageForm or pass extensionLoader", jt = [];
function Mt(e) {
	if (!("x-clicky-extensions" in e)) return e;
	let { "x-clicky-extensions": t, ...n } = e;
	return n;
}
function Nt(e, t) {
	let n = JSON.stringify(e ?? []), r = e !== void 0 && e.length > 0, i = (0, W.useRef)(t);
	i.current = t;
	let [a, o] = (0, W.useState)(), s = r && t !== void 0;
	if ((0, W.useEffect)(() => {
		if (!s) return;
		let e = !1, t = JSON.parse(n);
		return Promise.all(t.map((e, t) => i.current(e, t))).then((t) => !e && o({
			key: n,
			extensions: t
		}), (t) => !e && o({
			key: n,
			error: t
		})), () => {
			e = !0;
		};
	}, [n, s]), !r) return jt;
	if (!t) throw Error(At);
	if (a?.key === n) {
		if ("error" in a) throw a.error;
		return a.extensions;
	}
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-section-actions.js
var Pt = (0, W.createContext)(null);
function Ft(e) {
	let t = (0, W.useContext)(Pt);
	return t?.owner === e ? t.element : void 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiQuestion.js
var It = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M138 180a10 10 0 1 1-10-10a10 10 0 0 1 10 10M128 74c-21 0-38 15.25-38 34v4a6 6 0 0 0 12 0v-4c0-12.13 11.66-22 26-22s26 9.87 26 22s-11.66 22-26 22a6 6 0 0 0-6 6v8a6 6 0 0 0 12 0v-2.42c18.11-2.58 32-16.66 32-33.58c0-18.75-17-34-38-34m102 54A102 102 0 1 1 128 26a102.12 102.12 0 0 1 102 102m-12 0a90 90 0 1 0-90 90a90.1 90.1 0 0 0 90-90"
	})
}), {
	__source: "ph:question-light",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "question",
	displayName: "UiQuestion"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M128 24a104 104 0 1 0 104 104A104.11 104.11 0 0 0 128 24m0 168a12 12 0 1 1 12-12a12 12 0 0 1-12 12m8-48.72v.72a8 8 0 0 1-16 0v-8a8 8 0 0 1 8-8c13.23 0 24-9 24-20s-10.77-20-24-20s-24 9-24 20v4a8 8 0 0 1-16 0v-4c0-19.85 17.94-36 40-36s40 16.15 40 36c0 17.38-13.76 31.93-32 35.28"
	})
}), {
	__source: "ph:question-fill",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "question",
	displayName: "UiQuestionFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/form-layout-context.js
var Lt = (0, W.createContext)(/* @__PURE__ */ new Map()), Rt = [
	"json",
	"date",
	"date-time",
	"textarea",
	"md",
	"percent",
	"connection"
], zt = [
	"stacked",
	"inline",
	"properties"
], Bt = [
	"inline",
	"stack",
	"table"
], Vt = [
	"Title",
	"PreferencesMenu",
	"FieldFilter",
	"ErrorSummary",
	"NoMatches",
	"SectionHeading",
	"FieldError"
];
function Ht(e, t) {
	let n = e.get(t.name);
	if (n) throw Error(`form extension "${t.extension}" cannot register ${t.kind} "${t.name}": already registered by extension "${n.extension}"`);
	e.set(t.name, {
		extension: t.extension,
		value: t.value
	});
}
function Ut(e) {
	return new Map([...e].map(([e, t]) => [e, t.value]));
}
var Wt = (e, t) => e.includes(t);
function Gt(e) {
	let t = /* @__PURE__ */ new Map(), n = /* @__PURE__ */ new Map(), r = /* @__PURE__ */ new Map(), i = /* @__PURE__ */ new Map(), a = [], o = [];
	return e.forEach((e, s) => {
		if (typeof e?.name != "string" || e.name === "") throw Error(`form extension at index ${s} must have a name`);
		let c = e.name;
		a.push(...e.pre ?? []), o.push(...e.post ?? []);
		for (let [n, r] of Object.entries(e.formats ?? {})) {
			if (Wt(Rt, n)) throw Error(`form extension "${c}" cannot register reserved format "${n}"`);
			Ht(t, {
				kind: "format",
				name: n,
				extension: c,
				value: r
			});
		}
		for (let [t, r] of Object.entries(e.lookups ?? {})) Ht(n, {
			kind: "lookup",
			name: t,
			extension: c,
			value: r
		});
		for (let [t, n] of Object.entries(e.layouts ?? {})) {
			if (Wt(zt, t) || Wt(Bt, t)) throw Error(`form extension "${c}" cannot register reserved layout "${t}"`);
			Ht(r, {
				kind: "layout",
				name: t,
				extension: c,
				value: n
			});
		}
		for (let [t, n] of Object.entries(e.slots ?? {})) {
			if (!Wt(Vt, t)) throw Error(`form extension "${c}" registers unknown slot "${t}"`);
			Ht(i, {
				kind: "slot",
				name: t,
				extension: c,
				value: n
			});
		}
	}), {
		pre: a,
		post: o,
		formats: new Map([...t].map(([e, t]) => [e, {
			extension: t.extension,
			render: t.value
		}])),
		lookups: Ut(n),
		layouts: Ut(r),
		slots: Object.fromEntries([...i].map(([e, t]) => [e, t.value]))
	};
}
function Kt(e) {
	return Wt(zt, e);
}
function qt(e) {
	let t = e.layouts.get(e.name);
	if (!t) throw Error(`${e.description} is not registered by any form extension (registered: ${[...e.layouts.keys()].join(", ") || "none"})`);
	return t;
}
function Jt(e, t) {
	Kt(e) || qt({
		name: e,
		layouts: t,
		description: `form layout "${e}"`
	});
}
function Yt(e) {
	let { fieldKey: t, fieldLayout: n, formMode: r, layouts: i } = e;
	if (n !== void 0 && !Wt(Bt, n)) return qt({
		name: n,
		layouts: i,
		description: `layout "${n}" on field "${t}"`
	});
	if (!Kt(r)) return qt({
		name: r,
		layouts: i,
		description: `form layout "${r}"`
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-help-links.js
function Xt({ field: e }) {
	return /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [e.helper, e.schema["x-help"]?.links?.map((e) => {
		let t = new URL(e.href);
		if (t.protocol !== "https:" && t.protocol !== "http:") throw Error(`Unsupported documentation URL: ${e.href}`);
		return /* @__PURE__ */ (0, U.jsx)("a", {
			className: "ml-1 text-primary underline underline-offset-2",
			href: t.href,
			target: "_blank",
			rel: "noopener noreferrer",
			children: e.label
		}, e.href);
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-help-model.js
function Zt(e) {
	return !!(e.helper || e.schema["x-help"]?.links?.length);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-layout.js
function Qt(e) {
	let { layout: t, size: n, columns: r, columnMinWidth: i, columnsMaxWidth: a, className: o, children: s } = e, c = (0, W.useContext)(we), l = (0, W.useContext)(Lt);
	if (!Kt(t.mode)) {
		Jt(t.mode, l);
		let { Grid: n } = l.get(t.mode);
		return /* @__PURE__ */ (0, U.jsx)(n, { ...e });
	}
	if (t.mode === "properties") return /* @__PURE__ */ (0, U.jsx)("div", {
		className: D("min-w-0 overflow-hidden rounded-md border border-border", c && "col-span-full grid grid-cols-subgrid rounded-none border-0", o),
		children: s
	});
	if (t.mode === "inline") {
		let e = t.labelMaxWidth ?? "40ch", r = t.valueMaxWidth ?? "600px";
		return /* @__PURE__ */ (0, U.jsx)("div", {
			className: D("grid", p[n], o),
			style: { gridTemplateColumns: `fit-content(${e}) minmax(0, ${r})` },
			children: s
		});
	}
	return r === "auto" ? /* @__PURE__ */ (0, U.jsx)("div", {
		className: D("grid gap-x-4", m[n], o),
		style: {
			gridTemplateColumns: `repeat(auto-fill, minmax(${i ?? "15rem"}, 1fr))`,
			...a ? { maxWidth: a } : {}
		},
		children: s
	}) : r && r > 1 ? /* @__PURE__ */ (0, U.jsx)("div", {
		className: D("grid gap-x-3", m[n], o),
		style: { gridTemplateColumns: `repeat(${r}, minmax(0, 1fr))` },
		children: s
	}) : /* @__PURE__ */ (0, U.jsx)("div", {
		className: D("grid", m[n], o),
		children: s
	});
}
function $t({ label: e, value: t, helper: n, error: r, errorElement: i, layout: a, size: o, maxWidth: s }) {
	return a.mode === "inline" ? /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "col-span-2 grid grid-cols-subgrid items-start gap-x-3 gap-y-0.5",
		children: [
			/* @__PURE__ */ (0, U.jsx)("div", {
				className: D("flex min-w-0 items-center", S[o]),
				children: e
			}),
			/* @__PURE__ */ (0, U.jsx)("div", {
				className: "min-w-0",
				children: t
			}),
			n && /* @__PURE__ */ (0, U.jsx)("p", {
				className: "col-start-2 text-xs text-muted-foreground",
				children: n
			}),
			r && /* @__PURE__ */ (0, U.jsx)("p", {
				className: "col-start-2 text-xs text-destructive",
				children: r
			}),
			i && /* @__PURE__ */ (0, U.jsx)("div", {
				className: "col-start-2",
				children: i
			})
		]
	}) : /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "flex w-full flex-col gap-1",
		style: { maxWidth: s ?? a.valueMaxWidth ?? "600px" },
		children: [
			e,
			t,
			n && /* @__PURE__ */ (0, U.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: n
			}),
			r && /* @__PURE__ */ (0, U.jsx)("p", {
				className: "text-xs text-destructive",
				children: r
			}),
			i
		]
	});
}
function en({ field: e, fieldId: t, size: n, helpDisplay: r }) {
	return /* @__PURE__ */ (0, U.jsxs)("label", {
		htmlFor: t,
		className: D("flex min-w-0 items-center gap-2 font-medium", C[n], e.labelClassName),
		children: [
			/* @__PURE__ */ (0, U.jsx)(l, {
				icon: e.labelIcon,
				className: "shrink-0 text-[15px] text-muted-foreground"
			}),
			/* @__PURE__ */ (0, U.jsx)("span", {
				className: "truncate",
				title: e.label === e.key ? void 0 : e.key,
				children: e.label
			}),
			e.required && /* @__PURE__ */ (0, U.jsx)("span", {
				className: "shrink-0 text-destructive",
				children: "*"
			}),
			e.badge && /* @__PURE__ */ (0, U.jsx)("span", {
				className: "shrink-0 rounded bg-muted px-1.5 py-0.5 text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
				children: e.badge
			}),
			r === "hover" && Zt(e) && /* @__PURE__ */ (0, U.jsx)(tn, {
				label: e.label,
				helper: /* @__PURE__ */ (0, U.jsx)(Xt, { field: e })
			})
		]
	});
}
function tn({ label: e, helper: t }) {
	return /* @__PURE__ */ (0, U.jsx)(fe, {
		placement: "top",
		trigger: /* @__PURE__ */ (0, U.jsx)("button", {
			type: "button",
			"aria-label": `About ${e}`,
			className: "shrink-0 cursor-help text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
			children: /* @__PURE__ */ (0, U.jsx)(d, {
				icon: It,
				className: "text-sm"
			})
		}),
		cardClassName: "max-w-xs whitespace-normal text-left text-xs font-normal text-foreground",
		children: t
	});
}
function nn({ field: e, label: t = e.label, size: n, helpDisplay: r }) {
	let { required: i, badge: a, labelIcon: o } = e;
	return /* @__PURE__ */ (0, U.jsxs)("span", {
		className: D("flex min-w-0 items-center gap-2", C[n]),
		children: [
			/* @__PURE__ */ (0, U.jsx)(l, {
				icon: o,
				className: "shrink-0 text-[15px] text-muted-foreground"
			}),
			/* @__PURE__ */ (0, U.jsx)("span", {
				className: "min-w-0 truncate",
				children: t
			}),
			i && /* @__PURE__ */ (0, U.jsx)("span", {
				className: "shrink-0 text-destructive",
				children: "*"
			}),
			a && /* @__PURE__ */ (0, U.jsx)("span", {
				className: "shrink-0 rounded bg-muted px-1.5 py-0.5 text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
				children: a
			}),
			r === "hover" && Zt(e) && /* @__PURE__ */ (0, U.jsx)(tn, {
				label: t,
				helper: /* @__PURE__ */ (0, U.jsx)(Xt, { field: e })
			})
		]
	});
}
function rn({ heading: e, actions: t, actionsOwner: n, size: r, helper: i, helpDisplay: a, children: o }) {
	let s = a === "hover" && !!i, [c, l] = (0, W.useState)(null), u = /* @__PURE__ */ (0, U.jsx)(Pt.Provider, {
		value: n !== void 0 && c ? {
			owner: n,
			element: c
		} : null,
		children: o
	});
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: D("col-span-full flex min-w-0 max-w-full flex-col", _[r]),
		children: [
			e != null && /* @__PURE__ */ (0, U.jsxs)("div", {
				"data-jsf-section-heading": !0,
				className: D("flex min-w-0 items-center gap-2 border-b border-border pb-1 font-semibold", C[r]),
				children: [e, (t != null || n !== void 0) && /* @__PURE__ */ (0, U.jsxs)("span", {
					className: "ml-auto flex shrink-0 items-center gap-1 font-normal",
					children: [t, n !== void 0 && /* @__PURE__ */ (0, U.jsx)("span", {
						ref: l,
						"data-jsf-section-actions": !0,
						className: "flex items-center empty:hidden"
					})]
				})]
			}),
			i && !s && /* @__PURE__ */ (0, U.jsx)("p", {
				className: "min-w-0 break-words text-xs text-muted-foreground",
				children: i
			}),
			u
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-error-display.js
function an({ id: e, errors: t }) {
	return /* @__PURE__ */ (0, U.jsx)("span", {
		id: e,
		"data-jsf-errors": !0,
		children: t.map((e, t) => /* @__PURE__ */ (0, U.jsx)("span", {
			className: "block",
			children: e.message
		}, `${e.schemaPath ?? ""}:${e.keyword ?? ""}:${e.message}:${t}`))
	});
}
function on({ id: e, errors: t, className: n }) {
	return t.length === 0 ? null : /* @__PURE__ */ (0, U.jsx)("p", {
		className: D("text-xs text-destructive", n),
		children: /* @__PURE__ */ (0, U.jsx)(an, {
			...e ? { id: e } : {},
			errors: t
		})
	});
}
function sn({ errors: e }) {
	return e.length === 0 ? null : /* @__PURE__ */ (0, U.jsxs)("div", {
		role: "alert",
		"aria-label": "Form errors",
		className: "rounded-md border border-destructive/40 bg-destructive/5 px-3 py-2 text-xs text-destructive",
		children: [/* @__PURE__ */ (0, U.jsx)("p", {
			className: "font-medium",
			children: "Review the following errors:"
		}), /* @__PURE__ */ (0, U.jsx)("ul", {
			className: "mt-1 list-disc space-y-0.5 pl-4",
			children: e.map((e, t) => /* @__PURE__ */ (0, U.jsx)("li", { children: e.instancePath ? `${e.instancePath}: ${e.message}` : e.message }, `${e.instancePath}:${e.schemaPath ?? ""}:${e.message}:${t}`))
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-tone.js
var cn = [
	"neutral",
	"slate",
	"violet",
	"amber",
	"sky",
	"teal",
	"indigo",
	"emerald",
	"rose"
], ln = {
	neutral: "bg-muted text-muted-foreground ring-border",
	slate: "bg-slate-100 text-slate-700 ring-slate-300/60 dark:bg-slate-400/10 dark:text-slate-300 dark:ring-slate-400/25",
	violet: "bg-violet-100 text-violet-700 ring-violet-300/60 dark:bg-violet-400/10 dark:text-violet-300 dark:ring-violet-400/25",
	amber: "bg-amber-100 text-amber-800 ring-amber-300/60 dark:bg-amber-400/10 dark:text-amber-300 dark:ring-amber-400/25",
	sky: "bg-sky-100 text-sky-700 ring-sky-300/60 dark:bg-sky-400/10 dark:text-sky-300 dark:ring-sky-400/25",
	teal: "bg-teal-100 text-teal-700 ring-teal-300/60 dark:bg-teal-400/10 dark:text-teal-300 dark:ring-teal-400/25",
	indigo: "bg-indigo-100 text-indigo-700 ring-indigo-300/60 dark:bg-indigo-400/10 dark:text-indigo-300 dark:ring-indigo-400/25",
	emerald: "bg-emerald-100 text-emerald-700 ring-emerald-300/60 dark:bg-emerald-400/10 dark:text-emerald-300 dark:ring-emerald-400/25",
	rose: "bg-rose-100 text-rose-700 ring-rose-300/60 dark:bg-rose-400/10 dark:text-rose-300 dark:ring-rose-400/25"
}, un = {
	neutral: "border-l-border dark:border-l-border",
	slate: "border-l-slate-400 dark:border-l-slate-500",
	violet: "border-l-violet-400 dark:border-l-violet-500",
	amber: "border-l-amber-400 dark:border-l-amber-500",
	sky: "border-l-sky-400 dark:border-l-sky-500",
	teal: "border-l-teal-400 dark:border-l-teal-500",
	indigo: "border-l-indigo-400 dark:border-l-indigo-500",
	emerald: "border-l-emerald-400 dark:border-l-emerald-500",
	rose: "border-l-rose-400 dark:border-l-rose-500"
}, dn = {
	neutral: "bg-muted-foreground dark:bg-muted-foreground",
	slate: "bg-slate-400 dark:bg-slate-500",
	violet: "bg-violet-400 dark:bg-violet-500",
	amber: "bg-amber-400 dark:bg-amber-500",
	sky: "bg-sky-400 dark:bg-sky-500",
	teal: "bg-teal-400 dark:bg-teal-500",
	indigo: "bg-indigo-400 dark:bg-indigo-500",
	emerald: "bg-emerald-400 dark:bg-emerald-500",
	rose: "bg-rose-400 dark:bg-rose-500"
};
function fn(e) {
	return typeof e == "string" && cn.includes(e);
}
function pn(e) {
	return fn(e) ? e : "neutral";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-item-summary.js
var mn = [
	"title",
	"name",
	"label",
	"id",
	"key"
], hn = "  ·  ", gn = ", ";
function _n(e, t) {
	let n = T(e["x-item"]) ? e["x-item"] : {}, r = jn(n.title), i = Mn(n.summary), a = Mn(n.badges), o = typeof n.glyph == "string" ? n.glyph : Sn(t);
	return {
		title: r.length > 0 ? r : mn,
		...typeof n.fallback == "string" && n.fallback ? { fallback: n.fallback } : {},
		...i.length > 0 ? { summary: i } : {},
		...o ? { glyph: o } : {},
		...typeof n.badge == "string" && n.badge ? { badge: n.badge } : {},
		...a.length > 0 ? { badges: a } : {},
		...typeof n.flag == "string" && n.flag ? { flag: n.flag } : {},
		...Array.isArray(n.actions) ? { actions: yn(n.actions) } : {},
		noun: Nn([n.noun, t?.title]) ?? "item",
		nounPlural: Nn([n.nounPlural, e.title]) ?? "items",
		...typeof n.empty == "string" && n.empty ? { empty: n.empty } : {}
	};
}
var vn = [
	"reorder",
	"duplicate",
	"remove"
];
function yn(e) {
	return e.filter((e) => vn.includes(e));
}
function bn(e, t) {
	return !e.actions || e.actions.includes(t);
}
function xn(e, t) {
	return e ? R(e, t).properties : {};
}
function Sn(e) {
	for (let [t, n] of Object.entries(xn(e, {}))) {
		let e = n["x-enum-icons"];
		if (Array.isArray(n.enum) && e && Object.keys(e).length > 0) return t;
	}
}
function Cn({ item: e, index: t, spec: n, itemSchema: r }) {
	let i = T(e) ? e : {}, a = xn(r, i), o = Nn((n.title ?? mn).map((e) => {
		let t = An(i[e]);
		return t && kn(a[e], t);
	})) ?? n.fallback ?? `Item ${t + 1}`, s = (n.summary ?? []).map((e) => On(i, e)).filter((e) => !!e).join(hn), c = (n.badges ?? []).map((e) => On(i, e)).filter((e) => !!e), l = n.glyph ? An(i[n.glyph]) : "", u = n.glyph ? a[n.glyph] : void 0, d = n.badge ? An(i[n.badge]) : "", f = n.badge ? a[n.badge] : void 0, p = f?.["x-enum-icons"]?.[d];
	return {
		title: o,
		...s ? { summary: s } : {},
		...n.glyph ? { glyph: {
			...u?.["x-enum-icons"]?.[l] ? { icon: u["x-enum-icons"][l] } : {},
			tone: pn(u?.["x-enum-tones"]?.[l]),
			...l ? { label: kn(u, l) } : {}
		} } : {},
		...d ? { badge: {
			...p ? { icon: p } : {},
			label: kn(f, d)
		} } : {},
		...c.length > 0 ? { badges: c } : {},
		...n.flag && i[n.flag] === !0 ? { flagged: !0 } : {}
	};
}
function wn(e) {
	return `Add ${e.noun ?? "item"}`;
}
function Tn(e, t) {
	return t === 0 ? Dn(e) : void 0;
}
function En(e, t) {
	return e.empty ? e.empty : (typeof t.description == "string" ? t.description.trim() : "") || void 0;
}
function Dn(e) {
	return `No ${e.nounPlural ?? "items"} yet`;
}
function On(e, t) {
	let { property: n, pattern: r } = typeof t == "string" ? {
		property: t,
		pattern: void 0
	} : t, i = An(e[n]);
	if (i) return r ? r.replace("{}", i) : i;
}
function kn(e, t) {
	let n = e?.["x-enum-labels"]?.[t];
	return typeof n == "string" && n ? n : t;
}
function An(e) {
	return e == null ? "" : Array.isArray(e) ? e.map(An).filter(Boolean).join(gn) : typeof e == "object" ? "" : String(e).trim();
}
function jn(e) {
	return typeof e == "string" ? [e] : Array.isArray(e) ? e.filter((e) => typeof e == "string" && !!e) : [];
}
function Mn(e) {
	return Array.isArray(e) ? e.flatMap((e) => typeof e == "string" && e ? [e] : T(e) && typeof e.property == "string" && e.property ? [{
		property: e.property,
		...typeof e.pattern == "string" && e.pattern ? { pattern: e.pattern } : {}
	}] : []) : [];
}
function Nn(e) {
	for (let t of e) {
		let e = typeof t == "string" ? t.trim() : "";
		if (e) return e;
	}
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-union-model.js
function Pn(e) {
	return e.flatMap((e) => {
		let t = e.oneOf ?? e.anyOf, n = e.type !== void 0 || e.properties !== void 0 || e.const !== void 0 || e.enum !== void 0;
		return t && !n ? Pn(t) : [e];
	});
}
function Fn(e) {
	let t = e.oneOf ?? e.anyOf, n = t && Pn(t);
	if (n && n.length > 1) {
		let e = n.map(G), t = n.length === 2 && n.some((e) => e.type === "string" && e.pattern), r = new Set(n.map((e) => `${e.format ?? ""}:${e.title ?? ""}`)).size > 1;
		if (!t && (r || new Set(e).size > 1 || e.includes("object") || e.includes("array"))) return n;
	}
	return Array.isArray(e.type) && e.type.length > 1 ? e.type.map((e) => ({ type: e })) : [];
}
function In(e) {
	return e.type === "string" && e.enum === void 0 && e.const === void 0 && e.pattern === void 0 && e.format === void 0;
}
function Ln(e) {
	if (e.length !== 2) return;
	let t = e.find((e) => e.type === "array"), n = e.find((e) => e !== t);
	if (!t || !n || !In(n)) return;
	let r = t.items;
	return r === void 0 || In(r) ? t : void 0;
}
function Rn(e) {
	return typeof e == "string" ? e === "" ? [] : [e] : e ?? [];
}
function zn(e) {
	if (!Array.isArray(e)) return e;
	if (e.length !== 0) return e.length === 1 && typeof e[0] == "string" ? e[0] : e;
}
function G(e) {
	return e.const === null ? "null" : e.const === void 0 ? e.properties || e.additionalProperties || Object.keys(Vn(e).properties).length ? "object" : e.type?.toString() ?? "value" : typeof e.const;
}
function Bn(e) {
	return e.title ?? e.allOf?.find((e) => e.title)?.title;
}
function Vn(e) {
	let t = ("allOf" in e ? e.allOf ?? [] : []).filter((e) => e.if === void 0).map(Vn);
	return {
		properties: Object.assign({}, ...t.map((e) => e.properties), e.properties),
		closed: e.additionalProperties === !1 || e.unevaluatedProperties === !1 || t.some((e) => e.closed)
	};
}
function Hn(e) {
	return e.default === void 0 ? e.const === void 0 ? e.enum?.length ? e.enum[0] : G(e) === "null" ? null : G(e) === "object" ? Object.fromEntries(Object.entries(Vn(e).properties).filter(([, e]) => e.const !== void 0 || e.default !== void 0).map(([e, t]) => [e, Hn(t)])) : e.type === "array" ? [] : e.type === "boolean" ? !1 : e.type === "integer" || e.type === "number" ? 0 : "" : e.const : e.default;
}
function Un(e, t) {
	if (typeof t == "string" && (typeof e.pattern == "string" && !new RegExp(e.pattern).test(t) || e.format === "date" && (!/^\d{4}-\d{2}-\d{2}$/.test(t) || Number.isNaN(Date.parse(t)) || new Date(t).toISOString().slice(0, 10) !== t) || e.format === "date-time" && (!/^\d{4}-\d{2}-\d{2}T/.test(t) || Number.isNaN(Date.parse(t))))) return !1;
	if (e.const !== void 0) return e.const === t;
	if (e.enum) return e.enum.includes(t);
	if (e.type === "null") return t === null;
	if (e.type === "array") return Array.isArray(t);
	let n = Pn([e]);
	if (n[0] !== e) return n.some((e) => Un(e, t));
	if (e.type === "object" || G(e) === "object") {
		if (!T(t)) return !1;
		let { properties: n, closed: r } = Vn(e);
		return r && Object.keys(t).some((e) => !(e in n)) ? !1 : Object.entries(n).every(([e, n]) => n.const === void 0 || t[e] === n.const);
	}
	return e.type === "integer" ? typeof t == "number" && Number.isInteger(t) : e.type === typeof t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-nullable-model.js
function Wn(e) {
	if (Array.isArray(e.type) && e.type.includes("null") && e.type.length > 1) {
		let t = e.type.filter((e) => e !== "null");
		return {
			...e,
			type: t.length === 1 ? t[0] : t,
			...e.enum ? { enum: e.enum.filter((e) => e !== null) } : {}
		};
	}
	let t = e.oneOf ? "oneOf" : "anyOf", n = e[t];
	if (n?.some((e) => e.type === "null" || e.const === null)) {
		let r = n.filter((e) => e.type !== "null" && e.const !== null);
		if (!r.length) return;
		let { [t]: i, ...a } = e;
		return r.length === 1 ? {
			...a,
			...r[0],
			...a.title === void 0 ? {} : { title: a.title }
		} : {
			...a,
			[t]: r
		};
	}
	if (e.enum?.includes(null) && e.enum.length > 1 && e.type === void 0) return {
		...e,
		enum: e.enum.filter((e) => e !== null)
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-resolve.js
function Gn(e) {
	return q(e) ? typeof e.additionalProperties == "object" && e.additionalProperties !== null || !!e.patternProperties && Object.keys(e.patternProperties).length > 0 : !1;
}
function Kn(e) {
	let t = e.patternProperties;
	if (t && Object.keys(t).length !== 0) return Object.entries(t).map(([e, t]) => ({
		pattern: e,
		schema: t
	}));
}
function K(e, t) {
	return Array.isArray(e.type) ? e.type.includes(t) : e.type === t;
}
function q(e) {
	return K(e, "object") ? !0 : e.type === void 0 ? e.properties !== void 0 || e.required !== void 0 || e.additionalProperties !== void 0 || e.patternProperties !== void 0 || e.propertyNames !== void 0 || e.unevaluatedProperties !== void 0 ? !0 : e.allOf?.some((e) => e.if === void 0 && e.then === void 0 && q(e)) ?? !1 : !1;
}
function qn(e) {
	let t = e["x-enum-labels"], n = e["x-enum-icons"], r = e["x-enum-descriptions"], i = e["x-enum-tones"];
	return (e.enum ?? []).map((e) => {
		let a = String(e), o = t?.[a], s = n?.[a], c = r?.[a], l = i?.[a], u = typeof o == "string" && o && o !== a;
		return {
			value: a,
			label: u ? `${o} (${a})` : a,
			...u ? { name: o } : {},
			...typeof s == "string" && s ? { icon: s } : {},
			...typeof c == "string" && c ? { description: c } : {},
			...fn(l) ? { tone: l } : {}
		};
	});
}
function Jn(e) {
	let t = e["x-enum-display"];
	if (t === "combobox" || t === "radio" || t === "grid" || t === "segmented") return t;
	let n = e["x-enum-icons"];
	if (n && Object.keys(n).length > 0) return "grid";
}
function Yn(e) {
	let t = e["x-array-display"];
	return t === "filter-pills" || t === "accordion" || t === "cards" || t === "stacked" || t === "list" ? t : void 0;
}
function Xn(e) {
	let t = e["x-help-display"];
	return t === "inline" || t === "hover" ? t : void 0;
}
function Zn(e) {
	let t = typeof e.description == "string" ? e.description.trim() : "", n = e["x-help"], r = T(n) && typeof n.body == "string" ? n.body.trim() : "";
	return t && r && r !== t ? `${t} ${r}` : t || r || void 0;
}
function Qn(e, t) {
	if (typeof e == "string" && e) return (0, W.createElement)(l, {
		icon: e,
		className: "size-4 text-muted-foreground/70"
	});
	if (typeof t == "string" && t) return (0, W.createElement)("span", { className: "text-sm text-muted-foreground" }, t);
}
function $n(e) {
	let t = [...e.anyOf ?? [], ...e.oneOf ?? []], n = t.every((e) => e.enum?.length || typeof e.const == "string"), r = t.filter((e) => e.enum?.length || n && typeof e.const == "string"), i = r[0];
	if (i) return {
		...i,
		enum: [...new Set(r.flatMap((e) => e.enum ?? [e.const]))],
		"x-enum-labels": Object.assign({}, ...r.map((e) => e["x-enum-labels"])),
		"x-enum-icons": Object.assign({}, ...r.map((e) => e["x-enum-icons"])),
		"x-enum-descriptions": Object.assign({}, ...r.map((e) => e["x-enum-descriptions"]))
	};
}
function er(e) {
	let t = e["x-clicky-lookup"];
	if (T(t) && typeof t.url == "string" && typeof t.filter == "string") return t;
}
function J(e) {
	let t = Wn(e.prop);
	if (t) return {
		...J({
			...e,
			prop: t
		}),
		nullable: !0
	};
	let { key: n, prop: r, required: i, value: a, onChange: o } = e, s = r["x-icon"], c = r["x-layout"], l = typeof c == "string" && c !== "" ? c : void 0, u = r["x-label-position"], d = l ?? (u === "top" ? "stack" : u === "left" ? "inline" : void 0), f = Qn(r["x-input-prefix-icon"], r["x-input-prefix"]), p = Qn(r["x-input-suffix-icon"], r["x-input-suffix"]), m = typeof r["x-label-classes"] == "string" ? r["x-label-classes"] : void 0, h = typeof r["x-input-classes"] == "string" ? r["x-input-classes"] : void 0, g = r["x-col-span"] === "full" ? "full" : typeof r["x-col-span"] == "number" && Number.isFinite(r["x-col-span"]) ? r["x-col-span"] : void 0, _ = tr(r), v = Zn(r), y = Xn(r), b = {
		key: n,
		kind: "string",
		label: typeof r.title == "string" ? r.title : n,
		required: i,
		schema: r,
		value: a,
		onChange: o,
		...r.readOnly === !0 ? { readOnly: !0 } : {},
		...r.writeOnly === !0 ? { writeOnly: !0 } : {},
		...r["x-disabled"] === !0 ? { disabled: !0 } : {},
		...typeof r.description == "string" ? { description: r.description } : {},
		...v ? { helper: v } : {},
		...y ? { helpDisplay: y } : {},
		...s != null && s !== "" ? { labelIcon: s } : {},
		...d ? { layout: d } : {},
		...f ? { prefix: f } : {},
		...p ? { suffix: p } : {},
		...m ? { labelClassName: m } : {},
		...h ? { inputClassName: h } : {},
		...g == null ? {} : { colSpan: g }
	};
	if (typeof r.format == "string" && e.extensions?.formats.has(r.format)) return {
		...b,
		kind: "custom",
		format: r.format
	};
	let x = er(r);
	if (x) return {
		...b,
		kind: "lookup",
		lookup: x,
		options: [],
		allowCustomValue: x.multi !== !0
	};
	if (r.format === "json") return {
		...b,
		kind: "json"
	};
	if (Fn(r).length > 1) return {
		...b,
		kind: "union"
	};
	if (Array.isArray(r.enum) && r.enum.length > 0) {
		let e = Jn(r);
		return {
			...b,
			kind: "enum",
			options: qn(r),
			...e ? { display: e } : {}
		};
	}
	let S = $n(r);
	if (S) return {
		...b,
		kind: "enum",
		options: qn(S)
	};
	let C = r.anyOf?.find((e) => e.type === "string" && typeof e.pattern == "string");
	if (r.anyOf?.length === 2 && C) {
		let t = r.anyOf.find((e) => e !== C);
		if (t && (t.type === "number" || t.type === "integer" || t.type === "boolean" || t.format === "date" || t.format === "date-time")) {
			let n = {
				...r,
				...t
			};
			return delete n.anyOf, J({
				...e,
				prop: n
			});
		}
	}
	if (r.format === "date" || r.format === "date-time" || r.format === "date-math") return {
		...b,
		kind: "date",
		dateFormat: r.format
	};
	if (r.format === "textarea" && K(r, "string")) return {
		...b,
		kind: "textarea"
	};
	if (r.format === "md" && K(r, "string")) {
		let e = r["x-md-editor"];
		return {
			...b,
			kind: "markdown",
			...T(e) ? { markdownOptions: e } : {}
		};
	}
	if (K(r, "boolean")) return {
		...b,
		kind: "boolean"
	};
	if (K(r, "integer") || K(r, "number")) return {
		...b,
		kind: "number",
		coerceNumber: !0,
		...r.format === "percent" ? { unit: "%" } : {},
		...typeof r.minimum == "number" ? { minimum: r.minimum } : {}
	};
	if (K(r, "array")) {
		let e = Yn(r), t = r.items;
		return {
			...b,
			kind: "array",
			...t ? { itemSchema: t } : {},
			...typeof r.minItems == "number" ? { minItems: r.minItems } : {},
			...typeof r.maxItems == "number" ? { maxItems: r.maxItems } : {},
			...e ? { arrayDisplay: e } : {},
			...e === "accordion" ? { itemSpec: _n(r, t) } : {},
			...e === "accordion" && !y ? { helpDisplay: "hover" } : {},
			...t && Array.isArray(t.enum) ? { options: qn(t) } : {},
			...d ? { layout: d } : {}
		};
	}
	if (Gn(r)) {
		let e = typeof r.additionalProperties == "object" && r.additionalProperties !== null ? r.additionalProperties : void 0, t = Kn(r), n = _ || t ? !0 : r.additionalProperties !== !1;
		return {
			...b,
			kind: "string-map",
			...e ? { valueSchema: e } : {},
			...t ? { valuePatternSchemas: t } : {},
			...r.properties ? { knownProperties: r.properties } : {},
			allowExtraKeys: n,
			..._ ? { keyOptions: _ } : {},
			...d ? { layout: d } : {}
		};
	}
	if (q(r)) {
		let e = T(a) ? a : {}, t = R(r, e);
		if (Object.keys(t.properties).length > 0 || r.properties) return {
			...b,
			kind: "object",
			objectProperties: t.properties,
			...t.required.length > 0 ? { objectRequired: t.required } : {},
			...d ? { layout: d } : {}
		};
	}
	return q(r) ? {
		...b,
		kind: "string-map",
		allowExtraKeys: r.additionalProperties !== !1,
		..._ ? { keyOptions: _ } : {},
		...d ? { layout: d } : {}
	} : b;
}
function tr(e) {
	let t = e.propertyNames;
	if (t && Array.isArray(t.enum) && t.enum.length !== 0) return qn(t);
}
function nr(e) {
	let t = er(e);
	if (t) return t.multi === !0;
	let n = Yn(e);
	if (n === "stacked" || n === "list" || n === "filter-pills") return !1;
	let r = e.items;
	return Array.isArray(r?.enum) ? r.enum.length > 0 : rr(r) !== void 0;
}
function rr(e) {
	if (!e) return "string";
	if (e.enum === void 0 && e.const === void 0 && e.properties === void 0 && e.items === void 0 && e.additionalProperties === void 0 && e.allOf === void 0 && e.oneOf === void 0 && e.anyOf === void 0) {
		if (e.type === void 0 || K(e, "string")) return "string";
		if (K(e, "integer")) return "integer";
		if (K(e, "number")) return "number";
	}
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-defaults.js
function ir(e, t) {
	return ar(e, t, /* @__PURE__ */ new Set());
}
function ar(e, t, n) {
	if (n.has(e)) return t;
	let r = new Set(n).add(e), i = t, a = Math.min(100, Object.keys(e.properties ?? {}).length + (e.allOf?.length ?? 0) + 2);
	for (let t = 0; t < a; t += 1) {
		let { properties: t } = R(e, i), n = !1, a = i;
		for (let [e, o] of Object.entries(t)) {
			let t = a[e], s = t, c = !1;
			if (t === void 0 && o.default !== void 0 && (s = or(o.default), c = !0), q(o) && !Gn(o)) {
				let e = T(s) ? s : {}, t = ar(o, e, r);
				t !== e && (s = t, c = !0);
			}
			c && (n || (a = { ...i }), a[e] = s, n = !0);
		}
		if (!n) break;
		i = a;
	}
	return i;
}
function or(e) {
	return Array.isArray(e) ? e.map(or) : T(e) ? Object.fromEntries(Object.entries(e).map(([e, t]) => [e, or(t)])) : e;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-listener-paths.js
var sr = "/";
function cr(e) {
	return e.includes(sr);
}
function lr(e, t) {
	let n = t.split(sr);
	if (n.some((e) => e === "")) throw Error(`${e}: target "${t}" has an empty path segment`);
	return n;
}
function ur({ properties: e, value: t, target: n, apply: r }) {
	let [i = "", ...a] = n.split(sr), o = e[i];
	if (!o) return;
	let s = dr(o, t[i], a, r);
	s && (e[i] = s);
}
function dr(e, t, n, r) {
	let [i, ...a] = n;
	if (i === void 0) return r(e);
	if (fr(e)) {
		if (!e.items) return;
		let t = dr(e.items, {}, n, r);
		return t && {
			...e,
			items: t
		};
	}
	let o = T(t) ? t : {}, s = R(e, o).properties[i];
	if (!s) return;
	let c = dr(s, o[i], a, r);
	return c && {
		...e,
		allOf: [...e.allOf ?? [], { properties: { [i]: c } }]
	};
}
function fr(e) {
	return e.items === void 0 ? Array.isArray(e.type) ? e.type.includes("array") : e.type === "array" : !0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-listeners.js
var pr = [
	"require",
	"optional",
	"reset",
	"set"
], mr = [
	[
		"hide",
		"x-hidden",
		!0
	],
	[
		"show",
		"x-hidden",
		!1
	],
	[
		"disable",
		"x-disabled",
		!0
	],
	[
		"enable",
		"x-disabled",
		!1
	]
], hr = [
	["hide", "show"],
	["enable", "disable"],
	["require", "optional"]
], gr = [
	"hide",
	"show",
	"enable",
	"disable",
	"require",
	"optional",
	"reset"
], _r = {
	...Object.fromEntries([
		"type",
		"properties",
		"items",
		"additionalProperties",
		"patternProperties",
		"allOf",
		"anyOf",
		"oneOf",
		"if",
		"then",
		"else",
		"not",
		"$ref",
		"$defs"
	].map((e) => [e, "it changes the field's shape; use an allOf branch"])),
	required: "use require/optional",
	default: "a patch changes presentation, not values; use set/reset",
	const: "a patch changes presentation, not values; use set/reset",
	"x-on-change": "listeners cannot be patched in",
	"x-on-load": "listeners cannot be patched in"
};
function vr(e, t, n) {
	let { properties: r, required: i } = R(e, t), a = new Set(i), o = jr(e), s = [...br(e, t), ...Object.entries(r).flatMap(([e, t]) => Tr(e, t).map((t) => ({
		listener: t,
		source: Sr(e)
	})))];
	for (let { listener: e, source: i } of s) {
		let s = Er({
			listener: e,
			source: i,
			self: t,
			known: o,
			options: n
		});
		for (let [e, n, a] of mr) for (let o of Y(s, e)) ur({
			properties: r,
			value: t,
			target: o,
			apply: (e) => yr({
				...e,
				[n]: a
			}, n, a, i.label)
		});
		for (let e of Y(s, "require")) r[e] && a.add(e);
		for (let e of Y(s, "optional")) a.delete(e);
		for (let [e, n] of Object.entries(s.patch ?? {})) ur({
			properties: r,
			value: t,
			target: e,
			apply: (e) => ({
				...e,
				...n
			})
		});
	}
	return {
		properties: r,
		required: [...a]
	};
}
function yr(e, t, n, r) {
	if (t !== "x-hidden") return e;
	if (n) return {
		...e,
		"x-hidden-by": r
	};
	let { "x-hidden-by": i, ...a } = e;
	return a;
}
function br(e, t) {
	let n = xr(e["x-on-load"], "#/x-on-load");
	for (let { branch: r, pointer: i } of at(e, t)) n.push(...xr(r["x-on-load"], `#${i}/x-on-load`));
	for (let [r, i] of (e.allOf ?? []).entries()) {
		if (i.if === void 0 && i.then === void 0) {
			n.push(...xr(i["x-on-load"], `#/allOf/${r}/x-on-load`));
			continue;
		}
		let e = Ve(i.if, t) ? "then" : "else";
		n.push(...xr(i[e]?.["x-on-load"], `#/allOf/${r}/${e}/x-on-load`));
	}
	return n;
}
function xr(e, t) {
	if (e === void 0) return [];
	if (!Array.isArray(e)) throw Error(`x-on-load at ${t} must be an array of listeners, got ${typeof e}`);
	return e.map((e, n) => ({
		listener: e,
		source: {
			label: `x-on-load at ${t}/${n}`,
			key: "",
			load: !0
		}
	}));
}
function Sr(e) {
	return {
		label: `x-on-change on "${e}"`,
		key: e,
		load: !1
	};
}
function Cr(e, t) {
	let n = {
		...t.value,
		[t.key]: t.next
	}, r = jr(e), i = /* @__PURE__ */ new Set(), a = [t.key];
	for (let o = a.shift(); o !== void 0; o = a.shift()) {
		if (i.has(o)) continue;
		i.add(o);
		let { properties: s } = R(e, n), c = {
			root: t.root === t.value ? n : t.root,
			...t.evaluate ? { evaluate: t.evaluate } : {}
		};
		for (let e of Tr(o, s[o])) {
			let t = Er({
				listener: e,
				source: Sr(o),
				self: n,
				known: r,
				options: c
			});
			for (let [e, r] of wr(t, s)) Object.is(n[e], r) || (n = { ...n }, r === void 0 ? delete n[e] : n[e] = r, a.push(e));
		}
	}
	return n;
}
function wr(e, t) {
	return [...Y(e, "reset").map((e) => {
		let n = t[e]?.default;
		return [e, n === void 0 ? void 0 : or(n)];
	}), ...Object.entries(e.set ?? {}).map(([e, t]) => [e, or(t)])];
}
function Tr(e, t) {
	let n = t?.["x-on-change"];
	if (n === void 0) return [];
	if (!Array.isArray(n)) throw Error(`"${e}": x-on-change must be an array of listeners, got ${typeof n}`);
	return n;
}
function Er({ listener: e, source: t, self: n, known: r, options: i }) {
	return Or(t, e, r), e.else && Or(t, e.else, r), Dr(e, t, n, i) ? e : e.else ?? {};
}
function Dr(e, { label: t, key: n, load: r }, i, a) {
	if (e.when === void 0) return !0;
	let { expr: o, ...s } = e.when, c = Object.keys(s).length > 0, l = r ? i : i[n];
	if (!c && o === void 0) throw Error(`${t}: when states nothing it can evaluate`);
	if (o !== void 0 && typeof o != "string") throw Error(`${t}: when.expr must be a string, got ${typeof o}`);
	if (o !== void 0 && !a.evaluate) throw Error(`${t}: when.expr "${o}" needs the form's expressionEvaluator`);
	if (c) {
		let e = Le(s, l);
		if (e === void 0) throw Error(`${t}: when states nothing it can evaluate (${JSON.stringify(s)})`);
		if (!e) return !1;
	}
	if (o === void 0 || !a.evaluate) return !0;
	let u = a.evaluate({
		expr: o,
		key: n,
		value: l,
		self: i,
		root: a.root
	});
	if (typeof u != "boolean") throw Error(`${t}: expressionEvaluator returned ${typeof u} for "${o}", expected boolean`);
	return u;
}
function Or(e, t, n) {
	let { label: r } = e;
	if (t.set !== void 0 && !T(t.set)) throw Error(`${r}: set must be an object of target → value`);
	if (e.load) {
		let e = pr.find((e) => t[e] !== void 0);
		if (e) throw Error(`${r}: ${e} is not allowed in x-on-load, which only derives state (hide/show/enable/disable/patch)`);
	}
	let i = Object.keys(t.set ?? {});
	for (let e of pr) {
		let n = (e === "set" ? i : Y(t, e)).find(cr);
		if (n !== void 0) throw Error(`${r}: ${e} "${n}" cannot take a path; value and required actions act on sibling keys only`);
	}
	for (let e of [...gr.flatMap((e) => Y(t, e)), ...i]) kr(r, e, n);
	let a = [...hr.map(([e, n]) => [
		e,
		Y(t, e),
		n,
		Y(t, n)
	]), [
		"reset",
		Y(t, "reset"),
		"set",
		i
	]];
	for (let [e, t, n, i] of a) {
		let a = t.find((e) => i.includes(e));
		if (a !== void 0) throw Error(`${r}: both ${e} and ${n} "${a}"`);
	}
	Ar(r, t, n);
}
function kr(e, t, n) {
	if (cr(t) && n.has(t)) throw Error(`${e}: target "${t}" is both a declared key and a path`);
	let [r = ""] = lr(e, t);
	if (!n.has(r)) throw Error(`${e}: unknown target "${t}"`);
}
function Ar(e, t, n) {
	let r = t.patch;
	if (r !== void 0) {
		if (!T(r)) throw Error(`${e}: patch must be an object of target → keywords`);
		for (let [i, a] of Object.entries(r)) {
			if (kr(e, i, n), !T(a)) throw Error(`${e}: patch "${i}" must be an object of keywords`);
			for (let t of Object.keys(a)) {
				let n = _r[t];
				if (n) throw Error(`${e}: patch "${i}" may not set ${t} (${n})`);
			}
			for (let [n, r] of mr) if (r in a && Y(t, n).includes(i)) throw Error(`${e}: both ${n} and patch ${r} on "${i}"`);
		}
	}
}
function Y(e, t) {
	let n = e[t];
	if (n === void 0) return [];
	if (!Array.isArray(n)) throw Error(`x-on-change: ${t} must be an array of property keys, got ${typeof n}`);
	return n;
}
function jr(e) {
	let t = new Set(Object.keys(e.properties ?? {}));
	for (let n of Ie(e)) for (let e of Object.keys(n.properties ?? {})) t.add(e);
	for (let n of e.allOf ?? []) for (let e of [n, ...Ie(n)]) for (let n of Object.keys(e?.properties ?? {})) t.add(n);
	return t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-array-view.js
function Mr(e, t) {
	return {
		...Nr(e, t),
		layoutMode: t.layout.mode
	};
}
function Nr(e, t) {
	return {
		hideReadOnlyFields: t.hideReadOnlyFields,
		valueCells: t.viewOnly || e.readOnly === !0,
		...t.rootValue ? { rootValue: t.rootValue } : {},
		...t.expressionEvaluator ? { evaluate: t.expressionEvaluator } : {}
	};
}
function Pr(e, t, n) {
	let r = e, i = (t.length > 0 ? t : [{}]).map((e) => {
		let t = T(e) ? e : {};
		return vr(r, t, {
			root: n.rootValue ?? t,
			...n.evaluate ? { evaluate: n.evaluate } : {}
		}).properties;
	}), a = [...new Set(i.flatMap((e) => Object.keys(e)))].flatMap((e) => {
		let t = i.map((t) => t[e]).find((e) => e !== void 0 && Fr(e, n));
		return t ? [[e, t]] : [];
	});
	return {
		columns: Pe(Ue(a), r["x-order"]),
		rows: t.length > 0 ? i : []
	};
}
function Fr(e, t) {
	return e["x-hidden"] !== !0 && !(t.hideReadOnlyFields && e.readOnly === !0) && (e.writeOnly !== !0 || !t.valueCells && e.readOnly !== !0);
}
function Ir(e, t) {
	if (e.arrayDisplay === "accordion") return t.layoutMode === "inline" ? "inline" : "stack";
	if (e.layout === "table") return "grid";
	let n = e.schema["x-table-max-columns"] ?? 4;
	if (!Number.isInteger(n) || n < 1) throw Error(`${e.key}: x-table-max-columns must be a positive integer, got ${JSON.stringify(n)}`);
	let r = Array.isArray(e.value) ? e.value : [], { columns: i } = Pr(e.itemSchema ?? { type: "object" }, r, t);
	return i.some(([e, t]) => Lr(e, t)) ? "inline" : i.length <= n ? "grid" : "inline";
}
function Lr(e, t) {
	let n = J({
		key: e,
		prop: t,
		required: !1,
		value: void 0,
		onChange: () => {}
	});
	return n.kind === "object" || n.kind === "string-map" || n.kind === "array" && tt(n.itemSchema);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-filter.js
function Rr({ key: e, prop: t, filter: n, value: r }) {
	let i = n.trim().toLowerCase();
	if (!i || e.toLowerCase().includes(i) || t.title?.toLowerCase().includes(i)) return !0;
	if (t.format === "password") return !1;
	if (Array.isArray(r)) return r.some((e) => Rr({
		key: "",
		prop: t.items ?? {},
		filter: n,
		value: e
	}));
	if (T(r)) {
		let { properties: e } = R(t, r), i = Gn(t) || q(t) && !t.properties && Object.keys(e).length === 0;
		return [.../* @__PURE__ */ new Set([...Object.keys(e), ...Object.keys(r)])].some((a) => {
			let o = e[a] ?? Object.entries(t.patternProperties ?? {}).find(([e]) => new RegExp(e).test(a))?.[1] ?? (T(t.additionalProperties) ? t.additionalProperties : i ? { type: "string" } : void 0);
			return o !== void 0 && Rr({
				key: a,
				prop: o,
				filter: n,
				value: r[a]
			});
		});
	}
	if (r == null) return !1;
	let a = String(r).toLowerCase(), o = t["x-enum-labels"]?.[String(r)];
	return a.includes(i) || !!o?.toLowerCase().includes(i);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-errors.js
function X(e, t) {
	return `${e}/${String(t).replaceAll("~", "~0").replaceAll("/", "~1")}`;
}
function zr(e, t) {
	return e.filter((e) => e.instancePath === t || e.instancePath.startsWith(`${t}/`)).length;
}
function Br(e, t) {
	return e.filter((e) => e.instancePath === t);
}
function Vr({ schema: e, value: t, errors: n, hiddenKeys: r, viewOnly: i, hideReadOnlyFields: a, hideEmpty: o, fieldFilter: s, pre: c, extensions: l, rootValue: u = t, instancePath: d = "", expressionEvaluator: f }) {
	let p = /* @__PURE__ */ new Set();
	return Hr(e, t, d, p, {
		hiddenKeys: new Set(r ?? []),
		viewOnly: i,
		hideReadOnlyFields: a,
		hideEmpty: o,
		pre: c,
		...l ? { extensions: l } : {},
		rootValue: u,
		root: !0,
		...s ? { fieldFilter: s } : {},
		...f ? { expressionEvaluator: f } : {}
	}), n.filter((e) => !p.has(e.instancePath));
}
function Hr(e, t, n, r, i) {
	let { properties: a, required: o } = vr(e, t, {
		root: i.rootValue,
		...i.expressionEvaluator ? { evaluate: i.expressionEvaluator } : {}
	}), s = i.root && typeof e["x-discriminator"] == "string" ? e["x-discriminator"] : void 0, c = s != null && (t[s] == null || t[s] === "");
	for (let [e, l] of Object.entries(a)) {
		if (l["x-hidden"] || i.root && i.hiddenKeys.has(e) || i.root && i.fieldFilter && !Rr({
			key: e,
			prop: l,
			filter: i.fieldFilter,
			value: t[e]
		}) || s && (c ? e !== s : e === s)) continue;
		let a = Gr(J({
			key: e,
			prop: l,
			required: o.includes(e),
			value: t[e],
			onChange: () => {},
			...i.extensions ? { extensions: i.extensions } : {}
		}), l, t[e], i.rootValue, i.pre);
		if (!a || i.hideReadOnlyFields && a.readOnly || Ur(a, i) || i.hideEmpty && We(a.value)) continue;
		let u = X(n, e);
		r.add(u), Kr(a, u, r, {
			...i,
			root: !1,
			viewOnly: Wr(a, i)
		});
	}
}
function Ur(e, t) {
	return e.writeOnly === !0 && (t.viewOnly || e.readOnly === !0);
}
function Wr(e, t) {
	return t.viewOnly || e.readOnly === !0;
}
function Gr(e, t, n, r, i) {
	let a = e;
	for (let e of i) {
		if (!a) return null;
		a = e(a, {
			key: a.key,
			prop: t,
			value: n,
			rootValue: r
		});
	}
	return a;
}
function Kr(e, t, n, r) {
	e.kind === "object" ? Hr(e.schema, T(e.value) ? e.value : {}, t, n, r) : e.kind === "array" ? qr(e, t, n, r) : e.kind === "string-map" && Yr(e, t, n, r);
}
function qr(e, t, n, r) {
	if (e.arrayDisplay === "filter-pills" || e.arrayDisplay !== "stacked" && (Jr(e) || rr(e.itemSchema))) return;
	let i = e.itemSchema ?? { type: "string" }, a = e.arrayDisplay !== "stacked" && tt(i) && Ir(e, {
		hideReadOnlyFields: r.hideReadOnlyFields,
		valueCells: Wr(e, r),
		layoutMode: "stacked",
		rootValue: r.rootValue,
		...r.expressionEvaluator ? { evaluate: r.expressionEvaluator } : {}
	}) === "grid";
	for (let [o, s] of (Array.isArray(e.value) ? e.value : []).entries()) {
		let c = X(t, o);
		if (a) {
			Hr(i, T(s) ? s : {}, c, n, r);
			continue;
		}
		let l = J({
			key: `${e.key}[${o}]`,
			prop: i,
			required: !1,
			value: s,
			onChange: () => {},
			...r.extensions ? { extensions: r.extensions } : {}
		});
		Ur(l, r) || (n.add(c), Kr(l, c, n, {
			...r,
			viewOnly: Wr(l, r)
		}));
	}
}
function Jr(e) {
	return e.options && e.options.length > 0 ? !0 : Array.isArray(e.itemSchema?.enum) && e.itemSchema.enum.length > 0;
}
function Yr(e, t, n, r) {
	let i = T(e.value) ? e.value : {}, a = e.knownProperties ?? {}, o = [...Object.keys(a), ...Object.keys(i).filter((e) => !(e in a))];
	for (let s of o) {
		let o = a[s] ?? Xr(e, s), c = X(t, s), l = J({
			key: s,
			prop: o,
			required: !1,
			value: i[s],
			onChange: () => {},
			...r.extensions ? { extensions: r.extensions } : {}
		});
		Ur(l, r) || (n.add(c), Kr(l, c, n, {
			...r,
			viewOnly: Wr(l, r)
		}));
	}
}
function Xr(e, t) {
	for (let n of e.valuePatternSchemas ?? []) try {
		if (new RegExp(n.pattern).test(t)) return n.schema;
	} catch {
		continue;
	}
	return e.valueSchema ?? { type: "string" };
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/form-lookup-context.js
var Zr = (0, W.createContext)({ handlers: /* @__PURE__ */ new Map() });
function Qr(e) {
	let { fetcher: t, handlers: n } = (0, W.useContext)(Zr);
	return e && n.get(e.url) || t;
}
function $r(e, t) {
	if (!e || !t) return "";
	let n = e;
	for (let e of t.split(".")) {
		if (typeof n != "object" || !n) return "";
		n = n[e];
	}
	return typeof n == "string" || typeof n == "number" ? String(n) : "";
}
function ei(e, t) {
	let n = e.scope;
	if (!n) return {};
	let r = $r(t, n.from);
	if (!r) return {};
	let i = n.map ? n.map[r] ?? [] : [r];
	return i.length === 0 ? {} : { [n.param]: i.join(n.join ?? ",") };
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/FormLookupProvider.js
var ti = /* @__PURE__ */ new Map();
function ni({ fetcher: e, handlers: t = ti, children: n }) {
	let r = (0, W.useContext)(Zr), i = (0, W.useMemo)(() => {
		let n = e ?? r.fetcher;
		return {
			...n ? { fetcher: n } : {},
			handlers: t.size === 0 ? r.handlers : new Map([...r.handlers, ...t])
		};
	}, [
		e,
		t,
		r
	]);
	return /* @__PURE__ */ (0, U.jsx)(Zr.Provider, {
		value: i,
		children: n
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/form-connection-context.js
var ri = (0, W.createContext)(void 0);
function ii() {
	return (0, W.useContext)(ri);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-discriminator.js
function ai({ schema: e, value: t, onChange: n, ctx: r, discKey: i, hiddenKeys: a = [] }) {
	let o = e.properties?.[i];
	if (!o) return /* @__PURE__ */ (0, U.jsx)(U.Fragment, { children: r.render.renderObjectFields(e, t, n, r, { hiddenKeys: a }) });
	let s = t[i], c = (e.required ?? []).includes(i);
	if (s == null || s === "") {
		let e = r.render.renderFieldNodes({
			key: i,
			prop: o,
			required: c,
			value: s,
			onChange: (e) => n({
				...t,
				[i]: e
			}),
			instancePath: X(r.instancePath, i)
		}, r);
		return /* @__PURE__ */ (0, U.jsxs)("div", {
			className: "col-span-full flex flex-col gap-2",
			children: [/* @__PURE__ */ (0, U.jsx)("h3", {
				className: D("font-semibold", C[r.size]),
				children: typeof o.title == "string" && o.title ? o.title : i
			}), e?.value]
		});
	}
	let u = r.render.renderObjectFields(e, t, n, r, { hiddenKeys: [...a, i] });
	if (a.includes(i)) return /* @__PURE__ */ (0, U.jsx)(U.Fragment, { children: u });
	let d = String(s);
	return /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [/* @__PURE__ */ (0, U.jsxs)("div", {
		className: "col-span-full flex items-center justify-between rounded-md border border-input px-3 py-2",
		children: [/* @__PURE__ */ (0, U.jsxs)("span", {
			className: D("flex items-center gap-2 font-medium", C[r.size]),
			children: [/* @__PURE__ */ (0, U.jsx)(l, {
				icon: si(o, d),
				className: "text-lg text-foreground"
			}), /* @__PURE__ */ (0, U.jsx)("span", { children: oi(o, d) })]
		}), !r.readOnly && /* @__PURE__ */ (0, U.jsxs)("button", {
			type: "button",
			onClick: () => {
				let e = { ...t };
				delete e[i], n(e);
			},
			className: "text-xs font-medium text-primary hover:underline",
			children: ["Change ", typeof o.title == "string" && o.title ? o.title.toLowerCase() : i]
		})]
	}), u] });
}
function oi(e, t) {
	let n = e["x-enum-labels"]?.[t];
	return typeof n == "string" && n ? n : t;
}
function si(e, t) {
	let n = e["x-enum-icons"]?.[t];
	return typeof n == "string" && n ? n : void 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-refs.js
function ci(e) {
	let t = e, n = /* @__PURE__ */ new Map(), r = /* @__PURE__ */ new Set(), i = !1, a = (e) => {
		if (n.has(e)) return n.get(e);
		if (r.has(e)) return {
			format: "json",
			description: "↻ recursive schema"
		};
		let a = fi(t, e);
		if (!hi(a)) {
			i = !0;
			return;
		}
		r.add(e);
		let s = o(a);
		return r.delete(e), n.set(e, s), s;
	}, o = (e) => {
		if (Array.isArray(e)) {
			let t = !1, n = e.map((e) => {
				let n = o(e);
				return n !== e && (t = !0), n;
			});
			return t ? n : e;
		}
		if (e && typeof e == "object") {
			let t = e, n = t.$ref;
			if (typeof n == "string" && di(n)) {
				let e = a(n);
				if (!e) return s(t);
				let r = {}, i = !1;
				for (let [e, n] of Object.entries(t)) e !== "$ref" && (r[e] = o(n), i = !0);
				return i ? li(e, r) : e;
			}
			let r = !1, i = {};
			for (let [e, n] of Object.entries(t)) {
				let t = o(n);
				i[e] = t, t !== n && (r = !0);
			}
			return r ? i : e;
		}
		return e;
	}, s = (e) => {
		let t = !1, n = {};
		for (let [r, i] of Object.entries(e)) {
			if (r === "$ref") {
				n[r] = i;
				continue;
			}
			let e = o(i);
			n[r] = e, e !== i && (t = !0);
		}
		return t ? n : e;
	};
	if (!Object.hasOwn(t, "$defs")) return o(e);
	let { $defs: c, ...l } = t, u = o(l);
	return i ? {
		...u,
		$defs: o(c)
	} : u;
}
function li(e, t) {
	let n = {
		...e,
		...t
	};
	mi(e.properties) && mi(t.properties) && (n.properties = {
		...e.properties,
		...t.properties
	}), Array.isArray(e.required) && Array.isArray(t.required) && (n.required = [.../* @__PURE__ */ new Set([...e.required, ...t.required])]);
	let r = [...Array.isArray(e.allOf) ? e.allOf : [], ...Array.isArray(t.allOf) ? t.allOf : []], i = e.if !== void 0 && t.if !== void 0;
	return i && (delete n.if, delete n.then, delete n.else, r.push(ui(e), ui(t))), (i || Array.isArray(e.allOf) && Array.isArray(t.allOf)) && (n.allOf = r), n;
}
function ui(e) {
	return Object.fromEntries([
		"if",
		"then",
		"else"
	].filter((t) => e[t] !== void 0).map((t) => [t, e[t]]));
}
function di(e) {
	if (!e.startsWith("#")) return !1;
	if (e === "#") return !0;
	try {
		return decodeURIComponent(e.slice(1)).startsWith("/");
	} catch {
		return e.startsWith("#/");
	}
}
function fi(e, t) {
	let n;
	try {
		n = decodeURIComponent(t.slice(1));
	} catch {
		return;
	}
	if (n === "") return e;
	if (!n.startsWith("/")) return;
	let r = e;
	for (let e of n.slice(1).split("/")) {
		let t = pi(e);
		if (t === void 0) return;
		if (Array.isArray(r)) {
			if (!/^(0|[1-9]\d*)$/.test(t)) return;
			let e = Number(t);
			if (!Number.isSafeInteger(e) || e >= r.length) return;
			r = r[e];
		} else {
			if (!mi(r) || !Object.hasOwn(r, t)) return;
			r = r[t];
		}
	}
	return r;
}
function pi(e) {
	if (!/~(?:[^01]|$)/.test(e)) return e.replaceAll("~1", "/").replaceAll("~0", "~");
}
function mi(e) {
	return typeof e == "object" && !!e && !Array.isArray(e);
}
function hi(e) {
	return mi(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiBug.js
var gi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M146 92a10 10 0 1 1 10 10a10 10 0 0 1-10-10m-46-10a10 10 0 1 0 10 10a10 10 0 0 0-10-10m146 46a6 6 0 0 1-6 6h-26v10a85.9 85.9 0 0 1-3.45 24.08l23.85 10.42a6 6 0 0 1-4.8 11l-23.23-10.15a86 86 0 0 1-156.74 0L26.4 189.5a6 6 0 1 1-4.8-11l23.85-10.42A85.9 85.9 0 0 1 42 144v-10H16a6 6 0 0 1 0-12h26v-10a85.9 85.9 0 0 1 3.45-24.08L21.6 77.5a6 6 0 0 1 4.8-11l23.23 10.15a86 86 0 0 1 156.74 0L229.6 66.5a6 6 0 1 1 4.8 11l-23.85 10.42A85.9 85.9 0 0 1 214 112v10h26a6 6 0 0 1 6 6m-192-6h148v-10a74 74 0 0 0-148 0Zm68 95.74V134H54v10a74.09 74.09 0 0 0 68 73.74M202 134h-68v83.74A74.09 74.09 0 0 0 202 144Z"
	})
}), {
	__source: "ph:bug-light",
	__viewBox: "0 0 256 256",
	__group: "dev-tools",
	__consumerName: "bug",
	displayName: "UiBug"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M168 92a12 12 0 1 1-12-12a12 12 0 0 1 12 12m-68-12a12 12 0 1 0 12 12a12 12 0 0 0-12-12m116 64a87.8 87.8 0 0 1-3 23l22.24 9.72A8 8 0 0 1 232 192a7.9 7.9 0 0 1-3.2-.67L207.38 182a88 88 0 0 1-158.76 0l-21.42 9.33a7.9 7.9 0 0 1-3.2.67a8 8 0 0 1-3.2-15.33L43 167a87.8 87.8 0 0 1-3-23v-8H16a8 8 0 0 1 0-16h24v-8a87.8 87.8 0 0 1 3-23l-22.2-9.67a8 8 0 1 1 6.4-14.66L48.62 74a88 88 0 0 1 158.76 0l21.42-9.36a8 8 0 0 1 6.4 14.66L213 89.05a87.8 87.8 0 0 1 3 23v8h24a8 8 0 0 1 0 16h-24Zm-80 0a8 8 0 0 0-16 0v64a8 8 0 0 0 16 0Zm64-32a72 72 0 0 0-144 0v8h144Z"
	})
}), {
	__source: "ph:bug-fill",
	__viewBox: "0 0 256 256",
	__group: "dev-tools",
	__consumerName: "bug",
	displayName: "UiBugFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-debug-glyph.js
function _i({ glyph: e, className: t }) {
	let n = c();
	if (!e) return /* @__PURE__ */ (0, U.jsx)("span", {
		"aria-hidden": !0,
		className: D("inline-block size-3.5 shrink-0", t)
	});
	let r = n === "dark" && e.dark ? e.dark : e.light;
	return /* @__PURE__ */ (0, U.jsx)(r, {
		"data-glyph": r.displayName,
		className: D("size-3.5 shrink-0", t)
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiArray.js
var vi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			d: "M5 2C4.44772 2 4 2.44772 4 3V13C4 13.5523 4.44772 14 5 14H7V13H5V3L7 3V2H5Z",
			fill: "#6C707E"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M9 3H11V13H9V14H11C11.5523 14 12 13.5523 12 13V3C12 2.44772 11.5523 2 11 2H9V3Z",
			fill: "#6C707E"
		})]
	})
}), {
	__source: "jb-expui-json:array",
	__viewBox: "0 0 16 16",
	__group: "uir-ast-code",
	__consumerName: "uir-array",
	displayName: "UiArray"
}), yi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M88 102H40a6 6 0 0 1-6-6V48a6 6 0 0 1 12 0v33.52l18-18a93.45 93.45 0 0 1 66-27.53h.52a93.4 93.4 0 0 1 65.67 26.71a6 6 0 0 1-8.38 8.58A82 82 0 0 0 72.53 72L54.48 90H88a6 6 0 0 1 0 12m128 52h-48a6 6 0 0 0 0 12h33.52l-18.05 18a81.5 81.5 0 0 1-57.53 24h-.46a81.5 81.5 0 0 1-57.29-23.34a6 6 0 0 0-8.38 8.58A93.4 93.4 0 0 0 125.48 220h.52a93.45 93.45 0 0 0 66-27.53l18-18.05V208a6 6 0 0 0 12 0v-48a6 6 0 0 0-6-6"
	})
}), {
	__source: "ph:arrows-counter-clockwise-light",
	__viewBox: "0 0 256 256",
	__group: "actions-tools",
	__consumerName: "arrows-counter-clockwise",
	displayName: "UiArrowsCounterClockwise"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M88 104H40a8 8 0 0 1-8-8V48a8 8 0 0 1 13.66-5.66L64 60.7a95.42 95.42 0 0 1 66-26.76h.53a95.36 95.36 0 0 1 67.07 27.33a8 8 0 0 1-11.18 11.44a79.52 79.52 0 0 0-55.89-22.77h-.45A79.48 79.48 0 0 0 75.35 72l18.31 18.34A8 8 0 0 1 88 104m128 48h-48a8 8 0 0 0-5.66 13.66L180.65 184a79.48 79.48 0 0 1-54.72 22.09h-.45a79.52 79.52 0 0 1-55.89-22.77a8 8 0 1 0-11.18 11.44a95.36 95.36 0 0 0 67.07 27.33h.52a95.42 95.42 0 0 0 66-26.76l18.36 18.36A8 8 0 0 0 224 208v-48a8 8 0 0 0-8-8"
	})
}), {
	__source: "ph:arrows-counter-clockwise-fill",
	__viewBox: "0 0 256 256",
	__group: "actions-tools",
	__consumerName: "arrows-counter-clockwise",
	displayName: "UiArrowsCounterClockwiseFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiAsterisk.js
var bi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M213.14 179.09a6 6 0 0 1-8.23 2.06L134 138.6V216a6 6 0 0 1-12 0v-77.4l-70.91 42.55A6.07 6.07 0 0 1 48 182a6 6 0 0 1-3.1-11.15L116.34 128L44.91 85.15a6 6 0 0 1 6.18-10.3L122 117.4V40a6 6 0 0 1 12 0v77.4l70.91-42.55a6 6 0 0 1 6.18 10.3L139.66 128l71.43 42.85a6 6 0 0 1 2.05 8.24"
	})
}), {
	__source: "ph:asterisk-light",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "asterisk",
	displayName: "UiAsterisk"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M128 24a104 104 0 1 0 104 104A104.11 104.11 0 0 0 128 24m59.43 129.07a8 8 0 0 1-4 14.93a7.9 7.9 0 0 1-4-1.07L136 141.86V192a8 8 0 0 1-16 0v-50.14l-43.43 25.07A8 8 0 0 1 65.65 164a8 8 0 0 1 2.92-10.93L112 128l-43.43-25.07a8 8 0 0 1 8-13.86L120 114.14V64a8 8 0 0 1 16 0v50.14l43.43-25.07a8 8 0 0 1 8 13.86L144 128Z"
	})
}), {
	__source: "ph:asterisk-fill",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "asterisk",
	displayName: "UiAsteriskFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiBoolean.js
var xi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M11.5 3.5H14.5",
				stroke: "#6C707E",
				strokeLinecap: "round",
				strokeLinejoin: "round"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M8.5 8H14.5",
				stroke: "#6C707E",
				strokeLinecap: "round",
				strokeLinejoin: "round"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M5.5 12.5H14.5",
				stroke: "#6C707E",
				strokeLinecap: "round",
				strokeLinejoin: "round"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M8.5 4.5L4 9L1.5 6.5",
				stroke: "#6C707E",
				strokeLinecap: "round"
			})
		]
	})
}), {
	__source: "jb-site:DatabaseIcons/icons/expui/checkConstraint",
	__viewBox: "0 0 16 16",
	__group: "uir-ast-code",
	__consumerName: "uir-boolean",
	displayName: "UiBoolean"
}), Si = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M208 34h-26V24a6 6 0 0 0-12 0v10H86V24a6 6 0 0 0-12 0v10H48a14 14 0 0 0-14 14v160a14 14 0 0 0 14 14h160a14 14 0 0 0 14-14V48a14 14 0 0 0-14-14M48 46h26v10a6 6 0 0 0 12 0V46h84v10a6 6 0 0 0 12 0V46h26a2 2 0 0 1 2 2v34H46V48a2 2 0 0 1 2-2m160 164H48a2 2 0 0 1-2-2V94h164v114a2 2 0 0 1-2 2"
	})
}), {
	__source: "ph:calendar-blank-light",
	__viewBox: "0 0 256 256",
	__group: "forms-editing",
	__consumerName: "calendar-blank",
	displayName: "UiCalendarBlank"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M208 32h-24v-8a8 8 0 0 0-16 0v8H88v-8a8 8 0 0 0-16 0v8H48a16 16 0 0 0-16 16v160a16 16 0 0 0 16 16h160a16 16 0 0 0 16-16V48a16 16 0 0 0-16-16m0 48H48V48h24v8a8 8 0 0 0 16 0v-8h80v8a8 8 0 0 0 16 0v-8h24Z"
	})
}), {
	__source: "ph:calendar-blank-fill",
	__viewBox: "0 0 256 256",
	__group: "forms-editing",
	__consumerName: "calendar-blank",
	displayName: "UiCalendarBlankFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiCircleOutline.js
var Ci = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M128 26a102 102 0 1 0 102 102A102.12 102.12 0 0 0 128 26m0 192a90 90 0 1 1 90-90a90.1 90.1 0 0 1-90 90"
	})
}), {
	__source: "ph:circle-light",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "circle-outline",
	displayName: "UiCircleOutline"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M232 128A104 104 0 1 1 128 24a104.13 104.13 0 0 1 104 104"
	})
}), {
	__source: "ph:circle-fill",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "circle-outline",
	displayName: "UiCircleOutlineFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiConstant1.js
var wi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M0.586274 6.58573L6.58597 0.586031C7.36702 -0.195018 8.63335 -0.195019 9.4144 0.58603L15.4141 6.58573C16.1951 7.36678 16.1951 8.63311 15.4141 9.41416L9.4144 15.4139C8.63335 16.1949 7.36702 16.1949 6.58597 15.4139L0.586275 9.41416C-0.194773 8.63311 -0.194774 7.36678 0.586274 6.58573Z",
				fill: "#FFF4EB"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M7.29308 1.29314L1.29338 7.29284C0.902857 7.68336 0.902858 8.31653 1.29338 8.70705L7.29308 14.7067C7.68361 15.0973 8.31677 15.0973 8.70729 14.7067L14.707 8.70705C15.0975 8.31652 15.0975 7.68336 14.707 7.29284L8.70729 1.29314C8.31677 0.902613 7.6836 0.902613 7.29308 1.29314ZM6.58597 0.586031L0.586274 6.58573C-0.194774 7.36678 -0.194773 8.63311 0.586275 9.41416L6.58597 15.4139C7.36702 16.1949 8.63335 16.1949 9.4144 15.4139L15.4141 9.41416C16.1951 8.63311 16.1951 7.36678 15.4141 6.58573L9.4144 0.58603C8.63335 -0.195019 7.36702 -0.195018 6.58597 0.586031Z",
				fill: "#E66D17"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M8.1329 11.5C9.62185 11.5 10.8981 10.6008 11.2123 9.32459H10.1971C9.8829 10.0546 9.10459 10.5767 8.1329 10.5767C6.79381 10.5767 5.82696 9.50345 5.82696 8C5.82696 6.49655 6.79381 5.42334 8.1329 5.42334C9.10459 5.42334 9.8829 5.94544 10.1971 6.67541H11.2123C10.8981 5.39917 9.62185 4.5 8.1329 4.5C6.2137 4.5 4.7876 5.99378 4.7876 8C4.7876 10.0062 6.2137 11.5 8.1329 11.5Z",
				fill: "#E66D17"
			})
		]
	})
}), {
	__source: "jb-download:constant",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-constant",
	displayName: "UiConstant1"
}), Ti = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M0.586274 6.58573L6.58597 0.586031C7.36702 -0.195018 8.63335 -0.195019 9.4144 0.58603L15.4141 6.58573C16.1951 7.36678 16.1951 8.63311 15.4141 9.41416L9.4144 15.4139C8.63335 16.1949 7.36702 16.1949 6.58597 15.4139L0.586275 9.41416C-0.194773 8.63311 -0.194774 7.36678 0.586274 6.58573Z",
				fill: "#45322B"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M7.29308 1.29314L1.29338 7.29284C0.902857 7.68336 0.902858 8.31653 1.29338 8.70705L7.29308 14.7067C7.68361 15.0973 8.31677 15.0973 8.70729 14.7067L14.707 8.70705C15.0975 8.31652 15.0975 7.68336 14.707 7.29284L8.70729 1.29314C8.31677 0.902613 7.6836 0.902613 7.29308 1.29314ZM6.58597 0.586031L0.586274 6.58573C-0.194774 7.36678 -0.194773 8.63311 0.586275 9.41416L6.58597 15.4139C7.36702 16.1949 8.63335 16.1949 9.4144 15.4139L15.4141 9.41416C16.1951 8.63311 16.1951 7.36678 15.4141 6.58573L9.4144 0.58603C8.63335 -0.195019 7.36702 -0.195018 6.58597 0.586031Z",
				fill: "#C77D55"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M8.1329 11.5C9.62185 11.5 10.8981 10.6008 11.2123 9.32459H10.1971C9.8829 10.0546 9.10459 10.5767 8.1329 10.5767C6.79381 10.5767 5.82696 9.50345 5.82696 8C5.82696 6.49655 6.79381 5.42334 8.1329 5.42334C9.10459 5.42334 9.8829 5.94544 10.1971 6.67541H11.2123C10.8981 5.39917 9.62185 4.5 8.1329 4.5C6.2137 4.5 4.7876 5.99378 4.7876 8C4.7876 10.0062 6.2137 11.5 8.1329 11.5Z",
				fill: "#C77D55"
			})
		]
	})
}), {
	__source: "jb-download:constant-dark",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-constant",
	displayName: "UiConstant1Dark"
}), Ei = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 14 14",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M0 3C0 1.89543 0.895431 1 2 1H12C13.1046 1 14 1.89543 14 3V10C14 8.98555 13.6224 8.05931 13 7.35418V5H10V6C9.6547 6 9.31962 6.04375 9 6.12602V5H5V12H6.53513C6.75287 12.3764 7.03018 12.714 7.35418 13H2C0.89543 13 0 12.1046 0 11V3ZM5 2H9V4H5V2ZM4 2H2C1.44772 2 1 2.44772 1 3V4H4V2ZM1 5V11C1 11.5523 1.44772 12 2 12H4V5H1ZM13 4V3C13 2.44772 12.5523 2 12 2H10V4H13Z",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("circle", {
				cx: "10",
				cy: "10",
				r: "2",
				fill: "#EDF3FF"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M11.7383 12.4454C11.2479 12.7946 10.6479 13 10 13C8.34315 13 7 11.6569 7 10C7 8.34315 8.34315 7 10 7C11.6569 7 13 8.34315 13 10C13 10.6479 12.7946 11.2479 12.4454 11.7383L13.8536 13.1464C14.0488 13.3417 14.0488 13.6583 13.8536 13.8536C13.6583 14.0488 13.3417 14.0488 13.1464 13.8536L11.7383 12.4454ZM12 10C12 11.1046 11.1046 12 10 12C8.89543 12 8 11.1046 8 10C8 8.89543 8.89543 8 10 8C11.1046 8 12 8.89543 12 10Z",
				fill: "#3574F0"
			})
		]
	})
}), {
	__source: "jb-download:data-schema",
	__viewBox: "0 0 14 14",
	__group: "programming",
	__consumerName: "programming-data-schema",
	displayName: "UiDataSchema"
}), Di = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 14 14",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M0 3C0 1.89543 0.895431 1 2 1H12C13.1046 1 14 1.89543 14 3V10C14 8.98555 13.6224 8.05931 13 7.35418V5H10V6C9.6547 6 9.31962 6.04375 9 6.12602V5H5V12H6.53513C6.75287 12.3764 7.03018 12.714 7.35418 13H2C0.89543 13 0 12.1046 0 11V3ZM5 2H9V4H5V2ZM4 2H2C1.44772 2 1 2.44772 1 3V4H4V2ZM1 5V11C1 11.5523 1.44772 12 2 12H4V5H1ZM13 4V3C13 2.44772 12.5523 2 12 2H10V4H13Z",
				fill: "#CED0D6"
			}),
			/* @__PURE__ */ (0, U.jsx)("circle", {
				cx: "10",
				cy: "10",
				r: "2",
				fill: "#25324D"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M11.7383 12.4454C11.2479 12.7946 10.6479 13 10 13C8.34315 13 7 11.6569 7 10C7 8.34315 8.34315 7 10 7C11.6569 7 13 8.34315 13 10C13 10.6479 12.7946 11.2479 12.4454 11.7383L13.8536 13.1464C14.0488 13.3417 14.0488 13.6583 13.8536 13.8536C13.6583 14.0488 13.3417 14.0488 13.1464 13.8536L11.7383 12.4454ZM12 10C12 11.1046 11.1046 12 10 12C8.89543 12 8 11.1046 8 10C8 8.89543 8.89543 8 10 8C11.1046 8 12 8.89543 12 10Z",
				fill: "#548AF7"
			})
		]
	})
}), {
	__source: "jb-download:data-schema-dark",
	__viewBox: "0 0 14 14",
	__group: "programming",
	__consumerName: "programming-data-schema",
	displayName: "UiDataSchemaDark"
}), Oi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			fillRule: "evenodd",
			clipRule: "evenodd",
			d: "M11 10.5C11 10.2239 11.2239 10 11.5 10H15.5C15.7761 10 16 10.2239 16 10.5V14.5C16 14.7761 15.7761 15 15.5 15C15.2239 15 15 14.7761 15 14.5V11.7071L10.8536 15.8536C10.6583 16.0488 10.3417 16.0488 10.1464 15.8536C9.95118 15.6583 9.95118 15.3417 10.1464 15.1464L14.2929 11H11.5C11.2239 11 11 10.7761 11 10.5Z",
			fill: "#3574F0"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			fillRule: "evenodd",
			clipRule: "evenodd",
			d: "M2 3.39246H2.01664C2.07865 3.00405 2.30765 2.67483 2.59694 2.41334C2.9371 2.10586 3.40129 1.85189 3.93236 1.64885C4.99792 1.24147 6.43619 1 8 1C9.56381 1 11.0021 1.24147 12.0676 1.64885C12.5987 1.85189 13.0629 2.10586 13.4031 2.41334C13.6924 2.67483 13.9213 3.00405 13.9834 3.39246H14V9H13V8.04112C12.7276 8.21609 12.4117 8.369 12.0676 8.50053C11.0021 8.90791 9.56381 9.14938 8 9.14938C6.43619 9.14938 4.99792 8.90791 3.93236 8.50053C3.58833 8.369 3.27236 8.21609 3 8.04112V9.49048C3 9.59029 3.05102 9.74236 3.2675 9.93804C3.48396 10.1337 3.82523 10.3328 4.28947 10.5103C5.21452 10.864 6.52624 11.0932 8 11.0932C8.73793 11.0932 9.43524 11.0357 10.0637 10.934C10.1783 11.3137 10.4393 11.6298 10.7811 11.8168C9.94846 11.9945 8.99989 12.0932 8 12.0932C6.43619 12.0932 4.99792 11.8518 3.93236 11.4444C3.58833 11.3128 3.27236 11.1599 3 10.985V12.4343C3 12.5341 3.05102 12.6862 3.2675 12.8819C3.48396 13.0775 3.82523 13.2767 4.28947 13.4542C5.21452 13.8078 6.52624 14.0371 8 14.0371C8.70883 14.0371 9.38017 13.984 9.98904 13.8896L9.43934 14.4393C9.27627 14.6024 9.1586 14.7937 9.08632 14.9975C8.73343 15.0235 8.37024 15.0371 8 15.0371C6.43619 15.0371 4.99792 14.7956 3.93236 14.3882C3.40129 14.1852 2.9371 13.9312 2.59694 13.6237C2.2768 13.3344 2.03051 12.9621 2.00263 12.5184H2V3.39246ZM3 3.60275C3 3.50293 3.05102 3.35087 3.2675 3.15519C3.48396 2.95953 3.82523 2.7604 4.28947 2.58291C5.21452 2.22925 6.52624 2 8 2C9.47376 2 10.7855 2.22925 11.7105 2.58291C12.1748 2.7604 12.516 2.95953 12.7325 3.15519C12.949 3.35087 13 3.50293 13 3.60275C13 3.70256 12.949 3.85463 12.7325 4.05031C12.516 4.24597 12.1748 4.4451 11.7105 4.62258C10.7855 4.97625 9.47376 5.2055 8 5.2055C6.52624 5.2055 5.21452 4.97625 4.28947 4.62258C3.82523 4.4451 3.48396 4.24597 3.2675 4.05031C3.05102 3.85463 3 3.70256 3 3.60275ZM3 6.54663V5.09723C3.27236 5.27221 3.58833 5.42512 3.93236 5.55665C4.99792 5.96403 6.43619 6.2055 8 6.2055C9.56381 6.2055 11.0021 5.96403 12.0676 5.55665C12.4117 5.42512 12.7276 5.27221 13 5.09723V6.54663C13 6.64645 12.949 6.79851 12.7325 6.99419C12.516 7.18985 12.1748 7.38898 11.7105 7.56647C10.7855 7.92013 9.47376 8.14938 8 8.14938C6.52624 8.14938 5.21452 7.92013 4.28947 7.56647C3.82523 7.38898 3.48396 7.18985 3.2675 6.99419C3.05102 6.79851 3 6.64645 3 6.54663Z",
			fill: "#6C707E"
		})]
	})
}), {
	__source: "jb-download:database-link",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-database-link",
	displayName: "UiDatabaseLink"
}), ki = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			fillRule: "evenodd",
			clipRule: "evenodd",
			d: "M11 10.5C11 10.2239 11.2239 10 11.5 10H15.5C15.7761 10 16 10.2239 16 10.5V14.5C16 14.7761 15.7761 15 15.5 15C15.2239 15 15 14.7761 15 14.5V11.7071L10.8536 15.8536C10.6583 16.0488 10.3417 16.0488 10.1464 15.8536C9.95118 15.6583 9.95118 15.3417 10.1464 15.1464L14.2929 11H11.5C11.2239 11 11 10.7761 11 10.5Z",
			fill: "#548AF7"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			fillRule: "evenodd",
			clipRule: "evenodd",
			d: "M2 3.39246H2.01664C2.07865 3.00405 2.30765 2.67483 2.59694 2.41334C2.9371 2.10586 3.40129 1.85189 3.93236 1.64885C4.99792 1.24147 6.43619 1 8 1C9.56381 1 11.0021 1.24147 12.0676 1.64885C12.5987 1.85189 13.0629 2.10586 13.4031 2.41334C13.6924 2.67483 13.9213 3.00405 13.9834 3.39246H14V9H13V8.04112C12.7276 8.21609 12.4117 8.369 12.0676 8.50053C11.0021 8.90791 9.56381 9.14938 8 9.14938C6.43619 9.14938 4.99792 8.90791 3.93236 8.50053C3.58833 8.369 3.27236 8.21609 3 8.04112V9.49048C3 9.59029 3.05102 9.74236 3.2675 9.93804C3.48396 10.1337 3.82523 10.3328 4.28947 10.5103C5.21452 10.864 6.52624 11.0932 8 11.0932C8.73793 11.0932 9.43524 11.0357 10.0637 10.934C10.1783 11.3137 10.4393 11.6298 10.7811 11.8168C9.94846 11.9945 8.99989 12.0932 8 12.0932C6.43619 12.0932 4.99792 11.8518 3.93236 11.4444C3.58833 11.3128 3.27236 11.1599 3 10.985V12.4343C3 12.5341 3.05102 12.6862 3.2675 12.8819C3.48396 13.0775 3.82523 13.2767 4.28947 13.4542C5.21452 13.8078 6.52624 14.0371 8 14.0371C8.70883 14.0371 9.38017 13.984 9.98904 13.8896L9.43934 14.4393C9.27627 14.6024 9.1586 14.7937 9.08632 14.9975C8.73343 15.0235 8.37024 15.0371 8 15.0371C6.43619 15.0371 4.99792 14.7956 3.93236 14.3882C3.40129 14.1852 2.9371 13.9312 2.59694 13.6237C2.2768 13.3344 2.03051 12.9621 2.00263 12.5184H2V3.39246ZM3 3.60275C3 3.50293 3.05102 3.35087 3.2675 3.15519C3.48396 2.95953 3.82523 2.7604 4.28947 2.58291C5.21452 2.22925 6.52624 2 8 2C9.47376 2 10.7855 2.22925 11.7105 2.58291C12.1748 2.7604 12.516 2.95953 12.7325 3.15519C12.949 3.35087 13 3.50293 13 3.60275C13 3.70256 12.949 3.85463 12.7325 4.05031C12.516 4.24597 12.1748 4.4451 11.7105 4.62258C10.7855 4.97625 9.47376 5.2055 8 5.2055C6.52624 5.2055 5.21452 4.97625 4.28947 4.62258C3.82523 4.4451 3.48396 4.24597 3.2675 4.05031C3.05102 3.85463 3 3.70256 3 3.60275ZM3 6.54663V5.09723C3.27236 5.27221 3.58833 5.42512 3.93236 5.55665C4.99792 5.96403 6.43619 6.2055 8 6.2055C9.56381 6.2055 11.0021 5.96403 12.0676 5.55665C12.4117 5.42512 12.7276 5.27221 13 5.09723V6.54663C13 6.64645 12.949 6.79851 12.7325 6.99419C12.516 7.18985 12.1748 7.38898 11.7105 7.56647C10.7855 7.92013 9.47376 8.14938 8 8.14938C6.52624 8.14938 5.21452 7.92013 4.28947 7.56647C3.82523 7.38898 3.48396 7.18985 3.2675 6.99419C3.05102 6.79851 3 6.64645 3 6.54663Z",
			fill: "#CED0D6"
		})]
	})
}), {
	__source: "jb-download:database-link-dark",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-database-link",
	displayName: "UiDatabaseLinkDark"
}), Ai = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "1",
				y: "3",
				width: "13",
				height: "10",
				rx: "1",
				fill: "#FAF5FF"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M4 5H3V6H4V5Z",
				fill: "#834DF0"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M5 7H4V8H5V7Z",
				fill: "#834DF0"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M7 5H8V6H7V5Z",
				fill: "#834DF0"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M9 7H8V8H9V7Z",
				fill: "#834DF0"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M5 5H6V6H5V5Z",
				fill: "#834DF0"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M7 7H6V8H7V7Z",
				fill: "#834DF0"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M9 5H10V6H9V5Z",
				fill: "#834DF0"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M12 5H11V6H12V5Z",
				fill: "#834DF0"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M10 7H11V8H10V7Z",
				fill: "#834DF0"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M10 10H5V11H10V10Z",
				fill: "#834DF0"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M0 4C0 2.89543 0.895431 2 2 2H13C14.1046 2 15 2.89543 15 4V12C15 13.1046 14.1046 14 13 14H2C0.89543 14 0 13.1046 0 12V4ZM2 3H13C13.5523 3 14 3.44772 14 4V12C14 12.5523 13.5523 13 13 13H2C1.44772 13 1 12.5523 1 12V4C1 3.44772 1.44772 3 2 3Z",
				fill: "#834DF0"
			})
		]
	})
}), {
	__source: "jb-download-unverified:edit-mode",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-edit-mode",
	displayName: "UiEditMode"
}), ji = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "1",
				y: "3",
				width: "13",
				height: "10",
				rx: "1",
				fill: "#2F2936"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M4 5H3V6H4V5Z",
				fill: "#A571E6"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M5 7H4V8H5V7Z",
				fill: "#A571E6"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M7 5H8V6H7V5Z",
				fill: "#A571E6"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M9 7H8V8H9V7Z",
				fill: "#A571E6"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M5 5H6V6H5V5Z",
				fill: "#A571E6"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M7 7H6V8H7V7Z",
				fill: "#A571E6"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M9 5H10V6H9V5Z",
				fill: "#A571E6"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M12 5H11V6H12V5Z",
				fill: "#A571E6"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M10 7H11V8H10V7Z",
				fill: "#A571E6"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M10 10H5V11H10V10Z",
				fill: "#A571E6"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M0 4C0 2.89543 0.895431 2 2 2H13C14.1046 2 15 2.89543 15 4V12C15 13.1046 14.1046 14 13 14H2C0.89543 14 0 13.1046 0 12V4ZM2 3H13C13.5523 3 14 3.44772 14 4V12C14 12.5523 13.5523 13 13 13H2C1.44772 13 1 12.5523 1 12V4C1 3.44772 1.44772 3 2 3Z",
				fill: "#A571E6"
			})
		]
	})
}), {
	__source: "jb-download-unverified:edit-mode-dark",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-edit-mode",
	displayName: "UiEditModeDark"
}), Mi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("circle", {
			cx: "8",
			cy: "8",
			r: "6.5",
			fill: "#FAF5FF",
			stroke: "#834DF0"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M5.49023 11.5H10.5102V10.585H6.48023V8.435H10.0702V7.515H6.48023V5.415H10.4102V4.5H5.49023V11.5Z",
			fill: "#834DF0"
		})]
	})
}), {
	__source: "jb-expui-nodes:enum",
	__viewBox: "0 0 16 16",
	__group: "uir-ast-code",
	__consumerName: "uir-enum",
	displayName: "UiEnum"
}), Ni = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "2.5",
				y: "2.5",
				width: "11",
				height: "11",
				rx: "1.5",
				stroke: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "4.5",
				y: "4.5",
				width: "7",
				height: "2",
				rx: "0.5",
				stroke: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "4.29999",
				y: "8",
				width: "1.4",
				height: "1.4",
				rx: "0.7",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "7.29999",
				y: "8",
				width: "1.4",
				height: "1.4",
				rx: "0.7",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "10.3",
				y: "8",
				width: "1.4",
				height: "1.4",
				rx: "0.7",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "4.29999",
				y: "10.6001",
				width: "1.4",
				height: "1.4",
				rx: "0.7",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "7.29999",
				y: "10.6001",
				width: "1.4",
				height: "1.4",
				rx: "0.7",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "10.3",
				y: "10.6001",
				width: "1.4",
				height: "1.4",
				rx: "0.7",
				fill: "#6C707E"
			})
		]
	})
}), {
	__source: "jb-download:evaluate-expression",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-evaluate-expression",
	displayName: "UiEvaluateExpression"
}), Pi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "2.5",
				y: "2.5",
				width: "11",
				height: "11",
				rx: "1.5",
				stroke: "#CED0D6"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "4.5",
				y: "4.5",
				width: "7",
				height: "2",
				rx: "0.5",
				stroke: "#CED0D6"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "4.29999",
				y: "8",
				width: "1.4",
				height: "1.4",
				rx: "0.7",
				fill: "#CED0D6"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "7.29999",
				y: "8",
				width: "1.4",
				height: "1.4",
				rx: "0.7",
				fill: "#CED0D6"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "10.3",
				y: "8",
				width: "1.4",
				height: "1.4",
				rx: "0.7",
				fill: "#CED0D6"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "4.29999",
				y: "10.6001",
				width: "1.4",
				height: "1.4",
				rx: "0.7",
				fill: "#CED0D6"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "7.29999",
				y: "10.6001",
				width: "1.4",
				height: "1.4",
				rx: "0.7",
				fill: "#CED0D6"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "10.3",
				y: "10.6001",
				width: "1.4",
				height: "1.4",
				rx: "0.7",
				fill: "#CED0D6"
			})
		]
	})
}), {
	__source: "jb-download:evaluate-expression-dark",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-evaluate-expression",
	displayName: "UiEvaluateExpressionDark"
}), Fi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("g", {
		fill: "none",
		children: /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M9.5 3.5H9C9 3.77614 9.22386 4 9.5 4V3.5ZM12.5 3.5H13C13 3.22386 12.7761 3 12.5 3V3.5ZM12.5 6.5H12C12 6.77614 12.2239 7 12.5 7V6.5ZM12.5 10.5V10C12.2239 10 12 10.2239 12 10.5H12.5ZM12.5 13.5V14C12.7761 14 13 13.7761 13 13.5H12.5ZM2.5 13.5H2C2 13.7761 2.22386 14 2.5 14V13.5ZM5.5 3.5V4C5.77614 4 6 3.77614 6 3.5H5.5ZM2.5 3.5V3C2.22386 3 2 3.22386 2 3.5H2.5ZM2.5 6.5H2C2 6.77614 2.22386 7 2.5 7V6.5ZM2.5 10.5V10C2.22386 10 2 10.2239 2 10.5H2.5ZM7.5 0C6.11929 0 5 1.11929 5 2.5H6C6 1.67157 6.67157 1 7.5 1V0ZM10 2.5C10 1.11929 8.88071 0 7.5 0V1C8.32843 1 9 1.67157 9 2.5H10ZM10 3.5V2.5H9V3.5H10ZM12.5 3H9.5V4H12.5V3ZM13 6.5V3.5H12V6.5H13ZM12.5 7H13.5V6H12.5V7ZM13.5 7C14.3284 7 15 7.67157 15 8.5H16C16 7.11929 14.8807 6 13.5 6V7ZM15 8.5C15 9.32843 14.3284 10 13.5 10V11C14.8807 11 16 9.88071 16 8.5H15ZM13.5 10H12.5V11H13.5V10ZM13 13.5V10.5H12V13.5H13ZM2.5 14H12.5V13H2.5V14ZM5.5 3H2.5V4H5.5V3ZM5 2.5V3.5H6V2.5H5ZM2 3.5V6.5H3V3.5H2ZM2 10.5V13.5H3V10.5H2ZM2.5 7H3.5V6H2.5V7ZM3.5 10H2.5V11H3.5V10ZM5 8.5C5 9.32843 4.32843 10 3.5 10V11C4.88071 11 6 9.88071 6 8.5H5ZM3.5 7C4.32843 7 5 7.67157 5 8.5H6C6 7.11929 4.88071 6 3.5 6V7Z",
			fill: "#3574F0"
		})
	})
}), {
	__source: "jb-download:extension",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-extension",
	displayName: "UiExtension"
}), Ii = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("g", {
		fill: "none",
		children: /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M9.5 3.5H9C9 3.77614 9.22386 4 9.5 4V3.5ZM12.5 3.5H13C13 3.22386 12.7761 3 12.5 3V3.5ZM12.5 6.5H12C12 6.77614 12.2239 7 12.5 7V6.5ZM12.5 10.5V10C12.2239 10 12 10.2239 12 10.5H12.5ZM12.5 13.5V14C12.7761 14 13 13.7761 13 13.5H12.5ZM2.5 13.5H2C2 13.7761 2.22386 14 2.5 14V13.5ZM5.5 3.5V4C5.77614 4 6 3.77614 6 3.5H5.5ZM2.5 3.5V3C2.22386 3 2 3.22386 2 3.5H2.5ZM2.5 6.5H2C2 6.77614 2.22386 7 2.5 7V6.5ZM2.5 10.5V10C2.22386 10 2 10.2239 2 10.5H2.5ZM7.5 0C6.11929 0 5 1.11929 5 2.5H6C6 1.67157 6.67157 1 7.5 1V0ZM10 2.5C10 1.11929 8.88071 0 7.5 0V1C8.32843 1 9 1.67157 9 2.5H10ZM10 3.5V2.5H9V3.5H10ZM12.5 3H9.5V4H12.5V3ZM13 6.5V3.5H12V6.5H13ZM12.5 7H13.5V6H12.5V7ZM13.5 7C14.3284 7 15 7.67157 15 8.5H16C16 7.11929 14.8807 6 13.5 6V7ZM15 8.5C15 9.32843 14.3284 10 13.5 10V11C14.8807 11 16 9.88071 16 8.5H15ZM13.5 10H12.5V11H13.5V10ZM13 13.5V10.5H12V13.5H13ZM2.5 14H12.5V13H2.5V14ZM5.5 3H2.5V4H5.5V3ZM5 2.5V3.5H6V2.5H5ZM2 3.5V6.5H3V3.5H2ZM2 10.5V13.5H3V10.5H2ZM2.5 7H3.5V6H2.5V7ZM3.5 10H2.5V11H3.5V10ZM5 8.5C5 9.32843 4.32843 10 3.5 10V11C4.88071 11 6 9.88071 6 8.5H5ZM3.5 7C4.32843 7 5 7.67157 5 8.5H6C6 7.11929 4.88071 6 3.5 6V7Z",
			fill: "#548AF7"
		})
	})
}), {
	__source: "jb-download:extension-dark",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-extension",
	displayName: "UiExtensionDark"
}), Li = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M12.5 15.5V9.5M9.90193 14L15.0981 11M15.0981 14L9.90192 11",
				stroke: "#3574F0",
				strokeLinecap: "round"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M3 5.41421V13C3 14.1046 3.89543 15 5 15H8.75777C8.27914 14.285 8 13.4251 8 12.5C8 10.0147 10.0147 8 12.5 8C12.669 8 12.8358 8.00932 13 8.02746V3C13 1.89543 12.1046 1 11 1H7.41421C7.149 1 6.89464 1.10536 6.70711 1.29289L3.29289 4.70711C3.10536 4.89464 3 5.149 3 5.41421Z",
				fill: "#EBECF0"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M3 5.41421V13C3 14.1046 3.89543 15 5 15H8.75777C8.55127 14.6915 8.3819 14.356 8.25606 14H5C4.44772 14 4 13.5523 4 13L4 6H6C7.10457 6 8 5.10457 8 4V2L11 2C11.5523 2 12 2.44772 12 3V8.02746C12.1642 8.00932 12.331 8 12.5 8C12.669 8 12.8358 8.00932 13 8.02746V3C13 1.89543 12.1046 1 11 1H7.41421C7.149 1 6.89464 1.10536 6.70711 1.29289L3.29289 4.70711C3.10536 4.89464 3 5.149 3 5.41421ZM7 2.41421L4.41421 5H6C6.55228 5 7 4.55228 7 4V2.41421Z",
				fill: "#6C707E"
			})
		]
	})
}), {
	__source: "jb-download:file-format",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-file-format",
	displayName: "UiFileFormat"
}), Ri = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M12.5 15.5V9.5M9.90193 14L15.0981 11M15.0981 14L9.90192 11",
				stroke: "#548AF7",
				strokeLinecap: "round"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M3 5.41421V13C3 14.1046 3.89543 15 5 15H8.75777C8.27914 14.285 8 13.4251 8 12.5C8 10.0147 10.0147 8 12.5 8C12.669 8 12.8358 8.00932 13 8.02746V3C13 1.89543 12.1046 1 11 1H7.41421C7.149 1 6.89464 1.10536 6.70711 1.29289L3.29289 4.70711C3.10536 4.89464 3 5.149 3 5.41421Z",
				fill: "#43454A"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M3 5.41421V13C3 14.1046 3.89543 15 5 15H8.75777C8.55127 14.6915 8.3819 14.356 8.25606 14H5C4.44772 14 4 13.5523 4 13L4 6H6C7.10457 6 8 5.10457 8 4V2L11 2C11.5523 2 12 2.44772 12 3V8.02746C12.1642 8.00932 12.331 8 12.5 8C12.669 8 12.8358 8.00932 13 8.02746V3C13 1.89543 12.1046 1 11 1H7.41421C7.149 1 6.89464 1.10536 6.70711 1.29289L3.29289 4.70711C3.10536 4.89464 3 5.149 3 5.41421ZM7 2.41421L4.41421 5H6C6.55228 5 7 4.55228 7 4V2.41421Z",
				fill: "#CED0D6"
			})
		]
	})
}), {
	__source: "jb-download:file-format-dark",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-file-format",
	displayName: "UiFileFormatDark"
}), zi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			d: "M10 13L14 8L13.5 11H16L12 16L12.5 13H10Z",
			fill: "#4682FA"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			fillRule: "evenodd",
			clipRule: "evenodd",
			d: "M2 3.39246H2.01664C2.07865 3.00405 2.30765 2.67483 2.59694 2.41334C2.9371 2.10586 3.40129 1.85189 3.93236 1.64885C4.99792 1.24147 6.43619 1 8 1C9.56381 1 11.0021 1.24147 12.0676 1.64885C12.5987 1.85189 13.0629 2.10586 13.4031 2.41334C13.6924 2.67483 13.9213 3.00405 13.9834 3.39246H14V6.3984L12.445 8.34212C12.3238 8.398 12.1977 8.45079 12.0676 8.50053C11.0021 8.90791 9.56381 9.14938 8 9.14938C6.43619 9.14938 4.99792 8.90791 3.93236 8.50053C3.58833 8.369 3.27236 8.21609 3 8.04112V9.49048C3 9.59029 3.05102 9.74236 3.2675 9.93804C3.48396 10.1337 3.82523 10.3328 4.28947 10.5103C5.21452 10.864 6.52624 11.0932 8 11.0932C8.88175 11.0932 9.70549 11.0112 10.4231 10.8695L9.5057 12.0163C9.02362 12.0667 8.51872 12.0932 8 12.0932C6.43619 12.0932 4.99792 11.8518 3.93236 11.4444C3.58833 11.3128 3.27236 11.1599 3 10.985V12.4343C3 12.5341 3.05102 12.6862 3.2675 12.8819C3.48396 13.0775 3.82523 13.2767 4.28947 13.4542C5.21452 13.8078 6.52624 14.0371 8 14.0371C8.34306 14.0371 8.67734 14.0247 9 14.0011V15.0036C8.6743 15.0257 8.34012 15.0371 8 15.0371C6.43619 15.0371 4.99792 14.7956 3.93236 14.3882C3.40129 14.1852 2.9371 13.9312 2.59694 13.6237C2.2768 13.3344 2.03051 12.9621 2.00263 12.5184H2V3.39246ZM3 3.60275C3 3.50293 3.05102 3.35087 3.2675 3.15519C3.48396 2.95953 3.82523 2.7604 4.28947 2.58291C5.21452 2.22925 6.52624 2 8 2C9.47376 2 10.7855 2.22925 11.7105 2.58291C12.1748 2.7604 12.516 2.95953 12.7325 3.15519C12.949 3.35087 13 3.50293 13 3.60275C13 3.70256 12.949 3.85463 12.7325 4.05031C12.516 4.24597 12.1748 4.4451 11.7105 4.62258C10.7855 4.97625 9.47376 5.2055 8 5.2055C6.52624 5.2055 5.21452 4.97625 4.28947 4.62258C3.82523 4.4451 3.48396 4.24597 3.2675 4.05031C3.05102 3.85463 3 3.70256 3 3.60275ZM3 6.54663V5.09723C3.27236 5.27221 3.58833 5.42512 3.93236 5.55665C4.99792 5.96403 6.43619 6.2055 8 6.2055C9.56381 6.2055 11.0021 5.96403 12.0676 5.55665C12.4117 5.42512 12.7276 5.27221 13 5.09723V6.54663C13 6.64645 12.949 6.79851 12.7325 6.99419C12.516 7.18985 12.1748 7.38898 11.7105 7.56647C10.7855 7.92013 9.47376 8.14938 8 8.14938C6.52624 8.14938 5.21452 7.92013 4.28947 7.56647C3.82523 7.38898 3.48396 7.18985 3.2675 6.99419C3.05102 6.79851 3 6.64645 3 6.54663Z",
			fill: "#6C707E"
		})]
	})
}), {
	__source: "jb-download-unverified:hibernate-event",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-hibernate-event",
	displayName: "UiHibernateEvent"
}), Bi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			d: "M10 13L14 8L13.5 11H16L12 16L12.5 13H10Z",
			fill: "#548AF7"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			fillRule: "evenodd",
			clipRule: "evenodd",
			d: "M2 3.39246H2.01664C2.07865 3.00405 2.30765 2.67483 2.59694 2.41334C2.9371 2.10586 3.40129 1.85189 3.93236 1.64885C4.99792 1.24147 6.43619 1 8 1C9.56381 1 11.0021 1.24147 12.0676 1.64885C12.5987 1.85189 13.0629 2.10586 13.4031 2.41334C13.6924 2.67483 13.9213 3.00405 13.9834 3.39246H14V6.3984L12.445 8.34212C12.3238 8.398 12.1977 8.45079 12.0676 8.50053C11.0021 8.90791 9.56381 9.14938 8 9.14938C6.43619 9.14938 4.99792 8.90791 3.93236 8.50053C3.58833 8.369 3.27236 8.21609 3 8.04112V9.49048C3 9.59029 3.05102 9.74236 3.2675 9.93804C3.48396 10.1337 3.82523 10.3328 4.28947 10.5103C5.21452 10.864 6.52624 11.0932 8 11.0932C8.88175 11.0932 9.70549 11.0112 10.4231 10.8695L9.5057 12.0163C9.02362 12.0667 8.51872 12.0932 8 12.0932C6.43619 12.0932 4.99792 11.8518 3.93236 11.4444C3.58833 11.3128 3.27236 11.1599 3 10.985V12.4343C3 12.5341 3.05102 12.6862 3.2675 12.8819C3.48396 13.0775 3.82523 13.2767 4.28947 13.4542C5.21452 13.8078 6.52624 14.0371 8 14.0371C8.34306 14.0371 8.67734 14.0247 9 14.0011V15.0036C8.6743 15.0257 8.34012 15.0371 8 15.0371C6.43619 15.0371 4.99792 14.7956 3.93236 14.3882C3.40129 14.1852 2.9371 13.9312 2.59694 13.6237C2.2768 13.3344 2.03051 12.9621 2.00263 12.5184H2V3.39246ZM3 3.60275C3 3.50293 3.05102 3.35087 3.2675 3.15519C3.48396 2.95953 3.82523 2.7604 4.28947 2.58291C5.21452 2.22925 6.52624 2 8 2C9.47376 2 10.7855 2.22925 11.7105 2.58291C12.1748 2.7604 12.516 2.95953 12.7325 3.15519C12.949 3.35087 13 3.50293 13 3.60275C13 3.70256 12.949 3.85463 12.7325 4.05031C12.516 4.24597 12.1748 4.4451 11.7105 4.62258C10.7855 4.97625 9.47376 5.2055 8 5.2055C6.52624 5.2055 5.21452 4.97625 4.28947 4.62258C3.82523 4.4451 3.48396 4.24597 3.2675 4.05031C3.05102 3.85463 3 3.70256 3 3.60275ZM3 6.54663V5.09723C3.27236 5.27221 3.58833 5.42512 3.93236 5.55665C4.99792 5.96403 6.43619 6.2055 8 6.2055C9.56381 6.2055 11.0021 5.96403 12.0676 5.55665C12.4117 5.42512 12.7276 5.27221 13 5.09723V6.54663C13 6.64645 12.949 6.79851 12.7325 6.99419C12.516 7.18985 12.1748 7.38898 11.7105 7.56647C10.7855 7.92013 9.47376 8.14938 8 8.14938C6.52624 8.14938 5.21452 7.92013 4.28947 7.56647C3.82523 7.38898 3.48396 7.18985 3.2675 6.99419C3.05102 6.79851 3 6.64645 3 6.54663Z",
			fill: "#CED0D6"
		})]
	})
}), {
	__source: "jb-download-unverified:hibernate-event-dark",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-hibernate-event",
	displayName: "UiHibernateEventDark"
}), Vi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M104 42H56a14 14 0 0 0-14 14v48a14 14 0 0 0 14 14h48a14 14 0 0 0 14-14V56a14 14 0 0 0-14-14m2 62a2 2 0 0 1-2 2H56a2 2 0 0 1-2-2V56a2 2 0 0 1 2-2h48a2 2 0 0 1 2 2Zm94-62h-48a14 14 0 0 0-14 14v48a14 14 0 0 0 14 14h48a14 14 0 0 0 14-14V56a14 14 0 0 0-14-14m2 62a2 2 0 0 1-2 2h-48a2 2 0 0 1-2-2V56a2 2 0 0 1 2-2h48a2 2 0 0 1 2 2Zm-98 34H56a14 14 0 0 0-14 14v48a14 14 0 0 0 14 14h48a14 14 0 0 0 14-14v-48a14 14 0 0 0-14-14m2 62a2 2 0 0 1-2 2H56a2 2 0 0 1-2-2v-48a2 2 0 0 1 2-2h48a2 2 0 0 1 2 2Zm94-62h-48a14 14 0 0 0-14 14v48a14 14 0 0 0 14 14h48a14 14 0 0 0 14-14v-48a14 14 0 0 0-14-14m2 62a2 2 0 0 1-2 2h-48a2 2 0 0 1-2-2v-48a2 2 0 0 1 2-2h48a2 2 0 0 1 2 2Z"
	})
}), {
	__source: "ph:squares-four-light",
	__viewBox: "0 0 256 256",
	__group: "layout-dashboard",
	__consumerName: "layout-dashboard",
	displayName: "UiLayoutDashboard"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M120 56v48a16 16 0 0 1-16 16H56a16 16 0 0 1-16-16V56a16 16 0 0 1 16-16h48a16 16 0 0 1 16 16m80-16h-48a16 16 0 0 0-16 16v48a16 16 0 0 0 16 16h48a16 16 0 0 0 16-16V56a16 16 0 0 0-16-16m-96 96H56a16 16 0 0 0-16 16v48a16 16 0 0 0 16 16h48a16 16 0 0 0 16-16v-48a16 16 0 0 0-16-16m96 0h-48a16 16 0 0 0-16 16v48a16 16 0 0 0 16 16h48a16 16 0 0 0 16-16v-48a16 16 0 0 0-16-16"
	})
}), {
	__source: "ph:squares-four-fill",
	__viewBox: "0 0 256 256",
	__group: "layout-dashboard",
	__consumerName: "layout-dashboard",
	displayName: "UiLayoutDashboardFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiListOrdered.js
var Hi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "none",
		stroke: "currentColor",
		strokeLinecap: "round",
		strokeLinejoin: "round",
		strokeWidth: "2",
		d: "M11 5h10m-10 7h10m-10 7h10M4 4h1v5M4 9h2m.5 11H3.4c0-1 2.6-1.925 2.6-3.5a1.5 1.5 0 0 0-2.6-1.02"
	})
}), {
	__source: "lucide:list-ordered",
	__viewBox: "0 0 24 24",
	__group: "ui-controls",
	__consumerName: "list-ordered",
	displayName: "UiListOrdered"
}), Ui = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M208 82h-34V56a46 46 0 0 0-92 0v26H48a14 14 0 0 0-14 14v112a14 14 0 0 0 14 14h160a14 14 0 0 0 14-14V96a14 14 0 0 0-14-14M94 56a34 34 0 0 1 68 0v26H94Zm116 152a2 2 0 0 1-2 2H48a2 2 0 0 1-2-2V96a2 2 0 0 1 2-2h160a2 2 0 0 1 2 2Zm-72-56a10 10 0 1 1-10-10a10 10 0 0 1 10 10"
	})
}), {
	__source: "ph:lock-light",
	__viewBox: "0 0 256 256",
	__group: "approval-review",
	__consumerName: "lock",
	displayName: "UiLock"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M208 80h-32V56a48 48 0 0 0-96 0v24H48a16 16 0 0 0-16 16v112a16 16 0 0 0 16 16h160a16 16 0 0 0 16-16V96a16 16 0 0 0-16-16m-80 84a12 12 0 1 1 12-12a12 12 0 0 1-12 12m32-84H96V56a32 32 0 0 1 64 0Z"
	})
}), {
	__source: "ph:lock-fill",
	__viewBox: "0 0 256 256",
	__group: "approval-review",
	__consumerName: "lock",
	displayName: "UiLockFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiLockOpen.js
var Wi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M208 82H94V56a34 34 0 0 1 34-34c16.3 0 31 11.69 34.12 27.19a6 6 0 0 0 11.76-2.38C169.55 25.48 150.26 10 128 10a46.06 46.06 0 0 0-46 46v26H48a14 14 0 0 0-14 14v112a14 14 0 0 0 14 14h160a14 14 0 0 0 14-14V96a14 14 0 0 0-14-14m2 126a2 2 0 0 1-2 2H48a2 2 0 0 1-2-2V96a2 2 0 0 1 2-2h160a2 2 0 0 1 2 2Zm-72-56a10 10 0 1 1-10-10a10 10 0 0 1 10 10"
	})
}), {
	__source: "ph:lock-open-light",
	__viewBox: "0 0 256 256",
	__group: "security-auth",
	__consumerName: "lock-open",
	displayName: "UiLockOpen"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M208 80H96V56a32 32 0 0 1 32-32c15.37 0 29.2 11 32.16 25.59a8 8 0 0 0 15.68-3.18C171.32 24.15 151.2 8 128 8a48.05 48.05 0 0 0-48 48v24H48a16 16 0 0 0-16 16v112a16 16 0 0 0 16 16h160a16 16 0 0 0 16-16V96a16 16 0 0 0-16-16m-80 84a12 12 0 1 1 12-12a12 12 0 0 1-12 12"
	})
}), {
	__source: "ph:lock-open-fill",
	__viewBox: "0 0 256 256",
	__group: "security-auth",
	__consumerName: "lock-open",
	displayName: "UiLockOpenFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiNull.js
var Gi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("circle", {
				cx: "8",
				cy: "8",
				r: "6.5",
				stroke: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M9 5C9 4.44772 8.55228 4 8 4C7.44772 4 7 4.44772 7 5V8C7 8.55229 7.44772 9 8 9C8.55229 9 9 8.55228 9 8L9 5Z",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M8 12C8.55228 12 9 11.5523 9 11C9 10.4477 8.55228 10 8 10C7.44772 10 7 10.4477 7 11C7 11.5523 7.44772 12 8 12Z",
				fill: "#6C707E"
			})
		]
	})
}), {
	__source: "jb-expui-status:errorOutline",
	__viewBox: "0 0 16 16",
	__group: "uir-ast-code",
	__consumerName: "uir-null",
	displayName: "UiNull"
}), Ki = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M4 2.5H12C12.8284 2.5 13.5 3.17157 13.5 4V12C13.5 12.8284 12.8284 13.5 12 13.5H4C3.17157 13.5 2.5 12.8284 2.5 12V4C2.5 3.17157 3.17157 2.5 4 2.5Z",
				stroke: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M7 5.5L6 10.5M10 5.5L9 10.5",
				stroke: "#6C707E",
				strokeLinecap: "round",
				strokeLinejoin: "round"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M11 6.5H5.5M10.5 9.5H5",
				stroke: "#6C707E",
				strokeLinecap: "round"
			})
		]
	})
}), {
	__source: "jb-expui-general:hashtag",
	__viewBox: "0 0 16 16",
	__group: "uir-ast-code",
	__consumerName: "uir-numeric",
	displayName: "UiNumeric"
}), qi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			d: "M3.98755 9.77751C3.99755 9.39251 3.87005 9.08501 3.60505 8.85501C3.34005 8.62501 2.98255 8.51001 2.53255 8.51001H2V7.43001H2.53255C2.98255 7.43001 3.34005 7.31501 3.60505 7.08501C3.87005 6.85501 3.99755 6.54751 3.98755 6.16251L3.95755 4.58C3.94755 4.06 4.05505 3.605 4.28005 3.215C4.51005 2.825 4.83755 2.525 5.26255 2.315C5.68755 2.105 6.18755 2 6.76255 2H7.5V3.005H6.77005C6.25005 3.005 5.83755 3.15 5.53255 3.44C5.23255 3.725 5.08505 4.1125 5.09005 4.6025L5.12005 6.17001C5.13005 6.68001 4.99255 7.09751 4.70755 7.42251C4.42255 7.74251 4.03755 7.92001 3.55255 7.95501C4.03755 8.04501 4.42255 8.25501 4.70755 8.58501C4.99255 8.91001 5.13005 9.30501 5.12005 9.77001L5.09005 11.5475C5.08005 11.9875 5.21255 12.3375 5.48755 12.5975C5.76755 12.8625 6.14505 12.995 6.62005 12.995H7.5V14H6.61255C6.07755 14 5.60755 13.9 5.20255 13.7C4.80255 13.505 4.49255 13.2225 4.27255 12.8525C4.05755 12.4875 3.95255 12.06 3.95755 11.57L3.98755 9.77751Z",
			fill: "#6C707E"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M12.0145 9.77751C12.0045 9.39251 12.132 9.08501 12.397 8.85501C12.662 8.62501 13.0195 8.51001 13.4695 8.51001H14V7.43001H13.4695C13.0195 7.43001 12.662 7.31501 12.397 7.08501C12.132 6.85501 12.0045 6.54751 12.0145 6.16251L12.0445 4.58C12.0545 4.06 11.9445 3.605 11.7145 3.215C11.4895 2.825 11.1645 2.525 10.7395 2.315C10.3145 2.105 9.81455 2 9.23955 2H8.5V3.005H9.23205C9.75205 3.005 10.162 3.15 10.462 3.44C10.767 3.725 10.917 4.1125 10.912 4.6025L10.882 6.17001C10.872 6.68001 11.0095 7.09751 11.2945 7.42251C11.5795 7.74251 11.9645 7.92001 12.4495 7.95501C11.9645 8.04501 11.5795 8.25501 11.2945 8.58501C11.0095 8.91001 10.872 9.30501 10.882 9.77001L10.912 11.5475C10.922 11.9875 10.787 12.3375 10.507 12.5975C10.232 12.8625 9.85705 12.995 9.38205 12.995H8.5V14H9.38955C9.92455 14 10.392 13.9 10.792 13.7C11.197 13.505 11.507 13.2225 11.722 12.8525C11.942 12.4875 12.0495 12.06 12.0445 11.57L12.0145 9.77751Z",
			fill: "#6C707E"
		})]
	})
}), {
	__source: "jb-expui-json:object",
	__viewBox: "0 0 16 16",
	__group: "uir-ast-code",
	__consumerName: "uir-object",
	displayName: "UiObject"
}), Ji = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M199.37 55.31A101.32 101.32 0 0 0 128 26h-1A102 102 0 0 0 26 128c0 42.09 26.07 77.44 68 92.26a30.2 30.2 0 0 0 10.11 1.74A30.06 30.06 0 0 0 134 192a18 18 0 0 1 18-18h46.21a29.82 29.82 0 0 0 29.25-23.31a102.7 102.7 0 0 0 2.54-23.58a101.25 101.25 0 0 0-30.63-71.8M215.76 148a17.89 17.89 0 0 1-17.55 14H152a30 30 0 0 0-30 30a18 18 0 0 1-24 17c-37-13.14-60-44.15-60-81a90 90 0 0 1 89.07-90h.93a90.34 90.34 0 0 1 90 89.22a90.5 90.5 0 0 1-2.24 20.78M138 76a10 10 0 1 1-10-10a10 10 0 0 1 10 10m-44 24a10 10 0 1 1-10-10a10 10 0 0 1 10 10m0 56a10 10 0 1 1-10-10a10 10 0 0 1 10 10m88-56a10 10 0 1 1-10-10a10 10 0 0 1 10 10"
	})
}), {
	__source: "ph:palette-light",
	__viewBox: "0 0 256 256",
	__group: "media",
	__consumerName: "palette",
	displayName: "UiPalette"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M200.77 53.89A103.27 103.27 0 0 0 128 24h-1.07A104 104 0 0 0 24 128c0 43 26.58 79.06 69.36 94.17A32 32 0 0 0 136 192a16 16 0 0 1 16-16h46.21a31.81 31.81 0 0 0 31.2-24.88a104.4 104.4 0 0 0 2.59-24a103.28 103.28 0 0 0-31.23-73.23M84 168a12 12 0 1 1 12-12a12 12 0 0 1-12 12m0-56a12 12 0 1 1 12-12a12 12 0 0 1-12 12m44-24a12 12 0 1 1 12-12a12 12 0 0 1-12 12m44 24a12 12 0 1 1 12-12a12 12 0 0 1-12 12"
	})
}), {
	__source: "ph:palette-fill",
	__viewBox: "0 0 256 256",
	__group: "media",
	__consumerName: "palette",
	displayName: "UiPaletteFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiPluginModule.js
var Yi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M11 3C11.5523 3 12 3.44772 12 4V5H15.5C15.7761 5 16 5.22386 16 5.5C16 5.77614 15.7761 6 15.5 6H12V8H11V4H7C5.34315 4 4 5.34315 4 7V9C4 10.6569 5.34315 12 7 12H8V13H7C5.13616 13 3.57002 11.7252 3.12598 10H1C0.447715 10 0 9.55228 0 9V7C0 6.44772 0.447715 6 1 6H3.12598C3.57002 4.27477 5.13616 3 7 3H11ZM1 9H3V7H1V9Z",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "9.5",
				y: "9.5",
				width: "6",
				height: "6",
				rx: "1.5",
				fill: "#EDF3FF",
				stroke: "#3574F0"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M11 8C9.34315 8 8 9.34315 8 11V12H7C5.34315 12 4 10.6569 4 9V7C4 5.34315 5.34315 4 7 4H11V8Z",
				fill: "#EBECF0"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M3 9H1V7H3V9Z",
				fill: "#EBECF0"
			})
		]
	})
}), {
	__source: "jb-download:plugin-module",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-plugin-module",
	displayName: "UiPluginModule"
}), Xi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M11 3C11.5523 3 12 3.44772 12 4V5H15.5C15.7761 5 16 5.22386 16 5.5C16 5.77614 15.7761 6 15.5 6H12V8H11V4H7C5.34315 4 4 5.34315 4 7V9C4 10.6569 5.34315 12 7 12H8V13H7C5.13616 13 3.57002 11.7252 3.12598 10H1C0.447715 10 0 9.55228 0 9V7C0 6.44772 0.447715 6 1 6H3.12598C3.57002 4.27477 5.13616 3 7 3H11ZM1 9H3V7H1V9Z",
				fill: "#CED0D6"
			}),
			/* @__PURE__ */ (0, U.jsx)("rect", {
				x: "9.5",
				y: "9.5",
				width: "6",
				height: "6",
				rx: "1.5",
				fill: "#25324D",
				stroke: "#548AF7"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M11 8C9.34315 8 8 9.34315 8 11V12H7C5.34315 12 4 10.6569 4 9V7C4 5.34315 5.34315 4 7 4H11V8Z",
				fill: "#43454A"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M3 9H1V7H3V9Z",
				fill: "#43454A"
			})
		]
	})
}), {
	__source: "jb-download:plugin-module-dark",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-plugin-module",
	displayName: "UiPluginModuleDark"
}), Zi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M128 26a102 102 0 1 0 102 102A102.12 102.12 0 0 0 128 26m90 102a89.6 89.6 0 0 1-22.29 59.22L68.78 60.29A89.95 89.95 0 0 1 218 128m-180 0a89.6 89.6 0 0 1 22.29-59.22l126.93 126.93A89.95 89.95 0 0 1 38 128"
	})
}), {
	__source: "ph:prohibit-light",
	__viewBox: "0 0 256 256",
	__group: "runtime-process",
	__consumerName: "prohibit",
	displayName: "UiProhibit"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M200 128a71.7 71.7 0 0 1-15.78 44.91L83.09 71.78A71.95 71.95 0 0 1 200 128m-144 0a71.95 71.95 0 0 0 116.91 56.22L71.78 83.09A71.7 71.7 0 0 0 56 128m180 0A108 108 0 1 1 128 20a108.12 108.12 0 0 1 108 108m-20 0a88 88 0 1 0-88 88a88.1 88.1 0 0 0 88-88"
	})
}), {
	__source: "ph:prohibit-fill",
	__viewBox: "0 0 256 256",
	__group: "runtime-process",
	__consumerName: "prohibit",
	displayName: "UiProhibitFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiReadAccess.js
var Qi = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 14 14",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			fillRule: "evenodd",
			clipRule: "evenodd",
			d: "M3.14635 3.64645C3.34162 3.45118 3.6582 3.45118 3.85347 3.64645C4.04873 3.84171 4.04873 4.15829 3.85347 4.35355L1.707 6.5L7.70698 6.5C7.98312 6.5 8.20698 6.72386 8.20698 7C8.20698 7.27614 7.98312 7.5 7.70698 7.5L1.707 7.5L3.85347 9.64645C4.04873 9.84171 4.04873 10.1583 3.85347 10.3536C3.6582 10.5488 3.34162 10.5488 3.14635 10.3536L0.146326 7.35355C0.0525565 7.25978 -0.000122082 7.13261 -0.00012207 7C-0.000122059 6.86739 0.0525565 6.74021 0.146326 6.64645L3.14635 3.64645Z",
			fill: "#6C707E"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M7.70591 5.5L9.56594 2.25218C9.75803 1.91678 10.2415 1.91678 10.4336 2.25218L12.8671 6.50138C13.0436 6.80948 13.0436 7.18808 12.8672 7.49622L10.4336 11.7477C10.2416 12.0833 9.75795 12.0833 9.56589 11.7477L7.70687 8.5H6.55446L8.69814 12.245C9.27433 13.2517 10.7252 13.2517 11.3014 12.245L13.735 7.99355C14.0877 7.37726 14.0876 6.62006 13.7347 6.00386L11.3012 1.75466C10.7249 0.748446 9.27457 0.748446 8.69831 1.75466L6.55334 5.5H7.70591Z",
			fill: "#369650"
		})]
	})
}), {
	__source: "jb-download:read-access",
	__viewBox: "0 0 14 14",
	__group: "programming",
	__consumerName: "programming-read-access",
	displayName: "UiReadAccess"
}), $i = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 14 14",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			fillRule: "evenodd",
			clipRule: "evenodd",
			d: "M3.14635 3.64645C3.34162 3.45118 3.6582 3.45118 3.85347 3.64645C4.04873 3.84171 4.04873 4.15829 3.85347 4.35355L1.707 6.5L7.70698 6.5C7.98312 6.5 8.20698 6.72386 8.20698 7C8.20698 7.27614 7.98312 7.5 7.70698 7.5L1.707 7.5L3.85347 9.64645C4.04873 9.84171 4.04873 10.1583 3.85347 10.3536C3.6582 10.5488 3.34162 10.5488 3.14635 10.3536L0.146326 7.35355C0.0525565 7.25978 -0.000122082 7.13261 -0.00012207 7C-0.000122059 6.86739 0.0525565 6.74021 0.146326 6.64645L3.14635 3.64645Z",
			fill: "#CED0D6"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M7.70591 5.5L9.56594 2.25218C9.75803 1.91678 10.2415 1.91678 10.4336 2.25218L12.8671 6.50138C13.0436 6.80948 13.0436 7.18808 12.8672 7.49622L10.4336 11.7477C10.2416 12.0833 9.75795 12.0833 9.56589 11.7477L7.70687 8.5H6.55446L8.69814 12.245C9.27433 13.2517 10.7252 13.2517 11.3014 12.245L13.735 7.99355C14.0877 7.37726 14.0876 6.62006 13.7347 6.00386L11.3012 1.75466C10.7249 0.748446 9.27457 0.748446 8.69831 1.75466L6.55334 5.5H7.70591Z",
			fill: "#57965C"
		})]
	})
}), {
	__source: "jb-download:read-access-dark",
	__viewBox: "0 0 14 14",
	__group: "programming",
	__consumerName: "programming-read-access",
	displayName: "UiReadAccessDark"
}), ea = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			d: "M2.9675 14V12.35H4.6175V14H2.9675Z",
			fill: "#6C707E"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M12.905 4.8255L13.1855 5.854L10.678 6.449L12.4205 8.404L11.613 9.0925L9.9725 7.0185L8.3235 9.0925L7.516 8.404L9.2585 6.449L6.751 5.854L7.0315 4.8255L9.505 5.565L9.437 3.1H10.4995L10.4315 5.565L12.905 4.8255Z",
			fill: "#6C707E"
		})]
	})
}), {
	__source: "jb-download:regex",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-regex",
	displayName: "UiRegex"
}), ta = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			d: "M2.9675 12.35H4.6175V14H2.9675V12.35Z",
			fill: "#CED0D6"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M11.613 9.0925L9.709 6.687L10.389 6.126L12.4205 8.404L11.613 9.0925ZM8.3235 9.0925L7.516 8.404L9.5475 6.126L10.2275 6.687L8.3235 9.0925ZM9.7345 6.5595L6.751 5.854L7.0315 4.8255L9.964 5.701L9.7345 6.5595ZM9.9725 6.6105C9.84783 6.6105 9.74017 6.568 9.6495 6.483C9.5645 6.39233 9.522 6.28467 9.522 6.16C9.522 6.03533 9.5645 5.9305 9.6495 5.8455C9.74017 5.7605 9.84783 5.718 9.9725 5.718C10.0972 5.718 10.202 5.7605 10.287 5.8455C10.372 5.9305 10.4145 6.03533 10.4145 6.16C10.4145 6.28467 10.372 6.39233 10.287 6.483C10.202 6.568 10.0972 6.6105 9.9725 6.6105ZM9.522 6.16L9.437 3.1H10.4995L10.4145 6.16H9.522ZM10.202 6.5595L9.9725 5.701L12.905 4.8255L13.1855 5.854L10.202 6.5595Z",
			fill: "#CED0D6"
		})]
	})
}), {
	__source: "jb-download:regex-dark",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-regex",
	displayName: "UiRegexDark"
}), na = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M150 40a6 6 0 0 1-6 6h-32a6 6 0 0 1 0-12h32a6 6 0 0 1 6 6m-6 170h-32a6 6 0 0 0 0 12h32a6 6 0 0 0 0-12m64-176h-24a6 6 0 0 0 0 12h24a2 2 0 0 1 2 2v24a6 6 0 0 0 12 0V48a14 14 0 0 0-14-14m8 72a6 6 0 0 0-6 6v32a6 6 0 0 0 12 0v-32a6 6 0 0 0-6-6m0 72a6 6 0 0 0-6 6v24a2 2 0 0 1-2 2h-24a6 6 0 0 0 0 12h24a14 14 0 0 0 14-14v-24a6 6 0 0 0-6-6M40 150a6 6 0 0 0 6-6v-32a6 6 0 0 0-12 0v32a6 6 0 0 0 6 6m32 60H48a2 2 0 0 1-2-2v-24a6 6 0 0 0-12 0v24a14 14 0 0 0 14 14h24a6 6 0 0 0 0-12m0-176H48a14 14 0 0 0-14 14v24a6 6 0 0 0 12 0V48a2 2 0 0 1 2-2h24a6 6 0 0 0 0-12"
	})
}), {
	__source: "ph:selection-light",
	__viewBox: "0 0 256 256",
	__group: "forms-editing",
	__consumerName: "select",
	displayName: "UiSelect"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M208 32H48a16 16 0 0 0-16 16v160a16 16 0 0 0 16 16h160a16 16 0 0 0 16-16V48a16 16 0 0 0-16-16M104 200H72a16 16 0 0 1-16-16v-32a8 8 0 0 1 16 0v32h32a8 8 0 0 1 0 16m0-128H72v32a8 8 0 0 1-16 0V72a16 16 0 0 1 16-16h32a8 8 0 0 1 0 16m96 112a16 16 0 0 1-16 16h-32a8 8 0 0 1 0-16h32v-32a8 8 0 0 1 16 0Zm0-80a8 8 0 0 1-16 0V72h-32a8 8 0 0 1 0-16h32a16 16 0 0 1 16 16Z"
	})
}), {
	__source: "ph:selection-fill",
	__viewBox: "0 0 256 256",
	__group: "forms-editing",
	__consumerName: "select",
	displayName: "UiSelectFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiSortAlphabetically.js
var ra = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M8.85355 10.8536C9.04882 10.6583 9.04882 10.3417 8.85355 10.1464C8.65829 9.95119 8.34171 9.95119 8.14645 10.1464L6 12.2929L5.99999 2.5C5.99999 2.22386 5.77614 2 5.49999 2C5.22385 2 4.99999 2.22386 4.99999 2.5L4.99999 12.2929L2.85355 10.1464C2.65829 9.95118 2.34171 9.95118 2.14645 10.1464C1.95118 10.3417 1.95118 10.6583 2.14645 10.8536L5.14645 13.8536C5.34171 14.0488 5.65829 14.0488 5.85355 13.8536L8.85355 10.8536Z",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M11.9729 1.89999C12.3738 1.89999 12.7262 1.97112 13.0302 2.11339C13.3373 2.25566 13.575 2.46259 13.7431 2.73419C13.9145 3.00256 14.0002 3.31942 14.0002 3.68479V6.98279H12.9429L12.9332 5.12524H13.1951C13.1951 5.53587 13.1207 5.88992 12.972 6.18739C12.8265 6.48162 12.6163 6.70796 12.3415 6.86639C12.0666 7.02159 11.7417 7.09919 11.3666 7.09919C11.0465 7.09919 10.7588 7.03776 10.5033 6.91489C10.2511 6.79202 10.0523 6.62227 9.90677 6.40564C9.7645 6.18901 9.69337 5.94327 9.69337 5.66844C9.69337 5.40331 9.76127 5.15919 9.89707 4.93609C10.0361 4.71299 10.2269 4.53031 10.4694 4.38804C10.7151 4.24577 10.9916 4.15847 11.2987 4.12614L12.5985 3.98549C12.702 3.97579 12.7812 3.93861 12.8362 3.87394C12.8944 3.80604 12.9235 3.70742 12.9235 3.57809L12.9817 4.65964L11.5461 4.81969C11.4006 4.83586 11.2729 4.87627 11.1629 4.94094C11.053 5.00237 10.9673 5.08644 10.9059 5.19314C10.8444 5.29661 10.8137 5.41462 10.8137 5.54719C10.8137 5.68946 10.8509 5.81556 10.9253 5.92549C10.9996 6.03219 11.1047 6.11626 11.2405 6.17769C11.3763 6.23912 11.5315 6.26984 11.7061 6.26984C11.9486 6.26984 12.162 6.22296 12.3463 6.12919C12.5306 6.03219 12.6729 5.89801 12.7731 5.72664C12.8734 5.55204 12.9235 5.35157 12.9235 5.12524V3.58779C12.9235 3.42289 12.8831 3.27901 12.8022 3.15614C12.7214 3.03004 12.6066 2.93304 12.4579 2.86514C12.3091 2.79724 12.1394 2.76329 11.9486 2.76329C11.7579 2.76329 11.5865 2.79562 11.4345 2.86029C11.2826 2.92496 11.1597 3.01226 11.0659 3.12219C10.9722 3.23212 10.9156 3.35337 10.8962 3.48594H9.81462C9.84695 3.18201 9.96012 2.91041 10.1541 2.67114C10.3514 2.42864 10.6068 2.23949 10.9204 2.10369C11.2373 1.96789 11.5881 1.89999 11.9729 1.89999Z",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M12.7049 9.9551H10.212V9.0336H14.0096V9.9357L11.3906 13.0785H13.9999V14H10.0859V13.0979L12.7049 9.9551Z",
				fill: "#6C707E"
			})
		]
	})
}), {
	__source: "jb-download:sort-alphabetically",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-sort-alphabetically",
	displayName: "UiSortAlphabetically"
}), ia = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, U.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M8.85355 10.8536C9.04882 10.6583 9.04882 10.3417 8.85355 10.1464C8.65829 9.95119 8.34171 9.95119 8.14645 10.1464L6 12.2929L5.99999 2.5C5.99999 2.22386 5.77614 2 5.49999 2C5.22385 2 4.99999 2.22386 4.99999 2.5L4.99999 12.2929L2.85355 10.1464C2.65829 9.95118 2.34171 9.95118 2.14645 10.1464C1.95118 10.3417 1.95118 10.6583 2.14645 10.8536L5.14645 13.8536C5.34171 14.0488 5.65829 14.0488 5.85355 13.8536L8.85355 10.8536Z",
				fill: "#CED0D6"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M11.9729 1.89999C12.3738 1.89999 12.7262 1.97112 13.0302 2.11339C13.3373 2.25566 13.575 2.46259 13.7431 2.73419C13.9145 3.00256 14.0002 3.31942 14.0002 3.68479V6.98279H12.9429L12.9332 5.12524H13.1951C13.1951 5.53587 13.1207 5.88992 12.972 6.18739C12.8265 6.48162 12.6163 6.70796 12.3415 6.86639C12.0666 7.02159 11.7417 7.09919 11.3666 7.09919C11.0465 7.09919 10.7588 7.03776 10.5033 6.91489C10.2511 6.79202 10.0523 6.62227 9.90677 6.40564C9.7645 6.18901 9.69337 5.94327 9.69337 5.66844C9.69337 5.40331 9.76127 5.15919 9.89707 4.93609C10.0361 4.71299 10.2269 4.53031 10.4694 4.38804C10.7151 4.24577 10.9916 4.15847 11.2987 4.12614L12.5985 3.98549C12.702 3.97579 12.7812 3.93861 12.8362 3.87394C12.8944 3.80604 12.9235 3.70742 12.9235 3.57809L12.9817 4.65964L11.5461 4.81969C11.4006 4.83586 11.2729 4.87627 11.1629 4.94094C11.053 5.00237 10.9673 5.08644 10.9059 5.19314C10.8444 5.29661 10.8137 5.41462 10.8137 5.54719C10.8137 5.68946 10.8509 5.81556 10.9253 5.92549C10.9996 6.03219 11.1047 6.11626 11.2405 6.17769C11.3763 6.23912 11.5315 6.26984 11.7061 6.26984C11.9486 6.26984 12.162 6.22296 12.3463 6.12919C12.5306 6.03219 12.6729 5.89801 12.7731 5.72664C12.8734 5.55204 12.9235 5.35157 12.9235 5.12524V3.58779C12.9235 3.42289 12.8831 3.27901 12.8022 3.15614C12.7214 3.03004 12.6066 2.93304 12.4579 2.86514C12.3091 2.79724 12.1394 2.76329 11.9486 2.76329C11.7579 2.76329 11.5865 2.79562 11.4345 2.86029C11.2826 2.92496 11.1597 3.01226 11.0659 3.12219C10.9722 3.23212 10.9156 3.35337 10.8962 3.48594H9.81462C9.84695 3.18201 9.96012 2.91041 10.1541 2.67114C10.3514 2.42864 10.6068 2.23949 10.9204 2.10369C11.2373 1.96789 11.5881 1.89999 11.9729 1.89999Z",
				fill: "#CED0D6"
			}),
			/* @__PURE__ */ (0, U.jsx)("path", {
				d: "M12.7049 9.9551H10.212V9.0336H14.0096V9.9357L11.3906 13.0785H13.9999V14H10.0859V13.0979L12.7049 9.9551Z",
				fill: "#CED0D6"
			})
		]
	})
}), {
	__source: "jb-download:sort-alphabetically-dark",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-sort-alphabetically",
	displayName: "UiSortAlphabeticallyDark"
}), aa = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("rect", {
			x: "2.5",
			y: "2.5",
			width: "11",
			height: "11",
			rx: "1.5",
			fill: "#EBECF0",
			stroke: "#6C707E"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			fillRule: "evenodd",
			clipRule: "evenodd",
			d: "M7.5 5.5H5V4.5H11V5.5H8.5V11.5H7.5V5.5Z",
			fill: "#6C707E"
		})]
	})
}), {
	__source: "jb-expui-nodes:textArea",
	__viewBox: "0 0 16 16",
	__group: "uir-ast-code",
	__consumerName: "uir-string",
	displayName: "UiString"
}), oa = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			d: "M4 2.5H12C12.8284 2.5 13.5 3.17157 13.5 4V12C13.5 12.8284 12.8284 13.5 12 13.5H4C3.17157 13.5 2.5 12.8284 2.5 12V4C2.5 3.17157 3.17157 2.5 4 2.5Z",
			fill: "#FFF4EB",
			stroke: "#E66D17"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M5.5 5.5H10.5M5.5 8H10.5M5.5 10.5H8.5",
			stroke: "#E66D17",
			strokeLinecap: "round"
		})]
	})
}), {
	__source: "jb-download-unverified:text",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-text",
	displayName: "UiText"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			d: "M4 2.5H12C12.8284 2.5 13.5 3.17157 13.5 4V12C13.5 12.8284 12.8284 13.5 12 13.5H4C3.17157 13.5 2.5 12.8284 2.5 12V4C2.5 3.17157 3.17157 2.5 4 2.5Z",
			fill: "#45322B",
			stroke: "#C77D55"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M5.5 5.5H10.5M5.5 8H10.5M5.5 10.5H8.5",
			stroke: "#C77D55",
			strokeLinecap: "round"
		})]
	})
}), {
	__source: "jb-download-unverified:text-dark",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-text",
	displayName: "UiTextDark"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiVariable5.js
var sa = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("circle", {
			cx: "8",
			cy: "8",
			r: "7",
			fill: "#FFF4EB"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M9.76895 5.38506V6.35862H9.73918C9.39401 5.69 8.75515 5.3046 7.91033 5.3046C6.42182 5.3046 5.30343 6.47931 5.30343 8.04023C5.30343 9.60115 6.42182 10.7759 7.91033 10.7759C8.8501 10.7759 9.62734 10.339 10.0417 9.65425C10.481 10.3357 11.2993 10.7517 12.3276 10.7517C13.9609 10.7517 15.0391 9.60115 15.0391 7.91954C15.0391 4.11379 11.8931 1 8.03906 1C4.18504 1 1.03906 4.18621 1.03906 8.08046C1.03906 11.8862 4.18504 15 8.03906 15C9.88964 15 11.5552 14.2356 12.4724 13.4069L11.7483 12.6103C10.9356 13.3345 9.63217 13.9943 8.03906 13.9943C4.74021 13.9943 2.04481 11.331 2.04481 8.08046C2.04481 4.74138 4.74021 2.00575 8.03906 2.00575C11.3379 2.00575 14.0333 4.66897 14.0333 7.91954C14.0333 9.02989 13.3655 9.78621 12.3276 9.78621C11.3862 9.78621 10.6942 9.1908 10.6942 8.32184V5.38506H9.76895ZM7.99883 9.8908C7.03332 9.8908 6.30918 9.09425 6.30918 8.04023C6.30918 6.98621 7.03332 6.18966 7.99883 6.18966C8.96435 6.18966 9.68849 6.98621 9.68849 8.04023C9.68849 9.09425 8.96435 9.8908 7.99883 9.8908Z",
			fill: "#E66D17"
		})]
	})
}), {
	__source: "jb-download:variable-alt-1",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-variable-alt-1",
	displayName: "UiVariable5"
}), ca = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("circle", {
			cx: "8",
			cy: "8",
			r: "7",
			fill: "#45322B"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M9.76895 5.38506V6.35862H9.73918C9.39401 5.69 8.75515 5.3046 7.91033 5.3046C6.42182 5.3046 5.30343 6.47931 5.30343 8.04023C5.30343 9.60115 6.42182 10.7759 7.91033 10.7759C8.8501 10.7759 9.62734 10.339 10.0417 9.65425C10.481 10.3357 11.2993 10.7517 12.3276 10.7517C13.9609 10.7517 15.0391 9.60115 15.0391 7.91954C15.0391 4.11379 11.8931 1 8.03906 1C4.18504 1 1.03906 4.18621 1.03906 8.08046C1.03906 11.8862 4.18504 15 8.03906 15C9.88964 15 11.5552 14.2356 12.4724 13.4069L11.7483 12.6103C10.9356 13.3345 9.63217 13.9943 8.03906 13.9943C4.74021 13.9943 2.04481 11.331 2.04481 8.08046C2.04481 4.74138 4.74021 2.00575 8.03906 2.00575C11.3379 2.00575 14.0333 4.66897 14.0333 7.91954C14.0333 9.02989 13.3655 9.78621 12.3276 9.78621C11.3862 9.78621 10.6942 9.1908 10.6942 8.32184V5.38506H9.76895ZM7.99883 9.8908C7.03332 9.8908 6.30918 9.09425 6.30918 8.04023C6.30918 6.98621 7.03332 6.18966 7.99883 6.18966C8.96435 6.18966 9.68849 6.98621 9.68849 8.04023C9.68849 9.09425 8.96435 9.8908 7.99883 9.8908Z",
			fill: "#C77D55"
		})]
	})
}), {
	__source: "jb-download:variable-alt-1-dark",
	__viewBox: "0 0 16 16",
	__group: "programming",
	__consumerName: "programming-variable-alt-1",
	displayName: "UiVariable5Dark"
}), la = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 14 14",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			fillRule: "evenodd",
			clipRule: "evenodd",
			d: "M4.85343 10.3536C4.65817 10.5488 4.34159 10.5488 4.14632 10.3536C3.95106 10.1583 3.95106 9.84171 4.14632 9.64645L6.29277 7.5L0.499878 7.5C0.223736 7.5 -0.00012207 7.27614 -0.00012207 7C-0.00012207 6.72386 0.223736 6.5 0.499878 6.5L6.29277 6.5L4.14632 4.35355C3.95106 4.15829 3.95106 3.84171 4.14632 3.64645C4.34159 3.45118 4.65817 3.45118 4.85343 3.64645L7.85343 6.64645C8.04869 6.84171 8.04869 7.15829 7.85343 7.35355L4.85343 10.3536Z",
			fill: "#6C707E"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M7.85712 5.23583L9.56587 2.25218C9.75795 1.91678 10.2414 1.91678 10.4335 2.25218L12.867 6.50138C13.0435 6.80948 13.0435 7.18808 12.8671 7.49622L10.4336 11.7477C10.2415 12.0833 9.75787 12.0833 9.56581 11.7477L7.85769 8.76361L7.12479 9.4965L8.69807 12.245C9.27425 13.2517 10.7251 13.2517 11.3013 12.245L13.7349 7.99355C14.0876 7.37726 14.0876 6.62006 13.7347 6.00386L11.3011 1.75466C10.7249 0.748446 9.2745 0.748446 8.69823 1.75466L7.12427 4.50297L7.85712 5.23583Z",
			fill: "#DB3B4B"
		})]
	})
}), {
	__source: "jb-download:write-access",
	__viewBox: "0 0 14 14",
	__group: "programming",
	__consumerName: "programming-write-access",
	displayName: "UiWriteAccess"
}), ua = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 14 14",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, U.jsx)("path", {
			fillRule: "evenodd",
			clipRule: "evenodd",
			d: "M4.85343 10.3536C4.65817 10.5488 4.34159 10.5488 4.14632 10.3536C3.95106 10.1583 3.95106 9.84171 4.14632 9.64645L6.29277 7.5L0.499878 7.5C0.223736 7.5 -0.00012207 7.27614 -0.00012207 7C-0.00012207 6.72386 0.223736 6.5 0.499878 6.5L6.29277 6.5L4.14632 4.35355C3.95106 4.15829 3.95106 3.84171 4.14632 3.64645C4.34159 3.45118 4.65817 3.45118 4.85343 3.64645L7.85343 6.64645C8.04869 6.84171 8.04869 7.15829 7.85343 7.35355L4.85343 10.3536Z",
			fill: "#CED0D6"
		}), /* @__PURE__ */ (0, U.jsx)("path", {
			d: "M7.85712 5.23583L9.56587 2.25218C9.75795 1.91678 10.2414 1.91678 10.4335 2.25218L12.867 6.50138C13.0435 6.80948 13.0435 7.18808 12.8671 7.49622L10.4336 11.7477C10.2415 12.0833 9.75787 12.0833 9.56581 11.7477L7.85769 8.76361L7.12479 9.4965L8.69807 12.245C9.27425 13.2517 10.7251 13.2517 11.3013 12.245L13.7349 7.99355C14.0876 7.37726 14.0876 6.62006 13.7347 6.00386L11.3011 1.75466C10.7249 0.748446 9.2745 0.748446 8.69823 1.75466L7.12427 4.50297L7.85712 5.23583Z",
			fill: "#DB5C5C"
		})]
	})
}), {
	__source: "jb-download:write-access-dark",
	__viewBox: "0 0 14 14",
	__group: "programming",
	__consumerName: "programming-write-access",
	displayName: "UiWriteAccessDark"
}), Z = (e, t) => t ? {
	light: e,
	dark: t
} : { light: e }, da = {
	behaviour: Z(zi, Bi),
	presentation: Z(Ji),
	"opt-in": Z(Yi, Xi),
	consumer: Z(Fi, Ii),
	schema: Z(Ei, Di)
}, Q = {
	union: Z(na),
	json: Z(be),
	string: Z(aa),
	textarea: Z(oa),
	markdown: Z(be),
	number: Z(Ki),
	boolean: Z(xi),
	enum: Z(Mi),
	lookup: Z(na),
	date: Z(Si),
	"string-map": Z(Ei, Di),
	array: Z(vi),
	object: Z(qi),
	display: Z(oa),
	link: Z(Dt),
	custom: Z(Fi, Ii)
}, fa = {
	string: Q.string,
	integer: Q.number,
	number: Q.number,
	boolean: Q.boolean,
	array: Q.array,
	object: Q.object,
	null: Z(Gi)
}, pa = {
	enum: Q.enum,
	const: Z(wi, Ti),
	default: Z(wi, Ti),
	format: Z(Li, Ri),
	pattern: Z(ea, ta),
	readOnly: Z(Qi, $i),
	writeOnly: Z(la, ua),
	"x-hidden": Z(Te),
	"x-hidden-by": Z(Te),
	"x-disabled": Z(Ui),
	"x-on-change": da.behaviour,
	"x-on-load": da.behaviour,
	"x-clicky-lookup": Z(Oi, ki),
	"x-discriminator": Q.enum,
	"x-order": Z(ra, ia),
	"x-clicky-order": Z(Hi),
	"x-clicky-hoist": Z(Hi),
	"x-item": Z(re),
	"x-help": Z(It),
	"x-help-display": Z(It),
	"x-md-editor": Q.markdown,
	"x-columns": Z(L),
	"x-col-span": Z(L),
	"x-layout": Z(Vi),
	"x-object-display": Z(Vi),
	"x-label-position": Z(Vi)
};
function ma(e, t) {
	return e === "type" && typeof t == "string" ? fa[t] : pa[e];
}
var ha = {
	hide: Z(Te),
	show: Z(wt),
	enable: Z(Wi),
	disable: Z(Ui),
	require: Z(bi),
	optional: Z(Ci),
	reset: Z(yi),
	set: Z(sa, ca),
	patch: Z(Ai, ji)
}, $ = {
	const: Z(wi, Ti),
	enum: Q.enum,
	not: Z(Zi),
	expr: Z(Ni, Pi),
	schema: Z(Ei, Di),
	always: Z(Ci)
}, ga = {
	"x-hidden": "behaviour",
	"x-hidden-by": "behaviour",
	"x-disabled": "behaviour",
	"x-on-change": "behaviour",
	"x-on-load": "behaviour",
	"x-clicky-lookup": "behaviour",
	"x-discriminator": "behaviour",
	"x-order": "presentation",
	"x-clicky-order": "presentation",
	"x-clicky-hoist": "presentation",
	"x-enum-labels": "presentation",
	"x-enum-icons": "presentation",
	"x-enum-descriptions": "presentation",
	"x-enum-tones": "presentation",
	"x-enum-display": "presentation",
	"x-array-display": "presentation",
	"x-help-display": "presentation",
	"x-help": "presentation",
	"x-item": "presentation",
	"x-number-display": "presentation",
	"x-md-editor": "presentation",
	"x-label-classes": "presentation",
	"x-input-classes": "presentation",
	"x-input-prefix": "presentation",
	"x-input-suffix": "presentation",
	"x-input-prefix-icon": "presentation",
	"x-input-suffix-icon": "presentation",
	"x-label-position": "presentation",
	"x-layout": "presentation",
	"x-object-display": "presentation",
	"x-col-span": "presentation",
	"x-columns": "presentation",
	"x-column-min-width": "presentation",
	"x-columns-max-width": "presentation",
	"x-classes": "presentation",
	"x-icon": "presentation",
	"x-table-max-columns": "presentation",
	"x-clicky-extensions": "opt-in",
	"x-clicky-component": "opt-in",
	"x-clicky-default-source": "opt-in",
	"x-clicky-unit": "opt-in"
}, _a = [
	"behaviour",
	"presentation",
	"opt-in",
	"consumer",
	"schema"
], va = /* @__PURE__ */ new Set(["title", "description"]);
function ya(e) {
	let t = /* @__PURE__ */ new Map();
	for (let [n, r] of Object.entries(e)) {
		if (va.has(n)) continue;
		let e = ga[n] ?? (n.startsWith("x-") ? "consumer" : "schema");
		t.set(e, [...t.get(e) ?? [], [n, r]]);
	}
	return _a.filter((e) => t.has(e)).map((e) => ({
		group: e,
		entries: t.get(e)
	}));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-debug-listeners.js
var ba = [
	"hide",
	"show",
	"enable",
	"disable",
	"require",
	"optional",
	"reset",
	"set",
	"patch"
], xa = {
	true: {
		label: "holds",
		className: "text-emerald-700 dark:text-emerald-300"
	},
	false: {
		label: "does not hold",
		className: "text-muted-foreground"
	},
	unknown: {
		label: "needs evaluator",
		className: "text-amber-700 dark:text-amber-300"
	}
};
function Sa({ listeners: e, subject: t }) {
	return /* @__PURE__ */ (0, U.jsx)("ol", {
		className: "mt-0.5 space-y-1",
		children: e.map((e, n) => {
			let r = Da(e.when, t);
			return /* @__PURE__ */ (0, U.jsxs)("li", {
				"data-debug-listener": "",
				"data-active": r,
				className: D("space-y-0.5 rounded border px-1.5 py-1", r === "true" ? "border-emerald-500/50 bg-emerald-500/5" : "border-border"),
				children: [
					/* @__PURE__ */ (0, U.jsxs)("div", {
						className: "flex flex-wrap items-center gap-1",
						children: [
							/* @__PURE__ */ (0, U.jsx)("span", {
								className: "w-10 shrink-0 text-sky-700 dark:text-sky-300",
								children: "when"
							}),
							Ea(e.when).map((e, t) => /* @__PURE__ */ (0, U.jsxs)("span", {
								"data-condition": "",
								className: "inline-flex items-center gap-1 rounded bg-muted px-1",
								children: [/* @__PURE__ */ (0, U.jsx)(_i, { glyph: e.glyph }), e.text]
							}, t)),
							/* @__PURE__ */ (0, U.jsx)("span", {
								className: D("ml-auto font-sans text-[10px]", xa[r].className),
								children: xa[r].label
							})
						]
					}),
					/* @__PURE__ */ (0, U.jsx)(Ca, {
						actions: e,
						branch: "then",
						dimmed: r === "false"
					}),
					e.else && /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [/* @__PURE__ */ (0, U.jsx)("div", {
						className: "w-10 text-sky-700 dark:text-sky-300",
						children: "else"
					}), /* @__PURE__ */ (0, U.jsx)(Ca, {
						actions: e.else,
						branch: "else",
						dimmed: r === "true"
					})] })
				]
			}, n);
		})
	});
}
function Ca({ actions: e, branch: t, dimmed: n }) {
	let r = ba.flatMap((t) => wa(t, e).map((e) => ({
		verb: t,
		...e
	})));
	return /* @__PURE__ */ (0, U.jsxs)("ul", {
		[`data-${t}`]: "",
		className: D("space-y-0.5 pl-2", n && "opacity-50"),
		children: [r.length === 0 && /* @__PURE__ */ (0, U.jsx)("li", {
			className: "text-muted-foreground",
			children: "nothing"
		}), r.map(({ verb: e, detail: t, targets: n }) => /* @__PURE__ */ (0, U.jsxs)("li", {
			"data-action": e,
			className: "flex items-start gap-1",
			children: [
				/* @__PURE__ */ (0, U.jsx)(_i, {
					glyph: ha[e],
					className: "mt-px"
				}),
				/* @__PURE__ */ (0, U.jsx)("span", {
					className: "w-12 shrink-0",
					children: e
				}),
				/* @__PURE__ */ (0, U.jsxs)("div", {
					className: "flex min-w-0 flex-1 flex-wrap items-center gap-1",
					children: [t !== void 0 && /* @__PURE__ */ (0, U.jsx)("span", {
						"data-detail": "",
						className: "text-muted-foreground",
						children: t
					}), n.map((e) => /* @__PURE__ */ (0, U.jsx)("span", {
						"data-target": "",
						className: "rounded bg-muted px-1",
						children: e
					}, e))]
				})
			]
		}, `${e}${t ?? ""}`))]
	});
}
function wa(e, t) {
	if (e === "set") return Ta(Object.entries(t.set ?? {}).map(([e, t]) => [e, `= ${JSON.stringify(t)}`]));
	if (e === "patch") return Ta(Object.entries(t.patch ?? {}).map(([e, t]) => [e, Object.entries(t).map(([e, t]) => `${e}: ${JSON.stringify(t)}`).join(", ")]));
	let n = t[e] ?? [];
	return n.length > 0 ? [{ targets: n }] : [];
}
function Ta(e) {
	let t = /* @__PURE__ */ new Map();
	for (let [n, r] of e) t.set(r, [...t.get(r) ?? [], n]);
	return [...t].map(([e, t]) => ({
		detail: e,
		targets: t
	}));
}
function Ea(e) {
	if (!e) return [{
		glyph: $.always,
		text: "always"
	}];
	let { const: t, enum: n, not: r, expr: i, ...a } = e, o = [];
	return t !== void 0 && o.push({
		glyph: $.const,
		text: `= ${JSON.stringify(t)}`
	}), n !== void 0 && o.push({
		glyph: $.enum,
		text: `∈ ${JSON.stringify(n)}`
	}), r?.const !== void 0 && o.push({
		glyph: $.not,
		text: `≠ ${JSON.stringify(r.const)}`
	}), r?.enum !== void 0 && o.push({
		glyph: $.not,
		text: `∉ ${JSON.stringify(r.enum)}`
	}), r && r.const === void 0 && r.enum === void 0 && o.push({
		glyph: $.not,
		text: `not ${JSON.stringify(r)}`
	}), i !== void 0 && o.push({
		glyph: $.expr,
		text: `expr ${i}`
	}), Object.keys(a).length > 0 && o.push({
		glyph: $.schema,
		text: JSON.stringify(a)
	}), o;
}
function Da(e, t) {
	if (!e) return "true";
	let { expr: n, ...r } = e;
	if (Object.keys(r).length > 0) {
		let e = Le(r, t);
		if (e === !1) return "false";
		if (e === void 0) return "unknown";
	}
	return n === void 0 ? "true" : "unknown";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-debug-keywords.js
var Oa = {
	behaviour: "Behaviour",
	presentation: "Presentation",
	"opt-in": "Opt-in extensions",
	consumer: "Consumer extensions",
	schema: "Schema"
}, ka = {
	"opt-in": "read only when the host passes the matching create*FormExtensions()",
	consumer: "not read by the form"
}, Aa = /* @__PURE__ */ new Set([
	"properties",
	"items",
	"allOf",
	"anyOf",
	"oneOf",
	"$defs",
	"patternProperties",
	"additionalProperties"
]), ja = /* @__PURE__ */ new Set([
	"x-icon",
	"x-input-prefix-icon",
	"x-input-suffix-icon"
]), Ma = [
	"x-enum-labels",
	"x-enum-icons",
	"x-enum-descriptions",
	"x-enum-tones"
];
function Na({ prop: e, value: t }) {
	return /* @__PURE__ */ (0, U.jsx)(U.Fragment, { children: ya(e).map(({ group: n, entries: r }) => {
		let i = r.filter(([e]) => Ma.includes(e)), a = r.filter(([e]) => !Ma.includes(e));
		return /* @__PURE__ */ (0, U.jsxs)("section", {
			role: "group",
			"aria-label": Oa[n],
			className: "space-y-0.5 border-t border-border pt-1.5",
			children: [
				/* @__PURE__ */ (0, U.jsxs)("div", {
					className: "flex items-center gap-1 text-[10px] font-semibold uppercase tracking-wide text-muted-foreground",
					children: [
						/* @__PURE__ */ (0, U.jsx)(_i, { glyph: da[n] }),
						Oa[n],
						ka[n] && /* @__PURE__ */ (0, U.jsxs)("span", {
							className: "font-normal normal-case tracking-normal",
							children: ["· ", ka[n]]
						})
					]
				}),
				i.length > 0 && /* @__PURE__ */ (0, U.jsx)(za, { prop: e }),
				/* @__PURE__ */ (0, U.jsx)("ul", {
					className: "space-y-0.5 font-mono text-[11px]",
					children: a.map(([e, n]) => /* @__PURE__ */ (0, U.jsxs)("li", {
						className: "flex gap-1",
						children: [/* @__PURE__ */ (0, U.jsx)(_i, {
							glyph: ma(e, n),
							className: "mt-px"
						}), /* @__PURE__ */ (0, U.jsxs)("div", {
							className: "min-w-0 flex-1 break-words",
							children: [
								/* @__PURE__ */ (0, U.jsx)("span", {
									className: "text-muted-foreground",
									children: e
								}),
								" ",
								Pa(e, n, t)
							]
						})]
					}, e))
				})
			]
		}, n);
	}) });
}
function Pa(e, t, n) {
	if (e === "x-on-change" || e === "x-on-load") return Array.isArray(t) ? /* @__PURE__ */ (0, U.jsx)(Sa, {
		listeners: t,
		subject: n
	}) : /* @__PURE__ */ (0, U.jsx)(Fa, { value: t });
	if (e === "x-clicky-lookup") return /* @__PURE__ */ (0, U.jsx)(Ia, { descriptor: t });
	if (e === "x-item") return /* @__PURE__ */ (0, U.jsx)(La, { spec: t });
	if (e === "x-help") return /* @__PURE__ */ (0, U.jsx)(Ra, { help: t });
	if (ja.has(e) && typeof t == "string") return /* @__PURE__ */ (0, U.jsxs)("span", {
		className: "inline-flex items-center gap-1",
		children: [/* @__PURE__ */ (0, U.jsx)(l, {
			icon: t,
			className: "size-3.5"
		}), t]
	});
	if (Aa.has(e)) {
		if (Array.isArray(t)) return `[${t.length}]`;
		if (typeof t == "object" && t) return `{${Object.keys(t).join(", ")}}`;
	}
	return typeof t == "string" ? t : Array.isArray(t) && t.every((e) => typeof e == "string") ? t.join(", ") : /* @__PURE__ */ (0, U.jsx)(Fa, { value: t });
}
function Fa({ value: e }) {
	return typeof e != "object" || !e ? /* @__PURE__ */ (0, U.jsx)("span", { children: JSON.stringify(e) }) : /* @__PURE__ */ (0, U.jsx)("pre", {
		className: "mt-0.5 max-h-40 overflow-auto whitespace-pre-wrap rounded bg-muted/60 p-1",
		children: JSON.stringify(e, null, 2)
	});
}
function Ia({ descriptor: e }) {
	let { scope: t, hierarchy: n } = e, r = [
		`filter ${e.filter}`,
		e.searchParam && `search ${e.searchParam}`,
		e.multi && "multi-select",
		t && `scope ${t.param} ← ${t.from}${t.map ? ` via ${JSON.stringify(t.map)}` : ""}`,
		n && `tree split on ${JSON.stringify(n.delimiters)}`
	].filter(Boolean);
	return /* @__PURE__ */ (0, U.jsxs)("span", { children: [
		"GET ",
		e.url,
		" ",
		r.join(" · ")
	] });
}
function La({ spec: e }) {
	let t = e.summary?.map((e) => typeof e == "string" ? e : (e.pattern ?? "{}").replace("{}", e.property)), n = [
		e.title && `title ${e.title.join(" | ")}${e.fallback ? ` (else ${e.fallback})` : ""}`,
		t && `summary ${t.join(" · ")}`,
		e.glyph && `glyph ${e.glyph}`,
		e.badge && `badge ${e.badge}`,
		e.flag && `flag ${e.flag}`,
		e.actions && `actions ${e.actions.length > 0 ? e.actions.join(", ") : "none"}`,
		e.noun && `noun ${e.noun}${e.nounPlural ? `/${e.nounPlural}` : ""}`,
		e.empty && `empty "${e.empty}"`
	].filter(Boolean);
	return /* @__PURE__ */ (0, U.jsx)("span", { children: n.join(" · ") });
}
function Ra({ help: e }) {
	let t = [e.source, e.section].filter(Boolean).join(" › ");
	return /* @__PURE__ */ (0, U.jsxs)("span", { children: [t && /* @__PURE__ */ (0, U.jsxs)("span", {
		className: "text-muted-foreground",
		children: [
			"[",
			t,
			"] "
		]
	}), /* @__PURE__ */ (0, U.jsx)("span", {
		className: "font-sans",
		children: e.body
	})] });
}
function za({ prop: e }) {
	let t = e["x-enum-labels"] ?? {}, n = e["x-enum-icons"] ?? {}, r = e["x-enum-descriptions"] ?? {}, i = e["x-enum-tones"] ?? {}, a = (e.enum ?? []).map(String), o = [...new Set([
		t,
		n,
		r,
		i
	].flatMap((e) => Object.keys(e)))], s = [...a, ...o.filter((e) => !a.includes(e))], c = e.enum !== void 0, u = Object.keys(n).length > 0;
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "flex gap-1 font-mono text-[11px]",
		children: [/* @__PURE__ */ (0, U.jsx)(_i, {
			glyph: Q.enum,
			className: "mt-px"
		}), /* @__PURE__ */ (0, U.jsxs)("div", {
			className: "min-w-0 flex-1",
			children: [/* @__PURE__ */ (0, U.jsx)("div", {
				className: "text-muted-foreground",
				children: "x-enum-*"
			}), /* @__PURE__ */ (0, U.jsxs)("table", {
				className: "w-full",
				children: [/* @__PURE__ */ (0, U.jsx)("thead", {
					className: "text-left text-[10px] text-muted-foreground",
					children: /* @__PURE__ */ (0, U.jsxs)("tr", { children: [
						/* @__PURE__ */ (0, U.jsx)("th", {
							className: "pr-2 font-normal",
							children: "value"
						}),
						/* @__PURE__ */ (0, U.jsx)("th", {
							className: "pr-2 font-normal",
							children: "label"
						}),
						/* @__PURE__ */ (0, U.jsx)("th", {
							className: "pr-2 font-normal",
							children: "description"
						}),
						/* @__PURE__ */ (0, U.jsx)("th", {
							className: "font-normal",
							children: "tone"
						})
					] })
				}), /* @__PURE__ */ (0, U.jsx)("tbody", { children: s.map((e) => {
					let o = i[e];
					return /* @__PURE__ */ (0, U.jsxs)("tr", {
						className: "align-top",
						children: [
							/* @__PURE__ */ (0, U.jsx)("td", {
								className: "pr-2",
								children: /* @__PURE__ */ (0, U.jsxs)("span", {
									className: "inline-flex items-center gap-1",
									children: [
										u && /* @__PURE__ */ (0, U.jsx)(l, {
											icon: n[e],
											className: "size-3.5"
										}),
										e,
										c && !a.includes(e) && /* @__PURE__ */ (0, U.jsx)("span", {
											className: "text-amber-700 dark:text-amber-300",
											children: " ⚠ not in enum"
										})
									]
								})
							}),
							/* @__PURE__ */ (0, U.jsx)("td", {
								className: "pr-2",
								children: t[e] ?? ""
							}),
							/* @__PURE__ */ (0, U.jsx)("td", {
								className: "pr-2 font-sans",
								children: r[e] ?? ""
							}),
							/* @__PURE__ */ (0, U.jsx)("td", { children: o && /* @__PURE__ */ (0, U.jsxs)("span", {
								className: "inline-flex items-center gap-1",
								children: [/* @__PURE__ */ (0, U.jsx)("span", { className: D("size-2 rounded-full", fn(o) ? dn[o] : "outline outline-1 outline-rose-500") }), o]
							}) })
						]
					}, e);
				}) })]
			})]
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-debug-badge.js
var Ba = "inline-flex items-center gap-1 rounded px-1 text-[11px] text-sky-700 hover:bg-muted dark:text-sky-300";
function Va(e) {
	let { fieldKey: t, instancePath: n, field: r, prop: i, hiddenReason: a } = e, [o, s] = (0, W.useState)(!1), [c, l] = (0, W.useState)(!1), u = a !== void 0;
	return /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [/* @__PURE__ */ (0, U.jsx)(fe, {
		placement: "right",
		trigger: /* @__PURE__ */ (0, U.jsx)("button", {
			type: "button",
			"aria-label": `Debug ${t}`,
			className: D("inline-flex h-4 w-4 shrink-0 items-center justify-center rounded text-[11px]", u ? "text-amber-600 dark:text-amber-400" : "text-muted-foreground hover:text-foreground"),
			children: /* @__PURE__ */ (0, U.jsx)(d, { icon: u ? Te : gi })
		}),
		children: /* @__PURE__ */ (0, U.jsx)(Ha, {
			info: e,
			expanded: o,
			onToggle: () => s(!o),
			onOpenDialog: () => l(!0)
		})
	}), /* @__PURE__ */ (0, U.jsx)(Oe, {
		open: c,
		onClose: () => l(!1),
		title: i.title || t,
		subtitle: `${n || "/"} · ${r.kind}`,
		size: "lg",
		children: /* @__PURE__ */ (0, U.jsx)("div", {
			"data-testid": "json-schema-form-debug-card-body",
			"data-clamped": "false",
			className: "text-xs",
			children: /* @__PURE__ */ (0, U.jsx)(Ua, {
				...e,
				withHeading: !1
			})
		})
	})] });
}
function Ha({ info: e, expanded: t, onToggle: n, onOpenDialog: r }) {
	let i = (0, W.useRef)(null), [a, o] = (0, W.useState)(!1);
	(0, W.useLayoutEffect)(() => {
		let e = i.current;
		e && !t && o(e.scrollHeight > e.clientHeight + 1);
	}, [
		t,
		e.prop,
		e.field.value
	]);
	let s = !t;
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		"data-testid": "json-schema-form-debug-card",
		className: "max-w-md space-y-1 whitespace-normal text-xs",
		children: [/* @__PURE__ */ (0, U.jsxs)("div", {
			className: "relative",
			children: [/* @__PURE__ */ (0, U.jsx)("div", {
				ref: i,
				"data-testid": "json-schema-form-debug-card-body",
				"data-clamped": String(s),
				className: s ? "max-h-80 overflow-hidden" : "max-h-[70vh] overflow-y-auto",
				children: /* @__PURE__ */ (0, U.jsx)(Ua, { ...e })
			}), s && a && /* @__PURE__ */ (0, U.jsx)("div", {
				"aria-hidden": !0,
				className: "pointer-events-none absolute inset-x-0 bottom-0 h-10 bg-gradient-to-t from-background"
			})]
		}), /* @__PURE__ */ (0, U.jsxs)("div", {
			className: "flex items-center gap-1 border-t border-border pt-1",
			children: [a && /* @__PURE__ */ (0, U.jsxs)("button", {
				type: "button",
				"aria-expanded": t,
				onClick: n,
				className: Ba,
				children: [/* @__PURE__ */ (0, U.jsx)(d, { icon: t ? ve : le }), t ? "Show less" : "Show more"]
			}), /* @__PURE__ */ (0, U.jsxs)("button", {
				type: "button",
				onClick: r,
				className: D(Ba, "ml-auto"),
				children: [/* @__PURE__ */ (0, U.jsx)(d, { icon: De }), "Open in dialog"]
			})]
		})]
	});
}
function Ua({ fieldKey: e, instancePath: t, field: n, prop: r, hiddenReason: i, source: a, withHeading: o = !0 }) {
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "space-y-1.5",
		children: [
			o && /* @__PURE__ */ (0, U.jsxs)("div", {
				className: "flex items-start gap-1.5",
				children: [/* @__PURE__ */ (0, U.jsx)(_i, {
					glyph: Q[n.kind],
					className: "mt-0.5 size-4"
				}), /* @__PURE__ */ (0, U.jsxs)("div", {
					className: "min-w-0",
					children: [/* @__PURE__ */ (0, U.jsx)("div", {
						className: "font-medium",
						children: r.title || e
					}), /* @__PURE__ */ (0, U.jsxs)("div", {
						className: "font-mono text-[11px] text-muted-foreground",
						children: [
							t || "/",
							" · ",
							n.kind
						]
					})]
				})]
			}),
			i !== void 0 && /* @__PURE__ */ (0, U.jsxs)("p", {
				className: "flex items-center gap-1 text-amber-700 dark:text-amber-300",
				children: [
					/* @__PURE__ */ (0, U.jsx)(d, { icon: Te }),
					" ",
					i
				]
			}),
			a !== void 0 && /* @__PURE__ */ (0, U.jsxs)("p", {
				"data-debug-extension": a,
				className: "text-muted-foreground",
				children: [
					"Rendered by form extension ",
					/* @__PURE__ */ (0, U.jsx)("span", {
						className: "font-mono",
						children: a
					}),
					" (format ",
					/* @__PURE__ */ (0, U.jsx)("span", {
						className: "font-mono",
						children: n.format
					}),
					")"
				]
			}),
			r.description && /* @__PURE__ */ (0, U.jsx)("p", {
				className: "text-muted-foreground",
				children: r.description
			}),
			/* @__PURE__ */ (0, U.jsx)(Na, {
				prop: r,
				value: n.value
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-debug.js
function Wa(e, t) {
	let n = t.hiddenReason !== void 0, r = /* @__PURE__ */ (0, U.jsx)(Va, { ...t }), i = /* @__PURE__ */ (0, U.jsxs)("div", {
		"data-debug-field": t.fieldKey,
		...n ? { "data-debug-hidden": t.hiddenReason } : {},
		className: D("min-w-0", n && "rounded-md opacity-60 outline-dashed outline-1 outline-offset-2 outline-muted-foreground/60"),
		children: [e.label === null ? r : null, e.value]
	});
	return e.label === null ? {
		label: null,
		value: i
	} : {
		label: /* @__PURE__ */ (0, U.jsxs)("span", {
			className: D("inline-flex min-w-0 items-center gap-1", n && "opacity-60"),
			children: [e.label, r]
		}),
		value: i
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-color.js
var Ga = /^#[0-9a-f]{6}$/i, Ka = "#000000";
function qa({ label: e, value: t, disabled: n, onPick: r }) {
	let i = Ga.test(t);
	return /* @__PURE__ */ (0, U.jsx)("input", {
		type: "color",
		"aria-label": `${e} color picker`,
		"data-jsf-color-swatch": !0,
		value: i ? t.toLowerCase() : Ka,
		disabled: n,
		onChange: (e) => r(e.target.value),
		className: D("size-5 cursor-pointer rounded border border-border bg-transparent p-0 disabled:cursor-not-allowed disabled:opacity-60", !i && "opacity-50")
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-number-stepper.js
function Ja({ field: e, fieldId: t, readOnly: n, size: r }) {
	let i = z(e.value), a = i.trim() === "" ? 0 : Number(i), o = Number.isFinite(a), s = e.schema.multipleOf ?? 1, c = e.schema.minimum ?? -Infinity, l = e.schema.maximum ?? Infinity, u = (t) => {
		if (n || !o) return;
		let r = Math.min(l, Math.max(c, a + t * s));
		e.onChange(e.coerceNumber === !1 ? String(r) : r);
	};
	return /* @__PURE__ */ (0, U.jsx)(xt, {
		clearable: e.nullable === !0,
		clearLabel: `Clear ${e.label} to null`,
		onClear: () => e.onChange(null),
		id: t,
		type: "number",
		step: "any",
		inputMode: "decimal",
		"data-jsf-input": !0,
		...V(e, t),
		...e.schema.minimum === void 0 ? {} : { min: e.schema.minimum },
		...e.schema.maximum === void 0 ? {} : { max: e.schema.maximum },
		className: y[r],
		inputClassName: D(C[r], "[appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none", e.inputClassName),
		value: i,
		disabled: n,
		placeholder: H(e.schema),
		prefix: e.prefix,
		suffix: /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [
			e.suffix ?? (e.unit ? /* @__PURE__ */ (0, U.jsx)("span", {
				className: "text-muted-foreground",
				children: e.unit
			}) : null),
			/* @__PURE__ */ (0, U.jsx)(O, {
				type: "button",
				variant: "ghost",
				size: "xs",
				"aria-label": `Decrease ${e.label}`,
				disabled: n || !o || a <= c,
				onClick: () => u(-1),
				children: "−"
			}),
			/* @__PURE__ */ (0, U.jsx)(O, {
				type: "button",
				variant: "ghost",
				size: "xs",
				"aria-label": `Increase ${e.label}`,
				disabled: n || !o || a >= l,
				onClick: () => u(1),
				children: "+"
			})
		] }),
		onChange: (t) => e.onChange(e.coerceNumber !== !1 && t.trim() !== "" && String(Number(t)) === t.trim() ? Number(t) : t),
		onBlur: (t) => {
			let n = t.currentTarget.value;
			e.coerceNumber !== !1 && n.trim() !== "" && Number.isFinite(Number(n)) && e.onChange(Number(n));
		},
		onKeyDown: (e) => {
			(e.key === "ArrowUp" || e.key === "ArrowDown") && (e.preventDefault(), u(e.key === "ArrowUp" ? 1 : -1));
		}
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-enum-choice.js
var Ya = "default";
function Xa(e, t) {
	let n = e.default;
	if (typeof n != "string" && typeof n != "number" && typeof n != "boolean") return;
	let r = String(n);
	return t.some((e) => e.value === r) ? r : void 0;
}
function Za(e, t) {
	let n = [e.description, t ? `(${Ya})` : void 0].filter(Boolean);
	return n.length > 0 ? n.join(" ") : void 0;
}
var Qa = {
	xs: "sm",
	sm: "sm",
	md: "md",
	lg: "lg",
	xl: "lg"
};
function $a({ field: e, fieldId: t, readOnly: n, options: r, value: i, size: a }) {
	let o = r.some((e) => e.description) ? "lg" : Qa[a], s = Xa(e.schema, r);
	return /* @__PURE__ */ (0, U.jsx)("div", {
		id: t,
		"data-jsf-input": !0,
		className: D(e.inputClassName),
		children: /* @__PURE__ */ (0, U.jsx)(Ae, {
			"aria-label": e.label,
			value: i,
			onChange: (t) => e.onChange(t),
			size: o,
			wrap: !0,
			options: r.map((e) => {
				let t = e.value === s, r = Za(e, t) ?? (e.name ? e.label : void 0);
				return {
					id: e.value,
					label: e.name ?? e.label,
					...typeof e.icon == "string" || (0, W.isValidElement)(e.icon) ? { icon: e.icon } : {},
					...e.description ? { description: e.description } : {},
					...r ? { title: r } : {},
					...t ? {
						marker: Ya,
						implied: !0
					} : {},
					...n ? { disabled: !0 } : {}
				};
			})
		})
	});
}
function eo({ field: e, fieldId: t, readOnly: n, options: r, value: i, size: a }) {
	let o = Xa(e.schema, r), s = i === "" ? o : void 0;
	return /* @__PURE__ */ (0, U.jsx)("div", {
		role: "radiogroup",
		"aria-label": e.label,
		id: t,
		"data-jsf-input": !0,
		className: D("inline-flex flex-wrap items-center gap-1 rounded-md border border-input bg-background p-0.5", e.inputClassName),
		children: r.map((r) => {
			let c = r.value === i, l = r.value === s, u = r.value === o, d = u ? `${t}-default` : void 0;
			return /* @__PURE__ */ (0, U.jsxs)("label", {
				title: Za(r, u),
				"data-implied": l ? "true" : void 0,
				className: D("inline-flex cursor-pointer select-none items-center rounded px-2.5 py-1", C[a], c ? "bg-primary text-primary-foreground" : l ? "text-foreground outline-dashed outline-1 -outline-offset-1 outline-primary/60 hover:bg-accent" : "text-muted-foreground hover:bg-accent hover:text-foreground", n && "cursor-not-allowed opacity-60"),
				children: [
					/* @__PURE__ */ (0, U.jsx)("input", {
						type: "radio",
						name: t,
						className: "sr-only",
						value: r.value,
						checked: c,
						disabled: n,
						"aria-describedby": d,
						onChange: () => e.onChange(r.value)
					}),
					r.label,
					u && /* @__PURE__ */ (0, U.jsx)("span", {
						id: d,
						"aria-hidden": "true",
						className: "ml-1.5 text-[11px] font-normal opacity-70",
						children: Ya
					})
				]
			}, r.value);
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-grid.js
function to({ field: e, fieldId: t, readOnly: n, size: r }) {
	let i = z(e.value), [a, o] = (0, W.useState)(""), s = Be(e.options ?? [], i);
	if (n) {
		let e = s.find((e) => e.value === i);
		return /* @__PURE__ */ (0, U.jsx)("div", {
			id: t,
			"data-jsf-input": !0,
			children: /* @__PURE__ */ (0, U.jsx)(no, {
				option: e ?? {
					value: i,
					label: i
				},
				checked: !0,
				readOnly: !0,
				size: r,
				onSelect: () => {}
			})
		});
	}
	let c = a.trim().toLowerCase(), l = c ? s.filter((e) => e.label.toLowerCase().includes(c) || e.value.toLowerCase().includes(c)) : s;
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "flex w-full flex-col gap-2",
		children: [/* @__PURE__ */ (0, U.jsx)("input", {
			type: "search",
			"aria-label": `Filter ${e.label}`,
			placeholder: "Filter…",
			value: a,
			onChange: (e) => o(e.target.value),
			className: it(r)
		}), /* @__PURE__ */ (0, U.jsxs)("div", {
			role: "radiogroup",
			"aria-label": e.label,
			id: t,
			"data-jsf-input": !0,
			className: "grid grid-cols-2 gap-2 sm:grid-cols-3 md:grid-cols-4",
			children: [l.map((t) => /* @__PURE__ */ (0, U.jsx)(no, {
				option: t,
				checked: t.value === i,
				readOnly: !1,
				size: r,
				onSelect: () => e.onChange(t.value)
			}, t.value)), l.length === 0 && /* @__PURE__ */ (0, U.jsx)("div", {
				className: D("col-span-full py-4 text-center text-muted-foreground", C[r]),
				children: "No matches"
			})]
		})]
	});
}
function no({ option: e, checked: t, readOnly: n, size: r, onSelect: i }) {
	return /* @__PURE__ */ (0, U.jsxs)("button", {
		type: "button",
		role: "radio",
		"aria-checked": t,
		disabled: n,
		onClick: i,
		className: D("flex flex-col items-center justify-center gap-1.5 rounded-md border p-3 text-center transition-colors", C[r], t ? "border-primary bg-primary/5 ring-1 ring-primary" : "border-input hover:border-primary/50 hover:bg-accent", n && "cursor-default opacity-80"),
		children: [/* @__PURE__ */ (0, U.jsx)(l, {
			icon: e.icon,
			className: "text-2xl text-foreground"
		}), /* @__PURE__ */ (0, U.jsx)("span", {
			className: "break-words leading-tight",
			children: e.label
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/lookup-option-badges.js
function ro({ badges: e }) {
	return /* @__PURE__ */ (0, U.jsx)("span", {
		className: "flex shrink-0 items-center gap-1",
		children: e.map((e) => {
			let t = e.tone ? ln[e.tone] : "", n = typeof e.icon == "string" && e.icon !== "";
			return /* @__PURE__ */ (0, U.jsxs)(ue, {
				size: "xxs",
				variant: "soft",
				clickToCopy: !1,
				...n ? { icon: e.icon } : {},
				className: D("border-transparent", t),
				children: [!n && e.icon ? /* @__PURE__ */ (0, U.jsx)(l, {
					icon: e.icon,
					className: "mr-0.5"
				}) : null, e.label]
			}, e.label);
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/lookup-option-view.js
function io(e) {
	let t = e.icon ? e.tone ? /* @__PURE__ */ (0, U.jsx)("span", {
		className: D("inline-flex items-center justify-center rounded p-0.5", ln[e.tone]),
		children: /* @__PURE__ */ (0, U.jsx)(l, { icon: e.icon })
	}) : e.icon : void 0;
	return {
		value: e.value,
		label: e.label,
		selectedLabel: e.label,
		...e.description ? {
			description: e.description,
			descriptionLayout: "inline"
		} : {},
		...t ? { icon: t } : {},
		...e.group ? { group: e.group } : {},
		...e.badges && e.badges.length > 0 ? { trailing: /* @__PURE__ */ (0, U.jsx)(ro, { badges: e.badges }) } : {},
		...e.description ? { title: `${e.label}\n${e.description}` } : {}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionTypes.js
function ao(e) {
	return e.split("_").map((e) => e.charAt(0).toUpperCase() + e.slice(1)).join(" ");
}
function oo(e, t) {
	return t?.[e] ?? ao(e);
}
function so(e, t) {
	if (typeof e != "string" || !t) return;
	let n = Object.keys(t).filter((n) => t[n] === e);
	return n.length === 1 ? n[0] : void 0;
}
function co(e) {
	let t = e.properties?.type;
	return {
		icons: lo(t?.["x-enum-icons"], "x-enum-icons"),
		labels: lo(t?.["x-enum-labels"], "x-enum-labels")
	};
}
function lo(e, t) {
	if (e === void 0) return {};
	if (typeof e != "object" || !e || Array.isArray(e)) throw Error(`connection schema type.${t} must be an object of type -> string`);
	return Object.fromEntries(Object.entries(e).map(([e, n]) => {
		if (typeof n != "string") throw Error(`connection schema type.${t}.${e} must be a string, got ${JSON.stringify(n)}`);
		return [e, n];
	}));
}
function uo({ name: e, namespace: t }) {
	return `connection://${t ? `${t}/` : ""}${e}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionPicker.js
function fo({ options: e, value: t, onChange: n, types: r, typeIcons: i, typeLabels: a, onCreate: o, ...s }) {
	let c = r?.length === 1 ? r[0] : void 0, l = (0, W.useMemo)(() => {
		let t = e.map((e) => {
			let t = so(e.icon, i);
			return {
				option: e,
				group: c ? void 0 : e.group ?? (t ? oo(t, a) : void 0)
			};
		});
		return [...new Set(t.map((e) => e.group))].flatMap((e) => t.filter((t) => t.group === e)).map(({ option: e, group: t }) => {
			let { group: n, ...r } = io(e), i = r.description ? {
				...r,
				descriptionLayout: "stacked"
			} : r;
			return t ? {
				...i,
				group: t
			} : i;
		});
	}, [
		e,
		c,
		i,
		a
	]), u = t !== "" && !e.some((e) => e.value === t) ? [{
		value: t,
		label: t,
		selectedLabel: t
	}, ...l] : l, f = c ? `${oo(c, a)} connection` : "connection", p = o ? /* @__PURE__ */ (0, U.jsxs)("button", {
		type: "button",
		className: "flex w-full items-center gap-2 px-3 py-2 text-left text-sm text-primary hover:bg-muted/60",
		onMouseDown: (e) => e.preventDefault(),
		onClick: () => o(c ? { type: c } : {}),
		children: [/* @__PURE__ */ (0, U.jsx)(M, { className: "size-4" }), `New ${f}…`]
	}) : void 0;
	return /* @__PURE__ */ (0, U.jsx)(F, {
		...s,
		options: u,
		value: t,
		onChange: n,
		allowCustomValue: !1,
		placeholder: `Select a ${f}`,
		ariaLabel: c ? `${oo(c, a)} connection` : "Connection",
		menuWidth: 540,
		...c ? { prefix: /* @__PURE__ */ (0, U.jsx)(d, {
			name: i?.[c] ?? c,
			className: "text-base"
		}) } : {},
		...p ? { footer: p } : {}
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-connection.js
var po = i(), mo = (0, W.lazy)(async () => ({ default: (await import("./CreateConnectionDialog-BFQ4ZX2E.js")).CreateConnectionDialog }));
function ho(e) {
	let t = e.schema["x-connection-types"];
	if (t !== void 0) {
		if (!Array.isArray(t) || t.length === 0 || t.some((e) => typeof e != "string" || e === "")) throw Error(`${e.key}: x-connection-types must be a non-empty list of connection type names, got ${JSON.stringify(t)}`);
		return t;
	}
}
function go({ field: e, fieldId: t, readOnly: n, size: r, options: i, loading: a, onSearch: o }) {
	let s = ii(), [c, l] = (0, W.useState)(), u = ho(e);
	return /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [/* @__PURE__ */ (0, U.jsx)(fo, {
		id: t,
		options: i,
		value: z(e.value),
		onChange: (t) => e.onChange(t),
		disabled: n,
		size: r,
		loading: a,
		onSearch: o,
		...u ? { types: u } : {},
		...s ? { onCreate: l } : {},
		...e.nullable ? {
			clearable: !0,
			clearLabel: `Clear ${e.label} to null`,
			onClear: () => e.onChange(null)
		} : {},
		...qe(e, t)
	}), c && s ? /* @__PURE__ */ (0, U.jsx)(_o, {
		onClose: () => l(void 0),
		children: /* @__PURE__ */ (0, U.jsx)(mo, {
			apiBase: s,
			existing: i.map((e) => e.value),
			...c.type ? { type: c.type } : {},
			onClose: () => l(void 0),
			onCreated: (t) => {
				e.onChange(t), l(void 0), o("");
			}
		})
	}) : null] });
}
function _o({ onClose: e, children: t }) {
	let n = (0, W.useContext)(po.QueryClientContext), [r] = (0, W.useState)(() => n ? void 0 : new po.QueryClient()), i = /* @__PURE__ */ (0, U.jsx)(gt, {
		renderFallback: ({ diagnostics: t }) => /* @__PURE__ */ (0, U.jsx)(Oe, {
			open: !0,
			onClose: e,
			title: "New connection failed",
			size: "lg",
			children: /* @__PURE__ */ (0, U.jsx)(a, {
				diagnostics: t,
				title: "The new connection form failed to load",
				announce: !0
			})
		}),
		children: /* @__PURE__ */ (0, U.jsx)(W.Suspense, {
			fallback: null,
			children: t
		})
	});
	return r ? /* @__PURE__ */ (0, U.jsx)(po.QueryClientProvider, {
		client: r,
		children: i
	}) : i;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/lib/path-tree.js
function vo(e, t) {
	if (!e) return [];
	if (!t) return [e];
	let n = [], r = "";
	for (let i of e) t.includes(i) ? (r && n.push(r), r = "") : r += i;
	return r && n.push(r), n;
}
function yo(e, t, n = {}) {
	let r = [], i = /* @__PURE__ */ new Map();
	for (let n of e) {
		let e = t(n);
		if (e.length === 0) continue;
		let a = r, o = "", s;
		e.forEach((t, n) => {
			o = o ? `${o}/${t}` : t;
			let r = i.get(o);
			r || (r = {
				key: o,
				label: t,
				path: e.slice(0, n + 1),
				items: [],
				children: []
			}, i.set(o, r), a.push(r)), a = r.children, s = r;
		}), s?.items.push(n);
	}
	return n.compare && bo(r, n.compare), r;
}
function bo(e, t) {
	e.sort(t);
	for (let n of e) bo(n.children, t);
}
function xo(e, t) {
	let n = e.children.length > 0;
	return n === t.children.length > 0 ? e.label.localeCompare(t.label) : n ? -1 : 1;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-lookup-tree.js
function So(e) {
	return e.items[0];
}
function Co(e, t) {
	return yo(e, (e) => vo(e.label || e.value, t.delimiters));
}
function wo({ node: e }) {
	let t = So(e);
	return /* @__PURE__ */ (0, U.jsx)("span", {
		className: D("min-w-0 flex-1 truncate text-sm", t ? "text-foreground" : "text-muted-foreground"),
		children: e.label
	});
}
function To({ field: e, fieldId: t, readOnly: n, size: r, options: i, loading: a, hierarchy: o }) {
	let s = (0, W.useMemo)(() => Co(i, o), [i, o]), c = e.lookup?.multi === !0, l = a ? "Loading…" : "Select…";
	if (!c) {
		let i = typeof e.value == "string" ? e.value : "", a = Eo(s, i) ?? null;
		return /* @__PURE__ */ (0, U.jsx)("div", {
			id: t,
			"data-jsf-input": !0,
			children: /* @__PURE__ */ (0, U.jsx)(de, {
				...e.nullable ? {
					clearable: !0,
					clearLabel: `Clear ${e.label} to null`,
					onClear: () => e.onChange(null)
				} : {},
				roots: s,
				getKey: (e) => e.key,
				getChildren: (e) => e.children,
				getSearchText: (e) => e.key,
				defaultOpen: () => !1,
				renderRow: ({ node: e }) => /* @__PURE__ */ (0, U.jsx)(wo, { node: e }),
				isSelectable: (e) => So(e) !== void 0,
				onSelect: (t) => e.onChange(So(t)?.value),
				selected: a,
				revealSelected: !0,
				ariaLabel: e.label,
				disabled: n,
				size: r,
				placeholder: l,
				...i ? { label: i } : {}
			})
		});
	}
	let u = Re(e.value);
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		id: t,
		"data-jsf-input": !0,
		className: "flex flex-col gap-1.5",
		children: [u.length > 0 && /* @__PURE__ */ (0, U.jsx)("ul", {
			className: "flex flex-wrap gap-1",
			children: u.map((t) => /* @__PURE__ */ (0, U.jsxs)("li", {
				className: "inline-flex items-center gap-1 rounded-md border border-border bg-muted/40 py-0.5 pl-2 pr-1 text-xs",
				children: [/* @__PURE__ */ (0, U.jsx)("span", {
					className: "truncate",
					children: t
				}), !n && /* @__PURE__ */ (0, U.jsx)("button", {
					type: "button",
					"aria-label": `Remove ${t}`,
					onClick: () => e.onChange(u.filter((e) => e !== t)),
					className: "rounded p-0.5 text-muted-foreground hover:bg-muted hover:text-foreground",
					children: /* @__PURE__ */ (0, U.jsx)(d, {
						icon: f,
						className: "text-[0.7rem]"
					})
				})]
			}, t))
		}), !n && /* @__PURE__ */ (0, U.jsx)(de, {
			roots: s,
			getKey: (e) => e.key,
			getChildren: (e) => e.children,
			getSearchText: (e) => e.key,
			defaultOpen: () => !1,
			renderRow: ({ node: e }) => /* @__PURE__ */ (0, U.jsx)(wo, { node: e }),
			isSelectable: (e) => {
				let t = So(e);
				return t !== void 0 && !u.includes(t.value);
			},
			onSelect: (t) => {
				let n = So(t);
				n && e.onChange([...u, n.value]);
			},
			ariaLabel: e.label,
			size: r,
			renderTrigger: ({ triggerRef: t, toggle: n }) => /* @__PURE__ */ (0, U.jsxs)("button", {
				ref: t,
				type: "button",
				onClick: n,
				className: "inline-flex w-fit items-center gap-1.5 rounded-md border border-dashed border-input px-2 py-1 text-xs text-muted-foreground transition-colors hover:border-input hover:text-foreground",
				children: [/* @__PURE__ */ (0, U.jsx)(d, {
					icon: M,
					className: "text-[0.7rem]"
				}), a ? "Loading…" : `Add ${e.label ?? "value"}`]
			})
		})]
	});
}
function Eo(e, t) {
	if (!t) return null;
	for (let n of e) {
		if (So(n)?.value === t) return n;
		let e = Eo(n.children, t);
		if (e) return e;
	}
	return null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-tags-combobox.js
function Do({ field: e, fieldId: t, readOnly: n, size: r, options: i, itemType: a, separators: o, loading: s, onSearch: c }) {
	let l = ko(e.value), [u, d] = (0, W.useState)(), f = `${t}-refusal`, p = qe(e, t), m = a === "string" && e.itemSchema ? e.itemSchema : void 0;
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "w-full",
		children: [/* @__PURE__ */ (0, U.jsx)(F, {
			multiple: !0,
			variant: "tags",
			...e.nullable ? {
				clearable: !0,
				clearLabel: `Clear ${e.label} to null`,
				onClear: () => e.onChange(null)
			} : {},
			id: t,
			options: i.length === 0 ? [] : Ce(i, l),
			value: l,
			onChange: (t) => e.onChange(t.map((e) => Ao(e, a))),
			disabled: n,
			...n ? {} : { inputPlaceholder: H(e.schema) || (a === "integer" ? "Add integer…" : a === "number" ? "Add number…" : a === "string" ? "Add tag…" : "Choose values…") },
			size: r,
			allowCustomValue: e.allowCustomValue ?? a !== void 0,
			prefix: e.prefix,
			suffix: e.suffix,
			...o ? { separators: o } : {},
			...s === void 0 ? {} : { loading: s },
			...c ? { onSearch: c } : {},
			...p,
			...u ? {
				invalid: !0,
				describedBy: [p.describedBy, f].filter(Boolean).join(" ")
			} : {},
			...m ? {
				onCreate: (t) => {
					let n = Oo(m, t.value, e.label);
					return d(n), n ? null : t.value;
				},
				onInputValueChange: () => d(void 0)
			} : {},
			...e.inputClassName ? { className: e.inputClassName } : {},
			...H(e.schema) ? { placeholder: H(e.schema) } : {}
		}), u && /* @__PURE__ */ (0, U.jsx)("p", {
			id: f,
			role: "alert",
			className: "mt-1 text-xs text-destructive",
			children: u
		})]
	});
}
function Oo(e, t, n) {
	let { pattern: r, minLength: i, maxLength: a } = e;
	if (!((typeof r != "string" || new RegExp(r, "u").test(t)) && (typeof i != "number" || t.length >= i) && (typeof a != "number" || t.length <= a))) return `“${t}” is not a valid ${e.title || n}${e.description ? `: ${e.description}` : typeof r == "string" ? `; it must match ${r}` : ""}`;
}
function ko(e) {
	return Array.isArray(e) ? e.filter((e) => typeof e == "string" || typeof e == "number").map(String) : [];
}
function Ao(e, t) {
	if (t !== "integer" && t !== "number") return e;
	let n = e.trim();
	return n === "" || !Number.isFinite(Number(n)) ? e : Number(n);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-fields.js
var jo = (0, W.lazy)(async () => ({ default: (await import("./MdxEditorField-DLlK20Po.js")).MdxEditorField }));
function Mo({ field: e, fieldId: t, size: n }) {
	let r = z(e.value), i = e.schema.format === "password", a = i && r ? "••••••••" : e.kind === "date" && r ? N(r) : r;
	return /* @__PURE__ */ (0, U.jsx)("span", {
		id: t,
		"data-jsf-input": !0,
		"data-jsf-readonly": !0,
		className: D("flex items-center text-foreground", y[n], C[n]),
		title: i ? void 0 : r || void 0,
		children: a || /* @__PURE__ */ (0, U.jsx)("span", {
			className: "text-muted-foreground",
			children: "—"
		})
	});
}
function No({ field: e, fieldId: t, readOnly: n, size: r }) {
	let i = e.prefix ?? (e.schema.format === "color" ? /* @__PURE__ */ (0, U.jsx)(qa, {
		label: e.label,
		value: z(e.value),
		disabled: n,
		onPick: e.onChange
	}) : void 0);
	return /* @__PURE__ */ (0, U.jsx)(xt, {
		prefix: i,
		suffix: e.suffix,
		clearable: e.nullable === !0,
		clearLabel: `Clear ${e.label} to null`,
		onClear: () => e.onChange(null),
		id: t,
		type: e.schema.format === "password" ? "password" : "text",
		autoComplete: e.schema.format === "password" ? "new-password" : void 0,
		"data-jsf-input": !0,
		...V(e, t),
		className: y[r],
		inputClassName: D(C[r], e.inputClassName),
		value: z(e.value),
		disabled: n,
		placeholder: H(e.schema),
		onChange: (t) => e.onChange(t)
	});
}
function Po({ field: e, fieldId: t, readOnly: n, size: r }) {
	if (e.schema["x-number-display"] === "slider" && typeof e.schema.maximum == "number") return /* @__PURE__ */ (0, U.jsx)(Io, {
		field: e,
		fieldId: t,
		readOnly: n,
		size: r
	});
	if (e.schema["x-number-display"] === "stepper") return /* @__PURE__ */ (0, U.jsx)(Ja, {
		field: e,
		fieldId: t,
		readOnly: n,
		size: r
	});
	let i = e.coerceNumber !== !1, a = typeof e.schema.multipleOf == "number" ? e.schema.multipleOf : void 0, o = a !== void 0 && !(e.allowCustomValue && typeof e.value == "string" && e.value.includes("{{")), s = e.suffix ?? (e.unit ? /* @__PURE__ */ (0, U.jsx)("span", {
		className: "pointer-events-none select-none text-muted-foreground",
		children: e.unit
	}) : void 0);
	return /* @__PURE__ */ (0, U.jsx)(xt, {
		prefix: e.prefix,
		suffix: s,
		clearable: e.nullable === !0,
		clearLabel: `Clear ${e.label} to null`,
		onClear: () => e.onChange(null),
		id: t,
		type: o ? "number" : "text",
		inputMode: "decimal",
		...o ? {
			step: a,
			...typeof e.schema.minimum == "number" ? { min: e.schema.minimum } : {},
			...typeof e.schema.maximum == "number" ? { max: e.schema.maximum } : {}
		} : {},
		"data-jsf-input": !0,
		...V(e, t),
		className: y[r],
		inputClassName: D(C[r], e.inputClassName),
		value: z(e.value),
		disabled: n,
		placeholder: H(e.schema),
		onChange: (t) => {
			i && t.trim() !== "" && String(Number(t)) === t.trim() ? e.onChange(Number(t)) : e.onChange(t);
		},
		onBlur: (t) => {
			let n = t.target.value;
			i && n.trim() !== "" && Number.isFinite(Number(n)) && e.onChange(Number(n));
		}
	});
}
var Fo = "absolute inset-0 h-6 w-full cursor-pointer appearance-none bg-transparent focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-50 [&::-webkit-slider-runnable-track]:h-1 [&::-webkit-slider-runnable-track]:rounded-full [&::-webkit-slider-runnable-track]:bg-transparent [&::-webkit-slider-thumb]:size-3.5 [&::-webkit-slider-thumb]:-mt-[5px] [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:border [&::-webkit-slider-thumb]:border-background/80 [&::-webkit-slider-thumb]:bg-primary [&::-webkit-slider-thumb]:shadow-sm [&::-moz-range-track]:h-1 [&::-moz-range-track]:rounded-full [&::-moz-range-track]:bg-transparent [&::-moz-range-thumb]:size-3.5 [&::-moz-range-thumb]:appearance-none [&::-moz-range-thumb]:rounded-full [&::-moz-range-thumb]:border-0 [&::-moz-range-thumb]:bg-primary [&::-moz-range-thumb]:shadow-sm";
function Io({ field: e, fieldId: t, readOnly: n, size: r }) {
	let i = typeof e.schema.minimum == "number" ? e.schema.minimum : 0, a = typeof e.schema.maximum == "number" ? e.schema.maximum : 100, o = typeof e.schema.multipleOf == "number" ? e.schema.multipleOf : 1, s = typeof e.value == "number" ? e.value : Number(z(e.value)), c = Number.isFinite(s), l = c ? Math.min(a, Math.max(i, s)) : i, u = a > i ? (l - i) / (a - i) * 100 : 0;
	return /* @__PURE__ */ (0, U.jsx)(Ge, {
		clearable: e.nullable === !0 && !n && e.value != null,
		clearLabel: `Clear ${e.label} to null`,
		onClear: () => e.onChange(null),
		children: /* @__PURE__ */ (0, U.jsxs)("div", {
			className: "flex items-center gap-3",
			children: [/* @__PURE__ */ (0, U.jsxs)("div", {
				className: "relative h-6 min-w-0 flex-1",
				children: [
					/* @__PURE__ */ (0, U.jsx)("div", { className: "absolute inset-x-0 top-1/2 h-1 -translate-y-1/2 rounded-full bg-border" }),
					/* @__PURE__ */ (0, U.jsx)("div", {
						className: "absolute left-0 top-1/2 h-1 -translate-y-1/2 rounded-full bg-primary/70",
						style: { width: `${u}%` }
					}),
					/* @__PURE__ */ (0, U.jsx)("input", {
						id: t,
						"data-jsf-input": !0,
						type: "range",
						"aria-label": e.label,
						...V(e, t),
						min: i,
						max: a,
						step: o,
						value: l,
						disabled: n,
						className: D(Fo, e.inputClassName),
						onChange: (t) => e.onChange(Number(t.target.value))
					})
				]
			}), /* @__PURE__ */ (0, U.jsx)("span", {
				className: D("w-16 shrink-0 text-right tabular-nums", C[r]),
				children: c ? l.toLocaleString() : "—"
			})]
		})
	});
}
function Lo({ field: e, fieldId: t, readOnly: n, size: r }) {
	let i = z(e.value);
	if (!n && e.allowCustomValue && i.includes("{{")) return /* @__PURE__ */ (0, U.jsx)(No, {
		field: e,
		fieldId: t,
		readOnly: n,
		size: r
	});
	if (n) return /* @__PURE__ */ (0, U.jsx)("div", {
		id: t,
		"data-jsf-input": !0,
		className: D("flex items-center text-foreground", y[r], C[r]),
		title: i || void 0,
		children: i ? N(i) : /* @__PURE__ */ (0, U.jsx)("span", {
			className: "text-muted-foreground",
			children: "—"
		})
	});
	let a = /* @__PURE__ */ (0, U.jsx)(Et, {
		clearable: e.nullable === !0,
		clearLabel: `Clear ${e.label} to null`,
		onClear: () => e.onChange(null),
		disabled: n,
		mode: e.dateFormat === "date" ? "date" : "datetime",
		id: t,
		"aria-label": e.label,
		"data-jsf-input": !0,
		...V(e, t),
		inputClassName: D(it(r), e.prefix && "pl-8", e.suffix ? "pr-14" : "pr-8"),
		value: i,
		onChange: (t) => e.onChange(t),
		placeholder: H(e.schema),
		prefix: e.prefix,
		suffix: e.suffix
	});
	return e.dateFormat === "date-math" ? /* @__PURE__ */ (0, U.jsx)(ae, {
		label: e.label,
		value: i,
		readOnly: n,
		onChange: (t) => e.onChange(t),
		children: a
	}) : a;
}
function Ro({ field: e, fieldId: t, readOnly: n, size: r }) {
	return typeof e.value == "boolean" || e.value === void 0 || e.value === null ? /* @__PURE__ */ (0, U.jsxs)("div", {
		className: D("flex items-center gap-1", y[r]),
		children: [e.prefix, /* @__PURE__ */ (0, U.jsx)(ge, {
			id: t,
			"data-jsf-input": !0,
			...V(e, t),
			checked: e.value === !0,
			disabled: n,
			onChange: e.onChange
		})]
	}) : /* @__PURE__ */ (0, U.jsx)(No, {
		field: e,
		fieldId: t,
		readOnly: n,
		size: r
	});
}
function zo({ field: e, fieldId: t, readOnly: n, size: r }) {
	let i = z(e.value), a = Be(e.options ?? [], i);
	return e.display === "grid" ? /* @__PURE__ */ (0, U.jsx)(Ge, {
		clearable: e.nullable === !0 && !n && e.value != null,
		clearLabel: `Clear ${e.label} to null`,
		onClear: () => e.onChange(null),
		children: /* @__PURE__ */ (0, U.jsx)(to, {
			field: e,
			fieldId: t,
			readOnly: n,
			size: r
		})
	}) : e.display === "radio" ? /* @__PURE__ */ (0, U.jsx)(Ge, {
		clearable: e.nullable === !0 && !n && e.value != null,
		clearLabel: `Clear ${e.label} to null`,
		onClear: () => e.onChange(null),
		children: /* @__PURE__ */ (0, U.jsx)(eo, {
			field: e,
			fieldId: t,
			readOnly: n,
			options: a,
			value: i,
			size: r
		})
	}) : e.display === "segmented" ? /* @__PURE__ */ (0, U.jsx)(Ge, {
		clearable: e.nullable === !0 && !n && e.value != null,
		clearLabel: `Clear ${e.label} to null`,
		onClear: () => e.onChange(null),
		children: /* @__PURE__ */ (0, U.jsx)($a, {
			field: e,
			fieldId: t,
			readOnly: n,
			options: a,
			value: i,
			size: r
		})
	}) : /* @__PURE__ */ (0, U.jsx)(F, {
		id: t,
		options: a,
		value: i,
		disabled: n,
		size: r,
		allowCustomValue: e.allowCustomValue ?? !1,
		...e.nullable ? { clearable: !0 } : {},
		clearLabel: `Clear ${e.label} to null`,
		...e.nullable ? { onClear: () => e.onChange(null) } : {},
		onChange: (t) => e.onChange(t),
		prefix: e.prefix,
		suffix: e.suffix,
		...qe(e, t),
		...e.inputClassName ? { className: e.inputClassName } : {},
		...H(e.schema) ? { placeholder: H(e.schema) } : {}
	});
}
function Bo(e) {
	let [t, n] = (0, W.useState)(), r = `${e.fieldId}-lookup-error`;
	return /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [/* @__PURE__ */ (0, U.jsx)(Vo, {
		...e,
		onError: n,
		...t ? { errorId: r } : {}
	}), t && /* @__PURE__ */ (0, U.jsx)("p", {
		id: r,
		role: "alert",
		"data-jsf-lookup-error": !0,
		className: "text-xs text-destructive",
		children: t
	})] });
}
function Vo({ field: e, fieldId: t, readOnly: n, size: r, rootValue: i, onError: a, errorId: o }) {
	let s = e.lookup, c = Qr(s), l = z(e.value), [u, d] = (0, W.useState)([]), [f, p] = (0, W.useState)(!1), m = (0, W.useRef)(i);
	m.current = i;
	let h = (0, W.useCallback)((e) => {
		if (!s || !c) return;
		p(!0);
		let t = m.current;
		c({
			descriptor: s,
			query: e,
			...t ? { rootValue: t } : {}
		}).then((e) => {
			d(e), a(void 0);
		}).catch((e) => a(e instanceof Error ? e.message : String(e))).finally(() => p(!1));
	}, [
		s,
		c,
		a
	]), g = s ? JSON.stringify(ei(s, i)) : "";
	return (0, W.useEffect)(() => {
		s && c ? h("") : d([]);
	}, [g, h]), s?.hierarchy ? /* @__PURE__ */ (0, U.jsx)(To, {
		field: e,
		fieldId: t,
		readOnly: n,
		size: r,
		options: u,
		loading: f,
		hierarchy: s.hierarchy
	}) : s?.multi ? /* @__PURE__ */ (0, U.jsx)(Do, {
		field: e,
		fieldId: t,
		readOnly: n,
		size: r,
		options: u,
		loading: f,
		...c ? { onSearch: h } : {}
	}) : !s || !c ? /* @__PURE__ */ (0, U.jsx)(F, {
		id: t,
		options: Be([], l),
		...e.nullable ? {
			clearable: !0,
			clearLabel: `Clear ${e.label} to null`,
			onClear: () => e.onChange(null)
		} : {},
		value: l,
		disabled: n,
		size: r,
		allowCustomValue: !0,
		onChange: (t) => e.onChange(t),
		...qe(e, t),
		...H(e.schema) ? { placeholder: H(e.schema) } : {}
	}) : e.schema.format === "connection" ? /* @__PURE__ */ (0, U.jsx)(go, {
		field: e,
		fieldId: t,
		readOnly: n,
		size: r,
		options: u,
		loading: f,
		onSearch: h
	}) : /* @__PURE__ */ (0, U.jsx)(F, {
		id: t,
		options: Be(u, l).map(io),
		...e.nullable ? {
			clearable: !0,
			clearLabel: `Clear ${e.label} to null`,
			onClear: () => e.onChange(null)
		} : {},
		value: l,
		disabled: n,
		size: r,
		loading: f,
		allowCustomValue: e.allowCustomValue ?? !1,
		onSearch: h,
		onChange: (t) => e.onChange(t),
		...qe(e, t),
		...o ? {
			invalid: !0,
			describedBy: o
		} : {},
		...H(e.schema) ? { placeholder: H(e.schema) } : {}
	});
}
function Ho({ field: e, fieldId: t, readOnly: n, size: r }) {
	let i = z(e.value);
	return n ? /* @__PURE__ */ (0, U.jsx)("span", {
		id: t,
		"data-jsf-input": !0,
		"data-jsf-readonly": !0,
		className: D("block whitespace-pre-wrap break-words text-foreground", C[r]),
		title: i || void 0,
		children: i || /* @__PURE__ */ (0, U.jsx)("span", {
			className: "text-muted-foreground",
			children: "—"
		})
	}) : /* @__PURE__ */ (0, U.jsx)(xt, {
		as: "textarea",
		prefix: e.prefix,
		suffix: e.suffix,
		clearable: e.nullable === !0,
		clearLabel: `Clear ${e.label} to null`,
		onClear: () => e.onChange(null),
		id: t,
		"data-jsf-input": !0,
		...V(e, t),
		rows: 4,
		className: "h-auto min-h-[5rem]",
		inputClassName: D(C[r], e.inputClassName),
		value: i,
		disabled: n,
		placeholder: H(e.schema),
		onChange: (t) => e.onChange(t)
	});
}
function Uo({ field: e, fieldId: t, readOnly: n, size: r }) {
	let i = /* @__PURE__ */ (0, U.jsx)("textarea", {
		id: t,
		"data-jsf-input": !0,
		...V(e, t),
		rows: 6,
		className: D(it(r), "h-auto resize-y font-mono", e.prefix && "pl-8", e.suffix && "pr-8"),
		value: z(e.value),
		disabled: n,
		placeholder: H(e.schema),
		onChange: (t) => e.onChange(t.target.value)
	});
	return /* @__PURE__ */ (0, U.jsx)(W.Suspense, {
		fallback: i,
		children: /* @__PURE__ */ (0, U.jsx)(jo, {
			clearable: e.nullable === !0,
			clearLabel: `Clear ${e.label} to null`,
			onClear: () => e.onChange(null),
			id: t,
			value: z(e.value),
			readOnly: n,
			size: r,
			placeholder: H(e.schema),
			onChange: (t) => e.onChange(t),
			...e.markdownOptions
		})
	});
}
function Wo({ field: e, size: t }) {
	let n = e.displayVariant ?? "text";
	if (n === "divider") return /* @__PURE__ */ (0, U.jsx)("hr", {
		"data-jsf-input": !0,
		className: "my-1 w-full border-t border-border"
	});
	if (n === "spacer") return /* @__PURE__ */ (0, U.jsx)("div", {
		"data-jsf-input": !0,
		"aria-hidden": !0,
		className: "h-2"
	});
	if (n === "heading") return /* @__PURE__ */ (0, U.jsx)("div", {
		"data-jsf-input": !0,
		className: D("border-b border-border pb-1 font-semibold text-foreground", C[t]),
		children: e.label
	});
	let r = e.description ?? z(e.value) ?? e.label;
	return /* @__PURE__ */ (0, U.jsx)("p", {
		"data-jsf-input": !0,
		className: D("text-muted-foreground", C[t]),
		children: r || e.label
	});
}
function Go({ field: e, fieldId: t, size: n }) {
	let r = z(e.value), i = e.href ?? (/^https?:\/\//i.test(r) ? r : void 0);
	return i ? /* @__PURE__ */ (0, U.jsx)("a", {
		id: t,
		"data-jsf-input": !0,
		href: i,
		target: "_blank",
		rel: "noreferrer noopener",
		className: D("inline-flex items-center text-primary underline underline-offset-2", y[n], C[n]),
		children: r || e.label || i
	}) : /* @__PURE__ */ (0, U.jsx)(Mo, {
		field: e,
		fieldId: t,
		size: n
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiWarningCircle.js
var Ko = Object.assign(({ size: e = "1em", className: t, title: n, style: r, ...i }) => {
	let a = typeof t == "string" && /\btext-/.test(t) || r && r.color != null ? r : {
		color: "#d97706",
		...r
	};
	return /* @__PURE__ */ (0, U.jsx)("svg", {
		xmlns: "http://www.w3.org/2000/svg",
		width: e,
		height: e,
		viewBox: "0 0 256 256",
		role: n ? "img" : "presentation",
		"aria-label": n,
		"aria-hidden": !n || void 0,
		className: t,
		style: a,
		...i,
		children: /* @__PURE__ */ (0, U.jsx)("path", {
			fill: "currentColor",
			d: "M128 26a102 102 0 1 0 102 102A102.12 102.12 0 0 0 128 26m0 192a90 90 0 1 1 90-90a90.1 90.1 0 0 1-90 90m-6-82V80a6 6 0 0 1 12 0v56a6 6 0 0 1-12 0m16 36a10 10 0 1 1-10-10a10 10 0 0 1 10 10"
		})
	});
}, {
	__source: "ph:warning-circle-light",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "warning-circle",
	__defaultColor: "#d97706",
	displayName: "UiWarningCircle"
}), qo = Object.assign(({ size: e = "1em", className: t, title: n, style: r, ...i }) => {
	let a = typeof t == "string" && /\btext-/.test(t) || r && r.color != null ? r : {
		color: "#d97706",
		...r
	};
	return /* @__PURE__ */ (0, U.jsx)("svg", {
		xmlns: "http://www.w3.org/2000/svg",
		width: e,
		height: e,
		viewBox: "0 0 256 256",
		role: n ? "img" : "presentation",
		"aria-label": n,
		"aria-hidden": !n || void 0,
		className: t,
		style: a,
		...i,
		children: /* @__PURE__ */ (0, U.jsx)("path", {
			fill: "currentColor",
			d: "M128 24a104 104 0 1 0 104 104A104.11 104.11 0 0 0 128 24m-8 56a8 8 0 0 1 16 0v56a8 8 0 0 1-16 0Zm8 104a12 12 0 1 1 12-12a12 12 0 0 1-12 12"
		})
	});
}, {
	__source: "ph:warning-circle-fill",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "warning-circle",
	__defaultColor: "#d97706",
	displayName: "UiWarningCircleFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-item-row.js
function Jo({ glyph: e }) {
	return e ? /* @__PURE__ */ (0, U.jsx)("span", {
		title: e.label,
		className: D("inline-flex size-6 shrink-0 items-center justify-center rounded-md ring-1 ring-inset", ln[e.tone]),
		children: e.icon != null && /* @__PURE__ */ (0, U.jsx)(l, {
			icon: e.icon,
			className: "text-[13px]"
		})
	}) : null;
}
function Yo({ badge: e }) {
	return e ? /* @__PURE__ */ (0, U.jsxs)("span", {
		className: "inline-flex shrink-0 items-center gap-1 rounded-full border border-border px-2 py-0.5 text-[11px] text-muted-foreground",
		children: [e.icon != null && /* @__PURE__ */ (0, U.jsx)(l, {
			icon: e.icon,
			className: "text-[13px]"
		}), e.label]
	}) : null;
}
function Xo({ badges: e }) {
	return /* @__PURE__ */ (0, U.jsx)(U.Fragment, { children: e?.map((e) => /* @__PURE__ */ (0, U.jsx)(Yo, { badge: { label: e } }, e)) });
}
function Zo({ count: e }) {
	if (e <= 0) return null;
	let t = e === 1 ? "1 error" : `${e} errors`;
	return /* @__PURE__ */ (0, U.jsxs)("span", {
		title: t,
		className: "inline-flex shrink-0 items-center gap-1 text-xs text-destructive",
		children: [/* @__PURE__ */ (0, U.jsx)(d, {
			icon: Ko,
			className: "text-sm"
		}), t]
	});
}
function Qo() {
	return /* @__PURE__ */ (0, U.jsx)("span", {
		title: "Required",
		className: "inline-flex shrink-0 items-center text-destructive",
		children: /* @__PURE__ */ (0, U.jsx)(d, {
			icon: bi,
			className: "text-[11px]"
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-cards-array.js
function $o({ field: e, ctx: t, readOnly: n }) {
	let r = Array.isArray(e.value) ? e.value : [], i = e.itemSchema ?? { type: "object" }, a = e.itemSpec ?? _n(e.schema, i), o = En(a, e.schema), s = {
		...t,
		readOnly: n,
		depth: t.depth + 1,
		...e.helpDisplay ? { layout: {
			...t.layout,
			help: e.helpDisplay
		} } : {}
	};
	function c(t) {
		e.onChange(t);
	}
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "flex flex-col gap-2",
		children: [
			r.map((o, l) => {
				let u = e.itemSummary?.({
					item: o,
					index: l
				}) ?? Cn({
					item: o,
					index: l,
					spec: a,
					itemSchema: i
				});
				return /* @__PURE__ */ (0, U.jsxs)("article", {
					className: D("group rounded-lg border-l-4 border-border", t.presentation ? "bg-muted/20" : "border shadow-sm", u.glyph ? un[u.glyph.tone] : void 0),
					children: [/* @__PURE__ */ (0, U.jsxs)("header", {
						className: D("flex flex-wrap items-center gap-2 rounded-tr-md border-b border-border bg-muted/40", t.presentation ? "px-2 py-1" : "px-3 py-2"),
						children: [
							/* @__PURE__ */ (0, U.jsx)("span", {
								className: "w-5 shrink-0 text-center font-mono text-xs text-muted-foreground",
								children: l + 1
							}),
							/* @__PURE__ */ (0, U.jsx)("span", {
								className: "shrink-0 text-sm font-semibold",
								children: u.title
							}),
							/* @__PURE__ */ (0, U.jsx)(Yo, { badge: u.badge }),
							/* @__PURE__ */ (0, U.jsx)(Xo, { badges: u.badges }),
							u.flagged && /* @__PURE__ */ (0, U.jsx)(Qo, {}),
							u.summary && /* @__PURE__ */ (0, U.jsx)("code", {
								className: "truncate font-mono text-xs text-muted-foreground",
								children: u.summary
							}),
							!n && /* @__PURE__ */ (0, U.jsx)(ee, {
								label: u.title,
								index: l,
								count: r.length,
								size: t.size,
								...bn(a, "reorder") ? { onMove: (e) => c(h(r, l, e)) } : {},
								...bn(a, "duplicate") ? { onDuplicate: () => c(v(r, l)) } : {},
								...bn(a, "remove") && Ke(e, r.length) ? { onRemove: () => c(g(r, l)) } : {}
							})
						]
					}), /* @__PURE__ */ (0, U.jsx)("div", {
						className: t.presentation ? "p-2" : "p-3",
						children: t.render.renderFieldNodes({
							key: `${e.key}[${l}]`,
							prop: i,
							required: !1,
							value: o,
							onChange: (e) => c(x(r, l, e)),
							instancePath: X(t.instancePath, l)
						}, s)?.value ?? null
					})]
				}, l);
			}),
			r.length === 0 && o && /* @__PURE__ */ (0, U.jsx)("p", {
				className: "text-xs leading-snug text-muted-foreground",
				children: o
			}),
			!n && et(e, r.length) && /* @__PURE__ */ (0, U.jsxs)(O, {
				type: "button",
				variant: "outline",
				className: D("gap-1.5 self-start", b[t.size]),
				onClick: () => c([...r, Me(i)]),
				children: [/* @__PURE__ */ (0, U.jsx)(d, {
					icon: M,
					className: "text-sm"
				}), wn(a)]
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-array-rows.js
var es = [];
function ts(e, t) {
	let n = t?.nextKey ?? 0, r = t?.pendingRows;
	if (r?.length === e.length && r.every((t, n) => Object.is(t.item, e[n]))) return {
		items: e,
		rows: r,
		nextKey: n
	};
	let i = /* @__PURE__ */ new Map();
	for (let e of t?.rows ?? []) {
		let t = i.get(e.item);
		t ? t.push(e.key) : i.set(e.item, [e.key]);
	}
	return {
		items: e,
		rows: e.map((e) => ({
			item: e,
			key: i.get(e)?.shift() ?? n++
		})),
		nextKey: n
	};
}
function ns(e) {
	let t = Array.isArray(e) ? e : es, [n, r] = (0, W.useState)(() => ts(t)), i = n.items === t ? n : ts(t, n);
	i !== n && r(i);
	function a(e) {
		r({
			...i,
			pendingRows: e
		});
	}
	return {
		rows: i.rows,
		rememberRows: a
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-accordion-array.js
function rs({ field: e, ctx: t, readOnly: n, toolbar: r }) {
	let i = Array.isArray(e.value) ? e.value : [], { rows: a } = ns(t.presentation ? e.value : void 0), o = e.itemSchema ?? { type: "object" }, s = e.itemSpec ?? _n(e.schema, o), c = En(s, e.schema), l = Tn(s, i.length), u = {
		...t,
		readOnly: n,
		depth: t.depth + 1,
		...e.helpDisplay ? { layout: {
			...t.layout,
			help: e.helpDisplay
		} } : {}
	};
	function d(t, n) {
		return e.itemSummary?.({
			item: t,
			index: n
		}) ?? Cn({
			item: t,
			index: n,
			spec: s,
			itemSchema: o
		});
	}
	function f({ item: e, index: n, open: r }) {
		let i = d(e, n);
		return /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [
			/* @__PURE__ */ (0, U.jsx)(Jo, { glyph: i.glyph }),
			/* @__PURE__ */ (0, U.jsx)("span", {
				className: "shrink-0 text-sm font-medium",
				children: i.title
			}),
			/* @__PURE__ */ (0, U.jsx)(Yo, { badge: i.badge }),
			/* @__PURE__ */ (0, U.jsx)(Xo, { badges: i.badges }),
			i.flagged && /* @__PURE__ */ (0, U.jsx)(Qo, {}),
			i.summary && /* @__PURE__ */ (0, U.jsx)("code", {
				className: "truncate font-mono text-xs text-muted-foreground",
				children: i.summary
			}),
			!r && /* @__PURE__ */ (0, U.jsx)(Zo, { count: zr(t.errors, X(t.instancePath, n)) })
		] });
	}
	return t.presentation ? /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "min-w-0 space-y-1",
		children: [
			l !== void 0 && /* @__PURE__ */ (0, U.jsx)("div", {
				className: "text-xs text-muted-foreground",
				children: l
			}),
			a.map(({ item: e, key: n }, r) => /* @__PURE__ */ (0, U.jsx)("div", {
				className: D("flex min-w-0 flex-wrap items-center gap-2 rounded px-2 py-1 even:bg-muted/40", S[t.size]),
				children: f({
					item: e,
					index: r,
					open: !1
				})
			}, n)),
			i.length === 0 && c && /* @__PURE__ */ (0, U.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: c
			})
		]
	}) : /* @__PURE__ */ (0, U.jsx)(ce, {
		items: i,
		onChange: (t) => e.onChange(t),
		...l === void 0 ? {} : { summary: l },
		...r === void 0 ? {} : { toolbar: r },
		size: t.size,
		readOnly: n,
		itemId: (e) => B(X(t.instancePath, e), t.idPrefix),
		focusSelector: "[data-jsf-input]",
		itemLabel: ({ item: e, index: t }) => d(e, t).title,
		allowReorder: bn(s, "reorder"),
		allowDuplicate: bn(s, "duplicate"),
		allowRemove: bn(s, "remove") && Ke(e, i.length),
		...et(e, i.length) ? { onCreate: () => Me(o) } : {},
		addLabel: wn(s),
		...c ? { addDescription: c } : {},
		renderHeader: f,
		renderBody: ({ item: n, index: r, onChange: i }) => t.render.renderFieldNodes({
			key: `${e.key}[${r}]`,
			prop: o,
			required: !1,
			value: n,
			onChange: i,
			instancePath: X(t.instancePath, r)
		}, u)?.value ?? null
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-extensions.js
function is(e, t, n, r) {
	return n.reduce((t, n) => n(e, t, r), t);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-table-array.js
function as({ field: e, ctx: t, readOnly: n, toolbar: r }) {
	let i = Array.isArray(e.value) ? e.value : [], { rows: a, rememberRows: o } = ns(e.value), s = e.itemSchema ?? { type: "object" }, c = Nr(e, t), l = c.valueCells, { columns: u, rows: f } = Pr(s, i, c), p = {
		...t,
		readOnly: n,
		depth: t.depth + 1,
		...l ? { hideReadOnlyFields: !1 } : {}
	}, m = !n && Ke(e, i.length);
	function h(t) {
		o(t), e.onChange(t.map((e) => e.item));
	}
	function _(n, r, i) {
		let { item: o } = n, u = T(o) ? o : {}, d = f[r]?.[i], m = d ? t.render.renderFieldNodes({
			key: `${e.key}[${r}].${i}`,
			prop: l ? {
				...d,
				readOnly: !0
			} : d,
			required: !1,
			value: u[i],
			onChange: (e) => h(x(a, r, {
				...n,
				item: Cr(s, {
					root: c.rootValue ?? u,
					...c.evaluate ? { evaluate: c.evaluate } : {},
					value: u,
					key: i,
					next: e
				})
			})),
			instancePath: X(X(t.instancePath, r), i)
		}, p) : null;
		if (!m) return /* @__PURE__ */ (0, U.jsx)("span", {
			"data-jsf-cell-placeholder": !0,
			"aria-hidden": "true",
			className: D("block", S[t.size])
		});
		let g = l || d?.readOnly === !0;
		return t.presentation || g ? /* @__PURE__ */ (0, U.jsx)("div", {
			"data-jsf-value-cell": "",
			className: D("flex min-w-0 items-center [overflow-wrap:anywhere] [&_span[data-jsf-readonly]]:h-auto [&_span[data-jsf-readonly]]:min-w-0", g && "max-w-[32rem] [&_span[data-jsf-readonly]]:line-clamp-3", S[t.size]),
			children: m.value
		}) : m.value;
	}
	function v(e, n, r) {
		let i = {
			...t.rootValue ? { rootValue: t.rootValue } : {},
			...t.onRootChange ? { onRootChange: t.onRootChange } : {}
		}, a = J({
			key: e,
			prop: n,
			required: !1,
			value: void 0,
			onChange: () => {}
		});
		for (let r of t.pre) {
			if (!a) break;
			a = r(a, {
				key: e,
				prop: n,
				value: void 0,
				...i
			});
		}
		return a ? is(a, {
			label: r,
			value: null
		}, t.post, i).label : r;
	}
	let w = /* @__PURE__ */ (0, U.jsxs)("div", {
		className: D("overflow-x-auto", !t.presentation && "rounded-md border border-input"),
		children: [/* @__PURE__ */ (0, U.jsxs)("table", {
			className: "w-full text-sm",
			children: [/* @__PURE__ */ (0, U.jsx)("thead", { children: /* @__PURE__ */ (0, U.jsxs)("tr", {
				className: D("border-b bg-muted/40 text-left", t.presentation ? "border-border" : "border-input"),
				children: [u.map(([e, n]) => /* @__PURE__ */ (0, U.jsx)("th", {
					className: "px-2 py-1 text-xs font-medium text-muted-foreground [overflow-wrap:anywhere]",
					children: v(e, n, t.presentation ? n.title || e : /* @__PURE__ */ (0, U.jsx)(os, {
						name: e,
						schema: n
					}))
				}, e)), m && /* @__PURE__ */ (0, U.jsx)("th", { className: "w-10 px-2 py-1" })]
			}) }), /* @__PURE__ */ (0, U.jsx)("tbody", { children: a.map((e, r) => /* @__PURE__ */ (0, U.jsxs)("tr", {
				className: D("border-b last:border-b-0 align-top", t.presentation ? "border-border" : "border-input"),
				children: [u.map(([i]) => /* @__PURE__ */ (0, U.jsx)("td", {
					className: D("px-2 py-1", !t.presentation && !n && "min-w-40", l && "min-w-20"),
					children: _(e, r, i)
				}, i)), m && /* @__PURE__ */ (0, U.jsx)("td", {
					className: "px-2 py-1",
					children: /* @__PURE__ */ (0, U.jsx)("button", {
						type: "button",
						"aria-label": `Remove item ${r + 1}`,
						className: D("inline-flex aspect-square items-center justify-center rounded text-muted-foreground hover:bg-accent hover:text-foreground", y[t.size]),
						onClick: () => h(g(a, r)),
						children: /* @__PURE__ */ (0, U.jsx)(d, {
							icon: ne,
							className: "text-sm"
						})
					})
				})]
			}, e.key)) })]
		}), !n && et(e, i.length) && /* @__PURE__ */ (0, U.jsx)("div", {
			className: "p-2",
			children: /* @__PURE__ */ (0, U.jsxs)(O, {
				type: "button",
				variant: "outline",
				className: D("gap-1.5", b[t.size]),
				onClick: () => e.onChange([...i, Me(s)]),
				children: [/* @__PURE__ */ (0, U.jsx)(d, {
					icon: M,
					className: "text-sm"
				}), "Add item"]
			})
		})]
	}), E = Tn(e.itemSpec ?? _n(e.schema, s), i.length);
	return E === void 0 && r == null ? w : /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "flex flex-col gap-2",
		children: [/* @__PURE__ */ (0, U.jsxs)("div", {
			"data-jsf-array-summary": !0,
			className: "flex items-center justify-between gap-2",
			children: [/* @__PURE__ */ (0, U.jsx)("p", {
				className: D("text-muted-foreground", C[t.size]),
				children: E
			}), r != null && /* @__PURE__ */ (0, U.jsx)("div", {
				className: "flex shrink-0 items-center",
				children: r
			})]
		}), w]
	});
}
function os({ name: e, schema: t }) {
	let n = typeof t.title == "string" && t.title ? t.title : e, r = Zn(t);
	return r ? /* @__PURE__ */ (0, U.jsx)(fe, {
		placement: "bottom",
		trigger: /* @__PURE__ */ (0, U.jsx)("button", {
			type: "button",
			"aria-label": `${n} help`,
			className: "cursor-help border-b border-dotted border-current text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
			children: n
		}),
		cardClassName: "max-w-xs whitespace-normal text-left font-normal text-foreground",
		children: r
	}) : n;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-object-array-view.js
var ss = /* @__PURE__ */ e(n(), 1), cs = {
	grid: "Grid",
	stack: "Stack form",
	inline: "Inline form"
}, ls = [
	"grid",
	"stack",
	"inline"
];
function us({ field: e, ctx: t, readOnly: n }) {
	let [r, i] = (0, W.useState)(() => Ir(e, Mr(e, t))), a = Ft(t.instancePath ?? ""), o = t.presentation ? void 0 : /* @__PURE__ */ (0, U.jsx)(ds, {
		label: e.label || e.key,
		view: r,
		onChange: i
	}), s = o && a ? null : o, c = o && a ? (0, ss.createPortal)(o, a) : null, l = s === void 0 ? {} : { toolbar: s };
	if (r === "grid") return /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [c, /* @__PURE__ */ (0, U.jsx)(as, {
		field: e,
		ctx: t,
		readOnly: n,
		...l
	})] });
	let u = {
		...t,
		layout: {
			...t.layout,
			mode: r === "stack" ? "stacked" : "inline"
		}
	};
	return /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [c, /* @__PURE__ */ (0, U.jsx)(rs, {
		field: e,
		ctx: u,
		readOnly: n,
		...l
	})] });
}
function ds({ label: e, view: t, onChange: n }) {
	let r = `View options for ${e}`;
	return /* @__PURE__ */ (0, U.jsx)(ie, {
		icon: te,
		hideChevron: !0,
		variant: "ghost",
		size: "icon",
		align: "right",
		title: r,
		menuLabel: r,
		items: ls.map((e) => ({
			label: e === t ? /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [cs[e], /* @__PURE__ */ (0, U.jsx)("span", {
				className: "sr-only",
				children: " (current view)"
			})] }) : cs[e],
			onSelect: () => n(e),
			...e === t ? { icon: je } : {}
		}))
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-array.js
var fs = [","];
function ps({ field: e, fieldId: t, ctx: n }) {
	let r = n.readOnly || e.readOnly === !0, i = ms(e), a = rr(e.itemSchema), o = e.arrayDisplay === "stacked" || e.arrayDisplay === "list";
	if (e.arrayDisplay === "list") {
		let t = e.itemSchema?.enum !== void 0 && e.itemSchema.enum.every((e) => typeof e == "string");
		if (a !== "string" && !t) throw Error(`${e.key} uses x-array-display list without string items`);
		if (Array.isArray(e.value) && e.value.some((e) => typeof e != "string")) throw Error(`${e.key} compact list received a non-string value`);
	}
	if (e.arrayDisplay === "filter-pills" && i.length > 0) return /* @__PURE__ */ (0, U.jsx)(hs, {
		field: e,
		fieldId: t,
		readOnly: r,
		size: n.size
	});
	if (!o && i.length > 0) return /* @__PURE__ */ (0, U.jsx)(Do, {
		field: e,
		fieldId: t,
		readOnly: r,
		size: n.size,
		options: i
	});
	if (!o && a) return /* @__PURE__ */ (0, U.jsx)(Do, {
		field: e,
		fieldId: t,
		readOnly: r,
		size: n.size,
		options: [],
		itemType: a,
		separators: fs
	});
	if (tt(e.itemSchema)) {
		if (e.arrayDisplay === "cards") return /* @__PURE__ */ (0, U.jsx)($o, {
			field: e,
			ctx: n,
			readOnly: r
		});
		if (e.arrayDisplay !== "stacked") return /* @__PURE__ */ (0, U.jsx)(us, {
			field: e,
			ctx: n,
			readOnly: r
		});
	}
	let s = Array.isArray(e.value) ? e.value : [], c = e.itemSchema ?? { type: "string" }, l = {
		...n,
		readOnly: r,
		depth: n.depth + 1
	};
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		id: t,
		role: "group",
		"aria-label": e.label,
		className: D("flex flex-col", !n.presentation && "rounded-md border border-input p-2", _[n.size]),
		children: [s.map((t, i) => /* @__PURE__ */ (0, U.jsxs)("div", {
			className: "flex flex-wrap items-start gap-2",
			children: [/* @__PURE__ */ (0, U.jsx)(Qt, {
				layout: n.layout,
				size: n.size,
				columns: 1,
				className: "min-w-0 flex-1 basis-64",
				children: n.render.renderFieldRow({
					key: `${e.key}[${i}]`,
					prop: c,
					required: !1,
					value: t,
					onChange: (t) => e.onChange(x(s, i, t)),
					instancePath: X(n.instancePath, i)
				}, l, { labelOverride: `Item ${i + 1}` })
			}), !r && /* @__PURE__ */ (0, U.jsx)(ee, {
				label: `item ${i + 1}`,
				index: i,
				count: s.length,
				size: n.size,
				reveal: !1,
				onMove: (t) => e.onChange(h(s, i, t)),
				...Ke(e, s.length) ? { onRemove: () => e.onChange(g(s, i)) } : {}
			})]
		}, i)), !r && et(e, s.length) && /* @__PURE__ */ (0, U.jsxs)(O, {
			type: "button",
			variant: "outline",
			className: D("self-start gap-1.5", b[n.size]),
			onClick: () => e.onChange([...s, Me(c)]),
			children: [/* @__PURE__ */ (0, U.jsx)(d, {
				icon: M,
				className: "text-sm"
			}), "Add item"]
		})]
	});
}
function ms(e) {
	let t = e.options ?? (Array.isArray(e.itemSchema?.enum) ? e.itemSchema.enum.map((e) => ({
		value: String(e),
		label: String(e)
	})) : []), n = /* @__PURE__ */ new Set();
	return t.filter((e) => !n.has(e.value) && (n.add(e.value), !0));
}
function hs({ field: e, fieldId: t, readOnly: n, size: r }) {
	let i = ms(e), a = new Set(i.map((e) => e.value)), o = Re(e.value).filter((e) => a.has(e)), s = o.length === 0, c = new Set(s ? i.map((e) => e.value) : o);
	function l(t) {
		let n = i.map((e) => e.value).filter((e) => t.has(e));
		e.onChange(n.length === i.length ? [] : n);
	}
	function u(e) {
		if (n) return;
		let t = new Set(c);
		t.has(e) ? t.delete(e) : t.add(e), l(t);
	}
	return /* @__PURE__ */ (0, U.jsx)("div", {
		id: t,
		"data-jsf-input": !0,
		role: "group",
		"aria-label": e.label,
		className: D("flex flex-wrap items-center gap-1.5 rounded-md border border-input bg-transparent px-2 py-1 shadow-sm", S[r]),
		children: i.map((e) => /* @__PURE__ */ (0, U.jsx)(pe, {
			label: e.label,
			mode: c.has(e.value) ? "active" : "neutral",
			title: s ? `${e.label} enabled by default` : e.label,
			...n ? {} : { onClick: () => u(e.value) },
			className: "max-w-full"
		}, e.value))
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-exclusive-keys.js
function gs(e) {
	let t = e.oneOf;
	if (!t || t.length < 2) return;
	let n = t.map((e) => {
		let t = e.required;
		return Object.keys(e).length === 1 && Array.isArray(t) && t.length === 1 ? t[0] : void 0;
	});
	if (!n.some((t) => t === void 0 || !e.properties?.[t])) return n;
}
function _s({ value: e, keys: t, next: n }) {
	let r = t.find((t) => e[t] !== void 0), i = Object.fromEntries(Object.entries(e).filter(([e]) => !t.includes(e)));
	return r === void 0 ? i : {
		...i,
		[n]: e[r]
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-properties-size.js
var vs = {
	xs: "xs",
	sm: "xs",
	md: "sm",
	lg: "sm",
	xl: "md"
}, ys = {
	xs: "px-1.5 py-0",
	sm: "px-2 py-0.5",
	md: "px-2 py-1",
	lg: "px-2.5 py-1.5",
	xl: "px-3 py-2"
}, bs = (0, W.createContext)(null);
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-property-draft.js
function xs(e, t) {
	if (Object.is(e, t)) return !0;
	if (Array.isArray(e) || Array.isArray(t)) return Array.isArray(e) && Array.isArray(t) && e.length === t.length && e.every((e, n) => xs(e, t[n]));
	if (e === null || t === null || typeof e != "object" || typeof t != "object") return !1;
	let n = e, r = t;
	return Object.keys(n).length === Object.keys(r).length && Object.keys(n).every((e) => Object.prototype.hasOwnProperty.call(r, e) && xs(n[e], r[e]));
}
function Ss(e, t) {
	return t.slice(1).split("/").reduce((e, t) => {
		if (typeof e == "object" && e) return e[t.replace(/~1/g, "/").replace(/~0/g, "~")];
	}, e);
}
function Cs({ root: e, path: t, value: n }) {
	let r = t.slice(1).split("/").map((e) => e.replace(/~1/g, "/").replace(/~0/g, "~"));
	function i(e, a) {
		let o = r[a];
		if (o === void 0) return n;
		if (Array.isArray(e)) return e.map((e, t) => String(t) === o ? i(e, a + 1) : e);
		if (e != null && typeof e != "object") throw Error(`Cannot edit property at ${t}: expected an object`);
		let s = e;
		return {
			...s,
			[o]: i(s?.[o], a + 1)
		};
	}
	return i(e, 0);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-properties.js
function ws({ field: e, fieldId: t, ctx: n, renderEditor: r, renderPreview: i, actionsPlacement: a = "inline" }) {
	let o = (0, W.useContext)(bs), [s, c] = (0, W.useState)(!1), [l, u] = (0, W.useState)(e.value), [d, p] = (0, W.useState)(), m = (0, W.useRef)(null), h = (0, W.useRef)(null), g = (0, W.useRef)(!1), _ = (0, W.useRef)(!1), v = n.readOnly || e.readOnly, b = d ? !xs(d, n.rootValue) : !xs(l, e.value), x = !s && b && !v && !n.autoSave, S = (0, W.useRef)({
		draft: l,
		rootDraft: d,
		dirty: b
	});
	S.current = {
		draft: l,
		rootDraft: d,
		dirty: b
	}, (0, W.useEffect)(() => {
		!s && g.current && (h.current?.focus(), g.current = !1);
		let e = m.current;
		if (!s || !e) return;
		let t, n = () => {
			t = e.querySelector("[contenteditable=\"true\"]") ?? e.querySelector("input:not(:disabled):not([type=hidden]), textarea:not(:disabled), select:not(:disabled), [role=combobox]") ?? e.querySelector("button:not(:disabled)"), t?.focus();
		};
		n();
		let r = new MutationObserver(() => {
			t && !t.isConnected && document.activeElement === document.body && n();
		});
		return r.observe(e, {
			childList: !0,
			subtree: !0
		}), () => r.disconnect();
	}, [s]);
	let C = ({ restoreFocus: t }) => {
		u(e.value), p(void 0), g.current = t, c(!1);
	}, w = () => {
		g.current = !1, c(!1);
	}, T = ({ restoreFocus: t }) => {
		let { draft: r, rootDraft: i } = S.current;
		i ? n.onRootChange?.(i) : e.onChange(r), g.current = t, c(!1);
	}, E = () => {
		x || (u(e.value), p(void 0)), c(!0);
	}, O = () => {
		let e = m.current, t = e?.closest("[data-json-schema-form]");
		if (!e || !t) throw Error("Property editor must belong to a JsonSchemaForm");
		let n = () => Array.from(t.querySelectorAll("[data-property-editor]")).filter((e) => e.closest("[data-json-schema-form]") === t), r = n().indexOf(e) + 1, i = n()[r]?.dataset.propertyEditor;
		(0, ss.flushSync)(() => T({ restoreFocus: !0 }));
		let a = n(), o = a.find((e) => e.dataset.propertyEditor === i) ?? a[r];
		o?.getAttribute("role") === "button" ? o.focus() : o?.querySelector("input:not(:disabled):not([type=hidden]), textarea:not(:disabled), select:not(:disabled), [contenteditable=\"true\"], [role=combobox]")?.focus();
	}, k = (e) => {
		e.defaultPrevented || e.nativeEvent.isComposing || e.keyCode === 229 || (e.key === "Escape" ? (e.preventDefault(), e.stopPropagation(), C({ restoreFocus: !0 })) : e.key !== "Enter" || e.shiftKey || e.altKey || e.ctrlKey || e.metaKey || e.target instanceof Element && e.target.closest("button, [role=button], a") || (e.preventDefault(), e.stopPropagation(), O()));
	}, ee = b && !v && !n.autoSave ? /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [/* @__PURE__ */ (0, U.jsx)(oe, {
		icon: je,
		label: `Save ${e.label}`,
		className: D("w-6 text-[var(--clicky-success)] hover:text-[var(--clicky-success-700)]", y[n.size]),
		onClick: () => T({ restoreFocus: !0 })
	}), /* @__PURE__ */ (0, U.jsx)(oe, {
		icon: f,
		label: `Cancel editing ${e.label}`,
		className: D("w-6 text-destructive hover:text-destructive", y[n.size]),
		onClick: () => C({ restoreFocus: !0 })
	})] }) : null, A = a === "row" ? o && (0, ss.createPortal)(ee, o) : ee;
	if (s) return /* @__PURE__ */ (0, U.jsxs)("div", {
		ref: m,
		"data-property-editor": v ? void 0 : t,
		className: "flex min-w-0 items-start gap-1",
		onFocusCapture: () => {
			_.current = !0;
		},
		onBlurCapture: () => {
			_.current = !1, setTimeout(() => {
				!_.current && m.current?.isConnected && (n.autoSave && S.current.dirty ? T({ restoreFocus: !1 }) : w());
			}, 0);
		},
		onKeyDown: k,
		onKeyDownCapture: (e) => {
			e.key === "Enter" && e.target instanceof Element && e.target.closest("[contenteditable=\"true\"]") && k(e);
		},
		children: [/* @__PURE__ */ (0, U.jsx)("div", {
			className: "min-w-0 flex-1",
			children: r({
				...e,
				value: l,
				onChange: (e) => {
					u(e), d && p(Cs({
						root: d,
						path: n.instancePath,
						value: e
					}));
				}
			}, {
				...n,
				...n.rootValue ? { rootValue: d ?? Cs({
					root: n.rootValue,
					path: n.instancePath,
					value: l
				}) } : {},
				...n.onRootChange ? { onRootChange: (e) => {
					p(e), u(Ss(e, n.instancePath));
				} } : {}
			})
		}), A]
	});
	let te = /* @__PURE__ */ (0, U.jsx)("div", {
		ref: h,
		id: t,
		"data-property-editor": v ? void 0 : t,
		role: v ? void 0 : "button",
		tabIndex: v ? void 0 : 0,
		"aria-label": v ? e.label : `Edit ${e.label}`,
		onFocus: (e) => {
			e.target === e.currentTarget && !v && !g.current && E();
		},
		...V(e, t),
		className: D("block w-full min-w-0 rounded text-left", !v && "cursor-pointer hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"),
		onClickCapture: (e) => {
			e.preventDefault(), e.stopPropagation(), v || E();
		},
		onKeyDownCapture: (e) => {
			(e.key === "Enter" || e.key === " ") && (e.preventDefault(), e.stopPropagation(), v || E());
		},
		onChangeCapture: (e) => {
			e.stopPropagation(), v || E();
		},
		children: /* @__PURE__ */ (0, U.jsx)("div", {
			className: "pointer-events-none [&_*]:pointer-events-none",
			children: i(x ? {
				...e,
				value: l
			} : e)
		})
	});
	return x ? /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "flex min-w-0 items-start gap-1",
		children: [/* @__PURE__ */ (0, U.jsx)("div", {
			className: "min-w-0 flex-1",
			children: te
		}), A]
	}) : te;
}
function Ts({ field: e, fieldId: t, label: n, value: r, messages: i, ctx: a }) {
	let [o, s] = (0, W.useState)(null), c = e.kind === "object" || e.kind === "string-map";
	return /* @__PURE__ */ (0, U.jsx)(bs.Provider, {
		value: o,
		children: /* @__PURE__ */ (0, U.jsx)(P, {
			showDensityMenu: !1,
			density: "comfortable",
			className: "rounded-none border-0 border-b",
			rowClassName: D("items-center", ys[a.size]),
			gridTemplateColumns: `minmax(0, ${a.layout.labelMaxWidth ?? "12rem"}) minmax(0, ${a.layout.valueMaxWidth ?? "1fr"})`,
			items: [{
				key: e.key,
				value: r,
				...e.helper && (e.helpDisplay ?? a.layout.help) !== "hover" ? { subtitle: e.helper } : {},
				...c ? {
					expandable: !0,
					expanded: !0,
					renderChildren: () => r
				} : {}
			}],
			renderLabel: () => n,
			renderValue: () => /* @__PURE__ */ (0, U.jsxs)("div", {
				className: "flex min-w-0 items-start gap-1",
				children: [/* @__PURE__ */ (0, U.jsxs)("div", {
					className: "min-w-0 flex-1",
					children: [!c && r, /* @__PURE__ */ (0, U.jsx)(on, {
						id: Je(t),
						errors: i
					})]
				}), /* @__PURE__ */ (0, U.jsx)("span", {
					ref: s,
					"data-property-row-actions": !0,
					className: "ml-auto inline-flex shrink-0 gap-1 empty:hidden"
				})]
			})
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-object.js
function Es({ field: e, ctx: t }) {
	let n = T(e.value) ? e.value : {}, r = {
		type: "object",
		properties: e.objectProperties ?? {},
		...e.objectRequired ? { required: e.objectRequired } : {},
		...Array.isArray(e.schema.allOf) ? { allOf: e.schema.allOf } : {},
		...e.schema.oneOf && gs({
			type: "object",
			properties: e.objectProperties ?? {},
			oneOf: e.schema.oneOf
		}) ? { oneOf: e.schema.oneOf } : {},
		...e.schema["x-on-load"] === void 0 ? {} : { "x-on-load": e.schema["x-on-load"] },
		...Array.isArray(e.schema["x-order"]) ? { "x-order": e.schema["x-order"] } : {},
		...typeof e.schema["x-columns"] == "number" || e.schema["x-columns"] === "auto" ? { "x-columns": e.schema["x-columns"] } : {},
		...typeof e.schema["x-column-min-width"] == "string" ? { "x-column-min-width": e.schema["x-column-min-width"] } : {},
		...typeof e.schema["x-columns-max-width"] == "string" ? { "x-columns-max-width": e.schema["x-columns-max-width"] } : {},
		...typeof e.schema["x-classes"] == "string" ? { "x-classes": e.schema["x-classes"] } : {},
		...e.schema["x-object-display"] === "row" ? { "x-object-display": "row" } : {}
	}, i = {
		...t,
		readOnly: t.readOnly || e.readOnly === !0,
		depth: t.depth + 1
	}, a = (t) => e.onChange(t);
	return r["x-object-display"] === "row" && t.layout.mode !== "properties" ? /* @__PURE__ */ (0, U.jsx)("div", {
		"data-jsf-object-row": "",
		className: D("flex w-full min-w-0 flex-nowrap items-start", _[t.size], r["x-classes"]),
		children: t.render.renderObjectFields(r, n, a, i)
	}) : /* @__PURE__ */ (0, U.jsx)(Qt, {
		layout: t.layout,
		size: t.size,
		columns: Ne(r["x-columns"]),
		columnMinWidth: Qe(r["x-column-min-width"], Ze),
		...typeof r["x-columns-max-width"] == "string" ? { columnsMaxWidth: r["x-columns-max-width"] } : {},
		...typeof r["x-classes"] == "string" ? { className: r["x-classes"] } : {},
		children: t.render.renderObjectFields(r, n, a, i)
	});
}
function Ds({ field: e, ctx: t }) {
	if (t.layout.mode !== "properties" && e.valueSchema?.type === "string" && !e.valuePatternSchemas?.length) {
		let n = {
			...t.layout,
			mode: "properties"
		};
		return /* @__PURE__ */ (0, U.jsx)(Qt, {
			layout: n,
			size: t.size,
			children: /* @__PURE__ */ (0, U.jsx)(Os, {
				field: e,
				ctx: {
					...t,
					layout: n
				}
			})
		});
	}
	return /* @__PURE__ */ (0, U.jsx)(Os, {
		field: e,
		ctx: t
	});
}
function Os({ field: e, ctx: t }) {
	let n = t.readOnly || e.readOnly === !0, r = T(e.value) ? e.value : {}, i = e.knownProperties ?? {}, a = Object.keys(i), o = Object.keys(r).filter((e) => !(e in i)), s = {
		...t,
		readOnly: n,
		depth: t.depth + 1
	}, c = t.layout.mode === "properties", l = e.schema.propertyNames, u = typeof l?.title == "string" && l.title ? l.title : void 0;
	function f(t) {
		for (let { pattern: n, schema: r } of e.valuePatternSchemas ?? []) {
			let e;
			try {
				e = new RegExp(n);
			} catch {
				e = void 0;
			}
			if (e?.test(t)) return r;
		}
		return e.valueSchema ?? { type: "string" };
	}
	function p(e) {
		return f(e)["x-layout"] === "stack";
	}
	function m(t, n) {
		e.onChange({
			...r,
			[t]: n
		});
	}
	function h(t, n) {
		if (n === t) return;
		let i = {};
		for (let [e, a] of Object.entries(r)) i[e === t ? n : e] = a;
		e.onChange(i);
	}
	function g(t) {
		let n = { ...r };
		delete n[t], e.onChange(n);
	}
	function v() {
		"" in r || e.onChange({
			...r,
			"": ""
		});
	}
	function x(e, n) {
		return t.render.renderFieldNodes({
			key: e,
			prop: n,
			required: !1,
			value: r[e],
			onChange: (t) => m(e, t),
			instancePath: X(t.instancePath, e)
		}, s)?.value ?? null;
	}
	function S(e) {
		return x(e, f(e));
	}
	function C({ key: r, value: i, onChange: s }) {
		let l = c ? vs[t.size] : t.size;
		return e.keyOptions ? /* @__PURE__ */ (0, U.jsx)(F, {
			options: rt(e.keyOptions, [...a, ...o], r),
			value: i,
			disabled: n,
			size: l,
			allowCustomValue: !1,
			onChange: s,
			placeholder: "Select…"
		}) : /* @__PURE__ */ (0, U.jsx)("input", {
			type: "text",
			"aria-label": "Field name",
			className: D(it(l), "font-mono"),
			value: i,
			disabled: n,
			onChange: (e) => s(e.target.value)
		});
	}
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: D(c ? "col-span-full grid grid-cols-subgrid" : "flex flex-col", !c && !t.presentation && "rounded-md border border-input p-2", !c && _[s.size]),
		children: [
			a.map((n) => /* @__PURE__ */ (0, U.jsx)("div", {
				className: "contents",
				children: t.render.renderFieldRow({
					key: n,
					prop: i[n],
					required: Array.isArray(e.schema.required) && e.schema.required.includes(n),
					value: r[n],
					onChange: (e) => m(n, e),
					instancePath: X(t.instancePath, n)
				}, s)
			}, `known-${n}`)),
			o.map((i) => {
				let a = t.presentation ? /* @__PURE__ */ (0, U.jsx)("span", {
					className: D("flex min-w-0 items-center break-words text-xs", y[s.size], e.keyOptions ? "text-foreground" : "font-mono text-muted-foreground"),
					children: e.keyOptions?.find((e) => e.value === i)?.label ?? i
				}) : C({
					key: i,
					value: i,
					onChange: (e) => h(i, e)
				}), o = n ? null : /* @__PURE__ */ (0, U.jsx)("button", {
					type: "button",
					"aria-label": `Remove ${i}`,
					className: D("inline-flex aspect-square shrink-0 items-center justify-center rounded text-muted-foreground hover:bg-accent hover:text-foreground", y[s.size]),
					onClick: () => g(i),
					children: /* @__PURE__ */ (0, U.jsx)(d, {
						icon: ne,
						className: "text-sm"
					})
				});
				if (c) {
					let n = X(t.instancePath, i), a = e.keyOptions?.find((e) => e.value === i)?.label ?? (i || "New field");
					return /* @__PURE__ */ (0, U.jsx)("div", {
						className: "contents",
						children: t.render.renderFieldRow({
							key: i,
							prop: {
								...f(i),
								title: a
							},
							required: !1,
							value: r[i],
							onChange: (e) => m(i, e),
							instancePath: n
						}, {
							...s,
							post: [...s.post, (e, r, c) => c?.instancePath === n ? {
								...r,
								label: /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [/* @__PURE__ */ (0, U.jsx)("span", {
									className: "sr-only",
									children: r.label
								}), /* @__PURE__ */ (0, U.jsx)(ws, {
									actionsPlacement: "row",
									field: {
										...e,
										kind: "string",
										label: `${a} key`,
										value: i,
										onChange: (e) => h(i, String(e))
									},
									fieldId: `${B(n, t.idPrefix)}-key`,
									ctx: {
										...s,
										size: vs[t.size]
									},
									renderPreview: (e) => /* @__PURE__ */ (0, U.jsx)("span", { children: e.value === "" ? "New field" : String(e.value) }),
									renderEditor: (e) => /* @__PURE__ */ (0, U.jsxs)("div", {
										className: "flex min-w-0 items-center gap-1",
										children: [C({
											key: i,
											value: String(e.value),
											onChange: e.onChange
										}), o]
									})
								})] })
							} : r]
						})
					}, `extra-${i}`);
				}
				return p(i) ? /* @__PURE__ */ (0, U.jsxs)("div", {
					className: D("space-y-1.5", !t.presentation && "rounded-md border border-input p-2"),
					children: [
						u && /* @__PURE__ */ (0, U.jsx)("span", {
							className: "block text-xs font-medium text-muted-foreground",
							children: u
						}),
						/* @__PURE__ */ (0, U.jsxs)("div", {
							className: "flex items-center gap-2",
							children: [/* @__PURE__ */ (0, U.jsx)("div", {
								className: "min-w-0 flex-1",
								children: a
							}), o]
						}),
						/* @__PURE__ */ (0, U.jsx)("div", {
							className: "min-w-0",
							children: S(i)
						})
					]
				}, `extra-${i}`) : /* @__PURE__ */ (0, U.jsxs)("div", {
					className: D("grid items-center gap-2", t.presentation ? "grid-cols-[minmax(0,10rem)_minmax(0,1fr)]" : "grid-cols-[10rem_1fr_auto]"),
					children: [
						a,
						/* @__PURE__ */ (0, U.jsx)("div", {
							className: "min-w-0",
							children: S(i)
						}),
						o
					]
				}, `extra-${i}`);
			}),
			!n && e.allowExtraKeys !== !1 && /* @__PURE__ */ (0, U.jsxs)(O, {
				type: "button",
				variant: c ? "ghost" : "outline",
				onClick: v,
				className: D("self-start gap-1.5", c && "col-span-full justify-self-start m-1", b[c ? vs[t.size] : s.size]),
				children: [/* @__PURE__ */ (0, U.jsx)(d, {
					icon: M,
					className: "text-sm"
				}), "Add field"]
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-custom-control.js
function ks({ field: e, fieldId: t, readOnly: n, ctx: r }) {
	let i = e.format === void 0 ? void 0 : r.extensions.formats.get(e.format);
	if (!i) throw Error(`field "${e.key}" resolved to a custom control but no form extension registers format "${e.format}"`);
	let a = i.render;
	return /* @__PURE__ */ (0, U.jsx)(a, {
		field: e,
		value: e.value,
		onChange: e.onChange,
		fieldId: t,
		readOnly: n,
		ctx: {
			fieldId: t,
			instancePath: r.instancePath,
			...r.rootValue ? { rootValue: r.rootValue } : {},
			...r.onRootChange ? { onRootChange: r.onRootChange } : {}
		}
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-hoist.js
function As(e) {
	return e["x-clicky-hoist"] === !0;
}
function js(e) {
	let { properties: t, value: n, onChange: r, schema: i, listenerOptions: a, instancePath: o } = e, s = /* @__PURE__ */ new Map(), c = /* @__PURE__ */ new Set();
	for (let [e, l] of Object.entries(t)) {
		if (!q(l)) continue;
		let t = n[e];
		if (t !== void 0 && !T(t)) throw Error(`cannot hoist fields out of ${e}: its value is not an object`);
		let u = t ?? {}, d = l, f = vr(d, u, a), p = Object.entries(f.properties), m = p.filter(([, e]) => As(e));
		if (m.length !== 0) {
			m.length === p.length && c.add(e);
			for (let [t, c] of m) s.set(`${e}.${t}`, {
				key: t,
				prop: c,
				required: f.required.includes(t),
				value: u[t],
				instancePath: X(X(o, e), t),
				onChange: (o) => {
					let s = Cr(d, {
						...a,
						value: u,
						key: t,
						next: o
					});
					r(Cr(i, {
						...a,
						value: n,
						key: e,
						next: s
					}));
				}
			});
		}
	}
	return {
		rows: s,
		emptied: c
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/overlay/ConfirmDialog.js
function Ms({ open: e, title: t, message: n, warning: r, confirmLabel: i = "Confirm", cancelLabel: a = "Cancel", variant: o = "default", onConfirm: s, onCancel: c, pending: l = !1, error: u }) {
	return /* @__PURE__ */ (0, U.jsx)(Oe, {
		open: e,
		onClose: c,
		title: t,
		size: "sm",
		expandable: !1,
		error: u,
		footer: /* @__PURE__ */ (0, U.jsxs)("div", {
			className: "flex justify-end gap-density-2",
			children: [/* @__PURE__ */ (0, U.jsx)(O, {
				type: "button",
				variant: "ghost",
				size: "sm",
				onClick: c,
				children: a
			}), /* @__PURE__ */ (0, U.jsx)(O, {
				type: "button",
				variant: o,
				size: "sm",
				loading: l,
				onClick: s,
				children: i
			})]
		}),
		children: /* @__PURE__ */ (0, U.jsxs)("div", {
			className: "space-y-density-3",
			children: [r ? /* @__PURE__ */ (0, U.jsx)($e, {
				variant: "warning",
				className: "my-0",
				children: r
			}) : null, n ? /* @__PURE__ */ (0, U.jsx)("p", {
				className: "text-sm text-muted-foreground",
				children: n
			}) : null]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/delimited.js
var Ns = {
	csv: ",",
	tsv: "	"
};
function Ps(e, t = ",") {
	let n = [], r = [], i = "", a = !1;
	for (let o = 0; o < e.length; o++) {
		let s = e[o];
		a ? s === "\"" && e[o + 1] === "\"" ? (i += "\"", o++) : s === "\"" ? a = !1 : i += s : s === "\"" && i === "" ? a = !0 : s === t ? (r.push(i), i = "") : s === "\n" || s === "\r" ? (s === "\r" && e[o + 1] === "\n" && o++, r.push(i), n.push(r), r = [], i = "") : i += s;
	}
	if (a) throw Error("CSV: unterminated quoted field");
	return (i !== "" || r.length > 0) && (r.push(i), n.push(r)), n;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/markdown-source-blocks.js
var Fs = "data-source-start", Is = "data-source-end";
function Ls() {
	return (e) => {
		for (let t of e.children ?? []) t.type === "element" && t.position && (t.properties = {
			...t.properties,
			dataSourceStart: t.position.start.line,
			dataSourceEnd: t.position.end.line
		});
	};
}
function Rs(e) {
	let t = e[Fs], n = e[Is];
	return {
		...typeof t == "string" || typeof t == "number" ? { [Fs]: t } : {},
		...typeof n == "string" || typeof n == "number" ? { [Is]: n } : {}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/markdown-urls.js
function zs(e) {
	return () => (t) => {
		let n = (t) => {
			let r = t.tagName === "a" ? "href" : t.tagName === "img" ? "src" : null;
			r && t.properties && typeof t.properties[r] == "string" && (t.properties[r] = e(t.properties[r], r === "href" ? "link" : "image"));
			for (let e of t.children ?? []) n(e);
		};
		n(t);
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/Markdown.js
var Bs = {
	h1: "mt-4 mb-2 text-lg font-semibold",
	h2: "mt-3 mb-1.5 text-base font-semibold",
	h3: "mt-3 mb-1 text-sm font-semibold",
	h4: "mt-2 mb-1 text-sm font-semibold",
	h5: "mt-2 mb-1 text-sm font-medium",
	h6: "mt-2 mb-1 text-sm font-medium"
};
function Vs({ as: e, className: t, children: n, node: r, ...i }) {
	return /* @__PURE__ */ (0, U.jsx)(e, {
		className: D(Bs[e], t),
		"data-streamdown": `heading-${e.slice(1)}`,
		...i,
		children: n
	});
}
var Hs = null;
function Us() {
	return Hs ||= import("./dist-0I_YyV46.js").then((e) => ({
		Streamdown: e.Streamdown,
		defaultRehypePlugins: e.defaultRehypePlugins
	})).catch((e) => (console.warn("clicky-ui: streamdown not available; rendering markdown as plain text", e), null)), Hs;
}
function Ws(e) {
	return typeof e == "string" ? e : typeof e == "number" ? String(e) : Array.isArray(e) ? e.map(Ws).join("") : (0, W.isValidElement)(e) ? Ws(e.props.children) : "";
}
function Gs({ className: e, children: t, ...n }) {
	if (!("data-block" in n)) return /* @__PURE__ */ (0, U.jsx)("code", {
		className: D("rounded bg-muted px-1.5 py-0.5 font-mono text-sm", e),
		children: t
	});
	let r = /language-([\w-]+)/.exec(e ?? "")?.[1], i = Ws(t).replace(/\n$/, ""), a = r ? Ns[r.toLowerCase()] : void 0, o = a ? /* @__PURE__ */ (0, U.jsx)(Ks, {
		source: i,
		delimiter: a
	}) : /* @__PURE__ */ (0, U.jsx)(he, {
		source: i,
		language: r,
		className: "not-prose my-4",
		copyable: !0,
		downloadable: !0,
		themeToggle: !0
	}), s = Rs(n);
	return Object.keys(s).length > 0 ? /* @__PURE__ */ (0, U.jsx)("div", {
		...s,
		children: o
	}) : o;
}
function Ks({ source: e, delimiter: t }) {
	let [n = [], ...r] = Ps(e, t), i = Array.from({ length: Math.max(n.length, ...r.map((e) => e.length)) }, (e, t) => t);
	return /* @__PURE__ */ (0, U.jsxs)(Xs, { children: [/* @__PURE__ */ (0, U.jsx)(Zs, { children: /* @__PURE__ */ (0, U.jsx)("tr", { children: i.map((e) => /* @__PURE__ */ (0, U.jsx)($s, { children: n[e] ?? "" }, e)) }) }), /* @__PURE__ */ (0, U.jsx)(Qs, { children: r.map((e, t) => /* @__PURE__ */ (0, U.jsx)("tr", { children: i.map((t) => /* @__PURE__ */ (0, U.jsx)(ec, { children: e[t] ?? "" }, t)) }, t)) })] });
}
function qs({ children: e, ...t }) {
	return (0, W.isValidElement)(e) ? (0, W.cloneElement)(e, {
		"data-block": "true",
		...Rs(t)
	}) : e;
}
function Js({ className: e, children: t, ...n }) {
	let r = e?.includes("contains-task-list");
	return /* @__PURE__ */ (0, U.jsx)("ul", {
		className: D("whitespace-normal", r ? "list-none pl-0" : "list-disc pl-6", e),
		...Rs(n),
		children: t
	});
}
function Ys({ className: e, children: t, ...n }) {
	return /* @__PURE__ */ (0, U.jsx)("ol", {
		className: D("list-decimal whitespace-normal pl-6", e),
		...Rs(n),
		children: t
	});
}
function Xs({ className: e, children: t, ...n }) {
	return /* @__PURE__ */ (0, U.jsx)("div", {
		className: "not-prose my-4 max-w-full overflow-x-auto rounded-md border border-border",
		...Rs(n),
		children: /* @__PURE__ */ (0, U.jsx)("table", {
			className: D("w-max min-w-full table-auto text-left text-sm", e),
			children: t
		})
	});
}
function Zs({ className: e, children: t }) {
	return /* @__PURE__ */ (0, U.jsx)("thead", {
		className: D("border-b border-border bg-muted", e),
		children: t
	});
}
function Qs({ className: e, children: t }) {
	return /* @__PURE__ */ (0, U.jsx)("tbody", {
		className: D("divide-y divide-border", e),
		children: t
	});
}
function $s({ className: e, style: t, children: n }) {
	return /* @__PURE__ */ (0, U.jsx)("th", {
		className: D("whitespace-nowrap px-density-3 py-density-2 font-semibold", e),
		style: t,
		children: n
	});
}
function ec({ className: e, style: t, children: n }) {
	return /* @__PURE__ */ (0, U.jsx)("td", {
		className: D("px-density-3 py-density-2 align-top", e),
		style: t,
		children: n
	});
}
function tc({ src: e, alt: t, title: n, className: r, ...i }) {
	return /* @__PURE__ */ (0, U.jsx)("img", {
		src: e,
		alt: t ?? "",
		title: n,
		className: r,
		loading: "lazy",
		...Rs(i)
	});
}
function nc({ href: e, title: t, className: n, children: r }) {
	let { renderLink: i } = _e(), [a, o] = (0, W.useState)(!1), s = D("wrap-anywhere font-medium text-primary underline", n);
	return e ? e.startsWith("#") ? /* @__PURE__ */ (0, U.jsx)("a", {
		href: e,
		title: t,
		className: s,
		children: r
	}) : e.startsWith("/") && !e.startsWith("//") ? i({
		to: e,
		className: s,
		children: r,
		...t ? { title: t } : {}
	}) : /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [/* @__PURE__ */ (0, U.jsx)("a", {
		href: e,
		title: t,
		target: "_blank",
		rel: "noopener noreferrer",
		className: s,
		onClick: (e) => {
			e.preventDefault(), o(!0);
		},
		children: r
	}), /* @__PURE__ */ (0, U.jsx)(Ms, {
		open: a,
		title: "Open external link?",
		message: /* @__PURE__ */ (0, U.jsx)("code", {
			className: "break-all font-mono text-sm",
			children: e
		}),
		confirmLabel: "Open link",
		onCancel: () => o(!1),
		onConfirm: () => {
			o(!1), window.open(e, "_blank", "noopener,noreferrer");
		}
	})] }) : /* @__PURE__ */ (0, U.jsx)("span", {
		className: n,
		children: r
	});
}
var rc = {
	h1: (e) => /* @__PURE__ */ (0, U.jsx)(Vs, {
		as: "h1",
		...e
	}),
	h2: (e) => /* @__PURE__ */ (0, U.jsx)(Vs, {
		as: "h2",
		...e
	}),
	h3: (e) => /* @__PURE__ */ (0, U.jsx)(Vs, {
		as: "h3",
		...e
	}),
	h4: (e) => /* @__PURE__ */ (0, U.jsx)(Vs, {
		as: "h4",
		...e
	}),
	h5: (e) => /* @__PURE__ */ (0, U.jsx)(Vs, {
		as: "h5",
		...e
	}),
	h6: (e) => /* @__PURE__ */ (0, U.jsx)(Vs, {
		as: "h6",
		...e
	}),
	a: nc,
	img: tc,
	pre: qs,
	code: Gs,
	ul: Js,
	ol: Ys,
	table: Xs,
	thead: Zs,
	tbody: Qs,
	th: $s,
	td: ec
};
function ic({ badge: e, children: t, className: n, emphasis: r, icon: i, label: a, source: o, title: s, variant: c }) {
	return /* @__PURE__ */ (0, U.jsx)($e, {
		badge: e,
		className: n,
		emphasis: r,
		icon: i,
		label: a,
		source: o,
		title: s,
		variant: c,
		children: t
	});
}
var ac = {
	...rc,
	calloutbox: ic
}, oc = { calloutbox: [
	"variant",
	"label",
	"badge",
	"source",
	"icon",
	"emphasis",
	"title"
] };
function sc({ text: e, className: t, callouts: n = !1, sourceBlocks: r = !1, resolveUrl: i }) {
	if (r && n) throw Error("Markdown: sourceBlocks and callouts cannot be combined; callouts replaces the sanitiser schema that sourceBlocks keeps");
	if (i && n) throw Error("Markdown: resolveUrl and callouts cannot be combined because callouts owns the sanitizer chain");
	let [a, o] = (0, W.useState)(null);
	(0, W.useEffect)(() => {
		let e = !1;
		return Us().then((t) => {
			e || o(t);
		}), () => {
			e = !0;
		};
	}, []);
	let s = (0, W.useMemo)(() => {
		if (!a) return;
		let { raw: e, sanitize: t, harden: n } = a.defaultRehypePlugins;
		if (!e || !t || !n) throw Error("Streamdown must provide its raw, sanitize and harden plugins");
		return [
			e,
			t,
			...i ? [zs(i)] : [],
			n,
			...r ? [Ls] : []
		];
	}, [
		a,
		r,
		i
	]);
	if (!a) return /* @__PURE__ */ (0, U.jsx)("pre", {
		className: D("whitespace-pre-wrap text-sm", t),
		children: e
	});
	let { Streamdown: c } = a;
	return /* @__PURE__ */ (0, U.jsx)("div", {
		className: D("prose prose-sm max-w-none dark:prose-invert", t),
		children: r ? /* @__PURE__ */ (0, U.jsx)(c, {
			mode: "static",
			components: rc,
			rehypePlugins: s,
			children: e
		}) : /* @__PURE__ */ (0, U.jsx)(c, {
			parseIncompleteMarkdown: !0,
			components: n ? ac : rc,
			...i ? { rehypePlugins: s } : {},
			allowedTags: n ? oc : void 0,
			children: e
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-property-selection.js
function cc({ field: e, ctx: t }) {
	let n = e.lookup, r = Qr(n), i = t.rootValue, [a, o] = (0, W.useState)([]), [s, c] = (0, W.useState)();
	(0, W.useEffect)(() => {
		if (!n || !r) return;
		let t = !1;
		return o([]), c(void 0), r({
			descriptor: n,
			query: "",
			...i ? { rootValue: i } : {}
		}).then((e) => {
			t || o(e);
		}, (n) => {
			t || c(`Unable to load ${e.label}: ${String(n)}`);
		}), () => {
			t = !0;
		};
	}, [
		n,
		r,
		i,
		e.label
	]);
	let u = n && r ? a : e.options ?? [], d = e.kind === "array" || n?.multi === !0, f = Array.isArray(e.value) ? e.value.map(String) : e.value == null || e.value === "" ? [] : [String(e.value)], p = e.arrayDisplay === "filter-pills" && f.length === 0 ? u.map((e) => e.value) : f;
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "flex min-w-0 flex-wrap items-center gap-1",
		children: [
			p.length === 0 && /* @__PURE__ */ (0, U.jsx)("span", {
				className: "text-muted-foreground",
				children: "—"
			}),
			p.map((t, n) => {
				let r = u.find((e) => e.value === t);
				return e.arrayDisplay === "filter-pills" ? /* @__PURE__ */ (0, U.jsx)(pe, {
					label: r?.label ?? t,
					mode: "active"
				}, `${t}-${n}`) : d ? /* @__PURE__ */ (0, U.jsx)(me, {
					value: t,
					...r ? { option: r } : {}
				}, `${t}-${n}`) : /* @__PURE__ */ (0, U.jsxs)("span", {
					className: "inline-flex min-w-0 items-center gap-1.5",
					children: [
						/* @__PURE__ */ (0, U.jsx)(l, {
							icon: r?.icon,
							className: "shrink-0 text-muted-foreground"
						}),
						/* @__PURE__ */ (0, U.jsx)("span", { children: r?.label ?? t }),
						r?.description && /* @__PURE__ */ (0, U.jsx)("span", {
							className: "text-muted-foreground",
							children: r.description
						})
					]
				}, t);
			}),
			s && /* @__PURE__ */ (0, U.jsx)("span", {
				role: "alert",
				className: "text-xs text-destructive",
				children: s
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-property-collection.js
function lc({ field: e, ctx: t }) {
	let n = {
		...t,
		presentation: !0,
		readOnly: !0,
		layout: {
			...t.layout,
			mode: "stacked"
		}
	};
	return e.kind === "array" ? /* @__PURE__ */ (0, U.jsx)(ps, {
		field: e,
		fieldId: B(t.instancePath, t.idPrefix),
		ctx: n
	}) : e.kind === "object" ? /* @__PURE__ */ (0, U.jsx)(Es, {
		field: e,
		ctx: n
	}) : /* @__PURE__ */ (0, U.jsx)(Ds, {
		field: e,
		ctx: n
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-property-preview.js
function uc({ field: e, fieldId: t, ctx: n }) {
	if (e.kind === "markdown") return /* @__PURE__ */ (0, U.jsx)(sc, {
		text: z(e.value),
		className: D("break-words [&_p]:my-1 [&_h2]:my-2", C[n.size])
	});
	if (e.kind === "string" || e.kind === "date" || e.kind === "number" || e.kind === "boolean") return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "flex min-w-0 items-center gap-1.5",
		children: [
			e.prefix,
			!n.presentation && e.kind === "boolean" && typeof e.value == "boolean" ? /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [/* @__PURE__ */ (0, U.jsx)("label", {
				htmlFor: t,
				className: "sr-only",
				children: e.label
			}), /* @__PURE__ */ (0, U.jsx)(Ro, {
				field: e,
				fieldId: t,
				size: n.size,
				readOnly: !0
			})] }) : /* @__PURE__ */ (0, U.jsx)(Mo, {
				field: e,
				fieldId: t,
				size: n.size
			}),
			e.suffix ?? (e.unit ? /* @__PURE__ */ (0, U.jsx)("span", {
				className: "text-muted-foreground",
				children: e.unit
			}) : null)
		]
	});
	let r = e.kind === "enum" || e.kind === "lookup" || e.kind === "array" && e.arrayDisplay !== "stacked" && e.arrayDisplay !== "list" && (!!rr(e.itemSchema) || !!e.options?.length);
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		id: t,
		"data-jsf-readonly": !0,
		className: D("flex min-w-0 items-center gap-1.5", S[n.size], C[n.size]),
		children: [
			e.prefix,
			/* @__PURE__ */ (0, U.jsx)("div", {
				className: "min-w-0 flex-1",
				children: r ? /* @__PURE__ */ (0, U.jsx)(cc, {
					field: e,
					ctx: n
				}) : e.kind === "textarea" ? /* @__PURE__ */ (0, U.jsx)("span", {
					className: "whitespace-pre-wrap break-words",
					children: z(e.value) || "—"
				}) : /* @__PURE__ */ (0, U.jsx)(lc, {
					field: e,
					ctx: n
				})
			}),
			e.suffix
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-union.js
var dc = 6;
function fc({ field: e, fieldId: t, ctx: n }) {
	let r = Ln(Fn(e.schema));
	return r ? /* @__PURE__ */ (0, U.jsx)(pc, {
		field: e,
		list: r,
		ctx: n
	}) : /* @__PURE__ */ (0, U.jsx)(mc, {
		field: e,
		fieldId: t,
		ctx: n
	});
}
function pc({ field: e, list: t, ctx: n }) {
	let { oneOf: r, anyOf: i, ...a } = e.schema, o = {
		...a,
		...t,
		title: e.label
	}, s = n.render.renderFieldNodes({
		key: e.key,
		prop: o,
		required: e.required,
		value: Rn(e.value),
		onChange: (t) => e.onChange(zn(t)),
		instancePath: n.instancePath
	}, n);
	return /* @__PURE__ */ (0, U.jsx)(U.Fragment, { children: s?.value });
}
function mc({ field: e, fieldId: t, ctx: n }) {
	let r = (0, W.useRef)(/* @__PURE__ */ new Map()), [i, a] = (0, W.useState)(null), o = Fn(e.schema), s = i === null ? void 0 : o[i], c = s && (Un(s, e.value) || G(s) === "string" && typeof e.value == "string") ? i : o.findIndex((t) => Un(t, e.value)), l = c < 0 ? 0 : c, u = o[l];
	if (!u) throw Error(`Union ${e.key} has no branch`);
	let { oneOf: d, anyOf: f, ...p } = e.schema, m = {
		...p,
		...u,
		title: e.label,
		...e.nullable ? { anyOf: [u, { type: "null" }] } : {}
	}, h = n.render.renderFieldNodes({
		key: e.key,
		prop: m,
		required: e.required,
		value: e.value,
		onChange: e.onChange,
		instancePath: n.instancePath
	}, n), g = o.every((e) => [
		"string",
		"number",
		"integer",
		"boolean"
	].includes(G(e)) && Object.keys(e).every((e) => e === "type")), _ = n.readOnly || e.readOnly, v = o.map((e, t) => {
		let n = Bn(e);
		return {
			value: String(t),
			label: n && o.filter((e) => Bn(e) === n).length === 1 ? n : `${n ?? "Variant"} (${G(e)} ${t + 1})`
		};
	}), y = (t) => {
		let n = Number(t), i = o[n];
		if (!i) throw Error(`Unknown union variant ${n}`);
		c >= 0 && r.current.set(l, e.value), a(n), e.onChange(r.current.has(n) ? r.current.get(n) : Hn(i));
	}, b = v.length <= dc ? /* @__PURE__ */ (0, U.jsx)(Ae, {
		value: String(l),
		wrap: !0,
		"aria-label": `${e.label} format`,
		onChange: y,
		options: v.map((e) => ({
			id: e.value,
			label: e.label,
			..._ ? { disabled: _ } : {}
		}))
	}) : /* @__PURE__ */ (0, U.jsx)(k, {
		id: `${t}-variant`,
		"aria-label": `${e.label} format`,
		value: String(l),
		disabled: _,
		options: v,
		onChange: (e) => y(e.target.value)
	});
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "flex min-w-0 flex-col gap-density-2",
		"data-jsf-union": !0,
		children: [!g && /* @__PURE__ */ (0, U.jsx)("div", {
			className: "min-w-0",
			children: b
		}), G(u) === "null" ? /* @__PURE__ */ (0, U.jsx)("code", { children: "null" }) : h?.value]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-array-add-menu.js
function hc({ owner: e, items: t }) {
	let n = Ft(e), r = t.map((e) => ({
		label: e.label,
		onSelect: e.onSelect
	}));
	return n ? (0, ss.createPortal)(/* @__PURE__ */ (0, U.jsx)(ie, {
		label: /* @__PURE__ */ (0, U.jsx)("span", {
			className: "sr-only",
			children: "Add"
		}),
		icon: M,
		hideChevron: !0,
		variant: "ghost",
		size: "icon",
		align: "right",
		title: "Add",
		menuLabel: "Add",
		items: r
	}), n) : /* @__PURE__ */ (0, U.jsx)("div", {
		"data-jsf-add-menu": "",
		className: "col-span-full",
		style: { gridColumn: "1 / -1" },
		children: /* @__PURE__ */ (0, U.jsx)(ie, {
			label: "Add",
			icon: M,
			variant: "outline",
			size: "sm",
			align: "left",
			menuLabel: "Add",
			items: r
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-exclusive-key-select.js
function gc({ keys: e, value: t, fieldId: n, disabled: r, onChange: i }) {
	let a = e.find((e) => e.key === t)?.label ?? t;
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "w-36 shrink-0",
		children: [/* @__PURE__ */ (0, U.jsx)("label", {
			htmlFor: n,
			className: "sr-only",
			children: a
		}), /* @__PURE__ */ (0, U.jsx)(k, {
			id: `${n}-key`,
			"aria-label": e.map((e) => e.label).join(" / "),
			value: t,
			disabled: r,
			options: e.map((e) => ({
				value: e.key,
				label: e.label
			})),
			onChange: (e) => i(e.target.value),
			className: "h-7 text-xs font-medium"
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-json.js
function _c({ field: e, fieldId: t, readOnly: n }) {
	let r = e.nullable && e.value == null ? "" : JSON.stringify(e.value, null, 2) ?? "", [i, a] = (0, W.useState)({
		source: r,
		text: r
	}), o = i.source === r ? i.text : r, s = i.source === r ? i.error : void 0;
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: "min-w-0",
		children: [/* @__PURE__ */ (0, U.jsx)(xt, {
			as: "textarea",
			id: t,
			"aria-label": e.label,
			value: o,
			readOnly: n,
			inputClassName: "min-h-28 font-mono text-xs",
			clearable: e.nullable === !0,
			clearLabel: `Clear ${e.label} to null`,
			onClear: () => {
				e.onChange(null), a({
					source: "",
					text: ""
				});
			},
			"aria-invalid": !!s,
			onChange: (t) => {
				try {
					let n = JSON.parse(t);
					e.onChange(n), a({
						source: JSON.stringify(n, null, 2) ?? "",
						text: t
					});
				} catch (e) {
					a({
						source: r,
						text: t,
						error: e instanceof Error ? e.message : String(e)
					});
				}
			}
		}), s && /* @__PURE__ */ (0, U.jsx)("p", {
			role: "alert",
			className: "text-xs text-destructive",
			children: s
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-nullable.js
function vc({ field: e, fieldId: t, ctx: n, clearInHeader: r = !1, children: i }) {
	let a = n.readOnly || e.readOnly === !0, o = e.value === null || e.value === void 0, s = i;
	return e.kind === "boolean" ? s = /* @__PURE__ */ (0, U.jsx)(k, {
		clearable: !0,
		clearLabel: `Clear ${e.label} to null`,
		onClear: () => e.onChange(null),
		id: t,
		"aria-label": e.label,
		disabled: a,
		className: b[n.size],
		value: o ? "" : String(e.value),
		options: [
			{
				value: "",
				label: ""
			},
			{
				value: "true",
				label: "Yes"
			},
			{
				value: "false",
				label: "No"
			}
		],
		onChange: (t) => e.onChange(t.target.value === "" ? null : t.target.value === "true")
	}) : o && [
		"object",
		"array",
		"string-map"
	].includes(e.kind) && (s = a ? /* @__PURE__ */ (0, U.jsx)("span", {}) : /* @__PURE__ */ (0, U.jsxs)(O, {
		variant: "outline",
		size: "sm",
		onClick: () => e.onChange(Hn(e.schema)),
		children: ["Add ", e.label]
	})), /* @__PURE__ */ (0, U.jsx)(Ge, {
		clearable: !r && nt(e, a),
		clearLabel: `Clear ${e.label} to null`,
		onClear: () => e.onChange(null),
		children: s
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/layout/PanelFrame.js
var yc = {
	default: "",
	danger: "border-l-2 border-l-red-500",
	warning: "border-l-2 border-l-yellow-500",
	success: "border-l-2 border-l-green-500",
	info: "border-l-2 border-l-blue-500"
};
function bc({ header: e, footer: t, tone: n = "default", padded: r = !0, bodyVisible: i = !0, className: a, headerClassName: o, bodyClassName: s, children: c }) {
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: D("overflow-hidden rounded-md border border-border bg-card", yc[n], a),
		children: [
			e !== void 0 && /* @__PURE__ */ (0, U.jsx)("div", {
				className: D("flex items-center gap-2 px-density-3 py-density-2", i && "border-b border-border", o),
				children: e
			}),
			i && /* @__PURE__ */ (0, U.jsx)("div", {
				className: D(r && "px-density-3 py-density-2", s),
				children: c
			}),
			i && t !== void 0 && /* @__PURE__ */ (0, U.jsx)("div", {
				className: "border-t border-border px-density-3 py-density-2",
				children: t
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/layout/Section.js
function xc({ title: e, summary: t, collapsible: n = !0, defaultOpen: r = !1, open: i, onToggle: a, icon: o, tone: s = "default", className: c, headerClassName: l, bodyClassName: u, children: f }) {
	let p = i !== void 0, [m, h] = (0, W.useState)(r), g = !n || (p ? i : m);
	function _() {
		let e = !g;
		p || h(e), a?.(e);
	}
	let v = /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [
		n && /* @__PURE__ */ (0, U.jsx)(d, {
			icon: g ? le : ke,
			className: "text-muted-foreground text-xs"
		}),
		o && /* @__PURE__ */ (0, U.jsx)(d, {
			...typeof o == "string" ? { name: o } : { icon: o },
			className: "text-base"
		}),
		/* @__PURE__ */ (0, U.jsx)("span", {
			className: "font-medium text-sm flex-1 truncate",
			children: e
		})
	] });
	return /* @__PURE__ */ (0, U.jsx)(bc, {
		header: /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [n ? /* @__PURE__ */ (0, U.jsx)("button", {
			type: "button",
			onClick: _,
			"aria-expanded": g,
			className: "flex min-w-0 flex-1 items-center gap-2 rounded-sm text-left transition-colors hover:bg-accent/50 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring",
			children: v
		}) : /* @__PURE__ */ (0, U.jsx)("div", {
			className: "flex min-w-0 flex-1 items-center gap-2",
			children: v
		}), t && /* @__PURE__ */ (0, U.jsx)("span", {
			className: "shrink-0 text-xs text-muted-foreground",
			children: t
		})] }),
		tone: s,
		bodyVisible: g,
		className: D("overflow-visible bg-background", c),
		headerClassName: D("w-full text-left", l),
		...u === void 0 ? {} : { bodyClassName: u },
		children: f
	});
}
function Sc({ icon: e, label: t, description: n, className: r }) {
	return /* @__PURE__ */ (0, U.jsxs)("div", {
		className: D("p-density-6 text-center text-muted-foreground", r),
		children: [
			e && /* @__PURE__ */ (0, U.jsx)(d, {
				...typeof e == "string" ? { name: e } : { icon: e },
				className: "text-3xl mb-density-2"
			}),
			/* @__PURE__ */ (0, U.jsx)("p", {
				className: "text-sm",
				children: t
			}),
			n && /* @__PURE__ */ (0, U.jsx)("p", {
				className: "text-xs mt-density-1 opacity-70",
				children: n
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-section.js
function Cc({ title: e, actions: t, hasErrors: n, children: r }) {
	let [i, a] = (0, W.useState)(n);
	return (0, W.useEffect)(() => {
		n && a(!0);
	}, [n]), /* @__PURE__ */ (0, U.jsx)("div", {
		className: "col-span-full min-w-0",
		children: /* @__PURE__ */ (0, U.jsx)(xc, {
			title: e,
			summary: t,
			open: i,
			onToggle: a,
			children: r
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiToggleOff.js
var wc = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M176 58H80a70 70 0 0 0 0 140h96a70 70 0 0 0 0-140m0 128H80a58 58 0 0 1 0-116h96a58 58 0 0 1 0 116M80 90a38 38 0 1 0 38 38a38 38 0 0 0-38-38m0 64a26 26 0 1 1 26-26a26 26 0 0 1-26 26"
	})
}), {
	__source: "ph:toggle-left-light",
	__viewBox: "0 0 256 256",
	__group: "configs-metadata",
	__consumerName: "toggle-off",
	displayName: "UiToggleOff"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M176 56H80a72 72 0 0 0 0 144h96a72 72 0 0 0 0-144M80 168a40 40 0 1 1 40-40a40 40 0 0 1-40 40"
	})
}), {
	__source: "ph:toggle-left-fill",
	__viewBox: "0 0 256 256",
	__group: "configs-metadata",
	__consumerName: "toggle-off",
	displayName: "UiToggleOffFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiListNumbers.js
var Tc = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M222 128a6 6 0 0 1-6 6H104a6 6 0 0 1 0-12h112a6 6 0 0 1 6 6M104 70h112a6 6 0 0 0 0-12H104a6 6 0 0 0 0 12m112 116H104a6 6 0 0 0 0 12h112a6 6 0 0 0 0-12M42.68 53.37L50 49.71V104a6 6 0 0 0 12 0V40a6 6 0 0 0-8.68-5.37l-16 8a6 6 0 0 0 5.36 10.74M72 202H52l21.48-28.74A21.5 21.5 0 0 0 77.79 157A21.75 21.75 0 0 0 69 142.38a22.86 22.86 0 0 0-31.35 4.31a22.2 22.2 0 0 0-3.28 5.92a6 6 0 0 0 11.28 4.11a9.9 9.9 0 0 1 1.48-2.67a10.78 10.78 0 0 1 14.78-2a9.9 9.9 0 0 1 4 6.61a9.64 9.64 0 0 1-2 7.28l-.06.09l-28.65 38.38A6 6 0 0 0 40 214h32a6 6 0 0 0 0-12"
	})
}), {
	__source: "ph:list-numbers-light",
	__viewBox: "0 0 256 256",
	__group: "playbooks-workflows",
	__consumerName: "list-numbers",
	displayName: "UiListNumbers"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M208 32H48a16 16 0 0 0-16 16v160a16 16 0 0 0 16 16h160a16 16 0 0 0 16-16V48a16 16 0 0 0-16-16M56.84 75.58a8 8 0 0 1 3.58-10.74l16-8A8 8 0 0 1 88 64v48a8 8 0 0 1-16 0V76.94l-4.42 2.22a8 8 0 0 1-10.74-3.58M92 180a8 8 0 0 1 0 16H68a8 8 0 0 1-6.4-12.8l21.67-28.89A3.92 3.92 0 0 0 84 152a4 4 0 0 0-7.77-1.33a8 8 0 0 1-15.09-5.34a20 20 0 1 1 35 18.53L84 180Zm100 4h-72a8 8 0 0 1 0-16h72a8 8 0 0 1 0 16m0-48h-72a8 8 0 0 1 0-16h72a8 8 0 0 1 0 16m0-48h-72a8 8 0 0 1 0-16h72a8 8 0 0 1 0 16"
	})
}), {
	__source: "ph:list-numbers-fill",
	__viewBox: "0 0 256 256",
	__group: "playbooks-workflows",
	__consumerName: "list-numbers",
	displayName: "UiListNumbersFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-render.js
function Ec(e, t, n) {
	let r = B(t.instancePath, t.idPrefix);
	if (e.nullable && !t.presentation) {
		let i = {
			...e,
			onChange: (t) => e.onChange(e.kind === "date" && t === "" ? null : t)
		};
		return /* @__PURE__ */ (0, U.jsx)(vc, {
			field: e,
			fieldId: r,
			ctx: t,
			clearInHeader: n?.clearInHeader === !0,
			children: Dc(i, t)
		});
	}
	return Dc(e, t);
}
function Dc(e, t) {
	let n = B(t.instancePath, t.idPrefix);
	if (t.presentation && e.kind !== "display" && e.kind !== "link") return /* @__PURE__ */ (0, U.jsx)(uc, {
		field: e,
		fieldId: n,
		ctx: t
	});
	if (e.readOnly && !Oc(e.kind)) return /* @__PURE__ */ (0, U.jsx)(Mo, {
		field: e,
		fieldId: n,
		size: t.size
	});
	let r = t.readOnly || e.readOnly === !0, i = t.size;
	switch (e.kind) {
		case "union": return /* @__PURE__ */ (0, U.jsx)(fc, {
			field: e,
			fieldId: n,
			ctx: t
		});
		case "json": return /* @__PURE__ */ (0, U.jsx)(_c, {
			field: e,
			fieldId: n,
			readOnly: r
		});
		case "enum": return /* @__PURE__ */ (0, U.jsx)(zo, {
			field: e,
			fieldId: n,
			readOnly: r,
			size: i
		});
		case "lookup": return /* @__PURE__ */ (0, U.jsx)(Bo, {
			field: e,
			fieldId: n,
			readOnly: r,
			size: i,
			...t.rootValue ? { rootValue: t.rootValue } : {}
		});
		case "boolean": return /* @__PURE__ */ (0, U.jsx)(Ro, {
			field: e,
			fieldId: n,
			readOnly: r,
			size: i
		});
		case "number": return /* @__PURE__ */ (0, U.jsx)(Po, {
			field: e,
			fieldId: n,
			readOnly: r,
			size: i
		});
		case "date": return /* @__PURE__ */ (0, U.jsx)(Lo, {
			field: e,
			fieldId: n,
			readOnly: r,
			size: i
		});
		case "textarea": return /* @__PURE__ */ (0, U.jsx)(Ho, {
			field: e,
			fieldId: n,
			readOnly: r,
			size: i
		});
		case "markdown": return /* @__PURE__ */ (0, U.jsx)(Uo, {
			field: e,
			fieldId: n,
			readOnly: r,
			size: i
		});
		case "display": return /* @__PURE__ */ (0, U.jsx)(Wo, {
			field: e,
			size: i
		});
		case "link": return /* @__PURE__ */ (0, U.jsx)(Go, {
			field: e,
			fieldId: n,
			size: i
		});
		case "array": return /* @__PURE__ */ (0, U.jsx)(ps, {
			field: e,
			fieldId: n,
			ctx: t
		});
		case "object": return /* @__PURE__ */ (0, U.jsx)(Es, {
			field: e,
			ctx: t
		});
		case "string-map": return /* @__PURE__ */ (0, U.jsx)(Ds, {
			field: e,
			ctx: t
		});
		case "custom": return /* @__PURE__ */ (0, U.jsx)(ks, {
			field: e,
			fieldId: n,
			readOnly: r,
			ctx: t
		});
		default: return /* @__PURE__ */ (0, U.jsx)(No, {
			field: e,
			fieldId: n,
			readOnly: r,
			size: i
		});
	}
}
function Oc(e) {
	return e === "array" || e === "object" || e === "string-map" || e === "textarea" || e === "markdown" || e === "display" || e === "link" || e === "custom";
}
function kc(e, t, n) {
	let r, i = (e) => !t.debug || (r ??= e, !1), a = e.prop["x-hidden-by"];
	if (e.prop["x-hidden"] && i(a ? `hidden by ${a}` : "hidden by the schema (x-hidden)") || e.prop.const !== void 0 && e.prop["x-hidden"] !== !1 && e.value === e.prop.const && i("hidden: const discriminator")) return null;
	let o = J({
		...e,
		extensions: t.extensions
	});
	if (t.showTypeIcons && o.labelIcon == null) {
		let e = {
			string: oa,
			textarea: oa,
			markdown: oa,
			date: j,
			boolean: wc,
			number: Tc,
			array: vi,
			object: ye,
			"string-map": ye,
			enum: Se
		};
		if (o.kind in e) {
			let t = e[o.kind];
			o.labelIcon = /* @__PURE__ */ (0, U.jsx)(t, {});
		}
	}
	let s = o, c = o;
	for (let n of t.pre) {
		if (!s) break;
		c = s, s = n(s, {
			key: e.key,
			prop: e.prop,
			value: e.value,
			...t.rootValue ? { rootValue: t.rootValue } : {},
			...t.onRootChange ? { onRootChange: t.onRootChange } : {},
			...e.parent ? { parent: e.parent } : {}
		});
	}
	let l = !s;
	if (!s) {
		if (i("dropped by a form extension")) return null;
		s = c;
	}
	if (t.hideReadOnlyFields && s.readOnly && i("hidden: read-only") || s.writeOnly && (t.viewOnly || s.readOnly) && i("hidden: write-only") || t.hideEmpty && We(s.value) && i("hidden: empty")) return null;
	let u = s.readOnly === !0;
	t.presentation && (s = {
		...s,
		readOnly: !0
	});
	let d = e.instancePath ?? X(t.instancePath, e.key), f = B(d, t.idPrefix), p = Br(t.errors, d), m = p.length === 0 ? Ye(s) : void 0, h = p.length > 0 ? p : m ? [{
		instancePath: d,
		...m
	}] : [];
	h.length > 0 && (s = {
		...s,
		invalid: !0
	});
	let g = s.helpDisplay ?? t.layout.help ?? "inline", _ = t.extensions.slots.SectionHeading ?? nn, v = Yt({
		fieldKey: e.key,
		fieldLayout: s.layout,
		formMode: t.layout.mode,
		layouts: t.extensions.layouts
	}), y = Xe(s, t.layout.mode) ? s.label === "" ? null : /* @__PURE__ */ (0, U.jsx)(_, {
		field: s,
		size: t.size,
		helpDisplay: g
	}) : /* @__PURE__ */ (0, U.jsx)(en, {
		field: s,
		fieldId: f,
		size: t.layout.mode === "properties" ? vs[t.size] : t.size,
		helpDisplay: g
	}), b = s.layout === "inline" ? "inline" : s.layout === "stack" ? "stacked" : void 0, x = t.layout.mode === "properties" && (s.kind === "object" || s.kind === "string-map"), S = {
		...t,
		...s.disabled ? { readOnly: !0 } : {},
		...u ? { viewOnly: !0 } : {},
		...t.layout.mode === "properties" && !x ? { size: vs[t.size] } : {},
		instancePath: d,
		...b && !x ? { layout: {
			...t.layout,
			mode: b
		} } : {},
		...t.layout.mode === "properties" && s.kind === "array" ? { layout: {
			...t.layout,
			mode: b ?? "stacked"
		} } : {}
	}, C = n !== void 0 && s.nullable === !0 && !t.presentation && Xe(s, t.layout.mode) && (n.labelOverride ?? s.label) !== "", T = s, E = C && nt(s, S.readOnly || s.readOnly === !0) ? /* @__PURE__ */ (0, U.jsx)(w, {
		clearLabel: `Clear ${s.label} to null`,
		onClear: () => T.onChange(null)
	}) : null, D = Ec(s, S, { clearInHeader: C }), O = {
		fieldId: f,
		...t.rootValue ? { rootValue: t.rootValue } : {},
		...t.onRootChange ? { onRootChange: t.onRootChange } : {},
		instancePath: d
	};
	if ({label: y, value: D} = is(S.readOnly ? {
		...s,
		readOnly: !0
	} : s, {
		label: y,
		value: D
	}, l ? [] : t.post, O), t.layout.mode === "properties" && !x && s.kind !== "display" && s.kind !== "link" && (D = /* @__PURE__ */ (0, U.jsx)(ws, {
		field: s,
		fieldId: f,
		ctx: S,
		renderPreview: (e) => is({
			...e,
			readOnly: !0
		}, {
			label: y,
			value: /* @__PURE__ */ (0, U.jsx)(uc, {
				field: e,
				fieldId: `${f}-preview`,
				ctx: {
					...S,
					idPrefix: `${t.idPrefix ?? ""}-preview`
				}
			})
		}, l ? [] : t.post, O).value,
		renderEditor: (e, t) => is(e, {
			label: y,
			value: Ec(e, t)
		}, l ? [] : t.post, {
			...O,
			...t.rootValue ? { rootValue: t.rootValue } : {},
			...t.onRootChange ? { onRootChange: t.onRootChange } : {}
		}).value
	})), t.debug && s.kind !== "display") {
		let n = s.kind === "custom" ? t.extensions.formats.get(s.format ?? "")?.extension : void 0;
		({label: y, value: D} = Wa({
			label: y,
			value: D
		}, {
			fieldKey: e.key,
			instancePath: d,
			field: s,
			prop: e.prop,
			hiddenReason: r,
			...n ? { source: n } : {}
		}));
	}
	return {
		field: s,
		fieldId: f,
		label: y,
		value: D,
		headerClear: E,
		messages: h,
		help: g,
		engine: v
	};
}
function Ac(e, t) {
	let n = kc(e, t);
	if (!n) return null;
	let r = t.extensions.slots.FieldError ?? on;
	return {
		label: n.label,
		value: n.messages.length > 0 ? /* @__PURE__ */ (0, U.jsxs)("div", {
			className: "flex min-w-0 flex-col gap-0.5",
			children: [n.value, /* @__PURE__ */ (0, U.jsx)(r, {
				id: Je(n.fieldId),
				errors: n.messages
			})]
		}) : n.value
	};
}
function jc(e, t, n) {
	let r = kc(e, t, { labelOverride: n?.labelOverride });
	if (!r) return null;
	let { engine: i, ...a } = r, { field: o } = a, s = t.extensions.slots.FieldError ?? on, c = t.extensions.slots.SectionHeading ?? nn;
	if (i) return i.Row(n?.labelOverride === void 0 ? a : {
		...a,
		label: n.labelOverride
	}, t);
	if (t.layout.mode === "properties" && o.kind !== "display") return /* @__PURE__ */ (0, U.jsx)(Ts, {
		...a,
		label: n?.labelOverride ?? a.label,
		ctx: t
	});
	if (o.kind === "object" && o.label !== "" && (o.schema["x-object-display"] ?? t.objectDisplay) === "accordion") {
		let n = e.instancePath ?? X(t.instancePath, o.key), r = a.messages.length > 0 || t.errors.some((e) => e.instancePath.startsWith(`${n}/`));
		return /* @__PURE__ */ (0, U.jsxs)(Cc, {
			title: a.label,
			actions: a.headerClear,
			hasErrors: r,
			children: [a.messages.length > 0 && /* @__PURE__ */ (0, U.jsx)(s, {
				id: Je(a.fieldId),
				errors: a.messages
			}), a.value]
		});
	}
	if (Xe(o, t.layout.mode)) return /* @__PURE__ */ (0, U.jsxs)(rn, {
		heading: n?.labelOverride === void 0 ? a.label : n.labelOverride === "" ? null : /* @__PURE__ */ (0, U.jsx)(c, {
			field: o,
			label: n.labelOverride,
			size: t.size,
			helpDisplay: a.help
		}),
		actions: a.headerClear,
		actionsOwner: e.instancePath ?? X(t.instancePath, e.key),
		size: t.size,
		helpDisplay: a.help,
		...Zt(o) ? { helper: /* @__PURE__ */ (0, U.jsx)(Xt, { field: o }) } : {},
		children: [a.messages.length > 0 && /* @__PURE__ */ (0, U.jsx)(s, {
			id: Je(a.fieldId),
			errors: a.messages,
			className: "min-w-0 break-words"
		}), a.value]
	});
	if (o.kind === "display") return /* @__PURE__ */ (0, U.jsx)("div", {
		className: "col-span-full",
		children: a.value
	});
	let u = n?.labelNode === void 0 ? n?.labelOverride ? /* @__PURE__ */ (0, U.jsxs)("label", {
		htmlFor: a.fieldId,
		className: D("flex items-center gap-2 whitespace-nowrap font-medium", C[t.size]),
		children: [
			/* @__PURE__ */ (0, U.jsx)(l, {
				icon: o.labelIcon,
				className: "text-[15px] text-muted-foreground"
			}),
			/* @__PURE__ */ (0, U.jsx)("span", { children: n.labelOverride }),
			o.required && /* @__PURE__ */ (0, U.jsx)("span", {
				className: "text-destructive",
				children: "*"
			}),
			o.badge && /* @__PURE__ */ (0, U.jsx)("span", {
				className: "rounded bg-muted px-1.5 py-0.5 text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
				children: o.badge
			}),
			a.help === "hover" && Zt(o) && /* @__PURE__ */ (0, U.jsx)(tn, {
				label: n.labelOverride,
				helper: /* @__PURE__ */ (0, U.jsx)(Xt, { field: o })
			})
		]
	}) : a.label : n.labelNode, d = a.messages.length > 0, f = t.extensions.slots.FieldError, p = d && !f ? /* @__PURE__ */ (0, U.jsx)(an, {
		id: Je(a.fieldId),
		errors: a.messages
	}) : void 0;
	return /* @__PURE__ */ (0, U.jsx)($t, {
		layout: t.layout,
		size: t.size,
		label: u,
		value: a.value,
		...o.colSpan === "full" ? { maxWidth: "none" } : {},
		...Zt(o) && a.help !== "hover" ? { helper: /* @__PURE__ */ (0, U.jsx)(Xt, { field: o }) } : {},
		...p ? { error: p } : {},
		...d && f ? { errorElement: /* @__PURE__ */ (0, U.jsx)(s, {
			id: Je(a.fieldId),
			errors: a.messages
		}) } : {}
	});
}
function Mc(e, t, n, r, i) {
	let a = {
		root: r.rootValue ?? t,
		...r.expressionEvaluator ? { evaluate: r.expressionEvaluator } : {}
	}, { properties: o, required: s } = vr(e, t, a), c = new Set(i?.hiddenKeys ?? []), l = js({
		properties: o,
		value: t,
		onChange: n,
		schema: e,
		listenerOptions: a,
		instancePath: r.instancePath
	}), u = Object.entries(o).filter(([e, t]) => !l.emptied.has(e) && !(r.depth > 0 && As(t))), d = {
		schema: {
			...e,
			properties: o
		},
		value: t,
		onChange: n
	}, f = (i, o) => l.rows.get(i) ?? {
		key: i,
		prop: o,
		required: s.includes(i),
		value: t[i],
		onChange: (r) => n(Cr(e, {
			...a,
			value: t,
			key: i,
			next: r
		})),
		instancePath: X(r.instancePath, i),
		parent: d
	}, p = Ue(Pe([...u, ...Array.from(l.rows, ([e, t]) => [e, t.prop])], e["x-order"])), m = r.sortMode === "required-first" ? ze(p, s) : r.sortMode === "priority" ? Fe(p, s, t) : p, h = r.depth === 0 && r.fieldFilter ? m.filter(([e, t]) => Rr({
		key: e,
		prop: t,
		filter: r.fieldFilter,
		value: f(e, t).value
	})) : m, g = r.layout.mode === "stacked" ? Ne(e["x-columns"]) : 1, _ = h.filter(([e, t]) => t.type === "array" && !c.has(e)), v = r.layout.emptyArrays === "add-menu", y = Kt(r.layout.mode) && r.layout.mode !== "properties" && _.length > (v ? 0 : 3), b = e["x-object-display"] === "row" && r.layout.mode !== "properties", x = gs(e)?.filter((e) => !c.has(e) && h.some(([t]) => t === e)), S = x && x.length > 1 ? h.find(([e]) => x.includes(e))?.[0] : void 0, C = (e) => r.revealedLists.paths.has(X(r.instancePath, e)), w = h.flatMap(([e, i]) => {
		if (c.has(e)) return [];
		if (x && S !== void 0 && x.includes(e)) {
			if (e !== S) return [];
			let i = x.find((e) => t[e] !== void 0) ?? x[0], a = o[i], s = jc({
				...f(i, a),
				required: !0
			}, r, { labelNode: /* @__PURE__ */ (0, U.jsx)(gc, {
				keys: x.map((e) => ({
					key: e,
					label: o[e]?.title || e
				})),
				value: i,
				fieldId: B(X(r.instancePath, i), r.idPrefix),
				disabled: r.readOnly || r.presentation === !0,
				onChange: (e) => n(_s({
					value: t,
					keys: x,
					next: e
				}))
			}) });
			return s ? [/* @__PURE__ */ (0, U.jsx)("div", {
				className: "contents",
				"data-jsf-exclusive-keys": "",
				children: s
			}, `exclusive:${x.join("|")}`)] : [];
		}
		if (b) return Nc(f(e, i), r);
		if (y && i.type === "array" && i["x-hidden"] !== !1 && !C(e) && (!Array.isArray(t[e]) || t[e].length === 0)) return [];
		let a = jc(f(e, i), r);
		if (!a) return [];
		if (g === "auto" || g > 1) {
			let t = Pc(i) ? "full" : He(i["x-col-span"], g);
			return [/* @__PURE__ */ (0, U.jsx)("div", {
				style: { gridColumn: t === "full" ? "1 / -1" : `span ${t} / span ${t}` },
				children: a
			}, e)];
		}
		return [/* @__PURE__ */ (0, U.jsx)("div", {
			className: "contents",
			children: a
		}, e)];
	});
	if (y && !b && !r.readOnly && !r.presentation) {
		let e = _.filter(([e, n]) => !c.has(e) && n["x-hidden"] === void 0 && (!Array.isArray(t[e]) || n.maxItems === void 0 || t[e].length < n.maxItems)), i = (e) => {
			let i = o[e];
			if (!i || i.type !== "array") throw Error(`cannot add item to ${e}`);
			let a = t[e];
			if (a !== void 0 && !Array.isArray(a)) throw Error(`${e} is not an array`);
			nr(i) ? (r.revealedLists.reveal(X(r.instancePath, e)), n({
				...t,
				[e]: a ?? []
			})) : n({
				...t,
				[e]: [...a ?? [], Me(i.items ?? { type: "string" })]
			});
		}, a = e.filter(([e]) => !C(e) && (!Array.isArray(t[e]) || t[e].length === 0));
		if (a.length > 0) {
			let e = /* @__PURE__ */ (0, U.jsx)(hc, {
				owner: r.instancePath ?? "",
				items: a.map(([e, t]) => ({
					key: e,
					label: t.title || e,
					onSelect: () => i(e)
				}))
			}, "keyed-array-add");
			v ? w.unshift(e) : w.push(e);
		}
	}
	return w;
}
function Nc(e, t) {
	let n = Ac(e, t);
	if (!n) return [];
	let r = e.prop.title || e.key, i = e.instancePath ?? X(t.instancePath, e.key);
	return [/* @__PURE__ */ (0, U.jsxs)("div", {
		"data-jsf-row-cell": e.key,
		title: r,
		className: "min-w-0 flex-1 basis-0",
		children: [/* @__PURE__ */ (0, U.jsxs)("label", {
			htmlFor: B(i, t.idPrefix),
			className: "sr-only",
			children: [r, e.required ? " (required)" : ""]
		}), n.value]
	}, e.key)];
}
function Pc(e) {
	let t = R(e, {}).properties;
	return q(e) && (e.properties !== void 0 || Object.keys(t).length > 0) || tt(e.items) && e["x-array-display"] !== "stacked" ? !0 : e["x-layout"] === "table";
}
var Fc = {
	renderFieldNodes: Ac,
	renderFieldRow: jc,
	renderObjectFields: Mc
}, Ic = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M144 128a16 16 0 1 1-16-16a16 16 0 0 1 16 16m-84-16a16 16 0 1 0 16 16a16 16 0 0 0-16-16m136 0a16 16 0 1 0 16 16a16 16 0 0 0-16-16"
	})
}), {
	__source: "ph:dots-three-bold",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "ellipsis-bold",
	displayName: "UiEllipsisBold"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-chrome.js
function Lc({ title: e, size: t }) {
	return /* @__PURE__ */ (0, U.jsx)("h3", {
		className: D("font-semibold", C[t]),
		children: e
	});
}
function Rc({ filter: e, size: t }) {
	return /* @__PURE__ */ (0, U.jsxs)("p", {
		className: D("text-muted-foreground", C[t]),
		children: [
			"No fields match “",
			e,
			"”."
		]
	});
}
var zc = [
	{
		value: "xs",
		label: "Extra small"
	},
	{
		value: "sm",
		label: "Small"
	},
	{
		value: "md",
		label: "Medium"
	},
	{
		value: "lg",
		label: "Large"
	},
	{
		value: "xl",
		label: "Extra large"
	}
], Bc = [
	{
		value: "schema",
		label: "Schema order"
	},
	{
		value: "required-first",
		label: "Required first"
	},
	{
		value: "priority",
		label: "Required & filled first"
	}
];
function Vc({ size: e, layoutMode: t, layoutOptions: n, sortMode: r, fieldFilter: i, filterInMenu: a, onFilterChange: o, onSelectSize: s, onSelectLayout: c, onSelectSort: l, debug: u, onToggleDebug: f }) {
	let p = i.trim() !== "" || u;
	return /* @__PURE__ */ (0, U.jsx)(ie, {
		align: "right",
		menuLabel: "Form display options",
		className: "absolute right-0 top-0 z-10",
		trigger: /* @__PURE__ */ (0, U.jsx)("button", {
			type: "button",
			"aria-label": "Form display options",
			"aria-haspopup": "menu",
			className: D("inline-flex h-7 w-7 items-center justify-center rounded-md transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring", p ? "text-primary" : "text-muted-foreground hover:text-foreground"),
			children: /* @__PURE__ */ (0, U.jsx)(d, {
				icon: Ic,
				className: "text-lg"
			})
		}),
		children: (d) => /* @__PURE__ */ (0, U.jsxs)(U.Fragment, { children: [
			a && /* @__PURE__ */ (0, U.jsx)("div", {
				className: "px-2 pb-1.5 pt-1",
				children: /* @__PURE__ */ (0, U.jsx)(kt, {
					value: i,
					onChange: o
				})
			}),
			/* @__PURE__ */ (0, U.jsx)(Hc, { title: "Size" }),
			zc.map((t) => /* @__PURE__ */ (0, U.jsx)(Uc, {
				label: t.label,
				selected: t.value === e,
				onSelect: () => {
					s(t.value), d();
				}
			}, t.value)),
			/* @__PURE__ */ (0, U.jsx)(Hc, { title: "Layout" }),
			n.map((e) => /* @__PURE__ */ (0, U.jsx)(Uc, {
				label: e.label,
				selected: e.value === t,
				onSelect: () => {
					c(e.value), d();
				}
			}, e.value)),
			/* @__PURE__ */ (0, U.jsx)(Hc, { title: "Sort" }),
			Bc.map((e) => /* @__PURE__ */ (0, U.jsx)(Uc, {
				label: e.label,
				selected: e.value === r,
				onSelect: () => {
					l(e.value), d();
				}
			}, e.value)),
			/* @__PURE__ */ (0, U.jsx)(Hc, { title: "Debug" }),
			/* @__PURE__ */ (0, U.jsx)(Uc, {
				role: "menuitemcheckbox",
				label: "Show hidden fields & sources",
				selected: u,
				onSelect: () => {
					f(), d();
				}
			})
		] })
	});
}
function Hc({ title: e }) {
	return /* @__PURE__ */ (0, U.jsx)("div", {
		className: "px-3 pb-1 pt-2 text-[10px] font-semibold uppercase tracking-wide text-muted-foreground",
		children: e
	});
}
function Uc({ label: e, selected: t, onSelect: n, role: r = "menuitemradio" }) {
	return /* @__PURE__ */ (0, U.jsxs)("button", {
		type: "button",
		role: r,
		"aria-checked": t,
		className: "flex w-full items-center gap-2 px-3 py-1.5 text-left text-xs text-popover-foreground hover:bg-accent hover:text-accent-foreground",
		onClick: n,
		children: [/* @__PURE__ */ (0, U.jsx)("span", {
			className: "flex w-3.5 shrink-0 justify-center",
			children: t && /* @__PURE__ */ (0, U.jsx)(d, {
				icon: je,
				className: "text-xs"
			})
		}), e]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-preferences.js
var Wc = [
	{
		value: "stacked",
		label: "Stacked"
	},
	{
		value: "inline",
		label: "Inline"
	},
	{
		value: "properties",
		label: "Properties"
	}
], Gc = "clicky-ui-json-schema-form-preferences", Kc = [
	"xs",
	"sm",
	"md",
	"lg",
	"xl"
];
function qc(e) {
	return typeof e == "string" && Kc.includes(e);
}
function Jc(e, t) {
	return e === "stacked" || e === "inline" || e === "properties" || typeof e == "string" && t.includes(e);
}
function Yc(e) {
	return e === "schema" || e === "required-first" || e === "priority";
}
function Xc(e, t = []) {
	let n;
	try {
		n = localStorage.getItem(e);
	} catch {
		return {};
	}
	if (!n) return {};
	let r;
	try {
		r = JSON.parse(n);
	} catch {
		return {};
	}
	if (typeof r != "object" || !r) return {};
	let i = r, a = {};
	return qc(i.size) && (a.size = i.size), Jc(i.layoutMode, t) && (a.layoutMode = i.layoutMode), Yc(i.sortMode) && (a.sortMode = i.sortMode), typeof i.debug == "boolean" && (a.debug = i.debug), a;
}
function Zc(e, t) {
	try {
		localStorage.setItem(e, JSON.stringify(t));
	} catch {}
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/JsonSchemaForm.js
var Qc = "40ch", $c = "600px", el = [];
function tl(e, t, n, r) {
	let i = e?.mode ?? (t ? "inline" : "stacked"), a = n ?? i;
	Jt(a, r);
	let o = e?.valueMaxWidth ?? $c, s = {
		...e?.help ? { help: e.help } : {},
		...e?.emptyArrays ? { emptyArrays: e.emptyArrays } : {}
	};
	return a === "properties" ? {
		...e,
		mode: a,
		...s
	} : Kt(a) ? a === "inline" ? {
		mode: "inline",
		labelMaxWidth: e?.labelMaxWidth ?? Qc,
		valueMaxWidth: o,
		...s
	} : {
		mode: "stacked",
		valueMaxWidth: o,
		...s
	} : {
		...e,
		mode: a,
		valueMaxWidth: o,
		...s
	};
}
function nl({ extensionLoader: e, extensions: t, schema: n, ...r }) {
	let i = Nt(n["x-clicky-extensions"], e), a = (0, W.useMemo)(() => Mt(n), [n]), o = (0, W.useMemo)(() => i === void 0 || i.length === 0 ? t : [...t ?? [], ...i], [t, i]);
	return i === void 0 ? /* @__PURE__ */ (0, U.jsx)(E, { label: "Loading form extensions" }) : /* @__PURE__ */ (0, U.jsx)(rl, {
		schema: a,
		...r,
		...o ? { extensions: o } : {}
	});
}
function rl({ showTypeIcons: e = !1, objectDisplay: t = "flat", schema: n, value: r, onChange: i, rootValue: a, onRootChange: o, instancePath: s = "", errors: c = [], readOnly: l = !1, inline: u = !1, layout: d, size: f = "md", idPrefix: p, hideReadOnlyFields: m = !1, hideEmpty: h = !1, autoSave: g = !1, hiddenKeys: v, requiredFirst: y = !1, title: b, pre: x, post: S, extensions: C = el, showPreferencesMenu: w = !0, showFilter: T, persistPreferences: E = !0, preferencesStorageKey: O = Gc, lookupFetcher: k, connectionApiBase: ee, expressionEvaluator: A, applyDefaults: te = !0 }) {
	let j = (0, W.useMemo)(() => Gt(C), [C]), { slots: ne } = j, re = ne.Title ?? Lc, ie = ne.PreferencesMenu ?? Vc, ae = ne.FieldFilter ?? kt, oe = ne.ErrorSummary ?? sn, se = ne.NoMatches ?? Rc, ce = (0, W.useMemo)(() => [...Wc, ...[...j.layouts.keys()].map((e) => ({
		value: e,
		label: e
	}))], [j]), [M, le] = (0, W.useState)(() => w && E ? Xc(O, [...j.layouts.keys()]) : {}), [N, ue] = (0, W.useState)(""), [de, fe] = (0, W.useState)(() => /* @__PURE__ */ new Set()), pe = (0, W.useMemo)(() => ({
		paths: de,
		reveal: (e) => fe((t) => new Set(t).add(e))
	}), [de]), P = M.size ?? f, me = tl(d, u, M.layoutMode, j.layouts), he = T ?? (w && me.mode === "properties"), ge = M.sortMode ?? (y ? "required-first" : "schema"), _e = (e) => {
		le(e), E && Zc(O, e);
	}, F = (0, W.useMemo)(() => ci(n), [n]), I = (0, W.useMemo)(() => te ? ir(F, r) : r, [
		te,
		F,
		r
	]), ve = (0, W.useMemo)(() => [...x ?? [], ...j.pre], [x, j]), ye = (0, W.useMemo)(() => [...S ?? [], ...j.post], [S, j]), be = (0, W.useMemo)(() => Vr({
		schema: F,
		value: I,
		errors: c,
		viewOnly: l,
		hideReadOnlyFields: m,
		hideEmpty: h,
		pre: ve,
		extensions: j,
		rootValue: a ?? I,
		instancePath: s,
		...v ? { hiddenKeys: v } : {},
		...N.trim() ? { fieldFilter: N.trim() } : {},
		...A ? { expressionEvaluator: A } : {}
	}), [
		I,
		c,
		A,
		j,
		N,
		v,
		h,
		m,
		s,
		ve,
		l,
		F,
		a
	]);
	(0, W.useEffect)(() => {
		!l && I !== r && i(I);
	}, [
		I,
		i,
		l,
		r
	]);
	let xe = {
		showTypeIcons: e,
		objectDisplay: t,
		readOnly: l,
		viewOnly: l,
		hideReadOnlyFields: m,
		hideEmpty: h,
		autoSave: g,
		revealedLists: pe,
		layout: me,
		size: P,
		sortMode: ge,
		pre: ve,
		post: ye,
		extensions: j,
		rootValue: a ?? I,
		onRootChange: o ?? i,
		instancePath: s,
		errors: c,
		depth: 0,
		render: Fc,
		...A ? { expressionEvaluator: A } : {},
		...p ? { idPrefix: p } : {},
		...N.trim() ? { fieldFilter: N.trim() } : {},
		...M.debug ? { debug: !0 } : {}
	}, L = typeof F["x-discriminator"] == "string" ? F["x-discriminator"] : void 0, Se = L != null && (I[L] == null || I[L] === ""), Ce = L ? null : Mc(F, I, i, xe, v ? { hiddenKeys: v } : void 0), we = Ce != null && Ce.length === 0 && N.trim() !== "";
	return /* @__PURE__ */ (0, U.jsx)(ni, {
		handlers: j.lookups,
		...k ? { fetcher: k } : {},
		children: /* @__PURE__ */ (0, U.jsx)(ri.Provider, {
			value: ee,
			children: /* @__PURE__ */ (0, U.jsx)(Lt.Provider, {
				value: j.layouts,
				children: /* @__PURE__ */ (0, U.jsxs)("div", {
					"data-json-schema-form": !0,
					className: D("relative flex flex-col", _[P]),
					children: [
						w && !Se && /* @__PURE__ */ (0, U.jsx)(ie, {
							size: P,
							layoutMode: me.mode,
							layoutOptions: ce,
							sortMode: ge,
							fieldFilter: N,
							filterInMenu: !he,
							onFilterChange: ue,
							onSelectSize: (e) => _e({
								...M,
								size: e
							}),
							onSelectLayout: (e) => _e({
								...M,
								layoutMode: e
							}),
							onSelectSort: (e) => _e({
								...M,
								sortMode: e
							}),
							debug: M.debug === !0,
							onToggleDebug: () => _e({
								...M,
								debug: !M.debug
							})
						}),
						b && /* @__PURE__ */ (0, U.jsx)(re, {
							title: b,
							size: P
						}),
						he && !Se && /* @__PURE__ */ (0, U.jsx)("div", {
							className: "max-w-md pr-9",
							children: /* @__PURE__ */ (0, U.jsx)(ae, {
								value: N,
								onChange: ue
							})
						}),
						be.length > 0 && /* @__PURE__ */ (0, U.jsx)(oe, { errors: be }),
						/* @__PURE__ */ (0, U.jsx)(Qt, {
							layout: me,
							size: P,
							columns: Ne(F["x-columns"]),
							columnMinWidth: Qe(F["x-column-min-width"], Ze),
							...typeof F["x-columns-max-width"] == "string" ? { columnsMaxWidth: F["x-columns-max-width"] } : {},
							...typeof F["x-classes"] == "string" ? { className: F["x-classes"] } : {},
							children: L ? /* @__PURE__ */ (0, U.jsx)(ai, {
								schema: F,
								value: I,
								onChange: i,
								ctx: xe,
								discKey: L,
								...v ? { hiddenKeys: v } : {}
							}) : Ce
						}),
						we && /* @__PURE__ */ (0, U.jsx)(se, {
							filter: N.trim(),
							size: P
						})
					]
				})
			})
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiFolder.js
var il = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M216 74h-85.51l-27.9-27.9a13.94 13.94 0 0 0-9.9-4.1H40a14 14 0 0 0-14 14v144.62A13.39 13.39 0 0 0 39.38 214h177.51A13.12 13.12 0 0 0 230 200.89V88a14 14 0 0 0-14-14M40 54h52.69a2 2 0 0 1 1.41.59L113.51 74H38V56a2 2 0 0 1 2-2m178 146.89a1.11 1.11 0 0 1-1.11 1.11H39.38a1.4 1.4 0 0 1-1.38-1.38V86h178a2 2 0 0 1 2 2Z"
	})
}), {
	__source: "ph:folder-light",
	__viewBox: "0 0 256 256",
	__group: "files-code",
	__consumerName: "folder",
	displayName: "UiFolder"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, U.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, U.jsx)("path", {
		fill: "currentColor",
		d: "M216 72h-84.69L104 44.69A15.88 15.88 0 0 0 92.69 40H40a16 16 0 0 0-16 16v144.62A15.41 15.41 0 0 0 39.39 216h177.5A15.13 15.13 0 0 0 232 200.89V88a16 16 0 0 0-16-16M40 56h52.69l16 16H40Z"
	})
}), {
	__source: "ph:folder-fill",
	__viewBox: "0 0 256 256",
	__group: "files-code",
	__consumerName: "folder",
	displayName: "UiFolderFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/lib/duration.js
var al = [
	"ns",
	"us",
	"µs",
	"μs",
	"ms",
	"s",
	"m",
	"h"
], ol = {
	ns: 1 / 1e6,
	us: 1 / 1e3,
	µs: 1 / 1e3,
	μs: 1 / 1e3,
	ms: 1,
	s: 1e3,
	m: 6e4,
	h: 36e5
}, sl = [
	"ns",
	"us",
	"ms",
	"s",
	"m",
	"h"
];
function cl(e) {
	let t = e || "ms";
	if (!sl.includes(t)) throw Error(`Unsupported duration storage unit ${t}`);
	return t;
}
function ll(e, t) {
	let n = t, r = 0;
	for (; fl(e[n]);) r++, n++;
	let i = 0;
	if (e[n] === ".") for (n++; fl(e[n]);) i++, n++;
	return r === 0 && i === 0 ? null : {
		value: Number(e.slice(t, n)),
		next: n
	};
}
function ul(e, t) {
	for (let n of al) if (e.startsWith(n, t)) return n;
	return null;
}
function dl(e) {
	let t = 0, n = 0;
	for (; t < e.length;) {
		let r = ll(e, t), i = r && ul(e, r.next);
		if (!r || !i) return null;
		n += r.value * ol[i], t = r.next + i.length;
	}
	return t === 0 ? null : n;
}
function fl(e) {
	return e !== void 0 && e >= "0" && e <= "9";
}
export { bi as A, wt as B, qi as C, Mi as D, Ui as E, ir as F, St as H, pn as I, It as L, gi as M, ci as N, Ci as O, ei as P, Ot as R, Ji as S, Wi as T, xt as U, Ct as V, uo as _, ll as a, aa as b, Sc as c, Ms as d, Ko as f, vo as g, xo as h, dl as i, vi as j, xi as k, xc as l, yo as m, sl as n, il as o, qo as p, cl as r, nl as s, ol as t, sc as u, oo as v, Ki as w, Zi as x, co as y, Dt as z };
