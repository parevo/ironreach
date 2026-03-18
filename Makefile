SHELL := /bin/sh

.PHONY: help install build build-go build-web typecheck up down restart logs ps clean smoke

help:
	@printf '%s\n' \
		'Available targets:' \
		'  make install    - install npm dependencies at repo root' \
		'  make build      - build Go services and frontend packages' \
		'  make build-go   - build gateway and game-server' \
		'  make build-web  - build protocol, game-core, and web app' \
		'  make typecheck  - run frontend TypeScript checks' \
		'  make up         - start the full Docker Compose stack' \
		'  make down       - stop the Docker Compose stack' \
		'  make restart    - restart the Docker Compose stack with rebuild' \
		'  make logs       - tail Docker Compose logs' \
		'  make ps         - show Docker Compose service status' \
		'  make clean      - stop stack and remove volumes' \
		'  make smoke      - run basic HTTP smoke checks against local stack'

install:
	npm install

build: build-go build-web

build-go:
	cd apps/gateway && go build ./...
	cd apps/game-server && go build ./...

build-web:
	npm run build --workspace @ironreach/protocol
	npm run build --workspace @ironreach/game-core
	npm run build --workspace @ironreach/web

typecheck:
	npm run typecheck --workspace @ironreach/protocol
	npm run typecheck --workspace @ironreach/game-core
	npm run typecheck --workspace @ironreach/web

up:
	docker compose up --build

down:
	docker compose down

restart:
	docker compose down
	docker compose up --build

logs:
	docker compose logs -f

ps:
	docker compose ps

clean:
	docker compose down -v

smoke:
	curl -fsS http://localhost:8080/healthz
	curl -fsS http://localhost:8081/healthz
	curl -fsS http://localhost:9095/-/healthy
	curl -fsS -X POST http://localhost:8080/matchmake -H 'content-type: application/json' -d '{"nickname":"smoke"}'
