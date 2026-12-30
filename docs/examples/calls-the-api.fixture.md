---
traces:
  - kind: http_proxy        # a recording proxy every child is pointed at
    params: {mode: mitm, hosts: ["api.example.com"]}
    scope: test             # test (default) | file | run
    require: count > 0      # CEL over the kind's summary; false fails a passing fixture
  - kind: terminal          # runs the command under a PTY and records it
---

# Calls the API

| Name  | Command                                    | CEL                                                         |
| ----- | ------------------------------------------ | ----------------------------------------------------------- |
| fetch | curl -sS -o /dev/null https://api.example.com/health | http_proxy.entries == 1 && terminal.exit_code == 0 |
