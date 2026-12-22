#!/usr/bin/env python3
"""#1633: the far checks of the guard log's last 7 days, their stretches,
and the trigger each one's edits since the last green set off.
usage: far.py <hook-metrics.jsonl.gz> <edits-recent.jsonl> <gitmoves.jsonl> <repo> <outdir>
Rows are read by their JSON fields. Writes <outdir>/far-checks.jsonl and
<outdir>/checks-7d.jsonl, prints the tables."""
import gzip, json, sys, os, subprocess, collections, datetime
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import godecl

LOG, EDITS, MOVES, REPO, OUT = sys.argv[1:6]
DAYS = float(os.environ.get('DAYS', '7'))
REASONS = ('by_func', 'by_dir', 'by_test', 'by_unseen', 'by_decl', 'by_conv', 'whole_pkgs')
GOLIST = 'go list -e -deps -test -json ./...'


def ts(s):
    return datetime.datetime.fromisoformat(s.replace('Z', '+00:00')).timestamp()


def argv(r):
    a = r.get('argv')
    return ' '.join(map(str, a)) if isinstance(a, list) else str(a)


# ---------- 1. the log
checks = {}  # check_id -> dict
order = []
end = None
with gzip.open(LOG, 'rt') as fh:
    for line in fh:
        try:
            r = json.loads(line)
        except ValueError:
            continue
        t = r.get('time')
        if not t or t < '2026-12-08':
            continue
        end = t
        cid = r.get('check_id')
        if not cid:
            continue
        c = checks.get(cid)
        if c is None:
            c = checks[cid] = dict(id=cid, start=None, root=None, file=None, verdict=None, cause=None, ms=None, end=None, covs=[], tools=[], upstream=[], msgs=collections.Counter())
            order.append(cid)
        m = r.get('msg')
        c['msgs'][m] += 1
        if m == 'check start':
            c['start'], c['root'], c['file'] = ts(t), r.get('root'), r.get('file')
        elif m == 'check':
            c['end'], c['verdict'], c['cause'], c['ms'] = ts(t), r.get('verdict'), r.get('cause'), r.get('ms')
            c['file'] = c['file'] or r.get('file')
        elif m == 'coverage map':
            c['covs'].append(dict(r, t=ts(t)))
        elif m == 'tool run':
            c['tools'].append((ts(t), argv(r), r.get('ms')))
        elif m == 'last green upstream moved':
            c['upstream'].append(ts(t))
END = ts(end)
LO = END - DAYS * 86400
print('log end', end, 'window from', datetime.datetime.fromtimestamp(LO, datetime.timezone(datetime.timedelta(hours=1))).isoformat())


def production(f):
    return bool(f) and f.endswith('.go') and not f.endswith('_test.go') and '/testdata/' not in '/' + f


for c in checks.values():
    if c['start'] is None:
        c['start'] = ts(c['id'])
    c['prod'] = production(c['file'])
    prev = c['start']
    for cv in c['covs']:
        cv['reasons'] = sum(cv.get(k, 0) for k in REASONS)
        cv['surplus'] = (cv.get('units') or 0) - cv['reasons']
        cv['deps_before'] = any(a == GOLIST and prev < t <= cv['t'] for t, a, _ in c['tools'])
        cv['far'] = cv['surplus'] >= 500
        prev = cv['t']
    c['far'] = c['prod'] and any(cv['far'] for cv in c['covs'])
    last = c['tools'][-1] if c['tools'] else None
    c['green_move'] = bool(c['verdict'] == 'allow' and c['prod'] and last and last[1] == GOLIST and (not c['covs'] or last[0] > c['covs'][-1]['t']))

done = [c for c in checks.values() if c['end'] is not None]
win = [c for c in done if LO <= c['end'] <= END]
total_ms = sum(c['ms'] or 0 for c in win)
prodwin = [c for c in win if c['prod']]
far = sorted([c for c in win if c['far']], key=lambda c: c['start'])
print('checks in window', len(win), 'production', len(prodwin), 'check ms', total_ms)
print('roots', collections.Counter(c['root'] for c in win).most_common())
print('allowed production checks, cause x green-move marker:', sorted(collections.Counter((c['cause'], c['green_move']) for c in prodwin if c['verdict'] == 'allow').items(), key=str))

# ---------- 2. stretches and tree moves
moves = [json.loads(l) for l in open(MOVES)]
for m in moves:
    m['t'] = ts(m['ts'])
    cmd = m['cmd']
    m['soft'] = all(x in ('git stash',) for x in m['moves']) and (' stash list' in cmd or ' stash show' in cmd) and ' stash p' not in cmd and ' stash apply' not in cmd
