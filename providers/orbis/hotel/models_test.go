package hotel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFlexibleTypes(t *testing.T) {
	t.Run("number accepts number string empty and null", func(t *testing.T) {
		cases := []struct {
			name     string
			payload  string
			expected FlexibleNumber
		}{
			{name: "number", payload: `12.5`, expected: 12.5},
			{name: "string", payload: `"122.15"`, expected: 122.15},
			{name: "empty string", payload: `""`, expected: 0},
			{name: "null", payload: `null`, expected: 0},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var value FlexibleNumber
				require.NoError(t, json.Unmarshal([]byte(tc.payload), &value))
				assert.Equal(t, tc.expected, value)
			})
		}
	})

	t.Run("bool accepts bool string number and null", func(t *testing.T) {
		cases := []struct {
			name     string
			payload  string
			expected FlexibleBool
		}{
			{name: "bool", payload: `true`, expected: true},
			{name: "string", payload: `"False"`, expected: false},
			{name: "number", payload: `1`, expected: true},
			{name: "null", payload: `null`, expected: false},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var value FlexibleBool
				require.NoError(t, json.Unmarshal([]byte(tc.payload), &value))
				assert.Equal(t, tc.expected, value)
			})
		}
	})

	t.Run("string accepts string bool and number", func(t *testing.T) {
		var value struct {
			String FlexibleString `json:"s"`
			Bool   FlexibleString `json:"b"`
			Number FlexibleString `json:"n"`
		}
		require.NoError(t, json.Unmarshal([]byte(`{"s":"IDR","b":false,"n":197}`), &value))
		assert.Equal(t, FlexibleString("IDR"), value.String)
		assert.Equal(t, FlexibleString(""), value.Bool)
		assert.Equal(t, FlexibleString("197"), value.Number)
	})

	t.Run("int or string accepts both room type shapes", func(t *testing.T) {
		var numeric struct {
			Type IntOrString `json:"type"`
		}
		require.NoError(t, json.Unmarshal([]byte(`{"type":1}`), &numeric))
		assert.Equal(t, 1, numeric.Type.Int())
		assert.Equal(t, "1", numeric.Type.String())

		var descriptive struct {
			Type IntOrString `json:"type"`
		}
		require.NoError(t, json.Unmarshal([]byte(`{"type":"ROOM ONLY"}`), &descriptive))
		assert.Equal(t, 0, descriptive.Type.Int())
		assert.Equal(t, "ROOM ONLY", descriptive.Type.String())
	})

	t.Run("object or string accepts both estimated currency shapes", func(t *testing.T) {
		var object struct {
			Currency FlexibleObjectString `json:"estimated_currency"`
		}
		require.NoError(t, json.Unmarshal([]byte(`{"estimated_currency":{}}`), &object))
		assert.Equal(t, "", object.Currency.String())
		require.NotNil(t, object.Currency.Raw)

		var text struct {
			Currency FlexibleObjectString `json:"estimated_currency"`
		}
		require.NoError(t, json.Unmarshal([]byte(`{"estimated_currency":"IDR"}`), &text))
		assert.Equal(t, "IDR", text.Currency.String())
		assert.Nil(t, text.Currency.Raw)
	})
}

