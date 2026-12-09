# Orbis Hotel Provider

A Go client library for the Orbis Hotel API, providing hotel availability search, room details, provisioning, booking, booking status, and refund/cancellation operations.

## Overview

The `hotel` package enables you to:

- Authenticate with Orbis (`signin`) and cache the 20-minute signature for reuse
- Search hotel availability by destination
- Retrieve hotel room prices and cancellation policies
- Refresh a selected price through `provision`
- Create bookings with passengers, contact, and booker data
- Retrieve a booking summary and current state
- Simulate and execute refunds/cancellations
- Retry idempotent read requests while never retrying `booked` or `cancel_booking`
- Trace and log every provider call with OpenTelemetry and structured logging

## Installation

```bash
go get github.com/TixiaOTA/tixia-pkg/providers/orbis/hotel
```

## Configuration

### Client Configuration

```go
package main

import (
    "context"
    "log"

    "github.com/TixiaOTA/tixia-pkg/logger"
    "github.com/TixiaOTA/tixia-pkg/providers/orbis/hotel"
)

func main() {
    log := logger.New(logger.Config{
        Level:      "info",
        JSONOutput: false,
    })

    client, err := hotel.New(hotel.Config{
        BaseURL: "https://apiinternal.orbisway.com/",
        Credentials: hotel.Credentials{
            User:     "your-username",
            Password: "your-password",
            APIKey:   "your-api-key",
        },
        // Optional. Defaults to 3 retries, 5s initial backoff,
        // 15s max backoff, 2x multiplier.
        RetryConfig: nil,
    }, log)
    if err != nil {
        log.Fatal(err)
    }

    signature, err := client.SignIn(context.Background())
    if err != nil {
        log.Fatal(err)
    }
    _ = signature // Cache the signature for up to 20 minutes.
}
```

### Configuration Fields

- **BaseURL** (`string`, required): Orbis API base URL. A trailing slash is trimmed.
- **Credentials** (`Credentials`, required): `User`, `Password`, and `APIKey` used only by `SignIn`.
- **RetryConfig** (`*client.RetryConfig`, optional): HTTP retry policy. Defaults to 3 retries, 5 second initial backoff, 15 second max backoff, and a 2x multiplier.

## Usage

### Sign In and Cache the Signature

The signature is valid for 20 minutes. `SignIn` is public so the backend can cache and reuse it; the client does **not** sign in implicitly for every request.

```go
signInResp, providerErr := client.SignIn(ctx)
if providerErr != nil {
    log.Fatal(providerErr)
}
signature := signInResp.Result.Response.Signature
```

Every other request carries the signature in its request struct. It is sent only in the `signature` HTTP header and is never serialized into the JSON body:

```go
req := hotel.SearchRequest{
    Signature:     signature,
    CheckinDate:   "2026-12-10", // YYYY-MM-DD
    CheckoutDate:  "2026-12-12", // YYYY-MM-DD
    DestinationID: "SG7355",
    Adult:         2,
    Child:         0,
    ChildAges:     []int{},
    Room:          1,
    Nationality:   "SG",
}
```

### Search Hotels

```go
searchResp, providerErr := client.Search(ctx, req)
if providerErr != nil {
    log.Fatal(providerErr)
}

for _, hotel := range searchResp.Result.Response.HotelIDs {
    log.Printf("%s (%s)", hotel.Name, hotel.ID)
    // search "prices" is a map keyed by vendor display name.
    for vendorName, vendorPrice := range hotel.Prices {
        cacheDate, fromCache := vendorPrice.LastCacheDate()
        log.Printf("  %s: %.2f %s (cache: %v %s)",
            vendorName,
            vendorPrice.Price.Float64(),
            vendorPrice.Currency,
            fromCache,
            cacheDate,
        )
    }
}
```

### Get Hotel Details

