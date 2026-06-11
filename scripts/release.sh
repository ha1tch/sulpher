#!/usr/bin/env bash
# scripts/release.sh — tag and push a sulpher release
#
# Usage:
#   scripts/release.sh            # uses VERSION file
#   scripts/release.sh 0.2.0      # overrides version
#
# What it does:
#   1. Confirms the working tree is clean
#   2. Confirms the version in VERSION matches the argument (or reads it)
#   3. Confirms CHANGELOG.md has an entry for this version
#   4. Runs the full test suite one last time
#   5. Creates an annotated git tag vX.Y.Z
#   6. Pushes the tag to origin
#
# Prerequisites: git, go

set -euo pipefail

# ── resolve version ───────────────────────────────────────────────────────────

if [ $# -ge 1 ]; then
    VERSION="$1"
else
    VERSION="$(cat VERSION)"
fi

if [ -z "$VERSION" ]; then
    echo "error: could not determine version" >&2
    exit 1
fi

TAG="v${VERSION}"

echo "Preparing release ${TAG}"
echo ""

# ── working tree must be clean ────────────────────────────────────────────────

if [ -n "$(git status --porcelain)" ]; then
    echo "error: working tree is not clean — commit or stash changes first" >&2
    git status --short >&2
    exit 1
fi

# ── VERSION file must match ───────────────────────────────────────────────────

FILE_VERSION="$(cat VERSION)"
if [ "$FILE_VERSION" != "$VERSION" ]; then
    echo "error: VERSION file contains '${FILE_VERSION}', expected '${VERSION}'" >&2
    echo "Update VERSION first, then re-run." >&2
    exit 1
fi

# ── CHANGELOG must have an entry for this version ────────────────────────────

if ! grep -q "## \[${VERSION}\]" CHANGELOG.md; then
    echo "error: CHANGELOG.md has no entry for [${VERSION}]" >&2
    echo "Add a release entry to CHANGELOG.md first." >&2
    exit 1
fi

# ── tag must not already exist ────────────────────────────────────────────────

if git rev-parse "${TAG}" >/dev/null 2>&1; then
    echo "error: tag ${TAG} already exists" >&2
    exit 1
fi

# ── sync version.txt ────────────────────────────────────────────────────────

cp VERSION pkg/version/version.txt

# ── run tests ─────────────────────────────────────────────────────────────────

echo "Running full test suite..."
go test -count=1 ./...
echo ""

# ── extract changelog entry for tag message ───────────────────────────────────

ENTRY=$(awk "/^## \[${VERSION}\]/{found=1; next} found && /^## \[/{exit} found{print}" CHANGELOG.md | sed '/^[[:space:]]*$/d')

if [ -z "$ENTRY" ]; then
    ENTRY="Release ${TAG}"
fi

TAG_MSG="$(printf '%s\n\n%s' "sulpher ${TAG}" "${ENTRY}")"

# ── create and push tag ───────────────────────────────────────────────────────

echo "Creating annotated tag ${TAG}..."
git tag -a "${TAG}" -m "${TAG_MSG}"

echo "Pushing tag to origin..."
git push origin "${TAG}"

echo ""
echo "Released ${TAG}."
echo ""
echo "Next steps:"
echo "  - Create a GitHub release from the tag (optional)"
echo "  - Bump VERSION to the next development version"
echo "  - Add a new [Unreleased] section to CHANGELOG.md"
