package train

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	httpclient "github.com/TixiaOTA/tixia-pkg/http/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rawCommitEnvelope mirrors the documented Train API 1.3.4 commit_booking
// success shape with synthetic passengers. sale_service_charges money is keyed
// by PNR per passenger; the second passenger carries FARE only.
const rawCommitEnvelope = `{"jsonrpc":"2.0","id":null,"result":{"error_code":0,"error_msg":"","response":{"order_number":"TN.20081330304","pnr":"BKC3BGS","state":"booked","state_description":"Booked","hold_date":"2020-08-13 02:42:13","direction":"OW","origin":"GMR","destination":"BD","departure_date":"2020-08-25","arrival_date":"2020-08-25","passengers":[{"first_name":"Andi","last_name":"Saputra","sale_service_charges":{"BKC3BGS":{"FARE":{"amount":232000,"foreign_amount":232000,"charge_code":"fare","currency":"IDR","foreign_currency":"IDR"},"ROC":{"amount":7500,"foreign_amount":7500,"charge_code":"rfc","currency":"IDR","foreign_currency":"IDR"},"RAC":{"amount":-7350,"foreign_amount":-7350,"charge_code":"rac","currency":"IDR","foreign_currency":"IDR"}}}},{"first_name":"Budi","last_name":"Hadi","sale_service_charges":{"BKC3BGS":{"FARE":{"amount":232000,"foreign_amount":232000,"charge_code":"fare","currency":"IDR","foreign_currency":"IDR"}}}}],"provider_bookings":[{"pnr":"BKC3BGS","provider":"kai","state":"booked","state_description":"Booked","sequence":1,"origin":"GMR","destination":"BD","departure_date":"2020-08-25","arrival_date":"2020-08-25","journeys":[],"currency":"IDR","hold_date":"2020-08-13 02:42:13","tickets":[],"error_msg":""}]}}}`

const rawCommitProviderErrorEnvelope = `{"jsonrpc":"2.0","id":null,"result":{"error_code":4501,"error_msg":"schedule not available","response":{}}}`

func newBookingTestClient(t *testing.T, server *httptest.Server) Client {
	t.Helper()
	client, err := New(Config{
		BaseURL: server.URL,
		Credentials: Credentials{
			User:     "user",
			Password: "password",
			APIKey:   "api-key",
		},
		RetryConfig: &httpclient.RetryConfig{
			MaxRetries:        0,
			InitialBackoff:    time.Millisecond,
			MaxBackoff:        time.Millisecond,
			BackoffMultiplier: 1,
		},
	})
	require.NoError(t, err)
	return client
}

func validCommitBookingRequest() CommitBookingRequest {
	booker := BookingBooker{
		Title:           "MR",
		FirstName:       "Andi",
		LastName:        "Saputra",
		Email:           "andi@example.com",
		CallingCode:     "62",
		Mobile:          "8120000000",
		NationalityCode: "ID",
	}
	passenger := BookingPassenger{
		PaxType:         "ADT",
		FirstName:       "Andi",
		LastName:        "Saputra",
		Title:           "MR",
		BirthDate:       "1996-02-20",
		NationalityCode: "ID",
		Identity: BookingIdentity{
			IdentityType:   "ktp",
			IdentityNumber: "1234567890123456",
		},
	}
	return CommitBookingRequest{
		Contacts:   []BookingContact{{BookingBooker: booker, IsAlsoBooker: true}},
		Passengers: []BookingPassenger{passenger},
		Schedules: []BookingSchedule{{
			Provider: ProviderKAI,
			Journeys: []BookingJourney{{
				JourneyCode: "KAI,D1K1,GMR,2020-08-25 11:30,BD,2020-08-25 16:40",
				FareCode:    "7109340,366840,2020-08-25,1,1,2,14840277,A,EKS",
			}},
		}},
		Booker:      booker,
		ForceIssued: false,
	}
}

func TestCommitBooking_PopulatesRawEnvelope(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/booking/train", r.URL.Path)
		assert.Equal(t, "commit_booking", r.Header.Get("Action"))
		assert.Equal(t, "sig-123", r.Header.Get("Signature"))
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(rawCommitEnvelope))
		require.NoError(t, err)
	}))
	defer server.Close()

	client := newBookingTestClient(t, server)
	resp, providerErr := client.CommitBooking(context.Background(), "sig-123", validCommitBookingRequest())

	require.Nil(t, providerErr)
	require.NotNil(t, resp)
	assert.Equal(t, rawCommitEnvelope, string(resp.Raw))

	// Typed decoding is unchanged by keeping the original body.
	data := resp.Result.Response
	assert.Equal(t, "TN.20081330304", data.OrderNumber)
	assert.Equal(t, "BKC3BGS", data.PNR)
	assert.Equal(t, "booked", data.State)
	assert.Equal(t, "2020-08-13 02:42:13", data.HoldDate)
	require.Len(t, data.ProviderBookings, 1)
	assert.Equal(t, "IDR", data.ProviderBookings[0].Currency)

	// The exact decimal tokens survive only in Raw, so callers can re-decode
	// them with json.Number instead of accepting float64 rounding.
	var exact struct {
		Result struct {
			Response struct {
				Passengers []struct {
					Charges map[string]map[string]struct {
						Amount json.Number `json:"amount"`
					} `json:"sale_service_charges"`
				} `json:"passengers"`
			} `json:"response"`
		} `json:"result"`
	}
	decoder := json.NewDecoder(bytes.NewReader(resp.Raw))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&exact))
	require.Len(t, exact.Result.Response.Passengers, 2)
	first := exact.Result.Response.Passengers[0].Charges["BKC3BGS"]
	assert.Equal(t, "232000", first["FARE"].Amount.String())
	assert.Equal(t, "7500", first["ROC"].Amount.String())
	assert.Equal(t, "-7350", first["RAC"].Amount.String())
	second := exact.Result.Response.Passengers[1].Charges["BKC3BGS"]
	assert.Equal(t, "232000", second["FARE"].Amount.String())
	_, hasROC := second["ROC"]
	assert.False(t, hasROC, "the second passenger carries FARE only in the documented shape")
}

