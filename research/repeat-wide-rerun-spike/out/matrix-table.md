| # | edit | before | after | verdict (cause) | proven map saved | check 2 picks from | units check 2: off / r3 | verdicts equal | full run agrees | decision | agrees? |
|---|---|---|---|---|---|---|---|---|---|---|---|
| P07 | production | green | amber/compile-error | allow (amber) | no (no complete coverage run) | last green (last green 3, proven [3]) | whole package (ran 3) / whole package (ran 3) | yes; check 2 allow refactor; record moved no, yes | yes (proven map of the tree) | ADR 0011 | agrees (no run, nothing saved) |
| P09 | production | green | amber/timeout | deny (refactor-breaks-tests) | no (no complete coverage run) | last green (last green 3, proven [3]) | whole package (ran 3) / whole package (ran 3) | yes; check 2 allow refactor; record moved no, yes | yes (proven map of the tree) | Q88/Q98 (an amber run stores nothing), Q96 (early return) | agrees |
| P01 | production | green | green | allow (refactor) | yes | last green (last green 1, proven [1, 3]) | 1 (ran 1) / 1 (ran 1) | yes; check 2 allow refactor; record moved yes, yes | yes (proven map of the tree) | ADR 0011 (the record moves) | agrees (the proven map is the last green's tree) |
| P02 | production | green | green | allow (refactor) | yes | last green (last green 1, proven [1, 2]) | 1 (ran 1) / 1 (ran 1) | yes; check 2 allow refactor; record moved yes, yes | yes (proven map of the tree) | ADR 0011 (the record moves) | agrees (the proven map is the last green's tree) |
| P03 | production | green | green | deny (untested-change) | yes | proven (last green 3, proven [0, 3]) | whole package (ran 3) / 0 (ran 0) | yes; check 2 deny untested-change; record moved no, no | yes (proven map of the tree) | #1419, ADR 0007/Q64, Q96, ADR 0011 (record stays) | agrees, extends ("green maps only", "map of the last green") |
| P04 | production | green | green | deny (untested-change) | yes | last green (last green 1, proven [3, 1]) | 1 (ran 3) / 1 (ran 1) | yes; check 2 allow refactor; record moved no, yes | yes (proven map of the tree) | #1419, ADR 0007/Q64, Q96, ADR 0011 (record stays) | agrees, extends ("green maps only", "map of the last green") |
| P05 | production | green | red | deny (refactor-breaks-tests) | yes | proven (last green 3, proven [1, 3]) | whole package (ran 3) / 1 (ran 1) | yes; check 2 allow refactor; record moved no, yes | yes (proven map of the tree) | #1419, ADR 0007/Q64, Q96, ADR 0011 (record stays) | agrees, extends ("green maps only", "map of the last green") |
| P06 | production | green | red | allow (removal) | yes | last green (last green 2, proven [2, 2]) | 2 (ran 2) / 2 (ran 2) | yes; check 2 allow red; record moved no, no | yes (proven map of the tree, failing test_sub) | #1419, ADR 0007/Q64, Q96, ADR 0011 (record stays) | agrees, extends ("green maps only", "map of the last green") |
| P08 | production | green | red | deny (refactor-breaks-tests) | yes | proven (last green 3, proven [1, 3]) | whole package (ran 3) / 1 (ran 1) | yes; check 2 allow refactor; record moved no, yes | yes (proven map of the tree) | #1419, ADR 0007/Q64, Q96, ADR 0011 (record stays) | agrees, extends ("green maps only", "map of the last green") |
| P10 | production | green | run failed | deny (todd-error) | no (no complete coverage run) | last green (last green 3, proven [3]) | whole package (ran 3) / whole package (ran 3) | yes; check 2 allow refactor; record moved no, yes | yes (proven map of the tree) | Q88/Q98 (an amber run stores nothing), Q96 (early return) | agrees |
| P16 | production | red | amber/compile-error | deny (breaks-build) | no (no complete coverage run) | last green (last green 3, proven [3]) | whole package (ran 4) / whole package (ran 4) | yes; check 2 allow red; record moved no, no | yes (proven map of the tree, failing test_abs) | ADR 0011 | agrees (no run, nothing saved) |
| P25 | production | red | amber/timeout | allow (red) | no (no complete coverage run) | no choice | no choice (ran 0) / no choice (ran 0) | yes; check 2 deny amber/timeout; record moved no, no | yes (chosen units only, failing test_abs) | Q88/Q98 (an amber run stores nothing), Q96 (early return) | agrees |
| P11 | production | red | green | allow (red) | yes | last green (last green 1, proven [1, 3]) | 1 (ran 1) / 1 (ran 1) | yes; check 2 allow refactor; record moved yes, yes | yes (proven map of the tree) | ADR 0011 (the record moves) | agrees (the proven map is the last green's tree) |
| P12 | production | red | green | allow (red) | yes | last green (last green 1, proven [1, 3]) | 1 (ran 1) / 1 (ran 1) | yes; check 2 allow refactor; record moved yes, yes | yes (proven map of the tree) | ADR 0011 (the record moves) | agrees (the proven map is the last green's tree) |
| P13 | production | red | green | deny (over-implemented) | yes | proven (last green 3, proven [0, 3]) | whole package (ran 4) / 0 (ran 0) | yes; check 2 allow red; record moved no, yes | yes (chosen units only) | #1419, ADR 0007/Q64, Q96, ADR 0011 (record stays) | agrees, extends ("green maps only", "map of the last green") |
| P14 | production | red | red | allow (red) | yes | proven (last green 3, proven [2, 3]) | whole package (ran 4) / 2 (ran 2) | yes; check 2 allow red; record moved no, no | yes (proven map of the tree, failing test_abs) | #1419, ADR 0007/Q64, Q96, ADR 0011 (record stays) | agrees, extends ("green maps only", "map of the last green") |
| P15 | production | red | red | deny (breaks-passing-test) | yes | proven (last green 3, proven [2, 3]) | whole package (ran 4) / 2 (ran 2) | yes; check 2 allow red; record moved no, no | yes (proven map of the tree, failing test_abs) | #1419, ADR 0007/Q64, Q96, ADR 0011 (record stays) | agrees, extends ("green maps only", "map of the last green") |
| P17 | production | red | red | deny (breaks-passing-test) | yes | proven (last green 3, proven [2, 3]) | whole package (ran 4) / 2 (ran 2) | yes; check 2 allow red; record moved no, no | yes (proven map of the tree, failing test_abs) | #1419, ADR 0007/Q64, Q96, ADR 0011 (record stays) | agrees, extends ("green maps only", "map of the last green") |
| P18 | production | red | red | allow (removal) | yes | last green (last green 3, proven [3, 3]) | 3 (ran 3) / 3 (ran 3) | yes; check 2 allow red; record moved no, no | yes (proven map of the tree, failing test_abs,test_sub) | #1419, ADR 0007/Q64, Q96, ADR 0011 (record stays) | agrees, extends ("green maps only", "map of the last green") |
| P19 | production | amber/compile-error | amber/compile-error | allow (amber) | no (no complete coverage run) | last green (last green 3, proven [3]) | whole package (ran 4) / whole package (ran 4) | yes; check 2 allow amber; record moved no, no | yes (proven map of the tree, failing test_neg) | ADR 0011 | agrees (no run, nothing saved) |
| P26 | production | amber/compile-error | amber/timeout | deny (amber/timeout) | no (no complete coverage run) | last green (last green 3, proven [3]) | whole package (ran 4) / whole package (ran 4) | yes; check 2 allow amber; record moved no, no | yes (proven map of the tree, failing test_neg) | Q88/Q98 (an amber run stores nothing), Q96 (early return) | agrees |
| P24 | production | amber/zero-tests | amber/zero-tests | deny (amber/zero-tests) | no (no complete coverage run) | no choice | no choice (ran 0) / no choice (ran 0) | yes; check 2 deny amber/zero-tests; record moved no, no | yes (chosen units only) | Q88/Q98 (an amber run stores nothing), Q96 (early return) | agrees |
| P21 | production | amber/compile-error | green | deny (amber-passes) | yes | proven (last green 3, proven [1, 3]) | whole package (ran 4) / 1 (ran 1) | yes; check 2 allow amber; record moved no, no | yes (proven map of the tree, failing test_neg) | #1419, ADR 0007/Q64, Q96, ADR 0011 (record stays) | agrees, extends ("green maps only", "map of the last green") |
| P22 | production | amber/compile-error | green | allow (refactor) | yes | last green (last green 1, proven [1, 2]) | 1 (ran 1) / 1 (ran 1) | yes; check 2 allow refactor; record moved yes, yes | yes (proven map of the tree) | ADR 0011 (the record moves) | agrees (the proven map is the last green's tree) |
| P23 | production | amber/compile-error | green | allow (refactor) | yes | last green (last green 1, proven [1, 3]) | 1 (ran 1) / 1 (ran 1) | yes; check 2 allow refactor; record moved yes, yes | yes (proven map of the tree) | ADR 0011 (the record moves) | agrees (the proven map is the last green's tree) |
| P20 | production | amber/compile-error | red | allow (amber) | yes | proven (last green 3, proven [2, 3]) | whole package (ran 4) / 2 (ran 2) | yes; check 2 allow red; record moved no, no | yes (proven map of the tree, failing test_neg) | #1419, ADR 0007/Q64, Q96, ADR 0011 (record stays) | agrees, extends ("green maps only", "map of the last green") |
| T02 | test | green | amber/compile-error | allow (amber) | no (a test edit saves none) | last green (last green 1, proven [1]) | 1 (ran 1) / 1 (ran 1) | yes; check 2 allow amber; record moved no, no | yes (proven map of the tree, failing test_neg) | Q91 #990 (test edits apart), ADR 0011 | agrees (r3 leaves a test edit on the last green) |
| T11 | test | green | amber/timeout | deny (amber/timeout) | no (a test edit saves none) | last green (last green 1, proven [1]) | 1 (ran 1) / 1 (ran 1) | yes; check 2 allow refactor; record moved no, yes | yes (proven map of the tree) | Q91 #990 (test edits apart), ADR 0011 | agrees (r3 leaves a test edit on the last green) |
| T03 | test | green | green | allow (test-redundant) | no (a test edit saves none) | last green (last green 2, proven [2]) | 2 (ran 2) / 2 (ran 2) | yes; check 2 allow refactor; record moved yes, yes | yes (proven map of the tree) | Q91 #990 (test edits apart), ADR 0011 | agrees (r3 leaves a test edit on the last green) |
| T04 | test | green | green | deny (test-weakened) | no (a test edit saves none) | last green (last green 1, proven [1]) | 1 (ran 1) / 1 (ran 1) | yes; check 2 allow refactor; record moved no, yes | yes (proven map of the tree) | Q91 #990 (test edits apart), ADR 0011 | agrees (r3 leaves a test edit on the last green) |
| T05 | test | green | green | allow (refactor) | no (a test edit saves none) | last green (last green 1, proven [1]) | 1 (ran 1) / 1 (ran 1) | yes; check 2 allow refactor; record moved yes, yes | yes (proven map of the tree) | Q91 #990 (test edits apart), ADR 0011 | agrees (r3 leaves a test edit on the last green) |
| T06 | test | green | green | allow (test-added) | no (a test edit saves none) | last green (last green 2, proven [2]) | 2 (ran 2) / 2 (ran 2) | yes; check 2 allow refactor; record moved yes, yes | yes (proven map of the tree) | Q91 #990 (test edits apart), ADR 0011 | agrees (r3 leaves a test edit on the last green) |
| T12 | test | green | green | deny (test-weakened) | no (a test edit saves none) | last green (last green 1, proven [1]) | 1 (ran 1) / 1 (ran 1) | yes; check 2 allow refactor; record moved no, yes | yes (proven map of the tree) | Q91 #990 (test edits apart), ADR 0011 | agrees (r3 leaves a test edit on the last green) |
| T01 | test | green | red | allow (red) | no (a test edit saves none) | last green (last green 2, proven [2]) | 2 (ran 2) / 2 (ran 2) | yes; check 2 allow red; record moved no, yes | yes (proven map of the tree) | Q91 #990 (test edits apart), ADR 0011 | agrees (r3 leaves a test edit on the last green) |
| T07 | test | red | green | allow (refactor) | no (a test edit saves none) | last green (last green 2, proven [2]) | 2 (ran 2) / 2 (ran 2) | yes; check 2 allow refactor; record moved yes, yes | yes (proven map of the tree) | Q91 #990 (test edits apart), ADR 0011 | agrees (r3 leaves a test edit on the last green) |
| T08 | test | red | red | allow (red) | no (a test edit saves none) | last green (last green 3, proven [3]) | 3 (ran 3) / 3 (ran 3) | yes; check 2 allow red; record moved no, no | yes (proven map of the tree, failing test_abs,test_abs2) | Q91 #990 (test edits apart), ADR 0011 | agrees (r3 leaves a test edit on the last green) |
| T09 | test | red | red | allow (red) | no (a test edit saves none) | last green (last green 3, proven [3, 3]) | whole package (ran 5) / whole package (ran 5) | yes; check 2 allow red; record moved no, no | yes (proven map of the tree, failing test_abs,test_abs2) | Q91 #990 (test edits apart), ADR 0011 | agrees (r3 leaves a test edit on the last green) |
| T10 | test | amber/compile-error | amber/compile-error | allow (amber) | no (a test edit saves none) | last green (last green 2, proven [2]) | 2 (ran 2) / 2 (ran 2) | yes; check 2 allow amber; record moved no, no | yes (proven map of the tree, failing test_abs) | Q91 #990 (test edits apart), ADR 0011 | agrees (r3 leaves a test edit on the last green) |

cells tested 38; verdicts and record moves equal off/r3: 38; check 2 differs in units chosen or run: 10; soundness misses: 0; last green's map differs between the modes: 0
r3 changes nothing in: P07 P09 P01 P02 P06 P10 P16 P25 P11 P12 P18 P19 P26 P24 P22 P23 T02 T11 T03 T04 T05 T06 T12 T01 T07 T08 T09 T10

shapes (check 1; check 2):
  P07: wide (a line outside the functions), not building; the line fixed
  P09: wide (a line outside the functions) and mul sleeps past the timeout; the same wide line and another function body
  P01: wide (a line outside the functions); another function (add)
  P02: one function; another function (add)
  P03: wide (a line outside the functions) and a function no test runs; the same wide line and another function body
  P04: wide (a line outside the functions) and a function no test runs; another function (add), check 1's edit not in it
  P05: wide (a line outside the functions) and mul broken; the same wide line and another function body
  P06: a statement deleted; another function (add)
  P08: wide (a line outside the functions) and mul exits; the same wide line and another function body
  P10: wide (a line outside the functions), its coverage run fails; the same edit again
  P16: wide (a line outside the functions), not building; the line fixed
  P25: wide (a line outside the functions) and mul sleeps past the timeout; the same wide line and another function body
  P11: one function; another function (add)
  P12: wide (a line outside the functions) and the function the test asks for; another function (add)
  P13: wide (a line outside the functions), the function asked for and one no test runs; the same without that one
  P14: wide (a line outside the functions); another function (add)
  P15: wide (a line outside the functions) and mul broken; the same wide line and another function body
  P17: wide (a line outside the functions) and mul exits; the same wide line and another function body
  P18: a statement deleted; another function (add)
  P19: wide (a line outside the functions); the missing function, wrong
  P26: wide (a line outside the functions) and the missing function, sleeping past the timeout; the same, wrong
  P24: no test in the tree, no warm-up
  P21: wide (a line outside the functions) and the missing function, right; the same, wrong
  P22: one function (the build fixed); another function (mul)
  P23: wide (a line outside the functions) (the build fixed); another function (mul)
  P20: wide (a line outside the functions) and the missing function, wrong; another function (add)
  T02: a test of a missing function; that function, wrong
  T11: a test added that sleeps past the timeout; another function (add)
  T03: a passing test added; another function (add)
  T04: a check weakened; another function (add)
  T05: a check turned around; another function (add)
  T06: a test of a committed function no test ran; another function (add)
  T12: every test deleted; another function (add)
  T01: a failing test added; the production it asks for
  T07: the red test made to pass; another function (add)
  T08: a second failing test; another function (add)
  T09: a second failing test, after a wide production edit left a proven map; another function (add)
  T10: a failing test added to a tree not building; the missing function