byroot = collections.defaultdict(list)
for c in sorted(checks.values(), key=lambda c: c['start']):
    byroot[c['root']].append(c)
stretches = []
for root, cs in byroot.items():
    g = None  # the last green move before the current check
    cur = None
    seen_green_since_far = True
    up = []
    for c in cs:
        if c['far'] and c in far:
            if cur is None or seen_green_since_far:
                cur = dict(root=root, checks=[])
                stretches.append(cur)
            cur['checks'].append(c)
            seen_green_since_far = False
            c['green'] = g
            gt = g['end'] if g else None
            c['upstream_since'] = sum(1 for x in cs if x['upstream'] and (gt is None or x['upstream'][0] > gt) and x['upstream'][0] <= (c['end'] or c['start'] + 1e9))
            c['git_since'] = [m['moves'] for m in moves if not m['soft'] and root and (m['cwd'] or '').startswith(root) and (gt is None or m['t'] > gt) and m['t'] < c['start']]
            c['stretch'] = len(stretches) - 1
        if c['green_move']:
            g = c
            seen_green_since_far = True

# ---------- 3. the edits
roots = sorted({c['root'] for c in checks.values() if c['root']}, key=len, reverse=True)
edits = []
bycheck = {}
with open(EDITS) as fh:
    for line in fh:
        e = json.loads(line)
        root = next((r for r in roots if e['file'].startswith(r + '/')), None)
        if root is None:
            continue
        ids = []
        for h in e.get('hooks') or []:
            for g in h.get('guard') or []:
                if g.get('check_id') and g['check_id'] not in ids:
                    ids.append(g['check_id'])
        d = dict(id=e['id'], t=ts(e['ts']), root=root, rel=e['file'][len(root) + 1:], tool=e['tool'], old=e.get('old'), new=e.get('new'),
                 orig=e.get('orig'), all=e.get('replace_all'), ok=e.get('is_error') is False, wtype=e.get('wtype'), checks=ids, hunk=e.get('hunk'))
        edits.append(d)
        for i in ids:
            bycheck[i] = d
edits.sort(key=lambda d: d['t'])
# a check without a hook row in the transcript: the edit of its file that starts within 2 s before it
joined_by_time = 0
for c in far:
    if c['id'] not in bycheck:
        cand = [d for d in edits if d['root'] == c['root'] and d['rel'] == c['file'] and -2 <= c['start'] - d['t'] <= 2]
        if len(cand) == 1:
            bycheck[c['id']] = cand[0]
            joined_by_time += 1


def apply(before, d):
    if d['tool'] == 'Write':
        return d['new']
    if before is None or d['old'] not in before:
        return None
    return before.replace(d['old'], d['new']) if d['all'] else before.replace(d['old'], d['new'], 1)


lines = collections.defaultdict(list)
for d in edits:
    lines[(d['root'], d['rel'])].append(d)
_rev = {}


def rev_before(t):
    k = int(t)
    if k not in _rev:
        _rev[k] = subprocess.run(['git', '-C', REPO, 'rev-list', '-1', '--before=%d' % k, 'origin/main'], capture_output=True, text=True).stdout.strip()
    return _rev[k]


def git_show(rev, rel):
    p = subprocess.run(['git', '-C', REPO, 'show', '%s:%s' % (rev, rel)], capture_output=True, text=True)
    return p.stdout if p.returncode == 0 else None


def git_dir(rev, d):
    p = subprocess.run(['git', '-C', REPO, 'ls-tree', '--name-only', rev, d + '/'], capture_output=True, text=True)
    return [x for x in p.stdout.split('\n') if production(x)]


for key, es in lines.items():
    cur, known = None, False
    for i, d in enumerate(es):
        nxt = next((x for x in es[i + 1:] if x['ok'] and (x['orig'] is not None or x['wtype'] == 'create')), None)
        if d['ok'] and (d['orig'] is not None or (d['tool'] == 'Write' and d['wtype'] != 'update')):
            d['before'], d['new_file'], d['src'] = d['orig'], d['tool'] == 'Write' and d['orig'] is None, 'orig'
            d['after'] = apply(d['orig'], d)
            cur, known = d['after'], True
            continue
        # a denied edit, or a successful one whose result carries no original file
        cands = []
        if known:
            cands.append((cur, cur is None, 'tracked'))
        if nxt is not None and not d['ok']:
            cands.append((nxt['orig'], nxt['tool'] == 'Write' and nxt['orig'] is None, 'next'))
        g = git_show(rev_before(d['t']), key[1])
        cands.append((g, g is None, 'git'))
        if d['tool'] == 'Write':
            pick = next((x for x in cands if not d['ok'] or x[0] is not None), None)
        else:
            pick = next((x for x in cands if x[0] is not None and d['old'] in x[0]), None)
        if pick is None:
            d['before'], d['new_file'], d['src'], d['after'] = None, False, 'unknown', None
            if d['ok']:
                cur, known = None, False
        else:
            d['before'], d['new_file'], d['src'] = pick
            d['after'] = apply(pick[0], d)
            if d['ok']:
                cur, known = d['after'], True

