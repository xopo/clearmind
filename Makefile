.PHONY: dev build debug-headless debug-client clean

APP := clearmind
CMD := ./cmd/clearmind
FLAGS := -trimpath -buildvcs=false -ldflags="-s -w"

dev:
	gow run ./cmd/clearmind/

build-mac:
	mkdir -p dist
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build $(FLAGS) -o dist/$(APP) $(CMD)

build-linux:
	mkdir -p dist
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o dist/$(APP) $(CMD)

build-win:
	mkdir -p dist
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o dist/$(APP).exe $(CMD)

debug-headless:
	dlv debug --headless --api-version=2 --listen=localhost:4300 ./cmd/clearmind

debug-client:
	dlv connect localhost:4300

clean:
	rm -rf dist
