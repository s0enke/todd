from poc.s9_loop_zero_one import total


def test_empty():
    assert total([]) == 0


def test_one():
    assert total([3]) == 3
