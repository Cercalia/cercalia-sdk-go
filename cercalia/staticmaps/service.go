package staticmaps

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// Service provides static map generation operations.
type Service struct {
	client *cercalia.Client
}

// NewService creates a new StaticMaps service instance.
func NewService(client *cercalia.Client) *Service {
	return &Service{client: client}
}

// GenerateMap generates a static map with optional markers and shapes.
func (s *Service) GenerateMap(ctx context.Context, opts Options) (*Result, error) {
	coordSystem := opts.CoordinateSystem
	if coordSystem == "" {
		coordSystem = "gdd"
	}

	params := url.Values{}
	params.Set("cmd", "map")
	params.Set("mocs", coordSystem)
	params.Set("cs", coordSystem)

	// Image dimensions
	if opts.Width > 0 {
		width := opts.Width
		if width > MaxWidth {
			width = MaxWidth
		}
		params.Set("width", strconv.Itoa(width))
	}
	if opts.Height > 0 {
		height := opts.Height
		if height > MaxHeight {
			height = MaxHeight
		}
		params.Set("height", strconv.Itoa(height))
	}

	// Location by city name
	if opts.CityName != "" {
		params.Set("ctn", opts.CityName)
	}
	if opts.CountryCode != "" {
		params.Set("ctryc", opts.CountryCode)
	}

	// Map extent
	if opts.Extent != nil {
		extentStr := fmt.Sprintf("%v,%v|%v,%v",
			opts.Extent.UpperLeft.Lat, opts.Extent.UpperLeft.Lng,
			opts.Extent.LowerRight.Lat, opts.Extent.LowerRight.Lng)
		params.Set("extent", extentStr)
	}

	// Center coordinate
	if opts.Center != nil {
		params.Set("mo", fmt.Sprintf("%v,%v", opts.Center.Lat, opts.Center.Lng))
	}

	// Label options
	if opts.LabelOp != nil {
		params.Set("labelop", strconv.Itoa(*opts.LabelOp))
	}

	// Markers
	if len(opts.Markers) > 0 {
		params.Set("molist", s.formatMarkers(opts.Markers))
	}

	// Shapes
	if len(opts.Shapes) > 0 {
		params.Set("shape", s.formatShapes(opts.Shapes))
	}

	var data cercaliaStaticMapResponse
	if err := cercalia.Request(ctx, s.client, params, &data); err != nil {
		return nil, fmt.Errorf("static map request failed: %w", err)
	}

	// Handle image download if requested
	if opts.ReturnImage {
		return s.handleImageResponse(ctx, &data, opts, params)
	}

	// Handle candidates case
	if data.Candidates != nil && data.Map == nil {
		return s.handleCandidates(ctx, &data, opts)
	}

	if data.Map == nil || data.Map.Img == nil {
		return nil, fmt.Errorf("no map data in response")
	}

	return s.parseMapResponse(&data)
}

// GenerateCityMap generates a map centered on a city.
func (s *Service) GenerateCityMap(ctx context.Context, cityName, countryCode string, width, height int) (*Result, error) {
	return s.GenerateMap(ctx, Options{
		CityName:    cityName,
		CountryCode: countryCode,
		Width:       width,
		Height:      height,
	})
}

// GenerateMapWithCircle generates a map with a circle shape.
func (s *Service) GenerateMapWithCircle(ctx context.Context, center cercalia.Coordinate, radius float64, style *ShapeStyle, width, height int) (*Result, error) {
	outlineColor := defaultOutlineColor()
	fillColor := defaultFillColor()
	outlineSize := 2

	if style != nil {
		if style.OutlineColor != nil {
			outlineColor = *style.OutlineColor
		}
		if style.FillColor != nil {
			fillColor = *style.FillColor
		}
		if style.OutlineSize > 0 {
			outlineSize = style.OutlineSize
		}
	}

	circle := Circle{
		BaseShape: BaseShape{
			OutlineColor: outlineColor,
			OutlineSize:  outlineSize,
			FillColor:    fillColor,
		},
		Center: center,
		Radius: radius,
	}

	return s.GenerateMap(ctx, Options{
		Center:           &center,
		Shapes:           []Shape{circle},
		Width:            width,
		Height:           height,
		CoordinateSystem: "gdd",
	})
}

