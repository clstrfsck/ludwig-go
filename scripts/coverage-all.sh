#!/bin/sh
# Measure Go coverage of internal/... from the unit tests and the system tests
# combined, and write a merged profile to coverage-all.out.
#
# The system tests run the real binary in a sandbox with a replaced
# environment, so GOCOVERDIR cannot be passed through. Instead, LUDWIG_EXE
# points at a wrapper script that sets GOCOVERDIR and runs a binary built with
# `go build -cover`.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

out=${COVERAGE_DIR:-$root/.coverage}
rm -rf "$out"
mkdir -p "$out/unit" "$out/system" "$out/bin" "$out/merged"

# The main package must be included: a -cover binary whose main package is
# not instrumented writes no coverage data.
pkgs=ludwig-go/...

echo "== Unit tests"
# The output is long with coverage, so it is shown only when a test fails.
if ! go test -cover -coverpkg="$pkgs" ./internal/... -args -test.gocoverdir="$out/unit" >"$out/unit.log" 2>&1; then
    cat "$out/unit.log"
    exit 1
fi

echo "== System tests"
go build -cover -coverpkg="$pkgs" -o "$out/bin/ludwig-cover" ./cmd/ludwig
cat > "$out/bin/ludwig" <<WRAP
#!/bin/sh
GOCOVERDIR="$out/system" exec "$out/bin/ludwig-cover" "\$@"
WRAP
chmod +x "$out/bin/ludwig"
LUDWIG_EXE="$out/bin/ludwig" LUDWIG_VARIANT=go ./system-test/run-system-test.sh "$@"

echo "== Results"
# Report on internal/... only, the code the unit tests can reach.
report=ludwig-go/internal/...
go tool covdata merge -i="$out/unit,$out/system" -o="$out/merged"
go tool covdata textfmt -i="$out/merged" -pkg="$report" -o=coverage-all.out
go tool covdata textfmt -i="$out/unit" -pkg="$report" -o="$out/unit.out"
go tool covdata textfmt -i="$out/system" -pkg="$report" -o="$out/system.out"

total() { go tool cover -func="$1" | awk '/^total:/ {print $3}'; }
printf '  unit tests only:   %s\n' "$(total "$out/unit.out")"
printf '  system tests only: %s\n' "$(total "$out/system.out")"
printf '  combined:          %s\n' "$(total coverage-all.out)"
echo
echo "Per file (unit / system / combined):"
perfile() { go tool cover -func="$1" | awk '!/^total:/ {split($1,a,":"); f=a[1]; sub(".*/","",f); gsub("%","",$3); n[f]++; s[f]+=$3} END {for (f in n) printf "%s %.1f\n", f, s[f]/n[f]}' | sort; }
perfile "$out/unit.out" >"$out/unit.txt"
perfile "$out/system.out" >"$out/system.txt"
perfile coverage-all.out >"$out/all.txt"
join "$out/unit.txt" "$out/system.txt" | join - "$out/all.txt" |
    sort -k4 -n | awk '{printf "  %-16s %6.1f%% %6.1f%% %6.1f%%\n", $1, $2, $3, $4}'
echo
echo "Merged profile in coverage-all.out (view with: go tool cover -html=coverage-all.out)"
