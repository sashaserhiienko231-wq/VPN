//! VPN Protocol implementations

use crate::config::VpnConfig;
use crate::error::{VpnError, VpnResult};
use crate::network::TunnelInterface;
use async_trait::async_trait;
use std::sync::Arc;

pub mod wireguard;
pub mod openvpn;
pub mod ikev2;

/// Protocol handler trait
#[async_trait]
pub trait ProtocolHandler: Send + Sync {
    /// Initialize the protocol with configuration
    async fn initialize(&mut self, config: &VpnConfig) -> VpnResult<()>;

    /// Start the VPN connection
    async fn start(&mut self, tunnel: Box<dyn TunnelInterface>) -> VpnResult<()>;

    /// Stop the VPN connection
    async fn stop(&mut self) -> VpnResult<()>;

    /// Get connection statistics
    async fn get_stats(&self) -> VpnResult<crate::ConnectionStats>;

    /// Check if protocol is connected
    async fn is_connected(&self) -> bool;

    /// Get protocol name
    fn name(&self) -> &'static str;
}

/// Create a protocol handler for the specified protocol
pub fn create_handler(protocol: crate::config::Protocol) -> VpnResult<Box<dyn ProtocolHandler>> {
    match protocol {
        crate::config::Protocol::WireGuard => {
            Ok(Box::new(wireguard::WireGuardHandler::new()?))
        }
        crate::config::Protocol::OpenVPN => {
            Ok(Box::new(openvpn::OpenVpnHandler::new()?))
        }
        crate::config::Protocol::IKEv2 => {
            Ok(Box::new(ikev2::IKEv2Handler::new()?))
        }
    }
}

/// Protocol factory for creating protocol instances
pub struct ProtocolFactory;

impl ProtocolFactory {
    /// Create a new protocol handler
    pub fn create(protocol: crate::config::Protocol) -> VpnResult<Box<dyn ProtocolHandler>> {
        create_handler(protocol)
    }

    /// Get list of supported protocols
    pub fn supported_protocols() -> Vec<&'static str> {
        vec!["wireguard", "openvpn", "ikev2"]
    }

    /// Check if protocol is supported
    pub fn is_supported(protocol: &str) -> bool {
        Self::supported_protocols().contains(&protocol)
    }
}

/// Protocol manager for handling multiple protocols
pub struct ProtocolManager {
    handlers: std::collections::HashMap<String, Box<dyn ProtocolHandler>>,
    active_handler: Option<String>,
}

impl ProtocolManager {
    /// Create a new protocol manager
    pub fn new() -> Self {
        Self {
            handlers: std::collections::HashMap::new(),
            active_handler: None,
        }
    }

    /// Register a protocol handler
    pub fn register_handler(&mut self, name: String, handler: Box<dyn ProtocolHandler>) {
        self.handlers.insert(name, handler);
    }

    /// Set active protocol
    pub fn set_active_protocol(&mut self, name: &str) -> VpnResult<()> {
        if !self.handlers.contains_key(name) {
            return Err(VpnError::protocol(format!("Protocol '{}' not registered", name)));
        }
        self.active_handler = Some(name.to_string());
        Ok(())
    }

    /// Get active protocol handler
    pub fn get_active_handler(&self) -> Option<&dyn ProtocolHandler> {
        self.active_handler.as_ref().and_then(|name| {
            self.handlers.get(name).map(|handler| handler.as_ref())
        })
    }

    /// Get protocol handler by name
    pub fn get_handler(&self, name: &str) -> Option<&dyn ProtocolHandler> {
        self.handlers.get(name).map(|handler| handler.as_ref())
    }

    /// Get list of registered protocols
    pub fn list_protocols(&self) -> Vec<String> {
        self.handlers.keys().cloned().collect()
    }
}

impl Default for ProtocolManager {
    fn default() -> Self {
        Self::new()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_protocol_factory() {
        assert!(ProtocolFactory::is_supported("wireguard"));
        assert!(!ProtocolFactory::is_supported("unknown"));
    }

    #[test]
    fn test_protocol_manager() {
        let mut manager = ProtocolManager::new();
        
        // Test setting active protocol before registration
        assert!(manager.set_active_protocol("wireguard").is_err());
        
        // Test with empty manager
        assert_eq!(manager.list_protocols().len(), 0);
    }
}
