import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { n as t, r as n } from "./ErrorDetails-B4m_whN0.js";
import { t as r } from "./jsx-runtime-C0KsAkZQ.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/ActionError.js
var i = /* @__PURE__ */ e(r(), 1);
function a({ error: e, title: r = "Error", context: a = [], actions: o, className: s }) {
	let c = n(e) ?? {
		message: String(e),
		context: []
	};
	return /* @__PURE__ */ (0, i.jsx)("div", {
		role: "alert",
		className: s,
		children: /* @__PURE__ */ (0, i.jsx)(t, {
			title: r,
			diagnostics: {
				...c,
				context: [...a, ...c.context]
			},
			...o ? { actions: o } : {}
		})
	});
}
export { a as t };
