# Protocol Invariants

Protocol invariants are conditions that
must remain true across every valid
state transition.

## Monetary

- Balances must never become negative.
- Unauthorized issuance is prohibited.
- Issuance must respect the protocol ceiling.
- All native QOAK must remain fungible.
- Transfers must conserve monetary supply.
- Fee routing must conserve monetary supply.

## Consensus

- Validator identities must be authenticated.
- Consensus transitions must preserve safety.
- Ineligible stake must not receive rewards.
- Reward settlement must not execute twice.
- Consensus execution must be deterministic.

## Treasury

- Treasury accounts cannot mint currency.
- Fee allocation must conserve every atom.
- Failed settlement must roll back.
- Withdrawals require authorized protocol rules.

## Wallet

- Private keys remain under owner control.
- Invalid signatures must be rejected.
- Transactions must be replay resistant.
- No centralized master recovery key.

## FUNDS

Planned invariants:

- Managers cannot seize depositor capital.
- Ownership accounting must remain solvent.
- Deposits must not capture historical income.
- Rewards must not be counted twice.
- Agent permissions must be enforceable.
- Withdrawals must respect liquidity rules.

## GROVE

Planned invariants:

- Rewards require verified useful service.
- Registering identities alone earns nothing.
- Service payouts cannot exceed available funds.
- Service rewards cannot create new issuance.

## Enforcement

Every invariant requires automated tests.

Any violation blocks production release.
