package routing_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/routing"
)

func newTestService() *routing.Service {
	client := cercalia.NewClient(cercalia.Config{
		Timeout: 30 * time.Second,
	})
	return routing.NewService(client)
}

var (
	barcelona = cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}
	madrid    = cercalia.Coordinate{Lat: 40.4168, Lng: -3.7038}
	zaragoza  = cercalia.Coordinate{Lat: 41.6488, Lng: -0.8891}
	valencia  = cercalia.Coordinate{Lat: 39.4699, Lng: -0.3763}
)

func TestCalculateRoute_BarcelonaMadrid(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	result, err := service.CalculateRoute(ctx, barcelona, madrid, nil, routing.Params{})
	if err != nil {
		t.Fatalf("CalculateRoute failed: %v", err)
	}

	if result.WKT == "" {
		t.Error("WKT should not be empty")
	}

	// Barcelona to Madrid should be > 600km
	if result.Distance <= 600000 {
		t.Errorf("Distance should be > 600000m, got %v", result.Distance)
	}

	// Should take > 5 hours (18000 seconds)
	if result.Duration <= 18000 {
		t.Errorf("Duration should be > 18000s, got %v", result.Duration)
	}
}

func TestCalculateRoute_WithWaypoints(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	waypoints := []cercalia.Coordinate{zaragoza, valencia}
	result, err := service.CalculateRoute(ctx, barcelona, madrid, waypoints, routing.Params{})
	if err != nil {
		t.Fatalf("CalculateRoute with waypoints failed: %v", err)
	}

	if len(result.Waypoints) != 2 {
		t.Errorf("Expected 2 waypoints, got %v", len(result.Waypoints))
	}

	// Route via Zaragoza and Valencia should be > 800km
	if result.Distance <= 800000 {
		t.Errorf("Distance should be > 800000m, got %v", result.Distance)
	}

	if !strings.Contains(result.WKT, "LINESTRING") {
		t.Error("WKT should contain LINESTRING")
	}
}

func TestCalculateRoute_AvoidTolls(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	withTolls, err := service.CalculateRoute(ctx, barcelona, madrid, nil, routing.Params{AvoidTolls: false})
	if err != nil {
		t.Fatalf("CalculateRoute with tolls failed: %v", err)
	}

	withoutTolls, err := service.CalculateRoute(ctx, barcelona, madrid, nil, routing.Params{AvoidTolls: true})
	if err != nil {
		t.Fatalf("CalculateRoute without tolls failed: %v", err)
	}

	if withTolls.Distance == 0 {
		t.Error("With tolls distance should not be 0")
	}
	if withoutTolls.Distance == 0 {
		t.Error("Without tolls distance should not be 0")
	}

	t.Logf("With tolls: %vm, Without tolls: %vm", withTolls.Distance, withoutTolls.Distance)
}

func TestCalculateRoute_ShortDistance(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	start := cercalia.Coordinate{Lat: 41.3887, Lng: 2.1734} // Plaza Cataluña
	end := cercalia.Coordinate{Lat: 41.3809, Lng: 2.1734}   // Las Ramblas (approx)

	result, err := service.CalculateRoute(ctx, start, end, nil, routing.Params{
		VehicleType: routing.VehicleTypeCar,
	})
	if err != nil {
		t.Fatalf("CalculateRoute short distance failed: %v", err)
	}

	// Should be < 5km
	if result.Distance >= 5000 {
		t.Errorf("Distance should be < 5000m, got %v", result.Distance)
	}
	if result.Duration <= 0 {
		t.Error("Duration should be > 0")
	}
}

func TestCalculateRoute_InvalidCoordinates(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	invalid := cercalia.Coordinate{Lat: 999, Lng: 999}
	_, err := service.CalculateRoute(ctx, barcelona, invalid, nil, routing.Params{})
	if err == nil {
		t.Error("Expected error for invalid coordinates")
	}
}

