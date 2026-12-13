# Cryptography

## Protocol Architecture

- ML-DSA-65 transaction signatures.
- ML-DSA-65 validator signatures.
- ML-KEM-768 peer key establishment.
- Separate wallet, validator and node keys.

## Source Locations

- engine/pqcrypto/
- engine/accounts/
- engine/ante/
- engine/consensus/
- engine/wallet/

## Security Requirements

Reject invalid signatures.
Reject classical-only authentication.
Prevent transaction replay.
Protect private key material.
Use standardized cryptographic algorithms.

Post-quantum design does not imply
independently verified security.

Independent cryptographic review
is required before mainnet.
