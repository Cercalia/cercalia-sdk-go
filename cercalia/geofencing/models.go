// Package geofencing provides point-in-polygon geofencing using Cercalia InsideGeoms API.
//
// This service checks whether points are inside defined geographic zones (geofences).
// Essential for delivery zone validation, fleet monitoring, and location-based alerts.
//
// Key Features:
//   - Polygon Geofences: Define zones using WKT polygon geometries
//   - Circle Geofences: Define zones using center point and radius
//   - Batch Processing: Check multiple points against multiple zones in one call
//   - Flexible Coordinates: Support for different coordinate systems
package geofencing

import (
	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// Shape represents a geofence shape definition (polygon or circle in WKT format).
type Shape struct {
	// ID is the unique identifier for the shape.
	ID string `json:"id"`
	// WKT is the shape geometry in WKT format (e.g., "CIRCLE(2.17 41.38, 1000)" or "POLYGON(...)").
	WKT string `json:"wkt"`
}

// Point represents a point to check against geofences.
type Point struct {
	// ID is the unique identifier for the point.
	ID string `json:"id"`
	// Coord contains the point coordinates.
	Coord cercalia.Coordinate `json:"coord"`
}

// MatchedPoint represents a point that is inside a geofence.
type MatchedPoint struct {
	// ID is the point identifier.
	ID string `json:"id"`
	// Coord contains the point coordinates (as returned by API, may differ slightly due to projection).
	Coord cercalia.Coordinate `json:"coord"`
}

// Match represents a match result for a geofence shape that contains points.
type Match struct {
	// ShapeID is the unique identifier of the shape (from Shape.ID).
	ShapeID string `json:"shapeId"`
	// ShapeWKT is the WKT representation of the shape.
	ShapeWKT string `json:"shapeWkt"`
	// PointsInside contains the points that are inside this shape.
	PointsInside []MatchedPoint `json:"pointsInside"`
}

// Result represents the result of a geofencing check operation.
type Result struct {
	// Matches contains shapes that have at least one point inside.
	Matches []Match `json:"matches"`
	// TotalPointsChecked is the total number of points checked.
	TotalPointsChecked int `json:"totalPointsChecked,omitempty"`
	// TotalShapesChecked is the total number of shapes checked.
	TotalShapesChecked int `json:"totalShapesChecked,omitempty"`
}

// Options configures geofencing operations.
type Options struct {
	// ShapeSRS is the coordinate system for shape geometries (default: EPSG:4326).
	ShapeSRS string
	// PointSRS is the coordinate system for point coordinates (default: EPSG:4326).
	PointSRS string
}

// cercaliaInsideGeomsResponse is the raw Cercalia insidegeoms API response structure.
type cercaliaInsideGeomsResponse struct {
	InsideGeoms *insideGeomsData `json:"insidegeoms,omitempty"`
}

type insideGeomsData struct {
	Geometry interface{} `json:"geometry,omitempty"`
}

// cercaliaGeometry represents a single geometry in the Cercalia response.
type cercaliaGeometry struct {
	ID     string      `json:"@id,omitempty"`
	WKT    interface{} `json:"wkt,omitempty"`
	Molist *molistData `json:"molist,omitempty"`
}

type molistData struct {
	Num string      `json:"@num,omitempty"`
	Mo  interface{} `json:"mo,omitempty"`
}

// cercaliaMo represents a matched object (point) inside a geometry.
type cercaliaMo struct {
	ID    string     `json:"@id,omitempty"`
	Coord *coordData `json:"coord,omitempty"`
}

type coordData struct {
	X string `json:"@x,omitempty"`
	Y string `json:"@y,omitempty"`
}
