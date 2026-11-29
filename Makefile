IMAGE=tempest_influx:latest
FLAGS=-v
APP=tempest_influx
# Test with the same Go image the Dockerfile builds with
GO_IMAGE=$(shell sed -n 's/^FROM \(golang[^ ]*\) AS build$$/\1/p' Dockerfile)

.PHONY: all run test clean get fmt vet docker-run docker-build

all: ${APP}

${APP}: *.go
	go build -o ${APP} .

run: ${APP}
	TEMPEST_INFLUX_CONFIG_DIR=$${PWD}/config ./tempest_influx ${FLAGS}

clean:
	go clean

get:
	go get

fmt:
	go fmt

vet:
	go vet

# Vet, check formatting, and run the unit tests in a Go container
test:
	docker run --rm -v "$${PWD}:/src" -w /src -e CGO_ENABLED=0 ${GO_IMAGE} sh -c \
		'test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }; go vet ./... && go test -v ./...'

docker-run: docker-build
	test -f config/tempest_influx.yml && VOLUMES="-v $${PWD}/config:/config" && \
		docker run --net=host $${VOLUMES:-} -- ${IMAGE} ${FLAGS}

docker-build:
	docker build -t ${IMAGE} .

