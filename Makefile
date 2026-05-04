APP_NAME := todolist
DATABASE_URL ?= app.db

.PHONY: templ sqlc tw-build tw-watch generate test migrate-create migrate-up migrate-down dev dev-run live live/templ live/server live/tailwind live/sync_assets check-dev-tools build

templ:
	templ generate

sqlc:
	sqlc generate

tw-build:
	pnpm exec tailwindcss -i ./web/styles/app.css -o ./web/static/app.css --minify

tw-watch:
	pnpm exec tailwindcss -i ./web/styles/app.css -o ./web/static/app.css --watch

generate: templ sqlc tw-build

test:
	go test ./...

migrate-create:
	@test -n "$(name)" || (echo "usage: make migrate-create name=create_users_table" && exit 1)
	goose -dir db/migrations create $(name) sql

migrate-up:
	goose -dir db/migrations sqlite3 $(DATABASE_URL) up

migrate-down:
	goose -dir db/migrations sqlite3 $(DATABASE_URL) down

live/templ:
	templ generate --watch --proxy="http://127.0.0.1:$${PORT:-3000}" --proxybind=127.0.0.1 --proxyport=7331 --open-browser=false

live/server:
	air \
		--build.cmd "go build -o tmp/bin/server ./cmd/server" --build.bin "tmp/bin/server" --build.delay "100" \
		--build.exclude_dir "node_modules,tmp,web/static" \
		--build.include_ext "go" \
		--build.stop_on_error "false" \
		--misc.clean_on_exit true

live/tailwind:
	pnpm exec tailwindcss -i ./web/styles/app.css -o ./web/static/app.css --minify --watch

live/sync_assets:
	air \
		--build.cmd "templ generate --notify-proxy --proxybind=127.0.0.1 --proxyport=7331" \
		--build.bin "true" \
		--build.delay "100" \
		--build.exclude_dir "" \
		--build.include_dir "web/static" \
		--build.include_ext "js,css"

check-dev-tools:
	@command -v templ >/dev/null 2>&1 || (echo "templ is required for live reload. Install: go install github.com/a-h/templ/cmd/templ@latest" && exit 1)
	@command -v air >/dev/null 2>&1 || (echo "air is required for make dev. Install: go install github.com/air-verse/air@latest" && exit 1)

live: check-dev-tools
	make -j4 live/templ live/server live/tailwind live/sync_assets

dev: live

dev-run: generate
	go run ./cmd/server

build: generate
	go build -o bin/$(APP_NAME) ./cmd/server
