# Industry Project Class Platform

Industry Project Class Platform coordinates enterprise production and technology-upgrade projects used in vocational undergraduate courses. It models project approval, requirement freeze, task assignment, mentor review, evidence-based assessment, intellectual property confirmation and archival.

The backend is a Go HTTP service backed by SQLite with versioned migrations. Roles include professional leads, enterprise mentors, student members, laboratory administrators and joint quality reviewers. Sessions are revocable and expire server-side. Every state-changing action is transactional and audited.

Run locally:

```bash
GOTOOLCHAIN=local go run .
```

The default listener is `:8080`, database path is `./data/industry.db`, and `GET /healthz`/`GET /readyz` expose liveness and dependency readiness. Docker builds the same `./cmd/server` entry point.
