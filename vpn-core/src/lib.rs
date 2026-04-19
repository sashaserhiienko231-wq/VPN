//! VPN Core Library
//! 
//! A cross-platform VPN implementation supporting WireGuard, OpenVPN, and IKEv2 protocols.
//! This library provides the core VPN functionality that can be used by client applications
//! across different platforms.

pub mod config;
pub mod protocols;
pub mod crypto;
pub mod network;
pub mod dns;
pub mod error;
pub mod utils;

#[cfg(target_os = "android")]
pub mod android;

#[cfg(target_os = "ios")]
pub mod ios;

#[cfg(target_os = "windows")]
pub mod windows;

#[cfg(target_os = "macos")]
pub mod macos;

#[cfg(target_os = "linux")]
pub mod linux;

use std::sync::Arc;
use tokio::sync::Mutex;
use log::{info, error, debug};

pub use config::{VpnConfig, Protocol, ServerConfig};
pub use error::{VpnError, VpnResult};
pub use protocols::{VpnProtocol, ProtocolHandler};
pub use network::{TunnelInterface, NetworkManager};
pub use crypto::{CryptoManager, EncryptionType};
pub use dns::{DnsManager, DnsConfig};

/// Main VPN engine that coordinates all VPN operations
pub struct VpnEngine {
    config: Arc<VpnConfig>,
    protocol_handler: Arc<Mutex<Option<Box<dyn ProtocolHandler>>>>,
    network_manager: Arc<NetworkManager>,
    dns_manager: Arc<DnsManager>,
    crypto_manager: Arc<CryptoManager>,
    is_connected: Arc<Mutex<bool>>,
}

impl VpnEngine {
    /// Create a new VPN engine with the given configuration
    pub fn new(config: VpnConfig) -> VpnResult<Self> {
        let config = Arc::new(config);
        let network_manager = Arc::new(NetworkManager::new(config.clone())?);
        let dns_manager = Arc::new(DnsManager::new(config.clone())?);
        let crypto_manager = Arc::new(CryptoManager::new(config.clone())?);

        Ok(Self {
            config,
            protocol_handler: Arc::new(Mutex::new(None)),
            network_manager,
            dns_manager,
            crypto_manager,
            is_connected: Arc::new(Mutex::new(false)),
        })
    }

    /// Connect to the VPN server
    pub async fn connect(&self) -> VpnResult<()> {
        let mut is_connected = self.is_connected.lock().await;
        if *is_connected {
            return Err(VpnError::AlreadyConnected);
        }

        info!("Starting VPN connection with protocol: {:?}", self.config.protocol);

        // Create protocol handler
        let handler = protocols::create_handler(self.config.protocol.clone())?;
        
        // Initialize the protocol
        handler.initialize(&self.config).await?;
        
        // Setup network tunnel
        let tunnel = self.network_manager.create_tunnel().await?;
        
        // Configure DNS
        self.dns_manager.configure().await?;
        
        // Start the protocol
        handler.start(tunnel).await?;

        // Store the handler
        let mut protocol_handler = self.protocol_handler.lock().await;
        *protocol_handler = Some(handler);

        *is_connected = true;
        info!("VPN connection established successfully");

        Ok(())
    }

    /// Disconnect from the VPN server
    pub async fn disconnect(&self) -> VpnResult<()> {
        let mut is_connected = self.is_connected.lock().await;
        if !*is_connected {
            return Err(VpnError::NotConnected);
        }

        info!("Disconnecting VPN");

        // Stop protocol handler
        let mut protocol_handler = self.protocol_handler.lock().await;
        if let Some(handler) = protocol_handler.take() {
            handler.stop().await?;
        }

        // Restore DNS
        self.dns_manager.restore().await?;
        
        // Cleanup network
        self.network_manager.cleanup().await?;

        *is_connected = false;
        info!("VPN disconnected successfully");

        Ok(())
    }

    /// Check if VPN is connected
    pub async fn is_connected(&self) -> bool {
        *self.is_connected.lock().await
    }

