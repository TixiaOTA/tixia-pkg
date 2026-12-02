package hotel

import "encoding/json"

// GetDetailsRequest is a search by hotel code. It carries the same stay
// parameters as SearchRequest plus hotel_id.
type GetDetailsRequest struct {
	Signature string `json:"-" log:"redact"`

	CheckinDate   string `json:"checkin_date"`
	CheckoutDate  string `json:"checkout_date"`
	DestinationID string `json:"destination_id"`
	HotelID       string `json:"hotel_id"`
	Adult         int    `json:"adult"`
	Child         int    `json:"child"`
	ChildAges     []int  `json:"child_ages"`
	Room          int    `json:"room"`
	Nationality   string `json:"nationality"`
	SearchName    string `json:"search_name,omitempty"`
}

// Validate checks the documented detail-search constraints.
func (r GetDetailsRequest) Validate() error {
	if err := validateSignature(r.Signature); err != nil {
		return err
	}
	if err := validateStayRequest(
		r.CheckinDate,
		r.CheckoutDate,
		r.DestinationID,
		r.Adult,
		r.Child,
		r.ChildAges,
		r.Room,
		r.Nationality,
	); err != nil {
		return err
	}
	if r.HotelID == "" {
		return errEmpty("hotel_id")
	}
	return nil
}

type GetDetailsResponse struct {
	JSONRPC string           `json:"jsonrpc"`
	Result  GetDetailsResult `json:"result"`

	// Raw is the original JSON-RPC response body. It is not part of the wire
	// format; GetDetails fills it so callers can re-decode exact decimal
	// tokens (for example money strings) without issuing another request. It
	// is nil when the call fails.
	Raw json.RawMessage `json:"-"`
}

type GetDetailsResult struct {
	BasicResult
	Response GetDetailsData `json:"response"`
}

type GetDetailsData struct {
	// Request echoes the search parameters, including hotel_id.
	Request GetDetailsRequest `json:"request"`

	// Prices is a flat array here, unlike the vendor-keyed map in search.
	Prices    []Price `json:"prices"`
	HotelCode Hotel   `json:"hotel_code"`

	// PricesGroupName groups prices by room package name. Its exact shape is
	// unknown (`{...}` in the specification), so it is retained raw until the
	// live API is inspected.
	PricesGroupName map[string]json.RawMessage `json:"prices_group_name"`
}

// Price is a room package returned by get_details and provision.
type Price struct {
	Sequence                FlexibleNumber       `json:"sequence"`
	PriceCode               string               `json:"price_code"`
	MealType                string               `json:"meal_type"`
	Commission              FlexibleNumber       `json:"commission"`
	PriceTotal              FlexibleNumber       `json:"price_total"`
	PriceTotalCurrency      FlexibleNumber       `json:"price_total_currency"`
	Currency                string               `json:"currency"`
	Message                 string               `json:"message"`
	Provider                string               `json:"provider"`
	ProviderCategory        string               `json:"provider_category"`
	CancellationPolicies    []CancellationPolicy `json:"cancellation_policies"`
	Rooms                   []Room               `json:"rooms"`
	Availability            string               `json:"availability"`
	RecommendedSellingPrice FlexibleNumber       `json:"recommended_selling_price"`
	IsWithMeal              FlexibleBool         `json:"is_with_meal"`
	ComplianceText          string               `json:"compliance_text"`
}

// Room describes one room included in a price package.
type Room struct {
	Sequence           FlexibleNumber    `json:"sequence"`
	Description        string            `json:"description"`
	Category           string            `json:"category"`
	Type               IntOrString       `json:"type"`
	Pax                RoomPax           `json:"pax"`
	Commission         FlexibleNumber    `json:"commission"`
	PriceTotal         FlexibleNumber    `json:"price_total"`
	PriceTotalCurrency FlexibleNumber    `json:"price_total_currency"`
	Supplements        []Supplement      `json:"supplements"`
	Currency           string            `json:"currency"`
	NightlyPrices      []NightlyPrice    `json:"nightly_prices"`
	Images             []json.RawMessage `json:"images"`
	Qty                FlexibleNumber    `json:"qty"`
	AvailableQty       FlexibleNumber    `json:"available_qty"`
	ExtraBed           FlexibleNumber    `json:"extra_bed"`
	Notes              []json.RawMessage `json:"notes"`
	RoomFacilities     []json.RawMessage `json:"room_facilities"`
	RoomSize           RoomSize          `json:"room_size"`
	BedtypeOptions     []json.RawMessage `json:"bedtype_options"`
}

type RoomPax struct {
	Adult     int   `json:"adult"`
	ChildAges []int `json:"child_ages"`
}

