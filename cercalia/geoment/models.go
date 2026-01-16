// Package geoment downloads polygon geometries of administrative/geographic elements.
//
// Supported element types:
//   - Municipalities (munc)
//   - Regions/Subregions (subregc)
//   - Postal Codes (pcode)
//   - Points of Interest (poic)
//
// The service returns WKT geometry representations that can be used for
// visualization, geofencing, or spatial analysis.
package geoment

// MunicipalityOptions configures municipality/region geometry requests.
type MunicipalityOptions struct {
	// MuncCode is the municipality code (e.g., "ESP280796" for Madrid).
	// Either MuncCode or SubregCode must be provided.
	MuncCode string
	// SubregCode is the subregion/region code (e.g., "ESP28" for Comunidad de Madrid).
	// Either MuncCode or SubregCode must be provided.
	SubregCode string
	// Tolerance is the simplification tolerance (0 = full detail).
	Tolerance *int
}

// PostalCodeOptions configures postal code geometry requests.
type PostalCodeOptions struct {
	// PCode is the postal code (e.g., "28001").
	PCode string
	// CountryCode is the country code (e.g., "ESP", "USA").
	CountryCode string
	// Tolerance is the simplification tolerance (0 = full detail).
	Tolerance *int
}

// POIOptions configures POI geometry requests.
type POIOptions struct {
	// POICode is the POI identifier.
	POICode string
	// Tolerance is the simplification tolerance (0 = full detail).
	Tolerance *int
}

// ElementType represents the type of geographic element.
type ElementType string

const (
	// ElementTypeMunicipality represents a municipality.
	ElementTypeMunicipality ElementType = "municipality"
	// ElementTypeRegion represents a region or subregion.
	ElementTypeRegion ElementType = "region"
	// ElementTypePostalCode represents a postal code area.
	ElementTypePostalCode ElementType = "postal_code"
	// ElementTypePOI represents a point of interest.
	ElementTypePOI ElementType = "poi"
)

// Result represents a geographic element with its geometry.
type Result struct {
	// WKT is the geometry in Well-Known Text format.
	WKT string `json:"wkt"`
	// Code is the geographic element code (from @id in API response).
	Code string `json:"code"`
	// Name is the geographic element name (from @name in API response).
	// Can be empty if not provided by API - no fallback (Golden Rule #1).
	Name string `json:"name,omitempty"`
	// Type is the SDK classification of the element.
	Type ElementType `json:"type"`
	// Level is the original geometry type from API (@type) - for transparency (Golden Rule #4).
	// Examples: "mun" for municipality, "subreg" for subregion, "pc" for postal code.
	Level string `json:"level,omitempty"`
}

// cercaliaGeomentResponse is the raw Cercalia geoment API response structure.
type cercaliaGeomentResponse struct {
	GeographicElements *geographicElementsContainer `json:"geographic_elements,omitempty"`
	GE                 interface{}                  `json:"ge,omitempty"`
}

type geographicElementsContainer struct {
	GeographicElement interface{} `json:"geographic_element,omitempty"`
}

// cercaliaElement represents a single geographic element from the API.
type cercaliaElement struct {
	ID       string      `json:"@id,omitempty"`
	Name     string      `json:"@name,omitempty"`
	Type     string      `json:"@type,omitempty"`
	Geometry *geomData   `json:"geometry,omitempty"`
	Geom     interface{} `json:"geom,omitempty"`
	WKT      interface{} `json:"wkt,omitempty"`
}

type geomData struct {
	WKT interface{} `json:"wkt,omitempty"`
}
