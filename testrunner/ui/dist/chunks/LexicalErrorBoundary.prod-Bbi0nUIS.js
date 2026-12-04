import { a as e, r as t } from "./rolldown-runtime-DUcC5eAW.js";
import { n, t as r } from "./jsx-runtime-x7lXiKn0.js";
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/react/0.35.0/d1f3909afeeb0e6f4e6b64f79ec8f16a14101737907db044f1316be2259638d7/node_modules/@lexical/react/LexicalComposerContext.prod.mjs
var i = /* @__PURE__ */ e(n(), 1), a = (0, i.createContext)(null);
function o(e, t) {
	let n = null;
	return e != null && (n = e[1]), { getTheme: function() {
		return t ?? (n == null ? null : n.getTheme());
	} };
}
function s() {
	let e = (0, i.useContext)(a);
	return e ?? function(e, ...t) {
		let n = new URL("https://lexical.dev/docs/error"), r = new URLSearchParams();
		r.append("code", e);
		for (let e of t) r.append("v", e);
		throw n.search = r.toString(), Error(`Minified Lexical error #${e}; visit ${n.toString()} for the full message or use the non-minified dev environment for full errors and additional helpful warnings.`);
	}(8), e;
}
// ../../../../../.local/share/pnpm/store/v11/links/@/lexical/0.35.0/9adf9f5aeee923fa8ecaeca56d2a445da8f6a34df8a28444e6f89770e3615572/node_modules/lexical/Lexical.prod.mjs
var c = /* @__PURE__ */ t({
	$addUpdateTag: () => eo,
	$applyNodeReplacement: () => so,
	$caretFromPoint: () => us,
	$caretRangeFromSelection: () => ms,
	$cloneWithProperties: () => To,
	$comparePointCaretNext: () => as,
	$copyNode: () => oo,
	$create: () => jo,
	$createLineBreakNode: () => sr,
	$createNodeSelection: () => Jr,
	$createParagraphNode: () => z,
	$createPoint: () => Ar,
	$createRangeSelection: () => qr,
	$createRangeSelectionFromDom: () => Yr,
	$createTabNode: () => Dr,
	$createTextNode: () => E,
	$extendCaretToRange: () => ts,
	$getAdjacentChildCaret: () => Zo,
	$getAdjacentNode: () => qa,
	$getAdjacentSiblingOrParentSiblingCaret: () => Cs,
	$getCaretInDirection: () => bs,
	$getCaretRange: () => rs,
	$getCaretRangeInDirection: () => xs,
	$getCharacterOffsets: () => Lr,
	$getChildCaret: () => Yo,
	$getChildCaretAtIndex: () => Ss,
	$getChildCaretOrSelf: () => Xo,
	$getCollapsedCaretRange: () => ns,
	$getCommonAncestor: () => ls,
	$getCommonAncestorResultBranchOrder: () => os,
	$getEditor: () => xo,
	$getNearestNodeFromDOMNode: () => wa,
	$getNearestRootOrShadowRoot: () => ao,
	$getNodeByKey: () => V,
	$getNodeByKeyOrThrow: () => lo,
	$getPreviousSelection: () => Zr,
	$getRoot: () => H,
	$getSelection: () => k,
	$getSiblingCaret: () => Q,
	$getState: () => Be,
	$getStateChange: () => Ve,
	$getTextContent: () => ai,
	$getTextNodeOffset: () => qo,
	$getTextPointCaret: () => Ko,
	$getTextPointCaretSlice: () => Jo,
	$getWritableNodeState: () => Ge,
	$hasAncestor: () => no,
	$hasUpdateTag: () => $a,
	$insertNodes: () => ii,
	$isBlockElementNode: () => Gr,
	$isChildCaret: () => Z,
	$isDecoratorNode: () => L,
	$isElementNode: () => I,
	$isExtendableTextPointCaret: () => ys,
	$isInlineElementOrDecoratorNode: () => io,
	$isLeafNode: () => _a,
	$isLineBreakNode: () => cr,
	$isNodeCaret: () => Vo,
	$isNodeSelection: () => Fr,
	$isParagraphNode: () => Ji,
	$isRangeSelection: () => O,
	$isRootNode: () => R,
	$isRootOrShadowRoot: () => q,
	$isSiblingCaret: () => Ho,
	$isTabNode: () => Or,
	$isTextNode: () => D,
	$isTextPointCaret: () => Bo,
	$isTextPointCaretSlice: () => es,
	$isTokenOrSegmented: () => fa,
	$isTokenOrTab: () => da,
	$nodesOfType: () => Ga,
	$normalizeCaret: () => $,
	$normalizeSelection__EXPERIMENTAL: () => tt,
	$onUpdate: () => to,
	$parseSerializedNode: () => bi,
	$removeTextFromCaretRange: () => vs,
	$rewindSiblingCaret: () => hs,
	$selectAll: () => Ha,
	$setCompositionKey: () => B,
	$setPointFromCaret: () => ds,
	$setSelection: () => U,
	$setSelectionFromCaretRange: () => fs,
	$setState: () => He,
	$splitAtPointCaretNext: () => Es,
	$splitNode: () => mo,
	$updateRangeSelectionFromCaretRange: () => ps,
	ArtificialNode__DO_NOT_USE: () => Gi,
	BLUR_COMMAND: () => Tn,
	CAN_REDO_COMMAND: () => Sn,
	CAN_UNDO_COMMAND: () => Cn,
	CLEAR_EDITOR_COMMAND: () => bn,
	CLEAR_HISTORY_COMMAND: () => xn,
	CLICK_COMMAND: () => Lt,
	COLLABORATION_TAG: () => Vi,
	COMMAND_PRIORITY_CRITICAL: () => 4,
	COMMAND_PRIORITY_EDITOR: () => 0,
	COMMAND_PRIORITY_HIGH: () => 3,
	COMMAND_PRIORITY_LOW: () => 1,
	COMMAND_PRIORITY_NORMAL: () => 2,
	CONTROLLED_TEXT_INSERTION_COMMAND: () => Vt,
	COPY_COMMAND: () => _n,
	CUT_COMMAND: () => vn,
	DELETE_CHARACTER_COMMAND: () => Rt,
	DELETE_LINE_COMMAND: () => Gt,
	DELETE_WORD_COMMAND: () => Wt,
	DRAGEND_COMMAND: () => gn,
	DRAGOVER_COMMAND: () => hn,
	DRAGSTART_COMMAND: () => mn,
	DROP_COMMAND: () => fn,
	DecoratorNode: () => ji,
	ElementNode: () => ki,
	FOCUS_COMMAND: () => wn,
	FORMAT_ELEMENT_COMMAND: () => pn,
	FORMAT_TEXT_COMMAND: () => Kt,
	HISTORIC_TAG: () => Li,
	HISTORY_MERGE_TAG: () => zi,
	HISTORY_PUSH_TAG: () => Ri,
	INDENT_CONTENT_COMMAND: () => un,
	INSERT_LINE_BREAK_COMMAND: () => zt,
	INSERT_PARAGRAPH_COMMAND: () => Bt,
	INSERT_TAB_COMMAND: () => ln,
	INTERNAL_$isBlock: () => X,
	IS_ALL_FORMATTING: () => ue,
	IS_BOLD: () => 1,
	IS_CODE: () => 16,
	IS_HIGHLIGHT: () => 128,
	IS_ITALIC: () => 2,
	IS_STRIKETHROUGH: () => 4,
	IS_SUBSCRIPT: () => 32,
	IS_SUPERSCRIPT: () => 64,
	IS_UNDERLINE: () => 8,
	KEY_ARROW_DOWN_COMMAND: () => tn,
	KEY_ARROW_LEFT_COMMAND: () => Qt,
	KEY_ARROW_RIGHT_COMMAND: () => Xt,
	KEY_ARROW_UP_COMMAND: () => en,
	KEY_BACKSPACE_COMMAND: () => an,
	KEY_DELETE_COMMAND: () => sn,
	KEY_DOWN_COMMAND: () => Yt,
	KEY_ENTER_COMMAND: () => nn,
	KEY_ESCAPE_COMMAND: () => on,
	KEY_MODIFIER_COMMAND: () => En,
	KEY_SPACE_COMMAND: () => rn,
	KEY_TAB_COMMAND: () => cn,
	LineBreakNode: () => ar,
	MOVE_TO_END: () => Zt,
	MOVE_TO_START: () => $t,
	NODE_STATE_KEY: () => "$",
	OUTDENT_CONTENT_COMMAND: () => dn,
	PASTE_COMMAND: () => Ht,
	PASTE_TAG: () => Bi,
	ParagraphNode: () => Ki,
	REDO_COMMAND: () => Jt,
	REMOVE_TEXT_COMMAND: () => Ut,
	RootNode: () => Mi,
	SELECTION_CHANGE_COMMAND: () => Ft,
	SELECTION_INSERT_CLIPBOARD_NODES_COMMAND: () => It,
	SELECT_ALL_COMMAND: () => yn,
	SKIP_COLLAB_TAG: () => Hi,
	SKIP_DOM_SELECTION_TAG: () => Wi,
	SKIP_SCROLL_INTO_VIEW_TAG: () => Ui,
	TEXT_TYPE_TO_FORMAT: () => S,
	TabNode: () => Er,
	TextNode: () => gr,
	UNDO_COMMAND: () => qt,
	buildImportMap: () => rr,
	createCommand: () => T,
	createEditor: () => Xi,
	createSharedNodeState: () => Ue,
	createState: () => ze,
	flipDirection: () => Io,
	getDOMOwnerDocument: () => Qa,
	getDOMSelection: () => J,
	getDOMSelectionFromTarget: () => po,
	getDOMTextNode: () => ha,
	getEditorPropertyFromDOMNode: () => ua,
	getNearestEditorFromDOMNode: () => la,
	getRegisteredNode: () => ra,
	getRegisteredNodeOrThrow: () => na,
	getStaticNodeConfig: () => Ao,
	isBlockDomNode: () => yo,
	isCurrentlyReadOnlyMode: () => fi,
	isDOMDocumentNode: () => ma,
	isDOMNode: () => go,
	isDOMTextNode: () => pa,
	isDOMUnmanaged: () => Oo,
	isDocumentFragment: () => _o,
	isExactShortcutMatch: () => W,
	isHTMLAnchorElement: () => ho,
	isHTMLElement: () => Y,
	isInlineDomNode: () => vo,
	isLexicalEditor: () => ca,
	isModifierMatch: () => La,
	isSelectionCapturedInDecoratorInput: () => oa,
	isSelectionWithinEditor: () => sa,
	makeStepwiseIterator: () => is,
	removeFromParent: () => ya,
	resetRandomKey: () => ta,
	setDOMUnmanaged: () => Do,
	setNodeIndentFromDOM: () => Eo
});
function l(e, ...t) {
	let n = new URL("https://lexical.dev/docs/error"), r = new URLSearchParams();
	r.append("code", e);
	for (let e of t) r.append("v", e);
	throw n.search = r.toString(), Error(`Minified Lexical error #${e}; visit ${n.toString()} for the full message or use the non-minified dev environment for full errors and additional helpful warnings.`);
}
var u = typeof window < "u" && window.document !== void 0 && window.document.createElement !== void 0, d = u && "documentMode" in document ? document.documentMode : null, f = u && /Mac|iPod|iPhone|iPad/.test(navigator.platform), p = u && /^(?!.*Seamonkey)(?=.*Firefox).*/i.test(navigator.userAgent), m = !(!u || !("InputEvent" in window) || d) && "getTargetRanges" in new window.InputEvent("input"), h = u && /Version\/[\d.]+.*Safari/.test(navigator.userAgent), g = u && /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream, _ = u && /Android/.test(navigator.userAgent), v = u && /^(?=.*Chrome).*/i.test(navigator.userAgent), ee = u && _ && v, y = u && /AppleWebKit\/[\d.]+/.test(navigator.userAgent) && !v;
function te(...e) {
	let t = [];
	for (let n of e) if (n && typeof n == "string") for (let [e] of n.matchAll(/\S+/g)) t.push(e);
	return t;
}
var b = 1, ne = 3, x = 9, re = 11, ie = 0, ae = 1, oe = 2, se = 0, ce = 1, le = 2, ue = 2047, de = 1, fe = 2, pe = 3, me = 4, he = 5, ge = 6, _e = h || g || y ? "\xA0" : "​", ve = "\n\n", ye = p ? "\xA0" : _e, S = {
	bold: 1,
	capitalize: 1024,
	code: 16,
	highlight: 128,
	italic: 2,
	lowercase: 256,
	strikethrough: 4,
	subscript: 32,
	superscript: 64,
	underline: 8,
	uppercase: 512
}, be = {
	directionless: 1,
	unmergeable: 2
}, xe = {
	center: fe,
	end: ge,
	justify: me,
	left: de,
	right: pe,
	start: he
}, Se = {
	[fe]: "center",
	[ge]: "end",
	[me]: "justify",
	[de]: "left",
	[pe]: "right",
	[he]: "start"
}, Ce = {
	normal: 0,
	segmented: 2,
	token: 1
}, we = {
	[se]: "normal",
	[le]: "segmented",
	[ce]: "token"
}, Te = "$config";
function Ee(e, t, n, r, i, a) {
	let o = e.getFirstChild();
	for (; o !== null;) {
		let e = o.__key;
		o.__parent === t && (I(o) && Ee(o, e, n, r, i, a), n.has(e) || a.delete(e), i.push(e)), o = o.getNextSibling();
	}
}
var De = 100, Oe = !1, ke = 0;
function Ae(e) {
	ke = e.timeStamp;
}
function je(e, t, n) {
	let r = e.nodeName === "BR", i = t.__lexicalLineBreak;
	return i && (e === i || r && e.previousSibling === i) || r && Ca(e, n) !== void 0;
}
function Me(e, t, n) {
	let r = J(K(n)), i = null, a = null;
	r !== null && r.anchorNode === e && (i = r.anchorOffset, a = r.focusOffset);
	let o = e.nodeValue;
	o !== null && Pa(t, o, i, a, !1);
}
function Ne(e, t, n) {
	if (O(e)) {
		let t = e.anchor.getNode();
		if (t.is(n) && e.format !== t.getFormat()) return !1;
	}
	return pa(t) && n.isAttached();
}
function Pe(e, t, n, r) {
	for (let i = e; i && !Oo(i); i = Za(i)) {
		let e = Ca(i, t);
		if (e !== void 0) {
			let t = V(e, n);
			if (t) return L(t) || !Y(i) ? void 0 : [i, t];
		} else if (i === r) return [r, Da(n)];
	}
}
function Fe(e, t, n) {
	Oe = !0;
	let r = performance.now() - ke > De;
	try {
		F(e, (() => {
			let i = k() || function(e) {
				return e.getEditorState().read((() => {
					let e = k();
					return e === null ? null : e.clone();
				}));
			}(e), a = /* @__PURE__ */ new Map(), o = e.getRootElement(), s = e._editorState, c = e._blockCursorElement, l = !1, u = "";
			for (let n = 0; n < t.length; n++) {
				let d = t[n], f = d.type, m = d.target, h = Pe(m, e, s, o);
				if (!h) continue;
				let [g, _] = h;
				if (f === "characterData") r && D(_) && pa(m) && Ne(i, m, _) && Me(m, _, e);
				else if (f === "childList") {
					l = !0;
					let t = d.addedNodes;
					for (let n = 0; n < t.length; n++) {
						let r = t[n], i = Sa(r), a = r.parentNode;
						if (a != null && r !== c && i === null && !je(r, a, e)) {
							if (p) {
								let e = (Y(r) ? r.innerText : null) || r.nodeValue;
								e && (u += e);
							}
							a.removeChild(r);
						}
					}
					let n = d.removedNodes, r = n.length;
					if (r > 0) {
						let t = 0;
						for (let i = 0; i < r; i++) {
							let r = n[i];
							(je(r, m, e) || c === r) && (m.appendChild(r), t++);
						}
						r !== t && a.set(g, _);
					}
				}
			}
			if (a.size > 0) for (let [t, n] of a) n.reconcileObservedMutation(t, e);
			let d = n.takeRecords();
			if (d.length > 0) {
				for (let t = 0; t < d.length; t++) {
					let n = d[t], r = n.addedNodes, i = n.target;
					for (let t = 0; t < r.length; t++) {
						let n = r[t], a = n.parentNode;
						a == null || n.nodeName !== "BR" || je(n, i, e) || a.removeChild(n);
					}
				}
				n.takeRecords();
			}
			i !== null && (l && U(i), p && Ja(e) && i.insertRawText(u));
		}));
	} finally {
		Oe = !1;
	}
}
function Ie(e) {
	let t = e._observer;
	t !== null && Fe(e, t.takeRecords(), t);
}
function Le(e) {
	(function(e) {
		ke === 0 && K(e).addEventListener("textInput", Ae, !0);
	})(e), e._observer = new MutationObserver(((t, n) => {
		Fe(e, t, n);
	}));
}
var Re = class {
	constructor(e, t) {
		this.key = e, this.parse = t.parse.bind(t), this.unparse = (t.unparse || Je).bind(t), this.isEqual = (t.isEqual || Object.is).bind(t), this.defaultValue = this.parse(void 0);
	}
};
function ze(e, t) {
	return new Re(e, t);
}
function Be(e, t, n = "latest") {
	let r = (n === "latest" ? e.getLatest() : e).__state;
	return r ? r.getValue(t) : t.defaultValue;
}
function Ve(e, t, n) {
	let r = Be(e, n, "direct"), i = Be(t, n, "direct");
	return n.isEqual(r, i) ? null : [r, i];
}
function He(e, t, n) {
	let r;
	if (N(), typeof n == "function") {
		let i = e.getLatest(), a = Be(i, t);
		if (r = n(a), t.isEqual(a, r)) return i;
	} else r = n;
	let i = e.getWritable();
	return Ge(i).updateFromKnown(t, r), i;
}
function Ue(e) {
	let t = /* @__PURE__ */ new Map(), n = /* @__PURE__ */ new Set();
	for (let r = typeof e == "function" ? e : e.replace; r.prototype && r.prototype.getType !== void 0; r = Object.getPrototypeOf(r)) {
		let { ownNodeConfig: e } = Ao(r);
		if (e && e.stateConfigs) for (let r of e.stateConfigs) {
			let e;
			"stateConfig" in r ? (e = r.stateConfig, r.flat && n.add(e.key)) : e = r, t.set(e.key, e);
		}
	}
	return {
		flatKeys: n,
		sharedConfigMap: t
	};
}
var We = class e {
	constructor(e, t, n = void 0, r = /* @__PURE__ */ new Map(), i = void 0) {
		this.node = e, this.sharedNodeState = t, this.unknownState = n, this.knownState = r;
		let { sharedConfigMap: a } = this.sharedNodeState, o = i === void 0 ? function(e, t, n) {
			let r = n.size;
			if (t) for (let i in t) {
				let t = e.get(i);
				t && n.has(t) || r++;
			}
			return r;
		}(a, n, r) : i;
		this.size = o;
	}
	getValue(e) {
		let t = this.knownState.get(e);
		if (t !== void 0) return t;
		this.sharedNodeState.sharedConfigMap.set(e.key, e);
		let n = e.defaultValue;
		if (this.unknownState && e.key in this.unknownState) {
			let t = this.unknownState[e.key];
			t !== void 0 && (n = e.parse(t)), this.updateFromKnown(e, n);
		}
		return n;
	}
	getInternalState() {
		return [this.unknownState, this.knownState];
	}
	toJSON() {
		let e = { ...this.unknownState }, t = {};
		for (let [t, n] of this.knownState) t.isEqual(n, t.defaultValue) ? delete e[t.key] : e[t.key] = t.unparse(n);
		for (let n of this.sharedNodeState.flatKeys) n in e && (t[n] = e[n], delete e[n]);
		return qe(e) && (t.$ = e), t;
	}
	getWritable(t) {
		if (this.node === t) return this;
		let { sharedNodeState: n, unknownState: r } = this, i = new Map(this.knownState);
		return new e(t, n, function(e, t, n) {
			let r;
			if (n) for (let [i, a] of Object.entries(n)) {
				let n = e.get(i);
				n ? t.has(n) || t.set(n, n.parse(a)) : (r ||= {}, r[i] = a);
			}
			return r;
		}(n.sharedConfigMap, i, r), i, this.size);
	}
	updateFromKnown(e, t) {
		let n = e.key;
		this.sharedNodeState.sharedConfigMap.set(n, e);
		let { knownState: r, unknownState: i } = this;
		r.has(e) || i && n in i || (i && (delete i[n], this.unknownState = qe(i)), this.size++), r.set(e, t);
	}
	updateFromUnknown(e, t) {
		let n = this.sharedNodeState.sharedConfigMap.get(e);
		n ? this.updateFromKnown(n, n.parse(t)) : (this.unknownState = this.unknownState || {}, e in this.unknownState || this.size++, this.unknownState[e] = t);
	}
	updateFromJSON(e) {
		let { knownState: t } = this;
		for (let e of t.keys()) t.set(e, e.defaultValue);
		if (this.size = t.size, this.unknownState = void 0, e) for (let [t, n] of Object.entries(e)) this.updateFromUnknown(t, n);
	}
};
function Ge(e) {
	let t = e.getWritable(), n = t.__state ? t.__state.getWritable(t) : new We(t, Ke(t));
	return t.__state = n, n;
}
function Ke(e) {
	return e.__state ? e.__state.sharedNodeState : na(xo(), e.getType()).sharedNodeState;
}
function qe(e) {
	if (e) for (let t in e) return e;
}
function Je(e) {
	return e;
}
function Ye(e, t, n) {
	for (let [r, i] of t.knownState) {
		if (e.has(r.key)) continue;
		e.add(r.key);
		let t = n ? n.getValue(r) : r.defaultValue;
		if (t !== i && !r.isEqual(t, i)) return !0;
	}
	return !1;
}
function Xe(e, t, n) {
	let { unknownState: r } = t, i = n ? n.unknownState : void 0;
	if (r) {
		for (let [t, n] of Object.entries(r)) if (!e.has(t) && (e.add(t), n !== (i ? i[t] : void 0))) return !0;
	}
	return !1;
}
function Ze(e, t) {
	let n = e.__state;
	return n && n.node === e ? n.getWritable(t) : n;
}
function Qe(e, t) {
	let n = e.__mode, r = e.__format, i = e.__style, a = t.__mode, o = t.__format, s = t.__style, c = e.__state, l = t.__state;
	return (n === null || n === a) && (r === null || r === o) && (i === null || i === s) && (e.__state === null || c === l || function(e, t) {
		if (e === t) return !0;
		if (e && t && e.size !== t.size) return !1;
		let n = /* @__PURE__ */ new Set();
		return !(e && Ye(n, e, t) || t && Ye(n, t, e) || e && Xe(n, e, t) || t && Xe(n, t, e));
	}(c, l));
}
function $e(e, t) {
	let n = e.mergeWithSibling(t), r = P()._normalizedNodes;
	return r.add(e.__key), r.add(t.__key), n;
}
function et(e) {
	let t, n, r = e;
	if (r.__text !== "" || !r.isSimpleText() || r.isUnmergeable()) {
		for (; (t = r.getPreviousSibling()) !== null && D(t) && t.isSimpleText() && !t.isUnmergeable();) {
			if (t.__text !== "") {
				if (Qe(t, r)) {
					r = $e(t, r);
					break;
				}
				break;
			}
			t.remove();
		}
		for (; (n = r.getNextSibling()) !== null && D(n) && n.isSimpleText() && !n.isUnmergeable();) {
			if (n.__text !== "") {
				if (Qe(r, n)) {
					r = $e(r, n);
					break;
				}
				break;
			}
			n.remove();
		}
	} else r.remove();
}
function tt(e) {
	return nt(e.anchor), nt(e.focus), e;
}
function nt(e) {
	for (; e.type === "element";) {
		let t = e.getNode(), n = e.offset, r, i;
		if (n === t.getChildrenSize() ? (r = t.getChildAtIndex(n - 1), i = !0) : (r = t.getChildAtIndex(n), i = !1), D(r)) {
			e.set(r.__key, i ? r.getTextContentSize() : 0, "text", !0);
			break;
		}
		if (!I(r)) break;
		e.set(r.__key, i ? r.getChildrenSize() : 0, "element", !0);
	}
}
var rt, C, it, at, ot, st, ct, lt, ut, dt, w = "", ft = null, pt = "", mt = "", ht = !1, gt = !1;
function _t(e, t) {
	let n = ct.get(e);
	if (t !== null) {
		let n = Pt(e);
		n.parentNode === t && t.removeChild(n);
	}
	if (lt.has(e) || C._keyToDOMMap.delete(e), I(n)) {
		let e = kt(n, ct);
		vt(e, 0, e.length - 1, null);
	}
	n !== void 0 && Wa(dt, it, at, n, "destroyed");
}
function vt(e, t, n, r) {
	let i = t;
	for (; i <= n; ++i) {
		let t = e[i];
		t !== void 0 && _t(t, r);
	}
}
function yt(e, t) {
	e.setProperty("text-align", t);
}
var bt = "40px";
function xt(e, t) {
	let n = rt.theme.indent;
	if (typeof n == "string") {
		let r = e.classList.contains(n);
		t > 0 && !r ? e.classList.add(n) : t < 1 && r && e.classList.remove(n);
	}
	let r = getComputedStyle(e).getPropertyValue("--lexical-indent-base-value") || bt;
	e.style.setProperty("padding-inline-start", t === 0 ? "" : `calc(${t} * ${r})`);
}
function St(e, t) {
	let n = e.style;
	t === 0 ? yt(n, "") : t === de ? yt(n, "left") : t === fe ? yt(n, "center") : t === pe ? yt(n, "right") : t === me ? yt(n, "justify") : t === he ? yt(n, "start") : t === ge && yt(n, "end");
}
function Ct(e, t) {
	let n = function(e) {
		let t = e.__dir;
		if (t !== null) return t;
		if (R(e)) return null;
		let n = e.getParentOrThrow();
		return R(n) && n.__dir === null ? "auto" : null;
	}(t);
	n === null ? e.removeAttribute("dir") : e.dir = n;
}
function wt(e, t) {
	let n = lt.get(e);
	n === void 0 && l(60);
	let r = n.createDOM(rt, C);
	if (function(e, t, n) {
		let r = n._keyToDOMMap;
		(function(e, t, n) {
			let r = `__lexicalKey_${t._key}`;
			e[r] = n;
		})(t, n, e), r.set(e, t);
	}(e, r, C), D(n) ? r.setAttribute("data-lexical-text", "true") : L(n) && r.setAttribute("data-lexical-decorator", "true"), I(n)) {
		let e = n.__indent, t = n.__size;
		if (Ct(r, n), e !== 0 && xt(r, e), t !== 0) {
			let e = t - 1;
			Tt(kt(n, lt), n, 0, e, n.getDOMSlot(r));
		}
		let i = n.__format;
		i !== 0 && St(r, i), n.isInline() || Dt(null, n, r), Ya(n) && (w += ve, mt += ve);
	} else {
		let t = n.getTextContent();
		if (L(n)) {
			let t = n.decorate(C, rt);
			t !== null && jt(e, t), r.contentEditable = "false";
		}
		w += t, mt += t;
	}
	return t !== null && t.insertChild(r), Wa(dt, it, at, n, "created"), r;
}
function Tt(e, t, n, r, i) {
	let a = w;
	w = "";
	let o = n;
	for (; o <= r; ++o) {
		wt(e[o], i);
		let t = lt.get(e[o]);
		t !== null && D(t) && (ft === null && (ft = t.getFormat()), pt === "" && (pt = t.getStyle()));
	}
	Ya(t) && (w += ve), i.element.__lexicalTextContent = w, w = a + w;
}
function Et(e, t) {
	if (e) {
		let n = e.__last;
		if (n) {
			let e = t.get(n);
			if (e) return cr(e) ? "line-break" : L(e) && e.isInline() ? "decorator" : null;
		}
		return "empty";
	}
	return null;
}
function Dt(e, t, n) {
	let r = Et(e, ct), i = Et(t, lt);
	r !== i && t.getDOMSlot(n).setManagedLineBreak(i);
}
function Ot(e, t, n) {
	var r;
	ft = null, pt = "", function(e, t, n) {
		let r = w, i = e.__size, a = t.__size;
		w = "";
		let o = n.element;
		if (i === 1 && a === 1) {
			let n = e.__first, r = t.__first;
			if (n === r) At(n, o);
			else {
				let e = Pt(n), t = wt(r, null);
				try {
					o.replaceChild(t, e);
				} catch (i) {
					if (typeof i == "object" && i) {
						let a = `${i.toString()} Parent: ${o.tagName}, new child: {tag: ${t.tagName} key: ${r}}, old child: {tag: ${e.tagName}, key: ${n}}.`;
						throw Error(a);
					}
					throw i;
				}
				_t(n, null);
			}
			let i = lt.get(r);
			D(i) && (ft === null && (ft = i.getFormat()), pt === "" && (pt = i.getStyle()));
		} else {
			let r = kt(e, ct), s = kt(t, lt);
			if (r.length !== i && l(227), s.length !== a && l(228), i === 0) a !== 0 && Tt(s, t, 0, a - 1, n);
			else if (a === 0) {
				if (i !== 0) {
					let e = n.after == null && n.before == null && n.element.__lexicalLineBreak == null;
					vt(r, 0, i - 1, e ? null : o), e && (o.textContent = "");
				}
			} else (function(e, t, n, r, i, a) {
				let o = r - 1, s = i - 1, c, l, u = a.getFirstChild(), d = 0, f = 0;
				for (; d <= o && f <= s;) {
					let e = t[d], r = n[f];
					if (e === r) u = Mt(At(r, a.element)), d++, f++;
					else {
						c === void 0 && (c = new Set(t)), l === void 0 && (l = new Set(n));
						let i = l.has(e), o = c.has(r);
						if (i) {
							if (o) {
								let e = Xa(C, r);
								e === u ? u = Mt(At(r, a.element)) : (a.withBefore(u).insertChild(e), At(r, a.element)), d++, f++;
							} else wt(r, a.withBefore(u)), f++;
						} else u = Mt(Pt(e)), _t(e, a.element), d++;
					}
					let i = lt.get(r);
					i !== null && D(i) && (ft === null && (ft = i.getFormat()), pt === "" && (pt = i.getStyle()));
				}
				let p = d > o, m = f > s;
				if (p && !m) {
					let t = n[s + 1], r = t === void 0 ? null : C.getElementByKey(t);
					Tt(n, e, f, s, a.withBefore(r));
				} else m && !p && vt(t, d, o, a.element);
			})(t, r, s, i, a, n);
		}
		Ya(t) && (w += ve), o.__lexicalTextContent = w, w = r + w;
	}(e, t, t.getDOMSlot(n)), r = t, ft == null || ft === r.__textFormat || gt || r.setTextFormat(ft), function(e) {
		pt === "" || pt === e.__textStyle || gt || e.setTextStyle(pt);
	}(t);
}
function kt(e, t) {
	let n = [], r = e.__first;
	for (; r !== null;) {
		let e = t.get(r);
		e === void 0 && l(101), n.push(r), r = e.__next;
	}
	return n;
}
function At(e, t) {
	let n = ct.get(e), r = lt.get(e);
	n !== void 0 && r !== void 0 || l(61);
	let i = ht || st.has(e) || ot.has(e), a = Xa(C, e);
	if (n === r && !i) {
		if (I(n)) {
			let e = a.__lexicalTextContent;
			e !== void 0 && (w += e, mt += e);
		} else {
			let e = n.getTextContent();
			mt += e, w += e;
		}
		return a;
	}
	if (n !== r && i && Wa(dt, it, at, r, "updated"), r.updateDOM(n, a, rt)) {
		let n = wt(e, null);
		return t === null && l(62), t.replaceChild(n, a), _t(e, null), n;
	}
	if (I(n) && I(r)) {
		let e = r.__indent;
		(ht || e !== n.__indent) && xt(a, e);
		let t = r.__format;
		if ((ht || t !== n.__format) && St(a, t), i && (Ot(n, r, a), R(r) || r.isInline() || Dt(n, r, a)), Ya(r) && (w += ve, mt += ve), (ht || r.__dir !== n.__dir) && (Ct(a, r), R(r) && !ht)) for (let e of r.getChildren()) I(e) && Ct(Xa(C, e.getKey()), e);
	} else {
		let t = r.getTextContent();
		if (L(r)) {
			let t = r.decorate(C, rt);
			t !== null && jt(e, t);
		}
		w += t, mt += t;
	}
	if (!gt && R(r) && r.__cachedText !== mt) {
		let e = r.getWritable();
		e.__cachedText = mt, r = e;
	}
	return a;
}
function jt(e, t) {
	let n = C._pendingDecorators, r = C._decorators;
	if (n === null) {
		if (r[e] === t) return;
		n = Ta(C);
	}
	n[e] = t;
}
function Mt(e) {
	let t = e.nextSibling;
	return t !== null && t === C._blockCursorElement && (t = t.nextSibling), t;
}
function Nt(e, t, n, r, i, a) {
	w = "", mt = "", ht = r === oe, C = n, rt = n._config, it = n._nodes, at = C._listeners.mutation, ot = i, st = a, ct = e._nodeMap, lt = t._nodeMap, gt = t._readOnly, ut = new Map(n._keyToDOMMap);
	let o = /* @__PURE__ */ new Map();
	return dt = o, At("root", null), C = void 0, it = void 0, ot = void 0, st = void 0, ct = void 0, lt = void 0, rt = void 0, ut = void 0, dt = void 0, o;
}
function Pt(e) {
	let t = ut.get(e);
	return t === void 0 && l(75, e), t;
}
function T(e) {
	return { type: e };
}
var Ft = T("SELECTION_CHANGE_COMMAND"), It = T("SELECTION_INSERT_CLIPBOARD_NODES_COMMAND"), Lt = T("CLICK_COMMAND"), Rt = T("DELETE_CHARACTER_COMMAND"), zt = T("INSERT_LINE_BREAK_COMMAND"), Bt = T("INSERT_PARAGRAPH_COMMAND"), Vt = T("CONTROLLED_TEXT_INSERTION_COMMAND"), Ht = T("PASTE_COMMAND"), Ut = T("REMOVE_TEXT_COMMAND"), Wt = T("DELETE_WORD_COMMAND"), Gt = T("DELETE_LINE_COMMAND"), Kt = T("FORMAT_TEXT_COMMAND"), qt = T("UNDO_COMMAND"), Jt = T("REDO_COMMAND"), Yt = T("KEYDOWN_COMMAND"), Xt = T("KEY_ARROW_RIGHT_COMMAND"), Zt = T("MOVE_TO_END"), Qt = T("KEY_ARROW_LEFT_COMMAND"), $t = T("MOVE_TO_START"), en = T("KEY_ARROW_UP_COMMAND"), tn = T("KEY_ARROW_DOWN_COMMAND"), nn = T("KEY_ENTER_COMMAND"), rn = T("KEY_SPACE_COMMAND"), an = T("KEY_BACKSPACE_COMMAND"), on = T("KEY_ESCAPE_COMMAND"), sn = T("KEY_DELETE_COMMAND"), cn = T("KEY_TAB_COMMAND"), ln = T("INSERT_TAB_COMMAND"), un = T("INDENT_CONTENT_COMMAND"), dn = T("OUTDENT_CONTENT_COMMAND"), fn = T("DROP_COMMAND"), pn = T("FORMAT_ELEMENT_COMMAND"), mn = T("DRAGSTART_COMMAND"), hn = T("DRAGOVER_COMMAND"), gn = T("DRAGEND_COMMAND"), _n = T("COPY_COMMAND"), vn = T("CUT_COMMAND"), yn = T("SELECT_ALL_COMMAND"), bn = T("CLEAR_EDITOR_COMMAND"), xn = T("CLEAR_HISTORY_COMMAND"), Sn = T("CAN_REDO_COMMAND"), Cn = T("CAN_UNDO_COMMAND"), wn = T("FOCUS_COMMAND"), Tn = T("BLUR_COMMAND"), En = T("KEY_MODIFIER_COMMAND"), Dn = Object.freeze({}), On = 30, kn = [
	["keydown", function(e, t) {
		if (An = e.timeStamp, jn = e.key, !t.isComposing() && !G(t, Yt, e) && e.key != null) {
			if (zn && Ba(e)) return F(t, (() => {
				Yn(t, Bn);
			})), zn = !1, void (Bn = "");
			if (function(e) {
				return W(e, "ArrowRight", { shiftKey: "any" });
			}(e)) G(t, Xt, e);
			else if (function(e) {
				return W(e, "ArrowRight", Ra);
			}(e)) G(t, Zt, e);
			else if (function(e) {
				return W(e, "ArrowLeft", { shiftKey: "any" });
			}(e)) G(t, Qt, e);
			else if (function(e) {
				return W(e, "ArrowLeft", Ra);
			}(e)) G(t, $t, e);
			else if (function(e) {
				return W(e, "ArrowUp", {
					altKey: "any",
					shiftKey: "any"
				});
			}(e)) G(t, en, e);
			else if (function(e) {
				return W(e, "ArrowDown", {
					altKey: "any",
					shiftKey: "any"
				});
			}(e)) G(t, tn, e);
			else if (function(e) {
				return W(e, "Enter", {
					altKey: "any",
					ctrlKey: "any",
					metaKey: "any",
					shiftKey: !0
				});
			}(e)) Ln = !0, G(t, nn, e);
			else if (function(e) {
				return e.key === " ";
			}(e)) G(t, rn, e);
			else if (function(e) {
				return f && W(e, "o", { ctrlKey: !0 });
			}(e)) e.preventDefault(), Ln = !0, G(t, zt, !0);
			else if (function(e) {
				return W(e, "Enter", {
					altKey: "any",
					ctrlKey: "any",
					metaKey: "any"
				});
			}(e)) Ln = !1, G(t, nn, e);
			else if (function(e) {
				return W(e, "Backspace", { shiftKey: "any" }) || f && W(e, "h", { ctrlKey: !0 });
			}(e)) Ba(e) ? G(t, an, e) : (e.preventDefault(), G(t, Rt, !0));
			else if (function(e) {
				return e.key === "Escape";
			}(e)) G(t, on, e);
			else if (function(e) {
				return W(e, "Delete", {}) || f && W(e, "d", { ctrlKey: !0 });
			}(e)) (function(e) {
				return e.key === "Delete";
			})(e) ? G(t, sn, e) : (e.preventDefault(), G(t, Rt, !1));
			else if (function(e) {
				return W(e, "Backspace", za);
			}(e)) e.preventDefault(), G(t, Wt, !0);
			else if (function(e) {
				return W(e, "Delete", za);
			}(e)) e.preventDefault(), G(t, Wt, !1);
			else if (function(e) {
				return f && W(e, "Backspace", { metaKey: !0 });
			}(e)) e.preventDefault(), G(t, Gt, !0);
			else if (function(e) {
				return f && (W(e, "Delete", { metaKey: !0 }) || W(e, "k", { ctrlKey: !0 }));
			}(e)) e.preventDefault(), G(t, Gt, !1);
			else if (function(e) {
				return W(e, "b", Ra);
			}(e)) e.preventDefault(), G(t, Kt, "bold");
			else if (function(e) {
				return W(e, "u", Ra);
			}(e)) e.preventDefault(), G(t, Kt, "underline");
			else if (function(e) {
				return W(e, "i", Ra);
			}(e)) e.preventDefault(), G(t, Kt, "italic");
			else if (function(e) {
				return W(e, "Tab", { shiftKey: "any" });
			}(e)) G(t, cn, e);
			else if (function(e) {
				return W(e, "z", Ra);
			}(e)) e.preventDefault(), G(t, qt, void 0);
			else if (function(e) {
				return f ? W(e, "z", {
					metaKey: !0,
					shiftKey: !0
				}) : W(e, "y", { ctrlKey: !0 }) || W(e, "z", {
					ctrlKey: !0,
					shiftKey: !0
				});
			}(e)) e.preventDefault(), G(t, Jt, void 0);
			else {
				let n = t._editorState._selection;
				n === null || O(n) ? Va(e) && (e.preventDefault(), G(t, yn, e)) : function(e) {
					return W(e, "c", Ra);
				}(e) ? (e.preventDefault(), G(t, _n, e)) : function(e) {
					return W(e, "x", Ra);
				}(e) ? (e.preventDefault(), G(t, vn, e)) : Va(e) && (e.preventDefault(), G(t, yn, e));
			}
			(function(e) {
				return e.ctrlKey || e.shiftKey || e.altKey || e.metaKey;
			})(e) && G(t, En, e);
		}
	}],
	["pointerdown", function(e, t) {
		let n = e.target, r = e.pointerType;
		go(n) && r !== "touch" && r !== "pen" && e.button === 0 && F(t, (() => {
			aa(n) || (In = !0);
		}));
	}],
	["compositionstart", function(e, t) {
		F(t, (() => {
			let n = k();
			if (O(n) && !t.isComposing()) {
				let r = n.anchor, i = n.anchor.getNode();
				B(r.key), (e.timeStamp < An + On || r.type === "element" || !n.isCollapsed() || i.getFormat() !== n.format || D(i) && i.getStyle() !== n.style) && G(t, Vt, ye);
			}
		}));
	}],
	["compositionend", function(e, t) {
		p ? Rn = !0 : g || !h && !y ? F(t, (() => {
			Yn(t, e.data);
		})) : (zn = !0, Bn = e.data);
	}],
	["input", function(e, t) {
		e.stopPropagation(), F(t, (() => {
			if (Y(e.target) && aa(e.target)) return;
			let n = k(), r = e.data, i = Jn(e);
			if (r != null && O(n) && Un(n, i, r, e.timeStamp, !1)) {
				Rn &&= (Yn(t, r), !1);
				let i = n.anchor.getNode(), a = J(K(t));
				if (a === null) return;
				let o = n.isBackward(), s = o ? n.anchor.offset : n.focus.offset, c = o ? n.focus.offset : n.anchor.offset;
				m && !n.isCollapsed() && D(i) && a.anchorNode !== null && i.getTextContent().slice(0, s) + r + i.getTextContent().slice(s + c) === Ma(a.anchorNode) || G(t, Vt, r);
				let l = r.length;
				p && l > 1 && e.inputType === "insertCompositionText" && !t.isComposing() && (n.anchor.offset -= l), h || g || y || !t.isComposing() || (An = 0, B(null));
			} else Na(!1, t, r === null ? void 0 : r), Rn &&= (Yn(t, r || void 0), !1);
			(function() {
				N(), Ie(P());
			})();
		}), { event: e }), Nn = null;
	}],
	["click", function(e, t) {
		F(t, (() => {
			let n = k(), r = J(K(t)), i = Zr();
			if (r) {
				if (O(n)) {
					let t = n.anchor, a = t.getNode();
					if (t.type === "element" && t.offset === 0 && n.isCollapsed() && !R(a) && H().getChildrenSize() === 1 && a.getTopLevelElementOrThrow().isEmpty() && i !== null && n.is(i)) r.removeAllRanges(), n.dirty = !0;
					else if (e.detail === 3 && !n.isCollapsed() && a !== n.focus.getNode()) {
						let e = function(e, t) {
							let n = e;
							for (; n !== H() && n != null;) {
								if (t(n)) return n;
								n = n.getParent();
							}
							return null;
						}(a, ((e) => I(e) && !e.isInline()));
						I(e) && e.select(0);
					}
				} else if (e.pointerType === "touch" || e.pointerType === "pen") {
					let n = r.anchorNode;
					(Y(n) || pa(n)) && U(Xr(i, r, t, e));
				}
			}
			G(t, Lt, e);
		}));
	}],
	["cut", Dn],
	["copy", Dn],
	["dragstart", Dn],
	["dragover", Dn],
	["dragend", Dn],
	["paste", Dn],
	["focus", Dn],
	["blur", Dn],
	["drop", Dn]
];
m && kn.push(["beforeinput", (e, t) => function(e, t) {
	let n = e.inputType, r = Jn(e);
	n === "deleteCompositionText" || p && Ja(t) || n !== "insertCompositionText" && F(t, (() => {
		let i = k();
		if (n === "deleteContentBackward") {
			if (i === null) {
				let e = Zr();
				if (!O(e)) return;
				U(e.clone());
			}
			if (O(i)) {
				let n = i.anchor.key === i.focus.key;
				if (a = e.timeStamp, jn === "MediaLast" && a < An + On && t.isComposing() && n) {
					if (B(null), An = 0, setTimeout((() => {
						F(t, (() => {
							B(null);
						}));
					}), On), O(i)) {
						let e = i.anchor.getNode();
						e.markDirty(), D(e) || l(142), qn(i, e);
					}
				} else {
					B(null), e.preventDefault();
					let r = i.anchor.getNode(), a = r.getTextContent(), o = r.canInsertTextAfter(), s = i.anchor.offset === 0 && i.focus.offset === a.length, c = ee && n && !s && o;
					if (c && i.isCollapsed() && (c = !L(qa(i.anchor, !0))), !c) {
						G(t, Rt, !0);
						let e = k();
						ee && O(e) && e.isCollapsed() && (Vn = e, setTimeout((() => Vn = null)));
					}
				}
				return;
			}
		}
		var a;
		if (!O(i)) return;
		let o = e.data;
		Nn !== null && Na(!1, t, Nn), i.dirty && Nn === null || !i.isCollapsed() || R(i.anchor.getNode()) || r === null || i.applyDOMRange(r), Nn = null;
		let s = i.anchor, c = i.focus, u = s.getNode(), d = c.getNode();
		if (n !== "insertText" && n !== "insertTranspose") switch (e.preventDefault(), n) {
			case "insertFromYank":
			case "insertFromDrop":
			case "insertReplacementText":
				G(t, Vt, e);
				break;
			case "insertFromComposition":
				B(null), G(t, Vt, e);
				break;
			case "insertLineBreak":
				B(null), G(t, zt, !1);
				break;
			case "insertParagraph":
				B(null), Ln && !g ? (Ln = !1, G(t, zt, !1)) : G(t, Bt, void 0);
				break;
			case "insertFromPaste":
			case "insertFromPasteAsQuotation":
				G(t, Ht, e);
				break;
			case "deleteByComposition":
				(function(e, t) {
					return e !== t || I(e) || I(t) || !da(e) || !da(t);
				})(u, d) && G(t, Ut, e);
				break;
			case "deleteByDrag":
			case "deleteByCut":
				G(t, Ut, e);
				break;
			case "deleteContent":
				G(t, Rt, !1);
				break;
			case "deleteWordBackward":
				G(t, Wt, !0);
				break;
			case "deleteWordForward":
				G(t, Wt, !1);
				break;
			case "deleteHardLineBackward":
			case "deleteSoftLineBackward":
				G(t, Gt, !0);
				break;
			case "deleteContentForward":
			case "deleteHardLineForward":
			case "deleteSoftLineForward":
				G(t, Gt, !1);
				break;
			case "formatStrikeThrough":
				G(t, Kt, "strikethrough");
				break;
			case "formatBold":
				G(t, Kt, "bold");
				break;
			case "formatItalic":
				G(t, Kt, "italic");
				break;
			case "formatUnderline":
				G(t, Kt, "underline");
				break;
			case "historyUndo":
				G(t, qt, void 0);
				break;
			case "historyRedo": G(t, Jt, void 0);
		}
		else {
			if (o === "\n") e.preventDefault(), G(t, zt, !1);
			else if (o === ve) e.preventDefault(), G(t, Bt, void 0);
			else if (o == null && e.dataTransfer) {
				let t = e.dataTransfer.getData("text/plain");
				e.preventDefault(), i.insertRawText(t);
			} else o != null && Un(i, r, o, e.timeStamp, !0) ? (e.preventDefault(), G(t, Vt, o)) : Nn = o;
			Mn = e.timeStamp;
		}
	}));
}(e, t)]);
var An = 0, jn = null, Mn = 0, Nn = null, Pn = /* @__PURE__ */ new WeakMap(), Fn = !1, In = !1, Ln = !1, Rn = !1, zn = !1, Bn = "", Vn = null, Hn = [
	0,
	"",
	0,
	"root",
	0
];
function Un(e, t, n, r, i) {
	let a = e.anchor, o = e.focus, s = a.getNode(), c = P(), l = J(K(c)), u = l === null ? null : l.anchorNode, d = a.key, f = c.getElementByKey(d), p = n.length;
	return d !== o.key || !D(s) || (!i && (!m || Mn < r + 50) || s.isDirty() && p < 2 || ka(n)) && a.offset !== o.offset && !s.isComposing() || fa(s) || s.isDirty() && p > 1 || (i || !m) && f !== null && !s.isComposing() && u !== ha(f) || l !== null && t !== null && (!t.collapsed || t.startContainer !== l.anchorNode || t.startOffset !== l.anchorOffset) || s.getFormat() !== e.format || s.getStyle() !== e.style || function(e, t) {
		if (t.isSegmented()) return !0;
		if (!e.isCollapsed()) return !1;
		let n = e.anchor.offset, r = t.getParentOrThrow(), i = da(t);
		return n === 0 ? !t.canInsertTextBefore() || !r.canInsertTextBefore() && !t.isComposing() || i || function(e) {
			let t = e.getPreviousSibling();
			return (D(t) || I(t) && t.isInline()) && !t.canInsertTextAfter();
		}(t) : n === t.getTextContentSize() && (!t.canInsertTextAfter() || !r.canInsertTextAfter() && !t.isComposing() || i);
	}(e, s);
}
function Wn(e, t) {
	return pa(e) && e.nodeValue !== null && t !== 0 && t !== e.nodeValue.length;
}
function Gn(e, t, n) {
	let { anchorNode: r, anchorOffset: i, focusNode: a, focusOffset: o } = e;
	Fn && (Fn = !1, Wn(r, i) && Wn(a, o) && !Vn) || F(t, (() => {
		if (!n) return void U(null);
		if (!sa(t, r, a)) return;
		let s = k();
		if (Vn && O(s) && s.isCollapsed()) {
			let e = s.anchor, t = Vn.anchor;
			(e.key === t.key && e.offset === t.offset + 1 || e.offset === 1 && t.getNode().is(e.getNode().getPreviousSibling())) && (s = Vn.clone(), U(s));
		}
		if (Vn = null, O(s)) {
			let n = s.anchor, r = n.getNode();
			if (s.isCollapsed()) {
				e.type === "Range" && e.anchorNode === e.focusNode && (s.dirty = !0);
				let i = K(t).event, a = i ? i.timeStamp : performance.now(), [o, c, u, d, f] = Hn, p = H(), m = !1 === t.isComposing() && p.getTextContent() === "";
				if (a < f + 200 && n.offset === u && n.key === d) Kn(s, o, c);
				else if (n.type === "text") D(r) || l(141), qn(s, r);
				else if (n.type === "element" && !m) {
					I(r) || l(259);
					let e = n.getNode();
					e.isEmpty() ? function(e, t) {
						Kn(e, t.getTextFormat(), t.getTextStyle());
					}(s, e) : Kn(s, 0, "");
				}
			} else {
				let e = n.key, t = s.focus.key, r = s.getNodes(), a = r.length, c = s.isBackward(), l = c ? o : i, u = c ? i : o, d = c ? t : e, f = c ? e : t, p = 2047, m = !1;
				for (let e = 0; e < a; e++) {
					let t = r[e], n = t.getTextContentSize();
					if (D(t) && n !== 0 && !(e === 0 && t.__key === d && l === n || e === a - 1 && t.__key === f && u === 0) && (m = !0, p &= t.getFormat(), p === 0)) break;
				}
				s.format = m ? p : 0;
			}
		}
		G(t, Ft, void 0);
	}));
}
function Kn(e, t, n) {
	e.format === t && e.style === n || (e.format = t, e.style = n, e.dirty = !0);
}
function qn(e, t) {
	Kn(e, t.getFormat(), t.getStyle());
}
function Jn(e) {
	if (!e.getTargetRanges) return null;
	let t = e.getTargetRanges();
	return t.length === 0 ? null : t[0];
}
function Yn(e, t) {
	let n = e._compositionKey;
	if (B(null), n !== null && t != null) {
		if (t === "") {
			let t = V(n), r = ha(e.getElementByKey(n));
			r !== null && r.nodeValue !== null && D(t) && Pa(t, r.nodeValue, null, null, !0);
			return;
		}
		if (t[t.length - 1] === "\n") {
			let t = k();
			if (O(t)) {
				let n = t.focus;
				t.anchor.set(n.key, n.offset, n.type), G(e, nn, null);
				return;
			}
		}
	}
	Na(!0, e, t);
}
function Xn(e) {
	let t = e.__lexicalEventHandles;
	return t === void 0 && (t = [], e.__lexicalEventHandles = t), t;
}
var Zn = /* @__PURE__ */ new Map();
function Qn(e) {
	let t = po(e.target);
	if (t === null) return;
	let n = la(t.anchorNode);
	if (n === null) return;
	In && (In = !1, F(n, (() => {
		let r = Zr(), i = t.anchorNode;
		(Y(i) || pa(i)) && U(Xr(r, t, n, e));
	})));
	let r = Aa(n), i = r[r.length - 1], a = i._key, o = Zn.get(a), s = o || i;
	s !== n && Gn(t, s, !1), Gn(t, n, !0), n === i ? o && Zn.delete(a) : Zn.set(a, n);
}
function $n(e) {
	e._lexicalHandled = !0;
}
function er(e) {
	return !0 === e._lexicalHandled;
}
function tr(e) {
	let t = e.ownerDocument, n = Pn.get(t);
	if (n === void 0) return;
	let r = n - 1;
	r >= 0 || l(164), Pn.set(t, r), r === 0 && t.removeEventListener("selectionchange", Qn);
	let i = ua(e);
	ca(i) ? (function(e) {
		if (e._parentEditor !== null) {
			let t = Aa(e), n = t[t.length - 1]._key;
			Zn.get(n) === e && Zn.delete(n);
		} else Zn.delete(e._key);
	}(i), e.__lexicalEditor = null) : i && l(198);
	let a = Xn(e);
	for (let e = 0; e < a.length; e++) a[e]();
	e.__lexicalEventHandles = [];
}
function nr(e, t, n) {
	N();
	let r = e.__key, i = e.getParent();
	if (i === null) return;
	let a = function(e) {
		let t = k();
		if (!O(t) || !I(e)) return t;
		let { anchor: n, focus: r } = t, i = n.getNode(), a = r.getNode();
		return no(i, e) && n.set(e.__key, 0, "element"), no(a, e) && r.set(e.__key, 0, "element"), t;
	}(e), o = !1;
	if (O(a) && t) {
		let t = a.anchor, n = a.focus;
		t.key === r && (ei(t, e, i, e.getPreviousSibling(), e.getNextSibling()), o = !0), n.key === r && (ei(n, e, i, e.getPreviousSibling(), e.getNextSibling()), o = !0);
	} else Fr(a) && t && e.isSelected() && e.selectPrevious();
	if (O(a) && t && !o) {
		let t = e.getIndexWithinParent();
		ya(e), Qr(a, i, t, -1);
	} else ya(e);
	n || q(i) || i.canBeEmpty() || !i.isEmpty() || nr(i, t), t && a && R(i) && i.isEmpty() && i.selectEnd();
}
function rr(e) {
	return e;
}
var ir = class {
	static getType() {
		let { ownNodeType: e } = Ao(this);
		return e === void 0 && l(64, this.name), e;
	}
	static clone(e) {
		l(65, this.name);
	}
	$config() {
		return {};
	}
	config(e, t) {
		let n = t.extends || Object.getPrototypeOf(this.constructor);
		return Object.assign(t, {
			extends: n,
			type: e
		}), { [e]: t };
	}
	afterCloneFrom(e) {
		this.__key === e.__key ? (this.__parent = e.__parent, this.__next = e.__next, this.__prev = e.__prev, this.__state = e.__state) : e.__state && (this.__state = e.__state.getWritable(this));
	}
	constructor(e) {
		this.__type = this.constructor.getType(), this.__parent = null, this.__prev = null, this.__next = null, Object.defineProperty(this, "__state", {
			configurable: !0,
			enumerable: !1,
			value: void 0,
			writable: !0
		}), va(this, e);
	}
	getType() {
		return this.__type;
	}
	isInline() {
		l(137, this.constructor.name);
	}
	isAttached() {
		let e = this.__key;
		for (; e !== null;) {
			if (e === "root") return !0;
			let t = V(e);
			if (t === null) break;
			e = t.__parent;
		}
		return !1;
	}
	isSelected(e) {
		let t = e || k();
		if (t == null) return !1;
		let n = t.getNodes().some(((e) => e.__key === this.__key));
		if (D(this)) return n;
		if (O(t) && t.anchor.type === "element" && t.focus.type === "element") {
			if (t.isCollapsed()) return !1;
			let e = this.getParent();
			if (L(this) && this.isInline() && e) {
				let n = t.isBackward() ? t.focus : t.anchor;
				if (e.is(n.getNode()) && n.offset === e.getChildrenSize() && this.is(e.getLastChild())) return !1;
			}
		}
		return n;
	}
	getKey() {
		return this.__key;
	}
	getIndexWithinParent() {
		let e = this.getParent();
		if (e === null) return -1;
		let t = e.getFirstChild(), n = 0;
		for (; t !== null;) {
			if (this.is(t)) return n;
			n++, t = t.getNextSibling();
		}
		return -1;
	}
	getParent() {
		let e = this.getLatest().__parent;
		return e === null ? null : V(e);
	}
	getParentOrThrow() {
		let e = this.getParent();
		return e === null && l(66, this.__key), e;
	}
	getTopLevelElement() {
		let e = this;
		for (; e !== null;) {
			let t = e.getParent();
			if (q(t)) return I(e) || e === this && L(e) || l(194), e;
			e = t;
		}
		return null;
	}
	getTopLevelElementOrThrow() {
		let e = this.getTopLevelElement();
		return e === null && l(67, this.__key), e;
	}
	getParents() {
		let e = [], t = this.getParent();
		for (; t !== null;) e.push(t), t = t.getParent();
		return e;
	}
	getParentKeys() {
		let e = [], t = this.getParent();
		for (; t !== null;) e.push(t.__key), t = t.getParent();
		return e;
	}
	getPreviousSibling() {
		let e = this.getLatest().__prev;
		return e === null ? null : V(e);
	}
	getPreviousSiblings() {
		let e = [], t = this.getParent();
		if (t === null) return e;
		let n = t.getFirstChild();
		for (; n !== null && !n.is(this);) e.push(n), n = n.getNextSibling();
		return e;
	}
	getNextSibling() {
		let e = this.getLatest().__next;
		return e === null ? null : V(e);
	}
	getNextSiblings() {
		let e = [], t = this.getNextSibling();
		for (; t !== null;) e.push(t), t = t.getNextSibling();
		return e;
	}
	getCommonAncestor(e) {
		let t = I(this) ? this : this.getParent(), n = I(e) ? e : e.getParent(), r = t && n ? ls(t, n) : null;
		return r ? r.commonAncestor : null;
	}
	is(e) {
		return e != null && this.__key === e.__key;
	}
	isBefore(e) {
		let t = ls(this, e);
		return t !== null && (t.type === "descendant" || (t.type === "branch" ? os(t) === -1 : (t.type !== "same" && t.type !== "ancestor" && l(279), !1)));
	}
	isParentOf(e) {
		let t = ls(this, e);
		return t !== null && t.type === "ancestor";
	}
	getNodesBetween(e) {
		let t = this.isBefore(e), n = [], r = /* @__PURE__ */ new Set(), i = this;
		for (; i !== null;) {
			let a = i.__key;
			if (r.has(a) || (r.add(a), n.push(i)), i === e) break;
			let o = I(i) ? t ? i.getFirstChild() : i.getLastChild() : null;
			if (o !== null) {
				i = o;
				continue;
			}
			let s = t ? i.getNextSibling() : i.getPreviousSibling();
			if (s !== null) {
				i = s;
				continue;
			}
			let c = i.getParentOrThrow();
			if (r.has(c.__key) || n.push(c), c === e) break;
			let u = null, d = c;
			do {
				if (d === null && l(68), u = t ? d.getNextSibling() : d.getPreviousSibling(), d = d.getParent(), d === null) break;
				u !== null || r.has(d.__key) || n.push(d);
			} while (u === null);
			i = u;
		}
		return t || n.reverse(), n;
	}
	isDirty() {
		let e = P()._dirtyLeaves;
		return e !== null && e.has(this.__key);
	}
	getLatest() {
		let e = V(this.__key);
		return e === null && l(113), e;
	}
	getWritable() {
		N();
		let e = mi(), t = P(), n = e._nodeMap, r = this.__key, i = this.getLatest(), a = t._cloneNotNeeded, o = k();
		if (o !== null && o.setCachedNodes(null), a.has(r)) return ba(i), i;
		let s = To(i);
		return a.add(r), ba(s), n.set(r, s), s;
	}
	getTextContent() {
		return "";
	}
	getTextContentSize() {
		return this.getTextContent().length;
	}
	createDOM(e, t) {
		l(70);
	}
	updateDOM(e, t, n) {
		l(71);
	}
	exportDOM(e) {
		return { element: this.createDOM(e._config, e) };
	}
	exportJSON() {
		let e = this.__state ? this.__state.toJSON() : void 0;
		return {
			type: this.__type,
			version: 1,
			...e
		};
	}
	static importJSON(e) {
		l(18, this.name);
	}
	updateFromJSON(e) {
		return function(e, t) {
			let n = e.getWritable(), r = t.$, i = r;
			for (let e of Ke(n).flatKeys) e in t && (i !== void 0 && i !== r || (i = { ...r }), i[e] = t[e]);
			return (n.__state || i) && Ge(e).updateFromJSON(i), n;
		}(this, e);
	}
	static transform() {
		return null;
	}
	remove(e) {
		nr(this, !0, e);
	}
	replace(e, t) {
		N();
		let n = k();
		n !== null && (n = n.clone()), co(this, e);
		let r = this.getLatest(), i = this.__key, a = e.__key, o = e.getWritable(), s = this.getParentOrThrow().getWritable(), c = s.__size;
		ya(o);
		let u = r.getPreviousSibling(), d = r.getNextSibling(), f = r.__prev, p = r.__next, m = r.__parent;
		if (nr(r, !1, !0), u === null ? s.__first = a : u.getWritable().__next = a, o.__prev = f, d === null ? s.__last = a : d.getWritable().__prev = a, o.__next = p, o.__parent = m, s.__size = c, t && (I(this) && I(o) || l(139), this.getChildren().forEach(((e) => {
			o.append(e);
		}))), O(n)) {
			U(n);
			let e = n.anchor, t = n.focus;
			e.key === i && Mr(e, o), t.key === i && Mr(t, o);
		}
		return xa() === i && B(a), o;
	}
	insertAfter(e, t = !0) {
		N(), co(this, e);
		let n = this.getWritable(), r = e.getWritable(), i = r.getParent(), a = k(), o = !1, s = !1;
		if (i !== null) {
			let t = e.getIndexWithinParent();
			if (ya(r), O(a)) {
				let e = i.__key, n = a.anchor, r = a.focus;
				o = n.type === "element" && n.key === e && n.offset === t + 1, s = r.type === "element" && r.key === e && r.offset === t + 1;
			}
		}
		let c = this.getNextSibling(), l = this.getParentOrThrow().getWritable(), u = r.__key, d = n.__next;
		if (c === null ? l.__last = u : c.getWritable().__prev = u, l.__size++, n.__next = u, r.__next = d, r.__prev = n.__key, r.__parent = n.__parent, t && O(a)) {
			let e = this.getIndexWithinParent();
			Qr(a, l, e + 1);
			let t = l.__key;
			o && a.anchor.set(t, e + 2, "element"), s && a.focus.set(t, e + 2, "element");
		}
		return e;
	}
	insertBefore(e, t = !0) {
		N(), co(this, e);
		let n = this.getWritable(), r = e.getWritable(), i = r.__key;
		ya(r);
		let a = this.getPreviousSibling(), o = this.getParentOrThrow().getWritable(), s = n.__prev, c = this.getIndexWithinParent();
		a === null ? o.__first = i : a.getWritable().__next = i, o.__size++, n.__prev = i, r.__prev = s, r.__next = n.__key, r.__parent = n.__parent;
		let l = k();
		return t && O(l) && Qr(l, this.getParentOrThrow(), c), e;
	}
	isParentRequired() {
		return !1;
	}
	createParentElementNode() {
		return z();
	}
	selectStart() {
		return this.selectPrevious();
	}
	selectEnd() {
		return this.selectNext(0, 0);
	}
	selectPrevious(e, t) {
		N();
		let n = this.getPreviousSibling(), r = this.getParentOrThrow();
		if (n === null) return r.select(0, 0);
		if (I(n)) return n.select();
		if (!D(n)) {
			let e = n.getIndexWithinParent() + 1;
			return r.select(e, e);
		}
		return n.select(e, t);
	}
	selectNext(e, t) {
		N();
		let n = this.getNextSibling(), r = this.getParentOrThrow();
		if (n === null) return r.select();
		if (I(n)) return n.select(0, 0);
		if (!D(n)) {
			let e = n.getIndexWithinParent();
			return r.select(e, e);
		}
		return n.select(e, t);
	}
	markDirty() {
		this.getWritable();
	}
	reconcileObservedMutation(e, t) {
		this.markDirty();
	}
}, ar = class e extends ir {
	static getType() {
		return "linebreak";
	}
	static clone(t) {
		return new e(t.__key);
	}
	constructor(e) {
		super(e);
	}
	getTextContent() {
		return "\n";
	}
	createDOM() {
		return document.createElement("br");
	}
	updateDOM() {
		return !1;
	}
	isInline() {
		return !0;
	}
	static importDOM() {
		return { br: (e) => function(e) {
			let t = e.parentElement;
			if (t !== null && yo(t)) {
				let n = t.firstChild;
				if (n === e || n.nextSibling === e && lr(n)) {
					let n = t.lastChild;
					if (n === e || n.previousSibling === e && lr(n)) return !0;
				}
			}
			return !1;
		}(e) || function(e) {
			let t = e.parentElement;
			if (t !== null && yo(t)) {
				let n = t.firstChild;
				if (n === e || n.nextSibling === e && lr(n)) return !1;
				let r = t.lastChild;
				if (r === e || r.previousSibling === e && lr(r)) return !0;
			}
			return !1;
		}(e) ? null : {
			conversion: or,
			priority: 0
		} };
	}
	static importJSON(e) {
		return sr().updateFromJSON(e);
	}
};
function or(e) {
	return { node: sr() };
}
function sr() {
	return so(new ar());
}
function cr(e) {
	return e instanceof ar;
}
function lr(e) {
	return pa(e) && /^( |\t|\r?\n)+$/.test(e.textContent || "");
}
function ur(e, t) {
	return 16 & t ? "code" : t & 128 ? "mark" : 32 & t ? "sub" : 64 & t ? "sup" : null;
}
function dr(e, t) {
	return 1 & t ? "strong" : 2 & t ? "em" : "span";
}
function fr(e, t, n, r, i) {
	let a = r.classList, o = Ua(i, "base");
	o !== void 0 && a.add(...o), o = Ua(i, "underlineStrikethrough");
	let s = !1, c = t & 8 && t & 4;
	o !== void 0 && (n & 8 && n & 4 ? (s = !0, c || a.add(...o)) : c && a.remove(...o));
	for (let e in S) {
		let r = S[e];
		if (o = Ua(i, e), o !== void 0) {
			if (n & r) {
				if (s && (e === "underline" || e === "strikethrough")) {
					t & r && a.remove(...o);
					continue;
				}
				t & r && (!c || e !== "underline") && e !== "strikethrough" || a.add(...o);
			} else t & r && a.remove(...o);
		}
	}
}
function pr(e, t, n) {
	let r = t.firstChild, i = n.isComposing(), a = e + (i ? _e : "");
	if (r == null) t.textContent = a;
	else {
		let e = r.nodeValue;
		if (e !== a) {
			if (i || p) {
				let [t, n, i] = function(e, t) {
					let n = e.length, r = t.length, i = 0, a = 0;
					for (; i < n && i < r && e[i] === t[i];) i++;
					for (; a + i < n && a + i < r && e[n - a - 1] === t[r - a - 1];) a++;
					return [
						i,
						n - i - a,
						t.slice(i, r - a)
					];
				}(e, a);
				n !== 0 && r.deleteData(t, n), r.insertData(t, i);
			} else r.nodeValue = a;
		}
	}
}
function mr(e, t, n, r, i, a) {
	pr(i, e, t);
	let o = a.theme.text;
	o !== void 0 && fr(0, 0, r, e, o);
}
function hr(e, t) {
	let n = document.createElement(t);
	return n.appendChild(e), n;
}
var gr = class e extends ir {
	static getType() {
		return "text";
	}
	static clone(t) {
		return new e(t.__text, t.__key);
	}
	afterCloneFrom(e) {
		super.afterCloneFrom(e), this.__text = e.__text, this.__format = e.__format, this.__style = e.__style, this.__mode = e.__mode, this.__detail = e.__detail;
	}
	constructor(e = "", t) {
		super(t), this.__text = e, this.__format = 0, this.__style = "", this.__mode = 0, this.__detail = 0;
	}
	getFormat() {
		return this.getLatest().__format;
	}
	getDetail() {
		return this.getLatest().__detail;
	}
	getMode() {
		return we[this.getLatest().__mode];
	}
	getStyle() {
		return this.getLatest().__style;
	}
	isToken() {
		return this.getLatest().__mode === 1;
	}
	isComposing() {
		return this.__key === xa();
	}
	isSegmented() {
		return this.getLatest().__mode === 2;
	}
	isDirectionless() {
		return !!(1 & this.getLatest().__detail);
	}
	isUnmergeable() {
		return !!(2 & this.getLatest().__detail);
	}
	hasFormat(e) {
		let t = S[e];
		return !!(this.getFormat() & t);
	}
	isSimpleText() {
		return this.__type === "text" && this.__mode === 0;
	}
	getTextContent() {
		return this.getLatest().__text;
	}
	getFormatFlags(e, t) {
		return ga(this.getLatest().__format, e, t);
	}
	canHaveFormat() {
		return !0;
	}
	isInline() {
		return !0;
	}
	createDOM(e, t) {
		let n = this.__format, r = ur(0, n), i = dr(0, n), a = r === null ? i : r, o = document.createElement(a), s = o;
		this.hasFormat("code") && o.setAttribute("spellcheck", "false"), r !== null && (s = document.createElement(i), o.appendChild(s)), mr(s, this, 0, n, this.__text, e);
		let c = this.__style;
		return c !== "" && (o.style.cssText = c), o;
	}
	updateDOM(e, t, n) {
		let r = this.__text, i = e.__format, a = this.__format, o = ur(0, i), s = ur(0, a), c = dr(0, i), u = dr(0, a);
		if ((o === null ? c : o) !== (s === null ? u : s)) return !0;
		if (o === s && c !== u) {
			let e = t.firstChild;
			e ?? l(48);
			let i = document.createElement(u);
			return mr(i, this, 0, a, r, n), t.replaceChild(i, e), !1;
		}
		let d = t;
		s !== null && o !== null && (d = t.firstChild, d ?? l(49)), pr(r, d, this);
		let f = n.theme.text;
		f !== void 0 && i !== a && fr(0, i, a, d, f);
		let p = e.__style, m = this.__style;
		return p !== m && (t.style.cssText = m), !1;
	}
	static importDOM() {
		return {
			"#text": () => ({
				conversion: xr,
				priority: 0
			}),
			b: () => ({
				conversion: vr,
				priority: 0
			}),
			code: () => ({
				conversion: wr,
				priority: 0
			}),
			em: () => ({
				conversion: wr,
				priority: 0
			}),
			i: () => ({
				conversion: wr,
				priority: 0
			}),
			mark: () => ({
				conversion: wr,
				priority: 0
			}),
			s: () => ({
				conversion: wr,
				priority: 0
			}),
			span: () => ({
				conversion: _r,
				priority: 0
			}),
			strong: () => ({
				conversion: wr,
				priority: 0
			}),
			sub: () => ({
				conversion: wr,
				priority: 0
			}),
			sup: () => ({
				conversion: wr,
				priority: 0
			}),
			u: () => ({
				conversion: wr,
				priority: 0
			})
		};
	}
	static importJSON(e) {
		return E().updateFromJSON(e);
	}
	updateFromJSON(e) {
		return super.updateFromJSON(e).setTextContent(e.text).setFormat(e.format).setDetail(e.detail).setMode(e.mode).setStyle(e.style);
	}
	exportDOM(e) {
		let { element: t } = super.exportDOM(e);
		return Y(t) || l(132), t.style.whiteSpace = "pre-wrap", this.hasFormat("lowercase") ? t.style.textTransform = "lowercase" : this.hasFormat("uppercase") ? t.style.textTransform = "uppercase" : this.hasFormat("capitalize") && (t.style.textTransform = "capitalize"), this.hasFormat("bold") && (t = hr(t, "b")), this.hasFormat("italic") && (t = hr(t, "i")), this.hasFormat("strikethrough") && (t = hr(t, "s")), this.hasFormat("underline") && (t = hr(t, "u")), { element: t };
	}
	exportJSON() {
		return {
			detail: this.getDetail(),
			format: this.getFormat(),
			mode: this.getMode(),
			style: this.getStyle(),
			text: this.getTextContent(),
			...super.exportJSON()
		};
	}
	selectionTransform(e, t) {}
	setFormat(e) {
		let t = this.getWritable();
		return t.__format = typeof e == "string" ? S[e] : e, t;
	}
	setDetail(e) {
		let t = this.getWritable();
		return t.__detail = typeof e == "string" ? be[e] : e, t;
	}
	setStyle(e) {
		let t = this.getWritable();
		return t.__style = e, t;
	}
	toggleFormat(e) {
		let t = ga(this.getFormat(), e, null);
		return this.setFormat(t);
	}
	toggleDirectionless() {
		let e = this.getWritable();
		return e.__detail ^= 1, e;
	}
	toggleUnmergeable() {
		let e = this.getWritable();
		return e.__detail ^= 2, e;
	}
	setMode(e) {
		let t = Ce[e];
		if (this.__mode === t) return this;
		let n = this.getWritable();
		return n.__mode = t, n;
	}
	setTextContent(e) {
		if (this.__text === e) return this;
		let t = this.getWritable();
		return t.__text = e, t;
	}
	select(e, t) {
		N();
		let n = e, r = t, i = k(), a = this.getTextContent(), o = this.__key;
		if (typeof a == "string") {
			let e = a.length;
			n === void 0 && (n = e), r === void 0 && (r = e);
		} else n = 0, r = 0;
		if (!O(i)) return Kr(o, n, o, r, "text", "text");
		{
			let e = xa();
			e !== i.anchor.key && e !== i.focus.key || B(o), i.setTextNodeRange(this, n, this, r);
		}
		return i;
	}
	selectStart() {
		return this.select(0, 0);
	}
	selectEnd() {
		let e = this.getTextContentSize();
		return this.select(e, e);
	}
	spliceText(e, t, n, r) {
		let i = this.getWritable(), a = i.__text, o = n.length, s = e;
		s < 0 && (s = o + s, s < 0 && (s = 0));
		let c = k();
		if (r && O(c)) {
			let t = e + o;
			c.setTextNodeRange(i, t, i, t);
		}
		return i.__text = a.slice(0, s) + n + a.slice(s + t), i;
	}
	canInsertTextBefore() {
		return !0;
	}
	canInsertTextAfter() {
		return !0;
	}
	splitText(...e) {
		N();
		let t = this.getLatest(), n = t.getTextContent();
		if (n === "") return [];
		let r = t.__key, i = xa(), a = n.length;
		e.sort(((e, t) => e - t)), e.push(a);
		let o = [], s = e.length;
		for (let t = 0, r = 0; t < a && r <= s; r++) {
			let i = e[r];
			i > t && (o.push(n.slice(t, i)), t = i);
		}
		let c = o.length;
		if (c === 1) return [t];
		let l = o[0], u = t.getParent(), d, f = t.getFormat(), p = t.getStyle(), m = t.__detail, h = !1, g = null, _ = null, v = k();
		if (O(v)) {
			let [e, t] = v.isBackward() ? [v.focus, v.anchor] : [v.anchor, v.focus];
			e.type === "text" && e.key === r && (g = e), t.type === "text" && t.key === r && (_ = t);
		}
		t.isSegmented() ? (d = E(l), d.__format = f, d.__style = p, d.__detail = m, d.__state = Ze(t, d), h = !0) : d = t.setTextContent(l);
		let ee = [d];
		for (let e = 1; e < c; e++) {
			let n = E(o[e]);
			n.__format = f, n.__style = p, n.__detail = m, n.__state = Ze(t, n);
			let a = n.__key;
			i === r && B(a), ee.push(n);
		}
		let y = g ? g.offset : null, te = _ ? _.offset : null, b = 0;
		for (let e of ee) {
			if (!g && !_) break;
			let t = b + e.getTextContentSize();
			if (g !== null && y !== null && y <= t && y >= b && (g.set(e.getKey(), y - b, "text"), y < t && (g = null)), _ !== null && te !== null && te <= t && te >= b) {
				_.set(e.getKey(), te - b, "text");
				break;
			}
			b = t;
		}
		if (u !== null) {
			(function(e) {
				let t = e.getPreviousSibling(), n = e.getNextSibling();
				t !== null && ba(t), n !== null && ba(n);
			})(this);
			let e = u.getWritable(), t = this.getIndexWithinParent();
			h ? (e.splice(t, 0, ee), this.remove()) : e.splice(t, 1, ee), O(v) && Qr(v, u, t, c - 1);
		}
		return ee;
	}
	mergeWithSibling(e) {
		let t = e === this.getPreviousSibling();
		t || e === this.getNextSibling() || l(50);
		let n = this.__key, r = e.__key, i = this.__text, a = i.length;
		xa() === r && B(n);
		let o = k();
		if (O(o)) {
			let i = o.anchor, s = o.focus;
			i !== null && i.key === r && ti(i, t, n, e, a), s !== null && s.key === r && ti(s, t, n, e, a);
		}
		let s = e.__text, c = t ? s + i : i + s;
		this.setTextContent(c);
		let u = this.getWritable();
		return e.remove(), u;
	}
	isTextEntity() {
		return !1;
	}
};
function _r(e) {
	return {
		forChild: Tr(e.style),
		node: null
	};
}
function vr(e) {
	let t = e, n = t.style.fontWeight === "normal";
	return {
		forChild: Tr(t.style, n ? void 0 : "bold"),
		node: null
	};
}
var yr = /* @__PURE__ */ new WeakMap();
function br(e) {
	if (!Y(e)) return !1;
	if (e.nodeName === "PRE") return !0;
	let t = e.style.whiteSpace;
	return typeof t == "string" && t.startsWith("pre");
}
function xr(e) {
	let t = e;
	e.parentElement === null && l(129);
	let n = t.textContent || "";
	if (function(e) {
		let t, n = e.parentNode, r = [e];
		for (; n !== null && (t = yr.get(n)) === void 0 && !br(n);) r.push(n), n = n.parentNode;
		let i = t === void 0 ? n : t;
		for (let e = 0; e < r.length; e++) yr.set(r[e], i);
		return i;
	}(t) !== null) {
		let e = n.split(/(\r?\n|\t)/), t = [], r = e.length;
		for (let n = 0; n < r; n++) {
			let r = e[n];
			r === "\n" || r === "\r\n" ? t.push(sr()) : r === "	" ? t.push(Dr()) : r !== "" && t.push(E(r));
		}
		return { node: t };
	}
	if (n = n.replace(/\r/g, "").replace(/[ \t\n]+/g, " "), n === "") return { node: null };
	if (n[0] === " ") {
		let e = t, r = !0;
		for (; e !== null && (e = Sr(e, !1)) !== null;) {
			let t = e.textContent || "";
			if (t.length > 0) {
				/[ \t\n]$/.test(t) && (n = n.slice(1)), r = !1;
				break;
			}
		}
		r && (n = n.slice(1));
	}
	if (n[n.length - 1] === " ") {
		let e = t, r = !0;
		for (; e !== null && (e = Sr(e, !0)) !== null;) if ((e.textContent || "").replace(/^( |\t|\r?\n)+/, "").length > 0) {
			r = !1;
			break;
		}
		r && (n = n.slice(0, n.length - 1));
	}
	return n === "" ? { node: null } : { node: E(n) };
}
function Sr(e, t) {
	let n = e;
	for (;;) {
		let e;
		for (; (e = t ? n.nextSibling : n.previousSibling) === null;) {
			let e = n.parentElement;
			if (e === null) return null;
			n = e;
		}
		if (n = e, Y(n)) {
			let e = n.style.display;
			if (e === "" && !vo(n) || e !== "" && !e.startsWith("inline")) return null;
		}
		let r = n;
		for (; (r = t ? n.firstChild : n.lastChild) !== null;) n = r;
		if (pa(n)) return n;
		if (n.nodeName === "BR") return null;
	}
}
var Cr = {
	code: "code",
	em: "italic",
	i: "italic",
	mark: "highlight",
	s: "strikethrough",
	strong: "bold",
	sub: "subscript",
	sup: "superscript",
	u: "underline"
};
function wr(e) {
	let t = Cr[e.nodeName.toLowerCase()];
	return t === void 0 ? { node: null } : {
		forChild: Tr(e.style, t),
		node: null
	};
}
function E(e = "") {
	return so(new gr(e));
}
function D(e) {
	return e instanceof gr;
}
function Tr(e, t) {
	let n = e.fontWeight, r = e.textDecoration.split(" "), i = n === "700" || n === "bold", a = r.includes("line-through"), o = e.fontStyle === "italic", s = r.includes("underline"), c = e.verticalAlign;
	return (e) => (D(e) && (i && !e.hasFormat("bold") && e.toggleFormat("bold"), a && !e.hasFormat("strikethrough") && e.toggleFormat("strikethrough"), o && !e.hasFormat("italic") && e.toggleFormat("italic"), s && !e.hasFormat("underline") && e.toggleFormat("underline"), c !== "sub" || e.hasFormat("subscript") || e.toggleFormat("subscript"), c !== "super" || e.hasFormat("superscript") || e.toggleFormat("superscript"), t && !e.hasFormat(t) && e.toggleFormat(t)), e);
}
var Er = class e extends gr {
	static getType() {
		return "tab";
	}
	static clone(t) {
		return new e(t.__key);
	}
	constructor(e) {
		super("	", e), this.__detail = 2;
	}
	static importDOM() {
		return null;
	}
	createDOM(e) {
		let t = super.createDOM(e), n = Ua(e.theme, "tab");
		return n !== void 0 && t.classList.add(...n), t;
	}
	static importJSON(e) {
		return Dr().updateFromJSON(e);
	}
	setTextContent(e) {
		return e !== "	" && e !== "" && l(126), super.setTextContent("	");
	}
	spliceText(e, t, n, r) {
		return n === "" && t === 0 || n === "	" && t === 1 || l(286), this;
	}
	setDetail(e) {
		return e !== 2 && l(127), this;
	}
	setMode(e) {
		return e !== "normal" && l(128), this;
	}
	canInsertTextBefore() {
		return !1;
	}
	canInsertTextAfter() {
		return !1;
	}
};
function Dr() {
	return so(new Er());
}
function Or(e) {
	return e instanceof Er;
}
var kr = class {
	constructor(e, t, n) {
		this._selection = null, this.key = e, this.offset = t, this.type = n;
	}
	is(e) {
		return this.key === e.key && this.offset === e.offset && this.type === e.type;
	}
	isBefore(e) {
		return this.key === e.key ? this.offset < e.offset : as($(us(this, "next")), $(us(e, "next"))) < 0;
	}
	getNode() {
		let e = V(this.key);
		return e === null && l(20), e;
	}
	set(e, t, n, r) {
		let i = this._selection, a = this.key;
		r && this.key === e && this.offset === t && this.type === n || (this.key = e, this.offset = t, this.type = n, fi() || (xa() === a && B(e), i !== null && (i.setCachedNodes(null), i.dirty = !0)));
	}
};
function Ar(e, t, n) {
	return new kr(e, t, n);
}
function jr(e, t) {
	let n = t.__key, r = e.offset, i = "element";
	if (D(t)) {
		i = "text";
		let e = t.getTextContentSize();
		r > e && (r = e);
	} else if (!I(t)) {
		let e = t.getNextSibling();
		if (D(e)) n = e.__key, r = 0, i = "text";
		else {
			let e = t.getParent();
			e && (n = e.__key, r = t.getIndexWithinParent() + 1);
		}
	}
	e.set(n, r, i);
}
function Mr(e, t) {
	if (I(t)) {
		let n = t.getLastDescendant();
		I(n) || D(n) ? jr(e, n) : jr(e, t);
	} else jr(e, t);
}
var Nr = class e {
	constructor(e) {
		this._cachedNodes = null, this._nodes = e, this.dirty = !1;
	}
	getCachedNodes() {
		return this._cachedNodes;
	}
	setCachedNodes(e) {
		this._cachedNodes = e;
	}
	is(e) {
		if (!Fr(e)) return !1;
		let t = this._nodes, n = e._nodes;
		return t.size === n.size && Array.from(t).every(((e) => n.has(e)));
	}
	isCollapsed() {
		return !1;
	}
	isBackward() {
		return !1;
	}
	getStartEndPoints() {
		return null;
	}
	add(e) {
		this.dirty = !0, this._nodes.add(e), this._cachedNodes = null;
	}
	delete(e) {
		this.dirty = !0, this._nodes.delete(e), this._cachedNodes = null;
	}
	clear() {
		this.dirty = !0, this._nodes.clear(), this._cachedNodes = null;
	}
	has(e) {
		return this._nodes.has(e);
	}
	clone() {
		return new e(new Set(this._nodes));
	}
	extract() {
		return this.getNodes();
	}
	insertRawText(e) {}
	insertText() {}
	insertNodes(e) {
		let t = this.getNodes(), n = t.length, r = t[n - 1], i;
		if (D(r)) i = r.select();
		else {
			let e = r.getIndexWithinParent() + 1;
			i = r.getParentOrThrow().select(e, e);
		}
		i.insertNodes(e);
		for (let e = 0; e < n; e++) t[e].remove();
	}
	getNodes() {
		let e = this._cachedNodes;
		if (e !== null) return e;
		let t = this._nodes, n = [];
		for (let e of t) {
			let t = V(e);
			t !== null && n.push(t);
		}
		return fi() || (this._cachedNodes = n), n;
	}
	getTextContent() {
		let e = this.getNodes(), t = "";
		for (let n = 0; n < e.length; n++) t += e[n].getTextContent();
		return t;
	}
	deleteNodes() {
		let e = this.getNodes();
		if ((k() || Zr()) === this && e[0]) {
			let t = Q(e[0], "next");
			fs(rs(t, t));
		}
		for (let t of e) t.remove();
	}
};
function O(e) {
	return e instanceof Pr;
}
var Pr = class e {
	constructor(e, t, n, r) {
		this.anchor = e, this.focus = t, e._selection = this, t._selection = this, this._cachedNodes = null, this.format = n, this.style = r, this.dirty = !1;
	}
	getCachedNodes() {
		return this._cachedNodes;
	}
	setCachedNodes(e) {
		this._cachedNodes = e;
	}
	is(e) {
		return !!O(e) && this.anchor.is(e.anchor) && this.focus.is(e.focus) && this.format === e.format && this.style === e.style;
	}
	isCollapsed() {
		return this.anchor.is(this.focus);
	}
	getNodes() {
		let e = this._cachedNodes;
		if (e !== null) return e;
		let t = function(e) {
			let t = [], [n, r] = e.getTextSlices();
			n && t.push(n.caret.origin);
			let i = /* @__PURE__ */ new Set(), a = /* @__PURE__ */ new Set();
			for (let n of e) if (Z(n)) {
				let { origin: e } = n;
				t.length === 0 ? i.add(e) : (a.add(e), t.push(e));
			} else {
				let { origin: e } = n;
				I(e) && a.has(e) || t.push(e);
			}
			if (r && t.push(r.caret.origin), Ho(e.focus) && I(e.focus.origin) && e.focus.getNodeAtCaret() === null) for (let n = Yo(e.focus.origin, "previous"); Z(n) && i.has(n.origin) && !n.origin.isEmpty() && n.origin.is(t[t.length - 1]); n = Zo(n)) i.delete(n.origin), t.pop();
			for (; t.length > 1;) {
				let e = t[t.length - 1];
				if (!I(e) || a.has(e) || e.isEmpty() || i.has(e)) break;
				t.pop();
			}
			if (t.length === 0 && e.isCollapsed()) {
				let n = $(e.anchor), r = $(e.anchor.getFlipped()), i = (e) => Bo(e) ? e.origin : e.getNodeAtCaret(), a = i(n) || i(r) || (e.anchor.getNodeAtCaret() ? n.origin : r.origin);
				t.push(a);
			}
			return t;
		}(xs(ms(this), "next"));
		return fi() || (this._cachedNodes = t), t;
	}
	setTextNodeRange(e, t, n, r) {
		this.anchor.set(e.__key, t, "text"), this.focus.set(n.__key, r, "text");
	}
	getTextContent() {
		let e = this.getNodes();
		if (e.length === 0) return "";
		let t = e[0], n = e[e.length - 1], r = this.anchor, i = this.focus, a = r.isBefore(i), [o, s] = Lr(this), c = "", l = !0;
		for (let u = 0; u < e.length; u++) {
			let d = e[u];
			if (I(d) && !d.isInline()) l || (c += "\n"), l = !d.isEmpty();
			else if (l = !1, D(d)) {
				let e = d.getTextContent();
				d === t ? d === n ? r.type === "element" && i.type === "element" && i.offset !== r.offset || (e = o < s ? e.slice(o, s) : e.slice(s, o)) : e = a ? e.slice(o) : e.slice(s) : d === n && (e = a ? e.slice(0, s) : e.slice(0, o)), c += e;
			} else !L(d) && !cr(d) || d === n && this.isCollapsed() || (c += d.getTextContent());
		}
		return c;
	}
	applyDOMRange(e) {
		let t = P(), n = t.getEditorState()._selection, r = Wr(e.startContainer, e.startOffset, e.endContainer, e.endOffset, t, n);
		if (r === null) return;
		let [i, a] = r;
		this.anchor.set(i.key, i.offset, i.type, !0), this.focus.set(a.key, a.offset, a.type, !0), tt(this);
	}
	clone() {
		let t = this.anchor, n = this.focus;
		return new e(Ar(t.key, t.offset, t.type), Ar(n.key, n.offset, n.type), this.format, this.style);
	}
	toggleFormat(e) {
		this.format = ga(this.format, e, null), this.dirty = !0;
	}
	setFormat(e) {
		this.format = e, this.dirty = !0;
	}
	setStyle(e) {
		this.style = e, this.dirty = !0;
	}
	hasFormat(e) {
		let t = S[e];
		return !!(this.format & t);
	}
	insertRawText(e) {
		let t = e.split(/(\r?\n|\t)/), n = [], r = t.length;
		for (let e = 0; e < r; e++) {
			let r = t[e];
			r === "\n" || r === "\r\n" ? n.push(sr()) : r === "	" ? n.push(Dr()) : n.push(E(r));
		}
		this.insertNodes(n);
	}
	insertText(e) {
		let t = this.anchor, n = this.focus, r = this.format, i = this.style, a = t, o = n;
		!this.isCollapsed() && n.isBefore(t) && (a = n, o = t), a.type === "element" && function(e, t, n, r) {
			let i = e.getNode(), a = i.getChildAtIndex(e.offset), o = E();
			if (o.setFormat(n), o.setStyle(r), Ji(a)) a.splice(0, 0, [o]);
			else {
				let e = R(i) ? z().append(o) : o;
				a === null ? i.append(e) : a.insertBefore(e);
			}
			e.is(t) && t.set(o.__key, 0, "text"), e.set(o.__key, 0, "text");
		}(a, o, r, i), o.type === "element" && ds(o, $(us(o, "next")));
		let s = a.offset, c = o.offset, u = this.getNodes(), d = u.length, f = u[0];
		D(f) || l(26);
		let p = f.getTextContent().length, m = f.getParentOrThrow(), h = u[d - 1];
		if (d === 1 && o.type === "element" && (c = p, o.set(a.key, c, "text")), this.isCollapsed() && s === p && (fa(f) || !f.canInsertTextAfter() || !m.canInsertTextAfter() && f.getNextSibling() === null)) {
			let t = f.getNextSibling();
			if (D(t) && t.canInsertTextBefore() && !fa(t) || (t = E(), t.setFormat(r), t.setStyle(i), m.canInsertTextAfter() ? f.insertAfter(t) : m.insertAfter(t)), t.select(0, 0), f = t, e !== "") return void this.insertText(e);
		} else if (this.isCollapsed() && s === 0 && (fa(f) || !f.canInsertTextBefore() || !m.canInsertTextBefore() && f.getPreviousSibling() === null)) {
			let t = f.getPreviousSibling();
			if (D(t) && !fa(t) || (t = E(), t.setFormat(r), m.canInsertTextBefore() ? f.insertBefore(t) : m.insertBefore(t)), t.select(), f = t, e !== "") return void this.insertText(e);
		} else if (f.isSegmented() && s !== p) {
			let e = E(f.getTextContent());
			e.setFormat(r), f.replace(e), f = e;
		} else if (!this.isCollapsed() && e !== "") {
			let t = h.getParent();
			if (!m.canInsertTextBefore() || !m.canInsertTextAfter() || I(t) && (!t.canInsertTextBefore() || !t.canInsertTextAfter())) return this.insertText(""), Ur(this.anchor, this.focus, null), void this.insertText(e);
		}
		if (d === 1) {
			if (da(f)) {
				let t = E(e);
				t.select(), f.replace(t);
				return;
			}
			let t = f.getFormat(), n = f.getStyle();
			if (s !== c || t === r && n === i) {
				if (Or(f)) {
					let t = E(e);
					t.setFormat(r), t.setStyle(i), t.select(), f.replace(t);
					return;
				}
			} else {
				if (f.getTextContent() !== "") {
					let t = E(e);
					if (t.setFormat(r), t.setStyle(i), t.select(), s === 0) f.insertBefore(t, !1);
					else {
						let [e] = f.splitText(s);
						e.insertAfter(t, !1);
					}
					t.isComposing() && this.anchor.type === "text" && (this.anchor.offset -= e.length);
					return;
				}
				f.setFormat(r), f.setStyle(i);
			}
			let a = c - s;
			f = f.spliceText(s, a, e, !0), f.getTextContent() === "" ? f.remove() : this.anchor.type === "text" && (f.isComposing() ? this.anchor.offset -= e.length : (this.format = t, this.style = n));
		} else {
			let t = /* @__PURE__ */ new Set([...f.getParentKeys(), ...h.getParentKeys()]), n = I(f) ? f : f.getParentOrThrow(), r = I(h) ? h : h.getParentOrThrow(), i = h;
			if (!n.is(r) && r.isInline()) do
				i = r, r = r.getParentOrThrow();
			while (r.isInline());
			if (o.type === "text" && (c !== 0 || h.getTextContent() === "") || o.type === "element" && h.getIndexWithinParent() < c) {
				if (D(h) && !da(h) && c !== h.getTextContentSize()) {
					if (h.isSegmented()) {
						let e = E(h.getTextContent());
						h.replace(e), h = e;
					}
					R(o.getNode()) || o.type !== "text" || (h = h.spliceText(0, c, "")), t.add(h.__key);
				} else {
					let e = h.getParentOrThrow();
					e.canBeEmpty() || e.getChildrenSize() !== 1 ? h.remove() : e.remove();
				}
			} else t.add(h.__key);
			let a = r.getChildren(), l = new Set(u), m = n.is(r), g = n.isInline() && f.getNextSibling() === null ? n : f;
			for (let e = a.length - 1; e >= 0; e--) {
				let t = a[e];
				if (t.is(f) || I(t) && t.isParentOf(f)) break;
				t.isAttached() && (!l.has(t) || t.is(i) ? m || g.insertAfter(t, !1) : t.remove());
			}
			if (!m) {
				let e = r, n = null;
				for (; e !== null;) {
					let r = e.getChildren(), i = r.length;
					(i === 0 || r[i - 1].is(n)) && (t.delete(e.__key), n = e), e = e.getParent();
				}
			}
			if (da(f)) {
				if (s === p) f.select();
				else {
					let t = E(e);
					t.select(), f.replace(t);
				}
			} else f = f.spliceText(s, p - s, e, !0), f.getTextContent() === "" ? f.remove() : f.isComposing() && this.anchor.type === "text" && (this.anchor.offset -= e.length);
			for (let e = 1; e < d; e++) {
				let n = u[e], r = n.__key;
				t.has(r) || n.remove();
			}
		}
	}
	removeText() {
		let e = k() === this;
		ps(this, vs(ms(this))), e && k() !== this && U(this);
	}
	formatText(e, t = null) {
		if (this.isCollapsed()) return this.toggleFormat(e), void B(null);
		let n = this.getNodes(), r = [];
		for (let e of n) D(e) && r.push(e);
		let i = (t) => {
			n.forEach(((n) => {
				if (I(n)) {
					let r = n.getFormatFlags(e, t);
					n.setTextFormat(r);
				}
			}));
		}, a = r.length;
		if (a === 0) return this.toggleFormat(e), B(null), void i(t);
		let o = this.anchor, s = this.focus, c = this.isBackward(), l = c ? s : o, u = c ? o : s, d = 0, f = r[0], p = l.type === "element" ? 0 : l.offset;
		if (l.type === "text" && p === f.getTextContentSize() && (d = 1, f = r[1], p = 0), f == null) return;
		let m = f.getFormatFlags(e, t);
		i(m);
		let h = a - 1, g = r[h], _ = u.type === "text" ? u.offset : g.getTextContentSize();
		if (f.is(g)) {
			if (p === _) return;
			if (fa(f) || p === 0 && _ === f.getTextContentSize()) f.setFormat(m);
			else {
				let e = f.splitText(p, _), t = p === 0 ? e[0] : e[1];
				t.setFormat(m), l.type === "text" && l.set(t.__key, 0, "text"), u.type === "text" && u.set(t.__key, _ - p, "text");
			}
			this.format = m;
			return;
		}
		p === 0 || fa(f) || ([, f] = f.splitText(p), p = 0), f.setFormat(m);
		let v = g.getFormatFlags(e, m);
		_ > 0 && (_ === g.getTextContentSize() || fa(g) || ([g] = g.splitText(_)), g.setFormat(v));
		for (let t = d + 1; t < h; t++) {
			let n = r[t], i = n.getFormatFlags(e, v);
			n.setFormat(i);
		}
		l.type === "text" && l.set(f.__key, p, "text"), u.type === "text" && u.set(g.__key, _, "text"), this.format = m | v;
	}
	insertNodes(e) {
		if (e.length === 0) return;
		if (this.isCollapsed() || this.removeText(), this.anchor.key === "root") {
			this.insertParagraph();
			let t = k();
			return O(t) || l(134), t.insertNodes(e);
		}
		let t = (this.isBackward() ? this.focus : this.anchor).getNode(), n = bo(t, X), r = e[e.length - 1];
		if (I(n) && "__language" in n) {
			if ("__language" in e[0]) this.insertText(e[0].getTextContent());
			else {
				let t = oi(this);
				n.splice(t, 0, e), r.selectEnd();
			}
			return;
		}
		if (!e.some(((e) => (I(e) || L(e)) && !e.isInline()))) {
			I(n) || l(211, t.constructor.name, t.getType());
			let i = oi(this);
			n.splice(i, 0, e), r.selectEnd();
			return;
		}
		let i = function(e) {
			let t = z(), n = null;
			for (let r = 0; r < e.length; r++) {
				let i = e[r], a = cr(i);
				if (a || L(i) && i.isInline() || I(i) && i.isInline() || D(i) || i.isParentRequired()) {
					if (n === null && (n = i.createParentElementNode(), t.append(n), a)) continue;
					n !== null && n.append(i);
				} else t.append(i), n = null;
			}
			return t;
		}(e), a = i.getLastDescendant(), o = i.getChildren(), s = !I(n) || !n.isEmpty() ? this.insertParagraph() : null, c = o[o.length - 1], u = o[0];
		var d;
		I(d = u) && X(d) && !d.isEmpty() && I(n) && (!n.isEmpty() || n.canMergeWhenEmpty()) && (I(n) || l(211, t.constructor.name, t.getType()), n.append(...u.getChildren()), u = o[1]), u && (n === null && l(212, t.constructor.name, t.getType()), function(e, t, n) {
			let r = t.getParentOrThrow().getLastChild(), i = t, a = [t];
			for (; i !== r;) i.getNextSibling() || l(140), i = i.getNextSibling(), a.push(i);
			let o = e;
			for (let e of a) o = o.insertAfter(e);
		}(n, u));
		let f = bo(a, X);
		s && I(f) && (s.canMergeWhenEmpty() || X(c)) && (f.append(...s.getChildren()), s.remove()), I(n) && n.isEmpty() && n.remove(), a.selectEnd();
		let p = I(n) ? n.getLastChild() : null;
		cr(p) && f !== n && p.remove();
	}
	insertParagraph() {
		if (this.anchor.key === "root") {
			let e = z();
			return H().splice(this.anchor.offset, 0, [e]), e.select(), e;
		}
		let e = oi(this), t = bo(this.anchor.getNode(), X);
		I(t) || l(213);
		let n = t.getChildAtIndex(e), r = n ? [n, ...n.getNextSiblings()] : [], i = t.insertNewAfter(this, !1);
		return i ? (i.append(...r), i.selectStart(), i) : null;
	}
	insertLineBreak(e) {
		let t = sr();
		if (this.insertNodes([t]), e) {
			let e = t.getParentOrThrow(), n = t.getIndexWithinParent();
			e.select(n, n);
		}
	}
	extract() {
		let e = this.getNodes(), t = e.length, n = t - 1, r = this.anchor, i = this.focus, a = e[0], o = e[n], [s, c] = Lr(this);
		if (t === 0) return [];
		if (t === 1) {
			if (D(a) && !this.isCollapsed()) {
				let e = s > c ? c : s, t = s > c ? s : c, n = a.splitText(e, t), r = e === 0 ? n[0] : n[1];
				return r == null ? [] : [r];
			}
			return [a];
		}
		let l = r.isBefore(i);
		if (D(a)) {
			let t = l ? s : c;
			t === a.getTextContentSize() ? e.shift() : t !== 0 && ([, a] = a.splitText(t), e[0] = a);
		}
		if (D(o)) {
			let t = o.getTextContent().length, r = l ? c : s;
			r === 0 ? e.pop() : r !== t && ([o] = o.splitText(r), e[n] = o);
		}
		return e;
	}
	modify(e, t, n) {
		if (ci(this, e, t, n)) return;
		let r = e === "move", i = P(), a = J(K(i));
		if (!a) return;
		let o = i._blockCursorElement, s = i._rootElement, c = this.focus.getNode();
		if (s === null || o === null || !I(c) || c.isInline() || c.canBeEmpty() || fo(o, i, s), this.dirty) {
			let e = Xa(i, this.anchor.key), t = Xa(i, this.focus.key);
			this.anchor.type === "text" && (e = ha(e)), this.focus.type === "text" && (t = ha(t)), e && t && ni(a, e, this.anchor.offset, t, this.focus.offset);
		}
		if (function(e, t, n, r) {
			e.modify(t, n, r);
		}(a, e, t ? "backward" : "forward", n), a.rangeCount > 0) {
			let e = a.getRangeAt(0), n = this.anchor.getNode(), i = R(n) ? n : ao(n);
			if (this.applyDOMRange(e), this.dirty = !0, !r) {
				let n = this.getNodes(), r = [], o = !1;
				for (let e = 0; e < n.length; e++) {
					let t = n[e];
					no(t, i) ? r.push(t) : o = !0;
				}
				if (o && r.length > 0) {
					if (t) {
						let e = r[0];
						I(e) ? e.selectStart() : e.getParentOrThrow().selectStart();
					} else {
						let e = r[r.length - 1];
						I(e) ? e.selectEnd() : e.getParentOrThrow().selectEnd();
					}
				}
				a.anchorNode === e.startContainer && a.anchorOffset === e.startOffset || function(e) {
					let t = e.focus, n = e.anchor, r = n.key, i = n.offset, a = n.type;
					n.set(t.key, t.offset, t.type, !0), t.set(r, i, a, !0);
				}(this);
			}
		}
		n === "lineboundary" && ci(this, e, t, n, "decorators");
	}
	forwardDeletion(e, t, n) {
		if (!n && (e.type === "element" && I(t) && e.offset === t.getChildrenSize() || e.type === "text" && e.offset === t.getTextContentSize())) {
			let e = t.getParent(), n = t.getNextSibling() || (e === null ? null : e.getNextSibling());
			if (I(n) && n.isShadowRoot()) return !0;
		}
		return !1;
	}
	deleteCharacter(e) {
		let t = this.isCollapsed();
		if (this.isCollapsed()) {
			let t = this.anchor, n = t.getNode();
			if (this.forwardDeletion(t, n, e)) return;
			let r = ts(us(t, e ? "previous" : "next"));
			if (r.getTextSlices().every(((e) => e === null || e.distance === 0))) {
				let e = { type: "initial" };
				for (let t of r.iterNodeCarets("shadowRoot")) if (Z(t)) {
					if (!t.origin.isInline()) {
						if (t.origin.isShadowRoot()) {
							if (e.type === "merge-block") break;
							if (I(r.anchor.origin) && r.anchor.origin.isEmpty()) {
								let e = $(t);
								ps(this, rs(e, e)), r.anchor.origin.remove();
							}
							return;
						}
						e.type !== "merge-next-block" && e.type !== "merge-block" || (e = {
							block: e.block,
							caret: t,
							type: "merge-block"
						});
					}
				} else {
					if (e.type === "merge-block") break;
					if (Ho(t)) {
						if (I(t.origin)) {
							if (t.origin.isInline()) {
								if (!t.origin.isParentOf(r.anchor.origin)) break;
							} else e = {
								block: t.origin,
								type: "merge-next-block"
							};
							continue;
						}
						if (L(t.origin)) {
							if (!t.origin.isIsolated()) {
								if (e.type === "merge-next-block" && (t.origin.isKeyboardSelectable() || !t.origin.isInline()) && I(r.anchor.origin) && r.anchor.origin.isEmpty()) {
									r.anchor.origin.remove();
									let e = Jr();
									e.add(t.origin.getKey()), U(e);
								} else t.origin.remove();
							}
							return;
						}
						break;
					}
				}
				if (e.type === "merge-block") {
					let { caret: t, block: n } = e;
					return ps(this, rs(!t.origin.isEmpty() && n.isEmpty() ? hs(Q(n, t.direction)) : r.anchor, t)), this.removeText();
				}
			}
			let i = this.focus;
			if (this.modify("extend", e, "character"), this.isCollapsed()) {
				if (e && t.offset === 0 && Rr(this, t.getNode())) return;
			} else {
				let r = i.type === "text" ? i.getNode() : null;
				if (n = t.type === "text" ? t.getNode() : null, r !== null && r.isSegmented()) {
					let t = i.offset, a = r.getTextContentSize();
					if (r.is(n) || e && t !== a || !e && t !== 0) return void Br(r, e, t);
				} else if (n !== null && n.isSegmented()) {
					let i = t.offset, a = n.getTextContentSize();
					if (n.is(r) || e && i !== 0 || !e && i !== a) return void Br(n, e, i);
				}
				(function(e, t) {
					let n = e.anchor, r = e.focus, i = n.getNode();
					if (i === r.getNode() && n.type === "text" && r.type === "text") {
						let e = n.offset, a = r.offset, o = e < a, s = o ? e : a, c = o ? a : e, l = c - 1;
						s !== l && (function(e) {
							return !(ka(e) || zr(e));
						})(i.getTextContent().slice(s, c)) && (t ? r.set(r.key, l, r.type) : n.set(n.key, l, n.type));
					}
				})(this, e);
			}
		}
		if (this.removeText(), e && !t && this.isCollapsed() && this.anchor.type === "element" && this.anchor.offset === 0) {
			let e = this.anchor.getNode();
			e.isEmpty() && R(e.getParent()) && e.getPreviousSibling() === null && Rr(this, e);
		}
	}
	deleteLine(e) {
		this.isCollapsed() && this.modify("extend", e, "lineboundary"), this.isCollapsed() ? this.deleteCharacter(e) : this.removeText();
	}
	deleteWord(e) {
		if (this.isCollapsed()) {
			let t = this.anchor, n = t.getNode();
			if (this.forwardDeletion(t, n, e)) return;
			this.modify("extend", e, "word");
		}
		this.removeText();
	}
	isBackward() {
		return this.focus.isBefore(this.anchor);
	}
	getStartEndPoints() {
		return [this.anchor, this.focus];
	}
};
function Fr(e) {
	return e instanceof Nr;
}
function Ir(e) {
	let t = e.offset;
	if (e.type === "text") return t;
	let n = e.getNode();
	return t === n.getChildrenSize() ? n.getTextContent().length : 0;
}
function Lr(e) {
	let t = e.getStartEndPoints();
	if (t === null) return [0, 0];
	let [n, r] = t;
	return n.type === "element" && r.type === "element" && n.key === r.key && n.offset === r.offset ? [0, 0] : [Ir(n), Ir(r)];
}
function Rr(e, t) {
	for (let n = t; n; n = n.getParent()) {
		if (I(n)) {
			if (n.collapseAtStart(e)) return !0;
			if (q(n)) break;
		}
		if (n.getPreviousSibling()) break;
	}
	return !1;
}
var zr = (() => {
	try {
		let e = /* @__PURE__ */ RegExp("\\p{Emoji}", "u"), t = e.test.bind(e);
		if (t("❤️") && t("#️⃣") && t("👍")) return t;
	} catch {}
	return () => !1;
})();
function Br(e, t, n) {
	let r = e, i = r.getTextContent().split(/(?=\s)/g), a = i.length, o = 0, s = 0;
	for (let e = 0; e < a; e++) {
		let r = e === a - 1;
		if (s = o, o += i[e].length, t && o === n || o > n || r) {
			i.splice(e, 1), r && (s = void 0);
			break;
		}
	}
	let c = i.join("").trim();
	c === "" ? r.remove() : (r.setTextContent(c), r.select(s, s));
}
function Vr(e, t, n, r) {
	let i, a = t;
	if (Y(e)) {
		let o = !1, s = e.childNodes, c = s.length, u = r._blockCursorElement;
		a === c && (o = !0, a = c - 1);
		let d = s[a], f = !1;
		if (d === u) d = s[a + 1], f = !0;
		else if (u !== null) {
			let n = u.parentNode;
			e === n && t > Array.prototype.indexOf.call(n.children, u) && a--;
		}
		if (i = Oa(d), D(i)) a = qo(i, o ? "next" : "previous");
		else {
			let s = Oa(e);
			if (s === null) return null;
			if (I(s)) {
				let c = r.getElementByKey(s.getKey());
				c === null && l(214);
				let u = s.getDOMSlot(c);
				[s, a] = u.resolveChildIndex(s, c, e, t), I(s) || l(215), o && a >= s.getChildrenSize() && (a = Math.max(0, s.getChildrenSize() - 1));
				let d = s.getChildAtIndex(a);
				if (I(d) && function(e, t, n) {
					let r = e.getParent();
					return n === null || r === null || !r.canBeEmpty() || r !== n.getNode();
				}(d, 0, n)) {
					let e = o ? d.getLastDescendant() : d.getFirstDescendant();
					e === null ? s = d : (d = e, s = I(d) ? d : d.getParentOrThrow()), a = 0;
				}
				D(d) ? (i = d, s = null, a = qo(d, o ? "next" : "previous")) : d !== s && o && !f && (I(s) || l(216), a = Math.min(s.getChildrenSize(), a + 1));
			} else {
				let n = s.getIndexWithinParent();
				a = t === 0 && L(s) && Oa(e) === s ? n : n + 1, s = s.getParentOrThrow();
			}
			if (I(s)) return Ar(s.__key, a, "element");
		}
	} else i = Oa(e);
	return D(i) ? Ar(i.__key, qo(i, a, "clamp"), "text") : null;
}
function Hr(e, t, n) {
	let r = e.offset, i = e.getNode();
	if (r === 0) {
		let r = i.getPreviousSibling(), a = i.getParent();
		if (t) {
			if ((n || !t) && r === null && I(a) && a.isInline()) {
				let t = a.getPreviousSibling();
				D(t) && e.set(t.__key, t.getTextContent().length, "text");
			}
		} else I(r) && !n && r.isInline() ? e.set(r.__key, r.getChildrenSize(), "element") : D(r) && e.set(r.__key, r.getTextContent().length, "text");
	} else if (r === i.getTextContent().length) {
		let r = i.getNextSibling(), a = i.getParent();
		if (t && I(r) && r.isInline()) e.set(r.__key, 0, "element");
		else if ((n || t) && r === null && I(a) && a.isInline() && !a.canInsertTextAfter()) {
			let t = a.getNextSibling();
			D(t) && e.set(t.__key, 0, "text");
		}
	}
}
function Ur(e, t, n) {
	if (e.type === "text" && t.type === "text") {
		let r = e.isBefore(t), i = e.is(t);
		Hr(e, r, i), Hr(t, !r, i), i && t.set(e.key, e.offset, e.type);
		let a = P();
		if (a.isComposing() && a._compositionKey !== e.key && O(n)) {
			let r = n.anchor, i = n.focus;
			e.set(r.key, r.offset, r.type, !0), t.set(i.key, i.offset, i.type, !0);
		}
	}
}
function Wr(e, t, n, r, i, a) {
	if (e === null || n === null || !sa(i, e, n)) return null;
	let o = Vr(e, t, O(a) ? a.anchor : null, i);
	if (o === null) return null;
	let s = Vr(n, r, O(a) ? a.focus : null, i);
	if (s === null) return null;
	if (o.type === "element" && s.type === "element") {
		let t = Oa(e), r = Oa(n);
		if (L(t) && L(r)) return null;
	}
	return Ur(o, s, a), [o, s];
}
function Gr(e) {
	return I(e) && !e.isInline();
}
function Kr(e, t, n, r, i, a) {
	let o = mi(), s = new Pr(Ar(e, t, i), Ar(n, r, a), 0, "");
	return s.dirty = !0, o._selection = s, s;
}
function qr() {
	return new Pr(Ar("root", 0, "element"), Ar("root", 0, "element"), 0, "");
}
function Jr() {
	return new Nr(/* @__PURE__ */ new Set());
}
function Yr(e, t) {
	return Xr(null, e, t, null);
}
function Xr(e, t, n, r) {
	let i = n._window;
	if (i === null) return null;
	let a = r || i.event, o = a ? a.type : void 0, s = o === "selectionchange", c = !Oe && (s || o === "beforeinput" || o === "compositionstart" || o === "compositionend" || o === "click" && a && a.detail === 3 || o === "drop" || o === void 0), l, u, d, f;
	if (O(e) && !c) return e.clone();
	if (t === null) return null;
	if (l = t.anchorNode, u = t.focusNode, d = t.anchorOffset, f = t.focusOffset, s && O(e) && !sa(n, l, u)) return e.clone();
	let p = Wr(l, d, u, f, n, e);
	if (p === null) return null;
	let [m, h] = p;
	return new Pr(m, h, O(e) ? e.format : 0, O(e) ? e.style : "");
}
function k() {
	return mi()._selection;
}
function Zr() {
	return P()._editorState._selection;
}
function Qr(e, t, n, r = 1) {
	let i = e.anchor, a = e.focus, o = i.getNode(), s = a.getNode();
	if (!t.is(o) && !t.is(s)) return;
	let c = t.__key;
	if (e.isCollapsed()) {
		let t = i.offset;
		if (n <= t && r > 0 || n < t && r < 0) {
			let n = Math.max(0, t + r);
			i.set(c, n, "element"), a.set(c, n, "element"), $r(e);
		}
	} else {
		let o = e.isBackward(), s = o ? a : i, l = s.getNode(), u = o ? i : a, d = u.getNode();
		if (t.is(l)) {
			let e = s.offset;
			(n <= e && r > 0 || n < e && r < 0) && s.set(c, Math.max(0, e + r), "element");
		}
		if (t.is(d)) {
			let e = u.offset;
			(n <= e && r > 0 || n < e && r < 0) && u.set(c, Math.max(0, e + r), "element");
		}
	}
	$r(e);
}
function $r(e) {
	let t = e.anchor, n = t.offset, r = e.focus, i = r.offset, a = t.getNode(), o = r.getNode();
	if (e.isCollapsed()) {
		if (!I(a)) return;
		let e = a.getChildrenSize(), i = n >= e, o = i ? a.getChildAtIndex(e - 1) : a.getChildAtIndex(n);
		if (D(o)) {
			let e = 0;
			i && (e = o.getTextContentSize()), t.set(o.__key, e, "text"), r.set(o.__key, e, "text");
		}
	} else {
		if (I(a)) {
			let e = a.getChildrenSize(), r = n >= e, i = r ? a.getChildAtIndex(e - 1) : a.getChildAtIndex(n);
			if (D(i)) {
				let e = 0;
				r && (e = i.getTextContentSize()), t.set(i.__key, e, "text");
			}
		}
		if (I(o)) {
			let e = o.getChildrenSize(), t = i >= e, n = t ? o.getChildAtIndex(e - 1) : o.getChildAtIndex(i);
			if (D(n)) {
				let e = 0;
				t && (e = n.getTextContentSize()), r.set(n.__key, e, "text");
			}
		}
	}
}
function ei(e, t, n, r, i) {
	let a = null, o = 0, s = null;
	r === null ? i !== null && (a = i.__key, D(i) ? s = "text" : I(i) && (s = "element")) : (a = r.__key, D(r) ? (o = r.getTextContentSize(), s = "text") : I(r) && (o = r.getChildrenSize(), s = "element")), a !== null && s !== null ? e.set(a, o, s) : (o = t.getIndexWithinParent(), o === -1 && (o = n.getChildrenSize()), e.set(n.__key, o, "element"));
}
function ti(e, t, n, r, i) {
	e.type === "text" ? e.set(n, e.offset + (t ? 0 : i), "text") : e.offset > r.getIndexWithinParent() && e.set(e.key, e.offset - 1, "element");
}
function ni(e, t, n, r, i) {
	try {
		e.setBaseAndExtent(t, n, r, i);
	} catch {}
}
function ri(e, t, n, r, i, a, o) {
	let s = r.anchorNode, c = r.focusNode, l = r.anchorOffset, u = r.focusOffset, d = document.activeElement;
	if (i.has("collaboration") && d !== a || d !== null && oa(d)) return;
	if (!O(t)) return void (e !== null && sa(n, s, c) && r.removeAllRanges());
	let f = t.anchor, p = t.focus, m = f.key, h = p.key, g = Xa(n, m), _ = Xa(n, h), v = f.offset, ee = p.offset, y = t.format, te = t.style, b = t.isCollapsed(), ne = g, x = _, re = !1;
	if (f.type === "text") {
		ne = ha(g);
		let e = f.getNode();
		re = e.getFormat() !== y || e.getStyle() !== te;
	} else O(e) && e.anchor.type === "text" && (re = !0);
	var ie, ae, oe, se, ce;
	if (p.type === "text" && (x = ha(_)), ne !== null && x !== null && (b && (e === null || re || O(e) && (e.format !== y || e.style !== te)) && (ie = y, ae = te, oe = v, se = m, ce = performance.now(), Hn = [
		ie,
		ae,
		oe,
		se,
		ce
	]), l !== v || u !== ee || s !== ne || c !== x || r.type === "Range" && b || (d !== null && a.contains(d) || a.focus({ preventScroll: !0 }), f.type === "element"))) {
		if (ni(r, ne, v, x, ee), !i.has("skip-scroll-into-view") && t.isCollapsed() && a !== null && a === document.activeElement) {
			let e = O(t) && t.anchor.type === "element" ? ne.childNodes[v] || null : r.rangeCount > 0 ? r.getRangeAt(0) : null;
			if (e !== null) {
				let t;
				if (e instanceof Text) {
					let n = document.createRange();
					n.selectNode(e), t = n.getBoundingClientRect();
				} else t = e.getBoundingClientRect();
				(function(e, t, n) {
					let r = Qa(n), i = ro(r);
					if (r === null || i === null) return;
					let { top: a, bottom: o } = t, s = 0, c = 0, l = n;
					for (; l !== null;) {
						let t = l === r.body;
						if (t) s = 0, c = K(e).innerHeight;
						else {
							let e = l.getBoundingClientRect();
							s = e.top, c = e.bottom;
						}
						let n = 0;
						if (a < s ? n = -(s - a) : o > c && (n = o - c), n !== 0) {
							if (t) i.scrollBy(0, n);
							else {
								let e = l.scrollTop;
								l.scrollTop += n;
								let t = l.scrollTop - e;
								a -= t, o -= t;
							}
						}
						if (t) break;
						l = Za(l);
					}
				})(n, t, a);
			}
		}
		Fn = !0;
	}
}
function ii(e) {
	let t = k() || Zr();
	t === null && (t = H().selectEnd()), t.insertNodes(e);
}
function ai() {
	let e = k();
	return e === null ? "" : e.getTextContent();
}
function oi(e) {
	let t = e;
	e.isCollapsed() || t.removeText();
	let n = k();
	O(n) && (t = n), O(t) || l(161);
	let r = t.anchor, i = r.getNode(), a = r.offset;
	for (; !X(i);) {
		let e = i;
		if ([i, a] = si(i, a), e.is(i)) break;
	}
	return a;
}
function si(e, t) {
	let n = e.getParent();
	if (!n) {
		let e = z();
		return H().append(e), e.select(), [H(), 0];
	}
	if (D(e)) {
		let r = e.splitText(t);
		if (r.length === 0) return [n, e.getIndexWithinParent()];
		let i = t === 0 ? 0 : 1;
		return [n, r[0].getIndexWithinParent() + i];
	}
	if (!I(e) || t === 0) return [n, e.getIndexWithinParent()];
	let r = e.getChildAtIndex(t);
	if (r) {
		let n = new Pr(Ar(e.__key, t, "element"), Ar(e.__key, t, "element"), 0, ""), i = e.insertNewAfter(n);
		i && i.append(r, ...r.getNextSiblings());
	}
	return [n, e.getIndexWithinParent() + 1];
}
function ci(e, t, n, r, i = "decorators-and-blocks") {
	if (t === "move" && r === "character" && !e.isCollapsed()) {
		let [t, r] = n === e.isBackward() ? [e.focus, e.anchor] : [e.anchor, e.focus];
		return r.set(t.key, t.offset, t.type), !0;
	}
	let a = us(e.focus, n ? "previous" : "next"), o = r === "lineboundary", s = t === "move", c = a, l = i === "decorators-and-blocks";
	if (!ys(c)) {
		for (let e of c) {
			l = !1;
			let { origin: t } = e;
			if (!L(t) || t.isIsolated() || (c = e, !o || !t.isInline())) break;
		}
		if (l) for (let e of ts(a).iterNodeCarets(t === "extend" ? "shadowRoot" : "root")) {
			if (Z(e)) e.origin.isInline() || (c = e);
			else {
				if (I(e.origin)) continue;
				L(e.origin) && !e.origin.isInline() && (c = e);
			}
			break;
		}
	}
	if (c === a) return !1;
	if (s && !o && L(c.origin) && c.origin.isKeyboardSelectable()) {
		let e = Jr();
		return e.add(c.origin.getKey()), U(e), !0;
	}
	return c = $(c), s && ds(e.anchor, c), ds(e.focus, c), l || !o;
}
var A = null, j = null, M = !1, li = !1, ui = 0, di = {
	characterData: !0,
	childList: !0,
	subtree: !0
};
function fi() {
	return M || A !== null && A._readOnly;
}
function N() {
	M && l(13);
}
function pi() {
	ui > 99 && l(14);
}
function mi() {
	return A === null && l(195, hi()), A;
}
function P() {
	return j === null && l(196, hi()), j;
}
function hi() {
	let e = 0, t = /* @__PURE__ */ new Set(), n = Zi.version;
	if (typeof window < "u") for (let r of document.querySelectorAll("[contenteditable]")) {
		let i = ua(r);
		if (ca(i)) e++;
		else if (i) {
			let e = String(i.constructor.version || "<0.17.1");
			e === n && (e += " (separately built, likely a bundler configuration issue)"), t.add(e);
		}
	}
	let r = ` Detected on the page: ${e} compatible editor(s) with version ${n}`;
	return t.size && (r += ` and incompatible editors with versions ${Array.from(t).join(", ")}`), r;
}
function gi() {
	return j;
}
function _i(e, t, n) {
	let r = t.__type, i = na(e, r), a = n.get(r);
	a === void 0 && (a = Array.from(i.transforms), n.set(r, a));
	let o = a.length;
	for (let e = 0; e < o && (a[e](t), t.isAttached()); e++);
}
function vi(e, t) {
	return e !== void 0 && e.__key !== t && e.isAttached();
}
function yi(e, t) {
	if (!t) return;
	let n = e._updateTags, r = t;
	Array.isArray(t) || (r = [t]);
	for (let e of r) n.add(e);
}
function bi(e) {
	return xi(e, P()._nodes);
}
function xi(e, t) {
	let n = e.type, r = t.get(n);
	r === void 0 && l(17, n);
	let i = r.klass;
	e.type !== i.getType() && l(18, i.name);
	let a = i.importJSON(e), o = e.children;
	if (I(a) && Array.isArray(o)) for (let e = 0; e < o.length; e++) {
		let n = xi(o[e], t);
		a.append(n);
	}
	return a;
}
function Si(e, t, n) {
	let r = A, i = M, a = j;
	A = t, M = !0, j = e;
	try {
		return n();
	} finally {
		A = r, M = i, j = a;
	}
}
function Ci(e, t) {
	let n = e._pendingEditorState, r = e._rootElement, i = e._headless || r === null;
	if (n === null) return;
	let a = e._editorState, o = a._selection, s = n._selection, c = e._dirtyType !== ie, l = A, u = M, d = j, f = e._updating, p = e._observer, m = null;
	if (e._pendingEditorState = null, e._editorState = n, !i && c && p !== null) {
		j = e, A = n, M = !1, e._updating = !0;
		try {
			let t = e._dirtyType, r = e._dirtyElements, i = e._dirtyLeaves;
			p.disconnect(), m = Nt(a, n, e, t, r, i);
		} catch (t) {
			if (t instanceof Error && e._onError(t), li) throw t;
			Yi(e, null, r, n), Le(e), e._dirtyType = oe, li = !0, Ci(e, a), li = !1;
			return;
		} finally {
			p.observe(r, di), e._updating = f, A = l, M = u, j = d;
		}
	}
	n._readOnly ||= !0;
	let h = e._dirtyLeaves, g = e._dirtyElements, _ = e._normalizedNodes, v = e._updateTags, ee = e._deferred;
	c && (e._dirtyType = ie, e._cloneNotNeeded.clear(), e._dirtyLeaves = /* @__PURE__ */ new Set(), e._dirtyElements = /* @__PURE__ */ new Map(), e._normalizedNodes = /* @__PURE__ */ new Set(), e._updateTags = /* @__PURE__ */ new Set()), function(e, t) {
		let n = e._decorators, r = e._pendingDecorators || n, i = t._nodeMap, a;
		for (a in r) i.has(a) || (r === n && (r = Ta(e)), delete r[a]);
	}(e, n);
	let y = i ? null : J(K(e));
	if (e._editable && y !== null && (c || s === null || s.dirty) && r !== null && !v.has("skip-dom-selection")) {
		j = e, A = n;
		try {
			if (p !== null && p.disconnect(), c || s === null || s.dirty) {
				let t = e._blockCursorElement;
				t !== null && fo(t, e, r), ri(o, s, e, y, v, r);
			}
			(function(e, t, n) {
				let r = e._blockCursorElement;
				if (O(n) && n.isCollapsed() && n.anchor.type === "element" && t.contains(document.activeElement)) {
					let i = n.anchor, a = i.getNode(), o = i.offset, s = !1, c = null;
					if (o === a.getChildrenSize()) uo(a.getChildAtIndex(o - 1)) && (s = !0);
					else {
						let t = a.getChildAtIndex(o);
						if (t !== null && uo(t)) {
							let n = t.getPreviousSibling();
							(n === null || uo(n)) && (s = !0, c = e.getElementByKey(t.__key));
						}
					}
					if (s) {
						let n = e.getElementByKey(a.__key);
						r === null && (e._blockCursorElement = r = function(e) {
							let t = e.theme, n = document.createElement("div");
							n.contentEditable = "false", n.setAttribute("data-lexical-cursor", "true");
							let r = t.blockCursor;
							return r !== void 0 && (typeof r == "string" && (r = t.blockCursor = te(r)), r !== void 0 && n.classList.add(...r)), n;
						}(e._config)), t.style.caretColor = "transparent", c === null ? n.appendChild(r) : n.insertBefore(r, c);
						return;
					}
				}
				r !== null && fo(r, e, t);
			})(e, r, s);
		} finally {
			p !== null && p.observe(r, di), j = d, A = l;
		}
	}
	m !== null && function(e, t, n, r, i) {
		let a = Array.from(e._listeners.mutation), o = a.length;
		for (let e = 0; e < o; e++) {
			let [o, s] = a[e];
			for (let e of s) {
				let a = t.get(e);
				a !== void 0 && o(a, {
					dirtyLeaves: r,
					prevEditorState: i,
					updateTags: n
				});
			}
		}
	}(e, m, v, h, a), O(s) || s === null || o !== null && o.is(s) || e.dispatchCommand(Ft, void 0);
	let b = e._pendingDecorators;
	b !== null && (e._decorators = b, e._pendingDecorators = null, wi("decorator", e, !0, b)), function(e, t, n) {
		let r = Ea(t), i = Ea(n);
		r !== i && wi("textcontent", e, !0, i);
	}(e, t || a, n), wi("update", e, !0, {
		dirtyElements: g,
		dirtyLeaves: h,
		editorState: n,
		mutatedNodes: m,
		normalizedNodes: _,
		prevEditorState: t || a,
		tags: v
	}), function(e, t) {
		if (e._deferred = [], t.length !== 0) {
			let n = e._updating;
			e._updating = !0;
			try {
				for (let e = 0; e < t.length; e++) t[e]();
			} finally {
				e._updating = n;
			}
		}
	}(e, ee), function(e) {
		let t = e._updates;
		if (t.length !== 0) {
			let n = t.shift();
			if (n) {
				let [t, r] = n;
				Ei(e, t, r);
			}
		}
	}(e);
}
function wi(e, t, n, ...r) {
	let i = t._updating;
	t._updating = n;
	try {
		let n = Array.from(t._listeners[e]);
		for (let e = 0; e < n.length; e++) n[e].apply(null, r);
	} finally {
		t._updating = i;
	}
}
function Ti(e, t) {
	let n = e._updates, r = t || !1;
	for (; n.length !== 0;) {
		let t = n.shift();
		if (t) {
			let [n, i] = t, a = e._pendingEditorState, o;
			i !== void 0 && (o = i.onUpdate, i.skipTransforms && (r = !0), i.discrete && (a === null && l(191), a._flushSync = !0), o && e._deferred.push(o), yi(e, i.tag)), a == null ? Ei(e, n, i) : n();
		}
	}
	return r;
}
function Ei(e, t, n) {
	let r = e._updateTags, i, a = !1, o = !1;
	n !== void 0 && (i = n.onUpdate, yi(e, n.tag), a = n.skipTransforms || !1, o = n.discrete || !1), i && e._deferred.push(i);
	let s = e._editorState, c = e._pendingEditorState, u = !1;
	(c === null || c._readOnly) && (c = e._pendingEditorState = Ni(c || s), u = !0), c._flushSync = o;
	let d = A, f = M, p = j, m = e._updating;
	A = c, M = !1, e._updating = !0, j = e;
	let h = e._headless || e.getRootElement() === null;
	$i(null);
	try {
		u && (h ? s._selection !== null && (c._selection = s._selection.clone()) : c._selection = function(e, t) {
			let n = e.getEditorState()._selection, r = J(K(e));
			return O(n) || n == null ? Xr(n, r, e, t) : n.clone();
		}(e, n && n.event || null));
		let r = e._compositionKey;
		t(), a = Ti(e, a), function(e, t) {
			let n = t.getEditorState()._selection, r = e._selection;
			if (O(r)) {
				let e = r.anchor, t = r.focus, i;
				if (e.type === "text" && (i = e.getNode(), i.selectionTransform(n, r)), t.type === "text") {
					let e = t.getNode();
					i !== e && e.selectionTransform(n, r);
				}
			}
		}(c, e), e._dirtyType !== ie && (a ? function(e, t) {
			let n = t._dirtyLeaves, r = e._nodeMap;
			for (let e of n) {
				let t = r.get(e);
				D(t) && t.isAttached() && t.isSimpleText() && !t.isUnmergeable() && et(t);
			}
		}(c, e) : function(e, t) {
			let n = t._dirtyLeaves, r = t._dirtyElements, i = e._nodeMap, a = xa(), o = /* @__PURE__ */ new Map(), s = n, c = s.size, l = r, u = l.size;
			for (; c > 0 || u > 0;) {
				if (c > 0) {
					t._dirtyLeaves = /* @__PURE__ */ new Set();
					for (let e of s) {
						let r = i.get(e);
						D(r) && r.isAttached() && r.isSimpleText() && !r.isUnmergeable() && et(r), r !== void 0 && vi(r, a) && _i(t, r, o), n.add(e);
					}
					if (s = t._dirtyLeaves, c = s.size, c > 0) {
						ui++;
						continue;
					}
				}
				t._dirtyLeaves = /* @__PURE__ */ new Set(), t._dirtyElements = /* @__PURE__ */ new Map(), l.delete("root") && l.set("root", !0);
				for (let e of l) {
					let n = e[0], s = e[1];
					if (r.set(n, s), !s) continue;
					let c = i.get(n);
					c !== void 0 && vi(c, a) && _i(t, c, o);
				}
				s = t._dirtyLeaves, c = s.size, l = t._dirtyElements, u = l.size, ui++;
			}
			t._dirtyLeaves = n, t._dirtyElements = r;
		}(c, e), Ti(e), function(e, t, n, r) {
			let i = e._nodeMap, a = t._nodeMap, o = [];
			for (let [e] of r) {
				let t = a.get(e);
				t !== void 0 && (t.isAttached() || (I(t) && Ee(t, e, i, a, o, r), i.has(e) || r.delete(e), o.push(e)));
			}
			for (let e of o) a.delete(e);
			for (let e of n) {
				let t = a.get(e);
				t === void 0 || t.isAttached() || (i.has(e) || n.delete(e), a.delete(e));
			}
		}(s, c, e._dirtyLeaves, e._dirtyElements)), r !== e._compositionKey && (c._flushSync = !0);
		let i = c._selection;
		if (O(i)) {
			let e = c._nodeMap, t = i.anchor.key, n = i.focus.key;
			e.get(t) !== void 0 && e.get(n) !== void 0 || l(19);
		} else Fr(i) && i._nodes.size === 0 && (c._selection = null);
	} catch (t) {
		t instanceof Error && e._onError(t), e._pendingEditorState = s, e._dirtyType = oe, e._cloneNotNeeded.clear(), e._dirtyLeaves = /* @__PURE__ */ new Set(), e._dirtyElements.clear(), Ci(e);
		return;
	} finally {
		A = d, M = f, j = p, e._updating = m, ui = 0;
	}
	e._dirtyType !== ie || e._deferred.length > 0 || function(e, t) {
		let n = t.getEditorState()._selection, r = e._selection;
		if (r !== null) {
			if (r.dirty || !r.is(n)) return !0;
		} else if (n !== null) return !0;
		return !1;
	}(c, e) ? c._flushSync ? (c._flushSync = !1, Ci(e)) : u && ia((() => {
		Ci(e);
	})) : (c._flushSync = !1, u && (r.clear(), e._deferred = [], e._pendingEditorState = null));
}
function F(e, t, n) {
	j === e && n === void 0 ? t() : Ei(e, t, n);
}
var Di = class e {
	constructor(e, t, n) {
		this.element = e, this.before = t || null, this.after = n || null;
	}
	withBefore(t) {
		return new e(this.element, t, this.after);
	}
	withAfter(t) {
		return new e(this.element, this.before, t);
	}
	withElement(t) {
		return this.element === t ? this : new e(t, this.before, this.after);
	}
	insertChild(e) {
		let t = this.before || this.getManagedLineBreak();
		return t !== null && t.parentElement !== this.element && l(222), this.element.insertBefore(e, t), this;
	}
	removeChild(e) {
		return e.parentElement !== this.element && l(223), this.element.removeChild(e), this;
	}
	replaceChild(e, t) {
		return t.parentElement !== this.element && l(224), this.element.replaceChild(e, t), this;
	}
	getFirstChild() {
		let e = this.after ? this.after.nextSibling : this.element.firstChild;
		return e === this.before || e === this.getManagedLineBreak() ? null : e;
	}
	getManagedLineBreak() {
		return this.element.__lexicalLineBreak || null;
	}
	setManagedLineBreak(e) {
		if (e === null) this.removeManagedLineBreak();
		else {
			let t = e === "decorator" && (g || h);
			this.insertManagedLineBreak(t);
		}
	}
	removeManagedLineBreak() {
		let e = this.getManagedLineBreak();
		if (e) {
			let t = this.element, n = e.nodeName === "IMG" ? e.nextSibling : null;
			n && t.removeChild(n), t.removeChild(e), t.__lexicalLineBreak = void 0;
		}
	}
	insertManagedLineBreak(e) {
		let t = this.getManagedLineBreak();
		if (t) {
			if (e === (t.nodeName === "IMG")) return;
			this.removeManagedLineBreak();
		}
		let n = this.element, r = this.before, i = document.createElement("br");
		if (n.insertBefore(i, r), e) {
			let e = document.createElement("img");
			e.setAttribute("data-lexical-linebreak", "true"), e.style.cssText = "display: inline !important; border: 0px !important; margin: 0px !important;", e.alt = "", n.insertBefore(e, i), n.__lexicalLineBreak = e;
		} else n.__lexicalLineBreak = i;
	}
	getFirstChildOffset() {
		let e = 0;
		for (let t = this.after; t !== null; t = t.previousSibling) e++;
		return e;
	}
	resolveChildIndex(e, t, n, r) {
		if (n === this.element) {
			let t = this.getFirstChildOffset();
			return [e, Math.min(t + e.getChildrenSize(), Math.max(t, r))];
		}
		let i = Oi(t, n);
		i.push(r);
		let a = Oi(t, this.element), o = e.getIndexWithinParent();
		for (let e = 0; e < a.length; e++) {
			let t = i[e], n = a[e];
			if (t === void 0 || t < n) break;
			if (t > n) {
				o += 1;
				break;
			}
		}
		return [e.getParentOrThrow(), o];
	}
};
function Oi(e, t) {
	let n = [], r = t;
	for (; r !== e && r !== null; r = r.parentNode) {
		let e = 0;
		for (let t = r.previousSibling; t !== null; t = t.previousSibling) e++;
		n.push(e);
	}
	return r !== e && l(225), n.reverse();
}
var ki = class extends ir {
	constructor(e) {
		super(e), this.__first = null, this.__last = null, this.__size = 0, this.__format = 0, this.__style = "", this.__indent = 0, this.__dir = null, this.__textFormat = 0, this.__textStyle = "";
	}
	afterCloneFrom(e) {
		super.afterCloneFrom(e), this.__key === e.__key && (this.__first = e.__first, this.__last = e.__last, this.__size = e.__size), this.__indent = e.__indent, this.__format = e.__format, this.__style = e.__style, this.__dir = e.__dir, this.__textFormat = e.__textFormat, this.__textStyle = e.__textStyle;
	}
	getFormat() {
		return this.getLatest().__format;
	}
	getFormatType() {
		return Se[this.getFormat()] || "";
	}
	getStyle() {
		return this.getLatest().__style;
	}
	getIndent() {
		return this.getLatest().__indent;
	}
	getChildren() {
		let e = [], t = this.getFirstChild();
		for (; t !== null;) e.push(t), t = t.getNextSibling();
		return e;
	}
	getChildrenKeys() {
		let e = [], t = this.getFirstChild();
		for (; t !== null;) e.push(t.__key), t = t.getNextSibling();
		return e;
	}
	getChildrenSize() {
		return this.getLatest().__size;
	}
	isEmpty() {
		return this.getChildrenSize() === 0;
	}
	isDirty() {
		let e = P()._dirtyElements;
		return e !== null && e.has(this.__key);
	}
	isLastChild() {
		let e = this.getLatest(), t = this.getParentOrThrow().getLastChild();
		return t !== null && t.is(e);
	}
	getAllTextNodes() {
		let e = [], t = this.getFirstChild();
		for (; t !== null;) {
			if (D(t) && e.push(t), I(t)) {
				let n = t.getAllTextNodes();
				e.push(...n);
			}
			t = t.getNextSibling();
		}
		return e;
	}
	getFirstDescendant() {
		let e = this.getFirstChild();
		for (; I(e);) {
			let t = e.getFirstChild();
			if (t === null) break;
			e = t;
		}
		return e;
	}
	getLastDescendant() {
		let e = this.getLastChild();
		for (; I(e);) {
			let t = e.getLastChild();
			if (t === null) break;
			e = t;
		}
		return e;
	}
	getDescendantByIndex(e) {
		let t = this.getChildren(), n = t.length;
		if (e >= n) {
			let e = t[n - 1];
			return I(e) && e.getLastDescendant() || e || null;
		}
		let r = t[e];
		return I(r) && r.getFirstDescendant() || r || null;
	}
	getFirstChild() {
		let e = this.getLatest().__first;
		return e === null ? null : V(e);
	}
	getFirstChildOrThrow() {
		let e = this.getFirstChild();
		return e === null && l(45, this.__key), e;
	}
	getLastChild() {
		let e = this.getLatest().__last;
		return e === null ? null : V(e);
	}
	getLastChildOrThrow() {
		let e = this.getLastChild();
		return e === null && l(96, this.__key), e;
	}
	getChildAtIndex(e) {
		let t = this.getChildrenSize(), n, r;
		if (e < t / 2) {
			for (n = this.getFirstChild(), r = 0; n !== null && r <= e;) {
				if (r === e) return n;
				n = n.getNextSibling(), r++;
			}
			return null;
		}
		for (n = this.getLastChild(), r = t - 1; n !== null && r >= e;) {
			if (r === e) return n;
			n = n.getPreviousSibling(), r--;
		}
		return null;
	}
	getTextContent() {
		let e = "", t = this.getChildren(), n = t.length;
		for (let r = 0; r < n; r++) {
			let i = t[r];
			e += i.getTextContent(), I(i) && r !== n - 1 && !i.isInline() && (e += ve);
		}
		return e;
	}
	getTextContentSize() {
		let e = 0, t = this.getChildren(), n = t.length;
		for (let r = 0; r < n; r++) {
			let i = t[r];
			e += i.getTextContentSize(), I(i) && r !== n - 1 && !i.isInline() && (e += 2);
		}
		return e;
	}
	getDirection() {
		return this.getLatest().__dir;
	}
	getTextFormat() {
		return this.getLatest().__textFormat;
	}
	hasFormat(e) {
		if (e !== "") {
			let t = xe[e];
			return !!(this.getFormat() & t);
		}
		return !1;
	}
	hasTextFormat(e) {
		let t = S[e];
		return !!(this.getTextFormat() & t);
	}
	getFormatFlags(e, t) {
		return ga(this.getLatest().__textFormat, e, t);
	}
	getTextStyle() {
		return this.getLatest().__textStyle;
	}
	select(e, t) {
		N();
		let n = k(), r = e, i = t, a = this.getChildrenSize();
		if (!this.canBeEmpty()) {
			if (e === 0 && t === 0) {
				let e = this.getFirstChild();
				if (D(e) || I(e)) return e.select(0, 0);
			} else if (!(e !== void 0 && e !== a || t !== void 0 && t !== a)) {
				let e = this.getLastChild();
				if (D(e) || I(e)) return e.select();
			}
		}
		r === void 0 && (r = a), i === void 0 && (i = a);
		let o = this.__key;
		return O(n) ? (n.anchor.set(o, r, "element"), n.focus.set(o, i, "element"), n.dirty = !0, n) : Kr(o, r, o, i, "element", "element");
	}
	selectStart() {
		let e = this.getFirstDescendant();
		return e ? e.selectStart() : this.select();
	}
	selectEnd() {
		let e = this.getLastDescendant();
		return e ? e.selectEnd() : this.select();
	}
	clear() {
		let e = this.getWritable();
		return this.getChildren().forEach(((e) => e.remove())), e;
	}
	append(...e) {
		return this.splice(this.getChildrenSize(), 0, e);
	}
	setDirection(e) {
		let t = this.getWritable();
		return t.__dir = e, t;
	}
	setFormat(e) {
		return this.getWritable().__format = e === "" ? 0 : xe[e], this;
	}
	setStyle(e) {
		return this.getWritable().__style = e || "", this;
	}
	setTextFormat(e) {
		let t = this.getWritable();
		return t.__textFormat = e, t;
	}
	setTextStyle(e) {
		let t = this.getWritable();
		return t.__textStyle = e, t;
	}
	setIndent(e) {
		return this.getWritable().__indent = e, this;
	}
	splice(e, t, n) {
		let r = n.length, i = this.getChildrenSize(), a = this.getWritable();
		e + t <= i || l(226, String(e), String(t), String(i));
		let o = a.__key, s = [], c = [], u = this.getChildAtIndex(e + t), d = null, f = i - t + r;
		if (e !== 0) {
			if (e === i) d = this.getLastChild();
			else {
				let t = this.getChildAtIndex(e);
				t !== null && (d = t.getPreviousSibling());
			}
		}
		if (t > 0) {
			let e = d === null ? this.getFirstChild() : d.getNextSibling();
			for (let n = 0; n < t; n++) {
				e === null && l(100);
				let t = e.getNextSibling(), n = e.__key;
				ya(e.getWritable()), c.push(n), e = t;
			}
		}
		let p = d;
		for (let e = 0; e < r; e++) {
			let t = n[e];
			p !== null && t.is(p) && (d = p = p.getPreviousSibling());
			let r = t.getWritable();
			r.__parent === o && f--, ya(r);
			let i = t.__key;
			if (p === null) a.__first = i, r.__prev = null;
			else {
				let e = p.getWritable();
				e.__next = i, r.__prev = e.__key;
			}
			t.__key === o && l(76), r.__parent = o, s.push(i), p = t;
		}
		if (e + t === i) p !== null && (p.getWritable().__next = null, a.__last = p.__key);
		else if (u !== null) {
			let e = u.getWritable();
			if (p !== null) {
				let t = p.getWritable();
				e.__prev = p.__key, t.__next = u.__key;
			} else e.__prev = null;
		}
		if (a.__size = f, c.length) {
			let e = k();
			if (O(e)) {
				let t = new Set(c), n = new Set(s), { anchor: r, focus: i } = e;
				Ai(r, t, n) && ei(r, r.getNode(), this, d, u), Ai(i, t, n) && ei(i, i.getNode(), this, d, u), f !== 0 || this.canBeEmpty() || q(this) || this.remove();
			}
		}
		return a;
	}
	getDOMSlot(e) {
		return new Di(e);
	}
	exportDOM(e) {
		let { element: t } = super.exportDOM(e);
		if (Y(t)) {
			let e = this.getIndent();
			e > 0 && (t.style.paddingInlineStart = 40 * e + "px");
			let n = this.getDirection();
			n && (t.dir = n);
		}
		return { element: t };
	}
	exportJSON() {
		let e = {
			children: [],
			direction: this.getDirection(),
			format: this.getFormatType(),
			indent: this.getIndent(),
			...super.exportJSON()
		}, t = this.getTextFormat(), n = this.getTextStyle();
		return t !== 0 && (e.textFormat = t), n !== "" && (e.textStyle = n), e;
	}
	updateFromJSON(e) {
		return super.updateFromJSON(e).setFormat(e.format).setIndent(e.indent).setDirection(e.direction).setTextFormat(e.textFormat || 0).setTextStyle(e.textStyle || "");
	}
	insertNewAfter(e, t) {
		return null;
	}
	canIndent() {
		return !0;
	}
	collapseAtStart(e) {
		return !1;
	}
	excludeFromCopy(e) {
		return !1;
	}
	canReplaceWith(e) {
		return !0;
	}
	canInsertAfter(e) {
		return !0;
	}
	canBeEmpty() {
		return !0;
	}
	canInsertTextBefore() {
		return !0;
	}
	canInsertTextAfter() {
		return !0;
	}
	isInline() {
		return !1;
	}
	isShadowRoot() {
		return !1;
	}
	canMergeWith(e) {
		return !1;
	}
	extractWithChild(e, t, n) {
		return !1;
	}
	canMergeWhenEmpty() {
		return !1;
	}
	reconcileObservedMutation(e, t) {
		let n = this.getDOMSlot(e), r = n.getFirstChild();
		for (let e = this.getFirstChild(); e; e = e.getNextSibling()) {
			let i = t.getElementByKey(e.getKey());
			i !== null && (r == null ? (n.insertChild(i), r = i) : r !== i && n.replaceChild(i, r), r = r.nextSibling);
		}
	}
};
function I(e) {
	return e instanceof ki;
}
function Ai(e, t, n) {
	let r = e.getNode();
	for (; r;) {
		let e = r.__key;
		if (t.has(e) && !n.has(e)) return !0;
		r = r.getParent();
	}
	return !1;
}
var ji = class extends ir {
	decorate(e, t) {
		l(47);
	}
	isIsolated() {
		return !1;
	}
	isInline() {
		return !0;
	}
	isKeyboardSelectable() {
		return !0;
	}
};
function L(e) {
	return e instanceof ji;
}
var Mi = class e extends ki {
	static getType() {
		return "root";
	}
	static clone() {
		return new e();
	}
	constructor() {
		super("root"), this.__cachedText = null;
	}
	getTopLevelElementOrThrow() {
		l(51);
	}
	getTextContent() {
		let e = this.__cachedText;
		return !fi() && P()._dirtyType !== ie || e === null ? super.getTextContent() : e;
	}
	remove() {
		l(52);
	}
	replace(e) {
		l(53);
	}
	insertBefore(e) {
		l(54);
	}
	insertAfter(e) {
		l(55);
	}
	updateDOM(e, t) {
		return !1;
	}
	splice(e, t, n) {
		for (let e of n) I(e) || L(e) || l(282);
		return super.splice(e, t, n);
	}
	static importJSON(e) {
		return H().updateFromJSON(e);
	}
	collapseAtStart() {
		return !0;
	}
};
function R(e) {
	return e instanceof Mi;
}
function Ni(e) {
	return new Ii(new Map(e._nodeMap));
}
function Pi() {
	return new Ii(/* @__PURE__ */ new Map([["root", new Mi()]]));
}
function Fi(e) {
	let t = e.exportJSON(), n = e.constructor;
	if (t.type !== n.getType() && l(130, n.name), I(e)) {
		let r = t.children;
		Array.isArray(r) || l(59, n.name);
		let i = e.getChildren();
		for (let e = 0; e < i.length; e++) {
			let t = Fi(i[e]);
			r.push(t);
		}
	}
	return t;
}
var Ii = class e {
	constructor(e, t) {
		this._nodeMap = e, this._selection = t || null, this._flushSync = !1, this._readOnly = !1;
	}
	isEmpty() {
		return this._nodeMap.size === 1 && this._selection === null;
	}
	read(e, t) {
		return Si(t && t.editor || null, this, e);
	}
	clone(t) {
		let n = new e(this._nodeMap, t === void 0 ? this._selection : t);
		return n._readOnly = !0, n;
	}
	toJSON() {
		return Si(null, this, (() => ({ root: Fi(H()) })));
	}
}, Li = "historic", Ri = "history-push", zi = "history-merge", Bi = "paste", Vi = "collaboration", Hi = "skip-collab", Ui = "skip-scroll-into-view", Wi = "skip-dom-selection", Gi = class extends ki {
	static getType() {
		return "artificial";
	}
	createDOM(e) {
		return document.createElement("div");
	}
}, Ki = class e extends ki {
	static getType() {
		return "paragraph";
	}
	static clone(t) {
		return new e(t.__key);
	}
	createDOM(e) {
		let t = document.createElement("p"), n = Ua(e.theme, "paragraph");
		return n !== void 0 && t.classList.add(...n), t;
	}
	updateDOM(e, t, n) {
		return !1;
	}
	static importDOM() {
		return { p: (e) => ({
			conversion: qi,
			priority: 0
		}) };
	}
	exportDOM(e) {
		let { element: t } = super.exportDOM(e);
		if (Y(t)) {
			this.isEmpty() && t.append(document.createElement("br"));
			let e = this.getFormatType();
			e && (t.style.textAlign = e);
		}
		return { element: t };
	}
	static importJSON(e) {
		return z().updateFromJSON(e);
	}
	exportJSON() {
		return {
			...super.exportJSON(),
			textFormat: this.getTextFormat(),
			textStyle: this.getTextStyle()
		};
	}
	insertNewAfter(e, t) {
		let n = z();
		n.setTextFormat(e.format), n.setTextStyle(e.style);
		let r = this.getDirection();
		return n.setDirection(r), n.setFormat(this.getFormatType()), n.setStyle(this.getStyle()), this.insertAfter(n, t), n;
	}
	collapseAtStart() {
		let e = this.getChildren();
		if (e.length === 0 || D(e[0]) && e[0].getTextContent().trim() === "") {
			if (this.getNextSibling() !== null) return this.selectNext(), this.remove(), !0;
			if (this.getPreviousSibling() !== null) return this.selectPrevious(), this.remove(), !0;
		}
		return !1;
	}
};
function qi(e) {
	let t = z();
	return e.style && (t.setFormat(e.style.textAlign), Eo(e, t)), { node: t };
}
function z() {
	return so(new Ki());
}
function Ji(e) {
	return e instanceof Ki;
}
function Yi(e, t, n, r) {
	let i = e._keyToDOMMap;
	i.clear(), e._editorState = Pi(), e._pendingEditorState = r, e._compositionKey = null, e._dirtyType = ie, e._cloneNotNeeded.clear(), e._dirtyLeaves = /* @__PURE__ */ new Set(), e._dirtyElements.clear(), e._normalizedNodes = /* @__PURE__ */ new Set(), e._updateTags = /* @__PURE__ */ new Set(), e._updates = [], e._blockCursorElement = null;
	let a = e._observer;
	a !== null && (a.disconnect(), e._observer = null), t !== null && (t.textContent = ""), n !== null && (n.textContent = "", i.set("root", n));
}
function Xi(e) {
	let t = e || {}, n = gi(), r = t.theme || {}, i = e === void 0 ? n : t.parentEditor || null, a = t.disableEvents || !1, o = Pi(), s = t.namespace || (i === null ? ja() : i._config.namespace), c = t.editorState, l = [
		Mi,
		gr,
		ar,
		Er,
		Ki,
		Gi,
		...t.nodes || []
	], { onError: u, html: d } = t, f = t.editable === void 0 || t.editable, p;
	if (e === void 0 && n !== null) p = n._nodes;
	else {
		p = /* @__PURE__ */ new Map();
		for (let e = 0; e < l.length; e++) {
			let t = l[e], n = null, r = null;
			if (typeof t != "function") {
				let e = t;
				t = e.replace, n = e.with, r = e.withKlass || null;
			}
			let { ownNodeConfig: i } = Ao(t), a = t.getType(), o = t.transform(), s = /* @__PURE__ */ new Set();
			i && i.$transform && s.add(i.$transform), o !== null && s.add(o), p.set(a, {
				exportDOM: d && d.export ? d.export.get(t) : void 0,
				klass: t,
				replace: n,
				replaceWithKlass: r,
				sharedNodeState: Ue(l[e]),
				transforms: s
			});
		}
	}
	let m = new Zi(o, i, p, {
		disableEvents: a,
		namespace: s,
		theme: r
	}, u || console.error, function(e, t) {
		let n = /* @__PURE__ */ new Map(), r = /* @__PURE__ */ new Set(), i = (e) => {
			Object.keys(e).forEach(((t) => {
				let r = n.get(t);
				r === void 0 && (r = [], n.set(t, r)), r.push(e[t]);
			}));
		};
		return e.forEach(((e) => {
			let t = e.klass.importDOM;
			if (t == null || r.has(t)) return;
			r.add(t);
			let n = t.call(e.klass);
			n !== null && i(n);
		})), t && i(t), n;
	}(p, d ? d.import : void 0), f, e);
	return c !== void 0 && (m._pendingEditorState = c, m._dirtyType = oe), m;
}
var Zi = class {
	constructor(e, t, n, r, i, a, o, s) {
		this._createEditorArgs = s, this._parentEditor = t, this._rootElement = null, this._editorState = e, this._pendingEditorState = null, this._compositionKey = null, this._deferred = [], this._keyToDOMMap = /* @__PURE__ */ new Map(), this._updates = [], this._updating = !1, this._listeners = {
			decorator: /* @__PURE__ */ new Set(),
			editable: /* @__PURE__ */ new Set(),
			mutation: /* @__PURE__ */ new Map(),
			root: /* @__PURE__ */ new Set(),
			textcontent: /* @__PURE__ */ new Set(),
			update: /* @__PURE__ */ new Set()
		}, this._commands = /* @__PURE__ */ new Map(), this._config = r, this._nodes = n, this._decorators = {}, this._pendingDecorators = null, this._dirtyType = ie, this._cloneNotNeeded = /* @__PURE__ */ new Set(), this._dirtyLeaves = /* @__PURE__ */ new Set(), this._dirtyElements = /* @__PURE__ */ new Map(), this._normalizedNodes = /* @__PURE__ */ new Set(), this._updateTags = /* @__PURE__ */ new Set(), this._observer = null, this._key = ja(), this._onError = i, this._htmlConversions = a, this._editable = o, this._headless = t !== null && t._headless, this._window = null, this._blockCursorElement = null;
	}
	isComposing() {
		return this._compositionKey != null;
	}
	registerUpdateListener(e) {
		let t = this._listeners.update;
		return t.add(e), () => {
			t.delete(e);
		};
	}
	registerEditableListener(e) {
		let t = this._listeners.editable;
		return t.add(e), () => {
			t.delete(e);
		};
	}
	registerDecoratorListener(e) {
		let t = this._listeners.decorator;
		return t.add(e), () => {
			t.delete(e);
		};
	}
	registerTextContentListener(e) {
		let t = this._listeners.textcontent;
		return t.add(e), () => {
			t.delete(e);
		};
	}
	registerRootListener(e) {
		let t = this._listeners.root;
		return e(this._rootElement, null), t.add(e), () => {
			e(null, this._rootElement), t.delete(e);
		};
	}
	registerCommand(e, t, n) {
		n === void 0 && l(35);
		let r = this._commands;
		r.has(e) || r.set(e, [
			/* @__PURE__ */ new Set(),
			/* @__PURE__ */ new Set(),
			/* @__PURE__ */ new Set(),
			/* @__PURE__ */ new Set(),
			/* @__PURE__ */ new Set()
		]);
		let i = r.get(e);
		i === void 0 && l(36, String(e));
		let a = i[n];
		return a.add(t), () => {
			a.delete(t), i.every(((e) => e.size === 0)) && r.delete(e);
		};
	}
	registerMutationListener(e, t, n) {
		let r = this.resolveRegisteredNodeAfterReplacements(this.getRegisteredNode(e)).klass, i = this._listeners.mutation, a = i.get(t);
		a === void 0 && (a = /* @__PURE__ */ new Set(), i.set(t, a)), a.add(r);
		let o = n && n.skipInitialization;
		return o !== void 0 && o || this.initializeMutationListener(t, r), () => {
			a.delete(r), a.size === 0 && i.delete(t);
		};
	}
	getRegisteredNode(e) {
		let t = this._nodes.get(e.getType());
		return t === void 0 && l(37, e.name), t;
	}
	resolveRegisteredNodeAfterReplacements(e) {
		for (; e.replaceWithKlass;) e = this.getRegisteredNode(e.replaceWithKlass);
		return e;
	}
	initializeMutationListener(e, t) {
		let n = this._editorState, r = wo(n).get(t.getType());
		if (!r) return;
		let i = /* @__PURE__ */ new Map();
		for (let e of r.keys()) i.set(e, "created");
		i.size > 0 && e(i, {
			dirtyLeaves: /* @__PURE__ */ new Set(),
			prevEditorState: n,
			updateTags: /* @__PURE__ */ new Set(["registerMutationListener"])
		});
	}
	registerNodeTransformToKlass(e, t) {
		let n = this.getRegisteredNode(e);
		return n.transforms.add(t), n;
	}
	registerNodeTransform(e, t) {
		let n = this.registerNodeTransformToKlass(e, t), r = [n], i = n.replaceWithKlass;
		if (i != null) {
			let e = this.registerNodeTransformToKlass(i, t);
			r.push(e);
		}
		return function(e, t) {
			let n = wo(e.getEditorState()), r = [];
			for (let e of t) {
				let t = n.get(e);
				t && r.push(t);
			}
			r.length !== 0 && e.update((() => {
				for (let e of r) for (let t of e.keys()) {
					let e = V(t);
					e && e.markDirty();
				}
			}), e._pendingEditorState === null ? { tag: zi } : void 0);
		}(this, r.map(((e) => e.klass.getType()))), () => {
			r.forEach(((e) => e.transforms.delete(t)));
		};
	}
	hasNode(e) {
		return this._nodes.has(e.getType());
	}
	hasNodes(e) {
		return e.every(this.hasNode.bind(this));
	}
	dispatchCommand(e, t) {
		return G(this, e, t);
	}
	getDecorators() {
		return this._decorators;
	}
	getRootElement() {
		return this._rootElement;
	}
	getKey() {
		return this._key;
	}
	setRootElement(e) {
		let t = this._rootElement;
		if (e !== t) {
			let n = Ua(this._config.theme, "root"), r = this._pendingEditorState || this._editorState;
			if (this._rootElement = e, Yi(this, t, e, r), t !== null && (this._config.disableEvents || tr(t), n != null && t.classList.remove(...n)), e !== null) {
				let t = ro(e), r = e.style;
				r.userSelect = "text", r.whiteSpace = "pre-wrap", r.wordBreak = "break-word", e.setAttribute("data-lexical-editor", "true"), this._window = t, this._dirtyType = oe, Le(this), this._updateTags.add(zi), Ci(this), this._config.disableEvents || function(e, t) {
					let n = e.ownerDocument, r = Pn.get(n);
					(r === void 0 || r < 1) && n.addEventListener("selectionchange", Qn), Pn.set(n, (r || 0) + 1), e.__lexicalEditor = t;
					let i = Xn(e);
					for (let n = 0; n < kn.length; n++) {
						let [r, a] = kn[n], o = typeof a == "function" ? (e) => {
							er(e) || ($n(e), (t.isEditable() || r === "click") && a(e, t));
						} : (e) => {
							if (er(e)) return;
							$n(e);
							let n = t.isEditable();
							switch (r) {
								case "cut": return n && G(t, vn, e);
								case "copy": return G(t, _n, e);
								case "paste": return n && G(t, Ht, e);
								case "dragstart": return n && G(t, mn, e);
								case "dragover": return n && G(t, hn, e);
								case "dragend": return n && G(t, gn, e);
								case "focus": return n && G(t, wn, e);
								case "blur": return n && G(t, Tn, e);
								case "drop": return n && G(t, fn, e);
							}
						};
						e.addEventListener(r, o), i.push((() => {
							e.removeEventListener(r, o);
						}));
					}
				}(e, this), n != null && e.classList.add(...n);
			} else this._window = null, this._updateTags.add(zi), Ci(this);
			wi("root", this, !1, e, t);
		}
	}
	getElementByKey(e) {
		return this._keyToDOMMap.get(e) || null;
	}
	getEditorState() {
		return this._editorState;
	}
	setEditorState(e, t) {
		e.isEmpty() && l(38);
		let n = e;
		n._readOnly && (n = Ni(e), n._selection = e._selection ? e._selection.clone() : null), Ie(this);
		let r = this._pendingEditorState, i = this._updateTags, a = t === void 0 ? null : t.tag;
		r === null || r.isEmpty() || (a != null && i.add(a), Ci(this)), this._pendingEditorState = n, this._dirtyType = oe, this._dirtyElements.set("root", !1), this._compositionKey = null, a != null && i.add(a), this._updating || Ci(this);
	}
	parseEditorState(e, t) {
		return function(e, t, n) {
			let r = Pi(), i = A, a = M, o = j, s = t._dirtyElements, c = t._dirtyLeaves, l = t._cloneNotNeeded, u = t._dirtyType;
			t._dirtyElements = /* @__PURE__ */ new Map(), t._dirtyLeaves = /* @__PURE__ */ new Set(), t._cloneNotNeeded = /* @__PURE__ */ new Set(), t._dirtyType = 0, A = r, M = !1, j = t, $i(null);
			try {
				let i = t._nodes;
				xi(e.root, i), n && n(), r._readOnly = !0;
			} catch (e) {
				e instanceof Error && t._onError(e);
			} finally {
				t._dirtyElements = s, t._dirtyLeaves = c, t._cloneNotNeeded = l, t._dirtyType = u, A = i, M = a, j = o;
			}
			return r;
		}(typeof e == "string" ? JSON.parse(e) : e, this, t);
	}
	read(e) {
		return Ci(this), this.getEditorState().read(e, { editor: this });
	}
	update(e, t) {
		(function(e, t, n) {
			e._updating ? e._updates.push([t, n]) : Ei(e, t, n);
		})(this, e, t);
	}
	focus(e, t = {}) {
		let n = this._rootElement;
		n !== null && (n.setAttribute("autocapitalize", "off"), F(this, (() => {
			let r = k(), i = H();
			r === null ? i.getChildrenSize() !== 0 && (t.defaultSelection === "rootStart" ? i.selectStart() : i.selectEnd()) : r.dirty || U(r.clone()), eo("focus"), to((() => {
				n.removeAttribute("autocapitalize"), e && e();
			}));
		})), this._pendingEditorState === null && n.removeAttribute("autocapitalize"));
	}
	blur() {
		let e = this._rootElement;
		e !== null && e.blur();
		let t = J(this._window);
		t !== null && t.removeAllRanges();
	}
	isEditable() {
		return this._editable;
	}
	setEditable(e) {
		this._editable !== e && (this._editable = e, wi("editable", this, !0, e));
	}
	toJSON() {
		return { editorState: this._editorState.toJSON() };
	}
};
Zi.version = "0.35.0+prod.esm";
var Qi = null;
function $i(e) {
	Qi = e;
}
var ea = 1;
function ta() {
	ea = 1;
}
function na(e, t) {
	let n = ra(e, t);
	return n === void 0 && l(30, t), n;
}
function ra(e, t) {
	return e._nodes.get(t);
}
var ia = typeof queueMicrotask == "function" ? queueMicrotask : (e) => {
	Promise.resolve().then(e);
};
function aa(e) {
	return L(wa(e));
}
function oa(e) {
	let t = document.activeElement;
	if (!Y(t)) return !1;
	let n = t.nodeName;
	return L(wa(e)) && (n === "INPUT" || n === "TEXTAREA" || t.contentEditable === "true" && ua(t) == null);
}
function sa(e, t, n) {
	let r = e.getRootElement();
	try {
		return r !== null && r.contains(t) && r.contains(n) && t !== null && !oa(t) && la(t) === e;
	} catch {
		return !1;
	}
}
function ca(e) {
	return e instanceof Zi;
}
function la(e) {
	let t = e;
	for (; t != null;) {
		let e = ua(t);
		if (ca(e)) return e;
		t = Za(t);
	}
	return null;
}
function ua(e) {
	return e ? e.__lexicalEditor : null;
}
function da(e) {
	return Or(e) || e.isToken();
}
function fa(e) {
	return da(e) || e.isSegmented();
}
function pa(e) {
	return go(e) && e.nodeType === ne;
}
function ma(e) {
	return go(e) && e.nodeType === x;
}
function ha(e) {
	let t = e;
	for (; t != null;) {
		if (pa(t)) return t;
		t = t.firstChild;
	}
	return null;
}
function ga(e, t, n) {
	let r = S[t];
	if (n !== null && (e & r) == (n & r)) return e;
	let i = e ^ r;
	return t === "subscript" ? i &= ~S.superscript : t === "superscript" ? i &= ~S.subscript : t === "lowercase" ? (i &= ~S.uppercase, i &= ~S.capitalize) : t === "uppercase" ? (i &= ~S.lowercase, i &= ~S.capitalize) : t === "capitalize" && (i &= ~S.lowercase, i &= ~S.uppercase), i;
}
function _a(e) {
	return D(e) || cr(e) || L(e);
}
function va(e, t) {
	let n = function() {
		let e = Qi;
		return Qi = null, e;
	}();
	if ((t ||= n && n.__key) != null) return void (e.__key = t);
	N(), pi();
	let r = P(), i = mi(), a = "" + ea++;
	i._nodeMap.set(a, e), I(e) ? r._dirtyElements.set(a, !0) : r._dirtyLeaves.add(a), r._cloneNotNeeded.add(a), r._dirtyType = ae, e.__key = a;
}
function ya(e) {
	let t = e.getParent();
	if (t !== null) {
		let n = e.getWritable(), r = t.getWritable(), i = e.getPreviousSibling(), a = e.getNextSibling(), o = a === null ? null : a.__key, s = i === null ? null : i.__key, c = i === null ? null : i.getWritable(), l = a === null ? null : a.getWritable();
		i === null && (r.__first = o), a === null && (r.__last = s), c !== null && (c.__next = o), l !== null && (l.__prev = s), n.__prev = null, n.__next = null, n.__parent = null, r.__size--;
	}
}
function ba(e) {
	pi();
	let t = e.getLatest(), n = t.__parent, r = mi(), i = P(), a = r._nodeMap, o = i._dirtyElements;
	n !== null && function(e, t, n) {
		let r = e;
		for (; r !== null;) {
			if (n.has(r)) return;
			let e = t.get(r);
			if (e === void 0) break;
			n.set(r, !1), r = e.__parent;
		}
	}(n, a, o);
	let s = t.__key;
	i._dirtyType = ae, I(e) ? o.set(s, !0) : i._dirtyLeaves.add(s);
}
function B(e) {
	N();
	let t = P(), n = t._compositionKey;
	if (e !== n) {
		if (t._compositionKey = e, n !== null) {
			let e = V(n);
			e !== null && e.getWritable();
		}
		if (e !== null) {
			let t = V(e);
			t !== null && t.getWritable();
		}
	}
}
function xa() {
	return fi() ? null : P()._compositionKey;
}
function V(e, t) {
	let n = (t || mi())._nodeMap.get(e);
	return n === void 0 ? null : n;
}
function Sa(e, t) {
	let n = Ca(e, P());
	return n === void 0 ? null : V(n, t);
}
function Ca(e, t) {
	return e[`__lexicalKey_${t._key}`];
}
function wa(e, t) {
	let n = e;
	for (; n != null;) {
		let e = Sa(n, t);
		if (e !== null) return e;
		n = Za(n);
	}
	return null;
}
function Ta(e) {
	let t = e._decorators, n = Object.assign({}, t);
	return e._pendingDecorators = n, n;
}
function Ea(e) {
	return e.read((() => H().getTextContent()));
}
function H() {
	return Da(mi());
}
function Da(e) {
	return e._nodeMap.get("root");
}
function U(e) {
	N();
	let t = mi();
	e !== null && (e.dirty = !0, e.setCachedNodes(null)), t._selection = e;
}
function Oa(e) {
	let t = P(), n = function(e, t) {
		let n = e;
		for (; n != null;) {
			let e = Ca(n, t);
			if (e !== void 0) return e;
			n = Za(n);
		}
		return null;
	}(e, t);
	return n === null ? e === t.getRootElement() ? V("root") : null : V(n);
}
function ka(e) {
	return /[\uD800-\uDBFF][\uDC00-\uDFFF]/g.test(e);
}
function Aa(e) {
	let t = [], n = e;
	for (; n !== null;) t.push(n), n = n._parentEditor;
	return t;
}
function ja() {
	return Math.random().toString(36).replace(/[^a-z]+/g, "").substring(0, 5);
}
function Ma(e) {
	return pa(e) ? e.nodeValue : null;
}
function Na(e, t, n) {
	let r = J(K(t));
	if (r === null) return;
	let i = r.anchorNode, { anchorOffset: a, focusOffset: o } = r;
	if (i !== null) {
		let t = Ma(i), r = wa(i);
		if (t !== null && D(r)) {
			if (t === _e && n) {
				let e = n.length;
				t = n, a = e, o = e;
			}
			t !== null && Pa(r, t, a, o, e);
		}
	}
}
function Pa(e, t, n, r, i) {
	let a = e;
	if (a.isAttached() && (i || !a.isDirty())) {
		let o = a.isComposing(), s = t;
		(o || i) && t[t.length - 1] === _e && (s = t.slice(0, -1));
		let c = a.getTextContent();
		if (i || s !== c) {
			if (s === "") {
				if (B(null), h || g || y) a.remove();
				else {
					let e = P();
					setTimeout((() => {
						e.update((() => {
							a.isAttached() && a.remove();
						}));
					}), 20);
				}
				return;
			}
			let t = a.getParent(), i = Zr(), c = a.getTextContentSize(), l = xa(), u = a.getKey();
			if (a.isToken() || l !== null && u === l && !o || O(i) && (t !== null && !t.canInsertTextBefore() && i.anchor.offset === 0 || i.anchor.key === e.__key && i.anchor.offset === 0 && !a.canInsertTextBefore() && !o || i.focus.key === e.__key && i.focus.offset === c && !a.canInsertTextAfter() && !o)) return void a.markDirty();
			let d = k();
			if (!O(d) || n === null || r === null) return void Fa(a, s, d);
			if (d.setTextNodeRange(a, n, a, r), a.isSegmented()) {
				let e = E(a.getTextContent());
				a.replace(e), a = e;
			}
			Fa(a, s, d);
		}
	}
}
function Fa(e, t, n) {
	if (e.setTextContent(t), O(n)) {
		let t = e.getKey();
		for (let r of ["anchor", "focus"]) {
			let i = n[r];
			i.type === "text" && i.key === t && (i.offset = qo(e, i.offset, "clamp"));
		}
	}
}
function Ia(e, t, n) {
	let r = t[n] || !1;
	return r === "any" || r === e[n];
}
function La(e, t) {
	return Ia(e, t, "altKey") && Ia(e, t, "ctrlKey") && Ia(e, t, "shiftKey") && Ia(e, t, "metaKey");
}
function W(e, t, n) {
	return La(e, n) && e.key.toLowerCase() === t.toLowerCase();
}
var Ra = {
	ctrlKey: !f,
	metaKey: f
}, za = {
	altKey: f,
	ctrlKey: !f
};
function Ba(e) {
	return e.key === "Backspace";
}
function Va(e) {
	return W(e, "a", Ra);
}
function Ha(e) {
	let t = H();
	if (O(e)) {
		let t = e.anchor, n = e.focus, r = t.getNode().getTopLevelElementOrThrow().getParentOrThrow();
		return t.set(r.getKey(), 0, "element"), n.set(r.getKey(), r.getChildrenSize(), "element"), tt(e), e;
	}
	{
		let e = t.select(0, t.getChildrenSize());
		return U(tt(e)), e;
	}
}
function Ua(e, t) {
	e.__lexicalClassNameCache === void 0 && (e.__lexicalClassNameCache = {});
	let n = e.__lexicalClassNameCache, r = n[t];
	if (r !== void 0) return r;
	let i = e[t];
	if (typeof i == "string") {
		let e = te(i);
		return n[t] = e, e;
	}
	return i;
}
function Wa(e, t, n, r, i) {
	if (n.size === 0) return;
	let a = r.__type, o = r.__key, s = t.get(a);
	s === void 0 && l(33, a);
	let c = s.klass, u = e.get(c);
	u === void 0 && (u = /* @__PURE__ */ new Map(), e.set(c, u));
	let d = u.get(o), f = d === "destroyed" && i === "created";
	(d === void 0 || f) && u.set(o, f ? "updated" : i);
}
function Ga(e) {
	let t = e.getType(), n = mi();
	if (n._readOnly) {
		let e = wo(n).get(t);
		return e ? Array.from(e.values()) : [];
	}
	let r = n._nodeMap, i = [];
	for (let [, n] of r) n instanceof e && n.__type === t && n.isAttached() && i.push(n);
	return i;
}
function Ka(e, t, n) {
	let r = e.getParent(), i = n, a = e;
	return r !== null && (t && n === 0 ? (i = a.getIndexWithinParent(), a = r) : t || n !== a.getChildrenSize() || (i = a.getIndexWithinParent() + 1, a = r)), a.getChildAtIndex(t ? i - 1 : i);
}
function qa(e, t) {
	let n = e.offset;
	if (e.type === "element") return Ka(e.getNode(), t, n);
	{
		let r = e.getNode();
		if (t && n === 0 || !t && n === r.getTextContentSize()) {
			let e = t ? r.getPreviousSibling() : r.getNextSibling();
			return e === null ? Ka(r.getParentOrThrow(), t, r.getIndexWithinParent() + +!t) : e;
		}
	}
	return null;
}
function Ja(e) {
	let t = K(e).event, n = t && t.inputType;
	return n === "insertFromPaste" || n === "insertFromPasteAsQuotation";
}
function G(e, t, n) {
	return function(e, t, n) {
		let r = Aa(e);
		for (let i = 4; i >= 0; i--) for (let a = 0; a < r.length; a++) {
			let o = r[a], s = o._commands.get(t);
			if (s !== void 0) {
				let t = s[i];
				if (t !== void 0) {
					let r = Array.from(t), i = r.length, a = !1;
					if (F(o, (() => {
						for (let t = 0; t < i; t++) if (r[t](n, e)) return void (a = !0);
					})), a) return a;
				}
			}
		}
		return !1;
	}(e, t, n);
}
function Ya(e) {
	return !R(e) && !e.isLastChild() && !e.isInline();
}
function Xa(e, t) {
	let n = e._keyToDOMMap.get(t);
	return n === void 0 && l(75, t), n;
}
function Za(e) {
	let t = e.assignedSlot || e.parentElement;
	return _o(t) ? t.host : t;
}
function Qa(e) {
	return ma(e) ? e : Y(e) ? e.ownerDocument : null;
}
function $a(e) {
	return P()._updateTags.has(e);
}
function eo(e) {
	N(), P()._updateTags.add(e);
}
function to(e) {
	N(), P()._deferred.push(e);
}
function no(e, t) {
	let n = e.getParent();
	for (; n !== null;) {
		if (n.is(t)) return !0;
		n = n.getParent();
	}
	return !1;
}
function ro(e) {
	let t = Qa(e);
	return t ? t.defaultView : null;
}
function K(e) {
	let t = e._window;
	return t === null && l(78), t;
}
function io(e) {
	return I(e) && e.isInline() || L(e) && e.isInline();
}
function ao(e) {
	let t = e.getParentOrThrow();
	for (; t !== null;) {
		if (q(t)) return t;
		t = t.getParentOrThrow();
	}
	return t;
}
function q(e) {
	return R(e) || I(e) && e.isShadowRoot();
}
function oo(e) {
	let t = e.constructor.clone(e);
	return va(t, null), t.afterCloneFrom(e), t;
}
function so(e) {
	let t = P(), n = e.getType(), r = ra(t, n);
	r === void 0 && l(200, e.constructor.name, n);
	let { replace: i, replaceWithKlass: a } = r;
	if (i !== null) {
		let t = i(e), r = t.constructor;
		return a === null ? t instanceof e.constructor && r !== e.constructor || l(202, r.name, r.getType(), e.constructor.name, n) : t instanceof a || l(201, a.name, a.getType(), r.name, r.getType(), e.constructor.name, n), t.__key === e.__key && l(203, e.constructor.name, n, r.name, r.getType()), t;
	}
	return e;
}
function co(e, t) {
	!R(e.getParent()) || I(t) || L(t) || l(99);
}
function lo(e) {
	let t = V(e);
	return t === null && l(63, e), t;
}
function uo(e) {
	return (L(e) || I(e) && !e.canBeEmpty()) && !e.isInline();
}
function fo(e, t, n) {
	n.style.removeProperty("caret-color"), t._blockCursorElement = null;
	let r = e.parentElement;
	r !== null && r.removeChild(e);
}
function J(e) {
	return u ? (e || window).getSelection() : null;
}
function po(e) {
	let t = ro(e);
	return t ? t.getSelection() : null;
}
function mo(e, t) {
	let n = e.getChildAtIndex(t);
	n ??= e, q(e) && l(102);
	let r = (e) => {
		let t = e.getParentOrThrow(), i = q(t), a = e !== n || i ? oo(e) : e;
		if (i) return I(e) && I(a) || l(133), e.insertAfter(a), [
			e,
			a,
			a
		];
		{
			let [n, i, o] = r(t), s = e.getNextSiblings();
			return o.append(a, ...s), [
				n,
				i,
				a
			];
		}
	}, [i, a] = r(n);
	return [i, a];
}
function ho(e) {
	return Y(e) && e.tagName === "A";
}
function Y(e) {
	return go(e) && e.nodeType === b;
}
function go(e) {
	return typeof e == "object" && !!e && "nodeType" in e && typeof e.nodeType == "number";
}
function _o(e) {
	return go(e) && e.nodeType === re;
}
function vo(e) {
	let t = /* @__PURE__ */ new RegExp(/^(a|abbr|acronym|b|cite|code|del|em|i|ins|kbd|label|mark|output|q|ruby|s|samp|span|strong|sub|sup|time|u|tt|var|#text)$/, "i");
	return e.nodeName.match(t) !== null;
}
function yo(e) {
	let t = /* @__PURE__ */ new RegExp(/^(address|article|aside|blockquote|canvas|dd|div|dl|dt|fieldset|figcaption|figure|footer|form|h1|h2|h3|h4|h5|h6|header|hr|li|main|nav|noscript|ol|p|pre|section|table|td|tfoot|ul|video)$/, "i");
	return e.nodeName.match(t) !== null;
}
function X(e) {
	if (L(e) && !e.isInline()) return !0;
	if (!I(e) || q(e)) return !1;
	let t = e.getFirstChild(), n = t === null || cr(t) || D(t) || t.isInline();
	return !e.isInline() && !1 !== e.canBeEmpty() && n;
}
function bo(e, t) {
	let n = e;
	for (; n !== null && n.getParent() !== null && !t(n);) n = n.getParentOrThrow();
	return t(n) ? n : null;
}
function xo() {
	return P();
}
var So = /* @__PURE__ */ new WeakMap(), Co = /* @__PURE__ */ new Map();
function wo(e) {
	if (!e._readOnly && e.isEmpty()) return Co;
	e._readOnly || l(192);
	let t = So.get(e);
	return t || (t = function(e) {
		let t = /* @__PURE__ */ new Map();
		for (let [n, r] of e._nodeMap) {
			let e = r.__type, i = t.get(e);
			i || (i = /* @__PURE__ */ new Map(), t.set(e, i)), i.set(n, r);
		}
		return t;
	}(e), So.set(e, t)), t;
}
function To(e) {
	let t = e.constructor.clone(e);
	return t.afterCloneFrom(e), t;
}
function Eo(e, t) {
	let n = parseInt(e.style.paddingInlineStart, 10) || 0, r = Math.round(n / 40);
	t.setIndent(r);
}
function Do(e) {
	e.__lexicalUnmanaged = !0;
}
function Oo(e) {
	return !0 === e.__lexicalUnmanaged;
}
function ko(e, t) {
	return function(e, t) {
		return Object.prototype.hasOwnProperty.call(e, t);
	}(e, t) && e[t] !== ir[t];
}
function Ao(e) {
	let t = Te in e.prototype ? e.prototype[Te]() : void 0, n = function(e) {
		return e === ji || e === ki || e === ir;
	}(e), r = !n && ko(e, "getType") ? e.getType() : void 0, i, a = r;
	if (t) {
		if (r) i = t[r];
		else for (let [e, n] of Object.entries(t)) a = e, i = n;
	}
	if (!n && a && (ko(e, "getType") || (e.getType = () => a), ko(e, "clone") || (e.clone = (t) => ($i(t), new e())), ko(e, "importJSON") || (e.importJSON = i && i.$importJSON || ((t) => new e().updateFromJSON(t))), !ko(e, "importDOM") && i)) {
		let { importDOM: t } = i;
		t && (e.importDOM = () => t);
	}
	return {
		ownNodeConfig: i,
		ownNodeType: a
	};
}
function jo(e) {
	let t = xo();
	return N(), new (t.resolveRegisteredNodeAfterReplacements(t.getRegisteredNode(e))).klass();
}
var Mo = {
	next: "previous",
	previous: "next"
}, No = class {
	constructor(e) {
		this.origin = e;
	}
	[Symbol.iterator]() {
		return is({
			hasNext: Ho,
			initial: this.getAdjacentCaret(),
			map: (e) => e,
			step: (e) => e.getAdjacentCaret()
		});
	}
	getAdjacentCaret() {
		return Q(this.getNodeAtCaret(), this.direction);
	}
	getSiblingCaret() {
		return Q(this.origin, this.direction);
	}
	remove() {
		let e = this.getNodeAtCaret();
		return e && e.remove(), this;
	}
	replaceOrInsert(e, t) {
		let n = this.getNodeAtCaret();
		return e.is(this.origin) || e.is(n) || (n === null ? this.insert(e) : n.replace(e, t)), this;
	}
	splice(e, t, n = "next") {
		let r = n === this.direction ? t : Array.from(t).reverse(), i = this, a = this.getParentAtCaret(), o = /* @__PURE__ */ new Map();
		for (let t = i.getAdjacentCaret(); t !== null && o.size < e; t = t.getAdjacentCaret()) {
			let e = t.origin.getWritable();
			o.set(e.getKey(), e);
		}
		for (let e of r) {
			if (o.size > 0) {
				let t = i.getNodeAtCaret();
				if (t) {
					if (o.delete(t.getKey()), o.delete(e.getKey()), !(t.is(e) || i.origin.is(e))) {
						let n = e.getParent();
						n && n.is(a) && e.remove(), t.replace(e);
					}
				} else t === null && l(263, Array.from(o).join(" "));
			} else i.insert(e);
			i = Q(e, this.direction);
		}
		for (let e of o.values()) e.remove();
		return this;
	}
}, Po = class e extends No {
	type = "child";
	getLatest() {
		let e = this.origin.getLatest();
		return e === this.origin ? this : Yo(e, this.direction);
	}
	getParentCaret(e = "root") {
		return Q(Lo(this.getParentAtCaret(), e), this.direction);
	}
	getFlipped() {
		let e = Io(this.direction);
		return Q(this.getNodeAtCaret(), e) || Yo(this.origin, e);
	}
	getParentAtCaret() {
		return this.origin;
	}
	getChildCaret() {
		return this;
	}
	isSameNodeCaret(t) {
		return t instanceof e && this.direction === t.direction && this.origin.is(t.origin);
	}
	isSamePointCaret(e) {
		return this.isSameNodeCaret(e);
	}
}, Fo = {
	root: R,
	shadowRoot: q
};
function Io(e) {
	return Mo[e];
}
function Lo(e, t = "root") {
	return Fo[t](e) ? null : e;
}
var Ro = class e extends No {
	type = "sibling";
	getLatest() {
		let e = this.origin.getLatest();
		return e === this.origin ? this : Q(e, this.direction);
	}
	getSiblingCaret() {
		return this;
	}
	getParentAtCaret() {
		return this.origin.getParent();
	}
	getChildCaret() {
		return I(this.origin) ? Yo(this.origin, this.direction) : null;
	}
	getParentCaret(e = "root") {
		return Q(Lo(this.getParentAtCaret(), e), this.direction);
	}
	getFlipped() {
		let e = Io(this.direction);
		return Q(this.getNodeAtCaret(), e) || Yo(this.origin.getParentOrThrow(), e);
	}
	isSamePointCaret(t) {
		return t instanceof e && this.direction === t.direction && this.origin.is(t.origin);
	}
	isSameNodeCaret(t) {
		return (t instanceof e || t instanceof zo) && this.direction === t.direction && this.origin.is(t.origin);
	}
}, zo = class e extends No {
	type = "text";
	constructor(e, t) {
		super(e), this.offset = t;
	}
	getLatest() {
		let e = this.origin.getLatest();
		return e === this.origin ? this : Ko(e, this.direction, this.offset);
	}
	getParentAtCaret() {
		return this.origin.getParent();
	}
	getChildCaret() {
		return null;
	}
	getParentCaret(e = "root") {
		return Q(Lo(this.getParentAtCaret(), e), this.direction);
	}
	getFlipped() {
		return Ko(this.origin, Io(this.direction), this.offset);
	}
	isSamePointCaret(t) {
		return t instanceof e && this.direction === t.direction && this.origin.is(t.origin) && this.offset === t.offset;
	}
	isSameNodeCaret(t) {
		return (t instanceof Ro || t instanceof e) && this.direction === t.direction && this.origin.is(t.origin);
	}
	getSiblingCaret() {
		return Q(this.origin, this.direction);
	}
};
function Bo(e) {
	return e instanceof zo;
}
function Vo(e) {
	return e instanceof No;
}
function Ho(e) {
	return e instanceof Ro;
}
function Z(e) {
	return e instanceof Po;
}
var Uo = {
	next: class extends zo {
		direction = "next";
		getNodeAtCaret() {
			return this.origin.getNextSibling();
		}
		insert(e) {
			return this.origin.insertAfter(e), this;
		}
	},
	previous: class extends zo {
		direction = "previous";
		getNodeAtCaret() {
			return this.origin.getPreviousSibling();
		}
		insert(e) {
			return this.origin.insertBefore(e), this;
		}
	}
}, Wo = {
	next: class extends Ro {
		direction = "next";
		getNodeAtCaret() {
			return this.origin.getNextSibling();
		}
		insert(e) {
			return this.origin.insertAfter(e), this;
		}
	},
	previous: class extends Ro {
		direction = "previous";
		getNodeAtCaret() {
			return this.origin.getPreviousSibling();
		}
		insert(e) {
			return this.origin.insertBefore(e), this;
		}
	}
}, Go = {
	next: class extends Po {
		direction = "next";
		getNodeAtCaret() {
			return this.origin.getFirstChild();
		}
		insert(e) {
			return this.origin.splice(0, 0, [e]), this;
		}
	},
	previous: class extends Po {
		direction = "previous";
		getNodeAtCaret() {
			return this.origin.getLastChild();
		}
		insert(e) {
			return this.origin.splice(this.origin.getChildrenSize(), 0, [e]), this;
		}
	}
};
function Q(e, t) {
	return e ? new Wo[t](e) : null;
}
function Ko(e, t, n) {
	return e ? new Uo[t](e, qo(e, n)) : null;
}
function qo(e, t, n = "error") {
	let r = e.getTextContentSize(), i = t === "next" ? r : t === "previous" ? 0 : t;
	return (i < 0 || i > r) && (n !== "clamp" && function(e, ...t) {
		let n = new URL("https://lexical.dev/docs/error"), r = new URLSearchParams();
		r.append("code", e);
		for (let e of t) r.append("v", e);
		n.search = r.toString(), console.warn(`Minified Lexical warning #${e}; visit ${n.toString()} for the full message or use the non-minified dev environment for full errors and additional helpful warnings.`);
	}(284, String(t), String(r), e.getKey()), i = i < 0 ? 0 : r), i;
}
function Jo(e, t) {
	return new $o(e, t);
}
function Yo(e, t) {
	return I(e) ? new Go[t](e) : null;
}
function Xo(e) {
	return e && e.getChildCaret() || e;
}
function Zo(e) {
	return e && Xo(e.getAdjacentCaret());
}
var Qo = class e {
	type = "node-caret-range";
	constructor(e, t, n) {
		this.anchor = e, this.focus = t, this.direction = n;
	}
	getLatest() {
		let t = this.anchor.getLatest(), n = this.focus.getLatest();
		return t === this.anchor && n === this.focus ? this : new e(t, n, this.direction);
	}
	isCollapsed() {
		return this.anchor.isSamePointCaret(this.focus);
	}
	getTextSlices() {
		let e = (e) => {
			let t = this[e].getLatest();
			return Bo(t) ? function(e, t) {
				let { direction: n, origin: r } = e;
				return Jo(e, qo(r, t === "focus" ? Io(n) : n) - e.offset);
			}(t, e) : null;
		}, t = e("anchor"), n = e("focus");
		if (t && n) {
			let { caret: e } = t, { caret: r } = n;
			if (e.isSameNodeCaret(r)) return [Jo(e, r.offset - e.offset), null];
		}
		return [t, n];
	}
	iterNodeCarets(e = "root") {
		let t = Bo(this.anchor) ? this.anchor.getSiblingCaret() : this.anchor.getLatest(), n = this.focus.getLatest(), r = Bo(n), i = (t) => t.isSameNodeCaret(n) ? null : Zo(t) || t.getParentCaret(e);
		return is({
			hasNext: (e) => e !== null && !(r && n.isSameNodeCaret(e)),
			initial: t.isSameNodeCaret(n) ? null : i(t),
			map: (e) => e,
			step: i
		});
	}
	[Symbol.iterator]() {
		return this.iterNodeCarets("root");
	}
}, $o = class {
	type = "slice";
	constructor(e, t) {
		this.caret = e, this.distance = t;
	}
	getSliceIndices() {
		let { distance: e, caret: { offset: t } } = this, n = t + e;
		return n < t ? [n, t] : [t, n];
	}
	getTextContent() {
		let [e, t] = this.getSliceIndices();
		return this.caret.origin.getTextContent().slice(e, t);
	}
	getTextContentSize() {
		return Math.abs(this.distance);
	}
	removeTextSlice() {
		let { caret: { origin: e, direction: t } } = this, [n, r] = this.getSliceIndices(), i = e.getTextContent();
		return Ko(e.setTextContent(i.slice(0, n) + i.slice(r)), t, n);
	}
};
function es(e) {
	return e instanceof $o;
}
function ts(e) {
	return rs(e, Q(H(), e.direction));
}
function ns(e) {
	return rs(e, e);
}
function rs(e, t) {
	return e.direction !== t.direction && l(265), new Qo(e, t, e.direction);
}
function is(e) {
	let { initial: t, hasNext: n, step: r, map: i } = e, a = t;
	return {
		[Symbol.iterator]() {
			return this;
		},
		next() {
			if (!n(a)) return {
				done: !0,
				value: void 0
			};
			let e = {
				done: !1,
				value: i(a)
			};
			return a = r(a), e;
		}
	};
}
function as(e, t) {
	let n = ls(e.origin, t.origin);
	switch (n === null && l(275, e.origin.getKey(), t.origin.getKey()), n.type) {
		case "same": {
			let n = e.type === "text", r = t.type === "text";
			return n && r ? function(e, t) {
				return Math.sign(e - t);
			}(e.offset, t.offset) : e.type === t.type ? 0 : n ? -1 : r ? 1 : e.type === "child" ? -1 : 1;
		}
		case "ancestor": return e.type === "child" ? -1 : 1;
		case "descendant": return t.type === "child" ? 1 : -1;
		case "branch": return os(n);
	}
}
function os(e) {
	let { a: t, b: n } = e, r = t.__key, i = n.__key, a = t, o = n;
	for (; a && o; a = a.getNextSibling(), o = o.getNextSibling()) {
		if (a.__key === i) return -1;
		if (o.__key === r) return 1;
	}
	return a === null ? 1 : -1;
}
function ss(e, t) {
	return t.is(e);
}
function cs(e) {
	return I(e) ? [e.getLatest(), null] : [e.getParent(), e.getLatest()];
}
function ls(e, t) {
	if (e.is(t)) return {
		commonAncestor: e,
		type: "same"
	};
	let n = /* @__PURE__ */ new Map();
	for (let [t, r] = cs(e); t; r = t, t = t.getParent()) n.set(t, r);
	for (let [r, i] = cs(t); r; i = r, r = r.getParent()) {
		let a = n.get(r);
		if (a !== void 0) return a === null ? (ss(e, r) || l(276), {
			commonAncestor: r,
			type: "ancestor"
		}) : i === null ? (ss(t, r) || l(277), {
			commonAncestor: r,
			type: "descendant"
		}) : ((I(a) || ss(e, a)) && (I(i) || ss(t, i)) && r.is(a.getParent()) && r.is(i.getParent()) || l(278), {
			a,
			b: i,
			commonAncestor: r,
			type: "branch"
		});
	}
	return null;
}
function us(e, t) {
	let { type: n, key: r, offset: i } = e, a = lo(e.key);
	return n === "text" ? (D(a) || l(266, a.getType(), r), Ko(a, t, i)) : (I(a) || l(267, a.getType(), r), Ss(a, e.offset, t));
}
function ds(e, t) {
	let { origin: n, direction: r } = t, i = r === "next";
	Bo(t) ? e.set(n.getKey(), t.offset, "text") : Ho(t) ? D(n) ? e.set(n.getKey(), qo(n, r), "text") : e.set(n.getParentOrThrow().getKey(), n.getIndexWithinParent() + +!!i, "element") : (Z(t) && I(n) || l(268), e.set(n.getKey(), i ? 0 : n.getChildrenSize(), "element"));
}
function fs(e) {
	let t = k(), n = O(t) ? t : qr();
	return ps(n, e), U(n), n;
}
function ps(e, t) {
	ds(e.anchor, t.anchor), ds(e.focus, t.focus);
}
function ms(e) {
	let { anchor: t, focus: n } = e, r = us(t, "next"), i = us(n, "next"), a = as(r, i) <= 0 ? "next" : "previous";
	return rs(bs(r, a), bs(i, a));
}
function hs(e) {
	let { direction: t, origin: n } = e, r = Q(n, Io(t)).getNodeAtCaret();
	return r ? Q(r, t) : Yo(n.getParentOrThrow(), t);
}
function gs(e, t = "root") {
	let n = [e];
	for (let r = Z(e) ? e.getParentCaret(t) : e.getSiblingCaret(); r !== null; r = r.getParentCaret(t)) n.push(hs(r));
	return n;
}
function _s(e) {
	return !!e && e.origin.isAttached();
}
function vs(e, t = "removeEmptySlices") {
	if (e.isCollapsed()) return e;
	let n = "root", r = "next", i = t, a = xs(e, r), o = gs(a.anchor, n), s = gs(a.focus.getFlipped(), n), c = /* @__PURE__ */ new Set(), u = [];
	for (let e of a.iterNodeCarets(n)) if (Z(e)) c.add(e.origin.getKey());
	else if (Ho(e)) {
		let { origin: t } = e;
		I(t) && !c.has(t.getKey()) || u.push(t);
	}
	for (let e of u) e.remove();
	for (let e of a.getTextSlices()) {
		if (!e) continue;
		let { origin: t } = e.caret, n = t.getTextContentSize(), a = hs(Q(t, r)), c = t.getMode();
		if (Math.abs(e.distance) === n && i === "removeEmptySlices" || c === "token" && e.distance !== 0) a.remove();
		else if (e.distance !== 0) {
			i = "removeEmptySlices";
			let t = e.removeTextSlice(), n = e.caret.origin;
			if (c === "segmented") {
				let e = t.origin, n = E(e.getTextContent()).setStyle(e.getStyle()).setFormat(e.getFormat());
				a.replaceOrInsert(n), t = Ko(n, r, t.offset);
			}
			n.is(o[0].origin) && (o[0] = t), n.is(s[0].origin) && (s[0] = t.getFlipped());
		}
	}
	let d, f;
	for (let e of o) if (_s(e)) {
		d = $(e);
		break;
	}
	for (let e of s) if (_s(e)) {
		f = $(e);
		break;
	}
	let p = function(e, t, n) {
		if (!e || !t) return null;
		let r = e.getParentAtCaret(), i = t.getParentAtCaret();
		if (!r || !i) return null;
		let a = r.getParents().reverse();
		a.push(r);
		let o = i.getParents().reverse();
		o.push(i);
		let s = Math.min(a.length, o.length), c = 0;
		for (; c < s && a[c] === o[c]; c++);
		let l = (e, t) => {
			let n;
			for (let r = c; r < e.length; r++) {
				let i = e[r];
				if (q(i)) return;
				!n && t(i) && (n = i);
			}
			return n;
		}, u = l(a, X), d = u && l(o, ((e) => n.has(e.getKey()) && X(e)));
		return u && d ? [u, d] : null;
	}(d, f, c);
	if (p) {
		let [e, t] = p;
		Yo(e, "previous").splice(0, t.getChildren()), t.remove();
	}
	let m = [
		d,
		f,
		...o,
		...s
	].find(_s);
	if (m) return ns(bs($(m), e.direction));
	l(269, JSON.stringify(o.map(((e) => e.origin.__key))));
}
function $(e) {
	let t = function(e) {
		let t = e;
		for (; Z(t);) {
			let e = Zo(t);
			if (!Z(e)) break;
			t = e;
		}
		return t;
	}(e.getLatest()), { direction: n } = t;
	if (D(t.origin)) return Bo(t) ? t : Ko(t.origin, n, n);
	let r = t.getAdjacentCaret();
	return Ho(r) && D(r.origin) ? Ko(r.origin, n, Io(n)) : t;
}
function ys(e) {
	return Bo(e) && e.offset !== qo(e.origin, e.direction);
}
function bs(e, t) {
	return e.direction === t ? e : e.getFlipped();
}
function xs(e, t) {
	return e.direction === t ? e : rs(bs(e.focus, t), bs(e.anchor, t));
}
function Ss(e, t, n) {
	let r = Yo(e, "next");
	for (let e = 0; e < t; e++) {
		let e = r.getAdjacentCaret();
		if (e === null) break;
		r = e;
	}
	return bs(r, n);
}
function Cs(e, t = "root") {
	let n = 0, r = e, i = Zo(r);
	for (; i === null;) {
		if (n--, i = r.getParentCaret(t), !i) return null;
		r = i, i = Zo(r);
	}
	return i && [i, n];
}
function ws(e) {
	let { origin: t, offset: n, direction: r } = e;
	if (n === qo(t, r)) return e.getSiblingCaret();
	if (n === qo(t, Io(r))) return hs(e.getSiblingCaret());
	let [i] = t.splitText(n);
	return D(i) || l(281), bs(Q(i, "next"), r);
}
function Ts(e, t) {
	return !0;
}
function Es(e, { $copyElementNode: t = oo, $splitTextPointCaretNext: n = ws, rootMode: r = "shadowRoot", $shouldSplit: i = Ts } = {}) {
	if (Bo(e)) return n(e);
	let a = e.getParentCaret(r);
	if (a) {
		let { origin: n } = a;
		if (Z(e) && (!n.canBeEmpty() || !i(n, "first"))) return hs(a);
		let r = function(e) {
			let t = [];
			for (let n = e.getAdjacentCaret(); n; n = n.getAdjacentCaret()) t.push(n.origin);
			return t;
		}(e);
		(r.length > 0 || n.canBeEmpty() && i(n, "last")) && a.insert(t(n).splice(0, 0, r));
	}
	return a;
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/react/0.35.0/d1f3909afeeb0e6f4e6b64f79ec8f16a14101737907db044f1316be2259638d7/node_modules/@lexical/react/useLexicalEditable.prod.mjs
var Ds = typeof window < "u" && window.document !== void 0 && window.document.createElement !== void 0 ? i.useLayoutEffect : i.useEffect;
function Os(e) {
	return {
		initialValueFn: () => e.isEditable(),
		subscribe: (t) => e.registerEditableListener(t)
	};
}
function ks() {
	return function(e) {
		let [t] = s(), n = (0, i.useMemo)((() => e(t)), [t, e]), [r, a] = (0, i.useState)((() => n.initialValueFn())), o = (0, i.useRef)(r);
		return Ds((() => {
			let { initialValueFn: e, subscribe: t } = n, r = e();
			return o.current !== r && (o.current = r, a(r)), t(((e) => {
				o.current = e, a(e);
			}));
		}), [n, e]), r;
	}(Os);
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/text/0.35.0/4794399b98f2048b2d2d4998efc69b3d4fe404b5a2b66271a324f512817cd3c0/node_modules/@lexical/text/LexicalText.prod.mjs
var As = r();
function js() {
	return H().getTextContent();
}
function Ms(e, t = !0) {
	if (e) return !1;
	let n = js();
	return t && (n = n.trim()), n === "";
}
function Ns(e) {
	if (!Ms(e, !1)) return !1;
	let t = H().getChildren(), n = t.length;
	if (n > 1) return !1;
	for (let e = 0; e < n; e++) {
		let n = t[e];
		if (L(n)) return !1;
		if (I(n)) {
			if (!Ji(n) || n.__indent !== 0) return !1;
			let t = n.getChildren(), r = t.length;
			for (let n = 0; n < r; n++) {
				let n = t[e];
				if (!D(n)) return !1;
			}
		}
	}
	return !0;
}
function Ps(e) {
	return () => Ns(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/selection/0.35.0/ff558ed86062196423283cb31e0f3c76dad90aa8a73c8162a63a0351f3911343/node_modules/@lexical/selection/LexicalSelection.prod.mjs
function Fs(e, ...t) {
	let n = new URL("https://lexical.dev/docs/error"), r = new URLSearchParams();
	r.append("code", e);
	for (let e of t) r.append("v", e);
	throw n.search = r.toString(), Error(`Minified Lexical error #${e}; visit ${n.toString()} for the full message or use the non-minified dev environment for full errors and additional helpful warnings.`);
}
var Is = /* @__PURE__ */ new Map();
function Ls(e) {
	let t = {};
	if (!e) return t;
	let n = e.split(";");
	for (let e of n) if (e !== "") {
		let [n, r] = e.split(/:([^]+)/);
		n && r && (t[n.trim()] = r.trim());
	}
	return t;
}
function Rs(e) {
	let t = Is.get(e);
	return t === void 0 && (t = Ls(e), Is.set(e, t)), t;
}
function zs(e) {
	let t = xo().getElementByKey(e.getKey());
	if (t === null) return null;
	let n = t.ownerDocument.defaultView;
	return n === null ? null : n.getComputedStyle(t);
}
function Bs(e) {
	return zs(R(e) ? e : e.getParentOrThrow());
}
function Vs(e) {
	let t = Bs(e);
	return t !== null && t.direction === "rtl";
}
function Hs(e, t) {
	let n = e.getStartEndPoints();
	if (t.isSelected(e) && !fa(t) && n !== null) {
		let [r, i] = n, a = e.isBackward(), o = r.getNode(), s = i.getNode(), c = t.is(o), l = t.is(s);
		if (c || l) {
			let [n, r] = Lr(e), i = o.is(s), c = t.is(a ? s : o), l = t.is(a ? o : s), u, d = 0;
			i ? (d = n > r ? r : n, u = n > r ? n : r) : c ? (d = a ? r : n, u = void 0) : l && (d = 0, u = a ? n : r), t.__text = t.__text.slice(d, u);
		}
	}
	return t;
}
function Us(e) {
	if (e.type === "text") return e.offset === e.getNode().getTextContentSize();
	let t = e.getNode();
	return I(t) || Fs(177), e.offset === t.getChildrenSize();
}
function Ws(e, t, n) {
	let r = t.getNode(), i = n;
	if (I(r)) {
		let e = r.getDescendantByIndex(t.offset);
		e !== null && (r = e);
	}
	for (; i > 0 && r !== null;) {
		if (I(r)) {
			let e = r.getLastDescendant();
			e !== null && (r = e);
		}
		let n = r.getPreviousSibling(), a = 0;
		if (n === null) {
			let e = r.getParentOrThrow(), t = e.getPreviousSibling();
			for (; t === null;) {
				if (e = e.getParent(), e === null) {
					n = null;
					break;
				}
				t = e.getPreviousSibling();
			}
			e !== null && (a = e.isInline() ? 0 : 2, n = t);
		}
		let o = r.getTextContent();
		o === "" && I(r) && !r.isInline() && (o = "\n\n");
		let s = o.length;
		if (!D(r) || i >= s) {
			let e = r.getParent();
			r.remove(), e == null || e.getChildrenSize() !== 0 || R(e) || e.remove(), i -= s + a, r = n;
		} else {
			let n = r.getKey(), a = e.getEditorState().read((() => {
				let e = V(n);
				return D(e) && e.isSimpleText() ? e.getTextContent() : null;
			})), c = s - i, l = o.slice(0, c);
			if (a !== null && a !== o) {
				let e = Zr(), t = r;
				if (r.isSimpleText()) r.setTextContent(a);
				else {
					let e = E(a);
					r.replace(e), t = e;
				}
				if (O(e) && e.isCollapsed()) {
					let n = e.anchor.offset;
					t.select(n, n);
				}
			} else if (r.isSimpleText()) {
				let e = t.key === n, a = t.offset;
				a < i && (a = s);
				let o = e ? a - i : 0, l = e ? a : c;
				if (e && o === 0) {
					let [e] = r.splitText(o, l);
					e.remove();
				} else {
					let [, e] = r.splitText(o, l);
					e.remove();
				}
			} else {
				let e = E(l);
				r.replace(e);
			}
			i = 0;
		}
	}
}
function Gs(e) {
	let t = e.getStyle(), n = Ls(t);
	Is.set(t, n);
}
function Ks(e, t) {
	let n = e.getFormatType(), r = e.getIndent();
	n !== t.getFormatType() && t.setFormat(n), r !== t.getIndent() && t.setIndent(r);
}
function qs(e, t, n = Ks) {
	if (e === null) return;
	let r = e.getStartEndPoints(), i = /* @__PURE__ */ new Map(), a = null;
	if (r) {
		let [e, t] = r;
		a = qr(), a.anchor.set(e.key, e.offset, e.type), a.focus.set(t.key, t.offset, t.type);
		let n = ec(e.getNode(), X), o = ec(t.getNode(), X);
		I(n) && i.set(n.getKey(), n), I(o) && i.set(o.getKey(), o);
	}
	for (let t of e.getNodes()) if (I(t) && X(t)) i.set(t.getKey(), t);
	else if (r === null) {
		let e = ec(t, X);
		I(e) && i.set(e.getKey(), e);
	}
	for (let [e, r] of i) {
		let i = t();
		n(r, i), r.replace(i, !0), a && (e === a.anchor.key && a.anchor.set(i.getKey(), a.anchor.offset, a.anchor.type), e === a.focus.key && a.focus.set(i.getKey(), a.focus.offset, a.focus.type));
	}
	a && e.is(k()) && U(a);
}
function Js(e) {
	let t = Ys(e);
	return t !== null && t.writingMode === "vertical-rl";
}
function Ys(e) {
	let t = e.anchor.getNode();
	return I(t) ? zs(t) : Bs(t);
}
function Xs(e, t) {
	let n = Js(e) ? !t : t;
	Qs(e) && (n = !n);
	let r = us(e.focus, n ? "previous" : "next");
	if (ys(r)) return !1;
	for (let e of ts(r)) {
		if (Z(e)) return !e.origin.isInline();
		if (!I(e.origin)) {
			if (L(e.origin)) return !0;
			break;
		}
	}
	return !1;
}
function Zs(e, t, n, r) {
	e.modify(t ? "extend" : "move", n, r);
}
function Qs(e) {
	let t = Ys(e);
	return t !== null && t.direction === "rtl";
}
function $s(e, t, n) {
	let r = Qs(e), i;
	i = Js(e) || r ? !n : n, Zs(e, t, i, "character");
}
function ec(e, t) {
	let n = e;
	for (; n !== null && n.getParent() !== null && !t(n);) n = n.getParentOrThrow();
	return t(n) ? n : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/utils/0.35.0/11f7d3170baec02aaa3069a11c7cf8d16c34bc203b1f1061308332f802b8ea40/node_modules/@lexical/utils/LexicalUtils.prod.mjs
function tc(e, ...t) {
	let n = new URL("https://lexical.dev/docs/error"), r = new URLSearchParams();
	r.append("code", e);
	for (let e of t) r.append("v", e);
	throw n.search = r.toString(), Error(`Minified Lexical error #${e}; visit ${n.toString()} for the full message or use the non-minified dev environment for full errors and additional helpful warnings.`);
}
var nc = typeof window < "u" && window.document !== void 0 && window.document.createElement !== void 0, rc = nc && "documentMode" in document ? document.documentMode : null;
nc && /Mac|iPod|iPhone|iPad/.test(navigator.platform);
var ic = nc && /^(?!.*Seamonkey)(?=.*Firefox).*/i.test(navigator.userAgent);
nc && "InputEvent" in window && !rc && "getTargetRanges" in new window.InputEvent("input"), nc && /Version\/[\d.]+.*Safari/.test(navigator.userAgent), nc && /iPad|iPhone|iPod/.test(navigator.userAgent) && window.MSStream, nc && /Android/.test(navigator.userAgent), nc && /^(?=.*Chrome).*/i.test(navigator.userAgent), nc && /AppleWebKit\/[\d.]+/.test(navigator.userAgent);
function ac(...e) {
	let t = [];
	for (let n of e) if (n && typeof n == "string") for (let [e] of n.matchAll(/\S+/g)) t.push(e);
	return t;
}
function oc(...e) {
	return () => {
		for (let t = e.length - 1; t >= 0; t--) e[t]();
		e.length = 0;
	};
}
var sc = nc, cc = ic;
function lc(e, ...t) {
	let n = ac(...t);
	n.length > 0 && e.classList.add(...n);
}
function uc(e, ...t) {
	let n = ac(...t);
	n.length > 0 && e.classList.remove(...n);
}
function dc(e) {
	return e ? e.getAdjacentCaret() : null;
}
function fc(e, t) {
	let n = e;
	for (; n != null;) {
		if (n instanceof t) return n;
		n = n.getParent();
	}
	return null;
}
function pc(e) {
	let t = mc(e, ((e) => I(e) && !e.isInline()));
	return I(t) || tc(4, e.__key), t;
}
var mc = (e, t) => {
	let n = e;
	for (; n !== H() && n != null;) {
		if (t(n)) return n;
		n = n.getParent();
	}
	return null;
};
function hc(e, t) {
	let n = /* @__PURE__ */ new Map(), r = e._pendingEditorState;
	for (let [e, r] of t._nodeMap) n.set(e, To(r));
	r && (r._nodeMap = n), e._dirtyType = 2;
	let i = t._selection;
	U(i === null ? null : i.clone());
}
function gc(e) {
	let t = k() || Zr(), n;
	if (O(t)) n = us(t.focus, "next");
	else {
		if (t != null) {
			let e = t.getNodes(), r = e[e.length - 1];
			r && (n = Q(r, "next"));
		}
		n ||= Yo(H(), "previous").getFlipped().insert(z());
	}
	let r = _c(e, n), i = Zo(r);
	return fs(ns(Z(i) ? $(i) : r)), e.getLatest();
}
function _c(e, t, n) {
	let r = bs(t, "next");
	for (let e = r; e; e = Es(e, n)) r = e;
	return Bo(r) && tc(283), r.insert(e.isInline() ? z().append(e) : e), bs(Q(e.getLatest(), "next"), t.direction);
}
function vc(e, t) {
	let n = t();
	return e.replace(n), n.append(e), n;
}
function yc(e, t) {
	return e !== null && Object.getPrototypeOf(e).constructor.name === t.name;
}
function bc(e, t) {
	let n = [];
	for (let r = 0; r < e.length; r++) {
		let i = t(e[r]);
		i !== null && n.push(i);
	}
	return n;
}
var xc = !(cc || !sc) && void 0;
function Sc(e) {
	let t = 1;
	if (function() {
		if (xc === void 0) {
			let e = document.createElement("div");
			e.style.cssText = "position: absolute; opacity: 0; width: 100px; left: -1000px;", document.body.appendChild(e);
			let t = e.getBoundingClientRect();
			e.style.setProperty("zoom", "2"), xc = e.getBoundingClientRect().width === t.width, document.body.removeChild(e);
		}
		return xc;
	}()) for (; e;) t *= Number(window.getComputedStyle(e).getPropertyValue("zoom")), e = e.parentElement;
	return t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/dragon/0.35.0/0e7233b4751a9f1d499e386ef0d1c40bc41f5ec1b215a445a25648b6d26ca49c/node_modules/@lexical/dragon/LexicalDragon.prod.mjs
function Cc(e) {
	let t = window.location.origin, n = (n) => {
		if (n.origin !== t) return;
		let r = e.getRootElement();
		if (document.activeElement !== r) return;
		let i = n.data;
		if (typeof i == "string") {
			let t;
			try {
				t = JSON.parse(i);
			} catch {
				return;
			}
			if (t && t.protocol === "nuanria_messaging" && t.type === "request") {
				let r = t.payload;
				if (r && r.functionId === "makeChanges") {
					let t = r.args;
					if (t) {
						let [r, i, a, o, s, c] = t;
						e.update((() => {
							let e = k();
							if (O(e)) {
								let t = e.anchor, c = t.getNode(), l = 0, u = 0;
								if (D(c) && r >= 0 && i >= 0 && (l = r, u = r + i, e.setTextNodeRange(c, l, c, u)), l === u && a === "" || (e.insertRawText(a), c = t.getNode()), D(c)) {
									l = o, u = o + s;
									let t = c.getTextContentSize();
									l = l > t ? t : l, u = u > t ? t : u, e.setTextNodeRange(c, l, c, u);
								}
								n.stopImmediatePropagation();
							}
						}));
					}
				}
			}
		}
	};
	return window.addEventListener("message", n, !0), () => {
		window.removeEventListener("message", n, !0);
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/html/0.35.0/3f34f4bcfa004227d2c4211496487f655ef668f9d71b57d30fb6be042b829269/node_modules/@lexical/html/LexicalHtml.prod.mjs
function wc(e, t) {
	let n = t.body ? t.body.childNodes : [], r = [], i = [];
	for (let t = 0; t < n.length; t++) {
		let a = n[t];
		if (!Dc.has(a.nodeName)) {
			let t = Oc(a, e, i, !1);
			t !== null && (r = r.concat(t));
		}
	}
	return function(e) {
		for (let t of e) t.getNextSibling() instanceof Gi && t.insertAfter(sr());
		for (let t of e) {
			let e = t.getChildren();
			for (let n of e) t.insertBefore(n);
			t.remove();
		}
	}(i), r;
}
function Tc(e, t) {
	if (typeof document > "u" || typeof window > "u" && global.window === void 0) throw Error("To use $generateHtmlFromNodes in headless mode please initialize a headless browser implementation such as JSDom before calling this function.");
	let n = document.createElement("div"), r = H().getChildren();
	for (let i = 0; i < r.length; i++) Ec(e, r[i], n, t);
	return n.innerHTML;
}
function Ec(e, t, n, r = null) {
	let i = r === null || t.isSelected(r), a = I(t) && t.excludeFromCopy("html"), o = t;
	if (r !== null) {
		let e = To(t);
		e = D(e) && r !== null ? Hs(r, e) : e, o = e;
	}
	let s = I(o) ? o.getChildren() : [], c = ra(e, o.getType()), l;
	l = c && c.exportDOM !== void 0 ? c.exportDOM(e, o) : o.exportDOM(e);
	let { element: u, after: d } = l;
	if (!u) return !1;
	let f = document.createDocumentFragment();
	for (let n = 0; n < s.length; n++) {
		let a = s[n], o = Ec(e, a, f, r);
		!i && I(t) && o && t.extractWithChild(a, r, "html") && (i = !0);
	}
	if (i && !a) {
		if ((Y(u) || _o(u)) && u.append(f), n.append(u), d) {
			let e = d.call(o, u);
			e && (_o(u) ? u.replaceChildren(e) : u.replaceWith(e));
		}
	} else n.append(f);
	return i;
}
var Dc = /* @__PURE__ */ new Set(["STYLE", "SCRIPT"]);
function Oc(e, t, n, r, i = /* @__PURE__ */ new Map(), a) {
	let o = [];
	if (Dc.has(e.nodeName)) return o;
	let s = null, c = function(e, t) {
		let { nodeName: n } = e, r = t._htmlConversions.get(n.toLowerCase()), i = null;
		if (r !== void 0) for (let t of r) {
			let n = t(e);
			n !== null && (i === null || (i.priority || 0) <= (n.priority || 0)) && (i = n);
		}
		return i === null ? null : i.conversion;
	}(e, t), l = c ? c(e) : null, u = null;
	if (l !== null) {
		u = l.after;
		let t = l.node;
		if (s = Array.isArray(t) ? t[t.length - 1] : t, s !== null) {
			for (let [, e] of i) if (s = e(s, a), !s) break;
			s && o.push(...Array.isArray(t) ? t : [s]);
		}
		l.forChild != null && i.set(e.nodeName, l.forChild);
	}
	let d = e.childNodes, f = [], p = (s == null || !q(s)) && (s != null && Gr(s) || r);
	for (let e = 0; e < d.length; e++) f.push(...Oc(d[e], t, n, p, new Map(i), s));
	return u != null && (f = u(f)), yo(e) && (f = kc(e, f, p ? () => {
		let e = new Gi();
		return n.push(e), e;
	} : z)), s == null ? f.length > 0 ? o = o.concat(f) : yo(e) && function(e) {
		return e.nextSibling == null || e.previousSibling == null ? !1 : vo(e.nextSibling) && vo(e.previousSibling);
	}(e) && (o = o.concat(sr())) : I(s) && s.append(...f), o;
}
function kc(e, t, n) {
	let r = e.style.textAlign, i = [], a = [];
	for (let e = 0; e < t.length; e++) {
		let o = t[e];
		if (Gr(o)) r && !o.getFormat() && o.setFormat(r), i.push(o);
		else if (a.push(o), e === t.length - 1 || e < t.length - 1 && Gr(t[e + 1])) {
			let e = n();
			e.setFormat(r), e.append(...a), i.push(e), a = [];
		}
	}
	return i;
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/clipboard/0.35.0/f2fc40441badd66acd2fc55370d9691c77695fb5253696c91db2c6a7d5dbd774/node_modules/@lexical/clipboard/LexicalClipboard.prod.mjs
function Ac(e, ...t) {
	let n = new URL("https://lexical.dev/docs/error"), r = new URLSearchParams();
	r.append("code", e);
	for (let e of t) r.append("v", e);
	throw n.search = r.toString(), Error(`Minified Lexical error #${e}; visit ${n.toString()} for the full message or use the non-minified dev environment for full errors and additional helpful warnings.`);
}
function jc(e, t = k()) {
	return t ?? Ac(166), O(t) && t.isCollapsed() || t.getNodes().length === 0 ? "" : Tc(e, t);
}
function Mc(e, t = k()) {
	return t ?? Ac(166), O(t) && t.isCollapsed() || t.getNodes().length === 0 ? null : JSON.stringify(Lc(e, t));
}
function Nc(e, t) {
	let n = e.getData("text/plain") || e.getData("text/uri-list");
	n != null && t.insertRawText(n);
}
function Pc(e, t, n) {
	let r = e.getData("application/x-lexical-editor");
	if (r) try {
		let e = JSON.parse(r);
		if (e.namespace === n._config.namespace && Array.isArray(e.nodes)) return Fc(n, Rc(e.nodes), t);
	} catch {}
	let i = e.getData("text/html"), a = e.getData("text/plain");
	if (i && a !== i) try {
		return Fc(n, wc(n, new DOMParser().parseFromString(function(e) {
			return window.trustedTypes && window.trustedTypes.createPolicy ? window.trustedTypes.createPolicy("lexical", { createHTML: (e) => e }).createHTML(e) : e;
		}(i), "text/html")), t);
	} catch {}
	let o = a || e.getData("text/uri-list");
	if (o != null) {
		if (O(t)) {
			let e = o.split(/(\r?\n|\t)/);
			e[e.length - 1] === "" && e.pop();
			for (let t = 0; t < e.length; t++) {
				let n = k();
				if (O(n)) {
					let r = e[t];
					r === "\n" || r === "\r\n" ? n.insertParagraph() : r === "	" ? n.insertNodes([Dr()]) : n.insertText(r);
				}
			}
		} else t.insertRawText(o);
	}
}
function Fc(e, t, n) {
	e.dispatchCommand(It, {
		nodes: t,
		selection: n
	}) || (n.insertNodes(t), function(e) {
		if (O(e) && e.isCollapsed()) {
			let t = e.anchor, n = null, r = us(t, "previous");
			if (r) {
				if (Bo(r)) n = r.origin;
				else {
					let e = rs(r, Yo(H(), "next").getFlipped());
					for (let t of e) {
						if (D(t.origin)) {
							n = t.origin;
							break;
						}
						if (I(t.origin) && !t.origin.isInline()) break;
					}
				}
			}
			if (n && D(n)) {
				let t = n.getFormat(), r = n.getStyle();
				e.format === t && e.style === r || (e.format = t, e.style = r, e.dirty = !0);
			}
		}
	}(n));
}
function Ic(e, t, n, r = []) {
	let i = t === null || n.isSelected(t), a = I(n) && n.excludeFromCopy("html"), o = n;
	if (t !== null) {
		let e = To(n);
		e = D(e) && t !== null ? Hs(t, e) : e, o = e;
	}
	let s = I(o) ? o.getChildren() : [], c = function(e) {
		let t = e.exportJSON(), n = e.constructor;
		if (t.type !== n.getType() && Ac(58, n.name), I(e)) {
			let e = t.children;
			Array.isArray(e) || Ac(59, n.name);
		}
		return t;
	}(o);
	if (D(o)) {
		let e = o.__text;
		e.length > 0 ? c.text = e : i = !1;
	}
	for (let r = 0; r < s.length; r++) {
		let a = s[r], o = Ic(e, t, a, c.children);
		!i && I(n) && o && n.extractWithChild(a, t, "clone") && (i = !0);
	}
	if (i && !a) r.push(c);
	else if (Array.isArray(c.children)) for (let e = 0; e < c.children.length; e++) {
		let t = c.children[e];
		r.push(t);
	}
	return i;
}
function Lc(e, t) {
	let n = [], r = H().getChildren();
	for (let i = 0; i < r.length; i++) Ic(e, t, r[i], n);
	return {
		namespace: e._config.namespace,
		nodes: n
	};
}
function Rc(e) {
	let t = [];
	for (let n = 0; n < e.length; n++) {
		let r = e[n], i = bi(r);
		D(i) && Gs(i), t.push(i);
	}
	return t;
}
var zc = null;
async function Bc(e, t, n) {
	if (zc !== null) return !1;
	if (t !== null) return new Promise(((r, i) => {
		e.update((() => {
			r(Vc(e, t, n));
		}));
	}));
	let r = e.getRootElement(), i = e._window || window, a = window.document, o = J(i);
	if (r === null || o === null) return !1;
	let s = a.createElement("span");
	s.style.cssText = "position: fixed; top: -1000px;", s.append(a.createTextNode("#")), r.append(s);
	let c = new Range();
	return c.setStart(s, 0), c.setEnd(s, 1), o.removeAllRanges(), o.addRange(c), new Promise(((t, r) => {
		let i = e.registerCommand(_n, ((r) => (yc(r, ClipboardEvent) && (i(), zc !== null && (window.clearTimeout(zc), zc = null), t(Vc(e, r, n))), !0)), 4);
		zc = window.setTimeout((() => {
			i(), zc = null, t(!1);
		}), 50), a.execCommand("copy"), s.remove();
	}));
}
function Vc(e, t, n) {
	if (n === void 0) {
		let t = J(e._window);
		if (!t) return !1;
		let r = t.anchorNode, i = t.focusNode;
		if (r !== null && i !== null && !sa(e, r, i)) return !1;
		let a = k();
		if (a === null) return !1;
		n = Uc(a);
	}
	t.preventDefault();
	let r = t.clipboardData;
	return r !== null && (Wc(r, n), !0);
}
var Hc = [["text/html", jc], ["application/x-lexical-editor", Mc]];
function Uc(e = k()) {
	let t = { "text/plain": e ? e.getTextContent() : "" };
	if (e) {
		let n = xo();
		for (let [r, i] of Hc) {
			let a = i(n, e);
			a !== null && (t[r] = a);
		}
	}
	return t;
}
function Wc(e, t) {
	for (let n in t) {
		let r = t[n];
		r !== void 0 && e.setData(n, r);
	}
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/react/0.35.0/d1f3909afeeb0e6f4e6b64f79ec8f16a14101737907db044f1316be2259638d7/node_modules/@lexical/react/LexicalContentEditable.prod.mjs
var Gc = typeof window < "u" && window.document !== void 0 && window.document.createElement !== void 0 ? i.useLayoutEffect : i.useEffect;
function Kc({ editor: e, ariaActiveDescendant: t, ariaAutoComplete: n, ariaControls: r, ariaDescribedBy: a, ariaErrorMessage: o, ariaExpanded: s, ariaInvalid: c, ariaLabel: l, ariaLabelledBy: u, ariaMultiline: d, ariaOwns: f, ariaRequired: p, autoCapitalize: m, className: h, id: g, role: _ = "textbox", spellCheck: v = !0, style: ee, tabIndex: y, "data-testid": te, ...b }, ne) {
	let [x, re] = (0, i.useState)(e.isEditable()), ie = (0, i.useCallback)(((t) => {
		t && t.ownerDocument && t.ownerDocument.defaultView ? e.setRootElement(t) : e.setRootElement(null);
	}), [e]), ae = (0, i.useMemo)((() => function(...e) {
		return (t) => {
			e.forEach(((e) => {
				typeof e == "function" ? e(t) : e != null && (e.current = t);
			}));
		};
	}(ne, ie)), [ie, ne]);
	return Gc((() => (re(e.isEditable()), e.registerEditableListener(((e) => {
		re(e);
	})))), [e]), (0, As.jsx)("div", {
		"aria-activedescendant": x ? t : void 0,
		"aria-autocomplete": x ? n : "none",
		"aria-controls": x ? r : void 0,
		"aria-describedby": a,
		...o == null ? {} : { "aria-errormessage": o },
		"aria-expanded": x && _ === "combobox" ? !!s : void 0,
		...c == null ? {} : { "aria-invalid": c },
		"aria-label": l,
		"aria-labelledby": u,
		"aria-multiline": d,
		"aria-owns": x ? f : void 0,
		"aria-readonly": !x || void 0,
		"aria-required": p,
		autoCapitalize: m,
		className: h,
		contentEditable: x,
		"data-testid": te,
		id: g,
		ref: ae,
		role: _,
		spellCheck: v,
		style: ee,
		tabIndex: y,
		...b
	});
}
var qc = (0, i.forwardRef)(Kc);
function Jc(e) {
	return e.getEditorState().read(Ps(e.isComposing()));
}
var Yc = (0, i.forwardRef)(Xc);
function Xc(e, t) {
	let { placeholder: n, ...r } = e, [i] = s();
	return (0, As.jsxs)(As.Fragment, { children: [(0, As.jsx)(qc, {
		editor: i,
		...r,
		ref: t
	}), n != null && (0, As.jsx)(Zc, {
		editor: i,
		content: n
	})] });
}
function Zc({ content: e, editor: t }) {
	let n = function(e) {
		let [t, n] = (0, i.useState)((() => Jc(e)));
		return Gc((() => {
			function t() {
				let t = Jc(e);
				n(t);
			}
			return t(), oc(e.registerUpdateListener((() => {
				t();
			})), e.registerEditableListener((() => {
				t();
			})));
		}), [e]), t;
	}(t), [r, a] = (0, i.useState)(t.isEditable());
	if ((0, i.useLayoutEffect)((() => (a(t.isEditable()), t.registerEditableListener(((e) => {
		a(e);
	})))), [t]), !n) return null;
	let o = null;
	return typeof e == "function" ? o = e(r) : e !== null && (o = e), o === null ? null : (0, As.jsx)("div", {
		"aria-hidden": !0,
		children: o
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/history/0.35.0/913c974db7ddaec686352fefdbaf6f53e63c594fc561414a070513565761fd2b/node_modules/@lexical/history/LexicalHistory.prod.mjs
var Qc = 0, $c = 1, el = 2, tl = 0, nl = 1, rl = 2, il = 3, al = 4;
function ol(e, t, n, r, i) {
	if (e === null || n.size === 0 && r.size === 0 && !i) return tl;
	let a = t._selection, o = e._selection;
	if (i) return nl;
	if (!(O(a) && O(o) && o.isCollapsed() && a.isCollapsed())) return tl;
	let s = function(e, t, n) {
		let r = e._nodeMap, i = [];
		for (let e of t) {
			let t = r.get(e);
			t !== void 0 && i.push(t);
		}
		for (let [e, t] of n) {
			if (!t) continue;
			let n = r.get(e);
			n === void 0 || R(n) || i.push(n);
		}
		return i;
	}(t, n, r);
	if (s.length === 0) return tl;
	if (s.length > 1) {
		let n = t._nodeMap, r = n.get(a.anchor.key), i = n.get(o.anchor.key);
		return r && i && !e._nodeMap.has(r.__key) && D(r) && r.__text.length === 1 && a.anchor.offset === 1 ? rl : tl;
	}
	let c = s[0], l = e._nodeMap.get(c.__key);
	if (!D(l) || !D(c) || l.__mode !== c.__mode) return tl;
	let u = l.__text, d = c.__text;
	if (u === d) return tl;
	let f = a.anchor, p = o.anchor;
	if (f.key !== p.key || f.type !== "text") return tl;
	let m = f.offset, h = p.offset, g = d.length - u.length;
	return g === 1 && h === m - 1 ? rl : g === -1 && h === m + 1 ? il : g === -1 && h === m ? al : tl;
}
function sl(e, t) {
	let n = Date.now(), r = tl;
	return (i, a, o, s, c, l) => {
		let u = Date.now();
		if (l.has("historic")) return r = tl, n = u, el;
		let d = ol(i, a, s, c, e.isComposing()), f = (() => {
			let f = o === null || o.editor === e, p = l.has(Ri);
			if (!p && f && l.has("history-merge")) return Qc;
			if (i === null) return $c;
			let m = a._selection;
			return s.size > 0 || c.size > 0 ? !1 === p && d !== tl && d === r && u < n + t && f || s.size === 1 && function(e, t, n) {
				let r = t._nodeMap.get(e), i = n._nodeMap.get(e), a = t._selection, o = n._selection;
				return !(O(a) && O(o) && a.anchor.type === "element" && a.focus.type === "element" && o.anchor.type === "text" && o.focus.type === "text" || !D(r) || !D(i) || r.__parent !== i.__parent) && JSON.stringify(t.read((() => r.exportJSON()))) === JSON.stringify(n.read((() => i.exportJSON())));
			}(Array.from(s)[0], i, a) ? Qc : $c : m === null ? el : Qc;
		})();
		return n = u, r = d, f;
	};
}
function cl(e) {
	e.undoStack = [], e.redoStack = [], e.current = null;
}
function ll(e, t, n) {
	let r = sl(e, n);
	return oc(e.registerCommand(qt, (() => (function(e, t) {
		let n = t.redoStack, r = t.undoStack;
		if (r.length !== 0) {
			let i = t.current, a = r.pop();
			i !== null && (n.push(i), e.dispatchCommand(Sn, !0)), r.length === 0 && e.dispatchCommand(Cn, !1), t.current = a || null, a && a.editor.setEditorState(a.editorState, { tag: "historic" });
		}
	}(e, t), !0)), 0), e.registerCommand(Jt, (() => (function(e, t) {
		let n = t.redoStack, r = t.undoStack;
		if (n.length !== 0) {
			let i = t.current;
			i !== null && (r.push(i), e.dispatchCommand(Cn, !0));
			let a = n.pop();
			n.length === 0 && e.dispatchCommand(Sn, !1), t.current = a || null, a && a.editor.setEditorState(a.editorState, { tag: "historic" });
		}
	}(e, t), !0)), 0), e.registerCommand(bn, (() => (cl(t), !1)), 0), e.registerCommand(xn, (() => (cl(t), e.dispatchCommand(Sn, !1), e.dispatchCommand(Cn, !1), !0)), 0), e.registerUpdateListener((({ editorState: n, prevEditorState: i, dirtyLeaves: a, dirtyElements: o, tags: s }) => {
		let c = t.current, l = t.redoStack, u = t.undoStack, d = c === null ? null : c.editorState;
		if (c !== null && n === d) return;
		let f = r(i, n, c, a, o, s);
		if (f === $c) l.length !== 0 && (t.redoStack = [], e.dispatchCommand(Sn, !1)), c !== null && (u.push({ ...c }), e.dispatchCommand(Cn, !0));
		else if (f === el) return;
		t.current = {
			editor: e,
			editorState: n
		};
	})));
}
function ul() {
	return {
		current: null,
		redoStack: [],
		undoStack: []
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/react/0.35.0/d1f3909afeeb0e6f4e6b64f79ec8f16a14101737907db044f1316be2259638d7/node_modules/@lexical/react/LexicalHistoryPlugin.prod.mjs
function dl({ delay: e, externalHistoryState: t }) {
	let [n] = s();
	return function(e, t, n = 1e3) {
		let r = (0, i.useMemo)((() => t || ul()), [t]);
		(0, i.useEffect)((() => ll(e, r, n)), [
			n,
			e,
			r
		]);
	}(n, t, e), null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/react/0.35.0/d1f3909afeeb0e6f4e6b64f79ec8f16a14101737907db044f1316be2259638d7/node_modules/@lexical/react/LexicalErrorBoundary.prod.mjs
function fl(e, t) {
	return fl = Object.setPrototypeOf ? Object.setPrototypeOf.bind() : function(e, t) {
		return e.__proto__ = t, e;
	}, fl(e, t);
}
var pl = { error: null }, ml = function(e) {
	var t, n;
	function r() {
		for (var t, n = arguments.length, r = Array(n), i = 0; i < n; i++) r[i] = arguments[i];
		return (t = e.call.apply(e, [this].concat(r)) || this).state = pl, t.resetErrorBoundary = function() {
			for (var e, n = arguments.length, r = Array(n), i = 0; i < n; i++) r[i] = arguments[i];
			t.props.onReset == null || (e = t.props).onReset.apply(e, r), t.reset();
		}, t;
	}
	n = e, (t = r).prototype = Object.create(n.prototype), t.prototype.constructor = t, fl(t, n), r.getDerivedStateFromError = function(e) {
		return { error: e };
	};
	var a = r.prototype;
	return a.reset = function() {
		this.setState(pl);
	}, a.componentDidCatch = function(e, t) {
		var n, r;
		(n = (r = this.props).onError) == null || n.call(r, e, t);
	}, a.componentDidUpdate = function(e, t) {
		var n, r, i, a, o = this.state.error, s = this.props.resetKeys;
		o !== null && t.error !== null && ((i = e.resetKeys) === void 0 && (i = []), (a = s) === void 0 && (a = []), i.length !== a.length || i.some((function(e, t) {
			return !Object.is(e, a[t]);
		}))) && ((n = (r = this.props).onResetKeysChange) == null || n.call(r, e.resetKeys, s), this.reset());
	}, a.render = function() {
		var e = this.state.error, t = this.props, n = t.fallbackRender, r = t.FallbackComponent, a = t.fallback;
		if (e !== null) {
			var o = {
				error: e,
				resetErrorBoundary: this.resetErrorBoundary
			};
			if (i.isValidElement(a)) return a;
			if (typeof n == "function") return n(o);
			if (r) return i.createElement(r, o);
			throw Error("react-error-boundary requires either a fallback, fallbackRender, or FallbackComponent prop");
		}
		return this.props.children;
	}, r;
}(i.Component);
function hl({ children: e, onError: t }) {
	return (0, As.jsx)(ml, {
		fallback: (0, As.jsx)("div", {
			style: {
				border: "1px solid #f00",
				color: "#f00",
				padding: "8px"
			},
			children: "An error was thrown."
		}),
		onError: t,
		children: e
	});
}
export { c as $, Wt as $t, Ps as A, Bi as At, nn as B, yn as Bt, Us as C, Ut as Ct, Xs as D, O as Dt, Ws as E, Lt as Et, mn as F, zt as Ft, Tn as G, Ft as Gt, z as H, Li as Ht, Ha as I, Fr as It, dn as J, R as Jt, Q as K, so as Kt, Jt as L, Ht as Lt, vn as M, ki as Mt, gr as N, Ue as Nt, Vs as O, _a as Ot, on as P, la as Pt, un as Q, T as Qt, cn as R, Vt as Rt, pc as S, D as St, qs as T, V as Tt, sr as U, qr as Ut, ln as V, qa as Vt, jo as W, U as Wt, Xi as X, wa as Xt, _n as Y, go as Yt, fn as Z, Dr as Zt, uc as _, pn as _n, Qt as _t, Pc as a, Or as an, zi as at, fc as b, o as bn, tt as bt, Nc as c, Rt as cn, sn as ct, hc as d, Vi as dn, E as dt, L as en, Ji as et, yc as f, k as fn, eo as ft, dc as g, Y as gn, H as gt, gc as h, Mi as hn, Gr as ht, Yc as i, ra as in, rr as it, ks as j, Bt as jt, $s as k, en as kt, Cc as l, Xt as ln, Ki as lt, bc as m, Gt as mn, Yt as mt, dl as n, ho as nn, ii as nt, Bc as o, q as on, rn as ot, Sc as p, qt as pn, hn as pt, Cn as q, Kt as qt, ul as r, wn as rn, an as rt, jc as s, Yo as sn, Eo as st, hl as t, ds as tn, cr as tt, vc as u, tn as un, oa as ut, oc as v, s as vn, $ as vt, Rs as w, ji as wt, mc as x, Sn as xt, lc as y, a as yn, Jr as yt, Ao as z, I as zt };
