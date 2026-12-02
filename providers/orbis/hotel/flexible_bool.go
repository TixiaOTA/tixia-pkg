package hotel

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// FlexibleBool unmarshals JSON values returned as a bool, a string
// ("true"/"false"/"0"/"1"), a number, or null. Null is treated as false.
type FlexibleBool bool

// Bool returns the boolean value.
func (b FlexibleBool) Bool() bool {
	return bool(b)
}

// MarshalJSON encodes the value as a JSON bool.
func (b FlexibleBool) MarshalJSON() ([]byte, error) {
	return json.Marshal(bool(b))
}

// UnmarshalJSON accepts a JSON bool, string, number, or null.
func (b *FlexibleBool) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*b = false
		return nil
	}

	var asBool bool
	if err := json.Unmarshal(data, &asBool); err == nil {
		*b = FlexibleBool(asBool)
		return nil
	}

	var asString string
	if err := json.Unmarshal(data, &asString); err == nil {
		if asString == "" {
			*b = false
			return nil
		}
		parsed, err := strconv.ParseBool(asString)
		if err != nil {
			return fmt.Errorf("flexible bool string %q is not a valid bool", asString)
		}
		*b = FlexibleBool(parsed)
		return nil
	}

	var asNumber json.Number
	if err := json.Unmarshal(data, &asNumber); err == nil {
		i, err := asNumber.Int64()
		if err != nil {
			return fmt.Errorf("flexible bool number %q is not a valid integer", asNumber)
		}
		*b = FlexibleBool(i != 0)
		return nil
	}

	return fmt.Errorf("flexible bool must be a bool, string, number, or null")
}
