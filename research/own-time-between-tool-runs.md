# Where does todd's own time go between tool runs?

Measurement of 2026-12-26 for #1463, on the guard host. Own time is the time of a check that no `tool run` line covers. Each figure is marked **[m]** measured, **[s]** from source or **[i]** inferred. Times are local (CET).

**Short answer:**

- Own time was 29.1 % of check time from 2026-12-24 to the merge of #1964 (2026-12-25 18:26), and 21.0 % after it (from 19:00) [m].
- The largest part was the weighing of a stale list with repeats, in gaps of 60 to 212 s after the standing helper: 14,711 s in 117 gaps [m]. #1964 names the cause and fixed it. No gap over 60 s has come at that place since [m].
- One check a day waits 129 to 257 s after its first `go list` or `go version`, before the next tool run [m]. A replay had a gap of 237 s there and its profile has 233.7 s of system calls in the daily trim of the outcome store [m]. No other gap is long enough to hold them, so that gap is the trim [i]: #2006.
- After #1964 two parts are over 3 %: the time before `go test` and mutago (5.7 %) and the time before the pass-one helper (3.6 %) [m]. The second has #2007. The first has no ticket, because it has no piece over 0.7 %.
- **Open:** the functions inside each gap are not measured. The replays' traces hold the stacks for the gaps they reached, but that split was not made: reading them loads the guard host. Neither replay reached the pass-one helper.

## The two replays

Method: a copy of the guard host's tree, map store and outcome store, `todd check` with `TODD_PROFILE` (README, "Metrics"), one edit each.

| | Test edit | Production edit (`internal/runner/run.go`) |
|---|---|---|
| Start | 11:42:06 | 12:15:30 |
| Check time [m] | 1,741.8 s | 1,745.3 s |
| Outside tool runs [m] | 261.7 s (15.0 %) | 27.4 s (1.6 %) |
| CPU samples in that time [m] | 85.0 s | 20.7 s |
| Elapsed time minus CPU samples | 176.6 s | 6.8 s |
| Verdict | `todd-error`, deadline of 29 min | `todd-error`, deadline of 29 min |

The CPU per gap counts the CPU samples of the trace between two tool runs. It takes the first sample as the start of the check [i]. Samples add up across threads, so elapsed time minus CPU is an estimate, with the error of the sampling, of the least time with no thread on a CPU. It is no measured waiting time.

| Gap | Seconds | CPU |
|---|---|---|
| Test: `go list` to first `go test` | 236.97 | 65.8 |
| Test: before units run 1 / after it / before units run 2 | 5.57 / 7.91 / 5.24 | 4.9 / 5.6 / 5.0 |
| Test: six others | 5.97 | 3.7 |
| Production: before units run 1 / after it / before units run 2 | 5.32 / 8.34 / 6.35 | 4.9 / 4.3 / 5.9 |
| Production: six others | 7.43 | 5.5 |

By function, over the whole process:

| Part | Test edit | Production edit |
|---|---|---|
| `outcomes.Open`, daily trim of 2,110,196 files | 233.7 s in blocking system calls (`os.Stat` 199.1, `os.Remove` 25.7, directories about 9) | none (at most once a day [s]) |
| Reading the coverage maps (JSON) | 6.3 s CPU | 8.4 s CPU |
| `refreshBase` | 4.4 s CPU | 4.1 s CPU |
| Copies of the tree (`CopyTree`) | 2.9 s CPU | 2.0 s CPU |
| Garbage collection | 1.3 s CPU | 1.9 s CPU |
| Whole process | 89.2 s CPU | 25.7 s CPU |

