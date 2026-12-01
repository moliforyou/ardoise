# HTTP API

Every path below except `/health` and `/api/auth/*` needs an `Authorization: Bearer <token>` header. Amounts are integer cents, so $10.00 is `1000`.

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/health` | Liveness check. |
| POST | `/api/auth/register` | Create a user. |
| POST | `/api/auth/login` | Return a token. |
| GET | `/api/users/me` | The caller's user. |
| GET | `/api/users` | Every user. |
| PUT | `/api/users/{id}` | Change your display name. |
| PUT | `/api/users/{id}/password` | Change your password. |
| DELETE | `/api/users/{id}` | Deactivate your account. |
| GET | `/api/friends` | Users who share a group with you. |
| GET | `/api/friends/{user_id}/balances` | Your balance with one friend. |
| POST | `/api/groups` | Create a group. |
| GET | `/api/groups` | Your groups. |
| PUT | `/api/groups/{id}` | Rename a group. |
| DELETE | `/api/groups/{id}` | Delete a group. |
| POST | `/api/groups/{id}/members` | Invite a user. |
| DELETE | `/api/groups/{id}/members/{user_id}` | Remove a member. |
| GET | `/api/invitations` | Your pending invitations. |
| POST | `/api/invitations/{id}/accept` | Join the group. |
| POST | `/api/invitations/{id}/decline` | Decline the invitation. |
| POST | `/api/expenses` | Create an expense. The caller is the payer. |
| GET | `/api/expenses` | Your expenses, or a group's with `?group_id=`. |
| PUT | `/api/expenses/{id}` | Update an expense. |
| DELETE | `/api/expenses/{id}` | Delete an expense. |
| GET | `/api/balances` | Net balances and suggested payments, optionally for `?group_id=`. |
| POST | `/api/settlements` | Record a payment from the caller to `receiver_id`. |

`GET /api/expenses` returns `{"data": [...], "next_cursor": "..."}`. Pass `?limit=` (1 to 100, default 20) and the `next_cursor` value as `?cursor=` to read the next page.

An expense body looks like this:

```json
{
	"group_id": "optional group id",
	"description": "Dinner",
	"total_cents": 9000,
	"split_type": "EQUAL",
	"splits": [{"user_id": "alice"}, {"user_id": "bob"}]
}
```

| `split_type` | `value` in each split |
| --- | --- |
| `EQUAL` | Ignored. |
| `EXACT` | Cents for that user. The values must sum to `total_cents`. |
| `PERCENTAGE` | Percent for that user. The values must sum to 100. |
| `SHARES` | Share count for that user. |

Split values must be between 0 and 1e15.