# ---------- 4. the triggers
def is_test(rel):
    return rel.endswith('_test.go')


def testname(d):
    return d.kind == 'func' and not d.recv and d.name and (d.name.startswith('Test') or d.name.startswith('Benchmark'))


def removable(d):
    if d.kind == 'func':
        return not d.recv and d.name not in ('init', 'TestMain') and 'directive' not in (d.why or [])
    if d.kind == 'import':
        return 'blank-import' not in (d.why or [])
    return d.kind != 'var' and 'directive' not in (d.why or [])


def classify(c):
    """Triggers of the changes since the last green, with C's own edit."""
    own = bycheck.get(c['id'])
    g = c.get('green')
    if own is None:
        return ['?own edit not found in the transcripts'], {}
    gown = bycheck.get(g['id']) if g else None
    lo = gown['t'] if gown else (g['start'] - 1 if g else -1)
    files = {}
    for (root, rel), es in lines.items():
        if root != c['root']:
            continue
        span = [d for d in es if lo < d['t'] <= own['t'] and (d['ok'] or d is own)]
        span = [d for d in span if d['t'] < own['t'] or d is own]
        if not span:
            continue
        first, last = span[0], span[-1]
        files[rel] = (first['before'], first['new_file'], last['after'], first['src'])
    trig, detail = [], {}
    bydir = collections.defaultdict(list)
    for rel, (base, new_file, now, src) in sorted(files.items()):
        if now is None or (base is None and not new_file):
            trig.append('?content unknown: ' + rel)
            continue
        if base == now:
            continue
        d = os.path.dirname(rel)
        try:
            n = godecl.parse(now)
            b = godecl.parse(base) if base is not None else None
        except Exception as ex:  # a source the scanner cannot read
            trig.append('?unparsed: ' + rel)
            continue
        if is_test(rel):
            if b is None:
                wd, wt = [], {}
            else:
                wd = [x for x in b['decls'] if not testname(x) and x.kind != 'import']
                wt = {x.name: x.src for x in b['decls'] if testname(x)}
            nd = [x for x in n['decls'] if not testname(x) and x.kind != 'import']
            nt = {x.name: x.src for x in n['decls'] if testname(x)}
            same = sorted(x.ident() for x in wd) == sorted(x.ident() for x in nd)
            if b is not None and same:
                continue  # its tests alone changed: by_test
            wi = collections.Counter(x.ident() for x in wd)
            ni = collections.Counter(x.ident() for x in nd)
            removed_only = b is not None and not (ni - wi) and all(removable(x) for x in wd if (wi - ni).get(x.ident(), 0) > 0)
            ok_add, why = godecl.added_only(wd, nd, b is None)
            kept = all(k in nt for k in wt)
            if removed_only or (ok_add and kept):
                continue
            trig.append('test file: non-test code changed -> its package whole')
            detail[rel] = why[:6] + ([] if kept else ['a test gone with other changes'])
            continue
        if not production(rel):
            continue
        if b is None:
            rev = rev_before(c['start'])
            others = [x for x in git_dir(rev, d) if x != rel] or [r for r in files if os.path.dirname(r) == d and r != rel and production(r) and not files[r][1]]
            if not others:
                trig.append('new package (its package whole)')
                continue
            ok, why = godecl.added_only([], n['decls'], True)
            if not ok:
                for w in sorted(set(why)):
                    trig.append('new file: ' + w)
                detail[rel] = why
            used = set()
            for o in git_dir(rev, d):
                s = git_show(rev, o)
                if s:
                    try:
                        used |= {x.imp for x in godecl.parse(s)['decls'] if x.imp}
                    except Exception:
                        pass
            if any(x.imp and x.imp not in used for x in n['decls']):
                trig.append('imports: a new file imports a path new to its dir')
            continue
        adds, why = godecl.grew_only(b['decls'], n['decls'])
        if b['skeleton'] != n['skeleton'] and not adds:
            bydir[d].append((rel, b, n, why))
        for k, f in n['funcs'].items():
            if k not in b['funcs'] and f.implicit and not adds:
                trig.append('old file: new ' + ('init' if f.name == 'init' and not f.recv else 'method') + ', file not grown-only')
                detail.setdefault(rel, []).extend(why[:6])
        if b['imports'] != n['imports']:
            trig.append('imports: an old file\'s imports changed')
    for d, xs in bydir.items():
        # answeredChanged compares the dir: every changed production file of it
        was = [godecl.parse(files[r][0]) for r in files if os.path.dirname(r) == d and production(r) and files[r][0] is not None and files[r][2] is not None]
        now = [godecl.parse(files[r][2]) for r in files if os.path.dirname(r) == d and production(r) and files[r][2] is not None]
        ok, differ = godecl.answered_changed(was, now)
        skel = set()
        for rel, b, n, why in xs:
            bi = collections.Counter(x.ident() for x in b['decls'] if x.kind in ('const', 'var', 'type'))
            ni = collections.Counter(x.ident() for x in n['decls'] if x.kind in ('const', 'var', 'type'))
            for x in b['decls']:
                if x.kind in ('const', 'var', 'type') and (bi - ni).get(x.ident(), 0) > 0:
                    skel.add(x.kind)
            for x in n['decls']:
                if x.kind in ('const', 'var', 'type') and (ni - bi).get(x.ident(), 0) > 0:
                    skel.add(x.kind)
            if b['directives'] != n['directives']:
                skel.add('directive')
            detail.setdefault(rel, []).extend(why[:6])
        if ok:
            trig.append('const/type changed, answered by its users (Q115): no fallback if standing answers')
        else:
            others = sorted({a + ' ' + k for a, k, x in differ if k not in ('const', 'type')})
            trig.append('skeleton: changed ' + '+'.join(sorted(skel)) + ' | unanswered: ' + ', '.join(others))
    return sorted(set(trig)), detail


