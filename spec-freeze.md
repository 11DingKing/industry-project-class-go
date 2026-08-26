# Foundation specification freeze

| Area | Frozen decision |
|---|---|
| Boundary | Enterprise project lifecycle from proposal through archive; no prohibited topic such as ecommerce, inventory, CRM, attendance or reporting dashboard. |
| Persistence | SQLite through `database/sql` and modernc driver; real SQL only, no in-memory production store. |
| Migration | Ordered embedded migrations create 11 related tables and are idempotent through `schema_migrations`. |
| Transactions | Project creation, requirement freeze, assignment, review decision and archive each use explicit transactions spanning entities. |
| State machine | Projects, requirements, tasks, assignments and reviews reject illegal transitions. |
| Concurrency | Task claims use optimistic version checks and unique active assignment constraints; capacity is enforced in SQL. |
| Context/errors | Context travels HTTP -> service -> repository; sentinel errors retain `errors.Is` identity and map to stable API codes. |
| Worker | Outbox worker retries jobs with backoff, records permanent failure and stops on context cancellation. |
| HTTP | JSON API, request IDs, panic recovery, health/readiness, authentication and role checks. |
| Identity | Password login, hashed secrets, revocable expiring sessions, logout and role-scoped authorization. |
| Docker | Multi-stage build from real `./cmd/server`, health checks exercised on amd64 and arm64. |
| Tests | Domain, service, repository/migration, HTTP, rollback, concurrent claims, restart recovery and worker behavior. |
| Scale | `compact_10`: >=2000 non-test production Go lines, >=20 files, >=10 packages, >=1500 test Go lines; capacity 10 independent runtime boundaries. |
| Future capacity | Ten independent boundaries: transactional rollback, state transition guards, optimistic claim conflict, idempotency, session expiry/revocation, audit/outbox consistency, context cancellation, worker retry, evidence gating, archival conflict. |
