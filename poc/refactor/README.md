# PoC: judging production refactors (#72, #94), 2026-10-20

Throwaway code. Question: which production refactors can todd prove without a
mutation run, and what does a changed-lines mutation run cost per edit?
Copied here from the scratchpad with `cp` (guard exception, noted on #94).

## Tools

- `astsame/`: are two versions of a Go file the same program up to
  formatting, comments and a consistent renaming of function-local names?
  `go/parser` + `go/types` + `reflect`, no text matching.
  `cases/`: base.go and 8 edits (input files, not one package).
- `newdecls/`: top-level functions/types new in AFTER vs BEFORE, with
  exported/used (uses outside the declaration and its methods).
- `inline/`: extract-function cases A-C; `run.sh` inlines the helper back with
  gopls v0.20.0 (`codeaction -kind=refactor.inline.call -exec -write`).
- `harness/`: `gen.py` writes a base tree and 12 production refactor
  scenarios; `run.sh` runs, per edit: tests -> same AST -> only new unused
  unexported declarations -> inline back -> changed-lines mutation
  (go-mutesting `--git-diff-lines --git-diff-base=HEAD`, changed files as
  targets). Paths assume a container with the scratchpad at `/t`.

## Results

astsame (8 cases): format/comments, rename locals, rename parameter, swap two
locals -> SAME; rename method (`String` -> `Str`), rename package function,
`+=` -> `-=`, capturing rename -> DIFFERENT.

Inline back: A (expression) and C (two call sites) -> SAME; B (statements)
-> gopls literalizes into `func() int {...}()` -> DIFFERENT, falls back to
mutation.

Harness (13 edits, Docker, warm cache):

```
01 format-and-comments        allow refactor              same AST                   0.8s
02 rename-local               allow refactor              same AST up to renaming    0.9s
03 rename-parameter           allow refactor              same AST up to renaming    1.0s
04 extract-expression         allow refactor              inline back                4.2s
05 extract-statements         allow refactor              mutation, 3 killed         4.9s
06 inline-function            deny untested-change        mutation, 1 escaped        2.5s
07 delete-dead-code           allow refactor              mutation, 0 mutants        1.8s
08 extract-class-in-steps 1   allow refactor              dead code                  0.8s
08 extract-class-in-steps 2   allow refactor              mutation, 5 killed         2.3s
10 logic-change               deny refactor-breaks-tests  tests red                  0.9s
11 rename-captures-variable   deny refactor-breaks-tests  tests red                  1.0s
12 rename-method-untested     deny untested-change        mutation, 6 escaped        3.6s
13 add-untested-branch        deny untested-change        mutation, 6 escaped        2.4s
```

06: the surviving mutant (`100 -> 99`) was already there before the inline;
decided to stay absolute (Q33): add a characterisation test first.

Changed-lines mutation on spf13/pflag (12k lines, 166 tests): target `./`
23-34 s (go-mutesting generates all 2026 mutants, then filters by diff),
changed file only 1.7-1.9 s (1 line), changed file + `--match` on changed
functions 3.7-4.2 s (17 mutants). New files need `git add -N` or the diff
does not see them (#99).
