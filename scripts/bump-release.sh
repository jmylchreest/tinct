#!/usr/bin/env bash
set -euo pipefail

part=$1
previous=$2
force=${3:-}
extension=contrib/plugins/output/firefox/extension
manifest=$extension/manifest.json

if ! git diff --quiet || ! git diff --cached --quiet; then
    echo "Commit or stash pending changes before tagging." >&2
    exit 1
fi

if [[ -z "$previous" ]]; then
    tag=v0.0.1
else
    if [[ $(git rev-parse HEAD) == "$(git rev-parse "$previous^{commit}")" && $force != 1 ]]; then
        echo "HEAD is already tagged $previous. Use FORCE=1 to tag it again." >&2
        exit 1
    fi
    IFS=. read -r major minor patch <<< "${previous#v}"
    case "$part" in
        patch) tag=v$major.$minor.$((patch + 1)) ;;
        minor) tag=v$major.$((minor + 1)).0 ;;
        major) tag=v$((major + 1)).0.0 ;;
        *) exit 1 ;;
    esac
fi

# The add-on ships separately. Only its packaged files affect its version.
changed=first
if [[ -n "$previous" ]]; then
    changed=$(git diff --name-only "$previous" HEAD -- "$extension")
fi
if [[ -n "$changed" ]]; then
    version=${tag#v}
    current=$(jq -er .version "$manifest")
    if [[ $current != "$version" ]]; then
        updated=$(jq --arg version "$version" '.version = $version' "$manifest")
        printf '%s\n' "$updated" > "$manifest"
        git commit -m "release: version the changed Firefox extension for $tag" -- "$manifest"
        echo "Push the release commit along with $tag."
    fi
fi

git tag -a "$tag" -m "Release $tag"
echo "Created tag $tag"