```go
detailsResp, providerErr := client.GetDetails(ctx, hotel.GetDetailsRequest{
    Signature:     signature,
    CheckinDate:   "2026-12-10",
    CheckoutDate:  "2026-12-12",
    DestinationID: "SG7355",
    HotelID:       "2252",
    Adult:         2,
    Child:         0,
    ChildAges:     []int{},
    Room:          1,
    Nationality:   "SG",
})
if providerErr != nil {
    log.Fatal(providerErr)
}

for _, price := range detailsResp.Result.Response.Prices {
    log.Printf("%s %s", price.PriceCode, price.Provider)
}
```

### Get Cancellation Policy

```go
policyResp, providerErr := client.GetCancellationPolicy(ctx, hotel.GetCancellationPolicyRequest{
    Signature: signature,
    HotelCode: "2252",
    PriceCode: "5~4673988.0",
})
```

### Provision a Price

`Provision` returns a **new** `price_code`. The code from search/details is not accepted by `booked`; use the provisioned code.

```go
provisionResp, providerErr := client.Provision(ctx, hotel.ProvisionRequest{
    Signature: signature,
    HotelCode: "2252",
    PriceCode: "5~4673988.0", // search/detail price code
    Provider:  "dida",
})
if providerErr != nil {
    log.Fatal(providerErr)
}

newPriceCode := provisionResp.Result.Response.PriceCode
// Example: "1013976947364014747"
```

### Create a Booking

```go
bookingResp, providerErr := client.CreateBooking(ctx, hotel.CreateBookingRequest{
    Signature:  signature,
    HotelCode:  "2252",
    PriceCodes: newPriceCode, // from provision
    Passengers: []hotel.BookedPassenger{{
        PaxType:                     hotel.PaxTypeAdult,
        FirstName:                   "FIRMAN",
        LastName:                    "KASLANA",
        Title:                       "MR",
        NationalityCode:             "ID",
        IdentityCountryOfIssuedCode: "ID",
    }},
    Contact: []hotel.BookedContact{{
        Title:           "MR",
        FirstName:       "VINCENT",
        LastName:        "KASLANA",
        Email:           "vincent@example.com",
        CallingCode:     "62",
        Mobile:          "85645198198",
        NationalityCode: "ID",
    }},
    Booker: hotel.BookedContact{
        Title:           "MR",
        FirstName:       "VINCENT",
        LastName:        "KASLANA",
        Email:           "vincent@example.com",
        CallingCode:     "62",
        Mobile:          "85645198198",
        NationalityCode: "ID",
    },
    SpecialRequest: "Room 1: Non-Smoking; High Floor",
    ForceIssued:    true, // send kwargs.force_issued = "True"
})
```

`ForceIssued` asks the vendor to issue the reservation during `booked` instead of leaving it held. It is the typed form of the undocumented `kwargs.force_issued = "True"` flag from the API sample; `hotel.KwargForceIssued` and `hotel.KwargForceIssuedValue` name the raw key and value if you need to set it through `Kwargs`. When both are set, `ForceIssued` wins.

The live `booked` response is the full reservation object, the same shape returned by `get_summary_booking`. `CreateBookingResponse.Result.Response` is a `BookedResponse` (an embedded `BookingData`) that exposes the modelled reservation fields plus `Raw map[string]json.RawMessage`.

`CreateBooking` returns a provider error when the response has no `order_number`, but still returns the decoded response so the caller can reconcile. A PNR is not required: while a booking is `halt_booked`, Orbis leaves the top-level `pnr` empty and uses `"0"` in `provider_bookings`; use `VendorPNR()` once the reservation is issued.

```go
booking := bookingResp.Result.Response
log.Printf("booked: %s state=%s", booking.OrderNumber, booking.State)
// booked: RESV.2612074301267 state=halt_booked

if booking.IsHalted() {
    // Created but held for review: poll GetBookingSummary with
    // booking.OrderNumber once the vendor issues a PNR.
}
```

### Get Booking Summary

