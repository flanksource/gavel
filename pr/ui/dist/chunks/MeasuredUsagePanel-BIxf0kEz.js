import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { a as n, c as r, l as i, n as a, o, r as s } from "./ErrorDetails-B4m_whN0.js";
import { t as c } from "./jsx-runtime-C0KsAkZQ.js";
import { C as l, D as u, S as d, T as f, _ as p, a as m, c as h, g, i as _, l as v, n as y, o as b, p as x, t as S, w as C, y as w } from "./ObjectGraph-M7SyqZ8B.js";
import { a as T, n as E, r as D, t as O } from "./UiClose-BzvHrl_N.js";
import { B as k, E as ee, L as A, O as te, V as ne, c as j, d as re, f as ie, l as ae, o as M, s as oe, x as se, z as ce } from "./duration-DOd2mQdv.js";
import { o as N, t as P } from "./button-n0Hr0htD.js";
import { At as le, B as ue, C as de, Dt as fe, Et as pe, Ft as me, It as he, Lt as ge, Mt as _e, Ot as ve, Pt as ye, Q as be, Rt as xe, S as Se, St as Ce, Tt as we, Ut as Te, Vt as Ee, Xt as De, Yt as Oe, _ as F, a as ke, b as Ae, c as je, g as Me, i as Ne, it as Pe, jt as Fe, kt as Ie, l as Le, lt as Re, mt as ze, n as Be, o as Ve, ot as He, p as Ue, qt as We, rt as Ge, st as Ke, t as qe, u as Je, vt as Ye, w as Xe, xt as Ze, y as Qe, yt as I, zt as $e } from "./Tabs-B3bnT8VR.js";
import { c as et, d as tt, f as nt, n as rt, p as it, r as at, s as ot, t as st, u as ct } from "./SegmentedControl-DrPy82tQ.js";
import { a as lt, l as ut, n as dt, o as ft } from "./floating-ui.react-dom-BpazWK08.js";
import { C as pt, S as mt, _ as ht, a as gt, f as _t, g as vt, h as yt, i as bt, l as xt, m as St, o as Ct, p as wt, r as Tt, v as Et, w as Dt } from "./apiClient-DPqeP5Me.js";
import { B as Ot, a as kt, i as At, s as jt } from "./Callout-CL0N7qa0.js";
import { A as Mt, C as Nt, D as Pt, E as Ft, O as It, S as Lt, T as Rt, _ as zt, b as Bt, j as Vt, k as Ht, n as Ut, w as Wt, x as Gt, y as Kt } from "./runtime-mode-CT6qX6uJ.js";
import { n as qt, t as Jt } from "./UiFileText-CDELdAry.js";
import { c as Yt, i as Xt, l as Zt, n as Qt, o as $t, s as en, t as tn } from "./query-CXVHmDjT.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/CopyButton.js
var L = i(), R = /* @__PURE__ */ e(t(), 1), z = /* @__PURE__ */ e(c(), 1);
function nn({ value: e, label: t = "Copy", className: n, iconClassName: i }) {
	let { state: a, copy: o } = r(), s = (0, R.useCallback)((t) => {
		t.stopPropagation(), o(typeof e == "function" ? e() : e);
	}, [o, e]);
	return /* @__PURE__ */ (0, z.jsx)(Te, {
		icon: a === "copied" ? ct : nt,
		label: a === "copied" ? "Copied" : a === "error" ? "Copy failed" : t,
		onClick: s,
		className: n,
		iconClassName: N(a === "copied" && "text-emerald-600", a === "error" && "text-red-600", i)
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/Checkbox.js
var rn = "size-4 shrink-0 cursor-pointer rounded border-input accent-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-1 disabled:cursor-not-allowed disabled:opacity-50";
function an({ checked: e, onChange: t, disabled: n, label: r, "aria-label": i, onClick: a, className: o }) {
	let s = /* @__PURE__ */ (0, z.jsx)("input", {
		type: "checkbox",
		className: N(rn, !r && o),
		checked: e,
		disabled: n,
		"aria-label": r ? void 0 : i,
		onClick: a,
		onChange: (e) => t(e.target.checked)
	});
	return r ? /* @__PURE__ */ (0, z.jsxs)("label", {
		className: N("inline-flex cursor-pointer items-center gap-density-2", o),
		children: [s, /* @__PURE__ */ (0, z.jsx)("span", {
			className: "text-sm",
			children: r
		})]
	}) : s;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiComment.js
var on = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
}), sn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var cn = (0, R.createContext)(null);
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/use-list-menu-selection.js
function ln(e) {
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
var un = (0, R.createContext)(null);
function dn() {
	return (0, R.useContext)(un);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/ListMenu.js
function fn({ className: e, selection: t, showCheckboxes: n = !0, virtualize: r = !1, children: i, ...a }) {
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
		className: N("divide-y divide-border", e),
		...a,
		children: i
	}), h = /* @__PURE__ */ (0, z.jsx)(cn.Provider, {
		value: p,
		children: r ? /* @__PURE__ */ (0, z.jsx)("div", {
			ref: s,
			"data-slot": "list-menu-scroll",
			className: "h-full overflow-y-auto",
			children: m
		}) : m
	});
	return t ? /* @__PURE__ */ (0, z.jsx)(un.Provider, {
		value: {
			selection: t,
			showCheckboxes: n
		},
		children: h
	}) : h;
}
function pn({ className: e, ...t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: e,
		...t
	});
}
function mn({ className: e, ...t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: N("sticky top-0 z-10 flex w-full items-center gap-2 border-b border-border bg-muted px-3 py-1.5", e),
		...t
	});
}
function hn({ variant: e = "default", active: t = !1, selected: n = !1, accentClassName: r = "border-transparent", interactive: i = !0, itemKey: a, hideCheckbox: o = !1, checkboxLabel: s = "Select item", className: c, onClick: l, children: u, ...d }) {
	let f = dn(), p = f !== null && a !== void 0, m = p ? f.selection.isSelected(a) : n, h = (e) => {
		p && e.shiftKey ? (e.preventDefault(), f.selection.toggle(a, { shiftKey: !0 })) : l?.(e);
	}, g = p && f.showCheckboxes && !o, _ = p && g ? /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex items-start gap-2",
		children: [/* @__PURE__ */ (0, z.jsx)(an, {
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
		className: N("min-w-0 overflow-hidden border-l-2 transition-colors", i && "cursor-pointer", t ? "border-primary bg-primary/10" : m ? "border-primary/40 bg-primary/5 hover:bg-primary/10" : N(r, i && "hover:bg-muted"), e === "compact" && "px-density-2 py-1 text-xs", c),
		onClick: h,
		...d,
		children: _
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/layout/SplitPane.js
function gn({ left: e, right: t, defaultSplit: n = 50, minLeft: r = 20, minRight: i = 20, leftClass: a, rightClass: o, className: s, stackOnMobile: c = !1, mobilePane: l }) {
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
		className: N("flex h-full flex-1 overflow-hidden", c ? "w-full flex-col @3xl/split-pane:flex-row" : s),
		children: [
			/* @__PURE__ */ (0, z.jsx)("div", {
				style: c ? { "--split-pane-width": `${f}%` } : { width: `${f}%` },
				"data-slot": c ? "split-pane-left" : void 0,
				className: N("min-h-0 overflow-y-auto bg-background", c && "w-full shrink-0 @3xl/split-pane:w-[var(--split-pane-width)] @3xl/split-pane:flex-none", c && !u && "max-h-[40%] border-b border-border @3xl/split-pane:max-h-none @3xl/split-pane:border-b-0", a, d("left")),
				children: e
			}),
			/* @__PURE__ */ (0, z.jsx)("div", {
				role: "separator",
				"aria-orientation": "vertical",
				className: N("w-1 shrink-0 cursor-col-resize bg-border transition-colors hover:bg-primary", c && "hidden @3xl/split-pane:block"),
				onMouseDown: g
			}),
			/* @__PURE__ */ (0, z.jsx)("div", {
				style: c ? { "--split-pane-width": `${100 - f}%` } : { width: `${100 - f}%` },
				"data-slot": c ? "split-pane-right" : void 0,
				className: N("min-h-0 overflow-hidden bg-background", c && "w-full flex-1 @3xl/split-pane:flex-none @3xl/split-pane:w-[var(--split-pane-width)]", o, d("right")),
				children: t
			})
		]
	});
	return c ? /* @__PURE__ */ (0, z.jsx)("div", {
		"data-slot": "split-pane",
		className: N("@container/split-pane flex h-full min-h-0 min-w-0 flex-1", s),
		children: _
	}) : _;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiSidebar.js
var _n = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
function vn(e, t, n) {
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
function yn({ contextTarget: e, menuLabel: t, menuItems: n }) {
	let [r, i] = (0, R.useState)(!1), [a, o] = (0, R.useState)(null), s = (0, R.useRef)(null), c = (0, R.useRef)([]), l = et(), u = ge(), d = he(), f = (0, R.useCallback)(() => {
		i(!1), queueMicrotask(() => s.current?.focus({ preventScroll: !0 }));
	}, []), { refs: p, floatingStyles: m, context: h } = me({
		...d ? { nodeId: d } : {},
		open: r,
		onOpenChange: (e) => e ? i(!0) : f(),
		placement: "right-start",
		middleware: [
			lt(4),
			dt({ padding: 8 }),
			ft({ padding: 8 })
		],
		whileElementsMounted: ut
	}), g = ye(h, { escapeKey: !1 }), _ = Ee(h, { role: "menu" }), v = $e(h, {
		listRef: c,
		activeIndex: a,
		onNavigate: o,
		loop: !0
	}), { getFloatingProps: y, getItemProps: b } = xe([
		g,
		_,
		v
	]), x = (0, R.useCallback)((t, r) => {
		if (!e || n.length === 0) return;
		let a = document.activeElement;
		s.current = a instanceof HTMLElement ? a : e, p.setPositionReference(vn(t, r, e)), o(null), i(!0);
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
	}, [f, u]), ot(r, f), /* @__PURE__ */ (0, z.jsx)(le, {
		id: d,
		children: r && /* @__PURE__ */ (0, z.jsx)(Fe, { children: /* @__PURE__ */ (0, z.jsx)(ve, {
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
				children: /* @__PURE__ */ (0, z.jsx)(fe.Provider, {
					value: {
						getItemProps: b,
						activeIndex: a,
						setActiveIndex: o,
						setHasFocusInside: () => {},
						isOpen: r
					},
					children: /* @__PURE__ */ (0, z.jsx)(Ie, {
						elementsRef: c,
						children: /* @__PURE__ */ (0, z.jsx)(pe, { items: n })
					})
				})
			})
		}) })
	});
}
function bn(e) {
	return /* @__PURE__ */ (0, z.jsx)(_e, { children: /* @__PURE__ */ (0, z.jsx)(yn, { ...e }) });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/overlay/toast-context.js
var xn = (0, R.createContext)(null);
function Sn() {
	let e = (0, R.useContext)(xn);
	if (!e) throw Error("useToast must be used within a <ToastProvider>");
	return e;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiDebugSmall.js
var Cn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
}), wn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
}), Tn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
		d: "M14 3.5v3c0 .28-.22.5-.5.5h-3c-.28 0-.5-.22-.5-.5s.22-.5.5-.5h2.08c-.8-1.83-2.57-3-4.58-3c-2.22 0-4.2 1.5-4.81 3.64c-.06.22-.26.36-.48.36c-.05 0-.09 0-.14-.02a.493.493 0 0 1-.34-.62C2.96 3.79 5.33 2 8 2c2.05 0 3.91 1.02 5 2.69V3.5c0-.28.22-.5.5-.5s.5.22.5.5m-.58 5.52a.51.51 0 0 0-.62.35a5.02 5.02 0 0 1-4.81 3.64c-2.01 0-3.78-1.17-4.58-3h2.08c.28 0 .5-.22.5-.5s-.22-.5-.5-.5h-3c-.28 0-.5.22-.5.5v3c0 .28.22.5.5.5s.5-.22.5-.5v-1.19a5.97 5.97 0 0 0 5 2.69c2.67 0 5.04-1.79 5.77-4.36a.5.5 0 0 0-.35-.62z"
	})
}), {
	__source: "codicon:sync",
	__viewBox: "0 0 16 16",
	__group: "ui-controls",
	__consumerName: "sync",
	displayName: "UiSync"
}), Dn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
}), On = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var kn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var jn = Object.assign(({ size: e = "1em", className: t, title: n, style: r, ...i }) => {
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
var Nn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var Pn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiGitGraph.js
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
var In = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
}), Ln = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var Rn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var zn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var Bn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
}), Vn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
}), Hn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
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
}), Un = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
}), Wn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var Gn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var Kn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var qn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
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
var Jn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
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
var Yn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsxs)("svg", {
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
var Xn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var Zn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var Qn = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var ar = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
}), or = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
}), sr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
}), cr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
		d: "M7.257 9.132L11.816 6.5a.37.37 0 0 1 .368 0l4.559 2.632a.37.37 0 0 1 .184.32v5.263a.37.37 0 0 1-.184.319l-4.559 2.632a.37.37 0 0 1-.368 0l-4.559-2.632a.37.37 0 0 1-.184-.32V9.452a.37.37 0 0 1 .184-.32m16.595 2.398l-5.446-9.475c-.198-.343-.564-.596-.96-.596H6.555c-.396 0-.762.253-.96.596L.149 11.509a1.13 1.13 0 0 0 0 1.117l5.447 9.398c.197.342.563.517.959.517h10.893c.395 0 .76-.17.959-.512l5.446-9.413a1.07 1.07 0 0 0 0-1.086m-4.51 4.556a.4.4 0 0 1-.204.338L12.2 20.426a.4.4 0 0 1-.392 0l-6.943-4.002a.4.4 0 0 1-.205-.338V8.08c0-.14.083-.269.204-.338L11.8 3.74c.12-.07.272-.07.392 0l6.943 4.003a.4.4 0 0 1 .206.338z"
	})
}), {
	__source: "simple-icons:eslint",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-eslint",
	displayName: "UiLogoEslint"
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
		d: "M15.463 3.923c0 .637.517 1.154 1.154 1.154h4.376c.515 0 .772.62.408.984l-5.6 5.601c-.217.216-.34.51-.34.816v1.915c0 .797.79 1.35 1.49.97c.71-.386 1.371-.853 1.972-1.392a.603.603 0 0 1 .828.012l4.08 4.08a.56.56 0 0 1-.007.808A17.25 17.25 0 0 1 12 23.54A17.25 17.25 0 0 1 .176 18.872a.56.56 0 0 1-.006-.81l4.08-4.078a.604.604 0 0 1 .827-.012a10.4 10.4 0 0 0 1.973 1.39c.7.38 1.488-.171 1.488-.968v-1.915c0-.307-.122-.6-.339-.816L2.6 6.061a.576.576 0 0 1 .408-.984h4.376c.637 0 1.154-.517 1.154-1.154V1.038c0-.32.258-.577.577-.577h5.77c.318 0 .576.258.576.577v2.885z"
	})
}), {
	__source: "simple-icons:oxc",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-oxc",
	displayName: "UiLogoOxc"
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
		d: "M1.125 0C.502 0 0 .502 0 1.125v21.75C0 23.498.502 24 1.125 24h21.75c.623 0 1.125-.502 1.125-1.125V1.125C24 .502 23.498 0 22.875 0zm17.363 9.75q.918 0 1.627.111a6.4 6.4 0 0 1 1.306.34v2.458a4 4 0 0 0-.643-.361a5 5 0 0 0-.717-.26a5.5 5.5 0 0 0-1.426-.2q-.45 0-.819.086a2.1 2.1 0 0 0-.623.242q-.254.156-.393.374a.9.9 0 0 0-.14.49q0 .294.156.529q.156.234.443.444c.287.21.423.276.696.41q.41.203.926.416q.705.296 1.266.628q.561.333.963.753q.402.418.614.957q.213.538.214 1.253q0 .986-.373 1.656a3 3 0 0 1-1.012 1.085a4.4 4.4 0 0 1-1.487.596q-.85.18-1.79.18a10 10 0 0 1-1.84-.164a5.5 5.5 0 0 1-1.512-.493v-2.63a5.03 5.03 0 0 0 3.237 1.2q.5 0 .872-.09q.373-.09.623-.25q.249-.162.373-.38a1.02 1.02 0 0 0-.074-1.089a2.1 2.1 0 0 0-.537-.5a5.6 5.6 0 0 0-.807-.444a28 28 0 0 0-1.007-.436q-1.377-.575-2.053-1.405t-.676-2.005q0-.92.369-1.582q.368-.662 1.004-1.089a4.5 4.5 0 0 1 1.47-.629a7.5 7.5 0 0 1 1.77-.201m-15.113.188h9.563v2.166H9.506v9.646H6.789v-9.646H3.375z"
	})
}), {
	__source: "simple-icons:typescript",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-typescript",
	displayName: "UiLogoTypescript"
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
		d: "m14.25.18l.9.2l.73.26l.59.3l.45.32l.34.34l.25.34l.16.33l.1.3l.04.26l.02.2l-.01.13V8.5l-.05.63l-.13.55l-.21.46l-.26.38l-.3.31l-.33.25l-.35.19l-.35.14l-.33.1l-.3.07l-.26.04l-.21.02H8.77l-.69.05l-.59.14l-.5.22l-.41.27l-.33.32l-.27.35l-.2.36l-.15.37l-.1.35l-.07.32l-.04.27l-.02.21v3.06H3.17l-.21-.03l-.28-.07l-.32-.12l-.35-.18l-.36-.26l-.36-.36l-.35-.46l-.32-.59l-.28-.73l-.21-.88l-.14-1.05l-.05-1.23l.06-1.22l.16-1.04l.24-.87l.32-.71l.36-.57l.4-.44l.42-.33l.42-.24l.4-.16l.36-.1l.32-.05l.24-.01h.16l.06.01h8.16v-.83H6.18l-.01-2.75l-.02-.37l.05-.34l.11-.31l.17-.28l.25-.26l.31-.23l.38-.2l.44-.18l.51-.15l.58-.12l.64-.1l.71-.06l.77-.04l.84-.02l1.27.05zm-6.3 1.98l-.23.33l-.08.41l.08.41l.23.34l.33.22l.41.09l.41-.09l.33-.22l.23-.34l.08-.41l-.08-.41l-.23-.33l-.33-.22l-.41-.09l-.41.09zm13.09 3.95l.28.06l.32.12l.35.18l.36.27l.36.35l.35.47l.32.59l.28.73l.21.88l.14 1.04l.05 1.23l-.06 1.23l-.16 1.04l-.24.86l-.32.71l-.36.57l-.4.45l-.42.33l-.42.24l-.4.16l-.36.09l-.32.05l-.24.02l-.16-.01h-8.22v.82h5.84l.01 2.76l.02.36l-.05.34l-.11.31l-.17.29l-.25.25l-.31.24l-.38.2l-.44.17l-.51.15l-.58.13l-.64.09l-.71.07l-.77.04l-.84.01l-1.27-.04l-1.07-.14l-.9-.2l-.73-.25l-.59-.3l-.45-.33l-.34-.34l-.25-.34l-.16-.33l-.1-.3l-.04-.25l-.02-.2l.01-.13v-5.34l.05-.64l.13-.54l.21-.46l.26-.38l.3-.32l.33-.24l.35-.2l.35-.14l.33-.1l.3-.06l.26-.04l.21-.02l.13-.01h5.84l.69-.05l.59-.14l.5-.21l.41-.28l.33-.32l.27-.35l.2-.36l.15-.36l.1-.35l.07-.32l.04-.28l.02-.21V6.07h2.09l.14.01zm-6.47 14.25l-.23.33l-.08.41l.08.41l.23.33l.33.23l.41.08l.41-.08l.33-.23l.23-.33l.08-.41l-.08-.41l-.23-.33l-.33-.23l-.41-.08l-.41.08z"
	})
}), {
	__source: "simple-icons:python",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-python",
	displayName: "UiLogoPython"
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
		d: "M3 0C1.338 0 0 1.338 0 3v18c0 1.662 1.338 3 3 3h18c1.662 0 3-1.338 3-3V3c0-1.662-1.338-3-3-3Zm4.2 7.2h8.641c.53 0 .959.43.959.959v3.266a.96.96 0 0 1-.959.959h-.961v.768h1.92V16.8h-4.416v-2.88h-.768v2.88H7.2Zm3.648 3.648v.768h2.304v-.768z"
	})
}), {
	__source: "simple-icons:ruff",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-ruff",
	displayName: "UiLogoRuff"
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
		d: "M22.27 19.385H1.73A1.73 1.73 0 0 1 0 17.655V6.345a1.73 1.73 0 0 1 1.73-1.73h20.54A1.73 1.73 0 0 1 24 6.345v11.308a1.73 1.73 0 0 1-1.73 1.731zM5.769 15.923v-4.5l2.308 2.885l2.307-2.885v4.5h2.308V8.078h-2.308l-2.307 2.885l-2.308-2.885H3.46v7.847zM21.232 12h-2.309V8.077h-2.307V12h-2.308l3.461 4.039z"
	})
}), {
	__source: "simple-icons:markdown",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-markdown",
	displayName: "UiLogoMarkdown"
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
		d: "M14.23 12.004a2.236 2.236 0 0 1-2.235 2.236a2.236 2.236 0 0 1-2.236-2.236a2.236 2.236 0 0 1 2.235-2.236a2.236 2.236 0 0 1 2.236 2.236m2.648-10.69c-1.346 0-3.107.96-4.888 2.622c-1.78-1.653-3.542-2.602-4.887-2.602c-.41 0-.783.093-1.106.278c-1.375.793-1.683 3.264-.973 6.365C1.98 8.917 0 10.42 0 12.004c0 1.59 1.99 3.097 5.043 4.03c-.704 3.113-.39 5.588.988 6.38c.32.187.69.275 1.102.275c1.345 0 3.107-.96 4.888-2.624c1.78 1.654 3.542 2.603 4.887 2.603c.41 0 .783-.09 1.106-.275c1.374-.792 1.683-3.263.973-6.365C22.02 15.096 24 13.59 24 12.004c0-1.59-1.99-3.097-5.043-4.032c.704-3.11.39-5.587-.988-6.38a2.17 2.17 0 0 0-1.092-.278zm-.005 1.09v.006c.225 0 .406.044.558.127c.666.382.955 1.835.73 3.704c-.054.46-.142.945-.25 1.44a23.5 23.5 0 0 0-3.107-.534A24 24 0 0 0 12.769 4.7c1.592-1.48 3.087-2.292 4.105-2.295zm-9.77.02c1.012 0 2.514.808 4.11 2.28c-.686.72-1.37 1.537-2.02 2.442a23 23 0 0 0-3.113.538a15 15 0 0 1-.254-1.42c-.23-1.868.054-3.32.714-3.707c.19-.09.4-.127.563-.132zm4.882 3.05q.684.704 1.36 1.564c-.44-.02-.89-.034-1.345-.034q-.691-.001-1.36.034c.44-.572.895-1.096 1.345-1.565zM12 8.1c.74 0 1.477.034 2.202.093q.61.874 1.183 1.86q.557.961 1.018 1.946c-.308.655-.646 1.31-1.013 1.95c-.38.66-.773 1.288-1.18 1.87a25.6 25.6 0 0 1-4.412.005a27 27 0 0 1-1.183-1.86q-.557-.961-1.018-1.946a25 25 0 0 1 1.013-1.954c.38-.66.773-1.286 1.18-1.868A25 25 0 0 1 12 8.098zm-3.635.254c-.24.377-.48.763-.704 1.16q-.336.585-.635 1.174c-.265-.656-.49-1.31-.676-1.947c.64-.15 1.315-.283 2.015-.386zm7.26 0q1.044.153 2.006.387c-.18.632-.405 1.282-.66 1.933a26 26 0 0 0-1.345-2.32zm3.063.675q.727.226 1.375.498c1.732.74 2.852 1.708 2.852 2.476c-.005.768-1.125 1.74-2.857 2.475c-.42.18-.88.342-1.355.493a24 24 0 0 0-1.1-2.98c.45-1.017.81-2.01 1.085-2.964zm-13.395.004c.278.96.645 1.957 1.1 2.98a23 23 0 0 0-1.086 2.964c-.484-.15-.944-.318-1.37-.5c-1.732-.737-2.852-1.706-2.852-2.474s1.12-1.742 2.852-2.476c.42-.18.88-.342 1.356-.494m11.678 4.28c.265.657.49 1.312.676 1.948c-.64.157-1.316.29-2.016.39a26 26 0 0 0 1.341-2.338zm-9.945.02c.2.392.41.783.64 1.175q.345.586.705 1.143a22 22 0 0 1-2.006-.386c.18-.63.406-1.282.66-1.933zM17.92 16.32c.112.493.2.968.254 1.423c.23 1.868-.054 3.32-.714 3.708c-.147.09-.338.128-.563.128c-1.012 0-2.514-.807-4.11-2.28c.686-.72 1.37-1.536 2.02-2.44c1.107-.118 2.154-.3 3.113-.54zm-11.83.01c.96.234 2.006.415 3.107.532c.66.905 1.345 1.727 2.035 2.446c-1.595 1.483-3.092 2.295-4.11 2.295a1.2 1.2 0 0 1-.553-.132c-.666-.38-.955-1.834-.73-3.703c.054-.46.142-.944.25-1.438zm4.56.64q.661.032 1.345.034q.691.001 1.36-.034c-.44.572-.895 1.095-1.345 1.565q-.684-.706-1.36-1.565"
	})
}), {
	__source: "simple-icons:react",
	__viewBox: "0 0 24 24",
	__group: "brands",
	__consumerName: "logo-react",
	displayName: "UiLogoReact"
}), gr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, z.jsx)("svg", {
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
var _r = {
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
function vr(e) {
	if (!Number.isInteger(e) || e < 0 || e > 255) return;
	if (e < 16) return _r[String(e < 8 ? 30 + e : 90 + e - 8)]?.slice(6);
	if (e >= 232) {
		let t = 8 + (e - 232) * 10;
		return `rgb(${t},${t},${t})`;
	}
	let t = e - 16, n = (e) => e === 0 ? 0 : 55 + e * 40;
	return `rgb(${n(Math.floor(t / 36))},${n(Math.floor(t / 6) % 6)},${n(t % 6)})`;
}
function yr(e, t) {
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
				e !== void 0 && (o = vr(e));
			}
			o !== void 0 && (e[i] = o);
		} else if (r === 22) delete e["font-weight"], delete e.opacity;
		else if (r === 23) delete e["font-style"];
		else if (r === 24) delete e["text-decoration"];
		else if (r === 39) delete e.color;
		else if (r === 49) delete e["background-color"];
		else if (r !== void 0) {
			let t = r >= 40 && r <= 47 || r >= 100 && r <= 107, n = _r[String(t ? r - 10 : r)];
			if (n) {
				let [r, i] = n.split(":");
				r && i && (e[t ? "background-color" : r] = i);
			}
		}
	}
	return e;
}
function br(e) {
	let t = [], n = /\x1b\[([0-9;]*)m/g, r = 0, i = {}, a = () => Object.entries(i).map(([e, t]) => `${e}:${t}`).join(";"), o;
	for (; (o = n.exec(e)) !== null;) o.index > r && t.push({
		text: e.slice(r, o.index),
		style: a()
	}), i = yr(i, (o[1] ?? "").split(";").map(Number)), r = o.index + o[0].length;
	return r < e.length && t.push({
		text: e.slice(r),
		style: a()
	}), t;
}
function xr(e) {
	let t = {};
	for (let n of e.split(";")) {
		let [e, r] = n.split(":");
		if (!e || !r) continue;
		let i = e.replace(/-([a-z])/g, (e, t) => t.toUpperCase());
		t[i] = r;
	}
	return t;
}
function Sr({ text: e, className: t, as: n = "pre" }) {
	let r = br(e).map((e, t) => e.style ? /* @__PURE__ */ (0, z.jsx)("span", {
		style: xr(e.style),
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
var Cr = {
	neutral: "text-foreground",
	success: "text-emerald-600 [[data-theme=dark]_&]:text-emerald-400",
	danger: "text-rose-600 [[data-theme=dark]_&]:text-rose-400",
	warning: "text-amber-600 [[data-theme=dark]_&]:text-amber-400",
	info: "text-sky-600 [[data-theme=dark]_&]:text-sky-400"
};
function wr({ item: e, classNames: t, className: n }) {
	let r = /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		/* @__PURE__ */ (0, z.jsxs)("div", {
			className: N("flex items-center gap-1.5 text-xs font-medium text-muted-foreground", t.label),
			children: [e.icon && /* @__PURE__ */ (0, z.jsx)(D, {
				...typeof e.icon == "string" ? { name: e.icon } : { icon: e.icon },
				className: "text-sm"
			}), /* @__PURE__ */ (0, z.jsx)("span", {
				className: "truncate",
				children: e.label
			})]
		}),
		/* @__PURE__ */ (0, z.jsx)("div", {
			className: N("font-mono text-lg leading-tight tabular-nums", Cr[e.tone ?? "neutral"], t.value),
			children: e.value
		}),
		e.sub !== void 0 && /* @__PURE__ */ (0, z.jsx)("div", {
			className: N("text-xs text-muted-foreground", t.sub),
			children: e.sub
		})
	] }), i = N("flex flex-col gap-0.5 bg-card px-density-3 py-density-2 text-left", n, t.cell);
	return e.href ? /* @__PURE__ */ (0, z.jsx)("a", {
		href: e.href,
		className: N(i, "hover:bg-accent/40"),
		children: r
	}) : e.onClick ? /* @__PURE__ */ (0, z.jsx)("button", {
		type: "button",
		onClick: e.onClick,
		className: N(i, "hover:bg-accent/40"),
		children: r
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		className: i,
		children: r
	});
}
var Tr = (e, t) => e % t === 0 ? 1 : t - e % t + 1, Er = "[grid-column:span_var(--stat-last-span-sm)/span_var(--stat-last-span-sm)] md:[grid-column:span_var(--stat-last-span)/span_var(--stat-last-span)]";
function Dr({ items: e, columns: t, className: n, classNames: r = {} }) {
	let i = t ?? Math.max(e.length, 1);
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: N("overflow-hidden rounded-md border border-border bg-border", n),
		"data-testid": "stat-strip",
		children: /* @__PURE__ */ (0, z.jsx)("div", {
			className: "grid grid-cols-2 gap-px md:grid-cols-[repeat(var(--stat-cols,4),minmax(0,1fr))]",
			style: {
				"--stat-cols": i,
				"--stat-last-span": Tr(e.length, i),
				"--stat-last-span-sm": Tr(e.length, 2)
			},
			children: e.map((t, n) => /* @__PURE__ */ (0, z.jsx)(wr, {
				item: t,
				classNames: r,
				...n === e.length - 1 ? { className: Er } : {}
			}, n))
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/log-sections.js
var Or = /* @__PURE__ */ new Set([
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
]), kr = {
	error: "Error",
	warning: "Warning",
	notice: "Notice"
}, Ar = {
	"%25": "%",
	"%0D": "\r",
	"%0A": "\n"
}, jr = /^##\[(group|endgroup)\](.*)$/, Mr = /^\s*(\d+)\s*$/;
function Nr(e) {
	let t = jr.exec(e);
	if (t) return {
		name: t[1],
		properties: {},
		message: t[2]
	};
	if (!e.startsWith("::")) return;
	let n = e.indexOf("::", 2);
	if (n < 0) return;
	let r = e.slice(2, n), i = r.indexOf(" "), a = i < 0 ? r : r.slice(0, i);
	if (!Or.has(a)) return;
	let o = {}, s = i < 0 ? "" : r.slice(i + 1).trim();
	for (let e of s ? s.split(",") : []) {
		let [t, ...n] = e.split("=");
		if (!t?.trim() || n.length === 0) return;
		o[t.trim()] = n.join("=");
	}
	return {
		name: a,
		properties: o,
		message: e.slice(n + 2).replace(/%25|%0D|%0A/g, (e) => Ar[e])
	};
}
function Pr({ properties: e, message: t }) {
	let n = t.indexOf("/"), r = "done" in e || "total" in e, i = Mr.exec(r ? e.done ?? "" : t.slice(0, Math.max(n, 0))), a = Mr.exec(r ? e.total ?? "" : t.slice(n + 1));
	return i && a ? {
		done: Number(i[1]),
		total: Number(a[1])
	} : void 0;
}
function Fr(e) {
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
			let t = Pr(e);
			t ? n.progress = t : c(i);
		} else l === "stop-commands" ? (a = u, u || c(i)) : l !== "debug" && c(`${kr[l]}: ${u}`);
	};
	for (let t of e.split("\n")) {
		let e = t.replace(/\r$/, "");
		if (a) {
			e === `::${a}::` ? a = "" : c(t);
			continue;
		}
		let r = Nr(e);
		r ? (n.hasCommands = !0, l(r, t)) : c(t);
	}
	return s(), n;
}
function Ir(e) {
	return e.kind === "text" ? e.text.split("\n").length : e.closed ? 1 : 1 + Lr(e.children);
}
function Lr(e) {
	return e.reduce((e, t) => e + Ir(t), 0);
}
function Rr(e, t, n) {
	let r = [], i = t;
	for (let t of n === "head" ? e : [...e].reverse()) {
		if (i <= 0) break;
		let e = Ir(t);
		if (e <= i) r.push(t);
		else if (t.kind === "text") {
			let e = t.text.split("\n");
			r.push({
				kind: "text",
				text: (n === "head" ? e.slice(0, i) : e.slice(-i)).join("\n")
			});
		} else r.push({
			...t,
			children: Rr(t.children, i - 1, n)
		});
		i -= e;
	}
	return n === "head" ? r : r.reverse();
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/lib/color.js
var zr = /^(?:bg|text|border|fill|stroke)-/;
function Br(e) {
	return zr.test(e.trim());
}
var Vr = /* @__PURE__ */ new Map();
function Hr(e) {
	if (typeof document > "u") return;
	let t = document.createElement("span");
	t.className = e, t.style.position = "absolute", t.style.opacity = "0", t.style.pointerEvents = "none", document.body.appendChild(t);
	let n = getComputedStyle(t), r = /^(?:text|stroke|fill)-/.test(e.trim()) ? n.color : n.backgroundColor;
	if (document.body.removeChild(t), r && r !== "rgba(0, 0, 0, 0)" && r !== "transparent") return r;
}
function Ur(e) {
	if (!Br(e)) return e;
	let t = Vr.get(e);
	if (t !== void 0) return t;
	let n = Hr(e) ?? e;
	return Vr.set(e, n), n;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ProgressBar.js
function Wr({ segments: e, total: t, label: n, formatValue: r = String, height: i = "h-2", className: a }) {
	if (t === 0) return null;
	let o = e.filter((e) => e.count > 0).map((e) => `${r(e.count)} ${e.label}`).join(", ");
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: N("w-full bg-muted rounded-full flex overflow-hidden", i, a),
		title: o,
		role: "progressbar",
		"aria-label": n,
		"aria-valuetext": `${r(e.reduce((e, t) => e + t.count, 0))} of ${r(t)}. ${o}`,
		"aria-valuemin": 0,
		"aria-valuemax": t,
		"aria-valuenow": e.reduce((e, t) => e + t.count, 0),
		children: e.map((e, n) => {
			if (e.count === 0) return null;
			let a = e.count / t * 100, o = Br(e.color);
			return /* @__PURE__ */ (0, z.jsx)("div", {
				className: N(o ? e.color : void 0, i, "transition-all duration-300"),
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
function Gr(e) {
	return e.map((e, t) => e.kind === "text" ? /* @__PURE__ */ (0, z.jsx)(Sr, {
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
			children: Gr(e.children)
		})]
	}, t));
}
var Kr = {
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
function qr({ log: e, className: t }) {
	let { description: n, status: r, progress: i } = e;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("flex items-center gap-2 rounded-b border border-t-0 px-1.5 py-1 text-[11px]", t),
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
					/* @__PURE__ */ (0, z.jsx)(Wr, {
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
function Jr({ logs: e, collapsedLines: t = 5, tailLines: n, maxHeight: r, maxExpandedVh: i = 70, variant: a = "muted", bgClass: o, borderClass: s, className: c }) {
	let [l, u] = (0, R.useState)(!1), [d, f] = (0, R.useState)(!1), p = (0, R.useMemo)(() => Fr(e), [e]), m = (0, R.useMemo)(() => d ? [{
		kind: "text",
		text: e
	}] : p.sections, [
		d,
		e,
		p
	]), h = (0, R.useMemo)(() => n === void 0 ? l || r ? m : Rr(m, t, "head") : Rr(m, n, "tail"), [
		m,
		n,
		l,
		r,
		t
	]), g = (0, R.useMemo)(() => Lr(m), [m]), _ = n === void 0 && g > t, v = Kr[a], y = !d && !!(p.description || p.status || p.progress), b = r ?? `${t * 1.4}em`, x = o ?? v.bg, S = s ?? v.border;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("relative", c),
		children: [
			/* @__PURE__ */ (0, z.jsx)("pre", {
				className: N("mt-0.5 text-[11px] rounded p-1.5 whitespace-pre-wrap overflow-y-auto border transition-all duration-200", y && "rounded-b-none", v.text, x, S),
				style: { maxHeight: l ? `${i}vh` : b },
				"data-log-variant": a,
				children: Gr(h)
			}),
			p.hasCommands && /* @__PURE__ */ (0, z.jsx)("button", {
				type: "button",
				"aria-pressed": d,
				title: "Show the log exactly as it was printed",
				className: N("absolute right-1 top-1.5 rounded border px-1 text-[10px] hover:opacity-100", d ? "opacity-100" : "opacity-60", v.text, x, S),
				onClick: () => f((e) => !e),
				children: "Raw"
			}),
			y && /* @__PURE__ */ (0, z.jsx)(qr, {
				log: p,
				className: N(v.text, x, S)
			}),
			_ && /* @__PURE__ */ (0, z.jsx)("button", {
				type: "button",
				className: N("text-[10px] mt-0.5", l ? "text-muted-foreground" : "text-primary hover:opacity-80"),
				onClick: () => u((e) => !e),
				children: l ? `▲ Collapse (${g} lines)` : `▼ Show more (${g} lines)`
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/useOperations.js
function Yr(e) {
	return (0, L.useQuery)({
		queryKey: ["openapi-spec"],
		queryFn: () => e.getOpenAPISpec(),
		staleTime: 3e5
	});
}
function Xr(e) {
	let { data: t, ...n } = Yr(e);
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
function Zr({ filters: e, timeRange: t, autoSubmit: n, isSubmitting: r, submitLabel: i, submittingLabel: a, className: o, showSubmit: s = !0 }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("space-y-3", o),
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "divide-y divide-border border-y border-border",
			children: [e.map((e) => /* @__PURE__ */ (0, z.jsx)(Qr, {
				filter: e,
				autoSubmit: n
			}, e.key)), t && /* @__PURE__ */ (0, z.jsx)(ti, { timeRange: t })]
		}), !n && s && /* @__PURE__ */ (0, z.jsx)("div", {
			className: "flex justify-end",
			children: /* @__PURE__ */ (0, z.jsx)(P, {
				type: "submit",
				disabled: r,
				children: r ? a : i
			})
		})]
	});
}
function Qr({ filter: e, autoSubmit: t }) {
	let n = `clicky-param-${e.key.replace(/[^a-zA-Z0-9_-]/g, "-")}`;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		title: e.description,
		className: N("grid grid-cols-1 gap-2 py-2 sm:grid-cols-[minmax(8rem,14rem)_minmax(0,1fr)] sm:items-center", e.disabled && "opacity-60"),
		children: [/* @__PURE__ */ (0, z.jsx)("label", {
			htmlFor: n,
			className: "text-sm font-medium text-muted-foreground",
			children: e.label
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "min-w-0",
			children: $r(e, n, t)
		})]
	});
}
function $r(e, t, n) {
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
		className: ri,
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
			className: ri,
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
			className: ri,
			...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
			value: e.value.join(", "),
			list: n,
			disabled: e.disabled,
			onChange: (t) => e.onChange(ni(t.target.value))
		}), /* @__PURE__ */ (0, z.jsx)("datalist", {
			id: n,
			children: e.options.map((e) => /* @__PURE__ */ (0, z.jsx)("option", {
				value: e.value,
				label: e.label ?? e.value,
				disabled: e.disabled
			}, e.value))
		})] });
	}
	return e.kind === "multi" ? /* @__PURE__ */ (0, z.jsx)(ei, {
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
		className: ri,
		...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
		value: e.value,
		disabled: e.disabled,
		onChange: (t) => e.onChange(t.target.value)
	}) : /* @__PURE__ */ (0, z.jsx)("input", {
		id: t,
		type: "text",
		"aria-label": e.label,
		className: ri,
		value: JSON.stringify(e.value),
		disabled: !0,
		readOnly: !0
	});
}
function ei({ filter: e, id: t }) {
	let n = e.truncated && e.total ? Math.max(e.total - e.options.length, 0) : 0;
	return /* @__PURE__ */ (0, z.jsx)(ze, {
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
function ti({ timeRange: e }) {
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
function ni(e) {
	return e.split(",").map((e) => e.trim()).filter(Boolean);
}
var ri = "h-8 w-full min-w-0 rounded-md border border-input bg-background px-2 text-sm text-foreground outline-none placeholder:text-placeholder disabled:cursor-not-allowed disabled:bg-muted/40 focus-visible:ring-2 focus-visible:ring-ring";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/FilterForm.js
function ii({ client: e, path: t, method: n, parameters: r = [], initialValues: i = {}, lockedValues: a = {}, hideLocked: o = !1, enableLookup: s = n.toUpperCase() === "GET", autoSubmit: c = !1, submitLabel: l = "Execute request", submittingLabel: u = "Executing…", emptyMessage: d = "This operation does not require input.", isSubmitting: f = !1, className: p, formId: m, showSubmit: h = !0, excludedParameterNames: _ = [], presentation: v = "form", onChange: y, onSubmit: b }) {
	let x = (0, R.useMemo)(() => `${n}:${t}:${JSON.stringify(i)}:${JSON.stringify(a)}`, [
		i,
		a,
		n,
		t
	]), S = (0, R.useMemo)(() => r.filter((e) => !_.includes(e.name)), [_, r]), [C, w] = (0, R.useState)(() => xt(r, n, a, i)), [T, E] = (0, R.useState)(""), D = ht(C, 250), O = (0, R.useRef)(null), k = (0, R.useRef)(y);
	(0, R.useEffect)(() => {
		k.current = y;
	}), (0, R.useEffect)(() => {
		k.current?.(C);
	}, [C]);
	let ee = (0, R.useMemo)(() => _t(D, r), [D, r]), A = (0, L.useQuery)({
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
	}), { data: te } = Yr(e), ne = te?.components?.["x-clicky-filters"], j = (0, R.useMemo)(() => St(S, C, w, {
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
		t.length > 0 ? E(`Missing required fields: ${t.map((e) => vt(e.name)).join(", ")}`) : (E(""), await b(yt(C)));
	}
	return (0, R.useEffect)(() => {
		w(xt(r, n, a, i)), E(""), O.current = null;
	}, [x]), (0, R.useEffect)(() => {
		if (!c || r.filter((e) => e.required ? (a[e.name] ?? D[e.name] ?? "").trim() === "" : !1).length > 0) return;
		let e = yt(D), t = JSON.stringify(e);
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
		}) : /* @__PURE__ */ (0, z.jsx)(Zr, {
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
			}), h ? /* @__PURE__ */ (0, z.jsx)(P, {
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
function ai(e, t) {
	return /* @__PURE__ */ (0, z.jsx)(a, {
		title: t,
		diagnostics: oi(e)
	});
}
function oi(e) {
	let t = pi(e), n = e instanceof Error ? e.message : String(e ?? ""), r = t?.responseData, i = mi(t, "responseBody"), a = s(r ?? e, n) ?? {
		message: n || "Request failed",
		context: []
	}, o = si(r), c = [
		...ci(t),
		...li(r),
		...ui(o),
		...a.context
	], l = [
		...di(o),
		...fi(i, a.message),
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
function si(e) {
	return pi(pi(e)?.diagnostics) || null;
}
function ci(e) {
	if (!e) return [];
	let t = [], n = mi(e, "method"), r = mi(e, "url"), i = e.status;
	return n && t.push(["Method", n]), r && t.push(["URL", r]), typeof i == "number" && t.push(["Status", String(i)]), t;
}
function li(e) {
	let t = mi(pi(e), "code");
	return t ? [["Code", t]] : [];
}
function ui(e) {
	if (!e) return [];
	let t = [];
	e.provider && t.push(["Provider", e.provider]);
	let n = e.response?.durationMs;
	typeof n == "number" && t.push(["Duration", `${n}ms`]);
	let r = e.response?.returnedRows;
	return typeof r == "number" && t.push(["Rows", String(r)]), t;
}
function di(e) {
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
	let i = pi(e.request.options);
	return i && Object.keys(i).length > 0 && t.push({
		label: "Options",
		value: JSON.stringify(i, null, 2)
	}), t;
}
function fi(e, t) {
	return !e || e === t ? [] : [{
		label: "Response",
		value: e
	}];
}
function pi(e) {
	return !e || typeof e != "object" || Array.isArray(e) ? null : e;
}
function mi(e, t) {
	let n = e?.[t];
	return typeof n == "string" && n.trim() ? n : void 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/classify.js
function hi(e) {
	if (!e) return null;
	let t = e.stdout || e.output || "";
	if (!t.trim()) return null;
	try {
		return JSON.parse(t);
	} catch {
		return null;
	}
}
function gi(e, t) {
	if (t.length === 0) return [];
	let n = new Set(t);
	return e.filter((e) => (e.operation.tags ?? []).some((e) => n.has(e)) ? !0 : e.method === "get" && n.has(e.operation.operationId ?? ""));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ExecutionTree.js
function _i({ roots: e, className: t, empty: n, showControls: r, defaultOpenDepth: i = 1, costThreshold: a, renderRow: o, renderDetail: s, renderAfterChildren: c, loadChildren: l }) {
	return /* @__PURE__ */ (0, z.jsx)(He, {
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
		renderRow: ({ node: e }) => o ? o(e) : /* @__PURE__ */ (0, z.jsx)(vi, {
			node: e,
			costThreshold: a
		})
	});
}
function vi({ node: e, costThreshold: t }) {
	let n = t != null && e.cost != null && e.cost >= t;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-w-0 flex-1 flex-wrap items-center gap-2 font-mono text-xs",
		children: [
			e.status && /* @__PURE__ */ (0, z.jsx)(xi, { status: e.status }),
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "font-semibold text-foreground",
				children: e.label
			}),
			e.cost != null && /* @__PURE__ */ (0, z.jsx)("span", {
				className: n ? "text-red-600" : "text-muted-foreground",
				children: yi(e)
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
function yi(e) {
	let t = e.unit || "ms", n = e.cost ?? 0;
	return t === "ms" ? `${n.toFixed(3)}ms` : `${n} ${t}`;
}
var bi = {
	ok: "text-green-600",
	success: "text-green-600",
	error: "text-red-600",
	warning: "text-amber-500",
	running: "text-blue-600",
	pending: "text-muted-foreground"
};
function xi({ status: e }) {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: `shrink-0 ${bi[e] ?? "text-muted-foreground"}`,
		title: e,
		children: "●"
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/clicky-icon-glyphs.js
var Si = {
	"ion:warning": E,
	"ion:information-circle": Ot,
	"ion:information": Ot,
	"ion:checkmark": ct,
	"ion:close": O
}, Ci = [
	"java.",
	"javax.",
	"sun.",
	"jdk.",
	"com.sun.",
	"oracle.jrockit."
];
function wi(e, t = []) {
	return Ci.some((t) => e.startsWith(t)) || t.some((t) => e.startsWith(t));
}
function Ti(e, t) {
	return [e.split(".").filter(Boolean).pop() ?? e, t].filter(Boolean).join(".");
}
function Ei(e, t) {
	if (e) return t === void 0 ? e : `${e}:${t}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/stacktrace-parse.js
var Di = /^\s*at\s+([\w$.]+)\.([\w$<>]+)\(([^)]+)\)/, Oi = /^\.\.\.\s+\d+\s+more$/;
function ki(e) {
	let t = {
		causedBy: [],
		frames: [],
		language: "java"
	};
	if (!e || !e.trim()) return t;
	let n = [];
	for (let r of e.split("\n")) {
		let e = r.trim();
		if (!e || Oi.test(e)) continue;
		let i = Di.exec(r);
		if (i && i[1] && i[2] && i[3] !== void 0) t.frames.push(ji(i[1], i[2], i[3]));
		else if (e.startsWith("Caused by:")) t.causedBy.push(e.slice(10).trim());
		else if (e.startsWith("Internal Exception:")) t.causedBy.push(e.slice(19).trim());
		else {
			if (!t.exceptionClass) {
				let n = Ai(e);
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
function Ai(e) {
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
function ji(e, t, n) {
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
	let s = `${e}.${t}`, c = Ei(i, a) ?? (o ? "Native Method" : void 0), l = {
		functionName: s,
		displayName: Ti(e, t),
		kind: "frame",
		runtime: wi(e),
		nativeMethod: o,
		class: e,
		method: t
	};
	return i !== void 0 && (l.file = i), a !== void 0 && (l.line = a), c !== void 0 && (l.location = c), l;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/FrameSourceWindow.js
function Mi({ frame: e, className: t, focalTone: n = "error", markers: r }) {
	let i = (0, R.useMemo)(() => e.sourceLines ?? [], [e.sourceLines]), a = e.sourceStartLine ?? 0, o = e.sourceLineNumbers, s = e.line ?? -1, c = e.sourceLanguage, [l, u] = (0, R.useState)(null);
	if ((0, R.useEffect)(() => {
		if (i.length === 0) {
			u(null);
			return;
		}
		let e = !1;
		return Le(i.join("\n"), { lang: c }).then((t) => {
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
		className: N("mx-3 mb-2 ml-12 overflow-x-auto max-sm:ml-6 rounded border border-border/60 bg-muted/30 py-1 font-mono text-[11px] leading-relaxed", t),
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
						children: e ? /* @__PURE__ */ (0, z.jsx)(je, {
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
function Ni(e) {
	return !!e.sourceLines && e.sourceLines.length > 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/StackFrameRow.js
function Pi({ frame: e, index: t, showIndex: n = !1, frameActions: r, renderFramePart: i, renderFrameDetail: a, frameActionsVisibility: o = "hover" }) {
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
					icon: Fi(e),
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
			!s && Ni(e) ? /* @__PURE__ */ (0, z.jsx)("div", {
				className: "col-span-3",
				children: /* @__PURE__ */ (0, z.jsx)(Mi, { frame: e })
			}) : null,
			u ? /* @__PURE__ */ (0, z.jsx)("div", {
				className: "col-start-2 col-span-2 min-w-0",
				children: u
			}) : null
		]
	});
}
function Fi(e) {
	switch (e.kind) {
		case "locked": return ee;
		case "waiting_to_lock": return En;
		case "waiting_on":
		case "parking": return f;
	}
	return e.nativeMethod ? Zn : e.runtime ? o : e.method || e.class ? n : Tn;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/RenderedStackTrace.js
function Ii({ input: e, language: t = "java", resolver: n, contextLines: r = 3, hideRuntimeOnly: i = !1, include: a, exclude: o, frameActions: s, renderFramePart: c, renderFrameDetail: l, frameActionsVisibility: u = "hover", showFrameIndex: d = !0, frameFilter: f, renderCauseDetail: p, className: m }) {
	let h = (0, R.useMemo)(() => typeof e == "string" ? ki(e) : e, [e, t]), g = (0, R.useMemo)(() => n ? h.frames.map((e) => {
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
						icon: jn,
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
									icon: Tn,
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
				children: _.map((e, t) => /* @__PURE__ */ (0, z.jsx)(Pi, {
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
function Li(e) {
	if (typeof e == "string") try {
		return Ri(JSON.parse(e));
	} catch (t) {
		return {
			ok: !1,
			message: t instanceof Error ? t.message : "Failed to parse JSON",
			raw: e
		};
	}
	return Ri(e);
}
function Ri(e) {
	if (!e || typeof e != "object") return {
		ok: !1,
		message: "Payload must be an object",
		raw: String(e ?? "")
	};
	let t = e;
	return "version" in t && t.version === 1 && t.node && zi(t.node) ? {
		ok: !0,
		document: t
	} : zi(t) ? {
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
function zi(e) {
	return !!e && typeof e == "object" && typeof e.kind == "string";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/clicky-export/ClickyExportDialog.js
function Bi({ open: e, onClose: t, title: n = "Export", formats: r, scopes: i, onDownload: a, pendingContent: o, allowCloseWhilePending: s = !1 }) {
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
	return /* @__PURE__ */ (0, z.jsx)(rt, {
		open: e,
		onClose: t,
		title: n,
		size: "lg",
		closeOnEsc: !0,
		footer: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center justify-end gap-2",
			children: [/* @__PURE__ */ (0, z.jsx)(P, {
				variant: "outline",
				onClick: t,
				disabled: f && !s,
				children: f && s ? "Continue in background" : "Cancel"
			}), /* @__PURE__ */ (0, z.jsx)(P, {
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
						className: N("cursor-pointer rounded-md border px-3 py-1.5 text-sm transition-colors", e.scope === u ? "border-foreground/20 bg-accent text-accent-foreground" : "border-input hover:bg-accent hover:text-accent-foreground"),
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
							className: N("flex cursor-pointer items-start gap-2 rounded-md border px-3 py-2 text-left transition-colors", e.format === c ? "border-foreground/20 bg-accent text-accent-foreground" : "border-transparent hover:bg-accent hover:text-accent-foreground"),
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
									className: N("mt-0.5 shrink-0 text-sm", e.iconClassName ?? "text-muted-foreground")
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
function Vi({ formats: e, scopes: t, onDownload: n, label: r = "Export…", title: i }) {
	let [a, o] = (0, R.useState)(!1), s = (0, R.useCallback)(() => o(!1), []), c = e.length > 0, l = (0, R.useMemo)(() => c ? {
		id: "export",
		label: r,
		icon: Xn,
		section: "",
		onSelect: () => o(!0)
	} : void 0, [c, r]);
	return c ? {
		action: l,
		dialog: /* @__PURE__ */ (0, z.jsx)(Bi, {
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
var Hi = ["clicky", "json"], Ui = [
	"pdf",
	"html",
	"markdown",
	"yaml",
	"csv",
	"pretty",
	"excel",
	"slack"
], Wi = [
	"yaml",
	"json",
	"csv",
	"pdf",
	"markdown"
];
function Gi({ url: e, download: t }) {
	return !(t ? t.all ?? !0 : e) || !e ? [] : t?.formats?.length ? [...t.formats] : [...Wi];
}
function Ki(e) {
	return e?.scopes?.length ? e.scopes : [void 0];
}
function qi(e, t, n) {
	let r = n?.formatMaxRows?.[e];
	if (r) return `Limited to ${r.toLocaleString()} rows`;
	if (t === "all" && n?.allRowsMode === "buffered") return "Compatibility mode buffers the complete result";
	if (t === "all" && n?.allRowsMode === "streaming") return "Streams rows as they are read";
}
function Ji({ url: e, download: t }) {
	return e ? Gi({
		url: e,
		download: t
	}).map((e) => {
		let t = $i(e);
		return {
			format: e,
			label: t.label,
			description: t.description,
			icon: t.icon,
			...t.iconClassName ? { iconClassName: t.iconClassName } : {}
		};
	}) : [];
}
function Yi(e, t) {
	return Ki(e).map((n) => ({
		scope: n,
		label: n === "all" || n === void 0 ? Xi(t) : "Current page",
		note: (t) => qi(t, n, e)
	}));
}
function Xi(e) {
	let t = e?.total;
	if (t === void 0) return "All rows";
	let n = t.toLocaleString();
	return e?.totalRelation === "gte" ? `All ${n}+ rows` : `All ${n} rows`;
}
async function Zi({ url: e, format: t, scope: n, download: r }) {
	let i = "";
	if (await Qi({
		url: e,
		format: t,
		...n ? { scope: n } : {},
		...r ? { download: r } : {},
		onError: (e) => {
			i = e;
		}
	}), i) throw Error(i);
}
async function Qi({ url: e, format: t, scope: n, download: r, onPending: i, onError: a }) {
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
		sa(ta(i.url, t, i.label ?? r?.label, n));
	} catch (e) {
		a?.(e instanceof Error ? e.message : "Preparing the download failed");
	} finally {
		i?.(!1);
	}
}
function $i(e) {
	switch (e) {
		case "clicky": return {
			label: "Clicky",
			description: "Rendered Clicky JSON with the rich Clicky viewer",
			icon: ce,
			accept: "application/json+clicky, application/clicky+json;q=0.9, application/json;q=0.8,*/*;q=0.7"
		};
		case "json": return {
			label: "JSON",
			description: "Plain JSON for inspecting the raw response body",
			icon: Vn,
			accept: "application/json, text/plain;q=0.8,*/*;q=0.7"
		};
		case "ndjson": return {
			label: "NDJSON",
			description: "Newline-delimited JSON for streaming data pipelines",
			icon: Vn,
			accept: "application/x-ndjson, application/ndjson;q=0.9,*/*;q=0.7"
		};
		case "pdf": return {
			label: "PDF",
			description: "Portable document for sharing and printing",
			icon: Jt,
			iconClassName: "text-rose-600 dark:text-rose-400",
			accept: "application/pdf, */*;q=0.7"
		};
		case "html": return {
			label: "HTML",
			description: "Browser-ready HTML preview of the formatted output",
			icon: Ge,
			accept: "text/html, */*;q=0.7"
		};
		case "markdown": return {
			label: "Markdown",
			description: "Markdown formatted for docs, comments, and chat",
			icon: Hn,
			accept: "text/markdown, text/plain;q=0.8,*/*;q=0.7"
		};
		case "yaml": return {
			label: "YAML",
			description: "YAML for config-friendly inspection and export",
			icon: Ge,
			iconClassName: "text-violet-600 dark:text-violet-400",
			accept: "application/yaml, text/yaml;q=0.9, text/plain;q=0.8,*/*;q=0.7"
		};
		case "csv": return {
			label: "CSV",
			description: "Comma-separated values for spreadsheets and imports",
			icon: Un,
			iconClassName: "text-emerald-600 dark:text-emerald-400",
			accept: "text/csv, text/plain;q=0.8,*/*;q=0.7"
		};
		case "pretty": return {
			label: "Pretty",
			description: "Human-readable plain text output from the formatter",
			icon: Ge,
			accept: "text/plain, */*;q=0.7"
		};
		case "excel": return {
			label: "Excel",
			description: "Spreadsheet workbook for offline analysis",
			icon: sn,
			accept: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet, */*;q=0.7"
		};
		case "slack": return {
			label: "Slack",
			description: "Slack Block Kit JSON for chat-native output",
			icon: on,
			accept: "application/vnd.slack.block-kit+json, application/json;q=0.8,*/*;q=0.7"
		};
	}
}
function ea(e, t) {
	let n = typeof window > "u" ? "http://localhost" : window.location.origin, r = new URL(e, n);
	return r.searchParams.set("format", t === "clicky" ? "clicky-json" : t), ca(e) ? r.toString() : `${r.pathname}${r.search}${r.hash}`;
}
function ta(e, t, n, r) {
	let i = ea(e, t), a = typeof window > "u" ? "http://localhost" : window.location.origin, o = new URL(i, a);
	return o.searchParams.set("filename", na(e, t, n)), o.searchParams.set("_download", Date.now().toString()), r && o.searchParams.set("scope", r), r === "all" && (o.searchParams.delete("limit"), o.searchParams.delete("offset"), o.searchParams.delete("page")), ca(i) ? o.toString() : `${o.pathname}${o.search}${o.hash}`;
}
function na(e, t, n) {
	return `${ia(n || ra(e) || "clicky-output")}${aa(t)}`;
}
function ra(e) {
	let t = typeof window > "u" ? "http://localhost" : window.location.origin;
	return new URL(e, t).pathname.split("/").filter(Boolean).at(-1) ?? "";
}
function ia(e) {
	return Ct(e.trim().replace(/\.[a-z0-9]+$/i, "").replace(/[^a-z0-9._-]+/gi, "-").replace(/-+/g, "-"), "._-") || "clicky-output";
}
function aa(e) {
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
var oa = "clicky-download-frame";
function sa(e) {
	if (typeof document > "u") return;
	let t = document.getElementById(oa);
	t || (t = document.createElement("iframe"), t.id = oa, t.name = oa, t.title = "Clicky download target", t.setAttribute("aria-hidden", "true"), t.tabIndex = -1, t.style.display = "none", document.body.appendChild(t)), t.src = e;
}
function ca(e) {
	return /^[a-z][a-z\d+\-.]*:/i.test(e) || e.startsWith("//");
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/debugConsoleSignal.js
var la = /* @__PURE__ */ new Set(), ua = /* @__PURE__ */ new Set();
function da(e) {
	return ua.add(e), () => {
		ua.delete(e);
	};
}
function fa() {
	return la.size > 0;
}
function pa(e = {}) {
	for (let t of la) t(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/useDebugAction.js
function ma() {
	let e = (0, R.useSyncExternalStore)(da, fa, () => !1);
	return (0, R.useMemo)(() => e ? {
		id: "show-query",
		label: "Debug",
		icon: Nn,
		section: "",
		onSelect: () => pa({ tab: "queries" })
	} : void 0, [e]);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/useClickyTableMenu.js
function ha({ url: e, download: t, pagination: n }) {
	let r = ma(), i = Vi({
		formats: (0, R.useMemo)(() => Ji({
			url: e,
			download: t
		}), [t, e]),
		scopes: (0, R.useMemo)(() => Yi(t, n), [t, n]),
		onDownload: (0, R.useCallback)(({ format: n, scope: r }) => Zi({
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
var ga = {
	operations: [],
	operationsLoading: !1
}, _a = (0, R.createContext)(ga);
function va(e) {
	let t = (0, R.useContext)(L.QueryClientContext), [n] = (0, R.useState)(() => new L.QueryClient({ defaultOptions: { queries: {
		staleTime: 3e4,
		retry: 1
	} } })), { actions: r, dialog: i } = ha({
		url: e.url,
		download: e.download,
		pagination: e.pagination
	}), a = (0, R.useMemo)(() => [...e.menuActions ?? [], ...r], [e.menuActions, r]), o = /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [i, /* @__PURE__ */ (0, z.jsx)(ya, {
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
		children: e.url ? /* @__PURE__ */ (0, z.jsx)(Sa, {
			...e,
			url: e.url
		}) : /* @__PURE__ */ (0, z.jsx)(xa, {
			data: e.data,
			...e.className ? { className: e.className } : {}
		})
	})] });
	return !t && (e.url || e.commandRuntime) ? /* @__PURE__ */ (0, z.jsx)(L.QueryClientProvider, {
		client: n,
		children: o
	}) : o;
}
function ya({ commandRuntime: e, onTableRowClick: t, getTableRowHref: n, isTableRowClickable: r, tableSearch: i, tableTimeRange: a, tableExternalFilters: o, tableCellFilters: s, onTableCellFilterChange: c, tablePagination: l, tableSort: u, onTableSortChange: d, tableInfinite: f, tableRowSelection: p, tableHiddenColumns: m, tableMenuActions: h, tableLoading: g, tableRenderRowDetail: _, tableCellRenderers: v, tableRenderRowCard: y, tableDetailStyle: b, tableDetailDialogSize: x, tableDetailDialogTitle: S, children: C }) {
	if (!e) {
		let e = t || n || r || i || a || o || s || c || l || u !== void 0 || d || f || p || m || h || g || _ || v || y || b || x || S;
		return /* @__PURE__ */ (0, z.jsx)(_a.Provider, {
			value: e ? {
				...ga,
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
			} : ga,
			children: C
		});
	}
	return /* @__PURE__ */ (0, z.jsx)(ba, {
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
function ba({ commandRuntime: e, onTableRowClick: t, getTableRowHref: n, isTableRowClickable: r, tableSearch: i, tableTimeRange: a, tableExternalFilters: o, tableCellFilters: s, onTableCellFilterChange: c, tablePagination: l, tableSort: u, onTableSortChange: d, tableInfinite: f, tableRowSelection: p, tableHiddenColumns: m, tableMenuActions: h, tableLoading: g, tableRenderRowDetail: _, tableCellRenderers: v, tableRenderRowCard: y, tableDetailStyle: b, tableDetailDialogSize: x, tableDetailDialogTitle: S, children: C }) {
	let { operations: w, isLoading: T } = Xr(e.client), E = (0, R.useMemo)(() => ({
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
	return /* @__PURE__ */ (0, z.jsx)(_a.Provider, {
		value: E,
		children: C
	});
}
function xa({ data: e, className: t }) {
	if (e === void 0) return /* @__PURE__ */ (0, z.jsx)(B, {
		className: t,
		title: "No Clicky data",
		message: "Provide either a local data payload or a URL."
	});
	let n = Li(e);
	return n.ok ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: t,
		children: /* @__PURE__ */ (0, z.jsx)(V, { node: n.document.node })
	}) : /* @__PURE__ */ (0, z.jsx)(Da, {
		parsed: n,
		className: t
	});
}
function Sa({ data: e, dataFormat: t, url: n, view: r, download: i, className: a }) {
	let o = (0, R.useMemo)(() => Fa({
		data: e,
		url: n,
		view: r
	}), [
		e,
		n,
		r
	]), s = (0, R.useMemo)(() => o.filter(Ra), [o]), c = (0, R.useMemo)(() => o.filter(za), [o]), l = (0, R.useMemo)(() => Gi({
		url: n,
		download: i
	}), [i, n]), [u, d] = (0, R.useState)(() => o[0] ?? "clicky");
	(0, R.useEffect)(() => {
		o.includes(u) || d(o[0] ?? "clicky");
	}, [u, o]);
	let f = ea(n, u), p = e === void 0 ? void 0 : t, m = (0, L.useQuery)({
		queryKey: [
			"clicky",
			u,
			f
		],
		enabled: La(u) && u !== p,
		queryFn: async () => Ea(f, u)
	}), h = u !== p && m.data?.kind === "text" ? m.data.text : void 0, g = u === "clicky" && h !== void 0 ? h : e, _ = (0, R.useMemo)(() => Va(e), [e]), v = u === "json" && h !== void 0 ? Va(h) : _, y = za(u) ? u : null, b = Ha(g), x = l.length > 0 && !b, S = `Fetching ${f}`, C = (0, R.useContext)(_a), w = b && u === "clicky", T = (0, R.useMemo)(() => {
		if (!w || o.length <= 1) return [];
		let e = $i(u);
		return [{
			id: "view",
			label: `View: ${Ia(u)}`,
			icon: e.icon,
			...e.iconClassName ? { iconClassName: e.iconClassName } : {},
			section: "",
			children: o.map((e) => {
				let t = $i(e);
				return {
					id: `view-${e}`,
					label: Ia(e),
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
		className: N("space-y-density-3", a),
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
						className: N("rounded-md border px-2.5 py-1 text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2", u === e ? "border-foreground/20 bg-accent text-foreground" : "border-transparent text-muted-foreground hover:border-foreground/20 hover:text-foreground"),
						children: Ia(e)
					}, e))
				}),
				c.length > 0 && /* @__PURE__ */ (0, z.jsx)(Ca, {
					activeFormat: y,
					formats: c,
					onSelect: d
				}),
				/* @__PURE__ */ (0, z.jsxs)("div", {
					className: "ml-auto flex items-center gap-2",
					children: [La(u) && m.isFetching && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "text-xs text-muted-foreground",
						children: "Refreshing…"
					}), x && /* @__PURE__ */ (0, z.jsx)(wa, {
						url: n,
						...i ? { download: i } : {}
					})]
				})
			]
		}), u === "pdf" ? /* @__PURE__ */ (0, z.jsx)(Oa, { src: f }) : u === "html" ? /* @__PURE__ */ (0, z.jsx)(ka, { src: f }) : u === "excel" ? /* @__PURE__ */ (0, z.jsx)(Aa, {
			title: "Excel preview",
			message: "Excel output is available for download, but not inline preview.",
			href: f
		}) : u === "clicky" ? m.isPending && g === void 0 ? /* @__PURE__ */ (0, z.jsx)(B, {
			title: "Loading Clicky",
			message: S
		}) : m.isError && g === void 0 ? ai(m.error, `Failed to load ${f}`) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [m.isError && e !== void 0 && ai(m.error, `Refresh failed: ${f}`), /* @__PURE__ */ (0, z.jsx)(_a.Provider, {
			value: {
				...C,
				tableMenuActions: E
			},
			children: /* @__PURE__ */ (0, z.jsx)(xa, {
				data: g,
				className: "flex min-h-0 flex-1 flex-col"
			})
		})] }) : u === "json" ? m.isPending && v === void 0 ? /* @__PURE__ */ (0, z.jsx)(B, {
			title: "Loading JSON",
			message: S
		}) : m.isError && v === void 0 ? ai(m.error, `Failed to load ${f}`) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [m.isError && _ !== void 0 && ai(m.error, `Refresh failed: ${f}`), /* @__PURE__ */ (0, z.jsx)(Na, { value: v })] }) : m.isPending ? /* @__PURE__ */ (0, z.jsx)(B, {
			title: `Loading ${Ia(u)}`,
			message: S
		}) : m.isError ? ai(m.error, `Failed to load ${Ia(u)} from ${f}`) : /* @__PURE__ */ (0, z.jsx)(ja, {
			format: u,
			response: m.data
		})]
	});
}
function Ca({ activeFormat: e, formats: t, onSelect: n }) {
	let r = (0, R.useRef)(null), i = (0, R.useRef)(null), [a, o] = (0, R.useState)(!1);
	return Ta(a, r, i, () => o(!1)), /* @__PURE__ */ (0, z.jsxs)("div", {
		ref: r,
		className: "relative",
		children: [/* @__PURE__ */ (0, z.jsx)("button", {
			ref: i,
			type: "button",
			"aria-label": "Open additional view menu",
			"aria-haspopup": "menu",
			"aria-expanded": a,
			"aria-pressed": e != null,
			className: N("inline-flex h-[34px] w-[34px] items-center justify-center rounded-md border border-input bg-background text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2", e && "border-foreground/20 bg-accent text-foreground"),
			onClick: () => o((e) => !e),
			children: /* @__PURE__ */ (0, z.jsx)(D, {
				icon: x,
				className: "text-sm"
			})
		}), a && /* @__PURE__ */ (0, z.jsx)("div", {
			role: "menu",
			className: "absolute left-0 top-[calc(100%+0.375rem)] z-50 min-w-[18rem] rounded-md border border-border bg-popover p-1.5 text-popover-foreground shadow-lg shadow-black/5",
			children: t.map((t) => {
				let r = t === e, i = $i(t);
				return /* @__PURE__ */ (0, z.jsxs)("button", {
					type: "button",
					role: "menuitemradio",
					"aria-checked": r,
					className: N("flex w-full items-start gap-3 rounded-md px-3 py-2 text-left text-sm transition-colors hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:outline-none", r && "bg-accent/70"),
					onClick: () => {
						n(t), o(!1);
					},
					children: [/* @__PURE__ */ (0, z.jsx)(D, {
						icon: i.icon,
						className: N("mt-0.5 shrink-0 text-base", i.iconClassName ?? "text-muted-foreground", r && !i.iconClassName && "text-foreground")
					}), /* @__PURE__ */ (0, z.jsxs)("span", {
						className: "min-w-0 flex-1",
						children: [/* @__PURE__ */ (0, z.jsxs)("span", {
							className: "flex items-center justify-between gap-3",
							children: [/* @__PURE__ */ (0, z.jsx)("span", {
								className: "font-medium",
								children: i.label
							}), r && /* @__PURE__ */ (0, z.jsx)(D, {
								icon: ct,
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
function wa({ url: e, download: t }) {
	let [n, r] = (0, R.useState)(!1), i = (0, R.useMemo)(() => Ji({
		url: e,
		download: t
	}), [t, e]), a = (0, R.useMemo)(() => Yi(t), [t]);
	return i.length === 0 ? null : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)("button", {
		type: "button",
		"aria-label": t?.label ? `Export ${t.label}` : "Export",
		className: "inline-flex items-center gap-2 rounded-md border border-input bg-background px-3 py-1.5 text-xs font-medium transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2",
		onClick: () => r(!0),
		children: [/* @__PURE__ */ (0, z.jsx)(D, {
			icon: Xn,
			className: "text-sm"
		}), /* @__PURE__ */ (0, z.jsx)("span", { children: "Export" })]
	}), /* @__PURE__ */ (0, z.jsx)(Bi, {
		open: n,
		onClose: () => r(!1),
		formats: i,
		scopes: a,
		onDownload: ({ format: n, scope: r }) => Zi({
			url: e,
			format: n,
			scope: r,
			...t ? { download: t } : {}
		})
	})] });
}
function Ta(e, t, n, r) {
	ot(e, () => {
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
function Ea(e, t) {
	return fetch(e, { headers: { Accept: $i(t).accept } }).then(async (n) => {
		if (!n.ok) throw Tt(n, "GET", e, await bt(n, "json"));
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
function Da({ parsed: e, className: t }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("rounded-md border border-destructive/30 bg-destructive/5 p-density-3", t),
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
		className: N("rounded-md border p-density-3", n === "destructive" && "border-destructive/30 bg-destructive/5", n === "warning" && "border-yellow-500/30 bg-yellow-500/5", n === "default" && "border-border bg-muted/30", r),
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: N("text-sm font-medium", n === "destructive" && "text-destructive", n === "warning" && "text-yellow-700 dark:text-yellow-400"),
			children: e
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mt-1 text-xs text-muted-foreground",
			children: t
		})]
	});
}
function Oa({ src: e }) {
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
function ka({ src: e }) {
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
function Aa({ title: e, message: t, href: n }) {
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
function ja({ format: e, response: t }) {
	let n = $i(e);
	if (e === "slack") {
		let e = t?.kind === "text" ? Va(t.text) : void 0;
		return /* @__PURE__ */ (0, z.jsx)(Na, {
			value: e,
			emptyLabel: n.label
		});
	}
	return /* @__PURE__ */ (0, z.jsx)(Ma, {
		title: `${n.label} output`,
		content: t?.kind === "text" ? t.text : ""
	});
}
function Ma({ title: e, content: t }) {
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
function Na({ value: e, emptyLabel: t = "JSON" }) {
	let n = (0, R.useMemo)(() => Wa(e), [e]);
	return e === void 0 ? /* @__PURE__ */ (0, z.jsx)(B, {
		title: `No ${t} payload`,
		message: "The response did not include a JSON body to inspect."
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		"aria-label": "JSON tree",
		className: "overflow-hidden rounded-md border border-border bg-background",
		children: /* @__PURE__ */ (0, z.jsx)(He, {
			roots: n,
			className: "min-h-[12rem]",
			showControls: n.some((e) => (e.children?.length ?? 0) > 0),
			getKey: (e) => e.id,
			getChildren: (e) => e.children,
			renderRow: ({ node: e }) => /* @__PURE__ */ (0, z.jsx)(Pa, { node: e }),
			rowClass: () => "hover:bg-accent",
			empty: /* @__PURE__ */ (0, z.jsx)("div", {
				className: "px-3 py-4 text-sm text-muted-foreground",
				children: "No JSON fields."
			}),
			toolbarClassName: "pl-3"
		})
	});
}
function Pa({ node: e }) {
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
				className: N("min-w-0 break-words", t),
				children: e.preview
			})
		]
	});
}
function Fa({ data: e, url: t, view: n }) {
	let r = Ba(n, "clicky", e, t), i = Ba(n, "json", e, t), a = [];
	r && (t || e !== void 0) && a.push("clicky"), i && (t || e !== void 0) && a.push("json");
	for (let r of Ui) Ba(n, r, e, t) && t && a.push(r);
	return a.length === 0 && (t || e !== void 0) && a.push("clicky"), a;
}
function Ia(e) {
	return $i(e).label;
}
function La(e) {
	return e !== "pdf" && e !== "html" && e !== "excel";
}
function Ra(e) {
	return Hi.includes(e);
}
function za(e) {
	return Ui.includes(e);
}
function Ba(e, t, n, r) {
	let i = t === "clicky" || t === "json" ? r != null || n !== void 0 : !!r;
	return e === void 0 ? i : Array.isArray(e) ? e.length === 0 ? !1 : t === "clicky" ? e.includes("clicky") || e.includes("json") : e.includes(t) : t in e ? !!e[t] : t === "clicky" && e.json === !0 || i;
}
function Va(e) {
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
function Ha(e) {
	if (e === void 0) return !1;
	let t = Li(e);
	return t.ok ? Ua(t.document.node) : !1;
}
function Ua(e) {
	return e ? !!(e.kind === "table" || e.children?.some(Ua) || e.items?.some(Ua) || e.fields?.some((e) => Ua(e.value)) || e.label && Ua(e.label) || e.content && Ua(e.content) || e.tooltip && Ua(e.tooltip) || e.columns?.some((e) => e.header && Ua(e.header)) || e.rows?.some((e) => Object.values(e.cells).some((e) => Ua(e))) || e.rows?.some((e) => e.detail && Ua(e.detail))) : !1;
}
function Wa(e) {
	return Array.isArray(e) ? e.map((e, t) => Ga(String(t), e, `$[${t}]`)) : Ja(e) ? Object.entries(e).map(([e, t]) => Ga(e, t, `$.${e}`)) : e === void 0 ? [] : [Ga("$", e, "$")];
}
function Ga(e, t, n) {
	let r = Ka(t, n);
	return {
		id: n,
		key: e,
		value: t,
		preview: qa(t),
		...r ? { children: r } : {}
	};
}
function Ka(e, t) {
	if (Array.isArray(e)) return e.map((e, n) => Ga(String(n), e, `${t}[${n}]`));
	if (Ja(e)) return Object.entries(e).map(([e, n]) => Ga(e, n, `${t}.${e}`));
}
function qa(e) {
	if (Array.isArray(e)) return `[${e.length} item${e.length === 1 ? "" : "s"}]`;
	if (Ja(e)) {
		let t = Object.keys(e).length;
		return `{${t} key${t === 1 ? "" : "s"}}`;
	}
	return typeof e == "string" ? JSON.stringify(e) : e === void 0 ? "undefined" : String(e);
}
function Ja(e) {
	return typeof e == "object" && !!e && !Array.isArray(e);
}
var Ya = { "text-muted": "text-muted-foreground" };
function Xa(e) {
	return e.split(/\s+/).map((e) => Ya[e] ?? e).join(" ");
}
function Za(e) {
	let t = e.style?.className;
	if (!t) return e;
	let n = Xa(t);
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
	let t = Za(e);
	switch (t.kind) {
		case "text": return /* @__PURE__ */ (0, z.jsx)($a, { node: t });
		case "link": return /* @__PURE__ */ (0, z.jsx)(to, { node: t });
		case "link-command": return /* @__PURE__ */ (0, z.jsx)(no, { node: t });
		case "icon": return /* @__PURE__ */ (0, z.jsx)(so, { node: t });
		case "list": return /* @__PURE__ */ (0, z.jsx)(wo, { node: t });
		case "map": return /* @__PURE__ */ (0, z.jsx)(To, { node: t });
		case "table": return /* @__PURE__ */ (0, z.jsx)(Do, { node: t });
		case "tree": return /* @__PURE__ */ (0, z.jsx)(rs, { node: t });
		case "object-graph": return /* @__PURE__ */ (0, z.jsx)(S, { roots: t.objects ?? [] });
		case "execution-tree": return /* @__PURE__ */ (0, z.jsx)(_i, { roots: t.executionRoots ?? [] });
		case "code": return /* @__PURE__ */ (0, z.jsx)(Ne, {
			language: t.language,
			source: t.source ?? t.plain ?? "",
			highlightedHtml: t.highlightedHtml
		});
		case "heading": return /* @__PURE__ */ (0, z.jsx)(co, { node: t });
		case "blockquote": return /* @__PURE__ */ (0, z.jsx)(fo, { node: t });
		case "admonition": return /* @__PURE__ */ (0, z.jsx)(po, { node: t });
		case "footnote-ref": return /* @__PURE__ */ (0, z.jsx)(_o, { node: t });
		case "footnote": return /* @__PURE__ */ (0, z.jsx)(vo, { node: t });
		case "footnotes": return /* @__PURE__ */ (0, z.jsx)(yo, { node: t });
		case "collapsed": return /* @__PURE__ */ (0, z.jsx)(ss, { node: t });
		case "stacktrace": return /* @__PURE__ */ (0, z.jsx)(os, { node: t });
		case "button": return /* @__PURE__ */ (0, z.jsx)(cs, { node: t });
		case "button-group": return /* @__PURE__ */ (0, z.jsx)(ls, { node: t });
		case "html": return /* @__PURE__ */ (0, z.jsx)(us, { node: t });
		case "comment": return /* @__PURE__ */ (0, z.jsx)(Qa, { node: t });
		case "badge": return /* @__PURE__ */ (0, z.jsx)(as, { node: t });
		default: return /* @__PURE__ */ (0, z.jsx)("pre", {
			className: "rounded-md border border-border bg-muted p-density-3 text-xs",
			children: JSON.stringify(t, null, 2)
		});
	}
}
function Qa({ node: e }) {
	let t = e.text ?? e.plain, n = /* @__PURE__ */ (0, z.jsx)(eo, { node: e }), r = e.style?.maxWidth && e.style.maxWidth > 0 ? Math.min(e.style.maxWidth, 50) : 50, i = e.style?.maxLines && e.style.maxLines > 0 ? Math.min(e.style.maxLines, 3) : 3, a = ds({
		...e.style,
		maxWidth: r,
		maxLines: i
	}, t);
	return !t && !e.children?.length ? null : /* @__PURE__ */ (0, z.jsx)("div", {
		className: N("mt-1 text-xs leading-snug text-muted-foreground", e.style?.className),
		style: a,
		title: e.tooltip?.plain ?? t,
		children: n
	});
}
function $a({ node: e }) {
	let t = ds(e.style, e.text ?? e.plain), n = /* @__PURE__ */ (0, z.jsx)(eo, { node: e });
	return !e.style && !e.tooltip ? /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: n }) : /* @__PURE__ */ (0, z.jsx)("span", {
		style: t,
		title: e.tooltip?.plain,
		className: N(e.style?.className, (e.text ?? "").includes("\n") && "whitespace-pre-wrap"),
		children: n
	});
}
function eo({ node: e }) {
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [e.text, e.children?.map((e, t) => /* @__PURE__ */ (0, z.jsx)(R.Fragment, { children: /* @__PURE__ */ (0, z.jsx)(V, { node: e }) }, t))] });
}
function to({ node: e }) {
	let t = /* @__PURE__ */ (0, z.jsx)(eo, { node: e }), n = ds(e.style, e.text ?? e.plain), r = Ss(e.target), i = r === "_blank" ? "noopener noreferrer" : void 0;
	return e.href ? /* @__PURE__ */ (0, z.jsx)("a", {
		href: e.href,
		target: r,
		rel: i,
		title: e.tooltip?.plain,
		style: n,
		className: N(e.style?.className, "inline cursor-pointer"),
		children: t
	}) : /* @__PURE__ */ (0, z.jsx)("span", {
		style: n,
		children: t
	});
}
function no({ node: e }) {
	let t = (0, R.useContext)(_a), n = (0, R.useMemo)(() => ps(e), [e]), r = (0, R.useMemo)(() => ms(n, t.commandRuntime, t.operations), [
		n,
		t.commandRuntime,
		t.operations
	]), i = n.target ?? "Dialog", a = t.commandRuntime != null, [o, s] = (0, R.useState)(!1), [c, l] = (0, R.useState)(!1);
	if (!a) return /* @__PURE__ */ (0, z.jsx)("span", {
		title: e.tooltip?.plain,
		className: N(e.style?.className),
		children: /* @__PURE__ */ (0, z.jsx)(eo, { node: e })
	});
	if (i === "_self" || i === "_window" || i === "_tab") {
		let n = t.commandRuntime?.hrefForCommand?.(r) ?? bs(r);
		return n ? /* @__PURE__ */ (0, z.jsx)("a", {
			href: n,
			target: Ss(i),
			rel: i === "_self" ? void 0 : "noopener noreferrer",
			title: e.tooltip?.plain,
			style: ds(e.style, e.text ?? e.plain),
			className: N(e.style?.className, "inline cursor-pointer"),
			children: /* @__PURE__ */ (0, z.jsx)(eo, { node: e })
		}) : /* @__PURE__ */ (0, z.jsx)("span", {
			title: e.tooltip?.plain,
			className: N(e.style?.className),
			children: /* @__PURE__ */ (0, z.jsx)(eo, { node: e })
		});
	}
	return i === "_clicky" ? /* @__PURE__ */ (0, z.jsx)(ro, {
		node: e,
		onClick: () => t.commandRuntime?.onNavigate?.(r)
	}) : i === "Hover" ? /* @__PURE__ */ (0, z.jsx)(Ae, {
		delay: 75,
		cardClassName: "w-[28rem] max-w-[calc(100vw-2rem)] whitespace-normal p-0",
		trigger: /* @__PURE__ */ (0, z.jsx)(ro, { node: e }),
		children: /* @__PURE__ */ (0, z.jsx)("div", {
			className: "max-h-[26rem] overflow-auto p-density-3",
			children: /* @__PURE__ */ (0, z.jsx)(ao, { resolved: r })
		})
	}) : i === "Expand" ? /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline",
		children: [/* @__PURE__ */ (0, z.jsx)(ro, {
			node: e,
			ariaExpanded: c,
			onClick: () => l((e) => !e)
		}), c && /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mt-2 rounded-md border border-border bg-background p-density-3",
			children: /* @__PURE__ */ (0, z.jsx)(ao, { resolved: r })
		})]
	}) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)(ro, {
		node: e,
		ariaExpanded: o,
		onClick: () => s(!0)
	}), /* @__PURE__ */ (0, z.jsx)(io, {
		open: o,
		onClose: () => s(!1),
		resolved: r
	})] });
}
function ro({ node: e, onClick: t, ariaExpanded: n }) {
	let r = ds(e.style, e.text ?? e.plain);
	return /* @__PURE__ */ (0, z.jsx)("button", {
		type: "button",
		title: e.tooltip?.plain,
		"aria-expanded": n,
		onClick: (e) => {
			e.preventDefault(), t?.();
		},
		style: r,
		className: N("inline cursor-pointer appearance-none border-0 bg-transparent p-0 text-left align-baseline text-inherit", e.style?.className),
		children: /* @__PURE__ */ (0, z.jsx)(eo, { node: e })
	});
}
function io({ open: e, onClose: t, resolved: n }) {
	let r = (0, R.useContext)(_a), i = n.operation, a = i?.operation.parameters ?? [], o = (0, R.useMemo)(() => _s(a, n.request), [a, n.request]), [s, c] = (0, R.useState)(null), [l, u] = (0, R.useState)(""), [d, f] = (0, R.useState)(!1), [p, m] = (0, R.useState)(!1), h = e && n.request.autoRun === !0 && i != null && vs(a, o).length === 0;
	(0, R.useEffect)(() => {
		e || (m(!1), c(null), u(""));
	}, [e, n.request.command]);
	async function g(e) {
		if (r.commandRuntime && i) {
			f(!0), u("");
			try {
				let t = await ys(r.commandRuntime.client, i, e);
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
	]), /* @__PURE__ */ (0, z.jsx)(rt, {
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
					children: /* @__PURE__ */ (0, z.jsx)(ii, {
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
				}) : /* @__PURE__ */ (0, z.jsx)(oo, {
					response: s,
					pending: d,
					emptyMessage: "Run the command to load a Clicky response."
				})
			]
		})
	});
}
function ao({ resolved: e }) {
	let t = (0, R.useContext)(_a), n = e.operation, r = n?.operation.parameters ?? [], i = (0, R.useMemo)(() => _s(r, e.request), [r, e.request]), a = (0, R.useMemo)(() => vs(r, i), [i, r]), o = (0, L.useQuery)({
		queryKey: [
			"clicky-command",
			e.request.command,
			n?.method,
			n?.path,
			i
		],
		enabled: t.commandRuntime != null && n != null && a.length === 0,
		retry: 0,
		queryFn: async () => ys(t.commandRuntime.client, n, i)
	});
	return t.commandRuntime ? n ? a.length > 0 ? /* @__PURE__ */ (0, z.jsx)(B, {
		title: "Missing required parameters",
		message: `This link is missing: ${a.map((e) => fs(e.name)).join(", ")}.`,
		tone: "warning"
	}) : o.isPending ? /* @__PURE__ */ (0, z.jsx)(B, {
		title: "Running command",
		message: "Loading Clicky response…"
	}) : o.isError ? /* @__PURE__ */ (0, z.jsx)(B, {
		title: "Command failed",
		message: o.error instanceof Error ? o.error.message : "Request failed",
		tone: "destructive"
	}) : /* @__PURE__ */ (0, z.jsx)(oo, {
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
function oo({ response: e, pending: t = !1, emptyMessage: n }) {
	if (t) return /* @__PURE__ */ (0, z.jsx)(B, {
		title: "Running command",
		message: "Loading Clicky response…"
	});
	if (!e) return /* @__PURE__ */ (0, z.jsx)(B, {
		title: "No response",
		message: n
	});
	let r = Cs(e) ? e.parsed ?? hi(e) : e, i = Cs(e) ? e.stdout || e.output || e.message || "" : typeof e == "string" ? e : JSON.stringify(e, null, 2), a = typeof r == "string" || typeof r == "object" && r ? r : i, o = a === "" ? null : Li(a);
	return o?.ok ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "rounded-md border border-border bg-background p-density-3",
		children: /* @__PURE__ */ (0, z.jsx)(V, { node: o.document.node })
	}) : typeof r == "object" && r ? /* @__PURE__ */ (0, z.jsx)(Na, { value: r }) : /* @__PURE__ */ (0, z.jsx)(Ma, {
		title: "Response body",
		content: i
	});
}
function so({ node: e }) {
	let t = ds(e.style, e.plain ?? e.unicode), n = e.style?.className, r = e.iconify ? Si[e.iconify] : void 0;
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
function co({ node: e }) {
	let t = lo(e.level), n = e.content ?? Co(e), r = ds(e.style, H(n)), i = N(uo(t), "text-foreground", e.style?.className);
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
function lo(e) {
	return Number.isFinite(e) ? Math.min(6, Math.max(1, Math.trunc(e ?? 1))) : 1;
}
function uo(e) {
	switch (e) {
		case 1: return "text-2xl font-semibold leading-tight";
		case 2: return "text-xl font-semibold leading-tight";
		case 3: return "text-lg font-semibold leading-snug";
		case 4: return "text-base font-semibold leading-snug";
		case 5: return "text-sm font-semibold leading-snug";
		default: return "text-xs font-semibold uppercase leading-snug text-muted-foreground";
	}
}
function fo({ node: e }) {
	let t = e.content ?? Co(e);
	return t ? /* @__PURE__ */ (0, z.jsx)("blockquote", {
		className: "border-l-4 border-border pl-density-3 text-sm leading-relaxed text-muted-foreground",
		children: /* @__PURE__ */ (0, z.jsx)(V, { node: t })
	}) : null;
}
function po({ node: e }) {
	let t = mo(e.severity), n = e.label ?? {
		kind: "text",
		text: fs(t),
		plain: fs(t)
	}, r = go(t);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		role: t === "danger" || t === "warning" ? "alert" : "note",
		"data-severity": t,
		className: N("rounded-md border px-density-3 py-density-2", r.container),
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: N("text-sm font-semibold", r.title),
			children: /* @__PURE__ */ (0, z.jsx)(V, { node: n })
		}), e.content && /* @__PURE__ */ (0, z.jsx)("div", {
			className: N("mt-1 text-sm leading-relaxed", r.body),
			children: /* @__PURE__ */ (0, z.jsx)(V, { node: e.content })
		})]
	});
}
function mo(e) {
	let t = (e ?? "note").trim().toLowerCase();
	return t === "info" || t === "tip" || t === "warning" || t === "danger" || t === "note" ? t : "note";
}
var ho = {
	info: "note",
	tip: "tip",
	warning: "warning",
	danger: "caution",
	note: "default"
};
function go(e) {
	let t = At(ho[e] ?? "default");
	return {
		container: t.subtle,
		title: t.title,
		body: t.content
	};
}
function _o({ node: e }) {
	let t = xo(e.id);
	return t ? /* @__PURE__ */ (0, z.jsx)("sup", {
		id: So("fnref", t),
		className: "align-super text-[0.75em]",
		children: /* @__PURE__ */ (0, z.jsx)("a", {
			href: `#${So("fn", t)}`,
			"aria-label": `Footnote ${t}`,
			className: "text-primary hover:underline",
			children: `[^${t}]`
		})
	}) : null;
}
function vo({ node: e }) {
	let t = xo(e.id);
	return t ? /* @__PURE__ */ (0, z.jsxs)("div", {
		id: So("fn", t),
		className: "text-sm text-muted-foreground",
		children: [
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "mr-2 font-mono text-xs text-foreground",
				children: `[^${t}]`
			}),
			e.content && /* @__PURE__ */ (0, z.jsx)(V, { node: e.content }),
			/* @__PURE__ */ (0, z.jsx)(bo, { id: t })
		]
	}) : null;
}
function yo({ node: e }) {
	let t = (e.items ?? []).filter((e) => xo(e.id));
	return t.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)("section", {
		"aria-label": "Footnotes",
		className: "border-t border-border pt-density-2 text-xs text-muted-foreground",
		children: /* @__PURE__ */ (0, z.jsx)("ol", {
			className: "ml-5 list-decimal space-y-1",
			children: t.map((e, t) => /* @__PURE__ */ (0, z.jsxs)("li", {
				id: So("fn", e.id ?? ""),
				children: [e.content && /* @__PURE__ */ (0, z.jsx)(V, { node: e.content }), /* @__PURE__ */ (0, z.jsx)(bo, { id: e.id ?? "" })]
			}, `${e.id}-${t}`))
		})
	});
}
function bo({ id: e }) {
	return /* @__PURE__ */ (0, z.jsx)("a", {
		href: `#${So("fnref", e)}`,
		"aria-label": `Back to footnote reference ${e}`,
		className: "ml-2 text-primary hover:underline",
		children: "back"
	});
}
function xo(e) {
	return (e ?? "").trim();
}
function So(e, t) {
	return `${e}-${encodeURIComponent(t)}`;
}
function Co(e) {
	let t = e.text ?? e.plain;
	return t ? {
		kind: "text",
		text: t,
		plain: t
	} : void 0;
}
function wo({ node: e }) {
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
		className: N("ml-5 space-y-1 text-sm", r),
		children: t.map((e, t) => /* @__PURE__ */ (0, z.jsx)("li", { children: /* @__PURE__ */ (0, z.jsx)(V, { node: e }) }, t))
	});
}
function To({ node: e }) {
	let t = (0, R.useContext)(_a), n = (e.fields ?? []).filter((e) => !(t.tablePagination && Eo(e)));
	if (n.length === 0) return null;
	let r = n.filter((e) => Os(e.value)), i = n.filter((e) => !Os(e.value));
	return r.length === 0 && i.length === 1 && i[0]?.value.kind === "table" ? /* @__PURE__ */ (0, z.jsx)(V, { node: i[0].value }) : /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-density-4",
		children: [r.length > 0 && /* @__PURE__ */ (0, z.jsx)("dl", {
			className: "grid gap-density-3 md:grid-cols-2",
			children: r.map((e) => /* @__PURE__ */ (0, z.jsxs)("div", { children: [/* @__PURE__ */ (0, z.jsx)("dt", {
				className: "text-xs font-semibold uppercase tracking-wide text-muted-foreground",
				children: e.label || fs(e.name)
			}), /* @__PURE__ */ (0, z.jsx)("dd", {
				className: "mt-1 text-sm text-foreground",
				children: /* @__PURE__ */ (0, z.jsx)(V, { node: e.value })
			})] }, e.name))
		}), i.map((e) => /* @__PURE__ */ (0, z.jsxs)("section", {
			className: "space-y-2",
			children: [/* @__PURE__ */ (0, z.jsx)("div", {
				className: "text-xs font-semibold uppercase tracking-wide text-muted-foreground",
				children: e.label || fs(e.name)
			}), /* @__PURE__ */ (0, z.jsx)("div", {
				className: "rounded-md border border-border bg-background p-density-3",
				children: /* @__PURE__ */ (0, z.jsx)(V, { node: e.value })
			})]
		}, e.name))]
	});
}
function Eo(e) {
	if ((e.label || e.name || "").toLowerCase() !== "page" || e.value.kind !== "map") return !1;
	let t = new Set((e.value.fields ?? []).map((e) => e.name.toLowerCase()));
	return t.has("limit") && t.has("offset") && t.has("total");
}
function Do({ node: e }) {
	return /* @__PURE__ */ (0, z.jsx)(Oo, {
		columns: e.columns ?? [],
		rows: e.rows ?? [],
		...e.autoFilter === void 0 ? {} : { autoFilter: e.autoFilter }
	});
}
function Oo({ columns: e, rows: t, autoFilter: n, onTableRowClick: r, getTableRowHref: i, isTableRowClickable: a, search: o, timeRange: s, externalFilters: c, cellFilters: l, onCellFilterChange: u, pagination: d, sort: f, onSortChange: p, infinite: h, rowSelection: g, hiddenColumns: _, menuActions: v, loading: b, renderRowDetail: x, cellRenderers: S, renderRowCard: C, detailStyle: w, detailDialogSize: T, detailDialogTitle: E }) {
	let D = (0, R.useContext)(_a), O = r ?? D.onTableRowClick, k = i ?? D.getTableRowHref, ee = a ?? D.isTableRowClickable, A = o ?? D.tableSearch, te = s ?? D.tableTimeRange, ne = c ?? D.tableExternalFilters, j = l ?? D.tableCellFilters, re = u ?? D.onTableCellFilterChange, ie = d ?? D.tablePagination, ae = f === void 0 ? D.tableSort : f, M = p ?? D.onTableSortChange, oe = h ?? D.tableInfinite, se = g ?? D.tableRowSelection, ce = _ ?? D.tableHiddenColumns, N = v ?? D.tableMenuActions, P = b ?? D.tableLoading, le = x ?? D.tableRenderRowDetail, ue = S ?? D.tableCellRenderers, de = C ?? D.tableRenderRowCard, fe = w ?? D.tableDetailStyle, pe = T ?? D.tableDetailDialogSize, me = E ?? D.tableDetailDialogTitle, he = new Set(ce), ge = e.filter((e) => !he.has(e.name));
	if (ge.length === 0) return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "text-sm text-muted-foreground",
		children: "No data"
	});
	if (jo(ge, t)) return /* @__PURE__ */ (0, z.jsx)(ko, {
		columns: ge,
		rows: t
	});
	let _e = new Map(e.map((e) => [e.name, e])), ve = ge.map((e) => {
		let t = Mo(e), n = No(e), r = e.type === "json", i = {
			key: `cells.${e.name}`,
			accessor: (t) => t.cells[e.name],
			label: e.header ? /* @__PURE__ */ (0, z.jsx)(V, { node: e.header }) : e.label || fs(e.name),
			...e.align ? { align: e.align } : {},
			...M ? { sortable: !!e.sortKey } : e.sortable === void 0 ? {} : { sortable: e.sortable },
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
				accessor: (t) => Es(t.cells[e.name], e),
				serverFilterValue: (e) => typeof e == "string" || typeof e == "number" ? String(e) : void 0,
				serverFilterLabel: (t, n) => typeof t == "string" || typeof t == "number" ? String(t) : H(n.cells[e.name])
			};
		}
		return n ? {
			...i,
			kind: "tags",
			render: (e) => /* @__PURE__ */ (0, z.jsx)(Fo, { node: e }),
			sortValue: (e) => Ho(e),
			filterValue: (e) => Vo(e)
		} : r ? {
			...i,
			render: (e) => /* @__PURE__ */ (0, z.jsx)(Io, { node: e }),
			sortValue: (e) => Go(e),
			filterValue: (e) => Go(e)
		} : t ? {
			...i,
			kind: "tags",
			render: (t) => {
				let n = Ko(t, e);
				return /* @__PURE__ */ (0, z.jsx)(m, {
					tags: n,
					maxVisible: 3
				});
			},
			sortValue: (t) => Ko(t, e).length,
			filterValue: (t) => Ko(t, e).map((e) => e.token)
		} : {
			...i,
			...e.kind ? { kind: e.kind } : {},
			render: (e) => {
				let t = e;
				return t.kind === "code" ? /* @__PURE__ */ (0, z.jsx)(Ao, { node: t }) : /* @__PURE__ */ (0, z.jsx)(V, { node: t });
			},
			sortValue: (e) => ws(e),
			filterValue: (e) => H(e)
		};
	}).map((e, t) => {
		let n = ue?.[ge[t].name];
		return n ? {
			...e,
			render: (e, r) => n(Es(e, ge[t]), Ds(r, _e))
		} : e;
	}), ye = ie || M ? void 0 : ge.find((e) => e.sortable !== !1) ?? ge[0], be = ae ? (() => {
		let e = ge.find((e) => e.sortKey === ae.key);
		if (!e) throw Error(`Server sort key ${ae.key} does not match a Clicky column`);
		return {
			key: `cells.${e.name}`,
			dir: ae.dir
		};
	})() : ae === null ? null : void 0, xe = M ? (e) => {
		if (!e) {
			M(null);
			return;
		}
		let t = e.key.startsWith("cells.") ? e.key.slice(6) : e.key, n = ge.find((e) => e.name === t);
		if (!n?.sortKey) throw Error(`Clicky column ${t} does not declare a server sort key`);
		M({
			key: n.sortKey,
			dir: e.dir
		});
	} : void 0;
	return /* @__PURE__ */ (0, z.jsx)(y, {
		className: "min-h-0 flex-1",
		data: t,
		columns: ve,
		defaultHiddenColumns: ge.filter((e) => e.defaultHidden).map((e) => `cells.${e.name}`),
		...n === void 0 ? {} : { autoFilter: n },
		...ye ? { defaultSort: {
			key: `cells.${ye.name}`,
			dir: "asc"
		} } : {},
		...be === void 0 ? {} : { sort: be },
		...xe ? {
			onSortChange: xe,
			manualSort: !0
		} : {},
		getRowId: (e, t) => se?.getRowId(e, t) ?? (de && typeof Ds(e, _e).id == "string" ? String(Ds(e, _e).id) : void 0) ?? `${t}-${ge.map((t) => H(e.cells[t.name])).filter(Boolean).join("|")}`,
		...se ? { rowSelection: se } : {},
		...O ? { onRowClick: O } : {},
		...k ? { getRowHref: k } : {},
		...O && (ee || k) ? { isRowClickable: ee ?? ((e) => !!k?.(e)) } : {},
		...A ? { externalSearch: A } : {},
		...te ? { externalTimeRange: te } : {},
		...ne ? { externalFilters: ne } : {},
		...j ? { cellFilters: j } : {},
		...re ? { onCellFilterChange: re } : {},
		...ie ? { pagination: ie } : {},
		...oe ? { infinite: oe } : {},
		...N ? { menuActions: N } : {},
		...P === void 0 ? {} : { loading: P },
		...le ? { renderExpandedRow: (e) => le(Ds(e, _e)) } : {},
		...de ? { renderCard: (e) => de(Ds(e, _e)) } : {},
		...fe ? { detailStyle: fe } : {},
		...pe ? { detailDialogSize: pe } : {},
		...me ? { detailDialogTitle: (e) => me(Ds(e, _e)) } : {}
	});
}
function ko({ columns: e, rows: t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "space-y-2",
		children: t.map((t, n) => {
			let r = Xo(t, e, n), i = Yo(t, e);
			return /* @__PURE__ */ (0, z.jsxs)("details", {
				className: "rounded-md border border-border bg-background",
				children: [/* @__PURE__ */ (0, z.jsx)("summary", {
					className: "cursor-pointer px-3 py-2 text-sm font-medium text-foreground",
					children: r
				}), /* @__PURE__ */ (0, z.jsx)("div", {
					className: "border-t border-border p-3",
					children: /* @__PURE__ */ (0, z.jsx)(To, { node: i })
				})]
			}, Zo(t, e, n));
		})
	});
}
function Ao({ node: e }) {
	return /* @__PURE__ */ (0, z.jsx)(Ne, {
		language: e.language,
		source: e.source ?? e.plain ?? "",
		highlightedHtml: e.highlightedHtml,
		inline: !0
	});
}
function jo(e, t) {
	return t.length === 0 || e.some((e) => No(e) || e.type === "json") ? !1 : t.every((t) => {
		let n = e.map((e) => t.cells[e.name]).filter(Boolean);
		if (n.length === 0) return !1;
		let r = n.filter(Jo);
		return r.length > 0 && r.length === n.length;
	});
}
function Mo(e) {
	if (e.kind === "tags") return !0;
	let t = e.name.toLowerCase();
	return /(^|[._-])(tags?|labels?|annotations?)$/.test(t);
}
function No(e) {
	return e.type === "key_value" || e.type === "key_values";
}
var Po = /* @__PURE__ */ new Set([
	"",
	"\"\"",
	"null",
	"[]",
	"{}"
]);
function Fo({ node: e }) {
	let t = Lo(e), n = t.filter((e) => !Po.has(Uo(e.value).trim()));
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
		value: Uo(e.value)
	})));
	return /* @__PURE__ */ (0, z.jsx)(m, {
		tags: r,
		maxVisible: 3
	});
}
function Io({ node: e }) {
	let t = Wo(e);
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "max-h-40 min-w-40 max-w-xl overflow-auto text-xs",
		onClick: (e) => e.stopPropagation(),
		children: /* @__PURE__ */ (0, z.jsx)(Me, {
			data: t,
			defaultOpenDepth: 0
		})
	});
}
function Lo(e) {
	if (!e) return [];
	if (e.kind === "map") return Ro(e.fields ?? []);
	if (e.kind === "list") return (e.items ?? []).flatMap((e) => Lo(e));
	let t = e.kind === "code" ? e.source : e.text ?? e.plain;
	if (!t) return [];
	try {
		return zo(JSON.parse(t));
	} catch {
		return [];
	}
}
function Ro(e) {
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
function zo(e) {
	if (Array.isArray(e)) return e.flatMap(zo);
	if (!e || typeof e != "object") return [];
	let t = e, n = Object.keys(t).find((e) => /^(key|name)$/i.test(e)), r = Object.keys(t).find((e) => /^value$/i.test(e));
	return n && r && typeof t[n] == "string" ? [{
		key: t[n],
		value: Bo(t[r])
	}] : Object.keys(t).sort((e, t) => e.localeCompare(t)).map((e) => ({
		key: e,
		value: Bo(t[e])
	}));
}
function Bo(e) {
	if (Array.isArray(e)) return {
		kind: "list",
		plain: JSON.stringify(e),
		items: e.map(Bo)
	};
	if (e && typeof e == "object") {
		let t = e;
		return {
			kind: "map",
			plain: JSON.stringify(e),
			fields: Object.keys(t).sort((e, t) => e.localeCompare(t)).map((e) => ({
				name: e,
				value: Bo(t[e])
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
function Vo(e) {
	return Lo(e).map((e) => `${e.key}=${Uo(e.value)}`).filter((e) => !e.endsWith("="));
}
function Ho(e) {
	return Vo(e).join(", ");
}
function Uo(e) {
	let t = H(e).trim();
	if (t) return t;
	let n = Wo(e);
	return n === void 0 ? "" : JSON.stringify(n);
}
function Wo(e) {
	if (!e) return;
	if (e.kind === "map") return Object.fromEntries((e.fields ?? []).map((e) => [e.name, Wo(e.value)]));
	if (e.kind === "list") return (e.items ?? []).map(Wo);
	let t = e.kind === "code" ? e.source ?? e.plain : e.text ?? e.plain;
	if (t === void 0) return H(e);
	try {
		return JSON.parse(t);
	} catch {
		return t;
	}
}
function Go(e) {
	let t = Wo(e);
	return t === void 0 ? "" : JSON.stringify(t);
}
function Ko(e, t) {
	if (!Mo(t)) return [];
	let n = qo(e);
	return b(n);
}
function qo(e) {
	if (!e) return [];
	if (e.kind === "map" && e.fields?.length) return Object.fromEntries(e.fields.map((e) => [e.name, H(e.value)]).filter(([, e]) => e.trim() !== ""));
	if (e.kind === "list" && e.items?.length) return e.items.map((e) => H(e)).filter(Boolean);
	let t = H(e).trim();
	return t ? t.split(/[,\s]+/).map((e) => e.trim()).filter(Boolean) : [];
}
function Jo(e) {
	if (!e) return !1;
	if (e.kind === "map") return (e.fields ?? []).length > 0;
	if (e.kind === "table") return (e.rows ?? []).length > 0;
	if (e.kind !== "list") return !1;
	let t = e.items ?? [];
	return t.length > 0 && t.every(Jo);
}
function Yo(e, t) {
	return {
		kind: "map",
		fields: t.flatMap((t) => {
			let n = e.cells[t.name];
			return n ? [{
				name: t.name,
				label: H(t.header) || t.label || fs(t.name),
				value: n
			}] : [];
		})
	};
}
function Xo(e, t, n) {
	let r = ns(t.find((t) => es(e.cells[t.name]))?.label ?? t[0]?.label ?? t[0]?.name ?? "Item"), i = Qo(e, t);
	return i ? `${r} ${n + 1}: ${i}` : `${r} ${n + 1}`;
}
function Zo(e, t, n) {
	return `${n}-${Qo(e, t) || t.map((t) => H(e.cells[t.name])).join("|")}`;
}
function Qo(e, t) {
	for (let n of [
		"name",
		"title",
		"agreementname",
		"companyname",
		"customernumber",
		"id",
		"guid"
	]) for (let r of t) {
		let t = $o(e.cells[r.name], n);
		if (t) return t;
	}
	for (let n of t) {
		let t = H(e.cells[n.name]).trim();
		if (t) return t;
	}
	return "";
}
function $o(e, t) {
	if (!e) return "";
	if (e.kind === "map") {
		for (let n of e.fields ?? []) if (ts(n.name) === t) {
			let e = H(n.value).trim();
			if (e) return e;
		}
	}
	for (let n of e.fields ?? []) {
		let e = $o(n.value, t);
		if (e) return e;
	}
	for (let n of e.items ?? []) {
		let e = $o(n, t);
		if (e) return e;
	}
	return "";
}
function es(e) {
	return !!(H(e).trim() || (e?.fields ?? []).length > 0);
}
function ts(e) {
	return e.toLowerCase().replace(/[^a-z0-9]/g, "");
}
function ns(e) {
	let t = fs(e).trim();
	return t.endsWith("s") ? t.slice(0, -1) : t;
}
function rs({ node: e }) {
	let t = e.roots ?? [];
	return t.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)(He, {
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
function is(e) {
	return e === "pill" || e === "rounded" || e === "square";
}
function as({ node: e }) {
	let t = { variant: "label" };
	return e.badgeLabel !== void 0 && (t.label = e.badgeLabel), e.badgeValue !== void 0 && (t.value = e.badgeValue), e.badgeColor !== void 0 && (t.color = e.badgeColor), e.badgeText !== void 0 && (t.textColor = e.badgeText), e.badgeIcon !== void 0 && (t.icon = e.badgeIcon), is(e.badgeShape) && (t.shape = e.badgeShape), /* @__PURE__ */ (0, z.jsx)(F, { ...t });
}
function os({ node: e }) {
	let t = {
		causedBy: e.causedBy ?? [],
		frames: e.frames ?? [],
		language: "java",
		...e.exceptionClass === void 0 ? {} : { exceptionClass: e.exceptionClass },
		...e.message === void 0 ? {} : { message: e.message }
	};
	return /* @__PURE__ */ (0, z.jsx)(Ii, {
		input: t,
		className: "space-y-1"
	});
}
function ss({ node: e }) {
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
function cs({ node: e }) {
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
function ls({ node: e }) {
	let t = e.items ?? [];
	return t.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex flex-wrap gap-2",
		children: t.map((e, t) => /* @__PURE__ */ (0, z.jsx)(V, { node: e }, t))
	});
}
function us({ node: e }) {
	let t = Ve(e.html ?? "");
	if (!t) return null;
	let n = ke(t) ? "div" : "span";
	return /* @__PURE__ */ (0, z.jsx)(n, { dangerouslySetInnerHTML: { __html: t } });
}
function ds(e, t) {
	if (!e) return t?.includes("\n") ? { whiteSpace: "pre-wrap" } : void 0;
	let n = {};
	e.color && (n.color = e.color), e.backgroundColor && (n.backgroundColor = e.backgroundColor), e.bold && (n.fontWeight = 700), e.faint && (n.opacity = .7), e.italic && (n.fontStyle = "italic");
	let r = [];
	return e.underline && r.push("underline"), e.strikethrough && r.push("line-through"), r.length > 0 && (n.textDecoration = r.join(" ")), (e.textTransform === "uppercase" || e.textTransform === "lowercase" || e.textTransform === "capitalize") && (n.textTransform = e.textTransform), e.maxWidth && e.maxWidth > 0 && (n.maxWidth = `${e.maxWidth}ch`), e.maxLines && e.maxLines > 0 && (n.display = "-webkit-box", n.overflow = "hidden", n.WebkitLineClamp = e.maxLines, n.WebkitBoxOrient = "vertical", n.whiteSpace = "pre-wrap"), e.truncateMode === "suffix" && e.maxWidth && (!e.maxLines || e.maxLines <= 1) && (n.overflow = "hidden", n.textOverflow = "ellipsis", n.whiteSpace = "nowrap", n.display = "inline-block", n.verticalAlign = "bottom"), e.monospace && (n.fontFamily = "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, \"Liberation Mono\", \"Courier New\", monospace"), !n.whiteSpace && t?.includes("\n") && (n.whiteSpace = "pre-wrap"), Object.keys(n).length > 0 ? n : void 0;
}
function fs(e) {
	return e.replace(/([a-z])([A-Z])/g, "$1 $2").replace(/_/g, " ").replace(/\b\w/g, (e) => e.toUpperCase());
}
function ps(e) {
	return {
		command: e.command ?? "",
		args: e.args ?? [],
		flags: e.flags ?? {},
		target: e.target ?? "Dialog",
		autoRun: e.autoRun ?? !1
	};
}
function ms(e, t, n) {
	return {
		request: e,
		operation: t?.resolveCommand?.(e, n) ?? hs(e, n)
	};
}
function hs(e, t) {
	let n = gs(e.command);
	if (n) return t.find((e) => {
		let t = gs(e.operation["x-clicky"]?.command);
		return t && t === n ? !0 : gs(e.operation.operationId?.replaceAll("_", "/")) === n;
	});
}
function gs(e) {
	return (e ?? "").trim().replace(/^\//, "").replace(/\s+/g, "/").replace(/\/+/g, "/").toLowerCase();
}
function _s(e, t) {
	let n = { ...t.flags }, r = [...t.args ?? []], i = e.filter((e) => Et(e)), a = 0;
	for (let e of i) if (e.name === "args") {
		let e = r.slice(a);
		e.length > 0 && (n.args = e.join(",")), a = r.length;
	} else a < r.length && (n[e.name] = r[a] ?? "", a += 1);
	return n;
}
function vs(e, t) {
	return e.filter((e) => e.required && (t[e.name] ?? "").trim() === "");
}
async function ys(e, t, n) {
	return e.executeCommand(t.path, t.method, wt(yt(n), t.operation.parameters ?? []), { Accept: "application/json+clicky" });
}
function bs(e) {
	let t = e.operation;
	if (!t) return;
	let n = _s(t.operation.parameters ?? [], e.request), r = wt(yt(n), t.operation.parameters ?? []), i = xs(t.path, r);
	return t.method.toUpperCase(), i;
}
function xs(e, t) {
	let n = new URL(e, "http://localhost"), r = { ...t };
	for (let [e, i] of Object.entries(t)) if (n.pathname.includes(`{${e}}`)) {
		if (Array.isArray(i)) throw Error(`Path parameter ${e} must be a scalar value`);
		n.pathname = n.pathname.replace(`{${e}}`, encodeURIComponent(i)), delete r[e];
	}
	for (let [e, t] of Object.entries(r)) n.searchParams.set(e, Array.isArray(t) ? t.join(",") : t);
	return `${n.pathname}${n.search}`;
}
function Ss(e) {
	if (e === "_self") return "_self";
	if (e === "_window" || e === "_tab") return "_blank";
}
function Cs(e) {
	return typeof e == "object" && !!e && ("stdout" in e || "output" in e || "message" in e);
}
function ws(e) {
	return e?.filterValue === void 0 ? H(e) : e.filterValue;
}
var Ts = /* @__PURE__ */ new Set([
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
function Es(e, t) {
	if (e == null) return;
	if (e.kind === "execution-tree") return e.executionRoots ?? [];
	if (e.kind === "object-graph") return e.objects ?? [];
	if (e.kind === "map" || e.kind === "list") return Wo(e);
	if (e.kind === "code" && e.language === "json") return JSON.parse(e.source ?? "null");
	if (e.filterValue !== void 0) return e.filterValue;
	let n = H(e);
	return n === "" && t?.type !== void 0 && Ts.has(t.type) ? null : n;
}
function Ds(e, t) {
	return Object.fromEntries(Object.entries(e.cells).map(([e, n]) => [e, Es(n, t.get(e))]));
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
	if (e.kind === "html") return gt(Ve(e.html ?? "")).trim();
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
function Os(e) {
	return e.kind === "text" || e.kind === "link" || e.kind === "link-command" || e.kind === "icon" || e.kind === "html" || e.kind === "footnote-ref" || e.kind === "badge" || e.kind === "button" || e.kind === "button-group";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/GaugeHoverCard.js
function ks({ title: e, rows: t, footer: n, trigger: r, placement: i = "top", className: a }) {
	return /* @__PURE__ */ (0, z.jsx)(Ae, {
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
						className: N("text-right font-medium text-foreground", e.tone),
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
var As = (e) => Math.min(1, Math.max(0, e));
function js(e, t, n = 1e3) {
	let r = e !== void 0, i = (e ?? 0) / n, a = t !== void 0 && t > 0, o = a ? t / n : void 0, s = Math.max(1, Math.ceil(a ? o : i));
	return {
		hasUsage: r,
		usageUnits: i,
		barCount: s,
		pct: a ? Math.min(100, Math.round(i / o * 100)) : 0,
		bars: Array.from({ length: s }, (e, t) => ({ fill: As(i - t) })),
		...o !== void 0 && { limitUnits: o }
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ProgressBars.js
function Ms(e, [t, n]) {
	return e >= n ? "bg-red-500" : e >= t ? "bg-amber-500" : "bg-emerald-500";
}
function Ns({ icon: e }) {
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
function Ps(e) {
	return Number.isInteger(e) ? String(e) : e.toFixed(1);
}
function Fs({ model: e, thresholds: t, stats: n, perBar: r, format: i, error: a }) {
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
function Is({ model: e, orientation: t, variant: n, barLabel: r, tone: i }) {
	let a = n === "cell", o = t === "vertical", s = e.barCount > 4, c = o ? "items-end" : "flex-col justify-center", l = o ? void 0 : a ? "w-10" : "w-16", u = a ? "h-4 gap-px" : "h-10 gap-0.5", d = o ? N("h-full", a ? s ? "w-[3px]" : "w-1.5" : s ? "w-1" : "w-2", a ? "rounded-[2px]" : "rounded-sm") : "min-h-px w-full flex-1 rounded-[2px]";
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: N("flex shrink-0", c, l, u),
		"aria-hidden": a ? "true" : void 0,
		"data-orientation": t,
		"data-bar-count": e.barCount,
		"data-bar-density": s ? "compact" : "default",
		children: e.bars.map((e, t) => {
			let n = `${Math.round(e.fill * 100)}%`, s = `${r} ${t + 1}: ${n}`;
			return /* @__PURE__ */ (0, z.jsx)("span", {
				className: N("relative overflow-hidden bg-muted", d),
				title: s,
				"aria-label": a ? void 0 : s,
				"data-fill": e.fill,
				children: /* @__PURE__ */ (0, z.jsx)("span", {
					className: N("absolute bottom-0 left-0 transition-all duration-300", i),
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
function Ls({ title: e, icon: t, showLabel: n }) {
	return !t && !n ? null : /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex min-w-0 items-center gap-1 text-xs text-muted-foreground",
		children: [t ? /* @__PURE__ */ (0, z.jsx)(Ns, { icon: t }) : null, n && /* @__PURE__ */ (0, z.jsx)("span", {
			className: "min-w-0 truncate",
			children: e
		})]
	});
}
function Rs({ text: e, error: t, isCell: n }) {
	return t ? /* @__PURE__ */ (0, z.jsx)("span", {
		className: N("min-w-0 max-w-full truncate text-red-500", !n && "text-xs"),
		title: t.message,
		children: t.message
	}) : /* @__PURE__ */ (0, z.jsx)("span", {
		className: N("shrink-0 font-semibold tabular-nums text-foreground", !n && "text-xs"),
		children: e
	});
}
function zs({ model: e, showCapacity: t, formatUnits: n, withUnit: r }) {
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
function Bs({ title: e, titleText: t, isCell: n, showAccessibleLabel: r, bars: i, value: a, label: o, hoverRows: s, hoverFooter: c, className: l }) {
	let u = s.length > 0, d = u || r ? t : void 0, f = n ? /* @__PURE__ */ (0, z.jsxs)("span", {
		className: N("inline-flex min-w-0 items-center gap-1.5 whitespace-nowrap align-middle text-xs", l),
		title: u ? void 0 : t,
		"aria-label": d,
		children: [
			o,
			i,
			a
		]
	}) : /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("flex flex-col items-center gap-1", l),
		title: u ? void 0 : d,
		"aria-label": d,
		children: [
			i,
			a,
			o
		]
	});
	return u ? /* @__PURE__ */ (0, z.jsx)(ks, {
		title: e,
		rows: s,
		footer: c,
		trigger: f,
		...!n && { className: "w-full justify-center" }
	}) : f;
}
function Vs({ usage: e, max: t, unit: n, title: r, icon: i, thresholds: a = [75, 90], variant: o = "default", showLabel: s = !0, showValue: c = !0, showCapacity: l = !1, orientation: u = "vertical", stats: d, hoverCard: f = !0, hoverFooter: p, error: m = null, className: h }) {
	let { perBar: g = 1e3, label: _ = "cores", barLabel: v = "core", format: y = Ps } = n ?? {}, b = js(e, t, g), x = (e) => _ ? `${e} ${_}` : e, { caption: S, compact: C } = zs({
		model: b,
		showCapacity: l,
		formatUnits: y,
		withUnit: x
	}), w = `${r}: ${m ? m.message : C}`, T = o === "cell", E = f ? Fs({
		model: b,
		thresholds: a,
		error: m,
		stats: d,
		perBar: g,
		format: (e) => x(y(e))
	}) : [];
	return /* @__PURE__ */ (0, z.jsx)(Bs, {
		title: r,
		titleText: w,
		isCell: T,
		showAccessibleLabel: !s || !c,
		bars: /* @__PURE__ */ (0, z.jsx)(Is, {
			model: b,
			orientation: u,
			variant: o,
			barLabel: v,
			tone: Ms(b.pct, a)
		}),
		value: c && /* @__PURE__ */ (0, z.jsx)(Rs, {
			text: T ? C : S,
			error: m,
			isCell: T
		}),
		label: /* @__PURE__ */ (0, z.jsx)(Ls, {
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
var Hs = {
	neutral: "bg-muted-foreground/40",
	success: "bg-green-500",
	warning: "bg-yellow-500",
	danger: "bg-red-500",
	info: "bg-blue-500"
}, Us = {
	neutral: "text-foreground",
	success: "text-green-600 dark:text-green-400",
	warning: "text-yellow-600 dark:text-yellow-400",
	danger: "text-red-600 dark:text-red-400",
	info: "text-blue-600 dark:text-blue-400"
};
function U({ label: e, value: t, barPct: n, tone: r = "neutral", className: i }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("flex min-w-0 flex-col gap-0.5 rounded-md border border-border bg-background px-density-2 py-1", i),
		"data-metric": e,
		children: [
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: "text-[9px] uppercase leading-none tracking-wide text-muted-foreground",
				children: e
			}),
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: N("truncate text-xs font-semibold tabular-nums", Us[r]),
				children: t
			}),
			n !== void 0 && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "h-0.5 w-full overflow-hidden rounded-full bg-muted",
				children: /* @__PURE__ */ (0, z.jsx)("div", {
					className: N("h-full transition-all duration-300", Hs[r]),
					style: { width: `${n}%` },
					"data-metric-bar": ""
				})
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/OpenInFilesLink.js
function Ws({ target: e, onOpenFile: t, className: n }) {
	return /* @__PURE__ */ (0, z.jsxs)(P, {
		type: "button",
		variant: "link",
		size: "sm",
		className: N("h-auto gap-1 p-0 text-xs", n),
		title: `Open ${e.file}${e.line ? `:${e.line}` : ""} in Files`,
		onClick: (n) => {
			n.stopPropagation(), t(e);
		},
		children: [/* @__PURE__ */ (0, z.jsx)(D, {
			icon: kn,
			className: "text-xs"
		}), "Open in Files"]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/filterState.js
function Gs() {
	return {
		status: /* @__PURE__ */ new Map(),
		framework: /* @__PURE__ */ new Map()
	};
}
function Ks(e, t) {
	if (t.size === 0) return !0;
	let n = /* @__PURE__ */ new Set(), r = /* @__PURE__ */ new Set();
	for (let [e, i] of t.entries()) i === "include" && n.add(e), i === "exclude" && r.add(e);
	return e && r.has(e) ? !1 : n.size === 0 || !!e && n.has(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/status.js
function qs(e) {
	return e.flatMap((e) => e.children?.length ? qs(e.children) : [e]);
}
var Js = () => ({
	total: 0,
	passed: 0,
	failed: 0,
	warned: 0,
	aborted: 0,
	skipped: 0,
	pending: 0,
	running: 0,
	timedout: 0
}), Ys = (e, t) => {
	e.total += t.total, e.passed += t.passed, e.failed += t.failed, e.warned += t.warned, e.aborted += t.aborted, e.skipped += t.skipped, e.pending += t.pending, e.running += t.running, e.timedout += t.timedout;
}, Xs = (e) => ({
	total: e.Total,
	passed: e.Passed,
	failed: e.Failed,
	warned: e.Warned || 0,
	aborted: e.Aborted || 0,
	skipped: e.Skipped,
	pending: e.Pending || 0,
	running: e.Running || 0,
	timedout: e.Timedout || 0
}), Zs = (e) => {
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
function Qs(e) {
	if (e.summary) return Xs(e.summary);
	if (!e.children || e.children.length === 0) return Zs(e);
	let t = Js();
	for (let n of e.children) Ys(t, Qs(n));
	return t;
}
function $s(e) {
	let t = Js();
	for (let n of e) Ys(t, tc(n));
	return t;
}
var ec = [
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
function tc(e) {
	if (e.framework === "task") {
		let t = Js();
		for (let n of e.children || []) Ys(t, tc(n));
		return t;
	}
	if (e.summary) return Xs(e.summary);
	if (!e.children || e.children.length === 0) return Zs(e);
	let t = Js();
	for (let n of e.children) Ys(t, tc(n));
	return t;
}
function nc(e) {
	return e.failed ? !0 : (e.children || []).some(nc);
}
function rc(e) {
	return e.timed_out ? !0 : (e.children || []).some(rc);
}
function ic(e) {
	if (e.duration && e.duration > 0) return e.duration;
	let t = 0;
	for (let n of e.children || []) t += ic(n);
	return t;
}
function ac(e) {
	return e.timed_out ? "timedout" : e.running ? "running" : e.pending ? "pending" : e.failed ? "failed" : e.warned ? "warned" : e.aborted ? "aborted" : e.skipped ? "skipped" : e.passed ? "passed" : null;
}
function oc(e) {
	let t = ac(e);
	if (t) return t;
	if (!e.children?.length) return null;
	let n = Qs(e);
	return rc(e) ? "timedout" : n.failed > 0 ? "failed" : n.warned > 0 ? "warned" : n.aborted > 0 ? "aborted" : n.running > 0 ? "running" : n.pending > 0 ? "pending" : n.total > 0 && n.skipped === n.total ? "skipped" : "passed";
}
function sc(e) {
	if (e <= 0) return "";
	let t = e / 1e6;
	return t < 1e3 ? `${t.toFixed(0)}ms` : `${(t / 1e3).toFixed(1)}s`;
}
function cc(e, t) {
	return e ? t !== "go test" || e.endsWith("/") ? e : e.split("/").map((e, t) => t === 0 ? e.replace(/^Test/, "").replace(/([a-z0-9])([A-Z])/g, "$1 $2") : e.replace(/_/g, " ")).join(" / ") : "";
}
function lc(e) {
	let t = /* @__PURE__ */ new Set(), n = (e) => {
		e.framework && e.framework !== "task" && t.add(e.framework), (e.children || []).forEach(n);
	};
	return e.forEach(n), Array.from(t).sort();
}
function uc(e) {
	let { summary: t, ...n } = e;
	return n;
}
function dc(e, t, n) {
	let r = ac(e);
	return r !== null && Ks(r, t) && Ks(e.framework, n);
}
function fc(e, t, n) {
	if (e.children && e.children.length > 0) {
		let r = e.children.map((e) => fc(e, t, n)).filter(Boolean);
		return r.length === 0 ? null : {
			...uc(e),
			children: r
		};
	}
	return dc(e, t, n) ? e : null;
}
function pc(e, t, n) {
	return t.size === 0 && n.size === 0 ? e : e.map((e) => fc(e, t, n)).filter(Boolean);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/copy.js
function mc(e) {
	return e.find((e) => "value" in e && e.primary === !0);
}
function hc(e) {
	return [...e.source ? [{
		label: "Full results",
		value: e.source
	}] : [], ...e.references];
}
var gc = {
	lines: 20,
	lineChars: 300
}, _c = /* @__PURE__ */ new Set([
	"stdout",
	"stderr",
	"output"
]);
function vc(e, t) {
	return t ? [{
		label: e,
		value: t
	}] : [];
}
function yc(e, t, n) {
	return t ? [n ? {
		title: e,
		lang: n,
		body: t
	} : {
		title: e,
		body: t
	}] : [];
}
function bc(e) {
	if (e.file) return e.line ? `${e.file}:${e.line}` : e.file;
}
function xc(e) {
	let t = e.failure_detail?.summary;
	return [e.message, t === e.message ? void 0 : t].filter(Boolean).join("\n");
}
function Sc(e) {
	let t = e.failure_detail;
	return t ? [
		t.matcher && `matcher: ${t.matcher}`,
		t.expected && `expected: ${t.expected}`,
		t.actual && `actual: ${t.actual}`,
		t.location && `at: ${t.location}`
	].filter(Boolean).join("\n") : "";
}
function Cc(e) {
	let t = e.duration ? sc(e.duration) : void 0;
	return {
		facts: [
			...vc("Result", oc(e) ?? void 0),
			...vc("Tool", e.framework),
			...vc("Location", bc(e)),
			...vc("Work dir", e.work_dir),
			...vc("Duration", t)
		],
		brief: [
			...yc("Error", xc(e)),
			...yc("Expectation", Sc(e)),
			...yc("Stack", e.failure_detail?.stack),
			...e.log ? yc("output", e.log) : [...yc("stdout", e.stdout), ...yc("stderr", e.stderr)]
		],
		items: []
	};
}
function wc(e, t) {
	let n = /* @__PURE__ */ new Set();
	return e.filter((e) => {
		let r = t(e);
		return !n.has(r) && (n.add(r), !0);
	});
}
function Tc(e) {
	let t = e.find((e) => e.source)?.source;
	return {
		...t ? { source: t } : {},
		facts: wc(e.flatMap((e) => e.facts ?? []), (e) => e.label),
		brief: wc(e.flatMap((e) => e.brief ?? []), (e) => e.title),
		items: wc(e.flatMap((e) => e.items ?? []), (e) => e.label),
		references: wc(e.flatMap((e) => e.references ?? []), (e) => `${e.label}\u0000${e.value}`)
	};
}
function Ec(e) {
	let t = Math.max(0, ...(e.match(/`+/g) ?? []).map((e) => e.length));
	return "`".repeat(Math.max(3, t + 1));
}
function Dc(e) {
	return e.length > gc.lineChars ? `${e.slice(0, gc.lineChars)}… (${e.length - gc.lineChars} more chars)` : e;
}
function Oc(e, t) {
	let n = e.body.split("\n"), r = _c.has(e.title), i = n.length <= gc.lines ? n : r ? n.slice(-gc.lines) : n.slice(0, gc.lines), a = i.map(Dc), o = n.length - i.length, s = a.some((e, t) => e !== i[t]);
	if (o === 0 && !s) return { body: e.body };
	let c = o > 0 ? `${o} ${r ? "earlier" : "more"} line${o === 1 ? "" : "s"} omitted` : "long lines shortened", l = e.source ?? t;
	return {
		body: a.join("\n"),
		note: `_… ${c}; full text in ${l ? `\`${l}\`` : "Copy full details"}_`
	};
}
function kc(e, t, n, r = {}) {
	let i = [`# ${e.name}`];
	n.length > 0 && i.push("", ...n.map((e) => `- **${e.label}:** ${e.value}`));
	for (let e of t) {
		if (!e.body) continue;
		if (i.push("", `## ${e.title}`, ""), e.markdown) {
			i.push(e.body);
			continue;
		}
		let { body: t, note: n } = r.full ? { body: e.body } : Oc(e, r.source), a = Ec(t);
		i.push(`${a}${e.lang ?? ""}`, t, a), n && i.push(n);
	}
	return i.join("\n");
}
function Ac(e, t, { full: n = !1 } = {}) {
	let r = Cc(e), i = Tc([
		{
			facts: r.facts,
			brief: r.brief.filter((e) => !_c.has(e.title))
		},
		t,
		{ brief: r.brief.filter((e) => _c.has(e.title)) }
	]);
	return kc(e, i.brief, [...i.facts, ...hc(i)], {
		full: n,
		...i.source ? { source: i.source } : {}
	});
}
function jc(e) {
	let { children: t, ...n } = e;
	return JSON.stringify(n, null, 2);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/attempts.js
function Mc(e) {
	return e.timed_out ? "timedout" : e.failed ? "failed" : e.skipped ? "skipped" : e.passed ? "passed" : e.pending ? "pending" : "running";
}
function Nc(e) {
	let t = Mc(e);
	return t === "running" || t === "pending";
}
function Pc(e, t, n) {
	let { passed: r, failed: i, skipped: a, warned: o, aborted: s, pending: c, running: l, timed_out: u, failure_detail: d, message: f, stdout: p, stderr: m, log: h, duration: g, ..._ } = e, v = Mc(t);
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
function Fc(e) {
	let t = e.attempts ?? [];
	return t.map((n, r) => ({
		id: r + 1,
		status: Mc(n),
		...n.duration !== void 0 && n.duration > 0 ? { durationMs: n.duration / 1e6 } : {},
		node: Pc(e, n, r === t.length - 1)
	}));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/adapter.js
var Ic = class {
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
		return n && n.length > 0 ? n : Fc(e);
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
		return Tc(this.adapters.flatMap((r) => r.copy && r.match(e, t) ? [r.copy(n)] : []));
	}
	ownsScroll(e, t) {
		let n = this.resolveDetail(e, t);
		return n?.ownsScroll ? n.ownsScroll({
			node: e,
			runner: t
		}) : !1;
	}
};
function Lc(e = []) {
	return new Ic(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/context.js
var Rc = (0, R.createContext)(null), zc = Rc.Provider;
function W() {
	let e = (0, R.useContext)(Rc);
	if (!e) throw Error("useTestRunner must be used within a <TestRunner> / TestRunnerProvider");
	return e;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/hooks/use-resource-clock.js
function Bc(e) {
	let [t, n] = (0, R.useState)(Date.now);
	return (0, R.useEffect)(() => {
		if (!e) return;
		let t = setInterval(() => n(Date.now()), 1e3);
		return () => clearInterval(t);
	}, [e]), t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ElapsedDuration.js
function Vc({ startedAt: e, finishedAt: t, format: n = Ze, fallback: r = null, className: i }) {
	let a = Bc(!!e && !t), o = Ye(e, t, a);
	return o === void 0 ? /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: r }) : /* @__PURE__ */ (0, z.jsx)("span", {
		className: N("tabular-nums", i),
		children: n(o)
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/marks.js
var Hc = Object.fromEntries(ec.map((e) => [e.key, e.label])), Uc = "text-red-600 dark:text-red-400", Wc = "text-amber-600 dark:text-amber-400", Gc = {
	failed: {
		icon: Ft,
		label: Hc.failed,
		className: Uc
	},
	errored: {
		icon: se,
		label: "Could not run",
		className: Uc
	},
	timedout: {
		icon: Mt,
		label: Hc.timedout,
		className: Wc
	},
	warned: {
		icon: E,
		label: Hc.warned,
		className: Wc
	},
	aborted: {
		icon: Rn,
		label: Hc.aborted,
		className: "text-muted-foreground"
	},
	passed: {
		icon: Rt,
		label: Hc.passed,
		className: "text-emerald-600 dark:text-emerald-400"
	},
	skipped: {
		icon: Ln,
		label: Hc.skipped,
		className: "text-slate-500"
	},
	pending: {
		icon: te,
		label: Hc.pending,
		className: "text-slate-400 dark:text-slate-500"
	},
	running: {
		icon: k,
		label: Hc.running,
		className: "text-blue-600 dark:text-blue-400",
		spin: !0
	}
}, Kc = {
	error: {
		...Gc.failed,
		label: "Error"
	},
	warning: {
		...Gc.warned,
		label: "Warning"
	},
	info: {
		icon: Ot,
		label: "Info",
		className: "text-sky-600 dark:text-sky-400"
	}
}, qc = "text-[#00add8]", Jc = "text-foreground", Yc = "text-muted-foreground", Xc = {
	"go test": {
		icon: ar,
		label: "go test",
		kind: "test",
		className: qc
	},
	ginkgo: {
		icon: ar,
		label: "Ginkgo",
		kind: "test",
		className: qc
	},
	vitest: {
		icon: or,
		label: "Vitest",
		kind: "test",
		className: "text-[#6e9f18]"
	},
	jest: {
		icon: sr,
		label: "Jest",
		kind: "test",
		className: "text-[#c21325] dark:text-[#e5576a]"
	},
	playwright: {
		icon: cr,
		label: "Playwright",
		kind: "test",
		className: "text-[#2ead33]"
	},
	fixture: {
		icon: mr,
		label: "Markdown fixture",
		kind: "test",
		className: Jc
	},
	task: {
		icon: Gt,
		label: "Task",
		kind: "runner",
		className: Yc
	},
	exec: {
		icon: Gt,
		label: "Command",
		kind: "fixture",
		className: Yc
	},
	test: {
		icon: $n,
		label: "Test step",
		kind: "fixture",
		className: Yc
	},
	lint: {
		icon: rr,
		label: "Lint step",
		kind: "fixture",
		className: Yc
	},
	verify: {
		icon: Bt,
		label: "AI review",
		kind: "fixture",
		className: "text-violet-600 dark:text-violet-400"
	},
	query: {
		icon: Kn,
		label: "Query",
		kind: "fixture",
		className: Yc
	},
	services: {
		icon: mt,
		label: "Services",
		kind: "fixture",
		className: Yc
	},
	todo: {
		icon: gr,
		label: "TODO step",
		kind: "fixture",
		className: Yc
	},
	todo_prompt: {
		icon: zt,
		label: "TODO prompt run",
		kind: "fixture",
		className: Yc
	},
	ai: {
		icon: Kt,
		label: "AI step",
		kind: "fixture",
		className: "text-violet-600 dark:text-violet-400"
	},
	browser: {
		icon: Ht,
		label: "Browser",
		kind: "fixture",
		className: Yc
	},
	"playwright-step": {
		icon: cr,
		label: "Playwright step",
		kind: "fixture",
		className: Yc
	},
	"agent-browser": {
		icon: ir,
		label: "Agent browser",
		kind: "fixture",
		className: Yc
	},
	criterion: {
		icon: Wt,
		label: "Acceptance criterion",
		kind: "fixture",
		className: Yc
	},
	checklist: {
		icon: Wt,
		label: "Acceptance criteria",
		kind: "fixture",
		className: Yc
	},
	"golangci-lint": {
		icon: ar,
		label: "golangci-lint",
		kind: "lint",
		className: qc
	},
	eslint: {
		icon: lr,
		label: "ESLint",
		kind: "lint",
		className: "text-[#4b32c3] dark:text-[#8080f2]"
	},
	oxlint: {
		icon: ur,
		label: "oxlint",
		kind: "lint",
		className: "text-[#0891b2] dark:text-[#00f7f1]"
	},
	tsc: {
		icon: dr,
		label: "TypeScript compiler",
		kind: "lint",
		className: "text-[#3178c6]"
	},
	markdownlint: {
		icon: mr,
		label: "markdownlint",
		kind: "lint",
		className: Jc
	},
	vale: {
		icon: mr,
		label: "Vale (prose)",
		kind: "lint",
		className: Jc
	},
	pyright: {
		icon: fr,
		label: "Pyright",
		kind: "lint",
		className: "text-[#3776ab] dark:text-[#ffd43b]"
	},
	ruff: {
		icon: pr,
		label: "Ruff",
		kind: "lint",
		className: "text-[#261230] dark:text-[#d7ff64]"
	},
	betterleaks: {
		icon: Pn,
		label: "betterleaks (secrets)",
		kind: "lint",
		className: Yc
	},
	jscpd: {
		icon: nt,
		label: "jscpd (duplicate code)",
		kind: "lint",
		className: Yc
	},
	reactdoctor: {
		icon: hr,
		label: "React Doctor",
		kind: "lint",
		className: "text-[#0e7490] dark:text-[#61dafb]"
	}
};
function Zc(e) {
	return e && Xc[e] || null;
}
function Qc(e) {
	if (typeof e != "object" || !e || Array.isArray(e)) return !1;
	let t = e.step;
	return typeof t == "object" && !!t && !Array.isArray(t);
}
function $c(e) {
	return e.framework === "playwright" && Qc(e.detail) ? "playwright-step" : e.framework;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/MarkIcons.js
function el({ mark: e, className: t }) {
	return /* @__PURE__ */ (0, z.jsx)(D, {
		icon: e.icon,
		title: e.label,
		className: N("shrink-0", e.className, "spin" in e && e.spin && "motion-safe:animate-spin", t)
	});
}
function tl({ outcome: e, className: t }) {
	return /* @__PURE__ */ (0, z.jsx)(el, {
		mark: Gc[e],
		className: t
	});
}
function nl({ severity: e, className: t }) {
	return /* @__PURE__ */ (0, z.jsx)(el, {
		mark: Kc[e],
		className: t
	});
}
function rl({ tool: e, className: t }) {
	let n = Zc(e);
	return n ? /* @__PURE__ */ (0, z.jsx)(el, {
		mark: n,
		className: t
	}) : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestTreeNode.js
var il = {
	failed: "text-red-600 dark:text-red-400",
	timedout: "text-amber-600 dark:text-amber-400",
	warned: "text-amber-600 dark:text-amber-400",
	aborted: "text-muted-foreground",
	running: "text-blue-600 dark:text-blue-400",
	skipped: "text-muted-foreground",
	pending: "text-muted-foreground",
	passed: "text-foreground"
}, al = /* @__PURE__ */ new Set([
	"failed",
	"timedout",
	"warned",
	"aborted",
	"skipped"
]);
function ol({ node: e }) {
	let t = Qs(e);
	return t.total === 0 || t.passed === t.total ? null : /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "flex shrink-0 items-center gap-1",
		children: [
			t.passed > 0 && /* @__PURE__ */ (0, z.jsx)(F, {
				tone: "success",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.passed
			}),
			t.failed > 0 && /* @__PURE__ */ (0, z.jsx)(F, {
				tone: "danger",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.failed
			}),
			t.warned > 0 && /* @__PURE__ */ (0, z.jsx)(F, {
				tone: "warning",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.warned
			}),
			t.timedout > 0 && /* @__PURE__ */ (0, z.jsx)(F, {
				tone: "danger",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.timedout
			}),
			t.aborted > 0 && /* @__PURE__ */ (0, z.jsx)(F, {
				tone: "neutral",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.aborted
			}),
			t.skipped > 0 && /* @__PURE__ */ (0, z.jsx)(F, {
				tone: "neutral",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.skipped
			}),
			t.running > 0 && /* @__PURE__ */ (0, z.jsx)(F, {
				tone: "info",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.running
			}),
			t.pending > 0 && /* @__PURE__ */ (0, z.jsx)(F, {
				tone: "neutral",
				variant: "outline",
				className: "rounded-sm",
				size: "xxs",
				count: t.pending
			})
		]
	});
}
function sl({ node: e, selected: t }) {
	let n = W(), r = (e.children?.length ?? 0) > 0, i = ac(e), a = n.adapters.resolveRowLeading(e, n), o = cl(e, i);
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		/* @__PURE__ */ (0, z.jsx)(ll, { node: e }),
		a?.renderRowLeading?.({
			node: e,
			runner: n
		}),
		/* @__PURE__ */ (0, z.jsx)("span", {
			className: N("min-w-0 truncate", t ? "font-semibold" : "font-medium", i && il[i] || "text-foreground"),
			title: o || void 0,
			children: n.adapters.resolveRowLabel(e, n) ?? cc(e.name, e.framework)
		}),
		o ? /* @__PURE__ */ (0, z.jsx)("span", {
			className: "min-w-0 flex-1 shrink-[100] truncate text-xs text-muted-foreground",
			title: o,
			"data-row-message": "",
			children: o
		}) : /* @__PURE__ */ (0, z.jsx)("span", { className: "flex-1" }),
		/* @__PURE__ */ (0, z.jsx)(ul, { node: e }),
		/* @__PURE__ */ (0, z.jsx)(dl, {
			node: e,
			hasChildren: r
		}),
		r && /* @__PURE__ */ (0, z.jsx)(ol, { node: e }),
		/* @__PURE__ */ (0, z.jsx)(fl, { node: e })
	] });
}
function cl(e, t) {
	let n = e.framework === "task" && (t === "running" || t === "pending");
	return t && (al.has(t) || n) ? (e.message ?? "").trim() : "";
}
function ll({ node: e }) {
	let t = W(), n = oc(e), r = t.adapters.resolveFrameworkIcon(e, t)?.renderFrameworkIcon?.({
		node: e,
		runner: t
	});
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [n ? /* @__PURE__ */ (0, z.jsx)(tl, { outcome: n }) : /* @__PURE__ */ (0, z.jsx)(D, {
		icon: Bn,
		className: "shrink-0 text-muted-foreground"
	}), r == null ? /* @__PURE__ */ (0, z.jsx)(rl, {
		tool: $c(e),
		className: "text-sm"
	}) : /* @__PURE__ */ (0, z.jsx)("span", {
		className: "flex shrink-0 items-center text-sm",
		children: r
	})] });
}
function ul({ node: e }) {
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
function dl({ node: e, hasChildren: t }) {
	let n = e.duration || (t ? ic(e) : 0);
	return e.running && e.started && !e.duration ? /* @__PURE__ */ (0, z.jsx)(Vc, {
		startedAt: e.started,
		finishedAt: void 0,
		format: (e) => sc(e * 1e6),
		className: "shrink-0 text-xs text-muted-foreground"
	}) : n > 0 ? /* @__PURE__ */ (0, z.jsx)("span", {
		className: "shrink-0 text-xs text-muted-foreground",
		children: sc(n)
	}) : null;
}
function fl({ node: e }) {
	let t = W(), n = !!t.onRerun && e.framework !== "task" && !e.running, r = !!t.onStop && !!e.can_stop && !!e.task_id;
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [r && /* @__PURE__ */ (0, z.jsx)(Te, {
		icon: kt,
		label: "Stop",
		disabled: t.busy.stop,
		onClick: (n) => {
			n.stopPropagation(), t.onStop(e);
		}
	}), n && /* @__PURE__ */ (0, z.jsx)(Te, {
		icon: Qn,
		label: "Rerun",
		disabled: t.busy.rerun,
		onClick: (n) => {
			n.stopPropagation(), t.onRerun(e);
		}
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestTree.js
var pl = (() => {
	let e = /* @__PURE__ */ new WeakMap(), t = 0;
	return (n) => {
		if (n.route_path) return n.route_path;
		let r = e.get(n);
		return r || (r = `tn-${t++}-${n.name}`, e.set(n, r)), r;
	};
})();
function ml({ className: e, actions: t }) {
	let n = W();
	return /* @__PURE__ */ (0, z.jsx)(He, {
		className: N("min-h-0", e),
		roots: n.tests,
		getKey: pl,
		getChildren: (e) => n.adapters.resolveTreeChildren(e, n),
		selected: n.selected,
		onSelect: (e) => n.onSelect(e === n.selected ? null : e),
		expandAll: n.expandAll,
		onExpandAllChange: n.onExpandAllChange,
		defaultOpen: (e, t) => t < 1 || nc(e),
		...n.collapseOnPass ? { collapseWhen: (e) => n.collapseOnPass(e) && ac(e) === "passed" } : {},
		showSearch: !0,
		searchLabel: "Filter tests",
		getSearchText: (e) => `${e.name} ${e.framework ?? ""}`,
		renderRow: ({ node: e, selected: t }) => /* @__PURE__ */ (0, z.jsx)(sl, {
			node: e,
			selected: t
		}),
		rowClass: (e, t) => N("hover:bg-accent", ac(e) === "running" && "border-l-2 border-primary bg-primary/10 font-semibold hover:bg-primary/15", t && "border-l-2 border-primary bg-primary/20"),
		actions: t
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/paths.js
function hl(e) {
	return e.replace(/\\/g, "/").replace(/\/+/g, "/").replace(/\/$/, "");
}
function gl(e, t) {
	if (!e) return;
	let n = hl(e);
	if (!t) return n;
	let r = hl(t).replace(/\/?$/, "/");
	return n.startsWith(r) ? n.slice(r.length) : n;
}
function _l(e) {
	let t = hl(e).split("/").filter(Boolean);
	return t.length >= 3 && t[0] === ".shell" && t[1] === "checkout" ? [`${t[0]}/${t[1]}/${t[2]}`, ...t.slice(3)] : t;
}
function vl(e) {
	let t = hl(e).split("/").filter(Boolean);
	return t.length >= 2 ? `${t[t.length - 2]}/${t[t.length - 1]}` : t.length === 1 ? t[0] : hl(e);
}
function yl(e, t, n) {
	return !e || !n || !t ? e : `${vl(t)}/${e}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/detailTabContext.js
var bl = (0, R.createContext)(null), xl = bl.Provider;
function Sl() {
	return (0, R.useContext)(bl);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/jvm-stacktrace.js
var Cl = /^"(?<name>[^"]*)"(?<rest>.*)$/, wl = /^\s*java\.lang\.Thread\.State:\s+(?<state>[A-Z_]+)(?:\s+\((?<sub>[^)]+)\))?/, Tl = /^\s*at\s+(?<fn>[^\s(]+)\((?<src>[^)]+)\)\s*$/, El = /^(?<file>[^:]+):(?<line>\d+)$/, Dl = /^\s*-\s+(?<kind>locked|waiting on|waiting to lock|parking to wait for)\b(?<rest>.*)$/;
function Ol(e) {
	let t = e.trim();
	if (!t) return [];
	let n = kl(t), r = [];
	for (let e of n) {
		let t = Al(e);
		t && r.push(t);
	}
	return r;
}
function kl(e) {
	let t = [], n = [], r = e.split("\n");
	for (let e of r) {
		let r = e.replace(/\r$/, "");
		r.startsWith("\"") && n.length > 0 ? (t.push(n.join("\n")), n = [r]) : n.push(r);
	}
	return n.length > 0 && t.push(n.join("\n")), t;
}
function Al(e) {
	let t = e.split("\n"), n = t[0]?.trim() ?? "", r = Cl.exec(n);
	if (!r?.groups) return null;
	let i = r.groups.name;
	if (!i) return null;
	let a = r.groups.rest ?? "", o = /#(\d+)\b/.exec(a), s = /\bprio=(\d+)/.exec(a), c = /\bnid=(0x[0-9a-f]+)/i.exec(a), l = /\bdaemon\b/.test(a), u = jl(a) ?? "", d = Rl(u), f = [];
	for (let e = 1; e < t.length; e++) {
		let n = t[e];
		if (n == null || !n.trim()) continue;
		let r = wl.exec(n);
		if (r?.groups) {
			let e = r.groups.state;
			if (!e) continue;
			let t = r.groups.sub;
			u = t ? `${e} (${t})` : e, d = Rl(e);
			continue;
		}
		let i = Tl.exec(n);
		if (i?.groups) {
			let e = i.groups.fn, t = i.groups.src;
			if (!e || !t) continue;
			let n = {
				functionName: e,
				displayName: Vl(e),
				kind: "frame",
				runtime: zl(e),
				nativeMethod: t === "Native Method",
				...Bl(e)
			}, r = El.exec(t);
			r?.groups?.file && r.groups.line ? (n.file = r.groups.file, n.line = Number(r.groups.line), n.location = `${n.file}:${n.line}`) : n.location = t === "Native Method" ? "Native Method" : t, f.push(n);
			continue;
		}
		let a = Dl.exec(n);
		if (a?.groups?.kind) {
			let e = a.groups.kind, t = Il(e);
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
		id: o ? Number(o[1]) : Fl(i, a),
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
function jl(e) {
	let t = e.toLowerCase(), n = t.indexOf("nid=0x");
	if (n === -1) return;
	let r = n + 6, i = r;
	for (; Ml(e[r]);) r++;
	if (r === i || !Pl(e[r])) return;
	for (; Pl(e[r]);) r++;
	let a = e.length;
	for (; a > r && Pl(e[a - 1]);) a--;
	if (e[a - 1] === "]") {
		let n = t.lastIndexOf("[0x", a - 1);
		if (n > r && Nl(e, n + 3, a - 1) && Pl(e[n - 1])) for (a = n; a > r && Pl(e[a - 1]);) a--;
	}
	return e.slice(r, a) || void 0;
}
function Ml(e) {
	if (e === void 0) return !1;
	let t = e.toLowerCase().charCodeAt(0);
	return t >= 48 && t <= 57 || t >= 97 && t <= 102;
}
function Nl(e, t, n) {
	if (t >= n) return !1;
	for (let r = t; r < n; r++) if (!Ml(e[r])) return !1;
	return !0;
}
function Pl(e) {
	return e !== void 0 && e.trim() === "";
}
function Fl(e, t) {
	let n = /\btid=(0x[0-9a-f]+)/i.exec(t);
	if (n?.[1]) {
		let e = n[1].slice(2), t = Number.parseInt(e.slice(-8), 16);
		if (Number.isFinite(t)) return t;
	}
	let r = 0;
	for (let t = 0; t < e.length; t++) r = r * 31 + e.charCodeAt(t) | 0;
	return Math.abs(r);
}
function Il(e) {
	switch (e) {
		case "locked": return "locked";
		case "waiting on": return "waiting_on";
		case "waiting to lock": return "waiting_to_lock";
		case "parking to wait for": return "parking";
		default: return "frame";
	}
}
function Ll(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) t.set(n.state, (t.get(n.state) ?? 0) + 1);
	return t;
}
function Rl(e) {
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
function zl(e) {
	return wi(e);
}
function Bl(e) {
	let t = e.lastIndexOf(".");
	return t <= 0 ? {} : {
		class: e.slice(0, t),
		method: e.slice(t + 1)
	};
}
function Vl(e) {
	let t = e.lastIndexOf(".");
	return t <= 0 ? e : Ti(e.slice(0, t), e.slice(t + 1));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/stacktrace.js
function Hl(e) {
	let t = e.trim();
	return t ? /^"[^"]*"[^\n]*\b(prio=|tid=|nid=)/m.test(t) ? "jvm" : /^goroutine\s+\d+\s+\[[^\]]+\]:/m.test(t) ? "go" : "unknown" : "unknown";
}
function Ul(e) {
	let t = Hl(e);
	return t === "jvm" ? {
		format: "jvm",
		threads: Ol(e)
	} : t === "go" ? {
		format: "go",
		goroutines: Yl(e)
	} : {
		format: "unknown",
		goroutines: [],
		threads: []
	};
}
function Wl(e) {
	return e.format === "jvm" ? Ll(e.threads) : e.format === "go" ? Ql(e.goroutines) : /* @__PURE__ */ new Map();
}
var Gl = /^goroutine\s+(\d+)\s+\[(.+?)\]:$/, Kl = /^\/usr\/local\/go[\d.]+\/src\//, ql = /^.*?\/go\/src\//, Jl = /^.*?\/go\/pkg\/mod\//;
function Yl(e) {
	let t = e.trim();
	if (!t) return [];
	let n = iu(t), r = [];
	for (let e of n) {
		let t = e.split("\n").map((e) => e.replace(/\r$/, "")), n = t[0]?.trim(), i = Gl.exec(n || "");
		if (!i) continue;
		let a = Number(i[1] ?? 0), o = i[2] ?? "", s = $l(o), c = [];
		for (let e = 1; e < t.length; e++) {
			let n = t[e];
			if (n == null) continue;
			let r = n.trim();
			if (!r) continue;
			let i = tu(r), a = c[c.length - 1];
			if (i && a && !a.file) {
				a.file = i.file, a.line = i.line;
				continue;
			}
			let o = r.startsWith("created by ") ? "created_by" : "frame", s = o === "created_by" ? r.slice(11) : r;
			c.push({
				functionName: s,
				displayName: au(s),
				kind: o,
				runtime: eu(s)
			});
		}
		for (let e of c) e.file && (e.file = su(e.file), e.location = `${e.file}${e.line ? `:${e.line}` : ""}`);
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
function Xl(e, t) {
	let n = e.file ? su(e.file) : void 0;
	return {
		functionName: e.func,
		displayName: ou(e.func),
		kind: t,
		runtime: eu(e.func),
		...n ? {
			file: n,
			line: e.line,
			location: `${n}${e.line ? `:${e.line}` : ""}`
		} : {}
	};
}
function Zl(e) {
	return e.map((e) => {
		if (e.format !== "go" || e.error || e.goroutineId === void 0) throw Error(`stack record ${e.checkpointId}/${e.key} is not a Go goroutine record (format "${e.format}"${e.error ? `, error "${e.error}"` : ""})`);
		let t = [...(e.frames ?? []).map((e) => Xl(e, "frame")), ...e.createdBy ? [Xl(e.createdBy, "created_by")] : []], n = e.state ?? "", r = [
			n,
			...e.waitMinutes ? [`${e.waitMinutes} minutes`] : [],
			...e.lockedToThread ? ["locked to thread"] : []
		].join(", "), i = t.find((e) => e.kind === "frame")?.functionName;
		return {
			id: e.goroutineId,
			state: $l(n),
			rawState: r,
			frames: t,
			raw: e.raw,
			userFrameCount: t.filter((e) => !e.runtime && e.kind === "frame").length,
			searchText: `goroutine ${e.goroutineId} [${r}]\n${t.map((e) => `${e.functionName} ${e.file || ""}`).join("\n")}`.toLowerCase(),
			...i === void 0 ? {} : { topFunction: i }
		};
	});
}
function Ql(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) t.set(n.state, (t.get(n.state) || 0) + 1);
	return t;
}
function $l(e) {
	return (e.split(",")[0] ?? "").trim().toLowerCase();
}
function eu(e) {
	return e.startsWith("runtime.") || e.startsWith("runtime/") || e.startsWith("internal/") || e.startsWith("runtime/internal/") || e.startsWith("syscall.") || e.startsWith("reflect.");
}
function tu(e) {
	let t = e.lastIndexOf(":");
	if (t <= 0) return;
	let n = t + 1, r = n;
	for (; n < e.length && nu(e[n] ?? "");) n++;
	if (n === r) return;
	let i = n;
	if (n < e.length) {
		let t = n;
		for (; n < e.length && (e[n] ?? "").trim() === "";) n++;
		if (n === t || e.slice(n, n + 3).toLowerCase() !== "+0x") return;
		n += 3;
		let r = n;
		for (; n < e.length && ru(e[n] ?? "");) n++;
		if (n === r || n !== e.length) return;
	}
	return {
		file: e.slice(0, t),
		line: Number(e.slice(r, i))
	};
}
function nu(e) {
	return e >= "0" && e <= "9";
}
function ru(e) {
	let t = e.toLowerCase();
	return nu(e) || t >= "a" && t <= "f";
}
function iu(e) {
	let t = [], n = [];
	for (let r of e.split("\n")) r.trim() ? n.push(r) : n.length > 0 && (t.push(n.join("\n")), n = []);
	return n.length > 0 && t.push(n.join("\n")), t;
}
function au(e) {
	let t = e.trim(), n = t.indexOf("(");
	return n !== -1 && (t = t.slice(0, n)), ou(t);
}
function ou(e) {
	return e.replace(/^((?:[^./\s]+\/)+)([^./\s]+)\./, "$2.");
}
function su(e) {
	return e.replace(Kl, "").replace(ql, "").replace(Jl, "");
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/state-styles.js
function cu(e) {
	return e.includes("running") ? "bg-green-50 text-green-700 dark:bg-green-500/20 dark:text-green-300" : e.includes("chan") || e.includes("wait") ? "bg-blue-50 text-blue-700 dark:bg-blue-500/20 dark:text-blue-300" : e.includes("sleep") ? "bg-amber-50 text-amber-700 dark:bg-amber-500/20 dark:text-amber-300" : e.includes("select") ? "bg-violet-50 text-violet-700 dark:bg-violet-500/20 dark:text-violet-300" : "bg-muted text-muted-foreground";
}
function lu(e) {
	return e.includes("running") ? "bg-green-500" : e.includes("chan") || e.includes("wait") ? "bg-blue-500" : e.includes("sleep") ? "bg-amber-500" : e.includes("select") ? "bg-violet-500" : "bg-muted-foreground/40";
}
function uu(e) {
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
function du(e) {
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
function fu({ goroutine: e, search: t, hideRuntimeOnly: n }) {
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
						className: `inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] ${cu(e.state)}`,
						children: [/* @__PURE__ */ (0, z.jsx)("span", { className: `h-2 w-2 rounded-full ${lu(e.state)}` }), e.rawState]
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
			children: r.map((t, n) => /* @__PURE__ */ (0, z.jsx)(pu, { frame: t }, `${e.id}-${n}`))
		})]
	});
}
function pu({ frame: e }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: e.runtime ? "text-muted-foreground" : "text-foreground",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-start gap-1.5",
			children: [/* @__PURE__ */ (0, z.jsx)(D, {
				icon: e.kind === "created_by" ? wn : e.runtime ? o : n,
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
function mu({ frames: e, hideRuntimeOnly: t = !1, className: n, resolveSource: r, frameActions: i }) {
	let a = t ? e.filter((e) => e.kind !== "frame" || !e.runtime) : e;
	return a.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)("div", {
		className: n,
		children: a.map((e, t) => {
			let n = r?.(e), { line: a, ...o } = n ?? {}, s = n ? {
				...e,
				...o
			} : e;
			return /* @__PURE__ */ (0, z.jsx)(Pi, {
				frame: s,
				index: t,
				...i ? { frameActions: i } : {}
			}, `${e.functionName}-${t}`);
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/ThreadCard.js
function hu({ thread: e, search: t, hideRuntimeOnly: n, resolveSource: r, frameActions: i }) {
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
						className: `inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] ${uu(e.state)}`,
						children: [/* @__PURE__ */ (0, z.jsx)("span", { className: `h-2 w-2 rounded-full ${du(e.state)}` }), e.rawState || e.state]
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
		}), /* @__PURE__ */ (0, z.jsx)(mu, {
			frames: a,
			className: "space-y-0.5 py-1 pl-3",
			...r ? { resolveSource: r } : {},
			...i ? { frameActions: i } : {}
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/ThreadStateFilterChips.js
function gu({ counts: e, selected: t, onToggle: n, dot: r, className: i }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: N("flex flex-wrap items-center gap-1", i),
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
var _u = "10rem", vu = {
	format: "unknown",
	goroutines: [],
	threads: []
};
function yu(e) {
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
			goroutines: Zl(r)
		} : vu,
		text: i.map((e) => e.raw).join("\n"),
		...t.length > 0 ? { error: t.map((e) => e.error).join("\n") } : {},
		...a ? {
			collectedAt: a.takenAt,
			reason: a.reason
		} : {}
	};
}
function bu(e, t) {
	if (t) return yu(t);
	if (e === void 0) throw Error("StackDumpView needs either text or records");
	return {
		parsed: Ul(e),
		text: e
	};
}
function xu(e) {
	return e.format === "jvm" ? e.threads : e.format === "go" ? e.goroutines : [];
}
function Su(e) {
	return e.format === "jvm" ? "threads" : e.format === "go" ? "goroutines" : "frames";
}
function Cu(e, t) {
	return e.format === "jvm" ? du(t) : lu(t);
}
function wu({ status: e }) {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: `rounded-full px-2 py-0.5 ${e === "ready" ? "bg-green-100 text-green-700 dark:bg-green-500/20 dark:text-green-300" : e === "unsupported" ? "bg-yellow-100 text-yellow-700 dark:bg-yellow-500/20 dark:text-yellow-300" : "bg-red-100 text-red-700 dark:bg-red-500/20 dark:text-red-300"}`,
		children: e
	});
}
function Tu({ text: e, records: t, error: n, status: r, collectedAt: i, reason: a, singleItem: o = !1, frameActions: s, resolveSource: c, headerActions: l }) {
	let [u, d] = (0, R.useState)(""), [f, p] = (0, R.useState)(/* @__PURE__ */ new Set()), [m, h] = (0, R.useState)(!0), g = (0, R.useMemo)(() => bu(e, t), [e, t]), { parsed: _, text: v } = g, y = n ?? g.error, b = i ?? g.collectedAt, x = a ?? g.reason, S = t ? `${t[0]?.checkpointId}|${t.length}` : e, C = (0, R.useMemo)(() => Wl(_), [_]), w = (0, R.useMemo)(() => xu(_), [_]), T = (0, R.useMemo)(() => {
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
	let E = w.length, O = Su(_);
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
							r ? /* @__PURE__ */ (0, z.jsx)(wu, { status: r }) : null,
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
								icon: Ke,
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
				}), /* @__PURE__ */ (0, z.jsx)(gu, {
					counts: C,
					selected: f,
					dot: (e) => Cu(_, e),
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
				style: { minHeight: _u },
				children: v
			}) : null : /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "min-h-0 flex-1 space-y-1 overflow-auto py-1",
				style: { minHeight: _u },
				children: [
					T.length === 0 && /* @__PURE__ */ (0, z.jsxs)("div", {
						className: "py-density-3 text-center text-xs text-muted-foreground",
						children: [
							"No ",
							O,
							" match the current filters."
						]
					}),
					_.format === "jvm" && _.threads.filter((e) => T.includes(e)).map((e) => /* @__PURE__ */ (0, z.jsx)(hu, {
						thread: e,
						search: u,
						hideRuntimeOnly: m,
						...c ? { resolveSource: c } : {},
						...s ? { frameActions: s } : {}
					}, e.id)),
					_.format === "go" && _.goroutines.filter((e) => T.includes(e)).map((e) => /* @__PURE__ */ (0, z.jsx)(fu, {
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
function Eu(e) {
	return typeof e == "string" ? e : JSON.stringify(e);
}
function Du(e) {
	return Array.isArray(e) ? e.some((e) => typeof e == "object" && !!e) : typeof e == "object" && !!e;
}
function Ou({ value: e, tree: t = !1, className: n }) {
	return t && Du(e) ? /* @__PURE__ */ (0, z.jsx)(Me, { data: e }) : /* @__PURE__ */ (0, z.jsx)("code", {
		className: N("whitespace-pre-wrap break-words font-mono", n),
		children: Eu(e)
	});
}
function ku({ label: e, children: t }) {
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)("dt", {
		className: "text-muted-foreground",
		children: e
	}), /* @__PURE__ */ (0, z.jsx)("dd", {
		className: "min-w-0",
		children: t
	})] });
}
function Au({ check: e, checkLabel: t = "matcher", expected: n, actual: r, vars: i, location: a, className: o }) {
	let s = Object.entries(i ?? {});
	return /* @__PURE__ */ (0, z.jsxs)("dl", {
		className: N("grid grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-3 gap-y-0.5 rounded border border-border bg-muted/30 px-2 py-1.5 text-[11px]", o),
		"data-expectation": "",
		children: [
			e && /* @__PURE__ */ (0, z.jsx)(ku, {
				label: t,
				children: /* @__PURE__ */ (0, z.jsx)(Ou, {
					value: e,
					className: e.includes("\n") ? "block overflow-x-auto whitespace-pre break-normal" : ""
				})
			}),
			s.map(([e, t]) => /* @__PURE__ */ (0, z.jsx)(ku, {
				label: e,
				children: /* @__PURE__ */ (0, z.jsx)(Ou, {
					value: t,
					tree: !0
				})
			}, e)),
			n !== void 0 && /* @__PURE__ */ (0, z.jsx)(ku, {
				label: "expected",
				children: /* @__PURE__ */ (0, z.jsx)(Ou, {
					value: n,
					className: "text-emerald-700 dark:text-emerald-400"
				})
			}),
			r !== void 0 && /* @__PURE__ */ (0, z.jsx)(ku, {
				label: "actual",
				children: /* @__PURE__ */ (0, z.jsx)(Ou, {
					value: r,
					className: "text-red-700 dark:text-red-400"
				})
			}),
			a && /* @__PURE__ */ (0, z.jsx)(ku, {
				label: "at",
				children: /* @__PURE__ */ (0, z.jsx)(Ou, {
					value: a,
					className: "text-muted-foreground"
				})
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestFailureDetail.js
function ju({ stack: e }) {
	let t = (0, R.useMemo)(() => Ul(e), [e]);
	return t.format === "go" ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex max-h-[32rem] min-h-0 flex-col",
		"data-failure-stack": "go",
		children: /* @__PURE__ */ (0, z.jsx)(Tu, {
			text: e,
			singleItem: t.goroutines.length === 1
		})
	}) : /* @__PURE__ */ (0, z.jsx)(Jr, {
		logs: e,
		collapsedLines: 6
	});
}
function Mu({ failure: e }) {
	let t = !!(e.matcher || e.expected || e.actual || e.location);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-2",
		children: [
			e.summary && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "text-sm font-medium text-red-700 dark:text-red-300",
				children: e.summary
			}),
			t && /* @__PURE__ */ (0, z.jsx)(Au, {
				check: e.matcher,
				expected: e.expected || void 0,
				actual: e.actual || void 0,
				location: e.location
			}),
			e.stack && /* @__PURE__ */ (0, z.jsx)(ju, { stack: e.stack })
		]
	});
}
var Nu = 10;
function Pu({ node: e, view: t = "preview" }) {
	let n = Sl(), r = (e.log ? [e.log] : [e.stdout, e.stderr]).flatMap((e) => e ? [e.replace(/\r?\n$/, "")] : []).join("\n");
	if (!r) return null;
	let i = t === "preview";
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-1",
		children: [
			i && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "text-[10px] uppercase tracking-wide text-muted-foreground",
				children: "Output"
			}),
			/* @__PURE__ */ (0, z.jsx)(Jr, {
				logs: r,
				variant: "terminal",
				maxHeight: "none",
				collapsedLines: Infinity,
				...i ? { tailLines: Nu } : {}
			}),
			i && r.split("\n").length > Nu && n && /* @__PURE__ */ (0, z.jsx)(P, {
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
function Fu(e) {
	return e >= 90 ? "danger" : e >= 60 ? "warning" : e > 0 ? "success" : "neutral";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/process-metrics.js
var Iu = class extends Error {
	pid;
	constructor(e) {
		super(`process ${e} not found`), this.name = "ProcessNotFoundError", this.pid = e;
	}
}, Lu = 2e3;
function Ru(e, t, n) {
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
				if (e instanceof Iu) {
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
			n = setTimeout(a, Lu);
		};
		return a(), () => {
			t = !0, clearTimeout(n), o(!1);
		};
	}, [c, e]), {
		state: r,
		polling: a
	};
}
function zu({ attempt: e, fetchProcessMetrics: t }) {
	let n = Nc(e), [r, i] = (0, R.useState)(Date.now);
	(0, R.useEffect)(() => {
		if (!n || !e.started) return;
		let t = setInterval(() => i(Date.now()), 1e3);
		return () => clearInterval(t);
	}, [n, e.started]);
	let a = n && e.started ? Math.max(0, r - Date.parse(e.started)) * 1e6 : e.duration, { state: o, polling: s } = Ru(e.pid, n, t), c = {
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
							tone: Fu(l.cpu_percent)
						}
					}),
					/* @__PURE__ */ (0, z.jsx)(U, {
						label: "RSS",
						value: l.rss !== void 0 && l.rss > 0 ? I(l.rss) : "—"
					}),
					l.open_files !== void 0 && /* @__PURE__ */ (0, z.jsx)(U, {
						label: "FDs",
						value: String(l.open_files)
					}),
					a !== void 0 && a > 0 && /* @__PURE__ */ (0, z.jsx)(U, {
						label: "Duration",
						value: sc(a)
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
			children: /* @__PURE__ */ (0, z.jsx)(Tu, { text: e.stack_trace })
		})] })]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestViewToggle.js
var Bu = [{
	id: "tree",
	label: "Tree",
	icon: ne,
	title: "Group tests in a tree beside their detail"
}, {
	id: "list",
	label: "List",
	icon: Xe,
	title: "One row per test, its detail opening beneath it"
}];
function Vu() {
	let e = W();
	return e.onViewChange ? /* @__PURE__ */ (0, z.jsx)(st, {
		size: "sm",
		"aria-label": "View",
		value: e.view ?? "tree",
		options: Bu,
		onChange: e.onViewChange
	}) : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestDetailPanel.js
function Hu({ node: e }) {
	let t = W(), n = e.attempts?.at(-1), r = (e.children?.length ?? 0) > 0 ? Qs(e) : null;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-4 p-density-4",
		children: [
			e.message && !e.failure_detail && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "whitespace-pre-wrap break-words text-sm",
				children: e.message
			}),
			e.failure_detail && /* @__PURE__ */ (0, z.jsx)(Mu, { failure: e.failure_detail }),
			/* @__PURE__ */ (0, z.jsx)(Pu, { node: e }),
			n && /* @__PURE__ */ (0, z.jsx)(zu, {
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
				}), /* @__PURE__ */ (0, z.jsx)(Me, { data: e.detail })]
			})
		]
	});
}
function Uu(e) {
	return typeof e.value == "string" ? e.value : { plain: e.value() };
}
function Wu(e, t) {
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
		onSelect: () => t(Uu(e))
	};
}
var Gu = {
	idle: "Copy details",
	pending: "Copying…",
	copied: "Copied",
	error: "Copy failed"
}, Ku = {
	idle: nt,
	pending: tr,
	copied: ct,
	error: ie
};
function qu({ node: e }) {
	let t = W(), { state: n, copy: i } = r(), a = (0, R.useMemo)(() => t.adapters.resolveCopy(e, t), [e, t]), o = mc(a.items), s = () => i(Ac(e, a)), c = [
		...o ? [{
			label: "Copy details",
			icon: nt,
			onSelect: s
		}] : [],
		{
			label: "Copy full details",
			icon: nt,
			onSelect: () => i(Ac(e, a, { full: !0 }))
		},
		{
			label: "Copy as JSON",
			icon: Vn,
			onSelect: () => i(jc(e))
		},
		...a.items.filter((e) => e !== o).map((e) => Wu(e, i))
	];
	return /* @__PURE__ */ (0, z.jsx)(Dt, {
		label: n === "idle" && o ? o.label : Gu[n],
		icon: n === "idle" && o?.icon ? o.icon : Ku[n],
		variant: "outline",
		size: "sm",
		align: "right",
		title: "More copy options",
		onClick: o ? () => i(Uu(o)) : s,
		items: c
	});
}
function Ju({ node: e, actionNode: t, actions: n, attemptChooser: r }) {
	let i = W(), a = !!i.onRerun && t.framework !== "task", o = !!i.onStop && !!t.can_stop && !!t.task_id;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "ml-auto flex shrink-0 items-center gap-1",
		"data-detail-actions": "",
		children: [
			r,
			n,
			i.view !== "list" && /* @__PURE__ */ (0, z.jsx)(Vu, {}),
			/* @__PURE__ */ (0, z.jsx)(qu, { node: e }),
			a && /* @__PURE__ */ (0, z.jsxs)(P, {
				size: "sm",
				disabled: i.busy.rerun,
				onClick: () => i.onRerun(t),
				title: "Rerun this test or subtree",
				children: [/* @__PURE__ */ (0, z.jsx)(D, {
					icon: Qn,
					className: "mr-1 text-sm"
				}), i.busy.rerun ? "Running..." : "Rerun"]
			}),
			o && /* @__PURE__ */ (0, z.jsxs)(P, {
				size: "sm",
				variant: "destructive",
				disabled: i.busy.stop,
				onClick: () => i.onStop(t),
				title: "Stop this running task",
				children: [/* @__PURE__ */ (0, z.jsx)(D, {
					icon: kt,
					className: "mr-1 text-sm"
				}), i.busy.stop ? "Stopping..." : "Stop"]
			})
		]
	});
}
function Yu(e) {
	let { node: t } = e, n = W(), r = oc(t), i = t.file ? `${t.file}${t.line ? `:${t.line}` : ""}` : void 0, a = n.adapters.resolveFrameworkBadge(t, n);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-w-0 items-center gap-2 border-b border-border px-density-4 py-density-2",
		"data-detail-header": "",
		children: [
			r ? /* @__PURE__ */ (0, z.jsx)(tl, {
				outcome: r,
				className: "text-lg"
			}) : /* @__PURE__ */ (0, z.jsx)(D, {
				icon: Bn,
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
					/* @__PURE__ */ (0, z.jsx)(rl, {
						tool: $c(t),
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
					icon: er,
					className: "text-xs"
				}), sc(t.duration)]
			}) : null,
			i && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "min-w-0 shrink-[100] truncate font-mono text-xs text-muted-foreground",
				title: i,
				children: i
			}),
			t.file && n.onOpenFile && /* @__PURE__ */ (0, z.jsx)(Ws, {
				className: "shrink-0",
				onOpenFile: n.onOpenFile,
				target: {
					file: gl(t.file, t.work_dir),
					...t.work_dir ? { workDir: t.work_dir } : {},
					...t.line ? { line: t.line } : {}
				}
			}),
			/* @__PURE__ */ (0, z.jsx)(Ju, { ...e })
		]
	});
}
function Xu({ header: e = "full", tabVariant: t = "pill" } = {}) {
	let n = W(), { activeTab: r, setActiveTab: i } = Zu(), { selected: a } = n;
	return a ? /* @__PURE__ */ (0, z.jsx)(td, {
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
				icon: Bn,
				className: "mb-2 block text-4xl"
			}), "Select a test to view its details."]
		})
	});
}
function Zu() {
	let e = W(), [t, n] = (0, R.useState)("detail"), r = e.activeTab !== void 0;
	return {
		activeTab: e.activeTab ?? t,
		setActiveTab: (t) => {
			r ? e.onTabChange?.(t) : n(t);
		}
	};
}
function Qu(e, t) {
	let n = e.durationMs === void 0 ? "" : ` · ${sc(e.durationMs * 1e6)}`;
	return `Attempt ${e.id}/${t} · ${e.status}${n}`;
}
function $u(e) {
	let t = W(), [n, r] = (0, R.useState)(null), i = t.adapters.resolveAttempts(e, t), a = e.task_id ?? e.name, o = t.activeAttempt ?? (n?.key === a ? n.id : void 0), s = i.find((e) => e.id === o) ?? i.at(-1), c = i.length > 1 && !!s, l = (e) => {
		t.onAttemptChange ? t.onAttemptChange(e) : r({
			key: a,
			id: e
		});
	}, u = c && s ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "w-44 shrink-0",
		children: /* @__PURE__ */ (0, z.jsx)(ue, {
			"aria-label": "Attempt",
			value: String(s.id),
			className: "h-7 text-xs",
			onChange: (e) => l(Number(e.target.value)),
			options: i.map((e) => ({
				value: String(e.id),
				label: Qu(e, i.length)
			}))
		})
	}) : null;
	return {
		node: c && s ? s.node : e,
		attemptChooser: u
	};
}
function ed(e, t) {
	return !(e.log || e.stdout || e.stderr) || t.some((e) => e.id === "stdout") ? t : [{
		id: "stdout",
		label: "Stdout",
		render: () => /* @__PURE__ */ (0, z.jsx)("div", {
			className: "p-density-4",
			children: /* @__PURE__ */ (0, z.jsx)(Pu, {
				node: e,
				view: "full"
			})
		})
	}, ...t];
}
function td({ selected: e, header: t, tabVariant: n, activeTab: r, setActiveTab: i }) {
	let a = W(), { node: o, attemptChooser: s } = $u(e), c = a.adapters.resolveDetail(o, a), l = a.adapters.resolveActions(e, a), u = ed(o, a.adapters.resolveTabs(o, a)), d = a.adapters.ownsScroll(o, a), f = /* @__PURE__ */ (0, z.jsx)(xl, {
		value: i,
		children: c?.renderDetail ? c.renderDetail({
			node: o,
			runner: a
		}) : /* @__PURE__ */ (0, z.jsx)(Hu, { node: o })
	}), p = l?.nodeActions?.({
		node: e,
		runner: a
	}), m = N("min-h-0 flex-1 [container-type:size]", !d && "overflow-y-auto"), h = {
		node: o,
		actionNode: e,
		actions: p,
		attemptChooser: s
	}, g = t === "full";
	if (u.length === 0) return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex h-full min-h-0 flex-col",
		children: [g ? /* @__PURE__ */ (0, z.jsx)(Yu, { ...h }) : /* @__PURE__ */ (0, z.jsx)("div", {
			className: "flex shrink-0 border-b border-border px-density-2 py-density-1",
			children: /* @__PURE__ */ (0, z.jsx)(Ju, { ...h })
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
			g && /* @__PURE__ */ (0, z.jsx)(Yu, { ...h }),
			/* @__PURE__ */ (0, z.jsx)(nd, {
				tabs: v,
				activeId: y.id,
				onSelect: i,
				variant: n,
				trailing: g ? null : /* @__PURE__ */ (0, z.jsx)(Ju, { ...h })
			}),
			/* @__PURE__ */ (0, z.jsx)("div", {
				className: m,
				children: y.render()
			})
		]
	});
}
function nd({ tabs: e, activeId: t, onSelect: n, variant: r, trailing: i }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("flex shrink-0 items-center gap-1 border-b border-border px-density-2", r === "underline" ? "items-stretch" : "py-density-1"),
		children: [e.map((e) => /* @__PURE__ */ (0, z.jsx)(Be, {
			active: t === e.id,
			onClick: () => n(e.id),
			label: e.label,
			variant: r
		}, e.id)), i]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestList.js
function rd(e, t) {
	return t ? e.route_path && t.route_path ? e.route_path === t.route_path : e === t : !1;
}
function id({ test: e }) {
	let t = W(), n = rd(e, t.selected), r = oc(e), i = [e.package, ...e.suite ?? []].filter(Boolean).join(" › "), a = e.message?.split("\n").find((e) => e.trim()) ?? "";
	return /* @__PURE__ */ (0, z.jsxs)("li", {
		className: "border-b border-border last:border-b-0",
		"data-test-list-row": "",
		children: [/* @__PURE__ */ (0, z.jsxs)("button", {
			type: "button",
			"aria-expanded": n,
			onClick: () => t.onSelect(n ? null : e),
			className: N("flex w-full min-w-0 items-start gap-2 px-density-3 py-density-2 text-left hover:bg-accent/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring", n && "bg-accent/40"),
			children: [
				/* @__PURE__ */ (0, z.jsx)(D, {
					icon: n ? Oe : it,
					className: "mt-1 shrink-0 text-xs text-muted-foreground"
				}),
				r && /* @__PURE__ */ (0, z.jsx)(tl, {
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
			children: /* @__PURE__ */ (0, z.jsx)(Xu, { header: "actions" })
		})]
	});
}
function ad({ className: e }) {
	let t = W(), n = (0, R.useMemo)(() => qs(t.tests), [t.tests]);
	return n.length === 0 ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "p-8 text-center text-sm text-muted-foreground",
		children: "No tests match the current filters"
	}) : /* @__PURE__ */ (0, z.jsx)("ul", {
		className: N("m-0 list-none p-0", e),
		"data-test-list": "",
		children: n.map((e, t) => /* @__PURE__ */ (0, z.jsx)(id, { test: e }, e.route_path ?? `${t}:${e.name}`))
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/TestRunSummary.js
function od(e, t) {
	return t > 0 ? Math.round(e / t * 100) : 0;
}
function sd({ tests: e, startTime: t, endTime: n, done: r, now: i, runMeta: a, compact: o = !1, className: s }) {
	let c = $s(e), l = r && n ? n : i ?? 0, u = t && l >= t ? `${((l - t) / 1e3).toFixed(1)}s` : "", d = [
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
		className: N("inline-flex items-center gap-0.5 tabular-nums", Gc[e.outcome].className),
		"aria-label": `${e.n} ${e.label}`,
		title: `${e.n} ${e.label}`,
		"data-summary-outcome": e.outcome,
		children: [/* @__PURE__ */ (0, z.jsx)(tl, { outcome: e.outcome }), e.n]
	}, e.label)), p = /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [a?.timed_out && /* @__PURE__ */ (0, z.jsxs)("span", {
		className: N("inline-flex items-center gap-0.5", Gc.timedout.className),
		title: "The run hit its timeout",
		"data-summary-run": "timed-out",
		children: [/* @__PURE__ */ (0, z.jsx)(tl, { outcome: "timedout" }), "Timed out"]
	}), a?.exit_code !== void 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
		className: N("inline-flex items-center tabular-nums", a.exit_code === 0 ? "text-muted-foreground" : Gc.failed.className),
		title: `Exit code ${a.exit_code}`,
		"data-summary-run": "exit-code",
		children: ["exit ", a.exit_code]
	})] });
	return o ? /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("flex flex-wrap items-center gap-x-3 gap-y-0.5 text-sm text-muted-foreground", s),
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
					icon: er,
					className: "text-xs"
				}), u]
			}),
			c.total > 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "inline-flex items-center gap-1.5",
				children: [/* @__PURE__ */ (0, z.jsx)(Wr, {
					className: "w-24",
					segments: d,
					total: c.total,
					height: "h-1.5"
				}), /* @__PURE__ */ (0, z.jsxs)("span", {
					className: "text-xs font-medium text-green-600 dark:text-green-400",
					children: [od(c.passed, c.total), "%"]
				})]
			}),
			!r && /* @__PURE__ */ (0, z.jsx)(D, {
				icon: k,
				className: "animate-spin text-blue-500"
			})
		]
	}) : /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("flex min-w-[18rem] flex-col items-end gap-1.5", s),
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
						icon: er,
						className: "text-xs"
					}), u]
				}),
				!r && /* @__PURE__ */ (0, z.jsx)(D, {
					icon: k,
					className: "animate-spin text-blue-500"
				})
			]
		}), c.total > 0 && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex w-72 items-center gap-2",
			children: [/* @__PURE__ */ (0, z.jsx)(Wr, {
				className: "flex-1",
				segments: d,
				total: c.total,
				height: "h-2"
			}), /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "shrink-0 text-xs font-medium text-green-600 dark:text-green-400",
				children: [od(c.passed, c.total), "%"]
			})]
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/FilterFacet.js
var cd = {
	autoSubmit: !1,
	compact: !1
};
function ld({ label: e, options: t, state: n, onChange: r }) {
	let i = Object.fromEntries(n), a = n.size > 0;
	return /* @__PURE__ */ (0, z.jsx)(we, {
		align: "right",
		menuLabel: e,
		menuClassName: "p-2",
		trigger: /* @__PURE__ */ (0, z.jsxs)("span", {
			role: "button",
			tabIndex: 0,
			className: N("inline-flex h-6 items-center gap-0.5 rounded px-1.5 text-xs transition-colors", a ? "bg-muted font-medium text-foreground" : "text-muted-foreground hover:bg-muted/60 hover:text-foreground"),
			children: [d(e, i), /* @__PURE__ */ (0, z.jsx)(D, {
				icon: Oe,
				className: "text-[10px] opacity-60"
			})]
		}),
		children: () => /* @__PURE__ */ (0, z.jsx)(l.Provider, {
			value: cd,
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
function ud({ filters: e, onChange: t, counts: n, frameworks: r, className: i }) {
	let a = ec.filter((e) => n[e.key] > 0).map((e) => ({
		value: e.key,
		label: e.label,
		icon: /* @__PURE__ */ (0, z.jsx)(tl, { outcome: e.key }),
		count: n[e.key]
	})), o = r.map((e) => ({
		value: e,
		label: Zc(e)?.label ?? e,
		title: e,
		icon: /* @__PURE__ */ (0, z.jsx)(rl, { tool: e })
	}));
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("flex items-center gap-0.5", i),
		children: [/* @__PURE__ */ (0, z.jsx)(ld, {
			label: "Status",
			options: a,
			state: e.status,
			onChange: (n) => t({
				...e,
				status: n
			})
		}), r.length > 1 && /* @__PURE__ */ (0, z.jsx)(ld, {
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
function dd(e) {
	return e instanceof Ic ? e : Lc(e ?? []);
}
var fd = 640;
function pd({ tests: e, allTests: t, selected: n, filters: r, expandAll: i, collapseOnPass: a, done: o, runMeta: s, status: c, statusText: l, now: d, busy: f, activeTab: p, onTabChange: m, activeAttempt: h, onAttemptChange: g, onSelect: _, onFiltersChange: v, onExpandAllChange: y, onRerun: b, onStop: x, onOpenFile: S, fetchProcessMetrics: C, adapters: w, title: T, showSummary: E = !0, headerSlot: O, hideHeader: k = !1, view: ee = "tree", onViewChange: A, defaultSplit: te = 45, startTime: ne, endTime: j, className: re }) {
	let ie = (0, R.useMemo)(() => dd(w), [w]), ae = (0, R.useMemo)(() => ({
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
	]), M = t ?? e, oe = (0, R.useMemo)(() => lc(M), [M]), se = (0, R.useMemo)(() => $s(M), [M]), ce = !k && M.length > 0 ? /* @__PURE__ */ (0, z.jsx)(ud, {
		filters: r,
		onChange: v,
		counts: se,
		frameworks: oe
	}) : null, { ref: P, wider: le } = u(fd);
	return /* @__PURE__ */ (0, z.jsx)(zc, {
		value: ae,
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			ref: P,
			className: N("flex h-full min-h-0 flex-col bg-background", re),
			children: [!k && /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex min-w-0 items-center gap-3 border-b border-border bg-card px-density-4 py-density-2",
				"data-runner-header": "",
				children: [
					/* @__PURE__ */ (0, z.jsxs)("div", {
						className: "flex min-w-0 items-center gap-3",
						children: [T === void 0 ? /* @__PURE__ */ (0, z.jsxs)("h1", {
							className: "inline-flex shrink-0 items-center gap-1.5 text-base font-bold",
							children: [/* @__PURE__ */ (0, z.jsx)(D, {
								icon: $n,
								className: "text-primary"
							}), "Test Results"]
						}) : T, l && /* @__PURE__ */ (0, z.jsx)("span", {
							className: "truncate text-sm text-muted-foreground",
							children: l
						})]
					}),
					E && /* @__PURE__ */ (0, z.jsx)(sd, {
						tests: M,
						startTime: ne,
						endTime: j,
						done: o,
						now: d,
						runMeta: s,
						compact: !0,
						className: "ml-auto flex-nowrap"
					}),
					O && /* @__PURE__ */ (0, z.jsx)("div", {
						className: N("flex shrink-0 items-center gap-1", !E && "ml-auto"),
						children: O
					})
				]
			}), ee === "list" ? /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex min-h-0 flex-1 flex-col",
				children: [(ce || A) && /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "flex min-w-0 shrink-0 flex-wrap items-center gap-2 border-b border-border bg-card px-density-3 py-density-1",
					"data-test-list-toolbar": "",
					children: [ce, /* @__PURE__ */ (0, z.jsx)("div", {
						className: "ml-auto",
						children: /* @__PURE__ */ (0, z.jsx)(Vu, {})
					})]
				}), /* @__PURE__ */ (0, z.jsx)("div", {
					className: "min-h-0 flex-1 overflow-y-auto",
					children: /* @__PURE__ */ (0, z.jsx)(ad, {})
				})]
			}) : le ? /* @__PURE__ */ (0, z.jsx)(gn, {
				className: "min-h-0 flex-1",
				defaultSplit: te,
				minLeft: 25,
				minRight: 30,
				leftClass: "border-r-2 border-border bg-muted/30",
				left: /* @__PURE__ */ (0, z.jsx)(ml, { actions: ce }),
				right: /* @__PURE__ */ (0, z.jsx)(Xu, {})
			}) : n ? /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex min-h-0 flex-1 flex-col",
				children: [/* @__PURE__ */ (0, z.jsxs)("button", {
					type: "button",
					onClick: () => _(null),
					className: "inline-flex items-center gap-1.5 border-b border-border px-density-3 py-density-2 text-left text-sm text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
					children: [/* @__PURE__ */ (0, z.jsx)(D, { icon: at }), "Back to results"]
				}), /* @__PURE__ */ (0, z.jsx)("div", {
					className: "min-h-0 flex-1 overflow-hidden",
					children: /* @__PURE__ */ (0, z.jsx)(Xu, {})
				})]
			}) : /* @__PURE__ */ (0, z.jsx)("div", {
				className: "min-h-0 flex-1 overflow-y-auto",
				children: /* @__PURE__ */ (0, z.jsx)(ml, { actions: ce })
			})]
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/locations.js
var md = [
	"css",
	"xpath",
	"testId",
	"role",
	"text"
];
function hd(e) {
	let t = md.filter((t) => e[t]);
	if (t.length > 1) throw Error(`lint: location ${JSON.stringify(e.url)} has ${t.length} selector strategies (${t.join(", ")}); at most one is allowed`);
	if (e.name && !e.role) throw Error(`lint: location ${JSON.stringify(e.url)} sets an accessible name without a role`);
	let n = t[0];
	if (n) return n === "role" && e.name ? `role: ${e.role}[name=${JSON.stringify(e.name)}]` : `${n}: ${e[n]}`;
}
function gd(e) {
	return `${e.kind} · ${e.name || e.id}`;
}
function _d(e) {
	return `${e.x},${e.y} ${e.width}×${e.height}`;
}
function vd(e, t) {
	let n = gl(e.file, t) ?? "";
	return e.line ? `${n}:${e.line}${e.column ? `:${e.column}` : ""}` : n;
}
function yd(e, t) {
	return e.file ? `${e.ref ? `${e.ref}:` : ""}${vd(e, t)}` : e.entity ? gd(e.entity) : e.url ? e.url.url : e.image ? `${e.image.src} ${_d(e.image)}` : e.message ?? "";
}
function bd(e) {
	try {
		return new URL(e).host;
	} catch {
		throw Error(`lint: location url ${JSON.stringify(e)} is not an absolute URL`);
	}
}
var xd = {
	kind: "other",
	name: "Other"
};
function Sd(e) {
	let t = e.locations?.[0];
	return t?.entity ? {
		kind: "entity",
		name: t.entity.kind
	} : t?.url ? {
		kind: "url",
		name: bd(t.url.url)
	} : xd;
}
function Cd(e, t) {
	if (!e.file) {
		let t = e.locations?.[0];
		return t ? yd(t) : e.line ? `:${e.line}` : "";
	}
	let n = `:${e.line ?? 0}${e.column ? `:${e.column}` : ""}`;
	return t ? `${e.file}${n}` : n;
}
function wd(e) {
	let t = e.locations ?? [];
	if (t.length !== 1) return t.length > 1;
	let [n] = t;
	return !!(n.ref || n.entity || n.url || n.image);
}
function Td(e, t) {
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
var Ed = {
	width: 240,
	height: 96
};
function Dd({ location: e, workDir: t, primary: n }) {
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [e.ref && /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex items-center gap-0.5 rounded bg-muted px-1 font-mono text-[10px] text-muted-foreground",
		title: `git ref ${e.ref}`,
		children: [/* @__PURE__ */ (0, z.jsx)(D, {
			icon: Lt,
			className: "shrink-0"
		}), e.ref]
	}), /* @__PURE__ */ (0, z.jsx)("span", {
		className: N("break-all font-mono", n ? "text-foreground" : "text-muted-foreground"),
		children: vd(e, t)
	})] });
}
var Od = "inline-flex max-w-full items-center gap-1 rounded border border-border bg-muted/40 px-1.5 py-0.5";
function kd({ entity: e, entityHref: t }) {
	let n = t?.(e), r = `${e.kind} ${e.id}`, i = /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)(D, {
		icon: It,
		className: "shrink-0 text-muted-foreground"
	}), gd(e)] });
	return n ? /* @__PURE__ */ (0, z.jsx)("a", {
		href: n,
		title: r,
		className: N(Od, "text-primary hover:underline"),
		children: i
	}) : /* @__PURE__ */ (0, z.jsx)("span", {
		title: r,
		className: Od,
		children: i
	});
}
function Ad({ target: e }) {
	let t = hd(e);
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)("a", {
		href: e.url,
		target: "_blank",
		rel: "noreferrer",
		title: t ? `${e.url}\n${t}` : e.url,
		className: "inline-flex min-w-0 items-center gap-1 break-all text-primary hover:underline",
		children: [/* @__PURE__ */ (0, z.jsx)(D, {
			icon: On,
			className: "shrink-0"
		}), e.url]
	}), t && /* @__PURE__ */ (0, z.jsx)("code", {
		className: "break-all rounded bg-muted px-1 font-mono text-[11px]",
		children: t
	})] });
}
function jd({ image: e }) {
	let t = Td(e, Ed), n = _d(e);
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
			icon: nr,
			className: "shrink-0"
		}), /* @__PURE__ */ (0, z.jsx)("span", { children: n })]
	})] });
}
function Md({ locations: e, workDir: t, onOpenFile: n, entityHref: r, className: i }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("space-y-0.5", i),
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
					e.file && /* @__PURE__ */ (0, z.jsx)(Dd, {
						location: e,
						workDir: t,
						primary: i === 0
					}),
					e.entity && /* @__PURE__ */ (0, z.jsx)(kd, {
						entity: e.entity,
						entityHref: r
					}),
					e.url && /* @__PURE__ */ (0, z.jsx)(Ad, { target: e.url }),
					e.image && /* @__PURE__ */ (0, z.jsx)(jd, { image: e.image }),
					e.message && /* @__PURE__ */ (0, z.jsx)("span", { children: e.message }),
					e.file && n && /* @__PURE__ */ (0, z.jsx)(Ws, {
						target: {
							file: gl(e.file, t) ?? e.file,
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
var Nd = [
	"satisfied",
	"failed",
	"timeout"
], Pd = [
	"alert",
	"console",
	"pageerror",
	"response"
], Fd = [
	"answered",
	"rejected",
	"supplied",
	"unanswered"
];
function Id(e) {
	let t = e.split(";", 1)[0].trim().toLowerCase();
	return t === "text/html" ? "html" : t === "application/pdf" ? "pdf" : t.startsWith("image/") ? "image" : "none";
}
function Ld(e) {
	return Id(e.mime) === "pdf";
}
var Rd = /* @__PURE__ */ new Set([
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
]), zd = class extends Error {};
function Bd(e, t) {
	throw new zd(`${e} must be ${t}`);
}
var Vd = (e) => typeof e == "object" && !!e && !Array.isArray(e);
function G(e, t) {
	return Vd(e) ? e : Bd(t, "an object");
}
function Hd(e, t) {
	return Array.isArray(e) ? e : Bd(t, "an array");
}
function K(e, t) {
	return typeof e == "string" ? e : Bd(t, "a string");
}
function q(e, t) {
	return typeof e == "number" && Number.isFinite(e) ? e : Bd(t, "a number");
}
function Ud(e, t) {
	return typeof e == "boolean" ? e : Bd(t, "a boolean");
}
function Wd(e, t, n) {
	return t.includes(e) ? e : Bd(n, `one of ${t.join(", ")} (got ${JSON.stringify(e)})`);
}
function J(e, t, n) {
	return e[t] === void 0 || e[t] === null ? {} : { [t]: n(e[t]) };
}
function Gd(e) {
	let t = G(e, "detail.view");
	return q(t.version, "detail.view.version"), G(t.node, "detail.view.node"), t;
}
function Kd(e) {
	let t = G(e, "detail.form"), n = G(t.schema, "detail.form.schema");
	return {
		title: K(t.title, "detail.form.title"),
		schema: n,
		values: G(t.values, "detail.form.values"),
		state: Wd(t.state, Fd, "detail.form.state"),
		...J(t, "description", (e) => K(e, "detail.form.description")),
		...J(t, "answeredBy", (e) => K(e, "detail.form.answeredBy")),
		...J(t, "answeredAt", (e) => K(e, "detail.form.answeredAt"))
	};
}
function qd(e) {
	return Hd(e, "detail.files").map((e, t) => {
		let n = `detail.files[${t}]`, r = G(e, n);
		return {
			path: K(r.path, `${n}.path`),
			name: K(r.name, `${n}.name`),
			mime: K(r.mime, `${n}.mime`),
			...J(r, "title", (e) => K(e, `${n}.title`))
		};
	});
}
function Jd(e, t) {
	return typeof e == "string" ? e : typeof e == "number" ? sc(e) : Bd(t, "a duration string or nanosecond number");
}
function Yd(e, t) {
	return typeof e == "string" ? e : typeof e == "number" ? String(e) : Bd(t, "a string or number");
}
function Xd(e) {
	let t = "detail.wait.policy", n = G(e, t), r = (e) => {
		let n = G(e, `${t}.backoff`);
		return {
			...J(n, "factor", (e) => q(e, `${t}.backoff.factor`)),
			...J(n, "max", (e) => Jd(e, `${t}.backoff.max`))
		};
	};
	return {
		...J(n, "until", (e) => K(e, `${t}.until`)),
		...J(n, "failWhen", (e) => K(e, `${t}.failWhen`)),
		...J(n, "interval", (e) => Jd(e, `${t}.interval`)),
		...J(n, "backoff", r),
		...J(n, "jitter", (e) => Yd(e, `${t}.jitter`)),
		...J(n, "timeout", (e) => Jd(e, `${t}.timeout`))
	};
}
function Zd(e) {
	let t = G(e, "detail.wait");
	return {
		policy: Xd(t.policy ?? {}),
		outcome: Wd(t.outcome, Nd, "detail.wait.outcome"),
		durationMs: Qd(t.durationMs, "detail.wait.durationMs"),
		...t.outputs === void 0 ? {} : { outputs: t.outputs },
		...J(t, "expression", (e) => K(e, "detail.wait.expression")),
		...J(t, "cause", (e) => K(e, "detail.wait.cause")),
		...J(t, "error", (e) => K(e, "detail.wait.error")),
		...J(t, "trace", (e) => K(e, "detail.wait.trace"))
	};
}
function Qd(e, t) {
	let n = q(e, t);
	return n >= 0 ? n : Bd(t, "non-negative");
}
function $d(e, t) {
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
	]) n[e] !== void 0 && Ud(n[e], `${t}.${e}`);
	return n.duration !== void 0 && Qd(n.duration, `${t}.duration`), n.detail !== void 0 && G(n.detail, `${t}.detail`), n.children !== void 0 && Hd(n.children, `${t}.children`).forEach((e, n) => $d(e, `${t}.children[${n}]`)), {
		...n,
		name: K(n.name, `${t}.name`)
	};
}
function ef(e, t) {
	let n = `detail.attempts[${t}]`, r = G(e, n);
	return {
		attempt: q(r.attempt, `${n}.attempt`),
		status: K(r.status, `${n}.status`),
		...J(r, "error", (e) => K(e, `${n}.error`)),
		...J(r, "durationMs", (e) => Qd(e, `${n}.durationMs`)),
		...J(r, "result", (e) => $d(e, `${n}.result`))
	};
}
function tf(e) {
	let t = Hd(e, "detail.attempts").map(ef);
	return t.forEach((e, t) => {
		e.attempt !== t + 1 && Bd(`detail.attempts[${t}].attempt`, `the sequence number ${t + 1}`);
	}), t;
}
function nf(e) {
	return Object.entries(G(e, "detail.exports")).map(([e, t]) => {
		let n = `detail.exports.${e}`, r = G(t, n);
		return {
			name: e,
			value: r.value,
			step: K(r.step, `${n}.step`)
		};
	});
}
function rf(e, t) {
	let n = `detail.events[${t}]`, r = G(e, n);
	return {
		type: Wd(r.type, Pd, `${n}.type`),
		...J(r, "text", (e) => K(e, `${n}.text`)),
		...J(r, "url", (e) => K(e, `${n}.url`)),
		...J(r, "status", (e) => q(e, `${n}.status`)),
		...J(r, "detail", (e) => K(e, `${n}.detail`))
	};
}
function af(e) {
	let t = G(e.step, "detail.step"), n = Object.fromEntries(Object.entries(e).filter(([e]) => !Rd.has(e)));
	return {
		step: {
			id: K(t.id, "detail.step.id"),
			kind: K(t.kind, "detail.step.kind")
		},
		...e.outputs === void 0 ? {} : { outputs: e.outputs },
		...J(e, "view", Gd),
		...J(e, "form", Kd),
		...J(e, "files", qd),
		exports: e.exports == null ? [] : nf(e.exports),
		...J(e, "wait", Zd),
		attempts: tf(e.attempts ?? []),
		events: Hd(e.events ?? [], "detail.events").map(rf),
		background: Ud(e.background ?? !1, "detail.background"),
		rest: n
	};
}
function of(e) {
	if (!Vd(e) || e.step === void 0) return { kind: "none" };
	try {
		return {
			kind: "step",
			step: af(e)
		};
	} catch (e) {
		if (e instanceof zd) return {
			kind: "invalid",
			error: e.message
		};
		throw e;
	}
}
var sf = [
	"error",
	"warning",
	"info"
];
function cf(e, t) {
	let n = G(e, t);
	return {
		kind: K(n.kind, `${t}.kind`),
		id: K(n.id, `${t}.id`),
		...J(n, "name", (e) => K(e, `${t}.name`))
	};
}
var lf = [
	"css",
	"xpath",
	"testId",
	"role",
	"text"
];
function uf(e, t) {
	let n = G(e, t), r = {
		url: K(n.url, `${t}.url`),
		...Object.assign({}, ...[...lf, "name"].map((e) => J(n, e, (n) => K(n, `${t}.${e}`))))
	}, i = lf.filter((e) => r[e] !== void 0);
	return i.length > 1 && Bd(t, `a target with at most one selector strategy (got ${i.join(", ")})`), r.name !== void 0 && r.role === void 0 && Bd(`${t}.name`, "paired with a role"), r;
}
function df(e, t) {
	let n = G(e, t);
	return {
		src: K(n.src, `${t}.src`),
		x: q(n.x, `${t}.x`),
		y: q(n.y, `${t}.y`),
		width: q(n.width, `${t}.width`),
		height: q(n.height, `${t}.height`)
	};
}
function ff(e, t) {
	let n = `detail.violation.locations[${t}]`, r = G(e, n), i = {
		...J(r, "file", (e) => K(e, `${n}.file`)),
		...J(r, "line", (e) => q(e, `${n}.line`)),
		...J(r, "column", (e) => q(e, `${n}.column`)),
		...J(r, "end_line", (e) => q(e, `${n}.end_line`)),
		...J(r, "ref", (e) => K(e, `${n}.ref`)),
		...J(r, "entity", (e) => cf(e, `${n}.entity`)),
		...J(r, "url", (e) => uf(e, `${n}.url`)),
		...J(r, "image", (e) => df(e, `${n}.image`)),
		...J(r, "message", (e) => K(e, `${n}.message`))
	};
	return i.file || i.entity || i.url || i.image || i.message || Bd(n, "a location naming a file, entity, url, image or message"), i;
}
function pf(e) {
	let t = "detail.violation.rule", n = G(e, t);
	return {
		...J(n, "method", (e) => K(e, `${t}.method`)),
		...J(n, "description", (e) => K(e, `${t}.description`)),
		...J(n, "pattern", (e) => K(e, `${t}.pattern`)),
		...J(n, "package", (e) => K(e, `${t}.package`))
	};
}
function mf(e) {
	let t = "detail.violation", n = G(e, t);
	return {
		...J(n, "severity", (e) => Wd(e, sf, `${t}.severity`)),
		...J(n, "message", (e) => K(e, `${t}.message`)),
		...J(n, "rule", pf),
		...J(n, "source", (e) => K(e, `${t}.source`)),
		...J(n, "file", (e) => K(e, `${t}.file`)),
		...J(n, "line", (e) => q(e, `${t}.line`)),
		locations: Hd(n.locations ?? [], `${t}.locations`).map(ff)
	};
}
function hf(e) {
	if (!Vd(e) || e.violation === void 0) return { kind: "none" };
	try {
		return {
			kind: "violation",
			violation: mf(e.violation)
		};
	} catch (e) {
		if (e instanceof zd) return {
			kind: "invalid",
			error: e.message
		};
		throw e;
	}
}
function gf(e, t) {
	if (!Vd(e) || !(t in e)) return e;
	let n = Object.fromEntries(Object.entries(e).filter(([e]) => e !== t));
	return Object.keys(n).length > 0 ? n : void 0;
}
function _f(e) {
	return gf(e, "violation");
}
function vf(e) {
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
function yf(e, t) {
	let n = `detail.query.batches[${t}]`, r = G(e, n);
	return {
		batch: q(r.batch, `${n}.batch`),
		run: q(r.run, `${n}.run`),
		...J(r, "rowsAffected", (e) => q(e, `${n}.rowsAffected`))
	};
}
function bf(e) {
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
var xf = [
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
], Sf = /* @__PURE__ */ "sessionId.requestId.blockedBy.waitMs.elapsedMs.transactionMs.cpuMs.logicalReads.reads.writes.memoryBytes.openTransactions.percentComplete.estimatedRemainingMs.activeShardsPercent.unassignedShards.relocatingShards.pendingTasks.heapPercent.cpuPercent.searchActive.searchQueue.searchRejected.pages.rowsRead.totalHits".split("."), Cf = [
	"blocked",
	"cancellable",
	"cancelled"
];
function wf(e, t) {
	let n = `detail.query.diagnose[${t}]`, r = G(e, n), i = {
		sampledAt: K(r.sampledAt, `${n}.sampledAt`),
		engine: K(r.engine, `${n}.engine`)
	};
	for (let e of xf) Object.assign(i, J(r, e, (t) => K(t, `${n}.${e}`)));
	for (let e of Sf) Object.assign(i, J(r, e, (t) => q(t, `${n}.${e}`)));
	for (let e of Cf) Object.assign(i, J(r, e, (t) => Ud(t, `${n}.${e}`)));
	return i;
}
function Tf(e) {
	let t = "detail.query", n = G(e, t);
	return {
		template: K(n.template, `${t}.template`),
		...J(n, "sql", (e) => K(e, `${t}.sql`)),
		...J(n, "arguments", (e) => Hd(e, `${t}.arguments`)),
		...J(n, "params", (e) => G(e, `${t}.params`)),
		...J(n, "queryFile", (e) => K(e, `${t}.queryFile`)),
		...J(n, "connection", vf),
		...J(n, "batches", (e) => Hd(e, `${t}.batches`).map(yf)),
		...J(n, "session", bf),
		...J(n, "diagnose", (e) => Hd(e, `${t}.diagnose`).map(wf)),
		...J(n, "diagnoseDropped", (e) => q(e, `${t}.diagnoseDropped`)),
		...J(n, "diagnoseError", (e) => K(e, `${t}.diagnoseError`))
	};
}
function Ef(e) {
	if (!Vd(e) || e.query === void 0) return { kind: "none" };
	try {
		return {
			kind: "query",
			query: Tf(e.query)
		};
	} catch (e) {
		if (e instanceof zd) return {
			kind: "invalid",
			error: e.message
		};
		throw e;
	}
}
function Df(e) {
	return gf(e, "query");
}
function Of(e) {
	let t = Object.entries(e.params ?? {}), n = e.connection;
	return [
		...n ? [{
			title: "Connection",
			body: kf(n)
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
			body: t.map(([e, t]) => `${e}=${zf(t)}`).join("\n")
		}] : [],
		...e.arguments && e.arguments.length > 0 ? [{
			title: "Arguments",
			body: e.arguments.map((e, t) => `${t + 1}: ${zf(e)}`).join("\n")
		}] : []
	];
}
function kf(e) {
	let t = e.host && (e.port ? `${e.host}:${e.port}` : e.host);
	return [
		`${e.name} (${e.type})`,
		t && `host: ${t}`,
		e.user && `user: ${e.user}`,
		e.database && `db: ${e.database}`
	].filter(Boolean).join("\n");
}
function Af(e) {
	let t = of(e.detail);
	return t.kind === "step" ? t.step.form?.state : void 0;
}
function jf(e) {
	return of(e).kind !== "none";
}
var Mf = (e) => typeof e == "string", Nf = (e) => typeof e == "number" && Number.isFinite(e);
function Pf(e) {
	if (!Vd(e)) return {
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
	n("name", Mf), i("kind", n("kind", Mf)), i("state", n("state", Mf)), i("startedAt", n("started_at", Mf)), i("finishedAt", n("finished_at", Mf)), i("durationNs", n("duration", Nf)), i("error", n("error", Mf));
	let a = n("origin", Vd);
	return a && (i("file", Mf(a.file) ? a.file : void 0), i("sectionPath", Mf(a.section_path) ? a.section_path : void 0), i("rowIndex", Nf(a.row_index) ? a.row_index : void 0), i("line", Nf(a.line) ? a.line : void 0)), {
		header: r,
		rest: Object.keys(t).length > 0 ? t : void 0
	};
}
function Ff(e) {
	return e.expression === void 0 ? e.outcome === "failed" && e.policy.failWhen ? "failWhen" : "until" : e.expression === e.policy.failWhen ? "failWhen" : "until";
}
function If(e) {
	return /T(\d{2}:\d{2}:\d{2})/.exec(e)?.[1] ?? e;
}
function Lf(e) {
	return e <= 0 ? "0ms" : sc(e * 1e6);
}
function Rf(e) {
	let t = [e.backoff?.factor !== void 0 && `×${e.backoff.factor}`, e.backoff?.max && `up to ${e.backoff.max}`].filter(Boolean);
	return [
		e.interval && `every ${e.interval}`,
		t.length > 0 && `backoff ${t.join(" ")}`,
		e.jitter && `jitter ±${e.jitter}`,
		e.timeout && `timeout ${e.timeout}`
	].filter(Boolean).join(" · ");
}
function zf(e) {
	return e === void 0 ? "" : typeof e == "string" ? e : JSON.stringify(e);
}
function Bf(e) {
	let { policy: t } = e;
	return {
		title: "Wait",
		body: [
			`outcome: ${e.outcome}`,
			`elapsed: ${Lf(e.durationMs)}`,
			`policy: ${Rf(t)}`,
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
function Vf(e) {
	return `${[
		`#${e.attempt}`,
		e.status,
		e.durationMs !== void 0 && Lf(e.durationMs)
	].filter(Boolean).join(" ")}${e.error ? ` — ${e.error}` : ""}`;
}
function Hf(e) {
	let t = [
		e.status,
		e.text,
		e.url
	].filter((e) => e !== void 0).join(" ");
	return `[${e.type}]${t ? ` ${t}` : ""}${e.detail ? ` — ${e.detail}` : ""}`;
}
function Uf(e) {
	return [
		...e.outputs === void 0 ? [] : [{
			title: "Outputs",
			body: JSON.stringify(e.outputs, null, 2),
			lang: "json"
		}],
		...e.wait ? [Bf(e.wait)] : [],
		...e.attempts.length > 0 ? [{
			title: "Attempts",
			body: e.attempts.map(Vf).join("\n")
		}] : [],
		...e.exports.length > 0 ? [{
			title: "Exports",
			body: e.exports.map((e) => `${e.name}=${zf(e.value)} (from ${e.step})`).join("\n")
		}] : [],
		...e.events.length > 0 ? [{
			title: "Events",
			body: e.events.map(Hf).join("\n")
		}] : []
	];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/charts/chart-palette.js
var Wf = [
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
function Gf(e) {
	if (!Number.isInteger(e) || e < 0) throw Error(`chartColor: index must be a non-negative integer, got ${e}`);
	let t = Wf[e % Wf.length];
	return `var(--chart-${t.index}, ${t.hex})`;
}
var Kf = {
	text: "var(--foreground, #111827)",
	axis: "var(--chart-axis, var(--muted-foreground, #6b7280))",
	grid: "var(--chart-grid, var(--border, #e5e7eb))",
	surface: "var(--background, #ffffff)",
	other: "var(--muted-foreground, #6b7280)"
};
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/charts/chart-scale.js
function qf(e) {
	return Math.round(e * 100) / 100;
}
var Jf = new Intl.NumberFormat("en-US", { maximumFractionDigits: 2 });
function Yf(e) {
	return Jf.format(e);
}
function Xf(e, t, n) {
	if (!Number.isFinite(t) || t <= 0) throw Error(`${e}: width must be a positive number, got ${t}`);
	if (n !== void 0 && (!Number.isFinite(n) || n <= 0)) throw Error(`${e}: height must be a positive number, got ${n}`);
}
function Zf(e, t, n) {
	if (!Number.isFinite(n)) throw Error(`${e}: value for "${t}" must be finite, got ${n}`);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/charts/chart-marks.js
var Qf = {
	display: "block",
	maxWidth: "100%",
	height: "auto",
	overflow: "visible",
	fontVariantNumeric: "tabular-nums"
};
function $f({ width: e, height: t, label: n, title: r, className: i, children: a }) {
	return /* @__PURE__ */ (0, z.jsxs)("svg", {
		"aria-label": n,
		className: i,
		fontSize: 11,
		height: t,
		role: "img",
		style: Qf,
		viewBox: `0 0 ${e} ${t}`,
		width: e,
		xmlns: "http://www.w3.org/2000/svg",
		children: [r !== void 0 && /* @__PURE__ */ (0, z.jsx)("title", { children: r }), a]
	});
}
function ep({ width: e, height: t, className: n }) {
	return /* @__PURE__ */ (0, z.jsxs)($f, {
		className: n,
		height: t,
		label: "No data",
		width: e,
		children: [/* @__PURE__ */ (0, z.jsx)("rect", {
			fill: "none",
			height: Math.max(0, t - 2),
			rx: 4,
			stroke: Kf.grid,
			strokeDasharray: "4 3",
			width: Math.max(0, e - 2),
			x: 1,
			y: 1
		}), /* @__PURE__ */ (0, z.jsx)("text", {
			dominantBaseline: "central",
			fill: Kf.axis,
			fontSize: Math.min(11, t * .6),
			textAnchor: "middle",
			x: e / 2,
			y: t / 2,
			children: "No data"
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/charts/Sparkline.js
function tp({ values: e, width: t, height: n, color: r = Gf(0), className: i }) {
	if (Xf("Sparkline", t, n), e.forEach((e, t) => Zf("Sparkline", `#${t}`, e)), e.length === 0) return /* @__PURE__ */ (0, z.jsx)(ep, {
		className: i,
		height: n,
		width: t
	});
	let a = Math.min(4, Math.max(1.5, n / 8)), o = a + 1, s = Math.min(...e), c = Math.max(...e), l = (r) => {
		let i = e.length === 1 ? t / 2 : o + r / (e.length - 1) * (t - o * 2), a = c === s ? n / 2 : n - o - (e[r] - s) / (c - s) * (n - o * 2);
		return [qf(i), qf(a)];
	}, u = e.map((e, t) => l(t)), [d, f] = u[u.length - 1], p = `${Yf(e[0])} → ${Yf(e[e.length - 1])} (min ${Yf(s)}, max ${Yf(c)})`;
	return /* @__PURE__ */ (0, z.jsxs)($f, {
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
			r: qf(a),
			stroke: Kf.surface,
			strokeWidth: 2
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/StepFilesView.js
var np = "h-[calc(100cqh-4.5rem)] min-h-96", rp = "inline-flex items-center gap-1 text-xs text-primary hover:underline";
function ip({ file: e, url: t, preview: n }) {
	let r = e.title ?? e.name;
	switch (n) {
		case "html": return /* @__PURE__ */ (0, z.jsx)("iframe", {
			src: t,
			title: r,
			sandbox: "allow-scripts",
			className: `${np} w-full rounded border border-border bg-white`
		});
		case "pdf": return /* @__PURE__ */ (0, z.jsx)("object", {
			data: t,
			type: "application/pdf",
			"aria-label": r,
			className: `${np} w-full rounded border border-border`,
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
function ap({ files: e, fileUrl: t }) {
	return e.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "min-w-0 space-y-3",
		"data-step-files": "",
		children: e.map((e) => {
			let n = t(e.path), r = Id(e.mime);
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
							className: rp,
							href: n,
							target: "_blank",
							rel: "noopener noreferrer",
							"data-file-open": "",
							children: [/* @__PURE__ */ (0, z.jsx)(kn, { "aria-hidden": !0 }), " Open"]
						}),
						/* @__PURE__ */ (0, z.jsxs)("a", {
							className: rp,
							href: n,
							download: e.name,
							"data-file-download": "",
							children: [/* @__PURE__ */ (0, z.jsx)(Ue, { "aria-hidden": !0 }), " Download"]
						})
					]
				}), /* @__PURE__ */ (0, z.jsx)(ip, {
					file: e,
					url: n,
					preview: r
				})]
			}, e.path);
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/stepKindViews.js
var op = "border-red-500/60 bg-red-500/10 text-red-700 dark:text-red-400";
function sp({ name: e, title: t, aside: n, children: r }) {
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
var cp = {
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
}, lp = () => {};
function up({ state: e, size: t }) {
	let { label: n, tone: r } = cp[e];
	return /* @__PURE__ */ (0, z.jsx)(F, {
		tone: r,
		clickToCopy: !1,
		...t ? { size: t } : {},
		children: n
	});
}
function dp({ node: e }) {
	if (e.waiting) return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "flex shrink-0 items-center",
		"data-step-badge": "",
		children: /* @__PURE__ */ (0, z.jsx)(F, {
			tone: "warning",
			size: "xs",
			icon: tr,
			clickToCopy: !1,
			children: "Awaiting answer"
		})
	});
	let t = Af(e);
	return t ? /* @__PURE__ */ (0, z.jsx)("span", {
		className: "flex shrink-0 items-center",
		"data-step-badge": "",
		children: /* @__PURE__ */ (0, z.jsx)(up, {
			state: t,
			size: "xs"
		})
	}) : null;
}
function fp({ form: e }) {
	let t = [e.answeredBy && `by ${e.answeredBy}`, e.answeredAt && `at ${If(e.answeredAt)}`].filter(Boolean).join(" ");
	return /* @__PURE__ */ (0, z.jsxs)(sp, {
		name: "form",
		title: "Form",
		aside: /* @__PURE__ */ (0, z.jsx)(up, { state: e.state }),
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
			/* @__PURE__ */ (0, z.jsx)(oe, {
				schema: e.schema,
				value: e.values,
				onChange: lp,
				readOnly: !0
			})
		]
	});
}
function pp({ children: e }) {
	return /* @__PURE__ */ (0, z.jsx)(sp, {
		name: "pending-form",
		title: "Form",
		aside: /* @__PURE__ */ (0, z.jsx)(F, {
			tone: "warning",
			size: "xs",
			icon: tr,
			clickToCopy: !1,
			children: "Awaiting answer"
		}),
		children: e
	});
}
function mp({ name: e, keyLabel: t, rows: n }) {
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
					children: zf(t)
				})]
			}, e))
		})]
	});
}
function hp({ query: e }) {
	return /* @__PURE__ */ (0, z.jsxs)(sp, {
		name: "query",
		title: "Query",
		children: [
			/* @__PURE__ */ (0, z.jsx)(gp, { query: e }),
			/* @__PURE__ */ (0, z.jsx)(vp, { query: e }),
			/* @__PURE__ */ (0, z.jsx)(yp, {
				params: e.params,
				args: e.arguments
			}),
			/* @__PURE__ */ (0, z.jsx)(bp, { query: e })
		]
	});
}
function gp({ query: e }) {
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [(e.connection || e.session) && /* @__PURE__ */ (0, z.jsx)(wp, {
		connection: e.connection,
		session: e.session
	}), e.queryFile ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "break-all font-mono text-[11px] text-muted-foreground",
		title: e.queryFile,
		children: e.queryFile
	}) : null] });
}
function _p(e) {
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
function vp({ query: e }) {
	let [t, n] = (0, R.useState)("template"), r = _p(!!e.sql);
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "min-w-0",
		"data-query-code": t,
		children: /* @__PURE__ */ (0, z.jsx)(Ne, {
			language: "sql",
			source: t === "sql" && e.sql ? e.sql : e.template,
			copyable: !0,
			toolbar: /* @__PURE__ */ (0, z.jsx)(st, {
				size: "sm",
				value: t,
				options: r,
				onChange: n,
				"aria-label": "Query view"
			})
		})
	});
}
function yp({ params: e, args: t }) {
	let n = Object.entries(e ?? {}), r = (t ?? []).map((e, t) => [String(t + 1), e]);
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [n.length > 0 && /* @__PURE__ */ (0, z.jsx)(mp, {
		name: "params",
		keyLabel: "Param",
		rows: n
	}), r.length > 0 && /* @__PURE__ */ (0, z.jsx)(mp, {
		name: "arguments",
		keyLabel: "Argument",
		rows: r
	})] });
}
function bp({ query: e }) {
	let { batches: t } = e;
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [t && t.length > 0 && /* @__PURE__ */ (0, z.jsx)(Ep, { batches: t }), (e.diagnose || e.diagnoseError) && /* @__PURE__ */ (0, z.jsx)(zp, {
		samples: e.diagnose ?? [],
		dropped: e.diagnoseDropped,
		error: e.diagnoseError,
		engine: e.session?.engine
	})] });
}
var xp = "commons-db-query-", Sp = 8;
function Cp({ engine: e, sessionId: t, queryId: n }) {
	switch (e) {
		case "clickhouse": return n ? `query ${n}` : void 0;
		case "opensearch": return n ? `search ${n.replace(xp, "").slice(0, Sp)}` : void 0;
	}
	if (t !== void 0) switch (e) {
		case "sqlserver": return `spid ${t}`;
		case "postgres": return `pid ${t}`;
		case "mysql": return `conn ${t}`;
		default: return `${e} ${t}`;
	}
}
function wp({ connection: e, session: t }) {
	let n = [
		["host", e?.host && e.port ? `${e.host}:${e.port}` : e?.host],
		["user", e?.user],
		["db", e?.database],
		["server", t?.server]
	], r = t && Cp(t);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-w-0 flex-wrap items-center gap-1.5 text-[11px]",
		"data-query-connection": "",
		children: [
			/* @__PURE__ */ (0, z.jsx)(Kn, {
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
				children: /* @__PURE__ */ (0, z.jsx)(F, {
					size: "xs",
					tone: "info",
					maxWidth: 40,
					children: r
				})
			}),
			n.map(([e, t]) => t ? /* @__PURE__ */ (0, z.jsx)("span", {
				className: "inline-flex min-w-0",
				"data-query-target": e,
				children: /* @__PURE__ */ (0, z.jsx)(F, {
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
function Tp({ batch: e, run: t }) {
	return t > 1 ? `batch ${e} run ${t}` : `batch ${e}`;
}
function Ep({ batches: e }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex min-w-0 flex-wrap gap-1",
		"data-query-batches": "",
		children: e.map((e) => /* @__PURE__ */ (0, z.jsxs)(F, {
			size: "xs",
			clickToCopy: !1,
			tone: "success",
			children: [
				Tp(e),
				" done",
				e.rowsAffected === void 0 ? "" : ` · ${e.rowsAffected} row(s)`
			]
		}, `${e.batch}:${e.run}`))
	});
}
var Dp = ["postgres"], Op = [
	{
		label: "State",
		value: (e) => e.state || e.command || "unknown"
	},
	{
		label: "Elapsed",
		value: (e) => Lf(e.elapsedMs ?? 0)
	},
	{
		label: "CPU",
		hiddenFor: Dp,
		value: (e) => Lf(e.cpuMs ?? 0)
	},
	{
		label: "Logical reads",
		hiddenFor: Dp,
		value: (e) => Ce(e.logicalReads ?? 0)
	},
	{
		label: "Reads",
		hiddenFor: Dp,
		value: (e) => Ce(e.reads ?? 0)
	},
	{
		label: "Writes",
		hiddenFor: Dp,
		value: (e) => Ce(e.writes ?? 0)
	},
	{
		label: "Memory",
		hiddenFor: Dp,
		value: (e) => I(e.memoryBytes ?? 0)
	},
	{
		label: "Wait",
		value: (e) => e.waitType ? `${e.waitType}${e.waitMs ? ` ${Lf(e.waitMs)}` : ""}` : "none",
		tone: (e) => e.waitType ? "warning" : "neutral"
	},
	{
		label: "Blocked by",
		value: (e) => String(e.blockedBy),
		tone: () => "danger",
		when: (e) => (e.blockedBy ?? 0) > 0
	}
], kp = "–", Ap = {
	green: "success",
	yellow: "warning",
	red: "danger"
}, jp = (e, t) => e === void 0 ? kp : t(e), Mp = (e) => jp(e, (e) => `${e}%`), Np = [
	{
		label: "State",
		value: (e) => e.state || "unknown"
	},
	{
		label: "Elapsed",
		value: (e) => jp(e.elapsedMs, Lf)
	},
	{
		label: "CPU",
		value: (e) => jp(e.cpuMs, Lf)
	},
	{
		label: "Memory",
		value: (e) => jp(e.memoryBytes, I)
	},
	{
		label: "Cluster",
		value: (e) => e.status ?? "unknown",
		tone: (e) => Ap[e.status ?? ""] ?? "neutral"
	},
	{
		label: "Heap %",
		value: (e) => Mp(e.heapPercent)
	},
	{
		label: "Node CPU %",
		value: (e) => Mp(e.cpuPercent)
	},
	{
		label: "Search queue",
		value: (e) => jp(e.searchQueue, Ce)
	},
	{
		label: "Rejected",
		value: (e) => Ce(e.searchRejected ?? 0),
		tone: () => "danger",
		when: (e) => (e.searchRejected ?? 0) > 0
	}
], Pp = [{
	key: "cpu",
	label: "CPU",
	hiddenFor: Dp,
	read: (e) => e.cpuMs ?? 0
}, {
	key: "logicalReads",
	label: "Logical reads",
	hiddenFor: Dp,
	read: (e) => e.logicalReads ?? 0
}], Fp = [{
	key: "heapPercent",
	label: "Heap %",
	read: (e) => e.heapPercent ?? 0
}, {
	key: "searchQueue",
	label: "Search queue",
	read: (e) => e.searchQueue ?? 0
}], Ip = (e, t) => `${e} ${t}${e === 1 ? "" : "s"}`;
function Lp(e) {
	if (e.engine === "opensearch") {
		let { rowsRead: t, totalHits: n, pages: r } = e;
		if (t === void 0) return;
		let i = r === void 0 ? "" : ` · ${Ip(r, "page")}`;
		return e.totalRelation === "gte" || !n ? { label: `${Ce(t)} rows${i}` } : {
			label: `${Ce(t)} / ${Ce(n)}${i}`,
			percent: e.percentComplete ?? Math.min(100, t / n * 100)
		};
	}
	if (!e.percentComplete) return;
	let t = e.estimatedRemainingMs ? ` · ${Lf(e.estimatedRemainingMs)} remaining` : "";
	return {
		label: `${e.percentComplete}%${t}`,
		percent: e.percentComplete
	};
}
function Rp({ progress: e }) {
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
		}) : /* @__PURE__ */ (0, z.jsx)(Wr, {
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
function zp({ samples: e, dropped: t, error: n, engine: r }) {
	let i = e[e.length - 1], a = i?.engine ?? r, o = a === "opensearch" ? Np : Op, s = a === "opensearch" ? Fp : Pp, c = i && Lp(i), l = (e) => !(a && e.hiddenFor?.includes(a)), u = `${e.length} sample${e.length === 1 ? "" : "s"}${t ? ` · ${t} older dropped` : ""}`;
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
			c && /* @__PURE__ */ (0, z.jsx)(Rp, { progress: c }),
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
					children: [/* @__PURE__ */ (0, z.jsx)("span", { children: t.label }), /* @__PURE__ */ (0, z.jsx)(tp, {
						values: e.map(t.read),
						width: 96,
						height: 22
					})]
				}, t.key))
			})
		] })]
	});
}
var Bp = {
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
function Vp({ condition: e, expression: t, decisive: n, wait: r }) {
	let { label: i, tone: a } = Bp[r.outcome];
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
			n && /* @__PURE__ */ (0, z.jsx)(F, {
				size: "xs",
				clickToCopy: !1,
				tone: a,
				children: i
			})
		]
	});
}
function Hp({ wait: e, onViewOutputs: t }) {
	let { policy: n } = e, r = Rf(n), i = Ff(e), a = e.outputs !== void 0 && !t;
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
					/* @__PURE__ */ (0, z.jsx)(F, {
						size: "xs",
						clickToCopy: !1,
						children: Lf(e.durationMs)
					}),
					e.outputs !== void 0 && t && /* @__PURE__ */ (0, z.jsx)(P, {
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
				children: [/* @__PURE__ */ (0, z.jsx)(Vp, {
					condition: "until",
					expression: n.until ?? "Service readiness",
					decisive: i === "until",
					wait: e
				}), n.failWhen && /* @__PURE__ */ (0, z.jsx)(Vp, {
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
							}), /* @__PURE__ */ (0, z.jsx)(Me, {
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
var Up = {
	passed: "success",
	failed: "danger",
	warned: "warning",
	timedout: "warning",
	running: "info"
};
function Wp(e) {
	return e.split("/").filter(Boolean).at(-1) ?? e;
}
function Gp({ rowIndex: e, line: t }) {
	return e === void 0 ? t === void 0 ? void 0 : `line ${t}` : `step #${e}`;
}
function Kp({ header: e, stepKind: t }) {
	let n = [Gp(e), e.sectionPath].filter(Boolean).join(" · "), r = e.kind === t ? void 0 : e.kind, i = qp(e);
	return !e.file && !n && !r && !e.state && !i && e.durationNs === void 0 ? null : /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "min-w-0 space-y-1",
		"data-execution-header": "",
		children: [(e.file || n) && /* @__PURE__ */ (0, z.jsx)(Jp, {
			file: e.file,
			place: n
		}), /* @__PURE__ */ (0, z.jsx)(Yp, {
			kind: r,
			state: e.state,
			window: i,
			durationNs: e.durationNs
		})]
	});
}
function qp({ startedAt: e, finishedAt: t }) {
	if (e) return t ? `${If(e)} → ${If(t)}` : `started ${If(e)}`;
}
function Jp({ file: e, place: t }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-w-0 flex-wrap items-baseline gap-x-1.5 text-xs",
		children: [
			e && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "font-medium",
				title: e,
				children: Wp(e)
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
function Yp({ kind: e, state: t, window: n, durationNs: r }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-w-0 flex-wrap items-center gap-2 text-[11px] text-muted-foreground",
		children: [
			e && /* @__PURE__ */ (0, z.jsx)(F, {
				size: "xs",
				clickToCopy: !1,
				children: e
			}),
			t && /* @__PURE__ */ (0, z.jsx)(F, {
				size: "xs",
				clickToCopy: !1,
				tone: Up[t] ?? "neutral",
				children: t
			}),
			n && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "font-mono",
				children: n
			}),
			r !== void 0 && /* @__PURE__ */ (0, z.jsx)("span", { children: sc(r) })
		]
	});
}
function Xp({ title: e, texts: t, references: n = [] }) {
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
function Zp(e, t) {
	let n = /* @__PURE__ */ new Map();
	return e.map((e) => {
		let r = t(e), i = n.get(r) ?? 0;
		return n.set(r, i + 1), {
			key: `${r}#${i}`,
			item: e
		};
	});
}
function Qp({ type: e, status: t, text: n, url: r, detail: i }) {
	return [
		e,
		t,
		n,
		r,
		i
	].join(":");
}
function $p(e) {
	return e.children?.length ? e.children.flatMap($p) : e.failed || e.timed_out ? [e] : [];
}
function em({ node: e }) {
	let t = e.children?.length ? $p(e) : [];
	return t.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)(sp, {
		name: "failed-tests",
		title: `Failed tests (${t.length})`,
		children: /* @__PURE__ */ (0, z.jsx)("ul", {
			className: "space-y-1.5",
			children: Zp(t, (e) => e.task_id ?? e.name).map(({ key: e, item: t }) => /* @__PURE__ */ (0, z.jsxs)("li", {
				className: N("space-y-0.5 rounded border px-2 py-1.5", op),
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
							children: sc(t.duration)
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
function tm({ exports: e }) {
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
						children: zf(e.value)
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
function nm(e) {
	return e.type === "alert" || e.type === "pageerror" || e.type === "response" && (e.status ?? 0) >= 400;
}
function rm({ event: e }) {
	let t = nm(e);
	return /* @__PURE__ */ (0, z.jsxs)("li", {
		className: N("space-y-0.5 rounded border px-2 py-1 text-[11px]", t ? op : "border-border"),
		"data-event-type": e.type,
		children: [
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex min-w-0 items-center gap-2",
				children: [
					/* @__PURE__ */ (0, z.jsx)(F, {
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
						className: N("min-w-0 break-words", e.type === "alert" && "font-medium"),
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
function im({ step: e, renderWait: t, fileUrl: n }) {
	let r = Sl(), i = r && e.outputs !== void 0 ? () => r("outputs") : void 0, a = (e.files ?? []).filter((e) => !Ld(e));
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		a.length > 0 && /* @__PURE__ */ (0, z.jsx)(sp, {
			name: "files",
			title: "Files",
			children: /* @__PURE__ */ (0, z.jsx)(am, {
				files: a,
				fileUrl: n
			})
		}),
		e.wait && (t ? t(e.wait) : /* @__PURE__ */ (0, z.jsx)(Hp, {
			wait: e.wait,
			...i ? { onViewOutputs: i } : {}
		})),
		e.events.length > 0 && /* @__PURE__ */ (0, z.jsx)(sp, {
			name: "events",
			title: "Events",
			children: /* @__PURE__ */ (0, z.jsx)("ul", {
				className: "space-y-1",
				children: Zp(e.events, Qp).map(({ key: e, item: t }) => /* @__PURE__ */ (0, z.jsx)(rm, { event: t }, e))
			})
		}),
		e.exports.length > 0 && /* @__PURE__ */ (0, z.jsx)(sp, {
			name: "exports",
			title: "Exports",
			children: /* @__PURE__ */ (0, z.jsx)(tm, { exports: e.exports })
		})
	] });
}
function am({ files: e, fileUrl: t }) {
	return t ? /* @__PURE__ */ (0, z.jsx)(ap, {
		files: e,
		fileUrl: t
	}) : /* @__PURE__ */ (0, z.jsx)(lm, { children: "The step attached files but the host passed no fileUrl to serve them." });
}
function om({ files: e, fileUrl: t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "min-w-0 p-density-4",
		"data-step-section": "pdf",
		children: /* @__PURE__ */ (0, z.jsx)(am, {
			files: e,
			fileUrl: t
		})
	});
}
function sm({ outputs: e }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "min-w-0 p-density-4",
		"data-step-section": "outputs",
		children: /* @__PURE__ */ (0, z.jsx)(Me, { data: e })
	});
}
function cm({ result: e }) {
	if (e.kind === "none") return null;
	if (e.kind === "invalid") return /* @__PURE__ */ (0, z.jsx)("div", {
		"data-step-source": "",
		children: /* @__PURE__ */ (0, z.jsx)(sp, {
			name: "source",
			title: "Source",
			children: /* @__PURE__ */ (0, z.jsxs)(lm, { children: ["Malformed source detail: ", e.error] })
		})
	});
	let { source: t } = e, n = /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "font-mono text-[11px] text-muted-foreground",
		title: t.file,
		children: [
			Wp(t.file),
			":",
			t.line,
			"-",
			t.endLine
		]
	});
	return /* @__PURE__ */ (0, z.jsx)("div", {
		"data-step-source": "",
		children: /* @__PURE__ */ (0, z.jsxs)(sp, {
			name: "source",
			title: "Source",
			aside: n,
			children: [t.error ? /* @__PURE__ */ (0, z.jsxs)("div", {
				className: N("rounded border px-2 py-1 text-xs", op),
				children: ["Source unavailable: ", t.error]
			}) : /* @__PURE__ */ (0, z.jsx)(Ne, {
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
function lm({ children: e }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		role: "alert",
		className: "rounded border border-red-500/60 bg-red-500/10 px-2 py-1 text-xs text-red-700 dark:text-red-400",
		children: e
	});
}
function um({ error: e }) {
	return /* @__PURE__ */ (0, z.jsxs)(lm, { children: ["Malformed step detail: ", e] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/stepSource.js
var dm = (e) => typeof e == "object" && !!e && !Array.isArray(e), fm = class extends Error {};
function pm(e, t, n, r) {
	let i = e[t];
	if (!n(i)) throw new fm(`detail.source.${t} must be ${r}`);
	return i;
}
function mm(e, t, n, r) {
	return e[t] === void 0 ? void 0 : pm(e, t, n, r);
}
var hm = (e) => typeof e == "string", gm = (e) => typeof e == "number" && Number.isFinite(e);
function _m(e) {
	if (!dm(e) || e.source === void 0) return { kind: "none" };
	let t = e.source;
	if (!dm(t)) return {
		kind: "invalid",
		error: "detail.source must be an object"
	};
	try {
		let e = {
			file: pm(t, "file", hm, "a string"),
			line: pm(t, "line", gm, "a number"),
			endLine: pm(t, "end_line", gm, "a number")
		}, n = {
			language: mm(t, "language", hm, "a string"),
			text: mm(t, "text", hm, "a string"),
			moreLines: mm(t, "more_lines", gm, "a number"),
			error: mm(t, "error", hm, "a string")
		};
		for (let [t, r] of Object.entries(n)) r !== void 0 && (e[t] = r);
		return {
			kind: "source",
			source: e
		};
	} catch (e) {
		if (e instanceof fm) return {
			kind: "invalid",
			error: e.message
		};
		throw e;
	}
}
function vm(e) {
	if (!dm(e) || !("source" in e)) return e;
	let { source: t, ...n } = e;
	return Object.keys(n).length > 0 ? n : void 0;
}
var ym = {
	yaml: "YAML",
	markdown: "Markdown",
	json: "JSON"
};
function bm(e) {
	let t = e.kind === "source" ? e.source.language : void 0;
	return t && ym[t] || "Source";
}
function xm({ file: e, line: t, endLine: n }) {
	return `${e}:${t}-${n}`;
}
function Sm(e) {
	let t = e.error ? `source unavailable: ${e.error}` : e.text ?? "", n = e.moreLines ? `\n… ${e.moreLines} more lines` : "";
	return [{
		title: `Source ${xm(e)}`,
		...e.language && !e.error ? { lang: e.language } : {},
		body: t + n
	}];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/adapterViews.js
function Cm(e) {
	return e.failed ? "failed" : e.passed ? "passed" : "pending";
}
function wm({ item: e }) {
	return /* @__PURE__ */ (0, z.jsxs)("tr", {
		className: "align-top",
		"data-checklist-item": "",
		children: [/* @__PURE__ */ (0, z.jsx)("td", {
			className: "px-2 py-1.5",
			children: /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "flex items-start gap-1.5",
				children: [/* @__PURE__ */ (0, z.jsx)(tl, {
					outcome: Cm(e),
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
function Tm(e) {
	let t = /* @__PURE__ */ new Map();
	return e.map((e) => {
		let n = e.task_id ?? `${e.name}:${e.message ?? ""}`, r = t.get(n) ?? 0;
		return t.set(n, r + 1), {
			key: `${n}#${r}`,
			item: e
		};
	});
}
function Em({ node: e }) {
	let t = e.children && e.children.length > 0 ? e.children : [e];
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "p-density-4",
		children: /* @__PURE__ */ (0, z.jsx)("div", {
			className: "overflow-hidden rounded-md border border-border/60",
			children: /* @__PURE__ */ (0, z.jsx)("table", {
				className: "w-full border-collapse text-xs",
				children: /* @__PURE__ */ (0, z.jsx)("tbody", {
					className: "divide-y divide-border/60",
					children: Tm(t).map(({ key: e, item: t }) => /* @__PURE__ */ (0, z.jsx)(wm, { item: t }, e))
				})
			})
		})
	});
}
function Dm(e) {
	if (e && typeof e == "object" && !Array.isArray(e)) {
		let t = e.cel_trace;
		if (typeof t == "string" && t.length > 0) return t;
	}
}
function Om(e, t) {
	if (t !== void 0 && (e || typeof t != "object" || !t || Array.isArray(t))) return t;
}
function km(e, t) {
	let n = /* @__PURE__ */ new Set();
	if (t.kind === "step" && t.step.outputs !== void 0 && n.add("outputs"), e.log || e.stdout || e.stderr) for (let e of ["stdout", "stderr"]) n.add(e);
	return n;
}
function Am({ node: e }) {
	if (e.passed) return null;
	let t = e.context, n = of(e.detail), r = km(e, n), i = Object.fromEntries(Object.entries(t?.cel_vars ?? {}).filter(([e]) => !r.has(e))), a = Dm(e.detail) || t?.cel_expression, o = !!a, s = Om(o, t?.expected), c = Om(o, t?.actual), l = s !== void 0 || c !== void 0;
	if (!a && Object.keys(i).length === 0 && !l) return null;
	let u = n.kind === "step" ? n.step.wait : void 0, d = u && u.outcome !== "satisfied" ? Ff(u) : "expression";
	return /* @__PURE__ */ (0, z.jsx)(Au, {
		check: a,
		checkLabel: d,
		vars: i,
		expected: s,
		actual: c
	});
}
function jm(...e) {
	let t = e.filter((e) => !!e);
	return t.filter((e, n) => !t.some((t, r) => r !== n && t.includes(e) && (t.length > e.length || r < n)));
}
function Mm({ node: e, cause: t, error: n }) {
	let r = W(), i = jm(t, e.message, n);
	if (i.length === 0) return null;
	if (!(e.failed || e.timed_out || t)) return /* @__PURE__ */ (0, z.jsx)("p", {
		className: "whitespace-pre-wrap break-words text-sm",
		children: i.join("\n")
	});
	let a = hc(r.adapters.resolveCopy(e, r));
	return /* @__PURE__ */ (0, z.jsx)(Xp, {
		title: e.timed_out ? "Step timed out" : "Step failed",
		texts: i,
		references: a
	});
}
function Nm({ command: e, cwd: t, exitCode: n }) {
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
function Pm({ query: e }) {
	return e.kind === "query" ? /* @__PURE__ */ (0, z.jsx)(hp, { query: e.query }) : e.kind === "invalid" ? /* @__PURE__ */ (0, z.jsx)(um, { error: e.error }) : null;
}
function Fm({ violation: e, workDir: t }) {
	return e.kind === "invalid" ? /* @__PURE__ */ (0, z.jsx)(um, { error: e.error }) : e.kind !== "violation" || e.violation.locations.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "min-w-0",
		"data-step-section": "locations",
		children: /* @__PURE__ */ (0, z.jsx)(Md, {
			locations: e.violation.locations,
			workDir: t
		})
	});
}
function Im({ stepDetail: e }) {
	if (e.kind !== "step") return null;
	let { view: t, form: n } = e.step;
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [t && /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "min-w-0 space-y-1",
		"data-step-section": "view",
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "text-[10px] uppercase tracking-wide text-muted-foreground",
			children: "Response"
		}), /* @__PURE__ */ (0, z.jsx)(va, { data: t })]
	}), n && /* @__PURE__ */ (0, z.jsx)(fp, { form: n })] });
}
function Lm({ stepDetail: e, renderWait: t, fileUrl: n }) {
	return e.kind === "invalid" ? /* @__PURE__ */ (0, z.jsx)(um, { error: e.error }) : e.kind === "step" ? /* @__PURE__ */ (0, z.jsx)(im, {
		step: e.step,
		...t ? { renderWait: t } : {},
		...n ? { fileUrl: n } : {}
	}) : null;
}
function Rm({ data: e }) {
	return e == null ? null : /* @__PURE__ */ (0, z.jsxs)("details", {
		className: "text-muted-foreground",
		"data-raw-detail": "",
		children: [/* @__PURE__ */ (0, z.jsx)("summary", {
			className: "cursor-pointer text-[10px] uppercase tracking-wide",
			children: "Raw detail"
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mt-1 text-foreground",
			children: /* @__PURE__ */ (0, z.jsx)(Me, { data: e })
		})]
	});
}
function zm({ node: e, renderWait: t, renderPendingPrompt: n, fileUrl: r }) {
	let i = e.context, a = of(e.detail), o = a.kind === "step" ? a.step : void 0, s = Ef(e.detail), { header: c, rest: l } = Pf(e.detail), u = i?.command ?? e.command, d = Df(_f(vm(o ? Pf(o.rest).rest : l))), f = e.waiting === !0 && n ? n(e) : null;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-4 p-density-4",
		"data-fixture-detail": "",
		children: [
			/* @__PURE__ */ (0, z.jsx)(Kp, {
				header: c,
				...o ? { stepKind: o.step.kind } : {}
			}),
			f != null && /* @__PURE__ */ (0, z.jsx)(pp, { children: f }),
			/* @__PURE__ */ (0, z.jsx)(Mm, {
				node: e,
				cause: o?.wait?.cause,
				error: c.error
			}),
			o?.step.kind === "test" && /* @__PURE__ */ (0, z.jsx)(em, { node: e }),
			/* @__PURE__ */ (0, z.jsx)(Pm, { query: s }),
			u && s.kind !== "query" && /* @__PURE__ */ (0, z.jsx)(Nm, {
				command: u,
				cwd: i?.cwd ?? e.work_dir,
				exitCode: i?.exit_code
			}),
			/* @__PURE__ */ (0, z.jsx)(Im, { stepDetail: a }),
			/* @__PURE__ */ (0, z.jsx)(Fm, {
				violation: hf(e.detail),
				workDir: e.work_dir
			}),
			/* @__PURE__ */ (0, z.jsx)(Pu, { node: e }),
			/* @__PURE__ */ (0, z.jsx)(Am, { node: e }),
			(e.failed || e.pending) && /* @__PURE__ */ (0, z.jsx)(cm, { result: _m(e.detail) }),
			/* @__PURE__ */ (0, z.jsx)(Lm, {
				stepDetail: a,
				renderWait: t,
				fileUrl: r
			}),
			/* @__PURE__ */ (0, z.jsx)(Rm, { data: d })
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/verifyReportTests.js
var Bm = "acceptance-criteria";
function Vm(e) {
	return typeof e == "number" && Number.isFinite(e) ? e : void 0;
}
function Hm(e) {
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
function Um(e) {
	let t = { name: e.name };
	e.framework !== void 0 && (t.framework = e.framework), e.task_id !== void 0 && (t.task_id = e.task_id), e.file !== void 0 && (t.file = e.file), e.line !== void 0 && (t.line = e.line), e.message !== void 0 && (t.message = e.message), e.command !== void 0 && (t.command = e.command), e.work_dir !== void 0 && (t.work_dir = e.work_dir), e.stdout !== void 0 && (t.stdout = e.stdout), e.stderr !== void 0 && (t.stderr = e.stderr);
	let n = Vm(e.duration);
	return n !== void 0 && (t.duration = n), e.passed !== void 0 && (t.passed = e.passed), e.failed !== void 0 && (t.failed = e.failed), e.warned !== void 0 && (t.warned = e.warned), e.skipped !== void 0 && (t.skipped = e.skipped), e.pending !== void 0 && (t.pending = e.pending), e.running !== void 0 && (t.running = e.running), e.timed_out !== void 0 && (t.timed_out = e.timed_out), e.progress !== void 0 && (t.progress = e.progress), e.context !== void 0 && (t.context = e.context), e.detail !== void 0 && (t.detail = e.detail), e.summary === void 0 ? e.children !== void 0 && (t.children = e.children.map(Um)) : t.summary = Hm(e.summary), t;
}
function Wm(e, t) {
	let n = {
		name: e.item || `Criterion ${t + 1}`,
		framework: "checklist",
		task_id: `${Bm}:${t}`,
		passed: e.passed === !0,
		failed: e.passed === !1,
		pending: e.passed !== !0 && e.passed !== !1,
		detail: e
	};
	return e.message !== void 0 && (n.message = e.message), n;
}
function Gm(e) {
	return e.length === 0 ? null : {
		name: "Acceptance criteria",
		framework: "checklist",
		task_id: Bm,
		children: e.map(Wm)
	};
}
function Km(e) {
	let t = (e.tests ?? []).map(Um), n = Gm(e.checklist ?? []);
	return n ? [...t, n] : t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/verification/adapters.js
function qm(e) {
	return e.framework === "checklist";
}
function Jm(e) {
	return e.failed ? "[ ]" : e.passed ? "[x]" : "[?]";
}
function Ym(e) {
	return { brief: [{
		title: "Criteria",
		body: (e.children && e.children.length > 0 ? e.children : [e]).map((e) => `- ${Jm(e)} ${e.name}${e.message ? ` — ${e.message}` : ""}`).join("\n")
	}] };
}
var Xm = {
	id: "verification-checklist",
	match: qm,
	renderDetail: ({ node: e }) => /* @__PURE__ */ (0, z.jsx)(Em, { node: e }),
	copy: ({ node: e }) => Ym(e)
};
function Zm(e) {
	return e.context !== void 0 || jf(e.detail) ? !0 : e.framework === "fixture" && (e.children?.length ?? 0) === 0;
}
function Qm(e) {
	if (e && typeof e == "object" && !Array.isArray(e)) {
		let t = e.cel_trace;
		if (typeof t == "string" && t.length > 0) return t;
	}
}
function $m(e, t) {
	if (t !== void 0 && (e || typeof t != "object" || !t || Array.isArray(t))) return t;
}
function eh(e) {
	return typeof e == "string" ? e : JSON.stringify(e, null, 2);
}
function th(e, t) {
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
function nh(e, t) {
	let n = t?.cel_expression, r = Qm(e.detail), i = !!(n || r), a = t?.cel_vars ?? {}, o = $m(i, t?.expected), s = $m(i, t?.actual), c = [
		n && `expression: ${n}`,
		r && `trace:\n${r}`,
		Object.keys(a).length > 0 && `vars: ${eh(a)}`,
		o !== void 0 && `expected: ${eh(o)}`,
		s !== void 0 && `actual: ${eh(s)}`
	].filter(Boolean);
	return c.length > 0 ? [{
		title: "Assertion",
		body: c.join("\n")
	}] : [];
}
var rh = {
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
function ih(e) {
	let t = oc(e), n = e.context?.exit_code, r = e.message ?? (n ? `exit ${n}` : void 0);
	return `${t ? rh[t] : "·"} ${e.name}${r ? ` — ${r}` : ""}`;
}
function ah(e) {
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
function oh(e) {
	let t = [...e.summary ? [ah(e.summary)] : [], ...(e.children ?? []).map(ih)];
	return t.length > 0 ? [{
		title: "Results",
		body: t.join("\n")
	}] : [];
}
function sh(e) {
	let t = e.context, n = t?.command ?? e.command, r = of(e.detail), i = _m(e.detail), a = Ef(e.detail);
	return {
		brief: [
			...a.kind === "query" ? Of(a.query) : th(e, t),
			...nh(e, t),
			...i.kind === "source" ? Sm(i.source) : [],
			...r.kind === "step" ? Uf(r.step) : [],
			...oh(e)
		],
		items: n ? [{
			label: "Copy command",
			icon: Gt,
			value: n
		}] : []
	};
}
var ch = /* @__PURE__ */ new Set([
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
function lh(e) {
	let t = e.framework ?? "";
	return t === "playwright" ? jf(e.detail) : ch.has(t);
}
var uh = {
	id: "verification-step-copy",
	match: lh,
	copy: ({ node: e }) => sh(e)
}, dh = {
	id: "verification-step-badge",
	match: (e) => e.waiting === !0 || Af(e) !== void 0,
	renderRowLeading: ({ node: e }) => /* @__PURE__ */ (0, z.jsx)(dp, { node: e })
};
function fh(e, t, n) {
	let r = {
		...t,
		name: e.name,
		...e.task_id === void 0 ? {} : { task_id: e.task_id },
		waiting: !0
	};
	return Zm(r) ? r : {
		...r,
		detail: {
			...t.detail,
			step: n
		}
	};
}
function ph(e = {}) {
	return Lc([
		Xm,
		{
			id: "verification-fixture",
			match: Zm,
			renderDetail: ({ node: t }) => /* @__PURE__ */ (0, z.jsx)(zm, {
				node: t,
				...e
			}),
			detailAttempts: ({ node: e }) => {
				let t = of(e.detail);
				if (t.kind !== "step") return [];
				let n = t.step.attempts.length - 1;
				return t.step.attempts.map((r, i) => {
					let a = r.result ? Um(r.result) : {
						name: e.name,
						message: `Attempt ${r.attempt}: execution evidence was not stored in this report.`,
						detail: { step: t.step.step }
					}, o = e.waiting === !0 && i === n;
					return i === n && e.log !== void 0 && !e.running && (a.log = e.log), {
						id: r.attempt,
						status: r.status,
						...r.durationMs === void 0 ? {} : { durationMs: r.durationMs },
						node: o ? fh(e, a, t.step.step) : a
					};
				});
			},
			detailTabs: ({ node: t }) => {
				let n = [], r = of(t.detail);
				r.kind === "step" && r.step.outputs !== void 0 && n.push({
					id: "outputs",
					label: "Outputs",
					render: () => /* @__PURE__ */ (0, z.jsx)(sm, { outputs: r.step.outputs })
				});
				let i = r.kind === "step" ? (r.step.files ?? []).filter(Ld) : [];
				i.length > 0 && n.push({
					id: "pdf",
					label: "PDF",
					render: () => /* @__PURE__ */ (0, z.jsx)(om, {
						files: i,
						...e.fileUrl ? { fileUrl: e.fileUrl } : {}
					})
				});
				let a = _m(t.detail);
				return a.kind !== "none" && n.push({
					id: "source",
					label: bm(a),
					render: () => /* @__PURE__ */ (0, z.jsx)(cm, { result: a })
				}), n;
			},
			copy: ({ node: e }) => sh(e)
		},
		uh,
		dh
	]);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/utils.js
function mh(e) {
	return e ? 1 + (e.children || []).reduce((e, t) => e + mh(t), 0) : 0;
}
function hh(e) {
	let t = (e || "").toLowerCase();
	return t.includes("run") ? Vt : t.includes("sleep") || t.includes("idle") ? f : t.includes("stop") || t.includes("halt") ? In : t.includes("zombie") || t.includes("dead") ? jn : t.includes("wait") || t.includes("block") ? o : Mn;
}
function gh(e) {
	let t = (e || "").toLowerCase();
	return t.includes("run") ? "text-green-600" : t.includes("sleep") || t.includes("idle") ? "text-amber-500" : t.includes("stop") || t.includes("halt") ? "text-orange-600" : t.includes("zombie") || t.includes("dead") ? "text-red-600" : t.includes("wait") || t.includes("block") ? "text-blue-600" : "text-muted-foreground";
}
function _h(e) {
	if (e.name) return e.name;
	if (e.command) {
		let [t] = e.command.split(/\s+/, 1);
		return t || `pid ${e.pid}`;
	}
	return `pid ${e.pid}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/test-runner/routePath.js
function vh(e) {
	let t = (e || "").toLowerCase().replace(/[^a-z0-9]+/g, "-");
	return t.startsWith("-") && (t = t.slice(1)), t.endsWith("-") && (t = t.slice(0, -1)), t || "node";
}
function yh(e, t = []) {
	let n = /* @__PURE__ */ new Map();
	for (let t of e) {
		let e = vh(t.name);
		n.set(e, (n.get(e) || 0) + 1);
	}
	let r = /* @__PURE__ */ new Map();
	return e.map((e) => {
		let i = vh(e.name), a = (r.get(i) || 0) + 1;
		r.set(i, a);
		let o = (n.get(i) || 0) > 1 ? `${i}~${a}` : i, s = [...t, o], c = {
			...e,
			route_path: s.join("/")
		};
		return e.children && (c.children = yh(e.children, s)), c;
	});
}
function bh(e, t) {
	if (!t) return null;
	for (let n of e) {
		if (n.route_path === t) return n;
		if (n.children) {
			let e = bh(n.children, t);
			if (e) return e;
		}
	}
	return null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/actions.js
var xh = "Add {source} to .gavel.yaml";
function Sh(e) {
	if (!e) return "**";
	let t = e.length;
	for (; t > 0 && e[t - 1] === "/";) --t;
	let n = e.slice(0, t);
	return n ? `${n}/**` : "**";
}
function Ch(e, t) {
	let n = e.target_path ?? "", r = /* @__PURE__ */ new Map();
	for (let i of t) if (!(e.work_dir && i.work_dir && i.work_dir !== e.work_dir)) for (let e of i.violations ?? []) {
		let t = gl(e.file, i.work_dir);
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
function wh(e, t) {
	return {
		key: "linter-disable",
		label: `Disable ${e} entirely`,
		title: xh,
		req: {
			source: e,
			work_dir: t
		},
		variant: "subtle"
	};
}
function Th(e, t) {
	let n = Sh(e.target_path), r = e.linterName ?? "", i = e.ruleName ?? "", a = r ? [] : Ch(e, t), o = new Set(a.flatMap((e) => e.workDir ? [e.workDir] : [])), s = e.work_dir || (o.size === 1 ? Array.from(o)[0] : "");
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
		wh(r, s)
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
		wh(r, s)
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
		...wh(e.linter, s),
		key: `linter-disable:${e.linter}`
	}])];
}
function Eh(e) {
	let t = (e.children ?? []).flatMap((e) => e.kind === "linter" && e.linterName ? [e.linterName] : []);
	return Array.from(new Set(t));
}
function Dh(e) {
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
	}, wh(t, r)] : [{
		key: "file-everything",
		label: "Ignore everything in this file",
		title: "Add {file} to .gavel.yaml",
		req: {
			file: n,
			work_dir: r
		}
	}, ...Eh(e).flatMap((e) => [{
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
		...wh(e, r),
		key: `linter-disable:${e}`
	}])];
}
function Oh(e) {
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
		wh(t, r)
	];
}
function kh(e) {
	let t = e.work_dir ?? "";
	return e.ruleName ? Oh(e) : e.linterName ? [wh(e.linterName, t)] : Eh(e).map((e) => ({
		...wh(e, t),
		key: `linter-disable:${e}`
	}));
}
function Ah(e, t) {
	switch (e.kind) {
		case "linter": return e.linterName ? [wh(e.linterName, e.work_dir || e.linter?.work_dir || "")] : [];
		case "lint-folder": return Th(e, t);
		case "lint-file": return Dh(e);
		case "lint-rule":
		case "lint-rule-group": return Oh(e);
		case "lint-target": return kh(e);
		case "linter-error": return [];
	}
}
function jh({ violation: e, linter: t, file: n, workDir: r }) {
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
var Mh = {
	info: 1,
	warning: 2,
	error: 3
};
function Nh(e) {
	return e.severity ?? "error";
}
function Ph(e) {
	let t = "info";
	for (let n of e ?? []) {
		let e = Nh(n);
		Mh[e] > Mh[t] && (t = e);
	}
	return t;
}
function Fh(e) {
	return e.status !== void 0;
}
function Ih(e) {
	return !e.skipped && !Fh(e) && (!!e.error || !!e.timed_out);
}
function Lh(e) {
	return e.error || "timed out";
}
function Rh(e) {
	let t = /* @__PURE__ */ new Set();
	for (let n of e) ((n.violations ?? []).length > 0 || Ih(n) || Fh(n)) && t.add(n.linter);
	return Array.from(t).sort();
}
function zh(e, t) {
	let n = {
		error: 0,
		warning: 0,
		info: 0
	};
	for (let r of e) if (Ks(r.linter, t)) for (let e of r.violations ?? []) n[Nh(e)] += 1;
	return n;
}
function Bh(e, t) {
	let n = {};
	for (let r of e) for (let e of r.violations ?? []) Ks(Nh(e), t) && (n[r.linter] = (n[r.linter] ?? 0) + 1);
	return n;
}
function Vh(e) {
	return e.reduce((e, t) => e + (t.violations ?? []).length, 0);
}
function Hh(e) {
	return e.nestedUnder && e.linterName ? e.linterName.slice(e.nestedUnder.length + 1) : e.linterName;
}
function Uh(e) {
	return e.violations ? e.violations.length : (e.children ?? []).reduce((e, t) => e + Uh(t), 0);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/ViolationSnippet.js
var Wh = /* @__PURE__ */ new WeakMap();
function Gh(e, t, n) {
	let r = Wh.get(e) ?? /* @__PURE__ */ new Map();
	Wh.set(e, r);
	let i = `${n}\u0000${t}`, a = r.get(i);
	return a || (a = e({
		file: t,
		...n ? { workDir: n } : {}
	}), r.set(i, a), a.catch(() => r.delete(i))), a;
}
function Kh(e, t, n) {
	let [r, i] = (0, R.useState)(null);
	return (0, R.useEffect)(() => {
		if (!e || !t) {
			i(null);
			return;
		}
		let r = !1;
		return i({ status: "loading" }), Gh(e, t, n).then((e) => !r && i({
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
function qh({ text: e }) {
	return e ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "mt-0.5 whitespace-pre-wrap text-sm",
		children: e
	}) : null;
}
function Jh({ violation: e, file: t, workDir: n, loadSource: r, showMessage: i = !0 }) {
	let a = e.line ?? 0, o = Kh(a > 0 ? r : void 0, t, n);
	if (!o || o.status !== "ready") return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		i && /* @__PURE__ */ (0, z.jsx)(qh, { text: e.message }),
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
	let s = o.text.split("\n"), c = Math.max(1, a - 3), l = Math.min(s.length, Math.max(a, e.end_line ?? a) + 3), u = Je(t);
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		i && /* @__PURE__ */ (0, z.jsx)(qh, { text: e.message }),
		a > s.length && /* @__PURE__ */ (0, z.jsx)("p", {
			role: "alert",
			className: "text-xs text-destructive",
			children: "Source location is outside this file."
		}),
		/* @__PURE__ */ (0, z.jsx)(Mi, {
			focalTone: Nh(e),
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
function Yh(e, t = /* @__PURE__ */ new Date()) {
	let n = e?.cache;
	if (n?.hit) return be(new Date(n.stored_at), t);
}
var Xh = "linter-rule-file";
function Zh() {
	return {
		severity: /* @__PURE__ */ new Map(),
		linter: /* @__PURE__ */ new Map()
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/ignore-menu-items.js
function Qh(e, t) {
	return t || !!e.disabledWithoutWorkDir && !e.req.work_dir;
}
function $h(e, t, n) {
	return e.map((e) => ({
		label: e.label,
		icon: Qe,
		title: e.title,
		disabled: Qh(e, n),
		onSelect: () => void t(e)
	}));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/violation-menu-items.js
function eg({ violation: e, linter: t, file: n, workDir: r, onIgnore: i, ignoreBusy: a, onOpenFile: o }) {
	let s = i ? jh({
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
		...i ? $h(s, i, !!a) : []
	];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/ProblemActions.js
function tg({ items: e, label: t = "Problem actions" }) {
	let [n, r] = (0, R.useState)(null), i = (0, R.useCallback)((e) => r(e?.closest("tr") ?? e?.parentElement ?? null), []);
	return e.length ? /* @__PURE__ */ (0, z.jsxs)("span", {
		ref: i,
		className: "shrink-0",
		onClick: (e) => e.stopPropagation(),
		onKeyDown: (e) => e.stopPropagation(),
		children: [/* @__PURE__ */ (0, z.jsx)(we, {
			menuLabel: t,
			items: e,
			trigger: /* @__PURE__ */ (0, z.jsx)(P, {
				variant: "ghost",
				size: "icon",
				className: "size-7 text-muted-foreground",
				"aria-label": t,
				children: /* @__PURE__ */ (0, z.jsx)(D, { icon: x })
			})
		}), /* @__PURE__ */ (0, z.jsx)(bn, {
			contextTarget: n,
			menuLabel: t,
			menuItems: e
		})]
	}) : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/ProblemRow.js
function ng({ message: e, severity: t, metadata: n, location: r, actions: i, children: a, expanded: o, onExpandedChange: s }) {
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
						icon: u ? Oe : it,
						className: "shrink-0 text-muted-foreground"
					}),
					/* @__PURE__ */ (0, z.jsx)(nl, { severity: t }),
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
			}), /* @__PURE__ */ (0, z.jsx)(tg, { items: i })]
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
function rg({ actions: e, onIgnore: t, busy: n, align: r = "left" }) {
	return /* @__PURE__ */ (0, z.jsx)(we, {
		label: "Actions",
		variant: "ghost",
		align: r,
		menuLabel: "Finding actions",
		items: $h(e, t, n)
	});
}
function ig({ actions: e, onIgnore: t, busy: n, label: r }) {
	let [i, a] = (0, R.useState)(null), o = (0, R.useCallback)((e) => a(e?.parentElement ?? null), []);
	if (e.length === 0) return null;
	let s = $h(e, t, n), c = `Ignore options for ${r}`;
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		ref: o,
		className: "flex shrink-0 opacity-0 focus-within:opacity-100 [:hover>&]:opacity-100 [[aria-selected=true]>div>&]:opacity-100",
		onClick: (e) => e.stopPropagation(),
		onKeyDown: (e) => e.stopPropagation(),
		"data-lint-row-menu": "",
		children: [/* @__PURE__ */ (0, z.jsx)(we, {
			items: s,
			align: "right",
			menuLabel: c,
			trigger: /* @__PURE__ */ (0, z.jsx)(P, {
				type: "button",
				variant: "ghost",
				size: "icon",
				className: "h-5 w-5 text-muted-foreground",
				"aria-label": c,
				title: "Ignore options",
				children: /* @__PURE__ */ (0, z.jsx)(D, { icon: x })
			})
		}), /* @__PURE__ */ (0, z.jsx)(bn, {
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
function ag({ children: e, className: t }) {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: N("break-all font-mono text-sm", t),
		children: e
	});
}
function og({ children: e, tone: t }) {
	return /* @__PURE__ */ (0, z.jsx)("pre", {
		className: N("max-h-80 overflow-auto whitespace-pre-wrap break-words rounded bg-muted p-3 font-mono text-xs", t === "error" && "bg-red-500/10 text-red-700 dark:text-red-300"),
		children: e
	});
}
function sg({ violation: e, file: t, workDir: n, loadSource: r, onOpenFile: i, entityHref: a, showFile: o, showMessage: s = !0 }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-2",
		"data-lint-violation-detail": "",
		children: [
			o && /* @__PURE__ */ (0, z.jsx)("p", {
				className: "break-all font-mono text-xs text-muted-foreground",
				children: Cd(e, !0)
			}),
			/* @__PURE__ */ (0, z.jsx)(Jh, {
				violation: e,
				file: t,
				workDir: n,
				loadSource: r,
				showMessage: s
			}),
			wd(e) && /* @__PURE__ */ (0, z.jsx)(Md, {
				className: "mt-1",
				locations: e.locations,
				workDir: n,
				onOpenFile: i,
				entityHref: a
			})
		]
	});
}
function cg(e) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		"data-lint-violation": "",
		children: /* @__PURE__ */ (0, z.jsx)(ng, {
			...e.expanded === void 0 ? {} : { expanded: e.expanded },
			...e.onExpandedChange ? { onExpandedChange: e.onExpandedChange } : {},
			message: e.violation.message ?? "",
			severity: Nh(e.violation),
			metadata: `${e.linter} ${e.violation.rule?.method ?? ""}`,
			location: Cd(e.violation, !!e.showFile),
			actions: eg(e),
			children: /* @__PURE__ */ (0, z.jsx)(sg, {
				...e,
				showMessage: !1
			})
		})
	});
}
function lg(e) {
	return e === "" ? "''" : /^[A-Za-z0-9_./:=@%+,-]+$/.test(e) ? e : `'${e.replace(/'/g, "'\\''")}'`;
}
function ug(e) {
	return e.command ? [e.command, ...e.args ?? []].map(lg).join(" ") : "";
}
function dg(e) {
	return e.status === "pending" ? ["pending", "text-muted-foreground"] : e.status === "running" ? ["running", "text-blue-600 dark:text-blue-400"] : e.skipped ? ["skipped", "text-muted-foreground"] : e.timed_out ? ["timed out", "text-amber-600 dark:text-amber-400"] : Ih(e) ? ["failed", "text-red-600 dark:text-red-400"] : ["ran", "text-emerald-600 dark:text-emerald-400"];
}
function fg({ result: e }) {
	let [t, n] = dg(e), r = (e.violations ?? []).length, i = Yh(e);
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
				children: sc(e.duration)
			}) : null
		]
	});
}
function pg({ label: e, value: t }) {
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
			/* @__PURE__ */ (0, z.jsx)(nn, {
				value: t,
				label: `Copy ${e}`
			})
		]
	});
}
function mg({ result: e }) {
	return !e.run_id && !e.session_id ? null : /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-0.5",
		children: [e.run_id && /* @__PURE__ */ (0, z.jsx)(pg, {
			label: "run id",
			value: e.run_id
		}), e.session_id && /* @__PURE__ */ (0, z.jsx)(pg, {
			label: "session id",
			value: e.session_id
		})]
	});
}
function hg({ result: e, workDir: t }) {
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)(Y, {
		title: "Status",
		children: [/* @__PURE__ */ (0, z.jsx)(fg, { result: e }), /* @__PURE__ */ (0, z.jsx)(mg, { result: e })]
	}), e.command && /* @__PURE__ */ (0, z.jsxs)(Y, {
		title: "Command",
		children: [/* @__PURE__ */ (0, z.jsx)(og, { children: ug(e) }), t && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "font-mono text-xs text-muted-foreground",
			children: ["cwd: ", t]
		})]
	})] });
}
function gg({ node: e, renderRun: t }) {
	let n = e.linter, r = e.work_dir ?? n?.work_dir ?? "", i = n && t?.(n);
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		n && /* @__PURE__ */ (0, z.jsx)(hg, {
			result: n,
			workDir: r
		}),
		i && /* @__PURE__ */ (0, z.jsx)(Y, {
			title: "Run",
			children: i
		}),
		n?.error && /* @__PURE__ */ (0, z.jsx)(Y, {
			title: "Error",
			children: /* @__PURE__ */ (0, z.jsx)(og, {
				tone: "error",
				children: n.error
			})
		}),
		n?.raw_output && /* @__PURE__ */ (0, z.jsx)(Y, {
			title: "Raw output",
			children: /* @__PURE__ */ (0, z.jsx)(og, { children: n.raw_output })
		})
	] });
}
function _g({ node: e }) {
	let t = e.linter;
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		/* @__PURE__ */ (0, z.jsx)(Y, {
			title: "Error",
			children: /* @__PURE__ */ (0, z.jsx)(og, {
				tone: "error",
				children: e.message
			})
		}),
		t && /* @__PURE__ */ (0, z.jsx)(hg, {
			result: t,
			workDir: t.work_dir ?? ""
		}),
		t?.raw_output && /* @__PURE__ */ (0, z.jsx)(Y, {
			title: "Raw output",
			children: /* @__PURE__ */ (0, z.jsx)(og, { children: t.raw_output })
		})
	] });
}
function vg({ node: e, results: t }) {
	let n = e.ruleName ? [] : Ch(e, t).filter((t) => !e.linterName || t.linter === e.linterName);
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)(Y, {
		title: "Folder",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center gap-2",
			children: [/* @__PURE__ */ (0, z.jsx)(ag, { children: e.file || e.name }), e.target_path !== void 0 && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "text-xs text-muted-foreground",
				children: Sh(e.target_path)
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
				/* @__PURE__ */ (0, z.jsx)(ag, { children: e.linterName })
			] }), /* @__PURE__ */ (0, z.jsxs)("div", { children: [
				/* @__PURE__ */ (0, z.jsx)("span", {
					className: "text-muted-foreground",
					children: "Rule:"
				}),
				" ",
				/* @__PURE__ */ (0, z.jsx)(ag, { children: e.ruleName })
			] })]
		})
	}) : /* @__PURE__ */ (0, z.jsx)(Y, {
		title: "Linters",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "space-y-1",
			children: [n.map(({ linter: e, count: t }) => /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex items-center justify-between text-sm",
				children: [/* @__PURE__ */ (0, z.jsx)(ag, { children: e }), /* @__PURE__ */ (0, z.jsxs)("span", {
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
function yg({ node: e, ...t }) {
	let n = e.violations ?? [];
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)(Y, {
		title: "File",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center gap-2",
			children: [/* @__PURE__ */ (0, z.jsx)(ag, { children: e.file }), n.length > 0 && /* @__PURE__ */ (0, z.jsxs)("span", {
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
			children: n.map((n, r) => /* @__PURE__ */ (0, z.jsx)(cg, {
				violation: n,
				linter: e.linterName ?? "",
				file: e.target_path || e.file || "",
				workDir: e.work_dir ?? "",
				...t
			}, r))
		})
	})] });
}
function bg({ node: e, ...t }) {
	let n = e.violations ?? [], r = e.linterName ?? "", i = e.work_dir ?? "";
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		/* @__PURE__ */ (0, z.jsxs)(Y, {
			title: "Rule",
			children: [/* @__PURE__ */ (0, z.jsx)(ag, { children: e.ruleName }), /* @__PURE__ */ (0, z.jsxs)("span", {
				className: "ml-2 text-xs text-muted-foreground",
				children: [
					"(",
					Uh(e),
					" violations)"
				]
			})]
		}),
		e.file && /* @__PURE__ */ (0, z.jsx)(Y, {
			title: "File",
			children: /* @__PURE__ */ (0, z.jsx)(ag, { children: e.file })
		}),
		n.length > 0 && /* @__PURE__ */ (0, z.jsx)(Y, {
			title: "Violations",
			children: /* @__PURE__ */ (0, z.jsx)("div", {
				className: "space-y-2",
				children: n.map((n, a) => /* @__PURE__ */ (0, z.jsx)(cg, {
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
var xg = {
	entity: "Entity kind",
	url: "Host",
	other: "Target"
};
function Sg({ node: e, ...t }) {
	let n = e.violations ?? [];
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)(Y, {
		title: xg[e.targetKind ?? "other"],
		children: [/* @__PURE__ */ (0, z.jsx)(ag, { children: e.name }), /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "ml-2 text-xs text-muted-foreground",
			children: [
				"(",
				Uh(e),
				" violations)"
			]
		})]
	}), n.length > 0 && /* @__PURE__ */ (0, z.jsx)(Y, {
		title: "Violations",
		children: /* @__PURE__ */ (0, z.jsx)("div", {
			className: "space-y-2",
			children: n.map((n, r) => /* @__PURE__ */ (0, z.jsx)(cg, {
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
var Cg = {
	linter: "Linter",
	"lint-folder": "Folder",
	"lint-file": "File",
	"lint-rule": "Rule",
	"lint-rule-group": "Rule",
	"lint-target": "Target",
	"linter-error": "Linter error"
};
function wg({ node: e, actions: t, onIgnore: n, ignoreBusy: r }) {
	let i = e.kind === "linter-error" ? 0 : Uh(e);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-w-0 items-center gap-2 border-b border-border px-density-4 py-density-2",
		"data-detail-header": "",
		children: [
			e.kind === "linter" ? /* @__PURE__ */ (0, z.jsx)(rl, {
				tool: Hh(e),
				className: "text-lg"
			}) : e.kind === "linter-error" ? /* @__PURE__ */ (0, z.jsx)(nl, {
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
				children: Cg[e.kind]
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
				children: /* @__PURE__ */ (0, z.jsx)(rg, {
					actions: t,
					onIgnore: n,
					busy: !!r,
					align: "right"
				})
			})
		]
	});
}
function Tg({ node: e, results: t, onIgnore: n, ignoreBusy: r, onOpenFile: i, loadSource: a, entityHref: o, renderRun: s }) {
	if (!e) return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex h-full items-center justify-center text-sm text-muted-foreground",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "text-center",
			children: [/* @__PURE__ */ (0, z.jsx)(D, {
				icon: rr,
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
		children: [/* @__PURE__ */ (0, z.jsx)(wg, {
			node: e,
			actions: Ah(e, t),
			onIgnore: n,
			ignoreBusy: r
		}), /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "min-h-0 flex-1 space-y-4 overflow-y-auto p-density-4",
			children: [
				e.kind === "linter" && /* @__PURE__ */ (0, z.jsx)(gg, {
					node: e,
					renderRun: s
				}),
				e.kind === "linter-error" && /* @__PURE__ */ (0, z.jsx)(_g, { node: e }),
				e.kind === "lint-folder" && /* @__PURE__ */ (0, z.jsx)(vg, {
					node: e,
					results: t
				}),
				e.kind === "lint-file" && /* @__PURE__ */ (0, z.jsx)(yg, {
					node: e,
					...c
				}),
				(e.kind === "lint-rule" || e.kind === "lint-rule-group") && /* @__PURE__ */ (0, z.jsx)(bg, {
					node: e,
					...c
				}),
				e.kind === "lint-target" && /* @__PURE__ */ (0, z.jsx)(Sg, {
					node: e,
					...c
				})
			]
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/grouping.js
var Eg = "(no rule)", Dg = 5;
function Og(e) {
	return e.rule?.method || Eg;
}
function kg(e) {
	return e.slice().sort((e, t) => (e.line ?? 0) - (t.line ?? 0));
}
function Ag(e) {
	let t = e.indexOf("\n");
	return t === -1 ? e : e.slice(0, t);
}
function jg(e, t) {
	let n = /* @__PURE__ */ new Map();
	for (let r of e) {
		let e = n.get(t(r));
		e ? e.push(r) : n.set(t(r), [r]);
	}
	return n;
}
function Mg(e) {
	return Array.from(e.keys()).sort();
}
function Ng(e, t) {
	let n = e.filter((e) => Ks(e.linter, t.linter)), r = new Set(n.flatMap((e) => e.work_dir ? [hl(e.work_dir)] : [])).size > 1, i = [];
	for (let e of n) for (let n of e.violations ?? []) {
		if (!Ks(Nh(n), t.severity)) continue;
		let a = gl(n.file, e.work_dir), o = yl(a, e.work_dir, r);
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
function Pg(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) t.has(n.linter) || t.set(n.linter, n);
	return t;
}
function Fg() {
	return {
		name: "",
		path: void 0,
		rawPath: "",
		folders: /* @__PURE__ */ new Map(),
		leaves: /* @__PURE__ */ new Map()
	};
}
function Ig(e, t, n, r) {
	let i = _l(t), a = _l(n);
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
function Lg(e, t, n) {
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
function Rg(e) {
	let t = new Set(e.flatMap((e) => e.work_dir ? [e.work_dir] : []));
	return t.size === 1 ? Array.from(t)[0] : void 0;
}
function zg(e) {
	let t = Ph(e.violations) !== "info";
	return {
		name: e.name,
		kind: e.kind,
		file: e.file,
		target_path: e.rawFile,
		work_dir: e.workDir,
		linterName: e.linterName,
		violations: kg(e.violations),
		failed: t,
		passed: !t,
		skipped: !1
	};
}
function Bg(e, t, n) {
	return {
		...Lg(e, "linter", n),
		linter: t,
		linterName: e
	};
}
var Vg = {
	entity: 0,
	url: 1,
	other: 2
};
function Hg(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) {
		if (n.file) continue;
		let e = Sd(n.v), r = `${e.kind}\u0000${e.name}`, i = t.get(r);
		i ? i.flats.push(n) : t.set(r, {
			group: e,
			flats: [n]
		});
	}
	return Array.from(t.values()).sort((e, t) => Vg[e.group.kind] - Vg[t.group.kind] || e.group.name.localeCompare(t.group.name));
}
function Ug(e, t, n) {
	return Hg(e).map(({ group: e, flats: r }) => ({
		...zg({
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
function Wg(e) {
	let t = Lh(e);
	return {
		name: Ag(t),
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
function Gg(e, t, n) {
	let r = Mg(e.folders).map((r) => {
		let i = e.folders.get(r), a = Lg(i.name, "lint-folder", Gg(i, t, n));
		return {
			...a,
			file: i.path,
			target_path: i.rawPath,
			linterName: t,
			...n ? { ruleName: n } : {},
			work_dir: Rg(a.children)
		};
	}), i = Mg(e.leaves).map((r) => {
		let i = e.leaves.get(r), a = zg({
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
function Kg(e, t) {
	let n = Mg(e.folders).map((n) => {
		let r = e.folders.get(n), i = Lg(r.name, "lint-folder", Kg(r, t));
		return {
			...i,
			file: r.path,
			target_path: r.rawPath,
			work_dir: Rg(i.children)
		};
	}), r = Mg(e.leaves).map((n) => {
		let r = e.leaves.get(n), i = e.path ? `${e.path}/${n}` : n, a = Mg(r).map((e) => {
			let { workDir: n, rules: a } = r.get(e), o = Mg(a).map((t) => {
				let r = a.get(t);
				return {
					...zg({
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
				...Bg(e, t.get(e), o),
				file: i,
				target_path: o[0]?.target_path,
				work_dir: n
			};
		});
		return {
			...Lg(n, "lint-file", a),
			file: i,
			target_path: a[0]?.target_path,
			work_dir: Rg(a)
		};
	});
	return [...n, ...r];
}
function qg(e) {
	let t = Fg();
	for (let n of e) n.file && Ig(t, n.file, n.rawFile ?? n.file, () => ({
		rawFile: n.rawFile ?? n.file,
		workDir: n.workDir,
		violations: []
	})).violations.push(n.v);
	return t;
}
function Jg(e, t) {
	let n = Pg(e), r = jg(Ng(e, t), (e) => e.linter);
	return Array.from(r.keys()).sort().map((e) => {
		let t = jg(r.get(e), (e) => Og(e.v)), i = Array.from(t.keys()).sort().map((r) => {
			let i = t.get(r), a = [...Gg(qg(i), e, r), ...Ug(i, e, r)];
			return {
				...Lg(r, "lint-rule-group", a),
				linterName: e,
				ruleName: r,
				work_dir: Rg(a) ?? n.get(e)?.work_dir
			};
		});
		return Bg(e, n.get(e), i);
	});
}
function Yg(e, t) {
	let n = Pg(e), r = jg(Ng(e, t), (e) => e.linter);
	return Array.from(r.keys()).sort().map((e) => {
		let t = r.get(e);
		return Bg(e, n.get(e), [...Gg(qg(t), e), ...Ug(t, e)]);
	});
}
function Xg(e, t) {
	let n = Pg(e), r = Ng(e, t), i = Fg();
	for (let e of r) {
		if (!e.file) continue;
		let t = Ig(i, e.file, e.rawFile ?? e.file, () => /* @__PURE__ */ new Map()), n = t.get(e.linter);
		n || (n = {
			workDir: e.workDir,
			rules: /* @__PURE__ */ new Map()
		}, t.set(e.linter, n));
		let r = Og(e.v);
		n.rules.set(r, [...n.rules.get(r) ?? [], e.v]);
	}
	let a = Hg(r).map(({ group: e, flats: t }) => {
		let r = jg(t, (e) => e.linter), i = Mg(r).map((e) => {
			let t = jg(r.get(e), (e) => Og(e.v)), i = n.get(e)?.work_dir, a = Mg(t).map((n) => ({
				...zg({
					name: n,
					kind: "lint-rule",
					linterName: e,
					violations: t.get(n).map((e) => e.v),
					workDir: i
				}),
				ruleName: n
			}));
			return {
				...Bg(e, n.get(e), a),
				work_dir: i
			};
		});
		return {
			...Lg(e.name, "lint-target", i),
			targetKind: e.kind,
			work_dir: Rg(i)
		};
	});
	return [...Kg(i, n), ...a];
}
function Zg(e, t) {
	if (t.length > 1) return `${e} (${t.length})`;
	let n = t[0];
	return n?.line ? n.column ? `${e}:${n.line}:${n.column}` : `${e}:${n.line}` : e;
}
function Qg(e) {
	if (e.file) return `file\u0000${e.file}`;
	let t = Sd(e.v);
	return `${t.kind}\u0000${t.name}`;
}
function $g(e, t, n) {
	let r = n[0], i = n.map((e) => e.v);
	if (!r.file) {
		let n = Sd(r.v);
		return {
			...zg({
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
		...zg({
			name: Zg(r.file, i),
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
function e_(e, t, n) {
	let r = jg(n, Qg), i = Array.from(r.keys()), a = i.slice(0, Dg).map((n) => $g(e, t, r.get(n))), o = i.length - a.length;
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
		...Lg(s ? `${e} (${n.length}) — ${s}` : `${e} (${n.length})`, "lint-rule-group", a),
		linterName: t,
		ruleName: e
	};
}
function t_(e, t) {
	let n = Pg(e), r = jg(Ng(e, t), (e) => e.linter), i = e.filter((e) => Ks(e.linter, t.linter)), a = new Map(i.filter((e) => e.skipped).map((e) => [e.linter, e.error || "skipped"]));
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
		let i = jg(t, (e) => Og(e.v)), o = Array.from(i.keys()).sort((e, t) => i.get(t).length - i.get(e).length || e.localeCompare(t));
		return Bg(e, n.get(e), o.map((t) => e_(t, e, i.get(t))));
	});
}
function n_(e, t, n) {
	let r = jg(t.filter((e) => Ih(e) && Ks(e.linter, n.linter)), (e) => e.linter);
	if (r.size === 0) return e;
	let i = new Map(e.filter((e) => e.kind === "linter").map((e) => [e.name, e]));
	for (let [e, t] of r) {
		let n = t.map(Wg), r = i.get(e);
		i.set(e, r ? {
			...r,
			children: [...n, ...r.children ?? []],
			failed: !0,
			passed: !1
		} : Bg(e, t[0], n));
	}
	return [...e.filter((e) => e.kind !== "linter"), ...Mg(i).map((e) => i.get(e))];
}
function r_(e, t = /* @__PURE__ */ new Set()) {
	for (let n of e) n.kind === "linter" && n.linterName && t.add(n.linterName), r_(n.children ?? [], t);
	return t;
}
function i_(e, t, n) {
	let r = r_(e), i = /* @__PURE__ */ new Map();
	for (let e of t) Fh(e) && Ks(e.linter, n.linter) && !r.has(e.linter) && i.set(e.linter, e);
	let a = (e) => e.map((e) => {
		let t = e.children ? a(e.children) : void 0, n = e.kind === "linter" && e.linter !== void 0 && Fh(e.linter);
		return {
			...e,
			...t ? { children: t } : {},
			...n ? { passed: !1 } : {}
		};
	});
	if (i.size === 0) return a(e);
	let o = Array.from(i.values()).map((e) => Bg(e.linter, e, [])), s = new Map([...e.filter((e) => e.kind === "linter"), ...o].map((e) => [e.name, e]));
	return a([...e.filter((e) => e.kind !== "linter"), ...Mg(s).map((e) => s.get(e))]);
}
var a_ = [
	"running",
	"pending",
	"failed",
	"findings",
	"passed"
];
function o_(e) {
	let t = e.linter?.status === "running" ? "running" : e.linter?.status === "pending" ? "pending" : e.children?.some((e) => e.kind === "linter-error") ? "failed" : Uh(e) > 0 ? "findings" : "passed", n = (e.children ?? []).filter((e) => e.kind === "linter").map(o_);
	return Math.min(a_.indexOf(t), ...n);
}
function s_(e) {
	return e.map((e) => ({
		node: e,
		bucket: o_(e)
	})).sort((e, t) => e.bucket - t.bucket || (e.node.name < t.node.name ? -1 : +(e.node.name > t.node.name))).map(({ node: e }) => e);
}
function c_(e, t, n) {
	let r = Pg(t.filter((e) => Ks(e.linter, n.linter))), i = (e) => {
		for (let t = e.lastIndexOf("/"); t > 0; t = e.lastIndexOf("/", t - 1)) if (r.has(e.slice(0, t))) return e.slice(0, t);
	}, a = new Map(e.filter((e) => e.kind === "linter").map((e) => [e.name, e])), o = jg(Array.from(r.keys()).filter((e) => i(e) !== void 0), (e) => i(e));
	if (o.size === 0) return e;
	let s = (e, t) => {
		let n = a.get(e) ?? Bg(e, r.get(e), []), i = (o.get(e) ?? []).map((t) => s(t, e)), c = t ? {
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
				...s_(i),
				...l.filter((e) => e.kind !== "linter-error")
			],
			failed: u,
			passed: n.passed && !u && i.every((e) => e.passed || e.skipped)
		};
	}, c = /* @__PURE__ */ new Set([...a.keys(), ...o.keys()]);
	return [...e.filter((e) => e.kind !== "linter"), ...Array.from(c).filter((e) => i(e) === void 0).map((e) => s(e))];
}
function l_(e, t) {
	let n = e.trim(), r = t.trim();
	return n && r ? `${n.replace(/\/+$/, "")}/${r.replace(/^\/+/, "")}` : n || r;
}
function u_(e, t) {
	return e.map((e) => {
		if (!e.children || e.children.length === 0) return e;
		let n = u_(e.children, t);
		if (n.length === 1 && e.kind === t) {
			let [t] = n;
			return {
				...t,
				name: l_(e.name, t.name)
			};
		}
		return {
			...e,
			children: n
		};
	});
}
function d_(e, t = []) {
	let n = e.map((e) => vh(e.name)), r = jg(n, (e) => e), i = /* @__PURE__ */ new Map();
	return e.map((e, a) => {
		let o = n[a], s = (i.get(o) ?? 0) + 1;
		i.set(o, s);
		let c = r.get(o).length > 1 ? `${o}~${s}` : o, l = [...t, c], { children: u, ...d } = e;
		return {
			...d,
			route_path: l.join("/"),
			...u ? { children: d_(u, l) } : {}
		};
	});
}
var f_ = {
	"linter-rule-file": Jg,
	"linter-file": Yg,
	"file-linter-rule": Xg,
	summary: t_
};
function p_({ results: e, grouping: t, filters: n }) {
	let r = i_(n_(f_[t](e, n), e, n), e, n), i = t === "file-linter-rule" ? r : s_(c_(r, e, n));
	return d_(t === "summary" ? i : u_(i, "lint-folder"));
}
function m_(e, t) {
	if (!t) return null;
	for (let n of e) {
		if (n.route_path === t) return n;
		let e = n.children ? m_(n.children, t) : null;
		if (e) return e;
	}
	return null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/use-problem-expansion.js
function h_(e) {
	let [t, n] = (0, R.useState)([]);
	return (0, R.useEffect)(() => {
		n((t) => {
			let n = t.filter((t) => e.includes(t));
			return n.length === t.length ? t : n;
		});
	}, [e]), [t, n];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/diagnostics/diagnostic-identity.js
function g_(e) {
	let t = /* @__PURE__ */ new Map();
	return e.map((e) => {
		let n = JSON.stringify(e), r = t.get(n) ?? 0;
		return t.set(n, r + 1), `${n}:${r}`;
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/LintTable.js
var __ = {
	error: 0,
	warning: 1,
	info: 2
};
function v_(e, t) {
	let n = Ng(e, {
		severity: /* @__PURE__ */ new Map(),
		linter: /* @__PURE__ */ new Map()
	}), r = g_(n.map((e) => [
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
		severity: Nh(e.v),
		linter: e.linter,
		rule: e.v.rule?.method ?? "",
		location: e.file ? `${e.file}${e.v.line ? `:${e.v.line}` : ""}` : Cd(e.v, !0),
		message: e.v.message ?? "",
		flat: e
	})).filter(({ flat: e }) => Ks(e.linter, t.linter) && Ks(Nh(e.v), t.severity));
}
var y_ = [
	{
		key: "severity",
		label: "Severity",
		sortable: !0,
		sortValue: (e) => __[e],
		shrink: !0,
		render: (e) => /* @__PURE__ */ (0, z.jsx)("span", {
			className: "inline-flex items-center gap-1",
			children: /* @__PURE__ */ (0, z.jsx)(nl, { severity: e })
		})
	},
	{
		key: "linter",
		label: "Linter",
		sortable: !0,
		shrink: !0,
		render: (e) => /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "inline-flex items-center gap-1",
			children: [/* @__PURE__ */ (0, z.jsx)(rl, { tool: e }), Zc(e)?.label ?? e]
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
function b_({ results: e, filters: t, className: n, ...r }) {
	let { ref: i, wider: a } = u(640), o = (0, R.useMemo)(() => [...y_, {
		key: "actions",
		label: "",
		shrink: !0,
		render: (e, t) => /* @__PURE__ */ (0, z.jsx)(tg, { items: eg({
			violation: t.flat.v,
			linter: t.flat.linter,
			file: t.flat.rawFile ?? "",
			workDir: t.flat.workDir ?? "",
			...r
		}) })
	}], [r]), [s, c] = h_((0, R.useMemo)(() => v_(e, {
		severity: /* @__PURE__ */ new Map(),
		linter: /* @__PURE__ */ new Map()
	}).map((e) => e.id), [e])), l = (0, R.useMemo)(() => v_(e, t), [e, t]);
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
			renderExpandedRow: ({ flat: e }) => /* @__PURE__ */ (0, z.jsx)(sg, {
				violation: e.v,
				linter: e.linter,
				file: e.rawFile ?? "",
				workDir: e.workDir ?? "",
				...r
			}),
			...n ? { className: n } : {}
		}) : /* @__PURE__ */ (0, z.jsx)("div", { children: l.slice().sort((e, t) => __[e.severity] - __[t.severity]).map(({ id: e, flat: t }) => /* @__PURE__ */ (0, z.jsx)(cg, {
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
function x_(e, t) {
	let n = Ng(e, t), r = g_(n.map((e) => [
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
function S_(e) {
	let { line: t, column: n } = e.v;
	return t ? n ? `:${t}:${n}` : `:${t}` : "";
}
function C_({ file: e }) {
	let t = e.lastIndexOf("/") + 1;
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [t > 0 && /* @__PURE__ */ (0, z.jsx)("span", {
		className: "text-muted-foreground",
		children: e.slice(0, t)
	}), /* @__PURE__ */ (0, z.jsx)("span", {
		className: "text-blue-600 dark:text-blue-400",
		children: e.slice(t)
	})] });
}
function w_({ results: e, filters: t, className: n, ...r }) {
	let [i, a] = h_((0, R.useMemo)(() => x_(e, {
		severity: /* @__PURE__ */ new Map(),
		linter: /* @__PURE__ */ new Map()
	}).flatMap((e) => e.files.flatMap((e) => e.violations.map((e) => e.id))), [e])), o = (0, R.useMemo)(() => x_(e, t), [e, t]), s = (e) => a((t) => t.includes(e) ? t.filter((t) => t !== e) : [...t, e]);
	return o.length === 0 ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "p-6 text-center text-sm text-muted-foreground",
		children: "No violations match the current filters"
	}) : /* @__PURE__ */ (0, z.jsx)("ul", {
		className: N("space-y-2 p-density-3 font-mono text-xs", n),
		"data-lint-list": "",
		children: o.map((e) => /* @__PURE__ */ (0, z.jsxs)("li", {
			"data-lint-list-linter": e.linter,
			children: [/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex items-center gap-1.5",
				children: [
					/* @__PURE__ */ (0, z.jsx)(rl, { tool: e.linter }),
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "font-semibold text-foreground",
						children: Zc(e.linter)?.label ?? e.linter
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
											icon: it,
											className: N("shrink-0 text-muted-foreground transition-transform", a && "rotate-90")
										}),
										/* @__PURE__ */ (0, z.jsx)(nl, {
											severity: Nh(n.v),
											className: "shrink-0"
										}),
										/* @__PURE__ */ (0, z.jsxs)("span", {
											className: "min-w-0 truncate",
											title: e === "" ? void 0 : `${e}${S_(n)}`,
											"data-lint-location": "",
											children: [
												e !== "" && /* @__PURE__ */ (0, z.jsx)(C_, { file: e }),
												/* @__PURE__ */ (0, z.jsx)("span", {
													className: "text-muted-foreground",
													children: S_(n)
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
								children: /* @__PURE__ */ (0, z.jsx)(tg, { items: eg({
									violation: n.v,
									linter: n.linter,
									file: n.rawFile ?? "",
									workDir: n.workDir ?? "",
									...r
								}) })
							})]
						}), a && /* @__PURE__ */ (0, z.jsx)("div", {
							className: "mb-1 ml-[18px] font-sans",
							children: /* @__PURE__ */ (0, z.jsx)(sg, {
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
var T_ = [
	{
		key: "linter-rule-file",
		label: "Linter · Rule · File",
		icon: ne
	},
	{
		key: "linter-file",
		label: "Linter · File",
		icon: M
	},
	{
		key: "file-linter-rule",
		label: "File · Linter · Rule",
		icon: Ge
	},
	{
		key: "summary",
		label: "Summary",
		icon: Re
	}
], E_ = {
	autoSubmit: !1,
	compact: !1
};
function D_({ label: e, options: t, state: n, onChange: r }) {
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		"aria-label": e,
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "mb-1 text-xs font-medium text-muted-foreground",
			children: e
		}), /* @__PURE__ */ (0, z.jsx)(l.Provider, {
			value: E_,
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
function O_({ active: e, children: t }) {
	return /* @__PURE__ */ (0, z.jsx)(we, {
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
var k_ = [
	"error",
	"warning",
	"info"
];
function A_({ grouping: e, onGroupingChange: t, className: n }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		role: "group",
		"aria-label": "Group by",
		className: N("space-y-1", n),
		children: T_.map((n) => /* @__PURE__ */ (0, z.jsx)("button", {
			type: "button",
			"aria-pressed": n.key === e,
			className: N("block w-full rounded px-2 py-1 text-left text-xs hover:bg-muted", n.key === e && "bg-muted font-medium"),
			title: `Group by ${n.label}`,
			onClick: () => t(n.key),
			children: n.label
		}, n.key))
	});
}
function j_({ results: e, filters: t, onFiltersChange: n, className: r }) {
	let i = zh(e, t.linter), a = Bh(e, t.severity), o = [.../* @__PURE__ */ new Set([...Rh(e), ...t.linter.keys()])], s = t.severity.size > 0 || t.linter.size > 0, c = k_.filter((e) => i[e] > 0 || t.severity.size > 0).map((e) => ({
		value: e,
		label: Kc[e].label,
		icon: /* @__PURE__ */ (0, z.jsx)(nl, { severity: e }),
		count: i[e]
	})), l = o.map((e) => ({
		value: e,
		label: Zc(e)?.label ?? e,
		title: e,
		icon: /* @__PURE__ */ (0, z.jsx)(rl, { tool: e }),
		count: a[e] ?? 0
	}));
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("space-y-3", r),
		"data-lint-filter-facets": "",
		children: [
			/* @__PURE__ */ (0, z.jsx)(D_, {
				label: "Severity",
				options: c,
				state: t.severity,
				onChange: (e) => n({
					...t,
					severity: e
				})
			}),
			(o.length > 1 || t.linter.size > 0) && /* @__PURE__ */ (0, z.jsx)(D_, {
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
function M_(e) {
	if (e.kind === "linter") return e.children?.find((e) => e.kind === "linter-error")?.message;
}
function N_({ node: e }) {
	switch (e.kind) {
		case "linter": return e.linter?.status === "running" ? /* @__PURE__ */ (0, z.jsx)(tl, { outcome: "running" }) : e.linter?.status === "pending" ? /* @__PURE__ */ (0, z.jsx)(D, {
			icon: er,
			title: "Pending",
			className: "shrink-0 text-muted-foreground"
		}) : M_(e) === void 0 ? Zc(Hh(e)) ? /* @__PURE__ */ (0, z.jsx)(rl, { tool: Hh(e) }) : /* @__PURE__ */ (0, z.jsx)(D, {
			icon: Wn,
			className: "shrink-0 text-muted-foreground"
		}) : /* @__PURE__ */ (0, z.jsx)(nl, { severity: "error" });
		case "lint-folder": return /* @__PURE__ */ (0, z.jsx)(D, {
			icon: M,
			className: "shrink-0 text-muted-foreground"
		});
		case "lint-file": return /* @__PURE__ */ (0, z.jsx)(D, {
			icon: Ge,
			className: "shrink-0 text-muted-foreground"
		});
		case "lint-rule":
		case "lint-rule-group": return /* @__PURE__ */ (0, z.jsx)(D, {
			icon: Nt,
			className: "shrink-0 text-muted-foreground"
		});
		case "lint-target": return /* @__PURE__ */ (0, z.jsx)(D, {
			icon: e.targetKind === "entity" ? It : e.targetKind === "url" ? Ht : A,
			className: "shrink-0 text-muted-foreground"
		});
		case "linter-error": return /* @__PURE__ */ (0, z.jsx)(nl, { severity: "error" });
	}
}
function P_({ node: e, selected: t, actions: n = [], onIgnore: r, ignoreBusy: i = !1 }) {
	let a = e.kind === "linter-error" ? 0 : Uh(e), o = M_(e), s = o !== void 0, c = e.skipped ? e.message : s ? "failed to run" : void 0, l = s ? o : c, u = e.kind === "linter" ? Yh(e.linter) : void 0, d = u ? `cached · ${u.replace(/ ago$/, "")}` : e.kind === "linter" && !e.linter?.status && e.linter?.duration ? sc(e.linter.duration) : "";
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
		/* @__PURE__ */ (0, z.jsx)(N_, { node: e }),
		/* @__PURE__ */ (0, z.jsx)("span", {
			className: N("min-w-0 truncate", t ? "font-semibold" : "font-medium", e.kind === "linter-error" || s ? "text-red-600 dark:text-red-400" : "text-foreground", (e.skipped || e.kind === "linter" && e.linter?.status === "pending") && "text-muted-foreground"),
			title: e.name,
			children: e.name
		}),
		/* @__PURE__ */ (0, z.jsx)("span", { className: "flex-1" }),
		c && /* @__PURE__ */ (0, z.jsx)("span", {
			className: N("min-w-0 shrink-[100] truncate text-xs", s ? "text-red-600 dark:text-red-400" : "text-muted-foreground"),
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
		r && /* @__PURE__ */ (0, z.jsx)(ig, {
			actions: n,
			onIgnore: r,
			busy: i,
			label: e.name
		})
	] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/lint/LintResults.js
var F_ = [
	{
		id: "tree",
		label: "Tree",
		icon: ne
	},
	{
		id: "list",
		label: "List",
		icon: Xe
	},
	{
		id: "table",
		label: "Table",
		icon: sn
	}
], I_ = 640, L_ = [
	"error",
	"warning",
	"info"
];
function R_({ results: e }) {
	let t = zh(e, /* @__PURE__ */ new Map()), n = e.filter(Ih).length;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "ml-auto flex shrink-0 items-center gap-3 text-xs text-muted-foreground",
		"data-lint-summary": "",
		children: [L_.filter((e) => t[e] > 0).map((e) => /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "inline-flex items-center gap-1",
			children: [/* @__PURE__ */ (0, z.jsx)(nl, { severity: e }), /* @__PURE__ */ (0, z.jsx)("span", {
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
function z_(e, t) {
	return e.length === 0 ? "No lint results" : t.severity.size > 0 || t.linter.size > 0 ? "No violations match the current filters" : "No lint violations";
}
function B_({ results: e, grouping: t, onGroupingChange: n, filters: r, onFiltersChange: i, selected: a, onSelect: o, expandAll: s, onExpandAllChange: c, onIgnore: l, ignoreBusy: d, onOpenFile: f, loadSource: p, entityHref: m, renderRun: h, headerSlot: g, title: _, view: v = "tree", onViewChange: y, defaultSplit: b = 45, className: x }) {
	let S = (0, R.useMemo)(() => p_({
		results: e,
		grouping: t,
		filters: r
	}), [
		e,
		t,
		r
	]), C = (0, R.useMemo)(() => a ? m_(S, a) : null, [S, a]), { ref: w, wider: T } = u(I_), E = /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex flex-wrap items-center gap-2 border-b border-border bg-card px-density-4 py-density-2",
		"data-lint-filter-bar": "",
		children: [y && /* @__PURE__ */ (0, z.jsx)(st, {
			size: "sm",
			"aria-label": "View",
			value: v,
			options: F_,
			onChange: y
		}), /* @__PURE__ */ (0, z.jsxs)(O_, {
			active: r.severity.size + r.linter.size,
			children: [v === "tree" && /* @__PURE__ */ (0, z.jsx)(A_, {
				grouping: t,
				onGroupingChange: n
			}), /* @__PURE__ */ (0, z.jsx)(j_, {
				results: e,
				filters: r,
				onFiltersChange: i
			})]
		})]
	}), O = /* @__PURE__ */ (0, z.jsx)(He, {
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
			children: z_(e, r)
		}),
		renderRow: ({ node: t, selected: n }) => /* @__PURE__ */ (0, z.jsx)(P_, {
			node: t,
			selected: n,
			actions: l ? Ah(t, e) : [],
			onIgnore: l,
			ignoreBusy: d
		})
	}), k = /* @__PURE__ */ (0, z.jsx)(Tg, {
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
		className: N("flex h-full min-h-0 flex-col bg-background", x),
		"data-lint-results": "",
		children: [ee && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 border-b border-border bg-card px-density-4 py-density-2",
			"data-lint-header": "",
			children: [
				_ === void 0 ? /* @__PURE__ */ (0, z.jsxs)("h1", {
					className: "inline-flex shrink-0 items-center gap-1.5 text-base font-bold",
					children: [/* @__PURE__ */ (0, z.jsx)(D, {
						icon: rr,
						className: "text-primary"
					}), "Lint Results"]
				}) : _,
				/* @__PURE__ */ (0, z.jsx)(R_, { results: e }),
				g && /* @__PURE__ */ (0, z.jsx)("div", {
					className: "flex shrink-0 items-center gap-1",
					children: g
				})
			]
		}), v === "list" ? /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [E, /* @__PURE__ */ (0, z.jsx)("div", {
			className: "min-h-0 flex-1 overflow-y-auto",
			children: /* @__PURE__ */ (0, z.jsx)(w_, {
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
			children: /* @__PURE__ */ (0, z.jsx)(b_, {
				results: e,
				filters: r,
				onIgnore: l,
				ignoreBusy: d,
				onOpenFile: f,
				loadSource: p,
				entityHref: m
			})
		})] }) : T ? /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [E, /* @__PURE__ */ (0, z.jsx)(gn, {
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
				children: [/* @__PURE__ */ (0, z.jsx)(D, { icon: at }), "Back to results"]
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
var V_ = 80, H_ = (0, R.createContext)(void 0), U_ = [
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
				children: Y_(t._error)
			}) : null]
		})
	},
	{
		key: "response.status",
		label: "Status",
		shrink: !0,
		render: (e, t) => /* @__PURE__ */ (0, z.jsx)(G_, {
			status: Number(e ?? 0),
			entry: t
		}),
		sortValue: (e) => Number(e ?? 0),
		filterValue: (e, t) => J_(Number(e ?? 0), t)
	},
	{
		key: "time",
		label: "Time",
		align: "right",
		shrink: !0,
		render: (e, t) => t._pending ? /* @__PURE__ */ (0, z.jsx)(K_, { entry: t }) : `${Number(e ?? 0).toFixed(0)}ms`,
		sortValue: (e, t) => t._pending ? q_(t, Date.now()) : Number(e ?? 0)
	},
	{
		key: "response.bodySize",
		label: "Size",
		align: "right",
		shrink: !0,
		render: (e) => iv(Number(e ?? 0)),
		sortValue: (e) => Number(e ?? 0)
	},
	{
		key: "response.content.mimeType",
		label: "Type",
		shrink: !0
	}
];
function W_({ entries: e, search: t, emptyLabel: n = "No HTTP traffic captured", className: r, bodySource: i, menuActions: a }) {
	let o = (0, R.useMemo)(() => t === void 0 || t.trim() === "" ? e : e.filter((e) => rv(t.trim().toLowerCase(), e)), [e, t]), s = (0, R.useMemo)(() => e.filter((e) => e._pending).length, [e]), c = Bc(s > 0);
	return !e || e.length === 0 ? /* @__PURE__ */ (0, z.jsx)("div", {
		className: "p-density-6 text-center text-muted-foreground text-sm",
		children: n
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		className: `flex h-full min-h-0 flex-col ${r ?? ""}`,
		children: /* @__PURE__ */ (0, z.jsx)(H_.Provider, {
			value: c,
			children: /* @__PURE__ */ (0, z.jsx)(y, {
				data: o,
				columns: U_,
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
				renderExpandedRow: (e) => /* @__PURE__ */ (0, z.jsx)(X_, {
					entry: e,
					bodySource: i
				})
			})
		})
	});
}
function G_({ status: e, entry: t }) {
	return t._pending ? /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex items-center gap-1 text-muted-foreground",
		children: [/* @__PURE__ */ (0, z.jsx)(D, {
			icon: k,
			className: "animate-spin"
		}), "running"]
	}) : t._error ? /* @__PURE__ */ (0, z.jsx)("span", {
		className: "font-semibold text-destructive",
		children: "ERR"
	}) : /* @__PURE__ */ (0, z.jsx)("span", {
		className: av(e),
		children: String(e)
	});
}
function K_({ entry: e }) {
	let t = (0, R.useContext)(H_);
	if (t === void 0) throw Error("PendingElapsed must render inside HarPanel's clock");
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "tabular-nums",
		children: Ze(q_(e, t))
	});
}
function q_(e, t) {
	let n = Date.parse(e.startedDateTime ?? "");
	return Number.isNaN(n) ? e.time : Math.max(0, t - n);
}
function J_(e, t) {
	return t._pending ? "running" : t._error ? "ERR" : String(e);
}
function Y_(e) {
	return e.length > V_ ? `${e.slice(0, V_)}…` : e;
}
function X_({ entry: e, bodySource: t }) {
	let n = (0, R.useContext)(H_), r = Bc(!!e._pending && n === void 0);
	return /* @__PURE__ */ (0, z.jsx)(H_.Provider, {
		value: n ?? r,
		children: /* @__PURE__ */ (0, z.jsx)(Z_, {
			entry: e,
			bodySource: t
		})
	});
}
function Z_({ entry: e, bodySource: t }) {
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
			children: ["Waiting for response — in flight for ", /* @__PURE__ */ (0, z.jsx)(K_, { entry: e })]
		}),
		/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "grid grid-cols-2 gap-density-4",
			children: [/* @__PURE__ */ (0, z.jsxs)("div", { children: [/* @__PURE__ */ (0, z.jsx)($_, {
				title: "Request Headers",
				...e.request.headers ? { headers: e.request.headers } : {}
			}), (e.request.postData?.text || t?.hasBody(e, "request")) && /* @__PURE__ */ (0, z.jsx)(Q_, {
				entry: e,
				part: "request",
				text: e.request.postData?.text,
				mimeType: e.request.postData?.mimeType,
				bodySource: t
			})] }), /* @__PURE__ */ (0, z.jsx)("div", { children: /* @__PURE__ */ (0, z.jsx)($_, {
				title: "Response Headers",
				...e.response.headers ? { headers: e.response.headers } : {}
			}) })]
		}),
		(e.response.content?.text || t?.hasBody(e, "response")) && /* @__PURE__ */ (0, z.jsx)(Q_, {
			entry: e,
			part: "response",
			text: e.response.content?.text,
			mimeType: e.response.content?.mimeType,
			bodySource: t
		})
	] });
}
function Q_({ entry: e, part: t, text: n, mimeType: r, bodySource: i }) {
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
				}) : /* @__PURE__ */ (0, z.jsx)(ev, {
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
function $_({ title: e, headers: t }) {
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
function ev({ text: e, mimeType: t }) {
	if (nv(t)) {
		let t = tv(e);
		if (t !== null) return /* @__PURE__ */ (0, z.jsx)(Me, { data: t });
	}
	return /* @__PURE__ */ (0, z.jsx)("pre", {
		className: "whitespace-pre-wrap break-all",
		children: e
	});
}
function tv(e) {
	try {
		return JSON.parse(e);
	} catch {
		return null;
	}
}
function nv(e) {
	return !!e && (e.includes("json") || e.includes("javascript"));
}
function rv(e, t) {
	return [
		t.request.method,
		t.request.url,
		t.request.postData?.text,
		t.response.content?.text,
		t._error
	].some((t) => !!t && t.toLowerCase().includes(e));
}
function iv(e) {
	return e < 0 ? "" : e < 1024 ? `${e}B` : e < 1048576 ? `${(e / 1024).toFixed(1)}KB` : `${(e / 1024 / 1024).toFixed(1)}MB`;
}
function av(e) {
	return e >= 500 ? "text-red-600" : e >= 400 ? "text-amber-600" : e >= 300 ? "text-blue-600" : e >= 200 ? "text-green-600" : "text-muted-foreground";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/profile-aggregate.js
function ov(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) t.has(n.sampleType) || t.set(n.sampleType, {
		sampleType: n.sampleType,
		unit: n.unit
	});
	return [...t.values()];
}
function sv(e, t) {
	let n = e.filter((e) => e.sampleType === t), r = new Set(n.map((e) => e.unit));
	if (r.size > 1) throw Error(`sample type "${t}" has mixed units ${[...r].map((e) => `"${e}"`).join(", ")}`);
	for (let e of n) if (e.frames.length === 0) throw Error(`a "${t}" sample has no frames`);
	return n;
}
function cv(e, t) {
	let n = sv(e, t), r = /* @__PURE__ */ new Map(), i = 0;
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
function lv(e, t, n, r) {
	let i = /* @__PURE__ */ new Map();
	for (let r of sv(e, t)) {
		if (!r.frames.some((e) => e.func === n)) continue;
		let e = r.frames.map((e) => `${e.func}@${e.file}:${e.line}`).join("\n"), t = i.get(e);
		t ? t.value += r.value : i.set(e, {
			frames: r.frames,
			value: r.value
		});
	}
	return [...i.values()].sort((e, t) => t.value - e.value).slice(0, r);
}
var uv = 1e6;
function dv(e, t) {
	switch (t) {
		case "bytes": return I(e);
		case "nanoseconds":
		case "ns": return Math.abs(e) < 1e3 ? `${Ce(e)} ns` : Math.abs(e) < uv ? `${Ce(e / 1e3)} µs` : Ze(e / uv);
		case "microseconds":
		case "us": return Math.abs(e) < 1e3 ? `${Ce(e)} µs` : Ze(e / 1e3);
		case "milliseconds":
		case "ms": return Ze(e);
		case "seconds": return Ze(e, { from: "s" });
		case "count":
		case "samples":
		case "": return Ce(e);
		case "percent": return `${Ce(e)}%`;
		default: return `${Ce(e)} ${t}`;
	}
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/process-tree.js
var fv = (e, t) => Date.parse(e.row.startedAt) - Date.parse(t.row.startedAt) || e.row.pid - t.row.pid;
function pv(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) {
		if (t.has(n.key)) throw Error(`process tree key "${n.key}" appears twice`);
		t.set(n.key, {
			row: n,
			children: [],
			exited: _v(n)
		});
	}
	let n = [];
	for (let e of t.values()) {
		let r = e.row.parentKey ? t.get(e.row.parentKey) : void 0;
		(r ? r.children : n).push(e);
	}
	n.sort((e, t) => Number(!!t.row.isRoot) - Number(!!e.row.isRoot) || fv(e, t));
	let r = vv(n);
	if (r.length !== t.size) {
		let e = [...t.keys()].filter((e) => !r.some((t) => t.row.key === e));
		throw Error(`process tree has a parent cycle among keys ${e.map((e) => `"${e}"`).join(", ")}`);
	}
	for (let e of t.values()) e.children.sort(fv);
	return n;
}
function mv(e) {
	return e.flatMap((e) => {
		let t = mv(e.children);
		return e.exited && t.length === 0 ? [] : [{
			...e,
			children: t
		}];
	});
}
function hv(e) {
	return Date.parse(e.exitedAt ?? e.lastSeenAt) - Date.parse(e.startedAt);
}
function gv(e) {
	let t = new Date(e);
	if (Number.isNaN(t.getTime())) return e;
	let n = (e) => String(e).padStart(2, "0");
	return `${t.getFullYear()}-${n(t.getMonth() + 1)}-${n(t.getDate())} ${n(t.getHours())}:${n(t.getMinutes())}:${n(t.getSeconds())}`;
}
function _v(e) {
	return e.status === "exited" || !!e.exitedAt;
}
function vv(e) {
	let t = [], n = (e) => {
		t.push(e), e.children.forEach(n);
	};
	return e.forEach(n), t;
}
function yv(e) {
	return e == null ? "—" : `${e.toFixed(1)}%`;
}
function bv(e) {
	return e.flatMap((e) => e.cpuPercent == null ? [] : [e.cpuPercent]);
}
function xv(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) t.set(n.key, [...t.get(n.key) ?? [], n]);
	return new Map([...t].map(([e, t]) => [e, bv(t.sort((e, t) => e.tick - t.tick))]));
}
function Sv(e, t) {
	let n = e.filter((e) => e.key === t).sort((e, t) => e.tick - t.tick);
	return {
		cpu: bv(n),
		rss: n.map((e) => e.rssBytes)
	};
}
function Cv(e, t, n) {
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
function wv(e, t, n) {
	if (e.length < 2) return;
	let r = Math.max(...e);
	return e.map((i, a) => {
		let o = a / (e.length - 1) * t, s = r === 0 ? n : n - i / r * n;
		return `${o.toFixed(1)},${s.toFixed(1)}`;
	}).join(" ");
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/GoProfileView.js
var Tv = 20, Ev = 5;
function Dv(e) {
	return e.file ? `${e.file}${e.line ? `:${e.line}` : ""}` : "";
}
function Ov({ value: e, total: t }) {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "text-muted-foreground",
		children: t > 0 ? `${(e / t * 100).toFixed(1)}%` : "—"
	});
}
function kv({ samples: e, sampleType: t, unit: n, func: r, total: i }) {
	let a = lv(e, t, r, Ev);
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "space-y-density-2",
		"data-profile-stacks": r,
		children: a.map((e, t) => /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "rounded border border-border bg-muted/30 p-density-2",
			children: [/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "mb-1 text-[11px] text-muted-foreground",
				children: [
					dv(e.value, n),
					" ",
					/* @__PURE__ */ (0, z.jsx)(Ov, {
						value: e.value,
						total: i
					})
				]
			}), /* @__PURE__ */ (0, z.jsx)("ol", {
				className: "space-y-0.5 font-mono text-[11px] leading-4",
				children: e.frames.map((e, t) => {
					let n = Dv(e).split(/[\\/]/).at(-1);
					return /* @__PURE__ */ (0, z.jsxs)("li", {
						className: N("break-all", e.func === r ? "font-semibold text-foreground" : "text-muted-foreground"),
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
function Av({ samples: e, topN: t = Tv, className: n }) {
	let r = (0, R.useMemo)(() => ov(e), [e]), [i, a] = (0, R.useState)(null), o = r.find((e) => e.sampleType === i)?.sampleType ?? r[r.length - 1]?.sampleType, [s, c] = (0, R.useState)("flat"), [l, u] = (0, R.useState)(!1), [d, f] = (0, R.useState)(null), p = (0, R.useMemo)(() => o ? cv(e, o) : void 0, [e, o]);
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
			className: N("hover:text-foreground", s === e && "text-foreground"),
			onClick: () => c(e),
			children: t
		})
	});
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("space-y-density-2", n),
		"data-profile-top": "",
		children: [
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex flex-wrap items-center justify-between gap-density-2 text-xs text-muted-foreground",
				children: [/* @__PURE__ */ (0, z.jsxs)("span", { children: [
					"Total ",
					dv(p.total, p.unit),
					" across ",
					p.functions.length,
					" functions"
				] }), r.length > 1 && /* @__PURE__ */ (0, z.jsx)("div", {
					className: "min-w-[12rem]",
					children: /* @__PURE__ */ (0, z.jsx)(ue, {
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
										icon: n ? Oe : it,
										className: "mt-0.5 shrink-0 text-[11px]"
									}), /* @__PURE__ */ (0, z.jsxs)("span", {
										className: "min-w-0",
										children: [/* @__PURE__ */ (0, z.jsx)("span", {
											className: "block break-all font-mono text-[11px] font-semibold",
											children: t.func
										}), Dv(t) && /* @__PURE__ */ (0, z.jsx)("span", {
											className: "block break-all text-[10px] text-muted-foreground",
											children: Dv(t)
										})]
									})]
								})
							}),
							/* @__PURE__ */ (0, z.jsx)("td", {
								className: "px-2 py-1 text-right tabular-nums",
								children: dv(t.flat, p.unit)
							}),
							/* @__PURE__ */ (0, z.jsx)("td", {
								className: "px-2 py-1 text-right tabular-nums",
								children: /* @__PURE__ */ (0, z.jsx)(Ov, {
									value: t.flat,
									total: p.total
								})
							}),
							/* @__PURE__ */ (0, z.jsx)("td", {
								className: "px-2 py-1 text-right tabular-nums",
								children: dv(t.cum, p.unit)
							}),
							/* @__PURE__ */ (0, z.jsx)("td", {
								className: "px-2 py-1 text-right tabular-nums",
								children: /* @__PURE__ */ (0, z.jsx)(Ov, {
									value: t.cum,
									total: p.total
								})
							})
						]
					}), n && /* @__PURE__ */ (0, z.jsx)("tr", { children: /* @__PURE__ */ (0, z.jsx)("td", {
						colSpan: 5,
						className: "px-2 py-density-2",
						children: /* @__PURE__ */ (0, z.jsx)(kv, {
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
function jv(e) {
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
function Mv({ records: e, processKey: t, topN: n, className: r }) {
	let i = (0, R.useMemo)(() => new Set(e.map((e) => e.key)), [e]);
	if (i.size > 1 && t === void 0) throw Error(`GoProfileView got records of ${i.size} processes; pass processKey to choose one`);
	let a = (0, R.useMemo)(() => t === void 0 ? e : e.filter((e) => e.key === t), [e, t]), o = (0, R.useMemo)(() => jv(a), [a]), [s, c] = (0, R.useState)(null), l = o.find((e) => e.checkpointId === s) ?? o[o.length - 1];
	return l ? /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("space-y-density-2", r),
		"data-go-profile": l.profile,
		children: [o.length > 1 ? /* @__PURE__ */ (0, z.jsx)("div", {
			className: "max-w-md",
			children: /* @__PURE__ */ (0, z.jsx)(ue, {
				"aria-label": "Profile checkpoint",
				value: l.checkpointId,
				onChange: (e) => c(e.target.value),
				options: [...o].reverse().map((e) => ({
					value: e.checkpointId,
					label: [
						gv(e.takenAt),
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
				gv(l.takenAt),
				l.reason,
				l.source
			].filter(Boolean).join(" · ")
		}), /* @__PURE__ */ (0, z.jsx)(Av, {
			samples: l.records,
			...n === void 0 ? {} : { topN: n }
		}, l.checkpointId)]
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "text-sm text-muted-foreground",
		children: "No profile collected yet"
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/stack-checkpoints.js
function Nv(e, t) {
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
function Pv({ values: e, label: t, width: n = 64, height: r = 16, fill: i = !1, className: a }) {
	let o = wv(e, n, r);
	return o ? /* @__PURE__ */ (0, z.jsx)("svg", {
		role: "img",
		"aria-label": t,
		viewBox: `0 0 ${n} ${r}`,
		...i ? { preserveAspectRatio: "none" } : {
			width: n,
			height: r
		},
		className: N(i ? "w-full" : "shrink-0", "overflow-visible text-primary", a),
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
function Fv({ label: e, values: t, format: n, className: r }) {
	let i = Math.max(...t, 0), a = t[0];
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("rounded-lg border border-border bg-muted/50 px-2.5 py-density-2", r),
		"data-sparkline": e,
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center justify-between text-[10px] uppercase tracking-wide text-muted-foreground",
			children: [/* @__PURE__ */ (0, z.jsx)("span", { children: e }), /* @__PURE__ */ (0, z.jsx)("span", { children: t.length > 0 ? `max ${n(i)}` : "" })]
		}), t.length < 2 ? /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mt-1 text-[11px] text-muted-foreground",
			children: a === void 0 ? "No samples" : `${n(a)} (1 sample)`
		}) : /* @__PURE__ */ (0, z.jsx)(Pv, {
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
var Iv = 1024 ** 3, Lv = {
	perBar: 100,
	label: "",
	barLabel: "core",
	format: (e) => yv(e * 100)
}, Rv = {
	perBar: Iv,
	label: "",
	barLabel: "GB",
	format: (e) => I(e * Iv)
};
function zv({ row: e, memoryPercent: t }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex shrink-0 items-center gap-3",
		children: [/* @__PURE__ */ (0, z.jsx)(Vs, {
			variant: "cell",
			orientation: "vertical",
			showLabel: !1,
			icon: Zn,
			unit: Lv,
			title: `CPU for pid ${e.pid}`,
			usage: e.cpuPercent ?? void 0,
			hoverFooter: `Peak ${yv(e.peakCpuPercent)} · one bar per core`
		}), /* @__PURE__ */ (0, z.jsx)(Vs, {
			variant: "cell",
			orientation: "vertical",
			showLabel: !1,
			icon: Dn,
			unit: Rv,
			title: `RAM for pid ${e.pid}`,
			usage: e.rssBytes,
			hoverFooter: `Peak ${I(e.peakRssBytes)}${t === void 0 ? "" : ` · ${t.toFixed(1)}% of host RAM`} · one bar per GB`
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/ProcessTraceTree.js
var Bv = 2, Vv = () => {};
function Hv({ node: e, selected: t, series: n, showUsageBars: r, memoryPercent: i }) {
	let { row: a, exited: o } = e;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		"data-process-key": a.key,
		...o ? { "data-exited": "true" } : {},
		className: N("flex min-w-0 flex-1 items-center gap-1.5", r && "flex-wrap sm:flex-nowrap", o && "opacity-60"),
		title: a.command,
		children: [
			/* @__PURE__ */ (0, z.jsx)(D, {
				icon: a.isRoot ? Gn : Nn,
				className: a.isRoot ? "text-base text-blue-600" : "text-base text-muted-foreground"
			}),
			/* @__PURE__ */ (0, z.jsx)("span", {
				className: N("truncate", t ? "font-semibold text-primary" : "font-medium text-foreground"),
				children: _h({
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
				className: N("min-w-0 flex-1 truncate font-mono text-xs text-muted-foreground", r && "order-last basis-full sm:order-none sm:basis-auto"),
				title: a.command,
				"data-process-command": "",
				children: a.command
			}),
			n ? /* @__PURE__ */ (0, z.jsx)(Pv, {
				values: n,
				label: `CPU % over ${n.length} samples`
			}) : null,
			/* @__PURE__ */ (0, z.jsxs)("span", {
				className: N("inline-flex shrink-0 items-center gap-1 text-xs", gh(a.status)),
				children: [/* @__PURE__ */ (0, z.jsx)(D, { icon: hh(a.status) }), a.status]
			}),
			r ? /* @__PURE__ */ (0, z.jsx)(zv, {
				row: a,
				memoryPercent: i
			}) : o ? /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
				/* @__PURE__ */ (0, z.jsx)("span", {
					className: "shrink-0 text-xs tabular-nums text-muted-foreground",
					title: "Lifetime",
					children: Ze(hv(a))
				}),
				/* @__PURE__ */ (0, z.jsx)("span", {
					className: "shrink-0 text-xs tabular-nums text-muted-foreground",
					title: "Peak CPU",
					children: `peak ${yv(a.peakCpuPercent)}`
				}),
				/* @__PURE__ */ (0, z.jsx)("span", {
					className: "shrink-0 text-xs tabular-nums text-muted-foreground",
					title: "Peak RSS",
					children: `peak ${I(a.peakRssBytes)}`
				})
			] }) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)("span", {
				className: "shrink-0 text-xs tabular-nums text-muted-foreground",
				title: `Peak ${yv(a.peakCpuPercent)}`,
				children: yv(a.cpuPercent)
			}), /* @__PURE__ */ (0, z.jsx)("span", {
				className: "shrink-0 text-xs tabular-nums text-muted-foreground",
				title: `Peak ${I(a.peakRssBytes)}`,
				children: I(a.rssBytes)
			})] })
		]
	});
}
function Uv({ nodes: e, samples: t, onSelect: n, selectedKey: r, emptyLabel: i = "No processes recorded", className: a, expandAll: o, onExpandAllChange: s, hideExited: c = !1, onHideExitedChange: l, loading: u = !1, error: d, showUsageBars: f = !1 }) {
	let p = (0, R.useMemo)(() => pv(e), [e]), m = (0, R.useMemo)(() => c ? mv(p) : p, [p, c]), h = (0, R.useMemo)(() => xv(t ?? []), [t]), g = (0, R.useMemo)(() => {
		let e = /* @__PURE__ */ new Map();
		for (let n of t ?? []) (!e.has(n.key) || e.get(n.key).tick < n.tick) && e.set(n.key, n);
		return e;
	}, [t]), _ = (0, R.useMemo)(() => r ? vv(m).find((e) => e.row.key === r) ?? null : null, [m, r]), v = e.length === 0 ? d ? null : u ? /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "p-density-6 text-center text-sm text-muted-foreground",
		role: "status",
		children: [/* @__PURE__ */ (0, z.jsx)(D, {
			icon: k,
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
		className: N("flex min-h-0 flex-col", a),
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
			/* @__PURE__ */ (0, z.jsx)(He, {
				roots: m,
				className: "min-h-0 flex-1",
				ariaLabel: "Process tree",
				empty: v,
				showControls: !y,
				...o === void 0 ? {} : {
					expandAll: o,
					onExpandAllChange: s ?? Vv
				},
				...o === void 0 && s ? { onExpandAllChange: s } : {},
				getChildren: (e) => e.children,
				getKey: (e) => e.row.key,
				getSearchText: (e) => `${e.row.name} ${e.row.command} ${e.row.pid}`,
				selected: _,
				revealSelected: !0,
				defaultOpen: (e, t) => t < Bv,
				onSelect: (e) => n(e.row.key),
				renderRow: ({ node: e, selected: t }) => /* @__PURE__ */ (0, z.jsx)(Hv, {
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
function Wv(e) {
	return e >= 100 ? Ze(e) : `${Number(e.toFixed(1))} ms`;
}
function Gv(e) {
	let t = e.filter((e) => e.rows >= 0);
	return t.length === 0 ? -1 : t.reduce((e, t) => e + t.rows, 0);
}
function Kv(e, t) {
	let [n] = t;
	return {
		id: e,
		startedAt: n.startedAt,
		op: n.op,
		tables: n.tables,
		sql: n.sql,
		durationMs: t.reduce((e, t) => e + t.durationMs, 0),
		rows: Gv(t),
		error: t.find((e) => e.error)?.error ?? "",
		failed: t.filter((e) => e.error).length,
		count: t.length,
		occurrences: t
	};
}
function qv(e, t) {
	let n = /* @__PURE__ */ new Map();
	return e.forEach((e, r) => {
		let i = t.group && e.repeatKey ? `repeat:${e.repeatKey}` : `row:${r}`;
		n.set(i, [...n.get(i) ?? [], e]);
	}), [...n].map(([e, t]) => Kv(e, t));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/SqlTraceTable.js
var Jv = [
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
		render: (e) => /* @__PURE__ */ (0, z.jsx)(F, {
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
			children: [/* @__PURE__ */ (0, z.jsx)(Ne, {
				inline: !0,
				language: "sql",
				source: t.sql
			}), t.count > 1 ? /* @__PURE__ */ (0, z.jsx)("span", {
				title: `${t.count} executions`,
				children: /* @__PURE__ */ (0, z.jsx)(F, {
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
			children: Wv(Number(e))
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
function Yv({ row: e }) {
	let [t] = e.occurrences;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-density-3",
		children: [
			/* @__PURE__ */ (0, z.jsx)(Ne, {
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
					className: N("flex items-baseline gap-density-3", e.error && "text-destructive"),
					children: [
						/* @__PURE__ */ (0, z.jsx)("span", {
							className: "tabular-nums text-muted-foreground",
							children: e.startedAt
						}),
						/* @__PURE__ */ (0, z.jsx)("span", {
							className: "tabular-nums",
							children: Wv(e.durationMs)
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
			}), /* @__PURE__ */ (0, z.jsx)(Me, { data: t.args })] }) : null
		]
	});
}
function Xv({ rows: e, groupRepeated: t = !0, emptyLabel: n = "No SQL statements recorded", className: r }) {
	let [i, a] = (0, R.useState)(t), o = (0, R.useMemo)(() => qv(e, { group: i }), [e, i]);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("flex h-full min-h-0 flex-col gap-density-2", r),
		children: [/* @__PURE__ */ (0, z.jsx)(Pe, {
			checked: i,
			onChange: a,
			label: "Group repeated statements",
			className: "self-start px-density-2"
		}), /* @__PURE__ */ (0, z.jsx)(y, {
			data: o,
			columns: Jv,
			autoFilter: !0,
			emptyMessage: n,
			globalFilterPlaceholder: "Filter SQL, table, or error…",
			getRowId: (e) => e.id,
			renderExpandedRow: (e) => /* @__PURE__ */ (0, z.jsx)(Yv, { row: e })
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/cast.js
var Zv = -1, Qv = /* @__PURE__ */ new Set(["i", "m"]);
function $v(e, t) {
	try {
		return JSON.parse(e);
	} catch (e) {
		throw Error(`cast ${t} is not valid JSON: ${e.message}`);
	}
}
function ey(e) {
	let t = $v(e, "header");
	if (typeof t != "object" || !t || Array.isArray(t)) throw Error("cast header is not a JSON object");
	if (t.version !== 2) throw Error(`cast header: only asciinema version 2 is supported, got ${String(t.version)}`);
	if (typeof t.width != "number" || typeof t.height != "number") throw Error("cast header has no numeric width and height");
	return {
		...t,
		width: t.width,
		height: t.height
	};
}
function ty(e, t) {
	let n = typeof e == "string" ? /^(\d+)x(\d+)$/.exec(e) : null;
	if (!n) throw Error(`cast line ${t}: resize data must be "<width>x<height>", got ${JSON.stringify(e)}`);
	return {
		width: Number(n[1]),
		height: Number(n[2])
	};
}
function ny(e) {
	let [t, ...n] = e.split("\n").filter((e) => e.trim() !== "");
	if (t === void 0) throw Error("cast text is empty");
	let r = ey(t), i = {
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
		if (o = Math.max(o, s), !Qv.has(c)) {
			if (c === "o") a.push({
				offset: s,
				kind: "o",
				data: String(l),
				...i
			});
			else if (c === "r") i = ty(l, n), a.push({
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
		...s.exit_code !== void 0 && s.exit_code !== Zv ? { exitCode: s.exit_code } : {},
		...s.truncated ? { truncated: !0 } : {},
		...r.command ? { command: r.command } : {}
	}), a;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/terminal-screen.js
var ry = {
	ch: " ",
	sgr: ""
}, iy = 8, ay = 4096, oy = (e, t, n) => Math.min(Math.max(e, t), n);
function sy(e, t) {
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
function cy(e, t, n) {
	if (!(t > 0) || !(n > 0)) throw Error(`terminal screen needs a positive size, got ${t}x${n}`);
	if (n < e.rows.length) {
		let t = Math.max(0, e.row - n + 1);
		e.rows.splice(0, t), e.row -= t, e.rows.length = n;
	}
	for (; e.rows.length < n;) e.rows.push([]);
	for (let n of e.rows) n.length > t && (n.length = t);
	e.width = t, e.height = n, e.row = oy(e.row, 0, n - 1), e.col = oy(e.col, 0, t - 1);
}
function ly(e) {
	e.row < e.height - 1 ? e.row++ : (e.rows.shift(), e.rows.push([]));
}
function uy(e, t) {
	e.col >= e.width && (e.col = 0, ly(e));
	let n = e.rows[e.row];
	for (; n.length < e.col;) n.push(ry);
	n[e.col] = {
		ch: t,
		sgr: e.sgr
	}, e.col++;
}
function dy(e, t) {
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
	for (; n.length < r;) n.push(ry);
	for (let e = 0; e < r; e++) n[e] = ry;
}
function fy(e, t) {
	if (t === 0) {
		dy(e, 0);
		for (let t = e.row + 1; t < e.height; t++) e.rows[t] = [];
	} else if (t === 1) {
		for (let t = 0; t < e.row; t++) e.rows[t] = [];
		dy(e, 1);
	} else for (let t = 0; t < e.height; t++) e.rows[t] = [];
}
function py(e, t) {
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
function my(e, t, n) {
	if (/^[?>=<!]/.test(t)) return;
	let r = t === "" ? [] : t.split(";"), i = (e, t) => {
		let n = Number.parseInt(r[e] ?? "", 10);
		return Number.isNaN(n) || n === 0 ? t : n;
	}, a = Number.parseInt(r[0] ?? "0", 10) || 0, o = e.rows[e.row];
	switch (n) {
		case "m":
			py(e, r);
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
			e.col = oy(i(0, 1) - 1, 0, e.width - 1);
			break;
		case "d":
			e.row = oy(i(0, 1) - 1, 0, e.height - 1);
			break;
		case "H":
		case "f":
			e.row = oy(i(0, 1) - 1, 0, e.height - 1), e.col = oy(i(1, 1) - 1, 0, e.width - 1);
			break;
		case "J":
			fy(e, a);
			break;
		case "K":
			dy(e, a);
			break;
		case "P":
			o.splice(e.col, i(0, 1));
			break;
		case "X":
			for (let t = 0; t < i(0, 1) && e.col + t < o.length; t++) o[e.col + t] = ry;
			break;
		case "@":
			o.length > e.col && o.splice(e.col, 0, ...Array.from({ length: i(0, 1) }, () => ry)), o.length = Math.min(o.length, e.width);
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
function hy(e, t, n) {
	let r = t[n + 1];
	if (r === void 0) return -1;
	if (r === "[") {
		let r = n + 2;
		for (; r < t.length && /[\x20-\x3f]/.test(t[r]);) r++;
		return r >= t.length ? -1 : (my(e, t.slice(n + 2, r).replace(/[\x20-\x2f]/g, ""), t[r]), r + 1);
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
function gy(e, t) {
	let n = e.pending + t;
	e.pending = "";
	let r = 0;
	for (; r < n.length;) {
		let t = n[r];
		if (t === "\x1B") {
			let t = hy(e, n, r);
			if (t === -1) {
				if (n.length - r <= ay) {
					e.pending = n.slice(r);
					return;
				}
				r++;
				continue;
			}
			r = t;
		} else if (r++, t === "\r") e.col = 0;
		else if (t === "\n") ly(e);
		else if (t === "\b") e.col = Math.max(0, e.col - 1);
		else if (t === "	") e.col = Math.min(e.width - 1, (Math.floor(e.col / iy) + 1) * iy);
		else if (t < " " || t === "") continue;
		else {
			let t = n.codePointAt(r - 1), i = String.fromCodePoint(t);
			r += i.length - 1, uy(e, i);
		}
	}
}
function _y(e) {
	let t = e.length;
	for (; t > 0 && e[t - 1].ch === " ";) t--;
	return e.slice(0, t);
}
function vy(e, t) {
	return t === "" ? "\x1B[0m" : e === "" ? `\u001b[${t}m` : `\u001b[0;${t}m`;
}
function yy(e) {
	let t = "";
	return e.rows.map((e) => {
		let n = "";
		for (let r of _y(e)) r.sgr !== t && (n += vy(t, r.sgr), t = r.sgr), n += r.ch;
		return n;
	}).join("\n");
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/terminal-timeline.js
var by = [
	"o",
	"r",
	"snapshot",
	"exit"
], xy = {
	width: 80,
	height: 24
};
function Sy(e) {
	e.forEach((e, t) => {
		if (!by.includes(e.kind)) throw Error(`terminal event ${t} has unknown kind "${e.kind}"`);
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
		width: n?.width ?? xy.width,
		height: n?.height ?? xy.height
	};
}
function Cy(e, t) {
	let n = 0, r = e.length;
	for (; n < r;) {
		let i = n + r >>> 1;
		e[i].offset <= t ? n = i + 1 : r = i;
	}
	return n;
}
function wy(e, t, n) {
	let r = e !== void 0 && e.applied <= n, i = r ? e.screen : sy(t.width, t.height);
	for (let a = r ? e.applied : 0; a < n; a++) {
		let e = t.steps[a];
		e.kind === "r" ? cy(i, e.width, e.height) : gy(i, e.data);
	}
	return r && e.applied === n ? e : {
		screen: i,
		applied: n
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/TerminalCastPlayer.js
var Ty = 50, Ey = [
	"1",
	"2",
	"4"
].map((e) => ({
	id: e,
	label: `${e}x`
})), Dy = [{
	id: "replay",
	label: "Replay"
}, {
	id: "settled",
	label: "Settled screen"
}];
function Oy(e, t) {
	if (e === void 0 == (t === void 0)) throw Error("TerminalCastPlayer takes either events or castText, not both or neither");
	return e ?? ny(t);
}
function ky(e) {
	return `${e.toFixed(1)}s`;
}
function Ay({ exit: e }) {
	return e.exitCode === void 0 ? /* @__PURE__ */ (0, z.jsx)(F, {
		variant: "outline",
		tone: "neutral",
		size: "sm",
		children: "exited"
	}) : /* @__PURE__ */ (0, z.jsx)(F, {
		variant: "soft",
		tone: e.exitCode === 0 ? "success" : "danger",
		size: "sm",
		className: "font-mono",
		children: `exit ${e.exitCode}`
	});
}
function jy(e, t) {
	let n = (0, R.useRef)(void 0), r = Cy(e.steps, t);
	return (0, R.useMemo)(() => {
		let t = wy(n.current?.timeline === e ? n.current.replay : void 0, e, r);
		return n.current = {
			timeline: e,
			replay: t
		}, {
			ansi: yy(t.screen),
			cols: t.screen.width,
			rows: t.screen.height
		};
	}, [e, r]);
}
function My({ events: e, castText: t, autoPlay: n = !1, emptyLabel: r = "No terminal output recorded", className: i }) {
	let a = (0, R.useMemo)(() => Sy(Oy(e, t)), [e, t]), [o, s] = (0, R.useState)(0), [c, l] = (0, R.useState)(n), [u, d] = (0, R.useState)("1"), [f, p] = (0, R.useState)("replay"), m = jy(a, o);
	if ((0, R.useEffect)(() => {
		if (!c) return;
		let e = Date.now(), t = setInterval(() => {
			let t = Date.now(), n = (t - e) / 1e3;
			e = t, s((e) => Math.min(a.duration, e + n * Number(u)));
		}, Ty);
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
		className: N("flex min-h-0 flex-col gap-density-2", i),
		children: [
			/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex flex-wrap items-center gap-density-2 text-xs text-muted-foreground",
				children: [
					a.exit?.command ? /* @__PURE__ */ (0, z.jsx)("code", {
						className: "font-mono text-foreground",
						children: a.exit.command
					}) : null,
					a.exit ? /* @__PURE__ */ (0, z.jsx)(Ay, { exit: a.exit }) : null,
					a.exit?.truncated ? /* @__PURE__ */ (0, z.jsx)("span", {
						title: "Size caps or a full buffer stopped some output events being recorded",
						children: /* @__PURE__ */ (0, z.jsx)(F, {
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
					h && a.steps.length > 0 ? /* @__PURE__ */ (0, z.jsx)(st, {
						size: "sm",
						"aria-label": "Screen view",
						value: f,
						options: Dy,
						onChange: p
					}) : null
				]
			}),
			/* @__PURE__ */ (0, z.jsx)("div", {
				role: "region",
				"aria-label": "Terminal screen",
				"data-cols": g ? void 0 : m.cols,
				className: "overflow-auto rounded border bg-black p-density-2",
				children: /* @__PURE__ */ (0, z.jsx)(Sr, {
					text: g ? a.settled : m.ansi,
					className: "font-mono text-xs leading-5 whitespace-pre text-gray-100"
				})
			}),
			a.steps.length > 0 && !g ? /* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex items-center gap-density-2",
				children: [
					/* @__PURE__ */ (0, z.jsx)(P, {
						variant: "ghost",
						size: "icon",
						"aria-label": c ? "Pause" : "Play",
						onClick: c ? () => l(!1) : () => {
							o >= a.duration && s(0), l(!0);
						},
						children: /* @__PURE__ */ (0, z.jsx)(D, { icon: c ? In : qt })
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
						children: `${ky(o)} / ${ky(a.duration)}`
					}),
					/* @__PURE__ */ (0, z.jsx)(st, {
						size: "sm",
						"aria-label": "Playback speed",
						value: u,
						options: Ey,
						onChange: d
					}),
					/* @__PURE__ */ (0, z.jsx)(P, {
						variant: "ghost",
						size: "icon",
						"aria-label": "Jump to end",
						onClick: () => {
							l(!1), s(a.duration);
						},
						children: /* @__PURE__ */ (0, z.jsx)(D, { icon: Ln })
					})
				]
			}) : null
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/har-adapter.js
var Ny = "request.postData.text", Py = "response.content.text";
function Fy(e) {
	if (e != null) return typeof e == "string" ? e : JSON.stringify(e, null, 2);
}
function Iy(e, t) {
	return t || (e != null && typeof e != "string" ? "application/json" : void 0);
}
function Ly(e) {
	return e ? { headers: e } : {};
}
function Ry(e, t, n) {
	if (typeof e != "object" || !e) throw Error(`HTTP exchange ${n.method ?? "?"} ${n.url ?? "?"} has no ${t} object`);
	return e;
}
function zy(e, t) {
	let n = Fy(e.postData?.text);
	return {
		method: e.method,
		url: e.url,
		...e.httpVersion ? { httpVersion: e.httpVersion } : {},
		...Ly(e.headers),
		...e.queryString ? { queryString: e.queryString } : {},
		...n === void 0 ? {} : { postData: {
			mimeType: Iy(e.postData?.text, e.postData?.mimeType) ?? "",
			text: n
		} },
		...e.headersSize === void 0 ? {} : { headersSize: e.headersSize },
		...t === void 0 ? {} : { bodySize: t }
	};
}
function By(e, t, n, r, i) {
	return {
		status: e.status,
		...e.statusText ? { statusText: e.statusText } : {},
		...e.httpVersion ? { httpVersion: e.httpVersion } : {},
		...Ly(e.headers),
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
function Vy(e) {
	return `Tunnelled CONNECT relayed without decrypting it: ${I(e.bytesIn ?? 0)} in from the server, ${I(e.bytesOut ?? 0)} out from the client.`;
}
function Hy(e, t = {}) {
	let n = Ry(e.request, "request", e), r = Ry(e.response, "response", e), i = new Set(e.truncated ?? []), a = e.tunnelled === !0, o = a ? Vy(e) : Fy(r.content?.text), s = a ? "text/plain" : Iy(r.content?.text, r.content?.mimeType), c = a ? e.bytesIn ?? 0 : r.bodySize ?? r.content?.size ?? 0;
	return {
		startedDateTime: e.startedAt,
		time: e.durationMs,
		request: zy(n, a ? e.bytesOut ?? 0 : n.bodySize),
		response: By(r, o, s, c, i.has(Py)),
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
		...i.has(Ny) ? { _requestBodyTruncated: !0 } : {}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/TraceHarView.js
function Uy({ rows: e, emptyLabel: t = "No HTTP exchanges recorded", ...n }) {
	let r = (0, R.useMemo)(() => e.map((e, t) => Hy(e, { id: `${e.startedAt}#${t}` })), [e]);
	return /* @__PURE__ */ (0, z.jsx)(W_, {
		entries: r,
		emptyLabel: t,
		...n
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/ProcessRecordViews.js
function Wy(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) t.set(n.key, [...t.get(n.key) ?? [], n]);
	return [...t];
}
function Gy({ processes: e, render: t }) {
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
function Ky({ rows: e }) {
	let t = (0, R.useMemo)(() => Wy(e), [e]);
	return /* @__PURE__ */ (0, z.jsx)(Gy, {
		processes: t,
		render: (e, t) => /* @__PURE__ */ (0, z.jsx)(Mv, {
			records: t,
			processKey: e
		})
	});
}
function qy({ rows: e }) {
	let t = (0, R.useMemo)(() => Wy(e).map(([t]) => [t, Nv(e, t).reverse()]), [e]);
	return /* @__PURE__ */ (0, z.jsx)(Gy, {
		processes: t,
		render: (e, t) => /* @__PURE__ */ (0, z.jsx)("div", {
			className: "space-y-density-2",
			children: t.map((e) => /* @__PURE__ */ (0, z.jsx)("section", {
				className: "rounded border border-border px-density-2",
				"data-stack-checkpoint": e.checkpointId,
				children: /* @__PURE__ */ (0, z.jsx)(Tu, {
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
function Jy(e, t, n) {
	t.forEach((t, r) => {
		if (t[n] === void 0 || t[n] === null) throw Error(`trace kind "${e}" row ${r} has no "${n}"`);
	});
}
function Yy({ kind: e, rows: t }) {
	let n = (0, R.useMemo)(() => v(t, { literalKeys: !0 }), [t]);
	return /* @__PURE__ */ (0, z.jsx)(y, {
		data: t,
		columns: n,
		autoFilter: !0,
		emptyMessage: `No ${e} records`
	});
}
function Xy({ rows: e, samples: t }) {
	let [n, r] = (0, R.useState)(null);
	return /* @__PURE__ */ (0, z.jsx)(Uv, {
		nodes: e,
		selectedKey: n,
		onSelect: r,
		...t ? { samples: t } : {}
	});
}
function Zy({ kind: e, rows: t, samples: n, className: r }) {
	let i = (() => {
		switch (e) {
			case "http":
			case "http_proxy": return Jy(e, t, "request"), Jy(e, t, "response"), /* @__PURE__ */ (0, z.jsx)(Uy, { rows: t });
			case "pg_proxy":
			case "sql_statements": return Jy(e, t, "sql"), /* @__PURE__ */ (0, z.jsx)(Xv, { rows: t });
			case "terminal": return Jy(e, t, "kind"), Jy(e, t, "offset"), /* @__PURE__ */ (0, z.jsx)(My, { events: t });
			case "process_tree": return Jy(e, t, "key"), n && Jy("process_samples", n, "key"), /* @__PURE__ */ (0, z.jsx)(Xy, {
				rows: t,
				samples: n
			});
			case "goprof": return Jy(e, t, "key"), Jy(e, t, "checkpointId"), /* @__PURE__ */ (0, z.jsx)(Ky, { rows: t });
			case "stacks": return Jy(e, t, "key"), Jy(e, t, "checkpointId"), /* @__PURE__ */ (0, z.jsx)(qy, { rows: t });
			default: return /* @__PURE__ */ (0, z.jsx)(Yy, {
				kind: e,
				rows: t
			});
		}
	})();
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: N("flex h-full min-h-0 flex-col", r),
		children: i
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/process-facets.js
var Qy = {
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
}, $y = [
	"openFiles",
	"sockets",
	"ports",
	"connections"
], eb = (e, t) => e.filter((e) => e.key === t).sort((e, t) => e.tick - t.tick);
function tb(e) {
	return $y.filter((t) => e.some((e) => e[Qy[t].countKey] !== void 0));
}
function nb(e, t, n) {
	let { countKey: r } = Qy[n];
	return eb(e, t).flatMap((e) => e[r] === void 0 ? [] : [e[r]]);
}
function rb(e, t, n) {
	let { countKey: r, listKey: i } = Qy[n], a;
	for (let n of eb(e, t)) {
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
function ib(e, t) {
	let n = eb(e, t);
	return {
		read: n.flatMap((e) => e.diskReadBytes === void 0 ? [] : [e.diskReadBytes]),
		write: n.flatMap((e) => e.diskWriteBytes === void 0 ? [] : [e.diskWriteBytes])
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/ProcessFacetTable.js
var ab = [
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
], ob = {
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
	sockets: ab,
	connections: ab,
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
}, sb = [{
	key: "name",
	label: "Name",
	sortable: !0
}, {
	key: "value",
	label: "Value",
	grow: !0
}], cb = {
	autoFilter: !0,
	showThemeControl: !1,
	showFullscreenControl: !1
};
function lb(e) {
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
				columns: sb,
				getRowId: (e) => e.name,
				emptyMessage: "The process has no environment variables",
				...cb
			})]
		});
	}
	let { reading: t, facet: n } = e;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-2",
		"data-process-facet": n,
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "text-xs text-muted-foreground",
			children: t ? `Read at ${gv(t.readAt)}` : "No reading stored for this process yet"
		}), t && /* @__PURE__ */ (0, z.jsx)(y, {
			data: t.rows,
			columns: ob[n],
			getRowId: (e, t) => `${e.fd}:${t}`,
			emptyMessage: Qy[n].empty,
			...cb
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/ProcessResourceMetrics.js
function ub(e) {
	return e.length > 0 ? Math.max(...e) : void 0;
}
function db({ node: e, nodes: t, samples: n, includeChildren: r }) {
	if (!r) return {
		series: Sv(n, e.key),
		cpu: e.cpuPercent,
		rss: e.rssBytes,
		peakCpu: e.peakCpuPercent,
		peakRss: e.peakRssBytes
	};
	let i = Cv(t, n, e.key);
	return {
		series: i,
		cpu: i.latest?.cpu,
		rss: i.latest?.rss,
		peakCpu: ub(i.cpu),
		peakRss: ub(i.rss)
	};
}
function fb(e) {
	return e === void 0 ? "—" : I(e);
}
function pb(e) {
	let { series: t, cpu: n, rss: r, peakCpu: i, peakRss: a } = db(e), { read: o, write: s } = ib(e.samples, e.node.key), c = [{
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
				value: yv(n),
				barPct: Math.min(100, n ?? 0),
				tone: Fu(n ?? 0)
			}),
			/* @__PURE__ */ (0, z.jsx)(U, {
				label: "RSS",
				value: fb(r)
			}),
			/* @__PURE__ */ (0, z.jsx)(U, {
				label: "Peak CPU",
				value: yv(i),
				tone: Fu(i ?? 0)
			}),
			/* @__PURE__ */ (0, z.jsx)(U, {
				label: "Peak RSS",
				value: fb(a)
			}),
			c.map(({ label: e, latest: t }) => /* @__PURE__ */ (0, z.jsx)(U, {
				label: e,
				value: I(t)
			}, e))
		]
	}), /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "mt-2 grid grid-cols-2 gap-density-2",
		children: [
			/* @__PURE__ */ (0, z.jsx)(Fv, {
				label: "CPU %",
				values: t.cpu,
				format: yv
			}),
			/* @__PURE__ */ (0, z.jsx)(Fv, {
				label: "RSS",
				values: t.rss,
				format: I
			}),
			c.map(({ label: e, values: t }) => /* @__PURE__ */ (0, z.jsx)(Fv, {
				label: e,
				values: t,
				format: I
			}, e))
		]
	})] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/traces/ProcessTraceDetail.js
var mb = {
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
function hb(e) {
	let t = mb[e];
	if (!t) throw Error(`unknown stack transport "${e}"; expected one of ${Object.keys(mb).join(", ")}`);
	return t;
}
var gb = [], _b = [];
function vb({ title: e, actions: t, children: n }) {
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
function yb({ label: e, value: t, wide: n }) {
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
function bb({ node: e }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "min-w-0",
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center gap-density-2",
			children: [/* @__PURE__ */ (0, z.jsx)(D, {
				icon: e.isRoot ? Gn : Nn,
				className: "shrink-0 text-2xl text-blue-600"
			}), /* @__PURE__ */ (0, z.jsx)("h2", {
				className: "break-words text-lg font-bold text-foreground",
				children: _h(e)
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
					className: `inline-flex items-center gap-1 rounded-full bg-muted px-2 py-0.5 ${gh(e.status)}`,
					children: [/* @__PURE__ */ (0, z.jsx)(D, { icon: hh(e.status) }), e.status]
				})
			]
		})]
	});
}
function xb({ transports: e, hasStack: t, collecting: n, onCollect: r }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex items-center gap-density-1",
		"data-stack-actions": "",
		children: e.map((e) => {
			let i = hb(e.transport);
			return /* @__PURE__ */ (0, z.jsxs)(P, {
				size: "sm",
				variant: e.destructive ? "destructive" : t ? "outline" : "default",
				disabled: n,
				title: i.title,
				onClick: () => r(e),
				children: [/* @__PURE__ */ (0, z.jsx)(D, {
					icon: n ? k : Cn,
					className: n ? "mr-1 animate-spin" : "mr-1"
				}), i.label(t)]
			}, e.transport);
		})
	});
}
function Sb({ nodeKey: e, checkpoints: t, selected: n, onPick: r, buttons: i }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-density-1",
		children: [t.length > 1 && /* @__PURE__ */ (0, z.jsx)("div", {
			className: "max-w-md",
			children: /* @__PURE__ */ (0, z.jsx)(ue, {
				"aria-label": "Stack checkpoint",
				value: n.checkpointId,
				onChange: (e) => r(e.target.value),
				options: t.toReversed().map((e) => ({
					value: e.checkpointId,
					label: [
						gv(e.takenAt),
						e.reason,
						e.transport,
						e.failed ? "failed" : ""
					].filter(Boolean).join(" · ")
				}))
			})
		}), /* @__PURE__ */ (0, z.jsx)(Tu, {
			records: n.records,
			headerActions: i
		}, `${e}:${n.checkpointId}`)]
	});
}
function Cb({ node: e, stacks: t, onCollectStack: n, collecting: r, collectError: i }) {
	let [a, o] = (0, R.useState)(null), [s, c] = (0, R.useState)(null), l = (0, R.useMemo)(() => Nv(t, e.key), [t, e.key]), u = e.stackTransports ?? [], d = n && u.length > 0;
	if (l.length === 0 && !d) return null;
	let f = l.find((e) => e.checkpointId === s) ?? l.at(-1), p = d ? /* @__PURE__ */ (0, z.jsx)(xb, {
		transports: u,
		hasStack: !!f,
		collecting: !!r,
		onCollect: (t) => t.destructive ? o(t) : void n(e.key, t.transport)
	}) : null, m = a ? hb(a.transport) : null;
	return /* @__PURE__ */ (0, z.jsxs)(vb, {
		title: "Stack",
		children: [
			i && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "mb-2 whitespace-pre-wrap text-xs text-red-700 dark:text-red-400",
				role: "alert",
				children: i
			}),
			f ? /* @__PURE__ */ (0, z.jsx)(Sb, {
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
			/* @__PURE__ */ (0, z.jsx)(re, {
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
function wb({ node: e, nodes: t, samples: n, links: r, includeChildren: i, onIncludeChildren: a, ...o }) {
	let s = _v(e), c = t.some((t) => t.parentKey === e.key);
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-density-3",
		children: [
			r,
			/* @__PURE__ */ (0, z.jsx)(vb, {
				title: "Command",
				children: /* @__PURE__ */ (0, z.jsx)("pre", {
					className: "whitespace-pre-wrap break-all rounded bg-blue-50 p-2 font-mono text-xs text-foreground dark:bg-blue-500/10",
					children: e.command
				})
			}),
			/* @__PURE__ */ (0, z.jsx)(vb, {
				title: "Process",
				children: /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "grid grid-cols-2 gap-density-2 text-sm",
					children: [
						/* @__PURE__ */ (0, z.jsx)(yb, {
							label: "Cwd",
							value: e.cwd || "Unavailable",
							wide: !0
						}),
						/* @__PURE__ */ (0, z.jsx)(yb, {
							label: "Started",
							value: gv(e.startedAt)
						}),
						/* @__PURE__ */ (0, z.jsx)(yb, {
							label: "Exited",
							value: s ? gv(e.exitedAt ?? e.lastSeenAt) : "running"
						}),
						/* @__PURE__ */ (0, z.jsx)(yb, {
							label: "Lifetime",
							value: `${Ze(hv(e))}${s ? "" : " so far"}`
						})
					]
				})
			}),
			/* @__PURE__ */ (0, z.jsx)(vb, {
				title: "Resources",
				actions: c ? /* @__PURE__ */ (0, z.jsx)(Pe, {
					label: "Include children",
					checked: i,
					onChange: a,
					className: "text-xs text-muted-foreground"
				}) : void 0,
				children: /* @__PURE__ */ (0, z.jsx)(pb, {
					node: e,
					nodes: t,
					samples: n,
					includeChildren: c && i
				})
			}),
			/* @__PURE__ */ (0, z.jsx)(Cb, {
				node: e,
				...o
			}, e.key)
		]
	});
}
function Tb({ node: e, samples: t, facet: n }) {
	let { label: r } = Qy[n];
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-density-3",
		children: [/* @__PURE__ */ (0, z.jsx)(Fv, {
			label: r,
			values: nb(t, e.key, n),
			format: String
		}), /* @__PURE__ */ (0, z.jsx)(lb, {
			facet: n,
			reading: rb(t, e.key, n)
		})]
	});
}
function Eb({ active: e, ...t }) {
	if (e === "overview") return /* @__PURE__ */ (0, z.jsx)(wb, { ...t });
	let { node: n, samples: r } = t;
	return e === "env" ? /* @__PURE__ */ (0, z.jsx)(lb, {
		facet: "env",
		...n.environment ? { environment: n.environment } : {},
		...n.environmentError ? { error: n.environmentError } : {}
	}) : /* @__PURE__ */ (0, z.jsx)(Tb, {
		node: n,
		samples: r,
		facet: e
	}, `${n.key}:${e}`);
}
function Db({ node: e, samples: t, nodes: n = _b, stacks: r = gb, links: i, className: a, ...o }) {
	let [s, c] = (0, R.useState)("overview"), [l, u] = (0, R.useState)(!1);
	if (!e) return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex h-full items-center justify-center text-sm text-muted-foreground",
		children: /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "text-center",
			children: [/* @__PURE__ */ (0, z.jsx)(D, {
				icon: Gn,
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
		...tb(t).map((e) => ({
			id: e,
			label: Qy[e].label
		}))
	], f = d.some((e) => e.id === s) ? s : "overview";
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: N("h-full space-y-density-3 overflow-y-auto p-density-4", a),
		"data-process-detail": e.key,
		children: [
			/* @__PURE__ */ (0, z.jsx)(bb, { node: e }),
			d.length > 1 && /* @__PURE__ */ (0, z.jsx)(qe, {
				tabs: d,
				value: f,
				onChange: (e) => c(e)
			}),
			/* @__PURE__ */ (0, z.jsx)(Eb, {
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
var Ob = "This run's trace store is not served, so its windows cannot be opened.", kb = 6, Ab = (e) => `${e.run_id}:${e.kind}:${e.stream}:${e.afterSeq ?? 0}`, jb = (e) => typeof e == "string" || typeof e == "number" || typeof e == "boolean";
function Mb({ summary: e }) {
	let t = Object.entries(e ?? {}).filter(([e, t]) => e !== "count" && jb(t)).slice(0, kb);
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
var Nb = class extends R.Component {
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
function Pb({ window: e, fetchRecords: t }) {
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
		children: /* @__PURE__ */ (0, z.jsx)(Nb, { children: /* @__PURE__ */ (0, z.jsx)(Zy, {
			kind: e.kind,
			rows: n
		}) })
	}) : /* @__PURE__ */ (0, z.jsx)("div", {
		className: "border-t border-border px-2 py-1.5 text-xs text-muted-foreground",
		children: "Loading records..."
	});
}
function Fb({ window: e, mount: t, formats: n, fetchRecords: r, exportUrl: i, openUrl: a }) {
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
					/* @__PURE__ */ (0, z.jsx)(Mb, { summary: e.summary }),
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
			o && t && /* @__PURE__ */ (0, z.jsx)(Pb, {
				window: e,
				fetchRecords: r
			})
		]
	});
}
function Ib({ windows: e, resolve: t, formats: n, fetchRecords: r, exportUrl: i, openUrl: a, error: o }) {
	let s = e.map((e) => t(e)), c = [...new Set(s.filter((e) => !e.mount).map((e) => e.unavailable || Ob))];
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
			children: e.map((e, t) => /* @__PURE__ */ (0, z.jsx)(Fb, {
				window: e,
				mount: s[t].mount,
				formats: n(e.kind),
				fetchRecords: r,
				exportUrl: i,
				openUrl: a
			}, Ab(e)))
		}),
		o && /* @__PURE__ */ (0, z.jsx)("div", {
			className: "mt-1 text-xs text-red-700 dark:text-red-400",
			children: o
		})
	] });
}
// src/types/todos.ts
var Lb = [
	"plan",
	"triage",
	"run",
	"verify"
], Rb = [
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
function zb(e, t) {
	let n = Date.parse(e);
	if (!Number.isFinite(n) || e.startsWith("0001-01-01")) return "unknown";
	let r = (t - n) / 864e5;
	return r < 1 ? "day" : r < 7 ? "week" : r < 30 ? "month" : "older";
}
// src/utils.ts
function Bb(e) {
	if (e.error) return !1;
	let t = Date.parse(e.fetchedAt);
	return !Number.isFinite(t) || new Date(t).getUTCFullYear() <= 1;
}
function Vb(e) {
	return `${e.repo}#${e.number}`;
}
function Hb(e, t) {
	if (t) return "text-gray-400";
	switch (e) {
		case "OPEN": return "text-green-600";
		case "MERGED": return "text-purple-600";
		case "CLOSED": return "text-red-600";
		default: return "text-gray-400";
	}
}
function Ub(e) {
	switch (e) {
		case "APPROVED": return "text-green-600";
		case "CHANGES_REQUESTED": return "text-red-600";
		case "REVIEW_REQUIRED": return "text-yellow-600";
		default: return "text-gray-500";
	}
}
function Wb(e) {
	let t = [];
	return e.passed > 0 && t.push(`✓${e.passed}`), e.failed > 0 && t.push(`✗${e.failed}`), e.running > 0 && t.push(`●${e.running}`), e.pending > 0 && t.push(`○${e.pending}`), t.join(" ");
}
function Gb(e) {
	let t = Math.floor((Date.now() - new Date(e).getTime()) / 1e3);
	return Number.isFinite(t) ? t < 5 ? "just now" : t < 60 ? `${t}s ago` : t < 3600 ? `${Math.floor(t / 60)}m ago` : t < 86400 ? `${Math.floor(t / 3600)}h ago` : `${Math.floor(t / 86400)}d ago` : "unknown";
}
function Kb(e) {
	let t = Math.floor((Date.now() - new Date(e).getTime()) / 1e3);
	return Number.isFinite(t) ? t < 60 ? "now" : t < 3600 ? `${Math.floor(t / 60)}m` : t < 86400 ? `${Math.floor(t / 3600)}h` : t < 604800 ? `${Math.floor(t / 86400)}d` : `${Math.floor(t / 604800)}w` : "";
}
var qb = {
	azure: "Azure DevOps",
	gitlab: "GitLab"
};
function Jb(e) {
	return !e.provider || e.provider === "github";
}
function Yb(e) {
	return Jb(e) ? `https://github.com/${e.repo}` : e.url.replace(/\/(pullrequest|-\/merge_requests)\/\d+\/?$/, "");
}
function Xb(e, t) {
	return `${Yb(e)}${e.provider === "gitlab" ? "/-" : ""}/commit/${t}`;
}
function Zb(e, t = e.author) {
	return Jb(e) ? `https://github.com/${t}` : void 0;
}
function Qb(e) {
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
			webUrl: Yb(t[0]),
			host: qb[t[0].provider ?? ""] ?? "GitHub",
			items: t
		};
	});
}
function $b(e) {
	let t = Qb(e), n = [], r = /* @__PURE__ */ new Map();
	for (let e of t) {
		let t = `${e.provider ?? ""}\u0000${e.repoOwner}`;
		r.has(t) || (n.push(t), r.set(t, [])), r.get(t).push(e);
	}
	return n.map((e) => {
		let t = r.get(e), n = t[0].repoOwner;
		return {
			org: n,
			orgAvatarUrl: t.find((e) => e.repoAvatarUrl)?.repoAvatarUrl,
			orgUrl: n && Jb(t[0]) ? `https://github.com/${n}` : void 0,
			repos: t,
			itemCount: t.reduce((e, t) => e + t.items.length, 0)
		};
	});
}
var ex = [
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
function tx(e) {
	let t = 2166136261;
	for (let n = 0; n < e.length; n++) t ^= e.charCodeAt(n), t = Math.imul(t, 16777619);
	return t >>> 0;
}
function nx(e) {
	return ex[tx(e) % ex.length];
}
function rx(e) {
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
function ix(e) {
	let t = /* @__PURE__ */ new Set();
	for (let n of e) t.add(n.repo);
	return [...t].sort();
}
var ax = "@bots";
function ox(e) {
	return e.endsWith("[bot]") || e.endsWith("bot");
}
var sx = 5;
function cx({ testsTimedOut: e }) {
	return e ? ` (${e} timed out)` : "";
}
function lx(e) {
	return `${e.testsFailed} failed${cx(e)}`;
}
function ux(e) {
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
			if (t.failures.length >= sx) break;
			t.failures.push(e);
		}
		for (let e of n.lint ?? []) {
			if (t.lint.length >= sx) break;
			t.lint.push(e);
		}
		for (let e of n.commands ?? []) t.commands.includes(e) || t.commands.push(e);
	}
	return t;
}
function dx(e) {
	return !!e.authorIsApp || ox(e.author);
}
function fx(e, t) {
	return dx(e) ? [ax] : t && e.author === t ? ["@me"] : e.author ? [e.author] : [];
}
function px(e, t, n) {
	let r = /* @__PURE__ */ new Set(), i = !1, a = n;
	for (let n of e) n.author && (dx(n) ? a = !0 : t && n.author === t ? i = !0 : r.add(n.author));
	let o = [];
	return i && o.push("@me"), a && o.push(ax), o.push(...[...r].sort()), o;
}
function mx(e, t) {
	let n = !1, r = !1;
	for (let i in e) if (e[i] === "exclude") {
		if (t.includes(i)) return !1;
	} else n = !0, t.includes(i) && (r = !0);
	return !n || r;
}
function hx(e) {
	let t = [];
	return e.state === "OPEN" && !e.isDraft && t.push("open"), e.state === "MERGED" && t.push("merged"), e.state === "CLOSED" && t.push("closed"), e.isDraft && t.push("draft"), t;
}
function gx(e) {
	let t = e.checkStatus;
	if (!t) return [];
	let n = [];
	return t.failed > 0 && n.push("failing"), t.failed === 0 && t.running === 0 && n.push("passing"), t.running > 0 && n.push("running"), n;
}
function _x(e, { filters: t, viewer: n, now: r = Date.now() }) {
	return e.filter((e) => mx(t.state, hx(e)) && mx(t.checks, gx(e)) && mx(t.repos, [e.repo]) && mx(t.authors, fx(e, n)) && mx(t.age, [zb(e.updatedAt, r)]));
}
function vx(e, t) {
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
function yx(e, t) {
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
var bx = {
	hasProcfile: !1,
	running: !1
};
function xx(e, t) {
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
function Sx(e) {
	switch (e) {
		case "running": return "bg-green-500";
		case "starting":
		case "restarting": return "bg-yellow-400";
		case "crashed": return "bg-red-500";
		default: return "bg-gray-300";
	}
}
function Cx(e) {
	if (e.some((e) => e.status === "crashed")) return "bg-red-500";
	let t = e.filter((e) => e.status === "running").length;
	return e.length > 0 && t === e.length ? "bg-green-500" : e.some((e) => e.status === "starting" || e.status === "restarting") || t > 0 ? "bg-yellow-400" : "bg-gray-300";
}
function wx(e) {
	return e.status === "crashed" && e.exitCode !== void 0 ? `${e.status} (exit ${e.exitCode})` : e.status;
}
function Tx(e) {
	let t = e.filter((e) => e.status === "crashed");
	if (t.length === 0) return "";
	let n = t.filter((e) => e.exitCode !== void 0).map((e) => `exit ${e.exitCode}`);
	return `${t.length} crashed${n.length ? ` (${n.join(", ")})` : ""}`;
}
function Ex(e) {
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
function Dx(e) {
	switch (e) {
		case "critical": return "🔴";
		case "major": return "🟠";
		case "minor": return "🟡";
		case "nitpick": return "🧹";
		default: return "💬";
	}
}
function Ox(e) {
	let t = e.replace(/[<>]/g, "").trim();
	for (let e of t.split("\n").slice(0, 15)) {
		let t = e.trim();
		if (!t || t.startsWith("_") || t.startsWith("> [!")) continue;
		let n = t.match(/\*\*(.+?)\*\*/);
		return n ? n[1] : t.startsWith("# ") ? t.slice(2).trim() : t;
	}
	return t.split("\n")[0] || "";
}
function kx(e) {
	return e.botType === "vercel" && e.body.startsWith("[vc]:");
}
// src/icons/Spinner.tsx
function Ax({ className: e, ...t }) {
	return /* @__PURE__ */ (0, z.jsx)(k, {
		className: ["animate-spin", e].filter(Boolean).join(" "),
		...t
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@iconify/react/6.0.2/78a6dbdd970823bae1dfa0c95ad8c922d525c821413ad6188d9affd2a9f49c8b/node_modules/@iconify/react/dist/offline.js
var jx = Object.freeze({
	left: 0,
	top: 0,
	width: 16,
	height: 16
}), Mx = Object.freeze({
	rotate: 0,
	vFlip: !1,
	hFlip: !1
}), Nx = Object.freeze({
	...jx,
	...Mx
});
Object.freeze({
	...Nx,
	body: "",
	hidden: !1
}), { ...jx };
var Px = Object.freeze({
	width: null,
	height: null
}), Fx = Object.freeze({
	...Px,
	...Mx
});
function Ix(e, t) {
	let n = { ...e };
	for (let e in t) {
		let r = t[e], i = typeof r;
		e in Px ? (r === null || r && (i === "string" || i === "number")) && (n[e] = r) : i === typeof n[e] && (n[e] = e === "rotate" ? r % 4 : r);
	}
	return n;
}
var Lx = /[\s,]+/;
function Rx(e, t) {
	t.split(Lx).forEach((t) => {
		switch (t.trim()) {
			case "horizontal":
				e.hFlip = !0;
				break;
			case "vertical": e.vFlip = !0;
		}
	});
}
function zx(e, t = 0) {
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
var Bx = /(-?[0-9.]*[0-9]+[0-9.]*)/g, Vx = /^-?[0-9.]*[0-9]+[0-9.]*$/g;
function Hx(e, t, n) {
	if (t === 1) return e;
	if (n ||= 100, typeof e == "number") return Math.ceil(e * t * n) / n;
	if (typeof e != "string") return e;
	let r = e.split(Bx);
	if (r === null || !r.length) return e;
	let i = [], a = r.shift(), o = Vx.test(a);
	for (;;) {
		if (o) {
			let e = parseFloat(a);
			isNaN(e) ? i.push(a) : i.push(Math.ceil(e * t * n) / n);
		} else i.push(a);
		if (a = r.shift(), a === void 0) return i.join("");
		o = !o;
	}
}
function Ux(e, t = "defs") {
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
function Wx(e, t) {
	return e ? "<defs>" + e + "</defs>" + t : t;
}
function Gx(e, t, n) {
	let r = Ux(e);
	return Wx(r.defs, t + r.content + n);
}
var Kx = (e) => e === "unset" || e === "undefined" || e === "none";
function qx(e, t) {
	let n = {
		...Nx,
		...e
	}, r = {
		...Fx,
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
		o % 2 == 1 && (i.left !== i.top && (s = i.left, i.left = i.top, i.top = s), i.width !== i.height && (s = i.width, i.width = i.height, i.height = s)), t.length && (a = Gx(a, "<g transform=\"" + t.join(" ") + "\">", "</g>"));
	});
	let o = r.width, s = r.height, c = i.width, l = i.height, u, d;
	o === null ? (d = s === null ? "1em" : s === "auto" ? l : s, u = Hx(d, c / l)) : (u = o === "auto" ? c : o, d = s === null ? Hx(u, l / c) : s === "auto" ? l : s);
	let f = {}, p = (e, t) => {
		Kx(t) || (f[e] = t.toString());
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
var Jx = /\sid="(\S+)"/g, Yx = "IconifyId" + Date.now().toString(16) + (Math.random() * 16777216 | 0).toString(16), Xx = 0;
function Zx(e, t = Yx) {
	let n = [], r;
	for (; r = Jx.exec(e);) n.push(r[1]);
	if (!n.length) return e;
	let i = "suffix" + (Math.random() * 16777216 | Date.now()).toString(16);
	return n.forEach((n) => {
		let r = typeof t == "function" ? t(n) : t + (Xx++).toString(), a = n.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
		e = e.replace(RegExp("([#;\"])(" + a + ")([\")]|\\.[a-z])", "g"), "$1" + r + i + "$3");
	}), e = e.replace(new RegExp(i, "g"), ""), e;
}
function Qx(e, t) {
	let n = e.indexOf("xlink:") === -1 ? "" : " xmlns:xlink=\"http://www.w3.org/1999/xlink\"";
	for (let e in t) n += " " + e + "=\"" + t[e] + "\"";
	return "<svg xmlns=\"http://www.w3.org/2000/svg\"" + n + ">" + e + "</svg>";
}
function $x(e) {
	return e.replace(/"/g, "'").replace(/%/g, "%25").replace(/#/g, "%23").replace(/</g, "%3C").replace(/>/g, "%3E").replace(/\s+/g, " ");
}
function eS(e) {
	return "data:image/svg+xml," + $x(e);
}
function tS(e) {
	return "url(\"" + eS(e) + "\")";
}
var nS;
function rS() {
	try {
		nS = window.trustedTypes.createPolicy("iconify", { createHTML: (e) => e });
	} catch {
		nS = null;
	}
}
function iS(e) {
	return nS === void 0 && rS(), nS ? nS.createHTML(e) : e;
}
var aS = {
	...Fx,
	inline: !1
}, oS = (e, t, n, r = "") => {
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
}, sS = {
	xmlns: "http://www.w3.org/2000/svg",
	xmlnsXlink: "http://www.w3.org/1999/xlink",
	"aria-hidden": !0,
	role: "img"
}, cS = { display: "inline-block" }, lS = { backgroundColor: "currentColor" }, uS = { backgroundColor: "transparent" }, dS = {
	Image: "var(--svg)",
	Repeat: "no-repeat",
	Size: "100% 100%"
}, fS = {
	WebkitMask: lS,
	mask: lS,
	background: uS
};
for (let e in fS) {
	let t = fS[e];
	for (let n in dS) t[e + n] = dS[n];
}
var pS = {
	...aS,
	inline: !0
};
function mS(e) {
	return e + (e.match(/^[-0-9.]+$/) ? "px" : "");
}
var hS = (e, t, n) => {
	let r = t.inline ? pS : aS, i = Ix(r, t), a = t.mode || "svg", o = {}, s = t.style || {}, c = { ...a === "svg" ? sS : {} };
	if (n) {
		let e = oS(n);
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
				typeof n == "string" && Rx(i, n);
				break;
			case "color":
				o.color = n;
				break;
			case "rotate":
				typeof n == "string" ? i[e] = zx(n) : typeof n == "number" && (i[e] = n);
				break;
			case "ariaHidden":
			case "aria-hidden":
				n !== !0 && n !== "true" && delete c["aria-hidden"];
				break;
			default: r[e] === void 0 && (c[e] = n);
		}
	}
	let l = qx(e, i), u = l.attributes;
	if (i.inline && (o.verticalAlign = "-0.125em"), a === "svg") {
		c.style = {
			...o,
			...s
		}, Object.assign(c, u);
		let e = 0, n = t.id;
		return typeof n == "string" && (n = n.replace(/-/g, "_")), c.dangerouslySetInnerHTML = { __html: iS(Zx(l.body, n ? () => n + "ID" + e++ : "iconifyReact")) }, (0, R.createElement)("svg", c);
	}
	let { body: d, width: f, height: p } = e, m = a === "mask" || a !== "bg" && d.indexOf("currentColor") !== -1, h = Qx(d, {
		...u,
		width: f + "",
		height: p + ""
	});
	return c.style = {
		...o,
		"--svg": tS(h),
		width: mS(u.width),
		height: mS(u.height),
		...cS,
		...m ? lS : uS,
		...s
	}, (0, R.createElement)("span", c);
}, gS = Object.create(null);
function _S(e) {
	let t = e.icon, n = typeof t == "string" ? gS[t] : t;
	return n ? hS({
		...Nx,
		...n
	}, e, typeof t == "string" ? t : void 0) : e.children ? e.children : (0, R.createElement)("span", {});
}
var vS = (0, R.memo)((0, R.forwardRef)((e, t) => _S({
	...e,
	_ref: t
})));
(0, R.memo)((0, R.forwardRef)((e, t) => _S({
	inline: !0,
	...e,
	_ref: t
})));
// ../../../../../.local/share/pnpm/store/v11/links/@iconify-icons/ph/1.2.5/5f23ee915425eea711526672649a7289a1082b8b2ca086b68bfaba13dab16cd6/node_modules/@iconify-icons/ph/siren-thin.js
var yS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M124 16V8a4 4 0 0 1 8 0v8a4 4 0 0 1-8 0Zm76 28a4 4 0 0 0 2.83-1.17l8-8a4 4 0 1 0-5.66-5.66l-8 8A4 4 0 0 0 200 44ZM53.17 42.83a4 4 0 0 0 5.66-5.66l-8-8a4 4 0 0 0-5.66 5.66Zm83.49 33.22a4 4 0 0 0-1.32 7.9C156.24 87.45 172 106.39 172 128a4 4 0 0 0 8 0c0-25.47-18.63-47.8-43.34-51.95ZM228 176v24a12 12 0 0 1-12 12H40a12 12 0 0 1-12-12v-24a12 12 0 0 1 12-12h4v-36a84 84 0 0 1 84-84h.64c46 .34 83.36 38.47 83.36 85v35h4a12 12 0 0 1 12 12ZM52 164h152v-35c0-42.15-33.83-76.69-75.42-77A76 76 0 0 0 52 128Zm168 12a4 4 0 0 0-4-4H40a4 4 0 0 0-4 4v24a4 4 0 0 0 4 4h176a4 4 0 0 0 4-4Z\"/>"
}, bS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M124 136V80a4 4 0 0 1 8 0v56a4 4 0 0 1-8 0Zm104-44.45v72.9a12 12 0 0 1-3.51 8.49l-51.55 51.55a12 12 0 0 1-8.49 3.51h-72.9a12 12 0 0 1-8.49-3.51l-51.55-51.55a12 12 0 0 1-3.51-8.49v-72.9a12 12 0 0 1 3.51-8.49l51.55-51.55A12 12 0 0 1 91.55 28h72.9a12 12 0 0 1 8.49 3.51l51.55 51.55a12 12 0 0 1 3.51 8.49Zm-8 0a4 4 0 0 0-1.17-2.83l-51.55-51.55a4.06 4.06 0 0 0-2.83-1.17h-72.9a4.06 4.06 0 0 0-2.83 1.17L37.17 88.72A4 4 0 0 0 36 91.55v72.9a4 4 0 0 0 1.17 2.83l51.55 51.55a4.06 4.06 0 0 0 2.83 1.17h72.9a4.06 4.06 0 0 0 2.83-1.17l51.55-51.55a4 4 0 0 0 1.17-2.83ZM128 164a8 8 0 1 0 8 8a8 8 0 0 0-8-8Z\"/>"
}, xS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M233.34 190.09L145.88 38.22a20.75 20.75 0 0 0-35.76 0L22.66 190.09a19.52 19.52 0 0 0 0 19.71A20.36 20.36 0 0 0 40.54 220h174.92a20.36 20.36 0 0 0 17.86-10.2a19.52 19.52 0 0 0 .02-19.71Zm-6.94 15.71a12.47 12.47 0 0 1-10.94 6.2H40.54a12.47 12.47 0 0 1-10.94-6.2a11.45 11.45 0 0 1 0-11.72l87.45-151.87a12.76 12.76 0 0 1 21.9 0l87.45 151.87a11.45 11.45 0 0 1 0 11.72ZM124 144v-40a4 4 0 0 1 8 0v40a4 4 0 0 1-8 0Zm12 36a8 8 0 1 1-8-8a8 8 0 0 1 8 8Z\"/>"
}, SS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M128 28a100 100 0 1 0 100 100A100.11 100.11 0 0 0 128 28Zm0 192a92 92 0 1 1 92-92a92.1 92.1 0 0 1-92 92Zm-4-84V80a4 4 0 0 1 8 0v56a4 4 0 0 1-8 0Zm12 36a8 8 0 1 1-8-8a8 8 0 0 1 8 8Z\"/>"
}, CS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M140 176a4 4 0 0 1-4 4a12 12 0 0 1-12-12v-40a4 4 0 0 0-4-4a4 4 0 0 1 0-8a12 12 0 0 1 12 12v40a4 4 0 0 0 4 4a4 4 0 0 1 4 4Zm-16-84a8 8 0 1 0-8-8a8 8 0 0 0 8 8Zm104 36A100 100 0 1 1 128 28a100.11 100.11 0 0 1 100 100Zm-8 0a92 92 0 1 0-92 92a92.1 92.1 0 0 0 92-92Z\"/>"
}, wS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M128 28a100 100 0 1 0 100 100A100.11 100.11 0 0 0 128 28Zm0 192a92 92 0 1 1 92-92a92.1 92.1 0 0 1-92 92Z\"/>"
}, TS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M227 51.15A11.85 11.85 0 0 0 216 44H40a12 12 0 0 0-8.88 20.07l.05.05l67.73 72.31a4 4 0 0 1 1.08 2.74V216a12 12 0 0 0 18.66 10l32-21.33a12 12 0 0 0 5.35-10v-55.5a4 4 0 0 1 1.08-2.74l67.78-72.36A11.85 11.85 0 0 0 227 51.15Zm-8 7.5L151.24 131a12 12 0 0 0-3.24 8.21v55.49a4 4 0 0 1-1.78 3.33l-32 21.33A4 4 0 0 1 108 216v-76.83a12 12 0 0 0-3.24-8.21L37.05 58.67A4 4 0 0 1 40 52h176a4 4 0 0 1 3 6.65Z\"/>"
}, ES = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M228 128a100 100 0 0 1-200 0c0-39.4 22.9-75.37 58.33-91.63a4 4 0 1 1 3.34 7.27C57.07 58.6 36 91.71 36 128a92 92 0 0 0 184 0c0-36.29-21.07-69.4-53.67-84.36a4 4 0 1 1 3.34-7.27C205.1 52.63 228 88.6 228 128Z\"/>"
}, DS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M243.66 126.38c-.34-.76-8.52-18.89-26.83-37.2C199.87 72.22 170.7 52 128 52S56.13 72.22 39.17 89.18c-18.31 18.31-26.49 36.44-26.83 37.2a4.08 4.08 0 0 0 0 3.25c.34.77 8.52 18.89 26.83 37.2c17 17 46.14 37.17 88.83 37.17s71.87-20.21 88.83-37.17c18.31-18.31 26.49-36.43 26.83-37.2a4.08 4.08 0 0 0 0-3.25Zm-32.7 35c-23.07 23-51 34.62-83 34.62s-59.89-11.65-83-34.62A135.71 135.71 0 0 1 20.44 128A135.69 135.69 0 0 1 45 94.62C68.11 71.65 96 60 128 60s59.89 11.65 83 34.62A135.79 135.79 0 0 1 235.56 128A135.71 135.71 0 0 1 211 161.38ZM128 84a44 44 0 1 0 44 44a44.05 44.05 0 0 0-44-44Zm0 80a36 36 0 1 1 36-36a36 36 0 0 1-36 36Z\"/>"
}, OS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M128 28a100 100 0 1 0 100 100A100.11 100.11 0 0 0 128 28Zm92 100a91.67 91.67 0 0 1-24.21 62.13L65.87 60.21A92 92 0 0 1 220 128Zm-184 0a91.67 91.67 0 0 1 24.21-62.13l129.92 129.92A92 92 0 0 1 36 128Z\"/>"
}, kS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M170.83 101.17a4 4 0 0 1 0 5.66l-56 56a4 4 0 0 1-5.66 0l-24-24a4 4 0 0 1 5.66-5.66L112 154.34l53.17-53.17a4 4 0 0 1 5.66 0ZM228 128A100 100 0 1 1 128 28a100.11 100.11 0 0 1 100 100Zm-8 0a92 92 0 1 0-92 92a92.1 92.1 0 0 0 92-92Z\"/>"
}, AS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M224 52H32a12 12 0 0 0-12 12v24a12 12 0 0 0 12 12h4v92a12 12 0 0 0 12 12h160a12 12 0 0 0 12-12v-92h4a12 12 0 0 0 12-12V64a12 12 0 0 0-12-12Zm-12 140a4 4 0 0 1-4 4H48a4 4 0 0 1-4-4v-92h168Zm16-104a4 4 0 0 1-4 4H32a4 4 0 0 1-4-4V64a4 4 0 0 1 4-4h192a4 4 0 0 1 4 4Zm-128 48a4 4 0 0 1 4-4h48a4 4 0 0 1 0 8h-48a4 4 0 0 1-4-4Z\"/>"
}, jS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M220 128a92 92 0 0 1-90.77 92H128a91.47 91.47 0 0 1-63.13-25.1a4 4 0 1 1 5.5-5.82A84 84 0 1 0 68.6 68.57l-.13.12L34.3 100H72a4 4 0 0 1 0 8H24a4 4 0 0 1-4-4V56a4 4 0 0 1 8 0v38.89l35-32A92 92 0 0 1 220 128Z\"/>"
}, MS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M162.83 98.83L133.66 128l29.17 29.17a4 4 0 0 1-5.66 5.66L128 133.66l-29.17 29.17a4 4 0 0 1-5.66-5.66L122.34 128L93.17 98.83a4 4 0 0 1 5.66-5.66L128 122.34l29.17-29.17a4 4 0 1 1 5.66 5.66ZM228 128A100 100 0 1 1 128 28a100.11 100.11 0 0 1 100 100Zm-8 0a92 92 0 1 0-92 92a92.1 92.1 0 0 0 92-92Z\"/>"
}, NS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M216 36H88a4 4 0 0 0-4 4v44H40a4 4 0 0 0-4 4v128a4 4 0 0 0 4 4h128a4 4 0 0 0 4-4v-44h44a4 4 0 0 0 4-4V40a4 4 0 0 0-4-4Zm-52 176H44V92h120Zm48-48h-40V88a4 4 0 0 0-4-4H92V44h120Z\"/>"
}, PS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M148 92a8 8 0 1 1 8 8a8 8 0 0 1-8-8Zm-48-8a8 8 0 1 0 8 8a8 8 0 0 0-8-8Zm144 44a4 4 0 0 1-4 4h-28v12a83.64 83.64 0 0 1-3.87 25.2l25.47 11.13A4 4 0 0 1 232 188a4.09 4.09 0 0 1-1.6-.33l-25-10.95a84 84 0 0 1-154.72 0l-25 10.95A4.09 4.09 0 0 1 24 188a4 4 0 0 1-1.6-7.67l25.47-11.13A83.64 83.64 0 0 1 44 144v-12H16a4 4 0 0 1 0-8h28v-12a83.64 83.64 0 0 1 3.87-25.2L22.4 75.67a4 4 0 0 1 3.2-7.34l25 11a84 84 0 0 1 154.72 0l25-11a4 4 0 1 1 3.2 7.34L208.13 86.8A83.64 83.64 0 0 1 212 112v12h28a4 4 0 0 1 4 4Zm-192-4h152v-12a76 76 0 0 0-152 0Zm72 95.89V132H52v12a76.09 76.09 0 0 0 72 75.89ZM204 132h-72v87.89A76.09 76.09 0 0 0 204 144Z\"/>"
}, FS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M179.94 152.67a53.51 53.51 0 0 1-43.28 43.27a3.68 3.68 0 0 1-.66.06a4 4 0 0 1-.66-7.94c18.18-3.06 33.63-18.51 36.72-36.73a4 4 0 0 1 7.88 1.34ZM212 144a84 84 0 0 1-168 0c0-27 10.71-54.75 31.84-82.43a4 4 0 0 1 6-.44l28.55 27.7l24.15-66.2a4 4 0 0 1 6.31-1.71C162.22 38.69 212 86.24 212 144Zm-8 0c0-50.82-41.73-93.91-63.94-113.23l-24.3 66.6a4 4 0 0 1-6.55 1.5L79.5 70C61.25 95.07 52 119.93 52 144a76 76 0 0 0 152 0Z\"/>"
}, IS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"m196.2 132.81l-51.66-19a3.91 3.91 0 0 1-2.32-2.32l-19-51.66a11.93 11.93 0 0 0-22.38 0l-19 51.66a3.91 3.91 0 0 1-2.32 2.32l-51.66 19a11.93 11.93 0 0 0 0 22.38l51.66 19a3.91 3.91 0 0 1 2.32 2.32l19 51.66a11.93 11.93 0 0 0 22.38 0l19-51.66a3.91 3.91 0 0 1 2.32-2.32l51.66-19a11.93 11.93 0 0 0 0-22.38Zm-2.77 14.87l-51.65 19a11.93 11.93 0 0 0-7.07 7.07l-19 51.65a3.92 3.92 0 0 1-7.36 0l-19-51.65a11.93 11.93 0 0 0-7.07-7.07l-51.65-19a3.92 3.92 0 0 1 0-7.36l51.65-19a11.93 11.93 0 0 0 7.07-7.07l19-51.65a3.92 3.92 0 0 1 7.36 0l19 51.65a11.93 11.93 0 0 0 7.07 7.07l51.65 19a3.92 3.92 0 0 1 0 7.36ZM148 40a4 4 0 0 1 4-4h20V16a4 4 0 0 1 8 0v20h20a4 4 0 0 1 0 8h-20v20a4 4 0 0 1-8 0V44h-20a4 4 0 0 1-4-4Zm96 48a4 4 0 0 1-4 4h-12v12a4 4 0 0 1-8 0V92h-12a4 4 0 0 1 0-8h12V72a4 4 0 0 1 8 0v12h12a4 4 0 0 1 4 4Z\"/>"
}, LS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M236 56v64a4 4 0 0 1-8 0V65.66l-89.17 89.17a4 4 0 0 1-5.66 0L96 117.66l-69.17 69.17a4 4 0 0 1-5.66-5.66l72-72a4 4 0 0 1 5.66 0L136 146.34L222.34 60H168a4 4 0 0 1 0-8h64a4 4 0 0 1 4 4Z\"/>"
}, RS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M170.83 101.17a4 4 0 0 1 0 5.66l-56 56a4 4 0 0 1-5.66 0l-24-24a4 4 0 0 1 5.66-5.66L112 154.34l53.17-53.17a4 4 0 0 1 5.66 0ZM220 48v160a12 12 0 0 1-12 12H48a12 12 0 0 1-12-12V48a12 12 0 0 1 12-12h160a12 12 0 0 1 12 12Zm-8 0a4 4 0 0 0-4-4H48a4 4 0 0 0-4 4v160a4 4 0 0 0 4 4h160a4 4 0 0 0 4-4Z\"/>"
}, zS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M184 36H72a12 12 0 0 0-12 12v176a4 4 0 0 0 6.12 3.39L128 188.72l61.89 38.67a4 4 0 0 0 2.11.61a4.06 4.06 0 0 0 1.94-.5A4 4 0 0 0 196 224V48a12 12 0 0 0-12-12Zm4 180.78l-57.89-36.17a4 4 0 0 0-4.24 0L68 216.78V48a4 4 0 0 1 4-4h112a4 4 0 0 1 4 4Z\"/>"
}, BS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M211.89 119.09a4 4 0 0 0-2.49-2.84l-60.81-22.8l15.33-76.67a4 4 0 0 0-6.84-3.51l-112 120a4 4 0 0 0-1 3.64a4 4 0 0 0 2.49 2.84l60.81 22.8l-15.3 76.67a4 4 0 0 0 6.84 3.51l112-120a4 4 0 0 0 .97-3.64ZM102.68 227l13.24-66.2a4 4 0 0 0-2.52-4.53L55 134.36L153.32 29l-13.24 66.2a4 4 0 0 0 2.52 4.53l58.4 21.91Z\"/>"
}, VS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M168 108h48a12 12 0 0 0 12-12V48a12 12 0 0 0-12-12h-48a12 12 0 0 0-12 12v20h-12a28 28 0 0 0-28 28v28H76v-12a12 12 0 0 0-12-12H32a12 12 0 0 0-12 12v32a12 12 0 0 0 12 12h32a12 12 0 0 0 12-12v-12h40v28a28 28 0 0 0 28 28h12v20a12 12 0 0 0 12 12h48a12 12 0 0 0 12-12v-48a12 12 0 0 0-12-12h-48a12 12 0 0 0-12 12v20h-12a20 20 0 0 1-20-20V96a20 20 0 0 1 20-20h12v20a12 12 0 0 0 12 12ZM68 144a4 4 0 0 1-4 4H32a4 4 0 0 1-4-4v-32a4 4 0 0 1 4-4h32a4 4 0 0 1 4 4Zm96 16a4 4 0 0 1 4-4h48a4 4 0 0 1 4 4v48a4 4 0 0 1-4 4h-48a4 4 0 0 1-4-4Zm0-112a4 4 0 0 1 4-4h48a4 4 0 0 1 4 4v48a4 4 0 0 1-4 4h-48a4 4 0 0 1-4-4Z\"/>"
}, HS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M136 180a8 8 0 1 1-8-8a8 8 0 0 1 8 8Zm-8-104c-19.85 0-36 14.36-36 32v4a4 4 0 0 0 8 0v-4c0-13.23 12.56-24 28-24s28 10.77 28 24s-12.56 24-28 24a4 4 0 0 0-4 4v8a4 4 0 0 0 8 0v-4.2c18-1.77 32-15.36 32-31.8c0-17.64-16.15-32-36-32Zm100 52A100 100 0 1 1 128 28a100.11 100.11 0 0 1 100 100Zm-8 0a92 92 0 1 0-92 92a92.1 92.1 0 0 0 92-92Z\"/>"
}, US = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"m226.83 117.17l-96-96a4 4 0 0 0-5.66 0l-96 96A4 4 0 0 0 32 124h44v28a4 4 0 0 0 4 4h96a4 4 0 0 0 4-4v-28h44a4 4 0 0 0 2.83-6.83ZM176 116a4 4 0 0 0-4 4v28H84v-28a4 4 0 0 0-4-4H41.66L128 29.66L214.34 116Zm4 100a4 4 0 0 1-4 4H80a4 4 0 0 1 0-8h96a4 4 0 0 1 4 4Zm0-32a4 4 0 0 1-4 4H80a4 4 0 0 1 0-8h96a4 4 0 0 1 4 4Z\"/>"
}, WS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"m226.83 117.17l-96-96a4 4 0 0 0-5.66 0l-96 96A4 4 0 0 0 32 124h44v84a12 12 0 0 0 12 12h80a12 12 0 0 0 12-12v-84h44a4 4 0 0 0 2.83-6.83ZM176 116a4 4 0 0 0-4 4v88a4 4 0 0 1-4 4H88a4 4 0 0 1-4-4v-88a4 4 0 0 0-4-4H41.66L128 29.66L214.34 116Z\"/>"
}, GS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M220 160a4 4 0 0 1-4 4H40a4 4 0 0 1 0-8h176a4 4 0 0 1 4 4ZM40 100h176a4 4 0 0 0 0-8H40a4 4 0 0 0 0 8Z\"/>"
}, KS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M227.7 134.47A4 4 0 0 0 224 132h-44V48a12 12 0 0 0-12-12H88a12 12 0 0 0-12 12v84H32a4 4 0 0 0-2.83 6.83l96 96a4 4 0 0 0 5.66 0l96-96a4 4 0 0 0 .87-4.36ZM128 226.34L41.66 140H80a4 4 0 0 0 4-4V48a4 4 0 0 1 4-4h80a4 4 0 0 1 4 4v88a4 4 0 0 0 4 4h38.34Z\"/>"
}, qS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M136 128a8 8 0 1 1-8-8a8 8 0 0 1 8 8Zm-76-8a8 8 0 1 0 8 8a8 8 0 0 0-8-8Zm136 0a8 8 0 1 0 8 8a8 8 0 0 0-8-8Z\"/>"
}, JS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M227.46 214c-16.52-28.56-43-48.06-73.68-55.09a68 68 0 1 0-51.56 0c-30.64 7-57.16 26.53-73.68 55.09a4 4 0 0 0 6.92 4C55 184.19 89.62 164 128 164s73 20.19 92.54 54a4 4 0 0 0 3.46 2a3.93 3.93 0 0 0 2-.54a4 4 0 0 0 1.46-5.46ZM68 96a60 60 0 1 1 60 60a60.07 60.07 0 0 1-60-60Z\"/>"
}, YS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M128 28a100 100 0 1 0 100 100A100.11 100.11 0 0 0 128 28ZM68.87 198.42a68 68 0 0 1 118.26 0a91.8 91.8 0 0 1-118.26 0Zm124.3-5.55a75.61 75.61 0 0 0-44.51-34a44 44 0 1 0-41.32 0a75.61 75.61 0 0 0-44.51 34a92 92 0 1 1 130.34 0ZM128 156a36 36 0 1 1 36-36a36 36 0 0 1-36 36Z\"/>"
}, XS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"m240.49 138.83l-99.32-99.32a11.93 11.93 0 0 0-8.48-3.51H40a4 4 0 0 0-4 4v92.69a11.93 11.93 0 0 0 3.51 8.48l99.32 99.32a12 12 0 0 0 17 0l84.69-84.69a12 12 0 0 0 0-17Zm-5.66 11.31l-84.69 84.69a4 4 0 0 1-5.65 0l-99.32-99.32a4 4 0 0 1-1.17-2.82V44h88.69a4 4 0 0 1 2.82 1.17l99.32 99.32a4 4 0 0 1 0 5.65ZM92 84a8 8 0 1 1-8-8a8 8 0 0 1 8 8Z\"/>"
}, ZS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M227.38 53.86A4 4 0 0 0 224 52H32a4 4 0 0 0-2.7 7l45 41.29l-45.24 49A4 4 0 0 0 32 156h140l-31.56 66.28a4 4 0 0 0 1.89 5.33a3.92 3.92 0 0 0 1.67.39a4 4 0 0 0 3.61-2.28l80-168a4 4 0 0 0-.23-3.86ZM175.76 148H41.14l41.8-45.29a4 4 0 0 0-.24-5.66L42.28 60h175.39Z\"/>"
}, QS = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M194.83 189.18a4 4 0 0 1 0 5.65c-1 1-25.65 25.17-66.83 25.17c-23.93 0-47.35-10.05-67.73-29.08a146.39 146.39 0 0 1-16.27-18V208a4 4 0 0 1-8 0v-48a4 4 0 0 1 4-4h48a4 4 0 0 1 0 8H47.41c10 14.06 38.39 48 80.59 48c37.75 0 60.95-22.6 61.18-22.83a4 4 0 0 1 5.65.01ZM216 44a4 4 0 0 0-4 4v35.07a146.39 146.39 0 0 0-16.27-18C175.35 46.05 151.93 36 128 36c-41.18 0-65.8 24.14-66.83 25.17a4 4 0 0 0 5.65 5.66C67.05 66.6 90.25 44 128 44c42.2 0 70.63 33.94 80.59 48H168a4 4 0 0 0 0 8h48a4 4 0 0 0 4-4V48a4 4 0 0 0-4-4Z\"/>"
}, $S = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M204.23 83.5A107.37 107.37 0 0 0 127.62 52C68.28 52.21 20 101.16 20 161.13V184a12 12 0 0 0 12 12h192a12 12 0 0 0 12-12v-24a107.25 107.25 0 0 0-31.77-76.5ZM228 184a4 4 0 0 1-4 4H111.85l59.38-81.65a4 4 0 1 0-6.46-4.7L102 188H32a4 4 0 0 1-4-4v-22.87a103.42 103.42 0 0 1 .84-13.13H56a4 4 0 0 0 0-8H30.21C39.59 95.66 77.84 61.93 124 60.09V88a4 4 0 0 0 8 0V60.08A100.08 100.08 0 0 1 226 140h-26a4 4 0 0 0 0 8h27.29a101.6 101.6 0 0 1 .71 12Z\"/>"
}, eC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M208 36h-28V24a4 4 0 0 0-8 0v12H84V24a4 4 0 0 0-8 0v12H48a12 12 0 0 0-12 12v160a12 12 0 0 0 12 12h160a12 12 0 0 0 12-12V48a12 12 0 0 0-12-12ZM48 44h28v12a4 4 0 0 0 8 0V44h88v12a4 4 0 0 0 8 0V44h28a4 4 0 0 1 4 4v36H44V48a4 4 0 0 1 4-4Zm160 168H48a4 4 0 0 1-4-4V92h168v116a4 4 0 0 1-4 4Zm-100-92v64a4 4 0 0 1-8 0v-57.53l-10.21 5.11a4 4 0 0 1-3.58-7.16l16-8A4 4 0 0 1 108 120Zm60 28l-24 32h24a4 4 0 0 1 0 8h-32a4 4 0 0 1-3.2-6.4l28.78-38.37A11.88 11.88 0 0 0 164 136a12 12 0 0 0-22.4-6a4 4 0 0 1-6.92-4A20 20 0 0 1 172 136a19.79 19.79 0 0 1-4 12Z\"/>"
}, tC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M128 28a100 100 0 0 0-87.47 148.5l-11.9 35.69a12 12 0 0 0 15.18 15.18l35.69-11.9A100 100 0 1 0 128 28Zm0 192a92 92 0 0 1-46.07-12.35a4.05 4.05 0 0 0-2-.54a3.93 3.93 0 0 0-1.27.21l-37.38 12.46a4 4 0 0 1-5.06-5.06l12.46-37.38a4 4 0 0 0-.33-3.27A92 92 0 1 1 128 220Z\"/>"
}, nC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M206.83 125.17a4 4 0 0 1 0 5.66l-82.06 82a52 52 0 0 1-73.54-73.55l99.29-100.73a36 36 0 1 1 50.94 50.9l-99.3 100.69a20 20 0 1 1-28.3-28.27l83.29-84.68a4 4 0 1 1 5.7 5.61l-83.31 84.7a12 12 0 1 0 16.95 17l99.29-100.69a28 28 0 1 0-39.58-39.63L56.91 144.87a44 44 0 1 0 62.21 62.26l82-82a4 4 0 0 1 5.71.04Z\"/>"
}, rC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M218.35 178c-5.77-10-14.35-37.87-14.35-74a76 76 0 1 0-152 0c0 36.13-8.59 64-14.36 73.95A12 12 0 0 0 48 196h44.23a36 36 0 0 0 71.54 0H208a12 12 0 0 0 10.35-18ZM128 220a28 28 0 0 1-27.71-24h55.42A28 28 0 0 1 128 220Zm83.45-34a3.91 3.91 0 0 1-3.44 2H48a3.91 3.91 0 0 1-3.44-2a4 4 0 0 1 0-4C52 169.17 60 139.32 60 104a68 68 0 1 1 136 0c0 35.31 8 65.17 15.44 78a4 4 0 0 1 .01 4Z\"/>"
}, iC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M134.71 189.19a4 4 0 0 1 0 5.66l-9.94 9.94a52 52 0 0 1-73.56-73.56l24.12-24.12a52 52 0 0 1 71.32-2.1a4 4 0 1 1-5.32 6A44 44 0 0 0 81 112.77l-24.13 24.12a44 44 0 0 0 62.24 62.24l9.94-9.94a4 4 0 0 1 5.66 0Zm70.08-138a52.07 52.07 0 0 0-73.56 0l-9.94 9.94a4 4 0 1 0 5.71 5.68l9.94-9.94a44 44 0 0 1 62.24 62.24L175 143.23a44 44 0 0 1-60.33 1.77a4 4 0 1 0-5.32 6a52 52 0 0 0 71.32-2.1l24.12-24.12a52.07 52.07 0 0 0 0-73.57Z\"/>"
}, aC = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M193.46 62.54a36.06 36.06 0 0 0-50.92 0l-11.65 12.22a4 4 0 0 1-5.78-5.52L136.82 57a44 44 0 1 1 62.29 62.15l-12.35 11.78a4 4 0 1 1-5.52-5.78l12.28-11.72a36 36 0 0 0-.06-50.89Zm-68.35 118.7l-11.65 12.22a36 36 0 0 1-51-50.85l12.28-11.72a4 4 0 0 0-5.52-5.78l-12.33 11.78A44 44 0 1 0 119.18 199l11.71-12.28a4 4 0 1 0-5.78-5.52ZM208 156h-24a4 4 0 0 0 0 8h24a4 4 0 0 0 0-8ZM48 100h24a4 4 0 0 0 0-8H48a4 4 0 0 0 0 8Zm112 80a4 4 0 0 0-4 4v24a4 4 0 0 0 8 0v-24a4 4 0 0 0-4-4ZM96 76a4 4 0 0 0 4-4V48a4 4 0 0 0-8 0v24a4 4 0 0 0 4 4Z\"/>"
}, oC = "Critical / blocking — act immediately", sC = "High urgency — act this shift", cC = "Neutral / inactive metadata", lC = "Low / informational", uC = "Open / actionable / linked", dC = "Triage & new scope (classify)", fC = "In flight — actively changing", pC = "Under review / large initiative", mC = "Resolved / value delivered", X = {
	critical: {
		key: "critical",
		name: "Critical",
		group: "severity",
		color: "#e11d48",
		meaning: oC,
		description: "Service down or data loss. Page on-call now."
	},
	high: {
		key: "high",
		name: "High",
		group: "severity",
		color: "#ea580c",
		meaning: sC,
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
		meaning: lC,
		description: "Minor issue, no material impact."
	},
	trivial: {
		key: "trivial",
		name: "Trivial",
		group: "severity",
		color: "#6b7280",
		meaning: cC,
		description: "Cosmetic or informational only."
	},
	open: {
		key: "open",
		name: "Open",
		group: "status",
		color: "#3578e5",
		meaning: uC,
		description: "Filed and awaiting triage or pickup."
	},
	triage: {
		key: "triage",
		name: "Triage",
		group: "status",
		color: "#7c3aed",
		meaning: dC,
		description: "Being categorised, deduped, and prioritised."
	},
	in_progress: {
		key: "in_progress",
		name: "In progress",
		group: "status",
		color: "#d97706",
		meaning: fC,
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
		meaning: pC,
		description: "Fix proposed; under review."
	},
	blocked: {
		key: "blocked",
		name: "Blocked",
		group: "status",
		color: "#e11d48",
		meaning: oC,
		description: "Waiting on a dependency or decision."
	},
	failed: {
		key: "failed",
		name: "Failed",
		group: "status",
		color: "#e11d48",
		meaning: oC,
		description: "The run errored before finishing."
	},
	resolved: {
		key: "resolved",
		name: "Resolved",
		group: "status",
		color: "#059669",
		meaning: mC,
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
		meaning: cC,
		description: "Done and archived; no further action."
	},
	reopened: {
		key: "reopened",
		name: "Reopened",
		group: "status",
		color: "#d97706",
		meaning: fC,
		description: "Recurred or regressed; back in flow."
	},
	wont_fix: {
		key: "wont_fix",
		name: "Won't fix",
		group: "status",
		color: "#6b7280",
		meaning: cC,
		description: "Acknowledged but will not be addressed."
	},
	duplicate: {
		key: "duplicate",
		name: "Duplicate",
		group: "status",
		color: "#6b7280",
		meaning: cC,
		description: "Already tracked by another issue."
	},
	bug: {
		key: "bug",
		name: "Bug",
		group: "type",
		color: "#e11d48",
		meaning: oC,
		description: "Defect — something behaves incorrectly."
	},
	incident: {
		key: "incident",
		name: "Incident",
		group: "type",
		color: "#ea580c",
		meaning: sC,
		description: "Live operational event tied to on-call."
	},
	feature: {
		key: "feature",
		name: "Feature",
		group: "type",
		color: "#7c3aed",
		meaning: dC,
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
		meaning: uC,
		description: "Discrete unit of work to complete."
	},
	story: {
		key: "story",
		name: "Story",
		group: "type",
		color: "#059669",
		meaning: mC,
		description: "User-facing increment of value."
	},
	epic: {
		key: "epic",
		name: "Epic",
		group: "type",
		color: "#6366f1",
		meaning: pC,
		description: "Large body of work spanning many issues."
	},
	sub_task: {
		key: "sub_task",
		name: "Sub-task",
		group: "type",
		color: "#6b7280",
		meaning: cC,
		description: "Child of a parent issue."
	},
	question: {
		key: "question",
		name: "Question",
		group: "type",
		color: "#0ea5e9",
		meaning: lC,
		description: "Support or clarification request."
	},
	urgent: {
		key: "urgent",
		name: "Urgent",
		group: "priority",
		color: "#e11d48",
		meaning: oC,
		description: "Drop everything; expedite."
	},
	p_high: {
		key: "p_high",
		name: "High",
		group: "priority",
		color: "#ea580c",
		meaning: sC,
		description: "Schedule ahead of normal work."
	},
	normal: {
		key: "normal",
		name: "Normal",
		group: "priority",
		color: "#0ea5e9",
		meaning: lC,
		description: "Default queue order."
	},
	p_low: {
		key: "p_low",
		name: "Low",
		group: "priority",
		color: "#6b7280",
		meaning: cC,
		description: "Pick up when capacity allows."
	},
	no_priority: {
		key: "no_priority",
		name: "No priority",
		group: "priority",
		color: "#6b7280",
		meaning: cC,
		description: "Not yet prioritised."
	},
	assignee: {
		key: "assignee",
		name: "Assignee",
		group: "meta",
		color: "#3578e5",
		meaning: uC,
		description: "Person responsible for the issue."
	},
	reporter: {
		key: "reporter",
		name: "Reporter",
		group: "meta",
		color: "#6b7280",
		meaning: cC,
		description: "Person who filed the issue."
	},
	label: {
		key: "label",
		name: "Label",
		group: "meta",
		color: "#6b7280",
		meaning: cC,
		description: "Free-form tag for filtering."
	},
	milestone: {
		key: "milestone",
		name: "Milestone",
		group: "meta",
		color: "#3578e5",
		meaning: uC,
		description: "Target release or goal."
	},
	sprint: {
		key: "sprint",
		name: "Sprint",
		group: "meta",
		color: "#3578e5",
		meaning: uC,
		description: "Iteration the issue is committed to."
	},
	estimate: {
		key: "estimate",
		name: "Estimate",
		group: "meta",
		color: "#6b7280",
		meaning: cC,
		description: "Story points or effort estimate."
	},
	due_date: {
		key: "due_date",
		name: "Due date",
		group: "meta",
		color: "#6b7280",
		meaning: cC,
		description: "When the issue is due."
	},
	comment: {
		key: "comment",
		name: "Comment",
		group: "meta",
		color: "#6b7280",
		meaning: cC,
		description: "Discussion thread on the issue."
	},
	attachment: {
		key: "attachment",
		name: "Attachment",
		group: "meta",
		color: "#6b7280",
		meaning: cC,
		description: "File or log attached to the issue."
	},
	watch: {
		key: "watch",
		name: "Watch",
		group: "meta",
		color: "#6b7280",
		meaning: cC,
		description: "Subscribe to issue updates."
	},
	linked: {
		key: "linked",
		name: "Linked",
		group: "meta",
		color: "#3578e5",
		meaning: uC,
		description: "Relates-to another issue."
	},
	blocks: {
		key: "blocks",
		name: "Blocks",
		group: "meta",
		color: "#e11d48",
		meaning: oC,
		description: "Blocks or is blocked by another issue."
	}
};
function Z(e, t, { spin: n = !1 } = {}) {
	return ({ color: r, className: i, ...a }) => {
		let o = [n && "animate-spin", i].filter(Boolean).join(" ");
		return /* @__PURE__ */ (0, z.jsx)(vS, {
			icon: e,
			color: r ?? t,
			...o && { className: o },
			...a
		});
	};
}
Z(yS, X.critical.color);
var hC = Z(bS, X.high.color), gC = Z(xS, X.medium.color), _C = Z(SS, X.low.color);
Z(CS, X.trivial.color);
var vC = Z(wS, X.open.color), yC = Z(TS, X.triage.color), bC = Z(ES, X.in_progress.color, { spin: !0 }), xC = Z(DS, X.review.color), SC = Z(HS, X.ask.color);
Z(DS, X.in_review.color), Z(OS, X.blocked.color);
var CC = Z(MS, X.failed.color), wC = Z(kS, X.resolved.color), TC = Z(SS, X.unverified.color), EC = Z(AS, X.closed.color);
Z(jS, X.reopened.color);
var DC = Z(MS, X.wont_fix.color);
Z(NS, X.duplicate.color), Z(PS, X.bug.color), Z(FS, X.incident.color), Z(IS, X.feature.color), Z(LS, X.improvement.color), Z(RS, X.task.color), Z(zS, X.story.color), Z(BS, X.epic.color), Z(VS, X.sub_task.color), Z(HS, X.question.color), Z(US, X.urgent.color), Z(WS, X.p_high.color), Z(GS, X.normal.color), Z(KS, X.p_low.color), Z(qS, X.no_priority.color), Z(JS, X.assignee.color), Z(YS, X.reporter.color);
var OC = Z(XS, X.label.color);
Z(ZS, X.milestone.color), Z(QS, X.sprint.color), Z($S, X.estimate.color);
var kC = Z(eC, X.due_date.color);
Z(tC, X.comment.color), Z(nC, X.attachment.color), Z(rC, X.watch.color), Z(iC, X.linked.color), Z(aC, X.blocks.color);
// src/components/todos/todoDensity.ts
var AC = [{
	value: "comfortable",
	label: "Comfortable",
	icon: Se
}, {
	value: "compact",
	label: "Compact",
	icon: de
}], jC = "gavel.pr-ui.todoDensity.v1";
function MC() {
	return "comfortable";
}
function NC() {
	try {
		let e = localStorage.getItem(jC);
		return e === "compact" || e === "comfortable" ? e : MC();
	} catch {
		return MC();
	}
}
function PC(e) {
	try {
		localStorage.setItem(jC, e);
	} catch {}
}
// src/components/todos/todoLayout.ts
var FC = [{
	value: "split",
	label: "Split",
	icon: _n
}, {
	value: "full",
	label: "Full width",
	icon: sn
}], IC = "gavel.pr-ui.todoLayout.v1";
function LC() {
	return "split";
}
function RC() {
	try {
		let e = localStorage.getItem(IC);
		return e === "split" || e === "full" ? e : LC();
	} catch {
		return LC();
	}
}
function zC(e) {
	try {
		localStorage.setItem(IC, e);
	} catch {}
}
// src/useNow.ts
var BC = Date.now(), VC = /* @__PURE__ */ new Set(), HC = null, UC = !1;
function WC() {
	BC = Date.now();
	for (let e of VC) e();
}
function GC() {
	return typeof document < "u" && document.visibilityState === "hidden";
}
function KC() {
	HC !== null || VC.size === 0 || GC() || (HC = setInterval(WC, 1e3));
}
function qC() {
	HC !== null && (clearInterval(HC), HC = null);
}
function JC() {
	UC || typeof document > "u" || (UC = !0, document.addEventListener("visibilitychange", () => {
		GC() ? qC() : (WC(), KC());
	}));
}
function YC(e) {
	return JC(), VC.add(e), KC(), () => {
		VC.delete(e), VC.size === 0 && qC();
	};
}
function XC() {
	return BC;
}
function ZC() {
	return (0, R.useSyncExternalStore)(YC, XC, XC);
}
// src/components/oneShotQueries.ts
var QC = 3e5;
async function $C(e, t) {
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
async function ew(e, t, n) {
	let r;
	try {
		r = await fetch(e, { signal: t });
	} catch (e) {
		throw t.aborted ? e : Error(`${n}: ${e instanceof Error ? e.message : "request failed"}`, { cause: e });
	}
	if (!r.ok) throw await $C(r, n);
	try {
		return await r.json();
	} catch (e) {
		throw Error(`${n}: invalid JSON response`, { cause: e });
	}
}
function tw() {
	return (0, L.queryOptions)({
		queryKey: Yt.me(),
		queryFn: ({ signal: e }) => ew("/api/me", e, "Failed to load the signed-in user"),
		staleTime: QC
	});
}
var nw = "hidden-github-orgs", rw = "hidden-repo-owners";
function iw(e) {
	return (0, L.queryOptions)({
		queryKey: Yt.filter(e),
		queryFn: async ({ signal: t }) => {
			let n = `Failed to load the ${e} filter`, r = await ew(`/api/filters/${encodeURIComponent(e)}`, t, n);
			if (!Array.isArray(r?.values)) throw Error(`${n}: response omitted its values`);
			return r;
		},
		staleTime: QC
	});
}
function aw() {
	return (0, L.queryOptions)({
		queryKey: [...Yt.orgs(), { includeIgnored: !0 }],
		queryFn: ({ signal: e }) => ew("/api/orgs", e, "Failed to load organizations"),
		staleTime: QC
	});
}
function ow(e, t) {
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
			let r = await ew(`/api/projects/${encodeURIComponent(e)}/actions/schema?action=${t}`, n, `Failed to load ${t} options for ${e}`);
			if (r.schemaVersion !== 2) throw Error(`Unsupported ${t} options schema version ${r.schemaVersion}; reload the updated Gavel UI and server`);
			return r;
		},
		staleTime: QC
	});
}
function sw() {
	return (0, L.queryOptions)({
		queryKey: ["chat", "models"],
		queryFn: async ({ signal: e }) => {
			let t = await ew("/api/chat/models", e, "Failed to load AI models");
			if (!Array.isArray(t) || !t.length) throw Error("AI model catalog is empty or invalid");
			return t;
		},
		staleTime: QC
	});
}
function cw() {
	return (0, L.queryOptions)({
		queryKey: ["chat", "runtimes"],
		queryFn: async ({ signal: e }) => {
			let t = await ew("/api/chat/runtimes", e, "Failed to load AI runtimes");
			if (!Array.isArray(t) || !t.length || t.some((e) => !e?.modes?.length)) throw Error("AI runtime catalog is empty or invalid");
			return Ut(t);
		},
		staleTime: QC
	});
}
function lw(e) {
	return [
		"prs",
		"job-logs",
		e
	];
}
function uw(e, t, n, r = 100) {
	return (0, L.queryOptions)({
		queryKey: [
			...lw(e),
			t,
			n,
			r
		],
		queryFn: async ({ signal: i }) => {
			let a = await ew(`/api/prs/job-logs?repo=${encodeURIComponent(e)}&runId=${t}&jobId=${n}&tail=${r}`, i, `Failed to load logs for job ${n}`);
			if (a.error) throw Error(`Failed to load logs for job ${n}: ${a.error}`);
			return a;
		},
		staleTime: QC
	});
}
function dw(e, t) {
	return (0, L.queryOptions)({
		queryKey: [
			"settings",
			"prompt-detail",
			e,
			t
		],
		queryFn: ({ signal: n }) => ew(`/api/settings/prompts/${encodeURIComponent(e)}?${t}`, n, `Failed to load prompt ${e}`),
		staleTime: QC
	});
}
function fw(e, t) {
	return mw([
		"prs",
		"commit-diff",
		e,
		t
	], `/api/prs/commits/diff?repo=${encodeURIComponent(e)}&sha=${encodeURIComponent(t)}`, `Failed to load diff for commit ${t}`);
}
function pw(e, t, n) {
	return mw([
		"prs",
		"file-diff",
		e,
		t,
		n
	], `/api/prs/files/diff?repo=${encodeURIComponent(e)}&number=${t}&path=${encodeURIComponent(n)}`, `Failed to load diff for ${n}`);
}
function mw(e, t, n) {
	return (0, L.queryOptions)({
		queryKey: e,
		queryFn: async ({ signal: e }) => {
			let r = await ew(t, e, n);
			if (r.error) throw Error(`${n}: ${r.error}`);
			return {
				diff: r.diff || "",
				truncated: !!r.truncated,
				binary: !!r.binary
			};
		},
		staleTime: QC
	});
}
// src/clipboard.ts
async function hw(e) {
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
async function gw(e, t) {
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
function _w(e) {
	return e.flatMap(({ source: e, message: t }, n) => [
		...n > 0 ? [""] : [],
		e,
		t
	]).join("\n");
}
function vw({ errors: e }) {
	let [t, n] = (0, R.useState)(!1), [r, i] = (0, R.useState)("idle"), a = (0, R.useMemo)(() => _w(e), [e]), o = t ? Oe : it;
	if ((0, R.useEffect)(() => {
		if (r === "idle") return;
		let e = window.setTimeout(() => i("idle"), 1800);
		return () => window.clearTimeout(e);
	}, [r]), e.length === 0) return null;
	async function s() {
		try {
			await hw(a), i("copied");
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
				/* @__PURE__ */ (0, z.jsx)(jn, { className: "shrink-0 text-sm" }),
				/* @__PURE__ */ (0, z.jsx)("span", {
					className: "min-w-0 flex-1 font-medium",
					children: e.length === 1 ? "Session error" : `${e.length} session errors`
				}),
				/* @__PURE__ */ (0, z.jsxs)(P, {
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
				children: /* @__PURE__ */ (0, z.jsxs)(P, {
					variant: "ghost",
					type: "button",
					onClick: s,
					"aria-label": "Copy error details",
					className: "inline-flex h-8 items-center gap-1.5 px-2 text-[11px]",
					children: [r === "copied" ? /* @__PURE__ */ (0, z.jsx)(ct, { className: "text-emerald-600" }) : /* @__PURE__ */ (0, z.jsx)(nt, {}), r === "copied" ? "Copied" : r === "error" ? "Copy failed" : "Copy details"]
				})
			}), /* @__PURE__ */ (0, z.jsx)("pre", {
				className: "max-h-56 overflow-auto whitespace-pre-wrap break-words font-mono text-[11px] leading-relaxed",
				children: a
			})]
		})]
	});
}
// src/components/todos/todoQueries.ts
function yw(e) {
	return e.trim();
}
function bw(e) {
	let t = new URLSearchParams();
	return yw(e) && t.set("dir", yw(e)), t;
}
async function xw(e, t, n) {
	try {
		return await fetch(e, { signal: t });
	} catch (e) {
		throw t?.aborted ? e : Error(`${n}\n${e instanceof Error ? e.message : String(e)}`, { cause: e });
	}
}
var Sw = "hidden-projects", Q = {
	list: (e) => [
		"todos",
		"list",
		{ dir: yw(e) }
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
			dir: yw(e),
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
			dir: yw(e),
			ref: t
		}
	],
	sessionStats: (e, t) => [
		"todos",
		"session",
		"stats",
		{
			dir: yw(e),
			sessionId: t
		}
	],
	sessionDetail: (e, t) => [
		"todos",
		"session",
		"detail",
		{
			dir: yw(e),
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
			dir: yw(e),
			ref: t
		}
	],
	commitFiles: (e, t, n = "") => [
		"todos",
		"commits",
		"files",
		{
			dir: yw(e),
			hash: t,
			base: n
		}
	],
	landPlan: (e, t) => [
		"todos",
		"land",
		"plan",
		{
			dir: yw(e),
			ref: t
		}
	],
	commitDiff: (e, t, n, r) => [
		"todos",
		"commits",
		"diff",
		{
			dir: yw(e),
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
			dir: yw(e),
			agent: t ?? ""
		}
	]
};
async function Cw(e, t, n) {
	let r = await xw(e, t, n);
	if (!r.ok) throw await $C(r, n);
	try {
		return await r.json();
	} catch (e) {
		throw Error(`${n}: invalid JSON response`, { cause: e });
	}
}
function ww(e) {
	return (0, L.queryOptions)({
		queryKey: Q.list(e),
		queryFn: ({ signal: t }) => Cw(`/api/todos?${TD(e)}`, t, `Failed to load todos for ${yw(e) || "the default workspace"}`),
		staleTime: Infinity
	});
}
function Tw(e = Sw) {
	return (0, L.queryOptions)({
		queryKey: Q.workspaceList(e),
		queryFn: async ({ signal: t }) => {
			let n = "Failed to load todos", r = await Cw(`/api/todos?exclude=${encodeURIComponent(e)}`, t, n);
			if (!r?.counts || !Array.isArray(r.items)) throw Error(`${n}: response omitted counts or items`);
			let i = r.items.find((e) => !e.dir?.trim());
			if (i) throw Error(`${n}: todo ${i.ref} omitted its workspace directory`);
			return r;
		},
		staleTime: Infinity
	});
}
function Ew(e, t) {
	return Promise.all([e.invalidateQueries({
		queryKey: Q.list(t),
		exact: !0
	}), e.invalidateQueries({
		queryKey: Q.workspaceList(Sw),
		exact: !0
	})]);
}
function Dw(e, t) {
	return (0, L.queryOptions)({
		queryKey: Q.item(e, t),
		queryFn: ({ signal: n }) => {
			let r = bw(e);
			return r.set("ref", t), Cw(`/api/todos/item?${r.toString()}`, n, `Failed to load todo ${t}`);
		},
		staleTime: Infinity,
		refetchInterval: !1,
		refetchIntervalInBackground: !1
	});
}
function Ow(e) {
	return (0, L.queryOptions)({
		queryKey: Q.globalItem(e),
		queryFn: async ({ signal: t }) => {
			let n = await Cw(`/api/todos/item?${new URLSearchParams({ ref: e }).toString()}`, t, `Failed to resolve todo ${e}`);
			if (!n.ref?.trim()) throw Error(`Failed to resolve todo ${e}: response omitted its canonical reference`);
			if (!n.cwd?.trim() && !n.dir?.trim()) throw Error(`Failed to resolve todo ${e}: response omitted its workspace directory`);
			return n;
		},
		staleTime: Infinity
	});
}
function kw(e, t, n) {
	e.setQueryData(Q.item(t, n.ref), n), e.setQueryData(Q.list(t), (e) => e && {
		...e,
		items: e.items.map((e) => e.ref === n.ref ? n : e)
	}), e.setQueryData(Q.workspaceList(Sw), (e) => e && {
		...e,
		items: e.items.map((e) => e.ref === n.ref && e.dir === t.trim() ? {
			...n,
			dir: e.dir
		} : e)
	});
}
async function Aw(e, t, n) {
	let r = bw(e);
	r.set("sessionId", t);
	let i = await xw(`/api/todos/session/stats?${r.toString()}`, n, "Session stats request failed");
	if (!i.ok) throw Error(await gw(i, "Session stats request failed"));
	return i.json();
}
function jw({ dir: e, sessionId: t }) {
	return (0, L.queryOptions)({
		queryKey: Q.sessionStats(e, t),
		queryFn: ({ signal: n }) => Aw(e, t, n),
		staleTime: Infinity,
		refetchInterval: !1
	});
}
async function Mw(e, t, n) {
	let r = new URLSearchParams();
	e.trim() && r.set("dir", e.trim()), r.set("ref", t);
	let i = await xw(`/api/todos/session/detail?${r.toString()}`, n, "Session detail request failed");
	if (!i.ok) throw Error(await gw(i, "Session detail request failed"));
	let a = await i.json().catch((e) => {
		throw Error("Session detail request failed: invalid JSON response", { cause: e });
	});
	if (!Array.isArray(a?.attempts)) throw Error(`Session detail request failed: response has no attempts list: ${JSON.stringify(a).slice(0, 200)}`);
	return a;
}
function Nw(e, t) {
	return (0, L.queryOptions)({
		queryKey: Q.sessionDetail(e, t),
		queryFn: ({ signal: n }) => Mw(e, t, n),
		staleTime: Infinity,
		refetchInterval: !1
	});
}
// src/components/todos/todoMutations.ts
function Pw(e) {
	return e.trim() || "the default workspace";
}
async function Fw(e, t, n) {
	let r;
	try {
		r = await fetch(e, t);
	} catch (e) {
		throw t.signal?.aborted ? e : Error(`${n}: ${e instanceof Error ? e.message : "request failed"}`, { cause: e });
	}
	if (!r.ok) throw await Lw(r, n);
	if (r.status !== 204) try {
		return await r.json();
	} catch (e) {
		throw Error(`${n}: invalid JSON response`, { cause: e });
	}
}
var Iw = class extends Error {
	status;
	constructor(e, t) {
		super(e), this.status = t, this.name = "TodoMutationError";
	}
};
async function Lw(e, t) {
	let n = await (typeof e.clone == "function" ? e.clone() : e).json().catch(() => null);
	for (let r of [n?.error, n?.message]) if (typeof r == "string" && r.trim()) return new Iw(`${t}: ${r.trim()}`, e.status);
	let r = typeof e.text == "function" ? (await e.text().catch(() => "")).trim() : "";
	return new Iw(r ? `${t}: ${r}` : `${t} (${e.status})`, e.status);
}
async function Rw(e) {
	try {
		return {
			status: "success",
			value: await e()
		};
	} catch (e) {
		return e instanceof Iw && e.status < 500 ? {
			status: "rejected",
			error: e.message
		} : {
			status: "unknown",
			error: e instanceof Error ? e.message : "Could not create todo"
		};
	}
}
async function zw(e, t) {
	await Ew(e, t);
}
async function Bw(e, t, n) {
	kw(e, t, n), await zw(e, t);
}
async function Vw(e, t, n) {
	await Promise.all([e.invalidateQueries({
		queryKey: Q.item(t, n),
		exact: !0
	}), zw(e, t)]);
}
async function Hw(e, t, n) {
	let r = [
		Bw(e, t, n),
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
function Uw(e, t, n) {
	let r = Q.item(t, n.ref), i = Q.list(t), a = e.getQueryData(r), o = e.getQueryData(i), s = Q.workspaceList(Sw), c = e.getQueryData(s);
	return kw(e, t, n), () => {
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
async function Ww(e, t, n) {
	e.removeQueries({
		queryKey: Q.item(t, n),
		exact: !0
	}), await zw(e, t);
}
function Gw(e, t = `Failed to create todo in ${Pw(e)}`) {
	let n = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: [
			"todos",
			"create",
			{ dir: e.trim() }
		],
		mutationFn: ({ body: n, headers: r }) => Fw(`/api/todos/new?${TD(e)}`, {
			method: "POST",
			body: n,
			headers: r
		}, t),
		onSuccess: async ({ todo: r }) => {
			if (!r?.ref) throw Error(`${t}: response did not include the created todo`);
			n.setQueryData(Q.item(e, r.ref), r), await zw(n, e);
		}
	});
}
function Kw(e, t = "Failed to update todo") {
	let n = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: [
			"todos",
			"update",
			{ dir: e.trim() }
		],
		mutationFn: ({ body: n, headers: r }) => Fw(`/api/todos/item?${TD(e)}`, {
			method: "PATCH",
			body: n,
			headers: r
		}, t),
		onSuccess: (t) => Bw(n, e, t)
	});
}
function qw(e) {
	let t = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: [
			"todos",
			"archive",
			{ dir: e.trim() }
		],
		mutationFn: ({ ref: t, children: n }) => {
			let r = new URLSearchParams(TD(e));
			return r.set("ref", t), n && r.set("children", n), Fw(`/api/todos/item?${r.toString()}`, { method: "DELETE" }, `Failed to archive todo ${t}`);
		},
		onSuccess: (n, { ref: r }) => Ww(t, e, r)
	});
}
function Jw(e, t) {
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
		mutationFn: ({ ref: t, spec: n, presets: r, runtimeProfile: i, resume: a, force: o }) => Fw(`/api/todos/run?${TD(e)}`, {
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
			await Vw(n, e, t), await n.invalidateQueries({ queryKey: Q.sessionDetail(e, t) });
		}
	});
}
function Yw(e, t, n) {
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
		mutationFn: (n) => Fw(`/api/todos/session/stop?${TD(e)}`, {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({
				ref: t,
				promptRunId: n
			})
		}, "Could not stop the attempt"),
		onSuccess: async () => {
			await Promise.all([
				zw(r, e),
				r.invalidateQueries({ queryKey: Q.sessionStats(e, n ?? "") }),
				r.invalidateQueries({ queryKey: Q.sessionDetail(e, t) })
			]);
		}
	});
}
function Xw(e, t) {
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
		mutationFn: ({ via: n, draft: r, title: i, leaveOut: a }) => Fw("/api/todos/land", {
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
			Vw(n, e, t),
			n.invalidateQueries({ queryKey: Q.sessionDetail(e, t) }),
			n.invalidateQueries({ queryKey: Q.landPlan(e, t) }),
			n.invalidateQueries({ queryKey: Yt.todoPRLinks(e, t) }),
			n.invalidateQueries({ queryKey: Yt.projectGitSummary() }),
			n.invalidateQueries({ predicate: (e) => $t(e.queryKey) })
		])
	});
}
function Zw(e, t) {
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
		mutationFn: (n) => Fw("/api/todos/pr/remove-files", {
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
function Qw(e) {
	let t = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: [
			"todos",
			"github",
			"push",
			{ dir: e.trim() }
		],
		mutationFn: ({ ref: t, force: n, update: r, issue: i }) => Fw("/api/todos/github", {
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
			await Bw(t, e, n);
		}
	});
}
function $w() {
	let e = (0, L.useQueryClient)();
	return (0, L.useMutation)({
		mutationKey: ["todos", "transfer"],
		mutationFn: ({ ref: e, fromDir: t, toDir: n }) => Fw("/api/todos/transfer", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({
				ref: e,
				fromDir: t,
				toDir: n
			})
		}, `Failed to move todo ${e} to ${Pw(n)}`),
		onSuccess: async ({ todo: t }, { ref: n, fromDir: r, toDir: i }) => {
			e.removeQueries({
				queryKey: Q.item(r, n),
				exact: !0
			}), e.setQueryData(Q.item(i, t.ref), t), await Promise.all([zw(e, r), zw(e, i)]);
		}
	});
}
// src/components/todos/VerificationFailureStatus.tsx
function eT({ stats: e, compact: t = !1, onOpen: n }) {
	if (e?.state !== "verification_failed") return null;
	if (!e.verification?.ran || e.verification.state !== "failed") throw Error("Verification failure status requires a failed verification report");
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		role: "status",
		title: e.verification.reason,
		className: `flex shrink-0 items-center gap-2 border-red-500/30 bg-red-500/10 text-xs text-red-700 [[data-theme=dark]_&]:text-red-400 ${t ? "rounded border px-1.5 py-0.5" : "border-b px-3 py-2"}`,
		children: [
			/* @__PURE__ */ (0, z.jsx)(jn, { className: "shrink-0 text-sm" }),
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
			n && /* @__PURE__ */ (0, z.jsx)(P, {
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
var tT = [
	"prs",
	"projects",
	"todos",
	"comments",
	"runs"
], nT = ["runs", "platform"];
function rT(e, t, n) {
	return t === "platform" ? e === "clerk" && n : t === "settings" ? e === "clerk" : e === "clerk" ? tT.includes(t) : !nT.includes(t);
}
function iT(e, t, n = !1) {
	return t.filter((t) => t !== "settings" && rT(e, t, n));
}
function aT(e, t) {
	return rT(e, t, !0) ? t : "prs";
}
function oT(e) {
	return e !== "clerk";
}
function sT(e) {
	return e !== "clerk";
}
function cT(e) {
	return e === "clerk";
}
function lT(e) {
	return e !== "clerk";
}
function uT(e) {
	return e === "clerk";
}
// src/components/todos/TodoSessionTimer.tsx
function dT({ dir: e, sessionId: t, active: n }) {
	let [r, i] = (0, R.useState)(() => Date.now()), a = n && !!t, o = (0, L.useQuery)({
		...jw({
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
function fT(e) {
	let t = Math.max(0, Math.floor(e / 1e3)), n = Math.floor(t / 3600), r = Math.floor(t % 3600 / 60), i = t % 60;
	return n > 0 ? `${n}h ${String(r).padStart(2, "0")}m` : r > 0 ? `${r}m ${String(i).padStart(2, "0")}s` : `${i}s`;
}
function pT(e) {
	return e >= 1e6 ? `${(e / 1e6).toFixed(1)}M` : e >= 1e3 ? `${(e / 1e3).toFixed(1)}k` : String(e);
}
function mT(e) {
	return e <= 0 ? "" : e < .01 ? "<$0.01" : `$${e.toFixed(2)}`;
}
function hT(e, t) {
	return [
		"Cmux",
		e?.trim(),
		t?.trim()
	].filter(Boolean).join(" ");
}
function gT(e, t, n) {
	let r = (0, L.useQuery)({
		queryKey: [...Q.cmuxSurface(e, n), t],
		queryFn: async ({ signal: r }) => {
			let i = new URLSearchParams(TD(e));
			return i.set("sessionId", t), n && i.set("agent", n), Xt({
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
function _T(e) {
	return sT(Qt()) ? /* @__PURE__ */ (0, z.jsx)(vT, { ...e }) : null;
}
function vT({ dir: e, sessionId: t, agent: n, onResume: r, resumeDisabled: i, close: a }) {
	let { surface: s, loading: c } = gT(e, t, n), l = (0, L.useQueryClient)(), { toast: u } = Sn(), d = (0, L.useMutation)({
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
			let r = new URLSearchParams(TD(e));
			return r.set("sessionId", t), n && r.set("agent", n), Fw(`/api/todos/session/focus?${r.toString()}`, { method: "POST" }, "Could not focus cmux session");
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
				children: [/* @__PURE__ */ (0, z.jsx)(Ax, { className: "text-[10px]" }), " Locating cmux terminal…"]
			}) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
				/* @__PURE__ */ (0, z.jsx)("span", {
					className: "block font-mono text-[10px] text-foreground/80",
					children: hT(s?.workspace, s?.surface)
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
		/* @__PURE__ */ (0, z.jsx)(yT, {
			icon: ce,
			label: "Focus in cmux",
			detail: f ? "Terminal closed" : "Bring the terminal to the front",
			disabled: d.isPending || f,
			onClick: () => {
				a(), d.mutate();
			}
		}),
		r && /* @__PURE__ */ (0, z.jsx)(yT, {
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
function yT({ icon: e, label: t, detail: n, disabled: r, onClick: i }) {
	return /* @__PURE__ */ (0, z.jsxs)(P, {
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
var bT = {
	plan: "Plan",
	triage: "Triage",
	run: "Run",
	verify: "Verify"
};
function xT(e) {
	return { label: bT[e] };
}
var ST = {
	pending: {
		icon: te,
		className: "text-muted-foreground"
	},
	running: {
		icon: Ax,
		className: "text-blue-600 dark:text-blue-400"
	},
	waiting: {
		icon: A,
		className: "text-amber-600 dark:text-amber-400"
	},
	succeeded: {
		icon: tt,
		className: "text-emerald-600 dark:text-emerald-400"
	},
	failed: {
		icon: Pt,
		className: "text-red-600 dark:text-red-400"
	},
	cancelled: {
		icon: An,
		className: "text-muted-foreground"
	}
};
function CT(e) {
	return e.state === "running" || e.state === "pending";
}
function wT(e) {
	return e.state === "failed" || e.state === "cancelled" || (e.progress?.failed ?? 0) > 0;
}
function TT(e, t) {
	if (CT(e) && e.started_at) {
		let n = Date.parse(e.started_at);
		if (!Number.isNaN(n)) return Math.max(0, t - n);
	}
	return e.duration_ms ?? 0;
}
function ET(e) {
	let t = e.progress;
	return t ? t.total > 1 ? `${t.done}/${t.total}` : (t.failed ?? 0) > 0 ? `${t.failed} failed` : "" : "";
}
function DT({ run: e }) {
	let t = ZC();
	return /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: fT(TT(e, t)) });
}
function OT({ run: e }) {
	return /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: fT(e.duration_ms ?? 0) });
}
function kT({ todo: e, phase: t }) {
	let n = e.phases?.[t];
	if (!n) return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "text-muted-foreground/50",
		title: `${xT(t).label}: not started`,
		children: "—"
	});
	let r = ST[n.state] ?? ST.pending, i = wT(n) ? ST.failed.icon : r.icon, a = wT(n) ? ST.failed.className : r.className, o = ET(n), s = CT(n), c = s ? !!n.started_at : (n.duration_ms ?? 0) > 0;
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		className: `inline-flex items-center gap-1 whitespace-nowrap text-xs ${a}`,
		title: `${xT(t).label}: ${n.state}${o ? ` · ${o}` : ""}`,
		children: [
			/* @__PURE__ */ (0, z.jsx)(i, { className: "shrink-0 text-[11px]" }),
			o && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "tabular-nums",
				children: o
			}),
			c && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "tabular-nums text-muted-foreground",
				children: s ? /* @__PURE__ */ (0, z.jsx)(DT, { run: n }) : /* @__PURE__ */ (0, z.jsx)(OT, { run: n })
			})
		]
	});
}
function AT({ todo: e, phases: t }) {
	let n = t.map((t) => ({
		phase: t,
		run: e.phases?.[t]
	})).filter((e) => !!e.run);
	return n.length === 0 ? null : /* @__PURE__ */ (0, z.jsx)("span", {
		className: "inline-flex shrink-0 items-center gap-1",
		children: n.map(({ phase: e, run: t }) => {
			let n = wT(t) ? ST.failed : ST[t.state] ?? ST.pending, r = n.icon;
			return /* @__PURE__ */ (0, z.jsx)(r, {
				className: `text-[11px] ${n.className}`,
				title: `${xT(e).label}: ${t.state}`
			}, e);
		})
	});
}
// src/components/todos/todoSort.ts
var jT = [
	{
		value: "priority",
		label: "Priority",
		icon: E
	},
	{
		value: "updated",
		label: "Updated",
		icon: zn
	},
	{
		value: "created",
		label: "Created",
		icon: De
	},
	{
		value: "title",
		label: "Title",
		icon: de
	}
], MT = "gavel.pr-ui.todoSort.v2", NT = {
	low: 0,
	medium: 1,
	high: 2
};
function PT() {
	return {
		column: "priority",
		dir: "desc"
	};
}
function FT(e) {
	if (!e || typeof e != "object") return !1;
	let t = e;
	return jT.some((e) => e.value === t.column) && (t.dir === "asc" || t.dir === "desc");
}
function IT() {
	try {
		let e = localStorage.getItem(MT);
		if (!e) return PT();
		let t = JSON.parse(e);
		return FT(t) ? t : PT();
	} catch {
		return PT();
	}
}
function LT(e) {
	try {
		localStorage.setItem(MT, JSON.stringify(e));
	} catch {}
}
function RT(e) {
	if (!e) return null;
	let t = Date.parse(e);
	return Number.isNaN(t) ? null : t;
}
function zT(e, t, n) {
	return e === t ? 0 : e === null ? 1 : t === null ? -1 : n === "asc" ? e - t : t - e;
}
function BT(e) {
	return (t, n) => {
		let r;
		switch (e.column) {
			case "created":
				r = zT(RT(t.created), RT(n.created), e.dir);
				break;
			case "updated":
				r = zT(RT(t.lastRun ?? t.created), RT(n.lastRun ?? n.created), e.dir);
				break;
			case "title":
				r = e.dir === "asc" ? t.title.localeCompare(n.title) : n.title.localeCompare(t.title);
				break;
			case "priority": r = zT(NT[t.priority] ?? NT.medium, NT[n.priority] ?? NT.medium, e.dir), r === 0 && (r = zT(RT(t.lastRun ?? t.created), RT(n.lastRun ?? n.created), e.dir));
		}
		return r || t.title.localeCompare(n.title);
	};
}
// src/components/todos/todoGroup.ts
var VT = [
	{
		value: "workspace",
		label: "Workspace",
		icon: M
	},
	{
		value: "severity",
		label: "Severity",
		icon: E
	},
	{
		value: "age",
		label: "Age",
		icon: zn
	},
	{
		value: "none",
		label: "None",
		icon: de
	}
], HT = "gavel.pr-ui.todoGroupBy.v1";
function UT() {
	return "workspace";
}
function WT() {
	try {
		let e = localStorage.getItem(HT);
		return e === "workspace" || e === "severity" || e === "age" || e === "none" ? e : UT();
	} catch {
		return UT();
	}
}
function GT(e) {
	try {
		localStorage.setItem(HT, e);
	} catch {}
}
function KT(e) {
	let t = e.created ?? e.lastRun;
	if (!t) return null;
	let n = Date.parse(t);
	return Number.isNaN(n) ? null : n;
}
function qT(e, t) {
	let n = [];
	for (let r of e) for (let e of t[r.dir]?.items ?? []) n.push({
		todo: e,
		workspace: r
	});
	return n;
}
var JT = [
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
function YT(e) {
	let t = e.todo.priority;
	return t === "high" || t === "low" ? t : "medium";
}
var XT = [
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
function ZT(e) {
	if (!e.lastRun) return null;
	let t = Date.parse(e.lastRun);
	return Number.isNaN(t) ? null : t;
}
function QT(e, t) {
	let n = ZT(e.todo);
	if (n === null) return "none";
	let r = (t - n) / 864e5;
	return (XT.find((e) => r < e.maxDays) ?? XT[XT.length - 1]).key;
}
function $T(e, t, n, r = PT()) {
	let i = BT(r);
	if (t === "none") return e.length === 0 ? [] : [{
		key: "all",
		label: "All todos",
		tone: "text-muted-foreground",
		entries: [...e].sort((e, t) => i(e.todo, t.todo))
	}];
	if (t === "severity") return JT.map((t) => ({
		key: t.key,
		label: t.label,
		tone: t.tone,
		entries: e.filter((e) => YT(e) === t.key).sort((e, t) => i(e.todo, t.todo))
	})).filter((e) => e.entries.length > 0);
	let a = /* @__PURE__ */ new Map();
	for (let t of e) {
		let e = QT(t, n), r = a.get(e);
		r || (r = [], a.set(e, r)), r.push(t);
	}
	let o = [];
	for (let e of XT) {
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
var eE = "gavel.pr-ui.todoTimeRange.v1", tE = {
	s: 1e3,
	m: 6e4,
	h: 36e5,
	d: 864e5,
	w: 6048e5,
	M: 2592e6,
	y: 31536e6
};
function nE(e, t) {
	let n = e.trim();
	if (n === "" || n === "now") return n === "now" ? t : null;
	let r = /^now([+-])(\d+)([smhdwMy])$/.exec(n);
	if (r) {
		let [, e, n, i] = r, a = Number(n) * tE[i];
		return e === "-" ? t - a : t + a;
	}
	let i = Date.parse(n);
	return Number.isNaN(i) ? null : i;
}
function rE(e, t) {
	return e ? {
		from: nE(e.from, t),
		to: nE(e.to, t)
	} : null;
}
function iE(e, t) {
	let n = KT(e);
	return !(n === null || t.from !== null && n < t.from || t.to !== null && n > t.to);
}
function aE() {
	try {
		let e = localStorage.getItem(eE);
		if (!e) return null;
		let t = JSON.parse(e);
		return t && typeof t.from == "string" && typeof t.to == "string" ? t : null;
	} catch {
		return null;
	}
}
function oE(e) {
	try {
		e ? localStorage.setItem(eE, JSON.stringify(e)) : localStorage.removeItem(eE);
	} catch {}
}
// src/components/todos/tagPalette.ts
var sE = [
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
], cE = {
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
}, lE = {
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
function uE(e) {
	return sE.includes(e);
}
function dE(e) {
	return cE[uE(e) ? e : "slate"];
}
function fE(e) {
	return lE[uE(e) ? e : "slate"];
}
function pE(e) {
	return e.trim().toLowerCase();
}
function mE(e) {
	let t = pE(e), n = t.search(/[:/]/);
	return n > 0 ? t.slice(0, n) : "";
}
function hE(e) {
	return sE[tx(mE(e) || pE(e)) % sE.length];
}
// src/components/todos/tagResolve.ts
var gE = [
	"status:",
	"priority:",
	"session:"
];
function _E(e) {
	return gE.some((t) => e.startsWith(t));
}
function vE(e, t = !1) {
	let n = /* @__PURE__ */ new Map();
	for (let t of e) n.set(pE(t.name), t);
	let r = /* @__PURE__ */ new Map();
	return {
		resolve: (e) => {
			let t = pE(e), i = r.get(t);
			if (i) return i;
			let a = mE(t), o = a ? t.slice(a.length + 1) : t, s = n.get(t), c = s ? void 0 : a ? n.get(a) : void 0, l = s ?? c, u = l ? {
				token: t,
				key: a || void 0,
				value: o,
				color: l.color || hE(t),
				icon: l.icon || void 0,
				iconify: l.iconify || void 0,
				description: l.description,
				defined: !0
			} : {
				token: t,
				key: a || void 0,
				value: o,
				color: hE(t),
				defined: !1
			};
			return r.set(t, u), u;
		},
		defs: e,
		loading: t
	};
}
function yE(e) {
	return (e.labels ?? []).map((e) => e.trim()).filter((e) => e && !_E(e));
}
function bE(e) {
	return (e.labels ?? []).map((e) => e.trim()).filter((e) => e && _E(e));
}
function xE(e, t = {}) {
	let n = new Set(e.defs.map((e) => pE(e.name))), r = Object.keys(t).map(pE).filter((e) => e && !n.has(e) && !_E(e)).map((t) => {
		let n = e.resolve(t);
		return {
			name: t,
			color: String(n.color),
			scope: "derived"
		};
	});
	return [...e.defs, ...r];
}
function SE(e) {
	let t = /* @__PURE__ */ new Set();
	for (let n of yE(e)) {
		let e = pE(n);
		t.add(e);
		let r = mE(e);
		r && t.add(r);
	}
	return [...t];
}
// src/components/todos/todoFilter.ts
var CE = "completed", wE = [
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
], TE = [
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
], EE = [{
	key: "linked",
	label: "Linked"
}, {
	key: "unlinked",
	label: "Not linked"
}], DE = "gavel.pr-ui.todoFilters.v3", OE = "gavel.pr-ui.todoFilters.v2", kE = "gavel.pr-ui.todoFilter.v1";
function AE() {
	return {
		statuses: { [CE]: "exclude" },
		priorities: {},
		external: {},
		tags: {},
		workspaces: {}
	};
}
function jE(e, t) {
	let n = t.trim().toLowerCase();
	return !n || e.title.toLowerCase().includes(n) || (e.shortId || "").toLowerCase().includes(n) || (e.ref || "").toLowerCase().includes(n) || (e.id || "").toLowerCase().includes(n) || (e.sessionId || "").toLowerCase().includes(n) || (e.labels || []).some((e) => e.toLowerCase().includes(n));
}
function ME(e) {
	return !!e.parentId;
}
function NE(e) {
	return e.priority === "high" || e.priority === "low" ? e.priority : "medium";
}
function PE(e) {
	return e.externalIssue ? "linked" : "unlinked";
}
function FE(e, t, n) {
	return !(!mx(t.statuses, [e.status]) || !mx(t.priorities, [NE(e)]) || !mx(t.external, [PE(e)]) || !mx(t.tags ?? {}, SE(e)) || n && !iE(e, n));
}
function IE(e, t) {
	return mx(e.workspaces ?? {}, [t]);
}
function LE(e, t, n) {
	return IE(t, e.workspace.dir) && FE(e.todo, t, n);
}
function RE(e, t) {
	return mx(e, [t]);
}
function zE(e, t) {
	let n = { ...e };
	return n[t] === "exclude" ? delete n[t] : n[t] = "exclude", n;
}
function BE(e, t) {
	let n = Object.entries(e);
	return n.length === 1 && n[0][0] === t && n[0][1] === "include";
}
function VE(e, t) {
	return BE(e, t) ? AE().statuses : { [t]: "include" };
}
function HE(e) {
	return !e || typeof e != "object" || Array.isArray(e) ? !1 : Object.values(e).every((e) => e === "include" || e === "exclude");
}
function UE() {
	let e = localStorage.getItem(kE);
	if (!e) return null;
	localStorage.removeItem(kE);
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
function WE() {
	let e = localStorage.getItem(OE);
	if (!e) return null;
	localStorage.removeItem(OE);
	let t = JSON.parse(e);
	if (!t || typeof t != "object") return null;
	let { statuses: n, priorities: r, external: i } = t;
	return !HE(n) || !HE(r) || !HE(i) ? null : {
		statuses: n,
		priorities: r,
		external: i,
		tags: {},
		workspaces: {}
	};
}
function GE() {
	try {
		let e = localStorage.getItem(DE);
		if (e) {
			let t = JSON.parse(e);
			if (t && typeof t == "object") {
				let { statuses: e, priorities: n, external: r, tags: i, workspaces: a } = t;
				if (HE(e) && HE(n) && HE(r)) return {
					statuses: e,
					priorities: n,
					external: r,
					tags: HE(i) ? i : {},
					workspaces: HE(a) ? a : {}
				};
			}
			return AE();
		}
		return WE() ?? UE() ?? AE();
	} catch {
		return AE();
	}
}
function KE(e) {
	try {
		localStorage.setItem(DE, JSON.stringify(e));
	} catch {}
}
// ../../../../../.local/share/pnpm/store/v11/links/@iconify-icons/ph/1.2.5/5f23ee915425eea711526672649a7289a1082b8b2ca086b68bfaba13dab16cd6/node_modules/@iconify-icons/ph/lock-key-thin.js
var qE = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M208 84h-36V56a44 44 0 0 0-88 0v28H48a12 12 0 0 0-12 12v112a12 12 0 0 0 12 12h160a12 12 0 0 0 12-12V96a12 12 0 0 0-12-12ZM92 56a36 36 0 0 1 72 0v28H92Zm120 152a4 4 0 0 1-4 4H48a4 4 0 0 1-4-4V96a4 4 0 0 1 4-4h160a4 4 0 0 1 4 4Zm-84-92a24 24 0 0 0-4 47.66V184a4 4 0 0 0 8 0v-20.34a24 24 0 0 0-4-47.66Zm0 40a16 16 0 1 1 16-16a16 16 0 0 1-16 16Z\"/>"
}, JE = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M104 36H56a12 12 0 0 0-12 12v160a12 12 0 0 0 12 12h48a12 12 0 0 0 12-12V48a12 12 0 0 0-12-12ZM52 76h56v104H52Zm4-32h48a4 4 0 0 1 4 4v20H52V48a4 4 0 0 1 4-4Zm48 168H56a4 4 0 0 1-4-4v-20h56v20a4 4 0 0 1-4 4Zm123.74-16.62L194.55 37.57a12 12 0 0 0-14.25-9.3l-46.81 10.05a12.1 12.1 0 0 0-9.23 14.3l33.19 157.81a12 12 0 0 0 14.25 9.3l46.81-10.06a12.08 12.08 0 0 0 9.23-14.29Zm-83.21-85.27l54.63-11.73l15 71.07l-54.63 11.74Zm-6.64-31.56l54.64-11.74l5 23.74l-54.64 11.73Zm-2.71-32.4L182 36.09a4 4 0 0 1 .84-.09a3.94 3.94 0 0 1 2.14.64a4 4 0 0 1 1.76 2.58L190.88 59l-54.64 11.72L132.09 51a4.07 4.07 0 0 1 3.09-4.85Zm81.65 155.7L170 211.91a4 4 0 0 1-3-.55a4 4 0 0 1-1.76-2.58L161.12 189l54.64-11.73l4.15 19.73a4.07 4.07 0 0 1-3.08 4.85Z\"/>"
}, YE = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M218.27 201.83L156 98V36h12a4 4 0 0 0 0-8H88a4 4 0 0 0 0 8h12v62L37.73 201.83A12 12 0 0 0 48 220h160a12 12 0 0 0 10.29-18.17ZM107.43 101.2a4.07 4.07 0 0 0 .57-2.06V36h40v63.14a4.07 4.07 0 0 0 .57 2.06l41 68.33c-12.76 3.94-32.54 4.68-59.75-9.1c-18-9.14-35-13.24-50.54-12.29ZM211.46 210a3.94 3.94 0 0 1-3.48 2H48a4 4 0 0 1-3.43-6.06l29.53-49.21c15.54-2.43 33.05 1.21 52.07 10.84C144.54 176.86 160 180 172.42 180a65 65 0 0 0 21.36-3.46l17.63 29.38a3.92 3.92 0 0 1 .05 4.08Z\"/>"
}, XE = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M248.5 114.81L181.05 46.9A92.1 92.1 0 0 0 50.9 47L37.12 61.18a4 4 0 1 0 5.75 5.56L56.6 52.56a83.75 83.75 0 0 1 22.34-16L130.34 88l-98.83 98.82a12 12 0 0 0 0 17l20.69 20.66a12 12 0 0 0 17 0l98.8-98.85l17.17 17.18l17.66 17.66a12 12 0 0 0 17 0l28.69-28.69a12 12 0 0 0-.02-16.97Zm-185 104a4 4 0 0 1-5.66 0l-20.67-20.67a4 4 0 0 1 0-5.66L108 121.63L134.34 148Zm101.67-101.66L140 142.32L113.65 116l25.18-25.2a4 4 0 0 0 0-5.66l-52-52a84.11 84.11 0 0 1 88.52 19.38l47 47.35L188 134.32l-17.17-17.17a4 4 0 0 0-5.66 0Zm77.66 9l-28.68 28.69a4 4 0 0 1-5.66 0L193.66 140l34.39-34.4l14.78 14.88a4 4 0 0 1 0 5.64Z\"/>"
}, ZE = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M198 56.74A99.31 99.31 0 0 0 128 28h-1a100 100 0 0 0-99 100c0 41.22 25.55 75.85 66.69 90.38a28.34 28.34 0 0 0 9.42 1.63A28 28 0 0 0 132 192a20 20 0 0 1 20-20h46.21a27.84 27.84 0 0 0 27.3-21.76a100.37 100.37 0 0 0 2.49-23.1a99.26 99.26 0 0 0-30-70.4Zm19.74 91.72A19.89 19.89 0 0 1 198.21 164H152a28 28 0 0 0-28 28a20 20 0 0 1-26.64 18.83C59.51 197.46 36 165.72 36 128a92 92 0 0 1 91.05-92h.95a92 92 0 0 1 89.72 112.46ZM136 76a8 8 0 1 1-8-8a8 8 0 0 1 8 8Zm-44 24a8 8 0 1 1-8-8a8 8 0 0 1 8 8Zm0 56a8 8 0 1 1-8-8a8 8 0 0 1 8 8Zm88-56a8 8 0 1 1-8-8a8 8 0 0 1 8 8Z\"/>"
}, QE = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M128 28a100 100 0 1 0 100 100A100.11 100.11 0 0 0 128 28Zm87.64 128h-46.15a157.43 157.43 0 0 0 0-56h46.15a92.09 92.09 0 0 1 0 56ZM128 220a3.76 3.76 0 0 1-2.78-1.23c-13.65-14.7-23.52-33.72-28.81-54.77h63.18c-5.29 21.05-15.16 40.07-28.81 54.77A3.76 3.76 0 0 1 128 220Zm-33.35-64a149.25 149.25 0 0 1 0-56h66.7a149.25 149.25 0 0 1 0 56ZM128 36a3.76 3.76 0 0 1 2.78 1.23C144.43 51.93 154.3 71 159.59 92H96.41c5.29-21 15.16-40.07 28.81-54.77A3.76 3.76 0 0 1 128 36Zm84.66 56h-44.85c-4.91-20.73-14-39.72-26.66-55.06A92.3 92.3 0 0 1 212.66 92Zm-97.81-55.06C102.22 52.28 93.1 71.27 88.19 92H43.34a92.3 92.3 0 0 1 71.51-55.06ZM40.36 100h46.15a157.43 157.43 0 0 0 0 56H40.36a92.09 92.09 0 0 1 0-56Zm3 64h44.83c4.91 20.73 14 39.72 26.66 55.06A92.3 92.3 0 0 1 43.34 164Zm97.81 55.06c12.63-15.34 21.75-34.33 26.66-55.06h44.85a92.3 92.3 0 0 1-71.53 55.06Z\"/>"
}, $E = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M220 64a28 28 0 1 0-32 27.71V104a20 20 0 0 1-20 20H96a27.9 27.9 0 0 0-20 8.43V91.71a28 28 0 1 0-8 0v72.58a28 28 0 1 0 8 0V152a20 20 0 0 1 20-20h72a28 28 0 0 0 28-28V91.71A28 28 0 0 0 220 64ZM52 64a20 20 0 1 1 20 20a20 20 0 0 1-20-20Zm40 128a20 20 0 1 1-20-20a20 20 0 0 1 20 20ZM192 84a20 20 0 1 1 20-20a20 20 0 0 1-20 20Z\"/>"
}, eD = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M243.33 125.78L197.7 57.34a12 12 0 0 0-10-5.34H40a12 12 0 0 0-12 12v128a12 12 0 0 0 12 12h147.72a12 12 0 0 0 10-5.34l45.63-68.44a4 4 0 0 0-.02-4.44Zm-52.28 68.44a4 4 0 0 1-3.33 1.78H40a4 4 0 0 1-4-4V64a4 4 0 0 1 4-4h147.72a4 4 0 0 1 3.33 1.78L235.19 128Z\"/>"
}, tD = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M148 224a4 4 0 0 1-4 4h-32a4 4 0 0 1 0-8h32a4 4 0 0 1 4 4Zm-20-116a8 8 0 1 0-8-8a8 8 0 0 0 8 8Zm91.72 47l-12.37 55.6a11.9 11.9 0 0 1-7.72 8.71a12.17 12.17 0 0 1-4 .69a11.94 11.94 0 0 1-7.43-2.6L159.85 196h-63.7l-28.34 21.4a11.94 11.94 0 0 1-7.43 2.6a12.17 12.17 0 0 1-4-.69a11.9 11.9 0 0 1-7.72-8.71L36.28 155a12 12 0 0 1 2.5-10.28l29.35-35.23c3.3-53.33 41.83-86.68 52.52-94.94a12 12 0 0 1 14.7 0c10.69 8.26 49.22 41.61 52.52 94.94l29.35 35.23a12 12 0 0 1 2.5 10.28ZM97.11 188h61.78C214.07 92.49 145 32.05 130.46 20.84a4 4 0 0 0-4.92 0C111 32.05 41.93 92.49 97.11 188Zm-7.52 2.93C75.12 165.56 68.93 142.52 68 122.06L44.92 149.8a4 4 0 0 0-.83 3.43l12.36 55.63a4 4 0 0 0 6.41 2.26l.09-.07Zm121.49-41.13L188 122.06c-.89 20.46-7.08 43.5-21.55 68.87l26.64 20.12l.09.07a4 4 0 0 0 6.41-2.26l12.36-55.63a4 4 0 0 0-.87-3.43Z\"/>"
}, nD = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M192.14 42.55C174.94 33.17 152.16 28 128 28s-46.94 5.17-64.14 14.55C45.89 52.35 36 65.65 36 80v96c0 14.35 9.89 27.65 27.86 37.45c17.2 9.38 40 14.55 64.14 14.55s46.94-5.17 64.14-14.55c18-9.8 27.86-23.1 27.86-37.45V80c0-14.35-9.89-27.65-27.86-37.45ZM212 176c0 11.29-8.41 22.1-23.69 30.43C172.27 215.18 150.85 220 128 220s-44.27-4.82-60.31-13.57C52.41 198.1 44 187.29 44 176v-26.52c4.69 5.93 11.37 11.34 19.86 16c17.2 9.38 40 14.55 64.14 14.55s46.94-5.17 64.14-14.55c8.49-4.63 15.17-10 19.86-16Zm0-48c0 11.29-8.41 22.1-23.69 30.43C172.27 167.18 150.85 172 128 172s-44.27-4.82-60.31-13.57C52.41 150.1 44 139.29 44 128v-26.52c4.69 5.93 11.37 11.34 19.86 16c17.2 9.38 40 14.55 64.14 14.55s46.94-5.17 64.14-14.55c8.49-4.63 15.17-10 19.86-16Zm-23.69-17.57C172.27 119.18 150.85 124 128 124s-44.27-4.82-60.31-13.57C52.41 102.1 44 91.29 44 80s8.41-22.1 23.69-30.43C83.73 40.82 105.15 36 128 36s44.27 4.82 60.31 13.57C203.59 57.9 212 68.71 212 80s-8.41 22.1-23.69 30.43Z\"/>"
}, rD = {
	width: 256,
	height: 256,
	body: "<path fill=\"currentColor\" d=\"M208 44H48a12 12 0 0 0-12 12v58.77c0 86.87 73.54 115.7 88.28 120.6a11.65 11.65 0 0 0 7.44 0c14.74-4.9 88.28-33.73 88.28-120.6V56a12 12 0 0 0-12-12Zm4 70.79c0 81.38-69 108.41-82.8 113a3.53 3.53 0 0 1-2.4 0C113 223.2 44 196.17 44 114.79V56a4 4 0 0 1 4-4h160a4 4 0 0 1 4 4Zm-41.17-13.62a4 4 0 0 1 0 5.66l-56 56a4 4 0 0 1-5.66 0l-24-24a4 4 0 0 1 5.66-5.66L112 154.34l53.17-53.17a4 4 0 0 1 5.66 0Z\"/>"
}, iD = {
	debug: PS,
	lock: qE,
	docs: JE,
	performance: BS,
	test: YE,
	refactor: XE,
	style: ZE,
	http: QE,
	ci: $E,
	warning: xS,
	rocket: tD,
	database: nD,
	security: rD,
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
	question: HS,
	cleanup: {
		width: 256,
		height: 256,
		body: "<path fill=\"currentColor\" d=\"M233.75 220.4C209.76 208.75 196 183.82 196 152v-17.28a12 12 0 0 0-7.56-11.15l-24.89-9.83a12 12 0 0 1-6.71-15.55l21.33-53a23.88 23.88 0 0 0-31.93-31a24.72 24.72 0 0 0-12.62 13.11l-21 53.1A12 12 0 0 1 97 87.13L71.63 76.84a12 12 0 0 0-13 2.73C38.3 100.45 28 124.82 28 152a107.5 107.5 0 0 0 30.07 74.77A4 4 0 0 0 61 228h171a4 4 0 0 0 1.75-7.6ZM64.34 85.15a3.94 3.94 0 0 1 4.3-.89L94 94.55a20 20 0 0 0 26-11.2l21-53c3.39-8.16 12.61-12.35 20.58-9.35a16 16 0 0 1 9.19 21.16l-21.36 53.06a20 20 0 0 0 11.18 26l24.9 9.83a4 4 0 0 1 2.51 3.72V152c0 2.36.08 4.69.22 7l-138.5-55.4a110.84 110.84 0 0 1 14.62-18.45ZM113.56 220a91.35 91.35 0 0 1-26.66-45a4 4 0 0 0-7.75 2a100.21 100.21 0 0 0 23.09 43H62.68A99.5 99.5 0 0 1 36 152a89.37 89.37 0 0 1 9.73-41.4l143.4 57.4c3.22 22 13.23 40.09 28.8 52Z\"/>"
	},
	feature: IS,
	tag: eD
}, aD = Object.keys(iD);
function oD(e) {
	return function(t) {
		return /* @__PURE__ */ (0, z.jsx)(vS, {
			icon: e,
			...t
		});
	};
}
var sD = [{
	value: "",
	label: "No icon",
	icon: se
}, ...aD.map((e) => ({
	value: e,
	label: e,
	icon: oD(iD[e])
}))];
function cD(e) {
	return e != null && e in iD;
}
function lD(e, t) {
	return function({ className: n }) {
		return /* @__PURE__ */ (0, z.jsx)(uD, {
			iconKey: e,
			iconify: t,
			className: n
		});
	};
}
function uD({ iconKey: e, iconify: t, className: n }) {
	return cD(e) ? /* @__PURE__ */ (0, z.jsx)(vS, {
		icon: iD[e],
		className: n,
		"aria-hidden": "true"
	}) : t ? /* @__PURE__ */ (0, z.jsx)(dD, {
		name: t,
		className: n
	}) : null;
}
function dD({ name: e, className: t }) {
	let n = mD();
	return n ? /* @__PURE__ */ (0, z.jsx)(n, {
		name: e,
		className: t
	}) : null;
}
var fD = null;
function pD(e) {
	fD = e;
}
function mD() {
	return fD;
}
// src/components/todos/TagPicker.tsx
function hD({ candidates: e, counts: t = {}, index: n, onPick: r, onClose: i, allowCreate: a = !0, placeholder: o = "Filter tags…", emptyLabel: s = "No tags left to add." }) {
	let [c, l] = (0, R.useState)(""), u = (0, R.useRef)(null), d = (0, R.useId)();
	(0, R.useEffect)(() => {
		function e(e) {
			u.current?.contains(e.target) || i();
		}
		return document.addEventListener("mousedown", e), () => document.removeEventListener("mousedown", e);
	}, [i]);
	let f = (0, R.useMemo)(() => {
		let n = pE(c);
		return e.filter((e) => !n || e.name.includes(n)).sort((e, n) => (t[n.name] ?? 0) - (t[e.name] ?? 0) || e.name.localeCompare(n.name));
	}, [
		e,
		t,
		c
	]), p = pE(c), m = a && p !== "" && !f.some((e) => e.name === p);
	function h(e) {
		let t = pE(e);
		t && (r(t), l(""));
	}
	let g = {
		token: p,
		value: p,
		color: hE(p),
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
					children: [/* @__PURE__ */ (0, z.jsx)(gD, { tag: n.resolve(e.name) }), (t[e.name] ?? 0) > 0 && /* @__PURE__ */ (0, z.jsx)("span", {
						className: "ml-auto shrink-0 text-[10px] text-muted-foreground",
						children: t[e.name]
					})]
				}, e.name)), f.length === 0 && !m && /* @__PURE__ */ (0, z.jsx)("p", {
					className: "px-1.5 py-3 text-center text-[11px] text-muted-foreground",
					children: s
				})]
			}),
			m && /* @__PURE__ */ (0, z.jsxs)(P, {
				variant: "ghost",
				onClick: () => h(p),
				className: "mt-1 flex w-full items-center justify-start gap-2 rounded border-t border-border px-1.5 py-1 pt-1.5 text-left hover:bg-muted",
				children: [/* @__PURE__ */ (0, z.jsx)("span", {
					className: "shrink-0 text-[11px] text-muted-foreground",
					children: "Create"
				}), /* @__PURE__ */ (0, z.jsx)(gD, { tag: g })]
			})
		]
	});
}
// src/components/todos/TodoTag.tsx
function gD({ tag: e, size: t = "xs", showKey: n = !0, glyphOnly: r = !1, className: i = "" }) {
	let a = e.description ? `${e.token} — ${e.description}` : e.token, o = n ? e.token : e.value;
	return r ? /* @__PURE__ */ (0, z.jsx)("span", {
		className: `inline-flex shrink-0 items-center ${fE(e.color)} ${i}`,
		title: a,
		"data-tag": e.token,
		children: /* @__PURE__ */ (0, z.jsx)(uD, {
			iconKey: e.icon,
			iconify: e.iconify,
			className: "text-[13px]"
		})
	}) : /* @__PURE__ */ (0, z.jsxs)("span", {
		className: `inline-flex max-w-[14rem] shrink-0 items-center gap-1 rounded font-medium ${t === "xxs" ? "px-1.5 py-0 text-[10px]" : "px-2 py-0.5 text-[11px]"} ${dE(e.color)} ${i}`,
		title: a,
		"data-tag": e.token,
		children: [/* @__PURE__ */ (0, z.jsx)(uD, {
			iconKey: e.icon,
			iconify: e.iconify,
			className: "shrink-0 text-[12px]"
		}), /* @__PURE__ */ (0, z.jsx)("span", {
			className: "truncate",
			children: o
		})]
	});
}
function _D({ labels: e, index: t, max: n = 6, size: r = "xs", showKey: i = !0, glyphOnly: a = !1, className: o = "" }) {
	if (e.length === 0) return null;
	let s = e.slice(0, n), c = e.length - s.length;
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		className: `inline-flex min-w-0 items-center gap-1 ${o}`,
		children: [s.map((e) => /* @__PURE__ */ (0, z.jsx)(gD, {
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
function vD({ todo: e, index: t, counts: n = {}, disabled: r = !1, onChange: i }) {
	let a = bE(e);
	return /* @__PURE__ */ (0, z.jsx)(yD, {
		labels: yE(e),
		index: t,
		counts: n,
		disabled: r,
		onChange: (e) => i([...a, ...e]),
		emptyLabel: "This todo already has every defined tag."
	});
}
function yD({ labels: e, index: t, counts: n = {}, disabled: r = !1, onChange: i, emptyLabel: a = "Every defined tag is already added." }) {
	let [o, s] = (0, R.useState)(!1);
	function c(t) {
		s(!1);
		let n = pE(t);
		n && !e.some((e) => pE(e) === n) && i([...e, n]);
	}
	let l = xE(t, n).filter((t) => !e.some((e) => pE(e) === t.name));
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "relative inline-flex flex-wrap items-center gap-1",
		children: [e.map((n) => /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "group inline-flex items-center",
			children: [/* @__PURE__ */ (0, z.jsx)(gD, { tag: t.resolve(n) }), !r && /* @__PURE__ */ (0, z.jsx)(P, {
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
			children: [/* @__PURE__ */ (0, z.jsx)(P, {
				type: "button",
				size: "icon",
				variant: "ghost",
				title: "Add tag",
				"aria-label": "Add tag",
				"aria-expanded": o,
				onClick: () => s((e) => !e),
				className: "h-5 w-5 text-muted-foreground hover:text-foreground",
				children: /* @__PURE__ */ (0, z.jsx)(De, { className: "text-[10px]" })
			}), o && /* @__PURE__ */ (0, z.jsx)(hD, {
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
function bD({ pr: e, link: t = !1 }) {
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
var xD = "w-full rounded-md border border-input bg-background px-2.5 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-ring", SD = [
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
], CD = [
	"high",
	"medium",
	"low"
], wD = {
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
function TD(e) {
	let t = new URLSearchParams();
	return e.trim() && t.set("dir", e.trim()), t.toString();
}
function ED(e, t) {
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
function DD(e) {
	let t = { ...wD };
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
function OD(e) {
	return e.replace("_", " ");
}
function kD(e) {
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
function AD(e) {
	switch (e) {
		case "draft": return te;
		case "in_progress": return Ax;
		case "review": return ce;
		case "ask": return A;
		case "failed": return Pt;
		case "verified": return tt;
		case "completed": return Rt;
		case "skipped": return An;
		default: return te;
	}
}
function jD(e) {
	switch (e) {
		case "high": return We;
		case "low": return Oe;
		default: return te;
	}
}
function MD(e) {
	switch (e) {
		case "high": return "border-red-500/25 bg-red-500/10 text-red-600";
		case "low": return "border-emerald-500/25 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400";
		default: return "border-amber-500/25 bg-amber-500/10 text-amber-700 dark:text-amber-400";
	}
}
function ND({ status: e }) {
	let t = OD(e);
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "inline-flex h-5 w-5 shrink-0 items-center justify-center",
		title: t,
		"aria-label": t,
		role: "img",
		children: /* @__PURE__ */ (0, z.jsx)((() => {
			switch (e) {
				case "draft": return yC;
				case "in_progress": return bC;
				case "review": return xC;
				case "ask": return SC;
				case "failed": return CC;
				case "verified": return wC;
				case "unverified": return TC;
				case "completed": return EC;
				case "skipped": return DC;
				default: return vC;
			}
		})(), {
			width: 16,
			height: 16,
			"aria-hidden": "true"
		})
	});
}
function PD(e) {
	return e === "high" || e === "medium" || e === "low" ? X[e].color : X.medium.color;
}
function FD(e) {
	if (e?.state === "ask") return {
		className: kD("skipped"),
		icon: on,
		label: "Awaiting input"
	};
	if (e && e.found && !e.inProgress) return e.state === "completed" ? {
		className: kD("completed"),
		icon: Rt,
		label: "Done"
	} : {
		className: kD("draft"),
		icon: er,
		label: "Ended"
	};
	switch (e?.state) {
		case "thinking": return {
			className: kD("in_progress"),
			icon: jt,
			label: "Thinking"
		};
		case "working": return {
			className: kD("in_progress"),
			icon: Ax,
			label: "Working"
		};
		case "completed": return {
			className: kD("completed"),
			icon: Rt,
			label: "Done"
		};
		default: return {
			className: kD("in_progress"),
			icon: Ax,
			label: "In progress"
		};
	}
}
function ID(e) {
	return e.status === "in_progress" || e.executionState === "running";
}
function LD({ stats: e, status: t, live: n, variant: r = "badge" }) {
	let [i, a] = (0, R.useState)(Date.now);
	(0, R.useEffect)(() => {
		if (!e?.inProgress) return;
		let t = setInterval(() => a(Date.now()), 1e3);
		return () => clearInterval(t);
	}, [e?.inProgress]);
	let o = e ? e.durationMs + (e.inProgress ? Math.max(0, i - Date.parse(e.updatedAt)) : 0) : 0, s = e ? mT(e.costUsd) : "";
	if (r === "meta") {
		if (!e?.found) return null;
		let t = fT(o);
		return /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "inline-flex shrink-0 items-center gap-1 tabular-nums",
			title: `Agent run: ${t}${s ? `, ${s}` : ""}`,
			children: [t, s && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "opacity-80",
				children: s
			})]
		});
	}
	if (!e?.found && !n) return /* @__PURE__ */ (0, z.jsx)(ND, { status: t });
	let c = FD(e ?? null), l = c.icon;
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		className: `inline-flex shrink-0 items-center gap-1 rounded border px-1.5 py-0.5 text-[10px] font-medium tabular-nums ${c.className}`,
		title: `${c.label} · agent session`,
		children: [
			/* @__PURE__ */ (0, z.jsx)(l, { className: "text-[11px]" }),
			e?.found ? fT(o) : c.label,
			s && /* @__PURE__ */ (0, z.jsx)("span", {
				className: "opacity-80",
				children: s
			})
		]
	});
}
function RD({ icon: e, value: t, label: n, className: r = "text-muted-foreground", status: i, statusFilter: a, onToggle: o }) {
	if (!t) return null;
	let s = `${t} ${n.toLowerCase()}`, c = /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsx)(e, { className: "text-[12px]" }), t] });
	if (i && o) {
		let e = RE(a ?? {}, i);
		return /* @__PURE__ */ (0, z.jsx)(P, {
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
var zD = [
	{
		status: "failed",
		count: (e) => e.failed,
		noun: () => "failed",
		icon: jn,
		hover: "hover:bg-red-500/20 hover:text-red-600"
	},
	{
		status: "ask",
		count: (e) => e.ask ?? 0,
		noun: (e) => e === 1 ? "needs input" : "need input",
		icon: A,
		hover: "hover:bg-purple-500/20 hover:text-purple-700 dark:hover:text-purple-400"
	},
	{
		status: "review",
		count: (e) => e.review ?? 0,
		noun: (e) => e === 1 ? "needs review" : "need review",
		icon: ce,
		hover: "hover:bg-amber-500/20 hover:text-amber-700 dark:hover:text-amber-400"
	}
];
function BD({ counts: e, statusFilter: t, onFocus: n }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex shrink-0 items-center gap-1",
		children: zD.map(({ status: r, count: i, noun: a, icon: o, hover: s }) => {
			let c = i(e);
			if (!c) return null;
			let l = BE(t, r);
			return /* @__PURE__ */ (0, z.jsxs)(P, {
				variant: "ghost",
				type: "button",
				onClick: () => n(r),
				"aria-pressed": l,
				"aria-label": `${c} ${a(c)}`,
				title: l ? "Show every status" : `Show only ${OD(r)}`,
				className: `inline-flex h-8 min-w-8 items-center justify-center gap-1 rounded-full border px-2 text-xs tabular-nums ${kD(r)} ${s} ${l ? "ring-1 ring-current" : ""}`,
				children: [/* @__PURE__ */ (0, z.jsx)(o, { className: "text-[12px]" }), c]
			}, r);
		})
	});
}
function VD({ counts: e, statusFilter: t, onToggle: n }) {
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex shrink-0 items-center gap-1.5 text-xs font-normal tabular-nums",
		children: [
			/* @__PURE__ */ (0, z.jsx)(RD, {
				icon: ct,
				value: e.open,
				label: "Open todos",
				className: "text-blue-600"
			}),
			/* @__PURE__ */ (0, z.jsx)(RD, {
				icon: er,
				value: e.draft,
				label: "Draft",
				status: "draft",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(RD, {
				icon: qt,
				value: e.inProgress,
				label: "In progress",
				className: "text-blue-600",
				status: "in_progress",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(RD, {
				icon: ce,
				value: e.review,
				label: "Review",
				className: "text-amber-600",
				status: "review",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(RD, {
				icon: A,
				value: e.ask,
				label: "Ask",
				className: "text-purple-600",
				status: "ask",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(RD, {
				icon: jn,
				value: e.failed,
				label: "Failed",
				className: "text-red-600",
				status: "failed",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(RD, {
				icon: E,
				value: e.unverified,
				label: "Unverified",
				className: "text-orange-600",
				status: "unverified",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(RD, {
				icon: tt,
				value: e.verified,
				label: "Verified",
				className: "text-emerald-600",
				status: "verified",
				statusFilter: t,
				onToggle: n
			}),
			/* @__PURE__ */ (0, z.jsx)(RD, {
				icon: Rt,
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
function HD({ diff: e }) {
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex shrink-0 items-center gap-1 tabular-nums",
		title: `${e.commits} commit${e.commits === 1 ? "" : "s"}, ${e.files} file${e.files === 1 ? "" : "s"} changed`,
		children: [
			/* @__PURE__ */ (0, z.jsx)(Fn, { className: "text-[11px]" }),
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
function UD({ done: e, total: t }) {
	return /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex shrink-0 items-center gap-1 rounded border border-border px-1 text-[11px] tabular-nums text-muted-foreground",
		title: `${t} child todo${t === 1 ? "" : "s"}, ${e} done`,
		children: [
			/* @__PURE__ */ (0, z.jsx)(ne, { className: "text-[11px]" }),
			e,
			"/",
			t
		]
	});
}
function WD() {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "inline-flex shrink-0 items-center",
		title: "Plan available",
		children: /* @__PURE__ */ (0, z.jsx)(Xe, { className: "text-[11px]" })
	});
}
function GD() {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "inline-flex shrink-0 items-center",
		title: "Verification fixture defined",
		children: /* @__PURE__ */ (0, z.jsx)($n, { className: "text-[11px]" })
	});
}
function KD({ todo: e, short: t = !1, anchor: n = "created" }) {
	if (t && n === "updated") {
		let t = e.lastRun ?? e.created;
		if (!t) return null;
		let n = [e.lastRun && `Updated ${new Date(e.lastRun).toLocaleString()}`, e.created && `Created ${new Date(e.created).toLocaleString()}`].filter(Boolean).join("\n");
		return /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "inline-flex shrink-0 items-center gap-1 tabular-nums",
			title: n,
			children: [/* @__PURE__ */ (0, z.jsx)(zn, { className: "text-[11px]" }), Kb(t)]
		});
	}
	if (t) {
		let t = e.created ?? e.lastRun;
		return t ? /* @__PURE__ */ (0, z.jsxs)("span", {
			className: "inline-flex shrink-0 items-center gap-1 tabular-nums",
			title: e.created ? `Created ${new Date(e.created).toLocaleString()}` : `Last activity ${new Date(e.lastRun).toLocaleString()}`,
			children: [/* @__PURE__ */ (0, z.jsx)(er, { className: "text-[11px]" }), Kb(t)]
		}) : null;
	}
	let r = !!e.lastRun && e.lastRun !== e.created;
	return /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [e.created && /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex shrink-0 items-center gap-1",
		title: `Created ${new Date(e.created).toLocaleString()}`,
		children: [/* @__PURE__ */ (0, z.jsx)(De, { className: "text-[11px]" }), Gb(e.created)]
	}), r && /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "inline-flex shrink-0 items-center gap-1",
		title: `Last activity ${new Date(e.lastRun).toLocaleString()}`,
		children: [/* @__PURE__ */ (0, z.jsx)(zn, { className: "text-[11px]" }), Gb(e.lastRun)]
	})] });
}
function qD({ todo: e, active: t, onSelect: n, density: r = "comfortable", selectable: i = !1, selected: a = !1, onToggleSelect: o, workspace: s, dir: c, tags: l, childDone: u, childTotal: d, mobile: f = !1 }) {
	let p = r === "compact", m = l ? yE(e) : [], h = (0, R.useMemo)(() => ({
		dir: c ?? "",
		ref: e.ref
	}), [c, e.ref]), g = (0, R.useCallback)(() => n(h), [n, h]), _ = (0, R.useCallback)(() => o?.(h), [o, h]), v = (0, R.useMemo)(() => ({ borderLeftColor: PD(e.priority) }), [e.priority]), y = c ? e.sessionId : void 0, b = f ? /* @__PURE__ */ (0, z.jsx)(KD, {
		todo: e,
		short: !0,
		anchor: "updated"
	}) : /* @__PURE__ */ (0, z.jsx)(KD, {
		todo: e,
		short: p
	}), x = f && y ? /* @__PURE__ */ (0, z.jsx)(LD, {
		stats: e.sessionSummary,
		status: e.status,
		live: ID(e),
		variant: "meta"
	}) : null;
	return /* @__PURE__ */ (0, z.jsxs)(hn, {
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
					y && !f ? /* @__PURE__ */ (0, z.jsx)(LD, {
						stats: e.sessionSummary,
						status: e.status,
						live: ID(e)
					}) : /* @__PURE__ */ (0, z.jsx)(ND, { status: e.status }),
					/* @__PURE__ */ (0, z.jsx)("span", {
						className: "min-w-0 flex-1 truncate text-sm font-medium text-foreground",
						children: e.title
					}),
					e.pr && /* @__PURE__ */ (0, z.jsx)(bD, { pr: e.pr }),
					d ? /* @__PURE__ */ (0, z.jsx)(UD, {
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
							/* @__PURE__ */ (0, z.jsx)(AT, {
								todo: e,
								phases: Lb
							}),
							e.hasPlan && !e.phases?.plan && /* @__PURE__ */ (0, z.jsx)(WD, {}),
							e.hasVerification && !e.phases?.verify && /* @__PURE__ */ (0, z.jsx)(GD, {}),
							e.diff && /* @__PURE__ */ (0, z.jsx)(HD, { diff: e.diff }),
							l && m.length > 0 && /* @__PURE__ */ (0, z.jsx)(_D, {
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
						children: [/* @__PURE__ */ (0, z.jsx)(M, { className: "text-[11px]" }), /* @__PURE__ */ (0, z.jsx)("span", {
							className: "truncate",
							children: s
						})]
					}),
					b,
					x,
					/* @__PURE__ */ (0, z.jsx)(AT, {
						todo: e,
						phases: Lb
					}),
					e.hasPlan && !e.phases?.plan && /* @__PURE__ */ (0, z.jsx)(WD, {}),
					e.hasVerification && !e.phases?.verify && /* @__PURE__ */ (0, z.jsx)(GD, {}),
					e.diff && /* @__PURE__ */ (0, z.jsx)(HD, { diff: e.diff }),
					l && m.length > 0 && /* @__PURE__ */ (0, z.jsx)(_D, {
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
var JD = (0, R.memo)(qD);
function YD({ density: e, onChange: t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "inline-flex items-center gap-0.5 rounded-md border border-border p-0.5",
		role: "group",
		"aria-label": "Row density",
		children: AC.map((n) => {
			let r = e === n.value, i = n.icon;
			return /* @__PURE__ */ (0, z.jsx)(P, {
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
function XD({ layout: e, onChange: t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "inline-flex items-center gap-0.5 rounded-md border border-border p-0.5",
		role: "group",
		"aria-label": "Layout",
		children: FC.map((n) => {
			let r = e === n.value, i = n.icon;
			return /* @__PURE__ */ (0, z.jsx)(P, {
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
function ZD(e) {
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
var QD = typeof window < "u" && window.__gavelBasePath || "";
function $D({ baseUrl: e = QD, runId: t } = {}) {
	return t ? `${e}/${encodeURIComponent(t)}` : e;
}
// ../../testrunner/ui/dist/lib/traces.js
var eO = class extends Error {};
function tO(e, t) {
	return e?.runs[t] || { unavailable: `The trace store of run ${t || "(unnamed)"} is not served by this view.` };
}
function nO(e) {
	if (e?.process_run && e.process) return e.runs[e.process_run]?.mount;
}
function rO(e, t) {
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
function iO(e, t) {
	return `${e}${t}`;
}
function aO(e, t = {}) {
	let n = new URLSearchParams({ stream: e.stream });
	e.afterSeq && n.set("afterSeq", String(e.afterSeq)), e.toSeq && n.set("toSeq", String(e.toSeq));
	for (let [e, r] of Object.entries(t)) n.set(e, r);
	return n.toString();
}
function oO(e, t, n) {
	return iO(e, `/api/v1/traces/${encodeURIComponent(t.kind)}/export?${aO(t, { format: n })}`);
}
function sO(e, t) {
	return iO(e, `/traces/${encodeURIComponent(t.kind)}?${aO(t)}`);
}
async function cO(e, t) {
	let n = (await e.text()).trim();
	return /* @__PURE__ */ Error(`${t} failed (${e.status})${n ? `: ${n}` : ""}`);
}
function lO(e) {
	return e.split("\n").filter((e) => e.trim() !== "").map((e) => JSON.parse(e));
}
async function uO(e, t, n) {
	let r = await fetch(oO(e, t, "ndjson"), n ? { signal: n } : void 0);
	if (r.status === 404) throw new eO(`${t.kind} stream ${t.stream} has no records`);
	if (!r.ok) throw await cO(r, `export ${t.kind} window`);
	return lO(await r.text());
}
function dO(e) {
	return `profile-${`traces/${e}`.toLowerCase().replace(/[ _/.-]/g, "-").replace(/[^a-z0-9-]/g, "").replace(/^-+|-+$/g, "")}`;
}
async function fO(e, t) {
	let n = new URLSearchParams({
		stream: t.stream,
		sort: "seq",
		order: "desc",
		limit: "1"
	}), r = await fetch(iO(e, `/api/v1/profile/${dO(t.kind)}?${n}`), { headers: { Accept: "application/json" } });
	if (!r.ok) throw await cO(r, `read ${t.kind} stream`);
	return (await r.json())[0]?.seq ?? 0;
}
async function pO(e) {
	let t = await fetch(iO(e, "/api/v1/traces/kinds"), { headers: { Accept: "application/json" } });
	if (!t.ok) throw await cO(t, "list trace kinds");
	return t.json();
}
async function mO({ mount: e, session: t, params: n }) {
	let r = await fetch(iO(e, `/api/v1/sessions/${encodeURIComponent(t)}/checkpoint`), {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify(n)
	});
	if (!r.ok) throw await cO(r, "checkpoint");
}
// ../../testrunner/ui/dist/lib/hooks/use-process-trace.js
var hO = 1e3, gO = 2e3, _O = "The run has ended, so its process trace can no longer be checkpointed";
async function vO(e, t) {
	try {
		return await uO(e, t);
	} catch (e) {
		if (e instanceof eO) return [];
		throw e;
	}
}
async function yO(e, t) {
	let n = await fO(e, t);
	return n === 0 ? [] : vO(e, {
		...t,
		afterSeq: Math.max(0, n - gO)
	});
}
function bO(e) {
	return e instanceof Error ? e.message : String(e);
}
function xO(e, t, n, r) {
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
				error: bO(e)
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
					error: bO(e)
				}));
			});
		};
		if (i(), !t) return () => {
			n = !0;
		};
		let s = window.setInterval(i, hO);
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
function SO(e, t, n) {
	let [r, i] = (0, R.useState)(!1), [a, o] = (0, R.useState)(void 0);
	return {
		busy: r,
		error: a,
		checkpoint: (0, R.useCallback)(async (r) => {
			i(!0), o(void 0);
			try {
				if (!e || !t) {
					o(_O);
					return;
				}
				await mO({
					mount: e,
					session: t,
					params: r
				}), await n();
			} catch (e) {
				o(bO(e));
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
function CO({ traces: e, done: t, selectedKey: n, base: r }) {
	let i = r ?? $D(), a = (0, R.useMemo)(() => rO(e, i), [e, i]), o = nO(a), s = a?.process, c = !t, l = !!o && !!s, u = c ? e?.sessions : void 0, d = xO(l, c, () => vO(o, s.tree), `${o}|${s?.tree.stream}`), f = xO(l, c, () => yO(o, s.samples), `${o}|${s?.samples.stream}`), p = xO(l && !!n, c, () => vO(o, s.stacks), `${o}|${s?.stacks.stream}`), m = xO(l && !!n && !!s?.goprof, c, () => vO(o, s.goprof), `${o}|${s?.goprof?.stream}`), h = SO(o, u?.stacks, p.reload), g = SO(o, u?.samples, f.reload), _ = (0, R.useCallback)((e, t) => h.checkpoint({
		key: e,
		transport: t,
		reason: "manual"
	}), [h.checkpoint]), v = (0, R.useCallback)((e) => g.checkpoint({ key: e }), [g.checkpoint]);
	return {
		nodes: (0, R.useMemo)(() => d.value ?? [], [d.value]),
		samples: (0, R.useMemo)(() => f.value ?? [], [f.value]),
		stacks: (0, R.useMemo)(() => p.value ?? [], [p.value]),
		goprof: (0, R.useMemo)(() => m.value ?? [], [m.value]),
		...o && s?.goprof ? { goprofExportUrl: oO(o, s.goprof, "pprof") } : {},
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
var wO = (e) => e.status === "exited" || !!e.exitedAt;
function TO({ samples: e, nodes: t }) {
	return async (n) => {
		let r = t.filter((e) => e.pid === n);
		if (r.length > 0 && r.every(wO)) throw new Iu(n);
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
function EO({ profile: e }) {
	let t = e.statements;
	return t?.length ? /* @__PURE__ */ (0, z.jsx)(ae, {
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
function DO({ profile: e }) {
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
						value: I(e.peak_rss_bytes)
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
					value: I(e.disk_io.disk_read_bytes)
				}), /* @__PURE__ */ (0, z.jsx)(U, {
					label: "Observed disk write",
					value: I(e.disk_io.disk_write_bytes)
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
function OO({ node: e }) {
	let t = e.sql_profile;
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "space-y-4 p-density-4",
		children: [e.fixture_profile && /* @__PURE__ */ (0, z.jsx)($, {
			title: "Resources",
			children: /* @__PURE__ */ (0, z.jsx)(DO, { profile: e.fixture_profile })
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
			}), /* @__PURE__ */ (0, z.jsx)(EO, { profile: t })]
		})]
	});
}
// ../../testrunner/ui/dist/lib/adapters/StepProcesses.js
function kO({ processes: e, onOpenProcess: t }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex h-80 min-h-0 flex-col px-3 pt-2",
		"data-step-processes": "",
		children: /* @__PURE__ */ (0, z.jsx)(Uv, {
			nodes: e,
			selectedKey: null,
			expandAll: !0,
			onSelect: t,
			emptyLabel: "This step started no processes the trace recorded"
		})
	});
}
// ../../testrunner/ui/dist/lib/adapters/TracesPanel.js
function AO(e) {
	let [t, n] = (0, R.useState)({}), [r, i] = (0, R.useState)(void 0);
	return (0, R.useEffect)(() => {
		e && pO(e).then((e) => n(Object.fromEntries(e.map((e) => [e.name, e.exportFormats])))).catch((e) => i(e instanceof Error ? e.message : String(e)));
	}, [e]), {
		byKind: t,
		error: r
	};
}
function jO({ windows: e, traces: t }) {
	let n = AO(e.map((e) => tO(t, e.run_id).mount).find(Boolean)), r = (0, R.useCallback)((e) => tO(t, e.run_id), [t]), i = (0, R.useCallback)((e) => {
		let n = tO(t, e.run_id).mount;
		if (!n) throw Error(`trace store of run ${e.run_id} is not served`);
		return n;
	}, [t]), a = (0, R.useMemo)(() => ({
		formats: (e) => n.byKind[e] ?? [],
		fetchRecords: (e, t) => uO(i(e), e, t),
		exportUrl: (e, t) => oO(i(e), e, t),
		openUrl: (e) => sO(i(e), e)
	}), [n.byKind, i]);
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "space-y-density-3 p-density-4",
		children: /* @__PURE__ */ (0, z.jsx)(Ib, {
			windows: e,
			resolve: r,
			...a,
			...n.error ? { error: n.error } : {}
		})
	});
}
// ../../testrunner/ui/dist/lib/adapters/GavelDetailBody.js
function MO(e) {
	return typeof e == "object" && !!e && "version" in e && "node" in e;
}
function NO(e) {
	if (e.framework !== "task" || !e.context || typeof e.context != "object") return null;
	let t = e.context;
	return {
		status: typeof t.status == "string" ? t.status : void 0,
		type: typeof t.type == "string" ? t.type : void 0
	};
}
function PO({ ctx: e }) {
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
function FO({ ctx: e, failureLocation: t, suiteAbove: n }) {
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
							children: /* @__PURE__ */ (0, z.jsx)(Me, { data: e.value ?? e.representation })
						})
					]
				}, `${e.name}-${t}`))
			})
		})
	] });
}
function IO({ node: e }) {
	let t = e, n = W(), r = t.attempts?.at(-1), i = NO(t), a = (t.children?.length ?? 0) > 0 ? Qs(e) : null, o = t.suite?.join(" > "), s = t.failure_detail && t.failure_detail.kind && t.failure_detail.kind !== "raw" ? t.failure_detail : void 0, c = !!t.message && !!s && t.message !== s.summary && t.message.includes("\n");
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
				children: [/* @__PURE__ */ (0, z.jsx)(Mu, { failure: s }), c && /* @__PURE__ */ (0, z.jsxs)("details", {
					className: "rounded bg-muted/50 p-2",
					children: [/* @__PURE__ */ (0, z.jsx)("summary", {
						className: "cursor-pointer text-xs font-semibold text-muted-foreground",
						children: "Full message"
					}), /* @__PURE__ */ (0, z.jsx)(Sr, {
						text: t.message,
						className: "mt-2 block max-h-64 overflow-y-auto whitespace-pre-wrap font-mono text-xs"
					})]
				})]
			}) : t.message ? /* @__PURE__ */ (0, z.jsx)($, {
				title: "Error",
				children: /* @__PURE__ */ (0, z.jsx)(Sr, {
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
			t.framework === "go test" && t.context && /* @__PURE__ */ (0, z.jsx)(PO, { ctx: t.context }),
			t.framework === "ginkgo" && t.context && /* @__PURE__ */ (0, z.jsx)(FO, {
				ctx: t.context,
				failureLocation: t.failure_detail?.location,
				suiteAbove: o
			}),
			r && /* @__PURE__ */ (0, z.jsx)($, {
				title: "Attempt",
				children: /* @__PURE__ */ (0, z.jsx)(zu, {
					attempt: r,
					...n.fetchProcessMetrics ? { fetchProcessMetrics: n.fetchProcessMetrics } : {}
				}, `${r.run_kind ?? ""}:${r.sequence}`)
			}),
			/* @__PURE__ */ (0, z.jsx)(Pu, { node: e }),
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
				children: MO(t.detail) ? /* @__PURE__ */ (0, z.jsx)(va, { data: t.detail }) : /* @__PURE__ */ (0, z.jsx)(Me, { data: t.detail })
			})
		]
	});
}
// ../../testrunner/ui/dist/lib/adapters/index.js
var LO = (e) => e;
function RO(e) {
	let t = LO(e);
	return t.framework === "fixture" ? t.context?.traces ?? [] : [];
}
function zO(e, t) {
	let n = new Set(LO(e).fixture?.pids ?? []);
	return n.size === 0 ? [] : t.filter((e) => n.has(e.pid));
}
function BO() {
	return {
		id: "gavel-detail",
		match: (e) => LO(e).framework !== "fixture",
		renderDetail: ({ node: e }) => /* @__PURE__ */ (0, z.jsx)(IO, { node: e })
	};
}
function VO(e) {
	return {
		id: "gavel-traces",
		match: (e) => RO(e).length > 0,
		detailTabs: ({ node: t }) => [{
			id: "traces",
			label: "Traces",
			render: () => /* @__PURE__ */ (0, z.jsx)(jO, {
				windows: RO(t),
				traces: e
			})
		}]
	};
}
function HO({ processes: e, onOpenProcess: t }) {
	return {
		id: "gavel-processes",
		match: (t) => zO(t, e).length > 0,
		detailTabs: ({ node: n }) => [{
			id: "processes",
			label: "Processes",
			render: () => /* @__PURE__ */ (0, z.jsx)(kO, {
				processes: zO(n, e),
				onOpenProcess: t
			})
		}]
	};
}
function UO() {
	return {
		id: "gavel-resources",
		match: (e) => {
			let t = LO(e);
			return !!t.fixture_profile || !!t.sql_profile;
		},
		detailTabs: ({ node: e }) => [{
			id: "resources",
			label: "Resources",
			render: () => /* @__PURE__ */ (0, z.jsx)(OO, { node: LO(e) })
		}]
	};
}
// ../../testrunner/ui/dist/lib/components/RunProcesses.js
function WO({ trace: e, selectedKey: t, onSelect: n, hideExited: r, onHideExitedChange: i, expandAll: a, onExpandAllChange: o, stepLinks: s, onOpenStep: c, className: l }) {
	let u = (0, R.useMemo)(() => e.nodes.find((e) => e.key === t) ?? null, [e.nodes, t]), d = u ? s?.get(u.pid) : void 0, f = e.canCollect && tb(e.samples).length > 0, p = !!u && e.goprof.some((e) => e.key === u.key);
	return /* @__PURE__ */ (0, z.jsx)(gn, {
		className: l ?? "h-full min-h-0",
		defaultSplit: 45,
		minLeft: 25,
		minRight: 30,
		leftClass: "border-r-2 border-border bg-muted/30",
		left: /* @__PURE__ */ (0, z.jsx)(Uv, {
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
					}), /* @__PURE__ */ (0, z.jsxs)(P, {
						type: "button",
						size: "sm",
						variant: "outline",
						disabled: e.refreshing,
						title: "Read the open files, sockets, ports and connections of this process in full on the next sample",
						onClick: () => void e.refreshFacets(u.key),
						children: [e.refreshing ? /* @__PURE__ */ (0, z.jsx)(k, { className: "mr-1 animate-spin" }) : /* @__PURE__ */ (0, z.jsx)(Qn, { className: "mr-1" }), "Refresh facets"]
					})]
				}),
				/* @__PURE__ */ (0, z.jsx)(Db, {
					className: "min-h-0 flex-1",
					node: u,
					samples: e.samples,
					stacks: e.stacks,
					...e.canCollect ? { onCollectStack: e.collectStack } : {},
					collecting: e.collecting,
					...e.collectError ? { collectError: e.collectError } : {},
					...d && c ? { links: /* @__PURE__ */ (0, z.jsx)($, {
						title: "Step",
						children: /* @__PURE__ */ (0, z.jsxs)(P, {
							type: "button",
							variant: "link",
							size: "sm",
							className: "h-auto p-0",
							onClick: () => c(d),
							children: [/* @__PURE__ */ (0, z.jsx)($n, { className: "mr-1" }), d.name]
						})
					}) } : {}
				}),
				u && p && /* @__PURE__ */ (0, z.jsx)("div", {
					className: "max-h-[45%] shrink-0 overflow-y-auto border-t border-border px-density-4 py-density-2",
					"data-go-profiles": "",
					children: /* @__PURE__ */ (0, z.jsxs)(ae, {
						title: "Go profiles",
						defaultOpen: !0,
						children: [/* @__PURE__ */ (0, z.jsx)(Mv, {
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
function GO(e) {
	let t = (e.tests ?? []).flatMap((e, t) => qO(e, [t]));
	for (let [n, r] of (e.lint ?? []).entries()) if (!r.skipped) {
		for (let [e, i] of (r.violations ?? []).entries()) {
			let a = JO(i.file, i.line, i.column), o = i.code || (i.rule?.package && i.rule.method ? `${i.rule.package}:${i.rule.method}` : "") || i.rule?.method || i.rule?.pattern || i.source || r.linter;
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
function KO(e, t) {
	let n = new Set(t.map((e) => e.group));
	return n.has("tests") && n.has("lint") ? `Fix test and lint failures in ${e}` : n.has("tests") ? `Fix test failures in ${e}` : `Fix lint failures in ${e}`;
}
function qO(e, t) {
	let n = (e.children ?? []).flatMap((e, n) => qO(e, [...t, n]));
	if (n.length > 0 || !e.failed) return n;
	let r = [
		e.package_path || e.package,
		...e.suite ?? [],
		e.name
	].filter(Boolean).join(" › "), i = JO(e.file, e.line);
	return [{
		key: `test:${t.join(".")}`,
		group: "tests",
		title: r,
		...i ? { location: i } : {},
		criterion: `Test \`${r}\` passes${i ? ` at \`${i}\`` : ""}.`,
		...e.message ? { detail: e.message } : {}
	}];
}
function JO(e, t, n) {
	return e ? [
		e,
		t,
		n
	].filter((e) => e !== void 0 && e !== 0).join(":") : "";
}
// src/components/tests/CreateTodoFromRunDialog.tsx
function YO({ open: e, projectName: t, projectDir: n, runId: r, candidates: i, onClose: a, onCreated: o }) {
	let [s, c] = (0, R.useState)(/* @__PURE__ */ new Set()), [l, u] = (0, R.useState)(""), [d, f] = (0, R.useState)(""), [p, m] = (0, R.useState)(""), [h, g] = (0, R.useState)(null), _ = Gw(n), v = _.isPending, y = (0, R.useMemo)(() => i.filter((e) => s.has(e.key)), [i, s]);
	(0, R.useEffect)(() => {
		e && (c(new Set(i.map((e) => e.key))), u(KO(t, i)), f(""), _.reset(), m(""), g(null));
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
	return /* @__PURE__ */ (0, z.jsx)(rt, {
		open: e,
		onClose: a,
		title: h ? "Todo created" : "Create todo from run failures",
		size: "lg",
		footer: h ? /* @__PURE__ */ (0, z.jsx)(P, {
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
				children: [/* @__PURE__ */ (0, z.jsx)(P, {
					type: "button",
					variant: "outline",
					onClick: a,
					children: "Cancel"
				}), /* @__PURE__ */ (0, z.jsxs)(P, {
					type: "button",
					loading: v,
					disabled: !l.trim() || y.length === 0,
					onClick: () => void b(),
					children: [/* @__PURE__ */ (0, z.jsx)(De, {}), " Add todo"]
				})]
			})]
		}),
		children: h ? /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "space-y-3",
			children: [/* @__PURE__ */ (0, z.jsxs)("div", {
				className: "flex items-start gap-2 rounded-md border border-green-200 bg-green-50 p-3 text-sm text-green-800",
				children: [/* @__PURE__ */ (0, z.jsx)(Rt, { className: "mt-0.5 shrink-0 text-green-600" }), /* @__PURE__ */ (0, z.jsxs)("div", { children: [/* @__PURE__ */ (0, z.jsx)("div", {
					className: "font-medium",
					children: h.title
				}), /* @__PURE__ */ (0, z.jsxs)("div", {
					className: "text-xs",
					children: [h.criteria?.length ?? y.length, " acceptance criteria added"]
				})] })]
			}), /* @__PURE__ */ (0, z.jsxs)("a", {
				href: `/todos/${h.ref.split("/").map(encodeURIComponent).join("/")}`,
				className: "inline-flex items-center gap-1 text-sm text-blue-600 hover:underline",
				children: [/* @__PURE__ */ (0, z.jsx)(On, {}), " Open todo"]
			})]
		}) : /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "space-y-4",
			children: [
				p && /* @__PURE__ */ (0, z.jsx)("div", {
					role: "alert",
					className: "text-sm text-destructive",
					children: p
				}),
				/* @__PURE__ */ (0, z.jsx)(pt, {
					label: "Title",
					children: /* @__PURE__ */ (0, z.jsx)("input", {
						"aria-label": "Title",
						className: xD,
						value: l,
						onChange: (e) => u(e.currentTarget.value)
					})
				}),
				/* @__PURE__ */ (0, z.jsx)(pt, {
					label: "Notes",
					children: /* @__PURE__ */ (0, z.jsx)("textarea", {
						"aria-label": "Notes",
						className: `${xD} min-h-20`,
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
							onChange: () => c((t) => XO(t, e.key))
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
function XO(e, t) {
	let n = new Set(e);
	return n.has(t) ? n.delete(t) : n.add(t), n;
}
// src/components/tests/runTraces.tsx
function ZO({ traces: e, base: t, done: n, active: r }) {
	let [i, a] = (0, R.useState)(null), [o, s] = (0, R.useState)(!1), [c, l] = (0, R.useState)(null), u = CO({
		traces: e,
		done: n,
		base: t,
		...i ? { selectedKey: i } : {}
	}), d = (0, R.useMemo)(() => rO(e, t), [e, t]), f = u.nodes.find((e) => e.isRoot)?.key;
	return (0, R.useEffect)(() => {
		r && i === null && f && a(f);
	}, [
		r,
		i,
		f
	]), {
		trace: u,
		available: !!nO(e),
		traces: d,
		selectedKey: i,
		setSelectedKey: a,
		hideExited: o,
		setHideExited: s,
		expandAll: c,
		setExpandAll: l
	};
}
function QO({ traces: e, processes: t, onOpenProcess: n }) {
	return Lc([
		BO(),
		VO(e),
		HO({
			processes: t,
			onOpenProcess: n
		}),
		UO(),
		...ph().adapters
	]);
}
// src/components/tests/TestRunResults.tsx
function $O(e) {
	return /* @__PURE__ */ (0, z.jsx)(ek, { ...e }, e.runKey);
}
function ek({ traces: e, base: t = "", snapshot: n, done: r, runKey: i, projectName: a, projectDir: o, onTodoCreated: s, emptyMessage: c = "This run has no tests or lint findings." }) {
	let [l, u] = (0, R.useState)(null), [d, f] = (0, R.useState)(Gs()), [p, m] = (0, R.useState)(null), [h, g] = (0, R.useState)("tests"), [_, v] = (0, R.useState)(Xh), [y, b] = (0, R.useState)(Zh()), [x, S] = (0, R.useState)(null), [C, w] = (0, R.useState)(null), [T, D] = (0, R.useState)(!1), O = ZO({
		traces: e,
		base: t,
		done: r,
		active: h === "processes"
	}), k = n.tests ?? [], ee = (0, R.useMemo)(() => (n.lint ?? []).filter((e) => !e.skipped), [n.lint]), A = k.length > 0, te = !!n.status?.lint_run || ee.length > 0, ne = (0, R.useMemo)(() => Vh(ee), [ee]), j = (0, R.useMemo)(() => yh(k), [k]), re = (0, R.useMemo)(() => yh(pc(k, d.status, d.framework)), [k, d]), ie = (0, R.useMemo)(() => bh(re, l ?? ""), [re, l]), ae = (0, R.useMemo)(() => O.available ? ZD(j) : /* @__PURE__ */ new Map(), [O.available, j]), { setSelectedKey: M } = O, oe = (0, R.useCallback)((e) => {
		M(e), g("processes");
	}, [M]), se = (0, R.useCallback)((e) => {
		f(Gs()), u(e.routePath), g("tests");
	}, []), ce = (0, R.useMemo)(() => QO({
		traces: O.traces,
		processes: O.trace.nodes,
		onOpenProcess: oe
	}), [
		O.traces,
		O.trace.nodes,
		oe
	]), N = (0, R.useMemo)(() => TO({
		samples: O.trace.samples,
		nodes: O.trace.nodes
	}), [O.trace.samples, O.trace.nodes]), le = (0, R.useMemo)(() => GO(n), [n]), ue = r && le.length > 0;
	return (0, R.useEffect)(() => {
		g(A ? "tests" : "lint");
	}, [A]), !A && !te ? /* @__PURE__ */ (0, z.jsx)(ik, { children: c }) : /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [/* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex h-full flex-col",
		children: [(A && te || O.available || ue) && /* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center gap-1 border-b border-border px-2 py-1.5",
			children: [(A && te || O.available) && /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
				A && /* @__PURE__ */ (0, z.jsxs)(nk, {
					active: h === "tests",
					onClick: () => g("tests"),
					icon: $n,
					children: ["Tests ", /* @__PURE__ */ (0, z.jsx)(rk, { children: tk(n) })]
				}),
				te && /* @__PURE__ */ (0, z.jsxs)(nk, {
					active: h === "lint",
					onClick: () => g("lint"),
					icon: E,
					children: ["Lint ", /* @__PURE__ */ (0, z.jsx)(rk, { children: ne })]
				}),
				O.available && /* @__PURE__ */ (0, z.jsx)(nk, {
					active: h === "processes",
					onClick: () => g("processes"),
					icon: Gt,
					children: "Processes"
				})
			] }), ue && /* @__PURE__ */ (0, z.jsxs)(P, {
				type: "button",
				variant: "outline",
				size: "sm",
				className: "ml-auto",
				onClick: () => D(!0),
				children: [/* @__PURE__ */ (0, z.jsx)(De, {}), " Create todo"]
			})]
		}), /* @__PURE__ */ (0, z.jsx)("div", {
			className: "min-h-0 flex-1",
			children: h === "processes" && O.available ? /* @__PURE__ */ (0, z.jsx)(WO, {
				trace: O.trace,
				selectedKey: O.selectedKey,
				onSelect: O.setSelectedKey,
				hideExited: O.hideExited,
				onHideExitedChange: O.setHideExited,
				expandAll: O.expandAll,
				onExpandAllChange: O.setExpandAll,
				stepLinks: ae,
				onOpenStep: se
			}) : h === "tests" && A ? /* @__PURE__ */ (0, z.jsx)(pd, {
				adapters: ce,
				tests: re,
				allTests: j,
				selected: ie,
				filters: d,
				expandAll: p,
				done: r,
				runMeta: n.metadata,
				status: n.status,
				title: null,
				fetchProcessMetrics: N,
				onSelect: (e) => u(e?.route_path ?? null),
				onFiltersChange: f,
				onExpandAllChange: m
			}) : /* @__PURE__ */ (0, z.jsx)(B_, {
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
	}), /* @__PURE__ */ (0, z.jsx)(YO, {
		open: T,
		projectName: a,
		projectDir: o,
		runId: i,
		candidates: le,
		onClose: () => D(!1),
		onCreated: s
	})] });
}
function tk(e) {
	let t = 0, n = (e) => {
		e.children && e.children.length > 0 ? e.children.forEach(n) : (e.passed || e.failed || e.skipped || e.warned) && (t += 1);
	};
	return (e.tests ?? []).forEach(n), t;
}
function nk({ active: e, onClick: t, icon: n, children: r }) {
	return /* @__PURE__ */ (0, z.jsxs)(P, {
		type: "button",
		variant: "ghost",
		size: "sm",
		onClick: t,
		className: `flex items-center gap-1.5 rounded-md px-2.5 py-1 text-xs transition-colors ${e ? "bg-primary/10 font-medium text-primary" : "text-muted-foreground hover:bg-muted"}`,
		children: [/* @__PURE__ */ (0, z.jsx)(n, {}), r]
	});
}
function rk({ children: e }) {
	return /* @__PURE__ */ (0, z.jsx)("span", {
		className: "tabular-nums text-[10px] text-muted-foreground",
		children: e
	});
}
function ik({ children: e }) {
	return /* @__PURE__ */ (0, z.jsx)("div", {
		className: "flex h-full items-center justify-center p-6 text-sm text-muted-foreground",
		children: e
	});
}
// src/components/RunsView.tsx
var ak = {
	"push-check": "Push check",
	agent: "Agent run",
	test: "Test",
	lint: "Lint"
}, ok = {
	succeeded: "success",
	failed: "error",
	provisioning: "info",
	running: "info",
	cancelled: "warning"
}, sk = [
	"queued",
	"provisioning",
	"running"
];
function ck(e) {
	return !e.lost && sk.includes(e.status);
}
var lk = 5e3;
function uk(e) {
	if (e.lost) return "lost";
	let t = e.phase || e.status;
	return e.status === "failed" && e.exitCode !== void 0 ? `${t} (exit ${e.exitCode})` : t;
}
function dk(e) {
	return e.lost ? "warning" : ok[e.status];
}
function fk(e) {
	let t = Math.max(0, Math.floor(e));
	return t < 60 ? `${t}s` : t < 3600 ? `${Math.floor(t / 60)}m ${t % 60}s` : t < 86400 ? `${Math.floor(t / 3600)}h ${Math.floor(t % 3600 / 60)}m` : `${Math.floor(t / 86400)}d ${Math.floor(t % 86400 / 3600)}h`;
}
function pk(e, t) {
	return (new Date(t).getTime() - new Date(e).getTime()) / 1e3;
}
function mk(e) {
	return e?.replace(/^refs\/heads\//, "") ?? "";
}
async function hk(e, t) {
	let n = await fetch(`/api/sandbox-runs/${encodeURIComponent(e)}/log`, { signal: t });
	if (!n.ok) {
		let e = await n.text(), t = e;
		try {
			t = JSON.parse(e);
		} catch {}
		throw Error(Zt(t, n.status));
	}
	return n.text();
}
function gk(e) {
	return (0, L.useQuery)({
		queryKey: Yt.sandboxRuns(e),
		queryFn: ({ signal: t }) => Xt({
			url: e ? `/api/sandbox-runs?todo=${encodeURIComponent(e)}` : "/api/sandbox-runs",
			signal: t,
			context: e ? `load the sandbox runs of todo ${e}` : "load sandbox runs"
		}),
		refetchInterval: (e) => (e.state.data ?? []).some(ck) ? lk : !1
	});
}
function _k(e, t) {
	return t === "active" ? ck(e) : t !== "failed" || e.status === "failed" || !!e.lost;
}
function vk({ run: e }) {
	let t = ZC();
	return e.lost ? /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: "lost" }) : e.startedAt ? /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: fk(pk(e.startedAt, e.finishedAt ?? t)) }) : /* @__PURE__ */ (0, z.jsx)(z.Fragment, { children: e.status === "queued" ? `queued ${fk(pk(e.createdAt, t))}` : "" });
}
function yk({ runs: e, selectedId: t, onSelect: n }) {
	let [r, i] = (0, R.useState)("all"), a = e.filter((e) => _k(e, r)), o = (e, t) => {
		let r = a[Math.min(a.length - 1, Math.max(0, e + t))];
		r && (n(r.id), document.querySelector(`[data-run-id="${r.id}"]`)?.focus());
	};
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex h-full min-h-0 flex-col",
		children: [/* @__PURE__ */ (0, z.jsx)("div", {
			className: "border-b border-border p-2",
			children: /* @__PURE__ */ (0, z.jsx)(st, {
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
					dk(e) ? /* @__PURE__ */ (0, z.jsx)(_, {
						status: dk(e),
						size: "sm"
					}) : /* @__PURE__ */ (0, z.jsx)("span", { className: "size-2 rounded-full bg-muted-foreground/40" }),
					/* @__PURE__ */ (0, z.jsxs)("span", {
						className: "truncate",
						children: [
							/* @__PURE__ */ (0, z.jsx)("span", {
								className: "font-medium",
								children: ak[e.kind] ?? e.kind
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
						children: /* @__PURE__ */ (0, z.jsx)(vk, { run: e })
					}),
					/* @__PURE__ */ (0, z.jsxs)("span", {
						className: "col-start-2 col-end-4 truncate text-[11px] text-muted-foreground",
						children: [
							/* @__PURE__ */ (0, z.jsxs)("span", {
								className: "font-mono",
								children: [mk(e.ref), e.sha ? `@${e.sha.slice(0, 7)}` : ""]
							}),
							" · ",
							uk(e),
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
var bk = "Still recorded as running past its timeout and the time it had to report back: its job is gone and its record was never closed.";
function xk(e) {
	if (e.lost) return bk;
	if (e.status === "failed" || e.status === "cancelled") return e.statusMessage ? e.statusMessage : e.exitCode === void 0 ? void 0 : `The job exited with code ${e.exitCode}; the errors are in its log.`;
	if (e.status === "queued") return e.statusMessage || void 0;
}
function Sk(e) {
	return [e.cpuMillicores ? `${e.cpuMillicores / 1e3} CPU` : "", e.memoryBytes ? `${+(e.memoryBytes / 2 ** 30).toFixed(1)} GiB` : ""].filter(Boolean).join(" · ");
}
var Ck = /\b(error|err|fail(ed|ure)?|panic|fatal)\b|^--- FAIL|exit status [1-9]/i;
function wk({ run: e }) {
	let [t, n] = (0, R.useState)(!1), r = (0, L.useQuery)({
		queryKey: [...Yt.sandboxRunLog(e.id), e.status],
		queryFn: ({ signal: t }) => hk(e.id, t),
		retry: !1
	}), i = (0, R.useMemo)(() => t && r.data ? r.data.split("\n").filter((e) => Ck.test(e)).join("\n") : r.data, [t, r.data]);
	return r.error ? /* @__PURE__ */ (0, z.jsxs)("p", {
		className: "text-xs text-muted-foreground",
		children: [ck(e) ? "The log is kept once the run ends. " : "", r.error.message]
	}) : r.data === void 0 ? /* @__PURE__ */ (0, z.jsx)("p", {
		className: "text-xs text-muted-foreground",
		children: "Loading the log…"
	}) : /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex min-h-0 flex-col gap-2",
		children: [/* @__PURE__ */ (0, z.jsxs)("div", {
			className: "flex items-center justify-between gap-2",
			children: [/* @__PURE__ */ (0, z.jsx)(st, {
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
			}), /* @__PURE__ */ (0, z.jsx)(P, {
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
			children: i ? /* @__PURE__ */ (0, z.jsx)(Jr, {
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
var Tk = {
	...ok,
	waiting: "info",
	stopping: "warning",
	assigned: "info"
};
function Ek({ run: e }) {
	let t = ZC(), n = e.events ?? [], [r, i] = (0, R.useState)();
	if (n.length === 0) return null;
	let a = r !== void 0 && r < n.length ? r : void 0, o = a === void 0 ? void 0 : n[a], s = (e, t) => /* @__PURE__ */ (0, z.jsxs)("span", {
		className: "flex items-center gap-0.5 px-0.5 text-[11px] tabular-nums text-muted-foreground",
		children: [
			"+",
			fk(pk(e, t)),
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
							Tk[e.kind] ? /* @__PURE__ */ (0, z.jsx)(_, {
								status: Tk[e.kind],
								size: "sm"
							}) : /* @__PURE__ */ (0, z.jsx)("span", { className: "size-2 rounded-full bg-muted-foreground/40" }),
							e.kind,
							e.source !== "gavel" && /* @__PURE__ */ (0, z.jsx)("span", {
								className: "text-[11px] text-muted-foreground",
								children: e.source
							})
						]
					})]
				}, t)), ck(e) && /* @__PURE__ */ (0, z.jsxs)("li", {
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
				children: /* @__PURE__ */ (0, z.jsx)(Me, {
					data: o.data,
					defaultOpenDepth: 1
				})
			})
		]
	});
}
function Dk({ run: e, resultRuns: t }) {
	let [n, r] = (0, R.useState)(t[t.length - 1]), i = e.repo ?? "", a = (0, L.useQuery)({
		queryKey: [
			"ci-runs",
			i,
			n
		],
		queryFn: ({ signal: t }) => Xt({
			url: `/api/projects/${encodeURIComponent(i)}/ci-runs/${encodeURIComponent(n)}`,
			signal: t,
			context: `load the results of run ${e.id}`
		})
	});
	return /* @__PURE__ */ (0, z.jsxs)("div", {
		className: "flex flex-col gap-2",
		children: [
			t.length > 1 && /* @__PURE__ */ (0, z.jsx)(st, {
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
				children: /* @__PURE__ */ (0, z.jsx)($O, {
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
function Ok({ run: e }) {
	let t = e.resultRuns ?? [], [n, r] = (0, R.useState)(t.length > 0 ? "results" : "log"), i = xk(e), a = e.spec?.args?.join(" ");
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
								dk(e) && /* @__PURE__ */ (0, z.jsx)(_, {
									status: dk(e),
									label: uk(e)
								}),
								!dk(e) && /* @__PURE__ */ (0, z.jsx)("span", {
									className: "text-muted-foreground",
									children: uk(e)
								}),
								/* @__PURE__ */ (0, z.jsxs)("h2", {
									className: "font-medium",
									children: [
										ak[e.kind] ?? e.kind,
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
								children: [mk(e.ref), e.sha ? `@${e.sha.slice(0, 7)}` : ""]
							}), e.user ? ` · by ${e.user}` : ""]
						})
					]
				}), /* @__PURE__ */ (0, z.jsx)(nn, {
					value: e.id,
					label: "Copy run ID"
				})]
			}),
			/* @__PURE__ */ (0, z.jsx)(Ek, { run: e }),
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
						value: Sk(e)
					},
					{
						label: "Timeout",
						value: e.timeoutSeconds ? fk(e.timeoutSeconds) : void 0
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
				children: [/* @__PURE__ */ (0, z.jsx)(qe, {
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
				}), n === "results" && t.length > 0 ? /* @__PURE__ */ (0, z.jsx)(Dk, {
					run: e,
					resultRuns: t
				}) : n === "spec" ? /* @__PURE__ */ (0, z.jsx)(Me, {
					data: e.spec ?? {},
					defaultOpenDepth: 2
				}) : /* @__PURE__ */ (0, z.jsx)(wk, { run: e })]
			})
		]
	});
}
function kk({ selectedId: e, onSelect: t }) {
	let n = gk(), r = (n.data ?? []).find((t) => t.id === e);
	return n.error ? /* @__PURE__ */ (0, z.jsx)("p", {
		role: "alert",
		className: "p-4 text-sm text-red-600",
		children: n.error.message
	}) : n.data ? n.data.length === 0 ? /* @__PURE__ */ (0, z.jsx)("p", {
		className: "p-4 text-sm text-muted-foreground",
		children: "No sandbox runs yet. Pushes and hosted agent runs show up here."
	}) : /* @__PURE__ */ (0, z.jsx)(gn, {
		className: "h-full min-h-0",
		defaultSplit: 28,
		minLeft: 18,
		minRight: 40,
		leftClass: "border-r border-border",
		left: /* @__PURE__ */ (0, z.jsx)(yk, {
			runs: n.data,
			selectedId: e,
			onSelect: t
		}),
		right: r ? /* @__PURE__ */ (0, z.jsx)(Ok, { run: r }, r.id) : /* @__PURE__ */ (0, z.jsx)(j, {
			label: e ? "This run is not in the list" : "Select a run",
			description: "Its status, timing, details and log show here."
		})
	}) : /* @__PURE__ */ (0, z.jsx)("p", {
		className: "p-4 text-sm text-muted-foreground",
		children: "Loading runs…"
	});
}
// src/components/SandboxSize.tsx
var Ak = 2 ** 30, jk = "w-28 rounded border border-border bg-background px-2 py-1 text-sm";
function Mk(e) {
	return String(Number(e.toFixed(2)));
}
function Nk(e) {
	return `${Mk(e.cpuMillicores / 1e3)} CPU · ${Mk(e.memoryBytes / Ak)} GiB`;
}
function Pk(e) {
	return e instanceof Error ? e.message : String(e);
}
function Fk({ className: e, header: t, url: n, queryKey: r, canEdit: i, notes: a, hideWithoutSizes: o, changes: s = [] }) {
	let c = (0, L.useQueryClient)(), l = (0, L.useQuery)({
		queryKey: r,
		queryFn: ({ signal: e }) => Xt({
			url: n,
			signal: e,
			context: "load the organization's sandbox size"
		}),
		retry: !1
	}), [u, d] = (0, R.useState)(""), [f, p] = (0, R.useState)(""), m = (e) => (c.setQueryData(r, e), Promise.all(s.map((e) => c.invalidateQueries({ queryKey: e })))), h = (0, L.useMutation)({
		mutationFn: () => en({
			url: n,
			method: "PUT",
			context: "save the sandbox size",
			body: {
				cpuMillicores: Math.round(Number(u) * 1e3),
				memoryBytes: Math.round(Number(f) * Ak)
			}
		}),
		onSuccess: m
	}), g = (0, L.useMutation)({
		mutationFn: () => en({
			url: n,
			method: "DELETE",
			context: "return to the default sandbox size"
		}),
		onSuccess: m
	});
	if (o && l.error instanceof tn && l.error.status === 404) return null;
	let _ = l.data, v = l.error ?? h.error ?? g.error, y = u && f ? {
		cpu: Number(u),
		memory: Number(f)
	} : null;
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		className: e,
		children: [
			t,
			_ && /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
				_.size ? /* @__PURE__ */ (0, z.jsx)("p", { children: `${Nk(_.size)} per environment, set for this organization` }) : _.default && /* @__PURE__ */ (0, z.jsx)("p", { children: `${Nk(_.default)} per environment, the default` }),
				_.size && _.default && /* @__PURE__ */ (0, z.jsx)("p", {
					className: "text-muted-foreground",
					children: `The default is ${Nk(_.default)}.`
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
								className: jk,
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
								className: jk,
								type: "number",
								min: "0.25",
								step: "0.25",
								value: f,
								onChange: (e) => p(e.target.value)
							})]
						}),
						/* @__PURE__ */ (0, z.jsx)(P, {
							type: "submit",
							disabled: h.isPending || !u || !f,
							children: "Save size"
						}),
						_.size && /* @__PURE__ */ (0, z.jsx)(P, {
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
				children: Pk(v)
			})
		]
	});
}
// src/components/platform/PanelHeading.tsx
function Ik({ children: e }) {
	return /* @__PURE__ */ (0, z.jsx)("h2", {
		className: "text-lg font-semibold",
		children: e
	});
}
function Lk({ children: e }) {
	return /* @__PURE__ */ (0, z.jsx)("h3", {
		className: "text-base font-semibold",
		children: e
	});
}
// src/components/platform/dates.ts
var Rk = (e) => String(e).padStart(2, "0");
function zk(e) {
	let t = new Date(e);
	return `${Rk(t.getDate())}/${Rk(t.getMonth() + 1)}/${t.getFullYear()}`;
}
function Bk(e) {
	let t = new Date(e);
	return `${zk(t)} ${Rk(t.getHours())}:${Rk(t.getMinutes())}`;
}
function Vk(e) {
	let [t, n, r] = e.split("-");
	return `${r}/${n}/${t}`;
}
function Hk(e) {
	return Vk(e).slice(0, 5);
}
// src/components/platform/recharts.ts
var Uk;
function Wk() {
	return Uk ??= import("./src-2Xp64oSP.js").then((e) => e.t);
}
// src/components/platform/SubstrateMetricsPanel.tsx
var Gk = 8;
function Kk(e, t) {
	let n = Object.keys(e).sort();
	return n.length === 0 ? t : n.length === 1 ? e[n[0]] : n.map((t) => `${t}=${e[t]}`).join(", ");
}
function qk(e) {
	let t = /* @__PURE__ */ new Map();
	return e.forEach((e, n) => {
		for (let r of e.points) {
			let e = t.get(r.time) ?? { time: r.time };
			e[`s${n}`] = r.value, t.set(r.time, e);
		}
	}), [...t.values()].sort((e, t) => Date.parse(e.time) - Date.parse(t.time));
}
function Jk(e) {
	return new Date(e).toLocaleTimeString([], {
		hour: "2-digit",
		minute: "2-digit"
	});
}
function Yk(e) {
	return Number.isInteger(e) ? String(e) : e.toFixed(2);
}
function Xk({ rows: e, columns: t }) {
	let { CartesianGrid: n, Legend: r, Line: i, LineChart: a, ResponsiveContainer: o, Tooltip: s, XAxis: c, YAxis: l } = (0, R.use)(Wk()), u = Object.fromEntries(t.map((e) => [e.key, e.label]));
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
					tickFormatter: Jk,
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
					labelFormatter: (e) => Jk(String(e)),
					formatter: (e, t) => [Yk(Number(e)), u[String(t)]]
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
function Zk({ panel: e }) {
	let t = e.series ?? [], n = t.map((t, n) => ({
		key: `s${n}`,
		label: Kk(t.labels, e.name)
	})), r = qk(t);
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
					children: /* @__PURE__ */ (0, z.jsx)(Xk, {
						rows: r,
						columns: n.slice(0, Gk)
					})
				})
			}),
			t.length > Gk && /* @__PURE__ */ (0, z.jsxs)("p", {
				className: "text-xs text-muted-foreground",
				children: [
					"The chart shows ",
					Gk,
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
							children: Bk(e.time)
						}), n.map((t) => {
							let n = e[t.key];
							return /* @__PURE__ */ (0, z.jsx)("td", {
								className: "px-2 py-1",
								children: typeof n == "number" ? Yk(n) : "—"
							}, t.key);
						})]
					}, e.time)) })]
				})]
			})
		]
	});
}
function Qk() {
	return /* @__PURE__ */ (0, z.jsx)($k, {
		heading: "Substrate metrics",
		source: "substrate-metrics",
		url: "/api/platform/substrate/metrics",
		context: "load substrate's metrics"
	});
}
function $k({ heading: e, source: t, url: n, context: r, note: i }) {
	let a = (0, L.useQuery)({
		queryKey: Yt.platform(t),
		queryFn: ({ signal: e }) => Xt({
			url: n,
			signal: e,
			context: r
		})
	}), o = a.data, s = o?.panels.filter((e) => (e.type === "number" || e.type === "gauge") && !e.unsupported) ?? [], c = o?.panels.filter((e) => e.type === "timeseries" && !e.unsupported) ?? [], l = o?.panels.filter((e) => e.unsupported) ?? [];
	return /* @__PURE__ */ (0, z.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, z.jsxs)(Ik, { children: [e, o && /* @__PURE__ */ (0, z.jsxs)(z.Fragment, { children: [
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
					children: [" · refreshed ", Bk(o.lastRefreshedAt)]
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
			s.length > 0 && /* @__PURE__ */ (0, z.jsx)(Dr, { items: s.map((e) => ({
				label: e.name,
				value: e.value === void 0 ? "no data" : `${Yk(e.value)}${e.unit ? `${e.unit === "%" ? "" : " "}${e.unit}` : ""}`
			})) }),
			c.length > 0 && /* @__PURE__ */ (0, z.jsx)("div", {
				className: "grid gap-4 lg:grid-cols-2",
				children: c.map((e) => /* @__PURE__ */ (0, z.jsx)(Zk, { panel: e }, e.name))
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
var eA = "What the organization's environments used, sampled from substrate every 15 seconds, so a short burst may not show. Its budgets count each run's size for as long as it runs instead.";
function tA({ org: e }) {
	return /* @__PURE__ */ (0, z.jsx)($k, {
		heading: "Measured CPU and memory",
		source: `measured-usage/${e}`,
		url: `/api/platform/orgs/${encodeURIComponent(e)}/measured-usage`,
		context: "load the organization's measured CPU and memory",
		note: eA
	});
}
function nA() {
	return (0, L.useQuery)(tw()).data?.org.role === "org:admin" ? /* @__PURE__ */ (0, z.jsx)($k, {
		heading: "Measured CPU and memory",
		source: "measured-usage",
		url: "/api/usage/measured",
		context: "load the organization's measured CPU and memory",
		note: eA
	}) : null;
}
export { cD as $, bn as $i, zC as $n, gh as $r, dT as $t, JD as A, Yn as Ai, Dw as An, kx as Ar, VT as At, kD as B, Fn as Bi, ew as Bn, Sx as Br, PT as Bt, BD as C, nr as Ci, $w as Cn, bx as Cr, pE as Ct, HD as D, Qn as Di, jw as Dn, xx as Dr, rE as Dt, YD as E, $n as Ei, Nw as En, _x as Er, aE as Et, xD as F, Un as Fi, hw as Fn, Yb as Fr, qT as Ft, bD as G, An as Gi, fw as Gn, Rb as Gr, AT as Gt, OD as H, Nn as Hi, uw as Hn, wx as Hr, LT as Ht, ID as I, Hn as Ii, nw as In, Ub as Ir, WT as It, vD as J, Dn as Ji, dw as Jn, Zh as Jr, CT as Jt, yD as K, kn as Ki, pw as Kn, Lb as Kr, TT as Kt, CD as L, Vn as Li, rw as Ln, Dx as Lr, GT as Lt, ED as M, Jn as Mi, Q as Mn, mx as Mr, QT as Mt, DD as N, Gn as Ni, Tw as Nn, Vb as Nr, $T as Nt, XD as O, Xn as Oi, kw as On, $b as Or, oE as Ot, wD as P, Wn as Pi, vw as Pn, Bb as Pr, UT as Pt, lD as Q, Sn as Qi, RC as Qn, _h as Qr, pT as Qt, MD as R, zn as Ri, sw as Rn, Hb as Rr, YT as Rt, ND as S, rr as Si, Jw as Sn, Tx as Sr, sE as St, VD as T, er as Ti, Sw as Tn, lx as Tr, hE as Tt, SD as U, Mn as Ui, tw as Un, Gb as Ur, BT as Ut, AD as V, Pn as Vi, lw as Vn, vx as Vr, IT as Vt, TD as W, jn as Wi, aw as Wn, cx as Wr, kT as Wt, hD as X, wn as Xi, iw as Xn, bh as Xr, mT as Xt, _D as Y, En as Yi, $C as Yn, yh as Yr, _T as Yt, sD as Z, xn as Zi, ZC as Zn, mh as Zr, fT as Zt, uk as _, Wr as _i, qw as _n, Wb as _r, zE as _t, zk as a, pn as aa, Bc as ai, cT as an, _C as ar, wE as at, BO as b, Sr as bi, Zw as bn, Xb as br, SE as bt, Hk as c, sn as ca, Vs as ci, Iw as cn, BS as cr, VE as ct, Fk as d, nn as da, Li as di, Hw as dn, vS as dr, FE as dt, _n as ea, hh as ei, oT as en, NC as er, pD as et, Mk as f, gi as fi, Uw as fn, Ax as fr, IE as ft, ak as g, Xr as gi, Gw as gn, Zb as gr, jE as gt, kk as h, ii as hi, Lw as hn, ux as hr, KE as ht, Wk as i, hn as ia, Vc as ii, aT as in, hC as ir, TE as it, GD as j, qn as ji, ww as jn, nx as jr, JT as jt, WD as k, Kn as ki, Ow as kn, Ex as kr, XT as kt, Ik as l, on as la, ks as li, Rw as ln, RS as lr, ME as lt, Ek as m, ai as mi, Fw as mn, Cx as mr, NE as mt, nA as n, fn as na, Km as ni, lT as nn, kC as nr, YE as nt, Bk as o, ln as oa, pc as oi, iT as on, gC as or, AE as ot, Nk as p, oi as pi, Bw as pn, Kb as pr, GE as pt, gD as q, On as qi, ow as qn, w_ as qr, xT as qt, Qk as r, mn as ra, pd as ri, uT as rn, OC as rr, EE as rt, Vk as s, cn as sa, Gs as si, eT as sn, VS as sr, PE as st, tA as t, gn as ta, ph as ti, sT as tn, PC as tr, rD as tt, Lk as u, an as ua, va as ui, Vw as un, xS as ur, LE as ut, gk as v, Ur as vi, Qw as vn, px as vr, vE as vt, UD as w, tr as wi, Kw as wn, Ox as wr, dE as wt, LD as x, ir as xi, Yw as xn, rx as xr, yE as xt, $O as y, Dr as yi, Xw as yn, ix as yr, xE as yt, jD as z, In as zi, cw as zn, yx as zr, jT as zt };
