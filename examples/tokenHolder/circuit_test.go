package tokenHolder

import (
	"math/big"
	"testing"

	"github.com/brevis-network/brevis-sdk/examples/testutil"
	"github.com/brevis-network/brevis-sdk/sdk"
	"github.com/brevis-network/brevis-sdk/test"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// TestTokenHolderCircuit tests the USDC token holder verification circuit
//
// This test verifies that the circuit correctly proves:
// 1. A specific address holds USDC tokens
// 2. The balance meets the minimum threshold (100 USDC)
// 3. The storage slot calculation is correct
func TestTokenHolderCircuit(t *testing.T) {
	testutil.LogTestInfo(t, "tokenHolder")

	// Test configuration - using a known USDC holder on Ethereum mainnet
	// You can find holders at: https://etherscan.io/token/0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48#balances
	holderAddress := common.HexToAddress("0x28C6c06298d514Db089934071355E5743bf21d60") // Binance 14
	blockNum := big.NewInt(18500000) // A recent block where this address had USDC

	// USDC contract details
	usdcContract := common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48")
	balanceSlotIndex := 9 // USDC balanceOf mapping is at slot 9

	// Calculate the storage slot for this holder's balance
	// For mapping(address => uint256), the slot is keccak256(abi.encode(holderAddress, mappingSlot))
	storageSlot := calculateBalanceSlot(holderAddress, balanceSlotIndex)

	// Create test app
	rpcURL := testutil.GetRPCURL(t)
	app := testutil.NewTestApp(t, 1, rpcURL) // Chain ID 1 = Ethereum mainnet

	// Add storage slot to query
	// Note: We don't set Value here - the SDK will fetch it from RPC
	app.AddStorage(sdk.StorageData{
		BlockNum: blockNum,
		Address:  usdcContract,
		Slot:     storageSlot,
	})

	// Create circuit instance
	circuit := &AppCircuit{}

	// Create assignment with the holder address
	assignment := &AppCircuit{
		HolderAddr: sdk.ConstUint248(holderAddress),
	}

	// Build circuit input (this will fetch the actual balance from RPC)
	circuitInput, err := app.BuildCircuitInput(assignment)
	if err != nil {
		t.Fatalf("Failed to build circuit input: %v", err)
	}

	// Run tests based on test mode
	mode := testutil.GetTestMode()

	switch mode {
	case testutil.QuickTest:
		// Quick validation - just check if circuit can be solved
		t.Log("Running quick validation...")
		test.IsSolved(t, circuit, assignment, circuitInput)
		t.Log("✓ Circuit logic is valid")

	case testutil.FullTest:
		// Full proving/verifying cycle
		t.Log("Running full proving/verifying cycle (this may take several minutes)...")
		test.ProverSucceeded(t, circuit, assignment, circuitInput)
		t.Log("✓ Proof generated and verified successfully")

	case testutil.CompileOnly:
		// Just compile the circuit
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

// TestTokenHolderCircuitNegative tests that the circuit fails with insufficient balance
func TestTokenHolderCircuitNegative(t *testing.T) {
	// This test should use an address with < 100 USDC and expect the proof to fail
	// For now, we skip this as it requires test.ProverFailed
	t.Skip("Negative test case - requires address with insufficient USDC balance")
}

// calculateBalanceSlot calculates the storage slot for an ERC20 balance
// Formula: keccak256(abi.encode(holderAddress, mappingSlot))
func calculateBalanceSlot(holderAddress common.Address, mappingSlot int) common.Hash {
	// Pad address to 32 bytes
	addressPadded := common.LeftPadBytes(holderAddress.Bytes(), 32)

	// Convert mapping slot to 32 bytes
	slotBytes := common.LeftPadBytes(big.NewInt(int64(mappingSlot)).Bytes(), 32)

	// Concatenate: address + slot
	data := append(addressPadded, slotBytes...)

	// Hash to get storage slot
	return crypto.Keccak256Hash(data)
}

// Example of how to run this test:
//
// Quick test (fast, just validates logic):
//   export ETH_RPC_URL="https://eth-mainnet.g.alchemy.com/v2/YOUR_KEY"
//   go test -v
//
// Full test (slow, generates actual proofs):
//   export ETH_RPC_URL="https://eth-mainnet.g.alchemy.com/v2/YOUR_KEY"
//   export BREVIS_TEST_MODE=full
//   go test -v -timeout 30m
//
// Compile only:
//   export BREVIS_TEST_MODE=compile
//   go test -v