```go
summaryResp, providerErr := client.GetBookingSummary(ctx, hotel.GetBookingSummaryRequest{
    Signature:   signature,
    OrderNumber: "RESV.2609232401195",
    IssuedName:  "1879406431",
    Provider:    "dida",
})
if providerErr != nil {
    log.Fatal(providerErr)
}
log.Printf("state: %s", summaryResp.Result.Response.State)
```

### Check and Execute a Refund

```go
refundResp, err := usecase.RefundBooking(ctx, hotel.RefundBookingRequest{
    Signature:   signature,
    OrderNumber: "RESV.2609232401195",
    IssuedName:  "1879406431",
    Provider:    "dida",
    Proceed:     false, // quote only
})
```

Set `Proceed: true` to run `cancel_booking` after a successful quote.

### High-Level BookHotel Usecase

`BookHotel` validates the request, calls `Provision` using the search price code, and then calls `CreateBooking` with the provisioned price code:

```go
usecase := hotel.NewUsecase(client)

passengers := []hotel.BookedPassenger{{
    PaxType:                     hotel.PaxTypeAdult,
    FirstName:                   "FIRMAN",
    LastName:                    "KASLANA",
    Title:                       "MR",
    NationalityCode:             "ID",
    IdentityCountryOfIssuedCode: "ID",
}}
contacts := []hotel.BookedContact{{
    Title:           "MR",
    FirstName:       "VINCENT",
    LastName:        "KASLANA",
    Email:           "vincent@example.com",
    CallingCode:     "62",
    Mobile:          "85645198198",
    NationalityCode: "ID",
}}
booker := contacts[0]

response, err := usecase.BookHotel(ctx, hotel.BookHotelRequest{
    Signature:  signature,
    HotelCode:  "2252",
    PriceCode:  "5~4673988.0", // search/detail code
    Provider:   "dida",
    Passengers: passengers,
    Contact:    contacts,
    Booker:     booker,
})
```

## API Reference

### Client Methods

All methods accept a `context.Context`. Request structs carry `Signature` as a header-only `json:"-"` field, and every `Validate()` method requires it except `SignIn`, which uses `Config.Credentials`.

#### SignIn

```go
func (c Client) SignIn(ctx context.Context) (*SignInResponse, *ProviderError)
```

- **Timeout**: 30 seconds
- **Retries**: default retry policy
- **Response**: `Result.Response.Signature` (valid for 20 minutes)

#### SignOut

```go
func (c Client) SignOut(ctx context.Context, request SignOutRequest) (*SignOutResponse, *ProviderError)
```

- **Request**: `Signature`
- **Timeout**: 30 seconds
- **Retries**: default retry policy

#### GetBalance

```go
func (c Client) GetBalance(ctx context.Context, request GetBalanceRequest) (*GetBalanceResponse, *ProviderError)
```

- **Request**: `Signature`
- **Response**: `Balance`, `CreditLimit`, `Currency`
- **Timeout**: 30 seconds
- **Retries**: default retry policy

#### Search

```go
func (c Client) Search(ctx context.Context, request SearchRequest) (*SearchResponse, *ProviderError)
```

- **Request**: `Signature`, `CheckinDate`, `CheckoutDate`, `DestinationID`, `Adult` (1-9), `Child` (0-9), `ChildAges` (`len == Child`), `Room` (1..Adult), `Nationality` (ISO-2), optional `SearchName`
- **Response**: `Result.Response.HotelIDs []Hotel`; each hotel's `Prices` is `map[string]HotelVendorPrice`
- **Timeout**: 120 seconds
- **Retries**: default retry policy

#### GetDetails

```go
func (c Client) GetDetails(ctx context.Context, request GetDetailsRequest) (*GetDetailsResponse, *ProviderError)
```

- **Action**: `get_details` (the action-list table's `search_detail` is not used by the specification's samples)
- **Request**: same as `Search` plus required `HotelID`
- **Response**: flat `Prices []Price`, `HotelCode`, raw `PricesGroupName`
- **Timeout**: 30 seconds
- **Retries**: default retry policy

