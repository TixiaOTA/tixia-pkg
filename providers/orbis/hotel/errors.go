package hotel

import "fmt"

// ErrorCode is a provider-specific error code returned in result.error_code.
type ErrorCode int

const (
	// ErrorInvalidInput is not an Orbis error code; used for client-side validation failures.
	ErrorInvalidInput ErrorCode = 400

	// ErrorInternal is not an Orbis error code; used for client-side or transport failures.
	ErrorInternal ErrorCode = 500

	// ErrorSuccess indicates the provider call succeeded.
	ErrorSuccess ErrorCode = 0

	InvalidActionType         ErrorCode = 4001
	ErrorValidatingCredential ErrorCode = 4002
	SessionExpired            ErrorCode = 4003
	PermissionDenied          ErrorCode = 4004
	ProviderUnavailable       ErrorCode = 4005
	PriceChanged              ErrorCode = 4006
	MissingRequirements       ErrorCode = 4011
	DuplicateSession          ErrorCode = 4012
	DataValidationError       ErrorCode = 4013
	AlreadyCalledFunction     ErrorCode = 4014
	FailedToGetBooking        ErrorCode = 4017
	AccessRestriction         ErrorCode = 4018
	FailedToReissue           ErrorCode = 4019
	CancelBookingFailed       ErrorCode = 4022
	ReservationNotFound       ErrorCode = 4023
	VendorSessionExpired      ErrorCode = 4024
	NotEnoughVendorBalance    ErrorCode = 4027
	FailedIssued              ErrorCode = 4029
	UserBanned                ErrorCode = 4030
	FailedTransaction         ErrorCode = 4032
	FailedToExecutePayment    ErrorCode = 4033
	CancelNotAvailable        ErrorCode = 4043
	SplitNotAvailable         ErrorCode = 4044
)

// ProviderError represents an Orbis application or transport error.
type ProviderError struct {
	Code    ErrorCode
	Message string
}

// Error implements the error interface.
func (e *ProviderError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("Orbis hotel error (code %d): %s", e.Code, e.Message)
}

func newProviderError(code ErrorCode, message string) *ProviderError {
	return &ProviderError{Code: code, Message: message}
}
