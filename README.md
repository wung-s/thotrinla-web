### Thotrinla Web Information

#### Set Up

```
$ cp .env.example .env
// set relevant values in .env
```

#### Run

```
$ go run .
```

#### Logs and traces

Logs are written to stdout as JSON. When `OTEL_EXPORTER_OTLP_ENDPOINT` is set, logs and request traces are also exported over OTLP, for example to Grafana Cloud. Responses then carry the trace id in `X-Trace-ID`.

#### Deployment

Deployed to a VPS via [Dokploy](https://dokploy.com/), built from the `Dockerfile`. The container listens on port 8080 unless `PORT` is set.

Environment variables to set in Dokploy:

-   `API_KEY=<api-key>` (required)
-   `MODE=prod`
-   `LOG_LEVEL`: `debug`, `info` (default), `warn` or `error`
-   `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_HEADERS`, `OTEL_EXPORTER_OTLP_PROTOCOL`: see `.env.example`
