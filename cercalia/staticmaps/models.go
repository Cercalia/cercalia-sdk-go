// Package staticmaps generates static map images with markers, shapes and labels.
//
// Based on the Cercalia Static Maps API:
// https://docs.cercalia.com/docs/cercalia-webservices/static-maps/
//
// Features:
//   - Paint markers on the map
//   - Draw shapes: circles, rectangles, sectors, lines, polylines
//   - Add labels
//   - Get image URL or raw image data
package staticmaps

import (
	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// Maximum dimensions allowed by the API
const (
	MaxWidth  = 1680
	MaxHeight = 1280
)

// RGBAColor represents a color with optional alpha channel.
type RGBAColor struct {
	R int  `json:"r"`
	G int  `json:"g"`
	B int  `json:"b"`
	A *int `json:"a,omitempty"`
}

// Marker represents a marker to place on the map.
type Marker struct {
	// Coord is the marker position.
	Coord cercalia.Coordinate `json:"coord"`
	// Icon is the optional icon number.
	Icon *int `json:"icon,omitempty"`
}

// Extent represents the map bounding box.
type Extent struct {
	// UpperLeft is the upper-left corner coordinate.
	UpperLeft cercalia.Coordinate `json:"upperLeft"`
	// LowerRight is the lower-right corner coordinate.
	LowerRight cercalia.Coordinate `json:"lowerRight"`
}

// ShapeType represents the type of shape to draw.
type ShapeType string

const (
	ShapeTypeCircle    ShapeType = "CIRCLE"
	ShapeTypeRectangle ShapeType = "RECTANGLE"
	ShapeTypeSector    ShapeType = "SECTOR"
	ShapeTypeLine      ShapeType = "LINE"
	ShapeTypePolyline  ShapeType = "POLYLINE"
	ShapeTypeLabel     ShapeType = "LABEL"
)

// Shape is the interface for all shape types.
type Shape interface {
	shapeType() ShapeType
	getOutlineColor() RGBAColor
	getOutlineSize() int
	getFillColor() RGBAColor
}

// BaseShape contains common shape properties.
type BaseShape struct {
	OutlineColor RGBAColor `json:"outlineColor"`
	OutlineSize  int       `json:"outlineSize"`
	FillColor    RGBAColor `json:"fillColor"`
}

func (b BaseShape) getOutlineColor() RGBAColor { return b.OutlineColor }
func (b BaseShape) getOutlineSize() int        { return b.OutlineSize }
func (b BaseShape) getFillColor() RGBAColor    { return b.FillColor }

// Circle represents a circle shape.
type Circle struct {
	BaseShape
	// Center is the circle center coordinate.
	Center cercalia.Coordinate `json:"center"`
	// Radius is the circle radius in meters.
	Radius float64 `json:"radius"`
}

func (c Circle) shapeType() ShapeType { return ShapeTypeCircle }

// Rectangle represents a rectangle shape.
type Rectangle struct {
	BaseShape
	// UpperLeft is the upper-left corner.
	UpperLeft cercalia.Coordinate `json:"upperLeft"`
	// LowerRight is the lower-right corner.
	LowerRight cercalia.Coordinate `json:"lowerRight"`
}

func (r Rectangle) shapeType() ShapeType { return ShapeTypeRectangle }

// Sector represents a sector (pie slice) shape.
type Sector struct {
	BaseShape
	// Center is the sector center coordinate.
	Center cercalia.Coordinate `json:"center"`
	// InnerRadius is the inner radius in meters.
	InnerRadius float64 `json:"innerRadius"`
	// OuterRadius is the outer radius in meters.
	OuterRadius float64 `json:"outerRadius"`
	// StartAngle is the start angle in degrees.
	StartAngle float64 `json:"startAngle"`
	// EndAngle is the end angle in degrees.
	EndAngle float64 `json:"endAngle"`
}

func (s Sector) shapeType() ShapeType { return ShapeTypeSector }

// Line represents a line between two points.
type Line struct {
	BaseShape
	// Start is the starting coordinate.
	Start cercalia.Coordinate `json:"start"`
	// End is the ending coordinate.
	End cercalia.Coordinate `json:"end"`
}

func (l Line) shapeType() ShapeType { return ShapeTypeLine }

// Polyline represents a multi-segment line.
type Polyline struct {
	BaseShape
	// Coordinates is the list of vertices.
	Coordinates []cercalia.Coordinate `json:"coordinates"`
}

func (p Polyline) shapeType() ShapeType { return ShapeTypePolyline }

// Label represents a text label on the map.
type Label struct {
	BaseShape
	// Center is the label position.
	Center cercalia.Coordinate `json:"center"`
	// Text is the label text.
	Text string `json:"text"`
}

func (l Label) shapeType() ShapeType { return ShapeTypeLabel }

// Options configures the static map generation.
type Options struct {
	// Width is the image width in pixels (max 1680).
	Width int
	// Height is the image height in pixels (max 1280).
	Height int
	// CityName is the city to center the map on.
	CityName string
	// CountryCode is the country code (e.g., "ESP").
	CountryCode string
	// CoordinateSystem is the coordinate system (default: "gdd").
	CoordinateSystem string
	// Extent is the map bounding box.
	Extent *Extent
	// Center is the center coordinate.
	Center *cercalia.Coordinate
	// LabelOp controls label display (0 = off, 1 = on).
	LabelOp *int
	// Markers is the list of markers to display.
	Markers []Marker
	// Shapes is the list of shapes to draw.
	Shapes []Shape
	// ReturnImage controls whether to return raw image data.
	ReturnImage bool
}

// Result represents the static map generation result.
type Result struct {
	// ImageURL is the full URL to download the map image.
	ImageURL string `json:"imageUrl,omitempty"`
	// ImagePath is the relative path returned by the API.
	ImagePath string `json:"imagePath,omitempty"`
	// Width is the actual image width.
	Width int `json:"width,omitempty"`
	// Height is the actual image height.
	Height int `json:"height,omitempty"`
	// Format is the image format (gif, png, jpg).
	Format string `json:"format,omitempty"`
	// Scale is the map scale.
	Scale int `json:"scale,omitempty"`
	// Center is the map center coordinate.
	Center *cercalia.Coordinate `json:"center,omitempty"`
	// Extent is the map bounding box.
	Extent *Extent `json:"extent,omitempty"`
	// Label is the map label text.
	Label string `json:"label,omitempty"`
	// ImageData contains raw image bytes when ReturnImage is true.
	ImageData []byte `json:"imageData,omitempty"`
}

// cercaliaStaticMapResponse is the raw API response structure.
type cercaliaStaticMapResponse struct {
	Candidates *candidatesData `json:"candidates,omitempty"`
	Map        *mapData        `json:"map,omitempty"`
	Error      *errorData      `json:"error,omitempty"`
}

type candidatesData struct {
	Num       string          `json:"@num,omitempty"`
	Candidate []candidateData `json:"candidate,omitempty"`
}

type candidateData struct {
	Desc      string         `json:"@desc,omitempty"`
	Name      string         `json:"@name,omitempty"`
	URLParams *urlParamsData `json:"urlparams,omitempty"`
}

type urlParamsData struct {
	Param []paramData `json:"param,omitempty"`
}

type paramData struct {
	Name  string `json:"@name"`
	Value string `json:"@value"`
}

type mapData struct {
	CMode string    `json:"@cmode,omitempty"`
	SMap  string    `json:"@smap,omitempty"`
	Style string    `json:"@style,omitempty"`
	Img   *imgData  `json:"img,omitempty"`
	Label *mapLabel `json:"label,omitempty"`
}

type imgData struct {
	Center string      `json:"@center,omitempty"`
	Format string      `json:"@format,omitempty"`
	Height string      `json:"@height,omitempty"`
	Href   string      `json:"@href,omitempty"`
	Scale  string      `json:"@scale,omitempty"`
	Width  string      `json:"@width,omitempty"`
	Extent *extentData `json:"extent,omitempty"`
}

type extentData struct {
	Coord []coordData `json:"coord,omitempty"`
}

type coordData struct {
	X string `json:"@x"`
	Y string `json:"@y"`
}

type mapLabel struct {
	Op    string `json:"@op,omitempty"`
	Pt    string `json:"@pt,omitempty"`
	Value string `json:"value,omitempty"`
}

type errorData struct {
	ID    string `json:"@id,omitempty"`
	Value string `json:"value,omitempty"`
}
