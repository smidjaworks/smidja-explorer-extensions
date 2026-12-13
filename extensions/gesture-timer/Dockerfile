# The gesture drawing timer: a static Go program in a distroless image, which
# has the CA certificates HTTPS needs and a non-root user. Built from the
# repository's root, as it needs kit/ beside it:
#   docker build -f extensions/gesture-timer/Dockerfile -t ghcr.io/smidjaworks/gesture-timer:0.1.0 .

FROM golang:1.27 AS build
WORKDIR /src
COPY kit/ kit/
COPY extensions/gesture-timer/ extensions/gesture-timer/
WORKDIR /src/extensions/gesture-timer
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gesture-timer ./cmd/gesture-timer

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/gesture-timer /gesture-timer
USER nonroot:nonroot
ENV SMIDJA_PORT=8080 SMIDJA_HOST=0.0.0.0
EXPOSE 8080
ENTRYPOINT ["/gesture-timer"]
