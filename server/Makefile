ROOT_DIR    = $(shell pwd)
NAMESPACE   = "default"
DEPLOY_NAME = "template-single"
DOCKER_NAME = "template-single"

include ./hack/hack-cli.mk
include ./hack/hack.mk

# 自定义构建参数
VERSION = v0.0.1
GIT_COMMIT = $(shell git rev-parse --short HEAD)
APP_NAME = "DockPad"

run:
	go run main.go run

build-all:
	GOOS=linux GOARCH=amd64 go build -ldflags="-X main.VERSION=$(VERSION) -X main.COMMIT_ID=$(GIT_COMMIT)" -o ./bin/$(APP_NAME)-amd64-$(VERSION)
	GOOS=linux GOARCH=arm64 go build -ldflags="-X main.VERSION=$(VERSION) -X main.COMMIT_ID=$(GIT_COMMIT)" -o ./bin/$(APP_NAME)-arm64-$(VERSION)
	GOOS=linux GOARCH=arm GOARM=7 go build -ldflags="-X main.VERSION=$(VERSION) -X main.COMMIT_ID=$(GIT_COMMIT)" -o ./bin/$(APP_NAME)-armv7-$(VERSION)
	GOOS=darwin GOARCH=arm64 go build -ldflags="-X main.VERSION=$(VERSION) -X main.COMMIT_ID=$(GIT_COMMIT)" -o ./bin/$(APP_NAME)-darwin-arm64-$(VERSION)

clean-all:
	@rm -f ./bin/*

tidy:
	@go mod tidy

gotest:
	go test -v -count=1 ./...


lint:
	/Users/qzh/go/bin/golangci-lint run ./...
