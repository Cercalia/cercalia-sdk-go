// Package poi provides Points of Interest search for the Cercalia API.
package poi

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// Service provides POI search operations.
type Service struct {
	client *cercalia.Client
}

// NewService creates a new POI service.
func NewService(client *cercalia.Client) *Service {
	return &Service{client: client}
}

// SearchNearest finds the nearest POIs by straight-line distance.
//
// Example:
//
//	service := poi.NewService(client)
//	pois, err := service.SearchNearest(ctx, cercalia.Coordinate{Lat: 40.3691, Lng: -3.589}, poi.NearestParams{
//		Categories: []string{"C001"}, // Gas stations
//		Limit:      2,
//		Radius:     10000,
//	})
func (s *Service) SearchNearest(ctx context.Context, center cercalia.Coordinate, params NearestParams) ([]POI, error) {
	queryParams := url.Values{}
	queryParams.Set("cmd", "prox")
	queryParams.Set("mocs", "gdd")
	queryParams.Set("mo", fmt.Sprintf("%f,%f", center.Lat, center.Lng))
	queryParams.Set("rqpoicats", strings.Join(params.Categories, ","))

	if params.Limit > 0 {
		queryParams.Set("num", strconv.Itoa(params.Limit))
	}
	if params.Radius > 0 {
		queryParams.Set("rad", strconv.Itoa(params.Radius))
	}

	var response cercaliaProximityResponse
	if err := cercalia.Request(ctx, s.client, queryParams, &response); err != nil {
		// Error 30006 means no results found
		if cercaliaErr, ok := err.(*cercalia.CercaliaError); ok && cercaliaErr.Code == "30006" {
			return []POI{}, nil
		}
		return nil, fmt.Errorf("POI nearest request failed: %w", err)
	}

	return parseProximityResponse(&response)
}

// SearchNearestWithRouting finds the nearest POIs using routing distance/time.
//
// Example:
//
//	service := poi.NewService(client)
//	pois, err := service.SearchNearestWithRouting(ctx, center, poi.NearestWithRoutingParams{
//		Categories: []string{"C001"},
//		Limit:      2,
//		Weight:     poi.RouteWeightTime,
//	})
func (s *Service) SearchNearestWithRouting(ctx context.Context, center cercalia.Coordinate, params NearestWithRoutingParams) ([]POI, error) {
	queryParams := url.Values{}
	queryParams.Set("cmd", "prox")
	queryParams.Set("mocs", "gdd")
	queryParams.Set("mo", fmt.Sprintf("%f,%f", center.Lat, center.Lng))
	queryParams.Set("rqpoicats", strings.Join(params.Categories, ","))
	queryParams.Set("weight", string(params.Weight))

	if params.Limit > 0 {
		queryParams.Set("num", strconv.Itoa(params.Limit))
	}
	if params.Radius > 0 {
		queryParams.Set("rad", strconv.Itoa(params.Radius))
	}
	if params.Inverse != nil {
		queryParams.Set("inverse", strconv.Itoa(*params.Inverse))
	}
	if params.IncludeRealtime {
		queryParams.Set("iweight", "realtime")
	}
	if params.DepartureTime != "" {
		queryParams.Set("departuretime", params.DepartureTime)
	}

	var response cercaliaProximityResponse
	if err := cercalia.Request(ctx, s.client, queryParams, &response); err != nil {
		if cercaliaErr, ok := err.(*cercalia.CercaliaError); ok && cercaliaErr.Code == "30006" {
			return []POI{}, nil
		}
		return nil, fmt.Errorf("POI nearest with routing request failed: %w", err)
	}

	return parseProximityResponse(&response)
}

