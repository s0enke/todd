#!/usr/bin/env python3
"""Corpus-move performance row (#773, spec #772): root per run from the guard's
newest coverage map, and guard minutes per day by kind from the hook metrics.

  baseline.py [--from 2026-11-11] [--to 2026-11-17] [--root ~/Projects/todd]
              [--map PATH] [--metrics PATH] [--json OUT]

Read-only: reads the metrics log, the maps under ~/.cache/todd/*/ and the
root *_test.go files (current tree, then `git show` of main's history for
names that have since left root). Method: task-726/report.md (#726).
"""
import argparse, bisect, collections, glob, hashlib, json, os, re, statistics, subprocess
from datetime import datetime, timedelta, timezone

MOD = 'github.com/s0enke/todd'
CACHE = os.path.expanduser('~/.cache/todd')
LAYERS = ['catalogue', 'checkpoint', 'plumbing', 'e2e', 'PHP corpus', 'unknown root']
KINDS = ['verdict', 'coverage', 'pass 1', 'pass 2', 'dirty', 'full', 'other']
OVH = 2.0  # s per go test call in a while-loop, so an empty match still weighs

# ---------- root test name -> layer ----------
FUNC = re.compile(r'^func (Test\w+)\(t \*testing\.T\)', re.M)

def layer_of_file(f, name):
    if f == 'corpus_php_test.go': return 'PHP corpus'
    if name.startswith('TestCheckpointCorpus'): return 'checkpoint'
    if name.startswith('TestCorpus'): return 'catalogue'
    if f == 'e2e_test.go': return 'e2e'
    return 'plumbing'  # plumbing, detectionmap, passtwomap and any other root test file

def root_layers(root, since):
    """name -> layer: current root *_test.go first, then main's history since `since`."""
    out = {}
    for p in sorted(glob.glob(os.path.join(root, '*_test.go'))):
        for n in FUNC.findall(open(p).read()):
            out.setdefault(n, layer_of_file(os.path.basename(p), n))
    try:
        revs = subprocess.run(['git', '-C', root, 'rev-list', f'--since={since}', 'main', '--', ':(glob)*_test.go'],
                              capture_output=True, text=True, check=True).stdout.split()
        for c in revs:
            files = subprocess.run(['git', '-C', root, 'ls-tree', '--name-only', c], capture_output=True, text=True).stdout.split()
            for f in files:
                if f.endswith('_test.go'):
                    src = subprocess.run(['git', '-C', root, 'show', f'{c}:{f}'], capture_output=True, text=True).stdout
                    for n in FUNC.findall(src):
                        out.setdefault(n, layer_of_file(f, n))
    except (subprocess.CalledProcessError, FileNotFoundError):
        pass
    return out

# ---------- maps ----------
def units_by_pkg(path):
    # Maps since 11-18 hold some units twice (same package and test, two runs);
    # count each unit once, at the mean of its entries.
    u = json.load(open(path))['Map']['Units']
    seen = collections.defaultdict(list)
    for x in u:
        seen[(x['Package'], x['Test'])].append(x['Elapsed'] / 1e9)
    by = collections.defaultdict(list)
    for (p, t), es in seen.items():
        by[p].append((t.split('/'), sum(es) / len(es)))
    return by

def newest_map(root):
    d = os.path.join(CACHE, hashlib.sha256(os.path.abspath(root).encode()).hexdigest())
    idx = os.path.join(d, 'maps.json')
    if os.path.exists(idx):
        return os.path.join(d, json.load(open(idx))[0]['File'])  # covcache.Load: maps.json[0]
    return os.path.join(d, 'coverage-map.json')

def map_timeline(since_dt):
    """All maps in the cache with root units, from the newest one before since_dt on."""
    paths = []
    for pat in ('coverage-map.json', 'head-map.json', 'map-*.json', 'last-green-map.json'):
        paths += glob.glob(os.path.join(CACHE, '*', pat))
    ts = sorted((datetime.fromtimestamp(os.path.getmtime(p), timezone.utc), p) for p in paths)
    first = max([i for i, (t, _) in enumerate(ts) if t < since_dt] or [0])
    out = []
    for t, p in ts[first:]:
        if os.path.getsize(p) < 100_000: continue  # fixture/empty projects
        by = units_by_pkg(p)
        if sum(e for _, e in by.get(MOD, [])) > 0:
            out.append((t, p, by))
    return out

