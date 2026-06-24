package maps

import "context"

type GeoObject struct {
	Latitude  float64
	Longitude float64
	Address   AddressResult
}

type AddressResult struct {
	City             string
	District         string
	Street           string
	HouseNumber      string
	FormattedAddress string
}

type Provider interface {
	Geocode(ctx context.Context, address string) (*GeoObject, error)
	GeocodeCity(ctx context.Context, city string) (*GeoObject, error)
}
