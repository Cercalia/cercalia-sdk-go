package staticmaps_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/staticmaps"
)

func getTestClient() *cercalia.Client {
	apiKey := os.Getenv("CERCALIA_API_KEY")
	return cercalia.NewClient(cercalia.Config{APIKey: apiKey})
}

func testContext() context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	_ = cancel // Suppress go vet warning; context will be garbage collected after test
	return ctx
}

// =============================================================================
// Basic Map Generation Tests
// =============================================================================

func TestGenerateCityMap_Girona(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	result, err := service.GenerateCityMap(ctx, "girona", "ESP", 350, 250)
	if err != nil {
		t.Fatalf("GenerateCityMap failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Error("Expected ImageURL to be defined")
	}
	if !strings.Contains(result.ImageURL, "lb.cercalia.com") {
		t.Error("Expected ImageURL to contain 'lb.cercalia.com'")
	}
	if !strings.Contains(result.ImageURL, "/MapesNG/Cercalia/map/") {
		t.Error("Expected ImageURL to contain '/MapesNG/Cercalia/map/'")
	}
	if result.Width != 350 {
		t.Errorf("Expected Width=350, got %d", result.Width)
	}
	if result.Height != 250 {
		t.Errorf("Expected Height=250, got %d", result.Height)
	}
	if result.Format == "" {
		t.Error("Expected Format to be defined")
	}
	if result.Center == nil {
		t.Error("Expected Center to be defined")
	}
	if result.Label == "" {
		t.Error("Expected Label to be defined")
	}
}

func TestGenerateCityMap_Barcelona(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	result, err := service.GenerateCityMap(ctx, "Barcelona", "ESP", 500, 400)
	if err != nil {
		t.Fatalf("GenerateCityMap failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Error("Expected ImageURL to be defined")
	}
	if result.Center == nil {
		t.Fatal("Expected Center to be defined")
	}
	if result.Center.Lat <= 41 {
		t.Errorf("Expected Center.Lat > 41, got %v", result.Center.Lat)
	}
	if result.Center.Lng <= 2 {
		t.Errorf("Expected Center.Lng > 2, got %v", result.Center.Lng)
	}
}

func TestGenerateCityMap_Madrid(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	result, err := service.GenerateCityMap(ctx, "Madrid", "ESP", 500, 400)
	if err != nil {
		t.Fatalf("GenerateCityMap failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Error("Expected ImageURL to be defined")
	}
	if result.Center == nil {
		t.Fatal("Expected Center to be defined")
	}
}

// =============================================================================
// Shape Rendering Tests
// =============================================================================

func TestGenerateMap_WithCircleAndPolyline(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	extent := staticmaps.Extent{
		UpperLeft:  cercalia.Coordinate{Lat: 41.439132726, Lng: 2.003108336},
		LowerRight: cercalia.Coordinate{Lat: 41.390497829, Lng: 2.197135455},
	}

	alpha128 := 128
	circle := staticmaps.Circle{
		BaseShape: staticmaps.BaseShape{
			OutlineColor: staticmaps.RGBAColor{R: 255, G: 0, B: 0, A: &alpha128},
			OutlineSize:  2,
			FillColor:    staticmaps.RGBAColor{R: 0, G: 255, B: 0, A: &alpha128},
		},
		Center: cercalia.Coordinate{Lat: 41.439132726, Lng: 2.003108336},
		Radius: 2000,
	}

	polyline := staticmaps.Polyline{
		BaseShape: staticmaps.BaseShape{
			OutlineColor: staticmaps.RGBAColor{R: 255, G: 0, B: 0},
			OutlineSize:  2,
			FillColor:    staticmaps.RGBAColor{R: 255, G: 0, B: 0},
		},
		Coordinates: []cercalia.Coordinate{
			{Lat: 41.401902461, Lng: 2.142455003},
			{Lat: 41.404628181, Lng: 2.155965665},
			{Lat: 41.433339308, Lng: 2.179860852},
		},
	}

	labelOp := 0
	result, err := service.GenerateMap(ctx, staticmaps.Options{
		Width:            400,
		Height:           300,
		LabelOp:          &labelOp,
		CoordinateSystem: "gdd",
		Extent:           &extent,
		Shapes:           []staticmaps.Shape{circle, polyline},
	})
	if err != nil {
		t.Fatalf("GenerateMap failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Error("Expected ImageURL to be defined")
	}
	if !strings.Contains(result.ImageURL, "lb.cercalia.com") {
		t.Error("Expected ImageURL to contain 'lb.cercalia.com'")
	}
	if result.Width != 400 {
		t.Errorf("Expected Width=400, got %d", result.Width)
	}
	if result.Height != 300 {
		t.Errorf("Expected Height=300, got %d", result.Height)
	}
}

func TestGenerateMap_WithRectangleAndCircle(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	alpha128 := 128
	rectangle := staticmaps.Rectangle{
		BaseShape: staticmaps.BaseShape{
			OutlineColor: staticmaps.RGBAColor{R: 255, G: 0, B: 0},
			OutlineSize:  3,
			FillColor:    staticmaps.RGBAColor{R: 0, G: 255, B: 0, A: &alpha128},
		},
		UpperLeft:  cercalia.Coordinate{Lat: 41.98, Lng: 2.82},
		LowerRight: cercalia.Coordinate{Lat: 41.96, Lng: 2.84},
	}

	circle := staticmaps.Circle{
		BaseShape: staticmaps.BaseShape{
			OutlineColor: staticmaps.RGBAColor{R: 255, G: 0, B: 0, A: &alpha128},
			OutlineSize:  10,
			FillColor:    staticmaps.RGBAColor{R: 0, G: 255, B: 0, A: &alpha128},
		},
		Center: cercalia.Coordinate{Lat: 41.96, Lng: 2.84},
		Radius: 1000,
	}

	result, err := service.GenerateMap(ctx, staticmaps.Options{
		CityName: "Girona",
		Shapes:   []staticmaps.Shape{rectangle, circle},
	})
	if err != nil {
		t.Fatalf("GenerateMap failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Error("Expected ImageURL to be defined")
	}
	if !strings.Contains(result.ImageURL, "lb.cercalia.com") {
		t.Error("Expected ImageURL to contain 'lb.cercalia.com'")
	}
}

func TestGenerateMapWithCircle(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	alpha200 := 200
	alpha100 := 100
	result, err := service.GenerateMapWithCircle(
		ctx,
		cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734},
		2000,
		&staticmaps.ShapeStyle{
			OutlineColor: &staticmaps.RGBAColor{R: 0, G: 0, B: 255, A: &alpha200},
			OutlineSize:  3,
			FillColor:    &staticmaps.RGBAColor{R: 0, G: 100, B: 255, A: &alpha100},
		},
		400, 300,
	)
	if err != nil {
		t.Fatalf("GenerateMapWithCircle failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Error("Expected ImageURL to be defined")
	}
}

func TestGenerateMapWithPolyline(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	result, err := service.GenerateMapWithPolyline(
		ctx,
		[]cercalia.Coordinate{
			{Lat: 41.3851, Lng: 2.1734},
			{Lat: 41.4034, Lng: 2.1741},
			{Lat: 41.4100, Lng: 2.1900},
		},
		&staticmaps.ShapeStyle{
			OutlineColor: &staticmaps.RGBAColor{R: 255, G: 100, B: 0},
			OutlineSize:  3,
		},
		400, 300,
	)
	if err != nil {
		t.Fatalf("GenerateMapWithPolyline failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Error("Expected ImageURL to be defined")
	}
}

func TestGenerateMapWithLine(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	result, err := service.GenerateMapWithLine(
		ctx,
		cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734},
		cercalia.Coordinate{Lat: 41.4034, Lng: 2.1741},
		&staticmaps.ShapeStyle{
			OutlineColor: &staticmaps.RGBAColor{R: 0, G: 255, B: 0},
			OutlineSize:  5,
		},
		400, 300,
	)
	if err != nil {
		t.Fatalf("GenerateMapWithLine failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Error("Expected ImageURL to be defined")
	}
}

// =============================================================================
// Markers Tests
// =============================================================================

func TestGenerateMapWithMarkers(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	icon1 := 1
	icon2 := 2
	markers := []staticmaps.Marker{
		{Coord: cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734}, Icon: &icon1},
		{Coord: cercalia.Coordinate{Lat: 41.4034, Lng: 2.1741}, Icon: &icon2},
	}

	result, err := service.GenerateMapWithMarkers(ctx, markers, 400, 300)
	if err != nil {
		t.Fatalf("GenerateMapWithMarkers failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Error("Expected ImageURL to be defined")
	}
}

func TestGenerateMapWithSingleMarker(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	icon1 := 1
	markers := []staticmaps.Marker{
		{Coord: cercalia.Coordinate{Lat: 40.4168, Lng: -3.7038}, Icon: &icon1},
	}

	result, err := service.GenerateMapWithMarkers(ctx, markers, 400, 300)
	if err != nil {
		t.Fatalf("GenerateMapWithMarkers failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Error("Expected ImageURL to be defined")
	}
}

// =============================================================================
// Image Download Tests
// =============================================================================

func TestDownloadImage(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	result, err := service.GenerateCityMap(ctx, "Madrid", "ESP", 200, 150)
	if err != nil {
		t.Fatalf("GenerateCityMap failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Fatal("Expected ImageURL to be defined")
	}

	imageBuffer, err := service.DownloadImage(ctx, result.ImageURL)
	if err != nil {
		t.Fatalf("DownloadImage failed: %v", err)
	}

	if len(imageBuffer) == 0 {
		t.Error("Expected image buffer to have content")
	}
}

func TestGenerateMapAsImage(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	result, err := service.GenerateMapAsImage(ctx, staticmaps.Options{
		CityName:    "Valencia",
		CountryCode: "ESP",
		Width:       200,
		Height:      150,
	})
	if err != nil {
		t.Fatalf("GenerateMapAsImage failed: %v", err)
	}

	if len(result.ImageData) == 0 {
		t.Error("Expected ImageData to have content")
	}
}

// =============================================================================
// Multiple Cities Tests
// =============================================================================

func TestGenerateMapsForDifferentCities(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	cities := []string{"Sevilla", "Bilbao", "Zaragoza"}

	for _, city := range cities {
		result, err := service.GenerateCityMap(ctx, city, "ESP", 350, 250)
		if err != nil {
			t.Errorf("GenerateCityMap for %s failed: %v", city, err)
			continue
		}

		if result.ImageURL == "" {
			t.Errorf("Expected ImageURL for %s to be defined", city)
		}
		if result.Label == "" {
			t.Errorf("Expected Label for %s to be defined", city)
		}
	}
}

// =============================================================================
// Dimensions Tests
// =============================================================================

func TestRespectCustomDimensions(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	result, err := service.GenerateCityMap(ctx, "Barcelona", "ESP", 800, 600)
	if err != nil {
		t.Fatalf("GenerateCityMap failed: %v", err)
	}

	if result.Width != 800 {
		t.Errorf("Expected Width=800, got %d", result.Width)
	}
	if result.Height != 600 {
		t.Errorf("Expected Height=600, got %d", result.Height)
	}
}

func TestHandleSmallDimensions(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	result, err := service.GenerateCityMap(ctx, "Madrid", "ESP", 200, 150)
	if err != nil {
		t.Fatalf("GenerateCityMap failed: %v", err)
	}

	if result.Width != 200 {
		t.Errorf("Expected Width=200, got %d", result.Width)
	}
	if result.Height != 150 {
		t.Errorf("Expected Height=150, got %d", result.Height)
	}
}

// =============================================================================
// Helper Methods Tests
// =============================================================================

func TestGenerateMapWithRectangle(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	alpha128 := 128
	result, err := service.GenerateMapWithRectangle(
		ctx,
		cercalia.Coordinate{Lat: 41.98, Lng: 2.82},
		cercalia.Coordinate{Lat: 41.96, Lng: 2.84},
		&staticmaps.ShapeStyle{
			OutlineColor: &staticmaps.RGBAColor{R: 255, G: 0, B: 0},
			OutlineSize:  3,
			FillColor:    &staticmaps.RGBAColor{R: 0, G: 255, B: 0, A: &alpha128},
		},
		"Girona",
		0, 0,
	)
	if err != nil {
		t.Fatalf("GenerateMapWithRectangle failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Error("Expected ImageURL to be defined")
	}
}

func TestGenerateMapWithLabel(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	result, err := service.GenerateMapWithLabel(
		ctx,
		cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734},
		"Barcelona",
		nil,
		0, 0,
	)
	if err != nil {
		t.Fatalf("GenerateMapWithLabel failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Error("Expected ImageURL to be defined")
	}
}

func TestGenerateMapWithSector(t *testing.T) {
	client := getTestClient()
	service := staticmaps.NewService(client)
	ctx := testContext()

	result, err := service.GenerateMapWithSector(
		ctx,
		cercalia.Coordinate{Lat: 41.3851, Lng: 2.1734},
		500,  // inner radius
		1000, // outer radius
		0,    // start angle
		90,   // end angle
		nil,
		0, 0,
	)
	if err != nil {
		t.Fatalf("GenerateMapWithSector failed: %v", err)
	}

	if result.ImageURL == "" {
		t.Error("Expected ImageURL to be defined")
	}
}
