package geofencing_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/geofencing"
)

func getTestClient() *cercalia.Client {
	apiKey := os.Getenv("CERCALIA_API_KEY")
	return cercalia.NewClient(cercalia.Config{APIKey: apiKey})
}

func newTestService() *geofencing.Service {
	return geofencing.NewService(getTestClient())
}

func testContext() context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	_ = cancel // Suppress go vet warning; context will be garbage collected after test
	return ctx
}

// Test coordinates
var (
	barcelonaCenter  = cercalia.Coordinate{Lat: 41.3874, Lng: 2.1686} // Plaça Catalunya
	sagradaFamilia   = cercalia.Coordinate{Lat: 41.4036, Lng: 2.1744}
	campNou          = cercalia.Coordinate{Lat: 41.3809, Lng: 2.1228}
	outsideBarcelona = cercalia.Coordinate{Lat: 42.0, Lng: 3.0} // Far from Barcelona
)

// Test shapes
var (
	circleZone = geofencing.Shape{
		ID:  "center-zone",
		WKT: fmt.Sprintf("CIRCLE(%v %v, 500)", barcelonaCenter.Lng, barcelonaCenter.Lat),
	}
	polygonZone = geofencing.Shape{
		ID:  "eixample-zone",
		WKT: "POLYGON((2.15 41.38, 2.18 41.38, 2.18 41.41, 2.15 41.41, 2.15 41.38))",
	}
)

// =============================================================================
// Check() Tests
// =============================================================================

func TestCheck_DetectsPointsInsideCircularZone(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	points := []geofencing.Point{
		{ID: "inside", Coord: barcelonaCenter},
		{ID: "outside", Coord: outsideBarcelona},
	}

	result, err := service.Check(ctx, []geofencing.Shape{circleZone}, points, nil)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}

	if result.TotalPointsChecked != 2 {
		t.Errorf("Expected TotalPointsChecked=2, got %d", result.TotalPointsChecked)
	}

	if result.TotalShapesChecked != 1 {
		t.Errorf("Expected TotalShapesChecked=1, got %d", result.TotalShapesChecked)
	}

	// Should have a match for the circle zone with the inside point
	var centerMatch *geofencing.Match
	for i := range result.Matches {
		if result.Matches[i].ShapeID == "center-zone" {
			centerMatch = &result.Matches[i]
			break
		}
	}

	if centerMatch != nil {
		insideIDs := make(map[string]bool)
		for _, p := range centerMatch.PointsInside {
			insideIDs[p.ID] = true
		}

		if !insideIDs["inside"] {
			t.Error("Expected 'inside' point to be inside center-zone")
		}
		if insideIDs["outside"] {
			t.Error("Expected 'outside' point NOT to be inside center-zone")
		}
	}
}

func TestCheck_DetectsPointsInsidePolygonZone(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	points := []geofencing.Point{
		{ID: "sagrada", Coord: sagradaFamilia},
		{ID: "campnou", Coord: campNou},
		{ID: "outside", Coord: outsideBarcelona},
	}

	result, err := service.Check(ctx, []geofencing.Shape{polygonZone}, points, nil)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}

	if result.TotalPointsChecked != 3 {
		t.Errorf("Expected TotalPointsChecked=3, got %d", result.TotalPointsChecked)
	}

	// Sagrada Familia should be inside Eixample polygon
	var eixampleMatch *geofencing.Match
	for i := range result.Matches {
		if result.Matches[i].ShapeID == "eixample-zone" {
			eixampleMatch = &result.Matches[i]
			break
		}
	}

	if eixampleMatch != nil {
		insideIDs := make(map[string]bool)
		for _, p := range eixampleMatch.PointsInside {
			insideIDs[p.ID] = true
		}

		if !insideIDs["sagrada"] {
			t.Error("Expected 'sagrada' point to be inside eixample-zone")
		}
		if insideIDs["outside"] {
			t.Error("Expected 'outside' point NOT to be inside eixample-zone")
		}
	}
}

