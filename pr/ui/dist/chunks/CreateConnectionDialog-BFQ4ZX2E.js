import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { t as n } from "./jsx-runtime-C0KsAkZQ.js";
import { r } from "./UiClose-BzvHrl_N.js";
import { _ as i, v as a, y as o } from "./duration-BPtOHqa1.js";
import { u as s } from "./field-clear-button-C5ddA2ui.js";
import { n as c } from "./SegmentedControl-DrPy82tQ.js";
import { n as l } from "./apiClient-CayhE112.js";
import { a as u, c as d, n as f, o as p, r as m, s as h, t as g } from "./connectionTestButton-BWe5WdG_.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/CreateConnectionDialog.js
var _ = /* @__PURE__ */ e(t(), 1), v = /* @__PURE__ */ e(n(), 1);
function y({ apiBase: e, type: t, initialValue: n, existing: y, fetcher: b = h, onClose: x, onCreated: S }) {
	let C = (0, _.useMemo)(() => l({ baseUrl: e }), [e]), w = p(C), { extensions: T, error: E } = u({
		apiBase: e,
		schema: w.data,
		fetcher: b
	}), D = (0, _.useMemo)(() => w.data ? o(w.data) : void 0, [w.data]), O = (0, _.useMemo)(() => ({
		...t ? { type: t } : {},
		...n
	}), [t, n]), k = (0, _.useMemo)(() => new Set(y), [y]), A = (0, _.useCallback)((e) => {
		let t = typeof e.name == "string" ? e.name.trim() : "", n = typeof e.namespace == "string" ? e.namespace : "";
		if (t && k.has(i({
			name: t,
			namespace: n
		}))) return `A connection named “${t}” already exists in ${n || "the default namespace"}.`;
	}, [k]), j = (0, _.useCallback)((t) => {
		let n = t.parsed;
		if (!s(n) || typeof n.name != "string" || n.name === "") throw Error(`POST ${e}/connection did not return the created connection (expected an object with a name)`);
		S(i({
			name: n.name,
			...typeof n.namespace == "string" ? { namespace: n.namespace } : {}
		}));
	}, [e, S]);
	return E ? /* @__PURE__ */ (0, v.jsx)(c, {
		open: !0,
		onClose: x,
		title: "New connection",
		size: "2xl",
		children: /* @__PURE__ */ (0, v.jsx)("div", {
			className: m,
			children: E
		})
	}) : /* @__PURE__ */ (0, v.jsx)(f, {
		apiBase: e,
		client: C,
		action: d,
		initialValue: O,
		submitLabel: "Create and select",
		extensions: T,
		...t ? { hiddenKeys: ["type"] } : {},
		submitBlocker: A,
		footerActions: ({ value: t, canSubmit: n }) => /* @__PURE__ */ (0, v.jsx)(g, {
			apiBase: e,
			value: t,
			canSubmit: n
		}),
		title: ({ value: e }) => {
			let t = typeof e?.type == "string" && e.type ? e.type : void 0;
			return /* @__PURE__ */ (0, v.jsxs)("span", {
				className: "flex items-center gap-2",
				children: [t && /* @__PURE__ */ (0, v.jsx)(r, {
					name: D?.icons[t] ?? t,
					className: "text-base"
				}), t ? `New ${a(t, D?.labels)} connection` : "New connection"]
			});
		},
		onClose: x,
		onSaved: j
	});
}
export { y as CreateConnectionDialog };
