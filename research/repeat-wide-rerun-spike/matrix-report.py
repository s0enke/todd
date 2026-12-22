#!/usr/bin/env python3
# SPIKE #1633, step E: the state matrix as a table, from the JSON lines
# TestSpike1633Matrix writes (SPIKE_MATRIX_OUT), one per scenario and mode.
# usage: matrix-report.py <matrix.jsonl> [raw]
# The decision columns are this script's mapping (from source: the decisions
# read in docs/decisions.md, ADR 0007, ADR 0011, issue #1419), chosen by what
# the run measured for the cell; everything else is the run's.
import json, sys

rows = [json.loads(l) for l in open(sys.argv[1])]
raw = len(sys.argv) > 2
by = {}
for r in rows:
    by.setdefault(r['Case'], {})[r['Mode']] = r


def chosen(rs):
    """the units of the check's choices: 'all', or how many distinct ones"""
    out = []
    for x in rs or []:
        us = set(x.get('units') or [])
        out.append('all' if x.get('all') else 'whole package' if any(u.endswith(':') for u in us) else str(len(us)))
    return '+'.join(out) if out else 'no choice'


def names(rs):
    return ['ALL' if x.get('all') else ','.join(sorted(set(s.split(':')[1] or '(pkg)' for s in x.get('units') or []))) for x in rs or []]


def ran(rs):
    return '+'.join(str(c.get('units')) for c in rs or []) or '0'


def was_saved(r):
    return any(x.get('saved') for x in r['Proven1'] or [])


def saved(r):
    p = r['Proven1']
    if not p:
        return 'no (no complete coverage run)' if r['Kind'] == 'production' else 'no (a test edit saves none)'
    return '; '.join('yes' if x.get('saved') else 'no (%s)' % x.get('why') for x in p)


def picked(r):
    c = r['Choice2']
    if not c:
        return 'no choice'
    return '; '.join('%s (last green %s, proven %s)' % ('last green' if x.get('picked') == 'last-green' else x.get('picked'), x.get('last_green'), x.get('proven')) for x in c)


def full(r):
    if r['Unbuilt']:
        return 'n/a (tree does not build)'
    miss = (r['Uncovered'] or []) + (r['CarriedWrong'] or []) + (r.get('LGWrong') or [])
    if miss:
        return 'MISS ' + ','.join(miss)
    fail = ', failing ' + ','.join(s.split(':')[1] for s in r['Failing']) if r['Failing'] else ''
    how = 'proven map of the tree' if r['ProvenOfTree'] else 'chosen units only'
    return 'yes (%s%s)' % (how, fail)


def decision(off, on):
    if off['Kind'] == 'test':
        return 'Q91 #990 (test edits apart), ADR 0011', 'agrees (r3 leaves a test edit on the last green)'
    if not was_saved(on):
        if not off['Cov1'] and not off['Units1']:
            return 'ADR 0011', 'agrees (no run, nothing saved)'
        return 'Q88/Q98 (an amber run stores nothing), Q96 (early return)', 'agrees'
    if off['Moved1']:
        return 'ADR 0011 (the record moves)', 'agrees (the proven map is the last green\'s tree)'
    return '#1419, ADR 0007/Q64, Q96, ADR 0011 (record stays)', 'agrees, extends ("green maps only", "map of the last green")'


if raw:
    for name in sorted(by):
        for mode in ('off', 'r3'):
            r = by[name][mode]
            print(name, mode, '|', r['Before'], '->', r['After'], '|', r['V'], '| c1 units', names(r['Units1']), 'cov', ran(r['Cov1']), 'proven1', saved(r), '| moved', r['Moved1'], r['Moved2'],
                  '| c2', picked(r) if mode == 'r3' else '', 'units', names(r['Units2']), 'asked', r['Asked2'], 'cov', [(c.get('cached'), c.get('units')) for c in r['Cov2'] or []],
                  'proven2', [(x.get('saved'), x.get('why')) for x in r['Proven2'] or []], '| full: fail', r['Failing'], 'unbuilt', r['Unbuilt'], 'uncov', r['Uncovered'],
                  'pot', r['ProvenOfTree'], 'cw', r['CarriedWrong'], 'cf', r['CarriedFailed'], 'missing', r['Missing'], '| lg', r.get('LG'), r.get('LGOfTree'), r.get('LGWrong'))
    sys.exit(0)

order = {'production': 0, 'test': 1}
state = {'green': 0, 'red': 1, 'amber': 2}
cells = sorted(by, key=lambda n: (order[by[n]['off']['Kind']], state[by[n]['off']['Before'].split('/')[0]], by[n]['off']['After'], n))
print('| # | edit | before | after | verdict (cause) | proven map saved | check 2 picks from | units check 2: off / r3 | verdicts equal | full run agrees | decision | agrees? |')
print('|---|---|---|---|---|---|---|---|---|---|---|---|')
equal = misses = differs = lgdiff = 0
shapes, same = [], []
for n in cells:
    off, on = by[n]['off'], by[n]['r3']
    eq = off['V'] == on['V'] and off['Moved1'] == on['Moved1'] and off['Moved2'] == on['Moved2']
    equal += eq
    miss = bool((on['Uncovered'] or []) or (on['CarriedWrong'] or []) or (on.get('LGWrong') or []))
    misses += miss
    v = off['V'][0].split(' ')
    u_off = '%s (ran %s)' % (chosen(off['Units2']), ran(off['Cov2']))
    u_on = '%s (ran %s)' % (chosen(on['Units2']), ran(on['Cov2']))
    if u_off != u_on:
        differs += 1
    else:
        same.append(n)
    lg = '' if off.get('LG') == on.get('LG') else '; last green\'s map differs'
    lgdiff += bool(lg)
    dec, agrees = decision(off, on)
    print('| %s | %s | %s | %s | %s (%s) | %s | %s | %s / %s | %s; check 2 %s; record moved %s, %s%s | %s | %s | %s |' % (
        n, off['Kind'], off['Before'], off['After'], v[0], v[1] if len(v) > 1 else '', saved(on), picked(on), u_off, u_on,
        'yes' if eq else 'NO %s / %s' % (off['V'], on['V']), ' '.join(off['V'][1].split(' ')[:2]), 'yes' if off['Moved1'] else 'no', 'yes' if off['Moved2'] else 'no', lg,
        full(on), dec, agrees))
    shapes.append('%s: %s' % (n, off['Shape']))
print()
print('cells tested %d; verdicts and record moves equal off/r3: %d; check 2 differs in units chosen or run: %d; soundness misses: %d; last green\'s map differs between the modes: %d' % (len(cells), equal, differs, misses, lgdiff))
print('r3 changes nothing in: ' + ' '.join(same))
print()
print('shapes (check 1; check 2):')
for s in shapes:
    print('  ' + s)
