package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Email     string         `gorm:"uniqueIndex;not null" json:"email"`
	Username  string         `gorm:"uniqueIndex;not null" json:"username"`
	Password  string         `gorm:"not null" json:"-"`
	FirstName string         `json:"first_name"`
	LastName  string         `json:"last_name"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	IsPremium bool           `gorm:"default:false" json:"is_premium"`
	
	// Subscription
	SubscriptionEnd *time.Time `json:"subscription_end"`
	DataLimit       int64      `gorm:"default:107374182400" json:"data_limit"` // 100GB default
	DataUsed        int64      `gorm:"default:0" json:"data_used"`
	
	// VPN Configuration
	VPNConfigurations []VPNConfiguration `gorm:"foreignKey:UserID" json:"vpn_configurations,omitempty"`
	Connections       []Connection       `gorm:"foreignKey:UserID" json:"connections,omitempty"`
	
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type VPNConfiguration struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UserID        uint      `gorm:"not null;index" json:"user_id"`
	Protocol      string    `gorm:"not null" json:"protocol"` // wireguard, openvpn, ikev2
	RegionCode    string    `gorm:"not null" json:"region_code"`
	Configuration string    `gorm:"type:text" json:"configuration"`
	PrivateKey    string    `gorm:"not null" json:"-"`
	PublicKey     string    `gorm:"not null" json:"public_key"`
	LocalIP       string    `gorm:"not null" json:"local_ip"`
	IsActive      bool      `gorm:"default:false" json:"is_active"`
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	
	User User `gorm:"foreignKey:UserID" json:"-"`
}

type Connection struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null;index" json:"user_id"`
	ServerID    uint      `gorm:"not null;index" json:"server_id"`
	Protocol    string    `gorm:"not null" json:"protocol"`
	RegionCode  string    `gorm:"not null" json:"region_code"`
	IPAddress   string    `gorm:"not null" json:"ip_address"`
	BytesUp     int64     `gorm:"default:0" json:"bytes_up"`
	BytesDown   int64     `gorm:"default:0" json:"bytes_down"`
	ConnectedAt time.Time `gorm:"not null" json:"connected_at"`
	DisconnectedAt *time.Time `json:"disconnected_at"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	
	User   User   `gorm:"foreignKey:UserID" json:"-"`
	Server Server `gorm:"foreignKey:ServerID" json:"-"`
}

type Server struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Code        string `gorm:"uniqueIndex;not null" json:"code"`
	Name        string `gorm:"not null" json:"name"`
	Country     string `gorm:"not null" json:"country"`
	City        string `gorm:"not null" json:"city"`
	IPAddress   string `gorm:"not null" json:"ip_address"`
	Port        int    `gorm:"not null" json:"port"`
	Protocol    string `gorm:"not null" json:"protocol"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Load        int    `gorm:"default:0" json:"load"`
	MaxLoad     int    `gorm:"default:100" json:"max_load"`
	IsActive    bool   `gorm:"default:true" json:"is_active"`
	Ping        int    `gorm:"default:0" json:"ping"`
	
	// Protocol-specific configurations
	WireGuardPublicKey string `gorm:"column:wireguard_public_key" json:"wireguard_public_key"`
	OpenVpnCert        string `gorm:"column:openvpn_cert" json:"openvpn_cert"`
	IKEv2Endpoint      string `gorm:"column:ikev2_endpoint" json:"ikev2_endpoint"`
	
	Connections []Connection `gorm:"foreignKey:ServerID" json:"connections,omitempty"`
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Session struct {
	ID           string    `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"not null;index" json:"user_id"`
	RefreshToken string    `gorm:"uniqueIndex;not null" json:"-"`
	ExpiresAt    time.Time `gorm:"not null" json:"expires_at"`
	IPAddress    string    `gorm:"not null" json:"ip_address"`
	UserAgent    string    `gorm:"not null" json:"user_agent"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	
	User User `gorm:"foreignKey:UserID" json:"-"`
}
