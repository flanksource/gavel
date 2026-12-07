import { a as e } from "./rolldown-runtime-DUcC5eAW.js";
import { t } from "./react-BYqkIS_q.js";
import { l as n } from "./ErrorDetails-B4m_whN0.js";
import { t as r } from "./jsx-runtime-C0KsAkZQ.js";
import { _ as i } from "./Tabs-B3bnT8VR.js";
import { Un as a, a as o, c as s, d as c, g as l, i as u, l as d, o as f, r as p, s as m, t as ee, u as h, yi as g } from "./MeasuredUsagePanel-BIxf0kEz.js";
import { c as _, i as v } from "./query-CXVHmDjT.js";
// src/components/platform/BudgetsPanel.tsx
var y = n(), b = /* @__PURE__ */ e(r(), 1), x = new Intl.NumberFormat("en-US", {
	style: "currency",
	currency: "USD"
});
function te(e) {
	return Object.keys(e).sort().map((t) => `${t}=${e[t]}`).join(", ");
}
function S(e, t) {
	let n = Math.round(e / t * 100);
	return e > t ? `${n}% · over budget` : `${n}%`;
}
var C = [
	"Rule",
	"Window",
	"Group",
	"Spent",
	"Budget",
	"Used"
];
function ne(e) {
	return e.flatMap((e) => {
		let t = e.windowStart ? `${e.window} since ${m(e.windowStart.slice(0, 10))}` : e.window, n = x.format(e.amountUSD);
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
				x.format(0),
				n,
				S(0, e.amountUSD)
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
					x.format(r.spendUSD),
					n,
					S(r.spendUSD, e.amountUSD)
				]
			};
		});
	});
}
function re() {
	let e = (0, y.useQuery)({
		queryKey: _.platform("budgets"),
		queryFn: ({ signal: e }) => v({
			url: "/api/platform/budgets",
			signal: e,
			context: "load budgets"
		})
	}), t = e.data?.budgets;
	return /* @__PURE__ */ (0, b.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, b.jsx)(d, { children: "Budgets" }),
			e.error && /* @__PURE__ */ (0, b.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: e.error.message
			}),
			t && t.length === 0 && /* @__PURE__ */ (0, b.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "No budget rules. Add one with captain budget-rule create, or on captain serve's Budgets page."
			}),
			t && t.length > 0 && /* @__PURE__ */ (0, b.jsxs)("table", {
				"aria-label": "Budgets",
				className: "w-full border-collapse text-left text-xs",
				children: [/* @__PURE__ */ (0, b.jsx)("thead", {
					className: "text-muted-foreground",
					children: /* @__PURE__ */ (0, b.jsx)("tr", { children: C.map((e) => /* @__PURE__ */ (0, b.jsx)("th", {
						className: "border-b border-border px-2 py-1.5 font-medium",
						children: e
					}, e)) })
				}), /* @__PURE__ */ (0, b.jsx)("tbody", { children: ne(t).map((e) => /* @__PURE__ */ (0, b.jsx)("tr", {
					className: "border-b border-border",
					children: C.map((t, n) => /* @__PURE__ */ (0, b.jsx)("td", {
						className: `px-2 py-1.5${n === 0 ? " font-medium" : ""}`,
						children: e.cells[n]
					}, t))
				}, e.key)) })]
			})
		]
	});
}
// src/components/platform/formatSeconds.ts
function w(e) {
	return e < 60 ? `${Math.round(e)}s` : e < 3600 ? `${Math.round(e / 60)}m` : `${(e / 3600).toFixed(1)}h`;
}
// src/components/platform/StackedDayBars.tsx
var T = /* @__PURE__ */ e(t(), 1);
function ie({ data: e, series: t, unit: n }) {
	let { Bar: r, BarChart: i, CartesianGrid: a, Legend: o, ResponsiveContainer: c, Tooltip: l, XAxis: d, YAxis: f } = (0, T.use)(u()), p = Object.fromEntries(t.map((e) => [e.key, e.label]));
	return /* @__PURE__ */ (0, b.jsx)(c, {
		width: "100%",
		height: "100%",
		initialDimension: {
			width: 480,
			height: 192
		},
		children: /* @__PURE__ */ (0, b.jsxs)(i, {
			data: e,
			margin: {
				top: 4,
				right: 8,
				bottom: 0,
				left: 0
			},
			children: [
				/* @__PURE__ */ (0, b.jsx)(a, {
					vertical: !1,
					stroke: "currentColor",
					strokeOpacity: .15
				}),
				/* @__PURE__ */ (0, b.jsx)(d, {
					dataKey: "day",
					tickFormatter: s,
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, b.jsx)(f, {
					allowDecimals: !1,
					width: 36,
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, b.jsx)(l, {
					formatter: (e, t) => [`${Math.round(Number(e))} ${n}`, p[String(t)] ?? String(t)],
					cursor: { fillOpacity: .08 }
				}),
				/* @__PURE__ */ (0, b.jsx)(o, {
					formatter: (e) => /* @__PURE__ */ (0, b.jsx)("span", {
						className: "text-xs text-foreground",
						children: p[e] ?? e
					}),
					iconSize: 8
				}),
				t.map((e) => /* @__PURE__ */ (0, b.jsx)(r, {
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
function E({ title: e, data: t, series: n, unit: r }) {
	let i = (e, t) => Number(e[t] ?? 0);
	return /* @__PURE__ */ (0, b.jsxs)("figure", {
		className: "flex flex-col gap-1",
		children: [
			/* @__PURE__ */ (0, b.jsx)("figcaption", {
				className: "text-xs text-muted-foreground",
				children: e
			}),
			/* @__PURE__ */ (0, b.jsx)("div", {
				className: "h-48 text-muted-foreground",
				children: /* @__PURE__ */ (0, b.jsx)(T.Suspense, {
					fallback: null,
					children: /* @__PURE__ */ (0, b.jsx)(ie, {
						data: t,
						series: n,
						unit: r
					})
				})
			}),
			/* @__PURE__ */ (0, b.jsxs)("details", {
				className: "text-xs",
				children: [/* @__PURE__ */ (0, b.jsx)("summary", {
					className: "cursor-pointer text-muted-foreground",
					children: "Show as a table"
				}), /* @__PURE__ */ (0, b.jsxs)("table", {
					"aria-label": e,
					className: "mt-1 w-full border-collapse text-left",
					children: [/* @__PURE__ */ (0, b.jsx)("thead", {
						className: "text-muted-foreground",
						children: /* @__PURE__ */ (0, b.jsx)("tr", { children: [
							"Day",
							...n.map((e) => e.label),
							"Total"
						].map((e) => /* @__PURE__ */ (0, b.jsx)("th", {
							className: "border-b border-border px-2 py-1 font-medium",
							children: e
						}, e)) })
					}), /* @__PURE__ */ (0, b.jsx)("tbody", { children: t.map((e) => /* @__PURE__ */ (0, b.jsxs)("tr", {
						className: "border-b border-border",
						children: [
							/* @__PURE__ */ (0, b.jsx)("td", {
								className: "px-2 py-1 font-mono",
								children: m(e.day)
							}),
							n.map((t) => /* @__PURE__ */ (0, b.jsx)("td", {
								className: "px-2 py-1",
								children: Math.round(i(e, t.key))
							}, t.key)),
							/* @__PURE__ */ (0, b.jsx)("td", {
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
function D(e, t) {
	let n = Date.UTC(t.getUTCFullYear(), t.getUTCMonth(), t.getUTCDate()), r = [];
	for (let t = e; t >= 0; t--) r.push((/* @__PURE__ */ new Date(n - t * 864e5)).toISOString().slice(0, 10));
	return r;
}
// src/components/platform/CaptainHistoryPanel.tsx
var O = 30, ae = [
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
function oe(e) {
	return e === "succeeded" || e === "failed" || e === "cancelled" ? e : "active";
}
function se(e, t, n) {
	let r = /* @__PURE__ */ new Map();
	for (let e of D(t, n)) r.set(e, {
		day: e,
		succeeded: 0,
		failed: 0,
		cancelled: 0,
		active: 0
	});
	for (let t of e) {
		let e = r.get(t.day);
		e && (e[oe(t.state)] += t.runs);
	}
	return [...r.values()];
}
function ce(e) {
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
function le(e) {
	let t = Object.entries(e.unhealthy).map(([e, t]) => `${t} ${e}`);
	return t.length ? `${e.live} (${t.join(", ")})` : String(e.live);
}
function k({ title: e, headings: t, rows: n }) {
	return /* @__PURE__ */ (0, b.jsxs)("table", {
		"aria-label": e,
		className: "w-full border-collapse text-left text-xs",
		children: [/* @__PURE__ */ (0, b.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, b.jsx)("tr", { children: t.map((e) => /* @__PURE__ */ (0, b.jsx)("th", {
				className: "border-b border-border px-2 py-1.5 font-medium",
				children: e
			}, e)) })
		}), /* @__PURE__ */ (0, b.jsx)("tbody", { children: n.map((e) => /* @__PURE__ */ (0, b.jsx)("tr", {
			className: "border-b border-border",
			children: t.map((t, n) => /* @__PURE__ */ (0, b.jsx)("td", {
				className: "px-2 py-1.5",
				children: e.cells[n]
			}, t))
		}, e.key)) })]
	});
}
function A({ org: e } = {}) {
	let t = (0, y.useQuery)({
		queryKey: _.platform("captain-history", O),
		queryFn: ({ signal: e }) => v({
			url: `/api/platform/captain-history?days=${O}`,
			signal: e,
			context: "load Captain's history"
		})
	}), n = t.data && (e ? {
		days: t.data.days.filter((t) => t.org === e),
		failures: t.data.failures.filter((t) => t.org === e),
		live: t.data.live.filter((t) => t.org === e)
	} : t.data), r = n?.days.reduce((e, t) => e + t.runs, 0) ?? 0, i = n?.days.filter((e) => e.state === "failed").reduce((e, t) => e + t.runs, 0) ?? 0, a = n?.days.reduce((e, t) => e + t.runSeconds, 0) ?? 0, o = n?.live.reduce((e, t) => e + t.sessions, 0) ?? 0, s = n?.live.filter((e) => e.health !== "healthy").reduce((e, t) => e + t.sessions, 0) ?? 0;
	return /* @__PURE__ */ (0, b.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, b.jsxs)(d, { children: [
				"Captain history · ",
				O,
				" days"
			] }),
			t.error && /* @__PURE__ */ (0, b.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			n && /* @__PURE__ */ (0, b.jsxs)(b.Fragment, { children: [
				/* @__PURE__ */ (0, b.jsx)(g, { items: [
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
						value: `${w(a)} run time`
					},
					{
						label: "Live sessions",
						value: s ? `${o} sessions live, ${s} not healthy` : `${o} sessions live`
					}
				] }),
				/* @__PURE__ */ (0, b.jsx)(E, {
					title: "Prompt runs per day",
					data: se(n.days, O, /* @__PURE__ */ new Date()),
					series: ae,
					unit: "runs"
				}),
				/* @__PURE__ */ (0, b.jsx)(k, {
					title: "Captain runs by organization",
					headings: [
						"Organization",
						"Runs",
						"Failed",
						"Run time",
						"Live sessions"
					],
					rows: ce(n).map((e) => ({
						key: e.key,
						cells: [
							e.name,
							String(e.runs),
							String(e.failed),
							w(e.seconds),
							le(e)
						]
					}))
				}),
				n.failures.length > 0 && /* @__PURE__ */ (0, b.jsx)(k, {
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
							f(e.createdAt),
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
function ue(e) {
	return e.rateLimitError ? e.rateLimitError : e.rateLimit ? `${e.rateLimit.remaining} of ${e.rateLimit.limit} left` : "—";
}
function de(e) {
	return e.uninstalled ? "Uninstalled from GitHub" : e.suspendedAt ? `Suspended ${o(e.suspendedAt)}` : "";
}
function j({ org: e } = {}) {
	let t = (0, y.useQuery)({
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
	return /* @__PURE__ */ (0, b.jsxs)("section", {
		className: "flex flex-col gap-2",
		children: [
			/* @__PURE__ */ (0, b.jsx)(d, { children: n ? `GitHub App ${n.app.slug} · ${n.installations.length} installations, ${r} linked, ${i} suspended` : "GitHub App" }),
			t.error && /* @__PURE__ */ (0, b.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			n?.githubError && /* @__PURE__ */ (0, b.jsx)("p", {
				role: "alert",
				className: "text-amber-600",
				children: n.githubError
			}),
			!!n?.installations.length && /* @__PURE__ */ (0, b.jsxs)("table", {
				className: "w-full border-collapse text-left text-xs",
				children: [/* @__PURE__ */ (0, b.jsx)("thead", {
					className: "text-muted-foreground",
					children: /* @__PURE__ */ (0, b.jsx)("tr", { children: [
						"Account",
						"Organization",
						"Repositories",
						"Rate limit",
						"State",
						"Installed"
					].map((e) => /* @__PURE__ */ (0, b.jsx)("th", {
						className: "border-b border-border px-2 py-1.5 font-medium",
						children: e
					}, e)) })
				}), /* @__PURE__ */ (0, b.jsx)("tbody", { children: n.installations.map((e) => /* @__PURE__ */ (0, b.jsxs)("tr", {
					className: "border-b border-border",
					children: [
						/* @__PURE__ */ (0, b.jsx)("td", {
							className: "px-2 py-1.5 font-medium",
							title: e.accountType,
							children: e.account
						}),
						/* @__PURE__ */ (0, b.jsx)("td", {
							className: "px-2 py-1.5",
							children: e.org ? e.org.name || e.org.slug : "Not linked"
						}),
						/* @__PURE__ */ (0, b.jsx)("td", {
							className: "px-2 py-1.5",
							children: e.repos
						}),
						/* @__PURE__ */ (0, b.jsx)("td", {
							className: `px-2 py-1.5 ${e.rateLimitError ? "text-red-600" : ""}`,
							children: ue(e)
						}),
						/* @__PURE__ */ (0, b.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: de(e)
						}),
						/* @__PURE__ */ (0, b.jsx)("td", {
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
var fe = 16;
function M(e) {
	return `platform-${e}`;
}
function N({ sections: e, header: t }) {
	let n = e.flatMap((e) => [{
		id: e.id,
		label: e.label,
		depth: 0
	}, ...(e.subsections ?? []).map((e) => ({
		...e,
		depth: 1
	}))]), [r, i] = (0, T.useState)(""), a = n.some((e) => e.id === r) ? r : n[0]?.id, o = (0, T.useRef)(null), s = (0, T.useRef)(null), c = (e) => {
		s.current = e, i(e), document.getElementById(M(e))?.scrollIntoView({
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
			let n = document.getElementById(M(e.id));
			n && n.getBoundingClientRect().top - t <= fe && (r = e.id);
		}
		i(r);
	}, u = () => {
		s.current = null;
	};
	return /* @__PURE__ */ (0, b.jsxs)("div", {
		className: "flex h-full min-h-0 text-sm",
		children: [/* @__PURE__ */ (0, b.jsx)("nav", {
			"aria-label": "Platform sections",
			className: "hidden w-48 shrink-0 flex-col gap-0.5 overflow-y-auto border-r border-border p-2 md:flex",
			children: n.map((e) => /* @__PURE__ */ (0, b.jsx)("button", {
				type: "button",
				"data-depth": e.depth,
				"aria-current": e.id === a,
				onClick: () => c(e.id),
				className: `rounded py-1.5 pr-2 text-left hover:bg-muted ${e.depth ? "pl-6 text-xs" : "pl-2"} ${e.id === a ? "bg-primary/10 font-medium" : ""}`,
				children: e.label
			}, e.id))
		}), /* @__PURE__ */ (0, b.jsxs)("div", {
			ref: o,
			"data-testid": "platform-sections-scroll",
			onScroll: l,
			onWheel: u,
			onTouchStart: u,
			onKeyDown: u,
			className: "flex min-w-0 flex-1 flex-col gap-8 overflow-y-auto p-4",
			children: [t, e.map((e) => /* @__PURE__ */ (0, b.jsx)("div", {
				id: M(e.id),
				className: "scroll-mt-4",
				children: e.content
			}, e.id))]
		})]
	});
}
// src/components/platform/InfrastructurePanel.tsx
function pe(e) {
	return {
		healthy: "success",
		unhealthy: "danger",
		warning: "warning"
	}[e] ?? "neutral";
}
function me(e) {
	return {
		critical: "danger",
		high: "danger",
		medium: "warning",
		low: "info"
	}[e] ?? "neutral";
}
var he = "text-foreground dark:text-foreground";
function ge({ cell: e }) {
	return e.tone ? e.text ? /* @__PURE__ */ (0, b.jsx)(i, {
		tone: e.tone,
		variant: "soft",
		size: "sm",
		className: he,
		children: e.text
	}) : null : e.href ? /* @__PURE__ */ (0, b.jsx)("a", {
		className: "underline",
		href: e.href,
		target: "_blank",
		rel: "noreferrer",
		children: e.text
	}) : /* @__PURE__ */ (0, b.jsx)(b.Fragment, { children: e.text });
}
function P(e) {
	let t = /* @__PURE__ */ new Map([["healthy", 0], ["unhealthy", 0]]);
	for (let n of e) {
		let e = n.health || "unknown";
		t.set(e, (t.get(e) ?? 0) + 1);
	}
	return [...t].filter(([e, t]) => t > 0 || e === "healthy" || e === "unhealthy").map(([e, t]) => `${t} ${e}`).join(", ");
}
var F = "couldn't be read";
function I(e) {
	return e ? f(e) : "—";
}
function _e(e) {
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
function ve(e, t) {
	return e.type.localeCompare(t.type) || e.name.localeCompare(t.name);
}
function L({ label: e, error: t, empty: n, headings: r, rows: i }) {
	return t ? /* @__PURE__ */ (0, b.jsx)("p", {
		role: "alert",
		className: "text-red-600",
		children: t
	}) : i.length === 0 ? /* @__PURE__ */ (0, b.jsx)("p", {
		className: "text-xs text-muted-foreground",
		children: n
	}) : /* @__PURE__ */ (0, b.jsxs)("table", {
		"aria-label": e,
		className: "w-full border-collapse text-left text-xs",
		children: [/* @__PURE__ */ (0, b.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, b.jsx)("tr", { children: r.map((e) => /* @__PURE__ */ (0, b.jsx)("th", {
				className: "border-b border-border px-2 py-1.5 font-medium",
				children: e
			}, e)) })
		}), /* @__PURE__ */ (0, b.jsx)("tbody", { children: i.map((e) => /* @__PURE__ */ (0, b.jsx)("tr", {
			className: "border-b border-border",
			children: r.map((t, n) => /* @__PURE__ */ (0, b.jsx)("td", {
				className: "px-2 py-1.5",
				children: /* @__PURE__ */ (0, b.jsx)(ge, { cell: e.cells[n] })
			}, t))
		}, e.id)) })]
	});
}
function R() {
	return (0, y.useQuery)({
		queryKey: _.platform("infrastructure"),
		queryFn: ({ signal: e }) => v({
			url: "/api/platform/infrastructure",
			signal: e,
			context: "load gavel's infrastructure"
		})
	});
}
function ye() {
	let e = R(), t = e.data, n = new Set(_e(t).map((e) => e.id)), r = (e) => ({
		text: e.health || "unknown",
		tone: pe(e.health ?? "")
	}), i = t?.missionControl.replace(/\/api\/?$/, "") ?? "", a = (e) => `${i}/catalog/${encodeURIComponent(e)}`;
	return /* @__PURE__ */ (0, b.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, b.jsxs)(d, { children: ["Infrastructure", t && /* @__PURE__ */ (0, b.jsxs)(b.Fragment, { children: [" · ", /* @__PURE__ */ (0, b.jsx)("a", {
				className: "underline",
				href: i,
				target: "_blank",
				rel: "noreferrer",
				children: t.missionControl
			})] })] }),
			e.error && /* @__PURE__ */ (0, b.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: e.error.message
			}),
			t && /* @__PURE__ */ (0, b.jsxs)(b.Fragment, { children: [
				/* @__PURE__ */ (0, b.jsx)(g, { items: [
					{
						label: "Catalog",
						value: t.configsError ? F : P(t.configs)
					},
					...n.has("infrastructure-checks") ? [{
						label: "Health checks",
						value: t.checksError ? F : P(t.checks)
					}] : [],
					{
						label: "Changes",
						value: t.changesError ? F : `${t.changes.length} in ${t.changesDays} days`
					}
				] }),
				/* @__PURE__ */ (0, b.jsxs)("div", {
					id: M("infrastructure-catalog"),
					className: "flex scroll-mt-4 flex-col gap-2",
					children: [/* @__PURE__ */ (0, b.jsx)(h, { children: "Catalog" }), /* @__PURE__ */ (0, b.jsx)(L, {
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
						rows: [...t.configs].sort(ve).map((e) => ({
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
								{ text: I(e.updated_at) }
							]
						}))
					})]
				}),
				n.has("infrastructure-checks") && /* @__PURE__ */ (0, b.jsxs)("div", {
					id: M("infrastructure-checks"),
					className: "flex scroll-mt-4 flex-col gap-2",
					children: [/* @__PURE__ */ (0, b.jsx)(h, { children: "Health checks" }), /* @__PURE__ */ (0, b.jsx)(L, {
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
				/* @__PURE__ */ (0, b.jsxs)("div", {
					id: M("infrastructure-changes"),
					className: "flex scroll-mt-4 flex-col gap-2",
					children: [/* @__PURE__ */ (0, b.jsx)(h, { children: "Changes" }), /* @__PURE__ */ (0, b.jsx)(L, {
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
									tone: me(e.severity ?? "")
								},
								{ text: I(e.created_at) }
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
function be(e, t, n) {
	let r = /* @__PURE__ */ new Map();
	for (let e of D(t, n)) r.set(e, {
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
	return /* @__PURE__ */ (0, b.jsxs)("table", {
		"aria-label": e,
		className: "w-full border-collapse text-left text-xs",
		children: [/* @__PURE__ */ (0, b.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, b.jsx)("tr", { children: [
				...t,
				"Calls",
				"Tokens",
				"Cost"
			].map((e) => /* @__PURE__ */ (0, b.jsx)("th", {
				className: "border-b border-border px-2 py-1.5 font-medium",
				children: e
			}, e)) })
		}), /* @__PURE__ */ (0, b.jsx)("tbody", { children: n.map(({ cells: e, share: n }) => /* @__PURE__ */ (0, b.jsxs)("tr", {
			className: "border-b border-border",
			children: [
				t.map((t, n) => /* @__PURE__ */ (0, b.jsx)("td", {
					className: `px-2 py-1.5${n === 0 ? " font-medium" : ""}`,
					children: e[n]
				}, t)),
				/* @__PURE__ */ (0, b.jsx)("td", {
					className: "px-2 py-1.5",
					children: V.format(n.calls)
				}),
				/* @__PURE__ */ (0, b.jsx)("td", {
					className: "px-2 py-1.5",
					children: V.format(n.tokens)
				}),
				/* @__PURE__ */ (0, b.jsx)("td", {
					className: "px-2 py-1.5",
					children: B.format(n.costUSD)
				})
			]
		}, n.key)) })]
	});
}
function xe({ data: e }) {
	let { Bar: t, BarChart: n, CartesianGrid: r, ResponsiveContainer: i, Tooltip: a, XAxis: o, YAxis: c } = (0, T.use)(u());
	return /* @__PURE__ */ (0, b.jsx)(i, {
		width: "100%",
		height: "100%",
		initialDimension: {
			width: 480,
			height: 192
		},
		children: /* @__PURE__ */ (0, b.jsxs)(n, {
			data: e,
			margin: {
				top: 4,
				right: 8,
				bottom: 0,
				left: 0
			},
			children: [
				/* @__PURE__ */ (0, b.jsx)(r, {
					vertical: !1,
					stroke: "currentColor",
					strokeOpacity: .15
				}),
				/* @__PURE__ */ (0, b.jsx)(o, {
					dataKey: "day",
					tickFormatter: s,
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, b.jsx)(c, {
					width: 44,
					tickFormatter: (e) => B.format(e),
					tick: {
						fill: "currentColor",
						fontSize: 11
					},
					tickLine: !1,
					axisLine: !1
				}),
				/* @__PURE__ */ (0, b.jsx)(a, {
					formatter: (e) => [B.format(Number(e)), "Spent"],
					cursor: { fillOpacity: .08 }
				}),
				/* @__PURE__ */ (0, b.jsx)(t, {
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
function Se({ data: e }) {
	let t = "Model spend per day (USD)";
	return /* @__PURE__ */ (0, b.jsxs)("figure", {
		className: "flex flex-col gap-1",
		children: [
			/* @__PURE__ */ (0, b.jsx)("figcaption", {
				className: "text-xs text-muted-foreground",
				children: t
			}),
			/* @__PURE__ */ (0, b.jsx)("div", {
				className: "h-48 text-muted-foreground",
				children: /* @__PURE__ */ (0, b.jsx)(T.Suspense, {
					fallback: null,
					children: /* @__PURE__ */ (0, b.jsx)(xe, { data: e })
				})
			}),
			/* @__PURE__ */ (0, b.jsxs)("details", {
				className: "text-xs",
				children: [/* @__PURE__ */ (0, b.jsx)("summary", {
					className: "cursor-pointer text-muted-foreground",
					children: "Show as a table"
				}), /* @__PURE__ */ (0, b.jsxs)("table", {
					"aria-label": t,
					className: "mt-1 w-full border-collapse text-left",
					children: [/* @__PURE__ */ (0, b.jsx)("thead", {
						className: "text-muted-foreground",
						children: /* @__PURE__ */ (0, b.jsx)("tr", { children: ["Day", "Spent"].map((e) => /* @__PURE__ */ (0, b.jsx)("th", {
							className: "border-b border-border px-2 py-1 font-medium",
							children: e
						}, e)) })
					}), /* @__PURE__ */ (0, b.jsx)("tbody", { children: e.map((e) => /* @__PURE__ */ (0, b.jsxs)("tr", {
						className: "border-b border-border",
						children: [/* @__PURE__ */ (0, b.jsx)("td", {
							className: "px-2 py-1 font-mono",
							children: m(e.day)
						}), /* @__PURE__ */ (0, b.jsx)("td", {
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
	let t = (0, y.useQuery)({
		queryKey: _.platform("model-usage", z),
		queryFn: ({ signal: e }) => v({
			url: `/api/platform/model-usage?days=${z}`,
			signal: e,
			context: "load model usage"
		})
	}), n = (t.data?.days ?? []).filter((t) => !e || t.org === e), r = n.reduce((e, t) => e + t.costUSD, 0), i = n.reduce((e, t) => e + t.calls, 0), a = n.reduce((e, t) => e + H(t), 0), o = n.reduce((e, t) => e + t.otherCurrencyCalls, 0), s = U(n, (e) => e.org ?? "", (e) => ({
		key: e.org ?? "",
		name: e.orgName || "Unattributed"
	})), c = U(n, (e) => `${e.provider}/${e.model}`, (e) => ({
		key: `${e.provider}/${e.model}`,
		name: e.model,
		provider: e.provider
	}));
	return /* @__PURE__ */ (0, b.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, b.jsxs)(d, { children: [
				"Model usage · ",
				z,
				" days"
			] }),
			t.error && /* @__PURE__ */ (0, b.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			t.data && /* @__PURE__ */ (0, b.jsxs)(b.Fragment, { children: [
				/* @__PURE__ */ (0, b.jsx)(g, { items: [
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
				o > 0 && /* @__PURE__ */ (0, b.jsx)("p", {
					role: "status",
					className: "text-xs text-muted-foreground",
					children: o === 1 ? "1 call was priced in another currency: its tokens count, its cost isn't in these totals." : `${V.format(o)} calls were priced in another currency: their tokens count, their cost isn't in these totals.`
				}),
				/* @__PURE__ */ (0, b.jsx)(Se, { data: be(n, z, /* @__PURE__ */ new Date()) }),
				/* @__PURE__ */ (0, b.jsxs)("div", {
					className: "grid gap-4 lg:grid-cols-2",
					children: [/* @__PURE__ */ (0, b.jsx)(W, {
						title: "Model spend by organization",
						first: ["Organization"],
						rows: s.map((e) => ({
							cells: [e.name],
							share: e
						}))
					}), /* @__PURE__ */ (0, b.jsx)(W, {
						title: "Model spend by model",
						first: ["Model", "Provider"],
						rows: c.map((e) => ({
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
function Ce({ org: e }) {
	return /* @__PURE__ */ (0, b.jsx)(c, {
		className: "flex flex-col gap-3 text-sm",
		header: /* @__PURE__ */ (0, b.jsxs)(b.Fragment, { children: [/* @__PURE__ */ (0, b.jsx)(d, { children: "Sandbox size" }), /* @__PURE__ */ (0, b.jsx)("p", {
			className: "text-muted-foreground",
			children: "The CPU and memory substrate gives each of this organization's sandbox environments, and holds it to. Runs started from now on get the new size; runs already going keep theirs."
		})] }),
		url: `/api/platform/orgs/${encodeURIComponent(e)}/sandbox-size`,
		queryKey: _.platform(`orgs/${e}/sandbox-size`),
		canEdit: () => !0
	});
}
// src/components/platform/SandboxUsagePanel.tsx
var K = 30, q = [
	"test",
	"lint",
	"push-check",
	"agent"
], we = new Set(q);
function Te(e) {
	return we.has(e);
}
function J(e, t, n, r) {
	let i = /* @__PURE__ */ new Map();
	for (let e of D(t, n)) i.set(e, {
		day: e,
		test: 0,
		lint: 0,
		"push-check": 0,
		agent: 0
	});
	for (let t of e) {
		let e = i.get(t.day);
		e && Te(t.kind) && (e[t.kind] += r(t));
	}
	return [...i.values()];
}
function Ee(e) {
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
	label: l[e] ?? e,
	color: `var(--kind-${e})`
}));
function X({ org: e } = {}) {
	let t = (0, y.useQuery)({
		queryKey: _.platform("sandbox-runs", K),
		queryFn: ({ signal: e }) => v({
			url: `/api/platform/sandbox-runs?days=${K}`,
			signal: e,
			context: "load sandbox usage"
		})
	}), n = t.data && (e ? {
		days: t.data.days.filter((t) => t.org === e),
		active: t.data.active.filter((t) => t.org === e)
	} : t.data), r = n?.days.reduce((e, t) => e + t.runs, 0) ?? 0, i = n?.days.filter((e) => e.status === "failed").reduce((e, t) => e + t.runs, 0) ?? 0, a = n?.days.reduce((e, t) => e + t.runSeconds, 0) ?? 0, o = n?.active.reduce((e, t) => e + t.runs, 0) ?? 0, s = /* @__PURE__ */ new Date();
	return /* @__PURE__ */ (0, b.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, b.jsxs)(d, { children: [
				"Sandbox usage · ",
				K,
				" days"
			] }),
			t.error && /* @__PURE__ */ (0, b.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			n && /* @__PURE__ */ (0, b.jsxs)(b.Fragment, { children: [
				/* @__PURE__ */ (0, b.jsx)(g, { items: [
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
						value: `${w(a)} sandbox time`
					},
					{
						label: "Queued or running",
						value: `${o} active now`
					}
				] }),
				/* @__PURE__ */ (0, b.jsxs)("div", {
					className: "grid gap-4 lg:grid-cols-2",
					children: [/* @__PURE__ */ (0, b.jsx)(E, {
						title: "Runs per day",
						data: J(n.days, K, s, (e) => e.runs),
						series: Y,
						unit: "runs"
					}), /* @__PURE__ */ (0, b.jsx)(E, {
						title: "Sandbox minutes per day",
						data: J(n.days, K, s, (e) => e.runSeconds / 60),
						series: Y,
						unit: "min"
					})]
				}),
				/* @__PURE__ */ (0, b.jsxs)("table", {
					className: "w-full border-collapse text-left text-xs",
					children: [/* @__PURE__ */ (0, b.jsx)("thead", {
						className: "text-muted-foreground",
						children: /* @__PURE__ */ (0, b.jsx)("tr", { children: [
							"Organization",
							"Runs",
							"Failed",
							"Sandbox time",
							"Active now"
						].map((e) => /* @__PURE__ */ (0, b.jsx)("th", {
							className: "border-b border-border px-2 py-1.5 font-medium",
							children: e
						}, e)) })
					}), /* @__PURE__ */ (0, b.jsx)("tbody", { children: Ee(n).map((e) => /* @__PURE__ */ (0, b.jsxs)("tr", {
						className: "border-b border-border",
						children: [
							/* @__PURE__ */ (0, b.jsx)("td", {
								className: "px-2 py-1.5 font-medium",
								children: e.name
							}),
							/* @__PURE__ */ (0, b.jsx)("td", {
								className: "px-2 py-1.5",
								children: e.runs
							}),
							/* @__PURE__ */ (0, b.jsx)("td", {
								className: "px-2 py-1.5",
								children: e.failed
							}),
							/* @__PURE__ */ (0, b.jsx)("td", {
								className: "px-2 py-1.5",
								children: w(e.seconds)
							}),
							/* @__PURE__ */ (0, b.jsx)("td", {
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
var Z = 1 << 30;
function Q(e) {
	return String(Number(e.toFixed(1)));
}
var $ = [
	"running",
	"suspended",
	"crashed"
];
function De(e) {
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
		let o = $.includes(n.state) ? n.state : "other";
		a.states[o] = (a.states[o] ?? 0) + 1, a.total++;
	}
	return [...t.values()].sort((e, t) => e.order - t.order || e.name.localeCompare(t.name));
}
function Oe({ title: e, headings: t, rows: n }) {
	return /* @__PURE__ */ (0, b.jsxs)("table", {
		"aria-label": e,
		className: "w-full border-collapse text-left text-xs",
		children: [/* @__PURE__ */ (0, b.jsx)("thead", {
			className: "text-muted-foreground",
			children: /* @__PURE__ */ (0, b.jsx)("tr", { children: t.map((e) => /* @__PURE__ */ (0, b.jsx)("th", {
				className: "border-b border-border px-2 py-1.5 font-medium",
				children: e
			}, e)) })
		}), /* @__PURE__ */ (0, b.jsx)("tbody", { children: n.map((e) => /* @__PURE__ */ (0, b.jsx)("tr", {
			className: "border-b border-border",
			children: t.map((t, n) => /* @__PURE__ */ (0, b.jsx)("td", {
				className: `px-2 py-1.5${n === 0 ? " font-medium" : ""}`,
				children: e.cells[n]
			}, t))
		}, e.key)) })]
	});
}
function ke({ org: e } = {}) {
	let t = (0, y.useQuery)({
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
	return /* @__PURE__ */ (0, b.jsxs)("section", {
		className: "flex flex-col gap-3",
		children: [
			/* @__PURE__ */ (0, b.jsx)(d, { children: "Substrate inventory" }),
			t.error && /* @__PURE__ */ (0, b.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			n?.workersError && /* @__PURE__ */ (0, b.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: n.workersError
			}),
			n?.actorsError && /* @__PURE__ */ (0, b.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: n.actorsError
			}),
			n && !e && !n.workersError && /* @__PURE__ */ (0, b.jsxs)(b.Fragment, { children: [/* @__PURE__ */ (0, b.jsx)(g, { items: [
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
					value: `${Q(i((e) => e.allocated.cpuMillicores) / 1e3)} of ${Q(i((e) => e.capacity.cpuMillicores) / 1e3)} cores allocated`
				},
				{
					label: "Memory",
					value: `${Q(i((e) => e.allocated.memoryBytes) / Z)} of ${Q(i((e) => e.capacity.memoryBytes) / Z)} GiB allocated`
				}
			] }), /* @__PURE__ */ (0, b.jsx)(Oe, {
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
						`${Q(e.allocated.cpuMillicores / 1e3)} / ${Q(e.capacity.cpuMillicores / 1e3)}`,
						`${Q(e.allocated.memoryBytes / Z)} / ${Q(e.capacity.memoryBytes / Z)}`,
						`${e.allocated.actors} / ${e.capacity.actors}`
					]
				}))
			})] }),
			n && !n.actorsError && (n.actors.length === 0 ? /* @__PURE__ */ (0, b.jsx)("p", {
				className: "text-xs text-muted-foreground",
				children: "No actors in any atespace."
			}) : /* @__PURE__ */ (0, b.jsx)(Oe, {
				title: "Substrate actors by owner",
				headings: [
					"Owner",
					"Running",
					"Suspended",
					"Crashed",
					"Other",
					"Total"
				],
				rows: De(n.actors).map((e) => ({
					key: e.key,
					cells: [
						e.name,
						...[...$, "other"].map((t) => String(e.states[t] ?? 0)),
						String(e.total)
					]
				}))
			}))
		]
	});
}
function Ae(e) {
	return e.clerkMembers === void 0 ? `${e.members}` : `${e.members} of ${e.clerkMembers}`;
}
function je(e) {
	return e.pushedRepos > 0 ? `${e.repos} (${e.pushedRepos} pushed)` : `${e.repos}`;
}
function Me(e, t) {
	return e.inGavel ? t && e.clerkMembers === void 0 ? "Not in Clerk" : "" : "Clerk only";
}
function Ne() {
	return (0, y.useQuery)({
		queryKey: _.platform("tenants", 30),
		queryFn: ({ signal: e }) => v({
			url: "/api/platform/tenants?days=30",
			signal: e,
			context: "load tenants"
		})
	});
}
function Pe({ onSelect: e } = {}) {
	let t = Ne(), n = !t.data?.clerkError;
	return /* @__PURE__ */ (0, b.jsxs)("section", {
		className: "flex flex-col gap-2",
		children: [
			/* @__PURE__ */ (0, b.jsxs)(d, { children: ["Tenants", t.data ? ` · ${t.data.tenants.length}` : ""] }),
			t.error && /* @__PURE__ */ (0, b.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: t.error.message
			}),
			t.data?.clerkError && /* @__PURE__ */ (0, b.jsx)("p", {
				role: "alert",
				className: "text-amber-600",
				children: t.data.clerkError
			}),
			!!t.data?.tenants.length && /* @__PURE__ */ (0, b.jsxs)("table", {
				className: "w-full border-collapse text-left text-xs",
				children: [/* @__PURE__ */ (0, b.jsx)("thead", {
					className: "text-muted-foreground",
					children: /* @__PURE__ */ (0, b.jsx)("tr", { children: [
						"Organization",
						"Members (gavel of Clerk)",
						"Repositories",
						"GitHub installs",
						"Runs (30d)",
						"Last run",
						"Created",
						""
					].map((e) => /* @__PURE__ */ (0, b.jsx)("th", {
						className: "border-b border-border px-2 py-1.5 font-medium",
						children: e
					}, e)) })
				}), /* @__PURE__ */ (0, b.jsx)("tbody", { children: t.data.tenants.map((t) => /* @__PURE__ */ (0, b.jsxs)("tr", {
					className: "border-b border-border",
					children: [
						/* @__PURE__ */ (0, b.jsxs)("td", {
							className: "px-2 py-1.5",
							children: [t.id && e ? /* @__PURE__ */ (0, b.jsx)("button", {
								type: "button",
								className: "font-medium underline",
								onClick: () => e(t.id),
								children: t.name || t.clerkOrgId
							}) : /* @__PURE__ */ (0, b.jsx)("span", {
								className: "font-medium",
								children: t.name || t.clerkOrgId
							}), t.slug && /* @__PURE__ */ (0, b.jsx)("span", {
								className: "ml-1 text-muted-foreground",
								children: t.slug
							})]
						}),
						/* @__PURE__ */ (0, b.jsx)("td", {
							className: "px-2 py-1.5",
							children: Ae(t)
						}),
						/* @__PURE__ */ (0, b.jsx)("td", {
							className: "px-2 py-1.5",
							children: je(t)
						}),
						/* @__PURE__ */ (0, b.jsx)("td", {
							className: "px-2 py-1.5",
							children: t.githubInstallations
						}),
						/* @__PURE__ */ (0, b.jsx)("td", {
							className: "px-2 py-1.5",
							children: t.sandboxRuns
						}),
						/* @__PURE__ */ (0, b.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: t.lastRunAt ? f(t.lastRunAt) : "—"
						}),
						/* @__PURE__ */ (0, b.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: o(t.createdAt)
						}),
						/* @__PURE__ */ (0, b.jsx)("td", {
							className: "px-2 py-1.5 text-muted-foreground",
							children: Me(t, n)
						})
					]
				}, t.clerkOrgId)) })]
			})
		]
	});
}
// src/components/platform/OrganizationView.tsx
function Fe({ org: e, onBack: t }) {
	let n = Ne(), r = n.data?.tenants.find((t) => t.id === e), i = r && /* @__PURE__ */ (0, b.jsxs)("section", {
		className: "flex flex-col gap-2",
		children: [/* @__PURE__ */ (0, b.jsxs)("h2", {
			className: "text-xl font-semibold",
			children: [
				r.name || r.clerkOrgId,
				" ",
				/* @__PURE__ */ (0, b.jsx)("span", {
					className: "text-xs font-normal text-muted-foreground",
					children: r.slug
				})
			]
		}), /* @__PURE__ */ (0, b.jsx)(g, { items: [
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
				value: r.lastRunAt ? `Last run ${f(r.lastRunAt)}` : "No runs in 30 days"
			}
		] })]
	});
	return /* @__PURE__ */ (0, b.jsx)(N, {
		header: /* @__PURE__ */ (0, b.jsxs)(b.Fragment, { children: [
			/* @__PURE__ */ (0, b.jsx)("button", {
				type: "button",
				className: "self-start text-xs underline text-muted-foreground",
				onClick: t,
				children: "All organizations"
			}),
			n.error && /* @__PURE__ */ (0, b.jsx)("p", {
				role: "alert",
				className: "text-red-600",
				children: n.error.message
			}),
			n.data && !r && /* @__PURE__ */ (0, b.jsxs)("p", {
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
				content: /* @__PURE__ */ (0, b.jsx)(Ce, { org: e })
			},
			{
				id: "sandbox-usage",
				label: "Sandbox usage",
				content: /* @__PURE__ */ (0, b.jsx)(X, { org: e })
			},
			{
				id: "measured-usage",
				label: "Measured CPU and memory",
				content: /* @__PURE__ */ (0, b.jsx)(ee, { org: e })
			},
			{
				id: "model-usage",
				label: "Model usage",
				content: /* @__PURE__ */ (0, b.jsx)(G, { org: e })
			},
			{
				id: "captain-history",
				label: "Captain history",
				content: /* @__PURE__ */ (0, b.jsx)(A, { org: e })
			},
			{
				id: "substrate-inventory",
				label: "Substrate inventory",
				content: /* @__PURE__ */ (0, b.jsx)(ke, { org: e })
			},
			{
				id: "github-app",
				label: "GitHub App",
				content: /* @__PURE__ */ (0, b.jsx)(j, { org: e })
			}
		] : []
	});
}
// src/components/platform/PlatformView.tsx
function Ie({ selectedOrg: e, onSelectOrg: t }) {
	let n = (0, y.useQuery)(a());
	return n.error ? /* @__PURE__ */ (0, b.jsx)("p", {
		role: "alert",
		className: "p-4 text-sm text-red-600",
		children: n.error.message
	}) : n.data ? n.data.user?.platformAdmin ? e ? /* @__PURE__ */ (0, b.jsx)(Fe, {
		org: e,
		onBack: () => t("")
	}) : /* @__PURE__ */ (0, b.jsx)(Le, { onSelectOrg: t }) : /* @__PURE__ */ (0, b.jsx)(Re, {}) : null;
}
function Le({ onSelectOrg: e }) {
	let t = R();
	return /* @__PURE__ */ (0, b.jsx)(N, { sections: [
		{
			id: "tenants",
			label: "Tenants",
			content: /* @__PURE__ */ (0, b.jsx)(Pe, { onSelect: e })
		},
		{
			id: "sandbox-usage",
			label: "Sandbox usage",
			content: /* @__PURE__ */ (0, b.jsx)(X, {})
		},
		{
			id: "substrate-inventory",
			label: "Substrate inventory",
			content: /* @__PURE__ */ (0, b.jsx)(ke, {})
		},
		{
			id: "substrate-metrics",
			label: "Substrate metrics",
			content: /* @__PURE__ */ (0, b.jsx)(p, {})
		},
		{
			id: "model-usage",
			label: "Model usage",
			content: /* @__PURE__ */ (0, b.jsx)(G, {})
		},
		{
			id: "budgets",
			label: "Budgets",
			content: /* @__PURE__ */ (0, b.jsx)(re, {})
		},
		{
			id: "captain-history",
			label: "Captain history",
			content: /* @__PURE__ */ (0, b.jsx)(A, {})
		},
		{
			id: "github-app",
			label: "GitHub App",
			content: /* @__PURE__ */ (0, b.jsx)(j, {})
		},
		{
			id: "infrastructure",
			label: "Infrastructure",
			content: /* @__PURE__ */ (0, b.jsx)(ye, {}),
			subsections: _e(t.data)
		}
	] });
}
function Re() {
	return /* @__PURE__ */ (0, b.jsxs)("section", {
		className: "flex flex-col gap-3 p-4 text-sm",
		children: [
			/* @__PURE__ */ (0, b.jsx)("h2", {
				className: "text-base font-semibold",
				children: "Platform admins only"
			}),
			/* @__PURE__ */ (0, b.jsx)("p", { children: "The platform dashboard shows every organization's use of gavel, so only platform admins can open it." }),
			/* @__PURE__ */ (0, b.jsx)("p", { children: "To become one, add this to your user's public metadata in Clerk (Users → your user → Metadata):" }),
			/* @__PURE__ */ (0, b.jsx)("pre", {
				className: "self-start rounded border border-border bg-muted px-3 py-2 font-mono text-xs",
				children: "{ \"gavel_role\": \"platform_admin\" }"
			}),
			/* @__PURE__ */ (0, b.jsx)("p", {
				className: "text-muted-foreground",
				children: "gavel reads it within 5 minutes; reload this page then."
			})
		]
	});
}
export { Ie as PlatformView };
