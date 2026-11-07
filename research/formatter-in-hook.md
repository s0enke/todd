# Should the guard format an edit before or after its check (#441)?

Deep-research run of 2026-11-07: 5 search angles, 22 sources, 25 claims checked by 3 adversarial votes each (24 confirmed, 1 refuted). Question: prior art for running a formatter (gofmt, goimports, prettier, ruff, rustfmt) inside an agent's edit loop or a guard, before or after a correctness check; Claude Code's hook capabilities; which Go tool removes unused imports without adding guessed ones.

**Short answer:**

- **Format before the check (option a), not after (option b).** todd builds the whole file the edit produces, runs a remove-only imports pass and a formatter on it in memory, judges those exact bytes, and returns them through PreToolUse `hookSpecificOutput.updatedInput` with `permissionDecision: allow`. A PostToolUse formatter writes again after the verdict, so the verdict would cover bytes that are no longer on disk.
- **Most prior art formats after the edit:** Anthropic's hooks guide, Oxc, Aider, Continue, Lefthook `stage_fixed`. TDD Guard, todd's closest analogue, only reports lint problems and never fixes them.
- **Zed shows the cost of after.** It reverted format-on-save for agent edits after three days, because the model was told "file changed on disk" and re-read it. It later formatted inside the edit tool, before the result: option (a).
- **No stock Go tool only removes imports.** goimports (`x/tools/imports.Process`) and gopls `organizeImports` also add imports, guessed from the workspace and `GOMODCACHE`: not deterministic, and a wrong guess (`math/rand` vs `crypto/rand`) changes meaning. `FormatOnly` turns off both adding and removing. gqlgen's `internal/imports/prune.go` removes unused imports with its own AST pass, then calls `imports.Process` with `FormatOnly: true`.

## Findings

**Claude Code hooks** (docs checked 2026-11-07):

- **PreToolUse can rewrite the call.** `updatedInput` replaces the whole input object, so an Edit rewrite resends `file_path`, `old_string`, `new_string` and `replace_all`. Pair it with `permissionDecision: allow` (or `ask`): without one, auto mode may deny the changed call, and with `defer` the rewrite is ignored. Rewrites from several hooks are not merged and no winner is guaranteed, so only one hook may rewrite Edit/Write. ([hooks reference](https://code.claude.com/docs/en/hooks#pretooluse-decision-control), [hooks guide](https://code.claude.com/docs/en/hooks-guide))
- **PostToolUse cannot undo the write.** It can only add feedback (`decision: block` with a reason, `additionalContext`) or change what Claude sees (`updatedToolOutput`). (same sources)
- **Vendor docs show post-edit formatting:** a PostToolUse `Edit|Write` hook running `prettier --write` ([guide](https://code.claude.com/docs/en/hooks-guide#auto-format-code-after-edits)); Oxc's hook runs `oxlint --fix` then `oxfmt` ([Oxc](https://oxc.rs/docs/guide/usage/coding-agents.html)). Neither uses `updatedInput`.

**Agent tools and guards:**

- **Aider** lints every edited file after the write by default. A non-zero exit plus output goes back to the model. Formatters used as linters may exit non-zero just because they changed the file, so its docs suggest `pre-commit run || pre-commit run`. ([docs](https://aider.chat/docs/usage/lint-test.html), `aider/linter.py`)
- **Continue** (VS Code) saves after the edit so format-on-save runs, compares the file before and after, and sends the formatter's diff to the model with the tool result, so later SEARCH/REPLACE edits match. ([PR 7660](https://github.com/continuedev/continue/pull/7660))
- **Zed** reverted agent format-on-save ([commit 7ceb792](https://git.secluded.site/zed/commit/7ceb792a5883583b576ba9c33a786da8d521cd0b), [PR 31403](https://github.com/zed-industries/zed/pull/31403)), then formatted inside the edit tool's buffer before the result ([PR 31623](https://github.com/zed-industries/zed/pull/31623)).
- **Lefthook** `stage_fixed` runs `git add` on the command's files after a fixer, without checking the fixed content again. ([docs](https://lefthook.dev/configuration/stage_fixed/))
- **TDD Guard** runs its linter (golangci-lint for Go) only in PostToolUse, only when `LINTER_TYPE` is set, never with a fix flag; stored results can block the next PreToolUse. ([docs](https://github.com/nizos/tdd-guard/blob/main/docs/linting.md))

**Go tools:**

- `x/tools/imports.Process` formats like `go/format` and adds and removes imports in one call. It works on bytes in memory: pass the content as `src` with the real filename, whose directory decides which imports it can pick. ([pkg.go.dev](https://pkg.go.dev/golang.org/x/tools/imports))
- `Options.FormatOnly` (`-format-only`) disables adding *and* deleting: formatting plus import sorting only. (same)
- gqlgen's [prune.go](https://github.com/99designs/gqlgen/blob/master/internal/imports/prune.go) is a remove-only pass: its own AST walk finds unused imports, `astutil.DeleteNamedImport` drops them, then `imports.Process` with `FormatOnly: true`. Its unused check is syntactic (selectors not resolving to a local object), not type-checked.
- gopls `source.organizeImports` deletes duplicate and unused imports, adds imports for undefined symbols by heuristics that "may sometimes make surprising choices", and sorts. ([transformation.md](https://go.googlesource.com/tools/+/refs/heads/master/gopls/doc/features/transformation.md))

## Design for todd (synthesis, medium confidence)

1. Apply the Edit/Write to the current file in memory: the whole proposed file.
2. Remove unused imports, never add any; then `go/format` (or `imports.Process` with `FormatOnly`). Pinned x/tools, run through `TODD_EXEC`.
3. Judge those bytes (tests, mutation).
4. If they differ from what Claude proposed: `updatedInput` with every field and `permissionDecision: allow`, plus `additionalContext` with the formatter's diff (as Continue does).

## Caveats and open questions

- **Rewriting an Edit is awkward.** The unused import usually lies outside `old_string`/`new_string`, and `updatedInput` cannot turn an Edit into a Write. todd would widen `old_string` to cover the import block through the edited region (or the whole file), still matching the file exactly. No source shows this done.
- **Possible bug, not verified:** a Claude Code issue reports that PreToolUse `updatedInput` is silently ignored for the Edit tool while working for Read and Bash ([claudeissues.com 47853](https://claudeissues.com/issue/47853-bug-pretooluse-updatedinput-silently-ignored-for-edit-tool-works-for-read-and-ba)). Test it in a PoC before designing on it. Fallback: deny with the formatted content as the fix.
- **Unused-import detection by syntax clashes with todd's rule** (deterministic sources first). A type-checked alternative (`go/types` errors with code `UnusedImport`, or the compiler's) was not researched.
- Not researched: whether gofmt output changes between Go releases (pinning assumed); hook-vs-write races; whether Claude Code tells the model about bytes a PostToolUse hook changed. Cursor, Cline, OpenHands and Codex CLI gave no claim that survived verification.
- **Refuted (1-2):** "the most restrictive hook wins and how `updatedInput` values combine is undocumented": the guide does say rewrites are not merged.

Related: #440 (a test deletion that ends amber skips the lost-mutant check), #441.