// SearchAlongRoute finds POIs along a route.
//
// Example:
//
//	service := poi.NewService(client)
//	pois, err := service.SearchAlongRoute(ctx, poi.AlongRouteParams{
//		RouteID:     "2767920,2778988|0.6167333,0.6414299",
//		RouteWeight: poi.RouteWeightTime,
//		Categories:  []string{"C001"},
//		Buffer:      50,
//		Tolerance:   5,
//	})
func (s *Service) SearchAlongRoute(ctx context.Context, params AlongRouteParams) ([]POI, error) {
	queryParams := url.Values{}
	queryParams.Set("cmd", "geom")
	queryParams.Set("routeid", params.RouteID)
	queryParams.Set("routeweight", string(params.RouteWeight))
	queryParams.Set("getpoicats", strings.Join(params.Categories, ","))

	if params.Buffer > 0 {
		queryParams.Set("buffer", strconv.Itoa(params.Buffer))
	}
	if params.Tolerance > 0 {
		queryParams.Set("tolerance", strconv.Itoa(params.Tolerance))
	}

	var response cercaliaGeomResponse
	if err := cercalia.Request(ctx, s.client, queryParams, &response); err != nil {
		if cercaliaErr, ok := err.(*cercalia.CercaliaError); ok && cercaliaErr.Code == "30006" {
			return []POI{}, nil
		}
		return nil, fmt.Errorf("POI along route request failed: %w", err)
	}

	return parseGeomResponse(&response)
}

// SearchInExtent finds POIs inside a map extent.
//
// Example:
//
//	service := poi.NewService(client)
//	extent := poi.MapExtent{
//		UpperLeft:  cercalia.Coordinate{Lat: 42.144, Lng: -0.414},
//		LowerRight: cercalia.Coordinate{Lat: 42.139, Lng: -0.407},
//	}
//	pois, err := service.SearchInExtent(ctx, extent, poi.InExtentParams{
//		Categories: []string{"D00GAS"},
//	})
func (s *Service) SearchInExtent(ctx context.Context, extent MapExtent, params InExtentParams) ([]POI, error) {
	extentStr := fmt.Sprintf("%f,%f|%f,%f",
		extent.UpperLeft.Lat, extent.UpperLeft.Lng,
		extent.LowerRight.Lat, extent.LowerRight.Lng)

	queryParams := url.Values{}
	queryParams.Set("cmd", "map")
	queryParams.Set("map", boolToStr(params.IncludeMap))
	queryParams.Set("extent", extentStr)
	queryParams.Set("cs", "gdd")
	queryParams.Set("mocs", "gdd")

	// Use gpoicats for zoom filtering, getpoicats for no filtering
	if params.GridSize > 0 {
		queryParams.Set("gpoicats", strings.Join(params.Categories, ","))
		queryParams.Set("gridsize", strconv.Itoa(params.GridSize))
	} else {
		queryParams.Set("getpoicats", strings.Join(params.Categories, ","))
	}

	var response cercaliaMapResponse
	if err := cercalia.Request(ctx, s.client, queryParams, &response); err != nil {
		if cercaliaErr, ok := err.(*cercalia.CercaliaError); ok && cercaliaErr.Code == "30006" {
			return []POI{}, nil
		}
		return nil, fmt.Errorf("POI in extent request failed: %w", err)
	}

	return parseMapResponse(&response, params.GridSize > 0)
}

// SearchInPolygon finds POIs inside a polygon.
//
// Example:
//
//	service := poi.NewService(client)
//	wkt := "POLYGON((2.149 41.395, 2.149 41.405, 2.179 41.405, 2.179 41.395, 2.149 41.395))"
//	pois, err := service.SearchInPolygon(ctx, poi.InPolygonParams{
//		Categories: []string{"C001"},
//		WKT:        wkt,
//	})
func (s *Service) SearchInPolygon(ctx context.Context, params InPolygonParams) ([]POI, error) {
	queryParams := url.Values{}
	queryParams.Set("cmd", "prox")
	queryParams.Set("cs", "4326")
	queryParams.Set("rqpoicats", strings.Join(params.Categories, ","))
	queryParams.Set("wkt", params.WKT)

	var response cercaliaProximityResponse
	if err := cercalia.Request(ctx, s.client, queryParams, &response); err != nil {
		if cercaliaErr, ok := err.(*cercalia.CercaliaError); ok && cercaliaErr.Code == "30006" {
			return []POI{}, nil
		}
		return nil, fmt.Errorf("POI in polygon request failed: %w", err)
	}

	return parseProximityResponse(&response)
}

