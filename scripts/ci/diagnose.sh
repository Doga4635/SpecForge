#!/usr/bin/env bash
# Never echo log fragments, daemon errors, command arguments or environment.
set -euo pipefail

classify() {
    LC_ALL=C awk '
        /Error loading shared library libatomic[.]so[.]1:/ { atomic=1 }
        /Error loading shared library|error while loading shared libraries/ { library=1 }
        /Error relocating|symbol not found/ { relocation=1 }
        /exec format error/ { format=1 }
        /executable file not found|node: not found|no such file or directory/ { executable=1 }
        /Permission denied|permission denied/ { denied=1 }
        /Cannot find module|MODULE_NOT_FOUND/ { module=1 }
        END {
            if (atomic) print "Missing libatomic.so.1"
            else if (library) print "Shared library unavailable"
            if (relocation) print "Dynamic linker symbol failure"
            if (format) print "Executable format mismatch"
            if (executable) print "Executable, interpreter or file missing"
            if (denied) print "Permission denied"
            if (module) print "Node module missing"
        }'
}

case ${1:-} in
    classify) classify; exit ;;
    preflight)
        # pipefail preserves a failing Docker/Node exit even after filtering.
        docker compose run --rm --no-deps -T frontend node --version 2>&1 |
            head -c 65536 | classify
        echo "Frontend Node startup passed"
        exit ;;
esac

for service in backend frontend postgres; do
    echo "$service"
    if ! id=$(docker compose ps -aq "$service" 2>/dev/null) || [[ -z $id ]]; then
        echo "Container unavailable"
        continue
    fi
    docker inspect --format 'state={{.State.Status}} exit={{.State.ExitCode}} oom={{.State.OOMKilled}} health={{if .State.Health}}{{.State.Health.Status}}{{end}} image={{.Image}}' "$id" 2>/dev/null ||
        echo "State unavailable"
    if arch=$(docker inspect --format '{{.ImageManifestDescriptor.Platform.Architecture}}' "$id" 2>/dev/null) &&
        [[ $arch == amd64 || $arch == arm64 ]]; then
        echo "architecture=$arch"
    elif image=$(docker inspect --format '{{.Image}}' "$id" 2>/dev/null); then
        docker image inspect --format 'architecture={{.Architecture}}' "$image" 2>/dev/null |
            grep -Ex 'architecture=(amd64|arm64)' || echo "Architecture unavailable"
    fi
    docker inspect --format '{{.State.Error}}' "$id" 2>/dev/null | head -c 4096 | classify ||
        echo "Daemon error unavailable or truncated"
    docker logs --tail 40 "$id" 2>&1 | head -c 65536 | classify ||
        echo "Logs unavailable or truncated"
done
