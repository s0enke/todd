# Tree caches and external writes

**Question.** todd's last green record (path → content hash) is compared with the working tree at every check. Everything that differs counts as the current cycle's work. A `git merge`, `checkout`, `rebase` or `pull` changes files behind todd's back, and todd then blames the cycle for them and denies (fail-closed). ADR 0011 / Q86 say on purpose that git plays no part. The per-test result store (Q88) is keyed on the whole tree, so any outside write misses every entry. How do established tools notice that their cached view of a tree is stale when someone else writes it, and what do they do then? How does that map onto the options on the table: 1(a) move the record over outside changes that equal HEAD's blobs, 1(b) re-judge them once, 1(c) only report them, and 2) key caches on finer inputs?

Marks: **(S)** from a primary source (cited), **(M)** measured here, **(I)** inference. Sources are pinned to the commit cloned on 2026-12-10. Line numbers belong to that commit, not to the tags the older notes cite.

## Short answer

- **"Is my map stale?" is really two questions, and the tools keep them apart (I):**
  - **Cache validity.** Is this stored result still right for the current inputs? Every build and test cache answers it with content-addressed keys: Go, Bazel, Pants, Nix and Ekstazi.
    - An outside write changes the key, so it **misses; it never serves a stale result.**
    - When a cache loses track (watcher overflow, a restart), it assumes everything changed and re-checks: Bazel `EVERYTHING_MODIFIED` plus change pruning, Pants `invalidate_all`, Watchman's fresh instance, git fsmonitor's `/`.
    - todd's stores (Q74, Q88) and the coverage map already work this way. Outside writes cost them time, never correctness.
  - **Attribution.** Whose change is this? Only todd's last green asks it, and only this question produces wrong denies.
    - The tools that answer it all **name a VCS revision as the base and treat the delta from it as local work**. jj resets its working-copy base to git's new HEAD. Watchman and Buck2 use the merge-base with an upstream. Nix fingerprints a dirty tree as HEAD plus a hash of the dirty files.
    - IntelliJ keeps provenance by bracketing its own commands. Anything else that shows up is labelled "External change".
- **No tool carries a *verdict* across a VCS move without recomputing it.**
  - jj, Watchman and Nix move only the *base* and verify nothing.
  - Buck2, when `dice_clear_on_mergebase_change` is set, handles a merge-base move as a fresh instance. It sets a new file-system baseline and drops the dep files it fetched from the remote cache, keeping only the ones it built locally.
  - Gligoric's merge-aware test selection reuses a result only from a parent where that test ran.

  So 1(a) has prior art for moving attribution. It has none for treating the moved tree as verified (S, below).
