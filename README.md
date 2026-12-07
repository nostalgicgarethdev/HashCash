<p align="center"><img src="brand/hashcash-logo.svg" width="96" alt="HashCash"></p>

# HashCash

Quantum-safe proof-of-work cash. HashCash is a small, readable Go blockchain that combines three ideas:

| From | Idea |
|---|---|
| **Bitcoin** | UTXO ledger, SHA-256 proof-of-work seal, 50 QCASH reward halving every 210,000 blocks |
| **Solana** | Slots and a **Proof-of-History** clock: a sequential SHA-256 chain (12,500 ticks per slot) that mixes in every transaction, so order is provable |
| **Post-quantum crypto** | Every spend is signed with **W-OTS** (Winternitz one-time signatures over SHA-256, w=16). No elliptic curves |

> **Experimental testnet. Not money.** The testnet unit (QCASH) has no value. The software is unaudited and there is no peer-to-peer network yet: every node runs its own chain.

Site: https://www.quantumcash.online

## Run a node

Requires Go 1.24 or newer.

```bash
git clone https://github.com/nostalgicgarethdev/HashCash
cd HashCash && go build -o qcash ./cmd/qcash

./qcash wallet new -w me.json
./qcash node -miner $(./qcash wallet address -w me.json)
```

In a second terminal:

```bash
curl localhost:8545/stats
./qcash wallet balance -w me.json
./qcash wallet new -w friend.json
./qcash wallet send $(./qcash wallet address -w friend.json) 5 -w me.json -memo gm
```

The node validates every block, PoH tick and signature itself. HTTP API: `GET /stats`, `GET /blocks?n=20`, `GET /utxos?addr=..`, `POST /tx`.

## One-time keys

A W-OTS key may sign once. Consensus enforces it: once an address has spent, it is burned and cannot be paid again. The wallet derives a fresh key for each change output from one seed. Mine to a fresh address after each restart.

## Tests

```bash
go test ./...
```

Covers forgery, mining and spending, double-spend rejection, tampered transactions, one-time key reuse, bad PoH, inflated coinbase, persistence replay and halving.

## Layout

`chain/` consensus, `wots/` signatures, `cmd/qcash/` node and wallet CLI, `site/` the static website, `brand/` logo files.

The Go module path is still `github.com/nostalgicgarethdev/quantumcash` for compatibility with existing deployments; build from a clone as shown above.

## Token

Official coin: `8Mnwk7JKhjqEGRTuWfkK2jGuLu5uhhsokQqJxEcupump`

[pump.fun](https://pump.fun/coin/8Mnwk7JKhjqEGRTuWfkK2jGuLu5uhhsokQqJxEcupump)

Licence: MIT
