# API Conventions

Canonical contract for REST conventions, endpoints, and resource shapes. The mockup's `store`
signatures (`prep/mockup.md`), the React types, and the Go handlers all reference this file.

## Conventions

- Base path `/api/v1`; JSON in/out.
- Auth: `Authorization: Bearer <token>` (required except health/readiness).
- IDs: UUID strings.
- Money: **integer minor units** (cents), always with a `currency` (ISO 4217). Negative = outflow.
- Dates: `YYYY-MM-DD`; timestamps: RFC 3339.
- Pagination on list endpoints:

```json
{ "data": [ ... ], "meta": { "limit": 50, "offset": 0, "total": 123 } }
```

- Error envelope:

```json
{ "error": { "code": "VALIDATION_ERROR", "message": "..." } }
```

- Status codes: `200` ok · `201` created · `400` validation · `401` unauthenticated ·
  `403` forbidden · `404` not found · `409` conflict · `500` internal.

## Endpoint sketch

```
GET    /health

GET    /api/v1/me

POST   /api/v1/connections
GET    /api/v1/connections
POST   /api/v1/connections/:id/sync
POST   /api/v1/webhooks/pluggy

GET    /api/v1/accounts
POST   /api/v1/accounts
GET    /api/v1/accounts/:id
PATCH  /api/v1/accounts/:id
DELETE /api/v1/accounts/:id

GET    /api/v1/transactions
POST   /api/v1/transactions
GET    /api/v1/transactions/:id
PATCH  /api/v1/transactions/:id
DELETE /api/v1/transactions/:id

GET    /api/v1/investments

GET    /api/v1/categories
POST   /api/v1/categories
PATCH  /api/v1/categories/:id
DELETE /api/v1/categories/:id

POST   /api/v1/households
GET    /api/v1/households/:id
POST   /api/v1/households/:id/members
DELETE /api/v1/households/:id/members/:userId

GET    /api/v1/reconcile/unmatched
GET    /api/v1/reconcile/suggestions
POST   /api/v1/reconcile/match
POST   /api/v1/reconcile/ignore
```

## Resource shapes

### User

```json
{ "id": "uuid", "email": "igo@example.com", "displayName": "Igo" }
```

### Account

```json
{
  "id": "uuid",
  "name": "Checking",
  "type": "checking",
  "currency": "BRL",
  "institution": "Nubank",
  "accountNumber": "•••• 1234",
  "creditLimit": null,
  "balance": 125000,
  "ownerType": "user",
  "ownerUserId": "u1",
  "ownerHouseholdId": null,
  "source": "manual",
  "pluggyAccountId": null,
  "status": "active"
}
```

- `type`: `checking` | `savings` | `credit_card` | `cash` | `investment` | `other`.
- `ownerType`: `user` | `household`; exactly one of `ownerUserId`/`ownerHouseholdId` is set.
- `AccountInput` (create/patch): `name`, `type`, `currency`, `institution?`, `accountNumber?`,
  `creditLimit?`, `balance?`, `ownerType`, `ownerUserId?`/`ownerHouseholdId?`.

### Category

```json
{ "id": "uuid", "name": "Groceries", "parentId": null,
  "ownerType": "household", "ownerUserId": null, "ownerHouseholdId": "h1" }
```

### Transaction

```json
{
  "id": "uuid",
  "accountId": "uuid",
  "amount": -12000,
  "currency": "BRL",
  "date": "2026-11-27",
  "description": "Supermarket",
  "categoryId": "c2",
  "type": "expense",
  "status": "posted",
  "source": "pluggy",
  "externalId": "px1",
  "note": null,
  "tags": []
}
```

- `type`: `income` | `expense` | `transfer`.
- `status`: `pending` | `posted`.
- `source`: `manual` | `pluggy` | `system`.
- `TxInput` (create/patch): `accountId`, `amount`, `currency`, `date`, `description?`,
  `categoryId?`, `type`, `status?`, `note?`, `tags?`.
- `TxQuery` (list filter): `accountId?`, `from?`, `to?`, `categoryId?`, `type?`, `status?`,
  `limit?`, `offset?`.

### Investment

```json
{
  "id": "uuid",
  "type": "ETF",
  "subtype": "ETF",
  "name": "ISUS11 STOCK",
  "code": "ISUS11",
  "isin": "123456789",
  "issuer": null,
  "institution": null,
  "quantity": 1,
  "amount": 200000,
  "balance": 200000,
  "currency": "BRL",
  "status": "active",
  "ownerType": "user",
  "ownerUserId": "u1",
  "ownerHouseholdId": null,
  "source": "pluggy",
  "externalId": "inv5"
}
```

- `type`: `SECURITY` | `MUTUAL_FUND` | `FIXED_INCOME` | `ETF` | `EQUITY` | `OTHER`.
- `quantity` is a decimal (not money); `amount` (invested) and `balance` (current) are integer
  minor units.
- Read-only in v1: `GET /api/v1/investments` only, scoped by owner (`user`/`household`).

### Household & Membership

```json
{ "id": "uuid", "name": "Casa" }
{ "householdId": "uuid", "userId": "uuid", "role": "owner" }
```

- `role`: `owner` | `admin` | `member`.

### Connection

```json
{
  "id": "uuid",
  "pluggyItemId": "item1",
  "institutionName": "Nubank",
  "status": "connected",
  "lastSyncedAt": "2026-11-29T10:00:00Z"
}
```

- `status`: `connected` | `syncing` | `error` | `disconnected`.

### ReconciliationMatch

```json
{
  "id": "uuid",
  "manualTransactionId": "t9",
  "syncedTransactionId": "t2",
  "confidence": 0.9,
  "method": "amount_date",
  "status": "suggested"
}
```

- `method`: `external_id` | `amount_date` | `description` | `manual`.
- `status`: `matched` | `suggested` | `ignored`.
