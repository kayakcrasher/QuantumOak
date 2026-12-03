import json
from dataclasses import dataclass, replace

from quantumoak.crypto.signatures import verify
from quantumoak.wallet.core import derive_address
from quantumoak.blockchain.transaction import CHAIN_ID
from quantumoak.blockchain.policy import (
    MIN_DELEGATION,
    MIN_POOL_PLEDGE,
    MAX_SUPPLY,
    STAKE_ACTIVATION_EPOCHS,
)


@dataclass(frozen=True)
class Delegation:
    owner: str
    pool_id: str
    amount: int
    nonce: int
    public_key: bytes
    signature: bytes = b""

    def payload(self):
        return json.dumps({
            "version": 1,
            "type": "stake_delegation",
            "chain_id": CHAIN_ID,
            "owner": self.owner,
            "pool_id": self.pool_id,
            "amount": self.amount,
            "nonce": self.nonce,
        }, sort_keys=True, separators=(",", ":")).encode()

    def valid(self):
        if type(self.amount) is not int:
            return False

        if not MIN_DELEGATION <= self.amount <= MAX_SUPPLY:
            return False

        if type(self.nonce) is not int:
            return False

        if not 0 <= self.nonce < 2**64:
            return False

        if not isinstance(self.pool_id, str):
            return False

        if len(self.pool_id) != 128:
            return False

        if any(c not in "0123456789abcdef"
               for c in self.pool_id):
            return False

        try:
            return (
                derive_address(self.public_key) == self.owner
                and verify(
                    self.public_key,
                    self.payload(),
                    self.signature,
                )
            )
        except (ValueError, TypeError):
            return False

    @classmethod
    def create(cls, wallet, pool_id, amount, nonce):
        action = cls(
            wallet.address,
            pool_id,
            amount,
            nonce,
            wallet.public_key,
        )

        action = replace(
            action,
            signature=wallet.sign(action.payload()),
        )

        if not action.valid():
            raise ValueError("Invalid delegation")

        return action


@dataclass(frozen=True)
class Bond:
    owner: str
    pool_id: str
    amount: int
    activation_epoch: int
    nonce: int
    deactivation_epoch: int | None = None
    release_epoch: int | None = None


class StakingEngine:
    def __init__(self, ledger, registry):
        self.ledger = ledger
        self.registry = registry
        self._bonds = []
        self.current_epoch = 0

    def delegate(self, action, epoch):
        if type(epoch) is not int or epoch < 0:
            raise ValueError("Invalid epoch")

        if not isinstance(action, Delegation):
            raise ValueError("Invalid action")

        if not action.valid():
            raise ValueError("Invalid delegation")

        pool = self.registry.get(action.pool_id)

        if pool is None:
            raise ValueError("Unknown pool")

        bond = Bond(
            owner=action.owner,
            pool_id=action.pool_id,
            amount=action.amount,
            activation_epoch=epoch + STAKE_ACTIVATION_EPOCHS,
            nonce=action.nonce,
        )

        self.ledger._bond(
            action.owner,
            action.amount,
            action.nonce,
        )

        self._bonds.append(bond)
        return bond

    def owner_bonds(self, owner):
        return tuple(
            b for b in self._bonds
            if b.owner == owner
        )

    def pool_stake(self, pool_id, epoch):
        return sum(
            b.amount for b in self._bonds
            if b.pool_id == pool_id
            and b.activation_epoch <= epoch
            and (b.deactivation_epoch is None
                 or epoch < b.deactivation_epoch)
        )

    def operator_pledge(self, pool_id, epoch):
        pool = self.registry.get(pool_id)

        if pool is None:
            return 0

        return sum(
            b.amount for b in self._bonds
            if b.pool_id == pool_id
            and b.owner == pool.operator
            and b.activation_epoch <= epoch
            and (b.deactivation_epoch is None
                 or epoch < b.deactivation_epoch)
        )

    def eligible(self, pool_id, epoch):
        return (
            self.operator_pledge(pool_id, epoch)
            >= MIN_POOL_PLEDGE
        )
