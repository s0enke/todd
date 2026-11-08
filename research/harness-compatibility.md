# todd and other coding-agent harnesses (2026-11-08)

Deep research (workflow, 6 angles, 28 sources, 25 claims verified 3 votes each: 24 confirmed, 1 refuted). Question: which harnesses can host todd as a guard that runs before an edit, denies with a reason the model sees, waits 10–100+ min, and catches shell writes?

## Verdict per harness

| harness | runs before an edit, sees new content | deny with reason to the model | long waits | on timeout/error | rewrite / ask | adapter needs |
|---|---|---|---|---|---|---|
| Codex CLI | yes: PreToolUse, edits as an `apply_patch` envelope in `tool_input.command` | yes: Claude's `permissionDecision: deny` + reason, or exit 2 | yes: default 600 s, no upper cap for PreToolUse/Stop | **fails open** | rewrite yes (`command`); `ask` not supported (hook marked failed, tool runs) | parse the patch to rebuild the file; set a large timeout |
| pi (earendil-works/pi) | yes: `tool_call` event in a TS extension; edit = `{path, edits:[{oldText,newText}]}` | yes: `{block, reason}` back to the model | not documented | **fails closed** (a throwing handler blocks) | rewrite yes (mutable input) | a TS extension that runs the todd binary; apply the oldText/newText pairs |
| Gemini CLI | yes: BeforeTool, `write_file`/`replace` with file_path/content, old_string/new_string | yes: deny + reason, or exit 2 | yes: default 60 s, no max, set explicitly | not stated | rewrite yes (merged `tool_input`) | map names; note: replaced by Antigravity CLI since 2026-06-18 |
| GitHub Copilot (CLI, VS Code, app) | yes: preToolUse; a Claude-compatible `PreToolUse` alias with Claude tool names | yes: deny + reason; exit 2 or a crash denies | default 30 s, no documented max | **timeouts fail open** (also policy hooks) | rewrite (`modifiedArgs`), `ask` (deny under cloud agent/autopilot) | a large `timeoutSec`; an overrun loses the verdict |
| Cline | script hooks (v3.36, macOS/Linux): `{cancel, errorMessage}`, model visibility unclear; SDK plugins: `beforeTool` with skip+reason, input rewrite, human approval | SDK: yes | docs say 3 s per plugin hook call (hard limit refuted 0-3, unresolved) | SDK default **fails open** | yes | probably an async pending/deny protocol |
| Aider | **no**: only `--lint-cmd`/`--test-cmd`, after files are written | after the fact only | – | – | – | todd can only check after an edit |

No verified claims about opencode, Cursor, Antigravity CLI, the Agent Client Protocol or AGENTS.md conventions (see Open questions).

## For todd

- **Claude Code's hook format is the de-facto standard:** Codex, Gemini and Copilot's alias copy `permissionDecision`, exit 2, `tool_name`/`tool_input` and Claude's tool names. Codex even sets `CLAUDE_PLUGIN_ROOT`. Observed convergence, no formal standard.
- **Biggest risk: failing open.** Codex, Copilot and Cline (default) let the edit through when a hook times out or errors. A todd check that runs past the harness's limit protects nothing, silently. Adapters must set large timeouts, and todd should answer inside the limit (deny with "still checking, retry" rather than overrun), see #450's retry-as-acknowledgement idea.
- **Edits come in three shapes:** full content (Write), old/new string pairs (Claude, Gemini, pi), a patch envelope (Codex `apply_patch`). The harness adapter rebuilds the proposed file; the check stays the same (CONTEXT: Harness adapter).
- **Shell writes (need 5):** no harness checks shell writes by content. Codex's sandbox is by path only (`.git` read-only, so `git checkout` may fail). Each adapter must judge Bash commands itself, or rely on checkpoints.
- **`ask`:** works in Claude Code and Copilot (not in its autopilot), not in Codex.
- **Stop/checkpoints (need 6):** events exist (Codex Stop, Gemini AfterAgent, Copilot agentStop, pi agent_end); whether they can block was confirmed for none.

## Findings (verified)

- **high, 3-0:** Codex CLI: its PreToolUse hook catches file edits made through apply_patch (the matcher can be apply_patch, Edit or Write, but tool_name is always apply_patch) as well as Bash and MCP tools. Edits arrive as a patch string (the *** Begin Patch envelope with Add/Update/Delete File markers) in tool_input.command, not as a path plus the full new content, so a todd adapter must parse the patch and apply it to the current file to rebuild the proposed content.
  Sources: https://developers.openai.com/codex/hooks.md (now learn.chatgpt.com/docs/hooks.md), github.com/openai/codex PR #20527
