//go:build integration

package hotel

// Live integration tests for the Orbis Hotel API.
//
// They are excluded from normal builds by the "integration" build tag and are
// meant to be run manually against the Orbis development environment:
//
//	export ORBIS_USER=...
//	export ORBIS_PASSWORD=...
//	export ORBIS_API_KEY=...
//	go test -tags=integration ./providers/orbis/hotel -run TestOrbisHotelLive -v -timeout 10m
//
// The test proxies every SDK request through a local recorder so the exact
// provider payloads are dumped to disk. That is how the still-unverified
// shapes (booked response, prices_group_name, destination lists) are meant to
// be confirmed. Credentials and the session signature are redacted from dumps.

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/TixiaOTA/tixia-pkg/logger"
)

const (
	defaultLiveBaseURL = "https://apiinternal.orbisway.com"
	defaultDumpRoot    = "/tmp/orbis-hotel-live"
	liveHTTPTimeout    = 150 * time.Second
)

// liveBookingFixtureJSON provides default passenger/contact data for the
// booking step. Override it with the ORBIS_*_JSON environment variables when
// the dev API needs different identities.
//
//go:embed testdata/live_booking.json
var liveBookingFixtureJSON []byte

type liveBookingFixture struct {
	Passengers []BookedPassenger `json:"passengers"`
	Contact    []BookedContact   `json:"contact"`
	Booker     BookedContact     `json:"booker"`
}

func loadLiveBookingFixture(t *testing.T) liveBookingFixture {
	t.Helper()

	var fixture liveBookingFixture
	if err := json.Unmarshal(liveBookingFixtureJSON, &fixture); err != nil {
		t.Fatalf("testdata/live_booking.json is invalid: %v", err)
	}
	return fixture
}

type liveConfig struct {
	baseURL     string
	user        string
	password    string
	apiKey      string
	dumpDir     string
	destination string
	hotelID     string
	checkin     string
	checkout    string
	adult       int
	child       int
	room        int
	nationality string

	enableBooking bool
	strictBooked  bool
	passengers    []BookedPassenger
	contact       []BookedContact
	booker        BookedContact
	specialReq    string
	kwargs        map[string]string

	orderNumber string
	issuedName  string
	provider    string
}

