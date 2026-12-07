package hotel

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeHotelClient struct {
	Client

	provisionCalls int
	provisionReq   ProvisionRequest
	provisionResp  *ProvisionResponse
	provisionErr   *ProviderError

	createCalls int
	createReq   CreateBookingRequest
	createResp  *CreateBookingResponse
	createErr   *ProviderError

	quoteCalls int
	quoteReq   CheckRefundAmountRequest
	quoteResp  *CheckRefundAmountResponse
	quoteErr   *ProviderError

	cancelCalls int
	cancelReq   CancelBookingRequest
	cancelResp  *CancelBookingResponse
	cancelErr   *ProviderError
}

func (f *fakeHotelClient) Provision(_ context.Context, request ProvisionRequest) (*ProvisionResponse, *ProviderError) {
	f.provisionCalls++
	f.provisionReq = request
	return f.provisionResp, f.provisionErr
}

func (f *fakeHotelClient) CreateBooking(_ context.Context, request CreateBookingRequest) (*CreateBookingResponse, *ProviderError) {
	f.createCalls++
	f.createReq = request
	return f.createResp, f.createErr
}

func (f *fakeHotelClient) CheckRefundAmount(_ context.Context, request CheckRefundAmountRequest) (*CheckRefundAmountResponse, *ProviderError) {
	f.quoteCalls++
	f.quoteReq = request
	return f.quoteResp, f.quoteErr
}

func (f *fakeHotelClient) CancelBooking(_ context.Context, request CancelBookingRequest) (*CancelBookingResponse, *ProviderError) {
	f.cancelCalls++
	f.cancelReq = request
	return f.cancelResp, f.cancelErr
}

func validBookHotelRequest() BookHotelRequest {
	return BookHotelRequest{
		Signature:  "signature",
		HotelCode:  "2252",
		PriceCode:  "5~4673988.0",
		Provider:   "dida",
		Passengers: validPassengers(),
		Contact:    validContacts(),
		Booker:     validBooker(),
	}
}

func TestBookHotel_UsesProvisionedPriceCode(t *testing.T) {
	fake := &fakeHotelClient{
		provisionResp: &ProvisionResponse{
			Result: ProvisionResult{
				Response: ProvisionData{Price: Price{PriceCode: "1013976947364014747"}},
			},
		},
		createResp: &CreateBookingResponse{},
	}

	response, err := NewUsecase(fake).BookHotel(context.Background(), validBookHotelRequest())
	require.NoError(t, err)
	require.NotNil(t, response)
	require.NotNil(t, response.Provision)
	require.NotNil(t, response.Booking)

	assert.Equal(t, 1, fake.provisionCalls)
	assert.Equal(t, "5~4673988.0", fake.provisionReq.PriceCode)
	assert.Equal(t, "2252", fake.provisionReq.HotelCode)
	assert.Equal(t, "dida", fake.provisionReq.Provider)
	assert.Equal(t, "signature", fake.provisionReq.Signature)

	assert.Equal(t, 1, fake.createCalls)
	assert.Equal(t, "1013976947364014747", fake.createReq.PriceCodes)
	assert.NotEqual(t, fake.provisionReq.PriceCode, fake.createReq.PriceCodes)
	assert.Equal(t, "signature", fake.createReq.Signature)
	assert.Equal(t, "2252", fake.createReq.HotelCode)
}

func TestBookHotel_ForwardsForceIssued(t *testing.T) {
	fake := &fakeHotelClient{
		provisionResp: &ProvisionResponse{
			Result: ProvisionResult{Response: ProvisionData{Price: Price{PriceCode: "new-code"}}},
		},
		createResp: &CreateBookingResponse{},
	}

	req := validBookHotelRequest()
	req.ForceIssued = true
	req.Kwargs = map[string]string{KwargForceIssued: "False"}

	_, err := NewUsecase(fake).BookHotel(context.Background(), req)
	require.NoError(t, err)
	assert.True(t, fake.createReq.ForceIssued)
	assert.Equal(t, "False", fake.createReq.Kwargs[KwargForceIssued])
}

func TestBookHotel_ProvisionErrorStopsBeforeBooking(t *testing.T) {
	fake := &fakeHotelClient{
		provisionErr: newProviderError(PriceChanged, "Price Changed"),
	}

	response, err := NewUsecase(fake).BookHotel(context.Background(), validBookHotelRequest())
	require.Nil(t, response)
	require.NotNil(t, err)
	assert.Equal(t, PriceChanged, err.(*ProviderError).Code)
	assert.Equal(t, 0, fake.createCalls)
}

func TestBookHotel_EmptyProvisionedPriceCode(t *testing.T) {
	fake := &fakeHotelClient{
		provisionResp: &ProvisionResponse{},
	}

	response, err := NewUsecase(fake).BookHotel(context.Background(), validBookHotelRequest())
	require.Nil(t, response)
	require.ErrorContains(t, err, "empty price_code")
	assert.Equal(t, 0, fake.createCalls)
}

func TestBookHotel_CreateError(t *testing.T) {
	fake := &fakeHotelClient{
		provisionResp: &ProvisionResponse{
			Result: ProvisionResult{Response: ProvisionData{Price: Price{PriceCode: "new-code"}}},
		},
		createErr: newProviderError(FailedTransaction, "Failed Transaction"),
	}

	response, err := NewUsecase(fake).BookHotel(context.Background(), validBookHotelRequest())
	require.Nil(t, response)
	require.NotNil(t, err)
	assert.Equal(t, FailedTransaction, err.(*ProviderError).Code)
	assert.Equal(t, 1, fake.createCalls)
}

