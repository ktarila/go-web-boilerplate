SHELL := /bin/bash
.DEFAULT_GOAL := help

VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS  := -s -w -X main.version=$(VERSION)
DB       := app
BUCKET   := app
SQLC_VER := 1.31.1
VULN_VER := v1.11.0
SQLC     := tools/bin/sqlc-$(SQLC_VER)
COMPOSE  := docker compose -f deploy/compose.yml
DOCKER   := $(COMPOSE) -f deploy/compose.app.yml
APP      := go run ./cmd/app
# air is pinned in tools/go.mod, so its dependencies stay out of ours. Go builds
# it the first time it is used, and keeps it.
AIR      := go tool -modfile=tools/go.mod air
GO_DIRS  := cmd db internal
# Runs npm in frontend/ with the Node version in frontend/.nvmrc, through nvm if
# the one on the path is another.
WEB      := cd frontend && { [ "$$(node -v 2>/dev/null | cut -d. -f1)" = "v$$(cat .nvmrc)" ] || \
            [ ! -s "$$HOME/.nvm/nvm.sh" ] || { . "$$HOME/.nvm/nvm.sh" --no-use && nvm use >/dev/null; }; } &&
TEST_DB  := postgres://$(DB):$(DB)@127.0.0.1:5440/$(DB)_test?sslmode=disable&options=-c%20statement_timeout%3D30s

## help: list these commands
.PHONY: help
help:
	@awk '/^#@ /{printf "\n\033[1m%s\033[0m\n", substr($$0,4)} /^## /{i=index($$0,": "); printf "  \033[36m%-12s\033[0m %s\n", substr($$0,4,i-4), substr($$0,i+2)}' $(MAKEFILE_LIST)
	@echo

#@ Start here

## setup: first time on a new machine: settings, tools, packages, services, database
.PHONY: setup
setup: .env $(SQLC) web-deps up migrate

.env:
	@cp .env.example .env && echo "==> wrote .env"

# A preset generates code, so it needs the tools; full does not.
PRESET ?= full

## init: make a clone your own: make init MODULE=github.com/you/shop NAME="Shop" PRESET=cms
# PRESET=cms leaves out the example feature, and PRESET=standard the website too.
# DRY_RUN=1 only shows what would change.
.PHONY: init
init: $(if $(filter-out full,$(PRESET)),$(SQLC) web-deps)
	@test -n "$(MODULE)" -a -n "$(NAME)" || { echo 'usage: make init MODULE=github.com/you/shop NAME="Shop" [PRESET=standard|cms] [DRY_RUN=1]'; exit 1; }
	@$(if $(filter-out full,$(PRESET)),$(WEB) cd .. && )$(APP) project:init --preset "$(PRESET)" $(if $(DRY_RUN),--dry-run) "$(MODULE)" "$(NAME)"

## feature: write a new feature, after asking about it: make feature NAME=notices
# SPEC=notices.json reads the answers from a file, and APPLY=1 writes without asking.
.PHONY: feature
feature: $(SQLC) web-deps
	@test -n "$(NAME)$(SPEC)" || { echo 'usage: make feature NAME=notices, or make feature SPEC=notices.json [APPLY=1]'; exit 1; }
	@$(WEB) cd .. && $(APP) feature:new $(if $(SPEC),--spec "$(SPEC)",$(NAME)) $(if $(APPLY),--apply)

## import: write internal/<feature>/import.go, after asking for its fields: make import NAME=users
# It reads an Excel, CSV or JSON file, and logs each row until you say what to do with it. SPEC and APPLY are as for feature.
.PHONY: import
import:
	@test -n "$(NAME)$(SPEC)" || { echo 'usage: make import NAME=the_feature, or make import SPEC=import.json [APPLY=1]'; exit 1; }
	@$(APP) import:new $(if $(SPEC),--spec "$(SPEC)",$(NAME)) $(if $(APPLY),--apply)

## add-gotenberg: add PDFs from HTML: the Gotenberg service, and internal/pdf [APPLY=1]
.PHONY: add-gotenberg
add-gotenberg:
	@$(APP) gotenberg:add $(if $(APPLY),--apply)

## social-logins: add signing in with Google and Microsoft, which an admin turns on [APPLY=1]
.PHONY: social-logins
social-logins: $(SQLC) web-deps
	@$(WEB) cd .. && $(APP) social:add $(if $(APPLY),--apply)

# Air starts the server in a process group of its own, which `kill 0` does not
# reach. The full path keeps this from stopping another project's server.
STOP_SERVER := pkill -f "^$(CURDIR)/tmp/app serve" 2>/dev/null

