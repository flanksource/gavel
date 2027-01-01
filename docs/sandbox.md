# Sandboxed runs on a container host

Hosted `gavel serve` runs tests, lint and push checks in sandbox jobs, and agent runs on
agent-substrate (see [agent-substrate](#agent-substrate)). On a single host, those jobs are docker
(or rootful podman) containers. Each job runs:

- read-only, as uid 1000, with every capability dropped and `no-new-privileges`;
- with a pids limit, its CPU and memory limits, and tmpfs for `/tmp`, `/workspace` and
  `/home/gavel`;
- on the `gavel-sandbox` bridge network.

It gets its run token and model keys through an env file that only the owner can read, and that
file is removed once the job starts. It never receives database or GitHub credentials.

The container isolation doesn't stop a job from reaching your private network: the database, the
cloud metadata endpoint, other services. The host firewall does that. `gavel serve` checks the
firewall before it runs any job, and refuses to start if the rules are missing. It prints the
commands to run, but never runs them itself, because they need root.

## Setup

1. Create the network:

   ```sh
   docker network create gavel-sandbox
   ```

2. Find its bridge interface. It's `br-` plus the first 12 characters of the network ID, unless
   the network names its own bridge:

   ```sh
   docker network inspect gavel-sandbox --format '{{.Id}} {{index .Options "com.docker.network.bridge.name"}}'
   ```

3. As root, let jobs reach `gavel serve`, and reject every other private destination. The ACCEPT
   has to come before the REJECT rules. Replace `BRIDGE`, `SERVE_IP` and `SERVE_PORT`:

   ```sh
   iptables -I DOCKER-USER -i BRIDGE -d SERVE_IP -p tcp --dport SERVE_PORT -j ACCEPT -m comment --comment gavel-sandbox
   iptables -A DOCKER-USER -i BRIDGE -d 10.0.0.0/8 -j REJECT -m comment --comment gavel-sandbox
   iptables -A DOCKER-USER -i BRIDGE -d 172.16.0.0/12 -j REJECT -m comment --comment gavel-sandbox
   iptables -A DOCKER-USER -i BRIDGE -d 192.168.0.0/16 -j REJECT -m comment --comment gavel-sandbox
   iptables -A DOCKER-USER -i BRIDGE -d 100.64.0.0/10 -j REJECT -m comment --comment gavel-sandbox
   iptables -A DOCKER-USER -i BRIDGE -d 169.254.0.0/16 -j REJECT -m comment --comment gavel-sandbox
   iptables -A DOCKER-USER -i BRIDGE -d 127.0.0.0/8 -j REJECT -m comment --comment gavel-sandbox
   ```

4. As root, keep jobs off this host's own services too. DOCKER-USER only sees traffic Docker
   forwards; a job connecting to the host itself through the bridge (to a database listening on
   it, say) is delivered through INPUT. Insert these at the top of INPUT, so no other rule
   accepts the jobs' traffic first:

   ```sh
   iptables -I INPUT 1 -i BRIDGE -m conntrack --ctstate RELATED,ESTABLISHED -j ACCEPT -m comment --comment gavel-sandbox
   iptables -I INPUT 2 -i BRIDGE -d SERVE_IP -p tcp --dport SERVE_PORT -j ACCEPT -m comment --comment gavel-sandbox
   iptables -I INPUT 3 -i BRIDGE -j REJECT -m comment --comment gavel-sandbox
   ```

   The rules don't survive a reboot on their own; persist them with your distribution's iptables
   service.

`gavel serve` reads both chains with `iptables -S DOCKER-USER` and `iptables -S INPUT`, so it
needs to be able to read iptables. It finds the rules by their `gavel-sandbox` comment and checks
that each ACCEPT comes before its REJECTs, and that no other INPUT rule accepts traffic from the
bridge before gavel's REJECT.

The check was written against the format `iptables -S` prints for these rules. It hasn't yet
been run against a live firewall. To check a host from inside a job, run
`GAVEL_SANDBOX_FIREWALL_TEST=1 go test -run TestTheSandboxFirewallConfinesJobs ./sandbox/`.

## The runner image

Sandbox jobs start from the runner image: the one `--sandbox-image` names for docker, podman and
kubernetes, and for substrate the one `--substrate-template`'s image template runs. `make runner-image` builds it from
`remote/runner.Dockerfile` (set `RUNNER_IMAGE` to tag it): this tree's linux gavel on
`flanksource/base-image-gavel-runner`, which holds Go, Node with pnpm, Python with uv, git, gh, yq,
gavel's linters and the Claude Code, Codex and Gemini CLIs, all at pinned versions, and runs as uid 1000 in
`/workspace` with `GAVEL_DB=off`. `remote/runner-checks.yaml` lists the binaries each release checks
in it. Each release publishes it as `ghcr.io/flanksource/gavel-runner:<tag>`; on substrate, register it
by digest as an image template (`ate-env manifest template --rootfs-image
ghcr.io/flanksource/gavel-runner@sha256:<digest>`) and name that template in the Helm chart's
`sandbox.substrate.template`.

## Podman

Podman works when it runs as root. Rootless podman isn't supported: its networking bypasses the
host's iptables rules, so `gavel serve` refuses it.

## Kubernetes

In a cluster, the Kubernetes executor runs each job as a Kubernetes Job and applies a
NetworkPolicy with the same egress rules.

## agent-substrate

`--sandbox substrate` runs each job as an environment of
[agent-substrate/env](https://github.com/agent-substrate/env) on an
[agent-substrate](https://github.com/agent-substrate/substrate) cluster: a gVisor sandbox
created from the runner image. The environment is deleted once the job exits or is cancelled.

- **Jobs.** A test, lint or push-check job runs through captain's substrate sandbox as a run of
  captain's `bash` model, whose prompt is the job's command: serve hands captain the job, the
  environment checks the job's commit out of serve's copy of the repository, and runs
  `gavel runner run-task`, which runs `gavel runner exec --run <id> --source .` there. The job
  clones its source from that checkout, so what it writes stays out of it, asks serve for its spec
  and posts its results over the environment's stdout and stdin, which serve answers with its run
  API as the run, and exits with the job's code, which the run reports. `gavel runner run-task`
  serves the run API on a socket, named in `GAVEL_RUN_API_SOCKET`, to what the run starts; serve
  answers a job's spec and results only. The job's output, and the environment's, are its log.
  The environment holds neither the run token nor serve's address, and can't reach serve.

- **Agent runs.** A hosted todo's steps need `--sandbox substrate`; under docker, podman or
  kubernetes they're refused. Each runs whole in its own environment, `gavel-run-<run id>`,
  through captain's substrate sandbox: serve hands captain the step, the environment checks the
  todo's commit (or its PR's head) out of serve's copy of the repository, and runs
  `gavel runner run-task`, which rebuilds the step's hooks there and runs it. Its events, tool
  calls and approvals come back to serve over the environment's stdout and stdin; its log is the
  run's log, its transcripts are ingested as it works, each into a session of the run's
  organization's whichever serve keeps it, so a serve that takes the run over counts its calls once
  (an API-mode step's from the transcript
  captain writes on serve's host of the turns its environment relays, kept at each turn; an agent
  step's API-mode fallback's and an API-mode model's verification judgements from the transcripts
  its environment ships as `api`), and its commits come back on its own
  branch, `gavel/<todo>-<run>`, which goes to GitHub for a GitHub repository. A plan-mode step
  (plan, triage, verify) proposes rather than edits, so whatever its run commits (an agent with no
  read-only sandbox in the environment can still edit) is discarded: it comes back on a branch of
  its own, never the one it continues on, which is deleted and never published. A step on a linked
  PR reads, pushes to and resolves threads on it by asking serve over that same channel, which
  serve answers with its run API as the run, for its PR's endpoints only; the environment holds
  no run token and can't reach serve, as a job's can't.
- **Presets.** A hosted repository's steps resolve captain runtime presets and profiles from its
  organization's (captain's database, in the organization's namespace), the repository's own under
  `.captain/presets` and `.captain/profiles`, and captain's built-ins; never from serve's own
  configuration or directories. Every member sees the organization's presets on its settings'
  **Runtime presets** page (`GET /api/settings/runtime-presets`, whose `canEdit` says whether the
  caller is an admin: an admin gets the presets editor, a member a list) and picks them for a run from the
  **Presets** menu beside a todo's Run and Plan buttons, its "Approve & Run" and "Run
  verification", and a new todo's "Run after creation", or under each step of its lifecycle
  button's menu, which remembers them per action; only an
  admin creates, edits or deletes them, and names under the selected preset the LLM token it uses
  for each provider. A run may pick presets but not a model, mode or fallbacks of its own; a
  preset overrides a step prompt's model only when its scope is `user`.
- **Cleanup.** A run works at most its timeout, an hour, whatever its step's own budget. Every
  ten minutes serve deletes `gavel-run-` environments older than a run can live (its timeout
  plus 15 minutes), left behind when serve stopped mid-run, and the organizations' templates
  no actor runs that are no longer their organization's (an old size or an old base template),
  or whose organization gavel no longer has. Substrate's access policy must let serve's identity
  list the atespace's actors and templates for this.
- **Deploys.** A serve that stops, as a deploy replaces its pod, first detaches from its agent
  runs, for up to 20 seconds: each runs on in its environment. The serve that starts takes each
  over where it runs, at its start and every minute, as the user who started it, and the step
  finishes as the one run it is. A run waiting on an approval keeps its question, which can be
  answered meanwhile. Serve keeps what it answered each call a run made of it, its todo tools
  and its pull request's host calls, so a run taken over hears the same answer when it replays
  a call, and the tool doesn't run again; a call the detach cut short runs again. A run whose
  serve stopped without detaching, as when its pod crashed, is taken over once that serve has
  stopped reporting for 90 seconds; one that can't be taken over is reclaimed then, failed with
  the reason, and its environment deleted. Test, lint and push-check jobs are let go of the same
  way, and the serve that starts takes each over once, at its start, for what is left of its
  timeout; its log is read again from its start, posting its results again is answered as the
  first post was, and its GitHub checks are completed once it ends, the Gavel / Verify of several
  cells once the last of them ends. A job that can't be taken over or that ran out of its time
  fails then, and one that never said where it runs fails at serve's start; so does a job in a
  sticky sandbox, whose lease only the serve that took it knew.
- **Sticky sandboxes.** An organization admin creates a sticky sandbox, by name, on the Sandboxes
  page of its settings (`POST /api/sticky-sandboxes`): an environment, `gavel-sandbox-<id>`, created from
  the organization's template and kept running, outside the `gavel-run-` sweep. A member starting
  a project's test or lint can pick one (`sandbox` in the action); the run then opens it instead
  of creating an environment, and leaves it running. Which projects share one is up to the
  organization; one per project is the intended use. A sandbox runs one run at a time, the rest
  waiting their turn in the order they started, for at most a run's lifetime, recorded as queued
  with why. Each run starts from an empty run directory and a fresh checkout, while the Go module
  and build caches, golangci-lint's cache and the npm and pnpm stores, in the runner's home outside
  it, persist. Its egress policy reaches the registries and GitHub (and `--substrate-egress`) and
  injects no model keys: its runs get none. Agent and push-check runs can't use one.
  - Before each run, and every minute for an idle one, serve brings the sandbox back to running:
    created again when its environment is gone, replaced when its organization's template changed
    (a new size or runner image), reverted to its last durable snapshot and resumed when it
    crashed, resumed when suspended. Replacing or re-creating it starts its caches empty; the run's
    log and events say what happened.
  - Substrate gives an actor 30 minutes after its worker is told to shut down to be suspended,
    then kills it, losing everything since its last durable snapshot. Serve suspends a sandbox on
    a draining worker synchronously to durable storage and resumes it elsewhere; a run using it is
    stopped after `sandbox.sticky.eviction` (a property, 15 minutes) so there is time to suspend.
    An idle sandbox is also suspended and resumed every `sandbox.sticky.snapshot` (6 hours),
    bounding what a crash loses.
  - A sandbox no run used for `sandbox.sticky.idleSuspend` (a property, 15 minutes; zero never),
    since it was created, a run last finished in it or it last resumed, is suspended to durable
    storage with its caches: it stops holding its size, and serve leaves it suspended until a run
    wants it, which resumes it and reports so as an environment event. Its disk still counts
    towards storage.
  - Deleting a sandbox stops the run in it, fails the runs waiting, and deletes its environment.
  - A sandbox counts at its template's full size for as long as it runs, whether or not a run uses
    it (`sticky_sandbox_spans`); the runs in it count nothing of their own. Usage shows it, and the
    concurrent CPU and memory budgets count it beside the runs, so a sandbox that doesn't fit is
    refused and the organization's other runs wait for room around it. A used-up cumulative
    budget refuses a run in a sandbox too, but stops no sandbox: an admin deletes it.
  - The Sticky sandboxes page lists the sandboxes in a table: each one's size, what it is doing
    (ready, running a run and how many wait, suspended while idle, not running, creating, failed
    and why, being deleted), its disk and when it was measured, and its utilization from
    `GET /api/sticky-sandboxes/utilization`, which counts over the last day, 7 days and 30 days how
    long its environment ran (its spans), how long runs used it, and how many runs started in it.
    The table shows the share of the running time runs used it in each window, and for the 30 days
    how many runs started and how long it ran. A run serve left running counts only as long as a
    run can live. Deleting a sandbox there asks first, saying what it stops.
  - Each sandbox's disk is measured while no run uses it, when serve looks after the sandboxes
    each minute and the last measurement is older than `sandbox.sticky.storage` (a property, 15
    minutes): `df -B1 -P /` in its environment, recorded as `sticky_sandboxes.storage_bytes`. Each
    measurement also keeps the most its organization's sandboxes held together in the UTC hour and
    day (`org_storage_hours`, `org_storage_days`), the storage chart's history; retention deletes
    hours after `retention.org_storage_hours` (3 days, as only charts of up to two days read
    hours) and days after `retention.org_storage_days` (400 days). On
    gVisor the root filesystem is an overlay over the image, so it counts only what the sandbox
    wrote since its environment was created; `/tmp` is a tmpfs and counts as memory. A rebuilt
    environment is unmeasured until its next idle turn. The Sticky sandboxes page shows each sandbox's,
    and above them the organization's total held now against its storage budget, with a bar, and
    charted over time from the hourly and daily peaks, where an admin adds or edits that budget; the Usage storage card shows the total held now.
  - With `--billing clerk`, the organization's plan caps how many sandboxes it keeps and the
    disk they hold; see [billing.md](billing.md).
  - Needs captain's `keepEnvironment` substrate option and its actor suspend, resume and revert
    calls, and serve's identity allowed to suspend, resume and revert actors in the atespace.
- **Image.** Environments are created from `--substrate-template`, which is required: an image
  template an operator registered with `ate-env manifest template --rootfs-image
  <image@sha256:…>`, which sets the image they run and their volumes.
  `--sandbox-image` is refused, since env creates no environment from an image of its own.
- **Organization templates and sizes.** Each organization's runs, jobs and agent runs alike, are
  created from its own copy of `--substrate-template`, `gavel-<gavel name>-<organization>-<hash>`, which
  gavel makes on the organization's first run. The copy runs what the base template runs at the
  organization's size, the CPU and memory substrate books on a worker and holds each environment
  to: the size set for the organization, else `--substrate-cpu` and `--substrate-memory` (chart
  `sandbox.substrate.size.cpu` and `.memory`), else the base template's own. A platform admin sets
  any organization's size on the platform dashboard; an organization admin sets their own on the
  Sandbox size page of its settings (`PUT /api/sandbox-size`), up to `--substrate-max-cpu` and
  `--substrate-max-memory` (chart `sandbox.substrate.maxSize`; empty caps nothing), and serve
  refuses a default above them. A new size rebuilds the organization's sticky sandboxes, their
  caches empty, before their next run. A copy builds no golden snapshot, so a run starts at once from
  the image, even right after its template was made. A template can't change, so the hash names
  the base template's UID and the size: registering the runner's next image under the same name,
  or a new size, gives each organization a new template on its next run, and the sweep deletes
  the old ones once nothing runs them. Each run records its template and size
  (`sandbox_runs.template`, `cpu_millicores`, `memory_bytes`). Substrate's metrics name an
  environment's template, so an organization's actual CPU and memory show under its template's
  name. Serve's identity must be allowed to get, create, list and delete actor templates in the
  atespace, which its `editor` role allows. A run whose organization can't get its template
  fails without being recorded, saying why. Every member sees the template on the Sandbox size page,
  read-only (`GET /api/sandbox-template`): its name and UID (none until a run or sticky sandbox
  makes it; reading it makes nothing), the base template and size it was copied at, the runner
  image, and the hosts runs reach besides their model APIs (`DefaultSubstrateEgress` and
  `--substrate-egress`). A sticky sandbox still on an older template says so until it is rebuilt.
- **Shared caches.** With `--substrate-cache-proxy-url` (chart `sandbox.substrate.cache`), each run
  mounts a copy of its organization's caches at `/cache`, with `GOMODCACHE`, `GOCACHE`,
  `GOLANGCI_LINT_CACHE` and pnpm's store pointing there. [gavel-proxy](https://flanksource.github.io/gavel-proxy/)'s
  CSI driver serves them from the node, so its chart must be installed in Substrate's cluster, with
  Substrate's external volumes enabled.
  - Only `test`, `lint` and `push-check` runs of a repository's default branch add to the caches, as
    whatever is in them other runs execute. Agent runs and runs of other branches read them, and
    what they write goes with them. gavel-proxy's `csi.publish.stores` says which caches may be
    added to at all.
  - A run goes without the cache, and its events say why, when gavel-proxy can't be reached before
    the run starts or doesn't take the run's actor, or when its repository isn't named
    `<owner>/<repo>`, as in a nested GitLab group.
  - To empty one organization's caches, run `gavel-proxy org clear-cache <organization ID>` in the
    `gavel-proxy-csi` pod of each node, as each node holds its own. Runs already going keep their
    copy, but add nothing.
  - Sticky sandboxes keep their own caches and don't mount these. The organization has a second
    template for runs with the cache.
  - The caches don't count towards the organization's storage budget, unless
    [SSH workspaces](workspace-ssh.md) are on: gavel-proxy then holds both to it together.
  - gavel signs each run's grant with `--proxy-grant-private-key` and calls gavel-proxy with
    `GAVEL_PROXY_SERVICE_TOKEN`; the Secret needs `signing.pem` and `service-token`. gavel-proxy
    downloads the run's source from `/api/workspace/source` to check what a run adds.
- **Usage.** Every member sees what the organization used on the Usage and budgets page of its
  profile. A card per resource (CPU, memory, storage, tokens, model cost) sets its use against the
  budget that caps it (its budget over a window before one at once, never one for some models
  only), or shows this month's use when none does; picking a card charts that resource: what it
  came to so far over a window, the budget's own by default, or the last 7, 30 or 90 days, or a
  custom range of UTC days. The budget is a horizontal line where it counts the window drawn
  (storage's in any window), and for a calendar window (this month, week or day) a dashed line
  runs at the pace so far to where it resets. Windows run in UTC, weeks from Monday, as budget
  windows do. The chart reads `GET /api/usage/series` (`?window=` datemath, or `?from=&to=` RFC
  3339, at most 400 days; `?model=` keeps the calls of the models a budget pattern matches): hour
  buckets for windows up to two days, else UTC days, which add up to what the budgets count;
  storage is the most the sticky sandboxes held in each. The month's breakdown (`GET
  /api/usage?window=now/M`) waits behind a disclosure below the budgets. Its runs'
  CPU and memory count what each was sized at for as long as it ran, whatever it used of it:
  core-hours and GiB-hours, and the cores and GiB its runs hold now. A run serve left running when
  it stopped counts only as long as a run can live. Its model calls count their tokens by kind
  and their cost in USD: what the provider reported for each call, else its list price, each kind
  of token at the model's price for it; a call priced in another currency counts its tokens but
  not its cost. A call on a member's own key counts too, though the member pays for it. Counted tokens are input, cache writes, output and reasoning; cache reads are
  shown but not counted, as the providers leave them out of their input limits.
  Its admins also see its measured CPU and memory there, sampled from substrate's Prometheus
  through Mission Control (`--mission-control-org-view`, see
  [platform-dashboard.md](platform-dashboard.md#measured-cpu-and-memory)).
- **Budgets.** An organization admin adds and edits its budgets on the same page, in a dialog that
  previews the amount against what the organization used in the window or holds now and says
  what happens once it is reached (`/api/budgets`); the budgets table shows each one's scope, use,
  progress, when it resets and how near its limit it is. At most
  one per resource and kind; without one, nothing is capped. A cumulative budget caps what the
  organization uses in a window, such as this month (`now/M`): core-hours, GiB-hours, counted
  tokens or USD. A window reaches back at most 31 days on any day: `now/M`, `now-30d`, `now/w`
  and `now/d` do, while `now/y` or `now-90d` are refused. A concurrent one caps the cores or GiB its runs hold at once. CPU and memory
  budgets hold back every run; token and model cost budgets hold back agent runs only, as only
  they call models, whoever's keys they are on. Storage has only a concurrent budget, in GiB, of the disk the organization's
  sticky sandboxes hold as last measured: once they hold it all, creating another sticky sandbox
  is refused (429), while the ones it has go on serving runs and none is deleted. A token or
  model cost budget can also count the calls of some models only, beside the one for every model:
  its model (`?model=` on `PUT`/`DELETE /api/budgets/{resource}/{kind}`, as model IDs can hold
  `/`) is a pattern matched as `collections.MatchItems` does, whatever its case: `claude*` every
  Claude model, `claude-opus-*` every Opus, and one without `*` that model alone. `GET
  /api/models` lists the models a budget can name, captain's catalog and those the organization
  called, and with `?pattern=` which of them the pattern matches, as the budget dialog previews.
  Budgets are enforced:
  - A run is refused when a cumulative budget it counts towards is used up, or when it is bigger
    than a concurrent budget on its own. Its record fails saying why, and a project action
    answers 429.
  - A run that would take the organization over a concurrent budget waits its turn, first in
    first out, recorded as queued with why, which the Runs view, a push's output and an agent
    run's log show. It starts once a run ends and it fits, or an admin raises the budget, and
    fails after `sandbox.queue.timeout` (a property, 15 minutes). Its token is signed when it
    starts. A run left queued when serve stopped fails at serve's start.
  - Running runs stop once a cumulative budget that covers them is used up, ending cancelled with
    `stopped: <why>`: serve checks every organization with a running run each
    `sandbox.budget.interval` (a property, 30 seconds), and an agent run's organization after each
    of its transcripts is ingested. An agent run's spend is also capped at what the model cost
    budgets for its step's model leave, and the credential provider is refused the organization's
    model keys once its token or model cost budget for every model is used up: a key serves every
    model, so a budget for some models never refuses it. A member's own key is held to them as
    the organization's are.
  - A budget for some models refuses a hosted step up front when the step's model, as its spec
    names it (an alias such as `opus`) or as captain resolves it, matches it. Otherwise it stops
    the runs that called a model it matches, as their ingested transcripts show, and no other.
  - Lowering a concurrent budget below what runs hold stops none of them; new runs wait.
  - What runs hold at once is counted in serve's memory, so serve runs as one replica.
  - Usage is also rolled up. Each `usage.rollup.interval` (a property, 15 seconds) serve recounts
    the turns whose model calls captain filed or changed since its last pass
    (`captain_model_calls.updated_at`, reading the last 5 minutes again for writes that committed
    late) into each organization's model use by hour and day (`org_model_turn_usage`,
    `org_model_usage_hours`, `org_model_usage_days`), and rolls each UTC hour once it has been
    closed 5 minutes into the CPU, memory and runs started of every organization
    (`org_usage_hours`, `org_usage_days`); an agent run's transcripts are recounted as they are
    kept. `usage_rollup_progress` records how far each has read. Budgets read each window's use
    from the rollups beside the raw tables, which decide, and log where the two differ by more
    than a thousandth of the budget: `organization <id>'s <budget> uses <n> since <start> by the
    raw tables, but <n> by the usage rollups`. The rollups count the model calls of a window's
    first hour whole, and a call captain files itself up to an interval late. Retention deletes
    per-turn rows and hours after `retention.org_model_turn_usage`,
    `retention.org_model_usage_hours` and `retention.org_usage_hours` (32 days, a day more than a
    budget reaches) and days after `retention.org_model_usage_days` and
    `retention.org_usage_days` (400 days).
- **Versions.** gavel speaks Substrate 1.0.0-rc.2 and env `56424de` or later.
- **Egress.** Substrate denies every destination an actor's egress policy doesn't allow. gavel
  gives each environment, a job's or an agent run's, a policy that allows proxy.golang.org,
  sum.golang.org, storage.googleapis.com, registry.npmjs.org, pypi.org, files.pythonhosted.org,
  github.com, codeload.github.com, objects.githubusercontent.com, release-assets.githubusercontent.com and api.github.com, plus any `--substrate-egress` hosts,
  over TLS on 443, and never gavel serve, which a run asks over its own channel.
- **LLM tokens.** Organization admins add Anthropic API keys (any Console key starting `sk-ant-`,
  scoped to one workspace), OpenAI API keys, OpenRouter API keys, Gemini API keys (Google AI
  Studio's, starting `AIza`), DeepSeek API keys and TypeSafe (Jev) API keys under LLM tokens, in
  the organization settings' Connections, where each provider shows its logo. DeepSeek's and
  TypeSafe's models run API-mode steps only; Google's run API-mode steps, and CLI-mode steps (a
  preset or `.gavel.yaml` naming, say, `cli:gemini-3.8-flash`) on the Gemini CLI, whose reported
  token counts count towards the organization's usage under its model. Each key is named, several per
  provider. The first key for each provider becomes active. **Use for runs** changes the default
  for new runs only. A key keeps its provider: an OpenAI API key, whose `sk-` also starts
  Anthropic's and OpenRouter's keys and a Claude subscription, is refused when it starts as one of
  theirs, as is a DeepSeek or TypeSafe key. `sk-` starts OpenAI's and DeepSeek's keys alike, so it
  names neither, and TypeSafe's keys start with nothing gavel knows of; the check with the
  provider tells them. Admins can check a key with its provider before saving it (`POST
  /api/model-keys/check`, which lists models with it). The page shows each key's
  last four characters, who set it and when, and how many runs started with it this month and
  when the last did; platform admins see the same, read-only, on the organization's platform
  page. An admin narrows what a key's runs may call, under its card's **Models**
  (`PUT /api/model-keys/{id}/models`, the catalog's models and their efforts from `/api/models`): the
  models of its provider it enables, as captain's catalog knows them (an OpenRouter key's are
  `vendor/model`), each with the efforts it enables among those the model takes, and a default
  model and effort; a key enabling models names a default model, and one enabling none enables
  every model. A hosted repository's step runs on the default model of the key its model's
  provider uses in place of the model gavel's own step prompt names (`claude`, or triage.new's
  `api:luna:high`), keeping the mode and effort that prompt names. An organization with no key of
  that provider runs the step on the default model of the earliest-added key its runs use of
  another provider that runs the step's mode, OpenRouter's aside (so Google's, DeepSeek's and
  TypeSafe's keys stand in for API-mode steps alone), or else on that provider's default model in
  the step's mode as captain's catalog knows it: an organization with only an OpenAI key runs `claude` steps on
  Codex as an agent. Codex has no read-only sandbox in the environment, so its plan-mode steps
  (plan, triage, verify) are bounded by the environment alone, unenforced, and their commits are
  discarded. A model the repository's
  `.gavel.yaml`, its own prompt file or a preset names wins, and the run dialog and previews show
  the model the step runs on. A step asking for a model the key its run uses doesn't enable runs on the key's
  default model; one asking for no effort, or one the model doesn't enable there, runs at the
  key's default effort when the model takes it, else the first the key enables for the model. The run's record, and its **Model** on the
  Runs page, say what the step asked for then. A step's fallback models run the same way on the key
  their own provider's runs use, a fallback naming no effort taking the step's when it is of the
  same provider; a fallback that key doesn't enable, or whose provider the organization has no key
  of, is dropped, and the run's record (`droppedFallbacks`) and its **Fallbacks dropped** on the
  Runs page name it. A run's spend stops at what the model cost budgets of its model and its
  fallbacks leave. A token can have its own budget (its card's **Budget**, which says how much of
  it is used and when it is used up, or `PUT`/`DELETE /api/model-keys/{id}/budget`, `{"resource": "usd" or "tokens", "amount", "window"}`, the windows
  organization budgets take), which counts the calls of the runs that started with it to its
  provider's models, Claude's through OpenRouter included, from when it was set up: once it is
  used up, an agent run that would use the token, for its model or a fallback's, is refused
  saying so, the runs that started with it stop as a used-up organization budget stops them, and
  the credential provider is refused it. A token's session limits (its card's **Limits**, or `PUT
  /api/model-keys/{id}/session-limits`, `{"cost", "maxTurns", "maxTokens", "requestTimeout"}`, zero
  or empty leaving one to the step) hold each agent run that started with it: the most it spends in
  USD, its agent's turns (at most 100), the output tokens of each model call, and how long one
  request to the provider may take before the run gives it up and retries it (a duration such as
  `2m`, captain's `budget.requestTimeout`; Claude and API-mode runs apply it, Codex runs don't and
  captain warns). They lower the caps a step names and never raise them, the lowest of each key a
  run uses winning. A member's own key of a provider (a Claude subscription or Anthropic API key,
  under their profile's Model keys) takes the place of the organization's for the agent runs they
  start: those runs call any model, at any effort the model takes, gavel's own steps keep their
  prompt's model on it, and a step whose prompt's provider neither has a key of runs on the
  member's own key before another of the organization's. Their calls on it count towards the
  organization's usage and budgets as any run's do; each session of a run's transcript records the
  run (`session_owners.run_id`), whose keys tell its calls apart for a token's budget. An admin
  names, for each of the organization's runtime presets, a token per provider (`PUT
  /api/preset-model-keys/{preset id or name}`, `{"<provider>": "<token id>"}`; members read every
  preset's with `GET /api/preset-model-keys`): a run whose presets name one uses it for that
  provider, the last of its presets naming one winning, in place of the member's own key and the
  one the organization's runs use, and on what that token enables. A provider its presets name
  none for uses what it would without them. Deleting a token a preset names, while its provider
  has others, names the one the preset uses instead, as deleting the in-use one does; deleting a
  preset forgets its tokens. Keys never enter the environment, and `--sandbox-secret-env` is refused. Substrate's
  egress gateway injects them into requests instead: each run's policy names, for the key each
  provider's runs use, the model API host, the header to replace and the URI
  `ate-secret://gavel/<--substrate-gavel-name>/<run id>/<provider>`, and the job gets a
  placeholder in the variable the agent reads. Substrate's credential provider resolves the URI
  by asking this gavel's `/api/credentials/fetch` with `GAVEL_CREDENTIAL_PROVIDER_TOKEN`; gavel
  answers only for an active run, asked for by that run's own environment, with the key the run
  started with or, once that key is removed, the one runs use then. An agent run names the
  provider of its step's model (`provider` in its spec, as captain resolves the model: `anthropic`
  for Claude Code, `openai` for Codex) and is refused, saying which, when its organization has no
  key of that provider. It is given that provider's key, and the key of each other provider its
  fallbacks call (`fallbackProviders` in its spec), alone, so it reaches no other provider's API
  with the organization's keys and counts only as a run of those keys; a test, lint or push-check
  run, which names no model, is given Anthropic's key runs use. An OpenRouter step runs on
  Claude's transport with `ANTHROPIC_BASE_URL` pointing at OpenRouter, so a run never holds
  Anthropic's key and OpenRouter's token at once: an OpenRouter step names no fallbacks, OpenRouter
  is never a fallback, and a run calling both is refused; saving a preset whose model chain breaks
  either rule is refused too, and so are presets that each pass alone but together give an
  OpenRouter model fallbacks: the step's preview and run refuse them, naming the presets. gavel
  serve logs what each run's policy injects
  (`sandbox run <id> in substrate environment …: the egress gateway injects <host> <header> from
  <URI>`, or `no credentials`) and each key it hands out (`credential fetch for run <id>`), so a
  run that reaches the model API without its key shows whether gavel asked for the key and
  whether the gateway fetched it. The job must trust the gateway's CA for those hosts: mount
  Substrate's `egress-mitm.ate.dev` trust bundle through the template's `systemInfo` volume and
  pass its path as `--substrate-trust-bundle`.
- **Control plane.** gavel serve sets egress policies through ate-api-server
  (`--substrate-control`), authenticating with `--substrate-token-file`, such as a projected
  ServiceAccount token with the `api.ate-system.svc` audience, which Substrate's access policy must
  allow to manage actors in the atespace. `--substrate-ca-file` verifies its certificate.
- **Substrate in another cluster.** When gavel serve runs outside Substrate's cluster, both APIs sit
  behind an ingress that requires a client certificate. `--substrate-client-cert` and
  `--substrate-client-key` present it, and both APIs are then reached over TLS verified against the
  system roots, or `--substrate-ca-file`. The certificate and `--substrate-token-file` are read on
  every connection and call, so renewed ones are picked up without a restart. The token is then
  minted in Substrate's cluster for a ServiceAccount there, since this cluster's tokens aren't
  trusted by it.
- **API.** gavel reaches Substrate only through captain's `pkg/substrate`: its client, and the
  CredentialProvider API `gavel credential-provider` serves through
  `substrate.RegisterCredentialProvider`. captain generates Substrate's and env's gRPC packages at
  the versions it pins, so following a Substrate release is a captain bump.

- **User.** A job runs as the user its image names, uid 1000 in the runner image; gVisor is what
  isolates it.

### Running the substrate e2e

These tests run on a live cluster, whose runner image must be this gavel's, since the environment
runs its `gavel runner run-task`. `TestPushChecksRunOnSubstrate` (`pr/ui`) runs a failing and a
passing push check through the dispatcher: each job runs in a checkout of the pushed commit, asks
a run API on the host over its run's channel and exits with the check's verdict.
`TestSubstrateExecutorAgainstACluster` (`sandbox/substrate_e2e_test.go`) runs a job directly. It
checks the job's output and exit code, that it runs at its commit and reads its spec over its
run's channel while holding no run token, that it reaches proxy.golang.org but neither serve's
address nor example.com, which it can't resolve, that it holds only a placeholder for its model
key while httpbin.org receives the real one, and that its environment is deleted afterwards. On a kind
cluster running Substrate 1.0.0-rc.2 and env `56424de`:

1. From a Substrate `v1.0.0-rc.2` checkout, create the cluster
   (`KIND_CLUSTER_NAME=gavel-substrate-rc2 hack/create-kind-cluster.sh`) and install the release's
   images, letting env's API through the router:
   `ATE_INSTALL_KIND=true go run ./cmd/ate-setup deploy ate-system --rollout-timeout 5m
   --image-repo ghcr.io/agent-substrate/substrate --image-tag v1.0.0-rc.2 --sandbox-classes=gvisor
   --credential-provider='{"name":"k8s.io"}'
   --ingress-allowed-spiffe-ids=spiffe://cluster.local/ns/ate-system/sa/atenet-client,spiffe://cluster.local/ns/ate-env/sa/default`.
2. From an env `56424de` checkout, build `ate-env-api` and `ate-env-guest` into the cluster's
   registry (`KO_DOCKER_REPO=localhost:5001/<name> ko build --bare ./cmd/<name>`), deploy env with
   the release's worker (`go run ./cmd/ate-env manifest --api-image <ate-env-api@sha256:…>
   --worker-image ghcr.io/agent-substrate/substrate/ateworker-gvisor@sha256:<v1.0.0-rc.2's> |
   kubectl apply -f -`), make `system:serviceaccount:ate-env:default` a global `owner`
   (`kubectl ate create access-policy --global`) so it can create its atespace, and restart
   `ate-env-api`.
3. Register the image templates with `go run ./cmd/ate-env manifest template --guest-image
   <ate-env-guest@sha256:…> --snapshots-bucket gs://ate-snapshots/ate-env/ | kubectl ate create
   actor-template -f -`: `default-template` as it is, and `gavel-runner` with `--template
   gavel-runner --rootfs-image localhost:5001/gavel-runner@sha256:<digest>`, plus a `systemInfo`
   volume holding the `trustBundle` named `egress-mitm.ate.dev` as `trust-bundle.pem`, mounted on
   the guest container at `/run/ate/egress-trust-bundle`. rc.2 refuses a template's own
   `snapshotConfig.storageLocation`, which `ate-env manifest template` writes: delete it.
4. Create a Secret `model` with key `key` (value `gavel-e2e-injected-credential`) in namespace
   `gavel-e2e`, and, for the hosted agent run, a Secret `anthropic-api` with key `key` holding an
   Anthropic API key. Allow atespace `ate-env` that namespace in the
   `k8s-credential-provider-namespace-policy` ConfigMap (restart the provider).
5. Create ServiceAccount `gavel-e2e/gavel`, make it an `editor` of atespace `ate-env`
   (`kubectl ate create access-policy -a ate-env`), and mint its token:
   `kubectl -n gavel-e2e create token gavel --audience api.ate-system.svc > gavel.token`.
6. Point a Service at the host so jobs reach the test's stand-in for serve: Service
   `default/gavel-host` on port 18080 with an EndpointSlice holding the kind network's gateway
   (`172.18.0.1`).
7. Port-forward the APIs: `kubectl port-forward -n ate-env svc/ate-env-api 7777:7777` and
   `kubectl port-forward -n ate-system svc/api 8443:443`.

Then run:

```sh
GAVEL_SANDBOX_SUBSTRATE_TEST=1 GAVEL_SUBSTRATE_TOKEN_FILE=gavel.token go test ./sandbox ./pr/ui \
  -run 'TestSubstrateExecutorAgainstACluster|TestPushChecksRunOnSubstrate|TestAPushCheckOutlivesItsServeOnSubstrate|TestHostedTodoRunsOnSubstrate|TestOrgBudgetsHoldOnSubstrate|TestOrgTokenBudgetsHoldAgentRunsOnSubstrate|TestStickySandboxStorageOnSubstrate|TestAnIdleStickySandboxIsSuspendedOnSubstrate'
```

`TestAPushCheckOutlivesItsServeOnSubstrate` (`pr/ui`) lets go of a push check mid-job, as a deploying
serve does, and has another serve take it over in its environment: the check passes, its log is
the whole job's, once, its results are stored once, and its environment is deleted at its end.

`TestStickySandboxStorageOnSubstrate` (`sandbox`) measures a sticky sandbox's disk with the guest's
own `df`: 64 MiB written to its home count, 32 MiB written to `/tmp`, memory, don't.

`TestAnIdleStickySandboxIsSuspendedOnSubstrate` (`sandbox`) suspends a sticky sandbox no run used for
`IdleSuspend`: it leaves its worker, whose allocated actors, CPU and memory drop, and the next run
resumes it with what it wrote to its home still there. With `-v` it logs how long resuming took.

`TestRunsShareTheirOrganizationsCachesOnSubstrate` (`pr/ui`) runs push checks that download a Go module
and an npm package and lint, until a check of another repository of the organization finds all three in
its caches. It also checks that another branch's downloads aren't shared, that another organization's
caches start empty, and that a run goes without them when gavel-proxy is down or refuses its actor.
It needs gavel-proxy and its CSI node plugin installed, with Substrate's external volumes enabled and
`csi.publish.stores` holding `go-mod`, `go-build`, `pnpm` and `golangci-lint`, and is skipped unless
`GAVEL_PROXY_URL` is gavel-proxy's address from the host. `GAVEL_PROXY_SECRETS` is a directory with
gavel-proxy's `ca.crt`, its `service-token` and the grant key `grant.key`. gavel-proxy's
`auth.issuer` must be `GAVEL_PROXY_SOURCE_URL`, an https address of the host in the cluster, which the
test serves at `GAVEL_PROXY_SOURCE_LISTEN` with `source.crt` and `source.key` from the same directory.
`GAVEL_SUBSTRATE_IMAGE`, when set, is the runner image, by digest, its runs use in place of the
template's, such as one holding this tree's gavel.

`TestOrgBudgetsHoldOnSubstrate` (`pr/ui`) holds an organization's push checks to its budgets: they
run from its own copy of the runner template at its size (1 core, 1 GiB, read from
`/proc/meminfo`), a second check waits while the first holds the organization's one concurrent
core and starts once it ends, and a used-up CPU budget stops a running check, deleting its
environment, and refuses the next. It needs `gavel-e2e/gavel` to create and delete templates in
`ate-env` (an `editor`), and deletes the template it made.

`TestOrgTokenBudgetsHoldAgentRunsOnSubstrate` (`pr/ui`) holds an organization's agent runs to its
token budget against the real model: a plan step runs from the organization's template and its
tokens count, a run whose budget its first transcript uses up is stopped and its environment
deleted, and the next is refused with 429. Like `TestHostedTodoRunsOnSubstrate` it needs the
template's image to hold this tree's gavel: an environment whose captain is older than the host's
refuses the run's spec (`invalid schemaStrictness "repair"` from a captain before v0.0.78).

`TestHostedTodoRunsOnSubstrate` runs a hosted todo's plan step whole in an environment against the
real model, so the `gavel-runner` template's image must hold this tree's gavel; on failure it logs the environment's
output and the tool calls that failed. After the kind node restarts, recreate env's worker pods
(`kubectl delete pods -n ate-env -l pod-template-hash=<hash>`): Substrate keeps their old
addresses, and an environment then starts but never answers.

`GAVEL_SUBSTRATE_ENV_API`, `GAVEL_SUBSTRATE_CONTROL`, `GAVEL_SUBSTRATE_TEMPLATE`,
`GAVEL_SUBSTRATE_SERVE_LISTEN`, `GAVEL_SUBSTRATE_SERVE_URL`, `GAVEL_SUBSTRATE_CREDENTIAL`,
`GAVEL_SUBSTRATE_CREDENTIAL_URI` and `GAVEL_SUBSTRATE_AGENT_CREDENTIAL_URI` override the defaults
the steps above set up.
