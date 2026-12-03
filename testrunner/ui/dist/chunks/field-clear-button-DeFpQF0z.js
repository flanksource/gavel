import { t as e } from "./jsx-runtime-x7lXiKn0.js";
import { c as t, t as n } from "./Icon-1TqAK9JI.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/lib/collections.js
function r(e) {
	return typeof e == "object" && !!e && !Array.isArray(e);
}
function i(e, t, n) {
	return e.map((e, r) => r === t ? n : e);
}
function a(e, t) {
	return e.filter((e, n) => n !== t);
}
function o(e, t, n) {
	if (n < 0 || n >= e.length) return e;
	let r = [...e], [i] = r.splice(t, 1);
	return r.splice(n, 0, i), r;
}
function s(e, t, n) {
	let i = e[t], a = n ? n(i) : Array.isArray(i) ? [...i] : r(i) ? { ...i } : i, o = [...e];
	return o.splice(t + 1, 0, a), o;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-size.js
var c = {
	xs: "h-7 px-1.5 text-xs",
	sm: "h-8 px-2 text-xs",
	md: "h-9 px-2 text-sm",
	lg: "h-10 px-3 text-base",
	xl: "h-11 px-3.5 text-lg"
}, l = {
	xs: "text-xs",
	sm: "text-xs",
	md: "text-sm",
	lg: "text-base",
	xl: "text-lg"
}, u = {
	xs: "h-7",
	sm: "h-8",
	md: "h-9",
	lg: "h-10",
	xl: "h-11"
}, d = {
	xs: "min-h-7",
	sm: "min-h-8",
	md: "min-h-9",
	lg: "min-h-10",
	xl: "min-h-11"
}, f = {
	xs: "gap-1",
	sm: "gap-1.5",
	md: "gap-2.5",
	lg: "gap-4",
	xl: "gap-4"
}, p = {
	xs: "gap-0.5",
	sm: "gap-1",
	md: "gap-1.5",
	lg: "gap-2",
	xl: "gap-2"
}, m = {
	xs: "gap-1",
	sm: "gap-1",
	md: "gap-1.5",
	lg: "gap-2",
	xl: "gap-2"
}, h = e();
function g({ onClear: e, clearLabel: r = "Clear value" }) {
	return /* @__PURE__ */ (0, h.jsx)("button", {
		type: "button",
		"aria-label": r,
		title: r,
		className: "inline-flex size-6 shrink-0 items-center justify-center rounded text-muted-foreground hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
		onMouseDown: (e) => e.preventDefault(),
		onClick: () => {
			if (!e) throw Error("A clearable field requires onClear");
			e();
		},
		children: /* @__PURE__ */ (0, h.jsx)(n, {
			icon: t,
			className: "text-sm"
		})
	});
}
export { p as a, f as c, o as d, a as f, m as i, s as l, u as n, c as o, i as p, d as r, l as s, g as t, r as u };