#### GetCancellationPolicy

```go
func (c Client) GetCancellationPolicy(ctx context.Context, request GetCancellationPolicyRequest) (*GetCancellationPolicyResponse, *ProviderError)
```

- **Request**: `Signature`, `HotelCode`, `PriceCode`
- **Response**: `Policies []CancellationPolicy`
- **Timeout**: 30 seconds
- **Retries**: default retry policy

#### Provision

```go
func (c Client) Provision(ctx context.Context, request ProvisionRequest) (*ProvisionResponse, *ProviderError)
```

- **Request**: `Signature`, `HotelCode`, `PriceCode`, `Provider`
- **Response**: `ProvisionData` (all `Price` fields plus `ProviderCategory`, `HotelName`). `PriceCode` is a new code required by `CreateBooking`.
- **Timeout**: 30 seconds
- **Retries**: default retry policy

#### CreateBooking

```go
func (c Client) CreateBooking(ctx context.Context, request CreateBookingRequest) (*CreateBookingResponse, *ProviderError)
```

- **Request**: `Signature`, `HotelCode`, `PriceCodes`, `Passengers`, `Contact`, `Booker`, optional `SpecialRequest`, optional `SearchData`, optional `Kwargs`
- **Response**: `BookedResponse` with optional `OrderNumber`, `PNR`, `State`, and raw fields
- **Timeout**: 30 seconds
- **Retries**: **none** (prevents duplicate reservations)

#### GetBookingSummary

```go
func (c Client) GetBookingSummary(ctx context.Context, request GetBookingSummaryRequest) (*GetBookingSummaryResponse, *ProviderError)
```

- **Request**: `Signature`, `OrderNumber`, `IssuedName`, `Provider`
- **Response**: identity/state, contact/booker, financials, passengers, hotel info, `HotelRooms`, and `ProviderBookings`
- **Timeout**: 30 seconds
- **Retries**: default retry policy

#### CheckRefundAmount

```go
func (c Client) CheckRefundAmount(ctx context.Context, request CheckRefundAmountRequest) (*CheckRefundAmountResponse, *ProviderError)
```

- **Request**: `Signature`, `OrderNumber`, `IssuedName`, `Provider`
- **Response**: `RefundFee []RefundFee`, `CancellationPolicy []string`, `RefundAmount`
- **Timeout**: 30 seconds
- **Retries**: default retry policy

#### CancelBooking

```go
func (c Client) CancelBooking(ctx context.Context, request CancelBookingRequest) (*CancelBookingResponse, *ProviderError)
```

- **Request**: `Signature`, `OrderNumber`, `IssuedName`, `Provider`
- **Response**: `Result.Response` (`RefundFee`) with `PNR`, `ReceivedAmount`, `Status`, `RefundCode`, and related fields
- **Timeout**: 30 seconds
- **Retries**: **none** (prevents duplicate refunds)

### Usecase Methods

#### BookHotel

```go
func (u *Usecase) BookHotel(ctx context.Context, request BookHotelRequest) (*BookHotelResponse, error)
```

Validates the request, provisions the price, and books using the provisioned `price_code`. Returns both provider responses.

#### RefundBooking

```go
func (u *Usecase) RefundBooking(ctx context.Context, request RefundBookingRequest) (*RefundBookingResponse, error)
```

Always calls `CheckRefundAmount` first. Calls `CancelBooking` only when `Proceed` is true. If cancellation fails, the quote is returned alongside the error for reconciliation.

## Error Handling

Provider errors use `*ProviderError`:

```go
type ProviderError struct {
    Code    ErrorCode
    Message string
}

// Error() returns:
// Orbis hotel error (code 4023): Reservation not found
```

A provider error is returned when `result.error_code != 0` or `result.error_msg != ""`, even if the HTTP status is 200. Transport failures and non-200 responses use `ErrorInternal` (`500`). Request validation failures use `ErrorInvalidInput` (`400`).

