.PHONY: test build cross
test:
	go test ./...
build:
	go build -o bin/crypt-agent ./cmd/crypt-agent
cross:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o dist/crypt-agent-windows-amd64.exe ./cmd/crypt-agent
	GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o dist/crypt-agent-linux-amd64 ./cmd/crypt-agent
	GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o dist/crypt-agent-darwin-arm64 ./cmd/crypt-agent
