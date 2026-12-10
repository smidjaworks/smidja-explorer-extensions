# The dead link checker: a static Go program in a distroless image, which
# has the CA certificates HTTPS needs and a non-root user.
#   docker build -t smidja/dead-links:0.1.0 .

FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY files.go extension.json ./
COPY locales/ locales/
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/dead-links ./cmd/dead-links

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/dead-links /dead-links
USER nonroot:nonroot
ENV SMIDJA_PORT=8080
EXPOSE 8080
ENTRYPOINT ["/dead-links"]
