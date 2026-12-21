#!/usr/bin/env python3
"""Pass 2, written apart from pass 1 (no golex.py, no edits.jsonl, no
classified.jsonl): reads the raw transcripts again and decides by lines.

  layout-only edit   the guard allowed it as code-unchanged (the hook's own
                     additionalContext "todd allow: code-unchanged"): the
                     real Shape found no Body, skeleton or import change
  changes Layout     from the tool result's structuredPatch: the removed
                     lines and the added lines, each without comments and
                     white space, differ as lists (a token is on another
                     line, or the lines after shift), and the first changed
                     line lies inside a function: after a column-0 `func`
                     line and before its column-0 `}` (gofmt's layout), read
                     from originalFile, else from the patch's context lines
Prints counts per window and the edits found; writes pass2.jsonl."""
import json, glob, os, re, sys, datetime, collections, subprocess
REPO = os.environ.get("TODD_REPO", ".")   # a todd checkout with full history
GIT = collections.Counter()
GITWHY = collections.Counter()

HERE = os.path.dirname(os.path.abspath(__file__))
PROD = re.compile(r'^/(?:home|Users)/[^/]+/Projects/todd[^/]*/(?:internal|cmd)/(?!.*/testdata/).*(?<!_test)\.go$')
COMMENT = re.compile(r'"(?:\\.|[^"\\\n])*"|\'(?:\\.|[^\'\\\n])*\'|`[^`]*`|(//[^\n]*)|(/\*.*?\*/)', re.S)
TZ = datetime.timezone(datetime.timedelta(hours=1))
A0 = datetime.datetime(2026, 11, 15, tzinfo=TZ)
MERGE = datetime.datetime(2026, 12, 20, 19, 37, 1, tzinfo=TZ)
END = datetime.datetime(2026, 12, 21, 19, 11, 13, tzinfo=TZ)


def code(line):
    """line without comments and white space (a comment that spans lines is
    not followed: gofmt'd todd code has none in function bodies)."""
    return re.sub(r'\s+', '', COMMENT.sub(lambda m: '' if m.group(1) or m.group(2) else m.group(0), line))


def inside(lines, at):
    """Whether line index at of lines is inside a function: the nearest
    column-0 line above that is not a comment or blank starts a func and
    does not end it."""
    for i in range(at, -1, -1):
        l = lines[i]
        if i < at and l.startswith('}'):
            return False
        if l.startswith('func '):
            if i == at:
                return False
            return not l.rstrip().endswith('}')   # a one-line func has no line inside
        if i < at and l[:1] not in ('\t', ' ', '', '/') and not l.startswith('}'):
            if l.startswith(')') and l.rstrip().endswith('{'):
                return True   # the last line of a func signature that spans lines
            return False      # another top-level declaration, or the `)` that ends one
    return False if lines[0].startswith(('//', 'package ', '/*')) else None  # above the package clause; a patch's first line otherwise


BLOBS = {}


def blobs(rel):
    """every version of rel in the repo's history (all refs), as line lists"""
    if rel not in BLOBS:
        out = subprocess.run(['git', '-C', REPO, 'log', '--all', '--format=%H', '--', rel], capture_output=True, text=True).stdout.split()
        got, seen_ = [], set()
        for h in out:
            b = subprocess.run(['git', '-C', REPO, 'show', h + ':' + rel], capture_output=True, text=True)
            if b.returncode == 0 and b.stdout not in seen_:
                seen_.add(b.stdout)
                got.append(b.stdout.split('\n'))
        BLOBS[rel] = got
    return BLOBS[rel]


def from_git(rel, old, k):
    """inside() of the hunk's first changed line in each blob that holds the
    lines around it: the old side whole, else ever fewer lines around the
    first changed one (the file between two commits is in no blob). True or
    False if all places found agree, else None."""
    for lo, hi in ((0, len(old)), (max(0, k - 3), k + 2), (max(0, k - 3), k), (max(0, k - 2), k), (k, k + 3)):
        want = old[lo:hi]
        if len([l for l in want if l.strip()]) < 2:
            continue
        votes = set()
        for lines in blobs(rel):
            flat = [l.replace('\t', '  ') for l in lines]  # a patch without originalFile shows a tab as two spaces
            for i in range(len(lines) - len(want) + 1):
                if flat[i:i + len(want)] == want:
                    votes.add(inside(lines, min(i + k - lo, len(lines) - 1)))
        if votes:
            GITWHY[(lo - k, hi - k, len(votes))] += 1
            return votes.pop() if len(votes) == 1 else None
    GITWHY['not found'] += 1
    return None


