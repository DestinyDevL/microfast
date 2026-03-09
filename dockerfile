# ─── Build stage ───────────────────────────────────────────────────────────────
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Cache module downloads.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build a fully-static binary with version info injected via ldflags.
ARG VERSION=dev
ARG BUILD_TIME=unknown
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags "-s -w \
      -X github.com/888zxc/microfast/pkg/version.Version=${VERSION} \
      -X github.com/888zxc/microfast/pkg/version.BuildTime=${BUILD_TIME}" \
    -o microfast-server ./cmd/server

# ─── Runtime stage ─────────────────────────────────────────────────────────────
FROM scratch

# Import CA certs & timezone data so the binary can make TLS calls and
# correctly interpret time.
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

WORKDIR /root/
COPY --from=builder /app/microfast-server .
COPY --from=builder /app/openapi.yaml ./

EXPOSE 8080

ENV SERVER_PORT=8080
ENV LIMIT_PER_SEC=20000

ENTRYPOINT ["./microfast-server"]
