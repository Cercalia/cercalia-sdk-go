package cercalia

import (
	"strconv"
)

// Coordinate represents a geographic coordinate (latitude, longitude).
type Coordinate struct {
	// Lat is the latitude in decimal degrees (WGS84).
	Lat float64 `json:"lat"`
	// Lng is the longitude in decimal degrees (WGS84).
	Lng float64 `json:"lng"`
}

// GeometryType represents the type of geometry returned by Cercalia.
type GeometryType string

// Common geometry types.
const (
	GeometryTypePoint      GeometryType = "Point"
	GeometryTypeLineString GeometryType = "LineString"
	GeometryTypePolygon    GeometryType = "Polygon"
)

// CercaliaValue represents a value object in Cercalia responses.
// Values can be in multiple formats: { "value": "..." }, { "$valor": "..." }, { "@value": "..." }
type CercaliaValue struct {
	Value string `json:"value,omitempty"`
	Valor string `json:"$valor,omitempty"`
	AtVal string `json:"@value,omitempty"`
}

// CercaliaEntity represents a named entity with an optional ID.
// Used for administrative divisions like city, municipality, region, etc.
type CercaliaEntity struct {
	ID    string `json:"@id,omitempty"`
	Value string `json:"value,omitempty"`
	Valor string `json:"$valor,omitempty"`
	AtVal string `json:"@value,omitempty"`
}

// CercaliaCoord represents a coordinate in Cercalia responses.
type CercaliaCoord struct {
	X string `json:"@x"`
	Y string `json:"@y"`
}

// GetValue extracts the value from a CercaliaValue object.
// It checks all possible formats and returns the first non-empty value.
func GetValue(v *CercaliaValue) string {
	if v == nil {
		return ""
	}
	if v.Value != "" {
		return v.Value
	}
	if v.Valor != "" {
		return v.Valor
	}
	return v.AtVal
}

// GetEntityValue extracts the value from a CercaliaEntity object.
func GetEntityValue(e *CercaliaEntity) string {
	if e == nil {
		return ""
	}
	if e.Value != "" {
		return e.Value
	}
	if e.Valor != "" {
		return e.Valor
	}
	return e.AtVal
}

// GetEntityID extracts the ID from a CercaliaEntity object.
func GetEntityID(e *CercaliaEntity) string {
	if e == nil {
		return ""
	}
	return e.ID
}

// ParseCoord parses a CercaliaCoord into a Coordinate.
// Returns a Coordinate with the parsed latitude and longitude.
// If parsing fails, returns zero values (this follows the strict coordinates rule -
// callers should validate coordinates are non-zero before use).
func ParseCoord(c *CercaliaCoord) Coordinate {
	if c == nil {
		return Coordinate{}
	}
	lat, _ := strconv.ParseFloat(c.Y, 64)
	lng, _ := strconv.ParseFloat(c.X, 64)
	return Coordinate{Lat: lat, Lng: lng}
}

// IsValidCoord checks if a coordinate is valid (non-zero).
// Note: (0,0) is technically valid but extremely unlikely for real geocoding results.
func IsValidCoord(c Coordinate) bool {
	return c.Lat != 0 || c.Lng != 0
}

// EnsureArray converts a single item or nil to a slice.
// This is useful for Cercalia responses where arrays with single items
// may be returned as single objects instead of arrays.
func EnsureArray[T any](item any) []T {
	if item == nil {
		return []T{}
	}
	if arr, ok := item.([]T); ok {
		return arr
	}
	if single, ok := item.(T); ok {
		return []T{single}
	}
	return []T{}
}

// StringPtr returns a pointer to the given string, or nil if the string is empty.
// Useful for optional string fields.
func StringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// StringValue returns the value of a string pointer, or empty string if nil.
func StringValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
