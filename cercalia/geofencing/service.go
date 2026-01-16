package geofencing

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// Service provides point-in-polygon geofencing using Cercalia InsideGeoms API.
type Service struct {
	client *cercalia.Client
}

// NewService creates a new Geofencing service instance.
func NewService(client *cercalia.Client) *Service {
	return &Service{client: client}
}

// Check performs point-in-polygon checks for all combinations of shapes and points.
// Returns only shapes that contain at least one point.
func (s *Service) Check(ctx context.Context, shapes []Shape, points []Point, opts *Options) (*Result, error) {
	if len(shapes) == 0 {
		return nil, fmt.Errorf("Geofencing requires at least one shape")
	}
	if len(points) == 0 {
		return nil, fmt.Errorf("Geofencing requires at least one point")
	}

	params := url.Values{}
	params.Set("cmd", "insidegeoms")

	// Build geoms parameter: [WKT|ID],[WKT|ID],...
	params.Set("geoms", s.buildGeomsString(shapes))

	// Build molist parameter: [lng,lat|ID],[lng,lat|ID],...
	params.Set("molist", s.buildMolistString(points))

	// Coordinate systems
	srs := "EPSG:4326"
	if opts != nil && opts.ShapeSRS != "" {
		srs = opts.ShapeSRS
	}
	params.Set("srs", srs)

	if opts != nil && opts.PointSRS != "" {
		params.Set("mocs", opts.PointSRS)
	}

	var data cercaliaInsideGeomsResponse
	if err := cercalia.Request(ctx, s.client, params, &data); err != nil {
		return nil, fmt.Errorf("geofencing request failed: %w", err)
	}

	return s.mapResponse(&data, len(shapes), len(points))
}

// CheckPoint checks if a single point is inside any of the given shapes.
// Returns the IDs of shapes that contain the point.
func (s *Service) CheckPoint(ctx context.Context, shapes []Shape, point cercalia.Coordinate) ([]string, error) {
	result, err := s.Check(ctx, shapes, []Point{{ID: "point", Coord: point}}, nil)
	if err != nil {
		return nil, err
	}

	var matchingIDs []string
	for _, m := range result.Matches {
		for _, p := range m.PointsInside {
			if p.ID == "point" {
				matchingIDs = append(matchingIDs, m.ShapeID)
				break
			}
		}
	}
	return matchingIDs, nil
}

// IsInsideCircle checks if a point is inside a circular zone.
func (s *Service) IsInsideCircle(ctx context.Context, center cercalia.Coordinate, radiusMeters float64, point cercalia.Coordinate) (bool, error) {
	circleWKT := fmt.Sprintf("CIRCLE(%v %v, %v)", center.Lng, center.Lat, radiusMeters)
	zones, err := s.CheckPoint(ctx, []Shape{{ID: "circle", WKT: circleWKT}}, point)
	if err != nil {
		return false, err
	}
	for _, z := range zones {
		if z == "circle" {
			return true, nil
		}
	}
	return false, nil
}

// IsInsidePolygon checks if a point is inside a polygon zone.
func (s *Service) IsInsidePolygon(ctx context.Context, polygonWKT string, point cercalia.Coordinate) (bool, error) {
	zones, err := s.CheckPoint(ctx, []Shape{{ID: "polygon", WKT: polygonWKT}}, point)
	if err != nil {
		return false, err
	}
	for _, z := range zones {
		if z == "polygon" {
			return true, nil
		}
	}
	return false, nil
}

// FilterPointsInShape returns only points that are inside the given shape.
func (s *Service) FilterPointsInShape(ctx context.Context, shape Shape, points []Point) ([]Point, error) {
	if len(points) == 0 {
		return []Point{}, nil
	}

	result, err := s.Check(ctx, []Shape{shape}, points, nil)
	if err != nil {
		return nil, err
	}

	// Find the match for our shape
	var match *Match
	for i := range result.Matches {
		if result.Matches[i].ShapeID == shape.ID {
			match = &result.Matches[i]
			break
		}
	}
	if match == nil {
		return []Point{}, nil
	}

	// Map back to original points
	insideIDs := make(map[string]bool)
	for _, p := range match.PointsInside {
		insideIDs[p.ID] = true
	}

	var filtered []Point
	for _, p := range points {
		if insideIDs[p.ID] {
			filtered = append(filtered, p)
		}
	}
	return filtered, nil
}

// CreateCircle creates a circular geofence shape helper.
func (s *Service) CreateCircle(id string, center cercalia.Coordinate, radiusMeters float64) Shape {
	return Shape{
		ID:  id,
		WKT: fmt.Sprintf("CIRCLE(%v %v, %v)", center.Lng, center.Lat, radiusMeters),
	}
}

