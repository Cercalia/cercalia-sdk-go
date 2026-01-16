package snaptoroad

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// Service provides GPS track map matching using Cercalia Geomtrack API.
type Service struct {
	client *cercalia.Client
}

// NewService creates a new SnapToRoad service instance.
func NewService(client *cercalia.Client) *Service {
	return &Service{client: client}
}

// Match matches GPS track points to the road network.
// Takes an array of GPS points and returns road-matched geometries.
// Points should be in temporal order for best matching results.
// Returns an error if fewer than 2 points are provided.
func (s *Service) Match(ctx context.Context, points []Point, opts *Options) (*Result, error) {
	if len(points) < 2 {
		return nil, fmt.Errorf("SnapToRoad requires at least 2 GPS points")
	}

	params := url.Values{}
	params.Set("cmd", "geomtrack")
	params.Set("srs", "EPSG:4326")

	// Build track parameter
	params.Set("track", s.buildTrackString(points))

	// Apply options
	if opts != nil {
		if opts.Weight != "" {
			params.Set("weight", string(opts.Weight))
		}
		if opts.Net != "" {
			params.Set("net", opts.Net)
		}
		if opts.GeometrySRS != "" {
			params.Set("geometrysrs", opts.GeometrySRS)
		}
		if opts.GeometryTolerance != nil {
			params.Set("geometrytolerance", strconv.FormatFloat(*opts.GeometryTolerance, 'f', -1, 64))
		}
		if opts.Points {
			params.Set("points", "true")
		}
		if opts.Speeding {
			params.Set("speeding", "true")
			if opts.SpeedTolerance != nil {
				params.Set("speedtolerance", strconv.Itoa(*opts.SpeedTolerance))
			}
		}
		if opts.OnlyTrack {
			params.Set("onlytrack", "true")
		}
		if opts.MaxDirectionSearchDistance != nil {
			params.Set("maxdirectionsearchdistance", strconv.FormatFloat(*opts.MaxDirectionSearchDistance, 'f', -1, 64))
		}
		if opts.MaxSearchDistance != nil {
			params.Set("maxsearchdistance", strconv.FormatFloat(*opts.MaxSearchDistance, 'f', -1, 64))
		}
		if opts.Factor != nil {
			params.Set("factor", strconv.FormatFloat(*opts.Factor, 'f', -1, 64))
		}
	}

	var data cercaliaSnapToRoadResponse
	if err := cercalia.Request(ctx, s.client, params, &data); err != nil {
		return nil, fmt.Errorf("snap to road request failed: %w", err)
	}

	return s.parseResponse(&data)
}

// MatchWithGroups matches GPS track with automatic segment grouping by attribute.
// Automatically assigns attributes to points for segment grouping.
// groupSize determines how many points per group (default: 10).
func (s *Service) MatchWithGroups(ctx context.Context, coords []cercalia.Coordinate, groupSize int, opts *Options) (*Result, error) {
	if groupSize <= 0 {
		groupSize = 10
	}

	points := make([]Point, len(coords))
	for i, coord := range coords {
		attr := string(rune('A' + i/groupSize))
		points[i] = Point{
			Coord:     coord,
			Attribute: attr,
		}
	}

	return s.Match(ctx, points, opts)
}

// MatchWithSpeedingDetection matches GPS track with speed data for violation detection.
// toleranceKmh is the speed tolerance in km/h (default: 10).
func (s *Service) MatchWithSpeedingDetection(ctx context.Context, points []Point, toleranceKmh int) (*Result, error) {
	return s.Match(ctx, points, &Options{
		Speeding:       true,
		SpeedTolerance: &toleranceKmh,
	})
}

// MatchSimplified gets a simplified/generalized track matching.
// tolerance is the simplification tolerance in meters (default: 50).
// Higher tolerance values produce simpler geometries with fewer points.
func (s *Service) MatchSimplified(ctx context.Context, points []Point, tolerance float64) (*Result, error) {
	return s.Match(ctx, points, &Options{
		GeometryTolerance: &tolerance,
	})
}

