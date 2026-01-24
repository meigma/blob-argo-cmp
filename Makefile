.PHONY: build test lint clean docker

VERSION ?= dev
IMAGE ?= ghcr.io/meigma/blob-cmp
LDFLAGS := -ldflags="-s -w -X github.com/meigma/blob-argo-cmp/internal/cli.Version=$(VERSION)"

build:
	go build $(LDFLAGS) -o bin/blob-cmp ./cmd/blob-cmp

test:
	go test -race -v ./...

lint:
	golangci-lint run

clean:
	rm -rf bin/

docker:
	docker build -t $(IMAGE):$(VERSION) .

docker-push: docker
	docker push $(IMAGE):$(VERSION)

# Development helpers
.PHONY: run tidy

run: build
	./bin/blob-cmp generate --help

tidy:
	go mod tidy
