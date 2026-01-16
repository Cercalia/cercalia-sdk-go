package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/geoment"
)

func main() {
	fmt.Println("=== Cercalia SDK - Geoment Examples ===")
	fmt.Println()

	client := cercalia.NewClient(cercalia.Config{})
	service := geoment.NewService(client)
	ctx := context.Background()

	res, err := service.GetMunicipalityGeometry(ctx, geoment.MunicipalityOptions{
		MuncCode: "ESP080193", // Barcelona
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Geoment info found: %s\n", res.WKT)

	fmt.Println("\n=== All examples completed successfully ===")
}
