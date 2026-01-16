package routing

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// Service handles communication with the routing methods of the Cercalia API.
type Service struct {
	client *cercalia.Client
}

// NewService creates a new routing service.
func NewService(client *cercalia.Client) *Service {
	return &Service{client: client}
}

// CalculateRoute calculates a route between origin and destination with optional waypoints.
func (s *Service) CalculateRoute(ctx context.Context, origin, destination cercalia.Coordinate, waypoints []cercalia.Coordinate, params Params) (*RouteResult, error) {
	q := url.Values{}
	q.Set("cmd", "route")
	q.Set("v", "1")
	q.Set("srs", "EPSG:4326")
	q.Set("mocs", "gdd")
	q.Set("mo_o", formatCoord(origin))
	q.Set("mo_d", formatCoord(destination))
	q.Set("stagegeometry", "1")
	q.Set("stagegeometrysrs", "EPSG:4326")
	q.Set("lang", "en")

	// Weight/optimization
	if params.AvoidTolls {
		q.Set("weight", "money")
	} else if params.Weight != "" {
		q.Set("weight", string(params.Weight))
	} else {
		q.Set("weight", "time")
	}

	// Report (turn-by-turn)
	if params.Report {
		q.Set("report", "1")
	} else {
		q.Set("report", "0")
	}

	// Waypoints
	for i, wp := range waypoints {
		q.Set(fmt.Sprintf("mo_%d", i+1), formatCoord(wp))
	}

	// Truck options
	if params.VehicleType == VehicleTypeTruck {
		q.Set("net", "logistics")

		// Physical dimensions (conversions: kg -> tons, cm -> meters)
		if params.TruckWeight > 0 {
			q.Set("vweight", strconv.FormatFloat(float64(params.TruckWeight)/1000, 'f', -1, 64))
		}
		if params.TruckAxleWeight > 0 {
			q.Set("vaxleweight", strconv.FormatFloat(float64(params.TruckAxleWeight)/1000, 'f', -1, 64))
		}
		if params.TruckHeight > 0 {
			q.Set("vheight", strconv.FormatFloat(float64(params.TruckHeight)/100, 'f', -1, 64))
		}
		if params.TruckWidth > 0 {
			q.Set("vwidth", strconv.FormatFloat(float64(params.TruckWidth)/100, 'f', -1, 64))
		}
		if params.TruckLength > 0 {
			q.Set("vlength", strconv.FormatFloat(float64(params.TruckLength)/100, 'f', -1, 64))
		}
		if params.TruckMaxVelocity > 0 {
			q.Set("vmaxvel", strconv.Itoa(params.TruckMaxVelocity))
		}

		// Restriction handling
		applyRestriction(q, "vweight", params.BlockTruckWeight, params.AvoidTruckWeight)
		applyRestriction(q, "vaxleweight", params.BlockTruckAxleWeight, params.AvoidTruckAxleWeight)
		applyRestriction(q, "vheight", params.BlockTruckHeight, params.AvoidTruckHeight)
		applyRestriction(q, "vwidth", params.BlockTruckWidth, params.AvoidTruckWidth)
		applyRestriction(q, "vlength", params.BlockTruckLength, params.AvoidTruckLength)
	} else if params.Net != "" {
		q.Set("net", string(params.Net))
	}

	var response cercaliaRoutingResponse
	err := cercalia.Request(ctx, s.client, q, &response)
	if err != nil {
		return nil, fmt.Errorf("routing request failed: %w", err)
	}

	if response.Route == nil {
		return nil, fmt.Errorf("no route found")
	}

	route := response.Route

	// Combine WKT from all stages into a single MULTILINESTRING
	wkt := combineStageWKTs(route.Stages)

	// Parse distance (km -> m)
	distance := parseFloat(route.Dist) * 1000

	// Parse duration
	duration := parseTime(route.Time)

	result := &RouteResult{
		WKT:         wkt,
		Distance:    distance,
		Duration:    duration,
		Steps:       []RouteStep{},
		Origin:      origin,
		Destination: destination,
		Waypoints:   waypoints,
	}

	// Parse toll cost if available
	if route.ICost != "" {
		cost := parseFloat(route.ICost)
		if cost > 0 {
			result.TollCost = &cost
		}
	}
	if route.Currency != "" {
		result.Currency = &route.Currency
	}

	return result, nil
}

