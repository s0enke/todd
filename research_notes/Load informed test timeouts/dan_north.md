# Dan North and load-informed test timeouts

Searched (Nov 2026): WebSearch with "Dan North" timeout load tests; "load-informed" timeout tests; dannorth.net timeouts; Dan North flaky/slow tests timeout mastodon; "Dan North" "timeout" blog/talk/podcast (extended mode); "Dan North" flaky tests "fast feedback"; tastapod (his handle) timeouts; "Daniel Terhorst-North" timeout test hangs slow. Fetched the dannorth.net blog index and his "Deliberate Testing interview" post. Then followed the one real "load-informed test timeout" lead (QEMU, 2023–24) and an academic paper on timeout flakiness (SAP HANA, ICSE-SEIP 2024).

Limits: I could not search Mastodon, Bluesky or X directly, and I did not watch any talk videos or read transcripts. dannorth.net was only checked through its blog index (titles and excerpts) and one full post.

## Has Dan North written or spoken about load-informed / adaptive timeouts?

### Takeaway
I found no primary source in which Dan North (Daniel Terhorst-North) writes or speaks about load-informed, load-scaled or adaptive timeouts, or about how a test runner should tell a hang from a slow test. The attribution looks wrong, or at least can't be verified. The only concrete "test timeout scaled by system load" proposal I found came from QEMU: written by Michael S. Tsirkin in Nov 2023 and reverted by Daniel ("Dan") P. Berrangé in Jan 2024.

