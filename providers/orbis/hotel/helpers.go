package hotel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/TixiaOTA/tixia-pkg/http/client"
	"github.com/TixiaOTA/tixia-pkg/logger"
	otelpkg "github.com/TixiaOTA/tixia-pkg/otel"
	"go.uber.org/zap"
)

const maxErrorBodyBytes = 4 * 1024

// sendRequest posts a JSON body with the shared Orbis headers. Callers own the
// response body and must close it (decodeResponse does).
func (c *clientImpl) sendRequest(ctx context.Context, req any, path string, extraHeaders map[string]string, options client.RequestOptions) (*http.Response, error) {
	ctx, span, spanID := otelpkg.StartSpanWithID(ctx, "provider", "orbis/hotel", "sendRequest")
	defer span.End()

	headers := map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
	}
	maps.Copy(headers, extraHeaders)

	post := client.PostJSONRequest{
		Path:    path,
		Body:    req,
		Headers: &headers,
		Options: &options,
	}

	httpResp, err := c.httpClient.PostJSON(ctx, post)
	if err != nil {
		sanitizedReq, _ := logger.Sanitize(req)
		c.logger.WithTrace(ctx, spanID).Error("Error sending Orbis hotel request",
			zap.Any("request", sanitizedReq),
			zap.Any("error", err),
		)
		return nil, err
	}

	// Buffer enough of a non-200 body to make the failure diagnosable without
	// dumping an unbounded HTML error page into logs or errors.
	if httpResp.StatusCode != http.StatusOK {
		defer httpResp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
		return nil, fmt.Errorf("orbis hotel HTTP status %d: %s", httpResp.StatusCode, strings.TrimSpace(string(body)))
	}

	return httpResp, nil
}

// decodeResponse reads and closes the body, then parses provider errors or data.
func decodeResponse(resp *http.Response, destination any) *ProviderError {
	return decodeResponseWithRaw(resp, destination, nil)
}

// decodeResponseWithRaw reads the body once, parses provider errors or data,
// and copies the original body into raw once the decode succeeds. Raw is left
// untouched on a read error, provider error, or invalid payload, so a failed
// call never exposes a body that looks like a successful response. raw may be
// nil when the caller does not need the original body.
func decodeResponseWithRaw(resp *http.Response, destination any, raw *json.RawMessage) *ProviderError {
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return newProviderError(ErrorInternal, fmt.Sprintf("read Orbis response: %v", err))
	}
	if providerErr := parseResponseBody(body, destination); providerErr != nil {
		return providerErr
	}
	if raw != nil {
		*raw = body
	}
	return nil
}

// parseResponseBody decodes the Orbis JSON-RPC envelope. A non-zero
// error_code or any non-empty error_msg is treated as a provider error, even
// when the HTTP status is 200.
func parseResponseBody(body []byte, destination any) *ProviderError {
	var status struct {
		Result BasicResult `json:"result"`
	}
	if err := json.Unmarshal(body, &status); err != nil {
		return newProviderError(ErrorInternal, fmt.Sprintf("invalid Orbis response: %v", err))
	}
	if status.Result.ErrorCode != ErrorSuccess || status.Result.ErrorMsg != "" {
		return newProviderError(status.Result.ErrorCode, status.Result.ErrorMsg)
	}
	if err := json.Unmarshal(body, destination); err != nil {
		return newProviderError(ErrorInternal, fmt.Sprintf("invalid Orbis payload: %v", err))
	}
	return nil
}

func validateSignature(signature string) error {
	if strings.TrimSpace(signature) == "" {
		return fmt.Errorf("signature is required")
	}
	return nil
}

func errEmpty(field string) error {
	return fmt.Errorf("%s is required", field)
}

func validateDate(field, value string) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, errEmpty(field)
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s must be YYYY-MM-DD: %w", field, err)
	}
	return parsed, nil
}

// validateStayRequest applies the constraints shared by search, get_details,
// and the optional booking search_data payload.
func validateStayRequest(checkinDate, checkoutDate, destinationID string, adult, child int, childAges []int, room int, nationality string) error {
	checkin, err := validateDate("checkin_date", checkinDate)
	if err != nil {
		return err
	}
	checkout, err := validateDate("checkout_date", checkoutDate)
	if err != nil {
		return err
	}
	if !checkout.After(checkin) {
		return fmt.Errorf("checkout_date must be after checkin_date")
	}
	if strings.TrimSpace(destinationID) == "" {
		return errEmpty("destination_id")
	}
	if adult < 1 || adult > 9 {
		return fmt.Errorf("adult must be between 1 and 9")
	}
	if child < 0 || child > 9 {
		return fmt.Errorf("child must be between 0 and 9")
	}
	if len(childAges) != child {
		return fmt.Errorf("child_ages must contain exactly %d age(s)", child)
	}
	if room < 1 || room > adult {
		return fmt.Errorf("room must be between 1 and adult (%d)", adult)
	}
	if !isTwoLetterCode(nationality) {
		return fmt.Errorf("nationality must be a 2 letter country code")
	}
	return nil
}

func isTwoLetterCode(value string) bool {
	if len(value) != 2 {
		return false
	}
	for _, r := range value {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

func validateRefundableBooking(orderNumber, issuedName, provider string) error {
	if strings.TrimSpace(orderNumber) == "" {
		return errEmpty("order_number")
	}
	if strings.TrimSpace(issuedName) == "" {
		return errEmpty("issued_name")
	}
	if strings.TrimSpace(provider) == "" {
		return errEmpty("provider")
	}
	return nil
}
