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

Deployed to a VPS via [Dokploy](https://dokploy.com/), built from the `Dockerfile`. Lyrics and the privacy policy are compiled into the binary, so changes to them need a deploy too.

First-time setup, on a VPS with [Dokploy installed](https://docs.dokploy.com/docs/core/installation):

1.  At your DNS provider, add an `A` record pointing the API's domain to the VPS's IP address.
2.  In Dokploy, create a project and add an application to it.
3.  Choose GitHub as the provider, then select this repository and the `main` branch.
4.  Set the build type to `Dockerfile`, with `Dockerfile` as the Dockerfile path and `.` as the Docker context path.
5.  In the **Environment** tab, add the variables below.
6.  Click **Deploy**, and wait for `starting server` to appear in the application's logs.
7.  In the **Domains** section, create a domain with the API's host, path `/` and container port `8080`. Turn on HTTPS and select the Let's Encrypt certificate.

Environment variables:

-   `API_KEY=<api-key>` (required): the server exits at startup without it. It must match the key the mobile app sends
-   `MODE=prod`
-   `PORT`: `8080` by default. If you change it, change the domain's container port to match
-   `LOG_LEVEL`: `debug` or `info` (default). `warn` and `error` also drop the page views, which are recorded nowhere else
-   `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_HEADERS`, `OTEL_EXPORTER_OTLP_PROTOCOL`: optional, see `.env.example`. Check that `privacy-policy.md` covers what is exported before setting these

Check the deployment:

```
$ curl https://<domain>/
$ curl -H 'x-token: <api-key>' https://<domain>/songs/version
```

With the GitHub provider, Dokploy deploys again on every push to the selected branch while auto deploy is on. Otherwise, click **Deploy**. Redeploy after changing environment variables as well.
