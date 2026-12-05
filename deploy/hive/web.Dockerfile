# Build context: repository root, after `flutter build web --release` in apps/app
# (docker build -f deploy/hive/web.Dockerfile .)
FROM nginx:1.31-alpine

# The stock entrypoint renders /etc/nginx/templates/*.template with envsubst at
# start-up. The filter keeps nginx's own $variables and replaces only
# TRUSTED_PROXY_*. The default trusts nobody; docker-compose.yml overrides it.
ENV NGINX_ENVSUBST_FILTER=^TRUSTED_PROXY_ \
    TRUSTED_PROXY_CIDR=127.0.0.1/32

# The template below replaces the packaged default.conf, so the IPv6 script has
# nothing to do, yet on Hive's IPv6-enabled network it held up start-up for
# about 90 seconds before nginx listened.
RUN rm /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh /etc/nginx/conf.d/default.conf

COPY deploy/hive/nginx.conf /etc/nginx/templates/default.conf.template
COPY apps/app/build/web /usr/share/nginx/html
COPY deploy/hive/version-web.sh /usr/local/bin/
RUN version-web.sh /usr/share/nginx/html
