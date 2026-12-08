import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { t as n } from "./react-dom-CRPOtg5J.js";
import { t as r } from "./jsx-runtime-C0KsAkZQ.js";
import { d as i, s as a } from "./use-theme-BGECYsRR.js";
import { c as o, i as s, l as c, r as l, t as u } from "./UiClose-BzvHrl_N.js";
import { o as d } from "./field-clear-button-C5ddA2ui.js";
import { o as f, r as p, t as m } from "./button-n0Hr0htD.js";
import { $ as h, B as g, Bt as _, C as v, E as y, Ft as b, G as x, K as S, Nt as C, Ot as ee, Pt as w, Rt as T, S as E, T as D, Tt as te, V as ne, Vt as O, W as k, X as re, Y as ie, Yt as A, Z as ae, _ as j, _t as oe, at as M, b as se, ct as ce, et as le, gt as ue, h as N, jt as P, lt as de, m as fe, mt as pe, nt as me, ot as he, qt as ge, st as _e, tt as ve, w as ye, y as be } from "./Tabs-B3bnT8VR.js";
import { a as xe, c as Se, f as Ce, i as F, n as we, o as Te, p as Ee, r as De, s as Oe, u as ke } from "./SegmentedControl-DrPy82tQ.js";
import { a as Ae, l as je, n as Me, o as Ne, s as Pe } from "./floating-ui.react-dom-BpazWK08.js";
import { t as Fe } from "./WorkloadPicker-CX-m6-8L.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/hooks/use-container-width.js
var I = /* @__PURE__ */ e(r(), 1), L = /* @__PURE__ */ e(t(), 1);
function Ie(e) {
	let [t, n] = (0, L.useState)(null), [r, i] = (0, L.useState)(!0);
	return (0, L.useLayoutEffect)(() => {
		if (!t) return;
		let n = () => {
			let n = t.getBoundingClientRect().width, r = n <= 0 || n >= e;
			i((e) => e === r ? e : r);
		};
		n();
		let r = typeof ResizeObserver > "u" ? null : ResizeObserver;
		if (!r) return window.addEventListener("resize", n), () => window.removeEventListener("resize", n);
		let a = new r(n);
		return a.observe(t), window.addEventListener("resize", n), () => {
			a.disconnect(), window.removeEventListener("resize", n);
		};
	}, [t, e]), {
		ref: n,
		wider: r
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/hooks/density-provider.js
function Le({ density: e, children: t }) {
	let n = (0, L.useMemo)(() => ({
		density: e,
		setDensity: () => {}
	}), [e]);
	return /* @__PURE__ */ (0, I.jsx)(o.Provider, {
		value: n,
		children: t
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/hooks/use-sort.js
function Re(e, t) {
	return t.split(".").reduce((e, t) => {
		if (e && typeof e == "object") return e[t];
	}, e);
}
function ze(e, t = {}) {
	let { defaultKey: n, defaultDir: r = "asc", sort: i, onSortChange: a, manual: o = !1, resolvers: s } = t, [c, l] = (0, L.useState)(n ? {
		key: n,
		dir: r
	} : null), u = i !== void 0, d = u ? i : c;
	function f(e) {
		let t = d?.key === e ? d.dir === "asc" ? {
			key: e,
			dir: "desc"
		} : null : {
			key: e,
			dir: "asc"
		};
		u ? a?.(t) : l(t);
	}
	return {
		sorted: (0, L.useMemo)(() => {
			if (!e) return [];
			if (o || !d) return e;
			let { key: t, dir: n } = d, r = s?.[t], i = (e) => r ? r(e) : Re(e, t);
			return [...e].sort((e, t) => {
				let r = i(e), a = i(t);
				if (r == null && a == null) return 0;
				if (r == null) return 1;
				if (a == null) return -1;
				let o = typeof r == "number" && typeof a == "number" ? r - a : String(r).localeCompare(String(a));
				return n === "asc" ? o : -o;
			});
		}, [
			e,
			o,
			d,
			s
		]),
		sort: d,
		toggle: f
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/tri-state.js
function Be(e) {
	return e === void 0 || !e && void 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/TriStateToggle.js
var Ve = {
	unset: "Any",
	on: "Yes",
	off: "No"
};
function He({ value: e, onChange: t, label: n, labels: r, id: i, size: a = "sm", disabled: o, className: s }) {
	let c = {
		...Ve,
		...r
	}, d = e === void 0 ? "unset" : e ? "on" : "off", p = d === "on" ? ke : d === "off" ? u : oe, m = d === "on" ? "border-green-500/50 bg-green-500/10 text-green-700 dark:text-green-400" : d === "off" ? "border-red-500/50 bg-red-500/10 text-red-700 dark:text-red-400" : "border-input bg-muted/30 text-muted-foreground";
	return /* @__PURE__ */ (0, I.jsx)("button", {
		type: "button",
		...i === void 0 ? {} : { id: i },
		role: "checkbox",
		"aria-checked": e === void 0 ? "mixed" : e,
		"aria-label": n,
		title: `${n}: ${c[d]}. Click to cycle.`,
		disabled: o,
		onClick: () => t(Be(e)),
		className: f("inline-flex shrink-0 items-center justify-center rounded-md border transition-colors", "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring", a === "sm" ? "h-6 w-6" : "h-8 w-8", m, o ? "opacity-60" : "hover:brightness-95", s),
		children: /* @__PURE__ */ (0, I.jsx)(l, {
			icon: p,
			className: a === "sm" ? "h-3.5 w-3.5" : "h-4 w-4"
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiWatch.js
var Ue = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "M128 42a94 94 0 1 0 94 94a94.11 94.11 0 0 0-94-94m0 176a82 82 0 1 1 82-82a82.1 82.1 0 0 1-82 82m44.24-126.24a6 6 0 0 1 0 8.48l-40 40a6 6 0 1 1-8.48-8.48l40-40a6 6 0 0 1 8.48 0M98 16a6 6 0 0 1 6-6h48a6 6 0 0 1 0 12h-48a6 6 0 0 1-6-6"
	})
}), {
	__source: "ph:timer-light",
	__viewBox: "0 0 256 256",
	__group: "time",
	__consumerName: "watch",
	displayName: "UiWatch"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "M128 40a96 96 0 1 0 96 96a96.11 96.11 0 0 0-96-96m45.66 61.66l-40 40a8 8 0 0 1-11.32-11.32l40-40a8 8 0 0 1 11.32 11.32M96 16a8 8 0 0 1 8-8h48a8 8 0 0 1 0 16h-48a8 8 0 0 1-8-8"
	})
}), {
	__source: "ph:timer-fill",
	__viewBox: "0 0 256 256",
	__group: "time",
	__consumerName: "watch",
	displayName: "UiWatchFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/TimeRange.js
var We = /^\d{4}-\d{2}-\d{2}$/, Ge = [
	{
		id: "minutes",
		label: "Min",
		chips: [
			{
				label: "5m",
				token: "now-5m"
			},
			{
				label: "15m",
				token: "now-15m"
			},
			{
				label: "30m",
				token: "now-30m"
			}
		]
	},
	{
		id: "hours",
		label: "Hr",
		chips: [
			{
				label: "1h",
				token: "now-1h"
			},
			{
				label: "2h",
				token: "now-2h"
			},
			{
				label: "4h",
				token: "now-4h"
			},
			{
				label: "8h",
				token: "now-8h"
			},
			{
				label: "12h",
				token: "now-12h"
			}
		]
	},
	{
		id: "days",
		label: "Day",
		chips: [
			{
				label: "1d",
				token: "now-1d"
			},
			{
				label: "2d",
				token: "now-2d"
			},
			{
				label: "3d",
				token: "now-3d"
			},
			{
				label: "1w",
				token: "now-1w"
			}
		]
	},
	{
		id: "weeks",
		label: "Wk+",
		chips: [
			{
				label: "2w",
				token: "now-2w"
			},
			{
				label: "1M",
				token: "now-1M"
			},
			{
				label: "3M",
				token: "now-3M"
			},
			{
				label: "6M",
				token: "now-6M"
			},
			{
				label: "1y",
				token: "now-1y"
			}
		]
	}
], Ke = {
	min: Ge[0],
	hr: Ge[1],
	day: Ge[2],
	"wk+": Ge[3]
}, qe = [
	{
		id: "days",
		label: "Day",
		chips: [
			{
				label: "1d",
				token: "now-1d"
			},
			{
				label: "2d",
				token: "now-2d"
			},
			{
				label: "3d",
				token: "now-3d"
			},
			{
				label: "7d",
				token: "now-7d"
			}
		]
	},
	{
		id: "weeks",
		label: "Wk",
		chips: [
			{
				label: "1w",
				token: "now-1w"
			},
			{
				label: "2w",
				token: "now-2w"
			},
			{
				label: "4w",
				token: "now-4w"
			}
		]
	},
	{
		id: "months",
		label: "Mo",
		chips: [
			{
				label: "1M",
				token: "now-1M"
			},
			{
				label: "3M",
				token: "now-3M"
			},
			{
				label: "6M",
				token: "now-6M"
			},
			{
				label: "1y",
				token: "now-1y"
			}
		]
	}
], Je = {
	this: {
		id: "this",
		label: "This",
		chips: [
			{
				label: "Week",
				token: "now/w",
				to: "now/w+1w",
				ariaLabel: "this week"
			},
			{
				label: "Month",
				token: "now/M",
				to: "now/M+1M",
				ariaLabel: "this month"
			},
			{
				label: "Quarter",
				token: "now/q",
				to: "now/q+1q",
				ariaLabel: "this quarter"
			},
			{
				label: "Year",
				token: "now/y",
				to: "now/y+1y",
				ariaLabel: "this year"
			}
		]
	},
	last: {
		id: "last",
		label: "Last",
		chips: [
			{
				label: "Week",
				token: "now/w-1w",
				to: "now/w",
				ariaLabel: "last week"
			},
			{
				label: "Month",
				token: "now/M-1M",
				to: "now/M",
				ariaLabel: "last month"
			},
			{
				label: "Quarter",
				token: "now/q-1q",
				to: "now/q",
				ariaLabel: "last quarter"
			},
			{
				label: "Year",
				token: "now/y-1y",
				to: "now/y",
				ariaLabel: "last year"
			}
		]
	}
};
function Ye({ kind: e = "time", label: t = "Time range", from: n = "", to: r = "", onApply: i, presets: a, chipRows: o, startOnly: s = !1, timeEnabled: c = !1, timeZone: u, timeZones: d, fromPlaceholder: p, toPlaceholder: h, emptyLabel: _, align: v = "right", disabled: y = !1, className: E, triggerClassName: D, panelClassName: te, compact: ne = !1, inline: k = !1 }) {
	let [re, ie] = (0, L.useState)(!1), A = k || re, [ae, j] = (0, L.useState)(n), [oe, M] = (0, L.useState)(r), se = (e, t) => c ? ot(e, t) : e, ce = se(u ?? B(), "the timeZone prop"), [le, ue] = (0, L.useState)(ce), N = lt(d, le);
	N.forEach((e) => se(e, "an entry of timeZones"));
	let { rows: de, presets: fe } = Ze(e, a, o, s), pe = Se(), { refs: me, floatingStyles: he, context: ge } = b({
		open: re,
		onOpenChange: ie,
		placement: v === "left" ? "bottom-start" : "bottom-end",
		whileElementsMounted: je,
		middleware: [
			Ae(6),
			Me({ padding: 8 }),
			Ne({ padding: 8 })
		]
	}), { getReferenceProps: _e, getFloatingProps: ve } = T([
		C(ge),
		w(ge, { escapeKey: !1 }),
		O(ge, { role: "dialog" })
	]);
	Oe(re, () => {
		ie(!1), me.domReference.current instanceof HTMLElement && me.domReference.current.focus();
	}), (0, L.useEffect)(() => {
		A && (j(n), M(r), ue(ce));
	}, [
		n,
		A,
		ce,
		r
	]);
	let ye = s ? n.trim() ? "now" : "" : r, be = rt(n, ye, de, fe) ?? ct(e, n, ye, _, c ? ce : void 0), xe = at(e, n, {
		timeEnabled: c,
		timeZone: le
	});
	function Ce(t, n) {
		let r = at(e, t, {
			timeEnabled: c,
			timeZone: le,
			bareDateIsZoneMidnight: s
		});
		i(r, s ? r ? "now" : "" : at(e, n, {
			timeEnabled: c,
			timeZone: le
		})), ie(!1);
	}
	function F() {
		j(""), M(""), i("", ""), ie(!1);
	}
	let we = /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [
		!k && /* @__PURE__ */ (0, I.jsxs)("div", {
			className: "flex items-center justify-between border-b border-border/60 px-3.5 py-2.5",
			children: [/* @__PURE__ */ (0, I.jsx)("span", {
				className: "text-[10px] font-semibold uppercase tracking-wider text-muted-foreground",
				children: t
			}), /* @__PURE__ */ (0, I.jsx)("span", {
				className: "font-mono text-[10px] text-muted-foreground",
				children: c ? le : "Relative"
			})]
		}),
		/* @__PURE__ */ (0, I.jsxs)("div", {
			className: "min-h-0 flex-1 overflow-y-auto",
			children: [
				de.length > 0 && /* @__PURE__ */ (0, I.jsx)(z, {
					rows: de,
					activeToken: xe,
					onApply: Ce
				}),
				fe.length > 0 && /* @__PURE__ */ (0, I.jsx)("div", {
					className: de.length > 0 ? "px-3.5 pb-3" : "px-3.5 pt-3",
					children: /* @__PURE__ */ (0, I.jsx)(nt, {
						presets: fe,
						onApply: Ce
					})
				}),
				/* @__PURE__ */ (0, I.jsxs)("div", {
					className: "border-t border-border/60 bg-muted/30 px-3.5 py-2.5",
					children: [/* @__PURE__ */ (0, I.jsxs)("div", {
						className: "mb-1.5 flex flex-wrap items-center justify-between gap-2",
						children: [/* @__PURE__ */ (0, I.jsx)("div", {
							className: "text-[10px] font-semibold uppercase tracking-wider text-muted-foreground",
							children: "Custom"
						}), c && /* @__PURE__ */ (0, I.jsxs)("div", {
							className: "flex min-w-0 items-center gap-1.5",
							children: [/* @__PURE__ */ (0, I.jsx)("span", {
								className: "text-[10px] font-semibold uppercase tracking-wider text-muted-foreground",
								children: "TZ"
							}), /* @__PURE__ */ (0, I.jsx)(g, {
								"aria-label": `${t} timezone`,
								value: le,
								options: N.map((e) => ({
									value: e,
									label: e
								})),
								onChange: (e) => ue(se(e.target.value, "the selected time zone")),
								className: "h-7 w-40 truncate px-2 pr-7 font-mono text-xs"
							})]
						})]
					}), /* @__PURE__ */ (0, I.jsxs)("div", {
						className: f("grid gap-1.5", !s && !k && "md:grid-cols-[1fr_auto_1fr] md:items-center"),
						children: [/* @__PURE__ */ (0, I.jsx)(Xe, {
							"aria-label": `${t} from`,
							placeholder: p ?? (e === "date" ? "YYYY-MM-DD or now-1d" : "now-24h"),
							value: ae,
							onChange: j,
							onClear: () => j(""),
							pickerKind: e,
							inlineCalendar: k,
							timeEnabled: c,
							timeZone: le
						}), !s && /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [!k && /* @__PURE__ */ (0, I.jsx)(l, {
							icon: x,
							className: "hidden text-muted-foreground text-[12px] md:block"
						}), /* @__PURE__ */ (0, I.jsx)(Xe, {
							"aria-label": `${t} to`,
							placeholder: h ?? (e === "date" ? "YYYY-MM-DD or now" : "now"),
							value: oe,
							onChange: M,
							onClear: () => M(""),
							pickerKind: e,
							inlineCalendar: k,
							timeEnabled: c,
							timeZone: le
						})] })]
					})]
				})
			]
		}),
		/* @__PURE__ */ (0, I.jsxs)("div", {
			className: f("flex items-center border-t border-border/60 px-3 py-2", k ? "justify-end" : "justify-between"),
			children: [!k && /* @__PURE__ */ (0, I.jsx)(m, {
				type: "button",
				variant: "ghost",
				size: "sm",
				className: "h-7 px-2.5 text-xs",
				disabled: s ? !n : !n && !r,
				onClick: F,
				children: "Clear"
			}), /* @__PURE__ */ (0, I.jsxs)("div", {
				className: "flex gap-1.5",
				children: [!k && /* @__PURE__ */ (0, I.jsx)(m, {
					type: "button",
					variant: "ghost",
					size: "sm",
					className: "h-7 px-2.5 text-xs",
					onClick: () => ie(!1),
					children: "Cancel"
				}), /* @__PURE__ */ (0, I.jsx)(m, {
					type: "button",
					variant: "default",
					size: "sm",
					className: "h-7 px-3.5 text-xs",
					onClick: () => Ce(ae, oe),
					children: "Apply"
				})]
			})]
		})
	] });
	return k ? /* @__PURE__ */ (0, I.jsx)("div", {
		role: "group",
		"aria-label": t,
		className: f("flex min-w-0 flex-col", E),
		children: we
	}) : /* @__PURE__ */ (0, I.jsxs)("div", {
		className: f("inline-flex", E),
		children: [/* @__PURE__ */ (0, I.jsxs)(m, {
			ref: me.setReference,
			type: "button",
			variant: "outline",
			size: "sm",
			"aria-label": ne ? `${t} filter: ${be}` : `${t} filter`,
			title: ne ? be : void 0,
			disabled: y,
			className: f("h-7 min-w-0 text-xs font-normal", ne ? "w-8 justify-center px-0 max-md:h-8" : "w-fit max-w-[12rem] gap-2 px-2", D),
			..._e(),
			children: [/* @__PURE__ */ (0, I.jsx)(l, {
				icon: e === "time" ? Ue : S,
				className: "text-muted-foreground text-[14px]"
			}), !ne && /* @__PURE__ */ (0, I.jsx)("span", {
				className: "truncate font-normal tabular-nums",
				children: be
			})]
		}), re && /* @__PURE__ */ (0, I.jsx)(P, { children: /* @__PURE__ */ (0, I.jsx)(ee, {
			context: ge,
			modal: !1,
			children: /* @__PURE__ */ (0, I.jsx)("div", {
				ref: me.setFloating,
				role: "dialog",
				"aria-label": t,
				style: {
					...he,
					zIndex: pe
				},
				className: f("flex max-h-[min(32rem,calc(100vh-2rem))] w-[22.5rem] max-w-[calc(100vw-1rem)] flex-col overflow-hidden rounded-lg border border-border bg-popover text-popover-foreground shadow-lg shadow-black/10 outline-none", te),
				...ve(),
				children: we
			})
		}) })]
	});
}
function Xe({ value: e, onChange: t, onClear: n, placeholder: r, pickerKind: i, inlineCalendar: a, timeEnabled: o, timeZone: s, ...c }) {
	let l = c["aria-label"], u = i !== void 0, d = i === "time" && o, { date: f, time: p } = tt(e, d ? s : void 0), [m, h] = (0, L.useState)(!1);
	function g(e) {
		t(d ? e ? p ? `${e}T${p}` : e : p ? `T${p}` : "" : e);
	}
	function _(e) {
		t(e ? f ? `${f}T${e}` : `T${e}` : f);
	}
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		className: "space-y-1",
		children: [
			/* @__PURE__ */ (0, I.jsx)($e, {
				ariaLabel: l,
				placeholder: r,
				value: d ? f : e,
				onChange: d ? g : t,
				onClear: n,
				showCalendar: u,
				...a ? { inlineCalendar: {
					expanded: m,
					onToggle: () => h((e) => !e)
				} } : {}
			}),
			a && u && m && /* @__PURE__ */ (0, I.jsx)("div", {
				className: "rounded-md border border-border bg-background p-2",
				children: /* @__PURE__ */ (0, I.jsx)(k, {
					value: We.test(f.trim()) ? f.trim() : "",
					onSelect: g
				})
			}),
			d && /* @__PURE__ */ (0, I.jsx)(et, {
				ariaLabel: `${l} time`,
				value: p,
				onChange: _
			})
		]
	});
}
function Ze(e, t, n, r = !1) {
	let i = Qe(e, t, n);
	return r ? {
		rows: i.rows.map((e) => ({
			...e,
			chips: e.chips.filter((e) => (e.to ?? "now") === "now")
		})).filter((e) => e.chips.length > 0),
		presets: i.presets.filter((e) => e.to === "now")
	} : i;
}
function Qe(e, t, n) {
	if (t === void 0) return {
		rows: n ?? (e === "date" ? qe : Ge),
		presets: []
	};
	let r = n ? [...n] : [], i = [];
	for (let e of t) typeof e == "string" ? e === "this" || e === "last" ? r.push(Je[e]) : r.push(Ke[e]) : i.push(e);
	return {
		rows: r,
		presets: i
	};
}
function $e({ ariaLabel: e, value: t, onChange: n, onClear: r, placeholder: i, showCalendar: a, inlineCalendar: o }) {
	let s = (0, L.useRef)(null), c = t.length > 0;
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		className: "relative",
		children: [
			/* @__PURE__ */ (0, I.jsx)("input", {
				type: "text",
				"aria-label": e,
				placeholder: i,
				value: t,
				onChange: (e) => n(e.target.value),
				className: f("h-8 w-full rounded-md border border-input bg-background px-2 font-mono text-xs outline-none focus-visible:ring-2 focus-visible:ring-ring", a && c ? "pr-12" : "pr-7")
			}),
			c && /* @__PURE__ */ (0, I.jsx)("button", {
				type: "button",
				"aria-label": `Clear ${e}`,
				onClick: r,
				className: f("absolute inset-y-0 inline-flex w-5 items-center justify-center text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring", a ? "right-6" : "right-1"),
				children: /* @__PURE__ */ (0, I.jsx)(l, {
					icon: u,
					className: "text-[12px]"
				})
			}),
			a && /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [!o && /* @__PURE__ */ (0, I.jsx)("input", {
				ref: s,
				type: "date",
				tabIndex: -1,
				"aria-hidden": "true",
				value: We.test(t.trim()) ? t.trim() : "",
				onChange: (e) => n(e.target.value),
				className: "pointer-events-none absolute left-0 top-0 h-0 w-0 opacity-0"
			}), /* @__PURE__ */ (0, I.jsx)("button", {
				type: "button",
				"aria-label": `Pick ${e}`,
				...o ? { "aria-expanded": o.expanded } : {},
				onClick: () => o ? o.onToggle() : s.current?.showPicker?.(),
				className: "absolute inset-y-0 right-1 inline-flex w-5 items-center justify-center text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
				children: /* @__PURE__ */ (0, I.jsx)(l, {
					icon: S,
					className: "text-[12px]"
				})
			})] })
		]
	});
}
function et({ ariaLabel: e, value: t, onChange: n }) {
	return /* @__PURE__ */ (0, I.jsx)("input", {
		type: "time",
		"aria-label": e,
		value: t,
		onChange: (e) => n(e.target.value),
		className: "h-8 w-full rounded-md border border-input bg-background px-2 font-mono text-xs outline-none focus-visible:ring-2 focus-visible:ring-ring"
	});
}
function tt(e, t) {
	let n = e.trim();
	if (t && mt(n)) {
		let e = new Date(n);
		if (!Number.isNaN(e.getTime())) return R(e, t);
	}
	let r = /^(\d{4}-\d{2}-\d{2})?T?(\d{2}:\d{2})?/.exec(n);
	return !r || n.startsWith("now") || /^[+-]/.test(n) ? {
		date: n,
		time: ""
	} : {
		date: r[1] ?? "",
		time: r[2] ?? ""
	};
}
function R(e, t) {
	let n = Object.fromEntries(new Intl.DateTimeFormat("en-US", {
		timeZone: t,
		year: "numeric",
		month: "2-digit",
		day: "2-digit",
		hour: "2-digit",
		minute: "2-digit",
		hourCycle: "h23"
	}).formatToParts(e).filter((e) => e.type !== "literal").map((e) => [e.type, e.value]));
	return {
		date: `${n.year}-${n.month}-${n.day}`,
		time: `${n.hour}:${n.minute}`
	};
}
function z({ rows: e, activeToken: t, onApply: n }) {
	return e.length === 0 ? null : /* @__PURE__ */ (0, I.jsx)("div", {
		className: "px-3.5 py-3",
		role: "list",
		"aria-label": "Time filters",
		children: e.map((r, i) => /* @__PURE__ */ (0, I.jsxs)("div", {
			className: f("grid grid-cols-[2rem_1fr] items-center gap-2", i === e.length - 1 ? "" : "mb-1.5"),
			role: "listitem",
			children: [/* @__PURE__ */ (0, I.jsx)("span", {
				className: "text-[9.5px] font-bold uppercase tracking-wider text-muted-foreground",
				children: r.label
			}), /* @__PURE__ */ (0, I.jsx)("div", {
				className: "flex divide-x divide-border overflow-hidden rounded-[5px] border border-border",
				children: r.chips.map((e) => {
					let r = e.token === t;
					return /* @__PURE__ */ (0, I.jsx)("button", {
						type: "button",
						title: e.title ?? e.ariaLabel ?? e.token,
						"aria-label": e.ariaLabel ?? e.token,
						"aria-pressed": r,
						onClick: () => n(e.token, e.to ?? "now"),
						className: f("flex-1 min-w-0 px-0 py-1.5 text-center font-mono text-[11.5px] leading-none transition-colors focus-visible:relative focus-visible:z-10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring", r ? "bg-foreground font-semibold text-background" : "bg-background font-medium text-muted-foreground hover:bg-muted"),
						children: e.label
					}, e.token);
				})
			})]
		}, r.id))
	});
}
function nt({ presets: e, onApply: t }) {
	return e.length === 0 ? null : /* @__PURE__ */ (0, I.jsx)("div", {
		className: "mb-3 space-y-1",
		role: "list",
		"aria-label": "Time filters",
		children: e.map((e) => /* @__PURE__ */ (0, I.jsxs)("button", {
			type: "button",
			className: "flex h-8 w-full items-center justify-between gap-3 rounded-md border border-border bg-background px-2 text-left text-xs hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
			onClick: () => t(e.from, e.to),
			children: [/* @__PURE__ */ (0, I.jsx)("span", {
				className: "min-w-0 truncate font-medium",
				children: e.label
			}), /* @__PURE__ */ (0, I.jsx)("span", {
				className: "shrink-0 font-mono text-[11px] text-muted-foreground",
				children: it(e)
			})]
		}, `${e.label}-${e.from}-${e.to}`))
	});
}
function rt(e, t, n, r) {
	let i = e.trim(), a = t.trim();
	if (i || a) {
		for (let e of n) for (let t of e.chips) if (t.token === i && (t.to ?? "now") === a) return t.ariaLabel ?? t.title ?? t.label;
		return r.find((e) => e.from === i && e.to === a)?.label;
	}
}
function it({ from: e, to: t }) {
	return e ? !t || t === "now" ? e : `${e} -> ${t}` : t;
}
function at(e, t, n = {}) {
	let r = t.trim();
	if (!r) return "";
	if (r === "now" || r.startsWith("now")) return r;
	if (e === "time" && /^[+-]\d/.test(r)) return `now${r}`;
	if (e === "time" && n.timeEnabled) {
		let e = /^\d{4}-\d{2}-\d{2}$/.test(r);
		return e && !n.bareDateIsZoneMidnight ? r : ut(e ? `${r}T00:00` : r, n.timeZone ?? B());
	}
	return r;
}
function ot(e, t) {
	try {
		new Intl.DateTimeFormat("en-US", { timeZone: e });
	} catch (n) {
		throw Error(`TimeRange: ${t} ${JSON.stringify(e)} is not a valid IANA time zone`, { cause: n });
	}
	return e;
}
function st(e, t) {
	if (!t || !mt(e)) return e;
	let n = new Date(e);
	if (Number.isNaN(n.getTime())) return e;
	let { date: r, time: i } = R(n, t);
	return `${r} ${i}`;
}
function ct(e, t, n, r, i) {
	let a = t.trim(), o = n.trim();
	if (!a && !o) return r ?? (e === "date" ? "Any date" : "Any time");
	if (e === "time") {
		let t = st(at(e, a), i), n = st(at(e, o || "now"), i);
		return t ? n === "now" ? t : `${t} -> ${n}` : n;
	}
	return a && o && a === o ? a : a ? o ? `${a} -> ${o}` : a : o;
}
function B() {
	try {
		return Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";
	} catch {
		return "UTC";
	}
}
function lt(e, t) {
	let n = e && e.length > 0 ? e : [t, "UTC"];
	return Array.from(new Set([
		t,
		...n,
		"UTC"
	].filter(Boolean)));
}
function ut(e, t) {
	if (!pt(e) || mt(e)) return e;
	let n = e.match(/^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})(?::(\d{2}))?(?:\.\d+)?$/);
	if (!n) return e;
	let [, r, i, a, o, s, c = "00"] = n;
	return `${r}-${i}-${a}T${o}:${s}:${c}${gt(ft(t, Date.UTC(Number(r), Number(i) - 1, Number(a), Number(o), Number(s), Number(c))))}`;
}
var dt = 864e5;
function ft(e, t) {
	let n = [ht(e, t - dt), ht(e, t + dt)], r = n.filter((n) => ht(e, t - n * 6e4) === n);
	return r.length === 0 ? Math.min(...n) : Math.max(...r);
}
function pt(e) {
	return /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(?::\d{2})?(?:\.\d+)?$/.test(e.trim());
}
function mt(e) {
	return /(?:Z|[+-]\d{2}:?\d{2})$/i.test(e.trim());
}
function ht(e, t) {
	let n = new Intl.DateTimeFormat("en-US", {
		timeZone: e,
		year: "numeric",
		month: "2-digit",
		day: "2-digit",
		hour: "2-digit",
		minute: "2-digit",
		second: "2-digit",
		hourCycle: "h23"
	}), r = Object.fromEntries(n.formatToParts(new Date(t)).filter((e) => e.type !== "literal").map((e) => [e.type, e.value]));
	return (Date.UTC(Number(r.year), Number(r.month) - 1, Number(r.day), Number(r.hour), Number(r.minute), Number(r.second)) - t) / 6e4;
}
function gt(e) {
	let t = e >= 0 ? "+" : "-", n = Math.abs(e);
	return `${t}${Math.floor(n / 60).toString().padStart(2, "0")}:${Math.floor(n % 60).toString().padStart(2, "0")}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/slider-shared.js
var _t = "pointer-events-none absolute inset-0 h-6 w-full appearance-none bg-transparent [&::-webkit-slider-runnable-track]:h-1 [&::-webkit-slider-runnable-track]:rounded-full [&::-webkit-slider-runnable-track]:bg-transparent [&::-moz-range-track]:h-1 [&::-moz-range-track]:rounded-full [&::-moz-range-track]:bg-transparent", vt = "[&::-webkit-slider-thumb]:pointer-events-auto [&::-webkit-slider-thumb]:mt-[-5px] [&::-webkit-slider-thumb]:size-3.5 [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:border [&::-webkit-slider-thumb]:border-background/80 [&::-webkit-slider-thumb]:bg-muted-foreground [&::-webkit-slider-thumb]:shadow-sm [&::-moz-range-thumb]:pointer-events-auto [&::-moz-range-thumb]:size-3.5 [&::-moz-range-thumb]:appearance-none [&::-moz-range-thumb]:rounded-full [&::-moz-range-thumb]:border [&::-moz-range-thumb]:border-background/80 [&::-moz-range-thumb]:bg-muted-foreground [&::-moz-range-thumb]:shadow-sm", yt = "h-7 min-w-0 rounded-md border border-input bg-background px-2 text-right font-mono text-xs tabular-nums text-foreground outline-none focus-visible:ring-2 focus-visible:ring-ring";
function bt(e, t, n) {
	return Math.min(n, Math.max(t, e));
}
function xt(e, { base: t, step: n, min: r, max: i }) {
	if (!(n > 0)) return bt(e, r, i);
	let a = t + Math.round((e - t) / n) * n;
	return a < r ? bt(t + Math.ceil((r - t) / n) * n, r, i) : a > i ? bt(t + Math.floor((i - t) / n) * n, r, i) : a;
}
function St(e, t, n) {
	return n <= t ? 0 : (e - t) / (n - t) * 100;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/RangeSlider.js
function Ct({ min: e, max: t, value: n, onChange: r, step: i = 1, ariaLabelMin: a = "Minimum value", ariaLabelMax: o = "Maximum value", editable: s = !1, className: c, trackClassName: l, rangeClassName: u, thumbClassName: d }) {
	let [p, m] = Tt(n, e, t);
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		className: f(s && "space-y-2", c),
		children: [/* @__PURE__ */ (0, I.jsxs)("div", {
			className: "relative h-6",
			children: [
				/* @__PURE__ */ (0, I.jsx)("div", { className: f("absolute left-0 right-0 top-1/2 h-1 -translate-y-1/2 rounded-full bg-border", l) }),
				/* @__PURE__ */ (0, I.jsx)("div", {
					className: f("absolute top-1/2 h-1 -translate-y-1/2 rounded-full bg-primary/70", u),
					style: {
						left: `${St(p, e, t)}%`,
						right: `${100 - St(m, e, t)}%`
					}
				}),
				/* @__PURE__ */ (0, I.jsx)("input", {
					type: "range",
					"aria-label": a,
					min: e,
					max: t,
					step: i,
					value: p,
					className: f(_t, vt, d),
					style: { zIndex: p >= t ? 30 : 20 },
					onChange: (n) => {
						let i = bt(Number(n.target.value), e, t);
						r([Math.min(i, m), m]);
					}
				}),
				/* @__PURE__ */ (0, I.jsx)("input", {
					type: "range",
					"aria-label": o,
					min: e,
					max: t,
					step: i,
					value: m,
					className: f(_t, vt, d),
					onChange: (n) => {
						let i = bt(Number(n.target.value), e, t);
						r([p, Math.max(i, p)]);
					}
				})
			]
		}), s ? /* @__PURE__ */ (0, I.jsxs)("div", {
			className: "grid grid-cols-2 gap-2",
			children: [/* @__PURE__ */ (0, I.jsx)(wt, {
				label: "Min",
				ariaLabel: `Edit ${Et(a)}`,
				min: e,
				max: m,
				step: i,
				stepBase: e,
				value: p,
				onChange: (e) => r([e, m])
			}), /* @__PURE__ */ (0, I.jsx)(wt, {
				label: "Max",
				ariaLabel: `Edit ${Et(o)}`,
				min: p,
				max: t,
				step: i,
				stepBase: e,
				value: m,
				onChange: (e) => r([p, e])
			})]
		}) : null]
	});
}
function wt({ label: e, ariaLabel: t, min: n, max: r, step: i, stepBase: a, value: o, onChange: s }) {
	return /* @__PURE__ */ (0, I.jsxs)("label", {
		className: "grid grid-cols-[auto_minmax(0,1fr)] items-center gap-1.5 text-[11px] text-muted-foreground",
		children: [/* @__PURE__ */ (0, I.jsx)("span", { children: e }), /* @__PURE__ */ (0, I.jsx)("input", {
			"aria-label": t,
			className: yt,
			max: r,
			min: n,
			step: i,
			type: "number",
			value: o,
			onChange: (e) => {
				if (e.currentTarget.value === "") return;
				let o = Number(e.currentTarget.value);
				if (!Number.isFinite(o)) throw Error(`${t} must be a finite number`);
				s(xt(o, {
					base: a,
					step: i,
					min: n,
					max: r
				}));
			}
		})]
	});
}
function Tt(e, t, n) {
	return [bt(Math.min(e[0], e[1]), t, n), bt(Math.max(e[0], e[1]), t, n)];
}
function Et(e) {
	return e.charAt(0).toLowerCase() + e.slice(1);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/filter-bar-context.js
var V = (0, L.createContext)({
	autoSubmit: !0,
	compact: !1
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/filter-bar-field-utils.js
function Dt(e, t) {
	if (t.length === 0) return e;
	let n = new Set(e.map((e) => e.value)), r = [...e];
	for (let e of t) n.has(e.value) || (n.add(e.value), r.push(e));
	return r;
}
function Ot(e) {
	let t = typeof e.label == "string" ? e.label : "";
	return [
		e.value,
		t,
		e.title ?? ""
	].filter(Boolean).join(" ");
}
function kt(e, t) {
	let n = Object.values(t).filter((e) => e === "include").length, r = Object.values(t).filter((e) => e === "exclude").length;
	return n === 0 && r === 0 ? e : `${e} ${[n > 0 ? `+${n}` : null, r > 0 ? `-${r}` : null].filter(Boolean).join(" ")}`;
}
function At(e, t) {
	let { autoSubmit: n } = (0, L.useContext)(V), [r, i] = (0, L.useState)(e), a = (0, L.useRef)(t), o = (0, L.useRef)(e), s = jt(e);
	return (0, L.useEffect)(() => {
		a.current = t;
	}, [t]), (0, L.useEffect)(() => {
		let t = !Mt(o.current, e);
		if (o.current = e, t) {
			i(e);
			return;
		}
		if (Mt(r, e)) return;
		if (!n) {
			a.current(r);
			return;
		}
		let s = window.setTimeout(() => {
			a.current(r);
		}, 500);
		return () => window.clearTimeout(s);
	}, [
		n,
		r,
		s
	]), [r, i];
}
function jt(e) {
	return Object.keys(e).sort().map((t) => `${t}:${e[t]}`).join("\0");
}
function Mt(e, t) {
	let n = Object.keys(e), r = Object.keys(t);
	if (n.length !== r.length) return !1;
	for (let r of n) if (e[r] !== t[r]) return !1;
	return !0;
}
function Nt(e, t, n) {
	let r = { ...e };
	return n === "neutral" ? (delete r[t], r) : ((n === "include" || n === "exclude") && (r[t] = n), r);
}
function H(e) {
	return e === "include" ? "exclude" : e === "exclude" ? "neutral" : "include";
}
function Pt(e, t) {
	if (!(0, L.isValidElement)(e)) return e;
	if (e.type === l) {
		let n = e.props;
		return (0, L.cloneElement)(e, { width: n.width ?? n.height ?? t });
	}
	let n = e;
	return (0, L.cloneElement)(n, { style: {
		width: `${t}px`,
		height: `${t}px`,
		...n.props.style
	} });
}
function Ft(e) {
	let { hideLabels: t, inlineMenus: n } = (0, L.useContext)(V), r = n ? { menuPlacement: "inline" } : {};
	return t ? {
		ariaLabel: e.label,
		...r
	} : e.icon == null ? {
		label: e.label,
		...r
	} : {
		label: /* @__PURE__ */ (0, I.jsx)("span", {
			title: e.label,
			className: "inline-flex items-center text-[10px]",
			children: /* @__PURE__ */ (0, I.jsx)(s, {
				icon: Pt(e.icon, 10),
				className: "normal-case"
			})
		}),
		ariaLabel: e.label,
		...r
	};
}
function It(e) {
	return e ? "min-w-[12rem] max-w-[18rem] flex-1" : "min-w-[11rem] max-w-[15rem] shrink-0";
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiFilter.js
var U = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "M228.77 50.34A13.8 13.8 0 0 0 216 42H40a14 14 0 0 0-10.33 23.42l.06.07L98 138.38V216a14 14 0 0 0 21.77 11.64l32-21.33a14 14 0 0 0 6.23-11.65v-56.28l68.33-73a13.82 13.82 0 0 0 2.44-15.04m-11.26 6.94l-69.89 74.62A6 6 0 0 0 146 136v58.66a2 2 0 0 1-.89 1.67l-32 21.33A2 2 0 0 1 110 216v-80a6 6 0 0 0-1.62-4.1L38.53 57.32A2 2 0 0 1 40 54h176a1.9 1.9 0 0 1 1.83 1.19a1.86 1.86 0 0 1-.32 2.09"
	})
}), {
	__source: "ph:funnel-light",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "filter",
	displayName: "UiFilter"
}), Lt = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "m227.81 66.76l-.08.09L160 139.17v55.49a16 16 0 0 1-7.13 13.34l-32 21.34A16 16 0 0 1 96 216v-76.83L28.27 66.85l-.08-.09A16 16 0 0 1 40 40h176a16 16 0 0 1 11.84 26.76Z"
	})
}), {
	__source: "ph:funnel-fill",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "filter",
	displayName: "UiFilterFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/filter-bar-popup.js
function W(e, t, n = "bottom-start") {
	let r = Se(), { refs: i, floatingStyles: a, context: o } = b({
		open: e,
		onOpenChange: t,
		placement: n,
		whileElementsMounted: je,
		middleware: [
			Ae(6),
			Me({ padding: 8 }),
			Ne({ padding: 8 })
		]
	}), { getReferenceProps: s, getFloatingProps: c } = T([
		C(o),
		w(o, { escapeKey: !1 }),
		O(o, { role: "dialog" })
	]);
	return Oe(e, () => {
		t(!1), i.domReference.current instanceof HTMLElement && i.domReference.current.focus();
	}), {
		refs: i,
		floatingStyles: a,
		context: o,
		floatingZ: r,
		getReferenceProps: s,
		getFloatingProps: c
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/filter-bar-utils.js
function Rt(e, t) {
	return !t || t.length === 0 ? e : t.reduce((e, t) => t(e), e);
}
function zt(e) {
	let { key: t, kind: n, label: r, icon: i, description: a, ...o } = e;
	return o;
}
function G(e) {
	e.kind === "enum" && e.required || (e.kind === "text" || e.kind === "lookup" || e.kind === "workload" || e.kind === "enum" ? e.onChange("") : e.kind === "lookup-multi" || e.kind === "select-multi" ? e.onChange([]) : e.kind === "number" || e.kind === "duration" ? e.onChange({}) : e.kind === "boolean" ? e.onChange(!1) : e.kind === "tristate" ? e.onChange(void 0) : e.kind === "date-range" ? e.onApply("", "") : e.onChange({}));
}
function Bt(e) {
	return e.kind === "date-range" ? String(e.from ?? "").trim() !== "" || String(e.to ?? "").trim() !== "" : e.kind === "enum" && e.required ? !1 : e.kind === "text" || e.kind === "lookup" || e.kind === "workload" || e.kind === "enum" ? String(e.value ?? "").trim() !== "" : e.kind === "lookup-multi" || e.kind === "select-multi" ? e.value.length > 0 : e.kind === "number" || e.kind === "duration" ? String(e.value.min ?? "").trim() !== "" || String(e.value.max ?? "").trim() !== "" : e.kind === "boolean" ? e.value : e.kind === "tristate" ? e.value !== void 0 : Object.keys(e.value).length > 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/filter-bar-menu.js
function Vt({ filters: e, activeCount: t, renderPanel: n, onOpenChange: r, onApply: i, applyLabel: a, isPending: o }) {
	let [c, u] = (0, L.useState)(!1), [d, p] = (0, L.useState)(null), h = (0, L.useId)(), g = (0, L.useRef)(/* @__PURE__ */ new Map()), _ = (t) => {
		if (t) {
			let t = e.find(Bt) ?? e[0];
			p((e) => e ?? t?.key ?? null);
		}
		u(t), r(t);
	}, v = W(c, _), y = e.find((e) => e.key === d) ?? e.find(Bt) ?? e[0], b = (t, n) => {
		let r = e.length - 1, i = t.key === "ArrowDown" ? Math.min(n + 1, r) : t.key === "ArrowUp" ? Math.max(n - 1, 0) : t.key === "Home" ? 0 : t.key === "End" ? r : null, a = i === null ? void 0 : e[i];
		a && (t.preventDefault(), p(a.key), g.current.get(a.key)?.focus());
	};
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		className: "inline-flex shrink-0",
		children: [/* @__PURE__ */ (0, I.jsxs)(m, {
			ref: v.refs.setReference,
			type: "button",
			variant: "outline",
			size: "sm",
			"aria-label": "Filter",
			"aria-expanded": c,
			className: f("h-8 gap-1.5 px-2.5 text-xs font-normal", t > 0 && "border-primary/40 text-primary"),
			...v.getReferenceProps(),
			children: [
				/* @__PURE__ */ (0, I.jsx)(l, {
					icon: U,
					className: "text-[14px]"
				}),
				/* @__PURE__ */ (0, I.jsx)("span", { children: "Filter" }),
				t > 0 && /* @__PURE__ */ (0, I.jsx)("span", {
					"data-filter-menu-count": !0,
					className: "rounded-full bg-muted px-1.5 text-[10px] font-medium text-muted-foreground",
					children: t
				}),
				/* @__PURE__ */ (0, I.jsx)(l, {
					icon: c ? ge : A,
					className: "text-muted-foreground"
				})
			]
		}), c && y && /* @__PURE__ */ (0, I.jsx)(P, { children: /* @__PURE__ */ (0, I.jsx)(ee, {
			context: v.context,
			modal: !1,
			children: /* @__PURE__ */ (0, I.jsxs)("div", {
				ref: v.refs.setFloating,
				role: "dialog",
				"aria-label": "Filter menu",
				style: {
					...v.floatingStyles,
					zIndex: v.floatingZ
				},
				className: "flex max-h-[min(30rem,calc(100vh-2rem))] w-[min(40rem,calc(100vw-2rem))] flex-col overflow-hidden rounded-md border border-border bg-popover text-popover-foreground shadow-lg shadow-black/10",
				...v.getFloatingProps(),
				children: [/* @__PURE__ */ (0, I.jsxs)("div", {
					className: "flex min-h-0 flex-1",
					children: [/* @__PURE__ */ (0, I.jsx)("div", {
						role: "tablist",
						"aria-orientation": "vertical",
						"aria-label": "Filters",
						className: "flex w-44 shrink-0 flex-col gap-0.5 overflow-y-auto border-r border-border p-1.5",
						children: e.map((e, t) => {
							let n = e.key === y.key;
							return /* @__PURE__ */ (0, I.jsxs)("button", {
								ref: (t) => {
									t ? g.current.set(e.key, t) : g.current.delete(e.key);
								},
								type: "button",
								role: "tab",
								id: `${h}-tab-${e.key}`,
								"aria-selected": n,
								"aria-controls": `${h}-panel`,
								tabIndex: n ? 0 : -1,
								title: e.description ?? e.label,
								"data-filter-menu-tab": e.key,
								className: f("flex h-8 w-full items-center gap-2 rounded px-2 text-left text-sm transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-ring", n ? "bg-accent text-accent-foreground" : "hover:bg-accent/60"),
								onClick: () => p(e.key),
								onKeyDown: (e) => b(e, t),
								children: [
									/* @__PURE__ */ (0, I.jsx)(s, {
										icon: Pt(e.icon, 14),
										className: "text-[14px] text-muted-foreground"
									}),
									/* @__PURE__ */ (0, I.jsx)("span", {
										className: "min-w-0 flex-1 truncate",
										children: e.label
									}),
									Bt(e) && /* @__PURE__ */ (0, I.jsx)("span", {
										"aria-label": "Active",
										className: "h-1.5 w-1.5 shrink-0 rounded-full bg-primary"
									}),
									n && /* @__PURE__ */ (0, I.jsx)(l, {
										icon: Ee,
										className: "shrink-0 text-muted-foreground"
									})
								]
							}, e.key);
						})
					}), /* @__PURE__ */ (0, I.jsxs)("div", {
						role: "tabpanel",
						id: `${h}-panel`,
						"aria-labelledby": `${h}-tab-${y.key}`,
						className: "flex min-w-0 flex-1 flex-col overflow-y-auto p-3",
						children: [
							/* @__PURE__ */ (0, I.jsxs)("div", {
								className: "mb-2 flex items-center justify-between gap-2",
								children: [/* @__PURE__ */ (0, I.jsx)("div", {
									className: "text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
									children: y.label
								}), /* @__PURE__ */ (0, I.jsx)("button", {
									type: "button",
									"aria-label": `Clear ${y.label}`,
									className: "text-[10px] text-primary disabled:text-muted-foreground",
									disabled: !Bt(y),
									onClick: () => G(y),
									children: "Clear"
								})]
							}),
							y.description && /* @__PURE__ */ (0, I.jsx)("p", {
								className: "mb-2 text-xs text-muted-foreground",
								children: y.description
							}),
							/* @__PURE__ */ (0, I.jsx)("div", {
								className: "min-w-0",
								children: n(y)
							}, y.key)
						]
					})]
				}), /* @__PURE__ */ (0, I.jsxs)("div", {
					className: "flex shrink-0 justify-end gap-2 border-t border-border p-2",
					children: [/* @__PURE__ */ (0, I.jsx)(m, {
						type: "button",
						variant: "ghost",
						size: "sm",
						className: "h-8 px-3 text-xs",
						onClick: () => _(!1),
						children: "Close"
					}), /* @__PURE__ */ (0, I.jsx)(m, {
						type: "button",
						variant: "default",
						size: "sm",
						className: "h-8 px-3 text-xs",
						disabled: o,
						onClick: () => {
							i(), _(!1);
						},
						children: o ? "Loading…" : a
					})]
				})]
			})
		}) })]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/filter-bar-multi.js
function K({ filter: e, grow: t }) {
	let [n, r] = At(e.value, e.onChange), [i, a] = (0, L.useState)([]), [o, s] = (0, L.useState)(!1), [c, l] = (0, L.useState)(""), u = (0, L.useRef)(""), d = e.onSearch, p = (0, L.useCallback)((e) => {
		u.current = e, l(e), e ? (s(!0), Promise.resolve(d?.(e)).then((t) => {
			u.current === e && (s(!1), a(Array.isArray(t) ? t : []));
		}).catch(() => {
			u.current === e && (s(!1), a([]));
		})) : (a([]), s(!1));
	}, [d]), m = !!e.allowCustomValue, h = (0, L.useMemo)(() => {
		if (!m) return e.options;
		let t = new Set(e.options.map((e) => e.value));
		return Dt(Object.keys(n).filter((e) => !t.has(e)).map((e) => ({
			value: e,
			label: e
		})), e.options);
	}, [
		m,
		e.options,
		n
	]), g = (0, L.useMemo)(() => !d || !c ? h : Dt(h.filter((e) => n[e.value] !== void 0), i), [
		d,
		c,
		h,
		i,
		n
	]), _ = e.truncated && e.total ? Math.max(e.total - e.options.length, 0) : 0, v = _ > 0 && !c ? /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [
		"… and ",
		_.toLocaleString(),
		" more",
		d ? " — type to search all" : ""
	] }) : void 0;
	return /* @__PURE__ */ (0, I.jsx)(pe, {
		multiple: !0,
		tristate: !0,
		...Ft(e),
		options: Ht(g),
		value: n,
		onChange: r,
		allowCustomValue: m,
		size: "sm",
		className: f(It(t), e.className),
		...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
		...d === void 0 ? {} : {
			onSearch: p,
			loading: o
		},
		...e.disabled === void 0 ? {} : { disabled: e.disabled },
		...v === void 0 ? {} : { footer: v }
	});
}
function Ht(e) {
	return e.map((e) => {
		let t = e.title ?? Ot(e);
		return {
			value: e.value,
			label: typeof e.label == "string" ? e.label : t,
			title: t,
			...e.description === void 0 ? {} : { description: e.description },
			...e.selectedLabel === void 0 ? {} : { selectedLabel: e.selectedLabel },
			...e.icon === void 0 ? {} : { icon: e.icon },
			...e.disabled === void 0 ? {} : { disabled: e.disabled },
			...e.count === void 0 ? {} : { count: e.count }
		};
	});
}
function Ut({ filter: e, chrome: t = "full" }) {
	let [n, r] = (0, L.useState)(""), [i, a] = At(e.value, e.onChange), o = e.options.length > 7, c = t === "embedded", u = (0, L.useMemo)(() => {
		let t = n.trim().toLowerCase();
		return t ? e.options.filter((e) => Ot(e).toLowerCase().includes(t)) : e.options;
	}, [e.options, n]);
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		"data-filter-panel-chrome": t,
		className: f("min-w-[18rem] max-w-[22rem] text-popover-foreground", c ? "p-0" : "rounded-md border border-border bg-popover p-2 shadow-sm shadow-black/5"),
		children: [
			!c && /* @__PURE__ */ (0, I.jsxs)("div", {
				className: "mb-2 flex items-center justify-between gap-2",
				children: [/* @__PURE__ */ (0, I.jsx)("div", {
					className: "text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
					children: e.label
				}), /* @__PURE__ */ (0, I.jsx)("button", {
					type: "button",
					className: "text-[10px] text-primary disabled:text-muted-foreground",
					onClick: () => a({}),
					disabled: Object.keys(i).length === 0,
					children: "Clear all"
				})]
			}),
			o && /* @__PURE__ */ (0, I.jsxs)("div", {
				className: "mb-2 flex items-center gap-2 rounded-md border border-input bg-background px-2",
				children: [/* @__PURE__ */ (0, I.jsx)(l, {
					icon: _e,
					className: "shrink-0 text-muted-foreground"
				}), /* @__PURE__ */ (0, I.jsx)("input", {
					type: "search",
					"aria-label": `Filter ${e.label} options`,
					className: "h-8 min-w-0 flex-1 bg-transparent text-sm outline-none placeholder:text-placeholder",
					placeholder: `Filter ${e.label.toLowerCase()}`,
					value: n,
					onChange: (e) => r(e.target.value)
				})]
			}),
			/* @__PURE__ */ (0, I.jsxs)("div", {
				className: "max-h-72 space-y-0.5 overflow-auto",
				children: [u.map((e) => {
					let t = i[e.value] ?? "neutral", n = e.title ?? Ot(e);
					return /* @__PURE__ */ (0, I.jsx)("div", {
						role: "button",
						tabIndex: 0,
						"data-filter-option": e.value,
						className: "rounded-md px-1.5 py-0.5 hover:bg-accent/50 focus-visible:bg-accent/50 focus-visible:outline-none",
						onClick: () => a(Nt(i, e.value, H(t))),
						onKeyDown: (n) => {
							(n.key === "Enter" || n.key === " ") && (n.preventDefault(), a(Nt(i, e.value, H(t))));
						},
						children: /* @__PURE__ */ (0, I.jsx)(ue, {
							className: "w-full justify-between",
							label: /* @__PURE__ */ (0, I.jsxs)("span", {
								className: "inline-flex min-w-0 items-start gap-1.5",
								children: [/* @__PURE__ */ (0, I.jsx)(s, {
									icon: e.icon,
									className: "mt-0.5 shrink-0 text-sm text-muted-foreground"
								}), /* @__PURE__ */ (0, I.jsxs)("span", {
									className: "min-w-0 text-left",
									children: [/* @__PURE__ */ (0, I.jsx)("span", {
										className: "block truncate",
										children: e.label
									}), e.description && /* @__PURE__ */ (0, I.jsx)("span", {
										className: "mt-0.5 block truncate text-xs font-normal text-muted-foreground",
										children: e.description
									})]
								})]
							}),
							mode: t,
							title: n,
							togglePosition: "right",
							...e.count === void 0 ? {} : { count: e.count },
							onModeChange: (t) => a(Nt(i, e.value, t))
						})
					}, e.value);
				}), u.length === 0 && /* @__PURE__ */ (0, I.jsx)("div", {
					className: "px-2 py-3 text-sm text-muted-foreground",
					children: "No options found"
				})]
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/filter-bar-tree-model.js
function Wt(e) {
	let t = /* @__PURE__ */ new Map(), n = (e) => {
		t.set(e.key, e.label), e.children?.forEach(n);
	};
	return e.forEach(n), t;
}
function Gt(e, t) {
	let n = Wt(e), r = (e) => Object.keys(t).filter((n) => t[n] === e).map((e) => n.get(e) ?? e);
	return [...r("include"), ...r("exclude").map((e) => `−${e}`)].join(", ");
}
function Kt(e, t) {
	return (e.children ?? []).some((e) => t[e.key] !== void 0 || Kt(e, t));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/filter-bar-tree.js
var qt = (e) => (e.children?.length ?? 0) > 0;
function Jt({ filter: e, grow: t }) {
	let [n, r] = At(e.value, e.onChange), i = (0, L.useMemo)(() => Gt(e.nodes, n), [e.nodes, n]), { label: a, ariaLabel: o } = Ft(e), s = (e, t) => r(Nt(n, e, t));
	return /* @__PURE__ */ (0, I.jsx)(M, {
		roots: e.nodes,
		getKey: (e) => e.key,
		getChildren: (e) => e.children,
		getSearchText: (e) => [
			e.label,
			e.key,
			e.description
		].filter(Boolean).join(" "),
		defaultOpen: (e) => Kt(e, n),
		isSelectable: (e) => !qt(e),
		onSelect: (e) => s(e.key, H(n[e.key] ?? "neutral")),
		closeOnSelect: !1,
		ariaLabel: e.label,
		size: "sm",
		...e.disabled === void 0 ? {} : { disabled: e.disabled },
		className: f(It(t), e.className),
		renderTrigger: ({ open: t, disabled: n, triggerRef: r, toggle: s }) => /* @__PURE__ */ (0, I.jsxs)("button", {
			ref: r,
			type: "button",
			disabled: n,
			"aria-label": o ?? e.label,
			"aria-haspopup": "tree",
			"aria-expanded": t,
			title: i || e.description,
			onClick: s,
			className: f("relative flex w-full items-center gap-1.5 rounded-md border border-input bg-background pr-8 text-left text-foreground", d.sm, "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-1", "disabled:cursor-not-allowed disabled:opacity-50"),
			children: [
				/* @__PURE__ */ (0, I.jsx)("span", {
					className: "shrink-0 whitespace-nowrap text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
					children: a
				}),
				/* @__PURE__ */ (0, I.jsx)("span", {
					className: f("min-w-0 flex-1 truncate", !i && "text-placeholder"),
					children: i || e.placeholder
				}),
				/* @__PURE__ */ (0, I.jsx)("span", {
					className: "pointer-events-none absolute right-0 flex h-full items-center px-2 text-muted-foreground",
					children: /* @__PURE__ */ (0, I.jsx)(l, {
						icon: A,
						className: "text-xs"
					})
				})
			]
		}),
		renderRow: ({ node: e }) => /* @__PURE__ */ (0, I.jsx)(ue, {
			className: "min-w-0 flex-1 justify-between",
			togglePosition: "right",
			mode: n[e.key] ?? "neutral",
			title: e.label,
			label: /* @__PURE__ */ (0, I.jsxs)("span", {
				className: "block min-w-0 text-left",
				children: [/* @__PURE__ */ (0, I.jsx)("span", {
					className: "block truncate",
					children: e.label
				}), e.description && /* @__PURE__ */ (0, I.jsx)("span", {
					className: "mt-0.5 block truncate text-xs font-normal text-muted-foreground",
					children: e.description
				})]
			}),
			onModeChange: (t) => s(e.key, t)
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/MultiSelect.js
function Yt({ options: e, value: t, onChange: n, placeholder: r = "Select options", ariaLabel: i, disabled: a, className: o, triggerClassName: s, menuClassName: c, facets: u = [] }) {
	let [d, p] = (0, L.useState)(!1), [h, _] = (0, L.useState)({}), v = e.filter((e) => u.every((t) => !h[t.key] || e.facets?.[t.key] === h[t.key])), y = Se(), { refs: x, floatingStyles: S, context: E } = b({
		open: d,
		onOpenChange: p,
		placement: "bottom-start",
		whileElementsMounted: je,
		middleware: [
			Ae(6),
			Me({ padding: 8 }),
			Ne({ padding: 8 })
		]
	}), { getReferenceProps: D, getFloatingProps: te } = T([
		C(E),
		w(E, { escapeKey: !1 }),
		O(E, { role: "menu" })
	]);
	Oe(d, () => {
		p(!1), x.domReference.current instanceof HTMLElement && x.domReference.current.focus();
	});
	let ne = (0, L.useMemo)(() => {
		let n = e.filter((e) => t.includes(e.value)), i = n.map((e) => e.label).filter((e) => typeof e == "string");
		return n.length === 0 ? r : i.length === 0 ? `${n.length} selected` : i.length <= 2 ? i.join(", ") : `${i.length} selected`;
	}, [
		e,
		r,
		t
	]);
	function k(e) {
		t.includes(e) ? n(t.filter((t) => t !== e)) : n([...t, e]);
	}
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		className: f("inline-flex min-w-0", o),
		children: [/* @__PURE__ */ (0, I.jsxs)(m, {
			ref: x.setReference,
			type: "button",
			variant: "outline",
			disabled: a,
			"aria-label": i ?? `${r} filter`,
			className: f("w-fit max-w-[15rem] min-w-0 justify-between gap-3 text-left font-normal", s, t.length === 0 && "text-placeholder"),
			...D(),
			children: [/* @__PURE__ */ (0, I.jsx)("span", {
				className: "truncate",
				children: ne
			}), /* @__PURE__ */ (0, I.jsx)(l, {
				icon: d ? ge : A,
				className: "shrink-0 text-muted-foreground"
			})]
		}), d && /* @__PURE__ */ (0, I.jsx)(P, { children: /* @__PURE__ */ (0, I.jsx)(ee, {
			context: E,
			modal: !1,
			children: /* @__PURE__ */ (0, I.jsxs)("div", {
				ref: x.setFloating,
				role: "menu",
				"aria-label": r,
				style: {
					...S,
					zIndex: y
				},
				className: f("min-w-[14rem] max-w-[20rem] rounded-md border border-border bg-popover p-1 text-popover-foreground shadow-lg shadow-black/5", c),
				...te(),
				children: [
					/* @__PURE__ */ (0, I.jsxs)("div", {
						className: "mb-1 flex items-center justify-between gap-2 px-2 py-1 text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
						children: [/* @__PURE__ */ (0, I.jsx)("span", { children: r }), /* @__PURE__ */ (0, I.jsx)("button", {
							type: "button",
							className: "text-[10px] text-primary disabled:text-muted-foreground",
							onClick: () => n([]),
							disabled: t.length === 0,
							children: "Clear all"
						})]
					}),
					u.length > 0 && /* @__PURE__ */ (0, I.jsxs)("div", {
						className: "space-y-2 border-b border-border px-2 pb-2",
						children: [u.map((t) => {
							let n = /* @__PURE__ */ new Map();
							for (let r of e) {
								let e = r.facets?.[t.key];
								e !== void 0 && n.set(e, (n.get(e) ?? 0) + 1);
							}
							return /* @__PURE__ */ (0, I.jsxs)("div", {
								className: "space-y-1",
								children: [/* @__PURE__ */ (0, I.jsx)("span", {
									className: "text-xs font-medium",
									children: t.label
								}), /* @__PURE__ */ (0, I.jsx)(g, {
									"aria-label": t.label,
									value: h[t.key] ?? "",
									onChange: (e) => _((n) => ({
										...n,
										[t.key]: e.target.value
									})),
									options: [{
										value: "",
										label: `All (${e.length})`
									}, ...[...n].map(([e, n]) => ({
										value: e,
										label: `${t.labels?.[e] ?? e} (${n})`
									}))]
								})]
							}, t.key);
						}), /* @__PURE__ */ (0, I.jsx)(m, {
							type: "button",
							variant: "ghost",
							size: "sm",
							onClick: () => n([.../* @__PURE__ */ new Set([...t, ...v.filter((e) => !e.disabled).map((e) => e.value)])]),
							children: "Select all shown"
						})]
					}),
					/* @__PURE__ */ (0, I.jsxs)("div", {
						className: "max-h-64 overflow-auto",
						children: [v.length === 0 && /* @__PURE__ */ (0, I.jsx)("p", {
							role: "status",
							className: "px-2 py-3 text-sm text-muted-foreground",
							children: "No matching options"
						}), v.map((e) => {
							let n = t.includes(e.value);
							return /* @__PURE__ */ (0, I.jsxs)("label", {
								className: f("flex cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm hover:bg-accent", e.disabled && "cursor-not-allowed opacity-50"),
								children: [/* @__PURE__ */ (0, I.jsx)("input", {
									type: "checkbox",
									role: "menuitemcheckbox",
									className: "size-4 rounded border border-input",
									checked: n,
									disabled: e.disabled,
									onChange: () => k(e.value)
								}), /* @__PURE__ */ (0, I.jsx)("span", {
									className: "min-w-0 truncate",
									children: e.label
								})]
							}, e.value);
						})]
					})
				]
			})
		}) })]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/FilterBar.js
var Xt = 8, q = 44, Zt = "flex items-center gap-2 overflow-visible bg-background py-1.5";
function Qt({ search: e, filters: t, timeRange: n, dateRange: r, children: a, leading: o, trailing: s, className: c, autoSubmit: l = !0, onApply: u, applyLabel: d = "Apply", isPending: p = !1, overflowMode: h = "responsive", variant: g = "inline", overlay: _ }) {
	let v = g === "menu", y = !!(n || r), b = !l && !!u, x = (0, L.useMemo)(() => {
		let e = t ?? [];
		return [...e.filter((e) => e.placement !== "overflow"), ...e.filter((e) => e.placement === "overflow")];
	}, [t]), S = x.findIndex((e) => e.placement === "overflow"), C = S === -1 ? x.length : S, ee = C < x.length, w = i(Te("md")), T = i(Te("sm")), { ref: E, wider: D } = Ie(xe.sm), te = w || !D, ne = (0, L.useMemo)(() => ({
		autoSubmit: l,
		compact: te
	}), [l, te]), O = h === "responsive" ? w : T, k = !v && x.length > 0 && (h === "responsive" || O || ee), re = (0, L.useRef)(null), ie = (0, L.useRef)(null), A = (0, L.useRef)(/* @__PURE__ */ new Map()), ae = (0, L.useRef)(/* @__PURE__ */ new Map()), j = (0, L.useMemo)(() => x.map((e) => `${e.key}:${e.placement ?? "auto"}`).join("\0"), [x]), [oe, M] = (0, L.useState)(C), se = (0, L.useRef)(x), ce = (0, L.useRef)(k), le = (0, L.useRef)(O), ue = (0, L.useRef)(C);
	(0, L.useLayoutEffect)(() => {
		se.current = x, ce.current = k, le.current = O, ue.current = C;
	}, [
		x,
		k,
		O,
		C
	]), (0, L.useLayoutEffect)(() => {
		M(ce.current && le.current ? 0 : ue.current);
	}, [j, O]);
	let N = (0, L.useCallback)(() => {
		let e = se.current, t = ue.current;
		if (!ce.current) {
			M(e.length);
			return;
		}
		if (le.current) {
			M(0);
			return;
		}
		let n = re.current;
		if (!n || (n.parentElement?.getBoundingClientRect().width ?? 0) <= 0) return;
		let r = Math.floor(n.getBoundingClientRect().width), i = e.slice(0, t).map((e) => {
			let t = A.current.get(e.key)?.getBoundingClientRect().width ?? 0;
			if (t > 0) {
				let n = Math.ceil(t);
				return ae.current.set(e.key, n), n;
			}
			return ae.current.get(e.key) ?? lr(e);
		}), a = Math.ceil(ie.current?.getBoundingClientRect().width ?? q), o = a > 0 ? Xt : 0, s = cr(i), c = !(t < e.length) && s <= r ? t : sr(i, Math.max(0, r - a - o));
		M((e) => e === c ? e : c);
	}, []);
	(0, L.useLayoutEffect)(() => {
		N();
	}, [N]), (0, L.useEffect)(() => {
		if (!k) return;
		let e = re.current, t = ie.current, n = typeof ResizeObserver > "u" ? null : ResizeObserver;
		if (!n) return window.addEventListener("resize", N), N(), () => window.removeEventListener("resize", N);
		let r = new n(() => N());
		return e && r.observe(e), t && r.observe(t), window.addEventListener("resize", N), N(), () => {
			r.disconnect(), window.removeEventListener("resize", N);
		};
	}, [
		N,
		k,
		O
	]);
	let P = Math.min(oe, C), de = k ? x.slice(0, P) : x, fe = k ? x.slice(P) : [], pe = fe.filter(Bt).length, me = (0, L.useCallback)((e, t) => {
		t ? A.current.set(e, t) : A.current.delete(e);
	}, []), he = /* @__PURE__ */ (0, I.jsx)(V.Provider, {
		value: ne,
		children: /* @__PURE__ */ (0, I.jsxs)("div", {
			ref: E,
			"data-slot": "filter-bar",
			className: f(Zt, h === "wrap" ? "flex-wrap max-sm:flex-nowrap" : "flex-wrap max-sm:flex-nowrap md:flex-nowrap", c, _ && "invisible pointer-events-none"),
			..._ ? { "aria-hidden": !0 } : {},
			children: [
				o && /* @__PURE__ */ (0, I.jsx)("div", {
					className: "flex shrink-0 items-center gap-2",
					children: o
				}),
				e && /* @__PURE__ */ (0, I.jsx)(Cn, { search: e }),
				a,
				v && x.length > 0 && /* @__PURE__ */ (0, I.jsx)($t, {
					filters: x,
					applyLabel: d,
					isPending: p,
					...u ? { onApply: u } : {}
				}),
				!v && x.length > 0 && /* @__PURE__ */ (0, I.jsx)("div", {
					ref: re,
					"data-filter-bar-list": !0,
					className: f("flex min-w-0 items-center gap-2", h === "wrap" ? "flex-wrap" : de.length > 0 && "flex-1"),
					children: de.map((t, n) => /* @__PURE__ */ (0, I.jsx)("div", {
						ref: (e) => me(t.key, e),
						"data-filter-bar-item": t.key,
						className: "min-w-0 shrink-0",
						children: nn(t, !e && n === 0)
					}, t.key))
				}),
				k && fe.length > 0 && /* @__PURE__ */ (0, I.jsx)(rn, {
					triggerRef: ie,
					filters: fe,
					activeHidden: pe,
					allHidden: de.length === 0,
					mobilePage: T,
					...u ? { onApply: u } : {}
				}),
				(y || s || b) && /* @__PURE__ */ (0, I.jsxs)("div", {
					className: "ml-auto flex min-w-0 items-center justify-end gap-2 max-md:flex-nowrap md:shrink-0 md:flex-wrap",
					children: [
						r && /* @__PURE__ */ (0, I.jsx)(Rn, {
							kind: "date",
							label: "Date range",
							...r
						}),
						n && /* @__PURE__ */ (0, I.jsx)(Rn, {
							kind: n.timeEnabled === !1 ? "date" : "time",
							label: n.timeEnabled === !1 ? "Date range" : "Time range",
							...n
						}),
						s,
						b && /* @__PURE__ */ (0, I.jsx)(m, {
							type: "button",
							variant: "default",
							size: "sm",
							disabled: p,
							onClick: u,
							children: p ? "Loading…" : d
						})
					]
				})
			]
		})
	});
	return _ ? /* @__PURE__ */ (0, I.jsxs)("div", {
		className: "grid",
		children: [/* @__PURE__ */ (0, I.jsx)("div", {
			className: "col-start-1 row-start-1 min-w-0",
			children: he
		}), /* @__PURE__ */ (0, I.jsx)("div", {
			"data-slot": "filter-bar-overlay",
			className: f(Zt, "col-start-1 row-start-1 min-w-0 flex-wrap"),
			children: _
		})]
	}) : he;
}
function $t({ filters: e, applyLabel: t, isPending: n, onApply: r }) {
	let [i, a] = (0, L.useState)({}), o = e.map((e) => tr(e, Object.hasOwn(i, e.key) ? i[e.key] : er(e), (t) => a((n) => ({
		...n,
		[e.key]: t
	}))));
	return /* @__PURE__ */ (0, I.jsx)(Vt, {
		filters: o,
		activeCount: e.filter(Bt).length,
		applyLabel: t,
		isPending: n,
		onOpenChange: () => a({}),
		onApply: () => {
			nr(e, i), r?.();
		},
		renderPanel: (e) => /* @__PURE__ */ (0, I.jsx)(en, {
			filter: e,
			chrome: "embedded",
			autoSubmit: !1,
			hideLabel: !0,
			inlineMenus: !0
		})
	});
}
function en({ filter: e, chrome: t = "full", autoSubmit: n = !0, hideLabel: r = !1, inlineMenus: i = !1 }) {
	let a = (0, L.useMemo)(() => ({
		autoSubmit: n,
		compact: !1,
		hideLabels: r,
		inlineMenus: i
	}), [
		n,
		r,
		i
	]);
	return /* @__PURE__ */ (0, I.jsx)(V.Provider, {
		value: a,
		children: /* @__PURE__ */ (0, I.jsx)(tn, {
			filter: e,
			chrome: t
		})
	});
}
function tn({ filter: e, chrome: t = "full" }) {
	return /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [
		e.kind === "lookup" && /* @__PURE__ */ (0, I.jsx)(Dn, {
			filter: e,
			grow: !0
		}),
		e.kind === "lookup-multi" && /* @__PURE__ */ (0, I.jsx)(On, {
			filter: e,
			grow: !0
		}),
		e.kind === "multi" && /* @__PURE__ */ (0, I.jsx)(Ut, {
			filter: e,
			chrome: t
		}),
		e.kind === "tree" && /* @__PURE__ */ (0, I.jsx)(Jt, {
			filter: e,
			grow: !0
		}),
		e.kind === "nested-multi" && /* @__PURE__ */ (0, I.jsx)(Pn, {
			filter: e,
			chrome: t
		}),
		e.kind === "workload" && /* @__PURE__ */ (0, I.jsx)(un, {
			filter: e,
			grow: !0
		}),
		e.kind === "select-multi" && /* @__PURE__ */ (0, I.jsx)(Ln, {
			filter: e,
			grow: !0
		}),
		(e.kind === "number" || e.kind === "duration") && /* @__PURE__ */ (0, I.jsx)(An, {
			filter: e,
			chrome: t
		}),
		e.kind === "enum" && /* @__PURE__ */ (0, I.jsx)(Y, {
			filter: e,
			grow: !0
		}),
		e.kind === "boolean" && /* @__PURE__ */ (0, I.jsx)(Sn, { filter: e }),
		e.kind === "tristate" && /* @__PURE__ */ (0, I.jsx)(xn, { filter: e }),
		e.kind === "date-range" && /* @__PURE__ */ (0, I.jsx)(bn, {
			kind: e.timeEnabled === !1 ? "date" : "time",
			label: e.label,
			...zt(e)
		}),
		e.kind === "text" && /* @__PURE__ */ (0, I.jsx)(wn, {
			filter: e,
			grow: !0
		})
	] });
}
function nn(e, t) {
	return e.kind === "lookup" ? /* @__PURE__ */ (0, I.jsx)(Dn, {
		filter: e,
		grow: t
	}) : e.kind === "lookup-multi" ? /* @__PURE__ */ (0, I.jsx)(On, {
		filter: e,
		grow: t
	}) : e.kind === "multi" ? /* @__PURE__ */ (0, I.jsx)(K, {
		filter: e,
		grow: t
	}) : e.kind === "tree" ? /* @__PURE__ */ (0, I.jsx)(Jt, {
		filter: e,
		grow: t
	}) : e.kind === "nested-multi" ? /* @__PURE__ */ (0, I.jsx)(Fn, {
		filter: e,
		grow: t
	}) : e.kind === "workload" ? /* @__PURE__ */ (0, I.jsx)(un, {
		filter: e,
		grow: t
	}) : e.kind === "select-multi" ? /* @__PURE__ */ (0, I.jsx)(Ln, {
		filter: e,
		grow: t
	}) : e.kind === "number" || e.kind === "duration" ? /* @__PURE__ */ (0, I.jsx)(kn, {
		filter: e,
		grow: t
	}) : e.kind === "enum" ? /* @__PURE__ */ (0, I.jsx)(Y, {
		filter: e,
		grow: t
	}) : e.kind === "boolean" ? /* @__PURE__ */ (0, I.jsx)(Sn, { filter: e }) : e.kind === "tristate" ? /* @__PURE__ */ (0, I.jsx)(xn, { filter: e }) : e.kind === "date-range" ? /* @__PURE__ */ (0, I.jsx)(Rn, {
		kind: e.timeEnabled === !1 ? "date" : "time",
		label: e.label,
		...zt(e)
	}) : /* @__PURE__ */ (0, I.jsx)(wn, {
		filter: e,
		grow: t
	});
}
function rn({ triggerRef: e, filters: t, activeHidden: n, allHidden: r, mobilePage: i, onApply: a }) {
	let [o, s] = (0, L.useState)(!1), [c, d] = (0, L.useState)({}), p = t.length > 0, h = (0, L.useMemo)(() => t.map((e) => e.key).join("\0"), [t]), { refs: g, floatingStyles: v, context: y, floatingZ: b, getReferenceProps: x, getFloatingProps: S } = W(o && !i, (e) => {
		d(Qn(t)), s(e);
	}, "bottom-end"), C = (0, L.useCallback)(() => {
		d(Qn(t)), s(!1);
	}, [t]), w = _([g.setReference, e]);
	(0, L.useEffect)(() => {
		p || C();
	}, [C, p]), (0, L.useEffect)(() => {
		o && d(Qn(t));
	}, [h, o]);
	let T = t.map((e) => tr(e, Object.hasOwn(c, e.key) ? c[e.key] : er(e), (t) => d((n) => ({
		...n,
		[e.key]: t
	})))), E = () => {
		nr(t, c), a?.(), s(!1);
	}, D = /* @__PURE__ */ (0, I.jsx)("button", {
		type: "button",
		className: f("rounded text-primary transition-colors hover:bg-accent focus:bg-accent focus:outline-none disabled:text-muted-foreground", i ? "h-10 px-3 text-sm" : "px-1.5 py-0.5 text-xs"),
		onClick: () => T.forEach(G),
		disabled: T.every((e) => !Bt(e)),
		children: "Clear all"
	}), te = /* @__PURE__ */ (0, I.jsx)(on, {
		onClose: C,
		onApply: E,
		mobilePage: i
	}), ne = r ? "Filters" : "More filters";
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		className: f("inline-flex shrink-0", !p && "invisible pointer-events-none"),
		"aria-hidden": !p || void 0,
		children: [
			/* @__PURE__ */ (0, I.jsxs)(m, {
				ref: w,
				type: "button",
				variant: "outline",
				size: "sm",
				"aria-label": ne,
				tabIndex: p ? 0 : -1,
				title: p ? ne : void 0,
				className: f("h-8 min-w-0 gap-1.5 px-2 text-xs font-normal max-md:h-9", n > 0 && "border-primary/40 text-primary"),
				...x(),
				"aria-expanded": o,
				children: [
					/* @__PURE__ */ (0, I.jsx)(l, {
						icon: U,
						className: "text-[14px]"
					}),
					r && /* @__PURE__ */ (0, I.jsx)("span", { children: "Filters" }),
					n > 0 && /* @__PURE__ */ (0, I.jsx)("span", {
						className: "rounded-full bg-muted px-1.5 text-[10px] font-medium text-muted-foreground",
						children: n
					})
				]
			}),
			i && /* @__PURE__ */ (0, I.jsx)(we, {
				open: p && o,
				onClose: C,
				title: "Filters",
				headerSlot: D,
				footer: te,
				scrollBody: !1,
				children: /* @__PURE__ */ (0, I.jsx)(an, {
					filters: T,
					mobilePage: !0
				})
			}),
			!i && p && o && /* @__PURE__ */ (0, I.jsx)(P, { children: /* @__PURE__ */ (0, I.jsx)(ee, {
				context: y,
				modal: !1,
				children: /* @__PURE__ */ (0, I.jsxs)("div", {
					ref: g.setFloating,
					role: "dialog",
					"aria-label": "Overflow filters",
					style: {
						...v,
						zIndex: b
					},
					className: "flex max-h-[min(34rem,calc(100vh-2rem))] w-[min(34rem,calc(100vw-2rem))] flex-col overflow-hidden rounded-md border border-border bg-popover p-2 text-popover-foreground shadow-lg shadow-black/10",
					...S(),
					children: [
						/* @__PURE__ */ (0, I.jsxs)("div", {
							className: "mb-2 flex items-center justify-between gap-2 px-1",
							children: [/* @__PURE__ */ (0, I.jsx)("div", {
								className: "text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
								children: "Filters"
							}), /* @__PURE__ */ (0, I.jsxs)("div", {
								className: "flex items-center gap-1",
								children: [D, /* @__PURE__ */ (0, I.jsx)("button", {
									type: "button",
									"aria-label": "Close overflow filters",
									title: "Close",
									className: "inline-flex h-6 w-6 items-center justify-center rounded text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:outline-none",
									onClick: C,
									children: /* @__PURE__ */ (0, I.jsx)(l, {
										icon: u,
										className: "text-sm"
									})
								})]
							})]
						}),
						/* @__PURE__ */ (0, I.jsx)(an, { filters: T }),
						/* @__PURE__ */ (0, I.jsx)("div", {
							className: "mt-3",
							children: te
						})
					]
				})
			}) })
		]
	});
}
function an({ filters: e, mobilePage: t = !1 }) {
	return /* @__PURE__ */ (0, I.jsx)("div", {
		className: f("min-h-0 flex-1 divide-y divide-border/70 overflow-y-auto", t ? "bg-background" : "rounded-md border border-border/70"),
		children: e.map((e) => {
			let n = Bt(e);
			return /* @__PURE__ */ (0, I.jsxs)("div", {
				"data-overflow-filter-row": e.key,
				className: "grid grid-cols-[minmax(0,1fr)_auto] items-start gap-2 overflow-visible p-4 md:h-12 md:grid-cols-[minmax(7rem,10rem)_auto_minmax(0,1fr)_auto] md:items-center md:p-2",
				children: [
					/* @__PURE__ */ (0, I.jsxs)("label", {
						htmlFor: J(e),
						className: "col-span-2 flex min-w-0 items-center gap-1 truncate text-[10px] font-medium uppercase tracking-wide text-muted-foreground md:col-span-1",
						title: e.description ?? e.label,
						children: [/* @__PURE__ */ (0, I.jsx)(s, {
							icon: Pt(e.icon, 12),
							className: "text-[12px] normal-case"
						}), /* @__PURE__ */ (0, I.jsx)("span", {
							className: "truncate",
							children: e.label
						})]
					}),
					/* @__PURE__ */ (0, I.jsx)("span", {
						className: "hidden text-sm text-muted-foreground md:block",
						children: "="
					}),
					/* @__PURE__ */ (0, I.jsx)("div", {
						className: "min-w-0 overflow-visible",
						children: /* @__PURE__ */ (0, I.jsx)(V.Provider, {
							value: {
								autoSubmit: !1,
								compact: !1
							},
							children: /* @__PURE__ */ (0, I.jsx)(sn, { filter: e })
						})
					}),
					/* @__PURE__ */ (0, I.jsx)("button", {
						type: "button",
						"aria-label": `Clear ${e.label}`,
						title: `Clear ${e.label}`,
						className: f("inline-flex self-center items-center justify-center rounded text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:outline-none disabled:text-muted-foreground/40", t ? "h-10 w-10" : "h-6 w-6"),
						onClick: () => G(e),
						disabled: !n,
						children: /* @__PURE__ */ (0, I.jsx)(l, {
							icon: u,
							className: "text-sm"
						})
					})
				]
			}, e.key);
		})
	});
}
function on({ onClose: e, onApply: t, mobilePage: n = !1 }) {
	let r = n ? "h-10 px-4 text-sm" : "h-8 px-3 text-xs";
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		className: "flex justify-end gap-2",
		children: [/* @__PURE__ */ (0, I.jsx)(m, {
			type: "button",
			variant: "ghost",
			size: "sm",
			className: r,
			onClick: e,
			children: "Close"
		}), /* @__PURE__ */ (0, I.jsx)(m, {
			type: "button",
			variant: "default",
			size: "sm",
			className: r,
			onClick: t,
			children: "Apply"
		})]
	});
}
function sn({ filter: e }) {
	return e.kind === "date-range" ? /* @__PURE__ */ (0, I.jsx)(Rn, {
		kind: e.timeEnabled === !1 ? "date" : "time",
		label: e.label,
		...zt(e)
	}) : e.kind === "text" ? /* @__PURE__ */ (0, I.jsx)(fn, { filter: e }) : e.kind === "lookup" ? /* @__PURE__ */ (0, I.jsx)(pn, { filter: e }) : e.kind === "lookup-multi" ? /* @__PURE__ */ (0, I.jsx)(mn, { filter: e }) : e.kind === "enum" ? /* @__PURE__ */ (0, I.jsx)(gn, { filter: e }) : e.kind === "boolean" ? /* @__PURE__ */ (0, I.jsx)(_n, { filter: e }) : e.kind === "select-multi" ? /* @__PURE__ */ (0, I.jsx)(yn, { filter: e }) : e.kind === "multi" ? /* @__PURE__ */ (0, I.jsx)(K, {
		filter: e,
		grow: !0
	}) : e.kind === "tree" ? /* @__PURE__ */ (0, I.jsx)(Jt, {
		filter: e,
		grow: !0
	}) : e.kind === "nested-multi" ? /* @__PURE__ */ (0, I.jsx)(Fn, {
		filter: e,
		grow: !0
	}) : e.kind === "workload" ? /* @__PURE__ */ (0, I.jsx)(un, {
		filter: e,
		grow: !0
	}) : e.kind === "tristate" ? /* @__PURE__ */ (0, I.jsx)(vn, { filter: e }) : /* @__PURE__ */ (0, I.jsx)(kn, {
		filter: e,
		grow: !0
	});
}
function J(e) {
	return `filterbar-overflow-${e.key}`;
}
function cn(e) {
	return e.map((e) => ({
		value: e.value,
		label: e.label ?? e.value,
		...e.disabled === void 0 ? {} : { disabled: e.disabled },
		...e.count === void 0 ? {} : { trailing: /* @__PURE__ */ (0, I.jsx)("span", { children: e.count.toLocaleString() }) }
	}));
}
function ln(e, t) {
	if (!e.allowCustomValue || e.options.some((e) => e.value === t)) return t;
	let n = t.trim().toLowerCase(), r = e.options.filter((e) => (e.label ?? e.value).toLowerCase() === n);
	return r.length === 1 ? r[0].value : t;
}
function un({ filter: e, grow: t }) {
	return /* @__PURE__ */ (0, I.jsx)("div", {
		className: f("min-w-[14rem]", t && "flex-1", e.className),
		children: /* @__PURE__ */ (0, I.jsx)(Fe, {
			value: e.value,
			onChange: e.onChange,
			loadWorkloads: e.loadWorkloads,
			...e.kinds ? { kinds: e.kinds } : {},
			...e.collapseSingleOption ? { collapseSingleOption: !0 } : {},
			allowCustomValue: !1,
			strict: !0,
			...e.disabled === void 0 ? {} : { disabled: e.disabled },
			placeholder: `Select ${e.label.toLowerCase()}…`
		})
	});
}
function dn(e) {
	return f("h-8 w-full rounded-md border border-input bg-background px-2 text-sm text-foreground outline-none placeholder:text-placeholder focus-visible:ring-2 focus-visible:ring-ring", e && "cursor-not-allowed opacity-60");
}
function fn({ filter: e }) {
	let [t, n] = zn(e.value, e.onChange);
	return /* @__PURE__ */ (0, I.jsx)("input", {
		id: J(e),
		type: "text",
		"aria-label": e.label,
		className: dn(e.disabled),
		...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
		value: t,
		disabled: e.disabled,
		onChange: (e) => n(e.target.value)
	});
}
function pn({ filter: e }) {
	let [t, n] = zn(e.value, e.onChange);
	return e.inputType === "date" ? /* @__PURE__ */ (0, I.jsx)(ne, {
		id: J(e),
		"aria-label": e.label,
		className: "w-full",
		inputClassName: dn(e.disabled),
		buttonClassName: "right-1",
		placeholder: e.placeholder,
		value: t,
		disabled: e.disabled,
		onChange: n
	}) : e.inputType === "number" ? /* @__PURE__ */ (0, I.jsx)("input", {
		id: J(e),
		type: "number",
		"aria-label": e.label,
		className: dn(e.disabled),
		placeholder: e.placeholder,
		value: t,
		disabled: e.disabled,
		onChange: (e) => n(e.target.value)
	}) : /* @__PURE__ */ (0, I.jsx)(pe, {
		id: J(e),
		options: cn(e.options),
		value: e.value,
		onChange: (t) => e.onChange(ln(e, t)),
		allowCustomValue: e.allowCustomValue ?? !1,
		size: "sm",
		className: "w-full",
		...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
		...e.disabled === void 0 ? {} : { disabled: e.disabled }
	});
}
function mn({ filter: e }) {
	return /* @__PURE__ */ (0, I.jsx)(pe, {
		multiple: !0,
		id: J(e),
		options: cn(e.options),
		value: e.value,
		onChange: e.onChange,
		allowCustomValue: !1,
		footer: X(e),
		size: "sm",
		className: "w-full",
		...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
		...e.disabled === void 0 ? {} : { disabled: e.disabled }
	});
}
function hn(e) {
	return e.map((e) => ({
		value: e.value,
		label: e.label ?? e.value
	}));
}
function gn({ filter: e }) {
	return /* @__PURE__ */ (0, I.jsx)(pe, {
		id: J(e),
		options: hn(e.options),
		value: e.value,
		onChange: e.onChange,
		allowCustomValue: !1,
		size: "sm",
		...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
		className: "w-full",
		...e.disabled === void 0 ? {} : { disabled: e.disabled },
		...e.required === void 0 ? {} : { required: e.required }
	});
}
function _n({ filter: e }) {
	return /* @__PURE__ */ (0, I.jsx)("div", {
		className: "flex h-8 items-center",
		children: /* @__PURE__ */ (0, I.jsx)("input", {
			id: J(e),
			type: "checkbox",
			"aria-label": e.label,
			className: "h-4 w-4 accent-primary",
			checked: e.value,
			disabled: e.disabled,
			onChange: (t) => e.onChange(t.target.checked)
		})
	});
}
function vn({ filter: e }) {
	return /* @__PURE__ */ (0, I.jsx)("div", {
		className: "flex h-8 items-center",
		children: /* @__PURE__ */ (0, I.jsx)(He, {
			id: J(e),
			value: e.value,
			onChange: e.onChange,
			label: e.label,
			size: "md",
			...e.labels ? { labels: e.labels } : {},
			...e.disabled ? { disabled: e.disabled } : {}
		})
	});
}
function yn({ filter: e }) {
	return /* @__PURE__ */ (0, I.jsx)(Yt, {
		options: e.options,
		value: e.value,
		onChange: e.onChange,
		ariaLabel: `${e.label} filter`,
		...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
		...e.disabled === void 0 ? {} : { disabled: e.disabled },
		triggerClassName: "h-8 w-full rounded-md border border-input bg-background px-2 text-sm shadow-none",
		menuClassName: "left-auto right-0"
	});
}
function bn({ kind: e, label: t, from: n = "", to: r = "", onApply: i, presets: a, startOnly: o, timeEnabled: s, timeZone: c, timeZones: l, fromPlaceholder: u, toPlaceholder: d, emptyLabel: f, disabled: p }) {
	let { inlineMenus: m } = (0, L.useContext)(V);
	return /* @__PURE__ */ (0, I.jsx)("div", {
		className: m ? "text-popover-foreground" : "w-72 p-3 text-popover-foreground",
		children: /* @__PURE__ */ (0, I.jsx)(Ye, {
			kind: e,
			label: t,
			align: "left",
			inline: m === !0,
			from: n,
			to: r,
			onApply: i,
			...p === void 0 ? {} : { disabled: p },
			...a ? { presets: a } : {},
			...o === void 0 ? {} : { startOnly: o },
			...s === void 0 ? {} : { timeEnabled: s },
			...c ? { timeZone: c } : {},
			...l ? { timeZones: l } : {},
			...u ? { fromPlaceholder: u } : {},
			...d ? { toPlaceholder: d } : {},
			...f ? { emptyLabel: f } : {},
			panelClassName: "left-0 right-auto"
		})
	});
}
function Y({ filter: e, grow: t }) {
	return /* @__PURE__ */ (0, I.jsx)(pe, {
		...Ft(e),
		options: hn(e.options),
		value: e.value,
		onChange: e.onChange,
		allowCustomValue: !1,
		size: "sm",
		...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
		className: f(It(t), e.className),
		...e.disabled === void 0 ? {} : { disabled: e.disabled },
		...e.required === void 0 ? {} : { required: e.required }
	});
}
function xn({ filter: e }) {
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		title: e.description,
		className: f("flex h-8 shrink-0 items-center gap-2 rounded-md border border-input bg-muted/30 px-2 text-xs", e.disabled && "opacity-60", e.className),
		children: [/* @__PURE__ */ (0, I.jsx)(He, {
			value: e.value,
			onChange: e.onChange,
			label: e.label,
			...e.labels ? { labels: e.labels } : {},
			...e.disabled ? { disabled: e.disabled } : {}
		}), /* @__PURE__ */ (0, I.jsx)(Tn, {
			icon: e.icon,
			label: e.label
		})]
	});
}
function Sn({ filter: e }) {
	return /* @__PURE__ */ (0, I.jsxs)("label", {
		title: e.description,
		className: f("flex h-8 shrink-0 items-center gap-2 rounded-md border border-input bg-muted/30 px-2 text-xs", e.disabled && "opacity-60", e.className),
		children: [/* @__PURE__ */ (0, I.jsx)("input", {
			type: "checkbox",
			"aria-label": e.label,
			className: "h-3.5 w-3.5 accent-primary",
			checked: e.value,
			disabled: e.disabled,
			onChange: (t) => e.onChange(t.target.checked)
		}), /* @__PURE__ */ (0, I.jsx)(Tn, {
			icon: e.icon,
			label: e.label
		})]
	});
}
function Cn({ search: e }) {
	let [t, n] = zn(e.value, e.onChange, e.debounceMs);
	return /* @__PURE__ */ (0, I.jsx)("div", {
		className: "flex min-w-0 flex-1 items-center gap-2 md:flex-[1_1_14rem] md:max-w-[24rem]",
		children: /* @__PURE__ */ (0, I.jsxs)("label", {
			className: f("flex h-8 min-w-0 flex-1 items-center rounded-md border border-input bg-background px-3 text-sm", e.className),
			children: [t.trim() ? /* @__PURE__ */ (0, I.jsx)("span", {
				className: "mr-2 whitespace-nowrap text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
				children: e.ariaLabel ?? "Search"
			}) : /* @__PURE__ */ (0, I.jsx)(l, {
				icon: _e,
				className: "mr-2 shrink-0 text-muted-foreground"
			}), /* @__PURE__ */ (0, I.jsx)("input", {
				type: "search",
				"aria-label": e.ariaLabel ?? e.placeholder ?? "Search",
				className: "w-full min-w-0 bg-transparent outline-none placeholder:text-placeholder",
				placeholder: e.placeholder ?? "Search…",
				value: t,
				onChange: (e) => n(e.target.value)
			})]
		})
	});
}
function wn({ filter: e, grow: t }) {
	let [n, r] = zn(e.value, e.onChange);
	return /* @__PURE__ */ (0, I.jsxs)("label", {
		title: e.description,
		className: f("flex h-8 items-center gap-2 rounded-md border border-input bg-muted/30 pl-2 pr-2 text-xs", t ? "min-w-[12rem] max-w-[18rem] flex-1" : "min-w-[11rem] max-w-[15rem] shrink-0", e.disabled && "opacity-60", e.className),
		children: [/* @__PURE__ */ (0, I.jsx)(En, {
			icon: e.icon,
			label: e.label
		}), /* @__PURE__ */ (0, I.jsx)("input", {
			type: "text",
			"aria-label": e.label,
			className: "w-full min-w-0 bg-transparent text-sm text-foreground outline-none placeholder:text-placeholder disabled:cursor-not-allowed",
			...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
			value: n,
			disabled: e.disabled,
			onChange: (e) => r(e.target.value)
		})]
	});
}
function Tn({ icon: e, label: t }) {
	return /* @__PURE__ */ (0, I.jsxs)("span", {
		className: "flex items-center gap-1 whitespace-nowrap font-medium uppercase tracking-wide text-muted-foreground",
		children: [/* @__PURE__ */ (0, I.jsx)(s, {
			icon: e,
			className: "text-[13px] normal-case"
		}), t]
	});
}
function En(e) {
	return (0, L.useContext)(V).hideLabels ? null : /* @__PURE__ */ (0, I.jsx)(Tn, { ...e });
}
function Dn({ filter: e, grow: t }) {
	let n = Ft(e), [r, i] = zn(e.value, e.onChange);
	if (e.inputType === "date" || e.inputType === "number") {
		let n = e.inputType === "date" && r ? ae(r) : void 0;
		return /* @__PURE__ */ (0, I.jsxs)("label", {
			title: n ?? e.description,
			className: f("flex h-8 items-center gap-2 rounded-md border border-input bg-muted/30 pl-2 pr-2 text-xs", It(t), e.disabled && "opacity-60", e.className),
			children: [/* @__PURE__ */ (0, I.jsx)(En, {
				icon: e.icon,
				label: e.label
			}), e.inputType === "date" ? /* @__PURE__ */ (0, I.jsx)(ne, {
				"aria-label": e.label,
				className: "w-full",
				inputClassName: "w-full min-w-0 border-0 bg-transparent px-0 pr-6 text-sm text-foreground shadow-none focus-visible:ring-0",
				buttonClassName: "right-0",
				placeholder: e.placeholder,
				value: r,
				disabled: e.disabled,
				onChange: i
			}) : /* @__PURE__ */ (0, I.jsx)("input", {
				type: "number",
				"aria-label": e.label,
				className: "w-full min-w-0 bg-transparent text-sm text-foreground outline-none placeholder:text-placeholder disabled:cursor-not-allowed",
				placeholder: e.placeholder,
				value: r,
				disabled: e.disabled,
				onChange: (e) => i(e.target.value)
			})]
		});
	}
	return /* @__PURE__ */ (0, I.jsx)(pe, {
		...n,
		options: cn(e.options),
		value: e.value,
		onChange: (t) => e.onChange(ln(e, t)),
		allowCustomValue: e.allowCustomValue ?? !1,
		size: "sm",
		className: f(It(t), e.className),
		...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
		...e.onSearch === void 0 ? {} : { onSearch: e.onSearch },
		...e.loading === void 0 ? {} : { loading: e.loading },
		...e.disabled === void 0 ? {} : { disabled: e.disabled }
	});
}
function On({ filter: e, grow: t }) {
	return /* @__PURE__ */ (0, I.jsx)(pe, {
		multiple: !0,
		...Ft(e),
		options: cn(e.options),
		value: e.value,
		onChange: e.onChange,
		allowCustomValue: !1,
		footer: X(e),
		size: "sm",
		className: f(It(t), e.className),
		...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
		...e.onSearch === void 0 ? {} : { onSearch: e.onSearch },
		...e.loading === void 0 ? {} : { loading: e.loading },
		...e.disabled === void 0 ? {} : { disabled: e.disabled }
	});
}
function X(e) {
	let t = e.truncated && e.total ? Math.max(e.total - e.options.length, 0) : 0;
	if (t !== 0) return /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [
		"… and ",
		t.toLocaleString(),
		" more",
		e.onSearch ? " — type to search all" : ""
	] });
}
function kn({ filter: e, grow: t }) {
	let [n, r] = (0, L.useState)(!1), i = W(n, r), a = Hn(e), [o, c] = Bn(e.value, (t) => Xn(e, t)), u = qn(Kn(o.min) ?? a.min, a.min, a.max), d = qn(Kn(o.max) ?? a.max, a.min, a.max), p = Math.min(u, d), h = Math.max(u, d), g = Un(e, a, o), _ = e.domainMin !== void 0 && e.domainMax !== void 0;
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		title: e.description,
		className: f("inline-flex min-w-0", t ? "min-w-[8rem] max-w-[12rem] flex-1" : "shrink-0", e.disabled && "opacity-60", e.className),
		children: [/* @__PURE__ */ (0, I.jsxs)(m, {
			ref: i.refs.setReference,
			type: "button",
			variant: "outline",
			size: "sm",
			"aria-label": `${e.label} filter`,
			disabled: e.disabled,
			className: f("min-w-0 gap-2 font-normal", t ? "w-full max-w-[12rem] justify-between" : "w-auto max-w-[9.5rem] px-2.5", g === e.label && "text-muted-foreground"),
			...i.getReferenceProps(),
			children: [
				/* @__PURE__ */ (0, I.jsx)(s, {
					icon: e.icon,
					className: "text-[14px] text-muted-foreground"
				}),
				/* @__PURE__ */ (0, I.jsx)("span", {
					className: "truncate",
					children: g
				}),
				/* @__PURE__ */ (0, I.jsx)(l, {
					icon: n ? ge : A,
					className: "text-muted-foreground"
				})
			]
		}), n && /* @__PURE__ */ (0, I.jsx)(P, { children: /* @__PURE__ */ (0, I.jsx)(ee, {
			context: i.context,
			modal: !1,
			children: /* @__PURE__ */ (0, I.jsxs)("div", {
				ref: i.refs.setFloating,
				role: "dialog",
				"aria-label": e.label,
				style: {
					...i.floatingStyles,
					zIndex: i.floatingZ
				},
				className: "min-w-[18rem] max-w-[22rem] rounded-md border border-border bg-popover p-3 text-popover-foreground shadow-lg shadow-black/5",
				...i.getFloatingProps(),
				children: [/* @__PURE__ */ (0, I.jsxs)("div", {
					className: "mb-3 flex items-center justify-between gap-2",
					children: [/* @__PURE__ */ (0, I.jsx)("div", {
						className: "text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
						children: e.label
					}), /* @__PURE__ */ (0, I.jsx)("button", {
						type: "button",
						className: "text-[10px] text-primary disabled:text-muted-foreground",
						onClick: () => {
							c({}), Xn(e, {});
						},
						disabled: !String(o.min ?? "").trim() && !String(o.max ?? "").trim(),
						children: "Clear all"
					})]
				}), /* @__PURE__ */ (0, I.jsxs)("div", {
					className: "space-y-3",
					children: [_ && /* @__PURE__ */ (0, I.jsxs)("div", {
						className: "space-y-2",
						children: [/* @__PURE__ */ (0, I.jsxs)("div", {
							className: "flex items-center justify-between text-[11px] text-muted-foreground",
							children: [/* @__PURE__ */ (0, I.jsx)("span", { children: Jn(a.min, e) }), /* @__PURE__ */ (0, I.jsx)("span", { children: Jn(a.max, e) })]
						}), /* @__PURE__ */ (0, I.jsx)("div", {
							className: "relative h-6",
							children: /* @__PURE__ */ (0, I.jsx)(Ct, {
								min: a.min,
								max: a.max,
								step: a.step,
								value: [p, h],
								ariaLabelMin: `${e.label} minimum slider`,
								ariaLabelMax: `${e.label} maximum slider`,
								onChange: ([t, n]) => c(Gn([t, n], a, e))
							})
						})]
					}), /* @__PURE__ */ (0, I.jsx)(jn, {
						filter: e,
						value: o,
						onChange: c,
						bounds: a
					})]
				})]
			})
		}) })]
	});
}
function An({ filter: e, chrome: t = "full" }) {
	let n = Hn(e), [r, i] = Bn(e.value, (t) => Xn(e, t)), a = qn(Kn(r.min) ?? n.min, n.min, n.max), o = qn(Kn(r.max) ?? n.max, n.min, n.max), s = Math.min(a, o), c = Math.max(a, o), l = t === "embedded", u = e.domainMin !== void 0 && e.domainMax !== void 0;
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		"data-filter-panel-chrome": t,
		className: f("min-w-[18rem] max-w-[22rem] text-popover-foreground", l ? "p-0" : "rounded-md border border-border bg-popover p-3 shadow-sm shadow-black/5"),
		children: [!l && /* @__PURE__ */ (0, I.jsxs)("div", {
			className: "mb-3 flex items-center justify-between gap-2",
			children: [/* @__PURE__ */ (0, I.jsx)("div", {
				className: "text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
				children: e.label
			}), /* @__PURE__ */ (0, I.jsx)("button", {
				type: "button",
				className: "text-[10px] text-primary disabled:text-muted-foreground",
				onClick: () => {
					i({}), Xn(e, {});
				},
				disabled: !String(r.min ?? "").trim() && !String(r.max ?? "").trim(),
				children: "Clear all"
			})]
		}), /* @__PURE__ */ (0, I.jsxs)("div", {
			className: "space-y-3",
			children: [u && /* @__PURE__ */ (0, I.jsxs)("div", {
				className: "space-y-2",
				children: [/* @__PURE__ */ (0, I.jsxs)("div", {
					className: "flex items-center justify-between text-[11px] text-muted-foreground",
					children: [/* @__PURE__ */ (0, I.jsx)("span", { children: Jn(n.min, e) }), /* @__PURE__ */ (0, I.jsx)("span", { children: Jn(n.max, e) })]
				}), /* @__PURE__ */ (0, I.jsx)("div", {
					className: "relative h-6",
					children: /* @__PURE__ */ (0, I.jsx)(Ct, {
						min: n.min,
						max: n.max,
						step: n.step,
						value: [s, c],
						ariaLabelMin: `${e.label} minimum slider`,
						ariaLabelMax: `${e.label} maximum slider`,
						onChange: ([t, r]) => i(Gn([t, r], n, e))
					})
				})]
			}), /* @__PURE__ */ (0, I.jsx)(jn, {
				filter: e,
				value: r,
				onChange: i,
				bounds: n
			})]
		})]
	});
}
function jn({ filter: e, value: t, onChange: n, bounds: r }) {
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		className: "space-y-2",
		children: [/* @__PURE__ */ (0, I.jsx)(Mn, {
			filter: e,
			value: t,
			onChange: n,
			bounds: r,
			edge: "min"
		}), /* @__PURE__ */ (0, I.jsx)(Mn, {
			filter: e,
			value: t,
			onChange: n,
			bounds: r,
			edge: "max"
		})]
	});
}
function Mn({ filter: e, value: t, onChange: n, bounds: r, edge: i }) {
	let a = i === "min", o = a ? "minimum" : "maximum", s = a ? t.minOperator ?? ">=" : t.maxOperator ?? "<=", c = a ? t.min ?? "" : t.max ?? "", l = e.kind === "duration" ? t : void 0, u = a ? l?.minUnit : l?.maxUnit, d = (r) => {
		let i = a ? {
			...t,
			min: r
		} : {
			...t,
			max: r
		};
		n(e.kind === "duration" ? i : Wn(i, a ? "min-input" : "max-input"));
	}, f = (e) => n(a ? {
		...t,
		minOperator: e
	} : {
		...t,
		maxOperator: e
	});
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		className: "grid grid-cols-[2.5rem_3.5rem_minmax(0,1fr)_auto] items-center gap-1.5",
		children: [
			/* @__PURE__ */ (0, I.jsx)("span", {
				className: "text-[10px] text-muted-foreground",
				children: a ? "Min" : "Max"
			}),
			/* @__PURE__ */ (0, I.jsx)("select", {
				"aria-label": `${e.label} ${o} operator`,
				className: "h-8 rounded-md border border-input bg-background px-1 text-xs outline-none focus-visible:ring-2 focus-visible:ring-ring",
				value: s,
				disabled: e.disabled,
				onChange: (e) => f(e.target.value),
				children: (a ? [">=", ">"] : ["<=", "<"]).map((e) => /* @__PURE__ */ (0, I.jsx)("option", {
					value: e,
					children: e
				}, e))
			}),
			/* @__PURE__ */ (0, I.jsx)("input", {
				type: "number",
				inputMode: "decimal",
				step: r.step,
				"aria-label": `${e.label} ${o}`,
				className: "h-8 min-w-0 rounded-md border border-input bg-background px-2 text-xs outline-none focus-visible:ring-2 focus-visible:ring-ring",
				...(a ? e.minPlaceholder : e.maxPlaceholder) === void 0 ? {} : { placeholder: a ? e.minPlaceholder : e.maxPlaceholder },
				value: c,
				disabled: e.disabled,
				onChange: (e) => d(e.target.value)
			}),
			/* @__PURE__ */ (0, I.jsx)(Z, {
				filter: e,
				value: t,
				edge: i,
				...u ? { unit: u } : {},
				onChange: n
			})
		]
	});
}
function Z({ filter: e, value: t, edge: n, unit: r, onChange: i }) {
	if (e.kind === "number") return e.unit ? /* @__PURE__ */ (0, I.jsx)("span", {
		className: "min-w-8 text-xs text-muted-foreground",
		children: e.unit
	}) : null;
	let a = r ?? e.unit ?? "ms";
	return /* @__PURE__ */ (0, I.jsx)("select", {
		"aria-label": `${e.label} ${n === "min" ? "minimum" : "maximum"} unit`,
		className: "h-8 rounded-md border border-input bg-background px-1 text-xs outline-none focus-visible:ring-2 focus-visible:ring-ring",
		value: a,
		disabled: e.disabled,
		onChange: (e) => {
			i(n === "min" ? {
				...t,
				minUnit: e.target.value
			} : {
				...t,
				maxUnit: e.target.value
			});
		},
		children: Nn(e.unit).map((e) => /* @__PURE__ */ (0, I.jsx)("option", {
			value: e,
			children: e
		}, e))
	});
}
function Nn(e) {
	let t = [
		"ms",
		"s",
		"m",
		"h"
	];
	return e === "us" ? ["us", ...t] : e === "ns" ? [
		"ns",
		"us",
		...t
	] : t;
}
function Pn({ filter: e, chrome: t = "full" }) {
	let [n, r] = (0, L.useState)(e.groups[0]?.groupKey ?? null), [i, a] = At(e.value, e.onChange), o = e.groups, s = t === "embedded", c = (0, L.useMemo)(() => o.find((e) => e.groupKey === n) ?? o[0] ?? null, [o, n]), u = (0, L.useMemo)(() => {
		let e = {};
		for (let t of o) {
			let n = 0;
			for (let e of t.options) i[e.value] && (n += 1);
			e[t.groupKey] = n;
		}
		return e;
	}, [o, i]), d = (0, L.useMemo)(() => {
		let e = [], t = [];
		for (let n of o) (u[n.groupKey] ?? 0) > 0 ? e.push(n) : t.push(n);
		return [...e, ...t];
	}, [o, u]), p = (e) => {
		let t = o.find((t) => t.groupKey === e);
		if (!t) return;
		let n = { ...i };
		for (let e of t.options) delete n[e.value];
		a(n);
	};
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		role: "dialog",
		className: "flex",
		children: [/* @__PURE__ */ (0, I.jsxs)("div", {
			"data-filter-panel-chrome": t,
			className: f("min-w-[14rem] max-w-[16rem] text-popover-foreground", s ? "p-0" : "rounded-md border border-border bg-popover p-2 shadow-sm shadow-black/5"),
			children: [!s && /* @__PURE__ */ (0, I.jsxs)("div", {
				className: "mb-2 flex items-center justify-between gap-2",
				children: [/* @__PURE__ */ (0, I.jsx)("div", {
					className: "text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
					children: e.label
				}), /* @__PURE__ */ (0, I.jsx)("button", {
					type: "button",
					className: "text-[10px] text-primary disabled:text-muted-foreground",
					onClick: () => a({}),
					disabled: Object.keys(i).length === 0,
					children: "Clear all"
				})]
			}), /* @__PURE__ */ (0, I.jsxs)("div", {
				className: "max-h-72 space-y-0.5 overflow-auto",
				children: [d.map((e) => {
					let t = u[e.groupKey] ?? 0, i = e.groupKey === n;
					return /* @__PURE__ */ (0, I.jsxs)("div", {
						role: "button",
						tabIndex: 0,
						onMouseEnter: () => r(e.groupKey),
						onFocus: () => r(e.groupKey),
						onClick: () => r(e.groupKey),
						onKeyDown: (t) => {
							(t.key === "Enter" || t.key === " " || t.key === "ArrowRight") && (t.preventDefault(), r(e.groupKey));
						},
						className: f("flex cursor-pointer items-center justify-between gap-2 rounded-md px-1.5 py-0.5 text-sm", "hover:bg-accent/50 focus-visible:bg-accent/50 focus-visible:outline-none", i && "bg-accent/60"),
						children: [
							/* @__PURE__ */ (0, I.jsx)("span", {
								className: "min-w-0 flex-1 truncate",
								children: e.label ?? e.groupKey
							}),
							t > 0 && /* @__PURE__ */ (0, I.jsxs)("span", {
								className: "rounded-full bg-primary/15 px-1.5 text-[10px] font-medium text-primary",
								children: [
									t,
									"/",
									e.options.length
								]
							}),
							/* @__PURE__ */ (0, I.jsx)(l, {
								icon: Ee,
								className: "shrink-0 text-muted-foreground"
							})
						]
					}, e.groupKey);
				}), o.length === 0 && /* @__PURE__ */ (0, I.jsx)("div", {
					className: "px-2 py-3 text-sm text-muted-foreground",
					children: "No groups"
				})]
			})]
		}), c && /* @__PURE__ */ (0, I.jsxs)("div", {
			onMouseEnter: () => r(c.groupKey),
			className: "ml-1.5 min-w-[16rem] max-w-[20rem] rounded-md border border-border bg-popover p-2 text-popover-foreground shadow-sm shadow-black/5",
			children: [/* @__PURE__ */ (0, I.jsxs)("div", {
				className: "mb-2 flex items-center justify-between gap-2",
				children: [/* @__PURE__ */ (0, I.jsx)("div", {
					className: "text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
					children: c.label ?? c.groupKey
				}), /* @__PURE__ */ (0, I.jsx)("button", {
					type: "button",
					className: "text-[10px] text-primary disabled:text-muted-foreground",
					onClick: () => p(c.groupKey),
					disabled: (u[c.groupKey] ?? 0) === 0,
					children: "Clear"
				})]
			}), /* @__PURE__ */ (0, I.jsxs)("div", {
				className: "max-h-72 space-y-0.5 overflow-auto",
				children: [c.options.map((e) => {
					let t = i[e.value] ?? "neutral", n = e.title ?? Ot(e);
					return /* @__PURE__ */ (0, I.jsx)("div", {
						role: "button",
						tabIndex: 0,
						"data-filter-option": e.value,
						className: "rounded-md px-1.5 py-0.5 hover:bg-accent/50 focus-visible:bg-accent/50 focus-visible:outline-none",
						onClick: () => a(Nt(i, e.value, H(t))),
						onKeyDown: (n) => {
							n.key === "Enter" || n.key === " " ? (n.preventDefault(), a(Nt(i, e.value, H(t)))) : n.key === "ArrowLeft" && (n.preventDefault(), r(null));
						},
						children: /* @__PURE__ */ (0, I.jsx)(ue, {
							className: "w-full justify-between",
							label: In(e, c.groupKey),
							mode: t,
							title: n,
							togglePosition: "right",
							onModeChange: (t) => a(Nt(i, e.value, t))
						})
					}, e.value);
				}), c.options.length === 0 && /* @__PURE__ */ (0, I.jsx)("div", {
					className: "px-2 py-3 text-sm text-muted-foreground",
					children: "No values"
				})]
			})]
		})]
	});
}
function Fn({ filter: e, grow: t }) {
	let [n, r] = (0, L.useState)(!1), [i, a] = (0, L.useState)(null), [o, s] = At(e.value, e.onChange), c = W(n, (e) => {
		r(e), e || a(null);
	}), u = kt(e.label, o), d = e.groups, p = (0, L.useMemo)(() => d.find((e) => e.groupKey === i) ?? null, [d, i]), h = (0, L.useMemo)(() => {
		let e = {};
		for (let t of d) {
			let n = 0;
			for (let e of t.options) o[e.value] && (n += 1);
			e[t.groupKey] = n;
		}
		return e;
	}, [d, o]), g = (0, L.useMemo)(() => {
		let e = [], t = [];
		for (let n of d) (h[n.groupKey] ?? 0) > 0 ? e.push(n) : t.push(n);
		return [...e, ...t];
	}, [d, h]), _ = (e) => {
		let t = d.find((t) => t.groupKey === e);
		if (!t) return;
		let n = { ...o };
		for (let e of t.options) delete n[e.value];
		s(n);
	};
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		title: e.description,
		className: f("inline-flex min-w-0", t ? "min-w-[8rem] max-w-[12rem] flex-1" : "shrink-0", e.disabled && "opacity-60", e.className),
		children: [/* @__PURE__ */ (0, I.jsxs)(m, {
			ref: c.refs.setReference,
			type: "button",
			variant: "outline",
			size: "sm",
			"aria-label": `${e.label} filter`,
			disabled: e.disabled,
			className: f("min-w-0 gap-2 font-normal", t ? "w-full max-w-[12rem] justify-between" : "w-auto max-w-[8.5rem] px-2.5", u === e.label && "text-muted-foreground"),
			...c.getReferenceProps(),
			children: [/* @__PURE__ */ (0, I.jsx)("span", {
				className: "truncate",
				children: u
			}), /* @__PURE__ */ (0, I.jsx)(l, {
				icon: n ? ge : A,
				className: "text-muted-foreground"
			})]
		}), n && /* @__PURE__ */ (0, I.jsx)(P, { children: /* @__PURE__ */ (0, I.jsx)(ee, {
			context: c.context,
			modal: !1,
			children: /* @__PURE__ */ (0, I.jsxs)("div", {
				ref: c.refs.setFloating,
				role: "dialog",
				"aria-label": e.label,
				style: {
					...c.floatingStyles,
					zIndex: c.floatingZ
				},
				className: "flex",
				...c.getFloatingProps(),
				children: [/* @__PURE__ */ (0, I.jsxs)("div", {
					className: "min-w-[14rem] max-w-[16rem] rounded-md border border-border bg-popover p-2 text-popover-foreground shadow-lg shadow-black/5",
					children: [/* @__PURE__ */ (0, I.jsxs)("div", {
						className: "mb-2 flex items-center justify-between gap-2",
						children: [/* @__PURE__ */ (0, I.jsx)("div", {
							className: "text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
							children: e.label
						}), /* @__PURE__ */ (0, I.jsx)("button", {
							type: "button",
							className: "text-[10px] text-primary disabled:text-muted-foreground",
							onClick: () => s({}),
							disabled: Object.keys(o).length === 0,
							children: "Clear all"
						})]
					}), /* @__PURE__ */ (0, I.jsxs)("div", {
						className: "max-h-72 space-y-0.5 overflow-auto",
						children: [g.map((e) => {
							let t = h[e.groupKey] ?? 0, n = e.groupKey === i;
							return /* @__PURE__ */ (0, I.jsxs)("div", {
								role: "button",
								tabIndex: 0,
								onMouseEnter: () => a(e.groupKey),
								onFocus: () => a(e.groupKey),
								onClick: () => a(e.groupKey),
								onKeyDown: (t) => {
									(t.key === "Enter" || t.key === " " || t.key === "ArrowRight") && (t.preventDefault(), a(e.groupKey));
								},
								className: f("flex cursor-pointer items-center justify-between gap-2 rounded-md px-1.5 py-0.5 text-sm", "hover:bg-accent/50 focus-visible:bg-accent/50 focus-visible:outline-none", n && "bg-accent/60"),
								children: [
									/* @__PURE__ */ (0, I.jsx)("span", {
										className: "min-w-0 flex-1 truncate",
										children: e.label ?? e.groupKey
									}),
									t > 0 && /* @__PURE__ */ (0, I.jsxs)("span", {
										className: "rounded-full bg-primary/15 px-1.5 text-[10px] font-medium text-primary",
										children: [
											t,
											"/",
											e.options.length
										]
									}),
									/* @__PURE__ */ (0, I.jsx)(l, {
										icon: Ee,
										className: "shrink-0 text-muted-foreground"
									})
								]
							}, e.groupKey);
						}), d.length === 0 && /* @__PURE__ */ (0, I.jsx)("div", {
							className: "px-2 py-3 text-sm text-muted-foreground",
							children: "No groups"
						})]
					})]
				}), p && /* @__PURE__ */ (0, I.jsxs)("div", {
					onMouseEnter: () => a(p.groupKey),
					className: "ml-1.5 min-w-[16rem] max-w-[20rem] rounded-md border border-border bg-popover p-2 text-popover-foreground shadow-lg shadow-black/5",
					children: [/* @__PURE__ */ (0, I.jsxs)("div", {
						className: "mb-2 flex items-center justify-between gap-2",
						children: [/* @__PURE__ */ (0, I.jsx)("div", {
							className: "text-[10px] font-medium uppercase tracking-wide text-muted-foreground",
							children: p.label ?? p.groupKey
						}), /* @__PURE__ */ (0, I.jsx)("button", {
							type: "button",
							className: "text-[10px] text-primary disabled:text-muted-foreground",
							onClick: () => _(p.groupKey),
							disabled: (h[p.groupKey] ?? 0) === 0,
							children: "Clear"
						})]
					}), /* @__PURE__ */ (0, I.jsxs)("div", {
						className: "max-h-72 space-y-0.5 overflow-auto",
						children: [p.options.map((e) => {
							let t = o[e.value] ?? "neutral", n = e.title ?? Ot(e);
							return /* @__PURE__ */ (0, I.jsx)("div", {
								role: "button",
								tabIndex: 0,
								"data-filter-option": e.value,
								className: "rounded-md px-1.5 py-0.5 hover:bg-accent/50 focus-visible:bg-accent/50 focus-visible:outline-none",
								onClick: () => s(Nt(o, e.value, H(t))),
								onKeyDown: (n) => {
									n.key === "Enter" || n.key === " " ? (n.preventDefault(), s(Nt(o, e.value, H(t)))) : n.key === "ArrowLeft" && (n.preventDefault(), a(null));
								},
								children: /* @__PURE__ */ (0, I.jsx)(ue, {
									className: "w-full justify-between",
									label: In(e, p.groupKey),
									mode: t,
									title: n,
									togglePosition: "right",
									onModeChange: (t) => s(Nt(o, e.value, t))
								})
							}, e.value);
						}), p.options.length === 0 && /* @__PURE__ */ (0, I.jsx)("div", {
							className: "px-2 py-3 text-sm text-muted-foreground",
							children: "No values"
						})]
					})]
				})]
			})
		}) })]
	});
}
function In(e, t) {
	if (typeof e.label == "string") {
		let n = `${t}=`;
		return e.label.startsWith(n) ? e.label.slice(n.length) : e.label;
	}
	return e.label ?? e.value;
}
function Ln({ filter: e, grow: t }) {
	return /* @__PURE__ */ (0, I.jsxs)("label", {
		title: e.description,
		className: f("flex h-8 items-center gap-2 rounded-md border border-input bg-muted/30 pl-2 pr-1 text-xs", t ? "min-w-[12rem] max-w-[18rem] flex-1" : "min-w-[11rem] max-w-[15rem] shrink-0", e.disabled && "opacity-60", e.className),
		children: [/* @__PURE__ */ (0, I.jsx)("span", {
			className: "whitespace-nowrap font-medium uppercase tracking-wide text-muted-foreground",
			children: e.label
		}), /* @__PURE__ */ (0, I.jsx)(Yt, {
			options: e.options,
			value: e.value,
			onChange: e.onChange,
			ariaLabel: `${e.label} filter`,
			...e.placeholder === void 0 ? {} : { placeholder: e.placeholder },
			...e.disabled === void 0 ? {} : { disabled: e.disabled },
			triggerClassName: "h-6 min-w-0 border-0 bg-transparent px-1 text-xs shadow-none focus-visible:ring-0",
			menuClassName: "left-auto right-0"
		})]
	});
}
function Rn({ kind: e, label: t, from: n = "", to: r = "", onApply: i, presets: a, startOnly: o, timeEnabled: s, timeZone: c, timeZones: l, fromPlaceholder: u, toPlaceholder: d, emptyLabel: f, className: p, disabled: m }) {
	let { compact: h } = (0, L.useContext)(V);
	return /* @__PURE__ */ (0, I.jsx)(Ye, {
		kind: e,
		label: t,
		from: n,
		to: r,
		onApply: i,
		compact: h,
		...m === void 0 ? {} : { disabled: m },
		...a ? { presets: a } : {},
		...o === void 0 ? {} : { startOnly: o },
		...s === void 0 ? {} : { timeEnabled: s },
		...c ? { timeZone: c } : {},
		...l ? { timeZones: l } : {},
		...u ? { fromPlaceholder: u } : {},
		...d ? { toPlaceholder: d } : {},
		...f ? { emptyLabel: f } : {},
		...p ? { className: p } : {}
	});
}
function zn(e, t, n = 500) {
	let { autoSubmit: r } = (0, L.useContext)(V), [i, a] = (0, L.useState)(e), o = (0, L.useRef)(t), s = (0, L.useRef)(e), c = (0, L.useRef)(!1);
	return (0, L.useEffect)(() => {
		o.current = t;
	}, [t]), (0, L.useEffect)(() => {
		s.current !== e && (s.current = e, c.current = !0, a(e));
	}, [e]), (0, L.useEffect)(() => {
		if (c.current) {
			c.current = !1;
			return;
		}
		if (i === e) return;
		if (!r || i === "" || n === 0) {
			o.current(i);
			return;
		}
		let t = window.setTimeout(() => {
			o.current(i);
		}, n);
		return () => window.clearTimeout(t);
	}, [
		r,
		n,
		i,
		e
	]), [i, a];
}
function Bn(e, t) {
	let { autoSubmit: n } = (0, L.useContext)(V), [r, i] = (0, L.useState)(e), a = (0, L.useRef)(t);
	return (0, L.useEffect)(() => {
		a.current = t;
	}, [t]), (0, L.useEffect)(() => {
		i(e);
	}, [
		e.max,
		e.maxOperator,
		e.maxUnit,
		e.min,
		e.minOperator,
		e.minUnit
	]), (0, L.useEffect)(() => {
		if (Vn(r, e)) return;
		if (!n) {
			a.current(r);
			return;
		}
		let t = window.setTimeout(() => {
			a.current(r);
		}, 500);
		return () => window.clearTimeout(t);
	}, [
		n,
		r,
		e
	]), [r, i];
}
function Vn(e, t) {
	let n = e, r = t;
	return (e.min ?? "") === (t.min ?? "") && (e.minOperator ?? ">=") === (t.minOperator ?? ">=") && (n.minUnit ?? "") === (r.minUnit ?? "") && (e.max ?? "") === (t.max ?? "") && (e.maxOperator ?? "<=") === (t.maxOperator ?? "<=") && (n.maxUnit ?? "") === (r.maxUnit ?? "");
}
function Hn(e) {
	let t = Kn(e.value.min), n = Kn(e.value.max), r = t ?? 0, i = n ?? Math.max(r + 100, 100), a = e.domainMin ?? Math.min(r, i), o = e.domainMax ?? Math.max(i, a + 100), s = e.step && e.step > 0 ? e.step : 1;
	return {
		min: a,
		max: o <= a ? a + s : o,
		step: s
	};
}
function Un(e, t, n) {
	let r = Kn(n.min), i = Kn(n.max), a = String(n.min ?? "").trim() !== "", o = String(n.max ?? "").trim() !== "";
	if (!a && !o) return e.label;
	let s = Yn(r ?? t.min, e, n, "min"), c = Yn(i ?? t.max, e, n, "max");
	return a && o ? `${e.label} ${n.minOperator ?? ">="}${s}, ${n.maxOperator ?? "<="}${c}` : a ? `${e.label} ${n.minOperator ?? ">="}${s}` : `${e.label} ${n.maxOperator ?? "<="}${c}`;
}
function Wn(e, t) {
	let n = e.min ?? "", r = e.max ?? "", i = Kn(n), a = Kn(r);
	return i != null && a != null && i > a && (t.startsWith("min") ? r = n : n = r), {
		...e,
		min: n,
		max: r
	};
}
function Gn(e, t, n) {
	let [r, i] = e, a = {
		min: r <= t.min ? "" : Zn(qn(r, t.min, t.max)),
		minOperator: ">=",
		max: i >= t.max ? "" : Zn(qn(i, t.min, t.max)),
		maxOperator: "<="
	};
	return n.kind === "duration" && (a.minUnit = n.unit ?? "ms", a.maxUnit = n.unit ?? "ms"), a;
}
function Kn(e) {
	if (!e?.trim()) return null;
	let t = Number(e);
	return Number.isFinite(t) ? t : null;
}
function qn(e, t, n) {
	return Math.min(n, Math.max(t, e));
}
function Jn(e, t) {
	return t.kind === "number" && t.formatValue ? t.formatValue(e) : t.kind === "duration" ? `${Zn(e)} ${t.unit ?? "ms"}` : t.unit ? `${Zn(e)} ${t.unit}` : Zn(e);
}
function Yn(e, t, n, r) {
	if (t.kind !== "duration") return Jn(e, t);
	let i = n, a = r === "min" ? i.minUnit : i.maxUnit;
	return `${Zn(e)} ${a ?? t.unit ?? "ms"}`;
}
function Xn(e, t) {
	e.onChange(t);
}
function Zn(e) {
	return String(Number.isInteger(e) ? e : Number(e.toFixed(6)));
}
function Qn(e) {
	return Object.fromEntries(e.map((e) => [e.key, er(e)]));
}
function $n(e) {
	return e.kind !== "date-range";
}
function er(e) {
	if ($n(e)) return e.value;
}
function tr(e, t, n) {
	return $n(e) ? e.kind === "text" || e.kind === "lookup" || e.kind === "workload" ? {
		...e,
		value: String(t ?? ""),
		onChange: (e) => n(e)
	} : e.kind === "lookup-multi" ? {
		...e,
		value: Array.isArray(t) ? t.map(String) : [],
		onChange: (e) => n(e)
	} : e.kind === "multi" || e.kind === "tree" || e.kind === "nested-multi" ? {
		...e,
		value: or(t) ? t : {},
		onChange: (e) => n(e)
	} : e.kind === "select-multi" ? {
		...e,
		value: Array.isArray(t) ? t.map(String) : [],
		onChange: (e) => n(e)
	} : e.kind === "number" || e.kind === "duration" ? {
		...e,
		value: ar(t) ? t : {},
		onChange: (e) => n(e)
	} : e.kind === "enum" ? {
		...e,
		value: String(t ?? ""),
		onChange: (e) => n(e)
	} : e.kind === "tristate" ? {
		...e,
		value: t === void 0 ? void 0 : !!t,
		onChange: (e) => n(e)
	} : {
		...e,
		value: !!t,
		onChange: (e) => n(e)
	} : e;
}
function nr(e, t) {
	for (let n of e) {
		if (!$n(n)) continue;
		let e = Object.hasOwn(t, n.key) ? t[n.key] : er(n);
		ir(er(n), e) || rr(n, e);
	}
}
function rr(e, t) {
	$n(e) && (e.kind === "text" || e.kind === "lookup" || e.kind === "workload" || e.kind === "enum" ? e.onChange(String(t ?? "")) : e.kind === "lookup-multi" || e.kind === "select-multi" ? e.onChange(Array.isArray(t) ? t.map(String) : []) : e.kind === "number" || e.kind === "duration" ? Xn(e, ar(t) ? t : {}) : e.kind === "boolean" ? e.onChange(!!t) : e.kind === "tristate" ? e.onChange(t === void 0 ? void 0 : !!t) : e.onChange(or(t) ? t : {}));
}
function ir(e, t) {
	return JSON.stringify(e) === JSON.stringify(t);
}
function ar(e) {
	return typeof e == "object" && !!e && !Array.isArray(e);
}
function or(e) {
	return typeof e == "object" && !!e && !Array.isArray(e);
}
function sr(e, t) {
	if (e.length === 0) return 0;
	let n = 0, r = 0;
	for (let i of e) {
		let e = n + (r > 0 ? Xt : 0) + i;
		if (e > t) break;
		n = e, r += 1;
	}
	return r;
}
function cr(e) {
	return e.length === 0 ? 0 : e.reduce((e, t) => e + t, 0) + (e.length - 1) * Xt;
}
function lr(e) {
	return e.kind === "boolean" ? Math.max(88, e.label.length * 8 + 40) : e.kind === "multi" || e.kind === "tree" ? 176 : e.kind === "nested-multi" ? 136 : e.kind === "workload" ? 224 : e.kind === "number" || e.kind === "duration" ? 152 : Math.max(144, e.label.length * 8 + 96);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiDesktop.js
var ur = /* @__PURE__ */ e(n(), 1), Q = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "M208 42H48a22 22 0 0 0-22 22v112a22 22 0 0 0 22 22h74v20H96a6 6 0 0 0 0 12h64a6 6 0 0 0 0-12h-26v-20h74a22 22 0 0 0 22-22V64a22 22 0 0 0-22-22M48 54h160a10 10 0 0 1 10 10v82H38V64a10 10 0 0 1 10-10m160 132H48a10 10 0 0 1-10-10v-18h180v18a10 10 0 0 1-10 10"
	})
}), {
	__source: "ph:desktop-light",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "desktop",
	displayName: "UiDesktop"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "M208 40H48a24 24 0 0 0-24 24v112a24 24 0 0 0 24 24h72v16H96a8 8 0 0 0 0 16h64a8 8 0 0 0 0-16h-24v-16h72a24 24 0 0 0 24-24V64a24 24 0 0 0-24-24m0 144H48a8 8 0 0 1-8-8v-16h176v16a8 8 0 0 1-8 8"
	})
}), {
	__source: "ph:desktop-fill",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "desktop",
	displayName: "UiDesktopFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@tanstack/virtual-core/3.17.9/cd3cd936830b997d2409a8d899b2559c75039f014098d7aeaa698eec04423307/node_modules/@tanstack/virtual-core/dist/esm/lazy-measurements.js
function dr(e, t, n) {
	let r = Array(e);
	return new Proxy(r, { get(r, i, a) {
		if (typeof i == "string") {
			let a = i.charCodeAt(0);
			if (a >= 48 && a <= 57) {
				let a = +i;
				if (Number.isInteger(a) && a >= 0 && a < e) {
					let e = r[a];
					if (!e) {
						let i = t[a * 2];
						e = r[a] = {
							index: a,
							key: n(a),
							start: i,
							size: t[a * 2 + 1],
							end: i + t[a * 2 + 1],
							lane: 0
						};
					}
					return e;
				}
			}
			if (i === "length") return e;
		}
		return Reflect.get(r, i, a);
	} });
}
// ../../../../../.local/share/pnpm/store/v11/links/@tanstack/virtual-core/3.17.9/cd3cd936830b997d2409a8d899b2559c75039f014098d7aeaa698eec04423307/node_modules/@tanstack/virtual-core/dist/esm/utils.js
function fr(e, t, n) {
	let r = n.initialDeps ?? [], i, a = !0;
	function o() {
		let o = e();
		return (o.length !== r.length || o.some((e, t) => r[t] !== e)) && (r = o, i = t(...o), n?.onChange && !(a && n.skipInitialOnChange) && n.onChange(i), a = !1), i;
	}
	return o.updateDeps = (e) => {
		r = e;
	}, o;
}
function pr(e, t) {
	if (e === void 0) throw Error(`Unexpected undefined${t ? `: ${t}` : ""}`);
	return e;
}
var mr = (e, t) => Math.abs(e - t) < 1.01, hr = (e, t, n) => {
	let r;
	return Object.assign(function(...i) {
		e.clearTimeout(r), r = e.setTimeout(() => t.apply(this, i), n);
	}, { cancel: () => {
		e.clearTimeout(r);
	} });
}, gr, _r = () => {
	if (gr !== void 0) return gr;
	if (typeof navigator > "u") return gr = !1;
	if (/iP(hone|od|ad)/.test(navigator.userAgent)) return gr = !0;
	let e = navigator.maxTouchPoints;
	return gr = navigator.platform === "MacIntel" && e !== void 0 && e > 0;
}, vr = (e) => {
	let { offsetWidth: t, offsetHeight: n } = e;
	return {
		width: t,
		height: n
	};
}, yr = (e) => e, br = (e) => {
	let t = Math.max(e.startIndex - e.overscan, 0), n = Math.min(e.endIndex + e.overscan, e.count - 1) - t + 1, r = Array(n);
	for (let e = 0; e < n; e++) r[e] = t + e;
	return r;
}, xr = (e, t) => {
	let n = e.scrollElement;
	if (!n) return;
	let r = e.targetWindow;
	if (!r) return;
	let i = (e) => {
		let { width: n, height: r } = e;
		t({
			width: Math.round(n),
			height: Math.round(r)
		});
	};
	if (i(vr(n)), !r.ResizeObserver) return () => {};
	let a = new r.ResizeObserver((t) => {
		let r = () => {
			let e = t[0];
			if (e?.borderBoxSize) {
				let t = e.borderBoxSize[0];
				if (t) {
					i({
						width: t.inlineSize,
						height: t.blockSize
					});
					return;
				}
			}
			i(vr(n));
		};
		e.options.useAnimationFrameWithResizeObserver ? requestAnimationFrame(r) : r();
	});
	return a.observe(n, { box: "border-box" }), () => {
		a.unobserve(n);
	};
}, Sr = { passive: !0 }, Cr = typeof window > "u" || "onscrollend" in window, wr = (e, t, n) => {
	let r = e.scrollElement;
	if (!r) return;
	let i = e.targetWindow;
	if (!i) return;
	let a = e.options.useScrollendEvent && Cr, o = 0, s = a ? null : hr(i, () => t(o, !1), e.options.isScrollingResetDelay), c = (e) => () => {
		o = n(r), s?.(), t(o, e);
	}, l = c(!0), u = c(!1);
	return r.addEventListener("scroll", l, Sr), a && r.addEventListener("scrollend", u, Sr), () => {
		r.removeEventListener("scroll", l), a && r.removeEventListener("scrollend", u), s?.cancel();
	};
}, Tr = (e, t) => wr(e, t, (t) => {
	let { horizontal: n, isRtl: r } = e.options;
	return n ? t.scrollLeft * (r && -1 || 1) : t.scrollTop;
}), Er = (e, t, n) => {
	if (n.options.useCachedMeasurements) {
		let t = n.indexFromElement(e), r = n.options.getItemKey(t);
		return n.itemSizeCache.get(r) ?? n.options.estimateSize(t);
	}
	if (t?.borderBoxSize) {
		let e = t.borderBoxSize[0];
		if (e) return Math.round(e[n.options.horizontal ? "inlineSize" : "blockSize"]);
	}
	if (!t) {
		let t = n.indexFromElement(e), r = n.options.getItemKey(t), i = n.itemSizeCache.get(r);
		if (i !== void 0) return i;
	}
	return e[n.options.horizontal ? "offsetWidth" : "offsetHeight"];
}, Dr = (e, { adjustments: t = 0, behavior: n }, r) => {
	var i, a;
	(a = (i = r.scrollElement)?.scrollTo) == null || a.call(i, {
		[r.options.horizontal ? "left" : "top"]: e + t,
		behavior: n
	});
}, Or = class {
	constructor(e) {
		this.unsubs = [], this.scrollElement = null, this.targetWindow = null, this.isScrolling = !1, this.scrollState = null, this.measurementsCache = [], this._flatMeasurements = null, this.itemSizeCache = /* @__PURE__ */ new Map(), this.itemSizeCacheVersion = 0, this.laneAssignments = /* @__PURE__ */ new Map(), this.pendingMin = null, this.prevLanes = void 0, this.lanesChangedFlag = !1, this.lanesSettling = !1, this.pendingScrollAnchor = null, this.scrollRect = null, this.scrollOffset = null, this.scrollDirection = null, this.scrollAdjustments = 0, this._iosDeferredAdjustment = 0, this._iosTouching = !1, this._iosJustTouchEnded = !1, this._iosTouchEndTimerId = null, this._intendedScrollOffset = null, this._clampedAdjustment = null, this.elementsCache = /* @__PURE__ */ new Map(), this.now = () => {
			var e;
			return ((e = this.targetWindow?.performance)?.now)?.call(e) ?? Date.now();
		}, this.observer = /* @__PURE__ */ (() => {
			let e = null, t = () => e || (!this.targetWindow || !this.targetWindow.ResizeObserver ? null : e = new this.targetWindow.ResizeObserver((e) => {
				e.forEach((e) => {
					let t = () => {
						let t = e.target, n = this.indexFromElement(t);
						if (t.isConnected) this.isIndexInRange(n) && this.shouldMeasureDuringScroll(n) && this.resizeItem(n, this.options.measureElement(t, e, this));
						else {
							this.observer.unobserve(t);
							for (let [e, n] of this.elementsCache) if (n === t) {
								this.elementsCache.delete(e);
								break;
							}
						}
					};
					this.options.useAnimationFrameWithResizeObserver ? requestAnimationFrame(t) : t();
				});
			}));
			return {
				disconnect: () => {
					var n;
					(n = t()) == null || n.disconnect(), e = null;
				},
				observe: (e) => t()?.observe(e, { box: "border-box" }),
				unobserve: (e) => t()?.unobserve(e)
			};
		})(), this.range = null, this.setOptions = (e) => {
			let t = {
				debug: !1,
				initialOffset: 0,
				overscan: 1,
				paddingStart: 0,
				paddingEnd: 0,
				scrollPaddingStart: 0,
				scrollPaddingEnd: 0,
				horizontal: !1,
				getItemKey: yr,
				rangeExtractor: br,
				onChange: () => {},
				measureElement: Er,
				initialRect: {
					width: 0,
					height: 0
				},
				scrollMargin: 0,
				gap: 0,
				indexAttribute: "data-index",
				initialMeasurementsCache: [],
				lanes: 1,
				anchorTo: "start",
				followOnAppend: !1,
				scrollEndThreshold: 1,
				isScrollingResetDelay: 150,
				enabled: !0,
				isRtl: !1,
				useScrollendEvent: !1,
				useAnimationFrameWithResizeObserver: !1,
				laneAssignmentMode: "estimate",
				useCachedMeasurements: !1
			};
			for (let n in e) {
				let r = e[n];
				r !== void 0 && (t[n] = r);
			}
			let n = this.options, r = null, i = null, a = !1;
			if (n !== void 0 && n.enabled && t.enabled && t.anchorTo === "end" && this.scrollElement !== null) {
				let e = n.count, o = t.count, s = this.getMeasurements(), c = e > 0 ? s[0]?.key ?? n.getItemKey(0) : null, l = e > 0 ? s[e - 1]?.key ?? n.getItemKey(e - 1) : null;
				if (o !== e || e > 0 && o > 0 && (t.getItemKey(0) !== c || t.getItemKey(o - 1) !== l)) {
					a = !0;
					let c = e > 0 ? this.getVirtualItemForOffset(this.getScrollOffset()) ?? s[0] : null;
					c && (r = [c.key, this.getScrollOffset() - c.start]);
					let u = t.followOnAppend === !0 ? "auto" : t.followOnAppend || null;
					u && o > e && this.isAtEnd(n.scrollEndThreshold) && (e === 0 || t.getItemKey(o - 1) !== l) && (i = u);
				}
			}
			this.options = t, a && (this.pendingMin = 0, this.itemSizeCacheVersion++);
			let o = !1, s = 0;
			if (r && this.scrollOffset !== null) {
				let [e, t] = r, n = this.getMeasurements(), { count: i, getItemKey: a } = this.options, c = 0;
				for (; c < i && a(c) !== e;) c++;
				if (c < i) {
					let e = n[c];
					if (e) {
						let n = Math.max(0, e.start + t);
						n !== this.scrollOffset && (s = n - this.scrollOffset, this.scrollOffset = n, o = !0);
					}
				}
			}
			(o || i) && (this.pendingScrollAnchor = [
				o ? r[0] : null,
				o ? r[1] : 0,
				i,
				s
			]);
		}, this.notify = (e) => {
			var t, n;
			(n = (t = this.options).onChange) == null || n.call(t, this, e);
		}, this.maybeNotify = fr(() => (this.calculateRange(), [
			this.isScrolling,
			this.range ? this.range.startIndex : null,
			this.range ? this.range.endIndex : null
		]), (e) => {
			this.notify(e);
		}, {
			key: !1,
			debug: () => this.options.debug,
			initialDeps: [
				this.isScrolling,
				this.range ? this.range.startIndex : null,
				this.range ? this.range.endIndex : null
			]
		}), this.cleanup = () => {
			this.unsubs.filter(Boolean).forEach((e) => e()), this.unsubs = [], this.observer.disconnect(), this.rafId != null && this.targetWindow && (this.targetWindow.cancelAnimationFrame(this.rafId), this.rafId = null), this.scrollState = null, this.isScrolling = !1, this.scrollDirection = null, this._iosDeferredAdjustment = 0, this._iosTouching = !1, this._iosJustTouchEnded = !1, this._clampedAdjustment = null, this.scrollElement = null, this.targetWindow = null;
		}, this._didMount = () => () => {
			this.cleanup();
		}, this._willUpdate = () => {
			let e = this.options.enabled ? this.options.getScrollElement() : null;
			if (this.scrollElement !== e) {
				if (this.cleanup(), !e) {
					this.maybeNotify();
					return;
				}
				if (this.scrollElement = e, this.targetWindow = this.scrollElement && "ownerDocument" in this.scrollElement ? this.scrollElement.ownerDocument.defaultView : this.scrollElement?.window ?? null, this.elementsCache.forEach((e) => {
					this.observer.observe(e);
				}), this.unsubs.push(this.options.observeElementRect(this, (e) => {
					this.scrollRect = e, this.maybeNotify();
				})), this.unsubs.push(this.options.observeElementOffset(this, (e, t) => {
					if (t && this._intendedScrollOffset === null && e === this.scrollOffset) return;
					this._intendedScrollOffset !== null && Math.abs(e - this._intendedScrollOffset) < 1.5 && (e = this._intendedScrollOffset), this._intendedScrollOffset = null, this._clampedAdjustment !== null && Math.abs(e - this._clampedAdjustment.maxAtWrite) >= 1.5 && (this._clampedAdjustment = null), this.scrollAdjustments = 0;
					let n = this.getScrollOffset();
					this.scrollDirection = t ? n === e ? this.scrollDirection : n < e ? "forward" : "backward" : null, this.scrollOffset = e, this.isScrolling = t, this._flushIosDeferredIfReady(), this.scrollState && this.scheduleScrollReconcile(), this.maybeNotify();
				})), "addEventListener" in this.scrollElement) {
					let e = this.scrollElement, t = () => {
						this._iosTouching = !0, this._iosJustTouchEnded = !1, this._iosTouchEndTimerId !== null && this.targetWindow != null && (this.targetWindow.clearTimeout(this._iosTouchEndTimerId), this._iosTouchEndTimerId = null);
					}, n = () => {
						this._iosTouching = !1, _r() && this.targetWindow != null && (this._iosJustTouchEnded = !0, this._iosTouchEndTimerId = this.targetWindow.setTimeout(() => {
							this._iosJustTouchEnded = !1, this._iosTouchEndTimerId = null, this._flushIosDeferredIfReady();
						}, 150));
					};
					e.addEventListener("touchstart", t, Sr), e.addEventListener("touchend", n, Sr), this.unsubs.push(() => {
						e.removeEventListener("touchstart", t), e.removeEventListener("touchend", n), this._iosTouchEndTimerId !== null && this.targetWindow != null && (this.targetWindow.clearTimeout(this._iosTouchEndTimerId), this._iosTouchEndTimerId = null);
					});
				}
				this._scrollToOffset(this.getScrollOffset(), {
					adjustments: void 0,
					behavior: void 0
				});
			}
			let t = this.pendingScrollAnchor;
			if (this.pendingScrollAnchor = null, t && this.scrollElement && this.options.enabled) {
				let [e, n, r, i] = t;
				e !== null && !r && (_r() && (this.isScrolling || this._iosTouching || this._iosJustTouchEnded) ? i !== 0 && (this._iosDeferredAdjustment += i) : this._scrollToOffset(this.getScrollOffset(), {
					adjustments: void 0,
					behavior: void 0
				})), r && this.scrollToEnd({ behavior: r });
			}
			this._retryClampedAdjustment();
		}, this._retryClampedAdjustment = () => {
			if (this._clampedAdjustment === null || !this.scrollElement || !this.options.enabled) return;
			let { target: e, maxAtWrite: t } = this._clampedAdjustment, n = this.getMaxScrollOffset();
			n > t + .5 && (this._clampedAdjustment = e > n + .5 ? {
				target: e,
				maxAtWrite: n
			} : null, this._scrollToOffset(e, {
				adjustments: void 0,
				behavior: void 0
			}));
		}, this._flushIosDeferredIfReady = () => {
			if (this._iosDeferredAdjustment === 0 || this.isScrolling || this._iosTouching || this._iosJustTouchEnded) return;
			let e = this.getScrollOffset(), t = this.getMaxScrollOffset();
			if (e < 0 || e > t) return;
			if (this._iosDeferredAdjustment < 0 && e >= t - 1) {
				this._iosDeferredAdjustment = 0;
				return;
			}
			let n = this._iosDeferredAdjustment;
			this._iosDeferredAdjustment = 0, this._scrollToOffset(e, {
				adjustments: this.scrollAdjustments += n,
				behavior: void 0
			});
		}, this.rafId = null, this.getSize = () => this.options.enabled ? (this.scrollRect = this.scrollRect ?? this.options.initialRect, this.scrollRect[this.options.horizontal ? "width" : "height"]) : (this.scrollRect = null, 0), this.getScrollOffset = () => this.options.enabled ? (this.scrollOffset = this.scrollOffset ?? (typeof this.options.initialOffset == "function" ? this.options.initialOffset() : this.options.initialOffset), this.scrollOffset) : (this.scrollOffset = null, 0), this.getMeasurementOptions = fr(() => [
			this.options.count,
			this.options.paddingStart,
			this.options.scrollMargin,
			this.options.getItemKey,
			this.options.enabled,
			this.options.lanes,
			this.options.laneAssignmentMode,
			this.options.gap
		], (e, t, n, r, i, a, o, s) => (this.prevLanes !== void 0 && this.prevLanes !== a && (this.lanesChangedFlag = !0), this.prevLanes = a, this.pendingMin = null, {
			count: e,
			paddingStart: t,
			scrollMargin: n,
			getItemKey: r,
			enabled: i,
			lanes: a,
			laneAssignmentMode: o,
			gap: s
		}), { key: !1 }), this.isIndexInRange = (e) => e >= 0 && e < this.options.count, this.getMeasurements = fr(() => [this.getMeasurementOptions(), this.itemSizeCacheVersion], ({ count: e, paddingStart: t, scrollMargin: n, getItemKey: r, enabled: i, lanes: a, laneAssignmentMode: o, gap: s }, c) => {
			let l = this.itemSizeCache;
			if (!i) return this.measurementsCache = [], this.itemSizeCache.clear(), this.laneAssignments.clear(), [];
			if (this.laneAssignments.size > e) for (let t of this.laneAssignments.keys()) t >= e && this.laneAssignments.delete(t);
			this.lanesChangedFlag && (this.lanesChangedFlag = !1, this.lanesSettling = !0, this.measurementsCache = [], this.itemSizeCache.clear(), this.laneAssignments.clear(), this.pendingMin = null), this.measurementsCache.length === 0 && !this.lanesSettling && (this.measurementsCache = this.options.initialMeasurementsCache, this.measurementsCache.forEach((e) => {
				this.itemSizeCache.set(e.key, e.size);
			}));
			let u = this.lanesSettling ? 0 : this.pendingMin ?? 0;
			if (this.pendingMin = null, this.lanesSettling && this.measurementsCache.length === e && (this.lanesSettling = !1), a === 1) {
				let i = e * 2, a = this._flatMeasurements;
				if (!a || a.length < i) {
					let e = new Float64Array(i);
					a && u > 0 && e.set(a.subarray(0, u * 2)), a = e, this._flatMeasurements = a;
				}
				let o;
				if (u === 0) o = t + n;
				else {
					let e = u - 1;
					o = a[e * 2] + a[e * 2 + 1] + s;
				}
				for (let t = u; t < e; t++) {
					let e = r(t), n = l.get(e), i = typeof n == "number" ? n : this.options.estimateSize(t);
					a[t * 2] = o, a[t * 2 + 1] = i, o += i + s;
				}
				let c = dr(e, a, r);
				return this.measurementsCache = c, c;
			}
			let d = this.measurementsCache.slice(0, u), f = Array(a).fill(void 0), p = new Float64Array(a), m = 0;
			for (let e = 0; e < u; e++) {
				let t = d[e];
				t && (f[t.lane] === void 0 && m++, f[t.lane] = e, p[t.lane] = t.end);
			}
			for (let i = u; i < e; i++) {
				let e = r(i), c = this.laneAssignments.get(i), u, h, g = o === "estimate" || l.has(e);
				if (c !== void 0 && this.options.lanes > 1) {
					u = c;
					let e = f[u], r = e === void 0 ? void 0 : d[e];
					h = r ? r.end + s : t + n;
				} else if (m === a) {
					let e = 0, t = p[0], n = f[0];
					for (let r = 1; r < a; r++) {
						let i = p[r];
						(i < t || i === t && f[r] < n) && (e = r, t = i, n = f[r]);
					}
					u = e, h = t + s, g && this.laneAssignments.set(i, u);
				} else u = i % this.options.lanes, h = t + n, g && this.laneAssignments.set(i, u);
				let _ = l.get(e), v = typeof _ == "number" ? _ : this.options.estimateSize(i), y = h + v;
				d[i] = {
					index: i,
					start: h,
					size: v,
					end: y,
					key: e,
					lane: u
				}, f[u] === void 0 && m++, f[u] = i, p[u] = y;
			}
			return this.measurementsCache = d, d;
		}, {
			key: !1,
			debug: () => this.options.debug
		}), this.calculateRange = fr(() => [
			this.getMeasurements(),
			this.getSize(),
			this.getScrollOffset(),
			this.options.lanes
		], (e, t, n, r) => e.length === 0 || t === 0 ? (this.range = null, null) : (this.range = jr(e, t, n, r, r === 1 && this._flatMeasurements != null ? this._flatMeasurements : null), this.range), {
			key: !1,
			debug: () => this.options.debug
		}), this.getVirtualIndexes = fr(() => {
			let e = null, t = null, n = this.calculateRange();
			return n && (e = n.startIndex, t = n.endIndex), this.maybeNotify.updateDeps([
				this.isScrolling,
				e,
				t
			]), [
				this.options.rangeExtractor,
				this.options.overscan,
				this.options.count,
				e,
				t
			];
		}, (e, t, n, r, i) => r === null || i === null ? [] : e({
			startIndex: r,
			endIndex: i,
			overscan: t,
			count: n
		}), {
			key: !1,
			debug: () => this.options.debug
		}), this.indexFromElement = (e) => {
			let t = this.options.indexAttribute, n = e.getAttribute(t);
			return n ? parseInt(n, 10) : (console.warn(`Missing attribute name '${t}={index}' on measured element.`), -1);
		}, this.shouldMeasureDuringScroll = (e) => {
			if (!this.scrollState || this.scrollState.behavior !== "smooth") return !0;
			let t = this.scrollState.index ?? this.getVirtualItemForOffset(this.scrollState.lastTargetOffset)?.index;
			if (t !== void 0 && this.range) {
				let n = Math.max(this.options.overscan, Math.ceil((this.range.endIndex - this.range.startIndex) / 2)), r = Math.max(0, t - n), i = Math.min(this.options.count - 1, t + n);
				return e >= r && e <= i;
			}
			return !0;
		}, this.measureElement = (e) => {
			if (!e) {
				this.elementsCache.forEach((e, t) => {
					e.isConnected || (this.observer.unobserve(e), this.elementsCache.delete(t));
				});
				return;
			}
			let t = this.indexFromElement(e);
			if (!this.isIndexInRange(t)) return;
			let n = this.options.getItemKey(t), r = this.elementsCache.get(n);
			r !== e && (r && this.observer.unobserve(r), this.observer.observe(e), this.elementsCache.set(n, e)), (!this.isScrolling || this.scrollState) && this.shouldMeasureDuringScroll(t) && this.resizeItem(t, this.options.measureElement(e, void 0, this));
		}, this.resizeItem = (e, t) => {
			if (!this.isIndexInRange(e)) return;
			let n, r, i, a = this._flatMeasurements;
			if (this.options.lanes === 1 && a !== null) i = this.options.getItemKey(e), r = a[e * 2], n = a[e * 2 + 1];
			else {
				let t = this.measurementsCache[e];
				if (!t) return;
				i = t.key, r = t.start, n = t.size;
			}
			let o = this.itemSizeCache.get(i) ?? n, s = t - o;
			if (s !== 0) {
				let a = this.options.anchorTo === "end" && this.scrollState?.behavior !== "smooth" && this.getVirtualDistanceFromEnd() <= this.options.scrollEndThreshold, c = a ? this.getTotalSize() : 0, l = this.getScrollOffset() + this.scrollAdjustments, u = this.itemSizeCache.has(i) ? r + o <= l && this.scrollDirection !== "backward" : r < l, d = this.scrollState?.behavior !== "smooth" && (this.shouldAdjustScrollPositionOnItemSizeChange === void 0 ? u : this.shouldAdjustScrollPositionOnItemSizeChange(this.measurementsCache[e] ?? {
					index: e,
					key: i,
					start: r,
					size: n,
					end: r + n,
					lane: 0
				}, s, this));
				(this.pendingMin === null || e < this.pendingMin) && (this.pendingMin = e), this.itemSizeCache.set(i, t), this.itemSizeCacheVersion++;
				let f = !1;
				a ? f = this.applyScrollAdjustment(this.getTotalSize() - c) : d && (f = this.applyScrollAdjustment(s)), this.notify(f), this._retryClampedAdjustment();
			}
		}, this.getVirtualItems = fr(() => [this.getVirtualIndexes(), this.getMeasurements()], (e, t) => {
			let n = [];
			for (let r = 0, i = e.length; r < i; r++) {
				let i = t[e[r]];
				n.push(i);
			}
			return n;
		}, {
			key: !1,
			debug: () => this.options.debug
		}), this.getVirtualItemForOffset = (e) => {
			let t = this.getMeasurements();
			if (t.length === 0) return;
			let n = this._flatMeasurements, r = this.options.lanes === 1 && n != null;
			return pr(t[kr(0, t.length - 1, r ? (e) => n[e * 2] : (e) => pr(t[e]).start, e)]);
		}, this.getMaxScrollOffset = () => {
			if (!this.scrollElement) return 0;
			if ("scrollHeight" in this.scrollElement) return this.options.horizontal ? this.scrollElement.scrollWidth - this.scrollElement.clientWidth : this.scrollElement.scrollHeight - this.scrollElement.clientHeight;
			{
				let e = this.scrollElement.document.documentElement;
				return this.options.horizontal ? e.scrollWidth - this.scrollElement.innerWidth : e.scrollHeight - this.scrollElement.innerHeight;
			}
		}, this.getVirtualDistanceFromEnd = () => Math.max(this.getTotalSize() - this.getSize() - this.getScrollOffset(), 0), this.getDistanceFromEnd = () => Math.max(this.getMaxScrollOffset() - this.getScrollOffset(), 0), this.isAtEnd = (e = this.options.scrollEndThreshold) => this.getDistanceFromEnd() <= e, this.getOffsetForAlignment = (e, t, n = 0) => {
			if (!this.scrollElement) return 0;
			let r = this.getSize(), i = this.getScrollOffset();
			t === "auto" && (t = e >= i + r ? "end" : "start"), t === "center" ? e += (n - r) / 2 : t === "end" && (e -= r);
			let a = this.getMaxScrollOffset();
			return Math.max(Math.min(a, e), 0);
		}, this.getOffsetForIndex = (e, t = "auto") => {
			e = Math.max(0, Math.min(e, this.options.count - 1));
			let n = this.getSize(), r = this.getScrollOffset(), i = this.measurementsCache[e];
			if (!i) return;
			if (t === "auto") {
				if (i.end >= r + n - this.options.scrollPaddingEnd) t = "end";
				else if (i.start <= r + this.options.scrollPaddingStart) t = "start";
				else return [r, t];
			}
			if (t === "end" && e === this.options.count - 1) return [this.getMaxScrollOffset(), t];
			let a = t === "end" ? i.end + this.options.scrollPaddingEnd : i.start - this.options.scrollPaddingStart;
			return [this.getOffsetForAlignment(a, t, i.size), t];
		}, this.scrollToOffset = (e, { align: t = "start", behavior: n = "auto" } = {}) => {
			this._iosDeferredAdjustment = 0;
			let r = this.getOffsetForAlignment(e, t), i = this.now();
			this.scrollState = {
				index: null,
				align: t,
				behavior: n,
				startedAt: i,
				lastTargetOffset: r,
				stableFrames: 0
			}, this._scrollToOffset(r, {
				adjustments: void 0,
				behavior: n
			}), this.scheduleScrollReconcile();
		}, this.scrollToIndex = (e, { align: t = "auto", behavior: n = "auto" } = {}) => {
			this._iosDeferredAdjustment = 0, e = Math.max(0, Math.min(e, this.options.count - 1));
			let r = this.getOffsetForIndex(e, t);
			if (!r) return;
			let [i, a] = r, o = this.now();
			this.scrollState = {
				index: e,
				align: a,
				behavior: n,
				startedAt: o,
				lastTargetOffset: i,
				stableFrames: 0
			}, this._scrollToOffset(i, {
				adjustments: void 0,
				behavior: n
			}), this.scheduleScrollReconcile();
		}, this.scrollBy = (e, { behavior: t = "auto" } = {}) => {
			let n = this.getScrollOffset() + e, r = this.now();
			this.scrollState = {
				index: null,
				align: "start",
				behavior: t,
				startedAt: r,
				lastTargetOffset: n,
				stableFrames: 0
			}, this._scrollToOffset(n, {
				adjustments: void 0,
				behavior: t
			}), this.scheduleScrollReconcile();
		}, this.scrollToEnd = ({ behavior: e = "auto" } = {}) => {
			this.options.count > 0 ? this.scrollToIndex(this.options.count - 1, {
				align: "end",
				behavior: e
			}) : this.scrollToOffset(Math.max(this.getTotalSize() - this.getSize(), 0), { behavior: e });
		}, this.getTotalSize = () => {
			let e = this.getMeasurements(), t;
			if (e.length === 0) t = this.options.paddingStart;
			else if (this.options.lanes === 1) {
				let n = e.length - 1, r = this._flatMeasurements;
				t = r == null ? e[n]?.end ?? 0 : r[n * 2] + r[n * 2 + 1];
			} else {
				let n = Array(this.options.lanes).fill(null), r = e.length - 1;
				for (; r >= 0 && n.some((e) => e === null);) {
					let t = e[r];
					n[t.lane] === null && (n[t.lane] = t.end), r--;
				}
				t = Math.max(...n.filter((e) => e !== null));
			}
			return Math.max(t - this.options.scrollMargin + this.options.paddingEnd, 0);
		}, this.takeSnapshot = () => {
			let e = [];
			if (this.itemSizeCache.size === 0) return e;
			let t = this.getMeasurements();
			for (let n of t) n && this.itemSizeCache.has(n.key) && e.push({
				index: n.index,
				key: n.key,
				start: n.start,
				size: n.size,
				end: n.end,
				lane: n.lane
			});
			return e;
		}, this._scrollToOffset = (e, { adjustments: t, behavior: n }) => {
			this._intendedScrollOffset = e + (t ?? 0), this.options.scrollToFn(e, {
				behavior: n,
				adjustments: t
			}, this);
		}, this.measure = () => {
			this.pendingMin = null, this.itemSizeCache.clear(), this.laneAssignments.clear(), this.itemSizeCacheVersion++, this.notify(!1);
		}, this.setOptions(e);
	}
	applyScrollAdjustment(e, t) {
		if (e === 0) return !1;
		if (_r() && (this.isScrolling || this._iosTouching || this._iosJustTouchEnded)) return this._iosDeferredAdjustment += e, !1;
		{
			let n = this.getScrollOffset() + this.scrollAdjustments + e, r = this.scrollElement, i = r !== null && ("scrollHeight" in r || "document" in r) ? this.getMaxScrollOffset() : null;
			return this._clampedAdjustment = i !== null && n > i + .5 ? {
				target: n,
				maxAtWrite: i
			} : null, this._scrollToOffset(this.getScrollOffset(), {
				adjustments: this.scrollAdjustments += e,
				behavior: t
			}), this.scrollOffset !== null && (this.scrollOffset += this.scrollAdjustments, this.scrollOffset < 0 && (this.scrollOffset = 0), this.scrollAdjustments = 0), !0;
		}
	}
	scheduleScrollReconcile() {
		this.targetWindow ? this.rafId ??= this.targetWindow.requestAnimationFrame(() => {
			this.rafId = null, this.reconcileScroll();
		}) : this.scrollState = null;
	}
	reconcileScroll() {
		if (!this.scrollState || !this.scrollElement) return;
		if (this.now() - this.scrollState.startedAt > 5e3) {
			this.scrollState = null;
			return;
		}
		let e = this.scrollState.index == null ? void 0 : this.getOffsetForIndex(this.scrollState.index, this.scrollState.align), t = e ? e[0] : this.scrollState.lastTargetOffset, n = t !== this.scrollState.lastTargetOffset;
		if (!n && mr(t, this.getScrollOffset())) {
			if (this.scrollState.stableFrames++, this.scrollState.stableFrames >= 1) {
				this.getScrollOffset() !== t && this._scrollToOffset(t, {
					adjustments: void 0,
					behavior: "auto"
				}), this.scrollState = null;
				return;
			}
		} else if (this.scrollState.stableFrames = 0, n) {
			let e = this.getSize() || 600, n = Math.abs(t - this.getScrollOffset()), r = this.scrollState.behavior === "smooth" && n > e;
			this.scrollState.lastTargetOffset = t, r || (this.scrollState.behavior = "auto"), this._scrollToOffset(t, {
				adjustments: void 0,
				behavior: r ? "smooth" : "auto"
			});
		}
		this.scheduleScrollReconcile();
	}
}, kr = (e, t, n, r) => {
	for (; e <= t;) {
		let i = (e + t) / 2 | 0, a = n(i);
		if (a < r) e = i + 1;
		else if (a > r) t = i - 1;
		else return i;
	}
	return e > 0 ? e - 1 : 0;
};
function Ar(e, t, n) {
	let r = 0;
	for (; r <= t;) {
		let i = (r + t) / 2 | 0, a = e[i * 2];
		if (a < n) r = i + 1;
		else if (a > n) t = i - 1;
		else return i;
	}
	return r > 0 ? r - 1 : 0;
}
function jr(e, t, n, r, i) {
	let a = e.length - 1;
	if (e.length <= r) return {
		startIndex: 0,
		endIndex: a
	};
	if (r === 1 && i !== null) {
		let e = Ar(i, a, n), r = e, o = n + t;
		for (; r < a && i[r * 2] + i[r * 2 + 1] < o;) r++;
		return {
			startIndex: e,
			endIndex: r
		};
	}
	let o = kr(0, a, (t) => e[t].start, n), s = o;
	if (r === 1) for (; s < a && e[s].end < n + t;) s++;
	else if (r > 1) {
		let i = Array(r).fill(0);
		for (; s < a && i.some((e) => e < n + t);) {
			let t = e[s];
			i[t.lane] = t.end, s++;
		}
		let c = Array(r).fill(n + t);
		for (; o >= 0 && c.some((e) => e >= n);) {
			let t = e[o];
			c[t.lane] = t.start, o--;
		}
		o = Math.max(0, o - o % r), s = Math.min(a, s + (r - 1 - s % r));
	}
	return {
		startIndex: o,
		endIndex: s
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@tanstack/react-virtual/3.14.11/0a2399178479df7bd29d8e6a75a31cce51312e6b1babbdda0142f65a0bd45c94/node_modules/@tanstack/react-virtual/dist/esm/index.js
var Mr = typeof document < "u" ? L.useLayoutEffect : L.useEffect;
function Nr({ useFlushSync: e = !0, directDomUpdates: t = !1, directDomUpdatesMode: n = "transform", ...r }) {
	let i = L.useReducer((e) => e + 1, 0)[1], a = L.useRef({
		enabled: t,
		mode: n,
		container: null,
		lastSize: null,
		lastPositions: /* @__PURE__ */ new WeakMap(),
		prevRange: null
	});
	a.current.enabled = t, a.current.mode = n;
	let o = (e) => {
		let t = a.current;
		if (!t.enabled || !t.container) return;
		let n = e.getTotalSize();
		if (n !== t.lastSize) {
			t.lastSize = n;
			let r = e.options.horizontal ? "width" : "height";
			t.container.style[r] = `${n}px`;
		}
	}, s = (e) => {
		let t = a.current;
		if (!t.enabled || !t.container) return;
		o(e);
		let n = !!e.options.horizontal, r = t.mode === "transform", i = n ? "left" : "top", s = e.options.scrollMargin, c = e.getVirtualItems();
		for (let a of c) {
			let o = a.start - s, c = e.elementsCache.get(a.key);
			c && t.lastPositions.get(c) !== o && (t.lastPositions.set(c, o), r ? c.style.transform = n ? `translate3d(${o}px, 0, 0)` : `translate3d(0, ${o}px, 0)` : c.style[i] = `${o}px`);
		}
	}, c = {
		...r,
		onChange: (t, n) => {
			var o;
			let c = a.current, l = !0;
			if (c.enabled) {
				s(t);
				let e = t.range, n = c.prevRange;
				l = !n || n.isScrolling !== t.isScrolling || n.startIndex !== e?.startIndex || n.endIndex !== e?.endIndex, l && (c.prevRange = e ? {
					startIndex: e.startIndex,
					endIndex: e.endIndex,
					isScrolling: t.isScrolling
				} : null);
			}
			l && (e && n ? (0, ur.flushSync)(i) : i()), (o = r.onChange) == null || o.call(r, t, n);
		}
	}, [l] = L.useState(() => {
		let e = new Or(c);
		return Object.assign(e, { containerRef: (t) => {
			let n = a.current;
			if (n.container = t, n.lastSize = null, t && n.enabled) {
				let r = e.getTotalSize();
				n.lastSize = r;
				let i = e.options.horizontal ? "width" : "height";
				t.style[i] = `${r}px`;
			}
		} });
	});
	return l.setOptions(c), Mr(() => l._didMount(), []), Mr(() => (o(l), l._willUpdate())), Mr(() => {
		s(l);
	}), l;
}
function Pr(e) {
	return Nr({
		observeElementRect: xr,
		observeElementOffset: Tr,
		scrollToFn: Dr,
		...e
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiEllipsis.js
var Fr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "M138 128a10 10 0 1 1-10-10a10 10 0 0 1 10 10m-78-10a10 10 0 1 0 10 10a10 10 0 0 0-10-10m136 0a10 10 0 1 0 10 10a10 10 0 0 0-10-10"
	})
}), {
	__source: "ph:dots-three-light",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "ellipsis",
	displayName: "UiEllipsis"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "M224 80H32a16 16 0 0 0-16 16v64a16 16 0 0 0 16 16h192a16 16 0 0 0 16-16V96a16 16 0 0 0-16-16M60 140a12 12 0 1 1 12-12a12 12 0 0 1-12 12m68 0a12 12 0 1 1 12-12a12 12 0 0 1-12 12m68 0a12 12 0 1 1 12-12a12 12 0 0 1-12 12"
	})
}), {
	__source: "ph:dots-three-fill",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "ellipsis",
	displayName: "UiEllipsisFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiZoomIn.js
var Ir = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "M150 112a6 6 0 0 1-6 6h-26v26a6 6 0 0 1-12 0v-26H80a6 6 0 0 1 0-12h26V80a6 6 0 0 1 12 0v26h26a6 6 0 0 1 6 6m78.24 116.24a6 6 0 0 1-8.48 0l-51.38-51.38a86.15 86.15 0 1 1 8.48-8.48l51.38 51.38a6 6 0 0 1 0 8.48M112 186a74 74 0 1 0-74-74a74.09 74.09 0 0 0 74 74"
	})
}), {
	__source: "ph:magnifying-glass-plus-light",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "zoom-in",
	displayName: "UiZoomIn"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "m229.66 218.34l-50.06-50.06a88.21 88.21 0 1 0-11.32 11.31l50.06 50.07a8 8 0 0 0 11.32-11.32M144 120h-24v24a8 8 0 0 1-16 0v-24H80a8 8 0 0 1 0-16h24V80a8 8 0 0 1 16 0v24h24a8 8 0 0 1 0 16"
	})
}), {
	__source: "ph:magnifying-glass-plus-fill",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "zoom-in",
	displayName: "UiZoomInFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiZoomOut.js
var Lr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "M150 112a6 6 0 0 1-6 6H80a6 6 0 0 1 0-12h64a6 6 0 0 1 6 6m78.24 116.24a6 6 0 0 1-8.48 0l-51.38-51.38a86.15 86.15 0 1 1 8.48-8.48l51.38 51.38a6 6 0 0 1 0 8.48M112 186a74 74 0 1 0-74-74a74.09 74.09 0 0 0 74 74"
	})
}), {
	__source: "ph:magnifying-glass-minus-light",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "zoom-out",
	displayName: "UiZoomOut"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "m229.66 218.34l-50.06-50.06a88.21 88.21 0 1 0-11.32 11.31l50.06 50.07a8 8 0 0 0 11.32-11.32M144 120H80a8 8 0 0 1 0-16h64a8 8 0 0 1 0 16"
	})
}), {
	__source: "ph:magnifying-glass-minus-fill",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "zoom-out",
	displayName: "UiZoomOutFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiResizeVertical.js
var Rr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "M222 128a6 6 0 0 1-6 6H40a6 6 0 0 1 0-12h176a6 6 0 0 1 6 6m-98.24-27.76a6 6 0 0 0 8.48 0l32-32a6 6 0 0 0-8.48-8.48L134 81.51V16a6 6 0 0 0-12 0v65.51l-21.76-21.75a6 6 0 0 0-8.48 8.48Zm8.48 55.52a6 6 0 0 0-8.48 0l-32 32a6 6 0 0 0 8.48 8.48L122 174.49V240a6 6 0 0 0 12 0v-65.51l21.76 21.75a6 6 0 0 0 8.48-8.48Z"
	})
}), {
	__source: "ph:arrows-in-line-vertical-light",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "resize-vertical",
	displayName: "UiResizeVertical"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "M90.34 69.66A8 8 0 0 1 96 56h24V16a8 8 0 0 1 16 0v40h24a8 8 0 0 1 5.66 13.66l-32 32a8 8 0 0 1-11.32 0Zm43.32 84.68a8 8 0 0 0-11.32 0l-32 32A8 8 0 0 0 96 200h24v40a8 8 0 0 0 16 0v-40h24a8 8 0 0 0 5.66-13.66ZM216 120H40a8 8 0 0 0 0 16h176a8 8 0 0 0 0-16"
	})
}), {
	__source: "ph:arrows-in-line-vertical-fill",
	__viewBox: "0 0 256 256",
	__group: "ui-controls",
	__consumerName: "resize-vertical",
	displayName: "UiResizeVerticalFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiArrowUp.js
var zr = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "M204.24 116.24a6 6 0 0 1-8.48 0L134 54.49V216a6 6 0 0 1-12 0V54.49l-61.76 61.75a6 6 0 0 1-8.48-8.48l72-72a6 6 0 0 1 8.48 0l72 72a6 6 0 0 1 0 8.48"
	})
}), {
	__source: "ph:arrow-up-light",
	__viewBox: "0 0 256 256",
	__group: "navigation",
	__consumerName: "arrow-up",
	displayName: "UiArrowUp"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "M207.39 115.06A8 8 0 0 1 200 120h-64v96a8 8 0 0 1-16 0v-96H56a8 8 0 0 1-5.66-13.66l72-72a8 8 0 0 1 11.32 0l72 72a8 8 0 0 1 1.73 8.72"
	})
}), {
	__source: "ph:arrow-up-fill",
	__viewBox: "0 0 256 256",
	__group: "navigation",
	__consumerName: "arrow-up",
	displayName: "UiArrowUpFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiArrowDown.js
var Br = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "m204.24 148.24l-72 72a6 6 0 0 1-8.48 0l-72-72a6 6 0 0 1 8.48-8.48L122 201.51V40a6 6 0 0 1 12 0v161.51l61.76-61.75a6 6 0 0 1 8.48 8.48"
	})
}), {
	__source: "ph:arrow-down-light",
	__viewBox: "0 0 256 256",
	__group: "navigation",
	__consumerName: "arrow-down",
	displayName: "UiArrowDown"
});
Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, I.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 256 256",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, I.jsx)("path", {
		fill: "currentColor",
		d: "m205.66 149.66l-72 72a8 8 0 0 1-11.32 0l-72-72A8 8 0 0 1 56 136h64V40a8 8 0 0 1 16 0v96h64a8 8 0 0 1 5.66 13.66"
	})
}), {
	__source: "ph:arrow-down-fill",
	__viewBox: "0 0 256 256",
	__group: "navigation",
	__consumerName: "arrow-down",
	displayName: "UiArrowDownFilled"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/data-table-utils.js
function Vr(e, t) {
	return t.split(".").reduce((e, t) => {
		if (e && typeof e == "object") return e[t];
	}, e);
}
function Hr(e) {
	if (Array.isArray(e)) return e.flatMap((e) => Hr(e)).filter(Boolean);
	if (e == null) return [];
	if (typeof e == "object") return [JSON.stringify(e)];
	let t = String(e).trim();
	return t ? [t] : [];
}
function Ur(e, t) {
	return t.accessor ? t.accessor(e) : Vr(e, t.key);
}
function Wr(e, t) {
	let n = Ur(e, t);
	return t.filterValue ? t.filterValue(n, e) : n;
}
function Gr(e, t) {
	return Hr(Wr(e, t));
}
function Kr(e) {
	return e.replace(/([a-z])([A-Z])/g, "$1 $2").replace(/[_-]/g, " ").replace(/\b\w/g, (e) => e.toUpperCase()).trim();
}
function $(e) {
	return typeof e.label == "string" ? e.label : Kr(e.key.split(".").at(-1) ?? e.key);
}
function qr(e) {
	return e.hideable !== !1;
}
function Jr(e, t) {
	if (e.length === 0) return [];
	let n = t?.literalKeys ?? !1, r = /* @__PURE__ */ new Set();
	for (let t of e.slice(0, 20)) Object.keys(t).filter((e) => !e.startsWith("_")).forEach((e) => r.add(e));
	return Array.from(r).map((e, t) => ({
		key: e || `__col_${t}`,
		label: e ? Kr(e) : "(no column name)",
		sortable: !0,
		filterable: !0,
		...n ? { accessor: (t) => t[e] } : {}
	}));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/data-table-server-filters.js
function Yr(e) {
	if (e.autoFilter && e.manualFilter) throw Error("DataTable: autoFilter generates filters that narrow rows locally, which manualFilter then suppresses — the controls would render and do nothing. Pass externalFilters instead.");
	if (e.manualFilter && e.showGlobalFilter && !e.globalFilterControlled && !e.hasExternalSearch) throw Error("DataTable: manualFilter suppresses the built-in search's row narrowing, so showGlobalFilter needs globalFilter/onGlobalFilterChange or externalSearch to reach the source.");
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/use-infinite-rows.js
function Xr(e, t) {
	let n = (0, L.useRef)(e);
	n.current = e;
	let r = (0, L.useRef)(!1), i = e?.loading ?? !1;
	return (0, L.useEffect)(() => {
		r.current = !1;
	}, [i, t]), (0, L.useCallback)(() => {
		let e = n.current;
		e && !e.loading && e.hasMore && !r.current && (r.current = !0, e.onLoadMore());
	}, []);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/use-data-table-virtual.js
var Zr = 8, Qr = 40;
function $r(e) {
	if (!e) return null;
	let t = typeof e == "object" ? e : {};
	return {
		overscan: t.overscan ?? Zr,
		estimateRowHeight: t.estimateRowHeight ?? Qr
	};
}
function ei(e, t, n) {
	let r = e[0], i = e[e.length - 1];
	return !r || !i ? {
		top: 0,
		bottom: 0
	} : {
		top: Math.max(0, r.start - n),
		bottom: Math.max(0, t - (i.end - n))
	};
}
function ti({ count: e, options: t, getItemKey: n }) {
	let [r, i] = (0, L.useState)(null), [a, o] = (0, L.useState)(null), [s, c] = (0, L.useState)(0);
	(0, L.useEffect)(() => {
		if (!t || !a) return;
		let e = () => c(a.offsetTop);
		if (e(), typeof ResizeObserver > "u") return;
		let n = new ResizeObserver(e);
		return a.parentElement && n.observe(a.parentElement), () => n.disconnect();
	}, [t, a]);
	let l = (0, L.useCallback)(() => t?.estimateRowHeight ?? Qr, [t?.estimateRowHeight]), u = Pr({
		count: t ? e : 0,
		getScrollElement: () => r,
		estimateSize: l,
		overscan: t?.overscan ?? Zr,
		getItemKey: n,
		scrollMargin: s
	}), d = t ? u.getVirtualItems() : [], f = (0, L.useMemo)(() => ei(d, u.getTotalSize(), s), [d, s]);
	return {
		enabled: !!t,
		setScrollEl: i,
		setTbodyEl: o,
		virtualizer: u,
		virtualItems: d,
		spacers: f
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/DataTableMenuSections.js
var ni = [
	{
		value: "compact",
		icon: E,
		label: "Compact"
	},
	{
		value: "comfortable",
		icon: v,
		label: "Comfortable"
	},
	{
		value: "spacious",
		icon: ye,
		label: "Spacious"
	}
];
function ri(e) {
	let t = [];
	for (let n of e) {
		let e = n.section ?? "Download", r = t.find((t) => t.section === e);
		r || (r = {
			section: e,
			actions: []
		}, t.push(r)), r.actions.push(n);
	}
	return t;
}
function ii({ actions: e, separated: t, onClose: n, size: r = "menu" }) {
	let i = ri(e), [a, o] = (0, L.useState)(null);
	return /* @__PURE__ */ (0, I.jsx)(I.Fragment, { children: i.map((e, i) => /* @__PURE__ */ (0, I.jsxs)("div", {
		className: f((t || i > 0) && "mt-1 border-t border-border pt-1"),
		children: [e.section && /* @__PURE__ */ (0, I.jsx)("div", {
			className: "px-2 py-1.5 text-xs font-medium text-muted-foreground",
			children: e.section
		}), e.actions.map((e) => /* @__PURE__ */ (0, I.jsx)(ai, {
			action: e,
			submenu: a?.id === e.id ? a : null,
			onOpenSubmenu: o,
			onClose: n,
			size: r
		}, e.id))]
	}, e.section)) });
}
function ai({ action: e, submenu: t, onOpenSubmenu: n, onClose: r, size: i }) {
	let a = !!e.description, o = e.children ?? [], s = o.length > 0, c = (t) => {
		let r = t.getBoundingClientRect(), i = r.right + 224 > window.innerWidth ? r.left - 224 : r.right;
		n({
			id: e.id,
			x: i,
			y: r.top
		});
	};
	return /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [/* @__PURE__ */ (0, I.jsxs)("button", {
		type: "button",
		role: "menuitem",
		"aria-haspopup": s ? "menu" : void 0,
		"aria-expanded": s ? t != null : void 0,
		disabled: e.disabled,
		className: f("flex w-full gap-2 rounded-md px-2 py-1.5 text-left text-sm transition-colors hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:outline-none", a ? "items-start" : "items-center", i === "sheet" && "min-h-10 py-2 text-sm", e.disabled && "cursor-not-allowed opacity-50", t && "bg-accent text-accent-foreground"),
		onClick: (i) => {
			e.disabled || (s ? t ? n(null) : c(i.currentTarget) : (e.onSelect(), r()));
		},
		children: [
			e.icon && /* @__PURE__ */ (0, I.jsx)(l, {
				icon: e.icon,
				className: f("shrink-0 text-sm", a && "mt-0.5", e.iconClassName ?? "text-muted-foreground")
			}),
			/* @__PURE__ */ (0, I.jsxs)("span", {
				className: "min-w-0 flex-1",
				children: [/* @__PURE__ */ (0, I.jsx)("span", {
					className: f(a && "font-medium"),
					children: e.label
				}), e.description && /* @__PURE__ */ (0, I.jsx)("span", {
					className: "mt-0.5 block text-xs text-muted-foreground",
					children: e.description
				})]
			}),
			s && /* @__PURE__ */ (0, I.jsx)(l, {
				icon: Ee,
				className: "shrink-0 text-sm text-muted-foreground"
			})
		]
	}), s && t && /* @__PURE__ */ (0, I.jsx)("div", {
		role: "menu",
		"aria-label": typeof e.label == "string" ? e.label : "Submenu",
		className: "fixed z-50 max-h-[calc(100vh-1rem)] min-w-[14rem] max-w-[calc(100vw-1rem)] overflow-auto rounded-md border border-border bg-popover p-1.5 text-popover-foreground shadow-lg shadow-black/5",
		style: {
			left: t.x,
			top: t.y
		},
		children: o.map((e) => /* @__PURE__ */ (0, I.jsx)(ai, {
			action: e,
			submenu: null,
			onOpenSubmenu: n,
			onClose: r,
			size: i
		}, e.id))
	})] });
}
function oi({ densityOverride: e, separated: t, onDensityChange: n, size: r = "menu" }) {
	let i = e ?? "inherit";
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		className: f(t && "mt-1 border-t border-border pt-1"),
		children: [
			/* @__PURE__ */ (0, I.jsx)("div", {
				className: "px-2 py-1.5 text-xs font-medium text-muted-foreground",
				children: "Density"
			}),
			/* @__PURE__ */ (0, I.jsxs)("button", {
				type: "button",
				role: "menuitemradio",
				"aria-checked": i === "inherit",
				className: si(i === "inherit", r),
				onClick: () => n(void 0),
				children: [
					/* @__PURE__ */ (0, I.jsx)(l, {
						icon: Rr,
						className: "text-sm text-muted-foreground"
					}),
					/* @__PURE__ */ (0, I.jsx)("span", {
						className: "min-w-0 flex-1 truncate",
						children: "Use page density"
					}),
					i === "inherit" ? /* @__PURE__ */ (0, I.jsx)(l, {
						icon: ke,
						className: "text-sm text-foreground"
					}) : /* @__PURE__ */ (0, I.jsx)("span", {
						className: "inline-block h-4 w-4",
						"aria-hidden": !0
					})
				]
			}),
			ni.map((e) => {
				let t = i === e.value;
				return /* @__PURE__ */ (0, I.jsxs)("button", {
					type: "button",
					role: "menuitemradio",
					"aria-checked": t,
					className: si(t, r),
					onClick: () => n(e.value),
					children: [
						/* @__PURE__ */ (0, I.jsx)(l, {
							icon: e.icon,
							className: "text-sm text-muted-foreground"
						}),
						/* @__PURE__ */ (0, I.jsx)("span", {
							className: "min-w-0 flex-1 truncate",
							children: e.label
						}),
						t ? /* @__PURE__ */ (0, I.jsx)(l, {
							icon: ke,
							className: "text-sm text-foreground"
						}) : /* @__PURE__ */ (0, I.jsx)("span", {
							className: "inline-block h-4 w-4",
							"aria-hidden": !0
						})
					]
				}, e.value);
			})
		]
	});
}
function si(e, t) {
	return f("flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm transition-colors hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:outline-none", t === "sheet" && "min-h-10 py-2 text-sm", e && "text-foreground");
}
var ci = [
	{
		value: "system",
		icon: Q,
		label: "Use system theme"
	},
	{
		value: "light",
		icon: D,
		label: "Light"
	},
	{
		value: "dark",
		icon: y,
		label: "Dark"
	}
];
function li({ value: e, separated: t, onChange: n, size: r = "menu" }) {
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		className: f(t && "mt-1 border-t border-border pt-1"),
		children: [/* @__PURE__ */ (0, I.jsx)("div", {
			className: "px-2 py-1.5 text-xs font-medium text-muted-foreground",
			children: "Theme"
		}), ci.map((t) => {
			let i = e === t.value;
			return /* @__PURE__ */ (0, I.jsxs)("button", {
				type: "button",
				role: "menuitemradio",
				"aria-checked": i,
				className: si(i, r),
				onClick: () => n(t.value),
				children: [
					/* @__PURE__ */ (0, I.jsx)(l, {
						icon: t.icon,
						className: "text-sm text-muted-foreground"
					}),
					/* @__PURE__ */ (0, I.jsx)("span", {
						className: "min-w-0 flex-1 truncate",
						children: t.label
					}),
					i ? /* @__PURE__ */ (0, I.jsx)(l, {
						icon: ke,
						className: "text-sm text-foreground"
					}) : /* @__PURE__ */ (0, I.jsx)("span", {
						className: "inline-block h-4 w-4",
						"aria-hidden": !0
					})
				]
			}, t.value);
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/dataTableMenuPosition.js
function ui(e, t) {
	return {
		reference: {
			x: e.clientX,
			y: e.clientY,
			width: 0,
			height: 0
		},
		placement: "bottom-start",
		...t ? { columnKey: t } : {}
	};
}
function di(e, t) {
	let n = e.currentTarget.getBoundingClientRect();
	return {
		reference: {
			x: n.left,
			y: n.top,
			width: n.width,
			height: n.height
		},
		placement: "bottom-end",
		...t ? { columnKey: t } : {}
	};
}
var fi = 8;
function pi(e) {
	let { x: t, y: n, width: r, height: i } = e.reference, a = (0, L.useMemo)(() => ({ getBoundingClientRect: () => ({
		x: t,
		y: n,
		top: n,
		left: t,
		width: r,
		height: i,
		right: t + r,
		bottom: n + i,
		toJSON: () => ({})
	}) }), [
		t,
		n,
		r,
		i
	]), { refs: o, floatingStyles: s } = b({
		strategy: "fixed",
		placement: e.placement,
		transform: !1,
		whileElementsMounted: je,
		middleware: [
			Ae(6),
			Me({ padding: fi }),
			Ne({ padding: fi }),
			Pe({
				padding: fi,
				apply({ availableHeight: e, elements: t }) {
					t.floating.style.maxHeight = `${Math.max(0, Math.floor(e))}px`;
				}
			})
		]
	});
	return (0, L.useLayoutEffect)(() => {
		o.setPositionReference(a);
	}, [o, a]), {
		ref: o.setFloating,
		style: s
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/DataTablePreferencesSheet.js
function mi({ open: e, columns: t, hiddenColumns: n, activeColumnKey: r, actions: i, showColumnVisibilityControl: a, showDensityControl: o, showThemeControl: s, themeMenuValue: c, densityOverride: u, visibleHideableColumnCount: d, onToggle: p, onShowAll: m, onDensityChange: h, onThemeChange: g, onClose: _ }) {
	let v = r ? t.find((e) => e.key === r) : void 0, y = v && qr(v) && d > 1, b = i.length > 0;
	return /* @__PURE__ */ (0, I.jsxs)(we, {
		open: e,
		onClose: _,
		title: "Table options",
		size: "sm",
		scrollBody: !0,
		children: [
			a && /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [
				/* @__PURE__ */ (0, I.jsxs)("div", {
					className: "flex items-center justify-between gap-3 px-2 py-1.5 text-xs font-medium text-muted-foreground",
					children: [/* @__PURE__ */ (0, I.jsx)("span", { children: "Columns" }), /* @__PURE__ */ (0, I.jsx)("button", {
						type: "button",
						className: "min-h-10 rounded px-1.5 text-sm text-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:outline-none",
						onClick: m,
						children: "Show all"
					})]
				}),
				v && /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [/* @__PURE__ */ (0, I.jsxs)("button", {
					type: "button",
					disabled: !y,
					className: f("flex min-h-10 w-full items-center gap-2 rounded-md px-2 py-2 text-left text-sm transition-colors hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:outline-none", !y && "cursor-not-allowed opacity-50"),
					onClick: () => {
						y && (p(v), _());
					},
					children: [/* @__PURE__ */ (0, I.jsx)(l, {
						icon: be,
						className: "text-sm text-muted-foreground"
					}), /* @__PURE__ */ (0, I.jsxs)("span", { children: ["Hide ", $(v)] })]
				}), /* @__PURE__ */ (0, I.jsx)("div", { className: "my-1 h-px bg-border" })] }),
				/* @__PURE__ */ (0, I.jsx)("div", { children: t.map((e) => {
					let t = qr(e), r = n[e.key] !== !0, i = !t || r && d <= 1;
					return /* @__PURE__ */ (0, I.jsxs)("label", {
						className: f("flex min-h-10 cursor-pointer items-center gap-2 rounded-md px-3 text-sm transition-colors hover:bg-accent hover:text-accent-foreground", i && "cursor-not-allowed opacity-50"),
						children: [/* @__PURE__ */ (0, I.jsx)("input", {
							type: "checkbox",
							className: "h-5 w-5 rounded border-border",
							checked: r,
							disabled: i,
							onChange: () => p(e)
						}), /* @__PURE__ */ (0, I.jsx)("span", {
							className: "truncate",
							children: $(e)
						})]
					}, e.key);
				}) })
			] }),
			o && /* @__PURE__ */ (0, I.jsx)(oi, {
				densityOverride: u,
				separated: a,
				onDensityChange: h,
				size: "sheet"
			}),
			b && /* @__PURE__ */ (0, I.jsx)(ii, {
				actions: i,
				separated: a || o,
				onClose: _,
				size: "sheet"
			}),
			s && g && /* @__PURE__ */ (0, I.jsx)(li, {
				value: c ?? "system",
				separated: a || o || b,
				onChange: g,
				size: "sheet"
			})
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/SortableHeader.js
function hi({ active: e, dir: t, onClick: n, align: r = "left", className: i, children: a }) {
	return /* @__PURE__ */ (0, I.jsxs)("button", {
		type: "button",
		onClick: n,
		className: f("inline-flex items-center gap-1 cursor-pointer select-none hover:text-foreground", e ? "text-primary" : "text-muted-foreground", r === "right" ? "justify-end" : r === "center" ? "justify-center" : "justify-start", i),
		children: [a, e ? /* @__PURE__ */ (0, I.jsx)("span", {
			"aria-hidden": !0,
			children: t === "asc" ? "↑" : "↓"
		}) : /* @__PURE__ */ (0, I.jsx)("span", {
			"aria-hidden": !0,
			className: "opacity-40",
			children: "↕"
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/cells/Timestamp.js
function gi(e) {
	return typeof e == "number" || typeof e == "string" && e.trim() !== "";
}
function _i({ value: e, format: t, showTitleOnHover: n = !0, className: r }) {
	let i = ve(e);
	if (!i) return gi(e) ? /* @__PURE__ */ (0, I.jsx)("span", {
		className: f("whitespace-nowrap text-destructive", r),
		title: "Not a recognised timestamp",
		"data-timestamp-invalid": "true",
		children: String(e)
	}) : /* @__PURE__ */ (0, I.jsx)("span", {
		className: f("text-muted-foreground", r),
		children: "—"
	});
	let a = h(i, t), o = n ? i.toISOString() : void 0;
	return /* @__PURE__ */ (0, I.jsx)("span", {
		className: f("tabular-nums whitespace-nowrap text-muted-foreground", r),
		title: o,
		children: a
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/cells/tag-utils.js
function vi(e, t = "=") {
	return e == null ? [] : Array.isArray(e) ? e.map((e) => yi(e, t)).filter((e) => e.value !== "") : typeof e == "object" ? Object.entries(e).map(([e, n]) => {
		if (n == null) return null;
		let r = String(n).trim();
		return r ? {
			key: e,
			value: r,
			display: `${e}${t}${r}`,
			token: `${e}${t}${r}`
		} : null;
	}).filter((e) => e !== null) : [];
}
function yi(e, t) {
	if (typeof e == "string") {
		let n = e.trim(), r = n.indexOf("="), i = n.indexOf(":"), a = r >= 0 && (i < 0 || r < i) ? r : i >= 0 && i < n.length - 1 ? i : -1;
		if (a > 0) {
			let e = n.slice(0, a), r = n.slice(a + 1);
			return {
				key: e,
				value: r,
				display: `${e}${t}${r}`,
				token: `${e}${t}${r}`
			};
		}
		return {
			value: n,
			display: n,
			token: n
		};
	}
	let n = "key" in e && typeof e.key == "string" ? e.key : "name" in e && typeof e.name == "string" ? e.name : void 0, r = String(e.value ?? "").trim();
	return n ? {
		key: n,
		value: r,
		display: `${n}${t}${r}`,
		token: `${n}${t}${r}`
	} : {
		value: r,
		display: r,
		token: r
	};
}
function bi(e, t = "=") {
	return vi(e, t).map((e) => e.token);
}
function xi(e, t = "=") {
	let n = e.indexOf(t);
	return n <= 0 ? {
		key: "",
		value: e
	} : {
		key: e.slice(0, n),
		value: e.slice(n + t.length)
	};
}
var Si = (0, L.createContext)({
	getMode: () => "neutral",
	toggleInclude: () => {},
	toggleExclude: () => {}
});
function Ci() {
	return (0, L.useContext)(Si);
}
function wi(e, t) {
	return {
		getMode: (t) => e[t] ?? "neutral",
		toggleInclude: (n) => {
			let r = { ...e };
			r[n] === "include" ? delete r[n] : r[n] = "include", t(r);
		},
		toggleExclude: (n) => {
			let r = { ...e };
			r[n] === "exclude" ? delete r[n] : r[n] = "exclude", t(r);
		}
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/cells/TagList.js
function Ti({ value: e, children: t }) {
	return /* @__PURE__ */ (0, I.jsx)(Si.Provider, {
		value: e,
		children: t
	});
}
function Ei(e) {
	typeof navigator < "u" && navigator.clipboard?.writeText && navigator.clipboard.writeText(e).catch(() => void 0);
}
function Di({ tag: e, actions: t, compact: n = !1 }) {
	let r = Ci(), i = r.getMode(e.token), a = (0, L.useCallback)((t) => {
		t.stopPropagation(), r.toggleInclude(e.token);
	}, [r, e.token]), o = (0, L.useCallback)((t) => {
		t.stopPropagation(), r.toggleExclude(e.token);
	}, [r, e.token]), s = (0, L.useCallback)((t) => {
		t.stopPropagation(), Ei(e.value);
	}, [e.value]), c = i === "include", l = i === "exclude", u = n && !!e.key, d = /* @__PURE__ */ (0, I.jsx)("span", {
		...u ? { title: e.display } : {},
		className: f("inline-flex items-center rounded-md border bg-background align-middle", c ? "border-green-500/50 bg-green-500/5" : l ? "border-red-500/50 bg-red-500/5" : "border-border"),
		children: e.key && !n ? /* @__PURE__ */ (0, I.jsx)(j, {
			size: "xs",
			variant: "label",
			tone: "neutral",
			label: e.key,
			value: e.value,
			maxWidth: 32,
			truncate: "auto",
			clickToCopy: !1,
			className: "border-transparent shadow-none"
		}) : /* @__PURE__ */ (0, I.jsx)(j, {
			size: "xs",
			variant: "soft",
			tone: "neutral",
			maxWidth: 32,
			truncate: "auto",
			clickToCopy: !1,
			children: e.value
		})
	}), p = /* @__PURE__ */ (0, I.jsxs)("span", {
		className: "inline-flex items-center gap-0.5",
		children: [
			/* @__PURE__ */ (0, I.jsx)(Oi, {
				ariaLabel: `Include ${e.display}`,
				onClick: a,
				active: c,
				activeClassName: "bg-green-500/20 text-green-700 dark:text-green-400",
				icon: Ir
			}),
			/* @__PURE__ */ (0, I.jsx)(Oi, {
				ariaLabel: `Exclude ${e.display}`,
				onClick: o,
				active: l,
				activeClassName: "bg-red-500/20 text-red-700 dark:text-red-400",
				icon: Lr
			}),
			/* @__PURE__ */ (0, I.jsx)(Oi, {
				ariaLabel: `Copy ${e.display}`,
				onClick: s,
				icon: Ce
			})
		]
	});
	return t === "inline" ? /* @__PURE__ */ (0, I.jsxs)("span", {
		className: "inline-flex items-center gap-0.5 rounded-md border border-border bg-background pr-0.5",
		children: [d, p]
	}) : /* @__PURE__ */ (0, I.jsx)(se, {
		placement: "top",
		delay: 120,
		arrow: !1,
		trigger: d,
		cardClassName: "!p-1",
		children: p
	});
}
function Oi({ ariaLabel: e, onClick: t, active: n, activeClassName: r, icon: i }) {
	return /* @__PURE__ */ (0, I.jsx)("button", {
		type: "button",
		"aria-label": e,
		title: e,
		onClick: t,
		className: f("inline-flex h-5 w-5 items-center justify-center rounded text-muted-foreground", "hover:bg-accent hover:text-foreground", n && r),
		children: /* @__PURE__ */ (0, I.jsx)(l, {
			icon: i,
			className: "text-xs"
		})
	});
}
function ki({ tags: e, maxVisible: t = 3, className: n, actions: r = "hover", compact: i, wrap: a = !1 }) {
	let o = c(), s = i ?? o === "compact";
	if (e.length === 0) return /* @__PURE__ */ (0, I.jsx)("span", {
		className: "text-muted-foreground",
		children: "—"
	});
	if (a) return /* @__PURE__ */ (0, I.jsx)("span", {
		className: f("flex min-w-0 flex-wrap items-center gap-1", n),
		children: e.map((e, t) => /* @__PURE__ */ (0, I.jsx)(Di, {
			tag: e,
			actions: r,
			compact: s
		}, `${e.display}-${t}`))
	});
	let l = e.slice(0, t), u = e.slice(t);
	return /* @__PURE__ */ (0, I.jsxs)("span", {
		className: f("flex min-w-0 items-center gap-1", n),
		children: [/* @__PURE__ */ (0, I.jsx)("span", {
			className: "flex min-w-0 flex-1 flex-nowrap items-center gap-1 overflow-hidden",
			children: l.map((e, t) => /* @__PURE__ */ (0, I.jsx)(Di, {
				tag: e,
				actions: r,
				compact: s
			}, `${e.display}-${t}`))
		}), u.length > 0 && /* @__PURE__ */ (0, I.jsx)(se, {
			placement: "top",
			trigger: /* @__PURE__ */ (0, I.jsxs)(j, {
				size: "xs",
				variant: "outlined",
				tone: "neutral",
				clickToCopy: !1,
				className: "shrink-0",
				children: ["+", u.length]
			}),
			cardClassName: "min-w-72 max-w-[90vw] whitespace-normal !p-0",
			children: /* @__PURE__ */ (0, I.jsx)(Ai, { tags: u })
		})]
	});
}
function Ai({ tags: e, rowClassName: t, gridTemplateColumns: n }) {
	let r = Ci(), i = (0, L.useMemo)(() => e.map((e, t) => ({
		key: `${e.token}-${t}`,
		value: e
	})), [e]), a = e.some((e) => !!e.key), o = n ?? (a ? "minmax(4rem, 8rem) minmax(0, 1fr)" : "0 minmax(0, 1fr)");
	return /* @__PURE__ */ (0, I.jsx)(N, {
		items: i,
		density: "compact",
		className: "border-0 bg-transparent",
		...t ? { rowClassName: t } : {},
		gridTemplateColumns: o,
		renderLabel: (e, t) => t.key ? /* @__PURE__ */ (0, I.jsx)("span", {
			className: "font-mono",
			children: t.key
		}) : null,
		renderValue: (e, t) => /* @__PURE__ */ (0, I.jsx)("span", {
			className: "block truncate font-mono",
			title: t.value,
			children: t.value
		}),
		suffixActions: [
			{
				id: "include",
				icon: Ir,
				label: (e, t) => `Include ${t.display}`,
				onClick: (e, t) => r.toggleInclude(t.token)
			},
			{
				id: "exclude",
				icon: Lr,
				label: (e, t) => `Exclude ${t.display}`,
				onClick: (e, t) => r.toggleExclude(t.token)
			},
			{
				id: "copy",
				icon: Ce,
				label: (e, t) => `Copy ${t.display}`,
				onClick: (e, t) => Ei(t.value)
			}
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/cells/CellFilterActions.js
function ji({ children: e, value: t, displayValue: n = t, mode: r, onChange: i }) {
	return /* @__PURE__ */ (0, I.jsx)(se, {
		placement: "top",
		delay: 120,
		arrow: !1,
		trigger: /* @__PURE__ */ (0, I.jsx)("span", {
			className: "relative inline-flex min-w-0",
			children: e
		}),
		cardClassName: "!p-1",
		children: /* @__PURE__ */ (0, I.jsxs)("span", {
			className: "inline-flex items-center gap-0.5",
			children: [/* @__PURE__ */ (0, I.jsx)(Mi, {
				label: `Include ${n}`,
				icon: Ir,
				active: r === "include",
				activeClassName: "bg-green-500/20 text-green-700 dark:text-green-400",
				onClick: () => i(r === "include" ? void 0 : "include")
			}), /* @__PURE__ */ (0, I.jsx)(Mi, {
				label: `Exclude ${n}`,
				icon: Lr,
				active: r === "exclude",
				activeClassName: "bg-red-500/20 text-red-700 dark:text-red-400",
				onClick: () => i(r === "exclude" ? void 0 : "exclude")
			})]
		})
	});
}
function Mi({ label: e, icon: t, active: n, activeClassName: r, onClick: i }) {
	return /* @__PURE__ */ (0, I.jsx)("button", {
		type: "button",
		"aria-label": e,
		"aria-pressed": n,
		title: e,
		onClick: (e) => {
			e.stopPropagation(), i();
		},
		className: f("inline-flex h-5 w-5 items-center justify-center rounded text-muted-foreground", "hover:bg-accent hover:text-foreground", n && r),
		children: /* @__PURE__ */ (0, I.jsx)(l, {
			icon: t,
			className: "text-xs"
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/cells/StatusDot.js
var Ni = {
	success: "bg-emerald-500",
	error: "bg-rose-500",
	warning: "bg-amber-500",
	info: "bg-sky-500"
}, Pi = {
	xs: "h-1.5 w-1.5",
	sm: "h-2 w-2",
	md: "h-2.5 w-2.5"
};
function Fi({ status: e, size: t = "sm", label: n, title: r, className: i }) {
	let a = r ?? n ?? e;
	return /* @__PURE__ */ (0, I.jsxs)("span", {
		className: f("inline-flex items-center gap-1.5 align-middle", i),
		title: a,
		children: [/* @__PURE__ */ (0, I.jsx)("span", {
			role: "img",
			"aria-label": n ?? e,
			className: f("inline-block shrink-0 rounded-full", Ni[e], Pi[t])
		}), n && /* @__PURE__ */ (0, I.jsx)("span", {
			className: "truncate text-xs",
			children: n
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/cells/status-mapping.js
var Ii = /* @__PURE__ */ new Set([
	"error",
	"err",
	"fatal",
	"critical",
	"crit",
	"panic",
	"failed",
	"fail",
	"down",
	"unhealthy"
]), Li = /* @__PURE__ */ new Set([
	"warn",
	"warning",
	"degraded",
	"slow",
	"stale"
]), Ri = /* @__PURE__ */ new Set([
	"ok",
	"healthy",
	"success",
	"info",
	"debug",
	"trace",
	"up",
	"running",
	"ready"
]);
function zi(e) {
	if (e == null) return null;
	if (typeof e == "boolean") return e ? "success" : "error";
	let t = String(e).toLowerCase().trim();
	return t ? Ii.has(t) ? "error" : Li.has(t) ? "warning" : Ri.has(t) ? "success" : null : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/DataTable.grouping.js
var Bi = "\0empty";
function Vi(e, t) {
	return e === "\0empty" ? t ?? "(empty)" : e;
}
function Hi(e) {
	if (e == null || e === "") return Bi;
	switch (typeof e) {
		case "string":
		case "number":
		case "boolean":
		case "bigint": return String(e);
		default: throw Error(`DataTable automatic grouping requires scalar values; received ${Array.isArray(e) ? "array" : typeof e}`);
	}
}
function Ui(e, t) {
	let n = /* @__PURE__ */ new Map();
	for (let r of e) {
		let e = t(r), i = n.get(e);
		i ? i.push(r) : n.set(e, [r]);
	}
	return Array.from(n, ([e, t]) => ({
		key: e,
		rows: t
	}));
}
function Wi(e, t) {
	return typeof t == "function" ? t(e.key, e.rows) : t === !0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/DataTableGroupingControls.js
function Gi({ modes: e, value: t, hasGroups: n, allExpanded: r, allCollapsed: i, onModeChange: a, onExpandAll: o, onCollapseAll: s }) {
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		className: "flex shrink-0 items-center gap-1",
		role: "group",
		"aria-label": "Grouping controls",
		children: [
			/* @__PURE__ */ (0, I.jsx)("div", {
				className: "w-44 shrink-0",
				children: /* @__PURE__ */ (0, I.jsx)(g, {
					"aria-label": "Group rows by",
					value: t,
					options: e,
					onChange: (e) => a(e.target.value)
				})
			}),
			/* @__PURE__ */ (0, I.jsx)(Ki, {
				label: "Expand all groups",
				pressed: r,
				disabled: !n,
				onClick: o,
				icon: ce
			}),
			/* @__PURE__ */ (0, I.jsx)(Ki, {
				label: "Collapse all groups",
				pressed: i,
				disabled: !n,
				onClick: s,
				icon: de
			})
		]
	});
}
function Ki({ label: e, pressed: t, disabled: n, onClick: r, icon: i }) {
	return /* @__PURE__ */ (0, I.jsx)("button", {
		type: "button",
		"aria-label": e,
		title: e,
		"aria-pressed": t,
		disabled: n,
		onClick: r,
		className: f("inline-flex h-control-h w-control-h items-center justify-center rounded-md border border-border bg-background text-muted-foreground hover:bg-accent hover:text-accent-foreground disabled:cursor-not-allowed disabled:opacity-50", t && "bg-accent text-accent-foreground"),
		children: /* @__PURE__ */ (0, I.jsx)(l, {
			icon: i,
			className: "text-sm"
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/selectionActionSplit.js
function qi(e) {
	return e.display ? e.display : e.menu ? "menu" : e.primary === !1 || e.section !== void 0 || e.children?.length ? "overflow" : "button";
}
function Ji(e, t) {
	let n = [], r = [];
	for (let t of e) {
		let e = qi(t);
		e === "menu" ? n.push(t) : e === "button" && r.push(t);
	}
	let i = r.filter((e) => e.primary), a = i.length ? i : r.slice(0, t?.maxButtons ?? 3), o = new Set([...n, ...a].map((e) => e.id));
	return {
		menus: n,
		buttons: a,
		overflow: e.filter((e) => !o.has(e.id))
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/SelectionActionBar.js
function Yi({ count: e, onClear: t, compact: n }) {
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		role: "status",
		"data-testid": "data-table-selection-count",
		className: f("flex items-center gap-density-2 text-xs text-muted-foreground", n ? "shrink-0 whitespace-nowrap" : "flex-wrap"),
		children: [/* @__PURE__ */ (0, I.jsxs)("span", {
			className: "font-medium text-foreground",
			children: [e.toLocaleString(), " selected"]
		}), n ? /* @__PURE__ */ (0, I.jsx)(m, {
			type: "button",
			variant: "ghost",
			size: "icon",
			className: "size-7",
			"aria-label": "Clear selection",
			title: "Clear selection",
			onClick: t,
			children: /* @__PURE__ */ (0, I.jsx)(l, { icon: u })
		}) : /* @__PURE__ */ (0, I.jsx)(m, {
			type: "button",
			variant: "outline",
			size: "sm",
			onClick: t,
			children: "Clear selection"
		})]
	});
}
var Xi = "Cancel";
function Zi({ action: e, context: t, onCancel: n, onConfirm: r }) {
	let i = typeof e.confirm == "object" ? e.confirm : {}, a = t.selectedScope?.total ?? t.selectedRowIds.length, o = typeof i.message == "function" ? i.message(t) : i.message ?? `This will apply to ${a.toLocaleString()} selected ${a === 1 ? "row" : "rows"}.`, s = i.confirmLabel ?? (typeof e.label == "string" ? e.label : "Confirm");
	return /* @__PURE__ */ (0, I.jsx)(we, {
		open: !0,
		size: "sm",
		expandable: !1,
		onClose: n,
		title: i.title ?? e.label,
		footer: /* @__PURE__ */ (0, I.jsxs)("div", {
			className: "flex justify-end gap-density-2",
			children: [/* @__PURE__ */ (0, I.jsx)(m, {
				type: "button",
				variant: "ghost",
				size: "sm",
				onClick: n,
				children: i.cancelLabel ?? Xi
			}), /* @__PURE__ */ (0, I.jsx)(m, {
				type: "button",
				size: "sm",
				variant: e.variant === "destructive" ? "destructive" : "default",
				onClick: r,
				children: s
			})]
		}),
		children: /* @__PURE__ */ (0, I.jsx)("p", {
			className: "text-sm text-muted-foreground",
			children: o
		})
	});
}
function Qi({ actions: e, context: t, showCount: n = !0, maxButtons: r, compact: a, className: o }) {
	let s = i(Te("sm")), [c, u] = (0, L.useState)(null), [d, f] = (0, L.useState)(null), p = (0, L.useRef)(!1), h = (0, L.useCallback)((e) => {
		if (p.current || e.disabled) return;
		p.current = !0, u(e.id);
		let n = () => {
			p.current = !1, u(null);
		}, r;
		try {
			r = e.onSelect(t);
		} catch (e) {
			throw n(), e;
		}
		r instanceof Promise ? r.finally(n) : n();
	}, [t]), g = (0, L.useCallback)((e) => {
		e.confirm ? f(e) : h(e);
	}, [h]), { menus: _, buttons: v, overflow: y } = Ji(e, { maxButtons: r }), b = [..._, ...v], x = c !== null, S = y.find((e) => e.id === c), C = (e) => ({
		label: e.label,
		onSelect: () => g(e),
		disabled: e.disabled || x,
		...e.icon ? { icon: e.icon } : {},
		...e.section === void 0 ? {} : { group: e.section },
		...e.children?.length ? { children: e.children.map(C) } : {}
	}), ee = /* @__PURE__ */ new Map();
	for (let e of y) {
		let t = e.section ?? "", n = ee.get(t);
		n ? n.push(e) : ee.set(t, [e]);
	}
	let w = [...ee.values()].flat().map(C);
	return /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [
		n ? /* @__PURE__ */ (0, I.jsx)(Yi, {
			count: t.selectedScope?.total ?? t.selectedRowIds.length,
			onClear: t.clearSelection,
			compact: a ?? s
		}) : null,
		/* @__PURE__ */ (0, I.jsxs)("span", {
			className: o,
			children: [b.map((e) => {
				let n = c === e.id, r = _.includes(e), i = /* @__PURE__ */ (0, I.jsxs)(m, {
					type: "button",
					size: "sm",
					variant: e.variant ?? "outline",
					disabled: e.disabled || x && !n,
					loading: n,
					...r ? { "aria-haspopup": "menu" } : { onClick: () => g(e) },
					children: [
						e.icon && !n ? /* @__PURE__ */ (0, I.jsx)(l, {
							icon: e.icon,
							...e.iconClassName ? { className: e.iconClassName } : {}
						}) : null,
						n && e.pendingLabel !== void 0 ? e.pendingLabel : e.label,
						r ? /* @__PURE__ */ (0, I.jsx)(l, { icon: A }) : null
					]
				});
				if (!r) return /* @__PURE__ */ (0, I.jsx)("span", { children: i }, e.id);
				let a = e.menu ? { children: (n) => e.menu({
					context: t,
					close: n,
					busy: x,
					run: (t) => g({
						...e,
						...t.pendingLabel === void 0 ? {} : { pendingLabel: t.pendingLabel },
						...t.confirm === void 0 ? {} : { confirm: t.confirm },
						onSelect: t.onSelect
					})
				}) } : { items: (e.children ?? []).map(C) };
				return /* @__PURE__ */ (0, I.jsx)(te, {
					align: "left",
					menuLabel: typeof e.label == "string" ? e.label : e.id,
					trigger: i,
					...a
				}, e.id);
			}), y.length > 0 ? /* @__PURE__ */ (0, I.jsx)(te, {
				align: "right",
				menuLabel: "Selection actions",
				items: w,
				trigger: /* @__PURE__ */ (0, I.jsxs)(m, {
					type: "button",
					size: "sm",
					variant: "outline",
					"aria-haspopup": "menu",
					"aria-label": "More selection actions",
					disabled: x && !S,
					loading: !!S,
					children: [
						S ? null : /* @__PURE__ */ (0, I.jsx)(l, { icon: Fr }),
						"More",
						/* @__PURE__ */ (0, I.jsx)(l, { icon: A })
					]
				})
			}) : null]
		}),
		d ? /* @__PURE__ */ (0, I.jsx)(Zi, {
			action: d,
			context: t,
			onCancel: () => f(null),
			onConfirm: () => {
				let e = d;
				f(null), h(e);
			}
		}) : null
	] });
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/DataTableOverflowCue.js
var $i = {
	overflow: !1,
	atStart: !0,
	atEnd: !0,
	interacted: !1,
	headerHeight: 0
};
function ea({ scroll: e }) {
	let [t, n] = (0, L.useState)($i);
	return (0, L.useEffect)(() => {
		if (!e) {
			n($i);
			return;
		}
		let t = () => {
			let t = e.scrollWidth - e.clientWidth, r = e.scrollLeft <= 1;
			n((n) => ({
				overflow: t > 1,
				atStart: r,
				atEnd: t <= 1 || e.scrollLeft >= t - 1,
				interacted: n.interacted || !r,
				headerHeight: e.querySelector("thead")?.offsetHeight ?? 0
			}));
		};
		t(), e.addEventListener("scroll", t, { passive: !0 }), window.addEventListener("resize", t);
		let r = typeof ResizeObserver > "u" ? void 0 : new ResizeObserver(t);
		r?.observe(e);
		let i = e.querySelector("table");
		return i && r?.observe(i), () => {
			e.removeEventListener("scroll", t), window.removeEventListener("resize", t), r?.disconnect();
		};
	}, [e]), t.overflow ? /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [
		t.atStart ? null : /* @__PURE__ */ (0, I.jsx)("span", {
			"aria-hidden": !0,
			"data-testid": "data-table-overflow-left",
			className: "pointer-events-none absolute inset-y-0 left-0 z-20 w-6 bg-gradient-to-r from-background to-transparent"
		}),
		t.atEnd ? null : /* @__PURE__ */ (0, I.jsx)("span", {
			"aria-hidden": !0,
			"data-testid": "data-table-overflow-right",
			className: "pointer-events-none absolute inset-y-0 right-0 z-20 w-8 bg-gradient-to-l from-background to-transparent"
		}),
		t.atStart && !t.interacted && t.headerHeight > 0 ? /* @__PURE__ */ (0, I.jsx)("span", {
			"data-testid": "data-table-overflow-prompt",
			className: "pointer-events-none absolute right-2 z-30 flex items-center",
			style: {
				top: 0,
				height: t.headerHeight
			},
			children: /* @__PURE__ */ (0, I.jsxs)("span", {
				className: f("inline-flex max-h-full items-center gap-1 rounded-full leading-none", "border border-border bg-background/95 px-2 py-0.5 text-[10px] font-medium text-muted-foreground shadow-sm"),
				children: ["More columns", /* @__PURE__ */ (0, I.jsx)(x, {
					"aria-hidden": !0,
					className: "size-3"
				})]
			})
		}) : null
	] }) : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/DataTableList.js
function ta({ title: e, status: t, meta: n }) {
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		"data-list-item": "",
		className: "flex min-w-0 flex-col gap-0.5",
		children: [/* @__PURE__ */ (0, I.jsxs)("div", {
			className: "flex min-w-0 items-start gap-2",
			children: [/* @__PURE__ */ (0, I.jsx)("div", {
				"data-list-title": "",
				className: "min-w-0 flex-1 break-words font-medium",
				children: e
			}), t != null && t !== !1 ? /* @__PURE__ */ (0, I.jsx)("div", {
				"data-list-status": "",
				className: "flex shrink-0 items-center self-center",
				children: t
			}) : null]
		}), n.length > 0 ? /* @__PURE__ */ (0, I.jsx)("div", {
			className: "flex min-w-0 flex-wrap items-center gap-x-1.5 gap-y-0.5 text-xs text-muted-foreground",
			children: n.map((e, t) => /* @__PURE__ */ (0, I.jsxs)(L.Fragment, { children: [t > 0 ? /* @__PURE__ */ (0, I.jsx)("span", {
				"aria-hidden": !0,
				children: "·"
			}) : null, /* @__PURE__ */ (0, I.jsxs)("span", {
				"data-list-meta": e.key,
				title: e.label,
				className: "inline-flex min-w-0 items-center",
				children: [/* @__PURE__ */ (0, I.jsxs)("span", {
					className: "sr-only",
					children: [e.label, ": "]
				}), /* @__PURE__ */ (0, I.jsx)("span", {
					"data-list-meta-value": "",
					className: "inline-flex min-w-0 items-center gap-1",
					children: e.content
				})]
			})] }, e.key))
		}) : null]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/data-table-list.js
function na(e, t) {
	let n = e.filter((e) => e.listRole === t);
	if (n.length > 1) throw Error(`DataTable list layout: columns ${n.map((e) => `"${e.key}"`).join(", ")} all declare listRole "${t}"; only one may`);
	return n[0];
}
function ra(e) {
	let t = na(e, "title") ?? e.find((e) => e.listRole === void 0) ?? e.find((e) => e.listRole === "meta");
	if (!t) throw Error(`DataTable list layout needs a title column; visible columns ${e.map((e) => `"${e.key}"`).join(", ")} are all status or hidden`);
	let n = na(e, "status") ?? e.find((e) => e !== t && e.listRole === void 0 && e.kind === "status");
	return {
		title: t,
		status: n,
		meta: e.filter((e) => e !== t && e !== n && (e.listRole === "meta" || e.listRole === void 0))
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/DataTable.js
var ia = 64, aa = 160, oa = 224, sa = 96, ca = 288, la = 256, ua = "clicky-ui-data-table-column-widths", da = "clicky-ui-data-table-column-visibility", fa = "clicky-ui-data-table-density", pa = "px-2.5 py-1.5 density-compact:px-2 density-compact:py-1 density-comfortable:px-2.5 density-comfortable:py-1.5 density-spacious:px-4 density-spacious:py-3", ma = "px-2.5 py-1.5 density-compact:px-2 density-compact:py-0.5 density-comfortable:px-2.5 density-comfortable:py-1.5 density-spacious:px-4 density-spacious:py-3";
function ha(e, t) {
	return e ? e.cursor ? e.cursor.current === void 0 && e.cursor.next === void 0 : e.page === 0 ? e.hasMore == null ? e.total != null && e.totalRelation !== "gte" ? e.total <= e.pageSize : t < e.pageSize : !e.hasMore : !1 : !0;
}
function ga({ grouping: e, groupingModes: t, groupingMode: n, defaultGroupingMode: r, onGroupingModeChange: i }) {
	if (e && t) throw Error("DataTable accepts grouping or groupingModes, not both");
	if (!t) {
		if (n !== void 0 || r !== void 0) throw Error("DataTable groupingMode values require groupingModes");
		return;
	}
	if (t.length === 0) throw Error("DataTable groupingModes must not be empty");
	let a = new Set(t.map((e) => e.value));
	if (a.size !== t.length) throw Error("DataTable groupingModes values must be unique");
	if (n !== void 0 && !i) throw Error("DataTable controlled groupingMode requires onGroupingModeChange");
	if (n !== void 0 && r !== void 0) throw Error("DataTable cannot combine groupingMode with defaultGroupingMode");
	let o = n ?? r;
	if (o !== void 0 && !a.has(o)) throw Error(`DataTable grouping mode "${o}" does not exist`);
}
function _a({ data: e, error: t, columns: n, loading: r = !1, loadingMessage: a = "Loading results…", loadingRowCount: o = 8, emptyMessage: s = "No data", virtualize: c, className: l, scrollContainerClassName: u, autoFilter: d = !1, boundedFilters: m, onBoundedFiltersChange: h, showGlobalFilter: g, manualFilter: _ = !1, globalFilter: v, onGlobalFilterChange: y, globalFilterPlaceholder: b = "Search all columns…", defaultSort: x, sort: S, onSortChange: C, manualSort: ee = !1, filterBarProps: w, externalSearch: T, externalTimeRange: E, externalFilters: D, cellFilters: te, onCellFilterChange: ne, pagination: O, infinite: k, scrollContainerRef: A, getRowId: ae, rowSelection: j, selectedRowId: oe, selectionActions: M, selectionBar: se = "toolbar", getRowClassName: ce, footer: ue, grouping: N, groupingModes: P, groupingMode: de, defaultGroupingMode: pe, onGroupingModeChange: he, onRowClick: ge, isRowClickable: _e, getRowHref: ye, renderExpandedRow: be, expandedRowIds: Se, onExpandedRowIdsChange: Ce, renderCard: F, layout: Ee = "table", listBreakpoint: De = xe.sm, toolbarPanel: ke, detailStyle: Ae = "row", detailDialogTitle: je, detailDialogSize: Me = "lg", resizableColumns: Ne = !0, persistColumnWidths: Pe = !0, columnResizeStorageKey: Fe, hideableColumns: Re = !0, persistColumnVisibility: Be = !0, columnVisibilityStorageKey: Ve, defaultHiddenColumns: He, density: Ue, defaultDensity: We, onDensityChange: Ge, persistDensity: Ke = !0, densityStorageKey: qe, showDensityControl: Je, themeMenuValue: Ye, onThemeChange: Xe, showThemeControl: Ze = !1, showHeaderFilters: Qe = !0, menuActions: $e }) {
	if (ga({
		grouping: N,
		groupingModes: P,
		groupingMode: de,
		defaultGroupingMode: pe,
		onGroupingModeChange: he
	}), F && Ee !== "table") throw Error("DataTable renderCard cannot be combined with layout=\"list\" or \"auto\"");
	let { ref: et, wider: tt } = Ie(De), R = Ee === "list" || Ee === "auto" && !tt, z = (0, L.useMemo)(() => n.map((e) => typeof e == "string" ? {
		key: e,
		label: e
	} : e), [n]), nt = (0, L.useMemo)(() => z.map((e) => e.key).join("|"), [z]), rt = Fe ?? `${ua}:${nt}`, it = Ve ?? `${da}:${nt}`, at = qe ?? `${fa}:${nt}`, [ot, st] = (0, L.useState)(() => Pe ? Za(rt, z) : {}), ct = (He ?? []).join("|"), B = (0, L.useMemo)(() => new Set(He ?? []), [ct]), [lt, ut] = (0, L.useState)(() => Be ? $a(it, z, B) : ao({}, z, B)), dt = Ue !== void 0, [ft, pt] = (0, L.useState)(() => dt ? Ue : Ke ? to(at) ?? We : We), [mt, ht] = (0, L.useState)(null), [gt, _t] = (0, L.useState)(null), vt = i(Te("sm")), [yt, bt] = (0, L.useState)({}), [xt, St] = (0, L.useState)({}), [Ct, wt] = (0, L.useState)({}), Tt = m ?? Ct, Et = (e, t) => {
		let n = La(Tt, e, t);
		m ? h?.(n) : wt(n);
	}, [V, Dt] = (0, L.useState)({}), [Ot, kt] = (0, L.useState)(null), [At, jt] = (0, L.useState)(pe), [Mt, Nt] = (0, L.useState)(""), [H, Pt] = (0, L.useState)(() => {
		let e = z.find((e) => e.kind === "timestamp" && e.timestamp?.defaultRange);
		return {
			from: e?.timestamp?.defaultRange?.from ?? "",
			to: e?.timestamp?.defaultRange?.to ?? ""
		};
	});
	(0, L.useEffect)(() => {
		st((e) => {
			let t = io({
				...Pe ? Za(rt, z) : {},
				...e
			}, z);
			return oo(e, t) ? e : t;
		});
	}, [
		nt,
		Pe,
		rt
	]), (0, L.useEffect)(() => {
		Pe && Qa(rt, ot);
	}, [
		ot,
		Pe,
		rt
	]), (0, L.useEffect)(() => {
		ut((e) => {
			let t = ao({
				...Be ? $a(it, z, B) : {},
				...e
			}, z, B);
			return so(e, t) ? e : t;
		});
	}, [
		nt,
		B,
		Be,
		it
	]), (0, L.useEffect)(() => {
		Be && eo(it, lt, B);
	}, [
		B,
		lt,
		Be,
		it
	]), (0, L.useEffect)(() => {
		dt || pt(Ke ? to(at) ?? We : We);
	}, [
		We,
		dt,
		Ke,
		at
	]), (0, L.useEffect)(() => {
		!dt && Ke && no(at, ft);
	}, [
		dt,
		ft,
		Ke,
		at
	]);
	let Ft = (0, L.useCallback)(() => {
		ht(null), _t(null);
	}, []), It = !!mt && vt;
	Oe(!!(mt || gt), Ft, !It), (0, L.useEffect)(() => {
		if ((mt || gt) && !It) return document.addEventListener("click", Ft), () => {
			document.removeEventListener("click", Ft);
		};
	}, [
		Ft,
		mt,
		It,
		gt
	]);
	let U = (0, L.useMemo)(() => e.map((e, t) => ({
		id: ae?.(e, t) ?? String(t),
		row: e
	})), [e, ae]), Lt = (0, L.useMemo)(() => {
		let t = {};
		for (let n of z) {
			if (n.kind !== "timestamp") continue;
			let r = [];
			for (let t of e) {
				let e = Ur(t, n), i = ve(e);
				i && r.push(i);
			}
			let i = re(r);
			t[n.key] = le(n.timestamp?.mode ?? "auto", i);
		}
		return t;
	}, [z, e]), W = (0, L.useMemo)(() => z.map((e) => Ka(e, Lt[e.key])), [z, Lt]), Rt = de ?? At ?? pe ?? P?.[0]?.value, G = P?.find((e) => e.value === Rt), Vt = (0, L.useMemo)(() => {
		if (!G) return N;
		if (G.type === "none") return;
		if (G.type === "custom") return G;
		let e = W.find((e) => e.key === G.columnKey);
		if (!e) throw Error(`DataTable grouping mode "${G.value}" references missing column "${G.columnKey}"`);
		return {
			...G,
			getGroupKey: (t) => Hi(Ur(t, e)),
			getGroupLabel: (e, t) => {
				let n = G.getGroupLabel?.(e, t);
				return n === void 0 ? Vi(e, G.emptyGroupLabel) : n;
			}
		};
	}, [
		G,
		W,
		N
	]), K = (0, L.useMemo)(() => {
		if (!Re) return W;
		let e = W.filter((e) => !lt[e.key]);
		return e.length > 0 ? e : W;
	}, [
		W,
		lt,
		Re
	]), Ht = (0, L.useMemo)(() => W.filter(qr).length, [W]), Ut = (0, L.useMemo)(() => K.filter(qr).length, [K]), Wt = !F && Re && Ht > 1, Gt = Je ?? Wt, Kt = R ? W.filter((e) => e.sortable !== !1) : [], qt = !!($e && $e.length > 0) || Kt.length > 0, Jt = Wt || Gt || Ze || qt, Yt = dt ? Ue : ft, Xt = (0, L.useMemo)(() => W.find((e) => e.kind === "timestamp" && e.filterable !== !1 && e.timestamp?.autoRangeFilter !== !1) ?? null, [W]), q = (0, L.useMemo)(() => !d || _ || E || w?.timeRange ? null : Xt, [
		d,
		E,
		w?.timeRange,
		_,
		Xt
	]), Zt = (0, L.useMemo)(() => W.filter((e) => e.filterable !== !1 && e.kind !== "timestamp"), [W]), $t = (0, L.useMemo)(() => d ? Zt.map((e) => {
		let t = uo(U, e);
		if (e.filterKind || t) return {
			column: e,
			kind: e.filterKind ?? "number",
			options: [],
			...t ? { numberBounds: t } : {}
		};
		let n = /* @__PURE__ */ new Set();
		for (let t of U) for (let r of Gr(t.row, e)) r && n.add(r);
		let r = Array.from(n).sort((e, t) => e.localeCompare(t, void 0, { numeric: !0 })).map((e) => ({
			value: e,
			label: e
		})), i = e.kind === "tags" ? 50 : 20, a = r.length >= 2 && r.length <= i;
		if (e.kind === "tags" && a) {
			let t = Ga(r, e.tags?.separator ?? "=");
			if (t.length >= 2) return {
				column: e,
				kind: "nested-multi",
				options: r,
				groups: t
			};
		}
		return {
			column: e,
			kind: a ? "multi" : "text",
			options: r
		};
	}) : [], [
		d,
		Zt,
		U
	]), en = (0, L.useMemo)(() => {
		let e = {};
		for (let t of $t) {
			if (t.kind !== "multi" && t.kind !== "nested-multi") continue;
			let n = t.column.key;
			e[n] = wi(xt[n] ?? {}, (e) => St((t) => Ia(t, n, e)));
		}
		return e;
	}, [$t, xt]);
	(0, L.useEffect)(() => {
		bt((e) => Ra(e, $t)), St((e) => za(e, $t)), wt((e) => Ba(e, $t));
	}, [$t]);
	let tn = v !== void 0, nn = tn ? v : Mt, rn = tn ? y ?? (() => {}) : Nt, an = (0, L.useMemo)(() => $t.map((e) => {
		let t = e.column.key;
		if (e.kind === "multi") return {
			key: t,
			kind: "multi",
			label: $(e.column),
			value: xt[t] ?? {},
			onChange: (e) => St((n) => Ia(n, t, e)),
			options: e.options
		};
		if (e.kind === "nested-multi") return {
			key: t,
			kind: "nested-multi",
			label: $(e.column),
			value: xt[t] ?? {},
			onChange: (e) => St((n) => Ia(n, t, e)),
			groups: e.groups ?? []
		};
		if (e.kind === "number" || e.kind === "duration") {
			if (e.kind === "duration") return {
				key: t,
				kind: "duration",
				label: $(e.column),
				unit: e.column.filterUnit ?? "ms",
				value: Tt[t] ?? {},
				onChange: (e) => Et(t, e)
			};
			let n = {
				key: t,
				kind: "number",
				label: $(e.column),
				value: Tt[t] ?? {},
				onChange: (e) => Et(t, e),
				...e.column.numberUnit ? { unit: e.column.numberUnit } : {}
			};
			return e.numberBounds?.min !== void 0 && (n.domainMin = e.numberBounds.min), e.numberBounds?.max !== void 0 && (n.domainMax = e.numberBounds.max), e.numberBounds?.step !== void 0 && (n.step = e.numberBounds.step), n;
		}
		return {
			key: t,
			kind: "text",
			label: $(e.column),
			value: yt[t] ?? "",
			onChange: (e) => bt((n) => Fa(n, t, e))
		};
	}), [
		$t,
		xt,
		Tt,
		yt
	]), on = (0, L.useMemo)(() => new Map((D ?? []).map((e) => [e.key, e])), [D]), sn = (0, L.useMemo)(() => {
		let e = Xt?.filterKey, t = e ? on.get(e) : void 0;
		return t?.kind === "date-range" ? t : null;
	}, [Xt, on]), J = (0, L.useMemo)(() => {
		let e = /* @__PURE__ */ new Map();
		for (let t of W) {
			let n = an.find((e) => e.key === t.key);
			if (n) {
				e.set(t.key, n);
				continue;
			}
			let r = t.filterKey ? on.get(t.filterKey) : void 0;
			r && r !== sn && e.set(t.key, r);
		}
		return e;
	}, [
		W,
		an,
		on,
		sn
	]), cn = !!(w?.leading || w?.children || w?.trailing || w?.timeRange || w?.dateRange), ln = (0, L.useMemo)(() => {
		if (!q) return null;
		let e = {
			from: H.from,
			to: H.to,
			onApply: (e, t) => Pt({
				from: e,
				to: t
			}),
			presets: q.timestamp?.rangePresets ?? ie,
			fromPlaceholder: "now-24h",
			toPlaceholder: "now",
			emptyLabel: "Any time"
		};
		return q.timestamp?.timeEnabled !== void 0 && (e.timeEnabled = q.timestamp.timeEnabled), q.timestamp?.timeZone && (e.timeZone = q.timestamp.timeZone), q.timestamp?.timeZones && (e.timeZones = q.timestamp.timeZones), e;
	}, [
		q,
		H.from,
		H.to
	]), un = (0, L.useMemo)(() => sn && Xt ? {
		key: Xt.key,
		range: zt(sn)
	} : ln && q ? {
		key: q.key,
		range: ln
	} : null, [
		ln,
		Xt,
		sn,
		q
	]), dn = E ?? un?.range ?? null, fn = (0, L.useMemo)(() => {
		let e = (D ?? []).filter((e) => e !== sn);
		return e.length > 0 ? [...e, ...an] : an;
	}, [
		D,
		an,
		sn
	]), pn = g ?? d;
	Yr({
		autoFilter: d,
		manualFilter: _,
		showGlobalFilter: pn,
		globalFilterControlled: v !== void 0 || y !== void 0,
		hasExternalSearch: T !== void 0
	});
	let mn = pn || an.length > 0 || !!dn || !!T || D && D.length > 0 || cn || !!P || Jt, hn = (e) => {
		dt || pt(e), Ge?.(e);
	}, gn = Qe && (J.size > 0 || !!un), _n = (0, L.useMemo)(() => {
		if (_) return U;
		let e = nn.trim().toLowerCase(), t = /* @__PURE__ */ new Date(), n = q ? me(H.from, t) : null, r = q ? me(H.to, t) : null;
		return U.filter(({ row: t }) => {
			if (q && (n || r)) {
				let e = ve(Wr(t, q));
				if (!e || n && e.getTime() < n.getTime() || r && e.getTime() > r.getTime()) return !1;
			}
			if (e && !Zt.flatMap((e) => Gr(t, e)).join(" ").toLowerCase().includes(e)) return !1;
			for (let e of $t) {
				let n = Gr(t, e.column);
				if (e.kind === "text") {
					let t = (yt[e.column.key] ?? "").trim().toLowerCase();
					if (t && !n.some((e) => e.toLowerCase().includes(t))) return !1;
				} else if (e.kind === "number" || e.kind === "duration") {
					let n = Tt[e.column.key] ?? {}, r = Ha(n.min, e.kind === "duration" ? n.minUnit : void 0, e.column.filterUnit), i = Ha(n.max, e.kind === "duration" ? n.maxUnit : void 0, e.column.filterUnit), a = String(n.min ?? "").trim() !== "", o = String(n.max ?? "").trim() !== "";
					if ((a || o) && !Na(t, e.column).some((e) => (r == null || (n.minOperator === ">" ? e > r : e >= r)) && (i == null || (n.maxOperator === "<" ? e < i : e <= i)))) return !1;
				} else {
					let t = xt[e.column.key] ?? {}, r = Object.entries(t).filter(([, e]) => e === "include").map(([e]) => e), i = Object.entries(t).filter(([, e]) => e === "exclude").map(([e]) => e);
					if (r.length > 0 && !n.some((e) => r.includes(e)) || i.length > 0 && n.some((e) => i.includes(e))) return !1;
				}
			}
			return !0;
		});
	}, [
		nn,
		Zt,
		$t,
		_,
		xt,
		Tt,
		U,
		yt,
		q,
		H.from,
		H.to
	]), vn = (0, L.useMemo)(() => Object.fromEntries(W.map((e) => [e.key, (t) => Ma(t.row, e)])), [W]), { renderLink: yn } = fe(), { sorted: bn, sort: Y, toggle: xn } = ze(_n, {
		defaultDir: x?.dir ?? "asc",
		manual: ee,
		resolvers: vn,
		...S === void 0 ? {} : { sort: S },
		...C ? { onSortChange: C } : {},
		...x?.key ? { defaultKey: x.key } : {}
	}), Sn = !!O && !C && !(ha(O, e.length) && !k?.hasMore), Cn = [...Kt.map((e) => {
		let t = Y?.key === e.key;
		return {
			id: `sort:${e.key}`,
			label: $(e),
			section: "Sort by",
			...t ? {
				icon: Y.dir === "asc" ? zr : Br,
				iconClassName: "text-primary",
				description: Y.dir === "asc" ? "Ascending" : "Descending"
			} : {},
			...Sn ? { disabled: !0 } : {},
			onSelect: () => xn(e.key)
		};
	}), ...$e ?? []], wn = bn, Tn = Xr(k, e.length), En = (0, L.useRef)(null), Dn = !!k && k.hasMore, On = k?.loading ? "Loading more…" : "Scroll to load more…", X = (0, L.useMemo)(() => new Set(j?.selectedRowIds ?? []), [j?.selectedRowIds]), kn = (0, L.useMemo)(() => wn.filter((e) => j?.isRowSelectable?.(e.row) ?? !0), [j, wn]), An = j?.selectAll !== !1, jn = j?.selectAllPages;
	if (!An && jn) throw Error("DataTable rowSelection sets selectAll: false and selectAllPages; selecting across pages needs select-all");
	let Mn = (0, L.useMemo)(() => (jn?.scopes ?? []).flatMap((e) => {
		let t = e.total ?? O?.total;
		return t == null ? [] : [{
			...e,
			total: t
		}];
	}), [O?.total, jn?.scopes]), Z = jn?.selectedScopeId ? Mn.find((e) => e.id === jn.selectedScopeId) : void 0;
	if (jn?.selectedScopeId && !Z) throw Error(`Selected table scope ${jn.selectedScopeId} is not present in selectAllPages.scopes`);
	let Nn = Z ? kn.length : kn.filter((e) => X.has(e.id)).length, Pn = kn.length > 0 && Nn === kn.length, Fn = !Z && Nn > 0 && !Pn, In = (0, L.useRef)(null), Ln = Mn[Mn.length - 1], Rn = Pn && !Z ? Mn.find((e) => e.total > X.size) : void 0, zn = !!Ln && (!!Z || X.size > 0);
	(0, L.useEffect)(() => {
		In.current && (In.current.indeterminate = Fn);
	}, [Fn]);
	let Bn = (0, L.useCallback)((e) => {
		j && j.onSelectionChange(Array.from(e), U.filter((t) => e.has(t.id)).map((e) => e.row));
	}, [j, U]), Vn = (0, L.useCallback)((e) => {
		if (!j || Z || j.isRowSelectable?.(e.row) === !1) return;
		let t = new Set(X);
		t.has(e.id) ? t.delete(e.id) : t.add(e.id), Bn(t);
	}, [
		Bn,
		j,
		X,
		Z
	]), Hn = (0, L.useCallback)(() => {
		if (!j || Z) return;
		let e = new Set(X);
		if (Pn) for (let t of kn) e.delete(t.id);
		else for (let t of kn) e.add(t.id);
		Bn(e);
	}, [
		Pn,
		Bn,
		j,
		kn,
		X,
		Z
	]), Un = (0, L.useMemo)(() => !j || !Z && X.size === 0 ? null : {
		selectedRowIds: Array.from(X),
		selectedRows: Z ? kn.map((e) => e.row) : U.filter((e) => X.has(e.id)).map((e) => e.row),
		...Z ? { selectedScope: {
			id: Z.id,
			total: Z.total
		} } : {},
		clearSelection: () => Bn(/* @__PURE__ */ new Set())
	}, [
		Bn,
		j,
		U,
		kn,
		X,
		Z
	]), Wn = (0, L.useMemo)(() => !Un || typeof M != "function" ? null : M(Un), [M, Un]), Gn = Array.isArray(M) ? M : null, Kn = t == null && se === "takeover" && !!Un && !!Gn, qn = Un && Gn ? /* @__PURE__ */ (0, I.jsx)(Qi, {
		actions: Gn,
		context: Un,
		showCount: !zn,
		className: "flex flex-wrap items-center gap-density-2"
	}) : Wn, Jn = t == null ? ue === void 0 ? O ? null : r && bn.length === 0 ? a : `${bn.length} of ${e.length} row${e.length === 1 ? "" : "s"}` : typeof ue == "function" ? ue({
		visibleRowCount: bn.length,
		totalRowCount: e.length,
		loading: r
	}) : ue : null, [Yn, Xn] = (0, L.useState)({}), Zn = G ? `mode:${G.value}` : "fixed", Qn = Yn[Zn], $n = (0, L.useMemo)(() => {
		if (!Vt) return null;
		let e = Ui(wn, (e) => Vt.getGroupKey(e.row)).map((e) => ({
			key: e.key,
			records: e.rows,
			rows: e.rows.map((e) => e.row)
		}));
		return Vt.compareGroups && e.sort((e, t) => Vt.compareGroups(e, t)), e.map((e) => ({
			...e,
			label: Vt.getGroupLabel?.(e.key, e.rows) ?? e.key,
			meta: Vt.getGroupMeta?.(e.key, e.rows),
			collapsed: Qn?.groups[e.key] ?? Qn?.all ?? Wi(e, Vt.defaultCollapsed)
		}));
	}, [
		Qn,
		Vt,
		wn
	]), er = !!$n?.length, tr = er && $n.every((e) => !e.collapsed), nr = er && $n.every((e) => e.collapsed), rr = (e) => {
		Xn((t) => ({
			...t,
			[Zn]: {
				all: e,
				groups: {}
			}
		}));
	}, ir = !Kn && t == null && (zn || qn) ? /* @__PURE__ */ (0, I.jsxs)("div", {
		"data-testid": "data-table-selection-actions",
		className: "flex flex-wrap items-center gap-density-2",
		children: [zn && Ln ? /* @__PURE__ */ (0, I.jsx)(Sa, {
			noun: jn?.noun ?? "rows",
			...jn?.loading ? { loading: !0 } : {},
			total: Ln.total,
			selectedCount: Z?.total ?? X.size,
			...Rn ? { nextScope: Rn } : {},
			onClear: () => Bn(/* @__PURE__ */ new Set())
		}) : null, qn]
	}) : null, ar = w?.trailing || P || Jt ? /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [
		w?.trailing,
		P ? /* @__PURE__ */ (0, I.jsx)(Gi, {
			modes: P,
			value: Rt,
			hasGroups: er,
			allExpanded: tr,
			allCollapsed: nr,
			onModeChange: (e) => {
				de === void 0 && jt(e), he?.(e);
			},
			onExpandAll: () => rr(!1),
			onCollapseAll: () => rr(!0)
		}) : null,
		Jt ? /* @__PURE__ */ (0, I.jsx)(ka, {
			opensSheet: vt,
			onOpen: (e) => ht(di(e))
		}) : null
	] }) : void 0, or = ir || ar ? /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [ir, ar] }) : void 0, sr = Kn ? /* @__PURE__ */ (0, I.jsxs)("div", {
		"data-testid": "data-table-selection-actions",
		className: "flex min-w-0 flex-1 flex-wrap items-center gap-density-2",
		children: [
			zn && Ln ? /* @__PURE__ */ (0, I.jsx)(Sa, {
				noun: jn?.noun ?? "rows",
				...jn?.loading ? { loading: !0 } : {},
				total: Ln.total,
				selectedCount: Z?.total ?? X.size,
				...Rn ? { nextScope: Rn } : {},
				onClear: () => Bn(/* @__PURE__ */ new Set())
			}) : null,
			/* @__PURE__ */ (0, I.jsx)(Qi, {
				actions: Gn,
				context: Un,
				showCount: !zn,
				className: "flex flex-wrap items-center gap-density-2"
			}),
			ar ? /* @__PURE__ */ (0, I.jsx)("div", {
				className: "ml-auto flex shrink-0 flex-wrap items-center gap-2",
				children: ar
			}) : null
		]
	}) : null, cr = (0, L.useMemo)(() => {
		let e = (e) => {
			let t = {
				kind: "row",
				record: e
			}, n = Se ? Se.includes(e.id) : V[e.id];
			if (Ae !== "row" || !be || !n) return [t];
			let r = be(e.row, {
				columns: W,
				visibleColumns: K,
				filterActionsByColumn: en
			});
			return r ? [t, {
				kind: "expansion",
				record: e,
				content: r
			}] : [t];
		};
		return $n ? $n.flatMap((t) => [{
			kind: "group",
			group: t
		}, ...t.collapsed ? [] : t.records.flatMap(e)]) : wn.flatMap(e);
	}, [
		$n,
		wn,
		Ae,
		be,
		Se,
		V,
		W,
		K,
		en
	]), lr = (0, L.useCallback)((e) => {
		let t = cr[e];
		return t ? t.kind === "group" ? `group:${t.group.key}` : t.kind === "expansion" ? `expand:${t.record.id}` : `row:${t.record.id}` : `row:${e}`;
	}, [cr]), ur = (0, L.useMemo)(() => $r(c), [c]), Q = ti({
		count: cr.length,
		options: ur,
		getItemKey: lr
	}), [dr, fr] = (0, L.useState)({}), pr = (0, L.useRef)(null), [mr, hr] = (0, L.useState)(null), gr = F ? 1 : (R ? 1 : K.length) + +!!j, _r = (0, L.useMemo)(() => R ? ra(K) : null, [R, K]), vr = K.map((e) => e.key).join(" ");
	(0, L.useEffect)(() => {
		if (!ur || F || R) {
			fr({});
			return;
		}
		let e = () => {
			let e = pr.current;
			if (!e) return;
			let t = +!!j, n = {};
			K.forEach((r, i) => {
				let a = e.cells[i + t]?.getBoundingClientRect().width ?? 0;
				a > 0 && (n[r.key] = a);
			}), Object.keys(n).length > 0 && fr(n);
		}, t = requestAnimationFrame(e);
		if (typeof ResizeObserver > "u") return () => cancelAnimationFrame(t);
		let n = new ResizeObserver(e);
		return pr.current?.parentElement && n.observe(pr.current.parentElement), () => {
			cancelAnimationFrame(t), n.disconnect();
		};
	}, [
		ur,
		vr,
		j,
		Ue,
		F,
		R
	]), (0, L.useEffect)(() => {
		if (!mr) return;
		let e = () => mr.style.setProperty("--dt-viewport-w", `${mr.clientWidth}px`);
		if (e(), typeof ResizeObserver > "u") return;
		let t = new ResizeObserver(e);
		return t.observe(mr), () => t.disconnect();
	}, [mr]);
	let yr = (0, L.useCallback)((e) => {
		Q.setScrollEl(e), hr(e), A && (A.current = e);
	}, [Q.setScrollEl, A]), br = (0, L.useMemo)(() => Q.enabled ? Q.virtualItems.flatMap((e) => {
		let t = cr[e.index];
		return t ? [{
			item: t,
			index: e.index
		}] : [];
	}) : cr.map((e, t) => ({
		item: e,
		index: t
	})), [
		Q.enabled,
		Q.virtualItems,
		cr
	]), xr = (0, L.useCallback)((e) => {
		if (!j || Z) return;
		let t = e.filter((e) => j.isRowSelectable?.(e.row) ?? !0), n = new Set(X), r = t.length > 0 && t.every((e) => n.has(e.id));
		for (let e of t) r ? n.delete(e.id) : n.add(e.id);
		Bn(n);
	}, [
		Bn,
		j,
		X,
		Z
	]), Sr = (0, L.useCallback)((e) => {
		En.current && En.current.disconnect(), e && Dn && (En.current = new IntersectionObserver((e) => {
			e[0]?.isIntersecting && Tn();
		}, { rootMargin: "200px" }), En.current.observe(e));
	}, [Tn, Dn]);
	if (F && (be || j)) throw Error("DataTable card rendering cannot be combined with row detail or row selection");
	let Cr = (e, t) => {
		e.preventDefault(), e.stopPropagation();
		let n = e.clientX, r = e.currentTarget.closest("th"), i = (r?.getBoundingClientRect().width ?? 0) || ot[t.key] || co(t), a = wo(t, r?.closest("table") ?? null), o = (e) => {
			let r = lo(t, i + e.clientX - n, a);
			st((e) => ({
				...e,
				[t.key]: r
			}));
		}, s = () => {
			document.removeEventListener("mousemove", o), document.removeEventListener("mouseup", s), document.body.style.cursor = "", document.body.style.userSelect = "";
		};
		document.addEventListener("mousemove", o), document.addEventListener("mouseup", s), document.body.style.cursor = "col-resize", document.body.style.userSelect = "none";
	}, wr = (e, t) => {
		e.preventDefault(), e.stopPropagation();
		let n = e.currentTarget.closest("th"), r = e.currentTarget.closest("table");
		if (!n || !r) return;
		let i = Array.from(n.parentElement?.children ?? []).indexOf(n);
		if (i < 0) return;
		let a = Ja(r, i, t);
		st((e) => ({
			...e,
			[t.key]: a
		}));
	}, Tr = (e) => {
		qr(e) && ut((t) => {
			let n = t[e.key] === !0;
			if (!n && Ut <= 1) return t;
			let r = { ...t };
			return n ? B.has(e.key) ? r[e.key] = !1 : delete r[e.key] : r[e.key] = !0, ao(r, z, B);
		});
	}, Er = () => ut(ao(Object.fromEntries([...B].map((e) => [e, !1])), z, B)), Dr = (e, t) => {
		Wt && (e.preventDefault(), ht(ui(e, t.key)));
	}, Or = (e, t) => {
		e.preventDefault(), e.stopPropagation(), _t(di(e, t));
	}, kr = (e, t, n, r) => {
		let i = r, a = va(n, e, t), o = ya(n, e, t), s = t.filterKey, c = !!s && !!ne && a !== void 0;
		return s && ne && a !== void 0 && (i = /* @__PURE__ */ (0, I.jsx)(ji, {
			value: a,
			...o === void 0 ? {} : { displayValue: o },
			mode: te?.[s]?.[a],
			onChange: (e) => ne({
				key: s,
				value: a,
				mode: e
			}),
			children: i
		})), t.kind === "tags" && en[t.key] && (i = /* @__PURE__ */ (0, I.jsx)(Ti, {
			value: en[t.key],
			children: i
		})), {
			content: i,
			hasCellFilterActions: c
		};
	}, Ar = (e, t, n) => yn({
		to: e,
		draggable: !1,
		onDragStart: (e) => e.preventDefault(),
		className: "hover:underline after:absolute after:inset-0 after:content-[''] [-webkit-user-drag:none]",
		children: n ? /* @__PURE__ */ (0, I.jsx)("span", {
			className: "relative z-10 inline-flex min-w-0 items-center",
			children: t
		}) : t
	}), jr = (e, t) => {
		let n = Ur(e, t), r = t.listRender ?? t.render, i = r ? r(n, e) : Wa(n);
		return {
			empty: r ? i == null || i === !1 || i === "" : n == null || n === "" || Array.isArray(n) && n.length === 0,
			...kr(e, t, n, i)
		};
	}, Mr = (e, t, n) => {
		let r = jr(e, t.title), i = t.status ? jr(e, t.status).content : null, a = t.meta.flatMap((t) => {
			let n = jr(e, t);
			return n.empty ? [] : [{
				key: t.key,
				label: $(t),
				content: n.content
			}];
		});
		return /* @__PURE__ */ (0, I.jsx)(ta, {
			title: n ? Ar(n, r.content, r.hasCellFilterActions) : r.content,
			status: i,
			meta: a
		});
	};
	return /* @__PURE__ */ (0, I.jsx)(Le, {
		density: Yt ?? "comfortable",
		children: /* @__PURE__ */ (0, I.jsxs)("div", {
			ref: et,
			className: f("flex min-h-0 min-w-0 flex-1 flex-col gap-1", l),
			"data-density": Yt,
			"data-layout": R ? "list" : F ? "cards" : "table",
			children: [
				(mn || ir || sr) && /* @__PURE__ */ (0, I.jsx)(Qt, {
					...w,
					...sr ? { overlay: sr } : {},
					...T ? { search: T } : pn ? { search: {
						value: nn,
						onChange: rn,
						placeholder: b
					} } : {},
					...dn ? { timeRange: dn } : {},
					trailing: or,
					filters: fn
				}),
				ke,
				F && !Sn && W.some((e) => e.sortable !== !1) && /* @__PURE__ */ (0, I.jsxs)("div", {
					className: "flex shrink-0 items-center gap-2 px-1 text-xs text-muted-foreground",
					children: [/* @__PURE__ */ (0, I.jsxs)("label", {
						className: "flex items-center gap-1.5",
						children: ["Sort by", /* @__PURE__ */ (0, I.jsxs)("select", {
							"aria-label": "Sort cards by",
							className: "h-7 rounded-md border border-input bg-background px-2 text-foreground",
							value: Y?.key ?? "",
							onChange: (e) => {
								let t = e.target.value;
								t ? C ? C({
									key: t,
									dir: "asc"
								}) : xn(t) : C?.(null);
							},
							children: [/* @__PURE__ */ (0, I.jsx)("option", {
								value: "",
								children: "Default order"
							}), W.filter((e) => e.sortable !== !1).map((e) => /* @__PURE__ */ (0, I.jsx)("option", {
								value: e.key,
								children: $(e)
							}, e.key))]
						})]
					}), Y && /* @__PURE__ */ (0, I.jsx)("button", {
						type: "button",
						className: "h-7 rounded-md border border-input px-2 text-foreground hover:bg-accent",
						onClick: () => {
							C ? C({
								key: Y.key,
								dir: Y.dir === "asc" ? "desc" : "asc"
							}) : xn(Y.key);
						},
						children: Y.dir === "asc" ? "Ascending" : "Descending"
					})]
				}),
				/* @__PURE__ */ (0, I.jsxs)("div", {
					className: "relative flex min-h-0 max-w-full flex-1 flex-col",
					children: [
						r && t == null ? /* @__PURE__ */ (0, I.jsx)(p, {
							"data-testid": "data-table-loading-bar",
							className: "rounded-t-md"
						}) : null,
						/* @__PURE__ */ (0, I.jsx)("div", {
							ref: yr,
							"data-testid": "data-table-scroll",
							className: f("min-h-0 max-w-full flex-1 overflow-auto overscroll-x-contain rounded-md border border-border bg-background", u),
							"aria-busy": r && t == null || void 0,
							children: /* @__PURE__ */ (0, I.jsxs)("table", {
								className: f(F || R ? "w-full text-left text-sm" : "w-max min-w-full text-left text-sm", F || R || Object.keys(dr).length > 0 ? "table-fixed" : "table-auto"),
								children: [
									F ? /* @__PURE__ */ (0, I.jsx)("colgroup", { children: /* @__PURE__ */ (0, I.jsx)("col", {}) }) : R ? /* @__PURE__ */ (0, I.jsxs)("colgroup", { children: [j ? /* @__PURE__ */ (0, I.jsx)("col", { className: "w-10" }) : null, /* @__PURE__ */ (0, I.jsx)("col", {})] }) : /* @__PURE__ */ (0, I.jsxs)("colgroup", { children: [j && t == null ? /* @__PURE__ */ (0, I.jsx)("col", { className: "w-10" }) : null, K.map((e) => /* @__PURE__ */ (0, I.jsx)("col", {
										style: t == null ? qa(e, ot, dr) : void 0,
										className: (e.shrink || e.maxWidthChars !== void 0) && !e.grow && t == null ? "w-px" : void 0
									}, e.key))] }),
									F ? /* @__PURE__ */ (0, I.jsx)("thead", {
										className: "sr-only",
										children: /* @__PURE__ */ (0, I.jsx)("tr", { children: /* @__PURE__ */ (0, I.jsx)("th", {
											scope: "col",
											children: "Results"
										}) })
									}) : R ? /* @__PURE__ */ (0, I.jsx)("thead", {
										className: j && An && t == null ? "border-b border-border bg-muted text-xs text-muted-foreground" : "sr-only",
										children: /* @__PURE__ */ (0, I.jsxs)("tr", { children: [j ? /* @__PURE__ */ (0, I.jsx)("th", {
											className: f("w-10 text-center", pa),
											children: An ? /* @__PURE__ */ (0, I.jsx)("input", {
												ref: In,
												type: "checkbox",
												"aria-label": "Select all visible rows",
												checked: Pn,
												disabled: !!Z || kn.length === 0,
												onChange: Hn,
												className: "size-3.5 rounded border-border accent-primary"
											}) : null
										}) : null, /* @__PURE__ */ (0, I.jsx)("th", {
											scope: "col",
											className: f("font-medium", pa),
											children: j && An ? "Select all" : "Results"
										})] })
									}) : /* @__PURE__ */ (0, I.jsx)("thead", {
										className: "sticky top-0 z-10 bg-muted shadow-[0_1px_0_0_var(--tw-shadow-color)] shadow-border",
										children: /* @__PURE__ */ (0, I.jsxs)("tr", {
											ref: pr,
											className: "border-b border-border text-xs text-muted-foreground",
											children: [j && t == null ? /* @__PURE__ */ (0, I.jsx)("th", {
												className: f("w-10 text-center", pa),
												children: An ? /* @__PURE__ */ (0, I.jsx)("input", {
													ref: In,
													type: "checkbox",
													"aria-label": "Select all visible rows",
													checked: Pn,
													disabled: !!Z || kn.length === 0,
													onChange: Hn,
													className: "size-3.5 rounded border-border accent-primary"
												}) : null
											}) : null, K.map((e) => /* @__PURE__ */ (0, I.jsxs)("th", {
												"aria-sort": e.sortable === !1 || Sn ? void 0 : Y?.key === e.key ? Y.dir === "asc" ? "ascending" : "descending" : "none",
												className: f("group/header relative whitespace-nowrap font-medium", pa, go(e.align), Ne && e.resizable !== !1 && "select-none", e.headerClassName),
												onContextMenu: (t) => Dr(t, e),
												children: [/* @__PURE__ */ (0, I.jsxs)("div", {
													className: f("flex min-w-0 items-center gap-1", _o(e.align), Ne && e.resizable !== !1 && "pr-2"),
													children: [/* @__PURE__ */ (0, I.jsx)("span", {
														className: "min-w-0",
														children: e.sortable === !1 || Sn ? /* @__PURE__ */ (0, I.jsx)("span", {
															...Sn && e.sortable !== !1 ? { title: "Sorting is served by the query while this table is paged by the server" } : {},
															children: e.label
														}) : /* @__PURE__ */ (0, I.jsx)(hi, {
															active: Y?.key === e.key,
															...Y?.key === e.key ? { dir: Y.dir } : {},
															...e.align ? { align: e.align } : {},
															onClick: () => xn(e.key),
															children: e.label
														})
													}), gn && (J.has(e.key) || un?.key === e.key) && /* @__PURE__ */ (0, I.jsx)(Da, {
														column: e,
														active: J.has(e.key) ? Bt(J.get(e.key)) : !!(un?.range.from || un?.range.to),
														onOpen: (t) => Or(t, e.key)
													})]
												}), Ne && e.resizable !== !1 && /* @__PURE__ */ (0, I.jsx)("span", {
													role: "separator",
													"aria-label": `Resize ${$(e)} column`,
													"aria-orientation": "vertical",
													className: "absolute right-0 top-0 hidden h-full w-3 cursor-col-resize touch-none items-center justify-center border-r border-border/70 bg-gradient-to-l from-border/30 to-transparent transition-colors hover:border-primary hover:from-primary/20 md:flex",
													onClick: (e) => {
														e.preventDefault(), e.stopPropagation();
													},
													onDoubleClick: (t) => wr(t, e),
													onMouseDown: (t) => Cr(t, e),
													children: /* @__PURE__ */ (0, I.jsx)("span", {
														"aria-hidden": !0,
														className: "h-4 w-0.5 rounded-full bg-border transition-colors group-hover/header:bg-primary/70"
													})
												})]
											}, e.key))]
										})
									}),
									/* @__PURE__ */ (0, I.jsxs)("tbody", {
										ref: Q.setTbodyEl,
										children: [t == null ? r && wn.length === 0 ? /* @__PURE__ */ (0, I.jsx)(Ta, {
											columns: R ? K.slice(0, 1) : K,
											rowCount: o,
											message: a,
											selection: !!j
										}) : _n.length === 0 ? /* @__PURE__ */ (0, I.jsx)("tr", { children: /* @__PURE__ */ (0, I.jsx)("td", {
											colSpan: gr,
											className: "px-4 py-10 text-center text-sm text-muted-foreground",
											children: s
										}) }) : /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [
											Q.enabled && Q.spacers.top > 0 && /* @__PURE__ */ (0, I.jsx)("tr", {
												"aria-hidden": !0,
												"data-virtual-spacer": "top",
												children: /* @__PURE__ */ (0, I.jsx)("td", {
													colSpan: gr,
													style: {
														height: Q.spacers.top,
														padding: 0,
														border: 0
													}
												})
											}),
											br.map(({ item: e, index: t }) => {
												let n = Q.enabled ? {
													ref: Q.virtualizer.measureElement,
													"data-index": t
												} : {};
												if (e.kind === "expansion") return /* @__PURE__ */ (0, I.jsx)("tr", {
													...n,
													children: /* @__PURE__ */ (0, I.jsx)("td", {
														colSpan: gr,
														className: "bg-muted/40 p-density-3",
														children: /* @__PURE__ */ (0, I.jsx)("div", {
															"data-testid": "data-table-expansion",
															className: "sticky left-density-3 w-[calc(var(--dt-viewport-w)-2*var(--spacing-density-3))] overflow-x-auto rounded-md border border-border bg-background p-density-3",
															children: e.content
														})
													})
												}, `expand:${e.record.id}`);
												if (e.kind === "group") return /* @__PURE__ */ (0, I.jsx)(wa, {
													...Q.enabled ? {
														rowRef: Q.virtualizer.measureElement,
														dataIndex: t
													} : {},
													label: e.group.label,
													meta: e.group.meta,
													metaAlign: Vt?.metaAlign ?? "end",
													...Vt?.metaClassName ? { metaClassName: Vt.metaClassName } : {},
													count: e.group.records.length,
													colSpan: gr,
													collapsed: e.group.collapsed,
													onToggleCollapsed: () => Xn((t) => ({
														...t,
														[Zn]: {
															...t[Zn],
															groups: {
																...t[Zn]?.groups,
																[e.group.key]: !e.group.collapsed
															}
														}
													})),
													...j && An ? { selection: {
														selectableCount: e.group.records.filter((e) => j.isRowSelectable?.(e.row) ?? !0).length,
														selectedCount: Z ? e.group.records.filter((e) => j.isRowSelectable?.(e.row) ?? !0).length : e.group.records.filter((e) => (j.isRowSelectable?.(e.row) ?? !0) && X.has(e.id)).length,
														disabled: !!Z,
														onToggle: () => xr(e.group.records)
													} } : {}
												}, `group:${e.group.key}`);
												let r = e.record;
												if (F) return /* @__PURE__ */ (0, I.jsx)("tr", {
													...n,
													className: "align-top",
													children: /* @__PURE__ */ (0, I.jsx)("td", {
														className: "border-b border-border/60 p-density-2",
														children: F(r.row)
													})
												}, r.id);
												let i = ye?.(r.row), a = Se ? Se.includes(r.id) : V[r.id] ?? !1, o = (be?.(r.row, {
													columns: W,
													visibleColumns: K,
													filterActionsByColumn: en
												}) ?? null) !== null, s = o && Ae === "row", c = o && Ae === "dialog", l = _e?.(r.row) ?? !!ge, u = j?.isRowSelectable?.(r.row) ?? !0, d = !!j?.toggleOnRowClick && u && !Z, p = !!i || l || o || d, m = () => {
													d && Vn(r), s && (Se ? Ce?.(a ? Se.filter((e) => e !== r.id) : [...Se, r.id]) : Dt((e) => ({
														...e,
														[r.id]: !e[r.id]
													}))), c && kt(r), l && ge?.(r.row);
												};
												return /* @__PURE__ */ (0, I.jsx)(L.Fragment, { children: /* @__PURE__ */ (0, I.jsxs)("tr", {
													...n,
													"aria-expanded": s ? a : void 0,
													"aria-selected": oe === void 0 ? void 0 : r.id === oe,
													className: f("relative border-b border-border/60 align-top", p && "cursor-pointer hover:bg-accent/40", p && !i && "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring", (Z && u || X.has(r.id) || oe != null && r.id === oe) && "bg-accent/50", ce?.(r.row)),
													tabIndex: p && !i ? 0 : void 0,
													onClick: m,
													onKeyDown: (e) => {
														i || e.target !== e.currentTarget || (e.key === "Enter" || e.key === " ") && (e.preventDefault(), m());
													},
													children: [j ? /* @__PURE__ */ (0, I.jsx)("td", {
														className: f("relative z-10 w-10 text-center", ma),
														onClick: (e) => e.stopPropagation(),
														children: /* @__PURE__ */ (0, I.jsx)("input", {
															type: "checkbox",
															"aria-label": `Select row ${r.id}`,
															checked: !!Z && u || X.has(r.id),
															disabled: !!Z || !u,
															onChange: () => Vn(r),
															className: "size-3.5 rounded border-border accent-primary"
														})
													}) : null, _r ? /* @__PURE__ */ (0, I.jsx)("td", {
														className: "min-w-0 border-0 px-density-3 py-density-2",
														children: Mr(r.row, _r, i)
													}) : K.map((e, t) => {
														let n = Ur(r.row, e), { content: a, hasCellFilterActions: o } = kr(r.row, e, n, e.render ? e.render(n, r.row) : Wa(n));
														return /* @__PURE__ */ (0, I.jsx)("td", {
															className: f(ma, go(e.align), e.cellClassName),
															style: yo(e, ot[e.key]),
															children: /* @__PURE__ */ (0, I.jsx)(ja, {
																column: e,
																children: i && t === 0 ? Ar(i, a, o) : a
															})
														}, e.key);
													})]
												}) }, r.id);
											}),
											Q.enabled && Q.spacers.bottom > 0 && /* @__PURE__ */ (0, I.jsx)("tr", {
												"aria-hidden": !0,
												"data-virtual-spacer": "bottom",
												children: /* @__PURE__ */ (0, I.jsx)("td", {
													colSpan: gr,
													style: {
														height: Q.spacers.bottom,
														padding: 0,
														border: 0
													}
												})
											})
										] }) : /* @__PURE__ */ (0, I.jsx)(Ea, {
											colSpan: gr,
											error: t
										}), t == null && Dn && /* @__PURE__ */ (0, I.jsx)("tr", {
											ref: Sr,
											"aria-hidden": !0,
											children: /* @__PURE__ */ (0, I.jsx)("td", {
												colSpan: gr,
												className: "p-density-2 text-center text-xs text-muted-foreground",
												children: On
											})
										})]
									})
								]
							})
						}),
						!F && !R && /* @__PURE__ */ (0, I.jsx)(ea, { scroll: mr })
					]
				}),
				Jn !== null && /* @__PURE__ */ (0, I.jsx)("div", {
					className: "shrink-0 px-1 text-xs text-muted-foreground",
					children: Jn
				}),
				t == null && O ? /* @__PURE__ */ (0, I.jsx)(Ca, {
					pagination: O,
					visibleRowCount: bn.length,
					infinite: !!k
				}) : null,
				Ae === "dialog" && be && /* @__PURE__ */ (0, I.jsx)(we, {
					open: Ot !== null,
					onClose: () => kt(null),
					size: Me,
					...Ot ? { title: typeof je == "function" ? je(Ot.row) : je } : {},
					children: Ot ? be(Ot.row, {
						columns: W,
						visibleColumns: K,
						filterActionsByColumn: en
					}) : null
				}),
				mt && Jt && vt && /* @__PURE__ */ (0, I.jsx)(mi, {
					open: !0,
					columns: W,
					hiddenColumns: lt,
					activeColumnKey: mt.columnKey,
					actions: Cn,
					showColumnVisibilityControl: Wt,
					showDensityControl: Gt,
					showThemeControl: Ze,
					themeMenuValue: Ye,
					densityOverride: Yt,
					visibleHideableColumnCount: Ut,
					onToggle: Tr,
					onShowAll: Er,
					onDensityChange: hn,
					...Xe ? { onThemeChange: Xe } : {},
					onClose: () => ht(null)
				}),
				mt && Jt && !vt && /* @__PURE__ */ (0, I.jsx)(Aa, {
					columns: W,
					hiddenColumns: lt,
					anchor: mt,
					actions: Cn,
					showColumnVisibilityControl: Wt,
					showDensityControl: Gt,
					showThemeControl: Ze,
					themeMenuValue: Ye,
					densityOverride: Yt,
					visibleHideableColumnCount: Ut,
					onToggle: Tr,
					onShowAll: Er,
					onDensityChange: hn,
					...Xe ? { onThemeChange: Xe } : {},
					onClose: () => ht(null)
				}),
				gt && /* @__PURE__ */ (0, I.jsx)(Oa, {
					filter: J.get(gt.columnKey ?? ""),
					...un && un.key === gt.columnKey ? { timeRange: un.range } : {},
					anchor: gt,
					onClose: () => _t(null)
				})
			]
		})
	});
}
function va(e, t, n) {
	let r = n.serverFilterValue ? n.serverFilterValue(e, t) : e;
	switch (typeof r) {
		case "string": return r || void 0;
		case "number":
		case "boolean": return String(r);
		default: return;
	}
}
function ya(e, t, n) {
	let r = n.serverFilterLabel ? n.serverFilterLabel(e, t) : e;
	switch (typeof r) {
		case "string": return r || void 0;
		case "number":
		case "boolean": return String(r);
		default: return;
	}
}
var ba = [
	5,
	10,
	25,
	50,
	100,
	200
];
function xa(e) {
	let [t, n] = (0, L.useState)([]), r = e?.current, i = r == null ? 0 : Math.max(t.indexOf(r) + 1, 1);
	return {
		page: i,
		push: (e) => n((t) => [...t.slice(0, i), e]),
		previous: () => i <= 1 ? void 0 : t[i - 2]
	};
}
function Sa({ noun: e, loading: t, total: n, selectedCount: r, nextScope: i, onClear: a }) {
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		role: "status",
		"data-testid": "data-table-selection-scope",
		className: "flex flex-wrap items-center gap-density-2 text-xs text-muted-foreground",
		children: [
			/* @__PURE__ */ (0, I.jsx)("span", { children: r >= n ? `All ${n.toLocaleString()} ${e} selected.` : `${r.toLocaleString()} of ${n.toLocaleString()} ${e} selected.` }),
			i ? /* @__PURE__ */ (0, I.jsx)("button", {
				type: "button",
				className: "rounded-md border border-border bg-background px-2 py-0.5 font-medium text-foreground hover:bg-accent disabled:cursor-not-allowed disabled:opacity-50",
				disabled: t,
				onClick: i.onSelectAll,
				children: t ? "Selecting…" : i.label ?? `Select all ${i.total.toLocaleString()} ${e}`
			}) : null,
			/* @__PURE__ */ (0, I.jsx)("button", {
				type: "button",
				className: "rounded-md border border-border bg-background px-2 py-0.5 font-medium text-foreground hover:bg-accent",
				onClick: a,
				children: "Clear selection"
			})
		]
	});
}
function Ca({ pagination: e, visibleRowCount: t, infinite: n = !1 }) {
	let { page: r, pageSize: a, total: o, totalRelation: s, cursor: c, onPageChange: u, onPageSizeChange: d } = e, p = Array.from(/* @__PURE__ */ new Set([...e.pageSizeOptions ?? ba, a])).sort((e, t) => e - t), m = xa(c), h = c ? m.page : Math.max(0, r), g = s === "gte", _ = o != null && a > 0 && !g && !c ? Math.max(1, Math.ceil(o / a)) : void 0, v = h === 0, y = c ? c.next == null : e.hasMore == null ? _ == null ? t < a : h >= _ - 1 : !e.hasMore, b = t > 0, S = o === 0 || !b ? 0 : n ? 1 : h * a + 1, C = o != null && b ? Math.min(g ? Infinity : o, S + Math.max(t - 1, 0)) : t, ee = o == null ? `${t} row${t === 1 ? "" : "s"}` : `${S}-${C} of ${g ? `~${o}+` : o}`, w = !n && (c != null || u != null), T = () => {
		c ? c.onCursorChange(m.previous()) : u?.(Math.max(0, h - 1));
	}, E = () => {
		c ? c.next != null && (m.push(c.next), c.onCursorChange(c.next)) : u?.(h + 1);
	}, D = i(Te("sm"));
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		className: "flex min-h-9 shrink-0 flex-wrap items-center justify-between gap-x-2 gap-y-1 border-t border-border/70 px-1 pt-2 text-xs text-muted-foreground max-sm:flex-nowrap sm:gap-3",
		children: [/* @__PURE__ */ (0, I.jsx)("div", {
			"aria-live": "polite",
			className: "min-w-0 truncate whitespace-nowrap",
			children: ee
		}), /* @__PURE__ */ (0, I.jsxs)("div", {
			className: "flex items-center gap-2 max-sm:flex-nowrap sm:flex-wrap sm:gap-3",
			children: [/* @__PURE__ */ (0, I.jsxs)("label", {
				className: "flex items-center gap-1.5",
				children: [/* @__PURE__ */ (0, I.jsx)("span", {
					className: "max-sm:sr-only",
					children: "Rows per page"
				}), /* @__PURE__ */ (0, I.jsx)("select", {
					className: "h-9 rounded-md border border-border bg-background px-2 text-xs text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring sm:h-7",
					value: a,
					onChange: (e) => d(Number(e.target.value)),
					children: p.map((e) => /* @__PURE__ */ (0, I.jsx)("option", {
						value: e,
						children: e
					}, e))
				})]
			}), w ? /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [
				/* @__PURE__ */ (0, I.jsx)("span", {
					className: f("text-center", !D && "min-w-20"),
					title: `Page ${h + 1}${_ == null ? "" : ` of ${_}`}`,
					children: D ? `${h + 1}${_ == null ? "" : `/${_}`}` : `Page ${h + 1}${_ == null ? "" : ` of ${_}`}`
				}),
				/* @__PURE__ */ (0, I.jsx)("button", {
					type: "button",
					className: "inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-md border border-border bg-background text-foreground hover:bg-accent disabled:cursor-not-allowed disabled:opacity-50 sm:h-7 sm:w-7",
					"aria-label": "Previous page",
					title: "Previous page",
					disabled: v,
					onClick: T,
					children: /* @__PURE__ */ (0, I.jsx)(l, { icon: De })
				}),
				/* @__PURE__ */ (0, I.jsx)("button", {
					type: "button",
					className: "inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-md border border-border bg-background text-foreground hover:bg-accent disabled:cursor-not-allowed disabled:opacity-50 sm:h-7 sm:w-7",
					"aria-label": "Next page",
					title: "Next page",
					disabled: y,
					onClick: E,
					children: /* @__PURE__ */ (0, I.jsx)(l, { icon: x })
				})
			] }) : null]
		})]
	});
}
function wa({ label: e, meta: t, metaAlign: n, metaClassName: r, count: i, colSpan: a, collapsed: o, onToggleCollapsed: s, selection: c, rowRef: u, dataIndex: d }) {
	let p = !!c && c.selectableCount > 0 && c.selectedCount === c.selectableCount, m = !!c && c.selectedCount > 0 && !p, h = (0, L.useRef)(null);
	return (0, L.useEffect)(() => {
		h.current && (h.current.indeterminate = m);
	}, [m]), /* @__PURE__ */ (0, I.jsx)("tr", {
		ref: u,
		"data-index": d,
		className: "border-b border-border/60 bg-muted/40",
		children: /* @__PURE__ */ (0, I.jsx)("td", {
			colSpan: a,
			className: "px-density-2 py-density-1",
			children: /* @__PURE__ */ (0, I.jsxs)("div", {
				className: "flex items-center gap-2",
				children: [
					c ? /* @__PURE__ */ (0, I.jsx)("input", {
						ref: h,
						type: "checkbox",
						"aria-label": `Select group ${typeof e == "string" ? e : i}`,
						checked: p,
						disabled: c.disabled || c.selectableCount === 0,
						onChange: c.onToggle,
						className: "size-3.5 rounded border-border accent-primary"
					}) : null,
					/* @__PURE__ */ (0, I.jsxs)("button", {
						type: "button",
						"aria-expanded": !o,
						onClick: s,
						className: f("flex min-w-0 items-center gap-1.5 text-left text-sm font-semibold text-foreground hover:text-primary", n === "end" && "flex-1"),
						children: [
							/* @__PURE__ */ (0, I.jsx)(l, {
								icon: o ? Ee : A,
								className: "shrink-0 text-muted-foreground"
							}),
							/* @__PURE__ */ (0, I.jsx)("span", {
								className: "truncate",
								children: e
							}),
							/* @__PURE__ */ (0, I.jsx)("span", {
								className: "shrink-0 font-normal text-muted-foreground",
								children: i
							})
						]
					}),
					t ? /* @__PURE__ */ (0, I.jsx)("div", {
						className: f("shrink-0 text-sm text-muted-foreground", r),
						children: t
					}) : null
				]
			})
		})
	});
}
function Ta({ columns: e, rowCount: t, message: n, selection: r }) {
	let i = Math.max(1, t), a = Math.max(1, e.length + +!!r);
	return /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [/* @__PURE__ */ (0, I.jsx)("tr", {
		className: "border-b border-border/60 bg-muted/20",
		children: /* @__PURE__ */ (0, I.jsxs)("td", {
			colSpan: a,
			className: f(ma, "p-0"),
			children: [/* @__PURE__ */ (0, I.jsx)("div", {
				className: "h-0.5 w-full overflow-hidden bg-muted",
				children: /* @__PURE__ */ (0, I.jsx)("div", { className: "h-full w-1/2 animate-pulse rounded-full bg-primary/70" })
			}), /* @__PURE__ */ (0, I.jsxs)("div", {
				className: "flex items-center gap-2 px-3 py-2 text-xs text-muted-foreground",
				children: [/* @__PURE__ */ (0, I.jsx)("span", {
					"aria-hidden": !0,
					className: "h-3 w-3 animate-spin rounded-full border-2 border-primary/30 border-t-primary"
				}), /* @__PURE__ */ (0, I.jsx)("span", { children: n })]
			})]
		})
	}), Array.from({ length: i }).map((t, n) => /* @__PURE__ */ (0, I.jsxs)("tr", {
		className: "border-b border-border/60",
		children: [r ? /* @__PURE__ */ (0, I.jsx)("td", {
			className: f("w-10", ma),
			children: /* @__PURE__ */ (0, I.jsx)("span", { className: "mx-auto block size-3.5 animate-pulse rounded bg-muted" })
		}) : null, e.map((e, t) => /* @__PURE__ */ (0, I.jsx)("td", {
			className: f(ma, go(e.align), e.cellClassName),
			style: yo(e, void 0),
			children: /* @__PURE__ */ (0, I.jsx)(ja, {
				column: e,
				children: /* @__PURE__ */ (0, I.jsx)("span", {
					"aria-hidden": !0,
					className: f("block h-3 animate-pulse rounded-full bg-muted", vo(t))
				})
			})
		}, e.key))]
	}, n))] });
}
function Ea({ colSpan: e, error: t }) {
	return /* @__PURE__ */ (0, I.jsx)("tr", {
		className: "border-b border-border/60",
		children: /* @__PURE__ */ (0, I.jsx)("td", {
			colSpan: Math.max(1, e),
			className: f(ma, "p-density-3"),
			children: /* @__PURE__ */ (0, I.jsx)("div", {
				role: "alert",
				className: "w-0 min-w-full overflow-hidden",
				children: t
			})
		})
	});
}
function Da({ column: e, active: t, onOpen: n }) {
	return /* @__PURE__ */ (0, I.jsx)("button", {
		type: "button",
		"aria-label": `Open ${$(e)} column filter`,
		"aria-haspopup": "dialog",
		"aria-pressed": t,
		className: f("inline-flex h-5 w-5 shrink-0 items-center justify-center rounded text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring", t && "bg-accent text-foreground"),
		onClick: n,
		children: /* @__PURE__ */ (0, I.jsx)("span", {
			"data-filter-icon-state": t ? "filled" : "outline",
			className: "inline-flex",
			children: /* @__PURE__ */ (0, I.jsx)(l, {
				icon: t ? Lt : U,
				className: "text-xs"
			})
		})
	});
}
function Oa({ filter: e, timeRange: t, anchor: n, onClose: r }) {
	let i = pi(n);
	if (!e && !t) return null;
	let a = e?.label ?? "Time range", o = !!(t?.from || t?.to);
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		ref: i.ref,
		role: "dialog",
		"aria-label": `${a} column filter`,
		className: "z-50 max-w-[calc(100vw-1rem)] overflow-auto rounded-md border border-border bg-popover p-2 text-popover-foreground shadow-lg shadow-black/5",
		style: i.style,
		onClick: (e) => e.stopPropagation(),
		onContextMenu: (e) => e.preventDefault(),
		children: [/* @__PURE__ */ (0, I.jsxs)("div", {
			className: "mb-2 flex items-center justify-between gap-3",
			children: [/* @__PURE__ */ (0, I.jsx)("div", {
				className: "truncate text-xs font-semibold uppercase tracking-wide text-muted-foreground",
				children: a
			}), /* @__PURE__ */ (0, I.jsxs)("div", {
				className: "flex items-center gap-1",
				children: [
					e && /* @__PURE__ */ (0, I.jsx)("button", {
						type: "button",
						className: "rounded px-1.5 py-0.5 text-xs text-primary transition-colors hover:bg-accent focus:bg-accent focus:outline-none disabled:text-muted-foreground",
						onClick: () => G(e),
						disabled: !Bt(e),
						children: "Clear all"
					}),
					t && /* @__PURE__ */ (0, I.jsx)("button", {
						type: "button",
						className: "rounded px-1.5 py-0.5 text-xs text-primary transition-colors hover:bg-accent focus:bg-accent focus:outline-none disabled:text-muted-foreground",
						onClick: () => t.onApply("", ""),
						disabled: !o,
						children: "Clear all"
					}),
					/* @__PURE__ */ (0, I.jsx)("button", {
						type: "button",
						"aria-label": "Close column filter",
						title: "Close",
						className: "inline-flex h-6 w-6 items-center justify-center rounded text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:outline-none",
						onClick: r,
						children: /* @__PURE__ */ (0, I.jsx)(l, {
							icon: u,
							className: "text-sm"
						})
					})
				]
			})]
		}), /* @__PURE__ */ (0, I.jsxs)("div", {
			className: "flex flex-col gap-2",
			children: [e && /* @__PURE__ */ (0, I.jsx)(en, {
				filter: e,
				chrome: "embedded"
			}), t && /* @__PURE__ */ (0, I.jsx)(bn, {
				kind: "time",
				label: "Time range",
				...t
			})]
		})]
	});
}
function ka({ opensSheet: e, onOpen: t }) {
	return /* @__PURE__ */ (0, I.jsx)("button", {
		type: "button",
		"aria-label": "Open column menu",
		"aria-haspopup": e ? "dialog" : "menu",
		className: "inline-flex h-8 w-8 max-sm:h-9 max-sm:w-9 items-center justify-center rounded-md border border-input bg-background text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2",
		onClick: (e) => {
			e.stopPropagation(), t(e);
		},
		children: /* @__PURE__ */ (0, I.jsx)(l, {
			icon: Fr,
			className: "text-sm"
		})
	});
}
function Aa({ columns: e, hiddenColumns: t, anchor: n, actions: r, showColumnVisibilityControl: i, showDensityControl: a, showThemeControl: o, themeMenuValue: s, densityOverride: c, visibleHideableColumnCount: u, onToggle: d, onShowAll: p, onDensityChange: m, onThemeChange: h, onClose: g }) {
	let _ = n.columnKey ? e.find((e) => e.key === n.columnKey) : void 0, v = _ && qr(_) && u > 1, y = r.length > 0, b = pi(n);
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		ref: b.ref,
		role: "menu",
		"aria-label": "Column menu",
		className: "z-50 min-w-[16rem] max-w-[calc(100vw-1rem)] overflow-auto rounded-md border border-border bg-popover p-1.5 text-popover-foreground shadow-lg shadow-black/5",
		style: b.style,
		onClick: (e) => e.stopPropagation(),
		onContextMenu: (e) => e.preventDefault(),
		children: [
			i && /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [
				/* @__PURE__ */ (0, I.jsxs)("div", {
					className: "flex items-center justify-between gap-3 px-2 py-1.5 text-xs font-medium text-muted-foreground",
					children: [/* @__PURE__ */ (0, I.jsx)("span", { children: "Columns" }), /* @__PURE__ */ (0, I.jsx)("button", {
						type: "button",
						className: "rounded px-1.5 py-0.5 text-xs text-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:outline-none",
						onClick: p,
						children: "Show all"
					})]
				}),
				_ && /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [/* @__PURE__ */ (0, I.jsxs)("button", {
					type: "button",
					role: "menuitem",
					disabled: !v,
					className: f("flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm transition-colors hover:bg-accent hover:text-accent-foreground focus:bg-accent focus:outline-none", !v && "cursor-not-allowed opacity-50"),
					onClick: () => {
						v && (d(_), g());
					},
					children: [/* @__PURE__ */ (0, I.jsx)(l, {
						icon: be,
						className: "text-sm text-muted-foreground"
					}), /* @__PURE__ */ (0, I.jsxs)("span", { children: ["Hide ", $(_)] })]
				}), /* @__PURE__ */ (0, I.jsx)("div", { className: "my-1 h-px bg-border" })] }),
				/* @__PURE__ */ (0, I.jsx)("div", {
					className: "max-h-72 overflow-auto",
					children: e.map((e) => {
						let n = qr(e), r = t[e.key] !== !0, i = !n || r && u <= 1;
						return /* @__PURE__ */ (0, I.jsxs)("label", {
							className: f("flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-sm transition-colors hover:bg-accent hover:text-accent-foreground", i && "cursor-not-allowed opacity-50"),
							children: [/* @__PURE__ */ (0, I.jsx)("input", {
								type: "checkbox",
								className: "h-4 w-4 rounded border-border",
								checked: r,
								disabled: i,
								onChange: () => d(e)
							}), /* @__PURE__ */ (0, I.jsx)("span", {
								className: "truncate",
								children: $(e)
							})]
						}, e.key);
					})
				})
			] }),
			a && /* @__PURE__ */ (0, I.jsx)(oi, {
				densityOverride: c,
				separated: i,
				onDensityChange: m
			}),
			y && /* @__PURE__ */ (0, I.jsx)(ii, {
				actions: r,
				separated: i || a,
				onClose: g
			}),
			o && h && /* @__PURE__ */ (0, I.jsx)(li, {
				value: s ?? "system",
				separated: i || a || y,
				onChange: h
			})
		]
	});
}
function ja({ column: e, children: t }) {
	return /* @__PURE__ */ (0, I.jsx)("div", {
		className: f(To(e), go(e.align)),
		children: t
	});
}
function Ma(e, t) {
	let n = Ur(e, t);
	return t.sortValue ? t.sortValue(n, e) : n;
}
function Na(e, t) {
	return Pa(Wr(e, t));
}
function Pa(e) {
	if (Array.isArray(e)) return e.flatMap((e) => Pa(e));
	let t = mo(e);
	return t == null ? [] : [t];
}
function Fa(e, t, n) {
	let r = { ...e };
	return n.trim() ? r[t] = n : delete r[t], r;
}
function Ia(e, t, n) {
	let r = { ...e };
	return Object.keys(n).length > 0 ? r[t] = n : delete r[t], r;
}
function La(e, t, n) {
	let r = { ...e }, i = String(n.min ?? "").trim() !== "", a = String(n.max ?? "").trim() !== "";
	return i || a ? r[t] = n : delete r[t], r;
}
function Ra(e, t) {
	return Ua(e, t, "text", (e) => !String(e ?? "").trim());
}
function za(e, t) {
	let n = new Set(t.filter((e) => e.kind === "multi" || e.kind === "nested-multi").map((e) => e.column.key));
	return Object.fromEntries(Object.entries(e).filter(([e, t]) => n.has(e) && Object.keys(t).length > 0));
}
function Ba(e, t) {
	let n = new Set(t.filter((e) => e.kind === "number" || e.kind === "duration").map((e) => e.column.key));
	return Object.fromEntries(Object.entries(e).filter(([e, t]) => n.has(e) && (String(t.min ?? "").trim() || String(t.max ?? "").trim())));
}
var Va = {
	ns: 1e-6,
	us: .001,
	ms: 1,
	s: 1e3,
	m: 6e4,
	h: 36e5
};
function Ha(e, t, n) {
	let r = mo(e);
	return r == null ? null : r * Va[t ?? n ?? "ms"] / Va[n ?? "ms"];
}
function Ua(e, t, n, r) {
	let i = new Set(t.filter((e) => e.kind === n).map((e) => e.column.key));
	return Object.fromEntries(Object.entries(e).filter(([e, t]) => i.has(e) && !r(t)));
}
function Wa(e) {
	return e == null || e === "" ? /* @__PURE__ */ (0, I.jsx)("span", {
		className: "text-muted-foreground",
		children: "—"
	}) : typeof e == "boolean" ? e ? "True" : "False" : typeof e == "object" ? JSON.stringify(e) : String(e);
}
function Ga(e, t) {
	let n = /* @__PURE__ */ new Map();
	for (let r of e) {
		let { key: e } = xi(r.value, t), i = n.get(e) ?? [];
		i.push(r), n.set(e, i);
	}
	return Array.from(n.entries()).sort(([e], [t]) => e === "" && t !== "" ? 1 : t === "" && e !== "" ? -1 : e.localeCompare(t)).map(([e, t]) => ({
		groupKey: e,
		label: e === "" ? "Other" : e,
		options: t
	}));
}
function Ka(e, t) {
	if (!e.kind) return e;
	if (e.kind === "timestamp") {
		let n = t ?? "iso";
		return {
			...e,
			render: e.render ?? ((t) => /* @__PURE__ */ (0, I.jsx)(_i, {
				value: t,
				format: n,
				showTitleOnHover: e.timestamp?.alwaysShowFullOnHover !== !1
			})),
			sortValue: e.sortValue ?? ((e) => ve(e)?.getTime() ?? null),
			filterValue: e.filterValue ?? ((e) => {
				let t = ve(e);
				return t ? t.toISOString() : "";
			})
		};
	}
	if (e.kind === "tags") {
		let t = e.tags, n = t?.separator ?? "=";
		return {
			...e,
			render: e.render ?? ((e) => /* @__PURE__ */ (0, I.jsx)(ki, {
				tags: vi(e, n),
				maxVisible: t?.maxVisible ?? 3
			})),
			filterValue: e.filterValue ?? ((e) => bi(e, n)),
			sortValue: e.sortValue ?? ((e) => bi(e, n).length)
		};
	}
	if (e.kind === "status") {
		let t = e.status, n = t?.map ?? ((e) => zi(e));
		return {
			...e,
			render: e.render ?? ((e, r) => {
				let i = n(e, r);
				if (!i) return /* @__PURE__ */ (0, I.jsx)("span", {
					className: "text-muted-foreground",
					children: "—"
				});
				let a = t?.showLabel ? typeof e == "string" ? e : i : void 0, o = t?.title?.(e, r) ?? (typeof e == "string" ? e : void 0);
				return /* @__PURE__ */ (0, I.jsx)(Fi, {
					status: i,
					...a ? { label: a } : {},
					...o ? { title: o } : {}
				});
			}),
			filterValue: e.filterValue ?? ((e, t) => n(e, t) ?? ""),
			sortValue: e.sortValue ?? ((e, t) => n(e, t) ?? "")
		};
	}
	return e;
}
function qa(e, t, n = {}) {
	let r = t[e.key] ?? n[e.key];
	return r ? { width: xo(e, r) } : void 0;
}
function Ja(e, t, n) {
	return lo(n, Array.from(e.querySelectorAll("th, td")).filter((e) => e instanceof HTMLTableCellElement && e.cellIndex === t && e.colSpan === 1).reduce((e, t) => {
		let n = Ya(t), r = Array.from(t.children).map((e) => e instanceof HTMLElement ? e.scrollWidth + n : 0);
		return Math.max(e, t.scrollWidth, ...r);
	}, 0) || co(n), wo(n, e));
}
function Ya(e) {
	if (typeof window > "u") return 0;
	let t = window.getComputedStyle(e);
	return Xa(t.paddingLeft) + Xa(t.paddingRight);
}
function Xa(e) {
	let t = Number.parseFloat(e);
	return Number.isFinite(t) ? t : 0;
}
function Za(e, t) {
	if (typeof window > "u") return {};
	try {
		let n = window.localStorage.getItem(e);
		if (!n) return {};
		let r = JSON.parse(n);
		return !r || typeof r != "object" || Array.isArray(r) ? {} : io(r, t);
	} catch {
		return {};
	}
}
function Qa(e, t) {
	if (typeof window < "u") try {
		Object.keys(t).length === 0 ? window.localStorage.removeItem(e) : window.localStorage.setItem(e, JSON.stringify(t));
	} catch {}
}
function $a(e, t, n) {
	let r = ao({}, t, n);
	if (typeof window > "u") return r;
	try {
		let i = window.localStorage.getItem(e);
		if (!i) return r;
		let a = JSON.parse(i);
		return !a || typeof a != "object" || Array.isArray(a) ? r : ao(a, t, n);
	} catch {
		return r;
	}
}
function eo(e, t, n) {
	if (typeof window > "u") return;
	let r = Object.fromEntries(Object.entries(t).filter(([e, t]) => t !== n.has(e)));
	try {
		Object.keys(r).length === 0 ? window.localStorage.removeItem(e) : window.localStorage.setItem(e, JSON.stringify(r));
	} catch {}
}
function to(e) {
	if (typeof window < "u") try {
		let t = window.localStorage.getItem(e);
		return ro(t) ? t : void 0;
	} catch {
		return;
	}
}
function no(e, t) {
	if (typeof window < "u") try {
		t ? window.localStorage.setItem(e, t) : window.localStorage.removeItem(e);
	} catch {}
}
function ro(e) {
	return e === "compact" || e === "comfortable" || e === "spacious";
}
function io(e, t) {
	let n = new Map(t.map((e) => [e.key, e])), r = {};
	for (let [t, i] of Object.entries(e)) {
		let e = n.get(t);
		e && typeof i == "number" && Number.isFinite(i) && (r[t] = lo(e, i, null));
	}
	return r;
}
function ao(e, t, n) {
	let r = t.filter(qr), i = new Set(r.map((e) => e.key)), a = {};
	for (let e of n) i.has(e) && (a[e] = !0);
	for (let [t, r] of Object.entries(e)) i.has(t) && (r === !0 ? a[t] = !0 : r === !1 && n.has(t) && (a[t] = !1));
	let o = r.filter((e) => a[e.key] !== !0).length;
	if (r.length > 0 && o === 0) {
		let e = r[0].key;
		n.has(e) ? a[e] = !1 : delete a[e];
	}
	return a;
}
function oo(e, t) {
	let n = Object.keys(e), r = Object.keys(t);
	return n.length === r.length && n.every((n) => Object.prototype.hasOwnProperty.call(t, n) && e[n] === t[n]);
}
function so(e, t) {
	let n = Object.keys(e), r = Object.keys(t);
	return n.length === r.length && n.every((n) => Object.prototype.hasOwnProperty.call(t, n) && e[n] === t[n]);
}
function co(e) {
	return e.grow ? oa : e.shrink ? sa : aa;
}
function lo(e, t, n) {
	let r = e.minWidth ?? ia, i = bo(e), a = [e.maxWidth != null && Number.isFinite(e.maxWidth) ? e.maxWidth : Infinity, i !== null && n !== null ? i * n : Infinity], o = Math.min(...a), s = Number.isFinite(r) ? Math.max(1, r) : ia;
	return Math.round(Math.max(s, Math.min(Number.isFinite(o) ? Math.max(s, o) : Infinity, t)));
}
function uo(e, t) {
	let n = e.flatMap((e) => fo(Wr(e.row, t))).filter(po), r = n.map((e) => mo(e)).filter((e) => e != null);
	return n.length === 0 || r.length !== n.length ? null : {
		min: Math.min(...r),
		max: Math.max(...r),
		step: ho(r)
	};
}
function fo(e) {
	return Array.isArray(e) ? e.flatMap((e) => fo(e)) : [e];
}
function po(e) {
	return e != null && (typeof e != "string" || e.trim() !== "");
}
function mo(e) {
	if (typeof e == "number") return Number.isFinite(e) ? e : null;
	if (typeof e != "string") return null;
	let t = e.trim();
	if (!t) return null;
	let n = Number(t);
	return Number.isFinite(n) ? n : null;
}
function ho(e) {
	if (e.every(Number.isInteger)) return 1;
	let t = e.reduce((e, t) => {
		let [, n = ""] = String(t).split(".");
		return Math.max(e, n.length);
	}, 0);
	return 10 ** -Math.min(t || 2, 6);
}
function go(e) {
	return e === "right" ? "text-right" : e === "center" ? "text-center" : "text-left";
}
function _o(e) {
	return e === "right" ? "justify-end" : e === "center" ? "justify-center" : "justify-start";
}
function vo(e) {
	return [
		"w-24",
		"w-40",
		"w-28",
		"w-56",
		"w-32",
		"w-48"
	][e % 6];
}
function yo(e, t) {
	let n = bo(e);
	return t === void 0 ? e.grow ? {
		maxWidth: "0px",
		minWidth: e.minWidth ?? oa
	} : n === null ? { maxWidth: e.maxWidth ?? (e.shrink ? la : ca) } : { maxWidth: e.maxWidth == null ? `${n}ch` : `min(${e.maxWidth}px, ${n}ch)` } : { maxWidth: xo(e, t) };
}
function bo(e) {
	let t = e.maxWidthChars;
	if (t === void 0) return null;
	if (!Number.isFinite(t) || t <= 0) throw Error(`DataTable column "${e.key}" maxWidthChars must be a positive number, got ${t}`);
	return t;
}
function xo(e, t) {
	let n = bo(e);
	return n === null ? `${t}px` : `min(${t}px, ${n}ch)`;
}
var So = 100;
function Co(e) {
	let t = document.createElement("span");
	t.setAttribute("data-ch-probe", ""), t.setAttribute("aria-hidden", "true"), t.style.cssText = `position:absolute;visibility:hidden;pointer-events:none;height:0;width:${So}ch`, e.appendChild(t);
	let n = t.getBoundingClientRect().width / So;
	if (t.remove(), !(n > 0)) throw Error(`DataTable could not measure the character width of the table font (probe width ${n}); the table is not laid out`);
	return n;
}
function wo(e, t) {
	if (bo(e) === null) return null;
	if (!t) throw Error(`DataTable column "${e.key}" has maxWidthChars but no table to measure the character width in`);
	return Co(t);
}
function To(e) {
	return f("w-full min-w-0 truncate", e.shrink && "whitespace-nowrap");
}
function Eo({ theme: e = "system", onThemeChange: t, showThemeControl: n = !1, showFullscreenControl: r = !1, fullscreenTitle: i = "Table", fullscreenButtonLabel: o = "Open table full screen", className: s, filterBarProps: c, scrollContainerRef: l, ...u }) {
	let d = t !== void 0, [p, m] = (0, L.useState)(e), h = d ? e : p, g = a(h), _ = (e) => {
		d || m(e), t?.(e);
	}, [v, y] = (0, L.useState)(!1), b = ({ inFullscreen: e }) => {
		let t = r && !e, i = c?.trailing, a = t ? {
			...c,
			trailing: /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [i, /* @__PURE__ */ (0, I.jsx)(Do, {
				label: o,
				onClick: () => y(!0)
			})] })
		} : c, s = e === v;
		return /* @__PURE__ */ (0, I.jsx)(_a, {
			...u,
			...s && l ? { scrollContainerRef: l } : {},
			...a ? { filterBarProps: a } : {},
			themeMenuValue: h,
			showThemeControl: n,
			onThemeChange: _
		});
	};
	return /* @__PURE__ */ (0, I.jsxs)("div", {
		"data-theme": g,
		className: f("flex min-h-0 flex-1 flex-col text-foreground", s),
		children: [b({ inFullscreen: !1 }), r && /* @__PURE__ */ (0, I.jsx)(we, {
			open: v,
			onClose: () => y(!1),
			title: i,
			size: "full",
			className: "h-[95vh]",
			children: /* @__PURE__ */ (0, I.jsx)("div", {
				"data-theme": g,
				className: "flex h-full min-h-0 flex-col bg-background text-foreground",
				children: b({ inFullscreen: !0 })
			})
		})]
	});
}
function Do({ label: e, onClick: t }) {
	return /* @__PURE__ */ (0, I.jsx)("button", {
		type: "button",
		"aria-label": e,
		title: e,
		className: "inline-flex h-8 w-8 items-center justify-center rounded-md border border-input bg-background text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2",
		onClick: t,
		children: /* @__PURE__ */ (0, I.jsx)(l, {
			icon: F,
			className: "text-sm"
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/object-graph-nodes.js
function Oo(e) {
	if (e.raw) return !1;
	if (e.value == null) return !0;
	if (typeof e.value != "string") return !1;
	let t = e.value.trim();
	return t === "" || t === "null";
}
function ko(e) {
	return e.flatMap((e) => {
		let t = e.children ? ko(e.children) : void 0;
		return t && t.length > 0 ? [{
			...e,
			children: t
		}] : e.expandable ? [t ? {
			...e,
			children: t
		} : e] : e.children && e.children.length > 0 || Oo(e) ? [] : [e];
	});
}
function Ao(e) {
	return e.reduce((e, t) => e + 1 + Ao(t.children ?? []), 0);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ObjectGraph.js
function jo({ roots: e, className: t, empty: n, showControls: r, defaultOpenDepth: i = 2, renderLabel: a, renderValue: o, renderType: s, loadChildren: c, onNodeSelect: u, selectedId: d, showOptionsMenu: f = !1, defaultHideNulls: p = !1, menuActions: m, showFullscreenControl: h = !1, fullscreenTitle: g = "Object", fullscreenButtonLabel: _ = "Open object browser full screen" }) {
	let [v, y] = (0, L.useState)(p), [b, x] = (0, L.useState)(!1), S = (0, L.useMemo)(() => v ? ko(e) : e, [v, e]), C = (0, L.useMemo)(() => v ? Ao(e) - Ao(S) : 0, [
		v,
		e,
		S
	]), ee = [{
		label: v && C > 0 ? `Hide null values (${C})` : "Hide null values",
		onSelect: () => y((e) => !e),
		...v ? { icon: ke } : {},
		title: "Drop fields whose value is null or blank"
	}, ...m ?? []], w = ({ inFullscreen: p }) => {
		let m = f || h && !p ? /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [h && !p && /* @__PURE__ */ (0, I.jsx)(Mo, {
			label: _,
			onClick: () => x(!0),
			children: /* @__PURE__ */ (0, I.jsx)(l, {
				icon: F,
				className: "text-sm"
			})
		}), f && /* @__PURE__ */ (0, I.jsx)(te, {
			items: ee,
			align: "right",
			menuLabel: "Display options",
			trigger: /* @__PURE__ */ (0, I.jsx)(Mo, {
				label: "Display options",
				children: /* @__PURE__ */ (0, I.jsx)(l, {
					icon: Fr,
					className: "text-sm"
				})
			})
		})] }) : void 0;
		return /* @__PURE__ */ (0, I.jsx)(he, {
			roots: S,
			getKey: (e) => e.id,
			getChildren: (e) => e.children,
			defaultOpen: (e, t) => t < i,
			...t !== void 0 && !p ? { className: t } : {},
			...m === void 0 ? {} : { actions: m },
			empty: v && e.length > 0 ? /* @__PURE__ */ (0, I.jsx)("div", {
				className: "px-3 py-4 text-sm text-muted-foreground",
				children: "All values are null."
			}) : n,
			...r === void 0 ? {} : { showControls: r },
			...c ? {
				loadChildren: c,
				hasMoreChildren: (e) => e.expandable === !0
			} : {},
			renderRow: ({ node: e, loading: t, error: n }) => /* @__PURE__ */ (0, I.jsxs)("div", {
				className: "flex min-w-0 flex-1 flex-wrap items-center gap-2 font-mono text-xs",
				children: [
					a ? a(e) : /* @__PURE__ */ (0, I.jsx)(No, {
						node: e,
						selected: d != null && e.id === d,
						...o ? { renderValue: o } : {},
						...s ? { renderType: s } : {},
						...u ? { onSelect: u } : {}
					}),
					t && /* @__PURE__ */ (0, I.jsx)("span", {
						className: "shrink-0 text-muted-foreground",
						children: "…"
					}),
					n != null && /* @__PURE__ */ (0, I.jsx)("span", {
						className: "break-all text-red-600",
						children: n instanceof Error ? n.message : String(n)
					})
				]
			})
		});
	};
	return h ? /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [w({ inFullscreen: !1 }), /* @__PURE__ */ (0, I.jsx)(we, {
		open: b,
		onClose: () => x(!1),
		title: g,
		size: "full",
		className: "h-[95vh]",
		scrollBody: !1,
		children: /* @__PURE__ */ (0, I.jsx)("div", {
			className: "flex h-full min-h-0 flex-col",
			children: w({ inFullscreen: !0 })
		})
	})] }) : w({ inFullscreen: !1 });
}
var Mo = (0, L.forwardRef)(function({ label: e, className: t, children: n, ...r }, i) {
	return /* @__PURE__ */ (0, I.jsx)("button", {
		ref: i,
		type: "button",
		"aria-label": e,
		title: e,
		className: f("inline-flex h-6 w-6 items-center justify-center rounded text-muted-foreground hover:bg-accent hover:text-accent-foreground", t),
		...r,
		children: n
	});
});
function No({ node: e, onSelect: t, renderValue: n, renderType: r, selected: i = !1 }) {
	let a = t ? /* @__PURE__ */ (0, I.jsx)("button", {
		type: "button",
		onClick: (n) => {
			n.stopPropagation(), t(e);
		},
		title: "Select this path",
		className: f("rounded px-0.5 text-left text-muted-foreground hover:text-foreground hover:underline", i && "bg-primary/15 text-foreground"),
		children: e.label
	}) : /* @__PURE__ */ (0, I.jsx)("span", {
		className: "text-muted-foreground",
		children: e.label
	}), o = n?.(e);
	return /* @__PURE__ */ (0, I.jsxs)(I.Fragment, { children: [
		a,
		e.kind && [
			"opaque",
			"identity",
			"truncated",
			"error"
		].includes(e.kind) && /* @__PURE__ */ (0, I.jsx)("span", {
			className: f("rounded border border-border px-1 text-[10px]", e.kind === "error" ? "text-destructive" : "text-muted-foreground"),
			children: e.kind
		}),
		e.type && (r ? r(e) : /* @__PURE__ */ (0, I.jsxs)("span", {
			className: "text-muted-foreground/60",
			children: ["@", e.type]
		})),
		o ?? (e.value == null ? null : /* @__PURE__ */ (0, I.jsx)("span", {
			className: "break-all text-foreground",
			children: String(e.value)
		})),
		o == null && e.raw && !e.children?.length && e.raw !== String(e.value) && /* @__PURE__ */ (0, I.jsx)("span", {
			className: "break-all italic text-muted-foreground",
			children: e.raw
		})
	] });
}
export { V as C, Ie as D, Le as E, kt as S, Ue as T, en as _, ki as a, Rt as b, _i as c, zr as d, Rr as f, Qt as g, Q as h, Fi as i, Jr as l, Pr as m, Eo as n, vi as o, Fr as p, Qi as r, xi as s, jo as t, Br as u, Yt as v, Ye as w, U as x, Ut as y };
