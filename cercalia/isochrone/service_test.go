package isochrone_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/isochrone"
)

func newTestService() *isochrone.Service {
	apiKey := os.Getenv("CERCALIA_API_KEY")
	client := cercalia.NewClient(cercalia.Config{
		APIKey: apiKey,
	})
	return isochrone.NewService(client)
}

func TestCalculate_TimeBasedIsochrone_10Minutes(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	barcelona := cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}

	result, err := service.Calculate(ctx, barcelona, isochrone.Params{
		Value:  10, // 10 minutes
		Weight: isochrone.WeightTime,
	})
	if err != nil {
		t.Fatalf("Calculate failed: %v", err)
	}

	if result.WKT == "" {
		t.Error("WKT should not be empty")
	}
	if !strings.Contains(result.WKT, "POLYGON") {
		t.Errorf("WKT should contain POLYGON, got: %s", result.WKT[:min(100, len(result.WKT))])
	}
	if result.Center != barcelona {
		t.Errorf("Center should be %v, got: %v", barcelona, result.Center)
	}
	if result.Value != 10 {
		t.Errorf("Value should be 10, got: %f", result.Value)
	}
	if result.Weight != isochrone.WeightTime {
		t.Errorf("Weight should be 'time', got: %s", result.Weight)
	}
	// 10 * 60 * 1000 = 600000 ms
	if result.Level != "600000" {
		t.Errorf("Level should be '600000', got: %s", result.Level)
	}
}

func TestCalculate_TimeBasedIsochrone_5Minutes(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	madrid := cercalia.Coordinate{Lat: 40.4168, Lng: -3.7038}

	result, err := service.Calculate(ctx, madrid, isochrone.Params{
		Value:  5, // 5 minutes
		Weight: isochrone.WeightTime,
	})
	if err != nil {
		t.Fatalf("Calculate failed: %v", err)
	}

	if result.WKT == "" {
		t.Error("WKT should not be empty")
	}
	if !strings.Contains(result.WKT, "POLYGON") {
		t.Error("WKT should contain POLYGON")
	}
	if result.Center != madrid {
		t.Errorf("Center should be %v, got: %v", madrid, result.Center)
	}
	if result.Value != 5 {
		t.Errorf("Value should be 5, got: %f", result.Value)
	}
	if result.Weight != isochrone.WeightTime {
		t.Errorf("Weight should be 'time', got: %s", result.Weight)
	}
	// 5 * 60 * 1000 = 300000 ms
	if result.Level != "300000" {
		t.Errorf("Level should be '300000', got: %s", result.Level)
	}
}

func TestCalculate_DistanceBasedIsochrone_1000Meters(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	barcelona := cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}

	result, err := service.Calculate(ctx, barcelona, isochrone.Params{
		Value:  1000, // 1000 meters
		Weight: isochrone.WeightDistance,
	})
	if err != nil {
		t.Fatalf("Calculate failed: %v", err)
	}

	if result.WKT == "" {
		t.Error("WKT should not be empty")
	}
	if !strings.Contains(result.WKT, "POLYGON") {
		t.Error("WKT should contain POLYGON")
	}
	if result.Level != "1000" {
		t.Errorf("Level should be '1000', got: %s", result.Level)
	}
	if result.Weight != isochrone.WeightDistance {
		t.Errorf("Weight should be 'distance', got: %s", result.Weight)
	}
	if result.Value != 1000 {
		t.Errorf("Value should be 1000, got: %f", result.Value)
	}
}

func TestCalculate_DistanceBasedIsochrone_2000Meters(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	madrid := cercalia.Coordinate{Lat: 40.4168, Lng: -3.7038}

	result, err := service.Calculate(ctx, madrid, isochrone.Params{
		Value:  2000, // 2000 meters
		Weight: isochrone.WeightDistance,
	})
	if err != nil {
		t.Fatalf("Calculate failed: %v", err)
	}

	if result.WKT == "" {
		t.Error("WKT should not be empty")
	}
	if !strings.Contains(result.WKT, "POLYGON") {
		t.Error("WKT should contain POLYGON")
	}
	if result.Level != "2000" {
		t.Errorf("Level should be '2000', got: %s", result.Level)
	}
	if result.Weight != isochrone.WeightDistance {
		t.Errorf("Weight should be 'distance', got: %s", result.Weight)
	}
	if result.Value != 2000 {
		t.Errorf("Value should be 2000, got: %f", result.Value)
	}
}

func TestCalculate_DefaultWeightIsTime(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	barcelona := cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}

	result, err := service.Calculate(ctx, barcelona, isochrone.Params{
		Value: 15, // 15 minutes (default weight is time)
	})
	if err != nil {
		t.Fatalf("Calculate failed: %v", err)
	}

	if result.WKT == "" {
		t.Error("WKT should not be empty")
	}
	if result.Weight != isochrone.WeightTime {
		t.Errorf("Weight should default to 'time', got: %s", result.Weight)
	}
	if result.Value != 15 {
		t.Errorf("Value should be 15, got: %f", result.Value)
	}
	// 15 * 60 * 1000 = 900000 ms
	if result.Level != "900000" {
		t.Errorf("Level should be '900000', got: %s", result.Level)
	}
}

