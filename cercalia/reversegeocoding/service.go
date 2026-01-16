package reversegeocoding

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/geocoding"
)

// Service handles communication with the reverse geocoding methods of the Cercalia API.
type Service struct {
	client *cercalia.Client
}

// NewService creates a new reverse geocoding service.
func NewService(client *cercalia.Client) *Service {
	return &Service{client: client}
}

// ReverseGeocode performs a reverse geocoding request for a single coordinate.
func (s *Service) ReverseGeocode(ctx context.Context, coord cercalia.Coordinate, params Params) (*Result, error) {
	results, err := s.ReverseGeocodeBatch(ctx, []cercalia.Coordinate{coord}, params)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}

// ReverseGeocodeBatch performs reverse geocoding for multiple coordinates (max 100).
func (s *Service) ReverseGeocodeBatch(ctx context.Context, coords []cercalia.Coordinate, params Params) ([]Result, error) {
	if len(coords) == 0 {
		return []Result{}, nil
	}
	if len(coords) > 100 {
		return nil, fmt.Errorf("maximum 100 coordinates allowed per request")
	}

	q := url.Values{}
	q.Set("cmd", "prox")
	q.Set("mocs", "gdd")

	if len(coords) == 1 {
		q.Set("mo", fmt.Sprintf("%f,%f", coords[0].Lat, coords[0].Lng))
	} else {
		molist := make([]string, len(coords))
		for i, c := range coords {
			molist[i] = fmt.Sprintf("[%f,%f]", c.Lat, c.Lng)
		}
		q.Set("molist", strings.Join(molist, ","))
	}

	if params.Level != "" {
		q.Set("rqge", string(params.Level))
	} else if params.Category == "" {
		q.Set("rqge", "adr")
	}

	if params.Category != "" {
		q.Set("rqpoicats", string(params.Category))
	}

	if params.DateTime != "" {
		q.Set("datetime", params.DateTime)
	}

	var response cercaliaProximityResponse
	err := cercalia.Request(ctx, s.client, q, &response)
	if err != nil {
		if cerr, ok := err.(*cercalia.CercaliaError); ok && cerr.IsNotFoundError() {
			return []Result{}, nil
		}
		return nil, fmt.Errorf("reverse geocoding request failed: %w", err)
	}

	if response.Proximity == nil {
		return []Result{}, nil
	}

	prox := response.Proximity
	proxType := prox.Type

	// POI response
	if proxType == "poi" && prox.PoiList != nil && len(prox.PoiList.Poi) > 0 {
		results := make([]Result, 0, len(prox.PoiList.Poi))
		for _, poi := range prox.PoiList.Poi {
			result, err := mapPoiToResult(poi)
			if err != nil {
				continue
			}
			results = append(results, *result)
		}
		return results, nil
	}

	// Timezone, municipality, city, region responses
	if (proxType == "timezone" || proxType == "mun" || proxType == "ct" || proxType == "subreg" || proxType == "reg" || proxType == "ctry") && prox.GeList != nil && len(prox.GeList.Ge) > 0 {
		results := make([]Result, 0, len(prox.GeList.Ge))
		for _, ge := range prox.GeList.Ge {
			result, err := mapGeToResult(ge, proxType)
			if err != nil {
				continue
			}
			results = append(results, *result)
		}
		return results, nil
	}

	// Address responses with molist
	if prox.MoList != nil && len(prox.MoList.Mo) > 0 {
		results := make([]Result, 0, len(prox.MoList.Mo))
		for _, mo := range prox.MoList.Mo {
			if mo.Ge == nil {
				continue
			}
			result, err := mapGeToResult(*mo.Ge, proxType)
			if err != nil {
				continue
			}
			results = append(results, *result)
		}
		return results, nil
	}

	// Generic gelist response
	if prox.GeList != nil && len(prox.GeList.Ge) > 0 {
		results := make([]Result, 0, len(prox.GeList.Ge))
		for _, ge := range prox.GeList.Ge {
			result, err := mapGeToResult(ge, proxType)
			if err != nil {
				continue
			}
			results = append(results, *result)
		}
		return results, nil
	}

	return []Result{}, nil
}

// GetIntersectingRegions returns regions/municipalities intersecting a WKT polygon.
func (s *Service) GetIntersectingRegions(ctx context.Context, wkt string, level Level) ([]Result, error) {
	q := url.Values{}
	q.Set("cmd", "prox")
	q.Set("cs", "4326")
	q.Set("wkt", wkt)
	q.Set("rqge", string(level))

	var response cercaliaProximityResponse
	err := cercalia.Request(ctx, s.client, q, &response)
	if err != nil {
		if cerr, ok := err.(*cercalia.CercaliaError); ok && cerr.IsNotFoundError() {
			return []Result{}, nil
		}
		return nil, fmt.Errorf("intersecting regions request failed: %w", err)
	}

	if response.Proximity == nil || response.Proximity.GeList == nil || len(response.Proximity.GeList.Ge) == 0 {
		return []Result{}, nil
	}

	results := make([]Result, 0, len(response.Proximity.GeList.Ge))
	for _, ge := range response.Proximity.GeList.Ge {
		result, err := mapGeToResult(ge, string(level))
		if err != nil {
			continue
		}
		results = append(results, *result)
	}
	return results, nil
}

