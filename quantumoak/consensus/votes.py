import json
from dataclasses import dataclass, replace

from quantumoak.crypto.signatures import verify
from quantumoak.blockchain.transaction import CHAIN_ID
from quantumoak.consensus.proposer import valid_hash

PHASES = frozenset({"prevote", "precommit"})


@dataclass(frozen=True, slots=True)
class Vote:
    pool_id: str
    validator_root: str
    epoch: int
    height: int
    round_number: int
    phase: str
    block_hash: str
    signature: bytes = b""
    chain_id: str = CHAIN_ID

    def payload(self):
        return json.dumps({
            "domain": "QOAK:VOTE:1",
            "chain_id": self.chain_id,
            "pool_id": self.pool_id,
            "validator_root": self.validator_root,
            "epoch": self.epoch,
            "height": self.height,
            "round": self.round_number,
            "phase": self.phase,
            "block_hash": self.block_hash,
        }, sort_keys=True, separators=(",", ":")).encode()

    @property
    def position(self):
        return (
            self.chain_id,
            self.validator_root,
            self.epoch,
            self.height,
            self.round_number,
            self.phase,
        )

    def valid(self, validators):
        if self.chain_id != CHAIN_ID:
            return False

        for value in (
            self.epoch,
            self.height,
            self.round_number,
        ):
            if type(value) is not int:
                return False

            if not 0 <= value < 2**64:
                return False

        if self.epoch != validators.epoch:
            return False

        if self.validator_root != validators.root:
            return False

        if not isinstance(self.phase, str):
            return False

        if self.phase not in PHASES:
            return False

        if not valid_hash(self.block_hash):
            return False

        if not valid_hash(self.pool_id):
            return False

        if type(self.signature) is not bytes:
            return False

        validator = validators.get(self.pool_id)

        if validator is None:
            return False

        try:
            return verify(
                validator.public_key,
                self.payload(),
                self.signature,
            )
        except (ValueError, TypeError):
            return False

    @classmethod
    def create(
        cls, wallet, validators, pool_id,
        height, round_number, phase, block_hash,
    ):
        vote = cls(
            pool_id,
            validators.root,
            validators.epoch,
            height,
            round_number,
            phase,
            block_hash,
        )

        vote = replace(
            vote,
            signature=wallet.sign(vote.payload()),
        )

        if not vote.valid(validators):
            raise ValueError("Invalid consensus vote")

        return vote


@dataclass(frozen=True, slots=True)
class Equivocation:
    first: Vote
    second: Vote

    def valid(self, validators):
        return (
            self.first.pool_id == self.second.pool_id
            and self.first.position == self.second.position
            and self.first.block_hash != self.second.block_hash
            and self.first.valid(validators)
            and self.second.valid(validators)
        )
