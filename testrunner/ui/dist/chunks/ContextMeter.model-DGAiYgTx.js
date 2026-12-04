import { S as e, _ as t, a as n, b as r, c as i, g as a, h as o, i as s, l as c, m as l, n as u, o as d, p as f, r as p, s as m, t as h, u as g, v as _, x as v } from "./UiLogoHuggingface-BcHeZaOI.js";
import { u as y } from "./CodeDiff-DOcAen9V.js";
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/runtime/runtime-mode.js
var b = [
	{
		id: "claude",
		label: "Claude",
		provider: "anthropic",
		modes: [
			{
				id: "api",
				label: "API",
				icon: r,
				title: "Anthropic API",
				provider: "anthropic"
			},
			{
				id: "agent",
				label: "Agent",
				icon: v,
				title: "Claude Agent SDK",
				provider: "anthropic"
			},
			{
				id: "cli",
				label: "CLI",
				icon: e,
				title: "Claude Code CLI",
				provider: "anthropic"
			},
			{
				id: "cmux",
				label: "cmux",
				icon: y,
				title: "Claude multiplexer",
				provider: "anthropic"
			}
		]
	},
	{
		id: "codex",
		label: "Codex",
		provider: "openai",
		modes: [
			{
				id: "api",
				label: "API",
				icon: r,
				title: "OpenAI API",
				provider: "openai"
			},
			{
				id: "agent",
				label: "Agent",
				icon: v,
				title: "Codex agent",
				provider: "openai"
			},
			{
				id: "cli",
				label: "CLI",
				icon: e,
				title: "Codex CLI",
				provider: "openai"
			},
			{
				id: "cmux",
				label: "cmux",
				icon: y,
				title: "Codex multiplexer",
				provider: "openai"
			}
		]
	},
	{
		id: "gemini",
		label: "Gemini",
		provider: "google",
		catalogPrefix: "googleai",
		modes: [{
			id: "api",
			label: "API",
			icon: r,
			title: "Gemini API"
		}, {
			id: "cli",
			label: "CLI",
			icon: e,
			title: "Gemini CLI"
		}]
	},
	{
		id: "deepseek",
		label: "DeepSeek",
		provider: "deepseek",
		modes: [{
			id: "api",
			label: "API",
			icon: r,
			title: "DeepSeek API"
		}]
	}
], x = {
	api: r,
	agent: v,
	cli: e,
	cmux: y
};
function S(e) {
	return e ? x[e.toLowerCase()] : void 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/ai/SessionInspector.model.js
var C = [
	"sky",
	"violet",
	"emerald",
	"orange",
	"rose",
	"indigo",
	"teal",
	"fuchsia"
], w = {
	claude: {
		family: "Claude",
		mode: "CLI",
		title: "Claude CLI",
		icon: e
	},
	codex: {
		family: "Codex",
		mode: "CLI",
		title: "Codex CLI",
		icon: e
	},
	"claude-sdk": {
		family: "Claude",
		mode: "SDK",
		title: "Claude Agent SDK",
		icon: v
	},
	"codex-sdk": {
		family: "Codex",
		mode: "SDK",
		title: "Codex SDK",
		icon: v
	},
	"claude-headless": {
		family: "Claude",
		mode: "CLI",
		title: "Claude headless CLI",
		icon: e
	},
	"codex-headless": {
		family: "Codex",
		mode: "CLI",
		title: "Codex headless CLI",
		icon: e
	},
	"claude-api": {
		family: "Claude",
		mode: "API",
		title: "Anthropic API",
		icon: r
	},
	"codex-api": {
		family: "Codex",
		mode: "API",
		title: "OpenAI API",
		icon: r
	}
};
function T(e) {
	let t = e?.toLowerCase();
	if (t) {
		for (let e of b) {
			let n = e.modes.find((e) => e.id.toLowerCase() === t);
			if (n) return {
				family: e.label,
				mode: n.label,
				title: n.title || `${e.label} ${n.label}`,
				icon: n.icon ?? v
			};
		}
		return w[t];
	}
}
function E(e, t) {
	if (!e) return "";
	let n = new Date(e).getTime(), r = t ? new Date(t).getTime() : Date.now();
	if (Number.isNaN(n) || Number.isNaN(r) || r < n) return "";
	let i = Math.round((r - n) / 1e3);
	if (i < 60) return `${i}s`;
	let a = Math.floor(i / 60), o = i % 60;
	if (a < 60) return o ? `${a}m ${o}s` : `${a}m`;
	let s = Math.floor(a / 60), c = a % 60;
	return c ? `${s}h ${c}m` : `${s}h`;
}
function D(e) {
	if (!e) return "";
	let t = new Date(e);
	return Number.isNaN(t.getTime()) ? e : t.toLocaleString();
}
function O(e, t) {
	let n = {}, r = A(e ?? "session") % C.length;
	return t.forEach((e, t) => {
		n[e] = C[(r + t) % C.length] ?? "sky";
	}), n;
}
function k(e) {
	let t = e.split("-").at(-1) ?? e;
	return t.length >= 4 ? t.slice(0, 6) : e.length > 8 ? e.slice(-6) : e;
}
function A(e) {
	let t = 0;
	for (let n of e) t = t * 31 + n.charCodeAt(0) >>> 0;
	return t;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/effort-icons.js
var j = {
	minimal: _,
	low: t,
	medium: a,
	high: o,
	xhigh: o,
	max: l,
	ultra: l,
	adaptive: f
}, M = {
	minimal: "Minimal",
	low: "Low",
	medium: "Medium",
	high: "High",
	xhigh: "XHigh",
	max: "Max",
	ultra: "Ultra",
	adaptive: "Adaptive"
}, N = {
	minimal: "text-slate-500 [[data-theme=dark]_&]:text-slate-400",
	low: "text-sky-700 [[data-theme=dark]_&]:text-sky-400",
	medium: "text-amber-700 [[data-theme=dark]_&]:text-amber-400",
	high: "text-orange-700 [[data-theme=dark]_&]:text-orange-400",
	xhigh: "text-orange-700 [[data-theme=dark]_&]:text-orange-400",
	max: "text-red-700 [[data-theme=dark]_&]:text-red-400",
	ultra: "text-fuchsia-700 [[data-theme=dark]_&]:text-fuchsia-400",
	adaptive: "text-indigo-700 [[data-theme=dark]_&]:text-indigo-400"
};
function P(e) {
	let t = e.trim().toLowerCase();
	if (t in j) return t;
}
function F(e) {
	let t = P(e);
	return t ? j[t] : void 0;
}
function I(e) {
	let t = P(e);
	return t ? N[t] : void 0;
}
function L(e) {
	let t = e.trim(), n = P(t);
	return n ? M[n] : `${t.charAt(0).toUpperCase()}${t.slice(1)}`;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/provider-icons.js
var R = {
	anthropic: {
		icon: c,
		color: "text-[#C15F3C] [[data-theme=dark]_&]:text-[#D97757]"
	},
	claude: {
		icon: c,
		color: "text-[#C15F3C] [[data-theme=dark]_&]:text-[#D97757]"
	},
	openai: {
		icon: g,
		color: "text-black [[data-theme=dark]_&]:text-white"
	},
	codex: {
		icon: g,
		color: "text-black [[data-theme=dark]_&]:text-white"
	},
	google: {
		icon: m,
		color: "text-[#4285F4]"
	},
	googleai: {
		icon: i,
		color: "text-[#4285F4]"
	},
	gemini: {
		icon: i,
		color: "text-[#4285F4]"
	},
	deepseek: {
		icon: d,
		color: "text-[#4D6BFE]"
	},
	mistral: {
		icon: n,
		color: "text-[#C2410C] [[data-theme=dark]_&]:text-[#F97316]"
	},
	mistralai: {
		icon: n,
		color: "text-[#C2410C] [[data-theme=dark]_&]:text-[#F97316]"
	},
	meta: {
		icon: s,
		color: "text-[#0668E1]"
	},
	llama: {
		icon: s,
		color: "text-[#0668E1]"
	},
	ollama: {
		icon: p,
		color: "text-black [[data-theme=dark]_&]:text-white"
	},
	perplexity: {
		icon: u,
		color: "text-[#0F766E] [[data-theme=dark]_&]:text-[#20B2AA]"
	},
	huggingface: {
		icon: h,
		color: "text-[#A16207] [[data-theme=dark]_&]:text-[#FFB000]"
	}
};
function z(e) {
	return e ? R[e.toLowerCase()]?.icon : void 0;
}
function B(e) {
	return e ? R[e.toLowerCase()]?.color : void 0;
}
// ../../../../../.local/share/pnpm/store/v11/links/@flanksource/clicky-ui/0.3.88/9d0e8b9ec9d6dedc43a2b605dcfc06d544413b8d5e48a1c78c4f11da9101ad2f/node_modules/@flanksource/clicky-ui/dist/data/chat/ContextMeter.model.js
function V(e) {
	let t = e.trim();
	if (!t) return "default";
	let n = t.lastIndexOf("/");
	n >= 0 && (t = t.slice(n + 1));
	for (let e of [
		"claude-agent-",
		"claude-code-",
		"claude-",
		"codex-"
	]) if (t.startsWith(e)) {
		t = t.slice(e.length);
		break;
	}
	let r = t.toLowerCase().trim().split(/\s+/), i = +(r[0] === "claude"), a = r[i];
	if (a && [
		"fable",
		"opus",
		"sonnet",
		"haiku"
	].includes(a)) {
		i += 1;
		let e = /^\d+(?:\.\d+)*$/.test(r[i] ?? "") ? r[i++] : void 0, t = a.charAt(0).toUpperCase() + a.slice(1), n = e ? `${t} ${e}` : t, o = r.slice(i).join("-");
		return o ? `${n} ${o}` : n;
	}
	if (t.toLowerCase().startsWith("gpt-")) return t.replace(/^gpt/i, "GPT");
	let o = t.toLowerCase().split("-").filter(Boolean), s = o[0];
	if (s && [
		"fable",
		"opus",
		"sonnet",
		"haiku"
	].includes(s)) {
		let e = [], t = 1;
		for (; t < o.length && /^\d{1,2}(?:\.\d+)*$/.test(o[t]);) e.push(o[t]), t += 1;
		let n = s.charAt(0).toUpperCase() + s.slice(1), r = e.length ? `${n} ${e.join(".")}` : n, i = o.slice(t).filter((e) => !/^\d{8}$/.test(e)).join("-");
		return i ? `${r} ${i}` : r;
	}
	return t;
}
function H(e) {
	let t = e.toLowerCase().trim(), n = t.split("/")[0];
	if (n && [
		"anthropic",
		"openai",
		"google",
		"googleai",
		"gemini",
		"mistral",
		"deepseek",
		"ollama",
		"meta"
	].includes(n)) return n;
	if (/^(?:claude|opus|sonnet|haiku|fable)(?:[-\s]|$)/.test(t)) return "anthropic";
	if (/^(?:codex|gpt|openai)(?:[-\s]|$)/.test(t)) return "openai";
	if (/^gemini(?:[-\s]|$)/.test(t)) return "gemini";
}
export { j as a, L as c, D as d, T as f, S as h, B as i, O as l, b as m, V as n, I as o, k as p, z as r, F as s, H as t, E as u };