| Code | Constant | Meaning |
| --- | --- | --- |
| 0 | `ErrorSuccess` | Success |
| 400 | `ErrorInvalidInput` | Client-side validation failure |
| 500 | `ErrorInternal` | Client-side/transport failure |
| 4001 | `InvalidActionType` | Invalid action type |
| 4002 | `ErrorValidatingCredential` | Credential validation failed |
| 4003 | `SessionExpired` | Session expired |
| 4004 | `PermissionDenied` | Permission denied |
| 4005 | `ProviderUnavailable` | Provider unavailable |
| 4006 | `PriceChanged` | Price changed |
| 4011 | `MissingRequirements` | Missing requirements |
| 4012 | `DuplicateSession` | Duplicate session |
| 4013 | `DataValidationError` | Data validation error |
| 4014 | `AlreadyCalledFunction` | Function already called |
| 4017 | `FailedToGetBooking` | Failed to get booking |
| 4018 | `AccessRestriction` | Access restriction |
| 4019 | `FailedToReissue` | Failed to reissue |
| 4022 | `CancelBookingFailed` | Cancel booking failed |
| 4023 | `ReservationNotFound` | Reservation not found |
| 4024 | `VendorSessionExpired` | Vendor session expired |
| 4027 | `NotEnoughVendorBalance` | Not enough vendor balance |
| 4029 | `FailedIssued` | Failed issued |
| 4030 | `UserBanned` | User banned |
| 4032 | `FailedTransaction` | Failed transaction |
| 4033 | `FailedToExecutePayment` | Failed to execute payment |
| 4043 | `CancelNotAvailable` | Cancel not available |
| 4044 | `SplitNotAvailable` | Split not available |

```go
resp, providerErr := client.Search(ctx, request)
if providerErr != nil {
    var providerErrTyped *hotel.ProviderError
    if errors.As(providerErr, &providerErrTyped) && providerErrTyped.Code == hotel.SessionExpired {
        // Sign in again and retry the operation with a fresh signature.
    }
}
```

## Data Models

See the `models_*.go` files for complete definitions. Key types:

- `SearchRequest` / `SearchResponse` / `Hotel` / `HotelVendorPrice` (`models_search.go`).
  `Hotel.ExternalCode` maps a vendor to its external hotel codes.
- `GetDetailsRequest` / `GetDetailsData` / `Price` / `Room` / `NightlyPrice` / `ServiceCharge` / `ServiceChargeSummary` (`models_detail.go`)
- `CancellationPolicy` (`models_detail.go`): one tolerant union of the search shape and the details/provision shape
- `ProvisionRequest` / `ProvisionResponse` / `ProvisionData` (`models_provision.go`)
- `CreateBookingRequest` / `BookedResponse` / `BookingData` (`models_booking.go`)
- `CheckRefundAmountRequest` / `CancelBookingRequest` / `RefundFee` (`models_refund.go`)

`SearchResponse.Raw`, `GetDetailsResponse.Raw`, `ProvisionResponse.Raw`, and `GetBalanceResponse.Raw` (all `json:"-"`) hold the original JSON-RPC response body for successful `Search`, `GetDetails`, `Provision`, and `GetBalance` calls. Use them to re-decode exact decimal tokens, such as `232.08` or `result.response.balance`, that `FlexibleNumber` has already converted to `float64`; `Raw` is nil when the call fails.

### Flexible Types

Orbis is inconsistent about scalar types. The package uses:

- `FlexibleNumber`: number, numeric string, empty string, or null
- `FlexibleBool`: bool, string (`"true"`, `"False"`, `"0"`, `"1"`), number, or null
- `FlexibleString`: string, bool, number, or null. Real search payloads return
  `rating` as a number for some hotels (for example `0`) and `zipcode` as
  `false`; both are decoded through this type.
