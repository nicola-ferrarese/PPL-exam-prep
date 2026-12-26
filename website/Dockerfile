# The documentation site. Build it from the root of the repository:
#
#   docker build -f website/Dockerfile .
FROM node:26-slim AS build
WORKDIR /src/website
COPY website/package.json website/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY docs /src/docs
COPY website ./
# The public address, for links in the sitemap and in previews.
ARG DOCS_URL=http://localhost:8090
RUN DOCS_URL="$DOCS_URL" npm run build

FROM caddy:2-alpine
COPY --from=build /src/website/build /srv
USER nobody
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --start-interval=1s CMD ["wget", "-q", "--spider", "http://127.0.0.1:8080/"]
CMD ["caddy", "file-server", "--root", "/srv", "--listen", ":8080"]
