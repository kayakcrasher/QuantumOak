from dataclasses import dataclass

from quantumoak.consensus.votes import Vote, Equivocation


@dataclass(frozen=True, slots=True)
class QuorumCertificate:
    votes: tuple

    def voting_stake(self, validators):
        if type(self.votes) is not tuple:
            raise ValueError("Invalid certificate")

        if not self.votes:
            raise ValueError("Empty certificate")

        if any(not isinstance(v, Vote) for v in self.votes):
            raise ValueError("Invalid vote")

        first = self.votes[0]
        seen = set()
        total = 0

        for vote in self.votes:
            if not vote.valid(validators):
                raise ValueError("Invalid signature or context")

            if vote.position != first.position:
                raise ValueError("Mixed consensus positions")

            if vote.block_hash != first.block_hash:
                raise ValueError("Mixed block hashes")

            if vote.pool_id in seen:
                raise ValueError("Duplicate voter")

            seen.add(vote.pool_id)
            total += validators.get(vote.pool_id).stake

        return total

    def valid(self, validators):
        try:
            return (
                self.voting_stake(validators)
                >= validators.quorum
            )
        except (ValueError, TypeError):
            return False


class VoteBook:
    def __init__(self, validators):
        self.validators = validators
        self._votes = {}

    def submit(self, vote):
        if not isinstance(vote, Vote):
            raise ValueError("Invalid vote")

        if not vote.valid(self.validators):
            raise ValueError("Invalid consensus vote")

        key = (vote.pool_id, vote.position)
        previous = self._votes.get(key)

        if previous is not None:
            if previous.block_hash != vote.block_hash:
                return Equivocation(previous, vote)

            return None

        self._votes[key] = vote
        return None

    def certificate(self, position, block_hash):
        votes = tuple(sorted(
            (
                vote for vote in self._votes.values()
                if vote.position == position
                and vote.block_hash == block_hash
            ),
            key=lambda vote: vote.pool_id,
        ))

        certificate = QuorumCertificate(votes)

        if not certificate.valid(self.validators):
            return None

        return certificate
