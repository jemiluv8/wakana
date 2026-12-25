# API end-to-end tests

The suite builds and runs the Wakana binary with a temporary configuration and an in-memory PGlite database. It exercises the API over HTTP through the real router, middleware, services, and database. It runs both application and River migrations before starting the API.

## Run locally

Use Go 1.23.9 or later and Node.js 20 or later on macOS or Linux. The tests need permission to open local loopback ports and a Unix socket. PGlite and the SMTP capture server start within the suite.

From the repository root, install the Node dependencies and run the suite.

```sh
npm ci --prefix testing/e2e
go test -tags=e2e -count=1 -v ./testing/e2e
```

Run only the OTP tests with the same setup.

```sh
go test -tags=e2e -count=1 -v ./testing/e2e -run '^TestOTPLogin$'
```

The test runner chooses temporary paths and dynamic ports, cleans up its processes, and prints server logs when a test fails. The test database connection uses pgx's `exec` mode to avoid named prepared-statement collisions when PGlite multiplexes connections over a single session.

## Coverage

- `TestPGliteStartup` checks database health, password signup and login, and completion of River’s startup weekly-report job.
- `TestOTPLogin` checks `POST /api/v1/auth/otp/create` and `POST /api/v1/auth/otp/verify`. It reads the six-digit code from the actual email captured over loopback SMTP.
- The OTP scenarios cover request validation, email normalization, new and existing accounts, S256 and plain PKCE, duplicate active requests, incorrect codes and verifiers, email binding, expiration and replacement, replay, and SMTP rejection.
- The suite calls `GET /api/v1/auth/me` to verify that the JWT and auth cookie each authenticate the expected account. It also checks that the endpoint rejects an anonymous request.
- The expiration test moves the stored deadline into the past to exercise expiry without waiting for the three-minute OTP lifetime. It still creates and verifies the codes through HTTP.

Run `make e2e-test` or `make e2e-coverage` from the repository root to run the suite and refresh the coverage reports. Open `coverage/api-e2e.html` for per-file results and highlighted source, or `coverage/api-e2e-summary.html` for the summary. The raw profile is written to `coverage/api-e2e.out`. The [API E2E workflow](../../.github/workflows/api-e2e.yml) runs the suite on pushes and uploads the coverage report.
