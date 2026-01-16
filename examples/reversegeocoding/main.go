package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/reversegeocoding"
)

func main() {
	fmt.Println("=== Cercalia SDK - Reverse Geocoding Examples ===")
	fmt.Println()

	client := cercalia.NewClient(cercalia.Config{})
	service := reversegeocoding.NewService(client)
	ctx := context.Background()

	coord := cercalia.Coordinate{Lat: 41.3887, Lng: 2.1590}
	res, err := service.ReverseGeocode(ctx, coord, reversegeocoding.Params{})
	if err != nil {
		log.Fatal(err)
	}

	if res != nil {
		fmt.Printf("Found: %s\n", res.Ge.Name)
		if res.Ge.Label != nil {
			fmt.Printf("Address: %s\n", *res.Ge.Label)
		}
		if res.Ge.Municipality != nil {
			fmt.Printf("Municipality: %s\n", *res.Ge.Municipality)
		}
		if res.Ge.SubRegion != nil {
			fmt.Printf("Province: %s\n", *res.Ge.SubRegion)
		}
		if res.Ge.Country != nil {
			fmt.Printf("Country: %s\n", *res.Ge.Country)
		}
		if res.Ge.PostalCode != nil {
			fmt.Printf("Postal Code: %s\n", *res.Ge.PostalCode)
		}
	}

	fmt.Println("\n=== All examples completed successfully ===")
}
