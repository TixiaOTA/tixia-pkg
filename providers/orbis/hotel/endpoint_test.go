package hotel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	httpclient "github.com/TixiaOTA/tixia-pkg/http/client"
	"github.com/TixiaOTA/tixia-pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newEndpointTestClient(t *testing.T, server *httptest.Server) Client {
	t.Helper()

	log := logger.New(logger.Config{Level: "error", JSONOutput: false})
	client, err := New(Config{
		BaseURL: server.URL,
		Credentials: Credentials{
			User:     "user",
			Password: "password",
			APIKey:   "api-key",
		},
		RetryConfig: &httpclient.RetryConfig{
			MaxRetries:        3,
			InitialBackoff:    time.Millisecond,
			MaxBackoff:        time.Millisecond,
			BackoffMultiplier: 1,
		},
	}, log)
	require.NoError(t, err)
	return client
}

func writeEnvelope(t *testing.T, w http.ResponseWriter, response string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	_, err := w.Write([]byte(`{"jsonrpc":"2.0","id":null,"result":{"error_code":0,"error_msg":"","response":` + response + `}}`))
	require.NoError(t, err)
}

func TestSignIn(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/session", r.URL.Path)
		assert.Equal(t, string(ActionSignIn), r.Header.Get("Action"))
		assert.Empty(t, r.Header.Get("Signature"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "application/json", r.Header.Get("Accept"))

		var body Credentials
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "user", body.User)
		assert.Equal(t, "password", body.Password)
		assert.Equal(t, "api-key", body.APIKey)

		writeEnvelope(t, w, `{"signature":"sig-123"}`)
	}))
	defer server.Close()

	client := newEndpointTestClient(t, server)
	resp, providerErr := client.SignIn(context.Background())

	require.Nil(t, providerErr)
	require.NotNil(t, resp)
	assert.Equal(t, ErrorSuccess, resp.Result.ErrorCode)
	assert.Equal(t, "sig-123", resp.Result.Response.Signature)
}

func TestSearch_RequestFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/booking/hotel", r.URL.Path)
		assert.Equal(t, string(ActionSearch), r.Header.Get("Action"))
		assert.Equal(t, "sig-123", r.Header.Get("Signature"))

		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))

		assert.NotContains(t, body, "signature")
		assert.Equal(t, "2026-12-10", body["checkin_date"])
		assert.Equal(t, "2026-12-12", body["checkout_date"])
		assert.Equal(t, "SG7355", body["destination_id"])
		assert.Equal(t, float64(2), body["adult"])
		assert.Equal(t, float64(0), body["child"])
		assert.Equal(t, []any{}, body["child_ages"])
		assert.Equal(t, float64(1), body["room"])
		assert.Equal(t, "SG", body["nationality"])
		assert.NotContains(t, body, "search_name")

		writeEnvelope(t, w, `{"hotel_ids":[],"city_ids":[]}`)
	}))
	defer server.Close()

	client := newEndpointTestClient(t, server)
	req := validSearchRequest()
	req.Signature = "sig-123"
	resp, providerErr := client.Search(context.Background(), req)

	require.Nil(t, providerErr)
	require.NotNil(t, resp)
	assert.Empty(t, resp.Result.Response.HotelIDs)
}

