---
connections:
  lab: {type: sqlite, url: "file::memory:"}
---

| Name | Connection | Query | CEL |
| --- | --- | --- | --- |
| Read one row | lab | SELECT 1 AS n | rowCount == 1 && row.n == 1 |
