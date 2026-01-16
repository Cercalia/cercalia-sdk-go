// Package suggest provides address and POI autocomplete using Cercalia Suggest API.
//
// This service provides real-time autocomplete suggestions for addresses,
// streets, cities, and POIs. It's designed for typeahead search experiences.
//
// Key Features:
//   - Street suggestions: Autocomplete street names with house number availability
//   - City suggestions: Find cities/localities by partial name
//   - POI suggestions: Search points of interest with category filtering
//   - Geocoding: Convert suggestions to precise coordinates
package suggest

import (
	"github.com/cercalia/cercalia-sdk-go/cercalia"
)

// GeoType defines the type of geographic entity to search for.
type GeoType string

const (
	// GeoTypeStreet searches for streets only.
	GeoTypeStreet GeoType = "st"
	// GeoTypeCity searches for cities/localities only.
	GeoTypeCity GeoType = "ct"
	// GeoTypePOI searches for points of interest only.
	GeoTypePOI GeoType = "poi"
	// GeoTypeAll searches for all types.
	GeoTypeAll GeoType = "all"
)

// ResultType indicates the type of suggestion returned.
type ResultType string

const (
	// ResultTypeStreet indicates a street suggestion.
	ResultTypeStreet ResultType = "street"
	// ResultTypeCity indicates a city/locality suggestion.
	ResultTypeCity ResultType = "city"
	// ResultTypePOI indicates a point of interest suggestion.
	ResultTypePOI ResultType = "poi"
	// ResultTypeAddress indicates a complete address suggestion.
	ResultTypeAddress ResultType = "address"
)

// Options configures a suggest search request.
type Options struct {
	// Text is the search query (required).
	Text string
	// GeoType filters results by geographic type.
	GeoType GeoType
	// CountryCode filters results by country (ISO 3166-1 alpha-3, e.g., "ESP").
	CountryCode string
	// RegionCode filters results by region.
	RegionCode string
	// SubregionCode filters results by subregion/province.
	SubregionCode string
	// MunicipalityCode filters results by municipality.
	MunicipalityCode string
	// StreetCode filters results by street.
	StreetCode string
	// PostalCodePrefix filters results by postal code prefix.
	PostalCodePrefix string
	// Language sets the response language.
	Language string
	// Center sets the proximity search center point.
	Center *cercalia.Coordinate
	// Radius sets the proximity search radius in meters.
	Radius float64
	// POICategories filters POI results by category codes.
	POICategories []string
}

// GeocodeOptions configures a geocode request.
type GeocodeOptions struct {
	// CityCode is the city/locality code from a suggestion.
	CityCode string
	// PostalCode is the postal code.
	PostalCode string
	// StreetCode is the street code from a suggestion.
	StreetCode string
	// StreetNumber is the house number to geocode.
	StreetNumber string
	// CountryCode is the country code (ISO 3166-1 alpha-3).
	CountryCode string
}

// Result represents a normalized suggestion result from Cercalia Suggest API.
//
// GOLDEN RULES COMPLIANCE:
//   - Uses *Code suffix for all identifiers (not *Id)
//   - Direct 1:1 mapping from API fields
//   - No fallbacks between administrative levels
type Result struct {
	// ID is the unique identifier for this suggestion.
	ID string `json:"id"`
	// DisplayText is the human-readable display text built from address components.
	DisplayText string `json:"displayText"`
	// Type indicates the type of suggestion: street, city, poi, or address.
	Type ResultType `json:"type"`
	// Street contains street information (from calle_* fields).
	Street *StreetInfo `json:"street,omitempty"`
	// City contains city/locality information (from localidad_* fields).
	City *CityInfo `json:"city,omitempty"`
	// PostalCode is the postal code (from codigo_postal field).
	PostalCode *string `json:"postalCode,omitempty"`
	// Municipality contains municipality information (from municipio_* fields).
	Municipality *MunicipalityInfo `json:"municipality,omitempty"`
	// Subregion contains subregion/province information (from provincia_* fields).
	Subregion *SubregionInfo `json:"subregion,omitempty"`
	// Region contains region/community information (from comunidad_* fields).
	Region *RegionInfo `json:"region,omitempty"`
	// Country contains country information (from pais_* fields).
	Country *CountryInfo `json:"country,omitempty"`
	// Coord contains coordinates (from coord field, format: "lat,lng").
	Coord *cercalia.Coordinate `json:"coord,omitempty"`
	// HouseNumbers contains house number information for streets.
	HouseNumbers *HouseNumberInfo `json:"houseNumbers,omitempty"`
	// POI contains POI specific data.
	POI *POIInfo `json:"poi,omitempty"`
	// IsOfficial indicates whether this is an official name (from 'oficial' field).
	IsOfficial bool `json:"isOfficial,omitempty"`
	// Score is the relevance score from search (from 'score' field).
	Score *float64 `json:"score,omitempty"`
}