### Cited Findings
- Recent posts in the dannorth.net blog index (2022–2025) include "Best Simple System for Now" (3 Feb 2025), "The Worst Programmer I Know" (2 Sep 2023) and "McKinsey Developer Productivity Review" (4 Oct 2023). No title or excerpt mentions timeouts, load, slow tests or flaky tests. — [dannorth.net/blog](https://dannorth.net/blog/)
- His "Deliberate Testing interview" (published on dannorth.net 17 Apr 2016, from a May 2015 AgileConnection/StarEast interview) does not mention timeouts, hangs, flaky or nondeterministic tests. The nearest point is about automation in general: "we tend to automate indiscriminately" and "Automation is just a technique, and like any other technique, it can be used well or poorly." — [Deliberate Testing interview](https://dannorth.net/blog/deliberate-testing-interview/); [StickyMinds interview page](https://www.stickyminds.com/interview/stareast-2015-interview-dan-north-deliberate-testing-agile-world)
- Searches for "Dan North" / "Daniel Terhorst-North" together with timeout, hang, slow or load returned nothing relevant. Results covered his podcasts (.NET Rocks on CUPID, A Bootiful Podcast, The Agile Revolution) and talks, none of them about timeouts. — [.NET Rocks: CUPID with Dan North](https://podtail.com/en/podcast/-net-rocks-1/cupid-with-dan-north/); [A Bootiful Podcast](https://spring.io/blog/2020/11/20/a-bootiful-podcast-bdd-creator-optimizer-of-organizations-and-agile-legend-dan-north/); [Programming Talks by Dan North](https://www.programmingtalks.org/speaker/dan-north/)
- The exact phrase "load-informed" combined with timeouts turned up no Dan North material. The best match was the QEMU RFC "dynamic timeout for tests" (see the next section). — [Patchew: [PATCH RFC 0/2] dynamic timeout for tests](https://patchew.org/QEMU/cover.1699349799.git.mst@redhat.com)

### Inferences
- Dan North is unlikely to be the origin. If he once said something like this in a talk or a social post, it isn't indexed in a way these searches could find.
- One plausible (unverified) cause of the mix-up: the best-known load-scaled test timeout was merged and then reverted inside QEMU, and the revert was written by **Dan** Berrangé. "Dan" + "load-informed timeouts" could have turned into "Dan North" in memory. This is speculation.

### Gaps
- I did not search Dan North's Mastodon/Bluesky/X history directly, and I did not check talk transcripts (GOTO, InfoQ, YouTube). A short remark in a talk or post can't be ruled out.
- I did not read the full text of every dannorth.net post, only the index and one post.

## What did he recommend (baseline, scale by load, CPU vs wall-clock, rerun, timeout as its own outcome)?

### Takeaway
I found no Dan North source with recommendations on any of these points. The closest concrete prior art is (a) QEMU's loadavg-scaled timeout, later reverted, and (b) the SAP HANA study, which tunes each test's timeout from its past run-time distribution and a cost model.

### Cited Findings
**QEMU: load-scaled test timeout (the closest match to "load-informed timeouts")**
- Michael S. Tsirkin (Red Hat) posted an RFC in November 2023, "[PATCH RFC 0/2] dynamic timeout for tests". It had two patches: a `getloadavg` helper in osdep, and scaling the netdev socket test's timeout by system load. The stated reason was not wanting to keep raising CI timeouts. He suggested extending the approach to other tests if it worked. — [Patchew RFC](https://patchew.org/QEMU/cover.1699349799.git.mst@redhat.com) (the search summary had this content; my direct fetch of the page timed out)
- The change was merged as "netdev: set timeout depending on loadavg" (cadfc72; authored 7 Nov 2023, in a pull sent 1 Dec 2023). Mechanism, per the search summary of the diff: base timeout of 120 s multiplied by the 1-minute load average, load capped at 10.0, and load assumed to be 1 when unavailable. — [qemu.googlesource commit cadfc72](https://qemu.googlesource.com/qemu/+/cadfc7293977ecadc2d6c48d7cffc553ed2f85f1); [Patchew PULL 02/15](https://patchew.org/QEMU/cover.1701450838.git.mst@redhat.com/cadfc7293977ecadc2d6c48d7cffc553ed2f85f1.1701450838.git.mst@redhat.com)
- Verbatim from the PULL mail (Tsirkin, Fri 1 Dec 2023): "I don't think we should increase the timeout some more:". Code comment: "No one wants to wait more than 10 minutes for this test. Higher load? Too bad." — [qemu-devel 2023-12/msg00109](https://lists.nongnu.org/archive/html/qemu-devel/2023-12/msg00109.html). Note: the comment says "10 minutes", but 120 s × cap 10 = 20 min. I didn't resolve this discrepancy against the diff.
- Review objection by Philippe Mathieu-Daudé (from the search summary of the RFC thread; I could not fetch it to quote). (1) Machine load can change after the test starts, so a timeout chosen at launch goes stale. (2) The test environment is not reproducible. He also asked whether the tests failed only under high load, and suggested running them manually rather than on CI. — [Patchew RFC thread](https://patchew.org/QEMU/cover.1699349799.git.mst@redhat.com) (unverified quote)
- **Revert**, by Daniel P. Berrangé, 4 Jan 2024, "Revert \"netdev: set timeout depending on loadavg\"" (9f7ac8e). Verbatim: "The test was not timing out because of slow execution. It was timing out due to a race condition leading to the client QEMU attempting (and fatally failing) to connect before the server QEMU was listening." Reviewed-by Stefan Hajnoczi; Signed-off-by Thomas Huth. — [revert patch](https://git.cs.tu-dortmund.de/SYS-OSS/FRET-qemu/commit/9f7ac8e8699dd7453a9140a8af5e57cf26d6459e.patch); [qemu.googlesource 9f7ac8e](https://qemu.googlesource.com/qemu/+/9f7ac8e8699dd7453a9140a8af5e57cf26d6459e)

**SAP HANA: timeout flakiness study (adaptive, history-based timeouts)**
- Berndt, Baltes and Bach, "Taming Timeout Flakiness: An Empirical Study of SAP HANA", ICSE-SEIP 2024 (arXiv 2402.05223, v1 7 Feb 2024). Findings: "Test timeouts account for 70% of flaky test failures"; the flakiness rate was "49% to 70%, depending on the number of repeated test executions." — [ICSE 2024 page](https://conf.researchr.org/details/icse-2024/icse-2024-software-engineering-in-practice/30/Taming-Timeout-Flakiness-An-Empirical-Study-of-SAP-HANA); [arXiv abstract](https://arxiv.org/abs/2402.05223)
- Method: from past execution-time samples, they estimate the probability that a test times out using "Tolhurst's adaption of Cantelli's inequality". They then choose the timeout that minimises a cost model, C(t_max) = T̄ + m·((1 − P(T < t_max))·T̄ + P_b·t_max·(m+1)), where m = 3 reruns and P_b = probability of a real hang. Because P_b is unknown, the search is bounded: "the new max duration cannot be larger than twice the value of the highest previous execution time." — [arXiv HTML](https://arxiv.org/html/2402.05223)
- Results: optimisation removed about 80% of timeout-related flaky failures and cut the median timeout by 25% (15 → 11 min). Of 709 tests, 272 got lower timeouts and 385 higher. A static 120-minute timeout removed about 99.5% of flaky timeouts. — [arXiv HTML](https://arxiv.org/html/2402.05223)
- On load, the paper attributes timeouts to a "heterogeneous and non-deterministic testing environment" and notes that "if the overall load were higher in production, this would affect the test flakiness". It treats load only as a threat to validity and does not measure it. Some timeouts were blamed on broken hardware affecting several tests on the same machine. — [arXiv HTML](https://arxiv.org/html/2402.05223)

### Inferences
- For todd: the QEMU episode warns that scaling a timeout by load average can hide a real defect (there, a race), and that a load sample taken at launch goes stale during the run. SAP's approach, a per-test timeout from the run-time distribution with an explicit hang-vs-rerun cost, is closer to todd's "2× unmutated run + 10 s" and gives a principled way to set the multiplier. Both are prior art for todd's problem, not Dan North's.
- Neither source settles CPU time versus wall-clock time. That remains open for this note.

### Gaps
- I found no source (Dan North or otherwise, within this scope) that recommends CPU time over wall-clock time for hang detection, or that treats "timeout under load" as its own verdict separate from "detected". Other researchers may cover this.
- I could not get Philippe Mathieu-Daudé's exact wording: the patchew fetch timed out and patchwork.ozlabs.org blocked the fetch (Anubis).

## If not Dan North, who is the likely origin?

### Takeaway
The earliest concrete "load-informed test timeout" I could document is Michael S. Tsirkin's QEMU RFC/patch (Nov–Dec 2023). Daniel P. Berrangé reverted it (Jan 2024), and Philippe Mathieu-Daudé criticised it in review. For adaptive, history-based timeouts, the main source is Berndt, Baltes & Bach (SAP HANA, ICSE-SEIP 2024). A 2010 networking paper (Mark Allman, ICSI) on adjusting web-server timeouts under high load also showed up, outside testing.

### Cited Findings
- Tsirkin: originator of the QEMU loadavg-scaled test timeout (RFC Nov 2023, merged Dec 2023). — [Patchew RFC](https://patchew.org/QEMU/cover.1699349799.git.mst@redhat.com); [qemu-devel msg00109](https://lists.nongnu.org/archive/html/qemu-devel/2023-12/msg00109.html)
- Berrangé: revert on 4 Jan 2024, with the reason "not timing out because of slow execution", but a race. — [revert patch](https://git.cs.tu-dortmund.de/SYS-OSS/FRET-qemu/commit/9f7ac8e8699dd7453a9140a8af5e57cf26d6459e.patch)
- Berndt, Baltes, Bach: history-based, cost-optimised per-test timeouts (2024). — [arXiv 2402.05223](https://arxiv.org/abs/2402.05223)
- Mark Allman (ICSI), ARA 2010: found web timeouts long compared with normal transactions and proposed adjusting them under high load. This is networking, not testing, and I only saw a search snippet; I did not fetch it. — [ICSI ARA10](https://www.icir.org/mallman/pubs/ARA10)
- Fuel/OpenStack OSTF blueprint "Timeouts for operations should be set dynamically" proposes test timeouts based on cluster node load (search snippet only; not fetched, undated). — [Launchpad blueprint](https://blueprints.launchpad.net/fuel/+spec/ostf-dynamic-timeouts)

### Inferences
- "Dan" plus "load-informed timeouts" fits Dan Berrangé's role in the QEMU revert better than anything by Dan North. This is unconfirmed; the user may have heard of it elsewhere.

### Gaps
- I can't rule out a talk, podcast or social post by someone else using the exact phrase "load-informed timeouts". Exact-phrase searches found none.

## Related Dan North views on fast feedback, test suites, flaky tests

### Takeaway
Dan North's documented views are general: deliberate rather than indiscriminate automation, not all testing has to be deterministic or automated, and short feedback loops. None of it is specific to timeouts.

### Cited Findings
- Talk description for "Deliberate Testing in an Agile World": not all automated testing needs to be deterministic, and not all testing needs to be automated. — [Meetup: Teszt & Tea event](https://www.meetup.com/teszt-tea/events/238978602/) (secondary: event listing)
- "we tend to automate indiscriminately"; "Automation is just a technique, and like any other technique, it can be used well or poorly." — [Deliberate Testing interview, dannorth.net, 17 Apr 2016](https://dannorth.net/blog/deliberate-testing-interview/)
- Atlassian Summit 2018 talk write-up: delayed feedback increases drift; he prefers many small corrections over one big one (car-braking analogy). — [Cucumber blog: Feedback is key](https://cucumber.io/blog/events/atlassian-summit-barcelona-2018-feedback-is-key/) (secondary: third-party write-up)
- Semaphore Uncut podcast summary: automation lets teams test in short feedback loops and learn sooner when code needs fixing. — [Semaphore: Daniel Terhorst-North on simplifying testing](https://bizarro.dev.to/semaphoreuncut/daniel-terhorst-north-on-simplifying-testing-and-development) (secondary: summary page)

### Inferences
- His "not all automated testing needs to be deterministic" stance loosely supports treating timeout-under-load as a separate, non-binary outcome rather than forcing it into "detected". That reading is mine, not his.

### Gaps
- I found no Dan North statement about flaky tests specifically, about retrying or rerunning on timeout, or about separating hangs from slowness.
