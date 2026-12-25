package main

import (
	"net/http"
	"strings"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// traceHTTP creates one span per request. It skips health checks and CORS
// preflights, which are noise, and WebSockets, whose span would stay open for as
// long as the page does.
func traceHTTP(next http.Handler) http.Handler {
	return otelhttp.NewHandler(next, "http",
		otelhttp.WithFilter(func(r *http.Request) bool {
			return r.URL.Path != "/health" &&
				r.Method != http.MethodOptions &&
				!strings.HasPrefix(r.URL.Path, "/ws/")
		}),
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
			return r.Method + " " + r.URL.Path
		}),
	)
}
