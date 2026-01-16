// Package routing provides routing/directions functionality for the Cercalia API.
package routing

import (
	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// VehicleType represents the type of vehicle for routing.
type VehicleType string

// Vehicle types.
const (
	VehicleTypeCar     VehicleType = "car"
	VehicleTypeTruck   VehicleType = "truck"
	VehicleTypeWalking VehicleType = "walking"
)

// RouteNetwork represents the network type for routing.
type RouteNetwork string

// Network types.
const (
	// NetworkCar is the standard car network (default).
	NetworkCar RouteNetwork = "car"
	// NetworkLogistics is the truck/logistics network with weight/height restrictions.
	NetworkLogistics RouteNetwork = "logistics"
	// NetworkESPW is the Spanish walking network.
	NetworkESPW RouteNetwork = "espw"
	// NetworkUSAW is the USA walking network.
	NetworkUSAW RouteNetwork = "usaw"
)

// RouteWeight represents the optimization criteria for route calculation.
type RouteWeight string

// Route weight/optimization criteria.
const (
	// WeightTime optimizes for shortest time.
	WeightTime RouteWeight = "time"
	// WeightDistance optimizes for shortest distance.
	WeightDistance RouteWeight = "distance"
	// WeightMoney optimizes for lowest toll cost.
	WeightMoney RouteWeight = "money"
	// WeightRealtime uses real-time traffic data.
	WeightRealtime RouteWeight = "realtime"
	// WeightFast calculates fast route (may be longer in distance).
	WeightFast RouteWeight = "fast"
	// WeightShort calculates short route (may be longer in time).
	WeightShort RouteWeight = "short"
	// WeightSPTime uses scheduled/predictive time (requires DepartureTime).
	WeightSPTime RouteWeight = "sptime"
	// WeightSPMoney uses scheduled/predictive toll cost (requires DepartureTime).
	WeightSPMoney RouteWeight = "spmoney"
	// WeightTimeRimp uses time with traffic impedance.
	WeightTimeRimp RouteWeight = "timerimp"
)

// RouteResult represents the result of a route calculation.
type RouteResult struct {
	// WKT is the route geometry in Well-Known Text format (MULTILINESTRING).
	WKT string `json:"wkt"`
	// Distance is the total route distance in meters.
	Distance float64 `json:"distance"`
	// Duration is the total route duration in seconds.
	Duration float64 `json:"duration"`
	// Steps contains turn-by-turn instructions (when report=1).
	Steps []RouteStep `json:"steps,omitempty"`
	// Origin is the starting coordinate.
	Origin cercalia.Coordinate `json:"origin"`
	// Destination is the ending coordinate.
	Destination cercalia.Coordinate `json:"destination"`
	// Waypoints are intermediate stops on the route.
	Waypoints []cercalia.Coordinate `json:"waypoints,omitempty"`
	// TollCost is the estimated toll cost (when available).
	TollCost *float64 `json:"tollCost,omitempty"`
	// Currency is the currency code for TollCost (e.g., "EUR").
	Currency *string `json:"currency,omitempty"`
}

// RouteStep represents a single step in turn-by-turn directions.
type RouteStep struct {
	// Instruction is the human-readable turn instruction.
	Instruction string `json:"instruction"`
	// Distance is the distance of this step in meters.
	Distance float64 `json:"distance"`
	// Duration is the duration of this step in seconds.
	Duration float64 `json:"duration"`
	// Coord is the coordinate at the start of this step.
	Coord cercalia.Coordinate `json:"coord"`
}

// Params holds the parameters for a routing request.
type Params struct {
	// VehicleType is the type of vehicle (car, truck, walking).
	VehicleType VehicleType
	// Weight is the optimization criteria.
	Weight RouteWeight
	// AvoidTolls when true optimizes to avoid toll roads.
	AvoidTolls bool
	// Report when true includes turn-by-turn directions.
	Report bool
	// Net is the network type for routing.
	Net RouteNetwork
	// DepartureTime in ISO 8601 format (required for sptime/spmoney weights).
	DepartureTime string
	// Alternatives is the number of alternative routes to calculate (1-3).
	Alternatives int
	// Direction is the route direction (forward or backward).
	Direction string
	// Reorder enables waypoint reordering for optimal route (TSP).
	Reorder bool
	// StartWindow is the start of time window for optimization (HH:MM format).
	StartWindow string
	// EndWindow is the end of time window for optimization (HH:MM format).
	EndWindow string
	// BlockRealtime when true blocks real-time traffic considerations.
	BlockRealtime bool
	// AvoidRealtime when true avoids real-time traffic considerations.
	AvoidRealtime bool
	// BlockFerries when true blocks ferry routes.
	BlockFerries bool
	// AvoidFerries when true avoids ferry routes when possible.
	AvoidFerries bool

	// Truck specific options (dimensions in SI units)
	// TruckWeight is the total truck weight in kg.
	TruckWeight int
	// TruckAxleWeight is the axle weight in kg.
	TruckAxleWeight int
	// TruckHeight is the truck height in cm.
	TruckHeight int
	// TruckWidth is the truck width in cm.
	TruckWidth int
	// TruckLength is the truck length in cm.
	TruckLength int
	// TruckMaxVelocity is the max velocity in km/h.
	TruckMaxVelocity int

	// Truck restriction handling
	BlockTruckWeight     bool
	AvoidTruckWeight     bool
	BlockTruckAxleWeight bool
	AvoidTruckAxleWeight bool
	BlockTruckHeight     bool
	AvoidTruckHeight     bool
	BlockTruckLength     bool
	AvoidTruckLength     bool
	BlockTruckWidth      bool
	AvoidTruckWidth      bool
}

// DistanceTime represents a simple distance/time result.
type DistanceTime struct {
	// Distance in meters.
	Distance float64 `json:"distance"`
	// Duration in seconds.
	Duration float64 `json:"duration"`
}

// ============================================================================
// Internal types for parsing Cercalia JSON responses
// ============================================================================

type cercaliaRoutingResponse struct {
	Route *cercaliaRoute `json:"route,omitempty"`
}

type cercaliaRoute struct {
	ID         string            `json:"@id,omitempty"`
	Dist       string            `json:"@dist,omitempty"`
	Time       string            `json:"@time,omitempty"`
	TotalTime  string            `json:"@totaltime,omitempty"`
	Weight     string            `json:"@weight,omitempty"`
	ICost      string            `json:"@icost,omitempty"`
	IWeight    string            `json:"@iweight,omitempty"`
	HasTolls   string            `json:"@hastolls,omitempty"`
	HasFerries string            `json:"@hasferries,omitempty"`
	Realtime   string            `json:"@realtime,omitempty"`
	Currency   string            `json:"@currency,omitempty"`
	BreakTime  string            `json:"@breaktime,omitempty"`
	Orig       string            `json:"@orig,omitempty"`
	Dest       string            `json:"@dest,omitempty"`
	Stages     *cercaliaStages   `json:"stages,omitempty"`
	StopList   *cercaliaStopList `json:"stoplist,omitempty"`
}

type cercaliaStages struct {
	Stage []cercaliaStage `json:"stage,omitempty"`
}

type cercaliaStage struct {
	Orig       string       `json:"@orig,omitempty"`
	Dest       string       `json:"@dest,omitempty"`
	Dist       string       `json:"@dist,omitempty"`
	Time       string       `json:"@time,omitempty"`
	TotalTime  string       `json:"@totaltime,omitempty"`
	Weight     string       `json:"@weight,omitempty"`
	ICost      string       `json:"@icost,omitempty"`
	IWeight    string       `json:"@iweight,omitempty"`
	HasTolls   string       `json:"@hastolls,omitempty"`
	HasFerries string       `json:"@hasferries,omitempty"`
	Realtime   string       `json:"@realtime,omitempty"`
	OrigStopID string       `json:"@orig_stop_id,omitempty"`
	DestStopID string       `json:"@dest_stop_id,omitempty"`
	WKT        *cercaliaWKT `json:"wkt,omitempty"`
}

type cercaliaWKT struct {
	Value     string `json:"value,omitempty"`
	Valor     string `json:"$valor,omitempty"`
	CS        string `json:"@cs,omitempty"`
	Tolerance string `json:"@tolerance,omitempty"`
}

type cercaliaStopList struct {
	Stop []cercaliaStop `json:"stop,omitempty"`
}

type cercaliaStop struct {
	ID string          `json:"@id,omitempty"`
	By string          `json:"@by,omitempty"`
	MO *cercaliaStopMO `json:"mo,omitempty"`
}

type cercaliaStopMO struct {
	ID    string                  `json:"@id,omitempty"`
	Coord *cercalia.CercaliaCoord `json:"coord,omitempty"`
}
