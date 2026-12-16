#!/bin/sh
set -eu

project_dir=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
check_dir=$(mktemp -d "${TMPDIR:-/tmp}/wakana-amplify-install.XXXXXX")
trap 'rm -rf -- "$check_dir"' EXIT

cp "$project_dir/package.json" "$project_dir/pnpm-lock.yaml" \
  "$project_dir/pnpm-workspace.yaml" "$check_dir/"
if [ -f "$project_dir/.npmrc" ]; then
  cp "$project_dir/.npmrc" "$check_dir/"
fi
cd "$check_dir"

export CI=true
export XDG_CACHE_HOME="$check_dir/cache"

# Amplify installs the current pnpm release unless a specific version is supplied here.
pnpm_version=${AMPLIFY_PNPM_VERSION:-latest}
node -p '"Node " + process.version + " (" + process.platform + "/" + process.arch + ")"'
npm install --global --prefix "$check_dir/tools" "pnpm@$pnpm_version"
pnpm="$check_dir/tools/bin/pnpm"
printf 'pnpm %s\n' "$("$pnpm" --version)"
printf 'CI=%s NODE_ENV=%s\n' "$CI" "${NODE_ENV:-<unset>}"
"$pnpm" install --frozen-lockfile --store-dir "$check_dir/store" "$@"
