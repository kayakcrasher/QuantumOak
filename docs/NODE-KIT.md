# QuantumOak Node Kit

Experimental development software.
Do not use with real funds.

## Executables

- qoak-init: initialize or join a network.
- qoak-node: persistent monetary application.
- cometbft: QuantumOak's modified consensus engine.
- qoak-query: native balance and supply queries.

Windows executables have the .exe extension.

## Joining a network

Obtain the official genesis file, its trusted
SHA256 checksum and a bootstrap peer address
from the network organizers.

Initialize a fresh node directory:

    qoak-init -home ./oak -join genesis.json -checksum CHECKSUM -peers PEER

Start the monetary application:

    qoak-node -home ./oak

In a separate terminal start consensus:

    cometbft start --home ./oak

On Linux and macOS, prefix local executable
names with ./ when needed.

## Query the network

    qoak-query -supply

    qoak-query -address QOAK_ADDRESS

Values are expressed in atoms.
100,000,000 atoms equal one QOAK.

## Local RPC

http://127.0.0.1:26657/status

Keep RPC and ABCI listeners private.

## Node identity

Each operator generates their own node keys.
Never share private validator or node keys.

Joining a network does not automatically
grant validator status.

## Verification

Check SHA256SUMS.txt before running binaries.
Obtain checksums through a trusted channel.

QuantumOak is experimental and unaudited.


## GROVE bundles

Obtain grove.qoak from a trusted network organizer.

Enroll using:

    qoak-init -home ./oak -bundle grove.qoak

This creates independent local node keys.
It does not start the blockchain.

Bundle checksums detect inconsistent genesis data.
They do not authenticate the network organizer.
