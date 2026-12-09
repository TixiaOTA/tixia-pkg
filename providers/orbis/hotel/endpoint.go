package hotel

import (
	"context"
	"fmt"
	"strings"

	"github.com/TixiaOTA/tixia-pkg/http/client"
	"github.com/TixiaOTA/tixia-pkg/logger"
	otelpkg "github.com/TixiaOTA/tixia-pkg/otel"
	"go.uber.org/zap"
)

// SignIn authenticates and returns a signature valid for 20 minutes. It is
// public so the backend can cache and reuse the signature across requests.
func (c *clientImpl) SignIn(ctx context.Context) (*SignInResponse, *ProviderError) {
	ctx, span, spanID := otelpkg.StartSpanWithID(ctx, "provider", "orbis/hotel", "SignIn")
	defer span.End()

	sanitizedReq, _ := logger.Sanitize(c.credentials)
	c.logger.WithTrace(ctx, spanID).Info("Starting Orbis hotel SignIn request", zap.Any("request", sanitizedReq))

	timeout := signInTimeout
	httpResp, err := c.sendRequest(
		ctx,
		c.credentials,
		sessionPath,
		map[string]string{"Action": string(ActionSignIn)},
		client.RequestOptions{Timeout: &timeout},
	)
	if err != nil {
		return nil, newProviderError(ErrorInternal, err.Error())
	}

	var resp SignInResponse
	if decodeErr := decodeResponse(httpResp, &resp); decodeErr != nil {
		return nil, decodeErr
	}
	if strings.TrimSpace(resp.Result.Response.Signature) == "" {
		return nil, newProviderError(ErrorInternal, "Orbis hotel signin returned empty signature")
	}
	return &resp, nil
}

// SignOut invalidates the current provider signature.
func (c *clientImpl) SignOut(ctx context.Context, req SignOutRequest) (*SignOutResponse, *ProviderError) {
	ctx, span, spanID := otelpkg.StartSpanWithID(ctx, "provider", "orbis/hotel", "SignOut")
	defer span.End()

	if err := req.Validate(); err != nil {
		return nil, newProviderError(ErrorInvalidInput, err.Error())
	}
	c.logger.WithTrace(ctx, spanID).Info("Starting Orbis hotel SignOut request")

	timeout := defaultTimeout
	httpResp, err := c.sendRequest(
		ctx,
		req,
		sessionPath,
		map[string]string{
			"Action":    string(ActionSignOut),
			"Signature": req.Signature,
		},
		client.RequestOptions{Timeout: &timeout},
	)
	if err != nil {
		return nil, newProviderError(ErrorInternal, err.Error())
	}

	var resp SignOutResponse
	if decodeErr := decodeResponse(httpResp, &resp); decodeErr != nil {
		return nil, decodeErr
	}
	return &resp, nil
}

// GetBalance returns the account balance, credit limit, and currency.
func (c *clientImpl) GetBalance(ctx context.Context, req GetBalanceRequest) (*GetBalanceResponse, *ProviderError) {
	ctx, span, spanID := otelpkg.StartSpanWithID(ctx, "provider", "orbis/hotel", "GetBalance")
	defer span.End()

	if err := req.Validate(); err != nil {
		return nil, newProviderError(ErrorInvalidInput, err.Error())
	}
	c.logger.WithTrace(ctx, spanID).Info("Starting Orbis hotel GetBalance request")

	timeout := defaultTimeout
	httpResp, err := c.sendRequest(
		ctx,
		req,
		accountPath,
		map[string]string{
			"Action":    string(ActionGetBalance),
			"Signature": req.Signature,
		},
		client.RequestOptions{Timeout: &timeout},
	)
	if err != nil {
		return nil, newProviderError(ErrorInternal, err.Error())
	}

	var resp GetBalanceResponse
	if decodeErr := decodeResponseWithRaw(httpResp, &resp, &resp.Raw); decodeErr != nil {
		return nil, decodeErr
	}
	return &resp, nil
}

