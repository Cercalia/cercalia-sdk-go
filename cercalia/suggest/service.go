package suggest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

const (
	// SuggestBaseURL is the base URL for Cercalia Suggest API (different from main services).
	SuggestBaseURL = "https://lb.cercalia.com/suggest/SuggestServlet"
)

// Service provides address and POI autocomplete using Cercalia Suggest API.
type Service struct {
	client *cercalia.Client
}

// NewService creates a new Suggest service instance.
func NewService(client *cercalia.Client) *Service {
	return &Service{client: client}
}

// Search searches for address/POI suggestions based on partial text input.
// Use this method for autocomplete/typeahead functionality.
// Returns suggestions ordered by relevance. Minimum 3 characters recommended for best results.
func (s *Service) Search(ctx context.Context, opts Options) ([]Result, error) {
	if opts.Text == "" {
		return []Result{}, nil
	}

	params := url.Values{}
	params.Set("t", opts.Text)

	// Geographic type filter
	if opts.GeoType != "" {
		params.Set("getype", string(opts.GeoType))
	}

	// Geographic filters
	if opts.CountryCode != "" {
		params.Set("ctryc", strings.ToUpper(opts.CountryCode))
	}
	if opts.RegionCode != "" {
		params.Set("regc", opts.RegionCode)
	}
	if opts.SubregionCode != "" {
		params.Set("subregc", opts.SubregionCode)
	}
	if opts.MunicipalityCode != "" {
		params.Set("munc", opts.MunicipalityCode)
	}
	if opts.StreetCode != "" {
		params.Set("rsc", opts.StreetCode)
	}
	if opts.PostalCodePrefix != "" {
		params.Set("rscp", opts.PostalCodePrefix)
	}

	// Language
	if opts.Language != "" {
		params.Set("lang", opts.Language)
	}

	// Proximity search
	if opts.Center != nil {
		params.Set("pt", fmt.Sprintf("%f,%f", opts.Center.Lat, opts.Center.Lng))
		if opts.Radius > 0 {
			params.Set("d", strconv.FormatFloat(opts.Radius, 'f', -1, 64))
		}
	}

	// POI categories
	if len(opts.POICategories) > 0 {
		params.Set("poicat", strings.Join(opts.POICategories, ","))
	}

	data, err := s.requestSuggest(ctx, params)
	if err != nil {
		return nil, err
	}

	return s.parseSuggestResponse(data)
}

// SearchStreets searches for street suggestions only.
// Convenience method for street-only autocomplete.
func (s *Service) SearchStreets(ctx context.Context, text string, countryCode string) ([]Result, error) {
	return s.Search(ctx, Options{
		Text:        text,
		GeoType:     GeoTypeStreet,
		CountryCode: countryCode,
	})
}

// SearchCities searches for city/locality suggestions only.
// Convenience method for city-only autocomplete.
func (s *Service) SearchCities(ctx context.Context, text string, countryCode string) ([]Result, error) {
	return s.Search(ctx, Options{
		Text:        text,
		GeoType:     GeoTypeCity,
		CountryCode: countryCode,
	})
}

// SearchPOIsOptions contains optional parameters for POI search.
type SearchPOIsOptions struct {
	CountryCode   string
	Center        *cercalia.Coordinate
	Radius        float64
	POICategories []string
}

// SearchPOIs searches for POI suggestions only.
// Convenience method for POI-only autocomplete.
func (s *Service) SearchPOIs(ctx context.Context, text string, opts *SearchPOIsOptions) ([]Result, error) {
	searchOpts := Options{
		Text:    text,
		GeoType: GeoTypePOI,
	}

	if opts != nil {
		searchOpts.CountryCode = opts.CountryCode
		searchOpts.Center = opts.Center
		searchOpts.Radius = opts.Radius
		searchOpts.POICategories = opts.POICategories
	}

	return s.Search(ctx, searchOpts)
}

// Geocode geocodes a suggestion to get precise coordinates.
// After selecting a suggestion from Search(), use this method to get
// the exact coordinates for the address. For streets, you can specify
// a house number to get the precise location.
func (s *Service) Geocode(ctx context.Context, opts GeocodeOptions) (*GeocodeResult, error) {
	params := url.Values{}

	if opts.CityCode != "" {
		params.Set("ctc", opts.CityCode)
	}
	if opts.PostalCode != "" {
		params.Set("pcode", opts.PostalCode)
	}
	if opts.StreetCode != "" {
		params.Set("stc", opts.StreetCode)
	}
	if opts.StreetNumber != "" {
		params.Set("stnum", opts.StreetNumber)
	}
	if opts.CountryCode != "" {
		params.Set("ctryc", strings.ToUpper(opts.CountryCode))
	}

	data, err := s.requestSuggest(ctx, params)
	if err != nil {
		return nil, err
	}

	return s.parseGeocodeResponse(data)
}

