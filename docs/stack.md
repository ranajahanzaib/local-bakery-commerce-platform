# Stack alignment

Next.js, React and TypeScript use Tailwind, shadcn/ui, Motion, Recharts and Leaflet. The Go modular backend uses PostgreSQL, pgx transactions and sqlc-generated account queries. Authentication uses bcrypt and hashed sessions. Stripe Connect, AWS S3 SDK, Resend, SMTP/Mailpit and server-side PDF generation are integrated behind configuration.

Vitest covers frontend utilities, Playwright covers browser navigation and a preorder workflow, and Go tests cover domain logic, webhook reconciliation and PostgreSQL concurrency. Testcontainers is available with `go test -tags testcontainers ./...` when Docker is running.

Generate API types with `pnpm --dir apps/web generate:api`. Generate SQL access code with sqlc v1.31.1 from services/api. Generated files and lockfiles are included in the repository. External services require configured credentials and independent verification.
