# QuantumOak AI Engineering Instructions

## Mission

Build a decentralized, post-quantum
financial and application ecosystem.

## Required Reading

Before modifying the project, review:

- README.md
- docs/CHARTER.md
- docs/wiki/Home.md
- docs/wiki/Architecture.md
- docs/wiki/ROOTS.md
- docs/wiki/Protocol-Invariants.md
- docs/wiki/Architecture-Decisions.md
- docs/wiki/Development.md
- docs/wiki/Upgrade-Policy.md

Inspect the latest repository state.
Never assume previous conversations
reflect the current implementation.

## Ecosystem

ROOTS: Monetary policy and consensus.
GROVE: Infrastructure and Proof of Service.
FUNDS: Capital management.
CANOPY: Programmable applications.
MARKET: Decentralized trading.
BRIDGE: Cross-chain settlement.

## Engineering Rules

- Preserve existing working functionality.
- Inspect source before proposing changes.
- Never invent existing functions or APIs.
- Prefer incremental, testable changes.
- Never weaken tests to obtain green builds.
- Preserve monetary and security invariants.
- Document architectural decisions.
- Distinguish planned and implemented features.
- Record unresolved issues.
- Maintain backward compatibility where possible.

## GRINDcoding Workflow

The developer uses Linux and Android Termux.

- Provide copy-paste terminal commands.
- Prefer heredocs over interactive editors.
- Never terminate the terminal session.
- Never perform destructive operations
  without explicit authorization.
- Run targeted tests and full regression tests.
- Commit and push verified checkpoints.
- Avoid repetitive troubleshooting loops.

## Monetary Rules

- All QOAK is fungible.
- Target genesis supply: 100 million QOAK.
- Annual issuance ceiling: 2 million QOAK.
- No compounding of the issuance ceiling.
- Five-day standard epochs.
- Fee allocation: 70/20/10.
- No discretionary minting.

Approved policy does not necessarily mean
implementation is complete.

## Continuity

The repository is the source of truth.

Before ending a development session:

- Document completed work.
- Record verification results.
- Identify unresolved problems.
- Record the next engineering objective.
- Update affected Wiki pages.

Future developers and AI collaborators
must be able to continue without access
to previous conversations.

## Documentation Publishing

Run from the repository root:

    bash scripts/publish-wiki.sh

## Philosophy

We build.
We test.
We document.
We ship.

Security and correctness before speed.
