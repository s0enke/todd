# Detecting code writes made through the shell (#10)

Research date 2026-12-17. Question: how can todd detect, or prevent, an agent that writes project files through Bash (`perl -0pi`, `sed -i`, `python -c`, `cat <<EOF >`, `cp`, `git checkout`, a container with the repo bind-mounted) instead of Edit/Write? And which option fits todd?

Sources: Claude Code docs fetched as Markdown from code.claude.com on 2026-12-17; man7.org man pages; Apple developer docs; git-scm.com; source at pinned commits (sandbox-runtime `18a8172`, openai/codex `4e9173162`, gemini-cli `34a994f4e`, tdd-enforcer `b87eba3`, nono `2568fb93b`). Labels: **measured** = run here, **source** = linked, **inferred** = my reasoning, not checked.

Measurements ran on a scratch clone of this repo at `a0a64e92` (1,851 tracked files, 13 MB tree, 9.7 MB `.git`): Linux amd64, 4 cores, ext4, kernel 6.12, git 2.47.3, warm page cache, median of 10–30 runs. One read-only `git status` ran on the guarded checkout (1,706 tracked files). Nothing ran on macOS, and nothing ran in Docker.

## Summary

| Option | Catches | Cost per Bash call | Needs | Fits todd |
|---|---|---|---|---|
| **Tree snapshot before and after each call** (Q23, #10) | every write route that changes a non-ignored file in the repo; container writes: Linux inferred, OrbStack not checked | ~11–14 ms before, ~20 ms after, + ~13 ms to revert (measured, Linux) + two todd hook starts (not measured) | git, nothing else | **yes, primary** |
| Claude Code sandbox with `sandbox.filesystem.denyWrite` on code dirs | host-native shell writes (`perl`, `sed`, `python`, redirects), before they land | ~0 for todd | bubblewrap+socat on Linux; network allowlist; no Docker socket | optional extra layer; can't see container writes |
| Claude Code `bashEditDiff` | changed files under git during a Bash call | free | user or managed setting | hint only: docs say "not to enforce a policy" |
| Permission rules `Edit(path)` deny | redirect targets and a few known commands | free | — | no: also blocks the Edit tool, misses scripts and here-docs |
| fanotify / Endpoint Security attribution | writes per process | daemon | root (CAP_SYS_ADMIN / Apple entitlement + root + Full Disk Access) | no |
| Landlock / Seatbelt around Bash (own wrapper, nono) | writes of the wrapped process tree | ~0 | none (unprivileged) | no: same blind spot for Docker as the sandbox |
| PATH shims (isthisai) | named tools via PATH | ~0 | — | already ruled out (absolute paths, redirects, containers) |

- **Recommendation.** Build #10's bracket. Snapshot the tree as a git tree object before each Bash, PowerShell, Monitor or MCP call. After it (success **and** failure), diff the trees, classify the changed paths with the language adapter, and revert or judge the code paths. Re-compare at the next PreToolUse and at Stop to catch background writes. It reads the file system, so it should also see writes from inside Docker (Linux: inferred; OrbStack: not checked, open question 2). Every confinement or attribution mechanism keys on the process tree, and container writes come from the Docker daemon or VM, not from the Bash process tree (inferred).
- **Exemptions.** The ticket's command-prefix list (gofmt, …) is string matching on command text, which CLAUDE.md ranks last. Judge the diff instead: a formatter's output equals the formatter run on the before tree; a gopls/rf change goes through the existing tree check as a green→green refactor (`check.CheckTreeOf`).
- **Optional prevention layer.** Turn on Claude Code's sandbox with `denyWrite` on the code directories, `failIfUnavailable: true` and `allowUnsandboxedCommands: false`. It would have blocked today's `perl -0pi` before it wrote, if that ran on the host (inferred). It does not cover `docker compose run`, and "Bash sandboxing isn't a security boundary" (docs).

## 1. Claude Code: hooks, permissions, sandbox

**PreToolUse for Bash** ([hooks](https://code.claude.com/docs/en/hooks)). Input: `tool_name`, `tool_use_id`, and `tool_input` with `command`, `description`, `timeout`, `run_in_background`. The hook can allow, deny, ask or defer, and can rewrite the input (`updatedInput`, "Replaces the entire input object"). So a pre hook could wrap the command in a sandbox launcher, but that is rewriting command text.

**PostToolUse** "Runs immediately after a tool completes successfully." Its decision control (source, same page):
- `decision: "block"` "adds the `reason` next to the tool result. Claude still sees the original output."
- `updatedToolOutput` replaces what Claude sees, but: "The tool has already run by the time the hook fires, so any files written … have already taken effect."
- So a hook cannot revert through Claude Code. todd must write the files back itself. Command hooks "run outside the sandbox, with the same access you have" ([sandboxing](https://code.claude.com/docs/en/sandboxing)), so they can.
- The docs suggest this exact pattern: "To run a hook after any tool completes successfully, omit the `matcher` or set it to `"*"`. Your hook can then discover what changed itself, for example by running `git status --porcelain` … For tool calls that fail, add the same hook under PostToolUseFailure." And: "Claude Code doesn't run a `PostToolUse` hook matching `Edit|Write` when a `Bash` command … rewrites the same file."

**Failed calls.** `perl -pi … && false` ends in **PostToolUseFailure**, which only offers `additionalContext` (source). The bracket needs both events. The revert still works there, since the hook writes the files itself (inferred).

**Parallel calls.** "`PostToolUse` fires once per tool, which means it fires concurrently when Claude makes parallel tool calls." **PostToolBatch** fires once per batch, and `decision: "block"` there "stops the agentic loop before the next model call" (source).

**Background commands.** `run_in_background: true` returns at once. A foreground command can also move to the background at its timeout ([tools reference](https://code.claude.com/docs/en/tools-reference)). Its writes land after PostToolUse (inferred), so only a later comparison sees them.

**`bashEditDiff`** ([hooks, Bash section](https://code.claude.com/docs/en/hooks)). When `bashEditDiffEnabled` is on, PostToolUse for Bash gets `tool_response.bashEditDiff`: `changedFiles` (≤ 200, absolute), `createdFiles`, `deletedFiles`, `unavailable`, `skipped` ("a Git command that moves the working tree, such as `git checkout` or `git stash`, so Claude Code takes no diff") and `shared` (another Bash call ran in the same repo at the same time). Limits, quoted:
- "The list is best effort and in public beta … Use the list to find what to review, not to enforce a policy."
- "Files that Git ignores and files in submodules aren't listed." "Background commands and read-only commands carry no diff."
- `true` "counts only from your user settings, JSON passed with `--settings`, or managed settings" ([settings](https://code.claude.com/docs/en/settings-reference)), so a project can't turn it on.
- Verdict: a hint for the deny message at most. The owning tool for "what changed" is git on the file system, which todd can ask itself.

**`CLAUDE_CODE_THRIFTY_SONIC`** appears in none of the fetched pages (env vars, settings, hooks, tools reference). The hooks page does describe a mode in which "Claude Code directs Claude to edit files through Bash", in auto and `bypassPermissions` mode. That this is what the flag toggles is inferred.

**FileChanged** fires for writes by any process, but its matcher "is split on `|` and each segment is registered as a literal filename in the working directory", and it has "no decision control" (source). It doesn't fit a whole tree.

**Permission rules don't cover shell writes** ([permissions](https://code.claude.com/docs/en/permissions)).
- "`Edit` rules apply to all built-in tools that edit files."
- In Bash they apply only to redirect targets and "file commands it recognizes, such as `cat`, `head`, `tail`, `sed`, and `tee`". "Targets with no file behind them aren't checked: … here-docs and here-strings." A "subprocess that reads or writes files indirectly, like a Python or Node script" is not covered.
- An `Edit` deny rule on code paths would also block todd's Edit-tool path. So it is the wrong tool.

**Claude Code's sandbox** ([sandboxing](https://code.claude.com/docs/en/sandboxing), [reference](https://code.claude.com/docs/en/sandbox-reference), [settings](https://code.claude.com/docs/en/settings-reference)).
- It covers Bash, PowerShell and Monitor commands and their children. Read/Edit/Write "run outside the sandbox", as do hooks and local MCP servers. "If Claude changes a file with a shell command such as `sed`, that command runs in the sandbox by default."
- It is off by default. "Bash sandboxing isn't a security boundary … One way is to have Claude rerun a command outside the sandbox." `allowUnsandboxedCommands: false` removes the retry. `failIfUnavailable: true` stops it running unsandboxed when bubblewrap is missing.
- `sandbox.filesystem.denyWrite` blocks "paths inside a directory that is otherwise writable". `Edit` allow/deny rules are merged into `allowWrite`/`denyWrite`. So use `denyWrite` itself: it limits only sandboxed commands and leaves the Edit tool alone.
- Wildcards: on macOS `*`, `?` and `**` work; on Linux `allowWrite`/`denyWrite` take "Only a trailing `/**`". Linux can deny `./internal` and `./cmd`. It can't deny `**/*_test.go`, and each of todd's root-level `.go` files would need its own entry, while a new root file is not covered (inferred from the table).
- **Docker.** On Linux, "the sandbox's seccomp filter blocks `socket(AF_UNIX, ...)` calls". `allowAllUnixSockets` lets commands reach "every Unix socket, including the Docker socket, which can give control of the host". On macOS only paths in `allowUnixSockets` are allowed. The `excludedCommands` docs warn: "Claude can edit a script or Docker Compose file first, then run it unsandboxed." So `docker compose run … rf` must reach the daemon, and the daemon's container writes the bind mount outside the sandboxed tree (inferred). The sandbox can't judge or stop container writes.
- Network: unknown hosts are asked about, or handled by the permission mode (table in the reference). `gh` and the Go proxy need an allowlist. This is a setup cost.

**sandbox-runtime** (`anthropic-experimental/sandbox-runtime` now redirects to [anthropics/sandbox-runtime](https://github.com/anthropics/sandbox-runtime/tree/18a8172), v0.0.83). It uses `sandbox-exec` on macOS and bubblewrap on Linux. On Linux "`allowWrite` / `denyWrite` take literal paths"; macOS takes git-style globs. On macOS it can "tap into the system's sandbox violation log store", so a blocked write is reported. That is useful as a reason for the agent, not as a detector of writes that succeeded.

## 2. Snapshot and compare around each call

**Measured costs** (setup above):

| Step | Median (min–max) |
|---|---|
| `git --version` (process start floor) | 2.9 ms |
| `git status --porcelain=v2 -z -uall` | 8.2 ms (7.3–13.1) |
| same, `core.untrackedCache=true` | 7.5 ms |
| `git status -uno` / `git diff-files` (tracked only) | 6.1 / 4.4 ms |
| `git ls-files -o --exclude-standard` (untracked only) | 6.5 ms |
| same status on the guarded checkout | 8.7 ms |
| **pre snapshot**: copy index to a temp file, `add -A`, `write-tree` | **11.3 ms** (10.4–16.3) |
| same, blobs into a separate object dir (`GIT_OBJECT_DIRECTORY` + alternates) | 14.4 ms |
| **post snapshot** + `diff-tree` against the pre tree, 1 changed file | **20.8 ms** |
| same, 1 changed + 20 new files | 19.4 ms |
| revert 3 paths (`git restore --source=<pre> --worktree`, `rm` of new ones) | 13 ms (one run) |
| `git stash create`, 1 modified file / clean tree | 14.8 / 6.1 ms |
| full content hash of all listed files: `git hash-object --stdin-paths` / `sha1sum` | 39.0 / 23.8 ms |
| stat walk (`find -printf '%T@ %s'`) | 9.5 ms |

**Round trip (measured).** `perl -0pi` on a `_test.go`, one new `.go` file and one deleted `.md`: `diff-tree` listed `M`, `A`, `D`. After the revert, a new snapshot equalled the pre tree. `touch` on a file without a content change: `git status` listed nothing.

**Choice of snapshot.**
- The status list alone can't revert: it names paths but holds no before content of untracked or dirty files. A tree object holds both. tdd-enforcer reached the same conclusion: it "deliberately avoids `git stash create --include-untracked`" because it "does not capture untracked content — which made a revert delete files that existed before the call" ([engine/git.ts](https://github.com/Cyclone1070/tdd-enforcer/blob/b87eba3/engine/git.ts)). `git stash create` takes only a message ([git-stash](https://git-scm.com/docs/git-stash)).
- Use a temp index, so the agent's real index is never touched. Use a separate object dir, so snapshot blobs stay out of `.git/objects`: +3 ms.
- The untracked cache gains 0.7 ms at this size. fsmonitor: git 2.47.3 here says "fsmonitor--daemon not supported on this platform" (measured). Linux support came in git 2.55.0: "The fsmonitor daemon has been implemented for Linux" ([RelNotes 2.55.0](https://github.com/git/git/blob/2b8f67cf0/Documentation/RelNotes/2.55.0.adoc)), using inotify with "per-user limits on the number of watches" ([git-fsmonitor--daemon](https://git-scm.com/docs/git-fsmonitor--daemon)). At ~8 ms it isn't worth a daemon.

**Pitfalls.**
- **Racy index (measured).** On a fresh clone every `status` took 39.6 ms. `GIT_TRACE2_PERF` shows 33.6 ms in `refresh` with `sum_lstat:1851`. The likely cause is git's racy-clean rule: when an entry's "`st_mtime` is the same as (or newer than) the timestamp of the index file itself", git "also compares the contents" ([racy-git](https://github.com/git/git/blob/2b8f67cf0/Documentation/technical/racy-git.adoc)); a checkout writes files and index in the same second (cause inferred from the doc, not traced further). A plain `git status` right after the clone (same second) didn't fix it. One run two seconds later did: 7.5 ms, `sum_lstat:0`. `--no-optional-locks`, which a guard wants, never writes the refreshed index back, so the cost repeats. A temp index copied from a stale index inherits it. Keep todd's temp index between calls and refresh it once (inferred).
- **Stat data is enough by default (measured).** An in-place write of the same size (`dd conv=notrunc`), with the mtime set back by `touch -r`, still showed as ` M`: the ctime changed, and `core.trustCtime` is "True by default" ([git-config](https://git-scm.com/docs/git-config)). With `-c core.trustCtime=false` the same write was missed. So todd should not run with `trustCtime=false`, or should hash everything (+24–39 ms, measured).
- **Ignored files are invisible.** A `.go` file in a git-ignored directory still compiles. A cheap check is `git ls-files -o -i --exclude-standard` (~6 ms) filtered by the adapter's `Classify` (inferred).
- **Concurrent writers.** An IDE, a human, another session or a background job that writes during the call looks like the call's write. File state can't tell them apart (inferred). Claude Code's own `shared` flag admits the same limit.
- **The guard's own writes.** todd's caches live in `os.UserCacheDir()`, "never in the project" (`internal/covcache/covcache.go`). In the tree, todd writes only reverts, and those happen inside the hook (source: code; inferred that nothing else writes).
- **Git commands that move HEAD.** `git checkout <branch>`, `reset --hard`, `stash pop` and `pull` change HEAD and the index along with the files. A worktree-only revert then leaves HEAD and the files out of step (inferred). Record HEAD in the snapshot. When HEAD moved, report instead of reverting, or revert HEAD too (maintainer's call). `git commit` moves HEAD but leaves the files, so it gives no code diff (inferred).
- **Container writes.** On Linux a bind mount is the same host inode, so the host sees the write once the container exits (inferred, standard bind-mount semantics). OrbStack on macOS uses "VirtioFS technology" for bind mounts ([OrbStack docs](https://docs.orbstack.dev/docker/file-sharing)). The page says nothing about write-back timing. Whether host `git status` sees a container write as soon as `docker compose run --rm` returns is not checked (open question 2).

## 3. OS-level mechanisms

| Mechanism | Who wrote it? | Confine a tree? | Privileges | Container writes |
|---|---|---|---|---|
| inotify | no: "provides no information about the user or process" ([inotify(7)](https://man7.org/linux/man-pages/man7/inotify.7.html)) | no | none | Linux: same inode, seen (inferred) |
| fanotify | yes: `pid` "of the process that caused the event" ([fanotify(7)](https://man7.org/linux/man-pages/man7/fanotify.7.html)) | permission events only with CAP_SYS_ADMIN | unprivileged since 5.13: inode marks only, no mount/filesystem marks, and no pid "unless the listening process itself generated the event" ([fanotify_init(2)](https://man7.org/linux/man-pages/man2/fanotify_init.2.html)) | pid is the container's process, whose parent is the container runtime, not Bash (inferred) |
| Landlock | — | yes: a thread and "its future children" ([landlock(7)](https://man7.org/linux/man-pages/man7/landlock.7.html)) | none | daemon writes not confined (inferred). ABI 9 (kernel 7.1) adds `LANDLOCK_ACCESS_FS_RESOLVE_UNIX` to block pathname sockets like the Docker socket; kernel 6.12 here has ABI 6 |
| bubblewrap (+seccomp) | — | yes, by bind-mounting paths read-only (`--ro-bind`) | "unprivileged users" via user namespaces ([README](https://github.com/containers/bubblewrap/blob/10041dc38/README.md)) | daemon writes not confined (inferred) |
| ptrace / seccomp / eBPF tracing | see [process-tree-file-tracing.md](process-tree-file-tracing.md) | — | ptrace none; eBPF root or caps | — |
| FSEvents | nothing in the fetched pages; the only process filter is `kFSEventStreamCreateFlagIgnoreSelf`: "Don't send events that were triggered by the current process" ([flag](https://developer.apple.com/documentation/coreservices/1455376-fseventstreamcreateflags/kfseventstreamcreateflagignoreself)) | no | none (inferred) | host APFS, so likely seen (inferred) |
| Endpoint Security | yes: `ES_EVENT_TYPE_NOTIFY_WRITE`, `AUTH_OPEN`/`CREATE`/`RENAME`/`UNLINK`; `es_process_t` has `ppid`, `original_ppid`, `responsible_audit_token` ([Endpoint Security](https://developer.apple.com/documentation/endpointsecurity)) | AUTH events can deny | Apple-granted `com.apple.developer.endpoint-security.client` entitlement, Full Disk Access via TCC, and root (`ES_NEW_CLIENT_RESULT_ERR_NOT_PRIVILEGED`: "The caller isn't running as root") | the writer is OrbStack's process, not Bash (inferred) |
| `sandbox-exec` (Seatbelt) | violation log (srt) | yes, "for the full subprocess tree" (Cursor run modes, §4); profiles take `regex` (Codex: `(require-not (regex …))`, [seatbelt.rs](https://github.com/openai/codex/blob/4e9173162/codex-rs/sandboxing/src/seatbelt.rs)) | none: nono, which uses it, is "Unprivileged … no root privileges required" ([README](https://github.com/nolabs-ai/nono/blob/2568fb93b/README.md)) | not confined unless the profile blocks the Docker socket (inferred) |

Notes:
- FSEvents' default granularity "is at a directory level. It tells you only that something in the directory has changed, but does not tell you what changed", and the daemon coalesces events ([FSEvents guide](https://developer.apple.com/library/archive/documentation/Darwin/Conceptual/FSEvents_ProgGuide/TechnologyOverview/TechnologyOverview.html)). `kFSEventStreamCreateFlagFileEvents` gives "events about individual files" ([flag](https://developer.apple.com/documentation/coreservices/1455376-fseventstreamcreateflags/kfseventstreamcreateflagfileevents)).
- `sandbox-exec(1)` says "The sandbox-exec command is DEPRECATED" ([man page mirror](https://keith.github.io/xcode-man-pages/sandbox-exec.1.html)). Claude Code's runtime, Codex, Cursor and Gemini CLI still use it.
- Landlock rules grant access per file hierarchy. Creating a file is a right on the directory (`LANDLOCK_ACCESS_FS_MAKE_REG`). So "no new `*.go` here, but `notes.md` is fine" can't be expressed (inferred from the rule model). nono adds that a file-level grant "goes stale if the file is replaced via such an atomic write" ([landlock.mdx](https://github.com/nolabs-ai/nono/blob/2568fb93b/docs/cli/internals/landlock.mdx)).
- **The common blind spot (inferred).** Edit/Write are done by Claude Code's own process, and Bash is its child. A process-tree sandbox around the whole agent therefore can't let Edit write while stopping Bash. A sandbox around Bash alone (Claude Code's, or a wrapper via `updatedInput`) can't follow a write handed to the Docker daemon. todd's legitimate tool writes (gopls, rf) take that same Docker route.

## 4. Prior art

| Tool | What it does with shell writes | Source |
|---|---|---|
| Claude Code sandbox | path-based write limits for Bash/PowerShell/Monitor; off by default; retry outside unless disabled | §1 |
| Claude Code checkpoints | "A file that only Bash commands changed isn't tracked and stays as it is." | [checkpointing](https://code.claude.com/docs/en/checkpointing) |
| Codex CLI | `workspace-write` default; bubblewrap + seccomp on Linux (`--ro-bind / /`, writable roots re-bound, protected subpaths such as `.git` read-only); the legacy Landlock mode "is rejected … because it cannot isolate app-server Unix sockets"; Seatbelt on macOS. Path only, no content check | [linux-sandbox README](https://github.com/openai/codex/blob/4e9173162/codex-rs/linux-sandbox/README.md), [sandboxing](https://developers.openai.com/codex/concepts/sandboxing.md) |
| Cursor (pages as fetched name the product "Grok Build") | Seatbelt via `sandbox-exec` "for the full subprocess tree" on macOS; Landlock + seccomp on Linux (kernel 6.2+), bubblewrap fallback; workspace writable; protects `.git/config`, `.git/hooks`, `.vscode` | [run modes](https://cursor.com/docs/agent/security/run-modes.md) |
| Gemini CLI | Seatbelt profiles (`permissive-open` default: "Write restrictions") or a container (docker, podman, runsc, lxc) | [sandbox.md](https://github.com/google-gemini/gemini-cli/blob/34a994f4e/docs/cli/sandbox.md) |
| aider | commits each of its own edits; nothing on shell writes in its git docs | [git.md](https://github.com/Aider-AI/aider/blob/5dc9490bb/aider/website/docs/git.md) |
| **tdd-enforcer** | the closest match to #10: "`bash`, MCP tools, and any other tool get a snapshot-and-revert bracket"; private repo `.tdd/.git`; `add -A` + `write-tree` + `commit-tree`; revert is "path-scoped by the phase rules: only changed-and-locked files are touched, so concurrent changes are never clobbered"; background bash "diffed and reverted when the job settles"; "a file written by an MCP server's own separate process cannot be attributed to the call" | [README](https://github.com/Cyclone1070/tdd-enforcer/blob/b87eba3/README.md) |
| **nono** | wraps the whole agent: `nono run --profile nolabs-ai/claude -- claude`; Landlock on Linux, Seatbelt on macOS, unprivileged; rollback takes "a baseline snapshot … before the command starts" and "a final snapshot after the command exits" (SHA-256 content store, gitignore-aware), i.e. per session, not per tool call; tool mediation by PATH shims, with direct exec of a mediated binary by absolute path denied | [README](https://github.com/nolabs-ai/nono/blob/2568fb93b/README.md), [atomic-rollbacks](https://github.com/nolabs-ai/nono/blob/2568fb93b/docs/cli/features/atomic-rollbacks.mdx), [claude](https://github.com/nolabs-ai/nono/blob/2568fb93b/docs/cli/clients/claude.mdx), [tool-sandbox](https://github.com/nolabs-ai/nono/blob/2568fb93b/docs/cli/features/tool-sandbox.mdx) |
| OpenHands | not checked | — |
| isthisai | agent detector for PATH shims; ruled out in #10 | — |

**nono for todd (inferred).** The session sandbox can't tell Edit from Bash, for the reason in §3. Its rollback is per session, not per call. Its command mediation is the PATH-shim approach #10 already rejected, though it does close the absolute-path hole for the commands it mediates. It fits as an outer layer (writes outside the repo, credentials), not as the bypass detector.

## 5. Recommendation for todd

**Detect: build #10's bracket (primary).**
1. Hooks: add PreToolUse, PostToolUse **and PostToolUseFailure** groups for the tools that write by themselves: `Bash|PowerShell|Monitor|mcp__.*` (02-night.md notes plugin MCP tools are `mcp__plugin_…`, which `mcp__.*` matches). Leave out the already judged Edit|Write|MultiEdit|NotebookEdit, read-only tools, and `Agent`/`Workflow`: hooks fire inside subagents ([02-night.md](02-night.md)), so a subagent's own judged edits would look like the parent's bypass. The decision rests on `tool_name`, a structured field.
2. Pre: snapshot = temp index kept in todd's cache dir, `add -A`, `write-tree` into a separate object dir. Store `{tool_use_id → tree, HEAD}`. ~11–14 ms (measured).
3. Post: snapshot again and `diff-tree` against the pre tree. Classify each path with the adapter (`Classify`, as `cycle.CodeClean` already does). For code paths, revert only those paths and return `decision: block`, naming the paths and "use Edit/Write". On PostToolUseFailure, do the same revert and say it in `additionalContext`, the only field that event takes. ~20 ms, + ~13 ms when it reverts (measured).
4. Subtract judged writes (inferred design). Subagents run in the background by default ([tools reference](https://code.claude.com/docs/en/tools-reference)), so their Edit/Write calls can land during a Bash call. todd's own Edit/Write hooks record each path and blob they let through in the cache dir. A changed path whose new blob todd let through since the snapshot is not a bypass. Everything else is.
5. Drift: at every PreToolUse and at Stop, compare with the last post snapshot, minus judged writes. A code change in between is a deferred or background write (pattern from [02-night.md](02-night.md), Q3). The human's own edits between turns land here too: re-baseline at UserPromptSubmit, or only report drift and leave the verdict to the Stop check (maintainer's call).
6. HEAD moved: don't revert the worktree blindly (§2).

**Exemptions without matching command text.** CLAUDE.md puts string matching on command text last, and a `bash_write_prefixes` list (Q23, Q31) is exactly that. 02-night.md already found that a prefix lets a chained write ride along. Two diff-based alternatives:
- Formatters: accept when every changed file equals the formatter's output on its before content (the owning tool answers; see [formatter-in-hook.md](formatter-in-hook.md)). The same-AST fast path (#94) is another form of this.
- Refactoring tools (gopls, rf, through Docker): judge the Bash call's code diff with the existing whole-tree check (`check.CheckTreeOf`, green→green plus R3) instead of reverting it. Then "Bash changed code" means "judged like a multi-file edit", which is what Q31 wants, and no exemption list is needed. Not run here, so its time per call is unknown. `CheckTreeOf` resolves the tree in the project's object store, so a tree written to a separate object dir must be made visible there first (inferred from `internal/check/check.go`).

Which of the two Bash verdicts to use, revert always (#10 as written) or judge and revert on deny, is the maintainer's choice. If a prefix list stays, it needs the maintainer's OK and a debt entry in `docs/decisions.md`.

**Prevent (optional).** In project settings (the sandbox keys have scope "Any file", and the `/sandbox` panel writes `sandbox.enabled` to `.claude/settings.local.json`, [settings](https://code.claude.com/docs/en/settings-reference)): `sandbox.enabled`, `failIfUnavailable: true`, `allowUnsandboxedCommands: false`, and `filesystem.denyWrite` with the code directories. It blocks host-native shell writes before they land, which covers today's incident. The costs: a network allowlist (`gh`, the Go proxy), no Docker socket unless allowed (and allowing it is a way around), literal paths only on Linux. "Bash sandboxing isn't a security boundary" (docs). Whether a plugin can ship these settings is not checked.

**Cost per Bash call (Linux, measured parts).** About 31–35 ms of git work, plus two todd starts and Claude Code's hook overhead (not measured; a git start costs 2.9 ms). That is small next to a Bash call that runs a container. Read-only tools return early. macOS (APFS, OrbStack) is not measured.

**What stays uncovered.**
- Writes outside the repo: module cache, `GOPATH`, `~/.cache`, a `go.work` or `replace` target outside the tree ([02-night.md](02-night.md)).
- Git-ignored paths, unless the ignored-code check (§2) is added.
- Writes by other processes during a call (IDE, human, another session): reported as a bypass by this call. File state can't attribute them.
- A hook that times out or crashes: PostToolUse can't fail closed; the pre hook can (`onFailure: block`).
- A write that lands after the last snapshot of the session, e.g. a background job still running at Stop.

## Open questions

1. macOS numbers: run the §2 commands on the Mac (APFS) with `--no-optional-locks`, and time a todd hook start there.
2. OrbStack visibility: `docker compose run --rm -T <svc> sh -c 'echo "// x" >> <file>_test.go'`, then at once on the host `git status --porcelain`. Expected: ` M <file>_test.go`. Also check that the mtime changes.
3. Does Claude Code run two Bash calls of one agent at the same time, or only across subagents? The docs show concurrent PostToolUse and the `shared` flag; not tested.
4. Can a Claude Code plugin ship `sandbox` settings, or only hooks?
5. Revert always, or judge and revert on deny, for Bash code writes? And HEAD-moving git commands: report, or revert HEAD too?
6. `CLAUDE_CODE_THRIFTY_SONIC` is undocumented in the fetched pages. Its link to the "directs Claude to edit files through Bash" mode is inferred.

Related: #10, Q3, Q8, Q23, Q24, Q31; [02-night.md](02-night.md), [harness-compatibility.md](harness-compatibility.md), [process-tree-file-tracing.md](process-tree-file-tracing.md), [formatter-in-hook.md](formatter-in-hook.md).
