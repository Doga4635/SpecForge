# PostgreSQL image review

See the [Task 007 decision table](#decision-table) for the current recommendations.

## Task 005 baseline

**Open gate. No exceptions approved.** This is the Linux ARM64 inventory from 2026-12-31 for `postgres:18-alpine@sha256:8b91ad9fee480dd9c050dd82285299bd6922db2a7cf19afb00fdb936ec561ce5` (PostgreSQL 18.7). Recheck the hosted AMD64 reports before making decisions. A different architecture, advisory snapshot or severity source can change the result.

## Evidence and scope

- Trivy 0.77.0 with its 2026-12-31 07:08 UTC database reported 1 critical, 32 high, 38 medium, 7 low and 1 unknown package findings. It uses Alpine SecDB and the Go vulnerability database, with severity overrides where available. The same BusyBox advisory affects three reported packages. Count those separately in scan totals.
- A fresh Docker Scout 1.28.0 SARIF scan of the same tag and pin reproduced the historical 4 critical, 33 high, 26 medium and 3 low results. The SARIF rules did not expose a database timestamp. Its high and critical findings were all attributed to Go stdlib. Do not combine totals from different scanners.
- The union below covers all 44 distinct IDs rated high or critical by either scanner. The linked Go advisories or Aqua entry identify affected code. Fix is the first stable fixed version listed by Trivy, not necessarily a supported version to deploy. Go fixes require a rebuilt upstream utility. Changing the API toolchain does not update it.
- The [official entrypoint](https://github.com/docker-library/postgres/blob/5f4fd2610c1a678ef1bc7ec2962e39f32d895387/18/alpine3.25/docker-entrypoint.sh) invokes [gosu](https://github.com/tianon/gosu/blob/1.20/main.go) when dropping privileges. The local entrypoint and `go version -m` on its extracted binary confirmed gosu 1.20, Go 1.24.6, CGO_ENABLED=0 and x/sys v0.1.0. PostgreSQL itself does not process SQL via that helper.
- Every Go row below applies to **stdlib v1.24.6 in /usr/local/bin/gosu**. A govulncheck 1.11.0 binary symbol scan (Go DB dated December 16) reported no affected function matches. Binary analysis cannot prove absence of risk. Some advisories may be newer than its snapshot. Version detections can overstate reachability without being false package matches.
- **Absent** means no affected package match in that binary analysis and no corresponding protocol or parsing step identified in the privilege switch. **OS** means the os package is present but affected os.Root functions were not matched. **Windows** is platform-inapplicable on the scanned Linux image. **CGo** needs the resolver excluded by the recorded build setting. These are triage conclusions, not waivers.
- **FTP** applies to busybox, busybox-binsh and ssl_client at 1.38.0-r9. Trivy relates each to BusyBox source. No FTP resume operation was identified in the container startup or checks. The API health probe uses local HTTP without resume. The shell and SSL package rows do not establish three independent execution paths. Recheck if usage changes. The same advisory blocked both Task 005 application images.

## High and critical findings

| Advisory | Trivy | Scout | Fix | Component and prerequisite | Evidence |
| --- | --- | --- | --- | --- | --- |
| [CVE-2025-58187](https://pkg.go.dev/vuln/GO-2025-4007) | Medium | High | 1.24.9 | X.509 name constraint matching over a certificate chain | Absent |
| [CVE-2025-58188](https://pkg.go.dev/vuln/GO-2025-4013) | Medium | High | 1.24.8 | X.509 verification of a DSA public key | Absent |
| [CVE-2025-61723](https://pkg.go.dev/vuln/GO-2025-4009) | Medium | High | 1.24.8 | PEM decoding of malformed data | Absent |
| [CVE-2025-61725](https://pkg.go.dev/vuln/GO-2025-4006) | Medium | High | 1.24.8 | Mail address parsing with domain literals | Absent |
| [CVE-2025-61726](https://pkg.go.dev/vuln/GO-2026-4341) | High | High | 1.24.12 | URL query parsing with many parameters | Absent |
| [CVE-2025-61729](https://pkg.go.dev/vuln/GO-2025-4155) | High | High | 1.24.11 | X.509 hostname error formatting for an untrusted certificate | Absent |
| [CVE-2025-68121](https://pkg.go.dev/vuln/GO-2026-4337) | Critical | Critical | 1.24.13 | TLS session resumption after client or root CA configuration changes | Absent |
| [CVE-2026-111943](https://pkg.go.dev/vuln/GO-2026-6809) | High | Medium | 1.26.10 | X.509 chain validation involving a distrusted intermediate | Absent |
| [CVE-2026-124747](https://avd.aquasec.com/nvd/cve-2026-124747) | High | — | 1.38.0-r12 | BusyBox wget resuming FTP transfer with inconsistent remote size | FTP |
| [CVE-2026-25679](https://pkg.go.dev/vuln/GO-2026-4601) | High | High | 1.25.8 | URL parser handling IPv6 authority syntax | Absent |
| [CVE-2026-27145](https://pkg.go.dev/vuln/GO-2026-5037) | High | Medium | 1.25.11 | X.509 candidate hostname processing | Absent |
| [CVE-2026-32280](https://pkg.go.dev/vuln/GO-2026-4947) | High | High | 1.25.9 | X.509 chain construction with numerous candidate issuers | Absent |
| [CVE-2026-32281](https://pkg.go.dev/vuln/GO-2026-4946) | High | High | 1.25.9 | X.509 policy validation on a complex certificate chain | Absent |
| [CVE-2026-32283](https://pkg.go.dev/vuln/GO-2026-4870) | High | High | 1.25.9 | TLS 1.3 processing peer key updates | Absent |
| [CVE-2026-33811](https://pkg.go.dev/vuln/GO-2026-4981) | High | High | 1.25.10 | CGo CNAME resolver handling long responses | CGo |
| [CVE-2026-33814](https://pkg.go.dev/vuln/GO-2026-4918) | High | High | 1.25.10 | HTTP/2 transport processing peer frame settings | Absent |
| [CVE-2026-33818](https://pkg.go.dev/vuln/GO-2026-5972) | High | High | 1.25.13 | ASN.1 decoder handling deeply nested structures | Absent |
| [CVE-2026-39820](https://pkg.go.dev/vuln/GO-2026-4986) | High | High | 1.25.10 | Mail parser processing complex comments | Absent |
| [CVE-2026-39821](https://pkg.go.dev/vuln/GO-2026-5026) | High | Critical | 1.25.13 | IDNA conversion of Punycode labels | Absent |
| [CVE-2026-39822](https://pkg.go.dev/vuln/GO-2026-4970) | High | High | 1.25.12 | Unix os.Root opening symlinks with a trailing slash | OS |
| [CVE-2026-39836](https://pkg.go.dev/vuln/GO-2026-4971) | High | High | 1.25.10 | Windows network lookup with a NUL in its input | Windows |
| [CVE-2026-42499](https://pkg.go.dev/vuln/GO-2026-4977) | High | High | 1.25.10 | Mail parser processing complex phrases | Absent |
| [CVE-2026-42504](https://pkg.go.dev/vuln/GO-2026-5038) | High | High | 1.25.11 | MIME decoder processing many encoded words | Absent |
| [CVE-2026-56853](https://pkg.go.dev/vuln/GO-2026-6089) | High | High | 1.25.13 | HTTP server detecting cleartext HTTP/2 during header timeout | Absent |
| [CVE-2026-56857](https://pkg.go.dev/vuln/GO-2026-6604) | Low | Critical | 1.26.9 | Windows os.Root creating directories through junctions | Windows |
| [CVE-2026-56858](https://pkg.go.dev/vuln/GO-2026-6091) | High | Medium | 1.25.13 | HTML template engine tracking JavaScript regexp contexts | Absent |
| [CVE-2026-56859](https://pkg.go.dev/vuln/GO-2026-6088) | High | High | 1.25.13 | XML decoder processing recursive elements | Absent |
| [CVE-2026-56860](https://pkg.go.dev/vuln/GO-2026-6218) | High | Medium | 1.25.13 | URL path resolution with many path segments | Absent |
| [CVE-2026-56862](https://pkg.go.dev/vuln/GO-2026-6090) | High | High | 1.25.13 | TLS post-handshake message processing | Absent |
| [CVE-2026-56866](https://pkg.go.dev/vuln/GO-2026-6605) | Medium | High | 1.26.9 | HTTP client handling rejected CONNECT with a body | Absent |
| [CVE-2026-78659](https://pkg.go.dev/vuln/GO-2026-6603) | Medium | High | 1.26.9 | HTTP/2 server tracking request trailers | Absent |
| [CVE-2026-78660](https://pkg.go.dev/vuln/GO-2026-6610) | Medium | High | 1.26.9 | HTTP/2 client handling malformed message framing | Absent |
| [CVE-2026-78663](https://pkg.go.dev/vuln/GO-2026-6612) | Medium | Critical | 1.26.9 | HTTP/2 server processing flow-control credits | Absent |
| [CVE-2026-78667](https://pkg.go.dev/vuln/GO-2026-6609) | High | High | 1.26.9 | HTTP file server handling many byte ranges | Absent |
| [CVE-2026-78669](https://pkg.go.dev/vuln/GO-2026-6611) | High | High | 1.26.9 | HTTP/2 peer changing initial stream window settings | Absent |
| [CVE-2026-94439](https://pkg.go.dev/vuln/GO-2026-6613) | Medium | High | 1.26.9 | HTTP server accepting a CONNECT request | Absent |
| [CVE-2026-94440](https://pkg.go.dev/vuln/GO-2026-6608) | Medium | High | 1.26.9 | MIME multipart parser processing long header lines | Absent |
| [CVE-2026-97031](https://pkg.go.dev/vuln/GO-2026-6607) | High | High | 1.26.9 | TLS server processing encrypted ClientHello extensions | Absent |
| [CVE-2026-97032](https://pkg.go.dev/vuln/GO-2026-6617) | Medium | High | 1.26.9 | Concurrent HPACK encoder use in HTTP/2 server | Absent |
| [CVE-2026-97044](https://pkg.go.dev/vuln/GO-2026-7051) | High | High | 1.26.12 | HTTP hostname conversion handling long Unicode labels | Absent |
| [CVE-2026-97047](https://pkg.go.dev/vuln/GO-2026-7052) | Medium | High | 1.26.12 | Reverse proxy forwarding numerous trailers | Absent |
| [CVE-2026-97048](https://pkg.go.dev/vuln/GO-2026-7037) | High | High | 1.26.12 | HTTP or multipart media type parsing | Absent |
| [CVE-2026-97049](https://pkg.go.dev/vuln/GO-2026-7039) | High | Medium | 1.26.12 | Multipart parser retaining Content-Disposition data | Absent |
| [CVE-2026-97053](https://pkg.go.dev/vuln/GO-2026-7049) | High | Low | 1.26.12 | HTTP/2 pooling through an HTTPS proxy | Absent |

## Official alternatives and disposition

At review time 18-alpine3.25 and 18.7-alpine resolved to the same index as 18-alpine. The cached 18-bookworm image (index starting d010eedf02d9) reported 4 critical and 132 high package findings with the same Trivy snapshot. The 18-bookworm, 18-trixie and 18-alpine3.24 metadata all declared gosu 1.20. The latter two were metadata checks only. The current alpine:3.25 tag still matched the application runtime pin. Tag metadata alone cannot prove that the binary toolchain is the same. Changing libc or locale behavior also requires a storage compatibility review.

No verified drop-in replacement resolved the blocking set. Keep the approved storage and initialization model. Monitor official Alpine rebuilds for BusyBox 1.38.0-r12 or later and a gosu rebuild with a supported patched Go version. Compare the exact candidates on both architectures, repeat the symbol check and smoke tests, then propose a reviewed digest update. Until then the [security policy](security-exceptions.md) blocks acceptance. Local-only publication reduces some exposure but cannot exclude threats from other services, mounted data or future configuration.

## Task 006 proposed exceptions

**Proposed only, all blocking.** Each cell in the two proposal columns below is a separate record for one package finding and one Linux manifest of the PostgreSQL 18.7 index above. Shared fields below apply to each record. The linked advisory, prerequisite and symbol evidence in the [review table](#high-and-critical-findings) are incorporated by CVE. Scout-only elevations are outside this gate.

- ARM64 (A) manifest `sha256:b9b4c4309aca6f72bd8a820ebfd61a03fe45a1362d54c79e79aa11145ecf1fd1`. AMD64 (X) manifest `sha256:e36f9d7e8a6e720033ec2c0e2592d0bcbdd805a9dc76f03345ff107388c4af79`.
- Proposed 2026-12-31 for isolated foundation checks only. Review by 2027-01-07 and expire 2027-01-21 UTC or earlier on evidence changes. Proposed accountable owner Doga4635. Track in [PR #1](https://github.com/Doga4635/SpecForge/pull/1). Approval date and link absent. Require owner confirmation and a tracking issue before activation.
- Evidence from the [Task 006 scans](testing-strategy.md#task-006-verification) and both extracted binaries. Trivy 0.77.0, DB 2026-12-31 07:08 UTC, Go vulnerability database for stdlib and [Alpine SecDB](https://secdb.alpinelinux.org/v3.25/main.json) for BusyBox. Both reports agree on every blocking package, version and severity. Obtain fresh hosted evidence before any approval.
- Both gosu binaries are statically linked v1.20.0 with Go 1.24.6, x/sys v0.1.0 and CGO disabled. govulncheck binary mode found zero affected symbols on each, with three package and 61 module notices. Its December 16 snapshot and static analysis cannot exclude missed calls. Only the startup privilege switch was identified. A missed reachable parser or protocol could exhaust resources, bypass validation or compromise privileged startup. In particular the critical TLS issue requires session resumption across configuration changes, absent from the observed startup path.
- All three BusyBox rows require the FTP resume path described above. No such operation occurs in initialization, health checks or SQL probes. Future scripts or peer-controlled transfers could expose file integrity or availability risks. Reassess before any new use.
- Tested controls for each record include no published database port, project-specific storage, TCP password authentication and disposable teardown. Peers still have network access. No hostile workloads or production data are in scope. For each Go row require a patched upstream gosu rebuild. For each Alpine row require a fixed official database image. Repeat both scans, symbol analysis, storage and lifecycle checks before changing the digest. The 18-alpine pin still matches upstream. Rechecked 18-alpine3.24, 18-alpine3.25 and 18-trixie AMD64 metadata all declare gosu 1.20. This alone cannot establish binary equivalence or remediation. Retain the existing locale and volume layout.

| A | X | Advisory | Package | Installed | Fixed versions reported | Trivy |
| --- | --- | --- | --- | --- | --- | --- |
| A01 | X01 | CVE-2025-61726 | stdlib | v1.24.6 | 1.24.12, 1.25.6 | HIGH |
| A02 | X02 | CVE-2025-61729 | stdlib | v1.24.6 | 1.24.11, 1.25.5 | HIGH |
| A03 | X03 | CVE-2025-68121 | stdlib | v1.24.6 | 1.24.13, 1.25.7, 1.26.0-rc.3 | CRITICAL |
| A04 | X04 | CVE-2026-111943 | stdlib | v1.24.6 | 1.26.10, 1.27.3 | HIGH |
| A05 | X05 | CVE-2026-124747 | busybox | 1.38.0-r9 | 1.38.0-r12 | HIGH |
| A06 | X06 | CVE-2026-124747 | busybox-binsh | 1.38.0-r9 | 1.38.0-r12 | HIGH |
| A07 | X07 | CVE-2026-124747 | ssl_client | 1.38.0-r9 | 1.38.0-r12 | HIGH |
| A08 | X08 | CVE-2026-25679 | stdlib | v1.24.6 | 1.25.8, 1.26.1 | HIGH |
| A09 | X09 | CVE-2026-27145 | stdlib | v1.24.6 | 1.25.11, 1.26.4 | HIGH |
| A10 | X10 | CVE-2026-32280 | stdlib | v1.24.6 | 1.25.9, 1.26.2 | HIGH |
| A11 | X11 | CVE-2026-32281 | stdlib | v1.24.6 | 1.25.9, 1.26.2 | HIGH |
| A12 | X12 | CVE-2026-32283 | stdlib | v1.24.6 | 1.25.9, 1.26.2 | HIGH |
| A13 | X13 | CVE-2026-33811 | stdlib | v1.24.6 | 1.25.10, 1.26.3 | HIGH |
| A14 | X14 | CVE-2026-33814 | stdlib | v1.24.6 | 1.25.10, 1.26.3 | HIGH |
| A15 | X15 | CVE-2026-33818 | stdlib | v1.24.6 | 1.25.13, 1.26.6, 1.27.0-rc.3 | HIGH |
| A16 | X16 | CVE-2026-39820 | stdlib | v1.24.6 | 1.25.10, 1.26.3 | HIGH |
| A17 | X17 | CVE-2026-39821 | stdlib | v1.24.6 | 1.25.13, 1.26.6, 1.27.0-rc.3 | HIGH |
| A18 | X18 | CVE-2026-39822 | stdlib | v1.24.6 | 1.25.12, 1.26.5, 1.27.0-rc.2 | HIGH |
| A19 | X19 | CVE-2026-39836 | stdlib | v1.24.6 | 1.25.10, 1.26.3 | HIGH |
| A20 | X20 | CVE-2026-42499 | stdlib | v1.24.6 | 1.25.10, 1.26.3 | HIGH |
| A21 | X21 | CVE-2026-42504 | stdlib | v1.24.6 | 1.25.11, 1.26.4 | HIGH |
| A22 | X22 | CVE-2026-56853 | stdlib | v1.24.6 | 1.25.13, 1.26.6, 1.27.0-rc.3 | HIGH |
| A23 | X23 | CVE-2026-56858 | stdlib | v1.24.6 | 1.25.13, 1.26.6, 1.27.0-rc.3 | HIGH |
| A24 | X24 | CVE-2026-56859 | stdlib | v1.24.6 | 1.25.13, 1.26.6, 1.27.0-rc.3 | HIGH |
| A25 | X25 | CVE-2026-56860 | stdlib | v1.24.6 | 1.25.13, 1.26.6, 1.27.0-rc.3 | HIGH |
| A26 | X26 | CVE-2026-56862 | stdlib | v1.24.6 | 1.25.13, 1.26.6, 1.27.0-rc.3 | HIGH |
| A27 | X27 | CVE-2026-78667 | stdlib | v1.24.6 | 1.26.9, 1.27.2 | HIGH |
| A28 | X28 | CVE-2026-78669 | stdlib | v1.24.6 | 1.26.9, 1.27.2 | HIGH |
| A29 | X29 | CVE-2026-97031 | stdlib | v1.24.6 | 1.26.9, 1.27.2 | HIGH |
| A30 | X30 | CVE-2026-97044 | stdlib | v1.24.6 | 1.26.12, 1.27.5 | HIGH |
| A31 | X31 | CVE-2026-97048 | stdlib | v1.24.6 | 1.26.12, 1.27.5 | HIGH |
| A32 | X32 | CVE-2026-97049 | stdlib | v1.24.6 | 1.26.12, 1.27.5 | HIGH |
| A33 | X33 | CVE-2026-97053 | stdlib | v1.24.6 | 1.26.12, 1.27.5 | HIGH |

## Task 007 owner review

**2027-01-01 · Keep the pin and block Phase 2. No approvals.** The [hosted report](testing-strategy.md#task-007-hosted-verification) contains 66 Go findings in gosu and 13 Alpine package findings. None was attributed to the PostgreSQL server. This package scan cannot establish server safety. Of the 46 nonblocking rows, 36 concern gosu, nine concern BusyBox and one is unknown severity for krb5-libs 1.22.4-r0 (CVE-2026-155441, fix 1.22.5-r0). Recheck all three groups at the next image refresh, including Kerberos usage before enabling it.

Matched the hosted Critical and High rows one-to-one against X01–X33 by CVE, package, installed version, full fixed-version string and severity. No missing, duplicate or extra blockers. Verified the targets and advisory feeds. All 30 stdlib rows match the linked Go advisory aliases and fixed versions, and [Alpine SecDB](https://secdb.alpinelinux.org/v3.25/main.json) confirms the r12 fix for the three BusyBox source-package matches. Hosted SeveritySource is NVD for X03, X11–X14, X16 and X19 and null for the other blockers. Preserve Trivy's ratings even when the severity provider is unspecified.

Both pinned Linux manifests were checked against the registry and their config hashes. The ARM64 config is `sha256:cb8dc84633e5a0f034bb1343c88abd04152b082cbd96c654ff155fdf94db0af6`. On both platforms `go version -m` confirmed gosu 1.20.0, Go 1.24.6 and CGO disabled. Repeating govulncheck 1.11.0 binary analysis returned zero symbol matches, three package and 61 module notices each. Its DB still reports 2026-12-16 21:59 UTC. It may miss newer advisories or code paths.

### Critical TLS finding

**A03 and X03 · CVE-2025-68121 · Do not accept.** [GO-2026-4337](https://pkg.go.dev/vuln/GO-2026-4337) describes resuming a prior TLS session after RootCAs or ClientCAs changed, for example through cloned or dynamically selected configurations. A peer that should now fail authentication could be accepted. Both binaries embed the affected version. Fixed releases include 1.24.13 and 1.25.7. Require an upstream rebuild on a supported line covering all advisories.

The extracted entrypoints run `exec gosu postgres "$BASH_SOURCE" "$@"` during root startup. [gosu 1.20](https://github.com/tianon/gosu/blob/1.20/main.go) switches user, resolves the command and replaces itself with that process. No session cache, trust change or TLS exchange was identified in that path. Subsequent database connections go to PostgreSQL. The application Go patch cannot repair this binary. Exposure looks limited, but the authentication impact, privileged invocation and incomplete binary coverage warrant a patched helper and fresh scans before clearance.

### Decision table

Each row below supplements the [exact records](#task-006-proposed-exceptions) and [per-CVE prerequisites](#high-and-critical-findings). A and X remain independent decisions limited to their respective manifests, installed versions and disposable foundation checks. All 66 remain proposed and blocking. Keep review by **2027-01-07** to check the next weekly run and upstream releases. Keep **2027-01-21 UTC** as the outer cutoff for every row, with no extension. Discard earlier on any scope or evidence change. Neither date grants permission.

| ARM64 / AMD64 IDs | Finding and remaining risk | Owner recommendation |
| --- | --- | --- |
| A03 / X03 | TLS authentication failure described above | Not recommended for acceptance |
| A13 / X13 | CVE-2026-33811 needs the cgo CNAME resolver. Both builds disable cgo. A different build could crash on a long DNS response. | Reasonable candidate for temporary acceptance |
| A19 / X19 | CVE-2026-39836 needs Windows network lookup. Both binaries target Linux. A platform change would invalidate the assessment. | Reasonable candidate for temporary acceptance |
| A05, A06, A07 / X05, X06, X07 | CVE-2026-124747 affects busybox, busybox-binsh and ssl_client respectively. No startup FTP resume, but a future script could corrupt files. | Requires additional evidence. Check all permitted scripts and applet use before reconsidering. |
| A18 / X18 | CVE-2026-39822 involves Unix os.Root and a trailing slash on a symlink. The os package and filesystem access are present. A missed path could escape directory confinement. | Requires additional evidence. Trace privilege setup and file operations against the affected API. |
| A02, A04, A09–A12, A17, A26, A29 / X02, X04, X09–X12, X17, X26, X29 | No certificate, IDNA or TLS peer processing identified. A missed path could bypass validation or exhaust resources. | Requires additional evidence. Check the linked verification and handshake APIs against current binary data. |
| A14, A22, A27, A28, A30–A33 / X14, X22, X27, X28, X30–X33 | No HTTP server, client or proxy pool identified. Residual risks include stalls, memory pressure and disclosure to an HTTPS proxy after connection reuse. | Requires additional evidence. Confirm absence of HTTP transports, listeners and multipart processing across startup dependencies. |
| A01, A08, A15, A16, A20, A21, A23–A25 / X01, X08, X15, X16, X20, X21, X23–X25 | No URL, ASN.1, mail, MIME, HTML template or XML input identified. Missed parsers could misinterpret authorities, escape output incorrectly or exhaust resources. | Requires additional evidence. Map startup arguments, environment and file inputs to the listed parsers. |

Prefer waiting for fixes even for the four candidates. Accepting those alone would still leave 31 blockers per platform. No blanket decision, ignore file or enforcement change is proposed.

### Alpine warning

All three hosted scans warned that 3.25 was missing from the EOL list. [Trivy 0.77.0's Alpine detector](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/detector/ospkg/alpine/alpine.go) ends its lifecycle table at 3.24. [Alpine's release schedule](https://alpinelinux.org/releases/) lists 3.25 from 2026-12-03 with support ending 2028-11-01. Lifecycle detection and package advisory matching are separate. The report includes 3.25 SecDB findings, but coverage and feed lag remain limitations. Keep the warning visible, check upstream support independently and recheck the table at the next reviewed scanner update.

### Official image comparison on 2027-01-01

After five-minute mirror and GHCR timeouts, checksum-verified Trivy 0.77.0 downloaded the DB into an empty cache at 09:30:09 UTC with a longer timeout. Both registries advertised layer `sha256:cf89a3843adb983f92d435798c4998c239504b2820ec508eadae132d4854d395`. UpdatedAt and NextUpdate matched the overdue [hosted snapshot](testing-strategy.md#task-007-hosted-verification). Use these results for comparison only. A newer snapshot remains outstanding.

All variants are official PostgreSQL 18.7. Each row gives findings **per architecture**, identical counts on native ARM64 and emulated AMD64. The 18.7-alpine and 18-alpine3.25 aliases resolved to the current index.

| Tag | Index SHA-256 | Critical | High | Medium | Low | Unknown |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| 18-alpine | `8b91ad9fee480dd9c050dd82285299bd6922db2a7cf19afb00fdb936ec561ce5` | 1 | 32 | 38 | 7 | 1 |
| 18-alpine3.24 | `35e905948140421ac0f2eb620a4c387d3d9de12d20e6654f14917dbd2851e0df` | 1 | 38 | 38 | 7 | 1 |
| 18-trixie | `6ffe8a1f493d046f17c6ba72238347d9b9c63bf90d1dd385ecee394942eaf8bc` | 2 | 115 | 228 | 158 | 34 |
| 18-bookworm | `d010eedf02d9fddccef1645e12d6ea4154b2b412606e130bc2149740613fcbc0` | 4 | 132 | 335 | 208 | 34 |

Verified each registry manifest hash, exported config and scan architecture and ID. Both pinned reports matched all 79 hosted finding tuples including multiplicity, using the five comparison fields above. The same 33 blockers therefore map to A01–A33 and X01–X33. Across all four indexes, the entrypoint was byte-identical and gosu was byte-identical within each platform. Every variant retained 1 critical and 29 high Go findings. Alpine 3.24 added two further high BusyBox advisories across three packages. Debian changes package coverage, libc and collation risk while retaining the vulnerable helper. No candidate warrants a switch.

Each manifest passed an isolated PostgreSQL-only Compose test with a unique project, random credentials, no published port and fresh storage. Checked health, manifest, server version 180007, rejected wrong password, authenticated TCP SELECT 1, PGDATA at `/var/lib/postgresql/18/docker`, exit 0 without OOM and the same cluster ID after down and recreation. All eight disposable volumes were removed. This establishes same-image persistence only. No cross-distribution data reuse or owner volume access.

At the January 7 review, check for an official 18.x rebuild with fixed BusyBox and a newly compiled gosu. Compare [server advisories](https://www.postgresql.org/support/security/18/) separately. Verify both manifests with a current DB, repeat binary and disposable storage checks, then require the full hosted workflow on the reviewed change. If still blocked, retain the gate and let the proposals lapse unless individually resolved under the [policy](security-exceptions.md).
