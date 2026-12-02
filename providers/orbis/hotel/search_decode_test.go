package hotel

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchResponse_DecodeVendorPriceShapes(t *testing.T) {
	const payload = `{
		"jsonrpc": "2.0",
		"id": null,
		"result": {
			"error_code": 0,
			"error_msg": "",
			"response": {
				"hotel_ids": [{
					"id": "2252",
					"name": "Holiday Inn Atrium",
					"rating": "4",
					"external_code": {"dida": ["6840"], "hotelbeds": ["74285"]},
					"prices": {
						"HotelBeds": {
							"last_cache": false,
							"meal_type": "ROOM ONLY",
							"is_with_meal": false,
							"price": 6377200,
							"prices": {
								"sequence": 0,
								"price_code": "20261210|20261212|W|322|74296|DBL.SU|FIT|RO",
								"meal_type": "ROOM ONLY",
								"commission": -575200,
								"price_total": 6377200,
								"price_total_currency": 232.08,
								"currency": "IDR",
								"message": "",
								"provider": "hotelbeds",
								"provider_category": "wholesaler",
								"cancellation_policies": [{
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
								}],
								"rooms": [{
									"sequence": 0,
									"description": "SUPERIOR ROOM NON SMOKING",
									"category": "ROOM ONLY",
									"type": "ROOM ONLY",
									"pax": {"adult": 2, "child_ages": []},
									"commission": -575200,
									"price_total": 6377200,
									"price_total_currency": 232.08,
									"supplements": [{
										"sequence": 0,
										"name": "No Promotions",
										"price": 0,
										"currency": "IDR",
										"type": "at inventory"
									}],
									"currency": "IDR",
									"nightly_prices": [{
										"sequence": 0,
										"date": "2026-12-10 00:00:00",
										"commission": 0,
										"price": 3341350,
										"price_currency": 122.15,
										"currency": "IDR",
										"payment_method": "direct_ho",
										"service_charges": [{
											"charge_code": "fare",
											"charge_type": "FARE",
											"currency": "IDR",
											"pax_type": "ADT",
											"pax_count": 1,
											"amount": 3053750,
											"foreign_currency": "EUR",
											"foreign_amount": 122.15,
											"total": 3053750,
											"sequence": "10"
										}],
										"service_charge_summary": [{
											"pax_type": "ADT",
											"pax_count": 1,
											"base_fare": 3051250,
											"base_tax": 0,
											"base_commission": -287600,
											"base_nta": 3053750,
											"base_nta_vendor": 3053750,
											"total_fare": 3051250,
											"total_tax": 0,
											"total_price": 3341350,
											"total_commission": -287600,
											"total_nta": 3053750,
											"total_nta_vendor": 3053750
										}]
									}],
									"images": [],
									"qty": 1,
									"available_qty": 0,
									"extra_bed": 0,
									"notes": [],
									"room_facilities": [],
									"room_size": {"size": 0, "unit": ""},
									"bedtype_options": []
								}],
								"availability": "available",
								"recommended_selling_price": 0,
								"is_with_meal": false,
								"compliance_text": "unused"
							},
							"currency": "IDR"
						},
						"ABC123": {
							"last_cache": "2026-11-20",
							"meal_type": "Room Only",
							"is_with_meal": null,
							"price": 4967180,
							"prices": {
								"sequence": 0,
								"price_code": "-7682181665623477254",
								"meal_type": "RO",
								"commission": 0,
								"price_total": 4967180,
								"price_total_currency": 4911680,
								"currency": "IDR",
								"message": "",
								"provider": "dida",
								"cancellation_policies": [{
									"sequence": "0",
									"from_date": "2026-11-07",
									"to_date": "",
									"charge_type": "amount",
									"charge_rate": 2504957,
									"receive_amount": "",
									"charge_currency": "IDR",
									"currency_code": "IDR",
									"max_cancel_days": 0,
									"description": "",
									"can_cancel": null,
									"is_no_show": null
								}],
								"rooms": [],
								"availability": "on_request",
								"recommended_selling_price": 5100000
							}
						}
					},
					"description": null,
					"location": {
						"address": "390 Victoria Street, Singapore 188061",
						"city": "Singapore",
						"city_code": "7355",
						"state": "Singapore",
						"state_code": 1516,
						"country_code": "Singapore",
						"country": 197,
						"zipcode": "188061"
					},
					"telephone": "+6562972828",
					"fax": "",
					"ribbon": "",
					"lat": "1.302393",
					"long": "103.857804",
					"state": "confirm",
					"near_by_facility": [],
					"images": [{"url": "https://example.com/hotel.jpg", "description": "-"}],
					"facilities": [],
					"id2": 0,
					"compliance_text": "unused"
				}],
				"city_ids": [],
				"country_ids": [],
				"landmark_ids": []
			}
		}
	}`

	var resp SearchResponse
	require.Nil(t, parseResponseBody([]byte(payload), &resp))
	require.Len(t, resp.Result.Response.HotelIDs, 1)

	hotel := resp.Result.Response.HotelIDs[0]
	assert.Equal(t, "2252", hotel.ID)
	assert.Equal(t, "4", hotel.Rating.String())
	assert.Equal(t, []string{"6840"}, hotel.ExternalCode["dida"])
	assert.Equal(t, "1516", hotel.Location.StateCode.String())
	assert.Equal(t, "197", hotel.Location.Country.String())
	assert.Equal(t, "1.302393", hotel.Lat)
	require.Len(t, hotel.Prices, 2)

	hotelBeds := hotel.Prices["HotelBeds"]
	cacheDate, cached := hotelBeds.LastCacheDate()
	assert.Equal(t, "", cacheDate)
	assert.False(t, cached)
	assert.Equal(t, "ROOM ONLY", hotelBeds.MealType)
	assert.Equal(t, FlexibleNumber(6377200), hotelBeds.Price)
	assert.Equal(t, "IDR", hotelBeds.Currency)
	assert.Equal(t, FlexibleNumber(0), hotelBeds.Prices.Sequence)
	assert.Equal(t, "hotelbeds", hotelBeds.Prices.Provider)
	assert.Equal(t, "wholesaler", hotelBeds.Prices.ProviderCategory)
	assert.Equal(t, FlexibleNumber(-575200), hotelBeds.Prices.Commission)
	require.Len(t, hotelBeds.Prices.CancellationPolicies, 1)
	policy := hotelBeds.Prices.CancellationPolicies[0]
	assert.Equal(t, FlexibleNumber(122.15), policy.ChargeRate)
	assert.Equal(t, "amount", policy.ChargeType.String())
	require.Len(t, hotelBeds.Prices.Rooms, 1)
	room := hotelBeds.Prices.Rooms[0]
	assert.Equal(t, "ROOM ONLY", room.Type.String())
	assert.Equal(t, 0, room.Type.Int())
	assert.Equal(t, 2, room.Pax.Adult)
	require.Len(t, room.NightlyPrices, 1)
	require.Len(t, room.NightlyPrices[0].ServiceCharges, 1)
	assert.Equal(t, FlexibleNumber(10), room.NightlyPrices[0].ServiceCharges[0].Sequence)
	require.Len(t, room.NightlyPrices[0].ServiceChargeSummary, 1)
	summary := room.NightlyPrices[0].ServiceChargeSummary[0]
	assert.Equal(t, FlexibleNumber(3051250), summary.BaseFare)
	assert.Equal(t, FlexibleNumber(-287600), summary.BaseCommission)
	assert.Equal(t, FlexibleNumber(3341350), summary.TotalPrice)
	assert.Equal(t, FlexibleNumber(3053750), summary.TotalNTAVendor)

	dida := hotel.Prices["ABC123"]
	cacheDate, cached = dida.LastCacheDate()
	assert.Equal(t, "2026-11-20", cacheDate)
	assert.True(t, cached)
	assert.False(t, dida.IsWithMeal.Bool())
	assert.Equal(t, FlexibleNumber(4967180), dida.Price)
	assert.Equal(t, "on_request", dida.Prices.Availability)
	assert.Equal(t, FlexibleNumber(5100000), dida.Prices.RecommendedSellingPrice)
	require.Len(t, dida.Prices.CancellationPolicies, 1)
	didaPolicy := dida.Prices.CancellationPolicies[0]
	assert.Equal(t, FlexibleNumber(2504957), didaPolicy.ChargeRate)
	assert.Equal(t, FlexibleNumber(0), didaPolicy.ReceiveAmount)
	assert.False(t, didaPolicy.CanCancel.Bool())
	assert.False(t, didaPolicy.IsNoShow.Bool())
}

