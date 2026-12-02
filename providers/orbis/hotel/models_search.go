package hotel

import (
	"encoding/json"
	"strings"
)

// SearchRequest searches hotel availability by destination or hotel code.
type SearchRequest struct {
	Signature string `json:"-" log:"redact"`

	CheckinDate   string `json:"checkin_date"`   // YYYY-MM-DD
	CheckoutDate  string `json:"checkout_date"`  // YYYY-MM-DD
	DestinationID string `json:"destination_id"` // e.g. SG7355
	Adult         int    `json:"adult"`          // 1-9, adult per room
	Child         int    `json:"child"`          // 0-9, child per room
	ChildAges     []int  `json:"child_ages"`
	Room          int    `json:"room"`        // 1..Adult
	Nationality   string `json:"nationality"` // ISO-2 country code
	SearchName    string `json:"search_name,omitempty"`
}

// Validate checks the documented search constraints.
func (r SearchRequest) Validate() error {
	if err := validateSignature(r.Signature); err != nil {
		return err
	}
	return validateStayRequest(
		r.CheckinDate,
		r.CheckoutDate,
		r.DestinationID,
		r.Adult,
		r.Child,
		r.ChildAges,
		r.Room,
		r.Nationality,
	)
}

type SearchResponse struct {
	JSONRPC string       `json:"jsonrpc"`
	Result  SearchResult `json:"result"`

	// Raw is the original JSON-RPC response body. It is not part of the wire
	// format; Search fills it so callers can re-decode exact decimal tokens
	// (for example money strings) without issuing another request. It is nil
	// when the call fails.
	Raw json.RawMessage `json:"-"`
}

type SearchResult struct {
	BasicResult
	Response SearchData `json:"response"`
}

type SearchData struct {
	HotelIDs []Hotel `json:"hotel_ids"`

	// The following lists are documented but empty in every sample, so their
	// element shape is not modelled yet.
	CityIDs        []json.RawMessage `json:"city_ids"`
	CountryIDs     []json.RawMessage `json:"country_ids"`
	DestinationIDs []json.RawMessage `json:"destination_ids"`
	LandmarkIDs    []json.RawMessage `json:"landmark_ids"`
}

// Hotel is the hotel summary returned by search and by the hotel_code field of
// get_details.
type Hotel struct {
	ID             string                      `json:"id"`
	Name           string                      `json:"name"`
	Rating         FlexibleString              `json:"rating"` // string in most responses, but can be a number (for example 0)
	Prices         map[string]HotelVendorPrice `json:"prices"`
	Description    *string                     `json:"description"`
	Location       HotelLocation               `json:"location"`
	Telephone      string                      `json:"telephone"`
	Fax            string                      `json:"fax"`
	Ribbon         string                      `json:"ribbon"`
	Lat            string                      `json:"lat"`
	Long           string                      `json:"long"`
	State          string                      `json:"state"`
	NearByFacility []json.RawMessage           `json:"near_by_facility"`
	Images         []HotelImage                `json:"images"`
	Facilities     []json.RawMessage           `json:"facilities"`
	ExternalCode   map[string][]string         `json:"external_code"`
	ID2            int                         `json:"id2"`
	ComplianceText string                      `json:"compliance_text"`
}

type HotelLocation struct {
	Address     string         `json:"address"`
	City        string         `json:"city"`
	CityCode    string         `json:"city_code"`
	State       string         `json:"state"`
	StateCode   FlexibleString `json:"state_code"`
	CountryCode string         `json:"country_code"`
	Country     FlexibleString `json:"country"`
	Zipcode     FlexibleString `json:"zipcode"` // string, or false when the vendor does not provide one
}

type HotelImage struct {
	URL         string `json:"url"`
	Description string `json:"description"`
}

// HotelVendorPrice is one entry of the search "prices" map, keyed by vendor
// display name (for example "HotelBeds" or "ABC123").
type HotelVendorPrice struct {
	// LastCache is normally a bool but can be a YYYY-MM-DD cache date string or
	// the string "False", so it is kept raw. Use LastCacheDate to interpret it.
	LastCache  json.RawMessage `json:"last_cache"`
	MealType   string          `json:"meal_type"`
	IsWithMeal FlexibleBool    `json:"is_with_meal"`
	Price      FlexibleNumber  `json:"price"`
	Prices     Price           `json:"prices"`
	Currency   string          `json:"currency"`
}

// LastCacheDate reports the cache date and whether the price came from cache.
// The API returns false when the price was searched live, or a YYYY-MM-DD
// string (occasionally the literal string "False") when it came from cache.
func (p HotelVendorPrice) LastCacheDate() (string, bool) {
	if len(p.LastCache) == 0 {
		return "", false
	}

	var asBool bool
	if err := json.Unmarshal(p.LastCache, &asBool); err == nil {
		return "", asBool
	}

	var asString string
	if err := json.Unmarshal(p.LastCache, &asString); err == nil {
		trimmed := strings.TrimSpace(asString)
		if trimmed == "" || strings.EqualFold(trimmed, "false") {
			return "", false
		}
		return trimmed, true
	}

	return "", false
}
