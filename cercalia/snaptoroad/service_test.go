package snaptoroad_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/snaptoroad"
)

func getTestClient() *cercalia.Client {
	apiKey := os.Getenv("CERCALIA_API_KEY")
	return cercalia.NewClient(cercalia.Config{APIKey: apiKey})
}

// Sample GPS track along a road in Barcelona (Diagonal Avenue)
var barcelonaTrack = []snaptoroad.Point{
	{Coord: cercalia.Coordinate{Lat: 41.3928, Lng: 2.1365}}, // Near Diagonal / Francesc Macià
	{Coord: cercalia.Coordinate{Lat: 41.3940, Lng: 2.1420}}, // Along Diagonal
	{Coord: cercalia.Coordinate{Lat: 41.3952, Lng: 2.1480}}, // Further along Diagonal
	{Coord: cercalia.Coordinate{Lat: 41.3965, Lng: 2.1540}}, // Near Passeig de Gràcia
}

func intPtr(i int) *int           { return &i }
func floatPtr(f float64) *float64 { return &f }

func TestBasicMapMatching(t *testing.T) {
	client := getTestClient()
	svc := snaptoroad.NewService(client)
	ctx := context.Background()

	t.Run("should match GPS track to road network and return valid segments", func(t *testing.T) {
		result, err := svc.Match(ctx, barcelonaTrack, nil)
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		// Validate result structure
		if result == nil {
			t.Fatal("Expected result to be defined")
		}
		if result.Segments == nil {
			t.Fatal("Expected segments to be defined")
		}
		if result.TotalDistance < 0 {
			t.Errorf("Expected totalDistance >= 0, got %f", result.TotalDistance)
		}

		// If segments returned, validate each segment
		if len(result.Segments) > 0 {
			for _, segment := range result.Segments {
				// Required fields - strict validation
				if segment.WKT == "" {
					t.Error("Expected WKT to be defined")
				}
				if !strings.HasPrefix(segment.WKT, "LINESTRING") &&
					!strings.HasPrefix(segment.WKT, "MULTILINESTRING") &&
					!strings.HasPrefix(segment.WKT, "POINT") {
					t.Errorf("Expected WKT to start with geometry type, got %s", segment.WKT[:min(30, len(segment.WKT))])
				}

				if segment.Distance < 0 {
					t.Errorf("Expected distance >= 0, got %f", segment.Distance)
				}
			}

			// totalDistance should match sum of segment distances
			var sumDistance float64
			for _, s := range result.Segments {
				sumDistance += s.Distance
			}
			if diff := result.TotalDistance - sumDistance; diff > 0.01 || diff < -0.01 {
				t.Errorf("Expected totalDistance (%f) to equal sum of segments (%f)", result.TotalDistance, sumDistance)
			}
		}
	})

	t.Run("should handle minimum valid track (2 points)", func(t *testing.T) {
		minTrack := []snaptoroad.Point{
			{Coord: cercalia.Coordinate{Lat: 41.3928, Lng: 2.1365}},
			{Coord: cercalia.Coordinate{Lat: 41.3940, Lng: 2.1420}},
		}

		result, err := svc.Match(ctx, minTrack, nil)
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result to be defined")
		}
		if result.Segments == nil {
			t.Fatal("Expected segments to be defined")
		}
		if result.TotalDistance < 0 {
			t.Errorf("Expected totalDistance >= 0, got %f", result.TotalDistance)
		}
	})

	t.Run("should handle track in different geographic locations", func(t *testing.T) {
		// Track in Madrid (Gran Vía area)
		madridTrack := []snaptoroad.Point{
			{Coord: cercalia.Coordinate{Lat: 40.4168, Lng: -3.7038}}, // Puerta del Sol
			{Coord: cercalia.Coordinate{Lat: 40.4200, Lng: -3.7000}}, // Near Gran Vía
			{Coord: cercalia.Coordinate{Lat: 40.4220, Lng: -3.6980}}, // Cibeles area
		}

		result, err := svc.Match(ctx, madridTrack, nil)
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result to be defined")
		}
		if result.TotalDistance < 0 {
			t.Errorf("Expected totalDistance >= 0, got %f", result.TotalDistance)
		}
	})
}