- **high, 3-0:** Codex CLI: a hook can deny with a reason in three ways, all using Claude Code's format: hookSpecificOutput {hookEventName: PreToolUse, permissionDecision: deny, permissionDecisionReason}, the legacy {decision: block, reason}, or exit code 2 with the reason on stderr. A deny must include a non-empty reason. permissionDecision 'ask', 'approve', continue:false and stopReason are parsed but not supported: when they are used, Codex marks the hook as failed and lets the tool run. updatedInput for apply_patch/Bash must contain a string 'command'. Codex sets CLAUDE_PLUGIN_ROOT so existing Claude plugin hooks keep working. todd's existing Claude Code deny output should therefore work almost unchanged, but its 'ask' path will not.
  Sources: https://developers.openai.com/codex/hooks.md, openai/codex codex-rs/hooks/src/events/pre_tool_use.rs, openai/codex codex-rs/hooks/src/engine/output_parser.rs
- **high, 3-0:** Codex CLI timeouts: the value is in seconds and defaults to 600 s for most hooks. Only SessionEnd and Interrupt are capped (3 s max). PreToolUse and Stop have no upper limit in the code (timeout_sec.unwrap_or(600).max(1)), so long todd checks are possible if an explicit timeout is set. Errors and timeouts fail open, so the timeout must be set generously.
  Sources: https://developers.openai.com/codex/hooks.md, openai/codex codex-rs/hooks/src/engine/discovery.rs, openai/codex codex-rs/hooks/src/events/session_end.rs
- **high, 3-0:** The Codex sandbox does not replace a guard, though it does affect shell writes. In workspace-write mode (the default), the OS sandbox (Seatbelt on macOS, bubblewrap on Linux/WSL2) covers every spawned command, including sed and git, but only by path. Edits inside the workspace (plus any writable_roots) need no approval, and nothing checks file content. .git and .codex stay read-only even inside writable roots, so `git checkout` may fail outright. todd would still have to check Bash commands itself through PreToolUse.
  Sources: https://developers.openai.com/codex/concepts/sandboxing.md (now learn.chatgpt.com/docs/sandboxing.md), codex-core README
- **high, 3-0 (two merged claims):** pi (the repo moved from badlogic/pi-mono to earendil-works/pi; the package is @earendil-works/pi-coding-agent): TypeScript extensions can subscribe to `tool_call`, which fires before any tool (bash, read, write, edit) runs. Returning {block: true, reason?, terminate?} skips the call. A handler that throws also blocks it (fail-safe). The reason comes back to the LLM as the error tool result. This covers todd's needs (1) and (2), and it is the only harness here where a guard error blocks the edit instead of allowing it.
  Sources: https://raw.githubusercontent.com/earendil-works/pi/refs/heads/main/packages/coding-agent/docs/extensions.md, https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/extensions.md, earendil-works/pi packages/agent/src/agent-loop.ts, earendil-works/pi packages/durable/src/harness/tool.ts
- **high, 3-0 (two merged claims):** pi: event.input is mutable, and pi does not re-validate it after changes, so an extension can rewrite tool input (need 4). The edit tool's input is {path, edits: [{oldText, newText}]}, with each oldText matched against the original file; edits must be unique and must not overlap. The write tool's input is {path, content}, and bash's is {command, timeout?}. A todd adapter must apply all oldText/newText pairs to the original file to rebuild the proposed content. Because pi has no shell-hook config, the adapter has to be a TS extension that runs the todd binary as a subprocess.
  Sources: https://raw.githubusercontent.com/earendil-works/pi/refs/heads/main/packages/coding-agent/docs/extensions.md, earendil-works/pi packages/coding-agent/src/core/extensions/types.ts, earendil-works/pi packages/coding-agent/src/core/tools/edit.ts
- **high, 3-0 (two merged claims):** Gemini CLI: the BeforeTool hook receives tool_name, tool_input, mcp_context and original_request_name. It can deny (decision deny/block plus a required reason, which goes to the model as a tool error so it can retry) or exit 2 with stderr as the reason, and the turn continues. A returned tool_input is merged over the original arguments (need 4). The write_file and replace tools pass file_path/content and old_string/new_string. This is the same convention as Claude Code, so a todd adapter mostly needs to map field and tool names.
  Sources: https://geminicli.com/docs/hooks/reference/, https://code.claude.com/docs/en/hooks
