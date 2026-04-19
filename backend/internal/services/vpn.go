package services

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net"
	"time"

	"vpn-backend/internal/config"
	"vpn-backend/internal/models"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
	"gorm.io/gorm"
)

type VPNService struct {
	db    *gorm.DB
	config *config.Config
}

func NewVPNService(db *gorm.DB, cfg *config.Config) *VPNService {
	return &VPNService{
		db:    db,
		config: cfg,
	}
}

type ConnectRequest struct {
	Protocol  string `json:"protocol" binding:"required,oneof=wireguard openvpn ikev2"`
	RegionCode string `json:"region_code" binding:"required"`
}

type ConnectResponse struct {
	Configuration string `json:"configuration"`
	PrivateKey    string `json:"private_key"`
	PublicKey     string `json:"public_key"`
	LocalIP       string `json:"local_ip"`
	ServerIP      string `json:"server_ip"`
	Port          int    `json:"port"`
	Protocol      string `json:"protocol"`
	DNSServers    []string `json:"dns_servers"`
}

func (s *VPNService) Connect(userID uint, req ConnectRequest) (*ConnectResponse, error) {
	// Find server for the requested region
	var server models.Server
	if err := s.db.Where("code = ? AND is_active = ? AND load < max_load", 
		req.RegionCode, true).First(&server).Error; err != nil {
		return nil, fmt.Errorf("server not available for region %s", req.RegionCode)
	}

	// Check if user already has an active configuration for this protocol and region
	var existingConfig models.VPNConfiguration
	err := s.db.Where("user_id = ? AND protocol = ? AND region_code = ? AND is_active = ?", 
		userID, req.Protocol, req.RegionCode, true).First(&existingConfig).Error
	
	if err == nil {
		// Return existing configuration
		return s.buildConnectResponse(&existingConfig, &server), nil
	}

	// Generate new configuration
	config, err := s.generateConfiguration(userID, req.Protocol, &server)
	if err != nil {
		return nil, fmt.Errorf("failed to generate configuration: %w", err)
	}

	// Save configuration to database
	if err := s.db.Create(config).Error; err != nil {
		return nil, fmt.Errorf("failed to save configuration: %w", err)
	}

	return s.buildConnectResponse(config, &server), nil
}

func (s *VPNService) Disconnect(userID uint, configID uint) error {
	// Deactivate configuration
	if err := s.db.Model(&models.VPNConfiguration{}).
		Where("id = ? AND user_id = ?", configID, userID).
		Update("is_active", false).Error; err != nil {
		return fmt.Errorf("failed to deactivate configuration: %w", err)
	}

	// Update connection record
	now := time.Now()
	return s.db.Model(&models.Connection{}).
		Where("user_id = ? AND is_active = ?", userID, true).
		Updates(map[string]interface{}{
			"is_active":        false,
			"disconnected_at":  &now,
		}).Error
}

func (s *VPNService) GetConfigurations(userID uint) ([]models.VPNConfiguration, error) {
	var configs []models.VPNConfiguration
	err := s.db.Where("user_id = ?", userID).Find(&configs).Error
	return configs, err
}

func (s *VPNService) GetServers() ([]models.Server, error) {
	var servers []models.Server
	err := s.db.Where("is_active = ?", true).Find(&servers).Error
	return servers, err
}

func (s *VPNService) GetOptimalRegion(clientIP string) (*models.Server, error) {
	// For now, return the server with lowest load
	// In production, this would use geoIP to find closest server
	var server models.Server
	err := s.db.Where("is_active = ? AND load < max_load", true).
		Order("load ASC, ping ASC").
		First(&server).Error
	
	if err != nil {
		return nil, fmt.Errorf("no optimal server found")
	}

	return &server, nil
}

func (s *VPNService) UpdateConnectionStats(userID uint, bytesUp, bytesDown int64) error {
	// Update user data usage
	if err := s.db.Model(&models.User{}).
		Where("id = ?", userID).
		Update("data_used", gorm.Expr("data_used + ?", bytesUp+bytesDown)).Error; err != nil {
		return fmt.Errorf("failed to update user data usage: %w", err)
	}

	// Update connection stats
	return s.db.Model(&models.Connection{}).
		Where("user_id = ? AND is_active = ?", userID, true).
		Updates(map[string]interface{}{
			"bytes_up":   gorm.Expr("bytes_up + ?", bytesUp),
			"bytes_down": gorm.Expr("bytes_down + ?", bytesDown),
		}).Error
}

func (s *VPNService) generateConfiguration(userID uint, protocol string, server *models.Server) (*models.VPNConfiguration, error) {
	switch protocol {
	case "wireguard":
		return s.generateWireGuardConfig(userID, server)
	case "openvpn":
		return s.generateOpenVPNConfig(userID, server)
	case "ikev2":
		return s.generateIKEv2Config(userID, server)
	default:
		return nil, fmt.Errorf("unsupported protocol: %s", protocol)
	}
}

