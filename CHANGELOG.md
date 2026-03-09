# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Lock-free rate limiter using atomic CAS for high-concurrency scenarios
- Graceful shutdown with configurable timeout (`SHUTDOWN_TIMEOUT`)
- Idle connection timeout (`IDLE_TIMEOUT`)
- CORS middleware with preflight handling
- RequestID middleware for request tracing
- Prometheus path label normalization to prevent cardinality explosion
- Structured error handling for JSON serialization
- Stack trace logging in panic recovery middleware
- Warning logs for invalid environment variable values
- Makefile with build, test, bench, lint, and Docker targets
- `.dockerignore` for optimized Docker builds
- `CONTRIBUTING.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`
- golangci-lint configuration (`.golangci.yml`)
- Comprehensive test coverage for all packages
- Build-time version injection via `-ldflags`

### Changed
- Logger initialization now uses `sync.Once` for thread safety
- Middleware `Chain()` is now a pure combiner (rate limiting extracted as `RateLimit()`)
- Request logging moved from handler to Logging middleware (eliminates duplicate logs)
- Dockerfile aligned to Go 1.23 with CA certs and timezone data in scratch image
- Config tests modernized to use `t.Setenv()`

### Fixed
- Data race in logger global variable access
- Silent `json.Marshal` error swallowing in handler
- Missing `IdleTimeout` on HTTP server
- Potential process hang on shutdown with lingering keep-alive connections
