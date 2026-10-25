# Fingerprint for the green record (#136, #185)

Question: how does todd say "this exact tree was green"? Two ways, timed on
todd's own checkout (2026-10-25, local host, warm disk cache, `run.sh`):

| | how | files | time |
|---|---|---|---|
| A | git tree hash: `git add -A` into a temp index, `git write-tree` | 502 | ~40 ms |
| B | todd's walk (like `covcache.Scan`, every file but `.git`), sha256 | 15 942 | ~430 ms |

Same hash on every run for both.

What each one sees:

- A leaves out git-ignored files (`node_modules/`, logs, `.idea/`,
  `settings.local.json`). But todd's shadow copy, and so the tests, see them.
  A change to an ignored file the tests read (generated code, a local config)
  would keep A's hash: a stale "green" record. Unsafe.
- A turns a nested git repo (`.claude/worktrees/*` here) into one gitlink
  (that repo's HEAD commit): edits inside it don't change A's hash. Unsafe
  for the same reason.
- B sees exactly what the shadow copy copies, so a record can only be wrong
  if a test reads outside the project. A change to any file, ignored ones
  included, means no record: the before-run happens, as today. Safe, only
  costs a missed skip.

Side finding: the shadow copy copies the same 15 942 files on every check,
mostly git-ignored (`poc/mutation/node_modules/` and the like).

B's walk could also compute git's own blob and tree hashes (sha1 of
`blob <len>\0<content>`, then tree objects) instead of sha256. Then a clean
tree's fingerprint would equal `HEAD^{tree}`, and the files would still be
B's. Worth it only if a record needs to point at a git commit.
