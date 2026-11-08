# Suggestr

## Build
`docker compose up --build`

## Make snapshots for local development
To keep your database state, run a script at `./internal/database/scripts/dump.sh`
Script is making snapshots for Postgres and Qdrant. 
Make sure services are running before running the script.
Output is saved at `./internal/database/`

Contact `@anthes1s` at Telegram for existing snapshots

## Test
`go test ./...`
