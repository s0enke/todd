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

- Set `GOFLAGS="-buildvcs=false -tags=php"`. Without the tag, gopls says "no package metadata" for a file with `//go:build php`, and rf does not see it. (Measured.)
- Give gopls a position as `file:line:col`. Take the line from the file at run time, not from a note: each step moves lines.
- After each step: `go build ./...`, and look for a leftover `newFunction`. gopls names every extracted function `newFunction`, so an extract and its rename count as one step here. A green build with a leftover after the rename is a failed step.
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
| Two helpers do the same | `rf 'ex { import "testing"; import "<pkg path>"; var t *testing.T; var m map[string]string; old(t, m) -> pkg.New(t, m) }'`, with `pkg` the name of that package, then `rf 'rm old'`. |
| A language adapter must lose a call (the depguard rule) | Extract the call and the rest of the constructor into two functions. Rename both to exported names. `gopls codeaction -kind=refactor.inline.call -exec -w f.go:L:C` at each caller of the constructor (without `-exec -w` it only lists the action). Check that no caller is left, then `rf 'rm Constructor'`. `rf ex` at the callers to the new package's function. `rf rm` the adapter's copy. The caller (`cmd/todd`) now makes the call and hands the result in. |
| rf says "refactoring diverged" on a move of code and its tests | Two commands: `rf 'mv T T.A … <import path>'`, then `rf 'mv TestA TestB … <import path>'`. Cause: rf keeps a second snapshot when in-package tests of different packages import each other in a ring. That snapshot does not hold the tests of other packages, so one command for both fails there. |
| Move a type that another package must not import back | First move the types of its signatures to a package that imports nothing of the source (`mv Status Change Call Call.Write <import path>`). Then move the type. |
| Move constants of one `const (…)` group | Ungroup them first in a guarded edit (one `const X T = …` per line). Write each value out: a constant with `iota` or with no expression of its own gets a different value once it stands alone. rf panics on the group ("overlapping edits"). |
| Switch calls to a method of a variable | `rf 'ex { import "<pkg path>"; var root string; pkg.F(root) -> V.F(root) }'`. The block needs the `import` line, else "undefined: pkg". |
| Pass a package variable as a parameter | `rf 'inject V caller'`. The named function keeps its signature and passes `V`. Each function between it and the user of `V` gets the parameter; rf changes all call sites, tests included. |
| Give a method the body of a function | Write the method as a wrapper (`func (R) F(…) … { return F(…) }`), then `gopls codeaction -kind=refactor.inline.call -exec -w f.go:L:C` on the call. Run `gofmt -w` after it. |
| Collect declarations in one new file | `rf 'mv a b c new.go'` in the package dir. |
| rf dropped `_ "embed"` | `gopls codeaction -kind=quickfix -exec -w f.go` puts it back, at a place gofmt rejects (lint: 1 gofmt issue, measured). Run `gofmt -w f.go` after it (not run in the spike). |

## Limits (measured)

- gopls does not extract a function from: an expression in an if-init, a part of an `&&` chain, a composite literal. Only a variable. Way around: `refactor.extract.variable` first, then extract the function from the new statement (see the recipe for the if-init). The new statement runs the expression before the condition. Do this only for an expression that is safe to run every time; an operand behind a guard (`g != nil && f(g.List)`) needs the whole condition extracted, or the statement put inside the guard.
- `refactor.inline.call` refuses a callee whose body uses an unexported field or name of another package. Export it first, or extract the body so that the unexported use stays behind.
- `refactor.inline.variable` replaced the use and left the declaration. The build then fails ("declared and not used"). Do not use it as a last step. Way around: delete the declaration in a guarded edit right after it.
- An inlined function of more than one statement stays as `func() T {…}()`. Way around: a guarded edit tidies it.
- rf takes no file in another package as a target (`mv X ../git/file.go`: "unknown package"). The file name in the target follows the source file. Way around: move to the package (`mv X <import path>`), then in the target's dir `rf 'mv X file.go'` (inferred from the recipe "Collect declarations in one new file").
- rf cannot move a test into package `p` when the test imports a package that imports `p`. Way around: move that test to the importing package.
- gopls v0.24 has no action that adds a parameter. Way around: `rf inject`.
- `rf 'mv F T.M'` makes a method only when the first argument of `F` has type `T`. Way around: the recipe "Give a method the body of a function" (wrapper, then `refactor.inline.call`).
- `rf inject` was run on one function. Not tried: a method that implements an interface. There the value must be a struct field. Way around (inferred): add the field in a guarded edit and pass the value in where the struct is built.
- An extracted function has no doc comment. The first file that rf moves keeps the old package comment. Way around: a guarded edit writes both.

## What the tools do not give

- A unit test for a function that came out of the middle of a caller. It has no test in its new package, so its mutants wait for pass 2 (Q87). Write the test first (a pure add in the new package), then extract.
- A port. The tools move calls and pass a parameter (`rf inject`); they do not make an interface, an adapter's methods, or a fake. That is guarded work: expand–contract.
