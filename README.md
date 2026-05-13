# smellycampus

Storrs Odor Watch — a small Go web app that fetches BUFKIT GFS soundings from
Penn State and computes the Horse Barn Index (HBI) to forecast when the UConn
dairy/horse barns are likely to be smelled on campus.

Served in production at <https://smellycamp.us>.

## Requirements

- Go 1.22+
- Docker (for building/deploying production images)
- [Kamal](https://kamal-deploy.org/) (for deploying)

## Development

Run the server locally:

```sh
go run ./cmd/smellycampus
```

The server listens on `:4567` by default. Override with `PORT`:

```sh
PORT=8080 go run ./cmd/smellycampus
```

Then open <http://localhost:4567>.

### Routes

- `GET /` — HTML forecast page
- `GET /api/smell` — JSON forecast
- `GET /up` — health check
- `/styles/`, `/scripts/`, `/images/` — static assets (embedded)

### Layout

- [cmd/smellycampus/](cmd/smellycampus/) — `main` entrypoint
- [internal/server/](internal/server/) — HTTP handlers and template helpers
- [internal/hbi/](internal/hbi/) — BUFKIT fetch + HBI computation
- [web/](web/) — embedded templates and static assets

BUFKIT data is cached in-process for 6 hours per site.

## Building

Build a local binary:

```sh
go build -o bin/smellycampus ./cmd/smellycampus
```

Build the production Docker image:

```sh
docker build -t smellycampus .
docker run --rm -p 4567:4567 smellycampus
```

The image is a `distroless` static binary running as `nonroot`.

## Deployment

Deploys are managed by Kamal — see [config/deploy.yml](config/deploy.yml).

```sh
kamal deploy
```

This builds remotely on `kamal.schrockwell.com` (amd64), pushes to the local
registry, and rolls out to `smellycamp.us`. Kamal's proxy handles TLS and
forwards to the container on port 4567.

Useful commands:

```sh
kamal app logs -f      # tail logs
kamal app details      # container status
kamal redeploy         # redeploy without rebuilding
kamal rollback <ver>   # roll back to a prior release
```
