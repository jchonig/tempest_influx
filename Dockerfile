FROM golang:alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build

WORKDIR /src/
COPY *.go go.* /src/
RUN apk --no-cache add ca-certificates; \
     CGO_ENABLED=0 go build -o /bin/tempest_influx

FROM scratch
COPY --from=build /bin/tempest_influx /bin/tempest_influx
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

EXPOSE 50222/udp

VOLUME "/config"

ENTRYPOINT ["/bin/tempest_influx"]
