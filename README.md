# Cercalia SDK for Go

The official, idiomatic Go SDK for [Cercalia](https://www.cercalia.com/) web services. Built by [Nexus Geographics](https://www.nexusgeographics.com/), this SDK provides a clean, efficient, and strongly-typed interface for integrating Cercalia's geospatial capabilities into your Go applications.

[![Cercalia](https://img.shields.io/badge/Powered%20by-Cercalia-blue)](https://www.cercalia.com)
[![Nexus Geographics](https://img.shields.io/badge/Product%20of-Nexus%20Geographics-green)](https://www.nexusgeographics.com)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/cercalia/cercalia-sdk-go.svg)](https://pkg.go.dev/github.com/cercalia/cercalia-sdk-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/cercalia/cercalia-sdk-go)](https://goreportcard.com/report/github.com/cercalia/cercalia-sdk-go)

## 🌟 About Cercalia

[**Cercalia**](https://www.cercalia.com/) is a comprehensive SaaS geospatial platform developed by [**Nexus Geographics**](https://www.nexusgeographics.com/), a leading company in geospatial technology and innovation. Cercalia provides enterprise-grade mapping, geocoding, routing, and location intelligence services, with exceptional coverage of European markets and advanced spatial analysis capabilities.

Trusted by leading enterprises across logistics, emergency services, fleet management, and smart city solutions, Cercalia delivers the precision and reliability that mission-critical applications demand.

### Why Choose Cercalia?

- **Global Coverage**: Based on TomTom content, enriched with OpenStreetMap data
- **European Leadership**: Unmatched data quality and coverage across all of Europe, with particular strength in Western, Central, and Southern regions—ideal for pan-European applications and businesses seeking reliable, up-to-date geospatial information
- **Live & Historical Traffic Data**: Global coverage of road incidents, congestion, closures, traffic-based ETAs, and routing with live or expected traffic
- **Enterprise-Ready**: Built for scale with high availability, performance SLAs, and dedicated support
- **Comprehensive Platform**: 12+ geospatial services accessible through modern, type-safe SDKs
- **Innovation Leader**: Powered by Nexus Geographics' 25+ years of GIS expertise

**Learn More:**
- 🌐 Official Website: [www.cercalia.com](https://www.cercalia.com)
- 📝 Sign Up: [clients.cercalia.com/register](https://clients.cercalia.com/register)
- 🏢 Nexus Geographics: [www.nexusgeographics.com](https://www.nexusgeographics.com)
- 🐦 Twitter: [@nexusgeographics](https://x.com/nexusgeographic)
- 💼 LinkedIn: [Nexus Geographics](https://www.linkedin.com/company/nexus-geographics/)

## ✨ Features

- **🎯 Type-Safe**: Strongly typed structs and interfaces for compile-time safety
- **⚡ Efficient**: Built on standard library `net/http` with minimal dependencies
- **🔄 Comprehensive Services**: Access 11+ geospatial services
- **🛡️ Resilient**: Built-in context support and error handling
- **📝 Idiomatic Go**: Clean, readable code following Go best practices

## 🚀 Installation

```bash
go get github.com/cercalia/cercalia-sdk-go
```

## 🔑 Getting Started

### 1. Get Your API Key

Register for a free Cercalia account and obtain your API key:

👉 **[Register here](https://clients.cercalia.com/register)**

### 2. Quick Example

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
	"github.com/cercalia/cercalia-sdk-go/cercalia/geocoding"
	"github.com/cercalia/cercalia-sdk-go/cercalia/routing"
)

func main() {
	// Configure the SDK
	client := cercalia.NewClient(cercalia.Config{
		APIKey: "YOUR_API_KEY_HERE",
	})
	ctx := context.Background()

	// Geocode an address
	geoService := geocoding.NewService(client)
	locations, err := geoService.Geocode(ctx, geocoding.Params{
		Street:   "Paseo de la Castellana, 1",
		Locality: "Madrid",
	})
	if err != nil {
		log.Fatal(err)
	}

	location := locations[0]
	fmt.Printf("Found: %s\n", location.Name)
	fmt.Printf("Coordinates: %v\n", location.Coord)

	// Calculate a route
	routeService := routing.NewService(client)
	route, err := routeService.CalculateRoute(ctx, routing.Params{
		Origin:      location.Coord,
		Destination: cercalia.Coordinate{Lat: 41.387015, Lng: 2.170047}, // Barcelona
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Distance: %.2f km\n", float64(route.Distance)/1000.0)
	fmt.Printf("Duration: %d minutes\n", route.Duration/60)
}
```

### Environment Variable Configuration (Recommended)

```bash
export CERCALIA_API_KEY="YOUR_API_KEY_HERE"
```

```go
// The SDK automatically reads from CERCALIA_API_KEY environment variable
client := cercalia.NewClient(cercalia.Config{})
```

## 🛠️ Available Services

| Service | Description | Package |
|---------|-------------|---------|
| **Geocoding** | Convert addresses to geographic coordinates | `cercalia/geocoding` |
| **Reverse Geocoding** | Get addresses from coordinates | `cercalia/reversegeocoding` |
| **Routing** | Calculate optimal routes with turn-by-turn directions | `cercalia/routing` |
| **Suggest** | Autocomplete and place search suggestions | `cercalia/suggest` |
| **POI Search** | Find Points of Interest near locations | `cercalia/poi` |
| **Isochrones** | Calculate reachability areas (drive time/distance) | `cercalia/isochrone` |
| **Proximity** | Distance calculations and nearest neighbor search | `cercalia/proximity` |
| **Geofencing** | Point-in-polygon and spatial boundary operations | `cercalia/geofencing` |
| **Static Maps** | Generate static map images | `cercalia/staticmaps` |
| **Snap to Road** | Match GPS traces to road network | `cercalia/snaptoroad` |
| **Geoment** | Geographic element queries and geometries | `cercalia/geoment` |

## 📚 Documentation

- **📖 SDK API Reference (GoDoc)**: [pkg.go.dev/github.com/cercalia/cercalia-sdk-go](https://pkg.go.dev/github.com/cercalia/cercalia-sdk-go)
- **📘 Official Cercalia API Docs**: [docs.cercalia.com/docs/](https://docs.cercalia.com/docs/)
- **💡 Examples**: Browse the [`examples/`](./examples) directory for runnable code samples

## 🧪 Development

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Format code
go fmt ./...

# Vet code
go vet ./...

# Run linting
golangci-lint run
```

## 🤝 Support & Community

Need help or have questions?

- **Documentation**: [docs.cercalia.com](https://docs.cercalia.com)
- **Support Portal**: Available through your Cercalia dashboard
- **Issues**: [GitHub Issues](https://github.com/cercalia/cercalia-sdk-go/issues)

## 📄 License

This SDK is provided for use with Cercalia web services. Please refer to your Cercalia service agreement for terms of use.

---

<p align="center">
  <strong>Built with ❤️ by <a href="https://www.nexusgeographics.com">Nexus Geographics</a></strong><br>
  <a href="https://www.cercalia.com">www.cercalia.com</a> • 
  <a href="https://x.com/nexusgeographic">Twitter</a> • 
  <a href="https://www.linkedin.com/company/nexus-geographics/">LinkedIn</a>
</p>
