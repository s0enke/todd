#!/usr/bin/env python3
"""A small Go scanner in Python, after go/scanner (mode 0: comments dropped,
automatic semicolons kept), plus what todd's Go Shape takes from a file, as
far as tokens can say it:

  funcs(src) -> {key: Func(body, layout, frm, to)}
    key     as shape.go shapeKey: "Recv.Name", "Name", "init#n"
    layout  as shape.go layout(): each token's kind and its line counted from
            the func keyword's line as 1 (comments are no tokens, no columns)
    body    a proxy of Shape's Body (the AST without positions and comments):
            the token texts, with the two things the AST does not keep
            removed: a comma before a closer, a semicolon before ) or }.
  rest(src) -> the token texts outside every function declaration
            (proxy of skeleton + imports; directive comments are NOT in it).

Limits: `var (x int)` against `var x int` (same AST, other tokens) counts as
a body change here; a directive comment (//go:..., //line) is ignored; a
source that go/parser rejects is not detected.
"""
import re
from collections import namedtuple

Tok = namedtuple('Tok', 'kind text line')
Func = namedtuple('Func', 'body layout frm to')

KEYWORDS = set('break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var'.split())
OPS = sorted(['<<=', '>>=', '&^=', '...', '&&', '||', '<-', '++', '--', '==', '!=', '<=', '>=', ':=', '+=', '-=', '*=',
              '/=', '%=', '&=', '|=', '^=', '<<', '>>', '&^', '+', '-', '*', '/', '%', '&', '|', '^', '<', '>', '=',
              '!', '(', ')', '[', ']', '{', '}', ',', ';', '.', ':', '~'], key=len, reverse=True)
IDENT = re.compile(r'[^\W\d]\w*', re.U)
NUM = re.compile(r'0[xX][0-9a-fA-F_]*(?:\.[0-9a-fA-F_]*)?(?:[pP][+-]?[0-9_]+)?i?|0[bBoO][0-9_]+i?|[0-9][0-9_]*(?:\.[0-9_]*)?(?:[eE][+-]?[0-9_]+)?i?|\.[0-9][0-9_]*(?:[eE][+-]?[0-9_]+)?i?')
SEMI_AFTER_KW = {'break', 'continue', 'fallthrough', 'return'}
SEMI_AFTER_OP = {'++', '--', ')', ']', '}'}


def scan(src):
    """Tokens of src as go/scanner gives them with mode 0."""
    toks = []
    i, n, line = 0, len(src), 1
    semi = False  # insert a semicolon at the next newline

    def emit(kind, text, ln):
        nonlocal semi
        toks.append(Tok(kind, text, ln))
        semi = kind in ('IDENT', 'NUM', 'STRING', 'CHAR') or (kind == 'KW' and text in SEMI_AFTER_KW) or (kind == 'OP' and text in SEMI_AFTER_OP)

    while i < n:
        c = src[i]
        if c == '\n':
            if semi:
                toks.append(Tok('OP', ';', line))
                semi = False
            line += 1
            i += 1
        elif c in ' \t\r':
            i += 1
        elif src.startswith('//', i):
            j = src.find('\n', i)
            i = n if j < 0 else j  # the newline itself is handled above
        elif src.startswith('/*', i):
            j = src.find('*/', i + 2)
            j = n if j < 0 else j + 2
            nl = src.count('\n', i, j)
            if nl and semi:
                toks.append(Tok('OP', ';', line))
                semi = False
            line += nl
            i = j
        elif c == '"':
            j = i + 1
            while j < n and src[j] != '"' and src[j] != '\n':
                j += 2 if src[j] == '\\' else 1
            j = min(j + 1, n)
            emit('STRING', src[i:j], line)
            i = j
        elif c == '`':
            j = src.find('`', i + 1)
            j = n if j < 0 else j + 1
            emit('STRING', src[i:j], line)
            line += src.count('\n', i, j)
            i = j
        elif c == "'":
            j = i + 1
            while j < n and src[j] != "'" and src[j] != '\n':
                j += 2 if src[j] == '\\' else 1
            j = min(j + 1, n)
            emit('CHAR', src[i:j], line)
            i = j
        elif c.isdigit() or (c == '.' and i + 1 < n and src[i + 1].isdigit()):
            m = NUM.match(src, i)
            emit('NUM', m.group(0), line)
            i = m.end()
        else:
            m = IDENT.match(src, i)
            if m:
                t = m.group(0)
                emit('KW' if t in KEYWORDS else 'IDENT', t, line)
                i = m.end()
                continue
            for op in OPS:
                if src.startswith(op, i):
                    emit('OP', op, line)
                    i += len(op)
                    break
            else:
                emit('ILLEGAL', c, line)
                i += 1
    if semi:
        toks.append(Tok('OP', ';', line))
    return toks


