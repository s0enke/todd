# LikeC4, with the package graph generated from `go list`

LikeC4 fits todd's goal best: diagrams as code in the repo, checked against the code so drift fails a check, and readable by agents as text. But none of the tools researched compares a model with source code, so todd has to build that part. The cleanest way is to generate the model's package elements and import relationships from `go list -deps -json`, which is structured output. Commit that file, and fail when regenerating it changes anything. Then run `likec4 validate --json` in Docker, so any hand-written view that names a renamed or deleted package fails with an unresolved reference.

The alternatives are weaker for this goal:
- **Structurizr DSL** is the strict C4 option, but its standalone CLI was archived in February 2026 and its `validate` is barely documented.
- **Mermaid C4, C4-PlantUML and D2** have no shared model to check, one diagram per block, so they suit rendered output, not the source of truth.

One gap remains in LikeC4 itself: steps of a dynamic view (for example "one check, step by step") are never checked against the model's relationships. A pipeline view drifts unless todd adds its own test for it.

Research date 2026-11-04. 25 claims verified with three votes each: 22 confirmed, 3 refuted. Versions are as of that date.

## LikeC4

- **Model and views.** One model, many views, inspired by C4 and Structurizr DSL. It is not C4-strict: element kinds and nesting depth are defined in a `specification` block ([README](https://github.com/likec4/likec4), [specification](https://likec4.dev/dsl/specification)). For todd, kinds like `actor`, `hook`, `system`, `package` and `externalTool` are free to define, and keeping them consistent is up to the maintainer. Structurizr, as a competitor, calls this a weakness ([docs.structurizr.com/ai](https://docs.structurizr.com/ai)).
- **Version and pace.** v1.60.0 (2026-10-15), releases every 2–4 weeks ([releases](https://github.com/likec4/likec4/releases)). The MCP and SDK features are only months old, so pin versions.
- **`likec4 validate` can gate CI** ([CLI](https://likec4.dev/tooling/cli/)).
  - It exits 1 on errors: syntax, semantic and linking errors (unresolved references), and layout drift. Source: `process.exitCode = result.valid ? 0 : 1`.
  - Flags: `--json`, `--no-layout`, `--max-warnings N`, `--project`, `-f/--file`. `--file` and the exit-code fix arrived in v1.53.0 (2026-03-20).
  - It never compares the model with code.
- **Exports.**
  - `export markdown` (GitHub-flavoured, with embedded Mermaid), Mermaid, D2, PlantUML and LikeC4 DSL. All emit LF since v1.59.3 (2026-09-02), so the output is byte-identical across platforms and can be committed and diffed. Mermaid export of views with a `group` was broken until v1.59.4.
  - `export json` exists, but its schema is undocumented. A Go test reading it would depend on an unstable format.
- **SDK round-trip.** A TypeScript/Node SDK, since v1.59.0 (`Builder.fromParsed`, `toDSL`, `writeDSL`). It is deliberately lossy: comments, positions and formatting are dropped. v1.60.0 added views, dynamic ones included, to the DSL generator. So regenerate only a machine-owned file, never hand-written DSL. A Go generator can write the DSL text itself and needs no Node.
- **Dynamic views** ([dynamic](https://likec4.dev/dsl/views/dynamic/)).
  - Steps live only in the view. A step between two elements that have no model relationship is accepted without a diagnostic (`findRelations()` returns `{}`). Only missing endpoints, parent–child steps and nesting errors are flagged.
  - The `sequence` variant allows only leaf elements.
  - `par` and `alt` blocks are experimental.
- **Docker** ([docker](https://likec4.dev/tooling/docker/)). Official images on Docker Hub (`likec4/likec4`) and GHCR bundle Node 22, Graphviz, Playwright and the CLI. Pinnable tags (`1.60.0`); run as `docker run --rm -v $PWD:/data likec4/likec4:1.60.0 …`. Expect root-owned output files in the mount (inference).
- **MCP server** ([mcp](https://likec4.dev/tooling/mcp/)). `likec4 mcp` or `npx -y @likec4/mcp`, over stdio or `--http` on port 33335. About 20 read, query and render tools: search and read elements, `find-relationships`, incomers and outgoers, relationship paths, `element-diff`, `render-view`. None of them validates the model. Agents can read the `.c4` files as plain text without it.

## The alternatives

| Tool | Shared model | Check that gates CI | Dynamic view | Notes |
| --- | --- | --- | --- | --- |
| **LikeC4** 1.60.0 | yes | `validate --json`, exit code | yes (+ leaf-only sequence) | Docker images; MCP; not C4-strict |
| **Structurizr DSL** | yes (C4-strict) | `validate -workspace`; exit codes and checks undocumented ([validate](https://docs.structurizr.com/validate)) | yes | standalone CLI [archived 2026-02-04](https://github.com/structurizr/cli), replaced by "vNext" tooling |
| **Mermaid C4** | no, one block = one diagram ([c4](https://mermaid.js.org/syntax/c4.html)) | none | `C4Dynamic` | features unfinished; the c4-beta RFC keeps one block per diagram on purpose ([#7844](https://github.com/orgs/mermaid-js/discussions/7844)) |
| **C4-PlantUML** | no | none | Dynamic; "does not offer a full sequence diagram support" ([README](https://github.com/plantuml-stdlib/C4-PlantUML)) | |
| **D2** | no | `d2 validate` (v0.7.0), `d2 fmt --check` (v0.6.9), syntax only ([releases](https://github.com/d2lang/d2/releases)) | no | its C4 support was not settled (a claim of "no C4 semantics" was refuted) |

Structurizr's AI page recommends its own models-as-code over diagrams-as-code tools, because those "don't understand the C4 model and don't respect its rules". That's a vendor's position. No independent study of which notation agents read or write best survived verification.

## What fits todd

The stack below is an inference built from the confirmed facts above, not documented practice elsewhere.

1. **Hand-written model and views** in `architecture/*.c4`:
   - a `specification` with actor, hook, system, package and externalTool;
   - a system-context view: agent → Claude Code hook → todd → `go test`, mutago, Infection, git behind the exec prefix;
   - a package view;
   - a sequence view of one `check`.
2. **Generated package graph** in `architecture/packages.gen.c4`, written by a Go test or a `go generate` step from `go list -deps -json ./...`. It holds one leaf element per internal package plus `cmd/todd`, and one relationship per internal import. That's structured output, so it fits the deterministic-sources rule. todd's own `DepsCommand` already reads the same data.
3. **The check**, in the toolchain container:
   - regenerate `packages.gen.c4`;
   - `git diff --exit-code`;
   - `docker run --rm -v $PWD:/data likec4/likec4:1.60.0 validate --json`.

   A renamed package changes the generated file, and every view that still names it fails.
4. **Optional:** a Go test that checks every step of the sequence view against a generated import edge, since LikeC4 doesn't.
5. **Rendering:** `export markdown` (Mermaid that GitHub renders) or a static `build`. Agents read the `.c4` text directly or through `likec4 mcp`.

Trade-offs:
- **Imports are only one view of todd.** The runtime edges (hook → todd → exec prefix → tools) are not imports. They stay hand-maintained and unchecked, unless they get derived from the exec-prefix call sites or from e2e traces (open question 4).
- **Docker becomes a test dependency** for the `validate` step. todd already runs everything through Docker, so the cost is one more pinned image.
- **Clutter:** generated relationships for about 11 packages can crowd views unless the views filter them.
- **Guarded generator code:** the generator is Go code in todd's repo, so it is written test-first under the guard like everything else.

## Open questions

1. Would go-arch-lint, arch-go or depguard rules (checking code against allowed imports) be simpler than a generated model, or a good addition? Could those rules come from the same `.c4` model? Not covered by verified sources.
2. Is the schema of `likec4 export json` stable enough for a Go test to read relationships directly?
3. Is there independent evidence on whether agents read and edit LikeC4, Structurizr, Mermaid or D2 more accurately?
4. How to check runtime edges (hook → todd → exec prefix → tools) deterministically, for example from exec-prefix call sites in the AST or from e2e test traces.

## Caveats

- No claims survived on drift-detection practice or on Go architecture linters (go-arch-lint, arch-go, depguard, goda, go-callvis, go-structurizr), beyond vendor statements.
- IcePanel and Ilograph were not covered.
- Refuted (0–3), so these stay open rather than being settled the other way:
  - that Structurizr offers an MCP server with validation;
  - that Mermaid C4 has no real layout and is experimental;
  - that D2 lacks C4 semantics.
