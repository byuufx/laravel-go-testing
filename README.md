# laravel-go-testing

A small loans CRUD API to see how [Laravel Go](https://laravel.com/go/docs) works. Laravel Go is in beta; this uses `go.laravel.com` v0.6.0.

## Run it

Only Docker is needed.

```sh
docker compose up -d --build
curl http://localhost:8000/api/loans
```

The app is at http://localhost:8000. Stop it with `docker compose down` (add `-v` to also delete the database).

## Endpoints

A loan starts as a proposal. Accepting a pending proposal creates the loan.

| Method    | URI | Handler | Success |
| --------- | --- | ------- | ------- |
| GET       | `/api/proposals` | `proposals.Index` | 200, paginated (15 per page) |
| POST      | `/api/proposals` | `proposals.Store` | 201 |
| GET       | `/api/proposals/{proposal}` | `proposals.Show` | 200 |
| PUT/PATCH | `/api/proposals/{proposal}` | `proposals.Update` | 200, pending only, changes only the fields sent |
| DELETE    | `/api/proposals/{proposal}` | `proposals.Destroy` | 204, not if accepted |
| POST      | `/api/proposals/{proposal}/acceptance` | `proposalacceptances.Store` | 201, returns the loan |
| POST      | `/api/proposals/{proposal}/rejection` | `proposalrejections.Store` | 200, returns the proposal |
| GET       | `/api/loans` | `loans.Index` | 200, paginated (15 per page) |
| GET       | `/api/loans/{loan}` | `loans.Show` | 200 |
| PUT/PATCH | `/api/loans/{loan}` | `loans.Update` | 200, `status` only (`active`, `suspended` or `paid`) |
| DELETE    | `/api/loans/{loan}` | `loans.Destroy` | 204, paid loans only |

Validation errors return 422, unknown ids return 404, and an action the current status does not allow returns 409.

| Proposal field | Allowed |
| -------------- | ------- |
| `borrower_name` | up to 255 characters |
| `borrower_email` | a valid email address |
| `currency` | three uppercase letters (ISO 4217 style, not checked against the list) |
| `amount` | 0.01 to 1,000,000,000, two decimal places at most |
| `annual_interest_rate` | percent, 0 to 100, two decimal places at most |
| `term_months` | 1 to 600 |
| `fees` | optional, default 0, less than `amount` |
| `first_payment_date` | optional, `YYYY-MM-DD`, after today |
| `expires_on` | optional, today or later, default 7 days from today. Acceptance is refused after it |

The server calculates `disbursed_amount` (`amount` minus `fees`) and `monthly_payment` (fixed installment on `amount`, rounded to cents). Amounts always use two decimal places, whatever the currency. Dates are in UTC.

Money and rates are exact decimals, returned as JSON strings.

```sh
curl -X POST http://localhost:8000/api/proposals \
  -H 'Content-Type: application/json' -H 'Accept: application/json' \
  -d '{"borrower_name":"Ada Lovelace","borrower_email":"ada@example.com","currency":"EUR","fees":"100.00","amount":"5000.00","annual_interest_rate":"9.75","term_months":12}'

curl -X POST http://localhost:8000/api/proposals/1/acceptance -H 'Accept: application/json'

curl -X PATCH http://localhost:8000/api/loans/1 \
  -H 'Content-Type: application/json' -H 'Accept: application/json' \
  -d '{"status":"paid"}'
```

In Windows PowerShell use `curl.exe`, or `Invoke-RestMethod`.

## How it works

Follow a request through these files, in order:

| Step | File | Laravel PHP equivalent |
| ---- | ---- | ---------------------- |
| Entry point and wiring | `main.go`, `bootstrap/app.go` | `bootstrap/app.php` |
| Routes (`/api` prefix) | `routes/api.go` | `routes/api.php` |
| Handlers and validation | `handlers/proposals/`, `handlers/loans/` | controller and form requests |
| Accepting, in one transaction | `actions/proposals.go` | action class |
| Model | `models/proposal.go`, `models/loan.go` | Eloquent model |
| Migration | `database/migrations/*_create_{proposals,loans}_table.go` | migration |
| Factory | `database/factories/proposal.go` | factory |
| Tests | `tests/feature/{proposals,loans}_test.go` | feature tests |

Things that differ from PHP:

- Handlers are plain functions: `func(*web.Request) *web.Response`. Errors are returned and passed to `web.Fail`.
- Validation is a typed struct with a `Rules()` method, used as `r.Validate[StoreProposal]()`.
- `validation.Sometimes[T]` tells a field that was left out apart from one sent empty.
- Migrations are forward-only, and are registered in `database/migrations/migrations.go`.
- The app compiles to one binary, which also runs commands such as `./app migrate`.

## Tests

```sh
docker compose run --rm test
```

Runs `go vet` and `go test` against PostgreSQL. After changing code, rebuild the app with `docker compose up -d --build`.

## Not production ready

There is no authentication: anyone who can reach the API can accept any proposal and change any loan. There is no repayment schedule or outstanding balance. The database password in `compose.yaml` is a local default, and `APP_KEY` is regenerated on each start unless you set it. Ports are bound to `127.0.0.1` only.

## License

The starter is [Laravel's](https://github.com/laravel/go), MIT licensed. See `LICENSE.md`.
