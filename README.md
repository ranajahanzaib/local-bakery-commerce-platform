# PorchLoaf

PorchLoaf is a multi-tenant marketplace and workspace for home bakeries. Bakers publish scheduled, capacity-limited preorder drops, plan production from confirmed orders, and manage pickup fulfillment. The initial regulatory tools cover a narrow Texas cottage-food workflow.

![PorchLoaf marketplace showing upcoming bakery drops](docs/screenshots/overview.png)

## Showcase

The local demo uses fictional bakeries and simulated payments.

| Marketplace search                                                                            | Bakery storefront                                                                         |
| --------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| [![Filtered marketplace](docs/screenshots/marketplace.png)](docs/screenshots/marketplace.png) | [![Preorder and waitlist form](docs/screenshots/bakery.png)](docs/screenshots/bakery.png) |

The marketplace supports product filtering, and storefronts show ingredients, allergens, pickup windows and preorder controls.

## Features

- Marketplace discovery, bakery profiles, customer accounts and saved bakeries
- Product recipes, allergen declarations, batch scaling and printable labels
- Scheduled drops, pickup windows, capacity reservations and waitlists
- Baker and staff workspaces, order management and reporting
- Stripe Connect checkout, notifications and administrative rule management

## Local development

Install Docker with Compose, then run from the repository root.

```sh
docker compose up --build
```

Open [PorchLoaf](http://localhost:3000). The local mail inbox is available at [Mailpit](http://localhost:8025).

The local environment contains fictional bakeries and public demonstration accounts. Use the password `porchloaf-demo` with one of these addresses.

| Workspace     | Email                     |
| ------------- | ------------------------- |
| Baker         | `baker@porchloaf.test`    |
| Staff         | `staff@porchloaf.test`    |
| Customer      | `customer@porchloaf.test` |
| Administrator | `admin@porchloaf.test`    |

Demo payments do not move money. Keep demo environments private and use a separate database for live deployments.

For native development, install the web dependencies with `pnpm install --frozen-lockfile`. Start the Go API from `services/api` with `DATABASE_URL` and `DEMO_MODE=true` set, then run `pnpm --dir apps/web dev` from the root. Set `API_URL` if the API is not on port 8080.

## Verification

```sh
pnpm --dir apps/web test
pnpm --dir apps/web build
cd services/api
go test ./...
```

Set `TEST_DATABASE_URL` to a disposable PostgreSQL database for integration and concurrency tests. See [testing](docs/testing.md) for browser and Testcontainers checks.

## Architecture

A Next.js web application calls a Go REST API backed by PostgreSQL. Background jobs handle waitlist offers, notifications and refunds. See the [architecture guide](docs/architecture.md) for details.

## Operations

See [deployment](docs/deployment.md), [architecture](docs/architecture.md), [stack alignment](docs/stack.md), and [Texas rule sources](docs/texas-rule-sources.md).

Live payments, storage and email require configured services and independent verification. Regulatory assessments and labels require qualified review before use in food sales.

## Community

See [contributing](CONTRIBUTING.md), the [code of conduct](CODE_OF_CONDUCT.md), and the [security policy](SECURITY.md). PorchLoaf is distributed under the [MIT license](LICENSE).

## License & Custom Work

[![Hire me](https://img.shields.io/badge/Open%20to%20work-work%40withrana.com-brightgreen)](mailto:work@withrana.com) [![LinkedIn](https://img.shields.io/badge/LinkedIn-workwithrana-0A66C2?style=flat&logo=linkedin&logoColor=white)](https://www.linkedin.com/in/workwithrana)
[![Upwork](https://img.shields.io/badge/Upwork-Hire%20Me-14A800?style=flat&logo=upwork&logoColor=white)](https://www.upwork.com/freelancers/~01bbcf6edb91a8df5f)
[![Contra](https://img.shields.io/badge/Contra-Hire%20Me-000000?style=flat)](https://contra.com/ranajahanzaib/)

**License:** MIT, see [LICENSE](LICENSE). Free for personal, academic, and commercial use.

**Author:** Rana Jahanzaib

**Need this built for your stack?** Email me what you’re working on: work@withrana.com
