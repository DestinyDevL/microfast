package middleware

import (
	"testing"

	"github.com/valyala/fasthttp"

	"github.com/888zxc/microfast/internal/limiter"
	"github.com/888zxc/microfast/internal/logger"
)

func init() {
	logger.InitLogger()
}

// newCtx creates a minimal fasthttp.RequestCtx for testing.
func newCtx(method, path string) *fasthttp.RequestCtx {
	var ctx fasthttp.RequestCtx
	var req fasthttp.Request
	req.Header.SetMethod(method)
	req.SetRequestURI(path)
	ctx.Init(&req, nil, nil)
	return &ctx
}

// noopHandler is a handler that does nothing (used to test middleware pass-through).
func noopHandler(_ *fasthttp.RequestCtx) {}

// panicHandler is a handler that always panics (used to test Recovery middleware).
func panicHandler(_ *fasthttp.RequestCtx) {
	panic("test panic")
}

// --- SecureHeaders ---

func TestSecureHeaders_SetsHeaders(t *testing.T) {
	h := SecureHeaders()(noopHandler)
	ctx := newCtx("GET", "/")
	h(ctx)

	cases := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"X-XSS-Protection":       "1; mode=block",
	}
	for header, want := range cases {
		got := string(ctx.Response.Header.Peek(header))
		if got != want {
			t.Errorf("header %q: got %q, want %q", header, got, want)
		}
	}
}

// --- Recovery ---

func TestRecovery_CatchesPanic(t *testing.T) {
	h := Recovery()(panicHandler)
	ctx := newCtx("GET", "/")

	// Should not panic out of the middleware
	h(ctx)

	if ctx.Response.StatusCode() != fasthttp.StatusInternalServerError {
		t.Errorf("expected 500 after panic, got %d", ctx.Response.StatusCode())
	}
}

// --- Logging ---

func TestLogging_PassesThrough(t *testing.T) {
	called := false
	inner := func(_ *fasthttp.RequestCtx) { called = true }

	h := Logging()(inner)
	ctx := newCtx("GET", "/healthz")
	h(ctx)

	if !called {
		t.Error("Logging middleware did not call the next handler")
	}
}

// --- RateLimit ---

func TestRateLimit_AllowsUnderLimit(t *testing.T) {
	lim := limiter.NewLimiter(10)
	called := false
	handler := func(_ *fasthttp.RequestCtx) { called = true }

	h := RateLimit(lim)(handler)
	ctx := newCtx("GET", "/")
	h(ctx)

	if !called {
		t.Error("handler should be called when under the rate limit")
	}
}

func TestRateLimit_BlocksOverLimit(t *testing.T) {
	lim := limiter.NewLimiter(0)
	called := false
	handler := func(_ *fasthttp.RequestCtx) { called = true }

	h := RateLimit(lim)(handler)
	ctx := newCtx("GET", "/")
	h(ctx)

	if called {
		t.Error("handler should NOT be called when over the rate limit")
	}
	if ctx.Response.StatusCode() != fasthttp.StatusTooManyRequests {
		t.Errorf("expected 429, got %d", ctx.Response.StatusCode())
	}
}

// --- Chain ---

func TestChain_AppliesMiddlewaresInOrder(t *testing.T) {
	lim := limiter.NewLimiter(1000)
	called := false
	handler := func(_ *fasthttp.RequestCtx) { called = true }

	chained := Chain(
		Recovery(),
		Logging(),
		RateLimit(lim),
		SecureHeaders(),
	)(handler)

	ctx := newCtx("GET", "/")
	chained(ctx)

	if !called {
		t.Error("handler should be called through the full chain")
	}
	// Verify SecureHeaders was applied
	if string(ctx.Response.Header.Peek("X-Content-Type-Options")) != "nosniff" {
		t.Error("SecureHeaders was not applied in the chain")
	}
}

// --- CORS ---

func TestCORS_SetsHeaders(t *testing.T) {
	h := CORS()(noopHandler)
	ctx := newCtx("GET", "/")
	h(ctx)

	if string(ctx.Response.Header.Peek("Access-Control-Allow-Origin")) != "*" {
		t.Error("expected CORS Allow-Origin header")
	}
}

func TestCORS_HandlesPreflight(t *testing.T) {
	called := false
	inner := func(_ *fasthttp.RequestCtx) { called = true }

	h := CORS()(inner)
	ctx := newCtx("OPTIONS", "/api/echo")
	h(ctx)

	if called {
		t.Error("OPTIONS preflight should not call the next handler")
	}
	if ctx.Response.StatusCode() != fasthttp.StatusNoContent {
		t.Errorf("expected 204 for OPTIONS, got %d", ctx.Response.StatusCode())
	}
}

// --- RequestID ---

func TestRequestID_SetsHeader(t *testing.T) {
	h := RequestID()(noopHandler)
	ctx := newCtx("GET", "/")
	h(ctx)

	reqID := string(ctx.Response.Header.Peek("X-Request-ID"))
	if reqID == "" {
		t.Error("expected X-Request-ID header to be set")
	}
}
