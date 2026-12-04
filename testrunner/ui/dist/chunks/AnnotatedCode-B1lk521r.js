import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { n as t, t as n } from "./jsx-runtime-x7lXiKn0.js";
import { t as r } from "./react-dom-Btt9x39b.js";
import { t as i } from "./Icon-1TqAK9JI.js";
import { C as a } from "./UiLogoHuggingface-BcHeZaOI.js";
import { a as o } from "./SplitButton-CN9HMxGY.js";
import { t as s } from "./ProblemActions-sB-zsOGk.js";
import { o as c } from "./CodeDiff-DOcAen9V.js";
import { a as l } from "./button-C_EhpA5z.js";
import { r as u, t as d } from "./css-CObbRxhk.js";
import { r as f, t as p } from "./html-BBG82E7d.js";
import { n as m, t as h } from "./typescript-waZWeCi5.js";
import { r as g, t as _ } from "./javascript-BP46_wRw.js";
import { n as v, t as y } from "./less-MVv8MleY.js";
import { n as b, t as x } from "./scss-CgpKWexY.js";
import { t as S } from "./MonacoEditor-BWNhKCSN.js";
import { A as C, C as w, D as T, E, M as D, N as O, O as k, S as A, T as ee, _ as j, a as M, b as te, c as N, d as ne, f as re, g as P, h as ie, i as ae, j as oe, k as F, l as I, m as se, n as L, o as R, p as ce, r as z, s as B, u as le, v as V, w as H, x as U, y as ue } from "./FilesTab-CY37QL5t.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/monaco-language.js
var W = /* @__PURE__ */ e(t(), 1), G = n(), K = {
	go: "go",
	ts: "typescript",
	tsx: "typescript",
	mts: "typescript",
	cts: "typescript",
	js: "javascript",
	jsx: "javascript",
	mjs: "javascript",
	cjs: "javascript",
	json: "json",
	jsonc: "json",
	yaml: "yaml",
	yml: "yaml",
	md: "markdown",
	mdx: "markdown",
	py: "python",
	rb: "ruby",
	rs: "rust",
	java: "java",
	kt: "kotlin",
	c: "c",
	h: "c",
	cc: "cpp",
	cpp: "cpp",
	hpp: "cpp",
	cs: "csharp",
	php: "php",
	sh: "shell",
	bash: "shell",
	zsh: "shell",
	sql: "sql",
	css: "css",
	scss: "scss",
	less: "less",
	html: "html",
	xml: "xml",
	toml: "ini",
	ini: "ini",
	dockerfile: "dockerfile",
	proto: "protobuf",
	tf: "hcl",
	hcl: "hcl"
};
function q(e) {
	let t = c(e);
	return t && K[t] || "plaintext";
}
var J = {
	typescript: "findings-typescript",
	javascript: "findings-javascript",
	json: "findings-json",
	css: "findings-css",
	scss: "findings-scss",
	less: "findings-less",
	html: "findings-html"
};
function de(e) {
	let t = q(e);
	return J[t] ?? t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentPersistenceBoundary.js
function Y({ scope: e, children: t }) {
	let n = (0, W.useMemo)(() => e ? D(e) : null, [e]);
	return /* @__PURE__ */ (0, G.jsxs)(oe.Provider, {
		value: n,
		children: [t, n && /* @__PURE__ */ (0, G.jsx)(X, { store: n })]
	});
}
function X({ store: e }) {
	(0, W.useSyncExternalStore)(e.subscribe, () => e.version);
	let t = e.drafts();
	return !e.error && t.length === 0 ? null : /* @__PURE__ */ (0, G.jsxs)("div", {
		className: "fixed bottom-2 left-2 max-w-sm rounded border bg-background p-2 text-xs shadow",
		children: [e.error && /* @__PURE__ */ (0, G.jsx)("p", {
			role: "alert",
			"data-comment-storage-error": !0,
			children: e.error
		}), t.length > 0 && /* @__PURE__ */ (0, G.jsxs)("details", { children: [
			/* @__PURE__ */ (0, G.jsxs)("summary", { children: [
				"Saved drafts (",
				t.length,
				")"
			] }),
			/* @__PURE__ */ (0, G.jsx)("p", { children: "Drafts remain available here if their original target disappears." }),
			t.map(({ key: t, body: n }) => /* @__PURE__ */ (0, G.jsxs)("div", {
				className: "space-y-1 border-t py-2",
				children: [
					/* @__PURE__ */ (0, G.jsx)("p", {
						className: "whitespace-pre-wrap",
						children: n
					}),
					/* @__PURE__ */ (0, G.jsx)("button", {
						type: "button",
						onClick: () => void o(n),
						children: "Copy draft"
					}),
					" ",
					/* @__PURE__ */ (0, G.jsx)("button", {
						type: "button",
						onClick: () => e.discardDraft(t),
						children: "Discard draft"
					})
				]
			}, t))
		] })]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentProvider.js
var fe = {};
function pe(e) {
	return /* @__PURE__ */ (0, G.jsx)(Y, {
		...e.persistenceKey ? { scope: e.persistenceKey } : {},
		children: /* @__PURE__ */ (0, G.jsx)(Z, { ...e })
	});
}
function Z({ children: e, comments: t, config: n, resolveAnchor: r = se, onRailModeChange: i, onScrollToAnchor: a, getAnchorTop: o, onCreate: s, onReply: c, onUpdateStatus: l, onClose: u, onAcknowledge: d, onAssign: f, onUpdateRating: p, onDelete: m, onEdit: h, onEditReply: g, onDeleteReply: _, onCreateTodo: v, onChecklistToggle: y, onMention: b, onApplyProposal: x, onRejectProposal: S, onRequestRevision: C, loadProposalDiff: w, initialRailMode: T = "closed", railHeaderActions: D, persistenceKey: k }) {
	let [A, j] = O("rail", T), [M, N] = O("focused-anchor", null), [P, ie] = (0, W.useState)(null), [ae, oe] = (0, W.useState)(k);
	ae !== k && (oe(k), ie(null));
	let F = (0, W.useRef)({
		setRailMode: j,
		setFocusedAnchor: N
	}), I = (0, W.useRef)(A), L = (0, W.useRef)(i), R = (0, W.useRef)(a), z = (0, W.useRef)(o), B = (0, W.useRef)(r), V = (0, W.useRef)({}), H = (0, W.useRef)(null), U = (0, W.useMemo)(() => ee(t), [t]), K = (0, W.useMemo)(() => E(t), [t]), [q] = (0, W.useState)(ce);
	(0, W.useLayoutEffect)(() => {
		F.current = {
			setRailMode: j,
			setFocusedAnchor: N
		}, I.current = A, L.current = i, R.current = a, z.current = o, B.current = r;
	}, [
		j,
		N,
		A,
		i,
		a,
		o,
		r
	]);
	let J = (0, W.useCallback)((e) => {
		F.current.setFocusedAnchor(e), I.current = "focused", F.current.setRailMode("focused"), L.current?.("focused");
	}, []), de = (0, W.useCallback)(() => {
		let e = I.current === "all" ? "closed" : "all";
		I.current = e, F.current.setRailMode(e), L.current?.(e);
	}, []), Y = (0, W.useCallback)(() => {
		I.current = "closed", F.current.setRailMode("closed"), L.current?.("closed");
	}, []), X = (0, W.useCallback)((e, t) => {
		if (!t) {
			delete V.current[e];
			return;
		}
		let n = V.current[e];
		if (n && n !== t) throw Error(`Comment anchor "${e}" is registered by multiple elements`);
		V.current[e] = t;
	}, []), pe = (0, W.useCallback)((e) => {
		if (z.current) return z.current(e);
		let t = B.current(e, Object.keys(V.current)), n = t ? V.current[t] : null, r = H.current;
		return !n || !r ? null : n.getBoundingClientRect().top - r.getBoundingClientRect().top;
	}, []), Z = (0, W.useCallback)((e, t = {}) => {
		if (R.current) return R.current(e, t);
		let n = B.current(e, Object.keys(V.current)), r = n ? V.current[n] : null, i = H.current;
		if (!r || !i) return !1;
		let a = i.getBoundingClientRect(), o = r.getBoundingClientRect(), s = t.offset ?? 0, c = t.block === "center" ? i.scrollTop + o.top - a.top + o.height / 2 - i.clientHeight / 2 - s : i.scrollTop + o.top - a.top - s;
		return i.scrollTo({
			top: Math.max(0, c),
			behavior: t.behavior ?? "smooth"
		}), !0;
	}, []);
	(0, W.useEffect)(() => {
		A === "focused" && !M && Y();
	}, [
		Y,
		A,
		M
	]);
	let Q = (0, W.useMemo)(() => ({
		...s ? { onCreate: s } : {},
		...c ? { onReply: c } : {},
		...l ? { onUpdateStatus: l } : {},
		...u ? { onClose: u } : {},
		...d ? { onAcknowledge: d } : {},
		...f ? { onAssign: f } : {},
		...p ? { onUpdateRating: p } : {},
		...m ? { onDelete: m } : {},
		...h ? { onEdit: h } : {},
		...g ? { onEditReply: g } : {},
		..._ ? { onDeleteReply: _ } : {},
		...v ? { onCreateTodo: v } : {},
		...y ? { onChecklistToggle: y } : {},
		...b ? { onMention: b } : {},
		...x ? { onApplyProposal: x } : {},
		...S ? { onRejectProposal: S } : {},
		...C ? { onRequestRevision: C } : {},
		...w ? { loadProposalDiff: w } : {}
	}), [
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
		S,
		C,
		w
	]), me = te(Q) ?? fe;
	(0, W.useLayoutEffect)(() => {
		q.update(K, A, M, P);
	}, [
		q,
		K,
		A,
		M,
		P
	]);
	let [he] = (0, W.useState)(() => ({
		focusAnchor: J,
		registerAnchor: X,
		scrollToAnchor: Z,
		contentRef: H
	})), ge = (0, W.useMemo)(() => ({
		comments: t,
		config: n,
		callbacks: Q,
		commentCounts: U,
		commentMeta: K,
		railMode: A,
		railHeaderActions: D,
		focusedAnchor: M,
		focusAnchor: J,
		openCommentList: de,
		closeRail: Y,
		registerAnchor: X,
		getAnchorTop: pe,
		scrollToAnchor: Z,
		contentRef: H,
		highlightAnchor: P,
		setHighlightAnchor: ie
	}), [
		t,
		n,
		Q,
		U,
		K,
		A,
		D,
		M,
		J,
		de,
		Y,
		X,
		pe,
		Z,
		P
	]);
	return /* @__PURE__ */ (0, G.jsx)(ne.Provider, {
		value: q,
		children: /* @__PURE__ */ (0, G.jsx)(le.Provider, {
			value: he,
			children: /* @__PURE__ */ (0, G.jsx)(re.Provider, {
				value: ge,
				children: /* @__PURE__ */ (0, G.jsx)(ue.Provider, {
					value: me,
					children: e
				})
			})
		})
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/comments/CommentSidePanel.js
function Q(e) {
	return e === "__document__" ? "General" : e.replace(/\[\d+\]/g, "").replaceAll(".", " › ").replaceAll("_", " ").trim();
}
function me(e) {
	return (t) => e.anchorLabels?.[t] ?? e.formatAnchorLabel?.(t) ?? Q(t);
}
function he({ roots: e, drift: t, label: n }) {
	let r = /* @__PURE__ */ new Map();
	for (let n of e) {
		let e = n.anchor ?? "__document__";
		t[e] && r.set(e, [...r.get(e) ?? [], n.id]);
	}
	return [...r].map(([e, r]) => ({
		ids: r,
		anchor: e,
		label: n(e),
		drift: t[e]
	}));
}
function ge({ label: e }) {
	return /* @__PURE__ */ (0, G.jsx)("span", {
		"data-testid": "comment-location-meta",
		title: e,
		className: "inline-block max-w-full truncate rounded-full bg-muted px-2 py-1 align-middle text-[10px] font-medium text-muted-foreground",
		children: e
	});
}
function _e({ active: e, onClick: t, children: n, testId: r }) {
	return /* @__PURE__ */ (0, G.jsxs)("button", {
		type: "button",
		onClick: t,
		"data-testid": r,
		className: l("inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-medium shadow-sm transition-colors [@media(pointer:coarse)]:min-h-11 [@media(pointer:coarse)]:text-sm", e ? "border-primary bg-primary text-primary-foreground" : "border-border bg-background text-muted-foreground hover:text-foreground"),
		children: [/* @__PURE__ */ (0, G.jsx)(i, {
			icon: a,
			className: "text-xs"
		}), n]
	});
}
function ve(e) {
	return Object.keys(e.commentMeta).sort((t, n) => {
		if (t === "__document__") return -1;
		if (n === "__document__") return 1;
		let r = e.getAnchorTop(t), i = e.getAnchorTop(n);
		return r == null && i == null ? t.localeCompare(n) : r == null ? 1 : i == null ? -1 : r === i ? t.localeCompare(n) : r - i;
	});
}
function ye(e, t) {
	let n = w(e);
	return T(e).sort((e, n) => {
		let r = t.get(e.anchor ?? "__document__") ?? 2 ** 53 - 1, i = t.get(n.anchor ?? "__document__") ?? 2 ** 53 - 1;
		return r === i ? e.createdAt === n.createdAt ? String(e.id).localeCompare(String(n.id)) : e.createdAt.localeCompare(n.createdAt) : r - i;
	}).flatMap((e) => [e, ...F(n.get(e.id) ?? [])]);
}
function be({ ctx: e, comments: t, label: n, emptyLabel: r, threadToMarkdown: i, renderRootDetails: a, extraAssignItems: o, detailOptions: s, drift: c }) {
	let l = (0, W.useMemo)(() => ye(t, new Map(ve(e).map((e, t) => [e, t]))), [e, t]), u = H(l, e.config, e.callbacks);
	function d(t, n) {
		let r = t.target;
		if (r.closest("button, a, details, input, textarea, select, [contenteditable=\"true\"]")) return;
		let i = r.closest("[role=\"button\"]");
		i && i !== r.closest("[data-comment-kind]") || (n === "__document__" || e.scrollToAnchor(n, {
			behavior: "smooth",
			block: "start",
			offset: 12
		})) && e.focusAnchor(n);
	}
	return l.length === 0 ? /* @__PURE__ */ (0, G.jsx)("p", {
		className: "rounded-lg bg-muted/40 px-3 py-2 text-xs text-muted-foreground",
		children: r
	}) : /* @__PURE__ */ (0, G.jsx)("div", {
		"data-testid": "comment-all-rail",
		className: "space-y-3 overflow-y-auto pr-1",
		children: /* @__PURE__ */ (0, G.jsx)(V, {
			...s,
			comments: l,
			config: e.config,
			compact: !0,
			renderRootMeta: (t) => {
				let r = t.anchor ?? "__document__", i = c?.[r]?.state, a = r === "__document__" || e.getAnchorTop(r) != null;
				return /* @__PURE__ */ (0, G.jsx)(ge, { label: `${n(r)}${i ? ` · ${C[i]}` : a ? "" : " · Unavailable"}` });
			},
			getThreadProps: (t) => ({
				"data-testid": "comment-feed-item",
				onMouseEnter: () => e.setHighlightAnchor(t.anchor ?? "__document__"),
				onMouseLeave: () => e.setHighlightAnchor(null),
				onClick: (e) => d(e, t.anchor ?? "__document__")
			}),
			...u,
			...a ? { renderRootDetails: a } : {},
			...o ? { extraAssignItems: o } : {},
			...i ? { threadToMarkdown: i } : {}
		})
	});
}
function xe({ ctx: e, comments: t, anchor: n, label: r, compact: i, threadToMarkdown: a, renderRootDetails: o, createActions: s, extraAssignItems: c, hideComposer: l, detailOptions: u }) {
	let d = k(t, n), f = d.length > 0;
	return /* @__PURE__ */ (0, G.jsxs)("div", {
		className: "space-y-3",
		"data-comment-anchor": n,
		children: [/* @__PURE__ */ (0, G.jsx)(ge, { label: n === "__document__" ? "Whole-page comment" : `Attached to ${r}` }), /* @__PURE__ */ (0, G.jsx)(j, {
			...u,
			comments: d,
			config: e.config,
			anchor: n,
			compact: i ?? !1,
			autoFocusComposer: !f,
			hideComposer: l ?? !1,
			defaultExpanded: f,
			composerPlaceholder: f ? "Add another top-level comment…" : "Add a comment…",
			...e.callbacks,
			...o ? { renderRootDetails: o } : {},
			...s ? { createActions: s } : {},
			...c ? { extraAssignItems: c } : {},
			...a ? { threadToMarkdown: a } : {}
		})]
	});
}
function Se(e) {
	let t = {
		...e.previewLines === void 0 ? {} : { previewLines: e.previewLines },
		...e.detailTabs ? { detailTabs: e.detailTabs } : {},
		...e.onMaximizedChange ? { onMaximizedChange: e.onMaximizedChange } : {}
	}, n = P(), r = me(e), i = (0, W.useRef)(null), a = (0, W.useRef)(null), [o, s] = (0, W.useState)(null), [c, u] = O("stage", "active"), d = n?.railMode === "focused" ? n.focusedAnchor : null;
	if ((0, W.useEffect)(() => {
		if (!n || e.focusedAlignment !== "anchor" || !d) {
			s(null);
			return;
		}
		let t = n.contentRef.current, r = i.current, o = a.current;
		if (!t || !r || !o) return;
		let c = () => {
			let e = n.getAnchorTop(d), i = t.getBoundingClientRect(), a = i.height > 0 && r.getBoundingClientRect().top >= i.bottom;
			if (e == null || a) {
				s(null);
				return;
			}
			let c = e + t.getBoundingClientRect().top, l = (Number.parseFloat(o.style.top) || 0) + c - o.getBoundingClientRect().top;
			s(Math.max(0, l));
		};
		c(), window.addEventListener("scroll", c, {
			capture: !0,
			passive: !0
		}), window.addEventListener("resize", c);
		let l = typeof ResizeObserver > "u" ? null : new ResizeObserver(c);
		return l?.observe(t), l?.observe(r), l?.observe(o), () => {
			window.removeEventListener("scroll", c, !0), window.removeEventListener("resize", c), l?.disconnect();
		};
	}, [
		n,
		d,
		e.focusedAlignment
	]), e.onRetarget && !e.pickAnchor) throw Error("CommentSidePanel: `onRetarget` needs `pickAnchor`, the pick that finds the new anchor");
	if (!n) return null;
	let f = e.onRetarget && e.pickAnchor ? {
		pickAnchor: e.pickAnchor,
		onRetarget: e.onRetarget
	} : void 0, p = T(n.comments).reduce((e, t) => {
		let r = U(n.config, t.status);
		return r && (e[r] += 1), e;
	}, {
		active: 0,
		resolved: 0,
		closed: 0
	}), m = A(n.comments, n.config, c);
	if (n.railMode === "closed" && p.active + p.resolved + p.closed === 0) return null;
	function h(e) {
		u(e), n?.railMode !== "all" && n?.openCommentList();
	}
	return /* @__PURE__ */ (0, G.jsxs)("aside", {
		ref: i,
		"data-testid": "comment-side-panel",
		className: l("relative w-[320px] max-w-full space-y-3", e.className),
		children: [
			/* @__PURE__ */ (0, G.jsxs)("div", {
				"data-testid": "comment-rail-header",
				className: "sticky top-0 z-20 flex flex-wrap items-center gap-2 bg-background py-2",
				children: [
					(p.active > 0 || n.railMode === "all") && /* @__PURE__ */ (0, G.jsx)(_e, {
						active: n.railMode === "all" && c === "active",
						onClick: () => h("active"),
						testId: "comment-open-all",
						children: n.railMode === "closed" ? `Open comments (${p.active})` : n.railMode === "focused" ? `All comments (${p.active})` : `Open (${p.active})`
					}),
					p.resolved > 0 && /* @__PURE__ */ (0, G.jsxs)("button", {
						type: "button",
						"aria-pressed": n.railMode === "all" && c === "resolved",
						onClick: () => h("resolved"),
						className: l("rounded-full border px-2 py-1 text-xs font-medium transition-colors [@media(pointer:coarse)]:min-h-11 [@media(pointer:coarse)]:px-3 [@media(pointer:coarse)]:text-sm", n.railMode === "all" && c === "resolved" ? "border-primary bg-primary text-primary-foreground" : "border-border bg-background text-muted-foreground hover:text-foreground"),
						children: [
							"Resolved (",
							p.resolved,
							")"
						]
					}),
					p.closed > 0 && /* @__PURE__ */ (0, G.jsxs)("button", {
						type: "button",
						"aria-pressed": n.railMode === "all" && c === "closed",
						onClick: () => h("closed"),
						className: l("rounded-full border px-2 py-1 text-xs font-medium transition-colors [@media(pointer:coarse)]:min-h-11 [@media(pointer:coarse)]:px-3 [@media(pointer:coarse)]:text-sm", n.railMode === "all" && c === "closed" ? "border-primary bg-primary text-primary-foreground" : "border-border bg-background text-muted-foreground hover:text-foreground"),
						children: [
							"Closed (",
							p.closed,
							")"
						]
					}),
					n.railMode !== "closed" && /* @__PURE__ */ (0, G.jsx)("button", {
						type: "button",
						onClick: n.closeRail,
						className: "ml-auto rounded-md px-2 py-1 text-xs font-medium text-muted-foreground hover:bg-muted hover:text-foreground [@media(pointer:coarse)]:min-h-11 [@media(pointer:coarse)]:px-3 [@media(pointer:coarse)]:text-sm",
						children: n.railMode === "all" ? "Close" : "Hide"
					})
				]
			}),
			n.railMode !== "closed" && e.drift && /* @__PURE__ */ (0, G.jsx)(L, {
				items: he({
					roots: T(m),
					drift: e.drift,
					label: r
				}),
				retarget: f,
				onSelect: (e) => n.focusAnchor(e.anchor)
			}),
			n.railMode === "all" ? /* @__PURE__ */ (0, G.jsx)(be, {
				detailOptions: t,
				drift: e.drift,
				ctx: n,
				comments: m,
				label: r,
				emptyLabel: c === "active" ? "No open comments." : c === "resolved" ? "No resolved comments." : "No closed comments.",
				...e.threadToMarkdown ? { threadToMarkdown: e.threadToMarkdown } : {},
				...e.renderRootDetails ? { renderRootDetails: e.renderRootDetails } : {},
				...e.extraAssignItems ? { extraAssignItems: e.extraAssignItems } : {}
			}) : n.railMode === "focused" && n.focusedAnchor ? /* @__PURE__ */ (0, G.jsx)("div", {
				ref: a,
				"data-testid": "comment-focused-rail",
				className: "relative space-y-3",
				style: o == null ? void 0 : { top: o },
				children: /* @__PURE__ */ (0, G.jsx)(xe, {
					detailOptions: t,
					hideComposer: e.hideComposer ?? !1,
					ctx: n,
					comments: n.comments,
					anchor: n.focusedAnchor,
					...e.createActions ? { createActions: e.createActions } : {},
					label: r(n.focusedAnchor),
					...e.compact === void 0 ? {} : { compact: e.compact },
					...e.threadToMarkdown ? { threadToMarkdown: e.threadToMarkdown } : {},
					...e.renderRootDetails ? { renderRootDetails: e.renderRootDetails } : {},
					...e.extraAssignItems ? { extraAssignItems: e.extraAssignItems } : {}
				})
			}) : null
		]
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/monaco/source-comments.js
function Ce(e, t) {
	let n = t()?.onCreate ? e.addAction({
		id: "comment-selection",
		label: "Comment on selection",
		contextMenuGroupId: "navigation",
		contextMenuOrder: 2,
		run: () => {
			let n = e.getSelection();
			n && t()?.onCreate?.({
				startLine: n.startLineNumber,
				endLine: n.endColumn === 1 && n.endLineNumber > n.startLineNumber ? n.endLineNumber - 1 : n.endLineNumber
			});
		}
	}) : void 0;
	e.updateOptions({ glyphMargin: !0 });
	let r = e.onMouseDown((e) => {
		if (e.target.type !== 2 || !e.target.position) return;
		let n = e.target.position.lineNumber, r = t()?.ranges.find((e) => e.startLine <= n && e.endLine >= n);
		r ? t()?.onSelect(r.id) : t()?.canCreateOnLine?.(n) !== !1 && t()?.onCreate?.({
			startLine: n,
			endLine: n
		});
	});
	return { dispose() {
		n?.dispose(), r.dispose();
	} };
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/findings-languages.js
var we = {
	conf: _,
	language: g
}, Te = {
	"findings-typescript": {
		conf: h,
		language: m
	},
	"findings-javascript": we,
	"findings-json": we,
	"findings-css": {
		conf: d,
		language: u
	},
	"findings-scss": {
		conf: x,
		language: b
	},
	"findings-less": {
		conf: y,
		language: v
	},
	"findings-html": {
		conf: p,
		language: f
	}
};
function Ee(e) {
	let t = new Set(e.getLanguages().map((e) => e.id));
	for (let [n, { conf: r, language: i }] of Object.entries(Te)) t.has(n) || (e.register({ id: n }), e.setMonarchTokensProvider(n, i), e.setLanguageConfiguration(n, r));
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/file-findings/AnnotatedCode.js
var De = /* @__PURE__ */ e(r(), 1), Oe = "findings", ke = {
	error: "bg-red-500 opacity-10",
	warning: "bg-amber-500 opacity-10",
	info: "bg-sky-500 opacity-10"
}, $ = "ml-1 mt-1 size-3 rounded-full", Ae = {
	error: `${$} bg-red-500`,
	warning: `${$} bg-amber-500`,
	info: `${$} bg-sky-500`
}, je = `${$} bg-primary`, Me = 20;
function Ne(e, t) {
	let { MarkerSeverity: n } = e;
	return {
		error: n.Error,
		warning: n.Warning,
		info: n.Info
	}[t];
}
function Pe(e, t) {
	return `file:///${(t.startsWith("/") ? t : `${e ?? ""}/${t}`).replace(/^\/+/, "").split("/").map(encodeURIComponent).join("/")}`;
}
function Fe(e, t, n) {
	return e.map((e) => {
		let r = e.endLine ?? e.line;
		return {
			severity: Ne(n, e.severity),
			message: e.message,
			source: e.source,
			...e.rule ? { code: e.rule } : {},
			startLineNumber: e.line,
			startColumn: e.column ?? 1,
			endLineNumber: r,
			endColumn: e.endColumn ?? t.getLineMaxColumn(r)
		};
	});
}
function Ie(e, t, n) {
	let [r, i] = (0, W.useState)([]);
	return (0, W.useEffect)(() => {
		if (!e || !n) return i([]);
		let r = /* @__PURE__ */ new Map();
		for (let e of t) r.set(e.line, [...r.get(e.line) ?? [], e]);
		let a = [...r].map(([e, t]) => ({
			line: e,
			findings: t.sort(ae),
			node: document.createElement("div")
		})), o = [];
		return e.editor.changeViewZones((e) => {
			for (let t of a) o.push(e.addZone({
				afterLineNumber: t.line,
				heightInPx: t.findings.length * Me,
				domNode: t.node,
				suppressMouseDown: !0
			}));
		}), i(a), () => e.editor.changeViewZones((e) => o.forEach((t) => e.removeZone(t)));
	}, [
		e,
		t,
		n
	]), r;
}
function Le(e, t) {
	return e.find((e) => e.line <= t && t <= (e.endLine ?? e.line));
}
function Re({ mounted: e, onMount: t, contentElement: n, path: r, workDir: i, source: a, findings: o, line: c, column: u, onLineChange: d, getFindingActions: f, onChange: p, inlineFindings: m, sourceComments: h, className: g }) {
	let _ = ie(), { focusAnchor: v, focusedAnchor: y, commentMeta: b } = _, x = (0, W.useMemo)(() => {
		let e = R(o);
		return new Map(e.map((e, t) => [e.id, o[t]]));
	}, [o]);
	(0, W.useEffect)(() => {
		if (!e) return;
		let { editor: t, monaco: n } = e, r = t.getModel();
		if (!r) return;
		t.updateOptions({ glyphMargin: !0 }), n.editor.setModelMarkers(r, Oe, Fe(o, r, n));
		let i = t.createDecorationsCollection(o.map((e) => ({
			range: {
				startLineNumber: e.line,
				startColumn: 1,
				endLineNumber: e.endLine ?? e.line,
				endColumn: 1
			},
			options: {
				isWholeLine: !0,
				className: ke[e.severity],
				glyphMarginClassName: Ae[e.severity],
				glyphMarginHoverMessage: { value: e.message }
			}
		})));
		return () => {
			i.clear(), n.editor.setModelMarkers(r, Oe, []);
		};
	}, [e, o]);
	let C = Ie(e, o, m === !0), w = (0, W.useCallback)((e) => {
		v(B(e.line)), d?.(e.line);
	}, [v, d]), T = (0, W.useRef)(h);
	(0, W.useEffect)(() => {
		T.current = h;
	});
	let E = h !== void 0, D = h?.onCreate !== void 0;
	(0, W.useEffect)(() => {
		if (!e || !E) return;
		let t = Ce(e.editor, () => {
			let e = T.current;
			return e && {
				...e,
				canCreateOnLine: (t) => !Le(o, t) && (e.canCreateOnLine?.(t) ?? !0)
			};
		});
		return () => t.dispose();
	}, [
		e,
		E,
		D,
		o
	]), (0, W.useEffect)(() => {
		if (!e || !h) return;
		let t = e.editor.createDecorationsCollection(h.ranges.map((e) => ({
			range: {
				startLineNumber: e.startLine,
				startColumn: 1,
				endLineNumber: e.endLine,
				endColumn: 1
			},
			options: {
				isWholeLine: !0,
				glyphMarginClassName: je,
				glyphMarginHoverMessage: { value: "Open comment" }
			}
		})));
		return () => t.clear();
	}, [e, h]), (0, W.useEffect)(() => {
		if (!e) return;
		let { editor: t } = e, n = t.onMouseDown((e) => {
			let t = e.target.position?.lineNumber, n = t === void 0 ? void 0 : Le(o, t);
			n && w(n);
		});
		return () => n.dispose();
	}, [
		e,
		o,
		w
	]), (0, W.useEffect)(() => {
		let t = n.current;
		if (!e || !t) return;
		let r = () => t.dispatchEvent(new Event("scroll")), i = e.editor.onDidScrollChange(r);
		return r(), () => i.dispose();
	}, [e, n]);
	let O = c === void 0 ? void 0 : B(c), k = O !== void 0 && !!b[O];
	return (0, W.useLayoutEffect)(() => {
		e && c !== void 0 && (e.editor.revealLineInCenter(c), u !== void 0 && (e.editor.setPosition({
			lineNumber: c,
			column: u
		}), e.editor.focus()));
	}, [
		e,
		c,
		u
	]), (0, W.useLayoutEffect)(() => {
		e && O !== void 0 && k && v(O);
	}, [
		e,
		O,
		k,
		v
	]), /* @__PURE__ */ (0, G.jsxs)("div", {
		className: l("flex h-full min-h-0", g),
		"data-annotated-code": "",
		children: [/* @__PURE__ */ (0, G.jsxs)("div", {
			ref: (e) => {
				_.contentRef.current = e, n.current = e;
			},
			className: "min-w-0 flex-1 [&_[data-slot=monaco-editor]]:h-full [&_[data-slot=monaco-editor]]:rounded-none [&_[data-slot=monaco-editor]]:border-0",
			children: [/* @__PURE__ */ (0, G.jsx)(S, {
				...p ? { onChange: p } : { readOnly: !0 },
				value: a,
				language: de(r),
				path: Pe(i, r),
				height: "100%",
				beforeMount: (e) => Ee(e.languages),
				onMount: (e, n) => t({
					editor: e,
					monaco: n
				})
			}), C.map((e) => (0, De.createPortal)(/* @__PURE__ */ (0, G.jsx)("div", {
				className: "leading-5",
				children: e.findings.map((e) => /* @__PURE__ */ (0, G.jsx)(z, {
					finding: e,
					selected: y === B(e.line),
					onSelect: w,
					getFindingActions: f,
					truncate: !0
				}, `${e.rule}:${e.message}`))
			}), e.node, e.line))]
		}), o.length > 0 && /* @__PURE__ */ (0, G.jsx)("div", {
			className: "shrink-0 overflow-y-auto border-l border-border px-density-3",
			children: /* @__PURE__ */ (0, G.jsx)(Se, {
				focusedAlignment: "anchor",
				formatAnchorLabel: (e) => `line ${N(e)}`,
				renderRootDetails: (e) => {
					let t = x.get(e.id);
					return t && f ? /* @__PURE__ */ (0, G.jsx)(s, { items: f(t) }) : null;
				}
			})
		})]
	});
}
function ze({ findings: e, ...t }) {
	let [n, r] = (0, W.useState)(null), i = (0, W.useRef)(null), a = (0, W.useMemo)(() => R(e), [e]), o = (0, W.useCallback)((e) => {
		let t = i.current, r = n?.editor.getModel(), a = n?.editor.getDomNode();
		if (!n || !t || !r || !a) return null;
		let o = N(e);
		return o > r.getLineCount() ? null : a.getBoundingClientRect().top - t.getBoundingClientRect().top + n.editor.getTopForLineNumber(o) - n.editor.getScrollTop();
	}, [n]), s = (0, W.useCallback)((e, t) => {
		if (!n) return !1;
		let { editor: r, monaco: i } = n, a = N(e);
		return a > (r.getModel()?.getLineCount() ?? 0) ? !1 : (r.revealLineInCenter(a, t.behavior === "smooth" ? i.editor.ScrollType.Smooth : i.editor.ScrollType.Immediate), !0);
	}, [n]);
	return /* @__PURE__ */ (0, G.jsx)(pe, {
		comments: a,
		config: M,
		resolveAnchor: I,
		getAnchorTop: o,
		onScrollToAnchor: s,
		initialRailMode: "all",
		children: /* @__PURE__ */ (0, G.jsx)(Re, {
			mounted: n,
			onMount: r,
			contentElement: i,
			findings: e,
			...t
		})
	});
}
export { ze as AnnotatedCode };
