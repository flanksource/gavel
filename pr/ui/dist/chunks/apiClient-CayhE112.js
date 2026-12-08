import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { t as n } from "./jsx-runtime-C0KsAkZQ.js";
import { r } from "./UiClose-BzvHrl_N.js";
import { a as i, i as a, n as o, r as s, t as c } from "./duration-BPtOHqa1.js";
import { o as l, t as u } from "./button-n0Hr0htD.js";
import { Tt as d, Yt as f, qt as p } from "./Tabs-B3bnT8VR.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/SplitButton.js
var m = /* @__PURE__ */ e(t(), 1), h = /* @__PURE__ */ e(n(), 1);
function g({ label: e, onClick: t, items: n, icon: i, variant: a = "default", size: o = "default", loading: s = !1, disabled: c = !1, primaryDisabled: g = !1, align: _ = "right", title: v, className: y, menuClassName: b }) {
	let [x, S] = (0, m.useState)(!1);
	return n.length === 0 ? /* @__PURE__ */ (0, h.jsxs)(u, {
		variant: a,
		size: o,
		loading: s,
		disabled: c || g,
		onClick: t,
		className: y,
		children: [!s && i && /* @__PURE__ */ (0, h.jsx)(r, { ...typeof i == "string" ? { name: i } : { icon: i } }), e]
	}) : /* @__PURE__ */ (0, h.jsxs)("div", {
		className: l("inline-flex items-stretch", y),
		children: [/* @__PURE__ */ (0, h.jsxs)(u, {
			variant: a,
			size: o,
			loading: s,
			disabled: c || g,
			onClick: t,
			className: "rounded-r-none",
			children: [!s && i && /* @__PURE__ */ (0, h.jsx)(r, { ...typeof i == "string" ? { name: i } : { icon: i } }), e]
		}), /* @__PURE__ */ (0, h.jsx)(d, {
			items: n,
			align: _,
			className: "items-stretch",
			...b ? { menuClassName: b } : {},
			onOpenChange: S,
			trigger: /* @__PURE__ */ (0, h.jsx)(u, {
				variant: a,
				size: o === "default" ? "icon" : o,
				disabled: c,
				title: v,
				"aria-label": v ?? "Open menu",
				className: l("h-auto self-stretch rounded-l-none border-l border-l-current/25 px-2", o === "xs" ? "w-6 px-0" : o !== "icon" && "w-8"),
				children: /* @__PURE__ */ (0, h.jsx)(r, { icon: x ? p : f })
			})
		})]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/Field.js
function _({ label: e, htmlFor: t, required: n, error: r, helper: i, className: a, labelClassName: o, onBlur: s, children: c }) {
	return /* @__PURE__ */ (0, h.jsxs)("div", {
		className: l("flex w-full flex-col gap-1", a),
		onBlur: s,
		children: [
			/* @__PURE__ */ (0, h.jsxs)("label", {
				htmlFor: t,
				className: l("flex min-w-0 items-center gap-1 text-sm font-medium", o),
				children: [/* @__PURE__ */ (0, h.jsx)("span", {
					className: "min-w-0",
					children: e
				}), n && /* @__PURE__ */ (0, h.jsx)("span", {
					className: "shrink-0 text-destructive",
					"aria-hidden": !0,
					children: "*"
				})]
			}),
			c,
			r ? /* @__PURE__ */ (0, h.jsx)("p", {
				className: "text-xs text-destructive",
				children: r
			}) : i ? /* @__PURE__ */ (0, h.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: i
			}) : null
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/icons/components/UiServer.js
var v = Object.assign(({ size: e = "1em", className: t, title: n, ...r }) => /* @__PURE__ */ (0, h.jsx)("svg", {
	xmlns: "http://www.w3.org/2000/svg",
	width: e,
	height: e,
	viewBox: "0 0 32 32",
	role: n ? "img" : "presentation",
	"aria-label": n,
	"aria-hidden": !n || void 0,
	className: t,
	...r,
	children: /* @__PURE__ */ (0, h.jsx)("path", {
		fill: "currentColor",
		d: "M8.96 0c-.565 0-.98.219-1.28.46-.008.005-.012.017-.02.02a2.11 2.11 0 0 0-.238.22.173.173 0 0 0-.043.038c0 .008.004.016 0 .024l-1.14 1.277c.25-.074.519-.117.8-.117h17.922c.281 0 .547.039.8.117L24.579.7c-.317-.427-.907-.7-1.477-.7ZM7.04 3.2c-.743 0-1.278.538-1.278 1.28v26.24c0 .742.535 1.281 1.277 1.281h17.922c.742 0 1.277-.54 1.277-1.281V4.48c0-.742-.535-1.28-1.277-1.28Zm3.198 3.198h11.524c.383 0 .636.258.636.641v3.2c0 .386-.253.64-.636.64H10.238c-.383 0-.636-.254-.636-.64v-3.2c0-.383.253-.64.636-.64m0 5.761h11.524c.383 0 .636.254.636.64V16c0 .387-.253.64-.636.64H10.238c-.383 0-.636-.253-.636-.64v-3.2c0-.386.253-.64.636-.64M16 20.48a1.282 1.282 0 1 1-.001 2.564A1.282 1.282 0 0 1 16 20.48m0 4.48c.703 0 1.281.575 1.281 1.278a1.286 1.286 0 0 1-2.562 0c0-.703.578-1.277 1.281-1.277m0 0"
	})
}), {
	__source: "incumbent",
	__viewBox: "0 0 32 32",
	__group: "infrastructure",
	__consumerName: "server",
	displayName: "UiServer"
});
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/data-table-filter-values.js
function y(e) {
	return e === "\\" || e === "!" || e === "," || /\s/.test(e);
}
function b(e) {
	return !e.escaped && /\s/.test(e.char);
}
function x(e) {
	let t = [[]];
	for (let n = 0; n < e.length; n++) {
		let r = e[n], i = e[n + 1];
		r === "\\" && i !== void 0 && y(i) ? (t[t.length - 1].push({
			char: i,
			escaped: !0
		}), n++) : r === "," ? t.push([]) : t[t.length - 1].push({
			char: r,
			escaped: !1
		});
	}
	return t.map((e) => {
		let t = 0, n = e.length;
		for (; t < n && b(e[t]);) t++;
		for (; n > t && b(e[n - 1]);) n--;
		return e.slice(t, n);
	});
}
function S(e) {
	let t = {};
	for (let n of x(e)) {
		if (n.length === 0) continue;
		let e = n.length > 1 && n[0].char === "!" && !n[0].escaped, r = (e ? n.slice(1) : n).map((e) => e.char).join("");
		r && (t[r] = e ? "exclude" : "include");
	}
	return t;
}
function C(e) {
	let t = "";
	for (let n = 0; n < e.length; n++) {
		let r = e[n], i = n === 0 || n === e.length - 1;
		r === "," ? t += "\\," : r === "\\" && y(e[n + 1] ?? "") ? t += "\\\\" : i && /\s/.test(r) ? t += `\\${r}` : t += r;
	}
	return t;
}
function w(e) {
	return Object.entries(e).flatMap(([e, t]) => {
		if (!e) return [];
		let n = C(e);
		return t === "include" ? [e.startsWith("!") ? `\\${n}` : n] : t === "exclude" ? [`!${n}`] : [];
	}).join(",");
}
function ee(e) {
	return e.split(",").map((e) => e.trim()).filter(Boolean);
}
function T(e, t) {
	let n = {};
	t && !e.trim() && (t.startsWith(">") ? n.minOperator = t : n.maxOperator = t);
	for (let r of e.split(",")) {
		let e = r.trim();
		if (!e) continue;
		let i = /^(>=|>|<=|<)(.+)$/.exec(e) ?? (t ? [
			e,
			t,
			e
		] : null);
		if (!i) continue;
		let [, a, o] = i;
		a === ">" || a === ">=" ? (n.min = o.trim(), n.minOperator = a) : (n.max = o.trim(), n.maxOperator = a);
	}
	return n;
}
function E(e) {
	let t = [];
	return e.min?.trim() && t.push(`${e.minOperator ?? ">="}${e.min.trim()}`), e.max?.trim() && t.push(`${e.maxOperator ?? "<="}${e.max.trim()}`), t.join(",");
}
function te(e, t = "ms", n) {
	let r = T(e, n), i = {
		...r.minOperator ? { minOperator: r.minOperator } : {},
		...r.maxOperator ? { maxOperator: r.maxOperator } : {}
	};
	if (r.min !== void 0) {
		let { value: e, unit: n } = D(r.min, t);
		i.min = e, i.minUnit = n;
	}
	if (r.max !== void 0) {
		let { value: e, unit: n } = D(r.max, t);
		i.max = e, i.maxUnit = n;
	}
	return i;
}
function ne(e, t = "ms") {
	return E({
		...e.min?.trim() ? {
			min: `${e.min.trim()}${e.minUnit ?? t}`,
			...e.minOperator ? { minOperator: e.minOperator } : {}
		} : {},
		...e.max?.trim() ? {
			max: `${e.max.trim()}${e.maxUnit ?? t}`,
			...e.maxOperator ? { maxOperator: e.maxOperator } : {}
		} : {}
	});
}
function D(e, t) {
	let n = e.trim(), r = n[0] === "+" || n[0] === "-", s = n[0] === "-" ? -1 : 1, l = r ? n.slice(1) : n, u = i(l, 0);
	if (u?.next === l.length) return {
		value: n,
		unit: t
	};
	let d = u ? l.slice(u.next).replace(/^[µμ]s$/, "us") : "";
	if (u && o.includes(d)) return {
		value: n.slice(0, n.length - (l.length - u.next)),
		unit: d
	};
	let f = a(l);
	if (f === null) throw Error(`Invalid duration bound ${e}`);
	return {
		value: O(s * f / c[t]),
		unit: t
	};
}
function O(e) {
	return String(Number.isInteger(e) ? e : Number(e.toFixed(9)));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/filterShapes.js
function k(e, t) {
	let n = e["x-clicky-lookup"]?.$ref;
	if (!n || !t) return;
	let r = n.split("/").pop();
	return r ? t[r] : void 0;
}
function A(e, t) {
	return new Map(e.map((e) => [e.name, k(e, t)]));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/types.js
function j(e) {
	return e["x-clicky-placeholder"] ?? e.placeholder;
}
function M(e) {
	return e.name === "args" || e.description?.toLowerCase().includes("positional argument") === !0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/formMetadata.js
function N(e) {
	return e.truncated ? {
		truncated: !0,
		...e.total === void 0 ? {} : { total: e.total }
	} : {};
}
function P(e, t, n) {
	return e.truncated ? {
		...N(e),
		...n ? { onSearch: (e) => n(t, e) } : {}
	} : {};
}
function F(e) {
	return e.split(/[-_]/).filter(Boolean).map((e) => e.charAt(0).toUpperCase() + e.slice(1)).join(" ");
}
function re(e, t) {
	if (t.toUpperCase() === "GET" && e.in === "query" && !e.required) return "";
	let n = e.in === "path" ? "" : void 0, r = e.schema?.default ?? n;
	return typeof r == "boolean" ? r ? "true" : "false" : Array.isArray(r) || typeof r == "object" && r || r == null ? "" : String(r);
}
function ie(e, t, n = {}, r = {}) {
	return {
		...Object.fromEntries(e.map((e) => [e.name, re(e, t)])),
		...r,
		...n
	};
}
function ae(e, t) {
	if (!e) return;
	let n = t?.pagination?.limit ?? L(e.limitValue) ?? 25, r = t?.pagination?.offset ?? ue(e.offsetValue) ?? 0, i = Math.floor(r / n), a = t?.pagination, o = e.setCursor, s = e.setOffset;
	return {
		page: i,
		pageSize: n,
		...a?.total === void 0 ? {} : { total: a.total },
		...a?.totalRelation === void 0 ? {} : { totalRelation: a.totalRelation },
		...a?.hasMore === void 0 ? {} : { hasMore: a.hasMore },
		...o && (e.cursorValue || a?.nextCursor && (!s || r + n >= 1e4)) ? { cursor: {
			...e.cursorValue ? { current: e.cursorValue } : {},
			...a?.nextCursor ? { next: a.nextCursor } : {},
			onCursorChange: (e) => {
				s?.("0"), o(e ?? "");
			}
		} } : {},
		...s ? { onPageChange: (t) => {
			L(e.limitValue) ?? e.setLimit(String(n)), o?.(""), s(String(Math.max(t, 0) * n));
		} } : {},
		onPageSizeChange: (t) => {
			e.setLimit(String(t)), o?.(""), s?.("0");
		}
	};
}
function oe(e) {
	return Object.fromEntries(Object.entries(e).filter(([, e]) => e !== ""));
}
function I(e, t) {
	let n = {}, r = [];
	for (let i of t) {
		let t = e[i.name];
		t && (i.in !== "path" && M(i) ? r.push(t) : n[i.name] = t);
	}
	return r.length > 0 && (n.args = r), n;
}
function se(e, t) {
	return I(e, t.filter((e) => e["x-clicky"]?.role !== "limit" && e["x-clicky"]?.role !== "offset" && e["x-clicky"]?.role !== "cursor" && e["x-clicky"]?.role !== "sort" && e["x-clicky"]?.role !== "order"));
}
function ce(e, t, n, r = {}) {
	let i = [], a = r.lookup?.filters ?? {}, o = A(e, r.components), c = new Set(r.includeLocations ?? [
		"path",
		"query",
		"header"
	]), l = r.lockedValues ?? {}, u = r.hideLocked ?? !1, d = e.find((e) => e["x-clicky"]?.role === "limit"), f = e.find((e) => e["x-clicky"]?.role === "offset"), p = e.find((e) => e["x-clicky"]?.role === "cursor"), m = e.find((e) => e["x-clicky"]?.role === "sort"), h = e.find((e) => e["x-clicky"]?.role === "order");
	if (m == null != (h == null)) throw Error("Server sorting requires both sort and order parameters");
	let g = /* @__PURE__ */ new Set();
	d && g.add(d.name), f && g.add(f.name), p && g.add(p.name), m && g.add(m.name), h && g.add(h.name);
	let _ = e.find((e) => e["x-clicky"]?.role === "search" && c.has(e.in)), v = new Set(g);
	_ && v.add(_.name);
	let y = (e) => ({
		...e,
		...f ? { [f.name]: "0" } : {},
		...p ? { [p.name]: "" } : {}
	}), b = e.find((e) => e["x-clicky"]?.role === "time-from"), x = e.find((e) => e["x-clicky"]?.role === "time-to"), C = (e) => o.get(e.name)?.type ?? a[e.name]?.type, D = b ?? e.find((e) => c.has(e.in) && e.in === "query" && C(e) === "from"), O = x ?? e.find((e) => c.has(e.in) && e.in === "query" && C(e) === "to"), k = D != null && O != null;
	for (let d of e) {
		if (!c.has(d.in) || v.has(d.name) || k && (d.name === D?.name || d.name === O?.name)) continue;
		let e = Object.prototype.hasOwnProperty.call(l, d.name);
		if (e && u) continue;
		let f = e ? l[d.name] ?? "" : t[d.name] ?? "", p = o.get(d.name), m = p?.label ?? a[d.name]?.label ?? F(d.name), h = j(d), g = h === void 0 ? {} : { placeholder: h }, _ = (t) => {
			if (e) return;
			let r = typeof t == "boolean" ? t ? "true" : "false" : t;
			n((e) => y({
				...e,
				[d.name]: r
			}));
		}, b = d.schema, x = a[d.name], C = p?.type ?? x?.type;
		if (C === "number" && d.in === "query") {
			let t = p?.unit ?? x?.unit;
			i.push({
				key: d.name,
				kind: "number",
				label: m,
				disabled: e,
				value: T(f, p?.defaultOperator ?? x?.defaultOperator),
				...t ? { unit: t } : {},
				onChange: (t) => {
					e || n((e) => y({
						...e,
						[d.name]: E(t)
					}));
				}
			});
		} else if (C === "duration" && d.in === "query") {
			let t = s(p?.unit ?? x?.unit);
			i.push({
				key: d.name,
				kind: "duration",
				label: m,
				disabled: e,
				unit: t,
				value: te(f, t, p?.defaultOperator ?? x?.defaultOperator),
				onChange: (r) => {
					e || n((e) => y({
						...e,
						[d.name]: ne(r, t)
					}));
				}
			});
		} else if (C === "workload" && d.in === "query") i.push({
			key: d.name,
			kind: "workload",
			label: m,
			value: f,
			disabled: e,
			kinds: [
				"pod",
				"deployment",
				"statefulset",
				"daemonset"
			],
			loadWorkloads: async (e) => x ? de(x, e) : {},
			collapseSingleOption: !0,
			onChange: (e) => _(e)
		});
		else if (C === "labels" && d.in === "query") {
			let t = x ? R(x) : [], a = S(f);
			t.some((e) => e.value.includes("=")) || Object.keys(a).some((e) => e.includes("=")) ? i.push({
				key: d.name,
				kind: "nested-multi",
				label: m,
				value: a,
				disabled: e,
				groups: fe(t),
				onChange: (e) => n((t) => y({
					...t,
					[d.name]: w(e)
				}))
			}) : i.push({
				key: d.name,
				kind: "multi",
				label: m,
				value: a,
				disabled: e,
				options: t,
				...x ? P(x, d.name, r.lookupSearch) : {},
				onChange: (e) => n((t) => y({
					...t,
					[d.name]: w(e)
				}))
			});
		} else if ((C === "date-range" || C === "day-range") && d.in === "query") {
			let t = T(f || String(d.schema?.default ?? ""));
			i.push({
				key: d.name,
				kind: "date-range",
				label: m,
				disabled: e,
				...t.min === void 0 ? {} : { from: t.min },
				...t.max === void 0 ? {} : { to: t.max },
				...x?.presets ? { presets: x.presets } : {},
				timeEnabled: C === "day-range" ? !1 : x?.timeEnabled ?? !0,
				...x?.timeZone ? { timeZone: x.timeZone } : {},
				...x?.timeZones ? { timeZones: x.timeZones } : {},
				onApply: (t, r) => {
					e || n((e) => y({
						...e,
						[d.name]: E({
							min: t,
							max: r
						})
					}));
				}
			});
		} else if (C === "value" && d.in === "query") i.push({
			key: d.name,
			kind: "text",
			label: m,
			value: f,
			disabled: e,
			...g,
			onChange: (e) => _(e)
		});
		else if (C === "multi-filter" && d.in === "query") i.push({
			key: d.name,
			kind: "multi",
			label: m,
			value: S(f),
			disabled: e,
			options: x ? R(x) : [],
			...x ? P(x, d.name, r.lookupSearch) : {},
			onChange: (e) => n((t) => y({
				...t,
				[d.name]: w(e)
			}))
		});
		else if (b?.enum) i.push({
			key: d.name,
			kind: "enum",
			label: m,
			value: f,
			disabled: e,
			options: b.enum.map((e) => ({
				value: String(e),
				label: String(e)
			})),
			onChange: (e) => _(e)
		});
		else if (C === "bool" || b?.type === "boolean") i.push({
			key: d.name,
			kind: "boolean",
			label: m,
			value: f === "true",
			disabled: e,
			onChange: (e) => _(e)
		});
		else if ((p != null || x != null) && d.in === "query") {
			if (p?.multi ?? x?.multi) {
				i.push({
					key: d.name,
					kind: "lookup-multi",
					label: m,
					value: ee(f),
					disabled: e,
					options: x ? R(x) : [],
					...x ? N(x) : {},
					...g,
					onChange: (e) => n((t) => y({
						...t,
						[d.name]: e.join(",")
					}))
				});
				continue;
			}
			i.push({
				key: d.name,
				kind: "lookup",
				label: m,
				value: f,
				disabled: e,
				options: x ? R(x) : [],
				...g,
				inputType: C === "number" ? "number" : C === "date" ? "date" : "text",
				onChange: (e) => _(e)
			});
		} else i.push({
			key: d.name,
			kind: "text",
			label: m,
			value: f,
			disabled: e,
			...g,
			onChange: (e) => _(e)
		});
	}
	let M = { filters: i };
	if (m && h) {
		let e = t[m.name] ?? "", r = t[h.name] || "asc";
		if (r !== "asc" && r !== "desc") throw Error(`Unsupported server sort direction ${r}`);
		M.sort = {
			value: e ? {
				key: e,
				dir: r
			} : null,
			onChange: (e) => n((t) => {
				let n = { ...t };
				return e ? (n[m.name] = e.key, n[h.name] = e.dir) : (delete n[m.name], delete n[h.name]), y(n);
			})
		};
	}
	if (_) {
		let e = Object.prototype.hasOwnProperty.call(l, _.name), r = e ? l[_.name] ?? "" : t[_.name] ?? "", i = j(_);
		M.search = {
			value: r,
			onChange: (t) => {
				e || n((e) => y({
					...e,
					[_.name]: t
				}));
			},
			...i ? { placeholder: i } : {},
			ariaLabel: a[_.name]?.label ?? F(_.name)
		};
	}
	if (d && (M.pagination = {
		limitParam: d.name,
		limitValue: t[d.name] ?? "",
		setLimit: (e) => n((t) => ({
			...t,
			[d.name]: e
		})),
		...f ? {
			offsetParam: f.name,
			offsetValue: t[f.name] ?? "",
			setOffset: (e) => n((t) => ({
				...t,
				[f.name]: e
			}))
		} : {},
		...p ? {
			cursorParam: p.name,
			cursorValue: t[p.name] ?? "",
			setCursor: (e) => n((t) => ({
				...t,
				[p.name]: e
			}))
		} : {}
	}), k && D != null && O != null) {
		let e = a[D.name], r = a[O.name], i = e ?? r, o = e?.timeEnabled ?? r?.timeEnabled;
		M.timeRange = {
			from: t[D.name] ?? "",
			to: t[O.name] ?? "",
			onApply: (e, t) => n((n) => y({
				...n,
				[D.name]: e,
				[O.name]: t
			})),
			...i?.presets ? { presets: i.presets } : {},
			timeEnabled: o ?? (D.schema?.format === "date-time" || O.schema?.format === "date-time"),
			...i?.timeZone ? { timeZone: i.timeZone } : {},
			...i?.timeZones ? { timeZones: i.timeZones } : {},
			...D.description ? { fromPlaceholder: D.description } : {},
			...O.description ? { toPlaceholder: O.description } : {}
		};
	}
	return M;
}
function le(e, t) {
	let [n, r] = (0, m.useState)(e);
	return (0, m.useEffect)(() => {
		let n = window.setTimeout(() => r(e), t);
		return () => window.clearTimeout(n);
	}, [t, e]), n;
}
function L(e) {
	let t = parseInt(e ?? "", 10);
	return Number.isFinite(t) && t > 0 ? t : void 0;
}
function ue(e) {
	let t = parseInt(e ?? "", 10);
	return Number.isFinite(t) && t >= 0 ? t : void 0;
}
function R(e) {
	let t = /* @__PURE__ */ new Map();
	for (let [n, r] of Object.entries(e.options ?? {})) t.set(n, {
		label: z(r) || n,
		title: z(r) || n
	});
	for (let [n, r] of Object.entries(e.selected ?? {})) t.has(n) || t.set(n, {
		label: z(r) || n,
		title: z(r) || n
	});
	let n = e.counts;
	return Array.from(t.entries()).map(([e, t]) => {
		let r = n?.[e];
		return {
			value: e,
			label: t.label ?? e,
			title: t.title ?? e,
			...r === void 0 ? {} : { count: r }
		};
	});
}
function de(e, t) {
	let n = new Set(t), r = {};
	for (let e of t) r[e] = [];
	for (let t of R(e)) {
		let e = t.value.split("/"), i = e.at(-1), a = e.at(-2)?.toLowerCase(), o = e.length > 2 ? e.slice(0, -2).join("/") : void 0;
		i && a && n.has(a) && r[a]?.push({
			name: i,
			...o ? { namespace: o } : {}
		});
	}
	return r;
}
function fe(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) {
		let e = n.value.indexOf("=");
		if (e <= 0) continue;
		let r = n.value.slice(0, e), i = n.value.slice(e + 1), a = t.get(r) ?? [];
		a.push({
			...n,
			label: i || n.label
		}), t.set(r, a);
	}
	return Array.from(t, ([e, t]) => ({
		groupKey: e,
		label: e,
		options: t
	}));
}
function z(e) {
	return e == null ? "" : e.plain ? e.plain : e.text ? e.text : (e.children ?? []).map((e) => z(e)).join("");
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/lib/string.js
function pe(e) {
	let t = 0;
	for (; t < e.length && e[t] === "/";) t++;
	return e.slice(t);
}
function B(e) {
	let t = e.length;
	for (; t > 0 && e[t - 1] === "/";) t--;
	return e.slice(0, t);
}
function me(e, t) {
	let n = 0, r = e.length;
	for (; n < r && t.includes(e[n]);) n++;
	for (; r > n && t.includes(e[r - 1]);) r--;
	return e.slice(n, r);
}
function he(e) {
	let t = e.length;
	for (; t > 0 && e[t - 1] === "\n";) t--;
	return e.slice(0, t);
}
function ge(e, t = " ") {
	let n = "", r = 0;
	for (; r < e.length;) {
		let i = e.indexOf("<", r);
		if (i === -1) return n + e.slice(r);
		let a = e.indexOf(">", i + 1);
		if (a === -1) return n + e.slice(r);
		a === i + 1 ? (n += e.slice(r, a + 1), r = a + 1) : (n += e.slice(r, i) + t, r = a + 1);
	}
	return n;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/rpc/apiClient.js
var _e = "application/vnd.clicky.openapi+json", V = class extends Error {
	status;
	method;
	url;
	responseBody;
	responseData;
	responseHeaders;
	constructor(e, t = {}) {
		super(e), this.name = "OperationsApiClientError", this.status = t.status, this.method = t.method, this.url = t.url, this.responseBody = t.responseBody, this.responseData = t.responseData, this.responseHeaders = t.responseHeaders;
	}
};
function ve(e = {}) {
	let t = e.fetch ?? fetch, n = e.openApiPath ?? "/api/openapi.json";
	async function r(t, n) {
		let r = new Headers(t), i = await e.prepareHeaders?.(r, n);
		return i ? new Headers(i) : r;
	}
	let i = (t) => Se(e.baseUrl, t);
	async function a(n, a, o = {}) {
		let s = await r(o.headers, {
			path: n,
			method: a
		});
		return t(i(n), {
			...o,
			method: a,
			headers: s,
			...e.credentials ? { credentials: e.credentials } : {}
		});
	}
	async function o() {
		let e = await a(n, "GET", { headers: { Accept: `${_e}, application/json;q=0.9` } }), t = await U(e, "json");
		if (!e.ok) throw G(e, "GET", i(n), t);
		return t.data;
	}
	async function s(t, n, r) {
		return await e.defaultParams?.({
			path: t,
			method: n,
			params: r
		}) ?? r;
	}
	return {
		getOpenAPISpec: o,
		async executeCommand(e, t, n, r) {
			let o = t.toUpperCase(), c = K(e, n), l = await s(c.path, o, c.params), u = J(r, "Accept");
			if (o === "GET") {
				let e = q(c.path, l), t = await a(e, o, r ? { headers: r } : {});
				return W(t, await U(t, H(u)), {
					method: o,
					requestUrl: i(e)
				});
			}
			let d = await a(c.path, o, {
				headers: {
					"Content-Type": "application/json",
					...r
				},
				body: JSON.stringify(l)
			});
			return W(d, await U(d, H(u)), {
				method: o,
				requestUrl: i(c.path)
			});
		},
		async executeCommandBody(e, t, n) {
			let r = J(n, "Accept"), o = await a(e, "POST", {
				headers: {
					"Content-Type": "application/json",
					...n
				},
				body: JSON.stringify(t)
			});
			return W(o, await U(o, H(r)), {
				method: "POST",
				requestUrl: i(e)
			});
		},
		async getSchema(e) {
			let t = await a(e, "GET", { headers: { Accept: "application/schema+json" } });
			if (!t.ok || !(t.headers.get("Content-Type") || "").toLowerCase().includes("schema")) return;
			let n = (await U(t, "json")).data;
			return n && typeof n == "object" ? n : void 0;
		},
		async submitForm(e, t, n, r) {
			let o = t.toUpperCase(), s = await a(e, o, {
				headers: {
					"Content-Type": "application/json",
					...r
				},
				body: JSON.stringify(n)
			});
			return W(s, await U(s, "json"), {
				method: o,
				requestUrl: i(e)
			});
		},
		async lookupFilters(e, t, n, r) {
			let o = t.toUpperCase(), s = K(e, n);
			if (o === "GET") {
				let e = q(s.path, {
					...s.params,
					__lookup: "filters"
				}), t = await a(e, "GET", { headers: {
					Accept: "application/json+clicky",
					...r
				} });
				if (t.status === 404) return { filters: {} };
				let n = await U(t, "json");
				if (!t.ok) throw G(t, "GET", i(e), n);
				return n.data ?? { filters: {} };
			}
			let c = await a(q(s.path, { __lookup: "filters" }), o, {
				headers: {
					Accept: "application/json+clicky",
					"Content-Type": "application/json",
					...r
				},
				body: JSON.stringify(s.params)
			});
			if (c.status === 404) return { filters: {} };
			let l = await U(c, "json");
			if (!c.ok) throw G(c, o, i(s.path), l);
			return l.data ?? { filters: {} };
		},
		async lookupFilterOptions(e, t, n, r, o) {
			let s = t.toUpperCase(), c = K(e, o ?? {}), l = {
				...c.params,
				__lookup: "filters",
				__lookup_filter: n,
				__lookup_q: r
			}, u = q(c.path, l), d = await a(u, s, { headers: { Accept: "application/json+clicky" } }), f = await U(d, "json");
			if (!d.ok) throw G(d, s, i(u), f);
			return f.data?.filters?.[n] ?? {};
		}
	};
}
function H(e) {
	if (!e) return "json";
	let t = e.toLowerCase();
	return t.includes("application/pdf") ? "blob" : t.includes("text/") || t.includes("application/x-yaml") || t.includes("application/yaml") ? "text" : "json";
}
async function U(e, t) {
	let n = e.headers.get("Content-Type") || "";
	if (t === "blob") return {
		data: void 0,
		text: "[binary]",
		blob: await e.blob(),
		contentType: n
	};
	let r = await e.text();
	if (t === "text" || !we(r, n)) return {
		data: r,
		text: r,
		contentType: n
	};
	try {
		return {
			data: JSON.parse(r),
			text: r,
			contentType: n
		};
	} catch {
		return {
			data: r,
			text: r,
			contentType: n
		};
	}
}
function W(e, t, n) {
	let r = Y(e.headers), i = t.data, a = t.blob == null ? typeof i == "string" ? i : t.text || JSON.stringify(i, null, 2) : "[binary]", o = Te(i);
	if (!e.ok && !o) throw G(e, n.method, n.requestUrl, t);
	let s = $(i), c = r["x-execution-success"], l = c == null ? e.ok && !s : c !== "false", u = parseInt(r["x-exit-code"] ?? (l ? "0" : "1"), 10), d = r["x-cli-command"], f = r["x-error"] || s, p = Ce(r);
	return {
		success: l,
		stdout: a,
		output: a,
		exit_code: Number.isFinite(u) ? u : +!l,
		contentType: t.contentType || r["content-type"] || "application/json",
		requestUrl: n.requestUrl,
		responseHeaders: r,
		...p ? { pagination: p } : {},
		...d ? { cli: d } : {},
		...f ? { error: f } : {},
		...t.blob ? { blob: t.blob } : {},
		...t.blob == null && typeof i != "string" ? { parsed: i } : {}
	};
}
function G(e, t, n, r) {
	let i = Y(e.headers);
	return new V(i["x-error"] || Ee(r.data) || `${t} ${n} failed with ${e.status}: ${r.text || e.statusText}`, {
		status: e.status,
		method: t,
		url: n,
		responseBody: r.text,
		responseData: r.data,
		responseHeaders: i
	});
}
function K(e, t) {
	let n = { ...t }, r = e, i = [...e.matchAll(/\{([^{}]+)\}/g)].map((e) => e[1]).filter((e) => !!e), a = ye(t.args), o = !1, s = [];
	for (let [e, t] of i.entries()) {
		let i = n[t];
		if (Array.isArray(i)) throw Error(`Path parameter ${t} must be a scalar value`);
		let c = i, l = c || a[e];
		l && (r = r.replace(`{${t}}`, encodeURIComponent(l)), delete n[t], !c && a[e] && (o = !0), c && (s[e] = c));
	}
	let c = a.length > 0 && a.length === s.filter(Boolean).length && a.every((e, t) => e === s[t]);
	return (o || c) && delete n.args, {
		path: r,
		params: be(n)
	};
}
function ye(e) {
	if (!e) return [];
	if (Array.isArray(e)) return e.map(String).filter(Boolean);
	let t = e.trim();
	if (!t || t === "[]" || t.toLowerCase() === "null") return [];
	try {
		let e = JSON.parse(t);
		if (Array.isArray(e)) return e.map(String).filter(Boolean);
	} catch {}
	return t.split(",").map((e) => e.trim()).filter(Boolean);
}
function be(e) {
	let t = { ...e };
	return delete t.autoRun, delete t.__autoRun, t;
}
function q(e, t) {
	let n = new URLSearchParams(Object.fromEntries(Object.entries(xe(t)).map(([e, t]) => [e, Array.isArray(t) ? t.join(",") : t]))).toString();
	return n ? `${e}${e.includes("?") ? "&" : "?"}${n}` : e;
}
function xe(e) {
	return Object.fromEntries(Object.entries(e).filter(([, e]) => e !== "" && e.length > 0));
}
function Se(e, t) {
	return !e || /^https?:\/\//i.test(t) ? t : `${B(e)}/${pe(t)}`;
}
function J(e, t) {
	let n = t.toLowerCase();
	for (let [t, r] of Object.entries(e ?? {})) if (t.toLowerCase() === n) return r;
}
function Y(e) {
	let t = {};
	return e.forEach((e, n) => {
		t[n.toLowerCase()] = e;
	}), t;
}
function Ce(e) {
	let t = {}, n = Z(e["x-total-count"]), r = Z(e["x-page-limit"]), i = Z(e["x-page-offset"]);
	n !== void 0 && (t.total = n), r !== void 0 && (t.limit = r), i !== void 0 && (t.offset = i);
	let a = e["x-total-relation"];
	(a === "eq" || a === "gte") && (t.totalRelation = a);
	let o = X(e["x-has-more"]);
	o !== void 0 && (t.hasMore = o);
	let s = e["x-next-cursor"];
	return s != null && s.trim() !== "" && (t.nextCursor = s), X(e["x-truncated"]) === !0 && (t.truncated = !0), Object.keys(t).length > 0 ? t : void 0;
}
function X(e) {
	if (e == null || e.trim() === "") return;
	let t = e.trim().toLowerCase();
	if (t === "true") return !0;
	if (t === "false") return !1;
}
function Z(e) {
	if (e == null || e.trim() === "") return;
	let t = parseInt(e, 10);
	return Number.isFinite(t) ? t : void 0;
}
function we(e, t) {
	let n = e.trim();
	return n !== "" && (t.toLowerCase().includes("json") || n.startsWith("{") || n.startsWith("["));
}
function Te(e) {
	if (!e || typeof e != "object") return !1;
	let t = e;
	return t.version != null && t.node != null && typeof t.node == "object";
}
function Q(e) {
	if (!e || typeof e != "object") return;
	let t = e;
	if (typeof t.plain == "string" && t.plain !== "") return t.plain;
	if (typeof t.text == "string" && t.text !== "") return t.text;
	if (Array.isArray(t.children)) for (let e of t.children) {
		let t = Q(e);
		if (t) return t;
	}
}
function $(e) {
	if (!e || typeof e != "object") return;
	let t = e.node;
	if (!t || typeof t != "object") return;
	let n = t;
	if (n.kind !== "map" || !Array.isArray(n.fields)) return;
	let r, i = !1;
	for (let e of n.fields) {
		if (!e || typeof e != "object") continue;
		let t = e;
		t.name === "Error" && (r = Q(t.value)), t.name === "Success" && Q(t.value) === "false" && (i = !0);
	}
	return i ? r : void 0;
}
function Ee(e) {
	if (!e || typeof e != "object") return;
	let t = e;
	return typeof t.error == "string" && t.error ? t.error : typeof t.message == "string" && t.message ? t.message : $(e);
}
export { _ as C, v as S, le as _, ge as a, S as b, B as c, R as d, se as f, F as g, oe as h, U as i, ie as l, ce as m, ve as n, me as o, I as p, G as r, he as s, V as t, ae as u, M as v, g as w, w as x, A as y };
