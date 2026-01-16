package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/suggest"
)

func main() {
	fmt.Println("=== Cercalia SDK - Suggest Examples ===")
	fmt.Println()

	client := cercalia.NewClient(cercalia.Config{})
	service := suggest.NewService(client)
	ctx := context.Background()

	res, err := service.Search(ctx, suggest.Options{
		Text: "Diagonal",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d suggestions\n", len(res))
	for _, s := range res {
		fmt.Printf("- %s (%s)\n", s.DisplayText, s.Type)
	}

	fmt.Println("\n=== All examples completed successfully ===")
}