func TestOrbisHotelLive(t *testing.T) {
	cfg := loadLiveConfig(t)

	if err := os.MkdirAll(cfg.dumpDir, 0o700); err != nil {
		t.Fatalf("create dump dir %s: %v", cfg.dumpDir, err)
	}

	recorder := newRecordingProxy(cfg.baseURL, cfg.dumpDir)
	t.Cleanup(func() {
		recorder.Close()
		recorder.Summary(t)
	})

	log := logger.New(logger.Config{
		Level:       "info",
		JSONOutput:  false,
		Environment: "development",
	})

	client, err := New(Config{
		BaseURL: recorder.URL(),
		Credentials: Credentials{
			User:     cfg.user,
			Password: cfg.password,
			APIKey:   cfg.apiKey,
		},
	}, log)
	if err != nil {
		t.Fatalf("create client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()

	runLiveFlow(t, ctx, client, cfg)
}

func runLiveFlow(t *testing.T, ctx context.Context, client Client, cfg liveConfig) {
	t.Helper()

	// --------------------------------- SESSION ---------------------------------

	signIn, providerErr := client.SignIn(ctx)
	requireProviderOK(t, "signin", providerErr)
	signature := signIn.Result.Response.Signature
	t.Logf("signin ok: signature acquired (valid for 20 minutes)")

	// Best-effort cleanup: invalidate the session when the flow finishes, even
	// on failure. The signature expires after 20 minutes anyway.
	defer func() {
		if _, signOutErr := client.SignOut(ctx, SignOutRequest{Signature: signature}); signOutErr != nil {
			t.Logf("signout failed (session may already be expired): %v", signOutErr)
			return
		}
		t.Logf("signout ok: signature invalidated")
	}()

	balance, providerErr := client.GetBalance(ctx, GetBalanceRequest{Signature: signature})
	requireProviderOK(t, "get_balance", providerErr)
	t.Logf(
		"get_balance ok: balance=%v credit_limit=%v currency=%s",
		float64(balance.Result.Response.Balance),
		float64(balance.Result.Response.CreditLimit),
		balance.Result.Response.Currency,
	)

	// --------------------------------- SEARCH ----------------------------------

	searchReq := SearchRequest{
		Signature:     signature,
		CheckinDate:   cfg.checkin,
		CheckoutDate:  cfg.checkout,
		DestinationID: cfg.destination,
		Adult:         cfg.adult,
		Child:         cfg.child,
		ChildAges:     []int{},
		Room:          cfg.room,
		Nationality:   cfg.nationality,
	}
	searchResp, providerErr := client.Search(ctx, searchReq)
	requireProviderOK(t, "search", providerErr)

	searchData := searchResp.Result.Response
	t.Logf(
		"search ok: hotels=%d city_ids=%d country_ids=%d destination_ids=%d landmark_ids=%d",
		len(searchData.HotelIDs),
		len(searchData.CityIDs),
		len(searchData.CountryIDs),
		len(searchData.DestinationIDs),
		len(searchData.LandmarkIDs),
	)
	logRawSamples(t, "search.destination_ids", searchData.DestinationIDs, 3)
	logRawSamples(t, "search.city_ids", searchData.CityIDs, 3)

	if len(searchData.HotelIDs) == 0 {
		t.Fatalf("search returned no hotels for destination %q", cfg.destination)
	}

	hotel, found := pickHotel(searchData.HotelIDs, cfg.hotelID)
	if !found {
		t.Fatalf("hotel_id %q not found in %d search result(s)", cfg.hotelID, len(searchData.HotelIDs))
	}
	t.Logf("selected hotel: id=%s name=%q rating=%s vendors=%d", hotel.ID, hotel.Name, hotel.Rating, len(hotel.Prices))

	searchPrice, found := firstSearchPrice(hotel)
	if !found {
		t.Fatalf("hotel %s has no vendor price with a price_code", hotel.ID)
	}
	t.Logf("search price: code=%q provider=%q meal=%q total=%v %s", searchPrice.PriceCode, searchPrice.Provider, searchPrice.MealType, float64(searchPrice.PriceTotal), searchPrice.Currency)

	// --------------------------------- DETAILS ---------------------------------

	detailsReq := GetDetailsRequest{
		Signature:     signature,
		CheckinDate:   cfg.checkin,
		CheckoutDate:  cfg.checkout,
		DestinationID: cfg.destination,
		HotelID:       hotel.ID,
		Adult:         cfg.adult,
		Child:         cfg.child,
		ChildAges:     []int{},
		Room:          cfg.room,
		Nationality:   cfg.nationality,
	}
	detailsResp, providerErr := client.GetDetails(ctx, detailsReq)
	requireProviderOK(t, "get_details", providerErr)

	detailsData := detailsResp.Result.Response
	t.Logf("get_details ok: prices=%d prices_group_name_keys=%d", len(detailsData.Prices), len(detailsData.PricesGroupName))
	for name, group := range detailsData.PricesGroupName {
		t.Logf("prices_group_name[%q] = %s", name, truncateRaw(group, 1200))
		break
	}
	if len(detailsData.PricesGroupName) > 0 {
		keys := make([]string, 0, len(detailsData.PricesGroupName))
		for name := range detailsData.PricesGroupName {
			keys = append(keys, name)
		}
		t.Logf("prices_group_name first keys: %v", keys[:min(len(keys), 5)])
	}

	price, found := pickDetailPrice(detailsData.Prices)
	if !found {
		t.Fatalf("get_details returned no bookable price for hotel %s", hotel.ID)
	}
	t.Logf("detail price: code=%q provider=%q availability=%q total=%v %s", price.PriceCode, price.Provider, price.Availability, float64(price.PriceTotal), price.Currency)

	// ------------------------------ CANCELLATION --------------------------------

	policyResp, providerErr := client.GetCancellationPolicy(ctx, GetCancellationPolicyRequest{
		Signature: signature,
		HotelCode: hotel.ID,
		PriceCode: price.PriceCode,
	})
	requireProviderOK(t, "get_cancellation_policy", providerErr)
	t.Logf(
		"get_cancellation_policy ok: hotel=%q policies=%d price_total=%v provider=%s",
		policyResp.Result.Response.HotelName,
		len(policyResp.Result.Response.Policies),
		float64(policyResp.Result.Response.PriceTotal),
		policyResp.Result.Response.Provider,
	)
	for _, policy := range policyResp.Result.Response.Policies {
		t.Logf("policy: date=%q from=%q charge_type=%q rate=%v received=%v cancellable=%v text=%q",
			policy.Date, policy.FromDate, policy.ChargeType, float64(policy.ChargeRate), float64(policy.ReceivedAmount), bool(policy.CanCancel), policy.CancellationString)
	}

	// -------------------------------- PROVISION ---------------------------------

	provisionResp, providerErr := client.Provision(ctx, ProvisionRequest{
		Signature: signature,
		HotelCode: hotel.ID,
		PriceCode: price.PriceCode,
		Provider:  price.Provider,
	})
	requireProviderOK(t, "provision", providerErr)

	provisioned := provisionResp.Result.Response
	t.Logf(
		"provision ok: price_code %q -> %q provider=%q category=%q availability=%q total=%v %s",
		price.PriceCode,
		provisioned.PriceCode,
		provisioned.Provider,
		provisioned.ProviderCategory,
		provisioned.Availability,
		float64(provisioned.PriceTotal),
		provisioned.Currency,
	)
	if provisioned.PriceCode == "" {
		t.Fatalf("provision returned an empty price_code")
	}
	if provisioned.PriceCode == price.PriceCode {
		t.Logf("NOTE: provision returned the same price_code as get_details; the documented rotation was not observed")
	}

	// ------------------- EXISTING BOOKING (summary only) ------------------------

	if cfg.orderNumber != "" && cfg.issuedName != "" && cfg.provider != "" {
		t.Logf("using ORBIS_ORDER_NUMBER to verify an existing booking")
		runSummaryAndRefund(t, ctx, client, signature, cfg.orderNumber, cfg.issuedName, cfg.provider)
	}

	// --------------------------------- BOOKING ----------------------------------

	if !cfg.enableBooking {
		t.Logf("booking skipped: set ORBIS_ENABLE_BOOKING=1 to create a real reservation")
		return
	}

	if len(cfg.passengers) == 0 || len(cfg.contact) == 0 {
		t.Fatalf("booking data is empty: edit testdata/live_booking.json or set ORBIS_PASSENGERS_JSON and ORBIS_CONTACT_JSON")
	}

	expectedPax := cfg.adult + cfg.child
	if len(cfg.passengers) != expectedPax {
		t.Fatalf(
			"testdata/live_booking.json has %d passenger(s), but this search has %d adult + %d child = %d; edit the fixture or set ORBIS_PASSENGERS_JSON",
			len(cfg.passengers), cfg.adult, cfg.child, expectedPax,
		)
	}

	t.Logf("booking data: %d passenger(s), %d contact(s)", len(cfg.passengers), len(cfg.contact))
	t.Logf("WARNING: creating a REAL reservation with provisioned price_code=%q", provisioned.PriceCode)

	bookingResp, providerErr := client.CreateBooking(ctx, CreateBookingRequest{
		Signature:      signature,
		HotelCode:      hotel.ID,
		PriceCodes:     provisioned.PriceCode,
		Passengers:     cfg.passengers,
		Contact:        cfg.contact,
		Booker:         cfg.booker,
		SpecialRequest: cfg.specialReq,
		Kwargs:         cfg.kwargs,
	})
	requireProviderOK(t, "booked", providerErr)

	raw, _ := json.MarshalIndent(bookingResp.Result.Response.Raw, "", "  ")
	t.Logf("booked raw response:\n%s", raw)

	orderNumber := firstNonEmpty(
		bookingResp.Result.Response.OrderNumber,
		bookedString(bookingResp.Result.Response.Raw, "order_number", "order_no", "reservation_number", "booking_code", "book_id"),
	)
	pnr := firstNonEmpty(
		bookingResp.Result.Response.PNR,
		bookedString(bookingResp.Result.Response.Raw, "pnr", "issued_name", "vendor_booking_code", "prov_booking_code"),
	)
	state := firstNonEmpty(
		bookingResp.Result.Response.State,
		bookedString(bookingResp.Result.Response.Raw, "state", "status"),
	)
	t.Logf("booked: order_number=%q pnr=%q state=%q", orderNumber, pnr, state)

	if orderNumber == "" || pnr == "" {
		message := "PENDING: booked did not expose order_number and pnr; inspect the dump and then implement verifyBookedResponse"
		if cfg.strictBooked {
			t.Fatalf("%s (ORBIS_STRICT_BOOKED=1)", message)
		}
		t.Logf("%s", message)
		return
	}

	bookingProvider := firstNonEmpty(provisioned.Provider, price.Provider, cfg.provider)
	runSummaryAndRefund(t, ctx, client, signature, orderNumber, pnr, bookingProvider)
}

func runSummaryAndRefund(t *testing.T, ctx context.Context, client Client, signature, orderNumber, issuedName, provider string) {
	t.Helper()

	summaryResp, providerErr := client.GetBookingSummary(ctx, GetBookingSummaryRequest{
		Signature:   signature,
		OrderNumber: orderNumber,
		IssuedName:  issuedName,
		Provider:    provider,
	})
	requireProviderOK(t, "get_summary_booking", providerErr)

	summary := summaryResp.Result.Response
	t.Logf(
		"get_summary_booking ok: order=%s pnr=%s state=%s hotel=%q rooms=%d provider_bookings=%d total=%v %s",
		summary.OrderNumber,
		summary.PNR,
		summary.State,
		summary.HotelName,
		summary.RoomCount,
		len(summary.ProviderBookings),
		float64(summary.Total),
		summary.Currency,
	)

	refundResp, providerErr := client.CheckRefundAmount(ctx, CheckRefundAmountRequest{
		Signature:   signature,
		OrderNumber: orderNumber,
		IssuedName:  issuedName,
		Provider:    provider,
	})
	if providerErr != nil {
		t.Logf("check_refund_amount failed (may be non-refundable or not issued): %v", providerErr)
		return
	}

	refund := refundResp.Result.Response
	t.Logf(
		"check_refund_amount ok: amount=%v %s fees=%d policy_lines=%d",
		float64(refund.RefundAmount),
		refund.Provider,
		len(refund.RefundFee),
		len(refund.CancellationPolicy),
	)
	for _, fee := range refund.RefundFee {
		t.Logf(
			"refund fee: pnr=%s received=%v charge_type=%s rate=%v status=%s refund_code=%s",
			fee.PNR,
			float64(fee.ReceivedAmount),
			fee.ChargeType,
			float64(fee.ChargeRate),
			fee.Status,
			fee.RefundCode,
		)
	}
}

// --------------------------------- HELPERS ---------------------------------

func loadLiveConfig(t *testing.T) liveConfig {
	t.Helper()

	cfg := liveConfig{
		baseURL:       strings.TrimRight(liveEnv("ORBIS_BASE_URL", defaultLiveBaseURL), "/"),
		user:          os.Getenv("ORBIS_USER"),
		password:      os.Getenv("ORBIS_PASSWORD"),
		apiKey:        os.Getenv("ORBIS_API_KEY"),
		destination:   liveEnv("ORBIS_DESTINATION_ID", "SG7355"),
		hotelID:       os.Getenv("ORBIS_HOTEL_ID"),
		checkin:       liveEnv("ORBIS_CHECKIN_DATE", time.Now().AddDate(0, 0, 30).Format("2006-01-02")),
		checkout:      liveEnv("ORBIS_CHECKOUT_DATE", time.Now().AddDate(0, 0, 32).Format("2006-01-02")),
		adult:         liveInt("ORBIS_ADULT", 2),
		child:         liveInt("ORBIS_CHILD", 0),
		room:          liveInt("ORBIS_ROOM", 1),
		nationality:   liveEnv("ORBIS_NATIONALITY", "SG"),
		enableBooking: liveBool("ORBIS_ENABLE_BOOKING"),
		strictBooked:  liveBool("ORBIS_STRICT_BOOKED"),
		specialReq:    os.Getenv("ORBIS_SPECIAL_REQUEST"),
		orderNumber:   os.Getenv("ORBIS_ORDER_NUMBER"),
		issuedName:    os.Getenv("ORBIS_ISSUED_NAME"),
		provider:      os.Getenv("ORBIS_PROVIDER"),
		dumpDir:       liveEnv("ORBIS_DUMP_DIR", filepath.Join(defaultDumpRoot, time.Now().Format("20060102-150405"))),
	}

	if cfg.user == "" || cfg.password == "" || cfg.apiKey == "" {
		t.Skip("live test skipped: set ORBIS_USER, ORBIS_PASSWORD, and ORBIS_API_KEY")
	}

	// Default booking identities come from testdata/live_booking.json; the
	// environment variables below override them.
	fixture := loadLiveBookingFixture(t)
	cfg.passengers = fixture.Passengers
	cfg.contact = fixture.Contact
	cfg.booker = fixture.Booker

	if raw := os.Getenv("ORBIS_PASSENGERS_JSON"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &cfg.passengers); err != nil {
			t.Fatalf("ORBIS_PASSENGERS_JSON is invalid: %v", err)
		}
	}
	if raw := os.Getenv("ORBIS_CONTACT_JSON"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &cfg.contact); err != nil {
			t.Fatalf("ORBIS_CONTACT_JSON is invalid: %v", err)
		}
	}
	if raw := os.Getenv("ORBIS_BOOKER_JSON"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &cfg.booker); err != nil {
			t.Fatalf("ORBIS_BOOKER_JSON is invalid: %v", err)
		}
	}
	if raw := os.Getenv("ORBIS_BOOKING_KWARGS_JSON"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &cfg.kwargs); err != nil {
			t.Fatalf("ORBIS_BOOKING_KWARGS_JSON is invalid: %v", err)
		}
	}
	if cfg.enableBooking && cfg.booker.Email == "" && len(cfg.contact) > 0 {
		cfg.booker = cfg.contact[0]
	}

	return cfg
}

func liveEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func liveBool(key string) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return false
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}
	return parsed
}

func liveInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func requireProviderOK(t *testing.T, operation string, providerErr *ProviderError) {
	t.Helper()
	if providerErr != nil {
		t.Fatalf("%s failed: %v", operation, providerErr)
	}
}

func pickHotel(hotels []Hotel, wantedID string) (Hotel, bool) {
	if wantedID != "" {
		for _, hotel := range hotels {
			if hotel.ID == wantedID {
				return hotel, true
			}
		}
		return Hotel{}, false
	}
	for _, hotel := range hotels {
		if len(hotel.Prices) > 0 {
			return hotel, true
		}
	}
	return Hotel{}, false
}

func firstSearchPrice(hotel Hotel) (Price, bool) {
	for _, vendor := range hotel.Prices {
		if vendor.Prices.PriceCode != "" {
			return vendor.Prices, true
		}
	}
	return Price{}, false
}

func pickDetailPrice(prices []Price) (Price, bool) {
	for _, price := range prices {
		if price.PriceCode != "" && price.Provider != "" && strings.EqualFold(price.Availability, "available") {
			return price, true
		}
	}
	for _, price := range prices {
		if price.PriceCode != "" && price.Provider != "" {
			return price, true
		}
	}
	return Price{}, false
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

// bookedString extracts a scalar from the untyped booked response. Numeric and
// string values are supported because the real shape is still unknown.
func bookedString(raw map[string]json.RawMessage, keys ...string) string {
	for _, key := range keys {
		value, ok := raw[key]
		if !ok || len(value) == 0 || string(value) == "null" {
			continue
		}

		var asString string
		if err := json.Unmarshal(value, &asString); err == nil {
			return strings.TrimSpace(asString)
		}

		var asNumber json.Number
		if err := json.Unmarshal(value, &asNumber); err == nil {
			return asNumber.String()
		}
	}
	return ""
}

func logRawSamples(t *testing.T, label string, values []json.RawMessage, limit int) {
	t.Helper()
	for i, value := range values {
		if i >= limit {
			return
		}
		t.Logf("%s[%d] = %s", label, i, truncateRaw(value, 400))
	}
}

func truncateRaw(raw json.RawMessage, limit int) string {
	text := string(raw)
	if len(text) <= limit {
		return text
	}
	return text[:limit] + "...(truncated)"
}

// ----------------------------- RECORDING PROXY -----------------------------

type liveExchange struct {
	Seq      int
	Action   string
	Path     string
	Status   int
	FileName string
}

type recordingProxy struct {
	upstream  string
	dumpDir   string
	http      *http.Client
	server    *httptest.Server
	mu        sync.Mutex
	seq       int
	signature string
	exchanges []liveExchange
}

func newRecordingProxy(upstream, dumpDir string) *recordingProxy {
	proxy := &recordingProxy{
		upstream: strings.TrimRight(upstream, "/"),
		dumpDir:  dumpDir,
		http:     &http.Client{Timeout: liveHTTPTimeout},
	}
	proxy.server = httptest.NewServer(http.HandlerFunc(proxy.handle))
	return proxy
}

func (p *recordingProxy) URL() string {
	return p.server.URL
}

func (p *recordingProxy) Close() {
	p.server.Close()
}

func (p *recordingProxy) Summary(t *testing.T) {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()

	t.Logf("live response dumps: %s", p.dumpDir)
	for _, exchange := range p.exchanges {
		t.Logf("  #%03d %-24s %-18s HTTP %d -> %s", exchange.Seq, exchange.Action, exchange.Path, exchange.Status, exchange.FileName)
	}
}

func (p *recordingProxy) handle(w http.ResponseWriter, r *http.Request) {
	requestBody, _ := io.ReadAll(r.Body)

	target := p.upstream + r.URL.Path
	upstreamReq, err := http.NewRequestWithContext(r.Context(), r.Method, target, bytes.NewReader(requestBody))
	if err != nil {
		http.Error(w, fmt.Sprintf("build upstream request: %v", err), http.StatusBadGateway)
		return
	}
	upstreamReq.Header = cloneHeaders(r.Header)

	upstreamResp, err := p.http.Do(upstreamReq)
	if err != nil {
		http.Error(w, fmt.Sprintf("upstream request: %v", err), http.StatusBadGateway)
		return
	}
	defer upstreamResp.Body.Close()

	responseBody, _ := io.ReadAll(upstreamResp.Body)

	for key, values := range upstreamResp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.WriteHeader(upstreamResp.StatusCode)
	_, _ = w.Write(responseBody)

	p.record(r.Header.Get("action"), r.URL.Path, upstreamResp.StatusCode, requestBody, responseBody)
}

func (p *recordingProxy) record(action, path string, status int, requestBody, responseBody []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.seq++
	seq := p.seq

	if action == string(ActionSignIn) {
		var envelope struct {
			Result struct {
				Response struct {
					Signature string `json:"signature"`
				} `json:"response"`
			} `json:"result"`
		}
		if err := json.Unmarshal(responseBody, &envelope); err == nil {
			p.signature = envelope.Result.Response.Signature
		}
	}

	requestDump := p.redactRequest(action, requestBody)
	responseDump := p.redact(responseBody)

	fileName := fmt.Sprintf("%03d_%s.json", seq, safeFilePart(action))
	payload := map[string]any{
		"seq":      seq,
		"action":   action,
		"path":     path,
		"status":   status,
		"request":  asRawOrString(requestDump),
		"response": asRawOrString(responseDump),
	}
	encoded, err := marshalIndentNoEscape(payload)
	if err == nil {
		_ = os.WriteFile(filepath.Join(p.dumpDir, fileName), append(encoded, '\n'), 0o600)
	}

	p.exchanges = append(p.exchanges, liveExchange{
		Seq:      seq,
		Action:   action,
		Path:     path,
		Status:   status,
		FileName: fileName,
	})
}

func (p *recordingProxy) redactRequest(action string, body []byte) []byte {
	if action == string(ActionSignIn) {
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err == nil {
			for _, key := range []string{"user", "password", "api_key"} {
				if _, ok := payload[key]; ok {
					payload[key] = "<redacted>"
				}
			}
			if encoded, err := marshalNoEscape(payload); err == nil {
				return encoded
			}
		}
	}
	return p.redact(body)
}

func (p *recordingProxy) redact(body []byte) []byte {
	if p.signature == "" {
		return body
	}
	return bytes.ReplaceAll(body, []byte(p.signature), []byte("<redacted-signature>"))
}

func cloneHeaders(source http.Header) http.Header {
	headers := source.Clone()
	for _, key := range []string{
		"Connection",
		"Proxy-Connection",
		"Keep-Alive",
		"Proxy-Authenticate",
		"Proxy-Authorization",
		"Te",
		"Trailer",
		"Transfer-Encoding",
		"Upgrade",
	} {
		headers.Del(key)
	}
	return headers
}

func asRawOrString(body []byte) any {
	if json.Valid(body) {
		return json.RawMessage(body)
	}
	return string(body)
}

// marshalIndentNoEscape keeps the dumps readable: the default encoder escapes
// <, >, and & as \u003c, \u003e, and \u0026, which hides the redaction markers.
func marshalIndentNoEscape(value any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func marshalNoEscape(value any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buffer.Bytes(), "\n"), nil
}

func safeFilePart(value string) string {
	var builder strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
			builder.WriteRune(r)
		default:
			builder.WriteByte('_')
		}
	}
	if builder.Len() == 0 {
		return "unknown"
	}
	return builder.String()
}