func TestEndpoints_PathActionAndSignature(t *testing.T) {
	cases := []struct {
		name     string
		path     string
		action   Action
		response string
		invoke   func(context.Context, Client) *ProviderError
	}{
		{
			name:     "signout",
			path:     "/session",
			action:   ActionSignOut,
			response: `{}`,
			invoke: func(ctx context.Context, client Client) *ProviderError {
				_, err := client.SignOut(ctx, SignOutRequest{Signature: "sig-123"})
				return err
			},
		},
		{
			name:     "get_balance",
			path:     "/account",
			action:   ActionGetBalance,
			response: `{"balance":56750000,"credit_limit":0,"currency_code":"IDR"}`,
			invoke: func(ctx context.Context, client Client) *ProviderError {
				_, err := client.GetBalance(ctx, GetBalanceRequest{Signature: "sig-123"})
				return err
			},
		},
		{
			name:     "search",
			path:     "/booking/hotel",
			action:   ActionSearch,
			response: `{"hotel_ids":[],"city_ids":[]}`,
			invoke: func(ctx context.Context, client Client) *ProviderError {
				req := validSearchRequest()
				req.Signature = "sig-123"
				_, err := client.Search(ctx, req)
				return err
			},
		},
		{
			name:     "get_details",
			path:     "/booking/hotel",
			action:   ActionGetDetails,
			response: `{"request":{},"prices":[],"hotel_code":{},"prices_group_name":{}}`,
			invoke: func(ctx context.Context, client Client) *ProviderError {
				req := validGetDetailsRequest()
				req.Signature = "sig-123"
				_, err := client.GetDetails(ctx, req)
				return err
			},
		},
		{
			name:     "get_cancellation_policy",
			path:     "/booking/hotel",
			action:   ActionGetCancellationPolicy,
			response: `{"hotel_name":"Holiday Inn Atrium","policies":[],"price_total":0,"provider":"dida"}`,
			invoke: func(ctx context.Context, client Client) *ProviderError {
				_, err := client.GetCancellationPolicy(ctx, GetCancellationPolicyRequest{
					Signature: "sig-123",
					HotelCode: "2252",
					PriceCode: "5~4673988.0",
				})
				return err
			},
		},
		{
			name:     "provision",
			path:     "/booking/hotel",
			action:   ActionProvision,
			response: `{"price_code":"1013976947364014747","provider":"dida"}`,
			invoke: func(ctx context.Context, client Client) *ProviderError {
				_, err := client.Provision(ctx, ProvisionRequest{
					Signature: "sig-123",
					HotelCode: "2252",
					PriceCode: "5~4673988.0",
					Provider:  "dida",
				})
				return err
			},
		},
		{
			name:     "booked",
			path:     "/booking/hotel",
			action:   ActionBooked,
			response: `{"order_number":"RESV.1","state":"halt_booked"}`,
			invoke: func(ctx context.Context, client Client) *ProviderError {
				req := validCreateBookingRequest()
				req.Signature = "sig-123"
				_, err := client.CreateBooking(ctx, req)
				return err
			},
		},
		{
			name:     "get_summary_booking",
			path:     "/booking/hotel",
			action:   ActionGetSummaryBooking,
			response: `{"order_number":"RESV.1","state":"issued"}`,
			invoke: func(ctx context.Context, client Client) *ProviderError {
				_, err := client.GetBookingSummary(ctx, GetBookingSummaryRequest{
					Signature:   "sig-123",
					OrderNumber: "RESV.1",
					IssuedName:  "PNR1",
					Provider:    "dida",
				})
				return err
			},
		},
		{
			name:     "check_refund_amount",
			path:     "/booking/hotel",
			action:   ActionCheckRefundAmount,
			response: `{"order_number":"RESV.1","issued_name":"PNR1","provider":"dida","refund_fee":[],"cancellation_policy":[],"refund_amount":0}`,
			invoke: func(ctx context.Context, client Client) *ProviderError {
				_, err := client.CheckRefundAmount(ctx, CheckRefundAmountRequest{
					Signature:   "sig-123",
					OrderNumber: "RESV.1",
					IssuedName:  "PNR1",
					Provider:    "dida",
				})
				return err
			},
		},
		{
			name:     "cancel_booking",
			path:     "/booking/hotel",
			action:   ActionCancelBooking,
			response: `{"pnr":"PNR1","status":"REFUND","refund_code":"R1"}`,
			invoke: func(ctx context.Context, client Client) *ProviderError {
				_, err := client.CancelBooking(ctx, CancelBookingRequest{
					Signature:   "sig-123",
					OrderNumber: "RESV.1",
					IssuedName:  "PNR1",
					Provider:    "dida",
				})
				return err
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tc.path, r.URL.Path)
				assert.Equal(t, string(tc.action), r.Header.Get("Action"))
				assert.Equal(t, "sig-123", r.Header.Get("Signature"))
				assert.Equal(t, "application/json", r.Header.Get("Accept"))

				var body map[string]json.RawMessage
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.NotContains(t, body, "signature")

				writeEnvelope(t, w, tc.response)
			}))
			defer server.Close()

			client := newEndpointTestClient(t, server)
			require.Nil(t, tc.invoke(context.Background(), client))
		})
	}
}

