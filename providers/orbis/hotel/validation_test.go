package hotel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func validSearchRequest() SearchRequest {
	return SearchRequest{
		Signature:     "signature",
		CheckinDate:   "2026-12-10",
		CheckoutDate:  "2026-12-12",
		DestinationID: "SG7355",
		Adult:         2,
		Child:         0,
		ChildAges:     []int{},
		Room:          1,
		Nationality:   "SG",
	}
}

func validGetDetailsRequest() GetDetailsRequest {
	return GetDetailsRequest{
		Signature:     "signature",
		CheckinDate:   "2026-12-10",
		CheckoutDate:  "2026-12-12",
		DestinationID: "SG7355",
		HotelID:       "2252",
		Adult:         2,
		Child:         0,
		ChildAges:     []int{},
		Room:          1,
		Nationality:   "SG",
	}
}

func validPassengers() []BookedPassenger {
	return []BookedPassenger{{
		PaxType:                     PaxTypeAdult,
		FirstName:                   "FIRMAN",
		LastName:                    "KASLANA",
		Title:                       "MR",
		NationalityCode:             "ID",
		IdentityCountryOfIssuedCode: "ID",
	}}
}

func validContacts() []BookedContact {
	return []BookedContact{{
		Title:           "MR",
		FirstName:       "VINCENT",
		LastName:        "KASLANA",
		Email:           "vincent@example.com",
		CallingCode:     "62",
		Mobile:          "85645198198",
		NationalityCode: "ID",
	}}
}

func validBooker() BookedContact {
	return validContacts()[0]
}

func validCreateBookingRequest() CreateBookingRequest {
	return CreateBookingRequest{
		Signature:  "signature",
		HotelCode:  "2252",
		PriceCodes: "1013976947364014747",
		Passengers: validPassengers(),
		Contact:    validContacts(),
		Booker:     validBooker(),
	}
}

