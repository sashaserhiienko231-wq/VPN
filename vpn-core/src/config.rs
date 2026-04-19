//! VPN Configuration module

use serde::{Deserialize, Serialize};
use std::net::IpAddr;

/// VPN Protocol types
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub enum Protocol {
    WireGuard,
    OpenVPN,
    IKEv2,
}

impl Default for Protocol {
    fn default() -> Self {
        Protocol::WireGuard
    }
}

/// Server configuration
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ServerConfig {
    pub address: String,
    pub port: u16,
    pub protocol: Protocol,
    pub region_code: String,
    pub country: String,
    pub city: String,
}

impl Default for ServerConfig {
    fn default() -> Self {
        Self {
            address: "127.0.0.1".to_string(),
            port: 51820,
            protocol: Protocol::WireGuard,
            region_code: "US_EAST".to_string(),
            country: "United States".to_string(),
            city: "Virginia".to_string(),
        }
    }
}

/// DNS configuration
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DnsConfig {
    pub servers: Vec<IpAddr>,
    pub leak_protection: bool,
    pub ipv6_enabled: bool,
}

impl Default for DnsConfig {
    fn default() -> Self {
        Self {
            servers: vec![
                "1.1.1.1".parse().unwrap(),
                "8.8.8.8".parse().unwrap(),
            ],
            leak_protection: true,
            ipv6_enabled: false,
        }
    }
}

/// Kill switch configuration
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct KillSwitchConfig {
    pub enabled: bool,
    pub block_lan: bool,
    pub allow_vpn: bool,
}

impl Default for KillSwitchConfig {
    fn default() -> Self {
        Self {
            enabled: true,
            block_lan: false,
            allow_vpn: true,
        }
    }
}

/// Obfuscation settings
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ObfuscationConfig {
    pub enabled: bool,
    pub method: ObfuscationMethod,
    pub settings: ObfuscationSettings,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub enum ObfuscationMethod {
    None,
    Shadowsocks,
    WireGuardObfuscation,
    OpenVPNObfuscation,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ObfuscationSettings {
    pub shadowsocks: Option<ShadowsocksSettings>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ShadowsocksSettings {
    pub cipher: String,
    pub password: String,
}

impl Default for ObfuscationConfig {
    fn default() -> Self {
        Self {
            enabled: false,
            method: ObfuscationMethod::None,
            settings: ObfuscationSettings {
                shadowsocks: None,
            },
        }
    }
}

/// Main VPN configuration
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct VpnConfig {
    pub protocol: Protocol,
    pub server: ServerConfig,
    pub dns: DnsConfig,
    pub kill_switch: KillSwitchConfig,
    pub obfuscation: ObfuscationConfig,
    pub auto_connect: bool,
    pub auto_reconnect: bool,
    pub mtu: u16,
    pub log_level: LogLevel,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub enum LogLevel {
    Error,
    Warn,
    Info,
    Debug,
    Trace,
}

impl Default for VpnConfig {
    fn default() -> Self {
        Self {
            protocol: Protocol::WireGuard,
            server: ServerConfig::default(),
            dns: DnsConfig::default(),
            kill_switch: KillSwitchConfig::default(),
            obfuscation: ObfuscationConfig::default(),
            auto_connect: false,
            auto_reconnect: true,
            mtu: 1420,
            log_level: LogLevel::Info,
        }
    }
}

impl VpnConfig {
    /// Create a new configuration with default values
    pub fn new() -> Self {
        Self::default()
    }

    /// Create configuration from JSON string
    pub fn from_json(json: &str) -> Result<Self, serde_json::Error> {
        serde_json::from_str(json)
    }

    /// Convert configuration to JSON string
    pub fn to_json(&self) -> Result<String, serde_json::Error> {
        serde_json::to_string_pretty(self)
    }

    /// Create configuration from TOML string
    pub fn from_toml(toml: &str) -> Result<Self, toml::de::Error> {
        toml::from_str(toml)
    }

    /// Convert configuration to TOML string
    pub fn to_toml(&self) -> Result<String, toml::ser::Error> {
        toml::to_string_pretty(self)
    }

    /// Validate configuration
    pub fn validate(&self) -> Result<(), String> {
        // Validate server address
        if self.server.address.is_empty() {
            return Err("Server address cannot be empty".to_string());
        }

        // Validate port
        if self.server.port == 0 || self.server.port > 65535 {
            return Err("Invalid server port".to_string());
        }

        // Validate DNS servers
        if self.dns.servers.is_empty() {
            return Err("At least one DNS server must be configured".to_string());
        }

        // Validate MTU
        if self.mtu < 576 || self.mtu > 9000 {
            return Err("MTU must be between 576 and 9000".to_string());
        }

        Ok(())
    }

    /// Get server endpoint
    pub fn get_endpoint(&self) -> String {
        format!("{}:{}", self.server.address, self.server.port)
    }

    /// Check if obfuscation is enabled
    pub fn is_obfuscation_enabled(&self) -> bool {
        self.obfuscation.enabled && self.obfuscation.method != ObfuscationMethod::None
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_default_config() {
        let config = VpnConfig::default();
        assert_eq!(config.protocol, Protocol::WireGuard);
        assert!(config.validate().is_ok());
    }

    #[test]
    fn test_config_serialization() {
        let config = VpnConfig::default();
        let json = config.to_json().unwrap();
        let deserialized: VpnConfig = VpnConfig::from_json(&json).unwrap();
        assert_eq!(config.protocol, deserialized.protocol);
    }

    #[test]
    fn test_config_validation() {
        let mut config = VpnConfig::default();
        
        // Test invalid port
        config.server.port = 0;
        assert!(config.validate().is_err());
        
        // Test valid config
        config.server.port = 51820;
        assert!(config.validate().is_ok());
    }
}