- **high, 3-0:** Gemini CLI timeouts: set per hook in milliseconds, 60000 ms by default, with no documented or coded maximum. hookRunner.ts passes the value to setTimeout and kills the child process when it fires, so todd needs an explicit large timeout, and one is possible. The docs page now carries a banner saying Gemini CLI was replaced by Antigravity CLI on 2026-06-18, so it is unclear how these hooks carry over.
  Sources: https://geminicli.com/docs/hooks/reference/, google-gemini/gemini-cli packages/core/src/hooks/hookRunner.ts
- **high, 3-0 (four merged claims):** GitHub Copilot (CLI, VS Code and the Copilot app share one harness): the preToolUse hook gets toolName/toolArgs (camelCase). A Claude-compatible PascalCase `PreToolUse` alias gets tool_name/tool_input and Claude tool names (bash→Bash, edit/str_replace_editor/apply_patch→Edit, create→Write). The hook can return permissionDecision allow/deny/ask with a permissionDecisionReason, which the agent sees and which is required for deny, and modifiedArgs to rewrite input. Exit 2 or a crash denies. 'ask' becomes deny under the cloud agent and in autopilot. Events include agentStop, which can act as a Stop checkpoint, though whether it can block is not documented. VS Code warns that neither payload format guarantees the same tool arguments as an older hook, and that 'Sharing a hook file location does not establish runtime compatibility'.
  Sources: https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference, https://code.visualstudio.com/docs/copilot/customization/hooks, https://docs.github.com/en/copilot/reference/hooks-reference
- **high, 3-0 (two merged claims):** GitHub Copilot timeouts break todd's model. timeoutSec defaults to 30 s with no documented maximum, and command-hook timeouts always fail open, even for preToolUse and admin policy hooks: the call 'proceeds through the normal permission flow'. HTTP preToolUse hooks also fail open on errors. A todd check that runs past timeoutSec therefore loses its verdict, and in auto-approve or autopilot modes the edit goes through.
  Sources: https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference, https://code.visualstudio.com/docs/copilot/customization/hooks, https://docs.github.com/en/copilot/reference/hooks-reference
- **medium, 3-0 (four merged claims):** Cline has two hook mechanisms. (a) Script hooks, added in v3.36 (Nov 2025, macOS/Linux only): PreToolUse gets JSON on stdin with the tool name and parameters (the docs' sample reads .preToolUse.parameters.path) and blocks by returning {cancel: true, errorMessage}, but it is undocumented whether the model sees errorMessage (one docs summary says it is shown to the user). (b) SDK plugins: a beforeTool hook gets tool/toolCall/input and can return skip+reason (the reason goes to the model), input (replace the input), policy {autoApprove:false} (require human approval), appendContext and stop. On paper this matches todd's needs (1), (2) and (4) best. The current docs.cline.bot hook pages now point to SDK Plugins, which suggests the API is moving to plugins.
  Sources: https://cline.bot/blog/cline-v3-36-hooks, https://docs.cline.bot/sdk/plugins.md, docs.cline.bot/features/hooks/hook-reference
- **medium, 3-0 (the 3 s hard-limit claim was refuted 0-3):** Cline SDK plugin failures fail open by default. With hookErrorMode 'ignore' (the default), a hook that throws, rejects or times out is recorded and the run continues as if it returned nothing. Only the session-wide 'throw' mode fails closed, and it fails the whole run. A hook that keeps failing is marked degraded, and five failures in a row mark it failed. The docs also state 'Each plugin hook call has a 3-second timeout', but a stronger claim that this is a hard limit unsuitable for todd was refuted 0-3, so the real limit is unresolved. In practice a todd adapter would have to start the check asynchronously or return skip:true itself before any deadline.
  Sources: https://docs.cline.bot/sdk/plugins.md
- **high, 3-0 (two merged claims):** Aider cannot host todd as a guard that runs before edits. Its only hooks, --lint-cmd and --test-cmd, run after apply_updates() has written the files. --lint-cmd gets one relative filename per call, signals errors through a non-zero exit plus stdout/stderr, and runs on every edited file by default (auto-lint). The output is fed back to the model so it can repair the code afterwards. There is no plugin or callback registry. --git-commit-verify only runs git pre-commit hooks, after the files are written. todd could at most run there as a check after the edit, not as a guard before it.
  Sources: https://aider.chat/docs/usage/lint-test.html, https://aider.chat/docs/config/options.html, Aider-AI/aider aider/coders/base_coder.py, Aider-AI/aider aider/linter.py

## Refuted

- Every Cline plugin hook call has a hard 3-second timeout. That is far too short for todd's synchronous checks, which can take 10-100+ minutes. (0-3, https://docs.cline.bot/sdk/plugins.md)

## Caveats

Coverage gaps: no claims about opencode, Cursor (agent/CLI), Copilot's cloud coding agent beyond the ask→deny note, Agent Client Protocol, AGENTS.md, or shared hook standards survived verification, so this report does not answer the emerging-standards question. The only evidence on convergence is that Codex, Gemini and Copilot's PascalCase alias all copy Claude Code's shapes (permissionDecision, exit 2, tool_name/tool_input, Claude tool names). That is an observed convergence, not a formal standard. Time-sensitivity: the docs moved during research (Codex docs now at learn.chatgpt.com; pi repo moved to earendil-works/pi; Gemini CLI is marked as replaced by Antigravity CLI as of 2026-06-18; Cline's hook docs now redirect to SDK plugins; VS Code hooks are in Preview). Payload shapes may change. Conflicting evidence: the Cline 3 s plugin timeout appears in the docs, but the claim that it is a hard limit was refuted; the Codex apply_patch field (command vs patch) differs in one third-party adapter. Unknowns for todd's needs: pi documents no tool_call timeout (need 3); Codex does not support 'ask', and the others limit it in some modes (need 4); none of the sources shows a harness-native way to inspect shell writes by content (need 5); and Stop-hook blocking semantics were confirmed for none of the harnesses (need 6). Most harnesses fail open on timeout (Codex, Copilot, and Cline in its default mode); pi fails closed when the handler throws. The verified sources also do not say how Gemini behaves on a timeout.

