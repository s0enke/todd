#!/usr/bin/env python3
# SPIKE #1633: the summary of one suite run, from `go test -json` events.
# usage: suite-summary.py <test-TAG.jsonl> <test-TAG.exit>
# Counts are of test events (subtests count), read by their Action field.
import collections, json, sys

counts = collections.Counter()
corpus = collections.Counter()
fails, spike = [], []
for line in open(sys.argv[1]):
    try:
        e = json.loads(line)
    except ValueError:
        continue
    a, t, p = e.get('Action'), e.get('Test'), e.get('Package', '')
    if a not in ('pass', 'fail', 'skip'):
        continue
    if not t:
        if a == 'fail':
            fails.append((p, '(package)'))
        continue
    counts[a] += 1
    if a == 'fail':
        fails.append((p, t))
    if t.startswith('TestCorpus/'):
        corpus[a] += 1
    if '/' not in t and (t.startswith('TestSpike1633') or t == 'TestStateAffectedReadsHeadMap'):
        spike.append((t, a))

print(open(sys.argv[2]).read().strip())
print('test events: pass %d, fail %d, skip %d' % (counts['pass'], counts['fail'], counts['skip']))
print('corpus (TestCorpus/...): pass %d, fail %d' % (corpus['pass'], corpus['fail']))
print('failing:')
for p, t in sorted(fails):
    print('  %s %s' % (p, t))
if not fails:
    print('  none')
print('spike tests and TestStateAffectedReadsHeadMap:')
for t, a in sorted(spike):
    print('  %s %s' % (a, t))
if not spike:
    print('  none in this tree')