type RoomSize struct {
	Size FlexibleNumber `json:"size"`
	Unit string         `json:"unit"`
}

type Supplement struct {
	Sequence FlexibleNumber `json:"sequence"`
	Name     string         `json:"name"`
	Price    FlexibleNumber `json:"price"`
	Currency string         `json:"currency"`
	Type     string         `json:"type"`
}

// NightlyPrice is the price breakdown for one night of a room package.
type NightlyPrice struct {
	Sequence             FlexibleNumber         `json:"sequence"`
	Date                 string                 `json:"date"`
	Commission           FlexibleNumber         `json:"commission"`
	Price                FlexibleNumber         `json:"price"`
	PriceCurrency        FlexibleNumber         `json:"price_currency"`
	Currency             string                 `json:"currency"`
	PaymentMethod        string                 `json:"payment_method"`
	ServiceCharges       []ServiceCharge        `json:"service_charges"`
	ServiceChargeSummary []ServiceChargeSummary `json:"service_charge_summary"`
}

// ServiceCharge is one charge line. Sequence is a number in summaries and a
// string in per-night charges, so it is flexible.
type ServiceCharge struct {
	ChargeCode        string         `json:"charge_code"`
	ChargeType        string         `json:"charge_type"`
	Currency          string         `json:"currency"`
	PaxType           string         `json:"pax_type"`
	PaxCount          int            `json:"pax_count"`
	Amount            FlexibleNumber `json:"amount"`
	ForeignCurrency   string         `json:"foreign_currency"`
	ForeignAmount     FlexibleNumber `json:"foreign_amount"`
	Total             FlexibleNumber `json:"total"`
	Sequence          FlexibleNumber `json:"sequence"`
	IsData            FlexibleBool   `json:"is_data"`
	CommissionAgentID int            `json:"commission_agent_id"`
}

// ServiceChargeSummary is the full documented financial breakdown. Every
// base_* and total_* field is retained rather than silently dropped.
type ServiceChargeSummary struct {
	ServiceCharges []ServiceCharge `json:"service_charges"`
	PaxType        string          `json:"pax_type"`
	PaxCount       int             `json:"pax_count"`

	BaseFare                 FlexibleNumber `json:"base_fare"`
	BaseTax                  FlexibleNumber `json:"base_tax"`
	BaseAncillary            FlexibleNumber `json:"base_ancillary"`
	BaseSeat                 FlexibleNumber `json:"base_seat"`
	BasePriceOTT             FlexibleNumber `json:"base_price_ott"`
	BaseUpsell               FlexibleNumber `json:"base_upsell"`
	BaseUpsellVendor         FlexibleNumber `json:"base_upsell_vendor"`
	BaseUpsellAgent          FlexibleNumber `json:"base_upsell_agent"`
	BaseDiscount             FlexibleNumber `json:"base_discount"`
	BasePrice                FlexibleNumber `json:"base_price"`
	BaseCommission           FlexibleNumber `json:"base_commission"`
	BaseCommissionUpline     FlexibleNumber `json:"base_commission_upline"`
	BaseCommissionCharge     FlexibleNumber `json:"base_commission_charge"`
	BaseCommissionVendor     FlexibleNumber `json:"base_commission_vendor"`
	BaseFeeHO                FlexibleNumber `json:"base_fee_ho"`
	BaseVATHO                FlexibleNumber `json:"base_vat_ho"`
	BaseFeeCustomer          FlexibleNumber `json:"base_fee_customer"`
	BaseVATCustomer          FlexibleNumber `json:"base_vat_customer"`
	BaseNTA                  FlexibleNumber `json:"base_nta"`
	BaseNTAVendor            FlexibleNumber `json:"base_nta_vendor"`
	BaseHiddenFeeHO          FlexibleNumber `json:"base_hidden_fee_ho"`
	BaseHiddenVATHO          FlexibleNumber `json:"base_hidden_vat_ho"`
	BaseHiddenVendorVAT      FlexibleNumber `json:"base_hidden_vendor_vat"`
	BaseHiddenCommissionHO   FlexibleNumber `json:"base_hidden_commission_ho"`
	BaseNoHiddenCommissionHO FlexibleNumber `json:"base_no_hidden_commission_ho"`
	BaseCommissionHO         FlexibleNumber `json:"base_commission_ho"`

	TotalFare                 FlexibleNumber `json:"total_fare"`
	TotalTax                  FlexibleNumber `json:"total_tax"`
	TotalAncillary            FlexibleNumber `json:"total_ancillary"`
	TotalSeat                 FlexibleNumber `json:"total_seat"`
	TotalPriceOTT             FlexibleNumber `json:"total_price_ott"`
	TotalUpsell               FlexibleNumber `json:"total_upsell"`
	TotalUpsellVendor         FlexibleNumber `json:"total_upsell_vendor"`
	TotalUpsellAgent          FlexibleNumber `json:"total_upsell_agent"`
	TotalDiscount             FlexibleNumber `json:"total_discount"`
	TotalPrice                FlexibleNumber `json:"total_price"`
	TotalCommission           FlexibleNumber `json:"total_commission"`
	TotalCommissionUpline     FlexibleNumber `json:"total_commission_upline"`
	TotalCommissionCharge     FlexibleNumber `json:"total_commission_charge"`
	TotalCommissionVendor     FlexibleNumber `json:"total_commission_vendor"`
	TotalFeeHO                FlexibleNumber `json:"total_fee_ho"`
	TotalVATHO                FlexibleNumber `json:"total_vat_ho"`
	TotalFeeCustomer          FlexibleNumber `json:"total_fee_customer"`
	TotalVATCustomer          FlexibleNumber `json:"total_vat_customer"`
	TotalNTA                  FlexibleNumber `json:"total_nta"`
	TotalNTAVendor            FlexibleNumber `json:"total_nta_vendor"`
	TotalHiddenFeeHO          FlexibleNumber `json:"total_hidden_fee_ho"`
	TotalHiddenVATHO          FlexibleNumber `json:"total_hidden_vat_ho"`
	TotalHiddenVendorVAT      FlexibleNumber `json:"total_hidden_vendor_vat"`
	TotalHiddenCommissionHO   FlexibleNumber `json:"total_hidden_commission_ho"`
	TotalNoHiddenCommissionHO FlexibleNumber `json:"total_no_hidden_commission_ho"`
	TotalCommissionHO         FlexibleNumber `json:"total_commission_ho"`
}

