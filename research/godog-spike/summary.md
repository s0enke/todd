# godog spike: measured results

go version go1.26.10 linux/amd64; github.com/cucumber/gherkin/go/v42 v42.0.0; github.com/cucumber/godog v0.16.0; github.com/cucumber/messages/go/v34 v34.2.0

| stage | exit | wall s (host) | package s (go test) | top-level tests | leaf tests | pass | fail | skip |
|---|---|---|---|---|---|---|---|---|
| 1-original | 0 | 34 | 32.865 | 21 | 214 | 214 | 0 | 0 |
| 2-godog | 0 | 38 | 36.691 | 6 | 260 | 259 | 0 | 1 |
| 3-failing | 1 | 1 | 0.487 | 1 | 2 | 0 | 2 | 0 |
| 4-run-one-godog | 0 | 2 | 0.793 | 1 | 1 | 1 | 0 | 0 |
| 4-run-one-original | 0 | 2 | 1.158 | 1 | 1 | 1 | 0 | 0 |
| P-original | 0 | 155 | 4.713 | 1 | 2 | 2 | 0 | 0 |
| P-godog | 0 | 11 | 3.874 | 1 | 2 | 2 | 0 | 0 |

## Corpus: original against port, per scenario

| original | port | scenarios original | scenarios port | same result | differ | only original | only port |
|---|---|---|---|---|---|---|---|
| `TestCorpus/toy/<id>` | `TestGodogCorpus/<id>` | 119 | 119 | 119 | 0 | 0 | 0 |
| `TestCheckpointCorpus/toy/<id>` | `TestGodogCheckpointCorpus/<id>` | 73 | 119 | 73 | 0 | 0 | 46 |

`TestCorpusWithoutRepository`: pass; `TestGodogCorpusWithoutRepository`: pass; `TestGodogFeaturesCarryTheCatalogue`: pass

## Plumbing and e2e: original against port

| original test | result | port subtest(s) | result |
|---|---|---|---|
| `TestResultPrintsTheClassifiedResult/green` | pass | `TestGodogE2E/todd_result_prints_the_classified_test_result_and_leaves_the_project_alone` | pass |
| `TestCheckJudgesOneFileChange/test_ends_green_from_red` | pass | `TestGodogE2E/todd_check_judges_one_file_change_whose_new_content_comes_on_stdin` | pass |
| `TestCheckTreeJudgesTheWorkingTree/tree_red` | pass | `TestGodogE2E/todd_check-tree_judges_the_working_tree_against_a_base` | pass |
| `TestCheckTreeJudgesTheStagedTree` | pass | `TestGodogE2E/todd_check-tree_judges_the_staged_tree,_not_the_unstaged_edits` | pass |
| `TestProjectHooksMatchPluginHooks` | pass | `TestGodogE2E/the_project_hooks_are_the_plugin_hooks,_except_for_the_timeouts` | pass |
| `TestPreHookBlocksOnFailure` | pass | `TestGodogE2E/a_pre_hook_that_fails_or_times_out_blocks_the_edit` | pass |
| `TestGuardBuildsAtInstall` | pass | `TestGodogE2E/the_guard_builds_its_image_at_make_install,_not_before_every_run` | pass |
| `TestProdEditDeniedWhileAllTestsPass` | pass | `TestGodogE2E/a_production_edit_on_green_that_breaks_its_test_is_denied` | pass |
| `TestOverImplementedEditDeniedThroughHook` | pass | `TestGodogE2E/a_production_edit_on_red_that_adds_code_no_test_demands_is_denied` | pass |
| `TestProdEditAllowedWhileAmber` | pass | `TestGodogE2E/a_production_edit_passes_while_the_test_file_does_not_build` | pass |
| `TestTestEditThroughHook/ends_green,_no_mutant_lost` | pass | `TestGodogE2E/a_test_edit_that_ends_green_and_loses_no_mutant_is_a_refactor` | pass |
| `TestTestEditThroughHook/ends_green,_a_mutant_lost` | pass | `TestGodogE2E/a_test_edit_that_ends_green_and_loses_a_mutant_is_denied` | pass |
| `TestExecPrefixWrapsTheTestCommand/prefix_is_used` | pass | `TestGodogE2E/TODD_EXEC_is_put_in_front_of_the_test_command` | pass |
| `TestFailsClosed/go_test_cannot_run` | pass | `TestGodogE2E/the_hook_fails_closed_when_go_test_cannot_run` | pass |
| `TestHookGoneStopsTheCheck/<row>` | pass | `TestGodogE2E/the_check_stops_when_the_client's_group_is_killed`<br>`TestGodogE2E/the_check_stops_when_the_sh_is_killed`<br>`TestGodogE2E/the_check_stops_when_todd_gets_SIGTERM` | pass<br>pass<br>pass |
| `TestOverImplementedMutantsRunOnlyTheTestsThatRanTheirCode` | pass | `TestGodogE2E/a_production_edit's_mutants_run_only_the_tests_that_ran_their_code` | pass |
| `TestProdEditTwiceReusesMutationReports` | pass | `TestGodogE2E/the_same_production_edit_checked_twice_reuses_the_mutation_reports` | pass |
| `TestCheckTreePicksPHP/<name>` | pass | `TestGodogE2EPHP/check-tree_with_dieter_only`<br>`TestGodogE2EPHP/check-tree_with_every_suite` | pass<br>pass |

