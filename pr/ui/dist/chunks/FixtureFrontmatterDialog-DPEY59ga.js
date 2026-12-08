import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { t as n } from "./jsx-runtime-C0KsAkZQ.js";
import { r } from "./UiClose-BzvHrl_N.js";
import { t as i } from "./button-n0Hr0htD.js";
import { _ as a, dt as o, ft as s, rt as c } from "./Tabs-B3bnT8VR.js";
import { n as l, t as u, u as d } from "./SegmentedControl-DrPy82tQ.js";
import { W as f, i as p, t as m } from "./SpecRuntimeBar-CMP9tkPq.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/FixtureEditor/fixture-frontmatter.js
var h = /* @__PURE__ */ new Set([
	"mode",
	"budget",
	"effort",
	"id",
	"model",
	"noCache",
	"prompt",
	"temperature"
]), g = /* @__PURE__ */ new Set([
	"mode",
	"budget",
	"effort",
	"id",
	"model",
	"noCache",
	"temperature"
]), _ = /* @__PURE__ */ new Set(["maxConcurrent", "cacheTTL"]);
function v(e) {
	let t = j(e);
	if (!t.hasFrontmatter) return {
		ok: !0,
		hasFrontmatter: !1,
		frontmatter: {},
		raw: "",
		body: e
	};
	if (!t.closed) return {
		ok: !1,
		hasFrontmatter: !0,
		error: "Frontmatter closing delimiter not found",
		raw: t.raw,
		body: t.body
	};
	let n = P(t.raw);
	return n.ok ? {
		ok: !0,
		hasFrontmatter: !0,
		frontmatter: n.value,
		raw: t.raw,
		body: t.body
	} : {
		ok: !1,
		hasFrontmatter: !0,
		error: n.error,
		raw: t.raw,
		body: t.body
	};
}
function y(e) {
	let t = L(e.ai), n = C(t), r = O(e.env);
	return r.length > 0 && (n.setup = {
		...n.setup,
		envVars: r
	}), {
		runtime: n,
		aiExtras: E(t)
	};
}
function b(e, t, n = {}) {
	let r = v(e), i = r.body;
	return A(S(r.ok ? r.frontmatter : {}, t, n), i);
}
function x(e, t) {
	let n = j(e), r = n.hasFrontmatter ? n.body : e;
	return t.trim() === "" ? r : `---\n${t.endsWith("\n") ? t : `${t}\n`}---\n${r}`;
}
function S(e, t, n = {}) {
	let r = I(e, ["ai", "env"]), i = {
		...F(L(e.ai)),
		...w(t.runtime, n),
		...D(t.aiExtras)
	}, a = k(t.runtime.setup?.envVars);
	return V(i) && (r.ai = i), V(a) && (r.env = a), r;
}
function C(e) {
	let t = {}, n = z(e.model);
	n && (t.model = n);
	let r = z(e.mode);
	r && (t.mode = r);
	let i = z(e.id);
	i && (t.id = i);
	let a = z(e.effort);
	a && (t.effort = a);
	let o = B(e.temperature);
	o != null && (t.temperature = o), e.noCache === !0 && (t.noCache = !0);
	let s = L(e.budget), c = B(e.maxTokens) ?? B(s.maxTokens), l = B(s.cost), u = B(s.maxTurns), d = z(s.timeout);
	(c != null || l != null || u != null || d) && (t.budget = {
		...l == null ? {} : { cost: l },
		...c == null ? {} : { maxTokens: c },
		...u == null ? {} : { maxTurns: u },
		...d ? { timeout: d } : {}
	});
	let f = T(e.prompt);
	return f && (t.prompt = f), t;
}
function w(e, t = {}) {
	let n = f(e), r = {};
	for (let e of h) {
		if (t.inheritModel && g.has(e)) continue;
		let i = n[e];
		i != null && (e !== "budget" || V(L(i))) && (r[e] = i);
	}
	let i = n.budget?.maxTokens;
	return i != null && !t.inheritModel && (delete r.budget, r.maxTokens = i), r;
}
function T(e) {
	if (typeof e == "string") {
		let t = z(e);
		return t ? { user: t } : void 0;
	}
	let t = L(e), n = z(t.user), r = z(t.system), i = z(t.appendSystem), a = z(t.source), o = R(t.metadata), s = {
		...n ? { user: n } : {},
		...r ? { system: r } : {},
		...i ? { appendSystem: i } : {},
		...a ? { source: a } : {},
		...o ? { metadata: o } : {}
	};
	return V(s) ? s : void 0;
}
function E(e) {
	let t = B(e.maxConcurrent), n = z(e.cacheTTL);
	return {
		...t == null ? {} : { maxConcurrent: t },
		...n ? { cacheTTL: n } : {}
	};
}
function D(e) {
	return {
		...B(e.maxConcurrent) == null ? {} : { maxConcurrent: B(e.maxConcurrent) },
		...z(e.cacheTTL) ? { cacheTTL: z(e.cacheTTL) } : {}
	};
}
function O(e) {
	if (!H(e)) return [];
	let t = [];
	for (let [n, r] of Object.entries(e)) {
		let e = n.trim();
		e && typeof r == "string" && t.push({
			name: e,
			value: r
		});
	}
	return t;
}
function k(e) {
	let t = {};
	for (let n of e ?? []) {
		let e = z(n.name);
		if (!e) continue;
		let r = typeof n.value == "string" ? n.value : void 0, i = typeof n.valueFrom == "string" ? n.valueFrom : void 0;
		r == null ? i && (t[e] = i) : t[e] = r;
	}
	return t;
}
function A(e, t) {
	if (!V(e)) return t;
	let n = s(e, {
		lineWidth: 0,
		collectionStyle: "block"
	});
	return `---\n${n.endsWith("\n") ? n : `${n}\n`}---\n${t}`;
}
function j(e) {
	let t = M(e);
	if (N(t[0] ?? "") !== "---") return { hasFrontmatter: !1 };
	for (let e = 1; e < t.length; e += 1) {
		let n = N(t[e] ?? "");
		if (n === "---" || n === "...") return {
			hasFrontmatter: !0,
			closed: !0,
			raw: t.slice(1, e).join(""),
			body: t.slice(e + 1).join("")
		};
	}
	return {
		hasFrontmatter: !0,
		closed: !1,
		raw: t.slice(1).join(""),
		body: ""
	};
}
function M(e) {
	if (e === "") return [];
	let t = e.match(/[^\n]*(?:\n|$)/g) ?? [];
	return t.at(-1) === "" && t.pop(), t;
}
function N(e) {
	return e.replace(/\r?\n$/, "").trim();
}
function P(e) {
	if (e.trim() === "") return {
		ok: !0,
		value: {}
	};
	let t = o(e, { prettyErrors: !1 }), n = t.errors[0];
	if (n) return {
		ok: !1,
		error: n.message
	};
	let r = t.toJSON();
	return r == null ? {
		ok: !0,
		value: {}
	} : H(r) ? {
		ok: !0,
		value: r
	} : {
		ok: !1,
		error: "Frontmatter root must be an object"
	};
}
function F(e) {
	return I(e, [.../* @__PURE__ */ new Set([
		...h,
		..._,
		"maxTokens"
	])]);
}
function I(e, t) {
	let n = new Set(t);
	return Object.fromEntries(Object.entries(e).filter(([e]) => !n.has(e)));
}
function L(e) {
	return H(e) ? e : {};
}
function R(e) {
	if (!H(e)) return;
	let t = {};
	for (let [n, r] of Object.entries(e)) {
		let e = n.trim();
		e && typeof r == "string" && (t[e] = r);
	}
	return V(t) ? t : void 0;
}
function z(e) {
	return typeof e == "string" && e.trim() ? e.trim() : void 0;
}
function B(e) {
	return typeof e == "number" && Number.isFinite(e) ? e : void 0;
}
function V(e) {
	return Object.keys(e).length > 0;
}
function H(e) {
	return typeof e == "object" && !!e && !Array.isArray(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/FixtureEditor/FixtureFrontmatterDialog.js
var U = /* @__PURE__ */ e(t(), 1), W = /* @__PURE__ */ e(n(), 1), G = {
	runtime: {},
	aiExtras: {}
}, K = [{
	id: "same",
	label: "Use same model"
}, {
	id: "different",
	label: "Use different model for verification"
}], q = ["model", "prompt"], J = [
	"model",
	"prompt",
	"environment"
], Y = ["prompt", "environment"], X = ["environment"];
function Z({ open: e, markdown: t, onChange: n, onClose: o, options: s }) {
	let f = (0, U.useMemo)(() => v(t), [t]), h = (0, U.useMemo)(() => f.ok ? y(f.frontmatter) : G, [f]), g = s?.mode === "verification", _ = (0, U.useMemo)(() => Q(h.runtime) ? "different" : "same", [h.runtime]), [S, C] = (0, U.useState)(h), [w, T] = (0, U.useState)(f.raw), [E, D] = (0, U.useState)(_);
	(0, U.useEffect)(() => {
		e && (C(h), T(f.raw), D(_));
	}, [
		h,
		_,
		e,
		f.raw
	]);
	let O = f.ok ? JSON.stringify(S) !== JSON.stringify(h) || g && E !== _ : w !== f.raw, k = () => {
		n(f.ok ? b(t, S, { inheritModel: g && E === "same" }) : x(t, w)), o();
	}, A = g && E === "same" ? Y : g ? J : q, j = g ? /* @__PURE__ */ (0, W.jsx)("div", {
		className: "pb-density-3",
		children: /* @__PURE__ */ (0, W.jsx)(u, {
			"aria-label": "Verification model",
			value: E,
			options: K,
			onChange: (e) => D(e),
			size: "lg",
			wrap: !0,
			className: "w-full"
		})
	}) : void 0;
	return /* @__PURE__ */ (0, W.jsx)(l, {
		open: e,
		onClose: o,
		confirmClose: O,
		title: "Fixture frontmatter",
		size: "2xl",
		className: "h-[92vh]",
		footer: /* @__PURE__ */ (0, W.jsxs)("div", {
			className: "flex items-center justify-between gap-3",
			children: [/* @__PURE__ */ (0, W.jsx)("span", {
				className: "text-xs text-muted-foreground",
				children: f.ok ? "ai / env" : "YAML source"
			}), /* @__PURE__ */ (0, W.jsxs)("div", {
				className: "flex items-center gap-2",
				children: [/* @__PURE__ */ (0, W.jsx)(i, {
					type: "button",
					variant: "outline",
					size: "sm",
					onClick: o,
					children: "Cancel"
				}), /* @__PURE__ */ (0, W.jsxs)(i, {
					type: "button",
					size: "sm",
					onClick: k,
					children: [/* @__PURE__ */ (0, W.jsx)(r, {
						icon: d,
						className: "size-4"
					}), "Save frontmatter"]
				})]
			})]
		}),
		children: f.ok ? /* @__PURE__ */ (0, W.jsx)("div", {
			className: "min-h-0",
			children: /* @__PURE__ */ (0, W.jsx)(p, {
				value: S.runtime,
				onChange: (e) => C((t) => ({
					...t,
					runtime: e
				})),
				models: s?.models,
				families: s?.families,
				tools: s?.tools,
				permissionCatalog: s?.permissionCatalog,
				secretSelector: s?.secretSelector,
				cliOptions: s?.cliOptions,
				sections: A,
				showHeader: !1,
				beforeSections: /* @__PURE__ */ (0, W.jsxs)("div", {
					className: "space-y-density-3",
					children: [j, A.includes("model") && /* @__PURE__ */ (0, W.jsx)(m, {
						value: S.runtime,
						onChange: (e) => C((t) => ({
							...t,
							runtime: e
						})),
						models: s?.models,
						families: s?.families,
						sections: A
					})]
				}),
				defaultCollapsedSections: g ? X : void 0
			})
		}) : /* @__PURE__ */ (0, W.jsxs)("div", {
			className: "grid gap-3",
			children: [/* @__PURE__ */ (0, W.jsxs)("div", {
				className: "flex items-center gap-2",
				children: [/* @__PURE__ */ (0, W.jsx)(a, {
					variant: "status",
					status: "error",
					size: "xs",
					clickToCopy: !1,
					children: "YAML error"
				}), /* @__PURE__ */ (0, W.jsx)("span", {
					className: "text-xs text-muted-foreground",
					children: f.error
				})]
			}), /* @__PURE__ */ (0, W.jsxs)("label", {
				className: "grid gap-2 text-xs text-muted-foreground",
				children: [/* @__PURE__ */ (0, W.jsxs)("span", {
					className: "inline-flex items-center gap-1.5",
					children: [/* @__PURE__ */ (0, W.jsx)(r, {
						icon: c,
						className: "size-4"
					}), "Frontmatter source"]
				}), /* @__PURE__ */ (0, W.jsx)("textarea", {
					"aria-label": "Frontmatter source",
					value: w,
					onChange: (e) => T(e.currentTarget.value),
					spellCheck: !1,
					className: "min-h-80 w-full resize-y rounded-md border border-input bg-background px-3 py-2 font-mono text-xs leading-5 text-foreground shadow-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
				})]
			})]
		})
	});
}
function Q(e) {
	return !!(e.model || e.mode || e.id || e.effort || e.temperature != null || e.noCache || e.budget);
}
export { Z as FixtureFrontmatterDialog };
