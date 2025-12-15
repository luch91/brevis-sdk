package uniswapv2bidirectional

import (
	"math/big"
	"testing"

	"github.com/brevis-network/brevis-sdk/examples/testutil"
	"github.com/brevis-network/brevis-sdk/sdk"
	"github.com/brevis-network/brevis-sdk/test"
	"github.com/ethereum/go-ethereum/common"
)

func Testuniswap-v2-bidirectionalCircuit(t *testing.T) {
	testutil.LogTestInfo(t, "uniswap-v2-bidirectional")

	// TODO: Update with actual test data from Etherscan/BSCScan
	userAddress := common.HexToAddress("0x0000000000000000000000000000000000000000")
	minVolume := big.NewInt(1000000000000000000) // 1 token

	rpcURL := testutil.GetRPCURL(t)
	app := testutil.NewTestApp(t, 1, rpcURL)

	// TODO: Add actual swap transaction hashes
	// Find swaps at: https://etherscan.io/address/0xB4e16d0168e52d35CaCD2c6185b44281Ec28C9Dc#events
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
