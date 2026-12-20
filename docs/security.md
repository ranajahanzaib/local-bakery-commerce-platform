# Security

Session tokens are random, hashed in PostgreSQL, and stored in HttpOnly SameSite cookies. Non-demo cookies require HTTPS. Routes enforce bakery ownership or staff membership. SQL parameters are bound. State-changing browser requests check origin, and sensitive endpoints have an in-process rate limit. Configure trusted ingress rate limiting for distributed deployments. Stripe webhooks validate raw-body signatures. Uploaded images are decoded and re-encoded with size limits.
