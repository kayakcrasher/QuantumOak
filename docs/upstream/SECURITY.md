# Upstream Security Requirements

Upstream software must not be assumed to
provide complete post-quantum security.

Required audit surfaces:

- Account signatures
- Validator signatures
- Peer authentication
- Secure transport
- Key derivation
- Wallet recovery
- Light client verification
- Contract signature verification
- Consensus hash commitments
- Validator address derivation
- Historical validator set verification
- Long-range attack protection
- Signature and message size limits
- Denial-of-service resistance

Production dependencies must be pinned.

Preserve upstream licenses and attribution.

No classical-only authorization path may
control QuantumOak funds or consensus.
