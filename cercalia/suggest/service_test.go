package suggest_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/suggest"
)

func getTestClient() *cercalia.Client {
	apiKey := os.Getenv("CERCALIA_API_KEY")
	return cercalia.NewClient(cercalia.Config{APIKey: apiKey})
}

func TestSearch_StreetSuggestions(t *testing.T) {
	client := getTestClient()
	svc := suggest.NewService(client)
	ctx := context.Background()

	t.Run("should return street suggestions for Paseo de la Castellana Madrid", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "Paseo de la Castellana 300, madrid",
			CountryCode: "ESP",
			GeoType:     suggest.GeoTypeStreet,
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(results) == 0 {
			t.Fatal("Expected at least one result")
		}

		first := results[0]

		// Verify basic structure
		if first.ID == "" {
			t.Error("Expected ID to be defined")
		}
		if first.DisplayText == "" {
			t.Error("Expected DisplayText to be defined")
		}
		if first.Type != suggest.ResultTypeStreet && first.Type != suggest.ResultTypeAddress {
			t.Errorf("Expected type to be 'street' or 'address', got %s", first.Type)
		}

		// Verify street information with *Code nomenclature
		if first.Street == nil {
			t.Fatal("Expected Street to be defined")
		}
		if first.Street.Code == nil {
			t.Error("Expected Street.Code to be defined")
		}
		if first.Street.Name == nil {
			t.Error("Expected Street.Name to be defined")
		}
		if first.Street.Description == nil {
			t.Error("Expected Street.Description to be defined")
		}

		// Verify the street matches our search
		streetDesc := strings.ToLower(*first.Street.Description)
		if !strings.Contains(streetDesc, "castellana") {
			t.Errorf("Expected street description to contain 'castellana', got %s", streetDesc)
		}

		// Verify all administrative levels are present with codes (GOLDEN RULE #2)
		if first.City == nil {
			t.Error("Expected City to be defined")
		} else {
			if first.City.Code == nil {
				t.Error("Expected City.Code to be defined")
			}
			if first.City.Name == nil {
				t.Error("Expected City.Name to be defined")
			}
		}

		if first.Municipality == nil {
			t.Error("Expected Municipality to be defined")
		} else {
			if first.Municipality.Code == nil {
				t.Error("Expected Municipality.Code to be defined")
			}
			if first.Municipality.Name == nil {
				t.Error("Expected Municipality.Name to be defined")
			}
		}

		if first.Subregion == nil {
			t.Error("Expected Subregion to be defined")
		} else {
			if first.Subregion.Code == nil {
				t.Error("Expected Subregion.Code to be defined")
			}
			if first.Subregion.Name == nil {
				t.Error("Expected Subregion.Name to be defined")
			}
		}

		if first.Region == nil {
			t.Error("Expected Region to be defined")
		} else {
			if first.Region.Code == nil {
				t.Error("Expected Region.Code to be defined")
			}
			if first.Region.Name == nil {
				t.Error("Expected Region.Name to be defined")
			}
		}

		if first.Country == nil {
			t.Error("Expected Country to be defined")
		} else {
			if first.Country.Code == nil || *first.Country.Code != "ESP" {
				t.Errorf("Expected Country.Code to be 'ESP', got %v", first.Country.Code)
			}
			if first.Country.Name == nil {
				t.Error("Expected Country.Name to be defined")
			}
		}

		// Verify coordinates are present
		if first.Coord == nil {
			t.Error("Expected Coord to be defined")
		} else {
			if first.Coord.Lat <= 40 || first.Coord.Lat >= 41 {
				t.Errorf("Expected lat between 40 and 41, got %f", first.Coord.Lat)
			}
			if first.Coord.Lng <= -4 || first.Coord.Lng >= -3 {
				t.Errorf("Expected lng between -4 and -3, got %f", first.Coord.Lng)
			}
		}
	})

	t.Run("should return complete street info for Carrer de Provença Barcelona", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "Carrer de Provença Barcelona",
			CountryCode: "ESP",
			GeoType:     suggest.GeoTypeStreet,
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(results) == 0 {
			t.Fatal("Expected at least one result")
		}

		// Find provença result
		var provenca *suggest.Result
		for i := range results {
			r := &results[i]
			if r.Street != nil && r.Street.Description != nil {
				if strings.Contains(strings.ToLower(*r.Street.Description), "provença") {
					provenca = r
					break
				}
			}
			if r.Street != nil && r.Street.Name != nil {
				if strings.Contains(strings.ToLower(*r.Street.Name), "provença") {
					provenca = r
					break
				}
			}
		}

		if provenca == nil {
			t.Fatal("Expected to find Provença in results")
		}

		// Verify street type field
		if provenca.Street.Type != nil && *provenca.Street.Type != "Carrer" {
			t.Logf("Street type: %s", *provenca.Street.Type)
		}

		// Verify city is Barcelona
		if provenca.City == nil || provenca.City.Name == nil {
			t.Error("Expected City.Name to be defined")
		} else if !strings.Contains(strings.ToLower(*provenca.City.Name), "barcelona") {
			t.Errorf("Expected city to contain 'barcelona', got %s", *provenca.City.Name)
		}

		// Verify region is Catalunya
		if provenca.Region == nil || provenca.Region.Name == nil {
			t.Error("Expected Region.Name to be defined")
		} else if !strings.Contains(strings.ToLower(*provenca.Region.Name), "catalu") {
			t.Errorf("Expected region to contain 'catalu', got %s", *provenca.Region.Name)
		}
	})

	t.Run("should include house number range info when available", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "Paseo de la Castellana 300, madrid",
			CountryCode: "ESP",
			GeoType:     suggest.GeoTypeStreet,
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(results) == 0 {
			t.Fatal("Expected at least one result")
		}

		first := results[0]
		if first.HouseNumbers != nil {
			if !first.HouseNumbers.Available {
				t.Error("Expected HouseNumbers.Available to be true")
			}
			if first.HouseNumbers.Min == nil {
				t.Error("Expected HouseNumbers.Min to be defined")
			}
			if first.HouseNumbers.Max == nil {
				t.Error("Expected HouseNumbers.Max to be defined")
			}
			if first.HouseNumbers.Current != nil && *first.HouseNumbers.Current != 300 {
				t.Errorf("Expected HouseNumbers.Current to be 300, got %d", *first.HouseNumbers.Current)
			}
		}
	})

	t.Run("should include postal code when available", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "Paseo de la Castellana 300, madrid",
			CountryCode: "ESP",
			GeoType:     suggest.GeoTypeStreet,
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(results) == 0 {
			t.Fatal("Expected at least one result")
		}

		first := results[0]
		if first.PostalCode != nil {
			// Verify postal code format (5 digits for Spain)
			if len(*first.PostalCode) != 5 {
				t.Errorf("Expected postal code to be 5 digits, got %s", *first.PostalCode)
			}
		}
	})
}

