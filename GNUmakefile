default: build

.PHONY: build install test lint generate fmt

build:
	go build -o terraform-provider-bitwarden .

# Installs into $GOBIN for use with a dev_overrides block (see CONTRIBUTING.md).
install:
	go install .

test:
	go test -race -cover ./...

lint:
	golangci-lint run

generate:
	go generate ./...

fmt:
	gofmt -w .
	terraform fmt -recursive ./examples/