# A second one would stop the first one's server on its way out, so it is
# refused before it starts anything.
IN_USE = for port in $(1); do if (exec 3<>/dev/tcp/127.0.0.1/$$port) 2>/dev/null; then \
	echo "Port $$port is in use. If make dev is running in another terminal, stop it there with Ctrl-C."; exit 1; fi; done

.PHONY: dev-free dev-api-free
dev-free:
	@$(call IN_USE,8090 5190)
dev-api-free:
	@$(call IN_USE,8090)

## dev: run everything with live reload, at http://localhost:5190 (Ctrl-C stops it)
.PHONY: dev
dev: dev-free setup
	@trap 'trap - INT TERM EXIT; $(STOP_SERVER); kill 0' INT TERM EXIT; $(AIR) & $(MAKE) -s dev-web & wait -n

## dev-api: only the Go server, with live reload (:8090)
.PHONY: dev-api
dev-api: dev-api-free .env $(SQLC)
	@trap '$(STOP_SERVER)' EXIT; $(AIR)

## dev-web: only the React app, with live reload (:5190)
.PHONY: dev-web
dev-web: web-deps
	@$(WEB) npm run -s dev

#@ Local services

## up: start Postgres, SeaweedFS (files) and mailpit (email)
.PHONY: up
up:
	@$(COMPOSE) up -d --wait
	@echo "s3.bucket.create -name $(BUCKET)" | $(COMPOSE) exec -T seaweedfs weed shell >/dev/null 2>&1 || true
	@echo "==> Postgres :5440, files :9040, email http://localhost:8040"

## down: stop them (data is kept)
.PHONY: down
down:
	@$(DOCKER) down

## logs: follow their logs
.PHONY: logs
logs:
	@$(DOCKER) logs -f --tail=50

## doctor: check that everything the app needs is working
.PHONY: doctor
doctor: .env
	@$(APP) doctor

## docker-up: the whole app in containers, a web server and a worker (:8090)
.PHONY: docker-up
docker-up: up
	@VERSION=$(VERSION) $(DOCKER) up -d --build --wait
	@$(DOCKER) exec -T web /app db:seed
	@echo "==> http://localhost:8090"

#@ Database

## migrate: apply pending migrations
.PHONY: migrate
migrate: .env
	@$(APP) db:migrate

## migration: start a new migration (make migration NAME=add_orders)
.PHONY: migration
migration:
	@test -n "$(NAME)" || { echo "usage: make migration NAME=add_orders"; exit 1; }
	@last=$$(ls db/migrations | sed -n 's/^\([0-9]*\)_.*/\1/p' | sort -n | tail -1); \
	f="db/migrations/$$(printf '%05d' $$((10#$$last + 1)))_$(NAME).sql"; \
	printf -- '-- +goose Up\n\n-- +goose Down\n' > "$$f" && echo "==> $$f"

## db-status: list migrations
.PHONY: db-status
db-status: .env
	@$(APP) db:status

## db-seed: add sample users, one for each role, and something for them to look at
.PHONY: db-seed
db-seed: .env
	@$(APP) db:seed

## db-reset: DELETE everything in the local database and rebuild it (asks first)
.PHONY: db-reset
db-reset: .env
	@$(APP) db:reset

## backup: zip the local database and files into backups/
.PHONY: backup
backup: .env up
	@bash scripts/backup.sh

## restore: REPLACE the local database, and add the files, from a backup (make restore BACKUP=file.zip)
.PHONY: restore
restore: .env up
	@test -n "$(BACKUP)" || { echo 'usage: make restore BACKUP=backups/file.zip [YES=1]'; exit 1; }
	@YES="$(YES)" bash scripts/restore.sh "$(BACKUP)"

## admin: make someone an admin (make admin EMAIL=ada@example.com NAME="Ada Obi")
.PHONY: admin
admin: .env
	@test -n "$(EMAIL)" || { echo 'usage: make admin EMAIL=ada@example.com [NAME="Ada Obi"]'; exit 1; }
	@$(APP) user:create-admin --email "$(EMAIL)" $(if $(NAME),--name "$(NAME)")

## psql: open the local database
.PHONY: psql
psql:
	@$(COMPOSE) exec postgres psql -U $(DB) $(DB)

#@ Generated code

## generate: regenerate everything below
.PHONY: generate
generate: sqlc openapi

## sqlc: Go code from db/queries
.PHONY: sqlc
sqlc: $(SQLC)
	@./tools/bin/sqlc generate

