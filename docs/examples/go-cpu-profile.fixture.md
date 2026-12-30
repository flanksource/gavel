---
exec: sh
goProfiles:
  cpu:
    file: cpu.pprof
    env: CPU_PROFILE              # or args: ["-cpuprofile={{.path}}"]
  heap:
    directory: heap               # every file the command writes there
    env: HEAP_PROFILE_DIR
---

# Go CPU profile

```sh
go test ./internal/safefs -run TestSafeRemove -cpuprofile="$CPU_PROFILE"
```
