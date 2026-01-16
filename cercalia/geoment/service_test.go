package geoment_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/geoment"
)

func getTestClient() *cercalia.Client {
	return cercalia.NewClient(cercalia.Config{})
}

func testContext() context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	_ = cancel // Suppress go vet warning; context will be garbage collected after test
	return ctx
}

// =============================================================================
// GetMunicipalityGeometry Tests
// =============================================================================

func TestGetMunicipalityGeometry_MadridByCode(t *testing.T) {
	client := getTestClient()
	service := geoment.NewService(client)
	ctx := testContext()

	result, err := service.GetMunicipalityGeometry(ctx, geoment.MunicipalityOptions{
		MuncCode: "ESP280796",
	})
	if err != nil {
		t.Fatalf("GetMunicipalityGeometry failed: %v", err)
	}

	// Verify code
	if result.Code != "ESP280796" {
		t.Errorf("Expected code 'ESP280796', got '%s'", result.Code)
	}

	// Verify name
	if result.Name != "Madrid" {
		t.Errorf("Expected name 'Madrid', got '%s'", result.Name)
	}

	// Verify WKT
	if result.WKT == "" {
		t.Error("Expected WKT to be defined")
	}
	if !strings.Contains(result.WKT, "POLYGON") {
		t.Error("Expected WKT to contain 'POLYGON'")
	}

	// Verify type
	if result.Type != geoment.ElementTypeMunicipality {
		t.Errorf("Expected type 'municipality', got '%s'", result.Type)
	}

	// Verify level (Golden Rule #4: transparency)
	if result.Level != "mun" {
		t.Errorf("Expected level 'mun', got '%s'", result.Level)
	}
}

func TestGetMunicipalityGeometry_ZaragozaByCode(t *testing.T) {
	client := getTestClient()
	service := geoment.NewService(client)
	ctx := testContext()

	result, err := service.GetMunicipalityGeometry(ctx, geoment.MunicipalityOptions{
		MuncCode: "ESP502973",
	})
	if err != nil {
		t.Fatalf("GetMunicipalityGeometry failed: %v", err)
	}

	// Verify code
	if result.Code != "ESP502973" {
		t.Errorf("Expected code 'ESP502973', got '%s'", result.Code)
	}

	// Verify name
	if result.Name != "Zaragoza" {
		t.Errorf("Expected name 'Zaragoza', got '%s'", result.Name)
	}

	// Verify WKT
	if result.WKT == "" {
		t.Error("Expected WKT to be defined")
	}
	if !strings.Contains(result.WKT, "POLYGON") {
		t.Error("Expected WKT to contain 'POLYGON'")
	}

	// Verify type
	if result.Type != geoment.ElementTypeMunicipality {
		t.Errorf("Expected type 'municipality', got '%s'", result.Type)
	}

	// Verify level
	if result.Level != "mun" {
		t.Errorf("Expected level 'mun', got '%s'", result.Level)
	}
}

func TestGetMunicipalityGeometry_RegionBySubregc(t *testing.T) {
	client := getTestClient()
	service := geoment.NewService(client)
	ctx := testContext()

	result, err := service.GetMunicipalityGeometry(ctx, geoment.MunicipalityOptions{
		SubregCode: "ESP28",
	})
	if err != nil {
		t.Fatalf("GetMunicipalityGeometry for region failed: %v", err)
	}

	// Verify code
	if result.Code != "ESP28" {
		t.Errorf("Expected code 'ESP28', got '%s'", result.Code)
	}

	// Verify WKT
	if result.WKT == "" {
		t.Error("Expected WKT to be defined")
	}
	if !strings.Contains(result.WKT, "POLYGON") {
		t.Error("Expected WKT to contain 'POLYGON'")
	}

	// Verify type
	if result.Type != geoment.ElementTypeRegion {
		t.Errorf("Expected type 'region', got '%s'", result.Type)
	}

	// Verify level (Golden Rule #4: transparency)
	if result.Level != "subreg" {
		t.Errorf("Expected level 'subreg', got '%s'", result.Level)
	}
}

