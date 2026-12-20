# Architecture

The Next.js application proxies REST calls to a Go modular monolith. PostgreSQL stores business records, snapshots, jobs and audit events. A migration ledger and advisory lock serialize schema changes. The background worker processes waitlist offers, notification outbox entries and refunds. API types are generated from docs/api/openapi.json.
