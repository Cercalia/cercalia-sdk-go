// Package isochrone provides isochrone (service area) calculation for the Cercalia API.
package isochrone

import (
	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// Weight represents the optimization criteria for isochrone calculation.
type Weight string

// Weight types.
const (
	// WeightTime calculates isochrone based on travel time.
	WeightTime Weight = "time"
	// WeightDistance calculates isochrone based on travel distance.
	WeightDistance Weight = "distance"
)

// Method represents the isochrone polygon generation method.
type Method string

// Methods for polygon generation.
const (
	// MethodConcaveHull creates a tighter polygon around reachable areas.
	MethodConcaveHull Method = "concavehull"
	// MethodConvexHull creates a simple convex polygon.
	MethodConvexHull Method = "convexhull"
)

// Result represents the result of an isochrone calculation.
type Result struct {
	// WKT is the isochrone polygon in Well-Known Text format.
	WKT string `json:"wkt"`
	// Center is the origin coordinate.
	Center cercalia.Coordinate `json:"center"`
	// Value is the original value in user units (minutes or meters).
	Value float64 `json:"value"`
	// Weight is the optimization criteria used.
	Weight Weight `json:"weight"`
	// Level is the raw level value from the API (milliseconds or meters).
	Level string `json:"level"`
}

// Params holds the parameters for an isochrone request.
type Params struct {
	// Value is the isochrone size (minutes for time, meters for distance).
	Value float64
	// Weight is the optimization criteria (time or distance).
	Weight Weight
	// Method is the polygon generation method.
	Method Method
}

// ============================================================================
// Internal types for parsing Cercalia JSON responses
// ============================================================================

type cercaliaIsochroneResponse struct {
	Isochrones *cercaliaIsochrones `json:"isochrones,omitempty"`
}

type cercaliaIsochrones struct {
	Isochrone []cercaliaIsochroneLevel `json:"isochrone,omitempty"`
}

type cercaliaIsochroneLevel struct {
	Level string `json:"@level,omitempty"`
	Value string `json:"value,omitempty"`
	Valor string `json:"$valor,omitempty"`
	AtVal string `json:"@value,omitempty"`
}
