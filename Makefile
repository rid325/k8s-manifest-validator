.PHONY: test vet build

test:
	go test -v ./...

vet:
	go vet ./...

build:
	go build -o bin/k8s-validate ./cmd/k8s-validate