// GetTimezone returns timezone information for a coordinate.
func (s *Service) GetTimezone(ctx context.Context, coord cercalia.Coordinate, dateTime string) (*TimezoneResult, error) {
	q := url.Values{}
	q.Set("cmd", "prox")
	q.Set("mocs", "gdd")
	q.Set("mo", fmt.Sprintf("%f,%f", coord.Lat, coord.Lng))
	q.Set("rqge", "timezone")

	if dateTime != "" {
		q.Set("datetime", dateTime)
	}

	var response cercaliaProximityResponse
	err := cercalia.Request(ctx, s.client, q, &response)
	if err != nil {
		if cerr, ok := err.(*cercalia.CercaliaError); ok && cerr.IsNotFoundError() {
			return nil, nil
		}
		return nil, fmt.Errorf("timezone request failed: %w", err)
	}

	if response.Proximity == nil || response.Proximity.GeList == nil || len(response.Proximity.GeList.Ge) == 0 {
		return nil, nil
	}

	ge := response.Proximity.GeList.Ge[0]

	utcOffset, _ := strconv.Atoi(ge.UTCTimeOffset)
	dst, _ := strconv.Atoi(ge.DaylightSavingTime)

	return &TimezoneResult{
		TimezoneInfo: TimezoneInfo{
			ID:                 ge.ID,
			Name:               ge.Name,
			LocalDateTime:      ge.LocalDateTime,
			UTCDateTime:        ge.UTCDateTime,
			UTCOffset:          utcOffset,
			DaylightSavingTime: dst,
		},
		Coord: coord,
	}, nil
}

// mapGeToResult converts a cercaliaGe to a Result.
func mapGeToResult(ge cercaliaGe, levelType string) (*Result, error) {
	// GOLDEN RULE: Strict coordinates - validate existence
	if ge.Coord == nil {
		return nil, fmt.Errorf("invalid geographic element: missing coordinates")
	}

	coord := cercalia.ParseCoord(ge.Coord)

	// Determine name
	name := ge.Name
	if name == "" {
		name = cercalia.GetEntityValue(ge.NameEntity)
	}
	if name == "" {
		name = "Unknown"
	}

	// Determine ID
	id := ge.ID
	if id == "" {
		id = "unknown"
	}

	// Build candidate
	candidate := geocoding.Candidate{
		ID:               id,
		Name:             name,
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
		HouseNumber:      cercalia.StringPtr(cercalia.GetEntityValue(ge.HouseNumber)),
		Coord:            coord,
		Type:             mapCandidateType(ge.FRC, levelType),
	}

	// City -> Locality
	if ge.City != nil {
		candidate.Locality = cercalia.StringPtr(cercalia.GetEntityValue(ge.City))
		candidate.LocalityCode = cercalia.StringPtr(cercalia.GetEntityID(ge.City))
	}

	// Street
	if ge.Street != nil {
		candidate.Street = cercalia.StringPtr(cercalia.GetEntityValue(ge.Street))
		candidate.StreetCode = cercalia.StringPtr(cercalia.GetEntityID(ge.Street))
	}

	// Postal code
	if ge.PostalCode != nil {
		pc := cercalia.GetEntityValue(ge.PostalCode)
		if pc == "" {
			pc = cercalia.GetEntityID(ge.PostalCode)
		}
		candidate.PostalCode = cercalia.StringPtr(pc)
	}

	// Level
	level := mapLevel(ge.Type, levelType)
	if level != nil {
		candidate.Level = level
	}

	result := &Result{Ge: candidate}

	// Distance
	if ge.Dist != "" {
		dist, _ := strconv.ParseFloat(ge.Dist, 64)
		if dist > 0 {
			result.Distance = &dist
		}
	}

	// Speed
	if ge.Kmh != "" {
		speed, _ := strconv.ParseFloat(ge.Kmh, 64)
		if speed > 0 {
			result.MaxSpeed = &speed
		}
	}

	// Milestone
	if ge.Km != nil {
		km := cercalia.GetEntityValue(ge.Km)
		if km != "" {
			result.Km = &km
		}
	}

	// Direction
	if ge.Direction != nil {
		dir := cercalia.GetEntityValue(ge.Direction)
		if dir != "" {
			result.Direction = &dir
		}
	}

	// Timezone specific
	if levelType == "timezone" {
		utcOffset, _ := strconv.Atoi(ge.UTCTimeOffset)
		dst, _ := strconv.Atoi(ge.DaylightSavingTime)
		result.Timezone = &TimezoneInfo{
			ID:                 ge.ID,
			Name:               ge.Name,
			LocalDateTime:      ge.LocalDateTime,
			UTCDateTime:        ge.UTCDateTime,
			UTCOffset:          utcOffset,
			DaylightSavingTime: dst,
		}
	}

	return result, nil
}

