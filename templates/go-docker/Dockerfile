# The template's extension: a static Go program in a distroless image, which
# has the CA certificates HTTPS needs and a non-root user. Built from the
# repository's root, as it needs kit/ beside it:
#   docker build -f extensions/go-docker-template/Dockerfile -t ghcr.io/smidjaworks/go-docker-template:0.1.0 .

FROM golang:1.27 AS build
WORKDIR /src
COPY kit/ kit/
COPY extensions/go-docker-template/ extensions/go-docker-template/
WORKDIR /src/extensions/go-docker-template
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go-docker-template ./cmd/go-docker-template

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/go-docker-template /go-docker-template
USER nonroot:nonroot
ENV SMIDJA_PORT=8080 SMIDJA_HOST=0.0.0.0
EXPOSE 8080
ENTRYPOINT ["/go-docker-template"]
