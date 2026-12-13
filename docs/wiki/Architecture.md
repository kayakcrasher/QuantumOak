# System Architecture

## Source Map

| Directory | Responsibility |
| --- | --- |
| engine/accounts | Post-quantum account identities |
| engine/ante | Transaction security checks |
| engine/app | Application and block execution |
| engine/consensus | Modified CometBFT engine |
| engine/genesis | Initial monetary state |
| engine/monetary | Currency and issuance policy |
| engine/staking | Delegation and validator economics |
| engine/treasury | Protocol fee routing |
| engine/txpolicy | Transaction admission policy |
| engine/pqcrypto | Post-quantum cryptography |
| engine/wallet | Wallet and transaction signing |
| engine/mobile | Mobile engine interfaces |
| engine/nodeinit | Independent node initialization |
| engine/nodeclient | Node communication |
| engine/network | Network configuration |
| engine/principal | Legacy experimental ledger |
| engine/cmd | Command-line applications |
| android | Android application |
| quantumoak | Python reference implementation |
| docs | Protocol documentation |
| .github/workflows | Automated verification and builds |

## Transaction Lifecycle

1. Wallet constructs a transaction.
2. Wallet signs using ML-DSA-65.
3. Node decodes and validates the transaction.
4. Admission rules verify fees and gas.
5. Authentication verifies account ownership.
6. Bank keeper collects transaction fees.
7. Message handlers execute state changes.
8. EndBlock processes protocol operations.
9. Consensus commits the resulting state.

## Architectural Boundaries

ROOTS owns monetary and consensus rules.

GROVE will verify infrastructure services.

FUNDS will manage organized capital.

CANOPY will provide programmable execution.

MARKET will provide trading infrastructure.

BRIDGE will provide cross-chain settlement.

Future modules must not bypass ROOTS
monetary and security invariants.

## Dependency Principles

- Consensus execution must be deterministic.
- External APIs must not directly determine state.
- Modules communicate through explicit interfaces.
- Private keys must remain outside shared state.
- Monetary calculations use integer atoms.
- State mutations require atomic execution.