// StreetInfo contains street information from a suggestion.
type StreetInfo struct {
	// Code is the street identifier (calle_id).
	Code *string `json:"code"`
	// Name is the street name (calle_nombre).
	Name *string `json:"name"`
	// Description is the full street description including type (calle_descripcion).
	Description *string `json:"description"`
	// Type is the street type like "Paseo", "Calle", "Avenida" (calle_tipo).
	Type *string `json:"type"`
	// Article is the street article like "de la" (calle_articulo).
	Article *string `json:"article"`
}

// CityInfo contains city/locality information from a suggestion.
type CityInfo struct {
	// Code is the city identifier (localidad_id).
	Code *string `json:"code"`
	// Name is the city name (localidad_nombre).
	Name *string `json:"name"`
	// BracketLocality is the district name (distrito_nombre).
	BracketLocality *string `json:"bracketLocality,omitempty"`
}

// MunicipalityInfo contains municipality information from a suggestion.
type MunicipalityInfo struct {
	// Code is the municipality identifier (municipio_id).
	Code *string `json:"code"`
	// Name is the municipality name (municipio_nombre).
	Name *string `json:"name"`
}

// SubregionInfo contains subregion/province information from a suggestion.
type SubregionInfo struct {
	// Code is the subregion identifier (provincia_id).
	Code *string `json:"code"`
	// Name is the subregion name (provincia_nombre).
	Name *string `json:"name"`
}

// RegionInfo contains region/community information from a suggestion.
type RegionInfo struct {
	// Code is the region identifier (comunidad_id).
	Code *string `json:"code"`
	// Name is the region name (comunidad_nombre).
	Name *string `json:"name"`
}

// CountryInfo contains country information from a suggestion.
type CountryInfo struct {
	// Code is the country identifier (pais_id).
	Code *string `json:"code"`
	// Name is the country name (pais_nombre).
	Name *string `json:"name"`
}

// HouseNumberInfo contains house number availability information.
type HouseNumberInfo struct {
	// Available indicates if house numbers are available for this street.
	Available bool `json:"available"`
	// Min is the minimum house number (portal_min).
	Min *int `json:"min,omitempty"`
	// Max is the maximum house number (portal_max).
	Max *int `json:"max,omitempty"`
	// Current is the user-entered house number (portal).
	Current *int `json:"current,omitempty"`
	// Adjusted is the adjusted house number within available range (portal_disponible).
	Adjusted *int `json:"adjusted,omitempty"`
	// IsEnglishFormat indicates if house numbering uses English format (portal_en).
	IsEnglishFormat *bool `json:"isEnglishFormat,omitempty"`
	// Hint is a combined hint string showing the range.
	Hint *string `json:"hint,omitempty"`
}

// POIInfo contains POI specific information.
type POIInfo struct {
	// Code is the POI identifier.
	Code *string `json:"code"`
	// Name is the POI name.
	Name *string `json:"name"`
	// CategoryCode is the POI category code.
	CategoryCode *string `json:"categoryCode,omitempty"`
}