- **1(a) reopens the hole ADR 0011 closed** unless it limits which HEAD it trusts. Nothing judges commits in this repo:
  - the `post` and `stop` hooks return at once ([main.go L58-L59](../cmd/todd/main.go#L58-L59));
  - `.git/hooks` holds only samples. `todd check-tree <base> <tree-ish>` exists for a pre-commit hook (#280, [e2e_commands_test.go L227-L229](../e2e_commands_test.go#L227-L229)) but is not wired here;
  - CI runs `make check` without todd's gates (#142, open).

  Even a wired pre-commit hook would let `--no-verify` through (I). An agent that writes code through Bash and commits it makes the working file equal HEAD's blob, and 1(a) would then wave it through. git's own `core.ignoreStat`, "trust what I wrote myself", carries the same documented failure (S).
- **Content equality is not enough as a trigger.** jj, Watchman's fat clock and Buck2 all *store the base revision* and act only when it *moves* (S). An agent's own revert to upstream content moves no base and must stay judged. So 1(a) needs a revision in the record, not just blob equality (I).
- **1(a) alone doesn't fix denies caused by failing tests.**
  - Pre-existing failures come from the map beside the record. `base.Map` reads HEAD's map only when no last-green map exists ([mapfile.go L91-L97](../internal/base/mapfile.go#L91-L97), Q120).
  - A test that the merged code breaks passed in that map, so it counts as broken against the cycle.
  - Only a run on the moved base (1(b)) can say which failures arrived with git. That run plays the role of a partial T0 (I).
- **Option 2 is a speed lever, not a fix for this bug.** It is already researched: testlog keys would have hit ~0 of 522 repeat minutes, `strace -f` keys ~40 % ([process-tree-file-tracing.md](../research/process-tree-file-tracing.md), measured there).
- **Recommendation (I), in order:**
  1. **1(c) now.**
     - Store in the record the merge base of HEAD and its upstream.
     - When that revision has moved, report the changed files that git brought in: those that differ between the old and new merge base, and whose content equals the new merge base's blob.
     - No verdict changes.
  2. **Then 1(a) + 1(b) as a "partial T0".** For exactly those files:
     - move the record;
     - run the tests once on the re-based tree, reusing Q88 results where they hit.

     Without a repository or an upstream, or while a git operation is in progress, keep today's behaviour.
  3. **Leave option 2 on its own track** (#404 / Q88).

## What the repo already settles

| Note | Already answers | Gap this note fills |
|---|---|---|
| [incremental-verification-baseline.md](../research/incremental-verification-baseline.md) | Keys must be content, not stat, where a wrong hit costs correctness. git racy-git, Go's 2 s cutoff, Bazel's granularity monitor. Hashing the todd checkout takes 0.33 s (measured there). Proposed storing the record as "HEAD commit + files that differ from HEAD" (§4.5 c). | That note proposed falling back to HEAD whenever HEAD moves; ADR 0011 rejected that. Here: how VCS-aware tools *re-base* instead of falling back. |
| [last-checked-tree-spike.md](../research/last-checked-tree-spike.md) / Q96 | A "last checked tree" baseline for affected tests is unsafe, so it was parked. 4 of 9 test-only refactor checks were followed by big map reruns (29.1 min); 3 of those came "after rebases, branch switches or 90 min of other work" (measured there). | The log can't see outside changes ("What the log can't tell"). No measurement of how often outside changes cause denies exists. |
| [Coverage cache invalidation.md](Coverage%20cache%20invalidation.md) | Go's test cache is package × args plus testlog inputs. Function-level keys for the map. | — |
| [test-result-cache.md](../research/test-result-cache.md), [mutation-cache-key.md](../research/mutation-cache-key.md), [process-tree-file-tracing.md](../research/process-tree-file-tracing.md) | Go testlog mechanics and gaps (children, the 2 s rule, module root only). Tracing options. Testlog keys hit ~0 %, strace ~40 % of repeat minutes. | Option 2 is fully covered there. Not repeated here. |
| Q78 / #446, #1082 | What the key hashes. `.toddignore` hides files from the record, the key and the map, so outside writes to listed files are already invisible. | — |
| Q86 / ADR 0011 | "a commit, checkout or reset moves no base". A lost record means a first run, and the tree before that check becomes T0. | 1(a) amends this. T0 is the existing concept that 1(a)+(b) reuse. |

**Repo facts checked for this note (S, code at `main` = `aa8d9036`):**
- The record is `{Files, Contents}`. It moves only on an allowed green that judged every production change (`Next`, [base.go L37-L50](../internal/base/base.go#L37-L50)).
- The map of the record's tree is saved beside it ([mapfile.go L15-L31](../internal/base/mapfile.go#L15-L31)). A test-edit move keeps the old map, because "an older map, of its own tree, only finds more stale units … never fewer" ([mapfile.go L33-L38](../internal/base/mapfile.go#L33-L38)). So moving the record without a run has a precedent (I).
- **No own-writes ledger exists.**
  - The base package writes `last-green.json`, `last-green-map.json`, `t0.json` and `skipbase.json` (grep of `covcache.Write`).
  - Beside them sit covcache's latest coverage map (with the tree it was built from), HEAD's map, and the outcome/result stores keyed by tree.
  - None of these lists the trees todd's allowed edits left: red edits refresh no map (Q96), and the stores record trees that ran, not writes.
- **No commit is judged here** (see the short answer). Bash writes are unjudged (#117; Q23's snapshot bracket, #10, is not built).
- **Measured:** the main checkout's reflog since 2026-11-10 shows 4 `pull --ff-only` and 1 clone. That count comes from reflog message text, used here only for research. The rate of outside changes in agent worktrees is unknown.

## 1. git's index: stat as a shortcut, content as the truth

| Mechanism | How staleness is detected | On an outside write |
|---|---|---|
| Stat data per entry: mode, mtime, ctime, uid, gid, ino, size; ns and dev off by default ([racy-git.adoc L23-L39](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/Documentation/technical/racy-git.adoc?plain=1#L23-L39)) | `lstat` differs → modified, "without even looking at their contents" | Re-hashes, and `--refresh` re-matches the stat data ([git-update-index.adoc L247-L256](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/Documentation/git-update-index.adoc?plain=1#L247-L256)) |
| **Racy git**: a same-size rewrite within the mtime granularity looks clean ([L60-L79](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/Documentation/technical/racy-git.adoc?plain=1#L60-L79)) | An entry whose mtime ≥ the index file's own mtime is compared by **content** (`is_racy_stat`, [read-cache.c L492-L508](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/read-cache.c#L492-L508)) | Racily clean entries get size 0 ("smudged") on the next index write, so they never match again ([racy-git.adoc L81-L125](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/Documentation/technical/racy-git.adoc?plain=1#L81-L125)) |
| **`core.ignoreStat` / assume-unchanged**: files git itself wrote are marked unchanged | Not at all: "Git will not normally detect changes to those files" ([core.adoc L280-L288](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/Documentation/config/core.adoc?plain=1#L280-L288), [git-update-index.adoc L333-L363](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/Documentation/git-update-index.adoc?plain=1#L333-L363)) | **Trusts its own writes; misses outside writes.** That is the failure mode of a provenance shortcut. |
| Untracked cache: directory mtimes | A directory's mtime unchanged → skip it; the filesystem must support this (`--test-untracked-cache`) ([L477-L507](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/Documentation/git-update-index.adoc?plain=1#L477-L507)) | Documented bugs where a directory was replaced by a symlink; the workaround is to turn the cache off once ([L509-L533](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/Documentation/git-update-index.adoc?plain=1#L509-L533)) |
| fsmonitor: a token (v2: a watchman clock) stored in the index | The hook lists "all files … that may have changed since the token"; it "should be inclusive" ([githooks.adoc L714-L748](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/Documentation/githooks.adoc?plain=1#L714-L748)) | Listed paths lose `CE_FSMONITOR_VALID`. A failed query or a "trivial response" (`/`) **invalidates everything** and falls back to lstat ([fsmonitor.c L644-L718](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/fsmonitor.c#L644-L718)). The daemon refuses network mounts by default and is bounded by inotify watch limits ([git-fsmonitor--daemon.adoc L73-L115](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/Documentation/git-fsmonitor--daemon.adoc?plain=1#L73-L115)) |
| Split index | Only a write optimisation: changes collect in `index`, the shared file stays ([L452-L475](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/Documentation/git-update-index.adoc?plain=1#L452-L475)) | — (not a staleness mechanism) |
| VCS-operation hooks | `post-checkout` (gets old and new HEAD), `post-merge` (**not run when the merge failed on conflicts**), `post-rewrite` (amend, rebase; filter tools "typically do not call it") ([githooks.adoc L196-L230, L629-L639](https://github.com/git/git/blob/effcdde351a5f37d13f21ce6d2af9c61f156cfe6/Documentation/githooks.adoc?plain=1#L196-L230)) | Hooks are notifications with gaps. `reset --hard` and `stash` have no hook in that list (I). They can't replace a content compare. |

**For todd (I):**
- todd hashes content at every check, so racy-git can't happen.
- The lesson is the other direction. Any shortcut that skips content (a stat cache, or "files I wrote") needs git's two safeguards: a racy-window rule, and never treating "I wrote it" as "it is unchanged" (`ignoreStat`).

## 2. Watchman and Sapling: clocks, fresh instances, recrawls

**Watchman (S):**
- **Clocks, not timestamps.** "Using a timestamp is prone to race conditions". A clock id "tick[s] as changes are detected rather than as time moves" ([clockspec.md L13-L22](https://github.com/facebook/watchman/blob/2042e792066157f539e4481712b1119e87dd29af/website/docs/clockspec.md?plain=1#L13-L22)).
- **Fresh instance.**
  - Triggers:
    - a clock from another Watchman process (a restart);
    - a blank clock;
    - a clock older than the last prune of deleted nodes ([file-query.md L70-L81](https://github.com/facebook/watchman/blob/2042e792066157f539e4481712b1119e87dd29af/website/docs/file-query.md?plain=1#L70-L81), [config.md L221-L230](https://github.com/facebook/watchman/blob/2042e792066157f539e4481712b1119e87dd29af/website/docs/config.md?plain=1#L221-L230)).
  - What it returns: all files as new, or nothing at all with `is_fresh_instance` set. Watchman doesn't guess. **It tells the client that it lost track.**
- **Recrawl on overflow.** inotify `IN_Q_OVERFLOW` → rescan the whole root, which "marks all files as changed" and pushes that to clients ([troubleshooting.md L26-L43](https://github.com/facebook/watchman/blob/2042e792066157f539e4481712b1119e87dd29af/website/docs/troubleshooting.md?plain=1#L26-L43)).
- **Cookies (happens-before).**
  - A query creates a cookie file and waits until its event arrives, so every change made before the query is seen ([cookies.md L21-L62](https://github.com/facebook/watchman/blob/2042e792066157f539e4481712b1119e87dd29af/website/docs/cookies.md?plain=1#L21-L62)).
  - On macOS, FSEvents gives no such guarantee. During "a large `git checkout` on a busy host", events arrived after the cookie, and the only mitigation is a settle period ([L84-L105](https://github.com/facebook/watchman/blob/2042e792066157f539e4481712b1119e87dd29af/website/docs/cookies.md?plain=1#L84-L105)).
- **SCM-aware queries: the closest prior art for attribution.**
  - The problem they solve: after a rebase, Watchman "will observe changes for all of the hundreds of files that changed across the rebase".
  - With `since: {scm: {mergebase-with: main}}`, the result names the merge base and lists only the files changed since that base, e.g. the user's two files "despite there being hundreds of files that were physically updated" ([scm-query.md L86-L93, L182-L226](https://github.com/facebook/watchman/blob/2042e792066157f539e4481712b1119e87dd29af/website/docs/scm-query.md?plain=1#L86-L226)).
  - The client is expected to load state for the merge-base revision and then apply the local delta. Watchman: "If your client doesn't know how to do this, then you shouldn't use this source control aware query mode!"
  - Subscriptions also defer events while the VCS updates the working copy (`defer_vcs`, `hg.update`), which needs "the cooperation of the source control system" ([L234-L239](https://github.com/facebook/watchman/blob/2042e792066157f539e4481712b1119e87dd29af/website/docs/scm-query.md?plain=1#L234-L239)).

**Sapling's working copy (S):**
- **The treestate stores the watchman clock and a sticky `NEED_CHECK` bit.**
  - Files Watchman reports get the bit ([treestate.rs L29-L43](https://github.com/facebook/sapling/blob/5f74685c8088ec513c2689da6c994ff02355e305/eden/scm/lib/workingcopy/src/filesystem/watchmanfs/treestate.rs#L29-L43)).
  - They keep it until checked.
- **On a fresh instance it checks every file Watchman returns**, and reports as deleted any tracked file Watchman didn't list ([watchmanfs.rs L588-L601](https://github.com/facebook/sapling/blob/5f74685c8088ec513c2689da6c994ff02355e305/eden/scm/lib/workingcopy/src/filesystem/watchmanfs/watchmanfs.rs#L588-L601)).
- **It writes the new clock into the treestate** when the treestate changed, after a fresh instance, or after more than 200 changed files ([L257-L263, L345-L349](https://github.com/facebook/sapling/blob/5f74685c8088ec513c2689da6c994ff02355e305/eden/scm/lib/workingcopy/src/filesystem/watchmanfs/watchmanfs.rs#L257-L263)).
- **Deciding whether a file changed:**
  - A different size, exec bit or symlink flag → changed.
  - `NEED_CHECK` or a different mtime → "maybe".
  - A "maybe" is settled by comparing the **disk bytes with the parent commit's blob**: equal means clean ([filechangedetector.rs L173-L242](https://github.com/facebook/sapling/blob/5f74685c8088ec513c2689da6c994ff02355e305/eden/scm/lib/workingcopy/src/filechangedetector.rs#L173-L242)).
  - So "content equals the committed blob" is Sapling's definition of *unmodified relative to the parent*. That is per-file prior art for 1(a)'s equality test, with the parent commit as the only base.
- **Clock recovery is manual.** After restoring a snapshot, `debugrefreshwatchmanclock` must run "before doing anything else" ([fsmonitor/\_\_init\_\_.py L350-L369](https://github.com/facebook/sapling/blob/5f74685c8088ec513c2689da6c994ff02355e305/eden/scm/sapling/ext/fsmonitor/__init__.py#L350-L369)).

## 3. Build systems

**Bazel (S):**
- **DiffAwareness.** One instance per package-path entry, asked for the changes at the start of each incremental build. `getDiff` "should be constant-time" ([DiffAwareness.java L24-L31](https://github.com/bazelbuild/bazel/blob/2e811449cc2bc8b30aa3f6d732f57d62b5c617d4/src/main/java/com/google/devtools/build/lib/skyframe/DiffAwareness.java#L24-L31)).
- **`--watchfs`**, off by default. Undefined "if your workspace is on a network file system, and files are edited on a remote machine" ([LocalDiffAwareness.java L51-L62](https://github.com/bazelbuild/bazel/blob/2e811449cc2bc8b30aa3f6d732f57d62b5c617d4/src/main/java/com/google/devtools/build/lib/skyframe/LocalDiffAwareness.java#L51-L62)).
- **Falls back to "everything modified"** ([L209-L228](https://github.com/bazelbuild/bazel/blob/2e811449cc2bc8b30aa3f6d732f57d62b5c617d4/src/main/java/com/google/devtools/build/lib/skyframe/LocalDiffAwareness.java#L209-L228)) in three cases: no old view (the first build), views out of sequence, or a watcher overflow.
- **A broken DiffAwareness is dropped with a warning:** "temporarily falling back to manually checking files for changes" ([DiffAwarenessManager.java L208-L217](https://github.com/bazelbuild/bazel/blob/2e811449cc2bc8b30aa3f6d732f57d62b5c617d4/src/main/java/com/google/devtools/build/lib/skyframe/DiffAwarenessManager.java#L208-L217)).
- **Without a watcher:**
  - Bottom-up invalidation "requires running `stat()` on all input files of the previous build".
  - **Change pruning** then "resurrects" dependents when a rebuilt node's value is unchanged ([skyframe.mdx L97-L121](https://github.com/bazelbuild/bazel/blob/2e811449cc2bc8b30aa3f6d732f57d62b5c617d4/docs/reference/skyframe.mdx?plain=1#L97-L121)).
  - `FilesystemValueChecker` finds dirty values "by accessing the filesystem directly", including outputs "modified externally" ([L81-L83, L211-L213](https://github.com/bazelbuild/bazel/blob/2e811449cc2bc8b30aa3f6d732f57d62b5c617d4/src/main/java/com/google/devtools/build/lib/skyframe/FilesystemValueChecker.java#L81-L83)).
- **The action cache sits behind Skyframe and survives restarts** ([codebase.mdx L1033-L1039](https://github.com/bazelbuild/bazel/blob/2e811449cc2bc8b30aa3f6d732f57d62b5c617d4/docs/contribute/codebase.mdx?plain=1#L1033-L1039)).
  - An action is up to date iff the stored digest equals the digest over the current input metadata.
  - A new action, a corrupted entry or a digest mismatch → execute ([ActionCacheChecker.java L246-L256, L578-L612](https://github.com/bazelbuild/bazel/blob/2e811449cc2bc8b30aa3f6d732f57d62b5c617d4/src/main/java/com/google/devtools/build/lib/actions/ActionCacheChecker.java#L246-L256)).
  - The cache keeps one entry per output path ([codebase.mdx L1044-L1045](https://github.com/bazelbuild/bazel/blob/2e811449cc2bc8b30aa3f6d732f57d62b5c617d4/docs/contribute/codebase.mdx?plain=1#L1044-L1045)). (I) So an outside write that leaves the inputs' digests as recorded (a touch, a revert before the next build) hits. Switching A → B → A rebuilds, because B's build replaced the entry.

**Buck2 (S):**
- **Watchman with SCM-aware queries.** On a fresh instance it calls `on_fresh_instance`, which means "all derived data should be invalidated" ([core.rs L317-L328](https://github.com/facebook/buck2/blob/004d2b5356af176816bc20e15fc1dc70a152a694/app/buck2_file_watcher/src/watchman/core.rs#L317-L328)).
- **A changed merge base is handled like a fresh instance** when `dice_clear_on_mergebase_change` is set ([L428-L460](https://github.com/facebook/buck2/blob/004d2b5356af176816bc20e15fc1dc70a152a694/app/buck2_file_watcher/src/watchman/core.rs#L428-L460)).
- **There, Buck2 sets the file-system baseline to the merge-base revision** when the events list everything since that base, otherwise to a unique baseline. It hands that baseline to DICE (`set_file_system_baseline`) and reports the step as `cleared_dice: true` ([interface.rs L444-L468](https://github.com/facebook/buck2/blob/004d2b5356af176816bc20e15fc1dc70a152a694/app/buck2_file_watcher/src/watchman/interface.rs#L444-L468)). How DICE drops its values was not read.
- **It drops the dep files it fetched from the remote cache, but keeps the ones it built locally** (`clear_non_local`). The comment weighs the two risks: flushing after a rebase from "X to X's parent" wastes work, while not flushing after "yesterday's stable to today's stable" fetches dep files that all miss ([L410-L429](https://github.com/facebook/buck2/blob/004d2b5356af176816bc20e15fc1dc70a152a694/app/buck2_file_watcher/src/watchman/interface.rs#L410-L429)).
  - This is **provenance used as a trust signal for cached data**: local or fetched.
- **The pitfall it hit, quoted:** an SCM-aware result after a merge-base move "lists only the files that differ from the *new* mergebase: it misses files changed between the two mergebases and local edits the checkout dropped". The fix asks again for everything since the last plain clock ([core.rs L572-L588](https://github.com/facebook/buck2/blob/004d2b5356af176816bc20e15fc1dc70a152a694/app/buck2_file_watcher/src/watchman/core.rs#L572-L588)).
- **DICE's design doc** gives every key an implicit "untracked input" for what it reads outside the graph, e.g. "a file-content key reads the disk" ([incrementality.md L76-L80](https://github.com/facebook/buck2/blob/004d2b5356af176816bc20e15fc1dc70a152a694/dice/docs/incrementality.md?plain=1#L76-L80)).

**Pants (S):**
- **A notify queue overflow (`Flag::Rescan`) → `invalidate_all`.** The watcher "will never restart on its own"; the consumer must re-initialize when liveness fails ([watch/lib.rs L239-L254](https://github.com/pantsbuild/pants/blob/50898cca0a6265d3da098cc67a018e6459e7bcc1/src/rust/watch/src/lib.rs#L239-L254)).
- **Processes are cached "precisely based on their inputs"** ([how-does-pants-work.mdx L30](https://github.com/pantsbuild/pants/blob/50898cca0a6265d3da098cc67a018e6459e7bcc1/docs/docs/introduction/how-does-pants-work.mdx?plain=1#L30)).
- **Each test file is one process,** so "only tests that depended on that changed file will need to rerun" ([test.mdx L13-L15](https://github.com/pantsbuild/pants/blob/50898cca0a6265d3da098cc67a018e6459e7bcc1/docs/docs/python/goals/test.mdx?plain=1#L13-L15)). That is option 2 by construction.

**Nix (S):**
- **The fingerprint of a local git input without a `rev`** is HEAD's revision plus `;d=` and a SHA-512 over the path and content of every modified file and the path of every deleted one ([git.cc L1133-L1162](https://github.com/NixOS/nix/blob/8d53aae8b331c37b217fa7ca683c1afed530080d/src/libfetchers/git.cc#L1133-L1162)).
- **The fingerprint keys two caches:** the eval cache ([flake.cc L1043-L1047](https://github.com/NixOS/nix/blob/8d53aae8b331c37b217fa7ca683c1afed530080d/src/libflake/flake.cc#L1043-L1047)) and the source-to-store hash cache ([fetch-to-store.cc L63-L70](https://github.com/NixOS/nix/blob/8d53aae8b331c37b217fa7ca683c1afed530080d/src/libfetchers/fetch-to-store.cc#L63-L70)).
- **A dirty tree gets a warning** ("Git tree '%s' is dirty", [L596-L600](https://github.com/NixOS/nix/blob/8d53aae8b331c37b217fa7ca683c1afed530080d/src/libfetchers/git.cc#L596-L600)).
- **The shape is "committed revision + local delta".** It's the same shape as the incremental-verification note's option (c).

**Go (S):**
- **Build cache.** Action IDs hash inputs; content IDs hash outputs. "The content hash of every input file for a given action must be included in the action ID hash" ([buildid.go L28-L62](https://github.com/golang/go/blob/42157288306830e87cfaf2caeee8fb96422097c1/src/cmd/go/internal/work/buildid.go#L28-L62)). It "correctly accounts for changes to Go source files", but not cgo C libraries ([helpdoc.go L902-L913](https://github.com/golang/go/blob/42157288306830e87cfaf2caeee8fb96422097c1/src/cmd/go/internal/help/helpdoc.go#L902-L913)).
- **Test cache.** It matches only when "the files and environment variables are unchanged" ([test.go L130-L143](https://github.com/golang/go/blob/42157288306830e87cfaf2caeee8fb96422097c1/src/cmd/go/internal/test/test.go#L130-L143)).
  - Opened files are keyed on stat, not content.
  - A file younger than `modTimeCutoff` (2 s) is not cached at all, because "a new write might not change the mtime" ([L2230-L2271](https://github.com/golang/go/blob/42157288306830e87cfaf2caeee8fb96422097c1/src/cmd/go/internal/test/test.go#L2230-L2271)). That is Go's racy-git rule.
- **No separate GOCACHE design doc was found.** The primary sources are the `buildid.go` comment above and Russ Cox's Go 1.10 announcement on golang-dev ([thread](https://groups.google.com/g/golang-dev/c/qfa3mHN4ZPA/m/X2UzjNV1BAAJ)). The test-cache details (children, module root) are in [test-result-cache.md](../research/test-result-cache.md).
- **For todd (I).** Go's caches are many-entry and content-addressed. Switching to a branch and back hits again; nothing is ever "invalidated".

## 4. Regression test selection and VCS operations

- **Ekstazi is VCS-agnostic (S).**
  - A test is affected iff it has no record, or any recorded (file, hash) differs from the file's current hash ([AbstractCheck.java L49-L74](https://github.com/gliga/ekstazi/blob/b6ee1f2bed42c6bb343e74759078dbd6458f4f5a/org.ekstazi.core/src/main/java/org/ekstazi/check/AbstractCheck.java#L49-L74)).
  - It doesn't care whether a branch switch or the developer changed the bytes. It keeps one record per test, the last run's (see [incremental-verification-baseline.md §3](../research/incremental-verification-baseline.md)), so switching back and forth re-runs both ways (I).
- **Gligoric's DVCS-aware selection (S; [PhD thesis](https://users.ece.utexas.edu/~gligoric/papers/Gligoric15PhD.pdf), ch. 4, from the CAV 2014 paper, which was not read: its PDF returned 403).**
  - **Merges are common.** About a third of commits in the projects studied are merge-related (§1, p. 9).
  - **Three options for a merge (§4.1, p. 68):**
    1. Select against the immediate dominator: one analysis, many tests.
    2. Select against **each parent and intersect**. "The intuition is that the tests not in the intersection … need not be run because their result for the new revision … can be copied from at least one parent".
    3. Select the tests that were modification-traversing on at least two branches: zero analyses, but "only safe for auto merge and requires that the test selection results be stored for previous revisions".
  - **Safety:** the dominator and per-parent options are proved safe (§4.2, Theorem 1, p. 74-75).
  - **Numbers:** the zero-analysis option selects 10.89× fewer tests than the one-analysis baseline. Per-parent selection gains a further 2.78× (§1, p. 9; §4.4, p. 86).
  - **For todd (I).** Reuse after a merge needs a *known result on a parent*. todd has results only for the trees it ran: the last green's map and Q88's exact-key entries. It has none for HEAD's tree unless one of those happens to hit. A merge whose combination of parents was never tested is not verified by anything.
- **Bazel, Pants and Go test caches** treat a branch switch like any other write: the content keys change (S, above).

## 5. Provenance: "changes I made" vs "changes someone else made"

| Tool | Provenance mechanism | What it does with outside changes |
|---|---|---|
| **jj** (S) | The working copy is a commit. "Most `jj` commands … will commit the working-copy changes" ([working-copy.md L9-L12](https://github.com/jj-vcs/jj/blob/fb293ccd41e7c20854cb0539b44873f60bbd4746/docs/working-copy.md?plain=1#L9-L12)). The working copy records the operation it was last updated to, so a mismatch shows as "stale" ([L101-L113](https://github.com/jj-vcs/jj/blob/fb293ccd41e7c20854cb0539b44873f60bbd4746/docs/working-copy.md?plain=1#L101-L113)). | **In a colocated repo, a changed git HEAD is imported before the snapshot.** jj checks out the new HEAD and resets the working-copy state to it "without updating working copy files", because "the working copy was presumably updated by the git command that updated HEAD". Then the snapshot records the remaining delta as the user's change ([cli_util.rs L1599-L1662](https://github.com/jj-vcs/jj/blob/fb293ccd41e7c20854cb0539b44873f60bbd4746/cli/src/cli_util.rs#L1599-L1662)). The op log shows git's changes as an "import git refs" operation, which can be undone ([git-compatibility.md L135-L152](https://github.com/jj-vcs/jj/blob/fb293ccd41e7c20854cb0539b44873f60bbd4746/docs/git-compatibility.md?plain=1#L135-L152)). |
| jj racy rule (S) | A file counts as clean only if type, mtime and size match **and** its recorded mtime is older than the state file's own mtime ([local_working_copy.rs L327-L331, L2001-L2012](https://github.com/jj-vcs/jj/blob/fb293ccd41e7c20854cb0539b44873f60bbd4746/local-working-copy/src/local_working_copy.rs#L2001-L2012)) | Otherwise the content is re-read: git's racy rule |
| **IntelliJ Local History** (S) | Edits inside an IDE command are grouped under the command's name. Changes found by a VFS refresh between `beforeRefreshStart` and `afterRefreshFinish` are recorded as **"External change"** ([LocalHistoryEventDispatcher.kt L187-L205](https://github.com/JetBrains/intellij-community/blob/3079095887c94db2bacccc823e1c7b17b5c4f00f/platform/lvcs-impl/src/com/intellij/history/integration/LocalHistoryEventDispatcher.kt#L187-L205)) | IDE-run VCS updates and merges are bracketed by "before/after update" system labels ([VcsUpdateTask.kt L89-L114](https://github.com/JetBrains/intellij-community/blob/3079095887c94db2bacccc823e1c7b17b5c4f00f/platform/vcs-impl/src/com/intellij/openapi/vcs/update/VcsUpdateTask.kt#L89-L114), [GitMergeAction.java L113, L262](https://github.com/JetBrains/intellij-community/blob/3079095887c94db2bacccc823e1c7b17b5c4f00f/plugins/git4idea/backend/src/actions/GitMergeAction.java#L113)). A git run in a terminal is just an external change. **It only labels; nothing is refused or trusted.** |
| Watchman `state-enter` / `defer` (S) | The VCS announces its own operation (`hg.update`) | Subscribers defer or drop the events of that window (above) |
| git `core.ignoreStat` (S) | Files git wrote itself are marked unchanged | Outside writes are missed: the cautionary case |
| Buck2 dep files (S) | Locally built vs fetched from the remote cache | Fetched entries are dropped on a merge-base change; local ones kept |

**Common pattern (I).** Every tool that separates "theirs" from "mine" does one of two things:
- it **brackets its own operations** (IntelliJ commands, Watchman states, jj's snapshot per command);
- or it **names the other party's state by a VCS revision** and treats only the delta from it as local work (jj's HEAD import, Watchman/Buck2's merge base, Nix's fingerprint, Sapling's comparison with the parent).

None of them infers provenance from file contents alone. None of them treats "came from the VCS" as "verified".

## 6. Mapping onto todd's options

| Option | Prior art | What it buys todd | Pitfalls the tools hit, and todd's version |
|---|---|---|---|
| **1(c) report** | IntelliJ "External change"; Watchman's `is_fresh_instance`; Bazel's "falling back" warning; jj's "import git head" op; Nix's dirty warning (S) | A deny whose real cause is git gets a precise cause and hint. Today the agent sees a TDD cause it can't act on (I). | Reporting alone changes no verdict. It needs a deterministic signal. git gives structured ones: `git rev-parse HEAD`, `git merge-base --is-ancestor`, blob ids from `git ls-tree` and `git hash-object` (I). Don't parse reflog messages: that would be message text (CLAUDE.md). |
| **1(a) move the record over content equal to HEAD's blob** | jj's HEAD import (whole tree, triggered by a HEAD move); Sapling's "equal to the parent blob = clean"; Watchman/Buck2's merge-base baseline; Nix's "rev + dirty delta" (S) | Lines git brought in leave the cycle's change set: no red demanded, no over-implemented mutation on them, as for code from before T0 (I) | **(1) Trust boundary.** Nothing judges a commit in todd today, so "equals HEAD" includes code the agent wrote through Bash and committed. That reopens ADR 0011's "a git commit … drops everything" hole. The VCS-aware tools trust a ref *outside* the local work (`mergebase-with: main`). todd's version: trust a blob only if it is reachable from an upstream ref (the merge base of HEAD and `@{upstream}`), never from local-only commits (I). **(1b) Trigger.** Those tools act when the stored base revision *moves*, not on content equality. todd's version: record the merge base, and re-base only files that differ between the old and new merge base. An agent's revert to upstream content moves no base and stays judged (I). **(2) Buck2's gap.** Diffing against the new base alone misses changes between the old and new bases and local edits the checkout dropped. For todd: content that matches neither the record nor a trusted blob (conflict resolutions, `stash pop`, `merge --no-commit`, `cherry-pick -n`) stays the cycle's work, as today (fail-closed). **(3) Verification.** No tool treats VCS content as verified. todd's map and pre-existing failures (Q120) stay those of the old tree, so a test the merge broke still blocks. 1(a) alone fixes only *line* attribution (I). **(4) No repository** (ADR 0011): fall back to today's behaviour. |
| **1(b) re-judge once** | Every "lost sync" path recomputes and prunes by content: Bazel `EVERYTHING_MODIFIED` + change pruning, Buck2's fresh-instance baseline reset, Pants `invalidate_all`, Sapling's `NEED_CHECK`, git fsmonitor's `/`. Gligoric: reuse only from a parent where the test ran (S) | Establishes the test state of the git-delivered tree: which failures came with git. That is exactly what T0 means in ADR 0011 ("the tree before the first transition todd judged"), applied to the files git wrote (I) | Cost: a run after every pull. Q88's exact-key store hits only if that tree was run before (CI is a different machine and key). The re-judge must be a *test-result* run, not the TDD gates. Mutating merged code would recreate the original wrong deny (I). Racing: a check during a rebase in progress sees intermediate trees, the same problem Watchman's cookies and `defer` solve. todd's version: do nothing while git has an operation in progress, e.g. while `MERGE_HEAD` resolves or a rebase directory exists (I). |
| **2 fine-grained keys** | Go test cache (binary ID + testlog), Bazel action keys, Pants per-file processes, Ekstazi per-test checksums, testmon (S; details in the research notes above) | Fewer misses after an outside write: packages whose inputs didn't change keep their results (I) | Speed only: it doesn't touch attribution. Measured in [process-tree-file-tracing.md](../research/process-tree-file-tracing.md): testlog keys ~0 of 522 repeat minutes, `strace -f` ~40 %. Stat-keyed inputs bring back racy rules (Go's 2 s cutoff). Ekstazi's one-record-per-test thrashes on branch switches, while many-entry stores (Go, Q88) don't. |

**How the four combine (I).**
- 1(a) and 1(b) are two halves of one move:
  - 1(a) re-bases *attribution* (which lines and files are the cycle's);
  - 1(b) re-bases *results* (which failures are pre-existing).
- Doing 1(a) without 1(b) leaves test-failure denies in place. 1(b) without 1(a) still blames the merged lines on the cycle.
- Together they are "a partial T0": the record and its map are replaced for the git-delivered files, as if todd had first started there. The repo already has the precedent of a record moving while its map stays on its own tree ([mapfile.go L33-L38](../internal/base/mapfile.go#L33-L38)).
- 1(c) is the prerequisite for both: the same classification, without acting on it.
- An own-writes ledger (option 1's "minus todd's own guarded writes") would need the PostToolUse snapshot of Q23/#10, which isn't built. The git-based classification needs no per-write ledger, only one revision in the record. That avoids `ignoreStat`'s failure mode: todd's own writes never become trusted.

**Which git operations the upstream rule covers (I):**

| Operation | Merge base with upstream | Result under the rule |
|---|---|---|
| `pull` / `merge` of the upstream (fast-forward or merge commit) | moves | Files the upstream changed and the cycle didn't are re-based. Conflict resolutions stay judged. |
| `rebase` onto the upstream | moves | Upstream files are re-based. Replayed local commits aren't at the merge base and stay judged. |
| `switch` / `checkout` to another branch | moves only if that branch forks from another upstream commit | Files that differ between the two merge bases are re-based. The other branch's local commits stay judged: fail-closed as today. |
| `merge` of a local branch, `cherry-pick`, `stash pop`, `checkout -- file`, `reset --hard` to a local commit | doesn't move | Everything stays judged, as today. |
| Any operation while it is in progress (`MERGE_HEAD`, a rebase directory) | — | Today's behaviour until it ends. |

## Recommendation (inference)

1. **Build 1(c) first.**
   - Add one field to the record: the merge base of HEAD and `@{upstream}` when the record was written.
   - At each check, compute the current merge base. If it moved, split the changes since the record into:
     - (i) files that differ between the old and new merge base (`git diff --name-only -z`), whose current content equals the new merge base's blob, and which differ from the record;
     - (ii) everything else.

     If it didn't move, everything is (ii).

   When a deny's change set contains (i), add a cause or hint naming the git move, via structured git calls only. No verdict changes, one corpus scenario (pull between two edits). Count how often it fires with the hook metrics. That is the frequency nobody has measured yet (the spike's "What the log can't tell").
2. **If (1) shows such denies matter, add 1(a)+(b) as a partial T0.**
   - (i)-files leave the cycle's change set.
   - One plain test run on the current tree without the pending edit, taking Q88 hits, sets the new pre-existing failures.
   - The record and map move together, and only then.
   - Local-only commits stay judged.
   - No upstream, no repository, or a git operation in progress → today's behaviour.
   - This amends Q86/ADR 0011 ("a checkout moves no base") and needs a decision row.
3. **Keep option 2 on its own track** (#404, Q88). It lowers the price of 1(b)'s run and of every miss, but it can't fix attribution.
4. **Don't add stat or watcher shortcuts.** todd's full content scan is already the "recrawl" every tool falls back to. At 0.33 s per scan (measured in the incremental note) it needs no racy-git rule, no overflow handling and no cookies.

## Open

- **The frequency of outside-change denies** is unmeasured: recommendation 1 measures it.
- **Agent pushes.** Whether an agent can push to the upstream and pull its own code back would defeat the upstream boundary. This is the #115/Q20 tamper question again.
- **Not read:** the CAV 2014 paper itself (403). Bazel's `FilesystemValueChecker` beyond the cited lines. The behaviour of `git stash` and `git reset --hard` with hooks was inferred from the hook list, not tested.