The rows are cumulative per function and can overlap. The time in system calls also overlaps the CPU samples, because the kernel's work for `os.Stat` and `os.Remove` counts in both. That is why the trim's 233.7 s in system calls and the 65.8 s CPU of its gap (most of the process's 89.2 s) add up to more than the gap of 236.97 s.

Limits:

- The coverage map of the copy was cold. Both replays built it in full, so two units runs took nearly all of the time. The share of 15.0 % and 1.6 % says nothing about a usual check.
- An earlier production replay (10:18:34, 1,640.5 s) is not used: the VM was slow. My copy of the outcome store shortly before may have caused or added to that [i].
- Guarded checks ran beside the replays, so waiting times can be too long:
  - Test edit: 11:44:31–11:49:42, 11:49:45–11:50:57, 11:51:09–11:59:07, 11:59:16–12:02:30, 12:02:38–12:03:30, 12:03:33–12:08:33, 12:08:36–12:11:03.
  - Production edit: 12:19:00–12:20:21, 12:20:33–12:21:34, 12:21:50–12:26:55, 12:26:58 (a check of 0.04 s), 12:37:47–12:53:58.

## Real checks

Source: the guard's metrics log, all sessions [m]. "After" is 2026-12-25 19:00 to 2026-12-26 12:55. It includes the slow VM of that morning and the checks beside the replays.

| | Before #1964 | After #1964 |
|---|---|---|
| Checks | 1,002 | 364 |
| Check time | 214,007 s | 66,976 s |
| Own time | 62,344 s (29.1 %) | 14,047 s (21.0 %) |
| Test edits | 24.3 % | 18.5 % |
| Production edits | 32.7 % | 24.9 % |

A check belongs to the column in which it ended. The 25 checks that ended from 18:26 to 19:00 on 2026-12-25 are in neither column, because the guard changed its todd in that time: the last `map refresh` line of the old form is of 18:22:16, the first with the ms that #1964 added is of 18:35:43 [m]. Checks up to then can be of the old todd; 19:00 is the next full hour.

The comment on #1463 of 2026-12-26 names a gap of 899 s before a check's first tool run, which the log did not explain. It was an error of that query. The check ran from 2026-12-23 23:45:11 to 2026-12-24 00:01:36 (`internal/mutation/setbyanswered_test.go`), and the query dropped the 25 tool runs logged before midnight. With all lines the first gap is 0.6 s and the check's own time 535 s, where the query had 909 s [m]. The check is in the column "Before #1964" with all its lines.

Own time by the tool run that follows it:

| Before | Before #1964 | After #1964 |
|---|---|---|
| `go test`, mutago | 12,079 s, 5.6 % | 3,841 s, 5.7 % |
| pass-one helper | 9,584 s, 4.5 % | 2,416 s, 3.6 % |
| units helper | 11,433 s, 5.3 % | 1,930 s, 2.9 % |
| standing helper | 6,545 s, 3.1 % | 1,927 s, 2.9 % |
| `go list` | 3,416 s, 1.6 % | 1,868 s, 2.8 % |
| end of the check | 3,912 s, 1.8 % | 1,316 s, 2.0 % |
| convert helper | 14,211 s, 6.6 % | 292 s, 0.4 % |
| others | 1,165 s, 0.5 % | 458 s, 0.7 % |

### Parts over 3 %

- **Convert and units helper, before #1964.** The time lies between the standing helper and the next helper. #1964 found the cause in the source and in a spike: `Weight` compared the whole map with a list that held units many times. The last such gap over 60 s began on 2026-12-25 at 18:11. Both parts are now under 3 %.
- **Pass-one helper, 3.6 %.** About 1,750 s of it (2.6 %) lie between the `pass 1 run` line and the helper: median about 3 s, longest 95 s. There todd makes the source of each mutant, plans the covering tests, copies the tree and writes the inputs [s]. The log does not say which step takes the time: #2007.
- **`go test` and mutago, 5.7 %.** No ticket. Split by the log lines inside the gaps, the largest pieces are 448 s (0.7 %, which holds the 257 s of 2026-12-26 11:44), 423 s (0.6 %, after a pass-one store miss) and 317 s (0.5 %, after the `proven map` line). They are different work at different places.
- **Standing helper, 3.1 % before #1964.** No ticket: it is under 3 % since (2.9 %), and it was no single part. By the tool run before it, the largest pieces were 1,898 s after the units helper (0.9 %), 1,507 s after an earlier standing helper (0.7 %) and 1,350 s after `go test` or mutago (0.6 %) [m].

### The daily trim

Long gaps after `go list` or `go version`, one a day: 129 s (12-23 11:36), 164 s (12-24 11:37), 192 s (12-25 11:41), 257 s (12-26 11:44, beside the replay's own trim) [m]. That these are the trim is inferred from the time of day, the place in the check and the date of `trim.txt`. The profile shows it for the copy only.

## The planned map

The ticket's comments ask whether the number of times the planned map is built matters. One build takes 17 ms (`BenchmarkPlannedMap`, figures in #1905) [m]. It is built for a planned judging of pass one, also when a stored report then answers it [s]. How often that happens was not counted: the log has no line for it. For a sense of scale, 3 % of the check time after #1964 (2,009 s) would need about 118,000 builds in 364 checks, 325 for each check [i].

## What a next measurement needs

A profile of a guarded check with a warm map: `TODD_PROFILE` in the guard's own environment. That is a change of a setting and the maintainer's decision. The trace then names the functions in the gaps before the pass-one helper.
