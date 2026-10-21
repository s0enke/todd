# A git HEAD inside the shadow copy

#134 wants mutago to mutate only lines that differ from HEAD, across all packages, including uncommitted edits and new untracked files. mutago's `--git-diff-lines` runs `git merge-base <base> HEAD` and then `git diff --unified=0 <base>` in its working directory, and reads the `+++ b/<path>` and `@@` lines ([gitdiff.go L35-L50, v2.10.37](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/gitdiff/gitdiff.go#L35-L50)). Without `--git-diff-base` it diffs against `origin/HEAD`, or else `master` ([engine.go L405-L428](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L405-L428)), so todd must pass `--git-diff-base HEAD`. It turns paths into repo-relative ones with `git rev-parse --show-toplevel` ([roots.go L33-L72](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/roots.go#L33-L72)). So the shadow copy needs a `.git` that git can open, with a HEAD and an index that match the shadow's tree.

**Short answer:** copy `.git` into the shadow along with the tree (skipping `*.lock`), run `git add -N` on the untracked files inside the shadow, and pass `safe.directory` through `GIT_CONFIG_COUNT`. Measured on this repo it costs 44–214 ms and 6.4 MB per shadow, and the diff is correct. Switch to `git clone --depth 1 --no-checkout file://…` plus `git read-tree HEAD` when the project is a linked worktree or `.git` is large. Two side effects matter more than the copy method. With a `.git` present, `go build` in the container fails on dubious ownership or stamps VCS info. And a project root below the repo top level needs HEAD re-rooted.

Measurements: git 2.47.3 on the host, 2.39.5 in `golang:1.24-bookworm` (Go 1.24.13), on a copy of this repo (`.git` 6.4 MB, tree 229 MB including the ignored `poc/python/.venv`). /home is ext4 and /tmp is tmpfs. The test edit was one changed line in `cmd/todd/shadow.go` plus a new untracked `cmd/todd/newthing.go`.

## The candidates side by side

| Option | Time to get `.git` | `.git` size | Self-contained | `git diff --unified=0 HEAD` correct |
|---|---|---|---|---|
| 1. `cp -a .git` | 63–214 ms ext4→tmpfs (cold first run 214), 44 ms tmpfs→tmpfs | 6.4 MB | yes (normal repo) | yes |
| 2a. `git clone --no-checkout <path>` + `read-tree HEAD` | 172 ms ext4→tmpfs, 27+14 ms tmpfs→tmpfs | 5.7 MB | yes | yes |
| 2b. `git clone --depth 1 --no-checkout file://<path>` + `read-tree HEAD` | 113 ms ext4→tmpfs, 80+4 ms tmpfs→tmpfs | 348–384 KB | yes | yes |
| 2c. `git clone --shared` / `--reference` | 17 ms | 108 KB | **no**: `objects/info/alternates` holds the host path | — |
| 2d. `git worktree add` | 35 ms | — | **no**: `.git` is a file `gitdir: <host>/.git/worktrees/<id>` | — |
| 3. synthetic repo (HEAD blobs of changed files only) | 81 ms (shell, 4 changed files) | 144 KB | yes | yes |

Measured: `exp.sh` and `synth.sh` in a temp dir, timing each step with `date +%s%N`, then `git add -N cmd/todd/newthing.go && git diff --unified=0 HEAD`. Every "yes" row printed `+++ b/cmd/todd/newthing.go` / `@@ -0,0 +1,3 @@` and `+++ b/cmd/todd/shadow.go` / `@@ -60 +60 @@`. `git diff HEAD` itself took 4–13 ms in every shadow.

## 1. Copy `.git` as it is

A normal `.git` directory holds no absolute paths, so the copy works from any mount point. Measured: the shadow mounted as `/w` in the container gave the same diff. The problems are all about *what* gets copied:

- **Locks.** A copied `index.lock` (an agent running git in the real repo at copy time) makes `git add -N` fail with `fatal: Unable to create '…/index.lock': File exists`, exit 128. `git diff HEAD` still works (measured). Skip `*.lock` while copying. Git writes the index to `index.lock` and renames it into place ([lockfile.h](https://github.com/git/git/blob/v2.47.3/lockfile.h)), so the copied `index` should be either the old or the new one, never torn (inference, untested). A pack being repacked during the copy can be missing objects. That is rare, and the error is loud.
- **Index stat data.** The copied index has the wrong inode/ctime, and with todd's `os.WriteFile` copy also the wrong mtime, so git re-hashes the files it has to compare. `git diff HEAD` did **not** rewrite the index (measured: unchanged mtime of `.git/index`). On this repo that was 4–13 ms. On a large tree it costs one hash pass over the tracked files. Untested at scale.
- **Repo-local config comes along.** `diff.noprefix=true` in `.git/config` turned `+++ b/cmd/todd/shadow.go` into `+++ cmd/todd/shadow.go` (measured), which mutago's `^\+\+\+ b/(.+)$` no longer matches. `color.ui=always`, `diff.external` and `core.quotePath` are the same kind of risk. An env override fixes it: `GIT_CONFIG_KEY_n=diff.noprefix GIT_CONFIG_VALUE_n=false` restored `b/` (measured). Env pairs override config files ([git-config ENVIRONMENT](https://github.com/git/git/blob/v2.47.3/Documentation/git-config.txt)).
- **Linked worktrees.** When the project is a linked worktree (this repo's own `.claude/worktrees/*`), `.git` is a *file*, `gitdir: /home/…/.git/worktrees/<id>` ([gitrepository-layout](https://github.com/git/git/blob/v2.47.3/Documentation/gitrepository-layout.txt)). The repo lives in the shared common dir plus that per-worktree dir (HEAD, index). In the container: `fatal: not a git repository: .git/worktrees/todd-slice` (measured). Note that today's `shadowCopy` skips only *directories* named `.git`, so it already copies this file into every shadow of a worktree. Copying would mean assembling the common dir plus the worktree's `HEAD` and `index`. A clone does that for free (section 2).
- **Submodules.** A submodule's `.git` file and `core.worktree` point via relative paths into `.git/modules/` ([gitsubmodules](https://github.com/git/git/blob/v2.47.3/Documentation/gitsubmodules.txt)), so a full copy should keep working. Untested.
- **Huge repos.** The cost is O(size of `.git`) for every shadow, and todd makes several shadows per edit (#118 runs second passes in parallel). A 1 GB `.git` would cost seconds per shadow. Inference from the 6.4 MB numbers.
- **Partial clones and LFS.** A partial clone's copied `.git` keeps its promisor remote. `git diff` needs the HEAD blob of each changed file and would try a lazy fetch, which fails in a container without network or credentials. Not tested. LFS files are compared through the `lfs` clean filter. Without git-lfs in the image, a filter marked `required` makes git fail ([gitattributes, filter.\<driver\>.required](https://github.com/git/git/blob/v2.47.3/Documentation/gitattributes.txt)). Not tested.

## 2. Clone, worktree, alternates

`git clone <path>` copies "HEAD and everything under objects and refs", and hardlinks objects "when possible" ([git-clone --local](https://github.com/git/git/blob/v2.47.3/Documentation/git-clone.txt)). From ext4 to tmpfs every object had link count 1, so it copied them (measured: `stat -c %h`). The result is a plain, self-contained repo. It does **not** copy the index, the local config, hooks, locks, stashes or worktrees, which removes most of the traps in section 1. Its `remote.origin.url` names the host path. That is harmless for local diffs and would only matter for fetches.

`--depth` is ignored for a plain path ("warning: --depth is ignored in local clones; use file:// instead", measured). Use a `file://` URL to get a shallow clone. That clone holds only HEAD's commit, tree and blobs: 348 KB instead of 5.7 MB. `git merge-base HEAD HEAD` works in it (measured), and that is all mutago calls. Cloning a linked worktree's path gives that worktree's HEAD, including a detached one (measured: `git clone file://<wt>` → `HEAD~3` of the main repo). After `--no-checkout` the index is empty, so `git read-tree HEAD` has to fill it (4–14 ms). Otherwise every tracked file looks deleted.

`--shared` and `--reference` both "setup .git/objects/info/alternates" ([git-clone](https://github.com/git/git/blob/v2.47.3/Documentation/git-clone.txt)), and `git worktree add` writes a `.git` file with an absolute host path (measured). Neither works in a container or after rsync to the guard host. `--reference … --dissociate` copies the borrowed objects and drops the alternates ([git-clone](https://github.com/git/git/blob/v2.47.3/Documentation/git-clone.txt)), which gives no gain over 2a here.

The catch: a clone needs a `git` binary wherever the source repo is readable. That is the host (CLAUDE.md: no host toolchains), or a container with the project mounted, which costs a Docker start per seed. One seed per todd run, then `cp -a` of the 384 KB `.git` into each shadow, keeps the per-shadow cost small.

## 3. A synthetic repo

`git init` in the shadow. For each path in `git diff --name-only -z HEAD` (run against the real repo, read-only), copy the blob from `git ls-tree HEAD -- <path>` with `cat-file blob | hash-object -w --stdin`, then `update-index --add --cacheinfo`, `write-tree`, `commit-tree`, `update-ref HEAD`. Measured: correct diff for all 4 changed files plus the ita file, 144 KB, 81 ms in shell. A Go version with fewer processes would be faster. The costs:

- It needs git against the real repo, the same catch as section 2.
- Every unchanged tracked file is *untracked* in the synthetic repo (`git status` listed 33 entries). So `git add -N .` would mark the whole project as new and mutate everything. The untracked list has to come from the real repo too.
- `commit-tree` needs an identity. In the container: `fatal: unable to auto-detect email address`, exit 128. Setting `GIT_AUTHOR_NAME/EMAIL` and `GIT_COMMITTER_NAME/EMAIL` fixes it (measured).

It has the most moving parts of all the options. It pays off only when `.git` is huge *and* a shallow clone is too slow.

A temp `GIT_INDEX_FILE` ([git(1)](https://github.com/git/git/blob/v2.47.3/Documentation/git.txt)) lets todd run `add -N` plus `diff HEAD` against the *real* repo without touching its index. But that diff lacks the edit under judgement, so it does not replace a repo in the shadow.

## 4. Environment variables instead of `.git`

`GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE` and `GIT_ALTERNATE_OBJECT_DIRECTORIES` let git use a repo stored anywhere ([git(1) ENVIRONMENT](https://github.com/git/git/blob/v2.47.3/Documentation/git.txt)). mutago runs `exec.Command("git", …)` with no `Env`, so git inherits them ([os/exec Cmd.Env](https://pkg.go.dev/os/exec#Cmd)). Pointing them at host paths breaks self-containment, just like alternates. Pointing them into the shadow (for example `/w/.todd-git`) only renames the copy. The one gain is that `go build` no longer sees a `.git` (section 6). The risk: every git call inside the project's tests inherits `GIT_DIR`, so a test that runs `git init` in `t.TempDir()` would act on the shadow's repo instead. Not worth it.

## 5. Untracked files: `git add -N`

`-N` places "an entry for the path … in the index with no content", so that `git diff` shows it ([git-add](https://github.com/git/git/blob/v2.47.3/Documentation/git-add.txt)). Measured in the shadow: `git diff HEAD` then lists the file as `@@ -0,0 +1,3 @@`. `git diff --cached` shows nothing. The side effects:

- It writes the shadow's index, which is fine because the shadow is private. A copied `index.lock` blocks it (section 1).
- `git add -N .` adds every untracked, non-ignored file: here 164 paths, including `.scratch/**/*.prof`. mutago only parses Go files, so the extra entries only make the diff output longer.
- Untracked nested repos (`.claude/worktrees/*`, which are not ignored here) become ita *gitlinks* (mode 160000) with the warning "adding embedded git repository" (measured). The exit code is still 0.
- Feeding an explicit list is more controlled: `git ls-files -z -o --exclude-standard | git add -N --pathspec-from-file=- --pathspec-file-nul` (measured: works, exit 0).
- Piping `git add -N .` into `head` killed git with SIGPIPE before it wrote the index, so nothing was added (measured). Check the exit status and don't truncate the output.

## 6. Dubious ownership, and `go build` once `.git` exists

The container runs as root and the shadow belongs to uid 1000. Git "will refuse to even parse a Git config of a repository owned by someone else" ([config/safe.txt](https://github.com/git/git/blob/v2.47.3/Documentation/config/safe.txt)). Measured in `golang:1.24-bookworm`: `git diff --quiet HEAD` printed "Not a git repository. Use --no-index…" and exited 129, so mutago's diff would fail. `safe.directory` is honoured only in protected configuration, meaning system, global and *command* scope ([git-config SCOPES](https://github.com/git/git/blob/v2.47.3/Documentation/git-config.txt)). The command scope includes the `GIT_CONFIG_COUNT/KEY_n/VALUE_n` env pairs ([git-config ENVIRONMENT](https://github.com/git/git/blob/v2.47.3/Documentation/git-config.txt)). Measured:

- `GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=safe.directory GIT_CONFIG_VALUE_0=/w` → diff works.
- `GIT_CONFIG_PARAMETERS="'safe.directory'='*'"` → works. This is git-internal syntax, so prefer the COUNT form.
- `safe.directory` in the shadow's own `.git/config` → ignored, as documented.

`/w` is the compose mount. On the guard host or with another prefix the path differs, so `*` is simpler, and it is safe because todd owns the shadow. Running the container as the host uid avoids the check entirely.

**A `.git` in the shadow changes `go build`.** In `auto` mode Go stamps VCS info when the main package, its module and the cwd are in one repo ([alldocs.go L167-L174, go1.24.13](https://github.com/golang/go/blob/go1.24.13/src/cmd/go/alldocs.go#L167-L174)). Test-only packages are exempt ([load/pkg.go L2478-L2486](https://github.com/golang/go/blob/go1.24.13/src/cmd/go/internal/load/pkg.go#L2478-L2486)), but a `TestMain` that runs `go build ./cmd/todd` is not. Measured in the container:

- Without `safe.directory`: `error obtaining VCS status: exit status 128 … Use -buildvcs=false`, exit 1.
- With it: the build passes, but it runs `git status`, and the binary carries `vcs.modified=true` plus the revision.

Without `.git` (today) there is no stamp. `GOFLAGS=-buildvcs=false` in the exec env keeps today's behaviour.

## 7. Project root below the repo top level

todd's root is the nearest directory with `go.mod`. If that is `svc/` and the shadow holds only `svc/` plus a copied `.git`, HEAD's paths (`svc/pkg/a.go`) don't match the shadow's (`pkg/a.go`). Every file would then show as deleted, and after `add -N` as new, so mutago would mutate everything. Two fixes worked (measured on a toy repo with `svc/go.mod`):

- **Re-root HEAD:** `git update-ref --no-deref HEAD "$(git commit-tree HEAD:svc -m shadow)"` and `git read-tree HEAD`. The diff then shows `+++ b/pkg/a.go @@ -3 +3 @@` and `+++ b/pkg/b.go @@ -0,0 +1 @@`, and `--show-toplevel` is the shadow root, so mutago's repo paths and module paths agree. This needs the identity env from section 3.
- **Tree as base:** `git read-tree HEAD:svc` and `--git-diff-base HEAD:svc`. `merge-base` fails ("is a tree, not a commit"), mutago falls back to diffing the base directly ([gitdiff.go L33-L41](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/gitdiff/gitdiff.go#L33-L41)), and the diff is correct. No commit is needed, but it relies on mutago's fallback.

Options 2a/2b need the same re-rooting after the clone. Option 3 can write HEAD versions under the shadow-relative paths directly. Mirroring the repo layout instead (`.git` at the shadow root, project at `svc/`) avoids re-rooting, but every file outside `svc/` would then appear as a pure deletion, and todd's mounts and working directory would change.

## 8. Faster tree copies

| Method (ext4 /home → tmpfs /tmp unless noted) | Time | Copied |
|---|---|---|
| `cp -a` whole tree | 2100 ms | 229 MB |
| `rsync -a --exclude=/.git` | 1973 ms | 223 MB |
| `git ls-files -z --cached --others --exclude-standard` + `tar --null -T` | 6 + 39 ms | 447 paths, 11 MB |
| `cp -al` (hardlinks, tmpfs→tmpfs only) | 136 ms | links |
| `cp --reflink=always` | fails: "Invalid cross-device link" (ext4→tmpfs), "Operation not supported" (tmpfs→tmpfs) | — |

Measured with the commands shown. todd's Go walk measured ~1.1 s in the earlier notes for #134.

- **Reflinks** need a CoW filesystem on *both* ends of the same mount (btrfs, XFS, APFS `clonefile`). ext4 has none, and tmpfs neither. On the guard host with an APFS temp dir it would apply. Untested.
- **Hardlinks** only work within one filesystem, and they are unsafe here. `os.WriteFile` truncates an existing file in place ([os.WriteFile](https://pkg.go.dev/os#WriteFile)), so todd writing the edited file into the shadow, `gofmt -w`, golden-file `-update` tests or `go mod tidy` would write through to the real project. mutago itself is safe because it writes mutants to temp files and uses `-overlay` ([gotest.go L52-L53](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/gotest.go#L52-L53)). Git objects are immutable, so clone's hardlinked objects are fine.
- **`git ls-files`** is the big win: it skips the 218 MB ignored venv. It changes what tests see, though. Ignored-but-needed files (generated code, `.env`, local fixtures) would be missing. Untracked nested repos come out as directory entries (`.claude/worktrees/x/`) that `tar` copies recursively. It also needs git on the real repo.
- **rsync** was no faster than `cp` locally. It only helps for the remote host sync, which already uses it.

## Recommendation

**Copy `.git` into the shadow (option 1)** inside `shadowCopy`, skipping `*.lock`. Then, through the exec prefix in the shadow, run `git ls-files -z -o --exclude-standard | git add -N --pathspec-from-file=- --pathspec-file-nul` and mutago with `--git-diff-lines --git-diff-base HEAD`. Set these in the exec env:

- `GIT_CONFIG_COUNT` pairs for `safe.directory=*` and `diff.noprefix=false`
- `GOFLAGS=-buildvcs=false`

It needs no git on the host, keeps todd's single-copy design, and costs about 50–200 ms and 6.4 MB per shadow on this repo.

**Switch to a seed clone (2b: `git clone --depth 1 --no-checkout file://<repo>` once per run, `cp -a` the 384 KB `.git` into each shadow, `git read-tree HEAD`)** when:

- the project is a linked worktree (this repo's own workflow), or
- `.git` is large, or
- it is a partial or LFS clone.

**Re-root HEAD with `commit-tree HEAD:<prefix>`** whenever `go.mod` is below the top level.

## Open questions

- Is git on the host acceptable for the seed clone, or must it run in a container with the repo mounted read-only (one extra Docker start per run)?
- `GOFLAGS=-buildvcs=false` overrides a user's own `GOFLAGS`. Append to it, or is a VCS stamp in the shadow acceptable?
- For a worktree project with option 1: is assembling commondir + `worktrees/<id>/{HEAD,index}` simpler than the clone? Not tested.
- Partial clone, LFS and submodule behaviour inside the container: reasoned from docs only.
- mutago's `+++ b/` regex is a string match on porcelain `git diff` output. Upstream could ask for `--no-prefix`-proof output (`--src-prefix/--dst-prefix`) or `-z` parsing. That is mutago's debt, but todd inherits it.