// GetWeatherForecast gets weather forecast for a location.
//
// Example:
//
//	service := poi.NewService(client)
//	forecast, err := service.GetWeatherForecast(ctx, cercalia.Coordinate{Lat: 41.39818, Lng: 2.1490287})
func (s *Service) GetWeatherForecast(ctx context.Context, center cercalia.Coordinate) (*WeatherForecast, error) {
	queryParams := url.Values{}
	queryParams.Set("cmd", "prox")
	queryParams.Set("mocs", "gdd")
	queryParams.Set("mo", fmt.Sprintf("%f,%f", center.Lat, center.Lng))
	queryParams.Set("rqpoicats", string(CategoryWeather))

	var response cercaliaProximityResponse
	if err := cercalia.Request(ctx, s.client, queryParams, &response); err != nil {
		if cercaliaErr, ok := err.(*cercalia.CercaliaError); ok && cercaliaErr.Code == "30006" {
			return nil, nil
		}
		return nil, fmt.Errorf("weather forecast request failed: %w", err)
	}

	return parseWeatherResponse(&response)
}

// ============================================================================
// Response parsers
// ============================================================================

func parseProximityResponse(data *cercaliaProximityResponse) ([]POI, error) {
	if data.Proximity == nil || data.Proximity.PoiList == nil {
		return []POI{}, nil
	}

	pois := data.Proximity.PoiList.Poi
	if len(pois) == 0 {
		return []POI{}, nil
	}

	results := make([]POI, 0, len(pois))
	for _, poi := range pois {
		parsed, err := parsePOI(&poi)
		if err != nil {
			return nil, err
		}
		results = append(results, *parsed)
	}

	return results, nil
}

func parseGeomResponse(data *cercaliaGeomResponse) ([]POI, error) {
	if data.GetPoicats == nil || data.GetPoicats.PoiList == nil {
		return []POI{}, nil
	}

	pois := data.GetPoicats.PoiList.Poi
	if len(pois) == 0 {
		return []POI{}, nil
	}

	results := make([]POI, 0, len(pois))
	for _, poi := range pois {
		parsed, err := parsePOI(&poi)
		if err != nil {
			return nil, err
		}
		results = append(results, *parsed)
	}

	return results, nil
}

func parseMapResponse(data *cercaliaMapResponse, useGridFilter bool) ([]POI, error) {
	if data.Map == nil {
		return []POI{}, nil
	}

	var poicatsContainer *cercaliaGetPoicats
	if useGridFilter {
		poicatsContainer = data.Map.GPoicats
	} else {
		poicatsContainer = data.Map.GetPoicats
	}

	if poicatsContainer == nil || poicatsContainer.PoiList == nil {
		return []POI{}, nil
	}

	pois := poicatsContainer.PoiList.Poi
	if len(pois) == 0 {
		return []POI{}, nil
	}

	results := make([]POI, 0, len(pois))
	for _, poi := range pois {
		parsed, err := parsePOI(&poi)
		if err != nil {
			return nil, err
		}
		results = append(results, *parsed)
	}

	return results, nil
}