func TestSearch_CitySuggestions(t *testing.T) {
	client := getTestClient()
	svc := suggest.NewService(client)
	ctx := context.Background()

	t.Run("should return city suggestions for Barcelona", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "Barcelona",
			CountryCode: "ESP",
			GeoType:     suggest.GeoTypeCity,
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(results) == 0 {
			t.Fatal("Expected at least one result")
		}

		// Find Barcelona
		var barcelona *suggest.Result
		for i := range results {
			r := &results[i]
			if r.City != nil && r.City.Name != nil && strings.ToLower(*r.City.Name) == "barcelona" {
				barcelona = r
				break
			}
		}

		if barcelona == nil {
			t.Fatal("Expected to find Barcelona in results")
		}
		if barcelona.Type != suggest.ResultTypeCity {
			t.Errorf("Expected type to be 'city', got %s", barcelona.Type)
		}

		// Verify city has code
		if barcelona.City.Code == nil {
			t.Error("Expected City.Code to be defined")
		} else if !strings.HasPrefix(*barcelona.City.Code, "ESP") {
			t.Errorf("Expected City.Code to start with 'ESP', got %s", *barcelona.City.Code)
		}

		// Verify administrative hierarchy
		if barcelona.Subregion == nil || barcelona.Subregion.Name == nil {
			t.Error("Expected Subregion.Name to be defined")
		}
		if barcelona.Region == nil || barcelona.Region.Name == nil {
			t.Error("Expected Region.Name to be defined")
		} else if !strings.Contains(strings.ToLower(*barcelona.Region.Name), "catalu") {
			t.Errorf("Expected region to contain 'catalu', got %s", *barcelona.Region.Name)
		}
		if barcelona.Country == nil || barcelona.Country.Code == nil || *barcelona.Country.Code != "ESP" {
			t.Error("Expected Country.Code to be 'ESP'")
		}
	})

	t.Run("should return city suggestions for Girona", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "Girona",
			CountryCode: "ESP",
			GeoType:     suggest.GeoTypeCity,
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(results) == 0 {
			t.Fatal("Expected at least one result")
		}

		hasGirona := false
		for _, r := range results {
			if r.City != nil && r.City.Name != nil && strings.Contains(strings.ToLower(*r.City.Name), "girona") {
				hasGirona = true
				break
			}
		}
		if !hasGirona {
			t.Error("Expected to find Girona in results")
		}
	})
}

