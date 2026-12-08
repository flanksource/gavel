import { a as e, i as t, n, r, t as i } from "./rolldown-runtime-DUcC5eAW.js";
import { t as a } from "./react-BYqkIS_q.js";
import { l as o } from "./ErrorDetails-B4m_whN0.js";
import { t as s } from "./jsx-runtime-C0KsAkZQ.js";
import { n as c } from "./UiClose-BzvHrl_N.js";
import { F as l, I as u, N as d, P as f, R as p, U as m, o as h, p as g, s as _, z as v } from "./duration-BPtOHqa1.js";
import { u as y } from "./field-clear-button-C5ddA2ui.js";
import { o as b, t as x } from "./button-n0Hr0htD.js";
import { B as S, Tt as C, Ut as w, Xt as T, _t as E, b as D, ft as O, mt as k, ot as A, t as j, ut as M } from "./Tabs-B3bnT8VR.js";
import { d as N, n as P, t as F } from "./SegmentedControl-DrPy82tQ.js";
import { C as I, S as L, c as R, d as ee, w as z } from "./apiClient-CayhE112.js";
import { i as te, n as B, r as V, t as H } from "./UiHardDrive-Cm6k9LrX.js";
import { I as U } from "./Callout-CL0N7qa0.js";
import { i as ne, n as re, r as ie, t as ae } from "./WorkloadPicker-CX-m6-8L.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/ConnectionLoggingPolicy.model.js
var W = /* @__PURE__ */ e(a(), 1), G = /* @__PURE__ */ e(s(), 1), oe = o(), K = [
	"off",
	"error",
	"warn",
	"info",
	"debug",
	"trace",
	"trace1",
	"trace2",
	"trace3",
	"trace4"
];
new Map(K.map((e, t) => [e, t]));
var q = /^([0-9]+(?:\.[0-9]+)?)(ms|s|m|h)$/;
function se(e) {
	if (!e || typeof e != "object") return !1;
	let t = e;
	return (t.family === "generic" || t.family === "sql" || t.family === "http") && typeof t.slowThreshold == "string" && q.test(t.slowThreshold.trim()) && typeof t.thresholdLabel == "string" && Array.isArray(t.events) && t.events.every((e) => e && typeof e.event == "string" && typeof e.property == "string" && typeof e.label == "string" && typeof e.description == "string" && typeof e.default == "string" && Array.isArray(e.captures) && e.captures.every((e) => typeof e == "string") && !!e.example && typeof e.example == "object" && !Array.isArray(e.example) && typeof e.prettyExample == "string" && K.includes(e.default));
}
function J(e, t) {
	let n = t[e.property];
	return K.includes(n) ? n : e.default;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiK8sEndpoint.js
var ce = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, G.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "6 5.5 21 21",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, G.jsx)("path", {
		fill: "currentColor",
		fillRule: "evenodd",
		d: "M6.574 19.668h5.317v3.73H6.574Zm7.258 0h5.316v3.73h-5.316Zm7.254 0h5.32v3.73h-5.32ZM12.277 8.602h8.426v3.73h-8.426Z"
	}), /* @__PURE__ */ (0, G.jsx)("path", {
		fill: "currentColor",
		d: "m13.313 13.191.84.844-3.762 3.762-.84-.844Zm-4.438 5.297.477-1.808.476-1.805 1.328 1.316 1.324 1.313-1.8.492Zm9.992-5.297-.844.844 3.762 3.762.844-.844Zm4.434 5.297-.477-1.808-.476-1.805-1.325 1.316-1.328 1.313 1.805.492Zm-6.371-4.972-1.192-.004-.031 4.11 1.191.007Zm-.653 5.668.953-1.606.95-1.61-3.735-.038.914 1.629Z"
	})]
}), {
	__source: "incumbent",
	__viewBox: "6 5.5 21 21",
	__group: "kubernetes",
	__consumerName: "k8s-endpoint",
	displayName: "UiK8sEndpoint"
}), le = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, G.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "5.5 6.5 22 22",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, G.jsx)("path", {
		fill: "currentColor",
		d: "M21.512 23.446h-4.153L8.363 12.191H5.762V8.508h4.23l9.004 11.254h2.516v-2.914l5.707 4.754-5.707 4.757Zm-4.528-8.691 2.012-2.516h2.516v2.914l5.707-4.754-5.707-4.757v2.914h-4.153l-2.664 3.332Zm-6.578 2.492L8.363 19.81H5.762v3.683h4.23l2.703-3.379Z"
	})
}), {
	__source: "incumbent",
	__viewBox: "5.5 6.5 22 22",
	__group: "kubernetes",
	__consumerName: "k8s-ingress",
	displayName: "UiK8sIngress"
}), ue = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, G.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "7 6.5 19 19",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, G.jsx)("path", {
		fill: "currentColor",
		fillRule: "evenodd",
		d: "m9.867 11.363 6.621-1.922 6.621 1.922-6.62 1.918Zm0 .735v7.043l6.168 3.418.031-8.618Zm13.242 0v7.043l-6.168 3.418-.03-8.618Z"
	})
}), {
	__source: "incumbent",
	__viewBox: "7 6.5 19 19",
	__group: "kubernetes",
	__consumerName: "k8s-pod",
	displayName: "UiK8sPod"
}), de = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, G.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "6 5.5 21 21",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, G.jsx)("path", {
		fill: "currentColor",
		fillRule: "evenodd",
		d: "M6.574 19.668h5.317v3.73H6.574Zm7.258 0h5.316v3.73h-5.316Zm7.254 0h5.32v3.73h-5.32ZM12.277 8.602h8.426v3.73h-8.426Z"
	}), /* @__PURE__ */ (0, G.jsx)("path", {
		fill: "none",
		stroke: "currentColor",
		strokeLinejoin: "round",
		strokeWidth: "1.2",
		d: "M16.488 12.332V16H9.234v3.664M16.488 16h7.254v3.664M16.488 16v3.664"
	})]
}), {
	__source: "incumbent",
	__viewBox: "6 5.5 21 21",
	__group: "kubernetes",
	__consumerName: "k8s-service",
	displayName: "UiK8sService"
}), fe = [
	80,
	443,
	8080
];
function pe(e, t = fe) {
	if (!e?.length) return;
	let n = new Set(e.map((e) => e.number)), r = t.find((e) => n.has(e));
	return String(r ?? e[0].number);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/EndpointSelector.model.js
var me = {
	svc: "service",
	ip: "cluster-ip",
	proxy: "api-proxy",
	host: "ingress",
	portforward: "port-forward"
}, he = Object.fromEntries(Object.entries(me).map(([e, t]) => [t, e])), ge = /^([a-z]+):\/\/([^/:?#]*)(?::(\d+))?([^?#]*)(?:\?(.+))?$/;
function _e(e) {
	return /^\d+$/.test(e) && Number(e) >= 1 && Number(e) <= 65535;
}
function ve(e, t, n) {
	let r = t.indexOf("."), i = r >= 0 ? t.slice(0, r) : t, a = r >= 0 ? t.slice(r + 1) : "";
	if (i) return {
		kind: e === "ingress" ? "ingress" : e === "port-forward" && new URLSearchParams(n).get("kind") === "deployment" ? "deployment" : "service",
		name: i,
		...a ? { namespace: a } : {}
	};
}
function ye(e) {
	let t = ge.exec(e);
	if (!t) return;
	let [, n = "", r = "", i = "", a = "", o = ""] = t, s = me[n];
	if (!s || i && !_e(i) || s === "port-forward" && (new URLSearchParams(o).has("selector") || ![
		"",
		"service",
		"deployment"
	].includes(new URLSearchParams(o).get("kind") ?? ""))) return;
	let c = ve(s, r, o);
	if (c) return {
		mode: s,
		target: c,
		...i ? { port: i } : {},
		...a ? { path: a } : {}
	};
}
function be(e) {
	if (typeof e == "string" && e !== "") return ye(e) ?? {
		mode: "url",
		source: B(e)
	};
}
function xe(e) {
	if (!e.name) throw Error("Endpoint workload mode requires a workload name");
	return e.namespace ? `${e.name}.${e.namespace}` : e.name;
}
function Se(e) {
	if (e.mode === "ingress" && e.target.kind !== "ingress") throw Error("Ingress endpoint mode requires an ingress target");
	if (e.mode !== "ingress" && e.mode !== "port-forward" && e.target.kind !== "service") throw Error(`${e.mode} endpoint mode requires a service target`);
	if (e.mode === "port-forward" && !["service", "deployment"].includes(e.target.kind)) throw Error("Port-forward endpoint mode requires a service or deployment target");
	if (e.port && !_e(e.port)) throw Error(`Endpoint port "${e.port}" must be between 1 and 65535`);
	if (e.path && !e.path.startsWith("/")) throw Error(`Endpoint path "${e.path}" must start with /`);
}
function Ce(e) {
	return e === void 0 || e.mode === "url" && V(e.source) === "";
}
function we(e) {
	if (!e) return "";
	if (e.mode === "url") return V(e.source);
	Se(e);
	let t = he[e.mode], n = e.port ? `:${e.port}` : "", r = e.path ?? "", i = e.mode === "port-forward" && e.target.kind === "deployment" ? "?kind=deployment" : "";
	return `${t}://${xe(e.target)}${n}${r}${i}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/EndpointSelector.js
var Te = {
	url: "URL",
	service: "Service",
	"cluster-ip": "Cluster IP",
	"api-proxy": "API proxy",
	ingress: "Ingress",
	"port-forward": "Port-forward"
}, Ee = {
	url: v,
	service: de,
	"cluster-ip": ce,
	"api-proxy": L,
	ingress: le,
	"port-forward": ue
}, De = {
	service: ["service"],
	"cluster-ip": ["service"],
	"api-proxy": ["service"],
	ingress: ["ingress"],
	"port-forward": ["service", "deployment"]
}, Oe = "col-span-2 max-w-full min-w-0 @min-[40rem]/endpoint:col-span-1", ke = "max-w-full min-w-0 w-full", Ae = "max-w-full min-w-0 w-full", je = "col-span-2 max-w-full min-w-0 @min-[40rem]/endpoint:col-span-3 @min-[56rem]/endpoint:col-span-1";
function Y(e) {
	return e !== void 0 && e.mode !== "url";
}
function Me(e, t) {
	return e.kind !== t.kind || e.namespace !== t.namespace ? !1 : e.kind === "ingress" && t.kind === "ingress" ? e.name === t.name && e.host === t.host : e.name === t.name;
}
function Ne(e, t, n) {
	return e.kind === "ingress" ? ie(e.namespace ?? t, e.kind, {
		name: e.name,
		hosts: [e.host ?? n?.hosts?.[0] ?? e.name]
	}) : ie(e.namespace ?? t, e.kind, { name: e.name });
}
function Pe(e, t, n) {
	return e[t]?.find((e) => t === "ingress" ? e.hosts?.[0] === n : e.name === n);
}
function Fe(e) {
	return (e?.ports ?? []).map((e) => ({
		value: String(e.number),
		label: e.name ? `${e.name} (${e.number})` : String(e.number)
	}));
}
var Ie = {
	http: "80",
	https: "443"
};
function Le(e) {
	if (!/^\d+$/.test(e)) return !1;
	let t = Number(e);
	return t >= 1 && t <= 65535;
}
function Re({ value: e, onChange: t, namespace: n, modes: r, defaultMode: i, loadWorkloads: a, allowNamespaceSelection: o = !1, loadNamespaces: s, onNamespaceChange: l, urlSelector: u, modeKinds: d, defaults: f, preferredPorts: p = fe, schemes: h, allowCustomScheme: g = !0, allowCustomPort: _ = !1, showScheme: v = !1, showPath: y = !1, showIngressPort: x = !1, extraMode: S, className: C }) {
	let w = i ?? r[0];
	if (!w || !r.includes(w)) throw Error("EndpointSelector requires a default mode included in modes");
	if (S && r.includes(S.id)) throw Error(`EndpointSelector extra mode "${S.id}" collides with a built-in mode`);
	if (e && !r.includes(e.mode)) throw Error(`EndpointSelector value mode "${e.mode}" is disabled`);
	if (o && !s) throw Error("EndpointSelector namespace selection requires loadNamespaces");
	let T = S?.id, [E, D] = (0, W.useState)(S?.active && Ce(e) ? S.id : e?.mode ?? w), [O, A] = (0, W.useState)({}), j = (0, W.useRef)({}), M = (0, W.useRef)(n), N = r.join(",");
	(0, W.useEffect)(() => {
		D((t) => t === T && Ce(e) ? t : e?.mode ?? (r.includes(t) ? t : w));
	}, [
		e,
		w,
		N,
		T
	]);
	let P = S !== void 0 && E === T, L = P ? "url" : E, R = (0, W.useMemo)(() => L === "url" ? [] : d?.[L] ?? De[L], [L, d]), ee = (0, W.useCallback)(async (e, t) => {
		let r = t ?? n;
		M.current !== r && (M.current = r, j.current = {}, A({}));
		let i = r ? await a(e, r) : await a(e), o = { ...i };
		return e.includes("ingress") && (o.ingress = (i.ingress ?? []).filter((e) => e.hosts?.[0])), M.current === r && (j.current = {
			...j.current,
			...o
		}, A(j.current)), o;
	}, [a, n]), z = (0, W.useMemo)(() => {
		if (!Y(e)) return;
		let t = e.target;
		return O[t.kind]?.find((e) => t.kind === "ingress" ? e.name === t.name || e.hosts?.[0] === t.host : e.name === t.name);
	}, [O, e]), B = (0, W.useMemo)(() => Fe(z), [z]), V = Y(e) ? e.port : void 0, H = V && z && B.length > 0 && !B.some((e) => e.value === V) ? `Port ${V} is not exposed by workload "${z.name}"` : void 0;
	(0, W.useEffect)(() => {
		if (!Y(e) || e.port || !z) return;
		let n = pe(z.ports, p);
		n && t({
			...e,
			port: n
		});
	}, [
		t,
		p,
		z,
		e
	]);
	let U = S?.label, ne = S?.icon, ie = (0, W.useMemo)(() => {
		let e = r.map((e) => ({
			id: e,
			label: Te[e],
			icon: Ee[e],
			iconClassName: "text-muted-foreground"
		}));
		if (T === void 0 || U === void 0) return e;
		let t = {
			id: T,
			label: U,
			...ne ? { icon: ne } : {},
			iconClassName: "text-muted-foreground"
		}, n = r.indexOf("url") + 1;
		return [
			...e.slice(0, n),
			t,
			...e.slice(n)
		];
	}, [
		r,
		T,
		U,
		ne
	]), oe = (n) => {
		if (n === T) {
			D(n), Ce(e) || t(void 0);
			return;
		}
		let r = n;
		D(r), r === "url" ? (l?.(void 0), e?.mode !== "url" && t(void 0)) : Y(e) && (d?.[r] ?? De[r]).includes(e.target.kind) ? t({
			...e,
			mode: r
		}) : t(void 0);
	}, K = (r) => {
		let i = r ? re(r) : void 0;
		if (!i || !i.name) {
			t(void 0);
			return;
		}
		let a = i.kind;
		if (!a || !R.includes(a)) throw Error(`EndpointSelector received unsupported workload key "${r}"`);
		let o = Pe(j.current, a, i.name);
		if (!o) throw Error(`EndpointSelector workload "${r}" was not loaded`);
		let s = i.namespace ?? n, c;
		if (a === "ingress") {
			let e = o.hosts?.[0];
			if (!e) throw Error(`Ingress "${o.name}" has no routable host`);
			c = {
				kind: a,
				name: o.name,
				host: e,
				...s ? { namespace: s } : {}
			};
		} else c = {
			kind: a,
			name: o.name,
			...s ? { namespace: s } : {}
		};
		let l = Y(e) ? e : void 0, u = Fe(o).map((e) => e.value), d = l?.port ?? "", m = d && (l && Me(l.target, c) || u.includes(d)) ? d : pe(o.ports, p) ?? (a === "ingress" ? void 0 : f?.port), h = {
			mode: L,
			target: c
		}, g = l?.scheme ?? f?.scheme, _ = l?.path ?? f?.path;
		g && (h.scheme = g), m && (h.port = m), _ && (h.path = _), t(h);
	}, q = (n, r) => {
		if (!Y(e)) return;
		let i = { ...e };
		r ? i[n] = r : delete i[n], t(i);
	}, se = Y(e) && e.mode === L ? Ne(e.target, n, z) : "", J = L !== "url" && (L !== "ingress" || x), ce = L === "ingress" && Y(e) && e.scheme ? Ie[e.scheme.toLowerCase()] : void 0;
	return /* @__PURE__ */ (0, G.jsxs)("div", {
		className: b("@container/endpoint space-y-density-2", C),
		children: [/* @__PURE__ */ (0, G.jsx)(F, {
			value: E,
			options: ie,
			onChange: oe,
			wrap: !0,
			"aria-label": "Endpoint access mode"
		}), P ? S.content : L === "url" ? (() => {
			if (!u) throw Error("EndpointSelector url mode requires urlSelector");
			return /* @__PURE__ */ (0, G.jsx)(te, {
				...u,
				value: e?.mode === "url" ? e.source : void 0,
				onChange: (e) => t(e ? {
					mode: "url",
					source: e
				} : void 0)
			});
		})() : /* @__PURE__ */ (0, G.jsx)("div", {
			className: "space-y-density-2",
			children: /* @__PURE__ */ (0, G.jsxs)("div", {
				className: "grid w-full max-w-full min-w-0 grid-cols-2 items-end gap-density-2 @min-[40rem]/endpoint:grid-cols-[minmax(14rem,1fr)_auto_auto] @min-[56rem]/endpoint:grid-cols-[minmax(14rem,1fr)_auto_auto_minmax(14rem,1fr)]",
				"data-slot": "endpoint-fields",
				children: [
					/* @__PURE__ */ (0, G.jsx)("div", {
						className: Oe,
						"data-slot": "endpoint-workload-field",
						children: /* @__PURE__ */ (0, G.jsx)(I, {
							label: "Workload",
							children: /* @__PURE__ */ (0, G.jsx)(ae, {
								value: se,
								onChange: K,
								loadWorkloads: ee,
								...n ? { namespace: n } : {},
								...o ? { allowNamespaceSelection: !0 } : {},
								...s ? { loadNamespaces: s } : {},
								...l ? { onNamespaceChange: l } : {},
								kinds: R,
								strict: !0,
								allowCustomValue: !1,
								placeholder: "Select workload…"
							})
						})
					}),
					v && /* @__PURE__ */ (0, G.jsx)("div", {
						className: ke,
						"data-slot": "endpoint-scheme-field",
						children: /* @__PURE__ */ (0, G.jsx)(I, {
							label: "Scheme",
							children: h?.length && !g ? /* @__PURE__ */ (0, G.jsx)(F, {
								value: Y(e) ? e.scheme ?? "" : "",
								options: h.map((e) => ({
									id: e,
									label: e
								})),
								onChange: (e) => q("scheme", e),
								"aria-label": "Scheme"
							}) : h?.length ? /* @__PURE__ */ (0, G.jsx)(k, {
								options: h.map((e) => ({
									value: e,
									label: e
								})),
								value: Y(e) ? e.scheme ?? "" : "",
								onChange: (e) => q("scheme", e),
								allowCustomValue: g,
								ariaLabel: "Scheme"
							}) : /* @__PURE__ */ (0, G.jsx)(m, {
								value: Y(e) ? e.scheme ?? "" : "",
								onChange: (e) => q("scheme", e),
								"aria-label": "Scheme"
							})
						})
					}),
					J && /* @__PURE__ */ (0, G.jsx)("div", {
						className: Ae,
						"data-slot": "endpoint-port-field",
						children: /* @__PURE__ */ (0, G.jsx)(I, {
							label: "Port",
							children: /* @__PURE__ */ (0, G.jsx)(k, {
								options: B,
								value: Y(e) ? e.port ?? "" : "",
								onChange: (e) => q("port", e),
								onNew: (e) => {
									if (!Le(e)) return null;
									if (!B.length || !z) return {
										value: e,
										label: e
									};
									let t = `Port ${e} is not exposed by workload "${z.name}"`;
									return {
										value: e,
										label: `Use ${e} — not exposed by ${z.name}`,
										selectedLabel: e,
										icon: /* @__PURE__ */ (0, G.jsx)(c, {
											className: "size-4 shrink-0 text-amber-600",
											title: t
										}),
										title: t
									};
								},
								onCreate: (e) => Le(e.value) ? e.value : null,
								prefix: H ? /* @__PURE__ */ (0, G.jsx)(c, {
									className: "size-4 shrink-0 text-amber-600",
									title: H
								}) : void 0,
								allowCustomValue: _,
								...ce ? { placeholder: ce } : {},
								ariaLabel: "Port"
							})
						})
					}),
					y && /* @__PURE__ */ (0, G.jsx)("div", {
						className: je,
						"data-slot": "endpoint-path-field",
						children: /* @__PURE__ */ (0, G.jsx)(I, {
							label: "Path",
							children: /* @__PURE__ */ (0, G.jsx)(m, {
								value: Y(e) ? e.path ?? "" : "",
								onChange: (e) => q("path", e),
								"aria-label": "Path",
								...Y(e) && e.path ? { title: e.path } : {}
							})
						})
					})
				]
			})
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/SecretFormField.js
function ze(e) {
	switch (e) {
		case "value": return {
			kind: "value",
			value: ""
		};
		case "onepassword": return {
			kind: "onepassword",
			ref: ""
		};
		case "serviceaccount": return {
			kind: "serviceaccount",
			name: ""
		};
		case "secret":
		case "configmap":
		case "helm": return {
			kind: e,
			name: "",
			key: ""
		};
		default: return;
	}
}
function Be({ raw: e, parsed: t, seeded: n, serialize: r, onChange: i }) {
	let a = typeof e == "string" ? e : "", [o, s] = (0, W.useState)(), c = (0, W.useRef)(a);
	(0, W.useEffect)(() => {
		a !== c.current && (c.current = a, s(void 0));
	}, [a]);
	let l = (0, W.useCallback)((e) => {
		s({ value: e });
		let t = r(e);
		c.current = t, i(t);
	}, [i, r]);
	return [o ? o.value : t ?? n, l];
}
function Ve({ field: e, namespace: t, allowWorkload: n, endpointExtraMode: r, loaders: i, secretSources: a, urlSources: o }) {
	let s = (0, W.useCallback)((e) => i.loadResources(e, t), [i, t]), c = (0, W.useCallback)((e, n) => i.loadKeyPreview(e, n, t), [i, t]), l = (0, W.useMemo)(() => i.loadHelmValues ? (e) => i.loadHelmValues(e, t) : void 0, [i, t]), u = (0, W.useCallback)(() => i.loadServiceAccounts(t), [i, t]), d = (0, W.useCallback)((e) => i.loadWorkloads(t, e), [i, t]), f = (0, W.useMemo)(() => ({
		loadVaults: i.loadOnePasswordVaults,
		loadItems: i.loadOnePasswordItems,
		loadFields: i.loadOnePasswordFields
	}), [i]), p = e.schema["x-clicky-default-source"], [m, h] = Be({
		raw: e.value,
		parsed: B(e.value),
		seeded: ze(p),
		serialize: V,
		onChange: e.onChange
	}), g = ze(p), [_, v] = Be({
		raw: e.value,
		parsed: be(e.value),
		seeded: g ? {
			mode: "url",
			source: g
		} : void 0,
		serialize: we,
		onChange: e.onChange
	});
	return n ? /* @__PURE__ */ (0, G.jsx)(Re, {
		value: _,
		onChange: v,
		namespace: t,
		modes: [
			"url",
			"service",
			"cluster-ip",
			"api-proxy",
			"ingress",
			"port-forward"
		],
		loadWorkloads: d,
		urlSelector: {
			loadResources: s,
			loadKeyPreview: c,
			...l ? { loadHelmValues: l } : {},
			loadServiceAccounts: u,
			onePassword: f,
			...o ? { sources: o } : {}
		},
		showPath: !0,
		showIngressPort: !0,
		allowCustomPort: !0,
		...r ? { extraMode: r } : {}
	}) : /* @__PURE__ */ (0, G.jsx)(te, {
		value: m,
		onChange: h,
		loadResources: s,
		loadKeyPreview: c,
		...l ? { loadHelmValues: l } : {},
		loadServiceAccounts: u,
		onePassword: f,
		...a ? { sources: a } : {}
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/UnitStepControls.js
function He({ label: e, suffix: t, decrease: n, increase: r, schemaReadOnly: i, onChange: a }) {
	let o = (0, W.useRef)(null), [s, c] = (0, W.useState)(i);
	return (0, W.useLayoutEffect)(() => {
		let e = o.current?.closest("[data-jsf-control]")?.querySelector("input[data-jsf-input]");
		c(i || e?.disabled === !0);
	}), s ? /* @__PURE__ */ (0, G.jsx)("span", {
		ref: o,
		children: t
	}) : /* @__PURE__ */ (0, G.jsxs)("span", {
		ref: o,
		className: "flex items-center gap-1",
		children: [
			t,
			/* @__PURE__ */ (0, G.jsx)(w, {
				icon: E,
				label: `Decrease ${e}`,
				className: "size-7",
				iconClassName: "text-base",
				disabled: n === null,
				onMouseDown: (e) => e.preventDefault(),
				...n === null ? {} : { onClick: () => a(n) }
			}),
			/* @__PURE__ */ (0, G.jsx)(w, {
				icon: T,
				label: `Increase ${e}`,
				className: "size-7",
				iconClassName: "text-base",
				disabled: r === null,
				onMouseDown: (e) => e.preventDefault(),
				...r === null ? {} : { onClick: () => a(r) }
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/unit-form-extension.js
var Ue = [
	{
		label: "",
		multiplier: 1n
	},
	{
		label: "K",
		multiplier: 1000n
	},
	{
		label: "M",
		multiplier: 1000000n
	},
	{
		label: "B",
		multiplier: 1000000000n
	},
	{
		label: "T",
		multiplier: 1000000000000n
	}
], We = [
	{
		label: "B",
		multiplier: 1n
	},
	{
		label: "KiB",
		multiplier: 1024n
	},
	{
		label: "MiB",
		multiplier: 1048576n
	},
	{
		label: "GiB",
		multiplier: 1073741824n
	},
	{
		label: "TiB",
		multiplier: 1099511627776n
	}
], Ge = (e) => e === "bytes" ? We : Ue;
function Ke(e) {
	return typeof e == "number" ? Number.isSafeInteger(e) && e > 0 ? String(e) : null : typeof e != "string" || !/^[1-9][0-9]*$/.test(e) ? null : e;
}
function qe(e, t) {
	let n = e / t, r = e % t;
	if (r === 0n) return String(n);
	let i = "";
	for (; r !== 0n && i.length < 3;) r *= 10n, i += String(r / t), r %= t;
	return r === 0n ? `${n}.${i}` : null;
}
function Je(e, t) {
	let n = Ke(e);
	if (n === null) return e;
	let r = BigInt(n);
	for (let e of Ge(t).toReversed()) {
		if (r < e.multiplier) continue;
		let t = qe(r, e.multiplier);
		if (t !== null) return `${t}${e.label}`;
	}
	return n;
}
function Ye(e, t) {
	if (e === "count") return Ue.find((e) => e.label.toLowerCase() === t.toLowerCase());
	let n = {
		"": "B",
		k: "KiB",
		kb: "KiB",
		m: "MiB",
		mb: "MiB",
		g: "GiB",
		gb: "GiB",
		t: "TiB",
		tb: "TiB"
	}[t.toLowerCase()] ?? t;
	return We.find((e) => e.label.toLowerCase() === n.toLowerCase());
}
function Xe(e, t) {
	let n = e.trim().replaceAll(",", "").replaceAll("_", "").match(/^(\d+(?:\.\d+)?|\.\d+)\s*([a-zA-Z]*)$/);
	if (!n) return null;
	let r = n[1], i = Ye(t, n[2] ?? "");
	if (!r || !i) return null;
	let [a, o = ""] = r.split("."), s = 10n ** BigInt(o.length), c = BigInt(`${a || "0"}${o}`) * i.multiplier;
	if (c % s !== 0n) return null;
	let l = c / s;
	return l > 0n ? String(l) : null;
}
function Ze(e) {
	let t = e.schema["x-clicky-unit"];
	return t === "count" || t === "bytes" ? t : null;
}
function Qe(e, t) {
	let n = Ke(e);
	if (n === null) return null;
	let r = BigInt(n), i = t === "increase" ? r * 2n : r / 2n;
	return i > 0n ? String(i) : null;
}
function $e() {
	return { pre: [(e) => {
		let t = Ze(e);
		return t ? {
			...e,
			value: Je(e.value, t),
			suffix: /* @__PURE__ */ (0, G.jsx)(He, {
				label: e.label,
				suffix: e.suffix,
				decrease: Qe(e.value, "decrease"),
				increase: Qe(e.value, "increase"),
				schemaReadOnly: e.readOnly === !0,
				onChange: e.onChange
			}),
			inputClassName: b(e.inputClassName, e.suffix ? "pr-28" : "pr-20"),
			onChange: (n) => {
				let r = typeof n == "string" ? n : String(n ?? "");
				e.onChange(Xe(r, t) ?? r);
			}
		} : e;
	}] };
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/LocalPathTree.js
function et({ entries: e, load: t, selected: n, onSelect: r, onRetry: i }) {
	let [a, o] = (0, W.useState)({}), [s, c] = (0, W.useState)(""), l = (0, W.useRef)(/* @__PURE__ */ new Set());
	(0, W.useEffect)(() => () => {
		for (let e of l.current) e.abort();
	}, []);
	let u = (e) => {
		!e.directory && !e.problem && r(e.path);
	};
	return /* @__PURE__ */ (0, G.jsx)(A, {
		roots: e,
		defaultOpen: () => !1,
		getKey: (e) => `${e.path}\u0000${s}`,
		getChildren: (e) => a[e.path],
		hasMoreChildren: (e) => e.directory && !e.problem && a[e.path] === void 0,
		loadChildren: async (e) => {
			let n = new AbortController();
			l.current.add(n);
			try {
				let r = await t(e.path, n.signal);
				return n.signal.throwIfAborted(), o((t) => ({
					...t,
					[e.path]: r.entries
				})), r.entries;
			} finally {
				l.current.delete(n);
			}
		},
		getAriaLabel: (e) => e.name,
		getSearchText: (e) => e.name,
		showSearch: !0,
		searchLabel: "Filter filenames",
		searchQuery: s,
		onSearchQueryChange: c,
		showControls: !1,
		empty: "No matching files in this folder.",
		selected: n ? {
			path: n,
			name: "",
			directory: !1
		} : null,
		onSelect: u,
		renderRow: ({ node: e, loading: t, error: n }) => /* @__PURE__ */ (0, G.jsxs)("div", {
			className: "flex min-w-0 flex-1 flex-wrap items-center gap-2",
			children: [
				/* @__PURE__ */ (0, G.jsxs)("button", {
					type: "button",
					className: "min-w-0 truncate text-left",
					disabled: !!e.problem,
					title: e.problem,
					onClick: e.directory ? void 0 : (t) => {
						t.stopPropagation(), u(e);
					},
					children: [e.name, e.directory ? "/" : ""]
				}),
				t && /* @__PURE__ */ (0, G.jsx)("span", {
					role: "status",
					children: "Loading…"
				}),
				(n != null || e.problem) && /* @__PURE__ */ (0, G.jsx)("span", {
					role: "alert",
					className: "text-destructive",
					children: n instanceof Error ? n.message : String(n ?? e.problem)
				}),
				n != null && /* @__PURE__ */ (0, G.jsx)(x, {
					type: "button",
					variant: "ghost",
					onClick: (t) => {
						t.stopPropagation(), i(e.path);
					},
					children: "Retry folder"
				})
			]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/LocalPathPicker.js
function tt({ open: e, onClose: t, onSelect: n, load: r, initialPath: i = "", accept: a = [] }) {
	let [o, s] = (0, W.useState)(i), [c, l] = (0, W.useState)(i), [u, d] = (0, W.useState)(), [f, p] = (0, W.useState)(""), [h, g] = (0, W.useState)(!1), [_, v] = (0, W.useState)(""), [y, b] = (0, W.useState)(!1), [S, C] = (0, W.useState)(!1), [w, T] = (0, W.useState)(0), E = a.map((e) => e.toLowerCase()).join("\0");
	(0, W.useEffect)(() => v(""), [
		y,
		S,
		E
	]);
	let D = async (e, t) => {
		let n = await r(e, t);
		return {
			...n,
			entries: n.entries.filter((e) => (y || !e.name.startsWith(".")) && (e.directory || S || a.length === 0 || a.some((t) => e.name.toLowerCase().endsWith(t.toLowerCase()))))
		};
	};
	(0, W.useEffect)(() => {
		e && (s(i), l(i), v(""));
	}, [e, i]), (0, W.useEffect)(() => {
		if (!e) return;
		let t = new AbortController();
		return g(!0), p(""), d(void 0), v(""), r(o, t.signal).then((e) => {
			t.signal.aborted || (d(e), l(e.path));
		}).catch((e) => {
			t.signal.aborted || p(e instanceof Error ? e.message : String(e));
		}).finally(() => {
			t.signal.aborted || g(!1);
		}), () => t.abort();
	}, [
		e,
		o,
		r,
		w
	]);
	let O = (e) => {
		s(e), T((e) => e + 1);
	};
	return /* @__PURE__ */ (0, G.jsx)(P, {
		open: e,
		onClose: t,
		title: "Choose a local file",
		size: "lg",
		footer: /* @__PURE__ */ (0, G.jsxs)(G.Fragment, { children: [/* @__PURE__ */ (0, G.jsx)(x, {
			type: "button",
			variant: "outline",
			onClick: t,
			children: "Cancel"
		}), /* @__PURE__ */ (0, G.jsx)(x, {
			type: "button",
			disabled: !_ || h || !!f,
			onClick: () => {
				n(_), t();
			},
			children: "Select file"
		})] }),
		children: /* @__PURE__ */ (0, G.jsxs)("div", {
			className: "space-y-3",
			children: [
				/* @__PURE__ */ (0, G.jsxs)("div", {
					className: "flex gap-2",
					children: [/* @__PURE__ */ (0, G.jsx)(m, {
						"aria-label": "Directory path",
						value: c,
						onChange: l,
						onKeyDown: (e) => {
							e.key === "Enter" && (e.preventDefault(), O(c));
						}
					}), /* @__PURE__ */ (0, G.jsx)(x, {
						type: "button",
						onClick: () => O(c),
						children: "Go"
					})]
				}),
				/* @__PURE__ */ (0, G.jsxs)("nav", {
					"aria-label": "Directory breadcrumbs",
					className: "flex flex-wrap gap-1",
					children: [/* @__PURE__ */ (0, G.jsx)(x, {
						type: "button",
						variant: "ghost",
						onClick: () => O("/"),
						children: "/"
					}), u?.path.split("/").filter(Boolean).map((e, t, n) => /* @__PURE__ */ (0, G.jsx)(x, {
						type: "button",
						variant: "ghost",
						onClick: () => O("/" + n.slice(0, t + 1).join("/")),
						children: e
					}, n.slice(0, t + 1).join("/")))]
				}),
				/* @__PURE__ */ (0, G.jsxs)("div", {
					className: "flex flex-wrap items-center gap-2",
					children: [
						/* @__PURE__ */ (0, G.jsx)(x, {
							type: "button",
							variant: "outline",
							disabled: !u || u.parent === u.path,
							onClick: () => u && O(u.parent),
							children: "Parent folder"
						}),
						/* @__PURE__ */ (0, G.jsxs)("label", { children: [
							/* @__PURE__ */ (0, G.jsx)("input", {
								type: "checkbox",
								checked: y,
								onChange: (e) => b(e.target.checked)
							}),
							" ",
							"Show hidden"
						] }),
						a.length > 0 && /* @__PURE__ */ (0, G.jsxs)("label", { children: [
							/* @__PURE__ */ (0, G.jsx)("input", {
								type: "checkbox",
								checked: S,
								onChange: (e) => C(e.target.checked)
							}),
							" ",
							"All files"
						] })
					]
				}),
				h && /* @__PURE__ */ (0, G.jsx)("p", {
					role: "status",
					children: "Loading files…"
				}),
				f && /* @__PURE__ */ (0, G.jsxs)("div", {
					role: "alert",
					children: [f, /* @__PURE__ */ (0, G.jsx)(x, {
						type: "button",
						onClick: () => T((e) => e + 1),
						children: "Retry"
					})]
				}),
				u && /* @__PURE__ */ (0, G.jsx)(et, {
					entries: u.entries.filter((e) => (y || !e.name.startsWith(".")) && (e.directory || S || a.length === 0 || a.some((t) => e.name.toLowerCase().endsWith(t.toLowerCase())))),
					load: D,
					selected: _,
					onSelect: v,
					onRetry: O
				}, JSON.stringify([
					u.path,
					w,
					y,
					S,
					E
				]))
			]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/local-path.js
function nt(e) {
	return [
		"localhost",
		"127.0.0.1",
		"[::1]",
		"::1"
	].includes(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiFileCog.js
var rt = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, G.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, G.jsxs)("g", {
		fill: "none",
		stroke: "currentColor",
		strokeLinecap: "round",
		strokeLinejoin: "round",
		strokeWidth: "2",
		children: [/* @__PURE__ */ (0, G.jsx)("path", { d: "M15 8a1 1 0 0 1-1-1V2a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8zm5 0v12a2 2 0 0 1-2 2h-4.182M3.305 19.53l.923-.382M4 10.592V4a2 2 0 0 1 2-2h8M4.228 16.852l-.924-.383m2.548-1.241l-.383-.923m.383 6.467l-.383.924m2.679-6.468l.383-.923m-.001 7.391l-.382-.924m1.625-3.92l.922-.383m-.922 2.679l.922.383" }), /* @__PURE__ */ (0, G.jsx)("circle", {
			cx: "7",
			cy: "18",
			r: "3"
		})]
	})
}), {
	__source: "lucide:file-cog",
	__viewBox: "0 0 24 24",
	__group: "ui-controls",
	__consumerName: "file-cog",
	displayName: "UiFileCog"
}), it = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, G.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, G.jsx)("path", {
		fill: "currentColor",
		d: "M232 114h-98V86h10a14 14 0 0 0 14-14V40a14 14 0 0 0-14-14h-32a14 14 0 0 0-14 14v32a14 14 0 0 0 14 14h10v28H24a6 6 0 0 0 0 12h34v36H48a14 14 0 0 0-14 14v32a14 14 0 0 0 14 14h32a14 14 0 0 0 14-14v-32a14 14 0 0 0-14-14H70v-36h116v36h-10a14 14 0 0 0-14 14v32a14 14 0 0 0 14 14h32a14 14 0 0 0 14-14v-32a14 14 0 0 0-14-14h-10v-36h34a6 6 0 0 0 0-12M110 72V40a2 2 0 0 1 2-2h32a2 2 0 0 1 2 2v32a2 2 0 0 1-2 2h-32a2 2 0 0 1-2-2M82 176v32a2 2 0 0 1-2 2H48a2 2 0 0 1-2-2v-32a2 2 0 0 1 2-2h32a2 2 0 0 1 2 2m128 0v32a2 2 0 0 1-2 2h-32a2 2 0 0 1-2-2v-32a2 2 0 0 1 2-2h32a2 2 0 0 1 2 2"
	})
}), {
	__source: "ph:network-light",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "network",
	displayName: "UiNetwork"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, G.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, G.jsx)("path", {
		fill: "currentColor",
		d: "M240 120a8 8 0 0 1-8 8h-32v32h8a16 16 0 0 1 16 16v32a16 16 0 0 1-16 16h-32a16 16 0 0 1-16-16v-32a16 16 0 0 1 16-16h8v-32H72v32h8a16 16 0 0 1 16 16v32a16 16 0 0 1-16 16H48a16 16 0 0 1-16-16v-32a16 16 0 0 1 16-16h8v-32H24a8 8 0 0 1 0-16h96V88h-8a16 16 0 0 1-16-16V40a16 16 0 0 1 16-16h32a16 16 0 0 1 16 16v32a16 16 0 0 1-16 16h-8v24h96a8 8 0 0 1 8 8"
	})
}), {
	__source: "ph:network-fill",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "network",
	displayName: "UiNetworkFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/lookupOptionPresentation.js
function at(e, t) {
	return t ? {
		...t.icon ? { icon: t.icon } : {},
		...t.description ? { description: t.description } : {},
		...t.tone ? { tone: u(t.tone) } : {},
		...t.group ? { group: t.group } : {},
		...t.badges && t.badges.length > 0 ? { badges: ot(e, t.badges) } : {}
	} : {};
}
function ot(e, t) {
	return t.map((t, n) => {
		if (typeof t.label != "string" || t.label === "") throw Error(`lookup option "${e}" badge ${n} needs a label, got ${JSON.stringify(t)}`);
		return {
			label: t.label,
			...t.icon ? { icon: t.icon } : {},
			...t.tone ? { tone: u(t.tone) } : {}
		};
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/operationLookupFetcher.js
function st(e) {
	return (0, W.useMemo)(() => {
		let t = e.lookupFilterOptions;
		if (t) return async ({ descriptor: n, query: r, rootValue: i }) => {
			let a = f(n, i), o = await t.call(e, n.url, "GET", n.filter, r, a);
			return ee(o).map((e) => ({
				value: e.value,
				label: e.label,
				...at(e.value, o.options?.[e.value] ?? o.selected?.[e.value])
			}));
		};
	}, [e]);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/schemaActionPath.js
function ct(e) {
	return e.replace(/\/\{[^{}]+\}$/, "");
}
function lt(e, t) {
	return e.replace(/\{([^{}]+)\}/g, (e, n) => {
		let r = t[n];
		return r != null && r !== "" ? encodeURIComponent(r) : `{${n}}`;
	});
}
function ut(e) {
	let t = {};
	for (let [n, r] of Object.entries(e)) (typeof r == "string" || typeof r == "number") && (t[n] = String(r));
	return t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@/ajv/8.18.0/73eb19b9a18d7a8b115b9f678c20f05e40437d78a3774b4fa6f89a391ecdadf4/node_modules/ajv/dist/compile/codegen/code.js
var dt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.regexpCode = e.getEsmExportName = e.getProperty = e.safeStringify = e.stringify = e.strConcat = e.addCodeArg = e.str = e._ = e.nil = e._Code = e.Name = e.IDENTIFIER = e._CodeOrName = void 0;
	var t = class {};
	e._CodeOrName = t, e.IDENTIFIER = /^[a-z$_][a-z$_0-9]*$/i;
	var n = class extends t {
		constructor(t) {
			if (super(), !e.IDENTIFIER.test(t)) throw Error("CodeGen: name must be a valid identifier");
			this.str = t;
		}
		toString() {
			return this.str;
		}
		emptyStr() {
			return !1;
		}
		get names() {
			return { [this.str]: 1 };
		}
	};
	e.Name = n;
	var r = class extends t {
		constructor(e) {
			super(), this._items = typeof e == "string" ? [e] : e;
		}
		toString() {
			return this.str;
		}
		emptyStr() {
			if (this._items.length > 1) return !1;
			let e = this._items[0];
			return e === "" || e === "\"\"";
		}
		get str() {
			return this._str ??= this._items.reduce((e, t) => `${e}${t}`, "");
		}
		get names() {
			return this._names ??= this._items.reduce((e, t) => (t instanceof n && (e[t.str] = (e[t.str] || 0) + 1), e), {});
		}
	};
	e._Code = r, e.nil = new r("");
	function i(e, ...t) {
		let n = [e[0]], i = 0;
		for (; i < t.length;) s(n, t[i]), n.push(e[++i]);
		return new r(n);
	}
	e._ = i;
	var a = new r("+");
	function o(e, ...t) {
		let n = [p(e[0])], i = 0;
		for (; i < t.length;) n.push(a), s(n, t[i]), n.push(a, p(e[++i]));
		return c(n), new r(n);
	}
	e.str = o;
	function s(e, t) {
		t instanceof r ? e.push(...t._items) : t instanceof n ? e.push(t) : e.push(d(t));
	}
	e.addCodeArg = s;
	function c(e) {
		let t = 1;
		for (; t < e.length - 1;) {
			if (e[t] === a) {
				let n = l(e[t - 1], e[t + 1]);
				if (n !== void 0) {
					e.splice(t - 1, 3, n);
					continue;
				}
				e[t++] = "+";
			}
			t++;
		}
	}
	function l(e, t) {
		if (t === "\"\"") return e;
		if (e === "\"\"") return t;
		if (typeof e == "string") return t instanceof n || e[e.length - 1] !== "\"" ? void 0 : typeof t == "string" ? t[0] === "\"" ? e.slice(0, -1) + t.slice(1) : void 0 : `${e.slice(0, -1)}${t}"`;
		if (typeof t == "string" && t[0] === "\"" && !(e instanceof n)) return `"${e}${t.slice(1)}`;
	}
	function u(e, t) {
		return t.emptyStr() ? e : e.emptyStr() ? t : o`${e}${t}`;
	}
	e.strConcat = u;
	function d(e) {
		return typeof e == "number" || typeof e == "boolean" || e === null ? e : p(Array.isArray(e) ? e.join(",") : e);
	}
	function f(e) {
		return new r(p(e));
	}
	e.stringify = f;
	function p(e) {
		return JSON.stringify(e).replace(/\u2028/g, "\\u2028").replace(/\u2029/g, "\\u2029");
	}
	e.safeStringify = p;
	function m(t) {
		return typeof t == "string" && e.IDENTIFIER.test(t) ? new r(`.${t}`) : i`[${t}]`;
	}
	e.getProperty = m;
	function h(t) {
		if (typeof t == "string" && e.IDENTIFIER.test(t)) return new r(`${t}`);
		throw Error(`CodeGen: invalid export name: ${t}, use explicit $id name mapping`);
	}
	e.getEsmExportName = h;
	function g(e) {
		return new r(e.toString());
	}
	e.regexpCode = g;
})), ft = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.ValueScope = e.ValueScopeName = e.Scope = e.varKinds = e.UsedValueState = void 0;
	var t = dt(), n = class extends Error {
		constructor(e) {
			super(`CodeGen: "code" for ${e} not defined`), this.value = e.value;
		}
	}, r;
	(function(e) {
		e[e.Started = 0] = "Started", e[e.Completed = 1] = "Completed";
	})(r || (e.UsedValueState = r = {})), e.varKinds = {
		const: new t.Name("const"),
		let: new t.Name("let"),
		var: new t.Name("var")
	};
	var i = class {
		constructor({ prefixes: e, parent: t } = {}) {
			this._names = {}, this._prefixes = e, this._parent = t;
		}
		toName(e) {
			return e instanceof t.Name ? e : this.name(e);
		}
		name(e) {
			return new t.Name(this._newName(e));
		}
		_newName(e) {
			let t = this._names[e] || this._nameGroup(e);
			return `${e}${t.index++}`;
		}
		_nameGroup(e) {
			if ((this._parent?._prefixes)?.has(e) || this._prefixes && !this._prefixes.has(e)) throw Error(`CodeGen: prefix "${e}" is not allowed in this scope`);
			return this._names[e] = {
				prefix: e,
				index: 0
			};
		}
	};
	e.Scope = i;
	var a = class extends t.Name {
		constructor(e, t) {
			super(t), this.prefix = e;
		}
		setValue(e, { property: n, itemIndex: r }) {
			this.value = e, this.scopePath = (0, t._)`.${new t.Name(n)}[${r}]`;
		}
	};
	e.ValueScopeName = a;
	var o = (0, t._)`\n`;
	e.ValueScope = class extends i {
		constructor(e) {
			super(e), this._values = {}, this._scope = e.scope, this.opts = {
				...e,
				_n: e.lines ? o : t.nil
			};
		}
		get() {
			return this._scope;
		}
		name(e) {
			return new a(e, this._newName(e));
		}
		value(e, t) {
			if (t.ref === void 0) throw Error("CodeGen: ref must be passed in value");
			let n = this.toName(e), { prefix: r } = n, i = t.key ?? t.ref, a = this._values[r];
			if (a) {
				let e = a.get(i);
				if (e) return e;
			} else a = this._values[r] = /* @__PURE__ */ new Map();
			a.set(i, n);
			let o = this._scope[r] || (this._scope[r] = []), s = o.length;
			return o[s] = t.ref, n.setValue(t, {
				property: r,
				itemIndex: s
			}), n;
		}
		getValue(e, t) {
			let n = this._values[e];
			if (n) return n.get(t);
		}
		scopeRefs(e, n = this._values) {
			return this._reduceValues(n, (n) => {
				if (n.scopePath === void 0) throw Error(`CodeGen: name "${n}" has no value`);
				return (0, t._)`${e}${n.scopePath}`;
			});
		}
		scopeCode(e = this._values, t, n) {
			return this._reduceValues(e, (e) => {
				if (e.value === void 0) throw Error(`CodeGen: name "${e}" has no value`);
				return e.value.code;
			}, t, n);
		}
		_reduceValues(i, a, o = {}, s) {
			let c = t.nil;
			for (let l in i) {
				let u = i[l];
				if (!u) continue;
				let d = o[l] = o[l] || /* @__PURE__ */ new Map();
				u.forEach((i) => {
					if (d.has(i)) return;
					d.set(i, r.Started);
					let o = a(i);
					if (o) {
						let n = this.opts.es5 ? e.varKinds.var : e.varKinds.const;
						c = (0, t._)`${c}${n} ${i} = ${o};${this.opts._n}`;
					} else if (o = s?.(i)) c = (0, t._)`${c}${o}${this.opts._n}`;
					else throw new n(i);
					d.set(i, r.Completed);
				});
			}
			return c;
		}
	};
})), X = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.or = e.and = e.not = e.CodeGen = e.operators = e.varKinds = e.ValueScopeName = e.ValueScope = e.Scope = e.Name = e.regexpCode = e.stringify = e.getProperty = e.nil = e.strConcat = e.str = e._ = void 0;
	var t = dt(), n = ft(), r = dt();
	Object.defineProperty(e, "_", {
		enumerable: !0,
		get: function() {
			return r._;
		}
	}), Object.defineProperty(e, "str", {
		enumerable: !0,
		get: function() {
			return r.str;
		}
	}), Object.defineProperty(e, "strConcat", {
		enumerable: !0,
		get: function() {
			return r.strConcat;
		}
	}), Object.defineProperty(e, "nil", {
		enumerable: !0,
		get: function() {
			return r.nil;
		}
	}), Object.defineProperty(e, "getProperty", {
		enumerable: !0,
		get: function() {
			return r.getProperty;
		}
	}), Object.defineProperty(e, "stringify", {
		enumerable: !0,
		get: function() {
			return r.stringify;
		}
	}), Object.defineProperty(e, "regexpCode", {
		enumerable: !0,
		get: function() {
			return r.regexpCode;
		}
	}), Object.defineProperty(e, "Name", {
		enumerable: !0,
		get: function() {
			return r.Name;
		}
	});
	var i = ft();
	Object.defineProperty(e, "Scope", {
		enumerable: !0,
		get: function() {
			return i.Scope;
		}
	}), Object.defineProperty(e, "ValueScope", {
		enumerable: !0,
		get: function() {
			return i.ValueScope;
		}
	}), Object.defineProperty(e, "ValueScopeName", {
		enumerable: !0,
		get: function() {
			return i.ValueScopeName;
		}
	}), Object.defineProperty(e, "varKinds", {
		enumerable: !0,
		get: function() {
			return i.varKinds;
		}
	}), e.operators = {
		GT: new t._Code(">"),
		GTE: new t._Code(">="),
		LT: new t._Code("<"),
		LTE: new t._Code("<="),
		EQ: new t._Code("==="),
		NEQ: new t._Code("!=="),
		NOT: new t._Code("!"),
		OR: new t._Code("||"),
		AND: new t._Code("&&"),
		ADD: new t._Code("+")
	};
	var a = class {
		optimizeNodes() {
			return this;
		}
		optimizeNames(e, t) {
			return this;
		}
	}, o = class extends a {
		constructor(e, t, n) {
			super(), this.varKind = e, this.name = t, this.rhs = n;
		}
		render({ es5: e, _n: t }) {
			let r = e ? n.varKinds.var : this.varKind, i = this.rhs === void 0 ? "" : ` = ${this.rhs}`;
			return `${r} ${this.name}${i};` + t;
		}
		optimizeNames(e, t) {
			if (e[this.name.str]) return this.rhs &&= k(this.rhs, e, t), this;
		}
		get names() {
			return this.rhs instanceof t._CodeOrName ? this.rhs.names : {};
		}
	}, s = class extends a {
		constructor(e, t, n) {
			super(), this.lhs = e, this.rhs = t, this.sideEffects = n;
		}
		render({ _n: e }) {
			return `${this.lhs} = ${this.rhs};` + e;
		}
		optimizeNames(e, n) {
			if (!(this.lhs instanceof t.Name && !e[this.lhs.str] && !this.sideEffects)) return this.rhs = k(this.rhs, e, n), this;
		}
		get names() {
			return O(this.lhs instanceof t.Name ? {} : { ...this.lhs.names }, this.rhs);
		}
	}, c = class extends s {
		constructor(e, t, n, r) {
			super(e, n, r), this.op = t;
		}
		render({ _n: e }) {
			return `${this.lhs} ${this.op}= ${this.rhs};` + e;
		}
	}, l = class extends a {
		constructor(e) {
			super(), this.label = e, this.names = {};
		}
		render({ _n: e }) {
			return `${this.label}:` + e;
		}
	}, u = class extends a {
		constructor(e) {
			super(), this.label = e, this.names = {};
		}
		render({ _n: e }) {
			return `break${this.label ? ` ${this.label}` : ""};` + e;
		}
	}, d = class extends a {
		constructor(e) {
			super(), this.error = e;
		}
		render({ _n: e }) {
			return `throw ${this.error};` + e;
		}
		get names() {
			return this.error.names;
		}
	}, f = class extends a {
		constructor(e) {
			super(), this.code = e;
		}
		render({ _n: e }) {
			return `${this.code};` + e;
		}
		optimizeNodes() {
			return `${this.code}` ? this : void 0;
		}
		optimizeNames(e, t) {
			return this.code = k(this.code, e, t), this;
		}
		get names() {
			return this.code instanceof t._CodeOrName ? this.code.names : {};
		}
	}, p = class extends a {
		constructor(e = []) {
			super(), this.nodes = e;
		}
		render(e) {
			return this.nodes.reduce((t, n) => t + n.render(e), "");
		}
		optimizeNodes() {
			let { nodes: e } = this, t = e.length;
			for (; t--;) {
				let n = e[t].optimizeNodes();
				Array.isArray(n) ? e.splice(t, 1, ...n) : n ? e[t] = n : e.splice(t, 1);
			}
			return e.length > 0 ? this : void 0;
		}
		optimizeNames(e, t) {
			let { nodes: n } = this, r = n.length;
			for (; r--;) {
				let i = n[r];
				i.optimizeNames(e, t) || (A(e, i.names), n.splice(r, 1));
			}
			return n.length > 0 ? this : void 0;
		}
		get names() {
			return this.nodes.reduce((e, t) => D(e, t.names), {});
		}
	}, m = class extends p {
		render(e) {
			return "{" + e._n + super.render(e) + "}" + e._n;
		}
	}, h = class extends p {}, g = class extends m {};
	g.kind = "else";
	var _ = class e extends m {
		constructor(e, t) {
			super(t), this.condition = e;
		}
		render(e) {
			let t = `if(${this.condition})` + super.render(e);
			return this.else && (t += "else " + this.else.render(e)), t;
		}
		optimizeNodes() {
			super.optimizeNodes();
			let t = this.condition;
			if (t === !0) return this.nodes;
			let n = this.else;
			if (n) {
				let e = n.optimizeNodes();
				n = this.else = Array.isArray(e) ? new g(e) : e;
			}
			if (n) return t === !1 ? n instanceof e ? n : n.nodes : this.nodes.length ? this : new e(j(t), n instanceof e ? [n] : n.nodes);
			if (t !== !1 && this.nodes.length) return this;
		}
		optimizeNames(e, t) {
			if (this.else = this.else?.optimizeNames(e, t), super.optimizeNames(e, t) || this.else) return this.condition = k(this.condition, e, t), this;
		}
		get names() {
			let e = super.names;
			return O(e, this.condition), this.else && D(e, this.else.names), e;
		}
	};
	_.kind = "if";
	var v = class extends m {};
	v.kind = "for";
	var y = class extends v {
		constructor(e) {
			super(), this.iteration = e;
		}
		render(e) {
			return `for(${this.iteration})` + super.render(e);
		}
		optimizeNames(e, t) {
			if (super.optimizeNames(e, t)) return this.iteration = k(this.iteration, e, t), this;
		}
		get names() {
			return D(super.names, this.iteration.names);
		}
	}, b = class extends v {
		constructor(e, t, n, r) {
			super(), this.varKind = e, this.name = t, this.from = n, this.to = r;
		}
		render(e) {
			let t = e.es5 ? n.varKinds.var : this.varKind, { name: r, from: i, to: a } = this;
			return `for(${t} ${r}=${i}; ${r}<${a}; ${r}++)` + super.render(e);
		}
		get names() {
			return O(O(super.names, this.from), this.to);
		}
	}, x = class extends v {
		constructor(e, t, n, r) {
			super(), this.loop = e, this.varKind = t, this.name = n, this.iterable = r;
		}
		render(e) {
			return `for(${this.varKind} ${this.name} ${this.loop} ${this.iterable})` + super.render(e);
		}
		optimizeNames(e, t) {
			if (super.optimizeNames(e, t)) return this.iterable = k(this.iterable, e, t), this;
		}
		get names() {
			return D(super.names, this.iterable.names);
		}
	}, S = class extends m {
		constructor(e, t, n) {
			super(), this.name = e, this.args = t, this.async = n;
		}
		render(e) {
			return `${this.async ? "async " : ""}function ${this.name}(${this.args})` + super.render(e);
		}
	};
	S.kind = "func";
	var C = class extends p {
		render(e) {
			return "return " + super.render(e);
		}
	};
	C.kind = "return";
	var w = class extends m {
		render(e) {
			let t = "try" + super.render(e);
			return this.catch && (t += this.catch.render(e)), this.finally && (t += this.finally.render(e)), t;
		}
		optimizeNodes() {
			var e, t;
			return super.optimizeNodes(), (e = this.catch) == null || e.optimizeNodes(), (t = this.finally) == null || t.optimizeNodes(), this;
		}
		optimizeNames(e, t) {
			var n, r;
			return super.optimizeNames(e, t), (n = this.catch) == null || n.optimizeNames(e, t), (r = this.finally) == null || r.optimizeNames(e, t), this;
		}
		get names() {
			let e = super.names;
			return this.catch && D(e, this.catch.names), this.finally && D(e, this.finally.names), e;
		}
	}, T = class extends m {
		constructor(e) {
			super(), this.error = e;
		}
		render(e) {
			return `catch(${this.error})` + super.render(e);
		}
	};
	T.kind = "catch";
	var E = class extends m {
		render(e) {
			return "finally" + super.render(e);
		}
	};
	E.kind = "finally", e.CodeGen = class {
		constructor(e, t = {}) {
			this._values = {}, this._blockStarts = [], this._constants = {}, this.opts = {
				...t,
				_n: t.lines ? "\n" : ""
			}, this._extScope = e, this._scope = new n.Scope({ parent: e }), this._nodes = [new h()];
		}
		toString() {
			return this._root.render(this.opts);
		}
		name(e) {
			return this._scope.name(e);
		}
		scopeName(e) {
			return this._extScope.name(e);
		}
		scopeValue(e, t) {
			let n = this._extScope.value(e, t);
			return (this._values[n.prefix] || (this._values[n.prefix] = /* @__PURE__ */ new Set())).add(n), n;
		}
		getScopeValue(e, t) {
			return this._extScope.getValue(e, t);
		}
		scopeRefs(e) {
			return this._extScope.scopeRefs(e, this._values);
		}
		scopeCode() {
			return this._extScope.scopeCode(this._values);
		}
		_def(e, t, n, r) {
			let i = this._scope.toName(t);
			return n !== void 0 && r && (this._constants[i.str] = n), this._leafNode(new o(e, i, n)), i;
		}
		const(e, t, r) {
			return this._def(n.varKinds.const, e, t, r);
		}
		let(e, t, r) {
			return this._def(n.varKinds.let, e, t, r);
		}
		var(e, t, r) {
			return this._def(n.varKinds.var, e, t, r);
		}
		assign(e, t, n) {
			return this._leafNode(new s(e, t, n));
		}
		add(t, n) {
			return this._leafNode(new c(t, e.operators.ADD, n));
		}
		code(e) {
			return typeof e == "function" ? e() : e !== t.nil && this._leafNode(new f(e)), this;
		}
		object(...e) {
			let n = ["{"];
			for (let [r, i] of e) n.length > 1 && n.push(","), n.push(r), (r !== i || this.opts.es5) && (n.push(":"), (0, t.addCodeArg)(n, i));
			return n.push("}"), new t._Code(n);
		}
		if(e, t, n) {
			if (this._blockNode(new _(e)), t && n) this.code(t).else().code(n).endIf();
			else if (t) this.code(t).endIf();
			else if (n) throw Error("CodeGen: \"else\" body without \"then\" body");
			return this;
		}
		elseIf(e) {
			return this._elseNode(new _(e));
		}
		else() {
			return this._elseNode(new g());
		}
		endIf() {
			return this._endBlockNode(_, g);
		}
		_for(e, t) {
			return this._blockNode(e), t && this.code(t).endFor(), this;
		}
		for(e, t) {
			return this._for(new y(e), t);
		}
		forRange(e, t, r, i, a = this.opts.es5 ? n.varKinds.var : n.varKinds.let) {
			let o = this._scope.toName(e);
			return this._for(new b(a, o, t, r), () => i(o));
		}
		forOf(e, r, i, a = n.varKinds.const) {
			let o = this._scope.toName(e);
			if (this.opts.es5) {
				let e = r instanceof t.Name ? r : this.var("_arr", r);
				return this.forRange("_i", 0, (0, t._)`${e}.length`, (n) => {
					this.var(o, (0, t._)`${e}[${n}]`), i(o);
				});
			}
			return this._for(new x("of", a, o, r), () => i(o));
		}
		forIn(e, r, i, a = this.opts.es5 ? n.varKinds.var : n.varKinds.const) {
			if (this.opts.ownProperties) return this.forOf(e, (0, t._)`Object.keys(${r})`, i);
			let o = this._scope.toName(e);
			return this._for(new x("in", a, o, r), () => i(o));
		}
		endFor() {
			return this._endBlockNode(v);
		}
		label(e) {
			return this._leafNode(new l(e));
		}
		break(e) {
			return this._leafNode(new u(e));
		}
		return(e) {
			let t = new C();
			if (this._blockNode(t), this.code(e), t.nodes.length !== 1) throw Error("CodeGen: \"return\" should have one node");
			return this._endBlockNode(C);
		}
		try(e, t, n) {
			if (!t && !n) throw Error("CodeGen: \"try\" without \"catch\" and \"finally\"");
			let r = new w();
			if (this._blockNode(r), this.code(e), t) {
				let e = this.name("e");
				this._currNode = r.catch = new T(e), t(e);
			}
			return n && (this._currNode = r.finally = new E(), this.code(n)), this._endBlockNode(T, E);
		}
		throw(e) {
			return this._leafNode(new d(e));
		}
		block(e, t) {
			return this._blockStarts.push(this._nodes.length), e && this.code(e).endBlock(t), this;
		}
		endBlock(e) {
			let t = this._blockStarts.pop();
			if (t === void 0) throw Error("CodeGen: not in self-balancing block");
			let n = this._nodes.length - t;
			if (n < 0 || e !== void 0 && n !== e) throw Error(`CodeGen: wrong number of nodes: ${n} vs ${e} expected`);
			return this._nodes.length = t, this;
		}
		func(e, n = t.nil, r, i) {
			return this._blockNode(new S(e, n, r)), i && this.code(i).endFunc(), this;
		}
		endFunc() {
			return this._endBlockNode(S);
		}
		optimize(e = 1) {
			for (; e-- > 0;) this._root.optimizeNodes(), this._root.optimizeNames(this._root.names, this._constants);
		}
		_leafNode(e) {
			return this._currNode.nodes.push(e), this;
		}
		_blockNode(e) {
			this._currNode.nodes.push(e), this._nodes.push(e);
		}
		_endBlockNode(e, t) {
			let n = this._currNode;
			if (n instanceof e || t && n instanceof t) return this._nodes.pop(), this;
			throw Error(`CodeGen: not in block "${t ? `${e.kind}/${t.kind}` : e.kind}"`);
		}
		_elseNode(e) {
			let t = this._currNode;
			if (!(t instanceof _)) throw Error("CodeGen: \"else\" without \"if\"");
			return this._currNode = t.else = e, this;
		}
		get _root() {
			return this._nodes[0];
		}
		get _currNode() {
			let e = this._nodes;
			return e[e.length - 1];
		}
		set _currNode(e) {
			let t = this._nodes;
			t[t.length - 1] = e;
		}
	};
	function D(e, t) {
		for (let n in t) e[n] = (e[n] || 0) + (t[n] || 0);
		return e;
	}
	function O(e, n) {
		return n instanceof t._CodeOrName ? D(e, n.names) : e;
	}
	function k(e, n, r) {
		return e instanceof t.Name ? i(e) : a(e) ? new t._Code(e._items.reduce((e, n) => (n instanceof t.Name && (n = i(n)), n instanceof t._Code ? e.push(...n._items) : e.push(n), e), [])) : e;
		function i(e) {
			let t = r[e.str];
			return t === void 0 || n[e.str] !== 1 ? e : (delete n[e.str], t);
		}
		function a(e) {
			return e instanceof t._Code && e._items.some((e) => e instanceof t.Name && n[e.str] === 1 && r[e.str] !== void 0);
		}
	}
	function A(e, t) {
		for (let n in t) e[n] = (e[n] || 0) - (t[n] || 0);
	}
	function j(e) {
		return typeof e == "boolean" || typeof e == "number" || e === null ? !e : (0, t._)`!${L(e)}`;
	}
	e.not = j;
	var M = I(e.operators.AND);
	function N(...e) {
		return e.reduce(M);
	}
	e.and = N;
	var P = I(e.operators.OR);
	function F(...e) {
		return e.reduce(P);
	}
	e.or = F;
	function I(e) {
		return (n, r) => n === t.nil ? r : r === t.nil ? n : (0, t._)`${L(n)} ${e} ${L(r)}`;
	}
	function L(e) {
		return e instanceof t.Name ? e : (0, t._)`(${e})`;
	}
})), Z = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.checkStrictMode = e.getErrorPath = e.Type = e.useFunc = e.setEvaluated = e.evaluatedPropsToName = e.mergeEvaluated = e.eachItem = e.unescapeJsonPointer = e.escapeJsonPointer = e.escapeFragment = e.unescapeFragment = e.schemaRefOrVal = e.schemaHasRulesButRef = e.schemaHasRules = e.checkUnknownRules = e.alwaysValidSchema = e.toHash = void 0;
	var t = X(), n = dt();
	function r(e) {
		let t = {};
		for (let n of e) t[n] = !0;
		return t;
	}
	e.toHash = r;
	function i(e, t) {
		return typeof t == "boolean" ? t : Object.keys(t).length === 0 || (a(e, t), !o(t, e.self.RULES.all));
	}
	e.alwaysValidSchema = i;
	function a(e, t = e.schema) {
		let { opts: n, self: r } = e;
		if (!n.strictSchema || typeof t == "boolean") return;
		let i = r.RULES.keywords;
		for (let n in t) i[n] || x(e, `unknown keyword: "${n}"`);
	}
	e.checkUnknownRules = a;
	function o(e, t) {
		if (typeof e == "boolean") return !e;
		for (let n in e) if (t[n]) return !0;
		return !1;
	}
	e.schemaHasRules = o;
	function s(e, t) {
		if (typeof e == "boolean") return !e;
		for (let n in e) if (n !== "$ref" && t.all[n]) return !0;
		return !1;
	}
	e.schemaHasRulesButRef = s;
	function c({ topSchemaRef: e, schemaPath: n }, r, i, a) {
		if (!a) {
			if (typeof r == "number" || typeof r == "boolean") return r;
			if (typeof r == "string") return (0, t._)`${r}`;
		}
		return (0, t._)`${e}${n}${(0, t.getProperty)(i)}`;
	}
	e.schemaRefOrVal = c;
	function l(e) {
		return f(decodeURIComponent(e));
	}
	e.unescapeFragment = l;
	function u(e) {
		return encodeURIComponent(d(e));
	}
	e.escapeFragment = u;
	function d(e) {
		return typeof e == "number" ? `${e}` : e.replace(/~/g, "~0").replace(/\//g, "~1");
	}
	e.escapeJsonPointer = d;
	function f(e) {
		return e.replace(/~1/g, "/").replace(/~0/g, "~");
	}
	e.unescapeJsonPointer = f;
	function p(e, t) {
		if (Array.isArray(e)) for (let n of e) t(n);
		else t(e);
	}
	e.eachItem = p;
	function m({ mergeNames: e, mergeToName: n, mergeValues: r, resultToName: i }) {
		return (a, o, s, c) => {
			let l = s === void 0 ? o : s instanceof t.Name ? (o instanceof t.Name ? e(a, o, s) : n(a, o, s), s) : o instanceof t.Name ? (n(a, s, o), o) : r(o, s);
			return c === t.Name && !(l instanceof t.Name) ? i(a, l) : l;
		};
	}
	e.mergeEvaluated = {
		props: m({
			mergeNames: (e, n, r) => e.if((0, t._)`${r} !== true && ${n} !== undefined`, () => {
				e.if((0, t._)`${n} === true`, () => e.assign(r, !0), () => e.assign(r, (0, t._)`${r} || {}`).code((0, t._)`Object.assign(${r}, ${n})`));
			}),
			mergeToName: (e, n, r) => e.if((0, t._)`${r} !== true`, () => {
				n === !0 ? e.assign(r, !0) : (e.assign(r, (0, t._)`${r} || {}`), g(e, r, n));
			}),
			mergeValues: (e, t) => e === !0 || {
				...e,
				...t
			},
			resultToName: h
		}),
		items: m({
			mergeNames: (e, n, r) => e.if((0, t._)`${r} !== true && ${n} !== undefined`, () => e.assign(r, (0, t._)`${n} === true ? true : ${r} > ${n} ? ${r} : ${n}`)),
			mergeToName: (e, n, r) => e.if((0, t._)`${r} !== true`, () => e.assign(r, n === !0 || (0, t._)`${r} > ${n} ? ${r} : ${n}`)),
			mergeValues: (e, t) => e === !0 || Math.max(e, t),
			resultToName: (e, t) => e.var("items", t)
		})
	};
	function h(e, n) {
		if (n === !0) return e.var("props", !0);
		let r = e.var("props", (0, t._)`{}`);
		return n !== void 0 && g(e, r, n), r;
	}
	e.evaluatedPropsToName = h;
	function g(e, n, r) {
		Object.keys(r).forEach((r) => e.assign((0, t._)`${n}${(0, t.getProperty)(r)}`, !0));
	}
	e.setEvaluated = g;
	var _ = {};
	function v(e, t) {
		return e.scopeValue("func", {
			ref: t,
			code: _[t.code] || (_[t.code] = new n._Code(t.code))
		});
	}
	e.useFunc = v;
	var y;
	(function(e) {
		e[e.Num = 0] = "Num", e[e.Str = 1] = "Str";
	})(y || (e.Type = y = {}));
	function b(e, n, r) {
		if (e instanceof t.Name) {
			let i = n === y.Num;
			return r ? i ? (0, t._)`"[" + ${e} + "]"` : (0, t._)`"['" + ${e} + "']"` : i ? (0, t._)`"/" + ${e}` : (0, t._)`"/" + ${e}.replace(/~/g, "~0").replace(/\\//g, "~1")`;
		}
		return r ? (0, t.getProperty)(e).toString() : "/" + d(e);
	}
	e.getErrorPath = b;
	function x(e, t, n = e.opts.strictSchema) {
		if (n) {
			if (t = `strict mode: ${t}`, n === !0) throw Error(t);
			e.self.logger.warn(t);
		}
	}
	e.checkStrictMode = x;
})), Q = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X();
	e.default = {
		data: new t.Name("data"),
		valCxt: new t.Name("valCxt"),
		instancePath: new t.Name("instancePath"),
		parentData: new t.Name("parentData"),
		parentDataProperty: new t.Name("parentDataProperty"),
		rootData: new t.Name("rootData"),
		dynamicAnchors: new t.Name("dynamicAnchors"),
		vErrors: new t.Name("vErrors"),
		errors: new t.Name("errors"),
		this: new t.Name("this"),
		self: new t.Name("self"),
		scope: new t.Name("scope"),
		json: new t.Name("json"),
		jsonPos: new t.Name("jsonPos"),
		jsonLen: new t.Name("jsonLen"),
		jsonPart: new t.Name("jsonPart")
	};
})), pt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.extendErrors = e.resetErrorsCount = e.reportExtraError = e.reportError = e.keyword$DataError = e.keywordError = void 0;
	var t = X(), n = Z(), r = Q();
	e.keywordError = { message: ({ keyword: e }) => (0, t.str)`must pass "${e}" keyword validation` }, e.keyword$DataError = { message: ({ keyword: e, schemaType: n }) => n ? (0, t.str)`"${e}" keyword must be ${n} ($data)` : (0, t.str)`"${e}" keyword is invalid ($data)` };
	function i(n, r = e.keywordError, i, a) {
		let { it: o } = n, { gen: s, compositeRule: u, allErrors: f } = o, p = d(n, r, i);
		a ?? (u || f) ? c(s, p) : l(o, (0, t._)`[${p}]`);
	}
	e.reportError = i;
	function a(t, n = e.keywordError, i) {
		let { it: a } = t, { gen: o, compositeRule: s, allErrors: u } = a;
		c(o, d(t, n, i)), s || u || l(a, r.default.vErrors);
	}
	e.reportExtraError = a;
	function o(e, n) {
		e.assign(r.default.errors, n), e.if((0, t._)`${r.default.vErrors} !== null`, () => e.if(n, () => e.assign((0, t._)`${r.default.vErrors}.length`, n), () => e.assign(r.default.vErrors, null)));
	}
	e.resetErrorsCount = o;
	function s({ gen: e, keyword: n, schemaValue: i, data: a, errsCount: o, it: s }) {
		/* istanbul ignore if */
		if (o === void 0) throw Error("ajv implementation error");
		let c = e.name("err");
		e.forRange("i", o, r.default.errors, (o) => {
			e.const(c, (0, t._)`${r.default.vErrors}[${o}]`), e.if((0, t._)`${c}.instancePath === undefined`, () => e.assign((0, t._)`${c}.instancePath`, (0, t.strConcat)(r.default.instancePath, s.errorPath))), e.assign((0, t._)`${c}.schemaPath`, (0, t.str)`${s.errSchemaPath}/${n}`), s.opts.verbose && (e.assign((0, t._)`${c}.schema`, i), e.assign((0, t._)`${c}.data`, a));
		});
	}
	e.extendErrors = s;
	function c(e, n) {
		let i = e.const("err", n);
		e.if((0, t._)`${r.default.vErrors} === null`, () => e.assign(r.default.vErrors, (0, t._)`[${i}]`), (0, t._)`${r.default.vErrors}.push(${i})`), e.code((0, t._)`${r.default.errors}++`);
	}
	function l(e, n) {
		let { gen: r, validateName: i, schemaEnv: a } = e;
		a.$async ? r.throw((0, t._)`new ${e.ValidationError}(${n})`) : (r.assign((0, t._)`${i}.errors`, n), r.return(!1));
	}
	var u = {
		keyword: new t.Name("keyword"),
		schemaPath: new t.Name("schemaPath"),
		params: new t.Name("params"),
		propertyName: new t.Name("propertyName"),
		message: new t.Name("message"),
		schema: new t.Name("schema"),
		parentSchema: new t.Name("parentSchema")
	};
	function d(e, n, r) {
		let { createErrors: i } = e.it;
		return i === !1 ? (0, t._)`{}` : f(e, n, r);
	}
	function f(e, t, n = {}) {
		let { gen: r, it: i } = e, a = [p(i, n), m(e, n)];
		return h(e, t, a), r.object(...a);
	}
	function p({ errorPath: e }, { instancePath: i }) {
		let a = i ? (0, t.str)`${e}${(0, n.getErrorPath)(i, n.Type.Str)}` : e;
		return [r.default.instancePath, (0, t.strConcat)(r.default.instancePath, a)];
	}
	function m({ keyword: e, it: { errSchemaPath: r } }, { schemaPath: i, parentSchema: a }) {
		let o = a ? r : (0, t.str)`${r}/${e}`;
		return i && (o = (0, t.str)`${o}${(0, n.getErrorPath)(i, n.Type.Str)}`), [u.schemaPath, o];
	}
	function h(e, { params: n, message: i }, a) {
		let { keyword: o, data: s, schemaValue: c, it: l } = e, { opts: d, propertyName: f, topSchemaRef: p, schemaPath: m } = l;
		a.push([u.keyword, o], [u.params, typeof n == "function" ? n(e) : n || (0, t._)`{}`]), d.messages && a.push([u.message, typeof i == "function" ? i(e) : i]), d.verbose && a.push([u.schema, c], [u.parentSchema, (0, t._)`${p}${m}`], [r.default.data, s]), f && a.push([u.propertyName, f]);
	}
})), mt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.boolOrEmptySchema = e.topBoolOrEmptySchema = void 0;
	var t = pt(), n = X(), r = Q(), i = { message: "boolean schema is false" };
	function a(e) {
		let { gen: t, schema: i, validateName: a } = e;
		i === !1 ? s(e, !1) : typeof i == "object" && i.$async === !0 ? t.return(r.default.data) : (t.assign((0, n._)`${a}.errors`, null), t.return(!0));
	}
	e.topBoolOrEmptySchema = a;
	function o(e, t) {
		let { gen: n, schema: r } = e;
		r === !1 ? (n.var(t, !1), s(e)) : n.var(t, !0);
	}
	e.boolOrEmptySchema = o;
	function s(e, n) {
		let { gen: r, data: a } = e, o = {
			gen: r,
			keyword: "false schema",
			data: a,
			schema: !1,
			schemaCode: !1,
			schemaValue: !1,
			params: {},
			it: e
		};
		(0, t.reportError)(o, i, void 0, n);
	}
})), ht = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.getRules = e.isJSONType = void 0;
	var t = /* @__PURE__ */ new Set([
		"string",
		"number",
		"integer",
		"boolean",
		"null",
		"object",
		"array"
	]);
	function n(e) {
		return typeof e == "string" && t.has(e);
	}
	e.isJSONType = n;
	function r() {
		let e = {
			number: {
				type: "number",
				rules: []
			},
			string: {
				type: "string",
				rules: []
			},
			array: {
				type: "array",
				rules: []
			},
			object: {
				type: "object",
				rules: []
			}
		};
		return {
			types: {
				...e,
				integer: !0,
				boolean: !0,
				null: !0
			},
			rules: [
				{ rules: [] },
				e.number,
				e.string,
				e.array,
				e.object
			],
			post: { rules: [] },
			all: {},
			keywords: {}
		};
	}
	e.getRules = r;
})), gt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.shouldUseRule = e.shouldUseGroup = e.schemaHasRulesForType = void 0;
	function t({ schema: e, self: t }, r) {
		let i = t.RULES.types[r];
		return i && i !== !0 && n(e, i);
	}
	e.schemaHasRulesForType = t;
	function n(e, t) {
		return t.rules.some((t) => r(e, t));
	}
	e.shouldUseGroup = n;
	function r(e, t) {
		return e[t.keyword] !== void 0 || t.definition.implements?.some((t) => e[t] !== void 0);
	}
	e.shouldUseRule = r;
})), _t = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.reportTypeError = e.checkDataTypes = e.checkDataType = e.coerceAndCheckDataType = e.getJSONTypes = e.getSchemaTypes = e.DataType = void 0;
	var t = ht(), n = gt(), r = pt(), i = X(), a = Z(), o;
	(function(e) {
		e[e.Correct = 0] = "Correct", e[e.Wrong = 1] = "Wrong";
	})(o || (e.DataType = o = {}));
	function s(e) {
		let t = c(e.type);
		if (t.includes("null")) {
			if (e.nullable === !1) throw Error("type: null contradicts nullable: false");
		} else {
			if (!t.length && e.nullable !== void 0) throw Error("\"nullable\" cannot be used without \"type\"");
			e.nullable === !0 && t.push("null");
		}
		return t;
	}
	e.getSchemaTypes = s;
	function c(e) {
		let n = Array.isArray(e) ? e : e ? [e] : [];
		if (n.every(t.isJSONType)) return n;
		throw Error("type must be JSONType or JSONType[]: " + n.join(","));
	}
	e.getJSONTypes = c;
	function l(e, t) {
		let { gen: r, data: i, opts: a } = e, s = d(t, a.coerceTypes), c = t.length > 0 && !(s.length === 0 && t.length === 1 && (0, n.schemaHasRulesForType)(e, t[0]));
		if (c) {
			let n = h(t, i, a.strictNumbers, o.Wrong);
			r.if(n, () => {
				s.length ? f(e, t, s) : _(e);
			});
		}
		return c;
	}
	e.coerceAndCheckDataType = l;
	var u = /* @__PURE__ */ new Set([
		"string",
		"number",
		"integer",
		"boolean",
		"null"
	]);
	function d(e, t) {
		return t ? e.filter((e) => u.has(e) || t === "array" && e === "array") : [];
	}
	function f(e, t, n) {
		let { gen: r, data: a, opts: o } = e, s = r.let("dataType", (0, i._)`typeof ${a}`), c = r.let("coerced", (0, i._)`undefined`);
		o.coerceTypes === "array" && r.if((0, i._)`${s} == 'object' && Array.isArray(${a}) && ${a}.length == 1`, () => r.assign(a, (0, i._)`${a}[0]`).assign(s, (0, i._)`typeof ${a}`).if(h(t, a, o.strictNumbers), () => r.assign(c, a))), r.if((0, i._)`${c} !== undefined`);
		for (let e of n) (u.has(e) || e === "array" && o.coerceTypes === "array") && l(e);
		r.else(), _(e), r.endIf(), r.if((0, i._)`${c} !== undefined`, () => {
			r.assign(a, c), p(e, c);
		});
		function l(e) {
			switch (e) {
				case "string":
					r.elseIf((0, i._)`${s} == "number" || ${s} == "boolean"`).assign(c, (0, i._)`"" + ${a}`).elseIf((0, i._)`${a} === null`).assign(c, (0, i._)`""`);
					return;
				case "number":
					r.elseIf((0, i._)`${s} == "boolean" || ${a} === null
              || (${s} == "string" && ${a} && ${a} == +${a})`).assign(c, (0, i._)`+${a}`);
					return;
				case "integer":
					r.elseIf((0, i._)`${s} === "boolean" || ${a} === null
              || (${s} === "string" && ${a} && ${a} == +${a} && !(${a} % 1))`).assign(c, (0, i._)`+${a}`);
					return;
				case "boolean":
					r.elseIf((0, i._)`${a} === "false" || ${a} === 0 || ${a} === null`).assign(c, !1).elseIf((0, i._)`${a} === "true" || ${a} === 1`).assign(c, !0);
					return;
				case "null":
					r.elseIf((0, i._)`${a} === "" || ${a} === 0 || ${a} === false`), r.assign(c, null);
					return;
				case "array": r.elseIf((0, i._)`${s} === "string" || ${s} === "number"
              || ${s} === "boolean" || ${a} === null`).assign(c, (0, i._)`[${a}]`);
			}
		}
	}
	function p({ gen: e, parentData: t, parentDataProperty: n }, r) {
		e.if((0, i._)`${t} !== undefined`, () => e.assign((0, i._)`${t}[${n}]`, r));
	}
	function m(e, t, n, r = o.Correct) {
		let a = r === o.Correct ? i.operators.EQ : i.operators.NEQ, s;
		switch (e) {
			case "null": return (0, i._)`${t} ${a} null`;
			case "array":
				s = (0, i._)`Array.isArray(${t})`;
				break;
			case "object":
				s = (0, i._)`${t} && typeof ${t} == "object" && !Array.isArray(${t})`;
				break;
			case "integer":
				s = c((0, i._)`!(${t} % 1) && !isNaN(${t})`);
				break;
			case "number":
				s = c();
				break;
			default: return (0, i._)`typeof ${t} ${a} ${e}`;
		}
		return r === o.Correct ? s : (0, i.not)(s);
		function c(e = i.nil) {
			return (0, i.and)((0, i._)`typeof ${t} == "number"`, e, n ? (0, i._)`isFinite(${t})` : i.nil);
		}
	}
	e.checkDataType = m;
	function h(e, t, n, r) {
		if (e.length === 1) return m(e[0], t, n, r);
		let o, s = (0, a.toHash)(e);
		if (s.array && s.object) {
			let e = (0, i._)`typeof ${t} != "object"`;
			o = s.null ? e : (0, i._)`!${t} || ${e}`, delete s.null, delete s.array, delete s.object;
		} else o = i.nil;
		s.number && delete s.integer;
		for (let e in s) o = (0, i.and)(o, m(e, t, n, r));
		return o;
	}
	e.checkDataTypes = h;
	var g = {
		message: ({ schema: e }) => `must be ${e}`,
		params: ({ schema: e, schemaValue: t }) => typeof e == "string" ? (0, i._)`{type: ${e}}` : (0, i._)`{type: ${t}}`
	};
	function _(e) {
		let t = v(e);
		(0, r.reportError)(t, g);
	}
	e.reportTypeError = _;
	function v(e) {
		let { gen: t, data: n, schema: r } = e, i = (0, a.schemaRefOrVal)(e, r, "type");
		return {
			gen: t,
			keyword: "type",
			data: n,
			schema: r.type,
			schemaCode: i,
			schemaValue: i,
			parentSchema: r,
			params: {},
			it: e
		};
	}
})), vt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.assignDefaults = void 0;
	var t = X(), n = Z();
	function r(e, t) {
		let { properties: n, items: r } = e.schema;
		if (t === "object" && n) for (let t in n) i(e, t, n[t].default);
		else t === "array" && Array.isArray(r) && r.forEach((t, n) => i(e, n, t.default));
	}
	e.assignDefaults = r;
	function i(e, r, i) {
		let { gen: a, compositeRule: o, data: s, opts: c } = e;
		if (i === void 0) return;
		let l = (0, t._)`${s}${(0, t.getProperty)(r)}`;
		if (o) {
			(0, n.checkStrictMode)(e, `default is ignored for: ${l}`);
			return;
		}
		let u = (0, t._)`${l} === undefined`;
		c.useDefaults === "empty" && (u = (0, t._)`${u} || ${l} === null || ${l} === ""`), a.if(u, (0, t._)`${l} = ${(0, t.stringify)(i)}`);
	}
})), $ = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.validateUnion = e.validateArray = e.usePattern = e.callValidateCode = e.schemaProperties = e.allSchemaProperties = e.noPropertyInData = e.propertyInData = e.isOwnProperty = e.hasPropFunc = e.reportMissingProp = e.checkMissingProp = e.checkReportMissingProp = void 0;
	var t = X(), n = Z(), r = Q(), i = Z();
	function a(e, n) {
		let { gen: r, data: i, it: a } = e;
		r.if(d(r, i, n, a.opts.ownProperties), () => {
			e.setParams({ missingProperty: (0, t._)`${n}` }, !0), e.error();
		});
	}
	e.checkReportMissingProp = a;
	function o({ gen: e, data: n, it: { opts: r } }, i, a) {
		return (0, t.or)(...i.map((i) => (0, t.and)(d(e, n, i, r.ownProperties), (0, t._)`${a} = ${i}`)));
	}
	e.checkMissingProp = o;
	function s(e, t) {
		e.setParams({ missingProperty: t }, !0), e.error();
	}
	e.reportMissingProp = s;
	function c(e) {
		return e.scopeValue("func", {
			ref: Object.prototype.hasOwnProperty,
			code: (0, t._)`Object.prototype.hasOwnProperty`
		});
	}
	e.hasPropFunc = c;
	function l(e, n, r) {
		return (0, t._)`${c(e)}.call(${n}, ${r})`;
	}
	e.isOwnProperty = l;
	function u(e, n, r, i) {
		let a = (0, t._)`${n}${(0, t.getProperty)(r)} !== undefined`;
		return i ? (0, t._)`${a} && ${l(e, n, r)}` : a;
	}
	e.propertyInData = u;
	function d(e, n, r, i) {
		let a = (0, t._)`${n}${(0, t.getProperty)(r)} === undefined`;
		return i ? (0, t.or)(a, (0, t.not)(l(e, n, r))) : a;
	}
	e.noPropertyInData = d;
	function f(e) {
		return e ? Object.keys(e).filter((e) => e !== "__proto__") : [];
	}
	e.allSchemaProperties = f;
	function p(e, t) {
		return f(t).filter((r) => !(0, n.alwaysValidSchema)(e, t[r]));
	}
	e.schemaProperties = p;
	function m({ schemaCode: e, data: n, it: { gen: i, topSchemaRef: a, schemaPath: o, errorPath: s }, it: c }, l, u, d) {
		let f = d ? (0, t._)`${e}, ${n}, ${a}${o}` : n, p = [
			[r.default.instancePath, (0, t.strConcat)(r.default.instancePath, s)],
			[r.default.parentData, c.parentData],
			[r.default.parentDataProperty, c.parentDataProperty],
			[r.default.rootData, r.default.rootData]
		];
		c.opts.dynamicRef && p.push([r.default.dynamicAnchors, r.default.dynamicAnchors]);
		let m = (0, t._)`${f}, ${i.object(...p)}`;
		return u === t.nil ? (0, t._)`${l}(${m})` : (0, t._)`${l}.call(${u}, ${m})`;
	}
	e.callValidateCode = m;
	var h = (0, t._)`new RegExp`;
	function g({ gen: e, it: { opts: n } }, r) {
		let a = n.unicodeRegExp ? "u" : "", { regExp: o } = n.code, s = o(r, a);
		return e.scopeValue("pattern", {
			key: s.toString(),
			ref: s,
			code: (0, t._)`${o.code === "new RegExp" ? h : (0, i.useFunc)(e, o)}(${r}, ${a})`
		});
	}
	e.usePattern = g;
	function _(e) {
		let { gen: r, data: i, keyword: a, it: o } = e, s = r.name("valid");
		if (o.allErrors) {
			let e = r.let("valid", !0);
			return c(() => r.assign(e, !1)), e;
		}
		return r.var(s, !0), c(() => r.break()), s;
		function c(o) {
			let c = r.const("len", (0, t._)`${i}.length`);
			r.forRange("i", 0, c, (i) => {
				e.subschema({
					keyword: a,
					dataProp: i,
					dataPropType: n.Type.Num
				}, s), r.if((0, t.not)(s), o);
			});
		}
	}
	e.validateArray = _;
	function v(e) {
		let { gen: r, schema: i, keyword: a, it: o } = e;
		/* istanbul ignore if */
		if (!Array.isArray(i)) throw Error("ajv implementation error");
		if (i.some((e) => (0, n.alwaysValidSchema)(o, e)) && !o.opts.unevaluated) return;
		let s = r.let("valid", !1), c = r.name("_valid");
		r.block(() => i.forEach((n, i) => {
			let o = e.subschema({
				keyword: a,
				schemaProp: i,
				compositeRule: !0
			}, c);
			r.assign(s, (0, t._)`${s} || ${c}`), e.mergeValidEvaluated(o, c) || r.if((0, t.not)(s));
		})), e.result(s, () => e.reset(), () => e.error(!0));
	}
	e.validateUnion = v;
})), yt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.validateKeywordUsage = e.validSchemaType = e.funcKeywordCode = e.macroKeywordCode = void 0;
	var t = X(), n = Q(), r = $(), i = pt();
	function a(e, n) {
		let { gen: r, keyword: i, schema: a, parentSchema: o, it: s } = e, c = n.macro.call(s.self, a, o, s), l = u(r, i, c);
		s.opts.validateSchema !== !1 && s.self.validateSchema(c, !0);
		let d = r.name("valid");
		e.subschema({
			schema: c,
			schemaPath: t.nil,
			errSchemaPath: `${s.errSchemaPath}/${i}`,
			topSchemaRef: l,
			compositeRule: !0
		}, d), e.pass(d, () => e.error(!0));
	}
	e.macroKeywordCode = a;
	function o(e, i) {
		let { gen: a, keyword: o, schema: d, parentSchema: f, $data: p, it: m } = e;
		l(m, i);
		let h = u(a, o, !p && i.compile ? i.compile.call(m.self, d, f, m) : i.validate), g = a.let("valid");
		e.block$data(g, _), e.ok(i.valid ?? g);
		function _() {
			if (i.errors === !1) b(), i.modifying && s(e), x(() => e.error());
			else {
				let t = i.async ? v() : y();
				i.modifying && s(e), x(() => c(e, t));
			}
		}
		function v() {
			let e = a.let("ruleErrs", null);
			return a.try(() => b((0, t._)`await `), (n) => a.assign(g, !1).if((0, t._)`${n} instanceof ${m.ValidationError}`, () => a.assign(e, (0, t._)`${n}.errors`), () => a.throw(n))), e;
		}
		function y() {
			let e = (0, t._)`${h}.errors`;
			return a.assign(e, null), b(t.nil), e;
		}
		function b(o = i.async ? (0, t._)`await ` : t.nil) {
			let s = m.opts.passContext ? n.default.this : n.default.self, c = !("compile" in i && !p || i.schema === !1);
			a.assign(g, (0, t._)`${o}${(0, r.callValidateCode)(e, h, s, c)}`, i.modifying);
		}
		function x(e) {
			a.if((0, t.not)(i.valid ?? g), e);
		}
	}
	e.funcKeywordCode = o;
	function s(e) {
		let { gen: n, data: r, it: i } = e;
		n.if(i.parentData, () => n.assign(r, (0, t._)`${i.parentData}[${i.parentDataProperty}]`));
	}
	function c(e, r) {
		let { gen: a } = e;
		a.if((0, t._)`Array.isArray(${r})`, () => {
			a.assign(n.default.vErrors, (0, t._)`${n.default.vErrors} === null ? ${r} : ${n.default.vErrors}.concat(${r})`).assign(n.default.errors, (0, t._)`${n.default.vErrors}.length`), (0, i.extendErrors)(e);
		}, () => e.error());
	}
	function l({ schemaEnv: e }, t) {
		if (t.async && !e.$async) throw Error("async keyword in sync schema");
	}
	function u(e, n, r) {
		if (r === void 0) throw Error(`keyword "${n}" failed to compile`);
		return e.scopeValue("keyword", typeof r == "function" ? { ref: r } : {
			ref: r,
			code: (0, t.stringify)(r)
		});
	}
	function d(e, t, n = !1) {
		return !t.length || t.some((t) => t === "array" ? Array.isArray(e) : t === "object" ? e && typeof e == "object" && !Array.isArray(e) : typeof e == t || n && e === void 0);
	}
	e.validSchemaType = d;
	function f({ schema: e, opts: t, self: n, errSchemaPath: r }, i, a) {
		/* istanbul ignore if */
		if (Array.isArray(i.keyword) ? !i.keyword.includes(a) : i.keyword !== a) throw Error("ajv implementation error");
		let o = i.dependencies;
		if (o?.some((t) => !Object.prototype.hasOwnProperty.call(e, t))) throw Error(`parent schema must have dependencies of ${a}: ${o.join(",")}`);
		if (i.validateSchema && !i.validateSchema(e[a])) {
			let e = `keyword "${a}" value is invalid at path "${r}": ` + n.errorsText(i.validateSchema.errors);
			if (t.validateSchema === "log") n.logger.error(e);
			else throw Error(e);
		}
	}
	e.validateKeywordUsage = f;
})), bt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.extendSubschemaMode = e.extendSubschemaData = e.getSubschema = void 0;
	var t = X(), n = Z();
	function r(e, { keyword: r, schemaProp: i, schema: a, schemaPath: o, errSchemaPath: s, topSchemaRef: c }) {
		if (r !== void 0 && a !== void 0) throw Error("both \"keyword\" and \"schema\" passed, only one allowed");
		if (r !== void 0) {
			let a = e.schema[r];
			return i === void 0 ? {
				schema: a,
				schemaPath: (0, t._)`${e.schemaPath}${(0, t.getProperty)(r)}`,
				errSchemaPath: `${e.errSchemaPath}/${r}`
			} : {
				schema: a[i],
				schemaPath: (0, t._)`${e.schemaPath}${(0, t.getProperty)(r)}${(0, t.getProperty)(i)}`,
				errSchemaPath: `${e.errSchemaPath}/${r}/${(0, n.escapeFragment)(i)}`
			};
		}
		if (a !== void 0) {
			if (o === void 0 || s === void 0 || c === void 0) throw Error("\"schemaPath\", \"errSchemaPath\" and \"topSchemaRef\" are required with \"schema\"");
			return {
				schema: a,
				schemaPath: o,
				topSchemaRef: c,
				errSchemaPath: s
			};
		}
		throw Error("either \"keyword\" or \"schema\" must be passed");
	}
	e.getSubschema = r;
	function i(e, r, { dataProp: i, dataPropType: a, data: o, dataTypes: s, propertyName: c }) {
		if (o !== void 0 && i !== void 0) throw Error("both \"data\" and \"dataProp\" passed, only one allowed");
		let { gen: l } = r;
		if (i !== void 0) {
			let { errorPath: o, dataPathArr: s, opts: c } = r;
			u(l.let("data", (0, t._)`${r.data}${(0, t.getProperty)(i)}`, !0)), e.errorPath = (0, t.str)`${o}${(0, n.getErrorPath)(i, a, c.jsPropertySyntax)}`, e.parentDataProperty = (0, t._)`${i}`, e.dataPathArr = [...s, e.parentDataProperty];
		}
		o !== void 0 && (u(o instanceof t.Name ? o : l.let("data", o, !0)), c !== void 0 && (e.propertyName = c)), s && (e.dataTypes = s);
		function u(t) {
			e.data = t, e.dataLevel = r.dataLevel + 1, e.dataTypes = [], r.definedProperties = /* @__PURE__ */ new Set(), e.parentData = r.data, e.dataNames = [...r.dataNames, t];
		}
	}
	e.extendSubschemaData = i;
	function a(e, { jtdDiscriminator: t, jtdMetadata: n, compositeRule: r, createErrors: i, allErrors: a }) {
		r !== void 0 && (e.compositeRule = r), i !== void 0 && (e.createErrors = i), a !== void 0 && (e.allErrors = a), e.jtdDiscriminator = t, e.jtdMetadata = n;
	}
	e.extendSubschemaMode = a;
})), xt = /* @__PURE__ */ i(((e, t) => {
	t.exports = function e(t, n) {
		if (t === n) return !0;
		if (t && n && typeof t == "object" && typeof n == "object") {
			if (t.constructor !== n.constructor) return !1;
			var r, i, a;
			if (Array.isArray(t)) {
				if (r = t.length, r != n.length) return !1;
				for (i = r; i-- !== 0;) if (!e(t[i], n[i])) return !1;
				return !0;
			}
			if (t.constructor === RegExp) return t.source === n.source && t.flags === n.flags;
			if (t.valueOf !== Object.prototype.valueOf) return t.valueOf() === n.valueOf();
			if (t.toString !== Object.prototype.toString) return t.toString() === n.toString();
			if (a = Object.keys(t), r = a.length, r !== Object.keys(n).length) return !1;
			for (i = r; i-- !== 0;) if (!Object.prototype.hasOwnProperty.call(n, a[i])) return !1;
			for (i = r; i-- !== 0;) {
				var o = a[i];
				if (!e(t[o], n[o])) return !1;
			}
			return !0;
		}
		return t !== t && n !== n;
	};
})), St = /* @__PURE__ */ i(((e, t) => {
	var n = t.exports = function(e, t, n) {
		typeof t == "function" && (n = t, t = {}), n = t.cb || n;
		var i = typeof n == "function" ? n : n.pre || function() {}, a = n.post || function() {};
		r(t, i, a, e, "", e);
	};
	n.keywords = {
		additionalItems: !0,
		items: !0,
		contains: !0,
		additionalProperties: !0,
		propertyNames: !0,
		not: !0,
		if: !0,
		then: !0,
		else: !0
	}, n.arrayKeywords = {
		items: !0,
		allOf: !0,
		anyOf: !0,
		oneOf: !0
	}, n.propsKeywords = {
		$defs: !0,
		definitions: !0,
		properties: !0,
		patternProperties: !0,
		dependencies: !0
	}, n.skipKeywords = {
		default: !0,
		enum: !0,
		const: !0,
		required: !0,
		maximum: !0,
		minimum: !0,
		exclusiveMaximum: !0,
		exclusiveMinimum: !0,
		multipleOf: !0,
		maxLength: !0,
		minLength: !0,
		pattern: !0,
		format: !0,
		maxItems: !0,
		minItems: !0,
		uniqueItems: !0,
		maxProperties: !0,
		minProperties: !0
	};
	function r(e, t, a, o, s, c, l, u, d, f) {
		if (o && typeof o == "object" && !Array.isArray(o)) {
			for (var p in t(o, s, c, l, u, d, f), o) {
				var m = o[p];
				if (Array.isArray(m)) {
					if (p in n.arrayKeywords) for (var h = 0; h < m.length; h++) r(e, t, a, m[h], s + "/" + p + "/" + h, c, s, p, o, h);
				} else if (p in n.propsKeywords) {
					if (m && typeof m == "object") for (var g in m) r(e, t, a, m[g], s + "/" + p + "/" + i(g), c, s, p, o, g);
				} else (p in n.keywords || e.allKeys && !(p in n.skipKeywords)) && r(e, t, a, m, s + "/" + p, c, s, p, o);
			}
			a(o, s, c, l, u, d, f);
		}
	}
	function i(e) {
		return e.replace(/~/g, "~0").replace(/\//g, "~1");
	}
})), Ct = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.getSchemaRefs = e.resolveUrl = e.normalizeId = e._getFullPath = e.getFullPath = e.inlineRef = void 0;
	var t = Z(), n = xt(), r = St(), i = /* @__PURE__ */ new Set([
		"type",
		"format",
		"pattern",
		"maxLength",
		"minLength",
		"maxProperties",
		"minProperties",
		"maxItems",
		"minItems",
		"maximum",
		"minimum",
		"uniqueItems",
		"multipleOf",
		"required",
		"enum",
		"const"
	]);
	function a(e, t = !0) {
		return typeof e == "boolean" ? !0 : t === !0 ? !s(e) : t ? c(e) <= t : !1;
	}
	e.inlineRef = a;
	var o = /* @__PURE__ */ new Set([
		"$ref",
		"$recursiveRef",
		"$recursiveAnchor",
		"$dynamicRef",
		"$dynamicAnchor"
	]);
	function s(e) {
		for (let t in e) {
			if (o.has(t)) return !0;
			let n = e[t];
			if (Array.isArray(n) && n.some(s) || typeof n == "object" && s(n)) return !0;
		}
		return !1;
	}
	function c(e) {
		let n = 0;
		for (let r in e) if (r === "$ref" || (n++, !i.has(r) && (typeof e[r] == "object" && (0, t.eachItem)(e[r], (e) => n += c(e)), n === Infinity))) return Infinity;
		return n;
	}
	function l(e, t = "", n) {
		return n !== !1 && (t = f(t)), u(e, e.parse(t));
	}
	e.getFullPath = l;
	function u(e, t) {
		return e.serialize(t).split("#")[0] + "#";
	}
	e._getFullPath = u;
	var d = /#\/?$/;
	function f(e) {
		return e ? e.replace(d, "") : "";
	}
	e.normalizeId = f;
	function p(e, t, n) {
		return n = f(n), e.resolve(t, n);
	}
	e.resolveUrl = p;
	var m = /^[a-z_][-a-z0-9._]*$/i;
	function h(e, t) {
		if (typeof e == "boolean") return {};
		let { schemaId: i, uriResolver: a } = this.opts, o = f(e[i] || t), s = { "": o }, c = l(a, o, !1), u = {}, d = /* @__PURE__ */ new Set();
		return r(e, { allKeys: !0 }, (e, t, n, r) => {
			if (r === void 0) return;
			let a = c + t, o = s[r];
			typeof e[i] == "string" && (o = l.call(this, e[i])), g.call(this, e.$anchor), g.call(this, e.$dynamicAnchor), s[t] = o;
			function l(t) {
				let n = this.opts.uriResolver.resolve;
				if (t = f(o ? n(o, t) : t), d.has(t)) throw h(t);
				d.add(t);
				let r = this.refs[t];
				return typeof r == "string" && (r = this.refs[r]), typeof r == "object" ? p(e, r.schema, t) : t !== f(a) && (t[0] === "#" ? (p(e, u[t], t), u[t] = e) : this.refs[t] = a), t;
			}
			function g(e) {
				if (typeof e == "string") {
					if (!m.test(e)) throw Error(`invalid anchor "${e}"`);
					l.call(this, `#${e}`);
				}
			}
		}), u;
		function p(e, t, r) {
			if (t !== void 0 && !n(e, t)) throw h(r);
		}
		function h(e) {
			return /* @__PURE__ */ Error(`reference "${e}" resolves to more than one schema`);
		}
	}
	e.getSchemaRefs = h;
})), wt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.getData = e.KeywordCxt = e.validateFunctionCode = void 0;
	var t = mt(), n = _t(), r = gt(), i = _t(), a = vt(), o = yt(), s = bt(), c = X(), l = Q(), u = Ct(), d = Z(), f = pt();
	function p(e) {
		S(e) && (w(e), x(e)) ? _(e) : m(e, () => (0, t.topBoolOrEmptySchema)(e));
	}
	e.validateFunctionCode = p;
	function m({ gen: e, validateName: t, schema: n, schemaEnv: r, opts: i }, a) {
		i.code.es5 ? e.func(t, (0, c._)`${l.default.data}, ${l.default.valCxt}`, r.$async, () => {
			e.code((0, c._)`"use strict"; ${y(n, i)}`), g(e, i), e.code(a);
		}) : e.func(t, (0, c._)`${l.default.data}, ${h(i)}`, r.$async, () => e.code(y(n, i)).code(a));
	}
	function h(e) {
		return (0, c._)`{${l.default.instancePath}="", ${l.default.parentData}, ${l.default.parentDataProperty}, ${l.default.rootData}=${l.default.data}${e.dynamicRef ? (0, c._)`, ${l.default.dynamicAnchors}={}` : c.nil}}={}`;
	}
	function g(e, t) {
		e.if(l.default.valCxt, () => {
			e.var(l.default.instancePath, (0, c._)`${l.default.valCxt}.${l.default.instancePath}`), e.var(l.default.parentData, (0, c._)`${l.default.valCxt}.${l.default.parentData}`), e.var(l.default.parentDataProperty, (0, c._)`${l.default.valCxt}.${l.default.parentDataProperty}`), e.var(l.default.rootData, (0, c._)`${l.default.valCxt}.${l.default.rootData}`), t.dynamicRef && e.var(l.default.dynamicAnchors, (0, c._)`${l.default.valCxt}.${l.default.dynamicAnchors}`);
		}, () => {
			e.var(l.default.instancePath, (0, c._)`""`), e.var(l.default.parentData, (0, c._)`undefined`), e.var(l.default.parentDataProperty, (0, c._)`undefined`), e.var(l.default.rootData, l.default.data), t.dynamicRef && e.var(l.default.dynamicAnchors, (0, c._)`{}`);
		});
	}
	function _(e) {
		let { schema: t, opts: n, gen: r } = e;
		m(e, () => {
			n.$comment && t.$comment && A(e), D(e), r.let(l.default.vErrors, null), r.let(l.default.errors, 0), n.unevaluated && v(e), T(e), j(e);
		});
	}
	function v(e) {
		let { gen: t, validateName: n } = e;
		e.evaluated = t.const("evaluated", (0, c._)`${n}.evaluated`), t.if((0, c._)`${e.evaluated}.dynamicProps`, () => t.assign((0, c._)`${e.evaluated}.props`, (0, c._)`undefined`)), t.if((0, c._)`${e.evaluated}.dynamicItems`, () => t.assign((0, c._)`${e.evaluated}.items`, (0, c._)`undefined`));
	}
	function y(e, t) {
		let n = typeof e == "object" && e[t.schemaId];
		return n && (t.code.source || t.code.process) ? (0, c._)`/*# sourceURL=${n} */` : c.nil;
	}
	function b(e, n) {
		S(e) && (w(e), x(e)) ? C(e, n) : (0, t.boolOrEmptySchema)(e, n);
	}
	function x({ schema: e, self: t }) {
		if (typeof e == "boolean") return !e;
		for (let n in e) if (t.RULES.all[n]) return !0;
		return !1;
	}
	function S(e) {
		return typeof e.schema != "boolean";
	}
	function C(e, t) {
		let { schema: n, gen: r, opts: i } = e;
		i.$comment && n.$comment && A(e), O(e), k(e);
		let a = r.const("_errs", l.default.errors);
		T(e, a), r.var(t, (0, c._)`${a} === ${l.default.errors}`);
	}
	function w(e) {
		(0, d.checkUnknownRules)(e), E(e);
	}
	function T(e, t) {
		if (e.opts.jtd) return N(e, [], !1, t);
		let r = (0, n.getSchemaTypes)(e.schema);
		N(e, r, !(0, n.coerceAndCheckDataType)(e, r), t);
	}
	function E(e) {
		let { schema: t, errSchemaPath: n, opts: r, self: i } = e;
		t.$ref && r.ignoreKeywordsWithRef && (0, d.schemaHasRulesButRef)(t, i.RULES) && i.logger.warn(`$ref: keywords ignored in schema at path "${n}"`);
	}
	function D(e) {
		let { schema: t, opts: n } = e;
		t.default !== void 0 && n.useDefaults && n.strictSchema && (0, d.checkStrictMode)(e, "default is ignored in the schema root");
	}
	function O(e) {
		let t = e.schema[e.opts.schemaId];
		t && (e.baseId = (0, u.resolveUrl)(e.opts.uriResolver, e.baseId, t));
	}
	function k(e) {
		if (e.schema.$async && !e.schemaEnv.$async) throw Error("async schema in sync schema");
	}
	function A({ gen: e, schemaEnv: t, schema: n, errSchemaPath: r, opts: i }) {
		let a = n.$comment;
		if (i.$comment === !0) e.code((0, c._)`${l.default.self}.logger.log(${a})`);
		else if (typeof i.$comment == "function") {
			let n = (0, c.str)`${r}/$comment`, i = e.scopeValue("root", { ref: t.root });
			e.code((0, c._)`${l.default.self}.opts.$comment(${a}, ${n}, ${i}.schema)`);
		}
	}
	function j(e) {
		let { gen: t, schemaEnv: n, validateName: r, ValidationError: i, opts: a } = e;
		n.$async ? t.if((0, c._)`${l.default.errors} === 0`, () => t.return(l.default.data), () => t.throw((0, c._)`new ${i}(${l.default.vErrors})`)) : (t.assign((0, c._)`${r}.errors`, l.default.vErrors), a.unevaluated && M(e), t.return((0, c._)`${l.default.errors} === 0`));
	}
	function M({ gen: e, evaluated: t, props: n, items: r }) {
		n instanceof c.Name && e.assign((0, c._)`${t}.props`, n), r instanceof c.Name && e.assign((0, c._)`${t}.items`, r);
	}
	function N(e, t, n, a) {
		let { gen: o, schema: s, data: u, allErrors: f, opts: p, self: m } = e, { RULES: h } = m;
		if (s.$ref && (p.ignoreKeywordsWithRef || !(0, d.schemaHasRulesButRef)(s, h))) {
			o.block(() => H(e, "$ref", h.all.$ref.definition));
			return;
		}
		p.jtd || F(e, t), o.block(() => {
			for (let e of h.rules) g(e);
			g(h.post);
		});
		function g(d) {
			(0, r.shouldUseGroup)(s, d) && (d.type ? (o.if((0, i.checkDataType)(d.type, u, p.strictNumbers)), P(e, d), t.length === 1 && t[0] === d.type && n && (o.else(), (0, i.reportTypeError)(e)), o.endIf()) : P(e, d), f || o.if((0, c._)`${l.default.errors} === ${a || 0}`));
		}
	}
	function P(e, t) {
		let { gen: n, schema: i, opts: { useDefaults: o } } = e;
		o && (0, a.assignDefaults)(e, t.type), n.block(() => {
			for (let n of t.rules) (0, r.shouldUseRule)(i, n) && H(e, n.keyword, n.definition, t.type);
		});
	}
	function F(e, t) {
		!e.schemaEnv.meta && e.opts.strictTypes && (I(e, t), e.opts.allowUnionTypes || L(e, t), R(e, e.dataTypes));
	}
	function I(e, t) {
		t.length && (e.dataTypes.length ? (t.forEach((t) => {
			z(e.dataTypes, t) || B(e, `type "${t}" not allowed by context "${e.dataTypes.join(",")}"`);
		}), te(e, t)) : e.dataTypes = t);
	}
	function L(e, t) {
		t.length > 1 && !(t.length === 2 && t.includes("null")) && B(e, "use allowUnionTypes to allow union type keyword");
	}
	function R(e, t) {
		let n = e.self.RULES.all;
		for (let i in n) {
			let a = n[i];
			if (typeof a == "object" && (0, r.shouldUseRule)(e.schema, a)) {
				let { type: n } = a.definition;
				n.length && !n.some((e) => ee(t, e)) && B(e, `missing type "${n.join(",")}" for keyword "${i}"`);
			}
		}
	}
	function ee(e, t) {
		return e.includes(t) || t === "number" && e.includes("integer");
	}
	function z(e, t) {
		return e.includes(t) || t === "integer" && e.includes("number");
	}
	function te(e, t) {
		let n = [];
		for (let r of e.dataTypes) z(t, r) ? n.push(r) : t.includes("integer") && r === "number" && n.push("integer");
		e.dataTypes = n;
	}
	function B(e, t) {
		let n = e.schemaEnv.baseId + e.errSchemaPath;
		t += ` at "${n}" (strictTypes)`, (0, d.checkStrictMode)(e, t, e.opts.strictTypes);
	}
	var V = class {
		constructor(e, t, n) {
			if ((0, o.validateKeywordUsage)(e, t, n), this.gen = e.gen, this.allErrors = e.allErrors, this.keyword = n, this.data = e.data, this.schema = e.schema[n], this.$data = t.$data && e.opts.$data && this.schema && this.schema.$data, this.schemaValue = (0, d.schemaRefOrVal)(e, this.schema, n, this.$data), this.schemaType = t.schemaType, this.parentSchema = e.schema, this.params = {}, this.it = e, this.def = t, this.$data) this.schemaCode = e.gen.const("vSchema", re(this.$data, e));
			else if (this.schemaCode = this.schemaValue, !(0, o.validSchemaType)(this.schema, t.schemaType, t.allowUndefined)) throw Error(`${n} value must be ${JSON.stringify(t.schemaType)}`);
			("code" in t ? t.trackErrors : t.errors !== !1) && (this.errsCount = e.gen.const("_errs", l.default.errors));
		}
		result(e, t, n) {
			this.failResult((0, c.not)(e), t, n);
		}
		failResult(e, t, n) {
			this.gen.if(e), n ? n() : this.error(), t ? (this.gen.else(), t(), this.allErrors && this.gen.endIf()) : this.allErrors ? this.gen.endIf() : this.gen.else();
		}
		pass(e, t) {
			this.failResult((0, c.not)(e), void 0, t);
		}
		fail(e) {
			e === void 0 ? (this.error(), this.allErrors || this.gen.if(!1)) : (this.gen.if(e), this.error(), this.allErrors ? this.gen.endIf() : this.gen.else());
		}
		fail$data(e) {
			if (!this.$data) return this.fail(e);
			let { schemaCode: t } = this;
			this.fail((0, c._)`${t} !== undefined && (${(0, c.or)(this.invalid$data(), e)})`);
		}
		error(e, t, n) {
			t ? (this.setParams(t), this._error(e, n), this.setParams({})) : this._error(e, n);
		}
		_error(e, t) {
			(e ? f.reportExtraError : f.reportError)(this, this.def.error, t);
		}
		$dataError() {
			(0, f.reportError)(this, this.def.$dataError || f.keyword$DataError);
		}
		reset() {
			if (this.errsCount === void 0) throw Error("add \"trackErrors\" to keyword definition");
			(0, f.resetErrorsCount)(this.gen, this.errsCount);
		}
		ok(e) {
			this.allErrors || this.gen.if(e);
		}
		setParams(e, t) {
			t ? Object.assign(this.params, e) : this.params = e;
		}
		block$data(e, t, n = c.nil) {
			this.gen.block(() => {
				this.check$data(e, n), t();
			});
		}
		check$data(e = c.nil, t = c.nil) {
			if (!this.$data) return;
			let { gen: n, schemaCode: r, schemaType: i, def: a } = this;
			n.if((0, c.or)((0, c._)`${r} === undefined`, t)), e !== c.nil && n.assign(e, !0), (i.length || a.validateSchema) && (n.elseIf(this.invalid$data()), this.$dataError(), e !== c.nil && n.assign(e, !1)), n.else();
		}
		invalid$data() {
			let { gen: e, schemaCode: t, schemaType: n, def: r, it: a } = this;
			return (0, c.or)(o(), s());
			function o() {
				if (n.length) {
					/* istanbul ignore if */
					if (!(t instanceof c.Name)) throw Error("ajv implementation error");
					let e = Array.isArray(n) ? n : [n];
					return (0, c._)`${(0, i.checkDataTypes)(e, t, a.opts.strictNumbers, i.DataType.Wrong)}`;
				}
				return c.nil;
			}
			function s() {
				if (r.validateSchema) {
					let n = e.scopeValue("validate$data", { ref: r.validateSchema });
					return (0, c._)`!${n}(${t})`;
				}
				return c.nil;
			}
		}
		subschema(e, t) {
			let n = (0, s.getSubschema)(this.it, e);
			(0, s.extendSubschemaData)(n, this.it, e), (0, s.extendSubschemaMode)(n, e);
			let r = {
				...this.it,
				...n,
				items: void 0,
				props: void 0
			};
			return b(r, t), r;
		}
		mergeEvaluated(e, t) {
			let { it: n, gen: r } = this;
			n.opts.unevaluated && (n.props !== !0 && e.props !== void 0 && (n.props = d.mergeEvaluated.props(r, e.props, n.props, t)), n.items !== !0 && e.items !== void 0 && (n.items = d.mergeEvaluated.items(r, e.items, n.items, t)));
		}
		mergeValidEvaluated(e, t) {
			let { it: n, gen: r } = this;
			if (n.opts.unevaluated && (n.props !== !0 || n.items !== !0)) return r.if(t, () => this.mergeEvaluated(e, c.Name)), !0;
		}
	};
	e.KeywordCxt = V;
	function H(e, t, n, r) {
		let i = new V(e, n, t);
		"code" in n ? n.code(i, r) : i.$data && n.validate ? (0, o.funcKeywordCode)(i, n) : "macro" in n ? (0, o.macroKeywordCode)(i, n) : (n.compile || n.validate) && (0, o.funcKeywordCode)(i, n);
	}
	var U = /^\/(?:[^~]|~0|~1)*$/, ne = /^([0-9]+)(#|\/(?:[^~]|~0|~1)*)?$/;
	function re(e, { dataLevel: t, dataNames: n, dataPathArr: r }) {
		let i, a;
		if (e === "") return l.default.rootData;
		if (e[0] === "/") {
			if (!U.test(e)) throw Error(`Invalid JSON-pointer: ${e}`);
			i = e, a = l.default.rootData;
		} else {
			let o = ne.exec(e);
			if (!o) throw Error(`Invalid JSON-pointer: ${e}`);
			let s = +o[1];
			if (i = o[2], i === "#") {
				if (s >= t) throw Error(u("property/index", s));
				return r[t - s];
			}
			if (s > t) throw Error(u("data", s));
			if (a = n[t - s], !i) return a;
		}
		let o = a, s = i.split("/");
		for (let e of s) e && (a = (0, c._)`${a}${(0, c.getProperty)((0, d.unescapeJsonPointer)(e))}`, o = (0, c._)`${o} && ${a}`);
		return o;
		function u(e, n) {
			return `Cannot access ${e} ${n} levels up, current level is ${t}`;
		}
	}
	e.getData = re;
})), Tt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.default = class extends Error {
		constructor(e) {
			super("validation failed"), this.errors = e, this.ajv = this.validation = !0;
		}
	};
})), Et = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = Ct();
	e.default = class extends Error {
		constructor(e, n, r, i) {
			super(i || `can't resolve reference ${r} from id ${n}`), this.missingRef = (0, t.resolveUrl)(e, n, r), this.missingSchema = (0, t.normalizeId)((0, t.getFullPath)(e, this.missingRef));
		}
	};
})), Dt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.resolveSchema = e.getCompilingSchema = e.resolveRef = e.compileSchema = e.SchemaEnv = void 0;
	var t = X(), n = Tt(), r = Q(), i = Ct(), a = Z(), o = wt(), s = class {
		constructor(e) {
			this.refs = {}, this.dynamicAnchors = {};
			let t;
			typeof e.schema == "object" && (t = e.schema), this.schema = e.schema, this.schemaId = e.schemaId, this.root = e.root || this, this.baseId = e.baseId ?? (0, i.normalizeId)(t?.[e.schemaId || "$id"]), this.schemaPath = e.schemaPath, this.localRefs = e.localRefs, this.meta = e.meta, this.$async = t?.$async, this.refs = {};
		}
	};
	e.SchemaEnv = s;
	function c(e) {
		let a = d.call(this, e);
		if (a) return a;
		let s = (0, i.getFullPath)(this.opts.uriResolver, e.root.baseId), { es5: c, lines: l } = this.opts.code, { ownProperties: u } = this.opts, f = new t.CodeGen(this.scope, {
			es5: c,
			lines: l,
			ownProperties: u
		}), p;
		e.$async && (p = f.scopeValue("Error", {
			ref: n.default,
			code: (0, t._)`require("ajv/dist/runtime/validation_error").default`
		}));
		let m = f.scopeName("validate");
		e.validateName = m;
		let h = {
			gen: f,
			allErrors: this.opts.allErrors,
			data: r.default.data,
			parentData: r.default.parentData,
			parentDataProperty: r.default.parentDataProperty,
			dataNames: [r.default.data],
			dataPathArr: [t.nil],
			dataLevel: 0,
			dataTypes: [],
			definedProperties: /* @__PURE__ */ new Set(),
			topSchemaRef: f.scopeValue("schema", this.opts.code.source === !0 ? {
				ref: e.schema,
				code: (0, t.stringify)(e.schema)
			} : { ref: e.schema }),
			validateName: m,
			ValidationError: p,
			schema: e.schema,
			schemaEnv: e,
			rootId: s,
			baseId: e.baseId || s,
			schemaPath: t.nil,
			errSchemaPath: e.schemaPath || (this.opts.jtd ? "" : "#"),
			errorPath: (0, t._)`""`,
			opts: this.opts,
			self: this
		}, g;
		try {
			this._compilations.add(e), (0, o.validateFunctionCode)(h), f.optimize(this.opts.code.optimize);
			let n = f.toString();
			g = `${f.scopeRefs(r.default.scope)}return ${n}`, this.opts.code.process && (g = this.opts.code.process(g, e));
			let i = Function(`${r.default.self}`, `${r.default.scope}`, g)(this, this.scope.get());
			if (this.scope.value(m, { ref: i }), i.errors = null, i.schema = e.schema, i.schemaEnv = e, e.$async && (i.$async = !0), this.opts.code.source === !0 && (i.source = {
				validateName: m,
				validateCode: n,
				scopeValues: f._values
			}), this.opts.unevaluated) {
				let { props: e, items: n } = h;
				i.evaluated = {
					props: e instanceof t.Name ? void 0 : e,
					items: n instanceof t.Name ? void 0 : n,
					dynamicProps: e instanceof t.Name,
					dynamicItems: n instanceof t.Name
				}, i.source && (i.source.evaluated = (0, t.stringify)(i.evaluated));
			}
			return e.validate = i, e;
		} catch (t) {
			throw delete e.validate, delete e.validateName, g && this.logger.error("Error compiling schema, function code:", g), t;
		} finally {
			this._compilations.delete(e);
		}
	}
	e.compileSchema = c;
	function l(e, t, n) {
		n = (0, i.resolveUrl)(this.opts.uriResolver, t, n);
		let r = e.refs[n];
		if (r) return r;
		let a = p.call(this, e, n);
		if (a === void 0) {
			let r = e.localRefs?.[n], { schemaId: i } = this.opts;
			r && (a = new s({
				schema: r,
				schemaId: i,
				root: e,
				baseId: t
			}));
		}
		if (a !== void 0) return e.refs[n] = u.call(this, a);
	}
	e.resolveRef = l;
	function u(e) {
		return (0, i.inlineRef)(e.schema, this.opts.inlineRefs) ? e.schema : e.validate ? e : c.call(this, e);
	}
	function d(e) {
		for (let t of this._compilations) if (f(t, e)) return t;
	}
	e.getCompilingSchema = d;
	function f(e, t) {
		return e.schema === t.schema && e.root === t.root && e.baseId === t.baseId;
	}
	function p(e, t) {
		let n;
		for (; typeof (n = this.refs[t]) == "string";) t = n;
		return n || this.schemas[t] || m.call(this, e, t);
	}
	function m(e, t) {
		let n = this.opts.uriResolver.parse(t), r = (0, i._getFullPath)(this.opts.uriResolver, n), a = (0, i.getFullPath)(this.opts.uriResolver, e.baseId, void 0);
		if (Object.keys(e.schema).length > 0 && r === a) return g.call(this, n, e);
		let o = (0, i.normalizeId)(r), l = this.refs[o] || this.schemas[o];
		if (typeof l == "string") {
			let t = m.call(this, e, l);
			return typeof t?.schema == "object" ? g.call(this, n, t) : void 0;
		}
		if (typeof l?.schema == "object") {
			if (l.validate || c.call(this, l), o === (0, i.normalizeId)(t)) {
				let { schema: t } = l, { schemaId: n } = this.opts, r = t[n];
				return r && (a = (0, i.resolveUrl)(this.opts.uriResolver, a, r)), new s({
					schema: t,
					schemaId: n,
					root: e,
					baseId: a
				});
			}
			return g.call(this, n, l);
		}
	}
	e.resolveSchema = m;
	var h = /* @__PURE__ */ new Set([
		"properties",
		"patternProperties",
		"enum",
		"dependencies",
		"definitions"
	]);
	function g(e, { baseId: t, schema: n, root: r }) {
		if (e.fragment?.[0] !== "/") return;
		for (let r of e.fragment.slice(1).split("/")) {
			if (typeof n == "boolean") return;
			let e = n[(0, a.unescapeFragment)(r)];
			if (e === void 0) return;
			n = e;
			let o = typeof n == "object" && n[this.opts.schemaId];
			!h.has(r) && o && (t = (0, i.resolveUrl)(this.opts.uriResolver, t, o));
		}
		let o;
		if (typeof n != "boolean" && n.$ref && !(0, a.schemaHasRulesButRef)(n, this.RULES)) {
			let e = (0, i.resolveUrl)(this.opts.uriResolver, t, n.$ref);
			o = m.call(this, r, e);
		}
		let { schemaId: c } = this.opts;
		if (o ||= new s({
			schema: n,
			schemaId: c,
			root: r,
			baseId: t
		}), o.schema !== o.root.schema) return o;
	}
})), Ot = /* @__PURE__ */ r({
	$id: () => kt,
	additionalProperties: () => !1,
	default: () => Pt,
	description: () => At,
	properties: () => Nt,
	required: () => Mt,
	type: () => jt
}), kt, At, jt, Mt, Nt, Pt, Ft = n((() => {
	kt = "https://raw.githubusercontent.com/ajv-validator/ajv/master/lib/refs/data.json#", At = "Meta-schema for $data reference (JSON AnySchema extension proposal)", jt = "object", Mt = ["$data"], Nt = { $data: {
		type: "string",
		anyOf: [{ format: "relative-json-pointer" }, { format: "json-pointer" }]
	} }, Pt = {
		$id: kt,
		description: At,
		type: jt,
		required: Mt,
		properties: Nt,
		additionalProperties: !1
	};
})), It = /* @__PURE__ */ i(((e, t) => {
	var n = RegExp.prototype.test.bind(/^[\da-f]{8}-[\da-f]{4}-[\da-f]{4}-[\da-f]{4}-[\da-f]{12}$/iu), r = RegExp.prototype.test.bind(/^(?:(?:25[0-5]|2[0-4]\d|1\d{2}|[1-9]\d|\d)\.){3}(?:25[0-5]|2[0-4]\d|1\d{2}|[1-9]\d|\d)$/u), i = RegExp.prototype.test.bind(/^[\da-f]{2}$/iu), a = RegExp.prototype.test.bind(/^[\da-z\-._~]$/iu), o = RegExp.prototype.test.bind(/^[\da-z\-._~!$&'()*+,;=:@/]$/iu);
	function s(e) {
		let t = "", n = 0, r = 0;
		for (r = 0; r < e.length; r++) if (n = e[r].charCodeAt(0), n !== 48) {
			if (!(n >= 48 && n <= 57 || n >= 65 && n <= 70 || n >= 97 && n <= 102)) return "";
			t += e[r];
			break;
		}
		for (r += 1; r < e.length; r++) {
			if (n = e[r].charCodeAt(0), !(n >= 48 && n <= 57 || n >= 65 && n <= 70 || n >= 97 && n <= 102)) return "";
			t += e[r];
		}
		return t;
	}
	var c = RegExp.prototype.test.bind(/[^!"$&'()*+,\-.;=_`a-z{}~]/u);
	function l(e) {
		return e.length = 0, !0;
	}
	function u(e, t, n) {
		if (e.length) {
			let r = s(e);
			if (r !== "") t.push(r);
			else return n.error = !0, !1;
			e.length = 0;
		}
		return !0;
	}
	function d(e) {
		let t = 0, n = {
			error: !1,
			address: "",
			zone: ""
		}, r = [], i = [], a = !1, o = !1, c = u;
		for (let s = 0; s < e.length; s++) {
			let u = e[s];
			if (u !== "[" && u !== "]") {
				if (u === ":") {
					if (a === !0 && (o = !0), !c(i, r, n)) break;
					if (++t > 7) {
						n.error = !0;
						break;
					}
					s > 0 && e[s - 1] === ":" && (a = !0), r.push(":");
				} else if (u === "%") {
					if (!c(i, r, n)) break;
					c = l;
				} else {
					i.push(u);
					continue;
				}
			}
		}
		return i.length && (c === l ? n.zone = i.join("") : o ? r.push(i.join("")) : r.push(s(i))), n.address = r.join(""), n;
	}
	function f(e) {
		if (p(e, ":") < 2) return {
			host: e,
			isIPV6: !1
		};
		let t = d(e);
		if (t.error) return {
			host: e,
			isIPV6: !1
		};
		{
			let e = t.address, n = t.address;
			return t.zone && (e += "%" + t.zone, n += "%25" + t.zone), {
				host: e,
				isIPV6: !0,
				escapedHost: n
			};
		}
	}
	function p(e, t) {
		let n = 0;
		for (let r = 0; r < e.length; r++) e[r] === t && n++;
		return n;
	}
	function m(e) {
		let t = e, n = [], r = -1, i = 0;
		for (; i = t.length;) {
			if (i === 1) {
				if (t === ".") break;
				if (t === "/") {
					n.push("/");
					break;
				}
				n.push(t);
				break;
			}
			if (i === 2) {
				if (t[0] === ".") {
					if (t[1] === ".") break;
					if (t[1] === "/") {
						t = t.slice(2);
						continue;
					}
				} else if (t[0] === "/" && (t[1] === "." || t[1] === "/")) {
					n.push("/");
					break;
				}
			} else if (i === 3 && t === "/..") {
				n.length !== 0 && n.pop(), n.push("/");
				break;
			}
			if (t[0] === ".") {
				if (t[1] === ".") {
					if (t[2] === "/") {
						t = t.slice(3);
						continue;
					}
				} else if (t[1] === "/") {
					t = t.slice(2);
					continue;
				}
			} else if (t[0] === "/" && t[1] === ".") {
				if (t[2] === "/") {
					t = t.slice(2);
					continue;
				}
				if (t[2] === "." && t[3] === "/") {
					t = t.slice(3), n.length !== 0 && n.pop();
					continue;
				}
			}
			if ((r = t.indexOf("/", 1)) === -1) {
				n.push(t);
				break;
			}
			n.push(t.slice(0, r)), t = t.slice(r);
		}
		return n.join("");
	}
	var h = {
		"@": "%40",
		"/": "%2F",
		"?": "%3F",
		"#": "%23",
		":": "%3A"
	}, g = /[@/?#:]/g, _ = /[@/?#]/g;
	function v(e, t) {
		let n = t ? _ : g;
		return n.lastIndex = 0, e.replace(n, (e) => h[e]);
	}
	function y(e, t = !1) {
		if (e.indexOf("%") === -1) return e;
		let n = "";
		for (let r = 0; r < e.length; r++) {
			if (e[r] === "%" && r + 2 < e.length) {
				let o = e.slice(r + 1, r + 3);
				if (i(o)) {
					let e = o.toUpperCase(), i = String.fromCharCode(parseInt(e, 16));
					t && a(i) ? n += i : n += "%" + e, r += 2;
					continue;
				}
			}
			n += e[r];
		}
		return n;
	}
	function b(e) {
		let t = "";
		for (let n = 0; n < e.length; n++) {
			if (e[n] === "%" && n + 2 < e.length) {
				let r = e.slice(n + 1, n + 3);
				if (i(r)) {
					let e = r.toUpperCase(), i = String.fromCharCode(parseInt(e, 16));
					i !== "." && a(i) ? t += i : t += "%" + e, n += 2;
					continue;
				}
			}
			o(e[n]) ? t += e[n] : t += escape(e[n]);
		}
		return t;
	}
	function x(e) {
		let t = "";
		for (let n = 0; n < e.length; n++) {
			if (e[n] === "%" && n + 2 < e.length) {
				let r = e.slice(n + 1, n + 3);
				if (i(r)) {
					t += "%" + r.toUpperCase(), n += 2;
					continue;
				}
			}
			t += escape(e[n]);
		}
		return t;
	}
	function S(e) {
		let t = [];
		if (e.userinfo !== void 0 && (t.push(e.userinfo), t.push("@")), e.host !== void 0) {
			let n = unescape(e.host);
			if (!r(n)) {
				let e = f(n);
				n = e.isIPV6 === !0 ? `[${e.escapedHost}]` : v(n, !1);
			}
			t.push(n);
		}
		return (typeof e.port == "number" || typeof e.port == "string") && (t.push(":"), t.push(String(e.port))), t.length ? t.join("") : void 0;
	}
	t.exports = {
		nonSimpleDomain: c,
		recomposeAuthority: S,
		reescapeHostDelimiters: v,
		normalizePercentEncoding: y,
		normalizePathEncoding: b,
		escapePreservingEscapes: x,
		removeDotSegments: m,
		isIPv4: r,
		isUUID: n,
		normalizeIPv6: f,
		stringArrayToHexStripped: s
	};
})), Lt = /* @__PURE__ */ i(((e, t) => {
	var { isUUID: n } = It(), r = /([\da-z][\d\-a-z]{0,31}):((?:[\w!$'()*+,\-.:;=@]|%[\da-f]{2})+)/iu, i = [
		"http",
		"https",
		"ws",
		"wss",
		"urn",
		"urn:uuid"
	];
	function a(e) {
		return i.indexOf(e) !== -1;
	}
	function o(e) {
		return e.secure === !0 ? !0 : e.secure === !1 ? !1 : e.scheme ? e.scheme.length === 3 && (e.scheme[0] === "w" || e.scheme[0] === "W") && (e.scheme[1] === "s" || e.scheme[1] === "S") && (e.scheme[2] === "s" || e.scheme[2] === "S") : !1;
	}
	function s(e) {
		return e.host || (e.error = e.error || "HTTP URIs must have a host."), e;
	}
	function c(e) {
		let t = String(e.scheme).toLowerCase() === "https";
		return (e.port === (t ? 443 : 80) || e.port === "") && (e.port = void 0), e.path ||= "/", e;
	}
	function l(e) {
		return e.secure = o(e), e.resourceName = (e.path || "/") + (e.query ? "?" + e.query : ""), e.path = void 0, e.query = void 0, e;
	}
	function u(e) {
		if ((e.port === (o(e) ? 443 : 80) || e.port === "") && (e.port = void 0), typeof e.secure == "boolean" && (e.scheme = e.secure ? "wss" : "ws", e.secure = void 0), e.resourceName) {
			let [t, n] = e.resourceName.split("?");
			e.path = t && t !== "/" ? t : void 0, e.query = n, e.resourceName = void 0;
		}
		return e.fragment = void 0, e;
	}
	function d(e, t) {
		if (!e.path) return e.error = "URN can not be parsed", e;
		let n = e.path.match(r);
		if (n) {
			let r = t.scheme || e.scheme || "urn";
			e.nid = n[1].toLowerCase(), e.nss = n[2];
			let i = y(`${r}:${t.nid || e.nid}`);
			e.path = void 0, i && (e = i.parse(e, t));
		} else e.error = e.error || "URN can not be parsed.";
		return e;
	}
	function f(e, t) {
		if (e.nid === void 0) throw Error("URN without nid cannot be serialized");
		let n = t.scheme || e.scheme || "urn", r = e.nid.toLowerCase(), i = y(`${n}:${t.nid || r}`);
		i && (e = i.serialize(e, t));
		let a = e, o = e.nss;
		return a.path = `${r || t.nid}:${o}`, t.skipEscape = !0, a;
	}
	function p(e, t) {
		let r = e;
		return r.uuid = r.nss, r.nss = void 0, t.tolerant || r.uuid && n(r.uuid) || (r.error = r.error || "UUID is not valid."), r;
	}
	function m(e) {
		let t = e;
		return t.nss = (e.uuid || "").toLowerCase(), t;
	}
	var h = {
		scheme: "http",
		domainHost: !0,
		parse: s,
		serialize: c
	}, g = {
		scheme: "https",
		domainHost: h.domainHost,
		parse: s,
		serialize: c
	}, _ = {
		scheme: "ws",
		domainHost: !0,
		parse: l,
		serialize: u
	}, v = {
		http: h,
		https: g,
		ws: _,
		wss: {
			scheme: "wss",
			domainHost: _.domainHost,
			parse: _.parse,
			serialize: _.serialize
		},
		urn: {
			scheme: "urn",
			parse: d,
			serialize: f,
			skipNormalize: !0
		},
		"urn:uuid": {
			scheme: "urn:uuid",
			parse: p,
			serialize: m,
			skipNormalize: !0
		}
	};
	Object.setPrototypeOf(v, null);
	function y(e) {
		return e && (v[e] || v[e.toLowerCase()]) || void 0;
	}
	t.exports = {
		wsIsSecure: o,
		SCHEMES: v,
		isValidSchemeName: a,
		getSchemeHandler: y
	};
})), Rt = /* @__PURE__ */ i(((e, t) => {
	var { normalizeIPv6: n, removeDotSegments: r, recomposeAuthority: i, normalizePercentEncoding: a, normalizePathEncoding: o, escapePreservingEscapes: s, reescapeHostDelimiters: c, isIPv4: l, nonSimpleDomain: u } = It(), { SCHEMES: d, getSchemeHandler: f } = Lt();
	function p(e, t) {
		return typeof e == "string" ? e = S(e, t) : typeof e == "object" && (e = x(_(e, t), t)), e;
	}
	function m(e, t, n) {
		let r = n ? Object.assign({ scheme: "null" }, n) : { scheme: "null" }, i = h(x(e, r), x(t, r), r, !0);
		return r.skipEscape = !0, _(i, r);
	}
	function h(e, t, n, i) {
		let a = {};
		return i || (e = x(_(e, n), n), t = x(_(t, n), n)), n ||= {}, !n.tolerant && t.scheme ? (a.scheme = t.scheme, a.userinfo = t.userinfo, a.host = t.host, a.port = t.port, a.path = r(t.path || ""), a.query = t.query) : (t.userinfo !== void 0 || t.host !== void 0 || t.port !== void 0 ? (a.userinfo = t.userinfo, a.host = t.host, a.port = t.port, a.path = r(t.path || ""), a.query = t.query) : (t.path ? (t.path[0] === "/" ? a.path = r(t.path) : (a.path = (e.userinfo !== void 0 || e.host !== void 0 || e.port !== void 0) && !e.path ? "/" + t.path : e.path ? e.path.slice(0, e.path.lastIndexOf("/") + 1) + t.path : t.path, a.path = r(a.path)), a.query = t.query) : (a.path = e.path, a.query = t.query === void 0 ? e.query : t.query), a.userinfo = e.userinfo, a.host = e.host, a.port = e.port), a.scheme = e.scheme), a.fragment = t.fragment, a;
	}
	function g(e, t, n) {
		let r = w(e, n), i = w(t, n);
		return r !== void 0 && i !== void 0 && r.toLowerCase() === i.toLowerCase();
	}
	function _(e, t) {
		let n = {
			host: e.host,
			scheme: e.scheme,
			userinfo: e.userinfo,
			port: e.port,
			path: e.path,
			query: e.query,
			nid: e.nid,
			nss: e.nss,
			uuid: e.uuid,
			fragment: e.fragment,
			reference: e.reference,
			resourceName: e.resourceName,
			secure: e.secure,
			error: ""
		}, o = Object.assign({}, t), c = [], l = f(o.scheme || n.scheme);
		l && l.serialize && l.serialize(n, o), n.path !== void 0 && (o.skipEscape ? n.path = a(n.path) : (n.path = s(n.path), n.scheme !== void 0 && (n.path = n.path.split("%3A").join(":")))), o.reference !== "suffix" && n.scheme && c.push(n.scheme, ":");
		let u = i(n);
		if (u !== void 0 && (o.reference !== "suffix" && c.push("//"), c.push(u), n.path && n.path[0] !== "/" && c.push("/")), n.path !== void 0) {
			let e = n.path;
			o.absolutePath || l && l.absolutePath || (e = r(e)), u === void 0 && e[0] === "/" && e[1] === "/" && (e = "/%2F" + e.slice(2)), c.push(e);
		}
		return n.query !== void 0 && c.push("?", n.query), n.fragment !== void 0 && c.push("#", n.fragment), c.join("");
	}
	var v = /^(?:([^#/:?]+):)?(?:\/\/((?:([^#/?@]*)@)?(\[[^#/?\]]+\]|[^#/:?]*)(?::(\d*))?))?([^#?]*)(?:\?([^#]*))?(?:#((?:.|[\n\r])*))?/u;
	function y(e, t) {
		if (t[2] !== void 0 && e.path && e.path[0] !== "/") return "URI path must start with \"/\" when authority is present.";
		if (typeof e.port == "number" && (e.port < 0 || e.port > 65535)) return "URI port is malformed.";
	}
	function b(e, t) {
		let r = Object.assign({}, t), i = {
			scheme: void 0,
			userinfo: void 0,
			host: "",
			port: void 0,
			path: "",
			query: void 0,
			fragment: void 0
		}, a = !1, s = !1;
		r.reference === "suffix" && (e = r.scheme ? r.scheme + ":" + e : "//" + e);
		let d = e.match(v);
		if (d) {
			i.scheme = d[1], i.userinfo = d[3], i.host = d[4], i.port = parseInt(d[5], 10), i.path = d[6] || "", i.query = d[7], i.fragment = d[8], isNaN(i.port) && (i.port = d[5]);
			let t = y(i, d);
			if (t !== void 0 && (i.error = i.error || t, a = !0), i.host) {
				if (l(i.host) === !1) {
					let e = n(i.host);
					i.host = e.host.toLowerCase(), s = e.isIPV6;
				} else s = !0;
			}
			i.reference = i.scheme === void 0 && i.userinfo === void 0 && i.host === void 0 && i.port === void 0 && i.query === void 0 && !i.path ? "same-document" : i.scheme === void 0 ? "relative" : i.fragment === void 0 ? "absolute" : "uri", r.reference && r.reference !== "suffix" && r.reference !== i.reference && (i.error = i.error || "URI is not a " + r.reference + " reference.");
			let p = f(r.scheme || i.scheme);
			if (!r.unicodeSupport && (!p || !p.unicodeSupport) && i.host && (r.domainHost || p && p.domainHost) && s === !1 && u(i.host)) try {
				i.host = URL.domainToASCII(i.host.toLowerCase());
			} catch (e) {
				i.error = i.error || "Host's domain name can not be converted to ASCII: " + e;
			}
			if ((!p || p && !p.skipNormalize) && (e.indexOf("%") !== -1 && (i.scheme !== void 0 && (i.scheme = unescape(i.scheme)), i.host !== void 0 && (i.host = c(unescape(i.host), s))), i.path &&= o(i.path), i.fragment)) try {
				i.fragment = encodeURI(decodeURIComponent(i.fragment));
			} catch {
				i.error = i.error || "URI malformed";
			}
			p && p.parse && p.parse(i, r);
		} else i.error = i.error || "URI can not be parsed.";
		return {
			parsed: i,
			malformedAuthorityOrPort: a
		};
	}
	function x(e, t) {
		return b(e, t).parsed;
	}
	function S(e, t) {
		return C(e, t).normalized;
	}
	function C(e, t) {
		let { parsed: n, malformedAuthorityOrPort: r } = b(e, t);
		return {
			normalized: r ? e : _(n, t),
			malformedAuthorityOrPort: r
		};
	}
	function w(e, t) {
		if (typeof e == "string") {
			let { normalized: n, malformedAuthorityOrPort: r } = C(e, t);
			return r ? void 0 : n;
		}
		if (typeof e == "object") return _(e, t);
	}
	var T = {
		SCHEMES: d,
		normalize: p,
		resolve: m,
		resolveComponent: h,
		equal: g,
		serialize: _,
		parse: x
	};
	t.exports = T, t.exports.default = T, t.exports.fastUri = T;
})), zt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = Rt();
	t.code = "require(\"ajv/dist/runtime/uri\").default", e.default = t;
})), Bt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.CodeGen = e.Name = e.nil = e.stringify = e.str = e._ = e.KeywordCxt = void 0;
	var n = wt();
	Object.defineProperty(e, "KeywordCxt", {
		enumerable: !0,
		get: function() {
			return n.KeywordCxt;
		}
	});
	var r = X();
	Object.defineProperty(e, "_", {
		enumerable: !0,
		get: function() {
			return r._;
		}
	}), Object.defineProperty(e, "str", {
		enumerable: !0,
		get: function() {
			return r.str;
		}
	}), Object.defineProperty(e, "stringify", {
		enumerable: !0,
		get: function() {
			return r.stringify;
		}
	}), Object.defineProperty(e, "nil", {
		enumerable: !0,
		get: function() {
			return r.nil;
		}
	}), Object.defineProperty(e, "Name", {
		enumerable: !0,
		get: function() {
			return r.Name;
		}
	}), Object.defineProperty(e, "CodeGen", {
		enumerable: !0,
		get: function() {
			return r.CodeGen;
		}
	});
	var i = Tt(), a = Et(), o = ht(), s = Dt(), c = X(), l = Ct(), u = _t(), d = Z(), f = (Ft(), t(Ot).default), p = zt(), m = (e, t) => new RegExp(e, t);
	m.code = "new RegExp";
	var h = [
		"removeAdditional",
		"useDefaults",
		"coerceTypes"
	], g = /* @__PURE__ */ new Set([
		"validate",
		"serialize",
		"parse",
		"wrapper",
		"root",
		"schema",
		"keyword",
		"pattern",
		"formats",
		"validate$data",
		"func",
		"obj",
		"Error"
	]), _ = {
		errorDataPath: "",
		format: "`validateFormats: false` can be used instead.",
		nullable: "\"nullable\" keyword is supported by default.",
		jsonPointers: "Deprecated jsPropertySyntax can be used instead.",
		extendRefs: "Deprecated ignoreKeywordsWithRef can be used instead.",
		missingRefs: "Pass empty schema with $id that should be ignored to ajv.addSchema.",
		processCode: "Use option `code: {process: (code, schemaEnv: object) => string}`",
		sourceCode: "Use option `code: {source: true}`",
		strictDefaults: "It is default now, see option `strict`.",
		strictKeywords: "It is default now, see option `strict`.",
		uniqueItems: "\"uniqueItems\" keyword is always validated.",
		unknownFormats: "Disable strict mode or pass `true` to `ajv.addFormat` (or `formats` option).",
		cache: "Map is used as cache, schema object as key.",
		serialize: "Map is used as cache, schema object as key.",
		ajvErrors: "It is default now."
	}, v = {
		ignoreKeywordsWithRef: "",
		jsPropertySyntax: "",
		unicode: "\"minLength\"/\"maxLength\" account for unicode characters by default."
	}, y = 200;
	function b(e) {
		let t = e.strict, n = e.code?.optimize, r = n === !0 || n === void 0 ? 1 : n || 0, i = e.code?.regExp ?? m, a = e.uriResolver ?? p.default;
		return {
			strictSchema: e.strictSchema ?? t ?? !0,
			strictNumbers: e.strictNumbers ?? t ?? !0,
			strictTypes: e.strictTypes ?? t ?? "log",
			strictTuples: e.strictTuples ?? t ?? "log",
			strictRequired: e.strictRequired ?? t ?? !1,
			code: e.code ? {
				...e.code,
				optimize: r,
				regExp: i
			} : {
				optimize: r,
				regExp: i
			},
			loopRequired: e.loopRequired ?? y,
			loopEnum: e.loopEnum ?? y,
			meta: e.meta ?? !0,
			messages: e.messages ?? !0,
			inlineRefs: e.inlineRefs ?? !0,
			schemaId: e.schemaId ?? "$id",
			addUsedSchema: e.addUsedSchema ?? !0,
			validateSchema: e.validateSchema ?? !0,
			validateFormats: e.validateFormats ?? !0,
			unicodeRegExp: e.unicodeRegExp ?? !0,
			int32range: e.int32range ?? !0,
			uriResolver: a
		};
	}
	var x = class {
		constructor(e = {}) {
			this.schemas = {}, this.refs = {}, this.formats = {}, this._compilations = /* @__PURE__ */ new Set(), this._loading = {}, this._cache = /* @__PURE__ */ new Map(), e = this.opts = {
				...e,
				...b(e)
			};
			let { es5: t, lines: n } = this.opts.code;
			this.scope = new c.ValueScope({
				scope: {},
				prefixes: g,
				es5: t,
				lines: n
			}), this.logger = k(e.logger);
			let r = e.validateFormats;
			e.validateFormats = !1, this.RULES = (0, o.getRules)(), S.call(this, _, e, "NOT SUPPORTED"), S.call(this, v, e, "DEPRECATED", "warn"), this._metaOpts = D.call(this), e.formats && T.call(this), this._addVocabularies(), this._addDefaultMetaSchema(), e.keywords && E.call(this, e.keywords), typeof e.meta == "object" && this.addMetaSchema(e.meta), w.call(this), e.validateFormats = r;
		}
		_addVocabularies() {
			this.addKeyword("$async");
		}
		_addDefaultMetaSchema() {
			let { $data: e, meta: t, schemaId: n } = this.opts, r = f;
			n === "id" && (r = { ...f }, r.id = r.$id, delete r.$id), t && e && this.addMetaSchema(r, r[n], !1);
		}
		defaultMeta() {
			let { meta: e, schemaId: t } = this.opts;
			return this.opts.defaultMeta = typeof e == "object" ? e[t] || e : void 0;
		}
		validate(e, t) {
			let n;
			if (typeof e == "string") {
				if (n = this.getSchema(e), !n) throw Error(`no schema with key or ref "${e}"`);
			} else n = this.compile(e);
			let r = n(t);
			return "$async" in n || (this.errors = n.errors), r;
		}
		compile(e, t) {
			let n = this._addSchema(e, t);
			return n.validate || this._compileSchemaEnv(n);
		}
		compileAsync(e, t) {
			if (typeof this.opts.loadSchema != "function") throw Error("options.loadSchema should be a function");
			let { loadSchema: n } = this.opts;
			return r.call(this, e, t);
			async function r(e, t) {
				await i.call(this, e.$schema);
				let n = this._addSchema(e, t);
				return n.validate || o.call(this, n);
			}
			async function i(e) {
				e && !this.getSchema(e) && await r.call(this, { $ref: e }, !0);
			}
			async function o(e) {
				try {
					return this._compileSchemaEnv(e);
				} catch (t) {
					if (!(t instanceof a.default)) throw t;
					return s.call(this, t), await c.call(this, t.missingSchema), o.call(this, e);
				}
			}
			function s({ missingSchema: e, missingRef: t }) {
				if (this.refs[e]) throw Error(`AnySchema ${e} is loaded but ${t} cannot be resolved`);
			}
			async function c(e) {
				let n = await l.call(this, e);
				this.refs[e] || await i.call(this, n.$schema), this.refs[e] || this.addSchema(n, e, t);
			}
			async function l(e) {
				let t = this._loading[e];
				if (t) return t;
				try {
					return await (this._loading[e] = n(e));
				} finally {
					delete this._loading[e];
				}
			}
		}
		addSchema(e, t, n, r = this.opts.validateSchema) {
			if (Array.isArray(e)) {
				for (let t of e) this.addSchema(t, void 0, n, r);
				return this;
			}
			let i;
			if (typeof e == "object") {
				let { schemaId: t } = this.opts;
				if (i = e[t], i !== void 0 && typeof i != "string") throw Error(`schema ${t} must be string`);
			}
			return t = (0, l.normalizeId)(t || i), this._checkUnique(t), this.schemas[t] = this._addSchema(e, n, t, r, !0), this;
		}
		addMetaSchema(e, t, n = this.opts.validateSchema) {
			return this.addSchema(e, t, !0, n), this;
		}
		validateSchema(e, t) {
			if (typeof e == "boolean") return !0;
			let n;
			if (n = e.$schema, n !== void 0 && typeof n != "string") throw Error("$schema must be a string");
			if (n = n || this.opts.defaultMeta || this.defaultMeta(), !n) return this.logger.warn("meta-schema not available"), this.errors = null, !0;
			let r = this.validate(n, e);
			if (!r && t) {
				let e = "schema is invalid: " + this.errorsText();
				if (this.opts.validateSchema === "log") this.logger.error(e);
				else throw Error(e);
			}
			return r;
		}
		getSchema(e) {
			let t;
			for (; typeof (t = C.call(this, e)) == "string";) e = t;
			if (t === void 0) {
				let { schemaId: n } = this.opts, r = new s.SchemaEnv({
					schema: {},
					schemaId: n
				});
				if (t = s.resolveSchema.call(this, r, e), !t) return;
				this.refs[e] = t;
			}
			return t.validate || this._compileSchemaEnv(t);
		}
		removeSchema(e) {
			if (e instanceof RegExp) return this._removeAllSchemas(this.schemas, e), this._removeAllSchemas(this.refs, e), this;
			switch (typeof e) {
				case "undefined": return this._removeAllSchemas(this.schemas), this._removeAllSchemas(this.refs), this._cache.clear(), this;
				case "string": {
					let t = C.call(this, e);
					return typeof t == "object" && this._cache.delete(t.schema), delete this.schemas[e], delete this.refs[e], this;
				}
				case "object": {
					let t = e;
					this._cache.delete(t);
					let n = e[this.opts.schemaId];
					return n && (n = (0, l.normalizeId)(n), delete this.schemas[n], delete this.refs[n]), this;
				}
				default: throw Error("ajv.removeSchema: invalid parameter");
			}
		}
		addVocabulary(e) {
			for (let t of e) this.addKeyword(t);
			return this;
		}
		addKeyword(e, t) {
			let n;
			if (typeof e == "string") n = e, typeof t == "object" && (this.logger.warn("these parameters are deprecated, see docs for addKeyword"), t.keyword = n);
			else if (typeof e == "object" && t === void 0) {
				if (t = e, n = t.keyword, Array.isArray(n) && !n.length) throw Error("addKeywords: keyword must be string or non-empty array");
			} else throw Error("invalid addKeywords parameters");
			if (j.call(this, n, t), !t) return (0, d.eachItem)(n, (e) => M.call(this, e)), this;
			P.call(this, t);
			let r = {
				...t,
				type: (0, u.getJSONTypes)(t.type),
				schemaType: (0, u.getJSONTypes)(t.schemaType)
			};
			return (0, d.eachItem)(n, r.type.length === 0 ? (e) => M.call(this, e, r) : (e) => r.type.forEach((t) => M.call(this, e, r, t))), this;
		}
		getKeyword(e) {
			let t = this.RULES.all[e];
			return typeof t == "object" ? t.definition : !!t;
		}
		removeKeyword(e) {
			let { RULES: t } = this;
			delete t.keywords[e], delete t.all[e];
			for (let n of t.rules) {
				let t = n.rules.findIndex((t) => t.keyword === e);
				t >= 0 && n.rules.splice(t, 1);
			}
			return this;
		}
		addFormat(e, t) {
			return typeof t == "string" && (t = new RegExp(t)), this.formats[e] = t, this;
		}
		errorsText(e = this.errors, { separator: t = ", ", dataVar: n = "data" } = {}) {
			return !e || e.length === 0 ? "No errors" : e.map((e) => `${n}${e.instancePath} ${e.message}`).reduce((e, n) => e + t + n);
		}
		$dataMetaSchema(e, t) {
			let n = this.RULES.all;
			e = JSON.parse(JSON.stringify(e));
			for (let r of t) {
				let t = r.split("/").slice(1), i = e;
				for (let e of t) i = i[e];
				for (let e in n) {
					let t = n[e];
					if (typeof t != "object") continue;
					let { $data: r } = t.definition, a = i[e];
					r && a && (i[e] = I(a));
				}
			}
			return e;
		}
		_removeAllSchemas(e, t) {
			for (let n in e) {
				let r = e[n];
				(!t || t.test(n)) && (typeof r == "string" ? delete e[n] : r && !r.meta && (this._cache.delete(r.schema), delete e[n]));
			}
		}
		_addSchema(e, t, n, r = this.opts.validateSchema, i = this.opts.addUsedSchema) {
			let a, { schemaId: o } = this.opts;
			if (typeof e == "object") a = e[o];
			else if (this.opts.jtd) throw Error("schema must be object");
			else if (typeof e != "boolean") throw Error("schema must be object or boolean");
			let c = this._cache.get(e);
			if (c !== void 0) return c;
			n = (0, l.normalizeId)(a || n);
			let u = l.getSchemaRefs.call(this, e, n);
			return c = new s.SchemaEnv({
				schema: e,
				schemaId: o,
				meta: t,
				baseId: n,
				localRefs: u
			}), this._cache.set(c.schema, c), i && !n.startsWith("#") && (n && this._checkUnique(n), this.refs[n] = c), r && this.validateSchema(e, !0), c;
		}
		_checkUnique(e) {
			if (this.schemas[e] || this.refs[e]) throw Error(`schema with key or id "${e}" already exists`);
		}
		_compileSchemaEnv(e) {
			/* istanbul ignore if */
			if (e.meta ? this._compileMetaSchema(e) : s.compileSchema.call(this, e), !e.validate) throw Error("ajv implementation error");
			return e.validate;
		}
		_compileMetaSchema(e) {
			let t = this.opts;
			this.opts = this._metaOpts;
			try {
				s.compileSchema.call(this, e);
			} finally {
				this.opts = t;
			}
		}
	};
	x.ValidationError = i.default, x.MissingRefError = a.default, e.default = x;
	function S(e, t, n, r = "error") {
		for (let i in e) {
			let a = i;
			a in t && this.logger[r](`${n}: option ${i}. ${e[a]}`);
		}
	}
	function C(e) {
		return e = (0, l.normalizeId)(e), this.schemas[e] || this.refs[e];
	}
	function w() {
		let e = this.opts.schemas;
		if (e) {
			if (Array.isArray(e)) this.addSchema(e);
			else for (let t in e) this.addSchema(e[t], t);
		}
	}
	function T() {
		for (let e in this.opts.formats) {
			let t = this.opts.formats[e];
			t && this.addFormat(e, t);
		}
	}
	function E(e) {
		if (Array.isArray(e)) this.addVocabulary(e);
		else {
			this.logger.warn("keywords option as map is deprecated, pass array");
			for (let t in e) {
				let n = e[t];
				n.keyword ||= t, this.addKeyword(n);
			}
		}
	}
	function D() {
		let e = { ...this.opts };
		for (let t of h) delete e[t];
		return e;
	}
	var O = {
		log() {},
		warn() {},
		error() {}
	};
	function k(e) {
		if (e === !1) return O;
		if (e === void 0) return console;
		if (e.log && e.warn && e.error) return e;
		throw Error("logger must implement log, warn and error methods");
	}
	var A = /^[a-z_$][a-z0-9_$:-]*$/i;
	function j(e, t) {
		let { RULES: n } = this;
		if ((0, d.eachItem)(e, (e) => {
			if (n.keywords[e]) throw Error(`Keyword ${e} is already defined`);
			if (!A.test(e)) throw Error(`Keyword ${e} has invalid name`);
		}), t && t.$data && !("code" in t || "validate" in t)) throw Error("$data keyword must have \"code\" or \"validate\" function");
	}
	function M(e, t, n) {
		var r;
		let i = t?.post;
		if (n && i) throw Error("keyword with \"post\" flag cannot have \"type\"");
		let { RULES: a } = this, o = i ? a.post : a.rules.find(({ type: e }) => e === n);
		if (o || (o = {
			type: n,
			rules: []
		}, a.rules.push(o)), a.keywords[e] = !0, !t) return;
		let s = {
			keyword: e,
			definition: {
				...t,
				type: (0, u.getJSONTypes)(t.type),
				schemaType: (0, u.getJSONTypes)(t.schemaType)
			}
		};
		t.before ? N.call(this, o, s, t.before) : o.rules.push(s), a.all[e] = s, (r = t.implements) == null || r.forEach((e) => this.addKeyword(e));
	}
	function N(e, t, n) {
		let r = e.rules.findIndex((e) => e.keyword === n);
		r >= 0 ? e.rules.splice(r, 0, t) : (e.rules.push(t), this.logger.warn(`rule ${n} is not defined`));
	}
	function P(e) {
		let { metaSchema: t } = e;
		t !== void 0 && (e.$data && this.opts.$data && (t = I(t)), e.validateSchema = this.compile(t, !0));
	}
	var F = { $ref: "https://raw.githubusercontent.com/ajv-validator/ajv/master/lib/refs/data.json#" };
	function I(e) {
		return { anyOf: [e, F] };
	}
})), Vt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.default = {
		keyword: "id",
		code() {
			throw Error("NOT SUPPORTED: keyword \"id\", use \"$id\" for schema ID");
		}
	};
})), Ht = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.callRef = e.getValidate = void 0;
	var t = Et(), n = $(), r = X(), i = Q(), a = Dt(), o = Z(), s = {
		keyword: "$ref",
		schemaType: "string",
		code(e) {
			let { gen: n, schema: i, it: o } = e, { baseId: s, schemaEnv: u, validateName: d, opts: f, self: p } = o, { root: m } = u;
			if ((i === "#" || i === "#/") && s === m.baseId) return g();
			let h = a.resolveRef.call(p, m, s, i);
			if (h === void 0) throw new t.default(o.opts.uriResolver, s, i);
			return h instanceof a.SchemaEnv ? _(h) : v(h);
			function g() {
				if (u === m) return l(e, d, u, u.$async);
				let t = n.scopeValue("root", { ref: m });
				return l(e, (0, r._)`${t}.validate`, m, m.$async);
			}
			function _(t) {
				l(e, c(e, t), t, t.$async);
			}
			function v(t) {
				let a = n.scopeValue("schema", f.code.source === !0 ? {
					ref: t,
					code: (0, r.stringify)(t)
				} : { ref: t }), o = n.name("valid"), s = e.subschema({
					schema: t,
					dataTypes: [],
					schemaPath: r.nil,
					topSchemaRef: a,
					errSchemaPath: i
				}, o);
				e.mergeEvaluated(s), e.ok(o);
			}
		}
	};
	function c(e, t) {
		let { gen: n } = e;
		return t.validate ? n.scopeValue("validate", { ref: t.validate }) : (0, r._)`${n.scopeValue("wrapper", { ref: t })}.validate`;
	}
	e.getValidate = c;
	function l(e, t, a, s) {
		let { gen: c, it: l } = e, { allErrors: u, schemaEnv: d, opts: f } = l, p = f.passContext ? i.default.this : r.nil;
		s ? m() : h();
		function m() {
			if (!d.$async) throw Error("async schema referenced by sync schema");
			let i = c.let("valid");
			c.try(() => {
				c.code((0, r._)`await ${(0, n.callValidateCode)(e, t, p)}`), _(t), u || c.assign(i, !0);
			}, (e) => {
				c.if((0, r._)`!(${e} instanceof ${l.ValidationError})`, () => c.throw(e)), g(e), u || c.assign(i, !1);
			}), e.ok(i);
		}
		function h() {
			e.result((0, n.callValidateCode)(e, t, p), () => _(t), () => g(t));
		}
		function g(e) {
			let t = (0, r._)`${e}.errors`;
			c.assign(i.default.vErrors, (0, r._)`${i.default.vErrors} === null ? ${t} : ${i.default.vErrors}.concat(${t})`), c.assign(i.default.errors, (0, r._)`${i.default.vErrors}.length`);
		}
		function _(e) {
			if (!l.opts.unevaluated) return;
			let t = a?.validate?.evaluated;
			if (l.props !== !0) {
				if (t && !t.dynamicProps) t.props !== void 0 && (l.props = o.mergeEvaluated.props(c, t.props, l.props));
				else {
					let t = c.var("props", (0, r._)`${e}.evaluated.props`);
					l.props = o.mergeEvaluated.props(c, t, l.props, r.Name);
				}
			}
			if (l.items !== !0) {
				if (t && !t.dynamicItems) t.items !== void 0 && (l.items = o.mergeEvaluated.items(c, t.items, l.items));
				else {
					let t = c.var("items", (0, r._)`${e}.evaluated.items`);
					l.items = o.mergeEvaluated.items(c, t, l.items, r.Name);
				}
			}
		}
	}
	e.callRef = l, e.default = s;
})), Ut = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = Vt(), n = Ht();
	e.default = [
		"$schema",
		"$id",
		"$defs",
		"$vocabulary",
		{ keyword: "$comment" },
		"definitions",
		t.default,
		n.default
	];
})), Wt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X(), n = t.operators, r = {
		maximum: {
			okStr: "<=",
			ok: n.LTE,
			fail: n.GT
		},
		minimum: {
			okStr: ">=",
			ok: n.GTE,
			fail: n.LT
		},
		exclusiveMaximum: {
			okStr: "<",
			ok: n.LT,
			fail: n.GTE
		},
		exclusiveMinimum: {
			okStr: ">",
			ok: n.GT,
			fail: n.LTE
		}
	};
	e.default = {
		keyword: Object.keys(r),
		type: "number",
		schemaType: "number",
		$data: !0,
		error: {
			message: ({ keyword: e, schemaCode: n }) => (0, t.str)`must be ${r[e].okStr} ${n}`,
			params: ({ keyword: e, schemaCode: n }) => (0, t._)`{comparison: ${r[e].okStr}, limit: ${n}}`
		},
		code(e) {
			let { keyword: n, data: i, schemaCode: a } = e;
			e.fail$data((0, t._)`${i} ${r[n].fail} ${a} || isNaN(${i})`);
		}
	};
})), Gt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X();
	e.default = {
		keyword: "multipleOf",
		type: "number",
		schemaType: "number",
		$data: !0,
		error: {
			message: ({ schemaCode: e }) => (0, t.str)`must be multiple of ${e}`,
			params: ({ schemaCode: e }) => (0, t._)`{multipleOf: ${e}}`
		},
		code(e) {
			let { gen: n, data: r, schemaCode: i, it: a } = e, o = a.opts.multipleOfPrecision, s = n.let("res"), c = o ? (0, t._)`Math.abs(Math.round(${s}) - ${s}) > 1e-${o}` : (0, t._)`${s} !== parseInt(${s})`;
			e.fail$data((0, t._)`(${i} === 0 || (${s} = ${r}/${i}, ${c}))`);
		}
	};
})), Kt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	function t(e) {
		let t = e.length, n = 0, r = 0, i;
		for (; r < t;) n++, i = e.charCodeAt(r++), i >= 55296 && i <= 56319 && r < t && (i = e.charCodeAt(r), (i & 64512) == 56320 && r++);
		return n;
	}
	e.default = t, t.code = "require(\"ajv/dist/runtime/ucs2length\").default";
})), qt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X(), n = Z(), r = Kt();
	e.default = {
		keyword: ["maxLength", "minLength"],
		type: "string",
		schemaType: "number",
		$data: !0,
		error: {
			message({ keyword: e, schemaCode: n }) {
				let r = e === "maxLength" ? "more" : "fewer";
				return (0, t.str)`must NOT have ${r} than ${n} characters`;
			},
			params: ({ schemaCode: e }) => (0, t._)`{limit: ${e}}`
		},
		code(e) {
			let { keyword: i, data: a, schemaCode: o, it: s } = e, c = i === "maxLength" ? t.operators.GT : t.operators.LT, l = s.opts.unicode === !1 ? (0, t._)`${a}.length` : (0, t._)`${(0, n.useFunc)(e.gen, r.default)}(${a})`;
			e.fail$data((0, t._)`${l} ${c} ${o}`);
		}
	};
})), Jt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = $(), n = Z(), r = X();
	e.default = {
		keyword: "pattern",
		type: "string",
		schemaType: "string",
		$data: !0,
		error: {
			message: ({ schemaCode: e }) => (0, r.str)`must match pattern "${e}"`,
			params: ({ schemaCode: e }) => (0, r._)`{pattern: ${e}}`
		},
		code(e) {
			let { gen: i, data: a, $data: o, schema: s, schemaCode: c, it: l } = e, u = l.opts.unicodeRegExp ? "u" : "";
			if (o) {
				let { regExp: t } = l.opts.code, o = t.code === "new RegExp" ? (0, r._)`new RegExp` : (0, n.useFunc)(i, t), s = i.let("valid");
				i.try(() => i.assign(s, (0, r._)`${o}(${c}, ${u}).test(${a})`), () => i.assign(s, !1)), e.fail$data((0, r._)`!${s}`);
			} else {
				let n = (0, t.usePattern)(e, s);
				e.fail$data((0, r._)`!${n}.test(${a})`);
			}
		}
	};
})), Yt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X();
	e.default = {
		keyword: ["maxProperties", "minProperties"],
		type: "object",
		schemaType: "number",
		$data: !0,
		error: {
			message({ keyword: e, schemaCode: n }) {
				let r = e === "maxProperties" ? "more" : "fewer";
				return (0, t.str)`must NOT have ${r} than ${n} properties`;
			},
			params: ({ schemaCode: e }) => (0, t._)`{limit: ${e}}`
		},
		code(e) {
			let { keyword: n, data: r, schemaCode: i } = e, a = n === "maxProperties" ? t.operators.GT : t.operators.LT;
			e.fail$data((0, t._)`Object.keys(${r}).length ${a} ${i}`);
		}
	};
})), Xt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = $(), n = X(), r = Z();
	e.default = {
		keyword: "required",
		type: "object",
		schemaType: "array",
		$data: !0,
		error: {
			message: ({ params: { missingProperty: e } }) => (0, n.str)`must have required property '${e}'`,
			params: ({ params: { missingProperty: e } }) => (0, n._)`{missingProperty: ${e}}`
		},
		code(e) {
			let { gen: i, schema: a, schemaCode: o, data: s, $data: c, it: l } = e, { opts: u } = l;
			if (!c && a.length === 0) return;
			let d = a.length >= u.loopRequired;
			if (l.allErrors ? f() : p(), u.strictRequired) {
				let t = e.parentSchema.properties, { definedProperties: n } = e.it;
				for (let e of a) if (t?.[e] === void 0 && !n.has(e)) {
					let t = `required property "${e}" is not defined at "${l.schemaEnv.baseId + l.errSchemaPath}" (strictRequired)`;
					(0, r.checkStrictMode)(l, t, l.opts.strictRequired);
				}
			}
			function f() {
				if (d || c) e.block$data(n.nil, m);
				else for (let n of a) (0, t.checkReportMissingProp)(e, n);
			}
			function p() {
				let n = i.let("missing");
				if (d || c) {
					let t = i.let("valid", !0);
					e.block$data(t, () => h(n, t)), e.ok(t);
				} else i.if((0, t.checkMissingProp)(e, a, n)), (0, t.reportMissingProp)(e, n), i.else();
			}
			function m() {
				i.forOf("prop", o, (n) => {
					e.setParams({ missingProperty: n }), i.if((0, t.noPropertyInData)(i, s, n, u.ownProperties), () => e.error());
				});
			}
			function h(r, a) {
				e.setParams({ missingProperty: r }), i.forOf(r, o, () => {
					i.assign(a, (0, t.propertyInData)(i, s, r, u.ownProperties)), i.if((0, n.not)(a), () => {
						e.error(), i.break();
					});
				}, n.nil);
			}
		}
	};
})), Zt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X();
	e.default = {
		keyword: ["maxItems", "minItems"],
		type: "array",
		schemaType: "number",
		$data: !0,
		error: {
			message({ keyword: e, schemaCode: n }) {
				let r = e === "maxItems" ? "more" : "fewer";
				return (0, t.str)`must NOT have ${r} than ${n} items`;
			},
			params: ({ schemaCode: e }) => (0, t._)`{limit: ${e}}`
		},
		code(e) {
			let { keyword: n, data: r, schemaCode: i } = e, a = n === "maxItems" ? t.operators.GT : t.operators.LT;
			e.fail$data((0, t._)`${r}.length ${a} ${i}`);
		}
	};
})), Qt = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = xt();
	t.code = "require(\"ajv/dist/runtime/equal\").default", e.default = t;
})), $t = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = _t(), n = X(), r = Z(), i = Qt();
	e.default = {
		keyword: "uniqueItems",
		type: "array",
		schemaType: "boolean",
		$data: !0,
		error: {
			message: ({ params: { i: e, j: t } }) => (0, n.str)`must NOT have duplicate items (items ## ${t} and ${e} are identical)`,
			params: ({ params: { i: e, j: t } }) => (0, n._)`{i: ${e}, j: ${t}}`
		},
		code(e) {
			let { gen: a, data: o, $data: s, schema: c, parentSchema: l, schemaCode: u, it: d } = e;
			if (!s && !c) return;
			let f = a.let("valid"), p = l.items ? (0, t.getSchemaTypes)(l.items) : [];
			e.block$data(f, m, (0, n._)`${u} === false`), e.ok(f);
			function m() {
				let t = a.let("i", (0, n._)`${o}.length`), r = a.let("j");
				e.setParams({
					i: t,
					j: r
				}), a.assign(f, !0), a.if((0, n._)`${t} > 1`, () => (h() ? g : _)(t, r));
			}
			function h() {
				return p.length > 0 && !p.some((e) => e === "object" || e === "array");
			}
			function g(r, i) {
				let s = a.name("item"), c = (0, t.checkDataTypes)(p, s, d.opts.strictNumbers, t.DataType.Wrong), l = a.const("indices", (0, n._)`{}`);
				a.for((0, n._)`;${r}--;`, () => {
					a.let(s, (0, n._)`${o}[${r}]`), a.if(c, (0, n._)`continue`), p.length > 1 && a.if((0, n._)`typeof ${s} == "string"`, (0, n._)`${s} += "_"`), a.if((0, n._)`typeof ${l}[${s}] == "number"`, () => {
						a.assign(i, (0, n._)`${l}[${s}]`), e.error(), a.assign(f, !1).break();
					}).code((0, n._)`${l}[${s}] = ${r}`);
				});
			}
			function _(t, s) {
				let c = (0, r.useFunc)(a, i.default), l = a.name("outer");
				a.label(l).for((0, n._)`;${t}--;`, () => a.for((0, n._)`${s} = ${t}; ${s}--;`, () => a.if((0, n._)`${c}(${o}[${t}], ${o}[${s}])`, () => {
					e.error(), a.assign(f, !1).break(l);
				})));
			}
		}
	};
})), en = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X(), n = Z(), r = Qt();
	e.default = {
		keyword: "const",
		$data: !0,
		error: {
			message: "must be equal to constant",
			params: ({ schemaCode: e }) => (0, t._)`{allowedValue: ${e}}`
		},
		code(e) {
			let { gen: i, data: a, $data: o, schemaCode: s, schema: c } = e;
			o || c && typeof c == "object" ? e.fail$data((0, t._)`!${(0, n.useFunc)(i, r.default)}(${a}, ${s})`) : e.fail((0, t._)`${c} !== ${a}`);
		}
	};
})), tn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X(), n = Z(), r = Qt();
	e.default = {
		keyword: "enum",
		schemaType: "array",
		$data: !0,
		error: {
			message: "must be equal to one of the allowed values",
			params: ({ schemaCode: e }) => (0, t._)`{allowedValues: ${e}}`
		},
		code(e) {
			let { gen: i, data: a, $data: o, schema: s, schemaCode: c, it: l } = e;
			if (!o && s.length === 0) throw Error("enum must have non-empty array");
			let u = s.length >= l.opts.loopEnum, d, f = () => d ??= (0, n.useFunc)(i, r.default), p;
			if (u || o) p = i.let("valid"), e.block$data(p, m);
			else {
				/* istanbul ignore if */
				if (!Array.isArray(s)) throw Error("ajv implementation error");
				let e = i.const("vSchema", c);
				p = (0, t.or)(...s.map((t, n) => h(e, n)));
			}
			e.pass(p);
			function m() {
				i.assign(p, !1), i.forOf("v", c, (e) => i.if((0, t._)`${f()}(${a}, ${e})`, () => i.assign(p, !0).break()));
			}
			function h(e, n) {
				let r = s[n];
				return typeof r == "object" && r ? (0, t._)`${f()}(${a}, ${e}[${n}])` : (0, t._)`${a} === ${r}`;
			}
		}
	};
})), nn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = Wt(), n = Gt(), r = qt(), i = Jt(), a = Yt(), o = Xt(), s = Zt(), c = $t(), l = en(), u = tn();
	e.default = [
		t.default,
		n.default,
		r.default,
		i.default,
		a.default,
		o.default,
		s.default,
		c.default,
		{
			keyword: "type",
			schemaType: ["string", "array"]
		},
		{
			keyword: "nullable",
			schemaType: "boolean"
		},
		l.default,
		u.default
	];
})), rn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.validateAdditionalItems = void 0;
	var t = X(), n = Z(), r = {
		keyword: "additionalItems",
		type: "array",
		schemaType: ["boolean", "object"],
		before: "uniqueItems",
		error: {
			message: ({ params: { len: e } }) => (0, t.str)`must NOT have more than ${e} items`,
			params: ({ params: { len: e } }) => (0, t._)`{limit: ${e}}`
		},
		code(e) {
			let { parentSchema: t, it: r } = e, { items: a } = t;
			Array.isArray(a) ? i(e, a) : (0, n.checkStrictMode)(r, "\"additionalItems\" is ignored when \"items\" is not an array of schemas");
		}
	};
	function i(e, r) {
		let { gen: i, schema: a, data: o, keyword: s, it: c } = e;
		c.items = !0;
		let l = i.const("len", (0, t._)`${o}.length`);
		if (a === !1) e.setParams({ len: r.length }), e.pass((0, t._)`${l} <= ${r.length}`);
		else if (typeof a == "object" && !(0, n.alwaysValidSchema)(c, a)) {
			let n = i.var("valid", (0, t._)`${l} <= ${r.length}`);
			i.if((0, t.not)(n), () => u(n)), e.ok(n);
		}
		function u(a) {
			i.forRange("i", r.length, l, (r) => {
				e.subschema({
					keyword: s,
					dataProp: r,
					dataPropType: n.Type.Num
				}, a), c.allErrors || i.if((0, t.not)(a), () => i.break());
			});
		}
	}
	e.validateAdditionalItems = i, e.default = r;
})), an = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.validateTuple = void 0;
	var t = X(), n = Z(), r = $(), i = {
		keyword: "items",
		type: "array",
		schemaType: [
			"object",
			"array",
			"boolean"
		],
		before: "uniqueItems",
		code(e) {
			let { schema: t, it: i } = e;
			if (Array.isArray(t)) return a(e, "additionalItems", t);
			i.items = !0, !(0, n.alwaysValidSchema)(i, t) && e.ok((0, r.validateArray)(e));
		}
	};
	function a(e, r, i = e.schema) {
		let { gen: a, parentSchema: o, data: s, keyword: c, it: l } = e;
		f(o), l.opts.unevaluated && i.length && l.items !== !0 && (l.items = n.mergeEvaluated.items(a, i.length, l.items));
		let u = a.name("valid"), d = a.const("len", (0, t._)`${s}.length`);
		i.forEach((r, i) => {
			(0, n.alwaysValidSchema)(l, r) || (a.if((0, t._)`${d} > ${i}`, () => e.subschema({
				keyword: c,
				schemaProp: i,
				dataProp: i
			}, u)), e.ok(u));
		});
		function f(e) {
			let { opts: t, errSchemaPath: a } = l, o = i.length, s = o === e.minItems && (o === e.maxItems || e[r] === !1);
			if (t.strictTuples && !s) {
				let e = `"${c}" is ${o}-tuple, but minItems or maxItems/${r} are not specified or different at path "${a}"`;
				(0, n.checkStrictMode)(l, e, t.strictTuples);
			}
		}
	}
	e.validateTuple = a, e.default = i;
})), on = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = an();
	e.default = {
		keyword: "prefixItems",
		type: "array",
		schemaType: ["array"],
		before: "uniqueItems",
		code: (e) => (0, t.validateTuple)(e, "items")
	};
})), sn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X(), n = Z(), r = $(), i = rn();
	e.default = {
		keyword: "items",
		type: "array",
		schemaType: ["object", "boolean"],
		before: "uniqueItems",
		error: {
			message: ({ params: { len: e } }) => (0, t.str)`must NOT have more than ${e} items`,
			params: ({ params: { len: e } }) => (0, t._)`{limit: ${e}}`
		},
		code(e) {
			let { schema: t, parentSchema: a, it: o } = e, { prefixItems: s } = a;
			o.items = !0, !(0, n.alwaysValidSchema)(o, t) && (s ? (0, i.validateAdditionalItems)(e, s) : e.ok((0, r.validateArray)(e)));
		}
	};
})), cn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X(), n = Z();
	e.default = {
		keyword: "contains",
		type: "array",
		schemaType: ["object", "boolean"],
		before: "uniqueItems",
		trackErrors: !0,
		error: {
			message: ({ params: { min: e, max: n } }) => n === void 0 ? (0, t.str)`must contain at least ${e} valid item(s)` : (0, t.str)`must contain at least ${e} and no more than ${n} valid item(s)`,
			params: ({ params: { min: e, max: n } }) => n === void 0 ? (0, t._)`{minContains: ${e}}` : (0, t._)`{minContains: ${e}, maxContains: ${n}}`
		},
		code(e) {
			let { gen: r, schema: i, parentSchema: a, data: o, it: s } = e, c, l, { minContains: u, maxContains: d } = a;
			s.opts.next ? (c = u === void 0 ? 1 : u, l = d) : c = 1;
			let f = r.const("len", (0, t._)`${o}.length`);
			if (e.setParams({
				min: c,
				max: l
			}), l === void 0 && c === 0) {
				(0, n.checkStrictMode)(s, "\"minContains\" == 0 without \"maxContains\": \"contains\" keyword ignored");
				return;
			}
			if (l !== void 0 && c > l) {
				(0, n.checkStrictMode)(s, "\"minContains\" > \"maxContains\" is always invalid"), e.fail();
				return;
			}
			if ((0, n.alwaysValidSchema)(s, i)) {
				let n = (0, t._)`${f} >= ${c}`;
				l !== void 0 && (n = (0, t._)`${n} && ${f} <= ${l}`), e.pass(n);
				return;
			}
			s.items = !0;
			let p = r.name("valid");
			l === void 0 && c === 1 ? h(p, () => r.if(p, () => r.break())) : c === 0 ? (r.let(p, !0), l !== void 0 && r.if((0, t._)`${o}.length > 0`, m)) : (r.let(p, !1), m()), e.result(p, () => e.reset());
			function m() {
				let e = r.name("_valid"), t = r.let("count", 0);
				h(e, () => r.if(e, () => g(t)));
			}
			function h(t, i) {
				r.forRange("i", 0, f, (r) => {
					e.subschema({
						keyword: "contains",
						dataProp: r,
						dataPropType: n.Type.Num,
						compositeRule: !0
					}, t), i();
				});
			}
			function g(e) {
				r.code((0, t._)`${e}++`), l === void 0 ? r.if((0, t._)`${e} >= ${c}`, () => r.assign(p, !0).break()) : (r.if((0, t._)`${e} > ${l}`, () => r.assign(p, !1).break()), c === 1 ? r.assign(p, !0) : r.if((0, t._)`${e} >= ${c}`, () => r.assign(p, !0)));
			}
		}
	};
})), ln = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.validateSchemaDeps = e.validatePropertyDeps = e.error = void 0;
	var t = X(), n = Z(), r = $();
	e.error = {
		message: ({ params: { property: e, depsCount: n, deps: r } }) => {
			let i = n === 1 ? "property" : "properties";
			return (0, t.str)`must have ${i} ${r} when property ${e} is present`;
		},
		params: ({ params: { property: e, depsCount: n, deps: r, missingProperty: i } }) => (0, t._)`{property: ${e},
    missingProperty: ${i},
    depsCount: ${n},
    deps: ${r}}`
	};
	var i = {
		keyword: "dependencies",
		type: "object",
		schemaType: "object",
		error: e.error,
		code(e) {
			let [t, n] = a(e);
			o(e, t), s(e, n);
		}
	};
	function a({ schema: e }) {
		let t = {}, n = {};
		for (let r in e) {
			if (r === "__proto__") continue;
			let i = Array.isArray(e[r]) ? t : n;
			i[r] = e[r];
		}
		return [t, n];
	}
	function o(e, n = e.schema) {
		let { gen: i, data: a, it: o } = e;
		if (Object.keys(n).length === 0) return;
		let s = i.let("missing");
		for (let c in n) {
			let l = n[c];
			if (l.length === 0) continue;
			let u = (0, r.propertyInData)(i, a, c, o.opts.ownProperties);
			e.setParams({
				property: c,
				depsCount: l.length,
				deps: l.join(", ")
			}), o.allErrors ? i.if(u, () => {
				for (let t of l) (0, r.checkReportMissingProp)(e, t);
			}) : (i.if((0, t._)`${u} && (${(0, r.checkMissingProp)(e, l, s)})`), (0, r.reportMissingProp)(e, s), i.else());
		}
	}
	e.validatePropertyDeps = o;
	function s(e, t = e.schema) {
		let { gen: i, data: a, keyword: o, it: s } = e, c = i.name("valid");
		for (let l in t) (0, n.alwaysValidSchema)(s, t[l]) || (i.if((0, r.propertyInData)(i, a, l, s.opts.ownProperties), () => {
			let t = e.subschema({
				keyword: o,
				schemaProp: l
			}, c);
			e.mergeValidEvaluated(t, c);
		}, () => i.var(c, !0)), e.ok(c));
	}
	e.validateSchemaDeps = s, e.default = i;
})), un = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X(), n = Z();
	e.default = {
		keyword: "propertyNames",
		type: "object",
		schemaType: ["object", "boolean"],
		error: {
			message: "property name must be valid",
			params: ({ params: e }) => (0, t._)`{propertyName: ${e.propertyName}}`
		},
		code(e) {
			let { gen: r, schema: i, data: a, it: o } = e;
			if ((0, n.alwaysValidSchema)(o, i)) return;
			let s = r.name("valid");
			r.forIn("key", a, (n) => {
				e.setParams({ propertyName: n }), e.subschema({
					keyword: "propertyNames",
					data: n,
					dataTypes: ["string"],
					propertyName: n,
					compositeRule: !0
				}, s), r.if((0, t.not)(s), () => {
					e.error(!0), o.allErrors || r.break();
				});
			}), e.ok(s);
		}
	};
})), dn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = $(), n = X(), r = Q(), i = Z();
	e.default = {
		keyword: "additionalProperties",
		type: ["object"],
		schemaType: ["boolean", "object"],
		allowUndefined: !0,
		trackErrors: !0,
		error: {
			message: "must NOT have additional properties",
			params: ({ params: e }) => (0, n._)`{additionalProperty: ${e.additionalProperty}}`
		},
		code(e) {
			let { gen: a, schema: o, parentSchema: s, data: c, errsCount: l, it: u } = e;
			/* istanbul ignore if */
			if (!l) throw Error("ajv implementation error");
			let { allErrors: d, opts: f } = u;
			if (u.props = !0, f.removeAdditional !== "all" && (0, i.alwaysValidSchema)(u, o)) return;
			let p = (0, t.allSchemaProperties)(s.properties), m = (0, t.allSchemaProperties)(s.patternProperties);
			h(), e.ok((0, n._)`${l} === ${r.default.errors}`);
			function h() {
				a.forIn("key", c, (e) => {
					!p.length && !m.length ? v(e) : a.if(g(e), () => v(e));
				});
			}
			function g(r) {
				let o;
				if (p.length > 8) {
					let e = (0, i.schemaRefOrVal)(u, s.properties, "properties");
					o = (0, t.isOwnProperty)(a, e, r);
				} else o = p.length ? (0, n.or)(...p.map((e) => (0, n._)`${r} === ${e}`)) : n.nil;
				return m.length && (o = (0, n.or)(o, ...m.map((i) => (0, n._)`${(0, t.usePattern)(e, i)}.test(${r})`))), (0, n.not)(o);
			}
			function _(e) {
				a.code((0, n._)`delete ${c}[${e}]`);
			}
			function v(t) {
				if (f.removeAdditional === "all" || f.removeAdditional && o === !1) _(t);
				else if (o === !1) e.setParams({ additionalProperty: t }), e.error(), d || a.break();
				else if (typeof o == "object" && !(0, i.alwaysValidSchema)(u, o)) {
					let r = a.name("valid");
					f.removeAdditional === "failing" ? (y(t, r, !1), a.if((0, n.not)(r), () => {
						e.reset(), _(t);
					})) : (y(t, r), d || a.if((0, n.not)(r), () => a.break()));
				}
			}
			function y(t, n, r) {
				let a = {
					keyword: "additionalProperties",
					dataProp: t,
					dataPropType: i.Type.Str
				};
				r === !1 && Object.assign(a, {
					compositeRule: !0,
					createErrors: !1,
					allErrors: !1
				}), e.subschema(a, n);
			}
		}
	};
})), fn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = wt(), n = $(), r = Z(), i = dn();
	e.default = {
		keyword: "properties",
		type: "object",
		schemaType: "object",
		code(e) {
			let { gen: a, schema: o, parentSchema: s, data: c, it: l } = e;
			l.opts.removeAdditional === "all" && s.additionalProperties === void 0 && i.default.code(new t.KeywordCxt(l, i.default, "additionalProperties"));
			let u = (0, n.allSchemaProperties)(o);
			for (let e of u) l.definedProperties.add(e);
			l.opts.unevaluated && u.length && l.props !== !0 && (l.props = r.mergeEvaluated.props(a, (0, r.toHash)(u), l.props));
			let d = u.filter((e) => !(0, r.alwaysValidSchema)(l, o[e]));
			if (d.length === 0) return;
			let f = a.name("valid");
			for (let t of d) p(t) ? m(t) : (a.if((0, n.propertyInData)(a, c, t, l.opts.ownProperties)), m(t), l.allErrors || a.else().var(f, !0), a.endIf()), e.it.definedProperties.add(t), e.ok(f);
			function p(e) {
				return l.opts.useDefaults && !l.compositeRule && o[e].default !== void 0;
			}
			function m(t) {
				e.subschema({
					keyword: "properties",
					schemaProp: t,
					dataProp: t
				}, f);
			}
		}
	};
})), pn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = $(), n = X(), r = Z(), i = Z();
	e.default = {
		keyword: "patternProperties",
		type: "object",
		schemaType: "object",
		code(e) {
			let { gen: a, schema: o, data: s, parentSchema: c, it: l } = e, { opts: u } = l, d = (0, t.allSchemaProperties)(o), f = d.filter((e) => (0, r.alwaysValidSchema)(l, o[e]));
			if (d.length === 0 || f.length === d.length && (!l.opts.unevaluated || l.props === !0)) return;
			let p = u.strictSchema && !u.allowMatchingProperties && c.properties, m = a.name("valid");
			l.props !== !0 && !(l.props instanceof n.Name) && (l.props = (0, i.evaluatedPropsToName)(a, l.props));
			let { props: h } = l;
			g();
			function g() {
				for (let e of d) p && _(e), l.allErrors ? v(e) : (a.var(m, !0), v(e), a.if(m));
			}
			function _(e) {
				for (let t in p) new RegExp(e).test(t) && (0, r.checkStrictMode)(l, `property ${t} matches pattern ${e} (use allowMatchingProperties)`);
			}
			function v(r) {
				a.forIn("key", s, (o) => {
					a.if((0, n._)`${(0, t.usePattern)(e, r)}.test(${o})`, () => {
						let t = f.includes(r);
						t || e.subschema({
							keyword: "patternProperties",
							schemaProp: r,
							dataProp: o,
							dataPropType: i.Type.Str
						}, m), l.opts.unevaluated && h !== !0 ? a.assign((0, n._)`${h}[${o}]`, !0) : !t && !l.allErrors && a.if((0, n.not)(m), () => a.break());
					});
				});
			}
		}
	};
})), mn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = Z();
	e.default = {
		keyword: "not",
		schemaType: ["object", "boolean"],
		trackErrors: !0,
		code(e) {
			let { gen: n, schema: r, it: i } = e;
			if ((0, t.alwaysValidSchema)(i, r)) {
				e.fail();
				return;
			}
			let a = n.name("valid");
			e.subschema({
				keyword: "not",
				compositeRule: !0,
				createErrors: !1,
				allErrors: !1
			}, a), e.failResult(a, () => e.reset(), () => e.error());
		},
		error: { message: "must NOT be valid" }
	};
})), hn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.default = {
		keyword: "anyOf",
		schemaType: "array",
		trackErrors: !0,
		code: $().validateUnion,
		error: { message: "must match a schema in anyOf" }
	};
})), gn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X(), n = Z();
	e.default = {
		keyword: "oneOf",
		schemaType: "array",
		trackErrors: !0,
		error: {
			message: "must match exactly one schema in oneOf",
			params: ({ params: e }) => (0, t._)`{passingSchemas: ${e.passing}}`
		},
		code(e) {
			let { gen: r, schema: i, parentSchema: a, it: o } = e;
			/* istanbul ignore if */
			if (!Array.isArray(i)) throw Error("ajv implementation error");
			if (o.opts.discriminator && a.discriminator) return;
			let s = i, c = r.let("valid", !1), l = r.let("passing", null), u = r.name("_valid");
			e.setParams({ passing: l }), r.block(d), e.result(c, () => e.reset(), () => e.error(!0));
			function d() {
				s.forEach((i, a) => {
					let s;
					(0, n.alwaysValidSchema)(o, i) ? r.var(u, !0) : s = e.subschema({
						keyword: "oneOf",
						schemaProp: a,
						compositeRule: !0
					}, u), a > 0 && r.if((0, t._)`${u} && ${c}`).assign(c, !1).assign(l, (0, t._)`[${l}, ${a}]`).else(), r.if(u, () => {
						r.assign(c, !0), r.assign(l, a), s && e.mergeEvaluated(s, t.Name);
					});
				});
			}
		}
	};
})), _n = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = Z();
	e.default = {
		keyword: "allOf",
		schemaType: "array",
		code(e) {
			let { gen: n, schema: r, it: i } = e;
			/* istanbul ignore if */
			if (!Array.isArray(r)) throw Error("ajv implementation error");
			let a = n.name("valid");
			r.forEach((n, r) => {
				if ((0, t.alwaysValidSchema)(i, n)) return;
				let o = e.subschema({
					keyword: "allOf",
					schemaProp: r
				}, a);
				e.ok(a), e.mergeEvaluated(o);
			});
		}
	};
})), vn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X(), n = Z(), r = {
		keyword: "if",
		schemaType: ["object", "boolean"],
		trackErrors: !0,
		error: {
			message: ({ params: e }) => (0, t.str)`must match "${e.ifClause}" schema`,
			params: ({ params: e }) => (0, t._)`{failingKeyword: ${e.ifClause}}`
		},
		code(e) {
			let { gen: r, parentSchema: a, it: o } = e;
			a.then === void 0 && a.else === void 0 && (0, n.checkStrictMode)(o, "\"if\" without \"then\" and \"else\" is ignored");
			let s = i(o, "then"), c = i(o, "else");
			if (!s && !c) return;
			let l = r.let("valid", !0), u = r.name("_valid");
			if (d(), e.reset(), s && c) {
				let t = r.let("ifClause");
				e.setParams({ ifClause: t }), r.if(u, f("then", t), f("else", t));
			} else s ? r.if(u, f("then")) : r.if((0, t.not)(u), f("else"));
			e.pass(l, () => e.error(!0));
			function d() {
				let t = e.subschema({
					keyword: "if",
					compositeRule: !0,
					createErrors: !1,
					allErrors: !1
				}, u);
				e.mergeEvaluated(t);
			}
			function f(n, i) {
				return () => {
					let a = e.subschema({ keyword: n }, u);
					r.assign(l, u), e.mergeValidEvaluated(a, l), i ? r.assign(i, (0, t._)`${n}`) : e.setParams({ ifClause: n });
				};
			}
		}
	};
	function i(e, t) {
		let r = e.schema[t];
		return r !== void 0 && !(0, n.alwaysValidSchema)(e, r);
	}
	e.default = r;
})), yn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = Z();
	e.default = {
		keyword: ["then", "else"],
		schemaType: ["object", "boolean"],
		code({ keyword: e, parentSchema: n, it: r }) {
			n.if === void 0 && (0, t.checkStrictMode)(r, `"${e}" without "if" is ignored`);
		}
	};
})), bn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = rn(), n = on(), r = an(), i = sn(), a = cn(), o = ln(), s = un(), c = dn(), l = fn(), u = pn(), d = mn(), f = hn(), p = gn(), m = _n(), h = vn(), g = yn();
	function _(e = !1) {
		let _ = [
			d.default,
			f.default,
			p.default,
			m.default,
			h.default,
			g.default,
			s.default,
			c.default,
			o.default,
			l.default,
			u.default
		];
		return e ? _.push(n.default, i.default) : _.push(t.default, r.default), _.push(a.default), _;
	}
	e.default = _;
})), xn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.dynamicAnchor = void 0;
	var t = X(), n = Q(), r = Dt(), i = Ht(), a = {
		keyword: "$dynamicAnchor",
		schemaType: "string",
		code: (e) => o(e, e.schema)
	};
	function o(e, r) {
		let { gen: i, it: a } = e;
		a.schemaEnv.root.dynamicAnchors[r] = !0;
		let o = (0, t._)`${n.default.dynamicAnchors}${(0, t.getProperty)(r)}`, c = a.errSchemaPath === "#" ? a.validateName : s(e);
		i.if((0, t._)`!${o}`, () => i.assign(o, c));
	}
	e.dynamicAnchor = o;
	function s(e) {
		let { schemaEnv: t, schema: n, self: a } = e.it, { root: o, baseId: s, localRefs: c, meta: l } = t.root, { schemaId: u } = a.opts, d = new r.SchemaEnv({
			schema: n,
			schemaId: u,
			root: o,
			baseId: s,
			localRefs: c,
			meta: l
		});
		return r.compileSchema.call(a, d), (0, i.getValidate)(e, d);
	}
	e.default = a;
})), Sn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.dynamicRef = void 0;
	var t = X(), n = Q(), r = Ht(), i = {
		keyword: "$dynamicRef",
		schemaType: "string",
		code: (e) => a(e, e.schema)
	};
	function a(e, i) {
		let { gen: a, keyword: o, it: s } = e;
		if (i[0] !== "#") throw Error(`"${o}" only supports hash fragment reference`);
		let c = i.slice(1);
		if (s.allErrors) l();
		else {
			let t = a.let("valid", !1);
			l(t), e.ok(t);
		}
		function l(e) {
			if (s.schemaEnv.root.dynamicAnchors[c]) {
				let r = a.let("_v", (0, t._)`${n.default.dynamicAnchors}${(0, t.getProperty)(c)}`);
				a.if(r, u(r, e), u(s.validateName, e));
			} else u(s.validateName, e)();
		}
		function u(t, n) {
			return n ? () => a.block(() => {
				(0, r.callRef)(e, t), a.let(n, !0);
			}) : () => (0, r.callRef)(e, t);
		}
	}
	e.dynamicRef = a, e.default = i;
})), Cn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = xn(), n = Z();
	e.default = {
		keyword: "$recursiveAnchor",
		schemaType: "boolean",
		code(e) {
			e.schema ? (0, t.dynamicAnchor)(e, "") : (0, n.checkStrictMode)(e.it, "$recursiveAnchor: false is ignored");
		}
	};
})), wn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = Sn();
	e.default = {
		keyword: "$recursiveRef",
		schemaType: "string",
		code: (e) => (0, t.dynamicRef)(e, e.schema)
	};
})), Tn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = xn(), n = Sn(), r = Cn(), i = wn();
	e.default = [
		t.default,
		n.default,
		r.default,
		i.default
	];
})), En = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = ln();
	e.default = {
		keyword: "dependentRequired",
		type: "object",
		schemaType: "object",
		error: t.error,
		code: (e) => (0, t.validatePropertyDeps)(e)
	};
})), Dn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = ln();
	e.default = {
		keyword: "dependentSchemas",
		type: "object",
		schemaType: "object",
		code: (e) => (0, t.validateSchemaDeps)(e)
	};
})), On = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = Z();
	e.default = {
		keyword: ["maxContains", "minContains"],
		type: "array",
		schemaType: "number",
		code({ keyword: e, parentSchema: n, it: r }) {
			n.contains === void 0 && (0, t.checkStrictMode)(r, `"${e}" without "contains" is ignored`);
		}
	};
})), kn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = En(), n = Dn(), r = On();
	e.default = [
		t.default,
		n.default,
		r.default
	];
})), An = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X(), n = Z(), r = Q();
	e.default = {
		keyword: "unevaluatedProperties",
		type: "object",
		schemaType: ["boolean", "object"],
		trackErrors: !0,
		error: {
			message: "must NOT have unevaluated properties",
			params: ({ params: e }) => (0, t._)`{unevaluatedProperty: ${e.unevaluatedProperty}}`
		},
		code(e) {
			let { gen: i, schema: a, data: o, errsCount: s, it: c } = e;
			/* istanbul ignore if */
			if (!s) throw Error("ajv implementation error");
			let { allErrors: l, props: u } = c;
			u instanceof t.Name ? i.if((0, t._)`${u} !== true`, () => i.forIn("key", o, (e) => i.if(f(u, e), () => d(e)))) : u !== !0 && i.forIn("key", o, (e) => u === void 0 ? d(e) : i.if(p(u, e), () => d(e))), c.props = !0, e.ok((0, t._)`${s} === ${r.default.errors}`);
			function d(r) {
				if (a === !1) e.setParams({ unevaluatedProperty: r }), e.error(), l || i.break();
				else if (!(0, n.alwaysValidSchema)(c, a)) {
					let a = i.name("valid");
					e.subschema({
						keyword: "unevaluatedProperties",
						dataProp: r,
						dataPropType: n.Type.Str
					}, a), l || i.if((0, t.not)(a), () => i.break());
				}
			}
			function f(e, n) {
				return (0, t._)`!${e} || !${e}[${n}]`;
			}
			function p(e, n) {
				let r = [];
				for (let i in e) e[i] === !0 && r.push((0, t._)`${n} !== ${i}`);
				return (0, t.and)(...r);
			}
		}
	};
})), jn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X(), n = Z();
	e.default = {
		keyword: "unevaluatedItems",
		type: "array",
		schemaType: ["boolean", "object"],
		error: {
			message: ({ params: { len: e } }) => (0, t.str)`must NOT have more than ${e} items`,
			params: ({ params: { len: e } }) => (0, t._)`{limit: ${e}}`
		},
		code(e) {
			let { gen: r, schema: i, data: a, it: o } = e, s = o.items || 0;
			if (s === !0) return;
			let c = r.const("len", (0, t._)`${a}.length`);
			if (i === !1) e.setParams({ len: s }), e.fail((0, t._)`${c} > ${s}`);
			else if (typeof i == "object" && !(0, n.alwaysValidSchema)(o, i)) {
				let n = r.var("valid", (0, t._)`${c} <= ${s}`);
				r.if((0, t.not)(n), () => l(n, s)), e.ok(n);
			}
			o.items = !0;
			function l(i, a) {
				r.forRange("i", a, c, (a) => {
					e.subschema({
						keyword: "unevaluatedItems",
						dataProp: a,
						dataPropType: n.Type.Num
					}, i), o.allErrors || r.if((0, t.not)(i), () => r.break());
				});
			}
		}
	};
})), Mn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = An(), n = jn();
	e.default = [t.default, n.default];
})), Nn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X();
	e.default = {
		keyword: "format",
		type: ["number", "string"],
		schemaType: "string",
		$data: !0,
		error: {
			message: ({ schemaCode: e }) => (0, t.str)`must match format "${e}"`,
			params: ({ schemaCode: e }) => (0, t._)`{format: ${e}}`
		},
		code(e, n) {
			let { gen: r, data: i, $data: a, schema: o, schemaCode: s, it: c } = e, { opts: l, errSchemaPath: u, schemaEnv: d, self: f } = c;
			if (!l.validateFormats) return;
			a ? p() : m();
			function p() {
				let a = r.scopeValue("formats", {
					ref: f.formats,
					code: l.code.formats
				}), o = r.const("fDef", (0, t._)`${a}[${s}]`), c = r.let("fType"), u = r.let("format");
				r.if((0, t._)`typeof ${o} == "object" && !(${o} instanceof RegExp)`, () => r.assign(c, (0, t._)`${o}.type || "string"`).assign(u, (0, t._)`${o}.validate`), () => r.assign(c, (0, t._)`"string"`).assign(u, o)), e.fail$data((0, t.or)(p(), m()));
				function p() {
					return l.strictSchema === !1 ? t.nil : (0, t._)`${s} && !${u}`;
				}
				function m() {
					let e = d.$async ? (0, t._)`(${o}.async ? await ${u}(${i}) : ${u}(${i}))` : (0, t._)`${u}(${i})`, r = (0, t._)`(typeof ${u} == "function" ? ${e} : ${u}.test(${i}))`;
					return (0, t._)`${u} && ${u} !== true && ${c} === ${n} && !${r}`;
				}
			}
			function m() {
				let a = f.formats[o];
				if (!a) {
					m();
					return;
				}
				if (a === !0) return;
				let [s, c, p] = h(a);
				s === n && e.pass(g());
				function m() {
					if (l.strictSchema === !1) {
						f.logger.warn(e());
						return;
					}
					throw Error(e());
					function e() {
						return `unknown format "${o}" ignored in schema at path "${u}"`;
					}
				}
				function h(e) {
					let n = e instanceof RegExp ? (0, t.regexpCode)(e) : l.code.formats ? (0, t._)`${l.code.formats}${(0, t.getProperty)(o)}` : void 0, i = r.scopeValue("formats", {
						key: o,
						ref: e,
						code: n
					});
					return typeof e == "object" && !(e instanceof RegExp) ? [
						e.type || "string",
						e.validate,
						(0, t._)`${i}.validate`
					] : [
						"string",
						e,
						i
					];
				}
				function g() {
					if (typeof a == "object" && !(a instanceof RegExp) && a.async) {
						if (!d.$async) throw Error("async format in sync schema");
						return (0, t._)`await ${p}(${i})`;
					}
					return typeof c == "function" ? (0, t._)`${p}(${i})` : (0, t._)`${p}.test(${i})`;
				}
			}
		}
	};
})), Pn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.default = [Nn().default];
})), Fn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.contentVocabulary = e.metadataVocabulary = void 0, e.metadataVocabulary = [
		"title",
		"description",
		"default",
		"deprecated",
		"readOnly",
		"writeOnly",
		"examples"
	], e.contentVocabulary = [
		"contentMediaType",
		"contentEncoding",
		"contentSchema"
	];
})), In = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = Ut(), n = nn(), r = bn(), i = Tn(), a = kn(), o = Mn(), s = Pn(), c = Fn();
	e.default = [
		i.default,
		t.default,
		n.default,
		(0, r.default)(!0),
		s.default,
		c.metadataVocabulary,
		c.contentVocabulary,
		a.default,
		o.default
	];
})), Ln = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.DiscrError = void 0;
	var t;
	(function(e) {
		e.Tag = "tag", e.Mapping = "mapping";
	})(t || (e.DiscrError = t = {}));
})), Rn = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var t = X(), n = Ln(), r = Dt(), i = Et(), a = Z();
	e.default = {
		keyword: "discriminator",
		type: "object",
		schemaType: "object",
		error: {
			message: ({ params: { discrError: e, tagName: t } }) => e === n.DiscrError.Tag ? `tag "${t}" must be string` : `value of tag "${t}" must be in oneOf`,
			params: ({ params: { discrError: e, tag: n, tagName: r } }) => (0, t._)`{error: ${e}, tag: ${r}, tagValue: ${n}}`
		},
		code(e) {
			let { gen: o, data: s, schema: c, parentSchema: l, it: u } = e, { oneOf: d } = l;
			if (!u.opts.discriminator) throw Error("discriminator: requires discriminator option");
			let f = c.propertyName;
			if (typeof f != "string") throw Error("discriminator: requires propertyName");
			if (c.mapping) throw Error("discriminator: mapping is not supported");
			if (!d) throw Error("discriminator: requires oneOf keyword");
			let p = o.let("valid", !1), m = o.const("tag", (0, t._)`${s}${(0, t.getProperty)(f)}`);
			o.if((0, t._)`typeof ${m} == "string"`, () => h(), () => e.error(!1, {
				discrError: n.DiscrError.Tag,
				tag: m,
				tagName: f
			})), e.ok(p);
			function h() {
				let r = _();
				o.if(!1);
				for (let e in r) o.elseIf((0, t._)`${m} === ${e}`), o.assign(p, g(r[e]));
				o.else(), e.error(!1, {
					discrError: n.DiscrError.Mapping,
					tag: m,
					tagName: f
				}), o.endIf();
			}
			function g(n) {
				let r = o.name("valid"), i = e.subschema({
					keyword: "oneOf",
					schemaProp: n
				}, r);
				return e.mergeEvaluated(i, t.Name), r;
			}
			function _() {
				let e = {}, t = o(l), n = !0;
				for (let e = 0; e < d.length; e++) {
					let c = d[e];
					if (c?.$ref && !(0, a.schemaHasRulesButRef)(c, u.self.RULES)) {
						let e = c.$ref;
						if (c = r.resolveRef.call(u.self, u.schemaEnv.root, u.baseId, e), c instanceof r.SchemaEnv && (c = c.schema), c === void 0) throw new i.default(u.opts.uriResolver, u.baseId, e);
					}
					let l = c?.properties?.[f];
					if (typeof l != "object") throw Error(`discriminator: oneOf subschemas (or referenced schemas) must have "properties/${f}"`);
					n &&= t || o(c), s(l, e);
				}
				if (!n) throw Error(`discriminator: "${f}" must be required`);
				return e;
				function o({ required: e }) {
					return Array.isArray(e) && e.includes(f);
				}
				function s(e, t) {
					if (e.const) c(e.const, t);
					else if (e.enum) for (let n of e.enum) c(n, t);
					else throw Error(`discriminator: "properties/${f}" must have "const" or "enum"`);
				}
				function c(t, n) {
					if (typeof t != "string" || t in e) throw Error(`discriminator: "${f}" values must be unique strings`);
					e[t] = n;
				}
			}
		}
	};
})), zn = /* @__PURE__ */ r({
	$comment: () => qn,
	$dynamicAnchor: () => Un,
	$id: () => Vn,
	$schema: () => Bn,
	$vocabulary: () => Hn,
	allOf: () => Gn,
	default: () => Yn,
	properties: () => Jn,
	title: () => Wn,
	type: () => Kn
}), Bn, Vn, Hn, Un, Wn, Gn, Kn, qn, Jn, Yn, Xn = n((() => {
	Bn = "https://json-schema.org/draft/2020-12/schema", Vn = "https://json-schema.org/draft/2020-12/schema", Hn = {
		"https://json-schema.org/draft/2020-12/vocab/core": !0,
		"https://json-schema.org/draft/2020-12/vocab/applicator": !0,
		"https://json-schema.org/draft/2020-12/vocab/unevaluated": !0,
		"https://json-schema.org/draft/2020-12/vocab/validation": !0,
		"https://json-schema.org/draft/2020-12/vocab/meta-data": !0,
		"https://json-schema.org/draft/2020-12/vocab/format-annotation": !0,
		"https://json-schema.org/draft/2020-12/vocab/content": !0
	}, Un = "meta", Wn = "Core and Validation specifications meta-schema", Gn = [
		{ $ref: "meta/core" },
		{ $ref: "meta/applicator" },
		{ $ref: "meta/unevaluated" },
		{ $ref: "meta/validation" },
		{ $ref: "meta/meta-data" },
		{ $ref: "meta/format-annotation" },
		{ $ref: "meta/content" }
	], Kn = ["object", "boolean"], qn = "This meta-schema also defines keywords that have appeared in previous drafts in order to prevent incompatible extensions as they remain in common use.", Jn = {
		definitions: {
			$comment: "\"definitions\" has been replaced by \"$defs\".",
			type: "object",
			additionalProperties: { $dynamicRef: "#meta" },
			deprecated: !0,
			default: {}
		},
		dependencies: {
			$comment: "\"dependencies\" has been split and replaced by \"dependentSchemas\" and \"dependentRequired\" in order to serve their differing semantics.",
			type: "object",
			additionalProperties: { anyOf: [{ $dynamicRef: "#meta" }, { $ref: "meta/validation#/$defs/stringArray" }] },
			deprecated: !0,
			default: {}
		},
		$recursiveAnchor: {
			$comment: "\"$recursiveAnchor\" has been replaced by \"$dynamicAnchor\".",
			$ref: "meta/core#/$defs/anchorString",
			deprecated: !0
		},
		$recursiveRef: {
			$comment: "\"$recursiveRef\" has been replaced by \"$dynamicRef\".",
			$ref: "meta/core#/$defs/uriReferenceString",
			deprecated: !0
		}
	}, Yn = {
		$schema: Bn,
		$id: Vn,
		$vocabulary: Hn,
		$dynamicAnchor: Un,
		title: Wn,
		allOf: Gn,
		type: Kn,
		$comment: qn,
		properties: Jn
	};
})), Zn = /* @__PURE__ */ r({
	$defs: () => ar,
	$dynamicAnchor: () => tr,
	$id: () => $n,
	$schema: () => Qn,
	$vocabulary: () => er,
	default: () => or,
	properties: () => ir,
	title: () => nr,
	type: () => rr
}), Qn, $n, er, tr, nr, rr, ir, ar, or, sr = n((() => {
	Qn = "https://json-schema.org/draft/2020-12/schema", $n = "https://json-schema.org/draft/2020-12/meta/applicator", er = { "https://json-schema.org/draft/2020-12/vocab/applicator": !0 }, tr = "meta", nr = "Applicator vocabulary meta-schema", rr = ["object", "boolean"], ir = {
		prefixItems: { $ref: "#/$defs/schemaArray" },
		items: { $dynamicRef: "#meta" },
		contains: { $dynamicRef: "#meta" },
		additionalProperties: { $dynamicRef: "#meta" },
		properties: {
			type: "object",
			additionalProperties: { $dynamicRef: "#meta" },
			default: {}
		},
		patternProperties: {
			type: "object",
			additionalProperties: { $dynamicRef: "#meta" },
			propertyNames: { format: "regex" },
			default: {}
		},
		dependentSchemas: {
			type: "object",
			additionalProperties: { $dynamicRef: "#meta" },
			default: {}
		},
		propertyNames: { $dynamicRef: "#meta" },
		if: { $dynamicRef: "#meta" },
		then: { $dynamicRef: "#meta" },
		else: { $dynamicRef: "#meta" },
		allOf: { $ref: "#/$defs/schemaArray" },
		anyOf: { $ref: "#/$defs/schemaArray" },
		oneOf: { $ref: "#/$defs/schemaArray" },
		not: { $dynamicRef: "#meta" }
	}, ar = { schemaArray: {
		type: "array",
		minItems: 1,
		items: { $dynamicRef: "#meta" }
	} }, or = {
		$schema: Qn,
		$id: $n,
		$vocabulary: er,
		$dynamicAnchor: tr,
		title: nr,
		type: rr,
		properties: ir,
		$defs: ar
	};
})), cr = /* @__PURE__ */ r({
	$dynamicAnchor: () => fr,
	$id: () => ur,
	$schema: () => lr,
	$vocabulary: () => dr,
	default: () => gr,
	properties: () => hr,
	title: () => pr,
	type: () => mr
}), lr, ur, dr, fr, pr, mr, hr, gr, _r = n((() => {
	lr = "https://json-schema.org/draft/2020-12/schema", ur = "https://json-schema.org/draft/2020-12/meta/unevaluated", dr = { "https://json-schema.org/draft/2020-12/vocab/unevaluated": !0 }, fr = "meta", pr = "Unevaluated applicator vocabulary meta-schema", mr = ["object", "boolean"], hr = {
		unevaluatedItems: { $dynamicRef: "#meta" },
		unevaluatedProperties: { $dynamicRef: "#meta" }
	}, gr = {
		$schema: lr,
		$id: ur,
		$vocabulary: dr,
		$dynamicAnchor: fr,
		title: pr,
		type: mr,
		properties: hr
	};
})), vr = /* @__PURE__ */ r({
	$dynamicAnchor: () => Sr,
	$id: () => br,
	$schema: () => yr,
	$vocabulary: () => xr,
	default: () => Er,
	properties: () => Tr,
	title: () => Cr,
	type: () => wr
}), yr, br, xr, Sr, Cr, wr, Tr, Er, Dr = n((() => {
	yr = "https://json-schema.org/draft/2020-12/schema", br = "https://json-schema.org/draft/2020-12/meta/content", xr = { "https://json-schema.org/draft/2020-12/vocab/content": !0 }, Sr = "meta", Cr = "Content vocabulary meta-schema", wr = ["object", "boolean"], Tr = {
		contentEncoding: { type: "string" },
		contentMediaType: { type: "string" },
		contentSchema: { $dynamicRef: "#meta" }
	}, Er = {
		$schema: yr,
		$id: br,
		$vocabulary: xr,
		$dynamicAnchor: Sr,
		title: Cr,
		type: wr,
		properties: Tr
	};
})), Or = /* @__PURE__ */ r({
	$defs: () => Ir,
	$dynamicAnchor: () => Mr,
	$id: () => Ar,
	$schema: () => kr,
	$vocabulary: () => jr,
	default: () => Lr,
	properties: () => Fr,
	title: () => Nr,
	type: () => Pr
}), kr, Ar, jr, Mr, Nr, Pr, Fr, Ir, Lr, Rr = n((() => {
	kr = "https://json-schema.org/draft/2020-12/schema", Ar = "https://json-schema.org/draft/2020-12/meta/core", jr = { "https://json-schema.org/draft/2020-12/vocab/core": !0 }, Mr = "meta", Nr = "Core vocabulary meta-schema", Pr = ["object", "boolean"], Fr = {
		$id: {
			$ref: "#/$defs/uriReferenceString",
			$comment: "Non-empty fragments not allowed.",
			pattern: "^[^#]*#?$"
		},
		$schema: { $ref: "#/$defs/uriString" },
		$ref: { $ref: "#/$defs/uriReferenceString" },
		$anchor: { $ref: "#/$defs/anchorString" },
		$dynamicRef: { $ref: "#/$defs/uriReferenceString" },
		$dynamicAnchor: { $ref: "#/$defs/anchorString" },
		$vocabulary: {
			type: "object",
			propertyNames: { $ref: "#/$defs/uriString" },
			additionalProperties: { type: "boolean" }
		},
		$comment: { type: "string" },
		$defs: {
			type: "object",
			additionalProperties: { $dynamicRef: "#meta" }
		}
	}, Ir = {
		anchorString: {
			type: "string",
			pattern: "^[A-Za-z_][-A-Za-z0-9._]*$"
		},
		uriString: {
			type: "string",
			format: "uri"
		},
		uriReferenceString: {
			type: "string",
			format: "uri-reference"
		}
	}, Lr = {
		$schema: kr,
		$id: Ar,
		$vocabulary: jr,
		$dynamicAnchor: Mr,
		title: Nr,
		type: Pr,
		properties: Fr,
		$defs: Ir
	};
})), zr = /* @__PURE__ */ r({
	$dynamicAnchor: () => Ur,
	$id: () => Vr,
	$schema: () => Br,
	$vocabulary: () => Hr,
	default: () => qr,
	properties: () => Kr,
	title: () => Wr,
	type: () => Gr
}), Br, Vr, Hr, Ur, Wr, Gr, Kr, qr, Jr = n((() => {
	Br = "https://json-schema.org/draft/2020-12/schema", Vr = "https://json-schema.org/draft/2020-12/meta/format-annotation", Hr = { "https://json-schema.org/draft/2020-12/vocab/format-annotation": !0 }, Ur = "meta", Wr = "Format vocabulary meta-schema for annotation results", Gr = ["object", "boolean"], Kr = { format: { type: "string" } }, qr = {
		$schema: Br,
		$id: Vr,
		$vocabulary: Hr,
		$dynamicAnchor: Ur,
		title: Wr,
		type: Gr,
		properties: Kr
	};
})), Yr = /* @__PURE__ */ r({
	$dynamicAnchor: () => $r,
	$id: () => Zr,
	$schema: () => Xr,
	$vocabulary: () => Qr,
	default: () => ri,
	properties: () => ni,
	title: () => ei,
	type: () => ti
}), Xr, Zr, Qr, $r, ei, ti, ni, ri, ii = n((() => {
	Xr = "https://json-schema.org/draft/2020-12/schema", Zr = "https://json-schema.org/draft/2020-12/meta/meta-data", Qr = { "https://json-schema.org/draft/2020-12/vocab/meta-data": !0 }, $r = "meta", ei = "Meta-data vocabulary meta-schema", ti = ["object", "boolean"], ni = {
		title: { type: "string" },
		description: { type: "string" },
		default: !0,
		deprecated: {
			type: "boolean",
			default: !1
		},
		readOnly: {
			type: "boolean",
			default: !1
		},
		writeOnly: {
			type: "boolean",
			default: !1
		},
		examples: {
			type: "array",
			items: !0
		}
	}, ri = {
		$schema: Xr,
		$id: Zr,
		$vocabulary: Qr,
		$dynamicAnchor: $r,
		title: ei,
		type: ti,
		properties: ni
	};
})), ai = /* @__PURE__ */ r({
	$defs: () => pi,
	$dynamicAnchor: () => li,
	$id: () => si,
	$schema: () => oi,
	$vocabulary: () => ci,
	default: () => mi,
	properties: () => fi,
	title: () => ui,
	type: () => di
}), oi, si, ci, li, ui, di, fi, pi, mi, hi = n((() => {
	oi = "https://json-schema.org/draft/2020-12/schema", si = "https://json-schema.org/draft/2020-12/meta/validation", ci = { "https://json-schema.org/draft/2020-12/vocab/validation": !0 }, li = "meta", ui = "Validation vocabulary meta-schema", di = ["object", "boolean"], fi = {
		type: { anyOf: [{ $ref: "#/$defs/simpleTypes" }, {
			type: "array",
			items: { $ref: "#/$defs/simpleTypes" },
			minItems: 1,
			uniqueItems: !0
		}] },
		const: !0,
		enum: {
			type: "array",
			items: !0
		},
		multipleOf: {
			type: "number",
			exclusiveMinimum: 0
		},
		maximum: { type: "number" },
		exclusiveMaximum: { type: "number" },
		minimum: { type: "number" },
		exclusiveMinimum: { type: "number" },
		maxLength: { $ref: "#/$defs/nonNegativeInteger" },
		minLength: { $ref: "#/$defs/nonNegativeIntegerDefault0" },
		pattern: {
			type: "string",
			format: "regex"
		},
		maxItems: { $ref: "#/$defs/nonNegativeInteger" },
		minItems: { $ref: "#/$defs/nonNegativeIntegerDefault0" },
		uniqueItems: {
			type: "boolean",
			default: !1
		},
		maxContains: { $ref: "#/$defs/nonNegativeInteger" },
		minContains: {
			$ref: "#/$defs/nonNegativeInteger",
			default: 1
		},
		maxProperties: { $ref: "#/$defs/nonNegativeInteger" },
		minProperties: { $ref: "#/$defs/nonNegativeIntegerDefault0" },
		required: { $ref: "#/$defs/stringArray" },
		dependentRequired: {
			type: "object",
			additionalProperties: { $ref: "#/$defs/stringArray" }
		}
	}, pi = {
		nonNegativeInteger: {
			type: "integer",
			minimum: 0
		},
		nonNegativeIntegerDefault0: {
			$ref: "#/$defs/nonNegativeInteger",
			default: 0
		},
		simpleTypes: { enum: [
			"array",
			"boolean",
			"integer",
			"null",
			"number",
			"object",
			"string"
		] },
		stringArray: {
			type: "array",
			items: { type: "string" },
			uniqueItems: !0,
			default: []
		}
	}, mi = {
		$schema: oi,
		$id: si,
		$vocabulary: ci,
		$dynamicAnchor: li,
		title: ui,
		type: di,
		properties: fi,
		$defs: pi
	};
})), gi = /* @__PURE__ */ i(((e) => {
	Object.defineProperty(e, "__esModule", { value: !0 });
	var n = (Xn(), t(zn).default), r = (sr(), t(Zn).default), i = (_r(), t(cr).default), a = (Dr(), t(vr).default), o = (Rr(), t(Or).default), s = (Jr(), t(zr).default), c = (ii(), t(Yr).default), l = (hi(), t(ai).default), u = ["/properties"];
	function d(e) {
		return [
			n,
			r,
			i,
			a,
			o,
			t(this, s),
			c,
			t(this, l)
		].forEach((e) => this.addMetaSchema(e, void 0, !1)), this;
		function t(t, n) {
			return e ? t.$dataMetaSchema(n, u) : n;
		}
	}
	e.default = d;
})), _i = /* @__PURE__ */ e((/* @__PURE__ */ i(((e, t) => {
	Object.defineProperty(e, "__esModule", { value: !0 }), e.MissingRefError = e.ValidationError = e.CodeGen = e.Name = e.nil = e.stringify = e.str = e._ = e.KeywordCxt = e.Ajv2020 = void 0;
	var n = Bt(), r = In(), i = Rn(), a = gi(), o = "https://json-schema.org/draft/2020-12/schema", s = class extends n.default {
		constructor(e = {}) {
			super({
				...e,
				dynamicRef: !0,
				next: !0,
				unevaluated: !0
			});
		}
		_addVocabularies() {
			super._addVocabularies(), r.default.forEach((e) => this.addVocabulary(e)), this.opts.discriminator && this.addKeyword(i.default);
		}
		_addDefaultMetaSchema() {
			super._addDefaultMetaSchema();
			let { $data: e, meta: t } = this.opts;
			t && (a.default.call(this, e), this.refs["http://json-schema.org/schema"] = o);
		}
		defaultMeta() {
			return this.opts.defaultMeta = super.defaultMeta() || (this.getSchema(o) ? o : void 0);
		}
	};
	e.Ajv2020 = s, t.exports = e = s, t.exports.Ajv2020 = s, Object.defineProperty(e, "__esModule", { value: !0 }), e.default = s;
	var c = wt();
	Object.defineProperty(e, "KeywordCxt", {
		enumerable: !0,
		get: function() {
			return c.KeywordCxt;
		}
	});
	var l = X();
	Object.defineProperty(e, "_", {
		enumerable: !0,
		get: function() {
			return l._;
		}
	}), Object.defineProperty(e, "str", {
		enumerable: !0,
		get: function() {
			return l.str;
		}
	}), Object.defineProperty(e, "stringify", {
		enumerable: !0,
		get: function() {
			return l.stringify;
		}
	}), Object.defineProperty(e, "nil", {
		enumerable: !0,
		get: function() {
			return l.nil;
		}
	}), Object.defineProperty(e, "Name", {
		enumerable: !0,
		get: function() {
			return l.Name;
		}
	}), Object.defineProperty(e, "CodeGen", {
		enumerable: !0,
		get: function() {
			return l.CodeGen;
		}
	});
	var u = Tt();
	Object.defineProperty(e, "ValidationError", {
		enumerable: !0,
		get: function() {
			return u.default;
		}
	});
	var d = Et();
	Object.defineProperty(e, "MissingRefError", {
		enumerable: !0,
		get: function() {
			return d.default;
		}
	});
})))(), 1), vi = (0, W.lazy)(() => import("./MonacoSchemaEditor-CONJWAFe.js").then((e) => ({ default: e.MonacoSchemaEditor }))), yi = 0;
function bi({ client: e, action: t, lockedValues: n, initialValue: r, submitLabel: i = "Save", onSuccess: a, formPre: o, formPost: s, footerActions: c, renderLayout: u, hiddenKeys: f, submitBlocker: p, fallback: m }) {
	let h = t.method.toUpperCase(), g = !!(e.getSchema && e.submitForm && wi(h)), v = ct(t.path), y = st(e), b = (0, oe.useQuery)({
		queryKey: ["entity-schema", v],
		queryFn: async () => await e.getSchema(v) ?? null,
		enabled: g,
		staleTime: 3e5,
		retry: 0
	}), [S, C] = (0, W.useState)(r ?? {}), [w, T] = (0, W.useState)("form"), [E, D] = (0, W.useState)(() => O(r ?? {})), [k, A] = (0, W.useState)(""), [N, P] = (0, W.useState)({
		status: "valid",
		errors: []
	}), [F, I] = (0, W.useState)(""), [L, R] = (0, W.useState)(!1), [ee] = (0, W.useState)(() => ++yi), te = `file:///clicky-schema-action-${ee}.yaml`, B = (0, W.useMemo)(() => b.data ? new _i.default({
		strict: !1,
		allErrors: !0,
		verbose: !0,
		validateFormats: !1
	}).compile(b.data) : void 0, [b.data]), V = b.data ? xi(b.data, S) : void 0, H = V?.name, U = (0, W.useMemo)(() => b.data && H ? Si(b.data, H) : b.data, [b.data, H]), ne = B?.(V ? {
		...S,
		[V.name]: V.current
	} : S) ?? !0, re = (0, W.useMemo)(() => U ? l(d(U), r ?? {}) : r ?? {}, [U, r]), ie = JSON.stringify(S) !== JSON.stringify(re) || w === "yaml" && E !== O(S), ae = Ci((B?.errors ?? []).filter((e) => e.keyword !== "if" && (ie || e.keyword !== "required")).map((e) => ({
		instancePath: e.keyword === "required" ? `${e.instancePath}/${e.params.missingProperty}` : e.instancePath,
		message: e.keyword === "required" ? "Required" : (e.keyword === "not" ? e.schema.description : void 0) ?? e.message ?? "Invalid value"
	})), (e) => `${e.instancePath}\u0000${e.message}`), K = p?.(S), q = ne && !K && !k && (w !== "yaml" || N.status === "valid"), se = (0, W.useCallback)((e) => {
		P(e);
	}, []);
	function J(e) {
		return u ? u({
			...e,
			dirty: ie
		}) : /* @__PURE__ */ (0, G.jsxs)("div", {
			className: "space-y-4",
			children: [e.body, e.footer]
		});
	}
	if (!g) return /* @__PURE__ */ (0, G.jsx)(G.Fragment, { children: J({ body: m }) });
	if (b.isLoading) return /* @__PURE__ */ (0, G.jsx)(G.Fragment, { children: J({ body: /* @__PURE__ */ (0, G.jsx)("div", {
		className: "text-sm text-muted-foreground",
		children: "Loading form…"
	}) }) });
	let ce = b.data;
	if (!ce) return /* @__PURE__ */ (0, G.jsx)(G.Fragment, { children: J({ body: m }) });
	async function le(r = {}) {
		if (!e.submitForm) return;
		let i = {
			...S,
			...V ? { [V.name]: V.current } : {},
			...r
		};
		if (!q) I("Fix the YAML before saving.");
		else {
			R(!0), I("");
			try {
				let r = lt(t.path, {
					...ut(i),
					...n
				}), o = new Set(Array.from(t.path.matchAll(/\{([^{}]+)\}/g), (e) => e[1])), s = Object.fromEntries(Object.entries(n ?? {}).filter(([e]) => !o.has(e))), c = await e.submitForm(r, h, {
					...i,
					...s
				}, { Accept: "application/json+clicky" });
				if (c.error) {
					I(c.error);
					return;
				}
				a?.(c);
			} catch (e) {
				I(e instanceof Error ? e.message : String(e ?? "Unknown error"));
			} finally {
				R(!1);
			}
		}
	}
	function ue(e) {
		(e === "form" || e === "yaml") && (e === "form" && A(""), e === "yaml" && (D(O(S)), A(""), P({
			status: "loading",
			errors: []
		})), T(e));
	}
	function de(e) {
		D(e), I("");
		try {
			let t = e.trim() ? M(e) : {};
			if (!Ti(t)) throw Error("The YAML document must contain an object.");
			C(t), A(""), P({
				status: "loading",
				errors: []
			});
		} catch (e) {
			A(e instanceof Error ? e.message : String(e));
		}
	}
	let fe = /* @__PURE__ */ (0, G.jsxs)("div", {
		className: "space-y-4",
		children: [
			/* @__PURE__ */ (0, G.jsx)(j, {
				tabs: [{
					id: "form",
					label: "Form"
				}, {
					id: "yaml",
					label: "YAML"
				}],
				value: w,
				onChange: ue
			}),
			w === "form" ? /* @__PURE__ */ (0, G.jsx)("div", {
				role: "tabpanel",
				"aria-label": "Form",
				children: /* @__PURE__ */ (0, G.jsx)(_, {
					schema: U ?? ce,
					value: S,
					onChange: C,
					errors: ae,
					...f ? { hiddenKeys: f } : {},
					...o ? { pre: o } : {},
					...s ? { post: s } : {},
					...y ? { lookupFetcher: y } : {}
				})
			}) : /* @__PURE__ */ (0, G.jsxs)("div", {
				role: "tabpanel",
				"aria-label": "YAML",
				className: "space-y-2",
				children: [
					/* @__PURE__ */ (0, G.jsx)(W.Suspense, {
						fallback: /* @__PURE__ */ (0, G.jsx)("div", {
							className: "h-80 rounded-md border border-input p-3 text-sm text-muted-foreground",
							children: "Loading Monaco editor…"
						}),
						children: /* @__PURE__ */ (0, G.jsx)(vi, {
							language: "yaml",
							value: E,
							onChange: de,
							path: te,
							schemaUri: `${te}.schema.json`,
							schema: ce,
							onValidationChange: se
						})
					}),
					/* @__PURE__ */ (0, G.jsx)("div", {
						className: "text-xs text-muted-foreground",
						children: "Returning through Form preserves values but discards YAML comments, anchors, ordering, and formatting."
					}),
					(N.status === "invalid" || N.status === "unavailable") && N.errors.length > 0 && /* @__PURE__ */ (0, G.jsx)("div", {
						className: "text-sm text-destructive",
						role: "alert",
						children: N.errors[0]
					}),
					N.status === "loading" && !k && /* @__PURE__ */ (0, G.jsx)("div", {
						className: "text-xs text-muted-foreground",
						children: "Validating YAML…"
					}),
					k && /* @__PURE__ */ (0, G.jsx)("div", {
						className: "text-sm text-destructive",
						role: "alert",
						children: k
					})
				]
			}),
			K && /* @__PURE__ */ (0, G.jsx)("p", {
				className: "text-xs text-destructive",
				children: K
			}),
			F && /* @__PURE__ */ (0, G.jsx)("div", {
				className: "rounded-md border border-destructive/40 bg-destructive/5 p-3 text-sm text-destructive",
				children: F
			})
		]
	}), pe = /* @__PURE__ */ (0, G.jsxs)("div", {
		className: "flex items-center justify-end gap-2",
		children: [c?.({
			value: S,
			action: t,
			canSubmit: q
		}), V ? /* @__PURE__ */ (0, G.jsx)(z, {
			label: L ? "Saving…" : "Save",
			onClick: () => void le(),
			disabled: L || !q,
			title: "Choose where to save",
			items: V.choices.filter((e) => e !== V.current).map((e) => ({
				label: `Save to ${V.label(e)}`,
				onSelect: () => {
					C((t) => ({
						...t,
						[V.name]: e
					})), le({ [V.name]: e });
				}
			}))
		}) : /* @__PURE__ */ (0, G.jsx)(x, {
			type: "button",
			onClick: () => void le(),
			disabled: L || !q,
			children: L ? "Saving…" : i
		})]
	});
	return /* @__PURE__ */ (0, G.jsx)(G.Fragment, { children: J({
		body: fe,
		footer: pe,
		value: S,
		onValueChange: C
	}) });
}
function xi(e, t) {
	let n = Object.entries(e.properties ?? {}).filter(([, e]) => Ti(e) && e["x-clicky-submit-target"] === !0);
	if (n.length === 0) return;
	if (n.length > 1) throw Error(`schema marks ${n.map(([e]) => e).join(", ")} as x-clicky-submit-target; only one property may choose where a form saves`);
	let [r, i] = n[0], a = Array.isArray(i.enum) ? i.enum.map(String) : [];
	if (a.length === 0) throw Error(`x-clicky-submit-target property ${r} must declare an enum of choices`);
	let o = Ti(i["x-enum-labels"]) ? i["x-enum-labels"] : {}, s = t[r] ?? i.default ?? a[0];
	return {
		name: r,
		choices: a,
		current: String(s),
		label: (e) => String(o[e] ?? e)
	};
}
function Si(e, t) {
	let { [t]: n, ...r } = e.properties ?? {};
	return {
		...e,
		properties: r,
		...Array.isArray(e.required) ? { required: e.required.filter((e) => e !== t) } : {}
	};
}
function Ci(e, t) {
	return [...new Map(e.map((e) => [t(e), e])).values()];
}
function wi(e) {
	return e === "POST" || e === "PUT" || e === "PATCH";
}
function Ti(e) {
	return !!e && typeof e == "object" && !Array.isArray(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionLoggingSummary.js
function Ei({ definition: e, value: t = {}, onChange: n, readOnly: r = !1 }) {
	let [i, a] = (0, W.useState)(t), o = i["log.slowThreshold"] ?? e.slowThreshold, s = /^([0-9]+(?:\.[0-9]+)?)(ms|s|m|h)$/.test(o) && Number.parseFloat(o) > 0, c = (e, t, n) => {
		a((r) => {
			let i = { ...r };
			return t === n ? delete i[e] : i[e] = t, i;
		});
	}, l = [...e.events.map((e) => [e.label, J(e, t)]), [e.thresholdLabel, t["log.slowThreshold"] ?? e.slowThreshold]], u = l.map(([e, t]) => `${e}: ${t}`).join("\n");
	return /* @__PURE__ */ (0, G.jsxs)("section", {
		"aria-label": "Connection logging",
		className: "flex min-w-0 items-center gap-3 rounded-md border border-border py-1 pl-3 pr-1",
		children: [
			/* @__PURE__ */ (0, G.jsx)("h3", {
				className: "shrink-0 text-sm font-medium",
				children: "Logging"
			}),
			/* @__PURE__ */ (0, G.jsx)("dl", {
				className: "flex w-0 min-w-0 flex-1 gap-x-4 overflow-hidden whitespace-nowrap text-xs",
				title: u,
				children: l.map(([e, t]) => /* @__PURE__ */ (0, G.jsxs)("div", {
					className: "flex items-baseline gap-1.5",
					children: [/* @__PURE__ */ (0, G.jsx)("dt", {
						className: "text-muted-foreground",
						children: e
					}), /* @__PURE__ */ (0, G.jsx)("dd", {
						className: "font-mono",
						children: t
					})]
				}, e))
			}),
			!r && /* @__PURE__ */ (0, G.jsx)(C, {
				role: "dialog",
				label: "Edit logging",
				icon: p,
				hideChevron: !0,
				variant: "ghost",
				align: "right",
				menuLabel: "Edit connection logging",
				menuClassName: "w-80 max-w-[calc(100vw-2rem)] p-3",
				onOpenChange: (e) => {
					e && a({ ...t });
				},
				children: (t) => /* @__PURE__ */ (0, G.jsxs)("div", {
					className: "space-y-3",
					children: [
						/* @__PURE__ */ (0, G.jsx)("h4", {
							className: "text-sm font-medium",
							children: "Edit logging levels"
						}),
						/* @__PURE__ */ (0, G.jsxs)("div", {
							className: "space-y-2",
							children: [e.events.map((e) => /* @__PURE__ */ (0, G.jsxs)("label", {
								className: "grid grid-cols-[minmax(0,1fr)_7rem] items-center gap-3 text-xs",
								children: [/* @__PURE__ */ (0, G.jsx)("span", { children: e.label }), /* @__PURE__ */ (0, G.jsx)(S, {
									"aria-label": `${e.label} level`,
									value: J(e, i),
									options: K.map((e) => ({
										value: e,
										label: e
									})),
									onChange: (t) => c(e.property, t.target.value, e.default)
								})]
							}, e.property)), /* @__PURE__ */ (0, G.jsxs)("label", {
								className: "grid grid-cols-[minmax(0,1fr)_7rem] items-center gap-3 text-xs",
								children: [/* @__PURE__ */ (0, G.jsx)("span", { children: e.thresholdLabel }), /* @__PURE__ */ (0, G.jsx)(m, {
									"aria-label": "Slow threshold",
									value: o,
									"aria-invalid": !s,
									onChange: (t) => c("log.slowThreshold", t, e.slowThreshold)
								})]
							})]
						}),
						!s && /* @__PURE__ */ (0, G.jsx)("p", {
							role: "alert",
							className: "text-xs text-destructive",
							children: "Use a positive duration such as 250ms or 2s."
						}),
						/* @__PURE__ */ (0, G.jsxs)("div", {
							className: "flex justify-end gap-2 border-t border-border pt-3",
							children: [/* @__PURE__ */ (0, G.jsx)(x, {
								type: "button",
								size: "sm",
								variant: "ghost",
								onClick: t,
								children: "Cancel"
							}), /* @__PURE__ */ (0, G.jsx)(x, {
								type: "button",
								size: "sm",
								disabled: !s,
								onClick: () => {
									n(i), t();
								},
								children: "Apply"
							})]
						})
					]
				})
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionLoggingModel.js
function Di(e) {
	let t = e.schema["x-clicky-logging"];
	if (!se(t)) throw Error("connection logging schema is missing valid x-clicky-logging metadata");
	return t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionLoggingField.js
function Oi({ field: e, ctx: t }) {
	if (!t.rootValue || !t.onRootChange) throw Error("connection logging requires root form value and onRootChange");
	let n = t.rootValue, r = t.onRootChange, i = y(n.properties) ? ki(n.properties) : {};
	return /* @__PURE__ */ (0, G.jsx)(Ei, {
		definition: Di(e),
		value: i,
		readOnly: e.readOnly ?? !1,
		onChange: (e) => r({
			...n,
			properties: e
		})
	});
}
function ki(e) {
	let t = {};
	for (let [n, r] of Object.entries(e)) typeof r == "string" && (t[n] = r);
	return t;
}
var Ai = {
	pre: [(e) => e.schema["x-clicky-component"] === "connection-logging-policy" ? (Di(e), {
		...e,
		kind: "display",
		displayVariant: "spacer",
		colSpan: "full"
	}) : e],
	post: [(e, t, n) => {
		if (e.schema["x-clicky-component"] !== "connection-logging-policy") return t;
		if (!n) throw Error("connection logging form context is required");
		return {
			label: null,
			value: /* @__PURE__ */ (0, G.jsx)(Oi, {
				field: e,
				ctx: n
			})
		};
	}]
}, ji = $e();
function Mi(...e) {
	return {
		pre: e.flatMap((e) => e?.pre ?? []),
		post: e.flatMap((e) => e?.post ?? [])
	};
}
function Ni(e = {}) {
	return {
		pre: [
			...ji.pre,
			...e.pre ?? [],
			...Ai.pre
		],
		post: [...e.post ?? [], ...Ai.post]
	};
}
var Pi = {
	path: "/connection",
	method: "post",
	operation: {
		operationId: "connection_create",
		summary: "Add Connection"
	}
}, Fi = {
	path: "/connection/{id}",
	method: "put",
	operation: {
		operationId: "connection_update",
		summary: "Update connection"
	}
};
function Ii(e) {
	return e.virtual === !0 || e.read_only === !0;
}
function Li(e) {
	return !e.defaultPrevented && e.button === 0 && !e.metaKey && !e.ctrlKey && !e.shiftKey && !e.altKey;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionHostPortField.js
function Ri({ host: e, port: t, portSchema: n, onPortChange: r }) {
	return /* @__PURE__ */ (0, G.jsxs)("div", {
		className: "flex min-w-0 items-center gap-1.5",
		children: [
			/* @__PURE__ */ (0, G.jsx)("div", {
				className: "min-w-0 flex-1",
				children: e
			}),
			/* @__PURE__ */ (0, G.jsx)("span", {
				"aria-hidden": !0,
				className: "text-muted-foreground",
				children: ":"
			}),
			/* @__PURE__ */ (0, G.jsx)(m, {
				"aria-label": n.title ?? "Port",
				placeholder: n.title ?? "Port",
				title: n.description,
				inputMode: "numeric",
				value: t,
				onChange: r,
				className: "w-24 shrink-0"
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionKubernetesSelection.js
function zi(e) {
	let t = e?.properties;
	return {
		...typeof t?.kubeconfig == "string" ? { kubeconfig: t.kubeconfig } : {},
		...typeof t?.kubecontext == "string" ? { kubecontext: t.kubecontext } : {}
	};
}
function Bi(e, t) {
	let [n, r] = e.split("?", 2), i = new URLSearchParams(r);
	return t.kubeconfig && i.set("kubeconfig", t.kubeconfig), t.kubecontext && i.set("kubecontext", t.kubecontext), i.size ? `${n}?${i}` : e;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionNamespaceField.js
function Vi({ field: e, selection: t, fetcher: n, namespacesUrl: r }) {
	let i = (0, W.useMemo)(() => () => n(Bi(r, {
		kubeconfig: t.kubeconfig ?? "",
		kubecontext: t.kubecontext ?? ""
	})), [
		n,
		r,
		t.kubeconfig,
		t.kubecontext
	]);
	return /* @__PURE__ */ (0, G.jsx)(ne, {
		value: typeof e.value == "string" ? e.value : "",
		onChange: e.onChange,
		loadNamespaces: i
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionKubernetesField.js
function Hi({ field: e, context: t, base: n, fetcher: r }) {
	let i = zi(t?.rootValue), [a, o] = (0, W.useState)([]), [s, c] = (0, W.useState)(""), [l, u] = (0, W.useState)(!1), [d, f] = (0, W.useState)(!1), p = e.schema["x-clicky-component"] === "k8s-context-selector";
	(0, W.useEffect)(() => {
		if (!p) return;
		let e = !0;
		return u(!0), c(""), o([]), r(Bi(`${n}/contexts`, { kubeconfig: i.kubeconfig ?? "" })).then((t) => {
			e && o(t.contexts);
		}).catch((t) => {
			e && c(t instanceof Error ? t.message : String(t));
		}).finally(() => {
			e && u(!1);
		}), () => {
			e = !1;
		};
	}, [
		n,
		r,
		p,
		i.kubeconfig
	]);
	let g = (0, W.useCallback)(async (e, t) => {
		let r = await fetch(`${n}/files?path=${encodeURIComponent(e)}`, { signal: t });
		if (!r.ok) throw Error(await r.text());
		return r.json();
	}, [n]), _ = typeof e.value == "string" ? e.value : "", v = (n) => {
		if (!t?.onRootChange) {
			e.onChange(n);
			return;
		}
		let r = t.rootValue?.properties;
		t.onRootChange({
			...t.rootValue,
			properties: {
				...r,
				kubeconfig: n
			}
		});
	};
	return p ? /* @__PURE__ */ (0, G.jsxs)("div", {
		className: "space-y-2",
		title: e.description,
		children: [
			/* @__PURE__ */ (0, G.jsx)(k, {
				ariaLabel: "Kubecontext",
				label: /* @__PURE__ */ (0, G.jsx)(it, {
					className: "size-4 text-muted-foreground",
					"aria-hidden": !0
				}),
				value: _,
				placeholder: "Current context",
				options: [{
					value: "",
					label: "Use current context"
				}, ...a.map((e) => ({
					value: e,
					label: e
				}))],
				onChange: e.onChange,
				loading: l,
				allowCustomValue: !0
			}),
			s && /* @__PURE__ */ (0, G.jsxs)("details", {
				className: "text-sm text-destructive break-all",
				children: [/* @__PURE__ */ (0, G.jsx)("summary", {
					role: "alert",
					children: "Could not load contexts. Check the kubeconfig file path or browse for a file."
				}), /* @__PURE__ */ (0, G.jsx)("p", {
					className: "mt-2 text-xs",
					children: s
				})]
			}),
			!l && !s && _ && !a.includes(_) && /* @__PURE__ */ (0, G.jsxs)("p", {
				role: "alert",
				className: "text-sm text-destructive",
				children: [
					"Context “",
					_,
					"” is not in this kubeconfig. Choose a context or check the file."
				]
			})
		]
	}) : /* @__PURE__ */ (0, G.jsxs)("div", {
		className: "flex min-w-0 items-center gap-2",
		children: [/* @__PURE__ */ (0, G.jsx)(m, {
			value: _,
			onChange: v,
			"aria-label": "Kubeconfig file",
			placeholder: "$KUBECONFIG",
			title: e.description,
			className: "min-w-0 flex-1",
			prefix: /* @__PURE__ */ (0, G.jsx)(rt, {
				className: "size-4 text-muted-foreground",
				"aria-hidden": !0
			}),
			suffix: typeof window < "u" && nt(window.location.hostname) && /* @__PURE__ */ (0, G.jsx)("button", {
				type: "button",
				"aria-label": "Browse kubeconfig files",
				title: "Browse kubeconfig files",
				className: "inline-flex size-6 items-center justify-center rounded text-muted-foreground hover:bg-accent hover:text-foreground",
				onClick: () => f(!0),
				children: /* @__PURE__ */ (0, G.jsx)(h, {
					className: "size-4",
					"aria-hidden": !0
				})
			})
		}), d && /* @__PURE__ */ (0, G.jsx)(tt, {
			open: d,
			onClose: () => f(!1),
			initialPath: _,
			load: g,
			onSelect: v
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionSecretField.js
function Ui({ field: e, createLoaders: t, selection: n, namespace: r, endpointExtraMode: i, ...a }) {
	let o = (0, W.useMemo)(() => t({
		kubeconfig: n.kubeconfig ?? "",
		kubecontext: n.kubecontext ?? ""
	}), [
		t,
		n.kubeconfig,
		n.kubecontext
	]);
	return /* @__PURE__ */ (0, G.jsx)(Ve, {
		field: e,
		namespace: r,
		allowWorkload: e.schema["x-clicky-component"] === "k8s-url-selector",
		loaders: o,
		...i ? { endpointExtraMode: i } : {},
		...a
	}, `${n.kubeconfig ?? ""}/${n.kubecontext ?? ""}`);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionSchemaFormExtensions.js
var Wi = "k8s-namespace-selector", Gi = "x-clicky-secret-sources", Ki = "x-clicky-url-sources", qi = [
	"secret",
	"configmap",
	"helm",
	"serviceaccount",
	"onepassword",
	"value"
], Ji = qi.filter((e) => e !== "serviceaccount"), Yi = async (e) => {
	let t = await fetch(e, { headers: { Accept: "application/json" } });
	if (!t.ok) throw Error(`GET ${e} failed with ${t.status}: ${(await t.text()).trim()}`);
	return await t.json();
};
function Xi(e, t, n) {
	let r = e[t];
	if (r === void 0) return [...n];
	if (!Array.isArray(r) || r.length === 0) throw Error(`connection schema ${t} must be a non-empty array of secret sources`);
	return r.map((e) => {
		if (!qi.includes(e)) throw Error(`connection schema ${t} lists unknown source ${JSON.stringify(e)}; expected one of ${qi.join(", ")}`);
		return e;
	});
}
function Zi(e) {
	return {
		secretSources: Xi(e, Gi, qi),
		urlSources: Xi(e, Ki, Ji)
	};
}
var Qi = (e) => e?.["x-clicky-hoist"] === !0, $i = (e) => Qi(e.nested.host) && Qi(e.nested.port), ea = (e) => $i(e) ? Object.keys(e.root).find((t) => {
	let n = e.root[t];
	return n?.["x-clicky-component"] === "k8s-url-selector" && n.readOnly !== !0;
}) : void 0, ta = (e) => e.root.name !== void 0 && e.root.name.readOnly !== !0 && e.root.namespace?.["x-clicky-component"] === Wi && e.root.namespace.readOnly !== !0, na = (e) => e.nested.kubeconfig !== void 0 && e.nested.kubecontext !== void 0;
function ra(e) {
	return e.rootValue && e.onRootChange ? {
		rootValue: e.rootValue,
		onRootChange: e.onRootChange
	} : void 0;
}
function ia(e) {
	return y(e.properties) ? e.properties : {};
}
function aa(e, t, n) {
	let r = { ...ia(e.rootValue) };
	n ? r[t] = n : delete r[t], e.onRootChange({
		...e.rootValue,
		properties: r
	});
}
function oa(e, t, n) {
	return {
		key: t,
		kind: "string",
		label: n.title ?? t,
		...n.description ? { description: n.description } : {},
		required: !1,
		schema: n,
		value: ia(e.rootValue)[t],
		onChange: (n) => aa(e, t, typeof n == "string" ? n : "")
	};
}
function sa(e) {
	return e ? `&namespace=${encodeURIComponent(e)}` : "";
}
function ca({ apiBase: e, fetcher: t = Yi }) {
	let n = `${R(e)}/connections`;
	return {
		loadResources: (e, r) => t(`${n}/secrets?kind=${e}${sa(r)}`),
		loadKeyPreview: (e, r, i) => t(`${n}/secrets/preview?kind=${e}&name=${encodeURIComponent(r)}${sa(i)}`),
		loadHelmValues: (e, r) => t(`${n}/secrets/helm-values?name=${encodeURIComponent(e)}${sa(r)}`),
		loadServiceAccounts: (e) => t(`${n}/secrets?kind=serviceaccount${sa(e)}`),
		loadOnePasswordVaults: () => t(`${n}/secrets/onepassword/vaults`),
		loadOnePasswordItems: (e) => t(`${n}/secrets/onepassword/items?vault=${encodeURIComponent(e)}`),
		loadOnePasswordFields: (e, r) => t(`${n}/secrets/onepassword/fields?vault=${encodeURIComponent(e)}&item=${encodeURIComponent(r)}`),
		loadWorkloads: (e, r) => t(`${n}/workloads?namespace=${encodeURIComponent(e)}&kinds=${r.join(",")}`)
	};
}
function la({ apiBase: e, schema: t, fetcher: n = Yi, kubernetes: r = "form" }) {
	let i = Zi(t), a = `${R(e)}/connections/namespaces`, o = (t) => ca({
		apiBase: e,
		fetcher: (e) => n(Bi(e, t))
	}), s = d(t), c = (e) => {
		let t = U(s, e).properties;
		return {
			root: t,
			nested: t.properties?.properties ?? {}
		};
	}, l = `${R(e)}/connections`, u = (e, t) => (0, W.createElement)(Hi, {
		field: e,
		context: t,
		base: l,
		fetcher: n
	}), f = (e, t) => {
		let n = ra(t);
		if (!n || e.readOnly) return e;
		let r = c(n.rootValue);
		if (Qi(e.schema) && $i(r)) {
			if (e.key === "port" || e.key === "host" && ea(r)) return null;
			if (e.key === "host") return {
				...e,
				label: `${e.label}:${r.nested.port?.title ?? "Port"}`
			};
		}
		if (e.schema["x-clicky-component"] === "k8s-url-selector") return {
			...e,
			colSpan: "full"
		};
		if (ta(r)) {
			if (e.key === "namespace") return null;
			if (e.key === "name") return {
				...e,
				colSpan: "full"
			};
		}
		return e;
	}, p = (e, t) => (0, W.createElement)(Vi, {
		field: e,
		selection: zi(t),
		fetcher: n,
		namespacesUrl: a
	}), h = (e) => (0, W.createElement)("span", { className: "text-sm font-medium" }, e), g = (e, t) => {
		let { kubeconfig: n, kubecontext: r } = t.nested;
		if (!n || !r) throw Error("connection kubernetes row needs kubeconfig and kubecontext");
		return (0, W.createElement)("div", {
			className: "grid grid-cols-1 gap-x-2 gap-y-1.5 sm:grid-cols-2",
			role: "group",
			"aria-label": "Kubernetes"
		}, h(n.title ?? "Kubeconfig"), h(r.title ?? "Kubecontext"), u(oa(e, "kubeconfig", n), e), u(oa(e, "kubecontext", r), e));
	}, v = (e, t) => {
		let { host: n, port: r } = t.nested;
		if (!n || !r) throw Error("connection Host:Port mode needs host and port");
		let i = ia(e.rootValue), a = (e) => typeof i[e] == "string" ? i[e] : "", o = n.title ?? "Host";
		return {
			id: "host-port",
			label: o,
			icon: H,
			active: a("host") !== "" || a("port") !== "",
			content: (0, W.createElement)("div", { className: "space-y-1" }, (0, W.createElement)(Ri, {
				host: (0, W.createElement)(m, {
					"aria-label": o,
					placeholder: o,
					...n.description ? { title: n.description } : {},
					value: a("host"),
					onChange: (t) => aa(e, "host", t)
				}),
				port: a("port"),
				portSchema: r,
				onPortChange: (t) => aa(e, "port", t)
			}), n.description ? (0, W.createElement)("p", { className: "text-xs text-muted-foreground" }, n.description) : null)
		};
	}, y = (e, t, n) => {
		let a = n ? ra(n) : void 0, s = a ? c(a.rootValue) : void 0;
		if (a && s && !e.readOnly && r === "form" && e.key === "name" && n?.instancePath === "/name" && na(s)) {
			let r = y(e, t, {
				...n,
				instancePath: ""
			});
			return {
				label: (0, W.createElement)("div", { className: "flex flex-col gap-2" }, g(a, s), r.label),
				value: r.value
			};
		}
		if (a && s && e.key === "name" && ta(s)) {
			let e = s.root.namespace, n = {
				key: "namespace",
				kind: "string",
				label: e.title ?? "Namespace",
				required: !1,
				schema: e,
				value: a.rootValue.namespace,
				onChange: (e) => a.onRootChange({
					...a.rootValue,
					namespace: e
				})
			};
			return {
				label: (0, W.createElement)("div", { className: "grid grid-cols-2 gap-2" }, t.label, h(n.label)),
				value: (0, W.createElement)("div", { className: "grid grid-cols-2 gap-2" }, t.value, p(n, a.rootValue))
			};
		}
		if (a && s && !e.readOnly && e.key === "host" && Qi(e.schema) && $i(s)) {
			let e = ia(a.rootValue).port;
			return {
				...t,
				value: (0, W.createElement)(Ri, {
					host: t.value,
					port: typeof e == "string" ? e : "",
					portSchema: s.nested.port ?? {},
					onPortChange: (e) => aa(a, "port", e)
				})
			};
		}
		if (e.key === "properties" && e.schema.properties?.kubeconfig && e.schema.properties?.kubecontext) {
			let { kubeconfig: t, kubecontext: i, ...o } = e.schema.properties, c = !e.readOnly && a && s && na(s), l = Object.fromEntries(Object.entries(o).filter(([, e]) => e["x-clicky-hoist"] !== !0)), u = (t, r) => (0, W.createElement)("section", {
				className: "space-y-2",
				"aria-label": t
			}, (0, W.createElement)("h3", { className: "text-sm font-medium border-b pb-2" }, t), (0, W.createElement)(_, {
				schema: r,
				value: e.value ?? {},
				onChange: e.onChange,
				...n?.rootValue ? { rootValue: n.rootValue } : {},
				...n?.onRootChange ? { onRootChange: n.onRootChange } : {},
				...n?.instancePath ? { instancePath: n.instancePath } : {},
				readOnly: e.readOnly === !0,
				post: [y],
				showPreferencesMenu: !1
			}));
			return {
				label: null,
				value: (0, W.createElement)("div", { className: "space-y-4" }, r === "external" || c ? null : u("Kubernetes resolution", {
					type: "object",
					"x-columns": 2,
					properties: {
						kubeconfig: t,
						kubecontext: i
					}
				}), Object.keys(l).length ? u(e.label, {
					...e.schema,
					type: "object",
					properties: l
				}) : null)
			};
		}
		let l = zi(n?.rootValue), d = e.schema["x-clicky-component"];
		if (!e.readOnly && (d === "k8s-context-selector" || d === "k8s-kubeconfig-selector")) return {
			...t,
			value: u(e, n ?? {})
		};
		if (!e.readOnly && (d === "k8s-secret-selector" || d === "k8s-url-selector")) {
			let r = a && s && e.key === ea(s) ? v(a, s) : void 0;
			return {
				...t,
				value: (0, W.createElement)(Ui, {
					field: e,
					createLoaders: o,
					selection: l,
					namespace: typeof n?.rootValue?.namespace == "string" ? n.rootValue.namespace : "",
					endpointExtraMode: r,
					...i
				})
			};
		}
		return e.readOnly || e.schema["x-clicky-component"] !== Wi ? t : {
			label: t.label,
			value: p(e, n?.rootValue ?? {})
		};
	};
	return {
		pre: [f],
		post: [y]
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionFormSupport.js
var ua = "rounded-md border border-destructive/40 bg-destructive/5 p-3 text-sm text-destructive";
function da(e) {
	return e instanceof Error ? e.message : String(e);
}
function fa(e) {
	return (0, oe.useQuery)({
		queryKey: ["entity-schema", Pi.path],
		queryFn: async () => await e.getSchema(Pi.path) ?? null,
		staleTime: 3e5,
		retry: 0
	});
}
function pa({ apiBase: e, schema: t, host: n, fetcher: r, kubernetes: i }) {
	let a = (0, W.useMemo)(() => {
		if (!t) return {};
		try {
			return { extensions: la({
				apiBase: e,
				schema: t,
				...r ? { fetcher: r } : {},
				...i ? { kubernetes: i } : {}
			}) };
		} catch (e) {
			return { error: da(e) };
		}
	}, [
		e,
		t,
		r,
		i
	]);
	return {
		extensions: (0, W.useMemo)(() => Ni(Mi(a.extensions, n)), [a.extensions, n]),
		...a.error ? { error: a.error } : {}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionFormDialog.js
function ma({ apiBase: e, client: t, action: n, lockedValues: r, initialValue: i, title: a, submitLabel: o, extensions: s, footerActions: c, notice: l, hiddenKeys: u, submitBlocker: d, onClose: f, onSaved: p }) {
	return /* @__PURE__ */ (0, G.jsx)(bi, {
		client: t,
		action: n,
		submitLabel: o,
		formPre: s.pre,
		formPost: s.post,
		footerActions: c,
		...r ? { lockedValues: r } : {},
		...i ? { initialValue: i } : {},
		...u ? { hiddenKeys: u } : {},
		...d ? { submitBlocker: d } : {},
		onSuccess: p,
		renderLayout: (e) => /* @__PURE__ */ (0, G.jsx)(P, {
			open: !0,
			onClose: f,
			confirmClose: e.dirty === !0,
			title: typeof a == "function" ? a(e) : a,
			size: "2xl",
			footer: e.footer,
			children: /* @__PURE__ */ (0, G.jsxs)("div", {
				className: "space-y-4",
				children: [e.body, l]
			})
		}),
		fallback: /* @__PURE__ */ (0, G.jsx)("div", {
			className: ua,
			children: `GET ${e}/connection served no connection JSON Schema (Accept: application/schema+json).`
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionActionTypes.js
async function ha({ apiBase: e, action: t, value: n }) {
	let r = await fetch(`${R(e)}/connection/${t}`, {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify(n)
	});
	if (!r.ok) throw Error(await r.text() || `${r.status} ${r.statusText}`);
	return r.json();
}
function ga(e) {
	return e < 1 ? "<1 ms" : e < 1e3 ? `${Math.round(e)} ms` : `${(e / 1e3).toFixed(+(e < 1e4))} s`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionErrorView.js
function _a({ message: e }) {
	return /* @__PURE__ */ (0, G.jsx)("div", {
		className: "whitespace-pre-wrap break-words text-destructive",
		children: e
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionResolveView.js
function va({ resolved: e }) {
	let t = [], n = (e, n) => {
		n && t.push([e, n]);
	};
	n("URL", e.url), n("Username", e.username), n("Password", e.password), n("Certificate", e.certificate);
	for (let [t, r] of Object.entries(e.properties ?? {})) n(t, r);
	return t.length === 0 ? /* @__PURE__ */ (0, G.jsx)("div", {
		className: "text-muted-foreground",
		children: "Nothing to resolve."
	}) : /* @__PURE__ */ (0, G.jsxs)("div", {
		className: "space-y-2",
		children: [/* @__PURE__ */ (0, G.jsx)("div", {
			className: "font-medium",
			children: "Resolved values"
		}), /* @__PURE__ */ (0, G.jsx)("dl", {
			className: "space-y-1",
			children: t.map(([e, t]) => /* @__PURE__ */ (0, G.jsxs)("div", {
				className: "grid grid-cols-[7rem_1fr] gap-2",
				children: [/* @__PURE__ */ (0, G.jsx)("dt", {
					className: "text-muted-foreground",
					children: e
				}), /* @__PURE__ */ (0, G.jsx)("dd", {
					className: "break-all font-mono text-xs",
					children: t
				})]
			}, e))
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionTestView.js
function ya({ result: e }) {
	return /* @__PURE__ */ (0, G.jsxs)("div", {
		className: "space-y-1",
		children: [
			/* @__PURE__ */ (0, G.jsx)("div", {
				className: "font-medium",
				children: "Connection test"
			}),
			/* @__PURE__ */ (0, G.jsx)("div", {
				className: "whitespace-pre-wrap break-words text-muted-foreground",
				children: e.message
			}),
			e.url && /* @__PURE__ */ (0, G.jsx)("div", {
				className: "break-all font-mono text-xs text-muted-foreground",
				children: e.url
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionActionStatus.js
function ba({ outcome: e }) {
	let t = "error" in e || e.action === "test" && !e.result.ok, n = t ? "Failed" : e.action === "test" ? "Reachable" : "Resolved", r = "error" in e ? /* @__PURE__ */ (0, G.jsx)(_a, { message: e.error }) : e.action === "test" ? /* @__PURE__ */ (0, G.jsx)(ya, { result: e.result }) : /* @__PURE__ */ (0, G.jsx)(va, { resolved: e.resolved }), i = /* @__PURE__ */ (0, G.jsxs)("button", {
		type: "button",
		className: t ? "inline-flex items-center gap-1.5 text-sm font-medium text-destructive" : "inline-flex items-center gap-1.5 text-sm font-medium text-emerald-600",
		"aria-label": `${n} in ${ga(e.elapsedMs)}; show details`,
		children: [
			t ? /* @__PURE__ */ (0, G.jsx)(g, {
				size: 16,
				className: "text-destructive"
			}) : /* @__PURE__ */ (0, G.jsx)(N, {
				size: 16,
				className: "text-emerald-600"
			}),
			/* @__PURE__ */ (0, G.jsx)("span", { children: n }),
			/* @__PURE__ */ (0, G.jsxs)("span", {
				className: "font-normal text-muted-foreground",
				children: ["· ", ga(e.elapsedMs)]
			})
		]
	});
	return /* @__PURE__ */ (0, G.jsx)(D, {
		trigger: i,
		placement: "top",
		delay: 120,
		cardClassName: "w-96 whitespace-normal p-3 text-sm",
		children: r
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionTestButton.js
function xa({ apiBase: e, value: t, canSubmit: n }) {
	let [r, i] = (0, W.useState)(null), [a, o] = (0, W.useState)(null), s = a && a.forValue === t ? a.outcome : null, c = async (n) => {
		let r = t;
		i(n), o(null);
		let a = performance.now();
		try {
			let i = await ha({
				apiBase: e,
				action: n,
				value: t
			}), s = performance.now() - a;
			o({
				forValue: r,
				outcome: n === "test" ? {
					action: n,
					elapsedMs: s,
					result: i
				} : {
					action: n,
					elapsedMs: s,
					resolved: i
				}
			});
		} catch (e) {
			o({
				forValue: r,
				outcome: {
					action: n,
					elapsedMs: performance.now() - a,
					error: e instanceof Error ? e.message : String(e)
				}
			});
		} finally {
			i(null);
		}
	};
	return /* @__PURE__ */ (0, G.jsxs)("div", {
		className: "flex items-center gap-3",
		"aria-live": "polite",
		children: [s && /* @__PURE__ */ (0, G.jsx)(ba, { outcome: s }), /* @__PURE__ */ (0, G.jsx)(z, {
			label: r === "test" ? "Testing…" : r === "resolve" ? "Resolving…" : "Test",
			variant: "outline",
			loading: r !== null,
			disabled: r !== null || !n,
			onClick: () => c("test"),
			items: [{
				label: "Resolve values",
				onSelect: () => c("resolve")
			}],
			title: "Connection actions"
		})]
	});
}
export { pa as a, Pi as c, Fi as d, bi as f, da as i, Li as l, ma as n, fa as o, st as p, ua as r, Yi as s, xa as t, Ii as u };
