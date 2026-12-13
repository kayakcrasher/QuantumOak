# Protocol Upgrade Policy

## Change Classification

### Documentation

No protocol behavior changes.

### Application

Wallets, interfaces and developer tools.

### Consensus

Changes affecting deterministic execution,
validator selection or block validity.

### Monetary

Changes affecting issuance, balances,
fees, staking or reward distribution.

### State Migration

Changes to persisted database structures,
module accounts or serialized records.

## Consensus Upgrade Requirements

- Publish the proposed change.
- Document compatibility implications.
- Identify the activation mechanism.
- Test old and new software behavior.
- Verify deterministic state transitions.
- Test migration on representative state.
- Verify monetary conservation.
- Test restart and recovery.
- Obtain appropriate independent review.

## Migration Safety

Never assume that adding or removing
a database store is backward compatible.

Never silently reinterpret existing balances.

Migration procedures must be repeatable
and independently verifiable.

Production recovery must not permit
arbitrary rewriting of committed history.

## Governance

Protocol changes must follow publicly
documented adoption procedures.

The foundation must not possess
unrestricted upgrade or minting authority.

## Required Upgrade Record

- Previous version.
- Proposed version.
- Affected modules.
- State changes.
- Activation conditions.
- Compatibility requirements.
- Verification results.
- Recovery procedures.
- Known risks.
