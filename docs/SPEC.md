# MindWell Sri Lanka — Development & Task Breakdown

Dec 2, 2026 · @Malin Jayaweera

## How to use this document

This is the build spec for MindWell v1, written so an AI coding agent (Gemini CLI or Gemini Code Assist) can execute it one task at a time while you review. Phases 0 to 3 are v1 scope; Phase 4 is listed so the data model leaves room for it.

Every task has an ID in the form `MW-<EPIC>-<NN>` (for example `MW-AUTH-03`), acceptance criteria, dependencies and a size. Size is review effort, not agent time: **S** under half a day, **M** 1 to 2 days, **L** 3 to 5 days.

Rules the agent must follow on every task:

1. One task per branch, named `feat/MW-AUTH-03-short-name`; every commit message starts with the task ID.
2. Do not change the stack or add a dependency that is not listed in the Tech stack section without stopping to ask.
3. Schema changes only through numbered migrations; queries only through sqlc. No ORM.
4. Never log protected data: message bodies, clinical notes, intake answers, risk details, assessment scores. Logs carry IDs only.
5. Never add third-party analytics, ad pixels or session-replay scripts to authenticated pages or the intake flow.
6. Every user-facing string goes through i18n keys with `en`, `si` and `ta` files; English is the source.
7. Every task ships with tests that meet the Definition of Done section.
8. If a task is ambiguous, build the narrowest version that passes its acceptance criteria and leave `TODO(MW-Q-NN)` pointing to the matching open question.

## Key decisions and corrections

The build drops the MERN stack and the "end-to-end encrypted, HIPAA-compliant" wording from the proposal: both were wrong for this product. The table below is binding for the agent.

