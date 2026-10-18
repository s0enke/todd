import logging

log = logging.getLogger(__name__)


def add(a: int, b: int) -> int:
    log.info("adding")
    return a + b
