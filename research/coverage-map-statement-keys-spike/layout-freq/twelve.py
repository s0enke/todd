#!/usr/bin/env python3
"""The layout-only edits that change a function's Layout (pass 1, class
layout): what the builder did next in the same root until the first check
with a `coverage map` row, and whether one of those edits changed the same
function's body (then today's rerun of its units would be due anyway)."""
import json, os, re, datetime
D = os.path.dirname(os.path.abspath(__file__))
edits = sorted((json.loads(l) for l in open(os.path.join(D, 'classified.jsonl'))), key=lambda e: e['ts'])
lay = [e for e in edits if e['kind'] == 'prod' and e.get('cls') == 'layout' and e['ok']]
raw = {}
ids = {e['id'] for e in lay}
for l in open(os.path.join(D, 'edits.jsonl')):
    if '"toolu_' in l[:4000]:
        r = json.loads(l)
        if r['id'] in ids:
            raw[r['id']] = r
for e in lay:
    f = e['lay_funcs'][0]
    r = raw[e['id']]
    print('=====', e['ts'][:19] + 'Z', e['host'], e['rel'], 'func', f, 'lines %d -> %d' % (e['old_lines'], e['new_lines']))
    print('    old: ' + r['old'][:300].replace('\n', '\n         '))
    print('    new: ' + r['new'][:300].replace('\n', '\n         '))
    same = False
    n = 0
    for x in edits:
        if x['ts'] <= e['ts'] or x['root'] != e['root'] or x['host'] != e['host'] or not x['guarded']:
            continue
        n += 1
        hit = x['rel'] == e['rel'] and f in (x.get('body_funcs') or []) + (x.get('removed') or [])
        same = same or hit
        cov = [{k: v for k, v in c.items() if k in ('ms', 'units', 'by_func', 'by_test', 'by_dir', 'whole_pkgs', 'cached', 'problem')} for c in x['cov']]
        for c in cov:
            if 'problem' in c:
                c['problem'] = c['problem'][:40]
        print('   +%5ds %-5s %-7s %-45s %-9s %-16s %s%s' % ((datetime.datetime.fromisoformat(x['ts'].replace('Z', '+00:00')) - datetime.datetime.fromisoformat(e['ts'].replace('Z', '+00:00'))).total_seconds(),
              'ok' if x['ok'] else 'DENY', x['kind'], x['rel'][-45:], str(x.get('cls')), str(x['cause']), 'SAME-FUNC-BODY ' if hit else '', cov or ''))
        if cov or n >= 12:
            break
    print('   => same function body changed before the next map run:', same)