- `IntOrString`: `room.type` as an integer or a descriptive string such as `"ROOM ONLY"`
- `FlexibleObjectString`: `estimated_currency` as an object or a string
- `json.RawMessage` + `HotelVendorPrice.LastCacheDate()`: `last_cache` as `false`, a `YYYY-MM-DD` date, or the string `"False"`

## Documented Quirks and Decisions

- **Provision rotates the price code.** Searching returns a code such as `5~4673988.0`; `provision` returns a new code such as `1013976947364014747`, which is what `booked` expects. `BookHotel` always uses the provisioned code.
- **Two cancellation-policy shapes.** Search returns `sequence`/`from_date`/`charge_rate`/`receive_amount`/`can_cancel`, while details/provision/`get_cancellation_policy` return `date`/`received_amount`/`cancellation_string`/`real_string`. Both decode into `CancellationPolicy`.
- **`search.prices` is a vendor-keyed map.** `get_details.prices` is a flat array. They are modelled separately as `HotelVendorPrice` and `Price`.
- **`get_details` vs `search_detail`.** The action-list table says `search_detail`, but §3.5 and every sample use `get_details`; this package uses `get_details`.
- **`child_ages` / `room` types.** The request table says `child_ages` is a string and `room` is a list, but all samples use an integer array and an integer. This package sends `[]int` and `int`.
- **`rating`, `lat`, `long` are strings** in most responses. `rating` can also
  be a number (`0`), and `zipcode` can be `false`, so both use `FlexibleString`.
- **`external_code` maps vendor to external hotel codes**, for example
  `{"dida": ["6840"], "hotelbeds": ["74285"]}`. It is modelled as
  `Hotel.ExternalCode map[string][]string`.
- **`provider_category`** (for example `wholesaler`) is present on search and
  detail prices and is exposed as `Price.ProviderCategory`.
- **`commission` values are negative** in samples and are kept as returned.
- **`force_issued` is only in the sample.** The `booked` request table does not
  document `kwargs`, but the sample sends `{"force_issued": "True"}` to issue the
  reservation immediately. It is exposed as the typed `ForceIssued` field and the
  `KwargForceIssued` key; the value sent is the string `"True"`.
- **`booked` returns the reservation, not `{}`.** The live payload matches
  `get_summary_booking`, including `hotel_rooms`, `provider_bookings`, and
  `user_context`. While a booking is `halt_booked`, the top-level `pnr` is empty,
  `provider_bookings[].pnr` is `"0"`, and `provider_bookings[].total_price` is
  `0`.

## Live Integration Tests

`live_integration_test.go` is guarded by the `integration` build tag, so it is
never compiled or run by `go test ./...` or CI. It drives the real client
against the Orbis development environment and records every request/response
through a local proxy.

### Required environment

| Variable | Required | Default | Description |
|---|---|---|---|
| `ORBIS_USER` | yes | - | Sign-in user |
| `ORBIS_PASSWORD` | yes | - | Sign-in password |
| `ORBIS_API_KEY` | yes | - | Sign-in API key |
| `ORBIS_BASE_URL` | no | `https://apiinternal.orbisway.com` | API host |
| `ORBIS_DESTINATION_ID` | no | `SG7355` | Search destination |
| `ORBIS_HOTEL_ID` | no | first hotel with a price | Hotel used for details |
| `ORBIS_CHECKIN_DATE` | no | today + 30 days | `YYYY-MM-DD` |
| `ORBIS_CHECKOUT_DATE` | no | today + 32 days | `YYYY-MM-DD` |
| `ORBIS_ADULT` | no | `2` | Adults per room |
| `ORBIS_CHILD` | no | `0` | Children per room |
| `ORBIS_ROOM` | no | `1` | Room count |
| `ORBIS_NATIONALITY` | no | `SG` | ISO-2 nationality |
| `ORBIS_DUMP_DIR` | no | `/tmp/orbis-hotel-live/<timestamp>` | Dump directory |
| `ORBIS_ORDER_NUMBER` | no | - | Verifies an existing booking |
| `ORBIS_ISSUED_NAME` | no | - | Vendor PNR for the existing booking |
| `ORBIS_PROVIDER` | no | - | Vendor code for the existing booking |
| `ORBIS_ENABLE_BOOKING` | no | `false` | Creates a **real** reservation |
| `ORBIS_PASSENGERS_JSON` | no | `testdata/live_booking.json` | JSON array of `BookedPassenger`; overrides the fixture |
| `ORBIS_CONTACT_JSON` | no | `testdata/live_booking.json` | JSON array of `BookedContact`; overrides the fixture |
| `ORBIS_BOOKER_JSON` | no | fixture booker or first contact | `BookedContact` object; overrides the fixture |
| `ORBIS_SPECIAL_REQUEST` | no | - | Free-text special request |
| `ORBIS_BOOKING_KWARGS_JSON` | no | - | Extra `kwargs` map, e.g. `{"force_issued":"True"}` |

