import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { l as n } from "./ErrorDetails-B4m_whN0.js";
import { t as r } from "./jsx-runtime-C0KsAkZQ.js";
import { n as i, r as a } from "./UiClose-BzvHrl_N.js";
import { H as o, N as s, R as c, _ as l, o as u, p as d, s as f, v as p, y as m } from "./duration-i9IBz6e8.js";
import { u as h } from "./field-clear-button-C5ddA2ui.js";
import { o as g, t as _ } from "./button-n0Hr0htD.js";
import { Ct as v, Jt as y, R as b, Vt as x, b as S, ft as C, ht as w, it as T } from "./Tabs-CEM8BBl5.js";
import { d as E, n as D, t as ee } from "./SegmentedControl-DrPy82tQ.js";
import { C as O, S as k, c as A, n as j, w as M } from "./apiClient-DT29L64v.js";
import { i as te, n as N, o as ne, r as P, t as F } from "./UiHardDrive-BhRq0qQ7.js";
import { I } from "./Callout-CL0N7qa0.js";
import { i as re, n as ie, r as L, t as ae } from "./WorkloadPicker-CDnWMTsQ.js";
import { t as R } from "./SchemaActionForm-DSamEAwC.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/ConnectionLoggingPolicy.model.js
var z = /* @__PURE__ */ e(t(), 1), B = /* @__PURE__ */ e(r(), 1), V = [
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
new Map(V.map((e, t) => [e, t]));
var H = /^([0-9]+(?:\.[0-9]+)?)(ms|s|m|h)$/;
function U(e) {
	if (!e || typeof e != "object") return !1;
	let t = e;
	return (t.family === "generic" || t.family === "sql" || t.family === "http") && typeof t.slowThreshold == "string" && H.test(t.slowThreshold.trim()) && typeof t.thresholdLabel == "string" && Array.isArray(t.events) && t.events.every((e) => e && typeof e.event == "string" && typeof e.property == "string" && typeof e.label == "string" && typeof e.description == "string" && typeof e.default == "string" && Array.isArray(e.captures) && e.captures.every((e) => typeof e == "string") && !!e.example && typeof e.example == "object" && !Array.isArray(e.example) && typeof e.prettyExample == "string" && V.includes(e.default));
}
function W(e, t) {
	let n = t[e.property];
	return V.includes(n) ? n : e.default;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiK8sEndpoint.js
var oe = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, B.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "6 5.5 21 21",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, B.jsx)("path", {
		fill: "currentColor",
		fillRule: "evenodd",
		d: "M6.574 19.668h5.317v3.73H6.574Zm7.258 0h5.316v3.73h-5.316Zm7.254 0h5.32v3.73h-5.32ZM12.277 8.602h8.426v3.73h-8.426Z"
	}), /* @__PURE__ */ (0, B.jsx)("path", {
		fill: "currentColor",
		d: "m13.313 13.191.84.844-3.762 3.762-.84-.844Zm-4.438 5.297.477-1.808.476-1.805 1.328 1.316 1.324 1.313-1.8.492Zm9.992-5.297-.844.844 3.762 3.762.844-.844Zm4.434 5.297-.477-1.808-.476-1.805-1.325 1.316-1.328 1.313 1.805.492Zm-6.371-4.972-1.192-.004-.031 4.11 1.191.007Zm-.653 5.668.953-1.606.95-1.61-3.735-.038.914 1.629Z"
	})]
}), {
	__source: "incumbent",
	__viewBox: "6 5.5 21 21",
	__group: "kubernetes",
	__consumerName: "k8s-endpoint",
	displayName: "UiK8sEndpoint"
}), se = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, B.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "5.5 6.5 22 22",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, B.jsx)("path", {
		fill: "currentColor",
		d: "M21.512 23.446h-4.153L8.363 12.191H5.762V8.508h4.23l9.004 11.254h2.516v-2.914l5.707 4.754-5.707 4.757Zm-4.528-8.691 2.012-2.516h2.516v2.914l5.707-4.754-5.707-4.757v2.914h-4.153l-2.664 3.332Zm-6.578 2.492L8.363 19.81H5.762v3.683h4.23l2.703-3.379Z"
	})
}), {
	__source: "incumbent",
	__viewBox: "5.5 6.5 22 22",
	__group: "kubernetes",
	__consumerName: "k8s-ingress",
	displayName: "UiK8sIngress"
}), ce = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, B.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "7 6.5 19 19",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, B.jsx)("path", {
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
}), G = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, B.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "6 5.5 21 21",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, B.jsx)("path", {
		fill: "currentColor",
		fillRule: "evenodd",
		d: "M6.574 19.668h5.317v3.73H6.574Zm7.258 0h5.316v3.73h-5.316Zm7.254 0h5.32v3.73h-5.32ZM12.277 8.602h8.426v3.73h-8.426Z"
	}), /* @__PURE__ */ (0, B.jsx)("path", {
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
}), le = [
	80,
	443,
	8080
];
function ue(e, t = le) {
	if (!e?.length) return;
	let n = new Set(e.map((e) => e.number)), r = t.find((e) => n.has(e));
	return String(r ?? e[0].number);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/EndpointSelector.model.js
var K = {
	svc: "service",
	ip: "cluster-ip",
	proxy: "api-proxy",
	host: "ingress",
	portforward: "port-forward"
}, de = Object.fromEntries(Object.entries(K).map(([e, t]) => [t, e])), q = /^([a-z]+):\/\/([^/:?#]*)(?::(\d+))?([^?#]*)(?:\?(.+))?$/;
function fe(e) {
	return /^\d+$/.test(e) && Number(e) >= 1 && Number(e) <= 65535;
}
function pe(e, t, n) {
	let r = t.indexOf("."), i = r >= 0 ? t.slice(0, r) : t, a = r >= 0 ? t.slice(r + 1) : "";
	if (i) return {
		kind: e === "ingress" ? "ingress" : e === "port-forward" && new URLSearchParams(n).get("kind") === "deployment" ? "deployment" : "service",
		name: i,
		...a ? { namespace: a } : {}
	};
}
function me(e) {
	let t = q.exec(e);
	if (!t) return;
	let [, n = "", r = "", i = "", a = "", o = ""] = t, s = K[n];
	if (!s || i && !fe(i) || s === "port-forward" && (new URLSearchParams(o).has("selector") || ![
		"",
		"service",
		"deployment"
	].includes(new URLSearchParams(o).get("kind") ?? ""))) return;
	let c = pe(s, r, o);
	if (c) return {
		mode: s,
		target: c,
		...i ? { port: i } : {},
		...a ? { path: a } : {}
	};
}
function he(e) {
	if (typeof e == "string" && e !== "") return me(e) ?? {
		mode: "url",
		source: N(e)
	};
}
function ge(e) {
	if (!e.name) throw Error("Endpoint workload mode requires a workload name");
	return e.namespace ? `${e.name}.${e.namespace}` : e.name;
}
function _e(e) {
	if (e.mode === "ingress" && e.target.kind !== "ingress") throw Error("Ingress endpoint mode requires an ingress target");
	if (e.mode !== "ingress" && e.mode !== "port-forward" && e.target.kind !== "service") throw Error(`${e.mode} endpoint mode requires a service target`);
	if (e.mode === "port-forward" && !["service", "deployment"].includes(e.target.kind)) throw Error("Port-forward endpoint mode requires a service or deployment target");
	if (e.port && !fe(e.port)) throw Error(`Endpoint port "${e.port}" must be between 1 and 65535`);
	if (e.path && !e.path.startsWith("/")) throw Error(`Endpoint path "${e.path}" must start with /`);
}
function ve(e) {
	return e === void 0 || e.mode === "url" && P(e.source) === "";
}
function ye(e) {
	if (!e) return "";
	if (e.mode === "url") return P(e.source);
	_e(e);
	let t = de[e.mode], n = e.port ? `:${e.port}` : "", r = e.path ?? "", i = e.mode === "port-forward" && e.target.kind === "deployment" ? "?kind=deployment" : "";
	return `${t}://${ge(e.target)}${n}${r}${i}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/EndpointSelector.js
var be = {
	url: "URL",
	service: "Service",
	"cluster-ip": "Cluster IP",
	"api-proxy": "API proxy",
	ingress: "Ingress",
	"port-forward": "Port-forward"
}, xe = {
	url: c,
	service: G,
	"cluster-ip": oe,
	"api-proxy": k,
	ingress: se,
	"port-forward": ce
}, Se = {
	service: ["service"],
	"cluster-ip": ["service"],
	"api-proxy": ["service"],
	ingress: ["ingress"],
	"port-forward": ["service", "deployment"]
}, Ce = "col-span-2 max-w-full min-w-0 @min-[40rem]/endpoint:col-span-1", we = "max-w-full min-w-0 w-full", Te = "max-w-full min-w-0 w-full", Ee = "col-span-2 max-w-full min-w-0 @min-[40rem]/endpoint:col-span-3 @min-[56rem]/endpoint:col-span-1";
function J(e) {
	return e !== void 0 && e.mode !== "url";
}
function De(e, t) {
	return e.kind !== t.kind || e.namespace !== t.namespace ? !1 : e.kind === "ingress" && t.kind === "ingress" ? e.name === t.name && e.host === t.host : e.name === t.name;
}
function Oe(e, t, n) {
	return e.kind === "ingress" ? L(e.namespace ?? t, e.kind, {
		name: e.name,
		hosts: [e.host ?? n?.hosts?.[0] ?? e.name]
	}) : L(e.namespace ?? t, e.kind, { name: e.name });
}
function ke(e, t, n) {
	return e[t]?.find((e) => t === "ingress" ? e.hosts?.[0] === n : e.name === n);
}
function Ae(e) {
	return (e?.ports ?? []).map((e) => ({
		value: String(e.number),
		label: e.name ? `${e.name} (${e.number})` : String(e.number)
	}));
}
var je = {
	http: "80",
	https: "443"
};
function Me(e) {
	if (!/^\d+$/.test(e)) return !1;
	let t = Number(e);
	return t >= 1 && t <= 65535;
}
function Ne({ value: e, onChange: t, namespace: n, modes: r, defaultMode: a, loadWorkloads: s, allowNamespaceSelection: c = !1, loadNamespaces: l, onNamespaceChange: u, urlSelector: d, modeKinds: f, defaults: p, preferredPorts: m = le, schemes: h, allowCustomScheme: _ = !0, allowCustomPort: v = !1, showScheme: y = !1, showPath: b = !1, showIngressPort: x = !1, extraMode: S, className: w }) {
	let T = a ?? r[0];
	if (!T || !r.includes(T)) throw Error("EndpointSelector requires a default mode included in modes");
	if (S && r.includes(S.id)) throw Error(`EndpointSelector extra mode "${S.id}" collides with a built-in mode`);
	if (e && !r.includes(e.mode)) throw Error(`EndpointSelector value mode "${e.mode}" is disabled`);
	if (c && !l) throw Error("EndpointSelector namespace selection requires loadNamespaces");
	let E = S?.id, [D, k] = (0, z.useState)(S?.active && ve(e) ? S.id : e?.mode ?? T), [A, j] = (0, z.useState)({}), M = (0, z.useRef)({}), N = (0, z.useRef)(n), ne = r.join(",");
	(0, z.useEffect)(() => {
		k((t) => t === E && ve(e) ? t : e?.mode ?? (r.includes(t) ? t : T));
	}, [
		e,
		T,
		ne,
		E
	]);
	let P = S !== void 0 && D === E, F = P ? "url" : D, I = (0, z.useMemo)(() => F === "url" ? [] : f?.[F] ?? Se[F], [F, f]), re = (0, z.useCallback)(async (e, t) => {
		let r = t ?? n;
		N.current !== r && (N.current = r, M.current = {}, j({}));
		let i = r ? await s(e, r) : await s(e), a = { ...i };
		return e.includes("ingress") && (a.ingress = (i.ingress ?? []).filter((e) => e.hosts?.[0])), N.current === r && (M.current = {
			...M.current,
			...a
		}, j(M.current)), a;
	}, [s, n]), L = (0, z.useMemo)(() => {
		if (!J(e)) return;
		let t = e.target;
		return A[t.kind]?.find((e) => t.kind === "ingress" ? e.name === t.name || e.hosts?.[0] === t.host : e.name === t.name);
	}, [A, e]), R = (0, z.useMemo)(() => Ae(L), [L]), V = J(e) ? e.port : void 0, H = V && L && R.length > 0 && !R.some((e) => e.value === V) ? `Port ${V} is not exposed by workload "${L.name}"` : void 0;
	(0, z.useEffect)(() => {
		if (!J(e) || e.port || !L) return;
		let n = ue(L.ports, m);
		n && t({
			...e,
			port: n
		});
	}, [
		t,
		m,
		L,
		e
	]);
	let U = S?.label, W = S?.icon, oe = (0, z.useMemo)(() => {
		let e = r.map((e) => ({
			id: e,
			label: be[e],
			icon: xe[e],
			iconClassName: "text-muted-foreground"
		}));
		if (E === void 0 || U === void 0) return e;
		let t = {
			id: E,
			label: U,
			...W ? { icon: W } : {},
			iconClassName: "text-muted-foreground"
		}, n = r.indexOf("url") + 1;
		return [
			...e.slice(0, n),
			t,
			...e.slice(n)
		];
	}, [
		r,
		E,
		U,
		W
	]), se = (n) => {
		if (n === E) {
			k(n), ve(e) || t(void 0);
			return;
		}
		let r = n;
		k(r), r === "url" ? (u?.(void 0), e?.mode !== "url" && t(void 0)) : J(e) && (f?.[r] ?? Se[r]).includes(e.target.kind) ? t({
			...e,
			mode: r
		}) : t(void 0);
	}, ce = (r) => {
		let i = r ? ie(r) : void 0;
		if (!i || !i.name) {
			t(void 0);
			return;
		}
		let a = i.kind;
		if (!a || !I.includes(a)) throw Error(`EndpointSelector received unsupported workload key "${r}"`);
		let o = ke(M.current, a, i.name);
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
		let l = J(e) ? e : void 0, u = Ae(o).map((e) => e.value), d = l?.port ?? "", f = d && (l && De(l.target, c) || u.includes(d)) ? d : ue(o.ports, m) ?? (a === "ingress" ? void 0 : p?.port), h = {
			mode: F,
			target: c
		}, g = l?.scheme ?? p?.scheme, _ = l?.path ?? p?.path;
		g && (h.scheme = g), f && (h.port = f), _ && (h.path = _), t(h);
	}, G = (n, r) => {
		if (!J(e)) return;
		let i = { ...e };
		r ? i[n] = r : delete i[n], t(i);
	}, K = J(e) && e.mode === F ? Oe(e.target, n, L) : "", de = F !== "url" && (F !== "ingress" || x), q = F === "ingress" && J(e) && e.scheme ? je[e.scheme.toLowerCase()] : void 0;
	return /* @__PURE__ */ (0, B.jsxs)("div", {
		className: g("@container/endpoint space-y-density-2", w),
		children: [/* @__PURE__ */ (0, B.jsx)(ee, {
			value: D,
			options: oe,
			onChange: se,
			wrap: !0,
			"aria-label": "Endpoint access mode"
		}), P ? S.content : F === "url" ? (() => {
			if (!d) throw Error("EndpointSelector url mode requires urlSelector");
			return /* @__PURE__ */ (0, B.jsx)(te, {
				...d,
				value: e?.mode === "url" ? e.source : void 0,
				onChange: (e) => t(e ? {
					mode: "url",
					source: e
				} : void 0)
			});
		})() : /* @__PURE__ */ (0, B.jsx)("div", {
			className: "space-y-density-2",
			children: /* @__PURE__ */ (0, B.jsxs)("div", {
				className: "grid w-full max-w-full min-w-0 grid-cols-2 items-end gap-density-2 @min-[40rem]/endpoint:grid-cols-[minmax(14rem,1fr)_auto_auto] @min-[56rem]/endpoint:grid-cols-[minmax(14rem,1fr)_auto_auto_minmax(14rem,1fr)]",
				"data-slot": "endpoint-fields",
				children: [
					/* @__PURE__ */ (0, B.jsx)("div", {
						className: Ce,
						"data-slot": "endpoint-workload-field",
						children: /* @__PURE__ */ (0, B.jsx)(O, {
							label: "Workload",
							children: /* @__PURE__ */ (0, B.jsx)(ae, {
								value: K,
								onChange: ce,
								loadWorkloads: re,
								...n ? { namespace: n } : {},
								...c ? { allowNamespaceSelection: !0 } : {},
								...l ? { loadNamespaces: l } : {},
								...u ? { onNamespaceChange: u } : {},
								kinds: I,
								strict: !0,
								allowCustomValue: !1,
								placeholder: "Select workload…"
							})
						})
					}),
					y && /* @__PURE__ */ (0, B.jsx)("div", {
						className: we,
						"data-slot": "endpoint-scheme-field",
						children: /* @__PURE__ */ (0, B.jsx)(O, {
							label: "Scheme",
							children: h?.length && !_ ? /* @__PURE__ */ (0, B.jsx)(ee, {
								value: J(e) ? e.scheme ?? "" : "",
								options: h.map((e) => ({
									id: e,
									label: e
								})),
								onChange: (e) => G("scheme", e),
								"aria-label": "Scheme"
							}) : h?.length ? /* @__PURE__ */ (0, B.jsx)(C, {
								options: h.map((e) => ({
									value: e,
									label: e
								})),
								value: J(e) ? e.scheme ?? "" : "",
								onChange: (e) => G("scheme", e),
								allowCustomValue: _,
								ariaLabel: "Scheme"
							}) : /* @__PURE__ */ (0, B.jsx)(o, {
								value: J(e) ? e.scheme ?? "" : "",
								onChange: (e) => G("scheme", e),
								"aria-label": "Scheme"
							})
						})
					}),
					de && /* @__PURE__ */ (0, B.jsx)("div", {
						className: Te,
						"data-slot": "endpoint-port-field",
						children: /* @__PURE__ */ (0, B.jsx)(O, {
							label: "Port",
							children: /* @__PURE__ */ (0, B.jsx)(C, {
								options: R,
								value: J(e) ? e.port ?? "" : "",
								onChange: (e) => G("port", e),
								onNew: (e) => {
									if (!Me(e)) return null;
									if (!R.length || !L) return {
										value: e,
										label: e
									};
									let t = `Port ${e} is not exposed by workload "${L.name}"`;
									return {
										value: e,
										label: `Use ${e} — not exposed by ${L.name}`,
										selectedLabel: e,
										icon: /* @__PURE__ */ (0, B.jsx)(i, {
											className: "size-4 shrink-0 text-amber-600",
											title: t
										}),
										title: t
									};
								},
								onCreate: (e) => Me(e.value) ? e.value : null,
								prefix: H ? /* @__PURE__ */ (0, B.jsx)(i, {
									className: "size-4 shrink-0 text-amber-600",
									title: H
								}) : void 0,
								allowCustomValue: v,
								...q ? { placeholder: q } : {},
								ariaLabel: "Port"
							})
						})
					}),
					b && /* @__PURE__ */ (0, B.jsx)("div", {
						className: Ee,
						"data-slot": "endpoint-path-field",
						children: /* @__PURE__ */ (0, B.jsx)(O, {
							label: "Path",
							children: /* @__PURE__ */ (0, B.jsx)(o, {
								value: J(e) ? e.path ?? "" : "",
								onChange: (e) => G("path", e),
								"aria-label": "Path",
								...J(e) && e.path ? { title: e.path } : {}
							})
						})
					})
				]
			})
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/SecretFormField.js
function Pe(e) {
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
function Fe({ raw: e, parsed: t, seeded: n, serialize: r, onChange: i }) {
	let a = typeof e == "string" ? e : "", [o, s] = (0, z.useState)(), c = (0, z.useRef)(a);
	(0, z.useEffect)(() => {
		a !== c.current && (c.current = a, s(void 0));
	}, [a]);
	let l = (0, z.useCallback)((e) => {
		s({ value: e });
		let t = r(e);
		c.current = t, i(t);
	}, [i, r]);
	return [o ? o.value : t ?? n, l];
}
function Ie({ field: e, namespace: t, allowWorkload: n, endpointExtraMode: r, loaders: i, secretSources: a, urlSources: o }) {
	let s = (0, z.useCallback)((e) => i.loadResources(e, t), [i, t]), c = (0, z.useCallback)((e, n) => i.loadKeyPreview(e, n, t), [i, t]), l = (0, z.useMemo)(() => i.loadHelmValues ? (e) => i.loadHelmValues(e, t) : void 0, [i, t]), u = (0, z.useCallback)(() => i.loadServiceAccounts(t), [i, t]), d = (0, z.useCallback)((e) => i.loadWorkloads(t, e), [i, t]), f = (0, z.useMemo)(() => ({
		loadVaults: i.loadOnePasswordVaults,
		loadItems: i.loadOnePasswordItems,
		loadFields: i.loadOnePasswordFields
	}), [i]), p = e.schema["x-clicky-default-source"], [m, h] = Fe({
		raw: e.value,
		parsed: N(e.value),
		seeded: Pe(p),
		serialize: P,
		onChange: e.onChange
	}), g = Pe(p), [_, v] = Fe({
		raw: e.value,
		parsed: he(e.value),
		seeded: g ? {
			mode: "url",
			source: g
		} : void 0,
		serialize: ye,
		onChange: e.onChange
	});
	return n ? /* @__PURE__ */ (0, B.jsx)(Ne, {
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
	}) : /* @__PURE__ */ (0, B.jsx)(te, {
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
function Le({ label: e, suffix: t, decrease: n, increase: r, schemaReadOnly: i, onChange: a }) {
	let o = (0, z.useRef)(null), [s, c] = (0, z.useState)(i);
	return (0, z.useLayoutEffect)(() => {
		let e = o.current?.closest("[data-jsf-control]")?.querySelector("input[data-jsf-input]");
		c(i || e?.disabled === !0);
	}), s ? /* @__PURE__ */ (0, B.jsx)("span", {
		ref: o,
		children: t
	}) : /* @__PURE__ */ (0, B.jsxs)("span", {
		ref: o,
		className: "flex items-center gap-1",
		children: [
			t,
			/* @__PURE__ */ (0, B.jsx)(x, {
				icon: w,
				label: `Decrease ${e}`,
				className: "size-7",
				iconClassName: "text-base",
				disabled: n === null,
				onMouseDown: (e) => e.preventDefault(),
				...n === null ? {} : { onClick: () => a(n) }
			}),
			/* @__PURE__ */ (0, B.jsx)(x, {
				icon: y,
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
var Re = [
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
], ze = [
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
], Be = (e) => e === "bytes" ? ze : Re;
function Ve(e) {
	return typeof e == "number" ? Number.isSafeInteger(e) && e > 0 ? String(e) : null : typeof e != "string" || !/^[1-9][0-9]*$/.test(e) ? null : e;
}
function He(e, t) {
	let n = e / t, r = e % t;
	if (r === 0n) return String(n);
	let i = "";
	for (; r !== 0n && i.length < 3;) r *= 10n, i += String(r / t), r %= t;
	return r === 0n ? `${n}.${i}` : null;
}
function Ue(e, t) {
	let n = Ve(e);
	if (n === null) return e;
	let r = BigInt(n);
	for (let e of Be(t).toReversed()) {
		if (r < e.multiplier) continue;
		let t = He(r, e.multiplier);
		if (t !== null) return `${t}${e.label}`;
	}
	return n;
}
function We(e, t) {
	if (e === "count") return Re.find((e) => e.label.toLowerCase() === t.toLowerCase());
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
	return ze.find((e) => e.label.toLowerCase() === n.toLowerCase());
}
function Ge(e, t) {
	let n = e.trim().replaceAll(",", "").replaceAll("_", "").match(/^(\d+(?:\.\d+)?|\.\d+)\s*([a-zA-Z]*)$/);
	if (!n) return null;
	let r = n[1], i = We(t, n[2] ?? "");
	if (!r || !i) return null;
	let [a, o = ""] = r.split("."), s = 10n ** BigInt(o.length), c = BigInt(`${a || "0"}${o}`) * i.multiplier;
	if (c % s !== 0n) return null;
	let l = c / s;
	return l > 0n ? String(l) : null;
}
function Ke(e) {
	let t = e.schema["x-clicky-unit"];
	return t === "count" || t === "bytes" ? t : null;
}
function qe(e, t) {
	let n = Ve(e);
	if (n === null) return null;
	let r = BigInt(n), i = t === "increase" ? r * 2n : r / 2n;
	return i > 0n ? String(i) : null;
}
function Je() {
	return { pre: [(e) => {
		let t = Ke(e);
		return t ? {
			...e,
			value: Ue(e.value, t),
			suffix: /* @__PURE__ */ (0, B.jsx)(Le, {
				label: e.label,
				suffix: e.suffix,
				decrease: qe(e.value, "decrease"),
				increase: qe(e.value, "increase"),
				schemaReadOnly: e.readOnly === !0,
				onChange: e.onChange
			}),
			inputClassName: g(e.inputClassName, e.suffix ? "pr-28" : "pr-20"),
			onChange: (n) => {
				let r = typeof n == "string" ? n : String(n ?? "");
				e.onChange(Ge(r, t) ?? r);
			}
		} : e;
	}] };
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/LocalPathTree.js
function Ye({ entries: e, load: t, selected: n, onSelect: r, onRetry: i }) {
	let [a, o] = (0, z.useState)({}), [s, c] = (0, z.useState)(""), l = (0, z.useRef)(/* @__PURE__ */ new Set());
	(0, z.useEffect)(() => () => {
		for (let e of l.current) e.abort();
	}, []);
	let u = (e) => {
		!e.directory && !e.problem && r(e.path);
	};
	return /* @__PURE__ */ (0, B.jsx)(T, {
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
		renderRow: ({ node: e, loading: t, error: n }) => /* @__PURE__ */ (0, B.jsxs)("div", {
			className: "flex min-w-0 flex-1 flex-wrap items-center gap-2",
			children: [
				/* @__PURE__ */ (0, B.jsxs)("button", {
					type: "button",
					className: "min-w-0 truncate text-left",
					disabled: !!e.problem,
					title: e.problem,
					onClick: e.directory ? void 0 : (t) => {
						t.stopPropagation(), u(e);
					},
					children: [e.name, e.directory ? "/" : ""]
				}),
				t && /* @__PURE__ */ (0, B.jsx)("span", {
					role: "status",
					children: "Loading…"
				}),
				(n != null || e.problem) && /* @__PURE__ */ (0, B.jsx)("span", {
					role: "alert",
					className: "text-destructive",
					children: n instanceof Error ? n.message : String(n ?? e.problem)
				}),
				n != null && /* @__PURE__ */ (0, B.jsx)(_, {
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
function Xe({ open: e, onClose: t, onSelect: n, load: r, initialPath: i = "", accept: a = [] }) {
	let [s, c] = (0, z.useState)(i), [l, u] = (0, z.useState)(i), [d, f] = (0, z.useState)(), [p, m] = (0, z.useState)(""), [h, g] = (0, z.useState)(!1), [v, y] = (0, z.useState)(""), [b, x] = (0, z.useState)(!1), [S, C] = (0, z.useState)(!1), [w, T] = (0, z.useState)(0), E = a.map((e) => e.toLowerCase()).join("\0");
	(0, z.useEffect)(() => y(""), [
		b,
		S,
		E
	]);
	let ee = async (e, t) => {
		let n = await r(e, t);
		return {
			...n,
			entries: n.entries.filter((e) => (b || !e.name.startsWith(".")) && (e.directory || S || a.length === 0 || a.some((t) => e.name.toLowerCase().endsWith(t.toLowerCase()))))
		};
	};
	(0, z.useEffect)(() => {
		e && (c(i), u(i), y(""));
	}, [e, i]), (0, z.useEffect)(() => {
		if (!e) return;
		let t = new AbortController();
		return g(!0), m(""), f(void 0), y(""), r(s, t.signal).then((e) => {
			t.signal.aborted || (f(e), u(e.path));
		}).catch((e) => {
			t.signal.aborted || m(e instanceof Error ? e.message : String(e));
		}).finally(() => {
			t.signal.aborted || g(!1);
		}), () => t.abort();
	}, [
		e,
		s,
		r,
		w
	]);
	let O = (e) => {
		c(e), T((e) => e + 1);
	};
	return /* @__PURE__ */ (0, B.jsx)(D, {
		open: e,
		onClose: t,
		title: "Choose a local file",
		size: "lg",
		footer: /* @__PURE__ */ (0, B.jsxs)(B.Fragment, { children: [/* @__PURE__ */ (0, B.jsx)(_, {
			type: "button",
			variant: "outline",
			onClick: t,
			children: "Cancel"
		}), /* @__PURE__ */ (0, B.jsx)(_, {
			type: "button",
			disabled: !v || h || !!p,
			onClick: () => {
				n(v), t();
			},
			children: "Select file"
		})] }),
		children: /* @__PURE__ */ (0, B.jsxs)("div", {
			className: "space-y-3",
			children: [
				/* @__PURE__ */ (0, B.jsxs)("div", {
					className: "flex gap-2",
					children: [/* @__PURE__ */ (0, B.jsx)(o, {
						"aria-label": "Directory path",
						value: l,
						onChange: u,
						onKeyDown: (e) => {
							e.key === "Enter" && (e.preventDefault(), O(l));
						}
					}), /* @__PURE__ */ (0, B.jsx)(_, {
						type: "button",
						onClick: () => O(l),
						children: "Go"
					})]
				}),
				/* @__PURE__ */ (0, B.jsxs)("nav", {
					"aria-label": "Directory breadcrumbs",
					className: "flex flex-wrap gap-1",
					children: [/* @__PURE__ */ (0, B.jsx)(_, {
						type: "button",
						variant: "ghost",
						onClick: () => O("/"),
						children: "/"
					}), d?.path.split("/").filter(Boolean).map((e, t, n) => /* @__PURE__ */ (0, B.jsx)(_, {
						type: "button",
						variant: "ghost",
						onClick: () => O("/" + n.slice(0, t + 1).join("/")),
						children: e
					}, n.slice(0, t + 1).join("/")))]
				}),
				/* @__PURE__ */ (0, B.jsxs)("div", {
					className: "flex flex-wrap items-center gap-2",
					children: [
						/* @__PURE__ */ (0, B.jsx)(_, {
							type: "button",
							variant: "outline",
							disabled: !d || d.parent === d.path,
							onClick: () => d && O(d.parent),
							children: "Parent folder"
						}),
						/* @__PURE__ */ (0, B.jsxs)("label", { children: [
							/* @__PURE__ */ (0, B.jsx)("input", {
								type: "checkbox",
								checked: b,
								onChange: (e) => x(e.target.checked)
							}),
							" ",
							"Show hidden"
						] }),
						a.length > 0 && /* @__PURE__ */ (0, B.jsxs)("label", { children: [
							/* @__PURE__ */ (0, B.jsx)("input", {
								type: "checkbox",
								checked: S,
								onChange: (e) => C(e.target.checked)
							}),
							" ",
							"All files"
						] })
					]
				}),
				h && /* @__PURE__ */ (0, B.jsx)("p", {
					role: "status",
					children: "Loading files…"
				}),
				p && /* @__PURE__ */ (0, B.jsxs)("div", {
					role: "alert",
					children: [p, /* @__PURE__ */ (0, B.jsx)(_, {
						type: "button",
						onClick: () => T((e) => e + 1),
						children: "Retry"
					})]
				}),
				d && /* @__PURE__ */ (0, B.jsx)(Ye, {
					entries: d.entries.filter((e) => (b || !e.name.startsWith(".")) && (e.directory || S || a.length === 0 || a.some((t) => e.name.toLowerCase().endsWith(t.toLowerCase())))),
					load: ee,
					selected: v,
					onSelect: y,
					onRetry: O
				}, JSON.stringify([
					d.path,
					w,
					b,
					S,
					E
				]))
			]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/local-path.js
function Ze(e) {
	return [
		"localhost",
		"127.0.0.1",
		"[::1]",
		"::1"
	].includes(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiFileCog.js
var Qe = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, B.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, B.jsxs)("g", {
		fill: "none",
		stroke: "currentColor",
		strokeLinecap: "round",
		strokeLinejoin: "round",
		strokeWidth: "2",
		children: [/* @__PURE__ */ (0, B.jsx)("path", { d: "M15 8a1 1 0 0 1-1-1V2a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8zm5 0v12a2 2 0 0 1-2 2h-4.182M3.305 19.53l.923-.382M4 10.592V4a2 2 0 0 1 2-2h8M4.228 16.852l-.924-.383m2.548-1.241l-.383-.923m.383 6.467l-.383.924m2.679-6.468l.383-.923m-.001 7.391l-.382-.924m1.625-3.92l.922-.383m-.922 2.679l.922.383" }), /* @__PURE__ */ (0, B.jsx)("circle", {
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
}), $e = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, B.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, B.jsx)("path", {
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
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, B.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, B.jsx)("path", {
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
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionLoggingSummary.js
function et({ definition: e, value: t = {}, onChange: n, readOnly: r = !1 }) {
	let [i, a] = (0, z.useState)(t), s = i["log.slowThreshold"] ?? e.slowThreshold, c = /^([0-9]+(?:\.[0-9]+)?)(ms|s|m|h)$/.test(s) && Number.parseFloat(s) > 0, l = (e, t, n) => {
		a((r) => {
			let i = { ...r };
			return t === n ? delete i[e] : i[e] = t, i;
		});
	}, u = [...e.events.map((e) => [e.label, W(e, t)]), [e.thresholdLabel, t["log.slowThreshold"] ?? e.slowThreshold]], d = u.map(([e, t]) => `${e}: ${t}`).join("\n");
	return /* @__PURE__ */ (0, B.jsxs)("section", {
		"aria-label": "Connection logging",
		className: "flex min-w-0 items-center gap-3 rounded-md border border-border py-1 pl-3 pr-1",
		children: [
			/* @__PURE__ */ (0, B.jsx)("h3", {
				className: "shrink-0 text-sm font-medium",
				children: "Logging"
			}),
			/* @__PURE__ */ (0, B.jsx)("dl", {
				className: "flex w-0 min-w-0 flex-1 gap-x-4 overflow-hidden whitespace-nowrap text-xs",
				title: d,
				children: u.map(([e, t]) => /* @__PURE__ */ (0, B.jsxs)("div", {
					className: "flex items-baseline gap-1.5",
					children: [/* @__PURE__ */ (0, B.jsx)("dt", {
						className: "text-muted-foreground",
						children: e
					}), /* @__PURE__ */ (0, B.jsx)("dd", {
						className: "font-mono",
						children: t
					})]
				}, e))
			}),
			!r && /* @__PURE__ */ (0, B.jsx)(v, {
				role: "dialog",
				label: "Edit logging",
				icon: ne,
				hideChevron: !0,
				variant: "ghost",
				align: "right",
				menuLabel: "Edit connection logging",
				menuClassName: "w-80 max-w-[calc(100vw-2rem)] p-3",
				onOpenChange: (e) => {
					e && a({ ...t });
				},
				children: (t) => /* @__PURE__ */ (0, B.jsxs)("div", {
					className: "space-y-3",
					children: [
						/* @__PURE__ */ (0, B.jsx)("h4", {
							className: "text-sm font-medium",
							children: "Edit logging levels"
						}),
						/* @__PURE__ */ (0, B.jsxs)("div", {
							className: "space-y-2",
							children: [e.events.map((e) => /* @__PURE__ */ (0, B.jsxs)("label", {
								className: "grid grid-cols-[minmax(0,1fr)_7rem] items-center gap-3 text-xs",
								children: [/* @__PURE__ */ (0, B.jsx)("span", { children: e.label }), /* @__PURE__ */ (0, B.jsx)(b, {
									"aria-label": `${e.label} level`,
									value: W(e, i),
									options: V.map((e) => ({
										value: e,
										label: e
									})),
									onChange: (t) => l(e.property, t.target.value, e.default)
								})]
							}, e.property)), /* @__PURE__ */ (0, B.jsxs)("label", {
								className: "grid grid-cols-[minmax(0,1fr)_7rem] items-center gap-3 text-xs",
								children: [/* @__PURE__ */ (0, B.jsx)("span", { children: e.thresholdLabel }), /* @__PURE__ */ (0, B.jsx)(o, {
									"aria-label": "Slow threshold",
									value: s,
									"aria-invalid": !c,
									onChange: (t) => l("log.slowThreshold", t, e.slowThreshold)
								})]
							})]
						}),
						!c && /* @__PURE__ */ (0, B.jsx)("p", {
							role: "alert",
							className: "text-xs text-destructive",
							children: "Use a positive duration such as 250ms or 2s."
						}),
						/* @__PURE__ */ (0, B.jsxs)("div", {
							className: "flex justify-end gap-2 border-t border-border pt-3",
							children: [/* @__PURE__ */ (0, B.jsx)(_, {
								type: "button",
								size: "sm",
								variant: "ghost",
								onClick: t,
								children: "Cancel"
							}), /* @__PURE__ */ (0, B.jsx)(_, {
								type: "button",
								size: "sm",
								disabled: !c,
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
function tt(e) {
	let t = e.schema["x-clicky-logging"];
	if (!U(t)) throw Error("connection logging schema is missing valid x-clicky-logging metadata");
	return t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionLoggingField.js
function nt({ field: e, ctx: t }) {
	if (!t.rootValue || !t.onRootChange) throw Error("connection logging requires root form value and onRootChange");
	let n = t.rootValue, r = t.onRootChange, i = h(n.properties) ? rt(n.properties) : {};
	return /* @__PURE__ */ (0, B.jsx)(et, {
		definition: tt(e),
		value: i,
		readOnly: e.readOnly ?? !1,
		onChange: (e) => r({
			...n,
			properties: e
		})
	});
}
function rt(e) {
	let t = {};
	for (let [n, r] of Object.entries(e)) typeof r == "string" && (t[n] = r);
	return t;
}
var it = {
	pre: [(e) => e.schema["x-clicky-component"] === "connection-logging-policy" ? (tt(e), {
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
			value: /* @__PURE__ */ (0, B.jsx)(nt, {
				field: e,
				ctx: n
			})
		};
	}]
}, at = Je();
function ot(...e) {
	return {
		pre: e.flatMap((e) => e?.pre ?? []),
		post: e.flatMap((e) => e?.post ?? [])
	};
}
function st(e = {}) {
	return {
		pre: [
			...at.pre,
			...e.pre ?? [],
			...it.pre
		],
		post: [...e.post ?? [], ...it.post]
	};
}
var ct = {
	path: "/connection",
	method: "post",
	operation: {
		operationId: "connection_create",
		summary: "Add Connection"
	}
};
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionHostPortField.js
function lt({ host: e, port: t, portSchema: n, onPortChange: r }) {
	return /* @__PURE__ */ (0, B.jsxs)("div", {
		className: "flex min-w-0 items-center gap-1.5",
		children: [
			/* @__PURE__ */ (0, B.jsx)("div", {
				className: "min-w-0 flex-1",
				children: e
			}),
			/* @__PURE__ */ (0, B.jsx)("span", {
				"aria-hidden": !0,
				className: "text-muted-foreground",
				children: ":"
			}),
			/* @__PURE__ */ (0, B.jsx)(o, {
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
function ut(e) {
	let t = e?.properties;
	return {
		...typeof t?.kubeconfig == "string" ? { kubeconfig: t.kubeconfig } : {},
		...typeof t?.kubecontext == "string" ? { kubecontext: t.kubecontext } : {}
	};
}
function dt(e, t) {
	let [n, r] = e.split("?", 2), i = new URLSearchParams(r);
	return t.kubeconfig && i.set("kubeconfig", t.kubeconfig), t.kubecontext && i.set("kubecontext", t.kubecontext), i.size ? `${n}?${i}` : e;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionNamespaceField.js
function ft({ field: e, selection: t, fetcher: n, namespacesUrl: r }) {
	let i = (0, z.useMemo)(() => () => n(dt(r, {
		kubeconfig: t.kubeconfig ?? "",
		kubecontext: t.kubecontext ?? ""
	})), [
		n,
		r,
		t.kubeconfig,
		t.kubecontext
	]);
	return /* @__PURE__ */ (0, B.jsx)(re, {
		value: typeof e.value == "string" ? e.value : "",
		onChange: e.onChange,
		loadNamespaces: i
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionKubernetesField.js
function pt({ field: e, context: t, base: n, fetcher: r }) {
	let i = ut(t?.rootValue), [a, s] = (0, z.useState)([]), [c, l] = (0, z.useState)(""), [d, f] = (0, z.useState)(!1), [p, m] = (0, z.useState)(!1), h = e.schema["x-clicky-component"] === "k8s-context-selector";
	(0, z.useEffect)(() => {
		if (!h) return;
		let e = !0;
		return f(!0), l(""), s([]), r(dt(`${n}/contexts`, { kubeconfig: i.kubeconfig ?? "" })).then((t) => {
			e && s(t.contexts);
		}).catch((t) => {
			e && l(t instanceof Error ? t.message : String(t));
		}).finally(() => {
			e && f(!1);
		}), () => {
			e = !1;
		};
	}, [
		n,
		r,
		h,
		i.kubeconfig
	]);
	let g = (0, z.useCallback)(async (e, t) => {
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
	return h ? /* @__PURE__ */ (0, B.jsxs)("div", {
		className: "space-y-2",
		title: e.description,
		children: [
			/* @__PURE__ */ (0, B.jsx)(C, {
				ariaLabel: "Kubecontext",
				label: /* @__PURE__ */ (0, B.jsx)($e, {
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
				loading: d,
				allowCustomValue: !0
			}),
			c && /* @__PURE__ */ (0, B.jsxs)("details", {
				className: "text-sm text-destructive break-all",
				children: [/* @__PURE__ */ (0, B.jsx)("summary", {
					role: "alert",
					children: "Could not load contexts. Check the kubeconfig file path or browse for a file."
				}), /* @__PURE__ */ (0, B.jsx)("p", {
					className: "mt-2 text-xs",
					children: c
				})]
			}),
			!d && !c && _ && !a.includes(_) && /* @__PURE__ */ (0, B.jsxs)("p", {
				role: "alert",
				className: "text-sm text-destructive",
				children: [
					"Context “",
					_,
					"” is not in this kubeconfig. Choose a context or check the file."
				]
			})
		]
	}) : /* @__PURE__ */ (0, B.jsxs)("div", {
		className: "flex min-w-0 items-center gap-2",
		children: [/* @__PURE__ */ (0, B.jsx)(o, {
			value: _,
			onChange: v,
			"aria-label": "Kubeconfig file",
			placeholder: "$KUBECONFIG",
			title: e.description,
			className: "min-w-0 flex-1",
			prefix: /* @__PURE__ */ (0, B.jsx)(Qe, {
				className: "size-4 text-muted-foreground",
				"aria-hidden": !0
			}),
			suffix: typeof window < "u" && Ze(window.location.hostname) && /* @__PURE__ */ (0, B.jsx)("button", {
				type: "button",
				"aria-label": "Browse kubeconfig files",
				title: "Browse kubeconfig files",
				className: "inline-flex size-6 items-center justify-center rounded text-muted-foreground hover:bg-accent hover:text-foreground",
				onClick: () => m(!0),
				children: /* @__PURE__ */ (0, B.jsx)(u, {
					className: "size-4",
					"aria-hidden": !0
				})
			})
		}), p && /* @__PURE__ */ (0, B.jsx)(Xe, {
			open: p,
			onClose: () => m(!1),
			initialPath: _,
			load: g,
			onSelect: v
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionSecretField.js
function mt({ field: e, createLoaders: t, selection: n, namespace: r, endpointExtraMode: i, ...a }) {
	let o = (0, z.useMemo)(() => t({
		kubeconfig: n.kubeconfig ?? "",
		kubecontext: n.kubecontext ?? ""
	}), [
		t,
		n.kubeconfig,
		n.kubecontext
	]);
	return /* @__PURE__ */ (0, B.jsx)(Ie, {
		field: e,
		namespace: r,
		allowWorkload: e.schema["x-clicky-component"] === "k8s-url-selector",
		loaders: o,
		...i ? { endpointExtraMode: i } : {},
		...a
	}, `${n.kubeconfig ?? ""}/${n.kubecontext ?? ""}`);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionSchemaFormExtensions.js
var ht = "k8s-namespace-selector", gt = "x-clicky-secret-sources", _t = "x-clicky-url-sources", Y = [
	"secret",
	"configmap",
	"helm",
	"serviceaccount",
	"onepassword",
	"value"
], vt = Y.filter((e) => e !== "serviceaccount"), yt = async (e) => {
	let t = await fetch(e, { headers: { Accept: "application/json" } });
	if (!t.ok) throw Error(`GET ${e} failed with ${t.status}: ${(await t.text()).trim()}`);
	return await t.json();
};
function bt(e, t, n) {
	let r = e[t];
	if (r === void 0) return [...n];
	if (!Array.isArray(r) || r.length === 0) throw Error(`connection schema ${t} must be a non-empty array of secret sources`);
	return r.map((e) => {
		if (!Y.includes(e)) throw Error(`connection schema ${t} lists unknown source ${JSON.stringify(e)}; expected one of ${Y.join(", ")}`);
		return e;
	});
}
function xt(e) {
	return {
		secretSources: bt(e, gt, Y),
		urlSources: bt(e, _t, vt)
	};
}
var X = (e) => e?.["x-clicky-hoist"] === !0, St = (e) => X(e.nested.host) && X(e.nested.port), Ct = (e) => St(e) ? Object.keys(e.root).find((t) => {
	let n = e.root[t];
	return n?.["x-clicky-component"] === "k8s-url-selector" && n.readOnly !== !0;
}) : void 0, wt = (e) => e.root.name !== void 0 && e.root.name.readOnly !== !0 && e.root.namespace?.["x-clicky-component"] === ht && e.root.namespace.readOnly !== !0, Tt = (e) => e.nested.kubeconfig !== void 0 && e.nested.kubecontext !== void 0;
function Et(e) {
	return e.rootValue && e.onRootChange ? {
		rootValue: e.rootValue,
		onRootChange: e.onRootChange
	} : void 0;
}
function Z(e) {
	return h(e.properties) ? e.properties : {};
}
function Q(e, t, n) {
	let r = { ...Z(e.rootValue) };
	n ? r[t] = n : delete r[t], e.onRootChange({
		...e.rootValue,
		properties: r
	});
}
function Dt(e, t, n) {
	return {
		key: t,
		kind: "string",
		label: n.title ?? t,
		...n.description ? { description: n.description } : {},
		required: !1,
		schema: n,
		value: Z(e.rootValue)[t],
		onChange: (n) => Q(e, t, typeof n == "string" ? n : "")
	};
}
function $(e) {
	return e ? `&namespace=${encodeURIComponent(e)}` : "";
}
function Ot({ apiBase: e, fetcher: t = yt }) {
	let n = `${A(e)}/connections`;
	return {
		loadResources: (e, r) => t(`${n}/secrets?kind=${e}${$(r)}`),
		loadKeyPreview: (e, r, i) => t(`${n}/secrets/preview?kind=${e}&name=${encodeURIComponent(r)}${$(i)}`),
		loadHelmValues: (e, r) => t(`${n}/secrets/helm-values?name=${encodeURIComponent(e)}${$(r)}`),
		loadServiceAccounts: (e) => t(`${n}/secrets?kind=serviceaccount${$(e)}`),
		loadOnePasswordVaults: () => t(`${n}/secrets/onepassword/vaults`),
		loadOnePasswordItems: (e) => t(`${n}/secrets/onepassword/items?vault=${encodeURIComponent(e)}`),
		loadOnePasswordFields: (e, r) => t(`${n}/secrets/onepassword/fields?vault=${encodeURIComponent(e)}&item=${encodeURIComponent(r)}`),
		loadWorkloads: (e, r) => t(`${n}/workloads?namespace=${encodeURIComponent(e)}&kinds=${r.join(",")}`)
	};
}
function kt({ apiBase: e, schema: t, fetcher: n = yt, kubernetes: r = "form" }) {
	let i = xt(t), a = `${A(e)}/connections/namespaces`, c = (t) => Ot({
		apiBase: e,
		fetcher: (e) => n(dt(e, t))
	}), l = s(t), u = (e) => {
		let t = I(l, e).properties;
		return {
			root: t,
			nested: t.properties?.properties ?? {}
		};
	}, d = `${A(e)}/connections`, p = (e, t) => (0, z.createElement)(pt, {
		field: e,
		context: t,
		base: d,
		fetcher: n
	}), m = (e, t) => {
		let n = Et(t);
		if (!n || e.readOnly) return e;
		let r = u(n.rootValue);
		if (X(e.schema) && St(r)) {
			if (e.key === "port" || e.key === "host" && Ct(r)) return null;
			if (e.key === "host") return {
				...e,
				label: `${e.label}:${r.nested.port?.title ?? "Port"}`
			};
		}
		if (e.schema["x-clicky-component"] === "k8s-url-selector") return {
			...e,
			colSpan: "full"
		};
		if (wt(r)) {
			if (e.key === "namespace") return null;
			if (e.key === "name") return {
				...e,
				colSpan: "full"
			};
		}
		return e;
	}, h = (e, t) => (0, z.createElement)(ft, {
		field: e,
		selection: ut(t),
		fetcher: n,
		namespacesUrl: a
	}), g = (e) => (0, z.createElement)("span", { className: "text-sm font-medium" }, e), _ = (e, t) => {
		let { kubeconfig: n, kubecontext: r } = t.nested;
		if (!n || !r) throw Error("connection kubernetes row needs kubeconfig and kubecontext");
		return (0, z.createElement)("div", {
			className: "grid grid-cols-1 gap-x-2 gap-y-1.5 sm:grid-cols-2",
			role: "group",
			"aria-label": "Kubernetes"
		}, g(n.title ?? "Kubeconfig"), g(r.title ?? "Kubecontext"), p(Dt(e, "kubeconfig", n), e), p(Dt(e, "kubecontext", r), e));
	}, v = (e, t) => {
		let { host: n, port: r } = t.nested;
		if (!n || !r) throw Error("connection Host:Port mode needs host and port");
		let i = Z(e.rootValue), a = (e) => typeof i[e] == "string" ? i[e] : "", s = n.title ?? "Host";
		return {
			id: "host-port",
			label: s,
			icon: F,
			active: a("host") !== "" || a("port") !== "",
			content: (0, z.createElement)("div", { className: "space-y-1" }, (0, z.createElement)(lt, {
				host: (0, z.createElement)(o, {
					"aria-label": s,
					placeholder: s,
					...n.description ? { title: n.description } : {},
					value: a("host"),
					onChange: (t) => Q(e, "host", t)
				}),
				port: a("port"),
				portSchema: r,
				onPortChange: (t) => Q(e, "port", t)
			}), n.description ? (0, z.createElement)("p", { className: "text-xs text-muted-foreground" }, n.description) : null)
		};
	}, y = (e, t, n) => {
		let a = n ? Et(n) : void 0, o = a ? u(a.rootValue) : void 0;
		if (a && o && !e.readOnly && r === "form" && e.key === "name" && n?.instancePath === "/name" && Tt(o)) {
			let r = y(e, t, {
				...n,
				instancePath: ""
			});
			return {
				label: (0, z.createElement)("div", { className: "flex flex-col gap-2" }, _(a, o), r.label),
				value: r.value
			};
		}
		if (a && o && e.key === "name" && wt(o)) {
			let e = o.root.namespace, n = {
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
				label: (0, z.createElement)("div", { className: "grid grid-cols-2 gap-2" }, t.label, g(n.label)),
				value: (0, z.createElement)("div", { className: "grid grid-cols-2 gap-2" }, t.value, h(n, a.rootValue))
			};
		}
		if (a && o && !e.readOnly && e.key === "host" && X(e.schema) && St(o)) {
			let e = Z(a.rootValue).port;
			return {
				...t,
				value: (0, z.createElement)(lt, {
					host: t.value,
					port: typeof e == "string" ? e : "",
					portSchema: o.nested.port ?? {},
					onPortChange: (e) => Q(a, "port", e)
				})
			};
		}
		if (e.key === "properties" && e.schema.properties?.kubeconfig && e.schema.properties?.kubecontext) {
			let { kubeconfig: t, kubecontext: i, ...s } = e.schema.properties, c = !e.readOnly && a && o && Tt(o), l = Object.fromEntries(Object.entries(s).filter(([, e]) => e["x-clicky-hoist"] !== !0)), u = (t, r) => (0, z.createElement)("section", {
				className: "space-y-2",
				"aria-label": t
			}, (0, z.createElement)("h3", { className: "text-sm font-medium border-b pb-2" }, t), (0, z.createElement)(f, {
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
				value: (0, z.createElement)("div", { className: "space-y-4" }, r === "external" || c ? null : u("Kubernetes resolution", {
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
		let s = ut(n?.rootValue), l = e.schema["x-clicky-component"];
		if (!e.readOnly && (l === "k8s-context-selector" || l === "k8s-kubeconfig-selector")) return {
			...t,
			value: p(e, n ?? {})
		};
		if (!e.readOnly && (l === "k8s-secret-selector" || l === "k8s-url-selector")) {
			let r = a && o && e.key === Ct(o) ? v(a, o) : void 0;
			return {
				...t,
				value: (0, z.createElement)(mt, {
					field: e,
					createLoaders: c,
					selection: s,
					namespace: typeof n?.rootValue?.namespace == "string" ? n.rootValue.namespace : "",
					endpointExtraMode: r,
					...i
				})
			};
		}
		return e.readOnly || e.schema["x-clicky-component"] !== ht ? t : {
			label: t.label,
			value: h(e, n?.rootValue ?? {})
		};
	};
	return {
		pre: [m],
		post: [y]
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionFormSupport.js
var At = n(), jt = "rounded-md border border-destructive/40 bg-destructive/5 p-3 text-sm text-destructive";
function Mt(e) {
	return e instanceof Error ? e.message : String(e);
}
function Nt(e) {
	return (0, At.useQuery)({
		queryKey: ["entity-schema", ct.path],
		queryFn: async () => await e.getSchema(ct.path) ?? null,
		staleTime: 3e5,
		retry: 0
	});
}
function Pt({ apiBase: e, schema: t, host: n, fetcher: r, kubernetes: i }) {
	let a = (0, z.useMemo)(() => {
		if (!t) return {};
		try {
			return { extensions: kt({
				apiBase: e,
				schema: t,
				...r ? { fetcher: r } : {},
				...i ? { kubernetes: i } : {}
			}) };
		} catch (e) {
			return { error: Mt(e) };
		}
	}, [
		e,
		t,
		r,
		i
	]);
	return {
		extensions: (0, z.useMemo)(() => st(ot(a.extensions, n)), [a.extensions, n]),
		...a.error ? { error: a.error } : {}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionFormDialog.js
function Ft({ apiBase: e, client: t, action: n, lockedValues: r, initialValue: i, title: a, submitLabel: o, extensions: s, footerActions: c, notice: l, hiddenKeys: u, submitBlocker: d, onClose: f, onSaved: p }) {
	return /* @__PURE__ */ (0, B.jsx)(R, {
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
		renderLayout: (e) => /* @__PURE__ */ (0, B.jsx)(D, {
			open: !0,
			onClose: f,
			confirmClose: e.dirty === !0,
			title: typeof a == "function" ? a(e) : a,
			size: "2xl",
			footer: e.footer,
			children: /* @__PURE__ */ (0, B.jsxs)("div", {
				className: "space-y-4",
				children: [e.body, l]
			})
		}),
		fallback: /* @__PURE__ */ (0, B.jsx)("div", {
			className: jt,
			children: `GET ${e}/connection served no connection JSON Schema (Accept: application/schema+json).`
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionActionTypes.js
async function It({ apiBase: e, action: t, value: n }) {
	let r = await fetch(`${A(e)}/connection/${t}`, {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify(n)
	});
	if (!r.ok) throw Error(await r.text() || `${r.status} ${r.statusText}`);
	return r.json();
}
function Lt(e) {
	return e < 1 ? "<1 ms" : e < 1e3 ? `${Math.round(e)} ms` : `${(e / 1e3).toFixed(+(e < 1e4))} s`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionErrorView.js
function Rt({ message: e }) {
	return /* @__PURE__ */ (0, B.jsx)("div", {
		className: "whitespace-pre-wrap break-words text-destructive",
		children: e
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionResolveView.js
function zt({ resolved: e }) {
	let t = [], n = (e, n) => {
		n && t.push([e, n]);
	};
	n("URL", e.url), n("Username", e.username), n("Password", e.password), n("Certificate", e.certificate);
	for (let [t, r] of Object.entries(e.properties ?? {})) n(t, r);
	return t.length === 0 ? /* @__PURE__ */ (0, B.jsx)("div", {
		className: "text-muted-foreground",
		children: "Nothing to resolve."
	}) : /* @__PURE__ */ (0, B.jsxs)("div", {
		className: "space-y-2",
		children: [/* @__PURE__ */ (0, B.jsx)("div", {
			className: "font-medium",
			children: "Resolved values"
		}), /* @__PURE__ */ (0, B.jsx)("dl", {
			className: "space-y-1",
			children: t.map(([e, t]) => /* @__PURE__ */ (0, B.jsxs)("div", {
				className: "grid grid-cols-[7rem_1fr] gap-2",
				children: [/* @__PURE__ */ (0, B.jsx)("dt", {
					className: "text-muted-foreground",
					children: e
				}), /* @__PURE__ */ (0, B.jsx)("dd", {
					className: "break-all font-mono text-xs",
					children: t
				})]
			}, e))
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionTestView.js
function Bt({ result: e }) {
	return /* @__PURE__ */ (0, B.jsxs)("div", {
		className: "space-y-1",
		children: [
			/* @__PURE__ */ (0, B.jsx)("div", {
				className: "font-medium",
				children: "Connection test"
			}),
			/* @__PURE__ */ (0, B.jsx)("div", {
				className: "whitespace-pre-wrap break-words text-muted-foreground",
				children: e.message
			}),
			e.url && /* @__PURE__ */ (0, B.jsx)("div", {
				className: "break-all font-mono text-xs text-muted-foreground",
				children: e.url
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionActionStatus.js
function Vt({ outcome: e }) {
	let t = "error" in e || e.action === "test" && !e.result.ok, n = t ? "Failed" : e.action === "test" ? "Reachable" : "Resolved", r = "error" in e ? /* @__PURE__ */ (0, B.jsx)(Rt, { message: e.error }) : e.action === "test" ? /* @__PURE__ */ (0, B.jsx)(Bt, { result: e.result }) : /* @__PURE__ */ (0, B.jsx)(zt, { resolved: e.resolved }), i = /* @__PURE__ */ (0, B.jsxs)("button", {
		type: "button",
		className: t ? "inline-flex items-center gap-1.5 text-sm font-medium text-destructive" : "inline-flex items-center gap-1.5 text-sm font-medium text-emerald-600",
		"aria-label": `${n} in ${Lt(e.elapsedMs)}; show details`,
		children: [
			t ? /* @__PURE__ */ (0, B.jsx)(d, {
				size: 16,
				className: "text-destructive"
			}) : /* @__PURE__ */ (0, B.jsx)(E, {
				size: 16,
				className: "text-emerald-600"
			}),
			/* @__PURE__ */ (0, B.jsx)("span", { children: n }),
			/* @__PURE__ */ (0, B.jsxs)("span", {
				className: "font-normal text-muted-foreground",
				children: ["· ", Lt(e.elapsedMs)]
			})
		]
	});
	return /* @__PURE__ */ (0, B.jsx)(S, {
		trigger: i,
		placement: "top",
		delay: 120,
		cardClassName: "w-96 whitespace-normal p-3 text-sm",
		children: r
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionTestButton.js
function Ht({ apiBase: e, value: t, canSubmit: n }) {
	let [r, i] = (0, z.useState)(null), [a, o] = (0, z.useState)(null), s = a && a.forValue === t ? a.outcome : null, c = async (n) => {
		let r = t;
		i(n), o(null);
		let a = performance.now();
		try {
			let i = await It({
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
	return /* @__PURE__ */ (0, B.jsxs)("div", {
		className: "flex items-center gap-3",
		"aria-live": "polite",
		children: [s && /* @__PURE__ */ (0, B.jsx)(Vt, { outcome: s }), /* @__PURE__ */ (0, B.jsx)(M, {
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
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/CreateConnectionDialog.js
function Ut({ apiBase: e, type: t, initialValue: n, existing: r, fetcher: i = yt, onClose: o, onCreated: s }) {
	let c = (0, z.useMemo)(() => j({ baseUrl: e }), [e]), u = Nt(c), { extensions: d, error: f } = Pt({
		apiBase: e,
		schema: u.data,
		fetcher: i
	}), g = (0, z.useMemo)(() => u.data ? m(u.data) : void 0, [u.data]), _ = (0, z.useMemo)(() => ({
		...t ? { type: t } : {},
		...n
	}), [t, n]), v = (0, z.useMemo)(() => new Set(r), [r]), y = (0, z.useCallback)((e) => {
		let t = typeof e.name == "string" ? e.name.trim() : "", n = typeof e.namespace == "string" ? e.namespace : "";
		if (t && v.has(l({
			name: t,
			namespace: n
		}))) return `A connection named “${t}” already exists in ${n || "the default namespace"}.`;
	}, [v]), b = (0, z.useCallback)((t) => {
		let n = t.parsed;
		if (!h(n) || typeof n.name != "string" || n.name === "") throw Error(`POST ${e}/connection did not return the created connection (expected an object with a name)`);
		s(l({
			name: n.name,
			...typeof n.namespace == "string" ? { namespace: n.namespace } : {}
		}));
	}, [e, s]);
	return f ? /* @__PURE__ */ (0, B.jsx)(D, {
		open: !0,
		onClose: o,
		title: "New connection",
		size: "2xl",
		children: /* @__PURE__ */ (0, B.jsx)("div", {
			className: jt,
			children: f
		})
	}) : /* @__PURE__ */ (0, B.jsx)(Ft, {
		apiBase: e,
		client: c,
		action: ct,
		initialValue: _,
		submitLabel: "Create and select",
		extensions: d,
		...t ? { hiddenKeys: ["type"] } : {},
		submitBlocker: y,
		footerActions: ({ value: t, canSubmit: n }) => /* @__PURE__ */ (0, B.jsx)(Ht, {
			apiBase: e,
			value: t,
			canSubmit: n
		}),
		title: ({ value: e }) => {
			let t = typeof e?.type == "string" && e.type ? e.type : void 0;
			return /* @__PURE__ */ (0, B.jsxs)("span", {
				className: "flex items-center gap-2",
				children: [t && /* @__PURE__ */ (0, B.jsx)(a, {
					name: g?.icons[t] ?? t,
					className: "text-base"
				}), t ? `New ${p(t, g?.labels)} connection` : "New connection"]
			});
		},
		onClose: o,
		onSaved: b
	});
}
export { Ut as CreateConnectionDialog };
