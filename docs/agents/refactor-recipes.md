# Refactor recipes: gopls and rf, in several steps

Status: draft from a spike (git call sites into one package, base `ee2c2130`).
Each recipe below ran in the `refactor` image (Go 1.27.4, gopls v0.24.0, rf).
"Measured" means: the command ran and `go build ./...` and `go vet ./...` were green afterwards.

Rule: if one tool step fails, do not make a hand edit. Split the step. The detours below are the splits that worked.

## Before the first step

- Set `GOFLAGS="-buildvcs=false -tags=php"`. Without the tag, gopls says "no package metadata" for a file with `//go:build php`, and rf does not see it. (Measured.)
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
| rf dropped `_ "embed"` | `gopls codeaction -kind=quickfix -exec -w f.go` puts it back, at a place gofmt rejects (lint: 1 gofmt issue, measured). Run `gofmt -w f.go` after it (not run in the spike). |

## Limits (measured)

- gopls does not extract a function from: an expression in an if-init, a part of an `&&` chain, a composite literal. Only a variable.
- `refactor.inline.call` refuses a callee whose body uses an unexported field or name of another package. Export it first, or extract the body so that the unexported use stays behind.
- `refactor.inline.variable` replaced the use and left the declaration. The build then fails ("declared and not used"). Do not use it as a last step.
- An inlined function of more than one statement stays as `func() T {…}()`. A guarded edit must tidy it.
- rf takes no file in another package as a target (`mv X ../git/file.go`: "unknown package"). The file name in the target follows the source file.
- rf cannot move a test into package `p` when the test imports a package that imports `p`. Move that test to the importing package.
- rf moved `bracket.Store` with its 26 tests into own files, but the move to another package failed 4 times with "refactoring diverged". Cause not found.
- An extracted function has no doc comment. The first file that rf moves keeps the old package comment. Both need a guarded edit.

## What the tools do not give

- A unit test for a function that came out of the middle of a caller. It has no test in its new package, so its mutants wait for pass 2 (Q87). Write the test first (a pure add in the new package), then extract.
- A port. The tools move calls; they do not make an interface, a fake, or the parameter that takes it. That is guarded work: expand–contract.
