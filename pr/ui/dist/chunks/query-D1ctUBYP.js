// src/query.ts
var e = {
	config: () => ["dashboard", "config"],
	me: () => ["me"],
	sshKeys: () => ["ssh-keys"],
	commitIdentity: () => ["commit-identity"],
	modelKeys: () => ["model-keys"],
	sandboxRuns: (e) => e ? ["sandbox-runs", e] : ["sandbox-runs"],
	usage: (e, t = "/api") => [
		"usage",
		e,
		t
	],
	usageSeries: (e, t) => [
		"usage",
		"series",
		e,
		t
	],
	budgets: (e = "/api") => ["budgets", e],
	models: (e = "") => ["models", e],
	stickySandboxes: () => ["sticky-sandboxes"],
	stickySandboxUtilization: () => ["sticky-sandboxes", "utilization"],
	sandboxSize: () => ["sandbox-size"],
	sandboxTemplate: () => ["sandbox-template"],
	sandboxRunLog: (e) => [
		"sandbox-runs",
		e,
		"log"
	],
	githubApp: () => ["github", "app"],
	githubInstallations: () => ["github", "installations"],
	platform: (e, t) => [
		"platform",
		e,
		{ days: t }
	],
	prSnapshot: () => ["prs", "snapshot"],
	prDetail: (e, t) => [
		"prs",
		e,
		t,
		"detail"
	],
	linkedPR: (e) => [
		"prs",
		"linked",
		e
	],
	todoLinks: (e, t) => [
		"todos",
		"links",
		{
			dir: e.trim(),
			ref: t
		}
	],
	todoPRLinks: (e, t) => [
		"todos",
		"pr-links",
		{
			dir: e.trim(),
			ref: t
		}
	],
	prLinkedTodos: (e) => [
		"prs",
		"todos",
		e
	],
	prSearch: (e, t) => [
		"prs",
		"search",
		{
			query: e,
			repo: t
		}
	],
	filters: () => ["filters"],
	filter: (e) => ["filters", e],
	orgs: () => ["orgs"],
	projects: () => ["projects"],
	projectBranches: (e) => [
		"projects",
		e,
		"branches"
	],
	projectStatusScope: (e) => [
		"projects",
		e,
		"status"
	],
	projectStatus: (t, n = !1, r = "") => [
		...e.projectStatusScope(t),
		n ? "results" : "base",
		...r ? [r] : []
	],
	projectDiff: (e, t, n, r = "") => [
		"projects",
		e,
		"diff",
		t,
		n,
		...r ? [r] : []
	],
	projectGitSummary: () => ["projects", "git-summary"],
	projectGit: (e) => [
		"projects",
		e,
		"git"
	],
	projectBranchFiles: (e, t, n) => [
		"projects",
		e,
		"branch",
		t,
		n,
		"files"
	],
	projectBranchDiff: (e, t, n, r) => [
		"projects",
		e,
		"branch",
		t,
		n,
		"diff",
		r
	],
	agentSessions: () => ["sessions", "list"],
	agentSessionChat: (e) => [
		"sessions",
		"chat",
		e
	],
	agentSessionResume: (e) => [
		"sessions",
		"resume",
		e
	],
	health: () => ["status", "health"],
	processStatuses: () => ["processes", "status"],
	processStatus: (e) => [
		"processes",
		e,
		"status"
	],
	processLogs: (e, t, n) => [
		"processes",
		e,
		t,
		"logs",
		n
	],
	testRuns: () => ["tests", "runs"],
	activity: () => ["activity", "snapshot"],
	activityCache: () => ["activity", "cache"],
	gitMetrics: () => ["activity", "git"]
};
function t(e) {
	return e.length === 3 && e[0] === "projects" && e[2] === "git";
}
var n = class extends Error {
	status;
	body;
	constructor(e, t, n) {
		super(e), this.name = "HttpError", this.status = t, this.body = n;
	}
}, r = "gavel.authReloadAt", i = 3e4, a = "none", o = () => window.location.reload();
function s(e, t = () => window.location.reload()) {
	a = e, o = t;
}
function c() {
	return a;
}
function l(e) {
	if (e.status !== 401 || a !== "clerk") return;
	let t = 0;
	try {
		if (t = Number(sessionStorage.getItem(r) ?? 0), Date.now() - t < i) return;
		sessionStorage.setItem(r, String(Date.now()));
	} catch {
		return;
	}
	o();
}
async function u(e, t) {
	let n = await fetch(e, t);
	return l(n), n;
}
async function d({ url: e, signal: t, context: r }) {
	let i = await m({
		url: e,
		signal: t,
		context: r
	}), a;
	try {
		a = await i.json();
	} catch {
		throw i.ok ? Error(`${r}: invalid JSON response`) : new n(`${r}: HTTP ${i.status}`, i.status);
	}
	if (!i.ok) throw new n(`${r}: ${h(a, i.status)}`, i.status, a);
	return a;
}
async function f({ url: e, signal: t, context: n }) {
	let r = await m({
		url: e,
		signal: t,
		context: n
	}), i = await r.text();
	if (!r.ok) throw Error(`${n}: ${i.trim() || `HTTP ${r.status}`}`);
	return i;
}
async function p({ url: e, method: t, body: r, token: i, headers: a, signal: o, context: s }) {
	let c = {
		...a,
		...r === void 0 ? {} : { "Content-Type": "application/json" },
		...i ? { Authorization: `Bearer ${i}` } : {}
	}, l = { method: t };
	o && (l.signal = o), Object.keys(c).length > 0 && (l.headers = c), r !== void 0 && (l.body = JSON.stringify(r));
	let d;
	try {
		d = await u(e, l);
	} catch (e) {
		throw o?.aborted ? e : Error(`${s}: ${e instanceof Error ? e.message : "request failed"}`, { cause: e });
	}
	let f = await d.text();
	if (!d.ok) {
		let e;
		try {
			e = JSON.parse(f);
		} catch {
			throw Error(`${s}: ${f.trim() || `HTTP ${d.status}`}`);
		}
		throw new n(`${s}: ${h(e, d.status)}`, d.status, e);
	}
	if (f.trim()) try {
		return JSON.parse(f);
	} catch {
		throw Error(`${s}: invalid JSON response`);
	}
}
async function m({ url: e, signal: t, context: n }) {
	try {
		return await u(e, { signal: t });
	} catch (e) {
		throw t.aborted ? e : Error(`${n}: ${e instanceof Error ? e.message : "request failed"}`, { cause: e });
	}
}
function h(e, t) {
	if (typeof e == "object" && e && "error" in e && typeof e.error == "string" && e.error.trim()) {
		let t = "message" in e && typeof e.message == "string" ? e.message.trim() : "";
		return t ? `${e.error}: ${t}` : e.error;
	}
	return `HTTP ${t}`;
}
export { f as a, e as c, d as i, h as l, c as n, t as o, u as r, p as s, n as t, s as u };
