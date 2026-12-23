# generator-changelog-md

[![Latest Release](https://img.shields.io/github/v/release/SemRels/generator-changelog-md?label=version&color=blue)](https://github.com/SemRels/generator-changelog-md/releases/latest)
[![CI](https://github.com/SemRels/generator-changelog-md/actions/workflows/ci.yml/badge.svg)](https://github.com/SemRels/generator-changelog-md/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/SemRels/generator-changelog-md)](LICENSE)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/SemRels/generator-changelog-md/badge)](https://scorecard.dev/viewer/?uri=github.com/SemRels/generator-changelog-md)
[![REUSE status](https://api.reuse.software/badge/github.com/SemRels/generator-changelog-md)](https://api.reuse.software/info/github.com/SemRels/generator-changelog-md)

Generates a Markdown changelog for the current release.

This plugin is distributed as the standalone Go binary
`semrel-plugin-generator-changelog-md`. Install the binary in
`~/.semrel/plugins/` or anywhere on your `$PATH`; semrel starts it and talks to
it over gRPC.

## Protocol

The plugin speaks **only** the semrel gRPC plugin protocol (ADR-001,
hashicorp/go-plugin via the [semrel-api](https://github.com/SemRels/semrel-api)
SDK). It serves `ChangelogGeneratorPlugin.GenerateNotes`, which returns the new
release entry as `notes`, and `MetadataPlugin.GetInfo`.

It requires a semrel core with gRPC plugin support
([SemRels/semrel#432](https://github.com/SemRels/semrel/pull/432)). The legacy
env/stdout/exit-code protocol is no longer supported. Running the binary
directly prints a hint and exits with code 2; `plugin --version` and
`plugin --info` print the version and the plugin metadata.

To try the plugin without a release, run it through semrel:

```sh
semrel plugin call ./plugin --phase generator --version 1.3.0 \
  --arg group_by_type=true --arg mvp=true --dry-run
```

## Installation

```sh
semrel plugin install @semrel/generator-changelog-md
```

This installs the binary from the registry and records its checksums in
`.semrel.lock`. See the [plugin documentation] for configuration, prerequisites,
and dry-run behavior.

### Binary

```bash
go install github.com/SemRels/generator-changelog-md/cmd/plugin@latest
```

### Docker

Pre-built, multi-platform images (linux/amd64, linux/arm64) are published to the
GitHub Container Registry on every release:

```bash
docker pull ghcr.io/semrels/generator-changelog-md:latest
```

Images are signed with [cosign](https://github.com/sigstore/cosign) and include
a full SBOM attestation. Verify the signature:

```bash
cosign verify ghcr.io/semrels/generator-changelog-md:latest \
  --certificate-identity-regexp 'https://github.com/SemRels/generator-changelog-md/.github/workflows/container.yml.*' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```


## Configuration

```yaml
plugins:
  - uses: "@semrel/generator-changelog-md"
    phase: pre-tag
    args:
      template: ".semrel/templates/changelog.md.tmpl"
      max_commits: "100"
```

## Options

Every option can be set as an entry under `args` in `.semrel.yaml`. semrel
passes `args` to the plugin as part of the gRPC release context. You can also
set the environment variable shown in the table (for example in your CI
environment) instead of using `args`; `args` take precedence over the
environment variable.

| Argument | Environment variable | Required | Description | Default |
| --- | --- | --- | --- | --- |
| `template` | `SEMREL_PLUGIN_TEMPLATE` | Optional | Path to a custom Go template file. | Built-in template |
| `max_commits` | `SEMREL_PLUGIN_MAX_COMMITS` | Optional | Maximum number of commits to include. | 100 |
| `group_by_type` | `SEMREL_PLUGIN_GROUP_BY_TYPE` | Optional | Group commits into sections by Conventional Commit type. Set to `false` for a flat chronological list. | `true` |
| `sections_json` | `SEMREL_PLUGIN_SECTIONS_JSON` | Optional | JSON array of type-to-section rules; replaces the built-in section mapping. | — |
| `link_prs` | `SEMREL_PLUGIN_LINK_PRS` | Optional | Linkify `(#123)` and `#123` pull request references using `SEMREL_REPOSITORY_URL`. | `true` |
| `link_commits` | `SEMREL_PLUGIN_LINK_COMMITS` | Optional | Linkify 40-character commit SHAs when they appear in commit text and `SEMREL_REPOSITORY_URL` is set. | `true` |
| `signature` | `SEMREL_PLUGIN_SIGNATURE` | Optional | Append an opt-in footer line linking to `semrel.io` at the end of the generated changelog entry. | `false` |
| `skip_merge_commits` | `SEMREL_PLUGIN_SKIP_MERGE_COMMITS` | Optional | Leave automatic merge commits (`Merge branch …`, `Merge pull request …`, `Merge remote-tracking branch …`) out of the output. | `true` |
| `conventional_only` | `SEMREL_PLUGIN_CONVENTIONAL_ONLY` | Optional | List only commits with a Conventional Commits header or a breaking change; everything else is left out instead of landing in Other Changes. | `false` |
| `ai_disclosure` | `SEMREL_PLUGIN_AI_DISCLOSURE` | Optional | Detect AI co-author trailers and append a badge to AI-assisted commit entries. | `false` |
| `ai_disclosure_badge` | `SEMREL_PLUGIN_AI_DISCLOSURE_BADGE` | Optional | Badge appended to AI-assisted commit entries. | `🤖` |
| `ai_disclosure_section` | `SEMREL_PLUGIN_AI_DISCLOSURE_SECTION` | Optional | Append a collapsible list of detected AI-assisted commits; requires AI disclosure. | `false` |
| `new_contributors` | `SEMREL_PLUGIN_NEW_CONTRIBUTORS` | Optional | Append a **New Contributors** section from core metadata or `contributors_json`. | `true` |
| `contributors_json` | `SEMREL_PLUGIN_CONTRIBUTORS_JSON` | Optional | Legacy JSON array of first-time contributors for standalone use (see format below). | — |
| `mvp` | `SEMREL_PLUGIN_MVP` | Optional | Append a **🏆 MVP** section highlighting the most active contributor when contributor metadata is available. | `false` |
| `mvp_metric` | `SEMREL_PLUGIN_MVP_METRIC` | Optional | Rank the MVP by commit count or impact. | `commits` |
| `keep_releases` | `SEMREL_PLUGIN_KEEP_RELEASES` | Optional | Number of releases to keep fully expanded in `CHANGELOG.md`. Older entries are summarised in a **Previous Releases** table or separate archive files. `0` disables compression (default — fully backward compatible). | `0` |
| `archive_link` | `SEMREL_PLUGIN_ARCHIVE_LINK` | Optional | How to represent archived releases. `release_url` — append a `## Previous Releases` table with links. `file` — write each archived entry to `changelogs/vX.Y.Z.md`. `both` — do both. | `release_url` |
| `changelog_dir` | `SEMREL_PLUGIN_CHANGELOG_DIR` | Optional | Directory for per-release archive files (used with `archive_link: file`). | `changelogs/` |
| `changelog_file` | `SEMREL_PLUGIN_CHANGELOG_FILE` | Optional | Path to `CHANGELOG.md` that the plugin reads and updates when `SEMREL_PLUGIN_KEEP_RELEASES > 0`. | `CHANGELOG.md` |

semrel core provides contributor metadata in the release context automatically. First-contribution
flags filter the New Contributors list, and commit counts drive MVP selection.

`semrel config init` enables AI disclosure (badges and the collapsible
contribution list) and MVP recognition for its default changelog generator.
These options remain opt-in otherwise.

## Release context used

The plugin reads the release context only from the gRPC request
(`ReleaseContext`), never from `SEMREL_*` process environment variables.

| Field | Description |
| --- | --- |
| `version` / `next_version` / `tag_name` | Resolved release version for the current run (first non-empty). |
| `current_version` | Current version before the new release is applied. |
| `branch` | Git branch associated with the current release run. |
| `repo_url` | Repository URL used to build pull request and commit hyperlinks. |
| `commits` | Commit messages rendered into the changelog. |
| `contributors` | Contributor metadata for the New Contributors and MVP sections. |
| `dry_run` | Skip writing `CHANGELOG.md` and archive files. |

## Example behavior

The plugin renders a Markdown changelog from the release context and commit
history, then returns the changelog so semrel can pass it to later plugins. By
default it groups entries into Breaking Changes, Features, Performance
Improvements, Bug Fixes, and Other Changes. Set
`SEMREL_PLUGIN_GROUP_BY_TYPE=false` to emit a flat chronological list instead.

Unmapped `ci`, `chore`, `build`, `style`, `test`, `docs`, and `refactor` commits
are hidden in both grouped and flat output. Other unmapped types remain in Other
Changes. To show a housekeeping type, provide a matching section rule, for
example `SEMREL_PLUGIN_SECTIONS_JSON='[{"type":"ci","section":"CI"}]'`. Custom
rules replace the built-in section mapping, so include other desired mappings
too; the first matching rule wins. Breaking changes remain visible even when
their type is hidden.

Set `SEMREL_PLUGIN_SIGNATURE=true` to append this opt-in attribution footer to
the generated release entry:

```md
---
*Generated by [semrel.io](https://semrel.io)*
```

### New Contributors

When `SEMREL_PLUGIN_CONTRIBUTORS_JSON` is set, the plugin appends a **New
Contributors** section listing first-time contributors with links to their first
PR in the release:

```
### New Contributors
* [@alice](https://github.com/alice) made their first contribution in [#42](…/pull/42)
* [@dependabot[bot]](https://github.com/dependabot[bot]) made their first contribution in [#7](…/pull/7)
```

The JSON format for `SEMREL_PLUGIN_CONTRIBUTORS_JSON`:

```json
[
  { "name": "Alice", "login": "alice", "pr": 42 },
  { "name": "dependabot[bot]", "login": "dependabot[bot]", "pr": 7 }
]
```

`login` and `pr` are optional. When `login` is absent the plain `name` is
displayed. When `pr` is `0` the PR link is omitted.

Set `SEMREL_PLUGIN_NEW_CONTRIBUTORS=false` to suppress the section entirely.

### Changelog compression

Set `SEMREL_PLUGIN_KEEP_RELEASES=3` to keep the last 3 releases fully expanded
in `CHANGELOG.md`. Older entries are moved to a **Previous Releases** table (or
to separate archive files):

```
## v1.5.0 (2026-06-01)   ← new entry, always shown
...
## v1.4.0 (2026-05-01)   ← kept (N-1 existing)
...
## v1.3.0 (2026-04-01)   ← kept

## Previous Releases

| Version | Date | Link |
|---------|------|------|
| v1.2.0  | 2026-03-01 | [Release](…) |
| v1.1.0  | 2026-02-01 | [Release](…) |
```

Use `SEMREL_PLUGIN_ARCHIVE_LINK=file` to write each archived entry to
`changelogs/vX.Y.Z.md` instead (or `both` to do both). `SEMREL_RELEASE_URL`, if set in
the plugin's environment, is used to populate the Release links.

The returned `notes` always contain only the **new release entry** (for
release notes passed to provider plugins). The full updated `CHANGELOG.md` is
written directly to the file system when `SEMREL_PLUGIN_KEEP_RELEASES > 0`.

```
### 🏆 MVP
[@alice](https://github.com/alice) led the contributors this release.
```

## License

Apache-2.0

[plugin documentation]: https://www.semrel.io/plugins/generators/generator-changelog-md/
