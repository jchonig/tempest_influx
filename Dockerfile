FROM golang:alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build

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
