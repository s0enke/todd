def double(n: int) -> int:
    if not isinstance(n, int):
        raise TypeError("not a number")
    return n * 2
