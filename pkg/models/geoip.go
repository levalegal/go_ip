package models

// GeoIPResponse представляет полный ответ с геолокацией по IP
type GeoIPResponse struct {
	IP       string    `json:"ip"`
	Country  Country   `json:"country"`
	City     City      `json:"city"`
	Location Location  `json:"location"`
	ISP      string    `json:"isp,omitempty"`
	ASN      int       `json:"asn,omitempty"`
	Timezone string    `json:"timezone,omitempty"`
}

// Country представляет информацию о стране
type Country struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// City представляет информацию о городе
type City struct {
	Name string `json:"name"`
}

// Location представляет географические координаты
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// LookupRequest представляет запрос на поиск геолокации
type LookupRequest struct {
	IP string `json:"ip"`
}

// BatchLookupRequest представляет запрос на массовый поиск
type BatchLookupRequest struct {
	IPs []string `json:"ips"`
}

// BatchLookupResponse представляет ответ на массовый запрос
type BatchLookupResponse struct {
	Results []GeoIPResponse `json:"results"`
}

// ErrorResponse представляет ответ с ошибкой
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code,omitempty"`
}