func TestCreateBooking_RequestFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, string(ActionBooked), r.Header.Get("Action"))
		assert.Equal(t, "sig-123", r.Header.Get("Signature"))

		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.NotContains(t, body, "signature")
		assert.Equal(t, "2252", body["hotel_code"])
		assert.Equal(t, "1013976947364014747", body["price_codes"])
		assert.Equal(t, "Room 1: Non-Smoking; High Floor", body["special_request"])

		passengers, ok := body["passengers"].([]any)
		require.True(t, ok)
		require.Len(t, passengers, 1)
		passenger := passengers[0].(map[string]any)
		assert.Equal(t, "ADT", passenger["pax_type"])
		assert.Equal(t, "FIRMAN", passenger["first_name"])

		contact, ok := body["contact"].([]any)
		require.True(t, ok)
		require.Len(t, contact, 1)
		assert.Equal(t, "vincent@example.com", contact[0].(map[string]any)["email"])

		booker, ok := body["booker"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "KASLANA", booker["last_name"])

		kwargs, ok := body["kwargs"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "True", kwargs["force_issued"])

		searchData, ok := body["search_data"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, float64(1), searchData["rooms"])
		assert.NotContains(t, searchData, "room")
		_, hasSignature := searchData["signature"]
		assert.False(t, hasSignature)

		writeEnvelope(t, w, `{"order_number":"RESV.1","state":"halt_booked"}`)
	}))
	defer server.Close()

	client := newEndpointTestClient(t, server)
	req := validCreateBookingRequest()
	req.Signature = "sig-123"
	req.SpecialRequest = "Room 1: Non-Smoking; High Floor"
	req.ForceIssued = true
	req.SearchData = &BookingSearchData{
		CheckinDate:   "2026-12-10",
		CheckoutDate:  "2026-12-12",
		DestinationID: "SG7355",
		Adult:         2,
		Child:         0,
		ChildAges:     []int{},
		Rooms:         1,
		Nationality:   "SG",
	}

	resp, providerErr := client.CreateBooking(context.Background(), req)
	require.Nil(t, providerErr)
	require.NotNil(t, resp)
	assert.Equal(t, "RESV.1", resp.Result.Response.OrderNumber)
	assert.Equal(t, BookingStateHalt, resp.Result.Response.State)
	assert.Contains(t, resp.Result.Response.Raw, "order_number")
}

func TestCreateBooking_RequiresOrderNumber(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeEnvelope(t, w, `{}`)
	}))
	defer server.Close()

	client := newEndpointTestClient(t, server)
	req := validCreateBookingRequest()
	req.Signature = "sig-123"

	resp, providerErr := client.CreateBooking(context.Background(), req)
	require.NotNil(t, providerErr)
	require.NotNil(t, resp, "the empty response must be returned for reconciliation")
	assert.Equal(t, ErrorInternal, providerErr.Code)
	assert.Contains(t, providerErr.Message, "order_number")
}

func TestVerifyBookedResponse(t *testing.T) {
	t.Run("order number present", func(t *testing.T) {
		resp := &CreateBookingResponse{}
		resp.Result.Response.OrderNumber = "RESV.1"
		assert.Nil(t, verifyBookedResponse(resp))
	})

	t.Run("nil response", func(t *testing.T) {
		require.NotNil(t, verifyBookedResponse(nil))
	})

	t.Run("response error message", func(t *testing.T) {
		resp := &CreateBookingResponse{}
		resp.Result.Response.OrderNumber = "RESV.1"
		resp.Result.Response.ErrorMsg = "vendor rejected the reservation"
		providerErr := verifyBookedResponse(resp)
		require.NotNil(t, providerErr)
		assert.Contains(t, providerErr.Message, "vendor rejected the reservation")
	})
}

