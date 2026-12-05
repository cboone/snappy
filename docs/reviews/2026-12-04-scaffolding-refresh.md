# Scaffolding Refresh Review

The full review order used merge base `7b0f7123791e8d9e76805a55a225ab3b81595146`.
Reviewers ran read-only. Both cleanup scope recaptures and the branch review
recapture found no lasting reviewer changes.

## Anti-Patterns and Cleanup

| Round | Reviewer label | Severity | Resolution |
| --- | --- | --- | --- |
| Nit | important | Important | Dropped the global MD014 exemption. The existing Scrut directory exemptions cover the fixtures. |
| Nit | important | Important | Corrected the stale contributor lint invocation. |
| Nit | nit | Nit | Corrected the contributor formatter invocation. Extended SHA-pin discovery to every workflow. The pin test covers executable references. Version comments were checked directly against their tags. |
| Nit | suggestion | Nit | Dropped the redundant Prettier dependency ignore and consolidated the workflow parser's job lookup. |
| Nit and Important | suggestion | Nit | Kept independent test reads, standard hex decoding, and the separate GoReleaser test loader. Caching and refactoring the existing test offer little benefit for this scope. |
| Nit | nit | Nit | Recorded the existing GoReleaser 2.20.0 deprecations. The cask configuration is unchanged. |
| Important | important | Important | Audited the documented command class after the agent guide finding. Corrected stale commands on every verified path and recorded the sites in the [Make target audit](2026-12-04-make-target-audit.md). |

One Nit round and one Important round completed. Ended: fixes changed no
behavior in the Important round.

## Branch Review

The code, errors, tests, documentation, and types aspects completed one Nit
round.

| Reviewer label | Severity | Resolution |
| --- | --- | --- |
| important | Important | Matched the release caller against the pinned workflow's inputs, permissions, secret interface, and tag trigger. The isolated local build validated both macOS archives. The tag-triggered Actions workflow requires a release to verify end to end. |
| important | Important | Corrected two command descriptions in the shared agent guide, added the man-page prerequisite to the contributor guide, and restored the full-lint instructions. |
| suggestion | Nit | Explained the optional formatter prerequisites and distinguished the man-page plan's historical target name. |
| suggestion | Nit | Added workflow file names to test diagnostics and limited each test's decoding to its own fields. |
| suggestion | Nit | Checked both action reference locations with isolated mutations and added a valid scalar-permissions control. |

Ended: fixes changed no behavior. The prose trim applied one edit. The other
proposal was declined to keep the full lint and Go-only instructions explicit.
The comment trim had no eligible source comments. Action version annotations
record the release for each SHA.

## Template Choices and Validation

- Foundation, community policy, shared agent settings, and Scrut scaffolding
  already had the expected structure. The contributor and repository guides
  needed command corrections. The shared agent guide receives only the audited
  command and command-comment changes.
- CI uses the `v6.0.0` reusable workflows and Scrut setup action. The direct
  checkout and setup-go references use verified releases in their v6 lines. The
  text lint job reads npm tool versions from the committed lockfile. The CI
  triggers still cover README, man-page, and Scrut changes.
- Dependabot config schedules weekly updates for workflow, Go module, and npm
  dependencies. Existing npm ranges remain managed by the lockfile. No new
  scanner, linter, or dependency manager was introduced.
- The existing GoReleaser changelog filters and cask layout remain in place.
  GoReleaser 2.20.0 reported the same two cask deprecations on the base and
  branch. The local snapshot succeeded with publishing disabled. Both macOS
  archives matched their checksums and contained the binary, man page, and four
  shell completions. The pinned Actions wrapper uses GoReleaser 2.18.2.

## gh-actions Reference Audit

The full branch diff has six `cboone/gh-actions` uses. Each pins commit
`185c2dcbdbab13f26fa88412f7e972a958dbb135` and carries a `v6.0.0` comment.

| Caller | Reference checked |
| --- | --- |
| CI, `ci` | `.github/workflows/run-go-ci.yml` |
| CI, `text-lint` | `.github/workflows/lint-text.yml` |
| CI, `shell-lint` | `.github/workflows/lint-shell.yml` |
| CI, `github-lint` | `.github/workflows/lint-github-actions.yml` |
| CI, `test-scrut` | `actions/set-up-scrut` |
| Release, `release` | `.github/workflows/release-go-binaries.yml` |

The Scrut setup action's executable definition is identical at the previous
CI pin, `v4.1.0` (`bbe15187a1a8c60caded9295d1d2d90338a0bb93`), and the
`v6.0.0` pin above. The README is the only file in the action's directory
that changed between those revisions.

<!-- checked-plants:start -->

## Verified plants and controls

plant missing-ci-permissions: named assertion reached; red exit 1; restored; green exit 0.

plant ci-job-grants-write-access: named assertion reached; red exit 1; restored; green exit 0.

plant checkout-uses-a-moving-tag: named assertion reached; red exit 1; restored; green exit 0.

plant release-workflow-uses-a-tag: named assertion reached; red exit 1; restored; green exit 0.

plant new-workflow-uses-a-moving-tag: named assertion reached; red exit 1; restored; green exit 0.

control ci-job-reduces-access: green control verified; control exit 0; restored; green exit 0.

control pinned-workflow-with-scalar-permissions: green control verified; control exit 0; restored; green exit 0.

<!-- checked-plants:end -->
