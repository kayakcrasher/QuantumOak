import sqlite3
import pytest

from quantumoak.wallet.core import Wallet
from quantumoak.blockchain.ledger import Ledger
from quantumoak.blockchain.policy import GENESIS_SUPPLY
from quantumoak.blockchain.transaction import Transaction
from quantumoak.storage.state import StateStore, state_root


@pytest.fixture(scope="module")
def wallets():
    return Wallet.create(), Wallet.create()


@pytest.fixture
def ledger(wallets):
    return Ledger({wallets[0].address: 1000})


@pytest.fixture
def store(tmp_path):
    return StateStore(tmp_path / "state.db")


def test_empty_store(store):
    assert store.load() is None


def test_snapshot_restore(ledger):
    restored = Ledger.restore(ledger.snapshot())
    assert restored.snapshot() == ledger.snapshot()


def test_save_load(store, ledger):
    store.save(ledger)
    assert store.load().snapshot() == ledger.snapshot()


def test_restart(store, ledger):
    store.save(ledger)
    reopened = StateStore(store.path)
    assert reopened.load().total_supply == 1000


def test_state_root(ledger):
    assert len(state_root(ledger)) == 128


def test_deterministic_root(ledger):
    restored = Ledger.restore(ledger.snapshot())
    assert state_root(ledger) == state_root(restored)


def test_root_changes(ledger, wallets):
    before = state_root(ledger)
    ledger.apply(Transaction.create(
        wallets[0], wallets[1].address, 100, 5, 0
    ))
    assert state_root(ledger) != before


def test_persistent_transfer(store, ledger, wallets):
    tx = Transaction.create(
        wallets[0], wallets[1].address, 100, 5, 0
    )
    ledger.apply(tx)
    store.save(ledger)
    restored = store.load()

    assert restored.balance(tx.sender) == 895
    assert restored.balance(tx.recipient) == 100
    assert restored.nonce(tx.sender) == 1
    assert restored.fees == 5


def test_persistent_replay(store, ledger, wallets):
    tx = Transaction.create(
        wallets[0], wallets[1].address, 100, 5, 0
    )
    ledger.apply(tx)
    store.save(ledger)

    with pytest.raises(ValueError, match="nonce"):
        store.load().apply(tx)


def test_corrupt_state(store, ledger):
    store.save(ledger)

    with sqlite3.connect(store.path) as db:
        db.execute("""
            UPDATE ledger_state SET payload = ?
        """, (b"corrupt",))

    with pytest.raises(ValueError, match="checksum"):
        store.load()


def test_negative_restored_balance(ledger, wallets):
    state = ledger.snapshot()
    state["accounts"][wallets[0].address]["balance"] = -1

    with pytest.raises(ValueError):
        Ledger.restore(state)


def test_restored_supply_growth(ledger, wallets):
    state = ledger.snapshot()

    state["accounts"][wallets[0].address]["balance"] = (
        GENESIS_SUPPLY + 1
    )

    restored = Ledger.restore(state)

    assert restored.total_supply > GENESIS_SUPPLY
    assert restored.snapshot() == state


def test_overwrite_state(store, ledger, wallets):
    store.save(ledger)

    ledger.apply(Transaction.create(
        wallets[0], wallets[1].address, 100, 5, 0
    ))

    store.save(ledger)
    assert store.load().snapshot() == ledger.snapshot()