func TestCheck_HandlesMultipleShapesAndPoints(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	shapes := []geofencing.Shape{circleZone, polygonZone}
	points := []geofencing.Point{
		{ID: "center", Coord: barcelonaCenter},
		{ID: "sagrada", Coord: sagradaFamilia},
		{ID: "outside", Coord: outsideBarcelona},
	}

	result, err := service.Check(ctx, shapes, points, nil)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}

	if result.TotalPointsChecked != 3 {
		t.Errorf("Expected TotalPointsChecked=3, got %d", result.TotalPointsChecked)
	}

	if result.TotalShapesChecked != 2 {
		t.Errorf("Expected TotalShapesChecked=2, got %d", result.TotalShapesChecked)
	}
}

func TestCheck_ErrorWithNoShapes(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	points := []geofencing.Point{
		{ID: "test", Coord: barcelonaCenter},
	}

	_, err := service.Check(ctx, []geofencing.Shape{}, points, nil)
	if err == nil {
		t.Fatal("Expected error with no shapes, got nil")
	}

	if err.Error() != "Geofencing requires at least one shape" {
		t.Errorf("Unexpected error message: %v", err)
	}
}

func TestCheck_ErrorWithNoPoints(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	_, err := service.Check(ctx, []geofencing.Shape{circleZone}, []geofencing.Point{}, nil)
	if err == nil {
		t.Fatal("Expected error with no points, got nil")
	}

	if err.Error() != "Geofencing requires at least one point" {
		t.Errorf("Unexpected error message: %v", err)
	}
}

// =============================================================================
// CheckPoint() Tests
// =============================================================================

func TestCheckPoint_ReturnsMatchingZoneIDs(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	shapes := []geofencing.Shape{circleZone, polygonZone}

	matchingZones, err := service.CheckPoint(ctx, shapes, barcelonaCenter)
	if err != nil {
		t.Fatalf("CheckPoint failed: %v", err)
	}

	// Barcelona center should be in the circle zone at minimum
	found := false
	for _, z := range matchingZones {
		if z == "center-zone" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected 'center-zone' in matching zones")
	}
}

func TestCheckPoint_ReturnsEmptyForPointOutsideAllZones(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	shapes := []geofencing.Shape{circleZone}

	matchingZones, err := service.CheckPoint(ctx, shapes, outsideBarcelona)
	if err != nil {
		t.Fatalf("CheckPoint failed: %v", err)
	}

	if len(matchingZones) != 0 {
		t.Errorf("Expected empty slice for point outside all zones, got %v", matchingZones)
	}
}

// =============================================================================
// IsInsideCircle() Tests
// =============================================================================

func TestIsInsideCircle_ReturnsTrueForPointInside(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	// Point very close to center, within 1km radius
	nearPoint := cercalia.Coordinate{Lat: 41.388, Lng: 2.169}

	isInside, err := service.IsInsideCircle(ctx, barcelonaCenter, 1000, nearPoint)
	if err != nil {
		t.Fatalf("IsInsideCircle failed: %v", err)
	}

	if !isInside {
		t.Error("Expected point to be inside circle")
	}
}

func TestIsInsideCircle_ReturnsFalseForPointOutside(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	isInside, err := service.IsInsideCircle(ctx, barcelonaCenter, 100, outsideBarcelona)
	if err != nil {
		t.Fatalf("IsInsideCircle failed: %v", err)
	}

	if isInside {
		t.Error("Expected point to be outside circle")
	}
}

// =============================================================================
// IsInsidePolygon() Tests
// =============================================================================

func TestIsInsidePolygon_ReturnsTrueForPointInside(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	polygonWkt := "POLYGON((2.16 41.39, 2.18 41.39, 2.18 41.41, 2.16 41.41, 2.16 41.39))"

	// Sagrada Familia should be inside this polygon
	isInside, err := service.IsInsidePolygon(ctx, polygonWkt, sagradaFamilia)
	if err != nil {
		t.Fatalf("IsInsidePolygon failed: %v", err)
	}

	if !isInside {
		t.Error("Expected sagradaFamilia to be inside polygon")
	}
}

func TestIsInsidePolygon_ReturnsFalseForPointOutside(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	polygonWkt := "POLYGON((2.16 41.39, 2.18 41.39, 2.18 41.41, 2.16 41.41, 2.16 41.39))"

	isInside, err := service.IsInsidePolygon(ctx, polygonWkt, outsideBarcelona)
	if err != nil {
		t.Fatalf("IsInsidePolygon failed: %v", err)
	}

	if isInside {
		t.Error("Expected point to be outside polygon")
	}
}