// Search finds hotel availability by destination or hotel code.
func (c *clientImpl) Search(ctx context.Context, req SearchRequest) (*SearchResponse, *ProviderError) {
	ctx, span, spanID := otelpkg.StartSpanWithID(ctx, "provider", "orbis/hotel", "Search")
	defer span.End()

	if err := req.Validate(); err != nil {
		return nil, newProviderError(ErrorInvalidInput, err.Error())
	}
	if req.ChildAges == nil {
		req.ChildAges = []int{}
	}

	sanitizedReq, _ := logger.Sanitize(req)
	c.logger.WithTrace(ctx, spanID).Info("Starting Orbis hotel Search request", zap.Any("request", sanitizedReq))

	timeout := searchTimeout
	httpResp, err := c.sendRequest(
		ctx,
		req,
		bookingHotelPath,
		map[string]string{
			"Action":    string(ActionSearch),
			"Signature": req.Signature,
		},
		client.RequestOptions{Timeout: &timeout},
	)
	if err != nil {
		return nil, newProviderError(ErrorInternal, err.Error())
	}

	var resp SearchResponse
	if decodeErr := decodeResponseWithRaw(httpResp, &resp, &resp.Raw); decodeErr != nil {
		return nil, decodeErr
	}
	return &resp, nil
}

// GetDetails returns room prices for one hotel. The API action is "get_details"
// even though the action-list table calls it "search_detail".
func (c *clientImpl) GetDetails(ctx context.Context, req GetDetailsRequest) (*GetDetailsResponse, *ProviderError) {
	ctx, span, spanID := otelpkg.StartSpanWithID(ctx, "provider", "orbis/hotel", "GetDetails")
	defer span.End()

	if err := req.Validate(); err != nil {
		return nil, newProviderError(ErrorInvalidInput, err.Error())
	}
	if req.ChildAges == nil {
		req.ChildAges = []int{}
	}

	sanitizedReq, _ := logger.Sanitize(req)
	c.logger.WithTrace(ctx, spanID).Info("Starting Orbis hotel GetDetails request", zap.Any("request", sanitizedReq))

	timeout := defaultTimeout
	httpResp, err := c.sendRequest(
		ctx,
		req,
		bookingHotelPath,
		map[string]string{
			"Action":    string(ActionGetDetails),
			"Signature": req.Signature,
		},
		client.RequestOptions{Timeout: &timeout},
	)
	if err != nil {
		return nil, newProviderError(ErrorInternal, err.Error())
	}

	var resp GetDetailsResponse
	if decodeErr := decodeResponseWithRaw(httpResp, &resp, &resp.Raw); decodeErr != nil {
		return nil, decodeErr
	}
	return &resp, nil
}

// GetCancellationPolicy returns the cancellation policy for a selected price.
func (c *clientImpl) GetCancellationPolicy(ctx context.Context, req GetCancellationPolicyRequest) (*GetCancellationPolicyResponse, *ProviderError) {
	ctx, span, spanID := otelpkg.StartSpanWithID(ctx, "provider", "orbis/hotel", "GetCancellationPolicy")
	defer span.End()

	if err := req.Validate(); err != nil {
		return nil, newProviderError(ErrorInvalidInput, err.Error())
	}

	sanitizedReq, _ := logger.Sanitize(req)
	c.logger.WithTrace(ctx, spanID).Info("Starting Orbis hotel GetCancellationPolicy request", zap.Any("request", sanitizedReq))

	timeout := defaultTimeout
	httpResp, err := c.sendRequest(
		ctx,
		req,
		bookingHotelPath,
		map[string]string{
			"Action":    string(ActionGetCancellationPolicy),
			"Signature": req.Signature,
		},
		client.RequestOptions{Timeout: &timeout},
	)
	if err != nil {
		return nil, newProviderError(ErrorInternal, err.Error())
	}

	var resp GetCancellationPolicyResponse
	if decodeErr := decodeResponse(httpResp, &resp); decodeErr != nil {
		return nil, decodeErr
	}
	return &resp, nil
}

