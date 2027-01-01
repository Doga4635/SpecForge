#!/usr/bin/env bash
set -euo pipefail
diagnose=scripts/ci/diagnose.sh
# Exact output also rejects reflected service prefixes and workflow commands.
result=$(bash "$diagnose" classify <<'LOG'
::warning:: Authorization: Bearer test-secret
postgres://user:test-secret@host/db
POSTGRES_PASSWORD=test-secret
test-secret Error loading shared library libatomic.so.1: test-secret
Error relocating /secret/node: __atomic_compare_exchange: symbol not found
Cannot find module 'test-secret'
LOG
)
[[ $result == $'Missing libatomic.so.1\nDynamic linker symbol failure\nNode module missing' ]]

docker() {
    echo "exec format error ::error::test-secret" >&2
    return 127
}
export -f docker
if result=$(bash "$diagnose" preflight 2>&1); then
    exit 1
else
    [[ $? == 127 && $result == "Executable format mismatch" ]]
fi
echo "Diagnostic filtering and preflight failure verified"

docker() {
    case $1 in
        compose) echo fixture ;;
        inspect)
            case $3 in
                *Architecture*) echo amd64 ;;
                *State.Error*) echo "permission denied test-secret" ;;
                *) echo "state=exited exit=127 oom=false health= image=sha256:fixture" ;;
            esac ;;
        logs)
            echo "Authorization: Bearer test-secret"
            echo "Error loading shared library libatomic.so.1: test-secret" >&2
            echo "::error::postgres://user:test-secret@host/db"
            ;;
    esac
}
export -f docker
result=$(bash "$diagnose" 2>&1)
[[ $result != *test-secret* && $result != *::error::* ]]
[[ $result == *"exit=127"* && $result == *"Missing libatomic.so.1"* && $result == *"Permission denied"* ]]
echo "Container diagnostics verified"