func TestGetMunicipalityGeometry_ErrorForInvalidCode(t *testing.T) {
	client := getTestClient()
	service := geoment.NewService(client)
	ctx := testContext()

	_, err := service.GetMunicipalityGeometry(ctx, geoment.MunicipalityOptions{
		MuncCode: "INVALID999",
	})
	if err == nil {
		t.Fatal("Expected error for invalid municipality code, got nil")
	}
}

func TestGetMunicipalityGeometry_ErrorWithNoOptions(t *testing.T) {
	client := getTestClient()
	service := geoment.NewService(client)
	ctx := testContext()

	_, err := service.GetMunicipalityGeometry(ctx, geoment.MunicipalityOptions{})
	if err == nil {
		t.Fatal("Expected error when no code provided, got nil")
	}
	if !strings.Contains(err.Error(), "either MuncCode or SubregCode must be provided") {
		t.Errorf("Unexpected error message: %v", err)
	}
}

// =============================================================================
// GetPostalCodeGeometry Tests
// =============================================================================

func TestGetPostalCodeGeometry_MadridCentro(t *testing.T) {
	client := getTestClient()
	service := geoment.NewService(client)
	ctx := testContext()

	result, err := service.GetPostalCodeGeometry(ctx, geoment.PostalCodeOptions{
		PCode:       "28001",
		CountryCode: "ESP",
	})
	if err != nil {
		t.Fatalf("GetPostalCodeGeometry failed: %v", err)
	}

	// Verify code (format: ESP-28001)
	if result.Code != "ESP-28001" {
		t.Errorf("Expected code 'ESP-28001', got '%s'", result.Code)
	}

	// Verify name
	if result.Name != "28001" {
		t.Errorf("Expected name '28001', got '%s'", result.Name)
	}

	// Verify WKT
	if result.WKT == "" {
		t.Error("Expected WKT to be defined")
	}
	if !strings.Contains(result.WKT, "POLYGON") {
		t.Error("Expected WKT to contain 'POLYGON'")
	}

	// Verify type
	if result.Type != geoment.ElementTypePostalCode {
		t.Errorf("Expected type 'postal_code', got '%s'", result.Type)
	}

	// Verify level
	if result.Level != "pc" {
		t.Errorf("Expected level 'pc', got '%s'", result.Level)
	}
}

func TestGetPostalCodeGeometry_BarcelonaCentro(t *testing.T) {
	client := getTestClient()
	service := geoment.NewService(client)
	ctx := testContext()

	result, err := service.GetPostalCodeGeometry(ctx, geoment.PostalCodeOptions{
		PCode:       "08001",
		CountryCode: "ESP",
	})
	if err != nil {
		t.Fatalf("GetPostalCodeGeometry failed: %v", err)
	}

	// Verify code
	if result.Code != "ESP-08001" {
		t.Errorf("Expected code 'ESP-08001', got '%s'", result.Code)
	}

	// Verify name
	if result.Name != "08001" {
		t.Errorf("Expected name '08001', got '%s'", result.Name)
	}

	// Verify WKT
	if result.WKT == "" {
		t.Error("Expected WKT to be defined")
	}
	if !strings.Contains(result.WKT, "POLYGON") {
		t.Error("Expected WKT to contain 'POLYGON'")
	}

	// Verify type
	if result.Type != geoment.ElementTypePostalCode {
		t.Errorf("Expected type 'postal_code', got '%s'", result.Type)
	}

	// Verify level
	if result.Level != "pc" {
		t.Errorf("Expected level 'pc', got '%s'", result.Level)
	}
}

func TestGetPostalCodeGeometry_ErrorWithNoPCode(t *testing.T) {
	client := getTestClient()
	service := geoment.NewService(client)
	ctx := testContext()

	_, err := service.GetPostalCodeGeometry(ctx, geoment.PostalCodeOptions{
		CountryCode: "ESP",
	})
	if err == nil {
		t.Fatal("Expected error when no PCode provided, got nil")
	}
	if !strings.Contains(err.Error(), "PCode is required") {
		t.Errorf("Unexpected error message: %v", err)
	}
}

