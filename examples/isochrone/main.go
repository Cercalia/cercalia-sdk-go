// Cercalia SDK - Isochrone Examples
//
// Examples based on the official API documentation:
// - Time-based isochrone
// - Distance-based isochrone
// - Multiple isochrones (concentric)
// - Simplified isochrone (convexhull)
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/isochrone"
)

func main() {
	fmt.Println("=== Cercalia SDK - Isochrone Examples ===")
	fmt.Println()

	client := cercalia.NewClient(cercalia.Config{})
	service := isochrone.NewService(client)
	ctx := context.Background()

	center := cercalia.Coordinate{Lat: 41.9723144, Lng: 2.8260807}

	// Example 1: Time-based Isochrone
	fmt.Println("1. TIME-BASED ISOCHRONE")
	fmt.Println("   Example from docs: 2 minutes from Barcelona center")
	fmt.Println()

	timeResult, err := service.Calculate(ctx, center, isochrone.Params{
		Value:  2,
		Weight: isochrone.WeightTime,
		Method: isochrone.MethodConcaveHull,
	})
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		printJSON("Time Isochrone", timeResult)
		fmt.Printf("   WKT polygon length: %d characters\n", len(timeResult.WKT))
		fmt.Printf("   Center: %.6f, %.6f\n", timeResult.Center.Lat, timeResult.Center.Lng)
		fmt.Printf("   Value: %.0f minutes\n", timeResult.Value)
		fmt.Printf("   Weight: %s\n", timeResult.Weight)
		fmt.Printf("   Level (API raw value): %s ms\n", timeResult.Level)
	}

	// Example 2: Distance-based Isochrone
	fmt.Println("\n\n2. DISTANCE-BASED ISOCHRONE")
	fmt.Println("   1000 meters radius from center point")
	fmt.Println()

	distResult, err := service.Calculate(ctx, center, isochrone.Params{
		Value:  1000,
		Weight: isochrone.WeightDistance,
		Method: isochrone.MethodConcaveHull,
	})
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		printJSON("Distance Isochrone", distResult)
		fmt.Printf("   WKT polygon length: %d characters\n", len(distResult.WKT))
		fmt.Printf("   Value: %.0f meters\n", distResult.Value)
		fmt.Printf("   Weight: %s\n", distResult.Weight)
		fmt.Printf("   Level (API raw value): %s m\n", distResult.Level)
	}

	// Example 3: Multiple Isochrones (concentric)
	fmt.Println("\n\n3. MULTIPLE ISOCHRONES (CONCENTRIC)")
	fmt.Println("   Example from docs: 2, 5, and 10 minute isochrones")
	fmt.Println()

	multiResults, err := service.CalculateMultiple(ctx, center, []float64{2, 5, 10}, isochrone.Params{
		Weight: isochrone.WeightTime,
		Method: isochrone.MethodConcaveHull,
	})
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		printJSON("Multiple Isochrones", multiResults)
		fmt.Printf("   Calculated %d isochrone levels:\n", len(multiResults))
		for i, result := range multiResults {
			fmt.Printf("\n   Level %d:\n", i+1)
			fmt.Printf("     Value: %.0f minutes\n", result.Value)
			fmt.Printf("     API Level: %s ms\n", result.Level)
			fmt.Printf("     WKT length: %d characters\n", len(result.WKT))
		}
	}

	// Example 4: Simplified Isochrone (convexhull)
	fmt.Println("\n\n4. SIMPLIFIED ISOCHRONE (CONVEXHULL METHOD)")
	fmt.Println("   Faster calculation with simpler polygon shape")
	fmt.Println()

	convexResult, err := service.Calculate(ctx, center, isochrone.Params{
		Value:  10,
		Weight: isochrone.WeightTime,
		Method: isochrone.MethodConvexHull,
	})
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		printJSON("Convexhull Isochrone", convexResult)
		fmt.Println("   Method: convexhull (simplified shape)")
		fmt.Printf("   WKT polygon length: %d characters\n", len(convexResult.WKT))
		fmt.Println("   Compare with concavehull for accuracy vs performance trade-off")
	}

	fmt.Println("\n\n=== All examples completed successfully ===")
}

// printJSON prints a value as formatted JSON
func printJSON(label string, v interface{}) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		log.Printf("Error marshaling JSON: %v", err)
		return
	}
	fmt.Printf("Raw SDK Response (%s):\n%s\n\n", label, string(data))
}
