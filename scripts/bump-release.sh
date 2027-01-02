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

if [[ -n $(git ls-files --others --exclude-standard -- "$extension") ]]; then
    echo "Commit or remove untracked Firefox extension files before tagging." >&2
    exit 1
fi

current=$(jq -er .version "$manifest")
if [[ ! $current =~ ^([0-9]+\.[0-9]+\.[0-9]+)(\.([0-9]+))?$ ]]; then
    echo "Unexpected Firefox version $current" >&2
    exit 1
fi
base=${BASH_REMATCH[1]}
revision=${BASH_REMATCH[3]:-0}

# A Firefox-only release can be newer than the last Tinct tag. Use the
# exact tagged package as the baseline so a host release cannot resubmit it.
baseline=$previous
if (( revision > 0 )); then
    baseline=firefox-v$current
    if ! git merge-base --is-ancestor "refs/tags/$baseline" HEAD; then
        echo "Missing Firefox release $baseline in this history. Fetch tags and update your checkout." >&2
        exit 1
    fi
fi

if [[ $part == firefox ]]; then
    version=$base.$((revision + 1))
    tag=firefox-v$version
    if git show-ref --verify --quiet "refs/tags/$tag"; then
        echo "$tag already exists. Update your checkout before releasing." >&2
        exit 1
    fi
    if (( revision >= 65535 )); then
        echo "Firefox revision limit reached. Use a new Tinct version." >&2
        exit 1
    fi
    updated=$(jq --arg version "$version" '.version = $version' "$manifest")
    printf '%s\n' "$updated" > "$manifest"
    git commit -m "release: prepare Firefox revision $version for Mozilla review" -- "$manifest"
    git tag -a "$tag" -m "Firefox $version" -m "${NOTES:-}"
    echo "Created $tag locally. Push with: git push --atomic origin HEAD:main refs/tags/$tag"
    exit 0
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
if [[ -n "$baseline" ]]; then
    changed=$(git diff --name-only "$baseline" HEAD -- "$extension" LICENSE)
fi
if [[ -n "$changed" ]]; then
    version=${tag#v}
    if [[ $version == "$base" && $revision != 0 ]]; then
        echo "Firefox $base is already superseded. Run make release-firefox for the pending changes first." >&2
        exit 1
    fi
    if [[ $current != "$version" ]]; then
        updated=$(jq --arg version "$version" '.version = $version' "$manifest")
        printf '%s\n' "$updated" > "$manifest"
        git commit -m "release: version the changed Firefox extension for $tag" -- "$manifest"
        echo "Push the release commit along with $tag."
    fi
fi

git tag -a "$tag" -m "Release $tag"
echo "Created tag $tag"