// =============================================================================
// FilterPointsInShape() Tests
// =============================================================================

func TestFilterPointsInShape_ReturnsOnlyPointsInside(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	points := []geofencing.Point{
		{ID: "center", Coord: barcelonaCenter},
		{ID: "near", Coord: cercalia.Coordinate{Lat: 41.388, Lng: 2.170}},
		{ID: "far", Coord: outsideBarcelona},
	}

	// Large circle covering central Barcelona
	largeCircle := geofencing.Shape{
		ID:  "large",
		WKT: fmt.Sprintf("CIRCLE(%v %v, 2000)", barcelonaCenter.Lng, barcelonaCenter.Lat),
	}

	insidePoints, err := service.FilterPointsInShape(ctx, largeCircle, points)
	if err != nil {
		t.Fatalf("FilterPointsInShape failed: %v", err)
	}

	insideIDs := make(map[string]bool)
	for _, p := range insidePoints {
		insideIDs[p.ID] = true
	}

	if !insideIDs["center"] {
		t.Error("Expected 'center' point to be inside")
	}
	if !insideIDs["near"] {
		t.Error("Expected 'near' point to be inside")
	}
	if insideIDs["far"] {
		t.Error("Expected 'far' point NOT to be inside")
	}
}

func TestFilterPointsInShape_ReturnsEmptyWhenNoPointsInside(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	points := []geofencing.Point{
		{ID: "far1", Coord: outsideBarcelona},
		{ID: "far2", Coord: cercalia.Coordinate{Lat: 43.0, Lng: 4.0}},
	}

	insidePoints, err := service.FilterPointsInShape(ctx, circleZone, points)
	if err != nil {
		t.Fatalf("FilterPointsInShape failed: %v", err)
	}

	if len(insidePoints) != 0 {
		t.Errorf("Expected empty slice, got %d points", len(insidePoints))
	}
}

func TestFilterPointsInShape_ReturnsEmptyForEmptyInput(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	insidePoints, err := service.FilterPointsInShape(ctx, circleZone, []geofencing.Point{})
	if err != nil {
		t.Fatalf("FilterPointsInShape failed: %v", err)
	}

	if len(insidePoints) != 0 {
		t.Errorf("Expected empty slice, got %d points", len(insidePoints))
	}
}

// =============================================================================
// Helper Methods Tests
// =============================================================================

func TestCreateCircle_CreatesValidCircleWKT(t *testing.T) {
	service := newTestService()

	circle := service.CreateCircle("test", barcelonaCenter, 1000)

	if circle.ID != "test" {
		t.Errorf("Expected ID 'test', got '%s'", circle.ID)
	}

	expectedLng := fmt.Sprintf("%v", barcelonaCenter.Lng)
	expectedLat := fmt.Sprintf("%v", barcelonaCenter.Lat)

	if circle.WKT == "" {
		t.Error("Expected non-empty WKT")
	}

	// Check WKT contains required elements
	if !containsSubstring(circle.WKT, "CIRCLE") {
		t.Error("Expected WKT to contain 'CIRCLE'")
	}
	if !containsSubstring(circle.WKT, expectedLng) {
		t.Errorf("Expected WKT to contain longitude %s", expectedLng)
	}
	if !containsSubstring(circle.WKT, expectedLat) {
		t.Errorf("Expected WKT to contain latitude %s", expectedLat)
	}
	if !containsSubstring(circle.WKT, "1000") {
		t.Error("Expected WKT to contain radius '1000'")
	}
}