// Provision refreshes a selected price. Its response contains a NEW price_code
// which is the only code accepted by CreateBooking.
func (c *clientImpl) Provision(ctx context.Context, req ProvisionRequest) (*ProvisionResponse, *ProviderError) {
	ctx, span, spanID := otelpkg.StartSpanWithID(ctx, "provider", "orbis/hotel", "Provision")
	defer span.End()

	if err := req.Validate(); err != nil {
		return nil, newProviderError(ErrorInvalidInput, err.Error())
	}

	sanitizedReq, _ := logger.Sanitize(req)
	c.logger.WithTrace(ctx, spanID).Info("Starting Orbis hotel Provision request", zap.Any("request", sanitizedReq))

	timeout := defaultTimeout
	httpResp, err := c.sendRequest(
		ctx,
		req,
		bookingHotelPath,
		map[string]string{
			"Action":    string(ActionProvision),
			"Signature": req.Signature,
		},
		client.RequestOptions{Timeout: &timeout},
	)
	if err != nil {
		return nil, newProviderError(ErrorInternal, err.Error())
	}

	var resp ProvisionResponse
	if decodeErr := decodeResponseWithRaw(httpResp, &resp, &resp.Raw); decodeErr != nil {
		return nil, decodeErr
	}
	return &resp, nil
}

// CreateBooking assigns passengers and contacts to a provisioned price. It
// never retries because a retried booked request could create a duplicate
// reservation.
func (c *clientImpl) CreateBooking(ctx context.Context, req CreateBookingRequest) (*CreateBookingResponse, *ProviderError) {
	ctx, span, spanID := otelpkg.StartSpanWithID(ctx, "provider", "orbis/hotel", "CreateBooking")
	defer span.End()

	if err := req.Validate(); err != nil {
		return nil, newProviderError(ErrorInvalidInput, err.Error())
	}
	if req.SearchData != nil && req.SearchData.ChildAges == nil {
		req.SearchData.ChildAges = []int{}
	}

	sanitizedReq, _ := logger.Sanitize(req)
	c.logger.WithTrace(ctx, spanID).Info("Starting Orbis hotel CreateBooking request", zap.Any("request", sanitizedReq))

	timeout := defaultTimeout
	noRetry := client.RetryConfig{MaxRetries: 0}
	httpResp, err := c.sendRequest(
		ctx,
		req,
		bookingHotelPath,
		map[string]string{
			"Action":    string(ActionBooked),
			"Signature": req.Signature,
		},
		client.RequestOptions{Timeout: &timeout, Retry: &noRetry},
	)
	if err != nil {
		// The backend must reconcile an ambiguous timeout; never retry.
		return nil, newProviderError(ErrorInternal, err.Error())
	}

	var resp CreateBookingResponse
	if decodeErr := decodeResponse(httpResp, &resp); decodeErr != nil {
		return nil, decodeErr
	}
	if verifyErr := verifyBookedResponse(&resp); verifyErr != nil {
		return &resp, verifyErr
	}
	return &resp, nil
}

// verifyBookedResponse confirms that the provider actually created a
// reservation. The live booked response is the full reservation object, so an
// accepted booking always carries an order number. PNR is deliberately not
// required: Orbis leaves the top-level pnr empty while the booking is
// halt_booked and only exposes the vendor code later. Use BookingData.VendorPNR
// when a PNR is needed.
func verifyBookedResponse(resp *CreateBookingResponse) *ProviderError {
	if resp == nil {
		return newProviderError(ErrorInternal, "Orbis hotel booked returned no response")
	}

	booking := resp.Result.Response
	if strings.TrimSpace(booking.OrderNumber) == "" {
		return newProviderError(ErrorInternal, "Orbis hotel booked returned no order_number; reconcile with get_summary_booking")
	}
	if message := strings.TrimSpace(booking.ErrorMsg.String()); message != "" {
		return newProviderError(ErrorInternal, fmt.Sprintf("Orbis hotel booked failed: %s", message))
	}
	return nil
}

