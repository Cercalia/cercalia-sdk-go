// Package cercalia provides a Go SDK for the Cercalia geolocation API.
//
// Cercalia is a comprehensive geolocation platform that provides services for
// geocoding, reverse geocoding, routing, isochrones, proximity search, POI search,
// address autocomplete, snap-to-road, geofencing, geographic element geometries,
// and static map generation.
//
// # Installation
//
//	go get github.com/cercalia/cercalia-sdk-go
//
// # Quick Start
//
// Create a client with your API key:
//
//	client := cercalia.NewClient(cercalia.Config{
//	    APIKey: "your-api-key",
//	})
//
// Then use service-specific packages for each functionality:
//
//	import "github.com/cercalia/cercalia-sdk-go/cercalia/geocoding"
//
//	geoService := geocoding.NewService(client)
//	results, err := geoService.Geocode(ctx, geocoding.Options{
//	    Address:     "Gran Via 1, Madrid",
//	    CountryCode: "ESP",
//	})
//
// # Available Services
//
// The SDK provides the following services:
//
//   - [github.com/cercalia/cercalia-sdk-go/cercalia/geocoding] - Address to coordinates
//   - [github.com/cercalia/cercalia-sdk-go/cercalia/reversegeocoding] - Coordinates to address
//   - [github.com/cercalia/cercalia-sdk-go/cercalia/routing] - Route calculation
//   - [github.com/cercalia/cercalia-sdk-go/cercalia/isochrone] - Time/distance reachability
//   - [github.com/cercalia/cercalia-sdk-go/cercalia/proximity] - Find nearest features
//   - [github.com/cercalia/cercalia-sdk-go/cercalia/poi] - Points of Interest search
//   - [github.com/cercalia/cercalia-sdk-go/cercalia/suggest] - Address autocomplete
//   - [github.com/cercalia/cercalia-sdk-go/cercalia/snaptoroad] - GPS to road matching
//   - [github.com/cercalia/cercalia-sdk-go/cercalia/geofencing] - Point-in-polygon checks
//   - [github.com/cercalia/cercalia-sdk-go/cercalia/geoment] - Geographic element geometries
//   - [github.com/cercalia/cercalia-sdk-go/cercalia/staticmaps] - Static map images
//
// # Configuration
//
// The client can be configured with several options:
//
//	client := cercalia.NewClient(cercalia.Config{
//	    APIKey:     "your-api-key",           // Required
//	    BaseURL:    "https://custom.url/...", // Optional
//	    Timeout:    60 * time.Second,         // Optional, defaults to 30s
//	    MaxRetries: 5,                         // Optional, defaults to 3
//	})
//
// # Error Handling
//
// The SDK returns [CercaliaError] for API-level errors:
//
//	result, err := service.Geocode(ctx, options)
//	if err != nil {
//	    if cercaliaErr, ok := err.(*cercalia.CercaliaError); ok {
//	        fmt.Printf("API error %s: %s\n", cercaliaErr.Code, cercaliaErr.Message)
//	    }
//	}
//
// # Golden Rules
//
// This SDK follows strict data integrity rules:
//
//  1. Direct Mapping - Fields map 1:1 from API responses without fallbacks
//  2. Code Suffix - All identifiers use *Code suffix (CityCode, RegionCode, etc.)
//  3. Strict Coordinates - No default (0,0) coordinates; missing data fails explicitly
//  4. Geometry Transparency - Original geometry types preserved via Level field
package cercalia
