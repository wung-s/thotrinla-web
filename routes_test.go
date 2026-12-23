package main

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

const testAPIKey = "test-api-key"

// testServer is a router with its logs and spans captured
type testServer struct {
	handler http.Handler
	logs    *bytes.Buffer
	spans   *tracetest.SpanRecorder
}

func newTestServer() testServer {
	logs := &bytes.Buffer{}
	spans := tracetest.NewSpanRecorder()
	return testServer{
		handler: newRouter(routerDeps{
			serviceName:    "thotrinla_test",
			apiKey:         testAPIKey,
			logger:         slog.New(slog.NewJSONHandler(logs, nil)),
			tracerProvider: trace.NewTracerProvider(trace.WithSpanProcessor(spans)),
			propagator:     propagation.TraceContext{},
		}),
		logs:  logs,
		spans: spans,
	}
}

func (s testServer) do(method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = "203.0.113.7:4711"
	req.Header.Set("X-Forwarded-For", "198.51.100.9")
	if token != "" {
		req.Header.Set("x-token", token)
	}
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	return rec
}

func Test_newRouter_statuses(t *testing.T) {
	t.Parallel()

	const device = `{"deviceName":"Rin's Pixel","deviceManufacturer":"Google","deviceModelName":"Pixel 8"}`
	testTable := map[string]struct {
		method, path, token, body string
		want                      int
	}{
		"root is public":         {http.MethodGet, "/", "", "", http.StatusOK},
		"privacy is public":      {http.MethodGet, "/privacy", "", "", http.StatusOK},
		"song without token":     {http.MethodGet, "/songs/1", "", "", http.StatusUnauthorized},
		"song with wrong token":  {http.MethodGet, "/songs/1", "nope", "", http.StatusUnauthorized},
		"song":                   {http.MethodGet, "/songs/1", testAPIKey, "", http.StatusOK},
		"missing song":           {http.MethodGet, "/songs/9999", testAPIKey, "", http.StatusNotFound},
		"song id not a number":   {http.MethodGet, "/songs/abc", testAPIKey, "", http.StatusBadRequest},
		"all songs":              {http.MethodGet, "/songs", testAPIKey, "", http.StatusOK},
		"version":                {http.MethodGet, "/songs/version", testAPIKey, "", http.StatusOK},
		"add favourite":          {http.MethodPost, "/songs/1/favourites", testAPIKey, "", http.StatusOK},
		"remove favourite":       {http.MethodDelete, "/songs/1/favourites", testAPIKey, "", http.StatusOK},
		"song view":              {http.MethodPost, "/views/songs/1", testAPIKey, device, http.StatusOK},
		"theme view":             {http.MethodPost, "/views/theme", testAPIKey, device, http.StatusOK},
		"favourites view":        {http.MethodPost, "/views/favourites", testAPIKey, "{}", http.StatusOK},
		"about view":             {http.MethodPost, "/views/about", testAPIKey, "{}", http.StatusOK},
		"view with invalid body": {http.MethodPost, "/views/about", testAPIKey, "", http.StatusInternalServerError},
	}

	for name, tc := range testTable {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rec := newTestServer().do(tc.method, tc.path, tc.token, tc.body)
			NewWithT(t).Expect(rec.Code).To(Equal(tc.want))
		})
	}
}

func Test_newRouter_telemetry(t *testing.T) {
	t.Parallel()

	t.Run("a request is traced by its route and answers with the trace id", func(t *testing.T) {
		t.Parallel()
		g := NewWithT(t)
		srv := newTestServer()

		rec := srv.do(http.MethodGet, "/songs/1", testAPIKey, "")

		g.Expect(srv.spans.Ended()).To(HaveLen(1))
		span := srv.spans.Ended()[0]
		g.Expect(span.Name()).To(ContainSubstring("/songs/{id}"))
		g.Expect(rec.Header().Get(responseHeaderTraceID)).To(Equal(span.SpanContext().TraceID().String()))
	})

	t.Run("a view logs its device but nothing that identifies the person", func(t *testing.T) {
		t.Parallel()
		g := NewWithT(t)
		srv := newTestServer()

		srv.do(http.MethodPost, "/views/songs/12", testAPIKey,
			`{"deviceName":"Rin's Pixel","deviceManufacturer":"Google","deviceModelName":"Pixel 8"}`)

		logs := srv.logs.String()
		g.Expect(logs).To(ContainSubstring(`"view":"song"`))
		g.Expect(logs).To(ContainSubstring(`"song.id":"12"`))
		g.Expect(logs).To(ContainSubstring("Pixel 8"))
		g.Expect(logs).To(ContainSubstring(`"http.response.status_code":200`))

		telemetry := logs
		for _, v := range srv.spans.Ended() {
			for _, attr := range v.Attributes() {
				telemetry += " " + attr.Value.Emit()
			}
		}
		g.Expect(telemetry).NotTo(ContainSubstring("Rin"))
		g.Expect(telemetry).NotTo(ContainSubstring("203.0.113.7"))
		g.Expect(telemetry).NotTo(ContainSubstring("198.51.100.9"))
	})

	t.Run("a failed request never logs the api key", func(t *testing.T) {
		t.Parallel()
		g := NewWithT(t)
		srv := newTestServer()

		srv.do(http.MethodGet, "/songs/abc", testAPIKey, "")
		srv.do(http.MethodPost, "/views/about", testAPIKey, "not json")

		g.Expect(srv.logs.String()).To(ContainSubstring(`"http.response.status_code":400`))
		g.Expect(srv.logs.String()).NotTo(ContainSubstring(testAPIKey))
	})
}
