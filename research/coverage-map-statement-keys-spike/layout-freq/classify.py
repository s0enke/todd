#!/usr/bin/env python3
"""Pass 1: classify every Edit/Write on a .go file (edits.jsonl, from
extract_edits.py) by what it does to each function's Body and Layout, with
golex.py as the stand-in for todd's Go Shape. Writes classified.jsonl (one
row per tool call, without file contents).

class (production files, where before and after content are known):
  layout   no function's body differs, nothing outside functions differs,
           no function added or removed, and >= 1 function's Layout differs
           (token kind + line relative to the func keyword): the #214 case
  comment  as above, but no Layout differs (comment text, trailing comment,
           doc comment, blank lines between declarations)
  code     anything else; lay_funcs then lists the functions whose body is
           equal and whose Layout differs beside the code change ("mixed")
  noop     text equal
hunk_class (the task's hunk rule, old_string against new_string alone):
  tokens-equal / tokens-differ
"""
import json, re, sys, os, subprocess, datetime
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import golex

D = os.path.dirname(os.path.abspath(__file__))
PROD = re.compile(r'^(/(?:home|Users)/[^/]+/Projects/todd[^/]*)/((?:internal|cmd)/.*\.go)$')
ANYGO = re.compile(r'^(/(?:home|Users)/[^/]+/Projects/todd[^/]*)/(.*\.go)$')


REPO = os.environ.get("TODD_REPO", ".")   # a todd checkout with full history
_commits = {}
_blobs = {}
ALLOW = re.compile(r'^todd allow: ([\w-]+)')
DENY = re.compile(r'^PreToolUse:(?:Edit|Write) hook error: ([\w-]+):')


def git_before(rel, ts, hunks):
    """A committed version of rel (any ref) that holds every old_string, the
    nearest in commit time to ts: for a tool result without originalFile."""
    if rel not in _commits:
        o = subprocess.run(['git', '-C', REPO, 'log', '--all', '--format=%H %ct', '--', rel], capture_output=True, text=True).stdout
        _commits[rel] = [(int(l.split()[1]), l.split()[0]) for l in o.splitlines()]
    t = datetime.datetime.fromisoformat(ts.replace('Z', '+00:00')).timestamp()
    for ct, h in sorted(_commits[rel], key=lambda c: abs(c[0] - t))[:60]:
        if (h, rel) not in _blobs:
            _blobs[(h, rel)] = subprocess.run(['git', '-C', REPO, 'show', h + ':' + rel], capture_output=True, text=True).stdout
        b = _blobs[(h, rel)]
        if b and all((old or '') in b and ((new or '') in (old or '') or (new or '') not in b) for _, old, new, _ in hunks):  # holds the old text and not yet the new
            return b
    return None


def kind_of(rel):
    if '/testdata/' in rel or rel.startswith(('research/', 'poc/')):
        return 'other'
    if rel.endswith('_test.go'):
        return 'test'
    if rel.startswith(('internal/', 'cmd/')):
        return 'prod'
    return 'other'


def compare(before, after):
    fb, rb = golex.decls(before)
    fa, ra = golex.decls(after)
    body, lay, added, removed = [], [], [], []
    for k, f in fa.items():
        g = fb.get(k)
        if g is None:
            added.append(k)
        elif g.body != f.body:
            body.append(k)
        elif g.layout != f.layout:
            lay.append(k)
    removed = [k for k in fb if k not in fa]
    rest = rb != ra
    if before == after:
        cls = 'noop'
    elif not (body or added or removed or rest):
        cls = 'layout' if lay else 'comment'
    else:
        cls = 'code'
    return dict(cls=cls, body_funcs=body, lay_funcs=lay, added=added, removed=removed, rest=rest)


