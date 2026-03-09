package handler

import (
	"encoding/json"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/valyala/fasthttp"
	"github.com/valyala/fasthttp/fasthttpadaptor"

	"github.com/888zxc/microfast/pkg/version"
)

// Prometheus metrics.
var (
	reqTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"path", "method"},
	)
	reqDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Histogram of HTTP request latencies.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"path"},
	)
)

func init() {
	prometheus.MustRegister(reqTotal, reqDuration)
}

var metricsHandler = fasthttpadaptor.NewFastHTTPHandler(promhttp.Handler())

// knownPaths lists every registered route.  Unknown paths are recorded as
// "unknown" in Prometheus labels to prevent cardinality explosion.
var knownPaths = map[string]string{
	"/":         "/",
	"/healthz":  "/healthz",
	"/version":  "/version",
	"/api/echo": "/api/echo",
	"/metrics":  "/metrics",
}

func normalizePath(raw string) string {
	if v, ok := knownPaths[raw]; ok {
		return v
	}
	return "unknown"
}

type echoResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Echo    string `json:"echo"`
}

// writeJSON encodes v as JSON and writes it to ctx, returning 500 on failure.
func writeJSON(ctx *fasthttp.RequestCtx, code int, v interface{}) {
	body, err := json.Marshal(v)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetContentType("text/plain; charset=utf-8")
		ctx.SetBodyString("internal server error: json encode failed")
		return
	}
	ctx.SetStatusCode(code)
	ctx.SetContentType("application/json; charset=utf-8")
	ctx.SetBody(body)
}

// MainHandler dispatches incoming requests to the appropriate route.
// Request logging is handled by the Logging middleware.
func MainHandler(ctx *fasthttp.RequestCtx) {
	start := time.Now()
	p := string(ctx.Path())
	m := string(ctx.Method())

	switch p {
	case "/":
		ctx.SetStatusCode(fasthttp.StatusOK)
		ctx.SetContentType("text/plain; charset=utf-8")
		ctx.SetBodyString("Welcome to microfast!")

	case "/healthz":
		ctx.SetStatusCode(fasthttp.StatusOK)
		ctx.SetContentType("text/plain; charset=utf-8")
		ctx.SetBodyString("OK")

	case "/version":
		writeJSON(ctx, fasthttp.StatusOK, map[string]string{
			"version":    version.Version,
			"build_time": version.BuildTime,
		})

	case "/api/echo":
		msg := string(ctx.QueryArgs().Peek("msg"))
		if msg == "" {
			writeJSON(ctx, fasthttp.StatusBadRequest, map[string]interface{}{
				"code":    400,
				"message": "missing required query param: msg",
			})
			break
		}
		writeJSON(ctx, fasthttp.StatusOK, echoResponse{
			Code: 0, Message: "pong!", Echo: msg,
		})

	case "/metrics":
		metricsHandler(ctx)

	default:
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetContentType("text/plain; charset=utf-8")
		ctx.SetBodyString("not found")
	}

	elapsed := time.Since(start)
	label := normalizePath(p)
	reqTotal.WithLabelValues(label, m).Inc()
	reqDuration.WithLabelValues(label).Observe(elapsed.Seconds())
}
