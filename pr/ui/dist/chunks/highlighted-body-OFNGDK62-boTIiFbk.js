import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { t as n } from "./jsx-runtime-C0KsAkZQ.js";
import { n as r, r as i, t as a } from "./dist-0I_YyV46.js";
// ../../../../../.local/share/pnpm/store/v11/links/@/streamdown/2.5.0/88a8b813b533c14dd557bd74e89410e10474fd5d36a5e1d9b6b64ec56928fbca/node_modules/streamdown/dist/highlighted-body-OFNGDK62.js
var o = /* @__PURE__ */ e(t(), 1), s = /* @__PURE__ */ e(n(), 1), c = ({ code: e, language: t, raw: n, className: c, startLine: l, lineNumbers: u, ...d }) => {
	let { shikiTheme: f } = (0, o.useContext)(i), p = r(), [m, h] = (0, o.useState)(n);
	return (0, o.useEffect)(() => {
		if (!p) {
			h(n);
			return;
		}
		let r = p.highlight({
			code: e,
			language: t,
			themes: f
		}, (e) => {
			h(e);
		});
		r && h(r);
	}, [
		e,
		t,
		f,
		p,
		n
	]), (0, s.jsx)(a, {
		className: c,
		language: t,
		lineNumbers: u,
		result: m,
		startLine: l,
		...d
	});
};
export { c as HighlightedCodeBlockBody };
