.PHONY: dev build debug-headless debug-client clean


dev:
	gow run ./cmd/clearmind/

build-mac:
	mkdir -p dist
	GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o dist/clearmind./cmd/clearmind

build-linux:
	mkdir -p dist
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o dist/clearmind ./cmd/clearmind

build-win:
	mkdir -p dist
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o dist/clearmind.exe ./cmd/clearmind

debug-headless:
	dlv debug --headless --api-version=2 --listen=localhost:4300 ./cmd/clearmind

debug-client:
	dlv connect localhost:4300

clean:
	rm -rf dist