func TestGetDetailsResponse_Decode(t *testing.T) {
	const payload = `{
		"jsonrpc": "2.0",
		"id": null,
		"result": {
			"error_code": 0,
			"error_msg": "",
			"response": {
				"request": {
					"checkin_date": "2026-12-10",
					"checkout_date": "2026-12-12",
					"destination_id": "SG7355",
					"hotel_id": "2252",
					"adult": 2,
					"child": 0,
					"child_ages": [],
					"room": 1,
					"nationality": "SG",
					"search_name": "Singapore"
				},
				"prices": [{
					"sequence": 0,
					"price_code": "5~4673988.0",
					"meal_type": "Room Only",
					"commission": 0,
					"price_total": 4673988,
					"price_total_currency": 4618488,
					"currency": "IDR",
					"message": "",
					"provider": "ABC123",
					"cancellation_policies": [{
						"date": "2026-11-05",
						"to_date": "",
						"received_amount": 0,
						"currency": "IDR",
						"description": "",
						"is_no_show": false,
						"cancellation_string": "No Cancellation on: 05 Nov 2026 onward(s)",
						"real_string": ["No Cancellation on: 05 Nov 2026 onward(s)"]
					}],
					"rooms": [{
						"sequence": 0,
						"description": "standard room,1 queen bed",
						"category": "1 Double",
						"type": 1,
						"pax": {"adult": 2, "child_ages": []},
						"commission": 0,
						"price_total": 4673988,
						"price_total_currency": 4618488,
						"supplements": [],
						"currency": "IDR",
						"nightly_prices": [],
						"images": [],
						"qty": 1,
						"available_qty": 0,
						"extra_bed": 0,
						"notes": [],
						"room_facilities": [],
						"room_size": {"size": 30, "unit": "m2"},
						"bedtype_options": []
					}],
					"availability": "available",
					"recommended_selling_price": 0
				}],
				"hotel_code": {
					"id": "2252",
					"name": "Holiday Inn Atrium",
					"rating": "4",
					"prices": {}
				},
				"prices_group_name": {
					"Standard Room": {"price_codes": ["5~4673988.0"]}
				}
			}
		}
	}`

	var resp GetDetailsResponse
	require.Nil(t, parseResponseBody([]byte(payload), &resp))

	data := resp.Result.Response
	assert.Equal(t, "2252", data.Request.HotelID)
	assert.Equal(t, "Singapore", data.Request.SearchName)
	require.Len(t, data.Prices, 1)
	price := data.Prices[0]
	assert.Equal(t, "5~4673988.0", price.PriceCode)
	assert.Equal(t, "ABC123", price.Provider)
	require.Len(t, price.CancellationPolicies, 1)
	assert.Equal(t, "2026-11-05", price.CancellationPolicies[0].Date)
	assert.Equal(t, "No Cancellation on: 05 Nov 2026 onward(s)", price.CancellationPolicies[0].CancellationString)
	require.Len(t, price.CancellationPolicies[0].RealString, 1)
	require.Len(t, price.Rooms, 1)
	assert.Equal(t, 1, price.Rooms[0].Type.Int())
	assert.Equal(t, "1", price.Rooms[0].Type.String())
	assert.Equal(t, FlexibleNumber(30), price.Rooms[0].RoomSize.Size)
	assert.Equal(t, "Holiday Inn Atrium", data.HotelCode.Name)
	require.Contains(t, data.PricesGroupName, "Standard Room")
}

