import json
from dataclasses import dataclass, replace

from quantumoak.crypto.hashing import hash512
from quantumoak.crypto.signatures import verify
from quantumoak.wallet.core import Wallet, derive_address
from quantumoak.blockchain.transaction import CHAIN_ID
from quantumoak.blockchain.policy import (
    POOL_CATEGORIES,
    MAX_COMMISSION_BPS,
    RECOMMENDED_COMMISSION_MIN,
    RECOMMENDED_COMMISSION_MAX,
)


@dataclass(frozen=True)
class StakePool:
    name: str
    category: str
    operator: str
    public_key: bytes
    commission_bps: int
    signature: bytes = b""

    @property
    def pool_id(self):
        return hash512(
            b"QOAK:POOL:" + self.operator.encode()
        )

    @property
    def recommended_commission(self):
        return (
            RECOMMENDED_COMMISSION_MIN
            <= self.commission_bps
            <= RECOMMENDED_COMMISSION_MAX
        )

    def payload(self):
        return json.dumps({
            "version": 1,
            "type": "pool_registration",
            "chain_id": CHAIN_ID,
            "name": self.name,
            "category": self.category,
            "operator": self.operator,
            "commission_bps": self.commission_bps,
        }, sort_keys=True, separators=(",", ":")).encode()

    def valid(self):
        if not isinstance(self.name, str):
            return False

        if not 1 <= len(self.name.strip()) <= 64:
            return False

        if not self.name.isprintable():
            return False

        if not isinstance(self.category, str):
            return False

        if self.category not in POOL_CATEGORIES:
            return False

        if type(self.commission_bps) is not int:
            return False

        if not 0 <= self.commission_bps <= MAX_COMMISSION_BPS:
            return False

        try:
            if derive_address(self.public_key) != self.operator:
                return False

            return verify(
                self.public_key,
                self.payload(),
                self.signature,
            )
        except (ValueError, TypeError):
            return False

    @classmethod
    def create(cls, wallet: Wallet, name, category,
               commission_bps=300):
        pool = cls(
            name=name,
            category=category,
            operator=wallet.address,
            public_key=wallet.public_key,
            commission_bps=commission_bps,
        )

        pool = replace(
            pool,
            signature=wallet.sign(pool.payload()),
        )

        if not pool.valid():
            raise ValueError("Invalid pool registration")

        return pool


class PoolRegistry:
    def __init__(self):
        self._pools = {}

    def register(self, pool):
        if not isinstance(pool, StakePool):
            raise ValueError("Invalid pool type")

        if not pool.valid():
            raise ValueError("Invalid pool registration")

        if pool.pool_id in self._pools:
            raise ValueError("Pool already registered")

        self._pools[pool.pool_id] = pool
        return pool.pool_id

    def get(self, pool_id):
        return self._pools.get(pool_id)

    def list_pools(self, category=None):
        return [
            pool
            for _, pool in sorted(self._pools.items())
            if category is None or pool.category == category
        ]

    def count(self):
        return len(self._pools)
