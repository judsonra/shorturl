#!/usr/bin/env bash
set -euo pipefail

profile=${PROFILE:-smoke}
case "$profile" in
    quick)    rpm=300;  duration=2s ;;
    smoke)    rpm=10;   duration=1m ;;
    nominal)  rpm=50;   duration=15m ;;
    moderate) rpm=250;  duration=15m ;;
    load)     rpm=500;  duration=15m ;;
    spike)    rpm=1500; duration=5m ;;
    stress)   rpm=3000; duration=5m ;;
    soak)     rpm=50;   duration=2h ;;
    *) echo "Perfil desconhecido / Unknown profile: $profile" >&2; exit 2 ;;
esac

if ! [[ ${TEST_BASE:-} =~ ^http://127\.0\.0\.1:[1-9][0-9]{0,4}$ && ${TEST_PATH:-} =~ ^/[a-zA-Z0-9]{8}$ ]]; then
    echo 'Execute a suíte Go com SUITE=load para criar um alvo local descartável. Run the Go suite with SUITE=load to create a disposable local target.' >&2
    exit 2
fi
export NO_PROXY='*' no_proxy='*'
vegeta=$(command -v vegeta || printf '%s/bin/vegeta' "$(go env GOPATH)")
mkdir -p reports/load
out=$(mktemp -d "reports/load/$profile.XXXXXXXX")
echo "Relatórios / Reports: $out"
printf 'GET %s%s\n' "$TEST_BASE" "$TEST_PATH" |
    "$vegeta" attack -name="$profile" -rate="$rpm/1m" -duration="$duration" \
        -redirects=-1 -timeout=5s -output="$out/results.bin"
"$vegeta" report "$out/results.bin" | tee "$out/summary.txt"
"$vegeta" report -type=json "$out/results.bin" > "$out/summary.json"
"$vegeta" plot "$out/results.bin" > "$out/latency.html"
python3 - "$out/summary.json" "$rpm" <<'PY'
import json
import sys

with open(sys.argv[1]) as source:
    result = json.load(source)

total = result["requests"]
redirects = result["status_codes"].get("302", 0)
if not redirects:
    sys.exit("Falha / Failure: nenhum redirecionamento HTTP 302. No HTTP 302 redirects.")
if int(sys.argv[2]) <= 500:
    failures = []
    if (total - redirects) * 1000 >= total:
        failures.append("respostas inesperadas / unexpected responses >= 0.1%")
    for percentile, limit_ms in [("95th", 200), ("99th", 500)]:
        if result["latencies"][percentile] >= limit_ms * 1_000_000:
            failures.append(f"{percentile} >= {limit_ms} ms")
    if failures:
        sys.exit("Falha / Failure: " + ", ".join(failures))
PY
