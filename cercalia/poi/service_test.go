package poi_test

import (
	"context"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/poi"
)

func newTestService() *poi.Service {
	apiKey := os.Getenv("CERCALIA_API_KEY")
	client := cercalia.NewClient(cercalia.Config{
		APIKey: apiKey,
	})
	return poi.NewService(client)
}

var (
	madridCenter    = cercalia.Coordinate{Lat: 40.3691, Lng: -3.589}
	barcelonaCenter = cercalia.Coordinate{Lat: 41.39818, Lng: 2.1490287}
	gironaCenter    = cercalia.Coordinate{Lat: 41.9793, Lng: 2.8214}
)

func TestSearchNearest_GasStations_Madrid(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	results, err := service.SearchNearest(ctx, madridCenter, poi.NearestParams{
		Categories: []string{"C001"}, // Gas stations
		Limit:      2,
		Radius:     10000,
	})
	if err != nil {
		t.Fatalf("SearchNearest failed: %v", err)
	}

	if len(results) == 0 {
		t.Error("Expected at least one result")
	}
	if len(results) > 2 {
		t.Errorf("Expected at most 2 results, got: %d", len(results))
	}

	// Validate first result structure
	p := results[0]
	if p.ID == "" {
		t.Error("ID should be defined")
	}
	if p.Name == "" {
		t.Error("Name should be defined")
	}
	if p.CategoryCode != "C001" {
		t.Errorf("CategoryCode should be 'C001', got: %s", p.CategoryCode)
	}
	if p.Coord.Lat == 0 && p.Coord.Lng == 0 {
		t.Error("Coord should be defined")
	}
	if p.Distance == nil {
		t.Error("Distance should be defined")
	}
	if p.Position == nil || *p.Position != 1 {
		t.Errorf("Position should be 1, got: %v", p.Position)
	}
}

func TestSearchNearest_Schools_Girona(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	results, err := service.SearchNearest(ctx, gironaCenter, poi.NearestParams{
		Categories: []string{"D00ESC"}, // Schools
		Limit:      5,
		Radius:     2000,
	})
	if err != nil {
		t.Fatalf("SearchNearest failed: %v", err)
	}

	if len(results) > 0 {
		p := results[0]
		if p.ID == "" {
			t.Error("ID should be defined")
		}
		if p.Name == "" {
			t.Error("Name should be defined")
		}
		if p.CategoryCode != "D00ESC" {
			t.Errorf("CategoryCode should be 'D00ESC', got: %s", p.CategoryCode)
		}
		if p.Distance == nil {
			t.Error("Distance should be defined")
		}
	}
}

