#!/usr/bin/env python3
"""Totals per local day (+01:00) and per window from classified.jsonl
(pass 1) and checks-mac.jsonl (the builder host's guard log, which also
holds the linux builder's rows). Writes per-day.csv and prints the windows."""
import json, os, re, csv, collections, datetime, statistics
D = os.path.dirname(os.path.abspath(__file__))
TZ = datetime.timezone(datetime.timedelta(hours=1))
MERGE = datetime.datetime(2026, 12, 20, 19, 37, 1, tzinfo=TZ)   # #1648 merged (6afe724a)
A0 = datetime.datetime(2026, 11, 15, tzinfo=TZ)                 # first transcript day with a production Go edit
TODD = re.compile(r'^/(?:home|Users)/[^/]+/Projects/todd[^/]*$')
# three code-unchanged edits whose file content is not recoverable, read by hand:
# doc comment above a func, trailing comment removed, doc comment between declarations
MANUAL = {'toolu_01AMD36PhsjrcSEnunzY7anB': 'comment', 'toolu_01JFEjxYhQwFsY1gfcz6cD8i': 'comment', 'toolu_01E38ZgabzogoeiMLrvVmpoe': 'comment'}


def t(s):
    s = re.sub(r'(\.\d{6})\d+', r'\1', s.replace('Z', '+00:00'))
    return datetime.datetime.fromisoformat(s).astimezone(TZ)


edits = [json.loads(l) for l in open(os.path.join(D, 'classified.jsonl'))]
checks = [json.loads(l) for l in open(os.path.join(D, 'checks-mac.jsonl'))]
end = max(t(c['end']) for c in checks if c['end'])
day = collections.defaultdict(collections.Counter)
for e in edits:
    if e['kind'] != 'prod' or not e['guarded']:
        continue
    cls = MANUAL.get(e['id'], e.get('cls'))
    unchanged = e['cause'] == 'code-unchanged'          # the guard's own Shape said: no Body differs
    te = t(e['ts'])
    for w in (te.strftime('%Y-%m-%d'), 'a' if A0 <= te <= end else None, 'b' if MERGE <= te <= end else None):
        if w is None:
            continue
        c = day[w]
        c['guarded'] += 1
        c['guarded_' + e['host']] += 1
        if not e['ok']:
            c['denied'] += 1
            continue
        c['allowed'] += 1
        c['guard_code_unchanged'] += unchanged
        c['lexer_layout_only'] += cls in ('comment', 'layout')
        c['unclassified'] += cls is None
        if e['tool'] == 'Edit':
            hc = e.get('hunk_class') or []
            c['edit_calls'] += 1
            c['hunk_tokens_equal'] += bool(hc) and all(h == 'tokens-equal' for h in hc)
        c['layout_in_func'] += cls == 'layout'
        c['layout_in_func_guard_agrees'] += cls == 'layout' and unchanged
        c['mixed'] += cls == 'code' and bool(e.get('lay_funcs'))
for c in checks:
    if c['end'] is None or c['ms'] is None:
        continue
    root = c['root']
    if root and not TODD.match(root):  # a scratch or test root; no root logged (before #891): kept
        continue
    te = t(c['end'])
    for w in (te.strftime('%Y-%m-%d'), 'a' if A0 <= te <= end else None, 'b' if MERGE <= te <= end else None):
        if w is None:
            continue
        d = day[w]
        d['checks'] += 1
        d['check_ms'] += c['ms']
        d['check_ms_noid'] += 0 if root else c['ms']
        for m in c['cov']:
            d['cov_runs'] += 1
            d['cov_ms'] += m.get('ms') or 0
            if m.get('by_func'):
                d['cov_by_func_runs'] += 1
                d['cov_by_func_ms'] += m.get('ms') or 0
                d['by_func_units'] += m['by_func']
                d['by_func_run_units'] += m.get('units') or 0
cols = ['guarded', 'guarded_linux', 'guarded_mac', 'denied', 'allowed', 'guard_code_unchanged', 'lexer_layout_only', 'unclassified', 'edit_calls',
        'hunk_tokens_equal', 'layout_in_func', 'layout_in_func_guard_agrees', 'mixed', 'checks', 'check_ms', 'check_ms_noid', 'cov_runs', 'cov_ms',
        'cov_by_func_runs', 'cov_by_func_ms', 'by_func_units', 'by_func_run_units']
w = csv.writer(open(os.path.join(D, 'per-day.csv'), 'w'))
w.writerow(['day'] + cols)
for k in sorted(day):
    w.writerow([k] + [day[k][c] for c in cols])
print('log ends', end.isoformat())
days = [k for k in day if k[0] == '2']
for name in ('a', 'b'):
    c = day[name]
    lo = A0 if name == 'a' else MERGE
    act = [k for k in days if day[k]['guarded'] and lo.strftime('%Y-%m-%d') <= k]
    print('== window', name, lo.isoformat(), '->', end.isoformat(), 'calendar days %.2f' % ((end - lo).total_seconds() / 86400), 'days with a guarded prod edit', len(act))
    for k in cols:
        print('  %-28s %d' % (k, c[k]))
    print('  guard wall h %.1f' % (c['check_ms'] / 3.6e6), ' per calendar day h %.2f' % (c['check_ms'] / 3.6e6 / ((end - lo).total_seconds() / 86400)))
    n = c['layout_in_func']
    print('  estimate: %d x 125 ms = %.2f s; x 2.8 s = %.1f s; x 11.1 s = %.1f s; share of guard wall %.5f %% .. %.5f %% (max %.5f %%)' % (
        n, n * .125, n * 2.8, n * 11.1, 100 * n * 125 / c['check_ms'], 100 * n * 2800 / c['check_ms'], 100 * n * 11100 / c['check_ms']))
