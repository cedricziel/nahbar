# Build context: repository root (docker build -f deploy/hive/api.Dockerfile .)
FROM golang:1.27-alpine AS build
ARG COMMIT=dev
WORKDIR /src
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download
COPY apps/api/ ./
RUN set -eu; \
    for cmd in server migrate seed retention tenant addresses positions; do \
      out="$cmd"; [ "$cmd" = server ] && out=api; \
      CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X matthias/api/internal/api.Commit=${COMMIT}" -o "/out/$out" "./cmd/$cmd"; \
    done

FROM alpine:3.25
RUN apk add --no-cache ca-certificates tzdata wget
WORKDIR /app
COPY --from=build /out/api /out/migrate /out/seed /out/retention /out/tenant /out/addresses /out/positions /app/
EXPOSE 8080
CMD ["/app/api"]
