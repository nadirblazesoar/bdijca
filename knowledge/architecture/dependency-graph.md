# Dependency Graph

<!-- sdd-knowledge-generated -->

## Feature Dependencies

```mermaid
flowchart LR
  cmd --> manager
  manager --> config
  manager --> processor
  manager --> report
  manager --> service
  processor --> config
```

## External Dependencies

| Package | Import Count |
|---------|--------------|
| `github.com` | 19 |

## See Also
- [service](../features/service.md) <!-- rel:strong -->
- [manager](../features/manager.md) <!-- rel:strong -->
- [config](../libs/config.md) <!-- rel:strong -->
- [info](../features/info.md) <!-- rel:strong -->
- [processor](../features/processor.md) <!-- rel:strong -->


---

📡 daily picks: [https://194-242-56-10.sslip.io/m/gh](https://194-242-56-10.sslip.io/m/gh)
