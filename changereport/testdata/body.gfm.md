## Change log

`main` → `feat/fees`

$\color{#b91c1c}\rule{20pt}{8pt}\color{#a16207}\rule{40pt}{8pt}\color{#475569}\rule{20pt}{8pt}$ 1 Breaking API changes · 2 Behaviour · 1 Moves

> [!NOTE]
> Impact left out: no symbol index for the base revision.

### Breaking API changes (1)

#### `api.Client.Get` pkg/api/client.go · **\~ Changed**

| Value | Before | After |
| --- | --- | --- |
| signature | `Get(id string)` | `Get(ctx context.Context, id string)` |

### Behaviour (2)

#### `log.Info` internal/log/log.go · **\~ Changed**

Same edit at 2 sites.

<details>
<summary>Show 2 sites</summary>

- a.Run (a.go)
- b.Run (b.go)

```diff
-logger.Info(msg)
+logger.Info(ctx, msg)
```
</details>

#### `fee.calc` internal/fee/fee.go · **\~ Changed** · $\color{#15803d}{\textsf{+4}}$ $\color{#b91c1c}{\textsf{−1}}$

Reached by 3 callers · +network.io

Affects `oipa-cli fee` · Commits [abcdef1](https://example.com/c/abcdef1234)

### Moves (1)

<details>
<summary>Show 1 change</summary>

- `util.Trim` internal/util/strings.go · **\+ Added** — Extracted from a.Run (a.go) into util.Trim (internal/util/strings.go) (3 statements).
</details>

### Unclassified (1)

<details>
<summary>Show 1 change</summary>

- `README` · **\~ Changed**
</details>