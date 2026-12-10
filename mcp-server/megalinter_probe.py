"""INTENTIONAL MegaLinter failures - test PR, do not merge."""

import os


def probe(callback):
    try:
        callback()
    except:
        pass
