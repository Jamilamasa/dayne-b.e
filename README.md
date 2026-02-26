# dayne-be

Backend API for debt management tracking.

## Features
- Create a debt loan tracker with borrower/lender details.
- Manage and public token links (no login required).
- Archived read-only loan link after completion.
- Record monthly payments with optional proof document upload (R2 presigned upload).
- Lender approves/rejects payments from public link.
- Automatic balance/progress/estimated completion calculations.
- Immutable audit log of all actions (who changed what and when).
- Auto-completion email to borrower + lender when the loan is fully approved and archived.
- Cron endpoint to send due reminders to both lender and borrower via Brevo.
- Shared-DB safe naming: all Dayne tables/indexes/triggers are prefixed with `dayne_`.
- Dedicated migration ledger table: `dayne_schema_migrations` (separate from Rawdah migrations).

## Stack
- Go 1.22
- Gin
- Postgres + SQL migrations
- Brevo email API
- Cloudflare R2 (optional) for proof-of-payment files

## Run locally
1. Copy env file:
```bash
cp .env.example .env
```
2. Update `DATABASE_URL` and optional email/R2 credentials.
3. Install dependencies:
```bash
go mod tidy
```
4. Start API:
```bash
go run ./cmd/api
```

Server starts at `http://localhost:8080`.

## Important endpoints
- `POST /v1/loans`
- `GET /v1/loans/manage/:manageToken`
- `POST /v1/loans/manage/:manageToken/payments`
- `POST /v1/loans/manage/:manageToken/uploads/proof/presign`
- `GET /v1/loans/public/:publicToken`
- `GET /v1/loans/archive/:archivedToken`
- `POST /v1/loans/public/:publicToken/payments/:paymentID/approve`
- `POST /v1/loans/public/:publicToken/payments/:paymentID/reject`
- `GET /v1/loans/archive/:archivedToken/payments/:paymentID/proof-url`
- `POST /v1/cron/reminders/due` (requires `X-Cron-Secret` header)

## Cron reminder payload
```json
{
  "date": "2026-02-26"
}
```

`date` is optional. If omitted, server date is used.
