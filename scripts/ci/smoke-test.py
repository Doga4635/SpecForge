"""Read-only checks for a running SpecForge Compose project."""

import http.client
import json
import subprocess
from html.parser import HTMLParser
from urllib.parse import urlsplit


def require(condition, message):
    if not condition:
        raise SystemExit(message)


def docker(*args):
    return subprocess.check_output(["docker", *args], text=True, timeout=20).strip()


def check_service(name, port=None):
    cid = docker("compose", "ps", "-q", name)
    require(cid, f"{name} is missing")
    # Never print inspection data. The database environment contains a secret.
    info = json.loads(docker("inspect", cid))[0]
    host = info["HostConfig"]
    mounts = info["Mounts"]
    ports = info["NetworkSettings"]["Ports"]
    require(info["State"]["Health"]["Status"] == "healthy", f"{name} unhealthy")
    require(not host["Privileged"] and host["NetworkMode"] != "host", f"{name} isolation")
    require(all(m["Type"] != "bind" and "docker.sock" not in m["Destination"]
                for m in mounts), f"{name} unexpected mount")
    if name == "postgres":
        require(not any(ports.values()), "PostgreSQL is published")
        project = info["Config"]["Labels"]["com.docker.compose.project"]
        require(any(m["Type"] == "volume" and m["Name"] == project + "_postgres-data"
                    and m["Destination"] == "/var/lib/postgresql" for m in mounts),
                "Missing project database volume")
        return

    require(host["ReadonlyRootfs"] and "ALL" in (host["CapDrop"] or []),
            f"{name} requires read-only root and dropped capabilities")
    status = docker("exec", cid, "cat", "/proc/1/status")
    fields = dict(line.split(":", 1) for line in status.splitlines() if ":" in line)
    require(int(fields["Uid"].split()[1]) != 0 and int(fields["CapEff"], 16) == 0
            and int(fields["NoNewPrivs"]) == 1, f"{name} process privileges")
    bindings = ports.get(f"{port}/tcp")
    require(bindings and len(bindings) == 1 and bindings[0]["HostIp"] == "127.0.0.1"
            and sum(bool(p) for p in ports.values()) == 1, f"{name} port exposure")
    return int(bindings[0]["HostPort"])


def request(port, path, expected=200, method="GET"):
    conn = http.client.HTTPConnection("127.0.0.1", port, timeout=5)
    try:
        conn.request(method, path)
        response = conn.getresponse()
        require(response.status == expected, f"{method} {path} returned {response.status}")
        return response.headers.get_content_type(), response.read(4 * 1024 * 1024)
    finally:
        conn.close()


class Assets(HTMLParser):
    def __init__(self):
        super().__init__()
        self.paths = set()

    def handle_starttag(self, tag, attrs):
        for key, value in attrs:
            if key in ("href", "src") and value and value.startswith("/_next/static/"):
                self.paths.add(value)


def main():
    api = check_service("backend", 8080)
    web = check_service("frontend", 3000)
    check_service("postgres")
    print("Health, runtime isolation, storage and ports verified")

    media, body = request(api, "/healthz")
    require(media == "application/json" and json.loads(body) == {"status": "ok"},
            "Unexpected health response or additional fields")
    request(api, "/missing", 404)
    request(api, "/healthz", 405, "POST")

    media, body = request(web, "/")
    require(media == "text/html" and b"Welcome to SpecForge" in body, "Missing Overview")
    assets = Assets()
    assets.feed(body.decode())
    require(any(urlsplit(p).path.endswith((".css", ".js")) for p in assets.paths),
            "No Next.js styles or scripts")
    for path in sorted(assets.paths):
        media, body = request(web, path)
        require(body and media != "text/html", "Invalid static asset")
    print(f"API, Overview and {len(assets.paths)} static resources verified")

    result = docker("compose", "exec", "-T", "postgres", "sh", "-ec", """
        export PGCONNECT_TIMEOUT=5 PGPASSWORD="$POSTGRES_PASSWORD"
        psql -XAtw -v ON_ERROR_STOP=1 -h postgres -U "$POSTGRES_USER" -d "$POSTGRES_DB" \
            -c 'SELECT 1' -c 'SELECT current_database()'
        printf '%s\\n' "$POSTGRES_DB"
    """).splitlines()
    require(len(result) == 3 and result[0] == "1" and result[1] == result[2],
            "Unexpected TCP database result")
    print("PostgreSQL TCP authentication, SELECT 1 and database verified")


if __name__ == "__main__":
    main()
