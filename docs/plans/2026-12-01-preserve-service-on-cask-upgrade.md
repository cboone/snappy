# Preserve the service on cask upgrade

The cask installs a stable `bin/snappy` link. The service installer resolves the
link into the Caskroom before writing the plist, and Homebrew runs the cask's
LaunchAgent removal directive during upgrades. Both behaviors must change so the
service starts after a subsequent upgrade.

- Move LaunchAgent cleanup from `uninstall` to `zap` in the generated cask.
- Record the cask's stable link when it resolves to the running executable.
- Document the one-time service reinstall after upgrading from the old cask.
- Test the cask configuration and simulate replacing the link and removing the
  old executable with a temporary LaunchAgent and a launchctl test double.

The next release publishes the cask change. Local validation uses fixtures.

## Local review

- Anti-pattern and four cleanup reviews, two rounds. The Nit round classified a
  symlinked Caskroom losing the Homebrew prefix as Important. The resolver now
  checks the invocation prefix as well as the resolved path. The same round
  reported the existing GoReleaser deprecations as Nit. Both the base and the
  branch returned exit 2 for `url.verified` and `hooks.post.install`. Recorded
  without changing unrelated release settings. The cleanup reviews found no
  changes in either round. Clean at Important.
- Code, errors, tests, comments, and types, one Nit round. The tests reviewer
  classified missing coverage for direct Caskroom invocation as Important.
  Added the fixture and planted that regression. Ended because the fix changed
  only tests.
- One trim round for comments and prose. Comments needed no edits. The README
  migration leads with the action and this plan's explanation is shorter.
- Go lint flagged the upgrade test's complexity after the direct invocation
  case was added. Fixture setup moved to a helper.

<!-- checked-plants:start -->

## Verified plants and controls

plant restore-uninstall-launchctl: named assertion reached; red exit 1; restored; green exit 0.

plant record-versioned-executable: named assertion reached; red exit 1; restored; green exit 0.

plant accept-unrelated-cask-link: named assertion reached; red exit 1; restored; green exit 0.

plant ignore-invocation-prefix: named assertion reached; red exit 1; restored; green exit 0.

plant ignore-staged-cask-invocation: named assertion reached; red exit 1; restored; green exit 0.

<!-- checked-plants:end -->
