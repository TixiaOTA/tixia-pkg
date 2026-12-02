package hotel

// RefundFee is a refund quote/result line. CheckRefundAmount returns it as a
// list; CancelBooking returns a single object with the same fields.
type RefundFee struct {
	PNR            string         `json:"pnr"`
	ReceivedAmount FlexibleNumber `json:"received_amount"`
	ChargeType     FlexibleString `json:"charge_type"`
	ChargeRate     FlexibleNumber `json:"charge_rate"`
	ChargeCurrency string         `json:"charge_currency"`
	CurrencyCode   string         `json:"currency_code"`
	Status         string         `json:"status"`
	RefundCode     string         `json:"refund_code"`
}

// CheckRefundAmountRequest simulates a refund for an issued reservation.
type CheckRefundAmountRequest struct {
	Signature string `json:"-" log:"redact"`

	OrderNumber string `json:"order_number"`
	IssuedName  string `json:"issued_name"`
	Provider    string `json:"provider"`
}

// Validate checks the required refund simulation fields.
func (r CheckRefundAmountRequest) Validate() error {
	if err := validateSignature(r.Signature); err != nil {
		return err
	}
	return validateRefundableBooking(r.OrderNumber, r.IssuedName, r.Provider)
}

type CheckRefundAmountResponse struct {
	JSONRPC string                  `json:"jsonrpc"`
	Result  CheckRefundAmountResult `json:"result"`
}

type CheckRefundAmountResult struct {
	BasicResult
	Response CheckRefundAmountData `json:"response"`
}

type CheckRefundAmountData struct {
	OrderNumber        string         `json:"order_number"`
	IssuedName         string         `json:"issued_name"`
	Provider           string         `json:"provider"`
	RefundFee          []RefundFee    `json:"refund_fee"`
	CancellationPolicy []string       `json:"cancellation_policy"`
	RefundAmount       FlexibleNumber `json:"refund_amount"`
}

// CancelBookingRequest executes a refund/cancellation for an issued reservation.
type CancelBookingRequest struct {
	Signature string `json:"-" log:"redact"`

	OrderNumber string `json:"order_number"`
	IssuedName  string `json:"issued_name"`
	Provider    string `json:"provider"`
}

// Validate checks the required cancellation fields.
func (r CancelBookingRequest) Validate() error {
	if err := validateSignature(r.Signature); err != nil {
		return err
	}
	return validateRefundableBooking(r.OrderNumber, r.IssuedName, r.Provider)
}

type CancelBookingResponse struct {
	JSONRPC string              `json:"jsonrpc"`
	Result  CancelBookingResult `json:"result"`
}

type CancelBookingResult struct {
	BasicResult
	Response RefundFee `json:"response"`
}
