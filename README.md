# transaction-latency

Measures transaction inclusion latency against two RPC endpoints (e.g. Base + Flashblocks) and writes results to CSV.

## Requirements

- Docker
- A funded EOA private key for the target network

## Setup

1. Copy the env template and fill values:

```bash
cp .env.example .env
```

2. Create an output directory (CSV files are written to `./data`):

```bash
mkdir -p data
```

## Run

```bash
docker build -t transaction-latency .
docker run --rm -it -v "$(pwd)/data:/app/data" --env-file .env transaction-latency
```

## Outputs

- `data/flashblocks-<REGION>.csv`
- `data/base-<REGION>.csv` (if `RUN_STANDARD_TRANSACTION_SENDING` is not set to `false`)