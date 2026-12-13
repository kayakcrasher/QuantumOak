# Verification and Testing

## Test Layers

### Unit Tests

Verify isolated functions and rules.

### Integration Tests

Verify interaction between modules
using real application components.

### Consensus Tests

Verify independent node agreement,
validator transitions and finality.

### Adversarial Tests

Verify rejection of invalid signatures,
replayed transactions, malformed messages
and unauthorized financial operations.

### Recovery Tests

Verify persistent state after restart,
interrupted execution and failed settlement.

### Economic Tests

Verify issuance ceilings, reward eligibility,
fee conservation and financial accounting.

## Release Requirements

- Full engine regression suite.
- Independent multi-node verification.
- Monetary invariant verification.
- Wallet compatibility verification.
- Persistent state recovery.
- Dependency and license review.
- Security review appropriate to release.

## Existing Test Infrastructure

- engine/app/
- engine/staking/
- engine/monetary/
- engine/treasury/
- engine/txpolicy/
- engine/wallet/
- engine/scripts/
- .github/workflows/

## Reporting

Record the tested commit, environment,
commands, results and known limitations.

Passing unit tests alone does not
establish production readiness.
