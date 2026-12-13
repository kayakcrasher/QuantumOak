# Developer Handbook

## Engineering Philosophy

GRINDcoding means building incrementally,
expecting failures, testing assumptions
and verifying every meaningful change.

## Standard Workflow

1. Inspect existing implementation.
2. Identify affected modules.
3. Review protocol invariants.
4. Define the expected behavior.
5. Write or extend automated tests.
6. Implement the change.
7. Run targeted tests.
8. Run full regression tests.
9. Update documentation.
10. Commit and push a checkpoint.
11. Verify GitHub Actions.

## Development Environments

- Linux.
- Android Termux.
- GitHub Actions.
- Desktop development environments.

Mobile development is a first-class
engineering consideration.

## Standard Engine Tests

From the engine directory:

    go test -p 2 -count=1 ./...

## Termux Compatibility

Some Go dependency combinations may
produce a net.zoneCache linker error.

Temporary local workaround:

    go test -ldflags="-checklinkname=0" -p 2 ./...

This workaround must not become a
production security or build requirement.

## Documentation Requirements

Every significant change must identify:

- Modified source files.
- Affected protocol behavior.
- New or changed state.
- Security implications.
- Monetary implications.
- Migration requirements.
- Verification results.

## Commit Standards

Use descriptive checkpoint messages.

Do not commit private keys, credentials,
wallet recovery phrases or node secrets.

Do not remove failing tests merely
to obtain a passing build.

## Definition of Done

Code exists.
Required tests pass.
Documentation is current.
Known limitations are recorded.
CI passes.
