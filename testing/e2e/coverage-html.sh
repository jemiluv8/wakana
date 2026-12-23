#!/bin/sh
set -eu

module_path=$(go list -m -f '{{.Path}}')
report_profile=$(mktemp)
trap 'rm -f -- "$report_profile"' EXIT

# go-coverage resolves source files relative to the working directory.
awk -v prefix="$module_path/" '
	index($0, prefix) == 1 { $0 = substr($0, length(prefix) + 1) }
	{ print }
' "$1" > "$report_profile"

go run github.com/rayque/go-coverage/cmd/go-coverage@v0.1.2 \
	-input="$report_profile" -output="$2"
