package uniswapv2

import (
	"math/big"
	"testing"

	"github.com/brevis-network/brevis-sdk/examples/testutil"
	"github.com/brevis-network/brevis-sdk/sdk"
	"github.com/brevis-network/brevis-sdk/test"
	"github.com/ethereum/go-ethereum/common"
)

// TestUniswapV2VolumeCircuit tests the Uniswap V2 trading volume verification circuit
//
// This test verifies that the circuit correctly proves:
// 1. A user traded WETH on Uniswap V2
// 2. The total volume meets the minimum threshold
// 3. All Swap events are correctly validated
func TestUniswapV2VolumeCircuit(t *testing.T) {
	testutil.LogTestInfo(t, "uniswap-v2-volume")

	// Test configuration
	// You need to find actual Uniswap V2 swap transactions from Etherscan
	// Look for swaps on the USDC/WETH pair: 0xB4e16d0168e52d35CaCD2c6185b44281Ec28C9Dc

	userAddress := common.HexToAddress("0x1234567890123456789012345678901234567890") // Replace with actual trader
	minVolume := big.NewInt(1000000000000000000) // 1 WETH minimum

	// Example swap transaction hashes
	// Find these on Etherscan by:
	// 1. Go to https://etherscan.io/address/0xB4e16d0168e52d35CaCD2c6185b44281Ec28C9Dc#events
	// 2. Filter for Swap events where 'to' = your test user address
	swapTxHashes := []common.Hash{
		common.HexToHash("0xabc..."), // Replace with actual tx hash
		// Add more swap tx hashes to test volume aggregation
	}

	// Create test app
	rpcURL := testutil.GetRPCURL(t)
	app := testutil.NewTestApp(t, 1, rpcURL) // Chain ID 1 = Ethereum mainnet

	// Add receipt data for each swap
	for _, txHash := range swapTxHashes {
		// Uniswap V2 Swap event structure:
		// event Swap(address indexed sender, uint amount0In, uint amount1In, uint amount0Out, uint amount1Out, address indexed to)
		// topics[0] = event signature hash
		// topics[1] = sender (indexed)
		// topics[2] = to (indexed) <- this is the user receiving tokens
		// data: amount0In, amount1In, amount0Out, amount1Out (4 uint256 values)

		app.AddReceipt(sdk.ReceiptData{
			TxHash: txHash,
			Fields: []sdk.LogFieldData{
				{
					Contract: common.HexToAddress("0xB4e16d0168e52d35CaCD2c6185b44281Ec28C9Dc"), // USDC/WETH pair
					EventID:  EventIdSwap,
					LogPos:   0, // Adjust if swap is not the first log
					IsTopic:  false, // amount1Out is in data, not topics
					FieldIndex: 3, // data field 3 = amount1Out (WETH received)
					// Value will be fetched by SDK
				},
				{
					Contract: common.HexToAddress("0xB4e16d0168e52d35CaCD2c6185b44281Ec28C9Dc"),
					EventID:  EventIdSwap,
					LogPos:   0,
					IsTopic:  true, // 'to' is indexed
					FieldIndex: 2, // topics[2] = to address
					// Value will be fetched by SDK
				},
			},
		})
	}

	// Create circuit instance
	circuit := &AppCircuit{}

	// Create assignment
	assignment := &AppCircuit{
		UserAddr:  sdk.ConstUint248(userAddress),
		MinVolume: sdk.ConstUint248(minVolume),
	}

	// Build circuit input
	circuitInput, err := app.BuildCircuitInput(assignment)
	if err != nil {
		t.Fatalf("Failed to build circuit input: %v", err)
	}

	// Run tests based on test mode
	mode := testutil.GetTestMode()

	switch mode {
	case testutil.QuickTest:
		t.Log("Running quick validation...")
		test.IsSolved(t, circuit, assignment, circuitInput)
		t.Log("✓ Circuit logic is valid")

	case testutil.FullTest:
		t.Log("Running full proving/verifying cycle...")
		test.ProverSucceeded(t, circuit, assignment, circuitInput)
		t.Log("✓ Proof generated and verified successfully")

	case testutil.CompileOnly:
		t.Log("Compiling circuit...")
		outDir := testutil.GetOutputDir(t)
		srsDir := testutil.GetSRSDir(t)
		_, _, _, err := sdk.Compile(circuit, outDir, srsDir)
		if err != nil {
			t.Fatalf("Compilation failed: %v", err)
		}
		t.Log("✓ Circuit compiled successfully")
	}
}

// Example of how to find test data:
//
// 1. Go to Etherscan: https://etherscan.io/address/0xB4e16d0168e52d35CaCD2c6185b44281Ec28C9Dc#events
// 2. Filter for "Swap" events
// 3. Find swaps where the 'to' address matches your test user
// 4. Copy the transaction hash
// 5. Use that data to populate this test
//
// Run with:
//   export ETH_RPC_URL="https://eth-mainnet.g.alchemy.com/v2/YOUR_KEY"
//   go test -v