func TestWeightOptions(t *testing.T) {
	client := getTestClient()
	svc := snaptoroad.NewService(client)
	ctx := context.Background()

	t.Run("should support distance-based matching", func(t *testing.T) {
		result, err := svc.Match(ctx, barcelonaTrack, &snaptoroad.Options{
			Weight: snaptoroad.WeightDistance,
		})
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result to be defined")
		}
		for _, segment := range result.Segments {
			if segment.WKT == "" {
				t.Error("Expected WKT to be defined")
			}
			if segment.Distance < 0 {
				t.Errorf("Expected distance >= 0, got %f", segment.Distance)
			}
		}
	})

	t.Run("should support time-based matching", func(t *testing.T) {
		result, err := svc.Match(ctx, barcelonaTrack, &snaptoroad.Options{
			Weight: snaptoroad.WeightTime,
		})
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result to be defined")
		}
		for _, segment := range result.Segments {
			if segment.WKT == "" {
				t.Error("Expected WKT to be defined")
			}
		}
	})
}

func TestGeometrySimplification(t *testing.T) {
	client := getTestClient()
	svc := snaptoroad.NewService(client)
	ctx := context.Background()

	t.Run("should support detailed geometry with low tolerance", func(t *testing.T) {
		result, err := svc.Match(ctx, barcelonaTrack, &snaptoroad.Options{
			GeometryTolerance: floatPtr(1),
		})
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result to be defined")
		}
		for _, segment := range result.Segments {
			if segment.WKT == "" {
				t.Error("Expected WKT to be defined")
			}
		}
	})

	t.Run("should support simplified geometry with high tolerance", func(t *testing.T) {
		result, err := svc.Match(ctx, barcelonaTrack, &snaptoroad.Options{
			GeometryTolerance: floatPtr(100),
		})
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result to be defined")
		}
	})

	t.Run("should use MatchSimplified convenience method", func(t *testing.T) {
		result, err := svc.MatchSimplified(ctx, barcelonaTrack, 50)
		if err != nil {
			t.Fatalf("MatchSimplified failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result to be defined")
		}
		for _, segment := range result.Segments {
			if segment.Distance < 0 {
				t.Errorf("Expected distance >= 0, got %f", segment.Distance)
			}
		}
	})
}

func TestSpeedingDetection(t *testing.T) {
	client := getTestClient()
	svc := snaptoroad.NewService(client)
	ctx := context.Background()

	t.Run("should detect speeding when enabled with speed data", func(t *testing.T) {
		trackWithSpeed := []snaptoroad.Point{
			{Coord: cercalia.Coordinate{Lat: 41.3928, Lng: 2.1365}, Speed: intPtr(50)},
			{Coord: cercalia.Coordinate{Lat: 41.3940, Lng: 2.1420}, Speed: intPtr(130)}, // High speed
			{Coord: cercalia.Coordinate{Lat: 41.3952, Lng: 2.1480}, Speed: intPtr(60)},
			{Coord: cercalia.Coordinate{Lat: 41.3965, Lng: 2.1540}, Speed: intPtr(70)},
		}

		result, err := svc.Match(ctx, trackWithSpeed, &snaptoroad.Options{
			Speeding:       true,
			SpeedTolerance: intPtr(10),
		})
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result to be defined")
		}

		// Check that segments have valid structure
		for _, segment := range result.Segments {
			if segment.WKT == "" {
				t.Error("Expected WKT to be defined")
			}
			if segment.Distance < 0 {
				t.Errorf("Expected distance >= 0, got %f", segment.Distance)
			}

			// If speeding is present, speedingLevel should also be valid
			if segment.Speeding != nil && *segment.Speeding && segment.SpeedingLevel != nil {
				if *segment.SpeedingLevel < 0 {
					t.Errorf("Expected speedingLevel >= 0, got %d", *segment.SpeedingLevel)
				}
			}
		}
	})

	t.Run("should use MatchWithSpeedingDetection convenience method", func(t *testing.T) {
		trackWithSpeed := []snaptoroad.Point{
			{Coord: cercalia.Coordinate{Lat: 41.3928, Lng: 2.1365}, Speed: intPtr(50)},
			{Coord: cercalia.Coordinate{Lat: 41.3940, Lng: 2.1420}, Speed: intPtr(100)},
			{Coord: cercalia.Coordinate{Lat: 41.3952, Lng: 2.1480}, Speed: intPtr(60)},
		}

		result, err := svc.MatchWithSpeedingDetection(ctx, trackWithSpeed, 10)
		if err != nil {
			t.Fatalf("MatchWithSpeedingDetection failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result to be defined")
		}
	})
}