// CancellationPolicy is a tolerant union of the two cancellation-policy shapes
// returned by the Orbis Hotel API:
//
//   - search: sequence, from_date, to_date, charge_type, charge_rate,
//     receive_amount, charge_currency, currency_code, max_cancel_days,
//     description, can_cancel, is_no_show, currency
//   - get_details/provision/get_cancellation_policy: date, to_date,
//     received_amount, currency, description, is_no_show,
//     cancellation_string, real_string
//
// A single union type is used because both shapes describe the same business
// object and callers should not need different types per endpoint.
type CancellationPolicy struct {
	// Search shape.
	Sequence       FlexibleNumber `json:"sequence"`
	FromDate       string         `json:"from_date"`
	ChargeType     FlexibleString `json:"charge_type"`
	ChargeRate     FlexibleNumber `json:"charge_rate"`
	ReceiveAmount  FlexibleNumber `json:"receive_amount"`
	ChargeCurrency string         `json:"charge_currency"`
	CurrencyCode   string         `json:"currency_code"`
	MaxCancelDays  FlexibleNumber `json:"max_cancel_days"`
	CanCancel      FlexibleBool   `json:"can_cancel"`

	// Shared and get_details/provision shape.
	Date               string         `json:"date"`
	ToDate             string         `json:"to_date"`
	ReceivedAmount     FlexibleNumber `json:"received_amount"`
	Currency           string         `json:"currency"`
	Description        string         `json:"description"`
	IsNoShow           FlexibleBool   `json:"is_no_show"`
	CancellationString string         `json:"cancellation_string"`
	RealString         []string       `json:"real_string"`
}

// GetCancellationPolicyRequest asks for the cancellation policy of a selected
// price. The specification types hotel_code/price_code as integers, but every
// sample sends strings, so they are strings here.
type GetCancellationPolicyRequest struct {
	Signature string `json:"-" log:"redact"`

	HotelCode string `json:"hotel_code"`
	PriceCode string `json:"price_code"`
}

// Validate checks the required cancellation-policy fields.
func (r GetCancellationPolicyRequest) Validate() error {
	if err := validateSignature(r.Signature); err != nil {
		return err
	}
	if r.HotelCode == "" {
		return errEmpty("hotel_code")
	}
	if r.PriceCode == "" {
		return errEmpty("price_code")
	}
	return nil
}

type GetCancellationPolicyResponse struct {
	JSONRPC string                      `json:"jsonrpc"`
	Result  GetCancellationPolicyResult `json:"result"`
}

type GetCancellationPolicyResult struct {
	BasicResult
	Response GetCancellationPolicyData `json:"response"`
}

type GetCancellationPolicyData struct {
	HotelName  string               `json:"hotel_name"`
	Policies   []CancellationPolicy `json:"policies"`
	PriceTotal FlexibleNumber       `json:"price_total"`
	Provider   string               `json:"provider"`
}