func TestCommitBooking_ProviderErrorIsRejected(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(rawCommitProviderErrorEnvelope))
		require.NoError(t, err)
	}))
	defer server.Close()

	client := newBookingTestClient(t, server)
	resp, providerErr := client.CommitBooking(context.Background(), "sig-123", validCommitBookingRequest())

	assert.Nil(t, resp)
	require.NotNil(t, providerErr)
	assert.Equal(t, ErrorCode(4501), providerErr.Code)
	assert.True(t, providerErr.Rejected, "a provider-answered error must be marked as a rejection")
	assert.Equal(t, ErrorReasonProviderRejected, providerErr.Reason)
}

func TestCommitBooking_ValidationErrorIsNotRejected(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("no provider call may happen for an invalid request")
	}))
	defer server.Close()

	client := newBookingTestClient(t, server)
	req := validCommitBookingRequest()
	req.ForceIssued = true
	resp, providerErr := client.CommitBooking(context.Background(), "sig-123", req)

	assert.Nil(t, resp)
	require.NotNil(t, providerErr)
	assert.Equal(t, ErrorInvalidInput, providerErr.Code)
	assert.False(t, providerErr.Rejected)
	assert.Equal(t, ErrorReasonValidation, providerErr.Reason)
}

func TestCommitBooking_HTTPStatusErrorReason(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "gateway failure", http.StatusBadGateway)
	}))
	defer server.Close()

	client := newBookingTestClient(t, server)
	resp, providerErr := client.CommitBooking(context.Background(), "sig-123", validCommitBookingRequest())

	assert.Nil(t, resp)
	require.NotNil(t, providerErr)
	assert.False(t, providerErr.Rejected)
	assert.Equal(t, ErrorReasonHTTPStatus, providerErr.Reason)
}

func TestCommitBooking_ContextErrorReason(t *testing.T) {
	cases := []struct {
		name   string
		ctx    func() (context.Context, context.CancelFunc)
		reason ErrorReason
	}{
		{
			name: "canceled",
			ctx: func() (context.Context, context.CancelFunc) {
				return context.WithCancel(context.Background())
			},
			reason: ErrorReasonContextCanceled,
		},
		{
			name: "deadline exceeded",
			ctx: func() (context.Context, context.CancelFunc) {
				return context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
			},
			reason: ErrorReasonDeadlineExceeded,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				t.Error("provider must not be called after the caller context is already done")
			}))
			defer server.Close()

			ctx, cancel := tc.ctx()
			cancel()
			client := newBookingTestClient(t, server)
			resp, providerErr := client.CommitBooking(ctx, "sig-123", validCommitBookingRequest())

			assert.Nil(t, resp)
			require.NotNil(t, providerErr)
			assert.False(t, providerErr.Rejected)
			assert.Equal(t, tc.reason, providerErr.Reason)
		})
	}
}

func TestSignInErrorRedactsCredentialsAndPreservesReason(t *testing.T) {
	client := &clientImpl{credentials: Credentials{
		User:     "user-secret",
		Password: "password-secret",
		APIKey:   "api-key-secret",
	}}
	source := newProviderError(
		ErrorInternal,
		"user-secret password-secret api-key-secret",
		ErrorReasonDeadlineExceeded,
	)

	providerErr := client.signInError(source)

	require.NotNil(t, providerErr)
	assert.NotContains(t, providerErr.Message, "user-secret")
	assert.NotContains(t, providerErr.Message, "password-secret")
	assert.NotContains(t, providerErr.Message, "api-key-secret")
	assert.Equal(t, ErrorReasonDeadlineExceeded, providerErr.Reason)
	assert.False(t, providerErr.Rejected)
}

func TestDecodeResponseWithRaw_ErrorLeavesRawUnset(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		rejected bool
		reason   ErrorReason
	}{
		{
			name:     "provider error envelope",
			body:     rawCommitProviderErrorEnvelope,
			rejected: true,
			reason:   ErrorReasonProviderRejected,
		},
		{
			name:     "invalid payload",
			body:     `{"jsonrpc":"2.0","id":null,"result":{"error_code":0,"error_msg":"","response":"not-an-object"}}`,
			rejected: false,
			reason:   ErrorReasonInvalidResponse,
		},
		{
			name:     "garbage body",
			body:     `<html>gateway error</html>`,
			rejected: false,
			reason:   ErrorReasonInvalidResponse,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var destination CommitBookingResponse
			var raw json.RawMessage
			resp := &http.Response{Body: io.NopCloser(strings.NewReader(tc.body))}

			providerErr := decodeResponseWithRaw(resp, &destination, &raw)

			require.NotNil(t, providerErr)
			assert.Equal(t, tc.rejected, providerErr.Rejected)
			assert.Equal(t, tc.reason, providerErr.Reason)
			assert.Empty(t, raw)
		})
	}
}
