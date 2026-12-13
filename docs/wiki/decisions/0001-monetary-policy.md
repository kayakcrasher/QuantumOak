# ADR 0001: Fungible QOAK

Status: Approved

## Context

The original principal ledger distinguished
genesis capital from newly issued rewards.

This would introduce different economic
properties between units of QOAK.

## Decision

All QOAK remains fungible and stake eligible.

Aggregate annual issuance is capped at
2 million QOAK under the approved policy.

Individual compounding is permitted.

Aggregate issuance ceiling compounding
is prohibited.

## Rationale

- Simpler monetary accounting.
- Equal treatment of currency units.
- Improved exchange compatibility.
- Simpler fund management.
- Improved atomic swap compatibility.

## Consequences

The principal ledger is obsolete as a
monetary eligibility mechanism.

Its retirement requires a safe migration.

## Verification

Test issuance ceilings, reward reinvestment,
transfers and monetary conservation.
