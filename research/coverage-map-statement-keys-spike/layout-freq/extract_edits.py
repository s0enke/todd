#!/usr/bin/env python3
"""Extract every Edit/MultiEdit/Write tool call on a .go file from Claude Code
transcripts of todd-related project dirs, with its tool result.
Output: edits.jsonl (one row per hunk)."""
import json, glob, os, sys
OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'edits.jsonl')
HERE = os.path.dirname(os.path.abspath(__file__))
# linux host (this machine): its own transcripts; mac = the builder host, copied to mac/projects
dirs = [d for d in glob.glob(os.path.expanduser('~/.claude/projects/*')) if 'todd' in os.path.basename(d).lower()]
dirs += glob.glob(os.path.join(HERE, 'mac', 'projects', '*'))
rows = []
nfiles = 0
def guard_rows(content):
    """The guard's metric rows of this check, as the hook's systemMessage carries them (JSON lines).
    Kept: every row but 'failing test'; argv cut to 300 chars."""
    out = []
    if not isinstance(content, str):
        return out
    for l in content.split('\n'):
        l = l.strip()
        if not l.startswith('{'):
            continue
        try:
            g = json.loads(l)
        except Exception:
            continue
        if g.get('msg') in ('failing test', 'pass 1 progress', 'pass 1 own build', 'store hit', 'store miss'):
            continue
        if 'argv' in g:
            g['argv'] = ' '.join(map(str, g['argv']))[:300] if isinstance(g['argv'], list) else str(g['argv'])[:300]
        g.pop('stderr', None); g.pop('output', None); g.pop('level', None)
        out.append(g)
    return out
for d in sorted(dirs):
    for f in glob.glob(os.path.join(d, '**', '*.jsonl'), recursive=True):
        nfiles += 1
        uses = {}
        hooks = {}
        results = {}
        try:
            fh = open(f, errors='replace')
        except OSError:
            continue
        for line in fh:
            if '"tool_use"' not in line and '"tool_result"' not in line and '"PreToolUse:' not in line:
                continue
            try:
                r = json.loads(line)
            except Exception:
                continue
            if r.get('type') == 'api-request-blob':
                continue  # a copy of the assistant message without timestamp
            att = r.get('attachment')
            if isinstance(att, dict) and att.get('hookEvent') == 'PreToolUse' and att.get('hookName') in ('PreToolUse:Edit', 'PreToolUse:Write', 'PreToolUse:MultiEdit'):
                h = hooks.setdefault(att.get('toolUseID'), [])
                h.append(dict(type=att.get('type'), ts=r.get('timestamp'), stdout=att.get('stdout'), stderr=att.get('stderr'),
                              exit=att.get('exitCode'), cmd=att.get('command'), dur=att.get('durationMs'),
                              content=att.get('content') if att.get('type') != 'hook_system_message' else None,
                              guard=guard_rows(att.get('content')) if att.get('type') == 'hook_system_message' else None,
                              blocking=att.get('blockingError')))
                continue
            msg = r.get('message') or {}
            content = msg.get('content')
            if not isinstance(content, list):
                continue
            for c in content:
                if not isinstance(c, dict):
                    continue
                if c.get('type') == 'tool_use' and c.get('name') in ('Edit', 'MultiEdit', 'Write'):
                    inp = c.get('input') or {}
                    fp = inp.get('file_path') or ''
                    if not fp.endswith('.go'):
                        continue
                    uses[c['id']] = dict(ts=r.get('timestamp'), tool=c['name'], input=inp, cwd=r.get('cwd'),
                                         session=r.get('sessionId'), host='mac' if '/mac/projects/' in f else 'linux', sidechain=r.get('isSidechain'),
                                         agent=r.get('agentId'), transcript=f, branch=r.get('gitBranch'))
                elif c.get('type') == 'tool_result':
                    cont = c.get('content')
                    if isinstance(cont, list):
                        cont = '\n'.join(x.get('text', '') for x in cont if isinstance(x, dict))
                    results[c.get('tool_use_id')] = dict(is_error=bool(c.get('is_error')), text=(cont or '')[:3000],
                                                          rts=r.get('timestamp'),
                                                          tur=r.get('toolUseResult') if isinstance(r.get('toolUseResult'), dict) else None)
        for uid, u in uses.items():
            res = results.get(uid)
            inp = u.pop('input')
            base = dict(u, id=uid, file=inp.get('file_path'), hooks=hooks.get(uid),
                        is_error=res['is_error'] if res else None,
                        result=res['text'] if res else None, rts=res['rts'] if res else None)
            tur = (res or {}).get('tur') or {}
            if u['tool'] == 'Edit':
                rows.append(dict(base, hunk=0, old=inp.get('old_string', ''), new=inp.get('new_string', ''),
                                 replace_all=bool(inp.get('replace_all')), orig=tur.get('originalFile')))
            elif u['tool'] == 'MultiEdit':
                for i, e in enumerate(inp.get('edits') or []):
                    rows.append(dict(base, hunk=i, old=e.get('old_string', ''), new=e.get('new_string', ''),
                                     replace_all=bool(e.get('replace_all')), orig=tur.get('originalFile')))
            else:
                rows.append(dict(base, hunk=0, old=None, new=inp.get('content', ''), replace_all=False,
                                 orig=tur.get('originalFile'), wtype=tur.get('type')))
# the same tool_use can be in a resumed session's copy: dedupe by id+hunk
seen = set(); out = []
for r in sorted(rows, key=lambda r: (r['ts'] or '', r['id'], r['hunk'])):
    k = (r['id'], r['hunk'])
    if k in seen: continue
    seen.add(k); out.append(r)
with open(OUT, 'w') as fh:
    for r in out:
        fh.write(json.dumps(r) + '\n')
print('dirs', len(dirs), 'transcripts', nfiles, 'hunks', len(out), 'dupes dropped', len(rows) - len(out), file=sys.stderr)
