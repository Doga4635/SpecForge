#!/usr/bin/env bash
# Scan only the local IDs of the created services. Keep raw metadata out of artifacts.
set -euo pipefail
reports=${1:?Provide a new report directory}
mkdir "$reports"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
flags=(--disable-telemetry --skip-version-check --no-progress)
trivy image "${flags[@]}" --download-db-only
trivy version --format json > "$reports/scanner.json"
jq -e '.Version == "0.77.0" and .VulnerabilityDB.UpdatedAt != null' "$reports/scanner.json"

scan() {
    local name=$1 cid image arch manifest expected config
    local -a source
    cid=$(docker compose ps -aq "$name")
    image=$(docker inspect --format '{{.Image}}' "$cid")
    arch=$(docker image inspect --format '{{.Architecture}}' "$image")
    source=(--image-src docker "$image")
    expected=$image
    # A multi-platform index can default to the host variant under emulation.
    # Older engines with a single-platform store lack the manifest descriptor.
    if manifest=$(docker inspect --format '{{json .ImageManifestDescriptor}}' "$cid" 2>/dev/null) &&
        [[ $manifest != null && $(jq -r '.platform.architecture' <<< "$manifest") != "$arch" ]]; then
        arch=$(jq -er '.platform.architecture' <<< "$manifest")
        manifest=$(jq -er '.digest' <<< "$manifest")
        [[ $manifest =~ ^sha256:[0-9a-f]{64}$ ]]
        docker image save --platform "linux/$arch" -o "$work/$name.tar" "$image"
        config=$(tar -xOf "$work/$name.tar" "blobs/sha256/${manifest#sha256:}")
        expected=$(jq -er '.config.digest' <<< "$config")
        source=(--input "$work/$name.tar" --platform "linux/$arch")
    fi
    if [[ ${GITHUB_ACTIONS:-} == true && "$arch" != amd64 ]]; then
        echo "Unexpected hosted image architecture: $arch" >&2
        exit 1
    fi
    trivy image "${flags[@]}" --scanners vuln --offline-scan \
        --skip-db-update --ignorefile '' --format json --output "$work/$name.json" "${source[@]}"
    jq -e --arg id "$expected" --arg image "$image" --arg arch "$arch" '
        if .Metadata.ImageID != $id or .Metadata.ImageConfig.architecture != $arch
           or (.Results | length) == 0 then error("Missing results or image mismatch") else
        {image: $image, scannedID: $id, architecture: $arch, digests: .Metadata.RepoDigests,
         findings: [.Results[] | .Target as $target | .Vulnerabilities[]? |
            {target: $target, VulnerabilityID, Severity, PkgName, InstalledVersion,
             FixedVersion, PrimaryURL, DataSource, SeveritySource}]} |
        .counts = (.findings | group_by(.Severity) | map({key: .[0].Severity, value: length}) | from_entries)
        end' "$work/$name.json" > "$reports/$name.json"
    echo "$name ($arch) $image"
    jq -c '.counts' "$reports/$name.json"
}

failed=0
for service in backend frontend postgres; do
    # Run each scan with errexit intact even when another scan fails.
    set +e
    (set -e; scan "$service")
    rc=$?
    set -e
    if ((rc != 0)); then
        echo "Scanner failed for $service (exit $rc)" >&2
        failed=1
    fi
done
if ((failed)); then exit 1; fi
jq -e -s 'all(.[]; (.counts.CRITICAL // 0) + (.counts.HIGH // 0) == 0)' \
    "$reports"/{backend,frontend,postgres}.json || {
    echo "High or critical image findings. Review the reports." >&2
    exit 2
}
