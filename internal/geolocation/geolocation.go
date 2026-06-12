package geolocation

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	IPInfoURL    = "https://ipinfo.io/json"
	NominatimURL = "https://nominatim.openstreetmap.org/reverse"
	MaxRetries   = 3
	RetryDelay   = 500 * time.Millisecond
)

type GeoLocation struct {
	Latitude  float64
	Longitude float64
	City      *string
}

type ipInfoResponse struct {
	Loc  string  `json:"loc"`
	City *string `json:"city"`
}

type nominatimAddress struct {
	City    *string `json:"city"`
	Town    *string `json:"town"`
	Village *string `json:"village"`
}

type nominatimResponse struct {
	Address *nominatimAddress `json:"address"`
}

func DetectLocation() (*GeoLocation, error) {
	return detectLocationWithRetry()
}

func detectLocationWithRetry() (*GeoLocation, error) {
	var lastErr error

	for attempt := 0; attempt < MaxRetries; attempt++ {
		location, err := fetchLocation()
		if err == nil {
			return location, nil
		}

		lastErr = err

		if attempt < MaxRetries-1 {
			time.Sleep(time.Duration(attempt+1) * RetryDelay)
		}
	}

	return nil, &GeolocationError{Kind: "RetriesExhausted", Message: fmt.Sprintf("Failed after %d attempts: %v", MaxRetries, lastErr)}
}

func fetchLocation() (*GeoLocation, error) {
	// 创建不使用代理的HTTP客户端
	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			Proxy: nil, // 禁用系统代理
		},
	}

	resp, err := client.Get(IPInfoURL)
	if err != nil {
		return nil, &GeolocationError{Kind: "Unreachable", Message: fmt.Sprintf("Failed to fetch location: %v", err)}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &GeolocationError{Kind: "Unreachable", Message: fmt.Sprintf("API returned status %d: %s", resp.StatusCode, string(body))}
	}

	var ipInfo ipInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&ipInfo); err != nil {
		return nil, &GeolocationError{Kind: "ParseError", Message: fmt.Sprintf("Failed to parse response: %v", err)}
	}

	coords := parseCoordinates(ipInfo.Loc)
	if coords == nil {
		return nil, &GeolocationError{Kind: "ParseError", Message: "Invalid location format from ipinfo.io"}
	}

	return &GeoLocation{
		Latitude:  coords[0],
		Longitude: coords[1],
		City:      ipInfo.City,
	}, nil
}

func parseCoordinates(loc string) []float64 {
	var lat, lon float64
	if _, err := fmt.Sscanf(loc, "%f,%f", &lat, &lon); err != nil {
		return nil
	}
	return []float64{lat, lon}
}

func ReverseGeocode(latitude, longitude float64, language string) (*string, error) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	params := url.Values{}
	params.Set("lat", fmt.Sprintf("%f", latitude))
	params.Set("lon", fmt.Sprintf("%f", longitude))
	params.Set("format", "json")
	params.Set("zoom", "10")
	req, err := http.NewRequest("GET", NominatimURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "weathr/1.4.0")
	if language != "auto" {
		req.Header.Set("Accept-Language", language)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil
	}

	var data nominatimResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, nil
	}

	if data.Address == nil {
		return nil, nil
	}

	if data.Address.City != nil && *data.Address.City != "" {
		return data.Address.City, nil
	}
	if data.Address.Town != nil && *data.Address.Town != "" {
		return data.Address.Town, nil
	}
	if data.Address.Village != nil && *data.Address.Village != "" {
		return data.Address.Village, nil
	}

	return nil, nil
}

type GeolocationError struct {
	Kind    string
	Message string
}

func (e *GeolocationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Kind, e.Message)
}

func (e *GeolocationError) UserFriendlyMessage() string {
	switch e.Kind {
	case "Unreachable":
		return fmt.Sprintf("Cannot reach location service: %s", e.Message)
	case "ParseError":
		return fmt.Sprintf("Failed to parse location data: %s", e.Message)
	case "RetriesExhausted":
		return fmt.Sprintf("Failed to get location after multiple attempts: %s", e.Message)
	default:
		return e.Message
	}
}