func TestCancellationPolicyUnion(t *testing.T) {
	t.Run("search shape", func(t *testing.T) {
		const payload = `{
			"sequence": 0,
			"from_date": "2026-12-02",
			"to_date": "",
			"charge_type": "amount",
			"charge_rate": "122.15",
			"receive_amount": 0,
			"charge_currency": "",
			"currency_code": "",
			"max_cancel_days": 0,
			"description": "",
			"can_cancel": false,
			"is_no_show": false,
			"currency": "EUR"
		}`

		var policy CancellationPolicy
		require.NoError(t, json.Unmarshal([]byte(payload), &policy))
		assert.Equal(t, FlexibleNumber(0), policy.Sequence)
		assert.Equal(t, "2026-12-02", policy.FromDate)
		assert.Equal(t, FlexibleString("amount"), policy.ChargeType)
		assert.Equal(t, FlexibleNumber(122.15), policy.ChargeRate)
		assert.Equal(t, FlexibleNumber(0), policy.ReceiveAmount)
		assert.False(t, policy.CanCancel.Bool())
		assert.False(t, policy.IsNoShow.Bool())
		assert.Equal(t, "EUR", policy.Currency)
	})

	t.Run("details shape", func(t *testing.T) {
		const payload = `{
			"date": "2026-11-05",
			"to_date": "",
			"received_amount": 0,
			"currency": "IDR",
			"description": "",
			"is_no_show": null,
			"cancellation_string": "No Cancellation on: 05 Nov 2026 onward(s)",
			"real_string": ["No Cancellation on: 05 Nov 2026 onward(s)"]
		}`

		var policy CancellationPolicy
		require.NoError(t, json.Unmarshal([]byte(payload), &policy))
		assert.Equal(t, "2026-11-05", policy.Date)
		assert.Equal(t, FlexibleNumber(0), policy.ReceivedAmount)
		assert.Equal(t, "IDR", policy.Currency)
		assert.False(t, policy.IsNoShow.Bool())
		assert.Equal(t, "No Cancellation on: 05 Nov 2026 onward(s)", policy.CancellationString)
		require.Len(t, policy.RealString, 1)
		assert.Equal(t, "No Cancellation on: 05 Nov 2026 onward(s)", policy.RealString[0])
	})

	t.Run("tolerates empty received amount and numeric charge rate", func(t *testing.T) {
		const payload = `{
			"sequence": "0",
			"from_date": "2026-11-07",
			"charge_rate": 2504957,
			"receive_amount": "",
			"can_cancel": null,
			"is_no_show": null
		}`

		var policy CancellationPolicy
		require.NoError(t, json.Unmarshal([]byte(payload), &policy))
		assert.Equal(t, FlexibleNumber(0), policy.Sequence)
		assert.Equal(t, FlexibleNumber(2504957), policy.ChargeRate)
		assert.Equal(t, FlexibleNumber(0), policy.ReceiveAmount)
		assert.False(t, policy.CanCancel.Bool())
	})
}

func TestCreateBookingRequest_ForceIssuedKwarg(t *testing.T) {
	encode := func(t *testing.T, req CreateBookingRequest) map[string]json.RawMessage {
		t.Helper()
		data, err := json.Marshal(req)
		require.NoError(t, err)

		var body map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(data, &body))
		return body
	}

	t.Run("adds the provider string flag", func(t *testing.T) {
		req := validCreateBookingRequest()
		req.ForceIssued = true

		body := encode(t, req)
		require.Contains(t, body, "kwargs")
		assert.NotContains(t, body, KwargForceIssued, "ForceIssued must be sent inside kwargs")

		var kwargs map[string]string
		require.NoError(t, json.Unmarshal(body["kwargs"], &kwargs))
		assert.Equal(t, map[string]string{KwargForceIssued: "True"}, kwargs)
	})

	t.Run("typed field overrides a raw kwarg", func(t *testing.T) {
		req := validCreateBookingRequest()
		req.ForceIssued = true
		req.Kwargs = map[string]string{KwargForceIssued: "False", "other": "value"}

		var kwargs map[string]string
		require.NoError(t, json.Unmarshal(encode(t, req)["kwargs"], &kwargs))
		assert.Equal(t, "True", kwargs[KwargForceIssued])
		assert.Equal(t, "value", kwargs["other"])
	})

	t.Run("false leaves kwargs untouched", func(t *testing.T) {
		req := validCreateBookingRequest()
		req.Kwargs = map[string]string{KwargForceIssued: "False"}

		var kwargs map[string]string
		require.NoError(t, json.Unmarshal(encode(t, req)["kwargs"], &kwargs))
		assert.Equal(t, "False", kwargs[KwargForceIssued])

		body := encode(t, validCreateBookingRequest())
		assert.NotContains(t, body, "kwargs", "empty kwargs must stay omitted")
	})
}

func TestBookedResponse_EmptyObject(t *testing.T) {
	const payload = `{"jsonrpc":"2.0","id":null,"result":{"error_code":0,"error_msg":"","response":{}}}`

	var resp CreateBookingResponse
	require.Nil(t, parseResponseBody([]byte(payload), &resp))
	assert.Empty(t, resp.Result.Response.OrderNumber)
	assert.Empty(t, resp.Result.Response.PNR)
	assert.Empty(t, resp.Result.Response.State)
	assert.Empty(t, resp.Result.Response.Raw)
}

