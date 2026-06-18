package geolocation

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	IPInfoURL    = "https://ipinfo.io/json"
	IP9URL       = "https://ip9.com.cn/get" // 中文接口
	NominatimURL = "https://nominatim.openstreetmap.org/reverse"
	MaxRetries   = 3
	RetryDelay   = 500 * time.Millisecond
)

type GeoLocation struct {
	Latitude  float64
	Longitude float64
	City      *string
}

// ipinfo.io 接口返回结构
type ipInfoResponse struct {
	Loc  string  `json:"loc"`
	City *string `json:"city"`
}

type ip9Response struct {
	Ret  int     `json:"ret"`
	Data ip9Data `json:"data"`
}
type ip9Data struct {
	CountryCode string `json:"country_code"`
	City        string `json:"city"`
	Lat         string `json:"lat"`
	Lng         string `json:"lng"`
}
type nominatimAddress struct {
	City    *string `json:"city"`
	Town    *string `json:"town"`
	Village *string `json:"village"`
}

type nominatimResponse struct {
	Address *nominatimAddress `json:"address"`
}

// DetectLocation 新增lang参数：zh/zh-CN 走中文ip-api，其他语言走ipinfo英文
func DetectLocation(lang string) (*GeoLocation, error) {
	return detectLocationWithRetry(lang)
}

func detectLocationWithRetry(lang string) (*GeoLocation, error) {
	var lastErr error

	for attempt := 0; attempt < MaxRetries; attempt++ {
		location, err := fetchLocation(lang)
		if err == nil {
			return location, nil
		}

		lastErr = err

		if attempt < MaxRetries-1 {
			time.Sleep(time.Duration(attempt+1) * RetryDelay)
		}
	}

	return nil, &GeolocationError{
		Kind:    "RetriesExhausted",
		Message: fmt.Sprintf("Failed after %d attempts: %v", MaxRetries, lastErr),
	}
}

func fetchLocation(lang string) (*GeoLocation, error) {
	// 创建禁用系统代理的客户端
	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			Proxy: nil,
		},
	}

	var reqURL string
	isChinese := strings.HasPrefix(strings.ToLower(lang), "zh")
	if isChinese {
		reqURL = IP9URL
	} else {
		reqURL = IPInfoURL
	}

	resp, err := client.Get(reqURL)
	if err != nil {
		return nil, &GeolocationError{
			Kind:    "Unreachable",
			Message: fmt.Sprintf("Failed to fetch location: %v", err),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &GeolocationError{
			Kind:    "Unreachable",
			Message: fmt.Sprintf("API returned status %d: %s", resp.StatusCode, string(body)),
		}
	}

	if isChinese {
		var apiResp ip9Response
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			return nil, &GeolocationError{
				Kind:    "ParseError",
				Message: fmt.Sprintf("Failed to parse ip9 response: %v", err),
			}
		}

		cityVal := apiResp.Data.City
		// string 转 float64
		lat, err := strconv.ParseFloat(apiResp.Data.Lat, 64)
		if err != nil {
			return nil, &GeolocationError{
				Kind:    "ParseError",
				Message: fmt.Sprintf("Failed to parse ip9 lat response: %v", err),
			}
		}
		lng, err := strconv.ParseFloat(apiResp.Data.Lng, 64)
		if err != nil {
			return nil, &GeolocationError{
				Kind:    "ParseError",
				Message: fmt.Sprintf("Failed to parse ip9 lng response: %v", err),
			}
		}

		return &GeoLocation{
			Latitude:  lat,
			Longitude: lng,
			City:      &cityVal,
		}, nil
	} else {
		// 解析 ipinfo 英文接口
		var infoResp ipInfoResponse
		if err := json.NewDecoder(resp.Body).Decode(&infoResp); err != nil {
			return nil, &GeolocationError{
				Kind:    "ParseError",
				Message: fmt.Sprintf("Failed to parse ipinfo response: %v", err),
			}
		}

		coords := parseCoordinates(infoResp.Loc)
		if coords == nil {
			return nil, &GeolocationError{
				Kind:    "ParseError",
				Message: "Invalid location format from ipinfo.io",
			}
		}

		return &GeoLocation{
			Latitude:  coords[0],
			Longitude: coords[1],
			City:      infoResp.City,
		}, nil
	}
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