// FindAndGeocodeOptions contains optional parameters for FindAndGeocode.
type FindAndGeocodeOptions struct {
	CountryCode  string
	StreetNumber string
}

// FindAndGeocode combines search and geocode - finds and geocodes the best match.
// This is a convenience method that combines search and geocode in one call.
// Useful when you need coordinates directly from a text query.
// Returns nil if no results found.
func (s *Service) FindAndGeocode(ctx context.Context, text string, opts *FindAndGeocodeOptions) (*GeocodeResult, error) {
	searchOpts := Options{Text: text}
	if opts != nil && opts.CountryCode != "" {
		searchOpts.CountryCode = opts.CountryCode
	}

	suggestions, err := s.Search(ctx, searchOpts)
	if err != nil {
		return nil, err
	}

	if len(suggestions) == 0 {
		return nil, nil
	}

	best := suggestions[0]

	// If suggestion already has coordinates, return them
	if best.Coord != nil {
		result := &GeocodeResult{
			Coord:            *best.Coord,
			FormattedAddress: best.DisplayText,
			Name:             &best.DisplayText,
		}

		if best.Street != nil {
			result.StreetCode = best.Street.Code
			result.StreetName = best.Street.Name
		}
		if best.City != nil {
			result.CityCode = best.City.Code
			result.CityName = best.City.Name
		}
		if best.Municipality != nil {
			result.MunicipalityCode = best.Municipality.Code
			result.MunicipalityName = best.Municipality.Name
		}
		if best.Subregion != nil {
			result.SubregionCode = best.Subregion.Code
			result.SubregionName = best.Subregion.Name
		}
		if best.Region != nil {
			result.RegionCode = best.Region.Code
			result.RegionName = best.Region.Name
		}
		if best.Country != nil {
			result.CountryCode = best.Country.Code
			result.CountryName = best.Country.Name
		}
		result.PostalCode = best.PostalCode

		return result, nil
	}

	// Otherwise geocode the suggestion
	geocodeOpts := GeocodeOptions{}
	if best.Street != nil && best.Street.Code != nil {
		geocodeOpts.StreetCode = *best.Street.Code
	}
	if best.City != nil && best.City.Code != nil {
		geocodeOpts.CityCode = *best.City.Code
	}
	if opts != nil && opts.StreetNumber != "" {
		geocodeOpts.StreetNumber = opts.StreetNumber
	}
	if best.Country != nil && best.Country.Code != nil {
		geocodeOpts.CountryCode = *best.Country.Code
	} else if opts != nil && opts.CountryCode != "" {
		geocodeOpts.CountryCode = opts.CountryCode
	}

	return s.Geocode(ctx, geocodeOpts)
}

// requestSuggest makes a request to the Suggest API (uses Solr JSON format, not standard Cercalia XML).
func (s *Service) requestSuggest(ctx context.Context, params url.Values) (*solrResponse, error) {
	params.Set("key", s.client.APIKey())

	reqURL := fmt.Sprintf("%s?%s", SuggestBaseURL, params.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d %s - %s", resp.StatusCode, resp.Status, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	var data solrResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("parsing JSON response: %w", err)
	}

	return &data, nil
}

// parseSuggestResponse parses the Suggest API response into normalized Result array.
func (s *Service) parseSuggestResponse(data *solrResponse) ([]Result, error) {
	// Handle error responses
	if data.ResponseHeader.Status != 0 {
		return nil, fmt.Errorf("Cercalia Suggest API error: status %d", data.ResponseHeader.Status)
	}

	docs := data.Response.Docs
	if len(docs) == 0 {
		return []Result{}, nil
	}

	results := make([]Result, 0, len(docs))
	for _, doc := range docs {
		results = append(results, s.parseSuggestion(doc))
	}

	return results, nil
}

