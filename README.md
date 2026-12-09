# Suggestr

## Build
`docker compose up --build`

## Make snapshots for local development
To keep your database state, run a script at `./internal/database/scripts/dump.sh`
Script is making snapshots for Postgres and Qdrant. 
Make sure services are running before running the script.
Output is saved at `./internal/database/` and is not tracked by Git

## Test
`go test ./...`

## Seed
### Build 
`docker build -f ./cmd/seeder/Dockerfile -t suggestr-seeder:latest`

### Run 
`docker run suggestr-seeder:latest --help`
`docker run suggestr-seeder:latest --type seq`
`docker run suggestr-seeder:latest --type pop`
`docker run suggestr-seeder:latest --type file --daily_export_path /app/movies.json`