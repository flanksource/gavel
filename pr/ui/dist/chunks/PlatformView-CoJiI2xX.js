import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { l as n } from "./ErrorDetails-B4m_whN0.js";
import { t as r } from "./jsx-runtime-C0KsAkZQ.js";
import { _ as i } from "./Tabs-B3bnT8VR.js";
import { C as a, Ei as o, Xn as s, _ as c, a as l, c as u, d, l as f, o as p, p as ee, r as te, s as m, t as ne, u as h, v as re } from "./UsageBudgets-R1cE-oHS.js";
import { c as g, i as _ } from "./query-D1ctUBYP.js";
// src/components/platform/BudgetsPanel.tsx
var v = n(), y = /* @__PURE__ */ e(r(), 1), b = new Intl.NumberFormat("en-US", {
	style: "currency",
	currency: "USD"
});
function ie(e) {
	return Object.keys(e).sort().map((t) => `${t}=${e[t]}`).join(", ");
}
function x(e, t) {
	let n = Math.round(e / t * 100);
	return e > t ? `${n}% · over budget` : `${n}%`;
}
var S = [
	"Rule",
	"Window",
	"Group",
	"Spent",
	"Budget",
	"Used"
];
function ae(e) {
	return e.flatMap((e) => {
		let t = e.windowStart ? `${e.window} since ${u(e.windowStart.slice(0, 10))}` : e.window, n = b.format(e.amountUSD);
		return e.windowError ? [{
			key: e.id,
			cells: [
				e.name,
				t,
				e.windowError,
				"—",
				n,
				"—"
			]
		}] : e.groups.length === 0 ? [{
			key: e.id,
			cells: [
				e.name,
				t,
				"No spend in this window",
				b.format(0),
				n,
				x(0, e.amountUSD)
			]
		}] : e.groups.map((r) => {
			let i = ie(r.values), a = `${e.id}/${i}`;
			return r.error ? {
				key: a,
				cells: [
					e.name,
					t,
					i,
					r.error,
					n,
					"—"
				]
			} : {
				key: a,
				cells: [
					e.name,
					t,
					i,
					b.format(r.spendUSD),
					n,
					x(r.spendUSD, e.amountUSD)
				]
			};
		});
	});
}
function oe() {
	let e = (0, v.useQuery)({
		queryKey: g.platform("budgets"),
		queryFn: ({ signal: e }) => _({
			url: "/api/platform/budgets",
			signal: e,
			context: "load budgets"
		})
	}), t = e.data?.budgets;
	return /* @__PURE__ */ (0, y.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, y.jsx)(h, { children: "Budgets" }),
			e.error && /* @__PURE__ */ (0, y.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: e.error.message
			}),
			t && t.length === 0 && /* @__PURE__ */ (0, y.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "No budget rules. Add one with captain budget-rule create, or on captain serve's Budgets page."
			}),
			t && t.length > 0 && /* @__PURE__ */ (0, y.jsxs)("table", {
				"aria-label": "Budgets",
				className: "w-full border-collapse text-left text-xs",
				children: [/* @__PURE__ */ (0, y.jsx)("thead", {
					className: "text-muted-foreground",
					children: /* @__PURE__ */ (0, y.jsx)("tr", { children: S.map((e) => /* @__PURE__ */ (0, y.jsx)("th", {
						className: "border-b border-border px-2 py-1.5 font-medium",
						children: e
					}, e)) })
				}), /* @__PURE__ */ (0, y.jsx)("tbody", { children: ae(t).map((e) => /* @__PURE__ */ (0, y.jsx)("tr", {
					className: "border-b border-border",
					children: S.map((t, n) => /* @__PURE__ */ (0, y.jsx)("td", {
						className: `px-2 py-1.5${n === 0 ? " font-medium" : ""}`,
						children: e.cells[n]
					}, t))
				}, e.key)) })]
			})
		]
	});
}
// src/components/platform/formatSeconds.ts
function C(e) {
	return e < 60 ? `${Math.round(e)}s` : e < 3600 ? `${Math.round(e / 60)}m` : `${(e / 3600).toFixed(1)}h`;
}
// src/components/platform/StackedDayBars.tsx
var w = /* @__PURE__ */ e(t(), 1);
function se({ data: e, series: t, unit: n }) {
	let { Bar: r, BarChart: i, CartesianGrid: a, Legend: o, ResponsiveContainer: s, Tooltip: c, XAxis: l, YAxis: u } = (0, w.use)(ee()), d = Object.fromEntries(t.map((e) => [e.key, e.label]));
	return /* @__PURE__ */ (0, y.jsx)(s, {
		width: "100%",
		height: "100%",
		initialDimension: {
			width: 480,
			height: 192
		},
		children: /* @__PURE__ */ (0, y.jsxs)(i, {
			data: e,
			margin: {
				top: 4,
				right: 8,
				bottom: 0,
				left: 0
			},
			children: [
				/* @__PURE__ */ (0, y.jsx)(a, {
					vertical: !1,
					stroke: "currentColor",
					strokeOpacity: .15
				}),
				/* @__PURE__ */ (0, y.jsx)(l, {
					dataKey: "day",
					tickFormatter: f,
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, y.jsx)(u, {
					allowDecimals: !1,
					width: 36,
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, y.jsx)(c, {
					formatter: (e, t) => [`${Math.round(Number(e))} ${n}`, d[String(t)] ?? String(t)],
					cursor: { fillOpacity: .08 }
				}),
				/* @__PURE__ */ (0, y.jsx)(o, {
					formatter: (e) => /* @__PURE__ */ (0, y.jsx)("span", {
						className: "text-xs text-foreground",
						children: d[e] ?? e
					}),
					iconSize: 8
				}),
				t.map((e) => /* @__PURE__ */ (0, y.jsx)(r, {
					dataKey: e.key,
					stackId: "series",
					fill: e.color,
					stroke: "var(--background)",
					strokeWidth: 1,
					maxBarSize: 24
				}, e.key))
			]
		})
	});
}
function T({ title: e, data: t, series: n, unit: r }) {
	let i = (e, t) => Number(e[t] ?? 0);
	return /* @__PURE__ */ (0, y.jsxs)("figure", {
		className: "flex flex-col gap-1",
		children: [
			/* @__PURE__ */ (0, y.jsx)("figcaption", {
				className: "text-xs text-muted-foreground",
				children: e
			}),
			/* @__PURE__ */ (0, y.jsx)("div", {
				className: "h-48 text-muted-foreground",
				children: /* @__PURE__ */ (0, y.jsx)(w.Suspense, {
					fallback: null,
					children: /* @__PURE__ */ (0, y.jsx)(se, {
						data: t,
						series: n,
						unit: r
					})
				})
			}),
			/* @__PURE__ */ (0, y.jsxs)("details", {
				className: "text-xs",
				children: [/* @__PURE__ */ (0, y.jsx)("summary", {
					className: "cursor-pointer text-muted-foreground",
					children: "Show as a table"
				}), /* @__PURE__ */ (0, y.jsxs)("table", {
					"aria-label": e,
					className: "mt-1 w-full border-collapse text-left",
					children: [/* @__PURE__ */ (0, y.jsx)("thead", {
						className: "text-muted-foreground",
						children: /* @__PURE__ */ (0, y.jsx)("tr", { children: [
							"Day",
							...n.map((e) => e.label),
							"Total"
						].map((e) => /* @__PURE__ */ (0, y.jsx)("th", {
							className: "border-b border-border px-2 py-1 font-medium",
							children: e
						}, e)) })
					}), /* @__PURE__ */ (0, y.jsx)("tbody", { children: t.map((e) => /* @__PURE__ */ (0, y.jsxs)("tr", {
						className: "border-b border-border",
						children: [
							/* @__PURE__ */ (0, y.jsx)("td", {
								className: "px-2 py-1 font-mono",
								children: u(e.day)
							}),
							n.map((t) => /* @__PURE__ */ (0, y.jsx)("td", {
								className: "px-2 py-1",
								children: Math.round(i(e, t.key))
							}, t.key)),
							/* @__PURE__ */ (0, y.jsx)("td", {
								className: "px-2 py-1",
								children: Math.round(n.reduce((t, n) => t + i(e, n.key), 0))
							})
						]
					}, e.day)) })]
				})]
			})
		]
	});
}
// src/components/platform/windowDays.ts
function E(e, t) {
	let n = Date.UTC(t.getUTCFullYear(), t.getUTCMonth(), t.getUTCDate()), r = [];
	for (let t = e; t >= 0; t--) r.push((/* @__PURE__ */ new Date(n - t * 864e5)).toISOString().slice(0, 10));
	return r;
}
// src/components/platform/CaptainHistoryPanel.tsx
var D = 30, ce = [
	{
		key: "succeeded",
		label: "Succeeded",
		color: "var(--series-1)"
	},
	{
		key: "failed",
		label: "Failed",
		color: "var(--series-2)"
	},
	{
		key: "cancelled",
		label: "Cancelled",
		color: "var(--series-3)"
	},
	{
		key: "active",
		label: "In progress",
		color: "var(--series-4)"
	}
];
function le(e) {
	return e === "succeeded" || e === "failed" || e === "cancelled" ? e : "active";
}
function ue(e, t, n) {
	let r = /* @__PURE__ */ new Map();
	for (let e of E(t, n)) r.set(e, {
		day: e,
		succeeded: 0,
		failed: 0,
		cancelled: 0,
		active: 0
	});
	for (let t of e) {
		let e = r.get(t.day);
		e && (e[le(t.state)] += t.runs);
	}
	return [...r.values()];
}
function de(e) {
	let t = /* @__PURE__ */ new Map(), n = (e, n) => {
		let r = e ?? "", i = t.get(r);
		return i || t.set(r, i = {
			key: r,
			name: n || "Unattributed",
			runs: 0,
			failed: 0,
			seconds: 0,
			live: 0,
			unhealthy: {}
		}), i;
	};
	for (let t of e.days) {
		let e = n(t.org, t.orgName);
		e.runs += t.runs, e.seconds += t.runSeconds, t.state === "failed" && (e.failed += t.runs);
	}
	for (let t of e.live) {
		let e = n(t.org, t.orgName);
		e.live += t.sessions, t.health !== "healthy" && (e.unhealthy[t.health] = (e.unhealthy[t.health] ?? 0) + t.sessions);
	}
	return [...t.values()].sort((e, t) => t.runs - e.runs || e.name.localeCompare(t.name));
}
function fe(e) {
	let t = Object.entries(e.unhealthy).map(([e, t]) => `${t} ${e}`);
	return t.length ? `${e.live} (${t.join(", ")})` : String(e.live);
}
function O({ title: e, headings: t, rows: n }) {
	return /* @__PURE__ */ (0, y.jsxs)("table", {
		"aria-label": e,
		className: "w-full border-collapse text-left text-xs",
		children: [/* @__PURE__ */ (0, y.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, y.jsx)("tr", { children: t.map((e) => /* @__PURE__ */ (0, y.jsx)("th", {
				className: "border-b border-border px-2 py-1.5 font-medium",
				children: e
			}, e)) })
		}), /* @__PURE__ */ (0, y.jsx)("tbody", { children: n.map((e) => /* @__PURE__ */ (0, y.jsx)("tr", {
			className: "border-b border-border",
			children: t.map((t, n) => /* @__PURE__ */ (0, y.jsx)("td", {
				className: "px-2 py-1.5",
				children: e.cells[n]
			}, t))
		}, e.key)) })]
	});
}
function k({ org: e } = {}) {
	let t = (0, v.useQuery)({
		queryKey: g.platform("captain-history", D),
		queryFn: ({ signal: e }) => _({
			url: `/api/platform/captain-history?days=${D}`,
			signal: e,
			context: "load Captain's history"
		})
	}), n = t.data && (e ? {
		days: t.data.days.filter((t) => t.org === e),
		failures: t.data.failures.filter((t) => t.org === e),
		live: t.data.live.filter((t) => t.org === e)
	} : t.data), r = n?.days.reduce((e, t) => e + t.runs, 0) ?? 0, i = n?.days.filter((e) => e.state === "failed").reduce((e, t) => e + t.runs, 0) ?? 0, a = n?.days.reduce((e, t) => e + t.runSeconds, 0) ?? 0, s = n?.live.reduce((e, t) => e + t.sessions, 0) ?? 0, c = n?.live.filter((e) => e.health !== "healthy").reduce((e, t) => e + t.sessions, 0) ?? 0;
	return /* @__PURE__ */ (0, y.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, y.jsxs)(h, { children: [
				"Captain history · ",
				D,
				" days"
			] }),
			t.error && /* @__PURE__ */ (0, y.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			n && /* @__PURE__ */ (0, y.jsxs)(y.Fragment, { children: [
				/* @__PURE__ */ (0, y.jsx)(o, { items: [
					{
						label: "Prompt runs",
						value: `${r} prompt runs`
					},
					{
						label: "Failed",
						value: `${i} failed (${r ? Math.round(i / r * 100) : 0}%)`
					},
					{
						label: "Run time",
						value: `${C(a)} run time`
					},
					{
						label: "Live sessions",
						value: c ? `${s} sessions live, ${c} not healthy` : `${s} sessions live`
					}
				] }),
				/* @__PURE__ */ (0, y.jsx)(T, {
					title: "Prompt runs per day",
					data: ue(n.days, D, /* @__PURE__ */ new Date()),
					series: ce,
					unit: "runs"
				}),
				/* @__PURE__ */ (0, y.jsx)(O, {
					title: "Captain runs by organization",
					headings: [
						"Organization",
						"Runs",
						"Failed",
						"Run time",
						"Live sessions"
					],
					rows: de(n).map((e) => ({
						key: e.key,
						cells: [
							e.name,
							String(e.runs),
							String(e.failed),
							C(e.seconds),
							fe(e)
						]
					}))
				}),
				n.failures.length > 0 && /* @__PURE__ */ (0, y.jsx)(O, {
					title: "Latest failed prompt runs",
					headings: [
						"When",
						"Organization",
						"Origin",
						"Error"
					],
					rows: n.failures.map((e) => ({
						key: e.id,
						cells: [
							m(e.createdAt),
							e.orgName || "Unattributed",
							e.origin,
							e.error
						]
					}))
				})
			] })
		]
	});
}
// src/components/platform/GitHubPanel.tsx
function pe(e) {
	return e.rateLimitError ? e.rateLimitError : e.rateLimit ? `${e.rateLimit.remaining} of ${e.rateLimit.limit} left` : "—";
}
function me(e) {
	return e.uninstalled ? "Uninstalled from GitHub" : e.suspendedAt ? `Suspended ${p(e.suspendedAt)}` : "";
}
function A({ org: e } = {}) {
	let t = (0, v.useQuery)({
		queryKey: g.platform("github"),
		queryFn: ({ signal: e }) => _({
			url: "/api/platform/github",
			signal: e,
			context: "load the GitHub App"
		})
	}), n = t.data && (e ? {
		...t.data,
		installations: t.data.installations.filter((t) => t.org?.id === e)
	} : t.data), r = n?.installations.filter((e) => e.org).length ?? 0, i = n?.installations.filter((e) => e.suspendedAt).length ?? 0;
	return /* @__PURE__ */ (0, y.jsxs)("section", {
		className: "flex flex-col gap-2",
		children: [
			/* @__PURE__ */ (0, y.jsx)(h, { children: n ? `GitHub App ${n.app.slug} · ${n.installations.length} installations, ${r} linked, ${i} suspended` : "GitHub App" }),
			t.error && /* @__PURE__ */ (0, y.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			n?.githubError && /* @__PURE__ */ (0, y.jsx)("p", {
				role: "alert",
				className: "text-amber-600",
				children: n.githubError
			}),
			!!n?.installations.length && /* @__PURE__ */ (0, y.jsxs)("table", {
				className: "w-full border-collapse text-left text-xs",
				children: [/* @__PURE__ */ (0, y.jsx)("thead", {
					className: "text-muted-foreground",
					children: /* @__PURE__ */ (0, y.jsx)("tr", { children: [
						"Account",
						"Organization",
						"Repositories",
						"Rate limit",
						"State",
						"Installed"
					].map((e) => /* @__PURE__ */ (0, y.jsx)("th", {
						className: "border-b border-border px-2 py-1.5 font-medium",
						children: e
					}, e)) })
				}), /* @__PURE__ */ (0, y.jsx)("tbody", { children: n.installations.map((e) => /* @__PURE__ */ (0, y.jsxs)("tr", {
					className: "border-b border-border",
					children: [
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1.5 font-medium",
							title: e.accountType,
							children: e.account
						}),
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1.5",
							children: e.org ? e.org.name || e.org.slug : "Not linked"
						}),
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1.5",
							children: e.repos
						}),
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: `px-2 py-1.5 ${e.rateLimitError ? "text-red-600" : ""}`,
							children: pe(e)
						}),
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: me(e)
						}),
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: e.createdAt ? p(e.createdAt) : "—"
						})
					]
				}, e.id)) })]
			})
		]
	});
}
// src/components/platform/PlatformSections.tsx
var he = 16;
function j(e) {
	return `platform-${e}`;
}
function M({ sections: e, header: t }) {
	let n = e.flatMap((e) => [{
		id: e.id,
		label: e.label,
		depth: 0
	}, ...(e.subsections ?? []).map((e) => ({
		...e,
		depth: 1
	}))]), [r, i] = (0, w.useState)(""), a = n.some((e) => e.id === r) ? r : n[0]?.id, o = (0, w.useRef)(null), s = (0, w.useRef)(null), c = (e) => {
		s.current = e, i(e), document.getElementById(j(e))?.scrollIntoView({
			behavior: "smooth",
			block: "start"
		});
	}, l = () => {
		let e = o.current;
		if (!e || n.length === 0) return;
		if (e.scrollHeight > e.clientHeight && e.scrollTop + e.clientHeight >= e.scrollHeight - 2) {
			i(s.current ?? n[n.length - 1].id);
			return;
		}
		let t = e.getBoundingClientRect().top, r = n[0].id;
		for (let e of n) {
			let n = document.getElementById(j(e.id));
			n && n.getBoundingClientRect().top - t <= he && (r = e.id);
		}
		i(r);
	}, u = () => {
		s.current = null;
	};
	return /* @__PURE__ */ (0, y.jsxs)("div", {
		className: "flex h-full min-h-0 text-sm",
		children: [/* @__PURE__ */ (0, y.jsx)("nav", {
			"aria-label": "Platform sections",
			className: "hidden w-48 shrink-0 flex-col gap-0.5 overflow-y-auto border-r border-border p-2 md:flex",
			children: n.map((e) => /* @__PURE__ */ (0, y.jsx)("button", {
				type: "button",
				"data-depth": e.depth,
				"aria-current": e.id === a,
				onClick: () => c(e.id),
				className: `rounded py-1.5 pr-2 text-left hover:bg-muted ${e.depth ? "pl-6 text-xs" : "pl-2"} ${e.id === a ? "bg-primary/10 font-medium" : ""}`,
				children: e.label
			}, e.id))
		}), /* @__PURE__ */ (0, y.jsxs)("div", {
			ref: o,
			"data-testid": "platform-sections-scroll",
			onScroll: l,
			onWheel: u,
			onTouchStart: u,
			onKeyDown: u,
			className: "flex min-w-0 flex-1 flex-col gap-8 overflow-y-auto p-4",
			children: [t, e.map((e) => /* @__PURE__ */ (0, y.jsx)("div", {
				id: j(e.id),
				className: "scroll-mt-4",
				children: e.content
			}, e.id))]
		})]
	});
}
// src/components/platform/InfrastructurePanel.tsx
function ge(e) {
	return {
		healthy: "success",
		unhealthy: "danger",
		warning: "warning"
	}[e] ?? "neutral";
}
function _e(e) {
	return {
		critical: "danger",
		high: "danger",
		medium: "warning",
		low: "info"
	}[e] ?? "neutral";
}
var ve = "text-foreground dark:text-foreground";
function ye({ cell: e }) {
	return e.tone ? e.text ? /* @__PURE__ */ (0, y.jsx)(i, {
		tone: e.tone,
		variant: "soft",
		size: "sm",
		className: ve,
		children: e.text
	}) : null : e.href ? /* @__PURE__ */ (0, y.jsx)("a", {
		className: "underline",
		href: e.href,
		target: "_blank",
		rel: "noreferrer",
		children: e.text
	}) : /* @__PURE__ */ (0, y.jsx)(y.Fragment, { children: e.text });
}
function N(e) {
	let t = /* @__PURE__ */ new Map([["healthy", 0], ["unhealthy", 0]]);
	for (let n of e) {
		let e = n.health || "unknown";
		t.set(e, (t.get(e) ?? 0) + 1);
	}
	return [...t].filter(([e, t]) => t > 0 || e === "healthy" || e === "unhealthy").map(([e, t]) => `${t} ${e}`).join(", ");
}
var P = "couldn't be read";
function F(e) {
	return e ? m(e) : "—";
}
function I(e) {
	return e ? [
		{
			id: "infrastructure-catalog",
			label: "Catalog"
		},
		...e.checks.length > 0 || e.checksError ? [{
			id: "infrastructure-checks",
			label: "Health checks"
		}] : [],
		{
			id: "infrastructure-changes",
			label: "Changes"
		}
	] : [];
}
function be(e, t) {
	return e.type.localeCompare(t.type) || e.name.localeCompare(t.name);
}
function L({ label: e, error: t, empty: n, headings: r, rows: i }) {
	return t ? /* @__PURE__ */ (0, y.jsx)("p", {
		role: "alert",
		className: "text-red-600",
		children: t
	}) : i.length === 0 ? /* @__PURE__ */ (0, y.jsx)("p", {
		className: "text-xs text-muted-foreground",
		children: n
	}) : /* @__PURE__ */ (0, y.jsxs)("table", {
		"aria-label": e,
		className: "w-full border-collapse text-left text-xs",
		children: [/* @__PURE__ */ (0, y.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, y.jsx)("tr", { children: r.map((e) => /* @__PURE__ */ (0, y.jsx)("th", {
				className: "border-b border-border px-2 py-1.5 font-medium",
				children: e
			}, e)) })
		}), /* @__PURE__ */ (0, y.jsx)("tbody", { children: i.map((e) => /* @__PURE__ */ (0, y.jsx)("tr", {
			className: "border-b border-border",
			children: r.map((t, n) => /* @__PURE__ */ (0, y.jsx)("td", {
				className: "px-2 py-1.5",
				children: /* @__PURE__ */ (0, y.jsx)(ye, { cell: e.cells[n] })
			}, t))
		}, e.id)) })]
	});
}
function R() {
	return (0, v.useQuery)({
		queryKey: g.platform("infrastructure"),
		queryFn: ({ signal: e }) => _({
			url: "/api/platform/infrastructure",
			signal: e,
			context: "load gavel's infrastructure"
		})
	});
}
function xe() {
	let e = R(), t = e.data, n = new Set(I(t).map((e) => e.id)), r = (e) => ({
		text: e.health || "unknown",
		tone: ge(e.health ?? "")
	}), i = t?.missionControl.replace(/\/api\/?$/, "") ?? "", a = (e) => `${i}/catalog/${encodeURIComponent(e)}`;
	return /* @__PURE__ */ (0, y.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, y.jsxs)(h, { children: ["Infrastructure", t && /* @__PURE__ */ (0, y.jsxs)(y.Fragment, { children: [" · ", /* @__PURE__ */ (0, y.jsx)("a", {
				className: "underline",
				href: i,
				target: "_blank",
				rel: "noreferrer",
				children: t.missionControl
			})] })] }),
			e.error && /* @__PURE__ */ (0, y.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: e.error.message
			}),
			t && /* @__PURE__ */ (0, y.jsxs)(y.Fragment, { children: [
				/* @__PURE__ */ (0, y.jsx)(o, { items: [
					{
						label: "Catalog",
						value: t.configsError ? P : N(t.configs)
					},
					...n.has("infrastructure-checks") ? [{
						label: "Health checks",
						value: t.checksError ? P : N(t.checks)
					}] : [],
					{
						label: "Changes",
						value: t.changesError ? P : `${t.changes.length} in ${t.changesDays} days`
					}
				] }),
				/* @__PURE__ */ (0, y.jsxs)("div", {
					id: j("infrastructure-catalog"),
					className: "flex scroll-mt-4 flex-col gap-2",
					children: [/* @__PURE__ */ (0, y.jsx)(d, { children: "Catalog" }), /* @__PURE__ */ (0, y.jsx)(L, {
						label: "Catalog",
						error: t.configsError,
						empty: "No config items match the search.",
						headings: [
							"Name",
							"Type",
							"Health",
							"Status",
							"Namespace",
							"Updated"
						],
						rows: [...t.configs].sort(be).map((e) => ({
							id: e.id,
							cells: [
								{
									text: e.name,
									href: a(e.id)
								},
								{
									text: e.type,
									tone: "neutral"
								},
								r(e),
								{ text: e.status ?? "" },
								{ text: e.namespace },
								{ text: F(e.updated_at) }
							]
						}))
					})]
				}),
				n.has("infrastructure-checks") && /* @__PURE__ */ (0, y.jsxs)("div", {
					id: j("infrastructure-checks"),
					className: "flex scroll-mt-4 flex-col gap-2",
					children: [/* @__PURE__ */ (0, y.jsx)(d, { children: "Health checks" }), /* @__PURE__ */ (0, y.jsx)(L, {
						label: "Health checks",
						error: t.checksError,
						empty: "No health checks match the search.",
						headings: [
							"Name",
							"Type",
							"Health",
							"Status",
							"Namespace"
						],
						rows: t.checks.map((e) => ({
							id: e.id,
							cells: [
								{ text: e.name },
								{ text: e.type },
								r(e),
								{ text: e.status ?? "" },
								{ text: e.namespace }
							]
						}))
					})]
				}),
				/* @__PURE__ */ (0, y.jsxs)("div", {
					id: j("infrastructure-changes"),
					className: "flex scroll-mt-4 flex-col gap-2",
					children: [/* @__PURE__ */ (0, y.jsx)(d, { children: "Changes" }), /* @__PURE__ */ (0, y.jsx)(L, {
						label: "Changes",
						error: t.changesError,
						empty: `No changes to these config items in the last ${t.changesDays} days.`,
						headings: [
							"Config",
							"Type",
							"Change",
							"Summary",
							"Severity",
							"When"
						],
						rows: t.changes.map((e) => ({
							id: e.id,
							cells: [
								{
									text: e.name,
									href: a(e.config_id)
								},
								{
									text: e.type ?? "",
									tone: "neutral"
								},
								{
									text: e.change_type,
									tone: "neutral"
								},
								{ text: e.summary ?? "" },
								{
									text: e.severity ?? "",
									tone: _e(e.severity ?? "")
								},
								{ text: F(e.created_at) }
							]
						}))
					})]
				})
			] })
		]
	});
}
// src/components/platform/ModelUsagePanel.tsx
var z = 30, B = new Intl.NumberFormat("en-US", {
	style: "currency",
	currency: "USD"
}), V = new Intl.NumberFormat("en-US");
function H(e) {
	return e.inputTokens + e.outputTokens + e.reasoningTokens + e.cacheReadTokens + e.cacheWriteTokens;
}
function Se(e, t, n) {
	let r = /* @__PURE__ */ new Map();
	for (let e of E(t, n)) r.set(e, {
		day: e,
		costUSD: 0
	});
	for (let t of e) {
		let e = r.get(t.day);
		e && (e.costUSD += t.costUSD);
	}
	return [...r.values()];
}
function U(e, t, n) {
	let r = /* @__PURE__ */ new Map();
	for (let i of e) {
		let e = t(i), a = r.get(e);
		a || r.set(e, a = {
			...n(i),
			calls: 0,
			tokens: 0,
			costUSD: 0
		}), a.calls += i.calls, a.tokens += H(i), a.costUSD += i.costUSD;
	}
	return [...r.values()].sort((e, t) => t.costUSD - e.costUSD || e.name.localeCompare(t.name));
}
function W({ title: e, first: t, rows: n }) {
	return /* @__PURE__ */ (0, y.jsxs)("table", {
		"aria-label": e,
		className: "w-full border-collapse text-left text-xs",
		children: [/* @__PURE__ */ (0, y.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, y.jsx)("tr", { children: [
				...t,
				"Calls",
				"Tokens",
				"Cost"
			].map((e) => /* @__PURE__ */ (0, y.jsx)("th", {
				className: "border-b border-border px-2 py-1.5 font-medium",
				children: e
			}, e)) })
		}), /* @__PURE__ */ (0, y.jsx)("tbody", { children: n.map(({ cells: e, share: n }) => /* @__PURE__ */ (0, y.jsxs)("tr", {
			className: "border-b border-border",
			children: [
				t.map((t, n) => /* @__PURE__ */ (0, y.jsx)("td", {
					className: `px-2 py-1.5${n === 0 ? " font-medium" : ""}`,
					children: e[n]
				}, t)),
				/* @__PURE__ */ (0, y.jsx)("td", {
					className: "px-2 py-1.5",
					children: V.format(n.calls)
				}),
				/* @__PURE__ */ (0, y.jsx)("td", {
					className: "px-2 py-1.5",
					children: V.format(n.tokens)
				}),
				/* @__PURE__ */ (0, y.jsx)("td", {
					className: "px-2 py-1.5",
					children: B.format(n.costUSD)
				})
			]
		}, n.key)) })]
	});
}
function Ce({ data: e }) {
	let { Bar: t, BarChart: n, CartesianGrid: r, ResponsiveContainer: i, Tooltip: a, XAxis: o, YAxis: s } = (0, w.use)(ee());
	return /* @__PURE__ */ (0, y.jsx)(i, {
		width: "100%",
		height: "100%",
		initialDimension: {
			width: 480,
			height: 192
		},
		children: /* @__PURE__ */ (0, y.jsxs)(n, {
			data: e,
			margin: {
				top: 4,
				right: 8,
				bottom: 0,
				left: 0
			},
			children: [
				/* @__PURE__ */ (0, y.jsx)(r, {
					vertical: !1,
					stroke: "currentColor",
					strokeOpacity: .15
				}),
				/* @__PURE__ */ (0, y.jsx)(o, {
					dataKey: "day",
					tickFormatter: f,
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, y.jsx)(s, {
					width: 44,
					tickFormatter: (e) => B.format(e),
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, y.jsx)(a, {
					formatter: (e) => [B.format(Number(e)), "Spent"],
					cursor: { fillOpacity: .08 }
				}),
				/* @__PURE__ */ (0, y.jsx)(t, {
					dataKey: "costUSD",
					fill: "var(--series-1)",
					radius: [
						4,
						4,
						0,
						0
					],
					maxBarSize: 24,
					isAnimationActive: !1
				})
			]
		})
	});
}
function we({ data: e }) {
	let t = "Model spend per day (USD)";
	return /* @__PURE__ */ (0, y.jsxs)("figure", {
		className: "flex flex-col gap-1",
		children: [
			/* @__PURE__ */ (0, y.jsx)("figcaption", {
				className: "text-xs text-muted-foreground",
				children: t
			}),
			/* @__PURE__ */ (0, y.jsx)("div", {
				className: "h-48 text-muted-foreground",
				children: /* @__PURE__ */ (0, y.jsx)(w.Suspense, {
					fallback: null,
					children: /* @__PURE__ */ (0, y.jsx)(Ce, { data: e })
				})
			}),
			/* @__PURE__ */ (0, y.jsxs)("details", {
				className: "text-xs",
				children: [/* @__PURE__ */ (0, y.jsx)("summary", {
					className: "cursor-pointer text-muted-foreground",
					children: "Show as a table"
				}), /* @__PURE__ */ (0, y.jsxs)("table", {
					"aria-label": t,
					className: "mt-1 w-full border-collapse text-left",
					children: [/* @__PURE__ */ (0, y.jsx)("thead", {
						className: "text-muted-foreground",
						children: /* @__PURE__ */ (0, y.jsx)("tr", { children: ["Day", "Spent"].map((e) => /* @__PURE__ */ (0, y.jsx)("th", {
							className: "border-b border-border px-2 py-1 font-medium",
							children: e
						}, e)) })
					}), /* @__PURE__ */ (0, y.jsx)("tbody", { children: e.map((e) => /* @__PURE__ */ (0, y.jsxs)("tr", {
						className: "border-b border-border",
						children: [/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1 font-mono",
							children: u(e.day)
						}), /* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1",
							children: B.format(e.costUSD)
						})]
					}, e.day)) })]
				})]
			})
		]
	});
}
function G({ org: e } = {}) {
	let t = (0, v.useQuery)({
		queryKey: g.platform("model-usage", z),
		queryFn: ({ signal: e }) => _({
			url: `/api/platform/model-usage?days=${z}`,
			signal: e,
			context: "load model usage"
		})
	}), n = (t.data?.days ?? []).filter((t) => !e || t.org === e), r = n.reduce((e, t) => e + t.costUSD, 0), i = n.reduce((e, t) => e + t.calls, 0), a = n.reduce((e, t) => e + H(t), 0), s = n.reduce((e, t) => e + t.otherCurrencyCalls, 0), c = U(n, (e) => e.org ?? "", (e) => ({
		key: e.org ?? "",
		name: e.orgName || "Unattributed"
	})), l = U(n, (e) => `${e.provider}/${e.model}`, (e) => ({
		key: `${e.provider}/${e.model}`,
		name: e.model,
		provider: e.provider
	}));
	return /* @__PURE__ */ (0, y.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, y.jsxs)(h, { children: [
				"Model usage · ",
				z,
				" days"
			] }),
			t.error && /* @__PURE__ */ (0, y.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			t.data && /* @__PURE__ */ (0, y.jsxs)(y.Fragment, { children: [
				/* @__PURE__ */ (0, y.jsx)(o, { items: [
					{
						label: "Spent",
						value: `${B.format(r)} spent`
					},
					{
						label: "Calls",
						value: `${V.format(i)} calls`
					},
					{
						label: "Tokens",
						value: `${V.format(a)} tokens`
					}
				] }),
				s > 0 && /* @__PURE__ */ (0, y.jsx)("p", {
					role: "status",
					className: "text-xs text-muted-foreground",
					children: s === 1 ? "1 call was priced in another currency: its tokens count, its cost isn't in these totals." : `${V.format(s)} calls were priced in another currency: their tokens count, their cost isn't in these totals.`
				}),
				/* @__PURE__ */ (0, y.jsx)(we, { data: Se(n, z, /* @__PURE__ */ new Date()) }),
				/* @__PURE__ */ (0, y.jsxs)("div", {
					className: "grid gap-4 lg:grid-cols-2",
					children: [/* @__PURE__ */ (0, y.jsx)(W, {
						title: "Model spend by organization",
						first: ["Organization"],
						rows: c.map((e) => ({
							cells: [e.name],
							share: e
						}))
					}), /* @__PURE__ */ (0, y.jsx)(W, {
						title: "Model spend by model",
						first: ["Model", "Provider"],
						rows: l.map((e) => ({
							cells: [e.name, e.provider ?? ""],
							share: e
						}))
					})]
				})
			] })
		]
	});
}
// src/components/platform/SandboxSizePanel.tsx
function Te({ org: e }) {
	return /* @__PURE__ */ (0, y.jsx)(re, {
		className: "flex flex-col gap-3 text-sm",
		header: /* @__PURE__ */ (0, y.jsxs)(y.Fragment, { children: [/* @__PURE__ */ (0, y.jsx)(h, { children: "Sandbox size" }), /* @__PURE__ */ (0, y.jsx)("p", {
			className: "text-muted-foreground",
			children: "The CPU and memory substrate gives each of this organization's sandbox environments, and holds it to. Runs started from now on get the new size; runs already going keep theirs."
		})] }),
		url: `/api/platform/orgs/${encodeURIComponent(e)}/sandbox-size`,
		queryKey: g.platform(`orgs/${e}/sandbox-size`),
		canEdit: () => !0
	});
}
// src/components/platform/SandboxUsagePanel.tsx
var K = 30, q = [
	"test",
	"lint",
	"push-check",
	"agent"
], Ee = new Set(q);
function De(e) {
	return Ee.has(e);
}
function J(e, t, n, r) {
	let i = /* @__PURE__ */ new Map();
	for (let e of E(t, n)) i.set(e, {
		day: e,
		test: 0,
		lint: 0,
		"push-check": 0,
		agent: 0
	});
	for (let t of e) {
		let e = i.get(t.day);
		e && De(t.kind) && (e[t.kind] += r(t));
	}
	return [...i.values()];
}
function Oe(e) {
	let t = /* @__PURE__ */ new Map(), n = (e, n) => {
		let r = t.get(e);
		return r || t.set(e, r = {
			org: e,
			name: n,
			runs: 0,
			failed: 0,
			seconds: 0,
			active: 0
		}), r;
	};
	for (let t of e.days) {
		let e = n(t.org, t.orgName);
		e.runs += t.runs, e.seconds += t.runSeconds, t.status === "failed" && (e.failed += t.runs);
	}
	for (let t of e.active) n(t.org, t.orgName).active += t.runs;
	return [...t.values()].sort((e, t) => t.runs - e.runs || e.name.localeCompare(t.name));
}
var Y = q.map((e) => ({
	key: e,
	label: a[e] ?? e,
	color: `var(--kind-${e})`
}));
function ke({ org: e } = {}) {
	let t = (0, v.useQuery)({
		queryKey: g.platform("sandbox-runs", K),
		queryFn: ({ signal: e }) => _({
			url: `/api/platform/sandbox-runs?days=${K}`,
			signal: e,
			context: "load sandbox usage"
		})
	}), n = t.data && (e ? {
		days: t.data.days.filter((t) => t.org === e),
		active: t.data.active.filter((t) => t.org === e)
	} : t.data), r = n?.days.reduce((e, t) => e + t.runs, 0) ?? 0, i = n?.days.filter((e) => e.status === "failed").reduce((e, t) => e + t.runs, 0) ?? 0, a = n?.days.reduce((e, t) => e + t.runSeconds, 0) ?? 0, s = n?.active.reduce((e, t) => e + t.runs, 0) ?? 0, c = /* @__PURE__ */ new Date();
	return /* @__PURE__ */ (0, y.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, y.jsxs)(h, { children: [
				"Sandbox usage · ",
				K,
				" days"
			] }),
			t.error && /* @__PURE__ */ (0, y.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			n && /* @__PURE__ */ (0, y.jsxs)(y.Fragment, { children: [
				/* @__PURE__ */ (0, y.jsx)(o, { items: [
					{
						label: "Runs",
						value: `${r} runs`
					},
					{
						label: "Failed",
						value: `${i} failed (${r ? Math.round(i / r * 100) : 0}%)`
					},
					{
						label: "Sandbox time",
						value: `${C(a)} sandbox time`
					},
					{
						label: "Queued or running",
						value: `${s} active now`
					}
				] }),
				/* @__PURE__ */ (0, y.jsxs)("div", {
					className: "grid gap-4 lg:grid-cols-2",
					children: [/* @__PURE__ */ (0, y.jsx)(T, {
						title: "Runs per day",
						data: J(n.days, K, c, (e) => e.runs),
						series: Y,
						unit: "runs"
					}), /* @__PURE__ */ (0, y.jsx)(T, {
						title: "Sandbox minutes per day",
						data: J(n.days, K, c, (e) => e.runSeconds / 60),
						series: Y,
						unit: "min"
					})]
				}),
				/* @__PURE__ */ (0, y.jsxs)("table", {
					className: "w-full border-collapse text-left text-xs",
					children: [/* @__PURE__ */ (0, y.jsx)("thead", {
						className: "text-muted-foreground",
						children: /* @__PURE__ */ (0, y.jsx)("tr", { children: [
							"Organization",
							"Runs",
							"Failed",
							"Sandbox time",
							"Active now"
						].map((e) => /* @__PURE__ */ (0, y.jsx)("th", {
							className: "border-b border-border px-2 py-1.5 font-medium",
							children: e
						}, e)) })
					}), /* @__PURE__ */ (0, y.jsx)("tbody", { children: Oe(n).map((e) => /* @__PURE__ */ (0, y.jsxs)("tr", {
						className: "border-b border-border",
						children: [
							/* @__PURE__ */ (0, y.jsx)("td", {
								className: "px-2 py-1.5 font-medium",
								children: e.name
							}),
							/* @__PURE__ */ (0, y.jsx)("td", {
								className: "px-2 py-1.5",
								children: e.runs
							}),
							/* @__PURE__ */ (0, y.jsx)("td", {
								className: "px-2 py-1.5",
								children: e.failed
							}),
							/* @__PURE__ */ (0, y.jsx)("td", {
								className: "px-2 py-1.5",
								children: C(e.seconds)
							}),
							/* @__PURE__ */ (0, y.jsx)("td", {
								className: "px-2 py-1.5",
								children: e.active
							})
						]
					}, e.org)) })]
				})
			] })
		]
	});
}
// src/components/platform/SubstrateInventoryPanel.tsx
var X = 1 << 30;
function Z(e) {
	return String(Number(e.toFixed(1)));
}
var Ae = [
	"running",
	"suspended",
	"crashed"
];
function je(e) {
	let t = /* @__PURE__ */ new Map();
	for (let n of e) {
		let [e, r, i] = n.org ? [
			n.org.org,
			n.org.orgName,
			0
		] : n.run ? [
			"unknown",
			"A run gavel doesn't know",
			1
		] : [
			`atespace/${n.atespace}`,
			`Not a gavel run, in ${n.atespace}`,
			2
		], a = t.get(e);
		a || t.set(e, a = {
			key: e,
			name: r,
			order: i,
			states: {},
			total: 0
		});
		let o = Ae.includes(n.state) ? n.state : "other";
		a.states[o] = (a.states[o] ?? 0) + 1, a.total++;
	}
	return [...t.values()].sort((e, t) => e.order - t.order || e.name.localeCompare(t.name));
}
function Q({ title: e, headings: t, rows: n }) {
	return /* @__PURE__ */ (0, y.jsxs)("table", {
		"aria-label": e,
		className: "w-full border-collapse text-left text-xs",
		children: [/* @__PURE__ */ (0, y.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, y.jsx)("tr", { children: t.map((e) => /* @__PURE__ */ (0, y.jsx)("th", {
				className: "border-b border-border px-2 py-1.5 font-medium",
				children: e
			}, e)) })
		}), /* @__PURE__ */ (0, y.jsx)("tbody", { children: n.map((e) => /* @__PURE__ */ (0, y.jsx)("tr", {
			className: "border-b border-border",
			children: t.map((t, n) => /* @__PURE__ */ (0, y.jsx)("td", {
				className: `px-2 py-1.5${n === 0 ? " font-medium" : ""}`,
				children: e.cells[n]
			}, t))
		}, e.key)) })]
	});
}
function Me({ org: e } = {}) {
	let t = (0, v.useQuery)({
		queryKey: g.platform("substrate-inventory"),
		queryFn: ({ signal: e }) => _({
			url: "/api/platform/substrate/inventory",
			signal: e,
			context: "load substrate's inventory"
		})
	}), n = t.data && (e ? {
		...t.data,
		actors: t.data.actors.filter((t) => t.org?.org === e)
	} : t.data), r = n?.workers ?? [], i = (e) => r.reduce((t, n) => t + e(n), 0);
	return /* @__PURE__ */ (0, y.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, y.jsx)(h, { children: "Substrate inventory" }),
			t.error && /* @__PURE__ */ (0, y.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			n?.workersError && /* @__PURE__ */ (0, y.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: n.workersError
			}),
			n?.actorsError && /* @__PURE__ */ (0, y.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: n.actorsError
			}),
			n && !e && !n.workersError && /* @__PURE__ */ (0, y.jsxs)(y.Fragment, { children: [/* @__PURE__ */ (0, y.jsx)(o, { items: [
				{
					label: "Workers",
					value: `${r.filter((e) => e.state === "active").length} of ${r.length} workers active`
				},
				{
					label: "Actor slots",
					value: `${i((e) => e.allocated.actors)} of ${i((e) => e.capacity.actors)} actor slots used`
				},
				{
					label: "CPU",
					value: `${Z(i((e) => e.allocated.cpuMillicores) / 1e3)} of ${Z(i((e) => e.capacity.cpuMillicores) / 1e3)} cores allocated`
				},
				{
					label: "Memory",
					value: `${Z(i((e) => e.allocated.memoryBytes) / X)} of ${Z(i((e) => e.capacity.memoryBytes) / X)} GiB allocated`
				}
			] }), /* @__PURE__ */ (0, y.jsx)(Q, {
				title: "Substrate workers",
				headings: [
					"Worker",
					"Pool",
					"Node",
					"State",
					"Cores",
					"Memory (GiB)",
					"Actors"
				],
				rows: r.map((e) => ({
					key: e.name,
					cells: [
						e.name,
						e.pool,
						e.node,
						e.state,
						`${Z(e.allocated.cpuMillicores / 1e3)} / ${Z(e.capacity.cpuMillicores / 1e3)}`,
						`${Z(e.allocated.memoryBytes / X)} / ${Z(e.capacity.memoryBytes / X)}`,
						`${e.allocated.actors} / ${e.capacity.actors}`
					]
				}))
			})] }),
			n && !n.actorsError && (n.actors.length === 0 ? /* @__PURE__ */ (0, y.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "No actors in any atespace."
			}) : /* @__PURE__ */ (0, y.jsx)(Q, {
				title: "Substrate actors by owner",
				headings: [
					"Owner",
					"Running",
					"Suspended",
					"Crashed",
					"Other",
					"Total"
				],
				rows: je(n.actors).map((e) => ({
					key: e.key,
					cells: [
						e.name,
						...[...Ae, "other"].map((t) => String(e.states[t] ?? 0)),
						String(e.total)
					]
				}))
			}))
		]
	});
}
function Ne(e) {
	return e.clerkMembers === void 0 ? `${e.members}` : `${e.members} of ${e.clerkMembers}`;
}
function Pe(e) {
	return e.pushedRepos > 0 ? `${e.repos} (${e.pushedRepos} pushed)` : `${e.repos}`;
}
function Fe(e, t) {
	return e.inGavel ? t && e.clerkMembers === void 0 ? "Not in Clerk" : "" : "Clerk only";
}
function $() {
	return (0, v.useQuery)({
		queryKey: g.platform("tenants", 30),
		queryFn: ({ signal: e }) => _({
			url: "/api/platform/tenants?days=30",
			signal: e,
			context: "load tenants"
		})
	});
}
function Ie({ onSelect: e } = {}) {
	let t = $(), n = !t.data?.clerkError;
	return /* @__PURE__ */ (0, y.jsxs)("section", {
		className: "flex flex-col gap-2",
		children: [
			/* @__PURE__ */ (0, y.jsxs)(h, { children: ["Tenants", t.data ? ` · ${t.data.tenants.length}` : ""] }),
			t.error && /* @__PURE__ */ (0, y.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			t.data?.clerkError && /* @__PURE__ */ (0, y.jsx)("p", {
				role: "alert",
				className: "text-amber-600",
				children: t.data.clerkError
			}),
			!!t.data?.tenants.length && /* @__PURE__ */ (0, y.jsxs)("table", {
				className: "w-full border-collapse text-left text-xs",
				children: [/* @__PURE__ */ (0, y.jsx)("thead", {
					className: "text-muted-foreground",
					children: /* @__PURE__ */ (0, y.jsx)("tr", { children: [
						"Organization",
						"Members (gavel of Clerk)",
						"Repositories",
						"GitHub installs",
						"Runs (30d)",
						"Last run",
						"Storage",
						"Created",
						""
					].map((e) => /* @__PURE__ */ (0, y.jsx)("th", {
						className: "border-b border-border px-2 py-1.5 font-medium",
						children: e
					}, e)) })
				}), /* @__PURE__ */ (0, y.jsx)("tbody", { children: t.data.tenants.map((t) => /* @__PURE__ */ (0, y.jsxs)("tr", {
					className: "border-b border-border",
					children: [
						/* @__PURE__ */ (0, y.jsxs)("td", {
							className: "px-2 py-1.5",
							children: [t.id && e ? /* @__PURE__ */ (0, y.jsx)("button", {
								type: "button",
								className: "font-medium underline",
								onClick: () => e(t.id),
								children: t.name || t.clerkOrgId
							}) : /* @__PURE__ */ (0, y.jsx)("span", {
								className: "font-medium",
								children: t.name || t.clerkOrgId
							}), t.slug && /* @__PURE__ */ (0, y.jsx)("span", {
								className: "ml-1 text-muted-foreground",
								children: t.slug
							})]
						}),
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1.5",
							children: Ne(t)
						}),
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1.5",
							children: Pe(t)
						}),
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1.5",
							children: t.githubInstallations
						}),
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1.5",
							children: t.sandboxRuns
						}),
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: t.lastRunAt ? m(t.lastRunAt) : "—"
						}),
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1.5",
							children: t.storageBytes === void 0 ? "—" : `${c(t.storageBytes / 2 ** 30)} GiB`
						}),
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: p(t.createdAt)
						}),
						/* @__PURE__ */ (0, y.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: Fe(t, n)
						})
					]
				}, t.clerkOrgId)) })]
			})
		]
	});
}
// src/components/platform/OrganizationView.tsx
function Le({ org: e, onBack: t }) {
	let n = $(), r = n.data?.tenants.find((t) => t.id === e), i = r && /* @__PURE__ */ (0, y.jsxs)("section", {
		className: "flex flex-col gap-2",
		children: [/* @__PURE__ */ (0, y.jsxs)("h2", {
			className: "text-xl font-semibold",
			children: [
				r.name || r.clerkOrgId,
				" ",
				/* @__PURE__ */ (0, y.jsx)("span", {
					className: "text-xs font-normal text-muted-foreground",
					children: r.slug
				})
			]
		}), /* @__PURE__ */ (0, y.jsx)(o, { items: [
			{
				label: "Members",
				value: r.clerkMembers === void 0 ? `${r.members} members` : `${r.members} of ${r.clerkMembers} members`
			},
			{
				label: "Repositories",
				value: r.pushedRepos > 0 ? `${r.repos} repositories (${r.pushedRepos} pushed)` : `${r.repos} repositories`
			},
			{
				label: "GitHub",
				value: `${r.githubInstallations} GitHub installations`
			},
			{
				label: "Last run",
				value: r.lastRunAt ? `Last run ${m(r.lastRunAt)}` : "No runs in 30 days"
			}
		] })]
	});
	return /* @__PURE__ */ (0, y.jsx)(M, {
		header: /* @__PURE__ */ (0, y.jsxs)(y.Fragment, { children: [
			/* @__PURE__ */ (0, y.jsx)("button", {
				type: "button",
				className: "self-start text-xs underline text-muted-foreground",
				onClick: t,
				children: "All organizations"
			}),
			n.error && /* @__PURE__ */ (0, y.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: n.error.message
			}),
			n.data && !r && /* @__PURE__ */ (0, y.jsxs)("p", {
				role: "alert",
				className: "text-red-600",
				children: [
					"gavel has no organization ",
					e,
					" in this Clerk instance."
				]
			})
		] }),
		sections: r ? [
			{
				id: "summary",
				label: r.name || r.clerkOrgId,
				content: i
			},
			{
				id: "sandbox-size",
				label: "Sandbox size",
				content: /* @__PURE__ */ (0, y.jsx)(Te, { org: e })
			},
			{
				id: "usage-budgets",
				label: "Usage and budgets",
				content: /* @__PURE__ */ (0, y.jsx)(ne, { api: `/api/platform/orgs/${encodeURIComponent(e)}` })
			},
			{
				id: "sandbox-usage",
				label: "Sandbox usage",
				content: /* @__PURE__ */ (0, y.jsx)(ke, { org: e })
			},
			{
				id: "measured-usage",
				label: "Measured CPU and memory",
				content: /* @__PURE__ */ (0, y.jsx)(te, { org: e })
			},
			{
				id: "model-usage",
				label: "Model usage",
				content: /* @__PURE__ */ (0, y.jsx)(G, { org: e })
			},
			{
				id: "captain-history",
				label: "Captain history",
				content: /* @__PURE__ */ (0, y.jsx)(k, { org: e })
			},
			{
				id: "substrate-inventory",
				label: "Substrate inventory",
				content: /* @__PURE__ */ (0, y.jsx)(Me, { org: e })
			},
			{
				id: "github-app",
				label: "GitHub App",
				content: /* @__PURE__ */ (0, y.jsx)(A, { org: e })
			}
		] : []
	});
}
// src/components/platform/PlatformView.tsx
function Re({ selectedOrg: e, onSelectOrg: t }) {
	let n = (0, v.useQuery)(s());
	return n.error ? /* @__PURE__ */ (0, y.jsx)("p", {
		role: "alert",
		className: "p-4 text-sm text-red-600",
		children: n.error.message
	}) : n.data ? n.data.user?.platformAdmin ? e ? /* @__PURE__ */ (0, y.jsx)(Le, {
		org: e,
		onBack: () => t("")
	}) : /* @__PURE__ */ (0, y.jsx)(ze, { onSelectOrg: t }) : /* @__PURE__ */ (0, y.jsx)(Be, {}) : null;
}
function ze({ onSelectOrg: e }) {
	let t = R();
	return /* @__PURE__ */ (0, y.jsx)(M, { sections: [
		{
			id: "tenants",
			label: "Tenants",
			content: /* @__PURE__ */ (0, y.jsx)(Ie, { onSelect: e })
		},
		{
			id: "sandbox-usage",
			label: "Sandbox usage",
			content: /* @__PURE__ */ (0, y.jsx)(ke, {})
		},
		{
			id: "substrate-inventory",
			label: "Substrate inventory",
			content: /* @__PURE__ */ (0, y.jsx)(Me, {})
		},
		{
			id: "substrate-metrics",
			label: "Substrate metrics",
			content: /* @__PURE__ */ (0, y.jsx)(l, {})
		},
		{
			id: "model-usage",
			label: "Model usage",
			content: /* @__PURE__ */ (0, y.jsx)(G, {})
		},
		{
			id: "budgets",
			label: "Budgets",
			content: /* @__PURE__ */ (0, y.jsx)(oe, {})
		},
		{
			id: "captain-history",
			label: "Captain history",
			content: /* @__PURE__ */ (0, y.jsx)(k, {})
		},
		{
			id: "github-app",
			label: "GitHub App",
			content: /* @__PURE__ */ (0, y.jsx)(A, {})
		},
		{
			id: "infrastructure",
			label: "Infrastructure",
			content: /* @__PURE__ */ (0, y.jsx)(xe, {}),
			subsections: I(t.data)
		}
	] });
}
function Be() {
	return /* @__PURE__ */ (0, y.jsxs)("section", {
		className: "flex flex-col gap-3 p-4 text-sm",
		children: [
			/* @__PURE__ */ (0, y.jsx)("h2", {
				className: "text-base font-semibold",
				children: "Platform admins only"
			}),
			/* @__PURE__ */ (0, y.jsx)("p", { children: "The platform dashboard shows every organization's use of gavel, so only platform admins can open it." }),
			/* @__PURE__ */ (0, y.jsx)("p", { children: "To become one, add this to your user's public metadata in Clerk (Users → your user → Metadata):" }),
			/* @__PURE__ */ (0, y.jsx)("pre", {
				className: "self-start rounded border border-border bg-muted px-3 py-2 font-mono text-xs",
				children: "{ \"gavel_role\": \"platform_admin\" }"
			}),
			/* @__PURE__ */ (0, y.jsx)("p", {
				className: "text-muted-foreground",
				children: "gavel reads it within 5 minutes; reload this page then."
			})
		]
	});
}
export { Re as PlatformView };
