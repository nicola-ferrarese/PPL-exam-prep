# Stage 1: compile. Only the binary leaves this stage.
FROM golang:1.27.5 AS build
WORKDIR /src
# The module files are copied first so dependencies stay cached when only code changes.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# CGO_ENABLED=0 gives a static binary, which the empty final image requires.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /pplexam ./cmd/pplexam

# Stage 2: no shell, no package manager, not root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /pplexam /pplexam
# Both folders are mounted from the host.
ENV DB_PATH=/data/pplexam.db CONTENT_DIR=/content
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --start-interval=1s CMD ["/pplexam", "healthcheck"]
ENTRYPOINT ["/pplexam"]
CMD ["serve"]
