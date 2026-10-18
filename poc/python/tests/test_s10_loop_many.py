from poc.s10_loop_many import total


def test_empty():
    assert total([]) == 0


def test_one():
    assert total([3]) == 3


def test_many():
    assert total([1, 2]) == 3