func TestRequestValidation(t *testing.T) {
	cases := []struct {
		name    string
		run     func() error
		wantErr string
	}{
		{
			name: "search valid",
			run:  func() error { return validSearchRequest().Validate() },
		},
		{
			name: "search missing signature",
			run: func() error {
				req := validSearchRequest()
				req.Signature = ""
				return req.Validate()
			},
			wantErr: "signature is required",
		},
		{
			name: "search missing checkin date",
			run: func() error {
				req := validSearchRequest()
				req.CheckinDate = ""
				return req.Validate()
			},
			wantErr: "checkin_date is required",
		},
		{
			name: "search invalid checkin format",
			run: func() error {
				req := validSearchRequest()
				req.CheckinDate = "10-12-2026"
				return req.Validate()
			},
			wantErr: "checkin_date must be YYYY-MM-DD",
		},
		{
			name: "search checkout equal to checkin",
			run: func() error {
				req := validSearchRequest()
				req.CheckoutDate = req.CheckinDate
				return req.Validate()
			},
			wantErr: "checkout_date must be after checkin_date",
		},
		{
			name: "search checkout before checkin",
			run: func() error {
				req := validSearchRequest()
				req.CheckoutDate = "2026-12-09"
				return req.Validate()
			},
			wantErr: "checkout_date must be after checkin_date",
		},
		{
			name: "search missing destination",
			run: func() error {
				req := validSearchRequest()
				req.DestinationID = ""
				return req.Validate()
			},
			wantErr: "destination_id is required",
		},
		{
			name: "search adult too low",
			run: func() error {
				req := validSearchRequest()
				req.Adult = 0
				return req.Validate()
			},
			wantErr: "adult must be between 1 and 9",
		},
		{
			name: "search adult too high",
			run: func() error {
				req := validSearchRequest()
				req.Adult = 10
				return req.Validate()
			},
			wantErr: "adult must be between 1 and 9",
		},
		{
			name: "search child negative",
			run: func() error {
				req := validSearchRequest()
				req.Child = -1
				return req.Validate()
			},
			wantErr: "child must be between 0 and 9",
		},
		{
			name: "search child too high",
			run: func() error {
				req := validSearchRequest()
				req.Child = 10
				return req.Validate()
			},
			wantErr: "child must be between 0 and 9",
		},
		{
			name: "search child ages mismatch",
			run: func() error {
				req := validSearchRequest()
				req.Child = 1
				req.ChildAges = []int{}
				return req.Validate()
			},
			wantErr: "child_ages must contain exactly 1 age",
		},
		{
			name: "search unexpected child ages",
			run: func() error {
				req := validSearchRequest()
				req.ChildAges = []int{5}
				return req.Validate()
			},
			wantErr: "child_ages must contain exactly 0 age",
		},
		{
			name: "search room zero",
			run: func() error {
				req := validSearchRequest()
				req.Room = 0
				return req.Validate()
			},
			wantErr: "room must be between 1 and adult",
		},
		{
			name: "search room greater than adults",
			run: func() error {
				req := validSearchRequest()
				req.Adult = 1
				req.Room = 2
				return req.Validate()
			},
			wantErr: "room must be between 1 and adult",
		},
		{
			name: "search nationality too long",
			run: func() error {
				req := validSearchRequest()
				req.Nationality = "SGP"
				return req.Validate()
			},
			wantErr: "nationality must be a 2 letter country code",
		},
		{
			name: "search nationality not letters",
			run: func() error {
				req := validSearchRequest()
				req.Nationality = "S1"
				return req.Validate()
			},
			wantErr: "nationality must be a 2 letter country code",
		},
		{
			name: "get details valid",
			run:  func() error { return validGetDetailsRequest().Validate() },
		},
		{
			name: "get details missing signature",
			run: func() error {
				req := validGetDetailsRequest()
				req.Signature = ""
				return req.Validate()
			},
			wantErr: "signature is required",
		},
		{
			name: "get details missing hotel id",
			run: func() error {
				req := validGetDetailsRequest()
				req.HotelID = ""
				return req.Validate()
			},
			wantErr: "hotel_id is required",
		},
		{
			name: "get details invalid stay",
			run: func() error {
				req := validGetDetailsRequest()
				req.Adult = 0
				return req.Validate()
			},
			wantErr: "adult must be between 1 and 9",
		},
		{
			name: "cancellation policy valid",
			run: func() error {
				return GetCancellationPolicyRequest{Signature: "signature", HotelCode: "2252", PriceCode: "5~4673988.0"}.Validate()
			},
		},
		{
			name: "cancellation policy missing signature",
			run: func() error {
				return GetCancellationPolicyRequest{HotelCode: "2252", PriceCode: "5~4673988.0"}.Validate()
			},
			wantErr: "signature is required",
		},
		{
			name: "cancellation policy missing hotel code",
			run: func() error {
				return GetCancellationPolicyRequest{Signature: "signature", PriceCode: "5~4673988.0"}.Validate()
			},
			wantErr: "hotel_code is required",
		},
		{
			name: "cancellation policy missing price code",
			run: func() error {
				return GetCancellationPolicyRequest{Signature: "signature", HotelCode: "2252"}.Validate()
			},
			wantErr: "price_code is required",
		},
		{
			name: "provision valid",
			run: func() error {
				return ProvisionRequest{Signature: "signature", HotelCode: "2252", PriceCode: "5~4673988.0", Provider: "dida"}.Validate()
			},
		},
		{
			name: "provision missing signature",
			run: func() error {
				return ProvisionRequest{HotelCode: "2252", PriceCode: "5~4673988.0", Provider: "dida"}.Validate()
			},
			wantErr: "signature is required",
		},
		{
			name: "provision missing hotel code",
			run: func() error {
				return ProvisionRequest{Signature: "signature", PriceCode: "5~4673988.0", Provider: "dida"}.Validate()
			},
			wantErr: "hotel_code is required",
		},
		{
			name: "provision missing price code",
			run: func() error {
				return ProvisionRequest{Signature: "signature", HotelCode: "2252", Provider: "dida"}.Validate()
			},
			wantErr: "price_code is required",
		},
		{
			name: "provision missing provider",
			run: func() error {
				return ProvisionRequest{Signature: "signature", HotelCode: "2252", PriceCode: "5~4673988.0"}.Validate()
			},
			wantErr: "provider is required",
		},
		{
			name: "create booking valid",
			run:  func() error { return validCreateBookingRequest().Validate() },
		},
		{
			name: "create booking missing signature",
			run: func() error {
				req := validCreateBookingRequest()
				req.Signature = ""
				return req.Validate()
			},
			wantErr: "signature is required",
		},
		{
			name: "create booking missing price codes",
			run: func() error {
				req := validCreateBookingRequest()
				req.PriceCodes = ""
				return req.Validate()
			},
			wantErr: "price_codes is required",
		},
		{
			name: "create booking missing passengers",
			run: func() error {
				req := validCreateBookingRequest()
				req.Passengers = nil
				return req.Validate()
			},
			wantErr: "passengers is required",
		},
		{
			name: "create booking invalid pax type",
			run: func() error {
				req := validCreateBookingRequest()
				req.Passengers[0].PaxType = "INF"
				return req.Validate()
			},
			wantErr: "pax_type must be ADT or CHD",
		},
		{
			name: "create booking passenger missing last name",
			run: func() error {
				req := validCreateBookingRequest()
				req.Passengers[0].LastName = ""
				return req.Validate()
			},
			wantErr: "passengers[0] requires first_name and last_name",
		},
		{
			name: "create booking missing contact",
			run: func() error {
				req := validCreateBookingRequest()
				req.Contact = nil
				return req.Validate()
			},
			wantErr: "contact is required",
		},
		{
			name: "create booking contact missing email",
			run: func() error {
				req := validCreateBookingRequest()
				req.Contact[0].Email = ""
				return req.Validate()
			},
			wantErr: "contact[0]: email is required",
		},
		{
			name: "create booking booker missing first name",
			run: func() error {
				req := validCreateBookingRequest()
				req.Booker.FirstName = ""
				return req.Validate()
			},
			wantErr: "booker: first_name and last_name are required",
		},
		{
			name: "create booking invalid optional search data",
			run: func() error {
				req := validCreateBookingRequest()
				req.SearchData = &BookingSearchData{
					CheckinDate:   "2026-12-10",
					CheckoutDate:  "2026-12-12",
					DestinationID: "SG7355",
					Adult:         2,
					Child:         0,
					Rooms:         1,
					Nationality:   "SG",
				}
				req.SearchData.Rooms = 3
				return req.Validate()
			},
			wantErr: "search_data: room must be between 1 and adult",
		},
		{
			name: "create booking valid with search data",
			run: func() error {
				req := validCreateBookingRequest()
				req.SearchData = &BookingSearchData{
					CheckinDate:   "2026-12-10",
					CheckoutDate:  "2026-12-12",
					DestinationID: "SG7355",
					Adult:         2,
					Child:         0,
					ChildAges:     []int{},
					Rooms:         1,
					Nationality:   "SG",
				}
				return req.Validate()
			},
		},
		{
			name: "booking search data valid",
			run: func() error {
				return BookingSearchData{
					CheckinDate:   "2026-12-10",
					CheckoutDate:  "2026-12-12",
					DestinationID: "SG7355",
					Adult:         2,
					Child:         0,
					Rooms:         1,
					Nationality:   "SG",
				}.Validate()
			},
		},
		{
			name: "booking search data missing rooms",
			run: func() error {
				return BookingSearchData{
					CheckinDate:   "2026-12-10",
					CheckoutDate:  "2026-12-12",
					DestinationID: "SG7355",
					Adult:         2,
					Nationality:   "SG",
				}.Validate()
			},
			wantErr: "room must be between 1 and adult",
		},
		{
			name: "summary valid",
			run: func() error {
				return GetBookingSummaryRequest{Signature: "signature", OrderNumber: "RESV.1", IssuedName: "PNR1", Provider: "dida"}.Validate()
			},
		},
		{
			name: "summary missing order number",
			run: func() error {
				return GetBookingSummaryRequest{Signature: "signature", IssuedName: "PNR1", Provider: "dida"}.Validate()
			},
			wantErr: "order_number is required",
		},
		{
			name: "summary missing issued name",
			run: func() error {
				return GetBookingSummaryRequest{Signature: "signature", OrderNumber: "RESV.1", Provider: "dida"}.Validate()
			},
			wantErr: "issued_name is required",
		},
		{
			name: "summary missing provider",
			run: func() error {
				return GetBookingSummaryRequest{Signature: "signature", OrderNumber: "RESV.1", IssuedName: "PNR1"}.Validate()
			},
			wantErr: "provider is required",
		},
		{
			name: "summary missing signature",
			run: func() error {
				return GetBookingSummaryRequest{OrderNumber: "RESV.1", IssuedName: "PNR1", Provider: "dida"}.Validate()
			},
			wantErr: "signature is required",
		},
		{
			name: "refund quote valid",
			run: func() error {
				return CheckRefundAmountRequest{Signature: "signature", OrderNumber: "RESV.1", IssuedName: "PNR1", Provider: "dida"}.Validate()
			},
		},
		{
			name: "refund quote missing order number",
			run: func() error {
				return CheckRefundAmountRequest{Signature: "signature", IssuedName: "PNR1", Provider: "dida"}.Validate()
			},
			wantErr: "order_number is required",
		},
		{
			name: "refund quote missing signature",
			run: func() error {
				return CheckRefundAmountRequest{OrderNumber: "RESV.1", IssuedName: "PNR1", Provider: "dida"}.Validate()
			},
			wantErr: "signature is required",
		},
		{
			name: "cancel valid",
			run: func() error {
				return CancelBookingRequest{Signature: "signature", OrderNumber: "RESV.1", IssuedName: "PNR1", Provider: "dida"}.Validate()
			},
		},
		{
			name: "cancel missing issued name",
			run: func() error {
				return CancelBookingRequest{Signature: "signature", OrderNumber: "RESV.1", Provider: "dida"}.Validate()
			},
			wantErr: "issued_name is required",
		},
		{
			name: "cancel missing signature",
			run: func() error {
				return CancelBookingRequest{OrderNumber: "RESV.1", IssuedName: "PNR1", Provider: "dida"}.Validate()
			},
			wantErr: "signature is required",
		},
		{
			name: "sign out valid",
			run:  func() error { return SignOutRequest{Signature: "signature"}.Validate() },
		},
		{
			name:    "sign out missing signature",
			run:     func() error { return SignOutRequest{}.Validate() },
			wantErr: "signature is required",
		},
		{
			name: "get balance valid",
			run:  func() error { return GetBalanceRequest{Signature: "signature"}.Validate() },
		},
		{
			name:    "get balance missing signature",
			run:     func() error { return GetBalanceRequest{}.Validate() },
			wantErr: "signature is required",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.run()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tc.wantErr)
		})
	}
}

func TestCredentialsValidate(t *testing.T) {
	require.NoError(t, Credentials{User: "user", Password: "password", APIKey: "key"}.Validate())
	require.ErrorContains(t, Credentials{}.Validate(), "orbis user, password, and api_key are required")
	require.ErrorContains(t, Credentials{User: "user", Password: "password"}.Validate(), "orbis user, password, and api_key are required")
}
