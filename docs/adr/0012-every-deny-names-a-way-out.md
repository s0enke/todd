---
status: accepted (Q135, maintainer, 2026-12-18)
---

# Every deny names a way out the agent can take itself

A guard that blocks an agent without saying how to get past is a deadlock. The agent then waits for a human, or leaves the guard: a Bash write, a revert outside todd, a step nobody judges. This happened. #1104 was a red first-add contract test that could be neither greened nor removed. #1147 was a red tree with no guarded exit. #1403 was a wrong expectation after the code, where forward was `test-passes` and back was `breaks-passing-test`. On 2026-12-18 the Bash bracket put back valid red steps with only "tests fail after this Bash call (red)", and the builder believed Bash skips the guard and reverted a change the bracket had already kept.

So every verdict that stops the agent says what the agent can do next, inside the guard:

- **A deny** (PreToolUse) and **a put-back** (the Bash bracket) name at least one step the agent can take with its own tools that the guard allows or judges: change the test first, split the step, make it only delete, step back to the last green (`git restore`, #1493), or redo it one file at a time.
- **A todd-error** names what failed and the agent's next step: retry, or take a smaller step. Only an environment failure the agent can't fix (Docker down, a broken exec prefix) may say "tell the maintainer".
- **A kept Bash change is said, not silent**, so the agent knows its step was judged.
- The maintainer's terminal outside Claude stays a fallback for the maintainer, never the way out a message names.

## Considered Options

- **Name a way out only where one is known (today).** Each Q-row adds its own hint (Q67's "change it first", #1002's "make this edit only delete", #1493's way out of red). Gaps stay unseen until an agent deadlocks.
- **A generic "ask the maintainer".** It is always true, and it turns every deny into a human interrupt. Rejected: todd exists so the agent can work alone.

## Consequences

- **A deny cause with no way out is a bug** (false block or missing rule), not a message to polish. The fix is a rule that makes some step pass, then the message that names it.
- **Each deny cause in the catalogue gets a scenario whose reason names its way out.** Existing causes are checked one by one, and a cause that has none gets a ticket.
- **The Bash bracket's messages change:** a put-back names "one file per call (judged as a Write), or step back to the last green, then redo red-first"; a kept change says so (#1545, the shell PoC).
- Builds on Q117 (tests back to the last green), Q127 (#1403), #1387 (naming the way back) and ADR 0002 (the cause leads the reason).