// GeocodeResult represents a geocoded result from Cercalia Suggest Geocode API.
//
// GOLDEN RULES COMPLIANCE:
//   - Uses *Code suffix for all identifiers (not *Id)
//   - Every administrative name has its corresponding code
//   - Coordinates are required (strict)
type GeocodeResult struct {
	// Coord is the exact coordinates of the geocoded address.
	Coord cercalia.Coordinate `json:"coord"`
	// FormattedAddress is the full formatted address (from 'desc' field).
	FormattedAddress string `json:"formattedAddress"`
	// Name is the short name (from 'name' field).
	Name *string `json:"name,omitempty"`
	// StreetCode is the street code (from calle_id in full response).
	StreetCode *string `json:"streetCode,omitempty"`
	// StreetName is the street name.
	StreetName *string `json:"streetName,omitempty"`
	// HouseNumber is the house number that was geocoded (from 'housenumber' field).
	HouseNumber *string `json:"houseNumber,omitempty"`
	// PostalCode is the postal code (from 'postalcode' field).
	PostalCode *string `json:"postalCode,omitempty"`
	// CityCode is the city/locality code.
	CityCode *string `json:"cityCode,omitempty"`
	// CityName is the city/locality name.
	CityName *string `json:"cityName,omitempty"`
	// MunicipalityCode is the municipality code.
	MunicipalityCode *string `json:"municipalityCode,omitempty"`
	// MunicipalityName is the municipality name.
	MunicipalityName *string `json:"municipalityName,omitempty"`
	// SubregionCode is the subregion/province code.
	SubregionCode *string `json:"subregionCode,omitempty"`
	// SubregionName is the subregion/province name.
	SubregionName *string `json:"subregionName,omitempty"`
	// RegionCode is the region/community code.
	RegionCode *string `json:"regionCode,omitempty"`
	// RegionName is the region/community name.
	RegionName *string `json:"regionName,omitempty"`
	// CountryCode is the country code.
	CountryCode *string `json:"countryCode,omitempty"`
	// CountryName is the country name.
	CountryName *string `json:"countryName,omitempty"`
}

// solrResponse represents the Solr-style response format from Suggest API.
type solrResponse struct {
	ResponseHeader struct {
		Status int `json:"status"`
		QTime  int `json:"QTime"`
	} `json:"responseHeader"`
	Response solrResponseBody `json:"response"`
}

// solrResponseBody represents the response body which varies by endpoint.
type solrResponseBody struct {
	NumFound int       `json:"numFound,omitempty"`
	Start    int       `json:"start,omitempty"`
	Docs     []solrDoc `json:"docs,omitempty"`
	// Geocode response fields
	Coord       interface{} `json:"coord,omitempty"`
	Desc        string      `json:"desc,omitempty"`
	Name        string      `json:"name,omitempty"`
	HouseNumber string      `json:"housenumber,omitempty"`
	PostalCode  string      `json:"postalcode,omitempty"`
}

// solrDoc represents a document from Solr suggest response.
type solrDoc struct {
	ID string `json:"id"`
	// Street fields
	CalleID          string `json:"calle_id,omitempty"`
	CalleNombre      string `json:"calle_nombre,omitempty"`
	CalleDescripcion string `json:"calle_descripcion,omitempty"`
	CalleTipo        string `json:"calle_tipo,omitempty"`
	CalleArticulo    string `json:"calle_articulo,omitempty"`
	// City fields
	LocalidadID     string `json:"localidad_id,omitempty"`
	LocalidadNombre string `json:"localidad_nombre,omitempty"`
	DistritoNombre  string `json:"distrito_nombre,omitempty"`
	// Municipality fields
	MunicipioID     string `json:"municipio_id,omitempty"`
	MunicipioNombre string `json:"municipio_nombre,omitempty"`
	// Province fields
	ProvinciaID     string `json:"provincia_id,omitempty"`
	ProvinciaNombre string `json:"provincia_nombre,omitempty"`
	// Region fields
	ComunidadID     string `json:"comunidad_id,omitempty"`
	ComunidadNombre string `json:"comunidad_nombre,omitempty"`
	// Country fields
	PaisID     string `json:"pais_id,omitempty"`
	PaisNombre string `json:"pais_nombre,omitempty"`
	// Address fields
	CodigoPostal     string      `json:"codigo_postal,omitempty"`
	PortalMin        *int        `json:"portal_min,omitempty"`
	PortalMax        *int        `json:"portal_max,omitempty"`
	Portal           interface{} `json:"portal,omitempty"` // API returns string or number
	PortalDisponible interface{} `json:"portal_disponible,omitempty"`
	PortalEN         *bool       `json:"portal_en,omitempty"`
	// Metadata
	Coord   string   `json:"coord,omitempty"`
	Oficial string   `json:"oficial,omitempty"`
	Score   *float64 `json:"score,omitempty"`
	// POI fields
	POIID      string `json:"poi_id,omitempty"`
	POIName    string `json:"poi_name,omitempty"`
	POICat     string `json:"poi_cat,omitempty"`
	CategoryID string `json:"category_id,omitempty"`
	Nombre     string `json:"nombre,omitempty"`
}
