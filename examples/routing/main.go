package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/routing"
)

func main() {
	fmt.Println("=== Cercalia SDK - Routing Examples ===")
	fmt.Println()

	client := cercalia.NewClient(cercalia.Config{})
	service := routing.NewService(client)
	ctx := context.Background()

	origin := cercalia.Coordinate{Lat: 41.3887, Lng: 2.1590}
	destination := cercalia.Coordinate{Lat: 40.4168, Lng: -3.7038}

	res, err := service.CalculateRoute(ctx, origin, destination, nil, routing.Params{})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Route: %.2f km, %.2f min\n", res.Distance/1000, res.Duration/60)

	fmt.Println("\n=== All examples completed successfully ===")
}
