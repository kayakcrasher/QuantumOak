from quantumoak.blockchain.policy import (
    EPOCH_SECONDS,
    TARGET_BLOCK_SECONDS,
    SLOTS_PER_EPOCH,
)


def epoch_at_slot(slot: int) -> int:
    if type(slot) is not int or slot < 0:
        raise ValueError("Invalid slot")

    return slot // SLOTS_PER_EPOCH


def slot_at_time(genesis_time: int, timestamp: int) -> int:
    if type(genesis_time) is not int:
        raise ValueError("Invalid genesis time")

    if type(timestamp) is not int:
        raise ValueError("Invalid timestamp")

    if genesis_time < 0 or timestamp < genesis_time:
        raise ValueError("Invalid time")

    return (
        timestamp - genesis_time
    ) // TARGET_BLOCK_SECONDS


def epoch_at_time(genesis_time: int, timestamp: int) -> int:
    return epoch_at_slot(
        slot_at_time(genesis_time, timestamp)
    )


def epoch_start(genesis_time: int, epoch: int) -> int:
    if type(epoch) is not int or epoch < 0:
        raise ValueError("Invalid epoch")

    if type(genesis_time) is not int or genesis_time < 0:
        raise ValueError("Invalid genesis time")

    return genesis_time + epoch * EPOCH_SECONDS
