#!/usr/bin/env python3
# SPIKE #1633, step C: the net gain projected onto the 7-day guard log.
# A script over the log, not a run. usage: project.py <dir with checks-7d.jsonl and far-checks.jsonl>
#
# Model (every part is an approximation; the report names them):
#   saving of a repeat the fix reaches = its logged far coverage ms
#       - the narrow rerun (median coverage-map ms of the log's rows with 0 < units < 10)
#       - the open-gate overhead
#   a repeat is reached when an earlier far check of its stretch left a
#       proven map: its coverage rows have no problem and no timeout, and
#       its cause is not todd-error. "same" narrows that to repeats whose
#       trigger labels equal the previous far check's.
#   overhead: per production check with a coverage row; gate open when a
#       row has more than N units (the log has no weight of the last-green
#       choice: units run stands for it), closed otherwise.
import json, statistics, sys

d = sys.argv[1]
checks = [json.loads(l) for l in open(d + '/checks-7d.jsonl')]
far = [json.loads(l) for l in open(d + '/far-checks.jsonl')]
total_ms = sum(c['ms'] for c in checks)
DAYS = 6.47  # the log's window, first to last check

prod = [c for c in checks if c.get('prod')]
with_cov = [c for c in prod if c['covs']]
narrow = [r['ms'] for c in prod for r in c['covs'] if 0 < r['units'] < 10 and r.get('cached') == 'stale']
narrow_all = [r['ms'] for c in checks for r in c['covs'] if 0 < r['units'] < 10 and r.get('cached') == 'stale']
narrow_ms = statistics.median(narrow)


def complete(c):
    return c.get('cause') != 'todd-error' and all(not r.get('problem') and not r.get('timed_out') for r in c['covs'])


seen, repeats, firsts = {}, [], []
for c in far:
    earlier = seen.setdefault(c['stretch'], [])
    if not earlier:
        firsts.append(c)
    else:
        repeats.append({
            'ms': c['far_ms'],
            'reached': any(complete(e) for e in earlier),
            'prev_complete': complete(earlier[-1]),
            'same': sorted(map(str, c['triggers'])) == sorted(map(str, earlier[-1]['triggers'])),
        })
    earlier.append(c)

print('log: %d checks, %.0f s; production %d, with a coverage row %d; window %.2f days' % (len(checks), total_ms / 1000, len(prod), len(with_cov), DAYS))
print('narrow rows of production checks (0 < units < 10, stale): %d, median %.1f ms (used); of all checks: %d, median %.1f ms' % (len(narrow), narrow_ms, len(narrow_all), statistics.median(narrow_all)))
print('far checks %d: firsts %d (%.0f s), repeats %d (%.0f s)' % (len(far), len(firsts), sum(c['far_ms'] for c in firsts) / 1000, len(repeats), sum(r['ms'] for r in repeats) / 1000))
un = [r for r in repeats if not r['reached']]
print('repeats with no earlier complete far check in the stretch (not reached): %d (%.0f s)' % (len(un), sum(r['ms'] for r in un) / 1000))
pc = [r for r in repeats if r['reached'] and not r['prev_complete']]
print('  reached only through an older check of the stretch (the previous one was incomplete): %d' % len(pc))
same = [r for r in repeats if r['reached'] and r['same']]
print('reached, and trigger labels equal the previous far check\'s: %d (%.0f s); labels differ: %d (%.0f s)' % (
    len(same), sum(r['ms'] for r in same) / 1000, len([r for r in repeats if r['reached'] and not r['same']]), sum(r['ms'] for r in repeats if r['reached'] and not r['same']) / 1000))
print()


def project(name, n, open_s, closed_s, every_s=None, reach='all', every_n=None):
    hit = [r for r in repeats if r['reached'] and (reach == 'all' or r['same'])]
    opened = [c for c in with_cov if max(r['units'] for r in c['covs']) > n]
    closed = len(with_cov) - len(opened)
    if every_s is not None:  # r2 as built: the same cost on every check with a coverage row
        over = every_s * (every_n or len(with_cov))
        gross = sum(r['ms'] / 1000 - narrow_ms / 1000 for r in hit)
    else:
        over = open_s * len(opened) + closed_s * closed
        gross = sum(r['ms'] / 1000 - narrow_ms / 1000 for r in hit)
    net = gross - over
    print('| %s | %s | %d | %d / %d | %.0f | %.0f | %.0f | %.1f | %.1f | %.1f |' % (
        name, 'all reached' if reach == 'all' else 'same labels', len(hit), len(opened), closed, gross, over, net, 100 * net / (total_ms / 1000), net / 60 / DAYS, net / 60 / 7))


# Measured on the spike machine (3 CPUs): r2 as built +14 s on a narrow
# check (58 s against 44 s, one run each); r3: gate open 7.0 s (median of
# 7.0, 6.6, 8.5: choice beyond the last-green part, refresh, save), gate
# closed 1.44 s (median of the save rows 1,811 1,448 1,440 1,428 ms);
# r3s: a closed gate saves no map, 0 s.
# Machine factors: a wide coverage run 600 s here against 115 s on the
# builder (5.2); a narrow coverage row 5.8 s here against 4.06 s there (1.4).
head = '| variant | repeats counted | n | gate open / closed | gross saving s | overhead s | net s | net % of check time | min/day (6.47 d) | min/day (7 d) |'
for n in (10, 50, 200):
    print('N = %d' % n)
    print(head)
    print('|---|---|---|---|---|---|---|---|---|---|')
    for reach in ('all', 'same'):
        if n == 50:
            project('r2 as built (+14 s on the %d with a coverage row)' % len(with_cov) + '', n, 0, 0, every_s=14.0, reach=reach)
            project('r2 as built (+14 s on all %d production checks)' % len(prod), n, 0, 0, every_s=14.0, reach=reach, every_n=len(prod))
            project('r2 as built, scaled /1.4', n, 0, 0, every_s=14.0 / 1.4, reach=reach)
            project('r2 as built, scaled /5.2', n, 0, 0, every_s=14.0 / 5.2, reach=reach)
        project('r3 as measured here', n, 7.0, 1.44, reach=reach)
        project('r3 scaled /1.4', n, 7.0 / 1.4, 1.44 / 1.4, reach=reach)
        project('r3 scaled /5.2', n, 7.0 / 5.2, 1.44 / 5.2, reach=reach)
        project('r3s as measured here', n, 7.0, 0, reach=reach)
        project('r3s scaled /1.4', n, 7.0 / 1.4, 0, reach=reach)
        project('r3s scaled /5.2', n, 7.0 / 5.2, 0, reach=reach)
    print()
