package hotel

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// FlexibleNumber unmarshals JSON numbers returned as either numbers or
// strings. Empty strings and null are treated as zero.
type FlexibleNumber float64

// Float64 returns the numeric value.
func (n FlexibleNumber) Float64() float64 {
	return float64(n)
}

// Int64 truncates the numeric value to an integer.
func (n FlexibleNumber) Int64() int64 {
	return int64(n)
}

// MarshalJSON encodes the value as a JSON number.
func (n FlexibleNumber) MarshalJSON() ([]byte, error) {
	return json.Marshal(float64(n))
}

// UnmarshalJSON accepts a JSON number, a numeric string, an empty string, or null.
func (n *FlexibleNumber) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*n = 0
		return nil
	}

	var asNumber float64
	if err := json.Unmarshal(data, &asNumber); err == nil {
		*n = FlexibleNumber(asNumber)
		return nil
	}

	var asString string
	if err := json.Unmarshal(data, &asString); err == nil {
		if asString == "" {
			*n = 0
			return nil
		}
		parsed, err := strconv.ParseFloat(asString, 64)
		if err != nil {
			return fmt.Errorf("flexible number string %q is not a valid number", asString)
		}
		*n = FlexibleNumber(parsed)
		return nil
	}

	return fmt.Errorf("flexible number must be a number, string, or null")
}
