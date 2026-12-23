# How Go projects add instrumentation and telemetry, and how deep facts reach the caller

Question (2026-12-23): how do other Go projects add logs, metrics, progress and events to their core code? And how do facts that arise deep in a call tree reach the caller: as return values, or through emitted events?

Marks: **[S]** = read in the cited source at the pinned tag or commit. **[I]** = my inference. Quotes are in double quotes. This note reports what the sources show. It does not recommend a design.

**Summary (10 lines).**

1. There is no single seam. Six shapes are in use: a one-method sink for typed events (fx, OpenTelemetry Logs), a hook interface with a nil embed (Terraform, Pulumi), a struct of optional funcs (httptrace, restic, go/types), a context-carried writer (BuildKit, runtime/trace, klog), a package global with a no-op default (x/tools event, x/telemetry, Prometheus, OpenTelemetry), and a decorator around the logger (golangci-lint, Hugo).
2. Results built from the event path are common in CLIs. Terraform's apply summary, Pulumi's change counts, docker's image ID, buildx's warnings, golangci-lint's exit code, Hugo's build error and cmd/go's exit status all come from an emit call, not from a return value.
3. In every such case that runs in one process, the event path is synchronous (a direct call), or the reader waits for the stream to close before it reads the result.
4. Each of those cases keeps the primary result (error, plan, state, snapshot) in return values. What rides on events is a count, a summary, a flag or a few extra facts.
5. Two projects name a cost. Pulumi's engine has the comment "This is confusing". restic moved its summary from UI callbacks into a return value when the summary had to be stored (PR #4705).
6. Pure telemetry libraries (slog, OpenTelemetry, Prometheus, x/telemetry, Kubernetes events) are one-way. Kubernetes drops events when its queue is full, so nothing can depend on them.
7. On passing, the sources disagree. Cheney, Bourgon and go-kit say: explicit parameter or field, no globals. Prometheus's guide says metrics "should be primarily used as file-static variables". zap keeps globals but says "Avoid them where possible". Kubernetes allows a context value or a parameter, never both.
8. Tests record in memory and assert on events: Terraform `MockHook`, fx `Spy`, `record.FakeRecorder`, Pulumi's lifecycle framework, zap `observer`, OpenTelemetry `tracetest`/`logtest`, `countertest`. Prometheus's `testutil` warns against testing the library instead of your own code.
9. Only Kubernetes enforces by linter (`logcheck`, per-package rules in `hack/logcheck.conf`). Elsewhere the rule is a convention or a dependency rule (OpenTelemetry: libraries import the API only).
10. Short-lived CLIs: Go's toolchain writes counters to an mmapped file (no flush step). OpenTelemetry's periodic reader exports every 60 s by default, so a CLI must call `Shutdown` or `ForceFlush`. Prometheus says to push batch-job results to a Pushgateway.

Pinned versions: golang/go `go1.27.5`, golang/tools `v0.54.0`, golang/telemetry `fabedb13`, golang/proposal `83ee2aaf`, hashicorp/terraform `v1.17.3`, pulumi/pulumi `v3.283.0`, moby/buildkit `v0.35.2`, docker/buildx `v0.39.1`, docker/cli `v29.10.2`, golangci/golangci-lint `v2.16.0`, restic/restic `v0.20.0`, gohugoio/hugo `v0.173.0`, kubernetes/kubernetes `v1.38.0`, kubernetes/klog `v2.140.0`, kubernetes-sigs/logtools `v0.11.0`, kubernetes/enhancements `4bc1288e`, open-telemetry/opentelemetry-go `v1.48.0`, prometheus/client_golang `v1.25.0`, go-kit/kit `v0.13.0`, go-kit/log `v0.2.1`, uber-go/zap `v1.28.0`, uber-go/fx `v1.24.0`.

## 1. Comparison

