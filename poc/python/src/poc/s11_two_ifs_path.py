def score(a: bool, b: bool) -> int:
    r = 0
    if a:
        r += 1
    if b:
        r += 2
    return r
