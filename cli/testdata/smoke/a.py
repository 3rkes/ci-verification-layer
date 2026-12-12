import pytest


class TestSuite:
    @pytest.mark.parametrize("picked", [True, False], ids=["a+b.$", "extra"])
    def test_item(self, picked):
        assert picked
