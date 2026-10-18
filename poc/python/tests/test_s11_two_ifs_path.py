from poc.s11_two_ifs_path import score


def test_a_only():
    assert score(True, False) == 1


def test_b_only():
    assert score(False, True) == 2
