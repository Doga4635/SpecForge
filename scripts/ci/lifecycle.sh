#!/usr/bin/env bash
# This disruptive test is restricted to a disposable Actions project.
set -euo pipefail
[[ ${COMPOSE_PROJECT_NAME:-} =~ ^sf-ci-[0-9]+-[0-9]+$ && ( ${GITHUB_ACTIONS:-} == true || ${SPECFORGE_DISPOSABLE:-} == 1 ) ]] || {
    echo "Refusing to stop a non-CI project" >&2
    exit 1
}

started=$(date -u +%Y-%m-%dT%H:%M:%SZ)
docker compose stop
for service in backend frontend postgres; do
    id=$(docker compose ps -aq "$service")
    status=$(docker inspect --format '{{.State.Status}}:{{.State.ExitCode}}:{{.State.OOMKilled}}' "$id")
    echo "$service $status"
    case "$service:$status" in
        backend:exited:0:false|postgres:exited:0:false|frontend:exited:143:false|frontend:exited:0:false) ;;
        *) exit 1 ;;
    esac
done
# Next.js uses 143 for SIGTERM. The Go API must have drained before Docker's SIGKILL.
docker compose logs --tail=40 --since "$started" --no-color backend | grep -F '"msg":"HTTP server stopped"' > /dev/null
make docker-up
make smoke-test
