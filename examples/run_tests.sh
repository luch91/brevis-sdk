#!/bin/bash

# Comprehensive test runner for all Brevis SDK circuit examples
# This script runs tests in various modes: quick, full, or compile-only

set -e

# Color codes
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
TEST_MODE="${BREVIS_TEST_MODE:-quick}"
TIMEOUT="${TEST_TIMEOUT:-30m}"
PARALLEL="${PARALLEL:-1}"

# Usage information
show_usage() {
    cat << EOF
${BLUE}Brevis SDK Circuit Test Runner${NC}

${GREEN}Usage:${NC}
  $0 [options] [circuit_path]

${GREEN}Options:${NC}
  -m, --mode MODE       Test mode: quick, full, or compile (default: quick)
  -p, --parallel N      Run N tests in parallel (default: 1)
  -t, --timeout DURATION Test timeout (default: 30m)
  -h, --help            Show this help message

${GREEN}Test Modes:${NC}
  quick    - Fast validation without proving (recommended for development)
  full     - Complete proving/verifying cycle (slow, for final validation)
  compile  - Only compile circuits (fastest, just checks syntax)

${GREEN}Examples:${NC}
  # Run all tests in quick mode
  $0

  # Run full proving tests
  $0 --mode full

  # Test only tokenHolder circuit
  $0 tokenHolder

  # Run all DEX tests in parallel
  $0 --parallel 4 dex-volume

  # Compile all circuits
  $0 --mode compile

${GREEN}Environment Variables:${NC}
  ETH_RPC_URL          Ethereum RPC endpoint (required)
  BSC_RPC_URL          Binance Smart Chain RPC (for BSC circuits)
  POLYGON_RPC_URL      Polygon RPC (for cross-chain circuits)
  BREVIS_TEST_MODE     Test mode (quick/full/compile)
  BREVIS_OUTPUT_DIR    Output directory for compiled circuits
  BREVIS_SRS_DIR       Directory for SRS files

EOF
}

# Parse arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -m|--mode)
            TEST_MODE="$2"
            shift 2
            ;;
        -p|--parallel)
            PARALLEL="$2"
            shift 2
            ;;
        -t|--timeout)
            TIMEOUT="$2"
            shift 2
            ;;
        -h|--help)
            show_usage
            exit 0
            ;;
        *)
            CIRCUIT_PATH="$1"
            shift
            ;;
    esac
done

# Validate test mode
if [[ ! "$TEST_MODE" =~ ^(quick|full|compile)$ ]]; then
    echo -e "${RED}Error: Invalid test mode '$TEST_MODE'${NC}"
    echo "Valid modes: quick, full, compile"
    exit 1
fi

# Export test mode for Go tests
export BREVIS_TEST_MODE="$TEST_MODE"

echo -e "${BLUE}╔════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║  Brevis SDK Circuit Test Runner       ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════╝${NC}"
echo ""
echo -e "${GREEN}Configuration:${NC}"
echo -e "  Mode:     ${YELLOW}$TEST_MODE${NC}"
echo -e "  Timeout:  ${YELLOW}$TIMEOUT${NC}"
echo -e "  Parallel: ${YELLOW}$PARALLEL${NC}"
echo ""

# Check for RPC URL
if [ -z "$ETH_RPC_URL" ]; then
    echo -e "${YELLOW}Warning: ETH_RPC_URL not set${NC}"
    echo "Some tests will be skipped. Set it with:"
    echo "  export ETH_RPC_URL='https://eth-mainnet.g.alchemy.com/v2/YOUR_KEY'"
    echo ""
fi

# Determine which circuits to test
if [ -z "$CIRCUIT_PATH" ]; then
    # Test all circuits
    CIRCUITS=(
        "tokenHolder"
        "nftOwnership"
        "dex-volume/uniswap-v2"
        "dex-volume/uniswap-v2-bidirectional"
        "dex-volume/sushiswap"
        "dex-volume/sushiswap-bidirectional"
        "dex-volume/pancakeswap"
        "dex-volume/curve-stableswap"
        "dex-volume/balancer-weighted"
        "dex-volume/uniswap-v2-lp"
        "dex-volume/sushiswap-lp"
        "dex-volume/pancakeswap-lp"
        "dex-volume/uniswap-v3"
        "dex-volume/uniswap-v2-twap"
        "dex-volume/uniswap-v3-twap"
        "defi-lending/aave"
        "defi-lending/compound"
        "cross-chain/multi-chain-balance"
        "cross-chain/polygon-bridge"
        "cross-chain/layerzero-message"
    )
else
    # Test specific circuit or directory
    if [ -d "$CIRCUIT_PATH" ]; then
        CIRCUITS=("$CIRCUIT_PATH")
    else
        echo -e "${RED}Error: Circuit path not found: $CIRCUIT_PATH${NC}"
        exit 1
    fi
fi

# Statistics
TOTAL=0
PASSED=0
FAILED=0
SKIPPED=0

# Test each circuit
for circuit in "${CIRCUITS[@]}"; do
    if [ ! -d "$circuit" ]; then
        echo -e "${YELLOW}⊘ Skipping $circuit (not found)${NC}"
        continue
    fi

    TOTAL=$((TOTAL + 1))
    echo -e "\n${BLUE}Testing:${NC} $circuit"
    echo -e "${BLUE}────────────────────────────────────${NC}"

    # Run the test
    if cd "$circuit" && go test -v -timeout "$TIMEOUT" 2>&1 | tee test_output.log; then
        if grep -q "SKIP" test_output.log; then
            echo -e "${YELLOW}⊘ SKIPPED${NC}"
            SKIPPED=$((SKIPPED + 1))
        else
            echo -e "${GREEN}✓ PASSED${NC}"
            PASSED=$((PASSED + 1))
        fi
        rm -f test_output.log
    else
        echo -e "${RED}✗ FAILED${NC}"
        FAILED=$((FAILED + 1))
        rm -f test_output.log
    fi

    cd - > /dev/null
done

# Print summary
echo -e "\n${BLUE}╔════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║  Test Summary                          ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════╝${NC}"
echo -e "Total:   ${TOTAL}"
echo -e "${GREEN}Passed:  ${PASSED}${NC}"
echo -e "${RED}Failed:  ${FAILED}${NC}"
echo -e "${YELLOW}Skipped: ${SKIPPED}${NC}"
echo ""

# Exit with error if any tests failed
if [ $FAILED -gt 0 ]; then
    echo -e "${RED}Some tests failed. See logs above for details.${NC}"
    exit 1
else
    echo -e "${GREEN}All tests completed successfully!${NC}"
    exit 0
fi
