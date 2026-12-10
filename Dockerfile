#
# Backend (Cross-compilation using host platform without QEMU)
#
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS server

ARG TARGETOS
ARG TARGETARCH

WORKDIR /server

RUN apk --no-cache add ca-certificates tzdata

# Cache Go modules layer
COPY server/go.mod server/go.sum ./
RUN go mod download

# Copy server source code
COPY server/ ./

# Cross-compile static stripped binary for target architecture
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} go build -trimpath -ldflags="-s -w" -o /server/watcharr .

#
# Frontend (Static assets build runs natively on host platform)
#
FROM --platform=$BUILDPLATFORM node:22-alpine AS ui

WORKDIR /app

# Cache package dependencies layer
COPY package*.json ./
RUN npm ci --no-audit --no-fund

# Copy source and build static bundle
COPY ./src ./src
COPY ./static ./static
COPY vite.config.ts svelte.config.js tsconfig.json ./

RUN npm run build

#
# Production (Zero-OS scratch runner for minimal image footprint)
#
FROM scratch AS runner

WORKDIR /

ENV GOMEMLIMIT=35MiB \
    GODEBUG=madvdontneed=1

COPY --from=server /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=server /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=server /server/watcharr /watcharr
COPY --from=ui /app/build /ui

EXPOSE 3080

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
  CMD ["/watcharr", "-healthcheck"]

ENTRYPOINT ["/watcharr"]