// GetBookingSummary retrieves a reservation and its current state.
func (c *clientImpl) GetBookingSummary(ctx context.Context, req GetBookingSummaryRequest) (*GetBookingSummaryResponse, *ProviderError) {
	ctx, span, spanID := otelpkg.StartSpanWithID(ctx, "provider", "orbis/hotel", "GetBookingSummary")
	defer span.End()

	if err := req.Validate(); err != nil {
		return nil, newProviderError(ErrorInvalidInput, err.Error())
	}

	sanitizedReq, _ := logger.Sanitize(req)
	c.logger.WithTrace(ctx, spanID).Info("Starting Orbis hotel GetBookingSummary request", zap.Any("request", sanitizedReq))

	timeout := defaultTimeout
	httpResp, err := c.sendRequest(
		ctx,
		req,
		bookingHotelPath,
		map[string]string{
			"Action":    string(ActionGetSummaryBooking),
			"Signature": req.Signature,
		},
		client.RequestOptions{Timeout: &timeout},
	)
	if err != nil {
		return nil, newProviderError(ErrorInternal, err.Error())
	}

	var resp GetBookingSummaryResponse
	if decodeErr := decodeResponse(httpResp, &resp); decodeErr != nil {
		return nil, decodeErr
	}
	return &resp, nil
}

// CheckRefundAmount simulates the refund for an issued reservation.
func (c *clientImpl) CheckRefundAmount(ctx context.Context, req CheckRefundAmountRequest) (*CheckRefundAmountResponse, *ProviderError) {
	ctx, span, spanID := otelpkg.StartSpanWithID(ctx, "provider", "orbis/hotel", "CheckRefundAmount")
	defer span.End()

	if err := req.Validate(); err != nil {
		return nil, newProviderError(ErrorInvalidInput, err.Error())
	}

	sanitizedReq, _ := logger.Sanitize(req)
	c.logger.WithTrace(ctx, spanID).Info("Starting Orbis hotel CheckRefundAmount request", zap.Any("request", sanitizedReq))

	timeout := defaultTimeout
	httpResp, err := c.sendRequest(
		ctx,
		req,
		bookingHotelPath,
		map[string]string{
			"Action":    string(ActionCheckRefundAmount),
			"Signature": req.Signature,
		},
		client.RequestOptions{Timeout: &timeout},
	)
	if err != nil {
		return nil, newProviderError(ErrorInternal, err.Error())
	}

	var resp CheckRefundAmountResponse
	if decodeErr := decodeResponse(httpResp, &resp); decodeErr != nil {
		return nil, decodeErr
	}
	return &resp, nil
}

// CancelBooking executes the refund/cancellation for an issued reservation. It
// never retries because a retried cancel request could refund twice.
func (c *clientImpl) CancelBooking(ctx context.Context, req CancelBookingRequest) (*CancelBookingResponse, *ProviderError) {
	ctx, span, spanID := otelpkg.StartSpanWithID(ctx, "provider", "orbis/hotel", "CancelBooking")
	defer span.End()

	if err := req.Validate(); err != nil {
		return nil, newProviderError(ErrorInvalidInput, err.Error())
	}

	sanitizedReq, _ := logger.Sanitize(req)
	c.logger.WithTrace(ctx, spanID).Info("Starting Orbis hotel CancelBooking request", zap.Any("request", sanitizedReq))

	timeout := defaultTimeout
	noRetry := client.RetryConfig{MaxRetries: 0}
	httpResp, err := c.sendRequest(
		ctx,
		req,
		bookingHotelPath,
		map[string]string{
			"Action":    string(ActionCancelBooking),
			"Signature": req.Signature,
		},
		client.RequestOptions{Timeout: &timeout, Retry: &noRetry},
	)
	if err != nil {
		return nil, newProviderError(ErrorInternal, err.Error())
	}

	var resp CancelBookingResponse
	if decodeErr := decodeResponse(httpResp, &resp); decodeErr != nil {
		return nil, decodeErr
	}
	return &resp, nil
}
