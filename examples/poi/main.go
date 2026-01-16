package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/poi"
)

func main() {
	fmt.Println("=== Cercalia SDK - POI Examples ===")
	fmt.Println()

	client := cercalia.NewClient(cercalia.Config{})
	service := poi.NewService(client)
	ctx := context.Background()

	coord := cercalia.Coordinate{Lat: 41.3887, Lng: 2.1590}
	res, err := service.SearchNearest(ctx, coord, poi.NearestParams{Radius: 1000})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d POIs\n", len(res))

	fmt.Println("\n=== All examples completed successfully ===")
}
