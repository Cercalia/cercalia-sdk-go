package reversegeocoding_test

import (
	"context"
	"math"
	"os"
	"testing"
	"time"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/reversegeocoding"
)

func newTestService() *reversegeocoding.Service {
	apiKey := os.Getenv("CERCALIA_API_KEY")
	client := cercalia.NewClient(cercalia.Config{
		APIKey:  apiKey,
		Timeout: 30 * time.Second,
	})
	return reversegeocoding.NewService(client)
}

var (
	barcelonaCatalunyaSquare = cercalia.Coordinate{Lat: 41.3874, Lng: 2.1700}
	madridPuertadelSol       = cercalia.Coordinate{Lat: 40.4169, Lng: -3.7035}
	oceanCoord               = cercalia.Coordinate{Lat: 30.0, Lng: -30.0}
	zaragoza                 = cercalia.Coordinate{Lat: 41.6488, Lng: -0.8891}
)

func assertApproxEqual(t *testing.T, got, want, tolerance float64, name string) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Errorf("%s: got %v, want approx %v (tolerance %v)", name, got, want, tolerance)
	}
}

func TestReverseGeocode_Barcelona(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	result, err := service.ReverseGeocode(ctx, barcelonaCatalunyaSquare, reversegeocoding.Params{})
	if err != nil {
		t.Fatalf("ReverseGeocode failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}

	if result.Ge.Name == "" {
		t.Error("Name should not be empty")
	}
	if result.Ge.Municipality == nil {
		t.Error("Municipality should be defined")
	}
	if result.Ge.Country == nil {
		t.Error("Country should be defined")
	}

	assertApproxEqual(t, result.Ge.Coord.Lat, barcelonaCatalunyaSquare.Lat, 0.01, "Latitude")
	assertApproxEqual(t, result.Ge.Coord.Lng, barcelonaCatalunyaSquare.Lng, 0.01, "Longitude")
}

func TestReverseGeocode_Madrid(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	result, err := service.ReverseGeocode(ctx, madridPuertadelSol, reversegeocoding.Params{})
	if err != nil {
		t.Fatalf("ReverseGeocode failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}

	if result.Ge.Name == "" {
		t.Error("Name should not be empty")
	}
	if result.Ge.Municipality == nil || *result.Ge.Municipality != "Madrid" {
		t.Errorf("Municipality should be Madrid, got %v", result.Ge.Municipality)
	}
	if result.Ge.Country == nil || *result.Ge.Country != "España" {
		t.Errorf("Country should be España, got %v", result.Ge.Country)
	}
}

func TestReverseGeocode_Ocean(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	result, err := service.ReverseGeocode(ctx, oceanCoord, reversegeocoding.Params{})
	if err != nil {
		t.Fatalf("ReverseGeocode failed: %v", err)
	}

	// Ocean coordinates typically return nil or very limited info
	if result != nil {
		// If it returns something, verify basic structure
		if result.Ge.Coord.Lat == 0 && result.Ge.Coord.Lng == 0 {
			t.Log("Ocean coordinate returned result with zero coordinates")
		}
	}
}

func TestReverseGeocodeBatch_MultipleCoords(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	coords := []cercalia.Coordinate{barcelonaCatalunyaSquare, madridPuertadelSol}
	results, err := service.ReverseGeocodeBatch(ctx, coords, reversegeocoding.Params{})
	if err != nil {
		t.Fatalf("ReverseGeocodeBatch failed: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// First result (Barcelona)
	if results[0].Ge.Name == "" {
		t.Error("First result name should not be empty")
	}
	if results[0].Ge.Municipality == nil {
		t.Error("First result municipality should be defined")
	}

	// Second result (Madrid)
	if results[1].Ge.Name == "" {
		t.Error("Second result name should not be empty")
	}
	if results[1].Ge.Municipality == nil || *results[1].Ge.Municipality != "Madrid" {
		t.Errorf("Second result municipality should be Madrid, got %v", results[1].Ge.Municipality)
	}
}

func TestReverseGeocodeBatch_SingleCoord(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	results, err := service.ReverseGeocodeBatch(ctx, []cercalia.Coordinate{madridPuertadelSol}, reversegeocoding.Params{})
	if err != nil {
		t.Fatalf("ReverseGeocodeBatch failed: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
	}
	if results[0].Ge.Municipality == nil || *results[0].Ge.Municipality != "Madrid" {
		t.Errorf("Municipality should be Madrid, got %v", results[0].Ge.Municipality)
	}
}

func TestReverseGeocodeBatch_ThreeCoords(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	coords := []cercalia.Coordinate{barcelonaCatalunyaSquare, madridPuertadelSol, zaragoza}
	results, err := service.ReverseGeocodeBatch(ctx, coords, reversegeocoding.Params{})
	if err != nil {
		t.Fatalf("ReverseGeocodeBatch failed: %v", err)
	}

	if len(results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(results))
	}

	for i, result := range results {
		if result.Ge.Name == "" {
			t.Errorf("Result %d name should not be empty", i)
		}
	}
}

func TestGetTimezone(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	result, err := service.GetTimezone(ctx, barcelonaCatalunyaSquare, "")
	if err != nil {
		t.Fatalf("GetTimezone failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}

	if result.ID == "" {
		t.Error("ID should not be empty")
	}
	if result.Name == "" {
		t.Error("Name should not be empty")
	}
	if result.Coord != barcelonaCatalunyaSquare {
		t.Error("Coord should match input")
	}
}

func TestGetTimezone_WithDateTime(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	result, err := service.GetTimezone(ctx, barcelonaCatalunyaSquare, "2019-09-27T14:30:12Z")
	if err != nil {
		t.Fatalf("GetTimezone failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}

	if result.ID == "" {
		t.Error("ID should not be empty")
	}
	if result.Name == "" {
		t.Error("Name should not be empty")
	}
	if result.LocalDateTime == "" {
		t.Error("LocalDateTime should not be empty")
	}
	if result.UTCDateTime != "2019-09-27T14:30:12Z" {
		t.Errorf("UTCDateTime should be 2019-09-27T14:30:12Z, got %v", result.UTCDateTime)
	}
}

func TestReverseGeocode_MunicipalityLevel(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	result, err := service.ReverseGeocode(ctx, barcelonaCatalunyaSquare, reversegeocoding.Params{
		Level: reversegeocoding.LevelMunicipality,
	})
	if err != nil {
		t.Fatalf("ReverseGeocode failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}
}

func TestReverseGeocode_PostalCodeLevel(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	result, err := service.ReverseGeocode(ctx, barcelonaCatalunyaSquare, reversegeocoding.Params{
		Level: reversegeocoding.LevelPostalCode,
	})
	if err != nil {
		t.Fatalf("ReverseGeocode failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}
}

func TestGetIntersectingRegions_Municipalities(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	// Simple polygon around Barcelona area
	wkt := "POLYGON((2.10 41.35, 2.20 41.35, 2.20 41.45, 2.10 41.45, 2.10 41.35))"
	results, err := service.GetIntersectingRegions(ctx, wkt, reversegeocoding.LevelMunicipality)
	if err != nil {
		t.Fatalf("GetIntersectingRegions failed: %v", err)
	}

	if len(results) > 0 {
		for _, result := range results {
			if result.Ge.Name == "" {
				t.Error("Name should not be empty")
			}
		}
	}
}

func TestGetIntersectingRegions_SubRegions(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	// Larger polygon around Madrid area
	wkt := "POLYGON((-3.80 40.35, -3.60 40.35, -3.60 40.50, -3.80 40.50, -3.80 40.35))"
	results, err := service.GetIntersectingRegions(ctx, wkt, reversegeocoding.LevelSubRegion)
	if err != nil {
		t.Fatalf("GetIntersectingRegions failed: %v", err)
	}

	if len(results) > 0 {
		if results[0].Ge.Name == "" {
			t.Error("First result name should not be empty")
		}
	}
}

func TestGetIntersectingRegions_Ocean(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	// Polygon in the middle of the ocean
	wkt := "POLYGON((-30.0 30.0, -29.9 30.0, -29.9 30.1, -30.0 30.1, -30.0 30.0))"
	results, err := service.GetIntersectingRegions(ctx, wkt, reversegeocoding.LevelMunicipality)
	if err != nil {
		t.Fatalf("GetIntersectingRegions failed: %v", err)
	}

	// Should return empty or very few results
	t.Logf("Ocean polygon returned %d results", len(results))
}
