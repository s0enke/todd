# Rewrite case studies: Go↔Rust migrations, language choices, and whether rewrites pay off

Scope: case studies and arguments on language rewrites, with emphasis on Go↔Rust and small tools with one maintainer. Startup and JSON benchmarks and Go AST library equivalents are out of scope (other researchers cover them). Research date: 2026-11-05.

## 1. Go-to-Rust rewrites with published results (Discord, Turborepo, Dropbox, others)

### Takeaway
Every published Go→Rust migration I found started from a specific, measured pain: GC latency spikes in a hot-path cache (Discord), memory footprint at storage scale (Dropbox), or correctness and toolchain friction in software shipped to user machines (Turborepo). None of them rewrote a tool because Rust was "better" in general. The one large port with a full writeup (Turborepo, about 70k lines of Go) took about 15 months with a team and a dual-path harness.

### Cited Findings
**Discord Read States (published 2020-02-04, port finished May 2019)**
- The service was in the hot path ("called on every connect, message send, and message read"), held tens of millions of Read States per LRU cache, and handled hundreds of thousands of cache updates per second. It showed latency and CPU spikes about every 2 minutes because Go forces a GC at least every 2 minutes and the GC had to scan the whole LRU cache. Tuning GC percent had no effect. Shrinking the cache raised p99, because more lookups fell through to the database. — [Discord blog, Jesse Howarth](https://discord.com/blog/why-discord-is-switching-from-go-to-rust)
- The first Rust version, with only basic optimisation, matched the "hyper hand-tuned Go version" and had "no latency spikes". After optimisation (BTreeMap instead of HashMap, fewer copies, Tokio 0.2), it "beat Go on every single performance metric" (latency, CPU, memory). The cache was then grown to 8 million Read States. The post gives exact numbers only in graphs. — [Discord blog](https://discord.com/blog/why-discord-is-switching-from-go-to-rust)
- Costs: async Rust was not yet stable, so Discord "committed to running on nightly until async was fully supported on stable", and early async libraries needed a lot of boilerplate and gave obscure errors. Discord says it uses Rust "only where it makes sense" and does not recommend rewriting everything. — [Discord blog](https://discord.com/blog/why-discord-is-switching-from-go-to-rust)

**Turborepo (decision announced 2023-03-07, migration finished and announced 2024-02-12)**
- Why they left Go: Turborepo ships to user machines, so "up-front correctness" matters more than for rollback-able services. The team named three pain points. Go lets you set Unix permission bits on Windows, where they silently do nothing. CGO for native libraries like zstd "switches us from a pure Go toolchain to a much slower C toolchain", and that applies to the whole build. And in Go "more errors are caught at runtime where other languages might catch them at compilation." The team said Go "excels" at data-centre network services. The issue was a mismatch with their priorities. — [Vercel, "Why Turborepo is migrating from Go to Rust"](https://vercel.com/blog/turborepo-migration-go-rust)
- Merging with Turbopack, which was already written in Rust, was part of the context. — [Vercel 2023](https://vercel.com/blog/turborepo-migration-go-rust)
- They rejected a big-bang rewrite: "We're migrating incrementally, so it's not a complete rewrite overnight." Rust became the entry point and chose the Go or Rust implementation per command, and Go could call Rust through a `turborepo-ffi` crate. — [Vercel 2023](https://vercel.com/blog/turborepo-migration-go-rust)
- Result: "about 70k lines of Go to Rust in 15 months with minimal disruption to users." They ported pieces one at a time (file hashing, lockfile analysis, cache signature verification, then `prune`, then `run` hashing) and called them from Go in a "Rust-Go-Rust sandwich". The all-Rust path shipped behind `--experimental-rust-codepath`, and 1.11 went out after a 72-hour canary with no reported errors. — [Vercel, "Finishing Turborepo's migration from Go to Rust"](https://vercel.com/blog/finishing-turborepos-migration-from-go-to-rust)
- Test strategy: CI ran tasks through both code paths and compared hashes ("If they ever diverged, our CI would fail"). Integration tests ran against the Rust path until it "matched the Go version, log line for log line, output for output." — [Vercel 2024](https://vercel.com/blog/finishing-turborepos-migration-from-go-to-rust)
- Costs and lessons: they went through three serialisation formats (JSON, Protobuf, Cap'n Proto) to keep hashes identical across languages. Undocumented Go behaviours were hard to reproduce. Hash bugs appeared around `null` handling, change detection and `--filter`. "Refactoring during the port proved impractical." Their advice: improve code quality and tests *before* porting, and write specs for core behaviours (globbing, file watching, hashing). The post publishes no benchmark numbers for the gains. — [Vercel 2024](https://vercel.com/blog/finishing-turborepos-migration-from-go-to-rust)

**Dropbox Magic Pocket / Diskotech (around 2015–2016)**
- Dropbox chose Rust over Go, "the language the rest of the system was written in", for the next-generation storage software of its "Diskotech" project, which started in 2015. — [QCon SF 2016 talk abstract](https://qconsf.com/sf2016/node/24503.html)
- Wired (Cade Metz, 2016, as excerpted on mjtsai.com) reports that Magic Pocket was first built in Go, but Go's memory footprint was too high at that scale. Dropbox switched to Rust on the Diskotech machines partway through a two-and-a-half-year project. — [mjtsai.com excerpt of Wired, 2016-03-15](https://mjtsai.com/blog/2016/03/15/dropboxs-exodus-from-the-amazon-cloud-empire); this is secondhand, and I did not reach the original Wired article.

### Inferences
- The pattern across the Go→Rust cases: a hot-path service at huge scale with a GC pathology (Discord), memory pressure at petabyte scale (Dropbox), or a team that already had a large Rust codebase next door plus CGO and Windows correctness pain (Turborepo). A small CLI tool that shells out to other tools has none of these pains unless one is measured.
- Even Discord, the best-known "switch", rewrote one service and kept Go elsewhere.
- Turborepo's rate (about 70k lines in 15 months with a funded team) and its lessons (dual-path CI, specify behaviour first, don't refactor during the port) are the closest published template for an incremental Go→Rust port.

### Gaps
- I did not research 1Password, Cloudflare or Fly.io in this pass, for lack of time. Cloudflare's best-known Rust rewrite (Pingora) replaced NGINX, which is C, not Go, so it may not fit the Go→Rust framing. I verified no figures for these.
- I found no primary Dropbox engineering post giving the memory numbers for the Go→Rust switch.
- Turborepo published no before/after performance numbers for the finished migration.

## 2. Projects that chose Go over Rust, or stayed with Go, and why (TypeScript 7 / Corsa, esbuild)

### Takeaway
The TypeScript team chose Go for a *port*, not a rewrite. Its reasons: idiomatic Go resembles the existing code structure, and a GC removes the need to redesign memory management around cyclic, polymorphic AST graphs. TypeScript 7 (Go) went GA in July 2026 and reports about 7–10x faster type-checking. That outcome is a big gain from moving off JavaScript, not evidence about Go versus Rust.

### Cited Findings
- On 2025-03-05 the team (Ryan Cavanaugh, "Why Go?" discussion) said they are "undertaking this more as a _port_ that maintains the existing behavior and critical optimizations". They wrote that "Idiomatic Go strongly resembles the existing coding patterns of the TypeScript codebase", that "the downsides of a GC aren't particularly salient in our codebase", and that the code does heavy tree traversal "in both upward and downward walks involving polymorphic nodes". They argued languages requiring "fundamental rethinking of memory management" suit a ground-up rewrite better than a port. — [microsoft/typescript-go discussion #411](https://github.com/microsoft/typescript-go/discussions/411)
- Anders Hejlsberg in interviews: the port needed cyclic data structures and automatic GC, which "heavily rule[d] out Rust". He called Go the most native-first language with automatic GC, and said C# fit less well because TypeScript's codebase uses "very few classes". — [The New Stack](https://thenewstack.io/microsoft-typescript-devs-explain-why-they-chose-go-over-rust-c/); this is a secondary write-up of the interviews, and verbatim wording varies between outlets.
- Acknowledged downside: Go's in-process JS interop is weak, so the team planned a separate API. — [discussion #411](https://github.com/microsoft/typescript-go/discussions/411)
- Outcome: Microsoft announced TypeScript 7 GA on July 8, 2026. Type-checking VS Code's source took 36 s with TS 6 `tsc` and 5 s with TS 7 `tsgo`. TS 7 still has no stable programmatic API, which is expected in 7.1 or later, so tools like Volar still depend on TS 6. — [Visual Studio Magazine, 2026-07-08](https://visualstudiomagazine.com/articles/2026/07/08/typescript-7-arrives-to-rock-vs-code-with-go-powered-speed.aspx); [InfoQ, Aug 2026](https://infoq.com/news/2026/08/typescript-7-released/). The announcement-to-GA timeline was about 16 months, with work starting before March 2025.
- esbuild (Go): its FAQ credits Go for native code, being "designed from the core for parallelism", shared memory between threads, and compact memory layout. The FAQ does **not** discuss Rust. — [esbuild FAQ](https://esbuild.github.io/faq/)
- Turborepo first chose Go partly *because of* esbuild and Go's fast iteration, then left once its priorities shifted to correctness on user machines. — [Vercel 2023](https://vercel.com/blog/turborepo-migration-go-rust)

### Inferences
- The TypeScript reasoning ("a port should keep the structure; pick the target language whose idioms match the source") favours *staying* in Go for todd. Any Go→Rust move is a structural rewrite, because Go code relies on GC and shared mutable state in ways Rust's ownership model does not allow, which forces redesign.
- What made TypeScript 7 pay off was leaving an interpreted/JIT runtime for native code. todd is already native Go, so that class of gain is not available to it.

### Gaps
- I could not find a primary source for the often-repeated story that Evan Wallace first prototyped esbuild in Rust and then switched to Go. It appears only in forum comments ([redlib mirror of r/javascript](https://redlib.hackliberty.org/r/javascript/comments/1l0lzxp/askjs_why_js_tools_are_rewritten_in_rust_and_not)), so treat it as unverified.
- I did not get verbatim Hejlsberg quotes from the original video (Michigan TypeScript meetup); only secondary write-ups.

## 3. Other ports to Rust and their lessons (fish, uutils/Ubuntu, Ladybird; Biome/Ruff)

### Takeaway
Even successful ports overran badly (fish: estimated about half a year, took about two years). Replacing mature tools surfaced regressions in production (uutils on Ubuntu 25.10 broke unattended upgrades). The ports that went fastest had a large, language-neutral test oracle (fish's scripted end-to-end tests, Ladybird's test262 plus byte-identical AST and bytecode).

### Cited Findings
**fish shell, C++→Rust (blog 2024-12-28; first PR Jan 2023; 4.0 beta 2024-12-17)**
- Motivation: C++ tooling and portability pain, unsafe and verbose ergonomics, a small contributor pool, and the goal of safe multithreading ("Send and Sync will be the key to unlocking fully multithreaded execution"). Also enjoyment: "Nobody is being paid to work on fish, so we need it to be fun." — [fish blog, "Fish 4.0: The Fish Of Theseus"](https://fishshell.com/blog/rustport/)
- Scale and time: 57k lines of C++ became 75k lines of Rust, across 2,604 commits and 200+ authors, with about 7 core porters. The estimate was "handwaving, half a year", and it took nearly two years. The "second 90%" was testing. — [fish blog](https://fishshell.com/blog/rustport/)
- Method: an incremental port that kept fish working at every step, with C++/Rust bindings via autocxx (which they had to fork). They deliberately kept the C++ structure so mistranslations were easy to spot. The test suite is mostly end-to-end (littlecheck scripts, pexpect), so it stayed usable throughout. — [fish blog](https://fishshell.com/blog/rustport/)
- Costs: performance dipped during the port, and the memory floor ended slightly higher. Bugs came from missed subtleties, often crashes on `unwrap()` or asserts. LTO made builds slow, CMake could not be removed, and Cygwin support was lost. — [fish blog](https://fishshell.com/blog/rustport/)

**uutils coreutils in Ubuntu 25.10 and 26.04**
- About two weeks after the 25.10 release (reported 2025-10-23), a bug in uutils `date` broke unattended upgrades. uutils accepted a flag in its argument parser but had no logic behind it, so it always printed the current date. Unattended-upgrades failed silently, and affected systems had to be updated by hand, because automatic updates could not fetch the fix (fixed in rust-coreutils 0.2.2-0ubuntu2.1). — [Phoronix](https://www.phoronix.com/news/Ubuntu-25.10-Broken-Upgrade); [OSTechNix](https://ostechnix.com/rust-coreutils-update-bug-fix-ubuntu-25-10/)
- Some utilities (for example `cksum`) were initially slower than GNU and were later patched. `base64` was optimised to beat GNU. — [It's FOSS](https://itsfoss.com/news/ubuntu-uutils-performance-issues/)
- Ubuntu 26.04 LTS (April 2026) kept GNU `cp`, `mv` and `rm` because eight TOCTOU issues were still open as of 2026-04-22, and Canonical targeted 26.10 for 100% rust-coreutils. — [LWN](https://lwn.net/Articles/1069481/); [Fooqux relay of Canonical's update](https://fooqux.com/article/4573). Later reporting says those issues were fixed upstream and 26.10 ships the full Rust coreutils. — [Linux Magazine](https://www.linux-magazine.com/index.php/Online/News/Ubuntu-Stonking-Stingray-Gets-Even-Rustier). sudo-rs is the default sudo, with sudo.ws kept as a fallback, and Phoronix covered multiple sudo-rs vulnerabilities in 25.10. — [Phoronix 2025 highlights](https://phoronix.com/news/Ubuntu-2025-Highlights)

**Ladybird LibJS, C++→Rust with AI (2026-02-23)** (see also section 5)
- Ladybird rejected Rust in 2024 because "it's not great at C++ style OOP". It reversed in 2026 because "Rust has the ecosystem and the safety guarantees we need." The Rust port is "not becoming the main focus of the project"; C++ remains primary. — [Ladybird blog, Andreas Kling](https://ladybird.org/posts/adopting-rust/)

### Inferences
- The uutils `date` bug is the clearest example of Spolsky's point (section 4): a reimplementation passes its own tests yet misses a behaviour that a downstream consumer relied on, and the failure was silent.
- fish shows that a language-neutral end-to-end suite is what makes an incremental port verifiable. A suite written in, and tied to, the source language does not carry over.

### Gaps
- I did not research Biome versus Prettier/Rome or Ruff versus flake8/black in this pass. These are greenfield Rust reimplementations of *other people's* Python/JS tools, not ports of their own code, so they say little about rewriting your own working tool.
- I found no primary Canonical post giving the final 26.10 state of `cp`, `mv` and `rm`, only secondary reports.

## 4. General evidence on rewrites (Spolsky, strangler fig, good versus bad reasons)

### Takeaway
The classic argument (Spolsky, 2000) is that a from-scratch rewrite throws away field-tested bug fixes and freezes the product. The practitioner consensus in every case above is an incremental, test-gated port driven by one measured pain. I found no rigorous dataset on rewrite duration or failure rates.

### Cited Findings
- Spolsky (2000-04-06) called rewriting from scratch "the single worst strategic mistake that any software company can make". His example was Netscape: "There never was a version 5.0", and 4.0 was "almost three years" old by the 6.0 beta. The messy parts of old code are often "bug fixes", and "Even fairly major architectural changes can be done without throwing away the code." — [Joel on Software](https://www.joelonsoftware.com/2000/04/06/things-you-should-never-do-part-i/)
- The "good reasons" in the cases above were all specific and measured: GC spikes every 2 minutes that tuning could not fix ([Discord](https://discord.com/blog/why-discord-is-switching-from-go-to-rust)); a memory footprint too high at Dropbox scale ([Wired via mjtsai](https://mjtsai.com/blog/2016/03/15/dropboxs-exodus-from-the-amazon-cloud-empire)); a JS runtime too slow for the compiler ([TS discussion #411](https://github.com/microsoft/typescript-go/discussions/411)); and CGO toolchain and Windows correctness issues plus a large Rust sibling codebase ([Turborepo](https://vercel.com/blog/turborepo-migration-go-rust)). fish was the one case that openly gave contributor motivation ("needs to be fun") as a primary reason, and it paid in time (2 years instead of 6 months). — [fish blog](https://fishshell.com/blog/rustport/)
- Incremental, strangler-style mechanics were used everywhere: Turborepo's Rust entry point choosing Go or Rust per command, plus FFI ([Vercel 2023](https://vercel.com/blog/turborepo-migration-go-rust)); fish's component-by-component bridging with autocxx ([fish](https://fishshell.com/blog/rustport/)); and Ladybird's coexisting pipelines with "well-defined interop boundaries" ([Ladybird](https://ladybird.org/posts/adopting-rust/)).
- Recurring lessons: keep the old structure during the port (fish, TypeScript, Ladybird), postpone refactoring (Turborepo: refactoring during the port was "impractical"; Ladybird: the result "isn't idiomatic Rust", with cleanup deferred), and expect the schedule to slip (fish). — sources above.

### Inferences
- A useful test for a "good reason": can you name the metric that will move, and have you shown that tuning or a local fix in the current language cannot move it? Discord passes (GC tuning failed). "Rust is safer or faster in general" does not.
- The incremental pattern's hidden cost is the FFI or bridge layer. For a 6k-line tool, building a Go↔Rust bridge may cost as much as porting outright, which reduces the strangler advantage and makes the oracle (black-box tests) more important.

### Gaps
- I found no credible quantitative data on how often rewrites fail or how long they take relative to estimates. Widely quoted failure percentages usually trace to unsourced blog posts, so I did not include any.
- I did not fetch Martin Fowler's strangler-fig article in this pass, so I cite no wording from it.

## 5. AI-assisted language ports (2024–2026) and the role of existing test suites

### Takeaway
By 2026, agent-driven ports of small-to-medium codebases are routine and fast *when a language-neutral oracle exists*: Ladybird ported about 25k lines in about 2 weeks with byte-identical output, and MiniJinja was ported to Go in about 10 agent hours for about $60. Academic C→Rust results (2024–25) were much weaker without such oracles (47% success at best). Tests written in the old language help only if their inputs and expected outputs can be reused as data, or if they drive the binary from outside.

### Cited Findings
- **Ladybird LibJS (2026-02-23):** Claude Code and Codex translated the lexer, parser, AST and bytecode generator, about 25,000 lines of Rust, in about two weeks, against an estimate of "several months" by hand. The work was "human-directed, not autonomous code generation", through "hundreds of small prompts", followed by adversarial review using different models. Verification: 52,898 test262 tests and 12,461 regression tests with zero regressions, byte-identical AST and bytecode versus C++, and side-by-side browsing with both pipelines running. Caveat: the result "isn't idiomatic Rust" by design. — [Ladybird blog](https://ladybird.org/posts/adopting-rust/)
- **MiniJinja Rust→Go (Armin Ronacher, 2026-01-14):** about 10 h of agent time (3 h supervised, 7 h unattended), about 45 min of human prompting (34 prompts), about $60 of API cost and 2.2M tokens, using Pi with Claude Opus 4.5 and GPT-5.2 Codex. The agent built Go tooling that parsed the *Rust* insta snapshot inputs and compared output against the `.snap` files, porting lexer → parser → runtime. Problems: it gave up on "must fail" error-message tests (resolved by fuzzy matching), and it tried to regress HTML-escaping and iterator semantics until steered back. Ronacher: "A good test suite might actually be worth more than the code"; without shared tests, "divergence is inevitable." — [lucumr.pocoo.org](https://lucumr.pocoo.org/2026/1/14/minijinja-go-port/)
- **Quamina Go→Rust (quamina-rs, Rishi Baldawa, early 2026):** a Claude-based port of Tim Bray's Go pattern-matching library, discussed by Bray in "Quamina + Claude, Case 2" (2026-02-14). — [tbray.org](https://www.tbray.org/ongoing/When/202x/2026/02/14/). A secondary summary says Bray's takeaway was that agents need guardrails and continual intent-setting. — [letsdatascience](https://letsdatascience.com/news/rishi-ports-quamina-to-rust-with-claude-agents-97ff4f7e) (I could not read the full Bray post).
- **Academic C→Rust (FLOURINE; Eniser, Kroening et al.; v1 2024-05, v3 2025-04):** across five LLMs (GPT-4, Claude 3, Claude 2.1, Gemini Pro, Mixtral), "the most successful LLM can translate 47% of our benchmarks", with I/O equivalence checked by differential fuzzing rather than existing tests. — [arXiv 2405.11514](https://arxiv.org/abs/2405.11514)
- **DARPA TRACTOR:** a program to automate legacy C→Rust translation, with LLM-based approaches and public competitions. — [DARPA program page](https://www.darpa.mil/program/translating-all-c-to-rust). Intel's performer blog says no universal deterministic C→safe-Rust tool exists, so it uses LLMs for the core step and generates C-compatible wrappers to test hybrid artifacts. — [Intel](https://www.intel.com/content/www/us/en/security/security-practices/blogs/ideas-for-tractor.html)

### Inferences
- The successful AI ports had **language-neutral oracles**: test262 is JS source plus expected results, MiniJinja's snapshots are template-in and text-out files, and Ladybird compared byte-identical intermediate artefacts. That is what let the agent loop run unattended.
- For todd: the plumbing tests call `check.Check` in-process and are tied to Go test tooling, so they are Go-API tests, not black-box specs, and would have to be rewritten rather than reused. The e2e tests drive the todd *binary*, so in principle they could stay in Go and run against a Rust binary, as Turborepo's integration tests ran against both paths. That would give a partial oracle. The guard itself (failing test first, mutation testing) would also have to support Rust for the port to run under todd's own discipline. I have not verified whether todd supports Rust targets today.
- The MiniJinja failure modes (the agent dropping hard tests and regressing subtle semantics) map onto exactly what todd guards against. A port run under a weaker guard would risk them.

### Gaps
- I found no published TRACTOR results (competition scores or performer outcomes) as of this pass.
- I found no rigorous study of agent-ported Go→Rust code quality (idiom, `unsafe` use, maintainability). The evidence is practitioner reports.

## 6. What a rewrite would realistically cost for a 6k-line, one-maintainer tool, and when it would be worth it

### Takeaway
On the 2026 evidence, the *mechanical* translation of about 6k production lines is likely days of agent time, not months. The real cost is the 8.4k lines of Go-bound tests, the loss of the self-guard during the port, Go-specific tooling the tool depends on, and the long tail of subtle behaviour (fish's "second 90%", uutils' silent `date` bug). It pays off only for a specific, measured pain that Go cannot fix.

### Cited Findings
- Throughput reference points: Turborepo, about 70k lines in 15 months, a team, manual, 2023–24 ([Vercel](https://vercel.com/blog/finishing-turborepos-migration-from-go-to-rust)); fish, 57k lines in about 2 years, about 7 core volunteers, manual ([fish](https://fishshell.com/blog/rustport/)); Ladybird, about 25k lines in about 2 weeks, one lead plus agents, with a huge neutral test oracle ([Ladybird](https://ladybird.org/posts/adopting-rust/)); MiniJinja, about 10 agent hours and about $60, reusing snapshot files ([Ronacher](https://lucumr.pocoo.org/2026/1/14/minijinja-go-port/)).
- Ports that kept structure and postponed idiom ended with non-idiomatic code needing later cleanup (Ladybird), or found refactoring mid-port impractical (Turborepo). — [Ladybird](https://ladybird.org/posts/adopting-rust/); [Vercel 2024](https://vercel.com/blog/finishing-turborepos-migration-from-go-to-rust)
- Rewrite risk is concentrated in undocumented behaviours: Turborepo found undocumented Go behaviours hard to reproduce and recommended writing specs first ([Vercel 2024](https://vercel.com/blog/finishing-turborepos-migration-from-go-to-rust)); uutils shipped a parsed-but-unimplemented flag that broke unattended upgrades silently ([Phoronix](https://www.phoronix.com/news/Ubuntu-25.10-Broken-Upgrade)).
- The TypeScript team's rule: if you want a faithful port, choose a target language whose idioms match the source. Ownership-based memory management suits a ground-up rewrite, not a port. — [discussion #411](https://github.com/microsoft/typescript-go/discussions/411)

### Inferences
- **Likely cost components for todd** (my estimates, not sourced figures):
  - (a) translating about 5.9k production lines with agents: days.
  - (b) rebuilding about 8.4k test lines in Rust idioms, or keeping the e2e tests in Go as a black-box harness against the new binary: likely the larger share of the work.
  - (c) a period where todd cannot guard its own port unless it already guards Rust.
  - (d) replacing any Go-ecosystem dependencies the tool uses natively (parsing Go source, driving `go test`). Other researchers cover these.
  - (e) the long tail of behaviour differences found only in use.
- **Conditions that would make it worth it**, from the case studies:
  - a measured, user-visible pain that Go tuning cannot fix (the Discord bar);
  - a strategic need for Rust's type-level guarantees in software shipped to user machines, combined with real bugs of that class, not hypothetical ones (the Turborepo bar);
  - todd's main users or targets moving to Rust tooling so that Rust-native integration becomes core;
  - or, as in fish, maintainer motivation. That reason is legitimate but costs schedule.
- **Conditions that argue against it:** no measured pain; tests that are Go-API-bound rather than black-box; and the TypeScript argument that a port should keep idioms. Turborepo's lesson applies directly: "Improve code quality and testing before porting, not during." If a port is ever considered, the cheapest first step is to grow the black-box e2e suite into a language-neutral spec, which pays off even if no port happens.

### Gaps
- I found no case study of a *single-maintainer* Go→Rust port of a tool at the 5–10k-line scale with published effort numbers. The closest are MiniJinja (Rust→Go, one person plus agents) and quamina-rs (Go→Rust, one person plus agents), and the latter's details were not accessible.
- I have not verified whether todd's guard supports Rust projects, which decides whether a port could run under todd's own TDD discipline.
