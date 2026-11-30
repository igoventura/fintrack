# API Conventions

Reference for REST conventions and the endpoint sketch. Load for any backend or frontend
API work.

## Conventions

- Base path `/api/v1`; JSON in/out.
- Auth: `Authorization: Bearer <token>` (required except health/readiness).
- IDs: UUID strings.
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
