package services

import (
	"fmt"
	"time"
	"vpn-backend/internal/config"
	"vpn-backend/internal/models"

	"gorm.io/gorm"
)

type ServerService struct {
	db     *gorm.DB
	config *config.Config
}

func NewServerService(db *gorm.DB) *ServerService {
	return &ServerService{
		db: db,
	}
}

func (s *ServerService) InitializeServers() error {
	// Initialize default servers if they don't exist
	defaultServers := []models.Server{
		{
			Code:               "US_EAST",
			Name:               "US East",
			Country:            "United States",
			City:               "Virginia",
			IPAddress:          "us-east.vpn.example.com",
			Port:               51820,
			Protocol:           "wireguard",
			Latitude:           39.0438,
			Longitude:          -77.4874,
			Load:               0,
			MaxLoad:            100,
			IsActive:           true,
			Ping:               0,
			WireGuardPublicKey: "example_public_key_1",
		},
		{
			Code:               "US_WEST",
			Name:               "US West",
			Country:            "United States",
			City:               "California",
			IPAddress:          "us-west.vpn.example.com",
			Port:               51820,
			Protocol:           "wireguard",
			Latitude:           37.7749,
			Longitude:          -122.4194,
			Load:               0,
			MaxLoad:            100,
			IsActive:           true,
			Ping:               0,
			WireGuardPublicKey: "example_public_key_2",
		},
		{
			Code:               "EU_FRANKFURT",
			Name:               "EU Frankfurt",
			Country:            "Germany",
			City:               "Frankfurt",
			IPAddress:          "eu-frankfurt.vpn.example.com",
			Port:               51820,
			Protocol:           "wireguard",
			Latitude:           50.1109,
			Longitude:          8.6821,
			Load:               0,
			MaxLoad:            100,
			IsActive:           true,
			Ping:               0,
			WireGuardPublicKey: "example_public_key_3",
		},
		{
			Code:               "ASIA_SINGAPORE",
			Name:               "Asia Singapore",
			Country:            "Singapore",
			City:               "Singapore",
			IPAddress:          "asia-singapore.vpn.example.com",
			Port:               51820,
			Protocol:           "wireguard",
			Latitude:           1.3521,
			Longitude:          103.8198,
			Load:               0,
			MaxLoad:            100,
			IsActive:           true,
			Ping:               0,
			WireGuardPublicKey: "example_public_key_4",
		},
	}

	for _, server := range defaultServers {
		var existingServer models.Server
		err := s.db.Where("code = ?", server.Code).First(&existingServer).Error
		if err == gorm.ErrRecordNotFound {
			if err := s.db.Create(&server).Error; err != nil {
				return fmt.Errorf("failed to create server %s: %w", server.Code, err)
			}
		}
	}

	return nil
}

func (s *ServerService) GetServers() ([]models.Server, error) {
	var servers []models.Server
	err := s.db.Where("is_active = ?", true).Find(&servers).Error
	return servers, err
}

func (s *ServerService) GetServerByCode(code string) (*models.Server, error) {
	var server models.Server
	err := s.db.Where("code = ? AND is_active = ?", code, true).First(&server).Error
	if err != nil {
		return nil, fmt.Errorf("server not found: %w", err)
	}
	return &server, nil
}

func (s *ServerService) UpdateServerLoad(serverID uint, load int) error {
	return s.db.Model(&models.Server{}).
		Where("id = ?", serverID).
		Update("load", load).Error
}

func (s *ServerService) UpdateServerPing(serverID uint, ping int) error {
	return s.db.Model(&models.Server{}).
		Where("id = ?", serverID).
		Update("ping", ping).Error
}

func (s *ServerService) GetServerStats(serverID uint) (map[string]interface{}, error) {
	var server models.Server
	if err := s.db.First(&server, serverID).Error; err != nil {
		return nil, fmt.Errorf("server not found: %w", err)
	}

	// Get active connections count
	var activeConnections int64
	s.db.Model(&models.Connection{}).
		Where("server_id = ? AND is_active = ?", serverID, true).
		Count(&activeConnections)

	// Get total connections today
	var totalConnectionsToday int64
	s.db.Model(&models.Connection{}).
		Where("server_id = ? AND DATE(created_at) = CURRENT_DATE", serverID).
		Count(&totalConnectionsToday)

	// Get bandwidth usage today
	var bandwidthUsage struct {
		TotalBytes int64 `json:"total_bytes"`
	}
	s.db.Model(&models.Connection{}).
		Select("COALESCE(SUM(bytes_up + bytes_down), 0) as total_bytes").
		Where("server_id = ? AND DATE(created_at) = CURRENT_DATE", serverID).
		Scan(&bandwidthUsage)

	loadPercentage := float64(server.Load) / float64(server.MaxLoad) * 100

	return map[string]interface{}{
		"server":              server,
		"active_connections":  activeConnections,
		"total_connections":   totalConnectionsToday,
		"bandwidth_usage":     bandwidthUsage.TotalBytes,
		"load_percentage":     loadPercentage,
		"status":              "online",
	}, nil
}

func (s *ServerService) GetGlobalStats() (map[string]interface{}, error) {
	// Get total active servers
	var totalServers int64
	s.db.Model(&models.Server{}).
		Where("is_active = ?", true).
		Count(&totalServers)

	// Get total active connections
	var totalActiveConnections int64
	s.db.Model(&models.Connection{}).
		Where("is_active = ?", true).
		Count(&totalActiveConnections)

	// Get total connections today
	var totalConnectionsToday int64
	s.db.Model(&models.Connection{}).
		Where("DATE(created_at) = CURRENT_DATE").
		Count(&totalConnectionsToday)

	// Get total registered users
	var totalUsers int64
	s.db.Model(&models.User{}).
		Where("is_active = ?", true).
		Count(&totalUsers)

	// Get premium users
	var premiumUsers int64
	s.db.Model(&models.User{}).
		Where("is_active = ? AND is_premium = ?", true, true).
		Count(&premiumUsers)

	return map[string]interface{}{
		"total_servers":           totalServers,
		"total_active_connections": totalActiveConnections,
		"total_connections_today":  totalConnectionsToday,
		"total_users":             totalUsers,
		"premium_users":           premiumUsers,
		"timestamp":               time.Now().UTC(),
	}, nil
}

func (s *ServerService) AddServer(server *models.Server) error {
	return s.db.Create(server).Error
}

func (s *ServerService) UpdateServer(serverID uint, updates map[string]interface{}) error {
	return s.db.Model(&models.Server{}).
		Where("id = ?", serverID).
		Updates(updates).Error
}

func (s *ServerService) DeactivateServer(serverID uint) error {
	return s.db.Model(&models.Server{}).
		Where("id = ?", serverID).
		Update("is_active", false).Error
}
