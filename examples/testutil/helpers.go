package testutil

import (
	"fmt"
	"os"
	"testing"

	"github.com/brevis-network/brevis-sdk/sdk"
)

// GetRPCURL returns the RPC URL from environment variable or fails the test
// Usage: export ETH_RPC_URL="https://eth-mainnet.g.alchemy.com/v2/YOUR_KEY"
func GetRPCURL(t *testing.T) string {
	rpcURL := os.Getenv("ETH_RPC_URL")
	if rpcURL == "" {
		t.Skip("ETH_RPC_URL not set. Set it to run integration tests:\nexport ETH_RPC_URL=\"https://eth-mainnet.g.alchemy.com/v2/YOUR_KEY\"")
	}
	return rpcURL
}

// GetBSCRPCURL returns the BSC RPC URL from environment variable or fails the test
func GetBSCRPCURL(t *testing.T) string {
	rpcURL := os.Getenv("BSC_RPC_URL")
	if rpcURL == "" {
		t.Skip("BSC_RPC_URL not set. Set it to run BSC integration tests:\nexport BSC_RPC_URL=\"https://bsc-dataseed.binance.org\"")
	}
	return rpcURL
}

// GetPolygonRPCURL returns the Polygon RPC URL from environment variable or fails the test
func GetPolygonRPCURL(t *testing.T) string {
	rpcURL := os.Getenv("POLYGON_RPC_URL")
	if rpcURL == "" {
		t.Skip("POLYGON_RPC_URL not set. Set it to run Polygon integration tests:\nexport POLYGON_RPC_URL=\"https://polygon-rpc.com\"")
	}
	return rpcURL
}

// GetOutputDir returns a temporary directory for circuit compilation outputs
func GetOutputDir(t *testing.T) string {
	dir := os.Getenv("BREVIS_OUTPUT_DIR")
	if dir == "" {
		dir = "./build"
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("Failed to create output directory: %v", err)
	}

	return dir
}

// GetSRSDir returns the directory for SRS files
func GetSRSDir(t *testing.T) string {
	dir := os.Getenv("BREVIS_SRS_DIR")
	if dir == "" {
		dir := os.Getenv("HOME")
		if dir == "" {
			dir = "/tmp"
		}
		dir = dir + "/.brevis/srs"
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("Failed to create SRS directory: %v", err)
	}

	return dir
}

// TestMode determines which level of testing to run
type TestMode string

const (
	// QuickTest only validates circuit logic without proving (fast)
	QuickTest TestMode = "quick"
	// FullTest runs complete proving/verifying cycle (slow but thorough)
	FullTest TestMode = "full"
	// CompileOnly just compiles the circuit without testing
	CompileOnly TestMode = "compile"
)

// GetTestMode returns the test mode from environment variable
// Default is QuickTest. Set BREVIS_TEST_MODE=full for complete testing
func GetTestMode() TestMode {
	mode := os.Getenv("BREVIS_TEST_MODE")
	switch mode {
	case "full":
		return FullTest
	case "compile":
		return CompileOnly
	case "quick", "":
		return QuickTest
	default:
		fmt.Printf("Unknown BREVIS_TEST_MODE=%s, using 'quick'\n", mode)
		return QuickTest
	}
}

// NewTestApp creates a BrevisApp configured for testing
func NewTestApp(t *testing.T, chainID uint64, rpcURL string) *sdk.BrevisApp {
	outputDir := GetOutputDir(t)
	app, err := sdk.NewBrevisApp(chainID, rpcURL, outputDir)
	if err != nil {
		t.Fatalf("Failed to create BrevisApp: %v", err)
	}
	return app
}

// LogTestInfo logs test configuration information
func LogTestInfo(t *testing.T, circuitName string) {
	mode := GetTestMode()
	t.Logf("Testing circuit: %s", circuitName)
	t.Logf("Test mode: %s", mode)
	t.Logf("Output dir: %s", GetOutputDir(t))

	switch mode {
	case QuickTest:
		t.Log("Running in QUICK mode - validates circuit logic without proving")
	case FullTest:
		t.Log("Running in FULL mode - complete proving/verifying cycle (this may take several minutes)")
	case CompileOnly:
		t.Log("Running in COMPILE mode - only compiling circuit")
	}
}
