// Package snaptoroad provides GPS track map matching using Cercalia Geomtrack API.
//
// This service matches raw GPS coordinates to the road network, providing
// "snapped" geometries that follow actual roads. Essential for fleet management,
// vehicle tracking, and trip analysis applications.
//
// Key Features:
//   - Map Matching: Snap GPS points to the nearest road network
//   - Speed Detection: Identify speed violations based on road limits
//   - Segment Grouping: Group results by custom attributes
//   - Geometry Simplification: Control output complexity with tolerance
package snaptoroad

import (
	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// Weight defines the routing weight type.
type Weight string

const (
	// WeightDistance optimizes for shortest distance.
	WeightDistance Weight = "distance"
	// WeightTime optimizes for fastest time.
	WeightTime Weight = "time"
)

// Point represents a GPS track point.
type Point struct {
	// Coord is the GPS coordinate (required).
	Coord cercalia.Coordinate
	// Compass is the heading direction in degrees (0-360, optional).
	Compass *int
	// Angle is the track angle (optional).
	Angle *int
	// Speed is the speed in km/h (optional).
	Speed *int
	// Attribute is a custom grouping identifier (optional).
	Attribute string
}

// Options configures a snap-to-road request.
type Options struct {
	// Weight is the route type (default: "distance").
	Weight Weight
	// Net specifies the country net used.
	Net string
	// GeometrySRS is the coordinate system of the resulting polyline.
	GeometrySRS string
	// GeometryTolerance is the geometry simplification in meters.
	GeometryTolerance *float64
	// Points if true, returns the original GPS track points displaced on the road route.
	Points bool
	// Speeding if true, returns separate route sections based on speed compliance.
	Speeding bool
	// SpeedTolerance is the speed tolerance in km/h (default: 0).
	SpeedTolerance *int
	// OnlyTrack if true, returns a multipoint geometry with the route points.
	OnlyTrack bool
	// MaxDirectionSearchDistance is the max deviation (meters) between GPS and road point, considering direction.
	MaxDirectionSearchDistance *float64
	// MaxSearchDistance is the max deviation (meters) between GPS and road point, ignoring direction.
	MaxSearchDistance *float64
	// Factor is the factor between route distance and straight-line distance.
	Factor *float64
}

// Segment represents a matched road segment.
type Segment struct {
	// WKT is the geometry in Well-Known Text format.
	WKT string `json:"wkt"`
	// Distance is the segment distance in kilometers.
	Distance float64 `json:"distance"`
	// Attribute is the grouping identifier if provided.
	Attribute string `json:"attribute,omitempty"`
	// Speeding indicates if this segment has speeding violations.
	Speeding *bool `json:"speeding,omitempty"`
	// SpeedingLevel indicates the severity of speeding (if applicable).
	SpeedingLevel *int `json:"speedingLevel,omitempty"`
}

// Result represents the snap-to-road result.
type Result struct {
	// Segments contains the matched road segments.
	Segments []Segment `json:"segments"`
	// TotalDistance is the total distance in kilometers.
	TotalDistance float64 `json:"totalDistance"`
}

// cercaliaSnapToRoadResponse is the internal response structure.
type cercaliaSnapToRoadResponse struct {
	Track *trackResponse `json:"track,omitempty"`
}

type trackResponse struct {
	Geometry interface{} `json:"geometry,omitempty"`
}

// geometryItem represents a single geometry item from the API response.
type geometryItem struct {
	Attribute     string      `json:"@attribute,omitempty"`
	Distance      string      `json:"@distance,omitempty"`
	Speeding      string      `json:"@speeding,omitempty"`
	SpeedingLevel string      `json:"@speedinglevel,omitempty"`
	WKT           interface{} `json:"wkt,omitempty"`
}
