# Deployment

Build the API using services/api/Dockerfile. Build the web image using apps/web/Dockerfile with the repository root as context and set its API_URL build argument to the reachable API address. Next.js rewrites are resolved at build time. Configure HTTPS at the ingress and keep PostgreSQL private.

Set DATABASE_URL, PUBLIC_URL and SMTP_ADDR or RESEND_API_KEY plus MAIL_FROM. Disable DEMO_MODE and use a separate database from the local demo. The API refuses to start in non-demo mode if demo accounts are present. Set STRIPE_SECRET_KEY, STRIPE_WEBHOOK_SECRET and MARKETPLACE_FEE_BPS for Connect. Configure the Stripe webhook endpoint at /api/v1/webhooks/stripe for checkout.session.completed, checkout.session.async_payment_succeeded and refund.updated. Verify connected-account eligibility, fees, refund behavior and webhook delivery in Stripe test mode before enabling live payments.

For object storage set S3_BUCKET, AWS_REGION and credentials using the standard AWS credential chain. S3_ENDPOINT optionally selects a path-style S3-compatible service. Restrict bucket permissions to the application.

Run migrations with go run ./cmd/manage migrate. Create an administrator with ADMIN_EMAIL and ADMIN_PASSWORD set for go run ./cmd/manage create-admin. This command does not promote existing users. Use a managed secret store, TLS, private networking, monitored backups and restore drills. Monitor failed notification and refund rows. Configure a trusted ingress rate limiter for multiple replicas.

The application includes preliminary regulatory checks and label layout validation. Review current Texas administrative rules and statutory requirements with a qualified reviewer before enabling sales. Verify all jurisdiction-specific evidence, disclosures, tax handling and privacy obligations.
