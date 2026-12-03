# QuantumOak Architecture

## Mission

An independent, decentralized, post-quantum
Proof of Stake Layer 1 blockchain.

## Engineering philosophy

- Reuse established open-source infrastructure.
- Prefer standardized cryptography.
- Avoid unnecessary protocol invention.
- Preserve deterministic state transitions.
- Prioritize security over advertised throughput.
- Support independent implementations.
- Support mobile and desktop participation.

## Cryptography

- ML-DSA-65 signatures.
- SHA3-512 consensus commitments.
- Evaluate ML-KEM-768 for secure transport.
- Separate wallet and validator signing keys.
- No classical-only consensus authentication.

## Consensus

- Evaluate CometBFT as a reusable engine.
- Stake-weighted Byzantine fault tolerance.
- Strictly greater than two-thirds quorum.
- Persistent validator signing protection.
- Deterministic validator set transitions.
- Independently verified equivocation evidence.

## Economics

- Five-day epochs.
- Permissionless stake pools.
- Non-custodial delegation.
- Operator-defined commissions.
- Recommended commission of 1-5 percent.
- Foundation funded through ordinary staking.
- One-time founder allocation.
- No permanent founder royalties.

## Governance

- No master keys.
- No privileged foundation accounts.
- No discretionary minting.
- No mandatory foundation services.
- No forced software upgrades.
- Public improvement proposals.
- Independent node validation.
- Voluntary software adoption.

## Development requirements

- Pin upstream dependency versions.
- Preserve upstream licenses and attribution.
- Maintain a software bill of materials.
- Document all upstream modifications.
- Test cryptographic interoperability.
- Test Byzantine and adversarial behavior.
- Test crash recovery and network partitions.
- Require independent review before mainnet.

## Node profiles

Seed: lightweight verification.
Oak: independent full validation.
Ancient Oak: archival full validation.

Validator operation is a separate role.

## Network independence

The network must remain operational without
the founders, foundation, official website,
official repository or foundation-operated nodes,
provided sufficient independent stake remains online.
