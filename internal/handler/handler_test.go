package handler

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/valyala/fasthttp"

	"github.com/888zxc/microfast/internal/logger"
	"github.com/888zxc/microfast/pkg/version"
)

func init() {
	logger.InitLogger()
}

// newCtx builds a minimal RequestCtx for the given method + URI.
func newCtx(method, uri string) *fasthttp.RequestCtx {
	var ctx fasthttp.RequestCtx
	var req fasthttp.Request
	req.Header.SetMethod(method)
	req.SetRequestURI(uri)
	ctx.Init(&req, nil, nil)
	return &ctx
}

func TestMainHandler_Root_Returns200WithBody(t *testing.T) {
	ctx := newCtx("GET", "/")
	MainHandler(ctx)

	if ctx.Response.StatusCode() != fasthttp.StatusOK {
		t.Errorf("expected 200, got %d", ctx.Response.StatusCode())
	}
	body := string(ctx.Response.Body())
	if !strings.Contains(body, "microfast") {
		t.Errorf("expected body to contain 'microfast', got %q", body)
	}
}

func TestMainHandler_Healthz_Returns200OK(t *testing.T) {
	ctx := newCtx("GET", "/healthz")
	MainHandler(ctx)

	if ctx.Response.StatusCode() != fasthttp.StatusOK {
		t.Errorf("expected 200, got %d", ctx.Response.StatusCode())
	}
	if string(ctx.Response.Body()) != "OK" {
		t.Errorf("expected body 'OK', got %q", string(ctx.Response.Body()))
	}
}

func TestMainHandler_Version_ReturnsJSON(t *testing.T) {
	ctx := newCtx("GET", "/version")
	MainHandler(ctx)

	if ctx.Response.StatusCode() != fasthttp.StatusOK {
		t.Errorf("expected 200, got %d", ctx.Response.StatusCode())
	}

	var resp map[string]string
	if err := json.Unmarshal(ctx.Response.Body(), &resp); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if resp["version"] != version.Version {
		t.Errorf("expected version=%q, got %q", version.Version, resp["version"])
	}
	if resp["build_time"] != version.BuildTime {
		t.Errorf("expected build_time=%q, got %q", version.BuildTime, resp["build_time"])
	}
}

func TestMainHandler_Echo_WithMsg_Returns200(t *testing.T) {
	ctx := newCtx("GET", "/api/echo?msg=hello")
	MainHandler(ctx)

	if ctx.Response.StatusCode() != fasthttp.StatusOK {
		t.Errorf("expected 200, got %d", ctx.Response.StatusCode())
	}

	var resp echoResponse
	if err := json.Unmarshal(ctx.Response.Body(), &resp); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if resp.Echo != "hello" {
		t.Errorf("expected echo='hello', got %q", resp.Echo)
	}
	if resp.Code != 0 {
		t.Errorf("expected code=0, got %d", resp.Code)
	}
}

func TestMainHandler_Echo_MissingMsg_Returns400(t *testing.T) {
	ctx := newCtx("GET", "/api/echo")
	MainHandler(ctx)

	if ctx.Response.StatusCode() != fasthttp.StatusBadRequest {
		t.Errorf("expected 400, got %d", ctx.Response.StatusCode())
	}
}

func TestMainHandler_UnknownPath_Returns404(t *testing.T) {
	ctx := newCtx("GET", "/this-does-not-exist")
	MainHandler(ctx)

	if ctx.Response.StatusCode() != fasthttp.StatusNotFound {
		t.Errorf("expected 404, got %d", ctx.Response.StatusCode())
	}
}

func TestNormalizePath_KnownPaths(t *testing.T) {
	for path := range knownPaths {
		if got := normalizePath(path); got != path {
			t.Errorf("normalizePath(%q) = %q, want %q", path, got, path)
		}
	}
}

func TestNormalizePath_UnknownPath(t *testing.T) {
	if got := normalizePath("/random/path/12345"); got != "unknown" {
		t.Errorf("expected 'unknown' for unregistered path, got %q", got)
	}
}

// BenchmarkMainHandler_Root measures throughput of the root handler.
func BenchmarkMainHandler_Root(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			ctx := newCtx("GET", "/")
			MainHandler(ctx)
		}
	})
}

// BenchmarkMainHandler_Echo measures throughput of the /api/echo handler.
func BenchmarkMainHandler_Echo(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			ctx := newCtx("GET", "/api/echo?msg=benchtest")
			MainHandler(ctx)
		}
	})
}
