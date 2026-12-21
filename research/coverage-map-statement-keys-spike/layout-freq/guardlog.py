#!/usr/bin/env python3
"""Reads a todd guard log (hook-metrics.jsonl, plain or .gz) by its JSON
fields and writes one row per check: checks-<name>.jsonl with start time,
root, file, verdict, cause, ms and the check's `coverage map` rows.
A `check` row without check_id (old format) gets root null."""
import json, gzip, sys, os
src, name = sys.argv[1], sys.argv[2]
D = os.path.dirname(os.path.abspath(__file__))
op = gzip.open if src.endswith('.gz') else open
starts, covs, checks = {}, {}, []
for line in op(src, 'rt'):
    try:
        r = json.loads(line)
    except ValueError:
        continue
    m = r.get('msg')
    cid = r.get('check_id')
    if m == 'check start':
        starts[cid] = r
    elif m == 'coverage map':
        covs.setdefault(cid, []).append({k: v for k, v in r.items() if k not in ('level', 'msg', 'check_id')})
    elif m == 'check':
        checks.append(r)
out = open(os.path.join(D, 'checks-%s.jsonl' % name), 'w')
for r in checks:
    cid = r.get('check_id')
    s = starts.get(cid) if cid else None
    out.write(json.dumps(dict(end=r['time'], check_id=cid, root=s.get('root') if s else None, start=s.get('time') if s else None,
                              file=r.get('file'), verdict=r.get('verdict'), cause=r.get('cause'), ms=r.get('ms'),
                              cov=covs.get(cid, []) if cid else [])) + '\n')
# coverage map rows whose check wrote no `check` row (killed, deadline)
done = {r.get('check_id') for r in checks}
for cid, cv in covs.items():
    if cid not in done:
        s = starts.get(cid) or {}
        out.write(json.dumps(dict(end=None, check_id=cid, root=s.get('root'), start=s.get('time'), file=s.get('file'), verdict=None, cause=None, ms=None, cov=cv)) + '\n')
