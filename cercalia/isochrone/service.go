// Package isochrone provides isochrone (service area) calculation for the Cercalia API.
package isochrone

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// Service provides isochrone (service area) calculation operations.
type Service struct {
	client *cercalia.Client
}

// NewService creates a new isochrone service.
func NewService(client *cercalia.Client) *Service {
	return &Service{client: client}
}

// Calculate calculates a single isochrone (service area) from a center point.
//
// An isochrone is a polygon representing the area reachable from a center point
// within a given time or distance constraint.
//
// Parameters:
//   - center: Center coordinate for the isochrone (WGS84)
//   - params: Isochrone calculation parameters (value, weight, method)
//
// Returns:
//   - Result with WKT polygon geometry
//
// Example:
//
//	service := isochrone.NewService(client)
//
//	// 10-minute driving time isochrone
//	result, err := service.Calculate(ctx, cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}, isochrone.Params{
//		Value:  10,
//		Weight: isochrone.WeightTime,
//	})
//
//	// 1000-meter distance isochrone
//	result, err := service.Calculate(ctx, cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}, isochrone.Params{
//		Value:  1000,
//		Weight: isochrone.WeightDistance,
//	})
func (s *Service) Calculate(ctx context.Context, center cercalia.Coordinate, params Params) (*Result, error) {
	if params.Value <= 0 {
		return nil, errors.New("isochrone value must be greater than zero")
	}

	// Default weight to time if not specified
	weight := params.Weight
	if weight == "" {
		weight = WeightTime
	}

	// Default method to concavehull if not specified
	method := params.Method
	if method == "" {
		method = MethodConcaveHull
	}

	// Convert value to API format:
	// - time: minutes -> milliseconds
	// - distance: meters (no conversion)
	apiValue := params.Value
	if weight == WeightTime {
		apiValue = params.Value * 60 * 1000
	}

	queryParams := url.Values{}
	queryParams.Set("cmd", "isochrone")
	queryParams.Set("mo", fmt.Sprintf("%f,%f", center.Lng, center.Lat))
	queryParams.Set("isolevels", strconv.FormatFloat(apiValue, 'f', 0, 64))
	queryParams.Set("weight", string(weight))
	queryParams.Set("method", string(method))
	queryParams.Set("mocs", "4326")
	queryParams.Set("ocs", "4326")

	var response cercaliaIsochroneResponse
	if err := cercalia.Request(ctx, s.client, queryParams, &response); err != nil {
		return nil, fmt.Errorf("isochrone request failed: %w", err)
	}

	if response.Isochrones == nil || len(response.Isochrones.Isochrone) == 0 {
		return nil, errors.New("no isochrone data found in response")
	}

	return mapIsochroneLevel(&response.Isochrones.Isochrone[0], center, params.Value, weight)
}

// CalculateMultiple calculates multiple isochrones (concentric service areas) in a single API request.
//
// This method allows you to calculate multiple isochrone levels at once.
// For example, 5, 10, and 15-minute travel time isochrones.
//
// Parameters:
//   - center: Center coordinate (WGS84)
//   - values: Array of values (e.g., [5, 10, 15] for 5, 10, 15 minutes)
//   - params: Base options (weight, method) - Value field is ignored, values array is used
//
// Returns:
//   - Array of Result, one for each value
//
// Example:
//
//	service := isochrone.NewService(client)
//
//	// Multiple time-based isochrones
//	results, err := service.CalculateMultiple(ctx, cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734},
//		[]float64{5, 10, 15},
//		isochrone.Params{Weight: isochrone.WeightTime},
//	)
//
//	// Multiple distance-based isochrones
//	results, err := service.CalculateMultiple(ctx, cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734},
//		[]float64{500, 1000, 2000},
//		isochrone.Params{Weight: isochrone.WeightDistance, Method: isochrone.MethodConvexHull},
//	)
func (s *Service) CalculateMultiple(ctx context.Context, center cercalia.Coordinate, values []float64, params Params) ([]Result, error) {
	if len(values) == 0 {
		return nil, errors.New("at least one value must be provided")
	}

	for _, v := range values {
		if v <= 0 {
			return nil, errors.New("all isochrone values must be greater than zero")
		}
	}

	// Default weight to time if not specified
	weight := params.Weight
	if weight == "" {
		weight = WeightTime
	}

	// Default method to concavehull if not specified
	method := params.Method
	if method == "" {
		method = MethodConcaveHull
	}

	// Convert values to API format
	apiValues := make([]string, len(values))
	for i, v := range values {
		apiValue := v
		if weight == WeightTime {
			apiValue = v * 60 * 1000
		}
		apiValues[i] = strconv.FormatFloat(apiValue, 'f', 0, 64)
	}

	queryParams := url.Values{}
	queryParams.Set("cmd", "isochrone")
	queryParams.Set("mo", fmt.Sprintf("%f,%f", center.Lng, center.Lat))
	queryParams.Set("isolevels", strings.Join(apiValues, ","))
	queryParams.Set("weight", string(weight))
	queryParams.Set("method", string(method))
	queryParams.Set("mocs", "4326")
	queryParams.Set("ocs", "4326")

	var response cercaliaIsochroneResponse
	if err := cercalia.Request(ctx, s.client, queryParams, &response); err != nil {
		return nil, fmt.Errorf("multi-isochrone request failed: %w", err)
	}

	if response.Isochrones == nil || len(response.Isochrones.Isochrone) == 0 {
		return nil, errors.New("no isochrone data found in response")
	}

	results := make([]Result, 0, len(response.Isochrones.Isochrone))
	for i, level := range response.Isochrones.Isochrone {
		// Ensure we don't go out of bounds on values array
		valueIndex := i
		if valueIndex >= len(values) {
			valueIndex = len(values) - 1
		}

		result, err := mapIsochroneLevel(&level, center, values[valueIndex], weight)
		if err != nil {
			return nil, fmt.Errorf("failed to map isochrone level %d: %w", i, err)
		}
		results = append(results, *result)
	}

	return results, nil
}

// mapIsochroneLevel maps a Cercalia isochrone level to the SDK Result format.
//
// Following Golden Rules:
// 1. Direct Mapping: No fallbacks, if API returns empty we return error
// 2. Transparency: Include raw level value from API
func mapIsochroneLevel(level *cercaliaIsochroneLevel, center cercalia.Coordinate, value float64, weight Weight) (*Result, error) {
	// Extract WKT polygon (direct mapping)
	wkt := getIsochroneWKT(level)
	if wkt == "" {
		return nil, errors.New("no WKT polygon found in isochrone response")
	}

	// Extract level attribute (transparency)
	if level.Level == "" {
		return nil, errors.New("no level attribute found in isochrone response")
	}

	return &Result{
		WKT:    wkt,
		Center: center,
		Value:  value,
		Weight: weight,
		Level:  level.Level,
	}, nil
}

// getIsochroneWKT extracts the WKT value from an isochrone level.
// It checks all possible formats and returns the first non-empty value.
func getIsochroneWKT(level *cercaliaIsochroneLevel) string {
	if level == nil {
		return ""
	}
	if level.Value != "" {
		return level.Value
	}
	if level.Valor != "" {
		return level.Valor
	}
	return level.AtVal
}
