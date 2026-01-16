package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/snaptoroad"
)

func main() {
	fmt.Println("=== Cercalia SDK - Snap to Road Examples ===")
	fmt.Println()

	client := cercalia.NewClient(cercalia.Config{})
	service := snaptoroad.NewService(client)
	ctx := context.Background()

	points := []snaptoroad.Point{
		{Coord: cercalia.Coordinate{Lat: 41.3887, Lng: 2.1590}},
		{Coord: cercalia.Coordinate{Lat: 41.3890, Lng: 2.1600}},
	}
	res, err := service.Match(ctx, points, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Snapped points: %d\n", len(res.Segments))

	fmt.Println("\n=== All examples completed successfully ===")
}