// parseSuggestion parses a single suggestion document from Solr response.
func (s *Service) parseSuggestion(doc solrDoc) Result {
	result := Result{
		ID:          doc.ID,
		DisplayText: s.buildDisplayText(doc),
		Type:        s.determineType(doc),
	}

	// Street information - DIRECT MAPPING from API fields
	if doc.CalleID != "" || doc.CalleNombre != "" || doc.CalleDescripcion != "" {
		result.Street = &StreetInfo{
			Code:        strPtr(doc.CalleID),
			Name:        strPtr(doc.CalleNombre),
			Description: strPtr(doc.CalleDescripcion),
			Type:        strPtr(doc.CalleTipo),
			Article:     strPtr(doc.CalleArticulo),
		}
	}

	// City/locality information - DIRECT MAPPING
	if doc.LocalidadID != "" || doc.LocalidadNombre != "" {
		result.City = &CityInfo{
			Code: strPtr(doc.LocalidadID),
			Name: strPtr(doc.LocalidadNombre),
		}
		if doc.DistritoNombre != "" {
			result.City.BracketLocality = strPtr(doc.DistritoNombre)
		}
	}

	// Postal code - DIRECT MAPPING
	if doc.CodigoPostal != "" {
		result.PostalCode = strPtr(doc.CodigoPostal)
	}

	// Municipality - DIRECT MAPPING
	if doc.MunicipioID != "" || doc.MunicipioNombre != "" {
		result.Municipality = &MunicipalityInfo{
			Code: strPtr(doc.MunicipioID),
			Name: strPtr(doc.MunicipioNombre),
		}
	}

	// Subregion/Province - DIRECT MAPPING
	if doc.ProvinciaID != "" || doc.ProvinciaNombre != "" {
		result.Subregion = &SubregionInfo{
			Code: strPtr(doc.ProvinciaID),
			Name: strPtr(doc.ProvinciaNombre),
		}
	}

	// Region (comunidad autónoma in Spain) - DIRECT MAPPING
	if doc.ComunidadID != "" || doc.ComunidadNombre != "" {
		result.Region = &RegionInfo{
			Code: strPtr(doc.ComunidadID),
			Name: strPtr(doc.ComunidadNombre),
		}
	}

	// Country - DIRECT MAPPING
	if doc.PaisID != "" || doc.PaisNombre != "" {
		result.Country = &CountryInfo{
			Code: strPtr(doc.PaisID),
			Name: strPtr(doc.PaisNombre),
		}
	}

	// Coordinates (format: "lat,lng" as string)
	if doc.Coord != "" && strings.Contains(doc.Coord, ",") {
		parts := strings.Split(doc.Coord, ",")
		if len(parts) == 2 {
			lat, latErr := strconv.ParseFloat(parts[0], 64)
			lng, lngErr := strconv.ParseFloat(parts[1], 64)
			if latErr == nil && lngErr == nil {
				result.Coord = &cercalia.Coordinate{Lat: lat, Lng: lng}
			}
		}
	}

	// House numbers availability - DIRECT MAPPING of all portal fields
	if doc.PortalMin != nil || doc.PortalMax != nil || doc.Portal != nil || doc.PortalDisponible != nil {
		hn := &HouseNumberInfo{
			Available: doc.PortalMin != nil || doc.PortalMax != nil,
			Min:       doc.PortalMin,
			Max:       doc.PortalMax,
		}

		// Parse portal values (API may return string or number)
		if doc.Portal != nil {
			if val := parsePortalValue(doc.Portal); val != nil {
				hn.Current = val
			}
		}
		if doc.PortalDisponible != nil {
			if val := parsePortalValue(doc.PortalDisponible); val != nil {
				hn.Adjusted = val
			}
		}
		hn.IsEnglishFormat = doc.PortalEN

		// Build hint from portal range
		if doc.PortalMin != nil && doc.PortalMax != nil {
			hint := fmt.Sprintf("%d-%d", *doc.PortalMin, *doc.PortalMax)
			hn.Hint = &hint
		}

		result.HouseNumbers = hn
	}

	// Official name flag
	if doc.Oficial == "Y" {
		result.IsOfficial = true
	}

	// Relevance score
	result.Score = doc.Score

	// POI specific data
	if result.Type == ResultTypePOI && (doc.POIID != "" || doc.POIName != "" || doc.POICat != "" || doc.CategoryID != "") {
		poiCode := doc.POIID
		if poiCode == "" {
			poiCode = doc.ID
		}
		poiName := doc.POIName
		if poiName == "" {
			poiName = doc.Nombre
		}
		if poiName == "" {
			poiName = result.DisplayText
		}
		poiCat := doc.POICat
		if poiCat == "" {
			poiCat = doc.CategoryID
		}

		result.POI = &POIInfo{
			Code:         strPtr(poiCode),
			Name:         strPtr(poiName),
			CategoryCode: strPtr(poiCat),
		}
	}

	return result
}

