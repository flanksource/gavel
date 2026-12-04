import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { t as n } from "./jsx-runtime-C0KsAkZQ.js";
import { n as r, r as i } from "./UiClose-BzvHrl_N.js";
import { B as a, H as o, V as s } from "./duration-i9IBz6e8.js";
import { o as c, t as l } from "./button-n0Hr0htD.js";
import { Bt as u, D as d, Et as f, I as p, It as m, Lt as h, M as g, Mt as _, Nt as v, O as y, P as b, Rt as x, Vt as S, ct as C, ft as w, jt as T, kt as ee, qt as E, rt as D, zt as O } from "./Tabs-CEM8BBl5.js";
import { c as k, i as A, n as j, s as M, u as N } from "./SegmentedControl-DrPy82tQ.js";
import { a as P, l as te, n as F, o as I } from "./floating-ui.react-dom-BpazWK08.js";
import { t as L } from "./jsonPathTree-BKrRV6sN.js";
import { B as R } from "./Callout-CL0N7qa0.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/expressions/playground/hostEvaluation.js
var z = /* @__PURE__ */ e(t(), 1), B = /* @__PURE__ */ e(n(), 1);
function V(e) {
	return {
		result: "",
		durationMs: 0,
		error: { message: e }
	};
}
function H(e) {
	if (e.trim() === "") return { error: "The input is empty. Add a YAML or JSON document for the expression to run against." };
	try {
		return { value: C(e) };
	} catch (e) {
		return { error: `The input is not valid YAML or JSON: ${e.message}` };
	}
}
function U(e) {
	return e == null ? "" : typeof e == "string" ? e : typeof e == "object" ? JSON.stringify(e) : String(e);
}
function W(e, t) {
	return e.map((e, n) => ({
		id: String(n),
		label: t?.(e, n) ?? `row ${n + 1}`,
		input: JSON.stringify(e, null, 2)
	}));
}
function G(e) {
	return e[0]?.input ?? "{}";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/expressions/playground/LazyEmbeddedPlayground.js
var K = (0, z.lazy)(() => import("./EmbeddedPlayground-D5Zkye6-.js").then((e) => ({ default: e.EmbeddedPlayground })));
function q(e) {
	return /* @__PURE__ */ (0, B.jsx)(z.Suspense, {
		fallback: /* @__PURE__ */ (0, B.jsxs)("div", {
			className: "flex h-full items-center justify-center p-8 text-sm text-muted-foreground",
			children: [/* @__PURE__ */ (0, B.jsx)(i, {
				icon: a,
				className: "mr-2 animate-spin"
			}), "Loading editor"]
		}),
		children: /* @__PURE__ */ (0, B.jsx)(K, { ...e })
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/jsonPathPlaygroundEvaluator.js
function J(e) {
	return e === null ? "null" : Array.isArray(e) ? "array" : typeof e;
}
function Y({ evaluate: e, root: t, onEvaluated: n }) {
	return async ({ source: r, input: i = "" }) => {
		if (!e) return V("This field has no JSONPath evaluator, so a path can be picked from the object graph but not previewed.");
		let a = H(i);
		if ("error" in a) return V(a.error);
		let o = t(), s = performance.now(), c;
		try {
			c = await e({
				jsonpath: r,
				...o === void 0 ? {} : { source: o },
				row: a.value
			});
		} catch (e) {
			return V(`The JSONPath evaluator failed: ${e.message}`);
		}
		let l = performance.now() - s;
		if (n?.(c), c.error) return {
			...V(c.error),
			durationMs: l
		};
		if (c.count === 0) return {
			result: "",
			durationMs: l
		};
		let u = c.count === 1 ? c.matches[0] : c.matches;
		return {
			result: U(u),
			value: u,
			type: J(u),
			durationMs: l
		};
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/JSONPathPlayground.js
function ne(e) {
	return e.open ? /* @__PURE__ */ (0, B.jsx)(re, { ...e }) : null;
}
function re({ onClose: e, rows: t, value: n, onCommit: r, assignsRoot: i, source: a, evaluate: o, title: s = "JSONPath playground" }) {
	let [c, u] = (0, z.useState)(n), [d, f] = (0, z.useState)(null), [p, m] = (0, z.useState)(null), h = d ? d.root : a, g = h !== void 0 && h !== a && !i, _ = (0, z.useRef)(h);
	_.current = h;
	let v = (0, z.useMemo)(() => W(t), [t]), y = G(v), b = (0, z.useMemo)(() => Y({
		evaluate: o,
		root: () => _.current,
		onEvaluated: (e) => m(e.error ? null : e)
	}), [o]), x = (0, z.useCallback)((e, t) => (f({ root: t.root }), t.path), []);
	return /* @__PURE__ */ (0, B.jsx)(j, {
		open: !0,
		onClose: e,
		title: s,
		size: "full",
		scrollBody: !1,
		className: "h-[85vh]",
		footer: /* @__PURE__ */ (0, B.jsxs)("div", {
			className: "flex items-center justify-end gap-2",
			children: [/* @__PURE__ */ (0, B.jsx)(l, {
				variant: "outline",
				onClick: e,
				children: "Cancel"
			}), /* @__PURE__ */ (0, B.jsx)(l, {
				onClick: () => {
					r(c, h === void 0 ? {} : { root: h }), e();
				},
				disabled: c.trim() === "",
				children: "Apply"
			})]
		}),
		children: /* @__PURE__ */ (0, B.jsxs)("div", {
			className: "flex h-full min-h-0 flex-col gap-2",
			children: [
				t.length === 0 && /* @__PURE__ */ (0, B.jsxs)("p", {
					className: "shrink-0 text-xs text-muted-foreground",
					children: [
						"Nothing sampled yet — the input starts as ",
						"{}",
						". Run a sample to browse a real row."
					]
				}),
				h !== void 0 && /* @__PURE__ */ (0, B.jsx)(ie, {
					root: h,
					source: a,
					assignsRoot: i,
					pending: g
				}),
				o && p && /* @__PURE__ */ (0, B.jsx)(X, { result: p }),
				/* @__PURE__ */ (0, B.jsx)("div", {
					className: "min-h-0 flex-1 overflow-hidden rounded-md border border-border",
					children: /* @__PURE__ */ (0, B.jsx)(q, {
						language: "jsonpath",
						source: n,
						input: y,
						onSourceChange: u,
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
function ie({ root: e, source: t, assignsRoot: n, pending: a }) {
	return /* @__PURE__ */ (0, B.jsxs)("p", {
		className: c("flex shrink-0 items-start gap-1.5 rounded-md border px-2 py-1.5 text-xs text-foreground", a ? "border-amber-600/40 bg-amber-500/10" : "border-border bg-muted/40"),
		children: [/* @__PURE__ */ (0, B.jsx)(i, {
			icon: a ? r : R,
			className: c("mt-0.5 shrink-0", a ? "text-amber-600" : "text-muted-foreground")
		}), /* @__PURE__ */ (0, B.jsxs)("span", { children: [
			"This path is rooted inside ",
			/* @__PURE__ */ (0, B.jsx)("code", {
				className: "font-mono",
				children: e
			}),
			", a column holding JSON as text.",
			" ",
			e === t ? /* @__PURE__ */ (0, B.jsxs)(B.Fragment, { children: [
				"That is already the column's ",
				/* @__PURE__ */ (0, B.jsx)("code", {
					className: "font-mono",
					children: "Source"
				}),
				"."
			] }) : n ? /* @__PURE__ */ (0, B.jsxs)(B.Fragment, { children: [
				"Applying it sets the column's ",
				/* @__PURE__ */ (0, B.jsx)("code", {
					className: "font-mono",
					children: "Source"
				}),
				" to",
				" ",
				/* @__PURE__ */ (0, B.jsx)("code", {
					className: "font-mono",
					children: e
				}),
				"."
			] }) : /* @__PURE__ */ (0, B.jsxs)(B.Fragment, { children: [
				"The column's ",
				/* @__PURE__ */ (0, B.jsx)("code", {
					className: "font-mono",
					children: "Source"
				}),
				" must be set to",
				" ",
				/* @__PURE__ */ (0, B.jsx)("code", {
					className: "font-mono",
					children: e
				}),
				" for it to resolve."
			] })
		] })]
	});
}
function X({ result: e }) {
	return /* @__PURE__ */ (0, B.jsxs)("div", {
		className: "flex shrink-0 flex-wrap items-center gap-x-3 gap-y-1 text-xs",
		children: [/* @__PURE__ */ (0, B.jsx)("span", {
			className: c(e.count === 0 && "text-muted-foreground"),
			children: `${e.count} match${e.count === 1 ? "" : "es"}`
		}), /* @__PURE__ */ (0, B.jsx)("span", {
			className: "text-muted-foreground",
			children: e.filterField ? /* @__PURE__ */ (0, B.jsxs)(B.Fragment, { children: ["Filterable as ", /* @__PURE__ */ (0, B.jsx)("code", {
				className: "font-mono text-foreground",
				children: e.filterField
			})] }) : "Selects a set — not filterable unless the column declares filter.field"
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/JSONPathField.js
function Z({ json: e, value: t, onChange: n, isSelectable: r, getPath: a, pickerLabel: c, rows: l, evaluate: u, onSelectPath: d, source: f, disabled: p, className: m, "aria-label": h, ...g }) {
	let [_, v] = (0, z.useState)(!1), y = (0, z.useMemo)(() => e === void 0 ? [] : [L(e, "$", 0)], [e]), b = (0, z.useMemo)(() => l ?? (e === void 0 ? [] : [e]), [l, e]), x = c ?? `Browse ${h ?? "JSONPath"} JSON paths`, C = !!p || e === void 0, w = d ?? ((e) => n(e));
	return /* @__PURE__ */ (0, B.jsxs)(B.Fragment, { children: [/* @__PURE__ */ (0, B.jsx)(D, {
		className: "w-full",
		roots: y,
		getKey: (e) => e.key,
		getChildren: (e) => e.children,
		getSearchText: (e) => `${e.path} ${e.summary}`,
		defaultOpen: (e, t) => t < 2,
		...r ? { isSelectable: r } : {},
		disabled: C,
		onSelect: (e) => n(a?.(e) ?? e.path),
		renderFooter: ({ close: e }) => /* @__PURE__ */ (0, B.jsxs)("button", {
			type: "button",
			onClick: () => {
				e(), v(!0);
			},
			className: "flex w-full items-center gap-2 px-3 py-2 text-left text-xs text-muted-foreground hover:bg-accent hover:text-accent-foreground",
			children: [/* @__PURE__ */ (0, B.jsx)(i, {
				icon: A,
				className: "text-xs"
			}), "Open playground…"]
		}),
		renderRow: ({ node: e }) => /* @__PURE__ */ (0, B.jsxs)("span", {
			className: "flex min-w-0 flex-1 items-center gap-density-2 font-mono text-xs",
			children: [/* @__PURE__ */ (0, B.jsx)("span", {
				className: "shrink-0 text-primary",
				children: e.path
			}), /* @__PURE__ */ (0, B.jsx)("span", {
				className: "truncate text-muted-foreground",
				title: e.summary,
				children: e.summary
			})]
		}),
		renderTrigger: ({ open: e, triggerRef: r, toggle: i }) => /* @__PURE__ */ (0, B.jsx)(o, {
			...g,
			...p === void 0 ? {} : { disabled: p },
			"aria-label": h,
			className: m,
			value: t,
			onChange: n,
			suffix: /* @__PURE__ */ (0, B.jsx)(S, {
				ref: r,
				icon: s,
				label: x,
				disabled: C,
				"aria-haspopup": "tree",
				"aria-expanded": e,
				onClick: i
			})
		})
	}), _ && /* @__PURE__ */ (0, B.jsx)(ne, {
		open: !0,
		onClose: () => v(!1),
		rows: b,
		value: t,
		onCommit: w,
		assignsRoot: d !== void 0,
		...f ? { source: f } : {},
		...u ? { evaluate: u } : {},
		title: `${h ?? "JSONPath"} playground`
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiEdit.js
var Q = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, B.jsx)("svg", {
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
		d: "m225.9 74.78l-44.69-44.69a14 14 0 0 0-19.8 0L38.1 153.41a13.94 13.94 0 0 0-4.1 9.9V208a14 14 0 0 0 14 14h44.69a13.94 13.94 0 0 0 9.9-4.1L225.9 94.58a14 14 0 0 0 0-19.8M94.1 209.41a2 2 0 0 1-1.41.59H48a2 2 0 0 1-2-2v-44.69a2 2 0 0 1 .59-1.41L136 72.48L183.51 120ZM217.41 86.1L192 111.51L144.49 64l25.41-25.42a2 2 0 0 1 2.83 0l44.68 44.69a2 2 0 0 1 0 2.83"
	})
}), {
	__source: "ph:pencil-simple-light",
	__viewBox: "0 0 256 256",
	__group: "forms-editing",
	__consumerName: "edit",
	displayName: "UiEdit"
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
		d: "m227.31 73.37l-44.68-44.69a16 16 0 0 0-22.63 0L36.69 152A15.86 15.86 0 0 0 32 163.31V208a16 16 0 0 0 16 16h44.69a15.86 15.86 0 0 0 11.31-4.69L227.31 96a16 16 0 0 0 0-22.63M192 108.68L147.31 64l24-24L216 84.68Z"
	})
}), {
	__source: "ph:pencil-simple-fill",
	__viewBox: "0 0 256 256",
	__group: "forms-editing",
	__consumerName: "edit",
	displayName: "UiEditFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/icon-menu-picker.js
function ae({ value: e, onChange: t, options: n, ariaLabel: r, triggerTitle: a, footer: o, showLabel: s, className: d, triggerClassName: p, menuClassName: g }, y) {
	let [b, C] = (0, z.useState)(!1), w = k(), [D, A] = (0, z.useState)(null), j = (0, z.useRef)([]), L = (0, z.useRef)(n.map((e) => e.label));
	L.current = n.map((e) => e.label);
	let R = (0, z.useMemo)(() => n.findIndex((t) => t.value === e), [n, e]), { refs: V, floatingStyles: H, context: U } = v({
		open: b,
		onOpenChange: C,
		placement: "bottom-start",
		whileElementsMounted: te,
		middleware: [
			P(6),
			F({ padding: 8 }),
			I({ padding: 8 })
		]
	}), W = T(U), G = _(U, { escapeKey: !1 }), K = O(U, { role: "menu" }), q = h(U, {
		listRef: j,
		activeIndex: D,
		selectedIndex: R,
		onNavigate: A,
		loop: !0
	}), J = u(U, {
		listRef: L,
		activeIndex: D,
		onMatch: A
	}), { getReferenceProps: Y, getFloatingProps: ne, getItemProps: re } = m([
		W,
		G,
		K,
		q,
		J
	]);
	M(b, () => {
		C(!1), V.domReference.current instanceof HTMLElement && V.domReference.current.focus();
	});
	let ie = x([V.setReference, y]), X = (e) => {
		t(e), C(!1);
	}, Z = n[R];
	if (!Z) throw Error(`IconMenuPicker: value "${e}" not found in options for ${r}`);
	let Q = a ?? `${r}: ${Z.label}`;
	return /* @__PURE__ */ (0, B.jsxs)("div", {
		ref: ie,
		className: c("relative inline-flex", s && "w-full", d),
		children: [s ? /* @__PURE__ */ (0, B.jsxs)(l, {
			type: "button",
			variant: "ghost",
			size: "default",
			"aria-label": r,
			"aria-haspopup": "menu",
			"aria-expanded": b,
			title: Q,
			className: c("w-full justify-start text-muted-foreground hover:text-foreground", p),
			...Y(),
			children: [
				/* @__PURE__ */ (0, B.jsx)(i, {
					icon: Z.icon,
					className: "shrink-0 text-foreground"
				}),
				/* @__PURE__ */ (0, B.jsx)("span", {
					className: "min-w-0 flex-1 truncate text-left capitalize",
					children: `${r}: ${Z.label}`
				}),
				/* @__PURE__ */ (0, B.jsx)(i, {
					icon: E,
					className: "shrink-0 text-muted-foreground"
				})
			]
		}) : /* @__PURE__ */ (0, B.jsx)(S, {
			icon: Z.icon,
			label: r,
			title: Q,
			"aria-haspopup": "menu",
			"aria-expanded": b,
			className: p,
			...Y()
		}), b && /* @__PURE__ */ (0, B.jsx)(ee, { children: /* @__PURE__ */ (0, B.jsx)(f, {
			context: U,
			modal: !1,
			initialFocus: R,
			children: /* @__PURE__ */ (0, B.jsxs)("div", {
				ref: V.setFloating,
				role: "menu",
				"aria-label": r,
				style: {
					...H,
					zIndex: w
				},
				className: c("min-w-[12rem] rounded-md border border-border bg-popover p-1 text-popover-foreground shadow-lg shadow-black/5", g),
				...ne(),
				children: [n.map((t, n) => {
					let r = t.value === e;
					return /* @__PURE__ */ (0, B.jsxs)("button", {
						ref: (e) => {
							j.current[n] = e;
						},
						type: "button",
						role: "menuitemradio",
						"aria-checked": r,
						tabIndex: n === D ? 0 : -1,
						className: c("flex w-full items-center gap-2 rounded-sm px-2 py-1.5 text-left text-sm transition-colors", "hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:text-accent-foreground focus:outline-none", r && "text-foreground"),
						...re({
							onClick: () => X(t.value),
							onKeyDown: (e) => {
								(e.key === "Enter" || e.key === " ") && (e.preventDefault(), X(t.value));
							}
						}),
						children: [
							/* @__PURE__ */ (0, B.jsx)(i, {
								icon: t.icon,
								className: "shrink-0 text-muted-foreground"
							}),
							/* @__PURE__ */ (0, B.jsx)("span", {
								className: "min-w-0 flex-1 truncate capitalize",
								children: t.label
							}),
							r ? /* @__PURE__ */ (0, B.jsx)(i, {
								icon: N,
								className: "shrink-0 text-foreground"
							}) : /* @__PURE__ */ (0, B.jsx)("span", {
								className: "inline-block size-4 shrink-0",
								"aria-hidden": !0
							})
						]
					}, t.value);
				}), o ? /* @__PURE__ */ (0, B.jsx)("div", {
					className: "mt-1 border-t border-border/60 px-2 py-1.5 text-[11px] text-muted-foreground",
					children: o
				}) : null]
			})
		}) })]
	});
}
var oe = (0, z.forwardRef)(ae);
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/OnePasswordSelector.model.js
function se(e) {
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
function ce(e) {
	if (!e.vault || !e.item || !e.field) return "";
	let t = e.field.split("/").map(encodeURIComponent).join("/");
	return `op://${encodeURIComponent(e.vault)}/${encodeURIComponent(e.item)}/${t}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/OnePasswordSelector.js
var le = {
	vault: "",
	item: "",
	field: ""
};
function ue(e) {
	return e instanceof Error ? e.message : String(e);
}
function de(e, t) {
	return e.find((e) => e.id === t || e.name === t)?.id;
}
function fe(e, t) {
	return e.find((e) => e.id === t || e.name === t)?.name ?? t;
}
function pe(e) {
	return e.map((e) => ({
		value: e.id,
		label: e.name
	}));
}
function me({ value: e, onChange: t, loadVaults: n, loadItems: r, loadFields: i, allowCustomValue: a = !0 }) {
	let [o, s] = (0, z.useState)(() => se(e) ?? le), [c, l] = (0, z.useState)([]), [u, d] = (0, z.useState)([]), [f, p] = (0, z.useState)([]), [m, h] = (0, z.useState)({
		vaults: !0,
		items: !1,
		fields: !1
	}), [g, _] = (0, z.useState)("");
	(0, z.useEffect)(() => {
		s(se(e) ?? le);
	}, [e]), (0, z.useEffect)(() => {
		let e = !0;
		return h((e) => ({
			...e,
			vaults: !0
		})), n().then((t) => {
			e && l(t);
		}).catch((t) => {
			e && _(ue(t));
		}).finally(() => {
			e && h((e) => ({
				...e,
				vaults: !1
			}));
		}), () => {
			e = !1;
		};
	}, [n]);
	let v = (0, z.useMemo)(() => de(c, o.vault), [o.vault, c]);
	(0, z.useEffect)(() => {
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
			e && _(ue(t));
		}).finally(() => {
			e && h((e) => ({
				...e,
				items: !1
			}));
		}), () => {
			e = !1;
		};
	}, [r, v]);
	let y = (0, z.useMemo)(() => de(u, o.item), [u, o.item]);
	(0, z.useEffect)(() => {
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
			e && _(ue(t));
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
	let b = (0, z.useMemo)(() => f.map((e) => ({
		value: e.id,
		label: e.label,
		...e.section ? { group: e.section } : {}
	})), [f]);
	return /* @__PURE__ */ (0, B.jsxs)("div", {
		className: "space-y-2",
		children: [/* @__PURE__ */ (0, B.jsxs)("div", {
			className: "grid gap-2 md:grid-cols-3",
			children: [
				/* @__PURE__ */ (0, B.jsx)(w, {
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
					options: pe(c),
					loading: m.vaults,
					allowCustomValue: a
				}),
				/* @__PURE__ */ (0, B.jsx)(w, {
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
					options: pe(u),
					loading: m.items,
					allowCustomValue: a
				}),
				/* @__PURE__ */ (0, B.jsx)(w, {
					ariaLabel: "1Password field",
					placeholder: "Field",
					value: o.field,
					onChange: (e) => {
						_(""), s((t) => ({
							...t,
							field: e
						})), t(f.find((t) => t.id === e)?.reference ?? ce({
							vault: fe(c, o.vault),
							item: fe(u, o.item),
							field: e
						}));
					},
					options: b,
					loading: m.fields,
					allowCustomValue: a
				})
			]
		}), g && /* @__PURE__ */ (0, B.jsx)("p", {
			role: "alert",
			className: "text-sm text-destructive",
			children: g
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/SecretKeySelector.js
var he = [
	"secret",
	"configmap",
	"value"
], $ = "max-w-full min-w-0 shrink", ge = `${$} basis-40 grow-0`, _e = `${$} w-full basis-auto grow-0 @min-[22rem]/secret:basis-40`, ve = `${$} w-full basis-auto grow @min-[22rem]/secret:basis-72`, ye = `${$} basis-64 grow`;
function be({ value: e, onChange: t, loadResources: n, loadKeyPreview: r, loadHelmValues: i, loadServiceAccounts: a, onePassword: o, sources: s, allowLiteral: l = !0, strict: u = !1, className: d }) {
	let f = e?.kind, p = (0, z.useMemo)(() => {
		let e = s ?? (l ? he : ["secret", "configmap"]);
		return f && !e.includes(f) ? [f, ...e] : e;
	}, [
		s,
		l,
		f
	]), m = e?.kind ?? p[0] ?? "secret", h = m === "secret" || m === "configmap" || m === "helm", g = m === "serviceaccount", _ = m === "onepassword", v = m === "value", y = h ? m : "secret", b = e && (e.kind === "serviceaccount" || Se(e)) ? e.name : "", x = e && Se(e) ? e.key : "", S = e && e.kind === "value" ? e.value : "", C = e && e.kind === "onepassword" ? e.ref : "", [T, ee] = (0, z.useState)([]), [E, D] = (0, z.useState)(!1), [O, k] = (0, z.useState)([]), [A, j] = (0, z.useState)(!1);
	(0, z.useEffect)(() => {
		let e = h && n ? () => n(y) : g && a ? a : null;
		if (!e) {
			ee([]);
			return;
		}
		let t = !1;
		return D(!0), e().then((e) => !t && ee(e)).finally(() => !t && D(!1)), () => {
			t = !0;
		};
	}, [
		n,
		a,
		y,
		h,
		g
	]), (0, z.useEffect)(() => {
		if (!h || !b || !r) {
			k([]);
			return;
		}
		let e = !1;
		return j(!0), r(y, b).then((t) => !e && k(t)).catch(() => !e && k([])).finally(() => !e && j(!1)), () => {
			e = !0;
		};
	}, [
		r,
		y,
		b,
		h
	]);
	let [M, N] = (0, z.useState)(), [P, te] = (0, z.useState)();
	(0, z.useEffect)(() => {
		if (N(void 0), te(void 0), m !== "helm" || !b || !i) return;
		let e = !1;
		return i(b).then((t) => !e && N(t)).catch((t) => !e && te(t instanceof Error ? t.message : String(t))), () => {
			e = !0;
		};
	}, [
		i,
		m,
		b
	]);
	let F = (0, z.useMemo)(() => T.map((e) => ({
		value: e.name,
		label: e.name
	})), [T]), I = (0, z.useMemo)(() => T.find((e) => e.name === b), [T, b]), L = (0, z.useMemo)(() => Ee(I?.keys ?? [], O, x), [
		I,
		x,
		O
	]), R = u && (h && !!n || g && !!a) && !!b && !E && !I, V = u && h && !!x && !!I && !E && !(I.keys ?? []).includes(x), H = (e) => {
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
	}, U = (e) => t(g ? e ? {
		kind: "serviceaccount",
		name: e
	} : void 0 : e ? {
		kind: y,
		name: e,
		key: x
	} : void 0), W = (e) => b ? t({
		kind: y,
		name: b,
		key: e
	}) : void 0, G = (e) => t({
		kind: "value",
		value: e
	}), K = (e) => t({
		kind: "onepassword",
		ref: e
	}), q = (0, z.useMemo)(() => p.map((e) => ({
		value: e,
		label: Te[e],
		icon: (0, z.createElement)(we[e], { className: "size-4" })
	})), [p]), J = (0, z.useMemo)(() => p.map((e) => ({
		value: e,
		label: Te[e],
		icon: we[e]
	})), [p]);
	return /* @__PURE__ */ (0, B.jsx)("div", {
		"data-slot": "secret-key-selector",
		className: c("@container/secret w-full min-w-0", d),
		children: /* @__PURE__ */ (0, B.jsxs)("div", {
			className: "flex w-full max-w-full min-w-0 flex-nowrap items-center gap-2",
			"data-slot": "secret-fields",
			children: [
				/* @__PURE__ */ (0, B.jsx)("div", {
					className: c(ge, "@max-md:hidden"),
					"data-slot": "secret-source-combobox",
					children: /* @__PURE__ */ (0, B.jsx)(w, {
						ariaLabel: "Secret value source",
						options: q,
						value: m,
						onChange: (e) => H(e),
						allowCustomValue: !1,
						required: !0
					})
				}),
				/* @__PURE__ */ (0, B.jsx)("div", {
					className: "hidden shrink-0 @max-md:!block",
					"data-slot": "secret-source-menu",
					children: /* @__PURE__ */ (0, B.jsx)(oe, {
						value: m,
						onChange: H,
						options: J,
						ariaLabel: "Secret value source",
						triggerClassName: "size-control-h rounded-md border border-input bg-background"
					})
				}),
				v ? /* @__PURE__ */ (0, B.jsx)(xe, {
					value: S,
					onChange: G,
					placeholder: "Static value…",
					ariaLabel: "Static value"
				}) : _ ? o ? /* @__PURE__ */ (0, B.jsx)("div", {
					className: ye,
					"data-slot": "secret-onepassword-field",
					children: /* @__PURE__ */ (0, B.jsx)(me, {
						value: C,
						onChange: K,
						...o,
						allowCustomValue: !0
					})
				}) : /* @__PURE__ */ (0, B.jsx)(xe, {
					value: C,
					onChange: K,
					placeholder: "op://vault/item/field",
					ariaLabel: "1Password reference"
				}) : g ? /* @__PURE__ */ (0, B.jsx)("div", {
					className: ye,
					"data-slot": "secret-serviceaccount-field",
					children: /* @__PURE__ */ (0, B.jsx)(w, {
						options: F,
						value: b,
						onChange: U,
						allowCustomValue: !0,
						loading: E,
						invalid: R,
						placeholder: "Service account…"
					})
				}) : /* @__PURE__ */ (0, B.jsxs)("div", {
					className: c("flex flex-col items-center gap-2 @min-[22rem]/secret:flex-row", $, "grow"),
					"data-slot": "secret-reference-fields",
					children: [/* @__PURE__ */ (0, B.jsx)("div", {
						className: _e,
						"data-slot": "secret-resource-field",
						children: /* @__PURE__ */ (0, B.jsx)(w, {
							options: F,
							value: b,
							onChange: U,
							allowCustomValue: !0,
							loading: E,
							invalid: R,
							placeholder: `Select ${y}…`
						})
					}), /* @__PURE__ */ (0, B.jsx)("div", {
						className: ve,
						"data-slot": "secret-key-field",
						children: y === "helm" ? /* @__PURE__ */ (0, B.jsx)(Z, {
							"aria-label": "Helm value JSONPath",
							value: x,
							onChange: W,
							disabled: !b,
							invalid: V || !!P,
							title: P,
							placeholder: b ? Ce(y) : "—",
							...M === void 0 ? {} : { json: M }
						}) : /* @__PURE__ */ (0, B.jsx)(w, {
							options: L,
							value: x,
							onChange: W,
							allowCustomValue: !0,
							loading: A,
							invalid: V,
							placeholder: b ? Ce(y) : "—"
						})
					})]
				})
			]
		})
	});
}
function xe({ value: e, onChange: t, placeholder: n, ariaLabel: r }) {
	return /* @__PURE__ */ (0, B.jsx)("div", {
		className: ye,
		"data-slot": "secret-value-fields",
		children: /* @__PURE__ */ (0, B.jsx)("input", {
			type: "text",
			value: e,
			onChange: (e) => t(e.target.value),
			placeholder: n,
			"aria-label": r,
			className: c("h-control-h w-full min-w-0 rounded border border-input bg-background px-control-px text-sm", "outline-none focus-visible:ring-2 focus-visible:ring-ring")
		})
	});
}
function Se(e) {
	return e.kind === "secret" || e.kind === "configmap" || e.kind === "helm";
}
function Ce(e) {
	return e === "helm" ? "jsonpath…" : "Key…";
}
var we = {
	secret: g,
	configmap: y,
	helm: d,
	serviceaccount: b,
	onepassword: p,
	value: Q
}, Te = {
	secret: "Secret",
	configmap: "ConfigMap",
	helm: "Helm",
	serviceaccount: "Service Account",
	onepassword: "1Password",
	value: "Value"
};
function Ee(e, t, n) {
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
function De(e) {
	if (!e) return "";
	switch (e.kind) {
		case "value": return e.value;
		case "onepassword": return e.ref;
		case "serviceaccount": return e.name ? `serviceaccount://${e.name}` : "";
		default: return `${e.kind}://${e.name}/${e.key}`;
	}
}
function Oe(e) {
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
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiHardDrive.js
var ke = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, B.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, B.jsx)("path", {
		fill: "none",
		stroke: "currentColor",
		strokeLinecap: "round",
		strokeLinejoin: "round",
		strokeWidth: "2",
		d: "M10 16h.01m-7.798-4.423a2 2 0 0 0-.212.896V18a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-5.527a2 2 0 0 0-.212-.896L18.55 5.11A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11zm19.734.436H2.054M6 16h.01"
	})
}), {
	__source: "lucide:hard-drive",
	__viewBox: "0 0 24 24",
	__group: "ui-controls",
	__consumerName: "hard-drive",
	displayName: "UiHardDrive"
});
export { oe as a, be as i, Oe as n, Q as o, De as r, ke as t };
