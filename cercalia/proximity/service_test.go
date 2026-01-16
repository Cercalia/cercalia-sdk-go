package proximity_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/proximity"
)

func newTestService() *proximity.Service {
	apiKey := os.Getenv("CERCALIA_API_KEY")
	client := cercalia.NewClient(cercalia.Config{
		APIKey: apiKey,
	})
	return proximity.NewService(client)
}

var (
	barcelonaCenter = cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}
	madridCenter    = cercalia.Coordinate{Lat: 40.4168, Lng: -3.7038}
)

func TestFindNearest_GasStations_Barcelona(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, err := service.FindNearest(ctx, proximity.Params{
		Center:     barcelonaCenter,
		Categories: []string{"C001"}, // Gas station
		Count:      5,
	})
	if err != nil {
		t.Fatalf("FindNearest failed: %v", err)
	}

	if len(result.Items) == 0 {
		t.Error("Expected at least one item")
	}
	if len(result.Items) > 5 {
		t.Errorf("Expected at most 5 items, got: %d", len(result.Items))
	}
	if result.Center != barcelonaCenter {
		t.Errorf("Center should be %v, got: %v", barcelonaCenter, result.Center)
	}

	firstItem := result.Items[0]
	if firstItem.ID == "" {
		t.Error("ID should be defined")
	}
	if firstItem.Name == "" {
		t.Error("Name should be defined")
	}
	if firstItem.Coord.Lat == 0 && firstItem.Coord.Lng == 0 {
		t.Error("Coord should be defined")
	}
	if firstItem.CategoryCode == nil || *firstItem.CategoryCode != "C001" {
		t.Errorf("CategoryCode should be 'C001', got: %v", firstItem.CategoryCode)
	}
}

func TestFindNearest_Pharmacies_WithMaxRadius(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, err := service.FindNearest(ctx, proximity.Params{
		Center:     barcelonaCenter,
		Categories: []string{"C026"}, // Pharmacy
		Count:      3,
		MaxRadius:  2000, // 2km radius
	})
	if err != nil {
		t.Fatalf("FindNearest failed: %v", err)
	}

	if len(result.Items) == 0 {
		t.Error("Expected at least one item")
	}

	// All items should be within 2km (2000m)
	for i, item := range result.Items {
		if item.Distance > 2000 {
			t.Errorf("Item[%d] distance %d should be <= 2000m", i, item.Distance)
		}
	}
}

func TestFindNearest_Hotels_Madrid(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, err := service.FindNearest(ctx, proximity.Params{
		Center:     madridCenter,
		Categories: []string{"C013"}, // Hotel
		Count:      10,
	})
	if err != nil {
		t.Fatalf("FindNearest failed: %v", err)
	}

	if len(result.Items) == 0 {
		t.Error("Expected at least one item")
	}
	if result.TotalFound != len(result.Items) {
		t.Errorf("TotalFound %d should equal items length %d", result.TotalFound, len(result.Items))
	}

	// Verify results are sorted by distance (ascending)
	for i := 1; i < len(result.Items); i++ {
		if result.Items[i].Distance < result.Items[i-1].Distance {
			t.Errorf("Results should be sorted by distance ascending: item[%d]=%d < item[%d]=%d",
				i, result.Items[i].Distance, i-1, result.Items[i-1].Distance)
		}
	}
}

func TestFindNearest_EmptyResults_RemoteLocation(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// A location in the ocean where no POIs should exist
	remoteLocation := cercalia.Coordinate{Lat: 30.0, Lng: -30.0}

	result, err := service.FindNearest(ctx, proximity.Params{
		Center:     remoteLocation,
		Categories: []string{"C001"}, // Gas station
		Count:      5,
		MaxRadius:  1000, // 1km - very small radius in the ocean
	})
	if err != nil {
		t.Fatalf("FindNearest failed: %v", err)
	}

	if len(result.Items) != 0 {
		t.Errorf("Expected 0 items in remote location, got: %d", len(result.Items))
	}
	if result.TotalFound != 0 {
		t.Errorf("TotalFound should be 0, got: %d", result.TotalFound)
	}
}

func TestFindNearest_MultipleCategories(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, err := service.FindNearest(ctx, proximity.Params{
		Center:     barcelonaCenter,
		Categories: []string{"C001", "C026"}, // Gas stations and Pharmacies
		Count:      10,
	})
	if err != nil {
		t.Fatalf("FindNearest failed: %v", err)
	}

	if len(result.Items) == 0 {
		t.Error("Expected at least one item")
	}

	// Should have at least one category
	categories := make(map[string]bool)
	for _, item := range result.Items {
		if item.CategoryCode != nil {
			categories[*item.CategoryCode] = true
		}
	}
	if len(categories) < 1 {
		t.Error("Expected at least one category")
	}
}