// GenerateMapWithRectangle generates a map with a rectangle shape.
func (s *Service) GenerateMapWithRectangle(ctx context.Context, upperLeft, lowerRight cercalia.Coordinate, style *ShapeStyle, cityName string, width, height int) (*Result, error) {
	outlineColor := defaultOutlineColor()
	fillColor := defaultFillColor()
	outlineSize := 3

	if style != nil {
		if style.OutlineColor != nil {
			outlineColor = *style.OutlineColor
		}
		if style.FillColor != nil {
			fillColor = *style.FillColor
		}
		if style.OutlineSize > 0 {
			outlineSize = style.OutlineSize
		}
	}

	rect := Rectangle{
		BaseShape: BaseShape{
			OutlineColor: outlineColor,
			OutlineSize:  outlineSize,
			FillColor:    fillColor,
		},
		UpperLeft:  upperLeft,
		LowerRight: lowerRight,
	}

	return s.GenerateMap(ctx, Options{
		CityName: cityName,
		Shapes:   []Shape{rect},
		Width:    width,
		Height:   height,
	})
}

// GenerateMapWithPolyline generates a map with a polyline shape.
func (s *Service) GenerateMapWithPolyline(ctx context.Context, coordinates []cercalia.Coordinate, style *ShapeStyle, width, height int) (*Result, error) {
	outlineColor := defaultOutlineColor()
	outlineSize := 2

	if style != nil {
		if style.OutlineColor != nil {
			outlineColor = *style.OutlineColor
		}
		if style.OutlineSize > 0 {
			outlineSize = style.OutlineSize
		}
	}

	polyline := Polyline{
		BaseShape: BaseShape{
			OutlineColor: outlineColor,
			OutlineSize:  outlineSize,
			FillColor:    outlineColor,
		},
		Coordinates: coordinates,
	}

	// Calculate extent from coordinates
	extent := calculateExtent(coordinates, 0.01)
	labelOp := 0

	return s.GenerateMap(ctx, Options{
		Extent:           &extent,
		Shapes:           []Shape{polyline},
		Width:            width,
		Height:           height,
		CoordinateSystem: "gdd",
		LabelOp:          &labelOp,
	})
}

// GenerateMapWithMarkers generates a map with markers.
func (s *Service) GenerateMapWithMarkers(ctx context.Context, markers []Marker, width, height int) (*Result, error) {
	coords := make([]cercalia.Coordinate, len(markers))
	for i, m := range markers {
		coords[i] = m.Coord
	}

	extent := calculateExtent(coords, 0.01)

	return s.GenerateMap(ctx, Options{
		Extent:           &extent,
		Markers:          markers,
		Width:            width,
		Height:           height,
		CoordinateSystem: "gdd",
	})
}

// GenerateMapWithLabel generates a map with a label.
func (s *Service) GenerateMapWithLabel(ctx context.Context, center cercalia.Coordinate, text string, style *ShapeStyle, width, height int) (*Result, error) {
	outlineColor := RGBAColor{R: 0, G: 0, B: 0}
	fillColor := RGBAColor{R: 255, G: 255, B: 255}
	outlineSize := 1

	if style != nil {
		if style.OutlineColor != nil {
			outlineColor = *style.OutlineColor
		}
		if style.FillColor != nil {
			fillColor = *style.FillColor
		}
		if style.OutlineSize > 0 {
			outlineSize = style.OutlineSize
		}
	}

	label := Label{
		BaseShape: BaseShape{
			OutlineColor: outlineColor,
			OutlineSize:  outlineSize,
			FillColor:    fillColor,
		},
		Center: center,
		Text:   text,
	}

	return s.GenerateMap(ctx, Options{
		Center:           &center,
		Shapes:           []Shape{label},
		Width:            width,
		Height:           height,
		CoordinateSystem: "gdd",
	})
}

