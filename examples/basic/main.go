package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/geocoding"
)

func main() {
	fmt.Println("=== Cercalia SDK - Basic Example ===")
	fmt.Println()

	client := cercalia.NewClient(cercalia.Config{})

	service := geocoding.NewService(client)
	ctx := context.Background()

	results, err := service.Geocode(ctx, geocoding.Params{
		Street:   "Diagonal 22",
		Locality: "Barcelona",
	})
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	for _, r := range results {
		fmt.Printf("Found: %s at (%.6f, %.6f)\n", r.Name, r.Coord.Lat, r.Coord.Lng)
	}
}
