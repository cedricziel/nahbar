# Build context: repository root, after `flutter build web --release` in apps/app
# (docker build -f deploy/hive/web.Dockerfile .)
FROM nginx:1.27-alpine

# The stock entrypoint renders /etc/nginx/templates/*.template with envsubst at
# start-up. The filter keeps nginx's own $variables and replaces only
# TRUSTED_PROXY_*. The default trusts nobody; docker-compose.yml overrides it.
ENV NGINX_ENVSUBST_FILTER=^TRUSTED_PROXY_ \
    TRUSTED_PROXY_CIDR=127.0.0.1/32

COPY deploy/hive/nginx.conf /etc/nginx/templates/default.conf.template
COPY apps/app/build/web /usr/share/nginx/html
