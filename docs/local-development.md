# Local development

Use native servers for fast edits. Use Compose to verify packaged applications and local storage. The three processes are independent. No database client, API integration, schema or demo data is included.

## Prerequisites and first start

Use a running Docker Engine with Linux containers, BuildKit, the Docker Compose v2 command with `up --wait` and `--wait-timeout`, and Make. Prefer Engine 28 or newer for [localhost port publishing](https://docs.docker.com/engine/network/port-publishing/). Docker Desktop on macOS supplies the engine and plugins. Docker describes [Compose v5 as functionally equivalent to v2](https://docs.docker.com/compose/support-and-feedback/faq/). No host Go, Node.js or PostgreSQL installation is needed for this path.

From the repository root, create a private configuration once. Keep any existing file.

```sh
(umask 077 && cp -n .env.example .env)
```

Edit `.env` and set `POSTGRES_PASSWORD` to a unique, non-empty local password. A random hex value avoids Compose interpolation issues. Never reuse a real service credential. The empty sample intentionally fails validation. Shell variables take precedence over the file.

```sh
make docker-config
make docker-build
make docker-up
make docker-ps
curl -i http://127.0.0.1:8080/healthz
curl -I http://127.0.0.1:3000/
```

Open [Overview](http://127.0.0.1:3000/). Expect HTTP 200 from both probes and `{"status":"ok"}` from the backend. Use the configured host ports if changed.

| Command | Effect |
| --- | --- |
| `make docker-config` | Validate quietly. Plain `docker compose config` can print secrets. |
| `make docker-build` | Build both service images. Repeat after source or dependency changes. |
| `make docker-up` | Start detached and wait up to 120 seconds for health after startup. |
| `make docker-ps` | Inspect health and published ports. |
| `make docker-logs` | Follow the last 100 log lines per service. Ctrl+C leaves services running. |
| `make docker-restart` | Restart the containers and wait for health. |
| `make docker-down` | Stop and remove the project containers and network. Retain the named volume. |

There are no source bind mounts or hot reload. Use build then up to apply source changes. Use up after a configuration change to reconcile the services. Do not add `--volumes` to down unless you intend to destroy project database storage.

## Configuration and service boundaries

The root [example](../.env.example) is for Compose. The [backend example](../backend/.env.example) documents process variables for native Go development. Neither application loads the root file directly.

| Service | Container listener | Host access | Independent health signal |
| --- | --- | --- | --- |
| backend | 0.0.0.0:8080 | 127.0.0.1 on BACKEND_PORT, default 8080 | BusyBox wget requests GET /healthz. Process liveness only. |
| frontend | 0.0.0.0:3000 | 127.0.0.1 on FRONTEND_PORT, default 3000 | Node fetch requires HTTP 200 on the Overview route. |
| postgres | 5432 | No published port | pg_isready checks whether the TCP server accepts connections. |

Only the backend receives APP_ENV and LOG_LEVEL. Only PostgreSQL receives POSTGRES_DB and POSTGRES_USER (both default to specforge) and POSTGRES_PASSWORD. This is a local initialization role with administrative privileges. Future application access requires its own least-privilege design.

Each health check runs every ten seconds with a five-second timeout. The backend and frontend allow five retries after startup periods of five and fifteen seconds respectively. PostgreSQL allows six retries with twenty seconds of startup grace. Health checks do not gate unrelated services.

## PostgreSQL storage

The [official PostgreSQL 18 image](https://hub.docker.com/_/postgres) stores PGDATA at `/var/lib/postgresql/18/docker`. Mount the project-scoped `postgres-data` volume at `/var/lib/postgresql`. The entrypoint initializes an empty volume and handles permissions before starting PostgreSQL. Changing environment variables later does not rename a database or reset credentials on existing storage. Keep the same Compose project name to reuse the same volume. Plan a migration before any major upgrade.

Check authentication and query execution separately from pg_isready. This command uses service DNS over TCP, reads the credential inside the database container and prints only query results.

```sh
docker compose exec -T postgres sh -ec 'PGPASSWORD="$POSTGRES_PASSWORD" psql -X -w -h postgres -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "SELECT 1, current_database(), current_user"'
```

## Image maintenance

The [image decision](adr/0002-technology-stack.md) records version and runtime choices. Exact multi-platform index pins live in the [backend Dockerfile](../backend/Dockerfile), [frontend Dockerfile](../frontend/Dockerfile) and [Compose file](../docker-compose.yml). The [verification record](testing-strategy.md) includes the outstanding PostgreSQL image findings. This configuration is for isolated local development only.

## Troubleshooting

- For a port conflict, leave the existing process alone. Change only BACKEND_PORT or FRONTEND_PORT to an unused decimal port in the root file and rerun up. Host addresses are fixed in Compose.
- If Docker is unavailable, check `docker version` and the selected Docker context. For unhealthy services, inspect `docker compose logs --tail 100 SERVICE` with the relevant service name. Review logs before sharing.
- An unexpected empty database can mean a different Compose project name. Check `docker volume ls` and the original configuration before making changes.
- On Apple Silicon, Docker selects ARM64 from the pinned indexes. On x86-64 it selects AMD64. Rebuild on the target platform. Never copy host node_modules into a Linux image.
- For native commands and prerequisites see the [README](../README.md). Stop Compose or choose distinct ports before running native servers in parallel.
