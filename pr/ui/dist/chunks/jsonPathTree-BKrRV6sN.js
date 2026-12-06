// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/jsonPathTree.js
var e = /^[A-Za-z_$][A-Za-z0-9_$]*$/;
function t(e) {
	return Array.isArray(e) ? "array" : typeof e == "object" && e ? "object" : "scalar";
}
function n(t, n) {
	return typeof n == "number" ? `${t}[${n}]` : e.test(n) ? `${t}.${n}` : `${t}[${JSON.stringify(n)}]`;
}
function r(e) {
	if (Array.isArray(e)) return `[${e.length} item${e.length === 1 ? "" : "s"}]`;
	if (typeof e == "object" && e) {
		let t = Object.keys(e).length;
		return `{${t} ${t === 1 ? "property" : "properties"}}`;
	}
	return typeof e == "string" ? JSON.stringify(e.length > 80 ? `${e.slice(0, 77)}…` : e) : String(e);
}
function i(e) {
	return Array.isArray(e) ? e.length : typeof e == "object" && e ? Object.keys(e).length : 0;
}
function a(e, o, s, c = {}) {
	let { maxDepth: l = 12, maxObjectProperties: u = 100, arrayMode: d = "first" } = c, f = t(e), p = {
		key: o,
		path: o,
		value: e,
		kind: f,
		summary: r(e),
		childCount: i(e)
	};
	return f === "scalar" || s >= l || (p.children = (Array.isArray(e) ? d === "all" ? e.map((e, t) => [t, e]) : e.length > 0 ? [[0, e[0]]] : [] : Object.entries(e).slice(0, u)).map(([e, t]) => a(t, n(o, e), s + 1, c))), p;
}
function o(e, a = {}) {
	let { maxChildren: o = 1e3, parseEmbeddedJSON: l = !0, keyPrefix: u = "" } = a, d = /* @__PURE__ */ new Map(), f = /* @__PURE__ */ new Map();
	function p(e) {
		if (!l || typeof e.value != "string") return;
		if (f.has(e.key)) return f.get(e.key);
		let n = e.value.trim(), r;
		if (n.startsWith("{") || n.startsWith("[")) try {
			let e = JSON.parse(n);
			t(e) !== "scalar" && (r = e);
		} catch {
			r = void 0;
		}
		return f.set(e.key, r), r;
	}
	function m(e) {
		let n = p(e), r = n === void 0 ? {
			value: e.value,
			path: e.path
		} : {
			value: n,
			path: "$"
		}, i = n === void 0 ? e.root : e.root ?? s(e.path);
		i !== void 0 && (r.root = i);
		let a = n === void 0 ? e.origin : {
			path: e.path,
			kind: t(n),
			...e.origin ? { outer: e.origin } : {}
		};
		return a !== void 0 && (r.origin = a), r;
	}
	function h(e, n, a, o, s) {
		let c = d.get(a);
		if (c) return c;
		let l = {
			key: a,
			path: n,
			value: e,
			kind: t(e),
			summary: r(e),
			childCount: i(e)
		};
		return o !== void 0 && (l.root = o), s !== void 0 && (l.origin = s), d.set(a, l), l;
	}
	function g(e) {
		return Array.isArray(e) ? e.map((e, t) => [t, e]) : typeof e == "object" && e ? Object.entries(e) : [];
	}
	function _(e) {
		if (e.children) return e.children;
		let t = m(e), r = g(t.value), i = Math.min(r.length, o), a = r.slice(0, i).map(([r, i]) => {
			let a = n(t.path, r);
			return h(i, a, `${e.key}>${a}`, t.root, t.origin);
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
	function v(e) {
		if (e.kind === "more") return !1;
		if (e.kind !== "scalar") return e.childCount > 0;
		let t = p(e);
		return t !== void 0 && i(t) > 0;
	}
	let y = h(e, "$", `${u}$`, void 0, void 0);
	return {
		roots: e === void 0 ? [] : [y],
		getChildren: (e) => e.children,
		hasMoreChildren: (e) => e.children === void 0 && v(e),
		expandable: v,
		loadChildren: (e) => Promise.resolve(_(e)),
		materializePath: (e) => {
			let t = c(e);
			if (!t) return;
			let r = y;
			for (let e of t) {
				let t = n(m(r).path, e), i = _(r).find((e) => e.path === t);
				if (!i) return;
				r = i;
			}
			return r;
		}
	};
}
function s(e) {
	return c(e)?.slice(0, 1).map(String)[0];
}
function c(e) {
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
export { o as n, c as r, a as t };
