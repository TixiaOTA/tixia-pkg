package hotel

import (
	"context"
	"fmt"
)

// usecaseClient is the subset of Client used by Usecase. Keeping it narrow
// makes the usecase easy to fake in tests.
type usecaseClient interface {
	Provision(ctx context.Context, request ProvisionRequest) (*ProvisionResponse, *ProviderError)
	CreateBooking(ctx context.Context, request CreateBookingRequest) (*CreateBookingResponse, *ProviderError)
	CheckRefundAmount(ctx context.Context, request CheckRefundAmountRequest) (*CheckRefundAmountResponse, *ProviderError)
	CancelBooking(ctx context.Context, request CancelBookingRequest) (*CancelBookingResponse, *ProviderError)
}

// Usecase combines provisioning, booking, and refund operations.
type Usecase struct {
	client usecaseClient
}

// NewUsecase creates a usecase backed by an Orbis Hotel client.
func NewUsecase(client Client) *Usecase {
	return &Usecase{client: client}
}

// BookHotel refreshes the selected price with Provision, then creates the
// booking with the NEW price_code returned by Provision. The original search
// price code is not reused because the vendor rotates it during provisioning.
func (u *Usecase) BookHotel(ctx context.Context, req BookHotelRequest) (*BookHotelResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	provisionResp, provisionErr := u.client.Provision(ctx, ProvisionRequest{
		Signature: req.Signature,
		HotelCode: req.HotelCode,
		PriceCode: req.PriceCode,
		Provider:  req.Provider,
	})
	if provisionErr != nil {
		return nil, provisionErr
	}
	if provisionResp == nil {
		return nil, fmt.Errorf("Orbis hotel provision returned no response")
	}
	provisionedPriceCode := provisionResp.Result.Response.PriceCode
	if provisionedPriceCode == "" {
		return nil, fmt.Errorf("Orbis hotel provision returned empty price_code")
	}

	bookingResp, bookingErr := u.client.CreateBooking(ctx, CreateBookingRequest{
		Signature:      req.Signature,
		HotelCode:      req.HotelCode,
		PriceCodes:     provisionedPriceCode,
		Passengers:     req.Passengers,
		Contact:        req.Contact,
		Booker:         req.Booker,
		SpecialRequest: req.SpecialRequest,
		SearchData:     req.SearchData,
		Kwargs:         req.Kwargs,
		ForceIssued:    req.ForceIssued,
	})
	if bookingErr != nil {
		// A rejected booking returns no response, but a booked response that
		// cannot be verified is still returned so the caller can reconcile.
		if bookingResp != nil {
			return &BookHotelResponse{Provision: provisionResp, Booking: bookingResp}, bookingErr
		}
		return nil, bookingErr
	}

	// The booked response is already the reservation snapshot (the same shape
	// as get_summary_booking). A halt_booked reservation has no vendor PNR yet,
	// so callers that need a final state poll GetBookingSummary with
	// BookHotelResponse.Reservation().OrderNumber.
	return &BookHotelResponse{
		Provision: provisionResp,
		Booking:   bookingResp,
	}, nil
}

// RefundBooking simulates the refund first and only executes the cancellation
// when Proceed is true. If cancellation fails, the quote is returned alongside
// the error so the caller can reconcile the provider state.
func (u *Usecase) RefundBooking(ctx context.Context, req RefundBookingRequest) (*RefundBookingResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	quote, quoteErr := u.client.CheckRefundAmount(ctx, CheckRefundAmountRequest{
		Signature:   req.Signature,
		OrderNumber: req.OrderNumber,
		IssuedName:  req.IssuedName,
		Provider:    req.Provider,
	})
	if quoteErr != nil {
		return nil, quoteErr
	}

	response := &RefundBookingResponse{Quote: quote}
	if !req.Proceed {
		return response, nil
	}

	cancellation, cancellationErr := u.client.CancelBooking(ctx, CancelBookingRequest{
		Signature:   req.Signature,
		OrderNumber: req.OrderNumber,
		IssuedName:  req.IssuedName,
		Provider:    req.Provider,
	})
	if cancellationErr != nil {
		return response, cancellationErr
	}
	response.Cancellation = cancellation
	return response, nil
}
