package geocoding

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// Service handles communication with the geocoding related methods of the Cercalia API.
type Service struct {
	client *cercalia.Client
}

// NewService creates a new geocoding service.
func NewService(client *cercalia.Client) *Service {
	return &Service{client: client}
}

// Geocode performs a geocoding request to find addresses matching the given parameters.
// It returns a list of candidates, which may be empty if no results are found.
func (s *Service) Geocode(ctx context.Context, params Params) ([]Candidate, error) {
	q := url.Values{}
	q.Set("cmd", "cand")
	q.Set("detcand", "1")
	q.Set("priorityfilter", "1")
	q.Set("mode", "0") // mode 0 for structured search
	q.Set("cleanadr", "1")

	// Default country code to Spain if not specified
	countryCode := params.CountryCode
	if countryCode == "" {
		countryCode = "ESP"
	}
	q.Set("ctryc", strings.ToUpper(countryCode))

	if params.Locality != "" {
		q.Set("ctn", params.Locality)
	}
	if params.Municipality != "" {
		q.Set("munn", params.Municipality)
	}
	if params.Street != "" {
		q.Set("adr", params.Street)
	}
	if params.PostalCode != "" {
		q.Set("pcode", params.PostalCode)
	}
	if params.Region != "" {
		q.Set("regn", params.Region)
	}
	if params.SubRegion != "" {
		q.Set("subregn", params.SubRegion)
	}
	if params.Country != "" {
		q.Set("ctryn", params.Country)
	}
	if params.Limit > 0 {
		q.Set("num", strconv.Itoa(params.Limit))
	}
	if params.FullSearch {
		q.Set("fullsearch", "3")
	}

	var response cercaliaGeocodingResponse
	err := cercalia.Request(ctx, s.client, q, &response)
	if err != nil {
		// Handle "No candidates found" gracefully - return empty slice
		if cerr, ok := err.(*cercalia.CercaliaError); ok && cerr.IsNotFoundError() {
			return []Candidate{}, nil
		}
		return nil, fmt.Errorf("geocoding request failed: %w", err)
	}

	if response.Candidates == nil || len(response.Candidates.Candidate) == 0 {
		return []Candidate{}, nil
	}

	// Filter and map candidates
	candidates := make([]Candidate, 0, len(response.Candidates.Candidate))
	for _, cand := range response.Candidates.Candidate {
		ge := cand.Ge
		if ge == nil || ge.Coord == nil {
			continue
		}

		// Filter out country-only results when searching for more specific locations
		geType := ge.Type
		geID := ge.ID
		geName := cercalia.GetEntityValue(ge.Name)

		isCountry := geType == "ctry" || geType == "country" ||
			len(geID) == 3 ||
			strings.EqualFold(geName, "españa") || strings.EqualFold(geName, "spain")

		if isCountry && (params.Locality != "" || params.Street != "" || params.PostalCode != "") {
			// Allow if locality matches or is very short (likely a code)
			if params.Locality != "" && geName != "" &&
				(strings.EqualFold(params.Locality, geName) || len(params.Locality) <= 3) {
				// Keep this result
			} else {
				continue
			}
		}

		candidate := mapCandidate(cand)
		candidates = append(candidates, candidate)
	}

	return candidates, nil
}

// GeocodeRoad performs a geocoding request for a road milestone (PK/kilometer marker).
func (s *Service) GeocodeRoad(ctx context.Context, roadName string, km float64, params Params) ([]Candidate, error) {
	q := url.Values{}
	q.Set("cmd", "cand")
	q.Set("detcand", "1")
	q.Set("rdn", roadName)
	q.Set("km", strconv.FormatFloat(km, 'f', -1, 64))

	countryCode := params.CountryCode
	if countryCode == "" {
		countryCode = "ESP"
	}
	q.Set("ctryc", strings.ToUpper(countryCode))

	if params.SubRegion != "" {
		q.Set("subregn", params.SubRegion)
	}
	if params.Municipality != "" {
		q.Set("munn", params.Municipality)
	}
	if params.PostalCode != "" {
		q.Set("pcode", params.PostalCode)
	}

	var response cercaliaGeocodingResponse
	err := cercalia.Request(ctx, s.client, q, &response)
	if err != nil {
		if cerr, ok := err.(*cercalia.CercaliaError); ok && cerr.IsNotFoundError() {
			return []Candidate{}, nil
		}
		return nil, fmt.Errorf("geocode road request failed: %w", err)
	}

	if response.Candidates == nil || len(response.Candidates.Candidate) == 0 {
		return []Candidate{}, nil
	}

	candidates := make([]Candidate, 0, len(response.Candidates.Candidate))
	for _, cand := range response.Candidates.Candidate {
		ge := cand.Ge
		if ge == nil || ge.Coord == nil {
			continue
		}

		candidate := mapCandidate(cand)
		// Override type to milestone for road geocoding
		candidate.Type = CandidateTypeMilestone
		// Use road name + KM as fallback name if needed
		if candidate.Name == "" {
			candidate.Name = fmt.Sprintf("%s KM %g", roadName, km)
		}
		if candidate.ID == "" {
			candidate.ID = roadName
		}
		candidates = append(candidates, candidate)
	}

	return candidates, nil
}

