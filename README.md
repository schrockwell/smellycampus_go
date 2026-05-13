# Storrs Odor Watch

This project stinks. See the live site at [smellycamp.us](https://smellycamp.us/).

A Go port of the original Ruby/Sinatra [smellycampus](https://github.com/schrockwell/smellycampus) project.

## Setup

Prerequisites:

- [Go 1.22+](https://go.dev/)

From the site root:

```sh
go mod download
```

## Running

For development:

```sh
go run ./cmd/smellycampus
```

For production:

```sh
go build -o bin/smellycampus ./cmd/smellycampus
./bin/smellycampus
```

The server listens on `:4567` by default. Override with the `PORT` env var.
Then visit [http://localhost:4567/](http://localhost:4567/).

## API

`GET /api/smell` returns the current Horse Barn Index forecast as JSON:

```json
{
  "today": {
    "hbi": 3,
    "description": "moderate",
    "date": "Today",
    "time": "2026-02-03T18:00:00Z",
    "bg_class": "bg-gray-4",
    "text_class": "",
    "components": { "cinh": 0.5, "wind": 1.2, "temp": 0.8, "humidity": 0.5, "total": 3.0 }
  },
  "forecasts": [...]
}
```

`GET /up` returns `ok` — used by the Kamal proxy for health checks.

## Deploying

Deploys are managed by [Kamal](https://kamal-deploy.org/) — see
[config/deploy.yml](config/deploy.yml). Builds happen remotely on the configured
builder host (amd64), so a local Docker daemon is not required.

```sh
kamal deploy
```

The container image is built from the [Dockerfile](Dockerfile) as a static Go
binary on `gcr.io/distroless/static-debian12:nonroot` — around 9 MB.

## How It Works

1. The `hbi` package pulls down BUFKIT GFS sounding data from
   [Penn State](http://www.meteo.psu.edu/bufkit/) into memory (cached for
   6 hours per site).
2. It uses a totally non-scientific heuristic to combine the model data (wind
   speeds and directions, temperature at different heights of the atmosphere,
   humidity, etc.) into a single, stinky parameter — the HBI.
3. The Go [html/template](https://pkg.go.dev/html/template) page is evaluated
   and rendered.

## Layout

- [cmd/smellycampus/](cmd/smellycampus/) — `main` entrypoint
- [internal/server/](internal/server/) — HTTP handlers, middleware, template helpers
- [internal/hbi/](internal/hbi/) — BUFKIT fetch + HBI computation
- [web/](web/) — embedded templates and static assets

## Future Improvements

- [ ] Support customizable forecast location via query parameters.

## More Info

- See the site — [smellycamp.us](https://smellycamp.us/)
- Author — [Rockwell Schrock](http://rockwellschrock.com/)
