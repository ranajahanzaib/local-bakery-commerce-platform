# Testing

Run go test ./... from services/api and pnpm --dir apps/web build from the root. Set TEST_DATABASE_URL to a disposable PostgreSQL database to run the 120-request concurrency test.

For browser checks, start the local demo environment and install the Playwright browsers.

```sh
pnpm --dir apps/web exec playwright install chromium webkit
pnpm --dir apps/web test:e2e
```

Set `E2E_BASE_URL` to test another local deployment. The preorder test creates fictional records and runs once per test invocation. Run `go test -tags testcontainers ./...` from `services/api` to exercise the Docker-backed test setup.
