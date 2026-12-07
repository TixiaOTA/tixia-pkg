package hotel

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"
)

const (
	// PaxTypeAdult is an adult passenger.
	PaxTypeAdult = "ADT"
	// PaxTypeChild is a child passenger.
	PaxTypeChild = "CHD"

	// KwargForceIssued is the booked kwargs key that asks the vendor to issue
	// the reservation immediately.
	KwargForceIssued = "force_issued"

	// KwargForceIssuedValue is the only documented value for KwargForceIssued.
	KwargForceIssuedValue = "True"
)

// BookedPassenger is one passenger sent to the booked action.
type BookedPassenger struct {
	PaxType                     string `json:"pax_type"`
	FirstName                   string `json:"first_name"`
	LastName                    string `json:"last_name"`
	Title                       string `json:"title"`
	NationalityCode             string `json:"nationality_code"`
	IdentityCountryOfIssuedCode string `json:"identity_country_of_issued_code"`
}

// BookedContact is a contact or booker person sent to the booked action.
type BookedContact struct {
	Title           string `json:"title"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Email           string `json:"email"`
	CallingCode     string `json:"calling_code"`
	Mobile          string `json:"mobile"`
	NationalityCode string `json:"nationality_code"`
}

// BookingSearchData mirrors the documented search_data payload. Note that the
// specification names the room count "rooms" here, unlike "room" in search.
// The field is optional because the documented booked sample omits it.
type BookingSearchData struct {
	CheckinDate   string `json:"checkin_date"`
	CheckoutDate  string `json:"checkout_date"`
	DestinationID string `json:"destination_id"`
	Adult         int    `json:"adult"`
	Child         int    `json:"child"`
	ChildAges     []int  `json:"child_ages"`
	Rooms         int    `json:"rooms"`
	Nationality   string `json:"nationality"`
	SearchName    string `json:"search_name,omitempty"`
}

// Validate checks the documented search_data constraints.
func (r BookingSearchData) Validate() error {
	return validateStayRequest(
		r.CheckinDate,
		r.CheckoutDate,
		r.DestinationID,
		r.Adult,
		r.Child,
		r.ChildAges,
		r.Rooms,
		r.Nationality,
	)
}

// CreateBookingRequest assigns passengers, contact, and booker to a provisioned
// price and creates the reservation in the vendor.
type CreateBookingRequest struct {
	Signature string `json:"-" log:"redact"`

	HotelCode      string             `json:"hotel_code"`
	PriceCodes     string             `json:"price_codes"`
	Passengers     []BookedPassenger  `json:"passengers"`
	Contact        []BookedContact    `json:"contact"`
	Booker         BookedContact      `json:"booker"`
	SpecialRequest string             `json:"special_request,omitempty"`
	SearchData     *BookingSearchData `json:"search_data,omitempty"`
	Kwargs         map[string]string  `json:"kwargs,omitempty"`

	// ForceIssued asks the vendor to issue the reservation during booked. It is
	// sent as kwargs.force_issued = "True" and takes precedence over the same
	// key in Kwargs. The field is not part of the wire payload.
	ForceIssued bool `json:"-"`
}

// Validate checks the fields required by the booked action.
func (r CreateBookingRequest) Validate() error {
	if err := validateSignature(r.Signature); err != nil {
		return err
	}
	if r.HotelCode == "" {
		return errEmpty("hotel_code")
	}
	if r.PriceCodes == "" {
		return errEmpty("price_codes")
	}
	if len(r.Passengers) == 0 {
		return fmt.Errorf("passengers is required")
	}
	for i, passenger := range r.Passengers {
		if passenger.PaxType != PaxTypeAdult && passenger.PaxType != PaxTypeChild {
			return fmt.Errorf("passengers[%d].pax_type must be %s or %s", i, PaxTypeAdult, PaxTypeChild)
		}
		if strings.TrimSpace(passenger.FirstName) == "" || strings.TrimSpace(passenger.LastName) == "" {
			return fmt.Errorf("passengers[%d] requires first_name and last_name", i)
		}
	}
	if len(r.Contact) == 0 {
		return fmt.Errorf("contact is required")
	}
	for i, contact := range r.Contact {
		if err := contact.validate(); err != nil {
			return fmt.Errorf("contact[%d]: %w", i, err)
		}
	}
	if err := r.Booker.validate(); err != nil {
		return fmt.Errorf("booker: %w", err)
	}
	if r.SearchData != nil {
		if err := r.SearchData.Validate(); err != nil {
			return fmt.Errorf("search_data: %w", err)
		}
	}
	return nil
}

// MarshalJSON folds ForceIssued into the provider's kwargs flag. A typed
// ForceIssued overrides any force_issued entry already present in Kwargs.
func (r CreateBookingRequest) MarshalJSON() ([]byte, error) {
	type alias CreateBookingRequest
	payload := alias(r)
	if r.ForceIssued {
		kwargs := make(map[string]string, len(r.Kwargs)+1)
		maps.Copy(kwargs, r.Kwargs)
		kwargs[KwargForceIssued] = KwargForceIssuedValue
		payload.Kwargs = kwargs
	}
	return json.Marshal(payload)
}

func (c BookedContact) validate() error {
	if strings.TrimSpace(c.FirstName) == "" || strings.TrimSpace(c.LastName) == "" {
		return fmt.Errorf("first_name and last_name are required")
	}
	if strings.TrimSpace(c.Email) == "" {
		return fmt.Errorf("email is required")
	}
	return nil
}

type CreateBookingResponse struct {
	JSONRPC string              `json:"jsonrpc"`
	Result  CreateBookingResult `json:"result"`
}

type CreateBookingResult struct {
	BasicResult
	Response BookedResponse `json:"response"`
}

// BookedResponse is the reservation returned by the booked action. The live
// API returns the same object shape as get_summary_booking, so the typed fields
// are shared through BookingData. Raw keeps every field, including the ones not
// modelled here, for reconciliation.
type BookedResponse struct {
	BookingData

	Raw map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes the reservation and preserves the full response.
func (r *BookedResponse) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*r = BookedResponse{}
		return nil
	}

	var decoded BookingData
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	*r = BookedResponse{BookingData: decoded, Raw: raw}
	return nil
}

// GetBookingSummaryRequest retrieves a reservation from Orbis.
type GetBookingSummaryRequest struct {
	Signature string `json:"-" log:"redact"`

	OrderNumber string `json:"order_number"`
	IssuedName  string `json:"issued_name"`
	Provider    string `json:"provider"`
}

// Validate checks the required summary fields.
func (r GetBookingSummaryRequest) Validate() error {
	if err := validateSignature(r.Signature); err != nil {
		return err
	}
	return validateRefundableBooking(r.OrderNumber, r.IssuedName, r.Provider)
}

type GetBookingSummaryResponse struct {
	JSONRPC string                  `json:"jsonrpc"`
	Result  GetBookingSummaryResult `json:"result"`
}

type GetBookingSummaryResult struct {
	BasicResult
	Response BookingData `json:"response"`
}

// GetBookingSummaryData is the previous name of BookingData.
//
// Deprecated: use BookingData.
type GetBookingSummaryData = BookingData

// BookingData is the reservation object returned by both booked and
// get_summary_booking. Large opaque blobs (user_context, sale_service_charges,
// payment_acquirer_number) are kept as generic JSON rather than modelled field
// by field.
type BookingData struct {
	OrderNumber            string                   `json:"order_number"`
	BookID                 int                      `json:"book_id"`
	HOID                   int                      `json:"ho_id"`
	AgentID                int                      `json:"agent_id"`
	AgentName              string                   `json:"agent_name"`
	AgentSeqID             string                   `json:"agent_seq_id"`
	AgentTypeName          string                   `json:"agent_type_name"`
	CustomerParentID       int                      `json:"customer_parent_id"`
	CustomerParentName     string                   `json:"customer_parent_name"`
	CustomerParentSeqID    string                   `json:"customer_parent_seq_id"`
	CustomerParentTypeName string                   `json:"customer_parent_type_name"`
	PNR                    string                   `json:"pnr"`
	State                  string                   `json:"state"`
	StateDescription       string                   `json:"state_description"`
	ReconcileState         string                   `json:"reconcile_state"`
	HoldDate               string                   `json:"hold_date"`
	PreviewImageURL        string                   `json:"preview_image_url"`
	YCD                    int                      `json:"YCD"`
	ADT                    int                      `json:"ADT"`
	CHD                    int                      `json:"CHD"`
	INF                    int                      `json:"INF"`
	IsAgent                FlexibleBool             `json:"is_agent"`
	Contact                SummaryContact           `json:"contact"`
	VoucherReference       FlexibleBool             `json:"voucher_reference"`
	VoucherDiscount        FlexibleNumber           `json:"voucher_discount"`
	ContactID              SummaryPerson            `json:"contact_id"`
	Booker                 SummaryPerson            `json:"booker"`
	ProviderType           string                   `json:"provider_type"`
	PaymentAcquirerNumber  map[string]any           `json:"payment_acquirer_number"`
	IssuedRequestStatus    string                   `json:"issued_request_status"`
	IsForceIssued          FlexibleBool             `json:"is_force_issued"`
	IsHaltProcess          FlexibleBool             `json:"is_halt_process"`
	AgentNTA               FlexibleNumber           `json:"agent_nta"`
	CreateDate             string                   `json:"create_date"`
	BookedDate             string                   `json:"booked_date"`
	BookedBy               string                   `json:"booked_by"`
	IssuedBy               FlexibleString           `json:"issued_by"`
	IssuedDate             string                   `json:"issued_date"`
	CancelDate             string                   `json:"cancel_date"`
	CancelBy               FlexibleBool             `json:"cancel_by"`
	UsePoint               FlexibleBool             `json:"use_point"`
	SignatureBooked        string                   `json:"signature_booked"`
	Currency               string                   `json:"currency"`
	EstimatedCurrency      FlexibleObjectString     `json:"estimated_currency"`
	Total                  FlexibleNumber           `json:"total"`
	ExtraNotesDescription  FlexibleBool             `json:"extra_notes_description"`
	ExtraNotesAttachment   []json.RawMessage        `json:"extra_notes_attachment"`
	UserContext            map[string]any           `json:"user_context"`
	PointReward            FlexibleNumber           `json:"point_reward"`
	Invoices               []string                 `json:"invoices"`
	InvoiceLines           []string                 `json:"invoice_lines"`
	RoomCount              int                      `json:"room_count"`
	CheckinDate            string                   `json:"checkin_date"`
	CheckoutDate           string                   `json:"checkout_date"`
	Passengers             []SummaryPassenger       `json:"passengers"`
	HotelName              string                   `json:"hotel_name"`
	HotelAddress           string                   `json:"hotel_address"`
	HotelPhone             string                   `json:"hotel_phone"`
	HotelCityName          string                   `json:"hotel_city_name"`
	HotelCountryCode       string                   `json:"hotel_country_code"`
	HotelCountryName       string                   `json:"hotel_country_name"`
	HotelRating            string                   `json:"hotel_rating"`
	Images                 []HotelImage             `json:"images"`
	CancellationPolicy     []CancellationPolicy     `json:"cancellation_policy"`
	Lat                    string                   `json:"lat"`
	Long                   string                   `json:"long"`
	HotelRooms             []SummaryHotelRoom       `json:"hotel_rooms"`
	SidBooked              string                   `json:"sid_booked"`
	UIDBooked              int                      `json:"uid_booked"`
	UnameBooked            string                   `json:"uname_booked"`
	CancellationPolicyStr  string                   `json:"cancellation_policy_str"`
	SpecialRequest         string                   `json:"special_request"`
	ErrorMsg               FlexibleString           `json:"error_msg"`
	ProviderBookings       []SummaryProviderBooking `json:"provider_bookings"`
	PaymentAcquirerFee     FlexibleNumber           `json:"payment_acquirer_fee"`
	HCN                    FlexibleString           `json:"hcn"`
	CustomerParentExtField map[string]any           `json:"customer_parent_ext_field"`
}

const (
	// BookingStateHalt means the reservation exists but is held for review and
	// has no vendor PNR yet.
	BookingStateHalt = "halt_booked"
	// BookingStateIssued means the vendor confirmed the reservation.
	BookingStateIssued = "issued"
)

// IsHalted reports whether the booking was created but is held for review.
func (b BookingData) IsHalted() bool {
	return b.State == BookingStateHalt
}

// IsIssued reports whether the vendor issued the reservation.
func (b BookingData) IsIssued() bool {
	return b.State == BookingStateIssued
}

// VendorPNR returns the first real PNR reported by a provider booking. Orbis
// leaves the top-level pnr empty while a booking is halted and uses "0" as a
// placeholder in provider_bookings, so both are skipped.
func (b BookingData) VendorPNR() string {
	for _, providerBooking := range b.ProviderBookings {
		pnr := strings.TrimSpace(providerBooking.PNR)
		if pnr != "" && pnr != "0" {
			return pnr
		}
	}
	return ""
}

// SummaryContact is the compact contact object on a booking summary.
type SummaryContact struct {
	Title string `json:"title"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

// SummaryPhone is one phone entry on a summary person.
type SummaryPhone struct {
	Type          string `json:"type"`
	CallingCode   string `json:"calling_code"`
	CallingNumber string `json:"calling_number"`
}

// SummaryPerson is the contact_id/booker object on a booking summary.
type SummaryPerson struct {
	Name            string            `json:"name"`
	FirstName       string            `json:"first_name"`
	FaceImage       []json.RawMessage `json:"face_image"`
	LastName        string            `json:"last_name"`
	Gender          string            `json:"gender"`
	BirthDate       string            `json:"birth_date"`
	NationalityCode string            `json:"nationality_code"`
	NationalityName string            `json:"nationality_name"`
	MaritalStatus   string            `json:"marital_status"`
	Phones          []SummaryPhone    `json:"phones"`
	Email           string            `json:"email"`
	SeqID           string            `json:"seq_id"`
	Identities      map[string]any    `json:"identities"`
	Behaviors       map[string]any    `json:"behaviors"`
	OriginalAgent   string            `json:"original_agent"`
	FrequentFlyers  []json.RawMessage `json:"frequent_flyers"`
	IsIDAltName     FlexibleBool      `json:"is_id_alt_name"`
	RizText         string            `json:"riz_text"`
}

// SummaryPassenger is a passenger on a booking summary.
type SummaryPassenger struct {
	Name                        string            `json:"name"`
	FirstName                   string            `json:"first_name"`
	LastName                    string            `json:"last_name"`
	CustFirstName               string            `json:"cust_first_name"`
	CustLastName                string            `json:"cust_last_name"`
	Gender                      string            `json:"gender"`
	Title                       string            `json:"title"`
	BirthDate                   string            `json:"birth_date"`
	NationalityCode             string            `json:"nationality_code"`
	IdentityCountryOfIssuedCode string            `json:"identity_country_of_issued_code"`
	IdentityType                string            `json:"identity_type"`
	IdentityNumber              string            `json:"identity_number"`
	IdentityExpdate             string            `json:"identity_expdate"`
	Sequence                    FlexibleNumber    `json:"sequence"`
	IsValidIdentity             FlexibleBool      `json:"is_valid_identity"`
	DescriptionFileURL          FlexibleString    `json:"description_file_url"`
	Description                 FlexibleString    `json:"description"`
	SaleServiceCharges          map[string]any    `json:"sale_service_charges"`
	ServiceChargeDetails        []json.RawMessage `json:"service_charge_details"`
	Fees                        []json.RawMessage `json:"fees"`
}

// SummaryHotelRoom is one booked room on a booking summary.
type SummaryHotelRoom struct {
	ProvIssuedCode  FlexibleString         `json:"prov_issued_code"`
	ProvBookingCode FlexibleString         `json:"prov_booking_code"`
	Provider        string                 `json:"provider"`
	Dates           []SummaryHotelRoomDate `json:"dates"`
	RoomName        string                 `json:"room_name"`
	RoomVendorCode  string                 `json:"room_vendor_code"`
	RoomType        string                 `json:"room_type"`
	RoomRate        FlexibleNumber         `json:"room_rate"`
	Person          int                    `json:"person"`
	Currency        string                 `json:"currency"`
	MealType        string                 `json:"meal_type"`
	ExtraBed        FlexibleNumber         `json:"extra_bed"`
	Supplements     FlexibleString         `json:"supplements"`
}

type SummaryHotelRoomDate struct {
	Date      string         `json:"date"`
	Currency  string         `json:"currency"`
	SalePrice FlexibleNumber `json:"sale_price"`
	MealType  string         `json:"meal_type"`
}

// SummaryProviderBooking is one vendor reservation inside a booking summary.
type SummaryProviderBooking struct {
	Rooms                  []SummaryHotelRoom `json:"rooms"`
	ProviderName           string             `json:"provider_name"`
	ProviderCode           string             `json:"provider_code"`
	Provider               string             `json:"provider"`
	ProviderAlias          string             `json:"provider_alias"`
	State                  string             `json:"state"`
	StateDescription       string             `json:"state_description"`
	Passengers             []SummaryPassenger `json:"passengers"`
	HotelName              string             `json:"hotel_name"`
	HotelCity              string             `json:"hotel_city"`
	HotelAddress           string             `json:"hotel_address"`
	HotelPhone             string             `json:"hotel_phone"`
	CheckinDate            string             `json:"checkin_date"`
	CheckoutDate           string             `json:"checkout_date"`
	PNR                    string             `json:"pnr"`
	HCN                    FlexibleString     `json:"hcn"`
	ErrorMsg               FlexibleString     `json:"error_msg"`
	Currency               string             `json:"currency"`
	TotalPrice             FlexibleNumber     `json:"total_price"`
	HoldDate               string             `json:"hold_date"`
	PaymentAcquirerFee     FlexibleNumber     `json:"payment_acquirer_fee"`
	CustomerParentExtField map[string]any     `json:"customer_parent_ext_field"`
}
