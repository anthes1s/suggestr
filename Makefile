TODAY := $(shell date +%m_%d_%Y)
DATABASE_URL := postgres://admin:suggestr@suggestr_be-postgres-1:5432/suggestr
NETWORK := suggestr_be_suggestr-net

build:
	docker compose up --build -d

start:
	docker compose up

stop:
	docker compose down

reset:
	docker compose down --volumes

get-daily-export:
	curl -fL https://files.tmdb.org/p/exports/movie_ids_$(TODAY).json.gz | gunzip > internal/database/movie_ids_$(TODAY).json

seed:
	make get-daily-export \
	&& \
	docker build \
		-f ./cmd/seeder/Dockerfile \
		-t suggestr-seeder:latest \
		. \
	&& \
	docker run \
		--network $(NETWORK) \
		--env-file .env \
		-v "./internal/database/movie_ids_$(TODAY).json:/app/movies.json" \
		-e DATABASE_URL=$(DATABASE_URL) \
		suggestr-seeder:latest --type file --daily_export_path /app/movies.json

test:
	go test ./...

dump:
	./internal/database/scripts/dump.sh
