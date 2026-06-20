# Chattanooga Urban Foraging Map

## Local Development

Set up the local Postgres/PostGIS database and Go dependencies:

```sh
./setup-dev.sh
```

Reset the dev database from `db/schema.sql` and `db/seed.sql`:

```sh
./setup-dev.sh reset
```

Check the database container:

```sh
docker compose ps
```

Run the API from the repository root:

```sh
go run ./backend/cmd/server
```

Try the initial endpoints:

```sh
curl http://localhost:8080/health
curl http://localhost:8080/api/species
curl http://localhost:8080/api/trees
curl "http://localhost:8080/api/trees/near?lat=35.0456&lng=-85.3097&radius_m=1609"
```
