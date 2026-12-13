# ADR 0002: Protocol Fee Allocation

Status: Approved

## Decision

Allocate collected transaction fees:

- 70% consensus.
- 20% foundation.
- 10% GROVE.

Use deterministic integer arithmetic.

Assign rounding remainders to consensus.

## Rationale

Fund consensus, development and useful
infrastructure without additional issuance.

## Consequences

Separate treasury accounts are required.

Treasury routing and treasury spending
are distinct protocol operations.

## Verification

Test conservation, atomic rollback,
duplicate settlement and account permissions.
