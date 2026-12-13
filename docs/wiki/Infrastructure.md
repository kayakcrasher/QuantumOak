# Infrastructure

## Node Profiles

Seed: Lightweight verification.
Oak: Independent full verification.
Ancient Oak: Archival verification.

Validator operation is a separate role.

## Source Locations

- engine/consensus/
- engine/nodeinit/
- engine/nodeclient/
- engine/network/
- engine/mobile/
- engine/scripts/
- .github/workflows/

## Deployment Requirements

Each independent node requires:

- Compatible protocol software.
- Verified genesis configuration.
- Correct chain identity.
- Independent node keys.
- Persistent application state.
- Appropriate peer configuration.

Validators additionally require
protected consensus signing keys.

## Network Independence

The network must not depend on
foundation-operated infrastructure.

Independent nodes must verify
state transitions locally.

## Operational Requirements

- Persistent state recovery.
- Peer authentication.
- Network partition testing.
- Resource monitoring.
- Version compatibility.
- Documented upgrade procedures.

## Development Status

Independent node enrollment and
experimental devnet infrastructure exist.

Production decentralization and
mobile consensus operation require
further verification.
