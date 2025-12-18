package geoip

import (
	"context"
	"fmt"
	"net"

	"github.com/my-rentesy/geoip-service/pkg/models"
)

// Service представляет сервис геолокации
type Service struct {
	db *MaxMindDB
}

// NewService создает новый экземпляр сервиса геолокации
func NewService(db *MaxMindDB) *Service {
	return &Service{
		db: db,
	}
}

// LookupIP выполняет поиск геолокации по IP адресу
func (s *Service) LookupIP(ctx context.Context, ip string) (*models.GeoIPResponse, error) {
	// Проверка на приватные IP
	if IsPrivateIP(ip) {
		return &models.GeoIPResponse{
			IP: ip,
			Country: models.Country{
				Code: "XX",
				Name: "Private Network",
			},
			City: models.City{
				Name: "Private",
			},
		}, nil
	}

	city, asn, err := s.db.Lookup(ip)
	if err != nil {
		return nil, fmt.Errorf("failed to lookup IP: %w", err)
	}

	response := &models.GeoIPResponse{
		IP: ip,
	}

	// Страна
	if city.Country.IsoCode != "" {
		response.Country = models.Country{
			Code: city.Country.IsoCode,
			Name: city.Country.Names["en"],
		}
	}

	// Город
	if len(city.City.Names) > 0 {
		response.City = models.City{
			Name: city.City.Names["en"],
		}
	}

	// Координаты
	if city.Location.Latitude != 0 && city.Location.Longitude != 0 {
		response.Location = models.Location{
			Latitude:  city.Location.Latitude,
			Longitude: city.Location.Longitude,
		}
	}

	// Timezone
	if city.Location.TimeZone != "" {
		response.Timezone = city.Location.TimeZone
	}

	// ASN и ISP
	if asn != nil {
		response.ASN = int(asn.AutonomousSystemNumber)
		response.ISP = asn.AutonomousSystemOrganization
	}

	return response, nil
}

// BatchLookupIP выполняет массовый поиск геолокации
func (s *Service) BatchLookupIP(ctx context.Context, ips []string) ([]models.GeoIPResponse, error) {
	results := make([]models.GeoIPResponse, 0, len(ips))

	for _, ip := range ips {
		result, err := s.LookupIP(ctx, ip)
		if err != nil {
			// Продолжаем обработку других IP даже при ошибке
			result = &models.GeoIPResponse{
				IP: ip,
			}
		}
		results = append(results, *result)
	}

	return results, nil
}

// ValidateIP проверяет валидность IP адреса
func ValidateIP(ip string) error {
	if ip == "" {
		return fmt.Errorf("IP address is required")
	}

	netIP := net.ParseIP(ip)
	if netIP == nil {
		return fmt.Errorf("invalid IP address format: %s", ip)
	}

	return nil
}

