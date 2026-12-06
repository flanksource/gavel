import { t as e } from "./jsx-runtime-x7lXiKn0.js";
import { t } from "./TabButton-CgBdXdFR.js";
import { a as n } from "./button-C_EhpA5z.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/layout/Tabs.js
var r = e();
function i({ tabs: e, value: i, onChange: a, variant: o = "underline", className: s }) {
	return /* @__PURE__ */ (0, r.jsx)("div", {
		role: "tablist",
		className: n("flex items-center gap-density-1", o === "underline" && "border-b border-border", s),
		children: e.map((e) => /* @__PURE__ */ (0, r.jsx)(t, {
			active: e.id === i,
			onClick: () => {
				e.disabled || a(e.id);
			},
			label: e.label,
			variant: o,
			...e.icon === void 0 ? {} : { icon: e.icon },
			...e.count === void 0 ? {} : { count: e.count },
			...e.countColor === void 0 ? {} : { countColor: e.countColor },
			...e.disabled ? { className: "opacity-50 pointer-events-none" } : {}
		}, e.id))
	});
}
export { i as t };