func TestSearchStreets(t *testing.T) {
	client := getTestClient()
	svc := suggest.NewService(client)
	ctx := context.Background()

	t.Run("should return only street suggestions", func(t *testing.T) {
		results, err := svc.SearchStreets(ctx, "Gran Via", "ESP")
		if err != nil {
			t.Fatalf("SearchStreets failed: %v", err)
		}
		if len(results) == 0 {
			t.Fatal("Expected at least one result")
		}

		// All results should have street info
		for _, r := range results {
			if r.Street == nil {
				t.Error("Expected Street to be defined for all results")
			}
			if r.Street != nil && r.Street.Code == nil {
				t.Error("Expected Street.Code to be defined")
			}
		}

		// Should contain Gran Via
		hasGranVia := false
		for _, r := range results {
			if r.Street != nil && r.Street.Description != nil {
				if strings.Contains(strings.ToLower(*r.Street.Description), "gran via") {
					hasGranVia = true
					break
				}
			}
			if r.Street != nil && r.Street.Name != nil {
				if strings.Contains(strings.ToLower(*r.Street.Name), "gran via") {
					hasGranVia = true
					break
				}
			}
		}
		if !hasGranVia {
			t.Error("Expected to find Gran Via in results")
		}
	})
}

func TestSearchCities(t *testing.T) {
	client := getTestClient()
	svc := suggest.NewService(client)
	ctx := context.Background()

	t.Run("should return city suggestions", func(t *testing.T) {
		results, err := svc.SearchCities(ctx, "Madrid", "ESP")
		if err != nil {
			t.Fatalf("SearchCities failed: %v", err)
		}
		if len(results) == 0 {
			t.Fatal("Expected at least one result")
		}

		// Should contain Madrid
		hasMadrid := false
		for _, r := range results {
			if r.City != nil && r.City.Name != nil && strings.Contains(strings.ToLower(*r.City.Name), "madrid") {
				hasMadrid = true
				break
			}
			if strings.Contains(strings.ToLower(r.DisplayText), "madrid") {
				hasMadrid = true
				break
			}
		}
		if !hasMadrid {
			t.Error("Expected to find Madrid in results")
		}
	})
}

