# MindWell Sri Lanka — Operations & Compliance Runbooks

## 1. PDPA Data Breach Response (MW-PRV-06)
- **Target**: Notify Sri Lanka Data Protection Authority within **72 hours** of confirming a personal data breach.
- **Immediate containment**: Revoke compromised sessions (`POST /v1/auth/logout-all`), rotate affected DEK version (`crypto.EnvelopeCipher.RotateKey`), and preserve `audit_log` hash chain.
- **DPO**: `TODO(MW-Q-12)` — confirm named Data Protection Officer contact.

## 2. Crisis Escalation Drill (MW-SAFE-08)
- Trigger a test Level 3 `risk_flag` on staging (`POST /v1/risk-flags`).
- Verify primary on-call supervisor receives SMS + push, and that unacknowledged flags escalate at **minute 15** via `safety:escalate_flag`.
- Close the drill flag with outcome `drill_verified`.

## 3. LiveKit Media Failure (MW-OPS-09)
- Clients automatically fall back to audio-only when bandwidth drops (`MW-VID-05`) or TURN on TLS 443 (`infra/livekit.yaml`).
- If LiveKit SFU is unreachable, direct active sessions to the 24/7 messaging room (`live_chat`) and reschedule affected slots with automatic credit refund.

## 4. PayHere Webhook Outage (MW-OPS-09)
- Run daily reconciliation (`MW-PAY-08`) comparing PayHere records against `orders` and replay missed `notify_url` events idempotently via `payment_events`.
