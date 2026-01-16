// Package reversegeocoding provides reverse geocoding functionality for the Cercalia API.
package reversegeocoding

import (
	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/geocoding"
)

// Level represents the level of detail for reverse geocoding requests.
type Level string

// Reverse geocoding levels.
const (
	// LevelCAdr returns address (streets/roads with name, no road number).
	LevelCAdr Level = "cadr"
	// LevelAdr returns address/road (including road number) and milestone.
	LevelAdr Level = "adr"
	// LevelStreet returns street (no house number)/road (no milestone).
	LevelStreet Level = "st"
	// LevelCity returns city/locality.
	LevelCity Level = "ct"
	// LevelPostalCode returns postal code.
	LevelPostalCode Level = "pcode"
	// LevelMunicipality returns municipality.
	LevelMunicipality Level = "mun"
	// LevelSubRegion returns sub-region (province).
	LevelSubRegion Level = "subreg"
	// LevelRegion returns region.
	LevelRegion Level = "reg"
	// LevelCountry returns country.
	LevelCountry Level = "ctry"
	// LevelTimezone returns timezone information.
	LevelTimezone Level = "timezone"
)

// Category represents special categories for reverse geocoding (Spain only).
type Category string

// Special categories.
const (
	// CategoryCensus returns census section ID.
	CategoryCensus Category = "d00seccen"
	// CategorySIGPAC returns agricultural parcel info.
	CategorySIGPAC Category = "d00sigpac"
)

// Params holds the parameters for a reverse geocoding request.
type Params struct {
	// Level of detail for the result.
	Level Level
	// DateTime for timezone lookup (ISO 8601 format).
	DateTime string
	// Category for special data (census section, sigpac - Spain only).
	Category Category
}

// Result represents an extended reverse geocoding result.
type Result struct {
	// Ge is the geographic information as a GeocodingCandidate.
	Ge geocoding.Candidate `json:"ge"`
	// Distance from input coordinate to the feature in meters.
	Distance *float64 `json:"distance,omitempty"`
	// Km is the milestone (kilometer marker) if available (for roads).
	Km *string `json:"km,omitempty"`
	// Direction is the road direction (A=ascending/D=descending).
	Direction *string `json:"direction,omitempty"`
	// MaxSpeed is the maximum speed limit on the road in km/h.
	MaxSpeed *float64 `json:"maxSpeed,omitempty"`
	// Timezone contains timezone information (when level='timezone').
	Timezone *TimezoneInfo `json:"timezone,omitempty"`
	// CensusID is the census section ID (Spain only, when category='d00seccen').
	CensusID *string `json:"censusId,omitempty"`
	// SIGPAC contains agricultural parcel info (Spain only, when category='d00sigpac').
	SIGPAC *SIGPACInfo `json:"sigpac,omitempty"`
}

// TimezoneInfo contains timezone information.
type TimezoneInfo struct {
	// ID is the timezone ID (e.g., 'Europe/Madrid').
	ID string `json:"id"`
	// Name is the human-readable timezone name.
	Name string `json:"name"`
	// LocalDateTime is the local date/time at the coordinate.
	LocalDateTime string `json:"localDateTime"`
	// UTCDateTime is the UTC date/time.
	UTCDateTime string `json:"utcDateTime"`
	// UTCOffset is the UTC offset in seconds.
	UTCOffset int `json:"utcOffset"`
	// DaylightSavingTime is the daylight saving time offset in seconds.
	DaylightSavingTime int `json:"daylightSavingTime"`
}

// TimezoneResult represents a timezone-specific result.
type TimezoneResult struct {
	TimezoneInfo
	// Coord is the input coordinate used for the query.
	Coord cercalia.Coordinate `json:"coord"`
}