func TestFindNearestByCategory_Restaurants(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, err := service.FindNearestByCategory(ctx, barcelonaCenter, "C014", 5) // Restaurant
	if err != nil {
		t.Fatalf("FindNearestByCategory failed: %v", err)
	}

	if len(result.Items) == 0 {
		t.Error("Expected at least one item")
	}
	if len(result.Items) > 5 {
		t.Errorf("Expected at most 5 items, got: %d", len(result.Items))
	}

	for i, item := range result.Items {
		if item.CategoryCode == nil || *item.CategoryCode != "C014" {
			t.Errorf("Item[%d] should have category 'C014', got: %v", i, item.CategoryCode)
		}
	}
}

func TestFindNearestByCategory_Parking_Madrid(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, err := service.FindNearestByCategory(ctx, madridCenter, "C007", 3) // Parking
	if err != nil {
		t.Fatalf("FindNearestByCategory failed: %v", err)
	}

	if len(result.Items) == 0 {
		t.Error("Expected at least one item")
	}

	firstParking := result.Items[0]
	if firstParking.Name == "" {
		t.Error("Name should be defined")
	}
	// Check coordinates are within same degree as search center
	if firstParking.Coord.Lat < madridCenter.Lat-1 || firstParking.Coord.Lat > madridCenter.Lat+1 {
		t.Errorf("Latitude %f should be close to %f", firstParking.Coord.Lat, madridCenter.Lat)
	}
}

func TestFindNearestWithRouting_Distance(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, err := service.FindNearestWithRouting(ctx, barcelonaCenter, "C001", proximity.RouteWeightDistance, 3)
	if err != nil {
		t.Fatalf("FindNearestWithRouting failed: %v", err)
	}

	if len(result.Items) == 0 {
		t.Error("Expected at least one item")
	}

	// With routing enabled, items should have coordinates
	firstItem := result.Items[0]
	if firstItem.Coord.Lat == 0 && firstItem.Coord.Lng == 0 {
		t.Error("Coord should be defined")
	}
}

func TestFindNearestWithRouting_Time(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, err := service.FindNearestWithRouting(ctx, madridCenter, "C009", proximity.RouteWeightTime, 5) // Hospital
	if err != nil {
		t.Fatalf("FindNearestWithRouting failed: %v", err)
	}

	if len(result.Items) == 0 {
		t.Error("Expected at least one item")
	}

	for i, item := range result.Items {
		if item.CategoryCode == nil || *item.CategoryCode != "C009" {
			t.Errorf("Item[%d] should have category 'C009', got: %v", i, item.CategoryCode)
		}
	}
}

func TestFindNearest_GeographicElement(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, err := service.FindNearest(ctx, proximity.Params{
		Center:     barcelonaCenter,
		Categories: []string{"C001"}, // Gas station - usually have full address info
		Count:      5,
	})
	if err != nil {
		t.Fatalf("FindNearest failed: %v", err)
	}

	if len(result.Items) == 0 {
		t.Error("Expected at least one item")
	}

	// Find an item with geographic element info
	var itemWithGe *proximity.Item
	for i := range result.Items {
		if result.Items[i].Ge != nil {
			itemWithGe = &result.Items[i]
			break
		}
	}

	if itemWithGe != nil && itemWithGe.Ge != nil {
		ge := itemWithGe.Ge
		// Check that at least some geographic info is present
		hasInfo := ge.Street != nil || ge.Locality != nil || ge.Municipality != nil ||
			ge.Subregion != nil || ge.Region != nil || ge.Country != nil
		if !hasInfo {
			t.Log("Geographic element exists but has no fields populated")
		}

		// Golden Rule: verify locality and localityCode are present together
		if ge.Locality != nil && ge.LocalityCode == nil {
			t.Error("If Locality is present, LocalityCode should also be present")
		}
		// Golden Rule: verify municipalityCode (with typo)
		if ge.Municipality != nil && ge.MunicipalityCode == nil {
			t.Error("If Municipality is present, MunicipalityCode should also be present")
		}
	}
}

func TestFindNearest_SingleResult(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, err := service.FindNearest(ctx, proximity.Params{
		Center:     barcelonaCenter,
		Categories: []string{"C001"},
		Count:      1,
	})
	if err != nil {
		t.Fatalf("FindNearest failed: %v", err)
	}

	if len(result.Items) != 1 {
		t.Errorf("Expected 1 item, got: %d", len(result.Items))
	}
	if result.TotalFound != 1 {
		t.Errorf("TotalFound should be 1, got: %d", result.TotalFound)
	}
}

func TestFindNearest_LargeCount(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, err := service.FindNearest(ctx, proximity.Params{
		Center:     barcelonaCenter,
		Categories: []string{"C001"},
		Count:      50,
	})
	if err != nil {
		t.Fatalf("FindNearest failed: %v", err)
	}

	if len(result.Items) == 0 {
		t.Error("Expected at least one item")
	}
	// API may return fewer than requested if not enough POIs nearby
	if len(result.Items) > 50 {
		t.Errorf("Expected at most 50 items, got: %d", len(result.Items))
	}
}
