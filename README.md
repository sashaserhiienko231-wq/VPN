# Production-Grade VPN Application

A cross-platform VPN solution with support for WireGuard, OpenVPN, and IKEv2/IPSec protocols.

## Features

- **Cross-platform**: Android, iOS, Windows, macOS, Linux
- **Multiple Protocols**: WireGuard (primary), OpenVPN, IKEv2/IPSec
- **Global Servers**: Multiple regions with automatic latency-based selection
- **Security**: Kill switch, DNS leak protection, no-logs architecture
- **Obfuscation**: Works in restrictive environments with DPI

## Quick Start

### Prerequisites

- Go 1.21+
- Rust 1.70+
- Node.js 18+
- Docker & Docker Compose
- Android Studio (for Android)
- Xcode (for iOS)

### Installation

1. Clone the repository
2. Set up backend infrastructure
3. Build client applications
4. Configure and deploy

See detailed setup instructions in each platform's directory.

## Project Structure

```
VPN/
├── backend/           # Go backend server
├── vpn-core/          # Rust VPN core library
├── android/           # Android app (Kotlin)
├── ios/               # iOS app (Swift)
├── desktop/           # Electron desktop app
├── web/               # Web dashboard
├── infrastructure/    # Docker/Kubernetes configs
├── docs/              # Documentation
└── scripts/           # Build and deployment scripts
```

## Security & Privacy

- Zero-logs architecture
- End-to-end encryption
- Perfect forward secrecy
- DNS and IPv6 leak protection
- Secure key exchange

## License

MIT License - see LICENSE file for details.
