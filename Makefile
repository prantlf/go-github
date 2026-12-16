all: check build test cover

check:
	go vet ./...
	go fmt ./...

build:
	go build ./...

test:
	go test -count=1 ./...

cover:
	go test -coverprofile=coverage.txt -covermode=atomic ./...
	go tool cover -html=coverage.txt -o coverage.html

clean:
	go clean ./...
	rm -rf coverage.* testout

upgrade:
	go get -u
	go mod tidy

.PHONY: check build test cover clean upgrade