    /// Get connection statistics
    pub async fn get_stats(&self) -> VpnResult<ConnectionStats> {
        let is_connected = self.is_connected().await;
        if !is_connected {
            return Err(VpnError::NotConnected);
        }

        let protocol_handler = self.protocol_handler.lock().await;
        if let Some(handler) = protocol_handler.as_ref() {
            handler.get_stats().await
        } else {
            Err(VpnError::ProtocolError("No protocol handler".to_string()))
        }
    }

    /// Update configuration
    pub async fn update_config(&mut self, config: VpnConfig) -> VpnResult<()> {
        // Check if we need to reconnect
        let was_connected = self.is_connected().await;
        if was_connected {
            self.disconnect().await?;
        }

        // Update configuration
        self.config = Arc::new(config);

        // Reconnect if it was connected before
        if was_connected {
            self.connect().await?;
        }

        Ok(())
    }

    /// Get current configuration
    pub fn get_config(&self) -> &VpnConfig {
        &self.config
    }
}

/// Connection statistics
#[derive(Debug, Clone)]
pub struct ConnectionStats {
    pub bytes_sent: u64,
    pub bytes_received: u64,
    pub connected_at: chrono::DateTime<chrono::Utc>,
    pub protocol: Protocol,
    pub server_address: String,
}

/// VPN event types
#[derive(Debug, Clone)]
pub enum VpnEvent {
    Connecting,
    Connected(ConnectionStats),
    Disconnecting,
    Disconnected,
    Error(VpnError),
    StatsUpdate(ConnectionStats),
}

/// Event handler trait for VPN events
pub trait VpnEventHandler: Send + Sync {
    fn on_event(&self, event: VpnEvent);
}

/// Global VPN instance (for FFI)
static mut VPN_INSTANCE: Option<Arc<VpnEngine>> = None;
static VPN_INSTANCE_INIT: std::sync::Once = std::sync::Once::new();

/// Initialize global VPN instance (for FFI usage)
#[no_mangle]
pub extern "C" fn vpn_initialize(config_json: *const std::os::raw::c_char) -> i32 {
    VPN_INSTANCE_INIT.call_once(|| {
        let config_str = unsafe {
            if config_json.is_null() {
                error!("Config JSON is null");
                return;
            }
            std::ffi::CStr::from_ptr(config_json).to_str().unwrap_or("{}")
        };

        let config: VpnConfig = match serde_json::from_str(config_str) {
            Ok(c) => c,
            Err(e) => {
                error!("Failed to parse config: {}", e);
                return;
            }
        };

        match VpnEngine::new(config) {
            Ok(engine) => {
                unsafe {
                    VPN_INSTANCE = Some(Arc::new(engine));
                }
                info!("VPN instance initialized successfully");
            }
            Err(e) => {
                error!("Failed to initialize VPN: {}", e);
            }
        }
    });
    
    0
}

/// Connect VPN (for FFI usage)
#[no_mangle]
pub extern "C" fn vpn_connect() -> i32 {
    unsafe {
        if let Some(vpn) = &VPN_INSTANCE {
            let vpn_clone = vpn.clone();
            tokio::spawn(async move {
                if let Err(e) = vpn_clone.connect().await {
                    error!("VPN connect failed: {}", e);
                }
            });
            0
        } else {
            error!("VPN not initialized");
            -1
        }
    }
}

/// Disconnect VPN (for FFI usage)
#[no_mangle]
pub extern "C" fn vpn_disconnect() -> i32 {
    unsafe {
        if let Some(vpn) = &VPN_INSTANCE {
            let vpn_clone = vpn.clone();
            tokio::spawn(async move {
                if let Err(e) = vpn_clone.disconnect().await {
                    error!("VPN disconnect failed: {}", e);
                }
            });
            0
        } else {
            error!("VPN not initialized");
            -1
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn test_vpn_engine_creation() {
        let config = VpnConfig::default();
        let engine = VpnEngine::new(config);
        assert!(engine.is_ok());
    }

    #[tokio::test]
    async fn test_connection_status() {
        let config = VpnConfig::default();
        let engine = VpnEngine::new(config).unwrap();
        assert!(!engine.is_connected().await);
    }
}