func TestSearchNearest_EmptyResults_Ocean(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Search in the middle of the ocean
	oceanCoord := cercalia.Coordinate{Lat: 30.0, Lng: -30.0}

	results, err := service.SearchNearest(ctx, oceanCoord, poi.NearestParams{
		Categories: []string{"C001"},
		Limit:      10,
		Radius:     1000,
	})
	if err != nil {
		t.Fatalf("SearchNearest failed: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("Expected 0 results in ocean, got: %d", len(results))
	}
}

func TestSearchNearest_MultipleCategories(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	results, err := service.SearchNearest(ctx, madridCenter, poi.NearestParams{
		Categories: []string{"C001", "C009", "C024"}, // Gas stations, Hospitals, ATMs
		Limit:      10,
		Radius:     5000,
	})
	if err != nil {
		t.Fatalf("SearchNearest failed: %v", err)
	}

	if len(results) > 0 {
		// Check all categories are one of the requested ones
		for _, p := range results {
			if p.CategoryCode != "C001" && p.CategoryCode != "C009" && p.CategoryCode != "C024" {
				t.Errorf("CategoryCode should be one of C001/C009/C024, got: %s", p.CategoryCode)
			}
		}
	}
}

func TestSearchNearestWithRouting(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	results, err := service.SearchNearestWithRouting(ctx, madridCenter, poi.NearestWithRoutingParams{
		Categories: []string{"C001"},
		Limit:      2,
		Weight:     poi.RouteWeightTime,
	})
	if err != nil {
		t.Fatalf("SearchNearestWithRouting failed: %v", err)
	}

	if len(results) == 0 {
		t.Error("Expected at least one result")
	}

	p := results[0]
	if p.ID == "" {
		t.Error("ID should be defined")
	}
	if p.CategoryCode != "C001" {
		t.Errorf("CategoryCode should be 'C001', got: %s", p.CategoryCode)
	}

	// Routing-specific fields
	if p.RouteDistance == nil {
		t.Error("RouteDistance should be defined with routing")
	}
	if p.RouteTime == nil {
		t.Error("RouteTime should be defined with routing")
	}
	if p.RouteWeightValue == nil {
		t.Error("RouteWeightValue should be defined with routing")
	}
}

func TestSearchNearestWithRouting_Inverse(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	inverse := 1
	results, err := service.SearchNearestWithRouting(ctx, madridCenter, poi.NearestWithRoutingParams{
		Categories: []string{"C001"},
		Limit:      2,
		Weight:     poi.RouteWeightDistance,
		Inverse:    &inverse, // Routes from POIs to center
	})
	if err != nil {
		t.Fatalf("SearchNearestWithRouting failed: %v", err)
	}

	if len(results) > 0 {
		p := results[0]
		if p.RouteDistance == nil {
			t.Error("RouteDistance should be defined")
		}
		if p.RouteTime == nil {
			t.Error("RouteTime should be defined")
		}
	}
}

func TestSearchNearestWithRouting_Realtime(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	results, err := service.SearchNearestWithRouting(ctx, madridCenter, poi.NearestWithRoutingParams{
		Categories:      []string{"C001"},
		Limit:           2,
		Weight:          poi.RouteWeightTime,
		IncludeRealtime: true,
	})
	if err != nil {
		t.Fatalf("SearchNearestWithRouting failed: %v", err)
	}

	if len(results) > 0 {
		p := results[0]
		if p.RouteTime == nil {
			t.Error("RouteTime should be defined")
		}
		// routeRealtime might be present if traffic data is available
	}
}

func TestSearchInExtent(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	extent := poi.MapExtent{
		UpperLeft:  cercalia.Coordinate{Lat: 42.144102962, Lng: -0.414886914},
		LowerRight: cercalia.Coordinate{Lat: 42.139342832, Lng: -0.407628526},
	}

	results, err := service.SearchInExtent(ctx, extent, poi.InExtentParams{
		Categories: []string{"D00GAS"}, // Gas stations with prices (Spain)
		IncludeMap: false,
	})
	if err != nil {
		t.Fatalf("SearchInExtent failed: %v", err)
	}

	if len(results) > 0 {
		p := results[0]
		if p.ID == "" {
			t.Error("ID should be defined")
		}
		if p.CategoryCode != "D00GAS" {
			t.Errorf("CategoryCode should be 'D00GAS', got: %s", p.CategoryCode)
		}

		// Coordinates should be within the extent
		if p.Coord.Lat < extent.LowerRight.Lat || p.Coord.Lat > extent.UpperLeft.Lat {
			t.Errorf("Lat %f should be within extent", p.Coord.Lat)
		}
		if p.Coord.Lng < extent.UpperLeft.Lng || p.Coord.Lng > extent.LowerRight.Lng {
			t.Errorf("Lng %f should be within extent", p.Coord.Lng)
		}
	}
}

func TestSearchInExtent_WithGridSize(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	extent := poi.MapExtent{
		UpperLeft:  cercalia.Coordinate{Lat: 42.144102962, Lng: -0.414886914},
		LowerRight: cercalia.Coordinate{Lat: 42.139342832, Lng: -0.407628526},
	}

	results, err := service.SearchInExtent(ctx, extent, poi.InExtentParams{
		Categories: []string{"D00GAS"},
		IncludeMap: false,
		GridSize:   100, // Use grid filtering
	})
	if err != nil {
		t.Fatalf("SearchInExtent failed: %v", err)
	}

	// Grid filtering might reduce results
	for _, p := range results {
		if p.CategoryCode != "D00GAS" {
			t.Errorf("CategoryCode should be 'D00GAS', got: %s", p.CategoryCode)
		}
	}
}

func TestSearchInPolygon(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Polygon around Barcelona city center
	wkt := "POLYGON((2.149028778076172 41.39586980544921, 2.149028778076172 41.40586980544921, 2.179028778076172 41.40586980544921, 2.179028778076172 41.39586980544921, 2.149028778076172 41.39586980544921))"

	results, err := service.SearchInPolygon(ctx, poi.InPolygonParams{
		Categories: []string{"C001"},
		WKT:        wkt,
	})
	if err != nil {
		t.Fatalf("SearchInPolygon failed: %v", err)
	}

	if len(results) > 0 {
		p := results[0]
		if p.ID == "" {
			t.Error("ID should be defined")
		}
		if p.CategoryCode != "C001" {
			t.Errorf("CategoryCode should be 'C001', got: %s", p.CategoryCode)
		}

		// Coordinates should be roughly within the polygon bounds
		if p.Coord.Lat < 41.39 || p.Coord.Lat > 41.41 {
			t.Errorf("Lat %f should be within polygon", p.Coord.Lat)
		}
		if p.Coord.Lng < 2.14 || p.Coord.Lng > 2.18 {
			t.Errorf("Lng %f should be within polygon", p.Coord.Lng)
		}
	}
}

func TestGetWeatherForecast(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	forecast, err := service.GetWeatherForecast(ctx, barcelonaCenter)
	if err != nil {
		t.Fatalf("GetWeatherForecast failed: %v", err)
	}

	if forecast == nil {
		t.Skip("No weather forecast data available")
	}

	if forecast.LocationName == "" {
		t.Error("LocationName should be defined")
	}
	if forecast.Coord.Lat == 0 && forecast.Coord.Lng == 0 {
		t.Error("Coord should be defined")
	}
	if len(forecast.Forecasts) == 0 {
		t.Error("Forecasts should not be empty")
	}

	// Check first day forecast
	dayForecast := forecast.Forecasts[0]
	if dayForecast.Date == "" {
		t.Error("Date should be defined")
	}

	// Date format should be YYYY-MM-DD
	dateRegex := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	if !dateRegex.MatchString(dayForecast.Date) {
		t.Errorf("Date should be YYYY-MM-DD format, got: %s", dayForecast.Date)
	}

	// Temperature should be defined
	if dayForecast.TemperatureMax == nil {
		t.Error("TemperatureMax should be defined")
	}
	if dayForecast.TemperatureMin == nil {
		t.Error("TemperatureMin should be defined")
	}

	// Last update should be present
	if forecast.LastUpdate != nil {
		if !dateRegex.MatchString((*forecast.LastUpdate)[:10]) {
			t.Errorf("LastUpdate should start with date, got: %s", *forecast.LastUpdate)
		}
	}
}

func TestSearchNearest_InvalidCoordinates(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	invalidCoord := cercalia.Coordinate{Lat: 999, Lng: 999}

	results, err := service.SearchNearest(ctx, invalidCoord, poi.NearestParams{
		Categories: []string{"C001"},
		Limit:      5,
	})
	if err != nil {
		// API error is acceptable for invalid input
		return
	}

	// Should return empty array or handle gracefully
	if results == nil {
		t.Error("Results should not be nil")
	}
}

func TestSearchNearest_VerySmallRadius(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	results, err := service.SearchNearest(ctx, madridCenter, poi.NearestParams{
		Categories: []string{"C001"},
		Limit:      5,
		Radius:     1, // 1 meter radius
	})
	if err != nil {
		t.Fatalf("SearchNearest failed: %v", err)
	}

	// Likely to be empty but should not throw
	if results == nil {
		t.Error("Results should not be nil")
	}
}

func TestDataIntegrity_CoordinatePrecision(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	results, err := service.SearchNearest(ctx, madridCenter, poi.NearestParams{
		Categories: []string{"C001"},
		Limit:      1,
		Radius:     10000,
	})
	if err != nil {
		t.Fatalf("SearchNearest failed: %v", err)
	}

	if len(results) > 0 {
		p := results[0]

		// Coordinates should be numbers with reasonable values
		if p.Coord.Lat < -90 || p.Coord.Lat > 90 {
			t.Errorf("Lat %f should be valid", p.Coord.Lat)
		}
		if p.Coord.Lng < -180 || p.Coord.Lng > 180 {
			t.Errorf("Lng %f should be valid", p.Coord.Lng)
		}
	}
}

func TestDataIntegrity_AdministrativeLevels(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	results, err := service.SearchNearest(ctx, madridCenter, poi.NearestParams{
		Categories: []string{"C001"},
		Limit:      1,
		Radius:     10000,
	})
	if err != nil {
		t.Fatalf("SearchNearest failed: %v", err)
	}

	if len(results) > 0 && results[0].Ge != nil {
		ge := results[0].Ge

		// Golden Rule 2: If administrative level is present, its ID should also be present
		if ge.Locality != nil && ge.LocalityCode == nil {
			t.Error("If Locality is present, LocalityCode should also be present")
		}
		if ge.Municipality != nil && ge.MunicipalityCode == nil {
			t.Error("If Municipality is present, MunicipalityCode should also be present")
		}
		if ge.Subregion != nil && ge.SubregionCode == nil {
			t.Error("If Subregion is present, SubregionCode should also be present")
		}
		if ge.Region != nil && ge.RegionCode == nil {
			t.Error("If Region is present, RegionCode should also be present")
		}
		if ge.Country != nil && ge.CountryCode == nil {
			t.Error("If Country is present, CountryCode should also be present")
		}
	}
}

func TestDataIntegrity_GeometryType(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	results, err := service.SearchNearest(ctx, madridCenter, poi.NearestParams{
		Categories: []string{"C001"},
		Limit:      1,
		Radius:     10000,
	})
	if err != nil {
		t.Fatalf("SearchNearest failed: %v", err)
	}

	if len(results) > 0 {
		p := results[0]

		// Golden Rule 4: Geometry should be present
		if p.Geometry == nil {
			t.Error("Geometry should be defined")
		}
	}
}
