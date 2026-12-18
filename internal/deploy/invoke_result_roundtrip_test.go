package deploy_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/soroworks/soroforge/internal/deploy"
	"github.com/soroworks/soroforge/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInvokeResultJSONRoundTrip(t *testing.T) {
	original := deploy.InvokeResult{
		Alias:       "counter",
		Network:     "testnet",
		ContractID:  "CCMSQAPY4AIPCZ65CLOM4VELIQZR73C7VS6RZQSRILB2EJZ644YHAEGC",
		Function:    "increment",
		Args:        []string{"by=1"},
		Deployer:    "GAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAWHF",
		TxHash:      "abc123",
		Ledger:      42,
		DryRun:      true,
		EnvelopeXDR: "AAAA",
		Deployment: &store.Deployment{
			ID:             7,
			Alias:          "counter",
			Network:        "testnet",
			ContractID:     "CCMSQAPY4AIPCZ65CLOM4VELIQZR73C7VS6RZQSRILB2EJZ644YHAEGC",
			WasmHash:       "wasm-hash",
			Action:         store.ActionInvoke,
			DeployerPubkey: "GAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAWHF",
			Actor:          "ci",
			FnName:         "increment",
			FnArgs:         "by=1",
			CreatedAt:      time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC),
		},
	}

	data, err := json.Marshal(original)
	require.NoError(t, err)

	var got deploy.InvokeResult
	require.NoError(t, json.Unmarshal(data, &got))
	assert.Equal(t, original, got)
}
