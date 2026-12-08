# Validator Key Enforcement

QuantumOak requires ML-DSA-65 for all consensus validator keys.

- qoak-init rejects any non-mldsa65 validator key at genesis.
- ConsensusParams.Validator.PubKeyTypes is set to ["mldsa65"].
- Peer authentication already requires ML-DSA-65 identities.

No classical (ed25519 / secp256k1) validator keys are accepted.
