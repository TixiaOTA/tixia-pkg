package hotel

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
}

type ProvisionResult struct {
	BasicResult
	Response ProvisionData `json:"response"`
}

// ProvisionData contains the refreshed price. PriceCode is a NEW code and is
// the only one accepted by CreateBooking; the search/detail code is not reused.
type ProvisionData struct {
	Price
	ProviderCategory string `json:"provider_category"`
	HotelName        string `json:"hotel_name"`
}
