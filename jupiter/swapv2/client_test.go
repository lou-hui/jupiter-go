package swapv2

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

//go:embed testdata/buildResponse.json
var buildResponseJSON []byte

//go:embed testdata/buildResponseDynamicSwap.json
var buildResponseDynamicSwapJSON []byte

func TestBuildResponse_Unmarshal(t *testing.T) {
	var response BuildResponse

	err := json.Unmarshal(buildResponseJSON, &response)
	require.NoError(t, err)

	require.NotNil(t, response.InputMint)
	require.Equal(t, "So11111111111111111111111111111111111111112", *response.InputMint)

	require.NotNil(t, response.OutputMint)
	require.Equal(t, "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v", *response.OutputMint)

	require.NotNil(t, response.InAmount)
	require.Equal(t, "1000000", *response.InAmount)

	require.NotNil(t, response.RoutePlan)
	require.Len(t, *response.RoutePlan, 1)

	require.NotNil(t, response.ComputeBudgetInstructions)
	require.Len(t, *response.ComputeBudgetInstructions, 1)

	require.NotNil(t, response.SetupInstructions)
	require.Len(t, *response.SetupInstructions, 1)

	require.NotNil(t, response.SwapInstruction)

	require.NotNil(t, response.CleanupInstruction)

	require.NotNil(t, response.OtherInstructions)
	require.Empty(t, *response.OtherInstructions)

	require.Nil(t, response.TipInstruction)

	require.NotNil(t, response.AddressesByLookupTableAddress)
	require.Len(t, *response.AddressesByLookupTableAddress, 1)

	require.NotNil(t, response.BlockhashWithMetadata)
	require.Equal(t, 299999999, *response.BlockhashWithMetadata.LastValidBlockHeight)
	require.NotNil(t, response.BlockhashWithMetadata.Blockhash)
	require.Len(t, *response.BlockhashWithMetadata.Blockhash, 32)
	require.NotNil(t, response.BlockhashWithMetadata.FetchedAt)

	require.NotNil(t, response.TransactionVersion)
	require.Equal(t, 0, *response.TransactionVersion)

	require.NotNil(t, response.ComputeUnitPrice)
	require.Equal(t, "100000", *response.ComputeUnitPrice)
}

func TestBuildResponse_Unmarshal_NoCandidateSwaps(t *testing.T) {
	var response BuildResponse
	require.NoError(t, json.Unmarshal(buildResponseJSON, &response))

	// A regular route has no Dynamic Swap step, so candidateSwaps is absent.
	require.NotNil(t, response.RoutePlan)
	for _, step := range *response.RoutePlan {
		require.Nil(t, step.CandidateSwaps)
	}
}

func TestBuildResponse_Unmarshal_DynamicSwap(t *testing.T) {
	var response BuildResponse
	require.NoError(t, json.Unmarshal(buildResponseDynamicSwapJSON, &response))

	require.NotNil(t, response.RoutePlan)
	require.Len(t, *response.RoutePlan, 1)

	step := (*response.RoutePlan)[0]
	require.Equal(t, "DynamicSwap11111111111111111111111111111112", step.SwapInfo.AmmKey)
	require.NotNil(t, step.SwapInfo.Label)
	require.Equal(t, "Dynamic Swap", *step.SwapInfo.Label)
	require.NotNil(t, step.Bps)
	require.InDelta(t, 10000, *step.Bps, 0)

	require.NotNil(t, step.CandidateSwaps)
	candidates := *step.CandidateSwaps
	require.Len(t, candidates, 2)

	require.NotNil(t, candidates[0].AmmKey)
	require.Equal(t, "8FnX3xo2yYw3EUE6w3nQA4GfXGS9wpK6oj3veJpbFzLo", *candidates[0].AmmKey)
	require.NotNil(t, candidates[0].Label)
	require.Equal(t, "BisonFi", *candidates[0].Label)
	require.NotNil(t, candidates[0].OutAmount)
	require.Equal(t, "57761379", *candidates[0].OutAmount)
	require.NotNil(t, candidates[0].Bps)
	require.InDelta(t, 10000, *candidates[0].Bps, 0)

	// bps 0 means the quote did not use this candidate; it must still be
	// present and distinguishable from a missing field.
	require.NotNil(t, candidates[1].Bps)
	require.InDelta(t, 0, *candidates[1].Bps, 0)
	require.NotNil(t, candidates[1].Label)
	require.Equal(t, "GoonFi V2", *candidates[1].Label)
}

func TestNewBuildGetRequest_DynamicSwapAndMaxBytes(t *testing.T) {
	base := BuildGetParams{
		InputMint:  "in",
		OutputMint: "out",
		Amount:     "1",
		Taker:      "taker",
	}

	t.Run("unset omits both params so the server default applies", func(t *testing.T) {
		req, err := NewBuildGetRequest("https://api.jup.ag/swap/v2", &base)
		require.NoError(t, err)
		require.Equal(t, http.MethodGet, req.Method)
		require.False(t, req.URL.Query().Has("dynamicSwap"))
		require.False(t, req.URL.Query().Has("maxBytes"))
	})

	t.Run("dynamicSwap=false is sent explicitly", func(t *testing.T) {
		params := base
		off := false
		params.DynamicSwap = &off

		req, err := NewBuildGetRequest("https://api.jup.ag/swap/v2", &params)
		require.NoError(t, err)
		require.Equal(t, "false", req.URL.Query().Get("dynamicSwap"))
	})

	t.Run("dynamicSwap=true and maxBytes are sent", func(t *testing.T) {
		params := base
		on := true
		maxBytes := 1000
		params.DynamicSwap = &on
		params.MaxBytes = &maxBytes

		req, err := NewBuildGetRequest("https://api.jup.ag/swap/v2", &params)
		require.NoError(t, err)
		require.Equal(t, "true", req.URL.Query().Get("dynamicSwap"))
		require.Equal(t, "1000", req.URL.Query().Get("maxBytes"))
	})
}