func TestProviderErrorEnvelope(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{
			"jsonrpc": "2.0",
			"id": null,
			"result": {
				"error_code": 4023,
				"error_msg": "Reservation not found",
				"response": ""
			}
		}`))
		require.NoError(t, err)
	}))
	defer server.Close()

	client := newEndpointTestClient(t, server)
	req := validSearchRequest()
	req.Signature = "sig-123"
	resp, providerErr := client.Search(context.Background(), req)

	require.Nil(t, resp)
	require.NotNil(t, providerErr)
	assert.Equal(t, ReservationNotFound, providerErr.Code)
	assert.Equal(t, "Reservation not found", providerErr.Message)
	assert.Equal(t, "Orbis hotel error (code 4023): Reservation not found", providerErr.Error())
}

func TestParseResponseBody_ErrorMessageWithoutErrorCode(t *testing.T) {
	var destination struct{}
	providerErr := parseResponseBody([]byte(`{
		"jsonrpc": "2.0",
		"id": null,
		"result": {"error_code": 0, "error_msg": "provider warning", "response": {}}
	}`), &destination)

	require.NotNil(t, providerErr)
	assert.Equal(t, ErrorSuccess, providerErr.Code)
	assert.Equal(t, "provider warning", providerErr.Message)
}

func TestSearch_RetriesOnServerError(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		if requests < 3 {
			http.Error(w, "temporary failure", http.StatusInternalServerError)
			return
		}
		writeEnvelope(t, w, `{"hotel_ids":[]}`)
	}))
	defer server.Close()

	client := newEndpointTestClient(t, server)
	req := validSearchRequest()
	req.Signature = "sig-123"
	resp, providerErr := client.Search(context.Background(), req)

	require.Nil(t, providerErr)
	require.NotNil(t, resp)
	assert.Equal(t, 3, requests)
}

func TestCreateBooking_DoesNotRetry(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer server.Close()

	client := newEndpointTestClient(t, server)
	req := validCreateBookingRequest()
	req.Signature = "sig-123"
	resp, providerErr := client.CreateBooking(context.Background(), req)

	require.Nil(t, resp)
	require.NotNil(t, providerErr)
	assert.Equal(t, ErrorInternal, providerErr.Code)
	assert.Contains(t, providerErr.Message, "HTTP status 500")
	assert.Equal(t, 1, requests)
}

func TestCancelBooking_DoesNotRetry(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer server.Close()

	client := newEndpointTestClient(t, server)
	resp, providerErr := client.CancelBooking(context.Background(), CancelBookingRequest{
		Signature:   "sig-123",
		OrderNumber: "RESV.1",
		IssuedName:  "PNR1",
		Provider:    "dida",
	})

	require.Nil(t, resp)
	require.NotNil(t, providerErr)
	assert.Equal(t, ErrorInternal, providerErr.Code)
	assert.Equal(t, 1, requests)
}

func TestClientRejectsInvalidConfig(t *testing.T) {
	log := logger.New(logger.Config{Level: "error", JSONOutput: false})
	validCredentials := Credentials{User: "user", Password: "password", APIKey: "key"}

	_, err := New(Config{BaseURL: "", Credentials: validCredentials}, log)
	require.ErrorContains(t, err, "base URL is required")

	_, err = New(Config{BaseURL: "https://example.com", Credentials: Credentials{}}, log)
	require.ErrorContains(t, err, "orbis user, password, and api_key are required")

	_, err = New(Config{BaseURL: "https://example.com", Credentials: validCredentials}, nil)
	require.ErrorContains(t, err, "logger is required")
}
