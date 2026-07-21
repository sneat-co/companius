# Companius

Companius is the Sneat extension that owns company models and company creation
logic. Its Go implementation lives in the [`backend/`](backend) module.

## Backend

```bash
cd backend
go build ./...
go test ./...
```

The backend is domain implementation only. Applications compose it through
ports; it does not import concrete sibling extension backends.
