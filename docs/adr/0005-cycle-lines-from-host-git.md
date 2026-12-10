# todd finds the cycle's changed lines with git on the host, not the mutation tool

Superseded for which code the mutation tool mutates by [0010](0010-changed-lines-by-mutation-tool-diff-mode.md).

The over-implemented gate judges every production line the cycle changed since HEAD, in any file (#134). todd lists the changed and new production files with git in the project, diffs each against HEAD itself, and runs the mutation tool once per changed package in a shadow copy without `.git`. We do not use the mutation tool's own diff mode (mutago `--git-diff-lines`): it needs `.git` inside every shadow copy, and there it brought measured traps (`research/shadow-copy-with-git.md`): git's ownership check fails when the container user is not the file owner, `go build` starts stamping or failing on VCS info, repo config such as `diff.noprefix` changes the diff the tool reads, and `git add -N .` turns nested repos into gitlinks.

## Considered Options

- **mutago `--git-diff-lines` in a shadow copy with `.git`**: one mutation run for all packages, but every shadow copy and every tool run inside it changes; rejected for now. Revisit if one run per package gets too slow.

## Consequences

- One mutation run per changed package instead of one in total.
- Both ways read git's diff text (todd's `changedLines` reads hunk headers, as before): no gain on the deterministic-sources rule either way. Since #555 (2026-12-10, Q121) todd diffs in process and reads no diff text.