def judge(patch, orig, rel=None):
    """(changes lines, inside a function) for a structuredPatch."""
    moved, ins = False, []
    for h in patch:
        old = [l[1:] for l in h['lines'] if l[:1] in (' ', '-')]
        new = [l[1:] for l in h['lines'] if l[:1] in (' ', '+')]
        if [code(l) for l in old] == [code(l) for l in new]:
            continue
        moved = True
        first = next(i for i, l in enumerate(h['lines']) if l[:1] in ('+', '-'))
        k = sum(1 for l in h['lines'][:first] if l[:1] in (' ', '-'))  # index in the old side
        if orig is not None:
            ins.append(inside(orig.split('\n'), h['oldStart'] - 1 + k))
        else:
            # without the file: the patch's old side from its first line; a first changed line at column 0 is outside
            chg = [l[1:] for l in h['lines'] if l[:1] in ('+', '-') and l[1:].strip()]
            if all(l[:1] not in ('\t', ' ') for l in chg):
                ins.append(False)
            else:
                v = inside(old, k)
                if v is None and rel:
                    v = from_git(rel, old, k)
                    GIT[v] += 1
                ins.append(v)
    return moved, ins


dirs = [d for d in glob.glob(os.path.expanduser('~/.claude/projects/*')) if 'todd' in os.path.basename(d).lower()]
dirs += glob.glob(os.path.join(HERE, 'mac', 'projects', '*'))
seen = set()
rows = []
for d in sorted(dirs):
    for f in glob.glob(os.path.join(d, '**', '*.jsonl'), recursive=True):
        uses, allow, res = {}, {}, {}
        for line in open(f, errors='replace'):
            if 'tool_use' not in line and 'tool_result' not in line and 'PreToolUse:' not in line:
                continue
            try:
                r = json.loads(line)
            except ValueError:
                continue
            t = r.get('type')
            if t == 'assistant' and r.get('timestamp'):
                for b in r.get('message', {}).get('content') or []:
                    if isinstance(b, dict) and b.get('type') == 'tool_use' and b.get('name') in ('Edit', 'Write', 'MultiEdit'):
                        p = (b.get('input') or {}).get('file_path') or ''
                        if PROD.match(p):
                            uses[b['id']] = (r['timestamp'], b['name'], p)
            elif t == 'attachment':
                a = r.get('attachment') or {}
                if a.get('type') == 'hook_success' and a.get('hookEvent') == 'PreToolUse' and a.get('stdout'):
                    try:
                        ctx = json.loads(a['stdout'])['hookSpecificOutput']['additionalContext']
                    except (ValueError, KeyError, TypeError):
                        continue
                    if ctx.startswith('todd allow: '):
                        allow[a.get('toolUseID')] = ctx[len('todd allow: '):].split(' ')[0]
            elif t == 'user':
                c = r.get('message', {}).get('content')
                if isinstance(c, list):
                    for b in c:
                        if isinstance(b, dict) and b.get('type') == 'tool_result':
                            res[b.get('tool_use_id')] = (bool(b.get('is_error')), r.get('toolUseResult'))
        for i, (ts, name, p) in uses.items():
            if i in seen or i not in res:
                continue
            seen.add(i)
            err, tur = res[i]
            when = datetime.datetime.fromisoformat(ts.replace('Z', '+00:00')).astimezone(TZ)
            row = dict(id=i, ts=ts, when=when, tool=name, file=p, err=err, cause=allow.get(i))
            if not err and row['cause'] == 'code-unchanged' and isinstance(tur, dict):
                patch = tur.get('structuredPatch') or []
                row['moved'], row['inside'] = judge(patch, tur.get('originalFile'), p.split('/Projects/')[1].split('/', 1)[1])
                row['has_orig'] = tur.get('originalFile') is not None
            rows.append(row)
out = open(os.path.join(HERE, 'pass2.jsonl'), 'w')
for name, lo in (('a', A0), ('b', MERGE)):
    c = collections.Counter()
    for r in rows:
        if not (lo <= r['when'] <= END) or r['err'] or r['cause'] is None:
            continue
        c['allowed production edits (hook said allow)'] += 1
        if r['cause'] != 'code-unchanged':
            continue
        c['code-unchanged (layout-only, the guard\'s Shape)'] += 1
        if not r.get('moved'):
            c['  no token on another line'] += 1
        elif any(x is True for x in r['inside']):
            c['  CHANGES LAYOUT INSIDE A FUNCTION'] += 1
            if name == 'a':
                print('   ', r['ts'][:19], r['file'].split('/Projects/')[1], 'orig' if r['has_orig'] else 'patch only', r['id'])
        elif any(x is None for x in r['inside']):
            c['  lines move, place unknown'] += 1
            if name == 'a':
                print('    ?', r['ts'][:19], r['file'].split('/Projects/')[1], r['id'])
        else:
            c['  lines move outside functions'] += 1
    print('== window', name)
    for k, v in c.items():
        print('  %-52s %d' % (k, v))
print('git fallback votes', dict(GIT), 'blobs agreeing sets by size', dict(GITWHY))
for r in rows:
    r['when'] = r['when'].isoformat()
    out.write(json.dumps(r) + '\n')
