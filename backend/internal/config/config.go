package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Port         int    `mapstructure:"PORT"`
	Debug        bool   `mapstructure:"DEBUG"`
	DatabaseURL  string `mapstructure:"DATABASE_URL"`
	RedisURL     string `mapstructure:"REDIS_URL"`
	JWTSecret    string `mapstructure:"JWT_SECRET"`
	Environment  string `mapstructure:"ENVIRONMENT"`
	
	// VPN Configuration
	WireGuardConfig WireGuardConfig `mapstructure:"WIREGUARD"`
	OpenVPNConfig   OpenVPNConfig   `mapstructure:"OPENVPN"`
	IKEv2Config     IKEv2Config     `mapstructure:"IKEV2"`
	
	// Server Configuration
	DefaultRegion string `mapstructure:"DEFAULT_REGION"`
	ServerRegions []ServerRegion `mapstructure:"SERVER_REGIONS"`
	
	// Security
	EncryptionKey string `mapstructure:"ENCRYPTION_KEY"`
	DNSServers    []string `mapstructure:"DNS_SERVERS"`
}

type WireGuardConfig struct {
	ListenPort int    `mapstructure:"LISTEN_PORT"`
	PrivateKey string `mapstructure:"PRIVATE_KEY"`
	PublicKey  string `mapstructure:"PUBLIC_KEY"`
}

type OpenVPNConfig struct {
	ListenPort int    `mapstructure:"LISTEN_PORT"`
	Protocol   string `mapstructure:"PROTOCOL"`
	CertFile   string `mapstructure:"CERT_FILE"`
	KeyFile    string `mapstructure:"KEY_FILE"`
	CAFile     string `mapstructure:"CA_FILE"`
}

type IKEv2Config struct {
	ListenPort int    `mapstructure:"LISTEN_PORT"`
	PrivateKey string `mapstructure:"PRIVATE_KEY"`
	CertFile   string `mapstructure:"CERT_FILE"`
}

type ServerRegion struct {
	Code        string  `mapstructure:"CODE"`
	Name        string  `mapstructure:"NAME"`
	Country     string  `mapstructure:"COUNTRY"`
	City        string  `mapstructure:"CITY"`
	Latitude    float64 `mapstructure:"LATITUDE"`
	Longitude   float64 `mapstructure:"LONGITUDE"`
	Load        int     `mapstructure:"LOAD"`
	MaxLoad     int     `mapstructure:"MAX_LOAD"`
	IsActive    bool    `mapstructure:"IS_ACTIVE"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	// Set default values
	viper.SetDefault("PORT", 8080)
	viper.SetDefault("DEBUG", false)
	viper.SetDefault("ENVIRONMENT", "development")
	viper.SetDefault("DEFAULT_REGION", "US_EAST")

	// Environment variable overrides
	viper.AutomaticEnv()

	// Read config file if exists
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	// Validate required fields
	if config.JWTSecret == "" {
		config.JWTSecret = os.Getenv("JWT_SECRET")
		if config.JWTSecret == "" {
			return nil, fmt.Errorf("JWT_SECRET is required")
		}
	}

	if config.DatabaseURL == "" {
		config.DatabaseURL = os.Getenv("DATABASE_URL")
		if config.DatabaseURL == "" {
			config.DatabaseURL = "postgres://vpn:password@localhost/vpn?sslmode=disable"
		}
	}

	if config.RedisURL == "" {
		config.RedisURL = os.Getenv("REDIS_URL")
		if config.RedisURL == "" {
			config.RedisURL = "redis://localhost:6379"
		}
	}

	// Set default DNS servers
	if len(config.DNSServers) == 0 {
		config.DNSServers = []string{
			"1.1.1.1",    // Cloudflare
			"8.8.8.8",    // Google
			"208.67.222.222", // OpenDNS
		}
	}

	return &config, nil
}
