import pytest

import left
import right


def test_left():
    assert left.value() == 1


def test_right():
    assert right.value() == 1


def test_fail():
    assert False, "private failure detail"


@pytest.fixture
def broken_setup():
    pytest.fail("private setup detail")


@pytest.fixture
def broken_teardown():
    yield
    pytest.fail("private teardown detail")


def test_setup(broken_setup):
    pass


def test_teardown(broken_teardown):
    pass


def test_skip():
    pytest.skip("private skip detail")


@pytest.mark.skip(reason="fixture marker")
def test_marked():
    pass
