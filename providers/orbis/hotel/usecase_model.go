package hotel

// BookHotelRequest is the high-level booking input. It uses the search/detail
// price code; the usecase refreshes it through Provision before CreateBooking.
type BookHotelRequest struct {
	Signature string `json:"-" log:"redact"`

	HotelCode      string             `json:"hotel_code"`
	PriceCode      string             `json:"price_code"`
	Provider       string             `json:"provider"`
	Passengers     []BookedPassenger  `json:"passengers"`
	Contact        []BookedContact    `json:"contact"`
	Booker         BookedContact      `json:"booker"`
	SpecialRequest string             `json:"special_request,omitempty"`
	SearchData     *BookingSearchData `json:"search_data,omitempty"`
	Kwargs         map[string]string  `json:"kwargs,omitempty"`

	// ForceIssued asks the vendor to issue the reservation during booking. It is
	// sent as kwargs.force_issued = "True" and takes precedence over the same
	// key in Kwargs.
	ForceIssued bool `json:"force_issued,omitempty"`
}

// Validate checks the fields needed before provisioning and booking.
func (r BookHotelRequest) Validate() error {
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

	// Reuse the create-booking validation for passengers, contacts, booker,
	// and the optional search_data payload.
	return CreateBookingRequest{
		Signature:  r.Signature,
		HotelCode:  r.HotelCode,
		PriceCodes: r.PriceCode,
		Passengers: r.Passengers,
		Contact:    r.Contact,
		Booker:     r.Booker,
		SearchData: r.SearchData,
	}.Validate()
}

// BookHotelResponse contains both provider calls for reconciliation.
type BookHotelResponse struct {
	Provision *ProvisionResponse     `json:"provision"`
	Booking   *CreateBookingResponse `json:"booking"`
}

// Reservation returns the created reservation, or nil when the provider did not
// return one. The booked response is the same reservation object returned by
// GetBookingSummary.
func (r BookHotelResponse) Reservation() *BookingData {
	if r.Booking == nil || r.Booking.Result.Response.OrderNumber == "" {
		return nil
	}
	return &r.Booking.Result.Response.BookingData
}

// RefundBookingRequest quotes a refund and optionally executes it.
type RefundBookingRequest struct {
	Signature string `json:"-" log:"redact"`

	OrderNumber string `json:"order_number"`
	IssuedName  string `json:"issued_name"`
	Provider    string `json:"provider"`

	// Proceed executes CancelBooking after a successful refund quote. When
	// false the usecase only returns the simulated refund.
	Proceed bool `json:"proceed"`
}

// Validate checks the fields needed for a refund.
func (r RefundBookingRequest) Validate() error {
	if err := validateSignature(r.Signature); err != nil {
		return err
	}
	return validateRefundableBooking(r.OrderNumber, r.IssuedName, r.Provider)
}

// RefundBookingResponse contains the refund quote and, when requested, the
// cancellation result.
type RefundBookingResponse struct {
	Quote        *CheckRefundAmountResponse `json:"quote"`
	Cancellation *CancelBookingResponse     `json:"cancellation,omitempty"`
}
