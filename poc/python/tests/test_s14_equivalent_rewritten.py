from poc.s14_equivalent_rewritten import first


def test_one():
    assert first([1]) == 1


def test_empty():
    assert first([]) is None
