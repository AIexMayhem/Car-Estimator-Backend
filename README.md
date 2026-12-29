# Car Estimator Backend

[![Verify and deliver](https://github.com/AIexMayhem/Car-Estimator-Backend/actions/workflows/ci.yml/badge.svg)](https://github.com/AIexMayhem/Car-Estimator-Backend/actions/workflows/ci.yml)

An HTTP API for estimating used car prices, browsing listings and managing favorites. Three Go services and a Python inference service share versioned gRPC contracts. [Related standalone web app](https://github.com/AIexMayhem/Car-Estimator) · [OpenAPI](docs/openapi.yaml) · [Operations](docs/operations.md)

```mermaid
flowchart LR
   Client -->|HTTP :4242| Gateway
   Gateway -->|gRPC| Auth[Accounts]
   Gateway -->|gRPC| Feed[Listings]
   Gateway -->|gRPC| Price[Price estimator]
   Auth --> Users[(PostgreSQL)]
   Auth --> Sessions[(Redis)]
   Feed --> Cars[(PostgreSQL)]
   Price --> Data[Linear coefficients + CSV]
```

## Run locally

Install Docker with Compose v2 or newer, Make, OpenSSL and Python 3.12. Start from the repository root.

```sh
make init      # creates a private .env once
make up        # builds images, applies migrations and waits for readiness
curl -fsS http://127.0.0.1:4242/readyz
make smoke     # creates and removes two temporary accounts on this stack
make down      # preserves volumes
```

The gateway binds to loopback. Keep the environment file with the volumes. Regenerating passwords does not update initialized databases. Set BASE_URL for test scripts if you change GATEWAY_HTTP_PORT.

## Estimate a price

```sh
curl -fsS http://127.0.0.1:4242/prediction \
  -H 'Content-Type: application/json' \
  -d '{"make":"Toyota","model":"Camry","year":2015,"hp":180,"body":"Sedan","yearSell":2022,"odometer":85000,"color":"Black"}'
```

This fixture returns a price of **4724** in the original model's units, a sales count, photo URLs and a base64 PNG. The included historical model has no documented currency, training methodology or held-out accuracy. Use the result for demonstration only. Unsupported categories return HTTP 400. A nonpositive estimate returns HTTP 422. See the [reproducible model audit](docs/model.md). The chart varies the sale year while keeping the other features fixed.

## Verify changes

Go 1.26 and Python 3.12 match CI. Run the following in a fresh checkout after `make init`.

```sh
python3 -m venv .venv
. .venv/bin/activate
python -m pip install -r car_estimator_prediction_price/requirements.txt
make check
docker compose -f docker-compose.yml -f compose.ci.yml up --build --wait
TEST_APP_ADDR=127.0.0.1:14444 make integration
make smoke
python3 scripts/load.py
docker compose -f docker-compose.yml -f compose.ci.yml down
```

The integration override exposes the auth gRPC port on loopback only. Use disposable data. The load script sends 120 local feed reads with six workers. It checks for failures and reports latency. It does not establish a production capacity limit.

## Delivery

[GitHub Actions](.github/workflows/ci.yml) runs module verification, vet, race tests, Python tests, Linux image builds, the real PostgreSQL and Redis stack, gRPC integration, HTTP smoke and concurrent reads. A successful release tag such as `v1.2.3` also publishes the four tested images to GHCR. Deployment to an environment is a separate operator action.

See [migration and release notes](docs/operations.md) before upgrading an existing deployment.
