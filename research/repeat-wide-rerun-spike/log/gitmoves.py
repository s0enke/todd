#!/usr/bin/env python3
"""Bash tool calls in the builder's transcripts that may move the git tree
(checkout, switch, pull, merge, rebase, reset, stash, cherry-pick, restore,
revert, apply, am; gh pr checkout/merge), from a UTC time on.
Reads the tool_use input.command (shlex tokens), not free text.
usage: gitmoves.py <projects dir> <from UTC iso> <out.jsonl>"""
import json, glob, os, sys, shlex
src, frm, out = sys.argv[1], sys.argv[2], sys.argv[3]
MOVES = {'checkout', 'switch', 'pull', 'merge', 'rebase', 'reset', 'stash', 'cherry-pick', 'restore', 'revert', 'apply', 'am'}
SEPS = {';', '&&', '||', '|', '&', '(', ')', '\n'}


def moves(cmd):
    try:
        lex = shlex.shlex(cmd, posix=True, punctuation_chars=True)
        lex.whitespace_split = True
        toks = list(lex)
    except ValueError:
        toks = cmd.split()
    found = []
    for i, t in enumerate(toks):
        if t not in ('git', 'gh'):
            continue
        if i > 0 and toks[i - 1] not in SEPS and not ('=' in toks[i - 1]) and toks[i - 1] not in ('then', 'do', 'else', 'time', 'exec'):
            continue
        j = i + 1
        while j < len(toks) and toks[j].startswith('-'):
            j += 2 if toks[j] in ('-C', '-c', '--git-dir', '--work-tree') else 1
        sub = toks[j] if j < len(toks) else ''
        if t == 'git' and sub in MOVES:
            found.append('git ' + sub)
        if t == 'gh' and sub == 'pr' and j + 1 < len(toks) and toks[j + 1] in ('checkout', 'merge'):
            found.append('gh pr ' + toks[j + 1])
    return found


seen, rows = set(), []
for f in glob.glob(os.path.join(src, '**', '*.jsonl'), recursive=True):
    if os.path.basename(f).startswith('._'):
        continue
    for line in open(f, errors='replace'):
        if '"Bash"' not in line or '"tool_use"' not in line:
            continue
        try:
            r = json.loads(line)
        except ValueError:
            continue
        if r.get('type') == 'api-request-blob' or (r.get('timestamp') or '') < frm:
            continue
        content = (r.get('message') or {}).get('content')
        if not isinstance(content, list):
            continue
        for c in content:
            if isinstance(c, dict) and c.get('type') == 'tool_use' and c.get('name') == 'Bash' and c['id'] not in seen:
                seen.add(c['id'])
                cmd = (c.get('input') or {}).get('command') or ''
                m = moves(cmd)
                if m:
                    rows.append(dict(ts=r['timestamp'], cwd=r.get('cwd'), moves=m, cmd=cmd[:300], id=c['id']))
rows.sort(key=lambda r: r['ts'])
with open(out, 'w') as fh:
    for r in rows:
        fh.write(json.dumps(r) + '\n')
print(len(seen), 'bash calls', len(rows), 'with a tree-moving git command', file=sys.stderr)
