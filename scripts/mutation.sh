#!/usr/bin/env bash
# Changes the code in small ways, and reports the changes that no unit test
# notices.
#
# usage: mutation.sh package-or-file [gomagi flags]
#
# e.g. mutation.sh internal/pattern
#      mutation.sh internal/ludwig/findtyped.go --include-mutators all
#
# A changed test or editor can do anything to the files it can reach, so on macOS
# this runs in a sandbox with no network that can write only to its own
# directories. There is none on Linux, so there it runs only in a container or CI.
#
# gomagi limits the memory of each test process only on Linux. If a run takes too
# much, use fewer at once with --workers.

set -euo pipefail

cd "$(dirname "$0")/.."
if (($# == 0)); then
  echo "usage: mutation.sh package-or-file [gomagi flags]" >&2
  exit 2
fi
target=${1#./}
target=${target%/}
shift

# Code that touches the real system: files, signals, the clipboard and windows.
excluded='^internal/files/sys\.go$|^internal/terminal/suspend\.go$|^internal/window/clipboard|_darwin\.go$'

if [ -f "$target" ]; then
  package=$(dirname "$target")
  if [[ $target =~ $excluded ]]; then
    echo "mutation.sh leaves out $target, as it touches the real system" >&2
    exit 2
  fi
  for file in "$package"/*.go; do
    [ "$file" = "$target" ] || excluded+="|^${file//./\\.}\$"
  done
elif [ -d "$target" ]; then
  package=$target
else
  echo "mutation.sh: no package or file $target" >&2
  exit 2
fi

output=$PWD/.mutation
mkdir -p "$output/cache"
# Outside the repository, as some tests look for files in the directories above.
work=$(cd "$(mktemp -d)" && pwd -P)
trap 'rm -rf "$work"' EXIT

sandbox=()
if [ "$(uname)" = Darwin ]; then
  cat >"$work/profile" <<END
(version 1)
(allow default)
(deny network*)
(deny file-write*)
(allow file-write* (subpath "$work") (subpath "$output") (subpath "/dev"))
END
  sandbox=(sandbox-exec -f "$work/profile")
elif [ -z "${CI:-}" ] && [ ! -e /.dockerenv ] && [ ! -e /run/.containerenv ]; then
  echo "mutation.sh has no sandbox here, so run it in a container" >&2
  exit 2
fi

# This can need a newer Go than the one here.
GOTOOLCHAIN=auto go build -C tools/mutation -o "$output/gomagi" github.com/nao1215/gomagi/cmd/gomagi
go mod download

GOMODCACHE=$(go env GOMODCACHE)
export GOMODCACHE GOCACHE="$output/cache" GOPROXY=off TMPDIR="$work" HOME="$work"

${sandbox[@]+"${sandbox[@]}"} "$output/gomagi" run \
  --include-mutators remove-calls,remove-assignments,remove-operands,remove-blocks,zero-returns \
  --exclude "$excluded" --output "$output/report.html" "$@" "./$package"
echo "Report: .mutation/report.html"