func TestProvisionResponse_Decode(t *testing.T) {
	const payload = `{
		"jsonrpc": "2.0",
		"id": null,
		"result": {
			"error_code": 0,
			"error_msg": "",
			"response": {
				"sequence": 0,
				"price_code": "1013976947364014747",
				"meal_type": "RO",
				"commission": 0,
				"price_total": 4673988,
				"price_total_currency": 4618488,
				"currency": "IDR",
				"message": "",
				"provider": "dida",
				"provider_category": "wholesaler",
				"hotel_name": "Holiday Inn Atrium",
				"cancellation_policies": [{
					"date": "2026-11-05",
					"to_date": "",
					"received_amount": 0,
					"currency": "IDR",
					"description": "",
					"is_no_show": false,
					"cancellation_string": "No Cancellation on: 05 Nov 2026 onward(s)",
					"real_string": ["No Cancellation on: 05 Nov 2026 onward(s)"]
				}],
				"rooms": [{
					"sequence": 0,
					"description": "standard room,1 queen bed",
					"category": "1 Double",
					"type": 1,
					"pax": {"adult": 2, "child_ages": []},
					"commission": 0,
					"price_total": 4673988,
					"price_total_currency": 4618488,
					"supplements": [],
					"currency": "IDR",
					"nightly_prices": [{
						"sequence": 0,
						"date": "2026-12-10 00:00:00",
						"commission": 0,
						"price": 2336994,
						"price_currency": 2309244,
						"currency": "IDR",
						"payment_method": "direct_ho",
						"service_charges": [],
						"service_charge_summary": [{
							"pax_type": "ADT",
							"pax_count": 1,
							"base_fare": 2336994,
							"base_nta": 2336994,
							"base_hidden_fee_ho": 27750,
							"total_fare": 2336994,
							"total_nta": 2336994,
							"total_hidden_fee_ho": 27750
						}]
					}],
					"images": [],
					"qty": 1,
					"available_qty": 0,
					"extra_bed": 0,
					"notes": [],
					"room_facilities": [],
					"room_size": {"size": 0, "unit": ""},
					"bedtype_options": []
				}],
				"availability": "available",
				"recommended_selling_price": 0
			}
		}
	}`

	var resp ProvisionResponse
	require.Nil(t, parseResponseBody([]byte(payload), &resp))

	data := resp.Result.Response
	assert.Equal(t, "1013976947364014747", data.PriceCode)
	assert.NotEqual(t, "5~4673988.0", data.PriceCode)
	assert.Equal(t, "dida", data.Provider)
	assert.Equal(t, "wholesaler", data.ProviderCategory)
	assert.Equal(t, "Holiday Inn Atrium", data.HotelName)
	require.Len(t, data.Rooms, 1)
	require.Len(t, data.Rooms[0].NightlyPrices, 1)
	require.Len(t, data.Rooms[0].NightlyPrices[0].ServiceChargeSummary, 1)
	assert.Equal(t, FlexibleNumber(27750), data.Rooms[0].NightlyPrices[0].ServiceChargeSummary[0].BaseHiddenFeeHO)
}

