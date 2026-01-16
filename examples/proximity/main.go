package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/proximity"
)

func main() {
	fmt.Println("=== Cercalia SDK - Proximity Examples ===")
	fmt.Println()

	client := cercalia.NewClient(cercalia.Config{})
	service := proximity.NewService(client)
	ctx := context.Background()

	res, err := service.FindNearest(ctx, proximity.Params{
		Center: cercalia.Coordinate{Lat: 41.3887, Lng: 2.1590},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Proximity results: %d\n", len(res.Items))

	fmt.Println("\n=== All examples completed successfully ===")
}
