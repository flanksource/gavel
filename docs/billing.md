# Billing hosted organizations through Clerk Billing

`gavel serve --auth clerk --sandbox substrate --billing clerk --billing-plans <file>` bills each
hosted organization through [Clerk Billing](https://clerk.com/docs/billing/overview), which charges
through Stripe. Organizations subscribe to plans in Clerk; gavel holds each one to what its plan
includes: compute minutes, the disk its sticky sandboxes hold, and how many sticky sandboxes it
keeps. Prices live in Clerk, and what each plan includes lives in gavel's plan catalog.

## What a plan includes

- **Compute minutes.** A minute is one minute of a run, from when it is submitted (so starting its
  environment counts, waiting in the queue doesn't) until it ends. Every run counts: push checks,
  test and lint runs, sticky or not, and agent runs. A sticky sandbox's time between runs doesn't.
  A run serve left running counts only as long as a run can live. The plans price a minute of a
  2 CPU, 8 GiB run, the size `--substrate-cpu` and `--substrate-memory` set: while billing is on,
  an organization admin can't change its size (`PUT /api/sandbox-size` answers 403), while a
  platform admin can.
- **Each period, or once.** A paid plan's minutes count from the start of the subscription's
  current billing period and reset when it renews. The default plan, an organization's with no
  subscription (Clerk's free plan), is `once`: its minutes are the organization's whole allowance
  and never reset. They count every run the organization ever ran, on any plan, including runs
  retention has since deleted (`org_deleted_runs` keeps how long they ran), so an organization that
  leaves a paid plan for the free one has free minutes only if it ran fewer than that in all.
- **Seats.** On a plan priced per seat in Clerk, each seat the organization pays for adds the
  plan's minutes: Basic with 3 seats includes 3 × 571 minutes a period. Seats add minutes only, not
  storage or sticky sandboxes. A plan not priced per seat counts as one seat.
- **Storage.** The disk its sticky sandboxes hold at once, as last measured. Once they hold it all,
  creating another sticky sandbox is refused.
- **Sticky sandboxes.** How many it may keep. At the cap, creating another is refused; a plan with
  none refuses the first.

Model tokens aren't part of a plan: organizations bring their own model keys.

## The plan catalog

`--billing-plans` is a YAML file (the chart writes it from `billing.default` and `billing.plans`):

```yaml
default: free_org
plans:
  - {slug: free_org, name: Free, minutes: 15, once: true, storage: 20Gi, stickySandboxes: 0}
  - {slug: hobby, name: Hobby, minutes: 200, storage: 20Gi, stickySandboxes: 1}
  - {slug: basic, name: Basic, minutes: 571, storage: 20Gi, stickySandboxes: 2}
  - {slug: standard, name: Standard, minutes: 2142, storage: 20Gi, stickySandboxes: 5}
  - {slug: team, name: Team, minutes: 2857, storage: 20Gi, stickySandboxes: 10}
```

Each `slug` is the plan's slug in Clerk Billing. `storage` is a Kubernetes quantity. The `default`
plan must be `once`, as an organization with no subscription has no billing period. Serve refuses
to start on a catalog with any problem, naming each. An organization subscribed to a slug the
catalog lacks has every run refused, naming the slug, until the catalog has it.

## Setting up Clerk

1. In the Clerk dashboard, enable Billing for organizations and create a plan for each paid entry
   of the catalog, with the catalog's slug and the plan's price. The free plan Clerk creates for
   organizations, slug `free_org`, is the catalog's `default`.
2. Add a webhook endpoint at `<publicURL>/api/billing/clerk/webhook`, subscribed to the
   `subscription.*` and `subscriptionItem.*` events.
3. Give serve the endpoint's signing secret (`whsec_…`) as the `CLERK_WEBHOOK_SIGNING_SECRET`
   environment variable (the chart: `billing.webhookSigningSecret`, written into gavel's Secret, or
   your own Secret with `secret.create=false`). Serve refuses `--billing clerk` without it.

With the chart, set `billing.enabled`, which needs `sandbox.enabled`.

## How gavel keeps each organization's plan

The webhook is served outside sign-in and verifies Clerk's signature (Svix), answering 401 to
anything Clerk didn't sign. An event is only a cue: for a subscription event of an organization,
gavel reads that organization's subscription from Clerk's Backend API and keeps the item running
now (active, past due, or canceled but running to its period's end), with its plan, status,
period and seats, in `org_billing`; when none runs it forgets the subscription, which puts the organization
on the default plan. So late, repeated and out-of-order events change nothing. An event for an
organization no one has signed in to gavel from is logged and ignored. When Clerk can't be read,
the webhook answers 502 so Clerk delivers it again.

Serve also reconciles every organization's plan with Clerk when it starts and every 6 hours:
it reads each one's subscription again the same way, catching an event that never arrived or one
for an organization before any of its members signed in. It logs the organizations whose plan it
corrected, which means the webhook missed something, and warns about each organization Clerk
couldn't answer for; the next reconcile tries those again.

If a paid period ends with no event moving it on, the next budget check reads the subscription from
Clerk again and keeps what follows. While Clerk can't answer, the ended period is kept, so minutes
go on counting from its start, and serve logs a warning saying so.

## Enforcement

The plan's minutes, storage and sticky sandboxes are budgets beside those the organization's
admins set (see [sandbox.md](sandbox.md)), held the same way:

- A run is refused (429) once the plan's minutes are used up, saying how many it used of how many,
  and when they reset or that they never do, and that an organization admin can upgrade its plan
  in Settings → Billing. Running runs stop once the minutes are used up, ending cancelled with why.
- A sticky sandbox beyond the plan's cap or storage is refused, saying which.
- While the organization's payment is past due (a renewal Clerk couldn't charge), every new run,
  sticky sandbox and push check is refused, saying an organization admin can pay it in Settings →
  Billing; the dashboard's actions answer 402. Runs already started finish.

## What members see

- **Settings → Billing** is Clerk's own section of the organization settings page
  (`/settings/organization-billing`): its plans, subscription, payment methods and statements.
  Clerk shows it to members with the `org:sys_billing:read` or `org:sys_billing:manage`
  permission, which organization admins have.
- **Settings → Usage and budgets** leads with the plan: its compute minutes and when they reset (or
  that they never do), its storage and its sticky sandboxes, each against what the organization
  uses (`GET /api/billing`, which answers 404 without `--billing`).
- While its payment is past due, every page tells every member, with a button that opens Billing.
- The platform dashboard's tenants list names each organization's plan and marks one past due or
  canceled.
