#!/usr/bin/env python3
"""A Python stand-in for todd's Go adapter (golang.Decls, golang.Shape) and
covcache's declaration rules (addedOnly, grewOnly, answeredChanged), as far
as a token scanner can say them: no Go toolchain on this host. It reuses
golex.scan (the sibling analysis' Go scanner).

Known limits against the real tools: a doc comment is the // lines right
above a declaration; a directive is a comment line that starts with //go:,
//line, //export or // +build; "calls" in a var is a '(' after an
identifier, ')' or ']'; predeclared names are not checked; a source the Go
parser rejects is not detected."""
import os, sys, re
# golex.py is the scanner of research/coverage-map-statement-keys-spike/layout-freq.
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..', 'coverage-map-statement-keys-spike', 'layout-freq'))
import golex

DIRECTIVE = re.compile(r'^\s*//(go:|line |export |\s*\+build)')


class Decl:
    __slots__ = ('kind', 'src', 'func', 'recv', 'type', 'imp', 'addable', 'why', 'name', 'implicit', 'body', 'toks')

    def __init__(self, **kw):
        for k in self.__slots__:
            setattr(self, k, kw.get(k))

    def ident(self):  # covcache identity(): all but kind and lines
        return (self.src, self.func or '', self.recv or '', self.type or '', self.imp or '', self.addable)


def _end_of_func(toks, i):
    n = len(toks)
    j = i + 1
    recv = None
    generic = False
    if j < n and toks[j].text == '(':
        e = golex._match(toks, j)
        names = []
        for x in toks[j + 1:e]:
            if x.text == '[':
                generic = True
                break
            if x.kind == 'IDENT':
                names.append(x.text)
        recv = names[-1] if names else '?'
        j = e + 1
    name = toks[j].text if j < n else '?'
    j += 1
    end = None
    while j < n:
        x = toks[j]
        if x.kind == 'OP' and x.text in ('(', '['):
            j = golex._match(toks, j) + 1
        elif x.kind == 'OP' and x.text == '{':
            e = golex._match(toks, j)
            if toks[j - 1].kind == 'KW' and toks[j - 1].text in ('struct', 'interface'):
                j = e + 1
            else:
                end = e
                break
        elif x.kind == 'OP' and x.text == ';':
            end = j - 1
            break
        else:
            j += 1
    if end is None:
        end = n - 1
    return end, recv, name, generic


def _end_of_gen(toks, i):
    """End index of the const/var/type/import declaration at toks[i]."""
    n = len(toks)
    if i + 1 < n and toks[i + 1].text == '(':
        return golex._match(toks, i + 1)
    j = i + 1
    while j < n:
        x = toks[j]
        if x.kind == 'OP' and x.text in golex.OPEN:
            j = golex._match(toks, j) + 1
        elif x.kind == 'OP' and x.text == ';':
            return j - 1
        else:
            j += 1
    return n - 1


def _specs(toks):
    """The specs of a declaration's tokens (keyword first)."""
    if len(toks) > 1 and toks[1].text == '(':
        inner, out, cur, depth = toks[2:-1], [], [], 0
        for t in inner:
            if t.kind == 'OP' and t.text in golex.OPEN:
                depth += 1
            elif t.kind == 'OP' and t.text in (')', ']', '}'):
                depth -= 1
            if t.text == ';' and depth == 0:
                if cur:
                    out.append(cur)
                cur = []
            else:
                cur.append(t)
        if cur:
            out.append(cur)
        return out
    return [toks[1:]]


