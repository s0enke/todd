# Spec-language tools for a reference model of the rules: Quint, TLA+ (TLC, Apalache), Alloy 6

**Summary (state of 2026-12-24):**

1. All four tools can emit stories from a spec, but only TLC and Alloy can emit *every* behaviour up to a bound; Quint samples at random or finds one witness per named goal.
2. Quint: `quint run --mbt --n-traces N --out-itf …` writes random traces as ITF JSON, with the action name and the picked inputs in each state.
3. TLC: `-dump dot …` writes the whole state graph and `-simulate file=…,num=N` writes random traces as TLA+ modules; `-dumpTrace json` covers violations only.
4. Apalache: `check --max-error=N --view=V` enumerates up to N different counterexamples and `simulate --max-run=N` samples runs; it writes ITF JSON and TLA+.
5. Alloy 6: `exec --repeat 0 --type json|xml` (CLI since 6.2.0) writes all instances it finds within the scope; an instance is an infinite trace with a loop.
6. No maintained Go replay library exists for any of them: Quint's official one is Rust only, the three Go ports are weeks old, and `itf-go` is at v0.0.1 from 2023.
7. Ownership moved in 2026: Quint left Informal Systems for a new company (Quint Co) with a paid layer on top; Apalache moved to the TLA+ Foundation.
8. Footprint: Quint needs Node, plus JDK 21 for `quint verify`; TLC is a 4.5 MB jar on Java 11; Apalache's image is 372 MB; Alloy is a 21 MB jar on Java 17.
9. Agents: only Quint ships an agent skill and a Claude Code plugin; for TLA+, 2026 benchmarks show that a spec that passes TLC is often still wrong (69 % pass, 41 % correct).
10. Limits: a December 2026 study found 4 wrong-verdict defects in TLC and 17 in Apalache; a team that dropped trace checking kept test generation from a model.

This note reports the delta to `reports/Formal verification for todd.md` and
`research/formal-verification-for-the-core.md`. Those cover the from-scratch
oracle, the SCR table checks, Cedar, etcd-io/raft and the MongoDB 2020 paper;
this note does not repeat them. It surfaces facts and decides nothing.

Every claim is marked **[from source]** (I read the page or file named in the
link) or **[inferred]** (my conclusion from sources, not stated by them). All
checks were read-only; no tool was installed or run.

| Tool | Emits stories | Trace format | Go replay | Runtime and image | Maintenance |
| --- | --- | --- | --- | --- | --- |
| **Quint** | Random simulation (`quint run`), one witness per `observation`, counterexamples from `quint verify`. No command for all behaviours | ITF JSON (`.itf.json`), with `mbt::actionTaken` and `mbt::nondetPicks` under `--mbt` | Official library is Rust only. Go: 3 community ports (created October to December 2026) and `itf-go` v0.0.1 (2023) | Node >= 18; JDK >= 21 for `quint verify`. No Docker image found | Quint Co (spun out of Informal Systems in 2026). Apache-2.0. v0.35.1 on 2026-12-23, about one release a month, still 0.x, 284 open issues |
| **TLA+ / TLC** | All reachable states and the state graph (`-dump`), random traces (`-simulate`), counterexamples (`-dumpTrace`) | TLA+ modules, DOT graph, JSON or CBOR for a violation | None found. Practice: an own parser of TLC's output (MongoDB wrote one in Go) | Java 11+, one jar of 4.5 MB. No official image found | TLA+ Foundation (Linux Foundation). MIT. Rolling "1.8.0" build per commit; last versioned release v1.7.4 (2024-08), 270 open issues |
| **TLA+ / Apalache** | Up to N counterexamples that differ in a view (`--max-error`, `--view`), random symbolic runs (`simulate`) | ITF JSON and TLA+ (`counterexampleN.tla`) | The same ITF readers as Quint | JDK 21+. Official image `ghcr.io/apalache-mc/apalache`, 372 MB compressed, amd64 only | TLA+ Foundation since Informal Systems' funding ended in 2024. Apache-2.0. v0.63.0 on 2026-11-10, 262 open issues |
| **Alloy 6** | All instances within the scope (`exec --repeat 0`), modulo symmetry breaking | JSON, XML, text or a Markdown table per instance, plus `receipt.json` | None found | Java 17+, one jar of 21 MB. No Docker image found | Alloy Board (MIT, ONERA, INESC TEC and others). Last release v6.2.0 (2025-01-09), 5 commits since June 2025, 61 open issues |

## 1. Story generation

### Quint