func TestBookHotel_UnverifiedBookingIsReturnedForReconciliation(t *testing.T) {
	fake := &fakeHotelClient{
		provisionResp: &ProvisionResponse{
			Result: ProvisionResult{Response: ProvisionData{Price: Price{PriceCode: "new-code"}}},
		},
		createResp: &CreateBookingResponse{},
		createErr:  newProviderError(ErrorInternal, "no order_number"),
	}

	response, err := NewUsecase(fake).BookHotel(context.Background(), validBookHotelRequest())
	require.NotNil(t, response, "a booked response that failed verification must be returned")
	require.NotNil(t, response.Provision)
	require.NotNil(t, response.Booking)
	require.NotNil(t, err)
	assert.Nil(t, response.Reservation(), "a response without an order number has no reservation")
}

func TestBookHotelResponse_Reservation(t *testing.T) {
	assert.Nil(t, BookHotelResponse{}.Reservation())
	assert.Nil(t, BookHotelResponse{Booking: &CreateBookingResponse{}}.Reservation())

	var response BookHotelResponse
	response.Booking = &CreateBookingResponse{}
	response.Booking.Result.Response.OrderNumber = "RESV.2612074301267"
	response.Booking.Result.Response.State = BookingStateHalt

	reservation := response.Reservation()
	require.NotNil(t, reservation)
	assert.Equal(t, "RESV.2612074301267", reservation.OrderNumber)
	assert.True(t, reservation.IsHalted())
}

func TestBookHotel_InvalidRequestDoesNotCallProvider(t *testing.T) {
	fake := &fakeHotelClient{}
	req := validBookHotelRequest()
	req.Signature = ""

	response, err := NewUsecase(fake).BookHotel(context.Background(), req)
	require.Nil(t, response)
	require.ErrorContains(t, err, "signature is required")
	assert.Equal(t, 0, fake.provisionCalls)
	assert.Equal(t, 0, fake.createCalls)
}

func validRefundBookingRequest() RefundBookingRequest {
	return RefundBookingRequest{
		Signature:   "signature",
		OrderNumber: "RESV.2609232401195",
		IssuedName:  "1879406431",
		Provider:    "dida",
	}
}

func TestRefundBooking_QuoteOnly(t *testing.T) {
	fake := &fakeHotelClient{
		quoteResp: &CheckRefundAmountResponse{
			Result: CheckRefundAmountResult{
				Response: CheckRefundAmountData{RefundAmount: 4568488},
			},
		},
	}

	response, err := NewUsecase(fake).RefundBooking(context.Background(), validRefundBookingRequest())
	require.NoError(t, err)
	require.NotNil(t, response)
	require.NotNil(t, response.Quote)
	require.Nil(t, response.Cancellation)
	assert.Equal(t, 1, fake.quoteCalls)
	assert.Equal(t, 0, fake.cancelCalls)
	assert.Equal(t, "RESV.2609232401195", fake.quoteReq.OrderNumber)
	assert.Equal(t, "1879406431", fake.quoteReq.IssuedName)
	assert.Equal(t, "dida", fake.quoteReq.Provider)
}

func TestRefundBooking_ProceedCancels(t *testing.T) {
	fake := &fakeHotelClient{
		quoteResp: &CheckRefundAmountResponse{},
		cancelResp: &CancelBookingResponse{
			Result: CancelBookingResult{Response: RefundFee{PNR: "1879406431", Status: "REFUND"}},
		},
	}

	req := validRefundBookingRequest()
	req.Proceed = true
	response, err := NewUsecase(fake).RefundBooking(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, response)
	require.NotNil(t, response.Quote)
	require.NotNil(t, response.Cancellation)
	assert.Equal(t, 1, fake.cancelCalls)
	assert.Equal(t, "RESV.2609232401195", fake.cancelReq.OrderNumber)
	assert.Equal(t, "1879406431", fake.cancelReq.IssuedName)
	assert.Equal(t, "dida", fake.cancelReq.Provider)
	assert.Equal(t, "signature", fake.cancelReq.Signature)
}

func TestRefundBooking_CancelErrorReturnsQuote(t *testing.T) {
	fake := &fakeHotelClient{
		quoteResp: &CheckRefundAmountResponse{},
		cancelErr: newProviderError(CancelBookingFailed, "Cancel booking failed"),
	}

	req := validRefundBookingRequest()
	req.Proceed = true
	response, err := NewUsecase(fake).RefundBooking(context.Background(), req)
	require.NotNil(t, response)
	require.NotNil(t, response.Quote)
	require.Nil(t, response.Cancellation)
	require.NotNil(t, err)
	assert.Equal(t, CancelBookingFailed, err.(*ProviderError).Code)
}

func TestRefundBooking_QuoteError(t *testing.T) {
	fake := &fakeHotelClient{
		quoteErr: newProviderError(ReservationNotFound, "Reservation not found"),
	}

	req := validRefundBookingRequest()
	req.Proceed = true
	response, err := NewUsecase(fake).RefundBooking(context.Background(), req)
	require.Nil(t, response)
	require.NotNil(t, err)
	assert.Equal(t, 0, fake.cancelCalls)
}

func TestRefundBooking_InvalidRequestDoesNotCallProvider(t *testing.T) {
	fake := &fakeHotelClient{}
	req := validRefundBookingRequest()
	req.OrderNumber = ""

	response, err := NewUsecase(fake).RefundBooking(context.Background(), req)
	require.Nil(t, response)
	require.ErrorContains(t, err, "order_number is required")
	assert.Equal(t, 0, fake.quoteCalls)
	assert.Equal(t, 0, fake.cancelCalls)
}