// TestRecordingProxyRedactsSignIn keeps the dump safety net verifiable without
// live credentials: the proxy must never persist credentials or the session
// signature, even though the client still receives the real response.
func TestRecordingProxyRedactsSignIn(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":null,"result":{"error_code":0,"error_msg":"","response":{"signature":"secret-signature"}}}`)
	}))
	defer upstream.Close()

	dir := t.TempDir()
	proxy := newRecordingProxy(upstream.URL, dir)
	defer proxy.Close()

	request, err := http.NewRequest(
		http.MethodPost,
		proxy.URL()+"/session",
		strings.NewReader(`{"user":"test-user","password":"test-password","api_key":"test-api-key"}`),
	)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	request.Header.Set("action", string(ActionSignIn))

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("call proxy: %v", err)
	}
	body, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()

	if !strings.Contains(string(body), "secret-signature") {
		t.Fatalf("proxy altered the live response: %s", body)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dump dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 dump file, got %d", len(entries))
	}

	dump, err := os.ReadFile(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatalf("read dump: %v", err)
	}
	for _, forbidden := range []string{"test-password", "test-api-key", "secret-signature"} {
		if strings.Contains(string(dump), forbidden) {
			t.Errorf("dump leaked %q: %s", forbidden, dump)
		}
	}
	for _, expected := range []string{"<redacted>", "<redacted-signature>"} {
		if !strings.Contains(string(dump), expected) {
			t.Errorf("dump is missing %q: %s", expected, dump)
		}
	}
}

