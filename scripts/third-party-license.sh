#!/bin/sh
# Collects the licenses of everything linked into the howto binary into one file.
set -eu

out=${1:-THIRD-PARTY-LICENSE}
cd "$(dirname "$0")/.."

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

section() {
	printf '\n%s\n%s\n%s\n\n' "$rule" "$1" "$rule" >>"$tmp"
}

rule=================================================================================
tab=$(printf '\t')

echo "howto includes the following third-party software." >"$tmp"

goroot=$(go env GOROOT)
# Homebrew keeps the Go license one level above GOROOT.
go_license=$goroot/LICENSE
[ -f "$go_license" ] || go_license=$goroot/../LICENSE
section "Go standard library and runtime ($(go env GOVERSION))"
cat "$go_license" >>"$tmp"

# Dependencies can differ per OS, so collect them for every released one.
modules=
for os in darwin linux; do
	modules="$modules
$(CGO_ENABLED=0 GOOS=$os go list -deps \
		-f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{"\t"}}{{.Dir}}{{end}}{{end}}' \
		./cmd/howto)"
done
modules=$(printf '%s\n' "$modules" | sed '/^$/d' | LC_ALL=C sort -u)

while IFS=$tab read -r module dir; do
	# ATTRIB and nested licenses cover code a module took from other projects.
	files=$(find "$dir" -name testdata -prune -o -type f \
		\( -name 'LICEN[SC]E*' -o -name 'COPYING*' -o -name 'NOTICE*' -o -name 'ATTRIB*' -o -name 'PATENTS*' \) \
		! -name '*.go' -print | LC_ALL=C sort)
	if [ -z "$files" ]; then
		echo "no license file found for $module" >&2
		exit 1
	fi
	while read -r file; do
		section "$module - ${file#"$dir"/}"
		cat "$file" >>"$tmp"
	done <<-FILES
		$files
	FILES
done <<MODULES
$modules
MODULES

cat "$tmp" >"$out"
