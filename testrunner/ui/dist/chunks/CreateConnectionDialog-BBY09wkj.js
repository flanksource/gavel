import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { n as t, t as n } from "./jsx-runtime-x7lXiKn0.js";
import { A as r, D as i, E as a, H as o, K as s, O as c, R as l, T as u, U as d, _ as f, b as p, d as m, j as h, k as g, m as _, n as v, w as y, x as b, y as x, z as S } from "./TabButton-CgBdXdFR.js";
import { t as C } from "./Icon-1TqAK9JI.js";
import { _t as w, b as T, c as E, ct as D, ft as O, ht as k, j as A, l as j, m as M, o as N, s as P, t as F, y as I } from "./JsonSchemaForm-DGzvjgWs.js";
import { A as L, _ as R, c as z, d as B, i as V, l as H, n as ee, o as U, r as W, s as G, t as K, u as te, v as ne, y as q, z as re } from "./WorkloadPicker-DpURbLOB.js";
import { a as ie, i as ae, o as oe } from "./Markdown-DAMG-1X4.js";
import { r as se } from "./Properties-CQ8qhim8.js";
import { t as ce } from "./SplitButton-CN9HMxGY.js";
import { a as le, c as ue, i as de, l as fe, o as pe, r as me, s as he, t as ge } from "./SchemaActionForm-GwOjEA41.js";
import { t as _e } from "./UiWarningTriangle-BAtZESM7.js";
import { t as ve } from "./UiInfo-36EsBCZP.js";
import { c as ye } from "./CodeDiff-DOcAen9V.js";
import { a as J, t as Y } from "./button-C_EhpA5z.js";
import { u as be } from "./field-clear-button-DeFpQF0z.js";
import { a as xe, l as Se, n as Ce, o as we } from "./floating-ui.react-dom-D-Vx7E7T.js";
import { k as Te } from "./clearable-field-group-Chp5pfIr.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/UnitStepControls.js
var X = /* @__PURE__ */ e(t(), 1), Z = n();
function Ee({ label: e, suffix: t, decrease: n, increase: r, schemaReadOnly: i, onChange: a }) {
	let o = (0, X.useRef)(null), [s, c] = (0, X.useState)(i);
	return (0, X.useLayoutEffect)(() => {
		let e = o.current?.closest("[data-jsf-control]")?.querySelector("input[data-jsf-input]");
		c(i || e?.disabled === !0);
	}), s ? /* @__PURE__ */ (0, Z.jsx)("span", {
		ref: o,
		children: t
	}) : /* @__PURE__ */ (0, Z.jsxs)("span", {
		ref: o,
		className: "flex items-center gap-1",
		children: [
			t,
			/* @__PURE__ */ (0, Z.jsx)(se, {
				icon: re,
				label: `Decrease ${e}`,
				className: "size-7",
				iconClassName: "text-base",
				disabled: n === null,
				onMouseDown: (e) => e.preventDefault(),
				...n === null ? {} : { onClick: () => a(n) }
			}),
			/* @__PURE__ */ (0, Z.jsx)(se, {
				icon: d,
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
var De = [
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
], Oe = [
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
], ke = (e) => e === "bytes" ? Oe : De;
function Ae(e) {
	return typeof e == "number" ? Number.isSafeInteger(e) && e > 0 ? String(e) : null : typeof e != "string" || !/^[1-9][0-9]*$/.test(e) ? null : e;
}
function je(e, t) {
	let n = e / t, r = e % t;
	if (r === 0n) return String(n);
	let i = "";
	for (; r !== 0n && i.length < 3;) r *= 10n, i += String(r / t), r %= t;
	return r === 0n ? `${n}.${i}` : null;
}
function Me(e, t) {
	let n = Ae(e);
	if (n === null) return e;
	let r = BigInt(n);
	for (let e of ke(t).toReversed()) {
		if (r < e.multiplier) continue;
		let t = je(r, e.multiplier);
		if (t !== null) return `${t}${e.label}`;
	}
	return n;
}
function Ne(e, t) {
	if (e === "count") return De.find((e) => e.label.toLowerCase() === t.toLowerCase());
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
	return Oe.find((e) => e.label.toLowerCase() === n.toLowerCase());
}
function Pe(e, t) {
	let n = e.trim().replaceAll(",", "").replaceAll("_", "").match(/^(\d+(?:\.\d+)?|\.\d+)\s*([a-zA-Z]*)$/);
	if (!n) return null;
	let r = n[1], i = Ne(t, n[2] ?? "");
	if (!r || !i) return null;
	let [a, o = ""] = r.split("."), s = 10n ** BigInt(o.length), c = BigInt(`${a || "0"}${o}`) * i.multiplier;
	if (c % s !== 0n) return null;
	let l = c / s;
	return l > 0n ? String(l) : null;
}
function Fe(e) {
	let t = e.schema["x-clicky-unit"];
	return t === "count" || t === "bytes" ? t : null;
}
function Ie(e, t) {
	let n = Ae(e);
	if (n === null) return null;
	let r = BigInt(n), i = t === "increase" ? r * 2n : r / 2n;
	return i > 0n ? String(i) : null;
}
function Le() {
	return { pre: [(e) => {
		let t = Fe(e);
		return t ? {
			...e,
			value: Me(e.value, t),
			suffix: /* @__PURE__ */ (0, Z.jsx)(Ee, {
				label: e.label,
				suffix: e.suffix,
				decrease: Ie(e.value, "decrease"),
				increase: Ie(e.value, "increase"),
				schemaReadOnly: e.readOnly === !0,
				onChange: e.onChange
			}),
			inputClassName: J(e.inputClassName, e.suffix ? "pr-28" : "pr-20"),
			onChange: (n) => {
				let r = typeof n == "string" ? n : String(n ?? "");
				e.onChange(Pe(r, t) ?? r);
			}
		} : e;
	}] };
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/ConnectionLoggingPolicy.model.js
var Re = [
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
new Map(Re.map((e, t) => [e, t]));
var ze = /^([0-9]+(?:\.[0-9]+)?)(ms|s|m|h)$/;
function Be(e) {
	if (!e || typeof e != "object") return !1;
	let t = e;
	return (t.family === "generic" || t.family === "sql" || t.family === "http") && typeof t.slowThreshold == "string" && ze.test(t.slowThreshold.trim()) && typeof t.thresholdLabel == "string" && Array.isArray(t.events) && t.events.every((e) => e && typeof e.event == "string" && typeof e.property == "string" && typeof e.label == "string" && typeof e.description == "string" && typeof e.default == "string" && Array.isArray(e.captures) && e.captures.every((e) => typeof e == "string") && !!e.example && typeof e.example == "object" && !Array.isArray(e.example) && typeof e.prettyExample == "string" && Re.includes(e.default));
}
function Ve(e, t) {
	let n = t[e.property];
	return Re.includes(n) ? n : e.default;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionLoggingSummary.js
function He({ definition: e, value: t = {}, onChange: n, readOnly: r = !1 }) {
	let [i, a] = (0, X.useState)(t), o = i["log.slowThreshold"] ?? e.slowThreshold, s = /^([0-9]+(?:\.[0-9]+)?)(ms|s|m|h)$/.test(o) && Number.parseFloat(o) > 0, c = (e, t, n) => {
		a((r) => {
			let i = { ...r };
			return t === n ? delete i[e] : i[e] = t, i;
		});
	}, l = [...e.events.map((e) => [e.label, Ve(e, t)]), [e.thresholdLabel, t["log.slowThreshold"] ?? e.slowThreshold]], u = l.map(([e, t]) => `${e}: ${t}`).join("\n");
	return /* @__PURE__ */ (0, Z.jsxs)("section", {
		"aria-label": "Connection logging",
		className: "flex min-w-0 items-center gap-3 rounded-md border border-border py-1 pl-3 pr-1",
		children: [
			/* @__PURE__ */ (0, Z.jsx)("h3", {
				className: "shrink-0 text-sm font-medium",
				children: "Logging"
			}),
			/* @__PURE__ */ (0, Z.jsx)("dl", {
				className: "flex w-0 min-w-0 flex-1 gap-x-4 overflow-hidden whitespace-nowrap text-xs",
				title: u,
				children: l.map(([e, t]) => /* @__PURE__ */ (0, Z.jsxs)("div", {
					className: "flex items-baseline gap-1.5",
					children: [/* @__PURE__ */ (0, Z.jsx)("dt", {
						className: "text-muted-foreground",
						children: e
					}), /* @__PURE__ */ (0, Z.jsx)("dd", {
						className: "font-mono",
						children: t
					})]
				}, e))
			}),
			!r && /* @__PURE__ */ (0, Z.jsx)(m, {
				role: "dialog",
				label: "Edit logging",
				icon: k,
				hideChevron: !0,
				variant: "ghost",
				align: "right",
				menuLabel: "Edit connection logging",
				menuClassName: "w-80 max-w-[calc(100vw-2rem)] p-3",
				onOpenChange: (e) => {
					e && a({ ...t });
				},
				children: (t) => /* @__PURE__ */ (0, Z.jsxs)("div", {
					className: "space-y-3",
					children: [
						/* @__PURE__ */ (0, Z.jsx)("h4", {
							className: "text-sm font-medium",
							children: "Edit logging levels"
						}),
						/* @__PURE__ */ (0, Z.jsxs)("div", {
							className: "space-y-2",
							children: [e.events.map((e) => /* @__PURE__ */ (0, Z.jsxs)("label", {
								className: "grid grid-cols-[minmax(0,1fr)_7rem] items-center gap-3 text-xs",
								children: [/* @__PURE__ */ (0, Z.jsx)("span", { children: e.label }), /* @__PURE__ */ (0, Z.jsx)(B, {
									"aria-label": `${e.label} level`,
									value: Ve(e, i),
									options: Re.map((e) => ({
										value: e,
										label: e
									})),
									onChange: (t) => c(e.property, t.target.value, e.default)
								})]
							}, e.property)), /* @__PURE__ */ (0, Z.jsxs)("label", {
								className: "grid grid-cols-[minmax(0,1fr)_7rem] items-center gap-3 text-xs",
								children: [/* @__PURE__ */ (0, Z.jsx)("span", { children: e.thresholdLabel }), /* @__PURE__ */ (0, Z.jsx)(j, {
									"aria-label": "Slow threshold",
									value: o,
									"aria-invalid": !s,
									onChange: (t) => c("log.slowThreshold", t, e.slowThreshold)
								})]
							})]
						}),
						!s && /* @__PURE__ */ (0, Z.jsx)("p", {
							role: "alert",
							className: "text-xs text-destructive",
							children: "Use a positive duration such as 250ms or 2s."
						}),
						/* @__PURE__ */ (0, Z.jsxs)("div", {
							className: "flex justify-end gap-2 border-t border-border pt-3",
							children: [/* @__PURE__ */ (0, Z.jsx)(Y, {
								type: "button",
								size: "sm",
								variant: "ghost",
								onClick: t,
								children: "Cancel"
							}), /* @__PURE__ */ (0, Z.jsx)(Y, {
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
function Ue(e) {
	let t = e.schema["x-clicky-logging"];
	if (!Be(t)) throw Error("connection logging schema is missing valid x-clicky-logging metadata");
	return t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionLoggingField.js
function We({ field: e, ctx: t }) {
	if (!t.rootValue || !t.onRootChange) throw Error("connection logging requires root form value and onRootChange");
	let n = t.rootValue, r = t.onRootChange, i = be(n.properties) ? Ge(n.properties) : {};
	return /* @__PURE__ */ (0, Z.jsx)(He, {
		definition: Ue(e),
		value: i,
		readOnly: e.readOnly ?? !1,
		onChange: (e) => r({
			...n,
			properties: e
		})
	});
}
function Ge(e) {
	let t = {};
	for (let [n, r] of Object.entries(e)) typeof r == "string" && (t[n] = r);
	return t;
}
var Ke = {
	pre: [(e) => e.schema["x-clicky-component"] === "connection-logging-policy" ? (Ue(e), {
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
			value: /* @__PURE__ */ (0, Z.jsx)(We, {
				field: e,
				ctx: n
			})
		};
	}]
}, qe = Le();
function Je(...e) {
	return {
		pre: e.flatMap((e) => e?.pre ?? []),
		post: e.flatMap((e) => e?.post ?? [])
	};
}
function Ye(e = {}) {
	return {
		pre: [
			...qe.pre,
			...e.pre ?? [],
			...Ke.pre
		],
		post: [...e.post ?? [], ...Ke.post]
	};
}
var Xe = {
	path: "/connection",
	method: "post",
	operation: {
		operationId: "connection_create",
		summary: "Add Connection"
	}
};
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionHostPortField.js
function Ze({ host: e, port: t, portSchema: n, onPortChange: r }) {
	return /* @__PURE__ */ (0, Z.jsxs)("div", {
		className: "flex min-w-0 items-center gap-1.5",
		children: [
			/* @__PURE__ */ (0, Z.jsx)("div", {
				className: "min-w-0 flex-1",
				children: e
			}),
			/* @__PURE__ */ (0, Z.jsx)("span", {
				"aria-hidden": !0,
				className: "text-muted-foreground",
				children: ":"
			}),
			/* @__PURE__ */ (0, Z.jsx)(j, {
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
function Qe(e) {
	let t = e?.properties;
	return {
		...typeof t?.kubeconfig == "string" ? { kubeconfig: t.kubeconfig } : {},
		...typeof t?.kubecontext == "string" ? { kubecontext: t.kubecontext } : {}
	};
}
function $e(e, t) {
	let [n, r] = e.split("?", 2), i = new URLSearchParams(r);
	return t.kubeconfig && i.set("kubeconfig", t.kubeconfig), t.kubecontext && i.set("kubecontext", t.kubecontext), i.size ? `${n}?${i}` : e;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionNamespaceField.js
function et({ field: e, selection: t, fetcher: n, namespacesUrl: r }) {
	let i = (0, X.useMemo)(() => () => n($e(r, {
		kubeconfig: t.kubeconfig ?? "",
		kubecontext: t.kubecontext ?? ""
	})), [
		n,
		r,
		t.kubeconfig,
		t.kubecontext
	]);
	return /* @__PURE__ */ (0, Z.jsx)(te, {
		value: typeof e.value == "string" ? e.value : "",
		onChange: e.onChange,
		loadNamespaces: i
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/LocalPathTree.js
function tt({ entries: e, load: t, selected: n, onSelect: r, onRetry: i }) {
	let [a, o] = (0, X.useState)({}), [s, c] = (0, X.useState)(""), l = (0, X.useRef)(/* @__PURE__ */ new Set());
	(0, X.useEffect)(() => () => {
		for (let e of l.current) e.abort();
	}, []);
	let u = (e) => {
		!e.directory && !e.problem && r(e.path);
	};
	return /* @__PURE__ */ (0, Z.jsx)(ne, {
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
		renderRow: ({ node: e, loading: t, error: n }) => /* @__PURE__ */ (0, Z.jsxs)("div", {
			className: "flex min-w-0 flex-1 flex-wrap items-center gap-2",
			children: [
				/* @__PURE__ */ (0, Z.jsxs)("button", {
					type: "button",
					className: "min-w-0 truncate text-left",
					disabled: !!e.problem,
					title: e.problem,
					onClick: e.directory ? void 0 : (t) => {
						t.stopPropagation(), u(e);
					},
					children: [e.name, e.directory ? "/" : ""]
				}),
				t && /* @__PURE__ */ (0, Z.jsx)("span", {
					role: "status",
					children: "Loading…"
				}),
				(n != null || e.problem) && /* @__PURE__ */ (0, Z.jsx)("span", {
					role: "alert",
					className: "text-destructive",
					children: n instanceof Error ? n.message : String(n ?? e.problem)
				}),
				n != null && /* @__PURE__ */ (0, Z.jsx)(Y, {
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
function nt({ open: e, onClose: t, onSelect: n, load: r, initialPath: i = "", accept: a = [] }) {
	let [o, s] = (0, X.useState)(i), [c, l] = (0, X.useState)(i), [u, d] = (0, X.useState)(), [f, p] = (0, X.useState)(""), [m, h] = (0, X.useState)(!1), [_, v] = (0, X.useState)(""), [y, b] = (0, X.useState)(!1), [x, S] = (0, X.useState)(!1), [C, w] = (0, X.useState)(0), T = a.map((e) => e.toLowerCase()).join("\0");
	(0, X.useEffect)(() => v(""), [
		y,
		x,
		T
	]);
	let E = async (e, t) => {
		let n = await r(e, t);
		return {
			...n,
			entries: n.entries.filter((e) => (y || !e.name.startsWith(".")) && (e.directory || x || a.length === 0 || a.some((t) => e.name.toLowerCase().endsWith(t.toLowerCase()))))
		};
	};
	(0, X.useEffect)(() => {
		e && (s(i), l(i), v(""));
	}, [e, i]), (0, X.useEffect)(() => {
		if (!e) return;
		let t = new AbortController();
		return h(!0), p(""), d(void 0), v(""), r(o, t.signal).then((e) => {
			t.signal.aborted || (d(e), l(e.path));
		}).catch((e) => {
			t.signal.aborted || p(e instanceof Error ? e.message : String(e));
		}).finally(() => {
			t.signal.aborted || h(!1);
		}), () => t.abort();
	}, [
		e,
		o,
		r,
		C
	]);
	let D = (e) => {
		s(e), w((e) => e + 1);
	};
	return /* @__PURE__ */ (0, Z.jsx)(g, {
		open: e,
		onClose: t,
		title: "Choose a local file",
		size: "lg",
		footer: /* @__PURE__ */ (0, Z.jsxs)(Z.Fragment, { children: [/* @__PURE__ */ (0, Z.jsx)(Y, {
			type: "button",
			variant: "outline",
			onClick: t,
			children: "Cancel"
		}), /* @__PURE__ */ (0, Z.jsx)(Y, {
			type: "button",
			disabled: !_ || m || !!f,
			onClick: () => {
				n(_), t();
			},
			children: "Select file"
		})] }),
		children: /* @__PURE__ */ (0, Z.jsxs)("div", {
			className: "space-y-3",
			children: [
				/* @__PURE__ */ (0, Z.jsxs)("div", {
					className: "flex gap-2",
					children: [/* @__PURE__ */ (0, Z.jsx)(j, {
						"aria-label": "Directory path",
						value: c,
						onChange: l,
						onKeyDown: (e) => {
							e.key === "Enter" && (e.preventDefault(), D(c));
						}
					}), /* @__PURE__ */ (0, Z.jsx)(Y, {
						type: "button",
						onClick: () => D(c),
						children: "Go"
					})]
				}),
				/* @__PURE__ */ (0, Z.jsxs)("nav", {
					"aria-label": "Directory breadcrumbs",
					className: "flex flex-wrap gap-1",
					children: [/* @__PURE__ */ (0, Z.jsx)(Y, {
						type: "button",
						variant: "ghost",
						onClick: () => D("/"),
						children: "/"
					}), u?.path.split("/").filter(Boolean).map((e, t, n) => /* @__PURE__ */ (0, Z.jsx)(Y, {
						type: "button",
						variant: "ghost",
						onClick: () => D("/" + n.slice(0, t + 1).join("/")),
						children: e
					}, n.slice(0, t + 1).join("/")))]
				}),
				/* @__PURE__ */ (0, Z.jsxs)("div", {
					className: "flex flex-wrap items-center gap-2",
					children: [
						/* @__PURE__ */ (0, Z.jsx)(Y, {
							type: "button",
							variant: "outline",
							disabled: !u || u.parent === u.path,
							onClick: () => u && D(u.parent),
							children: "Parent folder"
						}),
						/* @__PURE__ */ (0, Z.jsxs)("label", { children: [
							/* @__PURE__ */ (0, Z.jsx)("input", {
								type: "checkbox",
								checked: y,
								onChange: (e) => b(e.target.checked)
							}),
							" ",
							"Show hidden"
						] }),
						a.length > 0 && /* @__PURE__ */ (0, Z.jsxs)("label", { children: [
							/* @__PURE__ */ (0, Z.jsx)("input", {
								type: "checkbox",
								checked: x,
								onChange: (e) => S(e.target.checked)
							}),
							" ",
							"All files"
						] })
					]
				}),
				m && /* @__PURE__ */ (0, Z.jsx)("p", {
					role: "status",
					children: "Loading files…"
				}),
				f && /* @__PURE__ */ (0, Z.jsxs)("div", {
					role: "alert",
					children: [f, /* @__PURE__ */ (0, Z.jsx)(Y, {
						type: "button",
						onClick: () => w((e) => e + 1),
						children: "Retry"
					})]
				}),
				u && /* @__PURE__ */ (0, Z.jsx)(tt, {
					entries: u.entries.filter((e) => (y || !e.name.startsWith(".")) && (e.directory || x || a.length === 0 || a.some((t) => e.name.toLowerCase().endsWith(t.toLowerCase())))),
					load: E,
					selected: _,
					onSelect: v,
					onRetry: D
				}, JSON.stringify([
					u.path,
					C,
					y,
					x,
					T
				]))
			]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/local-path.js
function rt(e) {
	return [
		"localhost",
		"127.0.0.1",
		"[::1]",
		"::1"
	].includes(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionKubernetesField.js
function it({ field: e, context: t, base: n, fetcher: r }) {
	let i = Qe(t?.rootValue), [a, o] = (0, X.useState)([]), [s, c] = (0, X.useState)(""), [l, u] = (0, X.useState)(!1), [d, f] = (0, X.useState)(!1), p = e.schema["x-clicky-component"] === "k8s-context-selector";
	(0, X.useEffect)(() => {
		if (!p) return;
		let e = !0;
		return u(!0), c(""), o([]), r($e(`${n}/contexts`, { kubeconfig: i.kubeconfig ?? "" })).then((t) => {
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
	let m = (0, X.useCallback)(async (e, t) => {
		let r = await fetch(`${n}/files?path=${encodeURIComponent(e)}`, { signal: t });
		if (!r.ok) throw Error(await r.text());
		return r.json();
	}, [n]), h = typeof e.value == "string" ? e.value : "", g = (n) => {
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
	return p ? /* @__PURE__ */ (0, Z.jsxs)("div", {
		className: "space-y-2",
		title: e.description,
		children: [
			/* @__PURE__ */ (0, Z.jsx)(q, {
				ariaLabel: "Kubecontext",
				label: /* @__PURE__ */ (0, Z.jsx)(he, {
					className: "size-4 text-muted-foreground",
					"aria-hidden": !0
				}),
				value: h,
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
			s && /* @__PURE__ */ (0, Z.jsxs)("details", {
				className: "text-sm text-destructive break-all",
				children: [/* @__PURE__ */ (0, Z.jsx)("summary", {
					role: "alert",
					children: "Could not load contexts. Check the kubeconfig file path or browse for a file."
				}), /* @__PURE__ */ (0, Z.jsx)("p", {
					className: "mt-2 text-xs",
					children: s
				})]
			}),
			!l && !s && h && !a.includes(h) && /* @__PURE__ */ (0, Z.jsxs)("p", {
				role: "alert",
				className: "text-sm text-destructive",
				children: [
					"Context “",
					h,
					"” is not in this kubeconfig. Choose a context or check the file."
				]
			})
		]
	}) : /* @__PURE__ */ (0, Z.jsxs)("div", {
		className: "flex min-w-0 items-center gap-2",
		children: [/* @__PURE__ */ (0, Z.jsx)(j, {
			value: h,
			onChange: g,
			"aria-label": "Kubeconfig file",
			placeholder: "$KUBECONFIG",
			title: e.description,
			className: "min-w-0 flex-1",
			prefix: /* @__PURE__ */ (0, Z.jsx)(fe, {
				className: "size-4 text-muted-foreground",
				"aria-hidden": !0
			}),
			suffix: typeof window < "u" && rt(window.location.hostname) && /* @__PURE__ */ (0, Z.jsx)("button", {
				type: "button",
				"aria-label": "Browse kubeconfig files",
				title: "Browse kubeconfig files",
				className: "inline-flex size-6 items-center justify-center rounded text-muted-foreground hover:bg-accent hover:text-foreground",
				onClick: () => f(!0),
				children: /* @__PURE__ */ (0, Z.jsx)(ie, {
					className: "size-4",
					"aria-hidden": !0
				})
			})
		}), d && /* @__PURE__ */ (0, Z.jsx)(nt, {
			open: d,
			onClose: () => f(!1),
			initialPath: h,
			load: m,
			onSelect: g
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/endpoint-port.js
var at = [
	80,
	443,
	8080
];
function ot(e, t = at) {
	if (!e?.length) return;
	let n = new Set(e.map((e) => e.number)), r = t.find((e) => n.has(e));
	return String(r ?? e[0].number);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/Field.js
function st({ label: e, htmlFor: t, required: n, error: r, helper: i, className: a, labelClassName: o, onBlur: s, children: c }) {
	return /* @__PURE__ */ (0, Z.jsxs)("div", {
		className: J("flex w-full flex-col gap-1", a),
		onBlur: s,
		children: [
			/* @__PURE__ */ (0, Z.jsxs)("label", {
				htmlFor: t,
				className: J("flex min-w-0 items-center gap-1 text-sm font-medium", o),
				children: [/* @__PURE__ */ (0, Z.jsx)("span", {
					className: "min-w-0",
					children: e
				}), n && /* @__PURE__ */ (0, Z.jsx)("span", {
					className: "shrink-0 text-destructive",
					"aria-hidden": !0,
					children: "*"
				})]
			}),
			c,
			r ? /* @__PURE__ */ (0, Z.jsx)("p", {
				className: "text-xs text-destructive",
				children: r
			}) : i ? /* @__PURE__ */ (0, Z.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: i
			}) : null
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/icon-menu-picker.js
function ct({ value: e, onChange: t, options: n, ariaLabel: o, triggerTitle: d, footer: m, showLabel: g, className: v, triggerClassName: S, menuClassName: w }, T) {
	let [E, D] = (0, X.useState)(!1), O = h(), [k, A] = (0, X.useState)(null), j = (0, X.useRef)([]), M = (0, X.useRef)(n.map((e) => e.label));
	M.current = n.map((e) => e.label);
	let N = (0, X.useMemo)(() => n.findIndex((t) => t.value === e), [n, e]), { refs: P, floatingStyles: F, context: I } = b({
		open: E,
		onOpenChange: D,
		placement: "bottom-start",
		whileElementsMounted: Se,
		middleware: [
			xe(6),
			Ce({ padding: 8 }),
			we({ padding: 8 })
		]
	}), L = x(I), R = p(I, { escapeKey: !1 }), z = i(I, { role: "menu" }), B = u(I, {
		listRef: j,
		activeIndex: k,
		selectedIndex: N,
		onNavigate: A,
		loop: !0
	}), V = c(I, {
		listRef: M,
		activeIndex: k,
		onMatch: A
	}), { getReferenceProps: H, getFloatingProps: ee, getItemProps: U } = y([
		L,
		R,
		z,
		B,
		V
	]);
	r(E, () => {
		D(!1), P.domReference.current instanceof HTMLElement && P.domReference.current.focus();
	});
	let W = a([P.setReference, T]), G = (e) => {
		t(e), D(!1);
	}, K = n[N];
	if (!K) throw Error(`IconMenuPicker: value "${e}" not found in options for ${o}`);
	let te = d ?? `${o}: ${K.label}`;
	return /* @__PURE__ */ (0, Z.jsxs)("div", {
		ref: W,
		className: J("relative inline-flex", g && "w-full", v),
		children: [g ? /* @__PURE__ */ (0, Z.jsxs)(Y, {
			type: "button",
			variant: "ghost",
			size: "default",
			"aria-label": o,
			"aria-haspopup": "menu",
			"aria-expanded": E,
			title: te,
			className: J("w-full justify-start text-muted-foreground hover:text-foreground", S),
			...H(),
			children: [
				/* @__PURE__ */ (0, Z.jsx)(C, {
					icon: K.icon,
					className: "shrink-0 text-foreground"
				}),
				/* @__PURE__ */ (0, Z.jsx)("span", {
					className: "min-w-0 flex-1 truncate text-left capitalize",
					children: `${o}: ${K.label}`
				}),
				/* @__PURE__ */ (0, Z.jsx)(C, {
					icon: s,
					className: "shrink-0 text-muted-foreground"
				})
			]
		}) : /* @__PURE__ */ (0, Z.jsx)(se, {
			icon: K.icon,
			label: o,
			title: te,
			"aria-haspopup": "menu",
			"aria-expanded": E,
			className: S,
			...H()
		}), E && /* @__PURE__ */ (0, Z.jsx)(f, { children: /* @__PURE__ */ (0, Z.jsx)(_, {
			context: I,
			modal: !1,
			initialFocus: N,
			children: /* @__PURE__ */ (0, Z.jsxs)("div", {
				ref: P.setFloating,
				role: "menu",
				"aria-label": o,
				style: {
					...F,
					zIndex: O
				},
				className: J("min-w-[12rem] rounded-md border border-border bg-popover p-1 text-popover-foreground shadow-lg shadow-black/5", w),
				...ee(),
				children: [n.map((t, n) => {
					let r = t.value === e;
					return /* @__PURE__ */ (0, Z.jsxs)("button", {
						ref: (e) => {
							j.current[n] = e;
						},
						type: "button",
						role: "menuitemradio",
						"aria-checked": r,
						tabIndex: n === k ? 0 : -1,
						className: J("flex w-full items-center gap-2 rounded-sm px-2 py-1.5 text-left text-sm transition-colors", "hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:text-accent-foreground focus:outline-none", r && "text-foreground"),
						...U({
							onClick: () => G(t.value),
							onKeyDown: (e) => {
								(e.key === "Enter" || e.key === " ") && (e.preventDefault(), G(t.value));
							}
						}),
						children: [
							/* @__PURE__ */ (0, Z.jsx)(C, {
								icon: t.icon,
								className: "shrink-0 text-muted-foreground"
							}),
							/* @__PURE__ */ (0, Z.jsx)("span", {
								className: "min-w-0 flex-1 truncate capitalize",
								children: t.label
							}),
							r ? /* @__PURE__ */ (0, Z.jsx)(C, {
								icon: l,
								className: "shrink-0 text-foreground"
							}) : /* @__PURE__ */ (0, Z.jsx)("span", {
								className: "inline-block size-4 shrink-0",
								"aria-hidden": !0
							})
						]
					}, t.value);
				}), m ? /* @__PURE__ */ (0, Z.jsx)("div", {
					className: "mt-1 border-t border-border/60 px-2 py-1.5 text-[11px] text-muted-foreground",
					children: m
				}) : null]
			})
		}) })]
	});
}
var lt = (0, X.forwardRef)(ct), ut = /^[A-Za-z_$][A-Za-z0-9_$]*$/, dt = 1e3;
function ft(e) {
	return Array.isArray(e) ? "array" : typeof e == "object" && e ? "object" : "scalar";
}
function pt(e, t) {
	return typeof t == "number" ? `${e}[${t}]` : ut.test(t) ? `${e}.${t}` : `${e}[${JSON.stringify(t)}]`;
}
function mt(e) {
	if (Array.isArray(e)) return `[${e.length} item${e.length === 1 ? "" : "s"}]`;
	if (typeof e == "object" && e) {
		let t = Object.keys(e).length;
		return `{${t} ${t === 1 ? "property" : "properties"}}`;
	}
	return typeof e == "string" ? JSON.stringify(e.length > 80 ? `${e.slice(0, 77)}…` : e) : String(e);
}
function ht(e) {
	return Array.isArray(e) ? e.length : typeof e == "object" && e ? Object.keys(e).length : 0;
}
function gt(e, t, n, r = {}) {
	let { maxDepth: i = 12, maxObjectProperties: a = 100, arrayMode: o = "first" } = r, s = ft(e), c = {
		key: t,
		path: t,
		value: e,
		kind: s,
		summary: mt(e),
		childCount: ht(e)
	};
	return s === "scalar" || n >= i || (c.children = (Array.isArray(e) ? o === "all" ? e.map((e, t) => [t, e]) : e.length > 0 ? [[0, e[0]]] : [] : Object.entries(e).slice(0, a)).map(([e, i]) => gt(i, pt(t, e), n + 1, r))), c;
}
function _t(e, t = {}) {
	let { maxChildren: n = dt, parseEmbeddedJSON: r = !0, keyPrefix: i = "" } = t, a = /* @__PURE__ */ new Map(), o = /* @__PURE__ */ new Map();
	function s(e) {
		if (!r || typeof e.value != "string") return;
		if (o.has(e.key)) return o.get(e.key);
		let t = e.value.trim(), n;
		if (t.startsWith("{") || t.startsWith("[")) try {
			let e = JSON.parse(t);
			ft(e) !== "scalar" && (n = e);
		} catch {
			n = void 0;
		}
		return o.set(e.key, n), n;
	}
	function c(e) {
		let t = s(e), n = t === void 0 ? {
			value: e.value,
			path: e.path
		} : {
			value: t,
			path: "$"
		}, r = t === void 0 ? e.root : e.root ?? vt(e.path);
		r !== void 0 && (n.root = r);
		let i = t === void 0 ? e.origin : {
			path: e.path,
			kind: ft(t),
			...e.origin ? { outer: e.origin } : {}
		};
		return i !== void 0 && (n.origin = i), n;
	}
	function l(e, t, n, r, i) {
		let o = a.get(n);
		if (o) return o;
		let s = {
			key: n,
			path: t,
			value: e,
			kind: ft(e),
			summary: mt(e),
			childCount: ht(e)
		};
		return r !== void 0 && (s.root = r), i !== void 0 && (s.origin = i), a.set(n, s), s;
	}
	function u(e) {
		return Array.isArray(e) ? e.map((e, t) => [t, e]) : typeof e == "object" && e ? Object.entries(e) : [];
	}
	function d(e) {
		if (e.children) return e.children;
		let t = c(e), r = u(t.value), i = Math.min(r.length, n), a = r.slice(0, i).map(([n, r]) => {
			let i = pt(t.path, n);
			return l(r, i, `${e.key}>${i}`, t.root, t.origin);
		});
		return i < r.length && a.push({
			key: `${e.key}>…`,
			path: t.path,
			value: void 0,
			kind: "more",
			summary: `${r.length - i} more not shown — address them by index`,
			childCount: r.length - i
		}), e.children = a, a;
	}
	function f(e) {
		if (e.kind === "more") return !1;
		if (e.kind !== "scalar") return e.childCount > 0;
		let t = s(e);
		return t !== void 0 && ht(t) > 0;
	}
	let p = l(e, "$", `${i}$`, void 0, void 0);
	return {
		roots: e === void 0 ? [] : [p],
		getChildren: (e) => e.children,
		hasMoreChildren: (e) => e.children === void 0 && f(e),
		expandable: f,
		loadChildren: (e) => Promise.resolve(d(e)),
		materializePath: (e) => {
			let t = yt(e);
			if (!t) return;
			let n = p;
			for (let e of t) {
				let t = pt(c(n).path, e), r = d(n).find((e) => e.path === t);
				if (!r) return;
				n = r;
			}
			return n;
		}
	};
}
function vt(e) {
	return yt(e)?.slice(0, 1).map(String)[0];
}
function yt(e) {
	let t = e.trim();
	if (t === "" || !t.startsWith("$")) return;
	t = t.slice(1);
	let n = [];
	for (; t.length > 0;) {
		if (t.startsWith("..")) return;
		if (t.startsWith(".")) {
			let e = /^\.([A-Za-z_$][A-Za-z0-9_$]*)/.exec(t);
			if (!e) return;
			n.push(e[1]), t = t.slice(e[0].length);
		} else if (t.startsWith("[")) {
			let e = t.indexOf("]");
			if (e < 0) return;
			let r = t.slice(1, e).trim();
			if (/^\d+$/.test(r)) n.push(Number(r));
			else if (/^"(?:[^"\\]|\\.)*"$/.test(r)) n.push(JSON.parse(r));
			else if (/^'[^']*'$/.test(r)) n.push(r.slice(1, -1));
			else return;
			t = t.slice(e + 1);
		} else return;
	}
	return n;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/expressions/playground/hostEvaluation.js
function bt(e) {
	return {
		result: "",
		durationMs: 0,
		error: { message: e }
	};
}
function xt(e) {
	if (e.trim() === "") return { error: "The input is empty. Add a YAML or JSON document for the expression to run against." };
	try {
		return { value: L(e) };
	} catch (e) {
		return { error: `The input is not valid YAML or JSON: ${e.message}` };
	}
}
function St(e) {
	return e == null ? "" : typeof e == "string" ? e : typeof e == "object" ? JSON.stringify(e) : String(e);
}
function Ct(e, t) {
	return e.map((e, n) => ({
		id: String(n),
		label: t?.(e, n) ?? `row ${n + 1}`,
		input: JSON.stringify(e, null, 2)
	}));
}
function wt(e) {
	return e[0]?.input ?? "{}";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/expressions/playground/LazyEmbeddedPlayground.js
var Tt = (0, X.lazy)(() => import("./EmbeddedPlayground-CDbKsTWK.js").then((e) => ({ default: e.EmbeddedPlayground })));
function Et(e) {
	return /* @__PURE__ */ (0, Z.jsx)(X.Suspense, {
		fallback: /* @__PURE__ */ (0, Z.jsxs)("div", {
			className: "flex h-full items-center justify-center p-8 text-sm text-muted-foreground",
			children: [/* @__PURE__ */ (0, Z.jsx)(C, {
				icon: oe,
				className: "mr-2 animate-spin"
			}), "Loading editor"]
		}),
		children: /* @__PURE__ */ (0, Z.jsx)(Tt, { ...e })
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/jsonPathPlaygroundEvaluator.js
function Dt(e) {
	return e === null ? "null" : Array.isArray(e) ? "array" : typeof e;
}
function Ot({ evaluate: e, root: t, onEvaluated: n }) {
	return async ({ source: r, input: i = "" }) => {
		if (!e) return bt("This field has no JSONPath evaluator, so a path can be picked from the object graph but not previewed.");
		let a = xt(i);
		if ("error" in a) return bt(a.error);
		let o = t(), s = performance.now(), c;
		try {
			c = await e({
				jsonpath: r,
				...o === void 0 ? {} : { source: o },
				row: a.value
			});
		} catch (e) {
			return bt(`The JSONPath evaluator failed: ${e.message}`);
		}
		let l = performance.now() - s;
		if (n?.(c), c.error) return {
			...bt(c.error),
			durationMs: l
		};
		if (c.count === 0) return {
			result: "",
			durationMs: l
		};
		let u = c.count === 1 ? c.matches[0] : c.matches;
		return {
			result: St(u),
			value: u,
			type: Dt(u),
			durationMs: l
		};
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/JSONPathPlayground.js
function kt(e) {
	return e.open ? /* @__PURE__ */ (0, Z.jsx)(At, { ...e }) : null;
}
function At({ onClose: e, rows: t, value: n, onCommit: r, assignsRoot: i, source: a, evaluate: o, title: s = "JSONPath playground" }) {
	let [c, l] = (0, X.useState)(n), [u, d] = (0, X.useState)(null), [f, p] = (0, X.useState)(null), m = u ? u.root : a, h = m !== void 0 && m !== a && !i, _ = (0, X.useRef)(m);
	_.current = m;
	let v = (0, X.useMemo)(() => Ct(t), [t]), y = wt(v), b = (0, X.useMemo)(() => Ot({
		evaluate: o,
		root: () => _.current,
		onEvaluated: (e) => p(e.error ? null : e)
	}), [o]), x = (0, X.useCallback)((e, t) => (d({ root: t.root }), t.path), []);
	return /* @__PURE__ */ (0, Z.jsx)(g, {
		open: !0,
		onClose: e,
		title: s,
		size: "full",
		scrollBody: !1,
		className: "h-[85vh]",
		footer: /* @__PURE__ */ (0, Z.jsxs)("div", {
			className: "flex items-center justify-end gap-2",
			children: [/* @__PURE__ */ (0, Z.jsx)(Y, {
				variant: "outline",
				onClick: e,
				children: "Cancel"
			}), /* @__PURE__ */ (0, Z.jsx)(Y, {
				onClick: () => {
					r(c, m === void 0 ? {} : { root: m }), e();
				},
				disabled: c.trim() === "",
				children: "Apply"
			})]
		}),
		children: /* @__PURE__ */ (0, Z.jsxs)("div", {
			className: "flex h-full min-h-0 flex-col gap-2",
			children: [
				t.length === 0 && /* @__PURE__ */ (0, Z.jsxs)("p", {
					className: "shrink-0 text-xs text-muted-foreground",
					children: [
						"Nothing sampled yet — the input starts as ",
						"{}",
						". Run a sample to browse a real row."
					]
				}),
				m !== void 0 && /* @__PURE__ */ (0, Z.jsx)(jt, {
					root: m,
					source: a,
					assignsRoot: i,
					pending: h
				}),
				o && f && /* @__PURE__ */ (0, Z.jsx)(Mt, { result: f }),
				/* @__PURE__ */ (0, Z.jsx)("div", {
					className: "min-h-0 flex-1 overflow-hidden rounded-md border border-border",
					children: /* @__PURE__ */ (0, Z.jsx)(Et, {
						language: "jsonpath",
						source: n,
						input: y,
						onSourceChange: l,
						evaluate: b,
						samples: v,
						formatPath: x,
						...o ? {} : { executionMode: "explicit" }
					})
				})
			]
		})
	});
}
function jt({ root: e, source: t, assignsRoot: n, pending: r }) {
	return /* @__PURE__ */ (0, Z.jsxs)("p", {
		className: J("flex shrink-0 items-start gap-1.5 rounded-md border px-2 py-1.5 text-xs text-foreground", r ? "border-amber-600/40 bg-amber-500/10" : "border-border bg-muted/40"),
		children: [/* @__PURE__ */ (0, Z.jsx)(C, {
			icon: r ? _e : ve,
			className: J("mt-0.5 shrink-0", r ? "text-amber-600" : "text-muted-foreground")
		}), /* @__PURE__ */ (0, Z.jsxs)("span", { children: [
			"This path is rooted inside ",
			/* @__PURE__ */ (0, Z.jsx)("code", {
				className: "font-mono",
				children: e
			}),
			", a column holding JSON as text.",
			" ",
			e === t ? /* @__PURE__ */ (0, Z.jsxs)(Z.Fragment, { children: [
				"That is already the column's ",
				/* @__PURE__ */ (0, Z.jsx)("code", {
					className: "font-mono",
					children: "Source"
				}),
				"."
			] }) : n ? /* @__PURE__ */ (0, Z.jsxs)(Z.Fragment, { children: [
				"Applying it sets the column's ",
				/* @__PURE__ */ (0, Z.jsx)("code", {
					className: "font-mono",
					children: "Source"
				}),
				" to",
				" ",
				/* @__PURE__ */ (0, Z.jsx)("code", {
					className: "font-mono",
					children: e
				}),
				"."
			] }) : /* @__PURE__ */ (0, Z.jsxs)(Z.Fragment, { children: [
				"The column's ",
				/* @__PURE__ */ (0, Z.jsx)("code", {
					className: "font-mono",
					children: "Source"
				}),
				" must be set to",
				" ",
				/* @__PURE__ */ (0, Z.jsx)("code", {
					className: "font-mono",
					children: e
				}),
				" for it to resolve."
			] })
		] })]
	});
}
function Mt({ result: e }) {
	return /* @__PURE__ */ (0, Z.jsxs)("div", {
		className: "flex shrink-0 flex-wrap items-center gap-x-3 gap-y-1 text-xs",
		children: [/* @__PURE__ */ (0, Z.jsx)("span", {
			className: J(e.count === 0 && "text-muted-foreground"),
			children: `${e.count} match${e.count === 1 ? "" : "es"}`
		}), /* @__PURE__ */ (0, Z.jsx)("span", {
			className: "text-muted-foreground",
			children: e.filterField ? /* @__PURE__ */ (0, Z.jsxs)(Z.Fragment, { children: ["Filterable as ", /* @__PURE__ */ (0, Z.jsx)("code", {
				className: "font-mono text-foreground",
				children: e.filterField
			})] }) : "Selects a set — not filterable unless the column declares filter.field"
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/JSONPathField.js
function Nt({ json: e, value: t, onChange: n, isSelectable: r, getPath: i, pickerLabel: a, rows: s, evaluate: c, onSelectPath: l, source: u, disabled: d, className: f, "aria-label": p, ...m }) {
	let [h, g] = (0, X.useState)(!1), _ = (0, X.useMemo)(() => e === void 0 ? [] : [gt(e, "$", 0)], [e]), v = (0, X.useMemo)(() => s ?? (e === void 0 ? [] : [e]), [s, e]), y = a ?? `Browse ${p ?? "JSONPath"} JSON paths`, b = !!d || e === void 0, x = l ?? ((e) => n(e));
	return /* @__PURE__ */ (0, Z.jsxs)(Z.Fragment, { children: [/* @__PURE__ */ (0, Z.jsx)(R, {
		className: "w-full",
		roots: _,
		getKey: (e) => e.key,
		getChildren: (e) => e.children,
		getSearchText: (e) => `${e.path} ${e.summary}`,
		defaultOpen: (e, t) => t < 2,
		...r ? { isSelectable: r } : {},
		disabled: b,
		onSelect: (e) => n(i?.(e) ?? e.path),
		renderFooter: ({ close: e }) => /* @__PURE__ */ (0, Z.jsxs)("button", {
			type: "button",
			onClick: () => {
				e(), g(!0);
			},
			className: "flex w-full items-center gap-2 px-3 py-2 text-left text-xs text-muted-foreground hover:bg-accent hover:text-accent-foreground",
			children: [/* @__PURE__ */ (0, Z.jsx)(C, {
				icon: o,
				className: "text-xs"
			}), "Open playground…"]
		}),
		renderRow: ({ node: e }) => /* @__PURE__ */ (0, Z.jsxs)("span", {
			className: "flex min-w-0 flex-1 items-center gap-density-2 font-mono text-xs",
			children: [/* @__PURE__ */ (0, Z.jsx)("span", {
				className: "shrink-0 text-primary",
				children: e.path
			}), /* @__PURE__ */ (0, Z.jsx)("span", {
				className: "truncate text-muted-foreground",
				title: e.summary,
				children: e.summary
			})]
		}),
		renderTrigger: ({ open: e, triggerRef: r, toggle: i }) => /* @__PURE__ */ (0, Z.jsx)(j, {
			...m,
			...d === void 0 ? {} : { disabled: d },
			"aria-label": p,
			className: f,
			value: t,
			onChange: n,
			suffix: /* @__PURE__ */ (0, Z.jsx)(se, {
				ref: r,
				icon: D,
				label: y,
				disabled: b,
				"aria-haspopup": "tree",
				"aria-expanded": e,
				onClick: i
			})
		})
	}), h && /* @__PURE__ */ (0, Z.jsx)(kt, {
		open: !0,
		onClose: () => g(!1),
		rows: v,
		value: t,
		onCommit: x,
		assignsRoot: l !== void 0,
		...u ? { source: u } : {},
		...c ? { evaluate: c } : {},
		title: `${p ?? "JSONPath"} playground`
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/OnePasswordSelector.model.js
function Pt(e) {
	if (e === "") return;
	if (!e.startsWith("op://") || e.includes("#") || [
		0,
		10,
		13
	].some((t) => e.includes(String.fromCharCode(t)))) throw Error("invalid 1Password reference: expected op://<vault>/<item>/<field>");
	let t = e.slice(5).split("/");
	if (t.length < 3 || t.some((e) => e === "")) throw Error("invalid 1Password reference: expected op://<vault>/<item>/<field>");
	try {
		return {
			vault: decodeURIComponent(t[0]),
			item: decodeURIComponent(t[1]),
			field: t.slice(2).map(decodeURIComponent).join("/")
		};
	} catch (e) {
		throw Error(`invalid 1Password reference encoding: ${e instanceof Error ? e.message : String(e)}`);
	}
}
function Ft(e) {
	if (!e.vault || !e.item || !e.field) return "";
	let t = e.field.split("/").map(encodeURIComponent).join("/");
	return `op://${encodeURIComponent(e.vault)}/${encodeURIComponent(e.item)}/${t}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/OnePasswordSelector.js
var It = {
	vault: "",
	item: "",
	field: ""
};
function Lt(e) {
	return e instanceof Error ? e.message : String(e);
}
function Rt(e, t) {
	return e.find((e) => e.id === t || e.name === t)?.id;
}
function zt(e, t) {
	return e.find((e) => e.id === t || e.name === t)?.name ?? t;
}
function Bt(e) {
	return e.map((e) => ({
		value: e.id,
		label: e.name
	}));
}
function Vt({ value: e, onChange: t, loadVaults: n, loadItems: r, loadFields: i, allowCustomValue: a = !0 }) {
	let [o, s] = (0, X.useState)(() => Pt(e) ?? It), [c, l] = (0, X.useState)([]), [u, d] = (0, X.useState)([]), [f, p] = (0, X.useState)([]), [m, h] = (0, X.useState)({
		vaults: !0,
		items: !1,
		fields: !1
	}), [g, _] = (0, X.useState)("");
	(0, X.useEffect)(() => {
		s(Pt(e) ?? It);
	}, [e]), (0, X.useEffect)(() => {
		let e = !0;
		return h((e) => ({
			...e,
			vaults: !0
		})), n().then((t) => {
			e && l(t);
		}).catch((t) => {
			e && _(Lt(t));
		}).finally(() => {
			e && h((e) => ({
				...e,
				vaults: !1
			}));
		}), () => {
			e = !1;
		};
	}, [n]);
	let v = (0, X.useMemo)(() => Rt(c, o.vault), [o.vault, c]);
	(0, X.useEffect)(() => {
		if (!v) {
			d([]);
			return;
		}
		let e = !0;
		return h((e) => ({
			...e,
			items: !0
		})), r(v).then((t) => {
			e && d(t);
		}).catch((t) => {
			e && _(Lt(t));
		}).finally(() => {
			e && h((e) => ({
				...e,
				items: !1
			}));
		}), () => {
			e = !1;
		};
	}, [r, v]);
	let y = (0, X.useMemo)(() => Rt(u, o.item), [u, o.item]);
	(0, X.useEffect)(() => {
		if (!v || !y) {
			p([]);
			return;
		}
		let e = !0;
		return h((e) => ({
			...e,
			fields: !0
		})), i(v, y).then((t) => {
			e && p(t);
		}).catch((t) => {
			e && _(Lt(t));
		}).finally(() => {
			e && h((e) => ({
				...e,
				fields: !1
			}));
		}), () => {
			e = !1;
		};
	}, [
		y,
		i,
		v
	]);
	let b = (0, X.useMemo)(() => f.map((e) => ({
		value: e.id,
		label: e.label,
		...e.section ? { group: e.section } : {}
	})), [f]);
	return /* @__PURE__ */ (0, Z.jsxs)("div", {
		className: "space-y-2",
		children: [/* @__PURE__ */ (0, Z.jsxs)("div", {
			className: "grid gap-2 md:grid-cols-3",
			children: [
				/* @__PURE__ */ (0, Z.jsx)(q, {
					ariaLabel: "1Password vault",
					placeholder: "Vault",
					value: o.vault,
					onChange: (e) => {
						_(""), s({
							vault: e,
							item: "",
							field: ""
						}), t("");
					},
					options: Bt(c),
					loading: m.vaults,
					allowCustomValue: a
				}),
				/* @__PURE__ */ (0, Z.jsx)(q, {
					ariaLabel: "1Password item",
					placeholder: "Item",
					value: o.item,
					onChange: (e) => {
						_(""), s((t) => ({
							...t,
							item: e,
							field: ""
						})), t("");
					},
					options: Bt(u),
					loading: m.items,
					allowCustomValue: a
				}),
				/* @__PURE__ */ (0, Z.jsx)(q, {
					ariaLabel: "1Password field",
					placeholder: "Field",
					value: o.field,
					onChange: (e) => {
						_(""), s((t) => ({
							...t,
							field: e
						})), t(f.find((t) => t.id === e)?.reference ?? Ft({
							vault: zt(c, o.vault),
							item: zt(u, o.item),
							field: e
						}));
					},
					options: b,
					loading: m.fields,
					allowCustomValue: a
				})
			]
		}), g && /* @__PURE__ */ (0, Z.jsx)("p", {
			role: "alert",
			className: "text-sm text-destructive",
			children: g
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/SecretKeySelector.js
var Ht = [
	"secret",
	"configmap",
	"value"
], Q = "max-w-full min-w-0 shrink", Ut = `${Q} basis-40 grow-0`, Wt = `${Q} w-full basis-auto grow-0 @min-[22rem]/secret:basis-40`, Gt = `${Q} w-full basis-auto grow @min-[22rem]/secret:basis-72`, Kt = `${Q} basis-64 grow`;
function qt({ value: e, onChange: t, loadResources: n, loadKeyPreview: r, loadHelmValues: i, loadServiceAccounts: a, onePassword: o, sources: s, allowLiteral: c = !0, strict: l = !1, className: u }) {
	let d = e?.kind, f = (0, X.useMemo)(() => {
		let e = s ?? (c ? Ht : ["secret", "configmap"]);
		return d && !e.includes(d) ? [d, ...e] : e;
	}, [
		s,
		c,
		d
	]), p = e?.kind ?? f[0] ?? "secret", m = p === "secret" || p === "configmap" || p === "helm", h = p === "serviceaccount", g = p === "onepassword", _ = p === "value", v = m ? p : "secret", y = e && (e.kind === "serviceaccount" || Yt(e)) ? e.name : "", b = e && Yt(e) ? e.key : "", x = e && e.kind === "value" ? e.value : "", S = e && e.kind === "onepassword" ? e.ref : "", [C, w] = (0, X.useState)([]), [T, E] = (0, X.useState)(!1), [D, O] = (0, X.useState)([]), [k, A] = (0, X.useState)(!1);
	(0, X.useEffect)(() => {
		let e = m && n ? () => n(v) : h && a ? a : null;
		if (!e) {
			w([]);
			return;
		}
		let t = !1;
		return E(!0), e().then((e) => !t && w(e)).finally(() => !t && E(!1)), () => {
			t = !0;
		};
	}, [
		n,
		a,
		v,
		m,
		h
	]), (0, X.useEffect)(() => {
		if (!m || !y || !r) {
			O([]);
			return;
		}
		let e = !1;
		return A(!0), r(v, y).then((t) => !e && O(t)).catch(() => !e && O([])).finally(() => !e && A(!1)), () => {
			e = !0;
		};
	}, [
		r,
		v,
		y,
		m
	]);
	let [j, M] = (0, X.useState)(), [N, P] = (0, X.useState)();
	(0, X.useEffect)(() => {
		if (M(void 0), P(void 0), p !== "helm" || !y || !i) return;
		let e = !1;
		return i(y).then((t) => !e && M(t)).catch((t) => !e && P(t instanceof Error ? t.message : String(t))), () => {
			e = !0;
		};
	}, [
		i,
		p,
		y
	]);
	let F = (0, X.useMemo)(() => C.map((e) => ({
		value: e.name,
		label: e.name
	})), [C]), I = (0, X.useMemo)(() => C.find((e) => e.name === y), [C, y]), L = (0, X.useMemo)(() => $t(I?.keys ?? [], D, b), [
		I,
		b,
		D
	]), R = l && (m && !!n || h && !!a) && !!y && !T && !I, z = l && m && !!b && !!I && !T && !(I.keys ?? []).includes(b), B = (e) => {
		switch (e) {
			case "value": return t({
				kind: "value",
				value: ""
			});
			case "onepassword": return t({
				kind: "onepassword",
				ref: ""
			});
			case "serviceaccount": return t({
				kind: "serviceaccount",
				name: ""
			});
			default: return t({
				kind: e,
				name: "",
				key: ""
			});
		}
	}, V = (e) => t(h ? e ? {
		kind: "serviceaccount",
		name: e
	} : void 0 : e ? {
		kind: v,
		name: e,
		key: b
	} : void 0), H = (e) => y ? t({
		kind: v,
		name: y,
		key: e
	}) : void 0, ee = (e) => t({
		kind: "value",
		value: e
	}), U = (e) => t({
		kind: "onepassword",
		ref: e
	}), W = (0, X.useMemo)(() => f.map((e) => ({
		value: e,
		label: Qt[e],
		icon: (0, X.createElement)(Zt[e], { className: "size-4" })
	})), [f]), G = (0, X.useMemo)(() => f.map((e) => ({
		value: e,
		label: Qt[e],
		icon: Zt[e]
	})), [f]);
	return /* @__PURE__ */ (0, Z.jsx)("div", {
		"data-slot": "secret-key-selector",
		className: J("@container/secret w-full min-w-0", u),
		children: /* @__PURE__ */ (0, Z.jsxs)("div", {
			className: "flex w-full max-w-full min-w-0 flex-nowrap items-center gap-2",
			"data-slot": "secret-fields",
			children: [
				/* @__PURE__ */ (0, Z.jsx)("div", {
					className: J(Ut, "@max-md:hidden"),
					"data-slot": "secret-source-combobox",
					children: /* @__PURE__ */ (0, Z.jsx)(q, {
						ariaLabel: "Secret value source",
						options: W,
						value: p,
						onChange: (e) => B(e),
						allowCustomValue: !1,
						required: !0
					})
				}),
				/* @__PURE__ */ (0, Z.jsx)("div", {
					className: "hidden shrink-0 @max-md:!block",
					"data-slot": "secret-source-menu",
					children: /* @__PURE__ */ (0, Z.jsx)(lt, {
						value: p,
						onChange: B,
						options: G,
						ariaLabel: "Secret value source",
						triggerClassName: "size-control-h rounded-md border border-input bg-background"
					})
				}),
				_ ? /* @__PURE__ */ (0, Z.jsx)(Jt, {
					value: x,
					onChange: ee,
					placeholder: "Static value…",
					ariaLabel: "Static value"
				}) : g ? o ? /* @__PURE__ */ (0, Z.jsx)("div", {
					className: Kt,
					"data-slot": "secret-onepassword-field",
					children: /* @__PURE__ */ (0, Z.jsx)(Vt, {
						value: S,
						onChange: U,
						...o,
						allowCustomValue: !0
					})
				}) : /* @__PURE__ */ (0, Z.jsx)(Jt, {
					value: S,
					onChange: U,
					placeholder: "op://vault/item/field",
					ariaLabel: "1Password reference"
				}) : h ? /* @__PURE__ */ (0, Z.jsx)("div", {
					className: Kt,
					"data-slot": "secret-serviceaccount-field",
					children: /* @__PURE__ */ (0, Z.jsx)(q, {
						options: F,
						value: y,
						onChange: V,
						allowCustomValue: !0,
						loading: T,
						invalid: R,
						placeholder: "Service account…"
					})
				}) : /* @__PURE__ */ (0, Z.jsxs)("div", {
					className: J("flex flex-col items-center gap-2 @min-[22rem]/secret:flex-row", Q, "grow"),
					"data-slot": "secret-reference-fields",
					children: [/* @__PURE__ */ (0, Z.jsx)("div", {
						className: Wt,
						"data-slot": "secret-resource-field",
						children: /* @__PURE__ */ (0, Z.jsx)(q, {
							options: F,
							value: y,
							onChange: V,
							allowCustomValue: !0,
							loading: T,
							invalid: R,
							placeholder: `Select ${v}…`
						})
					}), /* @__PURE__ */ (0, Z.jsx)("div", {
						className: Gt,
						"data-slot": "secret-key-field",
						children: v === "helm" ? /* @__PURE__ */ (0, Z.jsx)(Nt, {
							"aria-label": "Helm value JSONPath",
							value: b,
							onChange: H,
							disabled: !y,
							invalid: z || !!N,
							title: N,
							placeholder: y ? Xt(v) : "—",
							...j === void 0 ? {} : { json: j }
						}) : /* @__PURE__ */ (0, Z.jsx)(q, {
							options: L,
							value: b,
							onChange: H,
							allowCustomValue: !0,
							loading: k,
							invalid: z,
							placeholder: y ? Xt(v) : "—"
						})
					})]
				})
			]
		})
	});
}
function Jt({ value: e, onChange: t, placeholder: n, ariaLabel: r }) {
	return /* @__PURE__ */ (0, Z.jsx)("div", {
		className: Kt,
		"data-slot": "secret-value-fields",
		children: /* @__PURE__ */ (0, Z.jsx)("input", {
			type: "text",
			value: e,
			onChange: (e) => t(e.target.value),
			placeholder: n,
			"aria-label": r,
			className: J("h-control-h w-full min-w-0 rounded border border-input bg-background px-control-px text-sm", "outline-none focus-visible:ring-2 focus-visible:ring-ring")
		})
	});
}
function Yt(e) {
	return e.kind === "secret" || e.kind === "configmap" || e.kind === "helm";
}
function Xt(e) {
	return e === "helm" ? "jsonpath…" : "Key…";
}
var Zt = {
	secret: G,
	configmap: U,
	helm: V,
	serviceaccount: z,
	onepassword: H,
	value: k
}, Qt = {
	secret: "Secret",
	configmap: "ConfigMap",
	helm: "Helm",
	serviceaccount: "Service Account",
	onepassword: "1Password",
	value: "Value"
};
function $t(e, t, n) {
	let r = new Map(t.map((e) => [e.key, e.value])), i = e.map((e) => ({
		value: e,
		label: r.has(e) ? `${e} — ${r.get(e)}` : e
	}));
	return n && !i.some((e) => e.value === n) ? [{
		value: n,
		label: n
	}, ...i] : i;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/SecretKeySelector.model.js
function en(e) {
	if (!e) return "";
	switch (e.kind) {
		case "value": return e.value;
		case "onepassword": return e.ref;
		case "serviceaccount": return e.name ? `serviceaccount://${e.name}` : "";
		default: return `${e.kind}://${e.name}/${e.key}`;
	}
}
function tn(e) {
	if (typeof e == "string" && e !== "") {
		if (e.startsWith("op://")) return {
			kind: "onepassword",
			ref: e
		};
		if (e.startsWith("serviceaccount://")) return {
			kind: "serviceaccount",
			name: e.slice(17)
		};
		for (let t of [
			"secret",
			"configmap",
			"helm"
		]) {
			let n = `${t}://`;
			if (e.startsWith(n)) {
				let [r = "", i = ""] = e.slice(n.length).split("/", 2);
				return {
					kind: t,
					name: r,
					key: i
				};
			}
		}
		return {
			kind: "value",
			value: e
		};
	}
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/EndpointSelector.model.js
var nn = {
	svc: "service",
	ip: "cluster-ip",
	proxy: "api-proxy",
	host: "ingress",
	portforward: "port-forward"
}, rn = Object.fromEntries(Object.entries(nn).map(([e, t]) => [t, e])), an = /^([a-z]+):\/\/([^/:?#]*)(?::(\d+))?([^?#]*)(?:\?(.+))?$/;
function on(e) {
	return /^\d+$/.test(e) && Number(e) >= 1 && Number(e) <= 65535;
}
function sn(e, t, n) {
	let r = t.indexOf("."), i = r >= 0 ? t.slice(0, r) : t, a = r >= 0 ? t.slice(r + 1) : "";
	if (i) return {
		kind: e === "ingress" ? "ingress" : e === "port-forward" && new URLSearchParams(n).get("kind") === "deployment" ? "deployment" : "service",
		name: i,
		...a ? { namespace: a } : {}
	};
}
function cn(e) {
	let t = an.exec(e);
	if (!t) return;
	let [, n = "", r = "", i = "", a = "", o = ""] = t, s = nn[n];
	if (!s || i && !on(i) || s === "port-forward" && (new URLSearchParams(o).has("selector") || ![
		"",
		"service",
		"deployment"
	].includes(new URLSearchParams(o).get("kind") ?? ""))) return;
	let c = sn(s, r, o);
	if (c) return {
		mode: s,
		target: c,
		...i ? { port: i } : {},
		...a ? { path: a } : {}
	};
}
function ln(e) {
	if (typeof e == "string" && e !== "") return cn(e) ?? {
		mode: "url",
		source: tn(e)
	};
}
function un(e) {
	if (!e.name) throw Error("Endpoint workload mode requires a workload name");
	return e.namespace ? `${e.name}.${e.namespace}` : e.name;
}
function dn(e) {
	if (e.mode === "ingress" && e.target.kind !== "ingress") throw Error("Ingress endpoint mode requires an ingress target");
	if (e.mode !== "ingress" && e.mode !== "port-forward" && e.target.kind !== "service") throw Error(`${e.mode} endpoint mode requires a service target`);
	if (e.mode === "port-forward" && !["service", "deployment"].includes(e.target.kind)) throw Error("Port-forward endpoint mode requires a service or deployment target");
	if (e.port && !on(e.port)) throw Error(`Endpoint port "${e.port}" must be between 1 and 65535`);
	if (e.path && !e.path.startsWith("/")) throw Error(`Endpoint path "${e.path}" must start with /`);
}
function fn(e) {
	return e === void 0 || e.mode === "url" && en(e.source) === "";
}
function pn(e) {
	if (!e) return "";
	if (e.mode === "url") return en(e.source);
	dn(e);
	let t = rn[e.mode], n = e.port ? `:${e.port}` : "", r = e.path ?? "", i = e.mode === "port-forward" && e.target.kind === "deployment" ? "?kind=deployment" : "";
	return `${t}://${un(e.target)}${n}${r}${i}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/EndpointSelector.js
var mn = {
	url: "URL",
	service: "Service",
	"cluster-ip": "Cluster IP",
	"api-proxy": "API proxy",
	ingress: "Ingress",
	"port-forward": "Port-forward"
}, hn = {
	url: w,
	service: pe,
	"cluster-ip": le,
	"api-proxy": ae,
	ingress: de,
	"port-forward": me
}, gn = {
	service: ["service"],
	"cluster-ip": ["service"],
	"api-proxy": ["service"],
	ingress: ["ingress"],
	"port-forward": ["service", "deployment"]
}, _n = "col-span-2 max-w-full min-w-0 @min-[40rem]/endpoint:col-span-1", vn = "max-w-full min-w-0 w-full", yn = "max-w-full min-w-0 w-full", bn = "col-span-2 max-w-full min-w-0 @min-[40rem]/endpoint:col-span-3 @min-[56rem]/endpoint:col-span-1";
function $(e) {
	return e !== void 0 && e.mode !== "url";
}
function xn(e, t) {
	return e.kind !== t.kind || e.namespace !== t.namespace ? !1 : e.kind === "ingress" && t.kind === "ingress" ? e.name === t.name && e.host === t.host : e.name === t.name;
}
function Sn(e, t, n) {
	return e.kind === "ingress" ? W(e.namespace ?? t, e.kind, {
		name: e.name,
		hosts: [e.host ?? n?.hosts?.[0] ?? e.name]
	}) : W(e.namespace ?? t, e.kind, { name: e.name });
}
function Cn(e, t, n) {
	return e[t]?.find((e) => t === "ingress" ? e.hosts?.[0] === n : e.name === n);
}
function wn(e) {
	return (e?.ports ?? []).map((e) => ({
		value: String(e.number),
		label: e.name ? `${e.name} (${e.number})` : String(e.number)
	}));
}
var Tn = {
	http: "80",
	https: "443"
};
function En(e) {
	if (!/^\d+$/.test(e)) return !1;
	let t = Number(e);
	return t >= 1 && t <= 65535;
}
function Dn({ value: e, onChange: t, namespace: n, modes: r, defaultMode: i, loadWorkloads: a, allowNamespaceSelection: o = !1, loadNamespaces: s, onNamespaceChange: c, urlSelector: l, modeKinds: u, defaults: d, preferredPorts: f = at, schemes: p, allowCustomScheme: m = !0, allowCustomPort: h = !1, showScheme: g = !1, showPath: _ = !1, showIngressPort: v = !1, extraMode: y, className: b }) {
	let x = i ?? r[0];
	if (!x || !r.includes(x)) throw Error("EndpointSelector requires a default mode included in modes");
	if (y && r.includes(y.id)) throw Error(`EndpointSelector extra mode "${y.id}" collides with a built-in mode`);
	if (e && !r.includes(e.mode)) throw Error(`EndpointSelector value mode "${e.mode}" is disabled`);
	if (o && !s) throw Error("EndpointSelector namespace selection requires loadNamespaces");
	let S = y?.id, [C, w] = (0, X.useState)(y?.active && fn(e) ? y.id : e?.mode ?? x), [T, E] = (0, X.useState)({}), D = (0, X.useRef)({}), O = (0, X.useRef)(n), k = r.join(",");
	(0, X.useEffect)(() => {
		w((t) => t === S && fn(e) ? t : e?.mode ?? (r.includes(t) ? t : x));
	}, [
		e,
		x,
		k,
		S
	]);
	let A = y !== void 0 && C === S, M = A ? "url" : C, N = (0, X.useMemo)(() => M === "url" ? [] : u?.[M] ?? gn[M], [M, u]), P = (0, X.useCallback)(async (e, t) => {
		let r = t ?? n;
		O.current !== r && (O.current = r, D.current = {}, E({}));
		let i = r ? await a(e, r) : await a(e), o = { ...i };
		return e.includes("ingress") && (o.ingress = (i.ingress ?? []).filter((e) => e.hosts?.[0])), O.current === r && (D.current = {
			...D.current,
			...o
		}, E(D.current)), o;
	}, [a, n]), F = (0, X.useMemo)(() => {
		if (!$(e)) return;
		let t = e.target;
		return T[t.kind]?.find((e) => t.kind === "ingress" ? e.name === t.name || e.hosts?.[0] === t.host : e.name === t.name);
	}, [T, e]), I = (0, X.useMemo)(() => wn(F), [F]), L = $(e) ? e.port : void 0, R = L && F && I.length > 0 && !I.some((e) => e.value === L) ? `Port ${L} is not exposed by workload "${F.name}"` : void 0;
	(0, X.useEffect)(() => {
		if (!$(e) || e.port || !F) return;
		let n = ot(F.ports, f);
		n && t({
			...e,
			port: n
		});
	}, [
		t,
		f,
		F,
		e
	]);
	let z = y?.label, B = y?.icon, V = (0, X.useMemo)(() => {
		let e = r.map((e) => ({
			id: e,
			label: mn[e],
			icon: hn[e],
			iconClassName: "text-muted-foreground"
		}));
		if (S === void 0 || z === void 0) return e;
		let t = {
			id: S,
			label: z,
			...B ? { icon: B } : {},
			iconClassName: "text-muted-foreground"
		}, n = r.indexOf("url") + 1;
		return [
			...e.slice(0, n),
			t,
			...e.slice(n)
		];
	}, [
		r,
		S,
		z,
		B
	]), H = (n) => {
		if (n === S) {
			w(n), fn(e) || t(void 0);
			return;
		}
		let r = n;
		w(r), r === "url" ? (c?.(void 0), e?.mode !== "url" && t(void 0)) : $(e) && (u?.[r] ?? gn[r]).includes(e.target.kind) ? t({
			...e,
			mode: r
		}) : t(void 0);
	}, U = (r) => {
		let i = r ? ee(r) : void 0;
		if (!i || !i.name) {
			t(void 0);
			return;
		}
		let a = i.kind;
		if (!a || !N.includes(a)) throw Error(`EndpointSelector received unsupported workload key "${r}"`);
		let o = Cn(D.current, a, i.name);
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
		let l = $(e) ? e : void 0, u = wn(o).map((e) => e.value), p = l?.port ?? "", m = p && (l && xn(l.target, c) || u.includes(p)) ? p : ot(o.ports, f) ?? (a === "ingress" ? void 0 : d?.port), h = {
			mode: M,
			target: c
		}, g = l?.scheme ?? d?.scheme, _ = l?.path ?? d?.path;
		g && (h.scheme = g), m && (h.port = m), _ && (h.path = _), t(h);
	}, W = (n, r) => {
		if (!$(e)) return;
		let i = { ...e };
		r ? i[n] = r : delete i[n], t(i);
	}, G = $(e) && e.mode === M ? Sn(e.target, n, F) : "", te = M !== "url" && (M !== "ingress" || v), ne = M === "ingress" && $(e) && e.scheme ? Tn[e.scheme.toLowerCase()] : void 0;
	return /* @__PURE__ */ (0, Z.jsxs)("div", {
		className: J("@container/endpoint space-y-density-2", b),
		children: [/* @__PURE__ */ (0, Z.jsx)(ye, {
			value: C,
			options: V,
			onChange: H,
			wrap: !0,
			"aria-label": "Endpoint access mode"
		}), A ? y.content : M === "url" ? (() => {
			if (!l) throw Error("EndpointSelector url mode requires urlSelector");
			return /* @__PURE__ */ (0, Z.jsx)(qt, {
				...l,
				value: e?.mode === "url" ? e.source : void 0,
				onChange: (e) => t(e ? {
					mode: "url",
					source: e
				} : void 0)
			});
		})() : /* @__PURE__ */ (0, Z.jsx)("div", {
			className: "space-y-density-2",
			children: /* @__PURE__ */ (0, Z.jsxs)("div", {
				className: "grid w-full max-w-full min-w-0 grid-cols-2 items-end gap-density-2 @min-[40rem]/endpoint:grid-cols-[minmax(14rem,1fr)_auto_auto] @min-[56rem]/endpoint:grid-cols-[minmax(14rem,1fr)_auto_auto_minmax(14rem,1fr)]",
				"data-slot": "endpoint-fields",
				children: [
					/* @__PURE__ */ (0, Z.jsx)("div", {
						className: _n,
						"data-slot": "endpoint-workload-field",
						children: /* @__PURE__ */ (0, Z.jsx)(st, {
							label: "Workload",
							children: /* @__PURE__ */ (0, Z.jsx)(K, {
								value: G,
								onChange: U,
								loadWorkloads: P,
								...n ? { namespace: n } : {},
								...o ? { allowNamespaceSelection: !0 } : {},
								...s ? { loadNamespaces: s } : {},
								...c ? { onNamespaceChange: c } : {},
								kinds: N,
								strict: !0,
								allowCustomValue: !1,
								placeholder: "Select workload…"
							})
						})
					}),
					g && /* @__PURE__ */ (0, Z.jsx)("div", {
						className: vn,
						"data-slot": "endpoint-scheme-field",
						children: /* @__PURE__ */ (0, Z.jsx)(st, {
							label: "Scheme",
							children: p?.length && !m ? /* @__PURE__ */ (0, Z.jsx)(ye, {
								value: $(e) ? e.scheme ?? "" : "",
								options: p.map((e) => ({
									id: e,
									label: e
								})),
								onChange: (e) => W("scheme", e),
								"aria-label": "Scheme"
							}) : p?.length ? /* @__PURE__ */ (0, Z.jsx)(q, {
								options: p.map((e) => ({
									value: e,
									label: e
								})),
								value: $(e) ? e.scheme ?? "" : "",
								onChange: (e) => W("scheme", e),
								allowCustomValue: m,
								ariaLabel: "Scheme"
							}) : /* @__PURE__ */ (0, Z.jsx)(j, {
								value: $(e) ? e.scheme ?? "" : "",
								onChange: (e) => W("scheme", e),
								"aria-label": "Scheme"
							})
						})
					}),
					te && /* @__PURE__ */ (0, Z.jsx)("div", {
						className: yn,
						"data-slot": "endpoint-port-field",
						children: /* @__PURE__ */ (0, Z.jsx)(st, {
							label: "Port",
							children: /* @__PURE__ */ (0, Z.jsx)(q, {
								options: I,
								value: $(e) ? e.port ?? "" : "",
								onChange: (e) => W("port", e),
								onNew: (e) => {
									if (!En(e)) return null;
									if (!I.length || !F) return {
										value: e,
										label: e
									};
									let t = `Port ${e} is not exposed by workload "${F.name}"`;
									return {
										value: e,
										label: `Use ${e} — not exposed by ${F.name}`,
										selectedLabel: e,
										icon: /* @__PURE__ */ (0, Z.jsx)(_e, {
											className: "size-4 shrink-0 text-amber-600",
											title: t
										}),
										title: t
									};
								},
								onCreate: (e) => En(e.value) ? e.value : null,
								prefix: R ? /* @__PURE__ */ (0, Z.jsx)(_e, {
									className: "size-4 shrink-0 text-amber-600",
									title: R
								}) : void 0,
								allowCustomValue: h,
								...ne ? { placeholder: ne } : {},
								ariaLabel: "Port"
							})
						})
					}),
					_ && /* @__PURE__ */ (0, Z.jsx)("div", {
						className: bn,
						"data-slot": "endpoint-path-field",
						children: /* @__PURE__ */ (0, Z.jsx)(st, {
							label: "Path",
							children: /* @__PURE__ */ (0, Z.jsx)(j, {
								value: $(e) ? e.path ?? "" : "",
								onChange: (e) => W("path", e),
								"aria-label": "Path",
								...$(e) && e.path ? { title: e.path } : {}
							})
						})
					})
				]
			})
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/SecretFormField.js
function On(e) {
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
function kn({ raw: e, parsed: t, seeded: n, serialize: r, onChange: i }) {
	let a = typeof e == "string" ? e : "", [o, s] = (0, X.useState)(), c = (0, X.useRef)(a);
	(0, X.useEffect)(() => {
		a !== c.current && (c.current = a, s(void 0));
	}, [a]);
	let l = (0, X.useCallback)((e) => {
		s({ value: e });
		let t = r(e);
		c.current = t, i(t);
	}, [i, r]);
	return [o ? o.value : t ?? n, l];
}
function An({ field: e, namespace: t, allowWorkload: n, endpointExtraMode: r, loaders: i, secretSources: a, urlSources: o }) {
	let s = (0, X.useCallback)((e) => i.loadResources(e, t), [i, t]), c = (0, X.useCallback)((e, n) => i.loadKeyPreview(e, n, t), [i, t]), l = (0, X.useMemo)(() => i.loadHelmValues ? (e) => i.loadHelmValues(e, t) : void 0, [i, t]), u = (0, X.useCallback)(() => i.loadServiceAccounts(t), [i, t]), d = (0, X.useCallback)((e) => i.loadWorkloads(t, e), [i, t]), f = (0, X.useMemo)(() => ({
		loadVaults: i.loadOnePasswordVaults,
		loadItems: i.loadOnePasswordItems,
		loadFields: i.loadOnePasswordFields
	}), [i]), p = e.schema["x-clicky-default-source"], [m, h] = kn({
		raw: e.value,
		parsed: tn(e.value),
		seeded: On(p),
		serialize: en,
		onChange: e.onChange
	}), g = On(p), [_, v] = kn({
		raw: e.value,
		parsed: ln(e.value),
		seeded: g ? {
			mode: "url",
			source: g
		} : void 0,
		serialize: pn,
		onChange: e.onChange
	});
	return n ? /* @__PURE__ */ (0, Z.jsx)(Dn, {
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
	}) : /* @__PURE__ */ (0, Z.jsx)(qt, {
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
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionSecretField.js
function jn({ field: e, createLoaders: t, selection: n, namespace: r, endpointExtraMode: i, ...a }) {
	let o = (0, X.useMemo)(() => t({
		kubeconfig: n.kubeconfig ?? "",
		kubecontext: n.kubecontext ?? ""
	}), [
		t,
		n.kubeconfig,
		n.kubecontext
	]);
	return /* @__PURE__ */ (0, Z.jsx)(An, {
		field: e,
		namespace: r,
		allowWorkload: e.schema["x-clicky-component"] === "k8s-url-selector",
		loaders: o,
		...i ? { endpointExtraMode: i } : {},
		...a
	}, `${n.kubeconfig ?? ""}/${n.kubecontext ?? ""}`);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionSchemaFormExtensions.js
var Mn = "k8s-namespace-selector", Nn = "x-clicky-secret-sources", Pn = "x-clicky-url-sources", Fn = [
	"secret",
	"configmap",
	"helm",
	"serviceaccount",
	"onepassword",
	"value"
], In = Fn.filter((e) => e !== "serviceaccount"), Ln = async (e) => {
	let t = await fetch(e, { headers: { Accept: "application/json" } });
	if (!t.ok) throw Error(`GET ${e} failed with ${t.status}: ${(await t.text()).trim()}`);
	return await t.json();
};
function Rn(e, t, n) {
	let r = e[t];
	if (r === void 0) return [...n];
	if (!Array.isArray(r) || r.length === 0) throw Error(`connection schema ${t} must be a non-empty array of secret sources`);
	return r.map((e) => {
		if (!Fn.includes(e)) throw Error(`connection schema ${t} lists unknown source ${JSON.stringify(e)}; expected one of ${Fn.join(", ")}`);
		return e;
	});
}
function zn(e) {
	return {
		secretSources: Rn(e, Nn, Fn),
		urlSources: Rn(e, Pn, In)
	};
}
var Bn = (e) => e?.["x-clicky-hoist"] === !0, Vn = (e) => Bn(e.nested.host) && Bn(e.nested.port), Hn = (e) => Vn(e) ? Object.keys(e.root).find((t) => {
	let n = e.root[t];
	return n?.["x-clicky-component"] === "k8s-url-selector" && n.readOnly !== !0;
}) : void 0, Un = (e) => e.root.name !== void 0 && e.root.name.readOnly !== !0 && e.root.namespace?.["x-clicky-component"] === Mn && e.root.namespace.readOnly !== !0, Wn = (e) => e.nested.kubeconfig !== void 0 && e.nested.kubecontext !== void 0;
function Gn(e) {
	return e.rootValue && e.onRootChange ? {
		rootValue: e.rootValue,
		onRootChange: e.onRootChange
	} : void 0;
}
function Kn(e) {
	return be(e.properties) ? e.properties : {};
}
function qn(e, t, n) {
	let r = { ...Kn(e.rootValue) };
	n ? r[t] = n : delete r[t], e.onRootChange({
		...e.rootValue,
		properties: r
	});
}
function Jn(e, t, n) {
	return {
		key: t,
		kind: "string",
		label: n.title ?? t,
		...n.description ? { description: n.description } : {},
		required: !1,
		schema: n,
		value: Kn(e.rootValue)[t],
		onChange: (n) => qn(e, t, typeof n == "string" ? n : "")
	};
}
function Yn(e) {
	return e ? `&namespace=${encodeURIComponent(e)}` : "";
}
function Xn({ apiBase: e, fetcher: t = Ln }) {
	let n = `${I(e)}/connections`;
	return {
		loadResources: (e, r) => t(`${n}/secrets?kind=${e}${Yn(r)}`),
		loadKeyPreview: (e, r, i) => t(`${n}/secrets/preview?kind=${e}&name=${encodeURIComponent(r)}${Yn(i)}`),
		loadHelmValues: (e, r) => t(`${n}/secrets/helm-values?name=${encodeURIComponent(e)}${Yn(r)}`),
		loadServiceAccounts: (e) => t(`${n}/secrets?kind=serviceaccount${Yn(e)}`),
		loadOnePasswordVaults: () => t(`${n}/secrets/onepassword/vaults`),
		loadOnePasswordItems: (e) => t(`${n}/secrets/onepassword/items?vault=${encodeURIComponent(e)}`),
		loadOnePasswordFields: (e, r) => t(`${n}/secrets/onepassword/fields?vault=${encodeURIComponent(e)}&item=${encodeURIComponent(r)}`),
		loadWorkloads: (e, r) => t(`${n}/workloads?namespace=${encodeURIComponent(e)}&kinds=${r.join(",")}`)
	};
}
function Zn({ apiBase: e, schema: t, fetcher: n = Ln, kubernetes: r = "form" }) {
	let i = zn(t), a = `${I(e)}/connections/namespaces`, o = (t) => Xn({
		apiBase: e,
		fetcher: (e) => n($e(e, t))
	}), s = A(t), c = (e) => {
		let t = Te(s, e).properties;
		return {
			root: t,
			nested: t.properties?.properties ?? {}
		};
	}, l = `${I(e)}/connections`, u = (e, t) => (0, X.createElement)(it, {
		field: e,
		context: t,
		base: l,
		fetcher: n
	}), d = (e, t) => {
		let n = Gn(t);
		if (!n || e.readOnly) return e;
		let r = c(n.rootValue);
		if (Bn(e.schema) && Vn(r)) {
			if (e.key === "port" || e.key === "host" && Hn(r)) return null;
			if (e.key === "host") return {
				...e,
				label: `${e.label}:${r.nested.port?.title ?? "Port"}`
			};
		}
		if (e.schema["x-clicky-component"] === "k8s-url-selector") return {
			...e,
			colSpan: "full"
		};
		if (Un(r)) {
			if (e.key === "namespace") return null;
			if (e.key === "name") return {
				...e,
				colSpan: "full"
			};
		}
		return e;
	}, f = (e, t) => (0, X.createElement)(et, {
		field: e,
		selection: Qe(t),
		fetcher: n,
		namespacesUrl: a
	}), p = (e) => (0, X.createElement)("span", { className: "text-sm font-medium" }, e), m = (e, t) => {
		let { kubeconfig: n, kubecontext: r } = t.nested;
		if (!n || !r) throw Error("connection kubernetes row needs kubeconfig and kubecontext");
		return (0, X.createElement)("div", {
			className: "grid grid-cols-1 gap-x-2 gap-y-1.5 sm:grid-cols-2",
			role: "group",
			"aria-label": "Kubernetes"
		}, p(n.title ?? "Kubeconfig"), p(r.title ?? "Kubecontext"), u(Jn(e, "kubeconfig", n), e), u(Jn(e, "kubecontext", r), e));
	}, h = (e, t) => {
		let { host: n, port: r } = t.nested;
		if (!n || !r) throw Error("connection Host:Port mode needs host and port");
		let i = Kn(e.rootValue), a = (e) => typeof i[e] == "string" ? i[e] : "", o = n.title ?? "Host";
		return {
			id: "host-port",
			label: o,
			icon: ue,
			active: a("host") !== "" || a("port") !== "",
			content: (0, X.createElement)("div", { className: "space-y-1" }, (0, X.createElement)(Ze, {
				host: (0, X.createElement)(j, {
					"aria-label": o,
					placeholder: o,
					...n.description ? { title: n.description } : {},
					value: a("host"),
					onChange: (t) => qn(e, "host", t)
				}),
				port: a("port"),
				portSchema: r,
				onPortChange: (t) => qn(e, "port", t)
			}), n.description ? (0, X.createElement)("p", { className: "text-xs text-muted-foreground" }, n.description) : null)
		};
	}, g = (e, t, n) => {
		let a = n ? Gn(n) : void 0, s = a ? c(a.rootValue) : void 0;
		if (a && s && !e.readOnly && r === "form" && e.key === "name" && n?.instancePath === "/name" && Wn(s)) {
			let r = g(e, t, {
				...n,
				instancePath: ""
			});
			return {
				label: (0, X.createElement)("div", { className: "flex flex-col gap-2" }, m(a, s), r.label),
				value: r.value
			};
		}
		if (a && s && e.key === "name" && Un(s)) {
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
				label: (0, X.createElement)("div", { className: "grid grid-cols-2 gap-2" }, t.label, p(n.label)),
				value: (0, X.createElement)("div", { className: "grid grid-cols-2 gap-2" }, t.value, f(n, a.rootValue))
			};
		}
		if (a && s && !e.readOnly && e.key === "host" && Bn(e.schema) && Vn(s)) {
			let e = Kn(a.rootValue).port;
			return {
				...t,
				value: (0, X.createElement)(Ze, {
					host: t.value,
					port: typeof e == "string" ? e : "",
					portSchema: s.nested.port ?? {},
					onPortChange: (e) => qn(a, "port", e)
				})
			};
		}
		if (e.key === "properties" && e.schema.properties?.kubeconfig && e.schema.properties?.kubecontext) {
			let { kubeconfig: t, kubecontext: i, ...o } = e.schema.properties, c = !e.readOnly && a && s && Wn(s), l = Object.fromEntries(Object.entries(o).filter(([, e]) => e["x-clicky-hoist"] !== !0)), u = (t, r) => (0, X.createElement)("section", {
				className: "space-y-2",
				"aria-label": t
			}, (0, X.createElement)("h3", { className: "text-sm font-medium border-b pb-2" }, t), (0, X.createElement)(F, {
				schema: r,
				value: e.value ?? {},
				onChange: e.onChange,
				...n?.rootValue ? { rootValue: n.rootValue } : {},
				...n?.onRootChange ? { onRootChange: n.onRootChange } : {},
				...n?.instancePath ? { instancePath: n.instancePath } : {},
				readOnly: e.readOnly === !0,
				post: [g],
				showPreferencesMenu: !1
			}));
			return {
				label: null,
				value: (0, X.createElement)("div", { className: "space-y-4" }, r === "external" || c ? null : u("Kubernetes resolution", {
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
		let l = Qe(n?.rootValue), d = e.schema["x-clicky-component"];
		if (!e.readOnly && (d === "k8s-context-selector" || d === "k8s-kubeconfig-selector")) return {
			...t,
			value: u(e, n ?? {})
		};
		if (!e.readOnly && (d === "k8s-secret-selector" || d === "k8s-url-selector")) {
			let r = a && s && e.key === Hn(s) ? h(a, s) : void 0;
			return {
				...t,
				value: (0, X.createElement)(jn, {
					field: e,
					createLoaders: o,
					selection: l,
					namespace: typeof n?.rootValue?.namespace == "string" ? n.rootValue.namespace : "",
					endpointExtraMode: r,
					...i
				})
			};
		}
		return e.readOnly || e.schema["x-clicky-component"] !== Mn ? t : {
			label: t.label,
			value: f(e, n?.rootValue ?? {})
		};
	};
	return {
		pre: [d],
		post: [g]
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionFormSupport.js
var Qn = T(), $n = "rounded-md border border-destructive/40 bg-destructive/5 p-3 text-sm text-destructive";
function er(e) {
	return e instanceof Error ? e.message : String(e);
}
function tr(e) {
	return (0, Qn.useQuery)({
		queryKey: ["entity-schema", Xe.path],
		queryFn: async () => await e.getSchema(Xe.path) ?? null,
		staleTime: 3e5,
		retry: 0
	});
}
function nr({ apiBase: e, schema: t, host: n, fetcher: r, kubernetes: i }) {
	let a = (0, X.useMemo)(() => {
		if (!t) return {};
		try {
			return { extensions: Zn({
				apiBase: e,
				schema: t,
				...r ? { fetcher: r } : {},
				...i ? { kubernetes: i } : {}
			}) };
		} catch (e) {
			return { error: er(e) };
		}
	}, [
		e,
		t,
		r,
		i
	]);
	return {
		extensions: (0, X.useMemo)(() => Ye(Je(a.extensions, n)), [a.extensions, n]),
		...a.error ? { error: a.error } : {}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/ConnectionFormDialog.js
function rr({ apiBase: e, client: t, action: n, lockedValues: r, initialValue: i, title: a, submitLabel: o, extensions: s, footerActions: c, notice: l, hiddenKeys: u, submitBlocker: d, onClose: f, onSaved: p }) {
	return /* @__PURE__ */ (0, Z.jsx)(ge, {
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
		renderLayout: (e) => /* @__PURE__ */ (0, Z.jsx)(g, {
			open: !0,
			onClose: f,
			confirmClose: e.dirty === !0,
			title: typeof a == "function" ? a(e) : a,
			size: "2xl",
			footer: e.footer,
			children: /* @__PURE__ */ (0, Z.jsxs)("div", {
				className: "space-y-4",
				children: [e.body, l]
			})
		}),
		fallback: /* @__PURE__ */ (0, Z.jsx)("div", {
			className: $n,
			children: `GET ${e}/connection served no connection JSON Schema (Accept: application/schema+json).`
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionActionTypes.js
async function ir({ apiBase: e, action: t, value: n }) {
	let r = await fetch(`${I(e)}/connection/${t}`, {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify(n)
	});
	if (!r.ok) throw Error(await r.text() || `${r.status} ${r.statusText}`);
	return r.json();
}
function ar(e) {
	return e < 1 ? "<1 ms" : e < 1e3 ? `${Math.round(e)} ms` : `${(e / 1e3).toFixed(+(e < 1e4))} s`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionErrorView.js
function or({ message: e }) {
	return /* @__PURE__ */ (0, Z.jsx)("div", {
		className: "whitespace-pre-wrap break-words text-destructive",
		children: e
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionResolveView.js
function sr({ resolved: e }) {
	let t = [], n = (e, n) => {
		n && t.push([e, n]);
	};
	n("URL", e.url), n("Username", e.username), n("Password", e.password), n("Certificate", e.certificate);
	for (let [t, r] of Object.entries(e.properties ?? {})) n(t, r);
	return t.length === 0 ? /* @__PURE__ */ (0, Z.jsx)("div", {
		className: "text-muted-foreground",
		children: "Nothing to resolve."
	}) : /* @__PURE__ */ (0, Z.jsxs)("div", {
		className: "space-y-2",
		children: [/* @__PURE__ */ (0, Z.jsx)("div", {
			className: "font-medium",
			children: "Resolved values"
		}), /* @__PURE__ */ (0, Z.jsx)("dl", {
			className: "space-y-1",
			children: t.map(([e, t]) => /* @__PURE__ */ (0, Z.jsxs)("div", {
				className: "grid grid-cols-[7rem_1fr] gap-2",
				children: [/* @__PURE__ */ (0, Z.jsx)("dt", {
					className: "text-muted-foreground",
					children: e
				}), /* @__PURE__ */ (0, Z.jsx)("dd", {
					className: "break-all font-mono text-xs",
					children: t
				})]
			}, e))
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionTestView.js
function cr({ result: e }) {
	return /* @__PURE__ */ (0, Z.jsxs)("div", {
		className: "space-y-1",
		children: [
			/* @__PURE__ */ (0, Z.jsx)("div", {
				className: "font-medium",
				children: "Connection test"
			}),
			/* @__PURE__ */ (0, Z.jsx)("div", {
				className: "whitespace-pre-wrap break-words text-muted-foreground",
				children: e.message
			}),
			e.url && /* @__PURE__ */ (0, Z.jsx)("div", {
				className: "break-all font-mono text-xs text-muted-foreground",
				children: e.url
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionActionStatus.js
function lr({ outcome: e }) {
	let t = "error" in e || e.action === "test" && !e.result.ok, n = t ? "Failed" : e.action === "test" ? "Reachable" : "Resolved", r = "error" in e ? /* @__PURE__ */ (0, Z.jsx)(or, { message: e.error }) : e.action === "test" ? /* @__PURE__ */ (0, Z.jsx)(cr, { result: e.result }) : /* @__PURE__ */ (0, Z.jsx)(sr, { resolved: e.resolved }), i = /* @__PURE__ */ (0, Z.jsxs)("button", {
		type: "button",
		className: t ? "inline-flex items-center gap-1.5 text-sm font-medium text-destructive" : "inline-flex items-center gap-1.5 text-sm font-medium text-emerald-600",
		"aria-label": `${n} in ${ar(e.elapsedMs)}; show details`,
		children: [
			t ? /* @__PURE__ */ (0, Z.jsx)(O, {
				size: 16,
				className: "text-destructive"
			}) : /* @__PURE__ */ (0, Z.jsx)(S, {
				size: 16,
				className: "text-emerald-600"
			}),
			/* @__PURE__ */ (0, Z.jsx)("span", { children: n }),
			/* @__PURE__ */ (0, Z.jsxs)("span", {
				className: "font-normal text-muted-foreground",
				children: ["· ", ar(e.elapsedMs)]
			})
		]
	});
	return /* @__PURE__ */ (0, Z.jsx)(v, {
		trigger: i,
		placement: "top",
		delay: 120,
		cardClassName: "w-96 whitespace-normal p-3 text-sm",
		children: r
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/connections/connectionTestButton.js
function ur({ apiBase: e, value: t, canSubmit: n }) {
	let [r, i] = (0, X.useState)(null), [a, o] = (0, X.useState)(null), s = a && a.forValue === t ? a.outcome : null, c = async (n) => {
		let r = t;
		i(n), o(null);
		let a = performance.now();
		try {
			let i = await ir({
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
	return /* @__PURE__ */ (0, Z.jsxs)("div", {
		className: "flex items-center gap-3",
		"aria-live": "polite",
		children: [s && /* @__PURE__ */ (0, Z.jsx)(lr, { outcome: s }), /* @__PURE__ */ (0, Z.jsx)(ce, {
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
function dr({ apiBase: e, type: t, initialValue: n, existing: r, fetcher: i = Ln, onClose: a, onCreated: o }) {
	let s = (0, X.useMemo)(() => M({ baseUrl: e }), [e]), c = tr(s), { extensions: l, error: u } = nr({
		apiBase: e,
		schema: c.data,
		fetcher: i
	}), d = (0, X.useMemo)(() => c.data ? E(c.data) : void 0, [c.data]), f = (0, X.useMemo)(() => ({
		...t ? { type: t } : {},
		...n
	}), [t, n]), p = (0, X.useMemo)(() => new Set(r), [r]), m = (0, X.useCallback)((e) => {
		let t = typeof e.name == "string" ? e.name.trim() : "", n = typeof e.namespace == "string" ? e.namespace : "";
		if (t && p.has(N({
			name: t,
			namespace: n
		}))) return `A connection named “${t}” already exists in ${n || "the default namespace"}.`;
	}, [p]), h = (0, X.useCallback)((t) => {
		let n = t.parsed;
		if (!be(n) || typeof n.name != "string" || n.name === "") throw Error(`POST ${e}/connection did not return the created connection (expected an object with a name)`);
		o(N({
			name: n.name,
			...typeof n.namespace == "string" ? { namespace: n.namespace } : {}
		}));
	}, [e, o]);
	return u ? /* @__PURE__ */ (0, Z.jsx)(g, {
		open: !0,
		onClose: a,
		title: "New connection",
		size: "2xl",
		children: /* @__PURE__ */ (0, Z.jsx)("div", {
			className: $n,
			children: u
		})
	}) : /* @__PURE__ */ (0, Z.jsx)(rr, {
		apiBase: e,
		client: s,
		action: Xe,
		initialValue: f,
		submitLabel: "Create and select",
		extensions: l,
		...t ? { hiddenKeys: ["type"] } : {},
		submitBlocker: m,
		footerActions: ({ value: t, canSubmit: n }) => /* @__PURE__ */ (0, Z.jsx)(ur, {
			apiBase: e,
			value: t,
			canSubmit: n
		}),
		title: ({ value: e }) => {
			let t = typeof e?.type == "string" && e.type ? e.type : void 0;
			return /* @__PURE__ */ (0, Z.jsxs)("span", {
				className: "flex items-center gap-2",
				children: [t && /* @__PURE__ */ (0, Z.jsx)(C, {
					name: d?.icons[t] ?? t,
					className: "text-base"
				}), t ? `New ${P(t, d?.labels)} connection` : "New connection"]
			});
		},
		onClose: a,
		onSaved: h
	});
}
export { dr as CreateConnectionDialog, yt as n, _t as t };
