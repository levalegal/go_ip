package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config представляет полную конфигурацию приложения
type Config struct {
	Server  ServerConfig  `mapstructure:"server"`
	MaxMind MaxMindConfig `mapstructure:"maxmind"`
	Redis   RedisConfig   `mapstructure:"redis"`
	Cache   CacheConfig   `mapstructure:"cache"`
	Log     LogConfig     `mapstructure:"log"`
}

// ServerConfig настройки сервера
type ServerConfig struct {
	GRPCPort int `mapstructure:"grpc_port"`
	HTTPPort int `mapstructure:"http_port"`
}

// MaxMindConfig настройки MaxMind БД
type MaxMindConfig struct {
	CityDBPath string `mapstructure:"city_db_path"`
	ASNDBPath  string `mapstructure:"asn_db_path"`
}

// RedisConfig настройки Redis
type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// CacheConfig настройки кеша
type CacheConfig struct {
	TTLHours int `mapstructure:"ttl_hours"`
}

// LogConfig настройки логирования
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"` // json или text
}

// Load загружает конфигурацию из файла и переменных окружения
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	// Чтение из переменных окружения
	viper.SetEnvPrefix("GEOIP")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// Значения по умолчанию
	viper.SetDefault("server.grpc_port", 9090)
	viper.SetDefault("server.http_port", 8080)
	viper.SetDefault("maxmind.city_db_path", "./data/GeoLite2-City.mmdb")
	viper.SetDefault("maxmind.asn_db_path", "./data/GeoLite2-ASN.mmdb")
	viper.SetDefault("redis.addr", "localhost:6379")
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("cache.ttl_hours", 24)
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "json")

	// Попытка прочитать конфигурационный файл (не критично, если его нет)
	if err := viper.ReadInConfig(); err != nil {
		// Если файл не найден, используем значения по умолчанию и ENV
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	return &cfg, nil
}

