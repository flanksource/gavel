import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { t as n } from "./jsx-runtime-C0KsAkZQ.js";
import { t as r } from "./use-monaco-worker-0kCoCbwg.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/monaco/MonacoProvider.js
var i = /* @__PURE__ */ e(t(), 1), a = /* @__PURE__ */ e(n(), 1);
function o({ getWorker: e, children: t }) {
	return (0, i.useEffect)(() => {
		let t = globalThis, n = t.MonacoEnvironment;
		return t.MonacoEnvironment = {
			...n,
			getWorker: (t, n) => e(n)
		}, () => {
			n ? t.MonacoEnvironment = n : delete t.MonacoEnvironment;
		};
	}, [e]), /* @__PURE__ */ (0, a.jsx)(r.Provider, {
		value: e,
		children: t
	});
}
export { o as t };