// SIGPACInfo contains SIGPAC agricultural parcel info (Spain only).
type SIGPACInfo struct {
	// ID is the parcel ID.
	ID string `json:"id"`
	// MunicipalityCode is the municipality ID.
	MunicipalityCode string `json:"municipalityCode"`
	// Usage is the land usage code.
	Usage string `json:"usage"`
	// ExtensionHa is the extension in hectares.
	ExtensionHa float64 `json:"extensionHa"`
	// VulnerableType is the vulnerable zone type.
	VulnerableType *string `json:"vulnerableType,omitempty"`
	// VulnerableCode is the vulnerable zone code.
	VulnerableCode *string `json:"vulnerableCode,omitempty"`
}

// ============================================================================
// Internal types for parsing Cercalia JSON responses
// ============================================================================

type cercaliaProximityResponse struct {
	Proximity *cercaliaProximity `json:"proximity,omitempty"`
}

type cercaliaProximity struct {
	Type    string           `json:"@type,omitempty"`
	Center  string           `json:"@center,omitempty"`
	Num     string           `json:"@num,omitempty"`
	GeList  *cercaliaGeList  `json:"gelist,omitempty"`
	MoList  *cercaliaMoList  `json:"molist,omitempty"`
	PoiList *cercaliaPoiList `json:"poilist,omitempty"`
}

type cercaliaGeList struct {
	Num string       `json:"@num,omitempty"`
	Ge  []cercaliaGe `json:"ge,omitempty"`
}

type cercaliaMoList struct {
	Num string       `json:"@num,omitempty"`
	Mo  []cercaliaMo `json:"mo,omitempty"`
}

type cercaliaMo struct {
	ID string      `json:"@id,omitempty"`
	Ge *cercaliaGe `json:"ge,omitempty"`
}

type cercaliaPoiList struct {
	Num string        `json:"@num,omitempty"`
	Poi []cercaliaPoi `json:"poi,omitempty"`
}

type cercaliaGe struct {
	ID                 string                   `json:"@id,omitempty"`
	Name               string                   `json:"@name,omitempty"`
	Dist               string                   `json:"@dist,omitempty"`
	Kmh                string                   `json:"@kmh,omitempty"`
	Type               string                   `json:"@type,omitempty"`
	FRC                string                   `json:"@frc,omitempty"`
	LocalDateTime      string                   `json:"@localdatetime,omitempty"`
	UTCDateTime        string                   `json:"@utcdatetime,omitempty"`
	UTCTimeOffset      string                   `json:"@utctimeoffset,omitempty"`
	DaylightSavingTime string                   `json:"@daylightsavingtime,omitempty"`
	NameEntity         *cercalia.CercaliaEntity `json:"name,omitempty"`
	Street             *cercalia.CercaliaEntity `json:"street,omitempty"`
	HouseNumber        *cercalia.CercaliaEntity `json:"housenumber,omitempty"`
	PostalCode         *cercalia.CercaliaEntity `json:"postalcode,omitempty"`
	City               *cercalia.CercaliaEntity `json:"city,omitempty"`
	District           *cercalia.CercaliaEntity `json:"district,omitempty"`
	Municipality       *cercalia.CercaliaEntity `json:"municipality,omitempty"`
	SubRegion          *cercalia.CercaliaEntity `json:"subregion,omitempty"`
	Region             *cercalia.CercaliaEntity `json:"region,omitempty"`
	Country            *cercalia.CercaliaEntity `json:"country,omitempty"`
	Coord              *cercalia.CercaliaCoord  `json:"coord,omitempty"`
	Km                 *cercalia.CercaliaEntity `json:"km,omitempty"`
	Direction          *cercalia.CercaliaEntity `json:"direction,omitempty"`
}

type cercaliaPoi struct {
	ID         string                   `json:"@id,omitempty"`
	CategoryID string                   `json:"@category_id,omitempty"`
	Name       *cercalia.CercaliaEntity `json:"name,omitempty"`
	Info       *cercalia.CercaliaEntity `json:"info,omitempty"`
	Coord      *cercalia.CercaliaCoord  `json:"coord,omitempty"`
	Ge         *cercaliaGe              `json:"ge,omitempty"`
}