rows = []
for c in far:
    t, detail = classify(c)
    c['triggers'], c['detail'] = t, detail
    fr = [cv for cv in c['covs'] if cv['far']]
    c['far_ms'] = sum(cv['ms'] for cv in fr)
    c['cov_ms'] = sum(cv['ms'] for cv in c['covs'])
    c['deps_before'] = any(cv['deps_before'] for cv in fr)
    c['full'] = any(cv.get('cached') == 'full' for cv in fr)
    own = bycheck.get(c['id'])
    rows.append(dict(id=c['id'], root=c['root'], file=c['file'], verdict=c['verdict'], cause=c['cause'], ms=c['ms'], far_ms=c['far_ms'], cov_ms=c['cov_ms'],
                     covs=[{k: v for k, v in cv.items() if k not in ('time', 'level', 'msg', 'check_id')} for cv in c['covs']],
                     deps_before=c['deps_before'], full=c['full'], stretch=c['stretch'], green=c['green']['id'] if c.get('green') else None,
                     upstream_since=c['upstream_since'], git_since=c['git_since'], triggers=t, detail=detail,
                     edit=own and dict(id=own['id'], tool=own['tool'], ok=own['ok'], src=own.get('src'))))
with open(os.path.join(OUT, 'far-checks.jsonl'), 'w') as fh:
    for r in rows:
        fh.write(json.dumps(r) + '\n')
with open(os.path.join(OUT, 'checks-7d.jsonl'), 'w') as fh:
    for c in sorted(win, key=lambda c: c['start']):
        fh.write(json.dumps(dict(id=c['id'], root=c['root'], file=c['file'], prod=c['prod'], verdict=c['verdict'], cause=c['cause'], ms=c['ms'], far=c['far'], green_move=c['green_move'],
                                 covs=[{k: v for k, v in cv.items() if k not in ('time', 'level', 'msg', 'check_id')} for cv in c['covs']])) + '\n')

# ---------- 5. the tables
def pct(ms):
    return '%.1f %%' % (100.0 * ms / total_ms)


