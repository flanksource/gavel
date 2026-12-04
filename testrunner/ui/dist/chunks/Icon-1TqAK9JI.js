import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { n as t, t as n } from "./jsx-runtime-x7lXiKn0.js";
import { a as r } from "./button-C_EhpA5z.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiClose.js
var i = /* @__PURE__ */ e(t(), 1), a = n(), o = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, a.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, a.jsx)("path", {
		fill: "currentColor",
		d: "M204.24 195.76a6 6 0 1 1-8.48 8.48L128 136.49l-67.76 67.75a6 6 0 0 1-8.48-8.48L119.51 128L51.76 60.24a6 6 0 0 1 8.48-8.48L128 119.51l67.76-67.75a6 6 0 0 1 8.48 8.48L136.49 128Z"
	})
}), {
	__source: "ph:x-light",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "close",
	displayName: "UiClose"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, a.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, a.jsx)("path", {
		fill: "currentColor",
		d: "M208 32H48a16 16 0 0 0-16 16v160a16 16 0 0 0 16 16h160a16 16 0 0 0 16-16V48a16 16 0 0 0-16-16m-26.34 138.34a8 8 0 0 1-11.32 11.32L128 139.31l-42.34 42.35a8 8 0 0 1-11.32-11.32L116.69 128L74.34 85.66a8 8 0 0 1 11.32-11.32L128 116.69l42.34-42.35a8 8 0 0 1 11.32 11.32L139.31 128Z"
	})
}), {
	__source: "ph:x-fill",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "close",
	displayName: "UiCloseFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/lib/size.js
var s = {
	compact: {
		xs: 14,
		sm: 18,
		md: 24,
		lg: 36,
		xl: 48
	},
	comfortable: {
		xs: 16,
		sm: 20,
		md: 28,
		lg: 40,
		xl: 56
	},
	spacious: {
		xs: 20,
		sm: 24,
		md: 32,
		lg: 48,
		xl: 64
	}
};
function c(e, t = "comfortable") {
	return s[t][e];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/hooks/use-density.js
var l = (0, i.createContext)(null);
function u() {
	let e = (0, i.useContext)(l);
	if (e) return e.density;
	if (typeof document > "u") return "comfortable";
	let t = document.documentElement.getAttribute("data-density");
	return t === "compact" || t === "spacious" ? t : "comfortable";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/icon-fallback.js
var d = null;
function f(e) {
	d = e;
}
function p() {
	return d;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/Icon.js
var m = {
	emerald: "text-emerald-700 ring-emerald-200/80 dark:text-emerald-400 dark:ring-emerald-500/30",
	amber: "text-amber-700 ring-amber-200/80 dark:text-amber-400 dark:ring-amber-500/30",
	rose: "text-rose-700 ring-rose-200/80 dark:text-rose-400 dark:ring-rose-500/30",
	slate: "text-slate-700 ring-slate-200/80 dark:text-slate-300 dark:ring-slate-500/30",
	sky: "text-sky-700 ring-sky-200/80 dark:text-sky-400 dark:ring-sky-500/30",
	violet: "text-violet-700 ring-violet-200/80 dark:text-violet-400 dark:ring-violet-500/30",
	neutral: "text-foreground ring-border"
}, h = "1em";
function g(e, t, n, r, i, o, s, c) {
	let l = [
		typeof r == "number" ? `rotate(${r}deg)` : typeof r == "string" ? r : "",
		i === "horizontal" || i === "both" ? "scaleX(-1)" : "",
		i === "vertical" || i === "both" ? "scaleY(-1)" : ""
	].filter(Boolean).join(" ");
	return /* @__PURE__ */ (0, a.jsx)(e, {
		...s ? { className: s } : {},
		...t == null ? {} : { width: t },
		...n == null ? {} : { height: n },
		...o == null ? {} : { "aria-hidden": !c },
		...c ? {
			title: c,
			role: "img"
		} : { "aria-hidden": !0 },
		...l ? { style: { transform: l } } : {}
	});
}
function _(e, t, n, i, o) {
	let s = p();
	if (s) {
		let r = s, c = typeof t == "number" ? t : n;
		return /* @__PURE__ */ (0, a.jsx)(r, {
			name: e,
			...i ? { className: i } : {},
			...c == null ? {} : { size: c },
			...o ? { alt: o } : {}
		});
	}
	return /* @__PURE__ */ (0, a.jsx)("span", {
		className: r("inline-flex shrink-0 items-center justify-center rounded-sm border border-dashed border-muted-foreground/50 text-[0.65em] leading-none text-muted-foreground", i),
		title: o ?? e,
		role: o ? "img" : void 0,
		"aria-label": o,
		"aria-hidden": !o || void 0,
		style: {
			width: t,
			height: n
		},
		children: "?"
	});
}
function v({ icon: e, name: t, className: n, width: i, height: o, rotate: s, flip: l, inline: d, title: f, style: p = "plain", size: v, tone: y = "neutral" }) {
	let b = u(), x = v == null ? void 0 : c(v, b), S = x == null ? void 0 : Math.max(8, Math.round(x * .5)), C = i ?? o ?? (p === "badge" ? S : x ?? h), w = o ?? C, T = r("inline-block shrink-0 align-[-0.125em]", p === "plain" ? n : void 0), E = p === "plain" ? f : void 0, D = e ? g(e, C, w, s, l, d, T, E) : _(t, C, w, T, E);
	if (p === "plain") return D;
	let O = x == null ? void 0 : {
		width: x,
		height: x
	};
	return /* @__PURE__ */ (0, a.jsx)("span", {
		title: f,
		"aria-label": f,
		role: f ? "img" : void 0,
		className: r("inline-flex items-center justify-center rounded-full bg-background shadow-sm ring-1 ring-inset", m[y], n),
		style: O,
		children: D
	});
}
function y({ icon: e, className: t }) {
	return e == null || e === "" || e === !1 ? null : typeof e == "string" ? /* @__PURE__ */ (0, a.jsx)(v, {
		name: e,
		className: r("shrink-0", t)
	}) : /* @__PURE__ */ (0, a.jsx)(a.Fragment, { children: e });
}
export { l as a, o as c, f as i, y as n, u as o, p as r, c as s, v as t };
