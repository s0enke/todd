#!/usr/bin/env python3
# SPIKE #1633: the far checks of the 7-day log by place in their stretch
# (first, repeat) and by verdict and cause. A script over far.py's output.
# usage: repeat-verdicts.py <dir with far-checks.jsonl and checks-7d.jsonl>
import collections, json, sys

d = sys.argv[1]
far = [json.loads(l) for l in open(d + '/far-checks.jsonl')]
total = sum(json.loads(l)['ms'] for l in open(d + '/checks-7d.jsonl')) / 1000
seen = set()
by = {'first': collections.defaultdict(lambda: [0, 0]), 'repeat': collections.defaultdict(lambda: [0, 0])}
for c in far:
    place = 'repeat' if c['stretch'] in seen else 'first'
    seen.add(c['stretch'])
    k = by[place][(c['verdict'], c['cause'])]
    k[0] += 1
    k[1] += c['far_ms']
print('check time of the window: %.0f s' % total)
for place in ('first', 'repeat'):
    n = sum(v[0] for v in by[place].values())
    s = sum(v[1] for v in by[place].values()) / 1000
    print('%s far checks: %d, far coverage-map %.0f s, %.1f %% of check time' % (place, n, s, 100 * s / total))
    for (verdict, cause), (k, ms) in sorted(by[place].items(), key=lambda x: -x[1][1]):
        print('  %-6s %-26s %4d  %6.0f s' % (verdict, cause, k, ms / 1000))