// buildTrackString builds the track parameter string from GPS points.
// Cercalia format: [lng,lat@compass,angle@@speed@@@attribute]
func (s *Service) buildTrackString(points []Point) string {
	var parts []string

	for _, p := range points {
		var pointStr strings.Builder

		// Start with coordinates (lng,lat)
		pointStr.WriteString(fmt.Sprintf("%v,%v", p.Coord.Lng, p.Coord.Lat))

		// Add compass and angle if provided
		if p.Compass != nil && p.Angle != nil {
			pointStr.WriteString(fmt.Sprintf("@%d,%d", *p.Compass, *p.Angle))
		} else if p.Compass != nil {
			// If only compass is provided, use 0 for angle
			pointStr.WriteString(fmt.Sprintf("@%d,0", *p.Compass))
		}

		// Add speed if provided
		if p.Speed != nil {
			pointStr.WriteString(fmt.Sprintf("@@%d", *p.Speed))
		}

		// Add attribute if provided
		if p.Attribute != "" {
			pointStr.WriteString(fmt.Sprintf("@@@%s", p.Attribute))
		}

		parts = append(parts, fmt.Sprintf("[%s]", pointStr.String()))
	}

	return strings.Join(parts, ",")
}

// parseResponse parses the Cercalia geomtrack API response.
func (s *Service) parseResponse(data *cercaliaSnapToRoadResponse) (*Result, error) {
	if data.Track == nil {
		return nil, fmt.Errorf("Cercalia SnapToRoad: No track data in response")
	}

	// Handle geometry array or single geometry
	geometries := data.Track.Geometry
	if geometries == nil {
		return &Result{Segments: []Segment{}, TotalDistance: 0}, nil
	}

	// Normalize to array
	var geomItems []interface{}
	switch g := geometries.(type) {
	case []interface{}:
		geomItems = g
	case map[string]interface{}:
		geomItems = []interface{}{g}
	default:
		// Try to unmarshal as array
		geomBytes, err := json.Marshal(geometries)
		if err != nil {
			return &Result{Segments: []Segment{}, TotalDistance: 0}, nil
		}
		if err := json.Unmarshal(geomBytes, &geomItems); err != nil {
			// Try as single item
			var single map[string]interface{}
			if err := json.Unmarshal(geomBytes, &single); err == nil {
				geomItems = []interface{}{single}
			}
		}
	}

	segments := make([]Segment, 0, len(geomItems))
	var totalDistance float64

	for _, g := range geomItems {
		seg := s.parseSegment(g)
		segments = append(segments, seg)
		totalDistance += seg.Distance
	}

	return &Result{
		Segments:      segments,
		TotalDistance: totalDistance,
	}, nil
}

// parseSegment parses a single geometry segment from the response.
func (s *Service) parseSegment(g interface{}) Segment {
	obj, ok := g.(map[string]interface{})
	if !ok {
		return Segment{}
	}

	segment := Segment{}

	// Extract WKT - handle different response formats
	if wkt, ok := obj["wkt"]; ok {
		switch w := wkt.(type) {
		case string:
			segment.WKT = w
		case map[string]interface{}:
			if val, ok := w["value"].(string); ok {
				segment.WKT = val
			}
		}
	}

	// Extract distance from @distance attribute
	if dist, ok := obj["@distance"]; ok {
		switch d := dist.(type) {
		case string:
			segment.Distance, _ = strconv.ParseFloat(d, 64)
		case float64:
			segment.Distance = d
		}
	}

	// Extract attribute
	if attr, ok := obj["@attribute"].(string); ok {
		segment.Attribute = attr
	}

	// Extract speeding flags
	if speeding, ok := obj["@speeding"]; ok {
		speedingStr, _ := speeding.(string)
		if speedingStr == "true" || speedingStr == "1" {
			t := true
			segment.Speeding = &t
		} else if speedingStr != "" {
			f := false
			segment.Speeding = &f
		}

		// Extract speeding level if present
		if level, ok := obj["@speedinglevel"]; ok {
			switch l := level.(type) {
			case string:
				if lvl, err := strconv.Atoi(l); err == nil {
					segment.SpeedingLevel = &lvl
				}
			case float64:
				lvl := int(l)
				segment.SpeedingLevel = &lvl
			}
		}
	}

	return segment
}
