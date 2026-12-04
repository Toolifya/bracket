# Load test harness

`benchmarks/loadtest` is a dependency-free HTTP target that exercises the
framework with a realistic middleware stack (RequestID, SecureHeaders,
Compress, Timeout, tracing, metrics; no logger). `run.sh` builds it and runs
[bombardier](https://github.com/codesenberg/bombardier) against several
endpoints.

## Local

```bash
go install github.com/codesenberg/bombardier@latest
./benchmarks/loadtest/run.sh
```

Tune with environment variables:

```bash
CONNECTIONS=400 DURATION=10s ./benchmarks/loadtest/run.sh
```

`run.sh` splits available CPUs (server on the first half, bombardier on the
second half) when `taskset` is available and `nproc >= 4`.

## Google Cloud Shell

Cloud Shell is an ephemeral VM; the numbers are useful for relative
comparisons, not for capacity planning. It usually has 2 vCPUs, so the client
and server share cores.

A clean source bundle is generated at
`benchmarks/loadtest/dist/bracket-cloudshell.tar.gz` (it excludes `.git`,
caches, and binaries). Upload that file with Cloud Shell's **Upload** button,
then run:

```bash
mkdir -p ~/bracket
tar -xzf ~/bracket-cloudshell.tar.gz -C ~/bracket
cd ~/bracket
./benchmarks/loadtest/cloudshell.sh
```

`cloudshell.sh` installs bombardier if needed, runs the suite with
`CONNECTIONS=50 DURATION=5s`, and saves the output to
`benchmarks/loadtest/results.txt`. Override the defaults if the VM is larger:

```bash
CONNECTIONS=200 DURATION=8s ./benchmarks/loadtest/cloudshell.sh
```

To regenerate the bundle after source changes:

```bash
tar --exclude='./.git' --exclude='./.tmpcache' --exclude='./bracket' \
  --exclude='./benchmarks/loadtest/dist' --exclude='*.tar.gz' \
  -czf benchmarks/loadtest/dist/bracket-cloudshell.tar.gz .
```

## Sample results

Google Cloud Shell, 2026-12-04: 2 vCPU, Go 1.27.3, bombardier 1.2.6,
50 connections, 5s per endpoint, client and server sharing the same cores.
All 483,676 requests returned 2xx; there were no 4xx or 5xx responses.

| Endpoint | req/s | p50 | p99 | Throughput |
|---|---:|---:|---:|---:|
| `GET /health` | 17,200 | 2.63 ms | 9.75 ms | 8.92 MB/s |
| `GET /health` + gzip | 15,913 | 2.86 ms | 10.13 ms | 9.65 MB/s |
| `GET /users/42` | 16,903 | 2.66 ms | 10.11 ms | 8.75 MB/s |
| `GET /search?q=ada&page=2` | 16,129 | 2.81 ms | 9.61 ms | 10.05 MB/s |
| `GET /static/app.css` | 10,888 | 3.73 ms | 15.87 ms | 6.81 MB/s |
| `POST /echo` | 15,837 | 2.81 ms | 9.87 ms | 10.05 MB/s |
| `GET /metrics` | 4,039 | 9.49 ms | 55.55 ms | 32.28 MB/s |

At ~8.6k req/s per vCPU for `/health`, this is roughly in line with the
4-core local run (~8.9k req/s per core). On the same 2-vCPU/50-connection/5s
configuration, a local run on an i7-2630QM (server and client pinned to CPUs
0-1) reached 18,867 req/s for `/health`, 16,916 for gzip, 16,674 for `/search`,
13,776 for static, and 5,115 for `/metrics`; Cloud Shell was 3-21% lower
depending on the endpoint. Gzip costs about 7.5% throughput and 0.23 ms at
p50, so leaving `Compress()` enabled is cheap. Static file serving and metrics
rendering are the heaviest endpoints; the latter should be cached or kept
private in production. Cloud Shell is shared and ephemeral, so use these
numbers for relative comparisons only.

Endpoints measured: `/health`, `/health` with gzip, `/users/{id}`, `/search`,
`/static/app.css`, `POST /echo` (JSON bind + validation), and `/metrics`.
