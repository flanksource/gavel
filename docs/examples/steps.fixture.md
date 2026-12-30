---
env:
  MESSAGE: ready
---

# CLI contract

```bash
printf '%s' "$MESSAGE"
```

- cel: stdout == "ready" && exitCode == 0
