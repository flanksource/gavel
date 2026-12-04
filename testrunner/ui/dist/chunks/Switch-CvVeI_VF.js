import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { n as t, t as n } from "./jsx-runtime-x7lXiKn0.js";
import { a as r } from "./button-C_EhpA5z.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiCode2.js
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
		d: "M67.84 92.61L25.37 128l42.47 35.39a6 6 0 1 1-7.68 9.22l-48-40a6 6 0 0 1 0-9.22l48-40a6 6 0 0 1 7.68 9.22m176 30.78l-48-40a6 6 0 1 0-7.68 9.22L230.63 128l-42.47 35.39a6 6 0 1 0 7.68 9.22l48-40a6 6 0 0 0 0-9.22m-81.79-89a6 6 0 0 0-7.69 3.61l-64 176a6 6 0 0 0 3.64 7.64a6.2 6.2 0 0 0 2 .36a6 6 0 0 0 5.64-3.95l64-176a6 6 0 0 0-3.59-7.69Z"
	})
}), {
	__source: "ph:code-light",
	__viewBox: "0 0 256 256",
	__group: "files-code",
	__consumerName: "code-2",
	displayName: "UiCode2"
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
		d: "M216 40H40a16 16 0 0 0-16 16v144a16 16 0 0 0 16 16h176a16 16 0 0 0 16-16V56a16 16 0 0 0-16-16M92.8 145.6a8 8 0 1 1-9.6 12.8l-32-24a8 8 0 0 1 0-12.8l32-24a8 8 0 0 1 9.6 12.8L69.33 128Zm58.89-71.4l-32 112a8 8 0 1 1-15.38-4.4l32-112a8 8 0 0 1 15.38 4.4m53.11 60.2l-32 24a8 8 0 0 1-9.6-12.8l23.47-17.6l-23.47-17.6a8 8 0 1 1 9.6-12.8l32 24a8 8 0 0 1 0 12.8"
	})
}), {
	__source: "ph:code-fill",
	__viewBox: "0 0 256 256",
	__group: "files-code",
	__consumerName: "code-2",
	displayName: "UiCode2Filled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/Switch.js
function s({ checked: e, onChange: t, disabled: n, label: o, className: s, "aria-label": c, ...l }) {
	let u = (0, i.useId)(), d = /* @__PURE__ */ (0, a.jsx)("button", {
		...l,
		type: "button",
		role: "switch",
		"aria-checked": e,
		"aria-label": o ? void 0 : c,
		"aria-labelledby": o ? u : l["aria-labelledby"],
		disabled: n,
		onClick: () => t(!e),
		className: r("inline-flex shrink-0 items-center rounded-full px-0.5 transition-colors", "h-5 w-9 density-compact:h-4 density-compact:w-7 density-spacious:h-6 density-spacious:w-11", "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2", "disabled:cursor-not-allowed disabled:opacity-50", e ? "justify-end bg-primary" : "justify-start bg-input", !o && s),
		children: /* @__PURE__ */ (0, a.jsx)("span", { className: r("pointer-events-none rounded-full bg-background shadow transition-all", "h-4 w-4 density-compact:h-3 density-compact:w-3 density-spacious:h-5 density-spacious:w-5") })
	});
	return o ? /* @__PURE__ */ (0, a.jsxs)("label", {
		className: r("inline-flex cursor-pointer items-center gap-density-2", s),
		children: [d, /* @__PURE__ */ (0, a.jsx)("span", {
			id: u,
			className: "text-sm text-foreground",
			children: o
		})]
	}) : d;
}
export { o as n, s as t };
