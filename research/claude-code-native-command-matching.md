# Claude Code's native command matching: can it tell "exactly one refactoring-tool run"?

Date: 2026-12-18. Question: todd wants to treat a Bash call as a refactoring-tool
run only when the call is exactly one invocation of a command on a
project-configured list. Can Claude Code's own matching answer that, so todd
needs no shell parser?

Sources: the official docs, [hooks](https://code.claude.com/docs/en/hooks),
[permissions](https://code.claude.com/docs/en/permissions),
[settings](https://code.claude.com/docs/en/settings). The quotes below were
extracted by a fetch tool; the wording is not checked against the pages by
hand, and the hooks page was only partly readable.

## Answer

No. The hook `if` condition matches when **any** subcommand matches and is
best effort; permission allow rules require **every** subcommand to match, but
no hook learns which rule matched. Neither says "this call is exactly one run
of that command". The check has to be made in todd from `tool_input.command`;
the docs give no parsed form of it.

## The hook `if` field (hooks)

- One permission rule string per handler, e.g. `"if": "Bash(git *)"`: "The
  `if` field holds exactly one permission rule. There is no `&&`, `||`, or
  list syntax".
- Evaluated only on `PreToolUse`, `PostToolUse`, `PostToolUseFailure`,
  `PermissionRequest`, `PermissionDenied` and `PreSkillShellCommand`.
- No match means the hook is not started; the hook gets no "matched" flag.
- It runs "when any subcommand of the Bash input matches". A leading
  `VAR=value` is stripped; `$()` and backticks are checked.
- It fails open: "When Claude Code can't split the Bash input into
  subcommands, it runs your hook without applying the pattern".
- "Because the `if` filter is best-effort, use the permission system rather
  than a hook to enforce an allow or deny."

## Permission rules (permissions)

- Allow: "Every subcommand must be allowed for a compound command to run
  without a prompt"; `Bash(safe-cmd *)` does not allow `safe-cmd && other-cmd`.
- Deny and ask: "apply when any subcommand matches them, including a command
  nested inside a subshell, a command substitution".
- Separators: `&&`, `||`, `;`, `|`, `|&`, `&`, newlines.
- Wrappers stripped before matching: `timeout`, `time`, `nice`, `nohup`,
  `stdbuf`, `command`, `builtin`; `xargs` only without flags.
- `sh -c '…'` is not looked into: "A deny rule doesn't match the same program
  by path or inside `sh -c`".
- "Bash permission patterns that try to constrain command arguments are
  fragile"; a Bash rule "isn't a security boundary around the program".
- Line continuations and here-docs as matched text: not documented.
- A `PreToolUse` hook's "allow" does not override a deny or ask rule.

## What a hook learns about a Bash call (hooks)

- `tool_input`: `command`, `description`, `timeout`, `run_in_background`. No
  parsed command, subcommand list or sandbox flag is documented.
- `tool_response` (PostToolUse): `stdout`, `stderr`, `interrupted`, `isImage`,
  and `bashEditDiff` (`changedFiles`, `createdFiles`, `deletedFiles`, …),
  "best effort and in public beta".
- `PermissionRequest`: `tool_name`, `tool_input`, optional
  `permission_suggestions`. Which rule allowed a call: not documented.

## Configuring per project (hooks, settings)

- Plugin hooks merge with user and project hooks; hook entries merge across
  settings levels. A project can add its own hook entries with `if` in
  `.claude/settings.json`. Whether a plugin's `hooks.json` may use `if` is not
  stated explicitly (the field is listed among the common handler fields).
- `permissions.allow` lists merge across scopes and apply after the folder is
  trusted.

## For todd

- `if` is usable as a cheap pre-filter at most, never as the decision.
- "Exactly one invocation of a listed command" needs todd's own parse of
  `tool_input.command` (candidate: `mvdan.cc/sh/v3/syntax`), with the list in
  todd's own config.