### Read-only run

```bash
export ORBIS_USER="your-user"
export ORBIS_PASSWORD="your-password"
export ORBIS_API_KEY="your-api-key"

go test -tags=integration ./providers/orbis/hotel \
  -run TestOrbisHotelLive -v -timeout 10m
```

The read-only flow calls, in order: `SignIn`, `GetBalance`, `Search`,
`GetDetails`, `GetCancellationPolicy`, and `Provision`. It logs the number of
hotels/prices, the observed `prices_group_name` keys, both cancellation-policy
shapes, and the `price_code` rotation performed by `provision`.

### Dumps

Every exchange is written to `ORBIS_DUMP_DIR` as `NNN_<action>.json` with the
request and response payloads:

- Credentials (`user`, `password`, `api_key`) and the session signature are
  redacted, including inside the sign-in response.
- Booking dumps contain passenger/contact data. Files are written with mode
  `0600`; treat the directory as sensitive and delete it after inspection.

This is how the still-unverified payloads are meant to be confirmed:

- `prices_group_name`: inspect `*_get_details.json` and the logged keys.
- Destination lists: inspect `*_search.json` (`city_ids`, `country_ids`,
  `destination_ids`, `landmark_ids`).
- Booking states for polling: the booked response confirms `halt_booked`; the
  test calls `get_summary_booking` once a vendor PNR exists.

### Booking verification (creates a real reservation)

Booking identities come from
[`testdata/live_booking.json`](testdata/live_booking.json): two adults plus a
contact/booker with a placeholder `example.com` email. Edit that file to change
the names, nationality, or contact details for the dev environment.

`ORBIS_PASSENGERS_JSON`, `ORBIS_CONTACT_JSON`, and `ORBIS_BOOKER_JSON` override
the fixture when set. The passenger count must equal
`ORBIS_ADULT + ORBIS_CHILD`; the test fails before calling `booked` otherwise.

```bash
export ORBIS_ENABLE_BOOKING=1
# Mirrors the documented booked sample.
export ORBIS_BOOKING_KWARGS_JSON='{"force_issued":"True"}'

go test -tags=integration ./providers/orbis/hotel \
  -run TestOrbisHotelLive -v -timeout 10m
```

The booking is created with the `price_code` returned by `provision`, exactly
like the `BookHotel` usecase. When `booked` returns a vendor PNR, the test
immediately calls `GetBookingSummary` and the read-only `CheckRefundAmount`
simulation. A `halt_booked` reservation has no PNR yet, so that step is skipped.

### Verify an existing booking

```bash
export ORBIS_ORDER_NUMBER="RESV.2609232401195"
export ORBIS_ISSUED_NAME="1879406431"
export ORBIS_PROVIDER="dida"

go test -tags=integration ./providers/orbis/hotel \
  -run TestOrbisHotelLive -v -timeout 10m
```

`cancel_booking` is intentionally not automated because it moves real money.
Call `CancelBooking` explicitly only after the refund quote has been reviewed.