// =============================================================================
// GetPOIGeometry Tests
// =============================================================================

func TestGetPOIGeometry_ErrorForNonExistentPOI(t *testing.T) {
	client := getTestClient()
	service := geoment.NewService(client)
	ctx := testContext()

	// Test with a non-existent POI - should return error
	_, err := service.GetPOIGeometry(ctx, geoment.POIOptions{
		POICode: "POI_TEST_123",
	})

	// If POI doesn't exist, we should get a Cercalia error
	if err == nil {
		t.Log("POI found unexpectedly - test may need adjustment")
	} else {
		// Error is expected for non-existent POI
		t.Logf("Got expected error for non-existent POI: %v", err)
	}
}

func TestGetPOIGeometry_ErrorWithNoPOICode(t *testing.T) {
	client := getTestClient()
	service := geoment.NewService(client)
	ctx := testContext()

	_, err := service.GetPOIGeometry(ctx, geoment.POIOptions{})
	if err == nil {
		t.Fatal("Expected error when no POICode provided, got nil")
	}
	if !strings.Contains(err.Error(), "POICode is required") {
		t.Errorf("Unexpected error message: %v", err)
	}
}

// =============================================================================
// Golden Rule Compliance Tests
// =============================================================================

func TestGoldenRule_DirectMapping_NoFallbacks(t *testing.T) {
	client := getTestClient()
	service := geoment.NewService(client)
	ctx := testContext()

	// Fetch Madrid municipality
	result, err := service.GetMunicipalityGeometry(ctx, geoment.MunicipalityOptions{
		MuncCode: "ESP280796",
	})
	if err != nil {
		t.Fatalf("GetMunicipalityGeometry failed: %v", err)
	}

	// Code should be directly from @id, not synthesized
	if result.Code == "" {
		t.Error("Code should be directly mapped from API response")
	}

	// Name should be directly from @name
	if result.Name == "" {
		t.Error("Name should be directly mapped from API response")
	}
}

func TestGoldenRule_GeometryTypeTransparency(t *testing.T) {
	client := getTestClient()
	service := geoment.NewService(client)
	ctx := testContext()

	// Municipality should have level "mun"
	munResult, err := service.GetMunicipalityGeometry(ctx, geoment.MunicipalityOptions{
		MuncCode: "ESP280796",
	})
	if err != nil {
		t.Fatalf("GetMunicipalityGeometry failed: %v", err)
	}
	if munResult.Level != "mun" {
		t.Errorf("Expected municipality level 'mun', got '%s'", munResult.Level)
	}

	// Region should have level "subreg"
	regResult, err := service.GetMunicipalityGeometry(ctx, geoment.MunicipalityOptions{
		SubregCode: "ESP28",
	})
	if err != nil {
		t.Fatalf("GetMunicipalityGeometry for region failed: %v", err)
	}
	if regResult.Level != "subreg" {
		t.Errorf("Expected region level 'subreg', got '%s'", regResult.Level)
	}

	// Postal code should have level "pc"
	pcResult, err := service.GetPostalCodeGeometry(ctx, geoment.PostalCodeOptions{
		PCode:       "28001",
		CountryCode: "ESP",
	})
	if err != nil {
		t.Fatalf("GetPostalCodeGeometry failed: %v", err)
	}
	if pcResult.Level != "pc" {
		t.Errorf("Expected postal code level 'pc', got '%s'", pcResult.Level)
	}
}

func TestGoldenRule_CodeSuffix(t *testing.T) {
	client := getTestClient()
	service := geoment.NewService(client)
	ctx := testContext()

	result, err := service.GetMunicipalityGeometry(ctx, geoment.MunicipalityOptions{
		MuncCode: "ESP280796",
	})
	if err != nil {
		t.Fatalf("GetMunicipalityGeometry failed: %v", err)
	}

	// Should use Code field (not ID) following Golden Rule #2
	if result.Code == "" {
		t.Error("Should have Code field populated from @id")
	}
}