func TestGetCancellationPolicyResponse_Decode(t *testing.T) {
	const payload = `{
		"jsonrpc": "2.0",
		"id": null,
		"result": {
			"error_code": 0,
			"error_msg": "",
			"response": {
				"hotel_name": "Holiday Inn Atrium",
				"policies": [{
					"date": "2026-11-05",
					"to_date": "",
					"received_amount": 0,
					"currency": "IDR",
					"description": "",
					"is_no_show": null,
					"cancellation_string": "No Cancellation on: 05 Nov 2026 onward(s)",
					"real_string": ["No Cancellation on: 05 Nov 2026 onward(s)"]
				}],
				"price_total": 4618488,
				"provider": "dida"
			}
		}
	}`

	var resp GetCancellationPolicyResponse
	require.Nil(t, parseResponseBody([]byte(payload), &resp))
	assert.Equal(t, "Holiday Inn Atrium", resp.Result.Response.HotelName)
	assert.Equal(t, "dida", resp.Result.Response.Provider)
	assert.Equal(t, FlexibleNumber(4618488), resp.Result.Response.PriceTotal)
	require.Len(t, resp.Result.Response.Policies, 1)
	assert.Equal(t, "2026-11-05", resp.Result.Response.Policies[0].Date)
}

func TestHotelVendorPrice_LastCacheStringFalse(t *testing.T) {
	var price HotelVendorPrice
	require.NoError(t, json.Unmarshal([]byte(`{"last_cache":"False"}`), &price))
	cacheDate, cached := price.LastCacheDate()
	assert.Equal(t, "", cacheDate)
	assert.False(t, cached)

	require.NoError(t, json.Unmarshal([]byte(`{"last_cache":true}`), &price))
	cacheDate, cached = price.LastCacheDate()
	assert.Equal(t, "", cacheDate)
	assert.True(t, cached)
}

// TestHotel_NumericRating covers real payloads where a hotel rating is a
// number (for example 0) instead of a string. One numeric rating used to fail
// the decode of the entire search response.
func TestHotel_NumericRating(t *testing.T) {
	var hotel Hotel
	require.NoError(t, json.Unmarshal([]byte(`{
		"id": "82672",
		"name": "Hotel Mi Bencoolen",
		"rating": 0,
		"external_code": {"dida": ["6840"]}
	}`), &hotel))

	assert.Equal(t, "82672", hotel.ID)
	assert.Equal(t, "0", hotel.Rating.String())
	assert.Equal(t, []string{"6840"}, hotel.ExternalCode["dida"])
}

// TestHotelLocation_BooleanZipcode covers vendors that send false instead of an
// empty zipcode string.
func TestHotelLocation_BooleanZipcode(t *testing.T) {
	var hotel Hotel
	require.NoError(t, json.Unmarshal([]byte(`{
		"id": "259557",
		"location": {"zipcode": false}
	}`), &hotel))

	assert.Equal(t, "", hotel.Location.Zipcode.String())
}