// GeocodeCitiesByPostalCode searches for cities associated with a postal code.
func (s *Service) GeocodeCitiesByPostalCode(ctx context.Context, postalCode string, countryCode string) ([]PostalCodeCity, error) {
	q := url.Values{}
	q.Set("cmd", "prox")
	q.Set("rqge", "ctpcode")
	q.Set("pcode", postalCode)

	if countryCode == "" {
		countryCode = "ESP"
	}
	q.Set("ctryc", strings.ToUpper(countryCode))

	var response cercaliaProximityResponse
	err := cercalia.Request(ctx, s.client, q, &response)
	if err != nil {
		if cerr, ok := err.(*cercalia.CercaliaError); ok && cerr.IsNotFoundError() {
			return []PostalCodeCity{}, nil
		}
		return nil, fmt.Errorf("geocode cities by postal code failed: %w", err)
	}

	if response.Proximity == nil || response.Proximity.GeList == nil || len(response.Proximity.GeList.Ge) == 0 {
		return []PostalCodeCity{}, nil
	}

	cities := make([]PostalCodeCity, 0, len(response.Proximity.GeList.Ge))
	for _, ge := range response.Proximity.GeList.Ge {
		if ge.Coord == nil {
			continue
		}

		city := PostalCodeCity{
			ID:               ge.ID,
			Name:             ge.Name,
			Municipality:     cercalia.StringPtr(cercalia.GetEntityValue(ge.Municipality)),
			MunicipalityCode: cercalia.StringPtr(cercalia.GetEntityID(ge.Municipality)),
			SubRegion:        cercalia.StringPtr(cercalia.GetEntityValue(ge.SubRegion)),
			SubRegionCode:    cercalia.StringPtr(cercalia.GetEntityID(ge.SubRegion)),
			Region:           cercalia.StringPtr(cercalia.GetEntityValue(ge.Region)),
			RegionCode:       cercalia.StringPtr(cercalia.GetEntityID(ge.Region)),
			Country:          cercalia.StringPtr(cercalia.GetEntityValue(ge.Country)),
			CountryCode:      cercalia.StringPtr(cercalia.GetEntityID(ge.Country)),
			Coord:            cercalia.ParseCoord(ge.Coord),
		}

		// Set ID fallback
		if city.ID == "" {
			city.ID = "unknown"
		}
		if city.Name == "" {
			city.Name = "Unknown"
		}

		cities = append(cities, city)
	}

	return cities, nil
}

// mapCandidate converts a Cercalia candidate to our Candidate type.
func mapCandidate(cand cercaliaCandidate) Candidate {
	ge := cand.Ge

	// Extract postal code - check value first, then @id attribute
	var postalCode *string
	if ge.PostalCode != nil {
		pc := cercalia.GetEntityValue(ge.PostalCode)
		if pc == "" {
			pc = cercalia.GetEntityID(ge.PostalCode)
		}
		if pc != "" {
			postalCode = &pc
		}
	}
	// Fallback: check if description is a 5-digit postal code
	if postalCode == nil && cand.Desc != "" {
		matched, _ := regexp.MatchString(`^\d{5}$`, cand.Desc)
		if matched {
			postalCode = &cand.Desc
		}
	}

	// Determine name with fallbacks
	name := cercalia.GetEntityValue(ge.Name)
	if name == "" {
		name = cand.Name
	}
	if name == "" {
		name = cand.Desc
	}
	if name == "" {
		name = "Unknown"
	}

	// Determine ID with fallback
	id := ge.ID
	if id == "" {
		id = cercalia.GetEntityID(ge.Country)
	}
	if id == "" {
		id = "unknown"
	}

	// Map the level
	var level *Level
	if ge.Type != "" {
		l := Level(ge.Type)
		level = &l
	}

	return Candidate{
		ID:               id,
		Name:             name,
		Label:            cercalia.StringPtr(cand.Desc),
		Locality:         cercalia.StringPtr(cercalia.GetEntityValue(ge.City)),
		LocalityCode:     cercalia.StringPtr(cercalia.GetEntityID(ge.City)),
		Municipality:     cercalia.StringPtr(cercalia.GetEntityValue(ge.Municipality)),
		MunicipalityCode: cercalia.StringPtr(cercalia.GetEntityID(ge.Municipality)),
		District:         cercalia.StringPtr(cercalia.GetEntityValue(ge.District)),
		DistrictCode:     cercalia.StringPtr(cercalia.GetEntityID(ge.District)),
		SubRegion:        cercalia.StringPtr(cercalia.GetEntityValue(ge.SubRegion)),
		SubRegionCode:    cercalia.StringPtr(cercalia.GetEntityID(ge.SubRegion)),
		Region:           cercalia.StringPtr(cercalia.GetEntityValue(ge.Region)),
		RegionCode:       cercalia.StringPtr(cercalia.GetEntityID(ge.Region)),
		Country:          cercalia.StringPtr(cercalia.GetEntityValue(ge.Country)),
		CountryCode:      cercalia.StringPtr(cercalia.GetEntityID(ge.Country)),
		PostalCode:       postalCode,
		HouseNumber:      cercalia.StringPtr(cercalia.GetEntityValue(ge.HouseNumber)),
		Coord:            cercalia.ParseCoord(ge.Coord),
		Type:             mapCandidateType(ge.Type),
		Level:            level,
	}
}

// mapCandidateType converts a Cercalia type string to a CandidateType.
func mapCandidateType(t string) CandidateType {
	switch strings.ToLower(t) {
	case "poi":
		return CandidateTypePOI
	case "ct":
		return CandidateTypeLocality
	case "municipality":
		return CandidateTypeMunicipality
	case "pcode", "postal_code":
		return CandidateTypePostalCode
	case "rd", "road":
		return CandidateTypeRoad
	case "st":
		return CandidateTypeStreet
	case "pk", "milestone":
		return CandidateTypeMilestone
	case "adr":
		return CandidateTypeAddress
	default:
		return CandidateTypeAddress
	}
}