func parsePOI(poi *cercaliaPoiItem) (*POI, error) {
	// Validate coordinates exist (Golden Rule 3: Strict Coordinates)
	if poi.Coord == nil {
		return nil, errors.New("POI coordinates are missing")
	}

	coord := cercalia.ParseCoord(poi.Coord)
	if !cercalia.IsValidCoord(coord) {
		return nil, errors.New("POI has invalid zero coordinates")
	}

	result := &POI{
		ID:           poi.ID,
		Name:         cercalia.GetEntityValue(poi.Name),
		CategoryCode: poi.CategoryID,
		Coord:        coord,
	}

	// Optional fields
	if poi.Info != nil {
		info := cercalia.GetEntityValue(poi.Info)
		if info != "" {
			result.Info = &info
		}
	}

	if poi.SubcategoryID != "" && poi.SubcategoryID != "-1" {
		result.SubcategoryCode = cercalia.StringPtr(poi.SubcategoryID)
	}

	if poi.Geometry != "" {
		result.Geometry = cercalia.StringPtr(poi.Geometry)
	}

	if poi.Dist != "" {
		if dist, err := strconv.Atoi(poi.Dist); err == nil {
			result.Distance = &dist
		}
	}

	if poi.Pos != "" {
		if pos, err := strconv.Atoi(poi.Pos); err == nil {
			result.Position = &pos
		}
	}

	if poi.RouteDist != "" {
		if rd, err := strconv.Atoi(poi.RouteDist); err == nil {
			result.RouteDistance = &rd
		}
	}

	if poi.RouteTime != "" {
		if rt, err := strconv.Atoi(poi.RouteTime); err == nil {
			result.RouteTime = &rt
		}
	}

	if poi.RouteRealtime != "" {
		if rrt, err := strconv.Atoi(poi.RouteRealtime); err == nil {
			result.RouteRealtime = &rrt
		}
	}

	if poi.RouteWeight != "" {
		if rw, err := strconv.Atoi(poi.RouteWeight); err == nil {
			result.RouteWeightValue = &rw
		}
	}

	if poi.Ge != nil {
		result.Ge = parseGeographicElement(poi.Ge)
	}

	if poi.Pixels != nil {
		x, _ := strconv.Atoi(poi.Pixels.X)
		y, _ := strconv.Atoi(poi.Pixels.Y)
		result.Pixels = &Pixels{X: x, Y: y}
	}

	return result, nil
}

func parseGeographicElement(ge *cercaliaGeographicElement) *GeographicElement {
	result := &GeographicElement{}

	if ge.HouseNumber != nil {
		result.HouseNumber = cercalia.StringPtr(cercalia.GetEntityValue(ge.HouseNumber))
	}

	if ge.Street != nil {
		result.Street = cercalia.StringPtr(cercalia.GetEntityValue(ge.Street))
		result.StreetCode = cercalia.StringPtr(cercalia.GetEntityID(ge.Street))
	}

	// Golden Rule: map city -> locality
	if ge.City != nil {
		result.Locality = cercalia.StringPtr(cercalia.GetEntityValue(ge.City))
		result.LocalityCode = cercalia.StringPtr(cercalia.GetEntityID(ge.City))
	}

	// Golden Rule: use municipalityCode (with typo)
	if ge.Municipality != nil {
		result.Municipality = cercalia.StringPtr(cercalia.GetEntityValue(ge.Municipality))
		result.MunicipalityCode = cercalia.StringPtr(cercalia.GetEntityID(ge.Municipality))
	}

	if ge.Subregion != nil {
		result.Subregion = cercalia.StringPtr(cercalia.GetEntityValue(ge.Subregion))
		result.SubregionCode = cercalia.StringPtr(cercalia.GetEntityID(ge.Subregion))
	}

	if ge.Region != nil {
		result.Region = cercalia.StringPtr(cercalia.GetEntityValue(ge.Region))
		result.RegionCode = cercalia.StringPtr(cercalia.GetEntityID(ge.Region))
	}

	if ge.Country != nil {
		result.Country = cercalia.StringPtr(cercalia.GetEntityValue(ge.Country))
		result.CountryCode = cercalia.StringPtr(cercalia.GetEntityID(ge.Country))
	}

	return result
}

