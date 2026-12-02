package hotel

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rawSearchEnvelope keeps a two-decimal price token (4673988.50) that a float64
// cannot round-trip as the same text.
const rawSearchEnvelope = `{"jsonrpc":"2.0","id":null,"result":{"error_code":0,"error_msg":"","response":{"hotel_ids":[{"id":"2252","name":"Holiday Inn Atrium","rating":"4","external_code":{"dida":["6840"]},"prices":{"dida":{"last_cache":false,"meal_type":"Room Only","is_with_meal":false,"price":4673988.50,"prices":{"price_code":"5~4673988.0","price_total":4673988.50,"price_total_currency":232.08,"currency":"IDR","provider":"dida","provider_category":"wholesaler"},"currency":"IDR"}},"location":{"zipcode":"188061"}}],"city_ids":[]}}}`

const rawDetailsEnvelope = `{"jsonrpc":"2.0","id":null,"result":{"error_code":0,"error_msg":"","response":{"request":{"checkin_date":"2026-12-10","checkout_date":"2026-12-12","destination_id":"SG7355","hotel_id":"2252","adult":2,"child":0,"child_ages":[],"room":1,"nationality":"SG"},"prices":[{"price_code":"5~4673988.0","price_total":4673988.25,"price_total_currency":232.08,"currency":"IDR","provider":"dida","provider_category":"wholesaler"}],"hotel_code":{"id":"2252","name":"Holiday Inn Atrium","rating":"4"},"prices_group_name":{}}}}`

func TestSearch_PopulatesRawEnvelope(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(rawSearchEnvelope))
		require.NoError(t, err)
	}))
	defer server.Close()

	client := newEndpointTestClient(t, server)
	req := validSearchRequest()
	req.Signature = "sig-123"
	resp, providerErr := client.Search(context.Background(), req)

	require.Nil(t, providerErr)
	require.NotNil(t, resp)
	assert.Equal(t, rawSearchEnvelope, string(resp.Raw))

	// Typed decoding is unchanged by keeping the original body.
	require.Len(t, resp.Result.Response.HotelIDs, 1)
	hotel := resp.Result.Response.HotelIDs[0]
	assert.Equal(t, "2252", hotel.ID)
	assert.Equal(t, "4", hotel.Rating.String())
	assert.Equal(t, []string{"6840"}, hotel.ExternalCode["dida"])
	assert.Equal(t, "188061", hotel.Location.Zipcode.String())
	require.Contains(t, hotel.Prices, "dida")
	vendorPrice := hotel.Prices["dida"]
	assert.Equal(t, FlexibleNumber(4673988.5), vendorPrice.Price)
	assert.Equal(t, FlexibleNumber(4673988.5), vendorPrice.Prices.PriceTotal)
	assert.Equal(t, "wholesaler", vendorPrice.Prices.ProviderCategory)

	// The exact decimal token survives only in Raw, so callers can re-decode it
	// with json.Number instead of accepting the float64 rounding.
	var exact struct {
		Result struct {
			Response struct {
				HotelIDs []struct {
					Prices map[string]struct {
						Prices struct {
							PriceTotal json.Number `json:"price_total"`
						} `json:"prices"`
					} `json:"prices"`
				} `json:"hotel_ids"`
			} `json:"response"`
		} `json:"result"`
	}
	decoder := json.NewDecoder(bytes.NewReader(resp.Raw))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&exact))
	require.Len(t, exact.Result.Response.HotelIDs, 1)
	assert.Equal(t, "4673988.50", exact.Result.Response.HotelIDs[0].Prices["dida"].Prices.PriceTotal.String())
}

func TestGetDetails_PopulatesRawEnvelope(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(rawDetailsEnvelope))
		require.NoError(t, err)
	}))
	defer server.Close()

	client := newEndpointTestClient(t, server)
	req := validGetDetailsRequest()
	req.Signature = "sig-123"
	resp, providerErr := client.GetDetails(context.Background(), req)

	require.Nil(t, providerErr)
	require.NotNil(t, resp)
	assert.Equal(t, rawDetailsEnvelope, string(resp.Raw))

	// Typed decoding is unchanged by keeping the original body.
	data := resp.Result.Response
	assert.Equal(t, "2252", data.Request.HotelID)
	require.Len(t, data.Prices, 1)
	assert.Equal(t, "5~4673988.0", data.Prices[0].PriceCode)
	assert.Equal(t, FlexibleNumber(4673988.25), data.Prices[0].PriceTotal)
	assert.Equal(t, "wholesaler", data.Prices[0].ProviderCategory)
	assert.Equal(t, "Holiday Inn Atrium", data.HotelCode.Name)

	var exact struct {
		Result struct {
			Response struct {
				Prices []struct {
					PriceTotal         json.Number `json:"price_total"`
					PriceTotalCurrency json.Number `json:"price_total_currency"`
				} `json:"prices"`
			} `json:"response"`
		} `json:"result"`
	}
	decoder := json.NewDecoder(bytes.NewReader(resp.Raw))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&exact))
	require.Len(t, exact.Result.Response.Prices, 1)
	assert.Equal(t, "4673988.25", exact.Result.Response.Prices[0].PriceTotal.String())
	assert.Equal(t, "232.08", exact.Result.Response.Prices[0].PriceTotalCurrency.String())
}

func TestDecodeResponseWithRaw_ErrorLeavesRawUnset(t *testing.T) {
	cases := []struct {
		name string
		body string
		code ErrorCode
	}{
		{
			name: "provider error envelope",
			body: `{"jsonrpc":"2.0","id":null,"result":{"error_code":4023,"error_msg":"Reservation not found","response":{}}}`,
			code: ReservationNotFound,
		},
		{
			name: "invalid payload",
			body: `{"jsonrpc":"2.0","id":null,"result":{"error_code":0,"error_msg":"","response":{"hotel_ids":"not-a-list"}}}`,
			code: ErrorInternal,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var destination SearchResponse
			var raw json.RawMessage
			resp := &http.Response{Body: io.NopCloser(strings.NewReader(tc.body))}

			providerErr := decodeResponseWithRaw(resp, &destination, &raw)

			require.NotNil(t, providerErr)
			assert.Equal(t, tc.code, providerErr.Code)
			assert.Empty(t, raw)
		})
	}
}

// The client returns a nil response for a non-200 call, so no raw payload is
// exposed even though the HTTP body did not reach the decoder.
func TestSearch_NonOKResponseHasNoRawPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer server.Close()

	client := newEndpointTestClient(t, server)
	req := validSearchRequest()
	req.Signature = "sig-123"
	resp, providerErr := client.Search(context.Background(), req)

	require.Nil(t, resp)
	require.NotNil(t, providerErr)
	assert.Equal(t, ErrorInternal, providerErr.Code)
	assert.Contains(t, providerErr.Message, "HTTP status 500")
}
