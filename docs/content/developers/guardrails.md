---
title: "Guardrails"
weight: 2
---

Guardrails are design to help keep the product synced as it grows while maintaining healthy development standards for security, API usage and consistency, and code development consistency. It should feel like the same developer built many of these features because this guide should lay out rules to follow

## Variable names

✅ **Do** use longer more descriptive names

```go
carrierAnalysis := service.calculateAnalysisByContact(<some-contact-name>)
```

```go
// err is a standard name for `error` and this works well
err := service.DoThing(someArgs...)
```

❌ **Do Not** use un-descriptive variable names

```go
// not a good name because you don't necessarily know what service is doing the calculating
// or what analysis is being run/returned
analysis := service.calcAnalysisByContact(<some-contact-name)
```
