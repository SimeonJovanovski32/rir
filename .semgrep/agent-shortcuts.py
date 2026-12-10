# Semgrep test cases for .semgrep/agent-shortcuts.yml
import abc
import unittest

import pytest


def swallow():
    # ruleid: python-except-pass
    try:
        open("x")
    except:
        pass


def swallow_typed():
    # ruleid: python-except-pass
    try:
        open("x")
    except OSError:
        pass


def handled():
    # ok: python-except-pass
    try:
        open("x")
    except OSError as e:
        print(e)


def unfinished():
    # ruleid: python-not-implemented
    raise NotImplementedError


def unfinished_msg():
    # ruleid: python-not-implemented
    raise NotImplementedError("later")


class Base(abc.ABC):
    @abc.abstractmethod
    def run(self):
        # ok: python-not-implemented
        raise NotImplementedError


# ruleid: python-pytest-skip
@pytest.mark.skip(reason="flaky")
def test_skipped():
    assert True


# ruleid: python-pytest-skip
@pytest.mark.skip
def test_skipped_bare():
    assert True


def test_skip_inside():
    # ruleid: python-pytest-skip
    pytest.skip("not now")


# ruleid: python-pytest-skip
@unittest.skip("later")
def test_unittest_skip():
    assert True


# ok: python-pytest-skip
def test_runs():
    assert True
