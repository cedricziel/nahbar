FROM alpine:3.24

RUN apk add --no-cache ca-certificates tzdata wget
WORKDIR /app

COPY bin/api /app/api
COPY bin/migrate /app/migrate
COPY bin/seed /app/seed
COPY bin/retention /app/retention

EXPOSE 8080
CMD ["/app/api"]