// GenerateMapWithSector generates a map with a sector shape.
func (s *Service) GenerateMapWithSector(ctx context.Context, center cercalia.Coordinate, innerRadius, outerRadius, startAngle, endAngle float64, style *ShapeStyle, width, height int) (*Result, error) {
	outlineColor := defaultOutlineColor()
	fillColor := defaultFillColor()
	outlineSize := 2

	if style != nil {
		if style.OutlineColor != nil {
			outlineColor = *style.OutlineColor
		}
		if style.FillColor != nil {
			fillColor = *style.FillColor
		}
		if style.OutlineSize > 0 {
			outlineSize = style.OutlineSize
		}
	}

	sector := Sector{
		BaseShape: BaseShape{
			OutlineColor: outlineColor,
			OutlineSize:  outlineSize,
			FillColor:    fillColor,
		},
		Center:      center,
		InnerRadius: innerRadius,
		OuterRadius: outerRadius,
		StartAngle:  startAngle,
		EndAngle:    endAngle,
	}

	return s.GenerateMap(ctx, Options{
		Center:           &center,
		Shapes:           []Shape{sector},
		Width:            width,
		Height:           height,
		CoordinateSystem: "gdd",
	})
}

// GenerateMapWithLine generates a map with a line between two points.
func (s *Service) GenerateMapWithLine(ctx context.Context, start, end cercalia.Coordinate, style *ShapeStyle, width, height int) (*Result, error) {
	outlineColor := defaultOutlineColor()
	outlineSize := 2

	if style != nil {
		if style.OutlineColor != nil {
			outlineColor = *style.OutlineColor
		}
		if style.OutlineSize > 0 {
			outlineSize = style.OutlineSize
		}
	}

	line := Line{
		BaseShape: BaseShape{
			OutlineColor: outlineColor,
			OutlineSize:  outlineSize,
			FillColor:    RGBAColor{R: 0, G: 0, B: 0},
		},
		Start: start,
		End:   end,
	}

	extent := calculateExtent([]cercalia.Coordinate{start, end}, 0.01)

	return s.GenerateMap(ctx, Options{
		Extent:           &extent,
		Shapes:           []Shape{line},
		Width:            width,
		Height:           height,
		CoordinateSystem: "gdd",
	})
}

// DownloadImage downloads the map image from the given URL.
func (s *Service) DownloadImage(ctx context.Context, imageURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to download image: %s", resp.Status)
	}

	return io.ReadAll(resp.Body)
}

// GenerateMapAsImage generates a map and returns image data directly.
func (s *Service) GenerateMapAsImage(ctx context.Context, opts Options) (*Result, error) {
	opts.ReturnImage = true
	return s.GenerateMap(ctx, opts)
}

// ShapeStyle configures shape appearance.
type ShapeStyle struct {
	OutlineColor *RGBAColor
	OutlineSize  int
	FillColor    *RGBAColor
}

// =============================================================================
// Private Helper Methods
// =============================================================================

func (s *Service) formatColor(color RGBAColor) string {
	if color.A != nil {
		return fmt.Sprintf("%d,%d,%d,%d", color.R, color.G, color.B, *color.A)
	}
	return fmt.Sprintf("%d,%d,%d", color.R, color.G, color.B)
}

func (s *Service) formatMarkers(markers []Marker) string {
	var parts []string
	for _, m := range markers {
		coord := fmt.Sprintf("%v,%v", m.Coord.Lat, m.Coord.Lng)
		if m.Icon != nil {
			parts = append(parts, fmt.Sprintf("[%s|%d]", coord, *m.Icon))
		} else {
			parts = append(parts, fmt.Sprintf("[%s]", coord))
		}
	}
	return strings.Join(parts, ",")
}

func (s *Service) formatShapes(shapes []Shape) string {
	var parts []string
	for _, shape := range shapes {
		parts = append(parts, s.formatShape(shape))
	}
	return strings.Join(parts, ",")
}

