# Brevis SDK Circuit Testing Guide

Complete guide to testing your Brevis ZK circuits locally without gateway access.

---

## Table of Contents

1. [Quick Start](#quick-start)
2. [Test Modes](#test-modes)
3. [Environment Setup](#environment-setup)
4. [Running Tests](#running-tests)
5. [Adding Test Data](#adding-test-data)
6. [Troubleshooting](#troubleshooting)
7. [Performance Tips](#performance-tips)

---

## Quick Start

### Prerequisites

```bash
# Install Go 1.22+
go version

# Get RPC endpoints (required for testing)
export ETH_RPC_URL="https://eth-mainnet.g.alchemy.com/v2/YOUR_KEY"
export BSC_RPC_URL="https://bsc-dataseed.binance.org"  # For PancakeSwap circuits
```

### Run Your First Test

```bash
cd examples/tokenHolder

# Quick test (fast)
go test -v

# Full test with proving (slow)
export BREVIS_TEST_MODE=full
go test -v -timeout 30m
```

---

## Test Modes

The SDK provides three testing modes to suit different development stages:

### 1. Quick Mode (Default) ⚡

**What it does:**
- Validates circuit logic without generating proofs
- Uses `test.IsSolved()` internally
- Fast iteration for development

**When to use:**
- During active development
- Debugging circuit logic
- Rapid iteration

**Performance:**
- ⏱️ **~1-5 seconds** per circuit

**Example:**
```bash
export BREVIS_TEST_MODE=quick
go test -v
```

---

### 2. Full Mode 🔬

**What it does:**
- Complete proving/verifying cycle
- Uses `test.ProverSucceeded()` internally
- Generates actual ZK proofs locally

**When to use:**
- Before committing code
- Final validation before deployment
- Performance benchmarking

**Performance:**
- ⏱️ **5-30 minutes** per circuit (depending on size)

**Example:**
```bash
export BREVIS_TEST_MODE=full
go test -v -timeout 30m
```

---

### 3. Compile Mode 🔧

**What it does:**
- Only compiles the circuit
- Validates syntax and structure
- Downloads required SRS files

**When to use:**
- First-time setup
- Checking if circuits compile
- CI/CD pipelines

**Performance:**
- ⏱️ **~10-30 seconds** per circuit

**Example:**
```bash
export BREVIS_TEST_MODE=compile
go test -v
```

---

## Environment Setup

### Required Environment Variables

```bash
# Ethereum mainnet RPC (required for most circuits)
export ETH_RPC_URL="https://eth-mainnet.g.alchemy.com/v2/YOUR_API_KEY"

# Binance Smart Chain RPC (for PancakeSwap circuits)
export BSC_RPC_URL="https://bsc-dataseed.binance.org"

# Polygon RPC (for cross-chain circuits)
export POLYGON_RPC_URL="https://polygon-rpc.com"
```

### Optional Configuration

```bash
# Test mode (quick/full/compile)
export BREVIS_TEST_MODE=quick

# Output directory for compiled circuits
export BREVIS_OUTPUT_DIR=./build

# SRS files directory
export BREVIS_SRS_DIR=$HOME/.brevis/srs
```

### Getting RPC Endpoints

**Free Options:**
- [Alchemy](https://www.alchemy.com/) - 300M compute units/month free
- [Infura](https://infura.io/) - 100k requests/day free
- [QuickNode](https://www.quicknode.com/) - Free tier available

**Public Endpoints (rate limited):**
```bash
# Ethereum
export ETH_RPC_URL="https://ethereum.publicnode.com"

# BSC
export BSC_RPC_URL="https://bsc-dataseed.binance.org"

# Polygon
export POLYGON_RPC_URL="https://polygon-rpc.com"
```

---

## Running Tests

### Run All Tests

```bash
cd examples
./run_tests.sh
```

### Run Specific Circuit

```bash
cd examples/tokenHolder
go test -v
```

### Run All DEX Circuits

```bash
cd examples
./run_tests.sh dex-volume
```

### Run Tests in Parallel

```bash
./run_tests.sh --parallel 4
```

### Test with Different Modes

```bash
# Quick mode (default)
./run_tests.sh --mode quick

# Full mode with proving
./run_tests.sh --mode full

# Compile only
./run_tests.sh --mode compile
```

---

## Adding Test Data

Most generated tests have placeholder data marked with `TODO`. Here's how to find real test data:

### For Token Balance Tests (tokenHolder)

1. Find a USDC holder at: https://etherscan.io/token/0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48#balances
2. Copy their address
3. Find a recent block number
4. Update the test:

```go
holderAddress := common.HexToAddress("0x28C6c06298d514Db089934071355E5743bf21d60")
blockNum := big.NewInt(18500000)
```

---

### For NFT Ownership Tests (nftOwnership)

1. Go to an NFT contract on Etherscan (e.g., CryptoPunks)
2. Click "Events" tab
3. Find a Transfer event
4. Copy: txHash, tokenId, to address
5. Update the test:

```go
nftContract := common.HexToAddress("0x...")
ownerAddress := common.HexToAddress("0x...")
tokenID := big.NewInt(123)
txHash := common.HexToHash("0x...")
```

---

### For DEX Swap Tests (Uniswap, SushiSwap, etc.)

1. Go to the pair contract on Etherscan
   - Uniswap V2 USDC/WETH: https://etherscan.io/address/0xB4e16d0168e52d35CaCD2c6185b44281Ec28C9Dc#events
2. Filter for "Swap" events
3. Find swaps where `to` = your test user address
4. Copy transaction hashes
5. Update the test:

```go
userAddress := common.HexToAddress("0x...")
swapTxHashes := []common.Hash{
    common.HexToHash("0x..."),
    common.HexToHash("0x..."),
}
```

---

### For Lending Protocol Tests (Aave, Compound)

**Aave V3:**
1. Go to: https://etherscan.io/address/0x87870Bca3F3fD6335C3F4ce8392D69350B4fA4E2#events
2. Filter for "Supply" events
3. Copy transaction hash and user address

**Compound V2:**
1. Go to cUSDC contract: https://etherscan.io/address/0x39aa39c021dfbae8fac545936693ac917d5e7563#events
2. Filter for "Mint" events (these are supply events)
3. Copy transaction hash

---

## Troubleshooting

### Test Skipped: RPC URL Not Set

**Error:**
```
ETH_RPC_URL not set. Set it to run integration tests
```

**Solution:**
```bash
export ETH_RPC_URL="https://eth-mainnet.g.alchemy.com/v2/YOUR_KEY"
```

---

### RPC Rate Limit Exceeded

**Error:**
```
429 Too Many Requests
```

**Solutions:**
1. Use a paid RPC endpoint
2. Reduce test frequency
3. Use local Ethereum node
4. Switch to different public endpoint

---

### SRS Download Fails

**Error:**
```
Failed to download SRS file
```

**Solutions:**
1. Check internet connection
2. Ensure sufficient disk space (~1GB per SRS file)
3. Manually create SRS directory:
   ```bash
   mkdir -p $HOME/.brevis/srs
   ```

---

### Circuit Compilation Timeout

**Error:**
```
Test timeout after 30m
```

**Solutions:**
1. Increase timeout:
   ```bash
   go test -v -timeout 60m
   ```
2. Use compile mode first:
   ```bash
   export BREVIS_TEST_MODE=compile
   go test -v
   ```
3. Check system resources (RAM, CPU)

---

### Test Data Not Found on RPC

**Error:**
```
Failed to build circuit input: receipt not found
```

**Solutions:**
1. Verify transaction hash is correct
2. Ensure RPC endpoint supports archive data
3. Use a more recent block/transaction
4. Check if you're on the correct chain (mainnet vs testnet)

---

## Performance Tips

### 1. Use Quick Mode for Development

```bash
# Fast iteration
export BREVIS_TEST_MODE=quick
go test -v
```

### 2. Pre-compile Circuits

```bash
# Compile once
export BREVIS_TEST_MODE=compile
go test -v

# Then run quick tests (reuses compiled circuit)
export BREVIS_TEST_MODE=quick
go test -v
```

### 3. Run Tests in Parallel

```bash
# Test multiple circuits at once
cd examples
./run_tests.sh --parallel 4
```

### 4. Use Local Ethereum Node

```bash
# Much faster than remote RPC
export ETH_RPC_URL="http://localhost:8545"
```

### 5. Cache Test Data

The SDK automatically caches:
- Receipt data
- Storage slot values
- Transaction data

Cache location: `$HOME/.brevis/cache`

To clear cache:
```bash
rm -rf $HOME/.brevis/cache
```

---

## Test Statistics

Expected performance on a modern machine (16GB RAM, 8 cores):

| Circuit Type | Quick Mode | Full Mode | Compile Only |
|--------------|-----------|-----------|--------------|
| Simple (tokenHolder) | ~2s | ~5min | ~15s |
| Medium (uniswap-v2) | ~3s | ~10min | ~20s |
| Complex (uniswap-v3) | ~5s | ~20min | ~30s |

**Disk Space Requirements:**
- Compiled circuits: ~50MB each
- SRS files: ~500MB - 2GB (downloaded once)
- Test cache: ~10MB per circuit

---

## CI/CD Integration

### GitHub Actions Example

```yaml
name: Test Circuits

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.22'

      - name: Run Quick Tests
        env:
          ETH_RPC_URL: ${{ secrets.ETH_RPC_URL }}
          BREVIS_TEST_MODE: quick
        run: |
          cd examples
          ./run_tests.sh

      - name: Run Full Tests (on main branch only)
        if: github.ref == 'refs/heads/main'
        env:
          ETH_RPC_URL: ${{ secrets.ETH_RPC_URL }}
          BREVIS_TEST_MODE: full
        run: |
          cd examples
          ./run_tests.sh --timeout 60m
```

---

## Next Steps

1. ✅ Run tests in quick mode to validate logic
2. ✅ Update tests with real blockchain data
3. ✅ Run full tests to generate actual proofs
4. ✅ Commit working tests to repository
5. ⏭️ Deploy to testnet (when ready)
6. ⏭️ Submit proofs to Brevis gateway (for production)

---

## Resources

- **Brevis SDK Docs:** https://docs.brevis.network
- **Discord:** https://discord.com/invite/brevis
- **GitHub:** https://github.com/brevis-network/brevis-sdk
- **Find Test Data:** https://etherscan.io

---

## FAQ

**Q: Do I need gateway access to test circuits?**
A: No! Local testing with `test.IsSolved()` and `test.ProverSucceeded()` works completely offline.

**Q: When do I need the gateway?**
A: Only for submitting proofs to the Brevis network for production on-chain verification.

**Q: How long does full testing take?**
A: 5-30 minutes per circuit. Use quick mode (1-5 seconds) for development.

**Q: Can I test without real blockchain data?**
A: No, circuits need actual on-chain data to validate. Use Etherscan to find test data.

**Q: Why are some tests marked t.Skip()?**
A: Generated tests need real transaction data. Remove `t.Skip()` after adding actual data.

**Q: How much disk space do I need?**
A: ~5GB total: compiled circuits (~1GB), SRS files (~2GB), cache (~500MB), Go modules (~1GB).