## Pending Live API Verification

The following items are implemented defensively and must be confirmed against the live API before strict enforcement:

1. **`prices_group_name`.** The detail sample shows only `{...}`. It is decoded as `map[string]json.RawMessage` in `GetDetailsData`.
2. **Destination lookup.** The response documentation lists `destination_ids`, but a real 169-hotel search response returns empty `city_ids`, `country_ids`, and `landmark_ids` and no `destination_ids` at all. Those lists are kept as raw JSON. There is no documented destination-name lookup endpoint yet.
3. **`search_data` for `booked`.** The table marks it mandatory and names its room count `rooms`, while the booked sample omits it entirely. It is optional here and uses `rooms` when provided.
4. **`refund_fee` shape.** The text types it as a dict, but the `check_refund_amount` sample returns an array. It is modelled as `[]RefundFee`; `cancel_booking` returns a single object and is modelled as `RefundFee`.
5. **Charge types beyond the codeset.** Samples include `FARE`, `TAX`, `RAC`, `DISC`, `ROC`, `RACHSP`, `ROCHSP`, `ROCUA`, and `RACUA`, although the codeset documents only three. Charge types are plain strings.
6. **`payment_acquirer_fee`, `hcn`, and `customer_parent_ext_field` placement.** The summary sample's indentation is ambiguous; they are modelled at the top level of `BookingData`.
7. **Booking state values.** `halt_booked` and `issued` are confirmed live. `BookHotel` does not poll: a halted reservation needs a later `GetBookingSummary` once the vendor issues a PNR. Other terminal states are still unverified.

## Examples

### Complete Booking Workflow

```go
package main

import (
    "context"
    "log"

    "github.com/TixiaOTA/tixia-pkg/logger"
    "github.com/TixiaOTA/tixia-pkg/providers/orbis/hotel"
)

func main() {
    ctx := context.Background()

    log := logger.New(logger.Config{Level: "info", JSONOutput: false})
    client, err := hotel.New(hotel.Config{
        BaseURL: "https://apiinternal.orbisway.com/",
        Credentials: hotel.Credentials{
            User:     "your-username",
            Password: "your-password",
            APIKey:   "your-api-key",
        },
    }, log)
    if err != nil {
        log.Fatal(err)
    }

    signIn, providerErr := client.SignIn(ctx)
    if providerErr != nil {
        log.Fatal(providerErr)
    }
    signature := signIn.Result.Response.Signature

    usecase := hotel.NewUsecase(client)

    passengers := []hotel.BookedPassenger{{
        PaxType:                     hotel.PaxTypeAdult,
        FirstName:                   "FIRMAN",
        LastName:                    "KASLANA",
        Title:                       "MR",
        NationalityCode:             "ID",
        IdentityCountryOfIssuedCode: "ID",
    }}
    contacts := []hotel.BookedContact{{
        Title:           "MR",
        FirstName:       "VINCENT",
        LastName:        "KASLANA",
        Email:           "vincent@example.com",
        CallingCode:     "62",
        Mobile:          "85645198198",
        NationalityCode: "ID",
    }}

    booking, err := usecase.BookHotel(ctx, hotel.BookHotelRequest{
        Signature:  signature,
        HotelCode:  "2252",
        PriceCode:  "5~4673988.0",
        Provider:   "dida",
        Passengers: passengers,
        Contact:    contacts,
        Booker:     contacts[0],
    })
    if err != nil {
        log.Fatal(err)
    }

    reservation := booking.Reservation()
    if reservation == nil {
        log.Fatal("booked returned no reservation")
    }

    log.Printf("booked: %s state=%s", reservation.OrderNumber, reservation.State)
    if reservation.IsHalted() {
        // Created but held for review. Poll GetBookingSummary with
        // reservation.OrderNumber once the vendor issues a PNR.
    }
}
```

## License

This package is part of the TixiaOTA project.
