import { t as e } from "./rolldown-runtime-DUcC5eAW.js";
// ../../../../../.local/share/pnpm/store/v11/links/@/react/19.2.7/1d5a89882e9775e2954534b1e9b323795c13ac9641df06666ce56e81814da42e/node_modules/react/cjs/react-jsx-runtime.production.js
var t = /* @__PURE__ */ e(((e) => {
	var t = Symbol.for("react.transitional.element"), n = Symbol.for("react.fragment");
	function r(e, n, r) {
		var i = null;
		if (r !== void 0 && (i = "" + r), n.key !== void 0 && (i = "" + n.key), "key" in n) for (var a in r = {}, n) a !== "key" && (r[a] = n[a]);
		else r = n;
		return n = r.ref, {
			$$typeof: t,
			type: e,
			key: i,
			ref: n === void 0 ? null : n,
			props: r
		};
	}
	e.Fragment = n, e.jsx = r, e.jsxs = r;
})), n = /* @__PURE__ */ e(((e, n) => {
	n.exports = t();
}));
export { n as t };
