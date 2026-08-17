# syntax=docker/dockerfile:1

# ---- Builder stage ----
# Use a pinned Go 1.26 image (no "latest") for reproducible builds.
FROM --platform=$BUILDPLATFORM golang:1.26 AS builder

ARG TARGETOS=linux
ARG TARGETARCH=amd64

WORKDIR /src

# Cache module layer.
COPY go.mod ./
RUN go mod download

# Copy source and build a static binary for the target platform.
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -ldflags='-s -w' -trimpath -o /out/goldcalc ./cmd/goldcalc

# ---- Runtime stage ----
# Minimal scratch image containing only the executable and sample data.
FROM scratch

COPY --from=builder /out/goldcalc /goldcalc
COPY --from=builder /src/examples/sample_prices.csv /data/sample_prices.csv

ENTRYPOINT ["/goldcalc"]