func (s *VPNService) generateWireGuardConfig(userID uint, server *models.Server) (*models.VPNConfiguration, error) {
	// Generate key pair
	privateKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %w", err)
	}

	publicKey := privateKey.PublicKey()

	// Generate client IP (for this example, using a simple approach)
	// In production, you'd want to manage IP allocation more carefully
	clientIP := s.generateClientIP()

	config := &models.VPNConfiguration{
		UserID:        userID,
		Protocol:      "wireguard",
		RegionCode:    server.Code,
		Configuration: s.buildWireGuardConfigString(privateKey.String(), publicKey.String(), server, clientIP),
		PrivateKey:    privateKey.String(),
		PublicKey:     publicKey.String(),
		LocalIP:       clientIP,
		IsActive:      true,
	}

	return config, nil
}

func (s *VPNService) generateOpenVPNConfig(userID uint, server *models.Server) (*models.VPNConfiguration, error) {
	// Generate client certificate and key
	privateKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %w", err)
	}

	clientIP := s.generateClientIP()

	config := &models.VPNConfiguration{
		UserID:        userID,
		Protocol:      "openvpn",
		RegionCode:    server.Code,
		Configuration: s.buildOpenVPNConfigString(privateKey.String(), server, clientIP),
		PrivateKey:    privateKey.String(),
		PublicKey:     privateKey.PublicKey().String(),
		LocalIP:       clientIP,
		IsActive:      true,
	}

	return config, nil
}

func (s *VPNService) generateIKEv2Config(userID uint, server *models.Server) (*models.VPNConfiguration, error) {
	privateKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %w", err)
	}

	clientIP := s.generateClientIP()

	config := &models.VPNConfiguration{
		UserID:        userID,
		Protocol:      "ikev2",
		RegionCode:    server.Code,
		Configuration: s.buildIKEv2ConfigString(privateKey.String(), server, clientIP),
		PrivateKey:    privateKey.String(),
		PublicKey:     privateKey.PublicKey().String(),
		LocalIP:       clientIP,
		IsActive:      true,
	}

	return config, nil
}

func (s *VPNService) buildWireGuardConfigString(privateKey, publicKey string, server *models.Server, clientIP string) string {
	return fmt.Sprintf(`[Interface]
PrivateKey = %s
Address = %s/24
DNS = %s

[Peer]
PublicKey = %s
AllowedIPs = 0.0.0.0/0, ::/0
Endpoint = %s:%d`,
		privateKey,
		clientIP,
		"1.1.1.1,8.8.8.8",
		server.WireGuardPublicKey,
		server.IPAddress,
		server.Port,
	)
}

func (s *VPNService) buildOpenVPNConfigString(privateKey string, server *models.Server, clientIP string) string {
	return fmt.Sprintf(`client
dev tun
proto %s
remote %s %d
resolv-retry infinite
nobind
persist-key
persist-tun
ca ca.crt
cert client.crt
key client.key
verb 3
auth-nocache
remote-cert-tls server
cipher AES-256-CBC
auth SHA256
key-direction 1
<script-security 2>
up /etc/openvpn/update-resolv-conf
down /etc/openvpn/update-resolv-conf`,
		"udp",
		server.IPAddress,
		server.Port,
	)
}

func (s *VPNService) buildIKEv2ConfigString(privateKey string, server *models.Server, clientIP string) string {
	return fmt.Sprintf(`[InternetConnection]
Name = VPN
Server = %s
RemoteIdentifier = %s
AuthenticationMethod = EAP-MSCHAPv2
LocalIdentifier = %s
PayloadCompression = Yes
UseInternalIPSubnet = 0
EnableServerTLS = Yes
ServerCertificate = %s`,
		server.IKEv2Endpoint,
		server.Code,
		clientIP,
		server.OpenVpnCert,
	)
}

func (s *VPNService) buildConnectResponse(config *models.VPNConfiguration, server *models.Server) *ConnectResponse {
	return &ConnectResponse{
		Configuration: config.Configuration,
		PrivateKey:    config.PrivateKey,
		PublicKey:     config.PublicKey,
		LocalIP:       config.LocalIP,
		ServerIP:      server.IPAddress,
		Port:          server.Port,
		Protocol:      config.Protocol,
		DNSServers:    s.config.DNSServers,
	}
}

func (s *VPNService) generateClientIP() string {
	// Generate a random IP from the 10.x.x.x range
	// In production, you'd want to track allocated IPs
	ip := make([]byte, 4)
	rand.Read(ip)
	ip[0] = 10 // Ensure it's in the 10.x.x.x range
	
	return net.IP(ip).String()
}
