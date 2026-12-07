# PleinMalin

**Le plein qui vaut le détour.** A French web app that finds the fuel station
worth driving to — not simply the cheapest one nearby, but the one with the
lowest total cost once the detour is taken into account.

It is inspired by [GasMeUp](https://gasmeup.app) and is **not affiliated with
it**. The station catalog comes from the French government's open data.

- **Frontend:** Vue 3, TypeScript, Vite, Leaflet
- **Backend:** Go (`net/http`, `pgx`)
- **Storage:** PostgreSQL for the public station catalog
- **User data:** vehicle settings and fill-up history stay in the browser
  (`localStorage`); no accounts, cookies or tracking

## Features

- Geolocation or French address search (Base Adresse Nationale)
- Six fuels: Gazole, SP95, SP98, E10, E85, GPLc
- Nearby search with a 1–50 km radius
- Total-cost ranking that includes detour fuel, tank size, consumption,
  round-trip option and a configurable road-distance factor
- Best-pick card, sorted list and interactive map
- Savings estimate versus the average and the most expensive station
- Settings and fill-up history stored locally, with estimated savings tracking
- Automatic catalog synchronization every 15 minutes
- Responsive French UI, accessibility-minded markup, HTTP security headers

## How the ranking works

For every station selling the selected fuel:

```text
roadDistanceKm   = straightLineDistanceKm × roadFactor        (roadFactor ≥ 1)
detourFuelLiters = roadDistanceKm × trips × consumption / 100
totalCost        = (tankLiters + detourFuelLiters) × pricePerLiter
```

`trips` is `2` when “aller-retour” is enabled, otherwise `1`. Stations are sorted
by `totalCost`, then by distance. This is an estimate: there is no routing
engine, so the road factor approximates real driving distance.

The UI requests up to 500 nearby candidates (the API maximum) and ranks them in
the browser. The map shows the 50 best to stay readable; the list contains every
candidate returned.

## Quick start with Docker Compose

```bash
docker compose up --build
```

Open <http://localhost:8080>. The first start downloads the full open-data
export (around 20 MB) and ingests it into PostgreSQL; this takes a few seconds.
Later starts refresh the catalog every 15 minutes.

## Kubernetes with Skaffold

The Kubernetes manifests live in `deploy/k8s/` and are rendered with Kustomize.
`base/` holds the namespace, the PostgreSQL StatefulSet (1 GiB PVC) and the
PleinMalin Deployment + Service; `overlays/local/` is the default overlay used
by Skaffold. `skaffold.yaml` builds the root `Dockerfile`, renders the overlay
and deploys into the `pleinmalin` namespace.

`skaffold dev` activates the `dev` profile: it builds `Dockerfile.dev`, syncs
Go and Vue sources into the pod, and lets `air` recompile the server while Vite
rebuilds the SPA on every change. `skaffold run` builds the production image
from `Dockerfile` and deploys it. Changes to `go.mod`/`go.sum` or
`web/package.json`/`web/package-lock.json` still require a `skaffold dev`
reload.

Requirements: a Kubernetes cluster, `kubectl`, `skaffold`, and Docker.

Local clusters (kind, minikube, Docker Desktop) need no registry — Skaffold
loads the image straight into the cluster:

```bash
skaffold dev       # or: make skaffold-dev
skaffold run       # one-shot build + deploy
skaffold delete    # remove the deployment
```

Remote clusters must pull the image from a registry, so pass your registry
prefix with `--default-repo`:

```bash
skaffold dev --default-repo=registry.example.com/my-project
skaffold run --default-repo=registry.example.com/my-project
# equivalent:
make skaffold-dev SKAFFOLD_ARGS=--default-repo=registry.example.com/my-project
```

CI publishes the image to GHCR as `ghcr.io/<github-owner>/pleinmalin` on pushes
to the default branch and on tags (PRs only build it). To deploy that image
without Skaffold, edit the owner and tag in
`deploy/k8s/overlays/ghcr/kustomization.yaml`, then:

```bash
kubectl apply -k deploy/k8s/overlays/ghcr   # or: make k8s-deploy-ghcr
```

Notes:

- The default database credentials (`pleinmalin`/`pleinmalin`) are for local
  development. On a shared cluster, replace the `pleinmalin-db` Secret in
  `deploy/k8s/base/postgres.yaml` with a real secret and update `DATABASE_URL`.
- Data is stored on a `1Gi` PVC using the cluster's default StorageClass; set
  `storageClassName` in `deploy/k8s/base/postgres.yaml` if needed.
- The namespace name is fixed, so port-forwarding works with the committed
  config. Use `kubectl -n pleinmalin ...` for inspection.
- External access is optional: copy and edit `deploy/k8s/ingress.example.yaml`,
  or add a Gateway API `HTTPRoute` pointing at the `pleinmalin` Service.
- Without Skaffold, use `kubectl apply -k deploy/k8s/overlays/ghcr`
  (`make k8s-deploy-ghcr`) so the Deployment uses the published image; the
  `local` overlay keeps the `pleinmalin` placeholder that Skaffold rewrites.

## Local development

Requirements: Go 1.25+, Node.js 22.12+ (see `.nvmrc`) and PostgreSQL 16+.

```bash
cp .env.example .env
# edit DATABASE_URL if needed

# Terminal 1 — API on :8080
make dev-api

# Terminal 2 — Vite on :5173
make dev-web
```

The Vite dev server proxies `/api` to `http://localhost:8080` (see
`web/vite.config.ts`). Build everything with:

```bash
make build
```

Then run the binary; it serves both the API and `web/dist`:

```bash
make run
```

### Tests

```bash
make test        # Go tests + Vitest
make check       # gofmt check, go vet, type check, tests
```

The store integration test runs only when `TEST_DATABASE_URL` points to a
disposable PostgreSQL database:

```bash
TEST_DATABASE_URL='postgres://user:pass@localhost:5432/gasmeup_test?sslmode=disable' \
  go test ./internal/station -run TestStoreIntegration -v
```

It truncates the target database, so never point it at production.

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `DATABASE_URL` | — (required) | PostgreSQL connection string |
| `ADDR` | `:8080` | HTTP listen address |
| `WEB_DIR` | `web/dist` | Directory containing the built SPA |
| `SOURCE_URL` | DGCCRF Opendatasoft export | Override the data source |
| `SYNC_ON_START` | `true` | Synchronize immediately at startup |
| `SYNC_INTERVAL` | `15m` | Synchronization interval |
| `SYNC_BATCH_SIZE` | `400` | Stations per database batch (1–5000) |
| `REQUEST_TIMEOUT` | `20s` | Per-request timeout |
| `SHUTDOWN_TIMEOUT` | `15s` | Graceful shutdown budget |
| `ALLOWED_ORIGINS` | `http://localhost:5173` | Comma-separated CORS origins |

## API

All responses are JSON. Errors use:

```json
{"error": {"code": "invalid_lat", "message": "..."}}
```

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/healthz` | Liveness |
| `GET` | `/readyz` | Readiness (checks PostgreSQL) |
| `GET` | `/api/v1/fuels` | Supported fuels |
| `GET` | `/api/v1/meta` | Station count, last sync and source attribution |
| `GET` | `/api/v1/stations` | Nearby stations |
| `GET` | `/api/v1/stations/{id}` | One station with all prices |

Search parameters:

- `lat`, `lon` — required
- `fuel` — `gazole` (default), `sp95`, `sp98`, `e10`, `e85`, `gplc`
- `radius` — km, 1–50 (default 15)
- `limit` — 1–500 (default 120)

Example:

```bash
curl 'http://localhost:8080/api/v1/stations?lat=48.8566&lon=2.3522&radius=5&fuel=gazole&limit=5'
```

A search result includes `distance_km` and the selected fuel `price`; a
station detail includes every available `prices` entry and opening hours.

## Data synchronization

`internal/station/sync.go` performs a full refresh:

1. Download and parse the Opendatasoft export.
2. Insert/update stations and their prices in batches.
3. Mark this run, then prune stations absent from the new export.

Safety guard: if the source unexpectedly returns zero stations, or less than
70% of the current catalog when the catalog has at least 100 stations, the sync
is refused and the existing data is kept. Runs are recorded in `sync_runs` and
surfaced through `/api/v1/meta`.

## Architecture

```text
web/ (Vue 3 + Vite + Leaflet)
  └── /api/v1/*  ──>  cmd/server (Go)
                         ├── internal/httpapi   handlers, SPA, middleware
                         ├── internal/station   domain, SQL store, syncer
                         ├── internal/opendata  Opendatasoft client
                         ├── internal/db        pool + embedded migrations
                         └── PostgreSQL 16
```

The server embeds SQL migrations and applies them with an advisory lock on
startup, so several instances can start safely. The SPA is served with a
catch-all route; unknown `/api/*` paths return a JSON 404 instead of the HTML
shell.

## Privacy

- The server stores only public station data.
- No user accounts, cookies, analytics or ads.
- Vehicle settings and fill-up history never leave the browser.
- Address search calls the public Base Adresse Nationale API directly from
  the browser. The Content Security Policy allows only that origin and
  OpenStreetMap tiles.

## Attribution and license

Fuel price data: **Prix des carburants — DGCCRF**, published on
[prix-carburants.gouv.fr](https://www.prix-carburants.gouv.fr/rubrique/opendata/)
under the [Licence Ouverte 2.0](https://www.etalab.gouv.fr/licence-ouverte-open-licence/).
Address search: Base Adresse Nationale. Map tiles: © OpenStreetMap
contributors.

The application code is released under the MIT License (see `LICENSE`).

## Disclaimer

Fuel prices and distances are indicative. The ranking is an estimate, not a
routing or legal reference. Always check the price at the pump.
