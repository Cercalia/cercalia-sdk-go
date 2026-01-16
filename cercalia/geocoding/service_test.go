package geocoding_test

import (
	"context"
	"math"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/geocoding"
)

func newTestService() *geocoding.Service {
	apiKey := os.Getenv("CERCALIA_API_KEY")
	client := cercalia.NewClient(cercalia.Config{
		APIKey:  apiKey,
		Timeout: 30 * time.Second,
	})
	return geocoding.NewService(client)
}

func assertApproxEqual(t *testing.T, got, want, tolerance float64, name string) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Errorf("%s: got %v, want approx %v (tolerance %v)", name, got, want, tolerance)
	}
}

func TestGeocode_RealAddress(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	results, err := service.Geocode(ctx, geocoding.Params{
		Street:      "provença 589",
		Locality:    "barcelona",
		CountryCode: "ESP",
	})

	if err != nil {
		t.Fatalf("Geocode failed: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	best := results[0]

	// Check municipality
	if best.Municipality == nil || !regexp.MustCompile(`(?i)Barcelona`).MatchString(*best.Municipality) {
		t.Errorf("Municipality should contain Barcelona, got %v", best.Municipality)
	}

	// Check locality
	if best.Locality == nil || !regexp.MustCompile(`(?i)Barcelona`).MatchString(*best.Locality) {
		t.Errorf("Locality should contain Barcelona, got %v", best.Locality)
	}

	// Check codes are defined
	if best.LocalityCode == nil {
		t.Error("LocalityCode should be defined")
	}
	if best.MunicipalityCode == nil {
		t.Error("MunicipalityCode should be defined")
	}
	if best.CountryCode == nil || *best.CountryCode != "ESP" {
		t.Errorf("CountryCode should be ESP, got %v", best.CountryCode)
	}
	if best.Label == nil {
		t.Error("Label should be defined")
	}

	// Check coordinates
	assertApproxEqual(t, best.Coord.Lat, 41.41, 0.1, "Latitude")
	assertApproxEqual(t, best.Coord.Lng, 2.18, 0.1, "Longitude")
}

func TestGeocode_CityOnly(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	results, err := service.Geocode(ctx, geocoding.Params{
		Locality:    "Girona",
		CountryCode: "ESP",
	})

	if err != nil {
		t.Fatalf("Geocode failed: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	best := results[0]
	if best.Municipality == nil || !regexp.MustCompile(`(?i)Girona`).MatchString(*best.Municipality) {
		t.Errorf("Municipality should contain Girona, got %v", best.Municipality)
	}
	if best.Level == nil {
		t.Error("Level should be defined")
	}
}

func TestGeocode_PostalCode(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	results, err := service.Geocode(ctx, geocoding.Params{
		PostalCode:  "08025",
		CountryCode: "ESP",
	})

	if err != nil {
		t.Fatalf("Geocode failed: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	if results[0].PostalCode == nil || *results[0].PostalCode != "08025" {
		t.Errorf("PostalCode should be 08025, got %v", results[0].PostalCode)
	}
}

func TestGeocode_Madrid(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	results, err := service.Geocode(ctx, geocoding.Params{
		Locality: "Madrid",
	})

	if err != nil {
		t.Fatalf("Geocode failed: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	// Find Madrid in Comunidad de Madrid
	var madridCity *geocoding.Candidate
	for i := range results {
		if results[i].Region != nil && regexp.MustCompile(`(?i)Comunidad de Madrid`).MatchString(*results[i].Region) {
			madridCity = &results[i]
			break
		}
	}

	if madridCity == nil {
		t.Error("Expected to find Madrid in Comunidad de Madrid")
	} else if madridCity.Municipality == nil || !regexp.MustCompile(`(?i)Madrid`).MatchString(*madridCity.Municipality) {
		t.Errorf("Municipality should be Madrid, got %v", madridCity.Municipality)
	}
}

func TestGeocodeRoad_Milestone(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	results, err := service.GeocodeRoad(ctx, "M-45", 12, geocoding.Params{
		CountryCode: "ESP",
	})

	if err != nil {
		t.Fatalf("GeocodeRoad failed: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	best := results[0]

	if best.Type != geocoding.CandidateTypeMilestone {
		t.Errorf("Type should be milestone, got %v", best.Type)
	}
	if best.SubRegionCode == nil {
		t.Error("SubRegionCode should be defined")
	}
	if best.RegionCode == nil {
		t.Error("RegionCode should be defined")
	}
	if best.Level == nil || !regexp.MustCompile(`pk|rd`).MatchString(string(*best.Level)) {
		t.Errorf("Level should be pk or rd, got %v", best.Level)
	}

	// Coordinates for M-45 KM 12 should be around 40.33, -3.66
	assertApproxEqual(t, best.Coord.Lat, 40.33, 0.1, "Latitude")
	assertApproxEqual(t, best.Coord.Lng, -3.66, 0.1, "Longitude")
}

func TestGeocode_NonExistentAddress(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	results, err := service.Geocode(ctx, geocoding.Params{
		Locality: "ESTOESUNADIRECCIONINEXISTENTE 123456789",
	})

	if err != nil {
		t.Fatalf("Geocode should not return error for non-existent address: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("Expected empty results, got %d results", len(results))
	}
}

func TestGeocode_WithRegionAndSubRegion(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	results, err := service.Geocode(ctx, geocoding.Params{
		Locality:    "Sabadell",
		Region:      "Cataluña",
		SubRegion:   "Barcelona",
		CountryCode: "ESP",
	})

	if err != nil {
		t.Fatalf("Geocode failed: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	best := results[0]
	if best.Municipality == nil || *best.Municipality != "Sabadell" {
		t.Errorf("Municipality should be Sabadell, got %v", best.Municipality)
	}
	// API might return "Catalunya" or "Cataluña"
	if best.Region == nil || !regexp.MustCompile(`Catalu[ñn]ya`).MatchString(*best.Region) {
		t.Errorf("Region should be Cataluña or Catalunya, got %v", best.Region)
	}
}

func TestGeocode_DiagonalBarcelona(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	results, err := service.Geocode(ctx, geocoding.Params{
		Street:      "diagonal 22",
		Locality:    "barcelona",
		CountryCode: "esp",
	})

	if err != nil {
		t.Fatalf("Geocode failed: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	best := results[0]
	if !regexp.MustCompile(`(?i)Diagonal`).MatchString(best.Name) {
		t.Errorf("Name should contain Diagonal, got %v", best.Name)
	}
	if best.Locality == nil || *best.Locality != "Barcelona" {
		t.Errorf("Locality should be Barcelona, got %v", best.Locality)
	}
}

func TestGeocodeRoad_M45KM12WithSubRegion(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	results, err := service.GeocodeRoad(ctx, "M-45", 12, geocoding.Params{
		SubRegion:   "Madrid",
		CountryCode: "ESP",
	})

	if err != nil {
		t.Fatalf("GeocodeRoad failed: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	best := results[0]
	if best.Type != geocoding.CandidateTypeMilestone {
		t.Errorf("Type should be milestone, got %v", best.Type)
	}
	if !regexp.MustCompile(`M-45`).MatchString(best.Name) {
		t.Errorf("Name should contain M-45, got %v", best.Name)
	}
	assertApproxEqual(t, best.Coord.Lat, 40.33, 0.1, "Latitude")
	assertApproxEqual(t, best.Coord.Lng, -3.66, 0.1, "Longitude")
}

func TestGeocodeRoad_A231Ambiguous(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	results, err := service.GeocodeRoad(ctx, "A-231", 13, geocoding.Params{
		CountryCode: "ESP",
	})

	if err != nil {
		t.Fatalf("GeocodeRoad failed: %v", err)
	}

	if len(results) <= 1 {
		t.Error("Expected more than 1 result for ambiguous road")
	}

	// Check for La Fresneda and Villanueva de las Manzanas
	var fresneda, villanueva *geocoding.Candidate
	for i := range results {
		if results[i].Municipality != nil {
			if *results[i].Municipality == "La Fresneda" {
				fresneda = &results[i]
			}
			if *results[i].Municipality == "Villanueva de las Manzanas" {
				villanueva = &results[i]
			}
		}
	}

	if fresneda == nil {
		t.Error("Expected to find La Fresneda in results")
	}
	if villanueva == nil {
		t.Error("Expected to find Villanueva de las Manzanas in results")
	}
}

func TestGeocodeCitiesByPostalCode(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	cities, err := service.GeocodeCitiesByPostalCode(ctx, "40160", "ESP")

	if err != nil {
		t.Fatalf("GeocodeCitiesByPostalCode failed: %v", err)
	}

	if len(cities) == 0 {
		t.Fatal("Expected at least one city")
	}

	// Find Torrecaballeros
	var torrecaballeros *geocoding.PostalCodeCity
	var cabanillas *geocoding.PostalCodeCity
	for i := range cities {
		if cities[i].Name == "Torrecaballeros" {
			torrecaballeros = &cities[i]
		}
		if cities[i].Name == "Cabanillas del Monte" {
			cabanillas = &cities[i]
		}
	}

	if torrecaballeros == nil {
		t.Error("Expected to find Torrecaballeros")
	} else {
		if torrecaballeros.MunicipalityCode == nil {
			t.Error("Torrecaballeros MunicipalityCode should be defined")
		}
		if torrecaballeros.SubRegion == nil || *torrecaballeros.SubRegion != "Segovia" {
			t.Errorf("SubRegion should be Segovia, got %v", torrecaballeros.SubRegion)
		}
		if torrecaballeros.SubRegionCode == nil {
			t.Error("SubRegionCode should be defined")
		}
		if torrecaballeros.Region == nil || *torrecaballeros.Region != "Castilla y León" {
			t.Errorf("Region should be Castilla y León, got %v", torrecaballeros.Region)
		}
		if torrecaballeros.RegionCode == nil {
			t.Error("RegionCode should be defined")
		}
		if torrecaballeros.CountryCode == nil || *torrecaballeros.CountryCode != "ESP" {
			t.Errorf("CountryCode should be ESP, got %v", torrecaballeros.CountryCode)
		}
	}

	if cabanillas == nil {
		t.Error("Expected to find Cabanillas del Monte")
	}
}
