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

.PHONY: docker-config docker-build docker-up docker-down docker-ps docker-logs docker-restart

docker-config:
	docker compose config --quiet

docker-build:
	docker compose build

docker-up:
	docker compose up -d --wait --wait-timeout 120

docker-down:
	docker compose down

docker-ps:
	docker compose ps

docker-logs:
	docker compose logs --tail=100 --follow

docker-restart:
	docker compose restart
	docker compose up -d --wait --wait-timeout 120

.PHONY: race-test backend-check frontend-check check smoke-test

race-test:
	cd backend && go test -race ./...

backend-check: fmt-check vet test race-test
	cd backend && go mod tidy -diff && go mod verify
	cd backend && CGO_ENABLED=0 go build -trimpath -o bin/api ./cmd/api

frontend-check: frontend-lint frontend-typecheck frontend-fmt-check frontend-build
	git diff --exit-code -- frontend/package-lock.json

check: backend-check frontend-check

smoke-test:
	python3 scripts/ci/smoke-test.py
