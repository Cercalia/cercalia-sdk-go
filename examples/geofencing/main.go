package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/geofencing"
)

func main() {
	fmt.Println("=== Cercalia SDK - Geofencing Examples ===")
	fmt.Println()

	client := cercalia.NewClient(cercalia.Config{})
	service := geofencing.NewService(client)
	ctx := context.Background()

	// 1. Point in Polygon
	fmt.Println("1. POINT IN POLYGON")
	point := cercalia.Coordinate{Lat: 41.3887, Lng: 2.1590}

	// Example using IsInsidePolygon with a simple box
	wkt := "POLYGON((2.15 41.38, 2.15 41.39, 2.17 41.39, 2.17 41.38, 2.15 41.38))"

	res, err := service.IsInsidePolygon(ctx, wkt, point)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("   Point %v in polygon: %v\n", point, res)

	fmt.Println("\n=== All examples completed successfully ===")
}
