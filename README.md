# laravel-go-testing

A small tasks CRUD API to see how [Laravel Go](https://laravel.com/go/docs) works. Laravel Go is in beta; this uses `go.laravel.com` v0.6.0.

## Run it

Only Docker is needed.

```sh
docker compose up -d --build
curl http://localhost:8000/api/tasks
```

The app is at http://localhost:8000. Stop it with `docker compose down` (add `-v` to also delete the database).

## Endpoints

| Method    | URI               | Handler         | Success |
| --------- | ----------------- | --------------- | ------- |
| GET       | `/api/tasks`      | `tasks.Index`   | 200, paginated (15 per page) |
| POST      | `/api/tasks`      | `tasks.Store`   | 201 |
| GET       | `/api/tasks/{task}` | `tasks.Show`  | 200 |
| PUT/PATCH | `/api/tasks/{task}` | `tasks.Update` | 200, changes only the fields sent |
| DELETE    | `/api/tasks/{task}` | `tasks.Destroy` | 204 |

Validation errors return 422, unknown ids return 404.

```sh
curl -X POST http://localhost:8000/api/tasks \
  -H 'Content-Type: application/json' -H 'Accept: application/json' \
  -d '{"title":"Learn Laravel Go","description":"Try the CRUD"}'

curl -X PATCH http://localhost:8000/api/tasks/1 \
  -H 'Content-Type: application/json' -H 'Accept: application/json' \
  -d '{"completed":true}'

curl -X DELETE http://localhost:8000/api/tasks/1
```

In Windows PowerShell use `curl.exe`, or `Invoke-RestMethod`.

## How it works

Follow a request through these files, in order:

| Step | File | Laravel PHP equivalent |
| ---- | ---- | ---------------------- |
| Entry point and wiring | `main.go`, `bootstrap/app.go` | `bootstrap/app.php` |
| Routes (`/api` prefix) | `routes/api.go` | `routes/api.php` |
| Handlers and validation | `handlers/tasks/tasks.go` | controller and form requests |
| Model | `models/task.go` | Eloquent model |
| Migration | `database/migrations/*_create_tasks_table.go` | migration |
| Factory | `database/factories/task.go` | factory |
| Tests | `tests/feature/tasks_test.go` | feature tests |

Things that differ from PHP:

- Handlers are plain functions: `func(*web.Request) *web.Response`. Errors are returned and passed to `web.Fail`.
- Validation is a typed struct with a `Rules()` method, used as `r.Validate[StoreTask]()`.
- `validation.Sometimes[T]` tells a field that was left out apart from one sent empty.
- Migrations are forward-only, and are registered in `database/migrations/migrations.go`.
- The app compiles to one binary, which also runs commands such as `./app migrate`.

## Tests

```sh
docker compose run --rm test
```

Runs `go vet` and `go test` against PostgreSQL. After changing code, rebuild the app with `docker compose up -d --build`.

## Not production ready

There is no authentication: anyone who can reach the API can change any task. The database password in `compose.yaml` is a local default, and `APP_KEY` is regenerated on each start unless you set it. Ports are bound to `127.0.0.1` only.

## License

The starter is [Laravel's](https://github.com/laravel/go), MIT licensed. See `LICENSE.md`.
