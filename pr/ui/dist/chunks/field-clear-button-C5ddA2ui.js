import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./jsx-runtime-C0KsAkZQ.js";
import { r as n, t as r } from "./UiClose-BzvHrl_N.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/lib/collections.js
function i(e) {
	return typeof e == "object" && !!e && !Array.isArray(e);
}
function a(e, t, n) {
	return e.map((e, r) => r === t ? n : e);
}
function o(e, t) {
	return e.filter((e, n) => n !== t);
}
function s(e, t, n) {
	if (n < 0 || n >= e.length) return e;
	let r = [...e], [i] = r.splice(t, 1);
	return r.splice(n, 0, i), r;
}
function c(e, t, n) {
	let r = e[t], a = n ? n(r) : Array.isArray(r) ? [...r] : i(r) ? { ...r } : r, o = [...e];
	return o.splice(t + 1, 0, a), o;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/json-schema-form-size.js
var l = {
	xs: "h-7 px-1.5 text-xs",
	sm: "h-8 px-2 text-xs",
	md: "h-9 px-2 text-sm",
	lg: "h-10 px-3 text-base",
	xl: "h-11 px-3.5 text-lg"
}, u = {
	xs: "text-xs",
	sm: "text-xs",
	md: "text-sm",
	lg: "text-base",
	xl: "text-lg"
}, d = {
	xs: "h-7",
	sm: "h-8",
	md: "h-9",
	lg: "h-10",
	xl: "h-11"
}, f = {
	xs: "min-h-7",
	sm: "min-h-8",
	md: "min-h-9",
	lg: "min-h-10",
	xl: "min-h-11"
}, p = {
	xs: "gap-1",
	sm: "gap-1.5",
	md: "gap-2.5",
	lg: "gap-4",
	xl: "gap-4"
}, m = {
	xs: "gap-0.5",
	sm: "gap-1",
	md: "gap-1.5",
	lg: "gap-2",
	xl: "gap-2"
}, h = {
	xs: "gap-1",
	sm: "gap-1",
	md: "gap-1.5",
	lg: "gap-2",
	xl: "gap-2"
}, g = /* @__PURE__ */ e(t(), 1);
function _({ onClear: e, clearLabel: t = "Clear value" }) {
	return /* @__PURE__ */ (0, g.jsx)("button", {
		type: "button",
		"aria-label": t,
		title: t,
		className: "inline-flex size-6 shrink-0 items-center justify-center rounded text-muted-foreground hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
		onMouseDown: (e) => e.preventDefault(),
		onClick: () => {
			if (!e) throw Error("A clearable field requires onClear");
			e();
		},
		children: /* @__PURE__ */ (0, g.jsx)(n, {
			icon: r,
			className: "text-sm"
		})
	});
}
export { m as a, p as c, s as d, o as f, h as i, c as l, d as n, l as o, a as p, f as r, u as s, _ as t, i as u };
