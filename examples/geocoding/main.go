// Geocoding Service Examples
//
// Demonstrates all geocoding capabilities of the Cercalia SDK:
// - Structured address search
// - Single parameter search
// - Locality search
// - Postal code search
// - Road milestone geocoding
// - Cities by postal code
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/geocoding"
)

func main() {
	fmt.Println("=== Cercalia SDK - Geocoding Examples ===")
	fmt.Println()

	client := cercalia.NewClient(cercalia.Config{
		Timeout: 30 * time.Second,
	})

	service := geocoding.NewService(client)
	ctx := context.Background()

	// Example 1: Structured Address Search
	fmt.Println("1. STRUCTURED ADDRESS SEARCH")
	fmt.Println("   Example: 'diagonal 22, barcelona'")
	fmt.Println()

	results, err := service.Geocode(ctx, geocoding.Params{
		Street:      "diagonal 22",
		Locality:    "barcelona",
		CountryCode: "ESP",
	})
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		printJSON("Raw SDK Response", results)
		fmt.Printf("\n   Found %d results\n", len(results))
		if len(results) > 0 {
			r := results[0]
			fmt.Printf("   Best match: %s\n", r.Name)
			fmt.Printf("   Locality: %s (Code: %s)\n", strVal(r.Locality), strVal(r.LocalityCode))
			fmt.Printf("   Municipality: %s (Code: %s)\n", strVal(r.Municipality), strVal(r.MunicipalityCode))
			fmt.Printf("   Coordinates: %.6f, %.6f\n", r.Coord.Lat, r.Coord.Lng)
			fmt.Printf("   Type: %s, Level: %v\n\n", r.Type, r.Level)
		}
	}

	// Example 2: Single Parameter Search
	fmt.Println("2. SINGLE PARAMETER SEARCH")
	fmt.Println("   Example: 'provença 589, 08026 barcelona'")
	fmt.Println()

	results, err = service.Geocode(ctx, geocoding.Params{
		Street:      "provença 589, 08026 barcelona",
		CountryCode: "ESP",
	})
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		printJSON("Raw SDK Response", results)
		fmt.Printf("\n   Found %d results\n", len(results))
		if len(results) > 0 {
			r := results[0]
			fmt.Printf("   Address: %s\n", r.Name)
			fmt.Printf("   Postal Code: %s\n", strVal(r.PostalCode))
			fmt.Printf("   District: %s (Code: %s)\n", strVal(r.District), strVal(r.DistrictCode))
			fmt.Printf("   Subregion: %s (Code: %s)\n", strVal(r.SubRegion), strVal(r.SubRegionCode))
			fmt.Printf("   Region: %s (Code: %s)\n\n", strVal(r.Region), strVal(r.RegionCode))
		}
	}

	// Example 3: Locality Only Search
	fmt.Println("3. LOCALITY SEARCH")
	fmt.Println("   Searching for: Madrid")
	fmt.Println()

	results, err = service.Geocode(ctx, geocoding.Params{
		Locality:    "Madrid",
		CountryCode: "ESP",
	})
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		printJSON("Raw SDK Response", results)
		fmt.Printf("\n   Found %d results\n", len(results))
		for _, r := range results {
			if strVal(r.Region) == "Comunidad de Madrid" {
				fmt.Printf("   Madrid center: %.6f, %.6f\n", r.Coord.Lat, r.Coord.Lng)
				fmt.Printf("   Municipality Code: %s\n", strVal(r.MunicipalityCode))
				fmt.Printf("   Region Code: %s\n\n", strVal(r.RegionCode))
				break
			}
		}
	}

	// Example 4: Postal Code Search
	fmt.Println("4. POSTAL CODE SEARCH")
	fmt.Println("   Searching for: 08025")
	fmt.Println()

	results, err = service.Geocode(ctx, geocoding.Params{
		PostalCode:  "08025",
		CountryCode: "ESP",
	})
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		printJSON("Raw SDK Response", results)
		fmt.Printf("\n   Found %d results\n", len(results))
		if len(results) > 0 {
			fmt.Printf("   Postal code center: %.6f, %.6f\n\n", results[0].Coord.Lat, results[0].Coord.Lng)
		}
	}

	// Example 5: Road Milestone Geocoding - Single Result
	fmt.Println("5. ROAD MILESTONE GEOCODING - SINGLE RESULT")
	fmt.Println("   Example: M-45, KM 12 (Madrid)")
	fmt.Println()

	roadResults, err := service.GeocodeRoad(ctx, "M-45", 12, geocoding.Params{
		SubRegion:   "Madrid",
		CountryCode: "ESP",
	})
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		printJSON("Raw SDK Response", roadResults)
		fmt.Printf("\n   Found %d results\n", len(roadResults))
		if len(roadResults) > 0 {
			r := roadResults[0]
			fmt.Printf("   Location: %s\n", r.Name)
			fmt.Printf("   Type: %s\n", r.Type)
			fmt.Printf("   Geometry level: %v\n", r.Level)
			fmt.Printf("   Municipality: %s (Code: %s)\n", strVal(r.Municipality), strVal(r.MunicipalityCode))
			fmt.Printf("   Coordinates: %.6f, %.6f\n\n", r.Coord.Lat, r.Coord.Lng)
		}
	}

	// Example 6: Ambiguous Road Milestone (Multiple Candidates)
	fmt.Println("6. ROAD MILESTONE - AMBIGUOUS (MULTIPLE CANDIDATES)")
	fmt.Println("   Example: A-231, KM 13")
	fmt.Println()

	ambigResults, err := service.GeocodeRoad(ctx, "A-231", 13, geocoding.Params{
		CountryCode: "ESP",
	})
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		printJSON("Raw SDK Response", ambigResults)
		fmt.Printf("\n   Found %d candidates:\n\n", len(ambigResults))
		for i, r := range ambigResults {
			fmt.Printf("   Candidate %d:\n", i+1)
			fmt.Printf("     Municipality: %s (%s)\n", strVal(r.Municipality), strVal(r.MunicipalityCode))
			fmt.Printf("     Subregion: %s (%s)\n", strVal(r.SubRegion), strVal(r.SubRegionCode))
			fmt.Printf("     Region: %s\n", strVal(r.Region))
			fmt.Printf("     Coordinates: %.6f, %.6f\n\n", r.Coord.Lat, r.Coord.Lng)
		}
	}

	// Example 7: Cities by Postal Code
	fmt.Println("7. LIST CITIES BY POSTAL CODE")
	fmt.Println("   Example: Postal code 40160")
	fmt.Println()

	cities, err := service.GeocodeCitiesByPostalCode(ctx, "40160", "ESP")
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		printJSON("Raw SDK Response", cities)
		fmt.Printf("\n   Found %d cities:\n\n", len(cities))
		for _, city := range cities {
			fmt.Printf("   - %s\n", city.Name)
			fmt.Printf("     Municipality: %s (%s)\n", strVal(city.Municipality), strVal(city.MunicipalityCode))
			fmt.Printf("     Subregion: %s (%s)\n", strVal(city.SubRegion), strVal(city.SubRegionCode))
			fmt.Printf("     Region: %s (%s)\n", strVal(city.Region), strVal(city.RegionCode))
			fmt.Printf("     Coordinates: %.6f, %.6f\n\n", city.Coord.Lat, city.Coord.Lng)
		}
	}

	// Example 8: Advanced Search with Region/Subregion
	fmt.Println("8. ADVANCED SEARCH WITH ADMINISTRATIVE LEVELS")
	fmt.Println("   Searching: Sabadell, Cataluña, Barcelona")
	fmt.Println()

	results, err = service.Geocode(ctx, geocoding.Params{
		Locality:    "Sabadell",
		Region:      "Cataluña",
		SubRegion:   "Barcelona",
		CountryCode: "ESP",
	})
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		printJSON("Raw SDK Response", results)
		fmt.Printf("\n   Found %d results\n", len(results))
		if len(results) > 0 {
			r := results[0]
			fmt.Printf("   Location: %s\n", r.Name)
			fmt.Printf("   Municipality: %s (%s)\n", strVal(r.Municipality), strVal(r.MunicipalityCode))
			fmt.Printf("   Subregion: %s (%s)\n", strVal(r.SubRegion), strVal(r.SubRegionCode))
			fmt.Printf("   Region: %s (%s)\n", strVal(r.Region), strVal(r.RegionCode))
			fmt.Printf("   Country: %s (Code: %s)\n\n", strVal(r.Country), strVal(r.CountryCode))
		}
	}

	fmt.Println("=== All examples completed successfully ===")
}

func printJSON(label string, v interface{}) {
	data, _ := json.MarshalIndent(v, "   ", "  ")
	fmt.Printf("   %s:\n   %s\n", label, string(data))
}

func strVal(s *string) string {
	if s == nil {
		return "N/A"
	}
	return *s
}
