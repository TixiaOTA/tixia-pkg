package hotel

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// IntOrString unmarshals a JSON integer or string. Orbis returns room.type as
// a number for some vendors and as a descriptive string (for example
// "ROOM ONLY") for others. Use Int to read numeric values and String to read
// the original representation.
type IntOrString string

// Int parses the value as an integer, returning zero when it is not numeric.
func (v IntOrString) Int() int {
	i, err := strconv.Atoi(string(v))
	if err != nil {
		return 0
	}
	return i
}

// String returns the raw string representation.
func (v IntOrString) String() string {
	return string(v)
}

// MarshalJSON encodes numeric values as numbers and other values as strings.
func (v IntOrString) MarshalJSON() ([]byte, error) {
	if i, err := strconv.Atoi(string(v)); err == nil {
		return json.Marshal(i)
	}
	return json.Marshal(string(v))
}

// UnmarshalJSON accepts a JSON integer, numeric string, non-numeric string,
// empty string, or null.
func (v *IntOrString) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*v = ""
		return nil
	}

	var asInt int
	if err := json.Unmarshal(data, &asInt); err == nil {
		*v = IntOrString(strconv.Itoa(asInt))
		return nil
	}

	var asString string
	if err := json.Unmarshal(data, &asString); err == nil {
		*v = IntOrString(asString)
		return nil
	}

	return fmt.Errorf("int or string must be a number, string, or null")
}
