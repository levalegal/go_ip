package geoip

import (
	"fmt"
	"net"

	"github.com/oschwald/geoip2-golang"
)

// MaxMindDB представляет клиент для работы с MaxMind базами данных
type MaxMindDB struct {
	cityDB *geoip2.Reader
	asnDB  *geoip2.Reader
}

// NewMaxMindDB создает новый экземпляр MaxMindDB
func NewMaxMindDB(cityPath, asnPath string) (*MaxMindDB, error) {
	cityDB, err := geoip2.Open(cityPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open city DB: %w", err)
	}

	var asnDB *geoip2.Reader
	if asnPath != "" {
		asnDB, err = geoip2.Open(asnPath)
		if err != nil {
			cityDB.Close()
			return nil, fmt.Errorf("failed to open ASN DB: %w", err)
		}
	}

	return &MaxMindDB{
		cityDB: cityDB,
		asnDB:  asnDB,
	}, nil
}

// Close закрывает все открытые базы данных
func (db *MaxMindDB) Close() error {
	var errs []error
	if db.cityDB != nil {
		if err := db.cityDB.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if db.asnDB != nil {
		if err := db.asnDB.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("errors closing databases: %v", errs)
	}
	return nil
}

// Lookup выполняет поиск информации по IP адресу
func (db *MaxMindDB) Lookup(ip string) (*geoip2.City, *geoip2.ASN, error) {
	netIP := net.ParseIP(ip)
	if netIP == nil {
		return nil, nil, fmt.Errorf("invalid IP address: %s", ip)
	}

	city, err := db.cityDB.City(netIP)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to lookup city: %w", err)
	}

	var asn *geoip2.ASN
	if db.asnDB != nil {
		asn, err = db.asnDB.ASN(netIP)
		if err != nil {
			// ASN не критично, продолжаем без него
			asn = nil
		}
	}

	return city, asn, nil
}

// IsPrivateIP проверяет, является ли IP приватным
func IsPrivateIP(ip string) bool {
	netIP := net.ParseIP(ip)
	if netIP == nil {
		return false
	}

	return netIP.IsLoopback() || netIP.IsPrivate() || netIP.IsLinkLocalUnicast() || netIP.IsLinkLocalMulticast()
}