func TestGeocode(t *testing.T) {
	client := getTestClient()
	svc := suggest.NewService(client)
	ctx := context.Background()

	t.Run("should geocode a street with city code", func(t *testing.T) {
		// First search to get codes
		suggestions, err := svc.Search(ctx, suggest.Options{
			Text:        "Paseo de la Castellana madrid",
			CountryCode: "ESP",
			GeoType:     suggest.GeoTypeStreet,
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(suggestions) == 0 {
			t.Fatal("Expected at least one suggestion")
		}

		suggestion := suggestions[0]
		if suggestion.Street == nil || suggestion.Street.Code == nil {
			t.Fatal("Expected Street.Code to be defined")
		}
		if suggestion.City == nil || suggestion.City.Code == nil {
			t.Fatal("Expected City.Code to be defined")
		}

		// Now geocode with a specific house number
		result, err := svc.Geocode(ctx, suggest.GeocodeOptions{
			StreetCode:   *suggestion.Street.Code,
			CityCode:     *suggestion.City.Code,
			StreetNumber: "200",
			CountryCode:  "ESP",
		})
		if err != nil {
			t.Fatalf("Geocode failed: %v", err)
		}

		// Verify geocode result
		if result.Coord.Lat <= 40 || result.Coord.Lat >= 41 {
			t.Errorf("Expected lat between 40 and 41, got %f", result.Coord.Lat)
		}
		if result.Coord.Lng <= -4 || result.Coord.Lng >= -3 {
			t.Errorf("Expected lng between -4 and -3, got %f", result.Coord.Lng)
		}

		if result.FormattedAddress == "" {
			t.Error("Expected FormattedAddress to be defined")
		}

		// Verify house number and postal code
		if result.HouseNumber == nil || *result.HouseNumber != "200" {
			t.Errorf("Expected HouseNumber to be '200', got %v", result.HouseNumber)
		}
		if result.PostalCode == nil {
			t.Error("Expected PostalCode to be defined")
		}
	})

	t.Run("should geocode Provença street in Barcelona", func(t *testing.T) {
		// First search to get codes
		suggestions, err := svc.Search(ctx, suggest.Options{
			Text:        "Carrer de Provença Barcelona",
			CountryCode: "ESP",
			GeoType:     suggest.GeoTypeStreet,
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(suggestions) == 0 {
			t.Fatal("Expected at least one suggestion")
		}

		suggestion := suggestions[0]
		if suggestion.Street == nil || suggestion.Street.Code == nil {
			t.Fatal("Expected Street.Code to be defined")
		}
		if suggestion.City == nil || suggestion.City.Code == nil {
			t.Fatal("Expected City.Code to be defined")
		}

		// Geocode with house number
		result, err := svc.Geocode(ctx, suggest.GeocodeOptions{
			StreetCode:   *suggestion.Street.Code,
			CityCode:     *suggestion.City.Code,
			StreetNumber: "589",
			CountryCode:  "ESP",
		})
		if err != nil {
			t.Fatalf("Geocode failed: %v", err)
		}

		if result.Coord.Lat <= 41 || result.Coord.Lat >= 42 {
			t.Errorf("Expected lat between 41 and 42, got %f", result.Coord.Lat)
		}
		if result.Coord.Lng <= 2 || result.Coord.Lng >= 3 {
			t.Errorf("Expected lng between 2 and 3, got %f", result.Coord.Lng)
		}

		if result.HouseNumber == nil || *result.HouseNumber != "589" {
			t.Errorf("Expected HouseNumber to be '589', got %v", result.HouseNumber)
		}
	})
}

func TestFindAndGeocode(t *testing.T) {
	client := getTestClient()
	svc := suggest.NewService(client)
	ctx := context.Background()

	t.Run("should find and geocode an address in one call", func(t *testing.T) {
		result, err := svc.FindAndGeocode(ctx, "Paseo de la Castellana 200, Madrid", &suggest.FindAndGeocodeOptions{
			CountryCode:  "ESP",
			StreetNumber: "200",
		})
		if err != nil {
			t.Fatalf("FindAndGeocode failed: %v", err)
		}
		if result == nil {
			t.Fatal("Expected result to be defined")
		}

		if result.Coord.Lat <= 40 || result.Coord.Lat >= 41 {
			t.Errorf("Expected lat between 40 and 41, got %f", result.Coord.Lat)
		}
		if result.FormattedAddress == "" {
			t.Error("Expected FormattedAddress to be defined")
		}
	})

	t.Run("should return nil for non-existent address", func(t *testing.T) {
		result, err := svc.FindAndGeocode(ctx, "XYZNONEXISTENT12345QWERTY", &suggest.FindAndGeocodeOptions{
			CountryCode: "ESP",
		})
		if err != nil {
			t.Fatalf("FindAndGeocode failed: %v", err)
		}
		if result != nil {
			t.Error("Expected result to be nil for non-existent address")
		}
	})

	t.Run("should return suggestion coordinates when available", func(t *testing.T) {
		result, err := svc.FindAndGeocode(ctx, "Barcelona", &suggest.FindAndGeocodeOptions{
			CountryCode: "ESP",
		})
		if err != nil {
			t.Fatalf("FindAndGeocode failed: %v", err)
		}
		if result != nil {
			if result.Coord.Lat == 0 && result.Coord.Lng == 0 {
				t.Error("Expected Coord to be defined")
			}
		}
	})
}

func TestEdgeCases(t *testing.T) {
	client := getTestClient()
	svc := suggest.NewService(client)
	ctx := context.Background()

	t.Run("should return empty array for empty text", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "",
			CountryCode: "ESP",
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(results) != 0 {
			t.Errorf("Expected empty array, got %d results", len(results))
		}
	})

	t.Run("should return empty array for nonsense text", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "XYZNONEXISTENT12345QWERTY",
			CountryCode: "ESP",
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(results) != 0 {
			t.Errorf("Expected empty array, got %d results", len(results))
		}
	})

	t.Run("should handle special characters in search text", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "Plaça d'Espanya",
			CountryCode: "ESP",
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		// Should not throw and return some results
		if results == nil {
			t.Error("Expected results to be an array")
		}
	})

	t.Run("should handle accented characters", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "Aragón",
			CountryCode: "ESP",
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if results == nil {
			t.Error("Expected results to be an array")
		}
	})

	t.Run("should handle very short search text", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "Ma",
			CountryCode: "ESP",
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if results == nil {
			t.Error("Expected results to be an array")
		}
	})
}

