# MindWell Sri Lanka - agent context

Online therapy and counselling platform for Sri Lanka (Sinhala, Tamil, English).
Full spec: docs/SPEC.md. Treat it as binding. The "Key decisions" and
"Security, privacy and compliance" sections override anything else.

## Stack (do not change without asking)
Go + Gin modular monolith (services/core), PostgreSQL 17 via pgx + sqlc + goose,
Redis 7 + asynq, LiveKit for video, Next.js 15 App Router + Tailwind + shadcn/ui +
next-intl (apps/web), Flutter (apps/mobile, Phase 3). Contract-first API:
api/openapi.yaml -> oapi-codegen (Go) and openapi-typescript (web).

## Commands
make dev | make test | make lint | make migrate | make gen

## Hard rules
1. One task per branch: feat/MW-<EPIC>-<NN>-short-name. Commit messages start with the task ID.
2. Never log, return in errors, put in URLs, or send in SMS/email/push: message bodies,
   clinical notes, intake answers, assessment answers, risk details, phone, email.
3. Protected columns use internal/platform/crypto (envelope AES-256-GCM). Never store them plain.
4. Every handler calls internal/platform/authz before touching data; reads of clinical
   content call internal/platform/audit.
5. Modules never query another module's tables; use its service interface or an event.
6. No ORM, no raw SQL strings in Go code outside db/queries (sqlc).
7. No third-party analytics, pixels or session replay anywhere in the client or intake.
8. All UI strings through next-intl keys in en, si and ta files.
9. Money is int64 cents LKR. Credits only change through the entitlements service.
10. Ambiguity: build the narrowest version that passes the acceptance criteria and
    leave TODO(MW-Q-NN) referencing the open questions in docs/SPEC.md.

## Definition of done
See docs/SPEC.md, "Definition of done and testing". Tests are part of every task.