OPEN = {'(': ')', '[': ']', '{': '}'}


def _match(toks, i):
    """Index of the closer of the opener at toks[i]."""
    depth = 0
    for j in range(i, len(toks)):
        t = toks[j]
        if t.kind == 'OP':
            if t.text in OPEN:
                depth += 1
            elif t.text in (')', ']', '}'):
                depth -= 1
                if depth == 0:
                    return j
    return len(toks) - 1


def normal(toks):
    """Token texts without what the AST does not keep."""
    out = []
    for t in toks:
        x = t.text
        if t.kind == 'OP' and x in (')', ']', '}') and out and (out[-1] == ',' or (out[-1] == ';' and x != ']')):
            out.pop()
        out.append(x)
    return tuple(out)


def decls(src):
    """(funcs, rest): the function declarations by key, and the normal token
    texts outside them."""
    toks = scan(src)
    funcs, rest = {}, []
    inits = 0
    i, n = 0, len(toks)
    depth = 0
    while i < n:
        t = toks[i]
        top = depth == 0 and t.kind == 'KW' and t.text == 'func' and (i == 0 or toks[i - 1].text == ';')
        if not top:
            if t.kind == 'OP':
                if t.text in OPEN:
                    depth += 1
                elif t.text in (')', ']', '}'):
                    depth -= 1
            rest.append(t)
            i += 1
            continue
        j = i + 1
        recv = None
        if j < n and toks[j].text == '(':
            e = _match(toks, j)
            names = []
            for x in toks[j + 1:e]:
                if x.text == '[':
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
                j = _match(toks, j) + 1
            elif x.kind == 'OP' and x.text == '{':
                e = _match(toks, j)
                if toks[j - 1].kind == 'KW' and toks[j - 1].text in ('struct', 'interface'):
                    j = e + 1
                else:
                    end = e
                    break
            elif x.kind == 'OP' and x.text == ';':
                end = j - 1  # a declaration without a body
                break
            else:
                j += 1
        if end is None:
            end = n - 1
        key = (recv + '.' + name) if recv else name
        if key == 'init':
            key = 'init#%d' % inits
            inits += 1
        ft = toks[i:end + 1]
        first = t.line
        last = ft[-1].line
        if ft[-1].kind == 'STRING':
            last += ft[-1].text.count('\n')
        lay = tuple((x.text if x.kind in ('OP', 'KW') else x.kind, x.line - first + 1) for x in ft)
        funcs[key] = Func(normal(ft), lay, first, last)
        i = end + 1
        if i < n and toks[i].text == ';' and toks[i].line == toks[end].line:
            i += 1  # the semicolon that ends the declaration
    return funcs, normal(rest)


def strip(toks):
    """Texts of a fragment's tokens for a fragment-to-fragment comparison:
    normal(), without semicolons at the edges (a fragment may end mid-line)."""
    out = list(normal(toks))
    while out and out[-1] == ';':
        out.pop()
    while out and out[0] == ';':
        out.pop(0)
    return tuple(out)


if __name__ == '__main__':
    import sys
    for p in sys.argv[1:]:
        f, r = decls(open(p).read())
        print(p, len(f), 'funcs', len(r), 'other tokens')
        for k, v in f.items():
            print('  %-40s %4d-%4d  %d tokens' % (k, v.frm, v.to, len(v.body)))
