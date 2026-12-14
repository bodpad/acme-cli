# acme-cli

`acmectl` — command line for Acme Widgets operations.

```
go build ./cmd/acmectl
./acmectl orders list --date 2026-12-01
./acmectl version
```

Reads `ACME_API` (default `http://localhost:3001`) and `ACME_TOKEN`.
