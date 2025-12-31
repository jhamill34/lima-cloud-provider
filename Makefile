.PHONY: generate
generate: 
	go generate ./...

.PHONY: build
build: generate
	go build -o dist/server ./cmd/server

