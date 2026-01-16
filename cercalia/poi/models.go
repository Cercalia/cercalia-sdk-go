// Package poi provides Points of Interest search for the Cercalia API.
package poi

import (
	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// RouteWeight represents the optimization criteria for POI routing.
type RouteWeight string

// Route weight types.
const (
	RouteWeightTime     RouteWeight = "time"
	RouteWeightDistance RouteWeight = "distance"
	RouteWeightMoney    RouteWeight = "money"
	RouteWeightRealtime RouteWeight = "realtime"
	RouteWeightFast     RouteWeight = "fast"
	RouteWeightShort    RouteWeight = "short"
)

// CategoryCode represents common POI category codes.
// See POI_CATEGORY_NAMES for descriptions.
type CategoryCode string

// Common POI category codes.
const (
	CategoryGasStation    CategoryCode = "C001"
	CategoryParkingArea   CategoryCode = "C002"
	CategoryServiceArea   CategoryCode = "C003"
	CategoryTrainStation  CategoryCode = "C004"
	CategoryAirport       CategoryCode = "C005"
	CategoryParking       CategoryCode = "C007"
	CategoryHospital      CategoryCode = "C009"
	CategoryMall          CategoryCode = "C010"
	CategoryHotel         CategoryCode = "C013"
	CategoryRestaurant    CategoryCode = "C014"
	CategoryATM           CategoryCode = "C024"
	CategoryPharmacy      CategoryCode = "C026"
	CategoryGasWithPrices CategoryCode = "D00GAS" // Spain only
	CategoryCNGStation    CategoryCode = "D00GNC" // Spain only
	CategoryEVCharging    CategoryCode = "D104"
	CategoryWeather       CategoryCode = "D00M05"
	CategorySchool        CategoryCode = "D00ESC"
)

// POI represents a Point of Interest.
type POI struct {
	// ID is the unique identifier.
	ID string `json:"id"`
	// Name is the display name.
	Name string `json:"name"`
	// CategoryCode is the POI category code.
	CategoryCode string `json:"categoryCode"`
	// Coord is the geographic coordinate.
	Coord cercalia.Coordinate `json:"coord"`
	// Info is additional information.
	Info *string `json:"info,omitempty"`
	// SubcategoryCode is the subcategory code.
	SubcategoryCode *string `json:"subcategoryCode,omitempty"`
	// Geometry is the geometry type.
	Geometry *string `json:"geometry,omitempty"`
	// Distance is the straight-line distance in meters.
	Distance *int `json:"distance,omitempty"`
	// Position is the result position (1-based).
	Position *int `json:"position,omitempty"`
	// RouteDistance is the route distance in meters.
	RouteDistance *int `json:"routeDistance,omitempty"`
	// RouteTime is the route time in seconds.
	RouteTime *int `json:"routeTime,omitempty"`
	// RouteRealtime is the real-time route time.
	RouteRealtime *int `json:"routeRealtime,omitempty"`
	// RouteWeightValue is the route weight value.
	RouteWeightValue *int `json:"routeWeight,omitempty"`
	// Ge is the geographic element (address).
	Ge *GeographicElement `json:"ge,omitempty"`
	// Pixels is the pixel coordinates (for map extent searches).
	Pixels *Pixels `json:"pixels,omitempty"`
}

// GeographicElement represents address information.
type GeographicElement struct {
	HouseNumber      *string `json:"houseNumber,omitempty"`
	Street           *string `json:"street,omitempty"`
	StreetCode       *string `json:"streetCode,omitempty"`
	Locality         *string `json:"locality,omitempty"`
	LocalityCode     *string `json:"localityCode,omitempty"`
	Municipality     *string `json:"municipality,omitempty"`
	MunicipalityCode *string `json:"municipalityCode,omitempty"` // Intentional typo
	Subregion        *string `json:"subregion,omitempty"`
	SubregionCode    *string `json:"subregionCode,omitempty"`
	Region           *string `json:"region,omitempty"`
	RegionCode       *string `json:"regionCode,omitempty"`
	Country          *string `json:"country,omitempty"`
	CountryCode      *string `json:"countryCode,omitempty"`
}

// Pixels represents pixel coordinates on a map.
type Pixels struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// NearestParams holds parameters for searchNearest.
type NearestParams struct {
	// Categories is the list of category codes to search.
	Categories []string
	// Limit is the maximum number of results.
	Limit int
	// Radius is the search radius in meters.
	Radius int
}

// NearestWithRoutingParams holds parameters for searchNearestWithRouting.
type NearestWithRoutingParams struct {
	// Categories is the list of category codes.
	Categories []string
	// Limit is the maximum number of results.
	Limit int
	// Radius is the search radius in meters.
	Radius int
	// Weight is the routing optimization criteria.
	Weight RouteWeight
	// Inverse: 0 = routes from center to POIs, 1 = routes from POIs to center.
	Inverse *int
	// IncludeRealtime enables real-time traffic data.
	IncludeRealtime bool
	// DepartureTime is the departure time for traffic estimation.
	DepartureTime string
}

// AlongRouteParams holds parameters for searchAlongRoute.
type AlongRouteParams struct {
	// RouteID is the route identifier from a previous routing request.
	RouteID string
	// RouteWeight is the routing weight type.
	RouteWeight RouteWeight
	// Categories is the list of category codes.
	Categories []string
	// Buffer is the search buffer in meters from the route.
	Buffer int
	// Tolerance is the tolerance value.
	Tolerance int
}

// InExtentParams holds parameters for searchInExtent.
type InExtentParams struct {
	// Categories is the list of category codes.
	Categories []string
	// IncludeMap includes map image data.
	IncludeMap bool
	// GridSize enables zoom filtering with the specified grid size.
	GridSize int
}

// InPolygonParams holds parameters for searchInPolygon.
type InPolygonParams struct {
	// Categories is the list of category codes.
	Categories []string
	// WKT is the polygon in Well-Known Text format.
	WKT string
}

// MapExtent represents a rectangular map area.
type MapExtent struct {
	// UpperLeft is the upper-left corner coordinate.
	UpperLeft cercalia.Coordinate `json:"upperLeft"`
	// LowerRight is the lower-right corner coordinate.
	LowerRight cercalia.Coordinate `json:"lowerRight"`
}

// WeatherForecast represents weather forecast data.
type WeatherForecast struct {
	// LocationName is the forecast location name.
	LocationName string `json:"locationName"`
	// Coord is the location coordinate.
	Coord cercalia.Coordinate `json:"coord"`
	// LastUpdate is the last update timestamp.
	LastUpdate *string `json:"lastUpdate,omitempty"`
	// Forecasts is the list of daily forecasts.
	Forecasts []WeatherDayForecast `json:"forecasts"`
}

// WeatherDayForecast represents a single day's weather forecast.
type WeatherDayForecast struct {
	// Date in YYYY-MM-DD format.
	Date string `json:"date"`
	// PrecipitationChance0012 is precipitation chance 00-12h.
	PrecipitationChance0012 *float64 `json:"precipitationChance0012,omitempty"`
	// PrecipitationChance1224 is precipitation chance 12-24h.
	PrecipitationChance1224 *float64 `json:"precipitationChance1224,omitempty"`
	// SnowLevel0012 is snow level 00-12h.
	SnowLevel0012 *float64 `json:"snowLevel0012,omitempty"`
	// SnowLevel1224 is snow level 12-24h.
	SnowLevel1224 *float64 `json:"snowLevel1224,omitempty"`
	// SkyConditions0012 is sky conditions code 00-12h.
	SkyConditions0012 *float64 `json:"skyConditions0012,omitempty"`
	// SkyConditions1224 is sky conditions code 12-24h.
	SkyConditions1224 *float64 `json:"skyConditions1224,omitempty"`
	// WindSpeed0012 is wind speed 00-12h.
	WindSpeed0012 *float64 `json:"windSpeed0012,omitempty"`
	// WindSpeed1224 is wind speed 12-24h.
	WindSpeed1224 *float64 `json:"windSpeed1224,omitempty"`
	// TemperatureMax is maximum temperature.
	TemperatureMax *float64 `json:"temperatureMax,omitempty"`
	// TemperatureMin is minimum temperature.
	TemperatureMin *float64 `json:"temperatureMin,omitempty"`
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

type cercaliaGeomResponse struct {
	GetPoicats *cercaliaGetPoicats `json:"getpoicats,omitempty"`
}

type cercaliaMapResponse struct {
	Map *cercaliaMap `json:"map,omitempty"`
}

type cercaliaMap struct {
	GetPoicats *cercaliaGetPoicats `json:"getpoicats,omitempty"`
	GPoicats   *cercaliaGetPoicats `json:"gpoicats,omitempty"`
}

type cercaliaGetPoicats struct {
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
	Pixels        *cercaliaPixels            `json:"pixels,omitempty"`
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

type cercaliaPixels struct {
	X string `json:"@x,omitempty"`
	Y string `json:"@y,omitempty"`
}
