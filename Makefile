.PHONY: run build test fmt-check vet

run: build
	@exec ./backend/bin/api

build:
	cd backend && go build -o bin/api ./cmd/api

test:
	cd backend && go test ./...

fmt-check:
	@files=$$(gofmt -l backend) || exit 1; \
	if [ -n "$$files" ]; then echo "$$files"; exit 1; fi

vet:
	cd backend && go vet ./...