def main():
    calls = {}
    order = []
    for line in open(os.path.join(D, 'edits.jsonl')):
        r = json.loads(line)
        m = ANYGO.match(r['file'])
        if not m:
            continue
        c = calls.get(r['id'])
        if c is None:
            c = calls[r['id']] = dict(r, hunks=[])
            order.append(r['id'])
        c['hunks'].append((r.get('hunk') or 0, r.get('old'), r.get('new'), r.get('replace_all')))
    order.sort(key=lambda i: calls[i]['ts'])
    state = {}  # (host, file) -> content after the last successful call seen
    out = open(os.path.join(D, 'classified.jsonl'), 'w')
    for i in order:
        c = calls[i]
        root, rel = ANYGO.match(c['file']).groups()
        row = dict(ts=c['ts'], host=c['host'], session=c['session'], sidechain=c['sidechain'], agent=c.get('agent'),
                   id=i, tool=c['tool'], root=root, rel=rel, kind=kind_of(rel), branch=c.get('branch'),
                   ok=not c['is_error'], rts=c.get('rts'))
        guard = []
        hookdur = None
        for h in c.get('hooks') or []:
            if h.get('guard'):
                guard = h['guard']
            if h.get('dur') is not None and h.get('type') == 'hook_success':
                hookdur = h['dur']
        if not c['is_error']:
            pass
        res = c.get('result') or ''
        row['denied'] = bool(c['is_error'] and 'hook error' in res)
        row['deny_text'] = res[:160] if c['is_error'] else None
        row['hook_ms'] = hookdur
        chk = [g for g in guard if g.get('msg') == 'check']
        st = [g for g in guard if g.get('msg') == 'check start']
        cov = [g for g in guard if g.get('msg') == 'coverage map']
        row['check_id'] = (chk or st or [{}])[0].get('check_id')
        row['guard_root'] = st[0].get('root') if st else None
        row['verdict'] = chk[0].get('verdict') if chk else None
        row['cause'] = chk[0].get('cause') if chk else None
        row['check_ms'] = chk[0].get('ms') if chk else None
        if row['cause'] is None:
            for h in c.get('hooks') or []:
                if h.get('type') == 'hook_success' and h.get('stdout'):
                    try:
                        m = ALLOW.match(json.loads(h['stdout'])['hookSpecificOutput']['additionalContext'])
                    except (ValueError, KeyError, TypeError):
                        m = None
                    if m:
                        row['cause'], row['verdict'], row['cause_from'] = m.group(1), 'allow', 'additionalContext'
            m = DENY.match(res) if c['is_error'] else None
            if m:
                row['cause'], row['verdict'], row['cause_from'] = m.group(1), 'deny', 'tool_result'
        row['cov'] = [{k: v for k, v in g.items() if k not in ('msg', 'check_id')} for g in cov]
        row['guarded'] = bool(guard) or row['denied']
        hunks = sorted(c['hunks'])
        # the hunk rule
        if c['tool'] != 'Write':
            hc = []
            for _, old, new, _ in hunks:
                eq = golex.strip(golex.scan(old or '')) == golex.strip(golex.scan(new or ''))
                hc.append('tokens-equal' if eq and old != new else ('same' if old == new else 'tokens-differ'))
            row['hunk_class'] = hc
            row['old_lines'] = sum((h[1] or '').count('\n') + 1 for h in hunks)
            row['new_lines'] = sum((h[2] or '').count('\n') + 1 for h in hunks)
        key = (c['host'], c['file'])
        before = c.get('orig')
        src = 'orig'
        if c['is_error'] or (before is None and c['tool'] != 'Write'):
            before = state.get(key)
            src = 'state'
        if c['tool'] != 'Write' and row['kind'] == 'prod' and (before is None or any((h[1] or '') not in before for h in hunks)):
            before = git_before(rel, c['ts'], hunks)
            src = 'git'
        after = None
        if c['tool'] == 'Write':
            after = hunks[0][2]
            if before is None and not c['is_error']:
                row['created'] = True
        elif before is not None:
            after = before
            for _, old, new, ra in hunks:
                if old not in after:
                    after = None
                    break
                after = after.replace(old, new) if ra else after.replace(old, new, 1)
        row['src'] = src if (before is not None and after is not None) else None
        if row['kind'] == 'prod' and before is not None and after is not None:
            row.update(compare(before, after))
        elif row['kind'] == 'prod' and c['tool'] == 'Write' and before is None:
            row['cls'] = 'create' if not c['is_error'] else None
        else:
            row.setdefault('cls', None)
        if not c['is_error'] and after is not None:
            state[key] = after
        out.write(json.dumps(row) + '\n')
    out.close()


if __name__ == '__main__':
    main()
