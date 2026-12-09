package hotel

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Action is the value sent in the "action" HTTP header and selects the Orbis
// operation handled by the URL path.
type Action string

const (
	ActionSignIn                Action = "signin"
	ActionSignOut               Action = "signout"
	ActionGetBalance            Action = "get_balance"
	ActionSearch                Action = "search"
	ActionGetDetails            Action = "get_details"
	ActionGetCancellationPolicy Action = "get_cancellation_policy"
	ActionProvision             Action = "provision"
	ActionBooked                Action = "booked"
	ActionGetSummaryBooking     Action = "get_summary_booking"
	ActionCheckRefundAmount     Action = "check_refund_amount"
	ActionCancelBooking         Action = "cancel_booking"
)

// Credentials are used only for the Orbis /session signin request.
type Credentials struct {
	User     string `json:"user" log:"redact"`
	Password string `json:"password" log:"redact"`
	APIKey   string `json:"api_key" log:"redact"`
}

// Validate reports whether all credentials are present.
func (c Credentials) Validate() error {
	if strings.TrimSpace(c.User) == "" || strings.TrimSpace(c.Password) == "" || strings.TrimSpace(c.APIKey) == "" {
		return fmt.Errorf("orbis user, password, and api_key are required")
	}
	return nil
}

// BasicResult is the application result envelope common to every response.
type BasicResult struct {
	ErrorCode ErrorCode `json:"error_code"`
	ErrorMsg  string    `json:"error_msg"`
}

// SignInResponse contains the provider session signature. The request body is
// implicit: the client sends Config.Credentials.
type SignInResponse struct {
	JSONRPC string       `json:"jsonrpc"`
	Result  SignInResult `json:"result"`
}

type SignInResult struct {
	BasicResult
	Response SignInData `json:"response"`
}

// SignInData contains the provider session signature, valid for 20 minutes.
type SignInData struct {
	Signature string `json:"signature"`
}

// SignOutRequest invalidates the current provider signature.
type SignOutRequest struct {
	Signature string `json:"-" log:"redact"`
}

// Validate reports whether the signature is present.
func (r SignOutRequest) Validate() error {
	return validateSignature(r.Signature)
}

type SignOutResponse struct {
	JSONRPC string        `json:"jsonrpc"`
	Result  SignOutResult `json:"result"`
}

type SignOutResult struct {
	BasicResult
	Response map[string]json.RawMessage `json:"response"`
}

// GetBalanceRequest has an empty body; the signature is header-only.
type GetBalanceRequest struct {
	Signature string `json:"-" log:"redact"`
}

// Validate reports whether the signature is present.
func (r GetBalanceRequest) Validate() error {
	return validateSignature(r.Signature)
}

type GetBalanceResponse struct {
	JSONRPC string           `json:"jsonrpc"`
	Result  GetBalanceResult `json:"result"`

	// Raw is the original JSON-RPC response body. It is not part of the wire
	// format; GetBalance fills it so callers can re-decode exact decimal tokens
	// (for example money strings) without issuing another request. It is nil
	// when the call fails.
	Raw json.RawMessage `json:"-"`
}

type GetBalanceResult struct {
	BasicResult
	Response GetBalanceData `json:"response"`
}

type GetBalanceData struct {
	Balance     FlexibleNumber `json:"balance"`
	CreditLimit FlexibleNumber `json:"credit_limit"`
	Currency    string         `json:"currency_code"`
}
