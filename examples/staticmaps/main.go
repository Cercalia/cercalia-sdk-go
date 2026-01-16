package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/staticmaps"
)

func main() {
	fmt.Println("=== Cercalia SDK - Static Maps Examples ===")
	fmt.Println()

	client := cercalia.NewClient(cercalia.Config{})
	service := staticmaps.NewService(client)
	ctx := context.Background()

	res, err := service.GenerateMap(ctx, staticmaps.Options{
		Center: &cercalia.Coordinate{Lat: 41.3887, Lng: 2.1590},
		Width:  800,
		Height: 600,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Map URL: %s\n", res.ImageURL)

	fmt.Println("\n=== All examples completed successfully ===")
}
