import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { n as t, t as n } from "./jsx-runtime-x7lXiKn0.js";
import { n as r, r as i, t as a } from "./dist-Wh3q2MCl.js";
// ../../../../../.local/share/pnpm/store/v11/links/@/streamdown/2.5.0/88a8b813b533c14dd557bd74e89410e10474fd5d36a5e1d9b6b64ec56928fbca/node_modules/streamdown/dist/highlighted-body-OFNGDK62.js
var o = /* @__PURE__ */ e(t(), 1), s = n(), c = ({ code: e, language: t, raw: n, className: c, startLine: l, lineNumbers: u, ...d }) => {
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