// buildDisplayText builds a human-readable display text from suggestion fields.
func (s *Service) buildDisplayText(doc solrDoc) string {
	var parts []string

	// Street (use descripcion which includes type like "Carrer de Provença")
	street := doc.CalleDescripcion
	if street == "" {
		street = doc.CalleNombre
	}
	if street != "" {
		if doc.Portal != nil {
			parts = append(parts, fmt.Sprintf("%s, %v", street, doc.Portal))
		} else {
			parts = append(parts, street)
		}
	}

	// City/locality (with optional district)
	city := doc.LocalidadNombre
	if city != "" {
		if doc.DistritoNombre != "" {
			parts = append(parts, fmt.Sprintf("%s (%s)", city, doc.DistritoNombre))
		} else {
			parts = append(parts, city)
		}
	}

	// Municipality (if different from city)
	mun := doc.MunicipioNombre
	if mun != "" && mun != city {
		parts = append(parts, mun)
	}

	// Province
	prov := doc.ProvinciaNombre
	if prov != "" {
		parts = append(parts, prov)
	}

	// Country
	country := doc.PaisNombre
	if country != "" {
		parts = append(parts, country)
	}

	// Fallback to name field or id
	if len(parts) == 0 {
		if doc.Nombre != "" {
			return doc.Nombre
		}
		return doc.ID
	}

	return strings.Join(parts, ", ")
}

// determineType determines the type of suggestion based on available fields.
func (s *Service) determineType(doc solrDoc) ResultType {
	// POI type
	if doc.POIID != "" || doc.POICat != "" || doc.CategoryID != "" {
		return ResultTypePOI
	}

	// Has street ID = street suggestion (main use case from Suggest API)
	if doc.CalleID != "" {
		// If has portal number, it's an address
		if doc.Portal != nil {
			return ResultTypeAddress
		}
		return ResultTypeStreet
	}

	// Has city/locality but no street = city suggestion
	if doc.LocalidadID != "" && doc.CalleID == "" && doc.CalleNombre == "" {
		return ResultTypeCity
	}

	// Default to street for results from Suggest API (most common case)
	if doc.CalleNombre != "" || doc.CalleDescripcion != "" {
		return ResultTypeStreet
	}

	// Default fallback
	return ResultTypeAddress
}

// parseGeocodeResponse parses geocode response into normalized result.
func (s *Service) parseGeocodeResponse(data *solrResponse) (*GeocodeResult, error) {
	// Check for API error status
	if data.ResponseHeader.Status != 0 {
		return nil, fmt.Errorf("Cercalia Suggest Geocode API error: status %d", data.ResponseHeader.Status)
	}

	resp := data.Response

	// Extract coordinate (required - error if missing)
	var coord *cercalia.Coordinate

	switch c := resp.Coord.(type) {
	case string:
		if strings.Contains(c, ",") {
			parts := strings.Split(c, ",")
			if len(parts) == 2 {
				lat, latErr := strconv.ParseFloat(parts[0], 64)
				lng, lngErr := strconv.ParseFloat(parts[1], 64)
				if latErr == nil && lngErr == nil {
					coord = &cercalia.Coordinate{Lat: lat, Lng: lng}
				}
			}
		}
	case map[string]interface{}:
		x, xOK := c["x"]
		y, yOK := c["y"]
		if xOK && yOK {
			var lng, lat float64
			switch xVal := x.(type) {
			case float64:
				lng = xVal
			case string:
				lng, _ = strconv.ParseFloat(xVal, 64)
			}
			switch yVal := y.(type) {
			case float64:
				lat = yVal
			case string:
				lat, _ = strconv.ParseFloat(yVal, 64)
			}
			coord = &cercalia.Coordinate{Lat: lat, Lng: lng}
		}
	}

	if coord == nil {
		return nil, fmt.Errorf("Cercalia Suggest Geocode: No coordinates in response")
	}

	formattedAddress := resp.Desc
	if formattedAddress == "" {
		formattedAddress = resp.Name
	}
	if formattedAddress == "" {
		formattedAddress = "Unknown address"
	}

	result := &GeocodeResult{
		Coord:            *coord,
		FormattedAddress: formattedAddress,
	}

	if resp.Name != "" {
		result.Name = &resp.Name
	}
	if resp.HouseNumber != "" {
		result.HouseNumber = &resp.HouseNumber
	}
	if resp.PostalCode != "" {
		result.PostalCode = &resp.PostalCode
	}

	return result, nil
}

// Helper functions

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func parsePortalValue(val interface{}) *int {
	switch v := val.(type) {
	case float64:
		i := int(v)
		return &i
	case int:
		return &v
	case string:
		if i, err := strconv.Atoi(v); err == nil {
			return &i
		}
	}
	return nil
}
