.PHONY: run test build build-windows build-linux build-mac build-all package clean swagger docker-up docker-down docker-logs

LDFLAGS=-ldflags="-s -w"

run:
	go run cmd/app/main.go

test:
	go test -v ./...

build:
	CGO_ENABLED=0 go build $(LDFLAGS) -o bin/server cmd/app/main.go

build-windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/eastwater-server.exe cmd/app/main.go

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/eastwater-server-linux cmd/app/main.go

build-mac:
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o bin/eastwater-server-mac cmd/app/main.go

build-all: build-windows build-linux build-mac

package:
	./deploy/build-release.sh

swagger:
	go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/app/main.go -o docs

clean:
	rm -rf bin/ dist/

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f
