import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { a as n, c as r, l as i, n as a, o, r as s } from "./ErrorDetails-B4m_whN0.js";
import { t as c } from "./jsx-runtime-C0KsAkZQ.js";
import { C as l, D as u, S as d, T as f, _ as p, a as m, c as h, g, i as _, l as v, n as y, o as b, p as x, t as S, w as C, y as w } from "./ObjectGraph-M7SyqZ8B.js";
import { a as T, n as E, r as D, t as O } from "./UiClose-BzvHrl_N.js";
import { B as k, E as ee, H as A, L as te, O as ne, R as j, V as re, c as ie, d as ae, f as oe, l as se, o as ce, s as le, x as ue } from "./duration-BPtOHqa1.js";
import { o as M, t as N } from "./button-n0Hr0htD.js";
import { At as de, B as fe, C as pe, Dt as me, Et as he, Ft as ge, It as _e, Kt as ve, Lt as ye, Mt as be, Ot as xe, Pt as Se, Q as Ce, Rt as we, S as Te, St as Ee, Tt as De, Ut as Oe, Vt as ke, Xt as Ae, Yt as je, _ as P, a as Me, b as Ne, c as Pe, g as Fe, i as Ie, it as Le, jt as Re, kt as ze, l as Be, lt as Ve, mt as He, n as Ue, o as We, ot as Ge, p as Ke, qt as qe, rt as Je, st as Ye, t as Xe, u as Ze, vt as Qe, w as $e, xt as et, y as tt, yt as F, zt as nt } from "./Tabs-B3bnT8VR.js";
import { c as rt, d as it, f as at, n as ot, p as st, r as ct, s as lt, t as ut, u as dt } from "./SegmentedControl-DrPy82tQ.js";
import { a as ft, l as pt, n as mt, o as ht } from "./floating-ui.react-dom-BpazWK08.js";
import { C as gt, S as _t, _ as vt, a as yt, f as bt, g as xt, h as St, i as Ct, l as wt, m as Tt, o as Et, p as Dt, r as Ot, v as kt, w as At } from "./apiClient-CayhE112.js";
import { B as jt, a as Mt, i as Nt, s as Pt } from "./Callout-CL0N7qa0.js";
import { A as Ft, C as It, D as Lt, E as Rt, O as zt, S as Bt, T as Vt, _ as Ht, b as Ut, j as Wt, k as Gt, n as Kt, w as qt, x as Jt, y as Yt } from "./runtime-mode-CT6qX6uJ.js";
import { n as Xt, t as Zt } from "./UiFileText-CDELdAry.js";
import { c as I, i as Qt, l as $t, n as en, o as tn, s as nn, t as rn } from "./query-D1ctUBYP.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/CopyButton.js
var L = i(), R = /* @__PURE__ */ e(t(), 1), z = /* @__PURE__ */ e(c(), 1);
function an({ value: e, label: t = "Copy", className: n, iconClassName: i }) {
	let { state: a, copy: o } = r(), s = (0, R.useCallback)((t) => {
		t.stopPropagation(), o(typeof e == "function" ? e() : e);
	}, [o, e]);
	return /* @__PURE__ */ (0, z.jsx)(Oe, {
		icon: a === "copied" ? dt : at,
		label: a === "copied" ? "Copied" : a === "error" ? "Copy failed" : t,
		onClick: s,
		className: n,
		iconClassName: M(a === "copied" && "text-emerald-600", a === "error" && "text-red-600", i)
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/Checkbox.js
var on = "size-4 shrink-0 cursor-pointer rounded border-input accent-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-1 disabled:cursor-not-allowed disabled:opacity-50";
function sn({ checked: e, onChange: t, disabled: n, label: r, "aria-label": i, onClick: a, className: o }) {
	let s = /* @__PURE__ */ (0, z.jsx)("input", {
		type: "checkbox",
		className: M(on, !r && o),
		checked: e,
		disabled: n,
		"aria-label": r ? void 0 : i,
		onClick: a,
		onChange: (e) => t(e.target.checked)
	});
	return r ? /* @__PURE__ */ (0, z.jsxs)("label", {
		className: M("inline-flex cursor-pointer items-center gap-density-2", o),
		children: [s, /* @__PURE__ */ (0, z.jsx)("span", {
			className: "text-sm",
			children: r
		})]
	}) : s;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiComment.js
var cn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsxs)("g", {
		fill: "none",
		children: [
			/* @__PURE__ */ (0, z.jsx)("path", {
				d: "M8.5 10C8.77614 10 9 10.2239 9 10.5C9 10.7761 8.77614 11 8.5 11H5.5C5.22386 11 5 10.7761 5 10.5C5 10.2239 5.22386 10 5.5 10H8.5Z",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, z.jsx)("path", {
				d: "M8.5 8C8.77614 8 9 8.22386 9 8.5C9 8.77614 8.77614 9 8.5 9H5.5C5.22386 9 5 8.77614 5 8.5C5 8.22386 5.22386 8 5.5 8H8.5Z",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, z.jsx)("path", {
				d: "M8.5 6C8.77614 6 9 6.22386 9 6.5C9 6.77614 8.77614 7 8.5 7H5.5C5.22386 7 5 6.77614 5 6.5C5 6.22386 5.22386 6 5.5 6H8.5Z",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, z.jsx)("path", {
				fillRule: "evenodd",
				clipRule: "evenodd",
				d: "M10 3C11.1046 3 12 3.89543 12 5V12L11.9893 12.2041C11.8938 13.1457 11.1457 13.8938 10.2041 13.9893L10 14H4L3.7959 13.9893C2.85435 13.8938 2.1062 13.1457 2.01074 12.2041L2 12V5C2 3.89543 2.89543 3 4 3H10ZM4 4C3.44772 4 3 4.44772 3 5V12C3 12.5523 3.44772 13 4 13H10C10.5523 13 11 12.5523 11 12V5C11 4.44772 10.5523 4 10 4H4Z",
				fill: "#6C707E"
			}),
			/* @__PURE__ */ (0, z.jsx)("path", {
				d: "M11 1C12.6569 1 14 2.34315 14 4V10.5C14 10.7761 13.7761 11 13.5 11C13.2239 11 13 10.7761 13 10.5V4C13 2.89543 12.1046 2 11 2H5.5C5.22386 2 5 1.77614 5 1.5C5 1.22386 5.22386 1 5.5 1H11Z",
				fill: "#6C707E"
			})
		]
	})
}), {
	__source: "jb-expui-toolwindows:documentation",
	__viewBox: "0 0 16 16",
	__group: "uir-ast-code",
	__consumerName: "uir-comment",
	displayName: "UiComment"
}), ln = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M224 50H32a6 6 0 0 0-6 6v136a14 14 0 0 0 14 14h176a14 14 0 0 0 14-14V56a6 6 0 0 0-6-6M38 110h44v36H38Zm56 0h124v36H94Zm124-48v36H38V62ZM38 192v-34h44v36H40a2 2 0 0 1-2-2m178 2H94v-36h124v34a2 2 0 0 1-2 2"
	})
}), {
	__source: "ph:table-light",
	__viewBox: "0 0 256 256",
	__group: "trees-lists-tables",
	__consumerName: "table",
	displayName: "UiTable"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M224 48H32a8 8 0 0 0-8 8v136a16 16 0 0 0 16 16h176a16 16 0 0 0 16-16V56a8 8 0 0 0-8-8M40 112h40v32H40Zm56 0h120v32H96Zm-56 48h40v32H40Zm176 32H96v-32h120z"
	})
}), {
	__source: "ph:table-fill",
	__viewBox: "0 0 256 256",
	__group: "trees-lists-tables",
	__consumerName: "table",
	displayName: "UiTableFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/list-menu-virtual.js
var un = (0, R.createContext)(null);
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/use-list-menu-selection.js
function dn(e) {
	let { keys: t, selectedKeys: n, defaultSelectedKeys: r, onSelectionChange: i } = e, a = n !== void 0, [o, s] = (0, R.useState)(() => new Set(r ?? [])), c = (0, R.useRef)(null), l = (0, R.useMemo)(() => a ? new Set(n) : o, [
		a,
		n,
		o
	]), u = (0, R.useCallback)((e) => {
		a || s(e), i?.(t.filter((t) => e.has(t)));
	}, [
		a,
		i,
		t
	]), d = (0, R.useCallback)((e, n) => {
		let r = new Set(l), i = c.current;
		if (n?.shiftKey && i !== null) {
			let n = t.indexOf(i), a = t.indexOf(e);
			if (n !== -1 && a !== -1) {
				let [e, i] = n <= a ? [n, a] : [a, n];
				for (let n = e; n <= i; n += 1) r.add(t[n]);
				u(r);
				return;
			}
		}
		r.has(e) ? r.delete(e) : r.add(e), c.current = e, u(r);
	}, [
		l,
		t,
		u
	]), f = (0, R.useCallback)((e) => {
		c.current = null, u(new Set(e));
	}, [u]), p = (0, R.useCallback)(() => u(new Set(t)), [u, t]), m = (0, R.useCallback)(() => {
		c.current = null, u(/* @__PURE__ */ new Set());
	}, [u]), h = (0, R.useMemo)(() => t.filter((e) => l.has(e)), [t, l]), g = t.length > 0 && t.every((e) => l.has(e));
	return {
		selectedKeys: h,
		selected: l,
		isSelected: (e) => l.has(e),
		toggle: d,
		set: f,
		selectAll: p,
		clear: m,
		allSelected: g,
		someSelected: h.length > 0 && !g,
		count: h.length
	};
}
var fn = (0, R.createContext)(null);
function pn() {
	return (0, R.useContext)(fn);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/ListMenu.js
function mn({ className: e, selection: t, showCheckboxes: n = !0, virtualize: r = !1, children: i, ...a }) {
	let [o, s] = (0, R.useState)(null), [c, l] = (0, R.useState)(null), u = typeof r == "object" ? r.estimateRowHeight ?? 40 : 40, d = typeof r == "object" ? r.overscan ?? 8 : 8, f = !!r;
	if (!Number.isFinite(u) || u <= 0 || !Number.isInteger(d) || d < 0) throw Error("ListMenu virtualization requires a positive row height and a non-negative integer overscan");
	let p = (0, R.useMemo)(() => f ? {
		scrollElement: o,
		contentElement: c,
		estimateRowHeight: u,
		overscan: d
	} : null, [
		f,
		o,
		c,
		u,
		d
	]), m = /* @__PURE__ */ (0, z.jsx)("div", {
		ref: f ? l : void 0,
		className: M("divide-y divide-border", e),
		...a,
		children: i
	}), h = /* @__PURE__ */ (0, z.jsx)(un.Provider, {
		value: p,
		children: r ? /* @__PURE__ */ (0, z.jsx)("div", {
			ref: s,
			"data-slot": "list-menu-scroll",
			className: "h-full overflow-y-auto",
			children: m
		}) : m
	});
	return t ? /* @__PURE__ */ (0, z.jsx)(fn.Provider, {
		value: {
			selection: t,
			showCheckboxes: n
		},
		children: h
	}) : h;
}
function hn({ className: e, ...t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: e,
		...t
	});
}
function gn({ className: e, ...t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: M("sticky top-0 z-10 flex w-full items-center gap-2 border-b border-border bg-muted px-3 py-1.5", e),
		...t
	});
}
function _n({ variant: e = "default", active: t = !1, selected: n = !1, accentClassName: r = "border-transparent", interactive: i = !0, itemKey: a, hideCheckbox: o = !1, checkboxLabel: s = "Select item", className: c, onClick: l, children: u, ...d }) {
	let f = pn(), p = f !== null && a !== void 0, m = p ? f.selection.isSelected(a) : n, h = (e) => {
		p && e.shiftKey ? (e.preventDefault(), f.selection.toggle(a, { shiftKey: !0 })) : l?.(e);
	}, g = p && f.showCheckboxes && !o, _ = p && g ? /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex items-start gap-2",
		children: [/* @__PURE__ */ (0, z.jsx)(sn, {
			className: "mt-0.5",
			checked: m,
			"aria-label": s,
			onClick: (e) => {
				e.stopPropagation(), e.shiftKey && (e.preventDefault(), f.selection.toggle(a, { shiftKey: !0 }));
			},
			onChange: () => f.selection.toggle(a)
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "min-w-0 flex-1",
			children: u
		})]
	}) : u;
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: M("min-w-0 overflow-hidden border-l-2 transition-colors", i && "cursor-pointer", t ? "border-primary bg-primary/10" : m ? "border-primary/40 bg-primary/5 hover:bg-primary/10" : M(r, i && "hover:bg-muted"), e === "compact" && "px-density-2 py-1 text-xs", c),
		onClick: h,
		...d,
		children: _
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/layout/SplitPane.js
function vn({ left: e, right: t, defaultSplit: n = 50, minLeft: r = 20, minRight: i = 20, leftClass: a, rightClass: o, className: s, stackOnMobile: c = !1, mobilePane: l }) {
	let u = c && l !== void 0, d = (e) => u ? l === e ? "flex-1 @3xl/split-pane:block" : "hidden @3xl/split-pane:block" : void 0, [f, p] = (0, R.useState)(n), m = (0, R.useRef)(!1), h = (0, R.useRef)(null), g = (0, R.useCallback)((e) => {
		e.preventDefault(), m.current = !0;
		let t = (e) => {
			if (!m.current || !h.current) return;
			let t = h.current.getBoundingClientRect(), n = (e.clientX - t.left) / t.width * 100;
			p(Math.max(r, Math.min(100 - i, n)));
		}, n = () => {
			m.current = !1, document.removeEventListener("mousemove", t), document.removeEventListener("mouseup", n), document.body.style.cursor = "", document.body.style.userSelect = "";
		};
		document.addEventListener("mousemove", t), document.addEventListener("mouseup", n), document.body.style.cursor = "col-resize", document.body.style.userSelect = "none";
	}, [r, i]), _ = /* @__PURE__ */ (0, z.jsxs)("div", {
		ref: h,
		className: M("flex h-full flex-1 overflow-hidden", c ? "w-full flex-col @3xl/split-pane:flex-row" : s),
		children: [
			/* @__PURE__ */ (0, z.jsx)("div", {
				style: c ? { "--split-pane-width": `${f}%` } : { width: `${f}%` },
				"data-slot": c ? "split-pane-left" : void 0,
				className: M("min-h-0 overflow-y-auto bg-background", c && "w-full shrink-0 @3xl/split-pane:w-[var(--split-pane-width)] @3xl/split-pane:flex-none", c && !u && "max-h-[40%] border-b border-border @3xl/split-pane:max-h-none @3xl/split-pane:border-b-0", a, d("left")),
				children: e
			}),
			/* @__PURE__ */ (0, z.jsx)("div", {
				role: "separator",
				"aria-orientation": "vertical",
				className: M("w-1 shrink-0 cursor-col-resize bg-border transition-colors hover:bg-primary", c && "hidden @3xl/split-pane:block"),
				onMouseDown: g
			}),
			/* @__PURE__ */ (0, z.jsx)("div", {
				style: c ? { "--split-pane-width": `${100 - f}%` } : { width: `${100 - f}%` },
				"data-slot": c ? "split-pane-right" : void 0,
				className: M("min-h-0 overflow-hidden bg-background", c && "w-full flex-1 @3xl/split-pane:flex-none @3xl/split-pane:w-[var(--split-pane-width)]", o, d("right")),
				children: t
			})
		]
	});
	return c ? /* @__PURE__ */ (0, z.jsx)("div", {
		"data-slot": "split-pane",
		className: M("@container/split-pane flex h-full min-h-0 min-w-0 flex-1", s),
		children: _
	}) : _;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiSidebar.js
var yn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M216 42H40a14 14 0 0 0-14 14v144a14 14 0 0 0 14 14h176a14 14 0 0 0 14-14V56a14 14 0 0 0-14-14M38 200v-50h18a6 6 0 0 0 0-12H38v-20h18a6 6 0 0 0 0-12H38V86h18a6 6 0 0 0 0-12H38V56a2 2 0 0 1 2-2h42v148H40a2 2 0 0 1-2-2m180 0a2 2 0 0 1-2 2H94V54h122a2 2 0 0 1 2 2Z"
	})
}), {
	__source: "ph:sidebar-light",
	__viewBox: "0 0 256 256",
	__group: "layout-dashboard",
	__consumerName: "sidebar",
	displayName: "UiSidebar"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M216 40H40a16 16 0 0 0-16 16v144a16 16 0 0 0 16 16h176a16 16 0 0 0 16-16V56a16 16 0 0 0-16-16M64 152H48a8 8 0 0 1 0-16h16a8 8 0 0 1 0 16m0-32H48a8 8 0 0 1 0-16h16a8 8 0 0 1 0 16m0-32H48a8 8 0 0 1 0-16h16a8 8 0 0 1 0 16m152 112H88V56h128z"
	})
}), {
	__source: "ph:sidebar-fill",
	__viewBox: "0 0 256 256",
	__group: "layout-dashboard",
	__consumerName: "sidebar",
	displayName: "UiSidebarFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/overlay/ContextMenu.js
function bn(e, t, n) {
	return {
		contextElement: n,
		getBoundingClientRect: () => ({
			x: e,
			y: t,
			top: t,
			left: e,
			right: e,
			bottom: t,
			width: 0,
			height: 0,
			toJSON: () => ({})
		})
	};
}
function xn({ contextTarget: e, menuLabel: t, menuItems: n }) {
	let [r, i] = (0, R.useState)(!1), [a, o] = (0, R.useState)(null), s = (0, R.useRef)(null), c = (0, R.useRef)([]), l = rt(), u = ye(), d = _e(), f = (0, R.useCallback)(() => {
		i(!1), queueMicrotask(() => s.current?.focus({ preventScroll: !0 }));
	}, []), { refs: p, floatingStyles: m, context: h } = ge({
		...d ? { nodeId: d } : {},
		open: r,
		onOpenChange: (e) => e ? i(!0) : f(),
		placement: "right-start",
		middleware: [
			ft(4),
			mt({ padding: 8 }),
			ht({ padding: 8 })
		],
		whileElementsMounted: pt
	}), g = Se(h, { escapeKey: !1 }), _ = ke(h, { role: "menu" }), v = nt(h, {
		listRef: c,
		activeIndex: a,
		onNavigate: o,
		loop: !0
	}), { getFloatingProps: y, getItemProps: b } = we([
		g,
		_,
		v
	]), x = (0, R.useCallback)((t, r) => {
		if (!e || n.length === 0) return;
		let a = document.activeElement;
		s.current = a instanceof HTMLElement ? a : e, p.setPositionReference(bn(t, r, e)), o(null), i(!0);
	}, [
		e,
		n.length,
		p
	]);
	return (0, R.useEffect)(() => {
		if (!e || n.length === 0) return;
		let t = (e) => {
			e.preventDefault(), e.stopPropagation(), x(e.clientX, e.clientY);
		}, r = (t) => {
			if (t.key !== "ContextMenu" && !(t.key === "F10" && t.shiftKey)) return;
			t.preventDefault(), t.stopPropagation();
			let n = e.getBoundingClientRect();
			x(n.left + 8, n.top + Math.min(n.height, 24));
		};
		return e.addEventListener("contextmenu", t), e.addEventListener("keydown", r), () => {
			e.removeEventListener("contextmenu", t), e.removeEventListener("keydown", r);
		};
	}, [
		e,
		n.length,
		x
	]), (0, R.useEffect)(() => {
		if (u) return u.events.on("click", f), () => u.events.off("click", f);
	}, [f, u]), lt(r, f), /* @__PURE__ */ (0, z.jsx)(de, {
		id: d,
		children: r && /* @__PURE__ */ (0, z.jsx)(Re, { children: /* @__PURE__ */ (0, z.jsx)(xe, {
			context: h,
			modal: !1,
			returnFocus: !1,
			children: /* @__PURE__ */ (0, z.jsx)("div", {
				ref: p.setFloating,
				role: "menu",
				"aria-label": t,
				style: {
					...m,
					zIndex: l
				},
				className: "min-w-[8rem] overflow-y-auto rounded-md border border-border bg-popover py-1 shadow-md",
				...y(),
				children: /* @__PURE__ */ (0, z.jsx)(me.Provider, {
					value: {
						getItemProps: b,
						activeIndex: a,
						setActiveIndex: o,
						setHasFocusInside: () => {},
						isOpen: r
					},
					children: /* @__PURE__ */ (0, z.jsx)(ze, {
						elementsRef: c,
						children: /* @__PURE__ */ (0, z.jsx)(he, { items: n })
					})
				})
			})
		}) })
	});
}
function Sn(e) {
	return /* @__PURE__ */ (0, z.jsx)(be, { children: /* @__PURE__ */ (0, z.jsx)(xn, { ...e }) });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/overlay/toast-context.js
var Cn = (0, R.createContext)(null);
function wn() {
	let e = (0, R.useContext)(Cn);
	if (!e) throw Error("useToast must be used within a <ToastProvider>");
	return e;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiDebugSmall.js
var Tn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "m13.236 9.307l-4.429 2.491a1.5 1.5 0 0 0-.781-.704l.01-.01l4.709-2.649a.5.5 0 0 0 0-.872l-8-4.499A.5.5 0 0 0 4 3.5V7c-.354 0-.684.081-1 .194V3.5a1.5 1.5 0 0 1 2.235-1.307l8 4.5c1.019.573 1.019 2.041 0 2.615zM7 10.707V12h.5a.5.5 0 0 1 0 1H7c0 .384-.073.75-.205 1.088l1.059 1.059a.5.5 0 0 1-.708.707l-.885-.885a2.995 2.995 0 0 1-4.522 0l-.885.885a.5.5 0 0 1-.708 0a.5.5 0 0 1 0-.707l1.059-1.059A3 3 0 0 1 1 13H.5a.5.5 0 0 1 0-1H1v-1.293l-.854-.854a.5.5 0 0 1 .707-.707l.854.854H2c0-1.103.897-2 2-2s2 .897 2 2h.293l.854-.854a.5.5 0 0 1 .707.707zM3 10h2a1 1 0 0 0-2 0m3 1H2v2c0 1.103.897 2 2 2s2-.897 2-2z"
	})
}), {
	__source: "codicon:debug-alt-small",
	__viewBox: "0 0 16 16",
	__group: "ui-controls",
	__consumerName: "debug-small",
	displayName: "UiDebugSmall"
}), En = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M14 8a5.98 5.98 0 0 1-1.759 4.243A5.98 5.98 0 0 1 8 14a6 6 0 0 1-4.243-1.758a6 6 0 0 1-1.285-1.905a.75.75 0 1 1 1.38-.586c.229.537.553 1.019.966 1.43c.412.414.894.738 1.431.967a4.55 4.55 0 0 0 3.503 0a4.5 4.5 0 0 0 1.429-.965A4.5 4.5 0 0 0 12.501 8a4.48 4.48 0 0 0-1.319-3.181a4.5 4.5 0 0 0-1.431-.967a4.55 4.55 0 0 0-3.503 0A4.5 4.5 0 0 0 4.257 5.5h1.992a.75.75 0 0 1 0 1.5h-3.5a.75.75 0 0 1-.75-.75v-3.5a.75.75 0 0 1 1.5 0v1.282q.124-.142.259-.275a6 6 0 0 1 1.904-1.285a6.04 6.04 0 0 1 4.673 0a6 6 0 0 1 1.907 1.286A6 6 0 0 1 13.999 8z"
	})
}), {
	__source: "codicon:debug-restart",
	__viewBox: "0 0 16 16",
	__group: "ui-controls",
	__consumerName: "restart",
	displayName: "UiRestart"
}), Dn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M10 8a2 2 0 1 1-4 0a2 2 0 0 1 4 0"
	})
}), {
	__source: "codicon:debug-stackframe-dot",
	__viewBox: "0 0 16 16",
	__group: "ui-controls",
	__consumerName: "stack-frame-dot",
	displayName: "UiStackFrameDot"
}), On = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M14 3.5v3c0 .28-.22.5-.5.5h-3c-.28 0-.5-.22-.5-.5s.22-.5.5-.5h2.08c-.8-1.83-2.57-3-4.58-3c-2.22 0-4.2 1.5-4.81 3.64c-.06.22-.26.36-.48.36c-.05 0-.09 0-.14-.02a.493.493 0 0 1-.34-.62C2.96 3.79 5.33 2 8 2c2.05 0 3.91 1.02 5 2.69V3.5c0-.28.22-.5.5-.5s.5.22.5.5m-.58 5.52a.51.51 0 0 0-.62.35a5.02 5.02 0 0 1-4.81 3.64c-2.01 0-3.78-1.17-4.58-3h2.08c.28 0 .5-.22.5-.5s-.22-.5-.5-.5h-3c-.28 0-.5.22-.5.5v3c0 .28.22.5.5.5s.5-.22.5-.5v-1.19a5.97 5.97 0 0 0 5 2.69c2.67 0 5.04-1.79 5.77-4.36a.5.5 0 0 0-.35-.62z"
	})
}), {
	__source: "codicon:sync",
	__viewBox: "0 0 16 16",
	__group: "ui-controls",
	__consumerName: "sync",
	displayName: "UiSync"
}), kn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsxs)("g", {
		fill: "none",
		stroke: "currentColor",
		strokeLinecap: "round",
		strokeLinejoin: "round",
		strokeWidth: "2",
		children: [/* @__PURE__ */ (0, z.jsx)("path", { d: "M12 12v-2m0 8v-2m4-4v-2m0 8v-2M2 11h1.5M20 18v-2m.5-5H22M4 18v-2m4-4v-2m0 8v-2" }), /* @__PURE__ */ (0, z.jsx)("rect", {
			width: "20",
			height: "10",
			x: "2",
			y: "6",
			rx: "2"
		})]
	})
}), {
	__source: "lucide:memory-stick",
	__viewBox: "0 0 24 24",
	__group: "ui-controls",
	__consumerName: "memory-stick",
	displayName: "UiMemoryStick"
}), An = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M222 104a6 6 0 0 1-12 0V54.49l-69.75 69.75a6 6 0 0 1-8.48-8.48L201.51 46H152a6 6 0 0 1 0-12h64a6 6 0 0 1 6 6Zm-38 26a6 6 0 0 0-6 6v72a2 2 0 0 1-2 2H48a2 2 0 0 1-2-2V80a2 2 0 0 1 2-2h72a6 6 0 0 0 0-12H48a14 14 0 0 0-14 14v128a14 14 0 0 0 14 14h128a14 14 0 0 0 14-14v-72a6 6 0 0 0-6-6"
	})
}), {
	__source: "ph:arrow-square-out-light",
	__viewBox: "0 0 256 256",
	__group: "navigation",
	__consumerName: "link-external",
	displayName: "UiLinkExternal"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M192 136v72a16 16 0 0 1-16 16H48a16 16 0 0 1-16-16V80a16 16 0 0 1 16-16h72a8 8 0 0 1 0 16H48v128h128v-72a8 8 0 0 1 16 0m32-96a8 8 0 0 0-8-8h-64a8 8 0 0 0-5.66 13.66L172.69 72l-42.35 42.34a8 8 0 0 0 11.32 11.32L184 83.31l26.34 26.35A8 8 0 0 0 224 104Z"
	})
}), {
	__source: "ph:arrow-square-out-fill",
	__viewBox: "0 0 256 256",
	__group: "navigation",
	__consumerName: "link-external",
	displayName: "UiLinkExternalFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiExternalLink.js
var jn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M222 104a6 6 0 0 1-12 0V54.49l-69.75 69.75a6 6 0 0 1-8.48-8.48L201.51 46H152a6 6 0 0 1 0-12h64a6 6 0 0 1 6 6Zm-38 26a6 6 0 0 0-6 6v72a2 2 0 0 1-2 2H48a2 2 0 0 1-2-2V80a2 2 0 0 1 2-2h72a6 6 0 0 0 0-12H48a14 14 0 0 0-14 14v128a14 14 0 0 0 14 14h128a14 14 0 0 0 14-14v-72a6 6 0 0 0-6-6"
	})
}), {
	__source: "ph:arrow-square-out-light",
	__viewBox: "0 0 256 256",
	__group: "navigation",
	__consumerName: "external-link",
	displayName: "UiExternalLink"
}), Mn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M204.24 195.76a6 6 0 1 1-8.48 8.48L128 136.49l-67.76 67.75a6 6 0 0 1-8.48-8.48L119.51 128L51.76 60.24a6 6 0 0 1 8.48-8.48L128 119.51l67.76-67.75a6 6 0 0 1 8.48 8.48L136.49 128Z"
	})
}), {
	__source: "ph:x-light",
	__viewBox: "0 0 256 256",
	__group: "forms-editing",
	__consumerName: "cancel",
	displayName: "UiCancel"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M208 32H48a16 16 0 0 0-16 16v160a16 16 0 0 0 16 16h160a16 16 0 0 0 16-16V48a16 16 0 0 0-16-16m-26.34 138.34a8 8 0 0 1-11.32 11.32L128 139.31l-42.34 42.35a8 8 0 0 1-11.32-11.32L116.69 128L74.34 85.66a8 8 0 0 1 11.32-11.32L128 116.69l42.34-42.35a8 8 0 0 1 11.32 11.32L139.31 128Z"
	})
}), {
	__source: "ph:x-fill",
	__viewBox: "0 0 256 256",
	__group: "forms-editing",
	__consumerName: "cancel",
	displayName: "UiCancelFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiError.js
var Nn = Object.assign(({ size: e = "1em", className: t, title: n, style: r, ...i }) => {
	let a = typeof t == "string" && /\btext-/.test(t) || r && r.color != null ? r : {
		color: "#dc2626",
		...r
	};
	return /* @__PURE__ */ (0, z.jsx)("svg", {
		xmlns: "http://www.w3.org/2000/svg",
		width: e,
		height: e,
		viewBox: "0 0 32 32",
		role: n ? "img" : "presentation",
		"aria-label": n,
		"aria-hidden": !n || void 0,
		className: t,
		style: a,
		...i,
		children: /* @__PURE__ */ (0, z.jsx)("path", {
			fill: "currentColor",
			d: "M31.86 29.023 16.554 2.516c-.23-.395-.88-.395-1.11 0L.085 29.12a.639.639 0 0 0 .556.957h30.73c.356 0 .64-.281.64-.637 0-.156-.054-.3-.152-.418M15.035 12.328c0-.137.094-.226.23-.226h1.47c.136 0 .226.09.226.226v9.258c0 .137-.09.23-.227.23h-1.468a.21.21 0 0 1-.168-.066.212.212 0 0 1-.063-.164Zm1.977 13.23c0 .141-.094.231-.23.231h-1.563c-.137 0-.227-.094-.227-.23v-1.676c0-.137.094-.227.227-.227h1.562c.14 0 .23.09.23.227Zm0 0"
		})
	});
}, {
	__source: "incumbent",
	__viewBox: "0 0 32 32",
	__group: "health-status",
	__consumerName: "error",
	__defaultColor: "#dc2626",
	displayName: "UiError"
}), Pn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26a102 102 0 1 0 102 102A102.12 102.12 0 0 0 128 26m0 192a90 90 0 1 1 90-90a90.1 90.1 0 0 1-90 90"
	})
}), {
	__source: "ph:circle-light",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "circle-filled",
	displayName: "UiCircleFilled"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M232 128A104 104 0 1 1 128 24a104.13 104.13 0 0 1 104 104"
	})
}), {
	__source: "ph:circle-fill",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "circle-filled",
	displayName: "UiCircleFilledFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiDebug.js
var Fn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M146 92a10 10 0 1 1 10 10a10 10 0 0 1-10-10m-46-10a10 10 0 1 0 10 10a10 10 0 0 0-10-10m146 46a6 6 0 0 1-6 6h-26v10a85.9 85.9 0 0 1-3.45 24.08l23.85 10.42a6 6 0 0 1-4.8 11l-23.23-10.15a86 86 0 0 1-156.74 0L26.4 189.5a6 6 0 1 1-4.8-11l23.85-10.42A85.9 85.9 0 0 1 42 144v-10H16a6 6 0 0 1 0-12h26v-10a85.9 85.9 0 0 1 3.45-24.08L21.6 77.5a6 6 0 0 1 4.8-11l23.23 10.15a86 86 0 0 1 156.74 0L229.6 66.5a6 6 0 1 1 4.8 11l-23.85 10.42A85.9 85.9 0 0 1 214 112v10h26a6 6 0 0 1 6 6m-192-6h148v-10a74 74 0 0 0-148 0Zm68 95.74V134H54v10a74.09 74.09 0 0 0 68 73.74M202 134h-68v83.74A74.09 74.09 0 0 0 202 144Z"
	})
}), {
	__source: "ph:bug-light",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "debug",
	displayName: "UiDebug"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M168 92a12 12 0 1 1-12-12a12 12 0 0 1 12 12m-68-12a12 12 0 1 0 12 12a12 12 0 0 0-12-12m116 64a87.8 87.8 0 0 1-3 23l22.24 9.72A8 8 0 0 1 232 192a7.9 7.9 0 0 1-3.2-.67L207.38 182a88 88 0 0 1-158.76 0l-21.42 9.33a7.9 7.9 0 0 1-3.2.67a8 8 0 0 1-3.2-15.33L43 167a87.8 87.8 0 0 1-3-23v-8H16a8 8 0 0 1 0-16h24v-8a87.8 87.8 0 0 1 3-23l-22.2-9.67a8 8 0 1 1 6.4-14.66L48.62 74a88 88 0 0 1 158.76 0l21.42-9.36a8 8 0 0 1 6.4 14.66L213 89.05a87.8 87.8 0 0 1 3 23v8h24a8 8 0 0 1 0 16h-24Zm-80 0a8 8 0 0 0-16 0v64a8 8 0 0 0 16 0Zm64-32a72 72 0 0 0-144 0v8h144Z"
	})
}), {
	__source: "ph:bug-fill",
	__viewBox: "0 0 256 256",
	__group: "health-status",
	__consumerName: "debug",
	displayName: "UiDebugFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiKey.js
var In = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M215.15 40.85A78 78 0 0 0 86.2 121.31l-56.1 56.1a13.94 13.94 0 0 0-4.1 9.9V216a14 14 0 0 0 14 14h32a6 6 0 0 0 6-6v-18h18a6 6 0 0 0 6-6v-18h18a6 6 0 0 0 4.24-1.76l10.45-10.44A77.6 77.6 0 0 0 160 174h.1a78 78 0 0 0 55.05-133.15M226 98.16c-1.12 35.16-30.67 63.8-65.88 63.84a65.9 65.9 0 0 1-24.51-4.67a6 6 0 0 0-6.64 1.26L117.51 170H96a6 6 0 0 0-6 6v18H72a6 6 0 0 0-6 6v18H40a2 2 0 0 1-2-2v-28.69a2 2 0 0 1 .58-1.41l58.83-58.83a6 6 0 0 0 1.26-6.64A65.6 65.6 0 0 1 94 95.92c0-35.21 28.68-64.76 63.83-65.92A66 66 0 0 1 226 98.16M190 76a10 10 0 1 1-10-10a10 10 0 0 1 10 10"
	})
}), {
	__source: "ph:key-light",
	__viewBox: "0 0 256 256",
	__group: "security-auth",
	__consumerName: "key",
	displayName: "UiKey"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M216.57 39.43a80 80 0 0 0-132.66 81.35L28.69 176A15.86 15.86 0 0 0 24 187.31V216a16 16 0 0 0 16 16h32a8 8 0 0 0 8-8v-16h16a8 8 0 0 0 8-8v-16h16a8 8 0 0 0 5.66-2.34l9.56-9.57A79.7 79.7 0 0 0 160 176h.1a80 80 0 0 0 56.47-136.57M180 92a16 16 0 1 1 16-16a16 16 0 0 1-16 16"
	})
}), {
	__source: "ph:key-fill",
	__viewBox: "0 0 256 256",
	__group: "security-auth",
	__consumerName: "key",
	displayName: "UiKeyFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiChartBar.js
var Ln = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M224 202h-10V40a6 6 0 0 0-6-6h-56a6 6 0 0 0-6 6v42H96a6 6 0 0 0-6 6v42H48a6 6 0 0 0-6 6v66H32a6 6 0 0 0 0 12h192a6 6 0 0 0 0-12M158 46h44v156h-44Zm-56 48h44v108h-44Zm-48 48h36v60H54Z"
	})
}), {
	__source: "ph:chart-bar-light",
	__viewBox: "0 0 256 256",
	__group: "data-analytics",
	__consumerName: "chart-bar",
	displayName: "UiChartBar"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M232 208a8 8 0 0 1-8 8H32a8 8 0 0 1 0-16h8v-64a8 8 0 0 1 8-8h24a8 8 0 0 1 8 8v64h16V88a8 8 0 0 1 8-8h32a8 8 0 0 1 8 8v112h16V40a8 8 0 0 1 8-8h40a8 8 0 0 1 8 8v160h8a8 8 0 0 1 8 8"
	})
}), {
	__source: "ph:chart-bar-fill",
	__viewBox: "0 0 256 256",
	__group: "data-analytics",
	__consumerName: "chart-bar",
	displayName: "UiChartBarFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiGitGraph.js
var Rn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M200 154a29.87 29.87 0 0 0-19.5 7.23l-25.62-19.93A29.8 29.8 0 0 0 158 128a31 31 0 0 0-.22-3.6L174 119a30 30 0 1 0-4-15a31 31 0 0 0 .22 3.6L154 113a29.91 29.91 0 0 0-32.42-14.31l-8.14-18.3a30 30 0 1 0-11 4.88l8.14 18.3a29.92 29.92 0 0 0-8.52 39.43L74 168a30.08 30.08 0 1 0 8 9l28-25a29.91 29.91 0 0 0 37.47-1.23l25.62 19.93A30 30 0 1 0 200 154m0-68a18 18 0 1 1-18 18a18 18 0 0 1 18-18M78 56a18 18 0 1 1 18 18a18 18 0 0 1-18-18M56 210a18 18 0 1 1 18-18a18 18 0 0 1-18 18m72-64a18 18 0 1 1 18-18a18 18 0 0 1-18 18m72 56a18 18 0 1 1 18-18a18 18 0 0 1-18 18"
	})
}), {
	__source: "ph:graph-light",
	__viewBox: "0 0 256 256",
	__group: "data-analytics",
	__consumerName: "git-graph",
	displayName: "UiGitGraph"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M200 152a31.84 31.84 0 0 0-19.53 6.68l-23.11-18A31.65 31.65 0 0 0 160 128c0-.74 0-1.48-.08-2.21l13.23-4.41A32 32 0 1 0 168 104c0 .74 0 1.48.08 2.21l-13.23 4.41A32 32 0 0 0 128 96a32.6 32.6 0 0 0-5.27.44L115.89 81A32 32 0 1 0 96 88a32.6 32.6 0 0 0 5.27-.44l6.84 15.4a31.92 31.92 0 0 0-8.57 39.64l-25.71 22.84a32.06 32.06 0 1 0 10.63 12l25.71-22.84a31.91 31.91 0 0 0 37.36-1.24l23.11 18A31.65 31.65 0 0 0 168 184a32 32 0 1 0 32-32m0-64a16 16 0 1 1-16 16a16 16 0 0 1 16-16M80 56a16 16 0 1 1 16 16a16 16 0 0 1-16-16M56 208a16 16 0 1 1 16-16a16 16 0 0 1-16 16m144-8a16 16 0 1 1 16-16a16 16 0 0 1-16 16"
	})
}), {
	__source: "ph:graph-fill",
	__viewBox: "0 0 256 256",
	__group: "data-analytics",
	__consumerName: "git-graph",
	displayName: "UiGitGraphFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiPause.js
var zn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, z.jsx)("rect", {
			x: "3.5",
			y: "2.5",
			width: "3",
			height: "11",
			rx: "0.5",
			stroke: "#6C707E"
		}), /* @__PURE__ */ (0, z.jsx)("rect", {
			x: "9.5",
			y: "2.5",
			width: "3",
			height: "11",
			rx: "0.5",
			stroke: "#6C707E"
		})]
	})
}), {
	__source: "jb-expui-run:pause",
	__viewBox: "0 0 16 16",
	__group: "runtime-process",
	__consumerName: "pause",
	displayName: "UiPause"
}), Bn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M200 34a6 6 0 0 0-6 6v72.84L71.37 36.14a14 14 0 0 0-14.21-.37A13.69 13.69 0 0 0 50 47.88v160.24a13.69 13.69 0 0 0 7.16 12.11a14 14 0 0 0 14.21-.37L194 143.17V216a6 6 0 0 0 12 0V40a6 6 0 0 0-6-6m-6.88 95.56L65 209.69a2 2 0 0 1-2 .05a1.79 1.79 0 0 1-1-1.62V47.88a1.79 1.79 0 0 1 1-1.62a2.1 2.1 0 0 1 1-.26a2 2 0 0 1 1 .31l128.12 80.13a1.82 1.82 0 0 1 0 3.12"
	})
}), {
	__source: "ph:skip-forward-light",
	__viewBox: "0 0 256 256",
	__group: "runtime-process",
	__consumerName: "skip-forward",
	displayName: "UiSkipForward"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M208 40v176a8 8 0 0 1-16 0v-69.23L72.43 221.55A15.95 15.95 0 0 1 48 208.12V47.88a15.95 15.95 0 0 1 24.43-13.43L192 109.23V40a8 8 0 0 1 16 0"
	})
}), {
	__source: "ph:skip-forward-fill",
	__viewBox: "0 0 256 256",
	__group: "runtime-process",
	__consumerName: "skip-forward",
	displayName: "UiSkipForwardFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiSkipCircle.js
var Vn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M8 0a8 8 0 1 1 0 16A8 8 0 0 1 8 0M1.5 8a6.5 6.5 0 1 0 13 0a6.5 6.5 0 0 0-13 0m9.78-2.22l-5.5 5.5a.749.749 0 0 1-1.275-.326a.75.75 0 0 1 .215-.734l5.5-5.5a.75.75 0 0 1 1.042.018a.75.75 0 0 1 .018 1.042"
	})
}), {
	__source: "octicon:skip-16",
	__viewBox: "0 0 16 16",
	__group: "runtime-process",
	__consumerName: "skip-circle",
	displayName: "UiSkipCircle"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M0 8a8 8 0 1 1 16 0A8 8 0 0 1 0 8m11.333-2.167a.825.825 0 0 0-1.166-1.166l-5.5 5.5a.825.825 0 0 0 1.166 1.166Z"
	})
}), {
	__source: "octicon:skip-fill-16",
	__viewBox: "0 0 16 16",
	__group: "runtime-process",
	__consumerName: "skip-circle",
	displayName: "UiSkipCircleFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiHistory.js
var Hn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M134 80v44.6l37.09 22.25a6 6 0 0 1-6.18 10.3l-40-24A6 6 0 0 1 122 128V80a6 6 0 0 1 12 0m-6-46a93.4 93.4 0 0 0-66.49 27.56c-8.58 8.68-16 17-23.51 25.8V64a6 6 0 0 0-12 0v40a6 6 0 0 0 6 6h40a6 6 0 0 0 0-12H44.73C52.86 88.29 60.79 79.35 70 70a82 82 0 1 1 1.7 117.62a6 6 0 1 0-8.24 8.72A94 94 0 1 0 128 34"
	})
}), {
	__source: "ph:clock-counter-clockwise-light",
	__viewBox: "0 0 256 256",
	__group: "runtime-process",
	__consumerName: "history",
	displayName: "UiHistory"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M224 128a96 96 0 0 1-161.89 69.82a8 8 0 1 1 11-11.64a80 80 0 1 0-1.68-114.75A439 439 0 0 0 61.35 82l16.31 16.34A8 8 0 0 1 72 112H32a8 8 0 0 1-8-8V64a8 8 0 0 1 13.66-5.66L50 70.7c3.22-3.49 6.54-7 10.06-10.55A96 96 0 0 1 224 128m-96-56a8 8 0 0 0-8 8v48a8 8 0 0 0 3.88 6.86l40 24a8 8 0 1 0 8.24-13.72L136 123.47V80a8 8 0 0 0-8-8"
	})
}), {
	__source: "ph:clock-counter-clockwise-fill",
	__viewBox: "0 0 256 256",
	__group: "runtime-process",
	__consumerName: "history",
	displayName: "UiHistoryFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiClass.js
var Un = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 16 16",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsxs)("g", {
		fill: "none",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "8",
			cy: "8",
			r: "6.5",
			fill: "#E7EFFD",
			stroke: "#3574F0"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M8.13295 11.5C9.61223 11.5 10.8836 10.6105 11.2075 9.33909H10.2213C9.90229 10.0739 9.11914 10.6057 8.13295 10.6057C6.77936 10.6057 5.80284 9.51796 5.80284 8C5.80284 6.48204 6.77936 5.39434 8.13295 5.39434C9.11914 5.39434 9.90229 5.92611 10.2213 6.66091H11.2075C10.8836 5.3895 9.61223 4.5 8.13295 4.5C6.21859 4.5 4.79248 5.99378 4.79248 8C4.79248 10.0062 6.21859 11.5 8.13295 11.5Z",
			fill: "#3574F0"
		})]
	})
}), {
	__source: "jb-expui-nodes:class",
	__viewBox: "0 0 16 16",
	__group: "uir-ast-code",
	__consumerName: "uir-class",
	displayName: "UiClass"
}), Wn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 32 32",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		d: "M4.014 14.976a2.5 2.5 0 0 0 1.567-.518a2.38 2.38 0 0 0 .805-1.358a15.3 15.3 0 0 0 .214-2.944q.012-2.085.075-2.747a5.2 5.2 0 0 1 .418-1.686a3 3 0 0 1 .755-1.018A3.05 3.05 0 0 1 9 4.125A6.8 6.8 0 0 1 10.544 4h.7v1.96h-.387a2.34 2.34 0 0 0-1.723.468a3.4 3.4 0 0 0-.425 2.092a36 36 0 0 1-.137 4.133a4.7 4.7 0 0 1-.768 2.06A4.6 4.6 0 0 1 6.1 16a3.8 3.8 0 0 1 1.992 1.754a8.9 8.9 0 0 1 .618 3.865q0 2.435.05 2.9a1.76 1.76 0 0 0 .504 1.181a2.64 2.64 0 0 0 1.592.337h.387V28h-.7a5.7 5.7 0 0 1-1.773-.2a2.97 2.97 0 0 1-1.324-.93a3.35 3.35 0 0 1-.681-1.63a24 24 0 0 1-.165-3.234a16.5 16.5 0 0 0-.214-3.106a2.4 2.4 0 0 0-.805-1.361a2.5 2.5 0 0 0-1.567-.524Zm23.972 2.035a2.5 2.5 0 0 0-1.567.524a2.4 2.4 0 0 0-.805 1.361a16.5 16.5 0 0 0-.212 3.109a24 24 0 0 1-.169 3.234a3.35 3.35 0 0 1-.681 1.63a2.97 2.97 0 0 1-1.324.93a5.7 5.7 0 0 1-1.773.2h-.7V26.04h.387a2.64 2.64 0 0 0 1.592-.337a1.76 1.76 0 0 0 .506-1.186q.05-.462.05-2.9a8.9 8.9 0 0 1 .618-3.865A3.8 3.8 0 0 1 25.9 16a4.6 4.6 0 0 1-1.7-1.286a4.7 4.7 0 0 1-.768-2.06a36 36 0 0 1-.137-4.133a3.4 3.4 0 0 0-.425-2.092a2.34 2.34 0 0 0-1.723-.468h-.387V4h.7a6.8 6.8 0 0 1 1.54.125a3.05 3.05 0 0 1 1.149.581a3 3 0 0 1 .755 1.018a5.2 5.2 0 0 1 .418 1.686q.062.662.075 2.747a15.3 15.3 0 0 0 .212 2.947a2.38 2.38 0 0 0 .805 1.355a2.5 2.5 0 0 0 1.567.518Z",
		fill: "#E5A505"
	})
}), {
	__source: "incumbent",
	__viewBox: "0 0 32 32",
	__group: "files-code",
	__consumerName: "json",
	displayName: "UiJson"
}), Gn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 32 32",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		d: "M2.5 7.955h27v16.091h-27z",
		fill: "none",
		stroke: "#755838"
	}), /* @__PURE__ */ (0, z.jsx)("path", {
		d: "M5.909 20.636v-9.272h2.727l2.728 3.409l2.727-3.409h2.727v9.272h-2.727v-5.318l-2.727 3.409l-2.728-3.409v5.318zm17.046 0l-4.091-4.5h2.727v-4.772h2.727v4.772h2.727z",
		fill: "#755838"
	})]
}), {
	__source: "incumbent",
	__viewBox: "0 0 32 32",
	__group: "files-code",
	__consumerName: "markdown",
	displayName: "UiMarkdown"
}), Kn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsxs)("g", {
		fill: "none",
		stroke: "currentColor",
		strokeLinecap: "round",
		strokeLinejoin: "round",
		strokeWidth: "2",
		children: [/* @__PURE__ */ (0, z.jsx)("path", { d: "M6 22a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8v12a2 2 0 0 1-2 2z" }), /* @__PURE__ */ (0, z.jsx)("path", { d: "M14 2v5a1 1 0 0 0 1 1h5M8 13h2m4 0h2m-8 4h2m4 0h2" })]
	})
}), {
	__source: "lucide:file-spreadsheet",
	__viewBox: "0 0 24 24",
	__group: "files-code",
	__consumerName: "file-spreadsheet",
	displayName: "UiFileSpreadsheet"
}), qn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M224.91 69.75a6 6 0 0 0-9.63-2.16l-41.07 37.9l-19.51-4.19l-4.19-19.51l37.9-41.07a6 6 0 0 0-2.16-9.63a70 70 0 0 0-89.77 94.39l-61.39 53c-.11.09-.21.19-.32.3a30 30 0 0 0 42.43 42.45c.11-.11.21-.21.3-.32l53-61.39a70 70 0 0 0 94.39-89.77ZM160 154a58 58 0 0 1-28-7.22a6 6 0 0 0-7.45 1.33l-55.98 64.77a18 18 0 0 1-25.45-25.45l64.76-55.94a6 6 0 0 0 1.32-7.49a58 58 0 0 1 64-84.53l-33.62 36.46a6 6 0 0 0-1.45 5.33l5.65 26.35a6 6 0 0 0 4.61 4.61l26.35 5.65a6 6 0 0 0 5.33-1.45l36.42-33.62A58.06 58.06 0 0 1 160 154"
	})
}), {
	__source: "ph:wrench-light",
	__viewBox: "0 0 256 256",
	__group: "dev-tools",
	__consumerName: "wrench",
	displayName: "UiWrench"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M232 96a72 72 0 0 1-100.94 66L79 222.22c-.12.14-.26.29-.39.42a32 32 0 0 1-45.26-45.26c.14-.13.28-.27.43-.39L94 124.94a72.07 72.07 0 0 1 83.54-98.78a8 8 0 0 1 3.93 13.19L144 80l5.66 26.35L176 112l40.65-37.52a8 8 0 0 1 13.19 3.93A72.6 72.6 0 0 1 232 96"
	})
}), {
	__source: "ph:wrench-fill",
	__viewBox: "0 0 256 256",
	__group: "dev-tools",
	__consumerName: "wrench",
	displayName: "UiWrenchFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiServerProcess.js
var Jn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M208 138H48a14 14 0 0 0-14 14v48a14 14 0 0 0 14 14h160a14 14 0 0 0 14-14v-48a14 14 0 0 0-14-14m2 62a2 2 0 0 1-2 2H48a2 2 0 0 1-2-2v-48a2 2 0 0 1 2-2h160a2 2 0 0 1 2 2Zm-2-158H48a14 14 0 0 0-14 14v48a14 14 0 0 0 14 14h160a14 14 0 0 0 14-14V56a14 14 0 0 0-14-14m2 62a2 2 0 0 1-2 2H48a2 2 0 0 1-2-2V56a2 2 0 0 1 2-2h160a2 2 0 0 1 2 2Zm-20-24a10 10 0 1 1-10-10a10 10 0 0 1 10 10m0 96a10 10 0 1 1-10-10a10 10 0 0 1 10 10"
	})
}), {
	__source: "ph:hard-drives-light",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "server-process",
	displayName: "UiServerProcess"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M208 40H48a16 16 0 0 0-16 16v48a16 16 0 0 0 16 16h160a16 16 0 0 0 16-16V56a16 16 0 0 0-16-16m-28 52a12 12 0 1 1 12-12a12 12 0 0 1-12 12m28 44H48a16 16 0 0 0-16 16v48a16 16 0 0 0 16 16h160a16 16 0 0 0 16-16v-48a16 16 0 0 0-16-16m-28 52a12 12 0 1 1 12-12a12 12 0 0 1-12 12"
	})
}), {
	__source: "ph:hard-drives-fill",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "server-process",
	displayName: "UiServerProcessFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiDatabase.js
var Yn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26c-52.71 0-94 23.72-94 54v96c0 30.28 41.29 54 94 54s94-23.72 94-54V80c0-30.28-41.29-54-94-54m0 12c44.45 0 82 19.23 82 42s-37.55 42-82 42s-82-19.23-82-42s37.55-42 82-42m82 138c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 171.16 92.37 182 128 182s66-10.84 82-27.21Zm0-48c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 123.16 92.37 134 128 134s66-10.84 82-27.21Z"
	})
}), {
	__source: "ph:database-light",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabase"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 24c-53.83 0-96 24.6-96 56v96c0 31.4 42.17 56 96 56s96-24.6 96-56V80c0-31.4-42.17-56-96-56m80 104c0 9.62-7.88 19.43-21.61 26.92C170.93 163.35 150.19 168 128 168s-42.93-4.65-58.39-13.08C55.88 147.43 48 137.62 48 128v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64Zm-21.61 74.92C170.93 211.35 150.19 216 128 216s-42.93-4.65-58.39-13.08C55.88 195.43 48 185.62 48 176v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64V176c0 9.62-7.88 19.43-21.61 26.92"
	})
}), {
	__source: "ph:database-fill",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseFilled"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26c-52.71 0-94 23.72-94 54v96c0 30.28 41.29 54 94 54s94-23.72 94-54V80c0-30.28-41.29-54-94-54m0 12c44.45 0 82 19.23 82 42s-37.55 42-82 42s-82-19.23-82-42s37.55-42 82-42m82 138c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 171.16 92.37 182 128 182s66-10.84 82-27.21Zm0-48c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 123.16 92.37 134 128 134s66-10.84 82-27.21Z"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#16a34a",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M12 4v16M4 12h16",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-light + plus marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabasePlus"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 24c-53.83 0-96 24.6-96 56v96c0 31.4 42.17 56 96 56s96-24.6 96-56V80c0-31.4-42.17-56-96-56m80 104c0 9.62-7.88 19.43-21.61 26.92C170.93 163.35 150.19 168 128 168s-42.93-4.65-58.39-13.08C55.88 147.43 48 137.62 48 128v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64Zm-21.61 74.92C170.93 211.35 150.19 216 128 216s-42.93-4.65-58.39-13.08C55.88 195.43 48 185.62 48 176v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64V176c0 9.62-7.88 19.43-21.61 26.92"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#16a34a",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M12 4v16M4 12h16",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-fill + plus marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabasePlusFilled"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26c-52.71 0-94 23.72-94 54v96c0 30.28 41.29 54 94 54s94-23.72 94-54V80c0-30.28-41.29-54-94-54m0 12c44.45 0 82 19.23 82 42s-37.55 42-82 42s-82-19.23-82-42s37.55-42 82-42m82 138c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 171.16 92.37 182 128 182s66-10.84 82-27.21Zm0-48c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 123.16 92.37 134 128 134s66-10.84 82-27.21Z"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#dc2626",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M4 12h16",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-light + minus marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseMinus"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 24c-53.83 0-96 24.6-96 56v96c0 31.4 42.17 56 96 56s96-24.6 96-56V80c0-31.4-42.17-56-96-56m80 104c0 9.62-7.88 19.43-21.61 26.92C170.93 163.35 150.19 168 128 168s-42.93-4.65-58.39-13.08C55.88 147.43 48 137.62 48 128v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64Zm-21.61 74.92C170.93 211.35 150.19 216 128 216s-42.93-4.65-58.39-13.08C55.88 195.43 48 185.62 48 176v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64V176c0 9.62-7.88 19.43-21.61 26.92"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#dc2626",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M4 12h16",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-fill + minus marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseMinusFilled"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26c-52.71 0-94 23.72-94 54v96c0 30.28 41.29 54 94 54s94-23.72 94-54V80c0-30.28-41.29-54-94-54m0 12c44.45 0 82 19.23 82 42s-37.55 42-82 42s-82-19.23-82-42s37.55-42 82-42m82 138c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 171.16 92.37 182 128 182s66-10.84 82-27.21Zm0-48c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 123.16 92.37 134 128 134s66-10.84 82-27.21Z"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#16a34a",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M5 13l4 4 10-10",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			strokeLinejoin: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-light + tick marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseCheck"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 24c-53.83 0-96 24.6-96 56v96c0 31.4 42.17 56 96 56s96-24.6 96-56V80c0-31.4-42.17-56-96-56m80 104c0 9.62-7.88 19.43-21.61 26.92C170.93 163.35 150.19 168 128 168s-42.93-4.65-58.39-13.08C55.88 147.43 48 137.62 48 128v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64Zm-21.61 74.92C170.93 211.35 150.19 216 128 216s-42.93-4.65-58.39-13.08C55.88 195.43 48 185.62 48 176v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64V176c0 9.62-7.88 19.43-21.61 26.92"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#16a34a",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M5 13l4 4 10-10",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			strokeLinejoin: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-fill + tick marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseCheckFilled"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26c-52.71 0-94 23.72-94 54v96c0 30.28 41.29 54 94 54s94-23.72 94-54V80c0-30.28-41.29-54-94-54m0 12c44.45 0 82 19.23 82 42s-37.55 42-82 42s-82-19.23-82-42s37.55-42 82-42m82 138c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 171.16 92.37 182 128 182s66-10.84 82-27.21Zm0-48c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 123.16 92.37 134 128 134s66-10.84 82-27.21Z"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#dc2626",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M6 6l12 12M18 6L6 18",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-light + cross marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseCross"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 24c-53.83 0-96 24.6-96 56v96c0 31.4 42.17 56 96 56s96-24.6 96-56V80c0-31.4-42.17-56-96-56m80 104c0 9.62-7.88 19.43-21.61 26.92C170.93 163.35 150.19 168 128 168s-42.93-4.65-58.39-13.08C55.88 147.43 48 137.62 48 128v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64Zm-21.61 74.92C170.93 211.35 150.19 216 128 216s-42.93-4.65-58.39-13.08C55.88 195.43 48 185.62 48 176v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64V176c0 9.62-7.88 19.43-21.61 26.92"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#dc2626",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M6 6l12 12M18 6L6 18",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-fill + cross marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseCrossFilled"
});
var Xn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26c-52.71 0-94 23.72-94 54v96c0 30.28 41.29 54 94 54s94-23.72 94-54V80c0-30.28-41.29-54-94-54m0 12c44.45 0 82 19.23 82 42s-37.55 42-82 42s-82-19.23-82-42s37.55-42 82-42m82 138c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 171.16 92.37 182 128 182s66-10.84 82-27.21Zm0-48c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 123.16 92.37 134 128 134s66-10.84 82-27.21Z"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#dc2626",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M5 7h14M9 7V5a1 1 0 011-1h4a1 1 0 011 1v2M7 7l1 12a2 2 0 002 2h4a2 2 0 002-2l1-12",
			stroke: "currentColor",
			strokeWidth: "2",
			strokeLinecap: "round",
			strokeLinejoin: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-light + trash marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseTrash"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 24c-53.83 0-96 24.6-96 56v96c0 31.4 42.17 56 96 56s96-24.6 96-56V80c0-31.4-42.17-56-96-56m80 104c0 9.62-7.88 19.43-21.61 26.92C170.93 163.35 150.19 168 128 168s-42.93-4.65-58.39-13.08C55.88 147.43 48 137.62 48 128v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64Zm-21.61 74.92C170.93 211.35 150.19 216 128 216s-42.93-4.65-58.39-13.08C55.88 195.43 48 185.62 48 176v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64V176c0 9.62-7.88 19.43-21.61 26.92"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#dc2626",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M5 7h14M9 7V5a1 1 0 011-1h4a1 1 0 011 1v2M7 7l1 12a2 2 0 002 2h4a2 2 0 002-2l1-12",
			stroke: "currentColor",
			strokeWidth: "2",
			strokeLinecap: "round",
			strokeLinejoin: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-fill + trash marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseTrashFilled"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26c-52.71 0-94 23.72-94 54v96c0 30.28 41.29 54 94 54s94-23.72 94-54V80c0-30.28-41.29-54-94-54m0 12c44.45 0 82 19.23 82 42s-37.55 42-82 42s-82-19.23-82-42s37.55-42 82-42m82 138c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 171.16 92.37 182 128 182s66-10.84 82-27.21Zm0-48c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 123.16 92.37 134 128 134s66-10.84 82-27.21Z"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#d97706",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M6 4h12v3l-5 5 5 5v3H6v-3l5-5-5-5V4z",
			fill: "currentColor",
			stroke: "currentColor",
			strokeWidth: "1",
			strokeLinejoin: "round"
		})]
	})]
}), {
	__source: "ph:database-light + hourglass marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabasePending"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 24c-53.83 0-96 24.6-96 56v96c0 31.4 42.17 56 96 56s96-24.6 96-56V80c0-31.4-42.17-56-96-56m80 104c0 9.62-7.88 19.43-21.61 26.92C170.93 163.35 150.19 168 128 168s-42.93-4.65-58.39-13.08C55.88 147.43 48 137.62 48 128v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64Zm-21.61 74.92C170.93 211.35 150.19 216 128 216s-42.93-4.65-58.39-13.08C55.88 195.43 48 185.62 48 176v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64V176c0 9.62-7.88 19.43-21.61 26.92"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#d97706",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M6 4h12v3l-5 5 5 5v3H6v-3l5-5-5-5V4z",
			fill: "currentColor",
			stroke: "currentColor",
			strokeWidth: "1",
			strokeLinejoin: "round"
		})]
	})]
}), {
	__source: "ph:database-fill + hourglass marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabasePendingFilled"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26c-52.71 0-94 23.72-94 54v96c0 30.28 41.29 54 94 54s94-23.72 94-54V80c0-30.28-41.29-54-94-54m0 12c44.45 0 82 19.23 82 42s-37.55 42-82 42s-82-19.23-82-42s37.55-42 82-42m82 138c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 171.16 92.37 182 128 182s66-10.84 82-27.21Zm0-48c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 123.16 92.37 134 128 134s66-10.84 82-27.21Z"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#0ea5e9",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M12 8.5v.01M11 12h1v5h1",
			stroke: "currentColor",
			strokeWidth: "2.5",
			strokeLinecap: "round",
			strokeLinejoin: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-light + info marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseInfo"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 24c-53.83 0-96 24.6-96 56v96c0 31.4 42.17 56 96 56s96-24.6 96-56V80c0-31.4-42.17-56-96-56m80 104c0 9.62-7.88 19.43-21.61 26.92C170.93 163.35 150.19 168 128 168s-42.93-4.65-58.39-13.08C55.88 147.43 48 137.62 48 128v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64Zm-21.61 74.92C170.93 211.35 150.19 216 128 216s-42.93-4.65-58.39-13.08C55.88 195.43 48 185.62 48 176v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64V176c0 9.62-7.88 19.43-21.61 26.92"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#0ea5e9",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M12 8.5v.01M11 12h1v5h1",
			stroke: "currentColor",
			strokeWidth: "2.5",
			strokeLinecap: "round",
			strokeLinejoin: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-fill + info marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseInfoFilled"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26c-52.71 0-94 23.72-94 54v96c0 30.28 41.29 54 94 54s94-23.72 94-54V80c0-30.28-41.29-54-94-54m0 12c44.45 0 82 19.23 82 42s-37.55 42-82 42s-82-19.23-82-42s37.55-42 82-42m82 138c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 171.16 92.37 182 128 182s66-10.84 82-27.21Zm0-48c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 123.16 92.37 134 128 134s66-10.84 82-27.21Z"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#d97706",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M12 7v6M12 16v.01",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-light + warning marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseWarning"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 24c-53.83 0-96 24.6-96 56v96c0 31.4 42.17 56 96 56s96-24.6 96-56V80c0-31.4-42.17-56-96-56m80 104c0 9.62-7.88 19.43-21.61 26.92C170.93 163.35 150.19 168 128 168s-42.93-4.65-58.39-13.08C55.88 147.43 48 137.62 48 128v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64Zm-21.61 74.92C170.93 211.35 150.19 216 128 216s-42.93-4.65-58.39-13.08C55.88 195.43 48 185.62 48 176v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64V176c0 9.62-7.88 19.43-21.61 26.92"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#d97706",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M12 7v6M12 16v.01",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-fill + warning marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseWarningFilled"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26c-52.71 0-94 23.72-94 54v96c0 30.28 41.29 54 94 54s94-23.72 94-54V80c0-30.28-41.29-54-94-54m0 12c44.45 0 82 19.23 82 42s-37.55 42-82 42s-82-19.23-82-42s37.55-42 82-42m82 138c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 171.16 92.37 182 128 182s66-10.84 82-27.21Zm0-48c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 123.16 92.37 134 128 134s66-10.84 82-27.21Z"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#dc2626",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M7 7l10 10M17 7L7 17",
			stroke: "currentColor",
			strokeWidth: "3.5",
			strokeLinecap: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-light + error marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseError"
}), Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 24c-53.83 0-96 24.6-96 56v96c0 31.4 42.17 56 96 56s96-24.6 96-56V80c0-31.4-42.17-56-96-56m80 104c0 9.62-7.88 19.43-21.61 26.92C170.93 163.35 150.19 168 128 168s-42.93-4.65-58.39-13.08C55.88 147.43 48 137.62 48 128v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64Zm-21.61 74.92C170.93 211.35 150.19 216 128 216s-42.93-4.65-58.39-13.08C55.88 195.43 48 185.62 48 176v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64V176c0 9.62-7.88 19.43-21.61 26.92"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#dc2626",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M7 7l10 10M17 7L7 17",
			stroke: "currentColor",
			strokeWidth: "3.5",
			strokeLinecap: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-fill + error marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseErrorFilled"
});
var Zn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26c-52.71 0-94 23.72-94 54v96c0 30.28 41.29 54 94 54s94-23.72 94-54V80c0-30.28-41.29-54-94-54m0 12c44.45 0 82 19.23 82 42s-37.55 42-82 42s-82-19.23-82-42s37.55-42 82-42m82 138c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 171.16 92.37 182 128 182s66-10.84 82-27.21Zm0-48c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 123.16 92.37 134 128 134s66-10.84 82-27.21Z"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#16a34a",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M12 19V6M6 11l6-5l6 5",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			strokeLinejoin: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-light + up marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseUp"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 24c-53.83 0-96 24.6-96 56v96c0 31.4 42.17 56 96 56s96-24.6 96-56V80c0-31.4-42.17-56-96-56m80 104c0 9.62-7.88 19.43-21.61 26.92C170.93 163.35 150.19 168 128 168s-42.93-4.65-58.39-13.08C55.88 147.43 48 137.62 48 128v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64Zm-21.61 74.92C170.93 211.35 150.19 216 128 216s-42.93-4.65-58.39-13.08C55.88 195.43 48 185.62 48 176v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64V176c0 9.62-7.88 19.43-21.61 26.92"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#16a34a",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M12 19V6M6 11l6-5l6 5",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			strokeLinejoin: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-fill + up marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseUpFilled"
});
var Qn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26c-52.71 0-94 23.72-94 54v96c0 30.28 41.29 54 94 54s94-23.72 94-54V80c0-30.28-41.29-54-94-54m0 12c44.45 0 82 19.23 82 42s-37.55 42-82 42s-82-19.23-82-42s37.55-42 82-42m82 138c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 171.16 92.37 182 128 182s66-10.84 82-27.21Zm0-48c0 22.77-37.55 42-82 42s-82-19.23-82-42v-21.21C62 123.16 92.37 134 128 134s66-10.84 82-27.21Z"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#0ea5e9",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M12 5v13M6 13l6 5l6-5",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			strokeLinejoin: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-light + down marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseDown"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: [/* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 24c-53.83 0-96 24.6-96 56v96c0 31.4 42.17 56 96 56s96-24.6 96-56V80c0-31.4-42.17-56-96-56m80 104c0 9.62-7.88 19.43-21.61 26.92C170.93 163.35 150.19 168 128 168s-42.93-4.65-58.39-13.08C55.88 147.43 48 137.62 48 128v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64Zm-21.61 74.92C170.93 211.35 150.19 216 128 216s-42.93-4.65-58.39-13.08C55.88 195.43 48 185.62 48 176v-16.64c17.06 15 46.23 24.64 80 24.64s62.94-9.68 80-24.64V176c0 9.62-7.88 19.43-21.61 26.92"
	}), /* @__PURE__ */ (0, z.jsxs)("g", {
		transform: "translate(130.560 130.560) scale(4.8000)",
		color: "#0ea5e9",
		children: [/* @__PURE__ */ (0, z.jsx)("circle", {
			cx: "12",
			cy: "12",
			r: "11",
			fill: "white"
		}), /* @__PURE__ */ (0, z.jsx)("path", {
			d: "M12 5v13M6 13l6 5l6-5",
			stroke: "currentColor",
			strokeWidth: "3",
			strokeLinecap: "round",
			strokeLinejoin: "round",
			fill: "none"
		})]
	})]
}), {
	__source: "ph:database-fill + down marker",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "database",
	displayName: "UiDatabaseDownFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiCloudDownload.js
var $n = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M246 128a85.27 85.27 0 0 1-17.2 51.6a6 6 0 1 1-9.6-7.2A74 74 0 1 0 86 128a6 6 0 0 1-12 0a85.5 85.5 0 0 1 3.91-25.64A51 51 0 0 0 72 102a50 50 0 0 0 0 100h24a6 6 0 0 1 0 12H72A62 62 0 1 1 82.43 90.88A86 86 0 0 1 246 128m-66.24 43.76L158 193.51V128a6 6 0 0 0-12 0v65.51l-21.76-21.75a6 6 0 0 0-8.48 8.48l32 32a6 6 0 0 0 8.48 0l32-32a6 6 0 0 0-8.48-8.48"
	})
}), {
	__source: "ph:cloud-arrow-down-light",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "cloud-download",
	displayName: "UiCloudDownload"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M247.93 124.52C246.11 77.54 207.07 40 160.06 40a88.1 88.1 0 0 0-78.77 48.67A87.5 87.5 0 0 0 72 127.73a8.18 8.18 0 0 1-7.43 8.27a8 8 0 0 1-8.57-8a103.7 103.7 0 0 1 5.34-32.92a4 4 0 0 0-4.75-5.18A64.09 64.09 0 0 0 8 152c0 35.19 29.75 64 65 64h87a88.09 88.09 0 0 0 87.93-91.48m-50.27 25.14l-32 32a8 8 0 0 1-11.32 0l-32-32a8 8 0 0 1 11.32-11.32L152 156.69V96a8 8 0 0 1 16 0v60.69l18.34-18.35a8 8 0 0 1 11.32 11.32"
	})
}), {
	__source: "ph:cloud-arrow-down-fill",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "cloud-download",
	displayName: "UiCloudDownloadFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiChip.js
var er = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M152 98h-48a6 6 0 0 0-6 6v48a6 6 0 0 0 6 6h48a6 6 0 0 0 6-6v-48a6 6 0 0 0-6-6m-6 48h-36v-36h36Zm86 0h-18v-36h18a6 6 0 0 0 0-12h-18V56a14 14 0 0 0-14-14h-42V24a6 6 0 0 0-12 0v18h-36V24a6 6 0 0 0-12 0v18H56a14 14 0 0 0-14 14v42H24a6 6 0 0 0 0 12h18v36H24a6 6 0 0 0 0 12h18v42a14 14 0 0 0 14 14h42v18a6 6 0 0 0 12 0v-18h36v18a6 6 0 0 0 12 0v-18h42a14 14 0 0 0 14-14v-42h18a6 6 0 0 0 0-12m-30 54a2 2 0 0 1-2 2H56a2 2 0 0 1-2-2V56a2 2 0 0 1 2-2h144a2 2 0 0 1 2 2Z"
	})
}), {
	__source: "ph:cpu-light",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "chip",
	displayName: "UiChip"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M104 104h48v48h-48Zm136 48a8 8 0 0 1-8 8h-16v40a16 16 0 0 1-16 16h-40v16a8 8 0 0 1-16 0v-16h-32v16a8 8 0 0 1-16 0v-16H56a16 16 0 0 1-16-16v-40H24a8 8 0 0 1 0-16h16v-32H24a8 8 0 0 1 0-16h16V56a16 16 0 0 1 16-16h40V24a8 8 0 0 1 16 0v16h32V24a8 8 0 0 1 16 0v16h40a16 16 0 0 1 16 16v40h16a8 8 0 0 1 0 16h-16v32h16a8 8 0 0 1 8 8m-72-56a8 8 0 0 0-8-8H96a8 8 0 0 0-8 8v64a8 8 0 0 0 8 8h64a8 8 0 0 0 8-8Z"
	})
}), {
	__source: "ph:cpu-fill",
	__viewBox: "0 0 256 256",
	__group: "infrastructure",
	__consumerName: "chip",
	displayName: "UiChipFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiRefresh.js
var tr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M222 48v48a6 6 0 0 1-6 6h-48a6 6 0 0 1 0-12h33.52l-18.05-18a81.5 81.5 0 0 0-57.53-24h-.46a81.5 81.5 0 0 0-57.29 23.28a6 6 0 1 1-8.38-8.58a93.38 93.38 0 0 1 65.67-26.76h.52a93.45 93.45 0 0 1 66 27.53l18 18V48a6 6 0 0 1 12 0m-34.19 136.72a81.5 81.5 0 0 1-57.29 23.34h-.46a81.5 81.5 0 0 1-57.53-24L54.48 166H88a6 6 0 0 0 0-12H40a6 6 0 0 0-6 6v48a6 6 0 0 0 12 0v-33.52l18 18.05a93.45 93.45 0 0 0 66 27.53h.52a93.38 93.38 0 0 0 65.67-26.76a6 6 0 1 0-8.38-8.58"
	})
}), {
	__source: "ph:arrows-clockwise-light",
	__viewBox: "0 0 256 256",
	__group: "actions-tools",
	__consumerName: "refresh",
	displayName: "UiRefresh"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M224 48v48a8 8 0 0 1-8 8h-48a8 8 0 0 1-5.66-13.66L180.65 72a79.48 79.48 0 0 0-54.72-22.09h-.45a79.52 79.52 0 0 0-55.89 22.8a8 8 0 0 1-11.18-11.44A96 96 0 0 1 192 60.7l18.36-18.36A8 8 0 0 1 224 48m-37.59 135.29a80 80 0 0 1-111.06.71l18.31-18.31A8 8 0 0 0 88 152H40a8 8 0 0 0-8 8v48a8 8 0 0 0 13.66 5.66L64 195.3a95.42 95.42 0 0 0 66 26.76h.53a95.36 95.36 0 0 0 67.07-27.33a8 8 0 0 0-11.18-11.44Z"
	})
}), {
	__source: "ph:arrows-clockwise-fill",
	__viewBox: "0 0 256 256",
	__group: "actions-tools",
	__consumerName: "refresh",
	displayName: "UiRefreshFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiBeaker.js
var nr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M220 200.8L158 97.48V38h10a6 6 0 0 0 0-12H88a6 6 0 0 0 0 12h10v59.48L36 200.8A14 14 0 0 0 48 222h160a14 14 0 0 0 12-21.2m-110.85-98.57a6 6 0 0 0 .85-3.09V38h36v61.14a6 6 0 0 0 .85 3.09l39.65 66.08c-12.41 3.16-30.86 3-55.79-9.66c-16.94-8.58-33-12.8-47.83-12.64ZM209.72 209a2 2 0 0 1-1.74 1H48a2 2 0 0 1-1.71-3l29-48.41c14.89-2.08 31.68 1.55 49.94 10.79C144 178.8 159.67 182 172.42 182a67.9 67.9 0 0 0 20.47-3l16.8 28a2 2 0 0 1 .03 2"
	})
}), {
	__source: "ph:flask-light",
	__viewBox: "0 0 256 256",
	__group: "actions-tools",
	__consumerName: "beaker",
	displayName: "UiBeaker"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M221.69 199.77L160 96.92V40h8a8 8 0 0 0 0-16H88a8 8 0 0 0 0 16h8v56.92L34.31 199.77A16 16 0 0 0 48 224h160a16 16 0 0 0 13.72-24.23Zm-90.08-42.91c-15.91-8.05-31.05-12.32-45.22-12.81l24.47-40.8a7.93 7.93 0 0 0 1.14-4.11V40h32v59.14a7.93 7.93 0 0 0 1.14 4.11L183.36 167c-11.96 2.34-29.07 1.34-51.75-10.14"
	})
}), {
	__source: "ph:flask-fill",
	__viewBox: "0 0 256 256",
	__group: "actions-tools",
	__consumerName: "beaker",
	displayName: "UiBeakerFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiClock.js
var rr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 26a102 102 0 1 0 102 102A102.12 102.12 0 0 0 128 26m0 192a90 90 0 1 1 90-90a90.1 90.1 0 0 1-90 90m62-90a6 6 0 0 1-6 6h-56a6 6 0 0 1-6-6V72a6 6 0 0 1 12 0v50h50a6 6 0 0 1 6 6"
	})
}), {
	__source: "ph:clock-light",
	__viewBox: "0 0 256 256",
	__group: "time",
	__consumerName: "clock",
	displayName: "UiClock"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M128 24a104 104 0 1 0 104 104A104.11 104.11 0 0 0 128 24m56 112h-56a8 8 0 0 1-8-8V72a8 8 0 0 1 16 0v48h48a8 8 0 0 1 0 16"
	})
}), {
	__source: "ph:clock-fill",
	__viewBox: "0 0 256 256",
	__group: "time",
	__consumerName: "clock",
	displayName: "UiClockFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiHourglass.js
var ir = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M198 75.64V40a14 14 0 0 0-14-14H72a14 14 0 0 0-14 14v36a14.06 14.06 0 0 0 5.6 11.2L118 128l-54.4 40.8A14.06 14.06 0 0 0 58 180v36a14 14 0 0 0 14 14h112a14 14 0 0 0 14-14v-35.64a14.08 14.08 0 0 0-5.56-11.17L138 128l54.49-41.19A14.08 14.08 0 0 0 198 75.64M70 40a2 2 0 0 1 2-2h112a2 2 0 0 1 2 2v35.64a2 2 0 0 1-.79 1.6L178.9 82H76.67l-5.87-4.4A2 2 0 0 1 70 76Zm58 80.49L92.67 94H163Zm58 59.87V216a2 2 0 0 1-2 2H72a2 2 0 0 1-2-2v-36a2 2 0 0 1 .8-1.6L122 140v28a6 6 0 0 0 12 0v-27.94l51.21 38.7a2 2 0 0 1 .79 1.6"
	})
}), {
	__source: "ph:hourglass-medium-light",
	__viewBox: "0 0 256 256",
	__group: "time",
	__consumerName: "hourglass",
	displayName: "UiHourglass"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M200 75.64V40a16 16 0 0 0-16-16H72a16 16 0 0 0-16 16v36a16.07 16.07 0 0 0 6.4 12.8l52.27 39.2l-52.27 39.2A16.07 16.07 0 0 0 56 180v36a16 16 0 0 0 16 16h112a16 16 0 0 0 16-16v-35.64a16.09 16.09 0 0 0-6.35-12.77L141.27 128l52.38-39.59A16.09 16.09 0 0 0 200 75.64m-16 104.72V216H72v-36l48-36v24a8 8 0 0 0 16 0v-23.92Zm0-104.72L178.23 80H77.33L72 76V40h112Z"
	})
}), {
	__source: "ph:hourglass-medium-fill",
	__viewBox: "0 0 256 256",
	__group: "time",
	__consumerName: "hourglass",
	displayName: "UiHourglassFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiImage.js
var ar = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M216 42H40a14 14 0 0 0-14 14v144a14 14 0 0 0 14 14h176a14 14 0 0 0 14-14V56a14 14 0 0 0-14-14M40 54h176a2 2 0 0 1 2 2v107.57l-29.47-29.47a14 14 0 0 0-19.8 0l-21.42 21.42l-45.41-45.42a14 14 0 0 0-19.8 0L38 154.2V56a2 2 0 0 1 2-2m-2 146v-28.83l52.58-52.58a2 2 0 0 1 2.84 0L176.83 202H40a2 2 0 0 1-2-2m178 2h-22.2l-38-38l21.41-21.42a2 2 0 0 1 2.83 0l38 38V200a2 2 0 0 1-2.04 2m-70-102a10 10 0 1 1 10 10a10 10 0 0 1-10-10"
	})
}), {
	__source: "ph:image-light",
	__viewBox: "0 0 256 256",
	__group: "media",
	__consumerName: "image",
	displayName: "UiImage"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M216 40H40a16 16 0 0 0-16 16v144a16 16 0 0 0 16 16h176a16 16 0 0 0 16-16V56a16 16 0 0 0-16-16m-60 48a12 12 0 1 1-12 12a12 12 0 0 1 12-12m60 112H40v-39.31l46.34-46.35a8 8 0 0 1 11.32 0L165 181.66a8 8 0 0 0 11.32-11.32l-17.66-17.65L173 138.34a8 8 0 0 1 11.31 0L216 170.07z"
	})
}), {
	__source: "ph:image-fill",
	__viewBox: "0 0 256 256",
	__group: "media",
	__consumerName: "image",
	displayName: "UiImageFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiListChecks.js
var or = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M222 128a6 6 0 0 1-6 6h-88a6 6 0 0 1 0-12h88a6 6 0 0 1 6 6m-94-58h88a6 6 0 0 0 0-12h-88a6 6 0 0 0 0 12m88 116h-88a6 6 0 0 0 0 12h88a6 6 0 0 0 0-12M83.76 43.76L56 71.51L44.24 59.76a6 6 0 0 0-8.48 8.48l16 16a6 6 0 0 0 8.48 0l32-32a6 6 0 0 0-8.48-8.48m0 64L56 135.51l-11.76-11.75a6 6 0 1 0-8.48 8.48l16 16a6 6 0 0 0 8.48 0l32-32a6 6 0 0 0-8.48-8.48m0 64L56 199.51l-11.76-11.75a6 6 0 0 0-8.48 8.48l16 16a6 6 0 0 0 8.48 0l32-32a6 6 0 0 0-8.48-8.48"
	})
}), {
	__source: "ph:list-checks-light",
	__viewBox: "0 0 256 256",
	__group: "trees-lists-tables",
	__consumerName: "list-checks",
	displayName: "UiListChecks"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M208 32H48a16 16 0 0 0-16 16v160a16 16 0 0 0 16 16h160a16 16 0 0 0 16-16V48a16 16 0 0 0-16-16m-90.34 117.66l-32 32a8 8 0 0 1-11.32 0l-16-16a8 8 0 0 1 11.32-11.32L80 164.69l26.34-26.35a8 8 0 0 1 11.32 11.32m0-64l-32 32a8 8 0 0 1-11.32 0l-16-16a8 8 0 0 1 11.32-11.32L80 100.69l26.34-26.35a8 8 0 0 1 11.32 11.32M192 168h-48a8 8 0 0 1 0-16h48a8 8 0 0 1 0 16m0-64h-48a8 8 0 0 1 0-16h48a8 8 0 0 1 0 16"
	})
}), {
	__source: "ph:list-checks-fill",
	__viewBox: "0 0 256 256",
	__group: "trees-lists-tables",
	__consumerName: "list-checks",
	displayName: "UiListChecksFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiCursorClick.js
var sr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M90 24v-8a6 6 0 0 1 12 0v8a6 6 0 0 1-12 0m-74 78h8a6 6 0 0 0 0-12h-8a6 6 0 0 0 0 12m109.32-64.63a6 6 0 0 0 8.05-2.69l8-16a6 6 0 0 0-10.74-5.37l-8 16a6 6 0 0 0 2.69 8.06m-96 85.26l-16 8a6 6 0 0 0 5.36 10.74l16-8a6 6 0 1 0-5.36-10.74m188.58 62.78a14 14 0 0 1 0 19.8l-12.69 12.69a14 14 0 0 1-19.8 0l-51.31-51.31a2 2 0 0 0-3.21.54l-17.75 46.24a2 2 0 0 0-.1.24a13.85 13.85 0 0 1-12.78 8.39h-.68A13.85 13.85 0 0 1 87 212.38L34.7 52.3a14 14 0 0 1 17.6-17.6L212.38 87a14 14 0 0 1 1.23 26l-.24.09l-46.25 17.76a2 2 0 0 0-.53 3.21Zm-8.49 8.49l-51.31-51.31a14 14 0 0 1 4.32-22.74l.24-.1L208.91 102a2 2 0 0 0-.26-3.61L48.58 46.11a2.3 2.3 0 0 0-.65-.11a2 2 0 0 0-1.82 2.58l52.27 160.07a1.84 1.84 0 0 0 1.77 1.35a1.81 1.81 0 0 0 1.84-1.09l17.76-46.25l.1-.24a14 14 0 0 1 22.74-4.32l51.31 51.31a2 2 0 0 0 2.83 0l12.68-12.68a2 2 0 0 0 0-2.83"
	})
}), {
	__source: "ph:cursor-click-light",
	__viewBox: "0 0 256 256",
	__group: "navigation",
	__consumerName: "cursor-click",
	displayName: "UiCursorClick"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M220.49 190.83a12 12 0 0 1 0 17l-12.69 12.66a12 12 0 0 1-17 0l-56.56-56.57L115 214.09c0 .1-.08.21-.13.32a15.83 15.83 0 0 1-14.6 9.59h-.79a15.83 15.83 0 0 1-14.41-11L32.8 52.92A16 16 0 0 1 52.92 32.8L213 85.07a16 16 0 0 1 1.41 29.8l-.32.13l-50.17 19.27ZM96 32a8 8 0 0 0 8-8v-8a8 8 0 0 0-16 0v8a8 8 0 0 0 8 8m-80 72h8a8 8 0 0 0 0-16h-8a8 8 0 0 0 0 16m108.42-64.84a8 8 0 0 0 10.74-3.58l8-16a8 8 0 0 0-14.31-7.16l-8 16a8 8 0 0 0 3.57 10.74m-96 81.69l-16 8a8 8 0 0 0 7.16 14.31l16-8a8 8 0 1 0-7.16-14.31"
	})
}), {
	__source: "ph:cursor-click-fill",
	__viewBox: "0 0 256 256",
	__group: "navigation",
	__consumerName: "cursor-click",
	displayName: "UiCursorClickFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiLogoGo.js
var cr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M1.811 10.231c-.047 0-.058-.023-.035-.059l.246-.315c.023-.035.081-.058.128-.058h4.172c.046 0 .058.035.035.07l-.199.303c-.023.036-.082.07-.117.07zM.047 11.306c-.047 0-.059-.023-.035-.058l.245-.316c.023-.035.082-.058.129-.058h5.328c.047 0 .07.035.058.07l-.093.28c-.012.047-.058.07-.105.07zm2.828 1.075c-.047 0-.059-.035-.035-.07l.163-.292c.023-.035.07-.07.117-.07h2.337c.047 0 .07.035.07.082l-.023.28c0 .047-.047.082-.082.082zm12.129-2.36c-.736.187-1.239.327-1.963.514c-.176.046-.187.058-.34-.117c-.174-.199-.303-.327-.548-.444c-.737-.362-1.45-.257-2.115.175c-.795.514-1.204 1.274-1.192 2.22c.011.935.654 1.706 1.577 1.835c.795.105 1.46-.175 1.987-.77c.105-.13.198-.27.315-.434H10.47c-.245 0-.304-.152-.222-.35c.152-.362.432-.97.596-1.274a.32.32 0 0 1 .292-.187h4.253c-.023.316-.023.631-.07.947a5 5 0 0 1-.958 2.29c-.841 1.11-1.94 1.8-3.33 1.986c-1.145.152-2.209-.07-3.143-.77c-.865-.655-1.356-1.52-1.484-2.595c-.152-1.274.222-2.419.993-3.424c.83-1.086 1.928-1.776 3.272-2.02c1.098-.2 2.15-.07 3.096.571c.62.41 1.063.97 1.356 1.648c.07.105.023.164-.117.2m3.868 6.461c-1.064-.024-2.034-.328-2.852-1.029a3.67 3.67 0 0 1-1.262-2.255c-.21-1.32.152-2.489.947-3.529c.853-1.122 1.881-1.706 3.272-1.95c1.192-.21 2.314-.095 3.33.595c.923.63 1.496 1.484 1.648 2.605c.198 1.578-.257 2.863-1.344 3.962c-.771.783-1.718 1.273-2.805 1.495c-.315.06-.63.07-.934.106m2.78-4.72c-.011-.153-.011-.27-.034-.387c-.21-1.157-1.274-1.81-2.384-1.554c-1.087.245-1.788.935-2.045 2.033c-.21.912.234 1.835 1.075 2.21c.643.28 1.285.244 1.905-.07c.923-.48 1.425-1.228 1.484-2.233z"
	})
}), {
	__source: "simple-icons:go",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-go",
	displayName: "UiLogoGo"
}), lr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M11.545 23.3a.613.613 0 0 1-.895.197L.252 15.936A.61.61 0 0 1 0 15.439V6.325c0-.502.569-.792.975-.497l6.358 4.624c.594.433 1.432.25 1.793-.39L14.393.7a.62.62 0 0 1 .535-.314h8.455a.613.613 0 0 1 .537.916z"
	})
}), {
	__source: "simple-icons:vitest",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-vitest",
	displayName: "UiLogoVitest"
}), ur = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M22.251 11.82a3.12 3.12 0 0 0-2.328-3.01L22.911 0H8.104L11.1 8.838a3.12 3.12 0 0 0-2.244 2.988a3.12 3.12 0 0 0 1.313 2.536a8.3 8.3 0 0 1-1.084 1.244a8.1 8.1 0 0 1-2.55 1.647c-.834-.563-1.195-1.556-.869-2.446a3.11 3.11 0 0 0-.91-6.08a3.117 3.117 0 0 0-3.113 3.113c0 .848.347 1.626.903 2.182q-.072.144-.146.299c-.465.959-.993 2.043-1.195 3.259c-.403 2.432.257 4.384 1.849 5.489A5.1 5.1 0 0 0 5.999 24c1.827 0 3.682-.917 5.475-1.807c1.279-.632 2.599-1.292 3.898-1.612c.48-.118.98-.187 1.508-.264c1.07-.153 2.175-.312 3.168-.89a4.48 4.48 0 0 0 2.182-3.091c.174-.994 0-1.994-.444-2.87c.298-.48.465-1.042.465-1.647zm-1.355 0c0 .965-.785 1.75-1.75 1.75a1.753 1.753 0 0 1-1.085-3.126l.007-.007q.085-.063.18-.125s.008 0 .008-.007c.028-.014.055-.035.083-.05c.007 0 .014-.006.021-.006q.044-.021.097-.042q.054-.02.098-.041c.007 0 .013-.007.02-.007c.028-.007.056-.021.084-.028c.007 0 .02-.007.028-.007c.034-.007.062-.014.097-.02h.007l.104-.022c.007 0 .02 0 .028-.007c.028 0 .055-.007.083-.007h.035c.035 0 .07-.007.111-.007h.09c.028 0 .05 0 .077.007h.014q.083.009.167.028a1.766 1.766 0 0 1 1.396 1.723zM10.043 1.39h10.93l-2.509 7.4c-.104.02-.208.055-.312.09l-2.64-5.385l-2.648 5.35c-.104-.034-.216-.055-.327-.076zm4.968 9.825a3.1 3.1 0 0 0-.938-1.668l1.438-2.904l1.452 2.967c-.43.43-.743.98-.868 1.605zm-3.481-1.098c.034-.007.062-.014.097-.02h.02c.029-.008.056-.008.084-.015h.028c.028 0 .049-.007.076-.007h.271c.028 0 .049.007.07.007c.014 0 .02 0 .035.007c.027.007.048.007.076.014q.009-.002.028.007l.097.02h.007q.042.01.083.029c.007 0 .014.007.028.007c.021.007.049.014.07.027c.007 0 .014.007.02.007c.028.014.056.021.084.035h.007a.4.4 0 0 1 .09.049h.007c.028.014.056.034.084.048c.007 0 .007.007.013.007c.028.014.05.035.077.049l.007.007c.083.062.16.132.236.201l.007.007a1.75 1.75 0 0 1 .48 1.209a1.752 1.752 0 0 1-3.502 0a1.74 1.74 0 0 1 1.32-1.695m-6.838-.049c.966 0 1.751.786 1.751 1.751s-.785 1.751-1.75 1.751s-1.752-.785-1.752-1.75s.786-1.752 1.751-1.752m16.163 6.025a3.07 3.07 0 0 1-1.508 2.133c-.758.438-1.689.577-2.669.716a17 17 0 0 0-1.64.291c-1.445.355-2.834 1.05-4.182 1.717c-1.724.854-3.35 1.66-4.857 1.66a3.65 3.65 0 0 1-2.154-.688c-1.529-1.056-1.453-3.036-1.272-4.12c.167-1.015.632-1.966 1.077-2.877c.028-.055.049-.104.077-.16q.228.084.479.126c-.264 1.473.486 2.994 1.946 3.745l.264.139l.284-.104c1.216-.431 2.342-1.133 3.336-2.071a9.3 9.3 0 0 0 1.445-1.716c.16.027.32.034.48.034a3.12 3.12 0 0 0 3.008-2.327h1.167a3.11 3.11 0 0 0 3.01 2.327c.576 0 1.11-.16 1.57-.43c.18.52.236 1.063.139 1.605"
	})
}), {
	__source: "simple-icons:jest",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-jest",
	displayName: "UiLogoJest"
}), dr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M23.996 7.462c-.056.837-.257 2.135-.716 3.85c-.995 3.715-4.27 10.874-10.42 9.227c-6.15-1.65-5.407-9.487-4.412-13.201c.46-1.716.934-2.94 1.305-3.694c.42-.853.846-.289 1.815.523c.684.573 2.41 1.791 5.011 2.488s4.706.506 5.583.352c1.245-.219 1.897-.494 1.834.455m-9.807 3.863s-.127-1.819-1.773-2.286c-1.644-.467-2.613 1.04-2.613 1.04Zm4.058 4.539l-7.769-2.172s.446 2.306 3.338 3.153c2.862.836 4.43-.98 4.43-.981Zm2.701-2.51s-.13-1.818-1.773-2.286c-1.644-.469-2.612 1.038-2.612 1.038ZM8.57 18.23c-4.749 1.279-7.261-4.224-8.021-7.08C.197 9.831.044 8.832.003 8.188c-.047-.73.455-.52 1.415-.354c.677.118 2.3.261 4.308-.28a11.3 11.3 0 0 0 2.41-.956q-.087.295-.17.61c-.433 1.618-.827 4.055-.632 6.426c-1.976.732-2.267 2.423-2.267 2.423l2.524-.715c.227 1.002.6 1.987 1.15 2.838zm-4.188-6.298c1.265-.333 1.363-1.631 1.363-1.631l-3.374.888s.745 1.076 2.01.743Z"
	})
}), {
	__source: "simple-icons:playwright",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-playwright",
	displayName: "UiLogoPlaywright"
}), fr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M7.257 9.132L11.816 6.5a.37.37 0 0 1 .368 0l4.559 2.632a.37.37 0 0 1 .184.32v5.263a.37.37 0 0 1-.184.319l-4.559 2.632a.37.37 0 0 1-.368 0l-4.559-2.632a.37.37 0 0 1-.184-.32V9.452a.37.37 0 0 1 .184-.32m16.595 2.398l-5.446-9.475c-.198-.343-.564-.596-.96-.596H6.555c-.396 0-.762.253-.96.596L.149 11.509a1.13 1.13 0 0 0 0 1.117l5.447 9.398c.197.342.563.517.959.517h10.893c.395 0 .76-.17.959-.512l5.446-9.413a1.07 1.07 0 0 0 0-1.086m-4.51 4.556a.4.4 0 0 1-.204.338L12.2 20.426a.4.4 0 0 1-.392 0l-6.943-4.002a.4.4 0 0 1-.205-.338V8.08c0-.14.083-.269.204-.338L11.8 3.74c.12-.07.272-.07.392 0l6.943 4.003a.4.4 0 0 1 .206.338z"
	})
}), {
	__source: "simple-icons:eslint",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-eslint",
	displayName: "UiLogoEslint"
}), pr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M15.463 3.923c0 .637.517 1.154 1.154 1.154h4.376c.515 0 .772.62.408.984l-5.6 5.601c-.217.216-.34.51-.34.816v1.915c0 .797.79 1.35 1.49.97c.71-.386 1.371-.853 1.972-1.392a.603.603 0 0 1 .828.012l4.08 4.08a.56.56 0 0 1-.007.808A17.25 17.25 0 0 1 12 23.54A17.25 17.25 0 0 1 .176 18.872a.56.56 0 0 1-.006-.81l4.08-4.078a.604.604 0 0 1 .827-.012a10.4 10.4 0 0 0 1.973 1.39c.7.38 1.488-.171 1.488-.968v-1.915c0-.307-.122-.6-.339-.816L2.6 6.061a.576.576 0 0 1 .408-.984h4.376c.637 0 1.154-.517 1.154-1.154V1.038c0-.32.258-.577.577-.577h5.77c.318 0 .576.258.576.577v2.885z"
	})
}), {
	__source: "simple-icons:oxc",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-oxc",
	displayName: "UiLogoOxc"
}), mr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M1.125 0C.502 0 0 .502 0 1.125v21.75C0 23.498.502 24 1.125 24h21.75c.623 0 1.125-.502 1.125-1.125V1.125C24 .502 23.498 0 22.875 0zm17.363 9.75q.918 0 1.627.111a6.4 6.4 0 0 1 1.306.34v2.458a4 4 0 0 0-.643-.361a5 5 0 0 0-.717-.26a5.5 5.5 0 0 0-1.426-.2q-.45 0-.819.086a2.1 2.1 0 0 0-.623.242q-.254.156-.393.374a.9.9 0 0 0-.14.49q0 .294.156.529q.156.234.443.444c.287.21.423.276.696.41q.41.203.926.416q.705.296 1.266.628q.561.333.963.753q.402.418.614.957q.213.538.214 1.253q0 .986-.373 1.656a3 3 0 0 1-1.012 1.085a4.4 4.4 0 0 1-1.487.596q-.85.18-1.79.18a10 10 0 0 1-1.84-.164a5.5 5.5 0 0 1-1.512-.493v-2.63a5.03 5.03 0 0 0 3.237 1.2q.5 0 .872-.09q.373-.09.623-.25q.249-.162.373-.38a1.02 1.02 0 0 0-.074-1.089a2.1 2.1 0 0 0-.537-.5a5.6 5.6 0 0 0-.807-.444a28 28 0 0 0-1.007-.436q-1.377-.575-2.053-1.405t-.676-2.005q0-.92.369-1.582q.368-.662 1.004-1.089a4.5 4.5 0 0 1 1.47-.629a7.5 7.5 0 0 1 1.77-.201m-15.113.188h9.563v2.166H9.506v9.646H6.789v-9.646H3.375z"
	})
}), {
	__source: "simple-icons:typescript",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-typescript",
	displayName: "UiLogoTypescript"
}), hr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "m14.25.18l.9.2l.73.26l.59.3l.45.32l.34.34l.25.34l.16.33l.1.3l.04.26l.02.2l-.01.13V8.5l-.05.63l-.13.55l-.21.46l-.26.38l-.3.31l-.33.25l-.35.19l-.35.14l-.33.1l-.3.07l-.26.04l-.21.02H8.77l-.69.05l-.59.14l-.5.22l-.41.27l-.33.32l-.27.35l-.2.36l-.15.37l-.1.35l-.07.32l-.04.27l-.02.21v3.06H3.17l-.21-.03l-.28-.07l-.32-.12l-.35-.18l-.36-.26l-.36-.36l-.35-.46l-.32-.59l-.28-.73l-.21-.88l-.14-1.05l-.05-1.23l.06-1.22l.16-1.04l.24-.87l.32-.71l.36-.57l.4-.44l.42-.33l.42-.24l.4-.16l.36-.1l.32-.05l.24-.01h.16l.06.01h8.16v-.83H6.18l-.01-2.75l-.02-.37l.05-.34l.11-.31l.17-.28l.25-.26l.31-.23l.38-.2l.44-.18l.51-.15l.58-.12l.64-.1l.71-.06l.77-.04l.84-.02l1.27.05zm-6.3 1.98l-.23.33l-.08.41l.08.41l.23.34l.33.22l.41.09l.41-.09l.33-.22l.23-.34l.08-.41l-.08-.41l-.23-.33l-.33-.22l-.41-.09l-.41.09zm13.09 3.95l.28.06l.32.12l.35.18l.36.27l.36.35l.35.47l.32.59l.28.73l.21.88l.14 1.04l.05 1.23l-.06 1.23l-.16 1.04l-.24.86l-.32.71l-.36.57l-.4.45l-.42.33l-.42.24l-.4.16l-.36.09l-.32.05l-.24.02l-.16-.01h-8.22v.82h5.84l.01 2.76l.02.36l-.05.34l-.11.31l-.17.29l-.25.25l-.31.24l-.38.2l-.44.17l-.51.15l-.58.13l-.64.09l-.71.07l-.77.04l-.84.01l-1.27-.04l-1.07-.14l-.9-.2l-.73-.25l-.59-.3l-.45-.33l-.34-.34l-.25-.34l-.16-.33l-.1-.3l-.04-.25l-.02-.2l.01-.13v-5.34l.05-.64l.13-.54l.21-.46l.26-.38l.3-.32l.33-.24l.35-.2l.35-.14l.33-.1l.3-.06l.26-.04l.21-.02l.13-.01h5.84l.69-.05l.59-.14l.5-.21l.41-.28l.33-.32l.27-.35l.2-.36l.15-.36l.1-.35l.07-.32l.04-.28l.02-.21V6.07h2.09l.14.01zm-6.47 14.25l-.23.33l-.08.41l.08.41l.23.33l.33.23l.41.08l.41-.08l.33-.23l.23-.33l.08-.41l-.08-.41l-.23-.33l-.33-.23l-.41-.08l-.41.08z"
	})
}), {
	__source: "simple-icons:python",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-python",
	displayName: "UiLogoPython"
}), gr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M3 0C1.338 0 0 1.338 0 3v18c0 1.662 1.338 3 3 3h18c1.662 0 3-1.338 3-3V3c0-1.662-1.338-3-3-3Zm4.2 7.2h8.641c.53 0 .959.43.959.959v3.266a.96.96 0 0 1-.959.959h-.961v.768h1.92V16.8h-4.416v-2.88h-.768v2.88H7.2Zm3.648 3.648v.768h2.304v-.768z"
	})
}), {
	__source: "simple-icons:ruff",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-ruff",
	displayName: "UiLogoRuff"
}), _r = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M22.27 19.385H1.73A1.73 1.73 0 0 1 0 17.655V6.345a1.73 1.73 0 0 1 1.73-1.73h20.54A1.73 1.73 0 0 1 24 6.345v11.308a1.73 1.73 0 0 1-1.73 1.731zM5.769 15.923v-4.5l2.308 2.885l2.307-2.885v4.5h2.308V8.078h-2.308l-2.307 2.885l-2.308-2.885H3.46v7.847zM21.232 12h-2.309V8.077h-2.307V12h-2.308l3.461 4.039z"
	})
}), {
	__source: "simple-icons:markdown",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-markdown",
	displayName: "UiLogoMarkdown"
}), vr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 24 24",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M14.23 12.004a2.236 2.236 0 0 1-2.235 2.236a2.236 2.236 0 0 1-2.236-2.236a2.236 2.236 0 0 1 2.235-2.236a2.236 2.236 0 0 1 2.236 2.236m2.648-10.69c-1.346 0-3.107.96-4.888 2.622c-1.78-1.653-3.542-2.602-4.887-2.602c-.41 0-.783.093-1.106.278c-1.375.793-1.683 3.264-.973 6.365C1.98 8.917 0 10.42 0 12.004c0 1.59 1.99 3.097 5.043 4.03c-.704 3.113-.39 5.588.988 6.38c.32.187.69.275 1.102.275c1.345 0 3.107-.96 4.888-2.624c1.78 1.654 3.542 2.603 4.887 2.603c.41 0 .783-.09 1.106-.275c1.374-.792 1.683-3.263.973-6.365C22.02 15.096 24 13.59 24 12.004c0-1.59-1.99-3.097-5.043-4.032c.704-3.11.39-5.587-.988-6.38a2.17 2.17 0 0 0-1.092-.278zm-.005 1.09v.006c.225 0 .406.044.558.127c.666.382.955 1.835.73 3.704c-.054.46-.142.945-.25 1.44a23.5 23.5 0 0 0-3.107-.534A24 24 0 0 0 12.769 4.7c1.592-1.48 3.087-2.292 4.105-2.295zm-9.77.02c1.012 0 2.514.808 4.11 2.28c-.686.72-1.37 1.537-2.02 2.442a23 23 0 0 0-3.113.538a15 15 0 0 1-.254-1.42c-.23-1.868.054-3.32.714-3.707c.19-.09.4-.127.563-.132zm4.882 3.05q.684.704 1.36 1.564c-.44-.02-.89-.034-1.345-.034q-.691-.001-1.36.034c.44-.572.895-1.096 1.345-1.565zM12 8.1c.74 0 1.477.034 2.202.093q.61.874 1.183 1.86q.557.961 1.018 1.946c-.308.655-.646 1.31-1.013 1.95c-.38.66-.773 1.288-1.18 1.87a25.6 25.6 0 0 1-4.412.005a27 27 0 0 1-1.183-1.86q-.557-.961-1.018-1.946a25 25 0 0 1 1.013-1.954c.38-.66.773-1.286 1.18-1.868A25 25 0 0 1 12 8.098zm-3.635.254c-.24.377-.48.763-.704 1.16q-.336.585-.635 1.174c-.265-.656-.49-1.31-.676-1.947c.64-.15 1.315-.283 2.015-.386zm7.26 0q1.044.153 2.006.387c-.18.632-.405 1.282-.66 1.933a26 26 0 0 0-1.345-2.32zm3.063.675q.727.226 1.375.498c1.732.74 2.852 1.708 2.852 2.476c-.005.768-1.125 1.74-2.857 2.475c-.42.18-.88.342-1.355.493a24 24 0 0 0-1.1-2.98c.45-1.017.81-2.01 1.085-2.964zm-13.395.004c.278.96.645 1.957 1.1 2.98a23 23 0 0 0-1.086 2.964c-.484-.15-.944-.318-1.37-.5c-1.732-.737-2.852-1.706-2.852-2.474s1.12-1.742 2.852-2.476c.42-.18.88-.342 1.356-.494m11.678 4.28c.265.657.49 1.312.676 1.948c-.64.157-1.316.29-2.016.39a26 26 0 0 0 1.341-2.338zm-9.945.02c.2.392.41.783.64 1.175q.345.586.705 1.143a22 22 0 0 1-2.006-.386c.18-.63.406-1.282.66-1.933zM17.92 16.32c.112.493.2.968.254 1.423c.23 1.868-.054 3.32-.714 3.708c-.147.09-.338.128-.563.128c-1.012 0-2.514-.807-4.11-2.28c.686-.72 1.37-1.536 2.02-2.44c1.107-.118 2.154-.3 3.113-.54zm-11.83.01c.96.234 2.006.415 3.107.532c.66.905 1.345 1.727 2.035 2.446c-1.595 1.483-3.092 2.295-4.11 2.295a1.2 1.2 0 0 1-.553-.132c-.666-.38-.955-1.834-.73-3.703c.054-.46.142-.944.25-1.438zm4.56.64q.661.032 1.345.034q.691.001 1.36-.034c-.44.572-.895 1.095-1.345 1.565q-.684-.706-1.36-1.565"
	})
}), {
	__source: "simple-icons:react",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-react",
	displayName: "UiLogoReact"
}), yr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M166 152a6 6 0 0 1-6 6H96a6 6 0 0 1 0-12h64a6 6 0 0 1 6 6m-6-38H96a6 6 0 0 0 0 12h64a6 6 0 0 0 0-12m54-66v168a14 14 0 0 1-14 14H56a14 14 0 0 1-14-14V48a14 14 0 0 1 14-14h37.17a45.91 45.91 0 0 1 69.66 0H200a14 14 0 0 1 14 14M94 64v2h68v-2a34 34 0 0 0-68 0m108-16a2 2 0 0 0-2-2h-29.67A45.8 45.8 0 0 1 174 64v8a6 6 0 0 1-6 6H88a6 6 0 0 1-6-6v-8a45.8 45.8 0 0 1 3.67-18H56a2 2 0 0 0-2 2v168a2 2 0 0 0 2 2h144a2 2 0 0 0 2-2Z"
	})
}), {
	__source: "ph:clipboard-text-light",
	__viewBox: "0 0 256 256",
	__group: "forms-editing",
	__consumerName: "clipboard-text",
	displayName: "UiClipboardText"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, z.jsx)("path", {
		fill: "currentColor",
		d: "M200 32h-36.26a47.92 47.92 0 0 0-71.48 0H56a16 16 0 0 0-16 16v168a16 16 0 0 0 16 16h144a16 16 0 0 0 16-16V48a16 16 0 0 0-16-16m-72 0a32 32 0 0 1 32 32H96a32 32 0 0 1 32-32m32 128H96a8 8 0 0 1 0-16h64a8 8 0 0 1 0 16m0-32H96a8 8 0 0 1 0-16h64a8 8 0 0 1 0 16"
	})
}), {
	__source: "ph:clipboard-text-fill",
	__viewBox: "0 0 256 256",
	__group: "forms-editing",
	__consumerName: "clipboard-text",
	displayName: "UiClipboardTextFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/AnsiHtml.js
var br = {
	30: "color:#1e1e1e",
	31: "color:#cd3131",
	32: "color:#0dbc79",
	33: "color:#e5e510",
	34: "color:#2472c8",
	35: "color:#bc3fbc",
	36: "color:#11a8cd",
	37: "color:#e5e5e5",
	90: "color:#666",
	91: "color:#f14c4c",
	92: "color:#23d18b",
	93: "color:#f5f543",
	94: "color:#3b8eea",
	95: "color:#d670d6",
	96: "color:#29b8db",
	97: "color:#fff",
	1: "font-weight:bold",
	2: "opacity:0.7",
	3: "font-style:italic",
	4: "text-decoration:underline"
};
function xr(e) {
	if (!Number.isInteger(e) || e < 0 || e > 255) return;
	if (e < 16) return br[String(e < 8 ? 30 + e : 90 + e - 8)]?.slice(6);
	if (e >= 232) {
		let t = 8 + (e - 232) * 10;
		return `rgb(${t},${t},${t})`;
	}
	let t = e - 16, n = (e) => e === 0 ? 0 : 55 + e * 40;
	return `rgb(${n(Math.floor(t / 36))},${n(Math.floor(t / 6) % 6)},${n(t % 6)})`;
}
function Sr(e, t) {
	for (let n = 0; n < t.length; n++) {
		let r = t[n];
		if (r === 0) e = {};
		else if (r === 38 || r === 48) {
			let i = r === 38 ? "color" : "background-color", a = t[++n], o;
			if (a === 2) {
				let e = t.slice(n + 1, n + 4);
				n += 3, e.length === 3 && e.every((e) => Number.isInteger(e) && e >= 0 && e <= 255) && (o = `rgb(${e.join(",")})`);
			} else if (a === 5) {
				let e = t[++n];
				e !== void 0 && (o = xr(e));
			}
			o !== void 0 && (e[i] = o);
		} else if (r === 22) delete e["font-weight"], delete e.opacity;
		else if (r === 23) delete e["font-style"];
		else if (r === 24) delete e["text-decoration"];
		else if (r === 39) delete e.color;
		else if (r === 49) delete e["background-color"];
		else if (r !== void 0) {
			let t = r >= 40 && r <= 47 || r >= 100 && r <= 107, n = br[String(t ? r - 10 : r)];
			if (n) {
				let [r, i] = n.split(":");
				r && i && (e[t ? "background-color" : r] = i);
			}
		}
	}
	return e;
}
function Cr(e) {
	let t = [], n = /\x1b\[([0-9;]*)m/g, r = 0, i = {}, a = () => Object.entries(i).map(([e, t]) => `${e}:${t}`).join(";"), o;
	for (; (o = n.exec(e)) !== null;) o.index > r && t.push({
		text: e.slice(r, o.index),
		style: a()
	}), i = Sr(i, (o[1] ?? "").split(";").map(Number)), r = o.index + o[0].length;
	return r < e.length && t.push({
		text: e.slice(r),
		style: a()
	}), t;
}
function wr(e) {
	let t = {};
	for (let n of e.split(";")) {
		let [e, r] = n.split(":");
		if (!e || !r) continue;
		let i = e.replace(/-([a-z])/g, (e, t) => t.toUpperCase());
		t[i] = r;
	}
	return t;
}
function Tr({ text: e, className: t, as: n = "pre" }) {
	let r = Cr(e).map((e, t) => e.style ? /* @__PURE__ */ (0, z.jsx)("span", {
		style: wr(e.style),
		children: e.text
	}, t) : /* @__PURE__ */ (0, z.jsx)("span", { children: e.text }, t));
	return n === "span" ? /* @__PURE__ */ (0, z.jsx)("span", {
		className: t,
		children: r
	}) : /* @__PURE__ */ (0, z.jsx)("pre", {
		className: t,
		children: r
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/StatStrip.js
var Er = {
	neutral: "text-foreground",
	success: "text-emerald-600 [[data-theme=dark]_&]:text-emerald-400",
	danger: "text-rose-600 [[data-theme=dark]_&]:text-rose-400",
	warning: "text-amber-600 [[data-theme=dark]_&]:text-amber-400",
	info: "text-sky-600 [[data-theme=dark]_&]:text-sky-400"
};
function Dr({ item: e, classNames: t, className: n }) {
	let r = /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		/* @__PURE__ */ (0, z.jsxs)("div", {
			className: M("flex items-center gap-1.5 text-xs font-medium text-muted-foreground", t.label),
			children: [e.icon && /* @__PURE__ */ (0, z.jsx)(D, {
				...typeof e.icon == "string" ? { name: e.icon } : { icon: e.icon },
				className: "text-sm"
			}), /* @__PURE__ */ (0, z.jsx)("span", {
				className: "truncate",
				children: e.label
			})]
		}),
		/* @__PURE__ */ (0, z.jsx)("div", {
			className: M("font-mono text-lg leading-tight tabular-nums", Er[e.tone ?? "neutral"], t.value),
			children: e.value
		}),
		e.sub !== void 0 && /* @__PURE__ */ (0, z.jsx)("div", {
			className: M("text-xs text-muted-foreground", t.sub),
			children: e.sub
		})
	] }), i = M("flex flex-col gap-0.5 bg-card px-density-3 py-density-2 text-left", n, t.cell);
	return e.href ? /* @__PURE__ */ (0, z.jsx)("a", {
		href: e.href,
		className: M(i, "hover:bg-accent/40"),
		children: r
	}) : e.onClick ? /* @__PURE__ */ (0, z.jsx)("button", {
		type: "button",
		onClick: e.onClick,
		className: M(i, "hover:bg-accent/40"),
		children: r
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		className: i,
		children: r
	});
}
var Or = (e, t) => e % t === 0 ? 1 : t - e % t + 1, kr = "[grid-column:span_var(--stat-last-span-sm)/span_var(--stat-last-span-sm)] md:[grid-column:span_var(--stat-last-span)/span_var(--stat-last-span)]";
function Ar({ items: e, columns: t, className: n, classNames: r = {} }) {
	let i = t ?? Math.max(e.length, 1);
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: M("overflow-hidden rounded-md border border-border bg-border", n),
		"data-testid": "stat-strip",
		children: /* @__PURE__ */ (0, z.jsx)("div", {
			className: "grid grid-cols-2 gap-px md:grid-cols-[repeat(var(--stat-cols,4),minmax(0,1fr))]",
			style: {
				"--stat-cols": i,
				"--stat-last-span": Or(e.length, i),
				"--stat-last-span-sm": Or(e.length, 2)
			},
			children: e.map((t, n) => /* @__PURE__ */ (0, z.jsx)(Dr, {
				item: t,
				classNames: r,
				...n === e.length - 1 ? { className: kr } : {}
			}, n))
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/log-sections.js
var jr = /* @__PURE__ */ new Set([
	"group",
	"endgroup",
	"notice",
	"warning",
	"error",
	"debug",
	"progress",
	"description",
	"status",
	"stop-commands"
]), Mr = {
	error: "Error",
	warning: "Warning",
	notice: "Notice"
}, Nr = {
	"%25": "%",
	"%0D": "\r",
	"%0A": "\n"
}, Pr = /^##\[(group|endgroup)\](.*)$/, Fr = /^\s*(\d+)\s*$/;
function Ir(e) {
	let t = Pr.exec(e);
	if (t) return {
		name: t[1],
		properties: {},
		message: t[2]
	};
	if (!e.startsWith("::")) return;
	let n = e.indexOf("::", 2);
	if (n < 0) return;
	let r = e.slice(2, n), i = r.indexOf(" "), a = i < 0 ? r : r.slice(0, i);
	if (!jr.has(a)) return;
	let o = {}, s = i < 0 ? "" : r.slice(i + 1).trim();
	for (let e of s ? s.split(",") : []) {
		let [t, ...n] = e.split("=");
		if (!t?.trim() || n.length === 0) return;
		o[t.trim()] = n.join("=");
	}
	return {
		name: a,
		properties: o,
		message: e.slice(n + 2).replace(/%25|%0D|%0A/g, (e) => Nr[e])
	};
}
function Lr({ properties: e, message: t }) {
	let n = t.indexOf("/"), r = "done" in e || "total" in e, i = Fr.exec(r ? e.done ?? "" : t.slice(0, Math.max(n, 0))), a = Fr.exec(r ? e.total ?? "" : t.slice(n + 1));
	return i && a ? {
		done: Number(i[1]),
		total: Number(a[1])
	} : void 0;
}
function Rr(e) {
	let t = [], n = {
		sections: t,
		hasCommands: !1
	}, r = [], i = [], a = "", o, s = () => {
		i.length > 0 && (r[r.length - 1]?.children ?? t).push({
			kind: "text",
			text: i.join("\n")
		}), i = [];
	}, c = (e) => {
		let t = e.split("\n").length;
		for (let e of r) e.lines += t;
		i.push(e), o = void 0;
	}, l = (e, i) => {
		let { name: l, message: u } = e;
		if (l === "group") {
			s();
			let e = {
				kind: "group",
				name: u.trim(),
				lines: 0,
				closed: !1,
				children: []
			};
			(r[r.length - 1]?.children ?? t).push(e), r.push(e), o = void 0;
		} else if (l === "endgroup") {
			s();
			let e = r.pop();
			e && (e.closed = !0), o = void 0;
		} else if (l === "status") n.status = u, u !== o && c(u), o = u;
		else if (l === "description") n.description = u;
		else if (l === "progress") {
			let t = Lr(e);
			t ? n.progress = t : c(i);
		} else l === "stop-commands" ? (a = u, u || c(i)) : l !== "debug" && c(`${Mr[l]}: ${u}`);
	};
	for (let t of e.split("\n")) {
		let e = t.replace(/\r$/, "");
		if (a) {
			e === `::${a}::` ? a = "" : c(t);
			continue;
		}
		let r = Ir(e);
		r ? (n.hasCommands = !0, l(r, t)) : c(t);
	}
	return s(), n;
}
function zr(e) {
	return e.kind === "text" ? e.text.split("\n").length : e.closed ? 1 : 1 + Br(e.children);
}
function Br(e) {
	return e.reduce((e, t) => e + zr(t), 0);
}
function Vr(e, t, n) {
	let r = [], i = t;
	for (let t of n === "head" ? e : [...e].reverse()) {
		if (i <= 0) break;
		let e = zr(t);
		if (e <= i) r.push(t);
		else if (t.kind === "text") {
			let e = t.text.split("\n");
			r.push({
				kind: "text",
				text: (n === "head" ? e.slice(0, i) : e.slice(-i)).join("\n")
			});
		} else r.push({
			...t,
			children: Vr(t.children, i - 1, n)
		});
		i -= e;
	}
	return n === "head" ? r : r.reverse();
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/lib/color.js
var Hr = /^(?:bg|text|border|fill|stroke)-/;
function Ur(e) {
	return Hr.test(e.trim());
}
var Wr = /* @__PURE__ */ new Map();
function Gr(e) {
	if (typeof document > "u") return;
	let t = document.createElement("span");
	t.className = e, t.style.position = "absolute", t.style.opacity = "0", t.style.pointerEvents = "none", document.body.appendChild(t);
	let n = getComputedStyle(t), r = /^(?:text|stroke|fill)-/.test(e.trim()) ? n.color : n.backgroundColor;
	if (document.body.removeChild(t), r && r !== "rgba(0, 0, 0, 0)" && r !== "transparent") return r;
}
function Kr(e) {
	if (!Ur(e)) return e;
	let t = Wr.get(e);
	if (t !== void 0) return t;
	let n = Gr(e) ?? e;
	return Wr.set(e, n), n;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ProgressBar.js
function qr({ segments: e, total: t, label: n, formatValue: r = String, height: i = "h-2", className: a }) {
	if (t === 0) return null;
	let o = e.filter((e) => e.count > 0).map((e) => `${r(e.count)} ${e.label}`).join(", ");
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: M("w-full bg-muted rounded-full flex overflow-hidden", i, a),
		title: o,
		role: "progressbar",
		"aria-label": n,
		"aria-valuetext": `${r(e.reduce((e, t) => e + t.count, 0))} of ${r(t)}. ${o}`,
		"aria-valuemin": 0,
		"aria-valuemax": t,
		"aria-valuenow": e.reduce((e, t) => e + t.count, 0),
		children: e.map((e, n) => {
			if (e.count === 0) return null;
			let a = e.count / t * 100, o = Ur(e.color);
			return /* @__PURE__ */ (0, z.jsx)("div", {
				className: M(o ? e.color : void 0, i, "transition-all duration-300"),
				style: {
					width: `${a}%`,
					...o ? {} : { backgroundColor: e.color }
				},
				title: `${r(e.count)} ${e.label}`
			}, n);
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/LogViewer.js
function Jr(e) {
	return e.map((e, t) => e.kind === "text" ? /* @__PURE__ */ (0, z.jsx)(Tr, {
		as: "span",
		text: e.text
	}, t) : /* @__PURE__ */ (0, z.jsxs)("details", {
		open: !e.closed,
		className: "block",
		"data-log-group": e.name,
		children: [/* @__PURE__ */ (0, z.jsxs)("summary", {
			className: "cursor-pointer select-none opacity-80 hover:opacity-100",
			children: [e.name || "group", /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "ml-1 opacity-60",
				children: [
					"(",
					e.lines,
					" ",
					e.lines === 1 ? "line" : "lines",
					")"
				]
			})]
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "border-l border-current/20 pl-2",
			children: Jr(e.children)
		})]
	}, t));
}
var Yr = {
	muted: {
		bg: "bg-muted",
		border: "border-border",
		text: "text-muted-foreground"
	},
	terminal: {
		bg: "bg-zinc-950",
		border: "border-zinc-800",
		text: "text-zinc-100"
	}
};
function Xr({ log: e, className: t }) {
	let { description: n, status: r, progress: i } = e;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("flex items-center gap-2 rounded-b border border-t-0 px-1.5 py-1 text-[11px]", t),
		"data-log-status": "",
		children: [
			n && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "shrink-0 font-medium",
				children: n
			}),
			r && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "min-w-0 flex-1 truncate",
				title: r,
				children: r
			}),
			i && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "ml-auto flex shrink-0 items-center gap-1.5 tabular-nums",
				children: [
					/* @__PURE__ */ (0, z.jsx)(qr, {
						label: "Progress",
						segments: [{
							count: i.done,
							color: "bg-blue-500",
							label: "done"
						}],
						total: i.total,
						height: "h-1.5",
						className: "w-24"
					}),
					i.done,
					"/",
					i.total
				]
			})
		]
	});
}
function Zr({ logs: e, collapsedLines: t = 5, tailLines: n, maxHeight: r, maxExpandedVh: i = 70, variant: a = "muted", bgClass: o, borderClass: s, className: c }) {
	let [l, u] = (0, R.useState)(!1), [d, f] = (0, R.useState)(!1), p = (0, R.useMemo)(() => Rr(e), [e]), m = (0, R.useMemo)(() => d ? [{
		kind: "text",
		text: e
	}] : p.sections, [
		d,
		e,
		p
	]), h = (0, R.useMemo)(() => n === void 0 ? l || r ? m : Vr(m, t, "head") : Vr(m, n, "tail"), [
		m,
		n,
		l,
		r,
		t
	]), g = (0, R.useMemo)(() => Br(m), [m]), _ = n === void 0 && g > t, v = Yr[a], y = !d && !!(p.description || p.status || p.progress), b = r ?? `${t * 1.4}em`, x = o ?? v.bg, S = s ?? v.border;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("relative", c),
		children: [
			/* @__PURE__ */ (0, z.jsx)("pre", {
				className: M("mt-0.5 text-[11px] rounded p-1.5 whitespace-pre-wrap overflow-y-auto border transition-all duration-200", y && "rounded-b-none", v.text, x, S),
				style: { maxHeight: l ? `${i}vh` : b },
				"data-log-variant": a,
				children: Jr(h)
			}),
			p.hasCommands && /* @__PURE__ */ (0, z.jsx)("button", {
				type: "button",
				"aria-pressed": d,
				title: "Show the log exactly as it was printed",
				className: M("absolute right-1 top-1.5 rounded border px-1 text-[10px] hover:opacity-100", d ? "opacity-100" : "opacity-60", v.text, x, S),
				onClick: () => f((e) => !e),
				children: "Raw"
			}),
			y && /* @__PURE__ */ (0, z.jsx)(Xr, {
				log: p,
				className: M(v.text, x, S)
			}),
			_ && /* @__PURE__ */ (0, z.jsx)("button", {
				type: "button",
				className: M("text-[10px] mt-0.5", l ? "text-muted-foreground" : "text-primary hover:opacity-80"),
				onClick: () => u((e) => !e),
				children: l ? `▲ Collapse (${g} lines)` : `▼ Show more (${g} lines)`
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/useOperations.js
function Qr(e) {
	return (0, L.useQuery)({
		queryKey: ["openapi-spec"],
		queryFn: () => e.getOpenAPISpec(),
		staleTime: 3e5
	});
}
function $r(e) {
	let { data: t, ...n } = Qr(e);
	return {
		operations: (0, R.useMemo)(() => {
			if (!t) return [];
			let e = [];
			for (let [n, r] of Object.entries(t.paths)) for (let [t, i] of Object.entries(r)) e.push({
				path: n,
				method: t,
				operation: i
			});
			return e;
		}, [t]),
		spec: t,
		...n
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/FilterFormFields.js
function ei({ filters: e, timeRange: t, autoSubmit: n, isSubmitting: r, submitLabel: i, submittingLabel: a, className: o, showSubmit: s = !0 }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("space-y-3", o),
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "divide-y divide-border border-y border-border",
			children: [e.map((e) => /* @__PURE__ */ (0, z.jsx)(ti, {
				filter: e,
				autoSubmit: n
			}, e.key)), t && /* @__PURE__ */ (0, z.jsx)(ii, { timeRange: t })]
		}), !n && s && /* @__PURE__ */ (0, z.jsx)("div", {
			className: "flex justify-end",
			children: /* @__PURE__ */ (0, z.jsx)(N, {
				type: "submit",
				disabled: r,
				children: r ? a : i
			})
		})]
	});
}
function ti({ filter: e, autoSubmit: t }) {
	let n = `clicky-param-${e.key.replace(/[^a-zA-Z0-9_-]/g, "-")}`;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		title: e.description,
		className: M("grid grid-cols-1 gap-2 py-2 sm:grid-cols-[minmax(8rem,14rem)_minmax(0,1fr)] sm:items-center", e.disabled && "opacity-60"),
		children: [/* @__PURE__ */ (0, z.jsx)("label", {
			htmlFor: n,
			className: "text-sm font-medium text-muted-foreground",
			children: e.label
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "min-w-0",
			children: ni(e, n, t)
		})]
	});
}
function ni(e, t, n) {
	if (e.kind === "date-range") return /* @__PURE__ */ (0, z.jsx)(C, {
		kind: e.timeEnabled === !1 ? "date" : "time",
		label: e.label,
		align: "left",
		from: e.from ?? "",
		to: e.to ?? "",
		onApply: e.onApply,
		...e.disabled === void 0 ? {} : { disabled: e.disabled },
		...e.presets ? { presets: e.presets } : {},
		...e.timeEnabled === void 0 ? {} : { timeEnabled: e.timeEnabled },
		...e.timeZone ? { timeZone: e.timeZone } : {},
		...e.timeZones ? { timeZones: e.timeZones } : {},
		...e.fromPlaceholder ? { fromPlaceholder: e.fromPlaceholder } : {},
		...e.toPlaceholder ? { toPlaceholder: e.toPlaceholder } : {}
	});
	if (e.kind === "enum") return /* @__PURE__ */ (0, z.jsxs)("select", {
		id: t,
		"aria-label": e.label,
		className: oi,
		value: e.value,
		disabled: e.disabled,
		onChange: (t) => e.onChange(t.target.value),
		children: [/* @__PURE__ */ (0, z.jsx)("option", {
			value: "",
			children: e.placeholder ?? ""
		}), e.options.map((e) => /* @__PURE__ */ (0, z.jsx)("option", {
			value: e.value,
			children: e.label ?? e.value
		}, e.value))]
	});
	if (e.kind === "boolean") return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex h-8 items-center",
		children: /* @__PURE__ */ (0, z.jsx)("input", {
			id: t,
			type: "checkbox",
			"aria-label": e.label,
			className: "h-4 w-4 accent-primary disabled:cursor-not-allowed",
			checked: e.value,
			disabled: e.disabled,
			onChange: (t) => e.onChange(t.target.checked)
		})
	});
	if (e.kind === "lookup") {
		let n = `${t}-options`;
		return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)("input", {
			id: t,
			type: e.inputType === "number" ? "number" : "text",
			"aria-label": e.label,
			className: oi,
			...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
			value: e.value,
			list: n,
			disabled: e.disabled,
			onChange: (t) => e.onChange(t.target.value)
		}), /* @__PURE__ */ (0, z.jsx)("datalist", {
			id: n,
			children: e.options.map((e) => /* @__PURE__ */ (0, z.jsx)("option", {
				value: e.value,
				label: e.label ?? e.value,
				disabled: e.disabled
			}, e.value))
		})] });
	}
	if (e.kind === "lookup-multi") {
		let n = `${t}-options`;
		return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)("input", {
			id: t,
			type: "text",
			"aria-label": e.label,
			className: oi,
			...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
			value: e.value.join(", "),
			list: n,
			disabled: e.disabled,
			onChange: (t) => e.onChange(ai(t.target.value))
		}), /* @__PURE__ */ (0, z.jsx)("datalist", {
			id: n,
			children: e.options.map((e) => /* @__PURE__ */ (0, z.jsx)("option", {
				value: e.value,
				label: e.label ?? e.value,
				disabled: e.disabled
			}, e.value))
		})] });
	}
	return e.kind === "multi" ? /* @__PURE__ */ (0, z.jsx)(ri, {
		filter: e,
		id: t
	}) : e.kind === "number" || e.kind === "duration" ? /* @__PURE__ */ (0, z.jsx)(p, {
		filter: e,
		chrome: "embedded",
		autoSubmit: n
	}) : e.kind === "text" ? /* @__PURE__ */ (0, z.jsx)("input", {
		id: t,
		type: "text",
		"aria-label": e.label,
		className: oi,
		...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
		value: e.value,
		disabled: e.disabled,
		onChange: (t) => e.onChange(t.target.value)
	}) : /* @__PURE__ */ (0, z.jsx)("input", {
		id: t,
		type: "text",
		"aria-label": e.label,
		className: oi,
		value: JSON.stringify(e.value),
		disabled: !0,
		readOnly: !0
	});
}
function ri({ filter: e, id: t }) {
	let n = e.truncated && e.total ? Math.max(e.total - e.options.length, 0) : 0;
	return /* @__PURE__ */ (0, z.jsx)(He, {
		multiple: !0,
		id: t,
		ariaLabel: e.label,
		value: Object.keys(e.value),
		options: e.options.map((e) => ({
			value: e.value,
			label: typeof e.label == "string" ? e.label : e.title ?? e.value,
			...e.disabled === void 0 ? {} : { disabled: e.disabled },
			...e.title === void 0 ? {} : { title: e.title }
		})),
		onChange: (t) => {
			let n = {};
			for (let r of t) n[r] = e.value[r] ?? "include";
			e.onChange(n);
		},
		allowCustomValue: e.allowCustomValue ?? !1,
		...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
		...e.disabled === void 0 ? {} : { disabled: e.disabled },
		...e.className === void 0 ? {} : { className: e.className },
		...n > 0 ? { footer: `… and ${n.toLocaleString()} more` } : {}
	});
}
function ii({ timeRange: e }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "grid grid-cols-1 gap-2 py-2 sm:grid-cols-[minmax(8rem,14rem)_minmax(0,1fr)] sm:items-center",
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "text-sm font-medium text-muted-foreground",
			children: "Time range"
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "min-w-0",
			children: /* @__PURE__ */ (0, z.jsx)(C, {
				kind: e.timeEnabled ? "time" : "date",
				label: "Time range",
				align: "left",
				from: e.from ?? "",
				to: e.to ?? "",
				onApply: e.onApply,
				...e.presets ? { presets: e.presets } : {},
				...e.timeEnabled === void 0 ? {} : { timeEnabled: e.timeEnabled },
				...e.timeZone ? { timeZone: e.timeZone } : {},
				...e.timeZones ? { timeZones: e.timeZones } : {},
				...e.fromPlaceholder ? { fromPlaceholder: e.fromPlaceholder } : {},
				...e.toPlaceholder ? { toPlaceholder: e.toPlaceholder } : {}
			})
		})]
	});
}
function ai(e) {
	return e.split(",").map((e) => e.trim()).filter(Boolean);
}
var oi = "h-8 w-full min-w-0 rounded-md border border-input bg-background px-2 text-sm text-foreground outline-none placeholder:text-placeholder disabled:cursor-not-allowed disabled:bg-muted/40 focus-visible:ring-2 focus-visible:ring-ring";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/FilterForm.js
function si({ client: e, path: t, method: n, parameters: r = [], initialValues: i = {}, lockedValues: a = {}, hideLocked: o = !1, enableLookup: s = n.toUpperCase() === "GET", autoSubmit: c = !1, submitLabel: l = "Execute request", submittingLabel: u = "Executing…", emptyMessage: d = "This operation does not require input.", isSubmitting: f = !1, className: p, formId: m, showSubmit: h = !0, excludedParameterNames: _ = [], presentation: v = "form", onChange: y, onSubmit: b }) {
	let x = (0, R.useMemo)(() => `${n}:${t}:${JSON.stringify(i)}:${JSON.stringify(a)}`, [
		i,
		a,
		n,
		t
	]), S = (0, R.useMemo)(() => r.filter((e) => !_.includes(e.name)), [_, r]), [C, w] = (0, R.useState)(() => wt(r, n, a, i)), [T, E] = (0, R.useState)(""), D = vt(C, 250), O = (0, R.useRef)(null), k = (0, R.useRef)(y);
	(0, R.useEffect)(() => {
		k.current = y;
	}), (0, R.useEffect)(() => {
		k.current?.(C);
	}, [C]);
	let ee = (0, R.useMemo)(() => bt(D, r), [D, r]), A = (0, L.useQuery)({
		queryKey: [
			"filter-form-lookup",
			n,
			t,
			ee
		],
		queryFn: async () => await e.lookupFilters?.(t, n, ee, { Accept: "application/json+clicky" }) ?? { filters: {} },
		enabled: s && !!e.lookupFilters && r.some((e) => e.in === "query"),
		placeholderData: L.keepPreviousData,
		staleTime: 3e4,
		retry: 0
	}), { data: te } = Qr(e), ne = te?.components?.["x-clicky-filters"], j = (0, R.useMemo)(() => Tt(S, C, w, {
		lookup: A.data,
		components: ne,
		lockedValues: a,
		hideLocked: o
	}), [
		ne,
		o,
		a,
		A.data,
		S,
		C
	]), re = j.filters.length > 0 || j.search != null || j.timeRange != null;
	async function ie(e) {
		e?.preventDefault();
		let t = r.filter((e) => e.required ? (a[e.name] ?? C[e.name] ?? "").trim() === "" : !1);
		t.length > 0 ? E(`Missing required fields: ${t.map((e) => xt(e.name)).join(", ")}`) : (E(""), await b(St(C)));
	}
	return (0, R.useEffect)(() => {
		w(wt(r, n, a, i)), E(""), O.current = null;
	}, [x]), (0, R.useEffect)(() => {
		if (!c || r.filter((e) => e.required ? (a[e.name] ?? D[e.name] ?? "").trim() === "" : !1).length > 0) return;
		let e = St(D), t = JSON.stringify(e);
		O.current !== t && (O.current = t, E(""), b(e));
	}, [
		c,
		D,
		a,
		b,
		r
	]), /* @__PURE__ */ (0, z.jsxs)("form", {
		id: m,
		className: "space-y-3",
		onSubmit: ie,
		children: [re ? v === "filter-bar" ? /* @__PURE__ */ (0, z.jsx)(g, {
			autoSubmit: c,
			filters: j.filters,
			overflowMode: "wrap",
			...j.search ? { search: j.search } : {},
			...j.timeRange ? { timeRange: j.timeRange } : {},
			...c ? {} : {
				onApply: () => void ie(),
				applyLabel: l,
				isPending: f
			},
			...p ? { className: p } : {}
		}) : /* @__PURE__ */ (0, z.jsx)(ei, {
			autoSubmit: c,
			filters: j.filters,
			isSubmitting: f,
			submitLabel: l,
			submittingLabel: u,
			showSubmit: h,
			...j.timeRange ? { timeRange: j.timeRange } : {},
			...p ? { className: p } : {}
		}) : /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center justify-between gap-4",
			children: [/* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-sm text-muted-foreground",
				children: d
			}), h ? /* @__PURE__ */ (0, z.jsx)(N, {
				type: "button",
				onClick: ie,
				disabled: f,
				children: f ? u : l
			}) : null]
		}), T && /* @__PURE__ */ (0, z.jsx)("div", {
			className: "rounded-md border border-destructive/40 bg-destructive/5 p-3 text-sm text-destructive",
			children: T
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/operationErrorDiagnostics.js
function ci(e, t) {
	return /* @__PURE__ */ (0, z.jsx)(a, {
		title: t,
		diagnostics: li(e)
	});
}
function li(e) {
	let t = gi(e), n = e instanceof Error ? e.message : String(e ?? ""), r = t?.responseData, i = _i(t, "responseBody"), a = s(r ?? e, n) ?? {
		message: n || "Request failed",
		context: []
	}, o = ui(r), c = [
		...di(t),
		...fi(r),
		...pi(o),
		...a.context
	], l = [
		...mi(o),
		...hi(i, a.message),
		...a.details ?? []
	], u = a.stacktrace ?? (e instanceof Error ? e.stack : void 0);
	return {
		...a,
		message: a.message || n || "Request failed",
		context: c,
		raw: e,
		...l.length > 0 ? { details: l } : {},
		...u === void 0 ? {} : { stacktrace: u }
	};
}
function ui(e) {
	return gi(gi(e)?.diagnostics) || null;
}
function di(e) {
	if (!e) return [];
	let t = [], n = _i(e, "method"), r = _i(e, "url"), i = e.status;
	return n && t.push(["Method", n]), r && t.push(["URL", r]), typeof i == "number" && t.push(["Status", String(i)]), t;
}
function fi(e) {
	let t = _i(gi(e), "code");
	return t ? [["Code", t]] : [];
}
function pi(e) {
	if (!e) return [];
	let t = [];
	e.provider && t.push(["Provider", e.provider]);
	let n = e.response?.durationMs;
	typeof n == "number" && t.push(["Duration", `${n}ms`]);
	let r = e.response?.returnedRows;
	return typeof r == "number" && t.push(["Rows", String(r)]), t;
}
function mi(e) {
	if (!e?.request) return [];
	let t = [], n = e.request.query;
	typeof n == "string" && n.trim() && t.push({
		label: "Query",
		value: n
	});
	let r = e.request.arguments;
	Array.isArray(r) && r.length > 0 && t.push({
		label: "Arguments",
		value: JSON.stringify(r, null, 2)
	});
	let i = gi(e.request.options);
	return i && Object.keys(i).length > 0 && t.push({
		label: "Options",
		value: JSON.stringify(i, null, 2)
	}), t;
}
function hi(e, t) {
	return !e || e === t ? [] : [{
		label: "Response",
		value: e
	}];
}
function gi(e) {
	return !e || typeof e != "object" || Array.isArray(e) ? null : e;
}
function _i(e, t) {
	let n = e?.[t];
	return typeof n == "string" && n.trim() ? n : void 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/classify.js
function vi(e) {
	if (!e) return null;
	let t = e.stdout || e.output || "";
	if (!t.trim()) return null;
	try {
		return JSON.parse(t);
	} catch {
		return null;
	}
}
function yi(e, t) {
	if (t.length === 0) return [];
	let n = new Set(t);
	return e.filter((e) => (e.operation.tags ?? []).some((e) => n.has(e)) ? !0 : e.method === "get" && n.has(e.operation.operationId ?? ""));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ExecutionTree.js
function bi({ roots: e, className: t, empty: n, showControls: r, defaultOpenDepth: i = 1, costThreshold: a, renderRow: o, renderDetail: s, renderAfterChildren: c, loadChildren: l }) {
	return /* @__PURE__ */ (0, z.jsx)(Ge, {
		roots: e,
		getKey: (e) => e.id,
		getChildren: (e) => e.children,
		defaultOpen: (e, t) => t < i,
		...t === void 0 ? {} : { className: t },
		...n === void 0 ? {} : { empty: n },
		...r === void 0 ? {} : { showControls: r },
		...s ? { renderDetail: s } : {},
		...c ? { renderAfterChildren: c } : {},
		...l ? {
			loadChildren: l,
			hasMoreChildren: (e) => e.expandable === !0
		} : {},
		renderRow: ({ node: e }) => o ? o(e) : /* @__PURE__ */ (0, z.jsx)(xi, {
			node: e,
			costThreshold: a
		})
	});
}
function xi({ node: e, costThreshold: t }) {
	let n = t != null && e.cost != null && e.cost >= t;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-w-0 flex-1 flex-wrap items-center gap-2 font-mono text-xs",
		children: [
			e.status && /* @__PURE__ */ (0, z.jsx)(wi, { status: e.status }),
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "font-semibold text-foreground",
				children: e.label
			}),
			e.cost != null && /* @__PURE__ */ (0, z.jsx)("span", {
				className: n ? "text-red-600" : "text-muted-foreground",
				children: Si(e)
			}),
			e.times != null && e.times > 1 && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "text-muted-foreground/60",
				children: ["×", e.times]
			}),
			e.className && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "break-all text-muted-foreground/60",
				children: [e.className, e.lineNumber != null && e.lineNumber > 0 ? `:${e.lineNumber}` : ""]
			}),
			e.detail && Object.entries(e.detail).map(([e, t]) => /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "text-muted-foreground/60",
				children: [
					e,
					"=",
					t
				]
			}, e))
		]
	});
}
function Si(e) {
	let t = e.unit || "ms", n = e.cost ?? 0;
	return t === "ms" ? `${n.toFixed(3)}ms` : `${n} ${t}`;
}
var Ci = {
	ok: "text-green-600",
	success: "text-green-600",
	error: "text-red-600",
	warning: "text-amber-500",
	running: "text-blue-600",
	pending: "text-muted-foreground"
};
function wi({ status: e }) {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: `shrink-0 ${Ci[e] ?? "text-muted-foreground"}`,
		title: e,
		children: "●"
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/clicky-icon-glyphs.js
var Ti = {
	"ion:warning": E,
	"ion:information-circle": jt,
	"ion:information": jt,
	"ion:checkmark": dt,
	"ion:close": O
}, Ei = [
	"java.",
	"javax.",
	"sun.",
	"jdk.",
	"com.sun.",
	"oracle.jrockit."
];
function Di(e, t = []) {
	return Ei.some((t) => e.startsWith(t)) || t.some((t) => e.startsWith(t));
}
function Oi(e, t) {
	return [e.split(".").filter(Boolean).pop() ?? e, t].filter(Boolean).join(".");
}
function ki(e, t) {
	if (e) return t === void 0 ? e : `${e}:${t}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/stacktrace-parse.js
var Ai = /^\s*at\s+([\w$.]+)\.([\w$<>]+)\(([^)]+)\)/, ji = /^\.\.\.\s+\d+\s+more$/;
function Mi(e) {
	let t = {
		causedBy: [],
		frames: [],
		language: "java"
	};
	if (!e || !e.trim()) return t;
	let n = [];
	for (let r of e.split("\n")) {
		let e = r.trim();
		if (!e || ji.test(e)) continue;
		let i = Ai.exec(r);
		if (i && i[1] && i[2] && i[3] !== void 0) t.frames.push(Pi(i[1], i[2], i[3]));
		else if (e.startsWith("Caused by:")) t.causedBy.push(e.slice(10).trim());
		else if (e.startsWith("Internal Exception:")) t.causedBy.push(e.slice(19).trim());
		else {
			if (!t.exceptionClass) {
				let n = Ni(e);
				if (n) {
					t.exceptionClass = n.exceptionClass, n.message && (t.message = n.message);
					continue;
				}
			}
			n.push(e);
		}
	}
	return !t.message && n.length > 0 && (t.message = n.join(" ")), t;
}
function Ni(e) {
	let t = e.indexOf(":"), n = t === -1 ? e : e.slice(0, t);
	if (!n || ![
		"Exception",
		"Error",
		"Throwable"
	].some((e) => n.endsWith(e))) return null;
	for (let e of n) {
		let t = e.charCodeAt(0);
		if (!(t >= 48 && t <= 57 || t >= 65 && t <= 90 || t >= 97 && t <= 122 || e === "_" || e === "." || e === "$")) return null;
	}
	if (t === -1) return { exceptionClass: n };
	let r = e.slice(t + 1).trimStart();
	return r ? {
		exceptionClass: n,
		message: r
	} : { exceptionClass: n };
}
function Pi(e, t, n) {
	let r = n.trim(), i, a, o = !1;
	if (r === "Native Method") o = !0;
	else if (r !== "Unknown Source") {
		let e = (r.split(" ~[")[0] ?? r).trim(), t = e.lastIndexOf(":");
		if (t >= 0) {
			i = e.slice(0, t);
			let n = Number(e.slice(t + 1));
			Number.isFinite(n) && (a = n);
		} else i = e;
	}
	let s = `${e}.${t}`, c = ki(i, a) ?? (o ? "Native Method" : void 0), l = {
		functionName: s,
		displayName: Oi(e, t),
		kind: "frame",
		runtime: Di(e),
		nativeMethod: o,
		class: e,
		method: t
	};
	return i !== void 0 && (l.file = i), a !== void 0 && (l.line = a), c !== void 0 && (l.location = c), l;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/FrameSourceWindow.js
function Fi({ frame: e, className: t, focalTone: n = "error", markers: r }) {
	let i = (0, R.useMemo)(() => e.sourceLines ?? [], [e.sourceLines]), a = e.sourceStartLine ?? 0, o = e.sourceLineNumbers, s = e.line ?? -1, c = e.sourceLanguage, [l, u] = (0, R.useState)(null);
	if ((0, R.useEffect)(() => {
		if (i.length === 0) {
			u(null);
			return;
		}
		let e = !1;
		return Be(i.join("\n"), { lang: c }).then((t) => {
			e || u(t);
		}), () => {
			e = !0;
		};
	}, [i, c]), i.length === 0) return null;
	let d = "bg-primary/10 font-semibold text-foreground", f = {
		neutral: d,
		error: "bg-red-500/10 font-semibold text-red-800 dark:text-red-300",
		warning: "bg-amber-500/10 font-semibold text-foreground",
		info: "bg-sky-500/10 font-semibold text-foreground"
	}[n], p = new Map(r?.map((e) => [e.line, e.content]));
	return /* @__PURE__ */ (0, z.jsx)("div", {
		"data-scroll-x": !0,
		className: M("mx-3 mb-2 ml-12 overflow-x-auto max-sm:ml-6 rounded border border-border/60 bg-muted/30 py-1 font-mono text-[11px] leading-relaxed", t),
		children: i.map((e, t) => {
			let r = o?.[t] ?? a + t, i = o === void 0 || r > 0, c = i && r === s, u = i ? p.get(r) : void 0;
			return /* @__PURE__ */ (0, z.jsxs)("div", {
				"data-source-line": i ? r : void 0,
				"data-source-tone": c ? n : void 0,
				"data-marked": u === void 0 ? void 0 : "true",
				className: ["grid min-w-max grid-cols-[3.5rem_minmax(24rem,1fr)] gap-3 px-2", c ? f : u === void 0 ? "text-foreground" : d].join(" "),
				children: [
					/* @__PURE__ */ (0, z.jsxs)("span", {
						className: "select-none text-right text-muted-foreground",
						children: [c || u !== void 0 ? ">" : "", i ? r : ""]
					}),
					/* @__PURE__ */ (0, z.jsx)("code", {
						className: "whitespace-pre",
						children: e ? /* @__PURE__ */ (0, z.jsx)(Pe, {
							tokens: l?.[t],
							content: e
						}) : " "
					}),
					u === void 0 ? null : /* @__PURE__ */ (0, z.jsx)("span", {
						"data-source-marker": !0,
						className: "col-start-2 -mt-0.5 mb-0.5 font-sans font-normal",
						children: u
					})
				]
			}, `${r}-${t}`);
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/FrameSourceWindow.utils.js
function Ii(e) {
	return !!e.sourceLines && e.sourceLines.length > 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/StackFrameRow.js
function Li({ frame: e, index: t, showIndex: n = !1, frameActions: r, renderFramePart: i, renderFrameDetail: a, frameActionsVisibility: o = "hover" }) {
	let s = e.kind !== "frame", c = e.displayName || e.method || e.functionName, l = r?.(e, t), u = s ? null : a?.(e, t);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: [
			"group grid gap-x-2 gap-y-0.5 px-3 py-0.5 text-xs",
			n ? "grid-cols-[2rem_minmax(0,1fr)_auto]" : "grid-cols-[1.25rem_minmax(0,1fr)_auto]",
			e.runtime ? "text-muted-foreground" : "text-foreground"
		].join(" "),
		children: [
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex items-start justify-end gap-1 pt-0.5 font-mono text-[10px] text-muted-foreground",
				children: [n && /* @__PURE__ */ (0, z.jsx)("span", {
					"data-frame-index": !0,
					children: t + 1
				}), /* @__PURE__ */ (0, z.jsx)(D, {
					icon: Ri(e),
					className: "mt-px shrink-0 text-[11px]"
				})]
			}),
			/* @__PURE__ */ (0, z.jsx)("div", {
				className: "min-w-0",
				children: /* @__PURE__ */ (0, z.jsx)("div", {
					className: "flex min-w-0 flex-wrap items-baseline gap-x-2 gap-y-0.5",
					children: s ? /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)("span", {
						className: "min-w-0 break-all font-mono font-semibold leading-4 opacity-70",
						children: e.functionName
					}), e.annotationText && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "min-w-0 break-all font-mono text-[11px] font-normal opacity-80",
						children: e.annotationText
					})] }) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
						i ? i("method", e, t) : /* @__PURE__ */ (0, z.jsx)("span", {
							className: "min-w-0 break-all font-mono font-semibold leading-4",
							children: c
						}),
						e.class && (i ? i("class", e, t) : /* @__PURE__ */ (0, z.jsx)("span", {
							className: "min-w-0 break-all font-mono text-[11px] text-muted-foreground",
							children: e.class
						})),
						e.location && (i ? i("location", e, t) : /* @__PURE__ */ (0, z.jsx)("span", {
							className: "rounded border border-border bg-muted/40 px-1.5 py-px font-mono text-[10px] text-muted-foreground",
							children: e.location
						}))
					] })
				})
			}),
			l ? /* @__PURE__ */ (0, z.jsx)("div", {
				className: ["flex shrink-0 items-start gap-1", o === "hover" ? "opacity-0 transition-opacity focus-within:opacity-100 group-hover:opacity-100 [@media(hover:none)]:opacity-100" : "opacity-100"].join(" "),
				children: l
			}) : /* @__PURE__ */ (0, z.jsx)("div", {}),
			!s && Ii(e) ? /* @__PURE__ */ (0, z.jsx)("div", {
				className: "col-span-3",
				children: /* @__PURE__ */ (0, z.jsx)(Fi, { frame: e })
			}) : null,
			u ? /* @__PURE__ */ (0, z.jsx)("div", {
				className: "col-start-2 col-span-2 min-w-0",
				children: u
			}) : null
		]
	});
}
function Ri(e) {
	switch (e.kind) {
		case "locked": return ee;
		case "waiting_to_lock": return On;
		case "waiting_on":
		case "parking": return f;
	}
	return e.nativeMethod ? er : e.runtime ? o : e.method || e.class ? n : Dn;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/RenderedStackTrace.js
function zi({ input: e, language: t = "java", resolver: n, contextLines: r = 3, hideRuntimeOnly: i = !1, include: a, exclude: o, frameActions: s, renderFramePart: c, renderFrameDetail: l, frameActionsVisibility: u = "hover", showFrameIndex: d = !0, frameFilter: f, renderCauseDetail: p, className: m }) {
	let h = (0, R.useMemo)(() => typeof e == "string" ? Mi(e) : e, [e, t]), g = (0, R.useMemo)(() => n ? h.frames.map((e) => {
		if (e.sourceLines && e.sourceLines.length > 0) return e;
		let t = n(e, r);
		if (!t) return e;
		let { line: i, ...a } = t;
		return {
			...e,
			...a
		};
	}) : h.frames, [
		h.frames,
		n,
		r
	]), _ = (0, R.useMemo)(() => g.filter((e) => i && e.runtime || f && !f(e) || o && o.some((t) => e.class?.startsWith(t)) ? !1 : a && a.length > 0 ? a.some((t) => e.class?.startsWith(t)) : !0), [
		g,
		i,
		a,
		o,
		f
	]);
	if (_.length === 0 && !h.exceptionClass) return null;
	let v = _.length !== g.length;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: ["overflow-hidden rounded-md border border-border bg-background text-foreground", m].filter(Boolean).join(" "),
		children: [
			(h.exceptionClass || h.message) && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "border-b border-border bg-red-500/5 px-3 py-2",
				children: /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "flex min-w-0 items-start gap-2",
					children: [/* @__PURE__ */ (0, z.jsx)(D, {
						icon: Nn,
						className: "mt-0.5 shrink-0 text-sm text-red-600 dark:text-red-400"
					}), /* @__PURE__ */ (0, z.jsxs)("div", {
						className: "min-w-0 flex-1",
						children: [h.exceptionClass && /* @__PURE__ */ (0, z.jsx)("div", {
							className: "break-all font-mono text-xs font-semibold text-red-700 dark:text-red-300",
							children: h.exceptionClass
						}), h.message && /* @__PURE__ */ (0, z.jsx)("div", {
							className: "mt-0.5 whitespace-pre-wrap break-words text-xs text-foreground",
							children: h.message
						})]
					})]
				})
			}),
			h.causedBy.length > 0 && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "space-y-1 border-b border-border bg-orange-500/5 px-3 py-2",
				children: h.causedBy.map((e, t) => {
					let n = p?.(e, t);
					return /* @__PURE__ */ (0, z.jsxs)("div", {
						"data-cause-index": t,
						className: "min-w-0",
						children: [/* @__PURE__ */ (0, z.jsxs)("div", {
							className: "flex min-w-0 items-start gap-2 font-mono text-[11px] text-orange-700 dark:text-orange-300",
							children: [
								/* @__PURE__ */ (0, z.jsx)(D, {
									icon: Dn,
									className: "mt-0.5 shrink-0 text-xs"
								}),
								/* @__PURE__ */ (0, z.jsx)("span", {
									className: "shrink-0 opacity-75",
									children: "Caused by"
								}),
								/* @__PURE__ */ (0, z.jsx)("span", {
									className: "min-w-0 break-all",
									children: e
								})
							]
						}), n ? /* @__PURE__ */ (0, z.jsx)("div", {
							className: "mt-1 pl-5",
							children: n
						}) : null]
					}, t);
				})
			}),
			/* @__PURE__ */ (0, z.jsx)("div", {
				className: "divide-y divide-border/60",
				children: _.map((e, t) => /* @__PURE__ */ (0, z.jsx)(Li, {
					frame: e,
					index: t,
					showIndex: d,
					...s ? { frameActions: s } : {},
					...c ? { renderFramePart: c } : {},
					...l ? { renderFrameDetail: l } : {},
					frameActionsVisibility: u
				}, `${e.functionName}-${t}`))
			}),
			v && /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "border-t border-border bg-muted/30 px-3 py-1.5 text-[11px] text-muted-foreground",
				children: [
					"Showing ",
					_.length,
					" of ",
					g.length,
					" frames"
				]
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/clicky-parse.js
function Bi(e) {
	if (typeof e == "string") try {
		return Vi(JSON.parse(e));
	} catch (t) {
		return {
			ok: !1,
			message: t instanceof Error ? t.message : "Failed to parse JSON",
			raw: e
		};
	}
	return Vi(e);
}
function Vi(e) {
	if (!e || typeof e != "object") return {
		ok: !1,
		message: "Payload must be an object",
		raw: String(e ?? "")
	};
	let t = e;
	return "version" in t && t.version === 1 && t.node && Hi(t.node) ? {
		ok: !0,
		document: t
	} : Hi(t) ? {
		ok: !0,
		document: {
			version: 1,
			node: t
		}
	} : {
		ok: !1,
		message: "Payload is neither a Clicky document nor a Clicky node",
		raw: JSON.stringify(e, null, 2)
	};
}
function Hi(e) {
	return !!e && typeof e == "object" && typeof e.kind == "string";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/clicky-export/ClickyExportDialog.js
function Ui({ open: e, onClose: t, title: n = "Export", formats: r, scopes: i, onDownload: a, pendingContent: o, allowCloseWhilePending: s = !1 }) {
	let [c, l] = (0, R.useState)(r[0]?.format), [u, d] = (0, R.useState)(i[0]?.scope), [f, p] = (0, R.useState)(!1), [m, h] = (0, R.useState)("");
	(0, R.useEffect)(() => {
		e && h("");
	}, [e]);
	let g = i.find((e) => e.scope === u), _ = async () => {
		if (c) {
			p(!0), h("");
			try {
				await a({
					format: c,
					scope: u
				}), t();
			} catch (e) {
				h(e instanceof Error ? e.message : "The export failed");
			} finally {
				p(!1);
			}
		}
	};
	return /* @__PURE__ */ (0, z.jsx)(ot, {
		open: e,
		onClose: t,
		title: n,
		size: "lg",
		closeOnEsc: !0,
		footer: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center justify-end gap-2",
			children: [/* @__PURE__ */ (0, z.jsx)(N, {
				variant: "outline",
				onClick: t,
				disabled: f && !s,
				children: f && s ? "Continue in background" : "Cancel"
			}), /* @__PURE__ */ (0, z.jsx)(N, {
				onClick: () => void _(),
				loading: f,
				disabled: !c,
				children: "Download"
			})]
		}),
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "space-y-4",
			children: [
				f && o,
				m && /* @__PURE__ */ (0, z.jsx)("div", {
					role: "alert",
					className: "rounded-md border border-destructive/40 bg-destructive/5 p-3 text-sm text-destructive",
					children: m
				}),
				i.length > 1 ? /* @__PURE__ */ (0, z.jsxs)("fieldset", { children: [/* @__PURE__ */ (0, z.jsx)("legend", {
					className: "mb-1.5 text-[11px] font-medium uppercase tracking-wide text-muted-foreground",
					children: "Rows"
				}), /* @__PURE__ */ (0, z.jsx)("div", {
					className: "flex flex-wrap gap-2",
					children: i.map((e) => /* @__PURE__ */ (0, z.jsxs)("label", {
						className: M("cursor-pointer rounded-md border px-3 py-1.5 text-sm transition-colors", e.scope === u ? "border-foreground/20 bg-accent text-accent-foreground" : "border-input hover:bg-accent hover:text-accent-foreground"),
						children: [/* @__PURE__ */ (0, z.jsx)("input", {
							type: "radio",
							name: "clicky-export-scope",
							"aria-label": e.label,
							className: "sr-only",
							checked: e.scope === u,
							onChange: () => d(e.scope)
						}), e.label]
					}, e.scope ?? "default"))
				})] }) : i[0]?.label && /* @__PURE__ */ (0, z.jsx)("p", {
					className: "text-sm text-muted-foreground",
					children: i[0].label
				}),
				/* @__PURE__ */ (0, z.jsxs)("fieldset", { children: [/* @__PURE__ */ (0, z.jsx)("legend", {
					className: "mb-1.5 text-[11px] font-medium uppercase tracking-wide text-muted-foreground",
					children: "Format"
				}), /* @__PURE__ */ (0, z.jsx)("div", {
					className: "grid gap-1 sm:grid-cols-2",
					children: r.map((e) => {
						let t = g?.note?.(e.format);
						return /* @__PURE__ */ (0, z.jsxs)("label", {
							className: M("flex cursor-pointer items-start gap-2 rounded-md border px-3 py-2 text-left transition-colors", e.format === c ? "border-foreground/20 bg-accent text-accent-foreground" : "border-transparent hover:bg-accent hover:text-accent-foreground"),
							children: [
								/* @__PURE__ */ (0, z.jsx)("input", {
									type: "radio",
									name: "clicky-export-format",
									"aria-label": e.label,
									className: "sr-only",
									checked: e.format === c,
									onChange: () => l(e.format)
								}),
								e.icon && /* @__PURE__ */ (0, z.jsx)(D, {
									icon: e.icon,
									className: M("mt-0.5 shrink-0 text-sm", e.iconClassName ?? "text-muted-foreground")
								}),
								/* @__PURE__ */ (0, z.jsxs)("span", {
									className: "min-w-0",
									children: [
										/* @__PURE__ */ (0, z.jsx)("span", {
											className: "block text-sm font-medium",
											children: e.label
										}),
										e.description && /* @__PURE__ */ (0, z.jsx)("span", {
											className: "mt-0.5 block text-xs text-muted-foreground",
											children: e.description
										}),
										t && /* @__PURE__ */ (0, z.jsx)("span", {
											className: "mt-0.5 block text-xs text-amber-700 [[data-theme=dark]_&]:text-amber-400",
											children: t
										})
									]
								})
							]
						}, e.format);
					})
				})] })
			]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/clicky-export/useClickyExport.js
function Wi({ formats: e, scopes: t, onDownload: n, label: r = "Export…", title: i }) {
	let [a, o] = (0, R.useState)(!1), s = (0, R.useCallback)(() => o(!1), []), c = e.length > 0, l = (0, R.useMemo)(() => c ? {
		id: "export",
		label: r,
		icon: $n,
		section: "",
		onSelect: () => o(!0)
	} : void 0, [c, r]);
	return c ? {
		action: l,
		dialog: /* @__PURE__ */ (0, z.jsx)(Ui, {
			open: a,
			onClose: s,
			formats: e,
			scopes: t,
			onDownload: n,
			...i ? { title: i } : {}
		})
	} : {
		action: void 0,
		dialog: null
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/clicky-download.js
var Gi = ["clicky", "json"], Ki = [
	"pdf",
	"html",
	"markdown",
	"yaml",
	"csv",
	"pretty",
	"excel",
	"slack"
], qi = [
	"yaml",
	"json",
	"csv",
	"pdf",
	"markdown"
];
function Ji({ url: e, download: t }) {
	return !(t ? t.all ?? !0 : e) || !e ? [] : t?.formats?.length ? [...t.formats] : [...qi];
}
function Yi(e) {
	return e?.scopes?.length ? e.scopes : [void 0];
}
function Xi(e, t, n) {
	let r = n?.formatMaxRows?.[e];
	if (r) return `Limited to ${r.toLocaleString()} rows`;
	if (t === "all" && n?.allRowsMode === "buffered") return "Compatibility mode buffers the complete result";
	if (t === "all" && n?.allRowsMode === "streaming") return "Streams rows as they are read";
}
function Zi({ url: e, download: t }) {
	return e ? Ji({
		url: e,
		download: t
	}).map((e) => {
		let t = na(e);
		return {
			format: e,
			label: t.label,
			description: t.description,
			icon: t.icon,
			...t.iconClassName ? { iconClassName: t.iconClassName } : {}
		};
	}) : [];
}
function Qi(e, t) {
	return Yi(e).map((n) => ({
		scope: n,
		label: n === "all" || n === void 0 ? $i(t) : "Current page",
		note: (t) => Xi(t, n, e)
	}));
}
function $i(e) {
	let t = e?.total;
	if (t === void 0) return "All rows";
	let n = t.toLocaleString();
	return e?.totalRelation === "gte" ? `All ${n}+ rows` : `All ${n} rows`;
}
async function ea({ url: e, format: t, scope: n, download: r }) {
	let i = "";
	if (await ta({
		url: e,
		format: t,
		...n ? { scope: n } : {},
		...r ? { download: r } : {},
		onError: (e) => {
			i = e;
		}
	}), i) throw Error(i);
}
async function ta({ url: e, format: t, scope: n, download: r, onPending: i, onError: a }) {
	a?.(""), i?.(!0);
	try {
		let i = r?.prepare ? await r.prepare({
			format: t,
			...n ? { scope: n } : {}
		}) : {
			url: e,
			...r?.label ? { label: r.label } : {}
		};
		if (!i.url.trim()) throw Error("The prepared download URL is empty");
		ua(ia(i.url, t, i.label ?? r?.label, n));
	} catch (e) {
		a?.(e instanceof Error ? e.message : "Preparing the download failed");
	} finally {
		i?.(!1);
	}
}
function na(e) {
	switch (e) {
		case "clicky": return {
			label: "Clicky",
			description: "Rendered Clicky JSON with the rich Clicky viewer",
			icon: k,
			accept: "application/json+clicky, application/clicky+json;q=0.9, application/json;q=0.8,*/*;q=0.7"
		};
		case "json": return {
			label: "JSON",
			description: "Plain JSON for inspecting the raw response body",
			icon: Wn,
			accept: "application/json, text/plain;q=0.8,*/*;q=0.7"
		};
		case "ndjson": return {
			label: "NDJSON",
			description: "Newline-delimited JSON for streaming data pipelines",
			icon: Wn,
			accept: "application/x-ndjson, application/ndjson;q=0.9,*/*;q=0.7"
		};
		case "pdf": return {
			label: "PDF",
			description: "Portable document for sharing and printing",
			icon: Zt,
			iconClassName: "text-rose-600 dark:text-rose-400",
			accept: "application/pdf, */*;q=0.7"
		};
		case "html": return {
			label: "HTML",
			description: "Browser-ready HTML preview of the formatted output",
			icon: Je,
			accept: "text/html, */*;q=0.7"
		};
		case "markdown": return {
			label: "Markdown",
			description: "Markdown formatted for docs, comments, and chat",
			icon: Gn,
			accept: "text/markdown, text/plain;q=0.8,*/*;q=0.7"
		};
		case "yaml": return {
			label: "YAML",
			description: "YAML for config-friendly inspection and export",
			icon: Je,
			iconClassName: "text-violet-600 dark:text-violet-400",
			accept: "application/yaml, text/yaml;q=0.9, text/plain;q=0.8,*/*;q=0.7"
		};
		case "csv": return {
			label: "CSV",
			description: "Comma-separated values for spreadsheets and imports",
			icon: Kn,
			iconClassName: "text-emerald-600 dark:text-emerald-400",
			accept: "text/csv, text/plain;q=0.8,*/*;q=0.7"
		};
		case "pretty": return {
			label: "Pretty",
			description: "Human-readable plain text output from the formatter",
			icon: Je,
			accept: "text/plain, */*;q=0.7"
		};
		case "excel": return {
			label: "Excel",
			description: "Spreadsheet workbook for offline analysis",
			icon: ln,
			accept: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet, */*;q=0.7"
		};
		case "slack": return {
			label: "Slack",
			description: "Slack Block Kit JSON for chat-native output",
			icon: cn,
			accept: "application/vnd.slack.block-kit+json, application/json;q=0.8,*/*;q=0.7"
		};
	}
}
function ra(e, t) {
	let n = typeof window > "u" ? "http://localhost" : window.location.origin, r = new URL(e, n);
	return r.searchParams.set("format", t === "clicky" ? "clicky-json" : t), da(e) ? r.toString() : `${r.pathname}${r.search}${r.hash}`;
}
function ia(e, t, n, r) {
	let i = ra(e, t), a = typeof window > "u" ? "http://localhost" : window.location.origin, o = new URL(i, a);
	return o.searchParams.set("filename", aa(e, t, n)), o.searchParams.set("_download", Date.now().toString()), r && o.searchParams.set("scope", r), r === "all" && (o.searchParams.delete("limit"), o.searchParams.delete("offset"), o.searchParams.delete("page")), da(i) ? o.toString() : `${o.pathname}${o.search}${o.hash}`;
}
function aa(e, t, n) {
	return `${sa(n || oa(e) || "clicky-output")}${ca(t)}`;
}
function oa(e) {
	let t = typeof window > "u" ? "http://localhost" : window.location.origin;
	return new URL(e, t).pathname.split("/").filter(Boolean).at(-1) ?? "";
}
function sa(e) {
	return Et(e.trim().replace(/\.[a-z0-9]+$/i, "").replace(/[^a-z0-9._-]+/gi, "-").replace(/-+/g, "-"), "._-") || "clicky-output";
}
function ca(e) {
	switch (e) {
		case "clicky": return ".clicky.json";
		case "json": return ".json";
		case "ndjson": return ".ndjson";
		case "pdf": return ".pdf";
		case "html": return ".html";
		case "markdown": return ".md";
		case "yaml": return ".yaml";
		case "csv": return ".csv";
		case "pretty": return ".txt";
		case "excel": return ".xlsx";
		case "slack": return ".slack.json";
	}
}
var la = "clicky-download-frame";
function ua(e) {
	if (typeof document > "u") return;
	let t = document.getElementById(la);
	t || (t = document.createElement("iframe"), t.id = la, t.name = la, t.title = "Clicky download target", t.setAttribute("aria-hidden", "true"), t.tabIndex = -1, t.style.display = "none", document.body.appendChild(t)), t.src = e;
}
function da(e) {
	return /^[a-z][a-z\d+\-.]*:/i.test(e) || e.startsWith("//");
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/debugConsoleSignal.js
var fa = /* @__PURE__ */ new Set(), pa = /* @__PURE__ */ new Set();
function ma(e) {
	return pa.add(e), () => {
		pa.delete(e);
	};
}
function ha() {
	return fa.size > 0;
}
function ga(e = {}) {
	for (let t of fa) t(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/useDebugAction.js
function _a() {
	let e = (0, R.useSyncExternalStore)(ma, ha, () => !1);
	return (0, R.useMemo)(() => e ? {
		id: "show-query",
		label: "Debug",
		icon: Fn,
		section: "",
		onSelect: () => ga({ tab: "queries" })
	} : void 0, [e]);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/useClickyTableMenu.js
function va({ url: e, download: t, pagination: n }) {
	let r = _a(), i = Wi({
		formats: (0, R.useMemo)(() => Zi({
			url: e,
			download: t
		}), [t, e]),
		scopes: (0, R.useMemo)(() => Qi(t, n), [t, n]),
		onDownload: (0, R.useCallback)(({ format: n, scope: r }) => ea({
			url: e ?? "",
			format: n,
			scope: r,
			download: t
		}), [t, e])
	});
	return {
		actions: (0, R.useMemo)(() => [i.action, r].filter((e) => e !== void 0), [i.action, r]),
		dialog: i.dialog
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/Clicky.js
var ya = {
	operations: [],
	operationsLoading: !1
}, ba = (0, R.createContext)(ya);
function xa(e) {
	let t = (0, R.useContext)(L.QueryClientContext), [n] = (0, R.useState)(() => new L.QueryClient({ defaultOptions: { queries: {
		staleTime: 3e4,
		retry: 1
	} } })), { actions: r, dialog: i } = va({
		url: e.url,
		download: e.download,
		pagination: e.pagination
	}), a = (0, R.useMemo)(() => [...e.menuActions ?? [], ...r], [e.menuActions, r]), o = /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [i, /* @__PURE__ */ (0, z.jsx)(Sa, {
		...e.commandRuntime ? { commandRuntime: e.commandRuntime } : {},
		...e.onTableRowClick ? { onTableRowClick: e.onTableRowClick } : {},
		...e.getTableRowHref ? { getTableRowHref: e.getTableRowHref } : {},
		...e.isTableRowClickable ? { isTableRowClickable: e.isTableRowClickable } : {},
		...e.search ? { tableSearch: e.search } : {},
		...e.timeRange ? { tableTimeRange: e.timeRange } : {},
		...e.externalFilters ? { tableExternalFilters: e.externalFilters } : {},
		...e.cellFilters ? { tableCellFilters: e.cellFilters } : {},
		...e.onCellFilterChange ? { onTableCellFilterChange: e.onCellFilterChange } : {},
		...e.pagination ? { tablePagination: e.pagination } : {},
		...e.sort === void 0 ? {} : { tableSort: e.sort },
		...e.onSortChange ? { onTableSortChange: e.onSortChange } : {},
		...e.infinite ? { tableInfinite: e.infinite } : {},
		...e.rowSelection ? { tableRowSelection: e.rowSelection } : {},
		...e.hiddenColumns ? { tableHiddenColumns: e.hiddenColumns } : {},
		...e.loading === void 0 ? {} : { tableLoading: e.loading },
		...e.renderRowDetail ? { tableRenderRowDetail: e.renderRowDetail } : {},
		...e.cellRenderers ? { tableCellRenderers: e.cellRenderers } : {},
		...e.renderRowCard ? { tableRenderRowCard: e.renderRowCard } : {},
		...e.detailStyle ? { tableDetailStyle: e.detailStyle } : {},
		...e.detailDialogSize ? { tableDetailDialogSize: e.detailDialogSize } : {},
		...e.detailDialogTitle ? { tableDetailDialogTitle: e.detailDialogTitle } : {},
		...a.length > 0 ? { tableMenuActions: a } : {},
		children: e.url ? /* @__PURE__ */ (0, z.jsx)(Ta, {
			...e,
			url: e.url
		}) : /* @__PURE__ */ (0, z.jsx)(wa, {
			data: e.data,
			...e.className ? { className: e.className } : {}
		})
	})] });
	return !t && (e.url || e.commandRuntime) ? /* @__PURE__ */ (0, z.jsx)(L.QueryClientProvider, {
		client: n,
		children: o
	}) : o;
}
function Sa({ commandRuntime: e, onTableRowClick: t, getTableRowHref: n, isTableRowClickable: r, tableSearch: i, tableTimeRange: a, tableExternalFilters: o, tableCellFilters: s, onTableCellFilterChange: c, tablePagination: l, tableSort: u, onTableSortChange: d, tableInfinite: f, tableRowSelection: p, tableHiddenColumns: m, tableMenuActions: h, tableLoading: g, tableRenderRowDetail: _, tableCellRenderers: v, tableRenderRowCard: y, tableDetailStyle: b, tableDetailDialogSize: x, tableDetailDialogTitle: S, children: C }) {
	if (!e) {
		let e = t || n || r || i || a || o || s || c || l || u !== void 0 || d || f || p || m || h || g || _ || v || y || b || x || S;
		return /* @__PURE__ */ (0, z.jsx)(ba.Provider, {
			value: e ? {
				...ya,
				onTableRowClick: t,
				getTableRowHref: n,
				isTableRowClickable: r,
				tableSearch: i,
				tableTimeRange: a,
				tableExternalFilters: o,
				tableCellFilters: s,
				onTableCellFilterChange: c,
				tablePagination: l,
				tableSort: u,
				onTableSortChange: d,
				tableInfinite: f,
				tableRowSelection: p,
				tableHiddenColumns: m,
				tableMenuActions: h,
				tableLoading: g,
				tableRenderRowDetail: _,
				tableCellRenderers: v,
				tableRenderRowCard: y,
				tableDetailStyle: b,
				tableDetailDialogSize: x,
				tableDetailDialogTitle: S
			} : ya,
			children: C
		});
	}
	return /* @__PURE__ */ (0, z.jsx)(Ca, {
		commandRuntime: e,
		...t ? { onTableRowClick: t } : {},
		...n ? { getTableRowHref: n } : {},
		...r ? { isTableRowClickable: r } : {},
		...i ? { tableSearch: i } : {},
		...a ? { tableTimeRange: a } : {},
		...o ? { tableExternalFilters: o } : {},
		...s ? { tableCellFilters: s } : {},
		...c ? { onTableCellFilterChange: c } : {},
		...l ? { tablePagination: l } : {},
		...u === void 0 ? {} : { tableSort: u },
		...d ? { onTableSortChange: d } : {},
		...f ? { tableInfinite: f } : {},
		...p ? { tableRowSelection: p } : {},
		...m ? { tableHiddenColumns: m } : {},
		...h ? { tableMenuActions: h } : {},
		...g === void 0 ? {} : { tableLoading: g },
		..._ ? { tableRenderRowDetail: _ } : {},
		...v ? { tableCellRenderers: v } : {},
		...y ? { tableRenderRowCard: y } : {},
		...b ? { tableDetailStyle: b } : {},
		...x ? { tableDetailDialogSize: x } : {},
		...S ? { tableDetailDialogTitle: S } : {},
		children: C
	});
}
function Ca({ commandRuntime: e, onTableRowClick: t, getTableRowHref: n, isTableRowClickable: r, tableSearch: i, tableTimeRange: a, tableExternalFilters: o, tableCellFilters: s, onTableCellFilterChange: c, tablePagination: l, tableSort: u, onTableSortChange: d, tableInfinite: f, tableRowSelection: p, tableHiddenColumns: m, tableMenuActions: h, tableLoading: g, tableRenderRowDetail: _, tableCellRenderers: v, tableRenderRowCard: y, tableDetailStyle: b, tableDetailDialogSize: x, tableDetailDialogTitle: S, children: C }) {
	let { operations: w, isLoading: T } = $r(e.client), E = (0, R.useMemo)(() => ({
		commandRuntime: e,
		onTableRowClick: t,
		getTableRowHref: n,
		isTableRowClickable: r,
		tableSearch: i,
		tableTimeRange: a,
		tableExternalFilters: o,
		tableCellFilters: s,
		onTableCellFilterChange: c,
		tablePagination: l,
		tableSort: u,
		onTableSortChange: d,
		tableInfinite: f,
		tableRowSelection: p,
		tableHiddenColumns: m,
		tableMenuActions: h,
		tableLoading: g,
		tableRenderRowDetail: _,
		tableCellRenderers: v,
		tableRenderRowCard: y,
		tableDetailStyle: b,
		tableDetailDialogSize: x,
		tableDetailDialogTitle: S,
		operations: w,
		operationsLoading: T
	}), [
		e,
		n,
		T,
		r,
		t,
		w,
		i,
		a,
		o,
		s,
		c,
		l,
		u,
		d,
		f,
		p,
		m,
		h,
		g,
		_,
		v,
		y,
		b,
		x,
		S
	]);
	return /* @__PURE__ */ (0, z.jsx)(ba.Provider, {
		value: E,
		children: C
	});
}
function wa({ data: e, className: t }) {
	if (e === void 0) return /* @__PURE__ */ (0, z.jsx)(B, {
		className: t,
		title: "No Clicky data",
		message: "Provide either a local data payload or a URL."
	});
	let n = Bi(e);
	return n.ok ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: t,
		children: /* @__PURE__ */ (0, z.jsx)(V, { node: n.document.node })
	}) : /* @__PURE__ */ (0, z.jsx)(Aa, {
		parsed: n,
		className: t
	});
}
function Ta({ data: e, dataFormat: t, url: n, view: r, download: i, className: a }) {
	let o = (0, R.useMemo)(() => Ra({
		data: e,
		url: n,
		view: r
	}), [
		e,
		n,
		r
	]), s = (0, R.useMemo)(() => o.filter(Va), [o]), c = (0, R.useMemo)(() => o.filter(Ha), [o]), l = (0, R.useMemo)(() => Ji({
		url: n,
		download: i
	}), [i, n]), [u, d] = (0, R.useState)(() => o[0] ?? "clicky");
	(0, R.useEffect)(() => {
		o.includes(u) || d(o[0] ?? "clicky");
	}, [u, o]);
	let f = ra(n, u), p = e === void 0 ? void 0 : t, m = (0, L.useQuery)({
		queryKey: [
			"clicky",
			u,
			f
		],
		enabled: Ba(u) && u !== p,
		queryFn: async () => ka(f, u)
	}), h = u !== p && m.data?.kind === "text" ? m.data.text : void 0, g = u === "clicky" && h !== void 0 ? h : e, _ = (0, R.useMemo)(() => Wa(e), [e]), v = u === "json" && h !== void 0 ? Wa(h) : _, y = Ha(u) ? u : null, b = Ga(g), x = l.length > 0 && !b, S = `Fetching ${f}`, C = (0, R.useContext)(ba), w = b && u === "clicky", T = (0, R.useMemo)(() => {
		if (!w || o.length <= 1) return [];
		let e = na(u);
		return [{
			id: "view",
			label: `View: ${za(u)}`,
			icon: e.icon,
			...e.iconClassName ? { iconClassName: e.iconClassName } : {},
			section: "",
			children: o.map((e) => {
				let t = na(e);
				return {
					id: `view-${e}`,
					label: za(e),
					description: t.description,
					icon: t.icon,
					...t.iconClassName ? { iconClassName: t.iconClassName } : {},
					disabled: e === u,
					onSelect: () => d(e)
				};
			}),
			onSelect: () => void 0
		}];
	}, [
		w,
		o,
		u
	]), E = (0, R.useMemo)(() => [...T, ...C.tableMenuActions ?? []], [T, C.tableMenuActions]);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("space-y-density-3", a),
		children: [!w && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex flex-wrap items-center gap-2 rounded-md border border-border bg-muted/20 px-density-3 py-density-2",
			children: [
				s.length > 1 && /* @__PURE__ */ (0, z.jsx)("div", {
					role: "radiogroup",
					"aria-label": "Clicky view mode",
					className: "flex flex-wrap gap-1",
					children: s.map((e) => /* @__PURE__ */ (0, z.jsx)("button", {
						type: "button",
						role: "radio",
						"aria-checked": u === e,
						onClick: () => d(e),
						className: M("rounded-md border px-2.5 py-1 text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2", u === e ? "border-foreground/20 bg-accent text-foreground" : "border-transparent text-muted-foreground hover:border-foreground/20 hover:text-foreground"),
						children: za(e)
					}, e))
				}),
				c.length > 0 && /* @__PURE__ */ (0, z.jsx)(Ea, {
					activeFormat: y,
					formats: c,
					onSelect: d
				}),
				/* @__PURE__ */ (0, z.jsxs)("div", {
					className: "ml-auto flex items-center gap-2",
					children: [Ba(u) && m.isFetching && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "text-xs text-muted-foreground",
						children: "Refreshing…"
					}), x && /* @__PURE__ */ (0, z.jsx)(Da, {
						url: n,
						...i ? { download: i } : {}
					})]
				})
			]
		}), u === "pdf" ? /* @__PURE__ */ (0, z.jsx)(ja, { src: f }) : u === "html" ? /* @__PURE__ */ (0, z.jsx)(Ma, { src: f }) : u === "excel" ? /* @__PURE__ */ (0, z.jsx)(Na, {
			title: "Excel preview",
			message: "Excel output is available for download, but not inline preview.",
			href: f
		}) : u === "clicky" ? m.isPending && g === void 0 ? /* @__PURE__ */ (0, z.jsx)(B, {
			title: "Loading Clicky",
			message: S
		}) : m.isError && g === void 0 ? ci(m.error, `Failed to load ${f}`) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [m.isError && e !== void 0 && ci(m.error, `Refresh failed: ${f}`), /* @__PURE__ */ (0, z.jsx)(ba.Provider, {
			value: {
				...C,
				tableMenuActions: E
			},
			children: /* @__PURE__ */ (0, z.jsx)(wa, {
				data: g,
				className: "flex min-h-0 flex-1 flex-col"
			})
		})] }) : u === "json" ? m.isPending && v === void 0 ? /* @__PURE__ */ (0, z.jsx)(B, {
			title: "Loading JSON",
			message: S
		}) : m.isError && v === void 0 ? ci(m.error, `Failed to load ${f}`) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [m.isError && _ !== void 0 && ci(m.error, `Refresh failed: ${f}`), /* @__PURE__ */ (0, z.jsx)(Ia, { value: v })] }) : m.isPending ? /* @__PURE__ */ (0, z.jsx)(B, {
			title: `Loading ${za(u)}`,
			message: S
		}) : m.isError ? ci(m.error, `Failed to load ${za(u)} from ${f}`) : /* @__PURE__ */ (0, z.jsx)(Pa, {
			format: u,
			response: m.data
		})]
	});
}
function Ea({ activeFormat: e, formats: t, onSelect: n }) {
	let r = (0, R.useRef)(null), i = (0, R.useRef)(null), [a, o] = (0, R.useState)(!1);
	return Oa(a, r, i, () => o(!1)), /* @__PURE__ */ (0, z.jsxs)("div", {
		ref: r,
		className: "relative",
		children: [/* @__PURE__ */ (0, z.jsx)("button", {
			ref: i,
			type: "button",
			"aria-label": "Open additional view menu",
			"aria-haspopup": "menu",
			"aria-expanded": a,
			"aria-pressed": e != null,
			className: M("inline-flex h-[34px] w-[34px] items-center justify-center rounded-md border border-input bg-background text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2", e && "border-foreground/20 bg-accent text-foreground"),
			onClick: () => o((e) => !e),
			children: /* @__PURE__ */ (0, z.jsx)(D, {
				icon: x,
				className: "text-sm"
			})
		}), a && /* @__PURE__ */ (0, z.jsx)("div", {
			role: "menu",
			className: "absolute left-0 top-[calc(100%+0.375rem)] z-50 min-w-[18rem] rounded-md border border-border bg-popover p-1.5 text-popover-foreground shadow-lg shadow-black/5",
			children: t.map((t) => {
				let r = t === e, i = na(t);
				return /* @__PURE__ */ (0, z.jsxs)("button", {
					type: "button",
					role: "menuitemradio",
					"aria-checked": r,
					className: M("flex w-full items-start gap-3 rounded-md px-3 py-2 text-left text-sm transition-colors hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:outline-none", r && "bg-accent/70"),
					onClick: () => {
						n(t), o(!1);
					},
					children: [/* @__PURE__ */ (0, z.jsx)(D, {
						icon: i.icon,
						className: M("mt-0.5 shrink-0 text-base", i.iconClassName ?? "text-muted-foreground", r && !i.iconClassName && "text-foreground")
					}), /* @__PURE__ */ (0, z.jsxs)("span", {
						className: "min-w-0 flex-1",
						children: [/* @__PURE__ */ (0, z.jsxs)("span", {
							className: "flex items-center justify-between gap-3",
							children: [/* @__PURE__ */ (0, z.jsx)("span", {
								className: "font-medium",
								children: i.label
							}), r && /* @__PURE__ */ (0, z.jsx)(D, {
								icon: dt,
								className: "text-xs text-muted-foreground"
							})]
						}), /* @__PURE__ */ (0, z.jsx)("span", {
							className: "mt-0.5 block text-xs text-muted-foreground",
							children: i.description
						})]
					})]
				}, t);
			})
		})]
	});
}
function Da({ url: e, download: t }) {
	let [n, r] = (0, R.useState)(!1), i = (0, R.useMemo)(() => Zi({
		url: e,
		download: t
	}), [t, e]), a = (0, R.useMemo)(() => Qi(t), [t]);
	return i.length === 0 ? null : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)("button", {
		type: "button",
		"aria-label": t?.label ? `Export ${t.label}` : "Export",
		className: "inline-flex items-center gap-2 rounded-md border border-input bg-background px-3 py-1.5 text-xs font-medium transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2",
		onClick: () => r(!0),
		children: [/* @__PURE__ */ (0, z.jsx)(D, {
			icon: $n,
			className: "text-sm"
		}), /* @__PURE__ */ (0, z.jsx)("span", { children: "Export" })]
	}), /* @__PURE__ */ (0, z.jsx)(Ui, {
		open: n,
		onClose: () => r(!1),
		formats: i,
		scopes: a,
		onDownload: ({ format: n, scope: r }) => ea({
			url: e,
			format: n,
			scope: r,
			...t ? { download: t } : {}
		})
	})] });
}
function Oa(e, t, n, r) {
	lt(e, () => {
		r(), n.current?.focus();
	}), (0, R.useEffect)(() => {
		if (!e) return;
		let n = (e) => {
			t.current?.contains(e.target) || r();
		};
		return document.addEventListener("mousedown", n), () => {
			document.removeEventListener("mousedown", n);
		};
	}, [
		r,
		e,
		t,
		n
	]);
}
function ka(e, t) {
	return fetch(e, { headers: { Accept: na(t).accept } }).then(async (n) => {
		if (!n.ok) throw Ot(n, "GET", e, await Ct(n, "json"));
		let r = n.headers.get("Content-Type") ?? "";
		return t === "excel" ? {
			kind: "blob",
			blob: await n.blob(),
			contentType: r
		} : {
			kind: "text",
			text: await n.text(),
			contentType: r
		};
	});
}
function Aa({ parsed: e, className: t }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("rounded-md border border-destructive/30 bg-destructive/5 p-density-3", t),
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "text-sm font-medium text-destructive",
			children: "Invalid Clicky payload"
		}), /* @__PURE__ */ (0, z.jsxs)("pre", {
			className: "mt-2 whitespace-pre-wrap break-all text-xs text-muted-foreground",
			children: [e.message, e.raw ? `\n\n${e.raw}` : ""]
		})]
	});
}
function B({ title: e, message: t, tone: n = "default", className: r }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("rounded-md border p-density-3", n === "destructive" && "border-destructive/30 bg-destructive/5", n === "warning" && "border-yellow-500/30 bg-yellow-500/5", n === "default" && "border-border bg-muted/30", r),
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: M("text-sm font-medium", n === "destructive" && "text-destructive", n === "warning" && "text-yellow-700 dark:text-yellow-400"),
			children: e
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mt-1 text-xs text-muted-foreground",
			children: t
		})]
	});
}
function ja({ src: e }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "overflow-hidden rounded-md border border-border bg-background",
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center justify-between border-b border-border px-3 py-2 text-xs text-muted-foreground",
			children: [/* @__PURE__ */ (0, z.jsx)("span", { children: "PDF preview" }), /* @__PURE__ */ (0, z.jsx)("a", {
				href: e,
				target: "_blank",
				rel: "noreferrer",
				className: "text-primary hover:underline",
				children: "Open in new tab"
			})]
		}), /* @__PURE__ */ (0, z.jsx)("iframe", {
			title: "Clicky PDF preview",
			src: e,
			className: "h-[720px] w-full bg-background"
		})]
	});
}
function Ma({ src: e }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "overflow-hidden rounded-md border border-border bg-background",
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center justify-between border-b border-border px-3 py-2 text-xs text-muted-foreground",
			children: [/* @__PURE__ */ (0, z.jsx)("span", { children: "HTML preview" }), /* @__PURE__ */ (0, z.jsx)("a", {
				href: e,
				target: "_blank",
				rel: "noreferrer",
				className: "text-primary hover:underline",
				children: "Open in new tab"
			})]
		}), /* @__PURE__ */ (0, z.jsx)("iframe", {
			title: "Clicky HTML preview",
			src: e,
			className: "h-[720px] w-full bg-background",
			sandbox: "allow-same-origin"
		})]
	});
}
function Na({ title: e, message: t, href: n }) {
	return /* @__PURE__ */ (0, z.jsx)(B, {
		title: e,
		message: /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)("span", { children: [t, " "] }), /* @__PURE__ */ (0, z.jsx)("a", {
			href: n,
			target: "_blank",
			rel: "noreferrer",
			className: "text-primary hover:underline",
			children: "Open format"
		})] })
	});
}
function Pa({ format: e, response: t }) {
	let n = na(e);
	if (e === "slack") {
		let e = t?.kind === "text" ? Wa(t.text) : void 0;
		return /* @__PURE__ */ (0, z.jsx)(Ia, {
			value: e,
			emptyLabel: n.label
		});
	}
	return /* @__PURE__ */ (0, z.jsx)(Fa, {
		title: `${n.label} output`,
		content: t?.kind === "text" ? t.text : ""
	});
}
function Fa({ title: e, content: t }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "overflow-hidden rounded-md border border-border bg-background",
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "border-b border-border px-3 py-2 text-xs text-muted-foreground",
			children: e
		}), /* @__PURE__ */ (0, z.jsx)("pre", {
			"aria-label": "Clicky text preview",
			className: "overflow-auto whitespace-pre-wrap break-words px-3 py-3 font-mono text-xs text-foreground",
			children: t || "No content"
		})]
	});
}
function Ia({ value: e, emptyLabel: t = "JSON" }) {
	let n = (0, R.useMemo)(() => qa(e), [e]);
	return e === void 0 ? /* @__PURE__ */ (0, z.jsx)(B, {
		title: `No ${t} payload`,
		message: "The response did not include a JSON body to inspect."
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		"aria-label": "JSON tree",
		className: "overflow-hidden rounded-md border border-border bg-background",
		children: /* @__PURE__ */ (0, z.jsx)(Ge, {
			roots: n,
			className: "min-h-[12rem]",
			showControls: n.some((e) => (e.children?.length ?? 0) > 0),
			getKey: (e) => e.id,
			getChildren: (e) => e.children,
			renderRow: ({ node: e }) => /* @__PURE__ */ (0, z.jsx)(La, { node: e }),
			rowClass: () => "hover:bg-accent",
			empty: /* @__PURE__ */ (0, z.jsx)("div", {
				className: "px-3 py-4 text-sm text-muted-foreground",
				children: "No JSON fields."
			}),
			toolbarClassName: "pl-3"
		})
	});
}
function La({ node: e }) {
	let t = typeof e.value == "string" ? "text-emerald-700 dark:text-emerald-400" : typeof e.value == "number" ? "text-sky-700 dark:text-sky-400" : typeof e.value == "boolean" || e.value === null ? "text-violet-700 dark:text-violet-400" : "text-muted-foreground";
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-w-0 items-start gap-2 font-mono text-xs",
		children: [
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "shrink-0 text-foreground",
				children: e.key
			}),
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "shrink-0 text-muted-foreground",
				children: ":"
			}),
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: M("min-w-0 break-words", t),
				children: e.preview
			})
		]
	});
}
function Ra({ data: e, url: t, view: n }) {
	let r = Ua(n, "clicky", e, t), i = Ua(n, "json", e, t), a = [];
	r && (t || e !== void 0) && a.push("clicky"), i && (t || e !== void 0) && a.push("json");
	for (let r of Ki) Ua(n, r, e, t) && t && a.push(r);
	return a.length === 0 && (t || e !== void 0) && a.push("clicky"), a;
}
function za(e) {
	return na(e).label;
}
function Ba(e) {
	return e !== "pdf" && e !== "html" && e !== "excel";
}
function Va(e) {
	return Gi.includes(e);
}
function Ha(e) {
	return Ki.includes(e);
}
function Ua(e, t, n, r) {
	let i = t === "clicky" || t === "json" ? r != null || n !== void 0 : !!r;
	return e === void 0 ? i : Array.isArray(e) ? e.length === 0 ? !1 : t === "clicky" ? e.includes("clicky") || e.includes("json") : e.includes(t) : t in e ? !!e[t] : t === "clicky" && e.json === !0 || i;
}
function Wa(e) {
	if (e === void 0) return;
	if (typeof e != "string") return e;
	let t = e.trim();
	if (!t) return "";
	try {
		return JSON.parse(t);
	} catch {
		return e;
	}
}
function Ga(e) {
	if (e === void 0) return !1;
	let t = Bi(e);
	return t.ok ? Ka(t.document.node) : !1;
}
function Ka(e) {
	return e ? !!(e.kind === "table" || e.children?.some(Ka) || e.items?.some(Ka) || e.fields?.some((e) => Ka(e.value)) || e.label && Ka(e.label) || e.content && Ka(e.content) || e.tooltip && Ka(e.tooltip) || e.columns?.some((e) => e.header && Ka(e.header)) || e.rows?.some((e) => Object.values(e.cells).some((e) => Ka(e))) || e.rows?.some((e) => e.detail && Ka(e.detail))) : !1;
}
function qa(e) {
	return Array.isArray(e) ? e.map((e, t) => Ja(String(t), e, `$[${t}]`)) : Za(e) ? Object.entries(e).map(([e, t]) => Ja(e, t, `$.${e}`)) : e === void 0 ? [] : [Ja("$", e, "$")];
}
function Ja(e, t, n) {
	let r = Ya(t, n);
	return {
		id: n,
		key: e,
		value: t,
		preview: Xa(t),
		...r ? { children: r } : {}
	};
}
function Ya(e, t) {
	if (Array.isArray(e)) return e.map((e, n) => Ja(String(n), e, `${t}[${n}]`));
	if (Za(e)) return Object.entries(e).map(([e, n]) => Ja(e, n, `${t}.${e}`));
}
function Xa(e) {
	if (Array.isArray(e)) return `[${e.length} item${e.length === 1 ? "" : "s"}]`;
	if (Za(e)) {
		let t = Object.keys(e).length;
		return `{${t} key${t === 1 ? "" : "s"}}`;
	}
	return typeof e == "string" ? JSON.stringify(e) : e === void 0 ? "undefined" : String(e);
}
function Za(e) {
	return typeof e == "object" && !!e && !Array.isArray(e);
}
var Qa = { "text-muted": "text-muted-foreground" };
function $a(e) {
	return e.split(/\s+/).map((e) => Qa[e] ?? e).join(" ");
}
function eo(e) {
	let t = e.style?.className;
	if (!t) return e;
	let n = $a(t);
	return n === t ? e : {
		...e,
		style: {
			...e.style,
			className: n
		}
	};
}
function V({ node: e }) {
	if (!e) return null;
	let t = eo(e);
	switch (t.kind) {
		case "text": return /* @__PURE__ */ (0, z.jsx)(no, { node: t });
		case "link": return /* @__PURE__ */ (0, z.jsx)(io, { node: t });
		case "link-command": return /* @__PURE__ */ (0, z.jsx)(ao, { node: t });
		case "icon": return /* @__PURE__ */ (0, z.jsx)(uo, { node: t });
		case "list": return /* @__PURE__ */ (0, z.jsx)(Do, { node: t });
		case "map": return /* @__PURE__ */ (0, z.jsx)(Oo, { node: t });
		case "table": return /* @__PURE__ */ (0, z.jsx)(Ao, { node: t });
		case "tree": return /* @__PURE__ */ (0, z.jsx)(os, { node: t });
		case "object-graph": return /* @__PURE__ */ (0, z.jsx)(S, { roots: t.objects ?? [] });
		case "execution-tree": return /* @__PURE__ */ (0, z.jsx)(bi, { roots: t.executionRoots ?? [] });
		case "code": return /* @__PURE__ */ (0, z.jsx)(Ie, {
			language: t.language,
			source: t.source ?? t.plain ?? "",
			highlightedHtml: t.highlightedHtml
		});
		case "heading": return /* @__PURE__ */ (0, z.jsx)(fo, { node: t });
		case "blockquote": return /* @__PURE__ */ (0, z.jsx)(ho, { node: t });
		case "admonition": return /* @__PURE__ */ (0, z.jsx)(go, { node: t });
		case "footnote-ref": return /* @__PURE__ */ (0, z.jsx)(bo, { node: t });
		case "footnote": return /* @__PURE__ */ (0, z.jsx)(xo, { node: t });
		case "footnotes": return /* @__PURE__ */ (0, z.jsx)(So, { node: t });
		case "collapsed": return /* @__PURE__ */ (0, z.jsx)(us, { node: t });
		case "stacktrace": return /* @__PURE__ */ (0, z.jsx)(ls, { node: t });
		case "button": return /* @__PURE__ */ (0, z.jsx)(ds, { node: t });
		case "button-group": return /* @__PURE__ */ (0, z.jsx)(fs, { node: t });
		case "html": return /* @__PURE__ */ (0, z.jsx)(ps, { node: t });
		case "comment": return /* @__PURE__ */ (0, z.jsx)(to, { node: t });
		case "badge": return /* @__PURE__ */ (0, z.jsx)(cs, { node: t });
		default: return /* @__PURE__ */ (0, z.jsx)("pre", {
			className: "rounded-md border border-border bg-muted p-density-3 text-xs",
			children: JSON.stringify(t, null, 2)
		});
	}
}
function to({ node: e }) {
	let t = e.text ?? e.plain, n = /* @__PURE__ */ (0, z.jsx)(ro, { node: e }), r = e.style?.maxWidth && e.style.maxWidth > 0 ? Math.min(e.style.maxWidth, 50) : 50, i = e.style?.maxLines && e.style.maxLines > 0 ? Math.min(e.style.maxLines, 3) : 3, a = ms({
		...e.style,
		maxWidth: r,
		maxLines: i
	}, t);
	return !t && !e.children?.length ? null : /* @__PURE__ */ (0, z.jsx)("div", {
		className: M("mt-1 text-xs leading-snug text-muted-foreground", e.style?.className),
		style: a,
		title: e.tooltip?.plain ?? t,
		children: n
	});
}
function no({ node: e }) {
	let t = ms(e.style, e.text ?? e.plain), n = /* @__PURE__ */ (0, z.jsx)(ro, { node: e });
	return !e.style && !e.tooltip ? /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: n }) : /* @__PURE__ */ (0, z.jsx)("span", {
		style: t,
		title: e.tooltip?.plain,
		className: M(e.style?.className, (e.text ?? "").includes("\n") && "whitespace-pre-wrap"),
		children: n
	});
}
function ro({ node: e }) {
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [e.text, e.children?.map((e, t) => /* @__PURE__ */ (0, z.jsx)(R.Fragment, { children: /* @__PURE__ */ (0, z.jsx)(V, { node: e }) }, t))] });
}
function io({ node: e }) {
	let t = /* @__PURE__ */ (0, z.jsx)(ro, { node: e }), n = ms(e.style, e.text ?? e.plain), r = Ts(e.target), i = r === "_blank" ? "noopener noreferrer" : void 0;
	return e.href ? /* @__PURE__ */ (0, z.jsx)("a", {
		href: e.href,
		target: r,
		rel: i,
		title: e.tooltip?.plain,
		style: n,
		className: M(e.style?.className, "inline cursor-pointer"),
		children: t
	}) : /* @__PURE__ */ (0, z.jsx)("span", {
		style: n,
		children: t
	});
}
function ao({ node: e }) {
	let t = (0, R.useContext)(ba), n = (0, R.useMemo)(() => gs(e), [e]), r = (0, R.useMemo)(() => _s(n, t.commandRuntime, t.operations), [
		n,
		t.commandRuntime,
		t.operations
	]), i = n.target ?? "Dialog", a = t.commandRuntime != null, [o, s] = (0, R.useState)(!1), [c, l] = (0, R.useState)(!1);
	if (!a) return /* @__PURE__ */ (0, z.jsx)("span", {
		title: e.tooltip?.plain,
		className: M(e.style?.className),
		children: /* @__PURE__ */ (0, z.jsx)(ro, { node: e })
	});
	if (i === "_self" || i === "_window" || i === "_tab") {
		let n = t.commandRuntime?.hrefForCommand?.(r) ?? Cs(r);
		return n ? /* @__PURE__ */ (0, z.jsx)("a", {
			href: n,
			target: Ts(i),
			rel: i === "_self" ? void 0 : "noopener noreferrer",
			title: e.tooltip?.plain,
			style: ms(e.style, e.text ?? e.plain),
			className: M(e.style?.className, "inline cursor-pointer"),
			children: /* @__PURE__ */ (0, z.jsx)(ro, { node: e })
		}) : /* @__PURE__ */ (0, z.jsx)("span", {
			title: e.tooltip?.plain,
			className: M(e.style?.className),
			children: /* @__PURE__ */ (0, z.jsx)(ro, { node: e })
		});
	}
	return i === "_clicky" ? /* @__PURE__ */ (0, z.jsx)(oo, {
		node: e,
		onClick: () => t.commandRuntime?.onNavigate?.(r)
	}) : i === "Hover" ? /* @__PURE__ */ (0, z.jsx)(Ne, {
		delay: 75,
		cardClassName: "w-[28rem] max-w-[calc(100vw-2rem)] whitespace-normal p-0",
		trigger: /* @__PURE__ */ (0, z.jsx)(oo, { node: e }),
		children: /* @__PURE__ */ (0, z.jsx)("div", {
			className: "max-h-[26rem] overflow-auto p-density-3",
			children: /* @__PURE__ */ (0, z.jsx)(co, { resolved: r })
		})
	}) : i === "Expand" ? /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline",
		children: [/* @__PURE__ */ (0, z.jsx)(oo, {
			node: e,
			ariaExpanded: c,
			onClick: () => l((e) => !e)
		}), c && /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mt-2 rounded-md border border-border bg-background p-density-3",
			children: /* @__PURE__ */ (0, z.jsx)(co, { resolved: r })
		})]
	}) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)(oo, {
		node: e,
		ariaExpanded: o,
		onClick: () => s(!0)
	}), /* @__PURE__ */ (0, z.jsx)(so, {
		open: o,
		onClose: () => s(!1),
		resolved: r
	})] });
}
function oo({ node: e, onClick: t, ariaExpanded: n }) {
	let r = ms(e.style, e.text ?? e.plain);
	return /* @__PURE__ */ (0, z.jsx)("button", {
		type: "button",
		title: e.tooltip?.plain,
		"aria-expanded": n,
		onClick: (e) => {
			e.preventDefault(), t?.();
		},
		style: r,
		className: M("inline cursor-pointer appearance-none border-0 bg-transparent p-0 text-left align-baseline text-inherit", e.style?.className),
		children: /* @__PURE__ */ (0, z.jsx)(ro, { node: e })
	});
}
function so({ open: e, onClose: t, resolved: n }) {
	let r = (0, R.useContext)(ba), i = n.operation, a = i?.operation.parameters ?? [], o = (0, R.useMemo)(() => bs(a, n.request), [a, n.request]), [s, c] = (0, R.useState)(null), [l, u] = (0, R.useState)(""), [d, f] = (0, R.useState)(!1), [p, m] = (0, R.useState)(!1), h = e && n.request.autoRun === !0 && i != null && xs(a, o).length === 0;
	(0, R.useEffect)(() => {
		e || (m(!1), c(null), u(""));
	}, [e, n.request.command]);
	async function g(e) {
		if (r.commandRuntime && i) {
			f(!0), u("");
			try {
				let t = await Ss(r.commandRuntime.client, i, e);
				c(t);
			} catch (e) {
				c(null), u(e instanceof Error ? e.message : String(e ?? "Unknown error"));
			} finally {
				f(!1);
			}
		}
	}
	return (0, R.useEffect)(() => {
		h && !p && (m(!0), g(o));
	}, [
		p,
		o,
		h
	]), /* @__PURE__ */ (0, z.jsx)(ot, {
		open: e,
		onClose: t,
		title: i?.operation.summary || n.request.command,
		size: "xl",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "space-y-4",
			children: [
				i ? /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "flex flex-wrap items-center gap-3 text-xs text-muted-foreground",
					children: [/* @__PURE__ */ (0, z.jsx)("span", {
						className: "rounded-md border border-border bg-muted px-2 py-1 font-medium uppercase",
						children: i.method
					}), /* @__PURE__ */ (0, z.jsx)("code", { children: i.path })]
				}) : r.operationsLoading ? /* @__PURE__ */ (0, z.jsx)(B, {
					title: "Loading commands",
					message: "Resolving the command definition."
				}) : /* @__PURE__ */ (0, z.jsx)(B, {
					title: "Unknown command",
					message: `No operation matched "${n.request.command}".`,
					tone: "destructive"
				}),
				i && /* @__PURE__ */ (0, z.jsx)("div", {
					className: "rounded-md border border-border bg-muted/20 p-density-3",
					children: /* @__PURE__ */ (0, z.jsx)(si, {
						client: r.commandRuntime.client,
						path: i.path,
						method: i.method,
						parameters: a,
						initialValues: o,
						isSubmitting: d,
						submitLabel: "Run command",
						submittingLabel: "Running…",
						onSubmit: g
					})
				}),
				l ? /* @__PURE__ */ (0, z.jsx)(B, {
					title: "Command failed",
					message: l,
					tone: "destructive"
				}) : /* @__PURE__ */ (0, z.jsx)(lo, {
					response: s,
					pending: d,
					emptyMessage: "Run the command to load a Clicky response."
				})
			]
		})
	});
}
function co({ resolved: e }) {
	let t = (0, R.useContext)(ba), n = e.operation, r = n?.operation.parameters ?? [], i = (0, R.useMemo)(() => bs(r, e.request), [r, e.request]), a = (0, R.useMemo)(() => xs(r, i), [i, r]), o = (0, L.useQuery)({
		queryKey: [
			"clicky-command",
			e.request.command,
			n?.method,
			n?.path,
			i
		],
		enabled: t.commandRuntime != null && n != null && a.length === 0,
		retry: 0,
		queryFn: async () => Ss(t.commandRuntime.client, n, i)
	});
	return t.commandRuntime ? n ? a.length > 0 ? /* @__PURE__ */ (0, z.jsx)(B, {
		title: "Missing required parameters",
		message: `This link is missing: ${a.map((e) => hs(e.name)).join(", ")}.`,
		tone: "warning"
	}) : o.isPending ? /* @__PURE__ */ (0, z.jsx)(B, {
		title: "Running command",
		message: "Loading Clicky response…"
	}) : o.isError ? /* @__PURE__ */ (0, z.jsx)(B, {
		title: "Command failed",
		message: o.error instanceof Error ? o.error.message : "Request failed",
		tone: "destructive"
	}) : /* @__PURE__ */ (0, z.jsx)(lo, {
		response: o.data,
		emptyMessage: "No response body returned."
	}) : t.operationsLoading ? /* @__PURE__ */ (0, z.jsx)(B, {
		title: "Loading commands",
		message: "Resolving the command definition."
	}) : /* @__PURE__ */ (0, z.jsx)(B, {
		title: "Unknown command",
		message: `No operation matched "${e.request.command}".`,
		tone: "destructive"
	}) : /* @__PURE__ */ (0, z.jsx)(B, {
		title: "Command runtime unavailable",
		message: "This Clicky view was rendered without a command runtime.",
		tone: "warning"
	});
}
function lo({ response: e, pending: t = !1, emptyMessage: n }) {
	if (t) return /* @__PURE__ */ (0, z.jsx)(B, {
		title: "Running command",
		message: "Loading Clicky response…"
	});
	if (!e) return /* @__PURE__ */ (0, z.jsx)(B, {
		title: "No response",
		message: n
	});
	let r = Es(e) ? e.parsed ?? vi(e) : e, i = Es(e) ? e.stdout || e.output || e.message || "" : typeof e == "string" ? e : JSON.stringify(e, null, 2), a = typeof r == "string" || typeof r == "object" && r ? r : i, o = a === "" ? null : Bi(a);
	return o?.ok ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "rounded-md border border-border bg-background p-density-3",
		children: /* @__PURE__ */ (0, z.jsx)(V, { node: o.document.node })
	}) : typeof r == "object" && r ? /* @__PURE__ */ (0, z.jsx)(Ia, { value: r }) : /* @__PURE__ */ (0, z.jsx)(Fa, {
		title: "Response body",
		content: i
	});
}
function uo({ node: e }) {
	let t = ms(e.style, e.plain ?? e.unicode), n = e.style?.className, r = e.iconify ? Ti[e.iconify] : void 0;
	return /* @__PURE__ */ (0, z.jsx)("span", {
		style: t,
		title: e.tooltip?.plain,
		className: "inline-flex items-center",
		"data-clicky-icon": e.iconify ?? "",
		children: r ? /* @__PURE__ */ (0, z.jsx)(D, {
			icon: r,
			...n ? { className: n } : {}
		}) : e.iconify && T() ? /* @__PURE__ */ (0, z.jsx)(D, {
			name: e.iconify,
			...n ? { className: n } : {}
		}) : /* @__PURE__ */ (0, z.jsx)("span", {
			className: n,
			children: e.unicode ?? e.plain
		})
	});
}
function fo({ node: e }) {
	let t = po(e.level), n = e.content ?? Eo(e), r = ms(e.style, H(n)), i = M(mo(t), "text-foreground", e.style?.className);
	switch (t) {
		case 1: return /* @__PURE__ */ (0, z.jsx)("h1", {
			className: i,
			style: r,
			children: n && /* @__PURE__ */ (0, z.jsx)(V, { node: n })
		});
		case 2: return /* @__PURE__ */ (0, z.jsx)("h2", {
			className: i,
			style: r,
			children: n && /* @__PURE__ */ (0, z.jsx)(V, { node: n })
		});
		case 3: return /* @__PURE__ */ (0, z.jsx)("h3", {
			className: i,
			style: r,
			children: n && /* @__PURE__ */ (0, z.jsx)(V, { node: n })
		});
		case 4: return /* @__PURE__ */ (0, z.jsx)("h4", {
			className: i,
			style: r,
			children: n && /* @__PURE__ */ (0, z.jsx)(V, { node: n })
		});
		case 5: return /* @__PURE__ */ (0, z.jsx)("h5", {
			className: i,
			style: r,
			children: n && /* @__PURE__ */ (0, z.jsx)(V, { node: n })
		});
		default: return /* @__PURE__ */ (0, z.jsx)("h6", {
			className: i,
			style: r,
			children: n && /* @__PURE__ */ (0, z.jsx)(V, { node: n })
		});
	}
}
function po(e) {
	return Number.isFinite(e) ? Math.min(6, Math.max(1, Math.trunc(e ?? 1))) : 1;
}
function mo(e) {
	switch (e) {
		case 1: return "text-2xl font-semibold leading-tight";
		case 2: return "text-xl font-semibold leading-tight";
		case 3: return "text-lg font-semibold leading-snug";
		case 4: return "text-base font-semibold leading-snug";
		case 5: return "text-sm font-semibold leading-snug";
		default: return "text-xs font-semibold uppercase leading-snug text-muted-foreground";
	}
}
function ho({ node: e }) {
	let t = e.content ?? Eo(e);
	return t ? /* @__PURE__ */ (0, z.jsx)("blockquote", {
		className: "border-l-4 border-border pl-density-3 text-sm leading-relaxed text-muted-foreground",
		children: /* @__PURE__ */ (0, z.jsx)(V, { node: t })
	}) : null;
}
function go({ node: e }) {
	let t = _o(e.severity), n = e.label ?? {
		kind: "text",
		text: hs(t),
		plain: hs(t)
	}, r = yo(t);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		role: t === "danger" || t === "warning" ? "alert" : "note",
		"data-severity": t,
		className: M("rounded-md border px-density-3 py-density-2", r.container),
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: M("text-sm font-semibold", r.title),
			children: /* @__PURE__ */ (0, z.jsx)(V, { node: n })
		}), e.content && /* @__PURE__ */ (0, z.jsx)("div", {
			className: M("mt-1 text-sm leading-relaxed", r.body),
			children: /* @__PURE__ */ (0, z.jsx)(V, { node: e.content })
		})]
	});
}
function _o(e) {
	let t = (e ?? "note").trim().toLowerCase();
	return t === "info" || t === "tip" || t === "warning" || t === "danger" || t === "note" ? t : "note";
}
var vo = {
	info: "note",
	tip: "tip",
	warning: "warning",
	danger: "caution",
	note: "default"
};
function yo(e) {
	let t = Nt(vo[e] ?? "default");
	return {
		container: t.subtle,
		title: t.title,
		body: t.content
	};
}
function bo({ node: e }) {
	let t = wo(e.id);
	return t ? /* @__PURE__ */ (0, z.jsx)("sup", {
		id: To("fnref", t),
		className: "align-super text-[0.75em]",
		children: /* @__PURE__ */ (0, z.jsx)("a", {
			href: `#${To("fn", t)}`,
			"aria-label": `Footnote ${t}`,
			className: "text-primary hover:underline",
			children: `[^${t}]`
		})
	}) : null;
}
function xo({ node: e }) {
	let t = wo(e.id);
	return t ? /* @__PURE__ */ (0, z.jsxs)("div", {
		id: To("fn", t),
		className: "text-sm text-muted-foreground",
		children: [
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "mr-2 font-mono text-xs text-foreground",
				children: `[^${t}]`
			}),
			e.content && /* @__PURE__ */ (0, z.jsx)(V, { node: e.content }),
			/* @__PURE__ */ (0, z.jsx)(Co, { id: t })
		]
	}) : null;
}
function So({ node: e }) {
	let t = (e.items ?? []).filter((e) => wo(e.id));
	return t.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)("section", {
		"aria-label": "Footnotes",
		className: "border-t border-border pt-density-2 text-xs text-muted-foreground",
		children: /* @__PURE__ */ (0, z.jsx)("ol", {
			className: "ml-5 list-decimal space-y-1",
			children: t.map((e, t) => /* @__PURE__ */ (0, z.jsxs)("li", {
				id: To("fn", e.id ?? ""),
				children: [e.content && /* @__PURE__ */ (0, z.jsx)(V, { node: e.content }), /* @__PURE__ */ (0, z.jsx)(Co, { id: e.id ?? "" })]
			}, `${e.id}-${t}`))
		})
	});
}
function Co({ id: e }) {
	return /* @__PURE__ */ (0, z.jsx)("a", {
		href: `#${To("fnref", e)}`,
		"aria-label": `Back to footnote reference ${e}`,
		className: "ml-2 text-primary hover:underline",
		children: "back"
	});
}
function wo(e) {
	return (e ?? "").trim();
}
function To(e, t) {
	return `${e}-${encodeURIComponent(t)}`;
}
function Eo(e) {
	let t = e.text ?? e.plain;
	return t ? {
		kind: "text",
		text: t,
		plain: t
	} : void 0;
}
function Do({ node: e }) {
	let t = e.items ?? [];
	if (t.length === 0) return null;
	if (e.inline) return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "inline-flex flex-wrap items-start gap-1",
		children: t.map((t, n) => /* @__PURE__ */ (0, z.jsxs)(R.Fragment, { children: [n > 0 && /* @__PURE__ */ (0, z.jsx)("span", {
			className: "text-muted-foreground",
			children: ","
		}), /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "inline-flex items-center gap-1",
			children: [
				!e.ordered && e.bullet && /* @__PURE__ */ (0, z.jsx)(V, { node: e.bullet }),
				e.ordered && /* @__PURE__ */ (0, z.jsxs)("span", {
					className: "text-muted-foreground",
					children: [n + 1, "."]
				}),
				/* @__PURE__ */ (0, z.jsx)(V, { node: t })
			]
		})] }, n))
	});
	if (e.unstyled) return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "space-y-1",
		children: t.map((t, n) => /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-start gap-2",
			children: [
				!e.ordered && e.bullet && /* @__PURE__ */ (0, z.jsx)(V, { node: e.bullet }),
				e.ordered && /* @__PURE__ */ (0, z.jsxs)("span", {
					className: "text-muted-foreground",
					children: [n + 1, "."]
				}),
				/* @__PURE__ */ (0, z.jsx)("div", {
					className: "min-w-0 flex-1",
					children: /* @__PURE__ */ (0, z.jsx)(V, { node: t })
				})
			]
		}, n))
	});
	let n = e.ordered ? "ol" : "ul", r = e.ordered ? "list-decimal" : "list-disc";
	return /* @__PURE__ */ (0, z.jsx)(n, {
		className: M("ml-5 space-y-1 text-sm", r),
		children: t.map((e, t) => /* @__PURE__ */ (0, z.jsx)("li", { children: /* @__PURE__ */ (0, z.jsx)(V, { node: e }) }, t))
	});
}
function Oo({ node: e }) {
	let t = (0, R.useContext)(ba), n = (e.fields ?? []).filter((e) => !(t.tablePagination && ko(e)));
	if (n.length === 0) return null;
	let r = n.filter((e) => js(e.value)), i = n.filter((e) => !js(e.value));
	return r.length === 0 && i.length === 1 && i[0]?.value.kind === "table" ? /* @__PURE__ */ (0, z.jsx)(V, { node: i[0].value }) : /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-density-4",
		children: [r.length > 0 && /* @__PURE__ */ (0, z.jsx)("dl", {
			className: "grid gap-density-3 md:grid-cols-2",
			children: r.map((e) => /* @__PURE__ */ (0, z.jsxs)("div", { children: [/* @__PURE__ */ (0, z.jsx)("dt", {
				className: "text-xs font-semibold uppercase tracking-wide text-muted-foreground",
				children: e.label || hs(e.name)
			}), /* @__PURE__ */ (0, z.jsx)("dd", {
				className: "mt-1 text-sm text-foreground",
				children: /* @__PURE__ */ (0, z.jsx)(V, { node: e.value })
			})] }, e.name))
		}), i.map((e) => /* @__PURE__ */ (0, z.jsxs)("section", {
			className: "space-y-2",
			children: [/* @__PURE__ */ (0, z.jsx)("div", {
				className: "text-xs font-semibold uppercase tracking-wide text-muted-foreground",
				children: e.label || hs(e.name)
			}), /* @__PURE__ */ (0, z.jsx)("div", {
				className: "rounded-md border border-border bg-background p-density-3",
				children: /* @__PURE__ */ (0, z.jsx)(V, { node: e.value })
			})]
		}, e.name))]
	});
}
function ko(e) {
	if ((e.label || e.name || "").toLowerCase() !== "page" || e.value.kind !== "map") return !1;
	let t = new Set((e.value.fields ?? []).map((e) => e.name.toLowerCase()));
	return t.has("limit") && t.has("offset") && t.has("total");
}
function Ao({ node: e }) {
	return /* @__PURE__ */ (0, z.jsx)(jo, {
		columns: e.columns ?? [],
		rows: e.rows ?? [],
		...e.autoFilter === void 0 ? {} : { autoFilter: e.autoFilter }
	});
}
function jo({ columns: e, rows: t, autoFilter: n, onTableRowClick: r, getTableRowHref: i, isTableRowClickable: a, search: o, timeRange: s, externalFilters: c, cellFilters: l, onCellFilterChange: u, pagination: d, sort: f, onSortChange: p, infinite: h, rowSelection: g, hiddenColumns: _, menuActions: v, loading: b, renderRowDetail: x, cellRenderers: S, renderRowCard: C, detailStyle: w, detailDialogSize: T, detailDialogTitle: E }) {
	let D = (0, R.useContext)(ba), O = r ?? D.onTableRowClick, k = i ?? D.getTableRowHref, ee = a ?? D.isTableRowClickable, A = o ?? D.tableSearch, te = s ?? D.tableTimeRange, ne = c ?? D.tableExternalFilters, j = l ?? D.tableCellFilters, re = u ?? D.onTableCellFilterChange, ie = d ?? D.tablePagination, ae = f === void 0 ? D.tableSort : f, oe = p ?? D.onTableSortChange, se = h ?? D.tableInfinite, ce = g ?? D.tableRowSelection, le = _ ?? D.tableHiddenColumns, ue = v ?? D.tableMenuActions, M = b ?? D.tableLoading, N = x ?? D.tableRenderRowDetail, de = S ?? D.tableCellRenderers, fe = C ?? D.tableRenderRowCard, pe = w ?? D.tableDetailStyle, me = T ?? D.tableDetailDialogSize, he = E ?? D.tableDetailDialogTitle, ge = new Set(le), _e = e.filter((e) => !ge.has(e.name));
	if (_e.length === 0) return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "text-sm text-muted-foreground",
		children: "No data"
	});
	if (Po(_e, t)) return /* @__PURE__ */ (0, z.jsx)(Mo, {
		columns: _e,
		rows: t
	});
	let ve = new Map(e.map((e) => [e.name, e])), ye = _e.map((e) => {
		let t = Fo(e), n = Io(e), r = e.type === "json", i = {
			key: `cells.${e.name}`,
			accessor: (t) => t.cells[e.name],
			label: e.header ? /* @__PURE__ */ (0, z.jsx)(V, { node: e.header }) : e.label || hs(e.name),
			...e.align ? { align: e.align } : {},
			...oe ? { sortable: !!e.sortKey } : e.sortable === void 0 ? {} : { sortable: e.sortable },
			...e.filterable === void 0 ? {} : { filterable: e.filterable },
			...e.filterKey ? { filterKey: e.filterKey } : {},
			serverFilterValue: (e) => {
				let t = e;
				return t.filterValue === void 0 ? H(t) : t.filterValue;
			},
			serverFilterLabel: (e) => H(e),
			...e.grow === void 0 ? {} : { grow: e.grow },
			...e.shrink === void 0 ? {} : { shrink: e.shrink },
			...e.minWidth === void 0 ? {} : { minWidth: e.minWidth },
			...e.maxWidth === void 0 ? {} : { maxWidth: e.maxWidth },
			...e.maxWidthChars === void 0 ? {} : { maxWidthChars: e.maxWidthChars }
		}, a = e.type === "age";
		if ((e.kind === "timestamp" || a) && !t && !n && !r) {
			let t = a ? "relative" : e.type === "datetime" ? "absolute" : void 0;
			return {
				...i,
				kind: "timestamp",
				...t ? { timestamp: {
					...i.timestamp,
					mode: t
				} } : {},
				accessor: (t) => ks(t.cells[e.name], e),
				serverFilterValue: (e) => typeof e == "string" || typeof e == "number" ? String(e) : void 0,
				serverFilterLabel: (t, n) => typeof t == "string" || typeof t == "number" ? String(t) : H(n.cells[e.name])
			};
		}
		return n ? {
			...i,
			kind: "tags",
			render: (e) => /* @__PURE__ */ (0, z.jsx)(Ro, { node: e }),
			sortValue: (e) => Go(e),
			filterValue: (e) => Wo(e)
		} : r ? {
			...i,
			render: (e) => /* @__PURE__ */ (0, z.jsx)(zo, { node: e }),
			sortValue: (e) => Jo(e),
			filterValue: (e) => Jo(e)
		} : t ? {
			...i,
			kind: "tags",
			render: (t) => {
				let n = Yo(t, e);
				return /* @__PURE__ */ (0, z.jsx)(m, {
					tags: n,
					maxVisible: 3
				});
			},
			sortValue: (t) => Yo(t, e).length,
			filterValue: (t) => Yo(t, e).map((e) => e.token)
		} : {
			...i,
			...e.kind ? { kind: e.kind } : {},
			render: (e) => {
				let t = e;
				return t.kind === "code" ? /* @__PURE__ */ (0, z.jsx)(No, { node: t }) : /* @__PURE__ */ (0, z.jsx)(V, { node: t });
			},
			sortValue: (e) => Ds(e),
			filterValue: (e) => H(e)
		};
	}).map((e, t) => {
		let n = de?.[_e[t].name];
		return n ? {
			...e,
			render: (e, r) => n(ks(e, _e[t]), As(r, ve))
		} : e;
	}), be = ie || oe ? void 0 : _e.find((e) => e.sortable !== !1) ?? _e[0], xe = ae ? (() => {
		let e = _e.find((e) => e.sortKey === ae.key);
		if (!e) throw Error(`Server sort key ${ae.key} does not match a Clicky column`);
		return {
			key: `cells.${e.name}`,
			dir: ae.dir
		};
	})() : ae === null ? null : void 0, Se = oe ? (e) => {
		if (!e) {
			oe(null);
			return;
		}
		let t = e.key.startsWith("cells.") ? e.key.slice(6) : e.key, n = _e.find((e) => e.name === t);
		if (!n?.sortKey) throw Error(`Clicky column ${t} does not declare a server sort key`);
		oe({
			key: n.sortKey,
			dir: e.dir
		});
	} : void 0;
	return /* @__PURE__ */ (0, z.jsx)(y, {
		className: "min-h-0 flex-1",
		data: t,
		columns: ye,
		defaultHiddenColumns: _e.filter((e) => e.defaultHidden).map((e) => `cells.${e.name}`),
		...n === void 0 ? {} : { autoFilter: n },
		...be ? { defaultSort: {
			key: `cells.${be.name}`,
			dir: "asc"
		} } : {},
		...xe === void 0 ? {} : { sort: xe },
		...Se ? {
			onSortChange: Se,
			manualSort: !0
		} : {},
		getRowId: (e, t) => ce?.getRowId(e, t) ?? (fe && typeof As(e, ve).id == "string" ? String(As(e, ve).id) : void 0) ?? `${t}-${_e.map((t) => H(e.cells[t.name])).filter(Boolean).join("|")}`,
		...ce ? { rowSelection: ce } : {},
		...O ? { onRowClick: O } : {},
		...k ? { getRowHref: k } : {},
		...O && (ee || k) ? { isRowClickable: ee ?? ((e) => !!k?.(e)) } : {},
		...A ? { externalSearch: A } : {},
		...te ? { externalTimeRange: te } : {},
		...ne ? { externalFilters: ne } : {},
		...j ? { cellFilters: j } : {},
		...re ? { onCellFilterChange: re } : {},
		...ie ? { pagination: ie } : {},
		...se ? { infinite: se } : {},
		...ue ? { menuActions: ue } : {},
		...M === void 0 ? {} : { loading: M },
		...N ? { renderExpandedRow: (e) => N(As(e, ve)) } : {},
		...fe ? { renderCard: (e) => fe(As(e, ve)) } : {},
		...pe ? { detailStyle: pe } : {},
		...me ? { detailDialogSize: me } : {},
		...he ? { detailDialogTitle: (e) => he(As(e, ve)) } : {}
	});
}
function Mo({ columns: e, rows: t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "space-y-2",
		children: t.map((t, n) => {
			let r = $o(t, e, n), i = Qo(t, e);
			return /* @__PURE__ */ (0, z.jsxs)("details", {
				className: "rounded-md border border-border bg-background",
				children: [/* @__PURE__ */ (0, z.jsx)("summary", {
					className: "cursor-pointer px-3 py-2 text-sm font-medium text-foreground",
					children: r
				}), /* @__PURE__ */ (0, z.jsx)("div", {
					className: "border-t border-border p-3",
					children: /* @__PURE__ */ (0, z.jsx)(Oo, { node: i })
				})]
			}, es(t, e, n));
		})
	});
}
function No({ node: e }) {
	return /* @__PURE__ */ (0, z.jsx)(Ie, {
		language: e.language,
		source: e.source ?? e.plain ?? "",
		highlightedHtml: e.highlightedHtml,
		inline: !0
	});
}
function Po(e, t) {
	return t.length === 0 || e.some((e) => Io(e) || e.type === "json") ? !1 : t.every((t) => {
		let n = e.map((e) => t.cells[e.name]).filter(Boolean);
		if (n.length === 0) return !1;
		let r = n.filter(Zo);
		return r.length > 0 && r.length === n.length;
	});
}
function Fo(e) {
	if (e.kind === "tags") return !0;
	let t = e.name.toLowerCase();
	return /(^|[._-])(tags?|labels?|annotations?)$/.test(t);
}
function Io(e) {
	return e.type === "key_value" || e.type === "key_values";
}
var Lo = /* @__PURE__ */ new Set([
	"",
	"\"\"",
	"null",
	"[]",
	"{}"
]);
function Ro({ node: e }) {
	let t = Bo(e), n = t.filter((e) => !Lo.has(Ko(e.value).trim()));
	if (t.length > 0 && n.length === 0) return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "text-muted-foreground",
		children: "—"
	});
	if (n.length === 0) {
		let t = H(e).trim();
		return t ? /* @__PURE__ */ (0, z.jsx)("span", {
			className: "text-sm text-foreground",
			children: t
		}) : /* @__PURE__ */ (0, z.jsx)("span", {
			className: "text-muted-foreground",
			children: "—"
		});
	}
	let r = b(n.map((e) => ({
		key: e.key,
		value: Ko(e.value)
	})));
	return /* @__PURE__ */ (0, z.jsx)(m, {
		tags: r,
		maxVisible: 3
	});
}
function zo({ node: e }) {
	let t = qo(e);
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "max-h-40 min-w-40 max-w-xl overflow-auto text-xs",
		onClick: (e) => e.stopPropagation(),
		children: /* @__PURE__ */ (0, z.jsx)(Fe, {
			data: t,
			defaultOpenDepth: 0
		})
	});
}
function Bo(e) {
	if (!e) return [];
	if (e.kind === "map") return Vo(e.fields ?? []);
	if (e.kind === "list") return (e.items ?? []).flatMap((e) => Bo(e));
	let t = e.kind === "code" ? e.source : e.text ?? e.plain;
	if (!t) return [];
	try {
		return Ho(JSON.parse(t));
	} catch {
		return [];
	}
}
function Vo(e) {
	let t = e.find((e) => /^(key|name)$/i.test(e.name)), n = e.find((e) => /^value$/i.test(e.name));
	if (t && n) {
		let e = H(t.value).trim();
		if (e) return [{
			key: e,
			value: n.value
		}];
	}
	return e.map((e) => ({
		key: e.label || e.name,
		value: e.value
	}));
}
function Ho(e) {
	if (Array.isArray(e)) return e.flatMap(Ho);
	if (!e || typeof e != "object") return [];
	let t = e, n = Object.keys(t).find((e) => /^(key|name)$/i.test(e)), r = Object.keys(t).find((e) => /^value$/i.test(e));
	return n && r && typeof t[n] == "string" ? [{
		key: t[n],
		value: Uo(t[r])
	}] : Object.keys(t).sort((e, t) => e.localeCompare(t)).map((e) => ({
		key: e,
		value: Uo(t[e])
	}));
}
function Uo(e) {
	if (Array.isArray(e)) return {
		kind: "list",
		plain: JSON.stringify(e),
		items: e.map(Uo)
	};
	if (e && typeof e == "object") {
		let t = e;
		return {
			kind: "map",
			plain: JSON.stringify(e),
			fields: Object.keys(t).sort((e, t) => e.localeCompare(t)).map((e) => ({
				name: e,
				value: Uo(t[e])
			}))
		};
	}
	let t = e === null ? "null" : String(e ?? "");
	return {
		kind: "text",
		text: t,
		plain: t
	};
}
function Wo(e) {
	return Bo(e).map((e) => `${e.key}=${Ko(e.value)}`).filter((e) => !e.endsWith("="));
}
function Go(e) {
	return Wo(e).join(", ");
}
function Ko(e) {
	let t = H(e).trim();
	if (t) return t;
	let n = qo(e);
	return n === void 0 ? "" : JSON.stringify(n);
}
function qo(e) {
	if (!e) return;
	if (e.kind === "map") return Object.fromEntries((e.fields ?? []).map((e) => [e.name, qo(e.value)]));
	if (e.kind === "list") return (e.items ?? []).map(qo);
	let t = e.kind === "code" ? e.source ?? e.plain : e.text ?? e.plain;
	if (t === void 0) return H(e);
	try {
		return JSON.parse(t);
	} catch {
		return t;
	}
}
function Jo(e) {
	let t = qo(e);
	return t === void 0 ? "" : JSON.stringify(t);
}
function Yo(e, t) {
	if (!Fo(t)) return [];
	let n = Xo(e);
	return b(n);
}
function Xo(e) {
	if (!e) return [];
	if (e.kind === "map" && e.fields?.length) return Object.fromEntries(e.fields.map((e) => [e.name, H(e.value)]).filter(([, e]) => e.trim() !== ""));
	if (e.kind === "list" && e.items?.length) return e.items.map((e) => H(e)).filter(Boolean);
	let t = H(e).trim();
	return t ? t.split(/[,\s]+/).map((e) => e.trim()).filter(Boolean) : [];
}
function Zo(e) {
	if (!e) return !1;
	if (e.kind === "map") return (e.fields ?? []).length > 0;
	if (e.kind === "table") return (e.rows ?? []).length > 0;
	if (e.kind !== "list") return !1;
	let t = e.items ?? [];
	return t.length > 0 && t.every(Zo);
}
function Qo(e, t) {
	return {
		kind: "map",
		fields: t.flatMap((t) => {
			let n = e.cells[t.name];
			return n ? [{
				name: t.name,
				label: H(t.header) || t.label || hs(t.name),
				value: n
			}] : [];
		})
	};
}
function $o(e, t, n) {
	let r = as(t.find((t) => rs(e.cells[t.name]))?.label ?? t[0]?.label ?? t[0]?.name ?? "Item"), i = ts(e, t);
	return i ? `${r} ${n + 1}: ${i}` : `${r} ${n + 1}`;
}
function es(e, t, n) {
	return `${n}-${ts(e, t) || t.map((t) => H(e.cells[t.name])).join("|")}`;
}
function ts(e, t) {
	for (let n of [
		"name",
		"title",
		"agreementname",
		"companyname",
		"customernumber",
		"id",
		"guid"
	]) for (let r of t) {
		let t = ns(e.cells[r.name], n);
		if (t) return t;
	}
	for (let n of t) {
		let t = H(e.cells[n.name]).trim();
		if (t) return t;
	}
	return "";
}
function ns(e, t) {
	if (!e) return "";
	if (e.kind === "map") {
		for (let n of e.fields ?? []) if (is(n.name) === t) {
			let e = H(n.value).trim();
			if (e) return e;
		}
	}
	for (let n of e.fields ?? []) {
		let e = ns(n.value, t);
		if (e) return e;
	}
	for (let n of e.items ?? []) {
		let e = ns(n, t);
		if (e) return e;
	}
	return "";
}
function rs(e) {
	return !!(H(e).trim() || (e?.fields ?? []).length > 0);
}
function is(e) {
	return e.toLowerCase().replace(/[^a-z0-9]/g, "");
}
function as(e) {
	let t = hs(e).trim();
	return t.endsWith("s") ? t.slice(0, -1) : t;
}
function os({ node: e }) {
	let t = e.roots ?? [];
	return t.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)(Ge, {
		roots: t,
		getChildren: (e) => e.children,
		getKey: (e) => e.id,
		defaultOpen: (e, t) => t < 1,
		renderRow: ({ node: e }) => /* @__PURE__ */ (0, z.jsx)("div", {
			className: "min-w-0 flex-1 truncate",
			children: /* @__PURE__ */ (0, z.jsx)(V, { node: e.label })
		})
	});
}
function ss(e) {
	return e === "pill" || e === "rounded" || e === "square";
}
function cs({ node: e }) {
	let t = { variant: "label" };
	return e.badgeLabel !== void 0 && (t.label = e.badgeLabel), e.badgeValue !== void 0 && (t.value = e.badgeValue), e.badgeColor !== void 0 && (t.color = e.badgeColor), e.badgeText !== void 0 && (t.textColor = e.badgeText), e.badgeIcon !== void 0 && (t.icon = e.badgeIcon), ss(e.badgeShape) && (t.shape = e.badgeShape), /* @__PURE__ */ (0, z.jsx)(P, { ...t });
}
function ls({ node: e }) {
	let t = {
		causedBy: e.causedBy ?? [],
		frames: e.frames ?? [],
		language: "java",
		...e.exceptionClass === void 0 ? {} : { exceptionClass: e.exceptionClass },
		...e.message === void 0 ? {} : { message: e.message }
	};
	return /* @__PURE__ */ (0, z.jsx)(zi, {
		input: t,
		className: "space-y-1"
	});
}
function us({ node: e }) {
	let [t, n] = (0, R.useState)(!1);
	return /* @__PURE__ */ (0, z.jsxs)("details", {
		className: "rounded-md border border-border bg-background",
		onToggle: (e) => n(e.currentTarget.open),
		children: [/* @__PURE__ */ (0, z.jsxs)("summary", {
			className: "cursor-pointer break-words px-3 py-2 text-sm font-medium text-foreground",
			children: [/* @__PURE__ */ (0, z.jsx)(V, { node: e.label }), /* @__PURE__ */ (0, z.jsx)("span", {
				className: "ml-2 inline-block text-xs font-normal text-muted-foreground",
				children: t ? "Show less" : "Show more"
			})]
		}), e.content && /* @__PURE__ */ (0, z.jsx)("div", {
			className: "border-t border-border px-3 py-3",
			children: /* @__PURE__ */ (0, z.jsx)(V, { node: e.content })
		})]
	});
}
function ds({ node: e }) {
	let t = [e.id, e.payload].filter(Boolean).join("\n") || void 0, n = e.label ? /* @__PURE__ */ (0, z.jsx)(V, { node: e.label }) : e.text;
	return e.href ? /* @__PURE__ */ (0, z.jsx)("a", {
		href: e.href,
		target: "_blank",
		rel: "noopener noreferrer",
		title: t,
		className: "inline-flex items-center rounded-md border border-border bg-background px-3 py-1.5 text-sm font-medium text-foreground hover:bg-accent",
		children: n
	}) : /* @__PURE__ */ (0, z.jsx)("button", {
		type: "button",
		title: t,
		className: "inline-flex items-center rounded-md border border-border bg-muted px-3 py-1.5 text-sm font-medium text-foreground",
		children: n
	});
}
function fs({ node: e }) {
	let t = e.items ?? [];
	return t.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex flex-wrap gap-2",
		children: t.map((e, t) => /* @__PURE__ */ (0, z.jsx)(V, { node: e }, t))
	});
}
function ps({ node: e }) {
	let t = We(e.html ?? "");
	if (!t) return null;
	let n = Me(t) ? "div" : "span";
	return /* @__PURE__ */ (0, z.jsx)(n, { dangerouslySetInnerHTML: { __html: t } });
}
function ms(e, t) {
	if (!e) return t?.includes("\n") ? { whiteSpace: "pre-wrap" } : void 0;
	let n = {};
	e.color && (n.color = e.color), e.backgroundColor && (n.backgroundColor = e.backgroundColor), e.bold && (n.fontWeight = 700), e.faint && (n.opacity = .7), e.italic && (n.fontStyle = "italic");
	let r = [];
	return e.underline && r.push("underline"), e.strikethrough && r.push("line-through"), r.length > 0 && (n.textDecoration = r.join(" ")), (e.textTransform === "uppercase" || e.textTransform === "lowercase" || e.textTransform === "capitalize") && (n.textTransform = e.textTransform), e.maxWidth && e.maxWidth > 0 && (n.maxWidth = `${e.maxWidth}ch`), e.maxLines && e.maxLines > 0 && (n.display = "-webkit-box", n.overflow = "hidden", n.WebkitLineClamp = e.maxLines, n.WebkitBoxOrient = "vertical", n.whiteSpace = "pre-wrap"), e.truncateMode === "suffix" && e.maxWidth && (!e.maxLines || e.maxLines <= 1) && (n.overflow = "hidden", n.textOverflow = "ellipsis", n.whiteSpace = "nowrap", n.display = "inline-block", n.verticalAlign = "bottom"), e.monospace && (n.fontFamily = "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, \"Liberation Mono\", \"Courier New\", monospace"), !n.whiteSpace && t?.includes("\n") && (n.whiteSpace = "pre-wrap"), Object.keys(n).length > 0 ? n : void 0;
}
function hs(e) {
	return e.replace(/([a-z])([A-Z])/g, "$1 $2").replace(/_/g, " ").replace(/\b\w/g, (e) => e.toUpperCase());
}
function gs(e) {
	return {
		command: e.command ?? "",
		args: e.args ?? [],
		flags: e.flags ?? {},
		target: e.target ?? "Dialog",
		autoRun: e.autoRun ?? !1
	};
}
function _s(e, t, n) {
	return {
		request: e,
		operation: t?.resolveCommand?.(e, n) ?? vs(e, n)
	};
}
function vs(e, t) {
	let n = ys(e.command);
	if (n) return t.find((e) => {
		let t = ys(e.operation["x-clicky"]?.command);
		return t && t === n ? !0 : ys(e.operation.operationId?.replaceAll("_", "/")) === n;
	});
}
function ys(e) {
	return (e ?? "").trim().replace(/^\//, "").replace(/\s+/g, "/").replace(/\/+/g, "/").toLowerCase();
}
function bs(e, t) {
	let n = { ...t.flags }, r = [...t.args ?? []], i = e.filter((e) => kt(e)), a = 0;
	for (let e of i) if (e.name === "args") {
		let e = r.slice(a);
		e.length > 0 && (n.args = e.join(",")), a = r.length;
	} else a < r.length && (n[e.name] = r[a] ?? "", a += 1);
	return n;
}
function xs(e, t) {
	return e.filter((e) => e.required && (t[e.name] ?? "").trim() === "");
}
async function Ss(e, t, n) {
	return e.executeCommand(t.path, t.method, Dt(St(n), t.operation.parameters ?? []), { Accept: "application/json+clicky" });
}
function Cs(e) {
	let t = e.operation;
	if (!t) return;
	let n = bs(t.operation.parameters ?? [], e.request), r = Dt(St(n), t.operation.parameters ?? []), i = ws(t.path, r);
	return t.method.toUpperCase(), i;
}
function ws(e, t) {
	let n = new URL(e, "http://localhost"), r = { ...t };
	for (let [e, i] of Object.entries(t)) if (n.pathname.includes(`{${e}}`)) {
		if (Array.isArray(i)) throw Error(`Path parameter ${e} must be a scalar value`);
		n.pathname = n.pathname.replace(`{${e}}`, encodeURIComponent(i)), delete r[e];
	}
	for (let [e, t] of Object.entries(r)) n.searchParams.set(e, Array.isArray(t) ? t.join(",") : t);
	return `${n.pathname}${n.search}`;
}
function Ts(e) {
	if (e === "_self") return "_self";
	if (e === "_window" || e === "_tab") return "_blank";
}
function Es(e) {
	return typeof e == "object" && !!e && ("stdout" in e || "output" in e || "message" in e);
}
function Ds(e) {
	return e?.filterValue === void 0 ? H(e) : e.filterValue;
}
var Os = /* @__PURE__ */ new Set([
	"number",
	"int",
	"integer",
	"float",
	"decimal",
	"currency",
	"bytes",
	"duration",
	"boolean",
	"bool",
	"date",
	"datetime",
	"time",
	"timestamp"
]);
function ks(e, t) {
	if (e == null) return;
	if (e.kind === "execution-tree") return e.executionRoots ?? [];
	if (e.kind === "object-graph") return e.objects ?? [];
	if (e.kind === "map" || e.kind === "list") return qo(e);
	if (e.kind === "code" && e.language === "json") return JSON.parse(e.source ?? "null");
	if (e.filterValue !== void 0) return e.filterValue;
	let n = H(e);
	return n === "" && t?.type !== void 0 && Os.has(t.type) ? null : n;
}
function As(e, t) {
	return Object.fromEntries(Object.entries(e.cells).map(([e, n]) => [e, ks(n, t.get(e))]));
}
function H(e) {
	if (!e) return "";
	if (e.kind === "heading" || e.kind === "blockquote") return H(e.content) || e.plain || "";
	if (e.kind === "admonition") return [H(e.label), H(e.content)].filter(Boolean).join(" ") || e.plain || "";
	if (e.kind === "footnote-ref") return e.id ? `[^${e.id}]` : e.plain || "";
	if (e.kind === "footnote") return H(e.content) || e.plain || "";
	if (e.kind === "footnotes") return (e.items ?? []).map((e) => H(e)).join(" ") || e.plain || "";
	if (e.plain) return e.plain;
	if (e.text) return e.text;
	if (e.kind === "html") return yt(We(e.html ?? "")).trim();
	if (e.kind === "code") return e.source ?? "";
	if ((e.kind === "link" || e.kind === "link-command") && e.children?.length) return [e.text, ...e.children.map((e) => H(e))].join("");
	if (e.kind === "button" && e.label) return H(e.label);
	if (e.kind === "button-group") return (e.items ?? []).map((e) => H(e)).join(" ");
	if (e.kind === "text" && e.children?.length) return [e.text, ...e.children.map((e) => H(e))].join("");
	if (e.kind === "list" && e.items?.length) return e.items.map((e) => H(e)).join(" ");
	if (e.kind === "map" && e.fields?.length) return e.fields.map((e) => {
		let t = H(e.value), n = e.label ?? e.name;
		return n ? `${n}: ${t}` : t;
	}).join(" ");
	if (e.kind === "tree" && e.roots?.length) {
		let t = (e) => [H(e.label), ...(e.children ?? []).map((e) => t(e))].filter(Boolean).join(" ");
		return e.roots.map((e) => t(e)).join(" ");
	}
	return e.kind === "table" && e.rows?.length ? e.rows.map((e) => Object.values(e.cells ?? {}).map((e) => H(e)).filter(Boolean).join(" ")).filter(Boolean).join(" ") : "";
}
function js(e) {
	return e.kind === "text" || e.kind === "link" || e.kind === "link-command" || e.kind === "icon" || e.kind === "html" || e.kind === "footnote-ref" || e.kind === "badge" || e.kind === "button" || e.kind === "button-group";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/GaugeHoverCard.js
function Ms({ title: e, rows: t, footer: n, trigger: r, placement: i = "top", className: a }) {
	return /* @__PURE__ */ (0, z.jsx)(Ne, {
		placement: i,
		delay: 150,
		trigger: r,
		cardClassName: "min-w-[9rem]",
		...a ? { className: a } : {},
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex flex-col gap-1 text-[11px]",
			children: [
				/* @__PURE__ */ (0, z.jsx)("div", {
					className: "font-medium text-foreground",
					children: e
				}),
				/* @__PURE__ */ (0, z.jsx)("dl", {
					className: "grid grid-cols-[auto_1fr] gap-x-4 gap-y-0.5 tabular-nums",
					children: t.map((e) => /* @__PURE__ */ (0, z.jsxs)(R.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)("dt", {
						className: "text-muted-foreground",
						children: e.label
					}), /* @__PURE__ */ (0, z.jsx)("dd", {
						className: M("text-right font-medium text-foreground", e.tone),
						children: e.value
					})] }, e.label))
				}),
				n ? /* @__PURE__ */ (0, z.jsx)("div", {
					className: "mt-0.5 text-[10px] text-muted-foreground",
					children: n
				}) : null
			]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ProgressBars.model.js
var Ns = (e) => Math.min(1, Math.max(0, e));
function Ps(e, t, n = 1e3) {
	let r = e !== void 0, i = (e ?? 0) / n, a = t !== void 0 && t > 0, o = a ? t / n : void 0, s = Math.max(1, Math.ceil(a ? o : i));
	return {
		hasUsage: r,
		usageUnits: i,
		barCount: s,
		pct: a ? Math.min(100, Math.round(i / o * 100)) : 0,
		bars: Array.from({ length: s }, (e, t) => ({ fill: Ns(i - t) })),
		...o !== void 0 && { limitUnits: o }
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ProgressBars.js
function Fs(e, [t, n]) {
	return e >= n ? "bg-red-500" : e >= t ? "bg-amber-500" : "bg-emerald-500";
}
function Is({ icon: e }) {
	return typeof e == "string" ? /* @__PURE__ */ (0, z.jsx)(D, {
		name: e,
		width: 14,
		height: 14,
		className: "text-muted-foreground"
	}) : /* @__PURE__ */ (0, z.jsx)(D, {
		icon: e,
		width: 14,
		height: 14,
		className: "text-muted-foreground"
	});
}
function Ls(e) {
	return Number.isInteger(e) ? String(e) : e.toFixed(1);
}
function Rs({ model: e, thresholds: t, stats: n, perBar: r, format: i, error: a }) {
	if (a) return [{
		label: "Error",
		value: a.message,
		tone: "text-red-500"
	}];
	if (!e.hasUsage) return [];
	let o = {
		label: "Current",
		value: i(e.usageUnits)
	};
	if (e.limitUnits !== void 0) {
		let [n, r] = t;
		o.tone = e.pct >= r ? "text-red-500" : e.pct >= n ? "text-amber-500" : "text-emerald-500";
	}
	let s = [o];
	return n && s.push({
		label: "Min",
		value: i(n.min / r)
	}, {
		label: "Max",
		value: i(n.max / r)
	}, {
		label: "Avg",
		value: i(n.avg / r)
	}), e.limitUnits !== void 0 && s.push({
		label: "Capacity",
		value: i(e.limitUnits)
	}), s;
}
function zs({ model: e, orientation: t, variant: n, barLabel: r, tone: i }) {
	let a = n === "cell", o = t === "vertical", s = e.barCount > 4, c = o ? "items-end" : "flex-col justify-center", l = o ? void 0 : a ? "w-10" : "w-16", u = a ? "h-4 gap-px" : "h-10 gap-0.5", d = o ? M("h-full", a ? s ? "w-[3px]" : "w-1.5" : s ? "w-1" : "w-2", a ? "rounded-[2px]" : "rounded-sm") : "min-h-px w-full flex-1 rounded-[2px]";
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: M("flex shrink-0", c, l, u),
		"aria-hidden": a ? "true" : void 0,
		"data-orientation": t,
		"data-bar-count": e.barCount,
		"data-bar-density": s ? "compact" : "default",
		children: e.bars.map((e, t) => {
			let n = `${Math.round(e.fill * 100)}%`, s = `${r} ${t + 1}: ${n}`;
			return /* @__PURE__ */ (0, z.jsx)("span", {
				className: M("relative overflow-hidden bg-muted", d),
				title: s,
				"aria-label": a ? void 0 : s,
				"data-fill": e.fill,
				children: /* @__PURE__ */ (0, z.jsx)("span", {
					className: M("absolute bottom-0 left-0 transition-all duration-300", i),
					style: o ? {
						height: n,
						right: 0
					} : {
						width: n,
						top: 0
					}
				})
			}, t);
		})
	});
}
function Bs({ title: e, icon: t, showLabel: n }) {
	return !t && !n ? null : /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex min-w-0 items-center gap-1 text-xs text-muted-foreground",
		children: [t ? /* @__PURE__ */ (0, z.jsx)(Is, { icon: t }) : null, n && /* @__PURE__ */ (0, z.jsx)("span", {
			className: "min-w-0 truncate",
			children: e
		})]
	});
}
function Vs({ text: e, error: t, isCell: n }) {
	return t ? /* @__PURE__ */ (0, z.jsx)("span", {
		className: M("min-w-0 max-w-full truncate text-red-500", !n && "text-xs"),
		title: t.message,
		children: t.message
	}) : /* @__PURE__ */ (0, z.jsx)("span", {
		className: M("shrink-0 font-semibold tabular-nums text-foreground", !n && "text-xs"),
		children: e
	});
}
function Hs({ model: e, showCapacity: t, formatUnits: n, withUnit: r }) {
	if (!e.hasUsage) return {
		caption: "—",
		compact: "—"
	};
	let i = n(e.usageUnits);
	if (!t) return {
		caption: r(i),
		compact: r(i)
	};
	let a = e.limitUnits === void 0 ? "?" : n(e.limitUnits);
	return {
		caption: r(`${i} / ${a}`),
		compact: r(`${i}/${a}`)
	};
}
function Us({ title: e, titleText: t, isCell: n, showAccessibleLabel: r, bars: i, value: a, label: o, hoverRows: s, hoverFooter: c, className: l }) {
	let u = s.length > 0, d = u || r ? t : void 0, f = n ? /* @__PURE__ */ (0, z.jsxs)("span", {
		className: M("inline-flex min-w-0 items-center gap-1.5 whitespace-nowrap align-middle text-xs", l),
		title: u ? void 0 : t,
		"aria-label": d,
		children: [
			o,
			i,
			a
		]
	}) : /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("flex flex-col items-center gap-1", l),
		title: u ? void 0 : d,
		"aria-label": d,
		children: [
			i,
			a,
			o
		]
	});
	return u ? /* @__PURE__ */ (0, z.jsx)(Ms, {
		title: e,
		rows: s,
		footer: c,
		trigger: f,
		...!n && { className: "w-full justify-center" }
	}) : f;
}
function Ws({ usage: e, max: t, unit: n, title: r, icon: i, thresholds: a = [75, 90], variant: o = "default", showLabel: s = !0, showValue: c = !0, showCapacity: l = !1, orientation: u = "vertical", stats: d, hoverCard: f = !0, hoverFooter: p, error: m = null, className: h }) {
	let { perBar: g = 1e3, label: _ = "cores", barLabel: v = "core", format: y = Ls } = n ?? {}, b = Ps(e, t, g), x = (e) => _ ? `${e} ${_}` : e, { caption: S, compact: C } = Hs({
		model: b,
		showCapacity: l,
		formatUnits: y,
		withUnit: x
	}), w = `${r}: ${m ? m.message : C}`, T = o === "cell", E = f ? Rs({
		model: b,
		thresholds: a,
		error: m,
		stats: d,
		perBar: g,
		format: (e) => x(y(e))
	}) : [];
	return /* @__PURE__ */ (0, z.jsx)(Us, {
		title: r,
		titleText: w,
		isCell: T,
		showAccessibleLabel: !s || !c,
		bars: /* @__PURE__ */ (0, z.jsx)(zs, {
			model: b,
			orientation: u,
			variant: o,
			barLabel: v,
			tone: Fs(b.pct, a)
		}),
		value: c && /* @__PURE__ */ (0, z.jsx)(Vs, {
			text: T ? C : S,
			error: m,
			isCell: T
		}),
		label: /* @__PURE__ */ (0, z.jsx)(Bs, {
			title: r,
			icon: i,
			showLabel: s
		}),
		hoverRows: E,
		hoverFooter: p,
		className: h
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/MetricTile.js
var Gs = {
	neutral: "bg-muted-foreground/40",
	success: "bg-green-500",
	warning: "bg-yellow-500",
	danger: "bg-red-500",
	info: "bg-blue-500"
}, Ks = {
	neutral: "text-foreground",
	success: "text-green-600 dark:text-green-400",
	warning: "text-yellow-600 dark:text-yellow-400",
	danger: "text-red-600 dark:text-red-400",
	info: "text-blue-600 dark:text-blue-400"
};
function U({ label: e, value: t, barPct: n, tone: r = "neutral", className: i }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("flex min-w-0 flex-col gap-0.5 rounded-md border border-border bg-background px-density-2 py-1", i),
		"data-metric": e,
		children: [
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "text-[9px] uppercase leading-none tracking-wide text-muted-foreground",
				children: e
			}),
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: M("truncate text-xs font-semibold tabular-nums", Ks[r]),
				children: t
			}),
			n !== void 0 && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "h-0.5 w-full overflow-hidden rounded-full bg-muted",
				children: /* @__PURE__ */ (0, z.jsx)("div", {
					className: M("h-full transition-all duration-300", Gs[r]),
					style: { width: `${n}%` },
					"data-metric-bar": ""
				})
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/OpenInFilesLink.js
function qs({ target: e, onOpenFile: t, className: n }) {
	return /* @__PURE__ */ (0, z.jsxs)(N, {
		type: "button",
		variant: "link",
		size: "sm",
		className: M("h-auto gap-1 p-0 text-xs", n),
		title: `Open ${e.file}${e.line ? `:${e.line}` : ""} in Files`,
		onClick: (n) => {
			n.stopPropagation(), t(e);
		},
		children: [/* @__PURE__ */ (0, z.jsx)(D, {
			icon: jn,
			className: "text-xs"
		}), "Open in Files"]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/filterState.js
function Js() {
	return {
		status: /* @__PURE__ */ new Map(),
		framework: /* @__PURE__ */ new Map()
	};
}
function Ys(e, t) {
	if (t.size === 0) return !0;
	let n = /* @__PURE__ */ new Set(), r = /* @__PURE__ */ new Set();
	for (let [e, i] of t.entries()) i === "include" && n.add(e), i === "exclude" && r.add(e);
	return e && r.has(e) ? !1 : n.size === 0 || !!e && n.has(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/status.js
function Xs(e) {
	return e.flatMap((e) => e.children?.length ? Xs(e.children) : [e]);
}
var Zs = () => ({
	total: 0,
	passed: 0,
	failed: 0,
	warned: 0,
	aborted: 0,
	skipped: 0,
	pending: 0,
	running: 0,
	timedout: 0
}), Qs = (e, t) => {
	e.total += t.total, e.passed += t.passed, e.failed += t.failed, e.warned += t.warned, e.aborted += t.aborted, e.skipped += t.skipped, e.pending += t.pending, e.running += t.running, e.timedout += t.timedout;
}, $s = (e) => ({
	total: e.Total,
	passed: e.Passed,
	failed: e.Failed,
	warned: e.Warned || 0,
	aborted: e.Aborted || 0,
	skipped: e.Skipped,
	pending: e.Pending || 0,
	running: e.Running || 0,
	timedout: e.Timedout || 0
}), ec = (e) => {
	let t = !!e.timed_out;
	return {
		total: t || e.passed || e.failed || e.warned || e.aborted || e.skipped || e.pending || e.running ? 1 : 0,
		passed: !t && e.passed ? 1 : 0,
		failed: !t && e.failed ? 1 : 0,
		warned: !t && e.warned ? 1 : 0,
		aborted: !t && e.aborted ? 1 : 0,
		skipped: !t && !e.aborted && e.skipped ? 1 : 0,
		pending: !t && e.pending ? 1 : 0,
		running: !t && e.running ? 1 : 0,
		timedout: +!!t
	};
};
function tc(e) {
	if (e.summary) return $s(e.summary);
	if (!e.children || e.children.length === 0) return ec(e);
	let t = Zs();
	for (let n of e.children) Qs(t, tc(n));
	return t;
}
function nc(e) {
	let t = Zs();
	for (let n of e) Qs(t, ic(n));
	return t;
}
var rc = [
	{
		key: "failed",
		label: "Failed"
	},
	{
		key: "warned",
		label: "Warned"
	},
	{
		key: "aborted",
		label: "Aborted"
	},
	{
		key: "timedout",
		label: "Timed out"
	},
	{
		key: "passed",
		label: "Passed"
	},
	{
		key: "skipped",
		label: "Skipped"
	},
	{
		key: "running",
		label: "Running"
	},
	{
		key: "pending",
		label: "Queued"
	}
];
function ic(e) {
	if (e.framework === "task") {
		let t = Zs();
		for (let n of e.children || []) Qs(t, ic(n));
		return t;
	}
	if (e.summary) return $s(e.summary);
	if (!e.children || e.children.length === 0) return ec(e);
	let t = Zs();
	for (let n of e.children) Qs(t, ic(n));
	return t;
}
function ac(e) {
	return e.failed ? !0 : (e.children || []).some(ac);
}
function oc(e) {
	return e.timed_out ? !0 : (e.children || []).some(oc);
}
function sc(e) {
	if (e.duration && e.duration > 0) return e.duration;
	let t = 0;
	for (let n of e.children || []) t += sc(n);
	return t;
}
function cc(e) {
	return e.timed_out ? "timedout" : e.running ? "running" : e.pending ? "pending" : e.failed ? "failed" : e.warned ? "warned" : e.aborted ? "aborted" : e.skipped ? "skipped" : e.passed ? "passed" : null;
}
function lc(e) {
	let t = cc(e);
	if (t) return t;
	if (!e.children?.length) return null;
	let n = tc(e);
	return oc(e) ? "timedout" : n.failed > 0 ? "failed" : n.warned > 0 ? "warned" : n.aborted > 0 ? "aborted" : n.running > 0 ? "running" : n.pending > 0 ? "pending" : n.total > 0 && n.skipped === n.total ? "skipped" : "passed";
}
function uc(e) {
	if (e <= 0) return "";
	let t = e / 1e6;
	return t < 1e3 ? `${t.toFixed(0)}ms` : `${(t / 1e3).toFixed(1)}s`;
}
function dc(e, t) {
	return e ? t !== "go test" || e.endsWith("/") ? e : e.split("/").map((e, t) => t === 0 ? e.replace(/^Test/, "").replace(/([a-z0-9])([A-Z])/g, "$1 $2") : e.replace(/_/g, " ")).join(" / ") : "";
}
function fc(e) {
	let t = /* @__PURE__ */ new Set(), n = (e) => {
		e.framework && e.framework !== "task" && t.add(e.framework), (e.children || []).forEach(n);
	};
	return e.forEach(n), Array.from(t).sort();
}
function pc(e) {
	let { summary: t, ...n } = e;
	return n;
}
function mc(e, t, n) {
	let r = cc(e);
	return r !== null && Ys(r, t) && Ys(e.framework, n);
}
function hc(e, t, n) {
	if (e.children && e.children.length > 0) {
		let r = e.children.map((e) => hc(e, t, n)).filter(Boolean);
		return r.length === 0 ? null : {
			...pc(e),
			children: r
		};
	}
	return mc(e, t, n) ? e : null;
}
function gc(e, t, n) {
	return t.size === 0 && n.size === 0 ? e : e.map((e) => hc(e, t, n)).filter(Boolean);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/copy.js
function _c(e) {
	return e.find((e) => "value" in e && e.primary === !0);
}
function vc(e) {
	return [...e.source ? [{
		label: "Full results",
		value: e.source
	}] : [], ...e.references];
}
var yc = {
	lines: 20,
	lineChars: 300
}, bc = /* @__PURE__ */ new Set([
	"stdout",
	"stderr",
	"output"
]);
function xc(e, t) {
	return t ? [{
		label: e,
		value: t
	}] : [];
}
function Sc(e, t, n) {
	return t ? [n ? {
		title: e,
		lang: n,
		body: t
	} : {
		title: e,
		body: t
	}] : [];
}
function Cc(e) {
	if (e.file) return e.line ? `${e.file}:${e.line}` : e.file;
}
function wc(e) {
	let t = e.failure_detail?.summary;
	return [e.message, t === e.message ? void 0 : t].filter(Boolean).join("\n");
}
function Tc(e) {
	let t = e.failure_detail;
	return t ? [
		t.matcher && `matcher: ${t.matcher}`,
		t.expected && `expected: ${t.expected}`,
		t.actual && `actual: ${t.actual}`,
		t.location && `at: ${t.location}`
	].filter(Boolean).join("\n") : "";
}
function Ec(e) {
	let t = e.duration ? uc(e.duration) : void 0;
	return {
		facts: [
			...xc("Result", lc(e) ?? void 0),
			...xc("Tool", e.framework),
			...xc("Location", Cc(e)),
			...xc("Work dir", e.work_dir),
			...xc("Duration", t)
		],
		brief: [
			...Sc("Error", wc(e)),
			...Sc("Expectation", Tc(e)),
			...Sc("Stack", e.failure_detail?.stack),
			...e.log ? Sc("output", e.log) : [...Sc("stdout", e.stdout), ...Sc("stderr", e.stderr)]
		],
		items: []
	};
}
function Dc(e, t) {
	let n = /* @__PURE__ */ new Set();
	return e.filter((e) => {
		let r = t(e);
		return !n.has(r) && (n.add(r), !0);
	});
}
function Oc(e) {
	let t = e.find((e) => e.source)?.source;
	return {
		...t ? { source: t } : {},
		facts: Dc(e.flatMap((e) => e.facts ?? []), (e) => e.label),
		brief: Dc(e.flatMap((e) => e.brief ?? []), (e) => e.title),
		items: Dc(e.flatMap((e) => e.items ?? []), (e) => e.label),
		references: Dc(e.flatMap((e) => e.references ?? []), (e) => `${e.label}\u0000${e.value}`)
	};
}
function kc(e) {
	let t = Math.max(0, ...(e.match(/`+/g) ?? []).map((e) => e.length));
	return "`".repeat(Math.max(3, t + 1));
}
function Ac(e) {
	return e.length > yc.lineChars ? `${e.slice(0, yc.lineChars)}… (${e.length - yc.lineChars} more chars)` : e;
}
function jc(e, t) {
	let n = e.body.split("\n"), r = bc.has(e.title), i = n.length <= yc.lines ? n : r ? n.slice(-yc.lines) : n.slice(0, yc.lines), a = i.map(Ac), o = n.length - i.length, s = a.some((e, t) => e !== i[t]);
	if (o === 0 && !s) return { body: e.body };
	let c = o > 0 ? `${o} ${r ? "earlier" : "more"} line${o === 1 ? "" : "s"} omitted` : "long lines shortened", l = e.source ?? t;
	return {
		body: a.join("\n"),
		note: `_… ${c}; full text in ${l ? `\`${l}\`` : "Copy full details"}_`
	};
}
function Mc(e, t, n, r = {}) {
	let i = [`# ${e.name}`];
	n.length > 0 && i.push("", ...n.map((e) => `- **${e.label}:** ${e.value}`));
	for (let e of t) {
		if (!e.body) continue;
		if (i.push("", `## ${e.title}`, ""), e.markdown) {
			i.push(e.body);
			continue;
		}
		let { body: t, note: n } = r.full ? { body: e.body } : jc(e, r.source), a = kc(t);
		i.push(`${a}${e.lang ?? ""}`, t, a), n && i.push(n);
	}
	return i.join("\n");
}
function Nc(e, t, { full: n = !1 } = {}) {
	let r = Ec(e), i = Oc([
		{
			facts: r.facts,
			brief: r.brief.filter((e) => !bc.has(e.title))
		},
		t,
		{ brief: r.brief.filter((e) => bc.has(e.title)) }
	]);
	return Mc(e, i.brief, [...i.facts, ...vc(i)], {
		full: n,
		...i.source ? { source: i.source } : {}
	});
}
function Pc(e) {
	let { children: t, ...n } = e;
	return JSON.stringify(n, null, 2);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/attempts.js
function Fc(e) {
	return e.timed_out ? "timedout" : e.failed ? "failed" : e.skipped ? "skipped" : e.passed ? "passed" : e.pending ? "pending" : "running";
}
function Ic(e) {
	let t = Fc(e);
	return t === "running" || t === "pending";
}
function Lc(e, t, n) {
	let { passed: r, failed: i, skipped: a, warned: o, aborted: s, pending: c, running: l, timed_out: u, failure_detail: d, message: f, stdout: p, stderr: m, log: h, duration: g, ..._ } = e, v = Fc(t);
	return {
		..._,
		...v === "timedout" ? { timed_out: !0 } : {},
		...v === "failed" ? { failed: !0 } : {},
		...v === "skipped" ? { skipped: !0 } : {},
		...v === "passed" ? { passed: !0 } : {},
		...v === "pending" ? { pending: !0 } : {},
		...v === "running" ? { running: !0 } : {},
		...t.message === void 0 ? {} : { message: t.message },
		...t.stdout === void 0 ? {} : { stdout: t.stdout },
		...t.stderr === void 0 ? {} : { stderr: t.stderr },
		...t.log === void 0 ? {} : { log: t.log },
		...t.duration === void 0 ? {} : { duration: t.duration },
		...t.command === void 0 ? {} : { command: t.command },
		...n && d ? { failure_detail: d } : {},
		attempts: [t]
	};
}
function Rc(e) {
	let t = e.attempts ?? [];
	return t.map((n, r) => ({
		id: r + 1,
		status: Fc(n),
		...n.duration !== void 0 && n.duration > 0 ? { durationMs: n.duration / 1e6 } : {},
		node: Lc(e, n, r === t.length - 1)
	}));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/adapter.js
var zc = class {
	adapters;
	constructor(e = []) {
		this.adapters = e;
	}
	firstWith(e, t, n) {
		for (let r of this.adapters) if (n(r) && r.match(e, t)) return r;
		return null;
	}
	resolveDetail(e, t) {
		return this.firstWith(e, t, (e) => !!e.renderDetail);
	}
	resolveRowLeading(e, t) {
		return this.firstWith(e, t, (e) => !!e.renderRowLeading);
	}
	resolveRowLabel(e, t) {
		return this.firstWith(e, t, (e) => !!e.rowLabel)?.rowLabel?.({
			node: e,
			runner: t
		});
	}
	resolveFrameworkBadge(e, t) {
		return this.firstWith(e, t, (e) => !!e.frameworkBadge)?.frameworkBadge?.({
			node: e,
			runner: t
		}) ?? null;
	}
	resolveFrameworkIcon(e, t) {
		return this.firstWith(e, t, (e) => !!e.renderFrameworkIcon);
	}
	resolveActions(e, t) {
		return this.firstWith(e, t, (e) => !!e.nodeActions);
	}
	resolveTreeChildren(e, t) {
		let n = this.firstWith(e, t, (e) => !!e.treeChildren);
		return n?.treeChildren ? n.treeChildren({
			node: e,
			runner: t
		}) : e.children;
	}
	resolveAttempts(e, t) {
		let n = this.firstWith(e, t, (e) => !!e.detailAttempts)?.detailAttempts?.({
			node: e,
			runner: t
		});
		return n && n.length > 0 ? n : Rc(e);
	}
	resolveTabs(e, t) {
		let n = {
			node: e,
			runner: t
		}, r = /* @__PURE__ */ new Set(), i = [];
		for (let a of this.adapters) if (a.detailTabs && a.match(e, t)) for (let e of a.detailTabs(n)) r.has(e.id) || (r.add(e.id), i.push(e));
		return i;
	}
	resolveCopy(e, t) {
		let n = {
			node: e,
			runner: t
		};
		return Oc(this.adapters.flatMap((r) => r.copy && r.match(e, t) ? [r.copy(n)] : []));
	}
	ownsScroll(e, t) {
		let n = this.resolveDetail(e, t);
		return n?.ownsScroll ? n.ownsScroll({
			node: e,
			runner: t
		}) : !1;
	}
};
function Bc(e = []) {
	return new zc(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/context.js
var Vc = (0, R.createContext)(null), Hc = Vc.Provider;
function W() {
	let e = (0, R.useContext)(Vc);
	if (!e) throw Error("useTestRunner must be used within a <TestRunner> / TestRunnerProvider");
	return e;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/hooks/use-resource-clock.js
function Uc(e) {
	let [t, n] = (0, R.useState)(Date.now);
	return (0, R.useEffect)(() => {
		if (!e) return;
		let t = setInterval(() => n(Date.now()), 1e3);
		return () => clearInterval(t);
	}, [e]), t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ElapsedDuration.js
function Wc({ startedAt: e, finishedAt: t, format: n = et, fallback: r = null, className: i }) {
	let a = Uc(!!e && !t), o = Qe(e, t, a);
	return o === void 0 ? /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: r }) : /* @__PURE__ */ (0, z.jsx)("span", {
		className: M("tabular-nums", i),
		children: n(o)
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/marks.js
var Gc = Object.fromEntries(rc.map((e) => [e.key, e.label])), Kc = "text-red-600 dark:text-red-400", qc = "text-amber-600 dark:text-amber-400", Jc = {
	failed: {
		icon: Rt,
		label: Gc.failed,
		className: Kc
	},
	errored: {
		icon: ue,
		label: "Could not run",
		className: Kc
	},
	timedout: {
		icon: Ft,
		label: Gc.timedout,
		className: qc
	},
	warned: {
		icon: E,
		label: Gc.warned,
		className: qc
	},
	aborted: {
		icon: Vn,
		label: Gc.aborted,
		className: "text-muted-foreground"
	},
	passed: {
		icon: Vt,
		label: Gc.passed,
		className: "text-emerald-600 dark:text-emerald-400"
	},
	skipped: {
		icon: Bn,
		label: Gc.skipped,
		className: "text-slate-500"
	},
	pending: {
		icon: ne,
		label: Gc.pending,
		className: "text-slate-400 dark:text-slate-500"
	},
	running: {
		icon: re,
		label: Gc.running,
		className: "text-blue-600 dark:text-blue-400",
		spin: !0
	}
}, Yc = {
	error: {
		...Jc.failed,
		label: "Error"
	},
	warning: {
		...Jc.warned,
		label: "Warning"
	},
	info: {
		icon: jt,
		label: "Info",
		className: "text-sky-600 dark:text-sky-400"
	}
}, Xc = "text-[#00add8]", Zc = "text-foreground", Qc = "text-muted-foreground", $c = {
	"go test": {
		icon: cr,
		label: "go test",
		kind: "test",
		className: Xc
	},
	ginkgo: {
		icon: cr,
		label: "Ginkgo",
		kind: "test",
		className: Xc
	},
	vitest: {
		icon: lr,
		label: "Vitest",
		kind: "test",
		className: "text-[#6e9f18]"
	},
	jest: {
		icon: ur,
		label: "Jest",
		kind: "test",
		className: "text-[#c21325] dark:text-[#e5576a]"
	},
	playwright: {
		icon: dr,
		label: "Playwright",
		kind: "test",
		className: "text-[#2ead33]"
	},
	fixture: {
		icon: _r,
		label: "Markdown fixture",
		kind: "test",
		className: Zc
	},
	task: {
		icon: Jt,
		label: "Task",
		kind: "runner",
		className: Qc
	},
	exec: {
		icon: Jt,
		label: "Command",
		kind: "fixture",
		className: Qc
	},
	test: {
		icon: nr,
		label: "Test step",
		kind: "fixture",
		className: Qc
	},
	lint: {
		icon: or,
		label: "Lint step",
		kind: "fixture",
		className: Qc
	},
	verify: {
		icon: Ut,
		label: "AI review",
		kind: "fixture",
		className: "text-violet-600 dark:text-violet-400"
	},
	query: {
		icon: Yn,
		label: "Query",
		kind: "fixture",
		className: Qc
	},
	services: {
		icon: _t,
		label: "Services",
		kind: "fixture",
		className: Qc
	},
	todo: {
		icon: yr,
		label: "TODO step",
		kind: "fixture",
		className: Qc
	},
	todo_prompt: {
		icon: Ht,
		label: "TODO prompt run",
		kind: "fixture",
		className: Qc
	},
	ai: {
		icon: Yt,
		label: "AI step",
		kind: "fixture",
		className: "text-violet-600 dark:text-violet-400"
	},
	browser: {
		icon: Gt,
		label: "Browser",
		kind: "fixture",
		className: Qc
	},
	"playwright-step": {
		icon: dr,
		label: "Playwright step",
		kind: "fixture",
		className: Qc
	},
	"agent-browser": {
		icon: sr,
		label: "Agent browser",
		kind: "fixture",
		className: Qc
	},
	criterion: {
		icon: qt,
		label: "Acceptance criterion",
		kind: "fixture",
		className: Qc
	},
	checklist: {
		icon: qt,
		label: "Acceptance criteria",
		kind: "fixture",
		className: Qc
	},
	"golangci-lint": {
		icon: cr,
		label: "golangci-lint",
		kind: "lint",
		className: Xc
	},
	eslint: {
		icon: fr,
		label: "ESLint",
		kind: "lint",
		className: "text-[#4b32c3] dark:text-[#8080f2]"
	},
	oxlint: {
		icon: pr,
		label: "oxlint",
		kind: "lint",
		className: "text-[#0891b2] dark:text-[#00f7f1]"
	},
	tsc: {
		icon: mr,
		label: "TypeScript compiler",
		kind: "lint",
		className: "text-[#3178c6]"
	},
	markdownlint: {
		icon: _r,
		label: "markdownlint",
		kind: "lint",
		className: Zc
	},
	vale: {
		icon: _r,
		label: "Vale (prose)",
		kind: "lint",
		className: Zc
	},
	pyright: {
		icon: hr,
		label: "Pyright",
		kind: "lint",
		className: "text-[#3776ab] dark:text-[#ffd43b]"
	},
	ruff: {
		icon: gr,
		label: "Ruff",
		kind: "lint",
		className: "text-[#261230] dark:text-[#d7ff64]"
	},
	betterleaks: {
		icon: In,
		label: "betterleaks (secrets)",
		kind: "lint",
		className: Qc
	},
	jscpd: {
		icon: at,
		label: "jscpd (duplicate code)",
		kind: "lint",
		className: Qc
	},
	reactdoctor: {
		icon: vr,
		label: "React Doctor",
		kind: "lint",
		className: "text-[#0e7490] dark:text-[#61dafb]"
	}
};
function el(e) {
	return e && $c[e] || null;
}
function tl(e) {
	if (typeof e != "object" || !e || Array.isArray(e)) return !1;
	let t = e.step;
	return typeof t == "object" && !!t && !Array.isArray(t);
}
function nl(e) {
	return e.framework === "playwright" && tl(e.detail) ? "playwright-step" : e.framework;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/MarkIcons.js
function rl({ mark: e, className: t }) {
	return /* @__PURE__ */ (0, z.jsx)(D, {
		icon: e.icon,
		title: e.label,
		className: M("shrink-0", e.className, "spin" in e && e.spin && "motion-safe:animate-spin", t)
	});
}
function il({ outcome: e, className: t }) {
	return /* @__PURE__ */ (0, z.jsx)(rl, {
		mark: Jc[e],
		className: t
	});
}
function al({ severity: e, className: t }) {
	return /* @__PURE__ */ (0, z.jsx)(rl, {
		mark: Yc[e],
		className: t
	});
}
function ol({ tool: e, className: t }) {
	let n = el(e);
	return n ? /* @__PURE__ */ (0, z.jsx)(rl, {
		mark: n,
		className: t
	}) : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestTreeNode.js
var sl = {
	failed: "text-red-600 dark:text-red-400",
	timedout: "text-amber-600 dark:text-amber-400",
	warned: "text-amber-600 dark:text-amber-400",
	aborted: "text-muted-foreground",
	running: "text-blue-600 dark:text-blue-400",
	skipped: "text-muted-foreground",
	pending: "text-muted-foreground",
	passed: "text-foreground"
}, cl = /* @__PURE__ */ new Set([
	"failed",
	"timedout",
	"warned",
	"aborted",
	"skipped"
]);
function ll({ node: e }) {
	let t = tc(e);
	return t.total === 0 || t.passed === t.total ? null : /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "flex shrink-0 items-center gap-1",
		children: [
			t.passed > 0 && /* @__PURE__ */ (0, z.jsx)(P, {
				tone: "success",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.passed
			}),
			t.failed > 0 && /* @__PURE__ */ (0, z.jsx)(P, {
				tone: "danger",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.failed
			}),
			t.warned > 0 && /* @__PURE__ */ (0, z.jsx)(P, {
				tone: "warning",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.warned
			}),
			t.timedout > 0 && /* @__PURE__ */ (0, z.jsx)(P, {
				tone: "danger",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.timedout
			}),
			t.aborted > 0 && /* @__PURE__ */ (0, z.jsx)(P, {
				tone: "neutral",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.aborted
			}),
			t.skipped > 0 && /* @__PURE__ */ (0, z.jsx)(P, {
				tone: "neutral",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.skipped
			}),
			t.running > 0 && /* @__PURE__ */ (0, z.jsx)(P, {
				tone: "info",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.running
			}),
			t.pending > 0 && /* @__PURE__ */ (0, z.jsx)(P, {
				tone: "neutral",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.pending
			})
		]
	});
}
function ul({ node: e, selected: t }) {
	let n = W(), r = (e.children?.length ?? 0) > 0, i = cc(e), a = n.adapters.resolveRowLeading(e, n), o = dl(e, i);
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		/* @__PURE__ */ (0, z.jsx)(fl, { node: e }),
		a?.renderRowLeading?.({
			node: e,
			runner: n
		}),
		/* @__PURE__ */ (0, z.jsx)("span", {
			className: M("min-w-0 truncate", t ? "font-semibold" : "font-medium", i && sl[i] || "text-foreground"),
			title: o || void 0,
			children: n.adapters.resolveRowLabel(e, n) ?? dc(e.name, e.framework)
		}),
		o ? /* @__PURE__ */ (0, z.jsx)("span", {
			className: "min-w-0 flex-1 shrink-[100] truncate text-xs text-muted-foreground",
			title: o,
			"data-row-message": "",
			children: o
		}) : /* @__PURE__ */ (0, z.jsx)("span", { className: "flex-1" }),
		/* @__PURE__ */ (0, z.jsx)(pl, { node: e }),
		/* @__PURE__ */ (0, z.jsx)(ml, {
			node: e,
			hasChildren: r
		}),
		r && /* @__PURE__ */ (0, z.jsx)(ll, { node: e }),
		/* @__PURE__ */ (0, z.jsx)(hl, { node: e })
	] });
}
function dl(e, t) {
	let n = e.framework === "task" && (t === "running" || t === "pending");
	return t && (cl.has(t) || n) ? (e.message ?? "").trim() : "";
}
function fl({ node: e }) {
	let t = W(), n = lc(e), r = t.adapters.resolveFrameworkIcon(e, t)?.renderFrameworkIcon?.({
		node: e,
		runner: t
	});
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [n ? /* @__PURE__ */ (0, z.jsx)(il, { outcome: n }) : /* @__PURE__ */ (0, z.jsx)(D, {
		icon: Un,
		className: "shrink-0 text-muted-foreground"
	}), r == null ? /* @__PURE__ */ (0, z.jsx)(ol, {
		tool: nl(e),
		className: "text-sm"
	}) : /* @__PURE__ */ (0, z.jsx)("span", {
		className: "flex shrink-0 items-center text-sm",
		children: r
	})] });
}
function pl({ node: e }) {
	let { progress: t } = e;
	return !t || !(t.total > 0 || t.phase) || e.passed || e.failed ? null : /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "flex min-w-0 items-center gap-1 text-xs text-blue-600 dark:text-blue-400",
		"data-row-progress": "",
		children: [t.phase && /* @__PURE__ */ (0, z.jsx)("span", {
			className: "truncate",
			title: t.phase,
			children: t.phase
		}), t.total > 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "shrink-0 tabular-nums",
			children: [
				t.done,
				"/",
				t.total
			]
		})]
	});
}
function ml({ node: e, hasChildren: t }) {
	let n = e.duration || (t ? sc(e) : 0);
	return e.running && e.started && !e.duration ? /* @__PURE__ */ (0, z.jsx)(Wc, {
		startedAt: e.started,
		finishedAt: void 0,
		format: (e) => uc(e * 1e6),
		className: "shrink-0 text-xs text-muted-foreground"
	}) : n > 0 ? /* @__PURE__ */ (0, z.jsx)("span", {
		className: "shrink-0 text-xs text-muted-foreground",
		children: uc(n)
	}) : null;
}
function hl({ node: e }) {
	let t = W(), n = !!t.onRerun && e.framework !== "task" && !e.running, r = !!t.onStop && !!e.can_stop && !!e.task_id;
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [r && /* @__PURE__ */ (0, z.jsx)(Oe, {
		icon: Mt,
		label: "Stop",
		disabled: t.busy.stop,
		onClick: (n) => {
			n.stopPropagation(), t.onStop(e);
		}
	}), n && /* @__PURE__ */ (0, z.jsx)(Oe, {
		icon: tr,
		label: "Rerun",
		disabled: t.busy.rerun,
		onClick: (n) => {
			n.stopPropagation(), t.onRerun(e);
		}
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestTree.js
var gl = (() => {
	let e = /* @__PURE__ */ new WeakMap(), t = 0;
	return (n) => {
		if (n.route_path) return n.route_path;
		let r = e.get(n);
		return r || (r = `tn-${t++}-${n.name}`, e.set(n, r)), r;
	};
})();
function _l({ className: e, actions: t }) {
	let n = W();
	return /* @__PURE__ */ (0, z.jsx)(Ge, {
		className: M("min-h-0", e),
		roots: n.tests,
		getKey: gl,
		getChildren: (e) => n.adapters.resolveTreeChildren(e, n),
		selected: n.selected,
		onSelect: (e) => n.onSelect(e === n.selected ? null : e),
		expandAll: n.expandAll,
		onExpandAllChange: n.onExpandAllChange,
		defaultOpen: (e, t) => t < 1 || ac(e),
		...n.collapseOnPass ? { collapseWhen: (e) => n.collapseOnPass(e) && cc(e) === "passed" } : {},
		showSearch: !0,
		searchLabel: "Filter tests",
		getSearchText: (e) => `${e.name} ${e.framework ?? ""}`,
		renderRow: ({ node: e, selected: t }) => /* @__PURE__ */ (0, z.jsx)(ul, {
			node: e,
			selected: t
		}),
		rowClass: (e, t) => M("hover:bg-accent", cc(e) === "running" && "border-l-2 border-primary bg-primary/10 font-semibold hover:bg-primary/15", t && "border-l-2 border-primary bg-primary/20"),
		actions: t
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/paths.js
function vl(e) {
	return e.replace(/\\/g, "/").replace(/\/+/g, "/").replace(/\/$/, "");
}
function yl(e, t) {
	if (!e) return;
	let n = vl(e);
	if (!t) return n;
	let r = vl(t).replace(/\/?$/, "/");
	return n.startsWith(r) ? n.slice(r.length) : n;
}
function bl(e) {
	let t = vl(e).split("/").filter(Boolean);
	return t.length >= 3 && t[0] === ".shell" && t[1] === "checkout" ? [`${t[0]}/${t[1]}/${t[2]}`, ...t.slice(3)] : t;
}
function xl(e) {
	let t = vl(e).split("/").filter(Boolean);
	return t.length >= 2 ? `${t[t.length - 2]}/${t[t.length - 1]}` : t.length === 1 ? t[0] : vl(e);
}
function Sl(e, t, n) {
	return !e || !n || !t ? e : `${xl(t)}/${e}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/detailTabContext.js
var Cl = (0, R.createContext)(null), wl = Cl.Provider;
function Tl() {
	return (0, R.useContext)(Cl);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/jvm-stacktrace.js
var El = /^"(?<name>[^"]*)"(?<rest>.*)$/, Dl = /^\s*java\.lang\.Thread\.State:\s+(?<state>[A-Z_]+)(?:\s+\((?<sub>[^)]+)\))?/, Ol = /^\s*at\s+(?<fn>[^\s(]+)\((?<src>[^)]+)\)\s*$/, kl = /^(?<file>[^:]+):(?<line>\d+)$/, Al = /^\s*-\s+(?<kind>locked|waiting on|waiting to lock|parking to wait for)\b(?<rest>.*)$/;
function jl(e) {
	let t = e.trim();
	if (!t) return [];
	let n = Ml(t), r = [];
	for (let e of n) {
		let t = Nl(e);
		t && r.push(t);
	}
	return r;
}
function Ml(e) {
	let t = [], n = [], r = e.split("\n");
	for (let e of r) {
		let r = e.replace(/\r$/, "");
		r.startsWith("\"") && n.length > 0 ? (t.push(n.join("\n")), n = [r]) : n.push(r);
	}
	return n.length > 0 && t.push(n.join("\n")), t;
}
function Nl(e) {
	let t = e.split("\n"), n = t[0]?.trim() ?? "", r = El.exec(n);
	if (!r?.groups) return null;
	let i = r.groups.name;
	if (!i) return null;
	let a = r.groups.rest ?? "", o = /#(\d+)\b/.exec(a), s = /\bprio=(\d+)/.exec(a), c = /\bnid=(0x[0-9a-f]+)/i.exec(a), l = /\bdaemon\b/.test(a), u = Pl(a) ?? "", d = Vl(u), f = [];
	for (let e = 1; e < t.length; e++) {
		let n = t[e];
		if (n == null || !n.trim()) continue;
		let r = Dl.exec(n);
		if (r?.groups) {
			let e = r.groups.state;
			if (!e) continue;
			let t = r.groups.sub;
			u = t ? `${e} (${t})` : e, d = Vl(e);
			continue;
		}
		let i = Ol.exec(n);
		if (i?.groups) {
			let e = i.groups.fn, t = i.groups.src;
			if (!e || !t) continue;
			let n = {
				functionName: e,
				displayName: Wl(e),
				kind: "frame",
				runtime: Hl(e),
				nativeMethod: t === "Native Method",
				...Ul(e)
			}, r = kl.exec(t);
			r?.groups?.file && r.groups.line ? (n.file = r.groups.file, n.line = Number(r.groups.line), n.location = `${n.file}:${n.line}`) : n.location = t === "Native Method" ? "Native Method" : t, f.push(n);
			continue;
		}
		let a = Al.exec(n);
		if (a?.groups?.kind) {
			let e = a.groups.kind, t = zl(e);
			f.push({
				functionName: e,
				displayName: e,
				kind: t,
				runtime: !1,
				nativeMethod: !1,
				annotationText: (a.groups.rest ?? "").trim()
			});
		}
	}
	let p = f.filter((e) => e.kind === "frame" && !e.runtime).length, m = f.find((e) => e.kind === "frame")?.functionName, h = [n, ...f.map((e) => `${e.functionName} ${e.location ?? ""} ${e.annotationText ?? ""}`)].join("\n").toLowerCase();
	return {
		id: o ? Number(o[1]) : Rl(i, a),
		name: i,
		state: d || "unknown",
		rawState: u || "",
		daemon: l,
		frames: f,
		raw: e,
		userFrameCount: p,
		searchText: h,
		...c?.[1] === void 0 ? {} : { nid: c[1] },
		...s?.[1] === void 0 ? {} : { priority: Number(s[1]) },
		...m === void 0 ? {} : { topFunction: m }
	};
}
function Pl(e) {
	let t = e.toLowerCase(), n = t.indexOf("nid=0x");
	if (n === -1) return;
	let r = n + 6, i = r;
	for (; Fl(e[r]);) r++;
	if (r === i || !Ll(e[r])) return;
	for (; Ll(e[r]);) r++;
	let a = e.length;
	for (; a > r && Ll(e[a - 1]);) a--;
	if (e[a - 1] === "]") {
		let n = t.lastIndexOf("[0x", a - 1);
		if (n > r && Il(e, n + 3, a - 1) && Ll(e[n - 1])) for (a = n; a > r && Ll(e[a - 1]);) a--;
	}
	return e.slice(r, a) || void 0;
}
function Fl(e) {
	if (e === void 0) return !1;
	let t = e.toLowerCase().charCodeAt(0);
	return t >= 48 && t <= 57 || t >= 97 && t <= 102;
}
function Il(e, t, n) {
	if (t >= n) return !1;
	for (let r = t; r < n; r++) if (!Fl(e[r])) return !1;
	return !0;
}
function Ll(e) {
	return e !== void 0 && e.trim() === "";
}
function Rl(e, t) {
	let n = /\btid=(0x[0-9a-f]+)/i.exec(t);
	if (n?.[1]) {
		let e = n[1].slice(2), t = Number.parseInt(e.slice(-8), 16);
		if (Number.isFinite(t)) return t;
	}
	let r = 0;
	for (let t = 0; t < e.length; t++) r = r * 31 + e.charCodeAt(t) | 0;
	return Math.abs(r);
}
function zl(e) {
	switch (e) {
		case "locked": return "locked";
		case "waiting on": return "waiting_on";
		case "waiting to lock": return "waiting_to_lock";
		case "parking to wait for": return "parking";
		default: return "frame";
	}
}
function Bl(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) t.set(n.state, (t.get(n.state) ?? 0) + 1);
	return t;
}
function Vl(e) {
	if (!e) return "";
	let t = e.trim().toUpperCase();
	if (t.startsWith("RUNNABLE")) return "runnable";
	if (t.startsWith("TIMED_WAITING")) return "timed_waiting";
	if (t.startsWith("WAITING")) return "waiting";
	if (t.startsWith("BLOCKED")) return "blocked";
	if (t.startsWith("NEW")) return "new";
	if (t.startsWith("TERMINATED")) return "terminated";
	let n = e.trim().toLowerCase();
	return n.includes("runnable") ? "runnable" : n.includes("waiting on condition") || n.includes("sleeping") ? "timed_waiting" : n.includes("waiting") ? "waiting" : n.includes("blocked") ? "blocked" : n.split(/\s+/)[0] ?? "";
}
function Hl(e) {
	return Di(e);
}
function Ul(e) {
	let t = e.lastIndexOf(".");
	return t <= 0 ? {} : {
		class: e.slice(0, t),
		method: e.slice(t + 1)
	};
}
function Wl(e) {
	let t = e.lastIndexOf(".");
	return t <= 0 ? e : Oi(e.slice(0, t), e.slice(t + 1));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/stacktrace.js
function Gl(e) {
	let t = e.trim();
	return t ? /^"[^"]*"[^\n]*\b(prio=|tid=|nid=)/m.test(t) ? "jvm" : /^goroutine\s+\d+\s+\[[^\]]+\]:/m.test(t) ? "go" : "unknown" : "unknown";
}
function Kl(e) {
	let t = Gl(e);
	return t === "jvm" ? {
		format: "jvm",
		threads: jl(e)
	} : t === "go" ? {
		format: "go",
		goroutines: Ql(e)
	} : {
		format: "unknown",
		goroutines: [],
		threads: []
	};
}
function ql(e) {
	return e.format === "jvm" ? Bl(e.threads) : e.format === "go" ? tu(e.goroutines) : /* @__PURE__ */ new Map();
}
var Jl = /^goroutine\s+(\d+)\s+\[(.+?)\]:$/, Yl = /^\/usr\/local\/go[\d.]+\/src\//, Xl = /^.*?\/go\/src\//, Zl = /^.*?\/go\/pkg\/mod\//;
function Ql(e) {
	let t = e.trim();
	if (!t) return [];
	let n = su(t), r = [];
	for (let e of n) {
		let t = e.split("\n").map((e) => e.replace(/\r$/, "")), n = t[0]?.trim(), i = Jl.exec(n || "");
		if (!i) continue;
		let a = Number(i[1] ?? 0), o = i[2] ?? "", s = nu(o), c = [];
		for (let e = 1; e < t.length; e++) {
			let n = t[e];
			if (n == null) continue;
			let r = n.trim();
			if (!r) continue;
			let i = iu(r), a = c[c.length - 1];
			if (i && a && !a.file) {
				a.file = i.file, a.line = i.line;
				continue;
			}
			let o = r.startsWith("created by ") ? "created_by" : "frame", s = o === "created_by" ? r.slice(11) : r;
			c.push({
				functionName: s,
				displayName: cu(s),
				kind: o,
				runtime: ru(s)
			});
		}
		for (let e of c) e.file && (e.file = uu(e.file), e.location = `${e.file}${e.line ? `:${e.line}` : ""}`);
		let l = c.find((e) => e.kind === "frame")?.functionName;
		r.push({
			id: a,
			state: s,
			rawState: o,
			frames: c,
			raw: e,
			userFrameCount: c.filter((e) => !e.runtime && e.kind === "frame").length,
			searchText: `${n}\n${c.map((e) => `${e.functionName} ${e.file || ""}`).join("\n")}`.toLowerCase(),
			...l === void 0 ? {} : { topFunction: l }
		});
	}
	return r;
}
function $l(e, t) {
	let n = e.file ? uu(e.file) : void 0;
	return {
		functionName: e.func,
		displayName: lu(e.func),
		kind: t,
		runtime: ru(e.func),
		...n ? {
			file: n,
			line: e.line,
			location: `${n}${e.line ? `:${e.line}` : ""}`
		} : {}
	};
}
function eu(e) {
	return e.map((e) => {
		if (e.format !== "go" || e.error || e.goroutineId === void 0) throw Error(`stack record ${e.checkpointId}/${e.key} is not a Go goroutine record (format "${e.format}"${e.error ? `, error "${e.error}"` : ""})`);
		let t = [...(e.frames ?? []).map((e) => $l(e, "frame")), ...e.createdBy ? [$l(e.createdBy, "created_by")] : []], n = e.state ?? "", r = [
			n,
			...e.waitMinutes ? [`${e.waitMinutes} minutes`] : [],
			...e.lockedToThread ? ["locked to thread"] : []
		].join(", "), i = t.find((e) => e.kind === "frame")?.functionName;
		return {
			id: e.goroutineId,
			state: nu(n),
			rawState: r,
			frames: t,
			raw: e.raw,
			userFrameCount: t.filter((e) => !e.runtime && e.kind === "frame").length,
			searchText: `goroutine ${e.goroutineId} [${r}]\n${t.map((e) => `${e.functionName} ${e.file || ""}`).join("\n")}`.toLowerCase(),
			...i === void 0 ? {} : { topFunction: i }
		};
	});
}
function tu(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) t.set(n.state, (t.get(n.state) || 0) + 1);
	return t;
}
function nu(e) {
	return (e.split(",")[0] ?? "").trim().toLowerCase();
}
function ru(e) {
	return e.startsWith("runtime.") || e.startsWith("runtime/") || e.startsWith("internal/") || e.startsWith("runtime/internal/") || e.startsWith("syscall.") || e.startsWith("reflect.");
}
function iu(e) {
	let t = e.lastIndexOf(":");
	if (t <= 0) return;
	let n = t + 1, r = n;
	for (; n < e.length && au(e[n] ?? "");) n++;
	if (n === r) return;
	let i = n;
	if (n < e.length) {
		let t = n;
		for (; n < e.length && (e[n] ?? "").trim() === "";) n++;
		if (n === t || e.slice(n, n + 3).toLowerCase() !== "+0x") return;
		n += 3;
		let r = n;
		for (; n < e.length && ou(e[n] ?? "");) n++;
		if (n === r || n !== e.length) return;
	}
	return {
		file: e.slice(0, t),
		line: Number(e.slice(r, i))
	};
}
function au(e) {
	return e >= "0" && e <= "9";
}
function ou(e) {
	let t = e.toLowerCase();
	return au(e) || t >= "a" && t <= "f";
}
function su(e) {
	let t = [], n = [];
	for (let r of e.split("\n")) r.trim() ? n.push(r) : n.length > 0 && (t.push(n.join("\n")), n = []);
	return n.length > 0 && t.push(n.join("\n")), t;
}
function cu(e) {
	let t = e.trim(), n = t.indexOf("(");
	return n !== -1 && (t = t.slice(0, n)), lu(t);
}
function lu(e) {
	return e.replace(/^((?:[^./\s]+\/)+)([^./\s]+)\./, "$2.");
}
function uu(e) {
	return e.replace(Yl, "").replace(Xl, "").replace(Zl, "");
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/state-styles.js
function du(e) {
	return e.includes("running") ? "bg-green-50 text-green-700 dark:bg-green-500/20 dark:text-green-300" : e.includes("chan") || e.includes("wait") ? "bg-blue-50 text-blue-700 dark:bg-blue-500/20 dark:text-blue-300" : e.includes("sleep") ? "bg-amber-50 text-amber-700 dark:bg-amber-500/20 dark:text-amber-300" : e.includes("select") ? "bg-violet-50 text-violet-700 dark:bg-violet-500/20 dark:text-violet-300" : "bg-muted text-muted-foreground";
}
function fu(e) {
	return e.includes("running") ? "bg-green-500" : e.includes("chan") || e.includes("wait") ? "bg-blue-500" : e.includes("sleep") ? "bg-amber-500" : e.includes("select") ? "bg-violet-500" : "bg-muted-foreground/40";
}
function pu(e) {
	switch (e.toLowerCase()) {
		case "runnable": return "bg-green-50 text-green-700 dark:bg-green-500/20 dark:text-green-300";
		case "blocked": return "bg-red-50 text-red-700 dark:bg-red-500/20 dark:text-red-300";
		case "waiting":
		case "timed_waiting": return "bg-blue-50 text-blue-700 dark:bg-blue-500/20 dark:text-blue-300";
		case "new": return "bg-amber-50 text-amber-700 dark:bg-amber-500/20 dark:text-amber-300";
		case "terminated": return "bg-muted text-muted-foreground";
		default: return "bg-muted text-muted-foreground";
	}
}
function mu(e) {
	switch (e.toLowerCase()) {
		case "runnable": return "bg-green-500";
		case "blocked": return "bg-red-500";
		case "waiting":
		case "timed_waiting": return "bg-blue-500";
		case "new": return "bg-amber-500";
		case "terminated": return "bg-muted-foreground/40";
		default: return "bg-muted-foreground/40";
	}
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/GoroutineCard.js
function hu({ goroutine: e, search: t, hideRuntimeOnly: n }) {
	let r = n ? e.frames.filter((e) => !e.runtime || e.kind === "created_by") : e.frames, i = e.state === "running" || !!t;
	return /* @__PURE__ */ (0, z.jsxs)("details", {
		className: "border-0 bg-transparent",
		open: i,
		children: [/* @__PURE__ */ (0, z.jsx)("summary", {
			className: "cursor-pointer list-none px-0 py-1",
			children: /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex items-center gap-2 flex-wrap",
				children: [
					/* @__PURE__ */ (0, z.jsxs)("span", {
						className: "font-mono text-xs font-semibold text-foreground",
						children: ["g", e.id]
					}),
					/* @__PURE__ */ (0, z.jsxs)("span", {
						className: `inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] ${du(e.state)}`,
						children: [/* @__PURE__ */ (0, z.jsx)("span", { className: `h-2 w-2 rounded-full ${fu(e.state)}` }), e.rawState]
					}),
					/* @__PURE__ */ (0, z.jsxs)("span", {
						className: "text-[11px] text-muted-foreground",
						children: [r.length, "f"]
					}),
					e.userFrameCount > 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
						className: "text-[11px] text-muted-foreground",
						children: [e.userFrameCount, "u"]
					}),
					e.topFunction && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "truncate text-[11px] text-muted-foreground",
						children: e.topFunction
					})
				]
			})
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "pl-3 py-1 space-y-0.5",
			children: r.map((t, n) => /* @__PURE__ */ (0, z.jsx)(gu, { frame: t }, `${e.id}-${n}`))
		})]
	});
}
function gu({ frame: e }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: e.runtime ? "text-muted-foreground" : "text-foreground",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-start gap-1.5",
			children: [/* @__PURE__ */ (0, z.jsx)(D, {
				icon: e.kind === "created_by" ? En : e.runtime ? o : n,
				className: "shrink-0 mt-0.5 text-[11px]"
			}), /* @__PURE__ */ (0, z.jsx)("div", {
				className: "min-w-0",
				children: /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "break-all font-mono text-[11px] font-semibold leading-4",
					children: [e.displayName, e.location && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "ml-2 text-[10px] font-normal opacity-80",
						children: e.location
					})]
				})
			})]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/JvmStackTrace.js
function _u({ frames: e, hideRuntimeOnly: t = !1, className: n, resolveSource: r, frameActions: i }) {
	let a = t ? e.filter((e) => e.kind !== "frame" || !e.runtime) : e;
	return a.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)("div", {
		className: n,
		children: a.map((e, t) => {
			let n = r?.(e), { line: a, ...o } = n ?? {}, s = n ? {
				...e,
				...o
			} : e;
			return /* @__PURE__ */ (0, z.jsx)(Li, {
				frame: s,
				index: t,
				...i ? { frameActions: i } : {}
			}, `${e.functionName}-${t}`);
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/ThreadCard.js
function vu({ thread: e, search: t, hideRuntimeOnly: n, resolveSource: r, frameActions: i }) {
	let a = n ? e.frames.filter((e) => e.kind !== "frame" || !e.runtime) : e.frames, o = e.state === "runnable" || e.state === "blocked" || !!t;
	return /* @__PURE__ */ (0, z.jsxs)("details", {
		className: "border-0 bg-transparent",
		open: o,
		children: [/* @__PURE__ */ (0, z.jsx)("summary", {
			className: "cursor-pointer list-none px-0 py-1",
			children: /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex items-center gap-2 flex-wrap",
				children: [
					/* @__PURE__ */ (0, z.jsxs)("span", {
						className: "font-mono text-xs font-semibold text-foreground",
						children: ["#", e.id]
					}),
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "truncate font-mono text-xs text-foreground",
						children: e.name
					}),
					/* @__PURE__ */ (0, z.jsxs)("span", {
						className: `inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] ${pu(e.state)}`,
						children: [/* @__PURE__ */ (0, z.jsx)("span", { className: `h-2 w-2 rounded-full ${mu(e.state)}` }), e.rawState || e.state]
					}),
					e.daemon && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "rounded-full bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground",
						children: "daemon"
					}),
					/* @__PURE__ */ (0, z.jsxs)("span", {
						className: "text-[11px] text-muted-foreground",
						children: [a.length, "f"]
					}),
					e.userFrameCount > 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
						className: "text-[11px] text-muted-foreground",
						children: [e.userFrameCount, "u"]
					}),
					e.topFunction && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "truncate text-[11px] text-muted-foreground",
						children: e.topFunction
					})
				]
			})
		}), /* @__PURE__ */ (0, z.jsx)(_u, {
			frames: a,
			className: "space-y-0.5 py-1 pl-3",
			...r ? { resolveSource: r } : {},
			...i ? { frameActions: i } : {}
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/ThreadStateFilterChips.js
function yu({ counts: e, selected: t, onToggle: n, dot: r, className: i }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: M("flex flex-wrap items-center gap-1", i),
		children: Array.from(e.entries()).sort((e, t) => t[1] - e[1]).map(([e, i]) => {
			let a = t.has(e);
			return /* @__PURE__ */ (0, z.jsxs)("button", {
				type: "button",
				"aria-pressed": a,
				className: `inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] transition-colors ${a ? "border-primary bg-primary/10 text-primary" : "border-border bg-muted/50 text-muted-foreground hover:bg-background"}`,
				onClick: () => n(e),
				children: [
					/* @__PURE__ */ (0, z.jsx)("span", { className: `h-2 w-2 rounded-full ${r(e)}` }),
					e,
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "text-[10px] opacity-70",
						children: i
					})
				]
			}, e);
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/StackDumpView.js
var bu = "10rem", xu = {
	format: "unknown",
	goroutines: [],
	threads: []
};
function Su(e) {
	let t = e.filter((e) => e.error), n = e.filter((e) => !e.error), r = n.filter((e) => e.format === "go"), i = n.filter((e) => e.format === "native");
	if (r.length + i.length !== n.length) {
		let e = n.find((e) => e.format !== "go" && e.format !== "native");
		throw Error(`stack record ${e?.checkpointId} has unknown format "${e?.format}"; expected "go" or "native"`);
	}
	if (r.length > 0 && i.length > 0) throw Error("a stack dump cannot mix Go and native records; pass the records of one checkpoint and one process");
	let a = e[0];
	return {
		parsed: r.length > 0 ? {
			format: "go",
			goroutines: eu(r)
		} : xu,
		text: i.map((e) => e.raw).join("\n"),
		...t.length > 0 ? { error: t.map((e) => e.error).join("\n") } : {},
		...a ? {
			collectedAt: a.takenAt,
			reason: a.reason
		} : {}
	};
}
function Cu(e, t) {
	if (t) return Su(t);
	if (e === void 0) throw Error("StackDumpView needs either text or records");
	return {
		parsed: Kl(e),
		text: e
	};
}
function wu(e) {
	return e.format === "jvm" ? e.threads : e.format === "go" ? e.goroutines : [];
}
function Tu(e) {
	return e.format === "jvm" ? "threads" : e.format === "go" ? "goroutines" : "frames";
}
function Eu(e, t) {
	return e.format === "jvm" ? mu(t) : fu(t);
}
function Du({ status: e }) {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: `rounded-full px-2 py-0.5 ${e === "ready" ? "bg-green-100 text-green-700 dark:bg-green-500/20 dark:text-green-300" : e === "unsupported" ? "bg-yellow-100 text-yellow-700 dark:bg-yellow-500/20 dark:text-yellow-300" : "bg-red-100 text-red-700 dark:bg-red-500/20 dark:text-red-300"}`,
		children: e
	});
}
function Ou({ text: e, records: t, error: n, status: r, collectedAt: i, reason: a, singleItem: o = !1, frameActions: s, resolveSource: c, headerActions: l }) {
	let [u, d] = (0, R.useState)(""), [f, p] = (0, R.useState)(/* @__PURE__ */ new Set()), [m, h] = (0, R.useState)(!0), g = (0, R.useMemo)(() => Cu(e, t), [e, t]), { parsed: _, text: v } = g, y = n ?? g.error, b = i ?? g.collectedAt, x = a ?? g.reason, S = t ? `${t[0]?.checkpointId}|${t.length}` : e, C = (0, R.useMemo)(() => ql(_), [_]), w = (0, R.useMemo)(() => wu(_), [_]), T = (0, R.useMemo)(() => {
		if (o) return w;
		let e = u.trim().toLowerCase();
		return w.filter((t) => !(f.size > 0 && !f.has(t.state) || m && t.userFrameCount === 0 || e && !t.searchText.includes(e)));
	}, [
		w,
		u,
		f,
		m,
		o
	]);
	(0, R.useEffect)(() => {
		d(""), p(/* @__PURE__ */ new Set()), h(!0);
	}, [S]);
	let E = w.length, O = Tu(_);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex h-full min-h-0 flex-col",
		"data-stack-format": _.format,
		children: [
			!o && /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "space-y-density-2 px-1 py-1.5",
				children: [/* @__PURE__ */ (0, z.jsxs)("div", {
					className: "flex flex-wrap items-center justify-between gap-density-2 text-[11px] text-muted-foreground",
					children: [/* @__PURE__ */ (0, z.jsxs)("div", {
						className: "flex flex-wrap items-center gap-density-2",
						children: [
							r ? /* @__PURE__ */ (0, z.jsx)(Du, { status: r }) : null,
							b ? /* @__PURE__ */ (0, z.jsx)("span", { children: new Date(b).toLocaleString() }) : null,
							x ? /* @__PURE__ */ (0, z.jsx)("span", {
								"data-stack-reason": "",
								children: x
							}) : null,
							E > 0 && /* @__PURE__ */ (0, z.jsxs)("span", { children: [
								T.length,
								" / ",
								E,
								" ",
								O
							] })
						]
					}), l]
				}), E > 0 && /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)("div", {
					className: "flex flex-wrap items-center gap-1.5",
					children: [
						/* @__PURE__ */ (0, z.jsxs)("div", {
							className: "relative min-w-[14rem] flex-1",
							children: [/* @__PURE__ */ (0, z.jsx)(D, {
								icon: Ye,
								className: "absolute left-2 top-1/2 -translate-y-1/2 text-xs text-muted-foreground"
							}), /* @__PURE__ */ (0, z.jsx)("input", {
								className: "w-full rounded-md border border-border bg-muted/50 py-1 pl-7 pr-2 text-xs outline-none focus:border-primary focus:bg-background",
								"aria-label": `Filter ${O}`,
								placeholder: _.format === "jvm" ? "Filter by thread name, function, or file" : "Filter by goroutine id, function, or file",
								value: u,
								onChange: (e) => d(e.target.value)
							})]
						}),
						/* @__PURE__ */ (0, z.jsxs)("label", {
							className: "inline-flex items-center gap-1.5 rounded-md border border-border bg-muted/50 px-2 py-1 text-[11px] text-muted-foreground",
							children: [/* @__PURE__ */ (0, z.jsx)("input", {
								type: "checkbox",
								checked: m,
								onChange: (e) => h(e.target.checked)
							}), "Hide runtime-only"]
						}),
						(u || f.size > 0 || !m) && /* @__PURE__ */ (0, z.jsx)("button", {
							type: "button",
							className: "text-[11px] text-muted-foreground hover:text-foreground",
							onClick: () => {
								d(""), p(/* @__PURE__ */ new Set()), h(!0);
							},
							children: "Clear"
						})
					]
				}), /* @__PURE__ */ (0, z.jsx)(yu, {
					counts: C,
					selected: f,
					dot: (e) => Eu(_, e),
					onToggle: (e) => {
						p((t) => {
							let n = new Set(t);
							return n.has(e) ? n.delete(e) : n.add(e), n;
						});
					}
				})] })]
			}),
			o && l ? /* @__PURE__ */ (0, z.jsx)("div", {
				className: "flex justify-end px-1 py-1.5",
				children: l
			}) : null,
			y && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "mt-density-2 whitespace-pre-wrap text-xs text-red-600",
				children: y
			}),
			E === 0 ? v ? /* @__PURE__ */ (0, z.jsx)("pre", {
				className: "min-h-0 flex-1 overflow-auto whitespace-pre-wrap py-1 font-mono text-[11px] leading-4 text-foreground",
				style: { minHeight: bu },
				children: v
			}) : null : /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "min-h-0 flex-1 space-y-1 overflow-auto py-1",
				style: { minHeight: bu },
				children: [
					T.length === 0 && /* @__PURE__ */ (0, z.jsxs)("div", {
						className: "py-density-3 text-center text-xs text-muted-foreground",
						children: [
							"No ",
							O,
							" match the current filters."
						]
					}),
					_.format === "jvm" && _.threads.filter((e) => T.includes(e)).map((e) => /* @__PURE__ */ (0, z.jsx)(vu, {
						thread: e,
						search: u,
						hideRuntimeOnly: m,
						...c ? { resolveSource: c } : {},
						...s ? { frameActions: s } : {}
					}, e.id)),
					_.format === "go" && _.goroutines.filter((e) => T.includes(e)).map((e) => /* @__PURE__ */ (0, z.jsx)(hu, {
						goroutine: e,
						search: u,
						hideRuntimeOnly: m
					}, e.id))
				]
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/Expectation.js
function ku(e) {
	return typeof e == "string" ? e : JSON.stringify(e);
}
function Au(e) {
	return Array.isArray(e) ? e.some((e) => typeof e == "object" && !!e) : typeof e == "object" && !!e;
}
function ju({ value: e, tree: t = !1, className: n }) {
	return t && Au(e) ? /* @__PURE__ */ (0, z.jsx)(Fe, { data: e }) : /* @__PURE__ */ (0, z.jsx)("code", {
		className: M("whitespace-pre-wrap break-words font-mono", n),
		children: ku(e)
	});
}
function Mu({ label: e, children: t }) {
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)("dt", {
		className: "text-muted-foreground",
		children: e
	}), /* @__PURE__ */ (0, z.jsx)("dd", {
		className: "min-w-0",
		children: t
	})] });
}
function Nu({ check: e, checkLabel: t = "matcher", expected: n, actual: r, vars: i, location: a, className: o }) {
	let s = Object.entries(i ?? {});
	return /* @__PURE__ */ (0, z.jsxs)("dl", {
		className: M("grid grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-3 gap-y-0.5 rounded border border-border bg-muted/30 px-2 py-1.5 text-[11px]", o),
		"data-expectation": "",
		children: [
			e && /* @__PURE__ */ (0, z.jsx)(Mu, {
				label: t,
				children: /* @__PURE__ */ (0, z.jsx)(ju, {
					value: e,
					className: e.includes("\n") ? "block overflow-x-auto whitespace-pre break-normal" : ""
				})
			}),
			s.map(([e, t]) => /* @__PURE__ */ (0, z.jsx)(Mu, {
				label: e,
				children: /* @__PURE__ */ (0, z.jsx)(ju, {
					value: t,
					tree: !0
				})
			}, e)),
			n !== void 0 && /* @__PURE__ */ (0, z.jsx)(Mu, {
				label: "expected",
				children: /* @__PURE__ */ (0, z.jsx)(ju, {
					value: n,
					className: "text-emerald-700 dark:text-emerald-400"
				})
			}),
			r !== void 0 && /* @__PURE__ */ (0, z.jsx)(Mu, {
				label: "actual",
				children: /* @__PURE__ */ (0, z.jsx)(ju, {
					value: r,
					className: "text-red-700 dark:text-red-400"
				})
			}),
			a && /* @__PURE__ */ (0, z.jsx)(Mu, {
				label: "at",
				children: /* @__PURE__ */ (0, z.jsx)(ju, {
					value: a,
					className: "text-muted-foreground"
				})
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestFailureDetail.js
function Pu({ stack: e }) {
	let t = (0, R.useMemo)(() => Kl(e), [e]);
	return t.format === "go" ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex max-h-[32rem] min-h-0 flex-col",
		"data-failure-stack": "go",
		children: /* @__PURE__ */ (0, z.jsx)(Ou, {
			text: e,
			singleItem: t.goroutines.length === 1
		})
	}) : /* @__PURE__ */ (0, z.jsx)(Zr, {
		logs: e,
		collapsedLines: 6
	});
}
function Fu({ failure: e }) {
	let t = !!(e.matcher || e.expected || e.actual || e.location);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-2",
		children: [
			e.summary && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-sm font-medium text-red-700 dark:text-red-300",
				children: e.summary
			}),
			t && /* @__PURE__ */ (0, z.jsx)(Nu, {
				check: e.matcher,
				expected: e.expected || void 0,
				actual: e.actual || void 0,
				location: e.location
			}),
			e.stack && /* @__PURE__ */ (0, z.jsx)(Pu, { stack: e.stack })
		]
	});
}
var Iu = 10;
function Lu({ node: e, view: t = "preview" }) {
	let n = Tl(), r = (e.log ? [e.log] : [e.stdout, e.stderr]).flatMap((e) => e ? [e.replace(/\r?\n$/, "")] : []).join("\n");
	if (!r) return null;
	let i = t === "preview";
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-1",
		children: [
			i && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "text-[10px] uppercase tracking-wide text-muted-foreground",
				children: "Output"
			}),
			/* @__PURE__ */ (0, z.jsx)(Zr, {
				logs: r,
				variant: "terminal",
				maxHeight: "none",
				collapsedLines: Infinity,
				...i ? { tailLines: Iu } : {}
			}),
			i && r.split("\n").length > Iu && n && /* @__PURE__ */ (0, z.jsx)(N, {
				type: "button",
				variant: "link",
				size: "sm",
				className: "px-0",
				onClick: () => n("stdout"),
				children: "Show more in Stdout"
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/metric-tone.js
function Ru(e) {
	return e >= 90 ? "danger" : e >= 60 ? "warning" : e > 0 ? "success" : "neutral";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/process-metrics.js
var zu = class extends Error {
	pid;
	constructor(e) {
		super(`process ${e} not found`), this.name = "ProcessNotFoundError", this.pid = e;
	}
}, Bu = 2e3;
function Vu(e, t, n) {
	let [r, i] = (0, R.useState)({}), [a, o] = (0, R.useState)(!1), s = (0, R.useRef)(n);
	s.current = n;
	let c = t && e !== void 0 && e > 0 && n !== void 0;
	return (0, R.useEffect)(() => {
		if (!c || e === void 0) return;
		let t = !1, n;
		i({}), o(!0);
		let r = (e) => {
			let t = s.current;
			if (!t) throw Error("fetchProcessMetrics was removed while an attempt was being polled");
			return t(e);
		}, a = async () => {
			try {
				let n = await r(e);
				if (t) return;
				i({ metrics: n });
			} catch (e) {
				if (t) return;
				if (e instanceof zu) {
					i((e) => ({
						...e,
						note: "process exited"
					})), o(!1);
					return;
				}
				i((t) => ({
					...t,
					note: e instanceof Error ? e.message : String(e)
				}));
			}
			n = setTimeout(a, Bu);
		};
		return a(), () => {
			t = !0, clearTimeout(n), o(!1);
		};
	}, [c, e]), {
		state: r,
		polling: a
	};
}
function Hu({ attempt: e, fetchProcessMetrics: t }) {
	let n = Ic(e), [r, i] = (0, R.useState)(Date.now);
	(0, R.useEffect)(() => {
		if (!n || !e.started) return;
		let t = setInterval(() => i(Date.now()), 1e3);
		return () => clearInterval(t);
	}, [n, e.started]);
	let a = n && e.started ? Math.max(0, r - Date.parse(e.started)) * 1e6 : e.duration, { state: o, polling: s } = Vu(e.pid, n, t), c = {
		...e.pid === void 0 ? {} : { pid: e.pid },
		...e.cpu_percent === void 0 ? {} : { cpu_percent: e.cpu_percent },
		...e.rss === void 0 ? {} : { rss: e.rss }
	}, l = n && o.metrics ? o.metrics : c, u = l.pid ?? e.pid, d = n ? o.note === "process exited" ? "exited" : l.status ?? "running" : "exited", f = (u ?? 0) > 0 || l.cpu_percent !== void 0 || l.rss !== void 0;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-3",
		"data-attempt-sequence": e.sequence,
		children: [/* @__PURE__ */ (0, z.jsxs)("section", { children: [
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "mb-1 flex items-center gap-2",
				children: [
					/* @__PURE__ */ (0, z.jsx)("div", {
						className: "text-[10px] uppercase tracking-wide text-muted-foreground",
						children: "Process metrics"
					}),
					s && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "size-1.5 animate-pulse rounded-full bg-blue-500",
						role: "status",
						"aria-label": "Reading live metrics"
					}),
					e.shared_process && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground",
						title: "The pid, CPU and RSS belong to the go test batch this package ran in, not to the package alone",
						"data-shared-process": "",
						children: "shared by batch"
					})
				]
			}),
			f ? /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "grid grid-cols-2 gap-density-1 md:grid-cols-4",
				children: [
					u !== void 0 && u > 0 && /* @__PURE__ */ (0, z.jsx)(U, {
						label: "PID",
						value: String(u)
					}),
					/* @__PURE__ */ (0, z.jsx)(U, {
						label: "Status",
						value: d
					}),
					/* @__PURE__ */ (0, z.jsx)(U, {
						label: "CPU",
						value: l.cpu_percent === void 0 ? "—" : `${l.cpu_percent.toFixed(1)}%`,
						...l.cpu_percent === void 0 ? {} : {
							barPct: Math.min(100, l.cpu_percent),
							tone: Ru(l.cpu_percent)
						}
					}),
					/* @__PURE__ */ (0, z.jsx)(U, {
						label: "RSS",
						value: l.rss !== void 0 && l.rss > 0 ? F(l.rss) : "—"
					}),
					l.open_files !== void 0 && /* @__PURE__ */ (0, z.jsx)(U, {
						label: "FDs",
						value: String(l.open_files)
					}),
					a !== void 0 && a > 0 && /* @__PURE__ */ (0, z.jsx)(U, {
						label: "Duration",
						value: uc(a)
					}),
					e.exit_code !== void 0 && /* @__PURE__ */ (0, z.jsx)(U, {
						label: "Exit",
						value: String(e.exit_code),
						tone: e.exit_code === 0 ? "success" : "danger"
					}),
					e.goroutine_count !== void 0 && /* @__PURE__ */ (0, z.jsx)(U, {
						label: "Goroutines",
						value: String(e.goroutine_count)
					})
				]
			}) : /* @__PURE__ */ (0, z.jsx)("div", {
				className: "text-xs italic text-muted-foreground",
				children: "No metrics captured for this attempt."
			}),
			o.note && n && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "mt-1 text-[11px] italic text-muted-foreground",
				children: o.note
			})
		] }), e.stack_trace && /* @__PURE__ */ (0, z.jsxs)("section", { children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "mb-1 text-[10px] uppercase tracking-wide text-muted-foreground",
			children: "Stack trace"
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "flex max-h-[32rem] min-h-0 flex-col",
			children: /* @__PURE__ */ (0, z.jsx)(Ou, { text: e.stack_trace })
		})] })]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestViewToggle.js
var Uu = [{
	id: "tree",
	label: "Tree",
	icon: A,
	title: "Group tests in a tree beside their detail"
}, {
	id: "list",
	label: "List",
	icon: $e,
	title: "One row per test, its detail opening beneath it"
}];
function Wu() {
	let e = W();
	return e.onViewChange ? /* @__PURE__ */ (0, z.jsx)(ut, {
		size: "sm",
		"aria-label": "View",
		value: e.view ?? "tree",
		options: Uu,
		onChange: e.onViewChange
	}) : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestDetailPanel.js
function Gu({ node: e }) {
	let t = W(), n = e.attempts?.at(-1), r = (e.children?.length ?? 0) > 0 ? tc(e) : null;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-4 p-density-4",
		children: [
			e.message && !e.failure_detail && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "whitespace-pre-wrap break-words text-sm",
				children: e.message
			}),
			e.failure_detail && /* @__PURE__ */ (0, z.jsx)(Fu, { failure: e.failure_detail }),
			/* @__PURE__ */ (0, z.jsx)(Lu, { node: e }),
			n && /* @__PURE__ */ (0, z.jsx)(Hu, {
				attempt: n,
				...t.fetchProcessMetrics ? { fetchProcessMetrics: t.fetchProcessMetrics } : {}
			}, `${n.run_kind ?? ""}:${n.sequence}`),
			r && r.total > 0 && /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex flex-wrap gap-3 text-xs text-muted-foreground",
				children: [
					/* @__PURE__ */ (0, z.jsxs)("span", { children: [r.total, " total"] }),
					r.passed > 0 && /* @__PURE__ */ (0, z.jsxs)("span", { children: [r.passed, " passed"] }),
					r.failed > 0 && /* @__PURE__ */ (0, z.jsxs)("span", { children: [r.failed, " failed"] }),
					r.skipped > 0 && /* @__PURE__ */ (0, z.jsxs)("span", { children: [r.skipped, " skipped"] })
				]
			}),
			e.detail != null && /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "space-y-1",
				children: [/* @__PURE__ */ (0, z.jsx)("div", {
					className: "text-[10px] uppercase tracking-wide text-muted-foreground",
					children: "Detail"
				}), /* @__PURE__ */ (0, z.jsx)(Fe, { data: e.detail })]
			})
		]
	});
}
function Ku(e) {
	return typeof e.value == "string" ? e.value : { plain: e.value() };
}
function qu(e, t) {
	let n = e.icon ? { icon: e.icon } : {};
	return "reason" in e ? {
		label: e.label,
		...n,
		disabled: !0,
		title: e.reason,
		onSelect: () => {}
	} : {
		label: e.label,
		...n,
		onSelect: () => t(Ku(e))
	};
}
var Ju = {
	idle: "Copy details",
	pending: "Copying…",
	copied: "Copied",
	error: "Copy failed"
}, Yu = {
	idle: at,
	pending: ir,
	copied: dt,
	error: oe
};
function Xu({ node: e }) {
	let t = W(), { state: n, copy: i } = r(), a = (0, R.useMemo)(() => t.adapters.resolveCopy(e, t), [e, t]), o = _c(a.items), s = () => i(Nc(e, a)), c = [
		...o ? [{
			label: "Copy details",
			icon: at,
			onSelect: s
		}] : [],
		{
			label: "Copy full details",
			icon: at,
			onSelect: () => i(Nc(e, a, { full: !0 }))
		},
		{
			label: "Copy as JSON",
			icon: Wn,
			onSelect: () => i(Pc(e))
		},
		...a.items.filter((e) => e !== o).map((e) => qu(e, i))
	];
	return /* @__PURE__ */ (0, z.jsx)(At, {
		label: n === "idle" && o ? o.label : Ju[n],
		icon: n === "idle" && o?.icon ? o.icon : Yu[n],
		variant: "outline",
		size: "sm",
		align: "right",
		title: "More copy options",
		onClick: o ? () => i(Ku(o)) : s,
		items: c
	});
}
function Zu({ node: e, actionNode: t, actions: n, attemptChooser: r }) {
	let i = W(), a = !!i.onRerun && t.framework !== "task", o = !!i.onStop && !!t.can_stop && !!t.task_id;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "ml-auto flex shrink-0 items-center gap-1",
		"data-detail-actions": "",
		children: [
			r,
			n,
			i.view !== "list" && /* @__PURE__ */ (0, z.jsx)(Wu, {}),
			/* @__PURE__ */ (0, z.jsx)(Xu, { node: e }),
			a && /* @__PURE__ */ (0, z.jsxs)(N, {
				size: "sm",
				disabled: i.busy.rerun,
				onClick: () => i.onRerun(t),
				title: "Rerun this test or subtree",
				children: [/* @__PURE__ */ (0, z.jsx)(D, {
					icon: tr,
					className: "mr-1 text-sm"
				}), i.busy.rerun ? "Running..." : "Rerun"]
			}),
			o && /* @__PURE__ */ (0, z.jsxs)(N, {
				size: "sm",
				variant: "destructive",
				disabled: i.busy.stop,
				onClick: () => i.onStop(t),
				title: "Stop this running task",
				children: [/* @__PURE__ */ (0, z.jsx)(D, {
					icon: Mt,
					className: "mr-1 text-sm"
				}), i.busy.stop ? "Stopping..." : "Stop"]
			})
		]
	});
}
function Qu(e) {
	let { node: t } = e, n = W(), r = lc(t), i = t.file ? `${t.file}${t.line ? `:${t.line}` : ""}` : void 0, a = n.adapters.resolveFrameworkBadge(t, n);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-w-0 items-center gap-2 border-b border-border px-density-4 py-density-2",
		"data-detail-header": "",
		children: [
			r ? /* @__PURE__ */ (0, z.jsx)(il, {
				outcome: r,
				className: "text-lg"
			}) : /* @__PURE__ */ (0, z.jsx)(D, {
				icon: Un,
				className: "shrink-0 text-lg text-muted-foreground"
			}),
			/* @__PURE__ */ (0, z.jsx)("h2", {
				className: "min-w-0 shrink truncate text-base font-semibold",
				title: t.name,
				children: t.name
			}),
			t.framework && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "inline-flex shrink-0 items-center gap-1 rounded bg-muted px-1.5 py-0.5 text-xs text-muted-foreground",
				"data-framework-badge": "",
				children: [
					/* @__PURE__ */ (0, z.jsx)(ol, {
						tool: nl(t),
						className: "text-sm"
					}),
					t.framework,
					a != null && /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)("span", {
						"aria-hidden": "true",
						children: "·"
					}), a] })
				]
			}),
			t.duration ? /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "inline-flex shrink-0 items-center gap-1 text-xs text-muted-foreground",
				children: [/* @__PURE__ */ (0, z.jsx)(D, {
					icon: rr,
					className: "text-xs"
				}), uc(t.duration)]
			}) : null,
			i && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "min-w-0 shrink-[100] truncate font-mono text-xs text-muted-foreground",
				title: i,
				children: i
			}),
			t.file && n.onOpenFile && /* @__PURE__ */ (0, z.jsx)(qs, {
				className: "shrink-0",
				onOpenFile: n.onOpenFile,
				target: {
					file: yl(t.file, t.work_dir),
					...t.work_dir ? { workDir: t.work_dir } : {},
					...t.line ? { line: t.line } : {}
				}
			}),
			/* @__PURE__ */ (0, z.jsx)(Zu, { ...e })
		]
	});
}
function $u({ header: e = "full", tabVariant: t = "pill" } = {}) {
	let n = W(), { activeTab: r, setActiveTab: i } = ed(), { selected: a } = n;
	return a ? /* @__PURE__ */ (0, z.jsx)(id, {
		selected: a,
		header: e,
		tabVariant: t,
		activeTab: r,
		setActiveTab: i
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex h-full items-center justify-center text-sm text-muted-foreground",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "text-center",
			children: [/* @__PURE__ */ (0, z.jsx)(D, {
				icon: Un,
				className: "mb-2 block text-4xl"
			}), "Select a test to view its details."]
		})
	});
}
function ed() {
	let e = W(), [t, n] = (0, R.useState)("detail"), r = e.activeTab !== void 0;
	return {
		activeTab: e.activeTab ?? t,
		setActiveTab: (t) => {
			r ? e.onTabChange?.(t) : n(t);
		}
	};
}
function td(e, t) {
	let n = e.durationMs === void 0 ? "" : ` · ${uc(e.durationMs * 1e6)}`;
	return `Attempt ${e.id}/${t} · ${e.status}${n}`;
}
function nd(e) {
	let t = W(), [n, r] = (0, R.useState)(null), i = t.adapters.resolveAttempts(e, t), a = e.task_id ?? e.name, o = t.activeAttempt ?? (n?.key === a ? n.id : void 0), s = i.find((e) => e.id === o) ?? i.at(-1), c = i.length > 1 && !!s, l = (e) => {
		t.onAttemptChange ? t.onAttemptChange(e) : r({
			key: a,
			id: e
		});
	}, u = c && s ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "w-44 shrink-0",
		children: /* @__PURE__ */ (0, z.jsx)(fe, {
			"aria-label": "Attempt",
			value: String(s.id),
			className: "h-7 text-xs",
			onChange: (e) => l(Number(e.target.value)),
			options: i.map((e) => ({
				value: String(e.id),
				label: td(e, i.length)
			}))
		})
	}) : null;
	return {
		node: c && s ? s.node : e,
		attemptChooser: u
	};
}
function rd(e, t) {
	return !(e.log || e.stdout || e.stderr) || t.some((e) => e.id === "stdout") ? t : [{
		id: "stdout",
		label: "Stdout",
		render: () => /* @__PURE__ */ (0, z.jsx)("div", {
			className: "p-density-4",
			children: /* @__PURE__ */ (0, z.jsx)(Lu, {
				node: e,
				view: "full"
			})
		})
	}, ...t];
}
function id({ selected: e, header: t, tabVariant: n, activeTab: r, setActiveTab: i }) {
	let a = W(), { node: o, attemptChooser: s } = nd(e), c = a.adapters.resolveDetail(o, a), l = a.adapters.resolveActions(e, a), u = rd(o, a.adapters.resolveTabs(o, a)), d = a.adapters.ownsScroll(o, a), f = /* @__PURE__ */ (0, z.jsx)(wl, {
		value: i,
		children: c?.renderDetail ? c.renderDetail({
			node: o,
			runner: a
		}) : /* @__PURE__ */ (0, z.jsx)(Gu, { node: o })
	}), p = l?.nodeActions?.({
		node: e,
		runner: a
	}), m = M("min-h-0 flex-1 [container-type:size]", !d && "overflow-y-auto"), h = {
		node: o,
		actionNode: e,
		actions: p,
		attemptChooser: s
	}, g = t === "full";
	if (u.length === 0) return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex h-full min-h-0 flex-col",
		children: [g ? /* @__PURE__ */ (0, z.jsx)(Qu, { ...h }) : /* @__PURE__ */ (0, z.jsx)("div", {
			className: "flex shrink-0 border-b border-border px-density-2 py-density-1",
			children: /* @__PURE__ */ (0, z.jsx)(Zu, { ...h })
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: m,
			children: f
		})]
	});
	let _ = {
		id: "detail",
		label: "Detail",
		render: () => f
	}, v = [_, ...u], y = v.find((e) => e.id === r) ?? _;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex h-full min-h-0 flex-col",
		children: [
			g && /* @__PURE__ */ (0, z.jsx)(Qu, { ...h }),
			/* @__PURE__ */ (0, z.jsx)(ad, {
				tabs: v,
				activeId: y.id,
				onSelect: i,
				variant: n,
				trailing: g ? null : /* @__PURE__ */ (0, z.jsx)(Zu, { ...h })
			}),
			/* @__PURE__ */ (0, z.jsx)("div", {
				className: m,
				children: y.render()
			})
		]
	});
}
function ad({ tabs: e, activeId: t, onSelect: n, variant: r, trailing: i }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("flex shrink-0 items-center gap-1 border-b border-border px-density-2", r === "underline" ? "items-stretch" : "py-density-1"),
		children: [e.map((e) => /* @__PURE__ */ (0, z.jsx)(Ue, {
			active: t === e.id,
			onClick: () => n(e.id),
			label: e.label,
			variant: r
		}, e.id)), i]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestList.js
function od(e, t) {
	return t ? e.route_path && t.route_path ? e.route_path === t.route_path : e === t : !1;
}
function sd({ test: e }) {
	let t = W(), n = od(e, t.selected), r = lc(e), i = [e.package, ...e.suite ?? []].filter(Boolean).join(" › "), a = e.message?.split("\n").find((e) => e.trim()) ?? "";
	return /* @__PURE__ */ (0, z.jsxs)("li", {
		className: "border-b border-border last:border-b-0",
		"data-test-list-row": "",
		children: [/* @__PURE__ */ (0, z.jsxs)("button", {
			type: "button",
			"aria-expanded": n,
			onClick: () => t.onSelect(n ? null : e),
			className: M("flex w-full min-w-0 items-start gap-2 px-density-3 py-density-2 text-left hover:bg-accent/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring", n && "bg-accent/40"),
			children: [
				/* @__PURE__ */ (0, z.jsx)(D, {
					icon: n ? je : st,
					className: "mt-1 shrink-0 text-xs text-muted-foreground"
				}),
				r && /* @__PURE__ */ (0, z.jsx)(il, {
					outcome: r,
					className: "mt-0.5 shrink-0"
				}),
				/* @__PURE__ */ (0, z.jsxs)("span", {
					className: "min-w-0 flex-1",
					children: [/* @__PURE__ */ (0, z.jsxs)("span", {
						className: "flex min-w-0 items-baseline gap-2",
						children: [/* @__PURE__ */ (0, z.jsx)("span", {
							className: "min-w-0 truncate text-sm font-medium",
							title: e.name,
							children: e.name
						}), i && /* @__PURE__ */ (0, z.jsx)("span", {
							className: "min-w-0 shrink-[100] truncate text-xs text-muted-foreground",
							title: i,
							children: i
						})]
					}), a && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "block truncate font-mono text-xs text-muted-foreground",
						title: a,
						children: a
					})]
				})
			]
		}), n && /* @__PURE__ */ (0, z.jsx)("div", {
			className: "h-96 border-t border-border",
			"data-test-list-detail": "",
			children: /* @__PURE__ */ (0, z.jsx)($u, { header: "actions" })
		})]
	});
}
function cd({ className: e }) {
	let t = W(), n = (0, R.useMemo)(() => Xs(t.tests), [t.tests]);
	return n.length === 0 ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "p-8 text-center text-sm text-muted-foreground",
		children: "No tests match the current filters"
	}) : /* @__PURE__ */ (0, z.jsx)("ul", {
		className: M("m-0 list-none p-0", e),
		"data-test-list": "",
		children: n.map((e, t) => /* @__PURE__ */ (0, z.jsx)(sd, { test: e }, e.route_path ?? `${t}:${e.name}`))
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestRunSummary.js
function ld(e, t) {
	return t > 0 ? Math.round(e / t * 100) : 0;
}
function ud({ tests: e, startTime: t, endTime: n, done: r, now: i, runMeta: a, compact: o = !1, className: s }) {
	let c = nc(e), l = r && n ? n : i ?? 0, u = t && l >= t ? `${((l - t) / 1e3).toFixed(1)}s` : "", d = [
		{
			count: c.passed,
			color: "bg-green-500",
			label: "passed"
		},
		{
			count: c.skipped,
			color: "bg-slate-400",
			label: "skipped"
		},
		{
			count: c.failed,
			color: "bg-red-500",
			label: "failed"
		},
		{
			count: c.warned,
			color: "bg-amber-400",
			label: "warned"
		},
		{
			count: c.aborted,
			color: "bg-slate-400",
			label: "aborted"
		},
		{
			count: c.timedout,
			color: "bg-amber-500",
			label: "timed out"
		},
		{
			count: c.running,
			color: "bg-blue-400",
			label: "running"
		},
		{
			count: c.pending,
			color: "bg-muted-foreground/40",
			label: "queued"
		}
	], f = [
		{
			n: c.passed,
			label: "passed",
			outcome: "passed"
		},
		{
			n: c.failed,
			label: "failed",
			outcome: "failed"
		},
		{
			n: c.warned,
			label: "warned",
			outcome: "warned"
		},
		{
			n: c.aborted,
			label: "aborted",
			outcome: "aborted"
		},
		{
			n: c.timedout,
			label: "timed out",
			outcome: "timedout"
		},
		{
			n: c.skipped,
			label: "skipped",
			outcome: "skipped"
		},
		{
			n: c.running,
			label: "running",
			outcome: "running"
		},
		{
			n: c.pending,
			label: "queued",
			outcome: "pending"
		}
	].filter((e) => e.n > 0).map((e) => /* @__PURE__ */ (0, z.jsxs)("span", {
		className: M("inline-flex items-center gap-0.5 tabular-nums", Jc[e.outcome].className),
		"aria-label": `${e.n} ${e.label}`,
		title: `${e.n} ${e.label}`,
		"data-summary-outcome": e.outcome,
		children: [/* @__PURE__ */ (0, z.jsx)(il, { outcome: e.outcome }), e.n]
	}, e.label)), p = /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [a?.timed_out && /* @__PURE__ */ (0, z.jsxs)("span", {
		className: M("inline-flex items-center gap-0.5", Jc.timedout.className),
		title: "The run hit its timeout",
		"data-summary-run": "timed-out",
		children: [/* @__PURE__ */ (0, z.jsx)(il, { outcome: "timedout" }), "Timed out"]
	}), a?.exit_code !== void 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
		className: M("inline-flex items-center tabular-nums", a.exit_code === 0 ? "text-muted-foreground" : Jc.failed.className),
		title: `Exit code ${a.exit_code}`,
		"data-summary-run": "exit-code",
		children: ["exit ", a.exit_code]
	})] });
	return o ? /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("flex flex-wrap items-center gap-x-3 gap-y-0.5 text-sm text-muted-foreground", s),
		children: [
			/* @__PURE__ */ (0, z.jsxs)("span", {
				className: "font-medium text-foreground",
				children: [
					c.total,
					" ",
					c.total === 1 ? "test" : "tests",
					a?.kind === "rerun" ? ` · rerun #${a.sequence}` : ""
				]
			}),
			f,
			p,
			u && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "inline-flex items-center gap-1",
				children: [/* @__PURE__ */ (0, z.jsx)(D, {
					icon: rr,
					className: "text-xs"
				}), u]
			}),
			c.total > 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "inline-flex items-center gap-1.5",
				children: [/* @__PURE__ */ (0, z.jsx)(qr, {
					className: "w-24",
					segments: d,
					total: c.total,
					height: "h-1.5"
				}), /* @__PURE__ */ (0, z.jsxs)("span", {
					className: "text-xs font-medium text-green-600 dark:text-green-400",
					children: [ld(c.passed, c.total), "%"]
				})]
			}),
			!r && /* @__PURE__ */ (0, z.jsx)(D, {
				icon: re,
				className: "animate-spin text-blue-500"
			})
		]
	}) : /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("flex min-w-[18rem] flex-col items-end gap-1.5", s),
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex flex-wrap items-center justify-end gap-x-3 gap-y-0.5 text-sm text-muted-foreground",
			children: [
				/* @__PURE__ */ (0, z.jsxs)("span", {
					className: "font-medium text-foreground",
					children: [
						c.total,
						" ",
						c.total === 1 ? "test" : "tests",
						a?.kind === "rerun" ? ` · rerun #${a.sequence}` : ""
					]
				}),
				f,
				p,
				u && /* @__PURE__ */ (0, z.jsxs)("span", {
					className: "inline-flex items-center gap-1",
					children: [/* @__PURE__ */ (0, z.jsx)(D, {
						icon: rr,
						className: "text-xs"
					}), u]
				}),
				!r && /* @__PURE__ */ (0, z.jsx)(D, {
					icon: re,
					className: "animate-spin text-blue-500"
				})
			]
		}), c.total > 0 && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex w-72 items-center gap-2",
			children: [/* @__PURE__ */ (0, z.jsx)(qr, {
				className: "flex-1",
				segments: d,
				total: c.total,
				height: "h-2"
			}), /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "shrink-0 text-xs font-medium text-green-600 dark:text-green-400",
				children: [ld(c.passed, c.total), "%"]
			})]
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/FilterFacet.js
var dd = {
	autoSubmit: !1,
	compact: !1
};
function fd({ label: e, options: t, state: n, onChange: r }) {
	let i = Object.fromEntries(n), a = n.size > 0;
	return /* @__PURE__ */ (0, z.jsx)(De, {
		align: "right",
		menuLabel: e,
		menuClassName: "p-2",
		trigger: /* @__PURE__ */ (0, z.jsxs)("span", {
			role: "button",
			tabIndex: 0,
			className: M("inline-flex h-6 items-center gap-0.5 rounded px-1.5 text-xs transition-colors", a ? "bg-muted font-medium text-foreground" : "text-muted-foreground hover:bg-muted/60 hover:text-foreground"),
			children: [d(e, i), /* @__PURE__ */ (0, z.jsx)(D, {
				icon: je,
				className: "text-[10px] opacity-60"
			})]
		}),
		children: () => /* @__PURE__ */ (0, z.jsx)(l.Provider, {
			value: dd,
			children: /* @__PURE__ */ (0, z.jsx)(w, {
				chrome: "embedded",
				filter: {
					key: e,
					kind: "multi",
					label: e,
					options: t,
					value: i,
					onChange: (e) => r(new Map(Object.entries(e)))
				}
			})
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestFilterBar.js
function pd({ filters: e, onChange: t, counts: n, frameworks: r, className: i }) {
	let a = rc.filter((e) => n[e.key] > 0).map((e) => ({
		value: e.key,
		label: e.label,
		icon: /* @__PURE__ */ (0, z.jsx)(il, { outcome: e.key }),
		count: n[e.key]
	})), o = r.map((e) => ({
		value: e,
		label: el(e)?.label ?? e,
		title: e,
		icon: /* @__PURE__ */ (0, z.jsx)(ol, { tool: e })
	}));
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("flex items-center gap-0.5", i),
		children: [/* @__PURE__ */ (0, z.jsx)(fd, {
			label: "Status",
			options: a,
			state: e.status,
			onChange: (n) => t({
				...e,
				status: n
			})
		}), r.length > 1 && /* @__PURE__ */ (0, z.jsx)(fd, {
			label: "Tool",
			options: o,
			state: e.framework,
			onChange: (n) => t({
				...e,
				framework: n
			})
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestRunner.js
function md(e) {
	return e instanceof zc ? e : Bc(e ?? []);
}
var hd = 640;
function gd({ tests: e, allTests: t, selected: n, filters: r, expandAll: i, collapseOnPass: a, done: o, runMeta: s, status: c, statusText: l, now: d, busy: f, activeTab: p, onTabChange: m, activeAttempt: h, onAttemptChange: g, onSelect: _, onFiltersChange: v, onExpandAllChange: y, onRerun: b, onStop: x, onOpenFile: S, fetchProcessMetrics: C, adapters: w, title: T, showSummary: E = !0, headerSlot: O, hideHeader: k = !1, view: ee = "tree", onViewChange: A, defaultSplit: te = 45, startTime: ne, endTime: j, className: re }) {
	let ie = (0, R.useMemo)(() => md(w), [w]), ae = (0, R.useMemo)(() => ({
		tests: e,
		selected: n,
		runMeta: s,
		status: c,
		done: o,
		now: d,
		filters: r,
		expandAll: i,
		collapseOnPass: a,
		busy: f ?? {},
		view: ee,
		onViewChange: A,
		activeTab: p,
		onTabChange: m,
		activeAttempt: h,
		onAttemptChange: g,
		onSelect: _,
		onFiltersChange: v,
		onExpandAllChange: y,
		onRerun: b,
		onStop: x,
		onOpenFile: S,
		fetchProcessMetrics: C,
		adapters: ie
	}), [
		e,
		n,
		s,
		c,
		o,
		d,
		r,
		i,
		a,
		f,
		ee,
		A,
		p,
		m,
		h,
		g,
		_,
		v,
		y,
		b,
		x,
		S,
		C,
		ie
	]), oe = t ?? e, se = (0, R.useMemo)(() => fc(oe), [oe]), ce = (0, R.useMemo)(() => nc(oe), [oe]), le = !k && oe.length > 0 ? /* @__PURE__ */ (0, z.jsx)(pd, {
		filters: r,
		onChange: v,
		counts: ce,
		frameworks: se
	}) : null, { ref: ue, wider: N } = u(hd);
	return /* @__PURE__ */ (0, z.jsx)(Hc, {
		value: ae,
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			ref: ue,
			className: M("flex h-full min-h-0 flex-col bg-background", re),
			children: [!k && /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex min-w-0 items-center gap-3 border-b border-border bg-card px-density-4 py-density-2",
				"data-runner-header": "",
				children: [
					/* @__PURE__ */ (0, z.jsxs)("div", {
						className: "flex min-w-0 items-center gap-3",
						children: [T === void 0 ? /* @__PURE__ */ (0, z.jsxs)("h1", {
							className: "inline-flex shrink-0 items-center gap-1.5 text-base font-bold",
							children: [/* @__PURE__ */ (0, z.jsx)(D, {
								icon: nr,
								className: "text-primary"
							}), "Test Results"]
						}) : T, l && /* @__PURE__ */ (0, z.jsx)("span", {
							className: "truncate text-sm text-muted-foreground",
							children: l
						})]
					}),
					E && /* @__PURE__ */ (0, z.jsx)(ud, {
						tests: oe,
						startTime: ne,
						endTime: j,
						done: o,
						now: d,
						runMeta: s,
						compact: !0,
						className: "ml-auto flex-nowrap"
					}),
					O && /* @__PURE__ */ (0, z.jsx)("div", {
						className: M("flex shrink-0 items-center gap-1", !E && "ml-auto"),
						children: O
					})
				]
			}), ee === "list" ? /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex min-h-0 flex-1 flex-col",
				children: [(le || A) && /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "flex min-w-0 shrink-0 flex-wrap items-center gap-2 border-b border-border bg-card px-density-3 py-density-1",
					"data-test-list-toolbar": "",
					children: [le, /* @__PURE__ */ (0, z.jsx)("div", {
						className: "ml-auto",
						children: /* @__PURE__ */ (0, z.jsx)(Wu, {})
					})]
				}), /* @__PURE__ */ (0, z.jsx)("div", {
					className: "min-h-0 flex-1 overflow-y-auto",
					children: /* @__PURE__ */ (0, z.jsx)(cd, {})
				})]
			}) : N ? /* @__PURE__ */ (0, z.jsx)(vn, {
				className: "min-h-0 flex-1",
				defaultSplit: te,
				minLeft: 25,
				minRight: 30,
				leftClass: "border-r-2 border-border bg-muted/30",
				left: /* @__PURE__ */ (0, z.jsx)(_l, { actions: le }),
				right: /* @__PURE__ */ (0, z.jsx)($u, {})
			}) : n ? /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex min-h-0 flex-1 flex-col",
				children: [/* @__PURE__ */ (0, z.jsxs)("button", {
					type: "button",
					onClick: () => _(null),
					className: "inline-flex items-center gap-1.5 border-b border-border px-density-3 py-density-2 text-left text-sm text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
					children: [/* @__PURE__ */ (0, z.jsx)(D, { icon: ct }), "Back to results"]
				}), /* @__PURE__ */ (0, z.jsx)("div", {
					className: "min-h-0 flex-1 overflow-hidden",
					children: /* @__PURE__ */ (0, z.jsx)($u, {})
				})]
			}) : /* @__PURE__ */ (0, z.jsx)("div", {
				className: "min-h-0 flex-1 overflow-y-auto",
				children: /* @__PURE__ */ (0, z.jsx)(_l, { actions: le })
			})]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/locations.js
var _d = [
	"css",
	"xpath",
	"testId",
	"role",
	"text"
];
function vd(e) {
	let t = _d.filter((t) => e[t]);
	if (t.length > 1) throw Error(`lint: location ${JSON.stringify(e.url)} has ${t.length} selector strategies (${t.join(", ")}); at most one is allowed`);
	if (e.name && !e.role) throw Error(`lint: location ${JSON.stringify(e.url)} sets an accessible name without a role`);
	let n = t[0];
	if (n) return n === "role" && e.name ? `role: ${e.role}[name=${JSON.stringify(e.name)}]` : `${n}: ${e[n]}`;
}
function yd(e) {
	return `${e.kind} · ${e.name || e.id}`;
}
function bd(e) {
	return `${e.x},${e.y} ${e.width}×${e.height}`;
}
function xd(e, t) {
	let n = yl(e.file, t) ?? "";
	return e.line ? `${n}:${e.line}${e.column ? `:${e.column}` : ""}` : n;
}
function Sd(e, t) {
	return e.file ? `${e.ref ? `${e.ref}:` : ""}${xd(e, t)}` : e.entity ? yd(e.entity) : e.url ? e.url.url : e.image ? `${e.image.src} ${bd(e.image)}` : e.message ?? "";
}
function Cd(e) {
	try {
		return new URL(e).host;
	} catch {
		throw Error(`lint: location url ${JSON.stringify(e)} is not an absolute URL`);
	}
}
var wd = {
	kind: "other",
	name: "Other"
};
function Td(e) {
	let t = e.locations?.[0];
	return t?.entity ? {
		kind: "entity",
		name: t.entity.kind
	} : t?.url ? {
		kind: "url",
		name: Cd(t.url.url)
	} : wd;
}
function Ed(e, t) {
	if (!e.file) {
		let t = e.locations?.[0];
		return t ? Sd(t) : e.line ? `:${e.line}` : "";
	}
	let n = `:${e.line ?? 0}${e.column ? `:${e.column}` : ""}`;
	return t ? `${e.file}${n}` : n;
}
function Dd(e) {
	let t = e.locations ?? [];
	if (t.length !== 1) return t.length > 1;
	let [n] = t;
	return !!(n.ref || n.entity || n.url || n.image);
}
function Od(e, t) {
	if (!(e.width > 0) || !(e.height > 0)) throw Error(`lint: image region on ${JSON.stringify(e.src)} is empty (${e.width}×${e.height})`);
	let n = Math.min(1, t.width / e.width, t.height / e.height);
	return {
		scale: n,
		frame: {
			width: e.width * n,
			height: e.height * n
		},
		image: {
			width: e.width,
			height: e.height,
			objectFit: "none",
			objectPosition: `${-e.x}px ${-e.y}px`,
			transform: `scale(${n})`,
			transformOrigin: "top left"
		}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/ViolationLocations.js
var kd = {
	width: 240,
	height: 96
};
function Ad({ location: e, workDir: t, primary: n }) {
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [e.ref && /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex items-center gap-0.5 rounded bg-muted px-1 font-mono text-[10px] text-muted-foreground",
		title: `git ref ${e.ref}`,
		children: [/* @__PURE__ */ (0, z.jsx)(D, {
			icon: Bt,
			className: "shrink-0"
		}), e.ref]
	}), /* @__PURE__ */ (0, z.jsx)("span", {
		className: M("break-all font-mono", n ? "text-foreground" : "text-muted-foreground"),
		children: xd(e, t)
	})] });
}
var jd = "inline-flex max-w-full items-center gap-1 rounded border border-border bg-muted/40 px-1.5 py-0.5";
function Md({ entity: e, entityHref: t }) {
	let n = t?.(e), r = `${e.kind} ${e.id}`, i = /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)(D, {
		icon: zt,
		className: "shrink-0 text-muted-foreground"
	}), yd(e)] });
	return n ? /* @__PURE__ */ (0, z.jsx)("a", {
		href: n,
		title: r,
		className: M(jd, "text-primary hover:underline"),
		children: i
	}) : /* @__PURE__ */ (0, z.jsx)("span", {
		title: r,
		className: jd,
		children: i
	});
}
function Nd({ target: e }) {
	let t = vd(e);
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)("a", {
		href: e.url,
		target: "_blank",
		rel: "noreferrer",
		title: t ? `${e.url}\n${t}` : e.url,
		className: "inline-flex min-w-0 items-center gap-1 break-all text-primary hover:underline",
		children: [/* @__PURE__ */ (0, z.jsx)(D, {
			icon: An,
			className: "shrink-0"
		}), e.url]
	}), t && /* @__PURE__ */ (0, z.jsx)("code", {
		className: "break-all rounded bg-muted px-1 font-mono text-[11px]",
		children: t
	})] });
}
function Pd({ image: e }) {
	let t = Od(e, kd), n = bd(e);
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)("a", {
		href: e.src,
		target: "_blank",
		rel: "noreferrer",
		title: `Open ${e.src}`,
		className: "inline-block rounded border border-border bg-muted hover:border-primary",
		children: /* @__PURE__ */ (0, z.jsx)("div", {
			className: "relative overflow-hidden rounded",
			style: t.frame,
			children: /* @__PURE__ */ (0, z.jsx)("img", {
				src: e.src,
				alt: `Region ${n} of ${e.src}`,
				className: "max-w-none",
				style: t.image
			})
		})
	}), /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex items-center gap-1 font-mono text-muted-foreground",
		children: [/* @__PURE__ */ (0, z.jsx)(D, {
			icon: ar,
			className: "shrink-0"
		}), /* @__PURE__ */ (0, z.jsx)("span", { children: n })]
	})] });
}
function Fd({ locations: e, workDir: t, onOpenFile: n, entityHref: r, className: i }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("space-y-0.5", i),
		"data-lint-violation-locations": "",
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "text-[10px] uppercase tracking-wide text-muted-foreground",
			children: e.length === 1 ? "Location" : `${e.length} locations`
		}), /* @__PURE__ */ (0, z.jsx)("ul", {
			className: "space-y-1",
			children: e.map((e, i) => /* @__PURE__ */ (0, z.jsxs)("li", {
				className: "flex flex-wrap items-center gap-x-2 gap-y-1 text-xs",
				"data-testid": "lint-violation-location",
				...i === 0 ? { "data-primary": "" } : {},
				children: [
					e.file && /* @__PURE__ */ (0, z.jsx)(Ad, {
						location: e,
						workDir: t,
						primary: i === 0
					}),
					e.entity && /* @__PURE__ */ (0, z.jsx)(Md, {
						entity: e.entity,
						entityHref: r
					}),
					e.url && /* @__PURE__ */ (0, z.jsx)(Nd, { target: e.url }),
					e.image && /* @__PURE__ */ (0, z.jsx)(Pd, { image: e.image }),
					e.message && /* @__PURE__ */ (0, z.jsx)("span", { children: e.message }),
					e.file && n && /* @__PURE__ */ (0, z.jsx)(qs, {
						target: {
							file: yl(e.file, t) ?? e.file,
							...t ? { workDir: t } : {},
							...e.line ? { line: e.line } : {}
						},
						onOpenFile: n
					})
				]
			}, i))
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/stepKind.js
var Id = [
	"satisfied",
	"failed",
	"timeout"
], Ld = [
	"alert",
	"console",
	"pageerror",
	"response"
], Rd = [
	"answered",
	"rejected",
	"supplied",
	"unanswered"
];
function zd(e) {
	let t = e.split(";", 1)[0].trim().toLowerCase();
	return t === "text/html" ? "html" : t === "application/pdf" ? "pdf" : t.startsWith("image/") ? "image" : "none";
}
function Bd(e) {
	return zd(e.mime) === "pdf";
}
var Vd = /* @__PURE__ */ new Set([
	"step",
	"outputs",
	"view",
	"form",
	"files",
	"exports",
	"wait",
	"attempts",
	"events",
	"background"
]), Hd = class extends Error {};
function Ud(e, t) {
	throw new Hd(`${e} must be ${t}`);
}
var Wd = (e) => typeof e == "object" && !!e && !Array.isArray(e);
function G(e, t) {
	return Wd(e) ? e : Ud(t, "an object");
}
function Gd(e, t) {
	return Array.isArray(e) ? e : Ud(t, "an array");
}
function K(e, t) {
	return typeof e == "string" ? e : Ud(t, "a string");
}
function q(e, t) {
	return typeof e == "number" && Number.isFinite(e) ? e : Ud(t, "a number");
}
function Kd(e, t) {
	return typeof e == "boolean" ? e : Ud(t, "a boolean");
}
function qd(e, t, n) {
	return t.includes(e) ? e : Ud(n, `one of ${t.join(", ")} (got ${JSON.stringify(e)})`);
}
function J(e, t, n) {
	return e[t] === void 0 || e[t] === null ? {} : { [t]: n(e[t]) };
}
function Jd(e) {
	let t = G(e, "detail.view");
	return q(t.version, "detail.view.version"), G(t.node, "detail.view.node"), t;
}
function Yd(e) {
	let t = G(e, "detail.form"), n = G(t.schema, "detail.form.schema");
	return {
		title: K(t.title, "detail.form.title"),
		schema: n,
		values: G(t.values, "detail.form.values"),
		state: qd(t.state, Rd, "detail.form.state"),
		...J(t, "description", (e) => K(e, "detail.form.description")),
		...J(t, "answeredBy", (e) => K(e, "detail.form.answeredBy")),
		...J(t, "answeredAt", (e) => K(e, "detail.form.answeredAt"))
	};
}
function Xd(e) {
	return Gd(e, "detail.files").map((e, t) => {
		let n = `detail.files[${t}]`, r = G(e, n);
		return {
			path: K(r.path, `${n}.path`),
			name: K(r.name, `${n}.name`),
			mime: K(r.mime, `${n}.mime`),
			...J(r, "title", (e) => K(e, `${n}.title`))
		};
	});
}
function Zd(e, t) {
	return typeof e == "string" ? e : typeof e == "number" ? uc(e) : Ud(t, "a duration string or nanosecond number");
}
function Qd(e, t) {
	return typeof e == "string" ? e : typeof e == "number" ? String(e) : Ud(t, "a string or number");
}
function $d(e) {
	let t = "detail.wait.policy", n = G(e, t), r = (e) => {
		let n = G(e, `${t}.backoff`);
		return {
			...J(n, "factor", (e) => q(e, `${t}.backoff.factor`)),
			...J(n, "max", (e) => Zd(e, `${t}.backoff.max`))
		};
	};
	return {
		...J(n, "until", (e) => K(e, `${t}.until`)),
		...J(n, "failWhen", (e) => K(e, `${t}.failWhen`)),
		...J(n, "interval", (e) => Zd(e, `${t}.interval`)),
		...J(n, "backoff", r),
		...J(n, "jitter", (e) => Qd(e, `${t}.jitter`)),
		...J(n, "timeout", (e) => Zd(e, `${t}.timeout`))
	};
}
function ef(e) {
	let t = G(e, "detail.wait");
	return {
		policy: $d(t.policy ?? {}),
		outcome: qd(t.outcome, Id, "detail.wait.outcome"),
		durationMs: tf(t.durationMs, "detail.wait.durationMs"),
		...t.outputs === void 0 ? {} : { outputs: t.outputs },
		...J(t, "expression", (e) => K(e, "detail.wait.expression")),
		...J(t, "cause", (e) => K(e, "detail.wait.cause")),
		...J(t, "error", (e) => K(e, "detail.wait.error")),
		...J(t, "trace", (e) => K(e, "detail.wait.trace"))
	};
}
function tf(e, t) {
	let n = q(e, t);
	return n >= 0 ? n : Ud(t, "non-negative");
}
function nf(e, t) {
	let n = G(e, t);
	K(n.name, `${t}.name`);
	for (let e of [
		"framework",
		"message",
		"command",
		"work_dir",
		"stdout",
		"stderr"
	]) n[e] !== void 0 && K(n[e], `${t}.${e}`);
	for (let e of [
		"passed",
		"failed",
		"timed_out",
		"warned",
		"skipped",
		"pending",
		"running"
	]) n[e] !== void 0 && Kd(n[e], `${t}.${e}`);
	return n.duration !== void 0 && tf(n.duration, `${t}.duration`), n.detail !== void 0 && G(n.detail, `${t}.detail`), n.children !== void 0 && Gd(n.children, `${t}.children`).forEach((e, n) => nf(e, `${t}.children[${n}]`)), {
		...n,
		name: K(n.name, `${t}.name`)
	};
}
function rf(e, t) {
	let n = `detail.attempts[${t}]`, r = G(e, n);
	return {
		attempt: q(r.attempt, `${n}.attempt`),
		status: K(r.status, `${n}.status`),
		...J(r, "error", (e) => K(e, `${n}.error`)),
		...J(r, "durationMs", (e) => tf(e, `${n}.durationMs`)),
		...J(r, "result", (e) => nf(e, `${n}.result`))
	};
}
function af(e) {
	let t = Gd(e, "detail.attempts").map(rf);
	return t.forEach((e, t) => {
		e.attempt !== t + 1 && Ud(`detail.attempts[${t}].attempt`, `the sequence number ${t + 1}`);
	}), t;
}
function of(e) {
	return Object.entries(G(e, "detail.exports")).map(([e, t]) => {
		let n = `detail.exports.${e}`, r = G(t, n);
		return {
			name: e,
			value: r.value,
			step: K(r.step, `${n}.step`)
		};
	});
}
function sf(e, t) {
	let n = `detail.events[${t}]`, r = G(e, n);
	return {
		type: qd(r.type, Ld, `${n}.type`),
		...J(r, "text", (e) => K(e, `${n}.text`)),
		...J(r, "url", (e) => K(e, `${n}.url`)),
		...J(r, "status", (e) => q(e, `${n}.status`)),
		...J(r, "detail", (e) => K(e, `${n}.detail`))
	};
}
function cf(e) {
	let t = G(e.step, "detail.step"), n = Object.fromEntries(Object.entries(e).filter(([e]) => !Vd.has(e)));
	return {
		step: {
			id: K(t.id, "detail.step.id"),
			kind: K(t.kind, "detail.step.kind")
		},
		...e.outputs === void 0 ? {} : { outputs: e.outputs },
		...J(e, "view", Jd),
		...J(e, "form", Yd),
		...J(e, "files", Xd),
		exports: e.exports == null ? [] : of(e.exports),
		...J(e, "wait", ef),
		attempts: af(e.attempts ?? []),
		events: Gd(e.events ?? [], "detail.events").map(sf),
		background: Kd(e.background ?? !1, "detail.background"),
		rest: n
	};
}
function lf(e) {
	if (!Wd(e) || e.step === void 0) return { kind: "none" };
	try {
		return {
			kind: "step",
			step: cf(e)
		};
	} catch (e) {
		if (e instanceof Hd) return {
			kind: "invalid",
			error: e.message
		};
		throw e;
	}
}
var uf = [
	"error",
	"warning",
	"info"
];
function df(e, t) {
	let n = G(e, t);
	return {
		kind: K(n.kind, `${t}.kind`),
		id: K(n.id, `${t}.id`),
		...J(n, "name", (e) => K(e, `${t}.name`))
	};
}
var ff = [
	"css",
	"xpath",
	"testId",
	"role",
	"text"
];
function pf(e, t) {
	let n = G(e, t), r = {
		url: K(n.url, `${t}.url`),
		...Object.assign({}, ...[...ff, "name"].map((e) => J(n, e, (n) => K(n, `${t}.${e}`))))
	}, i = ff.filter((e) => r[e] !== void 0);
	return i.length > 1 && Ud(t, `a target with at most one selector strategy (got ${i.join(", ")})`), r.name !== void 0 && r.role === void 0 && Ud(`${t}.name`, "paired with a role"), r;
}
function mf(e, t) {
	let n = G(e, t);
	return {
		src: K(n.src, `${t}.src`),
		x: q(n.x, `${t}.x`),
		y: q(n.y, `${t}.y`),
		width: q(n.width, `${t}.width`),
		height: q(n.height, `${t}.height`)
	};
}
function hf(e, t) {
	let n = `detail.violation.locations[${t}]`, r = G(e, n), i = {
		...J(r, "file", (e) => K(e, `${n}.file`)),
		...J(r, "line", (e) => q(e, `${n}.line`)),
		...J(r, "column", (e) => q(e, `${n}.column`)),
		...J(r, "end_line", (e) => q(e, `${n}.end_line`)),
		...J(r, "ref", (e) => K(e, `${n}.ref`)),
		...J(r, "entity", (e) => df(e, `${n}.entity`)),
		...J(r, "url", (e) => pf(e, `${n}.url`)),
		...J(r, "image", (e) => mf(e, `${n}.image`)),
		...J(r, "message", (e) => K(e, `${n}.message`))
	};
	return i.file || i.entity || i.url || i.image || i.message || Ud(n, "a location naming a file, entity, url, image or message"), i;
}
function gf(e) {
	let t = "detail.violation.rule", n = G(e, t);
	return {
		...J(n, "method", (e) => K(e, `${t}.method`)),
		...J(n, "description", (e) => K(e, `${t}.description`)),
		...J(n, "pattern", (e) => K(e, `${t}.pattern`)),
		...J(n, "package", (e) => K(e, `${t}.package`))
	};
}
function _f(e) {
	let t = "detail.violation", n = G(e, t);
	return {
		...J(n, "severity", (e) => qd(e, uf, `${t}.severity`)),
		...J(n, "message", (e) => K(e, `${t}.message`)),
		...J(n, "rule", gf),
		...J(n, "source", (e) => K(e, `${t}.source`)),
		...J(n, "file", (e) => K(e, `${t}.file`)),
		...J(n, "line", (e) => q(e, `${t}.line`)),
		locations: Gd(n.locations ?? [], `${t}.locations`).map(hf)
	};
}
function vf(e) {
	if (!Wd(e) || e.violation === void 0) return { kind: "none" };
	try {
		return {
			kind: "violation",
			violation: _f(e.violation)
		};
	} catch (e) {
		if (e instanceof Hd) return {
			kind: "invalid",
			error: e.message
		};
		throw e;
	}
}
function yf(e, t) {
	if (!Wd(e) || !(t in e)) return e;
	let n = Object.fromEntries(Object.entries(e).filter(([e]) => e !== t));
	return Object.keys(n).length > 0 ? n : void 0;
}
function bf(e) {
	return yf(e, "violation");
}
function xf(e) {
	let t = "detail.query.connection", n = G(e, t);
	return {
		name: K(n.name, `${t}.name`),
		type: K(n.type, `${t}.type`),
		...J(n, "host", (e) => K(e, `${t}.host`)),
		...J(n, "port", (e) => K(e, `${t}.port`)),
		...J(n, "user", (e) => K(e, `${t}.user`)),
		...J(n, "database", (e) => K(e, `${t}.database`))
	};
}
function Sf(e, t) {
	let n = `detail.query.batches[${t}]`, r = G(e, n);
	return {
		batch: q(r.batch, `${n}.batch`),
		run: q(r.run, `${n}.run`),
		...J(r, "rowsAffected", (e) => q(e, `${n}.rowsAffected`))
	};
}
function Cf(e) {
	let t = "detail.query.session", n = G(e, t);
	return {
		engine: K(n.engine, `${t}.engine`),
		...J(n, "sessionId", (e) => q(e, `${t}.sessionId`)),
		...J(n, "queryId", (e) => K(e, `${t}.queryId`)),
		...J(n, "server", (e) => K(e, `${t}.server`)),
		...J(n, "database", (e) => K(e, `${t}.database`)),
		...J(n, "user", (e) => K(e, `${t}.user`)),
		...J(n, "page", (e) => q(e, `${t}.page`))
	};
}
var wf = [
	"database",
	"user",
	"application",
	"clientHost",
	"state",
	"command",
	"waitType",
	"waitResource",
	"startedAt",
	"transactionStartedAt",
	"queryId",
	"sql",
	"taskId",
	"node",
	"action",
	"description",
	"cluster",
	"status",
	"totalRelation"
], Tf = /* @__PURE__ */ "sessionId.requestId.blockedBy.waitMs.elapsedMs.transactionMs.cpuMs.logicalReads.reads.writes.memoryBytes.openTransactions.percentComplete.estimatedRemainingMs.activeShardsPercent.unassignedShards.relocatingShards.pendingTasks.heapPercent.cpuPercent.searchActive.searchQueue.searchRejected.pages.rowsRead.totalHits".split("."), Ef = [
	"blocked",
	"cancellable",
	"cancelled"
];
function Df(e, t) {
	let n = `detail.query.diagnose[${t}]`, r = G(e, n), i = {
		sampledAt: K(r.sampledAt, `${n}.sampledAt`),
		engine: K(r.engine, `${n}.engine`)
	};
	for (let e of wf) Object.assign(i, J(r, e, (t) => K(t, `${n}.${e}`)));
	for (let e of Tf) Object.assign(i, J(r, e, (t) => q(t, `${n}.${e}`)));
	for (let e of Ef) Object.assign(i, J(r, e, (t) => Kd(t, `${n}.${e}`)));
	return i;
}
function Of(e) {
	let t = "detail.query", n = G(e, t);
	return {
		template: K(n.template, `${t}.template`),
		...J(n, "sql", (e) => K(e, `${t}.sql`)),
		...J(n, "arguments", (e) => Gd(e, `${t}.arguments`)),
		...J(n, "params", (e) => G(e, `${t}.params`)),
		...J(n, "queryFile", (e) => K(e, `${t}.queryFile`)),
		...J(n, "connection", xf),
		...J(n, "batches", (e) => Gd(e, `${t}.batches`).map(Sf)),
		...J(n, "session", Cf),
		...J(n, "diagnose", (e) => Gd(e, `${t}.diagnose`).map(Df)),
		...J(n, "diagnoseDropped", (e) => q(e, `${t}.diagnoseDropped`)),
		...J(n, "diagnoseError", (e) => K(e, `${t}.diagnoseError`))
	};
}
function kf(e) {
	if (!Wd(e) || e.query === void 0) return { kind: "none" };
	try {
		return {
			kind: "query",
			query: Of(e.query)
		};
	} catch (e) {
		if (e instanceof Hd) return {
			kind: "invalid",
			error: e.message
		};
		throw e;
	}
}
function Af(e) {
	return yf(e, "query");
}
function jf(e) {
	let t = Object.entries(e.params ?? {}), n = e.connection;
	return [
		...n ? [{
			title: "Connection",
			body: Mf(n)
		}] : [],
		{
			title: e.queryFile ? `Template (${e.queryFile})` : "Template",
			lang: "sql",
			body: e.template,
			...e.queryFile ? { source: e.queryFile } : {}
		},
		...e.sql ? [{
			title: "SQL",
			lang: "sql",
			body: e.sql
		}] : [],
		...t.length > 0 ? [{
			title: "Params",
			body: t.map(([e, t]) => `${e}=${Hf(t)}`).join("\n")
		}] : [],
		...e.arguments && e.arguments.length > 0 ? [{
			title: "Arguments",
			body: e.arguments.map((e, t) => `${t + 1}: ${Hf(e)}`).join("\n")
		}] : []
	];
}
function Mf(e) {
	let t = e.host && (e.port ? `${e.host}:${e.port}` : e.host);
	return [
		`${e.name} (${e.type})`,
		t && `host: ${t}`,
		e.user && `user: ${e.user}`,
		e.database && `db: ${e.database}`
	].filter(Boolean).join("\n");
}
function Nf(e) {
	let t = lf(e.detail);
	return t.kind === "step" ? t.step.form?.state : void 0;
}
function Pf(e) {
	return lf(e).kind !== "none";
}
var Ff = (e) => typeof e == "string", If = (e) => typeof e == "number" && Number.isFinite(e);
function Lf(e) {
	if (!Wd(e)) return {
		header: {},
		rest: e
	};
	let t = { ...e };
	delete t.key;
	let n = (e, n) => {
		let r = t[e];
		if (n(r)) return delete t[e], r;
	}, r = {}, i = (e, t) => {
		t !== void 0 && (r[e] = t);
	};
	n("name", Ff), i("kind", n("kind", Ff)), i("state", n("state", Ff)), i("startedAt", n("started_at", Ff)), i("finishedAt", n("finished_at", Ff)), i("durationNs", n("duration", If)), i("error", n("error", Ff));
	let a = n("origin", Wd);
	return a && (i("file", Ff(a.file) ? a.file : void 0), i("sectionPath", Ff(a.section_path) ? a.section_path : void 0), i("rowIndex", If(a.row_index) ? a.row_index : void 0), i("line", If(a.line) ? a.line : void 0)), {
		header: r,
		rest: Object.keys(t).length > 0 ? t : void 0
	};
}
function Rf(e) {
	return e.expression === void 0 ? e.outcome === "failed" && e.policy.failWhen ? "failWhen" : "until" : e.expression === e.policy.failWhen ? "failWhen" : "until";
}
function zf(e) {
	return /T(\d{2}:\d{2}:\d{2})/.exec(e)?.[1] ?? e;
}
function Bf(e) {
	return e <= 0 ? "0ms" : uc(e * 1e6);
}
function Vf(e) {
	let t = [e.backoff?.factor !== void 0 && `×${e.backoff.factor}`, e.backoff?.max && `up to ${e.backoff.max}`].filter(Boolean);
	return [
		e.interval && `every ${e.interval}`,
		t.length > 0 && `backoff ${t.join(" ")}`,
		e.jitter && `jitter ±${e.jitter}`,
		e.timeout && `timeout ${e.timeout}`
	].filter(Boolean).join(" · ");
}
function Hf(e) {
	return e === void 0 ? "" : typeof e == "string" ? e : JSON.stringify(e);
}
function Uf(e) {
	let { policy: t } = e;
	return {
		title: "Wait",
		body: [
			`outcome: ${e.outcome}`,
			`elapsed: ${Bf(e.durationMs)}`,
			`policy: ${Vf(t)}`,
			t.until && `until: ${t.until}`,
			t.failWhen && `failWhen: ${t.failWhen}`,
			e.expression && `decided by: ${e.expression}`,
			e.cause && `cause: ${e.cause}`,
			e.error && `error: ${e.error}`,
			e.trace && `trace: ${e.trace}`,
			e.outputs !== void 0 && `outputs: ${JSON.stringify(e.outputs)}`
		].filter(Boolean).join("\n")
	};
}
function Wf(e) {
	return `${[
		`#${e.attempt}`,
		e.status,
		e.durationMs !== void 0 && Bf(e.durationMs)
	].filter(Boolean).join(" ")}${e.error ? ` — ${e.error}` : ""}`;
}
function Gf(e) {
	let t = [
		e.status,
		e.text,
		e.url
	].filter((e) => e !== void 0).join(" ");
	return `[${e.type}]${t ? ` ${t}` : ""}${e.detail ? ` — ${e.detail}` : ""}`;
}
function Kf(e) {
	return [
		...e.outputs === void 0 ? [] : [{
			title: "Outputs",
			body: JSON.stringify(e.outputs, null, 2),
			lang: "json"
		}],
		...e.wait ? [Uf(e.wait)] : [],
		...e.attempts.length > 0 ? [{
			title: "Attempts",
			body: e.attempts.map(Wf).join("\n")
		}] : [],
		...e.exports.length > 0 ? [{
			title: "Exports",
			body: e.exports.map((e) => `${e.name}=${Hf(e.value)} (from ${e.step})`).join("\n")
		}] : [],
		...e.events.length > 0 ? [{
			title: "Events",
			body: e.events.map(Gf).join("\n")
		}] : []
	];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/charts/chart-palette.js
var qf = [
	{
		index: 1,
		hue: "sky",
		hex: "#0284c7"
	},
	{
		index: 2,
		hue: "amber",
		hex: "#d97706"
	},
	{
		index: 3,
		hue: "rose",
		hex: "#e11d48"
	},
	{
		index: 4,
		hue: "violet",
		hex: "#7c3aed"
	},
	{
		index: 5,
		hue: "emerald",
		hex: "#059669"
	},
	{
		index: 6,
		hue: "indigo",
		hex: "#6366f1"
	},
	{
		index: 7,
		hue: "teal",
		hex: "#0d9488"
	}
];
function Jf(e) {
	if (!Number.isInteger(e) || e < 0) throw Error(`chartColor: index must be a non-negative integer, got ${e}`);
	let t = qf[e % qf.length];
	return `var(--chart-${t.index}, ${t.hex})`;
}
var Yf = {
	text: "var(--foreground, #111827)",
	axis: "var(--chart-axis, var(--muted-foreground, #6b7280))",
	grid: "var(--chart-grid, var(--border, #e5e7eb))",
	surface: "var(--background, #ffffff)",
	other: "var(--muted-foreground, #6b7280)"
};
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/charts/chart-scale.js
function Xf(e) {
	return Math.round(e * 100) / 100;
}
var Zf = new Intl.NumberFormat("en-US", { maximumFractionDigits: 2 });
function Qf(e) {
	return Zf.format(e);
}
function $f(e, t, n) {
	if (!Number.isFinite(t) || t <= 0) throw Error(`${e}: width must be a positive number, got ${t}`);
	if (n !== void 0 && (!Number.isFinite(n) || n <= 0)) throw Error(`${e}: height must be a positive number, got ${n}`);
}
function ep(e, t, n) {
	if (!Number.isFinite(n)) throw Error(`${e}: value for "${t}" must be finite, got ${n}`);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/charts/chart-marks.js
var tp = {
	display: "block",
	maxWidth: "100%",
	height: "auto",
	overflow: "visible",
	fontVariantNumeric: "tabular-nums"
};
function np({ width: e, height: t, label: n, title: r, className: i, children: a }) {
	return /* @__PURE__ */ (0, z.jsxs)("svg", {
		"aria-label": n,
		className: i,
		fontSize: 11,
		height: t,
		role: "img",
		style: tp,
		viewBox: `0 0 ${e} ${t}`,
		width: e,
		xmlns: "http://www.w3.org/2000/svg",
		children: [r !== void 0 && /* @__PURE__ */ (0, z.jsx)("title", { children: r }), a]
	});
}
function rp({ width: e, height: t, className: n }) {
	return /* @__PURE__ */ (0, z.jsxs)(np, {
		className: n,
		height: t,
		label: "No data",
		width: e,
		children: [/* @__PURE__ */ (0, z.jsx)("rect", {
			fill: "none",
			height: Math.max(0, t - 2),
			rx: 4,
			stroke: Yf.grid,
			strokeDasharray: "4 3",
			width: Math.max(0, e - 2),
			x: 1,
			y: 1
		}), /* @__PURE__ */ (0, z.jsx)("text", {
			dominantBaseline: "central",
			fill: Yf.axis,
			fontSize: Math.min(11, t * .6),
			textAnchor: "middle",
			x: e / 2,
			y: t / 2,
			children: "No data"
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/charts/Sparkline.js
function ip({ values: e, width: t, height: n, color: r = Jf(0), className: i }) {
	if ($f("Sparkline", t, n), e.forEach((e, t) => ep("Sparkline", `#${t}`, e)), e.length === 0) return /* @__PURE__ */ (0, z.jsx)(rp, {
		className: i,
		height: n,
		width: t
	});
	let a = Math.min(4, Math.max(1.5, n / 8)), o = a + 1, s = Math.min(...e), c = Math.max(...e), l = (r) => {
		let i = e.length === 1 ? t / 2 : o + r / (e.length - 1) * (t - o * 2), a = c === s ? n / 2 : n - o - (e[r] - s) / (c - s) * (n - o * 2);
		return [Xf(i), Xf(a)];
	}, u = e.map((e, t) => l(t)), [d, f] = u[u.length - 1], p = `${Qf(e[0])} → ${Qf(e[e.length - 1])} (min ${Qf(s)}, max ${Qf(c)})`;
	return /* @__PURE__ */ (0, z.jsxs)(np, {
		className: i,
		height: n,
		label: p,
		title: p,
		width: t,
		children: [u.length > 1 && /* @__PURE__ */ (0, z.jsx)("polyline", {
			fill: "none",
			points: u.map((e) => e.join(",")).join(" "),
			stroke: r,
			strokeLinecap: "round",
			strokeLinejoin: "round",
			strokeWidth: 2
		}), /* @__PURE__ */ (0, z.jsx)("circle", {
			cx: d,
			cy: f,
			fill: r,
			r: Xf(a),
			stroke: Yf.surface,
			strokeWidth: 2
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/StepFilesView.js
var ap = "h-[calc(100cqh-4.5rem)] min-h-96", op = "inline-flex items-center gap-1 text-xs text-primary hover:underline";
function sp({ file: e, url: t, preview: n }) {
	let r = e.title ?? e.name;
	switch (n) {
		case "html": return /* @__PURE__ */ (0, z.jsx)("iframe", {
			src: t,
			title: r,
			sandbox: "allow-scripts",
			className: `${ap} w-full rounded border border-border bg-white`
		});
		case "pdf": return /* @__PURE__ */ (0, z.jsx)("object", {
			data: t,
			type: "application/pdf",
			"aria-label": r,
			className: `${ap} w-full rounded border border-border`,
			children: /* @__PURE__ */ (0, z.jsx)("span", {
				className: "text-xs text-muted-foreground",
				children: "This browser cannot preview PDFs; use the download link."
			})
		});
		case "image": return /* @__PURE__ */ (0, z.jsx)("img", {
			src: t,
			alt: r,
			className: "max-h-96 max-w-full rounded border border-border object-contain"
		});
		case "none": return null;
	}
}
function cp({ files: e, fileUrl: t }) {
	return e.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "min-w-0 space-y-3",
		"data-step-files": "",
		children: e.map((e) => {
			let n = t(e.path), r = zd(e.mime);
			return /* @__PURE__ */ (0, z.jsxs)("figure", {
				className: "min-w-0 space-y-1.5",
				"data-step-file": e.name,
				children: [/* @__PURE__ */ (0, z.jsxs)("figcaption", {
					className: "flex flex-wrap items-center gap-x-3 gap-y-1",
					children: [
						/* @__PURE__ */ (0, z.jsx)("span", {
							className: "text-sm font-medium",
							"data-file-title": "",
							children: e.title ?? e.name
						}),
						/* @__PURE__ */ (0, z.jsxs)("span", {
							className: "text-[11px] text-muted-foreground",
							children: [
								e.name,
								" · ",
								e.mime
							]
						}),
						r === "html" && /* @__PURE__ */ (0, z.jsxs)("a", {
							className: op,
							href: n,
							target: "_blank",
							rel: "noopener noreferrer",
							"data-file-open": "",
							children: [/* @__PURE__ */ (0, z.jsx)(jn, { "aria-hidden": !0 }), " Open"]
						}),
						/* @__PURE__ */ (0, z.jsxs)("a", {
							className: op,
							href: n,
							download: e.name,
							"data-file-download": "",
							children: [/* @__PURE__ */ (0, z.jsx)(Ke, { "aria-hidden": !0 }), " Download"]
						})
					]
				}), /* @__PURE__ */ (0, z.jsx)(sp, {
					file: e,
					url: n,
					preview: r
				})]
			}, e.path);
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/stepKindViews.js
var lp = "border-red-500/60 bg-red-500/10 text-red-700 dark:text-red-400";
function up({ name: e, title: t, aside: n, children: r }) {
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		className: "min-w-0 space-y-1.5",
		"data-step-section": e,
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center gap-2",
			children: [/* @__PURE__ */ (0, z.jsx)("div", {
				className: "text-[10px] uppercase tracking-wide text-muted-foreground",
				children: t
			}), n]
		}), r]
	});
}
var dp = {
	answered: {
		label: "Answered",
		tone: "success"
	},
	rejected: {
		label: "Rejected",
		tone: "warning"
	},
	supplied: {
		label: "Supplied",
		tone: "info"
	},
	unanswered: {
		label: "Not answered",
		tone: "danger"
	}
}, fp = () => {};
function pp({ state: e, size: t }) {
	let { label: n, tone: r } = dp[e];
	return /* @__PURE__ */ (0, z.jsx)(P, {
		tone: r,
		clickToCopy: !1,
		...t ? { size: t } : {},
		children: n
	});
}
function mp({ node: e }) {
	if (e.waiting) return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "flex shrink-0 items-center",
		"data-step-badge": "",
		children: /* @__PURE__ */ (0, z.jsx)(P, {
			tone: "warning",
			size: "xs",
			icon: ir,
			clickToCopy: !1,
			children: "Awaiting answer"
		})
	});
	let t = Nf(e);
	return t ? /* @__PURE__ */ (0, z.jsx)("span", {
		className: "flex shrink-0 items-center",
		"data-step-badge": "",
		children: /* @__PURE__ */ (0, z.jsx)(pp, {
			state: t,
			size: "xs"
		})
	}) : null;
}
function hp({ form: e }) {
	let t = [e.answeredBy && `by ${e.answeredBy}`, e.answeredAt && `at ${zf(e.answeredAt)}`].filter(Boolean).join(" ");
	return /* @__PURE__ */ (0, z.jsxs)(up, {
		name: "form",
		title: "Form",
		aside: /* @__PURE__ */ (0, z.jsx)(pp, { state: e.state }),
		children: [
			/* @__PURE__ */ (0, z.jsx)("div", {
				className: "text-sm font-medium",
				children: e.title
			}),
			e.description ? /* @__PURE__ */ (0, z.jsx)("div", {
				className: "text-xs text-muted-foreground",
				children: e.description
			}) : null,
			t ? /* @__PURE__ */ (0, z.jsx)("div", {
				className: "text-[11px] text-muted-foreground",
				children: t
			}) : null,
			/* @__PURE__ */ (0, z.jsx)(le, {
				schema: e.schema,
				value: e.values,
				onChange: fp,
				readOnly: !0
			})
		]
	});
}
function gp({ children: e }) {
	return /* @__PURE__ */ (0, z.jsx)(up, {
		name: "pending-form",
		title: "Form",
		aside: /* @__PURE__ */ (0, z.jsx)(P, {
			tone: "warning",
			size: "xs",
			icon: ir,
			clickToCopy: !1,
			children: "Awaiting answer"
		}),
		children: e
	});
}
function _p({ name: e, keyLabel: t, rows: n }) {
	return /* @__PURE__ */ (0, z.jsxs)("table", {
		className: "w-full table-fixed border-collapse text-left text-[11px]",
		[`data-query-${e}`]: "",
		children: [/* @__PURE__ */ (0, z.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, z.jsxs)("tr", {
				className: "border-b border-border",
				children: [/* @__PURE__ */ (0, z.jsx)("th", {
					className: "w-[28%] py-1 pr-2 font-medium",
					children: t
				}), /* @__PURE__ */ (0, z.jsx)("th", {
					className: "py-1 font-medium",
					children: "Value"
				})]
			})
		}), /* @__PURE__ */ (0, z.jsx)("tbody", {
			className: "font-mono",
			children: n.map(([e, t]) => /* @__PURE__ */ (0, z.jsxs)("tr", {
				className: "border-b border-border/60 align-top last:border-0",
				children: [/* @__PURE__ */ (0, z.jsx)("td", {
					className: "break-words py-1 pr-2",
					children: e
				}), /* @__PURE__ */ (0, z.jsx)("td", {
					className: "break-all py-1",
					children: Hf(t)
				})]
			}, e))
		})]
	});
}
function vp({ query: e }) {
	return /* @__PURE__ */ (0, z.jsxs)(up, {
		name: "query",
		title: "Query",
		children: [
			/* @__PURE__ */ (0, z.jsx)(yp, { query: e }),
			/* @__PURE__ */ (0, z.jsx)(xp, { query: e }),
			/* @__PURE__ */ (0, z.jsx)(Sp, {
				params: e.params,
				args: e.arguments
			}),
			/* @__PURE__ */ (0, z.jsx)(Cp, { query: e })
		]
	});
}
function yp({ query: e }) {
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [(e.connection || e.session) && /* @__PURE__ */ (0, z.jsx)(Dp, {
		connection: e.connection,
		session: e.session
	}), e.queryFile ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "break-all font-mono text-[11px] text-muted-foreground",
		title: e.queryFile,
		children: e.queryFile
	}) : null] });
}
function bp(e) {
	return [{
		id: "template",
		label: "Template",
		title: "The query as authored, with its params references"
	}, e ? {
		id: "sql",
		label: "SQL",
		title: "The statement issued, params bound to driver placeholders"
	} : {
		id: "sql",
		label: "SQL",
		title: "No issued statement was recorded",
		disabled: !0
	}];
}
function xp({ query: e }) {
	let [t, n] = (0, R.useState)("template"), r = bp(!!e.sql);
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "min-w-0",
		"data-query-code": t,
		children: /* @__PURE__ */ (0, z.jsx)(Ie, {
			language: "sql",
			source: t === "sql" && e.sql ? e.sql : e.template,
			copyable: !0,
			toolbar: /* @__PURE__ */ (0, z.jsx)(ut, {
				size: "sm",
				value: t,
				options: r,
				onChange: n,
				"aria-label": "Query view"
			})
		})
	});
}
function Sp({ params: e, args: t }) {
	let n = Object.entries(e ?? {}), r = (t ?? []).map((e, t) => [String(t + 1), e]);
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [n.length > 0 && /* @__PURE__ */ (0, z.jsx)(_p, {
		name: "params",
		keyLabel: "Param",
		rows: n
	}), r.length > 0 && /* @__PURE__ */ (0, z.jsx)(_p, {
		name: "arguments",
		keyLabel: "Argument",
		rows: r
	})] });
}
function Cp({ query: e }) {
	let { batches: t } = e;
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [t && t.length > 0 && /* @__PURE__ */ (0, z.jsx)(kp, { batches: t }), (e.diagnose || e.diagnoseError) && /* @__PURE__ */ (0, z.jsx)(Hp, {
		samples: e.diagnose ?? [],
		dropped: e.diagnoseDropped,
		error: e.diagnoseError,
		engine: e.session?.engine
	})] });
}
var wp = "commons-db-query-", Tp = 8;
function Ep({ engine: e, sessionId: t, queryId: n }) {
	switch (e) {
		case "clickhouse": return n ? `query ${n}` : void 0;
		case "opensearch": return n ? `search ${n.replace(wp, "").slice(0, Tp)}` : void 0;
	}
	if (t !== void 0) switch (e) {
		case "sqlserver": return `spid ${t}`;
		case "postgres": return `pid ${t}`;
		case "mysql": return `conn ${t}`;
		default: return `${e} ${t}`;
	}
}
function Dp({ connection: e, session: t }) {
	let n = [
		["host", e?.host && e.port ? `${e.host}:${e.port}` : e?.host],
		["user", e?.user],
		["db", e?.database],
		["server", t?.server]
	], r = t && Ep(t);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-w-0 flex-wrap items-center gap-1.5 text-[11px]",
		"data-query-connection": "",
		children: [
			/* @__PURE__ */ (0, z.jsx)(Yn, {
				className: "shrink-0 text-muted-foreground",
				"aria-hidden": !0
			}),
			e && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "font-medium",
				children: e.name
			}),
			e && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "text-muted-foreground",
				children: e.type
			}),
			r && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "inline-flex min-w-0",
				"data-query-session": "",
				title: t?.queryId,
				children: /* @__PURE__ */ (0, z.jsx)(P, {
					size: "xs",
					tone: "info",
					maxWidth: 40,
					children: r
				})
			}),
			n.map(([e, t]) => t ? /* @__PURE__ */ (0, z.jsx)("span", {
				className: "inline-flex min-w-0",
				"data-query-target": e,
				children: /* @__PURE__ */ (0, z.jsx)(P, {
					variant: "label",
					size: "xs",
					label: e,
					value: t,
					maxWidth: 48
				})
			}, e) : null)
		]
	});
}
function Op({ batch: e, run: t }) {
	return t > 1 ? `batch ${e} run ${t}` : `batch ${e}`;
}
function kp({ batches: e }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex min-w-0 flex-wrap gap-1",
		"data-query-batches": "",
		children: e.map((e) => /* @__PURE__ */ (0, z.jsxs)(P, {
			size: "xs",
			clickToCopy: !1,
			tone: "success",
			children: [
				Op(e),
				" done",
				e.rowsAffected === void 0 ? "" : ` · ${e.rowsAffected} row(s)`
			]
		}, `${e.batch}:${e.run}`))
	});
}
var Ap = ["postgres"], jp = [
	{
		label: "State",
		value: (e) => e.state || e.command || "unknown"
	},
	{
		label: "Elapsed",
		value: (e) => Bf(e.elapsedMs ?? 0)
	},
	{
		label: "CPU",
		hiddenFor: Ap,
		value: (e) => Bf(e.cpuMs ?? 0)
	},
	{
		label: "Logical reads",
		hiddenFor: Ap,
		value: (e) => Ee(e.logicalReads ?? 0)
	},
	{
		label: "Reads",
		hiddenFor: Ap,
		value: (e) => Ee(e.reads ?? 0)
	},
	{
		label: "Writes",
		hiddenFor: Ap,
		value: (e) => Ee(e.writes ?? 0)
	},
	{
		label: "Memory",
		hiddenFor: Ap,
		value: (e) => F(e.memoryBytes ?? 0)
	},
	{
		label: "Wait",
		value: (e) => e.waitType ? `${e.waitType}${e.waitMs ? ` ${Bf(e.waitMs)}` : ""}` : "none",
		tone: (e) => e.waitType ? "warning" : "neutral"
	},
	{
		label: "Blocked by",
		value: (e) => String(e.blockedBy),
		tone: () => "danger",
		when: (e) => (e.blockedBy ?? 0) > 0
	}
], Mp = "–", Np = {
	green: "success",
	yellow: "warning",
	red: "danger"
}, Pp = (e, t) => e === void 0 ? Mp : t(e), Fp = (e) => Pp(e, (e) => `${e}%`), Ip = [
	{
		label: "State",
		value: (e) => e.state || "unknown"
	},
	{
		label: "Elapsed",
		value: (e) => Pp(e.elapsedMs, Bf)
	},
	{
		label: "CPU",
		value: (e) => Pp(e.cpuMs, Bf)
	},
	{
		label: "Memory",
		value: (e) => Pp(e.memoryBytes, F)
	},
	{
		label: "Cluster",
		value: (e) => e.status ?? "unknown",
		tone: (e) => Np[e.status ?? ""] ?? "neutral"
	},
	{
		label: "Heap %",
		value: (e) => Fp(e.heapPercent)
	},
	{
		label: "Node CPU %",
		value: (e) => Fp(e.cpuPercent)
	},
	{
		label: "Search queue",
		value: (e) => Pp(e.searchQueue, Ee)
	},
	{
		label: "Rejected",
		value: (e) => Ee(e.searchRejected ?? 0),
		tone: () => "danger",
		when: (e) => (e.searchRejected ?? 0) > 0
	}
], Lp = [{
	key: "cpu",
	label: "CPU",
	hiddenFor: Ap,
	read: (e) => e.cpuMs ?? 0
}, {
	key: "logicalReads",
	label: "Logical reads",
	hiddenFor: Ap,
	read: (e) => e.logicalReads ?? 0
}], Rp = [{
	key: "heapPercent",
	label: "Heap %",
	read: (e) => e.heapPercent ?? 0
}, {
	key: "searchQueue",
	label: "Search queue",
	read: (e) => e.searchQueue ?? 0
}], zp = (e, t) => `${e} ${t}${e === 1 ? "" : "s"}`;
function Bp(e) {
	if (e.engine === "opensearch") {
		let { rowsRead: t, totalHits: n, pages: r } = e;
		if (t === void 0) return;
		let i = r === void 0 ? "" : ` · ${zp(r, "page")}`;
		return e.totalRelation === "gte" || !n ? { label: `${Ee(t)} rows${i}` } : {
			label: `${Ee(t)} / ${Ee(n)}${i}`,
			percent: e.percentComplete ?? Math.min(100, t / n * 100)
		};
	}
	if (!e.percentComplete) return;
	let t = e.estimatedRemainingMs ? ` · ${Bf(e.estimatedRemainingMs)} remaining` : "";
	return {
		label: `${e.percentComplete}%${t}`,
		percent: e.percentComplete
	};
}
function Vp({ progress: e }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-0.5",
		"data-query-progress": "",
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "text-[11px] tabular-nums text-muted-foreground",
			children: e.label
		}), e.percent === void 0 ? /* @__PURE__ */ (0, z.jsx)("div", {
			role: "progressbar",
			"aria-label": "Query progress",
			className: "h-2 w-full overflow-hidden rounded-full bg-muted",
			children: /* @__PURE__ */ (0, z.jsx)("div", { className: "h-full w-1/3 animate-pulse rounded-full bg-primary" })
		}) : /* @__PURE__ */ (0, z.jsx)(qr, {
			label: "Query progress",
			total: 100,
			segments: [{
				count: e.percent,
				color: "bg-primary",
				label: "complete"
			}],
			formatValue: (e) => `${e}%`
		})]
	});
}
function Hp({ samples: e, dropped: t, error: n, engine: r }) {
	let i = e[e.length - 1], a = i?.engine ?? r, o = a === "opensearch" ? Ip : jp, s = a === "opensearch" ? Rp : Lp, c = i && Bp(i), l = (e) => !(a && e.hiddenFor?.includes(a)), u = `${e.length} sample${e.length === 1 ? "" : "s"}${t ? ` · ${t} older dropped` : ""}`;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "min-w-0 space-y-1.5",
		"data-query-diagnose": "",
		children: [n && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-start gap-1.5 text-[11px] text-yellow-700 dark:text-yellow-400",
			"data-query-diagnose-error": "",
			children: [/* @__PURE__ */ (0, z.jsx)(E, {
				className: "mt-px shrink-0",
				"aria-hidden": !0
			}), /* @__PURE__ */ (0, z.jsx)("span", {
				className: "min-w-0 break-words",
				children: n
			})]
		}), i && /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
			/* @__PURE__ */ (0, z.jsx)("div", {
				className: "text-[10px] uppercase tracking-wide text-muted-foreground",
				"data-query-diagnose-count": "",
				children: u
			}),
			/* @__PURE__ */ (0, z.jsx)("div", {
				className: "grid grid-cols-[repeat(auto-fill,minmax(5.5rem,1fr))] gap-1",
				children: o.filter((e) => l(e) && (e.when?.(i) ?? !0)).map((e) => /* @__PURE__ */ (0, z.jsx)(U, {
					label: e.label,
					value: e.value(i),
					tone: e.tone?.(i) ?? "neutral"
				}, e.label))
			}),
			c && /* @__PURE__ */ (0, z.jsx)(Vp, { progress: c }),
			i.waitResource && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "break-all font-mono text-[11px] text-muted-foreground",
				"data-query-diagnose-wait-resource": "",
				children: i.waitResource
			}),
			e.length > 1 && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "flex flex-wrap gap-3",
				children: s.filter(l).map((t) => /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "flex items-center gap-1.5 text-[10px] text-muted-foreground",
					"data-query-spark": t.key,
					children: [/* @__PURE__ */ (0, z.jsx)("span", { children: t.label }), /* @__PURE__ */ (0, z.jsx)(ip, {
						values: e.map(t.read),
						width: 96,
						height: 22
					})]
				}, t.key))
			})
		] })]
	});
}
var Up = {
	satisfied: {
		label: "Satisfied",
		tone: "success"
	},
	failed: {
		label: "Failed",
		tone: "danger"
	},
	timeout: {
		label: "Timed out",
		tone: "warning"
	}
};
function Wp({ condition: e, expression: t, decisive: n, wait: r }) {
	let { label: i, tone: a } = Up[r.outcome];
	return /* @__PURE__ */ (0, z.jsxs)("li", {
		className: "flex min-w-0 items-center gap-2",
		"data-wait-condition": e,
		...n ? { "data-wait-decisive": "" } : {},
		children: [
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "w-14 shrink-0 text-muted-foreground",
				children: e
			}),
			/* @__PURE__ */ (0, z.jsx)("code", {
				className: "min-w-0 shrink break-words font-mono",
				children: t
			}),
			n && /* @__PURE__ */ (0, z.jsx)(P, {
				size: "xs",
				clickToCopy: !1,
				tone: a,
				children: i
			})
		]
	});
}
function Gp({ wait: e, onViewOutputs: t }) {
	let { policy: n } = e, r = Vf(n), i = Rf(e), a = e.outputs !== void 0 && !t;
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		className: "min-w-0 text-[11px]",
		"data-step-section": "wait",
		children: [
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex min-w-0 items-center gap-2",
				"data-wait-summary": "",
				children: [
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "shrink-0 text-muted-foreground",
						children: "Wait"
					}),
					/* @__PURE__ */ (0, z.jsx)(P, {
						size: "xs",
						clickToCopy: !1,
						children: Bf(e.durationMs)
					}),
					e.outputs !== void 0 && t && /* @__PURE__ */ (0, z.jsx)(N, {
						type: "button",
						variant: "link",
						size: "sm",
						className: "h-auto px-0 text-[11px]",
						onClick: t,
						children: "View outputs"
					})
				]
			}),
			/* @__PURE__ */ (0, z.jsxs)("ul", {
				className: "mt-1 space-y-0.5",
				"data-wait-conditions": "",
				children: [/* @__PURE__ */ (0, z.jsx)(Wp, {
					condition: "until",
					expression: n.until ?? "Service readiness",
					decisive: i === "until",
					wait: e
				}), n.failWhen && /* @__PURE__ */ (0, z.jsx)(Wp, {
					condition: "failWhen",
					expression: n.failWhen,
					decisive: i === "failWhen",
					wait: e
				})]
			}),
			(r || e.error || e.trace || a) && /* @__PURE__ */ (0, z.jsxs)("details", {
				className: "mt-1 text-muted-foreground",
				open: e.outcome !== "satisfied",
				children: [/* @__PURE__ */ (0, z.jsx)("summary", {
					className: "cursor-pointer",
					children: "Wait details"
				}), /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "mt-1 space-y-1 break-words",
					children: [
						r && /* @__PURE__ */ (0, z.jsx)("p", { children: r }),
						e.error && /* @__PURE__ */ (0, z.jsx)("p", {
							className: "text-destructive",
							children: e.error
						}),
						e.trace && /* @__PURE__ */ (0, z.jsx)("pre", {
							className: "whitespace-pre-wrap",
							children: e.trace
						}),
						a && /* @__PURE__ */ (0, z.jsxs)("div", {
							className: "min-w-0",
							"data-wait-outputs": "",
							children: [/* @__PURE__ */ (0, z.jsx)("div", {
								className: "text-[10px] uppercase tracking-wide",
								children: "Outputs"
							}), /* @__PURE__ */ (0, z.jsx)(Fe, {
								data: e.outputs,
								defaultOpenDepth: 1
							})]
						})
					]
				})]
			})
		]
	});
}
var Kp = {
	passed: "success",
	failed: "danger",
	warned: "warning",
	timedout: "warning",
	running: "info"
};
function qp(e) {
	return e.split("/").filter(Boolean).at(-1) ?? e;
}
function Jp({ rowIndex: e, line: t }) {
	return e === void 0 ? t === void 0 ? void 0 : `line ${t}` : `step #${e}`;
}
function Yp({ header: e, stepKind: t }) {
	let n = [Jp(e), e.sectionPath].filter(Boolean).join(" · "), r = e.kind === t ? void 0 : e.kind, i = Xp(e);
	return !e.file && !n && !r && !e.state && !i && e.durationNs === void 0 ? null : /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "min-w-0 space-y-1",
		"data-execution-header": "",
		children: [(e.file || n) && /* @__PURE__ */ (0, z.jsx)(Zp, {
			file: e.file,
			place: n
		}), /* @__PURE__ */ (0, z.jsx)(Qp, {
			kind: r,
			state: e.state,
			window: i,
			durationNs: e.durationNs
		})]
	});
}
function Xp({ startedAt: e, finishedAt: t }) {
	if (e) return t ? `${zf(e)} → ${zf(t)}` : `started ${zf(e)}`;
}
function Zp({ file: e, place: t }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-w-0 flex-wrap items-baseline gap-x-1.5 text-xs",
		children: [
			e && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "font-medium",
				title: e,
				children: qp(e)
			}),
			e && t && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "text-muted-foreground",
				children: "·"
			}),
			t && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "min-w-0 break-words text-muted-foreground",
				children: t
			})
		]
	});
}
function Qp({ kind: e, state: t, window: n, durationNs: r }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-w-0 flex-wrap items-center gap-2 text-[11px] text-muted-foreground",
		children: [
			e && /* @__PURE__ */ (0, z.jsx)(P, {
				size: "xs",
				clickToCopy: !1,
				children: e
			}),
			t && /* @__PURE__ */ (0, z.jsx)(P, {
				size: "xs",
				clickToCopy: !1,
				tone: Kp[t] ?? "neutral",
				children: t
			}),
			n && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "font-mono",
				children: n
			}),
			r !== void 0 && /* @__PURE__ */ (0, z.jsx)("span", { children: uc(r) })
		]
	});
}
function $p({ title: e, texts: t, references: n = [] }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		"data-failure-callout": "",
		children: /* @__PURE__ */ (0, z.jsx)(a, {
			title: e,
			diagnostics: {
				message: t.join("\n"),
				context: n.map(({ label: e, value: t }) => [e, t])
			}
		})
	});
}
function em(e, t) {
	let n = /* @__PURE__ */ new Map();
	return e.map((e) => {
		let r = t(e), i = n.get(r) ?? 0;
		return n.set(r, i + 1), {
			key: `${r}#${i}`,
			item: e
		};
	});
}
function tm({ type: e, status: t, text: n, url: r, detail: i }) {
	return [
		e,
		t,
		n,
		r,
		i
	].join(":");
}
function nm(e) {
	return e.children?.length ? e.children.flatMap(nm) : e.failed || e.timed_out ? [e] : [];
}
function rm({ node: e }) {
	let t = e.children?.length ? nm(e) : [];
	return t.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)(up, {
		name: "failed-tests",
		title: `Failed tests (${t.length})`,
		children: /* @__PURE__ */ (0, z.jsx)("ul", {
			className: "space-y-1.5",
			children: em(t, (e) => e.task_id ?? e.name).map(({ key: e, item: t }) => /* @__PURE__ */ (0, z.jsxs)("li", {
				className: M("space-y-0.5 rounded border px-2 py-1.5", lp),
				"data-failed-test": t.name,
				children: [/* @__PURE__ */ (0, z.jsxs)("div", {
					className: "flex min-w-0 items-baseline gap-2 text-sm",
					children: [
						/* @__PURE__ */ (0, z.jsx)("span", {
							className: "min-w-0 break-words font-medium",
							children: t.name
						}),
						t.file && /* @__PURE__ */ (0, z.jsx)("span", {
							className: "shrink-0 font-mono text-[11px] opacity-80",
							children: t.line ? `${t.file}:${t.line}` : t.file
						}),
						t.duration !== void 0 && /* @__PURE__ */ (0, z.jsx)("span", {
							className: "ml-auto shrink-0 text-[11px] opacity-80",
							children: uc(t.duration)
						})
					]
				}), t.message && /* @__PURE__ */ (0, z.jsx)("pre", {
					className: "whitespace-pre-wrap break-words font-mono text-xs",
					children: t.message
				})]
			}, e))
		})
	});
}
function im({ exports: e }) {
	return /* @__PURE__ */ (0, z.jsxs)("table", {
		className: "w-full table-fixed border-collapse text-left text-[11px]",
		children: [/* @__PURE__ */ (0, z.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, z.jsxs)("tr", {
				className: "border-b border-border",
				children: [
					/* @__PURE__ */ (0, z.jsx)("th", {
						className: "w-[28%] py-1 pr-2 font-medium",
						children: "Name"
					}),
					/* @__PURE__ */ (0, z.jsx)("th", {
						className: "py-1 pr-2 font-medium",
						children: "Value"
					}),
					/* @__PURE__ */ (0, z.jsx)("th", {
						className: "w-[18%] py-1 font-medium",
						children: "Step"
					})
				]
			})
		}), /* @__PURE__ */ (0, z.jsx)("tbody", {
			className: "font-mono",
			children: e.map((e) => /* @__PURE__ */ (0, z.jsxs)("tr", {
				className: "border-b border-border/60 align-top last:border-0",
				children: [
					/* @__PURE__ */ (0, z.jsx)("td", {
						className: "break-words py-1 pr-2",
						children: e.name
					}),
					/* @__PURE__ */ (0, z.jsx)("td", {
						className: "break-all py-1 pr-2",
						children: Hf(e.value)
					}),
					/* @__PURE__ */ (0, z.jsx)("td", {
						className: "break-words py-1 text-muted-foreground",
						children: e.step
					})
				]
			}, e.name))
		})]
	});
}
function am(e) {
	return e.type === "alert" || e.type === "pageerror" || e.type === "response" && (e.status ?? 0) >= 400;
}
function om({ event: e }) {
	let t = am(e);
	return /* @__PURE__ */ (0, z.jsxs)("li", {
		className: M("space-y-0.5 rounded border px-2 py-1 text-[11px]", t ? lp : "border-border"),
		"data-event-type": e.type,
		children: [
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex min-w-0 items-center gap-2",
				children: [
					/* @__PURE__ */ (0, z.jsx)(P, {
						size: "xs",
						clickToCopy: !1,
						tone: t ? "danger" : "neutral",
						children: e.type
					}),
					e.status !== void 0 && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "font-mono",
						children: e.status
					}),
					e.text && /* @__PURE__ */ (0, z.jsx)("span", {
						className: M("min-w-0 break-words", e.type === "alert" && "font-medium"),
						children: e.text
					})
				]
			}),
			e.url && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "break-all font-mono text-[10px] opacity-80",
				children: e.url
			}),
			e.detail && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "whitespace-pre-wrap break-words",
				children: e.detail
			})
		]
	});
}
function sm({ step: e, renderWait: t, fileUrl: n }) {
	let r = Tl(), i = r && e.outputs !== void 0 ? () => r("outputs") : void 0, a = (e.files ?? []).filter((e) => !Bd(e));
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		a.length > 0 && /* @__PURE__ */ (0, z.jsx)(up, {
			name: "files",
			title: "Files",
			children: /* @__PURE__ */ (0, z.jsx)(cm, {
				files: a,
				fileUrl: n
			})
		}),
		e.wait && (t ? t(e.wait) : /* @__PURE__ */ (0, z.jsx)(Gp, {
			wait: e.wait,
			...i ? { onViewOutputs: i } : {}
		})),
		e.events.length > 0 && /* @__PURE__ */ (0, z.jsx)(up, {
			name: "events",
			title: "Events",
			children: /* @__PURE__ */ (0, z.jsx)("ul", {
				className: "space-y-1",
				children: em(e.events, tm).map(({ key: e, item: t }) => /* @__PURE__ */ (0, z.jsx)(om, { event: t }, e))
			})
		}),
		e.exports.length > 0 && /* @__PURE__ */ (0, z.jsx)(up, {
			name: "exports",
			title: "Exports",
			children: /* @__PURE__ */ (0, z.jsx)(im, { exports: e.exports })
		})
	] });
}
function cm({ files: e, fileUrl: t }) {
	return t ? /* @__PURE__ */ (0, z.jsx)(cp, {
		files: e,
		fileUrl: t
	}) : /* @__PURE__ */ (0, z.jsx)(fm, { children: "The step attached files but the host passed no fileUrl to serve them." });
}
function lm({ files: e, fileUrl: t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "min-w-0 p-density-4",
		"data-step-section": "pdf",
		children: /* @__PURE__ */ (0, z.jsx)(cm, {
			files: e,
			fileUrl: t
		})
	});
}
function um({ outputs: e }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "min-w-0 p-density-4",
		"data-step-section": "outputs",
		children: /* @__PURE__ */ (0, z.jsx)(Fe, { data: e })
	});
}
function dm({ result: e }) {
	if (e.kind === "none") return null;
	if (e.kind === "invalid") return /* @__PURE__ */ (0, z.jsx)("div", {
		"data-step-source": "",
		children: /* @__PURE__ */ (0, z.jsx)(up, {
			name: "source",
			title: "Source",
			children: /* @__PURE__ */ (0, z.jsxs)(fm, { children: ["Malformed source detail: ", e.error] })
		})
	});
	let { source: t } = e, n = /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "font-mono text-[11px] text-muted-foreground",
		title: t.file,
		children: [
			qp(t.file),
			":",
			t.line,
			"-",
			t.endLine
		]
	});
	return /* @__PURE__ */ (0, z.jsx)("div", {
		"data-step-source": "",
		children: /* @__PURE__ */ (0, z.jsxs)(up, {
			name: "source",
			title: "Source",
			aside: n,
			children: [t.error ? /* @__PURE__ */ (0, z.jsxs)("div", {
				className: M("rounded border px-2 py-1 text-xs", lp),
				children: ["Source unavailable: ", t.error]
			}) : /* @__PURE__ */ (0, z.jsx)(Ie, {
				language: t.language,
				source: t.text ?? "",
				copyable: !0
			}), t.moreLines ? /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "text-[11px] text-muted-foreground",
				children: [
					"… ",
					t.moreLines,
					" more lines"
				]
			}) : null]
		})
	});
}
function fm({ children: e }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		role: "alert",
		className: "rounded border border-red-500/60 bg-red-500/10 px-2 py-1 text-xs text-red-700 dark:text-red-400",
		children: e
	});
}
function pm({ error: e }) {
	return /* @__PURE__ */ (0, z.jsxs)(fm, { children: ["Malformed step detail: ", e] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/stepSource.js
var mm = (e) => typeof e == "object" && !!e && !Array.isArray(e), hm = class extends Error {};
function gm(e, t, n, r) {
	let i = e[t];
	if (!n(i)) throw new hm(`detail.source.${t} must be ${r}`);
	return i;
}
function _m(e, t, n, r) {
	return e[t] === void 0 ? void 0 : gm(e, t, n, r);
}
var vm = (e) => typeof e == "string", ym = (e) => typeof e == "number" && Number.isFinite(e);
function bm(e) {
	if (!mm(e) || e.source === void 0) return { kind: "none" };
	let t = e.source;
	if (!mm(t)) return {
		kind: "invalid",
		error: "detail.source must be an object"
	};
	try {
		let e = {
			file: gm(t, "file", vm, "a string"),
			line: gm(t, "line", ym, "a number"),
			endLine: gm(t, "end_line", ym, "a number")
		}, n = {
			language: _m(t, "language", vm, "a string"),
			text: _m(t, "text", vm, "a string"),
			moreLines: _m(t, "more_lines", ym, "a number"),
			error: _m(t, "error", vm, "a string")
		};
		for (let [t, r] of Object.entries(n)) r !== void 0 && (e[t] = r);
		return {
			kind: "source",
			source: e
		};
	} catch (e) {
		if (e instanceof hm) return {
			kind: "invalid",
			error: e.message
		};
		throw e;
	}
}
function xm(e) {
	if (!mm(e) || !("source" in e)) return e;
	let { source: t, ...n } = e;
	return Object.keys(n).length > 0 ? n : void 0;
}
var Sm = {
	yaml: "YAML",
	markdown: "Markdown",
	json: "JSON"
};
function Cm(e) {
	let t = e.kind === "source" ? e.source.language : void 0;
	return t && Sm[t] || "Source";
}
function wm({ file: e, line: t, endLine: n }) {
	return `${e}:${t}-${n}`;
}
function Tm(e) {
	let t = e.error ? `source unavailable: ${e.error}` : e.text ?? "", n = e.moreLines ? `\n… ${e.moreLines} more lines` : "";
	return [{
		title: `Source ${wm(e)}`,
		...e.language && !e.error ? { lang: e.language } : {},
		body: t + n
	}];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/adapterViews.js
function Em(e) {
	return e.failed ? "failed" : e.passed ? "passed" : "pending";
}
function Dm({ item: e }) {
	return /* @__PURE__ */ (0, z.jsxs)("tr", {
		className: "align-top",
		"data-checklist-item": "",
		children: [/* @__PURE__ */ (0, z.jsx)("td", {
			className: "px-2 py-1.5",
			children: /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "flex items-start gap-1.5",
				children: [/* @__PURE__ */ (0, z.jsx)(il, {
					outcome: Em(e),
					className: "mt-0.5 text-sm"
				}), /* @__PURE__ */ (0, z.jsx)("span", {
					className: "min-w-0",
					children: e.name
				})]
			})
		}), /* @__PURE__ */ (0, z.jsx)("td", {
			className: "px-2 py-1.5 text-muted-foreground",
			children: e.message
		})]
	});
}
function Om(e) {
	let t = /* @__PURE__ */ new Map();
	return e.map((e) => {
		let n = e.task_id ?? `${e.name}:${e.message ?? ""}`, r = t.get(n) ?? 0;
		return t.set(n, r + 1), {
			key: `${n}#${r}`,
			item: e
		};
	});
}
function km({ node: e }) {
	let t = e.children && e.children.length > 0 ? e.children : [e];
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "p-density-4",
		children: /* @__PURE__ */ (0, z.jsx)("div", {
			className: "overflow-hidden rounded-md border border-border/60",
			children: /* @__PURE__ */ (0, z.jsx)("table", {
				className: "w-full border-collapse text-xs",
				children: /* @__PURE__ */ (0, z.jsx)("tbody", {
					className: "divide-y divide-border/60",
					children: Om(t).map(({ key: e, item: t }) => /* @__PURE__ */ (0, z.jsx)(Dm, { item: t }, e))
				})
			})
		})
	});
}
function Am(e) {
	if (e && typeof e == "object" && !Array.isArray(e)) {
		let t = e.cel_trace;
		if (typeof t == "string" && t.length > 0) return t;
	}
}
function jm(e, t) {
	if (t !== void 0 && (e || typeof t != "object" || !t || Array.isArray(t))) return t;
}
function Mm(e, t) {
	let n = /* @__PURE__ */ new Set();
	if (t.kind === "step" && t.step.outputs !== void 0 && n.add("outputs"), e.log || e.stdout || e.stderr) for (let e of ["stdout", "stderr"]) n.add(e);
	return n;
}
function Nm({ node: e }) {
	if (e.passed) return null;
	let t = e.context, n = lf(e.detail), r = Mm(e, n), i = Object.fromEntries(Object.entries(t?.cel_vars ?? {}).filter(([e]) => !r.has(e))), a = Am(e.detail) || t?.cel_expression, o = !!a, s = jm(o, t?.expected), c = jm(o, t?.actual), l = s !== void 0 || c !== void 0;
	if (!a && Object.keys(i).length === 0 && !l) return null;
	let u = n.kind === "step" ? n.step.wait : void 0, d = u && u.outcome !== "satisfied" ? Rf(u) : "expression";
	return /* @__PURE__ */ (0, z.jsx)(Nu, {
		check: a,
		checkLabel: d,
		vars: i,
		expected: s,
		actual: c
	});
}
function Pm(...e) {
	let t = e.filter((e) => !!e);
	return t.filter((e, n) => !t.some((t, r) => r !== n && t.includes(e) && (t.length > e.length || r < n)));
}
function Fm({ node: e, cause: t, error: n }) {
	let r = W(), i = Pm(t, e.message, n);
	if (i.length === 0) return null;
	if (!(e.failed || e.timed_out || t)) return /* @__PURE__ */ (0, z.jsx)("p", {
		className: "whitespace-pre-wrap break-words text-sm",
		children: i.join("\n")
	});
	let a = vc(r.adapters.resolveCopy(e, r));
	return /* @__PURE__ */ (0, z.jsx)($p, {
		title: e.timed_out ? "Step timed out" : "Step failed",
		texts: i,
		references: a
	});
}
function Im({ command: e, cwd: t, exitCode: n }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "min-w-0 space-y-1",
		"data-step-section": "command",
		children: [
			/* @__PURE__ */ (0, z.jsx)("div", {
				className: "text-[10px] uppercase tracking-wide text-muted-foreground",
				children: "Command"
			}),
			/* @__PURE__ */ (0, z.jsx)("code", {
				className: "block overflow-x-auto whitespace-pre rounded bg-muted px-2 py-1.5 text-xs",
				children: e
			}),
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex flex-wrap items-center gap-2 text-[10px] text-muted-foreground",
				children: [t && /* @__PURE__ */ (0, z.jsxs)("span", { children: ["in ", t] }), typeof n == "number" && /* @__PURE__ */ (0, z.jsxs)("span", {
					className: n === 0 ? void 0 : "text-red-600",
					children: ["exit ", n]
				})]
			})
		]
	});
}
function Lm({ query: e }) {
	return e.kind === "query" ? /* @__PURE__ */ (0, z.jsx)(vp, { query: e.query }) : e.kind === "invalid" ? /* @__PURE__ */ (0, z.jsx)(pm, { error: e.error }) : null;
}
function Rm({ violation: e, workDir: t }) {
	return e.kind === "invalid" ? /* @__PURE__ */ (0, z.jsx)(pm, { error: e.error }) : e.kind !== "violation" || e.violation.locations.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "min-w-0",
		"data-step-section": "locations",
		children: /* @__PURE__ */ (0, z.jsx)(Fd, {
			locations: e.violation.locations,
			workDir: t
		})
	});
}
function zm({ stepDetail: e }) {
	if (e.kind !== "step") return null;
	let { view: t, form: n } = e.step;
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [t && /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "min-w-0 space-y-1",
		"data-step-section": "view",
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "text-[10px] uppercase tracking-wide text-muted-foreground",
			children: "Response"
		}), /* @__PURE__ */ (0, z.jsx)(xa, { data: t })]
	}), n && /* @__PURE__ */ (0, z.jsx)(hp, { form: n })] });
}
function Bm({ stepDetail: e, renderWait: t, fileUrl: n }) {
	return e.kind === "invalid" ? /* @__PURE__ */ (0, z.jsx)(pm, { error: e.error }) : e.kind === "step" ? /* @__PURE__ */ (0, z.jsx)(sm, {
		step: e.step,
		...t ? { renderWait: t } : {},
		...n ? { fileUrl: n } : {}
	}) : null;
}
function Vm({ data: e }) {
	return e == null ? null : /* @__PURE__ */ (0, z.jsxs)("details", {
		className: "text-muted-foreground",
		"data-raw-detail": "",
		children: [/* @__PURE__ */ (0, z.jsx)("summary", {
			className: "cursor-pointer text-[10px] uppercase tracking-wide",
			children: "Raw detail"
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mt-1 text-foreground",
			children: /* @__PURE__ */ (0, z.jsx)(Fe, { data: e })
		})]
	});
}
function Hm({ node: e, renderWait: t, renderPendingPrompt: n, fileUrl: r }) {
	let i = e.context, a = lf(e.detail), o = a.kind === "step" ? a.step : void 0, s = kf(e.detail), { header: c, rest: l } = Lf(e.detail), u = i?.command ?? e.command, d = Af(bf(xm(o ? Lf(o.rest).rest : l))), f = e.waiting === !0 && n ? n(e) : null;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-4 p-density-4",
		"data-fixture-detail": "",
		children: [
			/* @__PURE__ */ (0, z.jsx)(Yp, {
				header: c,
				...o ? { stepKind: o.step.kind } : {}
			}),
			f != null && /* @__PURE__ */ (0, z.jsx)(gp, { children: f }),
			/* @__PURE__ */ (0, z.jsx)(Fm, {
				node: e,
				cause: o?.wait?.cause,
				error: c.error
			}),
			o?.step.kind === "test" && /* @__PURE__ */ (0, z.jsx)(rm, { node: e }),
			/* @__PURE__ */ (0, z.jsx)(Lm, { query: s }),
			u && s.kind !== "query" && /* @__PURE__ */ (0, z.jsx)(Im, {
				command: u,
				cwd: i?.cwd ?? e.work_dir,
				exitCode: i?.exit_code
			}),
			/* @__PURE__ */ (0, z.jsx)(zm, { stepDetail: a }),
			/* @__PURE__ */ (0, z.jsx)(Rm, {
				violation: vf(e.detail),
				workDir: e.work_dir
			}),
			/* @__PURE__ */ (0, z.jsx)(Lu, { node: e }),
			/* @__PURE__ */ (0, z.jsx)(Nm, { node: e }),
			(e.failed || e.pending) && /* @__PURE__ */ (0, z.jsx)(dm, { result: bm(e.detail) }),
			/* @__PURE__ */ (0, z.jsx)(Bm, {
				stepDetail: a,
				renderWait: t,
				fileUrl: r
			}),
			/* @__PURE__ */ (0, z.jsx)(Vm, { data: d })
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/verifyReportTests.js
var Um = "acceptance-criteria";
function Wm(e) {
	return typeof e == "number" && Number.isFinite(e) ? e : void 0;
}
function Gm(e) {
	return {
		Total: e.total,
		Passed: e.passed,
		Failed: e.failed,
		Warned: e.warned,
		Skipped: e.skipped,
		Pending: e.pending,
		Running: e.running,
		Timedout: e.timedout,
		Duration: 0
	};
}
function Km(e) {
	let t = { name: e.name };
	e.framework !== void 0 && (t.framework = e.framework), e.task_id !== void 0 && (t.task_id = e.task_id), e.file !== void 0 && (t.file = e.file), e.line !== void 0 && (t.line = e.line), e.message !== void 0 && (t.message = e.message), e.command !== void 0 && (t.command = e.command), e.work_dir !== void 0 && (t.work_dir = e.work_dir), e.stdout !== void 0 && (t.stdout = e.stdout), e.stderr !== void 0 && (t.stderr = e.stderr);
	let n = Wm(e.duration);
	return n !== void 0 && (t.duration = n), e.passed !== void 0 && (t.passed = e.passed), e.failed !== void 0 && (t.failed = e.failed), e.warned !== void 0 && (t.warned = e.warned), e.skipped !== void 0 && (t.skipped = e.skipped), e.pending !== void 0 && (t.pending = e.pending), e.running !== void 0 && (t.running = e.running), e.timed_out !== void 0 && (t.timed_out = e.timed_out), e.progress !== void 0 && (t.progress = e.progress), e.context !== void 0 && (t.context = e.context), e.detail !== void 0 && (t.detail = e.detail), e.summary === void 0 ? e.children !== void 0 && (t.children = e.children.map(Km)) : t.summary = Gm(e.summary), t;
}
function qm(e, t) {
	let n = {
		name: e.item || `Criterion ${t + 1}`,
		framework: "checklist",
		task_id: `${Um}:${t}`,
		passed: e.passed === !0,
		failed: e.passed === !1,
		pending: e.passed !== !0 && e.passed !== !1,
		detail: e
	};
	return e.message !== void 0 && (n.message = e.message), n;
}
function Jm(e) {
	return e.length === 0 ? null : {
		name: "Acceptance criteria",
		framework: "checklist",
		task_id: Um,
		children: e.map(qm)
	};
}
function Ym(e) {
	let t = (e.tests ?? []).map(Km), n = Jm(e.checklist ?? []);
	return n ? [...t, n] : t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/adapters.js
function Xm(e) {
	return e.framework === "checklist";
}
function Zm(e) {
	return e.failed ? "[ ]" : e.passed ? "[x]" : "[?]";
}
function Qm(e) {
	return { brief: [{
		title: "Criteria",
		body: (e.children && e.children.length > 0 ? e.children : [e]).map((e) => `- ${Zm(e)} ${e.name}${e.message ? ` — ${e.message}` : ""}`).join("\n")
	}] };
}
var $m = {
	id: "verification-checklist",
	match: Xm,
	renderDetail: ({ node: e }) => /* @__PURE__ */ (0, z.jsx)(km, { node: e }),
	copy: ({ node: e }) => Qm(e)
};
function eh(e) {
	return e.context !== void 0 || Pf(e.detail) ? !0 : e.framework === "fixture" && (e.children?.length ?? 0) === 0;
}
function th(e) {
	if (e && typeof e == "object" && !Array.isArray(e)) {
		let t = e.cel_trace;
		if (typeof t == "string" && t.length > 0) return t;
	}
}
function nh(e, t) {
	if (t !== void 0 && (e || typeof t != "object" || !t || Array.isArray(t))) return t;
}
function rh(e) {
	return typeof e == "string" ? e : JSON.stringify(e, null, 2);
}
function ih(e, t) {
	let n = t?.command ?? e.command;
	if (!n) return [];
	let r = t?.cwd ?? e.work_dir, i = t?.exit_code;
	return [{
		title: "Command",
		lang: "sh",
		body: [
			`$ ${n}`,
			r && `cwd: ${r}`,
			i !== void 0 && `exit: ${i}`
		].filter(Boolean).join("\n")
	}];
}
function ah(e, t) {
	let n = t?.cel_expression, r = th(e.detail), i = !!(n || r), a = t?.cel_vars ?? {}, o = nh(i, t?.expected), s = nh(i, t?.actual), c = [
		n && `expression: ${n}`,
		r && `trace:\n${r}`,
		Object.keys(a).length > 0 && `vars: ${rh(a)}`,
		o !== void 0 && `expected: ${rh(o)}`,
		s !== void 0 && `actual: ${rh(s)}`
	].filter(Boolean);
	return c.length > 0 ? [{
		title: "Assertion",
		body: c.join("\n")
	}] : [];
}
var oh = {
	passed: "✓",
	failed: "✗",
	errored: "✗",
	timedout: "⏱",
	warned: "!",
	aborted: "■",
	skipped: "-",
	pending: "○",
	running: "…"
};
function sh(e) {
	let t = lc(e), n = e.context?.exit_code, r = e.message ?? (n ? `exit ${n}` : void 0);
	return `${t ? oh[t] : "·"} ${e.name}${r ? ` — ${r}` : ""}`;
}
function ch(e) {
	let t = [
		[e.Passed, "passed"],
		[e.Failed, "failed"],
		[e.Warned, "warned"],
		[e.Timedout, "timed out"],
		[e.Skipped, "skipped"],
		[e.Pending, "pending"],
		[e.Running, "running"]
	].filter(([e]) => !!e).map(([e, t]) => `${e} ${t}`);
	return [`${e.Total} total`, ...t].join(" · ");
}
function lh(e) {
	let t = [...e.summary ? [ch(e.summary)] : [], ...(e.children ?? []).map(sh)];
	return t.length > 0 ? [{
		title: "Results",
		body: t.join("\n")
	}] : [];
}
function uh(e) {
	let t = e.context, n = t?.command ?? e.command, r = lf(e.detail), i = bm(e.detail), a = kf(e.detail);
	return {
		brief: [
			...a.kind === "query" ? jf(a.query) : ih(e, t),
			...ah(e, t),
			...i.kind === "source" ? Tm(i.source) : [],
			...r.kind === "step" ? Kf(r.step) : [],
			...lh(e)
		],
		items: n ? [{
			label: "Copy command",
			icon: Jt,
			value: n
		}] : []
	};
}
var dh = /* @__PURE__ */ new Set([
	"exec",
	"query",
	"fixture",
	"test",
	"lint",
	"verify",
	"services",
	"todo",
	"todo_prompt",
	"ai",
	"browser",
	"playwright",
	"agent-browser"
]);
function fh(e) {
	let t = e.framework ?? "";
	return t === "playwright" ? Pf(e.detail) : dh.has(t);
}
var ph = {
	id: "verification-step-copy",
	match: fh,
	copy: ({ node: e }) => uh(e)
}, mh = {
	id: "verification-step-badge",
	match: (e) => e.waiting === !0 || Nf(e) !== void 0,
	renderRowLeading: ({ node: e }) => /* @__PURE__ */ (0, z.jsx)(mp, { node: e })
};
function hh(e, t, n) {
	let r = {
		...t,
		name: e.name,
		...e.task_id === void 0 ? {} : { task_id: e.task_id },
		waiting: !0
	};
	return eh(r) ? r : {
		...r,
		detail: {
			...t.detail,
			step: n
		}
	};
}
function gh(e = {}) {
	return Bc([
		$m,
		{
			id: "verification-fixture",
			match: eh,
			renderDetail: ({ node: t }) => /* @__PURE__ */ (0, z.jsx)(Hm, {
				node: t,
				...e
			}),
			detailAttempts: ({ node: e }) => {
				let t = lf(e.detail);
				if (t.kind !== "step") return [];
				let n = t.step.attempts.length - 1;
				return t.step.attempts.map((r, i) => {
					let a = r.result ? Km(r.result) : {
						name: e.name,
						message: `Attempt ${r.attempt}: execution evidence was not stored in this report.`,
						detail: { step: t.step.step }
					}, o = e.waiting === !0 && i === n;
					return i === n && e.log !== void 0 && !e.running && (a.log = e.log), {
						id: r.attempt,
						status: r.status,
						...r.durationMs === void 0 ? {} : { durationMs: r.durationMs },
						node: o ? hh(e, a, t.step.step) : a
					};
				});
			},
			detailTabs: ({ node: t }) => {
				let n = [], r = lf(t.detail);
				r.kind === "step" && r.step.outputs !== void 0 && n.push({
					id: "outputs",
					label: "Outputs",
					render: () => /* @__PURE__ */ (0, z.jsx)(um, { outputs: r.step.outputs })
				});
				let i = r.kind === "step" ? (r.step.files ?? []).filter(Bd) : [];
				i.length > 0 && n.push({
					id: "pdf",
					label: "PDF",
					render: () => /* @__PURE__ */ (0, z.jsx)(lm, {
						files: i,
						...e.fileUrl ? { fileUrl: e.fileUrl } : {}
					})
				});
				let a = bm(t.detail);
				return a.kind !== "none" && n.push({
					id: "source",
					label: Cm(a),
					render: () => /* @__PURE__ */ (0, z.jsx)(dm, { result: a })
				}), n;
			},
			copy: ({ node: e }) => uh(e)
		},
		ph,
		mh
	]);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/utils.js
function _h(e) {
	return e ? 1 + (e.children || []).reduce((e, t) => e + _h(t), 0) : 0;
}
function vh(e) {
	let t = (e || "").toLowerCase();
	return t.includes("run") ? Wt : t.includes("sleep") || t.includes("idle") ? f : t.includes("stop") || t.includes("halt") ? zn : t.includes("zombie") || t.includes("dead") ? Nn : t.includes("wait") || t.includes("block") ? o : Pn;
}
function yh(e) {
	let t = (e || "").toLowerCase();
	return t.includes("run") ? "text-green-600" : t.includes("sleep") || t.includes("idle") ? "text-amber-500" : t.includes("stop") || t.includes("halt") ? "text-orange-600" : t.includes("zombie") || t.includes("dead") ? "text-red-600" : t.includes("wait") || t.includes("block") ? "text-blue-600" : "text-muted-foreground";
}
function bh(e) {
	if (e.name) return e.name;
	if (e.command) {
		let [t] = e.command.split(/\s+/, 1);
		return t || `pid ${e.pid}`;
	}
	return `pid ${e.pid}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/routePath.js
function xh(e) {
	let t = (e || "").toLowerCase().replace(/[^a-z0-9]+/g, "-");
	return t.startsWith("-") && (t = t.slice(1)), t.endsWith("-") && (t = t.slice(0, -1)), t || "node";
}
function Sh(e, t = []) {
	let n = /* @__PURE__ */ new Map();
	for (let t of e) {
		let e = xh(t.name);
		n.set(e, (n.get(e) || 0) + 1);
	}
	let r = /* @__PURE__ */ new Map();
	return e.map((e) => {
		let i = xh(e.name), a = (r.get(i) || 0) + 1;
		r.set(i, a);
		let o = (n.get(i) || 0) > 1 ? `${i}~${a}` : i, s = [...t, o], c = {
			...e,
			route_path: s.join("/")
		};
		return e.children && (c.children = Sh(e.children, s)), c;
	});
}
function Ch(e, t) {
	if (!t) return null;
	for (let n of e) {
		if (n.route_path === t) return n;
		if (n.children) {
			let e = Ch(n.children, t);
			if (e) return e;
		}
	}
	return null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/actions.js
var wh = "Add {source} to .gavel.yaml";
function Th(e) {
	if (!e) return "**";
	let t = e.length;
	for (; t > 0 && e[t - 1] === "/";) --t;
	let n = e.slice(0, t);
	return n ? `${n}/**` : "**";
}
function Eh(e, t) {
	let n = e.target_path ?? "", r = /* @__PURE__ */ new Map();
	for (let i of t) if (!(e.work_dir && i.work_dir && i.work_dir !== e.work_dir)) for (let e of i.violations ?? []) {
		let t = yl(e.file, i.work_dir);
		if (!t || n !== "" && t !== n && !t.startsWith(`${n}/`)) continue;
		let a = r.get(i.linter);
		a ? a.count += 1 : r.set(i.linter, {
			linter: i.linter,
			count: 1,
			workDir: i.work_dir
		});
	}
	return Array.from(r.values()).sort((e, t) => t.count - e.count || e.linter.localeCompare(t.linter));
}
function Dh(e, t) {
	return {
		key: "linter-disable",
		label: `Disable ${e} entirely`,
		title: wh,
		req: {
			source: e,
			work_dir: t
		},
		variant: "subtle"
	};
}
function Oh(e, t) {
	let n = Th(e.target_path), r = e.linterName ?? "", i = e.ruleName ?? "", a = r ? [] : Eh(e, t), o = new Set(a.flatMap((e) => e.workDir ? [e.workDir] : [])), s = e.work_dir || (o.size === 1 ? Array.from(o)[0] : "");
	if (r && i) return [
		{
			key: "rule-folder",
			label: `Ignore ${i} in this folder`,
			title: "Add {source, rule, file} to .gavel.yaml",
			req: {
				source: r,
				rule: i,
				file: n,
				work_dir: s
			},
			disabledWithoutWorkDir: !0
		},
		{
			key: "rule-repo",
			label: `Ignore rule ${i} everywhere`,
			title: "Add {source, rule} to .gavel.yaml",
			req: {
				source: r,
				rule: i,
				work_dir: s
			}
		},
		Dh(r, s)
	];
	let c = {
		key: "folder-everything",
		label: "Ignore everything in this folder",
		title: "Add {file} to .gavel.yaml",
		req: {
			file: n,
			work_dir: s
		},
		disabledWithoutWorkDir: !0
	};
	return r ? [
		c,
		{
			key: "linter-folder",
			label: `Ignore ${r} in this folder`,
			title: "Add {source, file} to .gavel.yaml",
			req: {
				source: r,
				file: n,
				work_dir: s
			},
			disabledWithoutWorkDir: !0
		},
		Dh(r, s)
	] : [c, ...a.flatMap((e) => [{
		key: `linter-folder:${e.linter}`,
		label: `Ignore ${e.linter} in this folder`,
		title: "Add {source, file} to .gavel.yaml",
		req: {
			source: e.linter,
			file: n,
			work_dir: s
		},
		variant: "subtle",
		disabledWithoutWorkDir: !0
	}, {
		...Dh(e.linter, s),
		key: `linter-disable:${e.linter}`
	}])];
}
function kh(e) {
	let t = (e.children ?? []).flatMap((e) => e.kind === "linter" && e.linterName ? [e.linterName] : []);
	return Array.from(new Set(t));
}
function Ah(e) {
	let t = e.linterName ?? "", n = e.target_path || e.file || "", r = e.work_dir ?? "";
	return t ? [{
		key: "file-everything-linter",
		label: `Ignore all ${t} in this file`,
		title: "Add {source, file} to .gavel.yaml",
		req: {
			source: t,
			file: n,
			work_dir: r
		}
	}, Dh(t, r)] : [{
		key: "file-everything",
		label: "Ignore everything in this file",
		title: "Add {file} to .gavel.yaml",
		req: {
			file: n,
			work_dir: r
		}
	}, ...kh(e).flatMap((e) => [{
		key: `file-linter:${e}`,
		label: `Ignore all ${e} in this file`,
		title: "Add {source, file} to .gavel.yaml",
		req: {
			source: e,
			file: n,
			work_dir: r
		},
		variant: "subtle"
	}, {
		...Dh(e, r),
		key: `linter-disable:${e}`
	}])];
}
function jh(e) {
	let t = e.linterName ?? "", n = e.ruleName ?? "", r = e.work_dir ?? "", i = e.target_path || e.file || "";
	return [
		...e.file ? [{
			key: "rule-file",
			label: `Ignore ${n} in this file`,
			title: "Add {source, rule, file} to .gavel.yaml",
			req: {
				source: t,
				rule: n,
				file: i,
				work_dir: r
			}
		}] : [],
		{
			key: "rule-repo",
			label: `Ignore rule ${n} everywhere`,
			title: "Add {source, rule} to .gavel.yaml",
			req: {
				source: t,
				rule: n,
				work_dir: r
			}
		},
		Dh(t, r)
	];
}
function Mh(e) {
	let t = e.work_dir ?? "";
	return e.ruleName ? jh(e) : e.linterName ? [Dh(e.linterName, t)] : kh(e).map((e) => ({
		...Dh(e, t),
		key: `linter-disable:${e}`
	}));
}
function Nh(e, t) {
	switch (e.kind) {
		case "linter": return e.linterName ? [Dh(e.linterName, e.work_dir || e.linter?.work_dir || "")] : [];
		case "lint-folder": return Oh(e, t);
		case "lint-file": return Ah(e);
		case "lint-rule":
		case "lint-rule-group": return jh(e);
		case "lint-target": return Mh(e);
		case "linter-error": return [];
	}
}
function Ph({ violation: e, linter: t, file: n, workDir: r }) {
	let i = e.rule?.method, a = e.line;
	return [
		...n && a ? [{
			key: "violation-occurrence",
			label: "Ignore this occurrence",
			title: `Add {source${i ? ", rule" : ""}, file, line} to .gavel.yaml`,
			req: {
				source: t,
				...i ? { rule: i } : {},
				file: n,
				line: a,
				work_dir: r
			}
		}] : [],
		...i ? [{
			key: "violation-rule",
			label: `Ignore ${i} everywhere`,
			title: "Add {source, rule} to .gavel.yaml",
			variant: "subtle",
			req: {
				source: t,
				rule: i,
				work_dir: r
			}
		}] : [],
		...n ? [{
			key: "violation-file",
			label: `Ignore all ${t} in this file`,
			title: "Add {source, file} to .gavel.yaml",
			variant: "subtle",
			req: {
				source: t,
				file: n,
				work_dir: r
			}
		}] : []
	];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/stats.js
var Fh = {
	info: 1,
	warning: 2,
	error: 3
};
function Ih(e) {
	return e.severity ?? "error";
}
function Lh(e) {
	let t = "info";
	for (let n of e ?? []) {
		let e = Ih(n);
		Fh[e] > Fh[t] && (t = e);
	}
	return t;
}
function Rh(e) {
	return e.status !== void 0;
}
function zh(e) {
	return !e.skipped && !Rh(e) && (!!e.error || !!e.timed_out);
}
function Bh(e) {
	return e.error || "timed out";
}
function Vh(e) {
	let t = /* @__PURE__ */ new Set();
	for (let n of e) ((n.violations ?? []).length > 0 || zh(n) || Rh(n)) && t.add(n.linter);
	return Array.from(t).sort();
}
function Hh(e, t) {
	let n = {
		error: 0,
		warning: 0,
		info: 0
	};
	for (let r of e) if (Ys(r.linter, t)) for (let e of r.violations ?? []) n[Ih(e)] += 1;
	return n;
}
function Uh(e, t) {
	let n = {};
	for (let r of e) for (let e of r.violations ?? []) Ys(Ih(e), t) && (n[r.linter] = (n[r.linter] ?? 0) + 1);
	return n;
}
function Wh(e) {
	return e.reduce((e, t) => e + (t.violations ?? []).length, 0);
}
function Gh(e) {
	return e.nestedUnder && e.linterName ? e.linterName.slice(e.nestedUnder.length + 1) : e.linterName;
}
function Kh(e) {
	return e.violations ? e.violations.length : (e.children ?? []).reduce((e, t) => e + Kh(t), 0);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/ViolationSnippet.js
var qh = /* @__PURE__ */ new WeakMap();
function Jh(e, t, n) {
	let r = qh.get(e) ?? /* @__PURE__ */ new Map();
	qh.set(e, r);
	let i = `${n}\u0000${t}`, a = r.get(i);
	return a || (a = e({
		file: t,
		...n ? { workDir: n } : {}
	}), r.set(i, a), a.catch(() => r.delete(i))), a;
}
function Yh(e, t, n) {
	let [r, i] = (0, R.useState)(null);
	return (0, R.useEffect)(() => {
		if (!e || !t) {
			i(null);
			return;
		}
		let r = !1;
		return i({ status: "loading" }), Jh(e, t, n).then((e) => !r && i({
			status: "ready",
			text: e
		}), (e) => !r && i({
			status: "error",
			message: e instanceof Error ? e.message : String(e)
		})), () => {
			r = !0;
		};
	}, [
		e,
		t,
		n
	]), r;
}
function Xh({ text: e }) {
	return e ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "mt-0.5 whitespace-pre-wrap text-sm",
		children: e
	}) : null;
}
function Zh({ violation: e, file: t, workDir: n, loadSource: r, showMessage: i = !0 }) {
	let a = e.line ?? 0, o = Yh(a > 0 ? r : void 0, t, n);
	if (!o || o.status !== "ready") return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		i && /* @__PURE__ */ (0, z.jsx)(Xh, { text: e.message }),
		o?.status === "loading" && /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mt-1 text-xs text-muted-foreground",
			children: "Loading source…"
		}),
		o?.status === "error" && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "mt-1 text-xs text-red-700 dark:text-red-300",
			role: "alert",
			children: [
				"Could not load ",
				t,
				": ",
				o.message
			]
		}),
		!o && e.code && /* @__PURE__ */ (0, z.jsx)("pre", {
			className: "mt-1 overflow-x-auto rounded bg-muted p-2 font-mono text-xs",
			children: e.code
		})
	] });
	let s = o.text.split("\n"), c = Math.max(1, a - 3), l = Math.min(s.length, Math.max(a, e.end_line ?? a) + 3), u = Ze(t);
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		i && /* @__PURE__ */ (0, z.jsx)(Xh, { text: e.message }),
		a > s.length && /* @__PURE__ */ (0, z.jsx)("p", {
			role: "alert",
			className: "text-xs text-destructive",
			children: "Source location is outside this file."
		}),
		/* @__PURE__ */ (0, z.jsx)(Fi, {
			focalTone: Ih(e),
			className: "m-0 mt-1.5 max-sm:ml-0",
			frame: {
				sourceLines: s.slice(c - 1, l),
				sourceStartLine: c,
				line: a,
				...u ? { sourceLanguage: u } : {}
			}
		})
	] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/types.js
function Qh(e, t = /* @__PURE__ */ new Date()) {
	let n = e?.cache;
	if (n?.hit) return Ce(new Date(n.stored_at), t);
}
var $h = "linter-rule-file";
function eg() {
	return {
		severity: /* @__PURE__ */ new Map(),
		linter: /* @__PURE__ */ new Map()
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/ignore-menu-items.js
function tg(e, t) {
	return t || !!e.disabledWithoutWorkDir && !e.req.work_dir;
}
function ng(e, t, n) {
	return e.map((e) => ({
		label: e.label,
		icon: tt,
		title: e.title,
		disabled: tg(e, n),
		onSelect: () => void t(e)
	}));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/violation-menu-items.js
function rg({ violation: e, linter: t, file: n, workDir: r, onIgnore: i, ignoreBusy: a, onOpenFile: o }) {
	let s = i ? Ph({
		violation: e,
		linter: t,
		file: n,
		workDir: r
	}) : [];
	return [
		{
			label: "Copy description",
			onSelect: () => {
				navigator.clipboard.writeText(e.message ?? "");
			}
		},
		...o && n ? [{
			label: "Open in Files",
			onSelect: () => o({
				file: n,
				...r ? { workDir: r } : {},
				...e.line ? { line: e.line } : {}
			})
		}] : [],
		...i ? ng(s, i, !!a) : []
	];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/ProblemActions.js
function ig({ items: e, label: t = "Problem actions" }) {
	let [n, r] = (0, R.useState)(null), i = (0, R.useCallback)((e) => r(e?.closest("tr") ?? e?.parentElement ?? null), []);
	return e.length ? /* @__PURE__ */ (0, z.jsxs)("span", {
		ref: i,
		className: "shrink-0",
		onClick: (e) => e.stopPropagation(),
		onKeyDown: (e) => e.stopPropagation(),
		children: [/* @__PURE__ */ (0, z.jsx)(De, {
			menuLabel: t,
			items: e,
			trigger: /* @__PURE__ */ (0, z.jsx)(N, {
				variant: "ghost",
				size: "icon",
				className: "size-7 text-muted-foreground",
				"aria-label": t,
				children: /* @__PURE__ */ (0, z.jsx)(D, { icon: x })
			})
		}), /* @__PURE__ */ (0, z.jsx)(Sn, {
			contextTarget: n,
			menuLabel: t,
			menuItems: e
		})]
	}) : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/ProblemRow.js
function ag({ message: e, severity: t, metadata: n, location: r, actions: i, children: a, expanded: o, onExpandedChange: s }) {
	let [c, l] = (0, R.useState)(!1), u = o ?? c;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "border-b border-border/50",
		"data-problem-row": "",
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex min-w-0 items-center hover:bg-muted/50",
			children: [/* @__PURE__ */ (0, z.jsxs)("button", {
				type: "button",
				"aria-expanded": u,
				title: e,
				onClick: () => o === void 0 ? l(!u) : s?.(!u),
				className: "flex min-h-7 min-w-0 flex-1 items-center gap-2 px-2 py-1 text-left text-xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring [@media(pointer:coarse)]:min-h-11",
				children: [
					/* @__PURE__ */ (0, z.jsx)(D, {
						icon: u ? je : st,
						className: "shrink-0 text-muted-foreground"
					}),
					/* @__PURE__ */ (0, z.jsx)(al, { severity: t }),
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "min-w-0 flex-1 truncate",
						children: e
					}),
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "hidden max-w-[30%] truncate text-muted-foreground sm:block",
						children: n
					}),
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "max-w-[25%] shrink-0 truncate font-mono text-muted-foreground",
						"data-problem-ln": "",
						children: r
					})
				]
			}), /* @__PURE__ */ (0, z.jsx)(ig, { items: i })]
		}), u && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "space-y-2 px-3 pb-3 pl-8 text-xs",
			children: [
				/* @__PURE__ */ (0, z.jsx)("p", {
					className: "whitespace-pre-wrap break-words",
					children: e
				}),
				/* @__PURE__ */ (0, z.jsx)("div", {
					className: "text-muted-foreground sm:hidden",
					children: n
				}),
				a
			]
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/LintIgnoreMenu.js
function og({ actions: e, onIgnore: t, busy: n, align: r = "left" }) {
	return /* @__PURE__ */ (0, z.jsx)(De, {
		label: "Actions",
		variant: "ghost",
		align: r,
		menuLabel: "Finding actions",
		items: ng(e, t, n)
	});
}
function sg({ actions: e, onIgnore: t, busy: n, label: r }) {
	let [i, a] = (0, R.useState)(null), o = (0, R.useCallback)((e) => a(e?.parentElement ?? null), []);
	if (e.length === 0) return null;
	let s = ng(e, t, n), c = `Ignore options for ${r}`;
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		ref: o,
		className: "flex shrink-0 opacity-0 focus-within:opacity-100 [:hover>&]:opacity-100 [[aria-selected=true]>div>&]:opacity-100",
		onClick: (e) => e.stopPropagation(),
		onKeyDown: (e) => e.stopPropagation(),
		"data-lint-row-menu": "",
		children: [/* @__PURE__ */ (0, z.jsx)(De, {
			items: s,
			align: "right",
			menuLabel: c,
			trigger: /* @__PURE__ */ (0, z.jsx)(N, {
				type: "button",
				variant: "ghost",
				size: "icon",
				className: "h-5 w-5 text-muted-foreground",
				"aria-label": c,
				title: "Ignore options",
				children: /* @__PURE__ */ (0, z.jsx)(D, { icon: x })
			})
		}), /* @__PURE__ */ (0, z.jsx)(Sn, {
			contextTarget: i,
			menuLabel: c,
			menuItems: s
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/LintDetail.js
function Y({ title: e, children: t }) {
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		className: "space-y-1.5",
		children: [/* @__PURE__ */ (0, z.jsx)("h3", {
			className: "text-[10px] uppercase tracking-wide text-muted-foreground",
			children: e
		}), t]
	});
}
function cg({ children: e, className: t }) {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: M("break-all font-mono text-sm", t),
		children: e
	});
}
function lg({ children: e, tone: t }) {
	return /* @__PURE__ */ (0, z.jsx)("pre", {
		className: M("max-h-80 overflow-auto whitespace-pre-wrap break-words rounded bg-muted p-3 font-mono text-xs", t === "error" && "bg-red-500/10 text-red-700 dark:text-red-300"),
		children: e
	});
}
function ug({ violation: e, file: t, workDir: n, loadSource: r, onOpenFile: i, entityHref: a, showFile: o, showMessage: s = !0 }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-2",
		"data-lint-violation-detail": "",
		children: [
			o && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "break-all font-mono text-xs text-muted-foreground",
				children: Ed(e, !0)
			}),
			/* @__PURE__ */ (0, z.jsx)(Zh, {
				violation: e,
				file: t,
				workDir: n,
				loadSource: r,
				showMessage: s
			}),
			Dd(e) && /* @__PURE__ */ (0, z.jsx)(Fd, {
				className: "mt-1",
				locations: e.locations,
				workDir: n,
				onOpenFile: i,
				entityHref: a
			})
		]
	});
}
function dg(e) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		"data-lint-violation": "",
		children: /* @__PURE__ */ (0, z.jsx)(ag, {
			...e.expanded === void 0 ? {} : { expanded: e.expanded },
			...e.onExpandedChange ? { onExpandedChange: e.onExpandedChange } : {},
			message: e.violation.message ?? "",
			severity: Ih(e.violation),
			metadata: `${e.linter} ${e.violation.rule?.method ?? ""}`,
			location: Ed(e.violation, !!e.showFile),
			actions: rg(e),
			children: /* @__PURE__ */ (0, z.jsx)(ug, {
				...e,
				showMessage: !1
			})
		})
	});
}
function fg(e) {
	return e === "" ? "''" : /^[A-Za-z0-9_./:=@%+,-]+$/.test(e) ? e : `'${e.replace(/'/g, "'\\''")}'`;
}
function pg(e) {
	return e.command ? [e.command, ...e.args ?? []].map(fg).join(" ") : "";
}
function mg(e) {
	return e.status === "pending" ? ["pending", "text-muted-foreground"] : e.status === "running" ? ["running", "text-blue-600 dark:text-blue-400"] : e.skipped ? ["skipped", "text-muted-foreground"] : e.timed_out ? ["timed out", "text-amber-600 dark:text-amber-400"] : zh(e) ? ["failed", "text-red-600 dark:text-red-400"] : ["ran", "text-emerald-600 dark:text-emerald-400"];
}
function hg({ result: e }) {
	let [t, n] = mg(e), r = (e.violations ?? []).length, i = Qh(e);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex flex-wrap gap-3 text-sm",
		children: [
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: n,
				children: t
			}),
			i && e.cache && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "text-muted-foreground",
				title: `${e.cache.source} fingerprint ${e.cache.fingerprint ?? "unknown"}`,
				children: ["cached · linted ", i]
			}),
			/* @__PURE__ */ (0, z.jsxs)("span", {
				className: "text-muted-foreground",
				children: [
					r,
					" violation",
					r === 1 ? "" : "s"
				]
			}),
			e.file_count !== void 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "text-muted-foreground",
				children: [e.file_count, " files"]
			}),
			e.rule_count !== void 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "text-muted-foreground",
				children: [e.rule_count, " rules"]
			}),
			e.duration ? /* @__PURE__ */ (0, z.jsx)("span", {
				className: "text-muted-foreground",
				children: uc(e.duration)
			}) : null
		]
	});
}
function gg({ label: e, value: t }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex items-center gap-1.5 text-xs",
		children: [
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "text-muted-foreground",
				children: e
			}),
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "break-all font-mono text-xs",
				children: t
			}),
			/* @__PURE__ */ (0, z.jsx)(an, {
				value: t,
				label: `Copy ${e}`
			})
		]
	});
}
function _g({ result: e }) {
	return !e.run_id && !e.session_id ? null : /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-0.5",
		children: [e.run_id && /* @__PURE__ */ (0, z.jsx)(gg, {
			label: "run id",
			value: e.run_id
		}), e.session_id && /* @__PURE__ */ (0, z.jsx)(gg, {
			label: "session id",
			value: e.session_id
		})]
	});
}
function vg({ result: e, workDir: t }) {
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)(Y, {
		title: "Status",
		children: [/* @__PURE__ */ (0, z.jsx)(hg, { result: e }), /* @__PURE__ */ (0, z.jsx)(_g, { result: e })]
	}), e.command && /* @__PURE__ */ (0, z.jsxs)(Y, {
		title: "Command",
		children: [/* @__PURE__ */ (0, z.jsx)(lg, { children: pg(e) }), t && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "font-mono text-xs text-muted-foreground",
			children: ["cwd: ", t]
		})]
	})] });
}
function yg({ node: e, renderRun: t }) {
	let n = e.linter, r = e.work_dir ?? n?.work_dir ?? "", i = n && t?.(n);
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		n && /* @__PURE__ */ (0, z.jsx)(vg, {
			result: n,
			workDir: r
		}),
		i && /* @__PURE__ */ (0, z.jsx)(Y, {
			title: "Run",
			children: i
		}),
		n?.error && /* @__PURE__ */ (0, z.jsx)(Y, {
			title: "Error",
			children: /* @__PURE__ */ (0, z.jsx)(lg, {
				tone: "error",
				children: n.error
			})
		}),
		n?.raw_output && /* @__PURE__ */ (0, z.jsx)(Y, {
			title: "Raw output",
			children: /* @__PURE__ */ (0, z.jsx)(lg, { children: n.raw_output })
		})
	] });
}
function bg({ node: e }) {
	let t = e.linter;
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		/* @__PURE__ */ (0, z.jsx)(Y, {
			title: "Error",
			children: /* @__PURE__ */ (0, z.jsx)(lg, {
				tone: "error",
				children: e.message
			})
		}),
		t && /* @__PURE__ */ (0, z.jsx)(vg, {
			result: t,
			workDir: t.work_dir ?? ""
		}),
		t?.raw_output && /* @__PURE__ */ (0, z.jsx)(Y, {
			title: "Raw output",
			children: /* @__PURE__ */ (0, z.jsx)(lg, { children: t.raw_output })
		})
	] });
}
function xg({ node: e, results: t }) {
	let n = e.ruleName ? [] : Eh(e, t).filter((t) => !e.linterName || t.linter === e.linterName);
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)(Y, {
		title: "Folder",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center gap-2",
			children: [/* @__PURE__ */ (0, z.jsx)(cg, { children: e.file || e.name }), e.target_path !== void 0 && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "text-xs text-muted-foreground",
				children: Th(e.target_path)
			})]
		})
	}), e.ruleName ? /* @__PURE__ */ (0, z.jsx)(Y, {
		title: "Scope",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "space-y-1 text-sm",
			children: [/* @__PURE__ */ (0, z.jsxs)("div", { children: [
				/* @__PURE__ */ (0, z.jsx)("span", {
					className: "text-muted-foreground",
					children: "Linter:"
				}),
				" ",
				/* @__PURE__ */ (0, z.jsx)(cg, { children: e.linterName })
			] }), /* @__PURE__ */ (0, z.jsxs)("div", { children: [
				/* @__PURE__ */ (0, z.jsx)("span", {
					className: "text-muted-foreground",
					children: "Rule:"
				}),
				" ",
				/* @__PURE__ */ (0, z.jsx)(cg, { children: e.ruleName })
			] })]
		})
	}) : /* @__PURE__ */ (0, z.jsx)(Y, {
		title: "Linters",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "space-y-1",
			children: [n.map(({ linter: e, count: t }) => /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex items-center justify-between text-sm",
				children: [/* @__PURE__ */ (0, z.jsx)(cg, { children: e }), /* @__PURE__ */ (0, z.jsxs)("span", {
					className: "text-xs text-muted-foreground",
					children: [t, " violations"]
				})]
			}, e)), n.length === 0 && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "text-sm text-muted-foreground",
				children: "No violations found under this folder."
			})]
		})
	})] });
}
function Sg({ node: e, ...t }) {
	let n = e.violations ?? [];
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)(Y, {
		title: "File",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center gap-2",
			children: [/* @__PURE__ */ (0, z.jsx)(cg, { children: e.file }), n.length > 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "text-xs text-muted-foreground",
				children: [
					"(",
					n.length,
					" violations)"
				]
			})]
		})
	}), n.length > 0 && /* @__PURE__ */ (0, z.jsx)(Y, {
		title: "Violations",
		children: /* @__PURE__ */ (0, z.jsx)("div", {
			className: "space-y-2",
			children: n.map((n, r) => /* @__PURE__ */ (0, z.jsx)(dg, {
				violation: n,
				linter: e.linterName ?? "",
				file: e.target_path || e.file || "",
				workDir: e.work_dir ?? "",
				...t
			}, r))
		})
	})] });
}
function Cg({ node: e, ...t }) {
	let n = e.violations ?? [], r = e.linterName ?? "", i = e.work_dir ?? "";
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		/* @__PURE__ */ (0, z.jsxs)(Y, {
			title: "Rule",
			children: [/* @__PURE__ */ (0, z.jsx)(cg, { children: e.ruleName }), /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "ml-2 text-xs text-muted-foreground",
				children: [
					"(",
					Kh(e),
					" violations)"
				]
			})]
		}),
		e.file && /* @__PURE__ */ (0, z.jsx)(Y, {
			title: "File",
			children: /* @__PURE__ */ (0, z.jsx)(cg, { children: e.file })
		}),
		n.length > 0 && /* @__PURE__ */ (0, z.jsx)(Y, {
			title: "Violations",
			children: /* @__PURE__ */ (0, z.jsx)("div", {
				className: "space-y-2",
				children: n.map((n, a) => /* @__PURE__ */ (0, z.jsx)(dg, {
					violation: n,
					linter: r,
					file: n.raw_file || e.target_path || e.file || "",
					workDir: i,
					showFile: !e.file,
					...t
				}, a))
			})
		})
	] });
}
var wg = {
	entity: "Entity kind",
	url: "Host",
	other: "Target"
};
function Tg({ node: e, ...t }) {
	let n = e.violations ?? [];
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)(Y, {
		title: wg[e.targetKind ?? "other"],
		children: [/* @__PURE__ */ (0, z.jsx)(cg, { children: e.name }), /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "ml-2 text-xs text-muted-foreground",
			children: [
				"(",
				Kh(e),
				" violations)"
			]
		})]
	}), n.length > 0 && /* @__PURE__ */ (0, z.jsx)(Y, {
		title: "Violations",
		children: /* @__PURE__ */ (0, z.jsx)("div", {
			className: "space-y-2",
			children: n.map((n, r) => /* @__PURE__ */ (0, z.jsx)(dg, {
				violation: n,
				linter: e.linterName ?? "",
				file: "",
				workDir: e.work_dir ?? "",
				showFile: !0,
				...t
			}, r))
		})
	})] });
}
var Eg = {
	linter: "Linter",
	"lint-folder": "Folder",
	"lint-file": "File",
	"lint-rule": "Rule",
	"lint-rule-group": "Rule",
	"lint-target": "Target",
	"linter-error": "Linter error"
};
function Dg({ node: e, actions: t, onIgnore: n, ignoreBusy: r }) {
	let i = e.kind === "linter-error" ? 0 : Kh(e);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-w-0 items-center gap-2 border-b border-border px-density-4 py-density-2",
		"data-detail-header": "",
		children: [
			e.kind === "linter" ? /* @__PURE__ */ (0, z.jsx)(ol, {
				tool: Gh(e),
				className: "text-lg"
			}) : e.kind === "linter-error" ? /* @__PURE__ */ (0, z.jsx)(al, {
				severity: "error",
				className: "text-lg"
			}) : null,
			/* @__PURE__ */ (0, z.jsx)("h2", {
				className: "min-w-0 shrink truncate text-base font-semibold",
				title: e.name,
				children: e.name
			}),
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "inline-flex shrink-0 items-center rounded bg-muted px-1.5 py-0.5 text-xs text-muted-foreground",
				children: Eg[e.kind]
			}),
			i > 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "shrink-0 text-xs text-muted-foreground",
				children: [
					i,
					" violation",
					i === 1 ? "" : "s"
				]
			}),
			n && t.length > 0 && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "ml-auto shrink-0",
				"data-lint-node-actions": "",
				children: /* @__PURE__ */ (0, z.jsx)(og, {
					actions: t,
					onIgnore: n,
					busy: !!r,
					align: "right"
				})
			})
		]
	});
}
function Og({ node: e, results: t, onIgnore: n, ignoreBusy: r, onOpenFile: i, loadSource: a, entityHref: o, renderRun: s }) {
	if (!e) return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex h-full items-center justify-center text-sm text-muted-foreground",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "text-center",
			children: [/* @__PURE__ */ (0, z.jsx)(D, {
				icon: or,
				className: "mb-2 block text-4xl"
			}), "Select a linter, rule or file to view its findings."]
		})
	});
	let c = {
		onIgnore: n,
		ignoreBusy: r,
		onOpenFile: i,
		loadSource: a,
		entityHref: o
	};
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex h-full min-h-0 flex-col",
		children: [/* @__PURE__ */ (0, z.jsx)(Dg, {
			node: e,
			actions: Nh(e, t),
			onIgnore: n,
			ignoreBusy: r
		}), /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "min-h-0 flex-1 space-y-4 overflow-y-auto p-density-4",
			children: [
				e.kind === "linter" && /* @__PURE__ */ (0, z.jsx)(yg, {
					node: e,
					renderRun: s
				}),
				e.kind === "linter-error" && /* @__PURE__ */ (0, z.jsx)(bg, { node: e }),
				e.kind === "lint-folder" && /* @__PURE__ */ (0, z.jsx)(xg, {
					node: e,
					results: t
				}),
				e.kind === "lint-file" && /* @__PURE__ */ (0, z.jsx)(Sg, {
					node: e,
					...c
				}),
				(e.kind === "lint-rule" || e.kind === "lint-rule-group") && /* @__PURE__ */ (0, z.jsx)(Cg, {
					node: e,
					...c
				}),
				e.kind === "lint-target" && /* @__PURE__ */ (0, z.jsx)(Tg, {
					node: e,
					...c
				})
			]
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/grouping.js
var kg = "(no rule)", Ag = 5;
function jg(e) {
	return e.rule?.method || kg;
}
function Mg(e) {
	return e.slice().sort((e, t) => (e.line ?? 0) - (t.line ?? 0));
}
function Ng(e) {
	let t = e.indexOf("\n");
	return t === -1 ? e : e.slice(0, t);
}
function Pg(e, t) {
	let n = /* @__PURE__ */ new Map();
	for (let r of e) {
		let e = n.get(t(r));
		e ? e.push(r) : n.set(t(r), [r]);
	}
	return n;
}
function Fg(e) {
	return Array.from(e.keys()).sort();
}
function Ig(e, t) {
	let n = e.filter((e) => Ys(e.linter, t.linter)), r = new Set(n.flatMap((e) => e.work_dir ? [vl(e.work_dir)] : [])).size > 1, i = [];
	for (let e of n) for (let n of e.violations ?? []) {
		if (!Ys(Ih(n), t.severity)) continue;
		let a = yl(n.file, e.work_dir), o = Sl(a, e.work_dir, r);
		i.push({
			linter: e.linter,
			result: e,
			v: {
				...n,
				raw_file: a,
				file: o
			},
			file: o,
			rawFile: a,
			workDir: e.work_dir
		});
	}
	return i;
}
function Lg(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) t.has(n.linter) || t.set(n.linter, n);
	return t;
}
function Rg() {
	return {
		name: "",
		path: void 0,
		rawPath: "",
		folders: /* @__PURE__ */ new Map(),
		leaves: /* @__PURE__ */ new Map()
	};
}
function zg(e, t, n, r) {
	let i = bl(t), a = bl(n);
	if (i.length === 0 || a.length === 0) throw Error(`lint: cannot place violation, empty path (file=${JSON.stringify(t)}, raw=${JSON.stringify(n)})`);
	let o = i.slice(0, -1), s = a.slice(0, -1), c = o.length - s.length, l = e;
	o.forEach((e, t) => {
		let n = l.folders.get(e);
		if (!n) {
			let r = Math.max(0, Math.min(s.length, t + 1 - c));
			n = {
				name: e,
				path: l.path ? `${l.path}/${e}` : e,
				rawPath: s.slice(0, r).join("/"),
				folders: /* @__PURE__ */ new Map(),
				leaves: /* @__PURE__ */ new Map()
			}, l.folders.set(e, n);
		}
		l = n;
	});
	let u = i[i.length - 1], d = l.leaves.get(u);
	return d || (d = r(), l.leaves.set(u, d)), d;
}
function Bg(e, t, n) {
	let r = n.some((e) => e.failed);
	return {
		name: e,
		kind: t,
		children: n,
		failed: r,
		passed: !r,
		skipped: !1
	};
}
function Vg(e) {
	let t = new Set(e.flatMap((e) => e.work_dir ? [e.work_dir] : []));
	return t.size === 1 ? Array.from(t)[0] : void 0;
}
function Hg(e) {
	let t = Lh(e.violations) !== "info";
	return {
		name: e.name,
		kind: e.kind,
		file: e.file,
		target_path: e.rawFile,
		work_dir: e.workDir,
		linterName: e.linterName,
		violations: Mg(e.violations),
		failed: t,
		passed: !t,
		skipped: !1
	};
}
function Ug(e, t, n) {
	return {
		...Bg(e, "linter", n),
		linter: t,
		linterName: e
	};
}
var Wg = {
	entity: 0,
	url: 1,
	other: 2
};
function Gg(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) {
		if (n.file) continue;
		let e = Td(n.v), r = `${e.kind}\u0000${e.name}`, i = t.get(r);
		i ? i.flats.push(n) : t.set(r, {
			group: e,
			flats: [n]
		});
	}
	return Array.from(t.values()).sort((e, t) => Wg[e.group.kind] - Wg[t.group.kind] || e.group.name.localeCompare(t.group.name));
}
function Kg(e, t, n) {
	return Gg(e).map(({ group: e, flats: r }) => ({
		...Hg({
			name: e.name,
			kind: "lint-target",
			linterName: t,
			violations: r.map((e) => e.v),
			workDir: r[0].workDir
		}),
		targetKind: e.kind,
		...n ? { ruleName: n } : {}
	}));
}
function qg(e) {
	let t = Bh(e);
	return {
		name: Ng(t),
		kind: "linter-error",
		linterName: e.linter,
		linter: e,
		work_dir: e.work_dir,
		failed: !0,
		passed: !1,
		skipped: !1,
		message: t
	};
}
function Jg(e, t, n) {
	let r = Fg(e.folders).map((r) => {
		let i = e.folders.get(r), a = Bg(i.name, "lint-folder", Jg(i, t, n));
		return {
			...a,
			file: i.path,
			target_path: i.rawPath,
			linterName: t,
			...n ? { ruleName: n } : {},
			work_dir: Vg(a.children)
		};
	}), i = Fg(e.leaves).map((r) => {
		let i = e.leaves.get(r), a = Hg({
			name: r,
			kind: "lint-file",
			file: e.path ? `${e.path}/${r}` : r,
			rawFile: i.rawFile,
			linterName: t,
			violations: i.violations,
			workDir: i.workDir
		});
		return n ? {
			...a,
			ruleName: n
		} : a;
	});
	return [...r, ...i];
}
function Yg(e, t) {
	let n = Fg(e.folders).map((n) => {
		let r = e.folders.get(n), i = Bg(r.name, "lint-folder", Yg(r, t));
		return {
			...i,
			file: r.path,
			target_path: r.rawPath,
			work_dir: Vg(i.children)
		};
	}), r = Fg(e.leaves).map((n) => {
		let r = e.leaves.get(n), i = e.path ? `${e.path}/${n}` : n, a = Fg(r).map((e) => {
			let { workDir: n, rules: a } = r.get(e), o = Fg(a).map((t) => {
				let r = a.get(t);
				return {
					...Hg({
						name: t,
						kind: "lint-rule",
						file: i,
						rawFile: r[0]?.raw_file ?? i,
						linterName: e,
						violations: r,
						workDir: n
					}),
					ruleName: t
				};
			});
			return {
				...Ug(e, t.get(e), o),
				file: i,
				target_path: o[0]?.target_path,
				work_dir: n
			};
		});
		return {
			...Bg(n, "lint-file", a),
			file: i,
			target_path: a[0]?.target_path,
			work_dir: Vg(a)
		};
	});
	return [...n, ...r];
}
function Xg(e) {
	let t = Rg();
	for (let n of e) n.file && zg(t, n.file, n.rawFile ?? n.file, () => ({
		rawFile: n.rawFile ?? n.file,
		workDir: n.workDir,
		violations: []
	})).violations.push(n.v);
	return t;
}
function Zg(e, t) {
	let n = Lg(e), r = Pg(Ig(e, t), (e) => e.linter);
	return Array.from(r.keys()).sort().map((e) => {
		let t = Pg(r.get(e), (e) => jg(e.v)), i = Array.from(t.keys()).sort().map((r) => {
			let i = t.get(r), a = [...Jg(Xg(i), e, r), ...Kg(i, e, r)];
			return {
				...Bg(r, "lint-rule-group", a),
				linterName: e,
				ruleName: r,
				work_dir: Vg(a) ?? n.get(e)?.work_dir
			};
		});
		return Ug(e, n.get(e), i);
	});
}
function Qg(e, t) {
	let n = Lg(e), r = Pg(Ig(e, t), (e) => e.linter);
	return Array.from(r.keys()).sort().map((e) => {
		let t = r.get(e);
		return Ug(e, n.get(e), [...Jg(Xg(t), e), ...Kg(t, e)]);
	});
}
function $g(e, t) {
	let n = Lg(e), r = Ig(e, t), i = Rg();
	for (let e of r) {
		if (!e.file) continue;
		let t = zg(i, e.file, e.rawFile ?? e.file, () => /* @__PURE__ */ new Map()), n = t.get(e.linter);
		n || (n = {
			workDir: e.workDir,
			rules: /* @__PURE__ */ new Map()
		}, t.set(e.linter, n));
		let r = jg(e.v);
		n.rules.set(r, [...n.rules.get(r) ?? [], e.v]);
	}
	let a = Gg(r).map(({ group: e, flats: t }) => {
		let r = Pg(t, (e) => e.linter), i = Fg(r).map((e) => {
			let t = Pg(r.get(e), (e) => jg(e.v)), i = n.get(e)?.work_dir, a = Fg(t).map((n) => ({
				...Hg({
					name: n,
					kind: "lint-rule",
					linterName: e,
					violations: t.get(n).map((e) => e.v),
					workDir: i
				}),
				ruleName: n
			}));
			return {
				...Ug(e, n.get(e), a),
				work_dir: i
			};
		});
		return {
			...Bg(e.name, "lint-target", i),
			targetKind: e.kind,
			work_dir: Vg(i)
		};
	});
	return [...Yg(i, n), ...a];
}
function e_(e, t) {
	if (t.length > 1) return `${e} (${t.length})`;
	let n = t[0];
	return n?.line ? n.column ? `${e}:${n.line}:${n.column}` : `${e}:${n.line}` : e;
}
function t_(e) {
	if (e.file) return `file\u0000${e.file}`;
	let t = Td(e.v);
	return `${t.kind}\u0000${t.name}`;
}
function n_(e, t, n) {
	let r = n[0], i = n.map((e) => e.v);
	if (!r.file) {
		let n = Td(r.v);
		return {
			...Hg({
				name: i.length > 1 ? `${n.name} (${i.length})` : n.name,
				kind: "lint-target",
				linterName: t,
				violations: i,
				workDir: r.workDir
			}),
			targetKind: n.kind,
			ruleName: e
		};
	}
	return {
		...Hg({
			name: e_(r.file, i),
			kind: "lint-file",
			file: r.file,
			rawFile: r.rawFile,
			linterName: t,
			violations: i,
			workDir: r.workDir
		}),
		ruleName: e
	};
}
function r_(e, t, n) {
	let r = Pg(n, t_), i = Array.from(r.keys()), a = i.slice(0, Ag).map((n) => n_(e, t, r.get(n))), o = i.length - a.length;
	o > 0 && a.push({
		name: `… ${o} more file${o === 1 ? "" : "s"}`,
		kind: "lint-file",
		linterName: t,
		ruleName: e,
		failed: !1,
		passed: !0,
		skipped: !1
	});
	let s = n.find((e) => e.v.message)?.v.message;
	return {
		...Bg(s ? `${e} (${n.length}) — ${s}` : `${e} (${n.length})`, "lint-rule-group", a),
		linterName: t,
		ruleName: e
	};
}
function i_(e, t) {
	let n = Lg(e), r = Pg(Ig(e, t), (e) => e.linter), i = e.filter((e) => Ys(e.linter, t.linter)), a = new Map(i.filter((e) => e.skipped).map((e) => [e.linter, e.error || "skipped"]));
	return Array.from(new Set(i.map((e) => e.linter))).sort().map((e) => {
		let t = r.get(e) ?? [];
		if (t.length === 0 && a.has(e)) return {
			name: e,
			kind: "linter",
			linter: n.get(e),
			linterName: e,
			skipped: !0,
			passed: !1,
			failed: !1,
			message: `skipped: ${a.get(e)}`
		};
		let i = Pg(t, (e) => jg(e.v)), o = Array.from(i.keys()).sort((e, t) => i.get(t).length - i.get(e).length || e.localeCompare(t));
		return Ug(e, n.get(e), o.map((t) => r_(t, e, i.get(t))));
	});
}
function a_(e, t, n) {
	let r = Pg(t.filter((e) => zh(e) && Ys(e.linter, n.linter)), (e) => e.linter);
	if (r.size === 0) return e;
	let i = new Map(e.filter((e) => e.kind === "linter").map((e) => [e.name, e]));
	for (let [e, t] of r) {
		let n = t.map(qg), r = i.get(e);
		i.set(e, r ? {
			...r,
			children: [...n, ...r.children ?? []],
			failed: !0,
			passed: !1
		} : Ug(e, t[0], n));
	}
	return [...e.filter((e) => e.kind !== "linter"), ...Fg(i).map((e) => i.get(e))];
}
function o_(e, t = /* @__PURE__ */ new Set()) {
	for (let n of e) n.kind === "linter" && n.linterName && t.add(n.linterName), o_(n.children ?? [], t);
	return t;
}
function s_(e, t, n) {
	let r = o_(e), i = /* @__PURE__ */ new Map();
	for (let e of t) Rh(e) && Ys(e.linter, n.linter) && !r.has(e.linter) && i.set(e.linter, e);
	let a = (e) => e.map((e) => {
		let t = e.children ? a(e.children) : void 0, n = e.kind === "linter" && e.linter !== void 0 && Rh(e.linter);
		return {
			...e,
			...t ? { children: t } : {},
			...n ? { passed: !1 } : {}
		};
	});
	if (i.size === 0) return a(e);
	let o = Array.from(i.values()).map((e) => Ug(e.linter, e, [])), s = new Map([...e.filter((e) => e.kind === "linter"), ...o].map((e) => [e.name, e]));
	return a([...e.filter((e) => e.kind !== "linter"), ...Fg(s).map((e) => s.get(e))]);
}
var c_ = [
	"running",
	"pending",
	"failed",
	"findings",
	"passed"
];
function l_(e) {
	let t = e.linter?.status === "running" ? "running" : e.linter?.status === "pending" ? "pending" : e.children?.some((e) => e.kind === "linter-error") ? "failed" : Kh(e) > 0 ? "findings" : "passed", n = (e.children ?? []).filter((e) => e.kind === "linter").map(l_);
	return Math.min(c_.indexOf(t), ...n);
}
function u_(e) {
	return e.map((e) => ({
		node: e,
		bucket: l_(e)
	})).sort((e, t) => e.bucket - t.bucket || (e.node.name < t.node.name ? -1 : +(e.node.name > t.node.name))).map(({ node: e }) => e);
}
function d_(e, t, n) {
	let r = Lg(t.filter((e) => Ys(e.linter, n.linter))), i = (e) => {
		for (let t = e.lastIndexOf("/"); t > 0; t = e.lastIndexOf("/", t - 1)) if (r.has(e.slice(0, t))) return e.slice(0, t);
	}, a = new Map(e.filter((e) => e.kind === "linter").map((e) => [e.name, e])), o = Pg(Array.from(r.keys()).filter((e) => i(e) !== void 0), (e) => i(e));
	if (o.size === 0) return e;
	let s = (e, t) => {
		let n = a.get(e) ?? Ug(e, r.get(e), []), i = (o.get(e) ?? []).map((t) => s(t, e)), c = t ? {
			name: e.slice(t.length + 1),
			nestedUnder: t
		} : {};
		if (i.length === 0) return {
			...n,
			...c
		};
		let l = n.children ?? [], u = n.failed || i.some((e) => e.failed);
		return {
			...n,
			...c,
			children: [
				...l.filter((e) => e.kind === "linter-error"),
				...u_(i),
				...l.filter((e) => e.kind !== "linter-error")
			],
			failed: u,
			passed: n.passed && !u && i.every((e) => e.passed || e.skipped)
		};
	}, c = /* @__PURE__ */ new Set([...a.keys(), ...o.keys()]);
	return [...e.filter((e) => e.kind !== "linter"), ...Array.from(c).filter((e) => i(e) === void 0).map((e) => s(e))];
}
function f_(e, t) {
	let n = e.trim(), r = t.trim();
	return n && r ? `${n.replace(/\/+$/, "")}/${r.replace(/^\/+/, "")}` : n || r;
}
function p_(e, t) {
	return e.map((e) => {
		if (!e.children || e.children.length === 0) return e;
		let n = p_(e.children, t);
		if (n.length === 1 && e.kind === t) {
			let [t] = n;
			return {
				...t,
				name: f_(e.name, t.name)
			};
		}
		return {
			...e,
			children: n
		};
	});
}
function m_(e, t = []) {
	let n = e.map((e) => xh(e.name)), r = Pg(n, (e) => e), i = /* @__PURE__ */ new Map();
	return e.map((e, a) => {
		let o = n[a], s = (i.get(o) ?? 0) + 1;
		i.set(o, s);
		let c = r.get(o).length > 1 ? `${o}~${s}` : o, l = [...t, c], { children: u, ...d } = e;
		return {
			...d,
			route_path: l.join("/"),
			...u ? { children: m_(u, l) } : {}
		};
	});
}
var h_ = {
	"linter-rule-file": Zg,
	"linter-file": Qg,
	"file-linter-rule": $g,
	summary: i_
};
function g_({ results: e, grouping: t, filters: n }) {
	let r = s_(a_(h_[t](e, n), e, n), e, n), i = t === "file-linter-rule" ? r : u_(d_(r, e, n));
	return m_(t === "summary" ? i : p_(i, "lint-folder"));
}
function __(e, t) {
	if (!t) return null;
	for (let n of e) {
		if (n.route_path === t) return n;
		let e = n.children ? __(n.children, t) : null;
		if (e) return e;
	}
	return null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/use-problem-expansion.js
function v_(e) {
	let [t, n] = (0, R.useState)([]);
	return (0, R.useEffect)(() => {
		n((t) => {
			let n = t.filter((t) => e.includes(t));
			return n.length === t.length ? t : n;
		});
	}, [e]), [t, n];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/diagnostic-identity.js
function y_(e) {
	let t = /* @__PURE__ */ new Map();
	return e.map((e) => {
		let n = JSON.stringify(e), r = t.get(n) ?? 0;
		return t.set(n, r + 1), `${n}:${r}`;
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/LintTable.js
var b_ = {
	error: 0,
	warning: 1,
	info: 2
};
function x_(e, t) {
	let n = Ig(e, {
		severity: /* @__PURE__ */ new Map(),
		linter: /* @__PURE__ */ new Map()
	}), r = y_(n.map((e) => [
		e.workDir,
		e.rawFile,
		e.linter,
		e.v.rule?.method,
		e.v.line,
		e.v.column,
		e.v.end_line,
		e.v.end_column,
		e.v.message,
		e.v.severity
	]));
	return n.map((e, t) => ({
		id: r[t],
		severity: Ih(e.v),
		linter: e.linter,
		rule: e.v.rule?.method ?? "",
		location: e.file ? `${e.file}${e.v.line ? `:${e.v.line}` : ""}` : Ed(e.v, !0),
		message: e.v.message ?? "",
		flat: e
	})).filter(({ flat: e }) => Ys(e.linter, t.linter) && Ys(Ih(e.v), t.severity));
}
var S_ = [
	{
		key: "severity",
		label: "Severity",
		sortable: !0,
		sortValue: (e) => b_[e],
		shrink: !0,
		render: (e) => /* @__PURE__ */ (0, z.jsx)("span", {
			className: "inline-flex items-center gap-1",
			children: /* @__PURE__ */ (0, z.jsx)(al, { severity: e })
		})
	},
	{
		key: "linter",
		label: "Linter",
		sortable: !0,
		shrink: !0,
		render: (e) => /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "inline-flex items-center gap-1",
			children: [/* @__PURE__ */ (0, z.jsx)(ol, { tool: e }), el(e)?.label ?? e]
		})
	},
	{
		key: "rule",
		label: "Rule",
		sortable: !0,
		render: (e) => /* @__PURE__ */ (0, z.jsx)("span", {
			className: "font-mono text-xs",
			children: e
		})
	},
	{
		key: "location",
		label: "Location",
		sortable: !0,
		render: (e) => /* @__PURE__ */ (0, z.jsx)("span", {
			title: e,
			className: "block max-w-40 truncate font-mono text-xs",
			children: e
		})
	},
	{
		key: "message",
		label: "Message",
		grow: !0
	}
];
function C_({ results: e, filters: t, className: n, ...r }) {
	let { ref: i, wider: a } = u(640), o = (0, R.useMemo)(() => [...S_, {
		key: "actions",
		label: "",
		shrink: !0,
		render: (e, t) => /* @__PURE__ */ (0, z.jsx)(ig, { items: rg({
			violation: t.flat.v,
			linter: t.flat.linter,
			file: t.flat.rawFile ?? "",
			workDir: t.flat.workDir ?? "",
			...r
		}) })
	}], [r]), [s, c] = v_((0, R.useMemo)(() => x_(e, {
		severity: /* @__PURE__ */ new Map(),
		linter: /* @__PURE__ */ new Map()
	}).map((e) => e.id), [e])), l = (0, R.useMemo)(() => x_(e, t), [e, t]);
	return /* @__PURE__ */ (0, z.jsx)("div", {
		ref: i,
		className: "min-w-0",
		children: a ? /* @__PURE__ */ (0, z.jsx)(y, {
			data: l,
			columns: o,
			getRowId: (e) => e.id,
			defaultSort: {
				key: "severity",
				dir: "asc"
			},
			emptyMessage: "No violations match the current filters",
			detailStyle: "row",
			expandedRowIds: s,
			onExpandedRowIdsChange: c,
			renderExpandedRow: ({ flat: e }) => /* @__PURE__ */ (0, z.jsx)(ug, {
				violation: e.v,
				linter: e.linter,
				file: e.rawFile ?? "",
				workDir: e.workDir ?? "",
				...r
			}),
			...n ? { className: n } : {}
		}) : /* @__PURE__ */ (0, z.jsx)("div", { children: l.slice().sort((e, t) => b_[e.severity] - b_[t.severity]).map(({ id: e, flat: t }) => /* @__PURE__ */ (0, z.jsx)(dg, {
			expanded: s.includes(e),
			onExpandedChange: (t) => c((n) => t ? [...n, e] : n.filter((t) => t !== e)),
			violation: t.v,
			linter: t.linter,
			file: t.rawFile ?? "",
			workDir: t.workDir ?? "",
			showFile: !0,
			...r
		}, e)) })
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/list-grouping.js
function w_(e, t) {
	let n = Ig(e, t), r = y_(n.map((e) => [
		e.workDir,
		e.rawFile,
		e.linter,
		e.v.rule?.method,
		e.v.line,
		e.v.column,
		e.v.end_line,
		e.v.end_column,
		e.v.message,
		e.v.severity
	])), i = /* @__PURE__ */ new Map();
	return n.forEach((e, t) => {
		let n = i.get(e.linter) ?? /* @__PURE__ */ new Map();
		i.set(e.linter, n);
		let a = e.file ?? "";
		n.set(a, [...n.get(a) ?? [], {
			id: r[t],
			flat: e
		}]);
	}), [...i].map(([e, t]) => ({
		linter: e,
		count: [...t.values()].reduce((e, t) => e + t.length, 0),
		files: [...t].sort(([e], [t]) => e.localeCompare(t)).map(([e, t]) => ({
			file: e,
			violations: t.slice().sort((e, t) => (e.flat.v.line ?? 0) - (t.flat.v.line ?? 0))
		}))
	}));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/LintList.js
function T_(e) {
	let { line: t, column: n } = e.v;
	return t ? n ? `:${t}:${n}` : `:${t}` : "";
}
function E_({ file: e }) {
	let t = e.lastIndexOf("/") + 1;
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [t > 0 && /* @__PURE__ */ (0, z.jsx)("span", {
		className: "text-muted-foreground",
		children: e.slice(0, t)
	}), /* @__PURE__ */ (0, z.jsx)("span", {
		className: "text-blue-600 dark:text-blue-400",
		children: e.slice(t)
	})] });
}
function D_({ results: e, filters: t, className: n, ...r }) {
	let [i, a] = v_((0, R.useMemo)(() => w_(e, {
		severity: /* @__PURE__ */ new Map(),
		linter: /* @__PURE__ */ new Map()
	}).flatMap((e) => e.files.flatMap((e) => e.violations.map((e) => e.id))), [e])), o = (0, R.useMemo)(() => w_(e, t), [e, t]), s = (e) => a((t) => t.includes(e) ? t.filter((t) => t !== e) : [...t, e]);
	return o.length === 0 ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "p-6 text-center text-sm text-muted-foreground",
		children: "No violations match the current filters"
	}) : /* @__PURE__ */ (0, z.jsx)("ul", {
		className: M("space-y-2 p-density-3 font-mono text-xs", n),
		"data-lint-list": "",
		children: o.map((e) => /* @__PURE__ */ (0, z.jsxs)("li", {
			"data-lint-list-linter": e.linter,
			children: [/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex items-center gap-1.5",
				children: [
					/* @__PURE__ */ (0, z.jsx)(ol, { tool: e.linter }),
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "font-semibold text-foreground",
						children: el(e.linter)?.label ?? e.linter
					}),
					/* @__PURE__ */ (0, z.jsxs)("span", {
						className: "text-muted-foreground",
						children: [
							"(",
							e.count,
							" violation",
							e.count === 1 ? "" : "s",
							")"
						]
					})
				]
			}), /* @__PURE__ */ (0, z.jsx)("ul", { children: e.files.map(({ file: e, violations: t }) => /* @__PURE__ */ (0, z.jsx)("li", {
				className: "mt-0.5",
				"data-lint-list-file": e,
				children: /* @__PURE__ */ (0, z.jsx)("ul", { children: t.map(({ id: t, flat: n }) => {
					let a = i.includes(t);
					return /* @__PURE__ */ (0, z.jsxs)("li", {
						"data-lint-violation": "",
						children: [/* @__PURE__ */ (0, z.jsxs)("div", {
							className: "group flex items-start gap-1 rounded hover:bg-accent/50",
							children: [/* @__PURE__ */ (0, z.jsxs)("button", {
								type: "button",
								"aria-expanded": a,
								"data-lint-line": "",
								onClick: () => s(t),
								className: "min-w-0 flex-1 py-0.5 text-left",
								children: [/* @__PURE__ */ (0, z.jsxs)("span", {
									className: "flex min-w-0 items-center gap-1.5",
									children: [
										/* @__PURE__ */ (0, z.jsx)(D, {
											icon: st,
											className: M("shrink-0 text-muted-foreground transition-transform", a && "rotate-90")
										}),
										/* @__PURE__ */ (0, z.jsx)(al, {
											severity: Ih(n.v),
											className: "shrink-0"
										}),
										/* @__PURE__ */ (0, z.jsxs)("span", {
											className: "min-w-0 truncate",
											title: e === "" ? void 0 : `${e}${T_(n)}`,
											"data-lint-location": "",
											children: [
												e !== "" && /* @__PURE__ */ (0, z.jsx)(E_, { file: e }),
												/* @__PURE__ */ (0, z.jsx)("span", {
													className: "text-muted-foreground",
													children: T_(n)
												}),
												n.v.rule?.method && /* @__PURE__ */ (0, z.jsxs)("span", {
													className: "text-muted-foreground",
													children: [
														" (",
														n.v.rule.method,
														")"
													]
												})
											]
										})
									]
								}), /* @__PURE__ */ (0, z.jsx)("span", {
									className: "block break-words pl-[18px] text-foreground",
									"data-lint-message": "",
									children: n.v.message ?? ""
								})]
							}), /* @__PURE__ */ (0, z.jsx)("div", {
								className: "-my-1 opacity-0 focus-within:opacity-100 group-hover:opacity-100",
								children: /* @__PURE__ */ (0, z.jsx)(ig, { items: rg({
									violation: n.v,
									linter: n.linter,
									file: n.rawFile ?? "",
									workDir: n.workDir ?? "",
									...r
								}) })
							})]
						}), a && /* @__PURE__ */ (0, z.jsx)("div", {
							className: "mb-1 ml-[18px] font-sans",
							children: /* @__PURE__ */ (0, z.jsx)(ug, {
								violation: n.v,
								linter: n.linter,
								file: n.rawFile ?? "",
								workDir: n.workDir ?? "",
								showMessage: !1,
								...r
							})
						})]
					}, t);
				}) })
			}, e)) })]
		}, e.linter))
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/grouping-options.js
var O_ = [
	{
		key: "linter-rule-file",
		label: "Linter · Rule · File",
		icon: A
	},
	{
		key: "linter-file",
		label: "Linter · File",
		icon: ce
	},
	{
		key: "file-linter-rule",
		label: "File · Linter · Rule",
		icon: Je
	},
	{
		key: "summary",
		label: "Summary",
		icon: Ve
	}
], k_ = {
	autoSubmit: !1,
	compact: !1
};
function A_({ label: e, options: t, state: n, onChange: r }) {
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		"aria-label": e,
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "mb-1 text-xs font-medium text-muted-foreground",
			children: e
		}), /* @__PURE__ */ (0, z.jsx)(l.Provider, {
			value: k_,
			children: /* @__PURE__ */ (0, z.jsx)(w, {
				chrome: "embedded",
				filter: {
					key: e,
					kind: "multi",
					label: e,
					options: t,
					value: Object.fromEntries(n),
					onChange: (e) => r(new Map(Object.entries(e)))
				}
			})
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/ProblemViewOptions.js
function j_({ active: e, children: t }) {
	return /* @__PURE__ */ (0, z.jsx)(De, {
		label: `View Options${e ? ` (${e})` : ""}`,
		menuLabel: "Problem view options",
		variant: "ghost",
		menuClassName: "max-h-[70vh] w-80 overflow-y-auto p-3",
		children: () => /* @__PURE__ */ (0, z.jsx)("div", {
			className: "space-y-3",
			children: t
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/LintFilterBar.js
var M_ = [
	"error",
	"warning",
	"info"
];
function N_({ grouping: e, onGroupingChange: t, className: n }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		role: "group",
		"aria-label": "Group by",
		className: M("space-y-1", n),
		children: O_.map((n) => /* @__PURE__ */ (0, z.jsx)("button", {
			type: "button",
			"aria-pressed": n.key === e,
			className: M("block w-full rounded px-2 py-1 text-left text-xs hover:bg-muted", n.key === e && "bg-muted font-medium"),
			title: `Group by ${n.label}`,
			onClick: () => t(n.key),
			children: n.label
		}, n.key))
	});
}
function P_({ results: e, filters: t, onFiltersChange: n, className: r }) {
	let i = Hh(e, t.linter), a = Uh(e, t.severity), o = [.../* @__PURE__ */ new Set([...Vh(e), ...t.linter.keys()])], s = t.severity.size > 0 || t.linter.size > 0, c = M_.filter((e) => i[e] > 0 || t.severity.size > 0).map((e) => ({
		value: e,
		label: Yc[e].label,
		icon: /* @__PURE__ */ (0, z.jsx)(al, { severity: e }),
		count: i[e]
	})), l = o.map((e) => ({
		value: e,
		label: el(e)?.label ?? e,
		title: e,
		icon: /* @__PURE__ */ (0, z.jsx)(ol, { tool: e }),
		count: a[e] ?? 0
	}));
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("space-y-3", r),
		"data-lint-filter-facets": "",
		children: [
			/* @__PURE__ */ (0, z.jsx)(A_, {
				label: "Severity",
				options: c,
				state: t.severity,
				onChange: (e) => n({
					...t,
					severity: e
				})
			}),
			(o.length > 1 || t.linter.size > 0) && /* @__PURE__ */ (0, z.jsx)(A_, {
				label: "Linter",
				options: l,
				state: t.linter,
				onChange: (e) => n({
					...t,
					linter: e
				})
			}),
			s && /* @__PURE__ */ (0, z.jsx)("button", {
				type: "button",
				className: "ml-1 inline-flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
				onClick: () => n({
					severity: /* @__PURE__ */ new Map(),
					linter: /* @__PURE__ */ new Map()
				}),
				children: "Clear filters"
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/LintTreeNode.js
function F_(e) {
	if (e.kind === "linter") return e.children?.find((e) => e.kind === "linter-error")?.message;
}
function I_({ node: e }) {
	switch (e.kind) {
		case "linter": return e.linter?.status === "running" ? /* @__PURE__ */ (0, z.jsx)(il, { outcome: "running" }) : e.linter?.status === "pending" ? /* @__PURE__ */ (0, z.jsx)(D, {
			icon: rr,
			title: "Pending",
			className: "shrink-0 text-muted-foreground"
		}) : F_(e) === void 0 ? el(Gh(e)) ? /* @__PURE__ */ (0, z.jsx)(ol, { tool: Gh(e) }) : /* @__PURE__ */ (0, z.jsx)(D, {
			icon: qn,
			className: "shrink-0 text-muted-foreground"
		}) : /* @__PURE__ */ (0, z.jsx)(al, { severity: "error" });
		case "lint-folder": return /* @__PURE__ */ (0, z.jsx)(D, {
			icon: ce,
			className: "shrink-0 text-muted-foreground"
		});
		case "lint-file": return /* @__PURE__ */ (0, z.jsx)(D, {
			icon: Je,
			className: "shrink-0 text-muted-foreground"
		});
		case "lint-rule":
		case "lint-rule-group": return /* @__PURE__ */ (0, z.jsx)(D, {
			icon: It,
			className: "shrink-0 text-muted-foreground"
		});
		case "lint-target": return /* @__PURE__ */ (0, z.jsx)(D, {
			icon: e.targetKind === "entity" ? zt : e.targetKind === "url" ? Gt : te,
			className: "shrink-0 text-muted-foreground"
		});
		case "linter-error": return /* @__PURE__ */ (0, z.jsx)(al, { severity: "error" });
	}
}
function L_({ node: e, selected: t, actions: n = [], onIgnore: r, ignoreBusy: i = !1 }) {
	let a = e.kind === "linter-error" ? 0 : Kh(e), o = F_(e), s = o !== void 0, c = e.skipped ? e.message : s ? "failed to run" : void 0, l = s ? o : c, u = e.kind === "linter" ? Qh(e.linter) : void 0, d = u ? `cached · ${u.replace(/ ago$/, "")}` : e.kind === "linter" && !e.linter?.status && e.linter?.duration ? uc(e.linter.duration) : "";
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		/* @__PURE__ */ (0, z.jsx)(I_, { node: e }),
		/* @__PURE__ */ (0, z.jsx)("span", {
			className: M("min-w-0 truncate", t ? "font-semibold" : "font-medium", e.kind === "linter-error" || s ? "text-red-600 dark:text-red-400" : "text-foreground", (e.skipped || e.kind === "linter" && e.linter?.status === "pending") && "text-muted-foreground"),
			title: e.name,
			children: e.name
		}),
		/* @__PURE__ */ (0, z.jsx)("span", { className: "flex-1" }),
		c && /* @__PURE__ */ (0, z.jsx)("span", {
			className: M("min-w-0 shrink-[100] truncate text-xs", s ? "text-red-600 dark:text-red-400" : "text-muted-foreground"),
			title: l,
			children: c
		}),
		d && /* @__PURE__ */ (0, z.jsx)("span", {
			className: "shrink-0 text-xs tabular-nums text-muted-foreground",
			children: d
		}),
		a > 0 && /* @__PURE__ */ (0, z.jsx)("span", {
			className: "flex shrink-0",
			title: `${a} violation${a === 1 ? "" : "s"}`,
			children: /* @__PURE__ */ (0, z.jsx)("span", {
				className: "text-xs tabular-nums text-muted-foreground",
				children: a
			})
		}),
		r && /* @__PURE__ */ (0, z.jsx)(sg, {
			actions: n,
			onIgnore: r,
			busy: i,
			label: e.name
		})
	] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/LintResults.js
var R_ = [
	{
		id: "tree",
		label: "Tree",
		icon: A
	},
	{
		id: "list",
		label: "List",
		icon: $e
	},
	{
		id: "table",
		label: "Table",
		icon: ln
	}
], z_ = 640, B_ = [
	"error",
	"warning",
	"info"
];
function V_({ results: e }) {
	let t = Hh(e, /* @__PURE__ */ new Map()), n = e.filter(zh).length;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "ml-auto flex shrink-0 items-center gap-3 text-xs text-muted-foreground",
		"data-lint-summary": "",
		children: [B_.filter((e) => t[e] > 0).map((e) => /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "inline-flex items-center gap-1",
			children: [/* @__PURE__ */ (0, z.jsx)(al, { severity: e }), /* @__PURE__ */ (0, z.jsx)("span", {
				className: "tabular-nums",
				children: t[e]
			})]
		}, e)), n > 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "text-red-600 dark:text-red-400",
			children: [
				n,
				" linter",
				n === 1 ? "" : "s",
				" failed to run"
			]
		})]
	});
}
function H_(e, t) {
	return e.length === 0 ? "No lint results" : t.severity.size > 0 || t.linter.size > 0 ? "No violations match the current filters" : "No lint violations";
}
function U_({ results: e, grouping: t, onGroupingChange: n, filters: r, onFiltersChange: i, selected: a, onSelect: o, expandAll: s, onExpandAllChange: c, onIgnore: l, ignoreBusy: d, onOpenFile: f, loadSource: p, entityHref: m, renderRun: h, headerSlot: g, title: _, view: v = "tree", onViewChange: y, defaultSplit: b = 45, className: x }) {
	let S = (0, R.useMemo)(() => g_({
		results: e,
		grouping: t,
		filters: r
	}), [
		e,
		t,
		r
	]), C = (0, R.useMemo)(() => a ? __(S, a) : null, [S, a]), { ref: w, wider: T } = u(z_), E = /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex flex-wrap items-center gap-2 border-b border-border bg-card px-density-4 py-density-2",
		"data-lint-filter-bar": "",
		children: [y && /* @__PURE__ */ (0, z.jsx)(ut, {
			size: "sm",
			"aria-label": "View",
			value: v,
			options: R_,
			onChange: y
		}), /* @__PURE__ */ (0, z.jsxs)(j_, {
			active: r.severity.size + r.linter.size,
			children: [v === "tree" && /* @__PURE__ */ (0, z.jsx)(N_, {
				grouping: t,
				onGroupingChange: n
			}), /* @__PURE__ */ (0, z.jsx)(P_, {
				results: e,
				filters: r,
				onFiltersChange: i
			})]
		})]
	}), O = /* @__PURE__ */ (0, z.jsx)(Ge, {
		className: "min-h-0",
		roots: S,
		getKey: (e) => e.route_path,
		getChildren: (e) => e.children,
		selected: C,
		onSelect: (e) => o(e.route_path),
		expandAll: s,
		onExpandAllChange: c,
		defaultOpen: (e, t) => t < 1 || e.failed,
		showSearch: !0,
		searchLabel: "Filter findings",
		getSearchText: (e) => `${e.name} ${e.linterName ?? ""} ${e.ruleName ?? ""}`,
		empty: /* @__PURE__ */ (0, z.jsx)("div", {
			className: "p-8 text-center text-sm text-muted-foreground",
			children: H_(e, r)
		}),
		renderRow: ({ node: t, selected: n }) => /* @__PURE__ */ (0, z.jsx)(L_, {
			node: t,
			selected: n,
			actions: l ? Nh(t, e) : [],
			onIgnore: l,
			ignoreBusy: d
		})
	}), k = /* @__PURE__ */ (0, z.jsx)(Og, {
		node: C,
		results: e,
		onIgnore: l,
		ignoreBusy: d,
		onOpenFile: f,
		loadSource: p,
		entityHref: m,
		renderRun: h
	}), ee = _ !== null || e.length > 0 || g != null;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		ref: w,
		className: M("flex h-full min-h-0 flex-col bg-background", x),
		"data-lint-results": "",
		children: [ee && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 border-b border-border bg-card px-density-4 py-density-2",
			"data-lint-header": "",
			children: [
				_ === void 0 ? /* @__PURE__ */ (0, z.jsxs)("h1", {
					className: "inline-flex shrink-0 items-center gap-1.5 text-base font-bold",
					children: [/* @__PURE__ */ (0, z.jsx)(D, {
						icon: or,
						className: "text-primary"
					}), "Lint Results"]
				}) : _,
				/* @__PURE__ */ (0, z.jsx)(V_, { results: e }),
				g && /* @__PURE__ */ (0, z.jsx)("div", {
					className: "flex shrink-0 items-center gap-1",
					children: g
				})
			]
		}), v === "list" ? /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [E, /* @__PURE__ */ (0, z.jsx)("div", {
			className: "min-h-0 flex-1 overflow-y-auto",
			children: /* @__PURE__ */ (0, z.jsx)(D_, {
				results: e,
				filters: r,
				onIgnore: l,
				ignoreBusy: d,
				onOpenFile: f,
				loadSource: p,
				entityHref: m
			})
		})] }) : v === "table" ? /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [E, /* @__PURE__ */ (0, z.jsx)("div", {
			className: "min-h-0 flex-1 overflow-y-auto",
			"data-lint-table": "",
			children: /* @__PURE__ */ (0, z.jsx)(C_, {
				results: e,
				filters: r,
				onIgnore: l,
				ignoreBusy: d,
				onOpenFile: f,
				loadSource: p,
				entityHref: m
			})
		})] }) : T ? /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [E, /* @__PURE__ */ (0, z.jsx)(vn, {
			className: "min-h-0 flex-1",
			defaultSplit: b,
			minLeft: 25,
			minRight: 30,
			leftClass: "border-r-2 border-border bg-muted/30",
			left: O,
			right: k
		})] }) : C ? /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex min-h-0 flex-1 flex-col",
			children: [/* @__PURE__ */ (0, z.jsxs)("button", {
				type: "button",
				onClick: () => o(null),
				className: "inline-flex items-center gap-1.5 border-b border-border px-density-3 py-density-2 text-left text-sm text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
				children: [/* @__PURE__ */ (0, z.jsx)(D, { icon: ct }), "Back to results"]
			}), /* @__PURE__ */ (0, z.jsx)("div", {
				className: "min-h-0 flex-1 overflow-hidden",
				children: k
			})]
		}) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [E, /* @__PURE__ */ (0, z.jsx)("div", {
			className: "min-h-0 flex-1 overflow-y-auto",
			children: O
		})] })]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/har/HarPanel.js
var W_ = 80, G_ = (0, R.createContext)(void 0), K_ = [
	{
		key: "request.method",
		label: "Method",
		shrink: !0
	},
	{
		key: "request.url",
		label: "URL",
		grow: !0,
		render: (e, t) => /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "inline-flex min-w-0 items-baseline gap-density-2",
			children: [/* @__PURE__ */ (0, z.jsx)("span", {
				title: String(e ?? ""),
				children: String(e ?? "")
			}), t._error ? /* @__PURE__ */ (0, z.jsx)("span", {
				className: "text-destructive text-xs",
				title: t._error,
				children: Q_(t._error)
			}) : null]
		})
	},
	{
		key: "response.status",
		label: "Status",
		shrink: !0,
		render: (e, t) => /* @__PURE__ */ (0, z.jsx)(J_, {
			status: Number(e ?? 0),
			entry: t
		}),
		sortValue: (e) => Number(e ?? 0),
		filterValue: (e, t) => Z_(Number(e ?? 0), t)
	},
	{
		key: "time",
		label: "Time",
		align: "right",
		shrink: !0,
		render: (e, t) => t._pending ? /* @__PURE__ */ (0, z.jsx)(Y_, { entry: t }) : `${Number(e ?? 0).toFixed(0)}ms`,
		sortValue: (e, t) => t._pending ? X_(t, Date.now()) : Number(e ?? 0)
	},
	{
		key: "response.bodySize",
		label: "Size",
		align: "right",
		shrink: !0,
		render: (e) => sv(Number(e ?? 0)),
		sortValue: (e) => Number(e ?? 0)
	},
	{
		key: "response.content.mimeType",
		label: "Type",
		shrink: !0
	}
];
function q_({ entries: e, search: t, emptyLabel: n = "No HTTP traffic captured", className: r, bodySource: i, menuActions: a }) {
	let o = (0, R.useMemo)(() => t === void 0 || t.trim() === "" ? e : e.filter((e) => ov(t.trim().toLowerCase(), e)), [e, t]), s = (0, R.useMemo)(() => e.filter((e) => e._pending).length, [e]), c = Uc(s > 0);
	return !e || e.length === 0 ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "p-density-6 text-center text-muted-foreground text-sm",
		children: n
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		className: `flex h-full min-h-0 flex-col ${r ?? ""}`,
		children: /* @__PURE__ */ (0, z.jsx)(G_.Provider, {
			value: c,
			children: /* @__PURE__ */ (0, z.jsx)(y, {
				data: o,
				columns: K_,
				autoFilter: !0,
				showGlobalFilter: t === void 0,
				globalFilterPlaceholder: "Filter URL, method, or body…",
				defaultSort: {
					key: "time",
					dir: "asc"
				},
				emptyMessage: n,
				...a ? { menuActions: a } : {},
				...s > 0 ? { footer: ({ visibleRowCount: e, totalRowCount: t }) => `${e} of ${t} row${t === 1 ? "" : "s"} · ${s} running` } : {},
				getRowId: (e, t) => e._id ?? `${e.startedDateTime ?? t}-${e.request.method}-${e.request.url}${e._pending ? "-pending" : `-${e.time}`}`,
				renderExpandedRow: (e) => /* @__PURE__ */ (0, z.jsx)($_, {
					entry: e,
					bodySource: i
				})
			})
		})
	});
}
function J_({ status: e, entry: t }) {
	return t._pending ? /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex items-center gap-1 text-muted-foreground",
		children: [/* @__PURE__ */ (0, z.jsx)(D, {
			icon: re,
			className: "animate-spin"
		}), "running"]
	}) : t._error ? /* @__PURE__ */ (0, z.jsx)("span", {
		className: "font-semibold text-destructive",
		children: "ERR"
	}) : /* @__PURE__ */ (0, z.jsx)("span", {
		className: cv(e),
		children: String(e)
	});
}
function Y_({ entry: e }) {
	let t = (0, R.useContext)(G_);
	if (t === void 0) throw Error("PendingElapsed must render inside HarPanel's clock");
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "tabular-nums",
		children: et(X_(e, t))
	});
}
function X_(e, t) {
	let n = Date.parse(e.startedDateTime ?? "");
	return Number.isNaN(n) ? e.time : Math.max(0, t - n);
}
function Z_(e, t) {
	return t._pending ? "running" : t._error ? "ERR" : String(e);
}
function Q_(e) {
	return e.length > W_ ? `${e.slice(0, W_)}…` : e;
}
function $_({ entry: e, bodySource: t }) {
	let n = (0, R.useContext)(G_), r = Uc(!!e._pending && n === void 0);
	return /* @__PURE__ */ (0, z.jsx)(G_.Provider, {
		value: n ?? r,
		children: /* @__PURE__ */ (0, z.jsx)(ev, {
			entry: e,
			bodySource: t
		})
	});
}
function ev({ entry: e, bodySource: t }) {
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		e._error && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "mb-density-3",
			children: [/* @__PURE__ */ (0, z.jsx)("div", {
				className: "font-semibold text-foreground mb-1",
				children: "Transport Error"
			}), /* @__PURE__ */ (0, z.jsx)("pre", {
				className: "whitespace-pre-wrap break-all text-destructive",
				children: e._error
			})]
		}),
		e._pending && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "mb-density-3 text-muted-foreground",
			children: ["Waiting for response — in flight for ", /* @__PURE__ */ (0, z.jsx)(Y_, { entry: e })]
		}),
		/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "grid grid-cols-2 gap-density-4",
			children: [/* @__PURE__ */ (0, z.jsxs)("div", { children: [/* @__PURE__ */ (0, z.jsx)(nv, {
				title: "Request Headers",
				...e.request.headers ? { headers: e.request.headers } : {}
			}), (e.request.postData?.text || t?.hasBody(e, "request")) && /* @__PURE__ */ (0, z.jsx)(tv, {
				entry: e,
				part: "request",
				text: e.request.postData?.text,
				mimeType: e.request.postData?.mimeType,
				bodySource: t
			})] }), /* @__PURE__ */ (0, z.jsx)("div", { children: /* @__PURE__ */ (0, z.jsx)(nv, {
				title: "Response Headers",
				...e.response.headers ? { headers: e.response.headers } : {}
			}) })]
		}),
		(e.response.content?.text || t?.hasBody(e, "response")) && /* @__PURE__ */ (0, z.jsx)(tv, {
			entry: e,
			part: "response",
			text: e.response.content?.text,
			mimeType: e.response.content?.mimeType,
			bodySource: t
		})
	] });
}
function tv({ entry: e, part: t, text: n, mimeType: r, bodySource: i }) {
	let a = !n && i?.hasBody(e, t), o = e._id;
	if (a && !o) throw Error("Private HAR body requires a request ID");
	let [s, c] = (0, R.useState)(), [l, u] = (0, R.useState)();
	return (0, R.useEffect)(() => {
		if (!a || !i || !o) return;
		let e = !0;
		return c(void 0), u(void 0), i.preview(o, t).then((t) => {
			e && c(t);
		}, (t) => {
			e && u(t instanceof Error ? t : Error(String(t)));
		}), () => {
			e = !1;
		};
	}, [
		i,
		o,
		t,
		a
	]), /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "mt-density-3",
		children: [
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "mb-1 flex items-center gap-2 font-semibold text-foreground",
				children: [t === "request" ? "Request Body" : "Response Body", a && i && /* @__PURE__ */ (0, z.jsx)("a", {
					className: "text-sm font-normal text-primary underline",
					href: i.downloadHref(e, t),
					download: !0,
					children: "Download full body"
				})]
			}),
			/* @__PURE__ */ (0, z.jsx)("div", {
				className: "bg-background p-density-2 rounded border border-border overflow-auto max-h-64",
				children: l ? /* @__PURE__ */ (0, z.jsx)("span", {
					role: "alert",
					className: "text-destructive",
					children: l.message
				}) : a && s === void 0 ? /* @__PURE__ */ (0, z.jsx)("span", {
					className: "text-muted-foreground",
					children: "Loading preview…"
				}) : /* @__PURE__ */ (0, z.jsx)(rv, {
					text: n || s || "",
					...r ? { mimeType: r } : {}
				})
			}),
			a && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "mt-1 text-xs text-muted-foreground",
				children: "Preview shows at most the first 64 KiB."
			})
		]
	});
}
function nv({ title: e, headers: t }) {
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)("div", {
		className: "font-semibold text-foreground mb-1",
		children: e
	}), /* @__PURE__ */ (0, z.jsx)("div", {
		className: "space-y-0.5",
		children: t?.map((e, t) => /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "whitespace-nowrap",
			children: [
				/* @__PURE__ */ (0, z.jsxs)("span", {
					className: "text-purple-600 dark:text-purple-400",
					children: [e.name, ":"]
				}),
				" ",
				e.value
			]
		}, t))
	})] });
}
function rv({ text: e, mimeType: t }) {
	if (av(t)) {
		let t = iv(e);
		if (t !== null) return /* @__PURE__ */ (0, z.jsx)(Fe, { data: t });
	}
	return /* @__PURE__ */ (0, z.jsx)("pre", {
		className: "whitespace-pre-wrap break-all",
		children: e
	});
}
function iv(e) {
	try {
		return JSON.parse(e);
	} catch {
		return null;
	}
}
function av(e) {
	return !!e && (e.includes("json") || e.includes("javascript"));
}
function ov(e, t) {
	return [
		t.request.method,
		t.request.url,
		t.request.postData?.text,
		t.response.content?.text,
		t._error
	].some((t) => !!t && t.toLowerCase().includes(e));
}
function sv(e) {
	return e < 0 ? "" : e < 1024 ? `${e}B` : e < 1048576 ? `${(e / 1024).toFixed(1)}KB` : `${(e / 1024 / 1024).toFixed(1)}MB`;
}
function cv(e) {
	return e >= 500 ? "text-red-600" : e >= 400 ? "text-amber-600" : e >= 300 ? "text-blue-600" : e >= 200 ? "text-green-600" : "text-muted-foreground";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/profile-aggregate.js
function lv(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) t.has(n.sampleType) || t.set(n.sampleType, {
		sampleType: n.sampleType,
		unit: n.unit
	});
	return [...t.values()];
}
function uv(e, t) {
	let n = e.filter((e) => e.sampleType === t), r = new Set(n.map((e) => e.unit));
	if (r.size > 1) throw Error(`sample type "${t}" has mixed units ${[...r].map((e) => `"${e}"`).join(", ")}`);
	for (let e of n) if (e.frames.length === 0) throw Error(`a "${t}" sample has no frames`);
	return n;
}
function dv(e, t) {
	let n = uv(e, t), r = /* @__PURE__ */ new Map(), i = 0;
	for (let e of n) {
		i += e.value;
		for (let t of e.frames) r.has(t.func) || r.set(t.func, {
			func: t.func,
			file: t.file,
			line: t.line,
			flat: 0,
			cum: 0
		});
		for (let t of new Set(e.frames.map((e) => e.func))) r.get(t).cum += e.value;
		r.get(e.frames[0].func).flat += e.value;
	}
	return {
		total: i,
		unit: n[0]?.unit ?? "",
		functions: [...r.values()].sort((e, t) => t.flat - e.flat || t.cum - e.cum || e.func.localeCompare(t.func))
	};
}
function fv(e, t, n, r) {
	let i = /* @__PURE__ */ new Map();
	for (let r of uv(e, t)) {
		if (!r.frames.some((e) => e.func === n)) continue;
		let e = r.frames.map((e) => `${e.func}@${e.file}:${e.line}`).join("\n"), t = i.get(e);
		t ? t.value += r.value : i.set(e, {
			frames: r.frames,
			value: r.value
		});
	}
	return [...i.values()].sort((e, t) => t.value - e.value).slice(0, r);
}
var pv = 1e6;
function mv(e, t) {
	switch (t) {
		case "bytes": return F(e);
		case "nanoseconds":
		case "ns": return Math.abs(e) < 1e3 ? `${Ee(e)} ns` : Math.abs(e) < pv ? `${Ee(e / 1e3)} µs` : et(e / pv);
		case "microseconds":
		case "us": return Math.abs(e) < 1e3 ? `${Ee(e)} µs` : et(e / 1e3);
		case "milliseconds":
		case "ms": return et(e);
		case "seconds": return et(e, { from: "s" });
		case "count":
		case "samples":
		case "": return Ee(e);
		case "percent": return `${Ee(e)}%`;
		default: return `${Ee(e)} ${t}`;
	}
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/process-tree.js
var hv = (e, t) => Date.parse(e.row.startedAt) - Date.parse(t.row.startedAt) || e.row.pid - t.row.pid;
function gv(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) {
		if (t.has(n.key)) throw Error(`process tree key "${n.key}" appears twice`);
		t.set(n.key, {
			row: n,
			children: [],
			exited: bv(n)
		});
	}
	let n = [];
	for (let e of t.values()) {
		let r = e.row.parentKey ? t.get(e.row.parentKey) : void 0;
		(r ? r.children : n).push(e);
	}
	n.sort((e, t) => Number(!!t.row.isRoot) - Number(!!e.row.isRoot) || hv(e, t));
	let r = xv(n);
	if (r.length !== t.size) {
		let e = [...t.keys()].filter((e) => !r.some((t) => t.row.key === e));
		throw Error(`process tree has a parent cycle among keys ${e.map((e) => `"${e}"`).join(", ")}`);
	}
	for (let e of t.values()) e.children.sort(hv);
	return n;
}
function _v(e) {
	return e.flatMap((e) => {
		let t = _v(e.children);
		return e.exited && t.length === 0 ? [] : [{
			...e,
			children: t
		}];
	});
}
function vv(e) {
	return Date.parse(e.exitedAt ?? e.lastSeenAt) - Date.parse(e.startedAt);
}
function yv(e) {
	let t = new Date(e);
	if (Number.isNaN(t.getTime())) return e;
	let n = (e) => String(e).padStart(2, "0");
	return `${t.getFullYear()}-${n(t.getMonth() + 1)}-${n(t.getDate())} ${n(t.getHours())}:${n(t.getMinutes())}:${n(t.getSeconds())}`;
}
function bv(e) {
	return e.status === "exited" || !!e.exitedAt;
}
function xv(e) {
	let t = [], n = (e) => {
		t.push(e), e.children.forEach(n);
	};
	return e.forEach(n), t;
}
function Sv(e) {
	return e == null ? "—" : `${e.toFixed(1)}%`;
}
function Cv(e) {
	return e.flatMap((e) => e.cpuPercent == null ? [] : [e.cpuPercent]);
}
function wv(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) t.set(n.key, [...t.get(n.key) ?? [], n]);
	return new Map([...t].map(([e, t]) => [e, Cv(t.sort((e, t) => e.tick - t.tick))]));
}
function Tv(e, t) {
	let n = e.filter((e) => e.key === t).sort((e, t) => e.tick - t.tick);
	return {
		cpu: Cv(n),
		rss: n.map((e) => e.rssBytes)
	};
}
function Ev(e, t, n) {
	let r = /* @__PURE__ */ new Set([n]);
	for (let t = !0; t;) {
		t = !1;
		for (let n of e) n.parentKey && r.has(n.parentKey) && !r.has(n.key) && (r.add(n.key), t = !0);
	}
	let i = /* @__PURE__ */ new Map();
	for (let e of t) {
		if (!r.has(e.key)) continue;
		let t = i.get(e.tick) ?? {
			cpu: null,
			rss: 0
		};
		t.rss += e.rssBytes, e.cpuPercent != null && (t.cpu = (t.cpu ?? 0) + e.cpuPercent), i.set(e.tick, t);
	}
	let a = [...i].sort(([e], [t]) => e - t).map(([, e]) => e);
	return {
		cpu: a.flatMap((e) => e.cpu === null ? [] : [e.cpu]),
		rss: a.map((e) => e.rss),
		latest: a.at(-1)
	};
}
function Dv(e, t, n) {
	if (e.length < 2) return;
	let r = Math.max(...e);
	return e.map((i, a) => {
		let o = a / (e.length - 1) * t, s = r === 0 ? n : n - i / r * n;
		return `${o.toFixed(1)},${s.toFixed(1)}`;
	}).join(" ");
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/GoProfileView.js
var Ov = 20, kv = 5;
function Av(e) {
	return e.file ? `${e.file}${e.line ? `:${e.line}` : ""}` : "";
}
function jv({ value: e, total: t }) {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "text-muted-foreground",
		children: t > 0 ? `${(e / t * 100).toFixed(1)}%` : "—"
	});
}
function Mv({ samples: e, sampleType: t, unit: n, func: r, total: i }) {
	let a = fv(e, t, r, kv);
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "space-y-density-2",
		"data-profile-stacks": r,
		children: a.map((e, t) => /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "rounded border border-border bg-muted/30 p-density-2",
			children: [/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "mb-1 text-[11px] text-muted-foreground",
				children: [
					mv(e.value, n),
					" ",
					/* @__PURE__ */ (0, z.jsx)(jv, {
						value: e.value,
						total: i
					})
				]
			}), /* @__PURE__ */ (0, z.jsx)("ol", {
				className: "space-y-0.5 font-mono text-[11px] leading-4",
				children: e.frames.map((e, t) => {
					let n = Av(e).split(/[\\/]/).at(-1);
					return /* @__PURE__ */ (0, z.jsxs)("li", {
						className: M("break-all", e.func === r ? "font-semibold text-foreground" : "text-muted-foreground"),
						children: [e.func, n && /* @__PURE__ */ (0, z.jsx)("span", {
							className: "ml-2 text-[10px] font-normal opacity-80",
							children: n
						})]
					}, t);
				})
			})]
		}, t))
	});
}
function Nv({ samples: e, topN: t = Ov, className: n }) {
	let r = (0, R.useMemo)(() => lv(e), [e]), [i, a] = (0, R.useState)(null), o = r.find((e) => e.sampleType === i)?.sampleType ?? r[r.length - 1]?.sampleType, [s, c] = (0, R.useState)("flat"), [l, u] = (0, R.useState)(!1), [d, f] = (0, R.useState)(null), p = (0, R.useMemo)(() => o ? dv(e, o) : void 0, [e, o]);
	if (!o || !p) return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "text-sm text-muted-foreground",
		children: "The profile has no samples"
	});
	let m = s === "flat" ? p.functions : [...p.functions].sort((e, t) => t.cum - e.cum || t.flat - e.flat), h = l ? m : m.slice(0, t), g = (e, t) => /* @__PURE__ */ (0, z.jsx)("th", {
		scope: "col",
		className: "px-2 py-1 text-right font-medium",
		"aria-sort": s === e ? "descending" : "none",
		children: /* @__PURE__ */ (0, z.jsx)("button", {
			type: "button",
			className: M("hover:text-foreground", s === e && "text-foreground"),
			onClick: () => c(e),
			children: t
		})
	});
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("space-y-density-2", n),
		"data-profile-top": "",
		children: [
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex flex-wrap items-center justify-between gap-density-2 text-xs text-muted-foreground",
				children: [/* @__PURE__ */ (0, z.jsxs)("span", { children: [
					"Total ",
					mv(p.total, p.unit),
					" across ",
					p.functions.length,
					" functions"
				] }), r.length > 1 && /* @__PURE__ */ (0, z.jsx)("div", {
					className: "min-w-[12rem]",
					children: /* @__PURE__ */ (0, z.jsx)(fe, {
						"aria-label": "Sample type",
						value: o,
						onChange: (e) => {
							a(e.target.value), f(null);
						},
						options: r.map((e) => ({
							value: e.sampleType,
							label: `${e.sampleType} (${e.unit})`
						}))
					})
				})]
			}),
			/* @__PURE__ */ (0, z.jsxs)("table", {
				className: "w-full table-fixed border-collapse text-xs",
				children: [/* @__PURE__ */ (0, z.jsx)("thead", {
					className: "text-muted-foreground",
					children: /* @__PURE__ */ (0, z.jsxs)("tr", {
						className: "border-b border-border",
						children: [
							/* @__PURE__ */ (0, z.jsx)("th", {
								scope: "col",
								className: "px-2 py-1 text-left font-medium",
								children: "Function"
							}),
							g("flat", "Flat"),
							/* @__PURE__ */ (0, z.jsx)("th", {
								scope: "col",
								className: "w-16 px-2 py-1 text-right font-medium",
								children: "Flat %"
							}),
							g("cum", "Cum"),
							/* @__PURE__ */ (0, z.jsx)("th", {
								scope: "col",
								className: "w-16 px-2 py-1 text-right font-medium",
								children: "Cum %"
							})
						]
					})
				}), /* @__PURE__ */ (0, z.jsx)("tbody", { children: h.map((t) => {
					let n = d === t.func;
					return /* @__PURE__ */ (0, z.jsxs)(R.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)("tr", {
						className: "border-b border-border/60 hover:bg-muted/40",
						"data-profile-function": t.func,
						children: [
							/* @__PURE__ */ (0, z.jsx)("td", {
								className: "px-2 py-1",
								children: /* @__PURE__ */ (0, z.jsxs)("button", {
									type: "button",
									"aria-expanded": n,
									className: "flex w-full items-start gap-1 text-left",
									onClick: () => f(n ? null : t.func),
									children: [/* @__PURE__ */ (0, z.jsx)(D, {
										icon: n ? je : st,
										className: "mt-0.5 shrink-0 text-[11px]"
									}), /* @__PURE__ */ (0, z.jsxs)("span", {
										className: "min-w-0",
										children: [/* @__PURE__ */ (0, z.jsx)("span", {
											className: "block break-all font-mono text-[11px] font-semibold",
											children: t.func
										}), Av(t) && /* @__PURE__ */ (0, z.jsx)("span", {
											className: "block break-all text-[10px] text-muted-foreground",
											children: Av(t)
										})]
									})]
								})
							}),
							/* @__PURE__ */ (0, z.jsx)("td", {
								className: "px-2 py-1 text-right tabular-nums",
								children: mv(t.flat, p.unit)
							}),
							/* @__PURE__ */ (0, z.jsx)("td", {
								className: "px-2 py-1 text-right tabular-nums",
								children: /* @__PURE__ */ (0, z.jsx)(jv, {
									value: t.flat,
									total: p.total
								})
							}),
							/* @__PURE__ */ (0, z.jsx)("td", {
								className: "px-2 py-1 text-right tabular-nums",
								children: mv(t.cum, p.unit)
							}),
							/* @__PURE__ */ (0, z.jsx)("td", {
								className: "px-2 py-1 text-right tabular-nums",
								children: /* @__PURE__ */ (0, z.jsx)(jv, {
									value: t.cum,
									total: p.total
								})
							})
						]
					}), n && /* @__PURE__ */ (0, z.jsx)("tr", { children: /* @__PURE__ */ (0, z.jsx)("td", {
						colSpan: 5,
						className: "px-2 py-density-2",
						children: /* @__PURE__ */ (0, z.jsx)(Mv, {
							samples: e,
							sampleType: o,
							unit: p.unit,
							func: t.func,
							total: p.total
						})
					}) })] }, t.func);
				}) })]
			}),
			!l && m.length > h.length && /* @__PURE__ */ (0, z.jsxs)("button", {
				type: "button",
				className: "text-xs text-primary hover:underline",
				onClick: () => u(!0),
				children: [
					"Show all ",
					m.length,
					" functions"
				]
			})
		]
	});
}
function Pv(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) t.set(n.checkpointId, [...t.get(n.checkpointId) ?? [], n]);
	return [...t].map(([e, t]) => {
		let [n] = t;
		return {
			checkpointId: e,
			takenAt: n.takenAt,
			reason: n.reason,
			source: n.source,
			profile: n.profile,
			records: t
		};
	}).sort((e, t) => Date.parse(e.takenAt) - Date.parse(t.takenAt));
}
function Fv({ records: e, processKey: t, topN: n, className: r }) {
	let i = (0, R.useMemo)(() => new Set(e.map((e) => e.key)), [e]);
	if (i.size > 1 && t === void 0) throw Error(`GoProfileView got records of ${i.size} processes; pass processKey to choose one`);
	let a = (0, R.useMemo)(() => t === void 0 ? e : e.filter((e) => e.key === t), [e, t]), o = (0, R.useMemo)(() => Pv(a), [a]), [s, c] = (0, R.useState)(null), l = o.find((e) => e.checkpointId === s) ?? o[o.length - 1];
	return l ? /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("space-y-density-2", r),
		"data-go-profile": l.profile,
		children: [o.length > 1 ? /* @__PURE__ */ (0, z.jsx)("div", {
			className: "max-w-md",
			children: /* @__PURE__ */ (0, z.jsx)(fe, {
				"aria-label": "Profile checkpoint",
				value: l.checkpointId,
				onChange: (e) => c(e.target.value),
				options: [...o].reverse().map((e) => ({
					value: e.checkpointId,
					label: [
						yv(e.takenAt),
						e.profile,
						e.reason,
						e.source
					].filter(Boolean).join(" · ")
				}))
			})
		}) : /* @__PURE__ */ (0, z.jsx)("div", {
			className: "text-xs text-muted-foreground",
			children: [
				l.profile,
				yv(l.takenAt),
				l.reason,
				l.source
			].filter(Boolean).join(" · ")
		}), /* @__PURE__ */ (0, z.jsx)(Nv, {
			samples: l.records,
			...n === void 0 ? {} : { topN: n }
		}, l.checkpointId)]
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "text-sm text-muted-foreground",
		children: "No profile collected yet"
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/stack-checkpoints.js
function Iv(e, t) {
	let n = /* @__PURE__ */ new Map();
	for (let r of e) r.key === t && n.set(r.checkpointId, [...n.get(r.checkpointId) ?? [], r]);
	return [...n].map(([e, t]) => {
		let [n] = t;
		return {
			checkpointId: e,
			takenAt: n.takenAt,
			reason: n.reason,
			transport: n.transport,
			failed: t.some((e) => e.error),
			records: t
		};
	}).sort((e, t) => Date.parse(e.takenAt) - Date.parse(t.takenAt));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/Sparkline.js
function Lv({ values: e, label: t, width: n = 64, height: r = 16, fill: i = !1, className: a }) {
	let o = Dv(e, n, r);
	return o ? /* @__PURE__ */ (0, z.jsx)("svg", {
		role: "img",
		"aria-label": t,
		viewBox: `0 0 ${n} ${r}`,
		...i ? { preserveAspectRatio: "none" } : {
			width: n,
			height: r
		},
		className: M(i ? "w-full" : "shrink-0", "overflow-visible text-primary", a),
		style: i ? { height: r } : void 0,
		children: /* @__PURE__ */ (0, z.jsx)("polyline", {
			points: o,
			fill: "none",
			stroke: "currentColor",
			strokeWidth: 1.25,
			strokeLinejoin: "round",
			...i ? { vectorEffect: "non-scaling-stroke" } : {}
		})
	}) : null;
}
function Rv({ label: e, values: t, format: n, className: r }) {
	let i = Math.max(...t, 0), a = t[0];
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("rounded-lg border border-border bg-muted/50 px-2.5 py-density-2", r),
		"data-sparkline": e,
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center justify-between text-[10px] uppercase tracking-wide text-muted-foreground",
			children: [/* @__PURE__ */ (0, z.jsx)("span", { children: e }), /* @__PURE__ */ (0, z.jsx)("span", { children: t.length > 0 ? `max ${n(i)}` : "" })]
		}), t.length < 2 ? /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mt-1 text-[11px] text-muted-foreground",
			children: a === void 0 ? "No samples" : `${n(a)} (1 sample)`
		}) : /* @__PURE__ */ (0, z.jsx)(Lv, {
			fill: !0,
			values: t,
			label: `${e} over time`,
			width: 160,
			height: 36,
			className: "mt-1"
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/ProcessUsageBars.js
var zv = 1024 ** 3, Bv = {
	perBar: 100,
	label: "",
	barLabel: "core",
	format: (e) => Sv(e * 100)
}, Vv = {
	perBar: zv,
	label: "",
	barLabel: "GB",
	format: (e) => F(e * zv)
};
function Hv({ row: e, memoryPercent: t }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex shrink-0 items-center gap-3",
		children: [/* @__PURE__ */ (0, z.jsx)(Ws, {
			variant: "cell",
			orientation: "vertical",
			showLabel: !1,
			icon: er,
			unit: Bv,
			title: `CPU for pid ${e.pid}`,
			usage: e.cpuPercent ?? void 0,
			hoverFooter: `Peak ${Sv(e.peakCpuPercent)} · one bar per core`
		}), /* @__PURE__ */ (0, z.jsx)(Ws, {
			variant: "cell",
			orientation: "vertical",
			showLabel: !1,
			icon: kn,
			unit: Vv,
			title: `RAM for pid ${e.pid}`,
			usage: e.rssBytes,
			hoverFooter: `Peak ${F(e.peakRssBytes)}${t === void 0 ? "" : ` · ${t.toFixed(1)}% of host RAM`} · one bar per GB`
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/ProcessTraceTree.js
var Uv = 2, Wv = () => {};
function Gv({ node: e, selected: t, series: n, showUsageBars: r, memoryPercent: i }) {
	let { row: a, exited: o } = e;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		"data-process-key": a.key,
		...o ? { "data-exited": "true" } : {},
		className: M("flex min-w-0 flex-1 items-center gap-1.5", r && "flex-wrap sm:flex-nowrap", o && "opacity-60"),
		title: a.command,
		children: [
			/* @__PURE__ */ (0, z.jsx)(D, {
				icon: a.isRoot ? Jn : Fn,
				className: a.isRoot ? "text-base text-blue-600" : "text-base text-muted-foreground"
			}),
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: M("truncate", t ? "font-semibold text-primary" : "font-medium text-foreground"),
				children: bh({
					pid: a.pid,
					name: a.name,
					command: a.command
				})
			}),
			/* @__PURE__ */ (0, z.jsxs)("span", {
				className: "shrink-0 text-xs text-muted-foreground",
				children: ["pid ", a.pid]
			}),
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: M("min-w-0 flex-1 truncate font-mono text-xs text-muted-foreground", r && "order-last basis-full sm:order-none sm:basis-auto"),
				title: a.command,
				"data-process-command": "",
				children: a.command
			}),
			n ? /* @__PURE__ */ (0, z.jsx)(Lv, {
				values: n,
				label: `CPU % over ${n.length} samples`
			}) : null,
			/* @__PURE__ */ (0, z.jsxs)("span", {
				className: M("inline-flex shrink-0 items-center gap-1 text-xs", yh(a.status)),
				children: [/* @__PURE__ */ (0, z.jsx)(D, { icon: vh(a.status) }), a.status]
			}),
			r ? /* @__PURE__ */ (0, z.jsx)(Hv, {
				row: a,
				memoryPercent: i
			}) : o ? /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
				/* @__PURE__ */ (0, z.jsx)("span", {
					className: "shrink-0 text-xs tabular-nums text-muted-foreground",
					title: "Lifetime",
					children: et(vv(a))
				}),
				/* @__PURE__ */ (0, z.jsx)("span", {
					className: "shrink-0 text-xs tabular-nums text-muted-foreground",
					title: "Peak CPU",
					children: `peak ${Sv(a.peakCpuPercent)}`
				}),
				/* @__PURE__ */ (0, z.jsx)("span", {
					className: "shrink-0 text-xs tabular-nums text-muted-foreground",
					title: "Peak RSS",
					children: `peak ${F(a.peakRssBytes)}`
				})
			] }) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)("span", {
				className: "shrink-0 text-xs tabular-nums text-muted-foreground",
				title: `Peak ${Sv(a.peakCpuPercent)}`,
				children: Sv(a.cpuPercent)
			}), /* @__PURE__ */ (0, z.jsx)("span", {
				className: "shrink-0 text-xs tabular-nums text-muted-foreground",
				title: `Peak ${F(a.peakRssBytes)}`,
				children: F(a.rssBytes)
			})] })
		]
	});
}
function Kv({ nodes: e, samples: t, onSelect: n, selectedKey: r, emptyLabel: i = "No processes recorded", className: a, expandAll: o, onExpandAllChange: s, hideExited: c = !1, onHideExitedChange: l, loading: u = !1, error: d, showUsageBars: f = !1 }) {
	let p = (0, R.useMemo)(() => gv(e), [e]), m = (0, R.useMemo)(() => c ? _v(p) : p, [p, c]), h = (0, R.useMemo)(() => wv(t ?? []), [t]), g = (0, R.useMemo)(() => {
		let e = /* @__PURE__ */ new Map();
		for (let n of t ?? []) (!e.has(n.key) || e.get(n.key).tick < n.tick) && e.set(n.key, n);
		return e;
	}, [t]), _ = (0, R.useMemo)(() => r ? xv(m).find((e) => e.row.key === r) ?? null : null, [m, r]), v = e.length === 0 ? d ? null : u ? /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "p-density-6 text-center text-sm text-muted-foreground",
		role: "status",
		children: [/* @__PURE__ */ (0, z.jsx)(D, {
			icon: re,
			className: "animate-spin text-3xl text-blue-500"
		}), /* @__PURE__ */ (0, z.jsx)("p", {
			className: "mt-2",
			children: "Waiting for process trace…"
		})]
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "p-density-6 text-center text-sm text-muted-foreground",
		children: i
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "p-density-6 text-center text-sm text-muted-foreground",
		children: "Every process has exited"
	}), y = o !== void 0 && s === void 0;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("flex min-h-0 flex-col", a),
		children: [
			l && /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex items-center justify-between gap-2 border-b border-border bg-background px-3 py-1.5 text-xs text-muted-foreground",
				"data-process-toolbar": "",
				children: [/* @__PURE__ */ (0, z.jsxs)("span", { children: [
					e.length,
					" ",
					e.length === 1 ? "process" : "processes"
				] }), /* @__PURE__ */ (0, z.jsxs)("label", {
					className: "inline-flex cursor-pointer items-center gap-1.5",
					children: [/* @__PURE__ */ (0, z.jsx)("input", {
						type: "checkbox",
						checked: c,
						onChange: (e) => l(e.target.checked)
					}), "Hide exited"]
				})]
			}),
			d && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "whitespace-pre-wrap px-3 py-2 text-xs text-red-700 dark:text-red-400",
				role: "alert",
				children: d
			}),
			/* @__PURE__ */ (0, z.jsx)(Ge, {
				roots: m,
				className: "min-h-0 flex-1",
				ariaLabel: "Process tree",
				empty: v,
				showControls: !y,
				...o === void 0 ? {} : {
					expandAll: o,
					onExpandAllChange: s ?? Wv
				},
				...o === void 0 && s ? { onExpandAllChange: s } : {},
				getChildren: (e) => e.children,
				getKey: (e) => e.row.key,
				getSearchText: (e) => `${e.row.name} ${e.row.command} ${e.row.pid}`,
				selected: _,
				revealSelected: !0,
				defaultOpen: (e, t) => t < Uv,
				onSelect: (e) => n(e.row.key),
				renderRow: ({ node: e, selected: t }) => /* @__PURE__ */ (0, z.jsx)(Gv, {
					node: e,
					selected: t,
					series: h.get(e.row.key),
					showUsageBars: f,
					memoryPercent: g.get(e.row.key)?.memoryPercent
				}),
				rowClass: (e, t) => t ? "bg-primary/10 border-l-2 border-primary" : "hover:bg-accent"
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/sql-trace.js
function qv(e) {
	return e >= 100 ? et(e) : `${Number(e.toFixed(1))} ms`;
}
function Jv(e) {
	let t = e.filter((e) => e.rows >= 0);
	return t.length === 0 ? -1 : t.reduce((e, t) => e + t.rows, 0);
}
function Yv(e, t) {
	let [n] = t;
	return {
		id: e,
		startedAt: n.startedAt,
		op: n.op,
		tables: n.tables,
		sql: n.sql,
		durationMs: t.reduce((e, t) => e + t.durationMs, 0),
		rows: Jv(t),
		error: t.find((e) => e.error)?.error ?? "",
		failed: t.filter((e) => e.error).length,
		count: t.length,
		occurrences: t
	};
}
function Xv(e, t) {
	let n = /* @__PURE__ */ new Map();
	return e.forEach((e, r) => {
		let i = t.group && e.repeatKey ? `repeat:${e.repeatKey}` : `row:${r}`;
		n.set(i, [...n.get(i) ?? [], e]);
	}), [...n].map(([e, t]) => Yv(e, t));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/SqlTraceTable.js
var Zv = [
	{
		key: "startedAt",
		label: "Time",
		kind: "timestamp",
		shrink: !0
	},
	{
		key: "op",
		label: "Op",
		shrink: !0,
		filterable: !0,
		render: (e) => /* @__PURE__ */ (0, z.jsx)(P, {
			variant: "soft",
			tone: "neutral",
			size: "xs",
			className: "font-mono",
			children: String(e)
		})
	},
	{
		key: "tables",
		label: "Tables",
		kind: "tags",
		shrink: !0
	},
	{
		key: "sql",
		label: "SQL",
		grow: !0,
		render: (e, t) => /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "flex min-w-0 items-center gap-density-2",
			children: [/* @__PURE__ */ (0, z.jsx)(Ie, {
				inline: !0,
				language: "sql",
				source: t.sql
			}), t.count > 1 ? /* @__PURE__ */ (0, z.jsx)("span", {
				title: `${t.count} executions`,
				children: /* @__PURE__ */ (0, z.jsx)(P, {
					variant: "soft",
					tone: "info",
					size: "xs",
					children: `×${t.count}`
				})
			}) : null]
		})
	},
	{
		key: "durationMs",
		label: "Duration",
		align: "right",
		shrink: !0,
		render: (e, t) => /* @__PURE__ */ (0, z.jsx)("span", {
			className: "tabular-nums",
			title: t.count > 1 ? `${t.count} executions in total` : void 0,
			children: qv(Number(e))
		}),
		sortValue: (e) => Number(e)
	},
	{
		key: "rows",
		label: "Rows",
		align: "right",
		shrink: !0,
		render: (e) => Number(e) < 0 ? /* @__PURE__ */ (0, z.jsx)("span", {
			className: "text-muted-foreground",
			children: "—"
		}) : /* @__PURE__ */ (0, z.jsx)("span", {
			className: "tabular-nums",
			children: String(e)
		}),
		sortValue: (e) => Number(e)
	},
	{
		key: "error",
		label: "Error",
		grow: !0,
		render: (e, t) => e ? /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "truncate text-destructive",
			title: String(e),
			children: [String(e), t.count > 1 ? ` (${t.failed} of ${t.count} failed)` : ""]
		}) : null
	}
];
function Qv({ row: e }) {
	let [t] = e.occurrences;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-density-3",
		children: [
			/* @__PURE__ */ (0, z.jsx)(Ie, {
				language: "sql",
				source: e.sql,
				copyable: !0
			}),
			e.error ? /* @__PURE__ */ (0, z.jsxs)("div", { children: [/* @__PURE__ */ (0, z.jsx)("div", {
				className: "mb-1 font-semibold text-foreground",
				children: "Error"
			}), /* @__PURE__ */ (0, z.jsx)("pre", {
				className: "whitespace-pre-wrap break-all text-destructive",
				children: e.error
			})] }) : null,
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "text-xs text-muted-foreground",
				children: [
					t.connection,
					" · ",
					t.driver,
					t.truncated?.length ? ` · truncated: ${t.truncated.join(", ")}` : ""
				]
			}),
			e.count > 1 ? /* @__PURE__ */ (0, z.jsx)("ul", {
				className: "space-y-1 text-xs",
				"aria-label": "Executions",
				children: e.occurrences.map((e, t) => /* @__PURE__ */ (0, z.jsxs)("li", {
					className: M("flex items-baseline gap-density-3", e.error && "text-destructive"),
					children: [
						/* @__PURE__ */ (0, z.jsx)("span", {
							className: "tabular-nums text-muted-foreground",
							children: e.startedAt
						}),
						/* @__PURE__ */ (0, z.jsx)("span", {
							className: "tabular-nums",
							children: qv(e.durationMs)
						}),
						/* @__PURE__ */ (0, z.jsx)("span", {
							className: "tabular-nums",
							children: e.rows < 0 ? "— rows" : `${e.rows} rows`
						}),
						e.args ? /* @__PURE__ */ (0, z.jsx)("code", {
							className: "font-mono",
							children: JSON.stringify(e.args)
						}) : null,
						e.error ? /* @__PURE__ */ (0, z.jsx)("span", { children: e.error }) : null
					]
				}, t))
			}) : t.args ? /* @__PURE__ */ (0, z.jsxs)("div", { children: [/* @__PURE__ */ (0, z.jsx)("div", {
				className: "mb-1 font-semibold text-foreground",
				children: "Arguments"
			}), /* @__PURE__ */ (0, z.jsx)(Fe, { data: t.args })] }) : null
		]
	});
}
function $v({ rows: e, groupRepeated: t = !0, emptyLabel: n = "No SQL statements recorded", className: r }) {
	let [i, a] = (0, R.useState)(t), o = (0, R.useMemo)(() => Xv(e, { group: i }), [e, i]);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("flex h-full min-h-0 flex-col gap-density-2", r),
		children: [/* @__PURE__ */ (0, z.jsx)(Le, {
			checked: i,
			onChange: a,
			label: "Group repeated statements",
			className: "self-start px-density-2"
		}), /* @__PURE__ */ (0, z.jsx)(y, {
			data: o,
			columns: Zv,
			autoFilter: !0,
			emptyMessage: n,
			globalFilterPlaceholder: "Filter SQL, table, or error…",
			getRowId: (e) => e.id,
			renderExpandedRow: (e) => /* @__PURE__ */ (0, z.jsx)(Qv, { row: e })
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/cast.js
var ey = -1, ty = /* @__PURE__ */ new Set(["i", "m"]);
function ny(e, t) {
	try {
		return JSON.parse(e);
	} catch (e) {
		throw Error(`cast ${t} is not valid JSON: ${e.message}`);
	}
}
function ry(e) {
	let t = ny(e, "header");
	if (typeof t != "object" || !t || Array.isArray(t)) throw Error("cast header is not a JSON object");
	if (t.version !== 2) throw Error(`cast header: only asciinema version 2 is supported, got ${String(t.version)}`);
	if (typeof t.width != "number" || typeof t.height != "number") throw Error("cast header has no numeric width and height");
	return {
		...t,
		width: t.width,
		height: t.height
	};
}
function iy(e, t) {
	let n = typeof e == "string" ? /^(\d+)x(\d+)$/.exec(e) : null;
	if (!n) throw Error(`cast line ${t}: resize data must be "<width>x<height>", got ${JSON.stringify(e)}`);
	return {
		width: Number(n[1]),
		height: Number(n[2])
	};
}
function ay(e) {
	let [t, ...n] = e.split("\n").filter((e) => e.trim() !== "");
	if (t === void 0) throw Error("cast text is empty");
	let r = ry(t), i = {
		width: r.width,
		height: r.height
	}, a = [], o = 0;
	n.forEach((e, t) => {
		let n = t + 2, r;
		try {
			r = JSON.parse(e);
		} catch (e) {
			throw Error(`cast line ${n} is not valid JSON: ${e.message}`);
		}
		if (!Array.isArray(r) || r.length < 3 || typeof r[0] != "number" || typeof r[1] != "string") throw Error(`cast line ${n} is not a [seconds, type, data] event`);
		let [s, c, l] = r;
		if (o = Math.max(o, s), !ty.has(c)) {
			if (c === "o") a.push({
				offset: s,
				kind: "o",
				data: String(l),
				...i
			});
			else if (c === "r") i = iy(l, n), a.push({
				offset: s,
				kind: "r",
				data: "",
				...i
			});
			else throw Error(`cast line ${n}: unknown event type "${c}"`);
		}
	});
	let s = r._gavel;
	if (!s) return a;
	let c = r.duration ?? o, l = s.snapshots ?? [];
	for (let [e, t] of l) a.push({
		offset: e / 1e3,
		kind: "snapshot",
		data: t,
		...i
	});
	return l.length === 0 && s.final !== void 0 && a.push({
		offset: c,
		kind: "snapshot",
		data: s.final,
		...i
	}), a.push({
		offset: c,
		kind: "exit",
		data: "",
		...i,
		...s.exit_code !== void 0 && s.exit_code !== ey ? { exitCode: s.exit_code } : {},
		...s.truncated ? { truncated: !0 } : {},
		...r.command ? { command: r.command } : {}
	}), a;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/terminal-screen.js
var oy = {
	ch: " ",
	sgr: ""
}, sy = 8, cy = 4096, ly = (e, t, n) => Math.min(Math.max(e, t), n);
function uy(e, t) {
	if (!(e > 0) || !(t > 0)) throw Error(`terminal screen needs a positive size, got ${e}x${t}`);
	return {
		width: e,
		height: t,
		rows: Array.from({ length: t }, () => []),
		row: 0,
		col: 0,
		style: {
			bold: !1,
			dim: !1,
			italic: !1,
			underline: !1,
			fg: null
		},
		sgr: "",
		saved: null,
		pending: ""
	};
}
function dy(e, t, n) {
	if (!(t > 0) || !(n > 0)) throw Error(`terminal screen needs a positive size, got ${t}x${n}`);
	if (n < e.rows.length) {
		let t = Math.max(0, e.row - n + 1);
		e.rows.splice(0, t), e.row -= t, e.rows.length = n;
	}
	for (; e.rows.length < n;) e.rows.push([]);
	for (let n of e.rows) n.length > t && (n.length = t);
	e.width = t, e.height = n, e.row = ly(e.row, 0, n - 1), e.col = ly(e.col, 0, t - 1);
}
function fy(e) {
	e.row < e.height - 1 ? e.row++ : (e.rows.shift(), e.rows.push([]));
}
function py(e, t) {
	e.col >= e.width && (e.col = 0, fy(e));
	let n = e.rows[e.row];
	for (; n.length < e.col;) n.push(oy);
	n[e.col] = {
		ch: t,
		sgr: e.sgr
	}, e.col++;
}
function my(e, t) {
	let n = e.rows[e.row];
	if (t === 0) {
		n.length = Math.min(n.length, e.col);
		return;
	}
	if (t === 2) {
		n.length = 0;
		return;
	}
	let r = Math.min(e.col + 1, e.width);
	for (; n.length < r;) n.push(oy);
	for (let e = 0; e < r; e++) n[e] = oy;
}
function hy(e, t) {
	if (t === 0) {
		my(e, 0);
		for (let t = e.row + 1; t < e.height; t++) e.rows[t] = [];
	} else if (t === 1) {
		for (let t = 0; t < e.row; t++) e.rows[t] = [];
		my(e, 1);
	} else for (let t = 0; t < e.height; t++) e.rows[t] = [];
}
function gy(e, t) {
	let n = e.style, r = t.length === 0 ? [""] : t;
	for (let e = 0; e < r.length; e++) {
		let t = r[e];
		if (t.includes(":")) continue;
		let i = t === "" ? 0 : Number.parseInt(t, 10);
		if (i === 0) n.bold = n.dim = n.italic = n.underline = !1, n.fg = null;
		else if (i === 1) n.bold = !0;
		else if (i === 2) n.dim = !0;
		else if (i === 3) n.italic = !0;
		else if (i === 4) n.underline = !0;
		else if (i === 22) n.bold = n.dim = !1;
		else if (i === 23) n.italic = !1;
		else if (i === 24) n.underline = !1;
		else if (i >= 30 && i <= 37 || i >= 90 && i <= 97) n.fg = i;
		else if (i === 39) n.fg = null;
		else if (i === 38 || i === 48 || i === 58) {
			let t = r[e + 1];
			e += t === "5" ? 2 : t === "2" ? 4 : 0;
		}
	}
	e.sgr = [
		n.bold ? "1" : "",
		n.dim ? "2" : "",
		n.italic ? "3" : "",
		n.underline ? "4" : "",
		n.fg === null ? "" : String(n.fg)
	].filter(Boolean).join(";");
}
function _y(e, t, n) {
	if (/^[?>=<!]/.test(t)) return;
	let r = t === "" ? [] : t.split(";"), i = (e, t) => {
		let n = Number.parseInt(r[e] ?? "", 10);
		return Number.isNaN(n) || n === 0 ? t : n;
	}, a = Number.parseInt(r[0] ?? "0", 10) || 0, o = e.rows[e.row];
	switch (n) {
		case "m":
			gy(e, r);
			break;
		case "A":
			e.row = Math.max(0, e.row - i(0, 1));
			break;
		case "B":
			e.row = Math.min(e.height - 1, e.row + i(0, 1));
			break;
		case "C":
			e.col = Math.min(e.width - 1, e.col + i(0, 1));
			break;
		case "D":
			e.col = Math.max(0, e.col - i(0, 1));
			break;
		case "E":
			e.row = Math.min(e.height - 1, e.row + i(0, 1)), e.col = 0;
			break;
		case "F":
			e.row = Math.max(0, e.row - i(0, 1)), e.col = 0;
			break;
		case "G":
			e.col = ly(i(0, 1) - 1, 0, e.width - 1);
			break;
		case "d":
			e.row = ly(i(0, 1) - 1, 0, e.height - 1);
			break;
		case "H":
		case "f":
			e.row = ly(i(0, 1) - 1, 0, e.height - 1), e.col = ly(i(1, 1) - 1, 0, e.width - 1);
			break;
		case "J":
			hy(e, a);
			break;
		case "K":
			my(e, a);
			break;
		case "P":
			o.splice(e.col, i(0, 1));
			break;
		case "X":
			for (let t = 0; t < i(0, 1) && e.col + t < o.length; t++) o[e.col + t] = oy;
			break;
		case "@":
			o.length > e.col && o.splice(e.col, 0, ...Array.from({ length: i(0, 1) }, () => oy)), o.length = Math.min(o.length, e.width);
			break;
		case "L":
			e.rows.splice(e.row, 0, ...Array.from({ length: i(0, 1) }, () => [])), e.rows.length = e.height;
			break;
		case "M":
			for (e.rows.splice(e.row, i(0, 1)); e.rows.length < e.height;) e.rows.push([]);
			break;
		case "s":
			e.saved = {
				row: e.row,
				col: e.col
			};
			break;
		case "u": e.saved && ({row: e.row, col: e.col} = e.saved);
	}
}
function vy(e, t, n) {
	let r = t[n + 1];
	if (r === void 0) return -1;
	if (r === "[") {
		let r = n + 2;
		for (; r < t.length && /[\x20-\x3f]/.test(t[r]);) r++;
		return r >= t.length ? -1 : (_y(e, t.slice(n + 2, r).replace(/[\x20-\x2f]/g, ""), t[r]), r + 1);
	}
	if (r === "]") {
		for (let e = n + 2; e < t.length; e++) {
			if (t[e] === "\x07") return e + 1;
			if (t[e] === "\x1B" && t[e + 1] === "\\") return e + 2;
		}
		return -1;
	}
	return "()*+".includes(r) ? n + 3 > t.length ? -1 : n + 3 : (r === "7" ? e.saved = {
		row: e.row,
		col: e.col
	} : r === "8" && e.saved ? {row: e.row, col: e.col} = e.saved : r === "M" && (e.row = Math.max(0, e.row - 1)), n + 2);
}
function yy(e, t) {
	let n = e.pending + t;
	e.pending = "";
	let r = 0;
	for (; r < n.length;) {
		let t = n[r];
		if (t === "\x1B") {
			let t = vy(e, n, r);
			if (t === -1) {
				if (n.length - r <= cy) {
					e.pending = n.slice(r);
					return;
				}
				r++;
				continue;
			}
			r = t;
		} else if (r++, t === "\r") e.col = 0;
		else if (t === "\n") fy(e);
		else if (t === "\b") e.col = Math.max(0, e.col - 1);
		else if (t === "	") e.col = Math.min(e.width - 1, (Math.floor(e.col / sy) + 1) * sy);
		else if (t < " " || t === "") continue;
		else {
			let t = n.codePointAt(r - 1), i = String.fromCodePoint(t);
			r += i.length - 1, py(e, i);
		}
	}
}
function by(e) {
	let t = e.length;
	for (; t > 0 && e[t - 1].ch === " ";) t--;
	return e.slice(0, t);
}
function xy(e, t) {
	return t === "" ? "\x1B[0m" : e === "" ? `\u001b[${t}m` : `\u001b[0;${t}m`;
}
function Sy(e) {
	let t = "";
	return e.rows.map((e) => {
		let n = "";
		for (let r of by(e)) r.sgr !== t && (n += xy(t, r.sgr), t = r.sgr), n += r.ch;
		return n;
	}).join("\n");
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/terminal-timeline.js
var Cy = [
	"o",
	"r",
	"snapshot",
	"exit"
], wy = {
	width: 80,
	height: 24
};
function Ty(e) {
	e.forEach((e, t) => {
		if (!Cy.includes(e.kind)) throw Error(`terminal event ${t} has unknown kind "${e.kind}"`);
	});
	let t = e.map((e, t) => ({
		event: e,
		index: t
	})).sort((e, t) => e.event.offset - t.event.offset || e.index - t.index).map(({ event: e }) => e), n = t[0];
	if (n && !(n.width > 0 && n.height > 0)) throw Error(`terminal events carry no terminal size (first row is ${n.width}x${n.height})`);
	return {
		steps: t.filter((e) => e.kind === "o" || e.kind === "r"),
		settled: t.findLast((e) => e.kind === "snapshot")?.data,
		exit: t.findLast((e) => e.kind === "exit"),
		duration: t.reduce((e, t) => Math.max(e, t.offset), 0),
		width: n?.width ?? wy.width,
		height: n?.height ?? wy.height
	};
}
function Ey(e, t) {
	let n = 0, r = e.length;
	for (; n < r;) {
		let i = n + r >>> 1;
		e[i].offset <= t ? n = i + 1 : r = i;
	}
	return n;
}
function Dy(e, t, n) {
	let r = e !== void 0 && e.applied <= n, i = r ? e.screen : uy(t.width, t.height);
	for (let a = r ? e.applied : 0; a < n; a++) {
		let e = t.steps[a];
		e.kind === "r" ? dy(i, e.width, e.height) : yy(i, e.data);
	}
	return r && e.applied === n ? e : {
		screen: i,
		applied: n
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/TerminalCastPlayer.js
var Oy = 50, ky = [
	"1",
	"2",
	"4"
].map((e) => ({
	id: e,
	label: `${e}x`
})), Ay = [{
	id: "replay",
	label: "Replay"
}, {
	id: "settled",
	label: "Settled screen"
}];
function jy(e, t) {
	if (e === void 0 == (t === void 0)) throw Error("TerminalCastPlayer takes either events or castText, not both or neither");
	return e ?? ay(t);
}
function My(e) {
	return `${e.toFixed(1)}s`;
}
function Ny({ exit: e }) {
	return e.exitCode === void 0 ? /* @__PURE__ */ (0, z.jsx)(P, {
		variant: "outline",
		tone: "neutral",
		size: "sm",
		children: "exited"
	}) : /* @__PURE__ */ (0, z.jsx)(P, {
		variant: "soft",
		tone: e.exitCode === 0 ? "success" : "danger",
		size: "sm",
		className: "font-mono",
		children: `exit ${e.exitCode}`
	});
}
function Py(e, t) {
	let n = (0, R.useRef)(void 0), r = Ey(e.steps, t);
	return (0, R.useMemo)(() => {
		let t = Dy(n.current?.timeline === e ? n.current.replay : void 0, e, r);
		return n.current = {
			timeline: e,
			replay: t
		}, {
			ansi: Sy(t.screen),
			cols: t.screen.width,
			rows: t.screen.height
		};
	}, [e, r]);
}
function Fy({ events: e, castText: t, autoPlay: n = !1, emptyLabel: r = "No terminal output recorded", className: i }) {
	let a = (0, R.useMemo)(() => Ty(jy(e, t)), [e, t]), [o, s] = (0, R.useState)(0), [c, l] = (0, R.useState)(n), [u, d] = (0, R.useState)("1"), [f, p] = (0, R.useState)("replay"), m = Py(a, o);
	if ((0, R.useEffect)(() => {
		if (!c) return;
		let e = Date.now(), t = setInterval(() => {
			let t = Date.now(), n = (t - e) / 1e3;
			e = t, s((e) => Math.min(a.duration, e + n * Number(u)));
		}, Oy);
		return () => clearInterval(t);
	}, [
		c,
		u,
		a.duration
	]), (0, R.useEffect)(() => {
		c && o >= a.duration && l(!1);
	}, [
		c,
		o,
		a.duration
	]), a.steps.length === 0 && a.settled === void 0) return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "p-density-6 text-center text-muted-foreground text-sm",
		children: r
	});
	let h = a.settled !== void 0, g = f === "settled" && h;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("flex min-h-0 flex-col gap-density-2", i),
		children: [
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex flex-wrap items-center gap-density-2 text-xs text-muted-foreground",
				children: [
					a.exit?.command ? /* @__PURE__ */ (0, z.jsx)("code", {
						className: "font-mono text-foreground",
						children: a.exit.command
					}) : null,
					a.exit ? /* @__PURE__ */ (0, z.jsx)(Ny, { exit: a.exit }) : null,
					a.exit?.truncated ? /* @__PURE__ */ (0, z.jsx)("span", {
						title: "Size caps or a full buffer stopped some output events being recorded",
						children: /* @__PURE__ */ (0, z.jsx)(P, {
							variant: "soft",
							tone: "warning",
							size: "sm",
							children: "output truncated"
						})
					}) : null,
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "tabular-nums",
						children: `${a.width}x${a.height}`
					}),
					/* @__PURE__ */ (0, z.jsx)("span", { className: "flex-1" }),
					h && a.steps.length > 0 ? /* @__PURE__ */ (0, z.jsx)(ut, {
						size: "sm",
						"aria-label": "Screen view",
						value: f,
						options: Ay,
						onChange: p
					}) : null
				]
			}),
			/* @__PURE__ */ (0, z.jsx)("div", {
				role: "region",
				"aria-label": "Terminal screen",
				"data-cols": g ? void 0 : m.cols,
				className: "overflow-auto rounded border bg-black p-density-2",
				children: /* @__PURE__ */ (0, z.jsx)(Tr, {
					text: g ? a.settled : m.ansi,
					className: "font-mono text-xs leading-5 whitespace-pre text-gray-100"
				})
			}),
			a.steps.length > 0 && !g ? /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex items-center gap-density-2",
				children: [
					/* @__PURE__ */ (0, z.jsx)(N, {
						variant: "ghost",
						size: "icon",
						"aria-label": c ? "Pause" : "Play",
						onClick: c ? () => l(!1) : () => {
							o >= a.duration && s(0), l(!0);
						},
						children: /* @__PURE__ */ (0, z.jsx)(D, { icon: c ? zn : Xt })
					}),
					/* @__PURE__ */ (0, z.jsx)("input", {
						type: "range",
						"aria-label": "Seek",
						className: "min-w-0 flex-1 accent-primary",
						min: 0,
						max: a.duration,
						step: "any",
						value: o,
						onChange: (e) => s(Number(e.target.value))
					}),
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "shrink-0 text-xs tabular-nums text-muted-foreground",
						children: `${My(o)} / ${My(a.duration)}`
					}),
					/* @__PURE__ */ (0, z.jsx)(ut, {
						size: "sm",
						"aria-label": "Playback speed",
						value: u,
						options: ky,
						onChange: d
					}),
					/* @__PURE__ */ (0, z.jsx)(N, {
						variant: "ghost",
						size: "icon",
						"aria-label": "Jump to end",
						onClick: () => {
							l(!1), s(a.duration);
						},
						children: /* @__PURE__ */ (0, z.jsx)(D, { icon: Bn })
					})
				]
			}) : null
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/har-adapter.js
var Iy = "request.postData.text", Ly = "response.content.text";
function Ry(e) {
	if (e != null) return typeof e == "string" ? e : JSON.stringify(e, null, 2);
}
function zy(e, t) {
	return t || (e != null && typeof e != "string" ? "application/json" : void 0);
}
function By(e) {
	return e ? { headers: e } : {};
}
function Vy(e, t, n) {
	if (typeof e != "object" || !e) throw Error(`HTTP exchange ${n.method ?? "?"} ${n.url ?? "?"} has no ${t} object`);
	return e;
}
function Hy(e, t) {
	let n = Ry(e.postData?.text);
	return {
		method: e.method,
		url: e.url,
		...e.httpVersion ? { httpVersion: e.httpVersion } : {},
		...By(e.headers),
		...e.queryString ? { queryString: e.queryString } : {},
		...n === void 0 ? {} : { postData: {
			mimeType: zy(e.postData?.text, e.postData?.mimeType) ?? "",
			text: n
		} },
		...e.headersSize === void 0 ? {} : { headersSize: e.headersSize },
		...t === void 0 ? {} : { bodySize: t }
	};
}
function Uy(e, t, n, r, i) {
	return {
		status: e.status,
		...e.statusText ? { statusText: e.statusText } : {},
		...e.httpVersion ? { httpVersion: e.httpVersion } : {},
		...By(e.headers),
		content: {
			size: e.content?.size ?? r,
			...n ? { mimeType: n } : {},
			...t === void 0 ? {} : { text: t },
			...i ? { truncated: i } : {}
		},
		...e.redirectURL ? { redirectURL: e.redirectURL } : {},
		...e.headersSize === void 0 ? {} : { headersSize: e.headersSize },
		bodySize: r
	};
}
function Wy(e) {
	return `Tunnelled CONNECT relayed without decrypting it: ${F(e.bytesIn ?? 0)} in from the server, ${F(e.bytesOut ?? 0)} out from the client.`;
}
function Gy(e, t = {}) {
	let n = Vy(e.request, "request", e), r = Vy(e.response, "response", e), i = new Set(e.truncated ?? []), a = e.tunnelled === !0, o = a ? Wy(e) : Ry(r.content?.text), s = a ? "text/plain" : zy(r.content?.text, r.content?.mimeType), c = a ? e.bytesIn ?? 0 : r.bodySize ?? r.content?.size ?? 0;
	return {
		startedDateTime: e.startedAt,
		time: e.durationMs,
		request: Hy(n, a ? e.bytesOut ?? 0 : n.bodySize),
		response: Uy(r, o, s, c, i.has(Ly)),
		...e.timings ? { timings: e.timings } : {},
		...t.id ? { _id: t.id } : {},
		...e.error ? { _error: e.error } : {},
		...e.serverIPAddress ? { serverIPAddress: e.serverIPAddress } : {},
		...a ? {
			_tunnelled: !0,
			_bytesIn: e.bytesIn ?? 0,
			_bytesOut: e.bytesOut ?? 0
		} : {},
		...e.comment ? { _comment: e.comment } : {},
		...e.encoding ? { _encoding: e.encoding } : {},
		...i.has(Iy) ? { _requestBodyTruncated: !0 } : {}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/TraceHarView.js
function Ky({ rows: e, emptyLabel: t = "No HTTP exchanges recorded", ...n }) {
	let r = (0, R.useMemo)(() => e.map((e, t) => Gy(e, { id: `${e.startedAt}#${t}` })), [e]);
	return /* @__PURE__ */ (0, z.jsx)(q_, {
		entries: r,
		emptyLabel: t,
		...n
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/ProcessRecordViews.js
function qy(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) t.set(n.key, [...t.get(n.key) ?? [], n]);
	return [...t];
}
function Jy({ processes: e, render: t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "min-h-0 flex-1 space-y-density-3 overflow-auto p-density-2",
		children: e.map(([n, r]) => /* @__PURE__ */ (0, z.jsxs)("div", {
			"data-trace-process": n,
			children: [e.length > 1 && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "mb-1 font-mono text-xs text-muted-foreground",
				children: n
			}), t(n, r)]
		}, n))
	});
}
function Yy({ rows: e }) {
	let t = (0, R.useMemo)(() => qy(e), [e]);
	return /* @__PURE__ */ (0, z.jsx)(Jy, {
		processes: t,
		render: (e, t) => /* @__PURE__ */ (0, z.jsx)(Fv, {
			records: t,
			processKey: e
		})
	});
}
function Xy({ rows: e }) {
	let t = (0, R.useMemo)(() => qy(e).map(([t]) => [t, Iv(e, t).reverse()]), [e]);
	return /* @__PURE__ */ (0, z.jsx)(Jy, {
		processes: t,
		render: (e, t) => /* @__PURE__ */ (0, z.jsx)("div", {
			className: "space-y-density-2",
			children: t.map((e) => /* @__PURE__ */ (0, z.jsx)("section", {
				className: "rounded border border-border px-density-2",
				"data-stack-checkpoint": e.checkpointId,
				children: /* @__PURE__ */ (0, z.jsx)(Ou, {
					records: e.records,
					headerActions: /* @__PURE__ */ (0, z.jsx)("span", {
						className: "font-mono text-[11px] text-muted-foreground",
						children: e.transport
					})
				})
			}, e.checkpointId))
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/TraceView.js
function Zy(e, t, n) {
	t.forEach((t, r) => {
		if (t[n] === void 0 || t[n] === null) throw Error(`trace kind "${e}" row ${r} has no "${n}"`);
	});
}
function Qy({ kind: e, rows: t }) {
	let n = (0, R.useMemo)(() => v(t, { literalKeys: !0 }), [t]);
	return /* @__PURE__ */ (0, z.jsx)(y, {
		data: t,
		columns: n,
		autoFilter: !0,
		emptyMessage: `No ${e} records`
	});
}
function $y({ rows: e, samples: t }) {
	let [n, r] = (0, R.useState)(null);
	return /* @__PURE__ */ (0, z.jsx)(Kv, {
		nodes: e,
		selectedKey: n,
		onSelect: r,
		...t ? { samples: t } : {}
	});
}
function eb({ kind: e, rows: t, samples: n, className: r }) {
	let i = (() => {
		switch (e) {
			case "http":
			case "http_proxy": return Zy(e, t, "request"), Zy(e, t, "response"), /* @__PURE__ */ (0, z.jsx)(Ky, { rows: t });
			case "pg_proxy":
			case "sql_statements": return Zy(e, t, "sql"), /* @__PURE__ */ (0, z.jsx)($v, { rows: t });
			case "terminal": return Zy(e, t, "kind"), Zy(e, t, "offset"), /* @__PURE__ */ (0, z.jsx)(Fy, { events: t });
			case "process_tree": return Zy(e, t, "key"), n && Zy("process_samples", n, "key"), /* @__PURE__ */ (0, z.jsx)($y, {
				rows: t,
				samples: n
			});
			case "goprof": return Zy(e, t, "key"), Zy(e, t, "checkpointId"), /* @__PURE__ */ (0, z.jsx)(Yy, { rows: t });
			case "stacks": return Zy(e, t, "key"), Zy(e, t, "checkpointId"), /* @__PURE__ */ (0, z.jsx)(Xy, { rows: t });
			default: return /* @__PURE__ */ (0, z.jsx)(Qy, {
				kind: e,
				rows: t
			});
		}
	})();
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: M("flex h-full min-h-0 flex-col", r),
		children: i
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/process-facets.js
var tb = {
	openFiles: {
		label: "Open files",
		countKey: "openFiles",
		listKey: "openFileList",
		empty: "No open files"
	},
	sockets: {
		label: "Sockets",
		countKey: "sockets",
		listKey: "socketList",
		empty: "No open sockets"
	},
	ports: {
		label: "Ports",
		countKey: "ports",
		listKey: "portList",
		empty: "Not listening on any port"
	},
	connections: {
		label: "Connections",
		countKey: "connections",
		listKey: "connectionList",
		empty: "No network connections"
	}
}, nb = [
	"openFiles",
	"sockets",
	"ports",
	"connections"
], rb = (e, t) => e.filter((e) => e.key === t).sort((e, t) => e.tick - t.tick);
function ib(e) {
	return nb.filter((t) => e.some((e) => e[tb[t].countKey] !== void 0));
}
function ab(e, t, n) {
	let { countKey: r } = tb[n];
	return rb(e, t).flatMap((e) => e[r] === void 0 ? [] : [e[r]]);
}
function ob(e, t, n) {
	let { countKey: r, listKey: i } = tb[n], a;
	for (let n of rb(e, t)) {
		let e = n[i];
		e ? a = {
			rows: e,
			readAt: n.sampledAt
		} : n[r] === 0 && (!a || a.rows.length > 0) && (a = {
			rows: [],
			readAt: n.sampledAt
		});
	}
	return a;
}
function sb(e, t) {
	let n = rb(e, t);
	return {
		read: n.flatMap((e) => e.diskReadBytes === void 0 ? [] : [e.diskReadBytes]),
		write: n.flatMap((e) => e.diskWriteBytes === void 0 ? [] : [e.diskWriteBytes])
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/ProcessFacetTable.js
var cb = [
	{
		key: "fd",
		label: "FD",
		sortable: !0
	},
	{
		key: "protocol",
		label: "Protocol",
		sortable: !0,
		filterable: !0,
		accessor: (e) => e.protocol || e.type
	},
	{
		key: "state",
		label: "State",
		sortable: !0,
		filterable: !0
	},
	{
		key: "localAddr",
		label: "Local",
		sortable: !0,
		grow: !0,
		accessor: (e) => e.localAddr || e.name
	},
	{
		key: "remoteAddr",
		label: "Remote",
		sortable: !0
	}
], lb = {
	openFiles: [
		{
			key: "fd",
			label: "FD",
			sortable: !0
		},
		{
			key: "type",
			label: "Type",
			sortable: !0,
			filterable: !0
		},
		{
			key: "name",
			label: "Path",
			sortable: !0,
			grow: !0
		}
	],
	sockets: cb,
	connections: cb,
	ports: [
		{
			key: "port",
			label: "Port",
			sortable: !0
		},
		{
			key: "protocol",
			label: "Protocol",
			sortable: !0,
			filterable: !0
		},
		{
			key: "localAddr",
			label: "Address",
			sortable: !0,
			grow: !0
		},
		{
			key: "fd",
			label: "FD",
			sortable: !0
		}
	]
}, ub = [{
	key: "name",
	label: "Name",
	sortable: !0
}, {
	key: "value",
	label: "Value",
	grow: !0
}], db = {
	autoFilter: !0,
	showThemeControl: !1,
	showFullscreenControl: !1
};
function fb(e) {
	if (e.facet === "env") {
		let t = Object.entries(e.environment ?? {}).map(([e, t]) => ({
			name: e,
			value: t
		})).sort((e, t) => e.name.localeCompare(t.name));
		return /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "space-y-2",
			"data-process-facet": "env",
			children: [e.error && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "whitespace-pre-wrap text-xs text-red-700 dark:text-red-400",
				role: "alert",
				children: e.error
			}), e.environment && /* @__PURE__ */ (0, z.jsx)(y, {
				data: t,
				columns: ub,
				getRowId: (e) => e.name,
				emptyMessage: "The process has no environment variables",
				...db
			})]
		});
	}
	let { reading: t, facet: n } = e;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-2",
		"data-process-facet": n,
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "text-xs text-muted-foreground",
			children: t ? `Read at ${yv(t.readAt)}` : "No reading stored for this process yet"
		}), t && /* @__PURE__ */ (0, z.jsx)(y, {
			data: t.rows,
			columns: lb[n],
			getRowId: (e, t) => `${e.fd}:${t}`,
			emptyMessage: tb[n].empty,
			...db
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/ProcessResourceMetrics.js
function pb(e) {
	return e.length > 0 ? Math.max(...e) : void 0;
}
function mb({ node: e, nodes: t, samples: n, includeChildren: r }) {
	if (!r) return {
		series: Tv(n, e.key),
		cpu: e.cpuPercent,
		rss: e.rssBytes,
		peakCpu: e.peakCpuPercent,
		peakRss: e.peakRssBytes
	};
	let i = Ev(t, n, e.key);
	return {
		series: i,
		cpu: i.latest?.cpu,
		rss: i.latest?.rss,
		peakCpu: pb(i.cpu),
		peakRss: pb(i.rss)
	};
}
function hb(e) {
	return e === void 0 ? "—" : F(e);
}
function gb(e) {
	let { series: t, cpu: n, rss: r, peakCpu: i, peakRss: a } = mb(e), { read: o, write: s } = sb(e.samples, e.node.key), c = [{
		label: "Disk read",
		values: o
	}, {
		label: "Disk write",
		values: s
	}].flatMap(({ label: e, values: t }) => {
		let n = t.at(-1);
		return n === void 0 ? [] : [{
			label: e,
			values: t,
			latest: n
		}];
	});
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)("div", {
		className: "grid grid-cols-2 gap-density-1 sm:grid-cols-4",
		children: [
			/* @__PURE__ */ (0, z.jsx)(U, {
				label: "CPU",
				value: Sv(n),
				barPct: Math.min(100, n ?? 0),
				tone: Ru(n ?? 0)
			}),
			/* @__PURE__ */ (0, z.jsx)(U, {
				label: "RSS",
				value: hb(r)
			}),
			/* @__PURE__ */ (0, z.jsx)(U, {
				label: "Peak CPU",
				value: Sv(i),
				tone: Ru(i ?? 0)
			}),
			/* @__PURE__ */ (0, z.jsx)(U, {
				label: "Peak RSS",
				value: hb(a)
			}),
			c.map(({ label: e, latest: t }) => /* @__PURE__ */ (0, z.jsx)(U, {
				label: e,
				value: F(t)
			}, e))
		]
	}), /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "mt-2 grid grid-cols-2 gap-density-2",
		children: [
			/* @__PURE__ */ (0, z.jsx)(Rv, {
				label: "CPU %",
				values: t.cpu,
				format: Sv
			}),
			/* @__PURE__ */ (0, z.jsx)(Rv, {
				label: "RSS",
				values: t.rss,
				format: F
			}),
			c.map(({ label: e, values: t }) => /* @__PURE__ */ (0, z.jsx)(Rv, {
				label: e,
				values: t,
				format: F
			}, e))
		]
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/ProcessTraceDetail.js
var _b = {
	inprocess: {
		label: (e) => e ? "Refresh stack trace" : "Collect stack trace",
		title: "Take a fresh observation and dump the goroutine stacks"
	},
	native: {
		label: () => "Native sample",
		title: "Sample the process's native threads without interrupting it"
	},
	pprof: {
		label: () => "Collect via pprof",
		title: "Read the goroutine profile from the process's pprof endpoint"
	},
	gops: {
		label: () => "Collect via gops",
		title: "Read the goroutine stacks from the process's gops agent"
	},
	sigquit: {
		label: () => "Dump goroutines & kill",
		title: "Send SIGQUIT: the process prints every goroutine's stack and exits",
		warning: (e) => `This sends SIGQUIT to pid ${e}. The process prints every goroutine's stack and exits.`
	}
};
function vb(e) {
	let t = _b[e];
	if (!t) throw Error(`unknown stack transport "${e}"; expected one of ${Object.keys(_b).join(", ")}`);
	return t;
}
var yb = [], bb = [];
function xb({ title: e, actions: t, children: n }) {
	let r = /* @__PURE__ */ (0, z.jsx)("div", {
		className: "text-[11px] font-semibold uppercase tracking-wide text-muted-foreground",
		children: e
	});
	return /* @__PURE__ */ (0, z.jsxs)("section", { children: [t ? /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "mb-1.5 flex items-center justify-between gap-2",
		children: [r, t]
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "mb-1.5",
		children: r
	}), n] });
}
function Sb({ label: e, value: t, wide: n }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: `rounded-lg border border-border bg-muted/50 px-2.5 py-density-2 ${n ? "col-span-2" : ""}`,
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "text-[10px] uppercase tracking-wide text-muted-foreground",
			children: e
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mt-0.5 break-all text-xs font-medium text-foreground",
			children: t
		})]
	});
}
function Cb({ node: e }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "min-w-0",
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center gap-density-2",
			children: [/* @__PURE__ */ (0, z.jsx)(D, {
				icon: e.isRoot ? Jn : Fn,
				className: "shrink-0 text-2xl text-blue-600"
			}), /* @__PURE__ */ (0, z.jsx)("h2", {
				className: "break-words text-lg font-bold text-foreground",
				children: bh(e)
			})]
		}), /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "mt-1 flex flex-wrap items-center gap-density-2 text-xs text-muted-foreground",
			children: [
				/* @__PURE__ */ (0, z.jsxs)("span", {
					className: "font-mono",
					children: ["pid ", e.pid]
				}),
				e.ppid ? /* @__PURE__ */ (0, z.jsxs)("span", {
					className: "font-mono",
					children: ["ppid ", e.ppid]
				}) : null,
				/* @__PURE__ */ (0, z.jsxs)("span", {
					className: `inline-flex items-center gap-1 rounded-full bg-muted px-2 py-0.5 ${yh(e.status)}`,
					children: [/* @__PURE__ */ (0, z.jsx)(D, { icon: vh(e.status) }), e.status]
				})
			]
		})]
	});
}
function wb({ transports: e, hasStack: t, collecting: n, onCollect: r }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex items-center gap-density-1",
		"data-stack-actions": "",
		children: e.map((e) => {
			let i = vb(e.transport);
			return /* @__PURE__ */ (0, z.jsxs)(N, {
				size: "sm",
				variant: e.destructive ? "destructive" : t ? "outline" : "default",
				disabled: n,
				title: i.title,
				onClick: () => r(e),
				children: [/* @__PURE__ */ (0, z.jsx)(D, {
					icon: n ? re : Tn,
					className: n ? "mr-1 animate-spin" : "mr-1"
				}), i.label(t)]
			}, e.transport);
		})
	});
}
function Tb({ nodeKey: e, checkpoints: t, selected: n, onPick: r, buttons: i }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-density-1",
		children: [t.length > 1 && /* @__PURE__ */ (0, z.jsx)("div", {
			className: "max-w-md",
			children: /* @__PURE__ */ (0, z.jsx)(fe, {
				"aria-label": "Stack checkpoint",
				value: n.checkpointId,
				onChange: (e) => r(e.target.value),
				options: t.toReversed().map((e) => ({
					value: e.checkpointId,
					label: [
						yv(e.takenAt),
						e.reason,
						e.transport,
						e.failed ? "failed" : ""
					].filter(Boolean).join(" · ")
				}))
			})
		}), /* @__PURE__ */ (0, z.jsx)(Ou, {
			records: n.records,
			headerActions: i
		}, `${e}:${n.checkpointId}`)]
	});
}
function Eb({ node: e, stacks: t, onCollectStack: n, collecting: r, collectError: i }) {
	let [a, o] = (0, R.useState)(null), [s, c] = (0, R.useState)(null), l = (0, R.useMemo)(() => Iv(t, e.key), [t, e.key]), u = e.stackTransports ?? [], d = n && u.length > 0;
	if (l.length === 0 && !d) return null;
	let f = l.find((e) => e.checkpointId === s) ?? l.at(-1), p = d ? /* @__PURE__ */ (0, z.jsx)(wb, {
		transports: u,
		hasStack: !!f,
		collecting: !!r,
		onCollect: (t) => t.destructive ? o(t) : void n(e.key, t.transport)
	}) : null, m = a ? vb(a.transport) : null;
	return /* @__PURE__ */ (0, z.jsxs)(xb, {
		title: "Stack",
		children: [
			i && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "mb-2 whitespace-pre-wrap text-xs text-red-700 dark:text-red-400",
				role: "alert",
				children: i
			}),
			f ? /* @__PURE__ */ (0, z.jsx)(Tb, {
				nodeKey: e.key,
				checkpoints: l,
				selected: f,
				onPick: c,
				buttons: p
			}) : /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex items-center justify-between gap-3",
				children: [/* @__PURE__ */ (0, z.jsx)("div", {
					className: "text-xs text-muted-foreground",
					children: r ? "Collecting stack trace..." : "No stack trace collected yet."
				}), p]
			}),
			/* @__PURE__ */ (0, z.jsx)(ae, {
				open: a !== null,
				title: `${m?.label(!1) ?? ""}?`,
				warning: m?.warning?.(e.pid) ?? `Collecting this stack over ${a?.transport ?? ""} terminates pid ${e.pid}.`,
				message: "The stack is shown here once the dump arrives. Use a non-destructive transport to look without killing.",
				confirmLabel: m?.label(!1) ?? "Collect",
				variant: "destructive",
				onCancel: () => o(null),
				onConfirm: () => {
					let t = a;
					o(null), t && n?.(e.key, t.transport);
				}
			})
		]
	});
}
function Db({ node: e, nodes: t, samples: n, links: r, includeChildren: i, onIncludeChildren: a, ...o }) {
	let s = bv(e), c = t.some((t) => t.parentKey === e.key);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-density-3",
		children: [
			r,
			/* @__PURE__ */ (0, z.jsx)(xb, {
				title: "Command",
				children: /* @__PURE__ */ (0, z.jsx)("pre", {
					className: "whitespace-pre-wrap break-all rounded bg-blue-50 p-2 font-mono text-xs text-foreground dark:bg-blue-500/10",
					children: e.command
				})
			}),
			/* @__PURE__ */ (0, z.jsx)(xb, {
				title: "Process",
				children: /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "grid grid-cols-2 gap-density-2 text-sm",
					children: [
						/* @__PURE__ */ (0, z.jsx)(Sb, {
							label: "Cwd",
							value: e.cwd || "Unavailable",
							wide: !0
						}),
						/* @__PURE__ */ (0, z.jsx)(Sb, {
							label: "Started",
							value: yv(e.startedAt)
						}),
						/* @__PURE__ */ (0, z.jsx)(Sb, {
							label: "Exited",
							value: s ? yv(e.exitedAt ?? e.lastSeenAt) : "running"
						}),
						/* @__PURE__ */ (0, z.jsx)(Sb, {
							label: "Lifetime",
							value: `${et(vv(e))}${s ? "" : " so far"}`
						})
					]
				})
			}),
			/* @__PURE__ */ (0, z.jsx)(xb, {
				title: "Resources",
				actions: c ? /* @__PURE__ */ (0, z.jsx)(Le, {
					label: "Include children",
					checked: i,
					onChange: a,
					className: "text-xs text-muted-foreground"
				}) : void 0,
				children: /* @__PURE__ */ (0, z.jsx)(gb, {
					node: e,
					nodes: t,
					samples: n,
					includeChildren: c && i
				})
			}),
			/* @__PURE__ */ (0, z.jsx)(Eb, {
				node: e,
				...o
			}, e.key)
		]
	});
}
function Ob({ node: e, samples: t, facet: n }) {
	let { label: r } = tb[n];
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-density-3",
		children: [/* @__PURE__ */ (0, z.jsx)(Rv, {
			label: r,
			values: ab(t, e.key, n),
			format: String
		}), /* @__PURE__ */ (0, z.jsx)(fb, {
			facet: n,
			reading: ob(t, e.key, n)
		})]
	});
}
function kb({ active: e, ...t }) {
	if (e === "overview") return /* @__PURE__ */ (0, z.jsx)(Db, { ...t });
	let { node: n, samples: r } = t;
	return e === "env" ? /* @__PURE__ */ (0, z.jsx)(fb, {
		facet: "env",
		...n.environment ? { environment: n.environment } : {},
		...n.environmentError ? { error: n.environmentError } : {}
	}) : /* @__PURE__ */ (0, z.jsx)(Ob, {
		node: n,
		samples: r,
		facet: e
	}, `${n.key}:${e}`);
}
function Ab({ node: e, samples: t, nodes: n = bb, stacks: r = yb, links: i, className: a, ...o }) {
	let [s, c] = (0, R.useState)("overview"), [l, u] = (0, R.useState)(!1);
	if (!e) return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex h-full items-center justify-center text-sm text-muted-foreground",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "text-center",
			children: [/* @__PURE__ */ (0, z.jsx)(D, {
				icon: Jn,
				className: "mb-2 block text-4xl"
			}), "Select a process to view its trace"]
		})
	});
	let d = [
		{
			id: "overview",
			label: "Overview"
		},
		...e.environment || e.environmentError ? [{
			id: "env",
			label: "Environment"
		}] : [],
		...ib(t).map((e) => ({
			id: e,
			label: tb[e].label
		}))
	], f = d.some((e) => e.id === s) ? s : "overview";
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: M("h-full space-y-density-3 overflow-y-auto p-density-4", a),
		"data-process-detail": e.key,
		children: [
			/* @__PURE__ */ (0, z.jsx)(Cb, { node: e }),
			d.length > 1 && /* @__PURE__ */ (0, z.jsx)(Xe, {
				tabs: d,
				value: f,
				onChange: (e) => c(e)
			}),
			/* @__PURE__ */ (0, z.jsx)(kb, {
				active: f,
				node: e,
				nodes: n,
				samples: t,
				stacks: r,
				links: i,
				includeChildren: l,
				onIncludeChildren: u,
				...o
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/TraceWindowList.js
var jb = "This run's trace store is not served, so its windows cannot be opened.", Mb = 6, Nb = (e) => `${e.run_id}:${e.kind}:${e.stream}:${e.afterSeq ?? 0}`, Pb = (e) => typeof e == "string" || typeof e == "number" || typeof e == "boolean";
function Fb({ summary: e }) {
	let t = Object.entries(e ?? {}).filter(([e, t]) => e !== "count" && Pb(t)).slice(0, Mb);
	return /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: t.map(([e, t]) => /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "rounded bg-muted px-1.5 py-0.5 text-xs text-muted-foreground",
		"data-summary-chip": e,
		children: [
			e,
			": ",
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "font-mono",
				children: String(t)
			})
		]
	}, e)) });
}
var Ib = class extends R.Component {
	state = {};
	static getDerivedStateFromError(e) {
		return { error: e instanceof Error ? e.message : String(e) };
	}
	render() {
		return this.state.error ? /* @__PURE__ */ (0, z.jsx)("div", {
			className: "px-2 py-1.5 text-xs text-red-700 dark:text-red-400",
			role: "alert",
			children: this.state.error
		}) : this.props.children;
	}
};
function Lb({ window: e, fetchRecords: t }) {
	let [n, r] = (0, R.useState)(null), [i, a] = (0, R.useState)(void 0);
	return (0, R.useEffect)(() => {
		let n = new AbortController();
		return t(e, n.signal).then(r, (e) => {
			n.signal.aborted || a(e instanceof Error ? e.message : String(e));
		}), () => n.abort();
	}, [
		e.run_id,
		e.kind,
		e.stream,
		e.afterSeq,
		e.toSeq
	]), i ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "whitespace-pre-wrap border-t border-border px-2 py-1.5 text-xs text-red-700 dark:text-red-400",
		role: "alert",
		children: i
	}) : n ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "border-t border-border",
		style: { height: 420 },
		children: /* @__PURE__ */ (0, z.jsx)(Ib, { children: /* @__PURE__ */ (0, z.jsx)(eb, {
			kind: e.kind,
			rows: n
		}) })
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "border-t border-border px-2 py-1.5 text-xs text-muted-foreground",
		children: "Loading records..."
	});
}
function Rb({ window: e, mount: t, formats: n, fetchRecords: r, exportUrl: i, openUrl: a }) {
	let [o, s] = (0, R.useState)(!1), c = "text-xs text-primary hover:underline";
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "rounded border border-border",
		"data-trace-kind": e.kind,
		children: [
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex flex-wrap items-center gap-2 px-2 py-1.5 text-sm",
				children: [
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "font-mono font-medium text-foreground",
						children: e.kind
					}),
					/* @__PURE__ */ (0, z.jsxs)("span", {
						className: "text-xs text-muted-foreground",
						children: [
							e.count,
							" ",
							e.count === 1 ? "record" : "records"
						]
					}),
					/* @__PURE__ */ (0, z.jsx)(Fb, { summary: e.summary }),
					/* @__PURE__ */ (0, z.jsx)("span", { className: "flex-1" }),
					t && /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
						/* @__PURE__ */ (0, z.jsx)("a", {
							className: c,
							href: a(e),
							target: "_blank",
							rel: "noreferrer",
							children: "Open in query"
						}),
						n.map((t) => /* @__PURE__ */ (0, z.jsx)("a", {
							className: c,
							href: i(e, t.name),
							download: !0,
							children: t.name.toUpperCase()
						}, t.name)),
						/* @__PURE__ */ (0, z.jsx)("button", {
							type: "button",
							className: c,
							onClick: () => s(!o),
							children: o ? "Hide" : "View"
						})
					] })
				]
			}),
			e.error && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "whitespace-pre-wrap px-2 pb-1.5 text-xs text-red-700 dark:text-red-400",
				children: e.error
			}),
			o && t && /* @__PURE__ */ (0, z.jsx)(Lb, {
				window: e,
				fetchRecords: r
			})
		]
	});
}
function zb({ windows: e, resolve: t, formats: n, fetchRecords: r, exportUrl: i, openUrl: a, error: o }) {
	let s = e.map((e) => t(e)), c = [...new Set(s.filter((e) => !e.mount).map((e) => e.unavailable || jb))];
	return /* @__PURE__ */ (0, z.jsxs)("div", { children: [
		/* @__PURE__ */ (0, z.jsx)("h3", {
			className: "mb-1 text-xs font-semibold uppercase tracking-wide text-muted-foreground",
			children: "Traces"
		}),
		c.map((e) => /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mb-2 rounded border border-amber-300 bg-amber-50 px-2 py-1 text-xs text-amber-800 dark:border-amber-500/40 dark:bg-amber-500/10 dark:text-amber-300",
			role: "status",
			children: e
		}, e)),
		/* @__PURE__ */ (0, z.jsx)("div", {
			className: "space-y-2",
			children: e.map((e, t) => /* @__PURE__ */ (0, z.jsx)(Rb, {
				window: e,
				mount: s[t].mount,
				formats: n(e.kind),
				fetchRecords: r,
				exportUrl: i,
				openUrl: a
			}, Nb(e)))
		}),
		o && /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mt-1 text-xs text-red-700 dark:text-red-400",
			children: o
		})
	] });
}
// src/types/todos.ts
var Bb = [
	"plan",
	"triage",
	"run",
	"verify"
], Vb = [
	{
		value: "day",
		label: "Under 24 hours"
	},
	{
		value: "week",
		label: "1–7 days"
	},
	{
		value: "month",
		label: "7–30 days"
	},
	{
		value: "older",
		label: "30 days or more"
	},
	{
		value: "unknown",
		label: "Unknown update time"
	}
];
function Hb(e, t) {
	let n = Date.parse(e);
	if (!Number.isFinite(n) || e.startsWith("0001-01-01")) return "unknown";
	let r = (t - n) / 864e5;
	return r < 1 ? "day" : r < 7 ? "week" : r < 30 ? "month" : "older";
}
// src/utils.ts
function Ub(e) {
	if (e.error) return !1;
	let t = Date.parse(e.fetchedAt);
	return !Number.isFinite(t) || new Date(t).getUTCFullYear() <= 1;
}
function Wb(e) {
	return `${e.repo}#${e.number}`;
}
function Gb(e, t) {
	if (t) return "text-gray-400";
	switch (e) {
		case "OPEN": return "text-green-600";
		case "MERGED": return "text-purple-600";
		case "CLOSED": return "text-red-600";
		default: return "text-gray-400";
	}
}
function Kb(e) {
	switch (e) {
		case "APPROVED": return "text-green-600";
		case "CHANGES_REQUESTED": return "text-red-600";
		case "REVIEW_REQUIRED": return "text-yellow-600";
		default: return "text-gray-500";
	}
}
function qb(e) {
	let t = [];
	return e.passed > 0 && t.push(`✓${e.passed}`), e.failed > 0 && t.push(`✗${e.failed}`), e.running > 0 && t.push(`●${e.running}`), e.pending > 0 && t.push(`○${e.pending}`), t.join(" ");
}
function Jb(e) {
	let t = Math.floor((Date.now() - new Date(e).getTime()) / 1e3);
	return Number.isFinite(t) ? t < 5 ? "just now" : t < 60 ? `${t}s ago` : t < 3600 ? `${Math.floor(t / 60)}m ago` : t < 86400 ? `${Math.floor(t / 3600)}h ago` : `${Math.floor(t / 86400)}d ago` : "unknown";
}
function Yb(e) {
	let t = Math.floor((Date.now() - new Date(e).getTime()) / 1e3);
	return Number.isFinite(t) ? t < 60 ? "now" : t < 3600 ? `${Math.floor(t / 60)}m` : t < 86400 ? `${Math.floor(t / 3600)}h` : t < 604800 ? `${Math.floor(t / 86400)}d` : `${Math.floor(t / 604800)}w` : "";
}
var Xb = {
	azure: "Azure DevOps",
	gitlab: "GitLab"
};
function Zb(e) {
	return !e.provider || e.provider === "github";
}
function Qb(e) {
	return Zb(e) ? `https://github.com/${e.repo}` : e.url.replace(/\/(pullrequest|-\/merge_requests)\/\d+\/?$/, "");
}
function $b(e, t) {
	return `${Qb(e)}${e.provider === "gitlab" ? "/-" : ""}/commit/${t}`;
}
function ex(e, t = e.author) {
	return Zb(e) ? `https://github.com/${t}` : void 0;
}
function tx(e) {
	let t = [...e].sort((e, t) => new Date(t.updatedAt).getTime() - new Date(e.updatedAt).getTime()), n = [], r = /* @__PURE__ */ new Map();
	for (let e of t) r.has(e.repo) || (n.push(e.repo), r.set(e.repo, [])), r.get(e.repo).push(e);
	return n.map((e) => {
		let t = r.get(e), n = e.indexOf("/");
		return {
			repo: e,
			repoOwner: n >= 0 ? e.slice(0, n) : "",
			repoShort: n >= 0 ? e.slice(n + 1) : e,
			repoAvatarUrl: t.find((e) => e.repoAvatarUrl)?.repoAvatarUrl,
			repoHomepageUrl: t.find((e) => e.repoHomepageUrl)?.repoHomepageUrl,
			provider: t[0].provider,
			webUrl: Qb(t[0]),
			host: Xb[t[0].provider ?? ""] ?? "GitHub",
			items: t
		};
	});
}
function nx(e) {
	let t = tx(e), n = [], r = /* @__PURE__ */ new Map();
	for (let e of t) {
		let t = `${e.provider ?? ""}\u0000${e.repoOwner}`;
		r.has(t) || (n.push(t), r.set(t, [])), r.get(t).push(e);
	}
	return n.map((e) => {
		let t = r.get(e), n = t[0].repoOwner;
		return {
			org: n,
			orgAvatarUrl: t.find((e) => e.repoAvatarUrl)?.repoAvatarUrl,
			orgUrl: n && Zb(t[0]) ? `https://github.com/${n}` : void 0,
			repos: t,
			itemCount: t.reduce((e, t) => e + t.items.length, 0)
		};
	});
}
var rx = [
	"bg-rose-100 text-rose-700",
	"bg-pink-100 text-pink-700",
	"bg-fuchsia-100 text-fuchsia-700",
	"bg-purple-100 text-purple-700",
	"bg-violet-100 text-violet-700",
	"bg-indigo-100 text-indigo-700",
	"bg-blue-100 text-blue-700",
	"bg-sky-100 text-sky-700",
	"bg-cyan-100 text-cyan-700",
	"bg-teal-100 text-teal-700",
	"bg-emerald-100 text-emerald-700",
	"bg-green-100 text-green-700",
	"bg-lime-100 text-lime-800",
	"bg-amber-100 text-amber-800",
	"bg-orange-100 text-orange-700",
	"bg-red-100 text-red-700"
];
function ix(e) {
	let t = 2166136261;
	for (let n = 0; n < e.length; n++) t ^= e.charCodeAt(n), t = Math.imul(t, 16777619);
	return t >>> 0;
}
function ax(e) {
	return rx[ix(e) % rx.length];
}
function ox(e) {
	let t = {
		open: 0,
		merged: 0,
		closed: 0,
		draft: 0,
		failing: 0,
		passing: 0,
		running: 0,
		noChecks: 0
	};
	for (let n of e) {
		switch (n.isDraft && t.draft++, n.state) {
			case "OPEN":
				t.open++;
				break;
			case "MERGED":
				t.merged++;
				break;
			case "CLOSED": t.closed++;
		}
		n.checkStatus ? n.checkStatus.failed > 0 ? t.failing++ : n.checkStatus.running > 0 ? t.running++ : t.passing++ : t.noChecks++;
	}
	return t;
}
function sx(e) {
	let t = /* @__PURE__ */ new Set();
	for (let n of e) t.add(n.repo);
	return [...t].sort();
}
var cx = "@bots";
function lx(e) {
	return e.endsWith("[bot]") || e.endsWith("bot");
}
var ux = 5;
function dx({ testsTimedOut: e }) {
	return e ? ` (${e} timed out)` : "";
}
function fx(e) {
	return `${e.testsFailed} failed${dx(e)}`;
}
function px(e) {
	if (!e || e.length === 0) return null;
	if (e.length === 1) return e[0];
	let t = {
		artifactId: 0,
		artifactUrl: "",
		testsPassed: 0,
		testsFailed: 0,
		testsTimedOut: 0,
		testsSkipped: 0,
		testsTotal: 0,
		lintViolations: 0,
		lintLinters: 0,
		hasBench: !1,
		benchRegressions: 0,
		duration: 0,
		failures: [],
		lint: [],
		commands: []
	};
	for (let n of e) {
		t.testsPassed += n.testsPassed, t.testsFailed += n.testsFailed, t.testsTimedOut = (t.testsTimedOut ?? 0) + (n.testsTimedOut ?? 0), t.testsSkipped += n.testsSkipped, t.testsTotal += n.testsTotal, t.lintViolations += n.lintViolations, t.lintLinters += n.lintLinters, t.benchRegressions = (t.benchRegressions ?? 0) + (n.benchRegressions ?? 0), t.duration = (t.duration ?? 0) + (n.duration ?? 0), n.hasBench && (t.hasBench = !0);
		for (let e of n.failures ?? []) {
			if (t.failures.length >= ux) break;
			t.failures.push(e);
		}
		for (let e of n.lint ?? []) {
			if (t.lint.length >= ux) break;
			t.lint.push(e);
		}
		for (let e of n.commands ?? []) t.commands.includes(e) || t.commands.push(e);
	}
	return t;
}
function mx(e) {
	return !!e.authorIsApp || lx(e.author);
}
function hx(e, t) {
	return mx(e) ? [cx] : t && e.author === t ? ["@me"] : e.author ? [e.author] : [];
}
function gx(e, t, n) {
	let r = /* @__PURE__ */ new Set(), i = !1, a = n;
	for (let n of e) n.author && (mx(n) ? a = !0 : t && n.author === t ? i = !0 : r.add(n.author));
	let o = [];
	return i && o.push("@me"), a && o.push(cx), o.push(...[...r].sort()), o;
}
function _x(e, t) {
	let n = !1, r = !1;
	for (let i in e) if (e[i] === "exclude") {
		if (t.includes(i)) return !1;
	} else n = !0, t.includes(i) && (r = !0);
	return !n || r;
}
function vx(e) {
	let t = [];
	return e.state === "OPEN" && !e.isDraft && t.push("open"), e.state === "MERGED" && t.push("merged"), e.state === "CLOSED" && t.push("closed"), e.isDraft && t.push("draft"), t;
}
function yx(e) {
	let t = e.checkStatus;
	if (!t) return [];
	let n = [];
	return t.failed > 0 && n.push("failing"), t.failed === 0 && t.running === 0 && n.push("passing"), t.running > 0 && n.push("running"), n;
}
function bx(e, { filters: t, viewer: n, now: r = Date.now() }) {
	return e.filter((e) => _x(t.state, vx(e)) && _x(t.checks, yx(e)) && _x(t.repos, [e.repo]) && _x(t.authors, hx(e, n)) && _x(t.age, [Hb(e.updatedAt, r)]));
}
function xx(e, t) {
	if (e === "completed" || e === "COMPLETED") switch (t.toUpperCase()) {
		case "SUCCESS":
		case "NEUTRAL":
		case "SKIPPED": return "✓";
		case "FAILURE":
		case "TIMED_OUT":
		case "STARTUP_FAILURE": return "✗";
		case "CANCELLED": return "⊘";
		default: return "?";
	}
	return e === "in_progress" || e === "IN_PROGRESS" ? "●" : "○";
}
function Sx(e, t) {
	if (e === "completed" || e === "COMPLETED") switch (t.toUpperCase()) {
		case "SUCCESS":
		case "NEUTRAL":
		case "SKIPPED": return "text-green-600";
		case "FAILURE":
		case "TIMED_OUT":
		case "STARTUP_FAILURE": return "text-red-600";
		case "CANCELLED": return "text-gray-500";
		default: return "text-gray-500";
	}
	return e === "in_progress" || e === "IN_PROGRESS" ? "text-yellow-600" : "text-gray-400";
}
var Cx = {
	hasProcfile: !1,
	running: !1
};
function wx(e, t) {
	let n = [];
	for (let r of e) {
		let e = t[r.name];
		if (e?.hasProcfile && e.processes) for (let t of e.processes) n.push({
			project: r,
			proc: t
		});
	}
	return n;
}
function Tx(e) {
	switch (e) {
		case "running": return "bg-green-500";
		case "starting":
		case "restarting": return "bg-yellow-400";
		case "crashed": return "bg-red-500";
		default: return "bg-gray-300";
	}
}
function Ex(e) {
	if (e.some((e) => e.status === "crashed")) return "bg-red-500";
	let t = e.filter((e) => e.status === "running").length;
	return e.length > 0 && t === e.length ? "bg-green-500" : e.some((e) => e.status === "starting" || e.status === "restarting") || t > 0 ? "bg-yellow-400" : "bg-gray-300";
}
function Dx(e) {
	return e.status === "crashed" && e.exitCode !== void 0 ? `${e.status} (exit ${e.exitCode})` : e.status;
}
function Ox(e) {
	let t = e.filter((e) => e.status === "crashed");
	if (t.length === 0) return "";
	let n = t.filter((e) => e.exitCode !== void 0).map((e) => `exit ${e.exitCode}`);
	return `${t.length} crashed${n.length ? ` (${n.join(", ")})` : ""}`;
}
function kx(e) {
	if (!e || e <= 0) return "—";
	let t = [
		"B",
		"KB",
		"MB",
		"GB",
		"TB"
	], n = e, r = 0;
	for (; n >= 1024 && r < t.length - 1;) n /= 1024, r++;
	return `${r > 0 && n < 10 ? n.toFixed(1) : Math.round(n)} ${t[r]}`;
}
function Ax(e) {
	switch (e) {
		case "critical": return "🔴";
		case "major": return "🟠";
		case "minor": return "🟡";
		case "nitpick": return "🧹";
		default: return "💬";
	}
}
function jx(e) {
	let t = e.replace(/[<>]/g, "").trim();
	for (let e of t.split("\n").slice(0, 15)) {
		let t = e.trim();
		if (!t || t.startsWith("_") || t.startsWith("> [!")) continue;
		let n = t.match(/\*\*(.+?)\*\*/);
		return n ? n[1] : t.startsWith("# ") ? t.slice(2).trim() : t;
	}
	return t.split("\n")[0] || "";
}
function Mx(e) {
	return e.botType === "vercel" && e.body.startsWith("[vc]:");
}
// src/icons/Spinner.tsx
function Nx({ className: e, ...t }) {
	return /* @__PURE__ */ (0, z.jsx)(re, {
		className: ["animate-spin", e].filter(Boolean).join(" "),
		...t
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@iconify/react/6.0.2/78a6dbdd970823bae1dfa0c95ad8c922d525c821413ad6188d9affd2a9f49c8b/node_modules/@iconify/react/dist/offline.js
var Px = Object.freeze({
	left: 0,
	top: 0,
	width: 16,
	height: 16
}), Fx = Object.freeze({
	rotate: 0,
	vFlip: !1,
	hFlip: !1
}), Ix = Object.freeze({
	...Px,
	...Fx
});
Object.freeze({
	...Ix,
	body: "",
	hidden: !1
}), { ...Px };
var Lx = Object.freeze({
	width: null,
	height: null
}), Rx = Object.freeze({
	...Lx,
	...Fx
});
function zx(e, t) {
	let n = { ...e };
	for (let e in t) {
		let r = t[e], i = typeof r;
		e in Lx ? (r === null || r && (i === "string" || i === "number")) && (n[e] = r) : i === typeof n[e] && (n[e] = e === "rotate" ? r % 4 : r);
	}
	return n;
}
var Bx = /[\s,]+/;
function Vx(e, t) {
	t.split(Bx).forEach((t) => {
		switch (t.trim()) {
			case "horizontal":
				e.hFlip = !0;
				break;
			case "vertical": e.vFlip = !0;
		}
	});
}
function Hx(e, t = 0) {
	let n = e.replace(/^-?[0-9.]*/, "");
	function r(e) {
		for (; e < 0;) e += 4;
		return e % 4;
	}
	if (n === "") {
		let t = parseInt(e);
		return isNaN(t) ? 0 : r(t);
	}
	if (n !== e) {
		let t = 0;
		switch (n) {
			case "%":
				t = 25;
				break;
			case "deg": t = 90;
		}
		if (t) {
			let i = parseFloat(e.slice(0, e.length - n.length));
			return isNaN(i) ? 0 : (i /= t, i % 1 == 0 ? r(i) : 0);
		}
	}
	return t;
}
var Ux = /(-?[0-9.]*[0-9]+[0-9.]*)/g, Wx = /^-?[0-9.]*[0-9]+[0-9.]*$/g;
function Gx(e, t, n) {
	if (t === 1) return e;
	if (n ||= 100, typeof e == "number") return Math.ceil(e * t * n) / n;
	if (typeof e != "string") return e;
	let r = e.split(Ux);
	if (r === null || !r.length) return e;
	let i = [], a = r.shift(), o = Wx.test(a);
	for (;;) {
		if (o) {
			let e = parseFloat(a);
			isNaN(e) ? i.push(a) : i.push(Math.ceil(e * t * n) / n);
		} else i.push(a);
		if (a = r.shift(), a === void 0) return i.join("");
		o = !o;
	}
}
function Kx(e, t = "defs") {
	let n = "", r = e.indexOf("<" + t);
	for (; r >= 0;) {
		let i = e.indexOf(">", r), a = e.indexOf("</" + t);
		if (i === -1 || a === -1) break;
		let o = e.indexOf(">", a);
		if (o === -1) break;
		n += e.slice(i + 1, a).trim(), e = e.slice(0, r).trim() + e.slice(o + 1);
	}
	return {
		defs: n,
		content: e
	};
}
function qx(e, t) {
	return e ? "<defs>" + e + "</defs>" + t : t;
}
function Jx(e, t, n) {
	let r = Kx(e);
	return qx(r.defs, t + r.content + n);
}
var Yx = (e) => e === "unset" || e === "undefined" || e === "none";
function Xx(e, t) {
	let n = {
		...Ix,
		...e
	}, r = {
		...Rx,
		...t
	}, i = {
		left: n.left,
		top: n.top,
		width: n.width,
		height: n.height
	}, a = n.body;
	[n, r].forEach((e) => {
		let t = [], n = e.hFlip, r = e.vFlip, o = e.rotate;
		n ? r ? o += 2 : (t.push("translate(" + (i.width + i.left).toString() + " " + (0 - i.top).toString() + ")"), t.push("scale(-1 1)"), i.top = i.left = 0) : r && (t.push("translate(" + (0 - i.left).toString() + " " + (i.height + i.top).toString() + ")"), t.push("scale(1 -1)"), i.top = i.left = 0);
		let s;
		switch (o < 0 && (o -= Math.floor(o / 4) * 4), o %= 4, o) {
			case 1:
				s = i.height / 2 + i.top, t.unshift("rotate(90 " + s.toString() + " " + s.toString() + ")");
				break;
			case 2:
				t.unshift("rotate(180 " + (i.width / 2 + i.left).toString() + " " + (i.height / 2 + i.top).toString() + ")");
				break;
			case 3: s = i.width / 2 + i.left, t.unshift("rotate(-90 " + s.toString() + " " + s.toString() + ")");
		}
		o % 2 == 1 && (i.left !== i.top && (s = i.left, i.left = i.top, i.top = s), i.width !== i.height && (s = i.width, i.width = i.height, i.height = s)), t.length && (a = Jx(a, "<g transform=\"" + t.join(" ") + "\">", "</g>"));
	});
	let o = r.width, s = r.height, c = i.width, l = i.height, u, d;
	o === null ? (d = s === null ? "1em" : s === "auto" ? l : s, u = Gx(d, c / l)) : (u = o === "auto" ? c : o, d = s === null ? Gx(u, l / c) : s === "auto" ? l : s);
	let f = {}, p = (e, t) => {
		Yx(t) || (f[e] = t.toString());
	};
	p("width", u), p("height", d);
	let m = [
		i.left,
		i.top,
		c,
		l
	];
	return f.viewBox = m.join(" "), {
		attributes: f,
		viewBox: m,
		body: a
	};
}
var Zx = /\sid="(\S+)"/g, Qx = "IconifyId" + Date.now().toString(16) + (Math.random() * 16777216 | 0).toString(16), $x = 0;
function eS(e, t = Qx) {
	let n = [], r;
	for (; r = Zx.exec(e);) n.push(r[1]);
	if (!n.length) return e;
	let i = "suffix" + (Math.random() * 16777216 | Date.now()).toString(16);
	return n.forEach((n) => {
		let r = typeof t == "function" ? t(n) : t + ($x++).toString(), a = n.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
		e = e.replace(RegExp("([#;\"])(" + a + ")([\")]|\\.[a-z])", "g"), "$1" + r + i + "$3");
	}), e = e.replace(new RegExp(i, "g"), ""), e;
}
function tS(e, t) {
	let n = e.indexOf("xlink:") === -1 ? "" : " xmlns:xlink=\"http://www.w3.org/1999/xlink\"";
	for (let e in t) n += " " + e + "=\"" + t[e] + "\"";
	return "<svg xmlns=\"http://www.w3.org/2000/svg\"" + n + ">" + e + "</svg>";
}
function nS(e) {
	return e.replace(/"/g, "'").replace(/%/g, "%25").replace(/#/g, "%23").replace(/</g, "%3C").replace(/>/g, "%3E").replace(/\s+/g, " ");
}
function rS(e) {
	return "data:image/svg+xml," + nS(e);
}
function iS(e) {
	return "url(\"" + rS(e) + "\")";
}
var aS;
function oS() {
	try {
		aS = window.trustedTypes.createPolicy("iconify", { createHTML: (e) => e });
	} catch {
		aS = null;
	}
}
function sS(e) {
	return aS === void 0 && oS(), aS ? aS.createHTML(e) : e;
}
var cS = {
	...Rx,
	inline: !1
}, lS = (e, t, n, r = "") => {
	let i = e.split(":");
	if (e.slice(0, 1) === "@") {
		if (i.length < 2 || i.length > 3) return null;
		r = i.shift().slice(1);
	}
	if (i.length > 3 || !i.length) return null;
	if (i.length > 1) {
		let e = i.pop(), t = i.pop();
		return {
			provider: i.length > 0 ? i[0] : r,
			prefix: t,
			name: e
		};
	}
	let a = i[0], o = a.split("-");
	return o.length > 1 ? {
		provider: r,
		prefix: o.shift(),
		name: o.join("-")
	} : r === "" ? {
		provider: r,
		prefix: "",
		name: a
	} : null;
}, uS = {
	xmlns: "http://www.w3.org/2000/svg",
	xmlnsXlink: "http://www.w3.org/1999/xlink",
	"aria-hidden": !0,
	role: "img"
}, dS = { display: "inline-block" }, fS = { backgroundColor: "currentColor" }, pS = { backgroundColor: "transparent" }, mS = {
	Image: "var(--svg)",
	Repeat: "no-repeat",
	Size: "100% 100%"
}, hS = {
	WebkitMask: fS,
	mask: fS,
	background: pS
};
for (let e in hS) {
	let t = hS[e];
	for (let n in mS) t[e + n] = mS[n];
}
var gS = {
	...cS,
	inline: !0
};
function _S(e) {
	return e + (e.match(/^[-0-9.]+$/) ? "px" : "");
}
var vS = (e, t, n) => {
	let r = t.inline ? gS : cS, i = zx(r, t), a = t.mode || "svg", o = {}, s = t.style || {}, c = { ...a === "svg" ? uS : {} };
	if (n) {
		let e = lS(n);
		if (e) {
			let t = ["iconify"];
			for (let n of ["provider", "prefix"]) e[n] && t.push("iconify--" + e[n]);
			c.className = t.join(" ");
		}
	}
	for (let e in t) {
		let n = t[e];
		if (n !== void 0) switch (e) {
			case "icon":
			case "style":
			case "children":
			case "onLoad":
			case "mode":
			case "ssr":
			case "fallback": break;
			case "_ref":
				c.ref = n;
				break;
			case "className":
				c[e] = (c[e] ? c[e] + " " : "") + n;
				break;
			case "inline":
			case "hFlip":
			case "vFlip":
				i[e] = n === !0 || n === "true" || n === 1;
				break;
			case "flip":
				typeof n == "string" && Vx(i, n);
				break;
			case "color":
				o.color = n;
				break;
			case "rotate":
				typeof n == "string" ? i[e] = Hx(n) : typeof n == "number" && (i[e] = n);
				break;
			case "ariaHidden":
			case "aria-hidden":
				n !== !0 && n !== "true" && delete c["aria-hidden"];
				break;
			default: r[e] === void 0 && (c[e] = n);
		}
	}
	let l = Xx(e, i), u = l.attributes;
	if (i.inline && (o.verticalAlign = "-0.125em"), a === "svg") {
		c.style = {
			...o,
			...s
		}, Object.assign(c, u);
		let e = 0, n = t.id;
		return typeof n == "string" && (n = n.replace(/-/g, "_")), c.dangerouslySetInnerHTML = { __html: sS(eS(l.body, n ? () => n + "ID" + e++ : "iconifyReact")) }, (0, R.createElement)("svg", c);
	}
	let { body: d, width: f, height: p } = e, m = a === "mask" || a !== "bg" && d.indexOf("currentColor") !== -1, h = tS(d, {
		...u,
		width: f + "",
		height: p + ""
	});
	return c.style = {
		...o,
		"--svg": iS(h),
		width: _S(u.width),
		height: _S(u.height),
		...dS,
		...m ? fS : pS,
		...s
	}, (0, R.createElement)("span", c);
}, yS = Object.create(null);
function bS(e) {
	let t = e.icon, n = typeof t == "string" ? yS[t] : t;
	return n ? vS({
		...Ix,
		...n
	}, e, typeof t == "string" ? t : void 0) : e.children ? e.children : (0, R.createElement)("span", {});
}
var xS = (0, R.memo)((0, R.forwardRef)((e, t) => bS({
	...e,
	_ref: t
})));
(0, R.memo)((0, R.forwardRef)((e, t) => bS({
	inline: !0,
	...e,
	_ref: t
})));
// ../../../../../.local/share/pnpm/store/v11/links/@iconify-icons/ph/1.2.5/5f23ee915425eea711526672649a7289a1082b8b2ca086b68bfaba13dab16cd6/node_modules/@iconify-icons/ph/siren-thin.js
var SS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M124 16V8a4 4 0 0 1 8 0v8a4 4 0 0 1-8 0Zm76 28a4 4 0 0 0 2.83-1.17l8-8a4 4 0 1 0-5.66-5.66l-8 8A4 4 0 0 0 200 44ZM53.17 42.83a4 4 0 0 0 5.66-5.66l-8-8a4 4 0 0 0-5.66 5.66Zm83.49 33.22a4 4 0 0 0-1.32 7.9C156.24 87.45 172 106.39 172 128a4 4 0 0 0 8 0c0-25.47-18.63-47.8-43.34-51.95ZM228 176v24a12 12 0 0 1-12 12H40a12 12 0 0 1-12-12v-24a12 12 0 0 1 12-12h4v-36a84 84 0 0 1 84-84h.64c46 .34 83.36 38.47 83.36 85v35h4a12 12 0 0 1 12 12ZM52 164h152v-35c0-42.15-33.83-76.69-75.42-77A76 76 0 0 0 52 128Zm168 12a4 4 0 0 0-4-4H40a4 4 0 0 0-4 4v24a4 4 0 0 0 4 4h176a4 4 0 0 0 4-4Z\"/>"
}, CS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M124 136V80a4 4 0 0 1 8 0v56a4 4 0 0 1-8 0Zm104-44.45v72.9a12 12 0 0 1-3.51 8.49l-51.55 51.55a12 12 0 0 1-8.49 3.51h-72.9a12 12 0 0 1-8.49-3.51l-51.55-51.55a12 12 0 0 1-3.51-8.49v-72.9a12 12 0 0 1 3.51-8.49l51.55-51.55A12 12 0 0 1 91.55 28h72.9a12 12 0 0 1 8.49 3.51l51.55 51.55a12 12 0 0 1 3.51 8.49Zm-8 0a4 4 0 0 0-1.17-2.83l-51.55-51.55a4.06 4.06 0 0 0-2.83-1.17h-72.9a4.06 4.06 0 0 0-2.83 1.17L37.17 88.72A4 4 0 0 0 36 91.55v72.9a4 4 0 0 0 1.17 2.83l51.55 51.55a4.06 4.06 0 0 0 2.83 1.17h72.9a4.06 4.06 0 0 0 2.83-1.17l51.55-51.55a4 4 0 0 0 1.17-2.83ZM128 164a8 8 0 1 0 8 8a8 8 0 0 0-8-8Z\"/>"
}, wS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M233.34 190.09L145.88 38.22a20.75 20.75 0 0 0-35.76 0L22.66 190.09a19.52 19.52 0 0 0 0 19.71A20.36 20.36 0 0 0 40.54 220h174.92a20.36 20.36 0 0 0 17.86-10.2a19.52 19.52 0 0 0 .02-19.71Zm-6.94 15.71a12.47 12.47 0 0 1-10.94 6.2H40.54a12.47 12.47 0 0 1-10.94-6.2a11.45 11.45 0 0 1 0-11.72l87.45-151.87a12.76 12.76 0 0 1 21.9 0l87.45 151.87a11.45 11.45 0 0 1 0 11.72ZM124 144v-40a4 4 0 0 1 8 0v40a4 4 0 0 1-8 0Zm12 36a8 8 0 1 1-8-8a8 8 0 0 1 8 8Z\"/>"
}, TS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M128 28a100 100 0 1 0 100 100A100.11 100.11 0 0 0 128 28Zm0 192a92 92 0 1 1 92-92a92.1 92.1 0 0 1-92 92Zm-4-84V80a4 4 0 0 1 8 0v56a4 4 0 0 1-8 0Zm12 36a8 8 0 1 1-8-8a8 8 0 0 1 8 8Z\"/>"
}, ES = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M140 176a4 4 0 0 1-4 4a12 12 0 0 1-12-12v-40a4 4 0 0 0-4-4a4 4 0 0 1 0-8a12 12 0 0 1 12 12v40a4 4 0 0 0 4 4a4 4 0 0 1 4 4Zm-16-84a8 8 0 1 0-8-8a8 8 0 0 0 8 8Zm104 36A100 100 0 1 1 128 28a100.11 100.11 0 0 1 100 100Zm-8 0a92 92 0 1 0-92 92a92.1 92.1 0 0 0 92-92Z\"/>"
}, DS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M128 28a100 100 0 1 0 100 100A100.11 100.11 0 0 0 128 28Zm0 192a92 92 0 1 1 92-92a92.1 92.1 0 0 1-92 92Z\"/>"
}, OS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M227 51.15A11.85 11.85 0 0 0 216 44H40a12 12 0 0 0-8.88 20.07l.05.05l67.73 72.31a4 4 0 0 1 1.08 2.74V216a12 12 0 0 0 18.66 10l32-21.33a12 12 0 0 0 5.35-10v-55.5a4 4 0 0 1 1.08-2.74l67.78-72.36A11.85 11.85 0 0 0 227 51.15Zm-8 7.5L151.24 131a12 12 0 0 0-3.24 8.21v55.49a4 4 0 0 1-1.78 3.33l-32 21.33A4 4 0 0 1 108 216v-76.83a12 12 0 0 0-3.24-8.21L37.05 58.67A4 4 0 0 1 40 52h176a4 4 0 0 1 3 6.65Z\"/>"
}, kS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M228 128a100 100 0 0 1-200 0c0-39.4 22.9-75.37 58.33-91.63a4 4 0 1 1 3.34 7.27C57.07 58.6 36 91.71 36 128a92 92 0 0 0 184 0c0-36.29-21.07-69.4-53.67-84.36a4 4 0 1 1 3.34-7.27C205.1 52.63 228 88.6 228 128Z\"/>"
}, AS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M243.66 126.38c-.34-.76-8.52-18.89-26.83-37.2C199.87 72.22 170.7 52 128 52S56.13 72.22 39.17 89.18c-18.31 18.31-26.49 36.44-26.83 37.2a4.08 4.08 0 0 0 0 3.25c.34.77 8.52 18.89 26.83 37.2c17 17 46.14 37.17 88.83 37.17s71.87-20.21 88.83-37.17c18.31-18.31 26.49-36.43 26.83-37.2a4.08 4.08 0 0 0 0-3.25Zm-32.7 35c-23.07 23-51 34.62-83 34.62s-59.89-11.65-83-34.62A135.71 135.71 0 0 1 20.44 128A135.69 135.69 0 0 1 45 94.62C68.11 71.65 96 60 128 60s59.89 11.65 83 34.62A135.79 135.79 0 0 1 235.56 128A135.71 135.71 0 0 1 211 161.38ZM128 84a44 44 0 1 0 44 44a44.05 44.05 0 0 0-44-44Zm0 80a36 36 0 1 1 36-36a36 36 0 0 1-36 36Z\"/>"
}, jS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M128 28a100 100 0 1 0 100 100A100.11 100.11 0 0 0 128 28Zm92 100a91.67 91.67 0 0 1-24.21 62.13L65.87 60.21A92 92 0 0 1 220 128Zm-184 0a91.67 91.67 0 0 1 24.21-62.13l129.92 129.92A92 92 0 0 1 36 128Z\"/>"
}, MS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M170.83 101.17a4 4 0 0 1 0 5.66l-56 56a4 4 0 0 1-5.66 0l-24-24a4 4 0 0 1 5.66-5.66L112 154.34l53.17-53.17a4 4 0 0 1 5.66 0ZM228 128A100 100 0 1 1 128 28a100.11 100.11 0 0 1 100 100Zm-8 0a92 92 0 1 0-92 92a92.1 92.1 0 0 0 92-92Z\"/>"
}, NS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M224 52H32a12 12 0 0 0-12 12v24a12 12 0 0 0 12 12h4v92a12 12 0 0 0 12 12h160a12 12 0 0 0 12-12v-92h4a12 12 0 0 0 12-12V64a12 12 0 0 0-12-12Zm-12 140a4 4 0 0 1-4 4H48a4 4 0 0 1-4-4v-92h168Zm16-104a4 4 0 0 1-4 4H32a4 4 0 0 1-4-4V64a4 4 0 0 1 4-4h192a4 4 0 0 1 4 4Zm-128 48a4 4 0 0 1 4-4h48a4 4 0 0 1 0 8h-48a4 4 0 0 1-4-4Z\"/>"
}, PS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M220 128a92 92 0 0 1-90.77 92H128a91.47 91.47 0 0 1-63.13-25.1a4 4 0 1 1 5.5-5.82A84 84 0 1 0 68.6 68.57l-.13.12L34.3 100H72a4 4 0 0 1 0 8H24a4 4 0 0 1-4-4V56a4 4 0 0 1 8 0v38.89l35-32A92 92 0 0 1 220 128Z\"/>"
}, FS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M162.83 98.83L133.66 128l29.17 29.17a4 4 0 0 1-5.66 5.66L128 133.66l-29.17 29.17a4 4 0 0 1-5.66-5.66L122.34 128L93.17 98.83a4 4 0 0 1 5.66-5.66L128 122.34l29.17-29.17a4 4 0 1 1 5.66 5.66ZM228 128A100 100 0 1 1 128 28a100.11 100.11 0 0 1 100 100Zm-8 0a92 92 0 1 0-92 92a92.1 92.1 0 0 0 92-92Z\"/>"
}, IS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M216 36H88a4 4 0 0 0-4 4v44H40a4 4 0 0 0-4 4v128a4 4 0 0 0 4 4h128a4 4 0 0 0 4-4v-44h44a4 4 0 0 0 4-4V40a4 4 0 0 0-4-4Zm-52 176H44V92h120Zm48-48h-40V88a4 4 0 0 0-4-4H92V44h120Z\"/>"
}, LS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M148 92a8 8 0 1 1 8 8a8 8 0 0 1-8-8Zm-48-8a8 8 0 1 0 8 8a8 8 0 0 0-8-8Zm144 44a4 4 0 0 1-4 4h-28v12a83.64 83.64 0 0 1-3.87 25.2l25.47 11.13A4 4 0 0 1 232 188a4.09 4.09 0 0 1-1.6-.33l-25-10.95a84 84 0 0 1-154.72 0l-25 10.95A4.09 4.09 0 0 1 24 188a4 4 0 0 1-1.6-7.67l25.47-11.13A83.64 83.64 0 0 1 44 144v-12H16a4 4 0 0 1 0-8h28v-12a83.64 83.64 0 0 1 3.87-25.2L22.4 75.67a4 4 0 0 1 3.2-7.34l25 11a84 84 0 0 1 154.72 0l25-11a4 4 0 1 1 3.2 7.34L208.13 86.8A83.64 83.64 0 0 1 212 112v12h28a4 4 0 0 1 4 4Zm-192-4h152v-12a76 76 0 0 0-152 0Zm72 95.89V132H52v12a76.09 76.09 0 0 0 72 75.89ZM204 132h-72v87.89A76.09 76.09 0 0 0 204 144Z\"/>"
}, RS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M179.94 152.67a53.51 53.51 0 0 1-43.28 43.27a3.68 3.68 0 0 1-.66.06a4 4 0 0 1-.66-7.94c18.18-3.06 33.63-18.51 36.72-36.73a4 4 0 0 1 7.88 1.34ZM212 144a84 84 0 0 1-168 0c0-27 10.71-54.75 31.84-82.43a4 4 0 0 1 6-.44l28.55 27.7l24.15-66.2a4 4 0 0 1 6.31-1.71C162.22 38.69 212 86.24 212 144Zm-8 0c0-50.82-41.73-93.91-63.94-113.23l-24.3 66.6a4 4 0 0 1-6.55 1.5L79.5 70C61.25 95.07 52 119.93 52 144a76 76 0 0 0 152 0Z\"/>"
}, zS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"m196.2 132.81l-51.66-19a3.91 3.91 0 0 1-2.32-2.32l-19-51.66a11.93 11.93 0 0 0-22.38 0l-19 51.66a3.91 3.91 0 0 1-2.32 2.32l-51.66 19a11.93 11.93 0 0 0 0 22.38l51.66 19a3.91 3.91 0 0 1 2.32 2.32l19 51.66a11.93 11.93 0 0 0 22.38 0l19-51.66a3.91 3.91 0 0 1 2.32-2.32l51.66-19a11.93 11.93 0 0 0 0-22.38Zm-2.77 14.87l-51.65 19a11.93 11.93 0 0 0-7.07 7.07l-19 51.65a3.92 3.92 0 0 1-7.36 0l-19-51.65a11.93 11.93 0 0 0-7.07-7.07l-51.65-19a3.92 3.92 0 0 1 0-7.36l51.65-19a11.93 11.93 0 0 0 7.07-7.07l19-51.65a3.92 3.92 0 0 1 7.36 0l19 51.65a11.93 11.93 0 0 0 7.07 7.07l51.65 19a3.92 3.92 0 0 1 0 7.36ZM148 40a4 4 0 0 1 4-4h20V16a4 4 0 0 1 8 0v20h20a4 4 0 0 1 0 8h-20v20a4 4 0 0 1-8 0V44h-20a4 4 0 0 1-4-4Zm96 48a4 4 0 0 1-4 4h-12v12a4 4 0 0 1-8 0V92h-12a4 4 0 0 1 0-8h12V72a4 4 0 0 1 8 0v12h12a4 4 0 0 1 4 4Z\"/>"
}, BS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M236 56v64a4 4 0 0 1-8 0V65.66l-89.17 89.17a4 4 0 0 1-5.66 0L96 117.66l-69.17 69.17a4 4 0 0 1-5.66-5.66l72-72a4 4 0 0 1 5.66 0L136 146.34L222.34 60H168a4 4 0 0 1 0-8h64a4 4 0 0 1 4 4Z\"/>"
}, VS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M170.83 101.17a4 4 0 0 1 0 5.66l-56 56a4 4 0 0 1-5.66 0l-24-24a4 4 0 0 1 5.66-5.66L112 154.34l53.17-53.17a4 4 0 0 1 5.66 0ZM220 48v160a12 12 0 0 1-12 12H48a12 12 0 0 1-12-12V48a12 12 0 0 1 12-12h160a12 12 0 0 1 12 12Zm-8 0a4 4 0 0 0-4-4H48a4 4 0 0 0-4 4v160a4 4 0 0 0 4 4h160a4 4 0 0 0 4-4Z\"/>"
}, HS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M184 36H72a12 12 0 0 0-12 12v176a4 4 0 0 0 6.12 3.39L128 188.72l61.89 38.67a4 4 0 0 0 2.11.61a4.06 4.06 0 0 0 1.94-.5A4 4 0 0 0 196 224V48a12 12 0 0 0-12-12Zm4 180.78l-57.89-36.17a4 4 0 0 0-4.24 0L68 216.78V48a4 4 0 0 1 4-4h112a4 4 0 0 1 4 4Z\"/>"
}, US = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M211.89 119.09a4 4 0 0 0-2.49-2.84l-60.81-22.8l15.33-76.67a4 4 0 0 0-6.84-3.51l-112 120a4 4 0 0 0-1 3.64a4 4 0 0 0 2.49 2.84l60.81 22.8l-15.3 76.67a4 4 0 0 0 6.84 3.51l112-120a4 4 0 0 0 .97-3.64ZM102.68 227l13.24-66.2a4 4 0 0 0-2.52-4.53L55 134.36L153.32 29l-13.24 66.2a4 4 0 0 0 2.52 4.53l58.4 21.91Z\"/>"
}, WS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M168 108h48a12 12 0 0 0 12-12V48a12 12 0 0 0-12-12h-48a12 12 0 0 0-12 12v20h-12a28 28 0 0 0-28 28v28H76v-12a12 12 0 0 0-12-12H32a12 12 0 0 0-12 12v32a12 12 0 0 0 12 12h32a12 12 0 0 0 12-12v-12h40v28a28 28 0 0 0 28 28h12v20a12 12 0 0 0 12 12h48a12 12 0 0 0 12-12v-48a12 12 0 0 0-12-12h-48a12 12 0 0 0-12 12v20h-12a20 20 0 0 1-20-20V96a20 20 0 0 1 20-20h12v20a12 12 0 0 0 12 12ZM68 144a4 4 0 0 1-4 4H32a4 4 0 0 1-4-4v-32a4 4 0 0 1 4-4h32a4 4 0 0 1 4 4Zm96 16a4 4 0 0 1 4-4h48a4 4 0 0 1 4 4v48a4 4 0 0 1-4 4h-48a4 4 0 0 1-4-4Zm0-112a4 4 0 0 1 4-4h48a4 4 0 0 1 4 4v48a4 4 0 0 1-4 4h-48a4 4 0 0 1-4-4Z\"/>"
}, GS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M136 180a8 8 0 1 1-8-8a8 8 0 0 1 8 8Zm-8-104c-19.85 0-36 14.36-36 32v4a4 4 0 0 0 8 0v-4c0-13.23 12.56-24 28-24s28 10.77 28 24s-12.56 24-28 24a4 4 0 0 0-4 4v8a4 4 0 0 0 8 0v-4.2c18-1.77 32-15.36 32-31.8c0-17.64-16.15-32-36-32Zm100 52A100 100 0 1 1 128 28a100.11 100.11 0 0 1 100 100Zm-8 0a92 92 0 1 0-92 92a92.1 92.1 0 0 0 92-92Z\"/>"
}, KS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"m226.83 117.17l-96-96a4 4 0 0 0-5.66 0l-96 96A4 4 0 0 0 32 124h44v28a4 4 0 0 0 4 4h96a4 4 0 0 0 4-4v-28h44a4 4 0 0 0 2.83-6.83ZM176 116a4 4 0 0 0-4 4v28H84v-28a4 4 0 0 0-4-4H41.66L128 29.66L214.34 116Zm4 100a4 4 0 0 1-4 4H80a4 4 0 0 1 0-8h96a4 4 0 0 1 4 4Zm0-32a4 4 0 0 1-4 4H80a4 4 0 0 1 0-8h96a4 4 0 0 1 4 4Z\"/>"
}, qS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"m226.83 117.17l-96-96a4 4 0 0 0-5.66 0l-96 96A4 4 0 0 0 32 124h44v84a12 12 0 0 0 12 12h80a12 12 0 0 0 12-12v-84h44a4 4 0 0 0 2.83-6.83ZM176 116a4 4 0 0 0-4 4v88a4 4 0 0 1-4 4H88a4 4 0 0 1-4-4v-88a4 4 0 0 0-4-4H41.66L128 29.66L214.34 116Z\"/>"
}, JS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M220 160a4 4 0 0 1-4 4H40a4 4 0 0 1 0-8h176a4 4 0 0 1 4 4ZM40 100h176a4 4 0 0 0 0-8H40a4 4 0 0 0 0 8Z\"/>"
}, YS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M227.7 134.47A4 4 0 0 0 224 132h-44V48a12 12 0 0 0-12-12H88a12 12 0 0 0-12 12v84H32a4 4 0 0 0-2.83 6.83l96 96a4 4 0 0 0 5.66 0l96-96a4 4 0 0 0 .87-4.36ZM128 226.34L41.66 140H80a4 4 0 0 0 4-4V48a4 4 0 0 1 4-4h80a4 4 0 0 1 4 4v88a4 4 0 0 0 4 4h38.34Z\"/>"
}, XS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M136 128a8 8 0 1 1-8-8a8 8 0 0 1 8 8Zm-76-8a8 8 0 1 0 8 8a8 8 0 0 0-8-8Zm136 0a8 8 0 1 0 8 8a8 8 0 0 0-8-8Z\"/>"
}, ZS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M227.46 214c-16.52-28.56-43-48.06-73.68-55.09a68 68 0 1 0-51.56 0c-30.64 7-57.16 26.53-73.68 55.09a4 4 0 0 0 6.92 4C55 184.19 89.62 164 128 164s73 20.19 92.54 54a4 4 0 0 0 3.46 2a3.93 3.93 0 0 0 2-.54a4 4 0 0 0 1.46-5.46ZM68 96a60 60 0 1 1 60 60a60.07 60.07 0 0 1-60-60Z\"/>"
}, QS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M128 28a100 100 0 1 0 100 100A100.11 100.11 0 0 0 128 28ZM68.87 198.42a68 68 0 0 1 118.26 0a91.8 91.8 0 0 1-118.26 0Zm124.3-5.55a75.61 75.61 0 0 0-44.51-34a44 44 0 1 0-41.32 0a75.61 75.61 0 0 0-44.51 34a92 92 0 1 1 130.34 0ZM128 156a36 36 0 1 1 36-36a36 36 0 0 1-36 36Z\"/>"
}, $S = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"m240.49 138.83l-99.32-99.32a11.93 11.93 0 0 0-8.48-3.51H40a4 4 0 0 0-4 4v92.69a11.93 11.93 0 0 0 3.51 8.48l99.32 99.32a12 12 0 0 0 17 0l84.69-84.69a12 12 0 0 0 0-17Zm-5.66 11.31l-84.69 84.69a4 4 0 0 1-5.65 0l-99.32-99.32a4 4 0 0 1-1.17-2.82V44h88.69a4 4 0 0 1 2.82 1.17l99.32 99.32a4 4 0 0 1 0 5.65ZM92 84a8 8 0 1 1-8-8a8 8 0 0 1 8 8Z\"/>"
}, eC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M227.38 53.86A4 4 0 0 0 224 52H32a4 4 0 0 0-2.7 7l45 41.29l-45.24 49A4 4 0 0 0 32 156h140l-31.56 66.28a4 4 0 0 0 1.89 5.33a3.92 3.92 0 0 0 1.67.39a4 4 0 0 0 3.61-2.28l80-168a4 4 0 0 0-.23-3.86ZM175.76 148H41.14l41.8-45.29a4 4 0 0 0-.24-5.66L42.28 60h175.39Z\"/>"
}, tC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M194.83 189.18a4 4 0 0 1 0 5.65c-1 1-25.65 25.17-66.83 25.17c-23.93 0-47.35-10.05-67.73-29.08a146.39 146.39 0 0 1-16.27-18V208a4 4 0 0 1-8 0v-48a4 4 0 0 1 4-4h48a4 4 0 0 1 0 8H47.41c10 14.06 38.39 48 80.59 48c37.75 0 60.95-22.6 61.18-22.83a4 4 0 0 1 5.65.01ZM216 44a4 4 0 0 0-4 4v35.07a146.39 146.39 0 0 0-16.27-18C175.35 46.05 151.93 36 128 36c-41.18 0-65.8 24.14-66.83 25.17a4 4 0 0 0 5.65 5.66C67.05 66.6 90.25 44 128 44c42.2 0 70.63 33.94 80.59 48H168a4 4 0 0 0 0 8h48a4 4 0 0 0 4-4V48a4 4 0 0 0-4-4Z\"/>"
}, nC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M204.23 83.5A107.37 107.37 0 0 0 127.62 52C68.28 52.21 20 101.16 20 161.13V184a12 12 0 0 0 12 12h192a12 12 0 0 0 12-12v-24a107.25 107.25 0 0 0-31.77-76.5ZM228 184a4 4 0 0 1-4 4H111.85l59.38-81.65a4 4 0 1 0-6.46-4.7L102 188H32a4 4 0 0 1-4-4v-22.87a103.42 103.42 0 0 1 .84-13.13H56a4 4 0 0 0 0-8H30.21C39.59 95.66 77.84 61.93 124 60.09V88a4 4 0 0 0 8 0V60.08A100.08 100.08 0 0 1 226 140h-26a4 4 0 0 0 0 8h27.29a101.6 101.6 0 0 1 .71 12Z\"/>"
}, rC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M208 36h-28V24a4 4 0 0 0-8 0v12H84V24a4 4 0 0 0-8 0v12H48a12 12 0 0 0-12 12v160a12 12 0 0 0 12 12h160a12 12 0 0 0 12-12V48a12 12 0 0 0-12-12ZM48 44h28v12a4 4 0 0 0 8 0V44h88v12a4 4 0 0 0 8 0V44h28a4 4 0 0 1 4 4v36H44V48a4 4 0 0 1 4-4Zm160 168H48a4 4 0 0 1-4-4V92h168v116a4 4 0 0 1-4 4Zm-100-92v64a4 4 0 0 1-8 0v-57.53l-10.21 5.11a4 4 0 0 1-3.58-7.16l16-8A4 4 0 0 1 108 120Zm60 28l-24 32h24a4 4 0 0 1 0 8h-32a4 4 0 0 1-3.2-6.4l28.78-38.37A11.88 11.88 0 0 0 164 136a12 12 0 0 0-22.4-6a4 4 0 0 1-6.92-4A20 20 0 0 1 172 136a19.79 19.79 0 0 1-4 12Z\"/>"
}, iC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M128 28a100 100 0 0 0-87.47 148.5l-11.9 35.69a12 12 0 0 0 15.18 15.18l35.69-11.9A100 100 0 1 0 128 28Zm0 192a92 92 0 0 1-46.07-12.35a4.05 4.05 0 0 0-2-.54a3.93 3.93 0 0 0-1.27.21l-37.38 12.46a4 4 0 0 1-5.06-5.06l12.46-37.38a4 4 0 0 0-.33-3.27A92 92 0 1 1 128 220Z\"/>"
}, aC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M206.83 125.17a4 4 0 0 1 0 5.66l-82.06 82a52 52 0 0 1-73.54-73.55l99.29-100.73a36 36 0 1 1 50.94 50.9l-99.3 100.69a20 20 0 1 1-28.3-28.27l83.29-84.68a4 4 0 1 1 5.7 5.61l-83.31 84.7a12 12 0 1 0 16.95 17l99.29-100.69a28 28 0 1 0-39.58-39.63L56.91 144.87a44 44 0 1 0 62.21 62.26l82-82a4 4 0 0 1 5.71.04Z\"/>"
}, oC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M218.35 178c-5.77-10-14.35-37.87-14.35-74a76 76 0 1 0-152 0c0 36.13-8.59 64-14.36 73.95A12 12 0 0 0 48 196h44.23a36 36 0 0 0 71.54 0H208a12 12 0 0 0 10.35-18ZM128 220a28 28 0 0 1-27.71-24h55.42A28 28 0 0 1 128 220Zm83.45-34a3.91 3.91 0 0 1-3.44 2H48a3.91 3.91 0 0 1-3.44-2a4 4 0 0 1 0-4C52 169.17 60 139.32 60 104a68 68 0 1 1 136 0c0 35.31 8 65.17 15.44 78a4 4 0 0 1 .01 4Z\"/>"
}, sC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M134.71 189.19a4 4 0 0 1 0 5.66l-9.94 9.94a52 52 0 0 1-73.56-73.56l24.12-24.12a52 52 0 0 1 71.32-2.1a4 4 0 1 1-5.32 6A44 44 0 0 0 81 112.77l-24.13 24.12a44 44 0 0 0 62.24 62.24l9.94-9.94a4 4 0 0 1 5.66 0Zm70.08-138a52.07 52.07 0 0 0-73.56 0l-9.94 9.94a4 4 0 1 0 5.71 5.68l9.94-9.94a44 44 0 0 1 62.24 62.24L175 143.23a44 44 0 0 1-60.33 1.77a4 4 0 1 0-5.32 6a52 52 0 0 0 71.32-2.1l24.12-24.12a52.07 52.07 0 0 0 0-73.57Z\"/>"
}, cC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M193.46 62.54a36.06 36.06 0 0 0-50.92 0l-11.65 12.22a4 4 0 0 1-5.78-5.52L136.82 57a44 44 0 1 1 62.29 62.15l-12.35 11.78a4 4 0 1 1-5.52-5.78l12.28-11.72a36 36 0 0 0-.06-50.89Zm-68.35 118.7l-11.65 12.22a36 36 0 0 1-51-50.85l12.28-11.72a4 4 0 0 0-5.52-5.78l-12.33 11.78A44 44 0 1 0 119.18 199l11.71-12.28a4 4 0 1 0-5.78-5.52ZM208 156h-24a4 4 0 0 0 0 8h24a4 4 0 0 0 0-8ZM48 100h24a4 4 0 0 0 0-8H48a4 4 0 0 0 0 8Zm112 80a4 4 0 0 0-4 4v24a4 4 0 0 0 8 0v-24a4 4 0 0 0-4-4ZM96 76a4 4 0 0 0 4-4V48a4 4 0 0 0-8 0v24a4 4 0 0 0 4 4Z\"/>"
}, lC = "Critical / blocking — act immediately", uC = "High urgency — act this shift", dC = "Neutral / inactive metadata", fC = "Low / informational", pC = "Open / actionable / linked", mC = "Triage & new scope (classify)", hC = "In flight — actively changing", gC = "Under review / large initiative", _C = "Resolved / value delivered", X = {
	critical: {
		key: "critical",
		name: "Critical",
		group: "severity",
		color: "#e11d48",
		meaning: lC,
		description: "Service down or data loss. Page on-call now."
	},
	high: {
		key: "high",
		name: "High",
		group: "severity",
		color: "#ea580c",
		meaning: uC,
		description: "Major degradation; needs attention this shift."
	},
	medium: {
		key: "medium",
		name: "Medium",
		group: "severity",
		color: "#ca8a04",
		meaning: "Moderate — non-urgent attention",
		description: "Partial or non-urgent impact."
	},
	low: {
		key: "low",
		name: "Low",
		group: "severity",
		color: "#0ea5e9",
		meaning: fC,
		description: "Minor issue, no material impact."
	},
	trivial: {
		key: "trivial",
		name: "Trivial",
		group: "severity",
		color: "#6b7280",
		meaning: dC,
		description: "Cosmetic or informational only."
	},
	open: {
		key: "open",
		name: "Open",
		group: "status",
		color: "#3578e5",
		meaning: pC,
		description: "Filed and awaiting triage or pickup."
	},
	triage: {
		key: "triage",
		name: "Triage",
		group: "status",
		color: "#7c3aed",
		meaning: mC,
		description: "Being categorised, deduped, and prioritised."
	},
	in_progress: {
		key: "in_progress",
		name: "In progress",
		group: "status",
		color: "#d97706",
		meaning: hC,
		description: "Actively being worked."
	},
	review: {
		key: "review",
		name: "Plan review",
		group: "status",
		color: "#d97706",
		meaning: "Needs human decision",
		description: "Agent proposed a plan; awaiting human approval."
	},
	ask: {
		key: "ask",
		name: "Ask",
		group: "status",
		color: "#7c3aed",
		meaning: "Blocked on a question",
		description: "Agent is blocked on a question for a human."
	},
	in_review: {
		key: "in_review",
		name: "In review",
		group: "status",
		color: "#6366f1",
		meaning: gC,
		description: "Fix proposed; under review."
	},
	blocked: {
		key: "blocked",
		name: "Blocked",
		group: "status",
		color: "#e11d48",
		meaning: lC,
		description: "Waiting on a dependency or decision."
	},
	failed: {
		key: "failed",
		name: "Failed",
		group: "status",
		color: "#e11d48",
		meaning: lC,
		description: "The run errored before finishing."
	},
	resolved: {
		key: "resolved",
		name: "Resolved",
		group: "status",
		color: "#059669",
		meaning: _C,
		description: "Fixed and verified."
	},
	unverified: {
		key: "unverified",
		name: "Unverified",
		group: "status",
		color: "#ea580c",
		meaning: "Needs another look",
		description: "Implemented, but the definition of done was still failing when the run ran out of turns."
	},
	closed: {
		key: "closed",
		name: "Closed",
		group: "status",
		color: "#6b7280",
		meaning: dC,
		description: "Done and archived; no further action."
	},
	reopened: {
		key: "reopened",
		name: "Reopened",
		group: "status",
		color: "#d97706",
		meaning: hC,
		description: "Recurred or regressed; back in flow."
	},
	wont_fix: {
		key: "wont_fix",
		name: "Won't fix",
		group: "status",
		color: "#6b7280",
		meaning: dC,
		description: "Acknowledged but will not be addressed."
	},
	duplicate: {
		key: "duplicate",
		name: "Duplicate",
		group: "status",
		color: "#6b7280",
		meaning: dC,
		description: "Already tracked by another issue."
	},
	bug: {
		key: "bug",
		name: "Bug",
		group: "type",
		color: "#e11d48",
		meaning: lC,
		description: "Defect — something behaves incorrectly."
	},
	incident: {
		key: "incident",
		name: "Incident",
		group: "type",
		color: "#ea580c",
		meaning: uC,
		description: "Live operational event tied to on-call."
	},
	feature: {
		key: "feature",
		name: "Feature",
		group: "type",
		color: "#7c3aed",
		meaning: mC,
		description: "New capability or user-facing addition."
	},
	improvement: {
		key: "improvement",
		name: "Improvement",
		group: "type",
		color: "#0d9488",
		meaning: "Improvement / enhancement",
		description: "Enhancement to existing behaviour."
	},
	task: {
		key: "task",
		name: "Task",
		group: "type",
		color: "#3578e5",
		meaning: pC,
		description: "Discrete unit of work to complete."
	},
	story: {
		key: "story",
		name: "Story",
		group: "type",
		color: "#059669",
		meaning: _C,
		description: "User-facing increment of value."
	},
	epic: {
		key: "epic",
		name: "Epic",
		group: "type",
		color: "#6366f1",
		meaning: gC,
		description: "Large body of work spanning many issues."
	},
	sub_task: {
		key: "sub_task",
		name: "Sub-task",
		group: "type",
		color: "#6b7280",
		meaning: dC,
		description: "Child of a parent issue."
	},
	question: {
		key: "question",
		name: "Question",
		group: "type",
		color: "#0ea5e9",
		meaning: fC,
		description: "Support or clarification request."
	},
	urgent: {
		key: "urgent",
		name: "Urgent",
		group: "priority",
		color: "#e11d48",
		meaning: lC,
		description: "Drop everything; expedite."
	},
	p_high: {
		key: "p_high",
		name: "High",
		group: "priority",
		color: "#ea580c",
		meaning: uC,
		description: "Schedule ahead of normal work."
	},
	normal: {
		key: "normal",
		name: "Normal",
		group: "priority",
		color: "#0ea5e9",
		meaning: fC,
		description: "Default queue order."
	},
	p_low: {
		key: "p_low",
		name: "Low",
		group: "priority",
		color: "#6b7280",
		meaning: dC,
		description: "Pick up when capacity allows."
	},
	no_priority: {
		key: "no_priority",
		name: "No priority",
		group: "priority",
		color: "#6b7280",
		meaning: dC,
		description: "Not yet prioritised."
	},
	assignee: {
		key: "assignee",
		name: "Assignee",
		group: "meta",
		color: "#3578e5",
		meaning: pC,
		description: "Person responsible for the issue."
	},
	reporter: {
		key: "reporter",
		name: "Reporter",
		group: "meta",
		color: "#6b7280",
		meaning: dC,
		description: "Person who filed the issue."
	},
	label: {
		key: "label",
		name: "Label",
		group: "meta",
		color: "#6b7280",
		meaning: dC,
		description: "Free-form tag for filtering."
	},
	milestone: {
		key: "milestone",
		name: "Milestone",
		group: "meta",
		color: "#3578e5",
		meaning: pC,
		description: "Target release or goal."
	},
	sprint: {
		key: "sprint",
		name: "Sprint",
		group: "meta",
		color: "#3578e5",
		meaning: pC,
		description: "Iteration the issue is committed to."
	},
	estimate: {
		key: "estimate",
		name: "Estimate",
		group: "meta",
		color: "#6b7280",
		meaning: dC,
		description: "Story points or effort estimate."
	},
	due_date: {
		key: "due_date",
		name: "Due date",
		group: "meta",
		color: "#6b7280",
		meaning: dC,
		description: "When the issue is due."
	},
	comment: {
		key: "comment",
		name: "Comment",
		group: "meta",
		color: "#6b7280",
		meaning: dC,
		description: "Discussion thread on the issue."
	},
	attachment: {
		key: "attachment",
		name: "Attachment",
		group: "meta",
		color: "#6b7280",
		meaning: dC,
		description: "File or log attached to the issue."
	},
	watch: {
		key: "watch",
		name: "Watch",
		group: "meta",
		color: "#6b7280",
		meaning: dC,
		description: "Subscribe to issue updates."
	},
	linked: {
		key: "linked",
		name: "Linked",
		group: "meta",
		color: "#3578e5",
		meaning: pC,
		description: "Relates-to another issue."
	},
	blocks: {
		key: "blocks",
		name: "Blocks",
		group: "meta",
		color: "#e11d48",
		meaning: lC,
		description: "Blocks or is blocked by another issue."
	}
};
function Z(e, t, { spin: n = !1 } = {}) {
	return ({ color: r, className: i, ...a }) => {
		let o = [n && "animate-spin", i].filter(Boolean).join(" ");
		return /* @__PURE__ */ (0, z.jsx)(xS, {
			icon: e,
			color: r ?? t,
			...o && { className: o },
			...a
		});
	};
}
Z(SS, X.critical.color);
var vC = Z(CS, X.high.color), yC = Z(wS, X.medium.color), bC = Z(TS, X.low.color);
Z(ES, X.trivial.color);
var xC = Z(DS, X.open.color), SC = Z(OS, X.triage.color), CC = Z(kS, X.in_progress.color, { spin: !0 }), wC = Z(AS, X.review.color), TC = Z(GS, X.ask.color);
Z(AS, X.in_review.color), Z(jS, X.blocked.color);
var EC = Z(FS, X.failed.color), DC = Z(MS, X.resolved.color), OC = Z(TS, X.unverified.color), kC = Z(NS, X.closed.color);
Z(PS, X.reopened.color);
var AC = Z(FS, X.wont_fix.color);
Z(IS, X.duplicate.color), Z(LS, X.bug.color), Z(RS, X.incident.color), Z(zS, X.feature.color), Z(BS, X.improvement.color), Z(VS, X.task.color), Z(HS, X.story.color), Z(US, X.epic.color), Z(WS, X.sub_task.color), Z(GS, X.question.color), Z(KS, X.urgent.color), Z(qS, X.p_high.color), Z(JS, X.normal.color), Z(YS, X.p_low.color), Z(XS, X.no_priority.color), Z(ZS, X.assignee.color), Z(QS, X.reporter.color);
var jC = Z($S, X.label.color);
Z(eC, X.milestone.color), Z(tC, X.sprint.color), Z(nC, X.estimate.color);
var MC = Z(rC, X.due_date.color);
Z(iC, X.comment.color), Z(aC, X.attachment.color), Z(oC, X.watch.color), Z(sC, X.linked.color), Z(cC, X.blocks.color);
// src/components/todos/todoDensity.ts
var NC = [{
	value: "comfortable",
	label: "Comfortable",
	icon: Te
}, {
	value: "compact",
	label: "Compact",
	icon: pe
}], PC = "gavel.pr-ui.todoDensity.v1";
function FC() {
	return "comfortable";
}
function IC() {
	try {
		let e = localStorage.getItem(PC);
		return e === "compact" || e === "comfortable" ? e : FC();
	} catch {
		return FC();
	}
}
function LC(e) {
	try {
		localStorage.setItem(PC, e);
	} catch {}
}
// src/components/todos/todoLayout.ts
var RC = [{
	value: "split",
	label: "Split",
	icon: yn
}, {
	value: "full",
	label: "Full width",
	icon: ln
}], zC = "gavel.pr-ui.todoLayout.v1";
function BC() {
	return "split";
}
function VC() {
	try {
		let e = localStorage.getItem(zC);
		return e === "split" || e === "full" ? e : BC();
	} catch {
		return BC();
	}
}
function HC(e) {
	try {
		localStorage.setItem(zC, e);
	} catch {}
}
// src/useNow.ts
var UC = Date.now(), WC = /* @__PURE__ */ new Set(), GC = null, KC = !1;
function qC() {
	UC = Date.now();
	for (let e of WC) e();
}
function JC() {
	return typeof document < "u" && document.visibilityState === "hidden";
}
function YC() {
	GC !== null || WC.size === 0 || JC() || (GC = setInterval(qC, 1e3));
}
function XC() {
	GC !== null && (clearInterval(GC), GC = null);
}
function ZC() {
	KC || typeof document > "u" || (KC = !0, document.addEventListener("visibilitychange", () => {
		JC() ? XC() : (qC(), YC());
	}));
}
function QC(e) {
	return ZC(), WC.add(e), YC(), () => {
		WC.delete(e), WC.size === 0 && XC();
	};
}
function $C() {
	return UC;
}
function ew() {
	return (0, R.useSyncExternalStore)(QC, $C, $C);
}
// src/components/oneShotQueries.ts
var tw = 3e5;
async function nw(e, t) {
	let n = (await e.text().catch(() => "")).trim();
	if (n) {
		try {
			let e = JSON.parse(n);
			if (typeof e.error == "string" && e.error.trim()) return /* @__PURE__ */ Error(`${t}: ${e.error.trim()}`);
		} catch {
			return /* @__PURE__ */ Error(`${t}: ${n}`);
		}
		return /* @__PURE__ */ Error(`${t}: ${n}`);
	}
	return /* @__PURE__ */ Error(`${t} (${e.status})`);
}
async function rw(e, t, n) {
	let r;
	try {
		r = await fetch(e, { signal: t });
	} catch (e) {
		throw t.aborted ? e : Error(`${n}: ${e instanceof Error ? e.message : "request failed"}`, { cause: e });
	}
	if (!r.ok) throw await nw(r, n);
	try {
		return await r.json();
	} catch (e) {
		throw Error(`${n}: invalid JSON response`, { cause: e });
	}
}
function iw() {
	return (0, L.queryOptions)({
		queryKey: I.me(),
		queryFn: ({ signal: e }) => rw("/api/me", e, "Failed to load the signed-in user"),
		staleTime: tw
	});
}
var aw = "hidden-github-orgs", ow = "hidden-repo-owners";
function sw(e) {
	return (0, L.queryOptions)({
		queryKey: I.filter(e),
		queryFn: async ({ signal: t }) => {
			let n = `Failed to load the ${e} filter`, r = await rw(`/api/filters/${encodeURIComponent(e)}`, t, n);
			if (!Array.isArray(r?.values)) throw Error(`${n}: response omitted its values`);
			return r;
		},
		staleTime: tw
	});
}
function cw() {
	return (0, L.queryOptions)({
		queryKey: [...I.orgs(), { includeIgnored: !0 }],
		queryFn: ({ signal: e }) => rw("/api/orgs", e, "Failed to load organizations"),
		staleTime: tw
	});
}
function lw(e, t) {
	return (0, L.queryOptions)({
		queryKey: [
			"projects",
			e,
			"actions",
			"schema",
			t,
			2
		],
		queryFn: async ({ signal: n }) => {
			if (!t) throw Error(`Cannot load action options for ${e} without an action`);
			let r = await rw(`/api/projects/${encodeURIComponent(e)}/actions/schema?action=${t}`, n, `Failed to load ${t} options for ${e}`);
			if (r.schemaVersion !== 2) throw Error(`Unsupported ${t} options schema version ${r.schemaVersion}; reload the updated Gavel UI and server`);
			return r;
		},
		staleTime: tw
	});
}
function uw() {
	return (0, L.queryOptions)({
		queryKey: ["chat", "models"],
		queryFn: async ({ signal: e }) => {
			let t = await rw("/api/chat/models", e, "Failed to load AI models");
			if (!Array.isArray(t) || !t.length) throw Error("AI model catalog is empty or invalid");
			return t;
		},
		staleTime: tw
	});
}
function dw() {
	return (0, L.queryOptions)({
		queryKey: ["chat", "runtimes"],
		queryFn: async ({ signal: e }) => {
			let t = await rw("/api/chat/runtimes", e, "Failed to load AI runtimes");
			if (!Array.isArray(t) || !t.length || t.some((e) => !e?.modes?.length)) throw Error("AI runtime catalog is empty or invalid");
			return Kt(t);
		},
		staleTime: tw
	});
}
function fw(e) {
	return [
		"prs",
		"job-logs",
		e
	];
}
function pw(e, t, n, r = 100) {
	return (0, L.queryOptions)({
		queryKey: [
			...fw(e),
			t,
			n,
			r
		],
		queryFn: async ({ signal: i }) => {
			let a = await rw(`/api/prs/job-logs?repo=${encodeURIComponent(e)}&runId=${t}&jobId=${n}&tail=${r}`, i, `Failed to load logs for job ${n}`);
			if (a.error) throw Error(`Failed to load logs for job ${n}: ${a.error}`);
			return a;
		},
		staleTime: tw
	});
}
function mw(e, t) {
	return (0, L.queryOptions)({
		queryKey: [
			"settings",
			"prompt-detail",
			e,
			t
		],
		queryFn: ({ signal: n }) => rw(`/api/settings/prompts/${encodeURIComponent(e)}?${t}`, n, `Failed to load prompt ${e}`),
		staleTime: tw
	});
}
function hw(e, t) {
	return _w([
		"prs",
		"commit-diff",
		e,
		t
	], `/api/prs/commits/diff?repo=${encodeURIComponent(e)}&sha=${encodeURIComponent(t)}`, `Failed to load diff for commit ${t}`);
}
function gw(e, t, n) {
	return _w([
		"prs",
		"file-diff",
		e,
		t,
		n
	], `/api/prs/files/diff?repo=${encodeURIComponent(e)}&number=${t}&path=${encodeURIComponent(n)}`, `Failed to load diff for ${n}`);
}
function _w(e, t, n) {
	return (0, L.queryOptions)({
		queryKey: e,
		queryFn: async ({ signal: e }) => {
			let r = await rw(t, e, n);
			if (r.error) throw Error(`${n}: ${r.error}`);
			return {
				diff: r.diff || "",
				truncated: !!r.truncated,
				binary: !!r.binary
			};
		},
		staleTime: tw
	});
}
// src/clipboard.ts
async function vw(e) {
	if (navigator.clipboard?.writeText) try {
		await navigator.clipboard.writeText(e);
		return;
	} catch {}
	let t = document.createElement("textarea");
	t.value = e, t.style.position = "fixed", t.style.opacity = "0", document.body.appendChild(t), t.focus(), t.select();
	let n = !1;
	try {
		n = document.execCommand("copy");
	} finally {
		document.body.removeChild(t);
	}
	if (!n) throw Error("Browser rejected the copy request");
}
// src/components/todos/SessionErrorDetails.tsx
async function yw(e, t) {
	let n = `HTTP ${e.status}${e.statusText ? ` ${e.statusText}` : ""}`, r = (await e.text()).trim();
	if (!r) return `${t} (${n})`;
	try {
		let e = JSON.parse(r);
		if (e && typeof e == "object" && !Array.isArray(e)) {
			let i = e, a = typeof i.error == "string" && i.error.trim() ? i.error.trim() : r;
			return Object.keys(i).length === 1 && typeof i.error == "string" ? `${t} (${n})\n${a}` : `${t} (${n})\n${a}\n\nResponse body:\n${JSON.stringify(e, null, 2)}`;
		}
	} catch {
		return `${t} (${n})\n${r}`;
	}
	return `${t} (${n})\n${r}`;
}
function bw(e) {
	return e.flatMap(({ source: e, message: t }, n) => [
		...n > 0 ? [""] : [],
		e,
		t
	]).join("\n");
}
function xw({ errors: e }) {
	let [t, n] = (0, R.useState)(!1), [r, i] = (0, R.useState)("idle"), a = (0, R.useMemo)(() => bw(e), [e]), o = t ? je : st;
	if ((0, R.useEffect)(() => {
		if (r === "idle") return;
		let e = window.setTimeout(() => i("idle"), 1800);
		return () => window.clearTimeout(e);
	}, [r]), e.length === 0) return null;
	async function s() {
		try {
			await vw(a), i("copied");
		} catch {
			i("error");
		}
	}
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		role: "alert",
		className: "shrink-0 border-b border-red-500/25 bg-red-500/10 px-3 py-2 text-xs text-red-700 dark:text-red-300",
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex min-w-0 items-center gap-2",
			children: [
				/* @__PURE__ */ (0, z.jsx)(Nn, { className: "shrink-0 text-sm" }),
				/* @__PURE__ */ (0, z.jsx)("span", {
					className: "min-w-0 flex-1 font-medium",
					children: e.length === 1 ? "Session error" : `${e.length} session errors`
				}),
				/* @__PURE__ */ (0, z.jsxs)(N, {
					variant: "ghost",
					type: "button",
					onClick: () => n((e) => !e),
					"aria-expanded": t,
					"aria-label": t ? "Hide details" : "Show details",
					className: "inline-flex h-8 items-center gap-1 px-2 text-[11px] text-red-700 hover:bg-red-500/10 dark:text-red-300",
					children: [/* @__PURE__ */ (0, z.jsx)(o, { className: "text-[10px]" }), t ? "Hide details" : "Show details"]
				})
			]
		}), t && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "mt-2 rounded border border-red-500/20 bg-background/80 p-2 text-foreground",
			children: [/* @__PURE__ */ (0, z.jsx)("div", {
				className: "mb-1.5 flex items-center justify-end",
				children: /* @__PURE__ */ (0, z.jsxs)(N, {
					variant: "ghost",
					type: "button",
					onClick: s,
					"aria-label": "Copy error details",
					className: "inline-flex h-8 items-center gap-1.5 px-2 text-[11px]",
					children: [r === "copied" ? /* @__PURE__ */ (0, z.jsx)(dt, { className: "text-emerald-600" }) : /* @__PURE__ */ (0, z.jsx)(at, {}), r === "copied" ? "Copied" : r === "error" ? "Copy failed" : "Copy details"]
				})
			}), /* @__PURE__ */ (0, z.jsx)("pre", {
				className: "max-h-56 overflow-auto whitespace-pre-wrap break-words font-mono text-[11px] leading-relaxed",
				children: a
			})]
		})]
	});
}
// src/components/todos/todoQueries.ts
function Sw(e) {
	return e.trim();
}
function Cw(e) {
	let t = new URLSearchParams();
	return Sw(e) && t.set("dir", Sw(e)), t;
}
async function ww(e, t, n) {
	try {
		return await fetch(e, { signal: t });
	} catch (e) {
		throw t?.aborted ? e : Error(`${n}\n${e instanceof Error ? e.message : String(e)}`, { cause: e });
	}
}
var Tw = "hidden-projects", Q = {
	list: (e) => [
		"todos",
		"list",
		{ dir: Sw(e) }
	],
	workspaceList: (e) => [
		"todos",
		"list",
		{ exclude: e }
	],
	item: (e, t) => [
		"todos",
		"item",
		{
			dir: Sw(e),
			ref: t
		}
	],
	globalItem: (e) => [
		"todos",
		"item",
		"global",
		{ ref: e }
	],
	launch: (e, t) => [
		"todos",
		"launch",
		{
			dir: Sw(e),
			ref: t
		}
	],
	sessionStats: (e, t) => [
		"todos",
		"session",
		"stats",
		{
			dir: Sw(e),
			sessionId: t
		}
	],
	sessionDetail: (e, t) => [
		"todos",
		"session",
		"detail",
		{
			dir: Sw(e),
			ref: t
		}
	],
	captainSession: (e) => [
		"captain",
		"session",
		{ src: e }
	],
	plan: (e, t) => [
		"todos",
		"session",
		"plan",
		{
			dir: Sw(e),
			ref: t
		}
	],
	commitFiles: (e, t, n = "") => [
		"todos",
		"commits",
		"files",
		{
			dir: Sw(e),
			hash: t,
			base: n
		}
	],
	landPlan: (e, t) => [
		"todos",
		"land",
		"plan",
		{
			dir: Sw(e),
			ref: t
		}
	],
	commitDiff: (e, t, n, r) => [
		"todos",
		"commits",
		"diff",
		{
			dir: Sw(e),
			hash: t,
			base: n,
			file: r
		}
	],
	verificationSchema: () => [
		"todos",
		"verification",
		"schema"
	],
	cmuxSurface: (e, t) => [
		"todos",
		"session",
		"cmux",
		{
			dir: Sw(e),
			agent: t ?? ""
		}
	]
};
async function Ew(e, t, n) {
	let r = await ww(e, t, n);
	if (!r.ok) throw await nw(r, n);
	try {
		return await r.json();
	} catch (e) {
		throw Error(`${n}: invalid JSON response`, { cause: e });
	}
}
function Dw(e) {
	return (0, L.queryOptions)({
		queryKey: Q.list(e),
		queryFn: ({ signal: t }) => Ew(`/api/todos?${OD(e)}`, t, `Failed to load todos for ${Sw(e) || "the default workspace"}`),
		staleTime: Infinity
	});
}
function Ow(e = Tw) {
	return (0, L.queryOptions)({
		queryKey: Q.workspaceList(e),
		queryFn: async ({ signal: t }) => {
			let n = "Failed to load todos", r = await Ew(`/api/todos?exclude=${encodeURIComponent(e)}`, t, n);
			if (!r?.counts || !Array.isArray(r.items)) throw Error(`${n}: response omitted counts or items`);
			let i = r.items.find((e) => !e.dir?.trim());
			if (i) throw Error(`${n}: todo ${i.ref} omitted its workspace directory`);
			return r;
		},
		staleTime: Infinity
	});
}
function kw(e, t) {
	return Promise.all([e.invalidateQueries({
		queryKey: Q.list(t),
		exact: !0
	}), e.invalidateQueries({
		queryKey: Q.workspaceList(Tw),
		exact: !0
	})]);
}
function Aw(e, t) {
	return (0, L.queryOptions)({
		queryKey: Q.item(e, t),
		queryFn: ({ signal: n }) => {
			let r = Cw(e);
			return r.set("ref", t), Ew(`/api/todos/item?${r.toString()}`, n, `Failed to load todo ${t}`);
		},
		staleTime: Infinity,
		refetchInterval: !1,
		refetchIntervalInBackground: !1
	});
}
function jw(e) {
	return (0, L.queryOptions)({
		queryKey: Q.globalItem(e),
		queryFn: async ({ signal: t }) => {
			let n = await Ew(`/api/todos/item?${new URLSearchParams({ ref: e }).toString()}`, t, `Failed to resolve todo ${e}`);
			if (!n.ref?.trim()) throw Error(`Failed to resolve todo ${e}: response omitted its canonical reference`);
			if (!n.cwd?.trim() && !n.dir?.trim()) throw Error(`Failed to resolve todo ${e}: response omitted its workspace directory`);
			return n;
		},
		staleTime: Infinity
	});
}
function Mw(e, t, n) {
	e.setQueryData(Q.item(t, n.ref), n), e.setQueryData(Q.list(t), (e) => e && {
		...e,
		items: e.items.map((e) => e.ref === n.ref ? n : e)
	}), e.setQueryData(Q.workspaceList(Tw), (e) => e && {
		...e,
		items: e.items.map((e) => e.ref === n.ref && e.dir === t.trim() ? {
			...n,
			dir: e.dir
		} : e)
	});
}
async function Nw(e, t, n) {
	let r = Cw(e);
	r.set("sessionId", t);
	let i = await ww(`/api/todos/session/stats?${r.toString()}`, n, "Session stats request failed");
	if (!i.ok) throw Error(await yw(i, "Session stats request failed"));
	return i.json();
}
function Pw({ dir: e, sessionId: t }) {
	return (0, L.queryOptions)({
		queryKey: Q.sessionStats(e, t),
		queryFn: ({ signal: n }) => Nw(e, t, n),
		staleTime: Infinity,
		refetchInterval: !1
	});
}
async function Fw(e, t, n) {
	let r = new URLSearchParams();
	e.trim() && r.set("dir", e.trim()), r.set("ref", t);
	let i = await ww(`/api/todos/session/detail?${r.toString()}`, n, "Session detail request failed");
	if (!i.ok) throw Error(await yw(i, "Session detail request failed"));
	let a = await i.json().catch((e) => {
		throw Error("Session detail request failed: invalid JSON response", { cause: e });
	});
	if (!Array.isArray(a?.attempts)) throw Error(`Session detail request failed: response has no attempts list: ${JSON.stringify(a).slice(0, 200)}`);
	return a;
}
function Iw(e, t) {
	return (0, L.queryOptions)({
		queryKey: Q.sessionDetail(e, t),
		queryFn: ({ signal: n }) => Fw(e, t, n),
		staleTime: Infinity,
		refetchInterval: !1
	});
}
// src/components/todos/todoMutations.ts
function Lw(e) {
	return e.trim() || "the default workspace";
}
async function Rw(e, t, n) {
	let r;
	try {
		r = await fetch(e, t);
	} catch (e) {
		throw t.signal?.aborted ? e : Error(`${n}: ${e instanceof Error ? e.message : "request failed"}`, { cause: e });
	}
	if (!r.ok) throw await Bw(r, n);
	if (r.status !== 204) try {
		return await r.json();
	} catch (e) {
		throw Error(`${n}: invalid JSON response`, { cause: e });
	}
}
var zw = class extends Error {
	status;
	constructor(e, t) {
		super(e), this.status = t, this.name = "TodoMutationError";
	}
};
async function Bw(e, t) {
	let n = await (typeof e.clone == "function" ? e.clone() : e).json().catch(() => null);
	for (let r of [n?.error, n?.message]) if (typeof r == "string" && r.trim()) return new zw(`${t}: ${r.trim()}`, e.status);
	let r = typeof e.text == "function" ? (await e.text().catch(() => "")).trim() : "";
	return new zw(r ? `${t}: ${r}` : `${t} (${e.status})`, e.status);
}
async function Vw(e) {
	try {
		return {
			status: "success",
			value: await e()
		};
	} catch (e) {
		return e instanceof zw && e.status < 500 ? {
			status: "rejected",
			error: e.message
		} : {
			status: "unknown",
			error: e instanceof Error ? e.message : "Could not create todo"
		};
	}
}
async function Hw(e, t) {
	await kw(e, t);
}
async function Uw(e, t, n) {
	Mw(e, t, n), await Hw(e, t);
}
async function Ww(e, t, n) {
	await Promise.all([e.invalidateQueries({
		queryKey: Q.item(t, n),
		exact: !0
	}), Hw(e, t)]);
}
async function Gw(e, t, n) {
	let r = [
		Uw(e, t, n),
		e.invalidateQueries({
			queryKey: Q.plan(t, n.ref),
			exact: !0
		}),
		e.invalidateQueries({ predicate: (e) => {
			if (e.queryKey[0] !== "todos" || e.queryKey[1] !== "session" || e.queryKey[2] !== "detail") return !1;
			let r = e.queryKey[3];
			return typeof r == "object" && !!r && "dir" in r && "ref" in r && r.dir === t.trim() && r.ref === n.ref;
		} })
	];
	n.sessionId && r.push(e.invalidateQueries({
		queryKey: Q.sessionStats(t, n.sessionId),
		exact: !0
	})), await Promise.all(r);
}
function Kw(e, t, n) {
	let r = Q.item(t, n.ref), i = Q.list(t), a = e.getQueryData(r), o = e.getQueryData(i), s = Q.workspaceList(Tw), c = e.getQueryData(s);
	return Mw(e, t, n), () => {
		a === void 0 ? e.removeQueries({
			queryKey: r,
			exact: !0
		}) : e.setQueryData(r, a), o === void 0 ? e.removeQueries({
			queryKey: i,
			exact: !0
		}) : e.setQueryData(i, o), c === void 0 ? e.removeQueries({
			queryKey: s,
			exact: !0
		}) : e.setQueryData(s, c);
	};
}
async function qw(e, t, n) {
	e.removeQueries({
		queryKey: Q.item(t, n),
		exact: !0
	}), await Hw(e, t);
}
function Jw(e, t = `Failed to create todo in ${Lw(e)}`) {
	let n = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: [
			"todos",
			"create",
			{ dir: e.trim() }
		],
		mutationFn: ({ body: n, headers: r }) => Rw(`/api/todos/new?${OD(e)}`, {
			method: "POST",
			body: n,
			headers: r
		}, t),
		onSuccess: async ({ todo: r }) => {
			if (!r?.ref) throw Error(`${t}: response did not include the created todo`);
			n.setQueryData(Q.item(e, r.ref), r), await Hw(n, e);
		}
	});
}
function Yw(e, t = "Failed to update todo") {
	let n = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: [
			"todos",
			"update",
			{ dir: e.trim() }
		],
		mutationFn: ({ body: n, headers: r }) => Rw(`/api/todos/item?${OD(e)}`, {
			method: "PATCH",
			body: n,
			headers: r
		}, t),
		onSuccess: (t) => Uw(n, e, t)
	});
}
function Xw(e) {
	let t = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: [
			"todos",
			"archive",
			{ dir: e.trim() }
		],
		mutationFn: ({ ref: t, children: n }) => {
			let r = new URLSearchParams(OD(e));
			return r.set("ref", t), n && r.set("children", n), Rw(`/api/todos/item?${r.toString()}`, { method: "DELETE" }, `Failed to archive todo ${t}`);
		},
		onSuccess: (n, { ref: r }) => qw(t, e, r)
	});
}
function Zw(e, t) {
	let n = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: [
			"todos",
			"verification",
			"run",
			{
				dir: e.trim(),
				ref: t
			}
		],
		mutationFn: ({ ref: t, spec: n, presets: r, runtimeProfile: i, resume: a, force: o }) => Rw(`/api/todos/run?${OD(e)}`, {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({
				ref: t,
				step: "verify",
				presets: r,
				runtimeProfile: i,
				spec: n,
				resume: a,
				force: o
			})
		}, "Verification run failed"),
		onSuccess: async () => {
			await Ww(n, e, t), await n.invalidateQueries({ queryKey: Q.sessionDetail(e, t) });
		}
	});
}
function Qw(e, t, n) {
	let r = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: [
			"todos",
			"session",
			"stop",
			{
				dir: e.trim(),
				ref: t
			}
		],
		mutationFn: (n) => Rw(`/api/todos/session/stop?${OD(e)}`, {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({
				ref: t,
				promptRunId: n
			})
		}, "Could not stop the attempt"),
		onSuccess: async () => {
			await Promise.all([
				Hw(r, e),
				r.invalidateQueries({ queryKey: Q.sessionStats(e, n ?? "") }),
				r.invalidateQueries({ queryKey: Q.sessionDetail(e, t) })
			]);
		}
	});
}
function $w(e, t) {
	let n = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: [
			"todos",
			"land",
			{
				dir: e.trim(),
				ref: t
			}
		],
		mutationFn: ({ via: n, draft: r, title: i, leaveOut: a }) => Rw("/api/todos/land", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({
				ref: t,
				dir: e,
				via: n,
				...n === "pr" ? { draft: !!r } : {},
				...i ? { title: i } : {},
				...a?.length ? { leaveOut: a } : {}
			})
		}, n === "merge" ? `Could not merge the run of todo ${t}` : `Could not open a PR for the run of todo ${t}`),
		onSettled: () => Promise.all([
			Ww(n, e, t),
			n.invalidateQueries({ queryKey: Q.sessionDetail(e, t) }),
			n.invalidateQueries({ queryKey: Q.landPlan(e, t) }),
			n.invalidateQueries({ queryKey: I.todoPRLinks(e, t) }),
			n.invalidateQueries({ queryKey: I.projectGitSummary() }),
			n.invalidateQueries({ predicate: (e) => tn(e.queryKey) })
		])
	});
}
function eT(e, t) {
	let n = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: [
			"todos",
			"pr",
			"remove-files",
			{
				dir: e.trim(),
				ref: t
			}
		],
		mutationFn: (n) => Rw("/api/todos/pr/remove-files", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({
				ref: t,
				dir: e,
				paths: n
			})
		}, `Could not remove files from the pull request of todo ${t}`),
		onSettled: () => n.invalidateQueries({ queryKey: Q.landPlan(e, t) })
	});
}
function tT(e) {
	let t = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: [
			"todos",
			"github",
			"push",
			{ dir: e.trim() }
		],
		mutationFn: ({ ref: t, force: n, update: r, issue: i }) => Rw("/api/todos/github", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({
				ref: t,
				dir: e,
				force: n,
				update: r,
				issue: i
			})
		}, r || i ? `Failed to update todo ${t} on GitHub` : `Failed to push todo ${t} to GitHub`),
		onSuccess: async ({ todo: n }) => {
			await Uw(t, e, n);
		}
	});
}
function nT() {
	let e = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: ["todos", "transfer"],
		mutationFn: ({ ref: e, fromDir: t, toDir: n }) => Rw("/api/todos/transfer", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({
				ref: e,
				fromDir: t,
				toDir: n
			})
		}, `Failed to move todo ${e} to ${Lw(n)}`),
		onSuccess: async ({ todo: t }, { ref: n, fromDir: r, toDir: i }) => {
			e.removeQueries({
				queryKey: Q.item(r, n),
				exact: !0
			}), e.setQueryData(Q.item(i, t.ref), t), await Promise.all([Hw(e, r), Hw(e, i)]);
		}
	});
}
// src/components/todos/VerificationFailureStatus.tsx
function rT({ stats: e, compact: t = !1, onOpen: n }) {
	if (e?.state !== "verification_failed") return null;
	if (!e.verification?.ran || e.verification.state !== "failed") throw Error("Verification failure status requires a failed verification report");
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		role: "status",
		title: e.verification.reason,
		className: `flex shrink-0 items-center gap-2 border-red-500/30 bg-red-500/10 text-xs text-red-700 [[data-theme=dark]_&]:text-red-400 ${t ? "rounded border px-1.5 py-0.5" : "border-b px-3 py-2"}`,
		children: [
			/* @__PURE__ */ (0, z.jsx)(Nn, { className: "shrink-0 text-sm" }),
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "min-w-0",
				children: [/* @__PURE__ */ (0, z.jsx)("span", {
					className: "font-medium",
					children: "Verification failed"
				}), !t && /* @__PURE__ */ (0, z.jsx)("p", {
					className: "mt-0.5",
					children: e.verification.reason
				})]
			}),
			n && /* @__PURE__ */ (0, z.jsx)(N, {
				variant: "ghost",
				size: "sm",
				type: "button",
				onClick: n,
				className: "ml-auto shrink-0 text-xs",
				children: "View verification"
			})
		]
	});
}
// src/hostedUI.ts
var iT = [
	"prs",
	"projects",
	"todos",
	"comments",
	"runs"
], aT = ["runs", "platform"];
function oT(e, t, n) {
	return t === "platform" ? e === "clerk" && n : t === "settings" ? e === "clerk" : e === "clerk" ? iT.includes(t) : !aT.includes(t);
}
function sT(e, t, n = !1) {
	return t.filter((t) => t !== "settings" && oT(e, t, n));
}
function cT(e, t) {
	return oT(e, t, !0) ? t : "prs";
}
function lT(e) {
	return e !== "clerk";
}
function uT(e) {
	return e !== "clerk";
}
function dT(e) {
	return e === "clerk";
}
function fT(e) {
	return e !== "clerk";
}
function pT(e) {
	return e === "clerk";
}
// src/components/todos/TodoSessionTimer.tsx
function mT({ dir: e, sessionId: t, active: n }) {
	let [r, i] = (0, R.useState)(() => Date.now()), a = n && !!t, o = (0, L.useQuery)({
		...Pw({
			dir: e,
			sessionId: t ?? ""
		}),
		enabled: a
	}), s = a && !o.error ? o.data ?? null : null;
	return (0, R.useEffect)(() => {
		a && o.dataUpdatedAt && i(Date.now());
	}, [a, o.dataUpdatedAt]), (0, R.useEffect)(() => {
		if (!s?.inProgress) return;
		let e = setInterval(() => i(Date.now()), 1e3);
		return () => clearInterval(e);
	}, [s?.inProgress]), {
		stats: s,
		elapsedMs: s ? s.inProgress ? s.durationMs + Math.max(0, r - o.dataUpdatedAt) : s.durationMs : 0,
		error: a && o.error ? o.error.message : ""
	};
}
function hT(e) {
	let t = Math.max(0, Math.floor(e / 1e3)), n = Math.floor(t / 3600), r = Math.floor(t % 3600 / 60), i = t % 60;
	return n > 0 ? `${n}h ${String(r).padStart(2, "0")}m` : r > 0 ? `${r}m ${String(i).padStart(2, "0")}s` : `${i}s`;
}
function gT(e) {
	return e >= 1e6 ? `${(e / 1e6).toFixed(1)}M` : e >= 1e3 ? `${(e / 1e3).toFixed(1)}k` : String(e);
}
function _T(e) {
	return e <= 0 ? "" : e < .01 ? "<$0.01" : `$${e.toFixed(2)}`;
}
function vT(e, t) {
	return [
		"Cmux",
		e?.trim(),
		t?.trim()
	].filter(Boolean).join(" ");
}
function yT(e, t, n) {
	let r = (0, L.useQuery)({
		queryKey: [...Q.cmuxSurface(e, n), t],
		queryFn: async ({ signal: r }) => {
			let i = new URLSearchParams(OD(e));
			return i.set("sessionId", t), n && i.set("agent", n), Qt({
				url: `/api/todos/session/cmux?${i.toString()}`,
				signal: r,
				context: "Cmux session request failed"
			});
		},
		staleTime: 5e3
	});
	return {
		surface: r.error ? null : r.data ?? null,
		loading: r.isFetching
	};
}
function bT(e) {
	return uT(en()) ? /* @__PURE__ */ (0, z.jsx)(xT, { ...e }) : null;
}
function xT({ dir: e, sessionId: t, agent: n, onResume: r, resumeDisabled: i, close: a }) {
	let { surface: s, loading: c } = yT(e, t, n), l = (0, L.useQueryClient)(), { toast: u } = wn(), d = (0, L.useMutation)({
		mutationKey: [
			"todos",
			"session",
			"focus",
			{
				dir: e.trim(),
				agent: n ?? ""
			}
		],
		mutationFn: () => {
			let r = new URLSearchParams(OD(e));
			return r.set("sessionId", t), n && r.set("agent", n), Rw(`/api/todos/session/focus?${r.toString()}`, { method: "POST" }, "Could not focus cmux session");
		},
		onSuccess: () => l.invalidateQueries({ queryKey: Q.cmuxSurface(e, n) }),
		onError: (e) => u({
			message: e.message,
			tone: "danger",
			durationMs: 0
		})
	}), f = s?.found === !1;
	return /* @__PURE__ */ (0, z.jsxs)("div", { children: [
		/* @__PURE__ */ (0, z.jsx)("div", {
			className: "px-2 pb-0.5 pt-1.5 text-[10px] font-semibold uppercase tracking-wide text-muted-foreground",
			children: "cmux"
		}),
		/* @__PURE__ */ (0, z.jsx)("div", {
			className: "px-2 pb-1 leading-tight text-muted-foreground",
			children: c ? /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "inline-flex items-center gap-1 text-[10px]",
				children: [/* @__PURE__ */ (0, z.jsx)(Nx, { className: "text-[10px]" }), " Locating cmux terminal…"]
			}) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
				/* @__PURE__ */ (0, z.jsx)("span", {
					className: "block font-mono text-[10px] text-foreground/80",
					children: vT(s?.workspace, s?.surface)
				}),
				/* @__PURE__ */ (0, z.jsxs)("span", {
					className: "block break-all font-mono text-[10px]",
					children: ["for session: ", t]
				}),
				f && /* @__PURE__ */ (0, z.jsx)("span", {
					className: "mt-0.5 block text-[10px] text-amber-600",
					children: s?.reason || "Terminal not found — resume to reopen"
				})
			] })
		}),
		/* @__PURE__ */ (0, z.jsx)(ST, {
			icon: k,
			label: "Focus in cmux",
			detail: f ? "Terminal closed" : "Bring the terminal to the front",
			disabled: d.isPending || f,
			onClick: () => {
				a(), d.mutate();
			}
		}),
		r && /* @__PURE__ */ (0, z.jsx)(ST, {
			icon: o,
			label: "Resume in cmux",
			detail: "Continue this session in a new cmux run",
			disabled: i,
			onClick: () => {
				a(), r();
			}
		})
	] });
}
function ST({ icon: e, label: t, detail: n, disabled: r, onClick: i }) {
	return /* @__PURE__ */ (0, z.jsxs)(N, {
		variant: "ghost",
		type: "button",
		disabled: r,
		onClick: i,
		className: "flex h-auto w-full items-start justify-start gap-2 rounded px-2 py-1.5 text-left hover:bg-muted disabled:opacity-50",
		children: [/* @__PURE__ */ (0, z.jsx)(e, { className: "mt-0.5 shrink-0 text-sm text-muted-foreground" }), /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "min-w-0 flex-1",
			children: [/* @__PURE__ */ (0, z.jsx)("span", {
				className: "block truncate font-medium text-foreground",
				children: t
			}), n && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "block truncate text-[10px] text-muted-foreground",
				children: n
			})]
		})]
	});
}
// src/components/todos/TodoPhaseCell.tsx
var CT = {
	plan: "Plan",
	triage: "Triage",
	run: "Run",
	verify: "Verify"
};
function wT(e) {
	return { label: CT[e] };
}
var TT = {
	pending: {
		icon: ne,
		className: "text-muted-foreground"
	},
	running: {
		icon: Nx,
		className: "text-blue-600 dark:text-blue-400"
	},
	waiting: {
		icon: te,
		className: "text-amber-600 dark:text-amber-400"
	},
	succeeded: {
		icon: it,
		className: "text-emerald-600 dark:text-emerald-400"
	},
	failed: {
		icon: Lt,
		className: "text-red-600 dark:text-red-400"
	},
	cancelled: {
		icon: Mn,
		className: "text-muted-foreground"
	}
};
function ET(e) {
	return e.state === "running" || e.state === "pending";
}
function DT(e) {
	return e.state === "failed" || e.state === "cancelled" || (e.progress?.failed ?? 0) > 0;
}
function OT(e, t) {
	if (ET(e) && e.started_at) {
		let n = Date.parse(e.started_at);
		if (!Number.isNaN(n)) return Math.max(0, t - n);
	}
	return e.duration_ms ?? 0;
}
function kT(e) {
	let t = e.progress;
	return t ? t.total > 1 ? `${t.done}/${t.total}` : (t.failed ?? 0) > 0 ? `${t.failed} failed` : "" : "";
}
function AT({ run: e }) {
	let t = ew();
	return /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: hT(OT(e, t)) });
}
function jT({ run: e }) {
	return /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: hT(e.duration_ms ?? 0) });
}
function MT({ todo: e, phase: t }) {
	let n = e.phases?.[t];
	if (!n) return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "text-muted-foreground/50",
		title: `${wT(t).label}: not started`,
		children: "—"
	});
	let r = TT[n.state] ?? TT.pending, i = DT(n) ? TT.failed.icon : r.icon, a = DT(n) ? TT.failed.className : r.className, o = kT(n), s = ET(n), c = s ? !!n.started_at : (n.duration_ms ?? 0) > 0;
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		className: `inline-flex items-center gap-1 whitespace-nowrap text-xs ${a}`,
		title: `${wT(t).label}: ${n.state}${o ? ` · ${o}` : ""}`,
		children: [
			/* @__PURE__ */ (0, z.jsx)(i, { className: "shrink-0 text-[11px]" }),
			o && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "tabular-nums",
				children: o
			}),
			c && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "tabular-nums text-muted-foreground",
				children: s ? /* @__PURE__ */ (0, z.jsx)(AT, { run: n }) : /* @__PURE__ */ (0, z.jsx)(jT, { run: n })
			})
		]
	});
}
function NT({ todo: e, phases: t }) {
	let n = t.map((t) => ({
		phase: t,
		run: e.phases?.[t]
	})).filter((e) => !!e.run);
	return n.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)("span", {
		className: "inline-flex shrink-0 items-center gap-1",
		children: n.map(({ phase: e, run: t }) => {
			let n = DT(t) ? TT.failed : TT[t.state] ?? TT.pending, r = n.icon;
			return /* @__PURE__ */ (0, z.jsx)(r, {
				className: `text-[11px] ${n.className}`,
				title: `${wT(e).label}: ${t.state}`
			}, e);
		})
	});
}
// src/components/todos/todoSort.ts
var PT = [
	{
		value: "priority",
		label: "Priority",
		icon: E
	},
	{
		value: "updated",
		label: "Updated",
		icon: Hn
	},
	{
		value: "created",
		label: "Created",
		icon: Ae
	},
	{
		value: "title",
		label: "Title",
		icon: pe
	}
], FT = "gavel.pr-ui.todoSort.v2", IT = {
	low: 0,
	medium: 1,
	high: 2
};
function LT() {
	return {
		column: "priority",
		dir: "desc"
	};
}
function RT(e) {
	if (!e || typeof e != "object") return !1;
	let t = e;
	return PT.some((e) => e.value === t.column) && (t.dir === "asc" || t.dir === "desc");
}
function zT() {
	try {
		let e = localStorage.getItem(FT);
		if (!e) return LT();
		let t = JSON.parse(e);
		return RT(t) ? t : LT();
	} catch {
		return LT();
	}
}
function BT(e) {
	try {
		localStorage.setItem(FT, JSON.stringify(e));
	} catch {}
}
function VT(e) {
	if (!e) return null;
	let t = Date.parse(e);
	return Number.isNaN(t) ? null : t;
}
function HT(e, t, n) {
	return e === t ? 0 : e === null ? 1 : t === null ? -1 : n === "asc" ? e - t : t - e;
}
function UT(e) {
	return (t, n) => {
		let r;
		switch (e.column) {
			case "created":
				r = HT(VT(t.created), VT(n.created), e.dir);
				break;
			case "updated":
				r = HT(VT(t.lastRun ?? t.created), VT(n.lastRun ?? n.created), e.dir);
				break;
			case "title":
				r = e.dir === "asc" ? t.title.localeCompare(n.title) : n.title.localeCompare(t.title);
				break;
			case "priority": r = HT(IT[t.priority] ?? IT.medium, IT[n.priority] ?? IT.medium, e.dir), r === 0 && (r = HT(VT(t.lastRun ?? t.created), VT(n.lastRun ?? n.created), e.dir));
		}
		return r || t.title.localeCompare(n.title);
	};
}
// src/components/todos/todoGroup.ts
var WT = [
	{
		value: "workspace",
		label: "Workspace",
		icon: ce
	},
	{
		value: "severity",
		label: "Severity",
		icon: E
	},
	{
		value: "age",
		label: "Age",
		icon: Hn
	},
	{
		value: "none",
		label: "None",
		icon: pe
	}
], GT = "gavel.pr-ui.todoGroupBy.v1";
function KT() {
	return "workspace";
}
function qT() {
	try {
		let e = localStorage.getItem(GT);
		return e === "workspace" || e === "severity" || e === "age" || e === "none" ? e : KT();
	} catch {
		return KT();
	}
}
function JT(e) {
	try {
		localStorage.setItem(GT, e);
	} catch {}
}
function YT(e) {
	let t = e.created ?? e.lastRun;
	if (!t) return null;
	let n = Date.parse(t);
	return Number.isNaN(n) ? null : n;
}
function XT(e, t) {
	let n = [];
	for (let r of e) for (let e of t[r.dir]?.items ?? []) n.push({
		todo: e,
		workspace: r
	});
	return n;
}
var ZT = [
	{
		key: "high",
		label: "High priority",
		tone: "text-red-600"
	},
	{
		key: "medium",
		label: "Medium priority",
		tone: "text-yellow-600"
	},
	{
		key: "low",
		label: "Low priority",
		tone: "text-green-600"
	}
];
function QT(e) {
	let t = e.todo.priority;
	return t === "high" || t === "low" ? t : "medium";
}
var $T = [
	{
		key: "today",
		label: "Today",
		maxDays: 1
	},
	{
		key: "week",
		label: "This week",
		maxDays: 7
	},
	{
		key: "month",
		label: "This month",
		maxDays: 30
	},
	{
		key: "older",
		label: "Older",
		maxDays: Infinity
	}
];
function eE(e) {
	if (!e.lastRun) return null;
	let t = Date.parse(e.lastRun);
	return Number.isNaN(t) ? null : t;
}
function tE(e, t) {
	let n = eE(e.todo);
	if (n === null) return "none";
	let r = (t - n) / 864e5;
	return ($T.find((e) => r < e.maxDays) ?? $T[$T.length - 1]).key;
}
function nE(e, t, n, r = LT()) {
	let i = UT(r);
	if (t === "none") return e.length === 0 ? [] : [{
		key: "all",
		label: "All todos",
		tone: "text-muted-foreground",
		entries: [...e].sort((e, t) => i(e.todo, t.todo))
	}];
	if (t === "severity") return ZT.map((t) => ({
		key: t.key,
		label: t.label,
		tone: t.tone,
		entries: e.filter((e) => QT(e) === t.key).sort((e, t) => i(e.todo, t.todo))
	})).filter((e) => e.entries.length > 0);
	let a = /* @__PURE__ */ new Map();
	for (let t of e) {
		let e = tE(t, n), r = a.get(e);
		r || (r = [], a.set(e, r)), r.push(t);
	}
	let o = [];
	for (let e of $T) {
		let t = a.get(e.key);
		t && (t.sort((e, t) => i(e.todo, t.todo)), o.push({
			key: e.key,
			label: e.label,
			tone: "text-muted-foreground",
			entries: t
		}));
	}
	let s = a.get("none");
	return s && o.push({
		key: "none",
		label: "No activity",
		tone: "text-muted-foreground",
		entries: s
	}), o;
}
// src/components/todos/todoTimeRange.ts
var rE = "gavel.pr-ui.todoTimeRange.v1", iE = {
	s: 1e3,
	m: 6e4,
	h: 36e5,
	d: 864e5,
	w: 6048e5,
	M: 2592e6,
	y: 31536e6
};
function aE(e, t) {
	let n = e.trim();
	if (n === "" || n === "now") return n === "now" ? t : null;
	let r = /^now([+-])(\d+)([smhdwMy])$/.exec(n);
	if (r) {
		let [, e, n, i] = r, a = Number(n) * iE[i];
		return e === "-" ? t - a : t + a;
	}
	let i = Date.parse(n);
	return Number.isNaN(i) ? null : i;
}
function oE(e, t) {
	return e ? {
		from: aE(e.from, t),
		to: aE(e.to, t)
	} : null;
}
function sE(e, t) {
	let n = YT(e);
	return !(n === null || t.from !== null && n < t.from || t.to !== null && n > t.to);
}
function cE() {
	try {
		let e = localStorage.getItem(rE);
		if (!e) return null;
		let t = JSON.parse(e);
		return t && typeof t.from == "string" && typeof t.to == "string" ? t : null;
	} catch {
		return null;
	}
}
function lE(e) {
	try {
		e ? localStorage.setItem(rE, JSON.stringify(e)) : localStorage.removeItem(rE);
	} catch {}
}
// src/components/todos/tagPalette.ts
var uE = [
	"slate",
	"red",
	"orange",
	"amber",
	"yellow",
	"lime",
	"green",
	"emerald",
	"teal",
	"cyan",
	"sky",
	"blue",
	"indigo",
	"violet",
	"purple",
	"fuchsia",
	"pink",
	"rose"
], dE = {
	slate: "bg-slate-100 text-slate-700 dark:bg-slate-500/15 dark:text-slate-300",
	red: "bg-red-100 text-red-700 dark:bg-red-500/15 dark:text-red-300",
	orange: "bg-orange-100 text-orange-700 dark:bg-orange-500/15 dark:text-orange-300",
	amber: "bg-amber-100 text-amber-800 dark:bg-amber-500/15 dark:text-amber-300",
	yellow: "bg-yellow-100 text-yellow-800 dark:bg-yellow-500/15 dark:text-yellow-300",
	lime: "bg-lime-100 text-lime-800 dark:bg-lime-500/15 dark:text-lime-300",
	green: "bg-green-100 text-green-700 dark:bg-green-500/15 dark:text-green-300",
	emerald: "bg-emerald-100 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300",
	teal: "bg-teal-100 text-teal-700 dark:bg-teal-500/15 dark:text-teal-300",
	cyan: "bg-cyan-100 text-cyan-700 dark:bg-cyan-500/15 dark:text-cyan-300",
	sky: "bg-sky-100 text-sky-700 dark:bg-sky-500/15 dark:text-sky-300",
	blue: "bg-blue-100 text-blue-700 dark:bg-blue-500/15 dark:text-blue-300",
	indigo: "bg-indigo-100 text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300",
	violet: "bg-violet-100 text-violet-700 dark:bg-violet-500/15 dark:text-violet-300",
	purple: "bg-purple-100 text-purple-700 dark:bg-purple-500/15 dark:text-purple-300",
	fuchsia: "bg-fuchsia-100 text-fuchsia-700 dark:bg-fuchsia-500/15 dark:text-fuchsia-300",
	pink: "bg-pink-100 text-pink-700 dark:bg-pink-500/15 dark:text-pink-300",
	rose: "bg-rose-100 text-rose-700 dark:bg-rose-500/15 dark:text-rose-300"
}, fE = {
	slate: "text-slate-600 dark:text-slate-400",
	red: "text-red-600 dark:text-red-400",
	orange: "text-orange-600 dark:text-orange-400",
	amber: "text-amber-700 dark:text-amber-400",
	yellow: "text-yellow-700 dark:text-yellow-400",
	lime: "text-lime-700 dark:text-lime-400",
	green: "text-green-600 dark:text-green-400",
	emerald: "text-emerald-600 dark:text-emerald-400",
	teal: "text-teal-600 dark:text-teal-400",
	cyan: "text-cyan-600 dark:text-cyan-400",
	sky: "text-sky-600 dark:text-sky-400",
	blue: "text-blue-600 dark:text-blue-400",
	indigo: "text-indigo-600 dark:text-indigo-400",
	violet: "text-violet-600 dark:text-violet-400",
	purple: "text-purple-600 dark:text-purple-400",
	fuchsia: "text-fuchsia-600 dark:text-fuchsia-400",
	pink: "text-pink-600 dark:text-pink-400",
	rose: "text-rose-600 dark:text-rose-400"
};
function pE(e) {
	return uE.includes(e);
}
function mE(e) {
	return dE[pE(e) ? e : "slate"];
}
function hE(e) {
	return fE[pE(e) ? e : "slate"];
}
function gE(e) {
	return e.trim().toLowerCase();
}
function _E(e) {
	let t = gE(e), n = t.search(/[:/]/);
	return n > 0 ? t.slice(0, n) : "";
}
function vE(e) {
	return uE[ix(_E(e) || gE(e)) % uE.length];
}
// src/components/todos/tagResolve.ts
var yE = [
	"status:",
	"priority:",
	"session:"
];
function bE(e) {
	return yE.some((t) => e.startsWith(t));
}
function xE(e, t = !1) {
	let n = /* @__PURE__ */ new Map();
	for (let t of e) n.set(gE(t.name), t);
	let r = /* @__PURE__ */ new Map();
	return {
		resolve: (e) => {
			let t = gE(e), i = r.get(t);
			if (i) return i;
			let a = _E(t), o = a ? t.slice(a.length + 1) : t, s = n.get(t), c = s ? void 0 : a ? n.get(a) : void 0, l = s ?? c, u = l ? {
				token: t,
				key: a || void 0,
				value: o,
				color: l.color || vE(t),
				icon: l.icon || void 0,
				iconify: l.iconify || void 0,
				description: l.description,
				defined: !0
			} : {
				token: t,
				key: a || void 0,
				value: o,
				color: vE(t),
				defined: !1
			};
			return r.set(t, u), u;
		},
		defs: e,
		loading: t
	};
}
function SE(e) {
	return (e.labels ?? []).map((e) => e.trim()).filter((e) => e && !bE(e));
}
function CE(e) {
	return (e.labels ?? []).map((e) => e.trim()).filter((e) => e && bE(e));
}
function wE(e, t = {}) {
	let n = new Set(e.defs.map((e) => gE(e.name))), r = Object.keys(t).map(gE).filter((e) => e && !n.has(e) && !bE(e)).map((t) => {
		let n = e.resolve(t);
		return {
			name: t,
			color: String(n.color),
			scope: "derived"
		};
	});
	return [...e.defs, ...r];
}
function TE(e) {
	let t = /* @__PURE__ */ new Set();
	for (let n of SE(e)) {
		let e = gE(n);
		t.add(e);
		let r = _E(e);
		r && t.add(r);
	}
	return [...t];
}
// src/components/todos/todoFilter.ts
var EE = "completed", DE = [
	{
		status: "draft",
		label: "Draft",
		countKey: "draft"
	},
	{
		status: "pending",
		label: "Pending",
		countKey: "pending"
	},
	{
		status: "in_progress",
		label: "In progress",
		countKey: "inProgress"
	},
	{
		status: "review",
		label: "Review",
		countKey: "review"
	},
	{
		status: "ask",
		label: "Ask",
		countKey: "ask"
	},
	{
		status: "failed",
		label: "Failed",
		countKey: "failed"
	},
	{
		status: "unverified",
		label: "Unverified",
		countKey: "unverified"
	},
	{
		status: "verified",
		label: "Verified",
		countKey: "verified"
	},
	{
		status: "skipped",
		label: "Skipped",
		countKey: "skipped"
	},
	{
		status: "completed",
		label: "Closed",
		countKey: "completed"
	}
], OE = [
	{
		priority: "high",
		label: "High"
	},
	{
		priority: "medium",
		label: "Medium"
	},
	{
		priority: "low",
		label: "Low"
	}
], kE = [{
	key: "linked",
	label: "Linked"
}, {
	key: "unlinked",
	label: "Not linked"
}], AE = "gavel.pr-ui.todoFilters.v3", jE = "gavel.pr-ui.todoFilters.v2", ME = "gavel.pr-ui.todoFilter.v1";
function NE() {
	return {
		statuses: { [EE]: "exclude" },
		priorities: {},
		external: {},
		tags: {},
		workspaces: {}
	};
}
function PE(e, t) {
	let n = t.trim().toLowerCase();
	return !n || e.title.toLowerCase().includes(n) || (e.shortId || "").toLowerCase().includes(n) || (e.ref || "").toLowerCase().includes(n) || (e.id || "").toLowerCase().includes(n) || (e.sessionId || "").toLowerCase().includes(n) || (e.labels || []).some((e) => e.toLowerCase().includes(n));
}
function FE(e) {
	return !!e.parentId;
}
function IE(e) {
	return e.priority === "high" || e.priority === "low" ? e.priority : "medium";
}
function LE(e) {
	return e.externalIssue ? "linked" : "unlinked";
}
function RE(e, t, n) {
	return !(!_x(t.statuses, [e.status]) || !_x(t.priorities, [IE(e)]) || !_x(t.external, [LE(e)]) || !_x(t.tags ?? {}, TE(e)) || n && !sE(e, n));
}
function zE(e, t) {
	return _x(e.workspaces ?? {}, [t]);
}
function BE(e, t, n) {
	return zE(t, e.workspace.dir) && RE(e.todo, t, n);
}
function VE(e, t) {
	return _x(e, [t]);
}
function HE(e, t) {
	let n = { ...e };
	return n[t] === "exclude" ? delete n[t] : n[t] = "exclude", n;
}
function UE(e, t) {
	let n = Object.entries(e);
	return n.length === 1 && n[0][0] === t && n[0][1] === "include";
}
function WE(e, t) {
	return UE(e, t) ? NE().statuses : { [t]: "include" };
}
function GE(e) {
	return !e || typeof e != "object" || Array.isArray(e) ? !1 : Object.values(e).every((e) => e === "include" || e === "exclude");
}
function KE() {
	let e = localStorage.getItem(ME);
	if (!e) return null;
	localStorage.removeItem(ME);
	let t = JSON.parse(e);
	if (!Array.isArray(t)) return null;
	let n = {};
	for (let e of t) typeof e == "string" && (n[e] = "exclude");
	return {
		statuses: n,
		priorities: {},
		external: {},
		tags: {},
		workspaces: {}
	};
}
function qE() {
	let e = localStorage.getItem(jE);
	if (!e) return null;
	localStorage.removeItem(jE);
	let t = JSON.parse(e);
	if (!t || typeof t != "object") return null;
	let { statuses: n, priorities: r, external: i } = t;
	return !GE(n) || !GE(r) || !GE(i) ? null : {
		statuses: n,
		priorities: r,
		external: i,
		tags: {},
		workspaces: {}
	};
}
function JE() {
	try {
		let e = localStorage.getItem(AE);
		if (e) {
			let t = JSON.parse(e);
			if (t && typeof t == "object") {
				let { statuses: e, priorities: n, external: r, tags: i, workspaces: a } = t;
				if (GE(e) && GE(n) && GE(r)) return {
					statuses: e,
					priorities: n,
					external: r,
					tags: GE(i) ? i : {},
					workspaces: GE(a) ? a : {}
				};
			}
			return NE();
		}
		return qE() ?? KE() ?? NE();
	} catch {
		return NE();
	}
}
function YE(e) {
	try {
		localStorage.setItem(AE, JSON.stringify(e));
	} catch {}
}
// ../../../../../.local/share/pnpm/store/v11/links/@iconify-icons/ph/1.2.5/5f23ee915425eea711526672649a7289a1082b8b2ca086b68bfaba13dab16cd6/node_modules/@iconify-icons/ph/lock-key-thin.js
var XE = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M208 84h-36V56a44 44 0 0 0-88 0v28H48a12 12 0 0 0-12 12v112a12 12 0 0 0 12 12h160a12 12 0 0 0 12-12V96a12 12 0 0 0-12-12ZM92 56a36 36 0 0 1 72 0v28H92Zm120 152a4 4 0 0 1-4 4H48a4 4 0 0 1-4-4V96a4 4 0 0 1 4-4h160a4 4 0 0 1 4 4Zm-84-92a24 24 0 0 0-4 47.66V184a4 4 0 0 0 8 0v-20.34a24 24 0 0 0-4-47.66Zm0 40a16 16 0 1 1 16-16a16 16 0 0 1-16 16Z\"/>"
}, ZE = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M104 36H56a12 12 0 0 0-12 12v160a12 12 0 0 0 12 12h48a12 12 0 0 0 12-12V48a12 12 0 0 0-12-12ZM52 76h56v104H52Zm4-32h48a4 4 0 0 1 4 4v20H52V48a4 4 0 0 1 4-4Zm48 168H56a4 4 0 0 1-4-4v-20h56v20a4 4 0 0 1-4 4Zm123.74-16.62L194.55 37.57a12 12 0 0 0-14.25-9.3l-46.81 10.05a12.1 12.1 0 0 0-9.23 14.3l33.19 157.81a12 12 0 0 0 14.25 9.3l46.81-10.06a12.08 12.08 0 0 0 9.23-14.29Zm-83.21-85.27l54.63-11.73l15 71.07l-54.63 11.74Zm-6.64-31.56l54.64-11.74l5 23.74l-54.64 11.73Zm-2.71-32.4L182 36.09a4 4 0 0 1 .84-.09a3.94 3.94 0 0 1 2.14.64a4 4 0 0 1 1.76 2.58L190.88 59l-54.64 11.72L132.09 51a4.07 4.07 0 0 1 3.09-4.85Zm81.65 155.7L170 211.91a4 4 0 0 1-3-.55a4 4 0 0 1-1.76-2.58L161.12 189l54.64-11.73l4.15 19.73a4.07 4.07 0 0 1-3.08 4.85Z\"/>"
}, QE = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M218.27 201.83L156 98V36h12a4 4 0 0 0 0-8H88a4 4 0 0 0 0 8h12v62L37.73 201.83A12 12 0 0 0 48 220h160a12 12 0 0 0 10.29-18.17ZM107.43 101.2a4.07 4.07 0 0 0 .57-2.06V36h40v63.14a4.07 4.07 0 0 0 .57 2.06l41 68.33c-12.76 3.94-32.54 4.68-59.75-9.1c-18-9.14-35-13.24-50.54-12.29ZM211.46 210a3.94 3.94 0 0 1-3.48 2H48a4 4 0 0 1-3.43-6.06l29.53-49.21c15.54-2.43 33.05 1.21 52.07 10.84C144.54 176.86 160 180 172.42 180a65 65 0 0 0 21.36-3.46l17.63 29.38a3.92 3.92 0 0 1 .05 4.08Z\"/>"
}, $E = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M248.5 114.81L181.05 46.9A92.1 92.1 0 0 0 50.9 47L37.12 61.18a4 4 0 1 0 5.75 5.56L56.6 52.56a83.75 83.75 0 0 1 22.34-16L130.34 88l-98.83 98.82a12 12 0 0 0 0 17l20.69 20.66a12 12 0 0 0 17 0l98.8-98.85l17.17 17.18l17.66 17.66a12 12 0 0 0 17 0l28.69-28.69a12 12 0 0 0-.02-16.97Zm-185 104a4 4 0 0 1-5.66 0l-20.67-20.67a4 4 0 0 1 0-5.66L108 121.63L134.34 148Zm101.67-101.66L140 142.32L113.65 116l25.18-25.2a4 4 0 0 0 0-5.66l-52-52a84.11 84.11 0 0 1 88.52 19.38l47 47.35L188 134.32l-17.17-17.17a4 4 0 0 0-5.66 0Zm77.66 9l-28.68 28.69a4 4 0 0 1-5.66 0L193.66 140l34.39-34.4l14.78 14.88a4 4 0 0 1 0 5.64Z\"/>"
}, eD = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M198 56.74A99.31 99.31 0 0 0 128 28h-1a100 100 0 0 0-99 100c0 41.22 25.55 75.85 66.69 90.38a28.34 28.34 0 0 0 9.42 1.63A28 28 0 0 0 132 192a20 20 0 0 1 20-20h46.21a27.84 27.84 0 0 0 27.3-21.76a100.37 100.37 0 0 0 2.49-23.1a99.26 99.26 0 0 0-30-70.4Zm19.74 91.72A19.89 19.89 0 0 1 198.21 164H152a28 28 0 0 0-28 28a20 20 0 0 1-26.64 18.83C59.51 197.46 36 165.72 36 128a92 92 0 0 1 91.05-92h.95a92 92 0 0 1 89.72 112.46ZM136 76a8 8 0 1 1-8-8a8 8 0 0 1 8 8Zm-44 24a8 8 0 1 1-8-8a8 8 0 0 1 8 8Zm0 56a8 8 0 1 1-8-8a8 8 0 0 1 8 8Zm88-56a8 8 0 1 1-8-8a8 8 0 0 1 8 8Z\"/>"
}, tD = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M128 28a100 100 0 1 0 100 100A100.11 100.11 0 0 0 128 28Zm87.64 128h-46.15a157.43 157.43 0 0 0 0-56h46.15a92.09 92.09 0 0 1 0 56ZM128 220a3.76 3.76 0 0 1-2.78-1.23c-13.65-14.7-23.52-33.72-28.81-54.77h63.18c-5.29 21.05-15.16 40.07-28.81 54.77A3.76 3.76 0 0 1 128 220Zm-33.35-64a149.25 149.25 0 0 1 0-56h66.7a149.25 149.25 0 0 1 0 56ZM128 36a3.76 3.76 0 0 1 2.78 1.23C144.43 51.93 154.3 71 159.59 92H96.41c5.29-21 15.16-40.07 28.81-54.77A3.76 3.76 0 0 1 128 36Zm84.66 56h-44.85c-4.91-20.73-14-39.72-26.66-55.06A92.3 92.3 0 0 1 212.66 92Zm-97.81-55.06C102.22 52.28 93.1 71.27 88.19 92H43.34a92.3 92.3 0 0 1 71.51-55.06ZM40.36 100h46.15a157.43 157.43 0 0 0 0 56H40.36a92.09 92.09 0 0 1 0-56Zm3 64h44.83c4.91 20.73 14 39.72 26.66 55.06A92.3 92.3 0 0 1 43.34 164Zm97.81 55.06c12.63-15.34 21.75-34.33 26.66-55.06h44.85a92.3 92.3 0 0 1-71.53 55.06Z\"/>"
}, nD = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M220 64a28 28 0 1 0-32 27.71V104a20 20 0 0 1-20 20H96a27.9 27.9 0 0 0-20 8.43V91.71a28 28 0 1 0-8 0v72.58a28 28 0 1 0 8 0V152a20 20 0 0 1 20-20h72a28 28 0 0 0 28-28V91.71A28 28 0 0 0 220 64ZM52 64a20 20 0 1 1 20 20a20 20 0 0 1-20-20Zm40 128a20 20 0 1 1-20-20a20 20 0 0 1 20 20ZM192 84a20 20 0 1 1 20-20a20 20 0 0 1-20 20Z\"/>"
}, rD = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M243.33 125.78L197.7 57.34a12 12 0 0 0-10-5.34H40a12 12 0 0 0-12 12v128a12 12 0 0 0 12 12h147.72a12 12 0 0 0 10-5.34l45.63-68.44a4 4 0 0 0-.02-4.44Zm-52.28 68.44a4 4 0 0 1-3.33 1.78H40a4 4 0 0 1-4-4V64a4 4 0 0 1 4-4h147.72a4 4 0 0 1 3.33 1.78L235.19 128Z\"/>"
}, iD = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M148 224a4 4 0 0 1-4 4h-32a4 4 0 0 1 0-8h32a4 4 0 0 1 4 4Zm-20-116a8 8 0 1 0-8-8a8 8 0 0 0 8 8Zm91.72 47l-12.37 55.6a11.9 11.9 0 0 1-7.72 8.71a12.17 12.17 0 0 1-4 .69a11.94 11.94 0 0 1-7.43-2.6L159.85 196h-63.7l-28.34 21.4a11.94 11.94 0 0 1-7.43 2.6a12.17 12.17 0 0 1-4-.69a11.9 11.9 0 0 1-7.72-8.71L36.28 155a12 12 0 0 1 2.5-10.28l29.35-35.23c3.3-53.33 41.83-86.68 52.52-94.94a12 12 0 0 1 14.7 0c10.69 8.26 49.22 41.61 52.52 94.94l29.35 35.23a12 12 0 0 1 2.5 10.28ZM97.11 188h61.78C214.07 92.49 145 32.05 130.46 20.84a4 4 0 0 0-4.92 0C111 32.05 41.93 92.49 97.11 188Zm-7.52 2.93C75.12 165.56 68.93 142.52 68 122.06L44.92 149.8a4 4 0 0 0-.83 3.43l12.36 55.63a4 4 0 0 0 6.41 2.26l.09-.07Zm121.49-41.13L188 122.06c-.89 20.46-7.08 43.5-21.55 68.87l26.64 20.12l.09.07a4 4 0 0 0 6.41-2.26l12.36-55.63a4 4 0 0 0-.87-3.43Z\"/>"
}, aD = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M192.14 42.55C174.94 33.17 152.16 28 128 28s-46.94 5.17-64.14 14.55C45.89 52.35 36 65.65 36 80v96c0 14.35 9.89 27.65 27.86 37.45c17.2 9.38 40 14.55 64.14 14.55s46.94-5.17 64.14-14.55c18-9.8 27.86-23.1 27.86-37.45V80c0-14.35-9.89-27.65-27.86-37.45ZM212 176c0 11.29-8.41 22.1-23.69 30.43C172.27 215.18 150.85 220 128 220s-44.27-4.82-60.31-13.57C52.41 198.1 44 187.29 44 176v-26.52c4.69 5.93 11.37 11.34 19.86 16c17.2 9.38 40 14.55 64.14 14.55s46.94-5.17 64.14-14.55c8.49-4.63 15.17-10 19.86-16Zm0-48c0 11.29-8.41 22.1-23.69 30.43C172.27 167.18 150.85 172 128 172s-44.27-4.82-60.31-13.57C52.41 150.1 44 139.29 44 128v-26.52c4.69 5.93 11.37 11.34 19.86 16c17.2 9.38 40 14.55 64.14 14.55s46.94-5.17 64.14-14.55c8.49-4.63 15.17-10 19.86-16Zm-23.69-17.57C172.27 119.18 150.85 124 128 124s-44.27-4.82-60.31-13.57C52.41 102.1 44 91.29 44 80s8.41-22.1 23.69-30.43C83.73 40.82 105.15 36 128 36s44.27 4.82 60.31 13.57C203.59 57.9 212 68.71 212 80s-8.41 22.1-23.69 30.43Z\"/>"
}, oD = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M208 44H48a12 12 0 0 0-12 12v58.77c0 86.87 73.54 115.7 88.28 120.6a11.65 11.65 0 0 0 7.44 0c14.74-4.9 88.28-33.73 88.28-120.6V56a12 12 0 0 0-12-12Zm4 70.79c0 81.38-69 108.41-82.8 113a3.53 3.53 0 0 1-2.4 0C113 223.2 44 196.17 44 114.79V56a4 4 0 0 1 4-4h160a4 4 0 0 1 4 4Zm-41.17-13.62a4 4 0 0 1 0 5.66l-56 56a4 4 0 0 1-5.66 0l-24-24a4 4 0 0 1 5.66-5.66L112 154.34l53.17-53.17a4 4 0 0 1 5.66 0Z\"/>"
}, sD = {
	debug: LS,
	lock: XE,
	docs: ZE,
	performance: US,
	test: QE,
	refactor: $E,
	style: eD,
	http: tD,
	ci: nD,
	warning: wS,
	rocket: iD,
	database: aD,
	security: oD,
	config: {
		width: 256,
		height: 256,
		body: "<path fill=\"currentColor\" d=\"M128 84a44 44 0 1 0 44 44a44.05 44.05 0 0 0-44-44Zm0 80a36 36 0 1 1 36-36a36 36 0 0 1-36 36Zm83.93-32.49q.13-3.51 0-7l15.83-19.79a4 4 0 0 0 .75-3.53A103.64 103.64 0 0 0 218 75.9a4 4 0 0 0-3-2l-25.19-2.8a88.885 88.885 0 0 0-4.95-4.95L182.07 41a4 4 0 0 0-2-3a104 104 0 0 0-25.25-10.5a4 4 0 0 0-3.53.74l-19.78 15.83q-3.51-.14-7 0L104.7 28.24a4 4 0 0 0-3.53-.75A103.64 103.64 0 0 0 75.9 38a4 4 0 0 0-2 3l-2.8 25.19a88.885 88.885 0 0 0-4.95 4.95L41 73.93a4 4 0 0 0-3 2a104 104 0 0 0-10.5 25.25a4 4 0 0 0 .74 3.53l15.83 19.78q-.14 3.51 0 7L28.24 151.3a4 4 0 0 0-.75 3.53A103.64 103.64 0 0 0 38 180.1a4 4 0 0 0 3 2l25.19 2.8c1.58 1.71 3.24 3.37 4.95 4.95l2.8 25.2a4 4 0 0 0 2 3a104 104 0 0 0 25.28 10.46a4 4 0 0 0 3.53-.74l19.78-15.83q3.51.13 7 0l19.79 15.83a4 4 0 0 0 2.5.88a4 4 0 0 0 1-.13A103.64 103.64 0 0 0 180.1 218a4 4 0 0 0 2-3l2.8-25.19c1.71-1.58 3.37-3.24 4.95-4.95l25.2-2.8a4 4 0 0 0 3-2a104 104 0 0 0 10.46-25.28a4 4 0 0 0-.74-3.53Zm.17 42.83l-24.67 2.74a4 4 0 0 0-2.55 1.32a76.2 76.2 0 0 1-6.48 6.48a4 4 0 0 0-1.32 2.55l-2.74 24.66a95.45 95.45 0 0 1-19.64 8.15l-19.38-15.51a4 4 0 0 0-2.5-.87h-.24a73.67 73.67 0 0 1-9.16 0a4 4 0 0 0-2.74.87l-19.37 15.5a95.33 95.33 0 0 1-19.65-8.13l-2.74-24.67a4 4 0 0 0-1.32-2.55a76.2 76.2 0 0 1-6.48-6.48a4 4 0 0 0-2.55-1.32l-24.66-2.74a95.45 95.45 0 0 1-8.15-19.64l15.51-19.38a4 4 0 0 0 .87-2.74a77.76 77.76 0 0 1 0-9.16a4 4 0 0 0-.87-2.74l-15.5-19.37a95.33 95.33 0 0 1 8.13-19.65l24.67-2.74a4 4 0 0 0 2.55-1.32a76.2 76.2 0 0 1 6.48-6.48a4 4 0 0 0 1.32-2.55l2.74-24.66a95.45 95.45 0 0 1 19.64-8.15l19.38 15.51a4 4 0 0 0 2.74.87a73.67 73.67 0 0 1 9.16 0a4 4 0 0 0 2.74-.87l19.37-15.5a95.33 95.33 0 0 1 19.65 8.13l2.74 24.67a4 4 0 0 0 1.32 2.55a76.2 76.2 0 0 1 6.48 6.48a4 4 0 0 0 2.55 1.32l24.66 2.74a95.45 95.45 0 0 1 8.15 19.64l-15.51 19.38a4 4 0 0 0-.87 2.74a77.76 77.76 0 0 1 0 9.16a4 4 0 0 0 .87 2.74l15.5 19.37a95.33 95.33 0 0 1-8.13 19.65Z\"/>"
	},
	flag: {
		width: 256,
		height: 256,
		body: "<path fill=\"currentColor\" d=\"M37.39 45.06a4 4 0 0 0-1.39 3V216a4 4 0 0 0 8 0v-46.13c29.41-24.39 55.08-11.69 82.23 1.73c16.5 8.17 33.33 16.5 51.13 16.5c13.14 0 26.81-4.55 41.26-17.06a4 4 0 0 0 1.38-3v-120a4 4 0 0 0-6.62-3c-30 26-56 13.07-83.61-.57c-28.7-14.19-58.37-28.85-92.38.59ZM212 166.17c-29.41 24.4-55.08 11.7-82.23-1.73c-26.82-13.27-54.5-27-85.77-4.66V49.92c29.41-24.4 55.08-11.7 82.23 1.73c26.82 13.27 54.5 27 85.77 4.66Z\"/>"
	},
	question: GS,
	cleanup: {
		width: 256,
		height: 256,
		body: "<path fill=\"currentColor\" d=\"M233.75 220.4C209.76 208.75 196 183.82 196 152v-17.28a12 12 0 0 0-7.56-11.15l-24.89-9.83a12 12 0 0 1-6.71-15.55l21.33-53a23.88 23.88 0 0 0-31.93-31a24.72 24.72 0 0 0-12.62 13.11l-21 53.1A12 12 0 0 1 97 87.13L71.63 76.84a12 12 0 0 0-13 2.73C38.3 100.45 28 124.82 28 152a107.5 107.5 0 0 0 30.07 74.77A4 4 0 0 0 61 228h171a4 4 0 0 0 1.75-7.6ZM64.34 85.15a3.94 3.94 0 0 1 4.3-.89L94 94.55a20 20 0 0 0 26-11.2l21-53c3.39-8.16 12.61-12.35 20.58-9.35a16 16 0 0 1 9.19 21.16l-21.36 53.06a20 20 0 0 0 11.18 26l24.9 9.83a4 4 0 0 1 2.51 3.72V152c0 2.36.08 4.69.22 7l-138.5-55.4a110.84 110.84 0 0 1 14.62-18.45ZM113.56 220a91.35 91.35 0 0 1-26.66-45a4 4 0 0 0-7.75 2a100.21 100.21 0 0 0 23.09 43H62.68A99.5 99.5 0 0 1 36 152a89.37 89.37 0 0 1 9.73-41.4l143.4 57.4c3.22 22 13.23 40.09 28.8 52Z\"/>"
	},
	feature: zS,
	tag: rD
}, cD = Object.keys(sD);
function lD(e) {
	return function(t) {
		return /* @__PURE__ */ (0, z.jsx)(xS, {
			icon: e,
			...t
		});
	};
}
var uD = [{
	value: "",
	label: "No icon",
	icon: ue
}, ...cD.map((e) => ({
	value: e,
	label: e,
	icon: lD(sD[e])
}))];
function dD(e) {
	return e != null && e in sD;
}
function fD(e, t) {
	return function({ className: n }) {
		return /* @__PURE__ */ (0, z.jsx)(pD, {
			iconKey: e,
			iconify: t,
			className: n
		});
	};
}
function pD({ iconKey: e, iconify: t, className: n }) {
	return dD(e) ? /* @__PURE__ */ (0, z.jsx)(xS, {
		icon: sD[e],
		className: n,
		"aria-hidden": "true"
	}) : t ? /* @__PURE__ */ (0, z.jsx)(mD, {
		name: t,
		className: n
	}) : null;
}
function mD({ name: e, className: t }) {
	let n = _D();
	return n ? /* @__PURE__ */ (0, z.jsx)(n, {
		name: e,
		className: t
	}) : null;
}
var hD = null;
function gD(e) {
	hD = e;
}
function _D() {
	return hD;
}
// src/components/todos/TagPicker.tsx
function vD({ candidates: e, counts: t = {}, index: n, onPick: r, onClose: i, allowCreate: a = !0, placeholder: o = "Filter tags…", emptyLabel: s = "No tags left to add." }) {
	let [c, l] = (0, R.useState)(""), u = (0, R.useRef)(null), d = (0, R.useId)();
	(0, R.useEffect)(() => {
		function e(e) {
			u.current?.contains(e.target) || i();
		}
		return document.addEventListener("mousedown", e), () => document.removeEventListener("mousedown", e);
	}, [i]);
	let f = (0, R.useMemo)(() => {
		let n = gE(c);
		return e.filter((e) => !n || e.name.includes(n)).sort((e, n) => (t[n.name] ?? 0) - (t[e.name] ?? 0) || e.name.localeCompare(n.name));
	}, [
		e,
		t,
		c
	]), p = gE(c), m = a && p !== "" && !f.some((e) => e.name === p);
	function h(e) {
		let t = gE(e);
		t && (r(t), l(""));
	}
	let g = {
		token: p,
		value: p,
		color: vE(p),
		defined: !1
	};
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		ref: u,
		className: "absolute left-0 top-full z-30 mt-1 w-64 rounded-md border border-border bg-background p-1.5 shadow-lg",
		children: [
			/* @__PURE__ */ (0, z.jsx)("input", {
				autoFocus: !0,
				role: "combobox",
				"aria-expanded": !0,
				"aria-controls": d,
				"aria-autocomplete": "list",
				value: c,
				onChange: (e) => l(e.target.value),
				onKeyDown: (e) => {
					e.key === "Escape" && (e.stopPropagation(), i()), e.key === "Enter" && (e.preventDefault(), f.length > 0 ? h(f[0].name) : m && h(p));
				},
				placeholder: o,
				"aria-label": "Filter tags",
				className: "mb-1 h-7 w-full rounded border border-border bg-background px-2 text-xs text-foreground"
			}),
			/* @__PURE__ */ (0, z.jsxs)("div", {
				id: d,
				role: "listbox",
				"aria-label": "Tags",
				className: "max-h-56 overflow-y-auto",
				children: [f.map((e) => /* @__PURE__ */ (0, z.jsxs)("div", {
					role: "option",
					"aria-selected": !1,
					tabIndex: -1,
					onClick: () => h(e.name),
					title: e.description,
					className: "flex w-full cursor-pointer items-center gap-2 rounded px-1.5 py-1 text-left hover:bg-muted",
					children: [/* @__PURE__ */ (0, z.jsx)(yD, { tag: n.resolve(e.name) }), (t[e.name] ?? 0) > 0 && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "ml-auto shrink-0 text-[10px] text-muted-foreground",
						children: t[e.name]
					})]
				}, e.name)), f.length === 0 && !m && /* @__PURE__ */ (0, z.jsx)("p", {
					className: "px-1.5 py-3 text-center text-[11px] text-muted-foreground",
					children: s
				})]
			}),
			m && /* @__PURE__ */ (0, z.jsxs)(N, {
				variant: "ghost",
				onClick: () => h(p),
				className: "mt-1 flex w-full items-center justify-start gap-2 rounded border-t border-border px-1.5 py-1 pt-1.5 text-left hover:bg-muted",
				children: [/* @__PURE__ */ (0, z.jsx)("span", {
					className: "shrink-0 text-[11px] text-muted-foreground",
					children: "Create"
				}), /* @__PURE__ */ (0, z.jsx)(yD, { tag: g })]
			})
		]
	});
}
// src/components/todos/TodoTag.tsx
function yD({ tag: e, size: t = "xs", showKey: n = !0, glyphOnly: r = !1, className: i = "" }) {
	let a = e.description ? `${e.token} — ${e.description}` : e.token, o = n ? e.token : e.value;
	return r ? /* @__PURE__ */ (0, z.jsx)("span", {
		className: `inline-flex shrink-0 items-center ${hE(e.color)} ${i}`,
		title: a,
		"data-tag": e.token,
		children: /* @__PURE__ */ (0, z.jsx)(pD, {
			iconKey: e.icon,
			iconify: e.iconify,
			className: "text-[13px]"
		})
	}) : /* @__PURE__ */ (0, z.jsxs)("span", {
		className: `inline-flex max-w-[14rem] shrink-0 items-center gap-1 rounded font-medium ${t === "xxs" ? "px-1.5 py-0 text-[10px]" : "px-2 py-0.5 text-[11px]"} ${mE(e.color)} ${i}`,
		title: a,
		"data-tag": e.token,
		children: [/* @__PURE__ */ (0, z.jsx)(pD, {
			iconKey: e.icon,
			iconify: e.iconify,
			className: "shrink-0 text-[12px]"
		}), /* @__PURE__ */ (0, z.jsx)("span", {
			className: "truncate",
			children: o
		})]
	});
}
function bD({ labels: e, index: t, max: n = 6, size: r = "xs", showKey: i = !0, glyphOnly: a = !1, className: o = "" }) {
	if (e.length === 0) return null;
	let s = e.slice(0, n), c = e.length - s.length;
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		className: `inline-flex min-w-0 items-center gap-1 ${o}`,
		children: [s.map((e) => /* @__PURE__ */ (0, z.jsx)(yD, {
			tag: t.resolve(e),
			size: r,
			showKey: i,
			glyphOnly: a
		}, e)), c > 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "inline-flex shrink-0 items-center rounded bg-muted/30 px-1.5 py-0.5 text-[10px] text-muted-foreground",
			title: e.slice(n).join(", "),
			children: ["+", c]
		})]
	});
}
function xD({ todo: e, index: t, counts: n = {}, disabled: r = !1, onChange: i }) {
	let a = CE(e);
	return /* @__PURE__ */ (0, z.jsx)(SD, {
		labels: SE(e),
		index: t,
		counts: n,
		disabled: r,
		onChange: (e) => i([...a, ...e]),
		emptyLabel: "This todo already has every defined tag."
	});
}
function SD({ labels: e, index: t, counts: n = {}, disabled: r = !1, onChange: i, emptyLabel: a = "Every defined tag is already added." }) {
	let [o, s] = (0, R.useState)(!1);
	function c(t) {
		s(!1);
		let n = gE(t);
		n && !e.some((e) => gE(e) === n) && i([...e, n]);
	}
	let l = wE(t, n).filter((t) => !e.some((e) => gE(e) === t.name));
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "relative inline-flex flex-wrap items-center gap-1",
		children: [e.map((n) => /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "group inline-flex items-center",
			children: [/* @__PURE__ */ (0, z.jsx)(yD, { tag: t.resolve(n) }), !r && /* @__PURE__ */ (0, z.jsx)(N, {
				type: "button",
				size: "icon",
				variant: "ghost",
				title: `Remove ${n}`,
				"aria-label": `Remove ${n}`,
				onClick: () => i(e.filter((e) => e !== n)),
				className: "ml-0.5 h-4 w-4 text-muted-foreground opacity-0 transition-opacity hover:text-destructive focus-visible:opacity-100 group-hover:opacity-100",
				children: /* @__PURE__ */ (0, z.jsx)(O, { className: "text-[9px]" })
			})]
		}, n)), !r && /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "relative inline-flex",
			children: [/* @__PURE__ */ (0, z.jsx)(N, {
				type: "button",
				size: "icon",
				variant: "ghost",
				title: "Add tag",
				"aria-label": "Add tag",
				"aria-expanded": o,
				onClick: () => s((e) => !e),
				className: "h-5 w-5 text-muted-foreground hover:text-foreground",
				children: /* @__PURE__ */ (0, z.jsx)(Ae, { className: "text-[10px]" })
			}), o && /* @__PURE__ */ (0, z.jsx)(vD, {
				candidates: l,
				counts: n,
				index: t,
				onPick: c,
				onClose: () => s(!1),
				placeholder: "Filter or create…",
				emptyLabel: a
			})]
		})]
	});
}
// src/components/todos/TodoPRBadge.tsx
function CD({ pr: e, link: t = !1 }) {
	let n = "shrink-0 whitespace-nowrap rounded border border-border bg-muted px-1.5 py-0.5 text-xs text-primary";
	return t ? /* @__PURE__ */ (0, z.jsxs)("a", {
		href: e.url,
		target: "_blank",
		rel: "noreferrer",
		title: e.url,
		className: n,
		onClick: (e) => e.stopPropagation(),
		children: ["PR #", e.number]
	}) : /* @__PURE__ */ (0, z.jsxs)("span", {
		title: e.url,
		className: n,
		children: ["PR #", e.number]
	});
}
// src/components/todos/format.tsx
var wD = "w-full rounded-md border border-input bg-background px-2.5 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-ring", TD = [
	"draft",
	"pending",
	"in_progress",
	"review",
	"ask",
	"failed",
	"unverified",
	"verified",
	"completed",
	"skipped"
], ED = [
	"high",
	"medium",
	"low"
], DD = {
	total: 0,
	open: 0,
	draft: 0,
	pending: 0,
	inProgress: 0,
	review: 0,
	ask: 0,
	failed: 0,
	unverified: 0,
	verified: 0,
	completed: 0,
	skipped: 0
};
function OD(e) {
	let t = new URLSearchParams();
	return e.trim() && t.set("dir", e.trim()), t.toString();
}
function kD(e, t) {
	return {
		total: e.total + t.total,
		open: e.open + t.open,
		draft: e.draft + t.draft,
		pending: e.pending + t.pending,
		inProgress: e.inProgress + t.inProgress,
		review: (e.review ?? 0) + (t.review ?? 0),
		ask: (e.ask ?? 0) + (t.ask ?? 0),
		failed: e.failed + t.failed,
		unverified: (e.unverified ?? 0) + (t.unverified ?? 0),
		verified: e.verified + t.verified,
		completed: e.completed + t.completed,
		skipped: e.skipped + t.skipped
	};
}
function AD(e) {
	let t = { ...DD };
	for (let n of e) switch (t.total++, n.status) {
		case "completed":
			t.completed++;
			break;
		case "draft":
			t.open++, t.draft++;
			break;
		case "in_progress":
			t.open++, t.inProgress++;
			break;
		case "review":
			t.open++, t.review++;
			break;
		case "ask":
			t.open++, t.ask++;
			break;
		case "failed":
			t.open++, t.failed++;
			break;
		case "unverified":
			t.open++, t.unverified++;
			break;
		case "verified":
			t.open++, t.verified++;
			break;
		case "skipped":
			t.open++, t.skipped++;
			break;
		default: t.open++, t.pending++;
	}
	return t;
}
function jD(e) {
	return e.replace("_", " ");
}
function MD(e) {
	switch (e) {
		case "draft": return "text-muted-foreground bg-muted border-border";
		case "completed": return "text-green-600 bg-green-500/10 border-green-500/20";
		case "verified": return "text-emerald-700 dark:text-emerald-400 bg-emerald-500/10 border-emerald-500/20";
		case "unverified": return "text-orange-700 dark:text-orange-400 bg-orange-500/10 border-orange-500/20";
		case "in_progress": return "text-blue-600 bg-blue-500/10 border-blue-500/20";
		case "review": return "text-amber-700 dark:text-amber-400 bg-amber-500/10 border-amber-500/20";
		case "ask": return "text-purple-700 dark:text-purple-400 bg-purple-500/10 border-purple-500/20";
		case "failed": return "text-red-600 bg-red-500/10 border-red-500/20";
		case "skipped": return "text-yellow-700 dark:text-yellow-400 bg-yellow-500/10 border-yellow-500/20";
		default: return "text-muted-foreground bg-muted border-border";
	}
}
function ND(e) {
	switch (e) {
		case "draft": return ne;
		case "in_progress": return Nx;
		case "review": return k;
		case "ask": return te;
		case "failed": return Lt;
		case "verified": return it;
		case "completed": return Vt;
		case "skipped": return Mn;
		default: return ne;
	}
}
function PD(e) {
	switch (e) {
		case "high": return qe;
		case "low": return je;
		default: return ne;
	}
}
function FD(e) {
	switch (e) {
		case "high": return "border-red-500/25 bg-red-500/10 text-red-600";
		case "low": return "border-emerald-500/25 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400";
		default: return "border-amber-500/25 bg-amber-500/10 text-amber-700 dark:text-amber-400";
	}
}
function ID({ status: e }) {
	let t = jD(e);
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "inline-flex h-5 w-5 shrink-0 items-center justify-center",
		title: t,
		"aria-label": t,
		role: "img",
		children: /* @__PURE__ */ (0, z.jsx)((() => {
			switch (e) {
				case "draft": return SC;
				case "in_progress": return CC;
				case "review": return wC;
				case "ask": return TC;
				case "failed": return EC;
				case "verified": return DC;
				case "unverified": return OC;
				case "completed": return kC;
				case "skipped": return AC;
				default: return xC;
			}
		})(), {
			width: 16,
			height: 16,
			"aria-hidden": "true"
		})
	});
}
function LD(e) {
	return e === "high" || e === "medium" || e === "low" ? X[e].color : X.medium.color;
}
function RD(e) {
	if (e?.state === "ask") return {
		className: MD("skipped"),
		icon: cn,
		label: "Awaiting input"
	};
	if (e && e.found && !e.inProgress) return e.state === "completed" ? {
		className: MD("completed"),
		icon: Vt,
		label: "Done"
	} : {
		className: MD("draft"),
		icon: rr,
		label: "Ended"
	};
	switch (e?.state) {
		case "thinking": return {
			className: MD("in_progress"),
			icon: Pt,
			label: "Thinking"
		};
		case "working": return {
			className: MD("in_progress"),
			icon: Nx,
			label: "Working"
		};
		case "completed": return {
			className: MD("completed"),
			icon: Vt,
			label: "Done"
		};
		default: return {
			className: MD("in_progress"),
			icon: Nx,
			label: "In progress"
		};
	}
}
function zD(e) {
	return e.status === "in_progress" || e.executionState === "running";
}
function BD({ stats: e, status: t, live: n, variant: r = "badge" }) {
	let [i, a] = (0, R.useState)(Date.now);
	(0, R.useEffect)(() => {
		if (!e?.inProgress) return;
		let t = setInterval(() => a(Date.now()), 1e3);
		return () => clearInterval(t);
	}, [e?.inProgress]);
	let o = e ? e.durationMs + (e.inProgress ? Math.max(0, i - Date.parse(e.updatedAt)) : 0) : 0, s = e ? _T(e.costUsd) : "";
	if (r === "meta") {
		if (!e?.found) return null;
		let t = hT(o);
		return /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "inline-flex shrink-0 items-center gap-1 tabular-nums",
			title: `Agent run: ${t}${s ? `, ${s}` : ""}`,
			children: [t, s && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "opacity-80",
				children: s
			})]
		});
	}
	if (!e?.found && !n) return /* @__PURE__ */ (0, z.jsx)(ID, { status: t });
	let c = RD(e ?? null), l = c.icon;
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		className: `inline-flex shrink-0 items-center gap-1 rounded border px-1.5 py-0.5 text-[10px] font-medium tabular-nums ${c.className}`,
		title: `${c.label} · agent session`,
		children: [
			/* @__PURE__ */ (0, z.jsx)(l, { className: "text-[11px]" }),
			e?.found ? hT(o) : c.label,
			s && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "opacity-80",
				children: s
			})
		]
	});
}
function VD({ icon: e, value: t, label: n, className: r = "text-muted-foreground", status: i, statusFilter: a, onToggle: o }) {
	if (!t) return null;
	let s = `${t} ${n.toLowerCase()}`, c = /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)(e, { className: "text-[12px]" }), t] });
	if (i && o) {
		let e = VE(a ?? {}, i);
		return /* @__PURE__ */ (0, z.jsx)(N, {
			variant: "ghost",
			type: "button",
			onClick: () => o(i),
			"aria-pressed": e,
			"aria-label": s,
			title: e ? `Hide ${n.toLowerCase()}` : `Show ${n.toLowerCase()}`,
			className: `-mx-0.5 inline-flex h-auto items-center gap-1 rounded px-0.5 text-xs tabular-nums transition-colors hover:bg-muted ${e ? r : "text-muted-foreground opacity-40 hover:opacity-100"}`,
			children: c
		});
	}
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: `inline-flex items-center gap-1 text-xs tabular-nums ${r}`,
		title: n,
		"aria-label": s,
		children: c
	});
}
var HD = [
	{
		status: "failed",
		count: (e) => e.failed,
		noun: () => "failed",
		icon: Nn,
		hover: "hover:bg-red-500/20 hover:text-red-600"
	},
	{
		status: "ask",
		count: (e) => e.ask ?? 0,
		noun: (e) => e === 1 ? "needs input" : "need input",
		icon: te,
		hover: "hover:bg-purple-500/20 hover:text-purple-700 dark:hover:text-purple-400"
	},
	{
		status: "review",
		count: (e) => e.review ?? 0,
		noun: (e) => e === 1 ? "needs review" : "need review",
		icon: k,
		hover: "hover:bg-amber-500/20 hover:text-amber-700 dark:hover:text-amber-400"
	}
];
function UD({ counts: e, statusFilter: t, onFocus: n }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex shrink-0 items-center gap-1",
		children: HD.map(({ status: r, count: i, noun: a, icon: o, hover: s }) => {
			let c = i(e);
			if (!c) return null;
			let l = UE(t, r);
			return /* @__PURE__ */ (0, z.jsxs)(N, {
				variant: "ghost",
				type: "button",
				onClick: () => n(r),
				"aria-pressed": l,
				"aria-label": `${c} ${a(c)}`,
				title: l ? "Show every status" : `Show only ${jD(r)}`,
				className: `inline-flex h-8 min-w-8 items-center justify-center gap-1 rounded-full border px-2 text-xs tabular-nums ${MD(r)} ${s} ${l ? "ring-1 ring-current" : ""}`,
				children: [/* @__PURE__ */ (0, z.jsx)(o, { className: "text-[12px]" }), c]
			}, r);
		})
	});
}
function WD({ counts: e, statusFilter: t, onToggle: n }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex shrink-0 items-center gap-1.5 text-xs font-normal tabular-nums",
		children: [
			/* @__PURE__ */ (0, z.jsx)(VD, {
				icon: dt,
				value: e.open,
				label: "Open todos",
				className: "text-blue-600"
			}),
			/* @__PURE__ */ (0, z.jsx)(VD, {
				icon: rr,
				value: e.draft,
				label: "Draft",
				status: "draft",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(VD, {
				icon: Xt,
				value: e.inProgress,
				label: "In progress",
				className: "text-blue-600",
				status: "in_progress",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(VD, {
				icon: k,
				value: e.review,
				label: "Review",
				className: "text-amber-600",
				status: "review",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(VD, {
				icon: te,
				value: e.ask,
				label: "Ask",
				className: "text-purple-600",
				status: "ask",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(VD, {
				icon: Nn,
				value: e.failed,
				label: "Failed",
				className: "text-red-600",
				status: "failed",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(VD, {
				icon: E,
				value: e.unverified,
				label: "Unverified",
				className: "text-orange-600",
				status: "unverified",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(VD, {
				icon: it,
				value: e.verified,
				label: "Verified",
				className: "text-emerald-600",
				status: "verified",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(VD, {
				icon: Vt,
				value: e.completed,
				label: "Completed",
				className: "text-green-600",
				status: "completed",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "text-muted-foreground tabular-nums",
				title: "Total todos",
				children: e.total
			})
		]
	});
}
function GD({ diff: e }) {
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex shrink-0 items-center gap-1 tabular-nums",
		title: `${e.commits} commit${e.commits === 1 ? "" : "s"}, ${e.files} file${e.files === 1 ? "" : "s"} changed`,
		children: [
			/* @__PURE__ */ (0, z.jsx)(Rn, { className: "text-[11px]" }),
			e.adds > 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "text-green-600",
				children: ["+", e.adds]
			}),
			e.dels > 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "text-red-600",
				children: ["-", e.dels]
			}),
			e.adds === 0 && e.dels === 0 && /* @__PURE__ */ (0, z.jsx)("span", { children: e.commits })
		]
	});
}
function KD({ done: e, total: t }) {
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex shrink-0 items-center gap-1 rounded border border-border px-1 text-[11px] tabular-nums text-muted-foreground",
		title: `${t} child todo${t === 1 ? "" : "s"}, ${e} done`,
		children: [
			/* @__PURE__ */ (0, z.jsx)(A, { className: "text-[11px]" }),
			e,
			"/",
			t
		]
	});
}
function qD() {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "inline-flex shrink-0 items-center",
		title: "Plan available",
		children: /* @__PURE__ */ (0, z.jsx)($e, { className: "text-[11px]" })
	});
}
function JD() {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "inline-flex shrink-0 items-center",
		title: "Verification fixture defined",
		children: /* @__PURE__ */ (0, z.jsx)(nr, { className: "text-[11px]" })
	});
}
function YD({ todo: e, short: t = !1, anchor: n = "created" }) {
	if (t && n === "updated") {
		let t = e.lastRun ?? e.created;
		if (!t) return null;
		let n = [e.lastRun && `Updated ${new Date(e.lastRun).toLocaleString()}`, e.created && `Created ${new Date(e.created).toLocaleString()}`].filter(Boolean).join("\n");
		return /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "inline-flex shrink-0 items-center gap-1 tabular-nums",
			title: n,
			children: [/* @__PURE__ */ (0, z.jsx)(Hn, { className: "text-[11px]" }), Yb(t)]
		});
	}
	if (t) {
		let t = e.created ?? e.lastRun;
		return t ? /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "inline-flex shrink-0 items-center gap-1 tabular-nums",
			title: e.created ? `Created ${new Date(e.created).toLocaleString()}` : `Last activity ${new Date(e.lastRun).toLocaleString()}`,
			children: [/* @__PURE__ */ (0, z.jsx)(rr, { className: "text-[11px]" }), Yb(t)]
		}) : null;
	}
	let r = !!e.lastRun && e.lastRun !== e.created;
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [e.created && /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex shrink-0 items-center gap-1",
		title: `Created ${new Date(e.created).toLocaleString()}`,
		children: [/* @__PURE__ */ (0, z.jsx)(Ae, { className: "text-[11px]" }), Jb(e.created)]
	}), r && /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex shrink-0 items-center gap-1",
		title: `Last activity ${new Date(e.lastRun).toLocaleString()}`,
		children: [/* @__PURE__ */ (0, z.jsx)(Hn, { className: "text-[11px]" }), Jb(e.lastRun)]
	})] });
}
function XD({ todo: e, active: t, onSelect: n, density: r = "comfortable", selectable: i = !1, selected: a = !1, onToggleSelect: o, workspace: s, dir: c, tags: l, childDone: u, childTotal: d, mobile: f = !1 }) {
	let p = r === "compact", m = l ? SE(e) : [], h = (0, R.useMemo)(() => ({
		dir: c ?? "",
		ref: e.ref
	}), [c, e.ref]), g = (0, R.useCallback)(() => n(h), [n, h]), _ = (0, R.useCallback)(() => o?.(h), [o, h]), v = (0, R.useMemo)(() => ({ borderLeftColor: LD(e.priority) }), [e.priority]), y = c ? e.sessionId : void 0, b = f ? /* @__PURE__ */ (0, z.jsx)(YD, {
		todo: e,
		short: !0,
		anchor: "updated"
	}) : /* @__PURE__ */ (0, z.jsx)(YD, {
		todo: e,
		short: p
	}), x = f && y ? /* @__PURE__ */ (0, z.jsx)(BD, {
		stats: e.sessionSummary,
		status: e.status,
		live: zD(e),
		variant: "meta"
	}) : null;
	return /* @__PURE__ */ (0, z.jsxs)(_n, {
		active: t,
		selected: a,
		className: "flex items-stretch",
		style: f ? void 0 : v,
		children: [i && /* @__PURE__ */ (0, z.jsx)("label", {
			className: "flex shrink-0 cursor-pointer items-center pl-3",
			title: "Select for batch run",
			children: /* @__PURE__ */ (0, z.jsx)("input", {
				type: "checkbox",
				checked: a,
				onChange: _,
				"aria-label": `Select ${e.title}`,
				className: "h-3.5 w-3.5 cursor-pointer accent-primary"
			})
		}), /* @__PURE__ */ (0, z.jsxs)("button", {
			type: "button",
			onClick: g,
			className: `flex min-w-0 flex-1 flex-col items-stretch justify-start overflow-hidden px-3 text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring ${p ? "py-1" : "py-2"}`,
			children: [/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex min-w-0 max-w-full items-center gap-2 overflow-hidden",
				children: [
					y && !f ? /* @__PURE__ */ (0, z.jsx)(BD, {
						stats: e.sessionSummary,
						status: e.status,
						live: zD(e)
					}) : /* @__PURE__ */ (0, z.jsx)(ID, { status: e.status }),
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "min-w-0 flex-1 truncate text-sm font-medium text-foreground",
						children: e.title
					}),
					e.pr && /* @__PURE__ */ (0, z.jsx)(CD, { pr: e.pr }),
					d ? /* @__PURE__ */ (0, z.jsx)(KD, {
						done: u ?? 0,
						total: d
					}) : null,
					p && /* @__PURE__ */ (0, z.jsxs)("span", {
						className: "flex min-w-0 max-w-[55%] items-center gap-2 overflow-hidden text-xs text-muted-foreground",
						children: [
							b,
							x,
							s && /* @__PURE__ */ (0, z.jsx)("span", {
								className: "min-w-0 max-w-[8rem] truncate",
								title: s,
								children: s
							}),
							/* @__PURE__ */ (0, z.jsx)(NT, {
								todo: e,
								phases: Bb
							}),
							e.hasPlan && !e.phases?.plan && /* @__PURE__ */ (0, z.jsx)(qD, {}),
							e.hasVerification && !e.phases?.verify && /* @__PURE__ */ (0, z.jsx)(JD, {}),
							e.diff && /* @__PURE__ */ (0, z.jsx)(GD, { diff: e.diff }),
							l && m.length > 0 && /* @__PURE__ */ (0, z.jsx)(bD, {
								labels: m,
								index: l,
								max: 3,
								glyphOnly: !0
							})
						]
					})
				]
			}), !p && /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "mt-1 flex min-w-0 max-w-full flex-wrap items-center gap-x-2 gap-y-1 overflow-hidden text-xs text-muted-foreground",
				children: [
					s && /* @__PURE__ */ (0, z.jsxs)("span", {
						className: "inline-flex min-w-0 max-w-[10rem] items-center gap-1",
						title: s,
						children: [/* @__PURE__ */ (0, z.jsx)(ce, { className: "text-[11px]" }), /* @__PURE__ */ (0, z.jsx)("span", {
							className: "truncate",
							children: s
						})]
					}),
					b,
					x,
					/* @__PURE__ */ (0, z.jsx)(NT, {
						todo: e,
						phases: Bb
					}),
					e.hasPlan && !e.phases?.plan && /* @__PURE__ */ (0, z.jsx)(qD, {}),
					e.hasVerification && !e.phases?.verify && /* @__PURE__ */ (0, z.jsx)(JD, {}),
					e.diff && /* @__PURE__ */ (0, z.jsx)(GD, { diff: e.diff }),
					l && m.length > 0 && /* @__PURE__ */ (0, z.jsx)(bD, {
						labels: m,
						index: l,
						max: 3,
						size: "xxs",
						showKey: !1
					})
				]
			})]
		})]
	});
}
var ZD = (0, R.memo)(XD);
function QD({ density: e, onChange: t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "inline-flex items-center gap-0.5 rounded-md border border-border p-0.5",
		role: "group",
		"aria-label": "Row density",
		children: NC.map((n) => {
			let r = e === n.value, i = n.icon;
			return /* @__PURE__ */ (0, z.jsx)(N, {
				variant: "ghost",
				size: "icon",
				type: "button",
				onClick: () => t(n.value),
				"aria-pressed": r,
				title: `${n.label} rows`,
				"aria-label": `${n.label} rows`,
				className: `h-6 w-7 rounded transition-colors ${r ? "bg-primary/10 text-primary" : "text-muted-foreground hover:bg-muted hover:text-foreground"}`,
				children: /* @__PURE__ */ (0, z.jsx)(i, { className: "text-sm" })
			}, n.value);
		})
	});
}
function $D({ layout: e, onChange: t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "inline-flex items-center gap-0.5 rounded-md border border-border p-0.5",
		role: "group",
		"aria-label": "Layout",
		children: RC.map((n) => {
			let r = e === n.value, i = n.icon;
			return /* @__PURE__ */ (0, z.jsx)(N, {
				variant: "ghost",
				size: "icon",
				type: "button",
				onClick: () => t(n.value),
				"aria-pressed": r,
				title: `${n.label} layout`,
				"aria-label": `${n.label} layout`,
				className: `h-6 w-7 rounded transition-colors ${r ? "bg-primary/10 text-primary" : "text-muted-foreground hover:bg-muted hover:text-foreground"}`,
				children: /* @__PURE__ */ (0, z.jsx)(i, { className: "text-sm" })
			}, n.value);
		})
	});
}
// ../../testrunner/ui/dist/lib/utils.js
function eO(e) {
	let t = /* @__PURE__ */ new Map(), n = (e) => {
		for (let r of e) {
			for (let e of r.fixture?.pids || []) !t.has(e) && r.route_path && t.set(e, {
				pid: e,
				routePath: r.route_path,
				name: r.name
			});
			r.children && n(r.children);
		}
	};
	return n(e), t;
}
// ../../testrunner/ui/dist/lib/config.js
var tO = typeof window < "u" && window.__gavelBasePath || "";
function nO({ baseUrl: e = tO, runId: t } = {}) {
	return t ? `${e}/${encodeURIComponent(t)}` : e;
}
// ../../testrunner/ui/dist/lib/traces.js
var rO = class extends Error {};
function iO(e, t) {
	return e?.runs[t] || { unavailable: `The trace store of run ${t || "(unnamed)"} is not served by this view.` };
}
function aO(e) {
	if (e?.process_run && e.process) return e.runs[e.process_run]?.mount;
}
function oO(e, t) {
	if (!e) return;
	if (!t) return e;
	let n = Object.fromEntries(Object.entries(e.runs).map(([e, n]) => [e, n.mount ? {
		...n,
		mount: `${t}${n.mount}`
	} : n]));
	return {
		...e,
		runs: n
	};
}
function sO(e, t) {
	return `${e}${t}`;
}
function cO(e, t = {}) {
	let n = new URLSearchParams({ stream: e.stream });
	e.afterSeq && n.set("afterSeq", String(e.afterSeq)), e.toSeq && n.set("toSeq", String(e.toSeq));
	for (let [e, r] of Object.entries(t)) n.set(e, r);
	return n.toString();
}
function lO(e, t, n) {
	return sO(e, `/api/v1/traces/${encodeURIComponent(t.kind)}/export?${cO(t, { format: n })}`);
}
function uO(e, t) {
	return sO(e, `/traces/${encodeURIComponent(t.kind)}?${cO(t)}`);
}
async function dO(e, t) {
	let n = (await e.text()).trim();
	return /* @__PURE__ */ Error(`${t} failed (${e.status})${n ? `: ${n}` : ""}`);
}
function fO(e) {
	return e.split("\n").filter((e) => e.trim() !== "").map((e) => JSON.parse(e));
}
async function pO(e, t, n) {
	let r = await fetch(lO(e, t, "ndjson"), n ? { signal: n } : void 0);
	if (r.status === 404) throw new rO(`${t.kind} stream ${t.stream} has no records`);
	if (!r.ok) throw await dO(r, `export ${t.kind} window`);
	return fO(await r.text());
}
function mO(e) {
	return `profile-${`traces/${e}`.toLowerCase().replace(/[ _/.-]/g, "-").replace(/[^a-z0-9-]/g, "").replace(/^-+|-+$/g, "")}`;
}
async function hO(e, t) {
	let n = new URLSearchParams({
		stream: t.stream,
		sort: "seq",
		order: "desc",
		limit: "1"
	}), r = await fetch(sO(e, `/api/v1/profile/${mO(t.kind)}?${n}`), { headers: { Accept: "application/json" } });
	if (!r.ok) throw await dO(r, `read ${t.kind} stream`);
	return (await r.json())[0]?.seq ?? 0;
}
async function gO(e) {
	let t = await fetch(sO(e, "/api/v1/traces/kinds"), { headers: { Accept: "application/json" } });
	if (!t.ok) throw await dO(t, "list trace kinds");
	return t.json();
}
async function _O({ mount: e, session: t, params: n }) {
	let r = await fetch(sO(e, `/api/v1/sessions/${encodeURIComponent(t)}/checkpoint`), {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify(n)
	});
	if (!r.ok) throw await dO(r, "checkpoint");
}
// ../../testrunner/ui/dist/lib/hooks/use-process-trace.js
var vO = 1e3, yO = 2e3, bO = "The run has ended, so its process trace can no longer be checkpointed";
async function xO(e, t) {
	try {
		return await pO(e, t);
	} catch (e) {
		if (e instanceof rO) return [];
		throw e;
	}
}
async function SO(e, t) {
	let n = await hO(e, t);
	return n === 0 ? [] : xO(e, {
		...t,
		afterSeq: Math.max(0, n - yO)
	});
}
function CO(e) {
	return e instanceof Error ? e.message : String(e);
}
function wO(e, t, n, r) {
	let [i, a] = (0, R.useState)(), o = (0, R.useRef)(n);
	(0, R.useEffect)(() => {
		o.current = n;
	}, [n]);
	let s = (0, R.useCallback)(async () => {
		try {
			a({
				key: r,
				value: await o.current()
			});
		} catch (e) {
			a((t) => ({
				key: r,
				value: t?.key === r ? t.value : null,
				error: CO(e)
			}));
		}
	}, [r]);
	(0, R.useEffect)(() => {
		if (!e) return;
		let n = !1, i = () => {
			o.current().then((e) => {
				n || a({
					key: r,
					value: e
				});
			}).catch((e) => {
				n || a((t) => ({
					key: r,
					value: t?.key === r ? t.value : null,
					error: CO(e)
				}));
			});
		};
		if (i(), !t) return () => {
			n = !0;
		};
		let s = window.setInterval(i, vO);
		return () => {
			n = !0, window.clearInterval(s);
		};
	}, [
		e,
		t,
		r
	]);
	let c = e && i?.key === r ? i : void 0;
	return {
		value: c?.value ?? null,
		error: c?.error,
		reload: s
	};
}
function TO(e, t, n) {
	let [r, i] = (0, R.useState)(!1), [a, o] = (0, R.useState)(void 0);
	return {
		busy: r,
		error: a,
		checkpoint: (0, R.useCallback)(async (r) => {
			i(!0), o(void 0);
			try {
				if (!e || !t) {
					o(bO);
					return;
				}
				await _O({
					mount: e,
					session: t,
					params: r
				}), await n();
			} catch (e) {
				o(CO(e));
			} finally {
				i(!1);
			}
		}, [
			e,
			t,
			n
		])
	};
}
function EO({ traces: e, done: t, selectedKey: n, base: r }) {
	let i = r ?? nO(), a = (0, R.useMemo)(() => oO(e, i), [e, i]), o = aO(a), s = a?.process, c = !t, l = !!o && !!s, u = c ? e?.sessions : void 0, d = wO(l, c, () => xO(o, s.tree), `${o}|${s?.tree.stream}`), f = wO(l, c, () => SO(o, s.samples), `${o}|${s?.samples.stream}`), p = wO(l && !!n, c, () => xO(o, s.stacks), `${o}|${s?.stacks.stream}`), m = wO(l && !!n && !!s?.goprof, c, () => xO(o, s.goprof), `${o}|${s?.goprof?.stream}`), h = TO(o, u?.stacks, p.reload), g = TO(o, u?.samples, f.reload), _ = (0, R.useCallback)((e, t) => h.checkpoint({
		key: e,
		transport: t,
		reason: "manual"
	}), [h.checkpoint]), v = (0, R.useCallback)((e) => g.checkpoint({ key: e }), [g.checkpoint]);
	return {
		nodes: (0, R.useMemo)(() => d.value ?? [], [d.value]),
		samples: (0, R.useMemo)(() => f.value ?? [], [f.value]),
		stacks: (0, R.useMemo)(() => p.value ?? [], [p.value]),
		goprof: (0, R.useMemo)(() => m.value ?? [], [m.value]),
		...o && s?.goprof ? { goprofExportUrl: lO(o, s.goprof, "pprof") } : {},
		loading: l && d.value === null && !d.error,
		error: d.error ?? f.error ?? p.error ?? m.error,
		canCollect: l && !!u,
		collecting: h.busy,
		...h.error ? { collectError: h.error } : {},
		collectStack: _,
		refreshing: g.busy,
		...g.error ? { refreshError: g.error } : {},
		refreshFacets: v
	};
}
// ../../testrunner/ui/dist/lib/processMetrics.js
var DO = (e) => e.status === "exited" || !!e.exitedAt;
function OO({ samples: e, nodes: t }) {
	return async (n) => {
		let r = t.filter((e) => e.pid === n);
		if (r.length > 0 && r.every(DO)) throw new zu(n);
		let i = e.filter((e) => e.pid === n).sort((e, t) => t.tick - e.tick)[0];
		if (!i) throw Error(`no process sample for pid ${n} yet`);
		return {
			pid: n,
			rss: i.rssBytes,
			...i.cpuPercent == null ? {} : { cpu_percent: i.cpuPercent },
			...i.openFiles === void 0 ? {} : { open_files: i.openFiles }
		};
	};
}
// ../../testrunner/ui/dist/lib/components/Field.js
function $({ title: e, children: t }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-1",
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "text-[10px] uppercase tracking-wide text-muted-foreground",
			children: e
		}), t]
	});
}
// ../../testrunner/ui/dist/lib/components/ResourceParts.js
function kO({ profile: e }) {
	let t = e.statements;
	return t?.length ? /* @__PURE__ */ (0, z.jsx)(se, {
		title: `${t.length} ${t.length === 1 ? "query" : "queries"}`,
		defaultOpen: !1,
		children: /* @__PURE__ */ (0, z.jsx)("div", {
			className: "max-h-80 space-y-2 overflow-auto",
			children: t.map((e, t) => /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "rounded border border-border bg-muted/50 p-2 text-xs",
				children: [
					/* @__PURE__ */ (0, z.jsxs)("div", {
						className: "mb-1 text-muted-foreground",
						children: [
							e.duration_ms.toFixed(1),
							" ms · ",
							e.rows,
							" ",
							e.rows === 1 ? "row" : "rows",
							e.slow ? " · slow" : "",
							e.error ? " · error" : ""
						]
					}),
					/* @__PURE__ */ (0, z.jsx)("pre", {
						className: "whitespace-pre-wrap break-all font-mono",
						children: e.sql
					}),
					e.params.length > 0 && /* @__PURE__ */ (0, z.jsxs)("div", {
						className: "mt-1",
						children: [/* @__PURE__ */ (0, z.jsx)("span", {
							className: "text-muted-foreground",
							children: "Params"
						}), /* @__PURE__ */ (0, z.jsx)("ol", {
							className: "list-decimal pl-5 font-mono",
							children: e.params.map((e, t) => /* @__PURE__ */ (0, z.jsx)("li", {
								className: "break-all",
								children: e
							}, t))
						})]
					})
				]
			}, t))
		})
	}) : null;
}
function AO({ profile: e }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-2",
		children: [
			e.sample_count > 0 ? /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "grid grid-cols-3 gap-density-1",
				children: [
					/* @__PURE__ */ (0, z.jsx)(U, {
						label: "Peak CPU",
						value: `${e.peak_cpu_percent.toFixed(1)}%`
					}),
					/* @__PURE__ */ (0, z.jsx)(U, {
						label: "Peak RSS",
						value: F(e.peak_rss_bytes)
					}),
					/* @__PURE__ */ (0, z.jsx)(U, {
						label: "Peak memory",
						value: `${e.peak_memory_percent.toFixed(1)}%`
					})
				]
			}) : /* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-sm text-muted-foreground",
				children: "No process samples were captured during this test."
			}),
			e.disk_io && /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "grid grid-cols-2 gap-density-1",
				children: [/* @__PURE__ */ (0, z.jsx)(U, {
					label: "Observed disk read",
					value: F(e.disk_io.disk_read_bytes)
				}), /* @__PURE__ */ (0, z.jsx)(U, {
					label: "Observed disk write",
					value: F(e.disk_io.disk_write_bytes)
				})]
			}),
			/* @__PURE__ */ (0, z.jsxs)("p", {
				className: "text-xs text-muted-foreground",
				children: [
					e.sample_count,
					" samples · ",
					e.scope === "process_tree" ? `Command process tree · PID ${e.pid}` : "Run process tree during this test"
				]
			})
		]
	});
}
// ../../testrunner/ui/dist/lib/adapters/ResourcesPanel.js
function jO({ node: e }) {
	let t = e.sql_profile;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-4 p-density-4",
		children: [e.fixture_profile && /* @__PURE__ */ (0, z.jsx)($, {
			title: "Resources",
			children: /* @__PURE__ */ (0, z.jsx)(AO, { profile: e.fixture_profile })
		}), t && /* @__PURE__ */ (0, z.jsxs)($, {
			title: "SQL profile",
			children: [/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "grid grid-cols-3 gap-density-1",
				children: [
					/* @__PURE__ */ (0, z.jsx)(U, {
						label: "Queries",
						value: String(t.query_count)
					}),
					/* @__PURE__ */ (0, z.jsx)(U, {
						label: "Total SQL",
						value: `${t.total_duration_ms.toFixed(1)} ms`
					}),
					/* @__PURE__ */ (0, z.jsx)(U, {
						label: "Slow queries",
						value: String(t.slow_query_count)
					})
				]
			}), /* @__PURE__ */ (0, z.jsx)(kO, { profile: t })]
		})]
	});
}
// ../../testrunner/ui/dist/lib/adapters/StepProcesses.js
function MO({ processes: e, onOpenProcess: t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex h-80 min-h-0 flex-col px-3 pt-2",
		"data-step-processes": "",
		children: /* @__PURE__ */ (0, z.jsx)(Kv, {
			nodes: e,
			selectedKey: null,
			expandAll: !0,
			onSelect: t,
			emptyLabel: "This step started no processes the trace recorded"
		})
	});
}
// ../../testrunner/ui/dist/lib/adapters/TracesPanel.js
function NO(e) {
	let [t, n] = (0, R.useState)({}), [r, i] = (0, R.useState)(void 0);
	return (0, R.useEffect)(() => {
		e && gO(e).then((e) => n(Object.fromEntries(e.map((e) => [e.name, e.exportFormats])))).catch((e) => i(e instanceof Error ? e.message : String(e)));
	}, [e]), {
		byKind: t,
		error: r
	};
}
function PO({ windows: e, traces: t }) {
	let n = NO(e.map((e) => iO(t, e.run_id).mount).find(Boolean)), r = (0, R.useCallback)((e) => iO(t, e.run_id), [t]), i = (0, R.useCallback)((e) => {
		let n = iO(t, e.run_id).mount;
		if (!n) throw Error(`trace store of run ${e.run_id} is not served`);
		return n;
	}, [t]), a = (0, R.useMemo)(() => ({
		formats: (e) => n.byKind[e] ?? [],
		fetchRecords: (e, t) => pO(i(e), e, t),
		exportUrl: (e, t) => lO(i(e), e, t),
		openUrl: (e) => uO(i(e), e)
	}), [n.byKind, i]);
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "space-y-density-3 p-density-4",
		children: /* @__PURE__ */ (0, z.jsx)(zb, {
			windows: e,
			resolve: r,
			...a,
			...n.error ? { error: n.error } : {}
		})
	});
}
// ../../testrunner/ui/dist/lib/adapters/GavelDetailBody.js
function FO(e) {
	return typeof e == "object" && !!e && "version" in e && "node" in e;
}
function IO(e) {
	if (e.framework !== "task" || !e.context || typeof e.context != "object") return null;
	let t = e.context;
	return {
		status: typeof t.status == "string" ? t.status : void 0,
		type: typeof t.type == "string" ? t.type : void 0
	};
}
function LO({ ctx: e }) {
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [e.parent_test && /* @__PURE__ */ (0, z.jsx)($, {
		title: "Parent Test",
		children: /* @__PURE__ */ (0, z.jsx)("span", {
			className: "font-mono text-sm",
			children: e.parent_test
		})
	}), e.import_path && /* @__PURE__ */ (0, z.jsx)($, {
		title: "Import Path",
		children: /* @__PURE__ */ (0, z.jsx)("span", {
			className: "font-mono text-sm",
			children: e.import_path
		})
	})] });
}
function RO({ ctx: e, failureLocation: t, suiteAbove: n }) {
	let r = e.failure_location && e.failure_location !== t, i = e.suite_description && e.suite_description !== n;
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		(i || e.suite_path) && /* @__PURE__ */ (0, z.jsxs)($, {
			title: "Ginkgo suite",
			children: [i && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "text-sm font-medium",
				children: e.suite_description
			}), e.suite_path && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "font-mono text-xs text-muted-foreground",
				children: e.suite_path
			})]
		}),
		r && /* @__PURE__ */ (0, z.jsx)($, {
			title: "Failure Location",
			children: /* @__PURE__ */ (0, z.jsx)("span", {
				className: "font-mono text-sm text-red-600 dark:text-red-400",
				children: e.failure_location
			})
		}),
		!!e.labels?.length && /* @__PURE__ */ (0, z.jsx)($, {
			title: "Labels",
			children: /* @__PURE__ */ (0, z.jsx)("div", {
				className: "flex flex-wrap gap-1",
				children: e.labels.map((e) => /* @__PURE__ */ (0, z.jsx)("span", {
					className: "rounded bg-muted px-2 py-0.5 text-xs",
					children: e
				}, e))
			})
		}),
		!!e.num_attempts && e.num_attempts > 1 && /* @__PURE__ */ (0, z.jsx)($, {
			title: "Ginkgo attempts",
			children: /* @__PURE__ */ (0, z.jsx)("span", {
				className: "text-sm",
				children: e.num_attempts
			})
		}),
		!!e.report_entries?.length && /* @__PURE__ */ (0, z.jsx)($, {
			title: "Report entries",
			children: /* @__PURE__ */ (0, z.jsx)("div", {
				className: "space-y-2",
				children: e.report_entries.map((e, t) => /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "rounded border border-border bg-muted/50 p-2",
					children: [
						/* @__PURE__ */ (0, z.jsx)("div", {
							className: "text-sm font-medium",
							children: e.name
						}),
						e.file && /* @__PURE__ */ (0, z.jsxs)("div", {
							className: "font-mono text-xs text-muted-foreground",
							children: [e.file, e.line ? `:${e.line}` : ""]
						}),
						/* @__PURE__ */ (0, z.jsx)("div", {
							className: "mt-1 break-words",
							children: /* @__PURE__ */ (0, z.jsx)(Fe, { data: e.value ?? e.representation })
						})
					]
				}, `${e.name}-${t}`))
			})
		})
	] });
}
function zO({ node: e }) {
	let t = e, n = W(), r = t.attempts?.at(-1), i = IO(t), a = (t.children?.length ?? 0) > 0 ? tc(e) : null, o = t.suite?.join(" > "), s = t.failure_detail && t.failure_detail.kind && t.failure_detail.kind !== "raw" ? t.failure_detail : void 0, c = !!t.message && !!s && t.message !== s.summary && t.message.includes("\n");
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-4 p-density-4",
		children: [
			t.cached && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "inline-block rounded bg-muted px-1.5 py-0.5 text-xs text-muted-foreground",
				children: "cached"
			}),
			o && /* @__PURE__ */ (0, z.jsx)($, {
				title: "Suite",
				children: /* @__PURE__ */ (0, z.jsx)("span", {
					className: "text-sm",
					children: o
				})
			}),
			t.package_path && /* @__PURE__ */ (0, z.jsx)($, {
				title: "Package",
				children: /* @__PURE__ */ (0, z.jsx)("span", {
					className: "font-mono text-sm",
					children: t.package_path
				})
			}),
			s ? /* @__PURE__ */ (0, z.jsxs)($, {
				title: "Error",
				children: [/* @__PURE__ */ (0, z.jsx)(Fu, { failure: s }), c && /* @__PURE__ */ (0, z.jsxs)("details", {
					className: "rounded bg-muted/50 p-2",
					children: [/* @__PURE__ */ (0, z.jsx)("summary", {
						className: "cursor-pointer text-xs font-semibold text-muted-foreground",
						children: "Full message"
					}), /* @__PURE__ */ (0, z.jsx)(Tr, {
						text: t.message,
						className: "mt-2 block max-h-64 overflow-y-auto whitespace-pre-wrap font-mono text-xs"
					})]
				})]
			}) : t.message ? /* @__PURE__ */ (0, z.jsx)($, {
				title: "Error",
				children: /* @__PURE__ */ (0, z.jsx)(Tr, {
					text: t.message,
					className: "block max-h-64 overflow-y-auto whitespace-pre-wrap rounded bg-red-50 p-3 font-mono text-sm text-red-700 dark:bg-red-500/10 dark:text-red-300"
				})
			}) : null,
			t.command && /* @__PURE__ */ (0, z.jsx)($, {
				title: "Command",
				children: /* @__PURE__ */ (0, z.jsxs)("pre", {
					className: "whitespace-pre-wrap rounded bg-muted p-2 font-mono text-sm",
					children: [/* @__PURE__ */ (0, z.jsx)("span", {
						className: "text-muted-foreground",
						children: "$ "
					}), t.command]
				})
			}),
			i && (i.status || i.type) && /* @__PURE__ */ (0, z.jsx)($, {
				title: "Task",
				children: /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "flex gap-4 text-sm",
					children: [i.type && /* @__PURE__ */ (0, z.jsxs)("span", { children: ["type: ", /* @__PURE__ */ (0, z.jsx)("span", {
						className: "font-mono",
						children: i.type
					})] }), i.status && /* @__PURE__ */ (0, z.jsxs)("span", { children: ["status: ", /* @__PURE__ */ (0, z.jsx)("span", {
						className: "font-mono",
						children: i.status
					})] })]
				})
			}),
			t.framework === "go test" && t.context && /* @__PURE__ */ (0, z.jsx)(LO, { ctx: t.context }),
			t.framework === "ginkgo" && t.context && /* @__PURE__ */ (0, z.jsx)(RO, {
				ctx: t.context,
				failureLocation: t.failure_detail?.location,
				suiteAbove: o
			}),
			r && /* @__PURE__ */ (0, z.jsx)($, {
				title: "Attempt",
				children: /* @__PURE__ */ (0, z.jsx)(Hu, {
					attempt: r,
					...n.fetchProcessMetrics ? { fetchProcessMetrics: n.fetchProcessMetrics } : {}
				}, `${r.run_kind ?? ""}:${r.sequence}`)
			}),
			/* @__PURE__ */ (0, z.jsx)(Lu, { node: e }),
			a && a.total > 0 && /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex flex-wrap gap-3 text-xs text-muted-foreground",
				children: [
					/* @__PURE__ */ (0, z.jsxs)("span", { children: [a.total, " total"] }),
					a.passed > 0 && /* @__PURE__ */ (0, z.jsxs)("span", { children: [a.passed, " passed"] }),
					a.failed > 0 && /* @__PURE__ */ (0, z.jsxs)("span", { children: [a.failed, " failed"] }),
					a.warned > 0 && /* @__PURE__ */ (0, z.jsxs)("span", { children: [a.warned, " warned"] }),
					a.aborted > 0 && /* @__PURE__ */ (0, z.jsxs)("span", { children: [a.aborted, " aborted"] }),
					a.skipped > 0 && /* @__PURE__ */ (0, z.jsxs)("span", { children: [a.skipped, " skipped"] }),
					a.pending > 0 && /* @__PURE__ */ (0, z.jsxs)("span", { children: [a.pending, " pending"] })
				]
			}),
			t.detail != null && /* @__PURE__ */ (0, z.jsx)($, {
				title: "Detail",
				children: FO(t.detail) ? /* @__PURE__ */ (0, z.jsx)(xa, { data: t.detail }) : /* @__PURE__ */ (0, z.jsx)(Fe, { data: t.detail })
			})
		]
	});
}
// ../../testrunner/ui/dist/lib/adapters/index.js
var BO = (e) => e;
function VO(e) {
	let t = BO(e);
	return t.framework === "fixture" ? t.context?.traces ?? [] : [];
}
function HO(e, t) {
	let n = new Set(BO(e).fixture?.pids ?? []);
	return n.size === 0 ? [] : t.filter((e) => n.has(e.pid));
}
function UO() {
	return {
		id: "gavel-detail",
		match: (e) => BO(e).framework !== "fixture",
		renderDetail: ({ node: e }) => /* @__PURE__ */ (0, z.jsx)(zO, { node: e })
	};
}
function WO(e) {
	return {
		id: "gavel-traces",
		match: (e) => VO(e).length > 0,
		detailTabs: ({ node: t }) => [{
			id: "traces",
			label: "Traces",
			render: () => /* @__PURE__ */ (0, z.jsx)(PO, {
				windows: VO(t),
				traces: e
			})
		}]
	};
}
function GO({ processes: e, onOpenProcess: t }) {
	return {
		id: "gavel-processes",
		match: (t) => HO(t, e).length > 0,
		detailTabs: ({ node: n }) => [{
			id: "processes",
			label: "Processes",
			render: () => /* @__PURE__ */ (0, z.jsx)(MO, {
				processes: HO(n, e),
				onOpenProcess: t
			})
		}]
	};
}
function KO() {
	return {
		id: "gavel-resources",
		match: (e) => {
			let t = BO(e);
			return !!t.fixture_profile || !!t.sql_profile;
		},
		detailTabs: ({ node: e }) => [{
			id: "resources",
			label: "Resources",
			render: () => /* @__PURE__ */ (0, z.jsx)(jO, { node: BO(e) })
		}]
	};
}
// ../../testrunner/ui/dist/lib/components/RunProcesses.js
function qO({ trace: e, selectedKey: t, onSelect: n, hideExited: r, onHideExitedChange: i, expandAll: a, onExpandAllChange: o, stepLinks: s, onOpenStep: c, className: l }) {
	let u = (0, R.useMemo)(() => e.nodes.find((e) => e.key === t) ?? null, [e.nodes, t]), d = u ? s?.get(u.pid) : void 0, f = e.canCollect && ib(e.samples).length > 0, p = !!u && e.goprof.some((e) => e.key === u.key);
	return /* @__PURE__ */ (0, z.jsx)(vn, {
		className: l ?? "h-full min-h-0",
		defaultSplit: 45,
		minLeft: 25,
		minRight: 30,
		leftClass: "border-r-2 border-border bg-muted/30",
		left: /* @__PURE__ */ (0, z.jsx)(Kv, {
			className: "h-full",
			nodes: e.nodes,
			samples: e.samples,
			selectedKey: t,
			onSelect: n,
			expandAll: a,
			onExpandAllChange: o,
			hideExited: r,
			onHideExitedChange: i,
			loading: e.loading,
			...e.error ? { error: e.error } : {}
		}),
		right: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex h-full min-h-0 flex-col",
			children: [
				u && f && /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "flex shrink-0 items-center justify-end gap-2 border-b border-border px-density-4 py-density-1",
					children: [e.refreshError && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "min-w-0 truncate text-xs text-red-700 dark:text-red-400",
						role: "alert",
						title: e.refreshError,
						children: e.refreshError
					}), /* @__PURE__ */ (0, z.jsxs)(N, {
						type: "button",
						size: "sm",
						variant: "outline",
						disabled: e.refreshing,
						title: "Read the open files, sockets, ports and connections of this process in full on the next sample",
						onClick: () => void e.refreshFacets(u.key),
						children: [e.refreshing ? /* @__PURE__ */ (0, z.jsx)(re, { className: "mr-1 animate-spin" }) : /* @__PURE__ */ (0, z.jsx)(tr, { className: "mr-1" }), "Refresh facets"]
					})]
				}),
				/* @__PURE__ */ (0, z.jsx)(Ab, {
					className: "min-h-0 flex-1",
					node: u,
					samples: e.samples,
					stacks: e.stacks,
					...e.canCollect ? { onCollectStack: e.collectStack } : {},
					collecting: e.collecting,
					...e.collectError ? { collectError: e.collectError } : {},
					...d && c ? { links: /* @__PURE__ */ (0, z.jsx)($, {
						title: "Step",
						children: /* @__PURE__ */ (0, z.jsxs)(N, {
							type: "button",
							variant: "link",
							size: "sm",
							className: "h-auto p-0",
							onClick: () => c(d),
							children: [/* @__PURE__ */ (0, z.jsx)(nr, { className: "mr-1" }), d.name]
						})
					}) } : {}
				}),
				u && p && /* @__PURE__ */ (0, z.jsx)("div", {
					className: "max-h-[45%] shrink-0 overflow-y-auto border-t border-border px-density-4 py-density-2",
					"data-go-profiles": "",
					children: /* @__PURE__ */ (0, z.jsxs)(se, {
						title: "Go profiles",
						defaultOpen: !0,
						children: [/* @__PURE__ */ (0, z.jsx)(Fv, {
							records: e.goprof,
							processKey: u.key
						}), e.goprofExportUrl && /* @__PURE__ */ (0, z.jsx)("a", {
							className: "mt-2 inline-block text-xs text-primary hover:underline",
							href: e.goprofExportUrl,
							download: !0,
							children: "Download pprof"
						})]
					})
				})
			]
		})
	});
}
// src/components/tests/RunFailureCandidates.ts
function JO(e) {
	let t = (e.tests ?? []).flatMap((e, t) => XO(e, [t]));
	for (let [n, r] of (e.lint ?? []).entries()) if (!r.skipped) {
		for (let [e, i] of (r.violations ?? []).entries()) {
			let a = ZO(i.file, i.line, i.column), o = i.code || (i.rule?.package && i.rule.method ? `${i.rule.package}:${i.rule.method}` : "") || i.rule?.method || i.rule?.pattern || i.source || r.linter;
			t.push({
				key: `lint:${n}:${e}`,
				group: "lint",
				title: o,
				...a ? { location: a } : {},
				criterion: `Resolve \`${o}\`${a ? ` at \`${a}\`` : ""}${i.message ? `: ${i.message}` : "."}`,
				...i.message ? { detail: i.message } : {}
			});
		}
		if (r.error) {
			let e = r.work_dir;
			t.push({
				key: `linter:${n}`,
				group: "lint",
				title: `${r.linter} failed`,
				...e ? { location: e } : {},
				criterion: `Linter \`${r.linter}\` completes successfully${e ? ` in \`${e}\`` : ""}.`,
				detail: r.error
			});
		}
	}
	return t;
}
function YO(e, t) {
	let n = new Set(t.map((e) => e.group));
	return n.has("tests") && n.has("lint") ? `Fix test and lint failures in ${e}` : n.has("tests") ? `Fix test failures in ${e}` : `Fix lint failures in ${e}`;
}
function XO(e, t) {
	let n = (e.children ?? []).flatMap((e, n) => XO(e, [...t, n]));
	if (n.length > 0 || !e.failed) return n;
	let r = [
		e.package_path || e.package,
		...e.suite ?? [],
		e.name
	].filter(Boolean).join(" › "), i = ZO(e.file, e.line);
	return [{
		key: `test:${t.join(".")}`,
		group: "tests",
		title: r,
		...i ? { location: i } : {},
		criterion: `Test \`${r}\` passes${i ? ` at \`${i}\`` : ""}.`,
		...e.message ? { detail: e.message } : {}
	}];
}
function ZO(e, t, n) {
	return e ? [
		e,
		t,
		n
	].filter((e) => e !== void 0 && e !== 0).join(":") : "";
}
// src/components/tests/CreateTodoFromRunDialog.tsx
function QO({ open: e, projectName: t, projectDir: n, runId: r, candidates: i, onClose: a, onCreated: o }) {
	let [s, c] = (0, R.useState)(/* @__PURE__ */ new Set()), [l, u] = (0, R.useState)(""), [d, f] = (0, R.useState)(""), [p, m] = (0, R.useState)(""), [h, g] = (0, R.useState)(null), _ = Jw(n), v = _.isPending, y = (0, R.useMemo)(() => i.filter((e) => s.has(e.key)), [i, s]);
	(0, R.useEffect)(() => {
		e && (c(new Set(i.map((e) => e.key))), u(YO(t, i)), f(""), _.reset(), m(""), g(null));
	}, [
		i,
		e,
		t,
		r,
		_.reset
	]);
	async function b() {
		if (!v && l.trim() && y.length !== 0) {
			if (!n.trim()) m("Project directory is required to create a todo.");
			else {
				m("");
				try {
					let e = `/projects/${encodeURIComponent(t)}/runs/${encodeURIComponent(r)}`, n = [d.trim(), `_From [Project run \`${r}\`](${e})._`].filter(Boolean).join("\n\n"), i = await _.mutateAsync({
						headers: { "Content-Type": "application/json" },
						body: JSON.stringify({
							title: l.trim(),
							body: n,
							priority: "medium",
							status: "pending",
							criteria: y.map((e) => ({ text: e.criterion }))
						})
					});
					if (!i.todo?.ref) throw Error("Create todo response did not include the created todo.");
					g(i.todo), o?.();
				} catch (e) {
					m(e instanceof Error ? e.message : "Failed to create todo");
				}
			}
		}
	}
	return /* @__PURE__ */ (0, z.jsx)(ot, {
		open: e,
		onClose: a,
		title: h ? "Todo created" : "Create todo from run failures",
		size: "lg",
		footer: h ? /* @__PURE__ */ (0, z.jsx)(N, {
			type: "button",
			onClick: a,
			children: "Done"
		}) : /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex w-full items-center justify-between gap-3",
			children: [/* @__PURE__ */ (0, z.jsxs)("span", {
				className: "text-xs text-muted-foreground",
				children: [
					y.length,
					" of ",
					i.length,
					" failures selected"
				]
			}), /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex gap-2",
				children: [/* @__PURE__ */ (0, z.jsx)(N, {
					type: "button",
					variant: "outline",
					onClick: a,
					children: "Cancel"
				}), /* @__PURE__ */ (0, z.jsxs)(N, {
					type: "button",
					loading: v,
					disabled: !l.trim() || y.length === 0,
					onClick: () => void b(),
					children: [/* @__PURE__ */ (0, z.jsx)(Ae, {}), " Add todo"]
				})]
			})]
		}),
		children: h ? /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "space-y-3",
			children: [/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex items-start gap-2 rounded-md border border-green-200 bg-green-50 p-3 text-sm text-green-800",
				children: [/* @__PURE__ */ (0, z.jsx)(Vt, { className: "mt-0.5 shrink-0 text-green-600" }), /* @__PURE__ */ (0, z.jsxs)("div", { children: [/* @__PURE__ */ (0, z.jsx)("div", {
					className: "font-medium",
					children: h.title
				}), /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "text-xs",
					children: [h.criteria?.length ?? y.length, " acceptance criteria added"]
				})] })]
			}), /* @__PURE__ */ (0, z.jsxs)("a", {
				href: `/todos/${h.ref.split("/").map(encodeURIComponent).join("/")}`,
				className: "inline-flex items-center gap-1 text-sm text-blue-600 hover:underline",
				children: [/* @__PURE__ */ (0, z.jsx)(An, {}), " Open todo"]
			})]
		}) : /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "space-y-4",
			children: [
				p && /* @__PURE__ */ (0, z.jsx)("div", {
					role: "alert",
					className: "text-sm text-destructive",
					children: p
				}),
				/* @__PURE__ */ (0, z.jsx)(gt, {
					label: "Title",
					children: /* @__PURE__ */ (0, z.jsx)("input", {
						"aria-label": "Title",
						className: wD,
						value: l,
						onChange: (e) => u(e.currentTarget.value)
					})
				}),
				/* @__PURE__ */ (0, z.jsx)(gt, {
					label: "Notes",
					children: /* @__PURE__ */ (0, z.jsx)("textarea", {
						"aria-label": "Notes",
						className: `${wD} min-h-20`,
						value: d,
						onChange: (e) => f(e.currentTarget.value)
					})
				}),
				/* @__PURE__ */ (0, z.jsx)("div", {
					className: "divide-y divide-border rounded-md border border-border",
					children: i.map((e) => /* @__PURE__ */ (0, z.jsxs)("label", {
						className: "flex items-start gap-2 px-3 py-2 text-sm",
						children: [/* @__PURE__ */ (0, z.jsx)("input", {
							type: "checkbox",
							className: "mt-0.5",
							"aria-label": `Include ${e.title}`,
							checked: s.has(e.key),
							onChange: () => c((t) => $O(t, e.key))
						}), /* @__PURE__ */ (0, z.jsxs)("span", {
							className: "min-w-0",
							children: [
								/* @__PURE__ */ (0, z.jsx)("span", {
									className: "block font-medium text-foreground",
									children: e.title
								}),
								e.location && /* @__PURE__ */ (0, z.jsx)("span", {
									className: "block font-mono text-xs text-muted-foreground",
									children: e.location
								}),
								e.detail && /* @__PURE__ */ (0, z.jsx)("span", {
									className: "mt-0.5 block whitespace-pre-wrap text-xs text-muted-foreground",
									children: e.detail
								})
							]
						})]
					}, e.key))
				})
			]
		})
	});
}
function $O(e, t) {
	let n = new Set(e);
	return n.has(t) ? n.delete(t) : n.add(t), n;
}
// src/components/tests/runTraces.tsx
function ek({ traces: e, base: t, done: n, active: r }) {
	let [i, a] = (0, R.useState)(null), [o, s] = (0, R.useState)(!1), [c, l] = (0, R.useState)(null), u = EO({
		traces: e,
		done: n,
		base: t,
		...i ? { selectedKey: i } : {}
	}), d = (0, R.useMemo)(() => oO(e, t), [e, t]), f = u.nodes.find((e) => e.isRoot)?.key;
	return (0, R.useEffect)(() => {
		r && i === null && f && a(f);
	}, [
		r,
		i,
		f
	]), {
		trace: u,
		available: !!aO(e),
		traces: d,
		selectedKey: i,
		setSelectedKey: a,
		hideExited: o,
		setHideExited: s,
		expandAll: c,
		setExpandAll: l
	};
}
function tk({ traces: e, processes: t, onOpenProcess: n }) {
	return Bc([
		UO(),
		WO(e),
		GO({
			processes: t,
			onOpenProcess: n
		}),
		KO(),
		...gh().adapters
	]);
}
// src/components/tests/TestRunResults.tsx
function nk(e) {
	return /* @__PURE__ */ (0, z.jsx)(rk, { ...e }, e.runKey);
}
function rk({ traces: e, base: t = "", snapshot: n, done: r, runKey: i, projectName: a, projectDir: o, onTodoCreated: s, emptyMessage: c = "This run has no tests or lint findings." }) {
	let [l, u] = (0, R.useState)(null), [d, f] = (0, R.useState)(Js()), [p, m] = (0, R.useState)(null), [h, g] = (0, R.useState)("tests"), [_, v] = (0, R.useState)($h), [y, b] = (0, R.useState)(eg()), [x, S] = (0, R.useState)(null), [C, w] = (0, R.useState)(null), [T, D] = (0, R.useState)(!1), O = ek({
		traces: e,
		base: t,
		done: r,
		active: h === "processes"
	}), k = n.tests ?? [], ee = (0, R.useMemo)(() => (n.lint ?? []).filter((e) => !e.skipped), [n.lint]), A = k.length > 0, te = !!n.status?.lint_run || ee.length > 0, ne = (0, R.useMemo)(() => Wh(ee), [ee]), j = (0, R.useMemo)(() => Sh(k), [k]), re = (0, R.useMemo)(() => Sh(gc(k, d.status, d.framework)), [k, d]), ie = (0, R.useMemo)(() => Ch(re, l ?? ""), [re, l]), ae = (0, R.useMemo)(() => O.available ? eO(j) : /* @__PURE__ */ new Map(), [O.available, j]), { setSelectedKey: oe } = O, se = (0, R.useCallback)((e) => {
		oe(e), g("processes");
	}, [oe]), ce = (0, R.useCallback)((e) => {
		f(Js()), u(e.routePath), g("tests");
	}, []), le = (0, R.useMemo)(() => tk({
		traces: O.traces,
		processes: O.trace.nodes,
		onOpenProcess: se
	}), [
		O.traces,
		O.trace.nodes,
		se
	]), ue = (0, R.useMemo)(() => OO({
		samples: O.trace.samples,
		nodes: O.trace.nodes
	}), [O.trace.samples, O.trace.nodes]), M = (0, R.useMemo)(() => JO(n), [n]), de = r && M.length > 0;
	return (0, R.useEffect)(() => {
		g(A ? "tests" : "lint");
	}, [A]), !A && !te ? /* @__PURE__ */ (0, z.jsx)(sk, { children: c }) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex h-full flex-col",
		children: [(A && te || O.available || de) && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center gap-1 border-b border-border px-2 py-1.5",
			children: [(A && te || O.available) && /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
				A && /* @__PURE__ */ (0, z.jsxs)(ak, {
					active: h === "tests",
					onClick: () => g("tests"),
					icon: nr,
					children: ["Tests ", /* @__PURE__ */ (0, z.jsx)(ok, { children: ik(n) })]
				}),
				te && /* @__PURE__ */ (0, z.jsxs)(ak, {
					active: h === "lint",
					onClick: () => g("lint"),
					icon: E,
					children: ["Lint ", /* @__PURE__ */ (0, z.jsx)(ok, { children: ne })]
				}),
				O.available && /* @__PURE__ */ (0, z.jsx)(ak, {
					active: h === "processes",
					onClick: () => g("processes"),
					icon: Jt,
					children: "Processes"
				})
			] }), de && /* @__PURE__ */ (0, z.jsxs)(N, {
				type: "button",
				variant: "outline",
				size: "sm",
				className: "ml-auto",
				onClick: () => D(!0),
				children: [/* @__PURE__ */ (0, z.jsx)(Ae, {}), " Create todo"]
			})]
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "min-h-0 flex-1",
			children: h === "processes" && O.available ? /* @__PURE__ */ (0, z.jsx)(qO, {
				trace: O.trace,
				selectedKey: O.selectedKey,
				onSelect: O.setSelectedKey,
				hideExited: O.hideExited,
				onHideExitedChange: O.setHideExited,
				expandAll: O.expandAll,
				onExpandAllChange: O.setExpandAll,
				stepLinks: ae,
				onOpenStep: ce
			}) : h === "tests" && A ? /* @__PURE__ */ (0, z.jsx)(gd, {
				adapters: le,
				tests: re,
				allTests: j,
				selected: ie,
				filters: d,
				expandAll: p,
				done: r,
				runMeta: n.metadata,
				status: n.status,
				title: null,
				fetchProcessMetrics: ue,
				onSelect: (e) => u(e?.route_path ?? null),
				onFiltersChange: f,
				onExpandAllChange: m
			}) : /* @__PURE__ */ (0, z.jsx)(U_, {
				results: ee,
				title: null,
				grouping: _,
				onGroupingChange: v,
				filters: y,
				onFiltersChange: b,
				selected: x,
				onSelect: S,
				expandAll: C,
				onExpandAllChange: w
			})
		})]
	}), /* @__PURE__ */ (0, z.jsx)(QO, {
		open: T,
		projectName: a,
		projectDir: o,
		runId: i,
		candidates: M,
		onClose: () => D(!1),
		onCreated: s
	})] });
}
function ik(e) {
	let t = 0, n = (e) => {
		e.children && e.children.length > 0 ? e.children.forEach(n) : (e.passed || e.failed || e.skipped || e.warned) && (t += 1);
	};
	return (e.tests ?? []).forEach(n), t;
}
function ak({ active: e, onClick: t, icon: n, children: r }) {
	return /* @__PURE__ */ (0, z.jsxs)(N, {
		type: "button",
		variant: "ghost",
		size: "sm",
		onClick: t,
		className: `flex items-center gap-1.5 rounded-md px-2.5 py-1 text-xs transition-colors ${e ? "bg-primary/10 font-medium text-primary" : "text-muted-foreground hover:bg-muted"}`,
		children: [/* @__PURE__ */ (0, z.jsx)(n, {}), r]
	});
}
function ok({ children: e }) {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "tabular-nums text-[10px] text-muted-foreground",
		children: e
	});
}
function sk({ children: e }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex h-full items-center justify-center p-6 text-sm text-muted-foreground",
		children: e
	});
}
// src/components/RunsView.tsx
var ck = {
	"push-check": "Push check",
	agent: "Agent run",
	test: "Test",
	lint: "Lint"
}, lk = {
	succeeded: "success",
	failed: "error",
	provisioning: "info",
	running: "info",
	cancelled: "warning"
}, uk = [
	"queued",
	"provisioning",
	"running"
];
function dk(e) {
	return !e.lost && uk.includes(e.status);
}
var fk = 5e3;
function pk(e) {
	if (e.lost) return "lost";
	let t = e.phase || e.status;
	return e.status === "failed" && e.exitCode !== void 0 ? `${t} (exit ${e.exitCode})` : t;
}
function mk(e) {
	return e.lost ? "warning" : lk[e.status];
}
function hk(e) {
	let t = Math.max(0, Math.floor(e));
	return t < 60 ? `${t}s` : t < 3600 ? `${Math.floor(t / 60)}m ${t % 60}s` : t < 86400 ? `${Math.floor(t / 3600)}h ${Math.floor(t % 3600 / 60)}m` : `${Math.floor(t / 86400)}d ${Math.floor(t % 86400 / 3600)}h`;
}
function gk(e, t) {
	return (new Date(t).getTime() - new Date(e).getTime()) / 1e3;
}
function _k(e) {
	return e?.replace(/^refs\/heads\//, "") ?? "";
}
async function vk(e, t) {
	let n = await fetch(`/api/sandbox-runs/${encodeURIComponent(e)}/log`, { signal: t });
	if (!n.ok) {
		let e = await n.text(), t = e;
		try {
			t = JSON.parse(e);
		} catch {}
		throw Error($t(t, n.status));
	}
	return n.text();
}
function yk(e) {
	return (0, L.useQuery)({
		queryKey: I.sandboxRuns(e),
		queryFn: ({ signal: t }) => Qt({
			url: e ? `/api/sandbox-runs?todo=${encodeURIComponent(e)}` : "/api/sandbox-runs",
			signal: t,
			context: e ? `load the sandbox runs of todo ${e}` : "load sandbox runs"
		}),
		refetchInterval: (e) => (e.state.data ?? []).some(dk) ? fk : !1
	});
}
function bk(e, t) {
	return t === "active" ? dk(e) : t !== "failed" || e.status === "failed" || !!e.lost;
}
function xk({ run: e }) {
	let t = ew();
	return e.lost ? /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: "lost" }) : e.startedAt ? /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: hk(gk(e.startedAt, e.finishedAt ?? t)) }) : /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: e.status === "queued" ? `queued ${hk(gk(e.createdAt, t))}` : "" });
}
function Sk({ runs: e, selectedId: t, onSelect: n }) {
	let [r, i] = (0, R.useState)("all"), a = e.filter((e) => bk(e, r)), o = (e, t) => {
		let r = a[Math.min(a.length - 1, Math.max(0, e + t))];
		r && (n(r.id), document.querySelector(`[data-run-id="${r.id}"]`)?.focus());
	};
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex h-full min-h-0 flex-col",
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "border-b border-border p-2",
			children: /* @__PURE__ */ (0, z.jsx)(ut, {
				"aria-label": "Show runs",
				size: "sm",
				value: r,
				onChange: i,
				options: [
					{
						id: "all",
						label: `All ${e.length}`
					},
					{
						id: "active",
						label: "Active"
					},
					{
						id: "failed",
						label: "Failed"
					}
				]
			})
		}), /* @__PURE__ */ (0, z.jsxs)("div", {
			role: "listbox",
			"aria-label": "Runs",
			className: "min-h-0 flex-1 overflow-y-auto",
			children: [a.length === 0 && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "p-3 text-xs text-muted-foreground",
				children: "No runs match."
			}), a.map((e, r) => /* @__PURE__ */ (0, z.jsxs)("button", {
				type: "button",
				role: "option",
				"data-run-id": e.id,
				"aria-selected": e.id === t,
				onClick: () => n(e.id),
				onKeyDown: (e) => {
					(e.key === "ArrowDown" || e.key === "j") && (e.preventDefault(), o(r, 1)), (e.key === "ArrowUp" || e.key === "k") && (e.preventDefault(), o(r, -1));
				},
				className: `grid w-full grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-2 border-b border-border px-3 py-2 text-left text-xs hover:bg-muted focus-visible:outline-2 focus-visible:outline-primary ${e.id === t ? "bg-primary/10" : ""}`,
				children: [
					mk(e) ? /* @__PURE__ */ (0, z.jsx)(_, {
						status: mk(e),
						size: "sm"
					}) : /* @__PURE__ */ (0, z.jsx)("span", { className: "size-2 rounded-full bg-muted-foreground/40" }),
					/* @__PURE__ */ (0, z.jsxs)("span", {
						className: "truncate",
						children: [
							/* @__PURE__ */ (0, z.jsx)("span", {
								className: "font-medium",
								children: ck[e.kind] ?? e.kind
							}),
							" ",
							/* @__PURE__ */ (0, z.jsx)("span", {
								className: "text-muted-foreground",
								children: e.repo
							})
						]
					}),
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: `tabular-nums ${e.lost ? "text-amber-600" : "text-muted-foreground"}`,
						children: /* @__PURE__ */ (0, z.jsx)(xk, { run: e })
					}),
					/* @__PURE__ */ (0, z.jsxs)("span", {
						className: "col-start-2 col-end-4 truncate text-[11px] text-muted-foreground",
						children: [
							/* @__PURE__ */ (0, z.jsxs)("span", {
								className: "font-mono",
								children: [_k(e.ref), e.sha ? `@${e.sha.slice(0, 7)}` : ""]
							}),
							" · ",
							pk(e),
							" · ",
							/* @__PURE__ */ (0, z.jsx)(h, {
								value: e.createdAt,
								format: "relative"
							})
						]
					})
				]
			}, e.id))]
		})]
	});
}
var Ck = "Still recorded as running past its timeout and the time it had to report back: its job is gone and its record was never closed.";
function wk(e) {
	if (e.lost) return Ck;
	if (e.status === "failed" || e.status === "cancelled") return e.statusMessage ? e.statusMessage : e.exitCode === void 0 ? void 0 : `The job exited with code ${e.exitCode}; the errors are in its log.`;
	if (e.status === "queued") return e.statusMessage || void 0;
}
function Tk(e) {
	return [e.cpuMillicores ? `${e.cpuMillicores / 1e3} CPU` : "", e.memoryBytes ? `${+(e.memoryBytes / 2 ** 30).toFixed(1)} GiB` : ""].filter(Boolean).join(" · ");
}
var Ek = /\b(error|err|fail(ed|ure)?|panic|fatal)\b|^--- FAIL|exit status [1-9]/i;
function Dk({ run: e }) {
	let [t, n] = (0, R.useState)(!1), r = (0, L.useQuery)({
		queryKey: [...I.sandboxRunLog(e.id), e.status],
		queryFn: ({ signal: t }) => vk(e.id, t),
		retry: !1
	}), i = (0, R.useMemo)(() => t && r.data ? r.data.split("\n").filter((e) => Ek.test(e)).join("\n") : r.data, [t, r.data]);
	return r.error ? /* @__PURE__ */ (0, z.jsxs)("p", {
		className: "text-xs text-muted-foreground",
		children: [dk(e) ? "The log is kept once the run ends. " : "", r.error.message]
	}) : r.data === void 0 ? /* @__PURE__ */ (0, z.jsx)("p", {
		className: "text-xs text-muted-foreground",
		children: "Loading the log…"
	}) : /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-h-0 flex-col gap-2",
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center justify-between gap-2",
			children: [/* @__PURE__ */ (0, z.jsx)(ut, {
				"aria-label": "Log lines",
				size: "sm",
				value: t ? "errors" : "all",
				onChange: (e) => n(e === "errors"),
				options: [{
					id: "all",
					label: "All lines"
				}, {
					id: "errors",
					label: "Errors"
				}]
			}), /* @__PURE__ */ (0, z.jsx)(N, {
				variant: "outline",
				size: "sm",
				onClick: () => {
					let t = URL.createObjectURL(new Blob([r.data], { type: "text/plain" }));
					Object.assign(document.createElement("a"), {
						href: t,
						download: `run-${e.id}.log`
					}).click(), URL.revokeObjectURL(t);
				},
				children: "Download"
			})]
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			role: "log",
			children: i ? /* @__PURE__ */ (0, z.jsx)(Zr, {
				logs: i,
				maxHeight: "60vh",
				variant: "terminal"
			}) : /* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "No error lines in this log."
			})
		})]
	});
}
var Ok = {
	...lk,
	waiting: "info",
	stopping: "warning",
	assigned: "info"
};
function kk({ run: e }) {
	let t = ew(), n = e.events ?? [], [r, i] = (0, R.useState)();
	if (n.length === 0) return null;
	let a = r !== void 0 && r < n.length ? r : void 0, o = a === void 0 ? void 0 : n[a], s = (e, t) => /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "flex items-center gap-0.5 px-0.5 text-[11px] tabular-nums text-muted-foreground",
		children: [
			"+",
			hk(gk(e, t)),
			/* @__PURE__ */ (0, z.jsx)("span", {
				"aria-hidden": !0,
				children: "›"
			})
		]
	});
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex flex-col gap-1.5",
		children: [
			/* @__PURE__ */ (0, z.jsxs)("ol", {
				"aria-label": "Run events",
				className: "flex flex-wrap items-center gap-y-1 text-xs",
				children: [n.map((e, t) => /* @__PURE__ */ (0, z.jsxs)("li", {
					className: "flex items-center",
					children: [t > 0 && s(n[t - 1].at, e.at), /* @__PURE__ */ (0, z.jsxs)("button", {
						type: "button",
						"aria-pressed": t === a,
						onClick: () => i(t === a ? void 0 : t),
						title: e.message,
						className: `flex items-center gap-1.5 rounded-full px-2 py-0.5 ring-1 ring-inset ring-border hover:bg-muted focus-visible:outline-2 focus-visible:outline-primary ${t === a ? "bg-muted" : ""}`,
						children: [
							Ok[e.kind] ? /* @__PURE__ */ (0, z.jsx)(_, {
								status: Ok[e.kind],
								size: "sm"
							}) : /* @__PURE__ */ (0, z.jsx)("span", { className: "size-2 rounded-full bg-muted-foreground/40" }),
							e.kind,
							e.source !== "gavel" && /* @__PURE__ */ (0, z.jsx)("span", {
								className: "text-[11px] text-muted-foreground",
								children: e.source
							})
						]
					})]
				}, t)), dk(e) && /* @__PURE__ */ (0, z.jsxs)("li", {
					className: "flex items-center",
					children: [s(n[n.length - 1].at, t), /* @__PURE__ */ (0, z.jsx)("span", {
						className: "text-[11px] text-muted-foreground",
						children: "now"
					})]
				})]
			}),
			o && /* @__PURE__ */ (0, z.jsxs)("p", {
				className: "text-xs text-muted-foreground",
				children: [
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "text-foreground",
						children: o.kind
					}),
					" ",
					/* @__PURE__ */ (0, z.jsx)(h, {
						value: o.at,
						format: "short"
					}),
					": ",
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "break-words",
						children: o.message || "—"
					})
				]
			}),
			o?.data && Object.keys(o.data).length > 0 && /* @__PURE__ */ (0, z.jsx)("section", {
				"aria-label": `${o.kind} details`,
				className: "text-xs",
				children: /* @__PURE__ */ (0, z.jsx)(Fe, {
					data: o.data,
					defaultOpenDepth: 1
				})
			})
		]
	});
}
function Ak({ run: e, resultRuns: t }) {
	let [n, r] = (0, R.useState)(t[t.length - 1]), i = e.repo ?? "", a = (0, L.useQuery)({
		queryKey: [
			"ci-runs",
			i,
			n
		],
		queryFn: ({ signal: t }) => Qt({
			url: `/api/projects/${encodeURIComponent(i)}/ci-runs/${encodeURIComponent(n)}`,
			signal: t,
			context: `load the results of run ${e.id}`
		})
	});
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex flex-col gap-2",
		children: [
			t.length > 1 && /* @__PURE__ */ (0, z.jsx)(ut, {
				"aria-label": "Results",
				size: "sm",
				value: n,
				onChange: r,
				options: t.map((e) => ({
					id: e,
					label: e
				}))
			}),
			a.error && /* @__PURE__ */ (0, z.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: a.error.message
			}),
			!a.data && !a.error && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-muted-foreground",
				children: "Loading results…"
			}),
			a.data && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "h-[70vh] min-h-0 rounded border border-border",
				children: /* @__PURE__ */ (0, z.jsx)(nk, {
					snapshot: a.data,
					done: !0,
					runKey: n,
					projectName: i,
					projectDir: e.repoId ? `repo:${e.repoId}` : ""
				})
			})
		]
	});
}
function jk({ run: e }) {
	let t = e.resultRuns ?? [], [n, r] = (0, R.useState)(t.length > 0 ? "results" : "log"), i = wk(e), a = e.spec?.args?.join(" ");
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex flex-col gap-4 p-4 text-sm",
		children: [
			/* @__PURE__ */ (0, z.jsxs)("header", {
				className: "flex items-start justify-between gap-2",
				children: [/* @__PURE__ */ (0, z.jsxs)("div", {
					className: "min-w-0 flex-1",
					children: [
						/* @__PURE__ */ (0, z.jsxs)("div", {
							className: "flex items-center gap-2",
							children: [
								mk(e) && /* @__PURE__ */ (0, z.jsx)(_, {
									status: mk(e),
									label: pk(e)
								}),
								!mk(e) && /* @__PURE__ */ (0, z.jsx)("span", {
									className: "text-muted-foreground",
									children: pk(e)
								}),
								/* @__PURE__ */ (0, z.jsxs)("h2", {
									className: "font-medium",
									children: [
										ck[e.kind] ?? e.kind,
										" · ",
										e.repo
									]
								})
							]
						}),
						i && /* @__PURE__ */ (0, z.jsx)("p", {
							title: i,
							className: `mt-0.5 truncate text-xs ${e.status === "failed" || e.lost ? "text-red-700" : "text-muted-foreground"}`,
							children: i
						}),
						/* @__PURE__ */ (0, z.jsxs)("p", {
							className: "mt-0.5 text-xs text-muted-foreground",
							children: [/* @__PURE__ */ (0, z.jsxs)("span", {
								className: "font-mono",
								children: [_k(e.ref), e.sha ? `@${e.sha.slice(0, 7)}` : ""]
							}), e.user ? ` · by ${e.user}` : ""]
						})
					]
				}), /* @__PURE__ */ (0, z.jsx)(an, {
					value: e.id,
					label: "Copy run ID"
				})]
			}),
			/* @__PURE__ */ (0, z.jsx)(kk, { run: e }),
			/* @__PURE__ */ (0, z.jsx)("dl", {
				className: "grid grid-cols-2 gap-x-6 gap-y-2 text-xs sm:grid-cols-3 xl:grid-cols-4",
				children: [
					{
						label: "Created",
						value: /* @__PURE__ */ (0, z.jsx)(h, {
							value: e.createdAt,
							format: "short"
						})
					},
					{
						label: "Started",
						value: e.startedAt ? /* @__PURE__ */ (0, z.jsx)(h, {
							value: e.startedAt,
							format: "short"
						}) : "—"
					},
					{
						label: "Finished",
						value: e.finishedAt ? /* @__PURE__ */ (0, z.jsx)(h, {
							value: e.finishedAt,
							format: "short"
						}) : "—"
					},
					{
						label: "Size",
						value: Tk(e)
					},
					{
						label: "Timeout",
						value: e.timeoutSeconds ? hk(e.timeoutSeconds) : void 0
					},
					{
						label: "Template",
						value: e.template,
						mono: !0
					},
					{
						label: "Backend",
						value: e.backend
					},
					{
						label: "Job",
						value: e.backendRef,
						mono: !0
					},
					{
						label: "Args",
						value: a,
						mono: !0
					},
					{
						label: "Step",
						value: e.spec?.step
					},
					{
						label: "Todo",
						value: e.todoTitle
					},
					{
						label: "PR",
						value: e.spec?.pr && /* @__PURE__ */ (0, z.jsx)("a", {
							className: "text-primary hover:underline",
							href: e.spec.pr,
							target: "_blank",
							rel: "noreferrer",
							children: e.spec.pr.replace(/^https:\/\/github\.com\//, "")
						})
					}
				].filter((e) => e.value).map((e) => /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "min-w-0",
					children: [/* @__PURE__ */ (0, z.jsx)("dt", {
						className: "text-muted-foreground",
						children: e.label
					}), /* @__PURE__ */ (0, z.jsx)("dd", {
						className: `truncate ${e.mono ? "font-mono" : ""}`,
						title: typeof e.value == "string" ? e.value : void 0,
						children: e.value
					})]
				}, e.label))
			}),
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex flex-col gap-3",
				children: [/* @__PURE__ */ (0, z.jsx)(Xe, {
					tabs: [
						...t.length > 0 ? [{
							id: "results",
							label: "Results"
						}] : [],
						{
							id: "log",
							label: "Log"
						},
						{
							id: "spec",
							label: "Spec"
						}
					],
					value: n,
					onChange: r
				}), n === "results" && t.length > 0 ? /* @__PURE__ */ (0, z.jsx)(Ak, {
					run: e,
					resultRuns: t
				}) : n === "spec" ? /* @__PURE__ */ (0, z.jsx)(Fe, {
					data: e.spec ?? {},
					defaultOpenDepth: 2
				}) : /* @__PURE__ */ (0, z.jsx)(Dk, { run: e })]
			})
		]
	});
}
function Mk({ selectedId: e, onSelect: t }) {
	let n = yk(), r = (n.data ?? []).find((t) => t.id === e);
	return n.error ? /* @__PURE__ */ (0, z.jsx)("p", {
		role: "alert",
		className: "p-4 text-sm text-red-600",
		children: n.error.message
	}) : n.data ? n.data.length === 0 ? /* @__PURE__ */ (0, z.jsx)("p", {
		className: "p-4 text-sm text-muted-foreground",
		children: "No sandbox runs yet. Pushes and hosted agent runs show up here."
	}) : /* @__PURE__ */ (0, z.jsx)(vn, {
		className: "h-full min-h-0",
		defaultSplit: 28,
		minLeft: 18,
		minRight: 40,
		leftClass: "border-r border-border",
		left: /* @__PURE__ */ (0, z.jsx)(Sk, {
			runs: n.data,
			selectedId: e,
			onSelect: t
		}),
		right: r ? /* @__PURE__ */ (0, z.jsx)(jk, { run: r }, r.id) : /* @__PURE__ */ (0, z.jsx)(ie, {
			label: e ? "This run is not in the list" : "Select a run",
			description: "Its status, timing, details and log show here."
		})
	}) : /* @__PURE__ */ (0, z.jsx)("p", {
		className: "p-4 text-sm text-muted-foreground",
		children: "Loading runs…"
	});
}
// src/components/SandboxSize.tsx
var Nk = 2 ** 30, Pk = "w-28 rounded border border-border bg-background px-2 py-1 text-sm";
function Fk(e) {
	return String(Number(e.toFixed(2)));
}
function Ik(e) {
	return `${Fk(e.cpuMillicores / 1e3)} CPU · ${Fk(e.memoryBytes / Nk)} GiB`;
}
function Lk(e) {
	return e instanceof Error ? e.message : String(e);
}
function Rk({ className: e, header: t, url: n, queryKey: r, canEdit: i, notes: a, hideWithoutSizes: o, changes: s = [] }) {
	let c = (0, L.useQueryClient)(), l = (0, L.useQuery)({
		queryKey: r,
		queryFn: ({ signal: e }) => Qt({
			url: n,
			signal: e,
			context: "load the organization's sandbox size"
		}),
		retry: !1
	}), [u, d] = (0, R.useState)(""), [f, p] = (0, R.useState)(""), m = (e) => (c.setQueryData(r, e), Promise.all(s.map((e) => c.invalidateQueries({ queryKey: e })))), h = (0, L.useMutation)({
		mutationFn: () => nn({
			url: n,
			method: "PUT",
			context: "save the sandbox size",
			body: {
				cpuMillicores: Math.round(Number(u) * 1e3),
				memoryBytes: Math.round(Number(f) * Nk)
			}
		}),
		onSuccess: m
	}), g = (0, L.useMutation)({
		mutationFn: () => nn({
			url: n,
			method: "DELETE",
			context: "return to the default sandbox size"
		}),
		onSuccess: m
	});
	if (o && l.error instanceof rn && l.error.status === 404) return null;
	let _ = l.data, v = l.error ?? h.error ?? g.error, y = u && f ? {
		cpu: Number(u),
		memory: Number(f)
	} : null;
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		className: e,
		children: [
			t,
			_ && /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
				_.size ? /* @__PURE__ */ (0, z.jsx)("p", { children: `${Ik(_.size)} per environment, set for this organization` }) : _.default && /* @__PURE__ */ (0, z.jsx)("p", { children: `${Ik(_.default)} per environment, the default` }),
				_.size && _.default && /* @__PURE__ */ (0, z.jsx)("p", {
					className: "text-muted-foreground",
					children: `The default is ${Ik(_.default)}.`
				}),
				_.defaultError && /* @__PURE__ */ (0, z.jsx)("p", {
					className: "text-muted-foreground",
					children: `gavel couldn't read the default: ${_.defaultError}`
				}),
				a?.(_, y),
				i(_) && /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)("p", {
					className: "text-muted-foreground",
					children: "A new size rebuilds the organization's sticky sandboxes, so their caches start empty, before their next run."
				}), /* @__PURE__ */ (0, z.jsxs)("form", {
					className: "flex flex-wrap items-end gap-3",
					onSubmit: (e) => {
						e.preventDefault(), h.mutate();
					},
					children: [
						/* @__PURE__ */ (0, z.jsxs)("label", {
							className: "flex flex-col gap-1",
							children: [/* @__PURE__ */ (0, z.jsx)("span", { children: "CPU (cores)" }), /* @__PURE__ */ (0, z.jsx)("input", {
								className: Pk,
								type: "number",
								min: "0.1",
								step: "0.1",
								value: u,
								onChange: (e) => d(e.target.value)
							})]
						}),
						/* @__PURE__ */ (0, z.jsxs)("label", {
							className: "flex flex-col gap-1",
							children: [/* @__PURE__ */ (0, z.jsx)("span", { children: "Memory (GiB)" }), /* @__PURE__ */ (0, z.jsx)("input", {
								className: Pk,
								type: "number",
								min: "0.25",
								step: "0.25",
								value: f,
								onChange: (e) => p(e.target.value)
							})]
						}),
						/* @__PURE__ */ (0, z.jsx)(N, {
							type: "submit",
							disabled: h.isPending || !u || !f,
							children: "Save size"
						}),
						_.size && /* @__PURE__ */ (0, z.jsx)(N, {
							type: "button",
							variant: "ghost",
							disabled: g.isPending,
							onClick: () => g.mutate(),
							children: "Use the default"
						})
					]
				})] })
			] }),
			v && /* @__PURE__ */ (0, z.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: Lk(v)
			})
		]
	});
}
// src/components/usage/format.ts
var zk = {
	cpu: "CPU",
	memory: "Memory",
	tokens: "Tokens",
	usd: "Model cost",
	storage: "Storage"
}, Bk = [
	{
		value: "now/M",
		label: "This month",
		period: "this month"
	},
	{
		value: "now-30d",
		label: "Last 30 days",
		period: "in the last 30 days"
	},
	{
		value: "now/w",
		label: "This week",
		period: "this week"
	},
	{
		value: "now/d",
		label: "Today",
		period: "today"
	}
], Vk = new Intl.NumberFormat("en-US"), Hk = new Intl.NumberFormat("en-US", {
	style: "currency",
	currency: "USD"
});
function Uk(e) {
	return String(Number(e.toFixed(1)));
}
function Wk(e, t) {
	return e === "cpu" ? t === "concurrent" ? "cores" : "core-hours" : e === "memory" ? t === "concurrent" ? "GiB" : "GiB-hours" : e === "storage" ? "GiB" : e === "tokens" ? "tokens" : "USD";
}
function Gk(e, t, n) {
	return e === "usd" ? Hk.format(n) : e === "tokens" ? `${Vk.format(Math.round(n))} tokens` : `${Uk(n)} ${Wk(e, t)}`;
}
function Kk(e, t) {
	return t !== void 0 && e.resource === t.resource && e.kind === t.kind && (e.model ?? "") === (t.model ?? "");
}
function qk(e) {
	let t = e.kind === "concurrent" ? "at once" : Bk.find((t) => t.value === e.window)?.period ?? `since ${e.window}`;
	return `${zk[e.resource]}${e.model ? ` for ${e.model}` : ""} ${t}`;
}
function Jk(e) {
	return e.resource === "usd" ? `${Hk.format(e.used)} of ${Hk.format(e.amount)}` : e.resource === "tokens" ? `${Vk.format(e.used)} of ${Vk.format(e.amount)} tokens` : `${Uk(e.used)} of ${Uk(e.amount)} ${Wk(e.resource, e.kind)}`;
}
function Yk(e) {
	return e instanceof Error ? e.message : String(e);
}
// src/components/usage/series.ts
var Xk = 2 ** 30;
function Zk(e, t) {
	switch (t) {
		case "cpu": return e.coreSeconds / 3600;
		case "memory": return e.gibSeconds / 3600;
		case "tokens": return e.models.reduce((e, t) => e + t.counted, 0);
		case "usd": return e.models.reduce((e, t) => e + t.costUSD, 0);
	}
}
function Qk(e, t) {
	if (t === "storage") return e.buckets.map((e) => ({
		at: Date.parse(e.start),
		value: e.storageBytes === void 0 ? null : e.storageBytes / Xk
	}));
	let n = [...e.buckets.slice(1).map((e) => e.start), e.to], r = 0;
	return [{
		at: Date.parse(e.from),
		value: 0
	}, ...e.buckets.map((e, i) => (r += Zk(e, t), {
		at: Date.parse(n[i]),
		value: r
	}))];
}
function $k(e, t) {
	let n = t.getUTCFullYear(), r = t.getUTCMonth(), i = t.getUTCDate();
	switch (e.trim()) {
		case "now/M": return new Date(Date.UTC(n, r + 1, 1));
		case "now/w": return new Date(Date.UTC(n, r, i + 7 - (t.getUTCDay() + 6) % 7));
		case "now/d": return new Date(Date.UTC(n, r, i + 1));
		default: return;
	}
}
function eA(e, t) {
	let n = t.getUTCFullYear(), r = t.getUTCMonth(), i = t.getUTCDate(), a = 864e5, o = (e) => new Date(e).toISOString().replace(".000Z", "Z");
	switch (e.trim()) {
		case "now/M": return {
			from: o(Date.UTC(n, r - 1, 1)),
			to: o(Date.UTC(n, r, 1)),
			period: "last month"
		};
		case "now/w": {
			let e = Date.UTC(n, r, i - (t.getUTCDay() + 6) % 7);
			return {
				from: o(e - 7 * a),
				to: o(e),
				period: "last week"
			};
		}
		case "now/d": return {
			from: o(Date.UTC(n, r, i - 1)),
			to: o(Date.UTC(n, r, i)),
			period: "yesterday"
		};
		case "now-30d": {
			let e = Date.UTC(n, r, i, t.getUTCHours()) - 30 * a;
			return {
				from: o(e - 30 * a),
				to: o(e),
				period: "in the 30 days before"
			};
		}
		default: return;
	}
}
function tA(e, t, n, r) {
	return n > t ? e * (r - t) / (n - t) : e;
}
// src/components/usage/BudgetDialog.tsx
var nA = [
	"cpu",
	"memory",
	"storage",
	"tokens",
	"usd"
], rA = 2 ** 30, iA = "rounded border border-border bg-background px-2 py-1.5 text-sm";
function aA(e, t, n) {
	return `/api/budgets/${e}/${t}${n ? `?model=${encodeURIComponent(n)}` : ""}`;
}
function oA(e) {
	return (0, L.useQuery)({
		queryKey: I.models(e),
		queryFn: ({ signal: t }) => Qt({
			url: e ? `/api/models?pattern=${encodeURIComponent(e)}` : "/api/models",
			signal: t,
			context: "load the models a budget can name"
		})
	});
}
function sA(e, t) {
	return e === "storage" ? "Once reached, it refuses new sticky sandboxes; the ones there go on serving runs." : t === "concurrent" ? "A run that would take the organization over it waits its turn for room, and fails if none comes in time." : e === "tokens" || e === "usd" ? "Once used up, it refuses new agent runs and stops the running ones, saying why; jobs call no models and go on." : "Once used up, it refuses new runs and stops the running ones, saying why, until its window moves on.";
}
function cA(e, t, n, r) {
	return n >= r ? e === "storage" ? {
		text: "Already over: saving it refuses new sticky sandboxes now.",
		color: "#b91c1c"
	} : t === "concurrent" ? {
		text: "Already over: new runs wait for room until running ones finish.",
		color: "#b91c1c"
	} : {
		text: "Already used up: saving it refuses new runs and stops running ones now.",
		color: "#b91c1c"
	} : n >= r * .8 ? {
		text: "Near it already.",
		color: "#b45309"
	} : {
		text: "Within it so far.",
		color: "#15803d"
	};
}
function lA({ budget: e, onClose: t }) {
	let n = (0, L.useQueryClient)(), [r, i] = (0, R.useState)(e?.resource ?? "cpu"), [a, o] = (0, R.useState)(e?.kind ?? "cumulative"), [s, c] = (0, R.useState)(e ? String(e.amount) : ""), [l, u] = (0, R.useState)(e?.window ?? Bk[0].value), [d, f] = (0, R.useState)(e?.model ?? ""), p = r === "cpu" || r === "memory", m = p ? a : r === "storage" ? "concurrent" : "cumulative", h = r === "tokens" || r === "usd", g = h ? d.trim() : "", _ = (0, L.useMutation)({
		mutationFn: () => nn({
			url: aA(r, m, g || void 0),
			method: "PUT",
			context: "set the budget",
			body: m === "cumulative" ? {
				amount: Number(s),
				window: l
			} : { amount: Number(s) }
		}),
		onSuccess: async () => {
			await n.invalidateQueries({ queryKey: I.budgets() }), t();
		}
	}), v = e ? `Edit the ${qk(e)} budget` : "Add a budget";
	return /* @__PURE__ */ (0, z.jsx)(ot, {
		open: !0,
		onClose: t,
		title: v,
		size: "md",
		footer: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center justify-end gap-2",
			children: [/* @__PURE__ */ (0, z.jsx)(N, {
				variant: "outline",
				onClick: t,
				children: "Cancel"
			}), /* @__PURE__ */ (0, z.jsx)(N, {
				onClick: () => _.mutate(),
				loading: _.isPending,
				disabled: s === "",
				children: "Save budget"
			})]
		}),
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex flex-col gap-5 text-sm",
			children: [
				!e && /* @__PURE__ */ (0, z.jsxs)("fieldset", {
					className: "flex flex-col gap-2",
					children: [/* @__PURE__ */ (0, z.jsx)("legend", {
						className: "mb-2 font-semibold",
						children: "What it caps"
					}), /* @__PURE__ */ (0, z.jsx)("div", {
						className: "flex flex-wrap gap-2",
						children: nA.map((e) => /* @__PURE__ */ (0, z.jsx)(N, {
							type: "button",
							variant: e === r ? "default" : "outline",
							"aria-pressed": e === r,
							onClick: () => i(e),
							children: zk[e]
						}, e))
					})]
				}),
				!e && p && /* @__PURE__ */ (0, z.jsxs)("fieldset", {
					className: "flex flex-col gap-2",
					children: [/* @__PURE__ */ (0, z.jsx)("legend", {
						className: "mb-2 font-semibold",
						children: "How it caps"
					}), /* @__PURE__ */ (0, z.jsx)("div", {
						className: "grid grid-cols-2 gap-2",
						children: [[
							"cumulative",
							"Total over a window",
							`${Wk(r, "cumulative")} spent in a window`
						], [
							"concurrent",
							"At once",
							`${Wk(r, "concurrent")} across running runs`
						]].map(([e, t, n]) => /* @__PURE__ */ (0, z.jsxs)(N, {
							variant: "outline",
							type: "button",
							"aria-pressed": m === e,
							onClick: () => o(e),
							className: `h-auto flex-col items-start justify-start gap-0.5 whitespace-normal rounded-lg p-3 text-left font-normal ${m === e ? "border-2 border-primary" : "border-border"}`,
							children: [/* @__PURE__ */ (0, z.jsx)("span", {
								className: "block font-semibold",
								children: t
							}), /* @__PURE__ */ (0, z.jsx)("span", {
								className: "text-xs text-muted-foreground",
								children: n
							})]
						}, e))
					})]
				}),
				/* @__PURE__ */ (0, z.jsxs)("div", {
					className: "flex flex-wrap gap-4",
					children: [/* @__PURE__ */ (0, z.jsxs)("label", {
						className: "flex flex-1 basis-44 flex-col gap-1.5",
						children: [/* @__PURE__ */ (0, z.jsx)("span", {
							className: "font-semibold",
							children: `Amount (${Wk(r, m)})`
						}), /* @__PURE__ */ (0, z.jsx)("input", {
							className: iA,
							type: "number",
							min: "0",
							step: "any",
							"aria-label": `Amount (${Wk(r, m)})`,
							value: s,
							onChange: (e) => c(e.target.value)
						})]
					}), m === "cumulative" && /* @__PURE__ */ (0, z.jsxs)("label", {
						className: "flex flex-1 basis-44 flex-col gap-1.5",
						children: [/* @__PURE__ */ (0, z.jsx)("span", {
							className: "font-semibold",
							children: "Window"
						}), /* @__PURE__ */ (0, z.jsx)(fe, {
							"aria-label": "Budget window",
							value: l,
							onChange: (e) => u(e.target.value),
							children: Bk.map((e) => /* @__PURE__ */ (0, z.jsx)("option", {
								value: e.value,
								children: e.label
							}, e.value))
						})]
					})]
				}),
				h && !e && /* @__PURE__ */ (0, z.jsx)(fA, {
					pattern: d,
					onChange: f
				}),
				h && e && /* @__PURE__ */ (0, z.jsx)("p", { children: e.model ? `Counts the calls of the models matching ${e.model}.` : "Counts every model's calls." }),
				/* @__PURE__ */ (0, z.jsx)(dA, {
					resource: r,
					kind: m,
					amount: Number(s),
					window: l,
					pattern: g
				}),
				/* @__PURE__ */ (0, z.jsx)("p", {
					className: "text-muted-foreground",
					children: sA(r, m)
				}),
				_.error && /* @__PURE__ */ (0, z.jsx)("p", {
					role: "alert",
					className: "text-destructive",
					children: Yk(_.error)
				})
			]
		})
	});
}
function uA(e, t, n, r, i) {
	return `${Gk(e, t, n)} ${i}: ${Math.round(n / r * 100)}% of this budget.`;
}
function dA({ resource: e, kind: t, amount: n, window: r, pattern: i }) {
	let a = `window=${encodeURIComponent(r)}${i ? `&model=${encodeURIComponent(i)}` : ""}`, o = (0, L.useQuery)({
		queryKey: I.usageSeries("/api/usage/series", a),
		queryFn: ({ signal: e }) => Qt({
			url: `/api/usage/series?${a}`,
			signal: e,
			context: "load what the organization used in the window"
		}),
		enabled: t === "cumulative"
	}), s = t === "cumulative" ? eA(r, /* @__PURE__ */ new Date()) : void 0, c = s ? `from=${encodeURIComponent(s.from)}&to=${encodeURIComponent(s.to)}${i ? `&model=${encodeURIComponent(i)}` : ""}` : "", l = (0, L.useQuery)({
		queryKey: I.usageSeries("/api/usage/series", c),
		queryFn: ({ signal: e }) => Qt({
			url: `/api/usage/series?${c}`,
			signal: e,
			context: "load what the organization used in the window before"
		}),
		enabled: c !== ""
	}), u = (0, L.useQuery)({
		queryKey: I.usage("now/M"),
		queryFn: ({ signal: e }) => Qt({
			url: "/api/usage?window=now%2FM",
			signal: e,
			context: "load the organization's usage"
		}),
		enabled: t === "concurrent"
	}), d, f = "";
	if (t === "cumulative" && o.data) d = Qk(o.data.series, e).at(-1)?.value ?? 0, f = `used ${Bk.find((e) => e.value === r)?.period ?? `since ${r}`}`;
	else if (t === "concurrent" && u.data) {
		let t = u.data.usage;
		d = e === "storage" ? t.storageBytes / rA : e === "cpu" ? t.compute.running.cpuMillicores / 1e3 : t.compute.running.memoryBytes / rA, f = e === "storage" ? "held by the sticky sandboxes now" : "held by running runs now";
	}
	let p = o.error ?? u.error;
	if (d === void 0 || !(n > 0)) return p ? /* @__PURE__ */ (0, z.jsx)("p", {
		role: "alert",
		className: "text-destructive",
		children: Yk(p)
	}) : null;
	let m = cA(e, t, d, n);
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		"aria-label": "Against what this organization uses",
		className: "flex flex-col gap-2 rounded-lg border border-border bg-muted/40 p-4",
		children: [
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "font-semibold",
				children: "Against what this organization uses"
			}),
			/* @__PURE__ */ (0, z.jsx)("div", {
				"aria-hidden": !0,
				className: "h-2.5 overflow-hidden rounded bg-muted",
				children: /* @__PURE__ */ (0, z.jsx)("div", {
					className: "h-2.5",
					style: {
						width: `${Math.min(100, d / n * 100)}%`,
						background: m.color
					}
				})
			}),
			/* @__PURE__ */ (0, z.jsx)("span", { children: uA(e, t, d, n, f) }),
			s && l.data && /* @__PURE__ */ (0, z.jsx)("span", { children: uA(e, t, Qk(l.data.series, e).at(-1)?.value ?? 0, n, `used ${s.period}`) }),
			/* @__PURE__ */ (0, z.jsx)("span", {
				style: { color: m.color },
				children: m.text
			})
		]
	});
}
function fA({ pattern: e, onChange: t }) {
	let n = oA(""), r = oA(e.trim()), i = e.trim() ? r.data?.matches : void 0;
	return /* @__PURE__ */ (0, z.jsxs)("label", {
		className: "flex flex-col gap-1.5",
		children: [
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "font-semibold",
				children: "Models"
			}),
			/* @__PURE__ */ (0, z.jsx)("input", {
				className: `${iA} font-mono`,
				"aria-label": "Models",
				list: "budget-models",
				placeholder: "every model, or claude-opus-*",
				value: e,
				onChange: (e) => t(e.target.value)
			}),
			/* @__PURE__ */ (0, z.jsx)("datalist", {
				id: "budget-models",
				children: n.data?.models.map((e) => /* @__PURE__ */ (0, z.jsx)("option", {
					value: e.id,
					children: e.label ?? e.id
				}, e.id))
			}),
			/* @__PURE__ */ (0, z.jsxs)("span", {
				className: "text-xs text-muted-foreground",
				children: [
					!e.trim() && "Counts every model's calls.",
					i && i.length > 0 && `Counts the calls of ${i.join(", ")}.`,
					i && i.length === 0 && "Matches no model known yet; it counts the calls of one that matches once one is made."
				]
			})
		]
	});
}
// src/components/usage/ResourceCards.tsx
var pA = [
	"cpu",
	"memory",
	"storage",
	"tokens",
	"usd"
], mA = 2 ** 30;
function hA(e, t) {
	let n = e.filter((e) => e.resource === t && !e.model);
	return n.find((e) => e.kind === "cumulative") ?? n.find((e) => e.kind === "concurrent");
}
function gA(e, t) {
	switch (t) {
		case "cpu": return e.compute.coreSeconds / 3600;
		case "memory": return e.compute.gibSeconds / 3600;
		case "storage": return e.storageBytes / mA;
		case "tokens": return e.tokens.counted;
		case "usd": return e.costUSD;
	}
}
function _A(e) {
	let t = e.used / e.amount;
	return t >= 1 ? {
		label: "Used up",
		color: "#b91c1c"
	} : t >= .8 ? {
		label: "Near its limit",
		color: "#b45309"
	} : {
		label: "Within budget",
		color: "#15803d"
	};
}
function vA(e) {
	return e.kind === "concurrent" ? "at once" : Bk.find((t) => t.value === e.window)?.period ?? `since ${e.window}`;
}
function yA({ budgets: e, usage: t, selected: n, onPick: r }) {
	return /* @__PURE__ */ (0, z.jsx)("section", {
		"aria-label": "Resources",
		className: "grid grid-cols-[repeat(auto-fit,minmax(8rem,1fr))] gap-2",
		children: pA.map((i) => {
			let a = hA(e, i), o = a?.kind ?? (i === "storage" ? "concurrent" : "cumulative"), s = a ? a.used : gA(t, i), c = a ? _A(a) : {
				label: "No budget",
				color: "var(--muted-foreground, #4b5563)"
			}, l = a ? `of ${Gk(i, o, a.amount)} ${vA(a)}` : i === "storage" ? "held now" : "this month", u = a ? Math.min(100, a.used / a.amount * 100) : 0;
			return /* @__PURE__ */ (0, z.jsxs)(N, {
				variant: "outline",
				type: "button",
				"aria-pressed": n === i,
				onClick: () => r(i),
				className: `h-auto flex-col items-stretch justify-start gap-1 whitespace-normal rounded-lg p-2.5 text-left font-normal ${n === i ? "border-2 border-primary" : "border-border"}`,
				children: [
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "text-[11px] font-semibold uppercase tracking-wide text-muted-foreground",
						children: zk[i]
					}),
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "text-base font-semibold",
						children: Gk(i, o, s)
					}),
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "text-xs text-muted-foreground",
						children: l
					}),
					/* @__PURE__ */ (0, z.jsx)("span", {
						"aria-hidden": !0,
						className: "block h-1.5 overflow-hidden rounded bg-muted",
						children: /* @__PURE__ */ (0, z.jsx)("span", {
							className: "block h-1.5",
							style: {
								width: `${u}%`,
								background: c.color
							}
						})
					}),
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "text-xs font-semibold",
						style: { color: c.color },
						children: c.label
					})
				]
			}, i);
		})
	});
}
// src/components/platform/recharts.ts
var bA;
function xA() {
	return bA ??= import("./src-DA546lS2.js").then((e) => e.t);
}
// src/components/usage/UsageChart.tsx
var SA = (e) => String(e).padStart(2, "0");
function CA(e) {
	let t = new Date(e);
	return `${SA(t.getUTCDate())}/${SA(t.getUTCMonth() + 1)}/${t.getUTCFullYear()}`;
}
function wA(e) {
	let t = new Date(e);
	return `${CA(e)} ${SA(t.getUTCHours())}:${SA(t.getUTCMinutes())}`;
}
function TA(e) {
	return [...e].reverse().find((e) => e.value !== null);
}
var EA = {
	used: "var(--color-primary, #2563eb)",
	budget: "#b91c1c"
};
function DA({ resource: e, kind: t, points: n, budget: r, pace: i }) {
	let { Area: a, ComposedChart: o, CartesianGrid: s, Line: c, ReferenceLine: l, ResponsiveContainer: u, Tooltip: d, XAxis: f, YAxis: p } = (0, R.use)(xA()), m = TA(n), h = i && m ? [{
		at: m.at,
		pace: m.value
	}, {
		at: i.at,
		pace: i.value
	}] : [], g = [...n.map((e) => ({
		at: e.at,
		value: e.value
	})), ...h.map((e) => ({
		at: e.at,
		pace: e.pace
	}))].sort((e, t) => e.at - t.at), _ = Math.max(r ?? 0, i?.value ?? 0, ...n.map((e) => e.value ?? 0)) * 1.1 || 1;
	return /* @__PURE__ */ (0, z.jsx)(u, {
		width: "100%",
		height: "100%",
		initialDimension: {
			width: 640,
			height: 240
		},
		children: /* @__PURE__ */ (0, z.jsxs)(o, {
			data: g,
			margin: {
				top: 8,
				right: 16,
				bottom: 0,
				left: 0
			},
			children: [
				/* @__PURE__ */ (0, z.jsx)(s, {
					vertical: !1,
					stroke: "currentColor",
					strokeOpacity: .15
				}),
				/* @__PURE__ */ (0, z.jsx)(f, {
					dataKey: "at",
					type: "number",
					scale: "time",
					domain: ["dataMin", "dataMax"],
					tickFormatter: (e) => CA(Number(e)).slice(0, 5),
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, z.jsx)(p, {
					domain: [0, _],
					width: 56,
					tickFormatter: (n) => Gk(e, t, Number(n)).split(" ")[0],
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, z.jsx)(d, {
					labelFormatter: (e) => wA(Number(e)),
					formatter: (n) => Gk(e, t, Number(n))
				}),
				/* @__PURE__ */ (0, z.jsx)(a, {
					dataKey: "value",
					type: "linear",
					stroke: EA.used,
					strokeWidth: 2.5,
					fill: EA.used,
					fillOpacity: .08,
					connectNulls: !1,
					isAnimationActive: !1
				}),
				i && /* @__PURE__ */ (0, z.jsx)(c, {
					dataKey: "pace",
					type: "linear",
					stroke: EA.used,
					strokeWidth: 2,
					strokeDasharray: "6 5",
					dot: !1,
					connectNulls: !0,
					isAnimationActive: !1
				}),
				r !== void 0 && /* @__PURE__ */ (0, z.jsx)(l, {
					y: r,
					stroke: EA.budget,
					strokeWidth: 2
				})
			]
		})
	});
}
function OA(e) {
	let { title: t, resource: n, kind: r, points: i, budget: a, pace: o } = e, s = n === "storage", c = TA(i)?.value ?? 0, l = (e) => Gk(n, r, e);
	return /* @__PURE__ */ (0, z.jsxs)("figure", {
		className: "flex flex-col gap-2",
		children: [
			/* @__PURE__ */ (0, z.jsx)("div", {
				className: "h-60 text-muted-foreground",
				children: /* @__PURE__ */ (0, z.jsx)(R.Suspense, {
					fallback: null,
					children: /* @__PURE__ */ (0, z.jsx)(DA, { ...e })
				})
			}),
			/* @__PURE__ */ (0, z.jsxs)("ul", {
				"aria-label": "Legend",
				className: "flex flex-wrap gap-4 text-xs",
				children: [
					/* @__PURE__ */ (0, z.jsxs)("li", {
						className: "flex items-center gap-1.5",
						children: [/* @__PURE__ */ (0, z.jsx)("span", {
							"aria-hidden": !0,
							className: "inline-block h-[3px] w-4",
							style: { background: EA.used }
						}), `${s ? "Held" : "Used"}: ${l(c)}`]
					}),
					o && /* @__PURE__ */ (0, z.jsxs)("li", {
						className: "flex items-center gap-1.5",
						children: [/* @__PURE__ */ (0, z.jsx)("span", {
							"aria-hidden": !0,
							className: "inline-block w-4 border-t-2 border-dashed",
							style: { borderColor: EA.used }
						}), `On pace for ${l(o.value)} by ${CA(o.at)}`]
					}),
					a !== void 0 && /* @__PURE__ */ (0, z.jsxs)("li", {
						className: "flex items-center gap-1.5",
						children: [/* @__PURE__ */ (0, z.jsx)("span", {
							"aria-hidden": !0,
							className: "inline-block h-0.5 w-4",
							style: { background: EA.budget }
						}), `Budget: ${l(a)}`]
					})
				]
			}),
			/* @__PURE__ */ (0, z.jsxs)("details", {
				className: "text-xs",
				children: [/* @__PURE__ */ (0, z.jsx)("summary", {
					className: "cursor-pointer text-muted-foreground",
					children: "Show as a table"
				}), /* @__PURE__ */ (0, z.jsxs)("table", {
					"aria-label": t,
					className: "mt-1 w-full border-collapse text-left",
					children: [/* @__PURE__ */ (0, z.jsx)("thead", {
						className: "text-muted-foreground",
						children: /* @__PURE__ */ (0, z.jsxs)("tr", { children: [/* @__PURE__ */ (0, z.jsx)("th", {
							className: "border-b border-border px-2 py-1 font-medium",
							children: "Time (UTC)"
						}), /* @__PURE__ */ (0, z.jsx)("th", {
							className: "border-b border-border px-2 py-1 font-medium",
							children: s ? "Held" : "Used so far"
						})] })
					}), /* @__PURE__ */ (0, z.jsx)("tbody", { children: i.map((e) => /* @__PURE__ */ (0, z.jsxs)("tr", {
						className: "border-b border-border",
						children: [/* @__PURE__ */ (0, z.jsx)("td", {
							className: "px-2 py-1 font-mono",
							children: wA(e.at)
						}), /* @__PURE__ */ (0, z.jsx)("td", {
							className: "px-2 py-1",
							children: e.value === null ? "not measured" : l(e.value)
						})]
					}, e.at)) })]
				})]
			})
		]
	});
}
// src/components/OrgBudgets.tsx
function kA(e) {
	return e.resource === "storage" ? "Sticky sandboxes" : e.resource === "cpu" || e.resource === "memory" ? "Every run" : e.model ? `Models matching ${e.model}` : "Every model";
}
function AA(e) {
	if (e.kind === "concurrent") return "Held, not spent";
	let t = e.window ? $k(e.window, /* @__PURE__ */ new Date()) : void 0;
	return t ? CA(t.getTime()) : "Rolling";
}
function jA(e = "/api") {
	return (0, L.useQuery)({
		queryKey: I.budgets(e),
		queryFn: ({ signal: t }) => Qt({
			url: `${e}/budgets`,
			signal: t,
			context: "load the organization's budgets"
		})
	});
}
function MA({ api: e = "/api", charted: t, onChart: n, onEdit: r }) {
	let i = (0, L.useQueryClient)(), a = jA(e), o = (0, L.useMutation)({
		mutationFn: (e) => nn({
			url: aA(e.resource, e.kind, e.model),
			method: "DELETE",
			context: `remove the ${qk(e)} budget`
		}),
		onSuccess: () => i.invalidateQueries({ queryKey: I.budgets() })
	}), s = a.data, c = a.error ?? o.error;
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		className: "flex flex-col gap-2",
		children: [
			/* @__PURE__ */ (0, z.jsx)("h3", {
				className: "font-medium",
				children: "Budgets"
			}),
			/* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "A used-up budget refuses new runs and stops the ones running, saying why. CPU and memory budgets hold back every run; token and model cost budgets hold back agent runs only, as only they call models. A run that would take the organization over a budget at once waits its turn for room, and fails if none comes in time. A storage budget, the disk the sticky sandboxes hold, refuses only new sticky sandboxes: the ones there go on serving runs."
			}),
			s && s.budgets.length === 0 && /* @__PURE__ */ (0, z.jsx)("p", { children: "No budgets: this organization's runs and model calls are not capped." }),
			s && s.budgets.length > 0 && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "overflow-x-auto rounded-lg border border-border",
				children: /* @__PURE__ */ (0, z.jsxs)("table", {
					"aria-label": "Budgets",
					className: "w-full min-w-[720px] border-collapse text-left text-sm",
					children: [/* @__PURE__ */ (0, z.jsx)("thead", {
						className: "bg-muted/50 text-muted-foreground",
						children: /* @__PURE__ */ (0, z.jsxs)("tr", { children: [
							/* @__PURE__ */ (0, z.jsx)("th", {
								className: "px-3 py-2 font-semibold",
								children: "Budget"
							}),
							/* @__PURE__ */ (0, z.jsx)("th", {
								className: "px-3 py-2 font-semibold",
								children: "Used"
							}),
							/* @__PURE__ */ (0, z.jsx)("th", {
								className: "w-40 px-3 py-2 font-semibold",
								children: "Progress"
							}),
							/* @__PURE__ */ (0, z.jsx)("th", {
								className: "px-3 py-2 font-semibold",
								children: "Resets"
							}),
							/* @__PURE__ */ (0, z.jsx)("th", {
								className: "px-3 py-2 font-semibold",
								children: "Status"
							}),
							/* @__PURE__ */ (0, z.jsx)("th", {
								className: "px-3 py-2",
								children: /* @__PURE__ */ (0, z.jsx)("span", {
									className: "sr-only",
									children: "Actions"
								})
							})
						] })
					}), /* @__PURE__ */ (0, z.jsx)("tbody", { children: s.budgets.map((e) => {
						let i = _A(e);
						return /* @__PURE__ */ (0, z.jsxs)("tr", {
							className: "border-t border-border",
							children: [
								/* @__PURE__ */ (0, z.jsxs)("td", {
									className: "px-3 py-3",
									children: [/* @__PURE__ */ (0, z.jsx)("div", {
										className: "font-semibold",
										children: qk(e)
									}), /* @__PURE__ */ (0, z.jsx)("div", {
										className: "text-xs text-muted-foreground",
										children: kA(e)
									})]
								}),
								/* @__PURE__ */ (0, z.jsx)("td", {
									className: "whitespace-nowrap px-3 py-3",
									children: Jk(e)
								}),
								/* @__PURE__ */ (0, z.jsx)("td", {
									className: "px-3 py-3",
									children: /* @__PURE__ */ (0, z.jsx)("div", {
										"aria-hidden": !0,
										className: "h-1.5 overflow-hidden rounded bg-muted",
										children: /* @__PURE__ */ (0, z.jsx)("div", {
											className: "h-1.5",
											style: {
												width: `${Math.min(100, e.used / e.amount * 100)}%`,
												background: i.color
											}
										})
									})
								}),
								/* @__PURE__ */ (0, z.jsx)("td", {
									className: "px-3 py-3 text-muted-foreground",
									children: AA(e)
								}),
								/* @__PURE__ */ (0, z.jsx)("td", {
									className: "px-3 py-3",
									children: /* @__PURE__ */ (0, z.jsx)("span", {
										className: "rounded-full px-2 py-0.5 text-xs font-semibold",
										style: {
											color: i.color,
											background: `${i.color}20`
										},
										children: i.label
									})
								}),
								/* @__PURE__ */ (0, z.jsxs)("td", {
									className: "px-3 py-3 text-right",
									children: [
										n && e.model && /* @__PURE__ */ (0, z.jsx)(N, {
											variant: "ghost",
											size: "icon",
											type: "button",
											"aria-label": `Chart the ${qk(e)} budget`,
											"aria-pressed": Kk(e, t),
											onClick: () => n(e),
											children: /* @__PURE__ */ (0, z.jsx)(Ln, {})
										}),
										s.canEdit && r && /* @__PURE__ */ (0, z.jsx)(N, {
											variant: "ghost",
											size: "icon",
											type: "button",
											"aria-label": `Edit the ${qk(e)} budget`,
											onClick: () => r(e),
											children: /* @__PURE__ */ (0, z.jsx)(j, {})
										}),
										s.canEdit && /* @__PURE__ */ (0, z.jsx)(N, {
											variant: "ghost",
											size: "icon",
											type: "button",
											"aria-label": `Remove the ${qk(e)} budget`,
											disabled: o.isPending,
											onClick: () => o.mutate(e),
											children: /* @__PURE__ */ (0, z.jsx)(ve, {})
										})
									]
								})
							]
						}, `${e.resource}/${e.kind}/${e.model ?? ""}`);
					}) })]
				})
			}),
			s && !s.canEdit && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-muted-foreground",
				children: "Only an organization admin can change budgets; ask one to set them."
			}),
			c && /* @__PURE__ */ (0, z.jsx)("p", {
				role: "alert",
				className: "text-destructive",
				children: Yk(c)
			})
		]
	});
}
// src/components/platform/PanelHeading.tsx
function NA({ children: e }) {
	return /* @__PURE__ */ (0, z.jsx)("h2", {
		className: "text-lg font-semibold",
		children: e
	});
}
function PA({ children: e }) {
	return /* @__PURE__ */ (0, z.jsx)("h3", {
		className: "text-base font-semibold",
		children: e
	});
}
// src/components/platform/dates.ts
var FA = (e) => String(e).padStart(2, "0");
function IA(e) {
	let t = new Date(e);
	return `${FA(t.getDate())}/${FA(t.getMonth() + 1)}/${t.getFullYear()}`;
}
function LA(e) {
	let t = new Date(e);
	return `${IA(t)} ${FA(t.getHours())}:${FA(t.getMinutes())}`;
}
function RA(e) {
	let [t, n, r] = e.split("-");
	return `${r}/${n}/${t}`;
}
function zA(e) {
	return RA(e).slice(0, 5);
}
// src/components/platform/SubstrateMetricsPanel.tsx
var BA = 8;
function VA(e, t) {
	let n = Object.keys(e).sort();
	return n.length === 0 ? t : n.length === 1 ? e[n[0]] : n.map((t) => `${t}=${e[t]}`).join(", ");
}
function HA(e) {
	let t = /* @__PURE__ */ new Map();
	return e.forEach((e, n) => {
		for (let r of e.points) {
			let e = t.get(r.time) ?? { time: r.time };
			e[`s${n}`] = r.value, t.set(r.time, e);
		}
	}), [...t.values()].sort((e, t) => Date.parse(e.time) - Date.parse(t.time));
}
function UA(e) {
	return new Date(e).toLocaleTimeString([], {
		hour: "2-digit",
		minute: "2-digit"
	});
}
function WA(e) {
	return Number.isInteger(e) ? String(e) : e.toFixed(2);
}
function GA({ rows: e, columns: t }) {
	let { CartesianGrid: n, Legend: r, Line: i, LineChart: a, ResponsiveContainer: o, Tooltip: s, XAxis: c, YAxis: l } = (0, R.use)(xA()), u = Object.fromEntries(t.map((e) => [e.key, e.label]));
	return /* @__PURE__ */ (0, z.jsx)(o, {
		width: "100%",
		height: "100%",
		initialDimension: {
			width: 480,
			height: 192
		},
		children: /* @__PURE__ */ (0, z.jsxs)(a, {
			data: e,
			margin: {
				top: 4,
				right: 8,
				bottom: 0,
				left: 0
			},
			children: [
				/* @__PURE__ */ (0, z.jsx)(n, {
					vertical: !1,
					stroke: "currentColor",
					strokeOpacity: .15
				}),
				/* @__PURE__ */ (0, z.jsx)(c, {
					dataKey: "time",
					tickFormatter: UA,
					minTickGap: 32,
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, z.jsx)(l, {
					width: 40,
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, z.jsx)(s, {
					labelFormatter: (e) => UA(String(e)),
					formatter: (e, t) => [WA(Number(e)), u[String(t)]]
				}),
				t.length > 1 && /* @__PURE__ */ (0, z.jsx)(r, {
					formatter: (e) => /* @__PURE__ */ (0, z.jsx)("span", {
						className: "text-xs text-foreground",
						children: u[e]
					}),
					iconSize: 8
				}),
				t.map((e, t) => /* @__PURE__ */ (0, z.jsx)(i, {
					dataKey: e.key,
					stroke: `var(--series-${t + 1})`,
					strokeWidth: 2,
					dot: !1,
					activeDot: { r: 4 },
					connectNulls: !1,
					isAnimationActive: !1
				}, e.key))
			]
		})
	});
}
function KA({ panel: e }) {
	let t = e.series ?? [], n = t.map((t, n) => ({
		key: `s${n}`,
		label: VA(t.labels, e.name)
	})), r = HA(t);
	return /* @__PURE__ */ (0, z.jsxs)("figure", {
		className: "flex flex-col gap-1",
		children: [
			/* @__PURE__ */ (0, z.jsxs)("figcaption", {
				className: "text-xs text-muted-foreground",
				children: [/* @__PURE__ */ (0, z.jsx)("span", {
					className: "text-foreground",
					children: e.name
				}), e.description && /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [" · ", e.description] })]
			}),
			t.length === 0 ? /* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "No samples in the view's range."
			}) : /* @__PURE__ */ (0, z.jsx)("div", {
				className: "h-48 text-muted-foreground",
				children: /* @__PURE__ */ (0, z.jsx)(R.Suspense, {
					fallback: null,
					children: /* @__PURE__ */ (0, z.jsx)(GA, {
						rows: r,
						columns: n.slice(0, BA)
					})
				})
			}),
			t.length > BA && /* @__PURE__ */ (0, z.jsxs)("p", {
				className: "text-xs text-muted-foreground",
				children: [
					"The chart shows ",
					BA,
					" of ",
					t.length,
					" series; the table lists them all."
				]
			}),
			t.length > 0 && /* @__PURE__ */ (0, z.jsxs)("details", {
				className: "text-xs",
				children: [/* @__PURE__ */ (0, z.jsx)("summary", {
					className: "cursor-pointer text-muted-foreground",
					children: "Show as a table"
				}), /* @__PURE__ */ (0, z.jsxs)("table", {
					"aria-label": e.name,
					className: "mt-1 w-full border-collapse text-left",
					children: [/* @__PURE__ */ (0, z.jsx)("thead", {
						className: "text-muted-foreground",
						children: /* @__PURE__ */ (0, z.jsxs)("tr", { children: [/* @__PURE__ */ (0, z.jsx)("th", {
							className: "border-b border-border px-2 py-1 font-medium",
							children: "Time"
						}), n.map((e) => /* @__PURE__ */ (0, z.jsx)("th", {
							className: "border-b border-border px-2 py-1 font-medium",
							children: e.label
						}, e.key))] })
					}), /* @__PURE__ */ (0, z.jsx)("tbody", { children: r.map((e) => /* @__PURE__ */ (0, z.jsxs)("tr", {
						className: "border-b border-border",
						children: [/* @__PURE__ */ (0, z.jsx)("td", {
							className: "px-2 py-1 font-mono",
							children: LA(e.time)
						}), n.map((t) => {
							let n = e[t.key];
							return /* @__PURE__ */ (0, z.jsx)("td", {
								className: "px-2 py-1",
								children: typeof n == "number" ? WA(n) : "—"
							}, t.key);
						})]
					}, e.time)) })]
				})]
			})
		]
	});
}
function qA() {
	return /* @__PURE__ */ (0, z.jsx)(JA, {
		heading: "Substrate metrics",
		source: "substrate-metrics",
		url: "/api/platform/substrate/metrics",
		context: "load substrate's metrics"
	});
}
function JA({ heading: e, source: t, url: n, context: r, note: i }) {
	let a = (0, L.useQuery)({
		queryKey: I.platform(t),
		queryFn: ({ signal: e }) => Qt({
			url: n,
			signal: e,
			context: r
		})
	}), o = a.data, s = o?.panels.filter((e) => (e.type === "number" || e.type === "gauge") && !e.unsupported) ?? [], c = o?.panels.filter((e) => e.type === "timeseries" && !e.unsupported) ?? [], l = o?.panels.filter((e) => e.unsupported) ?? [];
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, z.jsxs)(NA, { children: [e, o && /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
				" · ",
				/* @__PURE__ */ (0, z.jsx)("a", {
					className: "underline",
					href: o.missionControl.replace(/\/api\/?$/, ""),
					target: "_blank",
					rel: "noreferrer",
					children: o.title || "Mission Control"
				}),
				/* @__PURE__ */ (0, z.jsxs)("span", {
					className: "font-normal",
					children: [" · refreshed ", LA(o.lastRefreshedAt)]
				})
			] })] }),
			i && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: i
			}),
			a.error && /* @__PURE__ */ (0, z.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: a.error.message
			}),
			o?.refreshError && /* @__PURE__ */ (0, z.jsxs)("p", {
				role: "status",
				className: "text-amber-600",
				children: ["Mission Control couldn't refresh the view, so what it shows may be old or missing: ", o.refreshError]
			}),
			s.length > 0 && /* @__PURE__ */ (0, z.jsx)(Ar, { items: s.map((e) => ({
				label: e.name,
				value: e.value === void 0 ? "no data" : `${WA(e.value)}${e.unit ? `${e.unit === "%" ? "" : " "}${e.unit}` : ""}`
			})) }),
			c.length > 0 && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "grid gap-4 lg:grid-cols-2",
				children: c.map((e) => /* @__PURE__ */ (0, z.jsx)(KA, { panel: e }, e.name))
			}),
			l.length > 0 && /* @__PURE__ */ (0, z.jsx)("ul", {
				className: "text-xs text-muted-foreground",
				children: l.map((e) => /* @__PURE__ */ (0, z.jsxs)("li", { children: [
					e.name,
					": ",
					e.unsupported
				] }, e.name))
			})
		]
	});
}
// src/components/platform/MeasuredUsagePanel.tsx
var YA = "What the organization's environments used, sampled from substrate every 15 seconds, so a short burst may not show. Its budgets count each run's size for as long as it runs instead.";
function XA({ org: e }) {
	return /* @__PURE__ */ (0, z.jsx)(JA, {
		heading: "Measured CPU and memory",
		source: `measured-usage/${e}`,
		url: `/api/platform/orgs/${encodeURIComponent(e)}/measured-usage`,
		context: "load the organization's measured CPU and memory",
		note: YA
	});
}
function ZA() {
	let e = (0, L.useQuery)(iw()), [t, n] = (0, R.useState)(!1);
	return e.data?.org.role === "org:admin" ? /* @__PURE__ */ (0, z.jsxs)("details", {
		className: "rounded-lg border border-border px-5 py-3 text-sm",
		onToggle: (e) => n(e.currentTarget.open),
		children: [/* @__PURE__ */ (0, z.jsx)("summary", {
			className: "cursor-pointer font-semibold",
			children: "Measured by substrate: CPU and memory sampled every 15 seconds"
		}), t && /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mt-3",
			children: /* @__PURE__ */ (0, z.jsx)(JA, {
				heading: "Measured CPU and memory",
				source: "measured-usage",
				url: "/api/usage/measured",
				context: "load the organization's measured CPU and memory",
				note: YA
			})
		})]
	}) : null;
}
// src/components/usage/UsageChartSection.tsx
var QA = [
	{
		value: "now-7d",
		label: "Last 7 days",
		period: "in the last 7 days"
	},
	{
		value: "now-30d",
		label: "Last 30 days",
		period: "in the last 30 days"
	},
	{
		value: "now-90d",
		label: "Last 90 days",
		period: "in the last 90 days"
	}
];
function $A(e) {
	let t = e?.kind === "cumulative" && e.window ? {
		value: e.window,
		label: "The budget's window",
		period: vA(e)
	} : {
		value: "now/M",
		label: "This month",
		period: "this month"
	};
	return [t, ...QA.filter((e) => e.value !== t.value)];
}
function ej(e, t) {
	return e.kind === "concurrent" ? "The budget caps what runs hold at once, not what they use over time, so it isn't drawn." : `The budget counts ${vA(e)}, so it isn't drawn ${t}. Pick \u201cThe budget's window\u201d to see it.`;
}
function tj(e) {
	let t = /* @__PURE__ */ new Date(`${e}T00:00:00Z`);
	return t.setUTCDate(t.getUTCDate() + 1), t.toISOString().replace(".000Z", "Z");
}
function nj({ url: e, resource: t, budget: n, model: r }) {
	let i = $A(n), [a, o] = (0, R.useState)(i[0].value), [s, c] = (0, R.useState)({
		from: "",
		to: ""
	}), l = a === "custom", u = l ? s.from && s.to ? `from=${encodeURIComponent(`${s.from}T00:00:00Z`)}&to=${encodeURIComponent(tj(s.to))}` : "" : `window=${encodeURIComponent(a)}`, d = u && r ? `${u}&model=${encodeURIComponent(r)}` : u, f = (0, L.useQuery)({
		queryKey: I.usageSeries(e, d),
		queryFn: ({ signal: t }) => Qt({
			url: `${e}?${d}`,
			signal: t,
			context: "load the organization's usage over the window"
		}),
		enabled: d !== ""
	}), p = t === "storage", m = i.find((e) => e.value === a), h = r ? `${zk[t]} for ${r}` : zk[t], g = l ? s.from && s.to ? `${h} from ${CA(Date.parse(`${s.from}T00:00:00Z`))} to ${CA(Date.parse(`${s.to}T00:00:00Z`))}` : h : `${h} ${m?.period ?? ""}`, _ = n && (p || n.kind === "cumulative" && n.window === a) ? n.amount : void 0, v = n && _ === void 0 ? ej(n, l ? "over a custom range" : m?.period ?? "") : void 0, y = f.data?.series, b = y ? Qk(y, t) : [], x = !p && !l && y ? $k(a, new Date(y.to)) : void 0, S = b.at(-1)?.value ?? 0, C = x && y ? {
		at: x.getTime(),
		value: tA(S, Date.parse(y.from), Date.parse(y.to), x.getTime())
	} : void 0, w = y && (t === "cpu" || t === "memory") ? y.buckets.reduce((e, n) => e + (t === "cpu" ? n.sandboxCoreSeconds : n.sandboxGibSeconds), 0) / 3600 : void 0;
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		"aria-labelledby": "usage-chart-title",
		className: "flex flex-col gap-3 rounded-lg border border-border p-5",
		children: [
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex flex-wrap items-center justify-between gap-3",
				children: [/* @__PURE__ */ (0, z.jsx)("h2", {
					id: "usage-chart-title",
					className: "text-base font-semibold",
					children: g
				}), /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "flex flex-wrap items-center gap-2 text-sm",
					children: [/* @__PURE__ */ (0, z.jsxs)("label", {
						className: "flex items-center gap-2",
						children: [/* @__PURE__ */ (0, z.jsx)("span", { children: "Window" }), /* @__PURE__ */ (0, z.jsxs)(fe, {
							className: "w-auto",
							"aria-label": "Window",
							value: a,
							onChange: (e) => o(e.target.value),
							children: [i.map((e) => /* @__PURE__ */ (0, z.jsx)("option", {
								value: e.value,
								children: e.label
							}, e.value)), /* @__PURE__ */ (0, z.jsx)("option", {
								value: "custom",
								children: "Custom range…"
							})]
						})]
					}), l && /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)("label", {
						className: "flex items-center gap-1",
						children: ["From", /* @__PURE__ */ (0, z.jsx)("input", {
							type: "date",
							"aria-label": "From",
							className: "rounded border border-border bg-background px-2 py-1",
							value: s.from,
							onChange: (e) => c({
								...s,
								from: e.target.value
							})
						})]
					}), /* @__PURE__ */ (0, z.jsxs)("label", {
						className: "flex items-center gap-1",
						children: ["To", /* @__PURE__ */ (0, z.jsx)("input", {
							type: "date",
							"aria-label": "To",
							className: "rounded border border-border bg-background px-2 py-1",
							value: s.to,
							onChange: (e) => c({
								...s,
								to: e.target.value
							})
						})]
					})] })]
				})]
			}),
			y && /* @__PURE__ */ (0, z.jsx)(OA, {
				title: g,
				resource: t,
				kind: p ? "concurrent" : "cumulative",
				points: b,
				budget: _,
				pace: C
			}),
			w !== void 0 && w > 0 && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: `Of which sticky sandboxes: ${Uk(w)} ${t === "cpu" ? "core-hours" : "GiB-hours"}.`
			}),
			y && v && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: v
			}),
			p && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "The most disk the sticky sandboxes held together, measured while no run uses them: what they hold, not what they spend."
			}),
			f.error && /* @__PURE__ */ (0, z.jsx)("p", {
				role: "alert",
				className: "text-destructive",
				children: Yk(f.error)
			})
		]
	});
}
// src/components/UsagePanel.tsx
var rj = [
	{
		value: "now/M",
		label: "This month"
	},
	{
		value: "now-30d",
		label: "Last 30 days"
	},
	{
		value: "now/w",
		label: "This week"
	}
], ij = 2 ** 30, aj = new Intl.NumberFormat("en-US"), oj = new Intl.NumberFormat("en-US", {
	style: "currency",
	currency: "USD"
});
function sj(e) {
	return String(Number(e.toFixed(1)));
}
function cj(e) {
	return e instanceof Error ? e.message : String(e);
}
function lj({ api: e = "/api" }) {
	let [t, n] = (0, R.useState)(rj[0].value), r = (0, L.useQuery)({
		queryKey: I.usage(t, e),
		queryFn: ({ signal: n }) => Qt({
			url: `${e}/usage?window=${encodeURIComponent(t)}`,
			signal: n,
			context: "load the organization's usage"
		})
	}), i = r.data?.usage;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex flex-col gap-4 text-sm",
		children: [
			/* @__PURE__ */ (0, z.jsxs)("label", {
				className: "flex items-center gap-2",
				children: [/* @__PURE__ */ (0, z.jsx)("span", { children: "Window" }), /* @__PURE__ */ (0, z.jsx)("select", {
					className: "rounded border border-border bg-background px-2 py-1 text-sm",
					"aria-label": "Window",
					value: t,
					onChange: (e) => n(e.target.value),
					children: rj.map((e) => /* @__PURE__ */ (0, z.jsx)("option", {
						value: e.value,
						children: e.label
					}, e.value))
				})]
			}),
			i && /* @__PURE__ */ (0, z.jsx)(uj, { usage: i }),
			i && /* @__PURE__ */ (0, z.jsx)(dj, { usage: i }),
			i && /* @__PURE__ */ (0, z.jsx)(fj, { usage: i }),
			r.error && /* @__PURE__ */ (0, z.jsx)("p", {
				role: "alert",
				className: "text-destructive",
				children: cj(r.error)
			})
		]
	});
}
function uj({ usage: e }) {
	let { compute: t } = e;
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		className: "flex flex-col gap-1",
		children: [
			/* @__PURE__ */ (0, z.jsx)("h3", {
				className: "font-medium",
				children: "Sandbox runs"
			}),
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex flex-wrap gap-x-4",
				children: [
					/* @__PURE__ */ (0, z.jsx)("span", { children: `${sj(t.coreSeconds / 3600)} core-hours` }),
					/* @__PURE__ */ (0, z.jsx)("span", { children: `${sj(t.gibSeconds / 3600)} GiB-hours` }),
					/* @__PURE__ */ (0, z.jsx)("span", { children: `${aj.format(t.runs)} runs` })
				]
			}),
			/* @__PURE__ */ (0, z.jsx)("div", { children: `${t.running.runs} running · ${sj(t.running.cpuMillicores / 1e3)} CPU · ${sj(t.running.memoryBytes / ij)} GiB` }),
			t.sandboxes && (t.sandboxes.coreSeconds > 0 || t.sandboxes.running.runs > 0) && /* @__PURE__ */ (0, z.jsxs)("div", { children: [`Of which sticky sandboxes: ${sj(t.sandboxes.coreSeconds / 3600)} core-hours · ${sj(t.sandboxes.gibSeconds / 3600)} GiB-hours · `, `${t.sandboxes.running.runs} running · ${sj(t.sandboxes.running.cpuMillicores / 1e3)} CPU · ${sj(t.sandboxes.running.memoryBytes / ij)} GiB`] }),
			/* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "Each run counts the CPU and memory its sandbox environment was given, for as long as it ran, whatever it used of it: an hour at 2 CPU is 2 core-hours. A sticky sandbox counts its size for as long as it runs, whether or not a run uses it, and the runs in it count nothing of their own."
			})
		]
	});
}
function dj({ usage: e }) {
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		"aria-labelledby": "usage-storage",
		className: "flex flex-col gap-1",
		children: [
			/* @__PURE__ */ (0, z.jsx)("h3", {
				id: "usage-storage",
				className: "font-medium",
				children: "Storage"
			}),
			/* @__PURE__ */ (0, z.jsx)("div", { children: `${sj(e.storageBytes / ij)} GiB held by sticky sandboxes now` }),
			/* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "Measured on each sticky sandbox while no run uses it: what each wrote to disk since its environment was created. Unlike the rest of this page, it is what they hold now, whatever the window. A run's own sandbox is deleted when the run ends, so it holds none, and /tmp is memory, not disk."
			})
		]
	});
}
function fj({ usage: e }) {
	let { tokens: t } = e, n = [
		{
			name: "Input",
			value: t.input,
			counted: !0
		},
		{
			name: "Cache writes",
			value: t.cacheWrite,
			counted: !0
		},
		{
			name: "Output",
			value: t.output,
			counted: !0
		},
		{
			name: "Reasoning",
			value: t.reasoning,
			counted: !0
		},
		{
			name: "Cache reads",
			value: t.cacheRead,
			counted: !1
		}
	];
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		className: "flex flex-col gap-2",
		children: [
			/* @__PURE__ */ (0, z.jsx)("h3", {
				className: "font-medium",
				children: "Model calls"
			}),
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex flex-wrap gap-x-4",
				children: [
					/* @__PURE__ */ (0, z.jsx)("span", { children: `${aj.format(t.counted)} tokens counted` }),
					/* @__PURE__ */ (0, z.jsx)("span", { children: oj.format(e.costUSD) }),
					/* @__PURE__ */ (0, z.jsx)("span", { children: `${aj.format(e.calls)} calls` })
				]
			}),
			/* @__PURE__ */ (0, z.jsx)("table", {
				"aria-label": "Tokens by kind",
				className: "w-full max-w-md border-collapse text-left text-xs",
				children: /* @__PURE__ */ (0, z.jsx)("tbody", { children: n.map((e) => /* @__PURE__ */ (0, z.jsxs)("tr", {
					className: "border-t border-border",
					children: [
						/* @__PURE__ */ (0, z.jsx)("td", {
							className: "py-1",
							children: e.name
						}),
						/* @__PURE__ */ (0, z.jsx)("td", {
							className: "py-1 text-right",
							children: aj.format(e.value)
						}),
						/* @__PURE__ */ (0, z.jsx)("td", {
							className: "py-1 pl-3 text-muted-foreground",
							children: e.counted ? "counted" : "not counted"
						})
					]
				}, e.name)) })
			}),
			/* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "Counted tokens are input, cache writes, output and reasoning. Cache reads, the conversation an agent sends again on every turn, are left out, as model providers leave them out of their input limits."
			}),
			/* @__PURE__ */ (0, z.jsxs)("p", {
				className: "text-xs text-muted-foreground",
				children: ["The cost is in USD: the cost the provider reported for each call, or else its list price, each kind of token at the model's price for it. The calls use this organization's own model keys, so the provider bills the organization.", e.otherCurrencyCalls > 0 && ` ${aj.format(e.otherCurrencyCalls)} calls priced in another currency count their tokens but not their cost, since there is no rate to convert them.`]
			})
		]
	});
}
// src/components/usage/UsageBudgets.tsx
var pj = "now/M";
function mj({ api: e = "/api" }) {
	let [t, n] = (0, R.useState)("cpu"), [r, i] = (0, R.useState)(), [a, o] = (0, R.useState)(void 0), s = jA(e), c = (0, L.useQuery)({
		queryKey: I.usage(pj, e),
		queryFn: ({ signal: t }) => Qt({
			url: `${e}/usage?window=${encodeURIComponent(pj)}`,
			signal: t,
			context: "load the organization's usage"
		})
	}), l = r && s.data?.budgets.find((e) => Kk(e, r)), u = l?.resource ?? t, d = l ?? (s.data ? hA(s.data.budgets, t) : void 0);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex flex-col gap-6 text-sm",
		children: [
			/* @__PURE__ */ (0, z.jsxs)("header", {
				className: "flex flex-wrap items-end justify-between gap-4",
				children: [/* @__PURE__ */ (0, z.jsxs)("div", {
					className: "flex flex-col gap-1",
					children: [/* @__PURE__ */ (0, z.jsx)("h2", {
						className: "text-xl font-semibold",
						children: "Usage and budgets"
					}), /* @__PURE__ */ (0, z.jsx)("p", {
						className: "text-muted-foreground",
						children: "What this organization's runs and model calls use, and the budgets that cap them."
					})]
				}), s.data?.canEdit && /* @__PURE__ */ (0, z.jsx)(N, {
					type: "button",
					onClick: () => o(null),
					children: "Add budget"
				})]
			}),
			s.data && c.data && /* @__PURE__ */ (0, z.jsx)(yA, {
				budgets: s.data.budgets,
				usage: c.data.usage,
				selected: u,
				onPick: (e) => {
					i(void 0), n(e);
				}
			}),
			c.error && /* @__PURE__ */ (0, z.jsx)("p", {
				role: "alert",
				className: "text-destructive",
				children: Yk(c.error)
			}),
			s.data && /* @__PURE__ */ (0, z.jsx)(nj, {
				url: `${e}/usage/series`,
				resource: u,
				budget: d,
				model: l?.model
			}, `${u}/${d?.window ?? ""}/${l?.model ?? ""}`),
			/* @__PURE__ */ (0, z.jsx)(MA, {
				api: e,
				charted: l,
				onChart: i,
				onEdit: o
			}),
			/* @__PURE__ */ (0, z.jsxs)("details", {
				className: "rounded-lg border border-border px-5 py-3",
				children: [/* @__PURE__ */ (0, z.jsx)("summary", {
					className: "cursor-pointer font-semibold",
					children: "Breakdown: runs, storage and tokens by kind"
				}), /* @__PURE__ */ (0, z.jsx)("div", {
					className: "mt-3",
					children: /* @__PURE__ */ (0, z.jsx)(lj, { api: e })
				})]
			}),
			a !== void 0 && /* @__PURE__ */ (0, z.jsx)(lA, {
				budget: a ?? void 0,
				onClose: () => o(void 0)
			})
		]
	});
}
export { SD as $, Mn as $i, gw as $n, Bb as $r, OT as $t, UD as A, ar as Ai, nT as An, Cx as Ar, gE as At, AD as B, Jn as Bi, Ow as Bn, Wb as Br, nE as Bt, ck as C, $r as Ci, Jw as Cn, ex as Cr, PE as Ct, UO as D, Tr as Di, eT as Dn, $b as Dr, TE as Dt, nk as E, Ar as Ei, $w as En, sx as Er, wE as Et, $D as F, $n as Fi, Mw as Fn, nx as Fr, lE as Ft, FD as G, Hn as Gi, uw as Gn, Gb as Gr, QT as Gt, wD as H, Kn as Hi, vw as Hn, Qb as Hr, XT as Ht, qD as I, Yn as Ii, jw as In, kx as Ir, $T as It, ND as J, Ln as Ji, fw as Jn, xx as Jr, zT as Jt, PD as K, zn as Ki, dw as Kn, Sx as Kr, PT as Kt, ZD as L, Qn as Li, Aw as Ln, Mx as Lr, WT as Lt, WD as M, rr as Mi, Tw as Mn, fx as Mr, vE as Mt, QD as N, nr as Ni, Iw as Nn, bx as Nr, cE as Nt, BD as O, sr as Oi, Qw as On, ox as Or, SE as Ot, GD as P, tr as Pi, Pw as Pn, wx as Pr, oE as Pt, CD as Q, Nn as Qi, hw as Qn, Vb as Qr, NT as Qt, JD as R, Xn as Ri, Dw as Rn, ax as Rr, ZT as Rt, Mk as S, si as Si, Bw as Sn, px as Sr, YE as St, yk as T, Kr as Ti, tT as Tn, gx as Tr, xE as Tt, zD as U, Gn as Ui, aw as Un, Kb as Ur, qT as Ut, DD as V, qn as Vi, xw as Vn, Ub as Vr, KT as Vt, ED as W, Wn as Wi, ow as Wn, Ax as Wr, JT as Wt, TD as X, Fn as Xi, iw as Xn, Jb as Xr, UT as Xt, jD as Y, In as Yi, pw as Yn, Dx as Yr, BT as Yt, OD as Z, Pn as Zi, cw as Zn, dx as Zr, MT as Zt, Uk as _, cn as _a, xa as _i, Ww as _n, wS as _r, BE as _t, qA as a, Cn as aa, bh as ai, gT as an, VC as ar, fD as at, Ik as b, li as bi, Uw as bn, Yb as br, JE as bt, RA as c, yn as ca, gh as ci, uT as cn, LC as cr, oD as ct, PA as d, gn as da, Wc as di, cT as dn, vC as dr, OE as dt, jn as ea, D_ as ei, wT as en, lw as er, yD as et, jA as f, _n as fa, Uc as fi, dT as fn, bC as fr, DE as ft, Yk as g, ln as ga, Ms as gi, Vw as gn, VS as gr, FE as gt, _A as h, un as ha, Ws as hi, zw as hn, US as hr, WE as ht, ZA as i, En as ia, _h as ii, hT as in, ew as ir, uD as it, KD as j, ir as ji, Yw as jn, jx as jr, mE as jt, ID as k, or as ki, Zw as kn, Ox as kr, uE as kt, zA as l, vn as la, Ym as li, fT as ln, MC as lr, QE as lt, hA as m, dn as ma, Js as mi, rT as mn, WS as mr, LE as mt, nj as n, kn as na, Sh as ni, bT as nn, nw as nr, bD as nt, IA as o, wn as oa, yh as oi, mT as on, HC as or, dD as ot, xA as p, hn as pa, gc as pi, sT as pn, yC as pr, NE as pt, MD as q, Rn as qi, rw as qn, Tx as qr, LT as qt, XA as r, On as ra, Ch as ri, _T as rn, sw as rr, vD as rt, LA as s, Sn as sa, vh as si, lT as sn, IC as sr, gD as st, mj as t, An as ta, eg as ti, ET as tn, mw as tr, xD as tt, NA as u, mn as ua, gd as ui, pT as un, jC as ur, kE as ut, Rk as v, sn as va, Bi as vi, Gw as vn, xS as vr, RE as vt, pk as w, qr as wi, Xw as wn, qb as wr, HE as wt, kk as x, ci as xi, Rw as xn, Ex as xr, IE as xt, Fk as y, an as ya, yi, Kw as yn, Nx as yr, zE as yt, kD as z, Zn as zi, Q as zn, _x as zr, tE as zt };
