# Wallet Architecture

## Ownership

QuantumOak wallets are noncustodial.

Private keys remain under user control.
Recovery uses a 24-word recovery phrase.

Passwords protect locally encrypted keys.
No centralized recovery authority exists.

## Source Locations

- engine/wallet/
- engine/accounts/
- engine/mobile/
- engine/cmd/qoak-wallet/
- android/

## Transaction Construction

Transactions include:

- Chain identity.
- Account number.
- Account sequence.
- Message payload.
- Native currency fee.
- Gas limit.
- Post-quantum signature.

## Planned Extensions

- Fund management.
- Restricted agent wallets.
- Multisignature authorization.
- Programmable spending permissions.

These extensions require implementation
and verification before production use.
