from poc.s6_equivalent import first


def test_one():
    assert first([1]) == 1


def test_empty():
    assert first([]) is None
