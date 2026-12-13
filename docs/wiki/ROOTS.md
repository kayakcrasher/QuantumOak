# ROOTS

ROOTS is the monetary and consensus foundation
of QuantumOak.

## Approved Monetary Policy

- Native currency: QOAK.
- Base denomination: aqoak.
- One QOAK equals 100,000,000 atoms.
- Target genesis supply: 100 million QOAK.
- Maximum annual issuance: 2 million QOAK.
- Five-day standard epochs.
- 73 standard epochs per 365-day year.
- All QOAK is fungible.
- All QOAK may participate in staking.
- No discretionary minting.
- No fixed lifetime supply ceiling.

The issuance ceiling does not compound.

Individual holders may reinvest their rewards,
but reinvestment does not increase the
aggregate protocol issuance ceiling.

## Implementation

Primary source directories:

- engine/monetary/
- engine/staking/
- engine/consensus/
- engine/txpolicy/
- engine/app/

The issuance engine limits reward-bearing
stake used in its issuance calculation
to the configured genesis supply ceiling.

Actual rewards depend on eligible stake
and validator performance.

## Legacy Principal Ledger

The experimental principal ledger exists
under engine/principal/.

It was developed to distinguish original
genesis capital from newly issued rewards.

This distinction is no longer part of the
approved monetary architecture.

The ledger must not restrict fungibility
or staking eligibility.

Retirement requires a documented state
migration or a new development network.

## Outstanding Work

- Complete fungibility verification.
- Review issuance boundary conditions.
- Complete independent validator testing.
- Integrate consensus fee rewards.
- Establish public testnet.
- Obtain independent security review.
