import pytest

from quantumoak.staking.epochs import (
    epoch_at_slot,
    epoch_at_time,
    epoch_start,
    slot_at_time,
)
from quantumoak.blockchain.policy import (
    EPOCH_SECONDS,
    SLOTS_PER_EPOCH,
)


def test_five_day_epoch():
    assert EPOCH_SECONDS == 432000


def test_slots_per_epoch():
    assert SLOTS_PER_EPOCH == 86400


def test_genesis_epoch():
    assert epoch_at_slot(0) == 0


def test_last_slot():
    assert epoch_at_slot(86399) == 0


def test_next_epoch():
    assert epoch_at_slot(86400) == 1


def test_second_epoch():
    assert epoch_at_slot(172800) == 2


def test_epoch_time():
    assert epoch_at_time(1000, 433000) == 1


def test_epoch_start():
    assert epoch_start(1000, 2) == 865000


def test_slot_time():
    assert slot_at_time(1000, 1010) == 2


def test_before_genesis():
    with pytest.raises(ValueError):
        slot_at_time(1000, 999)


def test_negative_slot():
    with pytest.raises(ValueError):
        epoch_at_slot(-1)


def test_invalid_epoch():
    with pytest.raises(ValueError):
        epoch_start(1000, -1)