print()
print('far checks', len(far), 'of', len(prodwin), 'production checks,', len(win), 'checks;', 'stretches', len({c['stretch'] for c in far}))
print('coverage-map ms of the far rows', sum(c['far_ms'] for c in far), pct(sum(c['far_ms'] for c in far)), '| all coverage-map ms of the far checks', sum(c['cov_ms'] for c in far), pct(sum(c['cov_ms'] for c in far)), '| their check ms', sum(c['ms'] or 0 for c in far), pct(sum(c['ms'] or 0 for c in far)))
print('joined to an edit by hook row', sum(1 for c in far if c['id'] in bycheck) - joined_by_time, 'by time', joined_by_time, 'not joined', sum(1 for c in far if c['id'] not in bycheck))
for name, sel in (('full run (cached: full)', lambda c: c['full']), ('upstream moved since the last green (log row)', lambda c: not c['full'] and c['upstream_since']),
                  ('a git tree command since the last green (transcript Bash), no upstream row', lambda c: not c['full'] and not c['upstream_since'] and c['git_since']),
                  ('no last-green marker in the data', lambda c: not c['full'] and not c['upstream_since'] and not c['git_since'] and c.get('green') is None),
                  ('no tree move seen', lambda c: not c['full'] and not c['upstream_since'] and not c['git_since'] and c.get('green') is not None)):
    s = [c for c in far if sel(c)]
    print('  %-80s %4d checks %3d stretches %8.0f s %s' % (name, len(s), len({c['stretch'] for c in s}), sum(c['far_ms'] for c in s) / 1000, pct(sum(c['far_ms'] for c in s))))
print('deps listed before the far coverage run:', collections.Counter(c['deps_before'] for c in far))

# ---------- 6. part 5: the same content checked again within a stretch
import hashlib
ok_times = sorted(d['t'] for d in edits if d['ok'])
move_times = sorted(m['t'] for m in moves if not m['soft'])


def between(ts_, a, b):
    import bisect
    return bisect.bisect_left(ts_, b) - bisect.bisect_right(ts_, a)


seen = {}
same_content = same_tree = unknown = 0
sc_ms = st_ms = sc_check = st_check = 0
dups = []
for c in far:
    own = bycheck.get(c['id'])
    if own is None or own.get('after') is None:
        unknown += 1
        continue
    k = (c['stretch'], own['rel'], hashlib.sha256(own['after'].encode()).hexdigest())
    if k in seen:
        a, aown = seen[k]
        same_content += 1
        sc_ms += c['far_ms']
        sc_check += c['ms'] or 0
        # identical tree: the earlier edit was denied (not written), and no edit was written and no git tree command ran between the two
        ident = (not aown['ok']) and between(ok_times, aown['t'], own['t']) == 0 and between(move_times, aown['t'], own['t']) == 0
        if ident:
            same_tree += 1
            st_ms += c['far_ms']
            st_check += c['ms'] or 0
        dups.append(dict(first=a['id'], again=c['id'], file=own['rel'], first_verdict=[a['verdict'], a['cause']], again_verdict=[c['verdict'], c['cause']], identical_tree=ident, far_ms=c['far_ms'], ms=c['ms'],
                         written_between=between(ok_times, aown['t'], own['t']),
                         between_kinds=sorted({('test' if is_test(d['rel']) else 'production' if production(d['rel']) else 'other') for d in edits if d['ok'] and aown['t'] < d['t'] < own['t']} | ({'first one written'} if aown['ok'] else set()))))
    seen[k] = (c, own)
print()
print('part 5: far checks whose own file content was already checked in the same stretch: %d, coverage-map s %.0f (%s), check s %.0f' % (same_content, sc_ms / 1000, pct(sc_ms), sc_check / 1000))
print('        of these with an identical tree (earlier one denied, nothing written between): %d, coverage-map s %.0f (%s), check s %.0f' % (same_tree, st_ms / 1000, pct(st_ms), st_check / 1000))
print('        far checks whose content after the edit is unknown:', unknown)
with open(os.path.join(OUT, 'dups.jsonl'), 'w') as fh:
    for d in dups:
        fh.write(json.dumps(d) + '\n')

# the same over every production check with a coverage run in the window (not only far ones), keyed by last green
seen = {}
n = ms_ = n_t = ms_t = 0
g = None
for c in sorted(prodwin, key=lambda c: c['start']):
    own = bycheck.get(c['id'])
    if own is not None and own.get('after') is not None and c['covs']:
        k = (g, own['rel'], hashlib.sha256(own['after'].encode()).hexdigest())
        if k in seen:
            aown = seen[k]
            n += 1
            ms_ += sum(cv['ms'] for cv in c['covs'])
            if (not aown['ok']) and between(ok_times, aown['t'], own['t']) == 0 and between(move_times, aown['t'], own['t']) == 0:
                n_t += 1
                ms_t += sum(cv['ms'] for cv in c['covs'])
        seen[k] = own
    if c['green_move']:
        g = c['id']
print('        all production checks with a coverage run, same content since the last green: %d, coverage-map s %.0f (%s); identical tree: %d, %.0f s (%s)' % (n, ms_ / 1000, pct(ms_), n_t, ms_t / 1000, pct(ms_t)))