| Project | Seam (Q1) | Result depends on events? (Q2) | Sync? | Passed as (Q3) | Tested with (Q4) | Enforcement (Q5) | Exit / flush (Q6) |
|---|---|---|---|---|---|---|---|
| cmd/go | `load.Printer` interface; `base.SetExitStatus` global | **Yes**: `Printer.Errorf` sets the exit status | sync | package global (`sync.OnceValue`) | not examined | none found | counters in an mmapped file, `counter.Open()` in `main` |
| x/telemetry | `counter.Inc(name)` | no | sync (memory write) | package global | `countertest.ReadCounter` | none found | no flush; file is mmapped |
| gopls, x/tools `internal/event` | `Exporter` func, set once | no | sync ("should return quickly") | global exporter; labels and spans in `context.Context` | `eventtest` prints events to `t.Log` | none found | long-lived server |
| go/analysis, go/types | `Pass.Report func(Diagnostic)`, `Config.Error func(error)` | **Yes**: diagnostics and the error list go through the callback | sync | struct field | not examined | n/a | n/a |
| Terraform | `terraform.Hook` interface, `NilHook` embed | **Yes** for the apply summary; **no** for the plan summary and the exit status | sync, can halt | struct field `ContextOpts.Hooks` | `MockHook` | none found | n/a |
| Pulumi | `deploy.Events` (sync callbacks) inside; `chan<- engine.Event` outside | **Yes**: counts are made in callbacks, then returned and also emitted; Automation API reads the summary from the event log | callbacks sync; channel async and buffered | struct field (`Context.Events`, `Options.Events`) | lifecycle framework collects `[]engine.Event` | none found | `Cancel` event ends the stream |
| BuildKit, buildx | `progress.Writer` in context; `chan *SolveStatus` | **Yes** for warnings in the metadata file; no for the solve response | async, drained by `Wait()` | context value; channel parameter | not examined | none found | `printer.Wait()` |
| docker CLI `build` | JSON message stream with aux callback | **Yes**: image ID and error come from the stream | sync read loop | parameter | not examined | none found | n/a |
| golangci-lint | `logutils.Log` interface, wrapped by `report.LogWrapper` | **Yes**: exit code and JSON report come from logged lines | sync | struct field | `MockLog` (testify) | none found | n/a |
| Hugo | `loggers.Logger` with a counting handler | **Yes**: build fails if errors were logged | sync | struct field and a global | not examined | none found | n/a |
| restic | func fields on `Archiver`; `ProgressPrinter` in the UI | **Partly**: summary is returned (since PR #4705); exit status still depends on the `Error` callback | sync, from several goroutines | struct fields | not examined | none found | n/a |
| Kubernetes | `record.EventRecorder`; `logr.Logger` via klog; metrics registry | no | events async, dropped when full | struct field (recorder); context or parameter (logger); global registry | `FakeRecorder`, `ktesting`, metrics `testutil` | **`logcheck` linter**, per package | long-lived |
| fx | `fxevent.Logger.LogEvent(Event)`, typed events | no: the event carries `Err`, and the error is returned too | sync | option `fx.WithLogger` | `fxlog.Spy` | sealed `Event` interface | n/a |
| net/http/httptrace | `ClientTrace` struct of optional funcs | no, by stated design | sync, on transport goroutines | context value | not examined | n/a | n/a |
| log/slog | `slog.Handler` | no | sync [I] | `Logger` value; global default | `testing/slogtest` tests handlers | none | n/a |
| OpenTelemetry Go | API interfaces, global provider, no-op default | no | SDK-defined | global or injected provider | `tracetest`, `logtest` | "Libraries should only use the OpenTelemetry API" | `Shutdown` / `ForceFlush`; 60 s interval |
| Prometheus client_golang | collectors plus `Registerer` | no | sync (in memory) | global default or custom registry | `testutil` | none | `push` package |
| go-kit | `log.Logger`, `metrics.Counter` etc. | no | sync | constructor parameter | not examined | convention: no globals | n/a |

## 2. Per project

### The Go toolchain (`cmd/go`, `test2json`, `x/telemetry`, `runtime/trace`)

**Seam.** Build output goes through one interface [S] ([printer.go L18-42](https://github.com/golang/go/blob/go1.27.5/src/cmd/go/internal/load/printer.go#L18-L42)):

```go
type Printer interface {
	Printf(pkg *Package, format string, args ...any)
	Errorf(pkg *Package, format string, args ...any)
}
```

The doc of `Errorf` says: "This sets the process exit status to 1." [S] There are two implementations. `TextPrinter` writes to stderr. `JSONPrinter` writes `build-output` and `build-fail` events for `go build -json` [S] ([L89-125](https://github.com/golang/go/blob/go1.27.5/src/cmd/go/internal/load/printer.go#L89-L125)). Both call `base.SetExitStatus(1)`.

**Passing.** A package global: `defaultPrinter = sync.OnceValue(...)` picks the JSON or text printer from `cfg.BuildJSON` [S] ([L49-54](https://github.com/golang/go/blob/go1.27.5/src/cmd/go/internal/load/printer.go#L49-L54)).

**Result from events?** Yes, in a narrow sense. The command's result is its exit status. That status is a package variable, set from deep code: `var exitStatus = 0` and `func SetExitStatus(n int)`, read by `Exit()` [S] ([base.go L130-135, L175-189](https://github.com/golang/go/blob/go1.27.5/src/cmd/go/internal/base/base.go#L130-L189)). The call that reports an error to the user also sets the result. It is synchronous.

**`go test -json`.** The JSON events are a conversion of the test binary's text output. The verdict is taken from the process exit: `func (c *Converter) Exited(err error)` sets the result to "pass" or "fail" [S] ([test2json.go L153-162](https://github.com/golang/go/blob/go1.27.5/src/cmd/internal/test2json/test2json.go#L153-L162)). `cmd/go` itself decides from `err = cmd.Run()` [S] ([test.go L1707](https://github.com/golang/go/blob/go1.27.5/src/cmd/go/internal/test/test.go#L1707)). But one fact is read from the output text: "[no tests to run]" is found with `bytes.Contains(out, noTestsToRun)` [S] ([test.go L1727](https://github.com/golang/go/blob/go1.27.5/src/cmd/go/internal/test/test.go#L1727)). A comment admits the weak spot of the text path: "NOTE(golang.org/issue/37555): test2json reports that a test passes unless "FAIL" is printed at the beginning of a line" [S] ([test.go L1766-1773](https://github.com/golang/go/blob/go1.27.5/src/cmd/go/internal/test/test.go#L1766-L1773)).

**Telemetry counters.** The call site is one line: `counter.Inc("go/invocations")` [S] ([main.go L113](https://github.com/golang/go/blob/go1.27.5/src/cmd/go/main.go#L113)). `counter.New` "can be called in global initializers" [S] ([counter.go L38](https://github.com/golang/telemetry/blob/fabedb13fb0221e3219237b2b1be6eeca414747f/counter/counter.go#L38)). So the seam is a package-level function and the counter is a package-level variable.

**Short-lived CLI.** `main` calls `counter.Open()` with the comment "Open the telemetry counter file so counters can be written to it." [S] ([main.go L103](https://github.com/golang/go/blob/go1.27.5/src/cmd/go/main.go#L103)). The doc of `Open`: "it opens the counter file on disk and starts to mmap telemetry counters to the file. Open also persists any counters already created in the current process. Open should only be called from short-lived processes such as command line tools. If your process is long-running, use [OpenAndRotate]." [S] ([counter.go L81-91](https://github.com/golang/telemetry/blob/fabedb13fb0221e3219237b2b1be6eeca414747f/counter/counter.go#L81-L91)). There is no flush call at exit. The counter lives in a mapped file ([file.go L425](https://github.com/golang/telemetry/blob/fabedb13fb0221e3219237b2b1be6eeca414747f/internal/counter/file.go#L425)) [S]. That the OS writes the mapping without a flush is [I]. The design post says the files are kept per program and week under the user config directory, and an upload step turns them into reports later [S] ([research.swtch.com/telemetry-design](https://research.swtch.com/telemetry-design), Russ Cox, 2023-02-08).

**Tests.** `countertest.Open(telemetryDir)` ("typically in TestMain") and `countertest.ReadCounter(c)` read a counter's value back [S] ([countertest.go L36-62](https://github.com/golang/telemetry/blob/fabedb13fb0221e3219237b2b1be6eeca414747f/counter/countertest/countertest.go#L36-L62)).

**`runtime/trace`.** The task rides in the context: `NewTask(pctx context.Context, taskType string) (ctx context.Context, task *Task)`, `Log(ctx, category, message)`, `WithRegion(ctx, regionType, fn)` [S] ([annotation.go L38-180](https://github.com/golang/go/blob/go1.27.5/src/runtime/trace/annotation.go#L38-L180)). `cmd/go` has its own tracer with the same shape: `StartSpan(ctx, name) (context.Context, *Span)` [S] ([trace.go L44](https://github.com/golang/go/blob/go1.27.5/src/cmd/go/internal/trace/trace.go#L44)). Both are one-way output.

### gopls and `golang.org/x/tools/internal/event`

**Seam.** One function type, set once for the whole process [S] ([export.go L15-24](https://github.com/golang/tools/blob/v0.54.0/internal/event/core/export.go#L15-L24)):

```go
// Exporter is a function that handles events.
// It may return a modified context and event.
type Exporter func(context.Context, Event, label.Map) context.Context
```

`SetExporter` "sets the global exporter function that handles all events. The exporter is called synchronously from the event call site, so it should return quickly so as not to hold up user code." [S] With no exporter, `Export` returns early [S] ([L45-53](https://github.com/golang/tools/blob/v0.54.0/internal/event/core/export.go#L45-L53)).

**Emit sites.** Core code calls package functions with a context: `ctx, done := event.Start(ctx, "cache.snapshot.load", label.Query.Of(query))`, `event.Error(ctx, eventName, err, lbls...)`, `event.Log(ctx, eventName, lbls...)` [S] ([load.go L121-152](https://github.com/golang/tools/blob/v0.54.0/gopls/internal/cache/load.go#L121-L152)). Logs, metrics and spans are all "events" with labels [S] ([event.go L28-90](https://github.com/golang/tools/blob/v0.54.0/internal/event/event.go#L28-L90)). The package doc: it covers "the main concepts of telemetry in an implementation agnostic way" [S] ([doc.go](https://github.com/golang/tools/blob/v0.54.0/internal/event/doc.go)).

**Passing.** The exporter is a global, set in `init`: `event.SetExporter(makeGlobalExporter(os.Stderr))` [S] ([serve.go L442-444](https://github.com/golang/tools/blob/v0.54.0/gopls/internal/debug/serve.go#L442-L444)). Per-call data (labels, spans) rides in `context.Context`.

**Result from events?** No. Results are return values. The exporter only observes.

**Tests.** `eventtest.NewContext(ctx, t)` routes events to `t.Log`. There is no helper to assert on events [S] ([eventtest.go L30-65](https://github.com/golang/tools/blob/v0.54.0/internal/event/export/eventtest/eventtest.go#L30-L65)).

**Direction.** gopls still uses `internal/event` at v0.54.0. The commit history of the directory shows "internal/event/export/ocagent: delete" (`1cc80ad52`, 2025-02-27) and "internal/event/export/otel: add OTLP HTTP exporter" (`2b5ff99a7`, 2026-01-27) [S]. So the emit API stayed and an OpenTelemetry exporter was added behind it. The public try-out, `golang.org/x/exp/event`, says of itself: "This package is highly experimental and in a state of flux" [S]; its last commits were module updates only [S].

**A related seam: `go/analysis` and `go/types`.** Here the main output does go through a callback. An analyzer's `Run func(*Pass) (any, error)` returns a result for dependent analyzers, but diagnostics are reported with `Report func(Diagnostic)` on the `Pass` [S] ([analysis.go L38-51, L108-111](https://github.com/golang/tools/blob/v0.54.0/go/analysis/analysis.go#L38-L111)). The type checker has `Config.Error func(err error)`: "If Error != nil, it is called with each error found during type checking ... If Error == nil, type-checking stops with the first error found." `Check` still returns "the first error if any" [S] ([api.go L159-166, L473-484](https://github.com/golang/go/blob/go1.27.5/src/go/types/api.go#L159-L166)). So the first error is a return value and the full list comes through the callback.

### Terraform

**Seam.** A hook interface owned by the core package [S] ([hook.go L19-72](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/terraform/hook.go#L19-L72)):

```go
type Hook interface {
	PreApply(...) (HookAction, error)
	PostApply(id HookResourceIdentity, dk addrs.DeposedKey, newState cty.Value, err error) (HookAction, error)
	PreDiff(...) (HookAction, error)
	PostDiff(...) (HookAction, error)
	// ...
}
```

Implementers "embed the NilHook into your struct" [S]. A hook is more than an observer. `HookAction` "allows you to modify the behavior of Terraform at runtime", with `HookActionContinue` and `HookActionHalt` [S].

**Emit site.** `diags = diags.Append(ctx.Hook(func(h Hook) (HookAction, error) { return h.PostApply(n.HookResourceIdentity(), addrs.NotDeposed, newState, err) }))` [S] ([node_resource_abstract_instance.go L268-270](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/terraform/node_resource_abstract_instance.go#L268-L270)). `BuiltinEvalContext.Hook` loops over all hooks in the calling goroutine and returns a hook's error [S] ([eval_context_builtin.go L142-160](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/terraform/eval_context_builtin.go#L142-L160)).

**Passing.** A struct field: `Hooks []Hook` in `ContextOpts` [S] ([context.go L44](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/terraform/context.go#L44)). The command wires them: `opReq.Hooks = view.Hooks()` [S] ([apply.go L300](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/command/apply.go#L300)).

**Result from events? Yes, for the apply summary.** `countHook` "counts the number of resources added, removed, changed during the course of an apply" and increments in `PostApply` when `err == nil` [S] ([hook_count.go L16-80](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/command/views/hook_count.go#L16-L80)). The line "Apply complete! Resources: %d added, %d changed, %d destroyed." is printed from `v.countHook.Added`, `.Changed`, `.Removed` [S] ([views/apply.go L63-77](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/command/views/apply.go#L63-L77)). The JSON view builds its change summary from the same hook [S] ([L139-150](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/command/views/apply.go#L139-L150)).

**But the primary result is returned.** The exit status comes from the operation: `if op.Result != backendrun.OperationSuccess { return op.Result.ExitStatus() }`, and only then `view.ResourceCount(...)` [S] ([apply.go L155-164](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/command/apply.go#L155-L164)). The plan summary is counted from the returned plan (`plan.Changes.Resources`), not from hooks [S] ([operation.go L241-272](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/command/views/operation.go#L241-L272)).

**Hooks also carry real work.** State persistence during apply is a hook: `op.Hooks = append(op.Hooks, stateHook)` [S] ([backend_apply.go L59](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/backend/local/backend_apply.go#L59)). Stopping is a hook too (`stopHook`, [hook_stop.go L20-22](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/terraform/hook_stop.go#L20-L22)) [S].

**Tests.** "MockHook is an implementation of Hook that can be used for tests. It records all of its function calls." It has fields such as `PreApplyCalled`, `PostApplyReturn`, `PostApplyFn` [S] ([hook_mock.go L19-21](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/terraform/hook_mock.go#L19-L21)).

### Pulumi

Pulumi has two event layers.

**Inner seam: synchronous callbacks.** [S] ([deployment.go L257-285](https://github.com/pulumi/pulumi/blob/v3.283.0/pkg/resource/deploy/deployment.go#L257-L285)):

```go
type StepExecutorEvents interface {
	OnSnapshotWrite(...) error
	OnRebuiltBaseState(...) error
	OnResourceStepPre(step Step) (any, error)
	OnResourceStepPost(ctx any, step Step, status resource.Status, err error) error
	OnResourceOutputs(step Step) error
}

// Events is an interface that can be used to hook interesting engine events.
type Events interface { StepExecutorEvents; PolicyEvents; StateMigrationEvents }
```

A callback can fail the step: `if postErr := events.OnResourceStepPost(payload, step, status, err); postErr != nil { ... return fmt.Errorf("post-step event returned an error: %w", postErr) }` [S] ([step_executor.go L663-667](https://github.com/pulumi/pulumi/blob/v3.283.0/pkg/resource/deploy/step_executor.go#L663-L667)).

**Outer seam: a typed event on a channel.** `type Event struct { Type EventType; payload any }` with a type set of payload structs and `NewEvent[T EventPayload](payload T) Event` [S] ([events.go L42-69](https://github.com/pulumi/pulumi/blob/v3.283.0/pkg/engine/events.go#L42-L69)). The emitter is asynchronous: "Instead of sending to the source channel directly, buffer events to account for slow receivers." [S] ([L501-508](https://github.com/pulumi/pulumi/blob/v3.283.0/pkg/engine/events.go#L501-L508)).

**Passing.** A struct field: `Events chan<- Event` in `engine.Context` ("Context provides cancellation, termination, and eventing options for an engine operation") [S] ([engine.go L38-51](https://github.com/pulumi/pulumi/blob/v3.283.0/pkg/engine/engine.go#L38-L51)).

**Result from events? Yes, in three steps.**

1. The engine's own return value is counted inside its synchronous callbacks. `Update` returns `(*deploy.Plan, display.ResourceChanges, error)` [S] ([update.go L597-598](https://github.com/pulumi/pulumi/blob/v3.283.0/pkg/engine/update.go#L597-L598)). The counts come from `updateActions.OnResourceStepPost`, which does `acts.Ops[op]++`; `Changes()` returns them [S] ([update.go L1352-1362, L1414, L1476-1481, L1587-1588](https://github.com/pulumi/pulumi/blob/v3.283.0/pkg/engine/update.go#L1352-L1588)).
2. The same counts are then both returned and emitted: `changes := deployment.Actions.Changes()`, then `summaryEvent(...changes...)`, then `return newPlan, changes, err` [S] ([deployment.go L499-520](https://github.com/pulumi/pulumi/blob/v3.283.0/pkg/engine/deployment.go#L499-L520)).
3. The backend uses the return value for the update history (`ResourceChanges: changes`) [S] ([diy/backend.go L1412-1474](https://github.com/pulumi/pulumi/blob/v3.283.0/pkg/backend/diy/backend.go#L1412-L1474)). The display uses the event: "When the event received is SummaryEvent we can safely use the counts as all resource events have finished at this point." [S] ([diff.go L97-99](https://github.com/pulumi/pulumi/blob/v3.283.0/pkg/backend/display/diff.go#L97-L99)).

**Across a process boundary the result is read from events.** The Go Automation API runs the CLI as a child with `--event-log`, tails the file, and collects `SummaryEvent`s. It waits for the stream (`<-eventsDone`) and then fails if the event is missing or doubled: "failed to get preview summary", "got multiple preview summaries". Then `res.ChangeSummary = summaryEvents[0].ResourceChanges` [S] ([stack.go L324-375](https://github.com/pulumi/pulumi/blob/v3.283.0/sdk/go/auto/stack.go#L324-L375)).

**A stated cost.** In the step executor: "Step application errors are recorded by the OnResourceStepPost callback. This is confusing, but it means that at this level we shouldn't be logging any errors that came from there." [S] ([step_executor.go L449-450](https://github.com/pulumi/pulumi/blob/v3.283.0/pkg/resource/deploy/step_executor.go#L449-L450)).

**Tests.** The lifecycle test framework makes a channel, drains it into `firedEvents`, and hands the slice to the test's `ValidateFunc(project, target, entries, events []engine.Event, err error) error`. It also compares the rendered display against golden files [S] ([framework.go L170-171, L255, L330-366, L388](https://github.com/pulumi/pulumi/blob/v3.283.0/pkg/engine/lifecycletest/framework/framework.go#L170-L388)). The framework has to wait for the stream first: "Wait for the events to finish." [S] (L346).

### BuildKit, buildx and the docker CLI

**BuildKit seam.** A writer carried in the context, with a no-op default [S] ([progress.go L30-90](https://github.com/moby/buildkit/blob/v0.35.2/util/progress/progress.go#L30-L90)):

```go
type Writer interface {
	Write(id string, value any) error
	Close() error
}
```

`FromContext(ctx, opts...)` returns `&noOpWriter{}` when the context has no writer [S]. The client API takes a channel beside the return value: `func (c *Client) Solve(ctx context.Context, def *llb.Definition, opt SolveOpt, statusChan chan *SolveStatus) (*SolveResponse, error)` [S] ([solve.go L82](https://github.com/moby/buildkit/blob/v0.35.2/client/solve.go#L82)). So BuildKit itself keeps them apart: the result is `*SolveResponse`, the progress is `SolveStatus{Vertexes, Statuses, Logs, Warnings}` [S] ([graph.go L50-57](https://github.com/moby/buildkit/blob/v0.35.2/client/graph.go#L50-L57)).

**buildx mixes them at the edge.** The printer consumes the status stream in a goroutine and keeps the warnings it saw: `p.warnings, ss, p.err = p.updateDisplay(ctx, d, ss)` [S] ([printer.go L156-167](https://github.com/docker/buildx/blob/v0.39.1/util/progress/printer.go#L156-L167)). The metadata file is then built from the return value plus those warnings [S] ([commands/build.go L443-448](https://github.com/docker/buildx/blob/v0.39.1/commands/build.go#L443-L448)):

```go
dt := decodeExporterResponse(resp.ExporterResponse)
...
if warnings := printer.Warnings(); len(warnings) > 0 && confutil.MetadataWarningsEnabled() {
	dt["buildx.build.warnings"] = warnings
}
```

The path is asynchronous, so the code waits before it reads. `runBuildWithOptions` defers `printer.Wait()`, which closes the status channel and blocks on `<-p.done` [S] ([build.go L489-496](https://github.com/docker/buildx/blob/v0.39.1/commands/build.go#L489-L496), [printer.go L54-60](https://github.com/docker/buildx/blob/v0.39.1/util/progress/printer.go#L54-L60)). The printer's error can also become the command's error: `if err := printer.Wait(); retErr == nil { retErr = err }` [S].

**docker CLI `build` (classic builder).** The result of a build is read out of the progress stream [S] ([image/build.go L361-396](https://github.com/docker/cli/blob/v29.10.2/cli/command/image/build.go#L361-L396)):

```go
imageID := ""
aux := func(msg jsonstream.JSONMessage) {
	var result buildtypes.Result
	if err := json.Unmarshal(*msg.Aux, &result); err != nil { ... } else {
		imageID = result.ID
	}
}
err = jsonstream.Display(ctx, response.Body, streams.NewOut(buildBuff), jsonstream.WithAuxCallback(aux))
```

A `*jsonstream.JSONError` from the stream becomes the command's `cli.StatusError`. If no aux message came, the command fails: "server did not provide an image ID. Cannot write %s" [S]. Here the stream is the only channel between daemon and CLI, so the result has to ride on it [I].

### golangci-lint

**Seam.** A logger interface [S] ([logutils/log.go L3-12](https://github.com/golangci/golangci-lint/blob/v2.16.0/pkg/logutils/log.go#L3-L12)):

```go
type Log interface {
	Fatalf(format string, args ...any)
	Panicf(format string, args ...any)
	Errorf(format string, args ...any)
	Warnf(format string, args ...any)
	Infof(format string, args ...any)
	Child(name string) Log
	SetLevel(level LogLevel)
}
```

**Result from events? Yes.** The run command wraps the logger in a decorator that records what passes through: `log: report.NewLogWrapper(logger, reportData)` [S] ([run.go L100-107](https://github.com/golangci/golangci-lint/blob/v2.16.0/pkg/commands/run.go#L100-L107)). The decorator [S] ([report/log.go L32-45](https://github.com/golangci/golangci-lint/blob/v2.16.0/pkg/report/log.go#L32-L45)):

```go
func (lw LogWrapper) Errorf(format string, args ...any) {
	lw.origLog.Errorf(format, args...)
	lw.rd.Error = fmt.Sprintf(format, args...)
}
```

The exit code then depends on the recorded lines [S] ([run.go L472-482](https://github.com/golangci/golangci-lint/blob/v2.16.0/pkg/commands/run.go#L472-L482)):

```go
if c.reportData.Error != "" {
	// it's a case e.g. when typecheck linter couldn't parse and error and just logged it
	c.exitCode = exitcodes.ErrorWasLogged
	return
}
```

The same `report.Data` (`Warnings`, `Linters`, `Error`) goes into the JSON output [S] ([data.go L13-17](https://github.com/golangci/golangci-lint/blob/v2.16.0/pkg/report/data.go#L13-L17), [printers/json.go L26-32](https://github.com/golangci/golangci-lint/blob/v2.16.0/pkg/printers/json.go#L26-L32)). The path is synchronous. The fact that reaches the caller is a formatted string, not a typed value.

**Tests.** `logutils.MockLog` is a testify mock of the interface [S] ([mock.go](https://github.com/golangci/golangci-lint/blob/v2.16.0/pkg/logutils/mock.go)).

### Hugo

**Seam.** A wide `loggers.Logger` interface (about 30 methods) over a chain of handlers. The first handler is a counter: `handlers := []logg.Handler{ logCounters, }` [S] ([logger.go L51-74, L180-211](https://github.com/gohugoio/hugo/blob/v0.173.0/common/loggers/logger.go#L51-L211)).

**Result from events? Yes.** After the build's own errors are handled, the build still fails if anything logged an error [S] ([hugo_sites_build.go L249-252](https://github.com/gohugoio/hugo/blob/v0.173.0/hugolib/hugo_sites_build.go#L249-L252)):

```go
errorCount := h.Log.LoggCount(logg.LevelError) + loggers.Log().LoggCount(logg.LevelError)
if errorCount > 0 {
	return fmt.Errorf("logged %d error(s)", errorCount)
}
```

One reason is the template function `errorf`. It logs and also returns an error: "Errorf formats args according to a format specifier, logs an ERROR and returns an error to stop template execution." [S] ([tpl/fmt/fmt.go L62-70](https://github.com/gohugoio/hugo/blob/v0.173.0/tpl/fmt/fmt.go#L62-L70)). The count is of log entries by level. One of the two counters is a package global (`loggers.Log()`) [S].

### restic

**Seam.** Optional func fields on the core type [S] ([archiver.go L104-123](https://github.com/restic/restic/blob/v0.20.0/internal/archiver/archiver.go#L104-L123)): `Error ErrorFunc` ("Error is called for all errors that occur during backup."), `CompleteItem func(item string, action ItemAction, s ItemStats, d time.Duration)` ("CompleteItem may be called asynchronously from several different goroutines!"), `StartFile func(filename string)`, `CompleteBlob func(bytes uint64)`. They get no-op defaults [S] (L186-188). The UI side has its own interface, `ProgressPrinter` [S] ([progress.go L14-25](https://github.com/restic/restic/blob/v0.20.0/internal/ui/backup/progress.go#L14-L25)), and the command wires one to the other: `arch.CompleteItem = progressReporter.CompleteItem` [S] ([cmd_backup.go L669-672](https://github.com/restic/restic/blob/v0.20.0/cmd/restic/cmd_backup.go#L669-L672)).

**Summary: moved from events to a return value.** Today `Snapshot` returns it: `func (arch *Archiver) Snapshot(ctx context.Context, targets []string, opts SnapshotOptions) (*data.Snapshot, restic.ID, *Summary, error)` [S] ([archiver.go L883, L989](https://github.com/restic/restic/blob/v0.20.0/internal/archiver/archiver.go#L883)). The archiver counts inside `trackItem`, right after it calls the callback [S] (L217-224). It was not always so. Commit [`a59f654f`](https://github.com/restic/restic/commit/a59f654fa68dfe5b1a186b1fb81265ba8268c623) (2024-02-23), "archiver: refactor summary collection from ui into the archiver", removed `type Summary` and the counting from `internal/ui/backup/progress.go` and added it to the archiver [S]. It is part of PR [#4705](https://github.com/restic/restic/pull/4705), "Store snapshot statistics & print snapshot size" [S]. The move came when the summary had to be stored in the snapshot [I, from the PR title and the sibling commit "backup: store statistics in snapshot"].

**Exit status: still from a callback.** [S] ([cmd_backup.go L518, L659-668, L711-714](https://github.com/restic/restic/blob/v0.20.0/cmd/restic/cmd_backup.go#L659-L714)):

```go
arch.Error = func(item string, err error) error {
	success = false
	reterr := progressReporter.Error(item, err)
	...
	return reterr
}
...
progressReporter.Finish(id, summary, opts.DryRun)
if !success {
	return ErrInvalidSourceData
}
```

The callback is also a decision point: its return value tells the archiver to go on or stop.

### Kubernetes

**Events.** [S] ([event.go L92-112](https://github.com/kubernetes/kubernetes/blob/v1.38.0/staging/src/k8s.io/client-go/tools/record/event.go#L92-L112)):

```go
type EventRecorder interface {
	Event(object runtime.Object, eventtype, reason, message string)
	Eventf(object runtime.Object, eventtype, reason, messageFmt string, args ...interface{})
	AnnotatedEventf(object runtime.Object, annotations map[string]string, eventtype, reason, messageFmt string, args ...interface{})
}
```

The doc says the `reason` "will be used to automate handling of events, so imagine people writing switch statements to handle them" [S]. The path is asynchronous and lossy: an event is put "in the queue for sending", and when the queue is full: "Unable to record event: too many queued events, dropped event" [S] (L94, L200, L471-477). So a controller's own result cannot depend on them [I].

**Tests.** "FakeRecorder is used as a fake during tests. It is thread safe." It has `Events chan string` [S] ([fake.go L26-33](https://github.com/kubernetes/kubernetes/blob/v1.38.0/staging/src/k8s.io/client-go/tools/record/fake.go#L26-L33)). Tests assert on the strings: `recorder := record.NewFakeRecorder(10)`, `events := collectEvents(recorder.Events)`, `if !strings.Contains(events[i], v1.EventTypeNormal)` [S] ([stateful_pod_control_test.go L48-75](https://github.com/kubernetes/kubernetes/blob/v1.38.0/pkg/controller/statefulset/stateful_pod_control_test.go#L48-L75)).

**Logging: KEP-3077.** "Contextual logging replaces the global logger by passing a `logr.Logger` instance into functions via a `context.Context` or an explicit parameter" [S] ([KEP L97-99](https://github.com/kubernetes/enhancements/blob/4bc1288ebf599c39a74161294769689f713618f7/keps/sig-instrumentation/3077-contextual-logging/README.md#L97-L99)). Reasons given: users "are no longer forced to use klog", and "During unit testing, each test case can use its own logger to ensure that log output is associated with the test case." [S] (L111-116). On the choice: "An explicit logger parameter is suitable for functions which don't need a context and never will." [S] (L144-158). And not both: "The rationale for not using both context and an explicit logger parameter is the risk that the caller passes an updated logger which it didn't add to the context ... The logcheck linter will check for this." [S] (L160-167). klog keeps a fallback: `FromContext` "retrieves a logger set by the caller or, if not set, falls back to the program's global logger" [S] ([contextual.go L153-156](https://github.com/kubernetes/klog/blob/v2.140.0/contextual.go#L153-L156)). Tests use `ktesting.NewLogger(t, config)` [S] ([testinglogger.go L92](https://github.com/kubernetes/klog/blob/v2.140.0/ktesting/testinglogger.go#L92)).

**Enforcement.** This is the only linter-enforced rule found. `hack/logcheck.conf` turns checks on per package path, for example `structured k8s.io/kubernetes/pkg/kubelet/.*`, `contextual k8s.io/client-go/.*`, `contextual k8s.io/kube-scheduler/.*` [S] ([logcheck.conf L1-40](https://github.com/kubernetes/kubernetes/blob/v1.38.0/hack/logcheck.conf#L1-L40)). The linter runs as a golangci-lint plugin beside depguard and forbidigo [S] ([golangci.yaml L383-405](https://github.com/kubernetes/kubernetes/blob/v1.38.0/hack/golangci.yaml#L383-L405)). The rule: "contextual (disabled by default): None of the klog logging methods may be used. ... Instead, code should retrieve a logr.Logger from klog and log through that." [S] ([logcheck README L50-57](https://github.com/kubernetes-sigs/logtools/blob/v0.11.0/logcheck/README.md#L50-L57)). The KEP adds that it will "detect function signatures with both `context.Context` and `logr.Logger`" [S] (KEP L724-732). Note what it enforces: how to log, not that a package must not log.

**Metrics.** A global registry: `defaultRegistry = metrics.NewKubeRegistry()`, `MustRegister = defaultRegistry.MustRegister` [S] ([legacyregistry/registry.go L30-48](https://github.com/kubernetes/kubernetes/blob/v1.38.0/staging/src/k8s.io/component-base/metrics/legacyregistry/registry.go#L30-L48)). Test helpers: `CollectAndCompare`, `GatherAndCompare`, `NewFakeKubeRegistry` [S] ([testutil.go L52-145](https://github.com/kubernetes/kubernetes/blob/v1.38.0/staging/src/k8s.io/component-base/metrics/testutil/testutil.go#L52-L145)).

### Uber fx (typed events plus one sink) and zap

**Seam.** fx is the closest match to "typed events, one interface, one method" [S] ([fxevent/logger.go L23-27](https://github.com/uber-go/fx/blob/v1.24.0/fxevent/logger.go#L23-L27), [fxevent/event.go L28-51](https://github.com/uber-go/fx/blob/v1.24.0/fxevent/event.go#L28-L51)):

```go
// Logger defines interface used for logging.
type Logger interface {
	// LogEvent is called when a logging event is emitted.
	LogEvent(Event)
}

// Event defines an event emitted by fx.
type Event interface {
	event() // Only fxlog can implement this interface.
}
```

Events are structs: `OnStartExecuting`, `OnStartExecuted`, `Provided`, `Invoked`, `Started`, `Stopped`, `RollingBack`, and more [S]. The unexported method seals the set. There is a `NopLogger` [S] (logger.go L29-36). Adapters turn events into lines, for example `fxevent.ZapLogger` and `fxevent.ConsoleLogger` [S] ([app.go L183-204](https://github.com/uber-go/fx/blob/v1.24.0/app.go#L183-L204)).

**Passing.** An option at construction: `fx.WithLogger(func(logger *zap.Logger) fxevent.Logger {...})`. Events that fire before the logger exists are buffered and replayed: "logBuffer will buffer all messages until a logger has been initialized." [S] ([log.go L26-50](https://github.com/uber-go/fx/blob/v1.24.0/log.go#L26-L50)).

**Result from events? No.** The event carries the error and the error is returned as well: `app.log().LogEvent(&fxevent.Started{Err: err})`, then the function returns the error [S] ([app.go L662-670](https://github.com/uber-go/fx/blob/v1.24.0/app.go#L662-L670)).

**Tests.** "Spy is an Fx event logger that captures emitted events and/or logged statements. It may be used in tests of Fx logs." [S] ([spy.go L48-75](https://github.com/uber-go/fx/blob/v1.24.0/internal/fxlog/spy.go#L48-L75)). Tests assert on event types and fields: `spy.EventTypes()`, `spy.Events()[0].(*fxevent.Provided).OutputTypeNames` [S] ([app_test.go L114-122](https://github.com/uber-go/fx/blob/v1.24.0/app_test.go#L114-L122)).

**zap.** On globals: "Why include package-global loggers? Since so many other logging packages include a global logger, many applications aren't designed to accept loggers as explicit parameters. Changing function signatures is often a breaking change, so zap includes global loggers to simplify migration. Avoid them where possible." [S] ([FAQ.md L62-69](https://github.com/uber-go/zap/blob/v1.28.0/FAQ.md#L62-L69)). Tests: `observer.New(enab) (zapcore.Core, *ObservedLogs)` with `All()` and `FilterMessage` [S] ([observer.go L37-155](https://github.com/uber-go/zap/blob/v1.28.0/zaptest/observer/observer.go#L37-L155)).

### `net/http/httptrace`

**Seam.** A struct of optional funcs: "ClientTrace is a set of hooks to run at various stages of an outgoing HTTP request. Any particular hook may be nil. Functions may be called concurrently from different goroutines and some may be called after the request has completed or failed." [S] ([trace.go L69-79](https://github.com/golang/go/blob/go1.27.5/src/net/http/httptrace/trace.go#L69-L79)).

**Passing.** In the context: `WithClientTrace(ctx, trace)`; "HTTP client requests made with the returned context will use the provided trace hooks, in addition to any previous hooks registered with ctx." [S] ([L23-33](https://github.com/golang/go/blob/go1.27.5/src/net/http/httptrace/trace.go#L23-L33)). The blog post: "The tracing is scoped to the request's context and users should put a `*httptrace.ClientTrace` to the request context before they start a request." [S] ([go.dev/blog/http-tracing](https://go.dev/blog/http-tracing), Jaana Burcu Dogan, 2016-10-04).

**Result from events? No, and the doc says so.** On `GotConn`: "There is no hook for failure to obtain a connection; instead, use the error from Transport.RoundTrip." [S] ([trace.go L87-88](https://github.com/golang/go/blob/go1.27.5/src/net/http/httptrace/trace.go#L87-L88), `GotConn` field doc). This is the clearest first-party statement found that the result stays in the return value.

### `log/slog`

**Seam.** The design doc splits front end and back end: "`Logger` is the frontend, providing output methods"; "A `Handler` describes the logging backend. It handles log records produced by a `Logger`." [S] ([design/56345 L174-190](https://github.com/golang/proposal/blob/83ee2aaf9fdcc1a1cf4bb4d20216fc979635cf04/design/56345-structured-logging.md#L174-L190)). The interface has `Enabled(context.Context, Level) bool` and `Handle(ctx context.Context, r Record) error` [S] (L201-222). Other log packages are meant to plug in at the Handler: "for the other package to wrap its backend as a `slog.Handler`, so users could write code with the `slog` package's API but connect the results to an existing `logr.LogSink`" [S] (L873-889).

**Passing.** "There is a single, global default `Logger`", set with `SetDefault` [S] (L565-577). The context is passed to the handler, not used to carry the logger: "The context is passed to Handler.Enabled and Handler.Handle. Handlers sometimes need to retrieve values from a context, tracing spans being a prime example." [S] (L603-604). "It is recommended to pass a context to an output method if one is available." [S] (L1133-1148).

**Tests.** `testing/slogtest` tests a Handler against the spec: `TestHandler(h slog.Handler, results func() []map[string]any) error` [S] ([slogtest.go L248-267](https://github.com/golang/go/blob/go1.27.5/src/testing/slogtest/slogtest.go#L248-L267)). It is not a recorder for asserting on an application's log lines [I].

**Result from events?** No. One-way.

### OpenTelemetry Go

**Seam: API vs SDK.** "The provided API is used to instrument code and measure data about that code's performance and operation. The measured data, by default, is not processed or transmitted anywhere." [S] ([doc.go](https://github.com/open-telemetry/opentelemetry-go/blob/v1.48.0/doc.go)). The docs for library authors: "OpenTelemetry API is a set of abstractions and non-operational implementations. Unless your application imports the OpenTelemetry SDK, your instrumentation does nothing", under the heading "Libraries should only use the OpenTelemetry API" [S] ([libraries.md L100-106](https://github.com/open-telemetry/opentelemetry.io/blob/f12d5c6d1b966713de91ecc3b39a478e6b897481/content/en/docs/concepts/instrumentation/libraries.md#L100-L106)).

**Passing.** Both ways are allowed: "Libraries might allow applications to pass instances of `TracerProvider` to facilitate dependency injection and ease of testing, or obtain it from global `TracerProvider`." [S] (libraries.md L131-134). The Go global: "GetTracerProvider returns the registered global trace provider. If none is registered then an instance of NoopTracerProvider is returned." [S] ([trace.go L19-20](https://github.com/open-telemetry/opentelemetry-go/blob/v1.48.0/trace.go#L19-L20)).

**Logs.** [S] ([log/logger.go L19-32](https://github.com/open-telemetry/opentelemetry-go/blob/v1.48.0/log/logger.go#L19-L32)):

```go
type Logger interface {
	embedded.Logger
	Emit(ctx context.Context, record Record)
	Enabled(ctx context.Context, param EnabledParameters) bool
}
```

Its stated purpose is narrow: "The Logs API is provided for logging library authors to build log appenders, which use this API to bridge between existing logging libraries and the OpenTelemetry log data model." It "can also be directly called" by libraries and applications [S] ([logs/api.md L31-38](https://github.com/open-telemetry/opentelemetry-specification/blob/0600e6cfbf0b01174c853d478395bc1a099547fa/specification/logs/api.md#L31-L38)). The Go package says the same: "This package can be used to create bridges between existing logging libraries and OpenTelemetry." [S] ([log/doc.go](https://github.com/open-telemetry/opentelemetry-go/blob/v1.48.0/log/doc.go)).

**Short-lived CLIs.** The periodic reader's defaults are `defaultTimeout = time.Millisecond * 30000` and `defaultInterval = time.Millisecond * 60000` [S] ([periodic_reader.go L23-24](https://github.com/open-telemetry/opentelemetry-go/blob/v1.48.0/sdk/metric/periodic_reader.go#L23-L24)); the spec gives the same default ("The default value is 60000 (milliseconds)") [S] ([metrics/sdk.md L1617-1618](https://github.com/open-telemetry/opentelemetry-specification/blob/0600e6cfbf0b01174c853d478395bc1a099547fa/specification/metrics/sdk.md#L1617-L1618)). "ForceFlush flushes pending telemetry." "Shutdown flushes pending telemetry and then stops the export pipeline." [S] (periodic_reader.go L369-372, L400-403). A process that exits before 60 s without calling one of them exports nothing from this reader [I].

**Tests.** `tracetest.NewSpanRecorder()` with `Started()` and `Ended()` [S] ([recorder.go L14-88](https://github.com/open-telemetry/opentelemetry-go/blob/v1.48.0/sdk/trace/tracetest/recorder.go#L14-L88)); `logtest.NewRecorder()` with `Result() Recording` [S] ([logtest/recorder.go L56-162](https://github.com/open-telemetry/opentelemetry-go/blob/v1.48.0/log/logtest/recorder.go#L56-L162)).

**Result from events?** No. One-way.

### Prometheus `client_golang`

**Seam and passing.** A global default with an opt-out: "DefaultRegisterer and DefaultGatherer ... This approach to keep default instances as global state mirrors the approach of other packages in the Go standard library. ... Users who want to avoid global state altogether should not use the convenience functions and act on custom instances instead." [S] ([registry.go L43-53](https://github.com/prometheus/client_golang/blob/v1.25.0/prometheus/registry.go#L43-L53)). Uses for custom registries: "You can avoid global state ... You can use separate registries for testing purposes." [S] ([doc.go L172-183](https://github.com/prometheus/client_golang/blob/v1.25.0/prometheus/doc.go#L172-L183)).

The guide for client-library authors takes the opposite side from go-kit: metrics "should be primarily used as file-static variables, that is, global variables defined in the same file as the code they're instrumenting. ... Users shouldn't have to worry about plumbing their metrics throughout their code" [S] ([writing_clientlibs.md L95-102](https://github.com/prometheus/docs/blob/2397028e2a89442aa38efd02d61b3c7cdff32b96/docs/instrumenting/writing_clientlibs.md#L95-L102)). It also requires an opt-out "for use in batch jobs and unittests" [S] (L104-107). The `promauto` package doc names the cost of global registration: "simply importing another package can trigger a panic", and ends "Enjoy promauto responsibly!" [S] ([promauto/auto.go L126-160](https://github.com/prometheus/client_golang/blob/v1.25.0/prometheus/promauto/auto.go#L126-L160)).

**Tests.** The `testutil` doc warns: "it's a common mistake to mostly test the instrumentation library instead of your own code. Rather than verifying that a prometheus.Counter's value has changed as expected ... it is in general more robust and more faithful to the concept of unit tests to use mock implementations of the prometheus.Counter and prometheus.Registerer interfaces that simply assert that the Add or Register methods have been called with the expected arguments. However, this might be overkill in simple scenarios." [S] ([testutil.go L14-40](https://github.com/prometheus/client_golang/blob/v1.25.0/prometheus/testutil/testutil.go#L14-L40)). Helpers: `ToFloat64`, `CollectAndCompare`, `GatherAndCompare` [S].

**Short-lived jobs.** "Batch jobs are distinguished by the fact that they do not run continuously, which makes scraping them difficult. The key metric of a batch job is the last time it succeeded. ... These are all gauges, and should be pushed to a PushGateway." [S] ([instrumentation.md L61-72](https://github.com/prometheus/docs/blob/2397028e2a89442aa38efd02d61b3c7cdff32b96/docs/practices/instrumentation.md#L61-L72)). With a limit: "Usually, the only valid use case for the Pushgateway is for capturing the outcome of a service-level batch job"; for jobs tied to a machine, use the Node Exporter's textfile collector [S] ([pushing.md](https://github.com/prometheus/docs/blob/2397028e2a89442aa38efd02d61b3c7cdff32b96/docs/practices/pushing.md)). The Go API is `push.New(url, job).Gatherer(myRegistry).Push()` [S] ([push.go L14-35](https://github.com/prometheus/client_golang/blob/v1.25.0/prometheus/push/push.go#L14-L35)).

### go-kit, and the posts by Cheney and Bourgon

**go-kit seams.** `type Logger interface { Log(keyvals ...interface{}) error }` [S] ([go-kit/log log.go L5-12](https://github.com/go-kit/log/blob/v0.2.1/log.go#L5-L12)). `Counter{With(labelValues ...string) Counter; Add(delta float64)}`, `Gauge`, `Histogram` [S] ([metrics.go L3-25](https://github.com/go-kit/kit/blob/v0.13.0/metrics/metrics.go#L3-L25)).

**go-kit on passing.** "Metrics are dependencies, and should be passed to the components that need them in the same way you'd construct and pass a database handle, or reference to another component. Metrics should *not* be created in the global scope. Instead, instantiate metrics in your func main" and "Write your components to take the metrics they will use as parameters to their constructors. Use the interface types, not the concrete types." [S] ([metrics/doc.go L41-56](https://github.com/go-kit/kit/blob/v0.13.0/metrics/doc.go#L41-L56)).

**Bourgon.** "Loggers are dependencies, just like references to other components, database handles, commandline flags, etc." and "metrics are dependencies, too!" [S] ([Go best practices, six years in](https://peter.bourgon.org/go-best-practices-2016/), 2016). "tl;dr: magic is bad; global state is magic → no package level vars; no func init" [S] ([A theory of modern Go](https://peter.bourgon.org/blog/2017/06/09/theory-of-modern-go.html), 2017-06-09). On the cost he claims is small: "programming in this way is not noticeably slower or more tedious than using global variables to shrink function definitions" [S] (same post).

**Cheney on the seam.** Against `var log = mylogger.GetLogger(...)` at package level: "tight coupling between package foo and package mylogger". The fix is a field plus a consumer-declared interface: "this can be remedied by the consumer of the logger type declaring its own interface for the behaviour it expects", for example `type logger interface { Printf(string, ...interface{}) }`. And: "Logging is a cross cutting concern, but the anti patterns associated with it also apply to other common areas like metrics, telemetry, and auditing." [S] ([The package level logger anti pattern](https://dave.cheney.net/2017/01/23/the-package-level-logger-anti-pattern), 2017-01-23).

**Cheney on log vs return.** "You should never be logging anything at error level because you should either handle the error, or pass it back to the caller." And: "Don't log at fatal level, prefer instead to return an error to the caller." [S] ([Let's talk about logging](https://dave.cheney.net/2015/11/05/lets-talk-about-logging), 2015-11-05). This is a first-party statement that facts the caller needs belong in the return value.

### "Domain-Oriented Observability" (Pete Hodgson, martinfowler.com, 2019-04-09)

Not Go-specific. It names the patterns [S] ([article](https://martinfowler.com/articles/domain-oriented-observability.html)):

- **Domain Probe.** "A Domain Probe presents a high-level instrumentation API that is oriented around domain semantics, encapsulating the low-level instrumentation plumbing". Domain code reports "Domain Observations" to the probe "rather than working directly in the technical domain of writing log entries or tracking analytics events".
- **Event-based variant.** "Rather than the domain object making a direct method call, it instead emits Domain Observation events (which we'll call Announcements)". Monitors registered with an announcer turn them into logs and metrics. "These Monitor classes are performing the same work as our Domain Probe did earlier, we've just rearranged where that implementation lives." The gain named: one Monitor per instrumentation system instead of one probe that knows them all.
- **Nothing in the core (AOP).** "I'd counsel caution here." "The fundamental issue is that AOP works at the level of source code, but the granularity of Domain Observability does not exactly line up with the granularity of our code." It "can become somewhat "magical"", and testing is "a lot less straightforward".
- **Tests.** The domain test asserts that the probe was called with the right context; a separate test of the probe asserts on the log line and the metric.

In the whole article observations flow one way, from domain code to monitors. No example reads an announcement back to build a result [S for the examples; that none exists is my reading].

## 3. Results from events, or events beside results?

### A result or summary IS built from the event path

| Project | What rides on the event path | Mechanism | Sync? | What stays a return value |
|---|---|---|---|---|
| Terraform | apply summary ("N added, N changed, N destroyed"), human and JSON | `countHook` in the view layer, registered as a `terraform.Hook` | sync | exit status (`op.Result`), state, plan, plan summary |
| Pulumi engine | `ResourceChanges` (op counts) | counted in `OnResourceStepPost`, then returned **and** emitted as `SummaryEvent` | sync callback; event channel async | plan, error |
| Pulumi Automation API | `PreviewResult.ChangeSummary` | tails the child's `--event-log`, takes the one `SummaryEvent`, fails on zero or two | async, waits for stream end | stdout, stderr, exit code |
| docker CLI `build` | image ID, build error | aux message and error message in the JSON stream | sync read loop | nothing else: the stream is the only channel |
| buildx | warnings in the metadata file and the closing summary; the printer's error | printer goroutine consumes `SolveStatus` | async; `printer.Wait()` drains first | `SolveResponse` (image digest etc.) |
| golangci-lint | exit codes `ErrorWasLogged` and `WarningInTest`; `Report` in JSON output | `report.LogWrapper` decorates the logger | sync | issues, the run's own error |
| Hugo | build error "logged %d error(s)" | counting handler in the logger | sync | build errors from the build itself |
| cmd/go | process exit status | `Printer.Errorf` and `base.Errorf` call `base.SetExitStatus` | sync | most errors inside packages |
| restic | exit status `ErrInvalidSourceData` | `arch.Error` callback sets `success = false` | sync | snapshot, ID, summary, fatal error |
| go/analysis, go/types | diagnostics; the full error list | `Pass.Report`, `Config.Error` | sync | fact results for other analyzers; the first error |

### Events are kept beside results

| Project | Evidence |
|---|---|
| net/http/httptrace | "There is no hook for failure to obtain a connection; instead, use the error from Transport.RoundTrip." |
| BuildKit `Solve` | returns `*SolveResponse`; status goes to a separate channel |
| fx | `Started{Err: err}` is emitted and the same `err` is returned |
| restic summary | returned by `Snapshot` since PR #4705; before that the UI built it from callbacks |
| Terraform plan | summary counted from the returned plan |
| Kubernetes events | queued and dropped when full |
| gopls `internal/event`, slog, OpenTelemetry, Prometheus, x/telemetry, runtime/trace, klog, zap, go-kit | one-way APIs; no read-back path in the emit interface |

### Patterns in the evidence

- **Synchronous or drained.** Every in-process case above is a direct call in the caller's goroutine. The asynchronous cases wait for the stream to end before they read: buildx (`printer.Wait()`), Pulumi's Automation API (`<-eventsDone`), and Pulumi's display ("we can safely use the counts as all resource events have finished at this point") [S].
- **The collector sits at the edge.** In Terraform, golangci-lint, restic and buildx the code that collects is in the command or view layer. The core only emits. In Pulumi the collector (`updateActions`) is inside the engine, and it also returns the value [S].
- **What rides on events is secondary.** Counts, a summary line, warnings, a "something was logged" flag. No project examined returns its primary verdict only through an in-process event; docker `build` does, but across a process boundary where the stream is the only channel [S for each case; the generalisation is I].
- **Missing or doubled events are checked in one place only.** Pulumi's Automation API fails on zero or two summary events. The docker CLI fails on a missing image ID. No such check was seen in the other cases [S for the two; absence elsewhere is I].
- **Typed vs text.** Terraform, Pulumi, restic and docker pass typed values. golangci-lint and Hugo derive the result from log calls (a formatted string, a count by level). cmd/go reads one fact ("no tests to run") from output text [S].
- **Hooks that decide.** Terraform's hooks return `HookAction` and can halt. Pulumi's step callbacks return errors that fail the step. restic's `Error` callback decides whether the backup goes on. In these projects the "event" interface is also a control seam [S].

### Trade-offs the projects state themselves

- Pulumi: "Step application errors are recorded by the OnResourceStepPost callback. This is confusing, but it means that at this level we shouldn't be logging any errors that came from there." ([step_executor.go L449-450](https://github.com/pulumi/pulumi/blob/v3.283.0/pkg/resource/deploy/step_executor.go#L449-L450))
- golangci-lint: "it's a case e.g. when typecheck linter couldn't parse and error and just logged it" (why the exit code reads the log; [run.go L479](https://github.com/golangci/golangci-lint/blob/v2.16.0/pkg/commands/run.go#L479))
- restic: commit title "archiver: refactor summary collection from ui into the archiver" ([a59f654f](https://github.com/restic/restic/commit/a59f654fa68dfe5b1a186b1fb81265ba8268c623)). No rationale text beyond the title and the PR title was read.
- httptrace: "use the error from Transport.RoundTrip."
- x/tools: "The exporter is called synchronously from the event call site, so it should return quickly so as not to hold up user code."
- restic: "CompleteItem may be called asynchronously from several different goroutines!"
- cmd/go: "test2json reports that a test passes unless "FAIL" is printed at the beginning of a line" (a fact derived from text can be wrong).
- Cheney: "you should either handle the error, or pass it back to the caller."
- Bourgon, on the cost of the other road: explicit dependencies are "not noticeably slower or more tedious than using global variables to shrink function definitions".
- Hodgson: the event-based design has a "more decoupled nature"; fully hidden instrumentation "can become somewhat "magical" and difficult to understand".

No source examined uses the words "orchestration" or "choreography" for this choice.

## 4. What is agreed, what is not, what is not verified

### Agreed across sources

- A default that does nothing. Every seam has one: `NilHook`, `NopLogger`, `noOpWriter`, nil funcs, no exporter set, no-op provider, telemetry mode "off" [S].
- Core code does not import a backend. It calls an interface or function owned by the core or by a thin API package; adapters are wired at the edge (fx `WithLogger`, Terraform `view.Hooks()`, restic's command, OpenTelemetry SDK, slog `Handler`) [S].
- Tests record in memory and assert on what was emitted. Where events are typed, tests assert on types and fields (fx, Pulumi, Terraform). Where they are strings, tests match substrings (Kubernetes `FakeRecorder`) [S].
- The primary result and the error stay in return values, in every project where both exist in one process [S per project; the generalisation is I].

### Not agreed

- **Global or injected.** No globals: Cheney, Bourgon, go-kit ("Metrics should *not* be created in the global scope"). Globals by design: Prometheus's client-library guide ("file-static variables"), x/telemetry counters, x/tools `SetExporter`, cmd/go. Both, with a preference: OpenTelemetry (inject or global), zap ("Avoid them where possible"), Prometheus `client_golang` (default registry, or custom to "avoid global state"), slog (default logger and explicit `Logger` values).
- **Context value or parameter.** Context: httptrace, BuildKit `progress`, runtime/trace, x/tools labels. Either, never both: Kubernetes KEP-3077. Field or parameter only: Terraform, Pulumi, restic, fx, go-kit. slog passes the context to the handler but does not carry the logger in it.
- **Typed events or log lines.** Typed: fx, Pulumi, Terraform, restic, BuildKit. Key-value records: slog, OpenTelemetry, go-kit, x/tools. Formatted strings: golangci-lint, Hugo, Kubernetes events (with a machine-readable `reason`).
- **Whether a summary may be built from events.** Terraform, buildx, golangci-lint and Hugo do it today. restic stopped doing it for the summary. Pulumi does both at once.
- **How to test metrics.** Prometheus's `testutil` offers value checks and in the same doc calls mock-based call assertions "more robust".

### Not verified or not examined

- `database/sql` and its drivers: not examined.
- Mage, Task, ko, GoReleaser: not examined. Hugo was examined only for its logger and the build's error count.
- Docker's `jsonmessage` package itself (moby): only its use in docker/cli `build` was read.
- Terraform: no design doc or maintainer statement on why the apply summary comes from a hook was looked for. The "why" is unknown.
- restic PR #4705: only the commit titles, the PR title and the diff were read, not the discussion. The reason for the move is my inference.
- buildx: that `printer.Wait()` always runs before `printer.Warnings()` is read was checked for `runBuild` only (the deferred call in `runBuildWithOptions`), not for bake or other callers.
- gopls: no design doc on the future of `internal/event` was found or read. The direction is inferred from two commits. `golang.org/x/exp/event` was read at its package doc only.
- `x/telemetry`: that no flush is needed at exit is inferred from the mmap design; the write path in `internal/counter` was not traced line by line.
- slog proposal: the GitHub discussion (golang/go#56345) was not read, only the design doc. The doc does not state a rule on putting a `Logger` into a context in the sections read.
- OpenTelemetry: the website and spec files were fetched from `main` and are linked at the head commit of that day; line numbers were taken from the fetched copies.
- Kubernetes: only one test file was read as an example of asserting on `FakeRecorder` events. How common that is was not measured.
- "Not examined" in the test column of the comparison table means the project's tests for that seam were not opened.
- Absence claims ("none found" for enforcement, "no project returns its primary verdict only through events") cover only the files cited here.
