#!/usr/bin/env python3
"""Window (b): every check of the builder's root since its binary carried
#1648 (the whole rebuild, cached: full, 2026-12-20T19:52:34+01:00), in log
order, joined to the transcript edit by check_id. For each coverage run with
by_func: what the edits since the previous coverage run did (pass-1 class)."""
import json, os, collections
D = os.path.dirname(os.path.abspath(__file__))
ROOT = os.environ["TODD_BUILDER_ROOT"]   # the project root on the builder host, as the guard log names it
T0 = '2026-12-20T19:52:34'
MANUAL = {'toolu_01AMD36PhsjrcSEnunzY7anB': 'comment', 'toolu_01JFEjxYhQwFsY1gfcz6cD8i': 'comment', 'toolu_01E38ZgabzogoeiMLrvVmpoe': 'comment'}
ed = {}
for l in open(os.path.join(D, 'classified.jsonl')):
    e = json.loads(l)
    if e['check_id']:
        ed[e['check_id']] = e
checks = [json.loads(l) for l in open(os.path.join(D, 'checks-mac.jsonl'))]
checks = sorted((c for c in checks if c['root'] == ROOT and (c['start'] or '') >= T0), key=lambda c: c['start'])
print(len(checks), 'checks; joined to a transcript edit:', sum(1 for c in checks if c['check_id'] in ed))
since = []
tot = collections.Counter()
for c in checks:
    e = ed.get(c['check_id'])
    if e is None:
        lab = 'no-transcript'
    elif e['kind'] != 'prod':
        lab = e['kind']
    else:
        cls = MANUAL.get(e['id'], e.get('cls'))
        lab = 'prod-' + str(cls) + ('' if e['ok'] else '-denied')
    since.append((lab, c['file'], c['cause'], e))
    for m in c['cov']:
        labs = collections.Counter(s[0] for s in since)
        body = sum(v for k, v in labs.items() if k.startswith(('prod-code', 'prod-create', 'prod-None')))
        lay = sum(v for k, v in labs.items() if k.startswith('prod-layout'))
        com = sum(v for k, v in labs.items() if k.startswith('prod-comment'))
        tot['cov runs'] += 1
        tot['cov ms'] += m['ms']
        if m.get('by_func'):
            tot['by_func runs'] += 1
            tot['by_func ms'] += m['ms']
            tot['by_func units'] += m['by_func']
            k = 'body edit since last map' if body else ('layout edit, no body edit' if lay else ('only comment edits' if com else 'no prod edit seen'))
            tot['by_func runs: ' + k] += 1
            tot['by_func ms: ' + k] += m['ms']
            if not body:
                print('BY_FUNC WITHOUT A BODY EDIT', c['start'][:19], c['file'], c['cause'], {x: m[x] for x in m if x != 'time'}, dict(labs))
        else:
            if com and not body and not lay:
                tot['runs after only comment edits, no by_func'] += 1
        since = [s for s in since[-1:] if False]
for k, v in sorted(tot.items()):
    print('%-50s %d' % (k, v))
# each code-unchanged production edit of the window and the next coverage run
print('--- code-unchanged production edits (guard) and the next coverage run of the root')
for i, c in enumerate(checks):
    e = ed.get(c['check_id'])
    if e and e['kind'] == 'prod' and e['ok'] and c['cause'] == 'code-unchanged':
        nxt = next(((d, m) for d in checks[i + 1:] for m in d['cov']), None)
        between = []
        if nxt:
            j = checks.index(nxt[0])
            between = [MANUAL.get(x['id'], x.get('cls')) if x and x['kind'] == 'prod' else (x['kind'] if x else '?') for x in (ed.get(d['check_id']) for d in checks[i + 1:j + 1])]
        print(c['start'][11:19], c['file'], MANUAL.get(e['id'], e.get('cls')), '-> next map', nxt and (nxt[0]['start'][11:19], nxt[0]['file'], nxt[1].get('units'), 'by_func', nxt[1].get('by_func'), nxt[1]['ms']), 'between:', dict(collections.Counter(map(str, between))))
