import { a as e, r as t } from "./rolldown-runtime-DUcC5eAW.js";
import { t as n } from "./react-BYqkIS_q.js";
import { t as r } from "./jsx-runtime-C0KsAkZQ.js";
// ../../../../../.local/share/pnpm/store/v11/links/@/dequal/2.0.3/9b5133530171b3f5834fc6daef4f201fdb414fc35bda1e6865305a17b415b237/node_modules/dequal/dist/index.mjs
var i = Object.prototype.hasOwnProperty;
function a(e, t, n) {
	for (n of e.keys()) if (o(n, t)) return n;
}
function o(e, t) {
	var n, r, s;
	if (e === t) return !0;
	if (e && t && (n = e.constructor) === t.constructor) {
		if (n === Date) return e.getTime() === t.getTime();
		if (n === RegExp) return e.toString() === t.toString();
		if (n === Array) {
			if ((r = e.length) === t.length) for (; r-- && o(e[r], t[r]););
			return r === -1;
		}
		if (n === Set) {
			if (e.size !== t.size) return !1;
			for (r of e) if (s = r, s && typeof s == "object" && (s = a(t, s), !s) || !t.has(s)) return !1;
			return !0;
		}
		if (n === Map) {
			if (e.size !== t.size) return !1;
			for (r of e) if (s = r[0], s && typeof s == "object" && (s = a(t, s), !s) || !o(r[1], t.get(s))) return !1;
			return !0;
		}
		if (n === ArrayBuffer) e = new Uint8Array(e), t = new Uint8Array(t);
		else if (n === DataView) {
			if ((r = e.byteLength) === t.byteLength) for (; r-- && e.getInt8(r) === t.getInt8(r););
			return r === -1;
		}
		if (ArrayBuffer.isView(e)) {
			if ((r = e.byteLength) === t.byteLength) for (; r-- && e[r] === t[r];);
			return r === -1;
		}
		if (!n || typeof e == "object") {
			for (n in r = 0, e) if (i.call(e, n) && ++r && !i.call(t, n) || !(n in t) || !o(e[n], t[n])) return !1;
			return Object.keys(t).length === r;
		}
	}
	return e !== e && t !== t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/react/0.35.0/d1f3909afeeb0e6f4e6b64f79ec8f16a14101737907db044f1316be2259638d7/node_modules/@lexical/react/LexicalComposerContext.prod.mjs
var s = /* @__PURE__ */ e(n(), 1), c = (0, s.createContext)(null);
function l(e, t) {
	let n = null;
	return e != null && (n = e[1]), { getTheme: function() {
		return t ?? (n == null ? null : n.getTheme());
	} };
}
function u() {
	let e = (0, s.useContext)(c);
	return e ?? function(e, ...t) {
		let n = new URL("https://lexical.dev/docs/error"), r = new URLSearchParams();
		r.append("code", e);
		for (let e of t) r.append("v", e);
		throw n.search = r.toString(), Error(`Minified Lexical error #${e}; visit ${n.toString()} for the full message or use the non-minified dev environment for full errors and additional helpful warnings.`);
	}(8), e;
}
// ../../../../../.local/share/pnpm/store/v11/links/@/lexical/0.35.0/9adf9f5aeee923fa8ecaeca56d2a445da8f6a34df8a28444e6f89770e3615572/node_modules/lexical/Lexical.prod.mjs
var d = /* @__PURE__ */ t({
	$addUpdateTag: () => no,
	$applyNodeReplacement: () => lo,
	$caretFromPoint: () => ps,
	$caretRangeFromSelection: () => _s,
	$cloneWithProperties: () => Oo,
	$comparePointCaretNext: () => cs,
	$copyNode: () => co,
	$create: () => Po,
	$createLineBreakNode: () => lr,
	$createNodeSelection: () => Xr,
	$createParagraphNode: () => B,
	$createPoint: () => Mr,
	$createRangeSelection: () => Yr,
	$createRangeSelectionFromDom: () => Zr,
	$createTabNode: () => kr,
	$createTextNode: () => D,
	$extendCaretToRange: () => is,
	$getAdjacentChildCaret: () => es,
	$getAdjacentNode: () => Ya,
	$getAdjacentSiblingOrParentSiblingCaret: () => Es,
	$getCaretInDirection: () => Cs,
	$getCaretRange: () => os,
	$getCaretRangeInDirection: () => ws,
	$getCharacterOffsets: () => zr,
	$getChildCaret: () => Qo,
	$getChildCaretAtIndex: () => Ts,
	$getChildCaretOrSelf: () => $o,
	$getCollapsedCaretRange: () => as,
	$getCommonAncestor: () => fs,
	$getCommonAncestorResultBranchOrder: () => ls,
	$getEditor: () => wo,
	$getNearestNodeFromDOMNode: () => Ea,
	$getNearestRootOrShadowRoot: () => so,
	$getNodeByKey: () => H,
	$getNodeByKeyOrThrow: () => fo,
	$getPreviousSelection: () => $r,
	$getRoot: () => U,
	$getSelection: () => A,
	$getSiblingCaret: () => Q,
	$getState: () => He,
	$getStateChange: () => Ue,
	$getTextContent: () => si,
	$getTextNodeOffset: () => Xo,
	$getTextPointCaret: () => Yo,
	$getTextPointCaretSlice: () => Zo,
	$getWritableNodeState: () => qe,
	$hasAncestor: () => io,
	$hasUpdateTag: () => to,
	$insertNodes: () => oi,
	$isBlockElementNode: () => qr,
	$isChildCaret: () => Z,
	$isDecoratorNode: () => R,
	$isElementNode: () => L,
	$isExtendableTextPointCaret: () => Ss,
	$isInlineElementOrDecoratorNode: () => oo,
	$isLeafNode: () => ya,
	$isLineBreakNode: () => ur,
	$isNodeCaret: () => Wo,
	$isNodeSelection: () => Lr,
	$isParagraphNode: () => Xi,
	$isRangeSelection: () => k,
	$isRootNode: () => z,
	$isRootOrShadowRoot: () => J,
	$isSiblingCaret: () => Go,
	$isTabNode: () => Ar,
	$isTextNode: () => O,
	$isTextPointCaret: () => Uo,
	$isTextPointCaretSlice: () => rs,
	$isTokenOrSegmented: () => ma,
	$isTokenOrTab: () => pa,
	$nodesOfType: () => qa,
	$normalizeCaret: () => $,
	$normalizeSelection__EXPERIMENTAL: () => rt,
	$onUpdate: () => ro,
	$parseSerializedNode: () => Si,
	$removeTextFromCaretRange: () => xs,
	$rewindSiblingCaret: () => vs,
	$selectAll: () => Wa,
	$setCompositionKey: () => V,
	$setPointFromCaret: () => ms,
	$setSelection: () => W,
	$setSelectionFromCaretRange: () => hs,
	$setState: () => We,
	$splitAtPointCaretNext: () => ks,
	$splitNode: () => _o,
	$updateRangeSelectionFromCaretRange: () => gs,
	ArtificialNode__DO_NOT_USE: () => qi,
	BLUR_COMMAND: () => Dn,
	CAN_REDO_COMMAND: () => wn,
	CAN_UNDO_COMMAND: () => Tn,
	CLEAR_EDITOR_COMMAND: () => Sn,
	CLEAR_HISTORY_COMMAND: () => Cn,
	CLICK_COMMAND: () => zt,
	COLLABORATION_TAG: () => Ui,
	COMMAND_PRIORITY_CRITICAL: () => 4,
	COMMAND_PRIORITY_EDITOR: () => 0,
	COMMAND_PRIORITY_HIGH: () => 3,
	COMMAND_PRIORITY_LOW: () => 1,
	COMMAND_PRIORITY_NORMAL: () => 2,
	CONTROLLED_TEXT_INSERTION_COMMAND: () => Ut,
	COPY_COMMAND: () => yn,
	CUT_COMMAND: () => bn,
	DELETE_CHARACTER_COMMAND: () => Bt,
	DELETE_LINE_COMMAND: () => qt,
	DELETE_WORD_COMMAND: () => Kt,
	DRAGEND_COMMAND: () => vn,
	DRAGOVER_COMMAND: () => _n,
	DRAGSTART_COMMAND: () => gn,
	DROP_COMMAND: () => mn,
	DecoratorNode: () => Ni,
	ElementNode: () => ji,
	FOCUS_COMMAND: () => En,
	FORMAT_ELEMENT_COMMAND: () => hn,
	FORMAT_TEXT_COMMAND: () => Jt,
	HISTORIC_TAG: () => zi,
	HISTORY_MERGE_TAG: () => Vi,
	HISTORY_PUSH_TAG: () => Bi,
	INDENT_CONTENT_COMMAND: () => fn,
	INSERT_LINE_BREAK_COMMAND: () => Vt,
	INSERT_PARAGRAPH_COMMAND: () => Ht,
	INSERT_TAB_COMMAND: () => dn,
	INTERNAL_$isBlock: () => X,
	IS_ALL_FORMATTING: () => fe,
	IS_BOLD: () => 1,
	IS_CODE: () => 16,
	IS_HIGHLIGHT: () => 128,
	IS_ITALIC: () => 2,
	IS_STRIKETHROUGH: () => 4,
	IS_SUBSCRIPT: () => 32,
	IS_SUPERSCRIPT: () => 64,
	IS_UNDERLINE: () => 8,
	KEY_ARROW_DOWN_COMMAND: () => rn,
	KEY_ARROW_LEFT_COMMAND: () => en,
	KEY_ARROW_RIGHT_COMMAND: () => Qt,
	KEY_ARROW_UP_COMMAND: () => nn,
	KEY_BACKSPACE_COMMAND: () => sn,
	KEY_DELETE_COMMAND: () => ln,
	KEY_DOWN_COMMAND: () => Zt,
	KEY_ENTER_COMMAND: () => an,
	KEY_ESCAPE_COMMAND: () => cn,
	KEY_MODIFIER_COMMAND: () => On,
	KEY_SPACE_COMMAND: () => on,
	KEY_TAB_COMMAND: () => un,
	LineBreakNode: () => sr,
	MOVE_TO_END: () => $t,
	MOVE_TO_START: () => tn,
	NODE_STATE_KEY: () => "$",
	OUTDENT_CONTENT_COMMAND: () => pn,
	PASTE_COMMAND: () => Wt,
	PASTE_TAG: () => Hi,
	ParagraphNode: () => Ji,
	REDO_COMMAND: () => Xt,
	REMOVE_TEXT_COMMAND: () => Gt,
	RootNode: () => Pi,
	SELECTION_CHANGE_COMMAND: () => Lt,
	SELECTION_INSERT_CLIPBOARD_NODES_COMMAND: () => Rt,
	SELECT_ALL_COMMAND: () => xn,
	SKIP_COLLAB_TAG: () => Wi,
	SKIP_DOM_SELECTION_TAG: () => Ki,
	SKIP_SCROLL_INTO_VIEW_TAG: () => Gi,
	TEXT_TYPE_TO_FORMAT: () => C,
	TabNode: () => Or,
	TextNode: () => vr,
	UNDO_COMMAND: () => Yt,
	buildImportMap: () => ar,
	createCommand: () => E,
	createEditor: () => Qi,
	createSharedNodeState: () => Ge,
	createState: () => Ve,
	flipDirection: () => zo,
	getDOMOwnerDocument: () => eo,
	getDOMSelection: () => ho,
	getDOMSelectionFromTarget: () => go,
	getDOMTextNode: () => _a,
	getEditorPropertyFromDOMNode: () => fa,
	getNearestEditorFromDOMNode: () => da,
	getRegisteredNode: () => aa,
	getRegisteredNodeOrThrow: () => ia,
	getStaticNodeConfig: () => No,
	isBlockDomNode: () => So,
	isCurrentlyReadOnlyMode: () => mi,
	isDOMDocumentNode: () => ga,
	isDOMNode: () => yo,
	isDOMTextNode: () => ha,
	isDOMUnmanaged: () => jo,
	isDocumentFragment: () => bo,
	isExactShortcutMatch: () => G,
	isHTMLAnchorElement: () => vo,
	isHTMLElement: () => Y,
	isInlineDomNode: () => xo,
	isLexicalEditor: () => ua,
	isModifierMatch: () => za,
	isSelectionCapturedInDecoratorInput: () => ca,
	isSelectionWithinEditor: () => la,
	makeStepwiseIterator: () => ss,
	removeFromParent: () => xa,
	resetRandomKey: () => ra,
	setDOMUnmanaged: () => Ao,
	setNodeIndentFromDOM: () => ko
});
function f(e, ...t) {
	let n = new URL("https://lexical.dev/docs/error"), r = new URLSearchParams();
	r.append("code", e);
	for (let e of t) r.append("v", e);
	throw n.search = r.toString(), Error(`Minified Lexical error #${e}; visit ${n.toString()} for the full message or use the non-minified dev environment for full errors and additional helpful warnings.`);
}
var p = typeof window < "u" && window.document !== void 0 && window.document.createElement !== void 0, m = p && "documentMode" in document ? document.documentMode : null, h = p && /Mac|iPod|iPhone|iPad/.test(navigator.platform), g = p && /^(?!.*Seamonkey)(?=.*Firefox).*/i.test(navigator.userAgent), _ = !(!p || !("InputEvent" in window) || m) && "getTargetRanges" in new window.InputEvent("input"), v = p && /Version\/[\d.]+.*Safari/.test(navigator.userAgent), y = p && /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream, b = p && /Android/.test(navigator.userAgent), x = p && /^(?=.*Chrome).*/i.test(navigator.userAgent), ee = p && b && x, te = p && /AppleWebKit\/[\d.]+/.test(navigator.userAgent) && !x;
function S(...e) {
	let t = [];
	for (let n of e) if (n && typeof n == "string") for (let [e] of n.matchAll(/\S+/g)) t.push(e);
	return t;
}
var ne = 1, re = 3, ie = 9, ae = 11, oe = 0, se = 1, ce = 2, le = 0, ue = 1, de = 2, fe = 2047, pe = 1, me = 2, he = 3, ge = 4, _e = 5, ve = 6, ye = v || y || te ? "\xA0" : "​", be = "\n\n", xe = g ? "\xA0" : ye, C = {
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
}, Se = {
	directionless: 1,
	unmergeable: 2
}, Ce = {
	center: me,
	end: ve,
	justify: ge,
	left: pe,
	right: he,
	start: _e
}, we = {
	[me]: "center",
	[ve]: "end",
	[ge]: "justify",
	[pe]: "left",
	[he]: "right",
	[_e]: "start"
}, Te = {
	normal: 0,
	segmented: 2,
	token: 1
}, Ee = {
	[le]: "normal",
	[de]: "segmented",
	[ue]: "token"
}, De = "$config";
function Oe(e, t, n, r, i, a) {
	let o = e.getFirstChild();
	for (; o !== null;) {
		let e = o.__key;
		o.__parent === t && (L(o) && Oe(o, e, n, r, i, a), n.has(e) || a.delete(e), i.push(e)), o = o.getNextSibling();
	}
}
var ke = 100, Ae = !1, je = 0;
function Me(e) {
	je = e.timeStamp;
}
function Ne(e, t, n) {
	let r = e.nodeName === "BR", i = t.__lexicalLineBreak;
	return i && (e === i || r && e.previousSibling === i) || r && Ta(e, n) !== void 0;
}
function Pe(e, t, n) {
	let r = ho(q(n)), i = null, a = null;
	r !== null && r.anchorNode === e && (i = r.anchorOffset, a = r.focusOffset);
	let o = e.nodeValue;
	o !== null && Ia(t, o, i, a, !1);
}
function Fe(e, t, n) {
	if (k(e)) {
		let t = e.anchor.getNode();
		if (t.is(n) && e.format !== t.getFormat()) return !1;
	}
	return ha(t) && n.isAttached();
}
function Ie(e, t, n, r) {
	for (let i = e; i && !jo(i); i = $a(i)) {
		let e = Ta(i, t);
		if (e !== void 0) {
			let t = H(e, n);
			if (t) return R(t) || !Y(i) ? void 0 : [i, t];
		} else if (i === r) return [r, ka(n)];
	}
}
function Le(e, t, n) {
	Ae = !0;
	let r = performance.now() - je > ke;
	try {
		I(e, (() => {
			let i = A() || function(e) {
				return e.getEditorState().read((() => {
					let e = A();
					return e === null ? null : e.clone();
				}));
			}(e), a = /* @__PURE__ */ new Map(), o = e.getRootElement(), s = e._editorState, c = e._blockCursorElement, l = !1, u = "";
			for (let n = 0; n < t.length; n++) {
				let d = t[n], f = d.type, p = d.target, m = Ie(p, e, s, o);
				if (!m) continue;
				let [h, _] = m;
				if (f === "characterData") r && O(_) && ha(p) && Fe(i, p, _) && Pe(p, _, e);
				else if (f === "childList") {
					l = !0;
					let t = d.addedNodes;
					for (let n = 0; n < t.length; n++) {
						let r = t[n], i = wa(r), a = r.parentNode;
						if (a != null && r !== c && i === null && !Ne(r, a, e)) {
							if (g) {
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
							(Ne(r, p, e) || c === r) && (p.appendChild(r), t++);
						}
						r !== t && a.set(h, _);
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
						a == null || n.nodeName !== "BR" || Ne(n, i, e) || a.removeChild(n);
					}
				}
				n.takeRecords();
			}
			i !== null && (l && W(i), g && Xa(e) && i.insertRawText(u));
		}));
	} finally {
		Ae = !1;
	}
}
function Re(e) {
	let t = e._observer;
	t !== null && Le(e, t.takeRecords(), t);
}
function ze(e) {
	(function(e) {
		je === 0 && q(e).addEventListener("textInput", Me, !0);
	})(e), e._observer = new MutationObserver(((t, n) => {
		Le(e, t, n);
	}));
}
var Be = class {
	constructor(e, t) {
		this.key = e, this.parse = t.parse.bind(t), this.unparse = (t.unparse || Xe).bind(t), this.isEqual = (t.isEqual || Object.is).bind(t), this.defaultValue = this.parse(void 0);
	}
};
function Ve(e, t) {
	return new Be(e, t);
}
function He(e, t, n = "latest") {
	let r = (n === "latest" ? e.getLatest() : e).__state;
	return r ? r.getValue(t) : t.defaultValue;
}
function Ue(e, t, n) {
	let r = He(e, n, "direct"), i = He(t, n, "direct");
	return n.isEqual(r, i) ? null : [r, i];
}
function We(e, t, n) {
	let r;
	if (P(), typeof n == "function") {
		let i = e.getLatest(), a = He(i, t);
		if (r = n(a), t.isEqual(a, r)) return i;
	} else r = n;
	let i = e.getWritable();
	return qe(i).updateFromKnown(t, r), i;
}
function Ge(e) {
	let t = /* @__PURE__ */ new Map(), n = /* @__PURE__ */ new Set();
	for (let r = typeof e == "function" ? e : e.replace; r.prototype && r.prototype.getType !== void 0; r = Object.getPrototypeOf(r)) {
		let { ownNodeConfig: e } = No(r);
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
var Ke = class e {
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
		return Ye(e) && (t.$ = e), t;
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
		r.has(e) || i && n in i || (i && (delete i[n], this.unknownState = Ye(i)), this.size++), r.set(e, t);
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
function qe(e) {
	let t = e.getWritable(), n = t.__state ? t.__state.getWritable(t) : new Ke(t, Je(t));
	return t.__state = n, n;
}
function Je(e) {
	return e.__state ? e.__state.sharedNodeState : ia(wo(), e.getType()).sharedNodeState;
}
function Ye(e) {
	if (e) for (let t in e) return e;
}
function Xe(e) {
	return e;
}
function Ze(e, t, n) {
	for (let [r, i] of t.knownState) {
		if (e.has(r.key)) continue;
		e.add(r.key);
		let t = n ? n.getValue(r) : r.defaultValue;
		if (t !== i && !r.isEqual(t, i)) return !0;
	}
	return !1;
}
function Qe(e, t, n) {
	let { unknownState: r } = t, i = n ? n.unknownState : void 0;
	if (r) {
		for (let [t, n] of Object.entries(r)) if (!e.has(t) && (e.add(t), n !== (i ? i[t] : void 0))) return !0;
	}
	return !1;
}
function $e(e, t) {
	let n = e.__state;
	return n && n.node === e ? n.getWritable(t) : n;
}
function et(e, t) {
	let n = e.__mode, r = e.__format, i = e.__style, a = t.__mode, o = t.__format, s = t.__style, c = e.__state, l = t.__state;
	return (n === null || n === a) && (r === null || r === o) && (i === null || i === s) && (e.__state === null || c === l || function(e, t) {
		if (e === t) return !0;
		if (e && t && e.size !== t.size) return !1;
		let n = /* @__PURE__ */ new Set();
		return !(e && Ze(n, e, t) || t && Ze(n, t, e) || e && Qe(n, e, t) || t && Qe(n, t, e));
	}(c, l));
}
function tt(e, t) {
	let n = e.mergeWithSibling(t), r = F()._normalizedNodes;
	return r.add(e.__key), r.add(t.__key), n;
}
function nt(e) {
	let t, n, r = e;
	if (r.__text !== "" || !r.isSimpleText() || r.isUnmergeable()) {
		for (; (t = r.getPreviousSibling()) !== null && O(t) && t.isSimpleText() && !t.isUnmergeable();) {
			if (t.__text !== "") {
				if (et(t, r)) {
					r = tt(t, r);
					break;
				}
				break;
			}
			t.remove();
		}
		for (; (n = r.getNextSibling()) !== null && O(n) && n.isSimpleText() && !n.isUnmergeable();) {
			if (n.__text !== "") {
				if (et(r, n)) {
					r = tt(r, n);
					break;
				}
				break;
			}
			n.remove();
		}
	} else r.remove();
}
function rt(e) {
	return it(e.anchor), it(e.focus), e;
}
function it(e) {
	for (; e.type === "element";) {
		let t = e.getNode(), n = e.offset, r, i;
		if (n === t.getChildrenSize() ? (r = t.getChildAtIndex(n - 1), i = !0) : (r = t.getChildAtIndex(n), i = !1), O(r)) {
			e.set(r.__key, i ? r.getTextContentSize() : 0, "text", !0);
			break;
		}
		if (!L(r)) break;
		e.set(r.__key, i ? r.getChildrenSize() : 0, "element", !0);
	}
}
var at, w, ot, st, ct, lt, ut, dt, ft, pt, T = "", mt = null, ht = "", gt = "", _t = !1, vt = !1;
function yt(e, t) {
	let n = ut.get(e);
	if (t !== null) {
		let n = It(e);
		n.parentNode === t && t.removeChild(n);
	}
	if (dt.has(e) || w._keyToDOMMap.delete(e), L(n)) {
		let e = jt(n, ut);
		bt(e, 0, e.length - 1, null);
	}
	n !== void 0 && Ka(pt, ot, st, n, "destroyed");
}
function bt(e, t, n, r) {
	let i = t;
	for (; i <= n; ++i) {
		let t = e[i];
		t !== void 0 && yt(t, r);
	}
}
function xt(e, t) {
	e.setProperty("text-align", t);
}
var St = "40px";
function Ct(e, t) {
	let n = at.theme.indent;
	if (typeof n == "string") {
		let r = e.classList.contains(n);
		t > 0 && !r ? e.classList.add(n) : t < 1 && r && e.classList.remove(n);
	}
	let r = getComputedStyle(e).getPropertyValue("--lexical-indent-base-value") || St;
	e.style.setProperty("padding-inline-start", t === 0 ? "" : `calc(${t} * ${r})`);
}
function wt(e, t) {
	let n = e.style;
	t === 0 ? xt(n, "") : t === pe ? xt(n, "left") : t === me ? xt(n, "center") : t === he ? xt(n, "right") : t === ge ? xt(n, "justify") : t === _e ? xt(n, "start") : t === ve && xt(n, "end");
}
function Tt(e, t) {
	let n = function(e) {
		let t = e.__dir;
		if (t !== null) return t;
		if (z(e)) return null;
		let n = e.getParentOrThrow();
		return z(n) && n.__dir === null ? "auto" : null;
	}(t);
	n === null ? e.removeAttribute("dir") : e.dir = n;
}
function Et(e, t) {
	let n = dt.get(e);
	n === void 0 && f(60);
	let r = n.createDOM(at, w);
	if (function(e, t, n) {
		let r = n._keyToDOMMap;
		(function(e, t, n) {
			let r = `__lexicalKey_${t._key}`;
			e[r] = n;
		})(t, n, e), r.set(e, t);
	}(e, r, w), O(n) ? r.setAttribute("data-lexical-text", "true") : R(n) && r.setAttribute("data-lexical-decorator", "true"), L(n)) {
		let e = n.__indent, t = n.__size;
		if (Tt(r, n), e !== 0 && Ct(r, e), t !== 0) {
			let e = t - 1;
			Dt(jt(n, dt), n, 0, e, n.getDOMSlot(r));
		}
		let i = n.__format;
		i !== 0 && wt(r, i), n.isInline() || kt(null, n, r), Za(n) && (T += be, gt += be);
	} else {
		let t = n.getTextContent();
		if (R(n)) {
			let t = n.decorate(w, at);
			t !== null && Nt(e, t), r.contentEditable = "false";
		}
		T += t, gt += t;
	}
	return t !== null && t.insertChild(r), Ka(pt, ot, st, n, "created"), r;
}
function Dt(e, t, n, r, i) {
	let a = T;
	T = "";
	let o = n;
	for (; o <= r; ++o) {
		Et(e[o], i);
		let t = dt.get(e[o]);
		t !== null && O(t) && (mt === null && (mt = t.getFormat()), ht === "" && (ht = t.getStyle()));
	}
	Za(t) && (T += be), i.element.__lexicalTextContent = T, T = a + T;
}
function Ot(e, t) {
	if (e) {
		let n = e.__last;
		if (n) {
			let e = t.get(n);
			if (e) return ur(e) ? "line-break" : R(e) && e.isInline() ? "decorator" : null;
		}
		return "empty";
	}
	return null;
}
function kt(e, t, n) {
	let r = Ot(e, ut), i = Ot(t, dt);
	r !== i && t.getDOMSlot(n).setManagedLineBreak(i);
}
function At(e, t, n) {
	var r;
	mt = null, ht = "", function(e, t, n) {
		let r = T, i = e.__size, a = t.__size;
		T = "";
		let o = n.element;
		if (i === 1 && a === 1) {
			let n = e.__first, r = t.__first;
			if (n === r) Mt(n, o);
			else {
				let e = It(n), t = Et(r, null);
				try {
					o.replaceChild(t, e);
				} catch (i) {
					if (typeof i == "object" && i) {
						let a = `${i.toString()} Parent: ${o.tagName}, new child: {tag: ${t.tagName} key: ${r}}, old child: {tag: ${e.tagName}, key: ${n}}.`;
						throw Error(a);
					}
					throw i;
				}
				yt(n, null);
			}
			let i = dt.get(r);
			O(i) && (mt === null && (mt = i.getFormat()), ht === "" && (ht = i.getStyle()));
		} else {
			let r = jt(e, ut), s = jt(t, dt);
			if (r.length !== i && f(227), s.length !== a && f(228), i === 0) a !== 0 && Dt(s, t, 0, a - 1, n);
			else if (a === 0) {
				if (i !== 0) {
					let e = n.after == null && n.before == null && n.element.__lexicalLineBreak == null;
					bt(r, 0, i - 1, e ? null : o), e && (o.textContent = "");
				}
			} else (function(e, t, n, r, i, a) {
				let o = r - 1, s = i - 1, c, l, u = a.getFirstChild(), d = 0, f = 0;
				for (; d <= o && f <= s;) {
					let e = t[d], r = n[f];
					if (e === r) u = Pt(Mt(r, a.element)), d++, f++;
					else {
						c === void 0 && (c = new Set(t)), l === void 0 && (l = new Set(n));
						let i = l.has(e), o = c.has(r);
						if (i) {
							if (o) {
								let e = Qa(w, r);
								e === u ? u = Pt(Mt(r, a.element)) : (a.withBefore(u).insertChild(e), Mt(r, a.element)), d++, f++;
							} else Et(r, a.withBefore(u)), f++;
						} else u = Pt(It(e)), yt(e, a.element), d++;
					}
					let i = dt.get(r);
					i !== null && O(i) && (mt === null && (mt = i.getFormat()), ht === "" && (ht = i.getStyle()));
				}
				let p = d > o, m = f > s;
				if (p && !m) {
					let t = n[s + 1], r = t === void 0 ? null : w.getElementByKey(t);
					Dt(n, e, f, s, a.withBefore(r));
				} else m && !p && bt(t, d, o, a.element);
			})(t, r, s, i, a, n);
		}
		Za(t) && (T += be), o.__lexicalTextContent = T, T = r + T;
	}(e, t, t.getDOMSlot(n)), r = t, mt == null || mt === r.__textFormat || vt || r.setTextFormat(mt), function(e) {
		ht === "" || ht === e.__textStyle || vt || e.setTextStyle(ht);
	}(t);
}
function jt(e, t) {
	let n = [], r = e.__first;
	for (; r !== null;) {
		let e = t.get(r);
		e === void 0 && f(101), n.push(r), r = e.__next;
	}
	return n;
}
function Mt(e, t) {
	let n = ut.get(e), r = dt.get(e);
	n !== void 0 && r !== void 0 || f(61);
	let i = _t || lt.has(e) || ct.has(e), a = Qa(w, e);
	if (n === r && !i) {
		if (L(n)) {
			let e = a.__lexicalTextContent;
			e !== void 0 && (T += e, gt += e);
		} else {
			let e = n.getTextContent();
			gt += e, T += e;
		}
		return a;
	}
	if (n !== r && i && Ka(pt, ot, st, r, "updated"), r.updateDOM(n, a, at)) {
		let n = Et(e, null);
		return t === null && f(62), t.replaceChild(n, a), yt(e, null), n;
	}
	if (L(n) && L(r)) {
		let e = r.__indent;
		(_t || e !== n.__indent) && Ct(a, e);
		let t = r.__format;
		if ((_t || t !== n.__format) && wt(a, t), i && (At(n, r, a), z(r) || r.isInline() || kt(n, r, a)), Za(r) && (T += be, gt += be), (_t || r.__dir !== n.__dir) && (Tt(a, r), z(r) && !_t)) for (let e of r.getChildren()) L(e) && Tt(Qa(w, e.getKey()), e);
	} else {
		let t = r.getTextContent();
		if (R(r)) {
			let t = r.decorate(w, at);
			t !== null && Nt(e, t);
		}
		T += t, gt += t;
	}
	if (!vt && z(r) && r.__cachedText !== gt) {
		let e = r.getWritable();
		e.__cachedText = gt, r = e;
	}
	return a;
}
function Nt(e, t) {
	let n = w._pendingDecorators, r = w._decorators;
	if (n === null) {
		if (r[e] === t) return;
		n = Da(w);
	}
	n[e] = t;
}
function Pt(e) {
	let t = e.nextSibling;
	return t !== null && t === w._blockCursorElement && (t = t.nextSibling), t;
}
function Ft(e, t, n, r, i, a) {
	T = "", gt = "", _t = r === ce, w = n, at = n._config, ot = n._nodes, st = w._listeners.mutation, ct = i, lt = a, ut = e._nodeMap, dt = t._nodeMap, vt = t._readOnly, ft = new Map(n._keyToDOMMap);
	let o = /* @__PURE__ */ new Map();
	return pt = o, Mt("root", null), w = void 0, ot = void 0, ct = void 0, lt = void 0, ut = void 0, dt = void 0, at = void 0, ft = void 0, pt = void 0, o;
}
function It(e) {
	let t = ft.get(e);
	return t === void 0 && f(75, e), t;
}
function E(e) {
	return { type: e };
}
var Lt = E("SELECTION_CHANGE_COMMAND"), Rt = E("SELECTION_INSERT_CLIPBOARD_NODES_COMMAND"), zt = E("CLICK_COMMAND"), Bt = E("DELETE_CHARACTER_COMMAND"), Vt = E("INSERT_LINE_BREAK_COMMAND"), Ht = E("INSERT_PARAGRAPH_COMMAND"), Ut = E("CONTROLLED_TEXT_INSERTION_COMMAND"), Wt = E("PASTE_COMMAND"), Gt = E("REMOVE_TEXT_COMMAND"), Kt = E("DELETE_WORD_COMMAND"), qt = E("DELETE_LINE_COMMAND"), Jt = E("FORMAT_TEXT_COMMAND"), Yt = E("UNDO_COMMAND"), Xt = E("REDO_COMMAND"), Zt = E("KEYDOWN_COMMAND"), Qt = E("KEY_ARROW_RIGHT_COMMAND"), $t = E("MOVE_TO_END"), en = E("KEY_ARROW_LEFT_COMMAND"), tn = E("MOVE_TO_START"), nn = E("KEY_ARROW_UP_COMMAND"), rn = E("KEY_ARROW_DOWN_COMMAND"), an = E("KEY_ENTER_COMMAND"), on = E("KEY_SPACE_COMMAND"), sn = E("KEY_BACKSPACE_COMMAND"), cn = E("KEY_ESCAPE_COMMAND"), ln = E("KEY_DELETE_COMMAND"), un = E("KEY_TAB_COMMAND"), dn = E("INSERT_TAB_COMMAND"), fn = E("INDENT_CONTENT_COMMAND"), pn = E("OUTDENT_CONTENT_COMMAND"), mn = E("DROP_COMMAND"), hn = E("FORMAT_ELEMENT_COMMAND"), gn = E("DRAGSTART_COMMAND"), _n = E("DRAGOVER_COMMAND"), vn = E("DRAGEND_COMMAND"), yn = E("COPY_COMMAND"), bn = E("CUT_COMMAND"), xn = E("SELECT_ALL_COMMAND"), Sn = E("CLEAR_EDITOR_COMMAND"), Cn = E("CLEAR_HISTORY_COMMAND"), wn = E("CAN_REDO_COMMAND"), Tn = E("CAN_UNDO_COMMAND"), En = E("FOCUS_COMMAND"), Dn = E("BLUR_COMMAND"), On = E("KEY_MODIFIER_COMMAND"), kn = Object.freeze({}), An = 30, jn = [
	["keydown", function(e, t) {
		if (Mn = e.timeStamp, Nn = e.key, !t.isComposing() && !K(t, Zt, e) && e.key != null) {
			if (Vn && Ha(e)) return I(t, (() => {
				Zn(t, Hn);
			})), Vn = !1, void (Hn = "");
			if (function(e) {
				return G(e, "ArrowRight", { shiftKey: "any" });
			}(e)) K(t, Qt, e);
			else if (function(e) {
				return G(e, "ArrowRight", Ba);
			}(e)) K(t, $t, e);
			else if (function(e) {
				return G(e, "ArrowLeft", { shiftKey: "any" });
			}(e)) K(t, en, e);
			else if (function(e) {
				return G(e, "ArrowLeft", Ba);
			}(e)) K(t, tn, e);
			else if (function(e) {
				return G(e, "ArrowUp", {
					altKey: "any",
					shiftKey: "any"
				});
			}(e)) K(t, nn, e);
			else if (function(e) {
				return G(e, "ArrowDown", {
					altKey: "any",
					shiftKey: "any"
				});
			}(e)) K(t, rn, e);
			else if (function(e) {
				return G(e, "Enter", {
					altKey: "any",
					ctrlKey: "any",
					metaKey: "any",
					shiftKey: !0
				});
			}(e)) zn = !0, K(t, an, e);
			else if (function(e) {
				return e.key === " ";
			}(e)) K(t, on, e);
			else if (function(e) {
				return h && G(e, "o", { ctrlKey: !0 });
			}(e)) e.preventDefault(), zn = !0, K(t, Vt, !0);
			else if (function(e) {
				return G(e, "Enter", {
					altKey: "any",
					ctrlKey: "any",
					metaKey: "any"
				});
			}(e)) zn = !1, K(t, an, e);
			else if (function(e) {
				return G(e, "Backspace", { shiftKey: "any" }) || h && G(e, "h", { ctrlKey: !0 });
			}(e)) Ha(e) ? K(t, sn, e) : (e.preventDefault(), K(t, Bt, !0));
			else if (function(e) {
				return e.key === "Escape";
			}(e)) K(t, cn, e);
			else if (function(e) {
				return G(e, "Delete", {}) || h && G(e, "d", { ctrlKey: !0 });
			}(e)) (function(e) {
				return e.key === "Delete";
			})(e) ? K(t, ln, e) : (e.preventDefault(), K(t, Bt, !1));
			else if (function(e) {
				return G(e, "Backspace", Va);
			}(e)) e.preventDefault(), K(t, Kt, !0);
			else if (function(e) {
				return G(e, "Delete", Va);
			}(e)) e.preventDefault(), K(t, Kt, !1);
			else if (function(e) {
				return h && G(e, "Backspace", { metaKey: !0 });
			}(e)) e.preventDefault(), K(t, qt, !0);
			else if (function(e) {
				return h && (G(e, "Delete", { metaKey: !0 }) || G(e, "k", { ctrlKey: !0 }));
			}(e)) e.preventDefault(), K(t, qt, !1);
			else if (function(e) {
				return G(e, "b", Ba);
			}(e)) e.preventDefault(), K(t, Jt, "bold");
			else if (function(e) {
				return G(e, "u", Ba);
			}(e)) e.preventDefault(), K(t, Jt, "underline");
			else if (function(e) {
				return G(e, "i", Ba);
			}(e)) e.preventDefault(), K(t, Jt, "italic");
			else if (function(e) {
				return G(e, "Tab", { shiftKey: "any" });
			}(e)) K(t, un, e);
			else if (function(e) {
				return G(e, "z", Ba);
			}(e)) e.preventDefault(), K(t, Yt, void 0);
			else if (function(e) {
				return h ? G(e, "z", {
					metaKey: !0,
					shiftKey: !0
				}) : G(e, "y", { ctrlKey: !0 }) || G(e, "z", {
					ctrlKey: !0,
					shiftKey: !0
				});
			}(e)) e.preventDefault(), K(t, Xt, void 0);
			else {
				let n = t._editorState._selection;
				n === null || k(n) ? Ua(e) && (e.preventDefault(), K(t, xn, e)) : function(e) {
					return G(e, "c", Ba);
				}(e) ? (e.preventDefault(), K(t, yn, e)) : function(e) {
					return G(e, "x", Ba);
				}(e) ? (e.preventDefault(), K(t, bn, e)) : Ua(e) && (e.preventDefault(), K(t, xn, e));
			}
			(function(e) {
				return e.ctrlKey || e.shiftKey || e.altKey || e.metaKey;
			})(e) && K(t, On, e);
		}
	}],
	["pointerdown", function(e, t) {
		let n = e.target, r = e.pointerType;
		yo(n) && r !== "touch" && r !== "pen" && e.button === 0 && I(t, (() => {
			sa(n) || (Rn = !0);
		}));
	}],
	["compositionstart", function(e, t) {
		I(t, (() => {
			let n = A();
			if (k(n) && !t.isComposing()) {
				let r = n.anchor, i = n.anchor.getNode();
				V(r.key), (e.timeStamp < Mn + An || r.type === "element" || !n.isCollapsed() || i.getFormat() !== n.format || O(i) && i.getStyle() !== n.style) && K(t, Ut, xe);
			}
		}));
	}],
	["compositionend", function(e, t) {
		g ? Bn = !0 : y || !v && !te ? I(t, (() => {
			Zn(t, e.data);
		})) : (Vn = !0, Hn = e.data);
	}],
	["input", function(e, t) {
		e.stopPropagation(), I(t, (() => {
			if (Y(e.target) && sa(e.target)) return;
			let n = A(), r = e.data, i = Xn(e);
			if (r != null && k(n) && Gn(n, i, r, e.timeStamp, !1)) {
				Bn &&= (Zn(t, r), !1);
				let i = n.anchor.getNode(), a = ho(q(t));
				if (a === null) return;
				let o = n.isBackward(), s = o ? n.anchor.offset : n.focus.offset, c = o ? n.focus.offset : n.anchor.offset;
				_ && !n.isCollapsed() && O(i) && a.anchorNode !== null && i.getTextContent().slice(0, s) + r + i.getTextContent().slice(s + c) === Pa(a.anchorNode) || K(t, Ut, r);
				let l = r.length;
				g && l > 1 && e.inputType === "insertCompositionText" && !t.isComposing() && (n.anchor.offset -= l), v || y || te || !t.isComposing() || (Mn = 0, V(null));
			} else Fa(!1, t, r === null ? void 0 : r), Bn &&= (Zn(t, r || void 0), !1);
			(function() {
				P(), Re(F());
			})();
		}), { event: e }), Fn = null;
	}],
	["click", function(e, t) {
		I(t, (() => {
			let n = A(), r = ho(q(t)), i = $r();
			if (r) {
				if (k(n)) {
					let t = n.anchor, a = t.getNode();
					if (t.type === "element" && t.offset === 0 && n.isCollapsed() && !z(a) && U().getChildrenSize() === 1 && a.getTopLevelElementOrThrow().isEmpty() && i !== null && n.is(i)) r.removeAllRanges(), n.dirty = !0;
					else if (e.detail === 3 && !n.isCollapsed() && a !== n.focus.getNode()) {
						let e = function(e, t) {
							let n = e;
							for (; n !== U() && n != null;) {
								if (t(n)) return n;
								n = n.getParent();
							}
							return null;
						}(a, ((e) => L(e) && !e.isInline()));
						L(e) && e.select(0);
					}
				} else if (e.pointerType === "touch" || e.pointerType === "pen") {
					let n = r.anchorNode;
					(Y(n) || ha(n)) && W(Qr(i, r, t, e));
				}
			}
			K(t, zt, e);
		}));
	}],
	["cut", kn],
	["copy", kn],
	["dragstart", kn],
	["dragover", kn],
	["dragend", kn],
	["paste", kn],
	["focus", kn],
	["blur", kn],
	["drop", kn]
];
_ && jn.push(["beforeinput", (e, t) => function(e, t) {
	let n = e.inputType, r = Xn(e);
	n === "deleteCompositionText" || g && Xa(t) || n !== "insertCompositionText" && I(t, (() => {
		let i = A();
		if (n === "deleteContentBackward") {
			if (i === null) {
				let e = $r();
				if (!k(e)) return;
				W(e.clone());
			}
			if (k(i)) {
				let n = i.anchor.key === i.focus.key;
				if (a = e.timeStamp, Nn === "MediaLast" && a < Mn + An && t.isComposing() && n) {
					if (V(null), Mn = 0, setTimeout((() => {
						I(t, (() => {
							V(null);
						}));
					}), An), k(i)) {
						let e = i.anchor.getNode();
						e.markDirty(), O(e) || f(142), Yn(i, e);
					}
				} else {
					V(null), e.preventDefault();
					let r = i.anchor.getNode(), a = r.getTextContent(), o = r.canInsertTextAfter(), s = i.anchor.offset === 0 && i.focus.offset === a.length, c = ee && n && !s && o;
					if (c && i.isCollapsed() && (c = !R(Ya(i.anchor, !0))), !c) {
						K(t, Bt, !0);
						let e = A();
						ee && k(e) && e.isCollapsed() && (Un = e, setTimeout((() => Un = null)));
					}
				}
				return;
			}
		}
		var a;
		if (!k(i)) return;
		let o = e.data;
		Fn !== null && Fa(!1, t, Fn), i.dirty && Fn === null || !i.isCollapsed() || z(i.anchor.getNode()) || r === null || i.applyDOMRange(r), Fn = null;
		let s = i.anchor, c = i.focus, l = s.getNode(), u = c.getNode();
		if (n !== "insertText" && n !== "insertTranspose") switch (e.preventDefault(), n) {
			case "insertFromYank":
			case "insertFromDrop":
			case "insertReplacementText":
				K(t, Ut, e);
				break;
			case "insertFromComposition":
				V(null), K(t, Ut, e);
				break;
			case "insertLineBreak":
				V(null), K(t, Vt, !1);
				break;
			case "insertParagraph":
				V(null), zn && !y ? (zn = !1, K(t, Vt, !1)) : K(t, Ht, void 0);
				break;
			case "insertFromPaste":
			case "insertFromPasteAsQuotation":
				K(t, Wt, e);
				break;
			case "deleteByComposition":
				(function(e, t) {
					return e !== t || L(e) || L(t) || !pa(e) || !pa(t);
				})(l, u) && K(t, Gt, e);
				break;
			case "deleteByDrag":
			case "deleteByCut":
				K(t, Gt, e);
				break;
			case "deleteContent":
				K(t, Bt, !1);
				break;
			case "deleteWordBackward":
				K(t, Kt, !0);
				break;
			case "deleteWordForward":
				K(t, Kt, !1);
				break;
			case "deleteHardLineBackward":
			case "deleteSoftLineBackward":
				K(t, qt, !0);
				break;
			case "deleteContentForward":
			case "deleteHardLineForward":
			case "deleteSoftLineForward":
				K(t, qt, !1);
				break;
			case "formatStrikeThrough":
				K(t, Jt, "strikethrough");
				break;
			case "formatBold":
				K(t, Jt, "bold");
				break;
			case "formatItalic":
				K(t, Jt, "italic");
				break;
			case "formatUnderline":
				K(t, Jt, "underline");
				break;
			case "historyUndo":
				K(t, Yt, void 0);
				break;
			case "historyRedo": K(t, Xt, void 0);
		}
		else {
			if (o === "\n") e.preventDefault(), K(t, Vt, !1);
			else if (o === be) e.preventDefault(), K(t, Ht, void 0);
			else if (o == null && e.dataTransfer) {
				let t = e.dataTransfer.getData("text/plain");
				e.preventDefault(), i.insertRawText(t);
			} else o != null && Gn(i, r, o, e.timeStamp, !0) ? (e.preventDefault(), K(t, Ut, o)) : Fn = o;
			Pn = e.timeStamp;
		}
	}));
}(e, t)]);
var Mn = 0, Nn = null, Pn = 0, Fn = null, In = /* @__PURE__ */ new WeakMap(), Ln = !1, Rn = !1, zn = !1, Bn = !1, Vn = !1, Hn = "", Un = null, Wn = [
	0,
	"",
	0,
	"root",
	0
];
function Gn(e, t, n, r, i) {
	let a = e.anchor, o = e.focus, s = a.getNode(), c = F(), l = ho(q(c)), u = l === null ? null : l.anchorNode, d = a.key, f = c.getElementByKey(d), p = n.length;
	return d !== o.key || !O(s) || (!i && (!_ || Pn < r + 50) || s.isDirty() && p < 2 || ja(n)) && a.offset !== o.offset && !s.isComposing() || ma(s) || s.isDirty() && p > 1 || (i || !_) && f !== null && !s.isComposing() && u !== _a(f) || l !== null && t !== null && (!t.collapsed || t.startContainer !== l.anchorNode || t.startOffset !== l.anchorOffset) || s.getFormat() !== e.format || s.getStyle() !== e.style || function(e, t) {
		if (t.isSegmented()) return !0;
		if (!e.isCollapsed()) return !1;
		let n = e.anchor.offset, r = t.getParentOrThrow(), i = pa(t);
		return n === 0 ? !t.canInsertTextBefore() || !r.canInsertTextBefore() && !t.isComposing() || i || function(e) {
			let t = e.getPreviousSibling();
			return (O(t) || L(t) && t.isInline()) && !t.canInsertTextAfter();
		}(t) : n === t.getTextContentSize() && (!t.canInsertTextAfter() || !r.canInsertTextAfter() && !t.isComposing() || i);
	}(e, s);
}
function Kn(e, t) {
	return ha(e) && e.nodeValue !== null && t !== 0 && t !== e.nodeValue.length;
}
function qn(e, t, n) {
	let { anchorNode: r, anchorOffset: i, focusNode: a, focusOffset: o } = e;
	Ln && (Ln = !1, Kn(r, i) && Kn(a, o) && !Un) || I(t, (() => {
		if (!n) return void W(null);
		if (!la(t, r, a)) return;
		let s = A();
		if (Un && k(s) && s.isCollapsed()) {
			let e = s.anchor, t = Un.anchor;
			(e.key === t.key && e.offset === t.offset + 1 || e.offset === 1 && t.getNode().is(e.getNode().getPreviousSibling())) && (s = Un.clone(), W(s));
		}
		if (Un = null, k(s)) {
			let n = s.anchor, r = n.getNode();
			if (s.isCollapsed()) {
				e.type === "Range" && e.anchorNode === e.focusNode && (s.dirty = !0);
				let i = q(t).event, a = i ? i.timeStamp : performance.now(), [o, c, l, u, d] = Wn, p = U(), m = !1 === t.isComposing() && p.getTextContent() === "";
				if (a < d + 200 && n.offset === l && n.key === u) Jn(s, o, c);
				else if (n.type === "text") O(r) || f(141), Yn(s, r);
				else if (n.type === "element" && !m) {
					L(r) || f(259);
					let e = n.getNode();
					e.isEmpty() ? function(e, t) {
						Jn(e, t.getTextFormat(), t.getTextStyle());
					}(s, e) : Jn(s, 0, "");
				}
			} else {
				let e = n.key, t = s.focus.key, r = s.getNodes(), a = r.length, c = s.isBackward(), l = c ? o : i, u = c ? i : o, d = c ? t : e, f = c ? e : t, p = 2047, m = !1;
				for (let e = 0; e < a; e++) {
					let t = r[e], n = t.getTextContentSize();
					if (O(t) && n !== 0 && !(e === 0 && t.__key === d && l === n || e === a - 1 && t.__key === f && u === 0) && (m = !0, p &= t.getFormat(), p === 0)) break;
				}
				s.format = m ? p : 0;
			}
		}
		K(t, Lt, void 0);
	}));
}
function Jn(e, t, n) {
	e.format === t && e.style === n || (e.format = t, e.style = n, e.dirty = !0);
}
function Yn(e, t) {
	Jn(e, t.getFormat(), t.getStyle());
}
function Xn(e) {
	if (!e.getTargetRanges) return null;
	let t = e.getTargetRanges();
	return t.length === 0 ? null : t[0];
}
function Zn(e, t) {
	let n = e._compositionKey;
	if (V(null), n !== null && t != null) {
		if (t === "") {
			let t = H(n), r = _a(e.getElementByKey(n));
			r !== null && r.nodeValue !== null && O(t) && Ia(t, r.nodeValue, null, null, !0);
			return;
		}
		if (t[t.length - 1] === "\n") {
			let t = A();
			if (k(t)) {
				let n = t.focus;
				t.anchor.set(n.key, n.offset, n.type), K(e, an, null);
				return;
			}
		}
	}
	Fa(!0, e, t);
}
function Qn(e) {
	let t = e.__lexicalEventHandles;
	return t === void 0 && (t = [], e.__lexicalEventHandles = t), t;
}
var $n = /* @__PURE__ */ new Map();
function er(e) {
	let t = go(e.target);
	if (t === null) return;
	let n = da(t.anchorNode);
	if (n === null) return;
	Rn && (Rn = !1, I(n, (() => {
		let r = $r(), i = t.anchorNode;
		(Y(i) || ha(i)) && W(Qr(r, t, n, e));
	})));
	let r = Ma(n), i = r[r.length - 1], a = i._key, o = $n.get(a), s = o || i;
	s !== n && qn(t, s, !1), qn(t, n, !0), n === i ? o && $n.delete(a) : $n.set(a, n);
}
function tr(e) {
	e._lexicalHandled = !0;
}
function nr(e) {
	return !0 === e._lexicalHandled;
}
function rr(e) {
	let t = e.ownerDocument, n = In.get(t);
	if (n === void 0) return;
	let r = n - 1;
	r >= 0 || f(164), In.set(t, r), r === 0 && t.removeEventListener("selectionchange", er);
	let i = fa(e);
	ua(i) ? (function(e) {
		if (e._parentEditor !== null) {
			let t = Ma(e), n = t[t.length - 1]._key;
			$n.get(n) === e && $n.delete(n);
		} else $n.delete(e._key);
	}(i), e.__lexicalEditor = null) : i && f(198);
	let a = Qn(e);
	for (let e = 0; e < a.length; e++) a[e]();
	e.__lexicalEventHandles = [];
}
function ir(e, t, n) {
	P();
	let r = e.__key, i = e.getParent();
	if (i === null) return;
	let a = function(e) {
		let t = A();
		if (!k(t) || !L(e)) return t;
		let { anchor: n, focus: r } = t, i = n.getNode(), a = r.getNode();
		return io(i, e) && n.set(e.__key, 0, "element"), io(a, e) && r.set(e.__key, 0, "element"), t;
	}(e), o = !1;
	if (k(a) && t) {
		let t = a.anchor, n = a.focus;
		t.key === r && (ni(t, e, i, e.getPreviousSibling(), e.getNextSibling()), o = !0), n.key === r && (ni(n, e, i, e.getPreviousSibling(), e.getNextSibling()), o = !0);
	} else Lr(a) && t && e.isSelected() && e.selectPrevious();
	if (k(a) && t && !o) {
		let t = e.getIndexWithinParent();
		xa(e), ei(a, i, t, -1);
	} else xa(e);
	n || J(i) || i.canBeEmpty() || !i.isEmpty() || ir(i, t), t && a && z(i) && i.isEmpty() && i.selectEnd();
}
function ar(e) {
	return e;
}
var or = class {
	static getType() {
		let { ownNodeType: e } = No(this);
		return e === void 0 && f(64, this.name), e;
	}
	static clone(e) {
		f(65, this.name);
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
		}), ba(this, e);
	}
	getType() {
		return this.__type;
	}
	isInline() {
		f(137, this.constructor.name);
	}
	isAttached() {
		let e = this.__key;
		for (; e !== null;) {
			if (e === "root") return !0;
			let t = H(e);
			if (t === null) break;
			e = t.__parent;
		}
		return !1;
	}
	isSelected(e) {
		let t = e || A();
		if (t == null) return !1;
		let n = t.getNodes().some(((e) => e.__key === this.__key));
		if (O(this)) return n;
		if (k(t) && t.anchor.type === "element" && t.focus.type === "element") {
			if (t.isCollapsed()) return !1;
			let e = this.getParent();
			if (R(this) && this.isInline() && e) {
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
		return e === null ? null : H(e);
	}
	getParentOrThrow() {
		let e = this.getParent();
		return e === null && f(66, this.__key), e;
	}
	getTopLevelElement() {
		let e = this;
		for (; e !== null;) {
			let t = e.getParent();
			if (J(t)) return L(e) || e === this && R(e) || f(194), e;
			e = t;
		}
		return null;
	}
	getTopLevelElementOrThrow() {
		let e = this.getTopLevelElement();
		return e === null && f(67, this.__key), e;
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
		return e === null ? null : H(e);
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
		return e === null ? null : H(e);
	}
	getNextSiblings() {
		let e = [], t = this.getNextSibling();
		for (; t !== null;) e.push(t), t = t.getNextSibling();
		return e;
	}
	getCommonAncestor(e) {
		let t = L(this) ? this : this.getParent(), n = L(e) ? e : e.getParent(), r = t && n ? fs(t, n) : null;
		return r ? r.commonAncestor : null;
	}
	is(e) {
		return e != null && this.__key === e.__key;
	}
	isBefore(e) {
		let t = fs(this, e);
		return t !== null && (t.type === "descendant" || (t.type === "branch" ? ls(t) === -1 : (t.type !== "same" && t.type !== "ancestor" && f(279), !1)));
	}
	isParentOf(e) {
		let t = fs(this, e);
		return t !== null && t.type === "ancestor";
	}
	getNodesBetween(e) {
		let t = this.isBefore(e), n = [], r = /* @__PURE__ */ new Set(), i = this;
		for (; i !== null;) {
			let a = i.__key;
			if (r.has(a) || (r.add(a), n.push(i)), i === e) break;
			let o = L(i) ? t ? i.getFirstChild() : i.getLastChild() : null;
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
			let l = null, u = c;
			do {
				if (u === null && f(68), l = t ? u.getNextSibling() : u.getPreviousSibling(), u = u.getParent(), u === null) break;
				l !== null || r.has(u.__key) || n.push(u);
			} while (l === null);
			i = l;
		}
		return t || n.reverse(), n;
	}
	isDirty() {
		let e = F()._dirtyLeaves;
		return e !== null && e.has(this.__key);
	}
	getLatest() {
		let e = H(this.__key);
		return e === null && f(113), e;
	}
	getWritable() {
		P();
		let e = gi(), t = F(), n = e._nodeMap, r = this.__key, i = this.getLatest(), a = t._cloneNotNeeded, o = A();
		if (o !== null && o.setCachedNodes(null), a.has(r)) return Sa(i), i;
		let s = Oo(i);
		return a.add(r), Sa(s), n.set(r, s), s;
	}
	getTextContent() {
		return "";
	}
	getTextContentSize() {
		return this.getTextContent().length;
	}
	createDOM(e, t) {
		f(70);
	}
	updateDOM(e, t, n) {
		f(71);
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
		f(18, this.name);
	}
	updateFromJSON(e) {
		return function(e, t) {
			let n = e.getWritable(), r = t.$, i = r;
			for (let e of Je(n).flatKeys) e in t && (i !== void 0 && i !== r || (i = { ...r }), i[e] = t[e]);
			return (n.__state || i) && qe(e).updateFromJSON(i), n;
		}(this, e);
	}
	static transform() {
		return null;
	}
	remove(e) {
		ir(this, !0, e);
	}
	replace(e, t) {
		P();
		let n = A();
		n !== null && (n = n.clone()), uo(this, e);
		let r = this.getLatest(), i = this.__key, a = e.__key, o = e.getWritable(), s = this.getParentOrThrow().getWritable(), c = s.__size;
		xa(o);
		let l = r.getPreviousSibling(), u = r.getNextSibling(), d = r.__prev, p = r.__next, m = r.__parent;
		if (ir(r, !1, !0), l === null ? s.__first = a : l.getWritable().__next = a, o.__prev = d, u === null ? s.__last = a : u.getWritable().__prev = a, o.__next = p, o.__parent = m, s.__size = c, t && (L(this) && L(o) || f(139), this.getChildren().forEach(((e) => {
			o.append(e);
		}))), k(n)) {
			W(n);
			let e = n.anchor, t = n.focus;
			e.key === i && Pr(e, o), t.key === i && Pr(t, o);
		}
		return Ca() === i && V(a), o;
	}
	insertAfter(e, t = !0) {
		P(), uo(this, e);
		let n = this.getWritable(), r = e.getWritable(), i = r.getParent(), a = A(), o = !1, s = !1;
		if (i !== null) {
			let t = e.getIndexWithinParent();
			if (xa(r), k(a)) {
				let e = i.__key, n = a.anchor, r = a.focus;
				o = n.type === "element" && n.key === e && n.offset === t + 1, s = r.type === "element" && r.key === e && r.offset === t + 1;
			}
		}
		let c = this.getNextSibling(), l = this.getParentOrThrow().getWritable(), u = r.__key, d = n.__next;
		if (c === null ? l.__last = u : c.getWritable().__prev = u, l.__size++, n.__next = u, r.__next = d, r.__prev = n.__key, r.__parent = n.__parent, t && k(a)) {
			let e = this.getIndexWithinParent();
			ei(a, l, e + 1);
			let t = l.__key;
			o && a.anchor.set(t, e + 2, "element"), s && a.focus.set(t, e + 2, "element");
		}
		return e;
	}
	insertBefore(e, t = !0) {
		P(), uo(this, e);
		let n = this.getWritable(), r = e.getWritable(), i = r.__key;
		xa(r);
		let a = this.getPreviousSibling(), o = this.getParentOrThrow().getWritable(), s = n.__prev, c = this.getIndexWithinParent();
		a === null ? o.__first = i : a.getWritable().__next = i, o.__size++, n.__prev = i, r.__prev = s, r.__next = n.__key, r.__parent = n.__parent;
		let l = A();
		return t && k(l) && ei(l, this.getParentOrThrow(), c), e;
	}
	isParentRequired() {
		return !1;
	}
	createParentElementNode() {
		return B();
	}
	selectStart() {
		return this.selectPrevious();
	}
	selectEnd() {
		return this.selectNext(0, 0);
	}
	selectPrevious(e, t) {
		P();
		let n = this.getPreviousSibling(), r = this.getParentOrThrow();
		if (n === null) return r.select(0, 0);
		if (L(n)) return n.select();
		if (!O(n)) {
			let e = n.getIndexWithinParent() + 1;
			return r.select(e, e);
		}
		return n.select(e, t);
	}
	selectNext(e, t) {
		P();
		let n = this.getNextSibling(), r = this.getParentOrThrow();
		if (n === null) return r.select();
		if (L(n)) return n.select(0, 0);
		if (!O(n)) {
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
}, sr = class e extends or {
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
			if (t !== null && So(t)) {
				let n = t.firstChild;
				if (n === e || n.nextSibling === e && dr(n)) {
					let n = t.lastChild;
					if (n === e || n.previousSibling === e && dr(n)) return !0;
				}
			}
			return !1;
		}(e) || function(e) {
			let t = e.parentElement;
			if (t !== null && So(t)) {
				let n = t.firstChild;
				if (n === e || n.nextSibling === e && dr(n)) return !1;
				let r = t.lastChild;
				if (r === e || r.previousSibling === e && dr(r)) return !0;
			}
			return !1;
		}(e) ? null : {
			conversion: cr,
			priority: 0
		} };
	}
	static importJSON(e) {
		return lr().updateFromJSON(e);
	}
};
function cr(e) {
	return { node: lr() };
}
function lr() {
	return lo(new sr());
}
function ur(e) {
	return e instanceof sr;
}
function dr(e) {
	return ha(e) && /^( |\t|\r?\n)+$/.test(e.textContent || "");
}
function fr(e, t) {
	return 16 & t ? "code" : t & 128 ? "mark" : 32 & t ? "sub" : 64 & t ? "sup" : null;
}
function pr(e, t) {
	return 1 & t ? "strong" : 2 & t ? "em" : "span";
}
function mr(e, t, n, r, i) {
	let a = r.classList, o = Ga(i, "base");
	o !== void 0 && a.add(...o), o = Ga(i, "underlineStrikethrough");
	let s = !1, c = t & 8 && t & 4;
	o !== void 0 && (n & 8 && n & 4 ? (s = !0, c || a.add(...o)) : c && a.remove(...o));
	for (let e in C) {
		let r = C[e];
		if (o = Ga(i, e), o !== void 0) {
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
function hr(e, t, n) {
	let r = t.firstChild, i = n.isComposing(), a = e + (i ? ye : "");
	if (r == null) t.textContent = a;
	else {
		let e = r.nodeValue;
		if (e !== a) {
			if (i || g) {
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
function gr(e, t, n, r, i, a) {
	hr(i, e, t);
	let o = a.theme.text;
	o !== void 0 && mr(0, 0, r, e, o);
}
function _r(e, t) {
	let n = document.createElement(t);
	return n.appendChild(e), n;
}
var vr = class e extends or {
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
		return Ee[this.getLatest().__mode];
	}
	getStyle() {
		return this.getLatest().__style;
	}
	isToken() {
		return this.getLatest().__mode === 1;
	}
	isComposing() {
		return this.__key === Ca();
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
		let t = C[e];
		return !!(this.getFormat() & t);
	}
	isSimpleText() {
		return this.__type === "text" && this.__mode === 0;
	}
	getTextContent() {
		return this.getLatest().__text;
	}
	getFormatFlags(e, t) {
		return va(this.getLatest().__format, e, t);
	}
	canHaveFormat() {
		return !0;
	}
	isInline() {
		return !0;
	}
	createDOM(e, t) {
		let n = this.__format, r = fr(0, n), i = pr(0, n), a = r === null ? i : r, o = document.createElement(a), s = o;
		this.hasFormat("code") && o.setAttribute("spellcheck", "false"), r !== null && (s = document.createElement(i), o.appendChild(s)), gr(s, this, 0, n, this.__text, e);
		let c = this.__style;
		return c !== "" && (o.style.cssText = c), o;
	}
	updateDOM(e, t, n) {
		let r = this.__text, i = e.__format, a = this.__format, o = fr(0, i), s = fr(0, a), c = pr(0, i), l = pr(0, a);
		if ((o === null ? c : o) !== (s === null ? l : s)) return !0;
		if (o === s && c !== l) {
			let e = t.firstChild;
			e ?? f(48);
			let i = document.createElement(l);
			return gr(i, this, 0, a, r, n), t.replaceChild(i, e), !1;
		}
		let u = t;
		s !== null && o !== null && (u = t.firstChild, u ?? f(49)), hr(r, u, this);
		let d = n.theme.text;
		d !== void 0 && i !== a && mr(0, i, a, u, d);
		let p = e.__style, m = this.__style;
		return p !== m && (t.style.cssText = m), !1;
	}
	static importDOM() {
		return {
			"#text": () => ({
				conversion: Cr,
				priority: 0
			}),
			b: () => ({
				conversion: br,
				priority: 0
			}),
			code: () => ({
				conversion: Er,
				priority: 0
			}),
			em: () => ({
				conversion: Er,
				priority: 0
			}),
			i: () => ({
				conversion: Er,
				priority: 0
			}),
			mark: () => ({
				conversion: Er,
				priority: 0
			}),
			s: () => ({
				conversion: Er,
				priority: 0
			}),
			span: () => ({
				conversion: yr,
				priority: 0
			}),
			strong: () => ({
				conversion: Er,
				priority: 0
			}),
			sub: () => ({
				conversion: Er,
				priority: 0
			}),
			sup: () => ({
				conversion: Er,
				priority: 0
			}),
			u: () => ({
				conversion: Er,
				priority: 0
			})
		};
	}
	static importJSON(e) {
		return D().updateFromJSON(e);
	}
	updateFromJSON(e) {
		return super.updateFromJSON(e).setTextContent(e.text).setFormat(e.format).setDetail(e.detail).setMode(e.mode).setStyle(e.style);
	}
	exportDOM(e) {
		let { element: t } = super.exportDOM(e);
		return Y(t) || f(132), t.style.whiteSpace = "pre-wrap", this.hasFormat("lowercase") ? t.style.textTransform = "lowercase" : this.hasFormat("uppercase") ? t.style.textTransform = "uppercase" : this.hasFormat("capitalize") && (t.style.textTransform = "capitalize"), this.hasFormat("bold") && (t = _r(t, "b")), this.hasFormat("italic") && (t = _r(t, "i")), this.hasFormat("strikethrough") && (t = _r(t, "s")), this.hasFormat("underline") && (t = _r(t, "u")), { element: t };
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
		return t.__format = typeof e == "string" ? C[e] : e, t;
	}
	setDetail(e) {
		let t = this.getWritable();
		return t.__detail = typeof e == "string" ? Se[e] : e, t;
	}
	setStyle(e) {
		let t = this.getWritable();
		return t.__style = e, t;
	}
	toggleFormat(e) {
		let t = va(this.getFormat(), e, null);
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
		let t = Te[e];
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
		P();
		let n = e, r = t, i = A(), a = this.getTextContent(), o = this.__key;
		if (typeof a == "string") {
			let e = a.length;
			n === void 0 && (n = e), r === void 0 && (r = e);
		} else n = 0, r = 0;
		if (!k(i)) return Jr(o, n, o, r, "text", "text");
		{
			let e = Ca();
			e !== i.anchor.key && e !== i.focus.key || V(o), i.setTextNodeRange(this, n, this, r);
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
		let c = A();
		if (r && k(c)) {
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
		P();
		let t = this.getLatest(), n = t.getTextContent();
		if (n === "") return [];
		let r = t.__key, i = Ca(), a = n.length;
		e.sort(((e, t) => e - t)), e.push(a);
		let o = [], s = e.length;
		for (let t = 0, r = 0; t < a && r <= s; r++) {
			let i = e[r];
			i > t && (o.push(n.slice(t, i)), t = i);
		}
		let c = o.length;
		if (c === 1) return [t];
		let l = o[0], u = t.getParent(), d, f = t.getFormat(), p = t.getStyle(), m = t.__detail, h = !1, g = null, _ = null, v = A();
		if (k(v)) {
			let [e, t] = v.isBackward() ? [v.focus, v.anchor] : [v.anchor, v.focus];
			e.type === "text" && e.key === r && (g = e), t.type === "text" && t.key === r && (_ = t);
		}
		t.isSegmented() ? (d = D(l), d.__format = f, d.__style = p, d.__detail = m, d.__state = $e(t, d), h = !0) : d = t.setTextContent(l);
		let y = [d];
		for (let e = 1; e < c; e++) {
			let n = D(o[e]);
			n.__format = f, n.__style = p, n.__detail = m, n.__state = $e(t, n);
			let a = n.__key;
			i === r && V(a), y.push(n);
		}
		let b = g ? g.offset : null, x = _ ? _.offset : null, ee = 0;
		for (let e of y) {
			if (!g && !_) break;
			let t = ee + e.getTextContentSize();
			if (g !== null && b !== null && b <= t && b >= ee && (g.set(e.getKey(), b - ee, "text"), b < t && (g = null)), _ !== null && x !== null && x <= t && x >= ee) {
				_.set(e.getKey(), x - ee, "text");
				break;
			}
			ee = t;
		}
		if (u !== null) {
			(function(e) {
				let t = e.getPreviousSibling(), n = e.getNextSibling();
				t !== null && Sa(t), n !== null && Sa(n);
			})(this);
			let e = u.getWritable(), t = this.getIndexWithinParent();
			h ? (e.splice(t, 0, y), this.remove()) : e.splice(t, 1, y), k(v) && ei(v, u, t, c - 1);
		}
		return y;
	}
	mergeWithSibling(e) {
		let t = e === this.getPreviousSibling();
		t || e === this.getNextSibling() || f(50);
		let n = this.__key, r = e.__key, i = this.__text, a = i.length;
		Ca() === r && V(n);
		let o = A();
		if (k(o)) {
			let i = o.anchor, s = o.focus;
			i !== null && i.key === r && ri(i, t, n, e, a), s !== null && s.key === r && ri(s, t, n, e, a);
		}
		let s = e.__text, c = t ? s + i : i + s;
		this.setTextContent(c);
		let l = this.getWritable();
		return e.remove(), l;
	}
	isTextEntity() {
		return !1;
	}
};
function yr(e) {
	return {
		forChild: Dr(e.style),
		node: null
	};
}
function br(e) {
	let t = e, n = t.style.fontWeight === "normal";
	return {
		forChild: Dr(t.style, n ? void 0 : "bold"),
		node: null
	};
}
var xr = /* @__PURE__ */ new WeakMap();
function Sr(e) {
	if (!Y(e)) return !1;
	if (e.nodeName === "PRE") return !0;
	let t = e.style.whiteSpace;
	return typeof t == "string" && t.startsWith("pre");
}
function Cr(e) {
	let t = e;
	e.parentElement === null && f(129);
	let n = t.textContent || "";
	if (function(e) {
		let t, n = e.parentNode, r = [e];
		for (; n !== null && (t = xr.get(n)) === void 0 && !Sr(n);) r.push(n), n = n.parentNode;
		let i = t === void 0 ? n : t;
		for (let e = 0; e < r.length; e++) xr.set(r[e], i);
		return i;
	}(t) !== null) {
		let e = n.split(/(\r?\n|\t)/), t = [], r = e.length;
		for (let n = 0; n < r; n++) {
			let r = e[n];
			r === "\n" || r === "\r\n" ? t.push(lr()) : r === "	" ? t.push(kr()) : r !== "" && t.push(D(r));
		}
		return { node: t };
	}
	if (n = n.replace(/\r/g, "").replace(/[ \t\n]+/g, " "), n === "") return { node: null };
	if (n[0] === " ") {
		let e = t, r = !0;
		for (; e !== null && (e = wr(e, !1)) !== null;) {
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
		for (; e !== null && (e = wr(e, !0)) !== null;) if ((e.textContent || "").replace(/^( |\t|\r?\n)+/, "").length > 0) {
			r = !1;
			break;
		}
		r && (n = n.slice(0, n.length - 1));
	}
	return n === "" ? { node: null } : { node: D(n) };
}
function wr(e, t) {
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
			if (e === "" && !xo(n) || e !== "" && !e.startsWith("inline")) return null;
		}
		let r = n;
		for (; (r = t ? n.firstChild : n.lastChild) !== null;) n = r;
		if (ha(n)) return n;
		if (n.nodeName === "BR") return null;
	}
}
var Tr = {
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
function Er(e) {
	let t = Tr[e.nodeName.toLowerCase()];
	return t === void 0 ? { node: null } : {
		forChild: Dr(e.style, t),
		node: null
	};
}
function D(e = "") {
	return lo(new vr(e));
}
function O(e) {
	return e instanceof vr;
}
function Dr(e, t) {
	let n = e.fontWeight, r = e.textDecoration.split(" "), i = n === "700" || n === "bold", a = r.includes("line-through"), o = e.fontStyle === "italic", s = r.includes("underline"), c = e.verticalAlign;
	return (e) => (O(e) && (i && !e.hasFormat("bold") && e.toggleFormat("bold"), a && !e.hasFormat("strikethrough") && e.toggleFormat("strikethrough"), o && !e.hasFormat("italic") && e.toggleFormat("italic"), s && !e.hasFormat("underline") && e.toggleFormat("underline"), c !== "sub" || e.hasFormat("subscript") || e.toggleFormat("subscript"), c !== "super" || e.hasFormat("superscript") || e.toggleFormat("superscript"), t && !e.hasFormat(t) && e.toggleFormat(t)), e);
}
var Or = class e extends vr {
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
		let t = super.createDOM(e), n = Ga(e.theme, "tab");
		return n !== void 0 && t.classList.add(...n), t;
	}
	static importJSON(e) {
		return kr().updateFromJSON(e);
	}
	setTextContent(e) {
		return e !== "	" && e !== "" && f(126), super.setTextContent("	");
	}
	spliceText(e, t, n, r) {
		return n === "" && t === 0 || n === "	" && t === 1 || f(286), this;
	}
	setDetail(e) {
		return e !== 2 && f(127), this;
	}
	setMode(e) {
		return e !== "normal" && f(128), this;
	}
	canInsertTextBefore() {
		return !1;
	}
	canInsertTextAfter() {
		return !1;
	}
};
function kr() {
	return lo(new Or());
}
function Ar(e) {
	return e instanceof Or;
}
var jr = class {
	constructor(e, t, n) {
		this._selection = null, this.key = e, this.offset = t, this.type = n;
	}
	is(e) {
		return this.key === e.key && this.offset === e.offset && this.type === e.type;
	}
	isBefore(e) {
		return this.key === e.key ? this.offset < e.offset : cs($(ps(this, "next")), $(ps(e, "next"))) < 0;
	}
	getNode() {
		let e = H(this.key);
		return e === null && f(20), e;
	}
	set(e, t, n, r) {
		let i = this._selection, a = this.key;
		r && this.key === e && this.offset === t && this.type === n || (this.key = e, this.offset = t, this.type = n, mi() || (Ca() === a && V(e), i !== null && (i.setCachedNodes(null), i.dirty = !0)));
	}
};
function Mr(e, t, n) {
	return new jr(e, t, n);
}
function Nr(e, t) {
	let n = t.__key, r = e.offset, i = "element";
	if (O(t)) {
		i = "text";
		let e = t.getTextContentSize();
		r > e && (r = e);
	} else if (!L(t)) {
		let e = t.getNextSibling();
		if (O(e)) n = e.__key, r = 0, i = "text";
		else {
			let e = t.getParent();
			e && (n = e.__key, r = t.getIndexWithinParent() + 1);
		}
	}
	e.set(n, r, i);
}
function Pr(e, t) {
	if (L(t)) {
		let n = t.getLastDescendant();
		L(n) || O(n) ? Nr(e, n) : Nr(e, t);
	} else Nr(e, t);
}
var Fr = class e {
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
		if (!Lr(e)) return !1;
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
		if (O(r)) i = r.select();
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
			let t = H(e);
			t !== null && n.push(t);
		}
		return mi() || (this._cachedNodes = n), n;
	}
	getTextContent() {
		let e = this.getNodes(), t = "";
		for (let n = 0; n < e.length; n++) t += e[n].getTextContent();
		return t;
	}
	deleteNodes() {
		let e = this.getNodes();
		if ((A() || $r()) === this && e[0]) {
			let t = Q(e[0], "next");
			hs(os(t, t));
		}
		for (let t of e) t.remove();
	}
};
function k(e) {
	return e instanceof Ir;
}
var Ir = class e {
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
		return !!k(e) && this.anchor.is(e.anchor) && this.focus.is(e.focus) && this.format === e.format && this.style === e.style;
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
				L(e) && a.has(e) || t.push(e);
			}
			if (r && t.push(r.caret.origin), Go(e.focus) && L(e.focus.origin) && e.focus.getNodeAtCaret() === null) for (let n = Qo(e.focus.origin, "previous"); Z(n) && i.has(n.origin) && !n.origin.isEmpty() && n.origin.is(t[t.length - 1]); n = es(n)) i.delete(n.origin), t.pop();
			for (; t.length > 1;) {
				let e = t[t.length - 1];
				if (!L(e) || a.has(e) || e.isEmpty() || i.has(e)) break;
				t.pop();
			}
			if (t.length === 0 && e.isCollapsed()) {
				let n = $(e.anchor), r = $(e.anchor.getFlipped()), i = (e) => Uo(e) ? e.origin : e.getNodeAtCaret(), a = i(n) || i(r) || (e.anchor.getNodeAtCaret() ? n.origin : r.origin);
				t.push(a);
			}
			return t;
		}(ws(_s(this), "next"));
		return mi() || (this._cachedNodes = t), t;
	}
	setTextNodeRange(e, t, n, r) {
		this.anchor.set(e.__key, t, "text"), this.focus.set(n.__key, r, "text");
	}
	getTextContent() {
		let e = this.getNodes();
		if (e.length === 0) return "";
		let t = e[0], n = e[e.length - 1], r = this.anchor, i = this.focus, a = r.isBefore(i), [o, s] = zr(this), c = "", l = !0;
		for (let u = 0; u < e.length; u++) {
			let d = e[u];
			if (L(d) && !d.isInline()) l || (c += "\n"), l = !d.isEmpty();
			else if (l = !1, O(d)) {
				let e = d.getTextContent();
				d === t ? d === n ? r.type === "element" && i.type === "element" && i.offset !== r.offset || (e = o < s ? e.slice(o, s) : e.slice(s, o)) : e = a ? e.slice(o) : e.slice(s) : d === n && (e = a ? e.slice(0, s) : e.slice(0, o)), c += e;
			} else !R(d) && !ur(d) || d === n && this.isCollapsed() || (c += d.getTextContent());
		}
		return c;
	}
	applyDOMRange(e) {
		let t = F(), n = t.getEditorState()._selection, r = Kr(e.startContainer, e.startOffset, e.endContainer, e.endOffset, t, n);
		if (r === null) return;
		let [i, a] = r;
		this.anchor.set(i.key, i.offset, i.type, !0), this.focus.set(a.key, a.offset, a.type, !0), rt(this);
	}
	clone() {
		let t = this.anchor, n = this.focus;
		return new e(Mr(t.key, t.offset, t.type), Mr(n.key, n.offset, n.type), this.format, this.style);
	}
	toggleFormat(e) {
		this.format = va(this.format, e, null), this.dirty = !0;
	}
	setFormat(e) {
		this.format = e, this.dirty = !0;
	}
	setStyle(e) {
		this.style = e, this.dirty = !0;
	}
	hasFormat(e) {
		let t = C[e];
		return !!(this.format & t);
	}
	insertRawText(e) {
		let t = e.split(/(\r?\n|\t)/), n = [], r = t.length;
		for (let e = 0; e < r; e++) {
			let r = t[e];
			r === "\n" || r === "\r\n" ? n.push(lr()) : r === "	" ? n.push(kr()) : n.push(D(r));
		}
		this.insertNodes(n);
	}
	insertText(e) {
		let t = this.anchor, n = this.focus, r = this.format, i = this.style, a = t, o = n;
		!this.isCollapsed() && n.isBefore(t) && (a = n, o = t), a.type === "element" && function(e, t, n, r) {
			let i = e.getNode(), a = i.getChildAtIndex(e.offset), o = D();
			if (o.setFormat(n), o.setStyle(r), Xi(a)) a.splice(0, 0, [o]);
			else {
				let e = z(i) ? B().append(o) : o;
				a === null ? i.append(e) : a.insertBefore(e);
			}
			e.is(t) && t.set(o.__key, 0, "text"), e.set(o.__key, 0, "text");
		}(a, o, r, i), o.type === "element" && ms(o, $(ps(o, "next")));
		let s = a.offset, c = o.offset, l = this.getNodes(), u = l.length, d = l[0];
		O(d) || f(26);
		let p = d.getTextContent().length, m = d.getParentOrThrow(), h = l[u - 1];
		if (u === 1 && o.type === "element" && (c = p, o.set(a.key, c, "text")), this.isCollapsed() && s === p && (ma(d) || !d.canInsertTextAfter() || !m.canInsertTextAfter() && d.getNextSibling() === null)) {
			let t = d.getNextSibling();
			if (O(t) && t.canInsertTextBefore() && !ma(t) || (t = D(), t.setFormat(r), t.setStyle(i), m.canInsertTextAfter() ? d.insertAfter(t) : m.insertAfter(t)), t.select(0, 0), d = t, e !== "") return void this.insertText(e);
		} else if (this.isCollapsed() && s === 0 && (ma(d) || !d.canInsertTextBefore() || !m.canInsertTextBefore() && d.getPreviousSibling() === null)) {
			let t = d.getPreviousSibling();
			if (O(t) && !ma(t) || (t = D(), t.setFormat(r), m.canInsertTextBefore() ? d.insertBefore(t) : m.insertBefore(t)), t.select(), d = t, e !== "") return void this.insertText(e);
		} else if (d.isSegmented() && s !== p) {
			let e = D(d.getTextContent());
			e.setFormat(r), d.replace(e), d = e;
		} else if (!this.isCollapsed() && e !== "") {
			let t = h.getParent();
			if (!m.canInsertTextBefore() || !m.canInsertTextAfter() || L(t) && (!t.canInsertTextBefore() || !t.canInsertTextAfter())) return this.insertText(""), Gr(this.anchor, this.focus, null), void this.insertText(e);
		}
		if (u === 1) {
			if (pa(d)) {
				let t = D(e);
				t.select(), d.replace(t);
				return;
			}
			let t = d.getFormat(), n = d.getStyle();
			if (s !== c || t === r && n === i) {
				if (Ar(d)) {
					let t = D(e);
					t.setFormat(r), t.setStyle(i), t.select(), d.replace(t);
					return;
				}
			} else {
				if (d.getTextContent() !== "") {
					let t = D(e);
					if (t.setFormat(r), t.setStyle(i), t.select(), s === 0) d.insertBefore(t, !1);
					else {
						let [e] = d.splitText(s);
						e.insertAfter(t, !1);
					}
					t.isComposing() && this.anchor.type === "text" && (this.anchor.offset -= e.length);
					return;
				}
				d.setFormat(r), d.setStyle(i);
			}
			let a = c - s;
			d = d.spliceText(s, a, e, !0), d.getTextContent() === "" ? d.remove() : this.anchor.type === "text" && (d.isComposing() ? this.anchor.offset -= e.length : (this.format = t, this.style = n));
		} else {
			let t = /* @__PURE__ */ new Set([...d.getParentKeys(), ...h.getParentKeys()]), n = L(d) ? d : d.getParentOrThrow(), r = L(h) ? h : h.getParentOrThrow(), i = h;
			if (!n.is(r) && r.isInline()) do
				i = r, r = r.getParentOrThrow();
			while (r.isInline());
			if (o.type === "text" && (c !== 0 || h.getTextContent() === "") || o.type === "element" && h.getIndexWithinParent() < c) {
				if (O(h) && !pa(h) && c !== h.getTextContentSize()) {
					if (h.isSegmented()) {
						let e = D(h.getTextContent());
						h.replace(e), h = e;
					}
					z(o.getNode()) || o.type !== "text" || (h = h.spliceText(0, c, "")), t.add(h.__key);
				} else {
					let e = h.getParentOrThrow();
					e.canBeEmpty() || e.getChildrenSize() !== 1 ? h.remove() : e.remove();
				}
			} else t.add(h.__key);
			let a = r.getChildren(), f = new Set(l), m = n.is(r), g = n.isInline() && d.getNextSibling() === null ? n : d;
			for (let e = a.length - 1; e >= 0; e--) {
				let t = a[e];
				if (t.is(d) || L(t) && t.isParentOf(d)) break;
				t.isAttached() && (!f.has(t) || t.is(i) ? m || g.insertAfter(t, !1) : t.remove());
			}
			if (!m) {
				let e = r, n = null;
				for (; e !== null;) {
					let r = e.getChildren(), i = r.length;
					(i === 0 || r[i - 1].is(n)) && (t.delete(e.__key), n = e), e = e.getParent();
				}
			}
			if (pa(d)) {
				if (s === p) d.select();
				else {
					let t = D(e);
					t.select(), d.replace(t);
				}
			} else d = d.spliceText(s, p - s, e, !0), d.getTextContent() === "" ? d.remove() : d.isComposing() && this.anchor.type === "text" && (this.anchor.offset -= e.length);
			for (let e = 1; e < u; e++) {
				let n = l[e], r = n.__key;
				t.has(r) || n.remove();
			}
		}
	}
	removeText() {
		let e = A() === this;
		gs(this, xs(_s(this))), e && A() !== this && W(this);
	}
	formatText(e, t = null) {
		if (this.isCollapsed()) return this.toggleFormat(e), void V(null);
		let n = this.getNodes(), r = [];
		for (let e of n) O(e) && r.push(e);
		let i = (t) => {
			n.forEach(((n) => {
				if (L(n)) {
					let r = n.getFormatFlags(e, t);
					n.setTextFormat(r);
				}
			}));
		}, a = r.length;
		if (a === 0) return this.toggleFormat(e), V(null), void i(t);
		let o = this.anchor, s = this.focus, c = this.isBackward(), l = c ? s : o, u = c ? o : s, d = 0, f = r[0], p = l.type === "element" ? 0 : l.offset;
		if (l.type === "text" && p === f.getTextContentSize() && (d = 1, f = r[1], p = 0), f == null) return;
		let m = f.getFormatFlags(e, t);
		i(m);
		let h = a - 1, g = r[h], _ = u.type === "text" ? u.offset : g.getTextContentSize();
		if (f.is(g)) {
			if (p === _) return;
			if (ma(f) || p === 0 && _ === f.getTextContentSize()) f.setFormat(m);
			else {
				let e = f.splitText(p, _), t = p === 0 ? e[0] : e[1];
				t.setFormat(m), l.type === "text" && l.set(t.__key, 0, "text"), u.type === "text" && u.set(t.__key, _ - p, "text");
			}
			this.format = m;
			return;
		}
		p === 0 || ma(f) || ([, f] = f.splitText(p), p = 0), f.setFormat(m);
		let v = g.getFormatFlags(e, m);
		_ > 0 && (_ === g.getTextContentSize() || ma(g) || ([g] = g.splitText(_)), g.setFormat(v));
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
			let t = A();
			return k(t) || f(134), t.insertNodes(e);
		}
		let t = (this.isBackward() ? this.focus : this.anchor).getNode(), n = Co(t, X), r = e[e.length - 1];
		if (L(n) && "__language" in n) {
			if ("__language" in e[0]) this.insertText(e[0].getTextContent());
			else {
				let t = ci(this);
				n.splice(t, 0, e), r.selectEnd();
			}
			return;
		}
		if (!e.some(((e) => (L(e) || R(e)) && !e.isInline()))) {
			L(n) || f(211, t.constructor.name, t.getType());
			let i = ci(this);
			n.splice(i, 0, e), r.selectEnd();
			return;
		}
		let i = function(e) {
			let t = B(), n = null;
			for (let r = 0; r < e.length; r++) {
				let i = e[r], a = ur(i);
				if (a || R(i) && i.isInline() || L(i) && i.isInline() || O(i) || i.isParentRequired()) {
					if (n === null && (n = i.createParentElementNode(), t.append(n), a)) continue;
					n !== null && n.append(i);
				} else t.append(i), n = null;
			}
			return t;
		}(e), a = i.getLastDescendant(), o = i.getChildren(), s = !L(n) || !n.isEmpty() ? this.insertParagraph() : null, c = o[o.length - 1], l = o[0];
		var u;
		L(u = l) && X(u) && !u.isEmpty() && L(n) && (!n.isEmpty() || n.canMergeWhenEmpty()) && (L(n) || f(211, t.constructor.name, t.getType()), n.append(...l.getChildren()), l = o[1]), l && (n === null && f(212, t.constructor.name, t.getType()), function(e, t, n) {
			let r = t.getParentOrThrow().getLastChild(), i = t, a = [t];
			for (; i !== r;) i.getNextSibling() || f(140), i = i.getNextSibling(), a.push(i);
			let o = e;
			for (let e of a) o = o.insertAfter(e);
		}(n, l));
		let d = Co(a, X);
		s && L(d) && (s.canMergeWhenEmpty() || X(c)) && (d.append(...s.getChildren()), s.remove()), L(n) && n.isEmpty() && n.remove(), a.selectEnd();
		let p = L(n) ? n.getLastChild() : null;
		ur(p) && d !== n && p.remove();
	}
	insertParagraph() {
		if (this.anchor.key === "root") {
			let e = B();
			return U().splice(this.anchor.offset, 0, [e]), e.select(), e;
		}
		let e = ci(this), t = Co(this.anchor.getNode(), X);
		L(t) || f(213);
		let n = t.getChildAtIndex(e), r = n ? [n, ...n.getNextSiblings()] : [], i = t.insertNewAfter(this, !1);
		return i ? (i.append(...r), i.selectStart(), i) : null;
	}
	insertLineBreak(e) {
		let t = lr();
		if (this.insertNodes([t]), e) {
			let e = t.getParentOrThrow(), n = t.getIndexWithinParent();
			e.select(n, n);
		}
	}
	extract() {
		let e = this.getNodes(), t = e.length, n = t - 1, r = this.anchor, i = this.focus, a = e[0], o = e[n], [s, c] = zr(this);
		if (t === 0) return [];
		if (t === 1) {
			if (O(a) && !this.isCollapsed()) {
				let e = s > c ? c : s, t = s > c ? s : c, n = a.splitText(e, t), r = e === 0 ? n[0] : n[1];
				return r == null ? [] : [r];
			}
			return [a];
		}
		let l = r.isBefore(i);
		if (O(a)) {
			let t = l ? s : c;
			t === a.getTextContentSize() ? e.shift() : t !== 0 && ([, a] = a.splitText(t), e[0] = a);
		}
		if (O(o)) {
			let t = o.getTextContent().length, r = l ? c : s;
			r === 0 ? e.pop() : r !== t && ([o] = o.splitText(r), e[n] = o);
		}
		return e;
	}
	modify(e, t, n) {
		if (ui(this, e, t, n)) return;
		let r = e === "move", i = F(), a = ho(q(i));
		if (!a) return;
		let o = i._blockCursorElement, s = i._rootElement, c = this.focus.getNode();
		if (s === null || o === null || !L(c) || c.isInline() || c.canBeEmpty() || mo(o, i, s), this.dirty) {
			let e = Qa(i, this.anchor.key), t = Qa(i, this.focus.key);
			this.anchor.type === "text" && (e = _a(e)), this.focus.type === "text" && (t = _a(t)), e && t && ii(a, e, this.anchor.offset, t, this.focus.offset);
		}
		if (function(e, t, n, r) {
			e.modify(t, n, r);
		}(a, e, t ? "backward" : "forward", n), a.rangeCount > 0) {
			let e = a.getRangeAt(0), n = this.anchor.getNode(), i = z(n) ? n : so(n);
			if (this.applyDOMRange(e), this.dirty = !0, !r) {
				let n = this.getNodes(), r = [], o = !1;
				for (let e = 0; e < n.length; e++) {
					let t = n[e];
					io(t, i) ? r.push(t) : o = !0;
				}
				if (o && r.length > 0) {
					if (t) {
						let e = r[0];
						L(e) ? e.selectStart() : e.getParentOrThrow().selectStart();
					} else {
						let e = r[r.length - 1];
						L(e) ? e.selectEnd() : e.getParentOrThrow().selectEnd();
					}
				}
				a.anchorNode === e.startContainer && a.anchorOffset === e.startOffset || function(e) {
					let t = e.focus, n = e.anchor, r = n.key, i = n.offset, a = n.type;
					n.set(t.key, t.offset, t.type, !0), t.set(r, i, a, !0);
				}(this);
			}
		}
		n === "lineboundary" && ui(this, e, t, n, "decorators");
	}
	forwardDeletion(e, t, n) {
		if (!n && (e.type === "element" && L(t) && e.offset === t.getChildrenSize() || e.type === "text" && e.offset === t.getTextContentSize())) {
			let e = t.getParent(), n = t.getNextSibling() || (e === null ? null : e.getNextSibling());
			if (L(n) && n.isShadowRoot()) return !0;
		}
		return !1;
	}
	deleteCharacter(e) {
		let t = this.isCollapsed();
		if (this.isCollapsed()) {
			let t = this.anchor, n = t.getNode();
			if (this.forwardDeletion(t, n, e)) return;
			let r = is(ps(t, e ? "previous" : "next"));
			if (r.getTextSlices().every(((e) => e === null || e.distance === 0))) {
				let e = { type: "initial" };
				for (let t of r.iterNodeCarets("shadowRoot")) if (Z(t)) {
					if (!t.origin.isInline()) {
						if (t.origin.isShadowRoot()) {
							if (e.type === "merge-block") break;
							if (L(r.anchor.origin) && r.anchor.origin.isEmpty()) {
								let e = $(t);
								gs(this, os(e, e)), r.anchor.origin.remove();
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
					if (Go(t)) {
						if (L(t.origin)) {
							if (t.origin.isInline()) {
								if (!t.origin.isParentOf(r.anchor.origin)) break;
							} else e = {
								block: t.origin,
								type: "merge-next-block"
							};
							continue;
						}
						if (R(t.origin)) {
							if (!t.origin.isIsolated()) {
								if (e.type === "merge-next-block" && (t.origin.isKeyboardSelectable() || !t.origin.isInline()) && L(r.anchor.origin) && r.anchor.origin.isEmpty()) {
									r.anchor.origin.remove();
									let e = Xr();
									e.add(t.origin.getKey()), W(e);
								} else t.origin.remove();
							}
							return;
						}
						break;
					}
				}
				if (e.type === "merge-block") {
					let { caret: t, block: n } = e;
					return gs(this, os(!t.origin.isEmpty() && n.isEmpty() ? vs(Q(n, t.direction)) : r.anchor, t)), this.removeText();
				}
			}
			let i = this.focus;
			if (this.modify("extend", e, "character"), this.isCollapsed()) {
				if (e && t.offset === 0 && Br(this, t.getNode())) return;
			} else {
				let r = i.type === "text" ? i.getNode() : null;
				if (n = t.type === "text" ? t.getNode() : null, r !== null && r.isSegmented()) {
					let t = i.offset, a = r.getTextContentSize();
					if (r.is(n) || e && t !== a || !e && t !== 0) return void Hr(r, e, t);
				} else if (n !== null && n.isSegmented()) {
					let i = t.offset, a = n.getTextContentSize();
					if (n.is(r) || e && i !== 0 || !e && i !== a) return void Hr(n, e, i);
				}
				(function(e, t) {
					let n = e.anchor, r = e.focus, i = n.getNode();
					if (i === r.getNode() && n.type === "text" && r.type === "text") {
						let e = n.offset, a = r.offset, o = e < a, s = o ? e : a, c = o ? a : e, l = c - 1;
						s !== l && (function(e) {
							return !(ja(e) || Vr(e));
						})(i.getTextContent().slice(s, c)) && (t ? r.set(r.key, l, r.type) : n.set(n.key, l, n.type));
					}
				})(this, e);
			}
		}
		if (this.removeText(), e && !t && this.isCollapsed() && this.anchor.type === "element" && this.anchor.offset === 0) {
			let e = this.anchor.getNode();
			e.isEmpty() && z(e.getParent()) && e.getPreviousSibling() === null && Br(this, e);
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
function Lr(e) {
	return e instanceof Fr;
}
function Rr(e) {
	let t = e.offset;
	if (e.type === "text") return t;
	let n = e.getNode();
	return t === n.getChildrenSize() ? n.getTextContent().length : 0;
}
function zr(e) {
	let t = e.getStartEndPoints();
	if (t === null) return [0, 0];
	let [n, r] = t;
	return n.type === "element" && r.type === "element" && n.key === r.key && n.offset === r.offset ? [0, 0] : [Rr(n), Rr(r)];
}
function Br(e, t) {
	for (let n = t; n; n = n.getParent()) {
		if (L(n)) {
			if (n.collapseAtStart(e)) return !0;
			if (J(n)) break;
		}
		if (n.getPreviousSibling()) break;
	}
	return !1;
}
var Vr = (() => {
	try {
		let e = /* @__PURE__ */ RegExp("\\p{Emoji}", "u"), t = e.test.bind(e);
		if (t("❤️") && t("#️⃣") && t("👍")) return t;
	} catch {}
	return () => !1;
})();
function Hr(e, t, n) {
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
function Ur(e, t, n, r) {
	let i, a = t;
	if (Y(e)) {
		let o = !1, s = e.childNodes, c = s.length, l = r._blockCursorElement;
		a === c && (o = !0, a = c - 1);
		let u = s[a], d = !1;
		if (u === l) u = s[a + 1], d = !0;
		else if (l !== null) {
			let n = l.parentNode;
			e === n && t > Array.prototype.indexOf.call(n.children, l) && a--;
		}
		if (i = Aa(u), O(i)) a = Xo(i, o ? "next" : "previous");
		else {
			let s = Aa(e);
			if (s === null) return null;
			if (L(s)) {
				let c = r.getElementByKey(s.getKey());
				c === null && f(214);
				let l = s.getDOMSlot(c);
				[s, a] = l.resolveChildIndex(s, c, e, t), L(s) || f(215), o && a >= s.getChildrenSize() && (a = Math.max(0, s.getChildrenSize() - 1));
				let u = s.getChildAtIndex(a);
				if (L(u) && function(e, t, n) {
					let r = e.getParent();
					return n === null || r === null || !r.canBeEmpty() || r !== n.getNode();
				}(u, 0, n)) {
					let e = o ? u.getLastDescendant() : u.getFirstDescendant();
					e === null ? s = u : (u = e, s = L(u) ? u : u.getParentOrThrow()), a = 0;
				}
				O(u) ? (i = u, s = null, a = Xo(u, o ? "next" : "previous")) : u !== s && o && !d && (L(s) || f(216), a = Math.min(s.getChildrenSize(), a + 1));
			} else {
				let n = s.getIndexWithinParent();
				a = t === 0 && R(s) && Aa(e) === s ? n : n + 1, s = s.getParentOrThrow();
			}
			if (L(s)) return Mr(s.__key, a, "element");
		}
	} else i = Aa(e);
	return O(i) ? Mr(i.__key, Xo(i, a, "clamp"), "text") : null;
}
function Wr(e, t, n) {
	let r = e.offset, i = e.getNode();
	if (r === 0) {
		let r = i.getPreviousSibling(), a = i.getParent();
		if (t) {
			if ((n || !t) && r === null && L(a) && a.isInline()) {
				let t = a.getPreviousSibling();
				O(t) && e.set(t.__key, t.getTextContent().length, "text");
			}
		} else L(r) && !n && r.isInline() ? e.set(r.__key, r.getChildrenSize(), "element") : O(r) && e.set(r.__key, r.getTextContent().length, "text");
	} else if (r === i.getTextContent().length) {
		let r = i.getNextSibling(), a = i.getParent();
		if (t && L(r) && r.isInline()) e.set(r.__key, 0, "element");
		else if ((n || t) && r === null && L(a) && a.isInline() && !a.canInsertTextAfter()) {
			let t = a.getNextSibling();
			O(t) && e.set(t.__key, 0, "text");
		}
	}
}
function Gr(e, t, n) {
	if (e.type === "text" && t.type === "text") {
		let r = e.isBefore(t), i = e.is(t);
		Wr(e, r, i), Wr(t, !r, i), i && t.set(e.key, e.offset, e.type);
		let a = F();
		if (a.isComposing() && a._compositionKey !== e.key && k(n)) {
			let r = n.anchor, i = n.focus;
			e.set(r.key, r.offset, r.type, !0), t.set(i.key, i.offset, i.type, !0);
		}
	}
}
function Kr(e, t, n, r, i, a) {
	if (e === null || n === null || !la(i, e, n)) return null;
	let o = Ur(e, t, k(a) ? a.anchor : null, i);
	if (o === null) return null;
	let s = Ur(n, r, k(a) ? a.focus : null, i);
	if (s === null) return null;
	if (o.type === "element" && s.type === "element") {
		let t = Aa(e), r = Aa(n);
		if (R(t) && R(r)) return null;
	}
	return Gr(o, s, a), [o, s];
}
function qr(e) {
	return L(e) && !e.isInline();
}
function Jr(e, t, n, r, i, a) {
	let o = gi(), s = new Ir(Mr(e, t, i), Mr(n, r, a), 0, "");
	return s.dirty = !0, o._selection = s, s;
}
function Yr() {
	return new Ir(Mr("root", 0, "element"), Mr("root", 0, "element"), 0, "");
}
function Xr() {
	return new Fr(/* @__PURE__ */ new Set());
}
function Zr(e, t) {
	return Qr(null, e, t, null);
}
function Qr(e, t, n, r) {
	let i = n._window;
	if (i === null) return null;
	let a = r || i.event, o = a ? a.type : void 0, s = o === "selectionchange", c = !Ae && (s || o === "beforeinput" || o === "compositionstart" || o === "compositionend" || o === "click" && a && a.detail === 3 || o === "drop" || o === void 0), l, u, d, f;
	if (k(e) && !c) return e.clone();
	if (t === null) return null;
	if (l = t.anchorNode, u = t.focusNode, d = t.anchorOffset, f = t.focusOffset, s && k(e) && !la(n, l, u)) return e.clone();
	let p = Kr(l, d, u, f, n, e);
	if (p === null) return null;
	let [m, h] = p;
	return new Ir(m, h, k(e) ? e.format : 0, k(e) ? e.style : "");
}
function A() {
	return gi()._selection;
}
function $r() {
	return F()._editorState._selection;
}
function ei(e, t, n, r = 1) {
	let i = e.anchor, a = e.focus, o = i.getNode(), s = a.getNode();
	if (!t.is(o) && !t.is(s)) return;
	let c = t.__key;
	if (e.isCollapsed()) {
		let t = i.offset;
		if (n <= t && r > 0 || n < t && r < 0) {
			let n = Math.max(0, t + r);
			i.set(c, n, "element"), a.set(c, n, "element"), ti(e);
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
	ti(e);
}
function ti(e) {
	let t = e.anchor, n = t.offset, r = e.focus, i = r.offset, a = t.getNode(), o = r.getNode();
	if (e.isCollapsed()) {
		if (!L(a)) return;
		let e = a.getChildrenSize(), i = n >= e, o = i ? a.getChildAtIndex(e - 1) : a.getChildAtIndex(n);
		if (O(o)) {
			let e = 0;
			i && (e = o.getTextContentSize()), t.set(o.__key, e, "text"), r.set(o.__key, e, "text");
		}
	} else {
		if (L(a)) {
			let e = a.getChildrenSize(), r = n >= e, i = r ? a.getChildAtIndex(e - 1) : a.getChildAtIndex(n);
			if (O(i)) {
				let e = 0;
				r && (e = i.getTextContentSize()), t.set(i.__key, e, "text");
			}
		}
		if (L(o)) {
			let e = o.getChildrenSize(), t = i >= e, n = t ? o.getChildAtIndex(e - 1) : o.getChildAtIndex(i);
			if (O(n)) {
				let e = 0;
				t && (e = n.getTextContentSize()), r.set(n.__key, e, "text");
			}
		}
	}
}
function ni(e, t, n, r, i) {
	let a = null, o = 0, s = null;
	r === null ? i !== null && (a = i.__key, O(i) ? s = "text" : L(i) && (s = "element")) : (a = r.__key, O(r) ? (o = r.getTextContentSize(), s = "text") : L(r) && (o = r.getChildrenSize(), s = "element")), a !== null && s !== null ? e.set(a, o, s) : (o = t.getIndexWithinParent(), o === -1 && (o = n.getChildrenSize()), e.set(n.__key, o, "element"));
}
function ri(e, t, n, r, i) {
	e.type === "text" ? e.set(n, e.offset + (t ? 0 : i), "text") : e.offset > r.getIndexWithinParent() && e.set(e.key, e.offset - 1, "element");
}
function ii(e, t, n, r, i) {
	try {
		e.setBaseAndExtent(t, n, r, i);
	} catch {}
}
function ai(e, t, n, r, i, a, o) {
	let s = r.anchorNode, c = r.focusNode, l = r.anchorOffset, u = r.focusOffset, d = document.activeElement;
	if (i.has("collaboration") && d !== a || d !== null && ca(d)) return;
	if (!k(t)) return void (e !== null && la(n, s, c) && r.removeAllRanges());
	let f = t.anchor, p = t.focus, m = f.key, h = p.key, g = Qa(n, m), _ = Qa(n, h), v = f.offset, y = p.offset, b = t.format, x = t.style, ee = t.isCollapsed(), te = g, S = _, ne = !1;
	if (f.type === "text") {
		te = _a(g);
		let e = f.getNode();
		ne = e.getFormat() !== b || e.getStyle() !== x;
	} else k(e) && e.anchor.type === "text" && (ne = !0);
	var re, ie, ae, oe, se;
	if (p.type === "text" && (S = _a(_)), te !== null && S !== null && (ee && (e === null || ne || k(e) && (e.format !== b || e.style !== x)) && (re = b, ie = x, ae = v, oe = m, se = performance.now(), Wn = [
		re,
		ie,
		ae,
		oe,
		se
	]), l !== v || u !== y || s !== te || c !== S || r.type === "Range" && ee || (d !== null && a.contains(d) || a.focus({ preventScroll: !0 }), f.type === "element"))) {
		if (ii(r, te, v, S, y), !i.has("skip-scroll-into-view") && t.isCollapsed() && a !== null && a === document.activeElement) {
			let e = k(t) && t.anchor.type === "element" ? te.childNodes[v] || null : r.rangeCount > 0 ? r.getRangeAt(0) : null;
			if (e !== null) {
				let t;
				if (e instanceof Text) {
					let n = document.createRange();
					n.selectNode(e), t = n.getBoundingClientRect();
				} else t = e.getBoundingClientRect();
				(function(e, t, n) {
					let r = eo(n), i = ao(r);
					if (r === null || i === null) return;
					let { top: a, bottom: o } = t, s = 0, c = 0, l = n;
					for (; l !== null;) {
						let t = l === r.body;
						if (t) s = 0, c = q(e).innerHeight;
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
						l = $a(l);
					}
				})(n, t, a);
			}
		}
		Ln = !0;
	}
}
function oi(e) {
	let t = A() || $r();
	t === null && (t = U().selectEnd()), t.insertNodes(e);
}
function si() {
	let e = A();
	return e === null ? "" : e.getTextContent();
}
function ci(e) {
	let t = e;
	e.isCollapsed() || t.removeText();
	let n = A();
	k(n) && (t = n), k(t) || f(161);
	let r = t.anchor, i = r.getNode(), a = r.offset;
	for (; !X(i);) {
		let e = i;
		if ([i, a] = li(i, a), e.is(i)) break;
	}
	return a;
}
function li(e, t) {
	let n = e.getParent();
	if (!n) {
		let e = B();
		return U().append(e), e.select(), [U(), 0];
	}
	if (O(e)) {
		let r = e.splitText(t);
		if (r.length === 0) return [n, e.getIndexWithinParent()];
		let i = t === 0 ? 0 : 1;
		return [n, r[0].getIndexWithinParent() + i];
	}
	if (!L(e) || t === 0) return [n, e.getIndexWithinParent()];
	let r = e.getChildAtIndex(t);
	if (r) {
		let n = new Ir(Mr(e.__key, t, "element"), Mr(e.__key, t, "element"), 0, ""), i = e.insertNewAfter(n);
		i && i.append(r, ...r.getNextSiblings());
	}
	return [n, e.getIndexWithinParent() + 1];
}
function ui(e, t, n, r, i = "decorators-and-blocks") {
	if (t === "move" && r === "character" && !e.isCollapsed()) {
		let [t, r] = n === e.isBackward() ? [e.focus, e.anchor] : [e.anchor, e.focus];
		return r.set(t.key, t.offset, t.type), !0;
	}
	let a = ps(e.focus, n ? "previous" : "next"), o = r === "lineboundary", s = t === "move", c = a, l = i === "decorators-and-blocks";
	if (!Ss(c)) {
		for (let e of c) {
			l = !1;
			let { origin: t } = e;
			if (!R(t) || t.isIsolated() || (c = e, !o || !t.isInline())) break;
		}
		if (l) for (let e of is(a).iterNodeCarets(t === "extend" ? "shadowRoot" : "root")) {
			if (Z(e)) e.origin.isInline() || (c = e);
			else {
				if (L(e.origin)) continue;
				R(e.origin) && !e.origin.isInline() && (c = e);
			}
			break;
		}
	}
	if (c === a) return !1;
	if (s && !o && R(c.origin) && c.origin.isKeyboardSelectable()) {
		let e = Xr();
		return e.add(c.origin.getKey()), W(e), !0;
	}
	return c = $(c), s && ms(e.anchor, c), ms(e.focus, c), l || !o;
}
var j = null, M = null, N = !1, di = !1, fi = 0, pi = {
	characterData: !0,
	childList: !0,
	subtree: !0
};
function mi() {
	return N || j !== null && j._readOnly;
}
function P() {
	N && f(13);
}
function hi() {
	fi > 99 && f(14);
}
function gi() {
	return j === null && f(195, _i()), j;
}
function F() {
	return M === null && f(196, _i()), M;
}
function _i() {
	let e = 0, t = /* @__PURE__ */ new Set(), n = $i.version;
	if (typeof window < "u") for (let r of document.querySelectorAll("[contenteditable]")) {
		let i = fa(r);
		if (ua(i)) e++;
		else if (i) {
			let e = String(i.constructor.version || "<0.17.1");
			e === n && (e += " (separately built, likely a bundler configuration issue)"), t.add(e);
		}
	}
	let r = ` Detected on the page: ${e} compatible editor(s) with version ${n}`;
	return t.size && (r += ` and incompatible editors with versions ${Array.from(t).join(", ")}`), r;
}
function vi() {
	return M;
}
function yi(e, t, n) {
	let r = t.__type, i = ia(e, r), a = n.get(r);
	a === void 0 && (a = Array.from(i.transforms), n.set(r, a));
	let o = a.length;
	for (let e = 0; e < o && (a[e](t), t.isAttached()); e++);
}
function bi(e, t) {
	return e !== void 0 && e.__key !== t && e.isAttached();
}
function xi(e, t) {
	if (!t) return;
	let n = e._updateTags, r = t;
	Array.isArray(t) || (r = [t]);
	for (let e of r) n.add(e);
}
function Si(e) {
	return Ci(e, F()._nodes);
}
function Ci(e, t) {
	let n = e.type, r = t.get(n);
	r === void 0 && f(17, n);
	let i = r.klass;
	e.type !== i.getType() && f(18, i.name);
	let a = i.importJSON(e), o = e.children;
	if (L(a) && Array.isArray(o)) for (let e = 0; e < o.length; e++) {
		let n = Ci(o[e], t);
		a.append(n);
	}
	return a;
}
function wi(e, t, n) {
	let r = j, i = N, a = M;
	j = t, N = !0, M = e;
	try {
		return n();
	} finally {
		j = r, N = i, M = a;
	}
}
function Ti(e, t) {
	let n = e._pendingEditorState, r = e._rootElement, i = e._headless || r === null;
	if (n === null) return;
	let a = e._editorState, o = a._selection, s = n._selection, c = e._dirtyType !== oe, l = j, u = N, d = M, f = e._updating, p = e._observer, m = null;
	if (e._pendingEditorState = null, e._editorState = n, !i && c && p !== null) {
		M = e, j = n, N = !1, e._updating = !0;
		try {
			let t = e._dirtyType, r = e._dirtyElements, i = e._dirtyLeaves;
			p.disconnect(), m = Ft(a, n, e, t, r, i);
		} catch (t) {
			if (t instanceof Error && e._onError(t), di) throw t;
			Zi(e, null, r, n), ze(e), e._dirtyType = ce, di = !0, Ti(e, a), di = !1;
			return;
		} finally {
			p.observe(r, pi), e._updating = f, j = l, N = u, M = d;
		}
	}
	n._readOnly ||= !0;
	let h = e._dirtyLeaves, g = e._dirtyElements, _ = e._normalizedNodes, v = e._updateTags, y = e._deferred;
	c && (e._dirtyType = oe, e._cloneNotNeeded.clear(), e._dirtyLeaves = /* @__PURE__ */ new Set(), e._dirtyElements = /* @__PURE__ */ new Map(), e._normalizedNodes = /* @__PURE__ */ new Set(), e._updateTags = /* @__PURE__ */ new Set()), function(e, t) {
		let n = e._decorators, r = e._pendingDecorators || n, i = t._nodeMap, a;
		for (a in r) i.has(a) || (r === n && (r = Da(e)), delete r[a]);
	}(e, n);
	let b = i ? null : ho(q(e));
	if (e._editable && b !== null && (c || s === null || s.dirty) && r !== null && !v.has("skip-dom-selection")) {
		M = e, j = n;
		try {
			if (p !== null && p.disconnect(), c || s === null || s.dirty) {
				let t = e._blockCursorElement;
				t !== null && mo(t, e, r), ai(o, s, e, b, v, r);
			}
			(function(e, t, n) {
				let r = e._blockCursorElement;
				if (k(n) && n.isCollapsed() && n.anchor.type === "element" && t.contains(document.activeElement)) {
					let i = n.anchor, a = i.getNode(), o = i.offset, s = !1, c = null;
					if (o === a.getChildrenSize()) po(a.getChildAtIndex(o - 1)) && (s = !0);
					else {
						let t = a.getChildAtIndex(o);
						if (t !== null && po(t)) {
							let n = t.getPreviousSibling();
							(n === null || po(n)) && (s = !0, c = e.getElementByKey(t.__key));
						}
					}
					if (s) {
						let n = e.getElementByKey(a.__key);
						r === null && (e._blockCursorElement = r = function(e) {
							let t = e.theme, n = document.createElement("div");
							n.contentEditable = "false", n.setAttribute("data-lexical-cursor", "true");
							let r = t.blockCursor;
							return r !== void 0 && (typeof r == "string" && (r = t.blockCursor = S(r)), r !== void 0 && n.classList.add(...r)), n;
						}(e._config)), t.style.caretColor = "transparent", c === null ? n.appendChild(r) : n.insertBefore(r, c);
						return;
					}
				}
				r !== null && mo(r, e, t);
			})(e, r, s);
		} finally {
			p !== null && p.observe(r, pi), M = d, j = l;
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
	}(e, m, v, h, a), k(s) || s === null || o !== null && o.is(s) || e.dispatchCommand(Lt, void 0);
	let x = e._pendingDecorators;
	x !== null && (e._decorators = x, e._pendingDecorators = null, Ei("decorator", e, !0, x)), function(e, t, n) {
		let r = Oa(t), i = Oa(n);
		r !== i && Ei("textcontent", e, !0, i);
	}(e, t || a, n), Ei("update", e, !0, {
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
	}(e, y), function(e) {
		let t = e._updates;
		if (t.length !== 0) {
			let n = t.shift();
			if (n) {
				let [t, r] = n;
				Oi(e, t, r);
			}
		}
	}(e);
}
function Ei(e, t, n, ...r) {
	let i = t._updating;
	t._updating = n;
	try {
		let n = Array.from(t._listeners[e]);
		for (let e = 0; e < n.length; e++) n[e].apply(null, r);
	} finally {
		t._updating = i;
	}
}
function Di(e, t) {
	let n = e._updates, r = t || !1;
	for (; n.length !== 0;) {
		let t = n.shift();
		if (t) {
			let [n, i] = t, a = e._pendingEditorState, o;
			i !== void 0 && (o = i.onUpdate, i.skipTransforms && (r = !0), i.discrete && (a === null && f(191), a._flushSync = !0), o && e._deferred.push(o), xi(e, i.tag)), a == null ? Oi(e, n, i) : n();
		}
	}
	return r;
}
function Oi(e, t, n) {
	let r = e._updateTags, i, a = !1, o = !1;
	n !== void 0 && (i = n.onUpdate, xi(e, n.tag), a = n.skipTransforms || !1, o = n.discrete || !1), i && e._deferred.push(i);
	let s = e._editorState, c = e._pendingEditorState, l = !1;
	(c === null || c._readOnly) && (c = e._pendingEditorState = Fi(c || s), l = !0), c._flushSync = o;
	let u = j, d = N, p = M, m = e._updating;
	j = c, N = !1, e._updating = !0, M = e;
	let h = e._headless || e.getRootElement() === null;
	ta(null);
	try {
		l && (h ? s._selection !== null && (c._selection = s._selection.clone()) : c._selection = function(e, t) {
			let n = e.getEditorState()._selection, r = ho(q(e));
			return k(n) || n == null ? Qr(n, r, e, t) : n.clone();
		}(e, n && n.event || null));
		let r = e._compositionKey;
		t(), a = Di(e, a), function(e, t) {
			let n = t.getEditorState()._selection, r = e._selection;
			if (k(r)) {
				let e = r.anchor, t = r.focus, i;
				if (e.type === "text" && (i = e.getNode(), i.selectionTransform(n, r)), t.type === "text") {
					let e = t.getNode();
					i !== e && e.selectionTransform(n, r);
				}
			}
		}(c, e), e._dirtyType !== oe && (a ? function(e, t) {
			let n = t._dirtyLeaves, r = e._nodeMap;
			for (let e of n) {
				let t = r.get(e);
				O(t) && t.isAttached() && t.isSimpleText() && !t.isUnmergeable() && nt(t);
			}
		}(c, e) : function(e, t) {
			let n = t._dirtyLeaves, r = t._dirtyElements, i = e._nodeMap, a = Ca(), o = /* @__PURE__ */ new Map(), s = n, c = s.size, l = r, u = l.size;
			for (; c > 0 || u > 0;) {
				if (c > 0) {
					t._dirtyLeaves = /* @__PURE__ */ new Set();
					for (let e of s) {
						let r = i.get(e);
						O(r) && r.isAttached() && r.isSimpleText() && !r.isUnmergeable() && nt(r), r !== void 0 && bi(r, a) && yi(t, r, o), n.add(e);
					}
					if (s = t._dirtyLeaves, c = s.size, c > 0) {
						fi++;
						continue;
					}
				}
				t._dirtyLeaves = /* @__PURE__ */ new Set(), t._dirtyElements = /* @__PURE__ */ new Map(), l.delete("root") && l.set("root", !0);
				for (let e of l) {
					let n = e[0], s = e[1];
					if (r.set(n, s), !s) continue;
					let c = i.get(n);
					c !== void 0 && bi(c, a) && yi(t, c, o);
				}
				s = t._dirtyLeaves, c = s.size, l = t._dirtyElements, u = l.size, fi++;
			}
			t._dirtyLeaves = n, t._dirtyElements = r;
		}(c, e), Di(e), function(e, t, n, r) {
			let i = e._nodeMap, a = t._nodeMap, o = [];
			for (let [e] of r) {
				let t = a.get(e);
				t !== void 0 && (t.isAttached() || (L(t) && Oe(t, e, i, a, o, r), i.has(e) || r.delete(e), o.push(e)));
			}
			for (let e of o) a.delete(e);
			for (let e of n) {
				let t = a.get(e);
				t === void 0 || t.isAttached() || (i.has(e) || n.delete(e), a.delete(e));
			}
		}(s, c, e._dirtyLeaves, e._dirtyElements)), r !== e._compositionKey && (c._flushSync = !0);
		let i = c._selection;
		if (k(i)) {
			let e = c._nodeMap, t = i.anchor.key, n = i.focus.key;
			e.get(t) !== void 0 && e.get(n) !== void 0 || f(19);
		} else Lr(i) && i._nodes.size === 0 && (c._selection = null);
	} catch (t) {
		t instanceof Error && e._onError(t), e._pendingEditorState = s, e._dirtyType = ce, e._cloneNotNeeded.clear(), e._dirtyLeaves = /* @__PURE__ */ new Set(), e._dirtyElements.clear(), Ti(e);
		return;
	} finally {
		j = u, N = d, M = p, e._updating = m, fi = 0;
	}
	e._dirtyType !== oe || e._deferred.length > 0 || function(e, t) {
		let n = t.getEditorState()._selection, r = e._selection;
		if (r !== null) {
			if (r.dirty || !r.is(n)) return !0;
		} else if (n !== null) return !0;
		return !1;
	}(c, e) ? c._flushSync ? (c._flushSync = !1, Ti(e)) : l && oa((() => {
		Ti(e);
	})) : (c._flushSync = !1, l && (r.clear(), e._deferred = [], e._pendingEditorState = null));
}
function I(e, t, n) {
	M === e && n === void 0 ? t() : Oi(e, t, n);
}
var ki = class e {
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
		return t !== null && t.parentElement !== this.element && f(222), this.element.insertBefore(e, t), this;
	}
	removeChild(e) {
		return e.parentElement !== this.element && f(223), this.element.removeChild(e), this;
	}
	replaceChild(e, t) {
		return t.parentElement !== this.element && f(224), this.element.replaceChild(e, t), this;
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
			let t = e === "decorator" && (y || v);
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
		let i = Ai(t, n);
		i.push(r);
		let a = Ai(t, this.element), o = e.getIndexWithinParent();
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
function Ai(e, t) {
	let n = [], r = t;
	for (; r !== e && r !== null; r = r.parentNode) {
		let e = 0;
		for (let t = r.previousSibling; t !== null; t = t.previousSibling) e++;
		n.push(e);
	}
	return r !== e && f(225), n.reverse();
}
var ji = class extends or {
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
		return we[this.getFormat()] || "";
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
		let e = F()._dirtyElements;
		return e !== null && e.has(this.__key);
	}
	isLastChild() {
		let e = this.getLatest(), t = this.getParentOrThrow().getLastChild();
		return t !== null && t.is(e);
	}
	getAllTextNodes() {
		let e = [], t = this.getFirstChild();
		for (; t !== null;) {
			if (O(t) && e.push(t), L(t)) {
				let n = t.getAllTextNodes();
				e.push(...n);
			}
			t = t.getNextSibling();
		}
		return e;
	}
	getFirstDescendant() {
		let e = this.getFirstChild();
		for (; L(e);) {
			let t = e.getFirstChild();
			if (t === null) break;
			e = t;
		}
		return e;
	}
	getLastDescendant() {
		let e = this.getLastChild();
		for (; L(e);) {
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
			return L(e) && e.getLastDescendant() || e || null;
		}
		let r = t[e];
		return L(r) && r.getFirstDescendant() || r || null;
	}
	getFirstChild() {
		let e = this.getLatest().__first;
		return e === null ? null : H(e);
	}
	getFirstChildOrThrow() {
		let e = this.getFirstChild();
		return e === null && f(45, this.__key), e;
	}
	getLastChild() {
		let e = this.getLatest().__last;
		return e === null ? null : H(e);
	}
	getLastChildOrThrow() {
		let e = this.getLastChild();
		return e === null && f(96, this.__key), e;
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
			e += i.getTextContent(), L(i) && r !== n - 1 && !i.isInline() && (e += be);
		}
		return e;
	}
	getTextContentSize() {
		let e = 0, t = this.getChildren(), n = t.length;
		for (let r = 0; r < n; r++) {
			let i = t[r];
			e += i.getTextContentSize(), L(i) && r !== n - 1 && !i.isInline() && (e += 2);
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
			let t = Ce[e];
			return !!(this.getFormat() & t);
		}
		return !1;
	}
	hasTextFormat(e) {
		let t = C[e];
		return !!(this.getTextFormat() & t);
	}
	getFormatFlags(e, t) {
		return va(this.getLatest().__textFormat, e, t);
	}
	getTextStyle() {
		return this.getLatest().__textStyle;
	}
	select(e, t) {
		P();
		let n = A(), r = e, i = t, a = this.getChildrenSize();
		if (!this.canBeEmpty()) {
			if (e === 0 && t === 0) {
				let e = this.getFirstChild();
				if (O(e) || L(e)) return e.select(0, 0);
			} else if (!(e !== void 0 && e !== a || t !== void 0 && t !== a)) {
				let e = this.getLastChild();
				if (O(e) || L(e)) return e.select();
			}
		}
		r === void 0 && (r = a), i === void 0 && (i = a);
		let o = this.__key;
		return k(n) ? (n.anchor.set(o, r, "element"), n.focus.set(o, i, "element"), n.dirty = !0, n) : Jr(o, r, o, i, "element", "element");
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
		return this.getWritable().__format = e === "" ? 0 : Ce[e], this;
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
		e + t <= i || f(226, String(e), String(t), String(i));
		let o = a.__key, s = [], c = [], l = this.getChildAtIndex(e + t), u = null, d = i - t + r;
		if (e !== 0) {
			if (e === i) u = this.getLastChild();
			else {
				let t = this.getChildAtIndex(e);
				t !== null && (u = t.getPreviousSibling());
			}
		}
		if (t > 0) {
			let e = u === null ? this.getFirstChild() : u.getNextSibling();
			for (let n = 0; n < t; n++) {
				e === null && f(100);
				let t = e.getNextSibling(), n = e.__key;
				xa(e.getWritable()), c.push(n), e = t;
			}
		}
		let p = u;
		for (let e = 0; e < r; e++) {
			let t = n[e];
			p !== null && t.is(p) && (u = p = p.getPreviousSibling());
			let r = t.getWritable();
			r.__parent === o && d--, xa(r);
			let i = t.__key;
			if (p === null) a.__first = i, r.__prev = null;
			else {
				let e = p.getWritable();
				e.__next = i, r.__prev = e.__key;
			}
			t.__key === o && f(76), r.__parent = o, s.push(i), p = t;
		}
		if (e + t === i) p !== null && (p.getWritable().__next = null, a.__last = p.__key);
		else if (l !== null) {
			let e = l.getWritable();
			if (p !== null) {
				let t = p.getWritable();
				e.__prev = p.__key, t.__next = l.__key;
			} else e.__prev = null;
		}
		if (a.__size = d, c.length) {
			let e = A();
			if (k(e)) {
				let t = new Set(c), n = new Set(s), { anchor: r, focus: i } = e;
				Mi(r, t, n) && ni(r, r.getNode(), this, u, l), Mi(i, t, n) && ni(i, i.getNode(), this, u, l), d !== 0 || this.canBeEmpty() || J(this) || this.remove();
			}
		}
		return a;
	}
	getDOMSlot(e) {
		return new ki(e);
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
function L(e) {
	return e instanceof ji;
}
function Mi(e, t, n) {
	let r = e.getNode();
	for (; r;) {
		let e = r.__key;
		if (t.has(e) && !n.has(e)) return !0;
		r = r.getParent();
	}
	return !1;
}
var Ni = class extends or {
	decorate(e, t) {
		f(47);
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
function R(e) {
	return e instanceof Ni;
}
var Pi = class e extends ji {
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
		f(51);
	}
	getTextContent() {
		let e = this.__cachedText;
		return !mi() && F()._dirtyType !== oe || e === null ? super.getTextContent() : e;
	}
	remove() {
		f(52);
	}
	replace(e) {
		f(53);
	}
	insertBefore(e) {
		f(54);
	}
	insertAfter(e) {
		f(55);
	}
	updateDOM(e, t) {
		return !1;
	}
	splice(e, t, n) {
		for (let e of n) L(e) || R(e) || f(282);
		return super.splice(e, t, n);
	}
	static importJSON(e) {
		return U().updateFromJSON(e);
	}
	collapseAtStart() {
		return !0;
	}
};
function z(e) {
	return e instanceof Pi;
}
function Fi(e) {
	return new Ri(new Map(e._nodeMap));
}
function Ii() {
	return new Ri(/* @__PURE__ */ new Map([["root", new Pi()]]));
}
function Li(e) {
	let t = e.exportJSON(), n = e.constructor;
	if (t.type !== n.getType() && f(130, n.name), L(e)) {
		let r = t.children;
		Array.isArray(r) || f(59, n.name);
		let i = e.getChildren();
		for (let e = 0; e < i.length; e++) {
			let t = Li(i[e]);
			r.push(t);
		}
	}
	return t;
}
var Ri = class e {
	constructor(e, t) {
		this._nodeMap = e, this._selection = t || null, this._flushSync = !1, this._readOnly = !1;
	}
	isEmpty() {
		return this._nodeMap.size === 1 && this._selection === null;
	}
	read(e, t) {
		return wi(t && t.editor || null, this, e);
	}
	clone(t) {
		let n = new e(this._nodeMap, t === void 0 ? this._selection : t);
		return n._readOnly = !0, n;
	}
	toJSON() {
		return wi(null, this, (() => ({ root: Li(U()) })));
	}
}, zi = "historic", Bi = "history-push", Vi = "history-merge", Hi = "paste", Ui = "collaboration", Wi = "skip-collab", Gi = "skip-scroll-into-view", Ki = "skip-dom-selection", qi = class extends ji {
	static getType() {
		return "artificial";
	}
	createDOM(e) {
		return document.createElement("div");
	}
}, Ji = class e extends ji {
	static getType() {
		return "paragraph";
	}
	static clone(t) {
		return new e(t.__key);
	}
	createDOM(e) {
		let t = document.createElement("p"), n = Ga(e.theme, "paragraph");
		return n !== void 0 && t.classList.add(...n), t;
	}
	updateDOM(e, t, n) {
		return !1;
	}
	static importDOM() {
		return { p: (e) => ({
			conversion: Yi,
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
		return B().updateFromJSON(e);
	}
	exportJSON() {
		return {
			...super.exportJSON(),
			textFormat: this.getTextFormat(),
			textStyle: this.getTextStyle()
		};
	}
	insertNewAfter(e, t) {
		let n = B();
		n.setTextFormat(e.format), n.setTextStyle(e.style);
		let r = this.getDirection();
		return n.setDirection(r), n.setFormat(this.getFormatType()), n.setStyle(this.getStyle()), this.insertAfter(n, t), n;
	}
	collapseAtStart() {
		let e = this.getChildren();
		if (e.length === 0 || O(e[0]) && e[0].getTextContent().trim() === "") {
			if (this.getNextSibling() !== null) return this.selectNext(), this.remove(), !0;
			if (this.getPreviousSibling() !== null) return this.selectPrevious(), this.remove(), !0;
		}
		return !1;
	}
};
function Yi(e) {
	let t = B();
	return e.style && (t.setFormat(e.style.textAlign), ko(e, t)), { node: t };
}
function B() {
	return lo(new Ji());
}
function Xi(e) {
	return e instanceof Ji;
}
function Zi(e, t, n, r) {
	let i = e._keyToDOMMap;
	i.clear(), e._editorState = Ii(), e._pendingEditorState = r, e._compositionKey = null, e._dirtyType = oe, e._cloneNotNeeded.clear(), e._dirtyLeaves = /* @__PURE__ */ new Set(), e._dirtyElements.clear(), e._normalizedNodes = /* @__PURE__ */ new Set(), e._updateTags = /* @__PURE__ */ new Set(), e._updates = [], e._blockCursorElement = null;
	let a = e._observer;
	a !== null && (a.disconnect(), e._observer = null), t !== null && (t.textContent = ""), n !== null && (n.textContent = "", i.set("root", n));
}
function Qi(e) {
	let t = e || {}, n = vi(), r = t.theme || {}, i = e === void 0 ? n : t.parentEditor || null, a = t.disableEvents || !1, o = Ii(), s = t.namespace || (i === null ? Na() : i._config.namespace), c = t.editorState, l = [
		Pi,
		vr,
		sr,
		Or,
		Ji,
		qi,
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
			let { ownNodeConfig: i } = No(t), a = t.getType(), o = t.transform(), s = /* @__PURE__ */ new Set();
			i && i.$transform && s.add(i.$transform), o !== null && s.add(o), p.set(a, {
				exportDOM: d && d.export ? d.export.get(t) : void 0,
				klass: t,
				replace: n,
				replaceWithKlass: r,
				sharedNodeState: Ge(l[e]),
				transforms: s
			});
		}
	}
	let m = new $i(o, i, p, {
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
	return c !== void 0 && (m._pendingEditorState = c, m._dirtyType = ce), m;
}
var $i = class {
	constructor(e, t, n, r, i, a, o, s) {
		this._createEditorArgs = s, this._parentEditor = t, this._rootElement = null, this._editorState = e, this._pendingEditorState = null, this._compositionKey = null, this._deferred = [], this._keyToDOMMap = /* @__PURE__ */ new Map(), this._updates = [], this._updating = !1, this._listeners = {
			decorator: /* @__PURE__ */ new Set(),
			editable: /* @__PURE__ */ new Set(),
			mutation: /* @__PURE__ */ new Map(),
			root: /* @__PURE__ */ new Set(),
			textcontent: /* @__PURE__ */ new Set(),
			update: /* @__PURE__ */ new Set()
		}, this._commands = /* @__PURE__ */ new Map(), this._config = r, this._nodes = n, this._decorators = {}, this._pendingDecorators = null, this._dirtyType = oe, this._cloneNotNeeded = /* @__PURE__ */ new Set(), this._dirtyLeaves = /* @__PURE__ */ new Set(), this._dirtyElements = /* @__PURE__ */ new Map(), this._normalizedNodes = /* @__PURE__ */ new Set(), this._updateTags = /* @__PURE__ */ new Set(), this._observer = null, this._key = Na(), this._onError = i, this._htmlConversions = a, this._editable = o, this._headless = t !== null && t._headless, this._window = null, this._blockCursorElement = null;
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
		n === void 0 && f(35);
		let r = this._commands;
		r.has(e) || r.set(e, [
			/* @__PURE__ */ new Set(),
			/* @__PURE__ */ new Set(),
			/* @__PURE__ */ new Set(),
			/* @__PURE__ */ new Set(),
			/* @__PURE__ */ new Set()
		]);
		let i = r.get(e);
		i === void 0 && f(36, String(e));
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
		return t === void 0 && f(37, e.name), t;
	}
	resolveRegisteredNodeAfterReplacements(e) {
		for (; e.replaceWithKlass;) e = this.getRegisteredNode(e.replaceWithKlass);
		return e;
	}
	initializeMutationListener(e, t) {
		let n = this._editorState, r = Do(n).get(t.getType());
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
			let n = Do(e.getEditorState()), r = [];
			for (let e of t) {
				let t = n.get(e);
				t && r.push(t);
			}
			r.length !== 0 && e.update((() => {
				for (let e of r) for (let t of e.keys()) {
					let e = H(t);
					e && e.markDirty();
				}
			}), e._pendingEditorState === null ? { tag: Vi } : void 0);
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
		return K(this, e, t);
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
			let n = Ga(this._config.theme, "root"), r = this._pendingEditorState || this._editorState;
			if (this._rootElement = e, Zi(this, t, e, r), t !== null && (this._config.disableEvents || rr(t), n != null && t.classList.remove(...n)), e !== null) {
				let t = ao(e), r = e.style;
				r.userSelect = "text", r.whiteSpace = "pre-wrap", r.wordBreak = "break-word", e.setAttribute("data-lexical-editor", "true"), this._window = t, this._dirtyType = ce, ze(this), this._updateTags.add(Vi), Ti(this), this._config.disableEvents || function(e, t) {
					let n = e.ownerDocument, r = In.get(n);
					(r === void 0 || r < 1) && n.addEventListener("selectionchange", er), In.set(n, (r || 0) + 1), e.__lexicalEditor = t;
					let i = Qn(e);
					for (let n = 0; n < jn.length; n++) {
						let [r, a] = jn[n], o = typeof a == "function" ? (e) => {
							nr(e) || (tr(e), (t.isEditable() || r === "click") && a(e, t));
						} : (e) => {
							if (nr(e)) return;
							tr(e);
							let n = t.isEditable();
							switch (r) {
								case "cut": return n && K(t, bn, e);
								case "copy": return K(t, yn, e);
								case "paste": return n && K(t, Wt, e);
								case "dragstart": return n && K(t, gn, e);
								case "dragover": return n && K(t, _n, e);
								case "dragend": return n && K(t, vn, e);
								case "focus": return n && K(t, En, e);
								case "blur": return n && K(t, Dn, e);
								case "drop": return n && K(t, mn, e);
							}
						};
						e.addEventListener(r, o), i.push((() => {
							e.removeEventListener(r, o);
						}));
					}
				}(e, this), n != null && e.classList.add(...n);
			} else this._window = null, this._updateTags.add(Vi), Ti(this);
			Ei("root", this, !1, e, t);
		}
	}
	getElementByKey(e) {
		return this._keyToDOMMap.get(e) || null;
	}
	getEditorState() {
		return this._editorState;
	}
	setEditorState(e, t) {
		e.isEmpty() && f(38);
		let n = e;
		n._readOnly && (n = Fi(e), n._selection = e._selection ? e._selection.clone() : null), Re(this);
		let r = this._pendingEditorState, i = this._updateTags, a = t === void 0 ? null : t.tag;
		r === null || r.isEmpty() || (a != null && i.add(a), Ti(this)), this._pendingEditorState = n, this._dirtyType = ce, this._dirtyElements.set("root", !1), this._compositionKey = null, a != null && i.add(a), this._updating || Ti(this);
	}
	parseEditorState(e, t) {
		return function(e, t, n) {
			let r = Ii(), i = j, a = N, o = M, s = t._dirtyElements, c = t._dirtyLeaves, l = t._cloneNotNeeded, u = t._dirtyType;
			t._dirtyElements = /* @__PURE__ */ new Map(), t._dirtyLeaves = /* @__PURE__ */ new Set(), t._cloneNotNeeded = /* @__PURE__ */ new Set(), t._dirtyType = 0, j = r, N = !1, M = t, ta(null);
			try {
				let i = t._nodes;
				Ci(e.root, i), n && n(), r._readOnly = !0;
			} catch (e) {
				e instanceof Error && t._onError(e);
			} finally {
				t._dirtyElements = s, t._dirtyLeaves = c, t._cloneNotNeeded = l, t._dirtyType = u, j = i, N = a, M = o;
			}
			return r;
		}(typeof e == "string" ? JSON.parse(e) : e, this, t);
	}
	read(e) {
		return Ti(this), this.getEditorState().read(e, { editor: this });
	}
	update(e, t) {
		(function(e, t, n) {
			e._updating ? e._updates.push([t, n]) : Oi(e, t, n);
		})(this, e, t);
	}
	focus(e, t = {}) {
		let n = this._rootElement;
		n !== null && (n.setAttribute("autocapitalize", "off"), I(this, (() => {
			let r = A(), i = U();
			r === null ? i.getChildrenSize() !== 0 && (t.defaultSelection === "rootStart" ? i.selectStart() : i.selectEnd()) : r.dirty || W(r.clone()), no("focus"), ro((() => {
				n.removeAttribute("autocapitalize"), e && e();
			}));
		})), this._pendingEditorState === null && n.removeAttribute("autocapitalize"));
	}
	blur() {
		let e = this._rootElement;
		e !== null && e.blur();
		let t = ho(this._window);
		t !== null && t.removeAllRanges();
	}
	isEditable() {
		return this._editable;
	}
	setEditable(e) {
		this._editable !== e && (this._editable = e, Ei("editable", this, !0, e));
	}
	toJSON() {
		return { editorState: this._editorState.toJSON() };
	}
};
$i.version = "0.35.0+prod.esm";
var ea = null;
function ta(e) {
	ea = e;
}
var na = 1;
function ra() {
	na = 1;
}
function ia(e, t) {
	let n = aa(e, t);
	return n === void 0 && f(30, t), n;
}
function aa(e, t) {
	return e._nodes.get(t);
}
var oa = typeof queueMicrotask == "function" ? queueMicrotask : (e) => {
	Promise.resolve().then(e);
};
function sa(e) {
	return R(Ea(e));
}
function ca(e) {
	let t = document.activeElement;
	if (!Y(t)) return !1;
	let n = t.nodeName;
	return R(Ea(e)) && (n === "INPUT" || n === "TEXTAREA" || t.contentEditable === "true" && fa(t) == null);
}
function la(e, t, n) {
	let r = e.getRootElement();
	try {
		return r !== null && r.contains(t) && r.contains(n) && t !== null && !ca(t) && da(t) === e;
	} catch {
		return !1;
	}
}
function ua(e) {
	return e instanceof $i;
}
function da(e) {
	let t = e;
	for (; t != null;) {
		let e = fa(t);
		if (ua(e)) return e;
		t = $a(t);
	}
	return null;
}
function fa(e) {
	return e ? e.__lexicalEditor : null;
}
function pa(e) {
	return Ar(e) || e.isToken();
}
function ma(e) {
	return pa(e) || e.isSegmented();
}
function ha(e) {
	return yo(e) && e.nodeType === re;
}
function ga(e) {
	return yo(e) && e.nodeType === ie;
}
function _a(e) {
	let t = e;
	for (; t != null;) {
		if (ha(t)) return t;
		t = t.firstChild;
	}
	return null;
}
function va(e, t, n) {
	let r = C[t];
	if (n !== null && (e & r) == (n & r)) return e;
	let i = e ^ r;
	return t === "subscript" ? i &= ~C.superscript : t === "superscript" ? i &= ~C.subscript : t === "lowercase" ? (i &= ~C.uppercase, i &= ~C.capitalize) : t === "uppercase" ? (i &= ~C.lowercase, i &= ~C.capitalize) : t === "capitalize" && (i &= ~C.lowercase, i &= ~C.uppercase), i;
}
function ya(e) {
	return O(e) || ur(e) || R(e);
}
function ba(e, t) {
	let n = function() {
		let e = ea;
		return ea = null, e;
	}();
	if ((t ||= n && n.__key) != null) return void (e.__key = t);
	P(), hi();
	let r = F(), i = gi(), a = "" + na++;
	i._nodeMap.set(a, e), L(e) ? r._dirtyElements.set(a, !0) : r._dirtyLeaves.add(a), r._cloneNotNeeded.add(a), r._dirtyType = se, e.__key = a;
}
function xa(e) {
	let t = e.getParent();
	if (t !== null) {
		let n = e.getWritable(), r = t.getWritable(), i = e.getPreviousSibling(), a = e.getNextSibling(), o = a === null ? null : a.__key, s = i === null ? null : i.__key, c = i === null ? null : i.getWritable(), l = a === null ? null : a.getWritable();
		i === null && (r.__first = o), a === null && (r.__last = s), c !== null && (c.__next = o), l !== null && (l.__prev = s), n.__prev = null, n.__next = null, n.__parent = null, r.__size--;
	}
}
function Sa(e) {
	hi();
	let t = e.getLatest(), n = t.__parent, r = gi(), i = F(), a = r._nodeMap, o = i._dirtyElements;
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
	i._dirtyType = se, L(e) ? o.set(s, !0) : i._dirtyLeaves.add(s);
}
function V(e) {
	P();
	let t = F(), n = t._compositionKey;
	if (e !== n) {
		if (t._compositionKey = e, n !== null) {
			let e = H(n);
			e !== null && e.getWritable();
		}
		if (e !== null) {
			let t = H(e);
			t !== null && t.getWritable();
		}
	}
}
function Ca() {
	return mi() ? null : F()._compositionKey;
}
function H(e, t) {
	let n = (t || gi())._nodeMap.get(e);
	return n === void 0 ? null : n;
}
function wa(e, t) {
	let n = Ta(e, F());
	return n === void 0 ? null : H(n, t);
}
function Ta(e, t) {
	return e[`__lexicalKey_${t._key}`];
}
function Ea(e, t) {
	let n = e;
	for (; n != null;) {
		let e = wa(n, t);
		if (e !== null) return e;
		n = $a(n);
	}
	return null;
}
function Da(e) {
	let t = e._decorators, n = Object.assign({}, t);
	return e._pendingDecorators = n, n;
}
function Oa(e) {
	return e.read((() => U().getTextContent()));
}
function U() {
	return ka(gi());
}
function ka(e) {
	return e._nodeMap.get("root");
}
function W(e) {
	P();
	let t = gi();
	e !== null && (e.dirty = !0, e.setCachedNodes(null)), t._selection = e;
}
function Aa(e) {
	let t = F(), n = function(e, t) {
		let n = e;
		for (; n != null;) {
			let e = Ta(n, t);
			if (e !== void 0) return e;
			n = $a(n);
		}
		return null;
	}(e, t);
	return n === null ? e === t.getRootElement() ? H("root") : null : H(n);
}
function ja(e) {
	return /[\uD800-\uDBFF][\uDC00-\uDFFF]/g.test(e);
}
function Ma(e) {
	let t = [], n = e;
	for (; n !== null;) t.push(n), n = n._parentEditor;
	return t;
}
function Na() {
	return Math.random().toString(36).replace(/[^a-z]+/g, "").substring(0, 5);
}
function Pa(e) {
	return ha(e) ? e.nodeValue : null;
}
function Fa(e, t, n) {
	let r = ho(q(t));
	if (r === null) return;
	let i = r.anchorNode, { anchorOffset: a, focusOffset: o } = r;
	if (i !== null) {
		let t = Pa(i), r = Ea(i);
		if (t !== null && O(r)) {
			if (t === ye && n) {
				let e = n.length;
				t = n, a = e, o = e;
			}
			t !== null && Ia(r, t, a, o, e);
		}
	}
}
function Ia(e, t, n, r, i) {
	let a = e;
	if (a.isAttached() && (i || !a.isDirty())) {
		let o = a.isComposing(), s = t;
		(o || i) && t[t.length - 1] === ye && (s = t.slice(0, -1));
		let c = a.getTextContent();
		if (i || s !== c) {
			if (s === "") {
				if (V(null), v || y || te) a.remove();
				else {
					let e = F();
					setTimeout((() => {
						e.update((() => {
							a.isAttached() && a.remove();
						}));
					}), 20);
				}
				return;
			}
			let t = a.getParent(), i = $r(), c = a.getTextContentSize(), l = Ca(), u = a.getKey();
			if (a.isToken() || l !== null && u === l && !o || k(i) && (t !== null && !t.canInsertTextBefore() && i.anchor.offset === 0 || i.anchor.key === e.__key && i.anchor.offset === 0 && !a.canInsertTextBefore() && !o || i.focus.key === e.__key && i.focus.offset === c && !a.canInsertTextAfter() && !o)) return void a.markDirty();
			let d = A();
			if (!k(d) || n === null || r === null) return void La(a, s, d);
			if (d.setTextNodeRange(a, n, a, r), a.isSegmented()) {
				let e = D(a.getTextContent());
				a.replace(e), a = e;
			}
			La(a, s, d);
		}
	}
}
function La(e, t, n) {
	if (e.setTextContent(t), k(n)) {
		let t = e.getKey();
		for (let r of ["anchor", "focus"]) {
			let i = n[r];
			i.type === "text" && i.key === t && (i.offset = Xo(e, i.offset, "clamp"));
		}
	}
}
function Ra(e, t, n) {
	let r = t[n] || !1;
	return r === "any" || r === e[n];
}
function za(e, t) {
	return Ra(e, t, "altKey") && Ra(e, t, "ctrlKey") && Ra(e, t, "shiftKey") && Ra(e, t, "metaKey");
}
function G(e, t, n) {
	return za(e, n) && e.key.toLowerCase() === t.toLowerCase();
}
var Ba = {
	ctrlKey: !h,
	metaKey: h
}, Va = {
	altKey: h,
	ctrlKey: !h
};
function Ha(e) {
	return e.key === "Backspace";
}
function Ua(e) {
	return G(e, "a", Ba);
}
function Wa(e) {
	let t = U();
	if (k(e)) {
		let t = e.anchor, n = e.focus, r = t.getNode().getTopLevelElementOrThrow().getParentOrThrow();
		return t.set(r.getKey(), 0, "element"), n.set(r.getKey(), r.getChildrenSize(), "element"), rt(e), e;
	}
	{
		let e = t.select(0, t.getChildrenSize());
		return W(rt(e)), e;
	}
}
function Ga(e, t) {
	e.__lexicalClassNameCache === void 0 && (e.__lexicalClassNameCache = {});
	let n = e.__lexicalClassNameCache, r = n[t];
	if (r !== void 0) return r;
	let i = e[t];
	if (typeof i == "string") {
		let e = S(i);
		return n[t] = e, e;
	}
	return i;
}
function Ka(e, t, n, r, i) {
	if (n.size === 0) return;
	let a = r.__type, o = r.__key, s = t.get(a);
	s === void 0 && f(33, a);
	let c = s.klass, l = e.get(c);
	l === void 0 && (l = /* @__PURE__ */ new Map(), e.set(c, l));
	let u = l.get(o), d = u === "destroyed" && i === "created";
	(u === void 0 || d) && l.set(o, d ? "updated" : i);
}
function qa(e) {
	let t = e.getType(), n = gi();
	if (n._readOnly) {
		let e = Do(n).get(t);
		return e ? Array.from(e.values()) : [];
	}
	let r = n._nodeMap, i = [];
	for (let [, n] of r) n instanceof e && n.__type === t && n.isAttached() && i.push(n);
	return i;
}
function Ja(e, t, n) {
	let r = e.getParent(), i = n, a = e;
	return r !== null && (t && n === 0 ? (i = a.getIndexWithinParent(), a = r) : t || n !== a.getChildrenSize() || (i = a.getIndexWithinParent() + 1, a = r)), a.getChildAtIndex(t ? i - 1 : i);
}
function Ya(e, t) {
	let n = e.offset;
	if (e.type === "element") return Ja(e.getNode(), t, n);
	{
		let r = e.getNode();
		if (t && n === 0 || !t && n === r.getTextContentSize()) {
			let e = t ? r.getPreviousSibling() : r.getNextSibling();
			return e === null ? Ja(r.getParentOrThrow(), t, r.getIndexWithinParent() + +!t) : e;
		}
	}
	return null;
}
function Xa(e) {
	let t = q(e).event, n = t && t.inputType;
	return n === "insertFromPaste" || n === "insertFromPasteAsQuotation";
}
function K(e, t, n) {
	return function(e, t, n) {
		let r = Ma(e);
		for (let i = 4; i >= 0; i--) for (let a = 0; a < r.length; a++) {
			let o = r[a], s = o._commands.get(t);
			if (s !== void 0) {
				let t = s[i];
				if (t !== void 0) {
					let r = Array.from(t), i = r.length, a = !1;
					if (I(o, (() => {
						for (let t = 0; t < i; t++) if (r[t](n, e)) return void (a = !0);
					})), a) return a;
				}
			}
		}
		return !1;
	}(e, t, n);
}
function Za(e) {
	return !z(e) && !e.isLastChild() && !e.isInline();
}
function Qa(e, t) {
	let n = e._keyToDOMMap.get(t);
	return n === void 0 && f(75, t), n;
}
function $a(e) {
	let t = e.assignedSlot || e.parentElement;
	return bo(t) ? t.host : t;
}
function eo(e) {
	return ga(e) ? e : Y(e) ? e.ownerDocument : null;
}
function to(e) {
	return F()._updateTags.has(e);
}
function no(e) {
	P(), F()._updateTags.add(e);
}
function ro(e) {
	P(), F()._deferred.push(e);
}
function io(e, t) {
	let n = e.getParent();
	for (; n !== null;) {
		if (n.is(t)) return !0;
		n = n.getParent();
	}
	return !1;
}
function ao(e) {
	let t = eo(e);
	return t ? t.defaultView : null;
}
function q(e) {
	let t = e._window;
	return t === null && f(78), t;
}
function oo(e) {
	return L(e) && e.isInline() || R(e) && e.isInline();
}
function so(e) {
	let t = e.getParentOrThrow();
	for (; t !== null;) {
		if (J(t)) return t;
		t = t.getParentOrThrow();
	}
	return t;
}
function J(e) {
	return z(e) || L(e) && e.isShadowRoot();
}
function co(e) {
	let t = e.constructor.clone(e);
	return ba(t, null), t.afterCloneFrom(e), t;
}
function lo(e) {
	let t = F(), n = e.getType(), r = aa(t, n);
	r === void 0 && f(200, e.constructor.name, n);
	let { replace: i, replaceWithKlass: a } = r;
	if (i !== null) {
		let t = i(e), r = t.constructor;
		return a === null ? t instanceof e.constructor && r !== e.constructor || f(202, r.name, r.getType(), e.constructor.name, n) : t instanceof a || f(201, a.name, a.getType(), r.name, r.getType(), e.constructor.name, n), t.__key === e.__key && f(203, e.constructor.name, n, r.name, r.getType()), t;
	}
	return e;
}
function uo(e, t) {
	!z(e.getParent()) || L(t) || R(t) || f(99);
}
function fo(e) {
	let t = H(e);
	return t === null && f(63, e), t;
}
function po(e) {
	return (R(e) || L(e) && !e.canBeEmpty()) && !e.isInline();
}
function mo(e, t, n) {
	n.style.removeProperty("caret-color"), t._blockCursorElement = null;
	let r = e.parentElement;
	r !== null && r.removeChild(e);
}
function ho(e) {
	return p ? (e || window).getSelection() : null;
}
function go(e) {
	let t = ao(e);
	return t ? t.getSelection() : null;
}
function _o(e, t) {
	let n = e.getChildAtIndex(t);
	n ??= e, J(e) && f(102);
	let r = (e) => {
		let t = e.getParentOrThrow(), i = J(t), a = e !== n || i ? co(e) : e;
		if (i) return L(e) && L(a) || f(133), e.insertAfter(a), [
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
function vo(e) {
	return Y(e) && e.tagName === "A";
}
function Y(e) {
	return yo(e) && e.nodeType === ne;
}
function yo(e) {
	return typeof e == "object" && !!e && "nodeType" in e && typeof e.nodeType == "number";
}
function bo(e) {
	return yo(e) && e.nodeType === ae;
}
function xo(e) {
	let t = /* @__PURE__ */ new RegExp(/^(a|abbr|acronym|b|cite|code|del|em|i|ins|kbd|label|mark|output|q|ruby|s|samp|span|strong|sub|sup|time|u|tt|var|#text)$/, "i");
	return e.nodeName.match(t) !== null;
}
function So(e) {
	let t = /* @__PURE__ */ new RegExp(/^(address|article|aside|blockquote|canvas|dd|div|dl|dt|fieldset|figcaption|figure|footer|form|h1|h2|h3|h4|h5|h6|header|hr|li|main|nav|noscript|ol|p|pre|section|table|td|tfoot|ul|video)$/, "i");
	return e.nodeName.match(t) !== null;
}
function X(e) {
	if (R(e) && !e.isInline()) return !0;
	if (!L(e) || J(e)) return !1;
	let t = e.getFirstChild(), n = t === null || ur(t) || O(t) || t.isInline();
	return !e.isInline() && !1 !== e.canBeEmpty() && n;
}
function Co(e, t) {
	let n = e;
	for (; n !== null && n.getParent() !== null && !t(n);) n = n.getParentOrThrow();
	return t(n) ? n : null;
}
function wo() {
	return F();
}
var To = /* @__PURE__ */ new WeakMap(), Eo = /* @__PURE__ */ new Map();
function Do(e) {
	if (!e._readOnly && e.isEmpty()) return Eo;
	e._readOnly || f(192);
	let t = To.get(e);
	return t || (t = function(e) {
		let t = /* @__PURE__ */ new Map();
		for (let [n, r] of e._nodeMap) {
			let e = r.__type, i = t.get(e);
			i || (i = /* @__PURE__ */ new Map(), t.set(e, i)), i.set(n, r);
		}
		return t;
	}(e), To.set(e, t)), t;
}
function Oo(e) {
	let t = e.constructor.clone(e);
	return t.afterCloneFrom(e), t;
}
function ko(e, t) {
	let n = parseInt(e.style.paddingInlineStart, 10) || 0, r = Math.round(n / 40);
	t.setIndent(r);
}
function Ao(e) {
	e.__lexicalUnmanaged = !0;
}
function jo(e) {
	return !0 === e.__lexicalUnmanaged;
}
function Mo(e, t) {
	return function(e, t) {
		return Object.prototype.hasOwnProperty.call(e, t);
	}(e, t) && e[t] !== or[t];
}
function No(e) {
	let t = De in e.prototype ? e.prototype[De]() : void 0, n = function(e) {
		return e === Ni || e === ji || e === or;
	}(e), r = !n && Mo(e, "getType") ? e.getType() : void 0, i, a = r;
	if (t) {
		if (r) i = t[r];
		else for (let [e, n] of Object.entries(t)) a = e, i = n;
	}
	if (!n && a && (Mo(e, "getType") || (e.getType = () => a), Mo(e, "clone") || (e.clone = (t) => (ta(t), new e())), Mo(e, "importJSON") || (e.importJSON = i && i.$importJSON || ((t) => new e().updateFromJSON(t))), !Mo(e, "importDOM") && i)) {
		let { importDOM: t } = i;
		t && (e.importDOM = () => t);
	}
	return {
		ownNodeConfig: i,
		ownNodeType: a
	};
}
function Po(e) {
	let t = wo();
	return P(), new (t.resolveRegisteredNodeAfterReplacements(t.getRegisteredNode(e))).klass();
}
var Fo = {
	next: "previous",
	previous: "next"
}, Io = class {
	constructor(e) {
		this.origin = e;
	}
	[Symbol.iterator]() {
		return ss({
			hasNext: Go,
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
				} else t === null && f(263, Array.from(o).join(" "));
			} else i.insert(e);
			i = Q(e, this.direction);
		}
		for (let e of o.values()) e.remove();
		return this;
	}
}, Lo = class e extends Io {
	type = "child";
	getLatest() {
		let e = this.origin.getLatest();
		return e === this.origin ? this : Qo(e, this.direction);
	}
	getParentCaret(e = "root") {
		return Q(Bo(this.getParentAtCaret(), e), this.direction);
	}
	getFlipped() {
		let e = zo(this.direction);
		return Q(this.getNodeAtCaret(), e) || Qo(this.origin, e);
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
}, Ro = {
	root: z,
	shadowRoot: J
};
function zo(e) {
	return Fo[e];
}
function Bo(e, t = "root") {
	return Ro[t](e) ? null : e;
}
var Vo = class e extends Io {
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
		return L(this.origin) ? Qo(this.origin, this.direction) : null;
	}
	getParentCaret(e = "root") {
		return Q(Bo(this.getParentAtCaret(), e), this.direction);
	}
	getFlipped() {
		let e = zo(this.direction);
		return Q(this.getNodeAtCaret(), e) || Qo(this.origin.getParentOrThrow(), e);
	}
	isSamePointCaret(t) {
		return t instanceof e && this.direction === t.direction && this.origin.is(t.origin);
	}
	isSameNodeCaret(t) {
		return (t instanceof e || t instanceof Ho) && this.direction === t.direction && this.origin.is(t.origin);
	}
}, Ho = class e extends Io {
	type = "text";
	constructor(e, t) {
		super(e), this.offset = t;
	}
	getLatest() {
		let e = this.origin.getLatest();
		return e === this.origin ? this : Yo(e, this.direction, this.offset);
	}
	getParentAtCaret() {
		return this.origin.getParent();
	}
	getChildCaret() {
		return null;
	}
	getParentCaret(e = "root") {
		return Q(Bo(this.getParentAtCaret(), e), this.direction);
	}
	getFlipped() {
		return Yo(this.origin, zo(this.direction), this.offset);
	}
	isSamePointCaret(t) {
		return t instanceof e && this.direction === t.direction && this.origin.is(t.origin) && this.offset === t.offset;
	}
	isSameNodeCaret(t) {
		return (t instanceof Vo || t instanceof e) && this.direction === t.direction && this.origin.is(t.origin);
	}
	getSiblingCaret() {
		return Q(this.origin, this.direction);
	}
};
function Uo(e) {
	return e instanceof Ho;
}
function Wo(e) {
	return e instanceof Io;
}
function Go(e) {
	return e instanceof Vo;
}
function Z(e) {
	return e instanceof Lo;
}
var Ko = {
	next: class extends Ho {
		direction = "next";
		getNodeAtCaret() {
			return this.origin.getNextSibling();
		}
		insert(e) {
			return this.origin.insertAfter(e), this;
		}
	},
	previous: class extends Ho {
		direction = "previous";
		getNodeAtCaret() {
			return this.origin.getPreviousSibling();
		}
		insert(e) {
			return this.origin.insertBefore(e), this;
		}
	}
}, qo = {
	next: class extends Vo {
		direction = "next";
		getNodeAtCaret() {
			return this.origin.getNextSibling();
		}
		insert(e) {
			return this.origin.insertAfter(e), this;
		}
	},
	previous: class extends Vo {
		direction = "previous";
		getNodeAtCaret() {
			return this.origin.getPreviousSibling();
		}
		insert(e) {
			return this.origin.insertBefore(e), this;
		}
	}
}, Jo = {
	next: class extends Lo {
		direction = "next";
		getNodeAtCaret() {
			return this.origin.getFirstChild();
		}
		insert(e) {
			return this.origin.splice(0, 0, [e]), this;
		}
	},
	previous: class extends Lo {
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
	return e ? new qo[t](e) : null;
}
function Yo(e, t, n) {
	return e ? new Ko[t](e, Xo(e, n)) : null;
}
function Xo(e, t, n = "error") {
	let r = e.getTextContentSize(), i = t === "next" ? r : t === "previous" ? 0 : t;
	return (i < 0 || i > r) && (n !== "clamp" && function(e, ...t) {
		let n = new URL("https://lexical.dev/docs/error"), r = new URLSearchParams();
		r.append("code", e);
		for (let e of t) r.append("v", e);
		n.search = r.toString(), console.warn(`Minified Lexical warning #${e}; visit ${n.toString()} for the full message or use the non-minified dev environment for full errors and additional helpful warnings.`);
	}(284, String(t), String(r), e.getKey()), i = i < 0 ? 0 : r), i;
}
function Zo(e, t) {
	return new ns(e, t);
}
function Qo(e, t) {
	return L(e) ? new Jo[t](e) : null;
}
function $o(e) {
	return e && e.getChildCaret() || e;
}
function es(e) {
	return e && $o(e.getAdjacentCaret());
}
var ts = class e {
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
			return Uo(t) ? function(e, t) {
				let { direction: n, origin: r } = e;
				return Zo(e, Xo(r, t === "focus" ? zo(n) : n) - e.offset);
			}(t, e) : null;
		}, t = e("anchor"), n = e("focus");
		if (t && n) {
			let { caret: e } = t, { caret: r } = n;
			if (e.isSameNodeCaret(r)) return [Zo(e, r.offset - e.offset), null];
		}
		return [t, n];
	}
	iterNodeCarets(e = "root") {
		let t = Uo(this.anchor) ? this.anchor.getSiblingCaret() : this.anchor.getLatest(), n = this.focus.getLatest(), r = Uo(n), i = (t) => t.isSameNodeCaret(n) ? null : es(t) || t.getParentCaret(e);
		return ss({
			hasNext: (e) => e !== null && !(r && n.isSameNodeCaret(e)),
			initial: t.isSameNodeCaret(n) ? null : i(t),
			map: (e) => e,
			step: i
		});
	}
	[Symbol.iterator]() {
		return this.iterNodeCarets("root");
	}
}, ns = class {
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
		return Yo(e.setTextContent(i.slice(0, n) + i.slice(r)), t, n);
	}
};
function rs(e) {
	return e instanceof ns;
}
function is(e) {
	return os(e, Q(U(), e.direction));
}
function as(e) {
	return os(e, e);
}
function os(e, t) {
	return e.direction !== t.direction && f(265), new ts(e, t, e.direction);
}
function ss(e) {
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
function cs(e, t) {
	let n = fs(e.origin, t.origin);
	switch (n === null && f(275, e.origin.getKey(), t.origin.getKey()), n.type) {
		case "same": {
			let n = e.type === "text", r = t.type === "text";
			return n && r ? function(e, t) {
				return Math.sign(e - t);
			}(e.offset, t.offset) : e.type === t.type ? 0 : n ? -1 : r ? 1 : e.type === "child" ? -1 : 1;
		}
		case "ancestor": return e.type === "child" ? -1 : 1;
		case "descendant": return t.type === "child" ? 1 : -1;
		case "branch": return ls(n);
	}
}
function ls(e) {
	let { a: t, b: n } = e, r = t.__key, i = n.__key, a = t, o = n;
	for (; a && o; a = a.getNextSibling(), o = o.getNextSibling()) {
		if (a.__key === i) return -1;
		if (o.__key === r) return 1;
	}
	return a === null ? 1 : -1;
}
function us(e, t) {
	return t.is(e);
}
function ds(e) {
	return L(e) ? [e.getLatest(), null] : [e.getParent(), e.getLatest()];
}
function fs(e, t) {
	if (e.is(t)) return {
		commonAncestor: e,
		type: "same"
	};
	let n = /* @__PURE__ */ new Map();
	for (let [t, r] = ds(e); t; r = t, t = t.getParent()) n.set(t, r);
	for (let [r, i] = ds(t); r; i = r, r = r.getParent()) {
		let a = n.get(r);
		if (a !== void 0) return a === null ? (us(e, r) || f(276), {
			commonAncestor: r,
			type: "ancestor"
		}) : i === null ? (us(t, r) || f(277), {
			commonAncestor: r,
			type: "descendant"
		}) : ((L(a) || us(e, a)) && (L(i) || us(t, i)) && r.is(a.getParent()) && r.is(i.getParent()) || f(278), {
			a,
			b: i,
			commonAncestor: r,
			type: "branch"
		});
	}
	return null;
}
function ps(e, t) {
	let { type: n, key: r, offset: i } = e, a = fo(e.key);
	return n === "text" ? (O(a) || f(266, a.getType(), r), Yo(a, t, i)) : (L(a) || f(267, a.getType(), r), Ts(a, e.offset, t));
}
function ms(e, t) {
	let { origin: n, direction: r } = t, i = r === "next";
	Uo(t) ? e.set(n.getKey(), t.offset, "text") : Go(t) ? O(n) ? e.set(n.getKey(), Xo(n, r), "text") : e.set(n.getParentOrThrow().getKey(), n.getIndexWithinParent() + +!!i, "element") : (Z(t) && L(n) || f(268), e.set(n.getKey(), i ? 0 : n.getChildrenSize(), "element"));
}
function hs(e) {
	let t = A(), n = k(t) ? t : Yr();
	return gs(n, e), W(n), n;
}
function gs(e, t) {
	ms(e.anchor, t.anchor), ms(e.focus, t.focus);
}
function _s(e) {
	let { anchor: t, focus: n } = e, r = ps(t, "next"), i = ps(n, "next"), a = cs(r, i) <= 0 ? "next" : "previous";
	return os(Cs(r, a), Cs(i, a));
}
function vs(e) {
	let { direction: t, origin: n } = e, r = Q(n, zo(t)).getNodeAtCaret();
	return r ? Q(r, t) : Qo(n.getParentOrThrow(), t);
}
function ys(e, t = "root") {
	let n = [e];
	for (let r = Z(e) ? e.getParentCaret(t) : e.getSiblingCaret(); r !== null; r = r.getParentCaret(t)) n.push(vs(r));
	return n;
}
function bs(e) {
	return !!e && e.origin.isAttached();
}
function xs(e, t = "removeEmptySlices") {
	if (e.isCollapsed()) return e;
	let n = "root", r = "next", i = t, a = ws(e, r), o = ys(a.anchor, n), s = ys(a.focus.getFlipped(), n), c = /* @__PURE__ */ new Set(), l = [];
	for (let e of a.iterNodeCarets(n)) if (Z(e)) c.add(e.origin.getKey());
	else if (Go(e)) {
		let { origin: t } = e;
		L(t) && !c.has(t.getKey()) || l.push(t);
	}
	for (let e of l) e.remove();
	for (let e of a.getTextSlices()) {
		if (!e) continue;
		let { origin: t } = e.caret, n = t.getTextContentSize(), a = vs(Q(t, r)), c = t.getMode();
		if (Math.abs(e.distance) === n && i === "removeEmptySlices" || c === "token" && e.distance !== 0) a.remove();
		else if (e.distance !== 0) {
			i = "removeEmptySlices";
			let t = e.removeTextSlice(), n = e.caret.origin;
			if (c === "segmented") {
				let e = t.origin, n = D(e.getTextContent()).setStyle(e.getStyle()).setFormat(e.getFormat());
				a.replaceOrInsert(n), t = Yo(n, r, t.offset);
			}
			n.is(o[0].origin) && (o[0] = t), n.is(s[0].origin) && (s[0] = t.getFlipped());
		}
	}
	let u, d;
	for (let e of o) if (bs(e)) {
		u = $(e);
		break;
	}
	for (let e of s) if (bs(e)) {
		d = $(e);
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
				if (J(i)) return;
				!n && t(i) && (n = i);
			}
			return n;
		}, u = l(a, X), d = u && l(o, ((e) => n.has(e.getKey()) && X(e)));
		return u && d ? [u, d] : null;
	}(u, d, c);
	if (p) {
		let [e, t] = p;
		Qo(e, "previous").splice(0, t.getChildren()), t.remove();
	}
	let m = [
		u,
		d,
		...o,
		...s
	].find(bs);
	if (m) return as(Cs($(m), e.direction));
	f(269, JSON.stringify(o.map(((e) => e.origin.__key))));
}
function $(e) {
	let t = function(e) {
		let t = e;
		for (; Z(t);) {
			let e = es(t);
			if (!Z(e)) break;
			t = e;
		}
		return t;
	}(e.getLatest()), { direction: n } = t;
	if (O(t.origin)) return Uo(t) ? t : Yo(t.origin, n, n);
	let r = t.getAdjacentCaret();
	return Go(r) && O(r.origin) ? Yo(r.origin, n, zo(n)) : t;
}
function Ss(e) {
	return Uo(e) && e.offset !== Xo(e.origin, e.direction);
}
function Cs(e, t) {
	return e.direction === t ? e : e.getFlipped();
}
function ws(e, t) {
	return e.direction === t ? e : os(Cs(e.focus, t), Cs(e.anchor, t));
}
function Ts(e, t, n) {
	let r = Qo(e, "next");
	for (let e = 0; e < t; e++) {
		let e = r.getAdjacentCaret();
		if (e === null) break;
		r = e;
	}
	return Cs(r, n);
}
function Es(e, t = "root") {
	let n = 0, r = e, i = es(r);
	for (; i === null;) {
		if (n--, i = r.getParentCaret(t), !i) return null;
		r = i, i = es(r);
	}
	return i && [i, n];
}
function Ds(e) {
	let { origin: t, offset: n, direction: r } = e;
	if (n === Xo(t, r)) return e.getSiblingCaret();
	if (n === Xo(t, zo(r))) return vs(e.getSiblingCaret());
	let [i] = t.splitText(n);
	return O(i) || f(281), Cs(Q(i, "next"), r);
}
function Os(e, t) {
	return !0;
}
function ks(e, { $copyElementNode: t = co, $splitTextPointCaretNext: n = Ds, rootMode: r = "shadowRoot", $shouldSplit: i = Os } = {}) {
	if (Uo(e)) return n(e);
	let a = e.getParentCaret(r);
	if (a) {
		let { origin: n } = a;
		if (Z(e) && (!n.canBeEmpty() || !i(n, "first"))) return vs(a);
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
var As = typeof window < "u" && window.document !== void 0 && window.document.createElement !== void 0 ? s.useLayoutEffect : s.useEffect;
function js(e) {
	return {
		initialValueFn: () => e.isEditable(),
		subscribe: (t) => e.registerEditableListener(t)
	};
}
function Ms() {
	return function(e) {
		let [t] = u(), n = (0, s.useMemo)((() => e(t)), [t, e]), [r, i] = (0, s.useState)((() => n.initialValueFn())), a = (0, s.useRef)(r);
		return As((() => {
			let { initialValueFn: e, subscribe: t } = n, r = e();
			return a.current !== r && (a.current = r, i(r)), t(((e) => {
				a.current = e, i(e);
			}));
		}), [n, e]), r;
	}(js);
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/text/0.35.0/4794399b98f2048b2d2d4998efc69b3d4fe404b5a2b66271a324f512817cd3c0/node_modules/@lexical/text/LexicalText.prod.mjs
var Ns = /* @__PURE__ */ e(r(), 1);
function Ps() {
	return U().getTextContent();
}
function Fs(e, t = !0) {
	if (e) return !1;
	let n = Ps();
	return t && (n = n.trim()), n === "";
}
function Is(e) {
	if (!Fs(e, !1)) return !1;
	let t = U().getChildren(), n = t.length;
	if (n > 1) return !1;
	for (let e = 0; e < n; e++) {
		let n = t[e];
		if (R(n)) return !1;
		if (L(n)) {
			if (!Xi(n) || n.__indent !== 0) return !1;
			let t = n.getChildren(), r = t.length;
			for (let n = 0; n < r; n++) {
				let n = t[e];
				if (!O(n)) return !1;
			}
		}
	}
	return !0;
}
function Ls(e) {
	return () => Is(e);
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/selection/0.35.0/ff558ed86062196423283cb31e0f3c76dad90aa8a73c8162a63a0351f3911343/node_modules/@lexical/selection/LexicalSelection.prod.mjs
function Rs(e, ...t) {
	let n = new URL("https://lexical.dev/docs/error"), r = new URLSearchParams();
	r.append("code", e);
	for (let e of t) r.append("v", e);
	throw n.search = r.toString(), Error(`Minified Lexical error #${e}; visit ${n.toString()} for the full message or use the non-minified dev environment for full errors and additional helpful warnings.`);
}
var zs = /* @__PURE__ */ new Map();
function Bs(e) {
	let t = {};
	if (!e) return t;
	let n = e.split(";");
	for (let e of n) if (e !== "") {
		let [n, r] = e.split(/:([^]+)/);
		n && r && (t[n.trim()] = r.trim());
	}
	return t;
}
function Vs(e) {
	let t = zs.get(e);
	return t === void 0 && (t = Bs(e), zs.set(e, t)), t;
}
function Hs(e) {
	let t = wo().getElementByKey(e.getKey());
	if (t === null) return null;
	let n = t.ownerDocument.defaultView;
	return n === null ? null : n.getComputedStyle(t);
}
function Us(e) {
	return Hs(z(e) ? e : e.getParentOrThrow());
}
function Ws(e) {
	let t = Us(e);
	return t !== null && t.direction === "rtl";
}
function Gs(e, t) {
	let n = e.getStartEndPoints();
	if (t.isSelected(e) && !ma(t) && n !== null) {
		let [r, i] = n, a = e.isBackward(), o = r.getNode(), s = i.getNode(), c = t.is(o), l = t.is(s);
		if (c || l) {
			let [n, r] = zr(e), i = o.is(s), c = t.is(a ? s : o), l = t.is(a ? o : s), u, d = 0;
			i ? (d = n > r ? r : n, u = n > r ? n : r) : c ? (d = a ? r : n, u = void 0) : l && (d = 0, u = a ? n : r), t.__text = t.__text.slice(d, u);
		}
	}
	return t;
}
function Ks(e) {
	if (e.type === "text") return e.offset === e.getNode().getTextContentSize();
	let t = e.getNode();
	return L(t) || Rs(177), e.offset === t.getChildrenSize();
}
function qs(e, t, n) {
	let r = t.getNode(), i = n;
	if (L(r)) {
		let e = r.getDescendantByIndex(t.offset);
		e !== null && (r = e);
	}
	for (; i > 0 && r !== null;) {
		if (L(r)) {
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
		o === "" && L(r) && !r.isInline() && (o = "\n\n");
		let s = o.length;
		if (!O(r) || i >= s) {
			let e = r.getParent();
			r.remove(), e == null || e.getChildrenSize() !== 0 || z(e) || e.remove(), i -= s + a, r = n;
		} else {
			let n = r.getKey(), a = e.getEditorState().read((() => {
				let e = H(n);
				return O(e) && e.isSimpleText() ? e.getTextContent() : null;
			})), c = s - i, l = o.slice(0, c);
			if (a !== null && a !== o) {
				let e = $r(), t = r;
				if (r.isSimpleText()) r.setTextContent(a);
				else {
					let e = D(a);
					r.replace(e), t = e;
				}
				if (k(e) && e.isCollapsed()) {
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
				let e = D(l);
				r.replace(e);
			}
			i = 0;
		}
	}
}
function Js(e) {
	let t = e.getStyle(), n = Bs(t);
	zs.set(t, n);
}
function Ys(e, t) {
	let n = e.getFormatType(), r = e.getIndent();
	n !== t.getFormatType() && t.setFormat(n), r !== t.getIndent() && t.setIndent(r);
}
function Xs(e, t, n = Ys) {
	if (e === null) return;
	let r = e.getStartEndPoints(), i = /* @__PURE__ */ new Map(), a = null;
	if (r) {
		let [e, t] = r;
		a = Yr(), a.anchor.set(e.key, e.offset, e.type), a.focus.set(t.key, t.offset, t.type);
		let n = rc(e.getNode(), X), o = rc(t.getNode(), X);
		L(n) && i.set(n.getKey(), n), L(o) && i.set(o.getKey(), o);
	}
	for (let t of e.getNodes()) if (L(t) && X(t)) i.set(t.getKey(), t);
	else if (r === null) {
		let e = rc(t, X);
		L(e) && i.set(e.getKey(), e);
	}
	for (let [e, r] of i) {
		let i = t();
		n(r, i), r.replace(i, !0), a && (e === a.anchor.key && a.anchor.set(i.getKey(), a.anchor.offset, a.anchor.type), e === a.focus.key && a.focus.set(i.getKey(), a.focus.offset, a.focus.type));
	}
	a && e.is(A()) && W(a);
}
function Zs(e) {
	let t = Qs(e);
	return t !== null && t.writingMode === "vertical-rl";
}
function Qs(e) {
	let t = e.anchor.getNode();
	return L(t) ? Hs(t) : Us(t);
}
function $s(e, t) {
	let n = Zs(e) ? !t : t;
	tc(e) && (n = !n);
	let r = ps(e.focus, n ? "previous" : "next");
	if (Ss(r)) return !1;
	for (let e of is(r)) {
		if (Z(e)) return !e.origin.isInline();
		if (!L(e.origin)) {
			if (R(e.origin)) return !0;
			break;
		}
	}
	return !1;
}
function ec(e, t, n, r) {
	e.modify(t ? "extend" : "move", n, r);
}
function tc(e) {
	let t = Qs(e);
	return t !== null && t.direction === "rtl";
}
function nc(e, t, n) {
	let r = tc(e), i;
	i = Zs(e) || r ? !n : n, ec(e, t, i, "character");
}
function rc(e, t) {
	let n = e;
	for (; n !== null && n.getParent() !== null && !t(n);) n = n.getParentOrThrow();
	return t(n) ? n : null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/utils/0.35.0/11f7d3170baec02aaa3069a11c7cf8d16c34bc203b1f1061308332f802b8ea40/node_modules/@lexical/utils/LexicalUtils.prod.mjs
function ic(e, ...t) {
	let n = new URL("https://lexical.dev/docs/error"), r = new URLSearchParams();
	r.append("code", e);
	for (let e of t) r.append("v", e);
	throw n.search = r.toString(), Error(`Minified Lexical error #${e}; visit ${n.toString()} for the full message or use the non-minified dev environment for full errors and additional helpful warnings.`);
}
var ac = typeof window < "u" && window.document !== void 0 && window.document.createElement !== void 0, oc = ac && "documentMode" in document ? document.documentMode : null;
ac && /Mac|iPod|iPhone|iPad/.test(navigator.platform);
var sc = ac && /^(?!.*Seamonkey)(?=.*Firefox).*/i.test(navigator.userAgent);
ac && "InputEvent" in window && !oc && "getTargetRanges" in new window.InputEvent("input"), ac && /Version\/[\d.]+.*Safari/.test(navigator.userAgent), ac && /iPad|iPhone|iPod/.test(navigator.userAgent) && window.MSStream, ac && /Android/.test(navigator.userAgent), ac && /^(?=.*Chrome).*/i.test(navigator.userAgent), ac && /AppleWebKit\/[\d.]+/.test(navigator.userAgent);
function cc(...e) {
	let t = [];
	for (let n of e) if (n && typeof n == "string") for (let [e] of n.matchAll(/\S+/g)) t.push(e);
	return t;
}
function lc(...e) {
	return () => {
		for (let t = e.length - 1; t >= 0; t--) e[t]();
		e.length = 0;
	};
}
var uc = ac, dc = sc;
function fc(e, ...t) {
	let n = cc(...t);
	n.length > 0 && e.classList.add(...n);
}
function pc(e, ...t) {
	let n = cc(...t);
	n.length > 0 && e.classList.remove(...n);
}
function mc(e) {
	return e ? e.getAdjacentCaret() : null;
}
function hc(e, t) {
	let n = e;
	for (; n != null;) {
		if (n instanceof t) return n;
		n = n.getParent();
	}
	return null;
}
function gc(e) {
	let t = _c(e, ((e) => L(e) && !e.isInline()));
	return L(t) || ic(4, e.__key), t;
}
var _c = (e, t) => {
	let n = e;
	for (; n !== U() && n != null;) {
		if (t(n)) return n;
		n = n.getParent();
	}
	return null;
};
function vc(e, t) {
	let n = /* @__PURE__ */ new Map(), r = e._pendingEditorState;
	for (let [e, r] of t._nodeMap) n.set(e, Oo(r));
	r && (r._nodeMap = n), e._dirtyType = 2;
	let i = t._selection;
	W(i === null ? null : i.clone());
}
function yc(e) {
	let t = A() || $r(), n;
	if (k(t)) n = ps(t.focus, "next");
	else {
		if (t != null) {
			let e = t.getNodes(), r = e[e.length - 1];
			r && (n = Q(r, "next"));
		}
		n ||= Qo(U(), "previous").getFlipped().insert(B());
	}
	let r = bc(e, n), i = es(r);
	return hs(as(Z(i) ? $(i) : r)), e.getLatest();
}
function bc(e, t, n) {
	let r = Cs(t, "next");
	for (let e = r; e; e = ks(e, n)) r = e;
	return Uo(r) && ic(283), r.insert(e.isInline() ? B().append(e) : e), Cs(Q(e.getLatest(), "next"), t.direction);
}
function xc(e, t) {
	let n = t();
	return e.replace(n), n.append(e), n;
}
function Sc(e, t) {
	return e !== null && Object.getPrototypeOf(e).constructor.name === t.name;
}
function Cc(e, t) {
	let n = [];
	for (let r = 0; r < e.length; r++) {
		let i = t(e[r]);
		i !== null && n.push(i);
	}
	return n;
}
var wc = !(dc || !uc) && void 0;
function Tc(e) {
	let t = 1;
	if (function() {
		if (wc === void 0) {
			let e = document.createElement("div");
			e.style.cssText = "position: absolute; opacity: 0; width: 100px; left: -1000px;", document.body.appendChild(e);
			let t = e.getBoundingClientRect();
			e.style.setProperty("zoom", "2"), wc = e.getBoundingClientRect().width === t.width, document.body.removeChild(e);
		}
		return wc;
	}()) for (; e;) t *= Number(window.getComputedStyle(e).getPropertyValue("zoom")), e = e.parentElement;
	return t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/dragon/0.35.0/0e7233b4751a9f1d499e386ef0d1c40bc41f5ec1b215a445a25648b6d26ca49c/node_modules/@lexical/dragon/LexicalDragon.prod.mjs
function Ec(e) {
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
							let e = A();
							if (k(e)) {
								let t = e.anchor, c = t.getNode(), l = 0, u = 0;
								if (O(c) && r >= 0 && i >= 0 && (l = r, u = r + i, e.setTextNodeRange(c, l, c, u)), l === u && a === "" || (e.insertRawText(a), c = t.getNode()), O(c)) {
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
function Dc(e, t) {
	let n = t.body ? t.body.childNodes : [], r = [], i = [];
	for (let t = 0; t < n.length; t++) {
		let a = n[t];
		if (!Ac.has(a.nodeName)) {
			let t = jc(a, e, i, !1);
			t !== null && (r = r.concat(t));
		}
	}
	return function(e) {
		for (let t of e) t.getNextSibling() instanceof qi && t.insertAfter(lr());
		for (let t of e) {
			let e = t.getChildren();
			for (let n of e) t.insertBefore(n);
			t.remove();
		}
	}(i), r;
}
function Oc(e, t) {
	if (typeof document > "u" || typeof window > "u" && global.window === void 0) throw Error("To use $generateHtmlFromNodes in headless mode please initialize a headless browser implementation such as JSDom before calling this function.");
	let n = document.createElement("div"), r = U().getChildren();
	for (let i = 0; i < r.length; i++) kc(e, r[i], n, t);
	return n.innerHTML;
}
function kc(e, t, n, r = null) {
	let i = r === null || t.isSelected(r), a = L(t) && t.excludeFromCopy("html"), o = t;
	if (r !== null) {
		let e = Oo(t);
		e = O(e) && r !== null ? Gs(r, e) : e, o = e;
	}
	let s = L(o) ? o.getChildren() : [], c = aa(e, o.getType()), l;
	l = c && c.exportDOM !== void 0 ? c.exportDOM(e, o) : o.exportDOM(e);
	let { element: u, after: d } = l;
	if (!u) return !1;
	let f = document.createDocumentFragment();
	for (let n = 0; n < s.length; n++) {
		let a = s[n], o = kc(e, a, f, r);
		!i && L(t) && o && t.extractWithChild(a, r, "html") && (i = !0);
	}
	if (i && !a) {
		if ((Y(u) || bo(u)) && u.append(f), n.append(u), d) {
			let e = d.call(o, u);
			e && (bo(u) ? u.replaceChildren(e) : u.replaceWith(e));
		}
	} else n.append(f);
	return i;
}
var Ac = /* @__PURE__ */ new Set(["STYLE", "SCRIPT"]);
function jc(e, t, n, r, i = /* @__PURE__ */ new Map(), a) {
	let o = [];
	if (Ac.has(e.nodeName)) return o;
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
	let d = e.childNodes, f = [], p = (s == null || !J(s)) && (s != null && qr(s) || r);
	for (let e = 0; e < d.length; e++) f.push(...jc(d[e], t, n, p, new Map(i), s));
	return u != null && (f = u(f)), So(e) && (f = Mc(e, f, p ? () => {
		let e = new qi();
		return n.push(e), e;
	} : B)), s == null ? f.length > 0 ? o = o.concat(f) : So(e) && function(e) {
		return e.nextSibling == null || e.previousSibling == null ? !1 : xo(e.nextSibling) && xo(e.previousSibling);
	}(e) && (o = o.concat(lr())) : L(s) && s.append(...f), o;
}
function Mc(e, t, n) {
	let r = e.style.textAlign, i = [], a = [];
	for (let e = 0; e < t.length; e++) {
		let o = t[e];
		if (qr(o)) r && !o.getFormat() && o.setFormat(r), i.push(o);
		else if (a.push(o), e === t.length - 1 || e < t.length - 1 && qr(t[e + 1])) {
			let e = n();
			e.setFormat(r), e.append(...a), i.push(e), a = [];
		}
	}
	return i;
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/clipboard/0.35.0/f2fc40441badd66acd2fc55370d9691c77695fb5253696c91db2c6a7d5dbd774/node_modules/@lexical/clipboard/LexicalClipboard.prod.mjs
function Nc(e, ...t) {
	let n = new URL("https://lexical.dev/docs/error"), r = new URLSearchParams();
	r.append("code", e);
	for (let e of t) r.append("v", e);
	throw n.search = r.toString(), Error(`Minified Lexical error #${e}; visit ${n.toString()} for the full message or use the non-minified dev environment for full errors and additional helpful warnings.`);
}
function Pc(e, t = A()) {
	return t ?? Nc(166), k(t) && t.isCollapsed() || t.getNodes().length === 0 ? "" : Oc(e, t);
}
function Fc(e, t = A()) {
	return t ?? Nc(166), k(t) && t.isCollapsed() || t.getNodes().length === 0 ? null : JSON.stringify(Bc(e, t));
}
function Ic(e, t) {
	let n = e.getData("text/plain") || e.getData("text/uri-list");
	n != null && t.insertRawText(n);
}
function Lc(e, t, n) {
	let r = e.getData("application/x-lexical-editor");
	if (r) try {
		let e = JSON.parse(r);
		if (e.namespace === n._config.namespace && Array.isArray(e.nodes)) return Rc(n, Vc(e.nodes), t);
	} catch {}
	let i = e.getData("text/html"), a = e.getData("text/plain");
	if (i && a !== i) try {
		return Rc(n, Dc(n, new DOMParser().parseFromString(function(e) {
			return window.trustedTypes && window.trustedTypes.createPolicy ? window.trustedTypes.createPolicy("lexical", { createHTML: (e) => e }).createHTML(e) : e;
		}(i), "text/html")), t);
	} catch {}
	let o = a || e.getData("text/uri-list");
	if (o != null) {
		if (k(t)) {
			let e = o.split(/(\r?\n|\t)/);
			e[e.length - 1] === "" && e.pop();
			for (let t = 0; t < e.length; t++) {
				let n = A();
				if (k(n)) {
					let r = e[t];
					r === "\n" || r === "\r\n" ? n.insertParagraph() : r === "	" ? n.insertNodes([kr()]) : n.insertText(r);
				}
			}
		} else t.insertRawText(o);
	}
}
function Rc(e, t, n) {
	e.dispatchCommand(Rt, {
		nodes: t,
		selection: n
	}) || (n.insertNodes(t), function(e) {
		if (k(e) && e.isCollapsed()) {
			let t = e.anchor, n = null, r = ps(t, "previous");
			if (r) {
				if (Uo(r)) n = r.origin;
				else {
					let e = os(r, Qo(U(), "next").getFlipped());
					for (let t of e) {
						if (O(t.origin)) {
							n = t.origin;
							break;
						}
						if (L(t.origin) && !t.origin.isInline()) break;
					}
				}
			}
			if (n && O(n)) {
				let t = n.getFormat(), r = n.getStyle();
				e.format === t && e.style === r || (e.format = t, e.style = r, e.dirty = !0);
			}
		}
	}(n));
}
function zc(e, t, n, r = []) {
	let i = t === null || n.isSelected(t), a = L(n) && n.excludeFromCopy("html"), o = n;
	if (t !== null) {
		let e = Oo(n);
		e = O(e) && t !== null ? Gs(t, e) : e, o = e;
	}
	let s = L(o) ? o.getChildren() : [], c = function(e) {
		let t = e.exportJSON(), n = e.constructor;
		if (t.type !== n.getType() && Nc(58, n.name), L(e)) {
			let e = t.children;
			Array.isArray(e) || Nc(59, n.name);
		}
		return t;
	}(o);
	if (O(o)) {
		let e = o.__text;
		e.length > 0 ? c.text = e : i = !1;
	}
	for (let r = 0; r < s.length; r++) {
		let a = s[r], o = zc(e, t, a, c.children);
		!i && L(n) && o && n.extractWithChild(a, t, "clone") && (i = !0);
	}
	if (i && !a) r.push(c);
	else if (Array.isArray(c.children)) for (let e = 0; e < c.children.length; e++) {
		let t = c.children[e];
		r.push(t);
	}
	return i;
}
function Bc(e, t) {
	let n = [], r = U().getChildren();
	for (let i = 0; i < r.length; i++) zc(e, t, r[i], n);
	return {
		namespace: e._config.namespace,
		nodes: n
	};
}
function Vc(e) {
	let t = [];
	for (let n = 0; n < e.length; n++) {
		let r = e[n], i = Si(r);
		O(i) && Js(i), t.push(i);
	}
	return t;
}
var Hc = null;
async function Uc(e, t, n) {
	if (Hc !== null) return !1;
	if (t !== null) return new Promise(((r, i) => {
		e.update((() => {
			r(Wc(e, t, n));
		}));
	}));
	let r = e.getRootElement(), i = e._window || window, a = window.document, o = ho(i);
	if (r === null || o === null) return !1;
	let s = a.createElement("span");
	s.style.cssText = "position: fixed; top: -1000px;", s.append(a.createTextNode("#")), r.append(s);
	let c = new Range();
	return c.setStart(s, 0), c.setEnd(s, 1), o.removeAllRanges(), o.addRange(c), new Promise(((t, r) => {
		let i = e.registerCommand(yn, ((r) => (Sc(r, ClipboardEvent) && (i(), Hc !== null && (window.clearTimeout(Hc), Hc = null), t(Wc(e, r, n))), !0)), 4);
		Hc = window.setTimeout((() => {
			i(), Hc = null, t(!1);
		}), 50), a.execCommand("copy"), s.remove();
	}));
}
function Wc(e, t, n) {
	if (n === void 0) {
		let t = ho(e._window);
		if (!t) return !1;
		let r = t.anchorNode, i = t.focusNode;
		if (r !== null && i !== null && !la(e, r, i)) return !1;
		let a = A();
		if (a === null) return !1;
		n = Kc(a);
	}
	t.preventDefault();
	let r = t.clipboardData;
	return r !== null && (qc(r, n), !0);
}
var Gc = [["text/html", Pc], ["application/x-lexical-editor", Fc]];
function Kc(e = A()) {
	let t = { "text/plain": e ? e.getTextContent() : "" };
	if (e) {
		let n = wo();
		for (let [r, i] of Gc) {
			let a = i(n, e);
			a !== null && (t[r] = a);
		}
	}
	return t;
}
function qc(e, t) {
	for (let n in t) {
		let r = t[n];
		r !== void 0 && e.setData(n, r);
	}
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/react/0.35.0/d1f3909afeeb0e6f4e6b64f79ec8f16a14101737907db044f1316be2259638d7/node_modules/@lexical/react/LexicalContentEditable.prod.mjs
var Jc = typeof window < "u" && window.document !== void 0 && window.document.createElement !== void 0 ? s.useLayoutEffect : s.useEffect;
function Yc({ editor: e, ariaActiveDescendant: t, ariaAutoComplete: n, ariaControls: r, ariaDescribedBy: i, ariaErrorMessage: a, ariaExpanded: o, ariaInvalid: c, ariaLabel: l, ariaLabelledBy: u, ariaMultiline: d, ariaOwns: f, ariaRequired: p, autoCapitalize: m, className: h, id: g, role: _ = "textbox", spellCheck: v = !0, style: y, tabIndex: b, "data-testid": x, ...ee }, te) {
	let [S, ne] = (0, s.useState)(e.isEditable()), re = (0, s.useCallback)(((t) => {
		t && t.ownerDocument && t.ownerDocument.defaultView ? e.setRootElement(t) : e.setRootElement(null);
	}), [e]), ie = (0, s.useMemo)((() => function(...e) {
		return (t) => {
			e.forEach(((e) => {
				typeof e == "function" ? e(t) : e != null && (e.current = t);
			}));
		};
	}(te, re)), [re, te]);
	return Jc((() => (ne(e.isEditable()), e.registerEditableListener(((e) => {
		ne(e);
	})))), [e]), (0, Ns.jsx)("div", {
		"aria-activedescendant": S ? t : void 0,
		"aria-autocomplete": S ? n : "none",
		"aria-controls": S ? r : void 0,
		"aria-describedby": i,
		...a == null ? {} : { "aria-errormessage": a },
		"aria-expanded": S && _ === "combobox" ? !!o : void 0,
		...c == null ? {} : { "aria-invalid": c },
		"aria-label": l,
		"aria-labelledby": u,
		"aria-multiline": d,
		"aria-owns": S ? f : void 0,
		"aria-readonly": !S || void 0,
		"aria-required": p,
		autoCapitalize: m,
		className: h,
		contentEditable: S,
		"data-testid": x,
		id: g,
		ref: ie,
		role: _,
		spellCheck: v,
		style: y,
		tabIndex: b,
		...ee
	});
}
var Xc = (0, s.forwardRef)(Yc);
function Zc(e) {
	return e.getEditorState().read(Ls(e.isComposing()));
}
var Qc = (0, s.forwardRef)($c);
function $c(e, t) {
	let { placeholder: n, ...r } = e, [i] = u();
	return (0, Ns.jsxs)(Ns.Fragment, { children: [(0, Ns.jsx)(Xc, {
		editor: i,
		...r,
		ref: t
	}), n != null && (0, Ns.jsx)(el, {
		editor: i,
		content: n
	})] });
}
function el({ content: e, editor: t }) {
	let n = function(e) {
		let [t, n] = (0, s.useState)((() => Zc(e)));
		return Jc((() => {
			function t() {
				let t = Zc(e);
				n(t);
			}
			return t(), lc(e.registerUpdateListener((() => {
				t();
			})), e.registerEditableListener((() => {
				t();
			})));
		}), [e]), t;
	}(t), [r, i] = (0, s.useState)(t.isEditable());
	if ((0, s.useLayoutEffect)((() => (i(t.isEditable()), t.registerEditableListener(((e) => {
		i(e);
	})))), [t]), !n) return null;
	let a = null;
	return typeof e == "function" ? a = e(r) : e !== null && (a = e), a === null ? null : (0, Ns.jsx)("div", {
		"aria-hidden": !0,
		children: a
	});
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/history/0.35.0/913c974db7ddaec686352fefdbaf6f53e63c594fc561414a070513565761fd2b/node_modules/@lexical/history/LexicalHistory.prod.mjs
var tl = 0, nl = 1, rl = 2, il = 0, al = 1, ol = 2, sl = 3, cl = 4;
function ll(e, t, n, r, i) {
	if (e === null || n.size === 0 && r.size === 0 && !i) return il;
	let a = t._selection, o = e._selection;
	if (i) return al;
	if (!(k(a) && k(o) && o.isCollapsed() && a.isCollapsed())) return il;
	let s = function(e, t, n) {
		let r = e._nodeMap, i = [];
		for (let e of t) {
			let t = r.get(e);
			t !== void 0 && i.push(t);
		}
		for (let [e, t] of n) {
			if (!t) continue;
			let n = r.get(e);
			n === void 0 || z(n) || i.push(n);
		}
		return i;
	}(t, n, r);
	if (s.length === 0) return il;
	if (s.length > 1) {
		let n = t._nodeMap, r = n.get(a.anchor.key), i = n.get(o.anchor.key);
		return r && i && !e._nodeMap.has(r.__key) && O(r) && r.__text.length === 1 && a.anchor.offset === 1 ? ol : il;
	}
	let c = s[0], l = e._nodeMap.get(c.__key);
	if (!O(l) || !O(c) || l.__mode !== c.__mode) return il;
	let u = l.__text, d = c.__text;
	if (u === d) return il;
	let f = a.anchor, p = o.anchor;
	if (f.key !== p.key || f.type !== "text") return il;
	let m = f.offset, h = p.offset, g = d.length - u.length;
	return g === 1 && h === m - 1 ? ol : g === -1 && h === m + 1 ? sl : g === -1 && h === m ? cl : il;
}
function ul(e, t) {
	let n = Date.now(), r = il;
	return (i, a, o, s, c, l) => {
		let u = Date.now();
		if (l.has("historic")) return r = il, n = u, rl;
		let d = ll(i, a, s, c, e.isComposing()), f = (() => {
			let f = o === null || o.editor === e, p = l.has(Bi);
			if (!p && f && l.has("history-merge")) return tl;
			if (i === null) return nl;
			let m = a._selection;
			return s.size > 0 || c.size > 0 ? !1 === p && d !== il && d === r && u < n + t && f || s.size === 1 && function(e, t, n) {
				let r = t._nodeMap.get(e), i = n._nodeMap.get(e), a = t._selection, o = n._selection;
				return !(k(a) && k(o) && a.anchor.type === "element" && a.focus.type === "element" && o.anchor.type === "text" && o.focus.type === "text" || !O(r) || !O(i) || r.__parent !== i.__parent) && JSON.stringify(t.read((() => r.exportJSON()))) === JSON.stringify(n.read((() => i.exportJSON())));
			}(Array.from(s)[0], i, a) ? tl : nl : m === null ? rl : tl;
		})();
		return n = u, r = d, f;
	};
}
function dl(e) {
	e.undoStack = [], e.redoStack = [], e.current = null;
}
function fl(e, t, n) {
	let r = ul(e, n);
	return lc(e.registerCommand(Yt, (() => (function(e, t) {
		let n = t.redoStack, r = t.undoStack;
		if (r.length !== 0) {
			let i = t.current, a = r.pop();
			i !== null && (n.push(i), e.dispatchCommand(wn, !0)), r.length === 0 && e.dispatchCommand(Tn, !1), t.current = a || null, a && a.editor.setEditorState(a.editorState, { tag: "historic" });
		}
	}(e, t), !0)), 0), e.registerCommand(Xt, (() => (function(e, t) {
		let n = t.redoStack, r = t.undoStack;
		if (n.length !== 0) {
			let i = t.current;
			i !== null && (r.push(i), e.dispatchCommand(Tn, !0));
			let a = n.pop();
			n.length === 0 && e.dispatchCommand(wn, !1), t.current = a || null, a && a.editor.setEditorState(a.editorState, { tag: "historic" });
		}
	}(e, t), !0)), 0), e.registerCommand(Sn, (() => (dl(t), !1)), 0), e.registerCommand(Cn, (() => (dl(t), e.dispatchCommand(wn, !1), e.dispatchCommand(Tn, !1), !0)), 0), e.registerUpdateListener((({ editorState: n, prevEditorState: i, dirtyLeaves: a, dirtyElements: o, tags: s }) => {
		let c = t.current, l = t.redoStack, u = t.undoStack, d = c === null ? null : c.editorState;
		if (c !== null && n === d) return;
		let f = r(i, n, c, a, o, s);
		if (f === nl) l.length !== 0 && (t.redoStack = [], e.dispatchCommand(wn, !1)), c !== null && (u.push({ ...c }), e.dispatchCommand(Tn, !0));
		else if (f === rl) return;
		t.current = {
			editor: e,
			editorState: n
		};
	})));
}
function pl() {
	return {
		current: null,
		redoStack: [],
		undoStack: []
	};
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/react/0.35.0/d1f3909afeeb0e6f4e6b64f79ec8f16a14101737907db044f1316be2259638d7/node_modules/@lexical/react/LexicalHistoryPlugin.prod.mjs
function ml({ delay: e, externalHistoryState: t }) {
	let [n] = u();
	return function(e, t, n = 1e3) {
		let r = (0, s.useMemo)((() => t || pl()), [t]);
		(0, s.useEffect)((() => fl(e, r, n)), [
			n,
			e,
			r
		]);
	}(n, t, e), null;
}
// ../../../../../.local/share/pnpm/store/v11/links/@lexical/react/0.35.0/d1f3909afeeb0e6f4e6b64f79ec8f16a14101737907db044f1316be2259638d7/node_modules/@lexical/react/LexicalErrorBoundary.prod.mjs
function hl(e, t) {
	return hl = Object.setPrototypeOf ? Object.setPrototypeOf.bind() : function(e, t) {
		return e.__proto__ = t, e;
	}, hl(e, t);
}
var gl = { error: null }, _l = function(e) {
	var t, n;
	function r() {
		for (var t, n = arguments.length, r = Array(n), i = 0; i < n; i++) r[i] = arguments[i];
		return (t = e.call.apply(e, [this].concat(r)) || this).state = gl, t.resetErrorBoundary = function() {
			for (var e, n = arguments.length, r = Array(n), i = 0; i < n; i++) r[i] = arguments[i];
			t.props.onReset == null || (e = t.props).onReset.apply(e, r), t.reset();
		}, t;
	}
	n = e, (t = r).prototype = Object.create(n.prototype), t.prototype.constructor = t, hl(t, n), r.getDerivedStateFromError = function(e) {
		return { error: e };
	};
	var i = r.prototype;
	return i.reset = function() {
		this.setState(gl);
	}, i.componentDidCatch = function(e, t) {
		var n, r;
		(n = (r = this.props).onError) == null || n.call(r, e, t);
	}, i.componentDidUpdate = function(e, t) {
		var n, r, i, a, o = this.state.error, s = this.props.resetKeys;
		o !== null && t.error !== null && ((i = e.resetKeys) === void 0 && (i = []), (a = s) === void 0 && (a = []), i.length !== a.length || i.some((function(e, t) {
			return !Object.is(e, a[t]);
		}))) && ((n = (r = this.props).onResetKeysChange) == null || n.call(r, e.resetKeys, s), this.reset());
	}, i.render = function() {
		var e = this.state.error, t = this.props, n = t.fallbackRender, r = t.FallbackComponent, i = t.fallback;
		if (e !== null) {
			var a = {
				error: e,
				resetErrorBoundary: this.resetErrorBoundary
			};
			if (s.isValidElement(i)) return i;
			if (typeof n == "function") return n(a);
			if (r) return s.createElement(r, a);
			throw Error("react-error-boundary requires either a fallback, fallbackRender, or FallbackComponent prop");
		}
		return this.props.children;
	}, r;
}(s.Component);
function vl({ children: e, onError: t }) {
	return (0, Ns.jsx)(_l, {
		fallback: (0, Ns.jsx)("div", {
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
export { d as $, Kt as $t, Ls as A, Hi as At, an as B, xn as Bt, Ks as C, Gt as Ct, $s as D, k as Dt, qs as E, zt as Et, gn as F, Vt as Ft, Dn as G, Lt as Gt, B as H, zi as Ht, Wa as I, Lr as It, pn as J, z as Jt, Q as K, lo as Kt, Xt as L, Wt as Lt, bn as M, ji as Mt, vr as N, Ge as Nt, Ws as O, ya as Ot, cn as P, da as Pt, fn as Q, E as Qt, un as R, Ut as Rt, gc as S, O as St, Xs as T, H as Tt, lr as U, Yr as Ut, dn as V, Ya as Vt, Po as W, W as Wt, Qi as X, Ea as Xt, yn as Y, yo as Yt, mn as Z, kr as Zt, pc as _, hn as _n, en as _t, Lc as a, Ar as an, Vi as at, hc as b, l as bn, rt as bt, Ic as c, Bt as cn, ln as ct, vc as d, Ui as dn, D as dt, R as en, Xi as et, Sc as f, A as fn, no as ft, mc as g, Y as gn, U as gt, yc as h, Pi as hn, qr as ht, Qc as i, aa as in, ar as it, Ms as j, Ht as jt, nc as k, nn as kt, Ec as l, Qt as ln, Ji as lt, Cc as m, qt as mn, Zt as mt, ml as n, vo as nn, oi as nt, Uc as o, J as on, on as ot, Tc as p, Yt as pn, _n as pt, Tn as q, Jt as qt, pl as r, En as rn, sn as rt, Pc as s, Qo as sn, ko as st, vl as t, ms as tn, ur as tt, xc as u, rn as un, ca as ut, lc as v, u as vn, $ as vt, Vs as w, Ni as wt, _c as x, o as xn, wn as xt, fc as y, c as yn, Xr as yt, No as z, L as zt };
