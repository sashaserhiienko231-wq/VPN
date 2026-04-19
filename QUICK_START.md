# VPN Application - Quick Start Guide

This guide will help you get the VPN application running in minutes.

## Prerequisites

- Docker and Docker Compose
- Git
- Node.js 18+ (for web interface development)
- Go 1.21+ (for backend development)
- Rust 1.70+ (for VPN core development)

## Quick Start with Docker

The fastest way to get everything running is using Docker Compose:

```bash
# 1. Clone the repository
git clone https://github.com/your-org/vpn-application.git
cd vpn-application

# 2. Copy environment configuration
cp infrastructure/.env.example infrastructure/.env

# 3. Edit environment variables (optional)
nano infrastructure/.env

# 4. Start all services
cd infrastructure
docker-compose up -d

# 5. Wait for services to be ready
docker-compose logs -f

# 6. Access the services
# - API: http://localhost:8080
# - Grafana: http://localhost:3000 (admin/admin)
# - pgAdmin: http://localhost:5050
# - Redis Commander: http://localhost:8081
```

## Development Setup

### Backend Development

```bash
# 1. Navigate to backend directory
cd backend

# 2. Install dependencies
go mod tidy

# 3. Run the server
go run main.go

# The API will be available at http://localhost:8080
```

### Web Interface Development

```bash
# 1. Navigate to web directory
cd web

# 2. Install dependencies
npm install

# 3. Start development server
npm run dev

# The web interface will be available at http://localhost:5173
```

### Android Development

```bash
# 1. Navigate to Android directory
cd android

# 2. Open in Android Studio
# or build from command line:
./gradlew assembleDebug

# 3. Install on device/emulator
adb install app/build/outputs/apk/debug/app-debug.apk
```

### iOS Development

```bash
# 1. Navigate to iOS directory
cd ios

# 2. Open Xcode project
open VPNClient.xcworkspace

# 3. Build and run in simulator or device
```

### Desktop Development

```bash
# 1. Navigate to desktop directory
cd desktop

# 2. Install dependencies
npm install

# 3. Start development
npm run dev

# The desktop app will launch automatically
```

## First Time Setup

### 1. Create Admin User

```bash
# Register first user via API
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "username": "admin",
    "password": "admin123",
    "first_name": "Admin",
    "last_name": "User"
  }'
```

### 2. Configure VPN Servers

```bash
# Add servers via API (admin access required)
curl -X POST http://localhost:8080/api/v1/admin/servers \
  -H "Authorization: Bearer <your-jwt-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "US_EAST",
    "name": "US East",
    "country": "United States",
    "city": "Virginia",
    "ip_address": "your-server-ip",
    "port": 51820,
    "protocol": "wireguard",
    "wireguard_public_key": "your-public-key"
  }'
```

### 3. Test Connection

```bash
# Connect to VPN
curl -X POST http://localhost:8080/api/v1/vpn/connect \
  -H "Authorization: Bearer <your-jwt-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "protocol": "wireguard",
    "region_code": "US_EAST"
  }'
```

## Configuration

### Environment Variables

Key environment variables to configure:

```bash
# Database
DATABASE_URL=postgres://vpn:password@localhost:5432/vpn?sslmode=disable
REDIS_URL=redis://localhost:6379

# Security
JWT_SECRET=your-super-secret-jwt-key
ENCRYPTION_KEY=your-32-character-encryption-key

# Application
ENVIRONMENT=development
DEBUG=true
PORT=8080

# VPN Configuration
WIREGUARD_SERVER_URL=vpn.example.com
DEFAULT_REGION=US_EAST
```

### WireGuard Server Setup

```bash
# Install WireGuard
sudo apt update && sudo apt install wireguard -y

# Generate keys
wg genkey | sudo tee /etc/wireguard/private.key
sudo chmod 600 /etc/wireguard/private.key
sudo cat /etc/wireguard/private.key | wg pubkey | sudo tee /etc/wireguard/public.key

# Create configuration
sudo tee /etc/wireguard/wg0.conf << EOF
[Interface]
Address = 10.0.0.1/24
ListenPort = 51820
PrivateKey = $(sudo cat /etc/wireguard/private.key)

[Peer]
PublicKey = <client-public-key>
AllowedIPs = 10.0.0.2/32
EOF

# Start WireGuard
sudo systemctl enable wg-quick@wg0
sudo systemctl start wg-quick@wg0
```

## Testing

### Run Tests

```bash
# Backend tests
cd backend
go test ./...

# Web interface tests
cd web
npm test

# Rust core tests
cd vpn-core
cargo test
```

### Integration Tests

```bash
# Test API endpoints
curl -X GET http://localhost:8080/health

# Test authentication
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@example.com", "password": "admin123"}'

# Test VPN endpoints
curl -X GET http://localhost:8080/api/v1/vpn/servers \
  -H "Authorization: Bearer <your-token>"
```

## Common Issues

### Port Conflicts

If you encounter port conflicts, modify the ports in `docker-compose.yml`:

```yaml
services:
  vpn-api:
    ports:
      - "8081:8080"  # Change from 8080 to 8081
```

### Permission Issues

For Docker permission issues:

```bash
# Add user to docker group
sudo usermod -aG docker $USER

# Restart Docker service
sudo systemctl restart docker
```

### SSL Certificate Issues

For development, you can use self-signed certificates:

```bash
# Generate self-signed certificate
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 365 -nodes
```

## Production Deployment

For production deployment, refer to the [Deployment Guide](docs/DEPLOYMENT.md).

Key production considerations:

1. **Security**: Use strong passwords and SSL certificates
2. **Scaling**: Use Kubernetes for container orchestration
3. **Monitoring**: Set up Prometheus and Grafana
4. **Backups**: Configure regular database backups
5. **Updates**: Implement CI/CD pipeline for updates

## Support

- **Documentation**: [docs/](docs/)
- **API Reference**: [docs/API.md](docs/API.md)
- **Architecture**: [ARCHITECTURE.md](ARCHITECTURE.md)
- **Issues**: [GitHub Issues](https://github.com/your-org/vpn-application/issues)

## Next Steps

1. **Configure your VPN servers** with real IP addresses
2. **Set up SSL certificates** for production use
3. **Configure monitoring** and alerting
4. **Set up backups** and disaster recovery
5. **Customize the client applications** with your branding

Happy VPN hosting! 🚀