func TestCalculateRoute_TruckRestrictions(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	result, err := service.CalculateRoute(ctx, barcelona, madrid, nil, routing.Params{
		VehicleType: routing.VehicleTypeTruck,
		TruckWeight: 40000, // 40 tons
		TruckHeight: 450,   // 4.5m
		TruckWidth:  250,   // 2.5m
		TruckLength: 1800,  // 18m
	})
	if err != nil {
		t.Fatalf("CalculateRoute truck failed: %v", err)
	}

	if result.Distance <= 0 {
		t.Error("Distance should be > 0")
	}
	if result.Duration <= 0 {
		t.Error("Duration should be > 0")
	}
}

func TestCalculateRoute_TruckHeavy40t(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	result, err := service.CalculateRoute(ctx, barcelona, madrid, nil, routing.Params{
		VehicleType: routing.VehicleTypeTruck,
		TruckWeight: 40000,
	})
	if err != nil {
		t.Fatalf("CalculateRoute heavy truck failed: %v", err)
	}

	if result.Distance <= 0 {
		t.Error("Distance should be > 0")
	}
}

func TestCalculateRoute_TruckHigh(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	result, err := service.CalculateRoute(ctx, barcelona, madrid, nil, routing.Params{
		VehicleType: routing.VehicleTypeTruck,
		TruckHeight: 450,
	})
	if err != nil {
		t.Fatalf("CalculateRoute high truck failed: %v", err)
	}

	if result.Distance <= 0 {
		t.Error("Distance should be > 0")
	}
}

func TestCalculateRoute_TruckWide(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	normalTruck, err := service.CalculateRoute(ctx, barcelona, madrid, nil, routing.Params{
		VehicleType: routing.VehicleTypeTruck,
		TruckWidth:  200,
	})
	if err != nil {
		t.Fatalf("CalculateRoute normal truck failed: %v", err)
	}

	wideTruck, err := service.CalculateRoute(ctx, barcelona, madrid, nil, routing.Params{
		VehicleType: routing.VehicleTypeTruck,
		TruckWidth:  350,
	})
	if err != nil {
		t.Fatalf("CalculateRoute wide truck failed: %v", err)
	}

	if wideTruck.Distance == 0 {
		t.Error("Wide truck distance should not be 0")
	}

	t.Logf("Normal truck: %vm, Wide truck: %vm", normalTruck.Distance, wideTruck.Distance)
}

func TestCalculateRoute_TruckAllParams(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	result, err := service.CalculateRoute(ctx, barcelona, madrid, nil, routing.Params{
		VehicleType: routing.VehicleTypeTruck,
		TruckWeight: 38000,
		TruckHeight: 400,
		TruckWidth:  255,
		TruckLength: 1650,
	})
	if err != nil {
		t.Fatalf("CalculateRoute all truck params failed: %v", err)
	}

	if result.Distance <= 0 {
		t.Error("Distance should be > 0")
	}
}

func TestCalculateRoute_MultiStageWKT(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	waypoints := []cercalia.Coordinate{zaragoza}
	result, err := service.CalculateRoute(ctx, barcelona, valencia, waypoints, routing.Params{})
	if err != nil {
		t.Fatalf("CalculateRoute multi-stage failed: %v", err)
	}

	if len(result.Waypoints) == 0 {
		t.Error("Waypoints should not be empty")
	}

	if result.WKT == "" {
		t.Error("WKT should not be empty")
	}
	if !strings.Contains(result.WKT, "LINESTRING") {
		t.Error("WKT should contain LINESTRING")
	}

	if result.Distance <= 0 {
		t.Error("Distance should be > 0")
	}
	if result.Duration <= 0 {
		t.Error("Duration should be > 0")
	}
}

func TestGetDistanceTime(t *testing.T) {
	service := newTestService()
	ctx := context.Background()

	result, err := service.GetDistanceTime(ctx, barcelona, madrid, routing.VehicleTypeCar)
	if err != nil {
		t.Fatalf("GetDistanceTime failed: %v", err)
	}

	if result.Distance <= 600000 {
		t.Errorf("Distance should be > 600000m, got %v", result.Distance)
	}
	if result.Duration <= 18000 {
		t.Errorf("Duration should be > 18000s, got %v", result.Duration)
	}
}
