# Suggestr

## Build
```
docker compose up --build
```

## Make snapshots for local development
To keep your database state, run a script at `./internal/database/scripts/dump.sh`
Script is making snapshots for Postgres and Qdrant. 
Make sure services are running before running the script.
Output is saved at `./internal/database/` and is not tracked by Git

## Test
```
go test ./...
```

## Seed
### Get TMDBs Daily Export
Replace `MM_DD_YY` with required date
```
curl -fL https://files.tmdb.org/p/exports/movie_ids_MM_DD_YYYY.json.gz | gunzip > internal/database/movie_ids_MM_DD_YYYY.json
```

### Build 
```
docker build -f ./cmd/seeder/Dockerfile -t suggestr-seeder:latest
```

### Run
To run the seeder we have to add it to the network, mount the daily export file (required if using `file` seeder type), apply `.env` file and set a `DATABASE_URL` environmental variable
```
docker run \
    --network suggestr_be_suggestr-net \
    -v "./internal/database/movie_ids_MM_DD_YYYY.json:/app/movies.json" \
    --env-file .env \
    -e DATABASE_URL=postgresql://admin:suggestr@suggestr_be-postgres-1:5432/suggestr \
    suggestr-seeder:latest --type file --daily_export_path /app/movies.json
```
After a while, don't forget to make a snapshot of seeded data via `./internal/database/scripts/dump.sh` 

`pop` and `seq` seeder types are depricated and generally should not be used, you can call them though if you need to quickly check if anything works