## openapi: api/openapi.json and the React app's API types, from the routes
.PHONY: openapi
openapi: web-deps
	@$(APP) openapi:dump api/openapi.json
	@$(WEB) npm run -s api:types

## swagger-ui: copy Swagger UI's files from npm (after upgrading it)
.PHONY: swagger-ui
swagger-ui: web-deps
	@cp frontend/node_modules/swagger-ui-dist/{swagger-ui.css,swagger-ui-bundle.js,LICENSE} internal/server/swagger/

#@ Build

## build: the single binary, with the React app inside (bin/app)
# make deploy builds one for the server elsewhere, so that bin/app stays this machine's.
BIN ?= bin/app
.PHONY: build
build: web-deps
	@$(WEB) npm run -s build
	@CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/app
	@echo "==> $(BIN) $(VERSION)"

## run: build it and run it as production would (:8090)
.PHONY: run
run: build
	@./bin/app serve --migrate

#@ Your own server (deploy/server)

## server-setup: prepare the server in deploy/server/site.conf, once
.PHONY: server-setup
server-setup:
	@deploy/server/install.sh

## deploy: build the app and put it live there; a version that does not start is taken back
.PHONY: deploy
deploy:
	@deploy/server/deploy.sh

#@ Quality

## check: lint, generated code, tests and build (CI runs this and e2e)
.PHONY: check
check: lint generated test-db web-check

## lint: go vet, and how the Go code is laid out (cmd/layout, after gofmt)
.PHONY: lint
lint:
	@go vet ./...
	@out=$$(go run ./cmd/layout $(GO_DIRS)) || { echo "run make fmt:"; echo "$$out"; exit 1; }

## generated: check that sqlc's code matches db/ (the tests check the API's)
.PHONY: generated
generated: $(SQLC)
	@./tools/bin/sqlc diff

## vuln: known vulnerabilities in the Go code this app calls (CI runs it, weekly too)
.PHONY: vuln
vuln:
	@go run golang.org/x/vuln/cmd/govulncheck@$(VULN_VER) ./...

## fmt: format the code
.PHONY: fmt
fmt: web-deps
	@go run ./cmd/layout -w $(GO_DIRS)
	@$(WEB) npm run -s format

## test: Go tests that need no services
.PHONY: test
test:
	@go test ./... -race -count=1

## test-db: all Go tests, on their own database and the local file store (needs make up)
# Each test copies a migrated template database (db/dbtest), so packages run side by side.
.PHONY: test-db
test-db:
	@$(COMPOSE) exec -T postgres psql -U $(DB) -tAc "SELECT 1 FROM pg_database WHERE datname='$(DB)_test'" | grep -q 1 || \
		$(COMPOSE) exec -T postgres createdb -U $(DB) $(DB)_test
	@APP_TEST_DATABASE_URL='$(TEST_DB)' APP_TEST_S3_ENDPOINT=127.0.0.1:9040 go test ./... -race -count=1

## web-check: the React app's types, lint, format, tests and build
.PHONY: web-check
web-check: web-deps
	@$(WEB) npm run -s verify

## e2e: browser and accessibility tests against the real binary (needs make up)
.PHONY: e2e
e2e: build
	@$(COMPOSE) exec -T postgres psql -U $(DB) -tAc "SELECT 1 FROM pg_database WHERE datname='$(DB)_e2e'" | grep -q 1 || \
		$(COMPOSE) exec -T postgres createdb -U $(DB) $(DB)_e2e
	@$(WEB) npm run -s e2e

# --- fetched at pinned versions ---

# sqlc's own release for this machine: Linux or macOS, Intel or ARM.
$(SQLC):
	@os=$$(uname -s | tr A-Z a-z); arch=$$(uname -m); \
	case $$arch in x86_64) arch=amd64;; aarch64) arch=arm64;; esac; \
	echo "==> sqlc $(SQLC_VER) for $$os $$arch"; mkdir -p tools/bin && \
	curl -fsSL "https://github.com/sqlc-dev/sqlc/releases/download/v$(SQLC_VER)/sqlc_$(SQLC_VER)_$${os}_$${arch}.tar.gz" | tar -xz -C tools/bin sqlc
	@rm -f tools/bin/sqlc-* && ln -s sqlc $@

.PHONY: web-deps
web-deps: frontend/node_modules/.package-lock.json

frontend/node_modules/.package-lock.json: frontend/package-lock.json
	@$(WEB) npm ci --no-audit --no-fund && touch node_modules/.package-lock.json
