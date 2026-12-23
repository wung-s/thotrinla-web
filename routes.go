package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v3"
	"github.com/riandyrn/otelchi"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"github.com/wung-s/thotrinla-web/internal/obs"
)

const (
	responseHeaderTraceID = "X-Trace-ID"

	// requestTimeout bounds how long a request may run before its context is cancelled
	requestTimeout = time.Minute
)

type routerDeps struct {
	serviceName    string
	apiKey         string
	logger         *slog.Logger
	tracerProvider trace.TracerProvider
	propagator     propagation.TextMapPropagator
}

func newRouter(deps routerDeps) *chi.Mux {
	r := chi.NewRouter()
	r.Use(dropClientIP)
	r.Use(middleware.RequestID)
	r.Use(otelchi.Middleware(
		deps.serviceName,
		otelchi.WithChiRoutes(r),
		otelchi.WithTracerProvider(deps.tracerProvider),
		otelchi.WithPropagators(deps.propagator),
		otelchi.WithTraceResponseHeaders(otelchi.TraceHeaderConfig{TraceIDHeader: responseHeaderTraceID}),
	))
	r.Use(httplog.RequestLogger(deps.logger, requestLogOptions()))
	r.Use(middleware.Timeout(requestTimeout))

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Thotrinla Web API"))
	})
	r.Get("/privacy", privacyPolicy)

	r.Route("/views", func(r chi.Router) {
		r.Use(Authenticate(deps.apiKey))
		r.Post("/songs/{songID}", trackView(deps.logger, "song"))
		r.Post("/theme", trackView(deps.logger, "theme"))
		r.Post("/favourites", trackView(deps.logger, "favourites"))
		r.Post("/about", trackView(deps.logger, "about"))
	})

	r.Route("/songs", func(r chi.Router) {
		r.Use(Authenticate(deps.apiKey))
		r.Post("/{songID}/favourites", acknowledge)
		r.Delete("/{songID}/favourites", acknowledge)
		r.Get("/version", songsVersion)
		r.Get("/{id}", findSong)
		r.Get("/", listSongs)
	})
	return r
}

func requestLogOptions() *httplog.Options {
	return &httplog.Options{
		// log attributes using the OTEL schema
		Schema: httplog.SchemaOTEL,

		// recovers from panics in handlers and middlewares, answering 500 unless a status was
		// already written. panics are always logged as errors
		RecoverPanics: true,

		// a client that disconnects mid-request is not a server error, and logging it buries the
		// errors that are
		Skip: func(req *http.Request, _ int) bool {
			return errors.Is(req.Context().Err(), context.Canceled)
		},

		// headers hold the api key and bodies hold device names, so neither is logged
		LogRequestHeaders:  []string{},
		LogResponseHeaders: []string{},
	}
}

// dropClientIP removes the caller's IP before anything can log or trace it. the privacy policy does
// not list IPs among what is collected, and telemetry leaves this server
func dropClientIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := r.Clone(r.Context())
		req.RemoteAddr = ""
		for _, v := range []string{"X-Forwarded-For", "X-Real-Ip", "True-Client-Ip", "Forwarded"} {
			req.Header.Del(v)
		}
		next.ServeHTTP(w, req)
	})
}

func Authenticate(key string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			tokenStr := r.Header.Get("x-token")
			if tokenStr == "" || tokenStr != key {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		}
		return http.HandlerFunc(fn)
	}
}

// failRequest records err in the logs and on the request's span, and answers 500
func failRequest(w http.ResponseWriter, r *http.Request, message string, err error) {
	slog.ErrorContext(r.Context(), message, obs.ErrorField(err))
	obs.RecordError(r.Context(), err, "")
	w.WriteHeader(http.StatusInternalServerError)
}

// acknowledge answers 200 and stores nothing
func acknowledge(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}
