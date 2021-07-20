FROM golang:1.16.5-alpine3.14 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG SERVICE
RUN if [ -n "$SERVICE" ]; then CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/service ./cmd/$SERVICE; fi

FROM build AS test
ENV CGO_ENABLED=0
CMD ["go", "test", "-count=1", "./..."]

FROM alpine:3.14 AS service
RUN adduser -D -H -u 10001 app
COPY --from=build /out/service /usr/local/bin/service
USER app
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=5 CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["service"]

FROM service AS gateway
COPY --chown=app:app page /srv/page
ENV PAGE_DIR=/srv/page
