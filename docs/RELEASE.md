# Release process

This document describes how sulpher releases are made. It applies equally to
tsqlparser and any other parser in the same family.

---

## Versioning

Sulpher uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

| Component | Meaning |
|---|---|
| **MAJOR** (`X.0.0`) | Breaking API change — existing callers must update |
| **MINOR** (`0.X.0`) | New parser features; backwards-compatible |
| **PATCH** (`0.0.X`) | Bug fixes, performance improvements; no new features |

While the major version is **0**, minor version bumps may include small breaking
changes if they correct clearly wrong behaviour. Such changes are noted explicitly
in the changelog.

**What counts as a breaking change for a parser library:**
- Removing or renaming a public type, function, or method
- Changing the shape of an AST node (removing or renaming a field)
- Changing the error message format in a way that would break string matching
- Changing which queries parse successfully vs. return errors

**What does not count as breaking:**
- Adding new AST node types
- Adding new fields to existing AST nodes
- Parsing more queries successfully (increasing coverage)
- Adding new public functions or methods

---

## Single source of truth for the version

The version lives in exactly one place: the `VERSION` file at the repository
root. Everything else derives from it.

```
VERSION                   ← edit this to change the version
pkg/version/version.txt   ← copy of VERSION embedded at compile time
pkg/version/version.go    ← reads version.txt via go:embed
CHANGELOG.md              ← add an entry for the new version
Makefile                  ← sync-version copies VERSION → version.txt before build
scripts/release.sh        ← syncs version.txt, then creates the git tag
```

> **macOS note:** the filesystem is case-insensitive, so `VERSION` (file) and
> `version/` (directory) cannot coexist at the same path level. The version
> package lives under `pkg/version/` and embeds a local `version.txt` that is
> kept in sync with the root `VERSION` file by `make sync-version`.

To bump the version, edit `VERSION`, add a CHANGELOG entry, commit, and run
`make release`. Never hardcode the version anywhere else.

---

## Changelog discipline

Every change that affects users goes into `CHANGELOG.md` before it is merged.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Each release section uses these subsections, in order, omitting empty ones:

```
### Added      — new features or new parser coverage
### Changed    — behaviour changes to existing features
### Fixed      — bug fixes
### Deprecated — features that will be removed in a future version
### Removed    — features removed in this version
### Performance — throughput or latency improvements
```

The `[Unreleased]` section at the top accumulates changes as they land.
When releasing, rename it to `[X.Y.Z] — YYYY-MM-DD` and add a new empty
`[Unreleased]` section above it.

Keep entries concise. One line per item is the norm. If an entry needs
explanation, a second sentence is fine; a paragraph means the PR description
belongs there, not here.

---

## Release checklist

1. **Update `VERSION`** — edit the file, commit with message `chore: bump version to X.Y.Z`

2. **Update `CHANGELOG.md`** — rename `[Unreleased]` to `[X.Y.Z] — YYYY-MM-DD`,
   add a new empty `[Unreleased]` section, update the comparison links at the bottom

3. **Commit the changelog** — `git commit -m "chore: release v X.Y.Z"`

4. **Run the release check** — `make release-check` — this runs vet, the full
   test suite, and the integration tests; fix anything that fails before proceeding

5. **Run the release** — `make release` — this calls `scripts/release.sh`, which
   verifies the working tree is clean, confirms the CHANGELOG entry exists,
   runs tests once more, creates an annotated tag, and pushes it to origin

6. **After the tag is pushed:**
   - Optionally create a GitHub release from the tag with the changelog entry as
     the body
   - Bump `VERSION` to the next development version (e.g. `0.2.0-dev`) and add
     a new empty `[Unreleased]` section to `CHANGELOG.md`

---

## What the tag message contains

`scripts/release.sh` extracts the changelog entry for the released version and
uses it as the annotated tag message. This means `git show v0.1.0` gives a
human-readable summary of what changed without needing GitHub.

---

## Compatibility catalog

When a new parser feature ships, update `docs/COMPAT.md`:

1. Find the relevant row(s) in the appropriate table
2. Change the `sulpher` column from `✗` or `~` to `✓` (or `~` with a note if partial)
3. Add a short note if the implementation has known limitations
4. Update the coverage percentages in the summary table at the bottom if the change
   is substantial

The compatibility catalog is part of the release — it should reflect the state of
the code in the same commit that bumps the version.

---

## Patch releases

A patch release fixes a bug without adding features. The process is identical
to a minor release. If the bug was a regression introduced in the previous
release, note that explicitly in the changelog entry.

Patch releases do not require a compatibility catalog update unless the bug fix
changes which queries parse successfully.
