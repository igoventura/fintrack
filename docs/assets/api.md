# API Conventions

Canonical contract for REST conventions, endpoints, and resource shapes. The mockup's `store`
signatures (`prep/mockup.md`), the React types, and the Go handlers all reference this file.

## Conventions

- Base path `/api/v1`; JSON in/out.
- Auth: `Authorization: Bearer <token>` (required except health/readiness).
- Health: `GET /health` (infra) and `GET /api/health` (same handler, for the Vite `/api` proxy).
- IDs: UUID strings.
- Money: **integer minor units** (cents), always with a `currency` (ISO 4217). Negative = outflow;
  credit-card debt is negative.
- Dates: `YYYY-MM-DD`; timestamps: RFC 3339.
- Tenant scope: list endpoints accept optional `ownerType` (`user`/`household`) + `ownerId` query
  params; when omitted, default to the caller's personal scope. Accounts/transactions/categories/
  investments are filtered server-side.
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
GET    /api/health

GET    /api/v1/me

GET    /api/v1/connections/provider
POST   /api/v1/connections/connect-token
POST   /api/v1/connections
GET    /api/v1/connections
POST   /api/v1/connections/:id/sync
DELETE /api/v1/connections/:id
POST   /api/v1/webhooks/malvo

GET    /api/v1/accounts
POST   /api/v1/accounts
GET    /api/v1/accounts/:id
PATCH  /api/v1/accounts/:id
DELETE /api/v1/accounts/:id

GET    /api/v1/transactions
GET    /api/v1/transactions/tags
POST   /api/v1/transactions
GET    /api/v1/transactions/:id
PATCH  /api/v1/transactions/:id
DELETE /api/v1/transactions/:id

POST   /api/v1/transfers
DELETE /api/v1/transfers/:id

GET    /api/v1/investments

GET    /api/v1/categories
POST   /api/v1/categories
PATCH  /api/v1/categories/:id
DELETE /api/v1/categories/:id

GET    /api/v1/households
POST   /api/v1/households
GET    /api/v1/households/:id
PATCH  /api/v1/households/:id
DELETE /api/v1/households/:id
GET    /api/v1/households/:id/members
POST   /api/v1/households/:id/members
PATCH  /api/v1/households/:id/members/:userId
DELETE /api/v1/households/:id/members/:userId

GET    /api/v1/reconcile/unmatched
GET    /api/v1/reconcile/suggestions
GET    /api/v1/reconcile/matches
POST   /api/v1/reconcile/match
POST   /api/v1/reconcile/ignore
POST   /api/v1/reconcile/unignore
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
  "creditCard": null,
  "statementCloseDay": null,
  "balance": 125000,
  "ownerType": "user",
  "ownerUserId": "u1",
  "ownerHouseholdId": null,
  "source": "manual",
  "externalAccountId": null,
  "connectionId": null,
  "status": "active"
}
```

- `type`: `checking` | `savings` | `credit_card` | `cash` | `investment` | `other`.
- `status`: `active` | `closed` | `archived`.
- `ownerType`: `user` | `household`; exactly one of `ownerUserId`/`ownerHouseholdId` is set.
- `creditCard` is present for credit cards, otherwise null. It is **read-only** (from Pluggy
  `creditData`); manual cards may set `creditLimit` only:

```json
{
  "brand": "VISA",
  "level": "PLATINUM",
  "limit": 500000,
  "availableLimit": 420000,
  "dueDate": "2026-12-10",
  "closeDate": "2026-12-03",
  "minimumPayment": 15000
}
```

- `AccountInput` (create/patch): `name`, `type`, `currency`, `institution?`, `accountNumber?`,
  `creditLimit?`, `statementCloseDay?` (1–31, credit cards only), `balance?`, `ownerType`,
  `ownerUserId?`/`ownerHouseholdId?`. `creditCard` is ignored on input.

### Category

```json
{ "id": "uuid", "name": "Groceries", "parentId": null,
  "ownerType": "household", "ownerUserId": null, "ownerHouseholdId": "h1" }
```

- `CategoryInput` (create/patch): `name`, `parentId?`, `ownerType`,
  `ownerUserId?`/`ownerHouseholdId?`.
- Deleting a category soft-deletes it and sets `categoryId` to null on its transactions.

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
  "source": "synced",
  "externalId": "px1",
  "postedAt": "2026-11-27T12:00:00Z",
  "createdBy": null,
  "installment": null,
  "note": null,
  "tags": [],
  "transferId": null
}
```

- `type`: `income` | `expense` | `transfer`.
- `status`: `pending` | `posted` | `scheduled`. Scheduled rows use `date` as the scheduled date and
  are excluded from balances/spend/reconciliation until posted.
- `source`: `manual` | `synced` | `system`.
- `transferId` is read-only and derived: set on both legs of a transfer so the UI can delete the
  pair via `DELETE /api/v1/transfers/:id` (there is no transfer list endpoint in v1).
- `installment` (credit cards only, otherwise null):

```json
{ "number": 3, "total": 12, "totalAmount": 120000,
  "groupId": "purchase-key", "billId": "bill-1" }
```