func TestBookedString(t *testing.T) {
	raw := map[string]json.RawMessage{
		"order_number": json.RawMessage(`12345`),
		"pnr":          json.RawMessage(`"ABC123"`),
		"state":        json.RawMessage(`null`),
	}

	if got := bookedString(raw, "order_number"); got != "12345" {
		t.Errorf("numeric order_number: got %q", got)
	}
	if got := bookedString(raw, "pnr"); got != "ABC123" {
		t.Errorf("string pnr: got %q", got)
	}
	if got := bookedString(raw, "state", "missing"); got != "" {
		t.Errorf("null state: got %q", got)
	}
	if got := bookedString(raw, "missing"); got != "" {
		t.Errorf("missing key: got %q", got)
	}
}

// TestLiveBookingFixture guards the default booking identities used when the
// ORBIS_*_JSON variables are not set.
func TestLiveBookingFixture(t *testing.T) {
	fixture := loadLiveBookingFixture(t)

	if len(fixture.Passengers) != 2 {
		t.Fatalf("expected 2 default passengers, got %d", len(fixture.Passengers))
	}
	for i, passenger := range fixture.Passengers {
		if passenger.PaxType != PaxTypeAdult {
			t.Errorf("passenger %d must be %s: %+v", i, PaxTypeAdult, passenger)
		}
		if passenger.FirstName == "" || passenger.LastName == "" || passenger.NationalityCode == "" {
			t.Errorf("passenger %d is incomplete: %+v", i, passenger)
		}
	}

	if len(fixture.Contact) != 1 {
		t.Fatalf("expected 1 default contact, got %d", len(fixture.Contact))
	}
	if fixture.Contact[0].Email == "" || fixture.Contact[0].Mobile == "" {
		t.Errorf("contact is incomplete: %+v", fixture.Contact[0])
	}
	if fixture.Booker.Email != fixture.Contact[0].Email {
		t.Errorf("booker should default to the contact: %+v", fixture.Booker)
	}
}
