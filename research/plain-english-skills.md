# Skills that make Claude write simple technical English

Date: 2026-12-28. Question from the maintainer: "the orwell skill and others
that drop claudes grammar 'the blah its blahs blubs blubbi' and write simple
technical english".

Method: I read the skill files on GitHub. I did not install or run any of them.
Star counts, licences and commit dates come from the GitHub API on 2026-12-28.
Text marked **Inference** is my conclusion, not a statement of a source.

## Answer

- **"The orwell skill" is not one known skill.** Many repos have one. The
  likeliest is [`orwell-writing`][tam] by tamdogood. I could not confirm it.
- **Most Orwell skills do not target the grammar in the question.** They target
  worn metaphors, long words, extra words and the passive.
- **The STE skills get closer.** They limit noun stacks, ask for one idea in
  each sentence and keep articles.
- **No candidate that I read has a rule against stacked possessives.**
- **Try first:** a short rule block in `CLAUDE.md`. See
  [Recommendation](#recommendation).

## What the quoted pattern means

This is an interpretation. The maintainer has not confirmed it. I read "the
blah its blahs blubs blubbi" as compressed grammar with these parts:

| Part | Example from this repo |
|---|---|
| Stacked possessives | "An edit's check reads the last green's own map, never HEAD's" (#1422) |
| A thing that acts like a person | "CI's mutants job takes the guard's rule" (`7f3496f6`) |
| A label plus a loose noun phrase | "docs: Q154, CI's second net and its wall times" (`c620e770`) |
| Noun stacks | "the PR's changed production lines" (Q154 in `docs/decisions.md`) |

A rough count: 64 of the last 200 commit subjects without merges match a search
for `'s` or `s'`. The search can also match "it's".

A study supports parts of this reading: Clark, Martin and Mahowald, ["Why is
AI-generated language so hard to understand?"][paper] (October 2026).

- All nine frontier and near-frontier models use "more inanimate subjects with
  animate verbs" than human writing. Most also use more stacked nouns in
  conversation. One example is "`is_file()` swallows that and returns False".
- The authors suspect a pressure for "information density". They trained a
  small model with a length penalty. It moved to shorter variants.
- The study does not measure possessives as a feature. It does not test style
  prompts. It has no reading test with people.

## Which one is "the orwell skill"?

GitHub code search gives 916 hits for "orwell" in `SKILL.md` files. I compared
the ones with a fitting name.

| Candidate | Fit with the question |
|---|---|
| [`orwell-writing`][tam], tamdogood/builder-essential-skills | **Likeliest.** It joins Orwell's rules and Simplified Technical English. |
| [`orwell`][baner], baner29/agent_skills | Exact name. Turns AI text into "simple, plain English". No STE. |
| [`orwell`][ddofer], ddofer/DSkills | Exact name. Has the best rule for the pattern. First commit 2026-12-20. |
| [`orwell`][kris], isotopp/kris-skill | Exact name. Its text is about stories and the voice of the author. |
| [`orwell-prose`][windowpane], bflandev/windowpane | Plugin. Also finds evasive political language. |
| [`orwells-rules`][surendranb], surendranb/writing-skills | The six rules with word lists. |

Why `orwell-writing` is likeliest (**inference**):

- The question names Orwell and "simple technical english". This skill has both.
- Other repos carry almost the same text: [raeffs/skills][raeffs-skill],
  [rfgamaral/pi-config][rfg] and [plain-technical-english][pte].
- Of the `orwell-writing` files that I compared, it has the oldest commit
  (2026-07-18).

A link or the place where the maintainer saw the skill would settle this.

## What is already installed

- `wait-what` is in the installed `mattpocock-skills` plugin (1.3.2). The user
  types it after an unclear message. It asks Claude to "talk in ASD-STE100
  Simplified Technical English" and to use `GLOSSARY.md`.
- No Orwell skill or humanizer is installed. `~/.claude/output-styles` does not
  exist.
- This repo sets `"outputStyle": "Concise"` in `.claude/settings.local.json`.

## Comparison

Size is the size of the main file. "Pattern rule" says if a rule targets the
grammar above, not only words.

| Candidate | Pattern rule | Trigger | Size | Licence | Stars | Last file commit |
|---|---|---|---|---|---|---|
| [orwell-writing][tam] | Partly: "Keep noun groups short. Use prepositions to show relationships between terms." | Claude picks it for prose tasks | 4.5 KB | MIT | 234 | 2026-07-21 |
| [orwell, ddofer][ddofer] | Yes: "No telescoping" names "noun strings built for the occasion". Also "Who did what." | On demand: audit, rewrite or edit | 12.4 KB | none found | 2 | 2026-12-28 |
| [orwell, baner29][baner] | No, only the six rules, cuts and a word list | Last pass over a draft | 7.3 KB | Apache-2.0 | 5 | 2026-11-16 |
| [orwell, isotopp][kris] | No, the six rules | On demand | 3.3 KB | GPL-3.0 | 7 | 2026-12-02 |
| [Orwell output style][raeffs-os], raeffs | Partly: "Keep one main statement in each sentence." | Always on | 1.1 KB | none found | 0 | 2026-08-19 |
| [SimpleEnglish][se] | Partly: "Break noun chains over three words with a preposition". Keeps articles and "that". | Skill, or an always-on output style | 10.9 KB skill, 5.7 KB style | MIT | 4,946 | 2026-12-25 |
| [asd-ste100-skill][dany] | Partly: at most 3 stacked nouns | On demand rewrite | 16.6 KB | MIT | 7,716 | 2026-11-30 |
| [ste80-humanizer][ste80] | Partly: "Three nouns in a row at most. Break stacks with 'of' or 'for'." | On demand, two passes | 15.8 KB | MIT | 1,464 | 2026-12-21 |
| [stop-slop][slop] | Partly: "No inanimate objects performing human actions" | Drafting, editing, review | 2.6 KB | MIT | 19,869 | 2026-03-17 |
| [nopus][nopus] | Partly: finds "Three or more nouns or modifiers compressed into one phrase" | Stop hook, at most one rewrite | plugin | MIT | 306 | 2026-08-19 (repo) |
| [wait-what][ww] | No rule of its own, only the name of STE | The user types it | 0.4 KB | MIT | 359,287 (whole repo) | 2026-09-17 |

Notes:

- stop-slop also asks for no adverbs and a human subject in every sentence.
  That does not fit technical text, where a tool is often the correct subject.
- [humanizer][humanizer] (85,342 stars) has the same general aim. A text search
  for noun, possessive and inanimate-subject rules in its `SKILL.md` found none.
- nopus checks the chat answer only. It does not check files or commit messages.
- "None found" means that GitHub reports no licence. Do not copy that text.

## Evidence that they work

No source measures the pattern from the question.

- **SimpleEnglish** publishes the most data, and it is critical of itself. Its
  own [audit][audit] of version 2.0.0 compared the skill with an 8-line prompt.
  It says: "Skill wins only on its own linter. Micro wins on everything a reader
  sees." It also says "50+ rules dilute the 5 that matter."
- Its [later results][seres] report 95% fewer dashes, bold spans, headers and
  bullets with 2.0.1. That is formatting, not grammar. For 3.0.0, fidelity checks
  passed 81 of 96 times, and 77 of 96 times with no skill. The authors say that
  their runs "detect only large changes".
- **nopus** reports how often it asks for a rewrite: 9.9% of 5,337 answers at the
  default level. That is not proof of clearer text.
- **plain-technical-english** ships eval cases. I found no results in the repo.
- For the other candidates I found no measured result in the files that I read.

## The source rules

### Orwell

The six rules are in ["Politics and the English Language"][orwell]:

1. No worn metaphors.
2. No long word where a short one will do.
3. "If it is possible to cut a word out, always cut it out."
4. No passive where the active is possible.
5. No jargon if an everyday word exists.
6. "Break any of these rules sooner than say anything outright barbarous."

None of the six names noun stacks or possessives. The essay comes closer outside
the rules. It criticises "noun constructions" used "instead of gerunds" and
"phrases tacked together like the sections of a prefabricated hen-house".

**Inference:** rule 3 can make this problem worse. A possessive is a way to cut
words. "The last green's map" is shorter than "the map from the last green".

### ASD-STE100

The [official site][ste] refused my fetch tool (HTTP 403), so I did not read the
standard. A search result for its [downloads page][stedl] says that a free
official copy of Issue 9 (January 2025) is available on request. The
[danyuchn skill][dany] quotes a ban on reproduction without permission from ASD.

The rules below come from the skills, not from the standard:

| STE rule | Effect on the pattern |
|---|---|
| At most three nouns in a row | Direct, for noun stacks |
| One idea in each sentence, 20 or 25 words at most | Direct, for loose added phrases |
| Keep articles and "that" | Direct, for compressed grammar |
| Active voice, name the actor | Indirect. It does not stop "the job takes the rule" |
| One word, one meaning | Indirect |

I found no STE rule about possessives in the skills.

## Which Claude Code mechanism fits

| Mechanism | What the docs say | Fit |
|---|---|---|
| [Output style][os] | Sent "with every request". It does not change how normal subagents respond. | Best for chat in the main session |
| [CLAUDE.md][mem] | Sent as a user message after the system prompt. Survives `/compact`. "No guarantee of strict compliance". | Best for this repo, because [subagents load it too][sub] |
| [Skill][skills] | The body loads only when used, then stays in the conversation. | Good for a second pass on one document |
| [Hook][hooks] | Runs at a fixed event. A Stop hook can make Claude continue. | Good for a check, not for teaching a style |

- Explore, Plan and `web-fetch` subagents skip `CLAUDE.md`.
- Only one output style can be selected. A new one replaces "Concise" here.
- A custom style needs `keep-coding-instructions: true`. Without it, the full
  system prompt loses its software engineering section.
- The docs ask for less than 200 lines in each `CLAUDE.md`.

Anthropic also has [advice for Opus 5.6][opus]. If the writing is hard to follow,
remove "rules that tell the model to drop grammar for brevity". The page is for
API users.

## Recommendation

This section is **inference** from the facts above.

**Try first: a short rule block in the `CLAUDE.md` of this repo.** Subagents write
many docs, tickets and commits here, and an output style does not reach them. The
SimpleEnglish audit also favours a few rules over a long skill. A draft in my own
words:

```markdown
## Prose (docs, tickets, commits, PRs, replies)

- Write simple technical English. One idea in each sentence.
- At most one possessive in a sentence. Write "the map from the last green",
  not "the last green's map".
- Never use more than three nouns in a row. Use "of", "for" or "from".
- Give a thing only a verb that it can do. Write "the job uses the same rule as
  the guard", not "the job takes the guard's rule".
- Use full sentences with articles and "that". Clear is better than short.
- Use the terms from GLOSSARY.md. Do not make up new labels.
```

**Then, if you want a ready skill:** use `orwell-writing` as a second pass on one
document. For one unclear chat message, use `/wait-what`. It is already there.

**If chat is the larger problem:** test the SimpleEnglish output style instead of
"Concise".

**How to test it:** take 10 old commit subjects and 3 entries from
`docs/decisions.md`. Let Claude write them again with and without the block. Count
possessives and noun stacks. Check that no fact is lost. Let the maintainer pick
the clearer text without knowing the source.

**The gap that remains:**

- The possessive rule and the verb rule are new. Nobody has measured them.
- An instruction does not guarantee the result. A check in a commit hook could
  count possessives, but it would be text matching. The rules of this repo allow
  that only as a last resort.
- `docs/decisions.md` and the existing `CLAUDE.md` use the dense style. Claude may
  copy the style that it reads there.

## Not verified

- Which skill the maintainer means, and if my reading of the pattern is right.
- The text of ASD-STE100, and its current terms of use.
- The quotes from code.claude.com. A fetch tool extracted them. It read only part
  of the hooks, skills and subagents pages.
- The behaviour of every skill. I read files and ran nothing.

[tam]: https://github.com/tamdogood/builder-essential-skills/blob/80c04a321ff252ade938ff3ed616eec436ddfe44/skills/orwell-writing/SKILL.md
[baner]: https://github.com/baner29/agent_skills/blob/ffa7ac48099ae4512f02ca28b2ed8d5d34d5bd63/orwell/SKILL.md
[ddofer]: https://github.com/ddofer/DSkills/blob/07d1fb70e1d6571d00dd27e62ff33b840824f25c/skills/orwell/SKILL.md
[kris]: https://github.com/isotopp/kris-skill/blob/7c92d8e74df19fb556682fff5d4ad96ecd5dce8f/orwell/SKILL.md
[windowpane]: https://github.com/bflandev/windowpane/blob/HEAD/skills/orwell-prose/SKILL.md
[surendranb]: https://github.com/surendranb/writing-skills/blob/HEAD/skills/orwells-rules/SKILL.md
[raeffs-skill]: https://github.com/raeffs/skills/blob/37d12ce5f45dbe2ec903eb6d7ec4da5dbc321a3e/skills/orwell-writing/SKILL.md
[raeffs-os]: https://github.com/raeffs/skills/blob/37d12ce5f45dbe2ec903eb6d7ec4da5dbc321a3e/output-styles/orwell.md
[rfg]: https://github.com/rfgamaral/pi-config/blob/HEAD/skills/orwell-writing/SKILL.md
[pte]: https://github.com/radiator-engineering/plain-technical-english/blob/b1749aa322/skills/plain-technical-english/SKILL.md
[se]: https://github.com/AminBlg/SimpleEnglish/blob/1f90ffd6eb/skills/simple-english/SKILL.md
[audit]: https://github.com/AminBlg/SimpleEnglish/blob/1f90ffd6eb/evals/results/WHY-USELESS-2026-09-02.md
[seres]: https://github.com/AminBlg/SimpleEnglish/blob/1f90ffd6eb/evals/results/README.md
[dany]: https://github.com/danyuchn/asd-ste100-skill/blob/4d5da5a17d32d3b4581ca91d9ef96fbed2cff289/SKILL.md
[ste80]: https://github.com/Dodaios/ste80-humanizer/blob/cec946b5cd81ebe39f90b7a308c5f8d0e9419791/SKILL.md
[slop]: https://github.com/hardikpandya/stop-slop/blob/8da1f030185bdfe8471220585162991eaeb970e9/SKILL.md
[humanizer]: https://github.com/blader/humanizer/blob/0c6cec54e9/SKILL.md
[nopus]: https://github.com/Vistyy/nopus/blob/d486f32343/README.md
[ww]: https://github.com/mattpocock/skills/blob/d80fa0f4eb/skills/productivity/wait-what/SKILL.md
[paper]: https://arxiv.org/abs/2610.29162
[orwell]: https://www.orwellfoundation.com/the-orwell-foundation/orwell/essays-and-other-works/politics-and-the-english-language/
[ste]: https://www.asd-ste100.org/
[stedl]: https://www.asd-ste100.org/STE_downloads.html
[os]: https://code.claude.com/docs/en/output-styles
[mem]: https://code.claude.com/docs/en/memory
[sub]: https://code.claude.com/docs/en/sub-agents#what-loads-at-startup
[skills]: https://code.claude.com/docs/en/skills
[hooks]: https://code.claude.com/docs/en/hooks
[opus]: https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5-6#writing-style
