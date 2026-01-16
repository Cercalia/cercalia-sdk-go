package geoment

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// Service provides geographic element geometry operations.
type Service struct {
	client *cercalia.Client
}

// NewService creates a new Geoment service instance.
func NewService(client *cercalia.Client) *Service {
	return &Service{client: client}
}

// GetMunicipalityGeometry retrieves the geometry for a municipality or region.
//
// Either MuncCode or SubregCode must be provided in options.
// Returns GeographicElementResult with WKT polygon.
//
// Example (Madrid municipality):
//
//	result, err := service.GetMunicipalityGeometry(ctx, MunicipalityOptions{
//	    MuncCode: "ESP280796",
//	})
//
// Example (Madrid region):
//
//	result, err := service.GetMunicipalityGeometry(ctx, MunicipalityOptions{
//	    SubregCode: "ESP28",
//	})
func (s *Service) GetMunicipalityGeometry(ctx context.Context, opts MunicipalityOptions) (*Result, error) {
	if opts.MuncCode == "" && opts.SubregCode == "" {
		return nil, fmt.Errorf("either MuncCode or SubregCode must be provided")
	}

	params := url.Values{}

	if opts.MuncCode != "" {
		params.Set("munc", opts.MuncCode)
	}
	if opts.SubregCode != "" {
		params.Set("subregc", opts.SubregCode)
	}
	if opts.Tolerance != nil {
		params.Set("tolerance", fmt.Sprintf("%d", *opts.Tolerance))
	}

	elementType := ElementTypeMunicipality
	if opts.SubregCode != "" {
		elementType = ElementTypeRegion
	}

	return s.fetchGeometry(ctx, params, elementType)
}

// GetPostalCodeGeometry retrieves the geometry for a postal code.
//
// Example:
//
//	result, err := service.GetPostalCodeGeometry(ctx, PostalCodeOptions{
//	    PCode: "28001",
//	    CountryCode: "ESP",
//	})
func (s *Service) GetPostalCodeGeometry(ctx context.Context, opts PostalCodeOptions) (*Result, error) {
	if opts.PCode == "" {
		return nil, fmt.Errorf("PCode is required")
	}

	params := url.Values{}
	params.Set("pcode", opts.PCode)

	if opts.CountryCode != "" {
		params.Set("ctryc", opts.CountryCode)
	}
	if opts.Tolerance != nil {
		params.Set("tolerance", fmt.Sprintf("%d", *opts.Tolerance))
	}

	return s.fetchGeometry(ctx, params, ElementTypePostalCode)
}

// GetPOIGeometry retrieves the geometry for a Point of Interest.
//
// Example:
//
//	result, err := service.GetPOIGeometry(ctx, POIOptions{
//	    POICode: "POI123456",
//	})
func (s *Service) GetPOIGeometry(ctx context.Context, opts POIOptions) (*Result, error) {
	if opts.POICode == "" {
		return nil, fmt.Errorf("POICode is required")
	}

	params := url.Values{}
	params.Set("poic", opts.POICode)

	if opts.Tolerance != nil {
		params.Set("tolerance", fmt.Sprintf("%d", *opts.Tolerance))
	}

	return s.fetchGeometry(ctx, params, ElementTypePOI)
}

// fetchGeometry is the common method to fetch geometry from Cercalia API.
func (s *Service) fetchGeometry(ctx context.Context, params url.Values, elementType ElementType) (*Result, error) {
	params.Set("cmd", "geoment")
	params.Set("cs", "4326") // Always use Lat/Lng WGS84

	var data cercaliaGeomentResponse
	if err := cercalia.Request(ctx, s.client, params, &data); err != nil {
		return nil, fmt.Errorf("geoment request failed: %w", err)
	}

	return s.mapResponse(&data, elementType)
}

// mapResponse extracts the geographic element from the API response.
func (s *Service) mapResponse(data *cercaliaGeomentResponse, elementType ElementType) (*Result, error) {
	// Response can be in two formats:
	// 1. { geographic_elements: { geographic_element: [...] } }
	// 2. { ge: { ... } }
	var elementData interface{}

	if data.GeographicElements != nil && data.GeographicElements.GeographicElement != nil {
		elementData = data.GeographicElements.GeographicElement
	} else if data.GE != nil {
		elementData = data.GE
	}

	if elementData == nil {
		return nil, fmt.Errorf("no geographic elements found in response")
	}

	// Handle array vs single object (Cercalia inconsistency)
	var element map[string]interface{}

	switch e := elementData.(type) {
	case []interface{}:
		if len(e) == 0 {
			return nil, fmt.Errorf("empty geographic element array in response")
		}
		var ok bool
		element, ok = e[0].(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid element format in array")
		}
	case map[string]interface{}:
		element = e
	default:
		// Try to unmarshal
		elementBytes, err := json.Marshal(elementData)
		if err != nil {
			return nil, fmt.Errorf("failed to process element data: %w", err)
		}

		// Try as array first
		var elements []map[string]interface{}
		if err := json.Unmarshal(elementBytes, &elements); err == nil && len(elements) > 0 {
			element = elements[0]
		} else {
			// Try as single object
			if err := json.Unmarshal(elementBytes, &element); err != nil {
				return nil, fmt.Errorf("failed to parse element data: %w", err)
			}
		}
	}

	return s.mapElement(element, elementType)
}

// mapElement maps a single element to Result.
func (s *Service) mapElement(elem map[string]interface{}, elementType ElementType) (*Result, error) {
	result := &Result{
		Type: elementType,
	}

	// Extract code from @id (Golden Rule #2: use Code suffix)
	if id, ok := elem["@id"].(string); ok {
		result.Code = id
	}

	// Extract name from @name (can be empty - Golden Rule #1: no fallbacks)
	if name, ok := elem["@name"].(string); ok {
		result.Name = name
	}

	// Extract level from @type (Golden Rule #4: transparency of geometry type)
	if typeVal, ok := elem["@type"].(string); ok {
		result.Level = typeVal
	}

	// Extract WKT - try multiple possible paths (Cercalia API inconsistency)
	wkt := s.extractWKT(elem)
	if wkt == "" {
		return nil, fmt.Errorf("geometry WKT missing in response")
	}
	result.WKT = wkt

	return result, nil
}

// extractWKT tries multiple paths to find WKT in the element.
func (s *Service) extractWKT(elem map[string]interface{}) string {
	// Try geometry.wkt path
	if geometry, ok := elem["geometry"].(map[string]interface{}); ok {
		if wkt := s.getWKTValue(geometry["wkt"]); wkt != "" {
			return wkt
		}
	}

	// Try geom path
	if geom, ok := elem["geom"]; ok {
		switch g := geom.(type) {
		case string:
			return g
		case map[string]interface{}:
			if wkt := s.getWKTValue(g["wkt"]); wkt != "" {
				return wkt
			}
			if wkt := s.getWKTValue(g["value"]); wkt != "" {
				return wkt
			}
		}
	}

	// Try direct wkt path
	if wkt := s.getWKTValue(elem["wkt"]); wkt != "" {
		return wkt
	}

	return ""
}

// getWKTValue extracts WKT string from various formats.
func (s *Service) getWKTValue(val interface{}) string {
	if val == nil {
		return ""
	}

	switch v := val.(type) {
	case string:
		return v
	case map[string]interface{}:
		if value, ok := v["value"].(string); ok {
			return value
		}
	}

	return ""
}
