import pytest
from dataclasses import replace, FrozenInstanceError

from quantumoak.wallet.core import Wallet
from quantumoak.staking.pools import StakePool
from quantumoak.consensus.validators import (
    Validator, ValidatorSet,
)
from quantumoak.consensus.proposer import select_proposer
from quantumoak.consensus.votes import Vote, Equivocation
from quantumoak.consensus.quorum import (
    QuorumCertificate, VoteBook,
)

A = "a" * 128
B = "b" * 128


@pytest.fixture(scope="module")
def network():
    wallets = tuple(Wallet.create() for _ in range(3))

    pools = tuple(
        StakePool.create(w, f"Oak {i}", "community")
        for i, w in enumerate(wallets)
    )

    members = tuple(
        Validator(
            p.pool_id,
            w.address,
            w.public_key,
            stake,
        )
        for w, p, stake in zip(
            wallets, pools, (40, 30, 30)
        )
    )

    return wallets, pools, ValidatorSet(1, members)


def vote(network, index, block=A, phase="precommit",
         height=10, round_number=0):
    wallets, pools, validators = network

    return Vote.create(
        wallets[index],
        validators,
        pools[index].pool_id,
        height,
        round_number,
        phase,
        block,
    )


def test_total_stake(network):
    assert network[2].total_stake == 100


def test_quorum_threshold(network):
    assert network[2].quorum == 67


def test_exact_two_thirds_rejected(network):
    members = tuple(
        replace(v, stake=1)
        for v in network[2].validators
    )

    validators = ValidatorSet(1, members)
    assert validators.quorum == 3


def test_deterministic_root(network):
    validators = network[2]

    reordered = ValidatorSet(
        1, tuple(reversed(validators.validators))
    )

    assert reordered.root == validators.root


def test_epoch_changes_root(network):
    validators = network[2]

    assert ValidatorSet(
        2, validators.validators
    ).root != validators.root


def test_duplicate_validator(network):
    member = network[2].validators[0]

    with pytest.raises(ValueError):
        ValidatorSet(1, (member, member))


def test_empty_set():
    with pytest.raises(ValueError):
        ValidatorSet(1, ())


def test_invalid_stake(network):
    with pytest.raises(ValueError):
        replace(network[2].validators[0], stake=-1)


def test_boolean_stake(network):
    with pytest.raises(ValueError):
        replace(network[2].validators[0], stake=True)


def test_immutable_set(network):
    with pytest.raises(FrozenInstanceError):
        network[2].epoch = 99


def test_proposer_deterministic(network):
    validators = network[2]

    assert select_proposer(
        validators, A, 10
    ) == select_proposer(validators, A, 10)


def test_proposer_is_eligible(network):
    validators = network[2]

    for slot in range(100):
        assert select_proposer(
            validators, A, slot
        ) in validators.validators


def test_invalid_seed(network):
    with pytest.raises(ValueError):
        select_proposer(network[2], "invalid", 10)


def test_signed_vote(network):
    assert vote(network, 0).valid(network[2])


@pytest.mark.parametrize("field,value", [
    ("block_hash", B),
    ("height", 11),
    ("round_number", 1),
    ("epoch", 2),
    ("phase", "prevote"),
    ("chain_id", "foreign-chain"),
    ("validator_root", B),
    ("signature", b"forged"),
])
def test_vote_tampering(network, field, value):
    forged = replace(
        vote(network, 0), **{field: value}
    )

    assert not forged.valid(network[2])


def test_valid_quorum(network):
    certificate = QuorumCertificate((
        vote(network, 0),
        vote(network, 1),
    ))

    assert certificate.valid(network[2])


def test_insufficient_quorum(network):
    certificate = QuorumCertificate((
        vote(network, 1),
        vote(network, 2),
    ))

    assert not certificate.valid(network[2])


def test_duplicate_vote_attack(network):
    signed = vote(network, 0)

    certificate = QuorumCertificate((
        signed, signed, signed
    ))

    assert not certificate.valid(network[2])


def test_mixed_block_attack(network):
    certificate = QuorumCertificate((
        vote(network, 0, A),
        vote(network, 1, B),
    ))

    assert not certificate.valid(network[2])


def test_mixed_round_attack(network):
    certificate = QuorumCertificate((
        vote(network, 0),
        vote(network, 1, round_number=1),
    ))

    assert not certificate.valid(network[2])


def test_mixed_phase_attack(network):
    certificate = QuorumCertificate((
        vote(network, 0),
        vote(network, 1, phase="prevote"),
    ))

    assert not certificate.valid(network[2])


def test_equivocation_detection(network):
    book = VoteBook(network[2])

    book.submit(vote(network, 0, A))
    evidence = book.submit(vote(network, 0, B))

    assert isinstance(evidence, Equivocation)
    assert evidence.valid(network[2])


def test_retransmission_not_equivocation(network):
    book = VoteBook(network[2])

    assert book.submit(vote(network, 0)) is None
    assert book.submit(vote(network, 0)) is None


def test_vote_book_quorum(network):
    book = VoteBook(network[2])
    first = vote(network, 0)

    book.submit(first)

    assert book.certificate(first.position, A) is None

    book.submit(vote(network, 1))

    certificate = book.certificate(first.position, A)

    assert certificate.valid(network[2])


def test_wrong_signer(network):
    wallets, pools, validators = network

    with pytest.raises(ValueError):
        Vote.create(
            wallets[1],
            validators,
            pools[0].pool_id,
            10, 0, "precommit", A,
        )


def test_old_validator_set_replay(network):
    validators = network[2]
    updated = ValidatorSet(2, validators.validators)

    assert not vote(network, 0).valid(updated)


def test_forged_equivocation(network):
    first = vote(network, 0)
    second = replace(first, block_hash=B)

    assert not Equivocation(
        first, second
    ).valid(network[2])


def test_different_round_not_equivocation(network):
    first = vote(network, 0, A)
    second = vote(network, 0, B, round_number=1)

    assert not Equivocation(
        first, second
    ).valid(network[2])
