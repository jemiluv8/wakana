# Go API end-to-end testing

The suite runs the root Wakana binary and sends requests over HTTP. Tests use the real router, middleware, services, and database migrations. The first milestone checks that the current API can boot with PGlite and that River can finish a job.

## 1. Add a startup smoke test

- Build the binary once, run `migrate` and `migrate-jobs`, then run `serve` with a temporary config and an in-memory PGlite database.
- Wait for `GET /api/v1/health` to return HTTP 200 and `database_status: 1`. Verify an API write and read, and check that River's startup weekly report job completes.
- Start with one PGlite instance. If River needs isolation, try a separate PGlite instance for its queue and run its migrations there. Verify the worker can still access app data through the application database connection.
- Capture command output on failure and clean up the Wakana and PGlite processes after the test.

Run from the repository root on macOS or Linux with Go and Node.js 20 or later:

```sh
npm ci --prefix testing/e2e
go test -tags=e2e -count=1 -v ./testing/e2e
```

The first smoke run passed with one shared PGlite instance, including both migrations, signup and login, and completion of the River startup job.

The [API E2E workflow](../.github/workflows/api-e2e.yml) runs the PGlite suite on every push. Successful runs show Go statement coverage in the job summary and publish the HTML report and raw profile in the `api-e2e-coverage` artifact. To generate coverage locally, run:

```sh
make e2e-coverage
```

The target prints per-function and total statement coverage and writes `coverage/api-e2e.out` and `coverage/api-e2e.html`. The HTML report opens on a per-file table with statement counts and percentages. Click a file to jump to its highlighted source.

## 2. Measure local turnaround

Run the same smoke test against native PostgreSQL. Measure database startup, migrations, readiness, and total runtime on fresh and warm runs. The current CI baseline uses PGlite.

## 3. Expand API coverage

Add signup and login assertions, authenticated and unauthenticated profile requests, and a heartbeat submission followed by a read. Add email OTP with a local SMTP capture server. Each scenario should create its own data and run independently.

## 4. Retire the legacy Postman setup

Delete the Newman runner, Postman collections, and the database fixtures and configuration used only by the old runner. Remove the commented CI steps and update the README with the Go suite command. Keep the independently run mail tests.