func TestBookedResponse_HaltedReservation(t *testing.T) {
	payload, err := os.ReadFile(filepath.Join("testdata", "booked_halt_response.json"))
	require.NoError(t, err)

	var resp CreateBookingResponse
	require.Nil(t, parseResponseBody(payload, &resp))

	booking := resp.Result.Response
	assert.Equal(t, "RESV.2612074301267", booking.OrderNumber)
	assert.Equal(t, "", booking.PNR)
	assert.Equal(t, BookingStateHalt, booking.State)
	assert.Equal(t, "Halt", booking.StateDescription)
	assert.True(t, booking.IsHalted())
	assert.False(t, booking.IsIssued())
	assert.Equal(t, FlexibleNumber(5526226), booking.Total)
	assert.Equal(t, "IDR", booking.Currency)

	// The vendor PNR is not issued while the booking is halted and "0" is a
	// placeholder, so VendorPNR must not surface it.
	require.Len(t, booking.ProviderBookings, 1)
	assert.Equal(t, "0", booking.ProviderBookings[0].PNR)
	assert.Equal(t, "", booking.VendorPNR())
	assert.Equal(t, "Dida Hotel Vendor", booking.ProviderBookings[0].ProviderName)
	assert.Equal(t, "A8", booking.ProviderBookings[0].ProviderAlias)

	// Orbis sends booleans for fields that are strings when present.
	require.Len(t, booking.HotelRooms, 1)
	assert.Equal(t, FlexibleString(""), booking.HotelRooms[0].ProvIssuedCode)
	assert.Equal(t, FlexibleString(""), booking.HotelRooms[0].ProvBookingCode)
	assert.Equal(t, "4470466409344520536", booking.HotelRooms[0].RoomVendorCode)
	assert.Equal(t, FlexibleString(""), booking.IssuedBy)

	// Raw keeps fields that are not modelled.
	require.Contains(t, booking.Raw, "sid_booked")
	require.Contains(t, booking.Raw, "hotel_rooms")
}

func TestBookedResponse_WithOptionalFields(t *testing.T) {
	const payload = `{"jsonrpc":"2.0","id":null,"result":{"error_code":0,"error_msg":"","response":{
		"order_number":"RESV.2609232401195",
		"pnr":"1879406431",
		"state":"issued",
		"extra_field":{"nested":true}
	}}}`

	var resp CreateBookingResponse
	require.Nil(t, parseResponseBody([]byte(payload), &resp))
	assert.Equal(t, "RESV.2609232401195", resp.Result.Response.OrderNumber)
	assert.Equal(t, "1879406431", resp.Result.Response.PNR)
	assert.Equal(t, "issued", resp.Result.Response.State)
	assert.True(t, resp.Result.Response.IsIssued())
	require.Contains(t, resp.Result.Response.Raw, "extra_field")
}

func TestBookingData_VendorPNR(t *testing.T) {
	booking := BookingData{
		ProviderBookings: []SummaryProviderBooking{
			{PNR: ""},
			{PNR: "0"},
			{PNR: "1879406431"},
			{PNR: "9999"},
		},
	}
	assert.Equal(t, "1879406431", booking.VendorPNR())

	assert.Equal(t, "", BookingData{}.VendorPNR())
}