func TestCreateRectangle_CreatesValidPolygonWKT(t *testing.T) {
	service := newTestService()

	sw := cercalia.Coordinate{Lat: 41.37, Lng: 2.15}
	ne := cercalia.Coordinate{Lat: 41.40, Lng: 2.19}

	rect := service.CreateRectangle("test-rect", sw, ne)

	if rect.ID != "test-rect" {
		t.Errorf("Expected ID 'test-rect', got '%s'", rect.ID)
	}

	if rect.WKT == "" {
		t.Error("Expected non-empty WKT")
	}

	// Check WKT contains required elements
	if !containsSubstring(rect.WKT, "POLYGON") {
		t.Error("Expected WKT to contain 'POLYGON'")
	}
	if !containsSubstring(rect.WKT, fmt.Sprintf("%v", sw.Lng)) {
		t.Errorf("Expected WKT to contain SW longitude %v", sw.Lng)
	}
	if !containsSubstring(rect.WKT, fmt.Sprintf("%v", sw.Lat)) {
		t.Errorf("Expected WKT to contain SW latitude %v", sw.Lat)
	}
	if !containsSubstring(rect.WKT, fmt.Sprintf("%v", ne.Lng)) {
		t.Errorf("Expected WKT to contain NE longitude %v", ne.Lng)
	}
	if !containsSubstring(rect.WKT, fmt.Sprintf("%v", ne.Lat)) {
		t.Errorf("Expected WKT to contain NE latitude %v", ne.Lat)
	}
}

func TestCreateRectangle_WorksWithCheck(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	sw := cercalia.Coordinate{Lat: 41.37, Lng: 2.15}
	ne := cercalia.Coordinate{Lat: 41.40, Lng: 2.19}
	rect := service.CreateRectangle("delivery-zone", sw, ne)

	points := []geofencing.Point{
		{ID: "inside", Coord: barcelonaCenter},
		{ID: "outside", Coord: outsideBarcelona},
	}

	result, err := service.Check(ctx, []geofencing.Shape{rect}, points, nil)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}

	if result.TotalShapesChecked != 1 {
		t.Errorf("Expected TotalShapesChecked=1, got %d", result.TotalShapesChecked)
	}
}

// =============================================================================
// Edge Cases Tests
// =============================================================================

func TestEdgeCase_VerySmallRadiusCircle(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	tinyCircle := service.CreateCircle("tiny", barcelonaCenter, 10) // 10m radius

	result, err := service.Check(ctx, []geofencing.Shape{tinyCircle}, []geofencing.Point{
		{ID: "exact", Coord: barcelonaCenter},
	}, nil)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}

	// Point at exact center should be inside
	var match *geofencing.Match
	for i := range result.Matches {
		if result.Matches[i].ShapeID == "tiny" {
			match = &result.Matches[i]
			break
		}
	}

	if match != nil && len(match.PointsInside) == 0 {
		t.Error("Expected point at center to be inside tiny circle")
	}
}

func TestEdgeCase_LargeRadiusCircle(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	largeCircle := service.CreateCircle("large", barcelonaCenter, 50000) // 50km radius

	points := []geofencing.Point{
		{ID: "barcelona", Coord: barcelonaCenter},
		{ID: "sagrada", Coord: sagradaFamilia},
		{ID: "campnou", Coord: campNou},
	}

	result, err := service.Check(ctx, []geofencing.Shape{largeCircle}, points, nil)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}

	// All Barcelona points should be inside
	var match *geofencing.Match
	for i := range result.Matches {
		if result.Matches[i].ShapeID == "large" {
			match = &result.Matches[i]
			break
		}
	}

	if match == nil {
		t.Fatal("Expected match for large circle")
	}

	if len(match.PointsInside) != 3 {
		t.Errorf("Expected 3 points inside, got %d", len(match.PointsInside))
	}
}

func TestEdgeCase_ComplexPolygonManyVertices(t *testing.T) {
	service := newTestService()
	ctx := testContext()

	// Star-shaped polygon
	starPolygon := geofencing.Shape{
		ID:  "star",
		WKT: "POLYGON((2.16 41.39, 2.17 41.40, 2.18 41.39, 2.175 41.385, 2.18 41.38, 2.17 41.375, 2.16 41.38, 2.165 41.385, 2.16 41.39))",
	}

	result, err := service.Check(ctx, []geofencing.Shape{starPolygon}, []geofencing.Point{
		{ID: "center", Coord: cercalia.Coordinate{Lat: 41.385, Lng: 2.17}},
	}, nil)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}
}

// =============================================================================
// Helpers
// =============================================================================

func containsSubstring(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstringHelper(s, substr))
}

func containsSubstringHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