// mapPoiToResult converts a cercaliaPoi to a Result.
func mapPoiToResult(poi cercaliaPoi) (*Result, error) {
	// GOLDEN RULE: Strict coordinates
	if poi.Coord == nil {
		return nil, fmt.Errorf("invalid POI: missing coordinates")
	}

	coord := cercalia.ParseCoord(poi.Coord)

	candidate := geocoding.Candidate{
		ID:    poi.ID,
		Name:  cercalia.GetEntityValue(poi.Name),
		Coord: coord,
		Type:  geocoding.CandidateTypePOI,
	}

	// Map nested ge fields
	if poi.Ge != nil {
		ge := poi.Ge
		candidate.Municipality = cercalia.StringPtr(cercalia.GetEntityValue(ge.Municipality))
		candidate.MunicipalityCode = cercalia.StringPtr(cercalia.GetEntityID(ge.Municipality))
		candidate.SubRegion = cercalia.StringPtr(cercalia.GetEntityValue(ge.SubRegion))
		candidate.SubRegionCode = cercalia.StringPtr(cercalia.GetEntityID(ge.SubRegion))
		candidate.Region = cercalia.StringPtr(cercalia.GetEntityValue(ge.Region))
		candidate.RegionCode = cercalia.StringPtr(cercalia.GetEntityID(ge.Region))
		candidate.Country = cercalia.StringPtr(cercalia.GetEntityValue(ge.Country))
		candidate.CountryCode = cercalia.StringPtr(cercalia.GetEntityID(ge.Country))

		if ge.City != nil {
			candidate.Locality = cercalia.StringPtr(cercalia.GetEntityValue(ge.City))
			candidate.LocalityCode = cercalia.StringPtr(cercalia.GetEntityID(ge.City))
		}
	}

	result := &Result{Ge: candidate}

	// Handle special categories
	if poi.CategoryID == "D00SECCEN" {
		censusID := cercalia.GetEntityValue(poi.Info)
		if censusID == "" {
			censusID = cercalia.GetEntityValue(poi.Name)
		}
		result.CensusID = &censusID
	} else if poi.CategoryID == "D00SIGPAC" {
		info := cercalia.GetEntityValue(poi.Info)
		parts := strings.Split(info, "|")
		if len(parts) >= 3 {
			extHa, _ := strconv.ParseFloat(parts[2], 64)
			sigpac := &SIGPACInfo{
				ID:               cercalia.GetEntityValue(poi.Name),
				MunicipalityCode: parts[0],
				Usage:            parts[1],
				ExtensionHa:      extHa,
			}
			if len(parts) > 3 && parts[3] != "" {
				sigpac.VulnerableType = &parts[3]
			}
			if len(parts) > 4 && parts[4] != "" {
				sigpac.VulnerableCode = &parts[4]
			}
			result.SIGPAC = sigpac
		}
	}

	return result, nil
}

func mapCandidateType(frc, levelType string) geocoding.CandidateType {
	if frc != "" {
		t := strings.ToLower(frc)
		switch t {
		case "ap", "av", "na1", "a2", "pl", "ep", "cl", "pt":
			return geocoding.CandidateTypeRoad
		}
	}

	t := strings.ToLower(levelType)
	switch t {
	case "poi", "timezone":
		return geocoding.CandidateTypePOI
	case "ct", "municipality", "mun":
		return geocoding.CandidateTypeMunicipality
	}
	return geocoding.CandidateTypeAddress
}

func mapLevel(geType, levelType string) *geocoding.Level {
	t := geType
	if t == "" {
		t = levelType
	}
	if t == "" {
		return nil
	}

	switch strings.ToLower(t) {
	case "adr", "cadr":
		l := geocoding.LevelAddress
		return &l
	case "st":
		l := geocoding.LevelStreet
		return &l
	case "ct":
		l := geocoding.LevelCity
		return &l
	case "pcode":
		l := geocoding.LevelPostalCode
		return &l
	case "mun":
		l := geocoding.LevelMunicipality
		return &l
	case "subreg":
		l := geocoding.LevelSubRegion
		return &l
	case "reg":
		l := geocoding.LevelRegion
		return &l
	case "ctry":
		l := geocoding.LevelCountry
		return &l
	case "rd":
		l := geocoding.LevelRoad
		return &l
	case "pk":
		l := geocoding.LevelMilestone
		return &l
	case "poi", "timezone":
		l := geocoding.LevelPOI
		return &l
	}
	return nil
}