func TestGetBookingSummaryResponse_Decode(t *testing.T) {
	const payload = `{
		"jsonrpc": "2.0",
		"id": null,
		"result": {
			"error_code": 0,
			"error_msg": "",
			"response": {
				"order_number": "RESV.2609232401195",
				"book_id": 1193,
				"pnr": "1879406431",
				"state": "issued",
				"state_description": "Issued",
				"reconcile_state": "not_reconciled",
				"hold_date": "2026-09-23 01:43:23",
				"YCD": 0,
				"ADT": 2,
				"CHD": 0,
				"INF": 0,
				"contact": {"title": "MR", "name": "VINCENT KASLANA", "email": "vincent@example.com", "phone": "62 - 85645198198"},
				"voucher_reference": false,
				"voucher_discount": 0,
				"contact_id": {
					"name": "VINCENT KASLANA",
					"first_name": "VINCENT",
					"last_name": "KASLANA",
					"nationality_code": "ID",
					"phones": [{"type": "work", "calling_code": "62", "calling_number": "85645198198"}],
					"email": "vincent@example.com",
					"seq_id": "CU.232466170",
					"identities": {},
					"behaviors": {},
					"frequent_flyers": []
				},
				"booker": {"name": "VINCENT KASLANA", "first_name": "VINCENT", "last_name": "KASLANA"},
				"payment_acquirer_number": {},
				"issued_request_status": "none",
				"agent_nta": 4673988,
				"currency": "IDR",
				"estimated_currency": {},
				"total": 4673988,
				"user_context": {"co_uid": 755, "co_agent_frontend_security": ["book_reservation"]},
				"invoices": ["INV.260923368502"],
				"invoice_lines": ["IVL.260923368495"],
				"room_count": 1,
				"checkin_date": "2026-12-10",
				"checkout_date": "2026-12-12",
				"passengers": [{
					"name": "FIRMAN KASLANA",
					"first_name": "FIRMAN",
					"last_name": "KASLANA",
					"title": "MR",
					"sequence": 0,
					"is_valid_identity": true,
					"description_file_url": false,
					"description": false,
					"sale_service_charges": {
						"1879406431": {"FARE": {"amount": 4618488, "currency": "IDR"}}
					},
					"service_charge_details": [{"pnr": "1879406431"}],
					"fees": []
				}],
				"hotel_name": "Holiday Inn Atrium",
				"hotel_address": "317 Outram Road, 169075 Singapore",
				"hotel_city_name": "Singapore",
				"hotel_country_name": "Singapore",
				"hotel_rating": "4",
				"lat": "",
				"long": "",
				"hotel_rooms": [{
					"prov_issued_code": "1879406431",
					"prov_booking_code": "1879406431",
					"provider": "ABC123",
					"dates": [
						{"date": "2026-12-10 00:00:00", "currency": "IDR", "sale_price": 2336994, "meal_type": "RO"},
						{"date": "2026-12-11 00:00:00", "currency": "IDR", "sale_price": 2336994, "meal_type": "RO"}
					],
					"room_name": "standard room,1 queen bed",
					"room_vendor_code": "1013976947364014747",
					"room_type": "1",
					"room_rate": 4673988,
					"person": 2,
					"currency": "IDR",
					"meal_type": "RO",
					"extra_bed": 0
				}],
				"cancellation_policy": [],
				"special_request": "Room 1: Non-Smoking; High Floor",
				"error_msg": false,
				"provider_bookings": [{
					"provider": "ABC123",
					"state": "issued",
					"state_description": "Issued",
					"passengers": [],
					"hotel_name": "Holiday Inn Atrium",
					"checkin_date": "2026-12-10",
					"checkout_date": "2026-12-12",
					"pnr": "1879406431",
					"hcn": false,
					"error_msg": false,
					"currency": "IDR",
					"total_price": 0,
					"hold_date": "2026-09-23 01:38:25"
				}],
				"payment_acquirer_fee": 0,
				"hcn": "",
				"customer_parent_ext_field": {}
			}
		}
	}`

	var resp GetBookingSummaryResponse
	require.Nil(t, parseResponseBody([]byte(payload), &resp))

	data := resp.Result.Response
	assert.Equal(t, "RESV.2609232401195", data.OrderNumber)
	assert.Equal(t, "1879406431", data.PNR)
	assert.Equal(t, "issued", data.State)
	assert.Equal(t, 2, data.ADT)
	assert.Equal(t, "VINCENT KASLANA", data.Contact.Name)
	assert.Equal(t, "CU.232466170", data.ContactID.SeqID)
	assert.Equal(t, "85645198198", data.ContactID.Phones[0].CallingNumber)
	assert.Equal(t, FlexibleNumber(4673988), data.AgentNTA)
	assert.Equal(t, FlexibleNumber(4673988), data.Total)
	assert.Equal(t, "", data.EstimatedCurrency.String())
	assert.NotNil(t, data.EstimatedCurrency.Raw)
	require.Len(t, data.Invoices, 1)
	assert.Equal(t, "INV.260923368502", data.Invoices[0])
	require.Len(t, data.Passengers, 1)
	assert.Equal(t, FlexibleNumber(0), data.Passengers[0].Sequence)
	assert.Equal(t, "", data.Passengers[0].Description.String())
	assert.Contains(t, data.Passengers[0].SaleServiceCharges, "1879406431")
	require.Len(t, data.Passengers[0].ServiceChargeDetails, 1)
	require.Len(t, data.HotelRooms, 1)
	assert.Equal(t, FlexibleNumber(4673988), data.HotelRooms[0].RoomRate)
	require.Len(t, data.HotelRooms[0].Dates, 2)
	require.Len(t, data.ProviderBookings, 1)
	assert.Equal(t, "ABC123", data.ProviderBookings[0].Provider)
	assert.Equal(t, "1879406431", data.ProviderBookings[0].PNR)
	assert.Equal(t, "", data.ProviderBookings[0].HCN.String())
	assert.Equal(t, "", data.ErrorMsg.String())
	assert.Contains(t, data.UserContext, "co_uid")
}
