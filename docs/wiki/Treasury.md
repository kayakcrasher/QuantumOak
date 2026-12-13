# Treasury

## Purpose

Separate protocol revenue from newly
issued staking rewards.

## Approved Fee Allocation

| Destination | Percentage |
| --- | ---: |
| Consensus | 70% |
| Foundation | 20% |
| GROVE | 10% |

## Module Accounts

- qoak_consensus_fees
- qoak_foundation_fees
- qoak_grove_fees

These accounts have no minting permissions.

## Source Code

- engine/treasury/modules.go
- engine/treasury/route.go
- engine/txpolicy/distribution.go
- engine/app/app.go
- engine/app/blocks.go
- engine/app/treasury_test.go
- engine/app/execution_test.go

## Settlement

Transaction fees enter the native
fee collector.

End-of-block routing transfers collected
QOAK into the three protocol treasuries.

Routing uses cached state so failed
transfers can be rolled back atomically.

Rounding remainders go to consensus.

## Monetary Rules

- Routing must not mint currency.
- Routing must not burn currency.
- All collected atoms must be accounted for.
- Failed routing must not partially settle.
- Repeated settlement must not duplicate funds.

## Fee Policy

Previous minimum: 10,000 atoms.

Approved initial minimum:
1,000,000 atoms (0.01 QOAK).

Activation requires coordinated updates
to wallets, clients, tests and scripts.

Adaptive pricing remains planned.

## Current Limitations

Treasury routing has been implemented.

Full signed-transaction regression
verification is pending confirmation.

Treasury withdrawal governance and
consensus reward distribution are
not yet implemented.

GROVE service rewards remain disabled.
