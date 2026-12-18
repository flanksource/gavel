## Change log

`main`<span style="color: #6b7280"> → </span>`feat/fees`

<span style="color: #b91c1c">███</span><span style="color: #a16207">████</span><span style="color: #475569">███</span> 1 Breaking API changes · 2 Behaviour · 1 Moves

> <span style="color: #1d4ed8">**Note**</span>
> Impact left out: no symbol index for the base revision.

### Breaking API changes (1)

#### `api.Client.Get` <span style="color: #6b7280">pkg/api/client.go</span> · <span style="background-color: #a16207; color: #ffffff; padding-top: 3px; padding-bottom: 3px; padding-left: 6px; padding-right: 6px; font-family: Verdana, sans-serif; font-size: 11px; white-space: nowrap">\~ Changed</span>

| Value | Before | After |
| --- | --- | --- |
| signature | `Get(id string)` | `Get(ctx context.Context, id string)` |

### Behaviour (2)

#### `log.Info` <span style="color: #6b7280">internal/log/log.go</span> · <span style="background-color: #a16207; color: #ffffff; padding-top: 3px; padding-bottom: 3px; padding-left: 6px; padding-right: 6px; font-family: Verdana, sans-serif; font-size: 11px; white-space: nowrap">\~ Changed</span>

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

#### `fee.calc` <span style="color: #6b7280">internal/fee/fee.go</span> · <span style="background-color: #a16207; color: #ffffff; padding-top: 3px; padding-bottom: 3px; padding-left: 6px; padding-right: 6px; font-family: Verdana, sans-serif; font-size: 11px; white-space: nowrap">\~ Changed</span> · <span style="color: #15803d">+4</span> <span style="color: #b91c1c">−1</span>

<span style="color: #6b7280">Reached by 3 callers · +network.io</span>

<span style="color: #6b7280">Affects </span>`oipa-cli fee` · <span style="color: #6b7280">Commits </span>[abcdef1](https://example.com/c/abcdef1234)

### Moves (1)

<details>
<summary>Show 1 change</summary>

- `util.Trim` <span style="color: #6b7280">internal/util/strings.go</span> · <span style="background-color: #15803d; color: #ffffff; padding-top: 3px; padding-bottom: 3px; padding-left: 6px; padding-right: 6px; font-family: Verdana, sans-serif; font-size: 11px; white-space: nowrap">\+ Added</span> — Extracted from a.Run (a.go) into util.Trim (internal/util/strings.go) (3 statements).
</details>

### Unclassified (1)

<details>
<summary>Show 1 change</summary>

- `README` · <span style="background-color: #a16207; color: #ffffff; padding-top: 3px; padding-bottom: 3px; padding-left: 6px; padding-right: 6px; font-family: Verdana, sans-serif; font-size: 11px; white-space: nowrap">\~ Changed</span>
</details>