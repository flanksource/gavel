import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { t as n } from "./jsx-runtime-C0KsAkZQ.js";
import { o as r, t as i } from "./button-n0Hr0htD.js";
import { c as a, n as o, o as s, r as c, t as l, y as u } from "./Callout-CL0N7qa0.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/mdx-editor-jsx-attributes.js
function d(e, t) {
	let n = {};
	for (let r of e ?? []) {
		if (r.type !== "mdxJsxAttribute") continue;
		let e = r.name;
		e && t.includes(e) && (typeof r.value == "string" ? n[e] = r.value : (r.value === null || r.value === void 0) && (n[e] = "true"));
	}
	return n;
}
function f(e, t, n) {
	let r = (e ?? []).filter((e) => e.type !== "mdxJsxAttribute" || e.name !== t);
	return n === "" ? r : [...r, {
		type: "mdxJsxAttribute",
		name: t,
		value: n
	}];
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/mdx-editor-callout-model.js
var p = [
	"variant",
	"icon",
	"title",
	"label",
	"badge",
	"source",
	"emphasis"
], m = p.map((e) => ({
	name: e,
	type: "string"
})), h = {
	variant: c,
	icon: o
};
function g(e) {
	return d(e, p);
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/MdxEditorCallout.js
var _ = /* @__PURE__ */ e(n(), 1), v = "h-6 rounded border border-border bg-background px-1 text-xs text-foreground focus:outline-none focus:ring-1 focus:ring-ring", y = r(v, "w-24 placeholder:text-placeholder"), b = r(v, "w-56 placeholder:text-placeholder");
function x({ attribute: e, value: t, onChange: n }) {
	if (e === "emphasis") return /* @__PURE__ */ (0, _.jsxs)("label", {
		className: "flex items-center gap-1 text-xs text-muted-foreground",
		children: [/* @__PURE__ */ (0, _.jsx)("input", {
			type: "checkbox",
			checked: t !== "" && t !== "false",
			onChange: (e) => n(e.target.checked ? "true" : "")
		}), "emphasis"]
	});
	let r = h[e];
	return /* @__PURE__ */ (0, _.jsxs)("label", {
		className: "flex items-center gap-1 text-xs text-muted-foreground",
		children: [e, r ? /* @__PURE__ */ (0, _.jsxs)("select", {
			className: v,
			value: t,
			onChange: (e) => n(e.target.value),
			children: [/* @__PURE__ */ (0, _.jsx)("option", {
				value: "",
				children: "—"
			}), r.map((e) => /* @__PURE__ */ (0, _.jsx)("option", {
				value: e,
				children: e
			}, e))]
		}) : /* @__PURE__ */ (0, _.jsx)("input", {
			className: e === "title" ? b : y,
			value: t,
			placeholder: "—",
			onChange: (e) => n(e.target.value)
		})]
	});
}
function S({ mdx: e, mdastNode: t }) {
	let n = e.NestedLexicalEditor, r = e.useMdastNodeUpdater(), i = g(t.attributes), a = (e) => (n) => {
		r({ attributes: f(t.attributes, e, n) });
	};
	return /* @__PURE__ */ (0, _.jsxs)("div", {
		className: "my-2",
		"data-callout-editor": i.variant ?? "default",
		children: [/* @__PURE__ */ (0, _.jsx)("div", {
			className: "mb-1 flex flex-wrap items-center gap-3 rounded-t border border-border bg-muted/40 px-2 py-1",
			children: p.map((e) => /* @__PURE__ */ (0, _.jsx)(x, {
				attribute: e,
				value: i[e] ?? "",
				onChange: a(e)
			}, e))
		}), /* @__PURE__ */ (0, _.jsx)(l, {
			badge: i.badge,
			emphasis: i.emphasis,
			icon: i.icon,
			label: i.label,
			source: i.source,
			title: i.title,
			variant: i.variant ?? "default",
			children: /* @__PURE__ */ (0, _.jsx)(n, {
				block: !0,
				getContent: (e) => e.children ?? [],
				getUpdatedMdastNode: (e, t) => ({
					...e,
					children: t
				})
			})
		})]
	});
}
function C({ mdx: e, name: t }) {
	let n = e.ButtonWithTooltip, r = e.usePublisher(e.insertJsx$);
	return /* @__PURE__ */ (0, _.jsx)(n, {
		title: "Insert callout",
		onClick: () => r({
			name: t,
			kind: "flow",
			props: { variant: "note" },
			children: [{
				type: "paragraph",
				children: []
			}]
		}),
		children: /* @__PURE__ */ (0, _.jsx)(s, { size: "1em" })
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/mdx-editor-callout.js
var w = /* @__PURE__ */ e(t(), 1), T = /* @__PURE__ */ new WeakMap(), E = /* @__PURE__ */ new WeakMap();
function D(e) {
	let t = T.get(e);
	if (t) return t;
	let n = ({ mdastNode: t }) => (0, w.createElement)(S, {
		mdastNode: t,
		mdx: e
	});
	return T.set(e, n), n;
}
function O(e, t = {}) {
	let n = t.name ?? "CalloutBox", r = E.get(e) ?? /* @__PURE__ */ new Map();
	E.set(e, r);
	let i = r.get(n);
	if (i) return i;
	let a = () => (0, w.createElement)(C, {
		mdx: e,
		name: n
	});
	return r.set(n, a), a;
}
function k(e, t = {}) {
	return {
		name: t.name ?? "CalloutBox",
		kind: "flow",
		...t.source ? { source: t.source } : {},
		props: m,
		hasChildren: !0,
		Editor: D(e)
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/MdxEditorToolbar.js
function A(e, t = !0) {
	return e === void 0 ? t : e !== !1;
}
function j(e) {
	return typeof e == "object" && e ? e : void 0;
}
function M(e) {
	if (e) return typeof e == "object" && e.viewModes?.length ? [...e.viewModes] : [
		"rich-text",
		"source",
		"diff"
	];
}
function N({ mdx: e, options: t }) {
	let { ConditionalContents: n, ChangeCodeMirrorLanguage: r } = e, i = [...A(t.codeBlocks) && A(t.codeMirror) ? [{
		when: (e) => e?.editorType === "codeblock",
		contents: () => /* @__PURE__ */ (0, _.jsx)(r, {})
	}] : [], { fallback: () => /* @__PURE__ */ (0, _.jsx)(P, {
		mdx: e,
		options: t
	}) }];
	return /* @__PURE__ */ (0, _.jsx)(n, { options: i });
}
function P({ mdx: e, options: t }) {
	let { BlockTypeSelect: n, BoldItalicUnderlineToggles: r, CodeToggle: i, CreateLink: a, DiffSourceToggleWrapper: o, InsertAdmonition: s, InsertCodeBlock: c, InsertFrontmatter: l, InsertImage: u, InsertTable: d, InsertThematicBreak: f, ListsToggle: p, Separator: m, UndoRedo: h } = e, g = O(e, j(t.callouts) ?? {}), v = typeof t.toolbar == "object" ? t.toolbar.extra : void 0, y = /* @__PURE__ */ (0, _.jsxs)(_.Fragment, { children: [
		/* @__PURE__ */ (0, _.jsx)(h, {}),
		/* @__PURE__ */ (0, _.jsx)(m, {}),
		/* @__PURE__ */ (0, _.jsx)(r, {}),
		/* @__PURE__ */ (0, _.jsx)(i, {}),
		A(t.headings) && /* @__PURE__ */ (0, _.jsxs)(_.Fragment, { children: [/* @__PURE__ */ (0, _.jsx)(m, {}), /* @__PURE__ */ (0, _.jsx)(n, {})] }),
		A(t.lists) && /* @__PURE__ */ (0, _.jsx)(p, {}),
		A(t.links) && /* @__PURE__ */ (0, _.jsxs)(_.Fragment, { children: [/* @__PURE__ */ (0, _.jsx)(m, {}), /* @__PURE__ */ (0, _.jsx)(a, {})] }),
		A(t.images) && /* @__PURE__ */ (0, _.jsx)(u, {}),
		(A(t.tables) || A(t.thematicBreak) || A(t.codeBlocks)) && /* @__PURE__ */ (0, _.jsx)(m, {}),
		A(t.tables) && /* @__PURE__ */ (0, _.jsx)(d, {}),
		A(t.thematicBreak) && /* @__PURE__ */ (0, _.jsx)(f, {}),
		A(t.codeBlocks) && /* @__PURE__ */ (0, _.jsx)(c, {}),
		(A(t.frontmatter) || A(t.admonitions) || A(t.callouts, !1)) && /* @__PURE__ */ (0, _.jsx)(m, {}),
		A(t.frontmatter) && /* @__PURE__ */ (0, _.jsx)(l, {}),
		A(t.admonitions) && /* @__PURE__ */ (0, _.jsx)(s, {}),
		A(t.callouts, !1) && /* @__PURE__ */ (0, _.jsx)(g, {}),
		v
	] }), b = M(t.diffMode);
	return b ? /* @__PURE__ */ (0, _.jsx)(o, {
		options: b,
		children: y
	}) : y;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/mdx-editor-field-plugins.js
var F = {
	bash: "Bash",
	css: "CSS",
	go: "Go",
	html: "HTML",
	javascript: "JavaScript",
	js: "JavaScript",
	json: "JSON",
	jsx: "JSX",
	markdown: "Markdown",
	python: "Python",
	shell: "Shell",
	sql: "SQL",
	ts: "TypeScript",
	tsx: "TSX",
	typescript: "TypeScript",
	yaml: "YAML"
};
function I(e, t = !0) {
	return e === void 0 ? t : e !== !1;
}
function L(e) {
	return typeof e == "object" && e ? e : void 0;
}
function R(e) {
	if (e) return e === !0 ? {} : typeof e == "string" ? { viewMode: e } : e;
}
function z(e, t) {
	return () => (0, w.createElement)(N, {
		mdx: e,
		options: t
	});
}
function B(e, t) {
	if (t?.length) return t.map((t) => ({
		priority: t.priority,
		match: t.match,
		Editor: (n) => {
			let r = e.useCodeBlockEditorContext();
			return (0, w.createElement)(t.Editor, {
				...n,
				context: {
					setCode: r.setCode,
					setLanguage: r.setLanguage,
					setMeta: r.setMeta
				}
			});
		}
	}));
}
function V(e, t) {
	let n = [];
	return I(t.callouts, !1) && n.push(k(e, L(t.callouts) ?? {})), t.jsxComponents?.length && n.push(...t.jsxComponents), t.mdxSyntax && n.push({
		name: "*",
		kind: "flow",
		props: [],
		hasChildren: !0,
		Editor: e.GenericJsxEditor
	}), n;
}
function H(e, t = {}) {
	let n = [];
	if (I(t.toolbar)) {
		let r = L(t.toolbar);
		n.push(e.toolbarPlugin({
			toolbarContents: z(e, t),
			...r?.className ? { toolbarClassName: r.className } : {},
			...r?.position ? { toolbarPosition: r.position } : {}
		}));
	}
	if (I(t.headings)) {
		let r = L(t.headings);
		n.push(e.headingsPlugin(r));
	}
	if (I(t.lists) && n.push(e.listsPlugin()), I(t.quote) && n.push(e.quotePlugin()), I(t.links)) {
		let r = L(t.links);
		n.push(e.linkPlugin(r?.disableAutoLink === void 0 ? void 0 : { disableAutoLink: r.disableAutoLink }), e.linkDialogPlugin({
			...r?.linkAutocompleteSuggestions ? { linkAutocompleteSuggestions: r.linkAutocompleteSuggestions } : {},
			...r?.showLinkTitleField === void 0 ? {} : { showLinkTitleField: r.showLinkTitleField }
		}));
	}
	if (I(t.tables) && n.push(e.tablePlugin()), I(t.thematicBreak) && n.push(e.thematicBreakPlugin()), I(t.codeBlocks)) {
		let r = L(t.codeBlocks), i = { defaultCodeBlockLanguage: r?.defaultLanguage ?? "txt" }, a = B(e, r?.editorDescriptors);
		if (a && (i.codeBlockEditorDescriptors = a), n.push(e.codeBlockPlugin(i)), I(t.codeMirror)) {
			let r = L(t.codeMirror);
			n.push(e.codeMirrorPlugin({
				codeBlockLanguages: r?.languages ?? F,
				...r?.autoLoadLanguageSupport === void 0 ? {} : { autoLoadLanguageSupport: r.autoLoadLanguageSupport }
			}));
		}
	}
	let r = V(e, t);
	if (r.length && n.push(e.jsxPlugin({ jsxComponentDescriptors: r })), I(t.frontmatter) && n.push(e.frontmatterPlugin()), I(t.admonitions)) {
		let r = L(t.admonitions);
		n.push(e.directivesPlugin({
			directiveDescriptors: [e.AdmonitionDirectiveDescriptor],
			escapeUnknownTextDirectives: r?.escapeUnknownTextDirectives ?? !0
		}));
	}
	if (I(t.images)) {
		let r = L(t.images);
		n.push(e.imagePlugin({
			...r?.imageUploadHandler ? { imageUploadHandler: r.imageUploadHandler } : {},
			...r?.imageAutocompleteSuggestions ? { imageAutocompleteSuggestions: r.imageAutocompleteSuggestions } : {},
			...r?.imagePreviewHandler ? { imagePreviewHandler: r.imagePreviewHandler } : {},
			...r?.disableImageResize === void 0 ? {} : { disableImageResize: r.disableImageResize },
			...r?.disableImageSettingsButton === void 0 ? {} : { disableImageSettingsButton: r.disableImageSettingsButton },
			...r?.allowSetImageDimensions === void 0 ? {} : { allowSetImageDimensions: r.allowSetImageDimensions }
		}));
	}
	if (t.diffMode) {
		let r = R(t.diffMode);
		n.push(e.diffSourcePlugin({
			...r?.viewMode ? { viewMode: r.viewMode } : {},
			...r?.diffMarkdown === void 0 ? {} : { diffMarkdown: r.diffMarkdown },
			...r?.readOnlyDiff === void 0 ? {} : { readOnlyDiff: r.readOnlyDiff }
		}));
	}
	return I(t.markdownShortcuts) && n.push(e.markdownShortcutPlugin()), t.plugins?.length && n.push(...t.plugins), n;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/components/MdxEditorField.js
var U = {
	xs: "min-h-32",
	sm: "min-h-36",
	md: "min-h-40",
	lg: "min-h-48",
	xl: "min-h-56"
}, W = null;
function G() {
	return W ??= import("./dist-CL2-CBqs.js"), W;
}
function K({ id: e, value: t = "", onChange: n, readOnly: o = !1, disabled: s = !1, size: c = "md", placeholder: l, className: d, contentClassName: f, textareaClassName: p, "aria-label": m, commitInitialMarkdownNormalize: h = !1, clearable: g, onClear: v, clearLabel: y, ...b }) {
	let [x, S] = (0, w.useState)(null), [C, T] = (0, w.useState)(null), E = (0, w.useRef)(null), D = (0, w.useRef)(t), O = o || s;
	(0, w.useEffect)(() => {
		let e = !1;
		return G().then((t) => {
			e || S(t);
		}).catch(() => {
			e || S(null);
		}), () => {
			e = !0;
		};
	}, []), (0, w.useEffect)(() => {
		x && t !== D.current && (D.current = t, T(null), E.current?.setMarkdown(t));
	}, [x, t]);
	let k = (0, w.useCallback)((e, t = !1) => {
		(!t || h) && (D.current = e, n?.(e));
	}, [h, n]), A = (0, w.useMemo)(() => x ? H(x, b) : [], [x, b]), j = (0, w.useCallback)((e) => {
		queueMicrotask(() => T(e));
	}, []), M = C;
	if (!x || M) {
		let n = m ?? (M ? "Markdown source" : e ? void 0 : "Markdown");
		return /* @__PURE__ */ (0, _.jsxs)(a, {
			clearable: g === !0 && !O && t !== "",
			...v ? { onClear: v } : {},
			...y ? { clearLabel: y } : {},
			children: [
				M && /* @__PURE__ */ (0, _.jsxs)("div", {
					role: "alert",
					className: "mb-2 text-sm text-destructive",
					children: ["Markdown could not be loaded: ", M.error]
				}),
				/* @__PURE__ */ (0, _.jsx)("textarea", {
					id: e,
					"data-jsf-input": !0,
					rows: 6,
					"aria-label": n,
					className: r(u(c), "h-auto resize-y font-mono", U[c], p),
					value: t,
					disabled: O,
					placeholder: typeof l == "string" ? l : void 0,
					onChange: (e) => k(e.target.value)
				}),
				M && !O && /* @__PURE__ */ (0, _.jsx)(i, {
					type: "button",
					variant: "outline",
					size: "sm",
					onClick: () => T(null),
					children: "Retry rich text"
				})
			]
		});
	}
	let { MDXEditor: N } = x;
	return /* @__PURE__ */ (0, _.jsx)(a, {
		clearable: g === !0 && !O && t !== "",
		...v ? { onClear: v } : {},
		...y ? { clearLabel: y } : {},
		children: /* @__PURE__ */ (0, _.jsx)("div", {
			id: e,
			"data-jsf-input": !0,
			className: "min-w-0",
			children: /* @__PURE__ */ (0, _.jsx)(N, {
				ref: E,
				markdown: t,
				readOnly: O,
				placeholder: l,
				plugins: A,
				className: r("clicky-mdx-editor-field", O && "clicky-mdx-editor-field-readonly", d),
				contentEditableClassName: r("clicky-mdx-editor-content", U[c], f),
				onChange: k,
				onError: j
			})
		})
	});
}
export { K as MdxEditorField, m as a, f as c, h as i, O as n, g as o, p as r, d as s, k as t };
