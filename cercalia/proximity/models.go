// Package proximity provides proximity (nearest POI) search for the Cercalia API.
package proximity

import (
	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// RouteWeight represents the optimization criteria for routing to POIs.
type RouteWeight string

// Route weight types.
const (
	// RouteWeightTime optimizes by travel time.
	RouteWeightTime RouteWeight = "time"
	// RouteWeightDistance optimizes by travel distance.
	RouteWeightDistance RouteWeight = "distance"
)

// Item represents a POI result from a proximity search.
type Item struct {
	// ID is the unique identifier of the POI.
	ID string `json:"id"`
	// Name is the display name of the POI.
	Name string `json:"name"`
	// Coord is the geographic coordinate of the POI.
	Coord cercalia.Coordinate `json:"coord"`
	// Distance is the straight-line distance in meters from the search center.
	Distance int `json:"distance"`
	// Position is the position in the result set (1-based).
	Position *int `json:"position,omitempty"`
	// CategoryCode is the POI category code (e.g., "C001" for gas station).
	CategoryCode *string `json:"categoryCode,omitempty"`
	// SubcategoryCode is the POI subcategory code.
	SubcategoryCode *string `json:"subcategoryCode,omitempty"`
	// Geometry is the geometry type of the POI.
	Geometry *string `json:"geometry,omitempty"`
	// Info is additional information about the POI.
	Info *string `json:"info,omitempty"`
	// Ge is the geographic element (address information).
	Ge *GeographicElement `json:"ge,omitempty"`
	// RouteDistance is the route distance in meters (when routing is enabled).
	RouteDistance *int `json:"routeDistance,omitempty"`
	// RouteTime is the route time in seconds (when routing is enabled).
	RouteTime *int `json:"routeTime,omitempty"`
	// RouteRealtime is the real-time route time in seconds.
	RouteRealtime *int `json:"routeRealtime,omitempty"`
	// RouteWeightValue is the route weight value.
	RouteWeightValue *int `json:"routeWeight,omitempty"`
}

// GeographicElement represents address information for a POI.
// Following Golden Rules: uses locality/localityCode instead of city/cityId
type GeographicElement struct {
	// HouseNumber is the house number.
	HouseNumber *string `json:"houseNumber,omitempty"`
	// Street is the street name.
	Street *string `json:"street,omitempty"`
	// StreetCode is the street ID.
	StreetCode *string `json:"streetCode,omitempty"`
	// Locality is the city/locality name (mapped from API "city").
	Locality *string `json:"locality,omitempty"`
	// LocalityCode is the city/locality ID.
	LocalityCode *string `json:"localityCode,omitempty"`
	// Municipality is the municipality name.
	Municipality *string `json:"municipality,omitempty"`
	// MunicipalityCode is the municipality ID (note: intentional typo to match API).
	MunicipalityCode *string `json:"municipalityCode,omitempty"`
	// Subregion is the subregion/province name.
	Subregion *string `json:"subregion,omitempty"`
	// SubregionCode is the subregion/province ID.
	SubregionCode *string `json:"subregionCode,omitempty"`
	// Region is the region name.
	Region *string `json:"region,omitempty"`
	// RegionCode is the region ID.
	RegionCode *string `json:"regionCode,omitempty"`
	// Country is the country name.
	Country *string `json:"country,omitempty"`
	// CountryCode is the country ID.
	CountryCode *string `json:"countryCode,omitempty"`
}

// Result represents the result of a proximity search.
type Result struct {
	// Items is the list of POIs found.
	Items []Item `json:"items"`
	// Center is the search center coordinate.
	Center cercalia.Coordinate `json:"center"`
	// TotalFound is the total number of POIs found.
	TotalFound int `json:"totalFound"`
}

// Params holds the parameters for a proximity search.
type Params struct {
	// Center is the search center coordinate (required).
	Center cercalia.Coordinate
	// Count is the maximum number of results to return.
	Count int
	// Categories is the list of POI category codes to search for.
	Categories []string
	// MaxRadius is the maximum search radius in meters.
	MaxRadius int
	// IncludeRouting enables route distance/time calculation.
	IncludeRouting bool
	// RouteWeight is the routing optimization criteria (time or distance).
	RouteWeight RouteWeight
}

// ============================================================================
// Internal types for parsing Cercalia JSON responses
// ============================================================================

type cercaliaProximityResponse struct {
	Proximity *cercaliaProximity `json:"proximity,omitempty"`
}

type cercaliaProximity struct {
	PoiList *cercaliaPoiList `json:"poilist,omitempty"`
}

type cercaliaPoiList struct {
	Poi []cercaliaPoiItem `json:"poi,omitempty"`
}

type cercaliaPoiItem struct {
	ID            string                     `json:"@id,omitempty"`
	CategoryID    string                     `json:"@category_id,omitempty"`
	SubcategoryID string                     `json:"@subcategory_id,omitempty"`
	Geometry      string                     `json:"@geometry,omitempty"`
	Dist          string                     `json:"@dist,omitempty"`
	Pos           string                     `json:"@pos,omitempty"`
	RouteDist     string                     `json:"@routedist,omitempty"`
	RouteTime     string                     `json:"@routetime,omitempty"`
	RouteRealtime string                     `json:"@routerealtime,omitempty"`
	RouteWeight   string                     `json:"@routeweight,omitempty"`
	Name          *cercalia.CercaliaEntity   `json:"name,omitempty"`
	Info          *cercalia.CercaliaEntity   `json:"info,omitempty"`
	Coord         *cercalia.CercaliaCoord    `json:"coord,omitempty"`
	Ge            *cercaliaGeographicElement `json:"ge,omitempty"`
}

type cercaliaGeographicElement struct {
	HouseNumber  *cercalia.CercaliaEntity `json:"housenumber,omitempty"`
	Street       *cercalia.CercaliaEntity `json:"street,omitempty"`
	City         *cercalia.CercaliaEntity `json:"city,omitempty"`
	Municipality *cercalia.CercaliaEntity `json:"municipality,omitempty"`
	Subregion    *cercalia.CercaliaEntity `json:"subregion,omitempty"`
	Region       *cercalia.CercaliaEntity `json:"region,omitempty"`
	Country      *cercalia.CercaliaEntity `json:"country,omitempty"`
}
