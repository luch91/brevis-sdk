package nftOwnership

import (
	"math/big"
	"testing"

	"github.com/brevis-network/brevis-sdk/examples/testutil"
	"github.com/brevis-network/brevis-sdk/sdk"
	"github.com/brevis-network/brevis-sdk/test"
	"github.com/ethereum/go-ethereum/common"
)

// TestNFTOwnershipCircuit tests the NFT ownership verification circuit
//
// This test verifies that the circuit correctly proves:
// 1. A specific address received an NFT (via Transfer event)
// 2. The transfer is for the correct token ID
// 3. The event is from the correct NFT contract
func TestNFTOwnershipCircuit(t *testing.T) {
	testutil.LogTestInfo(t, "nftOwnership")

	// Test configuration - using a known NFT transfer
	// Example: CryptoPunks or BAYC transfer
	// You can find transfers at: https://etherscan.io/token/[NFT_CONTRACT]

	// For this example, we'll use a CryptoKitties transfer (one of the oldest ERC721s)
	// You should replace this with actual transaction data from Etherscan
	nftContract := common.HexToAddress("0x06012c8cf97BEaD5deAe237070F9587f8E7A266d") // CryptoKitties
	ownerAddress := common.HexToAddress("0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb") // Example owner
	tokenID := big.NewInt(1) // Example token ID
	txHash := common.HexToHash("0x3a5b2c751a0e7eab1cf95e8ee9bd2e9d4c79fd67e36c05e46fa8d80e1e5d7e1a") // Example tx hash

	// Create test app
	rpcURL := testutil.GetRPCURL(t)
	app := testutil.NewTestApp(t, 1, rpcURL) // Chain ID 1 = Ethereum mainnet

	// Add receipt data for the NFT transfer event
	// ERC721 Transfer event signature: Transfer(address indexed from, address indexed to, uint256 indexed tokenId)
	// topics[0] = event signature hash
	// topics[1] = from address
	// topics[2] = to address (the owner)
	// topics[3] = tokenId
	app.AddReceipt(sdk.ReceiptData{
		TxHash: txHash,
		Fields: []sdk.LogFieldData{
			{
				Contract: nftContract,
				LogPos:   0, // First log in the receipt (adjust if needed)
				IsTopic:  true,
				FieldIndex: 2, // topics[2] = to address
				// Value will be fetched by SDK from RPC
			},
			{
				Contract: nftContract,
				LogPos:   0, // Same log
				IsTopic:  true,
				FieldIndex: 3, // topics[3] = tokenId
				// Value will be fetched by SDK from RPC
			},
		},
	})

	// Create circuit instance
	circuit := &AppCircuit{}

	// Create assignment with the NFT details
	assignment := &AppCircuit{
		NFTContractAddr: sdk.ConstUint248(nftContract),
		OwnerAddr:       sdk.ConstUint248(ownerAddress),
		TokenID:         sdk.ConstUint248(tokenID),
	}

	// Build circuit input (this will fetch the actual event data from RPC)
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

// TestNFTOwnershipCircuitNegative tests that the circuit fails with wrong owner
func TestNFTOwnershipCircuitNegative(t *testing.T) {
	// This test should use a transfer where the owner doesn't match
	// For now, we skip this as it requires test.ProverFailed
	t.Skip("Negative test case - requires NFT transfer with different owner")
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
//
// NOTE: You need to update the test data (txHash, tokenID, ownerAddress) with actual
// NFT transfer data from Etherscan before running this test.