## Stage 3: the failure report

exit 1; the same run as text: `3-failing-v.txt`

`TestGodogFailingScenario`: fail

```
=== RUN   TestGodogFailingScenario
Feature: failing on purpose

  Scenario: amber/missing-function               # features/failing/failing.feature:8
    When test calls a missing function           # godog_corpus_test.go:363 -> *corpusWorld
    Then todd allows it with cause "red"         # godog_corpus_test.go:364 -> *corpusWorld
    got allow "amber", want allow "red" (reason "")

    And the tests are then "amber/compile-error" # godog_corpus_test.go:365 -> *corpusWorld
    When stub returns a literal                  # godog_corpus_test.go:363 -> *corpusWorld
    Then todd allows it with cause "amber"       # godog_corpus_test.go:364 -> *corpusWorld
    And the tests are then "red"                 # godog_corpus_test.go:365 -> *corpusWorld

  Scenario: amber/two-stubs               # features/failing/failing.feature:19
    When test calls two missing functions # godog_corpus_test.go:363 -> *corpusWorld
    Then the moon is full

--- Failed steps:

  Scenario: amber/missing-function # features/failing/failing.feature:8
    Then todd allows it with cause "red" # features/failing/failing.feature:12
      Error: got allow "amber", want allow "red" (reason "")



2 scenarios (1 failed, 1 undefined)
8 steps (2 passed, 1 failed, 1 undefined, 4 skipped)
93.944637ms

You can implement step definitions for undefined steps with these snippets:

func theMoonIsFull() error {
	return godog.ErrPending
}

func InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^the moon is full$`, theMoonIsFull)
}

    godog_world_test.go:153: godog suite failing: status 1
--- FAIL: TestGodogFailingScenario (0.10s)
```

`TestGodogFailingScenario/amber/missing-function`: fail

```
=== RUN   TestGodogFailingScenario/amber/missing-function
    suite.go:640: got allow "amber", want allow "red" (reason "")
--- FAIL: TestGodogFailingScenario/amber/missing-function (0.09s)
```

`TestGodogFailingScenario/amber/two-stubs`: fail

```
=== RUN   TestGodogFailingScenario/amber/two-stubs
    suite.go:640: step is undefined: the moon is full
--- FAIL: TestGodogFailingScenario/amber/two-stubs (0.09s)
```

## Stage 4: -run with one scenario

- 4-run-one-godog (exit 0): `TestGodogCorpus` pass, `TestGodogCorpus/amber/missing-function` pass
- 4-run-one-original (exit 0): `TestCorpus` pass, `TestCorpus/toy/amber/missing-function` pass

godog's own output for that run: `4-run-one-godog-v.txt`

## Stage 5: coverage of the corpus runs (-coverpkg=./...)

- original: 3350 of 4797 statements covered (69.8 %)
- port: 3328 of 4797 statements covered (69.4 %)
- blocks only the original covers: 12; only the port: 0

## Stage R: rf and gopls

| case | exit | lines of stdout (the diff) | first line of stderr |
|---|---|---|---|
| R0-rf-first-on-path | 2 | 0 | panic executing:  |
| R0-tools-on-path | 0 | - |  |
| R1-rf-mv-from-todd_test | 1 | 0 | rf: gitRepo not found |
| R2-rf-export-and-mv | 1 | 0 | internal/toddtest/toddtest.go: refactoring diverged |
| R3-gopls-extract-function | 0 | 43 |  |
| R4a-gopls-extract-write | 0 | 0 |  |
| R4b-gopls-rename-extracted | 0 | 15 |  |
| R5-gopls-rename-helper | 0 | 22 |  |
| R6a-rf-rename-in-test-file | 0 | 24 |  |
| R6b-rf-mv-from-test-file | 0 | 62 |  |
| R6c-rf-mv-to-non-test-file | 1 | 0 | internal/fixture/fixture.go: refactoring diverged |
| R6d-rf-mv-written | 0 | 0 |  |
| R6e-vet-after-R6d | 1 | - | # github.com/s0enke/todd/internal/check |
| R6f-rf-mv-to-non-test-file-same-package | 0 | 54 |  |
| R7a-rf-chain-check | 1 | 0 | internal/fixture/fixture.go: refactoring diverged |
| R7b-vet-after-R7a | 0 | - |  |
| R8a-rf-chain-root | 1 | 0 | internal/toddtest/toddtest.go: refactoring diverged |
| R8b-vet-after-R8a | 0 | - |  |

