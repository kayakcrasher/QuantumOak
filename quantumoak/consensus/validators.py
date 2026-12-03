import json
from dataclasses import dataclass

from quantumoak.crypto.hashing import hash512
from quantumoak.wallet.core import derive_address
from quantumoak.blockchain.policy import MAX_SUPPLY


@dataclass(frozen=True, slots=True)
class Validator:
    pool_id: str
    operator: str
    public_key: bytes
    stake: int

    def __post_init__(self):
        if not isinstance(self.pool_id, str):
            raise ValueError("Invalid pool ID")

        if len(self.pool_id) != 128:
            raise ValueError("Invalid pool ID")

        if any(c not in "0123456789abcdef"
               for c in self.pool_id):
            raise ValueError("Invalid pool ID")

        if type(self.public_key) is not bytes:
            raise ValueError("Invalid public key")

        if derive_address(self.public_key) != self.operator:
            raise ValueError("Validator identity mismatch")

        expected = hash512(
            b"QOAK:POOL:" + self.operator.encode()
        )

        if self.pool_id != expected:
            raise ValueError("Pool identity mismatch")

        if type(self.stake) is not int:
            raise ValueError("Invalid stake")

        if not 0 < self.stake <= MAX_SUPPLY:
            raise ValueError("Invalid stake")


@dataclass(frozen=True, slots=True)
class ValidatorSet:
    epoch: int
    validators: tuple

    def __post_init__(self):
        if type(self.epoch) is not int or self.epoch < 0:
            raise ValueError("Invalid epoch")

        if type(self.validators) is not tuple:
            raise ValueError("Expected immutable tuple")

        if not self.validators:
            raise ValueError("Empty validator set")

        if any(not isinstance(v, Validator)
               for v in self.validators):
            raise ValueError("Invalid validator")

        ordered = tuple(sorted(
            self.validators,
            key=lambda v: v.pool_id,
        ))

        ids = {v.pool_id for v in ordered}
        operators = {v.operator for v in ordered}

        if len(ids) != len(ordered):
            raise ValueError("Duplicate validator")

        if len(operators) != len(ordered):
            raise ValueError("Duplicate operator")

        if sum(v.stake for v in ordered) > MAX_SUPPLY:
            raise ValueError("Stake exceeds supply")

        object.__setattr__(
            self, "validators", ordered
        )

    @property
    def total_stake(self):
        return sum(v.stake for v in self.validators)

    @property
    def quorum(self):
        return (2 * self.total_stake) // 3 + 1

    @property
    def root(self):
        payload = {
            "domain": "QOAK:VALIDATORS:1",
            "epoch": self.epoch,
            "validators": [
                {
                    "pool_id": v.pool_id,
                    "operator": v.operator,
                    "public_key": v.public_key.hex(),
                    "stake": v.stake,
                }
                for v in self.validators
            ],
        }

        return hash512(json.dumps(
            payload,
            sort_keys=True,
            separators=(",", ":"),
        ).encode())

    def get(self, pool_id):
        return next(
            (v for v in self.validators
             if v.pool_id == pool_id),
            None,
        )

    @classmethod
    def from_engine(cls, engine):
        epoch = engine.current_epoch

        validators = tuple(
            Validator(
                pool.pool_id,
                pool.operator,
                pool.public_key,
                engine.pool_stake(pool.pool_id, epoch),
            )
            for pool in engine.registry.list_pools()
            if engine.eligible(pool.pool_id, epoch)
        )

        return cls(epoch, validators)
