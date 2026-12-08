import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { t as n } from "./jsx-runtime-C0KsAkZQ.js";
import { n as r } from "./UiClose-BzvHrl_N.js";
import { o as i, t as a, u as o } from "./field-clear-button-C5ddA2ui.js";
import { o as s } from "./button-n0Hr0htD.js";
t();
var c = /* @__PURE__ */ e(n(), 1), l = Object.assign(({ size: e = "1em", className: t, title: n, style: r, ...i }) => {
	let a = typeof t == "string" && /\btext-/.test(t) || r && r.color != null ? r : {
		color: "#0ea5e9",
		...r
	};
	return /* @__PURE__ */ (0, c.jsx)("svg", {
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
		children: /* @__PURE__ */ (0, c.jsx)("path", {
			fill: "currentColor",
			d: "M142 176a6 6 0 0 1-6 6a14 14 0 0 1-14-14v-40a2 2 0 0 0-2-2a6 6 0 0 1 0-12a14 14 0 0 1 14 14v40a2 2 0 0 0 2 2a6 6 0 0 1 6 6m-18-82a10 10 0 1 0-10-10a10 10 0 0 0 10 10m106 34A102 102 0 1 1 128 26a102.12 102.12 0 0 1 102 102m-12 0a90 90 0 1 0-90 90a90.1 90.1 0 0 0 90-90"
		})
	});
}, {
	__source: "ph:info-light",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "info",
	__defaultColor: "#0ea5e9",
	displayName: "UiInfo"
});
Object.assign(({ size: e = "1em", className: t, title: n, style: r, ...i }) => {
	let a = typeof t == "string" && /\btext-/.test(t) || r && r.color != null ? r : {
		color: "#0ea5e9",
		...r
	};
	return /* @__PURE__ */ (0, c.jsx)("svg", {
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
		children: /* @__PURE__ */ (0, c.jsx)("path", {
			fill: "currentColor",
			d: "M128 24a104 104 0 1 0 104 104A104.11 104.11 0 0 0 128 24m-4 48a12 12 0 1 1-12 12a12 12 0 0 1 12-12m12 112a16 16 0 0 1-16-16v-40a8 8 0 0 1 0-16a16 16 0 0 1 16 16v40a8 8 0 0 1 0 16"
		})
	});
}, {
	__source: "ph:info-fill",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "info",
	__defaultColor: "#0ea5e9",
	displayName: "UiInfoFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-conditionals.js
function u(e, t) {
	let n = !1, r = !0;
	if ("const" in e && (n = !0, t !== e.const && (r = !1)), e.enum !== void 0 && (n = !0, e.enum.some((e) => e === t) || (r = !1)), e.not !== void 0) {
		let i = u(e.not, t);
		if (i === void 0) return;
		n = !0, i && (r = !1);
	}
	return (e.properties !== void 0 || e.required !== void 0) && (n = !0, o(t) && d(e, t) || (r = !1)), n ? r : void 0;
}
function d(e, t) {
	if (!e) return !1;
	for (let n of e.required ?? []) if (!(n in t)) return !1;
	for (let [n, r] of Object.entries(e.properties ?? {})) if (u(r, t[n]) !== !0) return !1;
	return !0;
}
function f(e, t, n) {
	if (e) {
		for (let [n, r] of Object.entries(e.properties ?? {})) t[n] = r;
		for (let t of e.required ?? []) n.add(t);
	}
}
function p(e, t, n = "") {
	if (e.if === void 0 && e.then === void 0 && e.else === void 0) return [];
	let r = d(e.if, t) ? "then" : "else", i = e[r];
	if (!i) return [];
	let a = `${n}/${r}`;
	return [{
		branch: i,
		pointer: a
	}, ...p(i, t, a)];
}
function m(e) {
	return [e.then, e.else].flatMap((e) => e ? [e, ...m(e)] : []);
}
function h(e, t) {
	for (let { branch: n } of p(e, t.value)) f(n, t.properties, t.required);
}
function g(e, t) {
	let n = {
		value: t,
		properties: { ...e.properties },
		required: new Set(e.required ?? [])
	};
	h(e, n);
	for (let t of e.allOf ?? []) f(t, n.properties, n.required), h(t, n);
	return {
		properties: n.properties,
		required: [...n.required]
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-utils.js
var _ = "w-full min-w-0 rounded-md border border-input bg-background text-foreground outline-none placeholder:text-placeholder disabled:cursor-not-allowed disabled:bg-muted/40 focus-visible:ring-2 focus-visible:ring-ring";
function v(e) {
	return s(_, i[e]);
}
function y(e) {
	return e === "" ? "_" : e.replace(/[^A-Za-z0-9]/g, (e) => `_${e.charCodeAt(0).toString(16)}_`);
}
function b(e, t) {
	let n = (e === "" ? [] : e.replace(/^\//, "").split("/")).map((e) => y(e.replaceAll("~1", "/").replaceAll("~0", "~"))).join("-");
	return t ? `jsf-${y(t)}-${n}` : `jsf-${n}`;
}
function x(e) {
	return `${e}-error`;
}
function S(e, t) {
	return {
		...e.required ? { "aria-required": !0 } : {},
		...e.invalid ? {
			"aria-invalid": !0,
			"aria-describedby": x(t)
		} : {}
	};
}
function C(e, t) {
	return {
		...e.required ? { ariaRequired: !0 } : {},
		...e.invalid ? {
			invalid: !0,
			describedBy: x(t)
		} : {}
	};
}
function w(e) {
	if (e.default != null && typeof e.default != "object") return String(e.default);
	let t = e.examples?.[0];
	return t != null && typeof t != "object" ? String(t) : "";
}
function T(e) {
	return e == null || typeof e == "object" ? "" : String(e);
}
function E(e) {
	return Array.isArray(e) ? e.filter((e) => typeof e == "string") : [];
}
function D(e, t) {
	return t !== "properties" && (e.kind === "object" && e.schema["x-object-display"] !== "row" || e.layout === "table" || e.arrayDisplay === "accordion" || e.arrayDisplay === "cards" || e.kind === "array" && e.arrayDisplay !== "stacked" && k(e.itemSchema));
}
function O(e, t) {
	if (t || e.value === null || e.value === void 0) return !1;
	let n = e.kind === "array" && e.arrayDisplay === void 0 && (!!e.itemSchema?.enum || [
		"string",
		"integer",
		"number"
	].includes(String(e.itemSchema?.type)));
	return [
		"object",
		"array",
		"string-map"
	].includes(e.kind) && !n || e.kind === "lookup" && !!(e.lookup?.multi && e.lookup?.hierarchy);
}
function k(e) {
	return e ? Object.keys(g(e, {}).properties).length > 0 : !1;
}
function ee(e) {
	if (e === "auto") return "auto";
	let t = typeof e == "number" ? e : Number(e);
	return !Number.isFinite(t) || t < 1 ? 1 : Math.min(Math.trunc(t), 12);
}
function A(e, t) {
	if (e === "full") return "full";
	let n = typeof e == "number" ? e : Number(e);
	return !Number.isFinite(n) || n < 1 ? 1 : Math.min(Math.trunc(n), t === "auto" ? 12 : t);
}
var j = "15rem";
function M(e, t) {
	return typeof e == "string" && e.trim() ? e.trim() : t;
}
function N(e, t) {
	return !t || e.some((e) => e.value === t) ? e : [{
		value: t,
		label: t
	}, ...e];
}
function P(e, t, n) {
	let r = new Set(t.filter((e) => e !== n));
	return e.filter((e) => !r.has(e.value));
}
function F(e, t) {
	if (!Array.isArray(t) || t.length === 0) return e;
	let n = new Map(t.filter((e) => typeof e == "string").map((e, t) => [e, t])), r = e.filter(([e]) => n.has(e)).sort((e, t) => n.get(e[0]) - n.get(t[0])), i = e.filter(([e]) => !n.has(e));
	return [...r, ...i];
}
function I(e) {
	let t = (e) => {
		let t = e["x-clicky-order"];
		return typeof t == "number" ? t : Infinity;
	};
	return e.map((e, n) => ({
		entry: e,
		index: n,
		rank: t(e[1])
	})).sort((e, t) => e.rank - t.rank || e.index - t.index).map((e) => e.entry);
}
function L(e, t) {
	let n = new Set(t), r = e.filter(([e]) => n.has(e)), i = e.filter(([e]) => !n.has(e));
	return [...r, ...i];
}
function R(e) {
	return e == null || e === "" ? !0 : Array.isArray(e) ? e.every(R) : typeof e == "object" && Object.values(e).every(R);
}
function z(e, t, n) {
	let r = new Set(t), i = (e) => (r.has(e) ? 2 : 0) + +!R(n[e]);
	return e.map((e, t) => ({
		entry: e,
		index: t,
		score: i(e[0])
	})).sort((e, t) => t.score - e.score || e.index - t.index).map((e) => e.entry);
}
function B(e) {
	let t = e.value, n = t == null || t === "";
	if (e.required && n && !(t === null && e.nullable)) return {
		keyword: "required",
		message: "Required"
	};
	if (e.kind === "number" && typeof e.minimum == "number" && typeof t == "number" && t < e.minimum) return {
		keyword: "minimum",
		message: `Must be ≥ ${e.minimum}`
	};
	if (e.kind === "enum" && !e.allowCustomValue && !n && !(e.options ?? []).some((e) => e.value === String(t))) return {
		keyword: "enum",
		message: "Unknown value (allowed)"
	};
}
function V(e, t) {
	return e.maxItems === void 0 || t < e.maxItems;
}
function H(e, t) {
	return e.minItems === void 0 || t > e.minItems;
}
function U(e) {
	if (e.default !== void 0) return e.default;
	let t = Array.isArray(e.type) ? e.type[0] : e.type;
	return t === "array" ? [] : t === "object" ? {} : t !== "boolean" && "";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/clearable-field-group.js
function W({ children: e, clearable: t, onClear: n, clearLabel: r }) {
	return t ? /* @__PURE__ */ (0, c.jsxs)("div", {
		"data-clearable-field": !0,
		className: "relative min-w-0 rounded-md border border-input bg-background p-2 pt-9",
		children: [/* @__PURE__ */ (0, c.jsx)("span", {
			className: "absolute right-1 top-1",
			children: /* @__PURE__ */ (0, c.jsx)(a, {
				...n ? { onClear: n } : {},
				...r ? { clearLabel: r } : {}
			})
		}), e]
	}) : e;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiLightbulb.js
var G = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, c.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, c.jsx)("path", {
		fill: "currentColor",
		d: "M174 232a6 6 0 0 1-6 6H88a6 6 0 0 1 0-12h80a6 6 0 0 1 6 6m40-128a85.56 85.56 0 0 1-32.88 67.64A18.23 18.23 0 0 0 174 186v6a14 14 0 0 1-14 14H96a14 14 0 0 1-14-14v-6a18 18 0 0 0-7-14.23a85.59 85.59 0 0 1-33-67.24C41.74 57.91 79.39 19.12 125.93 18A86 86 0 0 1 214 104m-12 0a74 74 0 0 0-75.79-74C86.17 31 53.78 64.34 54 104.42a73.67 73.67 0 0 0 28.4 57.87A29.92 29.92 0 0 1 94 186v6a2 2 0 0 0 2 2h64a2 2 0 0 0 2-2v-6a30.18 30.18 0 0 1 11.7-23.78A73.59 73.59 0 0 0 202 104m-20.08-9A55.58 55.58 0 0 0 137 50.08a6 6 0 1 0-2 11.84c17.38 2.92 32.13 17.68 35.08 35.08a6 6 0 0 0 5.91 5a7 7 0 0 0 1-.08a6 6 0 0 0 4.93-6.92"
	})
}), {
	__source: "ph:lightbulb-light",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "lightbulb",
	displayName: "UiLightbulb"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, c.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, c.jsx)("path", {
		fill: "currentColor",
		d: "M176 232a8 8 0 0 1-8 8H88a8 8 0 0 1 0-16h80a8 8 0 0 1 8 8m40-128a87.55 87.55 0 0 1-33.64 69.21A16.24 16.24 0 0 0 176 186v6a16 16 0 0 1-16 16H96a16 16 0 0 1-16-16v-6a16 16 0 0 0-6.23-12.66A87.59 87.59 0 0 1 40 104.49C39.74 56.83 78.26 17.14 125.88 16A88 88 0 0 1 216 104m-32.11-9.34a57.6 57.6 0 0 0-46.56-46.55a8 8 0 0 0-2.66 15.78c16.57 2.79 30.63 16.85 33.44 33.45A8 8 0 0 0 176 104a9 9 0 0 0 1.35-.11a8 8 0 0 0 6.54-9.23"
	})
}), {
	__source: "ph:lightbulb-fill",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "lightbulb",
	displayName: "UiLightbulbFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiSpeaker.js
var K = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, c.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, c.jsx)("path", {
		fill: "currentColor",
		d: "M154.64 26.61a6 6 0 0 0-6.32.65L77.94 82H32a14 14 0 0 0-14 14v64a14 14 0 0 0 14 14h45.94l70.38 54.74A6 6 0 0 0 158 224V32a6 6 0 0 0-3.36-5.39M30 160V96a2 2 0 0 1 2-2h42v68H32a2 2 0 0 1-2-2m116 51.73l-60-46.66V90.93l60-46.66Zm50.53-108.85a38 38 0 0 1 0 50.24a6 6 0 1 1-9-7.94a26 26 0 0 0 0-34.37a6 6 0 0 1 9-7.93M246 128a77.86 77.86 0 0 1-19.86 52a6 6 0 1 1-8.94-8a66 66 0 0 0 0-88a6 6 0 1 1 8.94-8A77.86 77.86 0 0 1 246 128"
	})
}), {
	__source: "ph:speaker-high-light",
	__viewBox: "0 0 256 256",
	__group: "media",
	__consumerName: "speaker",
	displayName: "UiSpeaker"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, c.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, c.jsx)("path", {
		fill: "currentColor",
		d: "M160 32.25v191.44a8.29 8.29 0 0 1-3.91 7.18a8 8 0 0 1-9-.56l-65.57-51a4 4 0 0 1-1.52-3.15V79.84a4 4 0 0 1 1.55-3.15l65.57-51a8 8 0 0 1 10 .16a8.27 8.27 0 0 1 2.88 6.4M60 80H32a16 16 0 0 0-16 16v64a16 16 0 0 0 16 16h28a4 4 0 0 0 4-4V84a4 4 0 0 0-4-4m126.77 20.84a8 8 0 0 0-.72 11.3a24 24 0 0 1 0 31.72a8 8 0 1 0 12 10.58a40 40 0 0 0 0-52.88a8 8 0 0 0-11.31-.72Zm40.89-26.17a8 8 0 1 0-11.92 10.66a64 64 0 0 1 0 85.34a8 8 0 1 0 11.92 10.66a80 80 0 0 0 0-106.66"
	})
}), {
	__source: "ph:speaker-high-fill",
	__viewBox: "0 0 256 256",
	__group: "media",
	__consumerName: "speaker",
	displayName: "UiSpeakerFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiStop.js
var q = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, c.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, c.jsx)("g", {
		fill: "none",
		children: /* @__PURE__ */ (0, c.jsx)("rect", {
			x: "2.5",
			y: "2.5",
			width: "11",
			height: "11",
			rx: "1.5",
			fill: "#FFF7F7",
			stroke: "#DB3B4B"
		})
	})
}), {
	__source: "jb-expui-run:stop",
	__viewBox: "0 0 16 16",
	__group: "runtime-process",
	__consumerName: "stop",
	displayName: "UiStop"
}), J = [
	"note",
	"tip",
	"important",
	"warning",
	"caution"
], Y = [...J, "default"], X = {
	note: {
		accent: "border-l-[3px] border-l-blue-500 bg-blue-500/5 rounded-r",
		emphasis: "border-2 border-blue-500 bg-blue-500/10 rounded",
		subtle: "border-blue-500/30 bg-blue-500/5",
		badge: "bg-blue-600 text-white",
		label: "text-blue-700 dark:text-blue-300",
		source: "text-blue-600/70 dark:text-blue-300/70",
		icon: "text-blue-600 dark:text-blue-400",
		title: "text-blue-900 dark:text-blue-100",
		content: "text-blue-950/90 dark:text-blue-100/90"
	},
	tip: {
		accent: "border-l-[3px] border-l-emerald-500 bg-emerald-500/5 rounded-r",
		emphasis: "border-2 border-emerald-500 bg-emerald-500/10 rounded",
		subtle: "border-emerald-500/30 bg-emerald-500/5",
		badge: "bg-emerald-600 text-white",
		label: "text-emerald-700 dark:text-emerald-300",
		source: "text-emerald-600/70 dark:text-emerald-300/70",
		icon: "text-emerald-600 dark:text-emerald-400",
		title: "text-emerald-900 dark:text-emerald-100",
		content: "text-emerald-950/90 dark:text-emerald-100/90"
	},
	important: {
		accent: "border-l-[3px] border-l-purple-500 bg-purple-500/5 rounded-r",
		emphasis: "border-2 border-purple-500 bg-purple-500/10 rounded",
		subtle: "border-purple-500/30 bg-purple-500/5",
		badge: "bg-purple-600 text-white",
		label: "text-purple-700 dark:text-purple-300",
		source: "text-purple-600/70 dark:text-purple-300/70",
		icon: "text-purple-600 dark:text-purple-400",
		title: "text-purple-900 dark:text-purple-100",
		content: "text-purple-950/90 dark:text-purple-100/90"
	},
	warning: {
		accent: "border-l-[3px] border-l-amber-500 bg-amber-500/10 rounded-r",
		emphasis: "border-2 border-amber-500 bg-amber-500/15 rounded",
		subtle: "border-amber-500/40 bg-amber-500/10",
		badge: "bg-amber-600 text-white",
		label: "text-amber-700 dark:text-amber-300",
		source: "text-amber-600/70 dark:text-amber-300/70",
		icon: "text-amber-600 dark:text-amber-400",
		title: "text-amber-900 dark:text-amber-100",
		content: "text-amber-950/90 dark:text-amber-100/90"
	},
	caution: {
		accent: "border-l-[3px] border-l-red-500 bg-red-500/5 rounded-r",
		emphasis: "border-2 border-red-500 bg-red-500/10 rounded",
		subtle: "border-red-500/40 bg-red-500/10",
		badge: "bg-red-600 text-white",
		label: "text-red-700 dark:text-red-300",
		source: "text-red-600/70 dark:text-red-300/70",
		icon: "text-red-600 dark:text-red-400",
		title: "text-red-900 dark:text-red-100",
		content: "text-red-950/90 dark:text-red-100/90"
	},
	default: {
		accent: "border-l-[3px] border-l-border bg-muted/30 rounded-r",
		emphasis: "border-2 border-border bg-muted/50 rounded",
		subtle: "border-border bg-muted/30",
		badge: "bg-foreground text-background",
		label: "text-foreground",
		source: "text-muted-foreground",
		icon: "text-muted-foreground",
		title: "text-foreground",
		content: "text-muted-foreground"
	}
}, Z = {
	note: "Note",
	tip: "Tip",
	important: "Important",
	warning: "Warning",
	caution: "Caution",
	default: ""
};
function Q(e) {
	return X[e];
}
function $(e, t, n) {
	if (!e.includes(t)) throw Error(`Unknown Callout ${n} "${t}" — expected one of: ${e.join(", ")}`);
	return t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/Callout.js
var te = {
	note: l,
	tip: G,
	important: K,
	warning: r,
	caution: q
};
function ne({ children: e, variant: t = "default", label: n, badge: r, source: i, icon: a, emphasis: o = !1, title: l, className: u }) {
	let d = $(Y, t, "variant"), f = a === void 0 ? void 0 : $(J, a, "icon"), p = Q(d), m = o !== !1 && o !== "false", h = n ?? Z[d], g = f ?? (d === "default" ? void 0 : d), _ = g && te[g];
	return /* @__PURE__ */ (0, c.jsxs)("div", {
		className: s("not-prose my-4 p-density-3", m ? p.emphasis : p.accent, u),
		children: [
			!!(r || h || i || _) && /* @__PURE__ */ (0, c.jsxs)("div", {
				className: "mb-1 flex items-baseline gap-2",
				children: [
					r && /* @__PURE__ */ (0, c.jsx)("span", {
						className: s("rounded px-1.5 py-0.5 text-xs font-bold", p.badge),
						children: r
					}),
					_ && /* @__PURE__ */ (0, c.jsx)("span", {
						className: s("self-center", p.icon),
						children: /* @__PURE__ */ (0, c.jsx)(_, {
							className: p.icon,
							size: "1em"
						})
					}),
					h && /* @__PURE__ */ (0, c.jsx)("span", {
						className: s("text-xs font-semibold uppercase tracking-wide", p.label),
						children: h
					}),
					i && /* @__PURE__ */ (0, c.jsx)("span", {
						className: s("text-xs", p.source),
						children: i
					})
				]
			}),
			l && /* @__PURE__ */ (0, c.jsx)("h3", {
				className: s("mb-2 text-sm font-bold", p.title),
				children: l
			}),
			/* @__PURE__ */ (0, c.jsx)("div", {
				className: s("text-sm leading-snug", p.content),
				children: e
			})
		]
	});
}
export { U as A, l as B, ee as C, F as D, z as E, m as F, g as I, u as L, E as M, T as N, L as O, N as P, d as R, A as S, I as T, b as _, q as a, R as b, W as c, H as d, C as f, x as g, S as h, Q as i, B as j, D as k, j as l, w as m, J as n, K as o, M as p, Y as r, G as s, ne as t, V as u, k as v, O as w, P as x, v as y, p as z };
