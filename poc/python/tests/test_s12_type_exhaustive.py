from poc.s12_type_exhaustive import next_light


def test_red():
    assert next_light("red") == "green"


def test_green():
    assert next_light("green") == "red"