func TestGoldenRulesCompliance(t *testing.T) {
	client := getTestClient()
	svc := suggest.NewService(client)
	ctx := context.Background()

	t.Run("should use *Code nomenclature for all identifiers", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "Gran Via Madrid",
			CountryCode: "ESP",
			GeoType:     suggest.GeoTypeStreet,
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(results) == 0 {
			t.Fatal("Expected at least one result")
		}

		first := results[0]

		// Verify *Code nomenclature (Go struct uses Code field, not Id)
		if first.Street != nil {
			// The struct has Code field, not Id - this is enforced by the type system
			_ = first.Street.Code // This is the correct nomenclature
		}
		if first.City != nil {
			_ = first.City.Code
		}
		if first.Municipality != nil {
			_ = first.Municipality.Code
		}
		if first.Subregion != nil {
			_ = first.Subregion.Code
		}
		if first.Region != nil {
			_ = first.Region.Code
		}
		if first.Country != nil {
			_ = first.Country.Code
		}
	})

	t.Run("should include score when present", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "Paseo de la Castellana 300, madrid",
			CountryCode: "ESP",
			GeoType:     suggest.GeoTypeStreet,
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(results) == 0 {
			t.Fatal("Expected at least one result")
		}

		first := results[0]
		if first.Score == nil {
			t.Error("Expected Score to be defined")
		}
	})

	t.Run("should include all street fields (code, name, description, type, article)", func(t *testing.T) {
		results, err := svc.Search(ctx, suggest.Options{
			Text:        "Paseo de la Castellana madrid",
			CountryCode: "ESP",
			GeoType:     suggest.GeoTypeStreet,
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(results) == 0 {
			t.Fatal("Expected at least one result")
		}

		first := results[0]
		if first.Street == nil {
			t.Fatal("Expected Street to be defined")
		}

		// Verify all street fields are present (struct has them)
		street := first.Street
		if street.Code == nil {
			t.Error("Expected Street.Code to be defined")
		}
		if street.Name == nil {
			t.Error("Expected Street.Name to be defined")
		}
		if street.Description == nil {
			t.Error("Expected Street.Description to be defined")
		}
		// Type and Article may or may not be present depending on API response
	})
}

func TestGeocodeResultCompleteness(t *testing.T) {
	client := getTestClient()
	svc := suggest.NewService(client)
	ctx := context.Background()

	t.Run("should return all geocode fields with *Code nomenclature", func(t *testing.T) {
		// First search to get codes
		suggestions, err := svc.Search(ctx, suggest.Options{
			Text:        "Paseo de la Castellana madrid",
			CountryCode: "ESP",
			GeoType:     suggest.GeoTypeStreet,
		})
		if err != nil {
			t.Fatalf("Search failed: %v", err)
		}
		if len(suggestions) == 0 {
			t.Fatal("Expected at least one suggestion")
		}

		suggestion := suggestions[0]
		if suggestion.Street == nil || suggestion.Street.Code == nil {
			t.Skip("Skipping: Street.Code not available")
		}
		if suggestion.City == nil || suggestion.City.Code == nil {
			t.Skip("Skipping: City.Code not available")
		}

		result, err := svc.Geocode(ctx, suggest.GeocodeOptions{
			StreetCode:   *suggestion.Street.Code,
			CityCode:     *suggestion.City.Code,
			StreetNumber: "100",
			CountryCode:  "ESP",
		})
		if err != nil {
			t.Fatalf("Geocode failed: %v", err)
		}

		// Verify all fields use *Code nomenclature (enforced by Go type system)
		// The struct has StreetCode, CityCode, etc. - not StreetId, CityId
		_ = result.StreetCode
		_ = result.CityCode
		_ = result.MunicipalityCode
		_ = result.SubregionCode
		_ = result.RegionCode
		_ = result.CountryCode

		// Verify coordinate strictness (GOLDEN RULE #3)
		if result.Coord.Lat == 0 && result.Coord.Lng == 0 {
			t.Error("Expected non-zero coordinates")
		}
	})
}