func TestCalculateMultiple_TimeBasedIsochrones(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	barcelona := cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}
	values := []float64{5, 10}

	results, err := service.CalculateMultiple(ctx, barcelona, values, isochrone.Params{
		Weight: isochrone.WeightTime,
	})
	if err != nil {
		t.Fatalf("CalculateMultiple failed: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("Expected 2 results, got: %d", len(results))
	}

	// First isochrone (5 minutes)
	if results[0].Value != 5 {
		t.Errorf("First result value should be 5, got: %f", results[0].Value)
	}
	if results[0].Level != "300000" { // 5 * 60 * 1000
		t.Errorf("First result level should be '300000', got: %s", results[0].Level)
	}
	if results[0].WKT == "" {
		t.Error("First result WKT should not be empty")
	}
	if !strings.Contains(results[0].WKT, "POLYGON") {
		t.Error("First result WKT should contain POLYGON")
	}

	// Second isochrone (10 minutes)
	if results[1].Value != 10 {
		t.Errorf("Second result value should be 10, got: %f", results[1].Value)
	}
	if results[1].Level != "600000" { // 10 * 60 * 1000
		t.Errorf("Second result level should be '600000', got: %s", results[1].Level)
	}
	if results[1].WKT == "" {
		t.Error("Second result WKT should not be empty")
	}
	if !strings.Contains(results[1].WKT, "POLYGON") {
		t.Error("Second result WKT should contain POLYGON")
	}
}

func TestCalculateMultiple_DistanceBasedIsochrones(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	madrid := cercalia.Coordinate{Lat: 40.4168, Lng: -3.7038}
	values := []float64{500, 1000, 1500}

	results, err := service.CalculateMultiple(ctx, madrid, values, isochrone.Params{
		Weight: isochrone.WeightDistance,
	})
	if err != nil {
		t.Fatalf("CalculateMultiple failed: %v", err)
	}

	if len(results) != 3 {
		t.Fatalf("Expected 3 results, got: %d", len(results))
	}

	// Verify each isochrone
	expectedValues := []float64{500, 1000, 1500}
	expectedLevels := []string{"500", "1000", "1500"}

	for i, result := range results {
		if result.Value != expectedValues[i] {
			t.Errorf("Result[%d] value should be %f, got: %f", i, expectedValues[i], result.Value)
		}
		if result.Level != expectedLevels[i] {
			t.Errorf("Result[%d] level should be '%s', got: %s", i, expectedLevels[i], result.Level)
		}
		if result.Weight != isochrone.WeightDistance {
			t.Errorf("Result[%d] weight should be 'distance', got: %s", i, result.Weight)
		}
	}
}

func TestCalculateMultiple_SingleValueArray(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	barcelona := cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}
	values := []float64{10}

	results, err := service.CalculateMultiple(ctx, barcelona, values, isochrone.Params{})
	if err != nil {
		t.Fatalf("CalculateMultiple failed: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got: %d", len(results))
	}
	if results[0].WKT == "" {
		t.Error("WKT should not be empty")
	}
	// 10 * 60 * 1000 = 600000 ms (default weight is time)
	if results[0].Level != "600000" {
		t.Errorf("Level should be '600000', got: %s", results[0].Level)
	}
}

func TestCalculate_MethodOption_ConcaveVsConvex(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	barcelona := cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}

	resultConcave, err := service.Calculate(ctx, barcelona, isochrone.Params{
		Value:  10,
		Weight: isochrone.WeightTime,
		Method: isochrone.MethodConcaveHull,
	})
	if err != nil {
		t.Fatalf("Calculate with concavehull failed: %v", err)
	}

	resultConvex, err := service.Calculate(ctx, barcelona, isochrone.Params{
		Value:  10,
		Weight: isochrone.WeightTime,
		Method: isochrone.MethodConvexHull,
	})
	if err != nil {
		t.Fatalf("Calculate with convexhull failed: %v", err)
	}

	// Both should return valid polygons
	if resultConcave.WKT == "" {
		t.Error("Concave WKT should not be empty")
	}
	if resultConvex.WKT == "" {
		t.Error("Convex WKT should not be empty")
	}
	if !strings.Contains(resultConcave.WKT, "POLYGON") {
		t.Error("Concave WKT should contain POLYGON")
	}
	if !strings.Contains(resultConvex.WKT, "POLYGON") {
		t.Error("Convex WKT should contain POLYGON")
	}
}

func TestCalculate_InvalidCoordinates(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	invalidCoord := cercalia.Coordinate{Lat: 999, Lng: 999}

	_, err := service.Calculate(ctx, invalidCoord, isochrone.Params{Value: 10})
	if err == nil {
		t.Error("Expected error for invalid coordinates")
	}
}

func TestCalculate_ZeroValue(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	barcelona := cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}

	_, err := service.Calculate(ctx, barcelona, isochrone.Params{Value: 0})
	if err == nil {
		t.Error("Expected error for zero value")
	}
}

func TestCalculate_NegativeValue(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	barcelona := cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}

	_, err := service.Calculate(ctx, barcelona, isochrone.Params{Value: -10})
	if err == nil {
		t.Error("Expected error for negative value")
	}
}

func TestCalculateMultiple_EmptyValuesArray(t *testing.T) {
	service := newTestService()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	barcelona := cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}

	_, err := service.CalculateMultiple(ctx, barcelona, []float64{}, isochrone.Params{})
	if err == nil {
		t.Error("Expected error for empty values array")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
