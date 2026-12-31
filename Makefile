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

.PHONY: frontend-install frontend-dev frontend-build frontend-lint frontend-typecheck frontend-fmt-check

frontend-install:
	cd frontend && npm ci

frontend-dev:
	cd frontend && npm run dev

frontend-build:
	cd frontend && npm run build

frontend-lint:
	cd frontend && npm run lint

frontend-typecheck:
	cd frontend && npm run typecheck

frontend-fmt-check:
	cd frontend && npm run format:check
