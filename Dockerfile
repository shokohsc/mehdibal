# syntax=docker/dockerfile:1

FROM node:22-alpine AS web-build
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27-alpine AS go-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/pleinmalin ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
LABEL org.opencontainers.image.title="PleinMalin" \
      org.opencontainers.image.description="French fuel-station price comparison with detour-aware ranking" \
      org.opencontainers.image.licenses="MIT"
WORKDIR /app
COPY --from=go-build /out/pleinmalin /app/pleinmalin
COPY --from=web-build /src/web/dist /app/web
ENV ADDR=:8080 \
    WEB_DIR=/app/web
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/pleinmalin"]
