# ADR 0001: Wave 1 Foundation Stack

- **Status:** Accepted
- **Date:** 2026-12-02
- **Decision:** Implement MindWell Sri Lanka as a contract-first monorepo (`api/openapi.yaml`) with a Go + Gin modular monolith (`services/core`), PostgreSQL 17 (`pgx/v5`, `sqlc`, `goose`), Redis 7 + `asynq`, and Next.js 15 App Router + `next-intl` (`en`, `si`, `ta`) in `apps/web`.
- **Rationale:** Matches `docs/SPEC.md` binding decisions, enforces Sri Lanka PDPA readiness from day 1 (envelope AES-256-GCM encryption, blind indexes, hash-chained audit log, PHI log redaction, zero third-party analytics).
