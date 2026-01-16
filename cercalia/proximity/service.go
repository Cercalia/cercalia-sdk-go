// Package proximity provides proximity (nearest POI) search for the Cercalia API.
package proximity

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// Service provides proximity search operations.
type Service struct {
	client *cercalia.Client
}

// NewService creates a new proximity service.
func NewService(client *cercalia.Client) *Service {
	return &Service{client: client}
}

// FindNearest finds the nearest POIs from a center point.
//
// Parameters:
//   - params: Search parameters including center, categories, count, etc.
//
// Returns:
//   - Result with list of nearest POIs
//
// Example:
//
//	service := proximity.NewService(client)
//	result, err := service.FindNearest(ctx, proximity.Params{
//		Center:     cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734},
//		Categories: []string{"C001"}, // Gas stations
//		Count:      5,
//	})
func (s *Service) FindNearest(ctx context.Context, params Params) (*Result, error) {
	queryParams := url.Values{}
	queryParams.Set("cmd", "prox")
	queryParams.Set("mocs", "gdd")
	queryParams.Set("mo", fmt.Sprintf("%f,%f", params.Center.Lat, params.Center.Lng))

	if params.Count > 0 {
		queryParams.Set("num", strconv.Itoa(params.Count))
	}

	if params.MaxRadius > 0 {
		queryParams.Set("rad", strconv.Itoa(params.MaxRadius))
	}

	if len(params.Categories) > 0 {
		queryParams.Set("rqpoicats", strings.Join(params.Categories, ","))
	}

	if params.IncludeRouting && params.RouteWeight != "" {
		queryParams.Set("weight", string(params.RouteWeight))
	}

	var response cercaliaProximityResponse
	if err := cercalia.Request(ctx, s.client, queryParams, &response); err != nil {
		return nil, fmt.Errorf("proximity request failed: %w", err)
	}

	return parseResponse(&response, params.Center)
}

// FindNearestByCategory is a convenience method to find nearest POIs by a single category.
//
// Parameters:
//   - center: Search center coordinate
//   - categoryCode: POI category code (e.g., "C001" for gas station)
//   - count: Maximum number of results
//
// Returns:
//   - Result with list of nearest POIs of the specified category
func (s *Service) FindNearestByCategory(ctx context.Context, center cercalia.Coordinate, categoryCode string, count int) (*Result, error) {
	return s.FindNearest(ctx, Params{
		Center:     center,
		Categories: []string{categoryCode},
		Count:      count,
	})
}

// FindNearestWithRouting finds nearest POIs with route distance/time calculation.
//
// Parameters:
//   - center: Search center coordinate
//   - categoryCode: POI category code
//   - weight: Route optimization criteria (time or distance)
//   - count: Maximum number of results
//
// Returns:
//   - Result with POIs including route distance/time information
func (s *Service) FindNearestWithRouting(ctx context.Context, center cercalia.Coordinate, categoryCode string, weight RouteWeight, count int) (*Result, error) {
	return s.FindNearest(ctx, Params{
		Center:         center,
		Categories:     []string{categoryCode},
		Count:          count,
		IncludeRouting: true,
		RouteWeight:    weight,
	})
}

// parseResponse parses the Cercalia proximity response into the SDK Result format.
func parseResponse(data *cercaliaProximityResponse, center cercalia.Coordinate) (*Result, error) {
	if data.Proximity == nil || data.Proximity.PoiList == nil {
		return &Result{Items: []Item{}, Center: center, TotalFound: 0}, nil
	}

	pois := data.Proximity.PoiList.Poi
	if len(pois) == 0 {
		return &Result{Items: []Item{}, Center: center, TotalFound: 0}, nil
	}

	items := make([]Item, 0, len(pois))
	for _, poi := range pois {
		item, err := parseItem(&poi)
		if err != nil {
			return nil, fmt.Errorf("failed to parse POI item: %w", err)
		}
		items = append(items, *item)
	}

	return &Result{
		Items:      items,
		Center:     center,
		TotalFound: len(items),
	}, nil
}

// parseItem parses a single POI item from the API response.
// Following Golden Rules:
// - Strict coordinates: validate existence before parsing
// - Direct mapping: no fallbacks for administrative fields
// - ID transparency: include all available IDs
func parseItem(poi *cercaliaPoiItem) (*Item, error) {
	// Strict coordinates: validate existence
	if poi.Coord == nil {
		return nil, errors.New("invalid POI: missing coordinates")
	}

	coord := cercalia.ParseCoord(poi.Coord)
	if !cercalia.IsValidCoord(coord) {
		return nil, errors.New("invalid POI: zero coordinates")
	}

	item := &Item{
		ID:    poi.ID,
		Name:  cercalia.GetEntityValue(poi.Name),
		Coord: coord,
	}

	// Parse distance
	if poi.Dist != "" {
		if dist, err := strconv.Atoi(poi.Dist); err == nil {
			item.Distance = dist
		}
	}

	// Parse position
	if poi.Pos != "" {
		if pos, err := strconv.Atoi(poi.Pos); err == nil {
			item.Position = &pos
		}
	}

	// Category codes (direct mapping)
	if poi.CategoryID != "" {
		item.CategoryCode = cercalia.StringPtr(poi.CategoryID)
	}

	if poi.SubcategoryID != "" && poi.SubcategoryID != "-1" {
		item.SubcategoryCode = cercalia.StringPtr(poi.SubcategoryID)
	}

	// Geometry type (transparency)
	if poi.Geometry != "" {
		item.Geometry = cercalia.StringPtr(poi.Geometry)
	}

	// Info
	if poi.Info != nil {
		info := cercalia.GetEntityValue(poi.Info)
		if info != "" {
			item.Info = &info
		}
	}

	// Geographic element
	if poi.Ge != nil {
		item.Ge = parseGeographicElement(poi.Ge)
	}

	// Routing data
	if poi.RouteDist != "" {
		if dist, err := strconv.Atoi(poi.RouteDist); err == nil {
			item.RouteDistance = &dist
		}
	}

	if poi.RouteTime != "" {
		if time, err := strconv.Atoi(poi.RouteTime); err == nil {
			item.RouteTime = &time
		}
	}

	if poi.RouteRealtime != "" {
		if rt, err := strconv.Atoi(poi.RouteRealtime); err == nil {
			item.RouteRealtime = &rt
		}
	}

	if poi.RouteWeight != "" {
		if weight, err := strconv.Atoi(poi.RouteWeight); err == nil {
			item.RouteWeightValue = &weight
		}
	}

	return item, nil
}

// parseGeographicElement parses geographic element (address) information.
// Following Golden Rules:
// - Uses locality/localityCode instead of city/cityId
// - Uses municipalityCode (with intentional typo) to match API
// - All name fields have their corresponding Code field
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
