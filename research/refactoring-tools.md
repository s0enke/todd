# Deterministic refactoring tools (no LLM)

| language | tool | operations | CLI? |
|---|---|---|---|
| Go | gopls `codeaction -exec -kind ... file.go:#start-#end` | extract function, extract method, extract variable, extract to new file, inline call, ... | yes |
| Go | gopls `rename` | rename identifier across packages | yes |
| Go | `gofmt -r 'pattern -> replacement'`, `eg` (x/tools) | expression rewrites | yes |
| Go | goextract | extract method | abandoned (2016) |
| Python | rope (library) | rename, extract method/variable, inline, move class/function/module/method, introduce parameter, encapsulate field; preview + undo | library; needs a thin CLI wrapper |
| Python | LibCST codemods | custom AST rewrites | yes |
| both | ast-grep `--rewrite` | pattern rewrites | yes |

Extract class: no CLI tool in Go or Python (only IDEs: GoLand Extract Interface, PyCharm Extract Superclass).
It can be composed from tool steps, e.g. Python: create empty class + field (scaffold) -> rope MoveMethod to the field's class;
Go: gopls extract method -> extract to new file -> manual struct + wiring.

Caveat (gopls docs): Extract/Inline can lose comments.

Sources: https://go.dev/gopls/features/transformation, https://go.googlesource.com/tools/+/master/gopls/internal/cmd/usage/codeaction.hlp,
https://rope.readthedocs.io/en/stable/overview.html, https://beta.pkg.go.dev/github.com/petergtz/goextract,
https://etd.auburn.edu/handle/10415/4835, https://www.jetbrains.com/help/go/2025.1/extract-interface-dialog.html