- `TxInput` (create/patch): `accountId`, `amount`, `date`, `description?`, `categoryId?`, `type`,
  `status?`, `note?`, `tags?`. `currency` is derived from the account (a mismatched value is
  rejected); `installment` is read-only. Direct rows use `type` `income`/`expense`; transfer legs
  are created via `/transfers` and cannot be patched (`409`).
- `TxQuery` (list filter): `ownerType?`, `ownerId?`, `accountId?`, `accountIds?` (comma-separated
  UUIDs, max 50), `from?`, `to?`, `categoryId?`, `categoryIds?` (comma-separated UUIDs, max 50),
  `tags?` (comma-separated, any-match, max 50), `type?`, `status?`, `search?`, `includeScheduled?`,
  `limit?`, `offset?`. The list excludes scheduled rows by default; pass `status=scheduled` or
  `includeScheduled=true` to include them.
- `GET /api/v1/transactions/tags`: accepts `ownerType?`/`ownerId?` and returns
  `{ "data": ["food", ...] }` — distinct sorted tags used on active transactions in scope.

### Transfer

```json
{
  "id": "uuid",
  "fromTransactionId": "uuid",
  "toTransactionId": "uuid",
  "amount": 10000,
  "currency": "BRL",
  "date": "2026-11-30",
  "description": "Move to savings"
}
```

- `TransferInput` (create): `fromAccountId`, `toAccountId`, `amount` (positive), `currency`, `date`,
  `description?`.
- Both accounts must be accessible to the caller and share the same currency. Creation writes two
  `type=transfer` transactions (negative on the source, positive on the target) atomically; delete
  removes both sides.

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
  "source": "synced",
  "externalId": "inv5"
}
```

- `type`: `SECURITY` | `MUTUAL_FUND` | `FIXED_INCOME` | `ETF` | `EQUITY` | `OTHER`.
- `quantity` is a decimal (not money); `amount` (invested) and `balance` (current) are integer
  minor units.
- Read-only in v1: `GET /api/v1/investments` only, scoped by owner (`user`/`household`).

### Household & Membership

```json
{ "id": "uuid", "name": "Casa", "createdBy": "uuid", "role": "owner" }
{
  "householdId": "uuid",
  "userId": "uuid",
  "role": "owner",
  "user": { "id": "uuid", "email": "igo@example.com", "displayName": "Igo" }
}
```

- `role`: `owner` | `admin` | `member`. `Household.role` is the caller's role in that household.
- `POST /api/v1/households/:id/members` direct-adds an existing user by `{ "email", "role"? }`
  (`404` if the user has not signed in yet, `409` if already a member).
- `PATCH /api/v1/households/:id/members/:userId` updates `{ "role" }`. Only an `owner` can assign,
  change or remove the `owner` role; removing or demoting the last owner returns `409`.
- `DELETE /api/v1/households/:id` is owner-only and returns `409` while active shared accounts
  exist.

### Connection

```json
{
  "id": "uuid",
  "provider": "malvo",
  "externalItemId": "item1",
  "institutionName": "Nubank",
  "ownerType": "user",
  "ownerUserId": "u1",
  "ownerHouseholdId": null,
  "status": "connected",
  "lastSyncedAt": "2026-11-29T10:00:00Z",
  "disconnectedAt": null
}
```

- `status`: `connected` | `syncing` | `error` | `disconnected`.
- `GET /api/v1/connections/provider` returns `{ "provider": "malvo" }` (or `"mock"`) so the UI can label its single "Connect to &lt;provider&gt;" action.
- `POST /api/v1/connections/connect-token` returns `{ "provider": "malvo", "accessToken": "...", "widgetUrl": "https://malvo.io/connect?token=..." }`.
- `POST /api/v1/connections` accepts `{ "externalItemId", "institutionName"?, "ownerType"?, "ownerHouseholdId"? }`, stores the connection, and triggers an initial sync. When `institutionName` is omitted it is filled from the provider item during sync.
- `DELETE /api/v1/connections/:id` revokes the item at the provider (best-effort), sets `status=disconnected`, and stops future syncs; imported data is kept.

### ReconciliationMatch

```json
{
  "id": "uuid",
  "manualTransactionId": "t9",
  "syncedTransactionId": "t2",
  "confidence": 0.9,
  "method": "amount_date",
  "status": "suggested",
  "manual": { "...": "Transaction | null" },
  "synced": { "...": "Transaction | null" }
}
```

- `method`: `external_id` | `amount_date` | `description` | `manual`.
- `status`: `matched` | `suggested` | `ignored`.
- `GET /reconcile/matches` accepts an optional `status` filter (`suggested`/`matched`/`ignored`) to
  power the Matched and Ignored sections alongside `GET /reconcile/suggestions`.
- `POST /reconcile/match` accepts either `{ "matchId" }` (confirm a suggestion) or
  `{ "syncedTransactionId", "manualTransactionId" }` (manual link).
- A `suggested` row always has a `manualTransactionId`. Unmatched synced transactions have no
  suggestion row and appear in `GET /reconcile/unmatched`.
- `POST /reconcile/unignore` reverses an ignore so the synced transaction can be matched again.