def parse(src):
    """dict(decls=[Decl], funcs={shape key: Decl}, skeleton=tuple, imports=tuple)"""
    lines = src.split('\n')
    toks = golex.scan(src)
    out, funcs, skeleton, imports = [], {}, [], []
    own = set()
    inits = 0
    i, n = 0, len(toks)

    def source(a, b):
        first = toks[a].line
        last = toks[b].line + (toks[b].text.count('\n') if toks[b].kind == 'STRING' else 0)
        doc = first
        while doc > 1 and lines[doc - 2].lstrip().startswith('//'):
            doc -= 1
        text = '\n'.join(lines[doc - 1:last])
        directed = any(DIRECTIVE.match(l) for l in lines[doc - 1:first - 1])
        return text, directed

    pending = []
    while i < n:
        t = toks[i]
        if t.kind == 'OP' and t.text == ';':
            i += 1
            continue
        if t.kind == 'KW' and t.text == 'package':
            e = i + 1
            skeleton += [x.text for x in toks[i:e + 1]]
            out.append(Decl(kind='', src='package ' + toks[e].text, addable=True))
            i = e + 1
        elif t.kind == 'KW' and t.text == 'func':
            e, recv, name, generic = _end_of_func(toks, i)
            text, directed = source(i, e)
            key = (recv + '.' + name) if recv else name
            skey = key
            if key == 'init':
                skey = 'init#%d' % inits
                inits += 1
            d = Decl(kind='func', src=text, func='' if (name == 'init' and not recv or directed) else key,
                     recv='' if (not recv or generic) else recv, name=name, implicit=bool(recv) or name == 'init',
                     body=golex.normal(toks[i:e + 1]), toks=(i, e))
            d.why = []
            if recv:
                d.why.append('method')  # resolved against own below
            elif name in ('init', 'TestMain') or name.startswith('Example') or name.startswith('Fuzz'):
                d.why.append('init' if name == 'init' else 'runs-by-name')
            if directed:
                d.why.append('directive')
            out.append(d)
            funcs[skey] = d
            i = e + 1
        elif t.kind == 'KW' and t.text in ('import', 'const', 'var', 'type'):
            e = _end_of_gen(toks, i)
            seg = toks[i:e + 1]
            if t.text == 'import':
                imports += list(golex.normal(seg))
                for s in _specs(seg):
                    if not s:
                        continue
                    name = s[0].text if len(s) > 1 else None
                    path = s[-1].text.strip('"`')
                    why = []
                    if name in ('_', '.'):
                        why.append('blank-import' if name == '_' else 'dot-import')
                    out.append(Decl(kind='import', src=' '.join(x.text for x in s), imp=path, addable=not why, why=why))
            else:
                skeleton += list(golex.normal(seg))
                text, directed = source(i, e)
                specs = _specs(seg)
                typ = ''
                if t.text == 'type' and len(specs) == 1 and len(specs[0]) > 1 and specs[0][1].text != '=':
                    typ = specs[0][0].text
                    own.add(typ)
                why = []
                if t.text == 'var':
                    body = seg[2:-1] if len(seg) > 1 and seg[1].text == '(' else seg[1:]
                    for k in range(1, len(body)):
                        if body[k].text == '(' and (body[k - 1].kind == 'IDENT' or body[k - 1].text in (')', ']')):
                            why.append('var-with-call')
                            break
                if directed:
                    why.append('directive')
                out.append(Decl(kind=t.text, src=text, type=typ, addable=not why, why=why))
            i = e + 1
        else:
            i += 1  # not a declaration start: a broken source
    for d in out:
        if d.kind == 'func':
            if d.why == ['method'] and d.recv in own:
                d.why = []  # a method on a type the file declares (golang addition's own)
            d.addable = not d.why
    dirs = tuple(l.strip() for l in lines if DIRECTIVE.match(l))
    return dict(decls=out, funcs=funcs, skeleton=tuple(skeleton) + dirs, imports=tuple(imports), directives=dirs)


def added_only(was, is_, fresh):
    """covcache.addedOnly with used = the imports of is (grewOnly, a new
    production file): (ok, reasons)."""
    left = {}
    for d in was:
        left[d.ident()] = left.get(d.ident(), 0) + 1
    added, types = [], set()
    for d in is_:
        k = d.ident()
        if left.get(k, 0) > 0:
            left[k] -= 1
            continue
        added.append(d)
        types.add(d.type or '')
    reasons = []
    for d in added:
        if not d.addable:
            for w in d.why:
                reasons.append('added ' + ('method on a type declared in another file' if w == 'method' else w))
        elif d.recv and d.recv not in types:
            reasons.append('added method on a type this file already declared')
    gone = {k: v for k, v in left.items() if v > 0}
    for d in was:
        if gone.get(d.ident(), 0) > 0:
            gone[d.ident()] -= 1
            reasons.append('changed or removed ' + (d.kind or 'comment/package'))
    return not reasons, reasons


def grew_only(was, is_):
    wk = {d.func for d in was if d.func}
    ik = {d.func for d in is_ if d.func}
    both = wk & ik
    return added_only([d for d in was if not (d.func and d.func in both)], [d for d in is_ if not (d.func and d.func in both)], False)


def answered_changed(was_files, now_files):
    """covcache.answeredChanged over the changed files of one dir (an
    unchanged file's declarations cancel out): (ok, kinds that differ)."""
    wd = [d for f in was_files for d in f['decls']]
    nd = [d for f in now_files for d in f['decls']]
    wk = {d.func for d in wd if d.func}
    nk = {d.func for d in nd if d.func}
    left = {}
    for d in wd:
        if not (d.func and d.func in nk):
            left[d.ident()] = left.get(d.ident(), 0) + 1
    differ = []
    for d in nd:
        k = d.ident()
        if d.func and d.func in wk:
            continue
        if left.get(k, 0) > 0:
            left[k] -= 1
            continue
        differ.append(('new or changed', d.kind or 'comment/package', d))
    for d in wd:
        if left.get(d.ident(), 0) > 0:
            left[d.ident()] -= 1
            differ.append(('gone or changed', d.kind or 'comment/package', d))
    ok = all(k in ('const', 'type') for _, k, _ in differ)
    return ok, differ


if __name__ == '__main__':
    for p in sys.argv[1:]:
        f = parse(open(p).read())
        for d in f['decls']:
            print(p, d.kind or '-', d.func or d.type or d.imp or '', 'addable' if d.addable else 'NOT addable %s' % d.why, 'recv=%s' % d.recv if d.recv else '')