// CreateRectangle creates a rectangular geofence shape helper.
func (s *Service) CreateRectangle(id string, southwest, northeast cercalia.Coordinate) Shape {
	sw := southwest
	ne := northeast
	nw := cercalia.Coordinate{Lat: ne.Lat, Lng: sw.Lng}
	se := cercalia.Coordinate{Lat: sw.Lat, Lng: ne.Lng}

	wkt := fmt.Sprintf("POLYGON((%v %v, %v %v, %v %v, %v %v, %v %v))",
		sw.Lng, sw.Lat,
		se.Lng, se.Lat,
		ne.Lng, ne.Lat,
		nw.Lng, nw.Lat,
		sw.Lng, sw.Lat)

	return Shape{ID: id, WKT: wkt}
}

// buildGeomsString builds the geoms parameter string from shapes.
// Format: [WKT|ID],[WKT|ID],...
func (s *Service) buildGeomsString(shapes []Shape) string {
	result := ""
	for i, shape := range shapes {
		if i > 0 {
			result += ","
		}
		result += fmt.Sprintf("[%s|%s]", shape.WKT, shape.ID)
	}
	return result
}

// buildMolistString builds the molist parameter string from points.
// Format: [lng,lat|ID],[lng,lat|ID],...
func (s *Service) buildMolistString(points []Point) string {
	result := ""
	for i, p := range points {
		if i > 0 {
			result += ","
		}
		result += fmt.Sprintf("[%v,%v|%s]", p.Coord.Lng, p.Coord.Lat, p.ID)
	}
	return result
}

// mapResponse maps the Cercalia insidegeoms API response to Result.
func (s *Service) mapResponse(data *cercaliaInsideGeomsResponse, totalShapes, totalPoints int) (*Result, error) {
	result := &Result{
		Matches:            []Match{},
		TotalPointsChecked: totalPoints,
		TotalShapesChecked: totalShapes,
	}

	if data.InsideGeoms == nil || data.InsideGeoms.Geometry == nil {
		return result, nil
	}

	// Handle geometry array or single geometry
	var geometries []interface{}
	switch g := data.InsideGeoms.Geometry.(type) {
	case []interface{}:
		geometries = g
	case map[string]interface{}:
		geometries = []interface{}{g}
	default:
		// Try to unmarshal
		geomBytes, err := json.Marshal(data.InsideGeoms.Geometry)
		if err != nil {
			return result, nil
		}
		if err := json.Unmarshal(geomBytes, &geometries); err != nil {
			var single map[string]interface{}
			if err := json.Unmarshal(geomBytes, &single); err == nil {
				geometries = []interface{}{single}
			}
		}
	}

	for _, g := range geometries {
		match, err := s.mapGeometry(g)
		if err != nil {
			continue
		}
		if len(match.PointsInside) > 0 {
			result.Matches = append(result.Matches, *match)
		}
	}

	return result, nil
}

// mapGeometry maps a single geometry from the Cercalia response to a Match.
func (s *Service) mapGeometry(g interface{}) (*Match, error) {
	obj, ok := g.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid geometry format")
	}

	match := &Match{
		PointsInside: []MatchedPoint{},
	}

	// Extract shape ID
	if id, ok := obj["@id"].(string); ok {
		match.ShapeID = id
	}

	// Extract WKT
	if wkt, ok := obj["wkt"]; ok {
		switch w := wkt.(type) {
		case string:
			match.ShapeWKT = w
		case map[string]interface{}:
			if val, ok := w["value"].(string); ok {
				match.ShapeWKT = val
			}
		}
	}

	// Parse molist
	if molist, ok := obj["molist"].(map[string]interface{}); ok {
		if mo, ok := molist["mo"]; ok {
			var moItems []interface{}
			switch m := mo.(type) {
			case []interface{}:
				moItems = m
			case map[string]interface{}:
				moItems = []interface{}{m}
			}

			for _, item := range moItems {
				if moObj, ok := item.(map[string]interface{}); ok {
					point, err := s.mapPoint(moObj)
					if err == nil {
						match.PointsInside = append(match.PointsInside, *point)
					}
				}
			}
		}
	}

	return match, nil
}

// mapPoint maps a single point (mo) from the Cercalia response.
func (s *Service) mapPoint(mo map[string]interface{}) (*MatchedPoint, error) {
	point := &MatchedPoint{}

	// Extract ID
	if id, ok := mo["@id"].(string); ok {
		point.ID = id
	}

	// Extract coordinates
	if coordObj, ok := mo["coord"].(map[string]interface{}); ok {
		x, xOK := coordObj["@x"]
		y, yOK := coordObj["@y"]

		if !xOK || !yOK {
			return nil, fmt.Errorf("missing coordinates for point %s", point.ID)
		}

		var lng, lat float64
		switch v := x.(type) {
		case string:
			lng, _ = strconv.ParseFloat(v, 64)
		case float64:
			lng = v
		}
		switch v := y.(type) {
		case string:
			lat, _ = strconv.ParseFloat(v, 64)
		case float64:
			lat = v
		}

		point.Coord = cercalia.Coordinate{Lat: lat, Lng: lng}
	}

	return point, nil
}
