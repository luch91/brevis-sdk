#!/bin/bash

# Script to generate test files for all circuits
# This creates template test files that developers can customize with actual test data

set -e

# Color codes for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}Generating test files for all circuits...${NC}\n"

# Function to create a generic DEX swap test
create_dex_swap_test() {
    local dir=$1
    local package_name=$2
    local circuit_name=$3
    local pair_address=$4
    local chain_id=${5:-1}

    cat > "${dir}/circuit_test.go" << 'EOF'
package PACKAGE_NAME

import (
	"math/big"
	"testing"

	"github.com/brevis-network/brevis-sdk/examples/testutil"
	"github.com/brevis-network/brevis-sdk/sdk"
	"github.com/brevis-network/brevis-sdk/test"
	"github.com/ethereum/go-ethereum/common"
)

func TestCIRCUIT_NAMECircuit(t *testing.T) {
	testutil.LogTestInfo(t, "CIRCUIT_NAME")

	// TODO: Update with actual test data from Etherscan/BSCScan
	userAddress := common.HexToAddress("0x0000000000000000000000000000000000000000")
	minVolume := big.NewInt(1000000000000000000) // 1 token

	rpcURL := RPC_GETTER
	app := testutil.NewTestApp(t, CHAIN_ID, rpcURL)

	// TODO: Add actual swap transaction hashes
	// Find swaps at: https://etherscan.io/address/PAIR_ADDRESS#events
	t.Skip("TODO: Add actual test data - swap tx hashes, user address, etc.")

	circuit := &AppCircuit{}
	assignment := &AppCircuit{
		UserAddr:  sdk.ConstUint248(userAddress),
		MinVolume: sdk.ConstUint248(minVolume),
	}

	circuitInput, err := app.BuildCircuitInput(assignment)
	if err != nil {
		t.Fatalf("Failed to build circuit input: %v", err)
	}

	mode := testutil.GetTestMode()
	switch mode {
	case testutil.QuickTest:
		test.IsSolved(t, circuit, assignment, circuitInput)
	case testutil.FullTest:
		test.ProverSucceeded(t, circuit, assignment, circuitInput)
	case testutil.CompileOnly:
		outDir := testutil.GetOutputDir(t)
		srsDir := testutil.GetSRSDir(t)
		_, _, _, err := sdk.Compile(circuit, outDir, srsDir)
		if err != nil {
			t.Fatalf("Compilation failed: %v", err)
		}
	}
}
EOF

    # Replace placeholders
    sed -i "s/PACKAGE_NAME/${package_name}/g" "${dir}/circuit_test.go"
    sed -i "s/CIRCUIT_NAME/${circuit_name}/g" "${dir}/circuit_test.go"
    sed -i "s/PAIR_ADDRESS/${pair_address}/g" "${dir}/circuit_test.go"
    sed -i "s/CHAIN_ID/${chain_id}/g" "${dir}/circuit_test.go"

    if [ "$chain_id" = "56" ]; then
        sed -i "s/RPC_GETTER/testutil.GetBSCRPCURL(t)/g" "${dir}/circuit_test.go"
    else
        sed -i "s/RPC_GETTER/testutil.GetRPCURL(t)/g" "${dir}/circuit_test.go"
    fi

    echo -e "${GREEN}✓${NC} Created test for ${circuit_name}"
}

# DEX Volume Circuits (skip uniswap-v2, already done)

create_dex_swap_test \
    "dex-volume/uniswap-v2-bidirectional" \
    "uniswapv2bidirectional" \
    "uniswap-v2-bidirectional" \
    "0xB4e16d0168e52d35CaCD2c6185b44281Ec28C9Dc" \
    1

create_dex_swap_test \
    "dex-volume/sushiswap" \
    "sushiswap" \
    "sushiswap" \
    "0x397FF1542f962076d0BFE58eA045FfA2d347ACa0" \
    1

create_dex_swap_test \
    "dex-volume/sushiswap-bidirectional" \
    "sushiswapbidirectional" \
    "sushiswap-bidirectional" \
    "0x397FF1542f962076d0BFE58eA045FfA2d347ACa0" \
    1

create_dex_swap_test \
    "dex-volume/pancakeswap" \
    "pancakeswap" \
    "pancakeswap" \
    "0x16b9a82891338f9bA80E2D6970FddA79D1eb0daE" \
    56

create_dex_swap_test \
    "dex-volume/curve-stableswap" \
    "curvestableswap" \
    "curve-stableswap" \
    "0xbEbc44782C7dB0a1A60Cb6fe97d0b483032FF1C7" \
    1

create_dex_swap_test \
    "dex-volume/balancer-weighted" \
    "balancerweighted" \
    "balancer-weighted" \
    "0xBA12222222228d8Ba445958a75a0704d566BF2C8" \
    1

# LP Tracking Circuits

create_dex_swap_test \
    "dex-volume/uniswap-v2-lp" \
    "uniswapv2lp" \
    "uniswap-v2-lp" \
    "0xB4e16d0168e52d35CaCD2c6185b44281Ec28C9Dc" \
    1

create_dex_swap_test \
    "dex-volume/sushiswap-lp" \
    "sushiswaplp" \
    "sushiswap-lp" \
    "0x397FF1542f962076d0BFE58eA045FfA2d347ACa0" \
    1

create_dex_swap_test \
    "dex-volume/pancakeswap-lp" \
    "pancakeswaplp" \
    "pancakeswap-lp" \
    "0x16b9a82891338f9bA80E2D6970FddA79D1eb0daE" \
    56

# Advanced DEX Circuits

create_dex_swap_test \
    "dex-volume/uniswap-v3" \
    "uniswapv3" \
    "uniswap-v3" \
    "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8" \
    1

create_dex_swap_test \
    "dex-volume/uniswap-v2-twap" \
    "uniswapv2twap" \
    "uniswap-v2-twap" \
    "0xB4e16d0168e52d35CaCD2c6185b44281Ec28C9Dc" \
    1

create_dex_swap_test \
    "dex-volume/uniswap-v3-twap" \
    "uniswapv3twap" \
    "uniswap-v3-twap" \
    "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8" \
    1

# Lending Protocol Circuits

create_dex_swap_test \
    "defi-lending/aave" \
    "aave" \
    "aave-v3-deposits" \
    "0x87870Bca3F3fD6335C3F4ce8392D69350B4fA4E2" \
    1

create_dex_swap_test \
    "defi-lending/compound" \
    "compound" \
    "compound-v2-supply" \
    "0x5d3a536E4D6DbD6114cc1Ead35777bAB948E3643" \
    1

# Cross-chain circuits

create_dex_swap_test \
    "cross-chain/multi-chain-balance" \
    "multichainbalance" \
    "multi-chain-balance" \
    "0x0000000000000000000000000000000000000000" \
    1

create_dex_swap_test \
    "cross-chain/polygon-bridge" \
    "polygonbridge" \
    "polygon-bridge" \
    "0x0000000000000000000000000000000000000000" \
    1

create_dex_swap_test \
    "cross-chain/layerzero-message" \
    "layerzeromessage" \
    "layerzero-message" \
    "0x0000000000000000000000000000000000000000" \
    1

echo -e "\n${GREEN}✓ Test generation complete!${NC}"
echo -e "${YELLOW}NOTE: All generated tests are marked with t.Skip() and TODO comments${NC}"
echo -e "${YELLOW}You need to update them with actual test data from Etherscan/BSCScan${NC}"
