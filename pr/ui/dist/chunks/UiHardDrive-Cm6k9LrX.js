import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { t as n } from "./jsx-runtime-C0KsAkZQ.js";
import { n as r, r as i } from "./UiClose-BzvHrl_N.js";
import { H as a, R as o, U as s, V as c } from "./duration-BPtOHqa1.js";
import { o as l, t as u } from "./button-n0Hr0htD.js";
import { A as d, Bt as f, Ft as p, Ht as m, I as h, Nt as g, O as _, Ot as v, P as y, Pt as b, R as x, Rt as S, Ut as C, Vt as w, Yt as T, at as E, jt as D, mt as O, ut as k, zt as A } from "./Tabs-B3bnT8VR.js";
import { c as ee, i as j, n as M, s as N, u as P } from "./SegmentedControl-DrPy82tQ.js";
import { a as F, l as I, n as L, o as te } from "./floating-ui.react-dom-BpazWK08.js";
import { t as R } from "./jsonPathTree-BKrRV6sN.js";
import { B as z } from "./Callout-CL0N7qa0.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/expressions/playground/hostEvaluation.js
var B = /* @__PURE__ */ e(t(), 1), V = /* @__PURE__ */ e(n(), 1);
function H(e) {
	return {
		result: "",
		durationMs: 0,
		error: { message: e }
	};
}
function U(e) {
	if (e.trim() === "") return { error: "The input is empty. Add a YAML or JSON document for the expression to run against." };
	try {
		return { value: k(e) };
	} catch (e) {
		return { error: `The input is not valid YAML or JSON: ${e.message}` };
	}
}
function W(e) {
	return e == null ? "" : typeof e == "string" ? e : typeof e == "object" ? JSON.stringify(e) : String(e);
}
function G(e, t) {
	return e.map((e, n) => ({
		id: String(n),
		label: t?.(e, n) ?? `row ${n + 1}`,
		input: JSON.stringify(e, null, 2)
	}));
}
function K(e) {
	return e[0]?.input ?? "{}";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/expressions/playground/LazyEmbeddedPlayground.js
var q = (0, B.lazy)(() => import("./EmbeddedPlayground-DZpK-UQv.js").then((e) => ({ default: e.EmbeddedPlayground })));
function J(e) {
	return /* @__PURE__ */ (0, V.jsx)(B.Suspense, {
		fallback: /* @__PURE__ */ (0, V.jsxs)("div", {
			className: "flex h-full items-center justify-center p-8 text-sm text-muted-foreground",
			children: [/* @__PURE__ */ (0, V.jsx)(i, {
				icon: c,
				className: "mr-2 animate-spin"
			}), "Loading editor"]
		}),
		children: /* @__PURE__ */ (0, V.jsx)(q, { ...e })
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/jsonPathPlaygroundEvaluator.js
function Y(e) {
	return e === null ? "null" : Array.isArray(e) ? "array" : typeof e;
}
function ne({ evaluate: e, root: t, onEvaluated: n }) {
	return async ({ source: r, input: i = "" }) => {
		if (!e) return H("This field has no JSONPath evaluator, so a path can be picked from the object graph but not previewed.");
		let a = U(i);
		if ("error" in a) return H(a.error);
		let o = t(), s = performance.now(), c;
		try {
			c = await e({
				jsonpath: r,
				...o === void 0 ? {} : { source: o },
				row: a.value
			});
		} catch (e) {
			return H(`The JSONPath evaluator failed: ${e.message}`);
		}
		let l = performance.now() - s;
		if (n?.(c), c.error) return {
			...H(c.error),
			durationMs: l
		};
		if (c.count === 0) return {
			result: "",
			durationMs: l
		};
		let u = c.count === 1 ? c.matches[0] : c.matches;
		return {
			result: W(u),
			value: u,
			type: Y(u),
			durationMs: l
		};
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/JSONPathPlayground.js
function re(e) {
	return e.open ? /* @__PURE__ */ (0, V.jsx)(ie, { ...e }) : null;
}
function ie({ onClose: e, rows: t, value: n, onCommit: r, assignsRoot: i, source: a, evaluate: o, title: s = "JSONPath playground" }) {
	let [c, l] = (0, B.useState)(n), [d, f] = (0, B.useState)(null), [p, m] = (0, B.useState)(null), h = d ? d.root : a, g = h !== void 0 && h !== a && !i, _ = (0, B.useRef)(h);
	_.current = h;
	let v = (0, B.useMemo)(() => G(t), [t]), y = K(v), b = (0, B.useMemo)(() => ne({
		evaluate: o,
		root: () => _.current,
		onEvaluated: (e) => m(e.error ? null : e)
	}), [o]), x = (0, B.useCallback)((e, t) => (f({ root: t.root }), t.path), []);
	return /* @__PURE__ */ (0, V.jsx)(M, {
		open: !0,
		onClose: e,
		title: s,
		size: "full",
		scrollBody: !1,
		className: "h-[85vh]",
		footer: /* @__PURE__ */ (0, V.jsxs)("div", {
			className: "flex items-center justify-end gap-2",
			children: [/* @__PURE__ */ (0, V.jsx)(u, {
				variant: "outline",
				onClick: e,
				children: "Cancel"
			}), /* @__PURE__ */ (0, V.jsx)(u, {
				onClick: () => {
					r(c, h === void 0 ? {} : { root: h }), e();
				},
				disabled: c.trim() === "",
				children: "Apply"
			})]
		}),
		children: /* @__PURE__ */ (0, V.jsxs)("div", {
			className: "flex h-full min-h-0 flex-col gap-2",
			children: [
				t.length === 0 && /* @__PURE__ */ (0, V.jsxs)("p", {
					className: "shrink-0 text-xs text-muted-foreground",
					children: [
						"Nothing sampled yet — the input starts as ",
						"{}",
						". Run a sample to browse a real row."
					]
				}),
				h !== void 0 && /* @__PURE__ */ (0, V.jsx)(X, {
					root: h,
					source: a,
					assignsRoot: i,
					pending: g
				}),
				o && p && /* @__PURE__ */ (0, V.jsx)(Z, { result: p }),
				/* @__PURE__ */ (0, V.jsx)("div", {
					className: "min-h-0 flex-1 overflow-hidden rounded-md border border-border",
					children: /* @__PURE__ */ (0, V.jsx)(J, {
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
function X({ root: e, source: t, assignsRoot: n, pending: a }) {
	return /* @__PURE__ */ (0, V.jsxs)("p", {
		className: l("flex shrink-0 items-start gap-1.5 rounded-md border px-2 py-1.5 text-xs text-foreground", a ? "border-amber-600/40 bg-amber-500/10" : "border-border bg-muted/40"),
		children: [/* @__PURE__ */ (0, V.jsx)(i, {
			icon: a ? r : z,
			className: l("mt-0.5 shrink-0", a ? "text-amber-600" : "text-muted-foreground")
		}), /* @__PURE__ */ (0, V.jsxs)("span", { children: [
			"This path is rooted inside ",
			/* @__PURE__ */ (0, V.jsx)("code", {
				className: "font-mono",
				children: e
			}),
			", a column holding JSON as text.",
			" ",
			e === t ? /* @__PURE__ */ (0, V.jsxs)(V.Fragment, { children: [
				"That is already the column's ",
				/* @__PURE__ */ (0, V.jsx)("code", {
					className: "font-mono",
					children: "Source"
				}),
				"."
			] }) : n ? /* @__PURE__ */ (0, V.jsxs)(V.Fragment, { children: [
				"Applying it sets the column's ",
				/* @__PURE__ */ (0, V.jsx)("code", {
					className: "font-mono",
					children: "Source"
				}),
				" to",
				" ",
				/* @__PURE__ */ (0, V.jsx)("code", {
					className: "font-mono",
					children: e
				}),
				"."
			] }) : /* @__PURE__ */ (0, V.jsxs)(V.Fragment, { children: [
				"The column's ",
				/* @__PURE__ */ (0, V.jsx)("code", {
					className: "font-mono",
					children: "Source"
				}),
				" must be set to",
				" ",
				/* @__PURE__ */ (0, V.jsx)("code", {
					className: "font-mono",
					children: e
				}),
				" for it to resolve."
			] })
		] })]
	});
}
function Z({ result: e }) {
	return /* @__PURE__ */ (0, V.jsxs)("div", {
		className: "flex shrink-0 flex-wrap items-center gap-x-3 gap-y-1 text-xs",
		children: [/* @__PURE__ */ (0, V.jsx)("span", {
			className: l(e.count === 0 && "text-muted-foreground"),
			children: `${e.count} match${e.count === 1 ? "" : "es"}`
		}), /* @__PURE__ */ (0, V.jsx)("span", {
			className: "text-muted-foreground",
			children: e.filterField ? /* @__PURE__ */ (0, V.jsxs)(V.Fragment, { children: ["Filterable as ", /* @__PURE__ */ (0, V.jsx)("code", {
				className: "font-mono text-foreground",
				children: e.filterField
			})] }) : "Selects a set — not filterable unless the column declares filter.field"
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/JSONPathField.js
function Q({ json: e, value: t, onChange: n, isSelectable: r, getPath: o, pickerLabel: c, rows: l, evaluate: u, onSelectPath: d, source: f, disabled: p, className: m, "aria-label": h, ...g }) {
	let [_, v] = (0, B.useState)(!1), y = (0, B.useMemo)(() => e === void 0 ? [] : [R(e, "$", 0)], [e]), b = (0, B.useMemo)(() => l ?? (e === void 0 ? [] : [e]), [l, e]), x = c ?? `Browse ${h ?? "JSONPath"} JSON paths`, S = !!p || e === void 0, w = d ?? ((e) => n(e));
	return /* @__PURE__ */ (0, V.jsxs)(V.Fragment, { children: [/* @__PURE__ */ (0, V.jsx)(E, {
		className: "w-full",
		roots: y,
		getKey: (e) => e.key,
		getChildren: (e) => e.children,
		getSearchText: (e) => `${e.path} ${e.summary}`,
		defaultOpen: (e, t) => t < 2,
		...r ? { isSelectable: r } : {},
		disabled: S,
		onSelect: (e) => n(o?.(e) ?? e.path),
		renderFooter: ({ close: e }) => /* @__PURE__ */ (0, V.jsxs)("button", {
			type: "button",
			onClick: () => {
				e(), v(!0);
			},
			className: "flex w-full items-center gap-2 px-3 py-2 text-left text-xs text-muted-foreground hover:bg-accent hover:text-accent-foreground",
			children: [/* @__PURE__ */ (0, V.jsx)(i, {
				icon: j,
				className: "text-xs"
			}), "Open playground…"]
		}),
		renderRow: ({ node: e }) => /* @__PURE__ */ (0, V.jsxs)("span", {
			className: "flex min-w-0 flex-1 items-center gap-density-2 font-mono text-xs",
			children: [/* @__PURE__ */ (0, V.jsx)("span", {
				className: "shrink-0 text-primary",
				children: e.path
			}), /* @__PURE__ */ (0, V.jsx)("span", {
				className: "truncate text-muted-foreground",
				title: e.summary,
				children: e.summary
			})]
		}),
		renderTrigger: ({ open: e, triggerRef: r, toggle: i }) => /* @__PURE__ */ (0, V.jsx)(s, {
			...g,
			...p === void 0 ? {} : { disabled: p },
			"aria-label": h,
			className: m,
			value: t,
			onChange: n,
			suffix: /* @__PURE__ */ (0, V.jsx)(C, {
				ref: r,
				icon: a,
				label: x,
				disabled: S,
				"aria-haspopup": "tree",
				"aria-expanded": e,
				onClick: i
			})
		})
	}), _ && /* @__PURE__ */ (0, V.jsx)(re, {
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
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/icon-menu-picker.js
function ae({ value: e, onChange: t, options: n, ariaLabel: r, triggerTitle: a, footer: o, showLabel: s, className: c, triggerClassName: d, menuClassName: h }, _) {
	let [y, x] = (0, B.useState)(!1), E = ee(), [O, k] = (0, B.useState)(null), j = (0, B.useRef)([]), M = (0, B.useRef)(n.map((e) => e.label));
	M.current = n.map((e) => e.label);
	let R = (0, B.useMemo)(() => n.findIndex((t) => t.value === e), [n, e]), { refs: z, floatingStyles: H, context: U } = p({
		open: y,
		onOpenChange: x,
		placement: "bottom-start",
		whileElementsMounted: I,
		middleware: [
			F(6),
			L({ padding: 8 }),
			te({ padding: 8 })
		]
	}), W = g(U), G = b(U, { escapeKey: !1 }), K = w(U, { role: "menu" }), q = A(U, {
		listRef: j,
		activeIndex: O,
		selectedIndex: R,
		onNavigate: k,
		loop: !0
	}), J = m(U, {
		listRef: M,
		activeIndex: O,
		onMatch: k
	}), { getReferenceProps: Y, getFloatingProps: ne, getItemProps: re } = S([
		W,
		G,
		K,
		q,
		J
	]);
	N(y, () => {
		x(!1), z.domReference.current instanceof HTMLElement && z.domReference.current.focus();
	});
	let ie = f([z.setReference, _]), X = (e) => {
		t(e), x(!1);
	}, Z = n[R];
	if (!Z) throw Error(`IconMenuPicker: value "${e}" not found in options for ${r}`);
	let Q = a ?? `${r}: ${Z.label}`;
	return /* @__PURE__ */ (0, V.jsxs)("div", {
		ref: ie,
		className: l("relative inline-flex", s && "w-full", c),
		children: [s ? /* @__PURE__ */ (0, V.jsxs)(u, {
			type: "button",
			variant: "ghost",
			size: "default",
			"aria-label": r,
			"aria-haspopup": "menu",
			"aria-expanded": y,
			title: Q,
			className: l("w-full justify-start text-muted-foreground hover:text-foreground", d),
			...Y(),
			children: [
				/* @__PURE__ */ (0, V.jsx)(i, {
					icon: Z.icon,
					className: "shrink-0 text-foreground"
				}),
				/* @__PURE__ */ (0, V.jsx)("span", {
					className: "min-w-0 flex-1 truncate text-left capitalize",
					children: `${r}: ${Z.label}`
				}),
				/* @__PURE__ */ (0, V.jsx)(i, {
					icon: T,
					className: "shrink-0 text-muted-foreground"
				})
			]
		}) : /* @__PURE__ */ (0, V.jsx)(C, {
			icon: Z.icon,
			label: r,
			title: Q,
			"aria-haspopup": "menu",
			"aria-expanded": y,
			className: d,
			...Y()
		}), y && /* @__PURE__ */ (0, V.jsx)(D, { children: /* @__PURE__ */ (0, V.jsx)(v, {
			context: U,
			modal: !1,
			initialFocus: R,
			children: /* @__PURE__ */ (0, V.jsxs)("div", {
				ref: z.setFloating,
				role: "menu",
				"aria-label": r,
				style: {
					...H,
					zIndex: E
				},
				className: l("min-w-[12rem] rounded-md border border-border bg-popover p-1 text-popover-foreground shadow-lg shadow-black/5", h),
				...ne(),
				children: [n.map((t, n) => {
					let r = t.value === e;
					return /* @__PURE__ */ (0, V.jsxs)("button", {
						ref: (e) => {
							j.current[n] = e;
						},
						type: "button",
						role: "menuitemradio",
						"aria-checked": r,
						tabIndex: n === O ? 0 : -1,
						className: l("flex w-full items-center gap-2 rounded-sm px-2 py-1.5 text-left text-sm transition-colors", "hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:text-accent-foreground focus:outline-none", r && "text-foreground"),
						...re({
							onClick: () => X(t.value),
							onKeyDown: (e) => {
								(e.key === "Enter" || e.key === " ") && (e.preventDefault(), X(t.value));
							}
						}),
						children: [
							/* @__PURE__ */ (0, V.jsx)(i, {
								icon: t.icon,
								className: "shrink-0 text-muted-foreground"
							}),
							/* @__PURE__ */ (0, V.jsx)("span", {
								className: "min-w-0 flex-1 truncate capitalize",
								children: t.label
							}),
							r ? /* @__PURE__ */ (0, V.jsx)(i, {
								icon: P,
								className: "shrink-0 text-foreground"
							}) : /* @__PURE__ */ (0, V.jsx)("span", {
								className: "inline-block size-4 shrink-0",
								"aria-hidden": !0
							})
						]
					}, t.value);
				}), o ? /* @__PURE__ */ (0, V.jsx)("div", {
					className: "mt-1 border-t border-border/60 px-2 py-1.5 text-[11px] text-muted-foreground",
					children: o
				}) : null]
			})
		}) })]
	});
}
var oe = (0, B.forwardRef)(ae);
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
	let [o, s] = (0, B.useState)(() => se(e) ?? le), [c, l] = (0, B.useState)([]), [u, d] = (0, B.useState)([]), [f, p] = (0, B.useState)([]), [m, h] = (0, B.useState)({
		vaults: !0,
		items: !1,
		fields: !1
	}), [g, _] = (0, B.useState)("");
	(0, B.useEffect)(() => {
		s(se(e) ?? le);
	}, [e]), (0, B.useEffect)(() => {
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
	let v = (0, B.useMemo)(() => de(c, o.vault), [o.vault, c]);
	(0, B.useEffect)(() => {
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
	let y = (0, B.useMemo)(() => de(u, o.item), [u, o.item]);
	(0, B.useEffect)(() => {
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
	let b = (0, B.useMemo)(() => f.map((e) => ({
		value: e.id,
		label: e.label,
		...e.section ? { group: e.section } : {}
	})), [f]);
	return /* @__PURE__ */ (0, V.jsxs)("div", {
		className: "space-y-2",
		children: [/* @__PURE__ */ (0, V.jsxs)("div", {
			className: "grid gap-2 md:grid-cols-3",
			children: [
				/* @__PURE__ */ (0, V.jsx)(O, {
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
				/* @__PURE__ */ (0, V.jsx)(O, {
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
				/* @__PURE__ */ (0, V.jsx)(O, {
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
		}), g && /* @__PURE__ */ (0, V.jsx)("p", {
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
function be({ value: e, onChange: t, loadResources: n, loadKeyPreview: r, loadHelmValues: i, loadServiceAccounts: a, onePassword: o, sources: s, allowLiteral: c = !0, strict: u = !1, className: d }) {
	let f = e?.kind, p = (0, B.useMemo)(() => {
		let e = s ?? (c ? he : ["secret", "configmap"]);
		return f && !e.includes(f) ? [f, ...e] : e;
	}, [
		s,
		c,
		f
	]), m = e?.kind ?? p[0] ?? "secret", h = m === "secret" || m === "configmap" || m === "helm", g = m === "serviceaccount", _ = m === "onepassword", v = m === "value", y = h ? m : "secret", b = e && (e.kind === "serviceaccount" || Se(e)) ? e.name : "", x = e && Se(e) ? e.key : "", S = e && e.kind === "value" ? e.value : "", C = e && e.kind === "onepassword" ? e.ref : "", [w, T] = (0, B.useState)([]), [E, D] = (0, B.useState)(!1), [k, A] = (0, B.useState)([]), [ee, j] = (0, B.useState)(!1);
	(0, B.useEffect)(() => {
		let e = h && n ? () => n(y) : g && a ? a : null;
		if (!e) {
			T([]);
			return;
		}
		let t = !1;
		return D(!0), e().then((e) => !t && T(e)).finally(() => !t && D(!1)), () => {
			t = !0;
		};
	}, [
		n,
		a,
		y,
		h,
		g
	]), (0, B.useEffect)(() => {
		if (!h || !b || !r) {
			A([]);
			return;
		}
		let e = !1;
		return j(!0), r(y, b).then((t) => !e && A(t)).catch(() => !e && A([])).finally(() => !e && j(!1)), () => {
			e = !0;
		};
	}, [
		r,
		y,
		b,
		h
	]);
	let [M, N] = (0, B.useState)(), [P, F] = (0, B.useState)();
	(0, B.useEffect)(() => {
		if (N(void 0), F(void 0), m !== "helm" || !b || !i) return;
		let e = !1;
		return i(b).then((t) => !e && N(t)).catch((t) => !e && F(t instanceof Error ? t.message : String(t))), () => {
			e = !0;
		};
	}, [
		i,
		m,
		b
	]);
	let I = (0, B.useMemo)(() => w.map((e) => ({
		value: e.name,
		label: e.name
	})), [w]), L = (0, B.useMemo)(() => w.find((e) => e.name === b), [w, b]), te = (0, B.useMemo)(() => Ee(L?.keys ?? [], k, x), [
		L,
		x,
		k
	]), R = u && (h && !!n || g && !!a) && !!b && !E && !L, z = u && h && !!x && !!L && !E && !(L.keys ?? []).includes(x), H = (e) => {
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
	}), q = (0, B.useMemo)(() => p.map((e) => ({
		value: e,
		label: Te[e],
		icon: (0, B.createElement)(we[e], { className: "size-4" })
	})), [p]), J = (0, B.useMemo)(() => p.map((e) => ({
		value: e,
		label: Te[e],
		icon: we[e]
	})), [p]);
	return /* @__PURE__ */ (0, V.jsx)("div", {
		"data-slot": "secret-key-selector",
		className: l("@container/secret w-full min-w-0", d),
		children: /* @__PURE__ */ (0, V.jsxs)("div", {
			className: "flex w-full max-w-full min-w-0 flex-nowrap items-center gap-2",
			"data-slot": "secret-fields",
			children: [
				/* @__PURE__ */ (0, V.jsx)("div", {
					className: l(ge, "@max-md:hidden"),
					"data-slot": "secret-source-combobox",
					children: /* @__PURE__ */ (0, V.jsx)(O, {
						ariaLabel: "Secret value source",
						options: q,
						value: m,
						onChange: (e) => H(e),
						allowCustomValue: !1,
						required: !0
					})
				}),
				/* @__PURE__ */ (0, V.jsx)("div", {
					className: "hidden shrink-0 @max-md:!block",
					"data-slot": "secret-source-menu",
					children: /* @__PURE__ */ (0, V.jsx)(oe, {
						value: m,
						onChange: H,
						options: J,
						ariaLabel: "Secret value source",
						triggerClassName: "size-control-h rounded-md border border-input bg-background"
					})
				}),
				v ? /* @__PURE__ */ (0, V.jsx)(xe, {
					value: S,
					onChange: G,
					placeholder: "Static value…",
					ariaLabel: "Static value"
				}) : _ ? o ? /* @__PURE__ */ (0, V.jsx)("div", {
					className: ye,
					"data-slot": "secret-onepassword-field",
					children: /* @__PURE__ */ (0, V.jsx)(me, {
						value: C,
						onChange: K,
						...o,
						allowCustomValue: !0
					})
				}) : /* @__PURE__ */ (0, V.jsx)(xe, {
					value: C,
					onChange: K,
					placeholder: "op://vault/item/field",
					ariaLabel: "1Password reference"
				}) : g ? /* @__PURE__ */ (0, V.jsx)("div", {
					className: ye,
					"data-slot": "secret-serviceaccount-field",
					children: /* @__PURE__ */ (0, V.jsx)(O, {
						options: I,
						value: b,
						onChange: U,
						allowCustomValue: !0,
						loading: E,
						invalid: R,
						placeholder: "Service account…"
					})
				}) : /* @__PURE__ */ (0, V.jsxs)("div", {
					className: l("flex flex-col items-center gap-2 @min-[22rem]/secret:flex-row", $, "grow"),
					"data-slot": "secret-reference-fields",
					children: [/* @__PURE__ */ (0, V.jsx)("div", {
						className: _e,
						"data-slot": "secret-resource-field",
						children: /* @__PURE__ */ (0, V.jsx)(O, {
							options: I,
							value: b,
							onChange: U,
							allowCustomValue: !0,
							loading: E,
							invalid: R,
							placeholder: `Select ${y}…`
						})
					}), /* @__PURE__ */ (0, V.jsx)("div", {
						className: ve,
						"data-slot": "secret-key-field",
						children: y === "helm" ? /* @__PURE__ */ (0, V.jsx)(Q, {
							"aria-label": "Helm value JSONPath",
							value: x,
							onChange: W,
							disabled: !b,
							invalid: z || !!P,
							title: P,
							placeholder: b ? Ce(y) : "—",
							...M === void 0 ? {} : { json: M }
						}) : /* @__PURE__ */ (0, V.jsx)(O, {
							options: te,
							value: x,
							onChange: W,
							allowCustomValue: !0,
							loading: ee,
							invalid: z,
							placeholder: b ? Ce(y) : "—"
						})
					})]
				})
			]
		})
	});
}
function xe({ value: e, onChange: t, placeholder: n, ariaLabel: r }) {
	return /* @__PURE__ */ (0, V.jsx)("div", {
		className: ye,
		"data-slot": "secret-value-fields",
		children: /* @__PURE__ */ (0, V.jsx)("input", {
			type: "text",
			value: e,
			onChange: (e) => t(e.target.value),
			placeholder: n,
			"aria-label": r,
			className: l("h-control-h w-full min-w-0 rounded border border-input bg-background px-control-px text-sm", "outline-none focus-visible:ring-2 focus-visible:ring-ring")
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
	secret: y,
	configmap: d,
	helm: _,
	serviceaccount: h,
	onepassword: x,
	value: o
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
var ke = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, V.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, V.jsx)("path", {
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
export { oe as a, be as i, Oe as n, De as r, ke as t };