func parseWeatherResponse(data *cercaliaProximityResponse) (*WeatherForecast, error) {
	if data.Proximity == nil || data.Proximity.PoiList == nil || len(data.Proximity.PoiList.Poi) == 0 {
		return nil, nil
	}

	poi := &data.Proximity.PoiList.Poi[0]

	// Validate coordinates
	if poi.Coord == nil {
		return nil, errors.New("weather POI coordinates are missing")
	}

	coord := cercalia.ParseCoord(poi.Coord)
	if !cercalia.IsValidCoord(coord) {
		return nil, errors.New("weather POI has invalid zero coordinates")
	}

	// Parse info field containing weather data
	infoStr := ""
	if poi.Info != nil {
		infoStr = cercalia.GetEntityValue(poi.Info)
	}

	forecasts := parseWeatherInfo(infoStr)

	return &WeatherForecast{
		LocationName: cercalia.GetEntityValue(poi.Name),
		Coord:        coord,
		LastUpdate:   forecasts.lastUpdate,
		Forecasts:    forecasts.days,
	}, nil
}

type parsedWeather struct {
	lastUpdate *string
	days       []WeatherDayForecast
}

func parseWeatherInfo(info string) parsedWeather {
	if info == "" {
		return parsedWeather{days: []WeatherDayForecast{}}
	}

	parts := strings.Split(info, "|")
	if len(parts) < 2 {
		return parsedWeather{days: []WeatherDayForecast{}}
	}

	lastUpdate := parts[0]
	days := []WeatherDayForecast{}

	i := 1
	dayNum := 1

	for i < len(parts) && dayNum <= 6 {
		date := parts[i]
		if date == "" || !strings.Contains(date, "-") {
			i++
			continue
		}

		forecast := WeatherDayForecast{Date: date}

		if dayNum <= 2 {
			// Full format with 00-12 and 12-24 splits
			if i+10 <= len(parts) {
				forecast.PrecipitationChance0012 = parseOptionalFloat(parts[i+1])
				forecast.PrecipitationChance1224 = parseOptionalFloat(parts[i+2])
				forecast.SnowLevel0012 = parseOptionalFloat(parts[i+3])
				forecast.SnowLevel1224 = parseOptionalFloat(parts[i+4])
				forecast.SkyConditions0012 = parseOptionalFloat(parts[i+5])
				forecast.SkyConditions1224 = parseOptionalFloat(parts[i+6])
				forecast.WindSpeed0012 = parseOptionalFloat(parts[i+7])
				forecast.WindSpeed1224 = parseOptionalFloat(parts[i+8])
				forecast.TemperatureMax = parseOptionalFloat(parts[i+9])
				forecast.TemperatureMin = parseOptionalFloat(parts[i+10])
				i += 11
			} else {
				break
			}
		} else if dayNum == 3 {
			// Day 3 has no wind
			if i+8 <= len(parts) {
				forecast.PrecipitationChance0012 = parseOptionalFloat(parts[i+1])
				forecast.PrecipitationChance1224 = parseOptionalFloat(parts[i+2])
				forecast.SnowLevel0012 = parseOptionalFloat(parts[i+3])
				forecast.SnowLevel1224 = parseOptionalFloat(parts[i+4])
				forecast.SkyConditions0012 = parseOptionalFloat(parts[i+5])
				forecast.SkyConditions1224 = parseOptionalFloat(parts[i+6])
				forecast.TemperatureMax = parseOptionalFloat(parts[i+7])
				forecast.TemperatureMin = parseOptionalFloat(parts[i+8])
				i += 9
			} else {
				break
			}
		} else {
			// Days 4-6 simplified format
			if i+5 <= len(parts) {
				forecast.PrecipitationChance0012 = parseOptionalFloat(parts[i+1])
				forecast.SnowLevel0012 = parseOptionalFloat(parts[i+2])
				forecast.SkyConditions0012 = parseOptionalFloat(parts[i+3])
				forecast.TemperatureMax = parseOptionalFloat(parts[i+4])
				forecast.TemperatureMin = parseOptionalFloat(parts[i+5])
				i += 6
			} else {
				break
			}
		}

		days = append(days, forecast)
		dayNum++
	}

	return parsedWeather{lastUpdate: &lastUpdate, days: days}
}

func parseOptionalFloat(value string) *float64 {
	if value == "" || strings.TrimSpace(value) == "" {
		return nil
	}
	f, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return nil
	}
	return &f
}

func boolToStr(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
