#!/usr/bin/env bash
set -euo pipefail

tag=$GITHUB_REF_NAME
manifest=contrib/plugins/output/firefox/extension/manifest.json
version=$(jq -er .version "$manifest")

skip() {
    echo "$1"
    echo 'submit=false' >> "$GITHUB_OUTPUT"
    exit 0
}

if [[ $tag =~ ^firefox-v[0-9]+\.[0-9]+\.[0-9]+\.[1-9][0-9]*$ ]]; then
    if [[ $tag != "firefox-v$version" ]]; then
        echo "Firefox tag $tag does not match manifest $version." >&2
        exit 1
    fi
    # JSON keeps multiline tag notes in a single GitHub Actions output.
    notes=$(git for-each-ref --format='%(contents:body)' "refs/tags/$tag" | jq -Rs 'rtrimstr("\n")')
    echo "notes=$notes" >> "$GITHUB_OUTPUT"
elif [[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    [[ $tag == "v$version" ]] || skip "Firefox remains at $version."
    [[ $version != 0.6.6 ]] || skip "Version 0.6.6 was submitted manually."
    gh release view "$tag" --json isDraft,isPrerelease,assets |
        jq -e '(.isDraft or .isPrerelease | not) and any(.assets[]; .name | startswith("tinct-plugin-firefox_") and endswith(".tar.gz"))' >/dev/null
else
    skip "Only stable releases and Firefox revisions are eligible."
fi

echo 'submit=true' >> "$GITHUB_OUTPUT"
