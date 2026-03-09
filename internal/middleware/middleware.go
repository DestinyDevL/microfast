package middleware

import (
	"fmt"
	"runtime/debug"
	"time"

	"github.com/valyala/fasthttp"
	"go.uber.org/zap"

	"github.com/888zxc/microfast/internal/limiter"
	"github.com/888zxc/microfast/internal/logger"
)

// Middleware wraps a fasthttp handler with additional behaviour.
type Middleware func(next fasthttp.RequestHandler) fasthttp.RequestHandler

// Chain composes middlewares left-to-right: the first argument wraps outermost.
//
//	Chain(Recovery(), Logging(), SecureHeaders())(h)
//	// request path: Recovery → Logging → SecureHeaders → h
func Chain(mws ...Middleware) Middleware {
	return func(final fasthttp.RequestHandler) fasthttp.RequestHandler {
		for i := len(mws) - 1; i >= 0; i-- {
			final = mws[i](final)
		}
		return final
	}
}

// RateLimit rejects requests with 429 when the per-second budget is exhausted.
func RateLimit(lim *limiter.Limiter) Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			if !lim.Allow() {
				ctx.SetStatusCode(fasthttp.StatusTooManyRequests)
				ctx.SetContentType("text/plain; charset=utf-8")
				ctx.SetBodyString("Too Many Requests")
				return
			}
			next(ctx)
		}
	}
}

// Logging records method, path, remote addr, status code and latency for every
// request.
func Logging() Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			start := time.Now()
			next(ctx)

			logger.L().Info("request",
				zap.String("method", string(ctx.Method())),
				zap.String("path", string(ctx.Path())),
				zap.String("remote", ctx.RemoteAddr().String()),
				zap.Int("status", ctx.Response.StatusCode()),
				zap.Duration("latency", time.Since(start)),
			)
		}
	}
}

// Recovery catches panics, logs them with a stack trace, and returns 500.
func Recovery() Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			defer func() {
				if r := recover(); r != nil {
					logger.L().Error("panic recovered",
						zap.Any("error", r),
						zap.String("stack", string(debug.Stack())),
						zap.String("method", string(ctx.Method())),
						zap.String("path", string(ctx.Path())),
					)
					ctx.SetStatusCode(fasthttp.StatusInternalServerError)
					ctx.SetContentType("text/plain; charset=utf-8")
					ctx.SetBodyString("Internal Server Error")
				}
			}()
			next(ctx)
		}
	}
}

// SecureHeaders adds common security response headers.
func SecureHeaders() Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			ctx.Response.Header.Set("X-Content-Type-Options", "nosniff")
			ctx.Response.Header.Set("X-Frame-Options", "DENY")
			ctx.Response.Header.Set("X-XSS-Protection", "1; mode=block")
			next(ctx)
		}
	}
}

// CORS adds Cross-Origin Resource Sharing headers and handles preflight.
func CORS() Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			ctx.Response.Header.Set("Access-Control-Allow-Origin", "*")
			ctx.Response.Header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			ctx.Response.Header.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			if string(ctx.Method()) == "OPTIONS" {
				ctx.SetStatusCode(fasthttp.StatusNoContent)
				return
			}
			next(ctx)
		}
	}
}

// RequestID sets X-Request-ID on the response if the client did not send one.
func RequestID() Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			if len(ctx.Request.Header.Peek("X-Request-ID")) == 0 {
				ctx.Response.Header.Set("X-Request-ID",
					fmt.Sprintf("%d-%d", ctx.ConnID(), ctx.ID()))
			}
			next(ctx)
		}
	}
}
