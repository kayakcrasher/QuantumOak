from collections import Counter

from quantumoak.blockchain.policy import MAX_COMMISSION_BPS


def proportional_split(total, weights):
    if type(total) is not int or total < 0:
        raise ValueError("Invalid reward total")

    for weight in weights.values():
        if type(weight) is not int or weight < 0:
            raise ValueError("Invalid weight")

    weights = {
        key: weight
        for key, weight in weights.items()
        if weight > 0
    }

    denominator = sum(weights.values())

    if denominator == 0:
        return {}

    payouts = {}
    remainders = []

    for key, weight in sorted(weights.items()):
        amount, remainder = divmod(
            total * weight,
            denominator,
        )

        payouts[key] = amount
        remainders.append((remainder, key))

    remaining = total - sum(payouts.values())

    remainders.sort(
        key=lambda item: (-item[0], item[1])
    )

    for _, key in remainders[:remaining]:
        payouts[key] += 1

    return payouts


def active_weights(engine, pool_id, epoch):
    weights = Counter()

    for bond in engine._bonds:
        if bond.pool_id != pool_id:
            continue

        if bond.activation_epoch > epoch:
            continue

        if (
            bond.deactivation_epoch is not None
            and epoch >= bond.deactivation_epoch
        ):
            continue

        weights[bond.owner] += bond.amount

    return dict(weights)


def pool_rewards(engine, pool_id, epoch, reward):
    if type(epoch) is not int or epoch < 0:
        raise ValueError("Invalid epoch")

    if type(reward) is not int or reward < 0:
        raise ValueError("Invalid reward")

    pool = engine.registry.get(pool_id)

    if pool is None:
        raise ValueError("Unknown pool")

    if not engine.eligible(pool_id, epoch):
        raise ValueError("Ineligible pool")

    weights = active_weights(
        engine, pool_id, epoch
    )

    commission = (
        reward * pool.commission_bps
        // MAX_COMMISSION_BPS
    )

    payouts = Counter(proportional_split(
        reward - commission,
        weights,
    ))

    payouts[pool.operator] += commission

    if sum(payouts.values()) != reward:
        raise ValueError("Reward conservation failure")

    return dict(sorted(payouts.items()))


def epoch_rewards(engine, epoch, budget, performance):
    if type(epoch) is not int or epoch < 0:
        raise ValueError("Invalid epoch")

    if type(budget) is not int or budget < 0:
        raise ValueError("Invalid budget")

    if budget > engine.ledger.fees:
        raise ValueError("Insufficient reward funds")

    weights = {}

    for pool_id, score in performance.items():
        if type(score) is not int or score < 0:
            raise ValueError("Invalid performance")

        if engine.registry.get(pool_id) is None:
            raise ValueError("Unknown pool")

        if engine.eligible(pool_id, epoch):
            weights[pool_id] = score

    allocations = proportional_split(
        budget, weights
    )

    payouts = Counter()

    for pool_id, reward in allocations.items():
        payouts.update(pool_rewards(
            engine, pool_id, epoch, reward
        ))

    return dict(sorted(payouts.items()))
