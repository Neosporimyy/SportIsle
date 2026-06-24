package maps

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const yandexGeocodeURL = "https://geocode-maps.yandex.ru/1.x/"

type YandexProvider struct {
	apiKey     string
	httpClient *http.Client
}

func NewYandexProvider(apiKey string) *YandexProvider {
	return &YandexProvider{
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

func (p *YandexProvider) Geocode(ctx context.Context, address string) (*GeoObject, error) {
	params := url.Values{}
	params.Set("apikey", p.apiKey)
	params.Set("geocode", address)
	params.Set("format", "json")
	params.Set("results", "1")
	params.Set("lang", "ru_RU")

	reqURL := fmt.Sprintf("%s?%s", yandexGeocodeURL, params.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("yandex geocode request failed: %w", err)
	}
	defer resp.Body.Close()

	var result yandexResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode yandex response: %w", err)
	}

	members := result.Response.GeoObjectCollection.FeatureMember
	if len(members) == 0 {
		return nil, fmt.Errorf("address not found")
	}

	geo := members[0].GeoObject
	var lat, lon float64
	fmt.Sscanf(geo.Point.Pos, "%f %f", &lon, &lat)

	components := geo.MetaDataProperty.GeocoderMetaData.Address.Components
	addr := AddressResult{
		FormattedAddress: geo.MetaDataProperty.GeocoderMetaData.Address.Formatted,
	}
	for _, c := range components {
		switch c.Kind {
		case "locality":
			addr.City = c.Name
		case "district":
			addr.District = c.Name
		case "street":
			addr.Street = c.Name
		case "house":
			addr.HouseNumber = c.Name
		}
	}

	return &GeoObject{
		Latitude:  lat,
		Longitude: lon,
		Address:   addr,
	}, nil
}

func (p *YandexProvider) GeocodeCity(ctx context.Context, city string) (*GeoObject, error) {
	return p.Geocode(ctx, city)
}

type yandexResponse struct {
	Response struct {
		GeoObjectCollection struct {
			FeatureMember []struct {
				GeoObject struct {
					Point struct {
						Pos string `json:"pos"`
					} `json:"Point"`
					MetaDataProperty struct {
						GeocoderMetaData struct {
							Address struct {
								Formatted  string `json:"formatted"`
								Components []struct {
									Kind string `json:"kind"`
									Name string `json:"name"`
								} `json:"Components"`
							} `json:"Address"`
						} `json:"GeocoderMetaData"`
					} `json:"metaDataProperty"`
				} `json:"GeoObject"`
			} `json:"featureMember"`
		} `json:"GeoObjectCollection"`
	} `json:"response"`
}
