# The dead link checker: a static Go program in a distroless image, which
# has the CA certificates HTTPS needs and a non-root user. Built from the
# repository's root, as it needs kit/ beside it:
#   docker build -f extensions/dead-links/Dockerfile -t ghcr.io/smidjaworks/dead-links:0.1.1 .

FROM golang:1.27 AS build
WORKDIR /src
COPY kit/ kit/
COPY extensions/dead-links/ extensions/dead-links/
WORKDIR /src/extensions/dead-links
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/dead-links ./cmd/dead-links

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/dead-links /dead-links
USER nonroot:nonroot
ENV SMIDJA_PORT=8080 SMIDJA_HOST=0.0.0.0 DEAD_LINKS_CONTAINER=1
EXPOSE 8080
ENTRYPOINT ["/dead-links"]
