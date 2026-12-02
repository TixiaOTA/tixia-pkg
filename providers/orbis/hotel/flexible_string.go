package hotel

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FlexibleString unmarshals JSON values returned as a string, bool, number, or
// null. Bool false (often used by Orbis for "no value") and null decode to an
// empty string.
type FlexibleString string

// String returns the string value.
func (s FlexibleString) String() string {
	return string(s)
}

// MarshalJSON encodes the value as a JSON string.
func (s FlexibleString) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(s))
}

// UnmarshalJSON accepts a JSON string, bool, number, or null.
func (s *FlexibleString) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*s = ""
		return nil
	}

	var asString string
	if err := json.Unmarshal(data, &asString); err == nil {
		*s = FlexibleString(asString)
		return nil
	}

	var asBool bool
	if err := json.Unmarshal(data, &asBool); err == nil {
		*s = ""
		return nil
	}

	var asNumber json.Number
	if err := json.Unmarshal(data, &asNumber); err == nil {
		*s = FlexibleString(asNumber.String())
		return nil
	}

	return fmt.Errorf("flexible string must be a string, bool, number, or null")
}

// FlexibleObjectString accepts a JSON string or object. Orbis returns fields
// such as estimated_currency as either a currency code string or an empty
// object; object payloads are retained verbatim in Raw for callers that need
// them, while Value stays empty.
type FlexibleObjectString struct {
	Value string          `json:"value,omitempty"`
	Raw   json.RawMessage `json:"-"`
}

// String returns the string value, if the field was a string.
func (s FlexibleObjectString) String() string {
	return s.Value
}

// MarshalJSON encodes the original object or the string value.
func (s FlexibleObjectString) MarshalJSON() ([]byte, error) {
	if len(s.Raw) > 0 {
		return s.Raw, nil
	}
	return json.Marshal(s.Value)
}

// UnmarshalJSON accepts a JSON string, object, null, bool, or number.
func (s *FlexibleObjectString) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*s = FlexibleObjectString{}
		return nil
	}
	if strings.HasPrefix(trimmed, "{") {
		var raw json.RawMessage
		if err := json.Unmarshal(data, &raw); err != nil {
			return fmt.Errorf("flexible object string: invalid object: %w", err)
		}
		*s = FlexibleObjectString{Raw: raw}
		return nil
	}
	if strings.HasPrefix(trimmed, "\"") {
		var asString string
		if err := json.Unmarshal(data, &asString); err != nil {
			return fmt.Errorf("flexible object string: invalid string: %w", err)
		}
		*s = FlexibleObjectString{Value: asString}
		return nil
	}

	var flexible FlexibleString
	if err := flexible.UnmarshalJSON(data); err != nil {
		return fmt.Errorf("flexible object string: %w", err)
	}
	*s = FlexibleObjectString{Value: flexible.String()}
	return nil
}
