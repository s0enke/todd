"""Collapse far.py's trigger labels into exclusive kinds and print the
tables of part 3. Usage: python3 -I kinds.py far-checks.jsonl checks-7d.jsonl"""
import collections, json, sys

Q115 = '2026-12-17T21:58:35+01:00'  # merge of #1477 (types answered); consts: #1474 at 20:37:57
rows = [json.loads(l) for l in open(sys.argv[1])]
win = [json.loads(l) for l in open(sys.argv[2])]
total = sum(c['ms'] or 0 for c in win)


def move(r):
    return 'upstream' if r['upstream_since'] else 'git' if r['git_since'] else 'none'


def kinds(r):
    k = set()
    for t in r['triggers']:
        if 'new method' in t or 'method on a type' in t:
            k.add('M')
        elif t.startswith('old file: new init') or t.startswith('new file: added'):
            k.add('I')  # init, blank or dot import, directive, var with a call
        elif t.startswith('skeleton:'):
            changed = t.split('|')[0]
            k.add('V' if ('var' in changed or 'directive' in changed) else 'T+')
        elif t.startswith('const/type changed'):
            k.add('T')
        elif t.startswith('new package'):
            k.add('P')
        elif t.startswith('test file'):
            k.add('W')
        elif t.startswith('imports'):
            k.add('Im')
        elif t.startswith('?'):
            k.add('U')
    return k


NAMES = [
    ('M', 'new method on a type that already existed (old or new file)'),
    ('V', 'var changed, removed, or added with a call or directive'),
    ('T+', 'type/const changed with another declaration change in the dir (new func, import, var, new file): Q115 does not answer'),
    ('MIX', 'two or more of the three above'),
    ('I', 'init, blank import or directive added'),
    ('T<', 'type/const changed alone, before Q115 was merged (fell back then; answered today)'),
    ('T>', 'type/const changed alone, after Q115 was merged (answered by users: no fallback unless no answer)'),
    ('P', 'new package (runs whole; no importer fallback)'),
    ('W', 'test file: non-test code changed (its package runs whole, counted as 1 in whole_pkgs)'),
    ('Im', 'import change only (deps listed; whole only if relinked: not visible)'),
    ('U', 'unclassified: a changed file\'s content could not be rebuilt'),
    ('N+', 'unclassified: no trigger found in the edits, deps listed (change outside Edit/Write?)'),
    ('N-', 'no trigger, no deps listing: stale units against the last green only (no fallback)'),
]


def kind(r):
    k = kinds(r)
    d = k & {'M', 'V', 'T+'}
    if len(d) > 1:
        return 'MIX'
    if d:
        return next(iter(d))
    if 'I' in k:
        return 'I'
    if 'T' in k:
        return 'T<' if r['id'] < Q115 else 'T>'
    for x in ('P', 'W', 'Im', 'U'):
        if x in k:
            return x
    return 'N+' if r['deps_before'] else 'N-'


for r in rows:
    r['kind'] = kind(r)
    r['kinds'] = sorted(kinds(r))
    r['move'] = move(r)


def table(sel, title):
    print('\n' + title, '| far checks', len(sel), '| stretches', len({r['stretch'] for r in sel}), '| far coverage-map s %.0f' % (sum(r['far_ms'] for r in sel) / 1000), '| share %.1f %%' % (100 * sum(r['far_ms'] for r in sel) / total))
    print('%-4s %6s %9s %8s %7s %5s %6s  %s' % ('kind', 'checks', 'stretches', 'cov s', 'share', 'deps', 'by_dir', 'meaning'))
    bydir = collections.defaultdict(bool)
    for r in rows:
        if any(c.get('by_dir') for c in r['covs']):
            bydir[r['stretch']] = True
    for k, name in NAMES:
        s = [r for r in sel if r['kind'] == k]
        if not s:
            continue
        ms = sum(r['far_ms'] for r in s)
        print('%-4s %6d %9d %8.0f %6.1f%% %5d %6d  %s' % (k, len(s), len({r['stretch'] for r in s}), ms / 1000, 100 * ms / total, sum(1 for r in s if r['deps_before']), sum(1 for r in s if bydir[r['stretch']]), name))


table(rows, 'ALL far checks')
table([r for r in rows if r['move'] == 'none'], 'NO TREE MOVE SEEN since the last green')
table([r for r in rows if r['move'] != 'none'], 'TREE MOVE since the last green (upstream row or git command)')
table([r for r in rows if r['id'] >= Q115], 'ALL far checks after the Q115 merge')
print('\nMIX combos:', collections.Counter(tuple(sorted(set(r['kinds']) & {'M', 'V', 'T+'})) for r in rows if r['kind'] == 'MIX').most_common())
print('co-occurring import change among M/V/T+/MIX:', sum(1 for r in rows if r['kind'] in ('M', 'V', 'T+', 'MIX') and 'Im' in r['kinds']), 'of', sum(1 for r in rows if r['kind'] in ('M', 'V', 'T+', 'MIX')))
print('M split:', collections.Counter(('new file' if any(t.startswith('new file') and 'method' in t for t in r['triggers']) else 'old file') for r in rows if 'M' in r['kinds']))
first = {}
for r in rows:
    first.setdefault(r['stretch'], r)
print('position in stretch: first checks', len(first), 'far s %.0f' % (sum(r['far_ms'] for r in first.values()) / 1000), '| repeats', len(rows) - len(first), 'far s %.0f' % (sum(r['far_ms'] for r in rows if first[r['stretch']] is not r) / 1000))
nm = [r for r in rows if r['move'] == 'none']
fn = {}
for r in nm:
    fn.setdefault(r['stretch'], r)
print('  no-move subset: first', len(fn), 'far s %.0f' % (sum(r['far_ms'] for r in fn.values()) / 1000), '| repeats', len(nm) - len(fn), 'far s %.0f' % (sum(r['far_ms'] for r in nm if fn[r['stretch']] is not r) / 1000))
with open(sys.argv[1].replace('.jsonl', '-kinds.jsonl'), 'w') as fh:
    for r in rows:
        fh.write(json.dumps({k: r[k] for k in ('id', 'file', 'verdict', 'cause', 'ms', 'far_ms', 'stretch', 'move', 'deps_before', 'kind', 'kinds', 'triggers')}) + '\n')
