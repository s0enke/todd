# Refactor recipes: gopls and rf, in several steps

Source: the spike on the branch `spike/git-adapter-poc` (git call sites into one package, base `ee2c2130`, #1659).
Each recipe below ran in the `refactor` image of `compose.yaml`, run as `todd-refactor gopls …` and `todd-refactor rf '…'`.

Measured with these versions (the pins of `compose.yaml`):

- Go 1.27.4 (image `golang:1.27-bookworm`)
- gopls v0.24.0 (`golang.org/x/tools/gopls@v0.24.0`)
- rf v0.0.0-20260710193434-85dbf8d53aee (`rsc.io/rf`, pinned commit; rf has no releases)

When a pin in `compose.yaml` changes, a recipe or a limit below may no longer hold. Run it again before you rely on it.

"Measured" means: the command ran and `go build ./...` and `go vet ./...` were green afterwards.

Rule: if one tool step fails, do not make a hand edit. Split the step. The detours below are the splits that worked.

## Before the first step

- The `refactor` service sets `GOFLAGS="-buildvcs=false -tags=php,census"` (#1683); the caller sets no flag. Without a tag, gopls says "no package metadata" for a file behind it (`//go:build php`, `//go:build census`), and rf does not see it (measured). `make refactor-tools` (CI) pins both tags with an rf dry run each.
- The `refactor` service is for rf, gopls, `go build` and `go vet`. Run the one `go test ./...` after a tool step in the guard's image (`todd-shadow-run`: the php service with `-tags=php`), where census is not set: in the refactor service it also runs the planner census (`TestCensus`), which stops at go test's 10-minute default timeout.
- Give gopls a position as `file:line:col`. Take the line from the file at run time, not from a note: each step moves lines.
- After each step: `go build ./...`, and look for a leftover `newFunction`. A green build with a leftover is a failed step.
- Keep a copy of the tree before each step. rf can leave a half-done tree.
- Run the linter once at the end. depguard was green on the spike's last tree; step 04 alone would have failed it (an adapter importing `internal/git`).

## Recipes (measured)

| Goal | Steps |
|---|---|
| Move a function to another package | In its package dir: `rf 'mv old New'`, then `rf 'mv New <import path>'`. The target package need not exist. |
| Move code from the middle of a function | `gopls codeaction -kind=refactor.extract.function -exec -w f.go:L:C-L:C` on whole statements (a `return …` statement counts), then `gopls rename -w f.go:L:C Name`, then `rf mv`. |
| The code is an expression in an if-init | First `refactor.extract.variable` on the call. It hoists the call into its own statement. Then extract the function. |
| rf says "expected declaration" or "refactoring diverged" | Move into a new file of the same package first (`mv X own.go`), then move to the target package. |
| Move a type | Name each method: `mv T T.A T.B … <import path>`. rf does not move the methods of a type by itself. |
| Find what must move together | Run the `mv`. Read the names in rf's import-cycle report (`pkg.TestX -> target.T`). Add them. Run again until the report is empty. |
| Move tests | `rf 'mv TestA TestB <import path>'`. Their helpers first: `mv helper helpers.go` (out of the `_test.go` file), `mv helper Helper`, `mv Helper <test-support package>`. |
| Two helpers do the same | `rf 'ex { import "testing"; var t *testing.T; var m map[string]string; old(t, m) -> pkg.New(t, m) }'`, then `rf 'rm old'`. |
| A language adapter must lose a call (the depguard rule) | Extract the call and the rest of the constructor into two functions. Rename both to exported names. `gopls codeaction -kind=refactor.inline.call` at each caller of the constructor. `rf 'rm Constructor'`. `rf ex` at the callers to the new package's function. `rf rm` the adapter's copy. The caller (`cmd/todd`) now makes the call and hands the result in. |
| rf says "refactoring diverged" on a move of code and its tests | Two commands: `rf 'mv T T.A … <import path>'`, then `rf 'mv TestA TestB … <import path>'`. Cause: rf keeps a second snapshot when in-package tests of different packages import each other in a ring. That snapshot does not hold the tests of other packages, so one command for both fails there. |
| Move a type that another package must not import back | First move the types of its signatures to a package that imports nothing of the source (`mv Status Change Call Call.Write <import path>`). Then move the type. |
| Move constants of one `const (…)` group | Ungroup them first in a guarded edit (one `const X T = …` per line). rf panics on the group ("overlapping edits"). |
| Switch calls to a method of a variable | `rf 'ex { import "<pkg path>"; var root string; pkg.F(root) -> V.F(root) }'`. The block needs the `import` line, else "undefined: pkg". |
| Pass a package variable as a parameter | `rf 'inject V caller'`. The named function keeps its signature and passes `V`. Each function between it and the user of `V` gets the parameter; rf changes all call sites, tests included. |
| Remove a parameter that no code reads | `gopls codeaction -kind=refactor.rewrite.removeUnusedParam -exec -w f.go:L:C`, with the position on the name of the parameter. It changes the callers in all packages, tests included, and drops the imports that are then unused. The callers can have such a parameter after it: repeat the step for them (measured, #1728). |
| Change a field in the literals of a struct | `gofmt -w -r 'T{a: x, b: old} -> T{a: x, c: new}' <dir or files>`. A name of one lower-case letter matches any expression. Add the new field in a guarded edit first, and delete the old field after it (measured, #1728). gofmt has no type check: read the dry run first (`gofmt -d -r`), and run `go build ./...` and `go vet ./...` after it (Q145). |
| Give a method the body of a function | Write the method as a wrapper (`func (R) F(…) … { return F(…) }`), then `gopls codeaction -kind=refactor.inline.call -exec -w f.go:L:C` on the call. Run `gofmt -w` after it. |
| Collect declarations in one new file | `rf 'mv a b c new.go'` in the package dir. |
| rf wrote an import alias (`vcspkg`, `gitpkg`): a parameter has the name of the package, or the file has the package under another alias | Three tool steps for each file, no hand edit. `gopls rename -w f.go:L:C v` on the parameter that hides the package name. `gofmt -r 'vcspkg.X -> vcs.X' -w f.go` for each symbol `X` (if the file has an older alias, write to that alias). `gopls imports -w f.go` drops the alias import that is now unused. Result: the same bytes as a hand cleanup, 13 s for three files (measured, #1667). `gopls rename` on the alias itself refuses ("conflicts with imported package name in same block", "would cause this reference to become shadowed"). |
| rf dropped `_ "embed"` | `gopls codeaction -kind=quickfix -exec -w f.go` puts it back, at a place gofmt rejects (lint: 1 gofmt issue, measured). Run `gofmt -w f.go` after it (not run in the spike). |

## Resolve a merge conflict

The rule is in `CLAUDE.md` (Q160): git resolves a file that `git ls-files --unmerged` lists. The guard can deny a hand edit of such a file as `amber-passes` (#360).

Run each line as its own Bash call, in the root of the repo. The hook glue lets one plain git command through without a check. It judges a git command with a redirect (`git merge-file -p … > F`) with a full check when `F` is a Go file, and it can put the file back.

Keep the lines of both sides:

```
git checkout-index --stage=all --temp -- F
git restore --ours -- F
git merge-file --union F <base> <theirs>
rm <each .merge_file_… that the first command printed>
```

The first command writes the three versions of `F` to temporary files. It prints their names in the order base, ours, theirs (`.merge_file_…`). If both sides added `F`, there is no base: git prints `.` for it. Give `git merge-file` the name `/dev/null` as `<base>` then, and do not remove `/dev/null`.

Or take one side whole:

```
git restore --ours -- F
```

Use `--theirs` for the other side.

If one side deleted `F`, there is nothing to unite. To accept the deletion, run `git rm -- F` and leave out the `git add F` below. To keep the file, restore the side that has it.

Then:

```
git add F
git -c core.editor=true rebase --continue
```

In a merge, the last command is `git -c core.editor=true merge --continue`.

- **"Ours" and "theirs" in a rebase:** "ours" is the commit that the rebase stands on (for example main). "Theirs" is the commit that the rebase applies (yours). In a merge, "ours" is your branch.
- `--union` keeps both versions of a line that both sides changed. Read `F` before `git add F`. If the result is wrong, take one side whole. Make the change of the other side again in guarded edits after the rebase ends. During the rebase, such an edit ran into the deadline (measured, #360).
- After the rebase or merge ends, run `go test ./...` once, and name the git command in the commit or in the PR.

Measured with git 2.44.0 in a toy repo: `--union` in a rebase and in a merge, `--union` in a rebase for a file that both sides added, each side whole in a rebase, and both ways for a file that one side deleted.

## Limits (measured)

- gopls does not extract a function from: an expression in an if-init, a part of an `&&` chain, a composite literal. Only a variable. Way around: `refactor.extract.variable` first, then extract the function from the new statement (see the recipe for the if-init).
- `refactor.inline.call` refuses a callee whose body uses an unexported field or name of another package. Export it first, or extract the body so that the unexported use stays behind.
- `refactor.inline.variable` replaced the use and left the declaration. The build then fails ("declared and not used"). Do not use it as a last step. Way around: delete the declaration in a guarded edit right after it.
- An inlined function of more than one statement stays as `func() T {…}()`. Way around: a guarded edit tidies it.
- rf takes no file in another package as a target (`mv X ../git/file.go`: "unknown package"). The file name in the target follows the source file. Way around: move to the package (`mv X <import path>`), then in the target's dir `rf 'mv X file.go'` (inferred from the recipe "Collect declarations in one new file").
- rf cannot move a test into package `p` when the test imports a package that imports `p`. Way around: move that test to the importing package.
- `refactor.extract.function` loses a write to a field of a struct value. It passes the struct by value and does not return it, so `tree.Bindings = …` in the new function changes only a copy. The code still builds (measured, #1727, twice). Way around: start the range at the declaration of the struct (`tree := …`), then gopls returns it. If that is not possible, write the function by hand. Read each extract for an assignment to a field.
- `refactor.extract.function` on a block with a `return` declares its results with `:=` before the call. A later `v :=` in the same scope then does not build ("no new variables on left side of :=", measured, #1727).
- gopls v0.24 has no action that adds a parameter. Way around: `rf inject`.
- `rf 'mv F T.M'` makes a method only when the first argument of `F` has type `T`. Way around: the recipe "Give a method the body of a function" (wrapper, then `refactor.inline.call`).
- `rf inject` stops at an interface method: a method that implements one keeps its signature, and the inject diverges when it has to change it (measured, #1666). Way around, when the interface is ours and each implementation needs the value: root the inject at the methods (`inject V T.M U.M`), then expand–contract on the interface (`MBy(v, …)` beside `M`, the callers moved with `rf ex`, then `M` deleted), then inject again. A struct field is for an interface we cannot change.
- `rf inject` diverges when a function on the path is used as a func value, e.g. in a test table (`{"F", F}`): the test snapshot cannot change its signature (measured, #1666). Way around: wrap the table's entry in a closure first (`{"F", func(a A) R { return F(a) }}`, a guarded test edit), then inject. Rooting the inject below `F` goes through too, but `F` then keeps `V`.
- rf does not see files behind a build tag the service does not set (before #1683: `php` and `census`): `rf inject` left their calls with too few arguments, and only the guard's go test run showed it (measured, #1666). Check them after an rf step with `todd-refactor go vet ./...`; the service sets the tags. A guarded fix of the last broken call is a test edit from amber to green and is denied `test-passes`.
- `rf ex` rewrites only the package of the directory it runs in: run it once in each package. In a directory that has only external test files (`package x_test`, as todd's root) it changed nothing and printed no error (measured, #1437). Way around: one plain `todd-refactor gofmt -w -r '<pattern> -> <replacement>' <files>` (a trusted tool run by the maintainer's decision of 2026-12-24). `gofmt -r` has no type check: run `go build ./...` and `go vet ./...` after it.
- `rf inject` resolves a root only in a package the cwd imports ("rf: result not found"). Run it from a package that imports the root's package.
- `rf inject` in the package of the variable writes the bare name (`Kept`) into the callers of other packages, and the build fails (measured, #1727). Way around: run it in a package that imports it, with qualified names (`cd cmd/todd`, `rf 'inject runner.Kept main'`).
- `rf inject` names the parameter after the variable, in lower case. In a function that uses that name already, it adds `_` (`kept_`; measured, #1727). Way around: free the name first with `gopls rename`.
- `rf inject` takes no test function as its root. A production function that only tests call keeps reading the variable (measured, #1727: `check.checkEdit`, which #2388 deleted). Way around: write a test helper with the same body and a new name, move the callers with `rf ex`, then delete the production function with `rf rm` (measured, #2388).
- A tool in the container can read a file with an old size after git put the file back on the host. `gofmt -w -r` made a file 4 bytes shorter, `git checkout` restored it, and the same `gofmt` then lost the last 4 bytes: `os.Exit` became `os.E` (measured, #1727). After a `git restore` in a rebase, gofmt named the cause itself: "size of corpus_bashend_test.go changed during reading (from 1786 to 1385 bytes)". The same call went through on the second try. Read `git diff` of the file after such a step, and run `go vet ./...`. The same happens after an Edit or a rebase: gofmt printed "expected '}', found 'EOF'" and wrote nothing, and the linter read `.golangci.yml` cut off (measured, #1729).
- `rf mv` of a type does not rename the key of an embedded field in a struct literal (`T{old: …}`), and the build fails ("unknown field", measured, #1729). Way around: `gopls rename` of the type first, then `rf mv`.
- A new package for test support can close an import cycle between two rf scripts, when the first script moves only a part of the declarations. Way around: do both moves in one script. rf then can end with "open kit.go: no such file", although its result is complete (measured, #1729). Check it with `git status --short` and `go vet ./...`.
- `gopls rename` of an interface method renames its implementations and the callers, but not a second interface with the same method. The implementation then no longer satisfies that interface (measured with `-d`, #1666).
- `rf 'rm F TestF'` can diverge on the test ring (see "refactoring diverged" above). Way around: `rm TestF` first, then `rm F`. A file that keeps only its package line is left behind; `git rm` it.
- `rf 'rm F'` drops a blank `_ "embed"` import of F's file too, so its `//go:embed` no longer builds (measured again, #1665). Put it back with the tools first: the row "rf dropped `_ "embed"`" above (not tried in #1665). Do not put it back by hand: in #1665, where test files had changed since the last green, that guarded edit was denied `amber-passes` (Q107). Fallback: in a file with a `//go:embed`, commit the earlier steps before the `rf rm` runs; then undo the rm (`git checkout HEAD -- <file>`), and delete F and the imports only F used in one guarded edit (one Write of the file).
- rf breaks a one-line import (`import "x"`) when it adds an import to that file: the file no longer parses ("expected declaration", measured in `rf inject`, #1666). Way around: put the import in the block form (`import ( "x" )`) in a guarded edit first.
- An extracted function has no doc comment. The first file that rf moves keeps the old package comment. Way around: a guarded edit writes both.

## What the tools do not give

- A unit test for a function that came out of the middle of a caller. It has no test in its new package, so its mutants wait for pass 2 (Q87). Write the test first (a pure add in the new package), then extract.
- A port. The tools move calls and pass a parameter (`rf inject`); they do not make an interface, an adapter's methods, or a fake. That is guarded work: expand–contract.
