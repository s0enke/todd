#!/usr/bin/env python3
"""Pass 3 (another source: git history, not the transcripts): for each
first-parent commit of origin/main since 2026-11-15, each production .go
file it modifies (internal/, cmd/; no _test.go, no testdata): the functions
whose body changed, and those whose body is equal and whose Layout differs
(golex.py), parent against commit. Net per merged PR, whoever made the
change (Edit, Write, Bash, gofmt, rf, gopls). Writes githist.jsonl."""
import subprocess, json, os, sys, collections
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import golex
D = os.path.dirname(os.path.abspath(__file__))
REPO = os.environ.get("TODD_REPO", ".")   # a todd checkout with full history
MERGE = 1797791821  # 2026-12-20T18:37:01Z, #1648


def git(*a):
    return subprocess.run(['git', '-C', REPO] + list(a), capture_output=True, text=True).stdout


cat = subprocess.Popen(['git', '-C', REPO, 'cat-file', '--batch'], stdin=subprocess.PIPE, stdout=subprocess.PIPE)


def blob(sha):
    cat.stdin.write((sha + '\n').encode())
    cat.stdin.flush()
    head = cat.stdout.readline().split()
    n = int(head[2])
    b = cat.stdout.read(n)
    cat.stdout.read(1)
    return b.decode('utf-8', 'replace')


out = open(os.path.join(D, 'githist.jsonl'), 'w')
tot = collections.Counter()
for line in git('log', '--first-parent', '--since=2026-11-15T00:00:00+01:00', '--format=%H %ct %s', 'origin/main').splitlines():
    h, ct, subj = line.split(' ', 2)
    ct = int(ct)
    files = []
    for d in git('diff-tree', '-r', '--no-renames', '--no-commit-id', h + '^', h, '--', 'internal', 'cmd').splitlines():
        meta, p = d.split('\t', 1)
        _, _, a, b, st = meta.split()
        if st != 'M' or not p.endswith('.go') or p.endswith('_test.go') or '/testdata/' in p:
            continue
        fa, ra = golex.decls(blob(a))
        fb, rb = golex.decls(blob(b))
        body = [k for k in fa if k in fb and fa[k].body != fb[k].body]
        lay = [k for k in fa if k in fb and fa[k].body == fb[k].body and fa[k].layout != fb[k].layout]
        files.append(dict(path=p, body=len(body), lay=lay, added=len([k for k in fb if k not in fa]), removed=len([k for k in fa if k not in fb])))
    row = dict(commit=h, ct=ct, subject=subj, files=files)
    out.write(json.dumps(row) + '\n')
    for w in ('a', 'b' if ct >= MERGE else None):
        if w:
            tot[w, 'commits'] += 1
            tot[w, 'commits modifying a production file'] += bool(files)
            tot[w, 'files modified'] += len(files)
            tot[w, 'functions body changed'] += sum(f['body'] for f in files)
            tot[w, 'functions layout-only'] += sum(len(f['lay']) for f in files)
            tot[w, 'commits with a layout-only function'] += any(f['lay'] for f in files)
            tot[w, 'files whose only function change is layout'] += sum(1 for f in files if f['lay'] and not f['body'] and not f['added'] and not f['removed'])
for k, v in sorted(tot.items()):
    print(k, v)