# ---------- tool runs ----------
def kind(a):
    s = ' '.join(a)
    if 'mutago' in s: return 'pass 1'  # diff mode (git init wrapper) and --test-flags mode
    if a[0] == 'sh' and len(a) > 2 and a[2].startswith('st=0; while'):
        return 'pass 2' if '-failfast' in a[2] else 'verdict'
    if '.todd-units/main.go' in s or '-coverprofile' in s: return 'coverage'
    if a[0] == 'go' and len(a) > 1 and a[1] == 'test': return 'dirty' if '-run' in a else 'full'
    return 'other'  # go list, go version/env

def pairs(a):
    step = 3 if 'shift 3' in a[2] else 2
    rest = a[4:]
    return [(rest[i], rest[i + 1].split()) for i in range(0, len(rest) - step + 1, step)]

_rx = {}
def match(pattern, units):
    if pattern == '': return units
    lv = pattern.split('/')
    out = []
    for levels, e in units:
        ok = True
        for i, p in enumerate(lv):
            if i >= len(levels): break
            r = _rx.get(p) or _rx.setdefault(p, re.compile(p))
            if not r.search(levels[i]): ok = False; break
        if ok: out.append((levels, e))
    return out

class Splitter:
    def __init__(self, layers): self.layers = layers
    def g(self, pkg, top):
        return self.layers.get(top, 'unknown root') if pkg == MOD else 'other pkgs'
    def whileloop(self, d, M):
        calls = []
        for pat, pkgs in pairs(d['argv']):
            per, rootg = {}, collections.Counter()
            for p in pkgs:
                m = match(pat, M.get(p, []))
                per[p] = sum(e for _, e in m)
                if p == MOD:
                    for lv, e in m: rootg[self.g(MOD, lv[0])] += e
                    if not m:
                        for t in re.findall(r'\w+', pat.split('/')[0]):
                            if t in self.layers: rootg[self.layers[t]] += 0.0
                        if not rootg: rootg['unknown root'] += 0.0
            calls.append((per, rootg))
        w = [max(per.values(), default=0) + OVH for per, _ in calls]
        tot = sum(w) or 1
        res = collections.Counter()
        for (per, rootg), wi in zip(calls, w):
            cms = d['ms'] * wi / tot
            s = sum(per.values())
            for p, v in per.items():
                share = v / s if s > 0 else 1 / len(per)
                if p == MOD:
                    gs = sum(rootg.values())
                    for g, v2 in rootg.items():
                        res[g] += cms * share * (v2 / gs if gs > 0 else 1 / len(rootg))
                else:
                    res['other pkgs'] += cms * share
        return res
    def whole(self, d, M):
        res = collections.Counter()
        for p, units in M.items():
            for lv, e in units: res[self.g(p, lv[0])] += e
        s = sum(res.values()) or 1
        return collections.Counter({k: d['ms'] * v / s for k, v in res.items()})
    def named(self, d, M):
        a = d['argv']
        if '-coverprofile' in ' '.join(a):  # coverage helper for one package
            return collections.Counter({('unknown root' if a[-1] in ('.', './') else 'other pkgs'): d['ms']})
        if '-run' not in a: return self.whole(d, M)
        names = set(re.findall(r'\w+', a[a.index('-run') + 1]))
        res = collections.Counter()
        for p, units in M.items():
            for lv, e in units:
                if lv[0] in names: res[self.g(p, lv[0])] += e
        s = sum(res.values())
        if s == 0: return collections.Counter({'other pkgs': d['ms']})
        return collections.Counter({k: d['ms'] * v / s for k, v in res.items()})
    def split(self, k, d, M):
        if k in ('verdict', 'pass 2'): return self.whileloop(d, M)
        if k == 'pass 1': return collections.Counter({'other pkgs': d['ms']})  # mutago never targets root (no prod code)
        if k == 'coverage':
            return self.named(d, M) if '-coverprofile' in ' '.join(d['argv']) else self.whole(d, M)
        if k in ('dirty', 'full'): return self.named(d, M)
        return collections.Counter({'n/a': d['ms']})

