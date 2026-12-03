import pytest
from dataclasses import replace

from quantumoak.wallet.core import Wallet
from quantumoak.staking.pools import StakePool, PoolRegistry


@pytest.fixture(scope="module")
def wallet():
    return Wallet.create()


@pytest.fixture(scope="module")
def pool(wallet):
    return StakePool.create(
        wallet, "Oak Grove", "community", 300
    )


def test_valid_pool(pool):
    assert pool.valid()


def test_pool_id(pool):
    assert len(pool.pool_id) == 128


def test_recommended_commission(pool):
    assert pool.recommended_commission


@pytest.mark.parametrize("category", [
    "foundation",
    "business",
    "charity",
    "community",
    "personal",
])
def test_pool_categories(wallet, category):
    assert StakePool.create(
        wallet, "Oak Pool", category
    ).valid()


@pytest.mark.parametrize("commission", [
    0, 100, 500, 1000, 10000
])
def test_allowed_commissions(wallet, commission):
    assert StakePool.create(
        wallet, "Oak Pool", "personal", commission
    ).valid()


@pytest.mark.parametrize("commission", [
    -1, 10001, 1.5, True
])
def test_invalid_commissions(wallet, commission):
    with pytest.raises(ValueError):
        StakePool.create(
            wallet, "Oak Pool", "personal", commission
        )


def test_invalid_category(wallet):
    with pytest.raises(ValueError):
        StakePool.create(wallet, "Oak Pool", "invalid")


def test_empty_name(wallet):
    with pytest.raises(ValueError):
        StakePool.create(wallet, "", "personal")


def test_long_name(wallet):
    with pytest.raises(ValueError):
        StakePool.create(wallet, "x" * 65, "personal")


def test_tampered_commission(pool):
    assert not replace(pool, commission_bps=900).valid()


def test_tampered_category(pool):
    assert not replace(pool, category="business").valid()


def test_tampered_name(pool):
    assert not replace(pool, name="Fake Pool").valid()


def test_invalid_signature(pool):
    assert not replace(pool, signature=b"fake").valid()


def test_wrong_operator(pool):
    other = Wallet.create()
    assert not replace(pool, operator=other.address).valid()


def test_register(pool):
    registry = PoolRegistry()
    registry.register(pool)
    assert registry.count() == 1


def test_lookup(pool):
    registry = PoolRegistry()
    registry.register(pool)
    assert registry.get(pool.pool_id) == pool


def test_duplicate_registration(pool):
    registry = PoolRegistry()
    registry.register(pool)

    with pytest.raises(ValueError):
        registry.register(pool)


def test_category_filter(pool):
    registry = PoolRegistry()
    registry.register(pool)
    assert registry.list_pools("community") == [pool]
    assert registry.list_pools("business") == []


def test_independent_operators(pool):
    registry = PoolRegistry()
    registry.register(pool)

    other = StakePool.create(
        Wallet.create(), "Business Oak", "business"
    )

    registry.register(other)
    assert registry.count() == 2


def test_no_foundation_privilege(wallet):
    pool = StakePool.create(
        wallet, "Foundation", "foundation", 300
    )

    registry = PoolRegistry()
    registry.register(pool)
    assert registry.count() == 1


def test_reject_unsigned_pool(pool):
    registry = PoolRegistry()

    with pytest.raises(ValueError):
        registry.register(replace(pool, signature=b""))