func (s *Service) formatShape(shape Shape) string {
	outlineColor := s.formatColor(shape.getOutlineColor())
	outlineSize := shape.getOutlineSize()
	fillColor := s.formatColor(shape.getFillColor())

	switch sh := shape.(type) {
	case Circle:
		return fmt.Sprintf("[%s|%d|%s|CIRCLE|%v,%v|%v]",
			outlineColor, outlineSize, fillColor,
			sh.Center.Lat, sh.Center.Lng, sh.Radius)

	case Rectangle:
		return fmt.Sprintf("[%s|%d|%s|RECTANGLE|%v,%v|%v,%v]",
			outlineColor, outlineSize, fillColor,
			sh.UpperLeft.Lat, sh.UpperLeft.Lng,
			sh.LowerRight.Lat, sh.LowerRight.Lng)

	case Sector:
		return fmt.Sprintf("[%s|%d|%s|SECTOR|%v,%v|%v|%v|%v|%v]",
			outlineColor, outlineSize, fillColor,
			sh.Center.Lat, sh.Center.Lng,
			sh.InnerRadius, sh.OuterRadius, sh.StartAngle, sh.EndAngle)

	case Line:
		return fmt.Sprintf("[%s|%d|%s|LINE|%v,%v|%v,%v]",
			outlineColor, outlineSize, fillColor,
			sh.Start.Lat, sh.Start.Lng,
			sh.End.Lat, sh.End.Lng)

	case Polyline:
		var coords []string
		for _, c := range sh.Coordinates {
			coords = append(coords, fmt.Sprintf("%v,%v", c.Lat, c.Lng))
		}
		return fmt.Sprintf("[%s|%d|%s|POLYLINE|%s]",
			outlineColor, outlineSize, fillColor,
			strings.Join(coords, "|"))

	case Label:
		return fmt.Sprintf("[%s|%d|%s|LABEL|%v,%v|%s]",
			outlineColor, outlineSize, fillColor,
			sh.Center.Lat, sh.Center.Lng, sh.Text)

	default:
		return ""
	}
}

func (s *Service) handleImageResponse(ctx context.Context, data *cercaliaStaticMapResponse, opts Options, params url.Values) (*Result, error) {
	// Handle candidates case
	if data.Candidates != nil && data.Map == nil {
		candidates := data.Candidates.Candidate
		if len(candidates) > 0 {
			ctcValue := s.findCTCParam(candidates[0])
			if ctcValue != "" {
				newParams := url.Values{}
				newParams.Set("cmd", "map")
				newParams.Set("mocs", opts.CoordinateSystem)
				if newParams.Get("mocs") == "" {
					newParams.Set("mocs", "gdd")
				}
				newParams.Set("ctc", ctcValue)
				if opts.Width > 0 {
					newParams.Set("width", strconv.Itoa(min(opts.Width, MaxWidth)))
				}
				if opts.Height > 0 {
					newParams.Set("height", strconv.Itoa(min(opts.Height, MaxHeight)))
				}

				var retryData cercaliaStaticMapResponse
				if err := cercalia.Request(ctx, s.client, newParams, &retryData); err != nil {
					return nil, err
				}

				if retryData.Map != nil && retryData.Map.Img != nil && retryData.Map.Img.Href != "" {
					return s.downloadImageFromHref(ctx, retryData.Map.Img.Href)
				}
			}
		}
		return nil, fmt.Errorf("no valid candidate found for image generation")
	}

	// If we have map data, download from href
	if data.Map != nil && data.Map.Img != nil && data.Map.Img.Href != "" {
		return s.downloadImageFromHref(ctx, data.Map.Img.Href)
	}

	return nil, fmt.Errorf("no image data available in response")
}

func (s *Service) downloadImageFromHref(ctx context.Context, href string) (*Result, error) {
	baseURL := s.client.BaseURL()
	imageURL := baseURL[:strings.Index(baseURL, "/services")] + href

	imageData, err := s.DownloadImage(ctx, imageURL)
	if err != nil {
		return nil, err
	}

	return &Result{
		ImageData: imageData,
		Format:    "gif",
	}, nil
}