// GetDistanceTime calculates just the distance and time between two points.
func (s *Service) GetDistanceTime(ctx context.Context, origin, destination cercalia.Coordinate, vehicleType VehicleType) (*DistanceTime, error) {
	q := url.Values{}
	q.Set("cmd", "route")
	q.Set("v", "1")
	q.Set("srs", "EPSG:4326")
	q.Set("mocs", "gdd")
	q.Set("mo_o", formatCoord(origin))
	q.Set("mo_d", formatCoord(destination))
	q.Set("weight", "time")
	q.Set("stagegeometry", "0")
	q.Set("report", "0")

	if vehicleType == VehicleTypeTruck {
		q.Set("net", "logistics")
	}

	var response cercaliaRoutingResponse
	err := cercalia.Request(ctx, s.client, q, &response)
	if err != nil {
		return nil, fmt.Errorf("distance/time request failed: %w", err)
	}

	if response.Route == nil {
		return nil, fmt.Errorf("no route found")
	}

	return &DistanceTime{
		Distance: parseFloat(response.Route.Dist) * 1000,
		Duration: parseTime(response.Route.Time),
	}, nil
}

// formatCoord formats a coordinate as "lat,lng" for the API.
func formatCoord(c cercalia.Coordinate) string {
	return fmt.Sprintf("%f,%f", c.Lat, c.Lng)
}

// applyRestriction adds block/avoid parameters for truck restrictions.
func applyRestriction(q url.Values, key string, block, avoid bool) {
	if block {
		q.Set("block"+key, "true")
	}
	// Default to avoid if not explicitly blocked, or if avoid is explicitly true
	if avoid || (!block && !avoid) {
		q.Set("avoid"+key, "true")
	}
}

// combineStageWKTs combines WKT linestrings from all stages into a MULTILINESTRING.
func combineStageWKTs(stages *cercaliaStages) string {
	if stages == nil || len(stages.Stage) == 0 {
		return ""
	}

	linePattern := regexp.MustCompile(`LINESTRING\s*\((.*)\)`)
	var lineStrings []string

	for _, stage := range stages.Stage {
		if stage.WKT == nil {
			continue
		}
		wkt := stage.WKT.Value
		if wkt == "" {
			wkt = stage.WKT.Valor
		}
		if wkt == "" {
			continue
		}

		match := linePattern.FindStringSubmatch(wkt)
		if match != nil && len(match) > 1 {
			lineStrings = append(lineStrings, "("+match[1]+")")
		}
	}

	if len(lineStrings) == 0 {
		return ""
	}

	return "MULTILINESTRING(" + strings.Join(lineStrings, ", ") + ")"
}

// parseTime parses a time string in HH:MM:SS or seconds format.
func parseTime(timeStr string) float64 {
	if timeStr == "" {
		return 0
	}
	if strings.Contains(timeStr, ":") {
		parts := strings.Split(timeStr, ":")
		var total float64
		if len(parts) == 3 {
			h, _ := strconv.ParseFloat(parts[0], 64)
			m, _ := strconv.ParseFloat(parts[1], 64)
			sec, _ := strconv.ParseFloat(parts[2], 64)
			total = h*3600 + m*60 + sec
		} else if len(parts) == 2 {
			m, _ := strconv.ParseFloat(parts[0], 64)
			sec, _ := strconv.ParseFloat(parts[1], 64)
			total = m*60 + sec
		}
		return total
	}
	val, _ := strconv.ParseFloat(timeStr, 64)
	return val
}

// parseFloat parses a string to float64, returning 0 on error.
func parseFloat(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}
