import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { t as n } from "./jsx-runtime-C0KsAkZQ.js";
import { o as r } from "./button-n0Hr0htD.js";
import { A as i, F as a, L as o, N as s, ft as c, j as l, k as u } from "./Tabs-CEM8BBl5.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/NamespacePicker.js
var d = /* @__PURE__ */ e(t(), 1), f = /* @__PURE__ */ e(n(), 1);
function p({ value: e, onChange: t, loadNamespaces: n, strict: r = !1, placeholder: i = "Select namespace…", className: a }) {
	let [o, s] = (0, d.useState)([]), [l, u] = (0, d.useState)(!1);
	(0, d.useEffect)(() => {
		let e = !1;
		return u(!0), n().then((t) => {
			e || s(t);
		}).finally(() => {
			e || u(!1);
		}), () => {
			e = !0;
		};
	}, [n]);
	let p = (0, d.useMemo)(() => {
		let t = o.map((e) => ({
			value: e,
			label: e
		}));
		return e && !o.includes(e) ? [{
			value: e,
			label: e
		}, ...t] : t;
	}, [o, e]), m = (0, d.useMemo)(() => r && !!e && !l && !o.includes(e), [
		r,
		e,
		l,
		o
	]);
	return /* @__PURE__ */ (0, f.jsx)(c, {
		options: p,
		value: e,
		onChange: t,
		ariaLabel: "Namespace",
		allowCustomValue: !0,
		loading: l,
		invalid: m,
		placeholder: i,
		...a ? { className: a } : {}
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/DaemonSetIcon.js
function m({ className: e, title: t, "aria-label": n }) {
	return /* @__PURE__ */ (0, f.jsx)(o, {
		...e === void 0 ? {} : { className: e },
		...t === void 0 ? {} : { title: t },
		...n === void 0 ? {} : { "aria-label": n }
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/workload-picker-utils.js
var h = {
	service: {
		label: "Service",
		Icon: s
	},
	ingress: {
		label: "Ingress",
		Icon: i
	},
	pod: {
		label: "Pod",
		Icon: l
	},
	deployment: {
		label: "Deployment",
		Icon: u
	},
	statefulset: {
		label: "StatefulSet",
		Icon: a
	},
	daemonset: {
		label: "DaemonSet",
		Icon: m
	}
}, g = [
	"service",
	"ingress",
	"pod",
	"deployment",
	"statefulset",
	"daemonset"
];
function _(e, t) {
	return e === "ingress" ? t.hosts?.[0] : void 0;
}
function v(e, t) {
	return _(e, t) ?? t.name;
}
var y = new Set(g);
function b(e) {
	return e ? `${e}/` : "";
}
function x(e, t, n) {
	let r = v(t, n), i = n.namespace ?? e;
	return i ? `${i}/${t}/${r}` : `${t}/${r}`;
}
function S(e) {
	let t = e.split("/"), n = t.at(-1), r = t.at(-2);
	if (n != null && r != null && y.has(r)) {
		let e = t.slice(0, -2).join("/"), i = {
			kind: r,
			name: n
		};
		return e && (i.namespace = e), i;
	}
	return n === "" && t.length === 2 && t[0] ? {
		namespace: t[0],
		name: ""
	} : { name: e };
}
function C(e, t, n) {
	let r = /* @__PURE__ */ new Set(), i = /* @__PURE__ */ new Set();
	for (let a of n) for (let n of t[a] ?? []) r.add(x(e, a, n)), i.add(v(a, n));
	return {
		keys: r,
		names: i
	};
}
function w(e, t) {
	return (t ? S(t).kind : void 0) ?? e[0] ?? "service";
}
function T(e, t, n, r) {
	let i = [];
	for (let r of n) {
		let n = h[r], a = n.Icon;
		for (let o of t[r] ?? []) {
			let t = _(r, o);
			i.push({
				value: x(e, r, o),
				label: t ? `${t} (${o.name})` : o.name,
				group: n.label,
				icon: /* @__PURE__ */ (0, f.jsx)(a, { className: "h-4 w-4" })
			});
		}
	}
	if (r && !i.some((e) => e.value === r)) {
		let e = S(r), t = h[e.kind ?? n[0] ?? "service"].Icon;
		return [{
			value: r,
			label: e.name,
			icon: /* @__PURE__ */ (0, f.jsx)(t, { className: "h-4 w-4" })
		}, ...i];
	}
	return i;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/WorkloadPicker.js
function E({ value: e, onChange: t, loadWorkloads: n, namespace: i, allowNamespaceSelection: a = !1, loadNamespaces: o, onNamespaceChange: s, kinds: l = g, strict: u = !1, allowCustomValue: m = !0, collapseSingleOption: _ = !1, disabled: v = !1, placeholder: y = "Select workload / service…", className: x }) {
	let E = e ? S(e).namespace : void 0, [D, O] = (0, d.useState)(E ?? i ?? ""), [k, A] = (0, d.useState)({}), [j, M] = (0, d.useState)(!1), N = (0, d.useRef)(i), P = a ? D || void 0 : i;
	(0, d.useEffect)(() => {
		if (!a || !e) return;
		let t = S(e).namespace;
		t && O(t);
	}, [a, e]), (0, d.useEffect)(() => {
		a && N.current !== i && (N.current = i, e || O(i ?? ""));
	}, [
		a,
		i,
		e
	]);
	let F = l.join(",");
	(0, d.useEffect)(() => {
		if (a && !P) {
			A({}), M(!1);
			return;
		}
		let e = !1;
		return M(!0), (P ? n(l, P) : n(l)).then((t) => {
			e || A(t);
		}).finally(() => {
			e || M(!1);
		}), () => {
			e = !0;
		};
	}, [
		a,
		P,
		n,
		F
	]);
	let I = e && S(e).name ? e : "", L = (0, d.useMemo)(() => T(P, k, l, I), [
		P,
		k,
		l,
		I
	]), R = (0, d.useMemo)(() => {
		if (!u || !I || j) return !1;
		let { keys: e, names: t } = C(P, k, l);
		return !e.has(I) && !t.has(I);
	}, [
		u,
		I,
		j,
		P,
		k,
		l
	]), z = h[w(l, I)], B = z.Icon, V = _ && !j && L.length === 1 && (!I || I === L[0].value) ? L[0] : void 0, H = /* @__PURE__ */ (0, f.jsxs)("div", {
		className: r("flex items-center gap-2", a ? "min-w-0 flex-1" : x),
		children: [/* @__PURE__ */ (0, f.jsx)(B, {
			className: "h-4 w-4 shrink-0 text-muted-foreground",
			title: z.label,
			"aria-label": z.label
		}), /* @__PURE__ */ (0, f.jsx)("div", {
			className: "min-w-0 flex-1",
			children: V ? /* @__PURE__ */ (0, f.jsx)("span", {
				className: "block truncate text-sm text-foreground",
				title: V.label,
				"aria-label": "Workload",
				children: V.label
			}) : /* @__PURE__ */ (0, f.jsx)(c, {
				options: L,
				value: I,
				onChange: (e) => t(e || (a ? b(P) : "")),
				ariaLabel: "Workload",
				allowCustomValue: m,
				loading: j,
				invalid: R,
				disabled: v,
				placeholder: y
			})
		})]
	});
	if (!a) return H;
	if (!o) throw Error("WorkloadPicker namespace selection requires loadNamespaces");
	return /* @__PURE__ */ (0, f.jsxs)("div", {
		className: r("flex w-full min-w-0 flex-nowrap items-center gap-density-2", x),
		children: [/* @__PURE__ */ (0, f.jsx)(p, {
			className: "min-w-0 shrink grow-0 basis-28",
			value: D,
			onChange: (e) => {
				O(e), A({}), s?.(e || void 0), t(b(e));
			},
			loadNamespaces: o,
			strict: !0
		}), H]
	});
}
export { p as i, S as n, x as r, E as t };
