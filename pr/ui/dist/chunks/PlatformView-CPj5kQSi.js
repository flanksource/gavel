import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { l as n } from "./ErrorDetails-B4m_whN0.js";
import { t as r } from "./jsx-runtime-C0KsAkZQ.js";
import { t as i } from "./button-n0Hr0htD.js";
import { _ as a } from "./Tabs-CEM8BBl5.js";
import { a as o, c as s, di as c, i as l, l as u, o as d, p as f, r as p, s as m, t as h, u as g, zn as ee } from "./MeasuredUsagePanel-DTyxrtk3.js";
import { c as _, i as v, s as y } from "./query-BfUfAb5o.js";
// src/components/platform/BudgetsPanel.tsx
var b = n(), x = /* @__PURE__ */ e(r(), 1), S = new Intl.NumberFormat("en-US", {
	style: "currency",
	currency: "USD"
});
function te(e) {
	return Object.keys(e).sort().map((t) => `${t}=${e[t]}`).join(", ");
}
function ne(e, t) {
	let n = Math.round(e / t * 100);
	return e > t ? `${n}% · over budget` : `${n}%`;
}
var re = [
	"Rule",
	"Window",
	"Group",
	"Spent",
	"Budget",
	"Used"
];
function ie(e) {
	return e.flatMap((e) => {
		let t = e.windowStart ? `${e.window} since ${m(e.windowStart.slice(0, 10))}` : e.window, n = S.format(e.amountUSD);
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
				S.format(0),
				n,
				ne(0, e.amountUSD)
			]
		}] : e.groups.map((r) => {
			let i = te(r.values), a = `${e.id}/${i}`;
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
					S.format(r.spendUSD),
					n,
					ne(r.spendUSD, e.amountUSD)
				]
			};
		});
	});
}
function ae() {
	let e = (0, b.useQuery)({
		queryKey: _.platform("budgets"),
		queryFn: ({ signal: e }) => v({
			url: "/api/platform/budgets",
			signal: e,
			context: "load budgets"
		})
	}), t = e.data?.budgets;
	return /* @__PURE__ */ (0, x.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, x.jsx)(u, { children: "Budgets" }),
			e.error && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: e.error.message
			}),
			t && t.length === 0 && /* @__PURE__ */ (0, x.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "No budget rules. Add one with captain budget-rule create, or on captain serve's Budgets page."
			}),
			t && t.length > 0 && /* @__PURE__ */ (0, x.jsxs)("table", {
				"aria-label": "Budgets",
				className: "w-full border-collapse text-left text-xs",
				children: [/* @__PURE__ */ (0, x.jsx)("thead", {
					className: "text-muted-foreground",
					children: /* @__PURE__ */ (0, x.jsx)("tr", { children: re.map((e) => /* @__PURE__ */ (0, x.jsx)("th", {
						className: "border-b border-border px-2 py-1.5 font-medium",
						children: e
					}, e)) })
				}), /* @__PURE__ */ (0, x.jsx)("tbody", { children: ie(t).map((e) => /* @__PURE__ */ (0, x.jsx)("tr", {
					className: "border-b border-border",
					children: re.map((t, n) => /* @__PURE__ */ (0, x.jsx)("td", {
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
function oe({ data: e, series: t, unit: n }) {
	let { Bar: r, BarChart: i, CartesianGrid: a, Legend: o, ResponsiveContainer: c, Tooltip: u, XAxis: d, YAxis: f } = (0, w.use)(l()), p = Object.fromEntries(t.map((e) => [e.key, e.label]));
	return /* @__PURE__ */ (0, x.jsx)(c, {
		width: "100%",
		height: "100%",
		initialDimension: {
			width: 480,
			height: 192
		},
		children: /* @__PURE__ */ (0, x.jsxs)(i, {
			data: e,
			margin: {
				top: 4,
				right: 8,
				bottom: 0,
				left: 0
			},
			children: [
				/* @__PURE__ */ (0, x.jsx)(a, {
					vertical: !1,
					stroke: "currentColor",
					strokeOpacity: .15
				}),
				/* @__PURE__ */ (0, x.jsx)(d, {
					dataKey: "day",
					tickFormatter: s,
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, x.jsx)(f, {
					allowDecimals: !1,
					width: 36,
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, x.jsx)(u, {
					formatter: (e, t) => [`${Math.round(Number(e))} ${n}`, p[String(t)] ?? String(t)],
					cursor: { fillOpacity: .08 }
				}),
				/* @__PURE__ */ (0, x.jsx)(o, {
					formatter: (e) => /* @__PURE__ */ (0, x.jsx)("span", {
						className: "text-xs text-foreground",
						children: p[e] ?? e
					}),
					iconSize: 8
				}),
				t.map((e) => /* @__PURE__ */ (0, x.jsx)(r, {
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
	return /* @__PURE__ */ (0, x.jsxs)("figure", {
		className: "flex flex-col gap-1",
		children: [
			/* @__PURE__ */ (0, x.jsx)("figcaption", {
				className: "text-xs text-muted-foreground",
				children: e
			}),
			/* @__PURE__ */ (0, x.jsx)("div", {
				className: "h-48 text-muted-foreground",
				children: /* @__PURE__ */ (0, x.jsx)(w.Suspense, {
					fallback: null,
					children: /* @__PURE__ */ (0, x.jsx)(oe, {
						data: t,
						series: n,
						unit: r
					})
				})
			}),
			/* @__PURE__ */ (0, x.jsxs)("details", {
				className: "text-xs",
				children: [/* @__PURE__ */ (0, x.jsx)("summary", {
					className: "cursor-pointer text-muted-foreground",
					children: "Show as a table"
				}), /* @__PURE__ */ (0, x.jsxs)("table", {
					"aria-label": e,
					className: "mt-1 w-full border-collapse text-left",
					children: [/* @__PURE__ */ (0, x.jsx)("thead", {
						className: "text-muted-foreground",
						children: /* @__PURE__ */ (0, x.jsx)("tr", { children: [
							"Day",
							...n.map((e) => e.label),
							"Total"
						].map((e) => /* @__PURE__ */ (0, x.jsx)("th", {
							className: "border-b border-border px-2 py-1 font-medium",
							children: e
						}, e)) })
					}), /* @__PURE__ */ (0, x.jsx)("tbody", { children: t.map((e) => /* @__PURE__ */ (0, x.jsxs)("tr", {
						className: "border-b border-border",
						children: [
							/* @__PURE__ */ (0, x.jsx)("td", {
								className: "px-2 py-1 font-mono",
								children: m(e.day)
							}),
							n.map((t) => /* @__PURE__ */ (0, x.jsx)("td", {
								className: "px-2 py-1",
								children: Math.round(i(e, t.key))
							}, t.key)),
							/* @__PURE__ */ (0, x.jsx)("td", {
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
var D = 30, se = [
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
function ce(e) {
	return e === "succeeded" || e === "failed" || e === "cancelled" ? e : "active";
}
function le(e, t, n) {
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
		e && (e[ce(t.state)] += t.runs);
	}
	return [...r.values()];
}
function ue(e) {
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
function de(e) {
	let t = Object.entries(e.unhealthy).map(([e, t]) => `${t} ${e}`);
	return t.length ? `${e.live} (${t.join(", ")})` : String(e.live);
}
function O({ title: e, headings: t, rows: n }) {
	return /* @__PURE__ */ (0, x.jsxs)("table", {
		"aria-label": e,
		className: "w-full border-collapse text-left text-xs",
		children: [/* @__PURE__ */ (0, x.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, x.jsx)("tr", { children: t.map((e) => /* @__PURE__ */ (0, x.jsx)("th", {
				className: "border-b border-border px-2 py-1.5 font-medium",
				children: e
			}, e)) })
		}), /* @__PURE__ */ (0, x.jsx)("tbody", { children: n.map((e) => /* @__PURE__ */ (0, x.jsx)("tr", {
			className: "border-b border-border",
			children: t.map((t, n) => /* @__PURE__ */ (0, x.jsx)("td", {
				className: "px-2 py-1.5",
				children: e.cells[n]
			}, t))
		}, e.key)) })]
	});
}
function k({ org: e } = {}) {
	let t = (0, b.useQuery)({
		queryKey: _.platform("captain-history", D),
		queryFn: ({ signal: e }) => v({
			url: `/api/platform/captain-history?days=${D}`,
			signal: e,
			context: "load Captain's history"
		})
	}), n = t.data && (e ? {
		days: t.data.days.filter((t) => t.org === e),
		failures: t.data.failures.filter((t) => t.org === e),
		live: t.data.live.filter((t) => t.org === e)
	} : t.data), r = n?.days.reduce((e, t) => e + t.runs, 0) ?? 0, i = n?.days.filter((e) => e.state === "failed").reduce((e, t) => e + t.runs, 0) ?? 0, a = n?.days.reduce((e, t) => e + t.runSeconds, 0) ?? 0, o = n?.live.reduce((e, t) => e + t.sessions, 0) ?? 0, s = n?.live.filter((e) => e.health !== "healthy").reduce((e, t) => e + t.sessions, 0) ?? 0;
	return /* @__PURE__ */ (0, x.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, x.jsxs)(u, { children: [
				"Captain history · ",
				D,
				" days"
			] }),
			t.error && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			n && /* @__PURE__ */ (0, x.jsxs)(x.Fragment, { children: [
				/* @__PURE__ */ (0, x.jsx)(c, { items: [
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
						value: s ? `${o} sessions live, ${s} not healthy` : `${o} sessions live`
					}
				] }),
				/* @__PURE__ */ (0, x.jsx)(T, {
					title: "Prompt runs per day",
					data: le(n.days, D, /* @__PURE__ */ new Date()),
					series: se,
					unit: "runs"
				}),
				/* @__PURE__ */ (0, x.jsx)(O, {
					title: "Captain runs by organization",
					headings: [
						"Organization",
						"Runs",
						"Failed",
						"Run time",
						"Live sessions"
					],
					rows: ue(n).map((e) => ({
						key: e.key,
						cells: [
							e.name,
							String(e.runs),
							String(e.failed),
							C(e.seconds),
							de(e)
						]
					}))
				}),
				n.failures.length > 0 && /* @__PURE__ */ (0, x.jsx)(O, {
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
							d(e.createdAt),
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
function fe(e) {
	return e.rateLimitError ? e.rateLimitError : e.rateLimit ? `${e.rateLimit.remaining} of ${e.rateLimit.limit} left` : "—";
}
function pe(e) {
	return e.uninstalled ? "Uninstalled from GitHub" : e.suspendedAt ? `Suspended ${o(e.suspendedAt)}` : "";
}
function A({ org: e } = {}) {
	let t = (0, b.useQuery)({
		queryKey: _.platform("github"),
		queryFn: ({ signal: e }) => v({
			url: "/api/platform/github",
			signal: e,
			context: "load the GitHub App"
		})
	}), n = t.data && (e ? {
		...t.data,
		installations: t.data.installations.filter((t) => t.org?.id === e)
	} : t.data), r = n?.installations.filter((e) => e.org).length ?? 0, i = n?.installations.filter((e) => e.suspendedAt).length ?? 0;
	return /* @__PURE__ */ (0, x.jsxs)("section", {
		className: "flex flex-col gap-2",
		children: [
			/* @__PURE__ */ (0, x.jsx)(u, { children: n ? `GitHub App ${n.app.slug} · ${n.installations.length} installations, ${r} linked, ${i} suspended` : "GitHub App" }),
			t.error && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			n?.githubError && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-amber-600",
				children: n.githubError
			}),
			!!n?.installations.length && /* @__PURE__ */ (0, x.jsxs)("table", {
				className: "w-full border-collapse text-left text-xs",
				children: [/* @__PURE__ */ (0, x.jsx)("thead", {
					className: "text-muted-foreground",
					children: /* @__PURE__ */ (0, x.jsx)("tr", { children: [
						"Account",
						"Organization",
						"Repositories",
						"Rate limit",
						"State",
						"Installed"
					].map((e) => /* @__PURE__ */ (0, x.jsx)("th", {
						className: "border-b border-border px-2 py-1.5 font-medium",
						children: e
					}, e)) })
				}), /* @__PURE__ */ (0, x.jsx)("tbody", { children: n.installations.map((e) => /* @__PURE__ */ (0, x.jsxs)("tr", {
					className: "border-b border-border",
					children: [
						/* @__PURE__ */ (0, x.jsx)("td", {
							className: "px-2 py-1.5 font-medium",
							title: e.accountType,
							children: e.account
						}),
						/* @__PURE__ */ (0, x.jsx)("td", {
							className: "px-2 py-1.5",
							children: e.org ? e.org.name || e.org.slug : "Not linked"
						}),
						/* @__PURE__ */ (0, x.jsx)("td", {
							className: "px-2 py-1.5",
							children: e.repos
						}),
						/* @__PURE__ */ (0, x.jsx)("td", {
							className: `px-2 py-1.5 ${e.rateLimitError ? "text-red-600" : ""}`,
							children: fe(e)
						}),
						/* @__PURE__ */ (0, x.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: pe(e)
						}),
						/* @__PURE__ */ (0, x.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: e.createdAt ? o(e.createdAt) : "—"
						})
					]
				}, e.id)) })]
			})
		]
	});
}
// src/components/platform/PlatformSections.tsx
var me = 16;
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
			n && n.getBoundingClientRect().top - t <= me && (r = e.id);
		}
		i(r);
	}, u = () => {
		s.current = null;
	};
	return /* @__PURE__ */ (0, x.jsxs)("div", {
		className: "flex h-full min-h-0 text-sm",
		children: [/* @__PURE__ */ (0, x.jsx)("nav", {
			"aria-label": "Platform sections",
			className: "hidden w-48 shrink-0 flex-col gap-0.5 overflow-y-auto border-r border-border p-2 md:flex",
			children: n.map((e) => /* @__PURE__ */ (0, x.jsx)("button", {
				type: "button",
				"data-depth": e.depth,
				"aria-current": e.id === a,
				onClick: () => c(e.id),
				className: `rounded py-1.5 pr-2 text-left hover:bg-muted ${e.depth ? "pl-6 text-xs" : "pl-2"} ${e.id === a ? "bg-primary/10 font-medium" : ""}`,
				children: e.label
			}, e.id))
		}), /* @__PURE__ */ (0, x.jsxs)("div", {
			ref: o,
			"data-testid": "platform-sections-scroll",
			onScroll: l,
			onWheel: u,
			onTouchStart: u,
			onKeyDown: u,
			className: "flex min-w-0 flex-1 flex-col gap-8 overflow-y-auto p-4",
			children: [t, e.map((e) => /* @__PURE__ */ (0, x.jsx)("div", {
				id: j(e.id),
				className: "scroll-mt-4",
				children: e.content
			}, e.id))]
		})]
	});
}
// src/components/platform/InfrastructurePanel.tsx
function he(e) {
	return {
		healthy: "success",
		unhealthy: "danger",
		warning: "warning"
	}[e] ?? "neutral";
}
function ge(e) {
	return {
		critical: "danger",
		high: "danger",
		medium: "warning",
		low: "info"
	}[e] ?? "neutral";
}
var _e = "text-foreground dark:text-foreground";
function ve({ cell: e }) {
	return e.tone ? e.text ? /* @__PURE__ */ (0, x.jsx)(a, {
		tone: e.tone,
		variant: "soft",
		size: "sm",
		className: _e,
		children: e.text
	}) : null : e.href ? /* @__PURE__ */ (0, x.jsx)("a", {
		className: "underline",
		href: e.href,
		target: "_blank",
		rel: "noreferrer",
		children: e.text
	}) : /* @__PURE__ */ (0, x.jsx)(x.Fragment, { children: e.text });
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
	return e ? d(e) : "—";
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
function ye(e, t) {
	return e.type.localeCompare(t.type) || e.name.localeCompare(t.name);
}
function L({ label: e, error: t, empty: n, headings: r, rows: i }) {
	return t ? /* @__PURE__ */ (0, x.jsx)("p", {
		role: "alert",
		className: "text-red-600",
		children: t
	}) : i.length === 0 ? /* @__PURE__ */ (0, x.jsx)("p", {
		className: "text-xs text-muted-foreground",
		children: n
	}) : /* @__PURE__ */ (0, x.jsxs)("table", {
		"aria-label": e,
		className: "w-full border-collapse text-left text-xs",
		children: [/* @__PURE__ */ (0, x.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, x.jsx)("tr", { children: r.map((e) => /* @__PURE__ */ (0, x.jsx)("th", {
				className: "border-b border-border px-2 py-1.5 font-medium",
				children: e
			}, e)) })
		}), /* @__PURE__ */ (0, x.jsx)("tbody", { children: i.map((e) => /* @__PURE__ */ (0, x.jsx)("tr", {
			className: "border-b border-border",
			children: r.map((t, n) => /* @__PURE__ */ (0, x.jsx)("td", {
				className: "px-2 py-1.5",
				children: /* @__PURE__ */ (0, x.jsx)(ve, { cell: e.cells[n] })
			}, t))
		}, e.id)) })]
	});
}
function R() {
	return (0, b.useQuery)({
		queryKey: _.platform("infrastructure"),
		queryFn: ({ signal: e }) => v({
			url: "/api/platform/infrastructure",
			signal: e,
			context: "load gavel's infrastructure"
		})
	});
}
function be() {
	let e = R(), t = e.data, n = new Set(I(t).map((e) => e.id)), r = (e) => ({
		text: e.health || "unknown",
		tone: he(e.health ?? "")
	}), i = t?.missionControl.replace(/\/api\/?$/, "") ?? "", a = (e) => `${i}/catalog/${encodeURIComponent(e)}`;
	return /* @__PURE__ */ (0, x.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, x.jsxs)(u, { children: ["Infrastructure", t && /* @__PURE__ */ (0, x.jsxs)(x.Fragment, { children: [" · ", /* @__PURE__ */ (0, x.jsx)("a", {
				className: "underline",
				href: i,
				target: "_blank",
				rel: "noreferrer",
				children: t.missionControl
			})] })] }),
			e.error && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: e.error.message
			}),
			t && /* @__PURE__ */ (0, x.jsxs)(x.Fragment, { children: [
				/* @__PURE__ */ (0, x.jsx)(c, { items: [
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
				/* @__PURE__ */ (0, x.jsxs)("div", {
					id: j("infrastructure-catalog"),
					className: "flex scroll-mt-4 flex-col gap-2",
					children: [/* @__PURE__ */ (0, x.jsx)(g, { children: "Catalog" }), /* @__PURE__ */ (0, x.jsx)(L, {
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
						rows: [...t.configs].sort(ye).map((e) => ({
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
				n.has("infrastructure-checks") && /* @__PURE__ */ (0, x.jsxs)("div", {
					id: j("infrastructure-checks"),
					className: "flex scroll-mt-4 flex-col gap-2",
					children: [/* @__PURE__ */ (0, x.jsx)(g, { children: "Health checks" }), /* @__PURE__ */ (0, x.jsx)(L, {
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
				/* @__PURE__ */ (0, x.jsxs)("div", {
					id: j("infrastructure-changes"),
					className: "flex scroll-mt-4 flex-col gap-2",
					children: [/* @__PURE__ */ (0, x.jsx)(g, { children: "Changes" }), /* @__PURE__ */ (0, x.jsx)(L, {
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
									tone: ge(e.severity ?? "")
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
function xe(e, t, n) {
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
	return /* @__PURE__ */ (0, x.jsxs)("table", {
		"aria-label": e,
		className: "w-full border-collapse text-left text-xs",
		children: [/* @__PURE__ */ (0, x.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, x.jsx)("tr", { children: [
				...t,
				"Calls",
				"Tokens",
				"Cost"
			].map((e) => /* @__PURE__ */ (0, x.jsx)("th", {
				className: "border-b border-border px-2 py-1.5 font-medium",
				children: e
			}, e)) })
		}), /* @__PURE__ */ (0, x.jsx)("tbody", { children: n.map(({ cells: e, share: n }) => /* @__PURE__ */ (0, x.jsxs)("tr", {
			className: "border-b border-border",
			children: [
				t.map((t, n) => /* @__PURE__ */ (0, x.jsx)("td", {
					className: `px-2 py-1.5${n === 0 ? " font-medium" : ""}`,
					children: e[n]
				}, t)),
				/* @__PURE__ */ (0, x.jsx)("td", {
					className: "px-2 py-1.5",
					children: V.format(n.calls)
				}),
				/* @__PURE__ */ (0, x.jsx)("td", {
					className: "px-2 py-1.5",
					children: V.format(n.tokens)
				}),
				/* @__PURE__ */ (0, x.jsx)("td", {
					className: "px-2 py-1.5",
					children: B.format(n.costUSD)
				})
			]
		}, n.key)) })]
	});
}
function Se({ data: e }) {
	let { Bar: t, BarChart: n, CartesianGrid: r, ResponsiveContainer: i, Tooltip: a, XAxis: o, YAxis: c } = (0, w.use)(l());
	return /* @__PURE__ */ (0, x.jsx)(i, {
		width: "100%",
		height: "100%",
		initialDimension: {
			width: 480,
			height: 192
		},
		children: /* @__PURE__ */ (0, x.jsxs)(n, {
			data: e,
			margin: {
				top: 4,
				right: 8,
				bottom: 0,
				left: 0
			},
			children: [
				/* @__PURE__ */ (0, x.jsx)(r, {
					vertical: !1,
					stroke: "currentColor",
					strokeOpacity: .15
				}),
				/* @__PURE__ */ (0, x.jsx)(o, {
					dataKey: "day",
					tickFormatter: s,
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, x.jsx)(c, {
					width: 44,
					tickFormatter: (e) => B.format(e),
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, x.jsx)(a, {
					formatter: (e) => [B.format(Number(e)), "Spent"],
					cursor: { fillOpacity: .08 }
				}),
				/* @__PURE__ */ (0, x.jsx)(t, {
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
function Ce({ data: e }) {
	let t = "Model spend per day (USD)";
	return /* @__PURE__ */ (0, x.jsxs)("figure", {
		className: "flex flex-col gap-1",
		children: [
			/* @__PURE__ */ (0, x.jsx)("figcaption", {
				className: "text-xs text-muted-foreground",
				children: t
			}),
			/* @__PURE__ */ (0, x.jsx)("div", {
				className: "h-48 text-muted-foreground",
				children: /* @__PURE__ */ (0, x.jsx)(w.Suspense, {
					fallback: null,
					children: /* @__PURE__ */ (0, x.jsx)(Se, { data: e })
				})
			}),
			/* @__PURE__ */ (0, x.jsxs)("details", {
				className: "text-xs",
				children: [/* @__PURE__ */ (0, x.jsx)("summary", {
					className: "cursor-pointer text-muted-foreground",
					children: "Show as a table"
				}), /* @__PURE__ */ (0, x.jsxs)("table", {
					"aria-label": t,
					className: "mt-1 w-full border-collapse text-left",
					children: [/* @__PURE__ */ (0, x.jsx)("thead", {
						className: "text-muted-foreground",
						children: /* @__PURE__ */ (0, x.jsx)("tr", { children: ["Day", "Spent"].map((e) => /* @__PURE__ */ (0, x.jsx)("th", {
							className: "border-b border-border px-2 py-1 font-medium",
							children: e
						}, e)) })
					}), /* @__PURE__ */ (0, x.jsx)("tbody", { children: e.map((e) => /* @__PURE__ */ (0, x.jsxs)("tr", {
						className: "border-b border-border",
						children: [/* @__PURE__ */ (0, x.jsx)("td", {
							className: "px-2 py-1 font-mono",
							children: m(e.day)
						}), /* @__PURE__ */ (0, x.jsx)("td", {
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
	let t = (0, b.useQuery)({
		queryKey: _.platform("model-usage", z),
		queryFn: ({ signal: e }) => v({
			url: `/api/platform/model-usage?days=${z}`,
			signal: e,
			context: "load model usage"
		})
	}), n = (t.data?.days ?? []).filter((t) => !e || t.org === e), r = n.reduce((e, t) => e + t.costUSD, 0), i = n.reduce((e, t) => e + t.calls, 0), a = n.reduce((e, t) => e + H(t), 0), o = n.reduce((e, t) => e + t.otherCurrencyCalls, 0), s = U(n, (e) => e.org ?? "", (e) => ({
		key: e.org ?? "",
		name: e.orgName || "Unattributed"
	})), l = U(n, (e) => `${e.provider}/${e.model}`, (e) => ({
		key: `${e.provider}/${e.model}`,
		name: e.model,
		provider: e.provider
	}));
	return /* @__PURE__ */ (0, x.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, x.jsxs)(u, { children: [
				"Model usage · ",
				z,
				" days"
			] }),
			t.error && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			t.data && /* @__PURE__ */ (0, x.jsxs)(x.Fragment, { children: [
				/* @__PURE__ */ (0, x.jsx)(c, { items: [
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
				o > 0 && /* @__PURE__ */ (0, x.jsx)("p", {
					role: "status",
					className: "text-xs text-muted-foreground",
					children: o === 1 ? "1 call was priced in another currency: its tokens count, its cost isn't in these totals." : `${V.format(o)} calls were priced in another currency: their tokens count, their cost isn't in these totals.`
				}),
				/* @__PURE__ */ (0, x.jsx)(Ce, { data: xe(n, z, /* @__PURE__ */ new Date()) }),
				/* @__PURE__ */ (0, x.jsxs)("div", {
					className: "grid gap-4 lg:grid-cols-2",
					children: [/* @__PURE__ */ (0, x.jsx)(W, {
						title: "Model spend by organization",
						first: ["Organization"],
						rows: s.map((e) => ({
							cells: [e.name],
							share: e
						}))
					}), /* @__PURE__ */ (0, x.jsx)(W, {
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
var K = 2 ** 30, q = "w-28 rounded border border-border bg-background px-2 py-1 text-sm";
function we(e) {
	return String(Number(e.toFixed(2)));
}
function J(e) {
	return `${we(e.cpuMillicores / 1e3)} CPU · ${we(e.memoryBytes / K)} GiB`;
}
function Te(e) {
	return e instanceof Error ? e.message : String(e);
}
function Ee({ org: e }) {
	let t = `/api/platform/orgs/${encodeURIComponent(e)}/sandbox-size`, n = _.platform(`orgs/${e}/sandbox-size`), r = (0, b.useQueryClient)(), a = (0, b.useQuery)({
		queryKey: n,
		queryFn: ({ signal: e }) => v({
			url: t,
			signal: e,
			context: "load the organization's sandbox size"
		})
	}), [o, s] = (0, w.useState)(""), [c, l] = (0, w.useState)(""), d = (e) => r.setQueryData(n, e), f = (0, b.useMutation)({
		mutationFn: () => y({
			url: t,
			method: "PUT",
			context: "save the sandbox size",
			body: {
				cpuMillicores: Math.round(Number(o) * 1e3),
				memoryBytes: Math.round(Number(c) * K)
			}
		}),
		onSuccess: d
	}), p = (0, b.useMutation)({
		mutationFn: () => y({
			url: t,
			method: "DELETE",
			context: "return to the default sandbox size"
		}),
		onSuccess: d
	}), m = a.data, h = a.error ?? f.error ?? p.error;
	return /* @__PURE__ */ (0, x.jsxs)("section", {
		className: "flex flex-col gap-3 text-sm",
		children: [
			/* @__PURE__ */ (0, x.jsx)(u, { children: "Sandbox size" }),
			/* @__PURE__ */ (0, x.jsx)("p", {
				className: "text-muted-foreground",
				children: "The CPU and memory substrate gives each of this organization's sandbox environments, and holds it to. Runs started from now on get the new size; runs already going keep theirs."
			}),
			m && /* @__PURE__ */ (0, x.jsxs)(x.Fragment, { children: [
				m.size ? /* @__PURE__ */ (0, x.jsx)("p", { children: `${J(m.size)} per environment, set for this organization` }) : m.default && /* @__PURE__ */ (0, x.jsx)("p", { children: `${J(m.default)} per environment, the default` }),
				m.size && m.default && /* @__PURE__ */ (0, x.jsx)("p", {
					className: "text-muted-foreground",
					children: `The default is ${J(m.default)}.`
				}),
				m.defaultError && /* @__PURE__ */ (0, x.jsx)("p", {
					className: "text-muted-foreground",
					children: `gavel couldn't read the default: ${m.defaultError}`
				}),
				/* @__PURE__ */ (0, x.jsxs)("form", {
					className: "flex flex-wrap items-end gap-3",
					onSubmit: (e) => {
						e.preventDefault(), f.mutate();
					},
					children: [
						/* @__PURE__ */ (0, x.jsxs)("label", {
							className: "flex flex-col gap-1",
							children: [/* @__PURE__ */ (0, x.jsx)("span", { children: "CPU (cores)" }), /* @__PURE__ */ (0, x.jsx)("input", {
								className: q,
								type: "number",
								min: "0.1",
								step: "0.1",
								value: o,
								onChange: (e) => s(e.target.value)
							})]
						}),
						/* @__PURE__ */ (0, x.jsxs)("label", {
							className: "flex flex-col gap-1",
							children: [/* @__PURE__ */ (0, x.jsx)("span", { children: "Memory (GiB)" }), /* @__PURE__ */ (0, x.jsx)("input", {
								className: q,
								type: "number",
								min: "0.25",
								step: "0.25",
								value: c,
								onChange: (e) => l(e.target.value)
							})]
						}),
						/* @__PURE__ */ (0, x.jsx)(i, {
							type: "submit",
							disabled: f.isPending || !o || !c,
							children: "Save size"
						}),
						m.size && /* @__PURE__ */ (0, x.jsx)(i, {
							type: "button",
							variant: "ghost",
							disabled: p.isPending,
							onClick: () => p.mutate(),
							children: "Use the default"
						})
					]
				})
			] }),
			h && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: Te(h)
			})
		]
	});
}
// src/components/platform/SandboxUsagePanel.tsx
var Y = 30, De = [
	"test",
	"lint",
	"push-check",
	"agent"
], Oe = new Set(De);
function ke(e) {
	return Oe.has(e);
}
function Ae(e, t, n, r) {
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
		e && ke(t.kind) && (e[t.kind] += r(t));
	}
	return [...i.values()];
}
function je(e) {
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
var Me = De.map((e) => ({
	key: e,
	label: f[e] ?? e,
	color: `var(--kind-${e})`
}));
function Ne({ org: e } = {}) {
	let t = (0, b.useQuery)({
		queryKey: _.platform("sandbox-runs", Y),
		queryFn: ({ signal: e }) => v({
			url: `/api/platform/sandbox-runs?days=${Y}`,
			signal: e,
			context: "load sandbox usage"
		})
	}), n = t.data && (e ? {
		days: t.data.days.filter((t) => t.org === e),
		active: t.data.active.filter((t) => t.org === e)
	} : t.data), r = n?.days.reduce((e, t) => e + t.runs, 0) ?? 0, i = n?.days.filter((e) => e.status === "failed").reduce((e, t) => e + t.runs, 0) ?? 0, a = n?.days.reduce((e, t) => e + t.runSeconds, 0) ?? 0, o = n?.active.reduce((e, t) => e + t.runs, 0) ?? 0, s = /* @__PURE__ */ new Date();
	return /* @__PURE__ */ (0, x.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, x.jsxs)(u, { children: [
				"Sandbox usage · ",
				Y,
				" days"
			] }),
			t.error && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			n && /* @__PURE__ */ (0, x.jsxs)(x.Fragment, { children: [
				/* @__PURE__ */ (0, x.jsx)(c, { items: [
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
						value: `${o} active now`
					}
				] }),
				/* @__PURE__ */ (0, x.jsxs)("div", {
					className: "grid gap-4 lg:grid-cols-2",
					children: [/* @__PURE__ */ (0, x.jsx)(T, {
						title: "Runs per day",
						data: Ae(n.days, Y, s, (e) => e.runs),
						series: Me,
						unit: "runs"
					}), /* @__PURE__ */ (0, x.jsx)(T, {
						title: "Sandbox minutes per day",
						data: Ae(n.days, Y, s, (e) => e.runSeconds / 60),
						series: Me,
						unit: "min"
					})]
				}),
				/* @__PURE__ */ (0, x.jsxs)("table", {
					className: "w-full border-collapse text-left text-xs",
					children: [/* @__PURE__ */ (0, x.jsx)("thead", {
						className: "text-muted-foreground",
						children: /* @__PURE__ */ (0, x.jsx)("tr", { children: [
							"Organization",
							"Runs",
							"Failed",
							"Sandbox time",
							"Active now"
						].map((e) => /* @__PURE__ */ (0, x.jsx)("th", {
							className: "border-b border-border px-2 py-1.5 font-medium",
							children: e
						}, e)) })
					}), /* @__PURE__ */ (0, x.jsx)("tbody", { children: je(n).map((e) => /* @__PURE__ */ (0, x.jsxs)("tr", {
						className: "border-b border-border",
						children: [
							/* @__PURE__ */ (0, x.jsx)("td", {
								className: "px-2 py-1.5 font-medium",
								children: e.name
							}),
							/* @__PURE__ */ (0, x.jsx)("td", {
								className: "px-2 py-1.5",
								children: e.runs
							}),
							/* @__PURE__ */ (0, x.jsx)("td", {
								className: "px-2 py-1.5",
								children: e.failed
							}),
							/* @__PURE__ */ (0, x.jsx)("td", {
								className: "px-2 py-1.5",
								children: C(e.seconds)
							}),
							/* @__PURE__ */ (0, x.jsx)("td", {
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
var Pe = [
	"running",
	"suspended",
	"crashed"
];
function Fe(e) {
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
		let o = Pe.includes(n.state) ? n.state : "other";
		a.states[o] = (a.states[o] ?? 0) + 1, a.total++;
	}
	return [...t.values()].sort((e, t) => e.order - t.order || e.name.localeCompare(t.name));
}
function Q({ title: e, headings: t, rows: n }) {
	return /* @__PURE__ */ (0, x.jsxs)("table", {
		"aria-label": e,
		className: "w-full border-collapse text-left text-xs",
		children: [/* @__PURE__ */ (0, x.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, x.jsx)("tr", { children: t.map((e) => /* @__PURE__ */ (0, x.jsx)("th", {
				className: "border-b border-border px-2 py-1.5 font-medium",
				children: e
			}, e)) })
		}), /* @__PURE__ */ (0, x.jsx)("tbody", { children: n.map((e) => /* @__PURE__ */ (0, x.jsx)("tr", {
			className: "border-b border-border",
			children: t.map((t, n) => /* @__PURE__ */ (0, x.jsx)("td", {
				className: `px-2 py-1.5${n === 0 ? " font-medium" : ""}`,
				children: e.cells[n]
			}, t))
		}, e.key)) })]
	});
}
function Ie({ org: e } = {}) {
	let t = (0, b.useQuery)({
		queryKey: _.platform("substrate-inventory"),
		queryFn: ({ signal: e }) => v({
			url: "/api/platform/substrate/inventory",
			signal: e,
			context: "load substrate's inventory"
		})
	}), n = t.data && (e ? {
		...t.data,
		actors: t.data.actors.filter((t) => t.org?.org === e)
	} : t.data), r = n?.workers ?? [], i = (e) => r.reduce((t, n) => t + e(n), 0);
	return /* @__PURE__ */ (0, x.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, x.jsx)(u, { children: "Substrate inventory" }),
			t.error && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			n?.workersError && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: n.workersError
			}),
			n?.actorsError && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: n.actorsError
			}),
			n && !e && !n.workersError && /* @__PURE__ */ (0, x.jsxs)(x.Fragment, { children: [/* @__PURE__ */ (0, x.jsx)(c, { items: [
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
			] }), /* @__PURE__ */ (0, x.jsx)(Q, {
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
			n && !n.actorsError && (n.actors.length === 0 ? /* @__PURE__ */ (0, x.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "No actors in any atespace."
			}) : /* @__PURE__ */ (0, x.jsx)(Q, {
				title: "Substrate actors by owner",
				headings: [
					"Owner",
					"Running",
					"Suspended",
					"Crashed",
					"Other",
					"Total"
				],
				rows: Fe(n.actors).map((e) => ({
					key: e.key,
					cells: [
						e.name,
						...[...Pe, "other"].map((t) => String(e.states[t] ?? 0)),
						String(e.total)
					]
				}))
			}))
		]
	});
}
function Le(e) {
	return e.clerkMembers === void 0 ? `${e.members}` : `${e.members} of ${e.clerkMembers}`;
}
function Re(e) {
	return e.pushedRepos > 0 ? `${e.repos} (${e.pushedRepos} pushed)` : `${e.repos}`;
}
function ze(e, t) {
	return e.inGavel ? t && e.clerkMembers === void 0 ? "Not in Clerk" : "" : "Clerk only";
}
function $() {
	return (0, b.useQuery)({
		queryKey: _.platform("tenants", 30),
		queryFn: ({ signal: e }) => v({
			url: "/api/platform/tenants?days=30",
			signal: e,
			context: "load tenants"
		})
	});
}
function Be({ onSelect: e } = {}) {
	let t = $(), n = !t.data?.clerkError;
	return /* @__PURE__ */ (0, x.jsxs)("section", {
		className: "flex flex-col gap-2",
		children: [
			/* @__PURE__ */ (0, x.jsxs)(u, { children: ["Tenants", t.data ? ` · ${t.data.tenants.length}` : ""] }),
			t.error && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			t.data?.clerkError && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-amber-600",
				children: t.data.clerkError
			}),
			!!t.data?.tenants.length && /* @__PURE__ */ (0, x.jsxs)("table", {
				className: "w-full border-collapse text-left text-xs",
				children: [/* @__PURE__ */ (0, x.jsx)("thead", {
					className: "text-muted-foreground",
					children: /* @__PURE__ */ (0, x.jsx)("tr", { children: [
						"Organization",
						"Members (gavel of Clerk)",
						"Repositories",
						"GitHub installs",
						"Runs (30d)",
						"Last run",
						"Created",
						""
					].map((e) => /* @__PURE__ */ (0, x.jsx)("th", {
						className: "border-b border-border px-2 py-1.5 font-medium",
						children: e
					}, e)) })
				}), /* @__PURE__ */ (0, x.jsx)("tbody", { children: t.data.tenants.map((t) => /* @__PURE__ */ (0, x.jsxs)("tr", {
					className: "border-b border-border",
					children: [
						/* @__PURE__ */ (0, x.jsxs)("td", {
							className: "px-2 py-1.5",
							children: [t.id && e ? /* @__PURE__ */ (0, x.jsx)("button", {
								type: "button",
								className: "font-medium underline",
								onClick: () => e(t.id),
								children: t.name || t.clerkOrgId
							}) : /* @__PURE__ */ (0, x.jsx)("span", {
								className: "font-medium",
								children: t.name || t.clerkOrgId
							}), t.slug && /* @__PURE__ */ (0, x.jsx)("span", {
								className: "ml-1 text-muted-foreground",
								children: t.slug
							})]
						}),
						/* @__PURE__ */ (0, x.jsx)("td", {
							className: "px-2 py-1.5",
							children: Le(t)
						}),
						/* @__PURE__ */ (0, x.jsx)("td", {
							className: "px-2 py-1.5",
							children: Re(t)
						}),
						/* @__PURE__ */ (0, x.jsx)("td", {
							className: "px-2 py-1.5",
							children: t.githubInstallations
						}),
						/* @__PURE__ */ (0, x.jsx)("td", {
							className: "px-2 py-1.5",
							children: t.sandboxRuns
						}),
						/* @__PURE__ */ (0, x.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: t.lastRunAt ? d(t.lastRunAt) : "—"
						}),
						/* @__PURE__ */ (0, x.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: o(t.createdAt)
						}),
						/* @__PURE__ */ (0, x.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: ze(t, n)
						})
					]
				}, t.clerkOrgId)) })]
			})
		]
	});
}
// src/components/platform/OrganizationView.tsx
function Ve({ org: e, onBack: t }) {
	let n = $(), r = n.data?.tenants.find((t) => t.id === e), i = r && /* @__PURE__ */ (0, x.jsxs)("section", {
		className: "flex flex-col gap-2",
		children: [/* @__PURE__ */ (0, x.jsxs)("h2", {
			className: "text-xl font-semibold",
			children: [
				r.name || r.clerkOrgId,
				" ",
				/* @__PURE__ */ (0, x.jsx)("span", {
					className: "text-xs font-normal text-muted-foreground",
					children: r.slug
				})
			]
		}), /* @__PURE__ */ (0, x.jsx)(c, { items: [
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
				value: r.lastRunAt ? `Last run ${d(r.lastRunAt)}` : "No runs in 30 days"
			}
		] })]
	});
	return /* @__PURE__ */ (0, x.jsx)(M, {
		header: /* @__PURE__ */ (0, x.jsxs)(x.Fragment, { children: [
			/* @__PURE__ */ (0, x.jsx)("button", {
				type: "button",
				className: "self-start text-xs underline text-muted-foreground",
				onClick: t,
				children: "All organizations"
			}),
			n.error && /* @__PURE__ */ (0, x.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: n.error.message
			}),
			n.data && !r && /* @__PURE__ */ (0, x.jsxs)("p", {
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
				content: /* @__PURE__ */ (0, x.jsx)(Ee, { org: e })
			},
			{
				id: "sandbox-usage",
				label: "Sandbox usage",
				content: /* @__PURE__ */ (0, x.jsx)(Ne, { org: e })
			},
			{
				id: "measured-usage",
				label: "Measured CPU and memory",
				content: /* @__PURE__ */ (0, x.jsx)(h, { org: e })
			},
			{
				id: "model-usage",
				label: "Model usage",
				content: /* @__PURE__ */ (0, x.jsx)(G, { org: e })
			},
			{
				id: "captain-history",
				label: "Captain history",
				content: /* @__PURE__ */ (0, x.jsx)(k, { org: e })
			},
			{
				id: "substrate-inventory",
				label: "Substrate inventory",
				content: /* @__PURE__ */ (0, x.jsx)(Ie, { org: e })
			},
			{
				id: "github-app",
				label: "GitHub App",
				content: /* @__PURE__ */ (0, x.jsx)(A, { org: e })
			}
		] : []
	});
}
// src/components/platform/PlatformView.tsx
function He({ selectedOrg: e, onSelectOrg: t }) {
	let n = (0, b.useQuery)(ee());
	return n.error ? /* @__PURE__ */ (0, x.jsx)("p", {
		role: "alert",
		className: "p-4 text-sm text-red-600",
		children: n.error.message
	}) : n.data ? n.data.user?.platformAdmin ? e ? /* @__PURE__ */ (0, x.jsx)(Ve, {
		org: e,
		onBack: () => t("")
	}) : /* @__PURE__ */ (0, x.jsx)(Ue, { onSelectOrg: t }) : /* @__PURE__ */ (0, x.jsx)(We, {}) : null;
}
function Ue({ onSelectOrg: e }) {
	let t = R();
	return /* @__PURE__ */ (0, x.jsx)(M, { sections: [
		{
			id: "tenants",
			label: "Tenants",
			content: /* @__PURE__ */ (0, x.jsx)(Be, { onSelect: e })
		},
		{
			id: "sandbox-usage",
			label: "Sandbox usage",
			content: /* @__PURE__ */ (0, x.jsx)(Ne, {})
		},
		{
			id: "substrate-inventory",
			label: "Substrate inventory",
			content: /* @__PURE__ */ (0, x.jsx)(Ie, {})
		},
		{
			id: "substrate-metrics",
			label: "Substrate metrics",
			content: /* @__PURE__ */ (0, x.jsx)(p, {})
		},
		{
			id: "model-usage",
			label: "Model usage",
			content: /* @__PURE__ */ (0, x.jsx)(G, {})
		},
		{
			id: "budgets",
			label: "Budgets",
			content: /* @__PURE__ */ (0, x.jsx)(ae, {})
		},
		{
			id: "captain-history",
			label: "Captain history",
			content: /* @__PURE__ */ (0, x.jsx)(k, {})
		},
		{
			id: "github-app",
			label: "GitHub App",
			content: /* @__PURE__ */ (0, x.jsx)(A, {})
		},
		{
			id: "infrastructure",
			label: "Infrastructure",
			content: /* @__PURE__ */ (0, x.jsx)(be, {}),
			subsections: I(t.data)
		}
	] });
}
function We() {
	return /* @__PURE__ */ (0, x.jsxs)("section", {
		className: "flex flex-col gap-3 p-4 text-sm",
		children: [
			/* @__PURE__ */ (0, x.jsx)("h2", {
				className: "text-base font-semibold",
				children: "Platform admins only"
			}),
			/* @__PURE__ */ (0, x.jsx)("p", { children: "The platform dashboard shows every organization's use of gavel, so only platform admins can open it." }),
			/* @__PURE__ */ (0, x.jsx)("p", { children: "To become one, add this to your user's public metadata in Clerk (Users → your user → Metadata):" }),
			/* @__PURE__ */ (0, x.jsx)("pre", {
				className: "self-start rounded border border-border bg-muted px-3 py-2 font-mono text-xs",
				children: "{ \"gavel_role\": \"platform_admin\" }"
			}),
			/* @__PURE__ */ (0, x.jsx)("p", {
				className: "text-muted-foreground",
				children: "gavel reads it within 5 minutes; reload this page then."
			})
		]
	});
}
export { He as PlatformView };
