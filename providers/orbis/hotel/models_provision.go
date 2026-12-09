package hotel

import "encoding/json"

// ProvisionRequest refreshes availability, price, and cancellation policy for
// a selected price code before booking.
type ProvisionRequest struct {
	Signature string `json:"-" log:"redact"`

	HotelCode string `json:"hotel_code"`
	PriceCode string `json:"price_code"`
	Provider  string `json:"provider"`
}

// Validate checks the required provisioning fields.
func (r ProvisionRequest) Validate() error {
	if err := validateSignature(r.Signature); err != nil {
		return err
	}
	if r.HotelCode == "" {
		return errEmpty("hotel_code")
	}
	if r.PriceCode == "" {
		return errEmpty("price_code")
	}
	if r.Provider == "" {
		return errEmpty("provider")
	}
	return nil
}

type ProvisionResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	Result  ProvisionResult `json:"result"`

	// Raw is the original JSON-RPC response body. It is not part of the wire
	// format; Provision fills it so callers can re-decode exact decimal tokens
	// (for example money strings) without issuing another request. It is nil
	// when the call fails.
	Raw json.RawMessage `json:"-"`
}

type ProvisionResult struct {
	BasicResult
	Response ProvisionData `json:"response"`
}

// ProvisionData contains the refreshed price. PriceCode is a NEW code and is
// the only one accepted by CreateBooking; the search/detail code is not reused.
type ProvisionData struct {
	Price
	HotelName string `json:"hotel_name"`
}