| Area | Proposal said | Build this instead | Why |
| --- | --- | --- | --- |
| Backend | Node.js + Express + MongoDB | Go (Gin) modular monolith + PostgreSQL 17 + Redis | Appointments, billing, credits and audit are relational and need transactions and row-level security; one stack you already run in production |
| Frontend | React + Redux, React Native | Next.js 15 (web: client app, practitioner portal, admin console) + Flutter (mobile, Phase 3) | Matches your stack; web ships first so MVP does not wait on app-store review |
| Video | Whereby or Twilio | Self-hosted LiveKit (open-source SFU, Go) with built-in TURN on Oracle Cloud | Media stays on infrastructure you control; no per-minute fees; supports a third participant for sign-language interpreters |
| Encryption | "End-to-end encryption for all communications" | TLS 1.3 in transit, DTLS-SRTP for media, application-level AES-256-GCM envelope encryption at rest with keys in OCI Vault | True end-to-end encryption would block crisis escalation, supervision, QA audits and lawful record requests, all of which the counselling feedback requires. Marketing must not claim E2EE |
| Compliance basis | HIPAA | Sri Lanka Personal Data Protection Act No. 9 of 2022 (amended by Act No. 22 of 2025); health data treated as special-category data | HIPAA does not apply in Sri Lanka. Core PDPA obligations (Part I processing, Part III controllers and processors) take effect on **1 January 2027** ([Daily FT](https://www.ft.lk/front-page/Data-protection-compliance-regime-takes-effect-on-1-Jan-2027/44-795776), [Ada Derana](https://adaderana.lk/news/cmsjsp2vt0005356q4pjfv4ih)), so the platform launches into an enforced regime |
| Tracking | Retargeting, affiliate pixels | No third-party pixels on intake or logged-in pages; server-side, aggregate-only attribution | The BetterHelp FTC settlement in your source document was over exactly this: health data leaking to Facebook and Snapchat through ad tooling |
| Session recording | "Secure session recording for legal purposes" | Records = practitioner notes, chat history, appointment and risk metadata. Audio/video recording off by default; per-session opt-in with both parties' consent only | Recording therapy video by default damages trust and multiplies breach impact; the legal-transparency need is met by notes and logs |
| Crisis detection | "Crisis detection algorithms" | Rule-based keyword flags + intake risk screening + practitioner-raised flags, routed to a human on-call clinician. No automated clinical replies | An unvalidated model making risk calls is a liability; humans decide, software surfaces |
| Age | Not specified | 18+ only in v1, enforced at signup | Minors need guardian consent flows and child-safeguarding rules; BetterHelp excludes them for the same reason |
| Practitioner types | Therapists, plus coaches, mentors, religious counsellors | All supported, but each listing shows a clinical or non-clinical badge, and matching never routes a high-risk client to a non-clinical practitioner | Keeps the Eastern/religious and coaching offer without exposing clients or the company to unqualified crisis handling |

Assumption: v1 serves clients in Sri Lanka and Sri Lankan expatriates; practitioners are Sri Lanka-based. Cross-border practice rules for clients in Australia or the UAE are an open question, not v1 scope.

## System architecture

A single Go API is the only component that reads or writes protected data; the worker runs background jobs with the same code base, and LiveKit carries voice and video directly between participants.

&#91;embedded content: System architecture · 1 API, 1 worker, 1 media server\]

Clients reach only Caddy and LiveKit. PostgreSQL, Redis, the worker and Vault have no public ports, and every call to an outside service sends IDs and template names, never protected content.

## Tech stack and repository

One monorepo, one Go modular monolith plus one worker binary, one Next.js app with route groups, and a Flutter app added in Phase 3. The API is contract-first: `api/openapi.yaml` is the source of truth and both server types and the TypeScript client are generated from it, which keeps an AI agent from drifting between frontend and backend.

| Layer | Choice | Notes |
| --- | --- | --- |
| API | Go (current stable), Gin, oapi-codegen | Handlers generated from OpenAPI 3.1; `log/slog` for logging |
| Data access | PostgreSQL 17, pgx/v5, sqlc, goose migrations | Extensions: `pg_trgm` (practitioner search), `citext`, `pgcrypto` (UUIDs only, not for keys) |
| Cache, queues, realtime fan-out | Redis 7, hibiken/asynq | Sessions, rate limits, job queues, WebSocket pub/sub |
| Realtime chat | Go WebSocket gateway (`coder/websocket`) inside the API binary | Redis pub/sub across instances |
| Video and voice | LiveKit server + built-in TURN, `livekit/server-sdk-go`, `livekit-client` (web), `livekit_client` (Flutter) | arm64 images run on Oracle Ampere |
| Web | Next.js 15 App Router, TypeScript, Tailwind CSS, shadcn/ui, TanStack Query, react-hook-form + zod, next-intl | Route groups: `(client)`, `(practitioner)`, `(admin)`, `(marketing)`; Noto Sans Sinhala and Noto Sans Tamil fonts |
| Mobile (Phase 3) | Flutter 3, Riverpod, dio, flutter\_secure\_storage, firebase\_messaging | Client app first; practitioners stay on web |
| Auth | Opaque server-side sessions in Redis; argon2id passwords; TOTP (`pquerna/otp`); SMS OTP via Text.lk | HttpOnly cookies on web, bearer tokens on mobile; no long-lived JWTs |
| Encryption keys | OCI Vault master key (KEK); per-record-class data keys (DEK) | Local dev uses a file KEK behind the same interface |
| Files | Cloudflare R2 (S3 API) | Objects encrypted by the API before upload; presigned URLs live 5 minutes |
| Payments | PayHere Checkout, Recurring and Preapproval/Charging APIs | `notify_url` webhook verified by `md5sig`; idempotent processing |
| SMS / email / push | Text.lk / SMTP behind an interface (Mailcow or SES) / Firebase Cloud Messaging | No protected data in any SMS, email subject or push payload |
| Infra | Docker Compose on Oracle Cloud via Portainer, Cloudflare DNS + WAF, Caddy reverse proxy | Separate stacks for staging and production |
| CI/CD | GitHub Actions, images on GHCR | Lint, test, build, deploy to staging on merge; production on tag |
| Observability | Prometheus, Grafana, Loki, GlitchTip (self-hosted Sentry-compatible), Uptime Kuma | PHI scrubbing in the log and error pipelines |
| Automation | n8n | Internal ops alerts and reports only; never receives protected data |
| Testing | Go `testing` + testcontainers-go, Playwright, Flutter integration tests | See Definition of Done |

Repository layout:

```text
mindwell/
  api/openapi.yaml                 # API contract, source of truth
  apps/
    web/                           # Next.js 15: (marketing) (client) (practitioner) (admin)
      src/lib/api/                 # generated TS client (openapi-typescript)
      messages/{en,si,ta}.json     # i18n
    mobile/                        # Flutter, Phase 3
  services/core/                   # Go module
    cmd/api/  cmd/worker/  cmd/migrate/
    internal/platform/             # config, db, redis, crypto, kms, audit, authz, httpx, i18n, mailer, sms, push, storage
    internal/modules/              # one folder per module, each with handler.go, service.go, store.go, events.go, *_test.go
      identity/ intake/ matching/ practitioners/ scheduling/ messaging/ video/
      notes/ safety/ consent/ billing/ entitlements/ orgs/ content/ assessments/
      wellness/ notifications/ supervision/ quality/ admin/ privacy/
    db/migrations/  db/queries/    # goose + sqlc
  infra/                           # compose files, livekit.yaml, Caddyfile, grafana
  docs/GEMINI.md  docs/adr/
```

Modules talk to each other only through their service interfaces or domain events on asynq, never through each other's tables.

## Roles and permissions

Nine roles, enforced in one `authz` package that every handler calls; clinical content is readable only by the treating practitioner, their assigned supervisor, and a break-glass path that is always audited.

| Role | Who | MFA | Can | Cannot |
| --- | --- | --- | --- | --- |
| Client | Adult user receiving care | Optional (SMS OTP on login from a new device) | Intake, choose or switch practitioner, message, book, join calls, pay, view own records, export or delete own data | See any practitioner notes |
| Practitioner | Clinical (psychiatrist, clinical psychologist, counsellor, social worker) or non-clinical (life coach, mentor, religious counsellor) | TOTP required | Manage availability, see assigned clients, message, run sessions, write notes, raise risk flags, request supervision | See unassigned clients; non-clinical practitioners cannot accept clients flagged high-risk |
| Interpreter | Sri Lankan Sign Language interpreter | TOTP required | Join only sessions they are booked into; see client first name and session time | Read chat history, notes, intake |
| Clinical supervisor | Senior clinician | TOTP required | Read notes and risk events of supervisees' clients, run supervision sessions, act as on-call crisis responder, score QA audits | Edit practitioner notes |
| Verification officer | Ops staff | TOTP required | Review credentials, approve or reject practitioners, run quarterly re-verification | Read any client data |
| Ops admin | Support staff | TOTP required | Manage users, reassign clients, handle tickets, manage content | Read message bodies or notes (metadata only) |
| Finance admin | Accounts staff | TOTP required | Plans, prices, refunds, practitioner payouts, invoices, org billing | Read clinical data |
| Org admin | HR at a corporate client, NGO or insurer programme manager | TOTP required | Manage eligibility list and codes, see aggregate utilisation (minimum cohort of 10) | See who used the service, or any clinical data |
| Super admin | Malin / founders | TOTP + hardware key recommended | Everything above, plus break-glass record access with a written reason | Bypass the audit log |

A person can hold more than one role (a supervisor is also a practitioner). The session carries the active role, and switching role is an audited event.

## Core data model

One idea carries the whole business model: every way a client pays or is sponsored (pay-per-session, subscription package, corporate plan, NGO sponsorship, insurance) ends up as **session credits in an append-only ledger**, and booking a session spends one credit. Build this once and all five revenue channels in the proposal share it.

Conventions: UUIDv7 primary keys, `created_at` / `updated_at` as `timestamptz`, soft delete via `deleted_at` only where noted, money as `bigint` cents in LKR with a `currency` column, columns ending `_enc` are `bytea` holding AES-256-GCM ciphertext (decrypted only in the service layer), columns ending `_bidx` are HMAC-SHA256 blind indexes for lookups on encrypted values.

| Module | Table | Key columns | Notes |
| --- | --- | --- | --- |
| identity | `users` | id, email\_enc, email\_bidx, phone\_enc, phone\_bidx, password\_hash, locale, status, dob\_year | 18+ checked from `dob_year` at signup |
| identity | `user_roles` | user\_id, role, scope\_org\_id | Multi-role |
| identity | `auth_sessions` | id, user\_id, active\_role, device, ip\_hash, expires\_at | Mirror of Redis for revocation and "sign out everywhere" |
| identity | `mfa_factors` | user\_id, type (totp, sms), secret\_enc, verified\_at |  |
| consent | `consent_documents` | id, kind (terms, privacy, telehealth, recording, data\_sharing), version, locale, body\_md, effective\_at | Versioned, never edited after publish |
| consent | `consent_records` | user\_id, document\_id, accepted\_at, ip\_hash, withdrawn\_at | Proof of informed consent |
| intake | `intake_responses` | user\_id, version, answers\_enc, risk\_level, submitted\_at | Questionnaire modelled on the BetterHelp flow in your source doc |
| practitioners | `practitioner_profiles` | user\_id, category, is\_clinical, tier (associate, senior, consultant), bio per locale, years\_experience, status | Tier drives price band |
| practitioners | `practitioner_credentials` | practitioner\_id, type, issuer, number\_enc, file\_key, expires\_at, verified\_by, verified\_at | Files in R2 |
| practitioners | `practitioner_languages` / `practitioner_specialties` / `practitioner_modalities` | practitioner\_id, code | Modalities include text, voice, video, sign\_language |
| practitioners | `practitioner_reviews` | practitioner\_id, kind (initial, quarterly), score, notes, reviewer\_id | Quarterly evaluation from the counselling feedback |
| matching | `care_assignments` | client\_id, practitioner\_id, status (active, ended), started\_at, ended\_at, end\_reason | One active assignment per client in v1 |
| matching | `match_suggestions` | client\_id, practitioner\_id, score, reasons jsonb, shown\_at, chosen | Audit of why a match was offered |
| scheduling | `availability_rules` | practitioner\_id, weekday, start\_min, end\_min, tz | Default tz Asia/Colombo |
| scheduling | `availability_exceptions` | practitioner\_id, starts\_at, ends\_at, kind (off, extra) |  |
| scheduling | `appointments` | id, client\_id, practitioner\_id, interpreter\_id, starts\_at, ends\_at, modality, status, credit\_entry\_id, cancelled\_by, cancel\_reason | Exclusion constraint prevents double booking |
| messaging | `rooms` | id, client\_id, practitioner\_id, dek\_wrapped | One room per assignment; DEK per room |
| messaging | `messages` | id, room\_id, sender\_id, body\_enc, kind (text, file, system), flagged, created\_at | Never hard-deleted while retention applies |
| messaging | `attachments` | id, message\_id, r2\_key, mime, size, sha256 | Encrypted before upload |
| video | `call_sessions` | id, appointment\_id, livekit\_room, started\_at, ended\_at, recording\_consent, recording\_key | Recording off unless both consented |
| notes | `clinical_notes` | id, appointment\_id, practitioner\_id, format (soap, free), body\_enc, signed\_at, amended\_from | Signed notes are immutable; amendments create a new row |
| safety | `risk_flags` | id, client\_id, source (intake, keyword, practitioner, assessment), level, status, assigned\_to |  |
| safety | `crisis_events` | id, client\_id, flag\_id, actions jsonb, responder\_id, opened\_at, closed\_at, outcome | Full timeline for legal transparency |
| safety | `safety_plans` | client\_id, body\_enc, updated\_by | Practitioner-authored |
| safety | `emergency_contacts` | client\_id, name\_enc, phone\_enc, relation, consent\_to\_contact | Optional; used only under the crisis protocol |
| billing | `plans` | id, kind (single, package, subscription, org), credits, period, price\_cents, tier, active | Rs. 1,500 to Rs. 5,000+ bands by tier |
| billing | `orders` / `payments` | id, user\_id, plan\_id, amount\_cents, payhere\_order\_id, status |  |
| billing | `payment_events` | provider\_event\_id (unique), payload, processed\_at | Webhook idempotency |
| billing | `subscriptions` | id, user\_id, plan\_id, payhere\_recurring\_token\_enc, status, current\_period\_end |  |
| entitlements | `credit_ledger` | id, owner\_kind (user, org\_program), owner\_id, delta, reason (purchase, subscription, sponsorship, booking, refund, expiry), ref\_id, expires\_at | Append-only; balance = SUM(delta) |
| orgs | `organizations` | id, kind (corporate, ngo, insurer), name, billing\_contact |  |
| orgs | `org_programs` | id, org\_id, credits\_per\_member, period, eligibility\_mode (email\_domain, code, list) | Corporate packages and NGO sponsorships share this |
| orgs | `org_enrollments` | program\_id, user\_id, enrolled\_at, revoked\_at | Org admins never see this mapped to usage |
| payouts | `payout_periods` / `payout_items` | practitioner\_id, appointment\_id, gross\_cents, share\_pct, net\_cents, status | Monthly; bank transfer export |
| assessments | `assessment_results` | user\_id, instrument (phq9, gad7), score, answers\_enc, taken\_at |  |
| wellness | `mood_entries` / `journal_entries` | user\_id, value or body\_enc, created\_at |  |
| content | `articles` | id, slug, locale, title, body\_md, tags, published\_at |  |
| supervision | `supervision_links` / `supervision_sessions` | supervisor\_id, practitioner\_id, held\_at, notes\_enc |  |
| quality | `qa_audits` | id, appointment\_id, auditor\_id, rubric jsonb, score, findings\_enc | Qualitative session audits |
| privacy | `data_requests` | id, user\_id, kind (access, correction, erasure, withdrawal), status, due\_at, completed\_at | PDPA data-subject rights |
| platform | `audit_log` | id, actor\_id, actor\_role, action, entity, entity\_id, reason, ip\_hash, prev\_hash, hash, at | Append-only, hash-chained, no UPDATE or DELETE grants |
| platform | `notifications` | id, user\_id, channel, template, status, sent\_at | Template IDs only, no content |

## Security, privacy and compliance

Protected data is encrypted twice (disk and application layer), every read of clinical content is audited, and no protected data leaves the system through logs, notifications, analytics or n8n.

**Encryption at rest (envelope scheme)**

1. A master key (KEK) lives in OCI Vault and never leaves it; the API calls Vault to wrap and unwrap data keys.
2. Data keys (DEK, AES-256-GCM) exist per record class (`intake`, `notes`, `assessments`, `pii`) and per messaging room; wrapped DEKs are stored in the database and cached unwrapped in API memory for at most 10 minutes.
3. Every ciphertext carries a key version so keys can be rotated: new writes use the new version, a background job re-encrypts old rows.
4. Email and phone lookups use HMAC-SHA256 blind indexes with a separate key, so login works without decrypting the users table.
5. Database volumes and backups are also encrypted at the infrastructure level; backups are encrypted with `age` before going to a separate R2 bucket, retained 35 days, and a restore is tested monthly.

**Transport**

- TLS 1.3 only at Caddy with HSTS preload; Cloudflare in full-strict mode.
- LiveKit media is DTLS-SRTP; signalling over WSS; TURN on TCP/443 for restrictive mobile networks.
- Internal services on a private Docker network; PostgreSQL and Redis never exposed publicly.

**Authentication and session hardening**

- argon2id passwords, breached-password check (k-anonymity range API), 10-character minimum.
- Rate limits per IP and per account on login, OTP and password reset; lockout with exponential back-off.
- Session idle timeout 30 minutes for staff roles, 7 days for clients with re-auth before viewing records on a new device.
- Mandatory TOTP for every non-client role; recovery codes shown once.
- Strict CSP, `SameSite=Lax` cookies, CSRF tokens on state-changing web requests.

**Audit and access**

- Every read of a note, message history, intake, assessment or risk event writes an `audit_log` row; break-glass access requires a typed reason and alerts the super admins.
- Audit rows are hash-chained; a nightly job verifies the chain and alerts on a break.

**PDPA readiness (core obligations in force from 1 January 2027)**

- Lawful basis captured as explicit consent records per purpose; withdrawal is one click and stops processing for that purpose.
- Self-service data access export (JSON + PDF) and correction; erasure requests go to an admin queue because clinical records may be under a legal hold or retention period.
- Breach runbook with a 72-hour notification target until the Authority publishes its own rule; a Data Protection Officer named in the privacy notice.
- Processor agreements recorded for Oracle, Cloudflare, PayHere, Text.lk and Firebase.
- Retention periods held in a config table, not code (see open questions).

**Crisis protocol (implemented in the safety module)**

1. Signals: intake answers marked high-risk, keyword matches in client messages (curated Sinhala, Tamil and English lists, reviewed by clinicians), PHQ-9 item 9 answered above 0, or a practitioner raising a flag.
2. Any signal creates a `risk_flag`. Level 3 (imminent) shows the client a full-screen help panel at once and pages the on-call supervisor by SMS and push.
3. The help panel lists 1333 (CCCline, 24/7), 1926 (National Mental Health Helpline, phone and SMS), Sri Lanka Sumithrayo, 1990 (Suwa Seriya ambulance) and 119 (police) ([Find A Helpline](https://findahelpline.com/countries/lk), [TherapyRoute](https://www.therapyroute.com/article/suicide-hotlines-and-crisis-lines-in-sri-lanka), [The Morning](https://www.themorning.lk/brunch-page-3-emergency-hotlines)). Numbers live in a config table and are re-verified every quarter.
4. The supervisor must acknowledge within 15 minutes; an unacknowledged Level 3 flag escalates to the second on-call and the super admins.
5. Every action (contact attempted, emergency contact called, referral made) is logged in `crisis_events` with timestamps; closing a flag requires an outcome.
6. Matching blocks non-clinical practitioners for any client with an open Level 2 or 3 flag.

The platform must state plainly at signup and on every help screen that it is not an emergency service, as BetterHelp does in your source document.

## API surface

All endpoints live under `/v1`, return JSON with a common error envelope `{error:{code, message, field?}}`, use cursor pagination, and accept an `Idempotency-Key` header on every POST that creates money or bookings. This is the minimum set for `api/openapi.yaml`; the agent adds request and response schemas per task.

| Module | Endpoints | Roles |
| --- | --- | --- |
| identity | `POST /auth/signup`, `POST /auth/login`, `POST /auth/otp/send`, `POST /auth/otp/verify`, `POST /auth/mfa/totp/enroll`, `POST /auth/mfa/totp/verify`, `POST /auth/password/reset`, `POST /auth/logout`, `GET /me`, `PATCH /me`, `POST /me/role` | Public, all |
| consent | `GET /consents/documents?kind=&locale=`, `POST /consents`, `DELETE /consents/{id}` | All |
| intake | `GET /intake/form?locale=`, `POST /intake/responses`, `GET /intake/responses/latest` | Client |
| matching | `GET /matching/suggestions`, `POST /matching/choose`, `POST /matching/switch` | Client |
| practitioners | `GET /practitioners` (public directory, filters: language, specialty, modality, tier), `GET /practitioners/{id}`, `POST /practitioner/apply`, `PUT /practitioner/profile`, `POST /practitioner/credentials` (presigned upload) | Public, practitioner |
| scheduling | `GET /practitioners/{id}/slots?from=&to=`, `PUT /practitioner/availability`, `POST /appointments`, `GET /appointments`, `POST /appointments/{id}/cancel`, `POST /appointments/{id}/reschedule` | Client, practitioner |
| messaging | `GET /rooms`, `GET /rooms/{id}/messages?cursor=`, `POST /rooms/{id}/messages`, `POST /rooms/{id}/attachments`, `GET /ws` (WebSocket: message, typing, read, presence) | Client, practitioner |
| video | `POST /appointments/{id}/join` (returns LiveKit token, 2-hour TTL), `POST /calls/{id}/recording-consent`, `POST /livekit/webhook` | Client, practitioner, interpreter |
| notes | `GET /clients/{id}/notes`, `POST /appointments/{id}/notes`, `POST /notes/{id}/sign`, `POST /notes/{id}/amend` | Practitioner, supervisor |
| safety | `POST /risk-flags`, `GET /risk-flags?status=`, `POST /risk-flags/{id}/ack`, `POST /risk-flags/{id}/actions`, `POST /risk-flags/{id}/close`, `GET /help/resources?locale=`, `PUT /clients/{id}/safety-plan` | Practitioner, supervisor, client (help resources) |
| billing | `GET /plans`, `POST /checkout` (returns signed PayHere form fields), `POST /payhere/notify`, `GET /subscriptions`, `POST /subscriptions/{id}/cancel`, `GET /invoices` | Client, public webhook |
| entitlements | `GET /credits/balance`, `GET /credits/ledger` | Client |
| orgs | `POST /orgs/{id}/programs`, `POST /programs/{id}/codes`, `POST /programs/{id}/eligibility` (CSV upload), `POST /enroll` (client redeems code or verifies work email), `GET /orgs/{id}/utilisation` | Org admin, client |
| assessments | `GET /assessments/{instrument}`, `POST /assessments/{instrument}/results`, `GET /assessments/results` | Client, assigned practitioner |
| wellness | `POST /mood`, `GET /mood?from=&to=`, `POST /journal`, `GET /journal` | Client |
| content | `GET /articles?locale=&tag=`, `GET /articles/{slug}` | Public |
| supervision | `GET /supervision/supervisees`, `POST /supervision/sessions` | Supervisor |
| quality | `POST /qa/audits`, `GET /qa/audits?practitioner=`, `POST /practitioners/{id}/reviews` | Supervisor, verification officer |
| admin | `GET /admin/practitioners?status=`, `POST /admin/practitioners/{id}/approve`, `POST /admin/practitioners/{id}/reject`, `POST /admin/assignments/{id}/reassign`, `GET /admin/audit-log`, `POST /admin/break-glass`, `GET /admin/payouts`, `POST /admin/payouts/{period}/export` | Staff roles per the permissions table |
| privacy | `POST /privacy/requests`, `GET /privacy/requests`, `GET /privacy/export/{id}` | Client, ops admin |

## Development phases

Public launch is about 30 weeks out, built in five phases with three release gates; this replaces the 24-month timeline in the earlier proposal for the development work. Estimates come from summing task sizes (S = 0.5, M = 1.5, L = 4 review days): roughly 15 days for P0, 90 for P1, 44 for P2 and 41 for P3.

&#91;embedded content: Development phases · 5 phases, 3 gates\]

Work runs in 2-week sprints, each ending with a staging demo. Because core PDPA obligations apply from 1 January 2027, every phase is built to that standard from the start, not retrofitted before launch.

## Tasks 1: foundation, identity, intake, practitioners, matching

Phases: P0 Foundation, P1 MVP core, P2 Private beta, P3 Mobile and B2B, P4 Scale. Every task's acceptance criteria are in addition to the Definition of Done.

### FND: Foundation and platform

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-FND-01 | Monorepo scaffold: Go module, Next.js app, folder layout, Makefile, golangci-lint, eslint, prettier, pre-commit hooks | `make dev`, `make test`, `make lint` work on a clean clone | none | P0 | S |
| MW-FND-02 | Docker Compose dev stack: PostgreSQL 17, Redis 7, LiveKit, Mailpit, MinIO (R2 stand-in), ClamAV | One command starts all; every service has a healthcheck | FND-01 | P0 | S |
| MW-FND-03 | Config loader with typed struct and validation | Missing or invalid env vars stop startup with a clear message | FND-01 | P0 | S |
| MW-FND-04 | DB layer: pgx pool, goose migrations, sqlc, first migration enabling `pg_trgm`, `citext` | `make migrate` up and down are clean; sqlc generation in CI | FND-02 | P0 | S |
| MW-FND-05 | HTTP platform: Gin router, request ID, slog JSON logs with PHI redaction, recovery, error envelope, security headers, Redis rate limiter | Test proves a field named `body`, `answers`, `notes`, `phone` or `email` is redacted in logs | FND-03 | P0 | M |
| MW-FND-06 | OpenAPI pipeline: `openapi.yaml` skeleton, oapi-codegen server interfaces, openapi-typescript client | CI fails if generated code is stale | FND-05 | P0 | M |
| MW-FND-07 | Crypto package: envelope encrypt/decrypt, KEK interface (OCI Vault + file), DEK cache, key versions, blind index | Round-trip, tamper detection, wrong-key and rotation tests pass; no plaintext key ever logged | FND-03 | P0 | M |
| MW-FND-08 | Audit package: append-only writer, hash chain, DB role without UPDATE/DELETE on `audit_log`, nightly verifier job | Test that edits a row and the verifier reports the break | FND-04 | P0 | M |
| MW-FND-09 | Authz package: role checks plus relationship checks (`CanReadNotes(actor, clientID)` and similar) | Table-driven tests cover every row of the permissions table | FND-05 | P0 | M |
| MW-FND-10 | Worker binary: asynq server, queues (`critical`, `default`, `low`), retry policy, dead-letter alert | Failing job retries with back-off and alerts after final failure | FND-03 | P0 | S |
| MW-FND-11 | Web shell: Next.js 15, Tailwind, shadcn/ui, next-intl with `en`/`si`/`ta`, Noto Sinhala and Tamil fonts, route groups, auth middleware, API client wrapper | Language switcher works on every page; Sinhala and Tamil render without fallback glyphs | FND-06 | P0 | M |
| MW-FND-12 | CI: lint, unit and integration tests (testcontainers), build arm64 images, push to GHCR | Pipeline green on main; images tagged with commit SHA | FND-01 | P0 | M |
| MW-FND-13 | Staging on Oracle Cloud: Portainer stack, Caddy TLS, Cloudflare full-strict, private network for DB and Redis | Staging URL serves the web shell and `/v1/health`; DB port unreachable from the internet | FND-12 | P0 | M |

### AUTH: Identity and authentication

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-AUTH-01 | `users`, `user_roles`, `auth_sessions`, `mfa_factors` migrations and queries | Email and phone stored encrypted with blind indexes | FND-04, FND-07 | P1 | S |
| MW-AUTH-02 | Signup by email or phone with 18+ check, argon2id, breached-password check | Under-18 year of birth is refused with a referral message; duplicate email or phone refused via blind index | AUTH-01 | P1 | M |
| MW-AUTH-03 | Login and sessions: Redis sessions, cookie and bearer modes, device list, sign out everywhere | Revoked session fails on next request; idle timeouts per role enforced | AUTH-02 | P1 | M |
| MW-AUTH-04 | Text.lk SMS adapter and OTP service: hashed codes, 5-minute TTL, 5 attempts, per-number rate limit | OTP never appears in logs; adapter has a fake for tests | FND-05 | P1 | S |
| MW-AUTH-05 | TOTP enrolment and enforcement for every non-client role, 10 recovery codes | A staff user without TOTP cannot reach any staff endpoint | AUTH-03 | P1 | M |
| MW-AUTH-06 | Password reset via email link or SMS OTP | Reset revokes all sessions; link single-use, 30-minute expiry | AUTH-03, AUTH-04 | P1 | S |
| MW-AUTH-07 | Active role in session and role switch endpoint | Role switch writes an audit row | AUTH-03, FND-08 | P1 | S |
| MW-AUTH-08 | Web auth screens: signup, login, OTP, MFA, reset, in three languages | Playwright covers signup to dashboard in `en` and `si` | AUTH-02..06, FND-11 | P1 | M |
| MW-AUTH-09 | Brute-force protection: lockout with exponential back-off, generic error messages | Test: 10 failed logins lock the account for 15 minutes; message does not reveal whether the account exists | AUTH-03 | P1 | S |

### CON: Consent

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-CON-01 | Versioned consent documents per kind and locale, publish flow in admin | Published versions are immutable | AUTH-01 | P1 | S |
| MW-CON-02 | Consent gate: terms, privacy notice, telehealth informed consent and "not an emergency service" notice must be accepted before intake; re-prompt on new version | API refuses intake and booking calls without current consent | CON-01 | P1 | M |
| MW-CON-03 | Withdraw consent per purpose with downstream hooks (for example stop optional emails) | Withdrawal recorded with timestamp and effective immediately | CON-02 | P2 | S |

### INT: Intake

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-INT-01 | Schema-driven intake definition (JSON in DB, versioned, localised) covering the BetterHelp-style questions: reason for seeking help, prior therapy, mood, sleep, preferences (practitioner gender, language, Western or Eastern/religious approach, modality incl. sign language), payment route (self, employer, sponsored) and a direct self-harm question | Adding a question needs no code change; every question has `si` and `ta` text | CON-02 | P1 | M |
| MW-INT-02 | Intake wizard on web: one question per screen, progress bar, save and resume, keyboard and screen-reader accessible | Resumes at the last answered question after logout | INT-01, FND-11 | P1 | M |
| MW-INT-03 | Risk scoring on submit: rule set maps answers to risk level 0 to 3 | Level 3 answer shows the help panel immediately and creates a risk flag | INT-01, SAFE-01 | P1 | S |
| MW-INT-04 | Encrypted storage of answers; practitioner sees an intake summary only after assignment | Unassigned practitioner gets 403 and an audit row | INT-01, FND-09 | P1 | S |

### PRAC: Practitioner onboarding and verification

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-PRAC-01 | Application wizard: category, clinical or non-clinical, claimed tier, languages, specialties, modalities, bio in each language offered, photo, references | Draft saved per step; submit only when required fields are complete | AUTH-05 | P1 | M |
| MW-PRAC-02 | Credential upload: API-side encryption, ClamAV scan, R2 storage, presigned download for reviewers | Infected file rejected; files unreadable in R2 without the API | PRAC-01, FND-07 | P1 | M |
| MW-PRAC-03 | Verification queue: per-category checklist (configurable), case-study review with reviewer score, background-check status, approve or reject with reason | Approval sets status `active` and tier; every decision audited | PRAC-02 | P1 | L |
| MW-PRAC-04 | Practitioner agreement e-sign (consent kind `practitioner_agreement`) covering scope, confidentiality, crisis duties | Practitioner cannot go active without a signed current agreement | PRAC-03, CON-01 | P1 | S |
| MW-PRAC-05 | Public directory and profile pages with filters and `pg_trgm` search; clinical or non-clinical badge on every card | Only active, verified practitioners listed | PRAC-03 | P1 | M |
| MW-PRAC-06 | Practitioner dashboard: today's sessions, assigned clients, unread messages, open risk flags | Loads under 300 ms p95 with 50 clients | PRAC-03, MSG-03, SCH-04 | P1 | M |
| MW-PRAC-07 | Credential expiry reminders (30, 7, 1 days) and auto-suspend on expiry | Suspended practitioner disappears from matching; clients notified to switch | PRAC-03, NTF-01 | P2 | S |
| MW-PRAC-08 | Quarterly re-verification and performance review tasks generated for verification officers | Review records feed `practitioner_reviews` | PRAC-03, QA-02 | P3 | M |

### MAT: Matching and care assignment

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-MAT-01 | Matching engine v1: hard filters (language, modality, sign language, clinical-only when risk is 2 or 3, capacity, gender preference, approach, active status), score on specialty overlap, a free slot within 7 days, tier versus budget; returns top 3 with reasons | Unit tests for every filter; high-risk client never receives a non-clinical match | INT-03, PRAC-05, SCH-02 | P1 | L |
| MW-MAT-02 | Matching screen: 3 practitioner cards with reasons, or "match me" | Choice recorded in `match_suggestions` | MAT-01 | P1 | M |
| MW-MAT-03 | Assignment: creates `care_assignments` and a messaging room with its own DEK; practitioner may decline within 24 hours with a reason, which triggers re-matching | Declined client is re-matched and notified | MAT-02, MSG-01 | P1 | M |
| MW-MAT-04 | Switch practitioner: client-initiated, end reason captured, new room, previous practitioner loses access to new content, history retained | Old practitioner gets 403 on the new room | MAT-03 | P1 | M |
| MW-MAT-05 | Capacity limits per practitioner and waitlist when no match exists | Waitlisted client is notified when a match appears | MAT-01, NTF-01 | P2 | S |

## Tasks 2: scheduling, messaging, video, sign language

The room (BetterHelp's 24/7 private space) is the centre of the client experience: asynchronous messages any time, plus booked live sessions by chat, voice, video or sign language.

### SCH: Scheduling

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-SCH-01 | Availability rules and exceptions schema plus weekly-grid editor in the practitioner portal | Times stored with time zone; default Asia/Colombo; expat clients see their local time | PRAC-03 | P1 | M |
| MW-SCH-02 | Slot generator: rules minus exceptions minus booked appointments, 10-minute buffer, 30 or 50-minute sessions, 12-hour minimum notice, 30-day horizon, Redis cache with invalidation | Property tests: generated slots never overlap a booking or an exception | SCH-01 | P1 | M |
| MW-SCH-03 | Booking: spends one credit and creates the appointment in one transaction; PostgreSQL exclusion constraint on practitioner time range; Idempotency-Key | Two concurrent bookings of one slot: exactly one succeeds, the other gets 409 and keeps its credit | SCH-02, CRD-02 | P1 | M |
| MW-SCH-04 | Appointment views: client list, practitioner day and week calendar | Shows modality and join button from 10 minutes before start | SCH-03 | P1 | M |
| MW-SCH-05 | Cancel and reschedule policy: more than 24 hours before = credit returned; less = credit forfeited (configurable); practitioner cancellation always returns the credit | Ledger entries match the policy in every branch | SCH-03 | P1 | S |
| MW-SCH-06 | Reminders at 24 hours and 1 hour by SMS, push and email | Reminder text has no practitioner name, specialty or reason for care | SCH-03, NTF-01 | P1 | S |
| MW-SCH-07 | No-show handling: session marked after 15 minutes without the client joining; practitioner is still paid per policy | No-show visible on both dashboards and in payouts | VID-04 | P2 | S |
| MW-SCH-08 | Calendar export (ICS feed with neutral titles such as "MindWell session") | Feed URL is a revocable secret token | SCH-04 | P3 | S |

### MSG: Messaging room

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-MSG-01 | `rooms`, `messages`, `attachments` migrations; per-room DEK created and wrapped at room creation | Message bodies unreadable in a raw DB dump | FND-07 | P1 | S |
| MW-MSG-02 | Send and list messages API: encryption, cursor pagination, 4,000-character limit, membership check | Non-member gets 403 and an audit row | MSG-01, FND-09 | P1 | M |
| MW-MSG-03 | WebSocket gateway: session auth, room subscriptions, events `message.new`, `typing`, `read`, `presence`; Redis pub/sub across instances; backfill from last seen ID on reconnect | Two API instances deliver to each other's sockets in an integration test | MSG-02 | P1 | L |
| MW-MSG-04 | Room UI: message list, read receipts, typing indicator, offline banner, practitioner's stated response window ("usually replies within 24 hours on weekdays") | Works on a 360 px wide screen; usable with keyboard only | MSG-03, FND-11 | P1 | M |
| MW-MSG-05 | Attachments and voice notes: API-side encryption, ClamAV scan, 10 MB limit, images, PDF, audio | Download through short-lived presigned URL only | MSG-02, PRAC-02 | P1 | M |
| MW-MSG-06 | Risk keyword scan of client messages as an async job; hits create a risk flag for the practitioner and on-call supervisor | Client never sees an automated reply; scan job never logs message text | MSG-02, SAFE-01 | P1 | M |
| MW-MSG-07 | Unread counts and notification hooks ("You have a new message", no content) | Push and SMS payloads contain no message text | MSG-03, NTF-01 | P1 | S |
| MW-MSG-08 | Scheduled live-chat sessions: a booked appointment with modality `live_chat` opens a timed session banner in the room | Session start and end recorded for payouts | MSG-04, SCH-03 | P1 | S |

### VID: Video and voice

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-VID-01 | LiveKit production config: dedicated subdomain, built-in TURN on TLS 443, UDP port range, webhook secret, arm64 image | Call connects from a mobile network that blocks UDP | FND-13 | P1 | M |
| MW-VID-02 | Join endpoint: LiveKit token valid from 10 minutes before start to 15 minutes after end, one room per appointment, publish rights per role | Token refused outside the window and for non-participants | VID-01, SCH-03 | P1 | S |
| MW-VID-03 | Web call screen (livekit-components): pre-join device check, network quality indicator, voice-only toggle, reconnect, screen share off | Joins in under 5 seconds on a 4G connection in testing | VID-02 | P1 | M |
| MW-VID-04 | LiveKit webhooks: participant join and leave times into `call_sessions` | Attendance data drives no-show and payouts | VID-02 | P1 | S |
| MW-VID-05 | Low-bandwidth mode: simulcast, adaptive stream, automatic audio-only fallback | Call survives throttling to 150 kbps as audio | VID-03 | P2 | M |
| MW-VID-06 | Recording with dual consent: both parties tick consent in the call; LiveKit Egress writes to encrypted R2; either party can stop | No recording starts without two consent records | VID-03, CON-01 | P3 | L |

### SLS: Sign language access

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-SLS-01 | Interpreter onboarding through the practitioner flow with category `interpreter`, plus confidentiality agreement | Interpreters never appear in the public directory or matching | PRAC-03 | P3 | S |
| MW-SLS-02 | Booking with interpreter: sign-language modality requires a free interpreter slot alongside the practitioner's | Booking fails cleanly if no interpreter is free and offers the next joint slot | SLS-01, SCH-03 | P3 | M |
| MW-SLS-03 | Three-party call layout: interpreter pinned beside the practitioner, large tiles, visual (not audio) join and message cues | Deaf tester can complete a session without any audio cue | SLS-02, VID-03 | P3 | M |
| MW-SLS-04 | Practitioners fluent in Sri Lankan Sign Language list `sign_language` as a modality and are matched directly without an interpreter | Matching prefers a direct SLSL practitioner over an interpreted session | MAT-01 | P3 | S |

Deaf and hard-of-hearing clients can already use text messaging and live-chat sessions from P1, so they are served before the interpreter flow lands in P3.

## Tasks 3: credits, payments, B2B programmes, payouts

Credits are tier-scoped because prices vary by practitioner seniority: a credit carries the highest tier it can book (associate, senior or consultant), so a corporate plan can cover associate and senior sessions but not consultant ones. Sponsored and employer credits are spent before purchased ones by default.

### CRD: Credits ledger

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-CRD-01 | `credit_ledger` migration and service: grant, spend, refund, expire; balance by tier and source | Ledger rows are never updated or deleted; balance = sum of deltas | FND-04 | P1 | M |
| MW-CRD-02 | Spend with a per-owner lock (advisory lock) so a credit cannot be spent twice; spend order: sponsored, employer, purchased, then earliest expiry | Concurrency test with 20 parallel bookings on 1 credit: exactly 1 succeeds | CRD-01 | P1 | M |
| MW-CRD-03 | Nightly expiry job with 7-day warning notification | Expired credits appear as `expiry` entries | CRD-01, NTF-01 | P2 | S |
| MW-CRD-04 | Wallet screen: balance by tier and source, history in plain language | Matches ledger exactly | CRD-01 | P1 | S |

### PAY: Payments and subscriptions (PayHere)

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-PAY-01 | Plans catalogue in admin: single session per tier, packages (4 and 8 sessions), monthly subscription (4 sessions a month); prices in the database, starting bands Rs. 1,500 / 3,000 / 5,000+ | Price change applies to new orders only | CRD-01, ADM-01 | P1 | S |
| MW-PAY-02 | PayHere one-time checkout: server builds order and hash, returns signed form fields; return and cancel pages | Merchant secret never reaches the browser | PAY-01 | P1 | M |
| MW-PAY-03 | `notify_url` webhook: verify `md5sig`, check amount and currency against the order, idempotent through `payment_events`; success grants credits | Replayed or tampered notification changes nothing; test covers each PayHere status code | PAY-02 | P1 | M |
| MW-PAY-04 | Recurring subscriptions through PayHere Recurring; each successful charge notification grants the period's credits; cancel through the Subscription Manager API | Cancelled subscription grants no further credits; current period's credits remain | PAY-03 | P2 | M |
| MW-PAY-05 | Receipts and invoices as PDF with a discreet name ("MindWell Wellness Services"), no clinical wording | Receipt text reviewed for zero mention of therapy type or practitioner | PAY-03 | P1 | S |
| MW-PAY-06 | Refunds from admin for unused credits through the PayHere Refund API, with ledger reversal | Used credits cannot be refunded; every refund audited | PAY-03, ADM-01 | P2 | S |
| MW-PAY-07 | Concession codes (students, low-income): admin-issued, percentage or fixed discount, usage cap, expiry | Code cannot push a price below zero or be reused past its cap | PAY-02 | P2 | S |
| MW-PAY-08 | Daily reconciliation job: PayHere payment records against orders; mismatch report to finance | Mismatch alert sent to n8n with order IDs only | PAY-03 | P2 | S |

### ORG: Corporate, NGO and insurance programmes

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-ORG-01 | Organisations and programmes in admin: kind (corporate, NGO, insurer), credits per member per period, tier cap, start and end, budget cap | Programme cannot grant past its budget cap | CRD-01, ADM-01 | P3 | M |
| MW-ORG-02 | Eligibility: work-email domain verification by OTP, access codes (single or multi-use, capped), eligibility list upload stored as blind indexes | Uploaded list stores no plaintext emails or employee IDs | ORG-01, FND-07 | P3 | M |
| MW-ORG-03 | Client enrolment: "my employer or an organisation covers me" in intake and settings; credits granted each period by a job | Revoked enrolment stops future grants; already-booked sessions honoured | ORG-02, INT-01 | P3 | M |
| MW-ORG-04 | Org admin portal: enrolled count, sessions used, average satisfaction, figures suppressed below a cohort of 10; no names, no clinical data | Test proves a cohort of 9 returns suppressed values | ORG-03 | P3 | M |
| MW-ORG-05 | Org billing: monthly invoice per programme (per-seat or per-session pricing), PDF, paid by bank transfer, marked paid by finance | Invoice totals match ledger consumption | ORG-03, PAY-05 | P3 | M |
| MW-ORG-06 | NGO sponsorship: donation page funds a sponsorship pool through PayHere; NGO case workers issue referral codes that draw credits from the pool | Pool balance never goes negative; donors never see beneficiary identities | ORG-02, PAY-03 | P3 | M |
| MW-ORG-07 | Insurance programme: member-ID verification and monthly claims export (session date, tier, amount; no diagnosis or notes) | Export contains only fields agreed with the insurer | ORG-01 | P4 | M |

### PAYO: Practitioner payouts

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-PAYO-01 | Monthly payout calculation from completed and no-show sessions, share percentage by tier (60 to 70%, configurable), refund deductions | Totals reconcile to session revenue in a fixture test | SCH-07, PAY-03 | P2 | M |
| MW-PAYO-02 | Practitioner bank details (encrypted, entered by the practitioner), finance review and approval, bank bulk-transfer CSV export | Bank details visible only to finance, every view audited | PAYO-01, FND-08 | P2 | M |
| MW-PAYO-03 | Practitioner earnings page and monthly statement PDF | Statement matches approved payout | PAYO-01 | P2 | S |

PayHere does not split payments to multiple merchants, so payouts are manual bank transfers in v1; withholding tax treatment is an open question.

## Tasks 4: safety, clinical records, supervision, quality, admin, privacy

These epics carry the legal and ethical priorities from the counselling feedback: crisis protocols, organised records for lawful requests, supervision, quarterly evaluation and session audits. None of them is optional for launch except where the phase says P3.

### SAFE: Crisis and safety

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-SAFE-01 | `risk_flags`, `crisis_events`, `safety_plans`, `emergency_contacts` schema and service; flag states open, acknowledged, in progress, closed | Every state change writes a timestamped `crisis_events` entry | FND-07, FND-08 | P1 | M |
| MW-SAFE-02 | Help panel: full-screen, localised, numbers from config, "not an emergency service" notice; persistent "Get help now" button on every client screen | Reachable in one tap from any client page, also when logged out | SAFE-01, FND-11 | P1 | S |
| MW-SAFE-03 | On-call roster for supervisors, paging by SMS and push, 15-minute acknowledgement, escalation to second on-call and super admins | Integration test: unacknowledged Level 3 flag escalates at minute 15 | SAFE-01, NTF-01 | P1 | M |
| MW-SAFE-04 | Crisis console: flag queue, client context (intake summary and recent messages, each view audited), action log, outcome required to close | Flag cannot close without an outcome and responder | SAFE-03, FND-09 | P1 | M |
| MW-SAFE-05 | Keyword lists per language, versioned, edited only by clinicians in admin | Changes audited; scanner picks up a new version without redeploy | SAFE-01, ADM-05 | P1 | S |
| MW-SAFE-06 | Safety plan editor for practitioners; read-only client view, also offline in the mobile app later | Plan encrypted at rest; client sees it from the help panel | SAFE-01 | P2 | S |
| MW-SAFE-07 | Optional emergency contact with explicit consent to contact; every use logged | Contact details visible only through the crisis console | SAFE-04, CON-01 | P2 | S |
| MW-SAFE-08 | Crisis drill mode on staging: simulate a Level 3 flag end to end | Drill run documented before beta and every quarter | SAFE-03 | P2 | S |

### NOTE: Clinical records

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-NOTE-01 | `clinical_notes` schema; SOAP template and free-text format; encrypted draft autosave | Draft survives a browser crash | FND-07, SCH-03 | P1 | M |
| MW-NOTE-02 | Sign note (becomes immutable); amendments create a linked new version with a reason | Signed note body cannot change; history shows every version | NOTE-01 | P1 | S |
| MW-NOTE-03 | Notes timeline per client for the treating practitioner and assigned supervisor; every read audited | Previous practitioner after a switch keeps read access to own notes only | NOTE-02, MAT-04 | P1 | M |
| MW-NOTE-04 | Unsigned-note reminder 24 hours after a session; completion rate feeds quality reviews | Rate visible in the practitioner review | NOTE-02, NTF-01 | P2 | S |
| MW-NOTE-05 | Legal export package: for a lawful request, a sealed export of notes, messages, crisis events and audit trail with SHA-256 manifest; needs approval by two super admins | Export impossible with one approval; the export itself is audited | NOTE-03, FND-08 | P2 | M |

### SUP: Supervision and practitioner wellbeing

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-SUP-01 | Supervisor to practitioner links managed in admin | Supervisor access follows the link and ends when it is removed | ADM-03 | P2 | S |
| MW-SUP-02 | Supervision requests on a case and supervision session log with encrypted notes | Practitioner can request; supervisor sees request queue | SUP-01 | P2 | M |
| MW-SUP-03 | Practitioner wellbeing: caseload indicators (sessions per week, open flags), bookable peer-support and restorative sessions, self-care resources | Caseload over a configured threshold alerts the supervisor | SUP-02 | P3 | M |

### QA: Quality and evaluation

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-QA-01 | Post-session client feedback: 1 to 5 rating and optional comment; not public in v1 | Feedback visible to quality reviewers, not to the practitioner individually below 5 responses | SCH-04 | P1 | S |
| MW-QA-02 | Quarterly performance review: ratings, retention, response time, note completion, reviewer score, outcome (continue, improvement plan, suspend) | Suspend outcome removes the practitioner from matching | QA-01, PRAC-03 | P2 | M |
| MW-QA-03 | Qualitative session audits: configurable rubric, random sample of 2 completed sessions per practitioner per quarter, auditor access audited | Sampling is random and logged; client consent for QA is in the telehealth consent | NOTE-03, SUP-01 | P2 | M |
| MW-QA-04 | Complaints: client reports a concern about a practitioner; ops queue with a 2-business-day response target | Complaint outcome recorded and linked to the next review | ADM-01 | P2 | S |

### ADM: Admin console

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-ADM-01 | Admin shell in the `(admin)` route group with role-aware navigation | Each staff role sees only its sections | AUTH-05, FND-11 | P1 | M |
| MW-ADM-02 | User management: search by email or phone through blind index, suspend, reset MFA, view sessions | No staff role sees message or note content here | ADM-01 | P1 | M |
| MW-ADM-03 | Practitioner management: verification queue, tier, capacity, status | Status changes audited | ADM-01, PRAC-03 | P1 | S |
| MW-ADM-04 | Assignment management: view and reassign with reason | Reassignment notifies client and both practitioners | ADM-01, MAT-04 | P1 | S |
| MW-ADM-05 | Configuration: help numbers, keyword lists, consent documents, plans and prices, retention periods | Every config change audited and versioned | ADM-01 | P1 | M |
| MW-ADM-06 | Audit log viewer with filters and CSV export | Viewer access itself is audited | ADM-01, FND-08 | P1 | S |
| MW-ADM-07 | Break-glass record access with typed reason and alert to super admins | Access expires after 60 minutes | ADM-01, NOTE-03 | P2 | S |
| MW-ADM-08 | Operations dashboard: signups, intake completion, match time, sessions, practitioner response time (aggregates only) | No per-client data on the dashboard | ADM-01 | P2 | M |

### PRV: Privacy and PDPA rights

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-PRV-01 | Data access export: async job builds JSON and PDF of the client's own data, download link valid 7 days | Export includes messages and assessments, excludes practitioner notes unless policy allows | MSG-02, FND-10 | P1 | M |
| MW-PRV-02 | Correction requests for profile and intake data | Request and outcome recorded | ADM-01 | P2 | S |
| MW-PRV-03 | Erasure workflow: admin checks retention and legal hold, pseudonymises identity fields, crypto-shreds deletable classes (journal, mood), keeps clinical records for the retention period | Erased account cannot log in; retained records carry no direct identifiers | PRV-04 | P2 | L |
| MW-PRV-04 | Retention engine: period per data class from config, nightly job, legal-hold flag | Dry-run mode lists what would be deleted | ADM-05, FND-10 | P2 | M |
| MW-PRV-05 | Privacy notice and DPO contact page in three languages; essential cookies only | No non-essential cookie set anywhere (automated scan in CI) | CON-01 | P1 | S |
| MW-PRV-06 | Breach response runbook and incident record in admin | Runbook tested in a tabletop exercise before launch | ADM-01 | P2 | S |

## Tasks 5: notifications, wellness, language and accessibility, mobile, DevOps

### NTF: Notifications

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-NTF-01 | Notification service: SMS (Text.lk), email (SMTP), push (FCM); templates by ID and locale; outbox through asynq; delivery status; quiet hours 22:00 to 07:00 except crisis paging | Lint rule or test rejects templates containing variables from protected fields | FND-10, AUTH-04 | P1 | M |
| MW-NTF-02 | Email templates in three languages with neutral subjects ("You have a new update") | Subject lines reviewed against the no-protected-data rule | NTF-01 | P1 | S |
| MW-NTF-03 | Web push for the PWA | Works on Android Chrome; falls back to SMS | NTF-01 | P2 | S |
| MW-NTF-04 | Notification preferences screen per channel and type | Crisis and security alerts cannot be switched off | NTF-01 | P1 | S |

### WEL: Content, assessments and wellness tools

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-WEL-01 | Articles: admin Markdown editor, locale, tags, publish; public library pages with SEO metadata | Pages render server-side and score 90+ on Lighthouse SEO | ADM-01 | P1 | M |
| MW-WEL-02 | PHQ-9 and GAD-7 with validated Sinhala and Tamil translations, scoring, trend chart, shared with the assigned practitioner; PHQ-9 item 9 above 0 raises a risk flag | Scores match reference scoring tables in tests | SAFE-01 | P2 | M |
| MW-WEL-03 | Daily mood check-in with 30-day trend | Client controls whether the practitioner can see it | FND-07 | P2 | S |
| MW-WEL-04 | Private journal, encrypted; client can share a single entry into the room | Unshared entries never readable by practitioners | MSG-02 | P2 | S |
| MW-WEL-05 | Family and carer support: content section plus a "supporting someone" intake path that matches to practitioners with a family-support specialty | Family member is a separate client account with no access to the loved one's data | INT-01, MAT-01 | P2 | M |
| MW-WEL-06 | Guided self-help programmes (multi-week, step-unlocking) | Progress saved per step | WEL-01 | P4 | L |
| MW-WEL-07 | Moderated group sessions and support groups | Out of v1; needs its own consent and moderation rules | VID-03 | P4 | L |

### LANG: Language and accessibility

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-LANG-01 | Translation workflow: English source keys, Sinhala and Tamil by human translators, CI check for missing keys, pseudo-locale for layout testing | Build fails on a missing `si` or `ta` key | FND-11 | P1 | S |
| MW-LANG-02 | Sinhala and Tamil QA: typography, line height, Unicode input, search with Sinhala and Tamil terms | Practitioner search returns matches for Sinhala queries | LANG-01, PRAC-05 | P1 | S |
| MW-LANG-03 | WCAG 2.2 AA: axe checks in CI, keyboard paths, contrast, screen reader passes with NVDA and TalkBack | Zero critical axe violations on core flows | FND-11 | P1 | M |
| MW-LANG-04 | PWA: installable, offline shell that always serves the help panel and cached safety plan | Help panel loads in airplane mode | SAFE-02 | P2 | S |

### MOB: Flutter client app (Phase 3)

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-MOB-01 | Scaffold: staging and production flavours, Riverpod, dio with client generated from `openapi.yaml`, secure storage, ARB files from the same i18n keys, Sinhala and Tamil fonts | Builds for Android and iOS in CI | FND-06 | P3 | M |
| MW-MOB-02 | Auth, consent, intake and matching screens | Same flows pass as on web | MOB-01 | P3 | L |
| MW-MOB-03 | Room chat with WebSocket, attachments, voice notes | Reconnects after app resume without lost messages | MOB-01, MSG-03 | P3 | L |
| MW-MOB-04 | Booking, appointments and wallet | Matches web behaviour | MOB-01, SCH-03 | P3 | M |
| MW-MOB-05 | Calls with `livekit_client`, background audio, Bluetooth headsets | Call continues when the screen locks | MOB-01, VID-02 | P3 | L |
| MW-MOB-06 | Push via FCM and APNs with no content; deep links into the room or appointment | Payload audit shows no protected data | MOB-01, NTF-01 | P3 | S |
| MW-MOB-07 | App lock (biometric or PIN), screenshot blocking on sensitive screens, offline help panel and safety plan | Screenshot blocked on chat and notes screens on Android | MOB-02, SAFE-06 | P3 | M |
| MW-MOB-08 | Payments through the official PayHere Flutter SDK | Same webhook path grants credits | MOB-04, PAY-03 | P3 | M |
| MW-MOB-09 | Store release: privacy labels, Play health-app declaration, reviewer test account | Approved on both stores | MOB-02..08 | P3 | M |

### OPS: DevOps, security and observability

| ID | Task | Acceptance criteria | Depends | Phase | Size |
| --- | --- | --- | --- | --- | --- |
| MW-OPS-01 | Production environment: separate Oracle compartment and instances, PostgreSQL WAL archiving to R2 with point-in-time recovery | Restore to a chosen minute demonstrated | FND-13 | P2 | M |
| MW-OPS-02 | Encrypted backups with `age`, 35-day retention, monthly automated restore test | Restore test result posted to the ops channel | OPS-01 | P2 | S |
| MW-OPS-03 | Monitoring: Prometheus RED metrics per endpoint, Grafana dashboards, Loki, GlitchTip with scrubbing, Uptime Kuma, alerts through n8n | Alert fires on API error rate above 2% for 5 minutes | FND-13 | P2 | M |
| MW-OPS-04 | Load test with k6: 500 concurrent WebSocket clients, 50 concurrent calls, booking spike | p95 API latency under 300 ms at target load | OPS-03, VID-01 | P2 | M |
| MW-OPS-05 | Security scanning: govulncheck, npm audit, Trivy on images, OWASP ZAP baseline in CI | Critical findings block merge | FND-12 | P1 | S |
| MW-OPS-06 | External penetration test and fixes before public launch | No open high or critical findings at launch | All P1 and P2 | P2 | L |
| MW-OPS-07 | Secrets through Docker secrets in Portainer, none in the repo, rotation runbook | Secret scanning in CI finds nothing | FND-12 | P1 | S |
| MW-OPS-08 | Zero-downtime deploys (blue/green behind Caddy) and expand-then-contract migration rule | Deploy during a load test drops no requests | OPS-01 | P2 | M |
| MW-OPS-09 | Incident runbooks and a public status page | Runbooks for outage, data breach, LiveKit failure, PayHere failure | OPS-03 | P2 | S |

## Definition of done and testing

A task is done only when every item below holds; you review against this list before merging anything the agent produced.

- [ ] Acceptance criteria in the task row pass and are covered by automated tests.
- [ ] Go: unit tests for services, integration tests against real PostgreSQL and Redis through testcontainers-go; coverage of the touched module at 80% or more.
- [ ] Every endpoint has an authorisation test for each role that must be refused, not only the role that is allowed.
- [ ] Any code touching money, credits or bookings has a concurrency test.
- [ ] Web: component tests for forms; Playwright end-to-end test for every user-facing flow the task adds, run in `en` and at least one of `si` or `ta`.
- [ ] OpenAPI updated and generated code committed; CI stale-check passes.
- [ ] Migrations reversible; no destructive change without the expand-then-contract steps.
- [ ] No protected data in logs, errors, notifications, analytics or URLs (query strings included).
- [ ] All new strings in three locale files; axe check clean on new screens.
- [ ] govulncheck, npm audit and Trivy show no new critical findings.
- [ ] Short note in the PR: what changed, how to test it, any `TODO(MW-Q-NN)` left behind.

Release gates:

| Gate | Before | Required evidence |
| --- | --- | --- |
| G1 MVP complete | Private beta | All P1 tasks done; crisis drill passed on staging; restore test passed |
| G2 Beta exit | Public launch | External pentest clean of high and critical findings; PDPA checklist signed off by a lawyer; 4 weeks of beta with no Severity 1 incident |
| G3 B2B ready | First corporate or NGO contract | ORG-01 to ORG-05 done; cohort-suppression test passing; org data-processing agreement template approved |

## Gemini execution order and prompt pack

Feed the agent one task at a time, in the waves below; within a wave, follow the order listed, because it respects every dependency in the task tables. Export this doc to Markdown and put it in the repo as `docs/SPEC.md` so the agent can read it.

1. **Wave 1, Foundation (P0):** FND-01 to FND-13.
2. **Wave 2, Identity and plumbing:** AUTH-01, AUTH-02, AUTH-04, AUTH-03, AUTH-05, AUTH-06, AUTH-07, AUTH-09, CON-01, CON-02, NTF-01, NTF-02, NTF-04, ADM-01, ADM-02, ADM-05, ADM-06, AUTH-08, LANG-01, LANG-03, PRV-05, OPS-05, OPS-07.
3. **Wave 3, Safety and practitioners:** SAFE-01, SAFE-02, SAFE-03, SAFE-04, SAFE-05, PRAC-01, PRAC-02, PRAC-03, PRAC-04, ADM-03, PRAC-05.
4. **Wave 4, The care loop:** CRD-01, CRD-02, CRD-04, SCH-01, SCH-02, SCH-03, SCH-04, SCH-05, SCH-06, INT-01, INT-02, INT-03, INT-04, MSG-01 to MSG-08, MAT-01 to MAT-04, ADM-04, PRAC-06, LANG-02.
5. **Wave 5, Sessions and money:** VID-01 to VID-04, NOTE-01 to NOTE-03, PAY-01, PAY-02, PAY-03, PAY-05, QA-01, WEL-01, PRV-01. **Gate G1: private beta.**
6. **Wave 6, Beta hardening (P2):** every remaining P2 task, starting with OPS-01, OPS-02, OPS-03, SAFE-08, PRV-04, PRV-03, then the rest; OPS-06 (pentest) last. **Gate G2: public launch.**
7. **Wave 7, Mobile and B2B (P3):** MOB-01 to MOB-09 in order, ORG-01 to ORG-06, SLS-01 to SLS-04, SUP-03, PRAC-08, VID-06, SCH-08. **Gate G3 before the first B2B contract.**
8. **Wave 8, Scale (P4):** ORG-07, WEL-06, WEL-07.

Put this file at the repo root as `GEMINI.md` (Gemini CLI loads it as project context on every run):

```markdown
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
```

Prompt to paste for each task (replace the ID):

```markdown
Implement task MW-SCH-03 from docs/SPEC.md.

1. Read GEMINI.md, then the task row, its dependencies, and the data model and API
   rows it touches. List the files you plan to create or change before writing code.
2. Update api/openapi.yaml first if the task adds or changes endpoints, then run make gen.
3. Write the migration and sqlc queries, then the service with tests, then the handler,
   then the web UI if the task has one.
4. Run make lint and make test. Fix every failure.
5. Finish with: files changed, how each acceptance criterion is tested, and any
   TODO(MW-Q-NN) you left. Do not start the next task.
```

## Open questions

Q-01, Q-03 and Q-08 block launch; the rest can be answered during the build. The agent references these IDs in `TODO(MW-Q-NN)` comments.

- [ ] **MW-Q-01** Which registration, licence or professional membership proves each practitioner category may practise in Sri Lanka? Needed for the PRAC-03 checklist; confirm with a lawyer and a senior clinician.
- [ ] **MW-Q-02** Retention periods for clinical notes, messages, call metadata and crisis records.
- [ ] **MW-Q-03** When must confidentiality be broken (risk to self, risk to others, abuse disclosures), and who is notified? Drives the crisis protocol and the consent wording.
- [ ] **MW-Q-04** May clients outside Sri Lanka (Australia, UAE and others) use the service in v1, and under whose practice rules?
- [ ] **MW-Q-05** Final payout share per tier, withholding tax on practitioner payments, and VAT registration.
- [ ] **MW-Q-06** Final prices per tier and package contents; LKR only, or USD pricing for expatriates?
- [ ] **MW-Q-07** Is session recording needed at all, or can VID-06 be dropped?
- [ ] **MW-Q-08** Who staffs the on-call supervisor roster at launch, and what hours are covered? The crisis protocol cannot go live without it.
- [ ] **MW-Q-09** Source and permission for validated Sinhala and Tamil versions of PHQ-9 and GAD-7.
- [ ] **MW-Q-10** Where do Sri Lankan Sign Language interpreters come from (partner organisation or freelancers), and what does a session cost?
- [ ] **MW-Q-11** Is the MindWell name and domain available and clear of trademark conflicts in Sri Lanka?
- [ ] **MW-Q-12** Who is the named Data Protection Officer?
- [ ] **MW-Q-13** What claims data will an insurer partner require (shapes ORG-07)?

### Sources

- [Daily FT: Data protection compliance regime takes effect on 1 Jan 2027](https://www.ft.lk/front-page/Data-protection-compliance-regime-takes-effect-on-1-Jan-2027/44-795776)
- [Ada Derana: DPA circular on PDPA commencement](https://adaderana.lk/news/cmsjsp2vt0005356q4pjfv4ih)
- [Find A Helpline: Sri Lanka](https://findahelpline.com/countries/lk)
- [TherapyRoute: Crisis lines in Sri Lanka](https://www.therapyroute.com/article/suicide-hotlines-and-crisis-lines-in-sri-lanka)
- [The Morning: Emergency hotlines](https://www.themorning.lk/brunch-page-3-emergency-hotlines)