- **Random simulation is the documented way to get test traces.** The
  model-based-testing page gives
  `quint run bank.qnt --mbt --n-traces=10000 --out-itf=traces/out.itf.json`
  and says it creates `traces/out0.itf.json` to `traces/out9999.itf.json`.
  [from source: [model-based testing](https://quint.sh/docs/model-based-testing)]
- **Flags and defaults of `quint run`:** `--max-samples` (default 10000),
  `--n-traces` (default 1, "only affects output to out-itf"), `--max-steps`
  (default 20), `--seed`, `--out-itf out_{seq}.itf.json`, `--mbt`
  ("(experimental)"), `--backend typescript|rust`. For more than 10,000
  traces, `--max-samples` must be raised too. With no violation the simulator
  keeps the N longest traces.
  [from source: [CLI manual](https://quint.sh/docs/quint), [model-based testing](https://quint.sh/docs/model-based-testing)]
- **`--mbt` adds two variables to every state:** `mbt::actionTaken` (the
  action that led to the state) and `mbt::nondetPicks` (a record of every
  `nondet` value picked). A published trace starts with
  `mbt::actionTaken: "init"` and `mbt::nondetPicks: { b: None, block: None, slot: None, v: None }`.
  [from source: [CLI manual](https://quint.sh/docs/quint), [trace in the Alpenglow post](https://github.com/quint-co/quint/blob/main/docs/content/posts/assets/alpenglow_violation_mbt.mdx)]
- **Directed generation exists since v0.34.0 (2026-11-22).** A spec can
  declare `observation` definitions. `quint run --observation O` stops at the
  first trace that reaches `O` and exits with 1 if none does.
  `quint verify --search-observations` searches for each observation with one
  more model checker run each. This gives one witness per goal, not all
  behaviours.
  [from source: [CHANGELOG](https://github.com/quint-co/quint/blob/main/CHANGELOG.md), [CLI manual](https://quint.sh/docs/quint)]
- **Fixed replays:** `quint test spec_test.qnt --match '^retryTest$' --out-itf …`
  exports a named `run` as ITF. `quint test` does not write the two `mbt::`
  variables, so the spec must record the action in a variable of its own.
  [from source: [skill guideline on trace generation](https://github.com/quint-co/quint/blob/main/skills/quint/guidelines/model-based-testing/trace-generation.md), [quint-connect-go README](https://github.com/senna-lang/quint-connect-go)]
- **No exhaustive emission.** The team's own guideline says "Count the traces
  Quint wrote. The simulator can stop early." and "Random samples cannot
  establish exhaustive coverage." The CLI manual lists no command that writes
  all behaviours.
  [from source: [skill guideline](https://github.com/quint-co/quint/blob/main/skills/quint/guidelines/model-based-testing/trace-generation.md); the absence is inferred from the [CLI manual](https://quint.sh/docs/quint)]
- **A route to all behaviours goes through TLC:** `quint compile --target tlaplus`
  exists (choices `tlaplus`, `json`), and TLC's `-dump` could then write the
  state graph. No Quint document describes this route for test generation.
  [inferred from the [CLI manual](https://quint.sh/docs/quint)]
- **Model checkers behind `quint verify`:** Apalache (default, bounded by
  `--max-steps`, default 10), TLC (`--backend tlc`) and, since v0.35.0
  (2026-11-27), Veil (`--backend veil`, an explicit-state checker built on
  Lean that Quint downloads and builds on first use). Since v0.35.1
  `quint verify --backend veil --mbt` writes the `mbt::` variables into a
  counterexample and into an execution that reaches an `--observation`.
  [from source: [CHANGELOG](https://github.com/quint-co/quint/blob/main/CHANGELOG.md), [CLI manual](https://quint.sh/docs/quint)]
- **Sources disagree on the default backend of `quint run`.** The CLI manual
  prints `[default: "typescript"]`; the evaluator's README says the Rust
  evaluator "is the default backend of `quint run`, `quint test` and
  `quint repl`". The manual also opens with "WARNING: This is a preliminary
  manual". I could not settle this without running the tool.
  [from source: [CLI manual](https://quint.sh/docs/quint), [evaluator README](https://github.com/quint-co/quint/blob/main/evaluator/README.md)]

**ITF, the format** (Quint and Apalache share it). A JSON object with `vars`,
`states` and optional `#meta`, `params`, `loop`. Each state has one key per
variable. Integers outside the safe range are `{"#bigint":"123"}`, sets
`{"#set":[…]}`, maps `{"#map":[[k,v],…]}`, tuples `{"#tup":[…]}`, records are
JSON objects, variants are `{"tag":…,"value":…}`. The example in the ADR,
shortened to two states:

```json
{
  "#meta": { "source": "MC_MissionariesAndCannibalsTyped.tla" },
  "vars": [ "bank_of_boat", "who_is_on_bank" ],
  "states": [
    { "#meta": { "index": 0 },
      "bank_of_boat": "E",
      "who_is_on_bank": { "#map": [
        [ "E", { "#set": [ "c1_OF_PERSON", "c2_OF_PERSON", "m1_OF_PERSON", "m2_OF_PERSON" ] } ],
        [ "W", { "#set": [] } ] ] } },
    { "#meta": { "index": 1 },
      "bank_of_boat": "W",
      "who_is_on_bank": { "#map": [
        [ "E", { "#set": [ "c1_OF_PERSON", "m1_OF_PERSON" ] } ],
        [ "W", { "#set": [ "c2_OF_PERSON", "m2_OF_PERSON" ] } ] ] } }
  ]
}
```

[from source: [ADR-015, Informal Trace Format](https://apalache-mc.org/docs/adr/015adr-trace.html)]

### TLA+ with TLC

- **Whole state graph:** `-dump file` writes "a list of all reachable states,
  described by TLA+ formulas". `-dump dot,colorize,actionlabels file.dot`
  writes the state graph in DOT with the action name on each edge. The bound
  is the model itself (constants and constraints in the `.cfg`). This is the
  only option of the four tools that hands over every behaviour in one file.
  [from source: [current-tools.md](https://github.com/tlaplus/tlaplus/blob/master/general/docs/current-tools.md)]
- **Random traces:** `-simulate file=trace.txt,num=100,stats=full`, with
  `-depth num` (default 100) and `-seed`. With `-workers N` TLC generates
  N × num behaviours. `-generate` takes the same arguments and switches on a
  probabilistic mode; it is in the source but not in the tools document.
  [from source: [current-tools.md](https://github.com/tlaplus/tlaplus/blob/master/general/docs/current-tools.md), [TLC.java](https://github.com/tlaplus/tlaplus/blob/master/tlatools/org.lamport.tlatools/src/tlc2/TLC.java)]
- **Format of a simulated trace:** one file per trace, named
  `<file>_<worker>_<count>`, "in the format of TLA module, so that it can be
  read by TLC again". The writer prints this frame:

  ```
  ---------------- MODULE trace.txt_0_0 -----------------
  \* <location of the action in the spec>
  STATE_1 == 
  <state as a TLA+ formula>

  =================================================
  ```

  [from source: [SimulationWorker.java](https://github.com/tlaplus/tlaplus/blob/master/tlatools/org.lamport.tlatools/src/tlc2/tool/SimulationWorker.java). The frame is copied from the print statements; I did not obtain a file from a real run, so the form of the state lines (`/\ x = 0`) is inferred.]
- **Counterexamples only:** `-dumpTrace format file` with the formats `json`,
  `tlc`, `tla`, `tlcplain`, `tlcTESpec`, `tlcaction`, `dot` and `cbor`, "in
  case of a property violation". All but `json` and `tlc` need the
  CommunityModules. To get a witness instead of a violation, check the negated
  property.
  [from source: [current-tools.md](https://github.com/tlaplus/tlaplus/blob/master/general/docs/current-tools.md); the negation trick is inferred]
- **JSON layout of `-dumpTrace json`:** an object with `counterexample` and
  `vars`; `counterexample.state` is a list of pairs of a level and a record of
  variables, `counterexample.action` a list of transitions. Sets become JSON
  arrays, so a reader cannot tell a set from a sequence.
  [inferred from [_JsonTrace.tla](https://github.com/tlaplus/tlaplus/blob/master/tlatools/org.lamport.tlatools/src/tla2sany/StandardModules/_JsonTrace.tla); no sample file obtained]
- **Replay on the spec side:** `-loadTrace json|tlc file` loads a dumped trace
  "to use as a constraint". It "is not supported in simulation mode".
  [from source: [TLC.java](https://github.com/tlaplus/tlaplus/blob/master/tlatools/org.lamport.tlatools/src/tlc2/TLC.java)]

### TLA+ with Apalache

- **Enumeration of counterexamples:**
  `apalache-mc check --inv=Inv --max-error=50 --view=View1 Spec.tla`. The
  search goes on after a violation and reports up to N counterexamples that
  differ in the value of the view. The docs say "We are using this technique
  in model-based testing". Files are `counterexample1.tla`, `counterexample2.tla`
  and so on.
  [from source: [enumeration of counterexamples](https://apalache-mc.org/docs/apalache/principles/enumeration.html)]
- **Random symbolic runs:** `apalache-mc simulate --max-run=NUM spec.tla`
  (default 100) with `--output-traces` ("save an example trace for each
  symbolic run", default false). `check` is bounded by `--length`.
  [from source: [running the tool](https://apalache-mc.org/docs/apalache/running.html)]
- **Formats:** TLA+ and ITF JSON. Output goes to
  `./_apalache-out/<spec>/<timestamp>_<id>/`. I did not confirm the exact
  names of the ITF files from the docs.
  [from source: [running the tool](https://apalache-mc.org/docs/apalache/running.html), [ADR-015](https://apalache-mc.org/docs/adr/015adr-trace.html)]
- **A JSON-RPC server** exists; since 0.62.1 its `loadSpec` method also loads
  Quint's JSON. I did not read what else the server offers.
  [from source: [CHANGES.md](https://github.com/apalache-mc/apalache/blob/main/CHANGES.md)]

### Alloy 6

- **CLI since 6.2.0 (2025-01-09):** "Addition of a command-line interface
  (documentation with `java -jar alloy.jar help`)".
  [from source: [release v6.2.0](https://github.com/AlloyTools/org.alloytools.alloy/releases/tag/v6.2.0)]
- **Command:** `java -jar org.alloytools.alloy.dist.jar exec --command <name, glob or index> --type json --repeat 0 --output <dir> --force model.als`.
  `--type` is one of `none, text, table, json, xml` (default `table`).
  `--repeat`: "Find multiple solutions, up to this number. Use 0 for as many
  as can be found. The default is 1". Each solution is one file
  `<command>-solution-<index>.<ext>`; the directory also gets a `receipt.json`.
  [from source: [CLI.java](https://github.com/AlloyTools/org.alloytools.alloy/blob/master/org.alloytools.alloy.cli/src/main/java/org/alloytools/alloy/cli/CLI.java). The long option names are the method names of the options interface; I did not see the `help` output, so the exact spelling is inferred.]
- **Format:** the JSON is a solution with `instances` (one per state of the
  trace: `state` index, `values` as sig → field → list of tuples, `skolems`),
  `loopstate`, `sigs`, `duration`. The XML is
  `<alloy builddate=…><instance bitwidth=… maxseq=… mintrace=… maxtrace=… command=… filename=… tracelength=… looplength=…>`
  with `<sig label=… ID=…><atom label=…/></sig>` and
  `<field label=… ID=… parentID=…><tuple><atom label=…/><atom label=…/></tuple></field>`.
  [from source: [SolutionDTO.java and InstanceDTO.java](https://github.com/AlloyTools/org.alloytools.alloy/tree/master/org.alloytools.api/src/main/java/org/alloytools/alloy/dto), [A4SolutionWriter.java](https://github.com/AlloyTools/org.alloytools.alloy/blob/master/org.alloytools.alloy.core/src/main/java/edu/mit/csail/sdg/translator/A4SolutionWriter.java). Shapes are read from the writer code; no sample file obtained.]
- **What an instance is:** "Instances are now traces, that is infinite
  sequences of states", shown as a finite prefix with a loop back. A finite
  story therefore ends in a stuttering loop.
  [from source: [Alloy 6](https://alloytools.org/alloy6.html), [Practical Alloy](https://practicalalloy.github.io/chapters/behavioral-modeling/index.html)]
- **Enumeration is modulo symmetry:** "Symmetry breaking removes instances
  that are symmetric to other instances." Which kind of "next" the CLI asks
  for on a temporal model (new trace, new configuration, new initial state) I
  could not confirm; the GUI has four such buttons.
  [from source: [CLI.java](https://github.com/AlloyTools/org.alloytools.alloy/blob/master/org.alloytools.alloy.cli/src/main/java/org/alloytools/alloy/cli/CLI.java), [Practical Alloy](https://practicalalloy.github.io/chapters/behavioral-modeling/index.html)]
- **A defect in the CLI as of the current master:** `exec` sets the symmetry
  option from the depth option (`opt.symmetry = options.depth(opt.symmetry);`),
  so the symmetry flag has no effect.
  [from source: [CLI.java](https://github.com/AlloyTools/org.alloytools.alloy/blob/master/org.alloytools.alloy.cli/src/main/java/org/alloytools/alloy/cli/CLI.java)]

## 2. Replay against an implementation

### Quint and ITF

- **The official library is Rust only.** "We maintain only the official Rust
  library." Quint Connect: created 2025-12-02, latest release v0.1.1
  (2025-12-19), last push 2026-11-25, 138 stars, 1 open issue, Apache-2.0.
  The hand-rolled recipe on the MBT page is marked deprecated in its favour.
  [from source: [other languages](https://quint.sh/docs/model-based-testing/other-languages), [quint-connect](https://github.com/quint-co/quint-connect), GitHub API on 2026-12-24]
- **Go ports listed by the Quint team** (GitHub API on 2026-12-24):

  | Library | Created | Releases | Notes |
  | --- | --- | --- | --- |
  | [senna-lang/quint-connect-go](https://github.com/senna-lang/quint-connect-go) | 2026-12-03 | tags up to v0.2.0, last push 2026-12-14 | Standard library only, Go 1.26, runs `quint run --mbt` from `go test`, has an offline mode on stored traces, pins Quint 0.34.0. 3 stars, 1 open issue, Apache-2.0 |
  | [sa-ha/quint-mbt-go](https://github.com/sa-ha/quint-mbt-go) | 2026-11-22 | none | "dependency-free Go driver", 0 stars |
  | [chucklehead-dev/gotogether](https://github.com/chucklehead-dev/gotogether) | 2026-10-22 | none ("Not released yet") | MIT, 2 stars, 7 open issues |
  | [informalsystems/itf-go](https://github.com/informalsystems/itf-go) | 2023 | v0.0.1, last push 2023-11-10 | An ITF reader only; the README's example is "TODO". 3 stars, 2 open issues |

  [from source: [skill guideline on drivers](https://github.com/quint-co/quint/blob/main/skills/quint/guidelines/model-based-testing/drivers.md) and each repository]
- **What a driver does.** "Read each trace's `states` in order. Use the
  initial state to initialize the driver … For each subsequent state, read
  the action and inputs from `call` when present. Otherwise use
  `mbt::actionTaken` and the required picks from `mbt::nondetPicks` … Fail on
  an unknown action or missing input." And: "Never copy expected values into
  the actual result."
  [from source: [skill guideline on drivers](https://github.com/quint-co/quint/blob/main/skills/quint/guidelines/model-based-testing/drivers.md)]
- **A real Go project:** cosmos/interchain-security replays Quint traces in
  Go. Its `go.mod` requires `github.com/informalsystems/itf-go v0.0.1`. Traces
  come from a Go wrapper, for example
  `go run ./... -modelPath=../model/ccv_boundeddrift.qnt -step stepBoundedDrift -invariant CanTimeoutConsumer -traceFolder traces/bound_timeout -numTraces 10 -numSteps 200 -numSamples 200`,
  and are replayed with `go test -v -timeout 30m`. The invariant is one the
  generator tries to violate, to steer traces to interesting states. The
  driver compares model and implementation after each step. Last push
  2026-11-20.
  [from source: [driver README](https://github.com/cosmos/interchain-security/blob/main/tests/mbt/driver/README.md), [go.mod](https://github.com/cosmos/interchain-security/blob/main/go.mod), GitHub API]
- **Trace validation (logs of the real program checked against the spec) is
  not offered.** The Quint Connect post calls it "future work" and "a hard
  problem, and a few big projects have tried it in the past and faced
  challenges".
  [from source: [Quint Connect post](https://quint.sh/posts/quint_connect)]
- **For a Go program, an own ITF reader is the likely path.** The format is
  six JSON forms, and every Go option is either weeks old with one author or
  stale.
  [inferred]

### TLA+ with TLC

- **Test generation from the state graph, with a Go parser.** MongoDB's 2025
  retrospective: the spec was bound to three participants and a three-element
  array, which gave "30,184 states and 4913 behaviors". The engineer "used
  the model-checker to output the entire state graph" and "wrote a Go program
  to parse the model-checker's output and write out a C++ unit test for each
  behavior". The 4,913 tests "immediately achieved 100% branch coverage",
  against 21 % for the handwritten tests and 92 % for "millions of executions
  with the AFL fuzzer". The translation of 1,000 lines of C++ to TLA+ took
  two weeks. The Go program is not a library.
  [from source: [Conformance Checking at MongoDB](https://www.mongodb.com/company/blog/engineering/conformance-checking-at-mongodb-testing-our-code-matches-our-tla-specs) (2025-06-02)]
- **Trace validation frameworks are not Go.** The framework of Cirstea,
  Kuppe, Loillier and Merz is "an API for instrumenting Java programs", TLA+
  operators and scripts for TLC. CCF binds a TLA+ spec to C++.
  [from source: [arXiv 2404.16075](https://arxiv.org/abs/2404.16075), [arXiv 2406.17455](https://arxiv.org/abs/2406.17455)]
- **PGo** compiles a TLA+ dialect to Go; its author is prototyping a trace
  checker. Last push 2025-12-17, 216 stars, Apache-2.0.
  [from source: [DistCompiler/pgo](https://github.com/DistCompiler/pgo) via GitHub API, [MongoDB post](https://www.mongodb.com/company/blog/engineering/conformance-checking-at-mongodb-testing-our-code-matches-our-tla-specs)]
- **I found no Go library that reads TLC's dumps or traces.** I could not
  confirm that none exists.

### Apalache and Alloy 6

- **Apalache** writes ITF, so the readers above apply.
  [inferred from [ADR-015](https://apalache-mc.org/docs/adr/015adr-trace.html)]
- **Alloy 6:** I found no replay harness or instance reader for Go. A Go
  program would parse the CLI's JSON or XML itself.
  [inferred; absence not confirmed]

## 3. Footprint and maintenance

| | Quint | TLC | Apalache | Alloy 6 |
| --- | --- | --- | --- | --- |
| Runtime | Node >= 18 (npm `@informalsystems/quint`); "The model checker requires Java Development Kit >= 21"; the Veil backend downloads and builds a Lean checker on first use | "The TLA+ tools require Java 11+" | Java 21 since 0.62.0 | "a recent JVM (Java 17 or later)" |
| Artifact | npm, brew, nix, binaries | `tla2tools.jar`, 4.5 MB | release archive, Docker image | `org.alloytools.alloy.dist.jar`, 21.1 MB, with SAT solvers inside |
| Docker image | none found: no Dockerfile in the repository | none found in the README | `ghcr.io/apalache-mc/apalache`, "for every release"; `latest` = v0.63.0, 372.1 MB compressed, linux/amd64 only, JDK 25 | none found: no Dockerfile in the repository |
| Licence | Apache-2.0 | MIT | Apache-2.0 | The `LICENSE` file is the Apache-2.0 text under the line "THIS IS NOT VALID YET! CURRENTLY CODE IS UNDER MIT LICENSE" |
| Releases | v0.35.1 2026-12-23, v0.35.0 2026-11-27, v0.34.0 2026-11-22, v0.33.1 2026-10-28, v0.33.0 2026-09-28 | every commit to master is uploaded to the "1.8.0 Clarke" release; last versioned release v1.7.4, 2024-08-05 | v0.63.0 2026-11-10, v0.62.4 2026-10-12, six releases since 2026-08-18 | v6.2.0 2025-01-09; before it v6.0.0 2021-11-04 |
| Open issues, stars | 284, 2,438 | 270, 3,519 | 262, 668 | 61, 913 |

[from source: GitHub API on 2026-12-24 for each repository; [Quint getting started](https://quint.sh/docs/getting-started), [Quint package.json](https://github.com/quint-co/quint/blob/main/quint/package.json); [TLA+ README](https://github.com/tlaplus/tlaplus); [Apalache Docker page](https://apalache-mc.org/docs/apalache/installation/docker.html), [CHANGES.md](https://github.com/apalache-mc/apalache/blob/main/CHANGES.md) and the registry manifest of `ghcr.io/apalache-mc/apalache:latest`; [Alloy README](https://github.com/AlloyTools/org.alloytools.alloy), [LICENSE](https://github.com/AlloyTools/org.alloytools.alloy/blob/master/LICENSE) and [releases](https://github.com/AlloyTools/org.alloytools.alloy/releases)]

**Who maintains what, late 2026:**

- **Quint changed hands.** The repository moved from `informalsystems/quint`
  to `quint-co/quint`; the GitHub organisation was created on 2026-05-07. The
  site says Quint "was originally built and incubated at Informal Systems" and
  was "spun out into an independent company". "The language and foundational
  tools are open source and always will be." The paid layer is "advanced
  verification engines, runtime monitoring, and enterprise infrastructure".
  The site gives no date and no funding for the company.
  [from source: [about](https://quint.sh/about), GitHub API]
- **Quint moves fast.** v0.34.0 and v0.35.0 added `invariant` and
  `observation` definitions, a third model checker and Lean proofs within one
  week of each other. A changelog entry says a `--seed` from an earlier
  version can give a different trace with the Rust backend.
  [from source: [CHANGELOG](https://github.com/quint-co/quint/blob/main/CHANGELOG.md)]
- **TLC:** "Its development is managed by the TLA+ Foundation", a Linux
  Foundation project; the foundation's page shows AWS, Oracle and NVIDIA as
  members. The Toolbox IDE "is currently unmaintained"; for a graphical
  interface the README points to the VS Code extension.
  [from source: [TLA+ README](https://github.com/tlaplus/tlaplus), [foundation.tlapl.us](https://foundation.tlapl.us/)]
- **Apalache:** "Apalache has moved to TLA+ Foundation, under the Linux
  Foundation"; Informal Systems' funding ended in 2024. Releases continue.
  [from source: [Apalache README and FUNDING.md](https://github.com/apalache-mc/apalache)]
- **Alloy:** a team led by Daniel Jackson (MIT) with members at ONERA,
  INESC TEC, aQute and Microsoft, overseen by the Alloy Board. Activity is
  low: the five latest commits span June 2025 to June 2026.
  [from source: [about](https://alloytools.org/about.html), GitHub API]

## 4. Fit for a decision table with a small stored state

**todd's shape** (from `internal/judge/transition.go`): one pure function from
a `State` (an enum, booleans, a string, maps keyed by test unit) to an outcome,
with rules in precedence order, plus one stored record ("last green").

### Quint

- **Pure functions are a language level of their own.** Every definition has a
  mode; "Stateless" is the lowest. `pure def f(a) = …` cannot read state.
  Sum types with `match` exist (`type T = L_1(T_1) | … | L_n(T_n)`), as do
  records, sets, maps and lists. There is no recursion; "The practical use
  cases can be expressed with `map`, `filter`, `fold`, and `foldl`."
  [from source: [language reference](https://quint.sh/docs/lang)]
- **A rule table would be an `if`/`else` chain or a `match` inside one
  `pure def`; the stored record one `var`; a story one `step` action with
  `nondet` inputs.**
  [inferred from the [language reference](https://quint.sh/docs/lang)]
- **Bounds are in the spec, not in a scope command.** Inputs come from
  `nondet x = oneOf(S)` over a finite set; `S.powerset()` and `setOfMaps`
  build the sets of sets and maps; constants are `const N: int`, bound by an
  instance such as `import A(x = 33, y = MyY, z = "hello") as A1`. The FAQ
  notes that TLC "cannot handle specifications with infinite domains".
  [from source: [language reference](https://quint.sh/docs/lang), [instances.qnt](https://github.com/quint-co/quint/blob/main/examples/language-features/instances.qnt), [CLI manual](https://quint.sh/docs/quint)]
- **"A rule that can never fire"** (the check the earlier note asks for) maps
  to one `observation` per rule: Quint reports each as reached or not, and
  `quint verify --search-observations` searches for each one.
  [inferred from the [CHANGELOG](https://github.com/quint-co/quint/blob/main/CHANGELOG.md)]
- **No rule-table example.** The 19 projects on the use-cases page are
  consensus protocols, blockchain modules and contracts. The `examples/`
  directory holds protocols, Solidity contracts, games and puzzles.
  [from source: [use cases data](https://github.com/quint-co/quint/blob/main/docs/data/projects.ts), [examples](https://github.com/quint-co/quint/tree/main/examples)]

### TLA+ (TLC and Apalache)

- **A table is a constant-level operator** (`CASE` arms or nested
  `IF`/`THEN`/`ELSE`), the record a `VARIABLE`.
  [inferred; I did not fetch a language source for this in this research]
- **TLC bounds** come from the model: constants and model values in the
  `.cfg`, plus `CONSTRAINT`. TLC has typed model values (`x_1` has type `x`)
  so that comparing values of two kinds is an error.
  [from source: [current-tools.md](https://github.com/tlaplus/tlaplus/blob/master/general/docs/current-tools.md)]
- **Apalache bounds** are the run length (`--length`) and a predicate over
  the constants: `apalache-mc check --cinit=ConstInit --length=20 --inv=Safety y2k_cinit.tla`
  with `ConstInit == BIRTH_YEAR \in 0..99 /\ LICENSE_AGE \in 10..99`. It
  checks all constant values in that range at once, where TLC needs one model
  per value.
  [from source: [running the tool](https://apalache-mc.org/docs/apalache/running.html); the comparison with TLC is inferred]
- **I found no rule-table or policy example** in the TLA+ sources I read.
  Not confirmed that none exists.

### Alloy 6

- **Relational:** sets and relations only; a map is a relation, a record a
  sig with fields. Quint's FAQ puts it as "Alloy is focused on sets and
  relations". Mutable parts are marked `var`; "A signature or field not
  preceded by `var` is said to be static".
  [from source: [Alloy 6](https://alloytools.org/alloy6.html), [Quint FAQ](https://quint.sh/docs/faq)]
- **Bounds are scopes on the command:** `check shared_are_accessible for 4 but 20 steps`.
  Without a step scope it is "implicitly equivalent to `for 10 steps`".
  `for 1.. steps` is unbounded and needs NuSMV or nuXmv installed by the user.
  The analyzer "searches for counter-examples of increasing length, and is
  guaranteed to return the shortest one".
  [from source: [Alloy 6](https://alloytools.org/alloy6.html), [Practical Alloy](https://practicalalloy.github.io/chapters/behavioral-modeling/index.html)]
- **Alloy has the policy examples.** Its case-study list (about 300 entries,
  the newest from 2022) includes a group on access control and policies, for
  example "On the modelling and analysis of Amazon Web Services access
  policies" (Power, Simpson, 2009), "Automatic conformance checking of
  role-based access control policies via alloy" (2011), "Detecting Network
  Policy Conflicts Using Alloy" (2014) and "Simulation-Driven Approach for
  Business Rules Discovery" (2013).
  [from source: [case studies](https://alloytools.org/citations/case-studies.html), read through a page summary; the total is an estimate]

## 5. Agents as authors

### Quint

- **The repository ships an agent skill and a Claude Code plugin** (plugin
  v0.1.0, author "Quint Co"), with guidelines for the language, modelling,
  verification, bug finding and model-based testing. The earlier
  `quint-llm-kit` repository is archived.
  [from source: [skills](https://github.com/quint-co/quint/tree/main/skills), GitHub API]
- **Editor support:** a VS Code extension with a language server, plus Emacs
  and Vim setups. I found no MCP server in the repository tree.
  [from source: [getting started](https://quint.sh/docs/getting-started); the absence is inferred from the tree]
- **Evidence is the team's own, without measurements.** A change to a
  consensus engine with Quint and AI took "a week" where "a couple of months"
  were expected. On Emerald, "In less than 1 person/week of work of writing a
  simple spec and setting up Quint Connect, we have found a bug".
  [from source: [Reliable Software in the LLM Era](https://quint.sh/posts/llm_era) (2025-11-17), [Quint Connect post](https://quint.sh/posts/quint_connect), [Emerald post](https://quint.sh/posts/quint_connect_emerald) (2026-02-13)]
- **Failure mode the team names:** letting an AI compare spec and code "is
  not deterministic. We cannot rely on what AI is telling us"; "you can get
  intermittent failures". Their answer is to let the AI write the driver once
  and run deterministic replays in CI.
  [from source: [Quint Connect post](https://quint.sh/posts/quint_connect)]
- **I found no independent study of LLMs writing Quint.**

### TLA+

- **Tooling:** the VS Code extension (v1.7.0) declares a "TLA+ MCP Server"
  with settings such as `tlaplus.mcp.port` and tools for a TLA+ knowledge
  base.
  [from source: [package.json](https://github.com/tlaplus/vscode-tlaplus/blob/master/package.json)]
- **A challenge by the TLA+ Foundation and NVIDIA (2025):** first place went
  to Specula, which derives TLA+ specs from source code and checks them
  against the implementation, shown on etcd's Raft in Go. The rules required
  that AI output is "checked using some form of verification such as the TLA+
  tools".
  [from source: [challenge page](https://foundation.tlapl.us/challenge/)]
- **Benchmarks, natural language to TLA+:**
  - 30 LLMs on 205 specs: "up to 26.6% syntactic correctness but only 8.6%
    semantic correctness"; "five recurring hallucination categories".
    [from source: [arXiv 2606.05792](https://arxiv.org/abs/2606.05792), June 2026]
  - TLA+-Bench, 11 LLMs on 342 gold specs: in the best setting "69% of the
    generated specifications pass TLC, but only 41% also have the same
    behaviors as their gold specification"; "A TLC pass alone therefore
    overstates how often LLMs write correct specifications."
    [from source: [arXiv 2607.23425](https://arxiv.org/abs/2607.23425), revised December 2026]
  - Renaming every identifier lowers one model's correctness from 28 % to
    18 %; most of the drop comes from grading by name.
    [from source: [arXiv 2610.29767](https://arxiv.org/abs/2610.29767)]
  - SysMoBench scores models of eleven real systems on syntax, runtime,
    conformance to the code and invariants.
    [from source: [arXiv 2509.23130](https://arxiv.org/abs/2509.23130); I read the abstract only, so I report no scores]
- **The checkers are now a target themselves.** "Who Checks the Model
  Checkers" (Konnov, December 2026): "frontier AI tools have adopted the TLA+
  trifecta"; a checker's false negative "may misguide AI-driven proof
  search". See section 6 for the numbers.
  [from source: [arXiv 2612.06013](https://arxiv.org/abs/2612.06013)]

### Alloy 6

- **Tooling:** "The tool embeds an LSP server (see command-line option
  `lsp`)" since 6.2.0. No agent skill or MCP server found.
  [from source: [release v6.2.0](https://github.com/AlloyTools/org.alloytools.alloy/releases/tag/v6.2.0); the absence is inferred from the tree]
- **One controlled experiment** (11 small subject specs, ChatGPT and
  DeepSeek): the LLMs "generally perform well in synthesizing complete Alloy
  formulas from input properties given in natural language or in Alloy".
  These are single formulas about graphs and relations, not models that an
  agent maintains.
  [from source: [arXiv 2502.15441](https://arxiv.org/abs/2502.15441), February 2025; the last sentence is inferred]

## 6. Limits

- **The oracle can be wrong.** FuzzTLA ran TLC against Apalache with
  generated specs (differential testing, the same idea as the planned
  reference model). From August to December 2026 it found 110 issues,
  "including 4 parsing bugs in SANY (one regression), 4 defects causing
  incorrect verdicts in TLC (one a race condition), 17 in Apalache". The
  project's table on 2026-12-23 lists 27 open findings for TLC and 40 for
  Apalache. Quint's default checker is Apalache.
  [from source: [arXiv 2612.06013](https://arxiv.org/abs/2612.06013), [FuzzTLA README](https://github.com/tlaplus/model-checker-hardening)]
- **State explosion in practice.** CCF found "exhaustive model checking too
  time-consuming to run" in CI with all but the strongest constraints; one
  bug needed a 48-hour run on a 128-core machine. "This led us to limit the
  state space more than we would have liked." Random simulation with a time
  quota is their CI substitute.
  [from source: [arXiv 2406.17455](https://arxiv.org/abs/2406.17455), read through a page summary]
- **Bounded means bounded.** "When something is verified using Apalache, it
  is always verified for a certain bound." Quint's simulator page describes
  runs of "a few hours" before a model checker is worth starting.
  [from source: [model checkers](https://quint.sh/docs/model-checkers), [simulator](https://quint.sh/docs/simulator)]
- **Replay time in a real Go project.** interchain-security: "generating a trace with
  200 steps takes about 20 seconds, and running it against the actual
  implementation takes about 10 seconds"; elsewhere "one trace with 100 steps
  takes about 10 second". The test timeout is 30 minutes. This is a full blockchain app in memory; a pure function would
  replay far faster.
  [from source: [driver README](https://github.com/cosmos/interchain-security/blob/main/tests/mbt/driver/README.md); the last sentence is inferred]
- **Drift, and what a team that dropped the approach said.** MongoDB's 2025
  retrospective on trace checking: "10 weeks of effort without successfully
  trace-checking one spec"; "Our traces never matched our specification";
  the spec "was written long after most of the implementation, and it was
  highly abstract". With hindsight: "We'd ensure the spec and implementation
  conform at the start, and we'd fix discrepancies by fixing the spec or the
  implementation right away." The author adds: "I still think trace-checking
  is worthwhile." Test generation from the model (section 2) was the part
  that worked.
  [from source: [Conformance Checking at MongoDB](https://www.mongodb.com/company/blog/engineering/conformance-checking-at-mongodb-testing-our-code-matches-our-tla-specs)]
- **Cost of keeping a trace spec:** CCF's trace spec took about "two
  engineer-months, spread over four months" and 88 commits; a failed
  validation gives no counterexample to look at.
  [from source: [arXiv 2406.17455](https://arxiv.org/abs/2406.17455), read through a page summary]
- **A pass is not equivalence.** Quint: "Both of these won't give you a proof
  that your code is correct". The Go port: "A pass covers only the recorded
  steps and the fields your adapter reads … it is not proof of equivalence".
  [from source: [model-based testing](https://quint.sh/docs/model-based-testing), [quint-connect-go README](https://github.com/senna-lang/quint-connect-go)]
- **Quint-specific risks:** `--mbt` is "(experimental)"; the CLI manual calls
  itself preliminary; seeds are not stable across versions; the tool is 0.x
  with 284 open issues and a new owner.
  [from source: [CLI manual](https://quint.sh/docs/quint), [CHANGELOG](https://github.com/quint-co/quint/blob/main/CHANGELOG.md), GitHub API]

## Could not confirm

- A published Docker image for Quint, TLC or Alloy (none found in the
  repositories; registries were not searched).
- The date and the funding of Quint Co.
- The default backend of `quint run` (two sources disagree).
- A real sample of TLC's `-dumpTrace json` and of Alloy's JSON output (the
  layouts above are read from the writer code).
- The names of Apalache's ITF output files.
- CI times for Quint Connect projects (the posts give none).
- That no Go reader for TLC or Alloy output exists.

## Open questions for the prototype (removal rules in Quint)

1. **Is a random sample enough, or is "all behaviours" the point?** Quint
   gives random traces and one witness per observation. If every story up to
   a bound is wanted, the route is `quint compile --target tlaplus` and TLC's
   `-dump`, or TLC directly. Does that route work for a spec with sum types
   and maps?
2. **Which bound on test units makes the removal rules reachable?** `State`
   holds maps keyed by test unit. Try two or three unit ids as a `const` set
   and count how many `observation`s (one per rule) are reached.
3. **Can one `observation` per rule replace the "rule can never fire" check?**
   Measure `quint verify --search-observations` on the removal rules: time,
   and whether an unreachable rule is reported as such.
4. **Which checker?** Apalache needs JDK 21 and has 40 open findings in
   FuzzTLA; Veil needs a Lean build on first use; TLC "cannot handle
   specifications with infinite domains". Which one runs under the exec
   prefix in a container, and how large is the image that has to be built
   (no official one exists)?
5. **Who reads ITF in Go?** An own reader for the six JSON forms, or
   `quint-connect-go` (three weeks old, one author). Does the story format of
   the Python spike map to `mbt::actionTaken` and `mbt::nondetPicks`, or must
   the spec record its own `call` variable?
6. **How are stories pinned?** Seeds are not stable across Quint versions.
   Are generated traces committed as fixtures (offline replay), or generated
   in CI with a pinned Quint version?
7. **What does the spec add over the Python model?** The spike already found
   bugs. Name one property of the removal rules that a checker can show over
   all states up to the bound and that the random stories did not show.
8. **Can an agent maintain it?** Test Quint's own skill on one rule change:
   does the agent change the spec and the driver correctly, and does a wrong
   spec change get caught by a checker or only by the replay?
