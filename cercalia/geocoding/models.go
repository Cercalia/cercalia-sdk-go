// Package geocoding provides geocoding functionality for the Cercalia API.
package geocoding

import (
	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// CandidateType represents the type of a geocoding candidate.
type CandidateType string

// Candidate types returned by the geocoding service.
const (
	CandidateTypeAddress      CandidateType = "address"
	CandidateTypeStreet       CandidateType = "street"
	CandidateTypePOI          CandidateType = "poi"
	CandidateTypeLocality     CandidateType = "locality"
	CandidateTypeMunicipality CandidateType = "municipality"
	CandidateTypeRoad         CandidateType = "road"
	CandidateTypeMilestone    CandidateType = "milestone"
	CandidateTypePostalCode   CandidateType = "postal_code"
)

// Level represents the administrative level of the result from Cercalia API.
type Level string

// Administrative levels in Cercalia API.
const (
	LevelAddress      Level = "adr"    // Address level
	LevelStreet       Level = "st"     // Street level
	LevelCity         Level = "ct"     // City/locality level
	LevelPostalCode   Level = "pcode"  // Postal code level
	LevelMunicipality Level = "mun"    // Municipality level
	LevelSubRegion    Level = "subreg" // Sub-region/Province level
	LevelRegion       Level = "reg"    // Region level
	LevelCountry      Level = "ctry"   // Country level
	LevelRoad         Level = "rd"     // Road level
	LevelMilestone    Level = "pk"     // Milestone (kilometer marker) level
	LevelPOI          Level = "poi"    // Point of Interest level
)

// Candidate represents a single geocoding result.
// Fields follow the "Golden Rules" - no administrative fallbacks, all IDs preserved.
type Candidate struct {
	// ID is the unique identifier from Cercalia.
	ID string `json:"id"`
	// Name is the primary name of the result.
	Name string `json:"name"`
	// Label is the full formatted address description.
	Label *string `json:"label,omitempty"`
	// Street is the street name (only for address-level results).
	Street *string `json:"street,omitempty"`
	// StreetCode is the Cercalia ID for the street.
	StreetCode *string `json:"streetCode,omitempty"`
	// Locality is the city/town name.
	Locality *string `json:"locality,omitempty"`
	// LocalityCode is the Cercalia ID for the locality.
	LocalityCode *string `json:"localityCode,omitempty"`
	// Municipality is the municipality name.
	Municipality *string `json:"municipality,omitempty"`
	// MunicipalityCode is the Cercalia ID for the municipality.
	MunicipalityCode *string `json:"municipalityCode,omitempty"`
	// District is the district/neighborhood name.
	District *string `json:"district,omitempty"`
	// DistrictCode is the Cercalia ID for the district.
	DistrictCode *string `json:"districtCode,omitempty"`
	// SubRegion is the sub-region/province name.
	SubRegion *string `json:"subregion,omitempty"`
	// SubRegionCode is the Cercalia ID for the sub-region.
	SubRegionCode *string `json:"subregionCode,omitempty"`
	// Region is the region/autonomous community name.
	Region *string `json:"region,omitempty"`
	// RegionCode is the Cercalia ID for the region.
	RegionCode *string `json:"regionCode,omitempty"`
	// Country is the country name.
	Country *string `json:"country,omitempty"`
	// CountryCode is the ISO country code (e.g., "ESP").
	CountryCode *string `json:"countryCode,omitempty"`
	// PostalCode is the postal/ZIP code.
	PostalCode *string `json:"postalCode,omitempty"`
	// HouseNumber is the street number.
	HouseNumber *string `json:"houseNumber,omitempty"`
	// Coord is the geographic coordinate.
	Coord cercalia.Coordinate `json:"coord"`
	// Type is the mapped candidate type.
	Type CandidateType `json:"type"`
	// Level is the original administrative level from Cercalia API.
	Level *Level `json:"level,omitempty"`
}

// Params holds the parameters for a geocoding request.
type Params struct {
	// Query is a free-text search query (not used in structured search).
	Query string
	// Country is the country name for filtering.
	Country string
	// CountryCode is the ISO country code for filtering (e.g., "ESP", "FRA").
	CountryCode string
	// Locality is the city/town name.
	Locality string
	// Municipality is the municipality name.
	Municipality string
	// Region is the region name.
	Region string
	// SubRegion is the sub-region/province name.
	SubRegion string
	// Street is the street name and optional number.
	Street string
	// PostalCode is the postal/ZIP code.
	PostalCode string
	// HouseNumber is the street number (separate from street name).
	HouseNumber string
	// Limit is the maximum number of results to return.
	Limit int
	// FullSearch enables broader search when exact match is not found.
	FullSearch bool
}

// PostalCodeCity represents a city result when searching by postal code.
type PostalCodeCity struct {
	// ID is the unique identifier for the city.
	ID string `json:"id"`
	// Name is the city name.
	Name string `json:"name"`
	// Municipality is the municipality name.
	Municipality *string `json:"municipality,omitempty"`
	// MunicipalityCode is the Cercalia ID for the municipality.
	MunicipalityCode *string `json:"municipalityCode,omitempty"`
	// SubRegion is the sub-region/province name.
	SubRegion *string `json:"subregion,omitempty"`
	// SubRegionCode is the Cercalia ID for the sub-region.
	SubRegionCode *string `json:"subregionCode,omitempty"`
	// Region is the region name.
	Region *string `json:"region,omitempty"`
	// RegionCode is the Cercalia ID for the region.
	RegionCode *string `json:"regionCode,omitempty"`
	// Country is the country name.
	Country *string `json:"country,omitempty"`
	// CountryCode is the ISO country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// Coord is the geographic coordinate.
	Coord cercalia.Coordinate `json:"coord"`
}

// ============================================================================
// Internal types for parsing Cercalia JSON responses
// ============================================================================

// cercaliaGeocodingResponse is the raw response structure from Cercalia geocoding API.
type cercaliaGeocodingResponse struct {
	Candidates *cercaliaCandidates `json:"candidates,omitempty"`
}

type cercaliaCandidates struct {
	Num       string              `json:"@num,omitempty"`
	Total     string              `json:"@total,omitempty"`
	Candidate []cercaliaCandidate `json:"candidate,omitempty"`
}

type cercaliaCandidate struct {
	Desc string                     `json:"@desc,omitempty"`
	Name string                     `json:"@name,omitempty"`
	Ge   *cercaliaGeographicElement `json:"ge,omitempty"`
}

type cercaliaGeographicElement struct {
	Type         string                   `json:"@type,omitempty"`
	ID           string                   `json:"@id,omitempty"`
	Name         *cercalia.CercaliaEntity `json:"name,omitempty"`
	HouseNumber  *cercalia.CercaliaEntity `json:"housenumber,omitempty"`
	PostalCode   *cercalia.CercaliaEntity `json:"postalcode,omitempty"`
	City         *cercalia.CercaliaEntity `json:"city,omitempty"`
	District     *cercalia.CercaliaEntity `json:"district,omitempty"`
	Municipality *cercalia.CercaliaEntity `json:"municipality,omitempty"`
	SubRegion    *cercalia.CercaliaEntity `json:"subregion,omitempty"`
	Region       *cercalia.CercaliaEntity `json:"region,omitempty"`
	Country      *cercalia.CercaliaEntity `json:"country,omitempty"`
	Coord        *cercalia.CercaliaCoord  `json:"coord,omitempty"`
	Km           *cercalia.CercaliaEntity `json:"km,omitempty"`
	Direction    *cercalia.CercaliaEntity `json:"direction,omitempty"`
}

// cercaliaProximityResponse is the raw response structure for postal code city search.
type cercaliaProximityResponse struct {
	Proximity *cercaliaProximity `json:"proximity,omitempty"`
}

type cercaliaProximity struct {
	Center string          `json:"@center,omitempty"`
	Num    string          `json:"@num,omitempty"`
	Type   string          `json:"@type,omitempty"`
	GeList *cercaliaGeList `json:"gelist,omitempty"`
}

type cercaliaGeList struct {
	Num  string                `json:"@num,omitempty"`
	Type string                `json:"@type,omitempty"`
	Ge   []cercaliaProximityGe `json:"ge,omitempty"`
}

type cercaliaProximityGe struct {
	ID           string                   `json:"@id,omitempty"`
	Name         string                   `json:"@name,omitempty"`
	Municipality *cercalia.CercaliaEntity `json:"municipality,omitempty"`
	SubRegion    *cercalia.CercaliaEntity `json:"subregion,omitempty"`
	Region       *cercalia.CercaliaEntity `json:"region,omitempty"`
	Country      *cercalia.CercaliaEntity `json:"country,omitempty"`
	Coord        *cercalia.CercaliaCoord  `json:"coord,omitempty"`
}
