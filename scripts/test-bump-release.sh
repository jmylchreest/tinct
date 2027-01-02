#!/usr/bin/env bash
set -euo pipefail

# Run the real Make targets without ever tagging the source checkout.
repo=$(mktemp -d)
trap 'rm -rf "$repo"' EXIT
extension=contrib/plugins/output/firefox/extension
mkdir -p "$repo/scripts" "$repo/$extension"
cp Makefile "$repo/"
cp scripts/bump-release.sh "$repo/scripts/"
cp "$extension"/* "$repo/$extension/"
cd "$repo"
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR
git init -q
git config user.name "Release test"
git config user.email "release@example.org"
git config commit.gpgsign false
git config tag.gpgsign false
git config core.hooksPath /dev/null

check_release() {
    [[ $(git rev-parse "$1^{commit}") == "$(git rev-parse HEAD)" ]]
    git show "$1:$extension/manifest.json" | jq -e --arg v "$2" '.version == $v'
    git diff --exit-code HEAD
}

git add Makefile scripts
git commit -qm "Initial release"
git tag v0.6.5
git tag v0.6.5-preview.123
git add contrib
git commit -qm "Add Firefox support"
make bump
check_release v0.6.6 0.6.6
if make bump > /dev/null 2>&1; then exit 1; fi

echo host > "$extension/../main.go"
git add contrib
git commit -qm "Change the native host"
before=$(git rev-parse HEAD)
make bump-minor
check_release v0.7.0 0.6.6
[[ $(git rev-parse HEAD) == "$before" ]]

echo '// changed' >> "$extension/background.js"
if make bump-major > /dev/null 2>&1; then exit 1; fi
git commit -qam "Change the extension"
make bump-major
check_release v1.0.0 1.0.0