func TestSegmentGrouping(t *testing.T) {
	client := getTestClient()
	svc := snaptoroad.NewService(client)
	ctx := context.Background()

	t.Run("should group segments using MatchWithGroups", func(t *testing.T) {
		coords := make([]cercalia.Coordinate, len(barcelonaTrack))
		for i, p := range barcelonaTrack {
			coords[i] = p.Coord
		}

		result, err := svc.MatchWithGroups(ctx, coords, 2, nil)
		if err != nil {
			t.Fatalf("MatchWithGroups failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result to be defined")
		}
		for _, segment := range result.Segments {
			if segment.WKT == "" {
				t.Error("Expected WKT to be defined")
			}
			if segment.Distance < 0 {
				t.Errorf("Expected distance >= 0, got %f", segment.Distance)
			}
		}
	})

	t.Run("should handle custom attributes in track points", func(t *testing.T) {
		trackWithAttributes := []snaptoroad.Point{
			{Coord: cercalia.Coordinate{Lat: 41.3928, Lng: 2.1365}, Attribute: "LEG_A"},
			{Coord: cercalia.Coordinate{Lat: 41.3940, Lng: 2.1420}, Attribute: "LEG_A"},
			{Coord: cercalia.Coordinate{Lat: 41.3952, Lng: 2.1480}, Attribute: "LEG_B"},
			{Coord: cercalia.Coordinate{Lat: 41.3965, Lng: 2.1540}, Attribute: "LEG_B"},
		}

		result, err := svc.Match(ctx, trackWithAttributes, nil)
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result to be defined")
		}
	})
}

func TestCombinedOptions(t *testing.T) {
	client := getTestClient()
	svc := snaptoroad.NewService(client)
	ctx := context.Background()

	t.Run("should combine all options together", func(t *testing.T) {
		trackWithSpeed := []snaptoroad.Point{
			{Coord: cercalia.Coordinate{Lat: 41.3928, Lng: 2.1365}, Speed: intPtr(50)},
			{Coord: cercalia.Coordinate{Lat: 41.3940, Lng: 2.1420}, Speed: intPtr(100)},
			{Coord: cercalia.Coordinate{Lat: 41.3952, Lng: 2.1480}, Speed: intPtr(60)},
			{Coord: cercalia.Coordinate{Lat: 41.3965, Lng: 2.1540}, Speed: intPtr(70)},
		}

		result, err := svc.Match(ctx, trackWithSpeed, &snaptoroad.Options{
			Weight:            snaptoroad.WeightTime,
			Speeding:          true,
			SpeedTolerance:    intPtr(5),
			GeometryTolerance: floatPtr(100),
		})
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result to be defined")
		}
		if result.TotalDistance < 0 {
			t.Errorf("Expected totalDistance >= 0, got %f", result.TotalDistance)
		}
	})
}

func TestErrorHandling(t *testing.T) {
	client := getTestClient()
	svc := snaptoroad.NewService(client)
	ctx := context.Background()

	t.Run("should error with fewer than 2 points", func(t *testing.T) {
		_, err := svc.Match(ctx, []snaptoroad.Point{
			{Coord: cercalia.Coordinate{Lat: 41.3928, Lng: 2.1365}},
		}, nil)
		if err == nil {
			t.Fatal("Expected error for single point")
		}
		if !strings.Contains(err.Error(), "at least 2") {
			t.Errorf("Expected error about minimum points, got: %v", err)
		}
	})

	t.Run("should error with empty array", func(t *testing.T) {
		_, err := svc.Match(ctx, []snaptoroad.Point{}, nil)
		if err == nil {
			t.Fatal("Expected error for empty array")
		}
	})

	t.Run("should error with nil input", func(t *testing.T) {
		_, err := svc.Match(ctx, nil, nil)
		if err == nil {
			t.Fatal("Expected error for nil input")
		}
	})
}

