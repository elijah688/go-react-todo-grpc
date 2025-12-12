.PHONY: run

run:
	$$(cat .env | xargs) && air run



install:
	go install github.com/bufbuild/buf/cmd/buf@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install connectrpc.com/connect/cmd/protoc-gen-connect-go@latest
	go mod tidy

gen: install
	buf dep update
	buf lint
	buf generate ../todo