# ---------- main ----------
def main():
    ap = argparse.ArgumentParser()
    today = datetime.now().date()
    ap.add_argument('--from', dest='frm', default=str(today - timedelta(days=6)))
    ap.add_argument('--to', default=str(today))
    ap.add_argument('--root', default=os.path.expanduser('~/Projects/todd'))
    ap.add_argument('--map', help='map file for the per-run table (default: newest map of --root)')
    ap.add_argument('--metrics', default=os.environ.get('TODD_METRICS') or os.path.join(CACHE, 'hook-metrics.jsonl'))
    ap.add_argument('--json')
    o = ap.parse_args()
    since_dt = datetime.fromisoformat(o.frm).astimezone()
    layers = root_layers(o.root, str((since_dt - timedelta(days=7)).date()))
    out = {}

    # 1. root per run
    mp = o.map or newest_map(o.root)
    by = units_by_pkg(mp)
    per = collections.Counter(); n = collections.Counter(); pk = collections.Counter()
    for p, units in by.items():
        for lv, e in units:
            if p == MOD: per[layers.get(lv[0], 'unknown root')] += e; n[layers.get(lv[0], 'unknown root')] += 1
            else: pk[p.replace(MOD + '/', '')] += e
    root = sum(per.values()); oth = sum(pk.values())
    mt = datetime.fromtimestamp(os.path.getmtime(mp)).strftime('%Y-%m-%d %H:%M')
    print(f'## Root per run (map {os.path.relpath(mp, CACHE)}, {mt})\n')
    print('| layer | units | s | share of root |\n|---|--:|--:|--:|')
    for g in LAYERS:
        if n[g]: print(f'| {g} | {n[g]} | {per[g]:,.0f} | {100 * per[g] / root:.0f} % |')
    print(f'| **root** | {sum(n.values())} | **{root:,.0f}** | |')
    print(f'| other packages | | {oth:,.0f} | root = {100 * root / (root + oth):.0f} % of all |')
    print('\nother packages, top 6: ' + ', '.join(f'{p} {v:.0f} s' for p, v in pk.most_common(6)))
    out['per_run'] = dict(map=mp, mtime=mt, layers=dict(per), units=dict(n), root=root, other=oth)

    # spread over the other kept maps of the root (maps vary run to run)
    d = os.path.dirname(mp); spread = []
    for p in sorted(glob.glob(os.path.join(d, '*map*.json'))):
        if p == mp or p.endswith('maps.json'): continue
        b = units_by_pkg(p); r = collections.Counter()
        for lv, e in b.get(MOD, []): r[layers.get(lv[0], 'unknown root')] += e
        spread.append((os.path.basename(p)[:20] + ('…' if len(os.path.basename(p)) > 20 else ''), datetime.fromtimestamp(os.path.getmtime(p)).strftime('%m-%d %H:%M'), r))
    if spread:
        print('\nother maps of this root: ' + '; '.join(
            f"{f} ({t}): root {sum(r.values()):,.0f} s (catalogue {r['catalogue']:,.0f}, checkpoint {r['checkpoint']:,.0f})" for f, t, r in spread))

    # 2. guard minutes per day
    tl = map_timeline(since_dt.astimezone(timezone.utc))
    mtimes = [t for t, _, _ in tl]
    S = Splitter(layers)
    tab = collections.defaultdict(collections.Counter)  # (day, kind) -> group -> ms
    checks = collections.defaultdict(list); errs = collections.Counter()
    ptime = collections.Counter()  # day -> root package-time ms (pass 2 + verdict)
    lo, hi = o.frm, o.to + 'T99'
    for line in open(o.metrics):
        try: r = json.loads(line)
        except ValueError: continue
        t = r.get('time', '')
        if not lo <= t <= hi: continue
        day = t[:10]
        if r['msg'] == 'tool run':
            k = kind(r['argv'])
            when = datetime.fromisoformat(t)
            M = tl[max(bisect.bisect_right(mtimes, when) - 1, 0)][2] if tl else {}
            tab[(day, k)].update(S.split(k, r, M))
        elif r['msg'] == 'check' and 'ms' in r:
            if r.get('cause') == 'todd-error': errs[day] += 1
            else: checks[day].append(r['ms'] / 60000)
        elif r['msg'] == 'package time' and r.get('package') == MOD:
            ptime[day] += r['actual_ms']
    days = sorted({d for d, _ in tab} | set(checks))
    m = lambda c: sum(c.values()) / 60000
    rootm = lambda c: sum(v for g, v in c.items() if g not in ('other pkgs', 'n/a')) / 60000
    print(f'\n## Guard minutes per day {o.frm} to {o.to} (tool-run minutes, parallel runs summed)\n')
    print('| day | checks | median check min | check min (wall, sum) | ' + ' | '.join(KINDS) + ' | all | root (est.) | root % | root pkg time ¹ |')
    print('|---|--:|--:|--:|' + '--:|' * (len(KINDS) + 4))
    tot = collections.defaultdict(collections.Counter); daily = {}
    for d in days:
        row = {k: tab[(d, k)] for k in KINDS}
        for k in KINDS: tot[k].update(row[k])
        a = sum(m(c) for c in row.values()); rt = sum(rootm(c) for c in row.values())
        med = statistics.median(checks[d]) if checks[d] else 0
        print(f'| {d[5:]} | {len(checks[d])} | {med:.1f} | {sum(checks[d]):,.0f} | ' + ' | '.join(f'{m(row[k]):,.0f}' for k in KINDS) +
              f' | {a:,.0f} | {rt:,.0f} | {100 * rt / a if a else 0:.0f} % | {ptime[d] / 60000:,.0f} |')
        daily[d] = dict(checks=len(checks[d]), check_wall_min=sum(checks[d]), todd_errors=errs[d], median_check_min=med,
                        kinds={k: dict(min=m(row[k]), root=rootm(row[k])) for k in KINDS}, root_pkg_time_min=ptime[d] / 60000)
    nd = len(days) or 1
    allc = [x for d in days for x in checks[d]]
    a = sum(m(c) for c in tot.values()); rt = sum(rootm(c) for c in tot.values())
    print(f'| **mean/day** | {len(allc) / nd:.0f} | {statistics.median(allc) if allc else 0:.1f} ² | {sum(allc) / nd:,.0f} | ' +
          ' | '.join(f'**{m(tot[k]) / nd:,.0f}**' for k in KINDS) +
          f' | **{a / nd:,.0f}** | **{rt / nd:,.0f}** | {100 * rt / a if a else 0:.0f} % | {sum(ptime.values()) / 60000 / nd:,.0f} |')
    print('\n¹ measured `package time` of the root binary (pass 2 + verdict units runs only). ² median over all checks in the window; todd-error checks left out.')

    print(f'\n### Per day by kind, root vs other packages (mean minutes per day over {nd} days)\n')
    print('| kind | ' + ' | '.join(LAYERS[:4]) + ' | unknown root | root | other pkgs | not split |\n|---|' + '--:|' * 8)
    for k in KINDS:
        c = tot[k]
        print(f'| {k} | ' + ' | '.join(f'{c[g] / 60000 / nd:,.0f}' for g in LAYERS[:4]) +
              f" | {(c['unknown root'] + c['PHP corpus']) / 60000 / nd:,.0f} | **{rootm(c) / nd:,.0f}** | {c['other pkgs'] / 60000 / nd:,.0f} | {c['n/a'] / 60000 / nd:,.0f} |")
    out['window'] = dict(frm=o.frm, to=o.to, days=daily, maps=[p for _, p, _ in tl],
                         totals={k: {g: v / 60000 for g, v in tot[k].items()} for k in KINDS})
    if o.json: json.dump(out, open(o.json, 'w'), indent=1)

if __name__ == '__main__':
    main()