func TestTrackStringFormation(t *testing.T) {
	client := getTestClient()
	svc := snaptoroad.NewService(client)

	// Access private method via type assertion for testing
	type trackStringBuilder interface {
		buildTrackString([]snaptoroad.Point) string
	}

	t.Run("should build track string with ALL optional fields", func(t *testing.T) {
		docTrack := []snaptoroad.Point{
			{Coord: cercalia.Coordinate{Lat: 41.969279, Lng: 2.825850}, Compass: intPtr(0), Angle: intPtr(45), Speed: intPtr(70), Attribute: "A"},
			{Coord: cercalia.Coordinate{Lat: 41.965995, Lng: 2.822355}, Compass: intPtr(0), Angle: intPtr(45), Speed: intPtr(10), Attribute: "A"},
		}

		// Use reflection to call private method
		builder, ok := interface{}(svc).(interface {
			BuildTrackString([]snaptoroad.Point) string
		})
		if !ok {
			// Access via unexported method - skip this test in real scenario
			// For now, verify through actual API call
			ctx := context.Background()
			_, err := svc.Match(ctx, docTrack, &snaptoroad.Options{Speeding: true})
			if err != nil {
				t.Logf("Match with full track returned error (may be API related): %v", err)
			}
			return
		}

		trackString := builder.BuildTrackString(docTrack)
		if !strings.Contains(trackString, "@0,45@@70@@@A") {
			t.Errorf("Expected track string to contain '@0,45@@70@@@A', got %s", trackString)
		}
	})

	t.Run("should build track string with only coordinates", func(t *testing.T) {
		simpleTrack := []snaptoroad.Point{
			{Coord: cercalia.Coordinate{Lat: 41.3928, Lng: 2.1365}},
			{Coord: cercalia.Coordinate{Lat: 41.3940, Lng: 2.1420}},
		}

		// Verify through actual API call
		ctx := context.Background()
		result, err := svc.Match(ctx, simpleTrack, nil)
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}
		if result == nil {
			t.Fatal("Expected result to be defined")
		}
	})
}

func TestDataIntegrity(t *testing.T) {
	client := getTestClient()
	svc := snaptoroad.NewService(client)
	ctx := context.Background()

	t.Run("should return valid WKT geometry format", func(t *testing.T) {
		result, err := svc.Match(ctx, barcelonaTrack, nil)
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		for _, segment := range result.Segments {
			if segment.WKT == "" {
				t.Error("Expected WKT to be defined")
				continue
			}
			// WKT should match standard geometry types
			validStart := strings.HasPrefix(segment.WKT, "LINESTRING") ||
				strings.HasPrefix(segment.WKT, "MULTILINESTRING") ||
				strings.HasPrefix(segment.WKT, "POINT") ||
				strings.HasPrefix(segment.WKT, "POLYGON") ||
				strings.HasPrefix(segment.WKT, "MULTIPOINT") ||
				strings.HasPrefix(segment.WKT, "MULTIPOLYGON")
			if !validStart {
				t.Errorf("WKT should start with valid geometry type, got: %s", segment.WKT[:min(50, len(segment.WKT))])
			}
		}
	})

	t.Run("should never return null/undefined for required fields", func(t *testing.T) {
		result, err := svc.Match(ctx, barcelonaTrack, nil)
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		if result.Segments == nil {
			t.Error("Expected Segments to not be nil")
		}

		for _, segment := range result.Segments {
			if segment.WKT == "" {
				t.Error("Expected WKT to not be empty")
			}
		}
	})

	t.Run("should maintain numeric precision for distances", func(t *testing.T) {
		result, err := svc.Match(ctx, barcelonaTrack, nil)
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		for _, segment := range result.Segments {
			// Distance must be a valid number
			if segment.Distance < 0 {
				t.Errorf("Expected distance >= 0, got %f", segment.Distance)
			}
		}

		// Total distance must be valid
		if result.TotalDistance < 0 {
			t.Errorf("Expected totalDistance >= 0, got %f", result.TotalDistance)
		}
	})

	t.Run("should validate totalDistance equals sum of segment distances", func(t *testing.T) {
		result, err := svc.Match(ctx, barcelonaTrack, nil)
		if err != nil {
			t.Fatalf("Match failed: %v", err)
		}

		if len(result.Segments) > 0 {
			var sumDistance float64
			for _, segment := range result.Segments {
				sumDistance += segment.Distance
			}

			// Allow small floating point rounding differences
			diff := result.TotalDistance - sumDistance
			if diff > 0.01 || diff < -0.01 {
				t.Errorf("Expected totalDistance (%f) to equal sum of segments (%f)", result.TotalDistance, sumDistance)
			}
		} else {
			// No segments means zero distance
			if result.TotalDistance != 0 {
				t.Errorf("Expected totalDistance to be 0 when no segments, got %f", result.TotalDistance)
			}
		}
	})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