## Open questions

- Do opencode (plugin API, tool.execute.before), Cursor's agent hooks and Gemini's successor Antigravity CLI offer a hook that runs before edits and blocks with a reason? What timeouts and failure behaviour do they have?
- Is any cross-harness hook standard emerging (Agent Client Protocol permission requests, a shared hooks.json, AGENTS.md conventions)? Or is Claude Code's hook format the de-facto standard that a single todd adapter layer could target?
- What are the real timeout limits and fail-closed options for the pi tool_call extension and Cline SDK beforeTool? Can todd's 10–100+ minute checks run synchronously there, or do they need an async 'pending → deny with retry' protocol?
- Which Stop/agentStop events (Codex Stop, Gemini AfterAgent, Copilot agentStop, pi agent_end) can block the agent or make it continue, so todd can run checkpoint checks and catch changes made through shell commands after the fact?

## Sources

- https://developers.openai.com/codex/hooks.md (primary)
- https://github.com/openai/codex/issues/32573 (forum)
- https://developers.openai.com/codex/concepts/sandboxing.md (primary)
- https://pushary.com/codex-hooks (blog)
- https://serpro69.github.io/claude-toolbox/0.16/adr/0005-codex-hook-enforcement-gap/ (blog)
- https://pivanov.github.io/agent-hooks-bridge/adapters/codex.html (blog)
- https://raw.githubusercontent.com/earendil-works/pi/refs/heads/main/packages/coding-agent/docs/extensions.md (primary)
- https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/extensions.md (primary)
- https://github.com/kcosr/pi-extensions (blog)
- https://claudskills.com/skills/pi-extension-builder/SKILL.md (blog)
- https://urandom.io/blog/2026-03-07-pi-dev-deep-dive (blog)
- https://awesome.ecosyste.ms/projects/github.com%2Fcode-yeongyu%2Fpi-apply-patch (blog)
- https://geminicli.com/docs/hooks/reference/ (primary)
- https://pivanov.github.io/agent-hooks-bridge/capability-matrix.html (blog)
- https://forum.cursor.com/t/cursor-agent-imported-claude-code-plugin-hooks-get-a-cursor-shaped-payload-so-pretooluse-gates-fail-open/173171 (forum)
- https://www.developersdigest.tech/blog/coding-agent-hooks-fail-open-vs-fail-closed-2026 (blog)
- https://www.mintlify.com/anomalyco/opencode/sdk/plugin-api (unreliable)
- https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference (primary)
- https://code.visualstudio.com/docs/copilot/customization/hooks (primary)
- https://cline.bot/blog/cline-v3-36-hooks (primary)
- https://docs.cline.bot/sdk/plugins.md (primary)
- https://aider.chat/docs/usage/lint-test.html (primary)
- https://agentclientprotocol.com/protocol/tool-calls (primary)
- https://codex.danielvaughan.com/2026/06/25/agent-hook-convergence-codex-cli-claude-code-gemini-cli-kiro-opencode-portable-governance/ (blog)
- https://docs.rs/crate/agent-harness-adapter-core/latest/source/src/hook/mod.rs (secondary)
- https://github.com/openai/codex/issues/18491 (forum)
- https://developers.openai.com/codex/hooks (primary)
- https://github.com/anomalyco/opencode/issues/5894 (forum)
