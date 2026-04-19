//! Error handling for the VPN core library

use thiserror::Error;

/// Main VPN error type
#[derive(Error, Debug)]
pub enum VpnError {
    #[error("Configuration error: {0}")]
    Config(String),

    #[error("Network error: {0}")]
    Network(String),

    #[error("Protocol error: {0}")]
    Protocol(String),

    #[error("Cryptographic error: {0}")]
    Crypto(String),

    #[error("DNS error: {0}")]
    Dns(String),

    #[error("Tunnel error: {0}")]
    Tunnel(String),

    #[error("Permission denied: {0}")]
    PermissionDenied(String),

    #[error("Already connected")]
    AlreadyConnected,

    #[error("Not connected")]
    NotConnected,

    #[error("Connection failed: {0}")]
    ConnectionFailed(String),

    #[error("Timeout: {0}")]
    Timeout(String),

    #[error("IO error: {0}")]
    Io(#[from] std::io::Error),

    #[error("Serialization error: {0}")]
    Serialization(#[from] serde_json::Error),

    #[error("TOML error: {0}")]
    Toml(#[from] toml::de::Error),

    #[error("Invalid argument: {0}")]
    InvalidArgument(String),

    #[error("Not implemented: {0}")]
    NotImplemented(String),

    #[error("Internal error: {0}")]
    Internal(String),
}

/// Result type for VPN operations
pub type VpnResult<T> = Result<T, VpnError>;

impl VpnError {
    /// Create a new configuration error
    pub fn config<S: Into<String>>(msg: S) -> Self {
        VpnError::Config(msg.into())
    }

    /// Create a new network error
    pub fn network<S: Into<String>>(msg: S) -> Self {
        VpnError::Network(msg.into())
    }

    /// Create a new protocol error
    pub fn protocol<S: Into<String>>(msg: S) -> Self {
        VpnError::Protocol(msg.into())
    }

    /// Create a new crypto error
    pub fn crypto<S: Into<String>>(msg: S) -> Self {
        VpnError::Crypto(msg.into())
    }

    /// Create a new DNS error
    pub fn dns<S: Into<String>>(msg: S) -> Self {
        VpnError::Dns(msg.into())
    }

    /// Create a new tunnel error
    pub fn tunnel<S: Into<String>>(msg: S) -> Self {
        VpnError::Tunnel(msg.into())
    }

    /// Create a new permission denied error
    pub fn permission_denied<S: Into<String>>(msg: S) -> Self {
        VpnError::PermissionDenied(msg.into())
    }

    /// Create a new connection failed error
    pub fn connection_failed<S: Into<String>>(msg: S) -> Self {
        VpnError::ConnectionFailed(msg.into())
    }

    /// Create a new timeout error
    pub fn timeout<S: Into<String>>(msg: S) -> Self {
        VpnError::Timeout(msg.into())
    }

    /// Create a new invalid argument error
    pub fn invalid_argument<S: Into<String>>(msg: S) -> Self {
        VpnError::InvalidArgument(msg.into())
    }

    /// Create a new not implemented error
    pub fn not_implemented<S: Into<String>>(msg: S) -> Self {
        VpnError::NotImplemented(msg.into())
    }

    /// Create a new internal error
    pub fn internal<S: Into<String>>(msg: S) -> Self {
        VpnError::Internal(msg.into())
    }

    /// Check if this is a recoverable error
    pub fn is_recoverable(&self) -> bool {
        match self {
            VpnError::Network(_) | VpnError::Timeout(_) | VpnError::ConnectionFailed(_) => true,
            _ => false,
        }
    }

    /// Check if this is a configuration error
    pub fn is_config_error(&self) -> bool {
        matches!(self, VpnError::Config(_))
    }

    /// Check if this is a permission error
    pub fn is_permission_error(&self) -> bool {
        matches!(self, VpnError::PermissionDenied(_))
    }
}

/// Error codes for FFI interface
#[repr(C)]
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum VpnErrorCode {
    Success = 0,
    ConfigError = -1,
    NetworkError = -2,
    ProtocolError = -3,
    CryptoError = -4,
    DnsError = -5,
    TunnelError = -6,
    PermissionDenied = -7,
    AlreadyConnected = -8,
    NotConnected = -9,
    ConnectionFailed = -10,
    Timeout = -11,
    InvalidArgument = -12,
    NotImplemented = -13,
    InternalError = -14,
    UnknownError = -99,
}

impl From<VpnError> for VpnErrorCode {
    fn from(error: VpnError) -> Self {
        match error {
            VpnError::Config(_) => VpnErrorCode::ConfigError,
            VpnError::Network(_) => VpnErrorCode::NetworkError,
            VpnError::Protocol(_) => VpnErrorCode::ProtocolError,
            VpnError::Crypto(_) => VpnErrorCode::CryptoError,
            VpnError::Dns(_) => VpnErrorCode::DnsError,
            VpnError::Tunnel(_) => VpnErrorCode::TunnelError,
            VpnError::PermissionDenied(_) => VpnErrorCode::PermissionDenied,
            VpnError::AlreadyConnected => VpnErrorCode::AlreadyConnected,
            VpnError::NotConnected => VpnErrorCode::NotConnected,
            VpnError::ConnectionFailed(_) => VpnErrorCode::ConnectionFailed,
            VpnError::Timeout(_) => VpnErrorCode::Timeout,
            VpnError::InvalidArgument(_) => VpnErrorCode::InvalidArgument,
            VpnError::NotImplemented(_) => VpnErrorCode::NotImplemented,
            VpnError::Internal(_) => VpnErrorCode::InternalError,
            _ => VpnErrorCode::UnknownError,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_error_creation() {
        let error = VpnError::config("Invalid configuration");
        assert!(error.is_config_error());
        assert!(!error.is_permission_error());
    }

    #[test]
    fn test_error_codes() {
        let error = VpnError::AlreadyConnected;
        let code = VpnErrorCode::from(error);
        assert_eq!(code, VpnErrorCode::AlreadyConnected);
    }

    #[test]
    fn test_recoverable_errors() {
        let network_error = VpnError::network("Connection failed");
        assert!(network_error.is_recoverable());

        let config_error = VpnError::config("Invalid config");
        assert!(!config_error.is_recoverable());
    }
}
