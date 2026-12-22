#!/usr/bin/env python3
# SPIKE #1633: one line per check of the gain run, from the steps log and
# the metrics rows between two steps' first lines.
import json, sys

# usage: gain-report.py <gain dir>: the directory the gain-*.sh scripts wrote
# (/s/gain in the container), with steps.log and metrics.jsonl.
g = sys.argv[1]
rows = []
for line in open(g + '/metrics.jsonl'):
    try:
        rows.append(json.loads(line))
    except ValueError:
        rows.append({})
steps = []
for line in open(g + '/steps.log'):
    f = line.rstrip('\n').split('\t')
    if len(f) < 6:
        continue
    steps.append((f[0], int(f[4].split('=')[1]), f[3], f[5]))
for i, (name, start, secs, verdict) in enumerate(steps):
    end = steps[i + 1][1] - 1 if i + 1 < len(steps) else len(rows)
    seg = rows[start - 1:end]
    seg = [r for r in seg if r.get('check_id') == seg[0].get('check_id')]  # the tests this check runs are todd's own: they log their checks to the same file
    check = [r for r in seg if r.get('msg') == 'check']
    maps = [r for r in seg if r.get('msg') == 'coverage map']
    choice = [r for r in seg if r.get('msg') == 'spike choice']
    proven = [r for r in seg if r.get('msg') == 'spike proven']
    proven += [r for r in seg if r.get('msg') == 'spike refresh']
    tools = [r for r in seg if r.get('msg') == 'tool run']
    print(f'{name}: {verdict} | {secs}')
    for r in check:
        print('   check ms=%s verdict=%s cause=%s' % (r.get('ms'), r.get('verdict'), r.get('cause')))
    for r in maps:
        print('   map   ms=%s cached=%s units=%s total=%s %s' % (r.get('ms'), r.get('cached'), r.get('units'), r.get('total'), {k: v for k, v in r.items() if k.startswith('by_') or k in ('whole_pkgs', 'problem', 'timed_out')}))
    for r in choice:
        print('   choice ' + ' '.join(f'{k}={r[k]}' for k in ('ms', 'last_green_ms', 'read_ms', 'list_ms', 'picked', 'gate', 'last_green', 'proven', 'asked', 'all') if k in r))
    for r in proven:
        print('   proven ' + ' '.join(f'{k}={v}' for k, v in r.items() if k not in ('time', 'level', 'check_id')))
    tools.sort(key=lambda r: -r.get('ms', 0))
    print('   tool runs: n=%d sum_ms=%d' % (len(tools), sum(r.get('ms', 0) for r in tools)))
    for r in tools[:5]:
        print('      %6d ms exit=%s %s' % (r.get('ms', 0), r.get('exit'), ' '.join(r.get('argv', []))[:110].replace('\n', ' ')))
