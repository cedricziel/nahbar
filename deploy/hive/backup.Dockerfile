# Build context: repository root (docker build -f deploy/hive/backup.Dockerfile .)
# Same major version as the postgres service, so pg_dump matches the server.
FROM postgres:16-alpine
RUN apk add --no-cache age rclone tzdata
COPY deploy/hive/backup/ /usr/local/bin/
ENV TZ=Europe/Berlin
ENTRYPOINT []
CMD ["backup-loop"]
