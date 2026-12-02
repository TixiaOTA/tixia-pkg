// Package hotel provides a client for the Orbis Hotel API: hotel search,
// details, provisioning, booking, booking status, and refund operations.
package hotel

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/TixiaOTA/tixia-pkg/http/client"
	"github.com/TixiaOTA/tixia-pkg/logger"
)

const (
	sessionPath      = "/session"
	accountPath      = "/account"
	bookingHotelPath = "/booking/hotel"
)

const (
	signInTimeout  = 30 * time.Second
	searchTimeout  = 120 * time.Second
	defaultTimeout = 30 * time.Second
)

// Config configures the Orbis Hotel API client.
type Config struct {
	BaseURL     string      // Base URL for the API (required)
	Credentials Credentials // Credentials for authentication (required)

	RetryConfig *client.RetryConfig // Retry configuration for the HTTP client (optional, default: 3 retries, 5 second initial backoff, 15 second max backoff, 2x multiplier)
}

// Client is the Orbis Hotel API client. The signature returned by SignIn is
// valid for 20 minutes and must be supplied on every other request; the client
// does not sign in implicitly so the backend can cache and reuse it.
type Client interface {
	SignIn(ctx context.Context) (*SignInResponse, *ProviderError)
	SignOut(ctx context.Context, request SignOutRequest) (*SignOutResponse, *ProviderError)
	GetBalance(ctx context.Context, request GetBalanceRequest) (*GetBalanceResponse, *ProviderError)

	Search(ctx context.Context, request SearchRequest) (*SearchResponse, *ProviderError)
	GetDetails(ctx context.Context, request GetDetailsRequest) (*GetDetailsResponse, *ProviderError)
	GetCancellationPolicy(ctx context.Context, request GetCancellationPolicyRequest) (*GetCancellationPolicyResponse, *ProviderError)
	Provision(ctx context.Context, request ProvisionRequest) (*ProvisionResponse, *ProviderError)
	CreateBooking(ctx context.Context, request CreateBookingRequest) (*CreateBookingResponse, *ProviderError)
	GetBookingSummary(ctx context.Context, request GetBookingSummaryRequest) (*GetBookingSummaryResponse, *ProviderError)
	CheckRefundAmount(ctx context.Context, request CheckRefundAmountRequest) (*CheckRefundAmountResponse, *ProviderError)
	CancelBooking(ctx context.Context, request CancelBookingRequest) (*CancelBookingResponse, *ProviderError)
}

type clientImpl struct {
	config      Config
	httpClient  *client.HTTPClient
	logger      *logger.Logger
	credentials Credentials
}

var _ Client = (*clientImpl)(nil)

// New creates an Orbis Hotel API client.
func New(config Config, log *logger.Logger) (Client, error) {
	if strings.TrimSpace(config.BaseURL) == "" {
		return nil, errors.New("base URL is required")
	}
	if err := config.Credentials.Validate(); err != nil {
		return nil, err
	}
	if log == nil {
		return nil, errors.New("logger is required")
	}
	if config.RetryConfig == nil {
		config.RetryConfig = &client.RetryConfig{
			MaxRetries:        3,
			InitialBackoff:    5 * time.Second,
			MaxBackoff:        15 * time.Second,
			BackoffMultiplier: 2,
		}
	}
	return &clientImpl{
		config: config,
		httpClient: client.NewHTTPClient(client.HTTPConfig{
			BaseURL: strings.TrimRight(config.BaseURL, "/"),
			Retry:   config.RetryConfig,
		}),
		logger:      log,
		credentials: config.Credentials,
	}, nil
}