func (s *Service) handleCandidates(ctx context.Context, data *cercaliaStaticMapResponse, opts Options) (*Result, error) {
	candidates := data.Candidates.Candidate
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no map data in response - received candidates but no valid ctc parameter")
	}

	ctcValue := s.findCTCParam(candidates[0])
	if ctcValue == "" {
		return nil, fmt.Errorf("no map data in response - received candidates but no valid ctc parameter")
	}

	newParams := url.Values{}
	newParams.Set("cmd", "map")
	newParams.Set("ctc", ctcValue)

	if opts.Width > 0 {
		newParams.Set("width", strconv.Itoa(min(opts.Width, MaxWidth)))
	}
	if opts.Height > 0 {
		newParams.Set("height", strconv.Itoa(min(opts.Height, MaxHeight)))
	}
	if opts.CoordinateSystem != "" {
		newParams.Set("mocs", opts.CoordinateSystem)
		newParams.Set("cs", opts.CoordinateSystem)
	}
	if len(opts.Shapes) > 0 {
		newParams.Set("shape", s.formatShapes(opts.Shapes))
	}
	if len(opts.Markers) > 0 {
		newParams.Set("molist", s.formatMarkers(opts.Markers))
	}

	var retryData cercaliaStaticMapResponse
	if err := cercalia.Request(ctx, s.client, newParams, &retryData); err != nil {
		return nil, err
	}

	if retryData.Map == nil || retryData.Map.Img == nil {
		return nil, fmt.Errorf("no map data in response after retry")
	}

	return s.parseMapResponse(&retryData)
}

func (s *Service) findCTCParam(candidate candidateData) string {
	if candidate.URLParams == nil {
		return ""
	}
	for _, p := range candidate.URLParams.Param {
		if p.Name == "ctc" {
			return p.Value
		}
	}
	return ""
}

func (s *Service) parseMapResponse(data *cercaliaStaticMapResponse) (*Result, error) {
	mapInfo := data.Map
	img := mapInfo.Img

	baseURL := s.client.BaseURL()
	baseOrigin := baseURL[:strings.Index(baseURL, "/services")]
	imageURL := baseOrigin + img.Href

	result := &Result{
		ImageURL:  imageURL,
		ImagePath: img.Href,
		Format:    img.Format,
	}

	// Parse dimensions
	if img.Width != "" {
		result.Width, _ = strconv.Atoi(img.Width)
	}
	if img.Height != "" {
		result.Height, _ = strconv.Atoi(img.Height)
	}
	if img.Scale != "" {
		result.Scale, _ = strconv.Atoi(img.Scale)
	}

	// Parse center
	if img.Center != "" {
		parts := strings.Split(img.Center, ",")
		if len(parts) == 2 {
			lng, _ := strconv.ParseFloat(parts[0], 64)
			lat, _ := strconv.ParseFloat(parts[1], 64)
			result.Center = &cercalia.Coordinate{Lat: lat, Lng: lng}
		}
	}

	// Parse extent
	if img.Extent != nil && len(img.Extent.Coord) >= 2 {
		ulX, _ := strconv.ParseFloat(img.Extent.Coord[0].X, 64)
		ulY, _ := strconv.ParseFloat(img.Extent.Coord[0].Y, 64)
		lrX, _ := strconv.ParseFloat(img.Extent.Coord[1].X, 64)
		lrY, _ := strconv.ParseFloat(img.Extent.Coord[1].Y, 64)
		result.Extent = &Extent{
			UpperLeft:  cercalia.Coordinate{Lat: ulY, Lng: ulX},
			LowerRight: cercalia.Coordinate{Lat: lrY, Lng: lrX},
		}
	}

	// Parse label
	if mapInfo.Label != nil && mapInfo.Label.Value != "" {
		result.Label = mapInfo.Label.Value
	}

	return result, nil
}

func defaultOutlineColor() RGBAColor {
	return RGBAColor{R: 255, G: 0, B: 0}
}

func defaultFillColor() RGBAColor {
	alpha := 128
	return RGBAColor{R: 0, G: 255, B: 0, A: &alpha}
}

func calculateExtent(coords []cercalia.Coordinate, padding float64) Extent {
	if len(coords) == 0 {
		return Extent{}
	}

	minLat, maxLat := coords[0].Lat, coords[0].Lat
	minLng, maxLng := coords[0].Lng, coords[0].Lng

	for _, c := range coords[1:] {
		if c.Lat < minLat {
			minLat = c.Lat
		}
		if c.Lat > maxLat {
			maxLat = c.Lat
		}
		if c.Lng < minLng {
			minLng = c.Lng
		}
		if c.Lng > maxLng {
			maxLng = c.Lng
		}
	}

	return Extent{
		UpperLeft:  cercalia.Coordinate{Lat: maxLat + padding, Lng: minLng - padding},
		LowerRight: cercalia.Coordinate{Lat: minLat - padding, Lng: maxLng + padding},
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
