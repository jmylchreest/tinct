#!/usr/bin/env bash
set -euo pipefail

# Run the real Make targets without ever tagging the source checkout.
repo=$(mktemp -d)
trap 'rm -rf "$repo"' EXIT
extension=contrib/plugins/output/firefox/extension
mkdir -p "$repo/scripts" "$repo/$extension"
cp Makefile "$repo/"
cp scripts/bump-release.sh scripts/firefox-release.sh "$repo/scripts/"
cp -R "$extension/." "$repo/$extension/"
jq '.version = "0.6.6"' "$extension/manifest.json" > "$repo/$extension/manifest.json"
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

export GITHUB_OUTPUT="$repo/output"
submission() {
    : > "$GITHUB_OUTPUT"
    GITHUB_REF_NAME=$1 bash scripts/firefox-release.sh
    grep -qx "submit=$2" "$GITHUB_OUTPUT"
}

git add Makefile scripts
git commit -qm "Initial release"
git tag v0.6.5
git tag v0.6.5-preview.123
git add contrib
git commit -qm "Add Firefox support"
# A reviewer can ask for another package before the first host release.
git switch -qc early-review
make release-firefox
make bump
check_release v0.6.6 0.6.6.1
submission v0.6.6 false
git switch -q -
git tag -d v0.6.6 firefox-v0.6.6.1

make bump
check_release v0.6.6 0.6.6
if make bump > /dev/null 2>&1; then exit 1; fi

submission v0.6.6 false
submission v0.6.6-preview.123 false

# A review-only resubmission can use the same code.
make release-firefox NOTES="Explain the host permissions"
check_release firefox-v0.6.6.1 0.6.6.1
submission firefox-v0.6.6.1 true
grep -q 'Explain the host permissions' "$GITHUB_OUTPUT"
if GITHUB_REF_NAME=firefox-v0.6.6.2 bash scripts/firefox-release.sh 2>/dev/null; then exit 1; fi

echo '// reviewer fix' >> "$extension/background.js"
if make release-firefox >/dev/null 2>&1; then exit 1; fi
git commit -qam "Fix review feedback"
make release-firefox
check_release firefox-v0.6.6.2 0.6.6.2
submission firefox-v0.6.6.2 true
[[ $(make -s get-latest-release) == v0.6.6 ]]
[[ $(git describe --tags --abbrev=0 --match 'v[0-9]*') == v0.6.6 ]]

echo host > "$extension/../main.go"
git add contrib
git commit -qm "Change the native host"
before=$(git rev-parse HEAD)
make bump-minor
check_release v0.7.0 0.6.6.2
submission v0.7.0 false
[[ $(git rev-parse HEAD) == "$before" ]]

echo '// changed' >> "$extension/background.js"
if make bump-major > /dev/null 2>&1; then exit 1; fi
git commit -qam "Change the extension"
make bump-major
check_release v1.0.0 1.0.0

# Exercise the workflow's stable-release guard without contacting GitHub.
mkdir bin
cat > bin/gh <<'STUB'
#!/bin/sh
echo "$RELEASE"
STUB
chmod +x bin/gh
export PATH="$PWD/bin:$PATH"
export RELEASE='{"isDraft":false,"isPrerelease":false,"assets":[]}'
if GITHUB_REF_NAME=v1.0.0 bash scripts/firefox-release.sh; then exit 1; fi
export RELEASE='{"isDraft":false,"isPrerelease":false,"assets":[{"name":"tinct-plugin-firefox_1.0.0_Linux_x86_64.tar.gz"}]}'
submission v1.0.0 true
make release-firefox
check_release firefox-v1.0.0.1 1.0.0.1
