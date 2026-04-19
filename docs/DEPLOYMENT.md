# VPN Application Deployment Guide

This guide provides comprehensive instructions for deploying the VPN application in production environments.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Infrastructure Setup](#infrastructure-setup)
3. [Backend Deployment](#backend-deployment)
4. [VPN Server Configuration](#vpn-server-configuration)
5. [Database Setup](#database-setup)
6. [Monitoring and Logging](#monitoring-and-logging)
7. [Security Configuration](#security-configuration)
8. [Client Application Distribution](#client-application-distribution)
9. [Maintenance and Updates](#maintenance-and-updates)

## Prerequisites

### Required Software

- Docker & Docker Compose
- Kubernetes (optional, for production scaling)
- Domain name with SSL certificates
- Cloud provider account (AWS, GCP, Azure, etc.)
- SSL certificates (Let's Encrypt recommended)

### System Requirements

- **Backend**: Minimum 2 CPU cores, 4GB RAM, 50GB storage
- **Database**: Minimum 2 CPU cores, 4GB RAM, 100GB SSD storage
- **VPN Servers**: Minimum 2 CPU cores, 4GB RAM per server
- **Load Balancer**: Minimum 1 CPU core, 2GB RAM

## Infrastructure Setup

### 1. Cloud Provider Setup

Choose your cloud provider and set up the basic infrastructure:

```bash
# Example for AWS
aws configure
aws ec2 create-security-group --group-name vpn-sg --description "VPN Security Group"
aws ec2 authorize-security-group-ingress --group-id sg-xxx --protocol tcp --port 22 --cidr 0.0.0.0/0
aws ec2 authorize-security-group-ingress --group-id sg-xxx --protocol udp --port 51820 --cidr 0.0.0.0/0
```

### 2. Network Configuration

Set up VPC, subnets, and networking components:

```bash
# Create VPC
aws ec2 create-vpc --cidr-block 10.0.0.0/16

# Create subnets
aws ec2 create-subnet --vpc-id vpc-xxx --cidr-block 10.0.1.0/24 --availability-zone us-east-1a
aws ec2 create-subnet --vpc-id vpc-xxx --cidr-block 10.0.2.0/24 --availability-zone us-east-1b
```

### 3. DNS Configuration

Configure DNS records for your VPN services:

```
vpn.example.com     A     <load-balancer-ip>
api.vpn.example.com A     <api-server-ip>
wg1.vpn.example.com A     <wireguard-server-1-ip>
wg2.vpn.example.com A     <wireguard-server-2-ip>
```

## Backend Deployment

### 1. Docker Deployment

Using Docker Compose for production:

```bash
# Clone the repository
git clone https://github.com/your-org/vpn-application.git
cd vpn-application

# Copy environment configuration
cp infrastructure/.env.example infrastructure/.env

# Edit environment variables
nano infrastructure/.env

# Deploy with Docker Compose
cd infrastructure
docker-compose up -d
```

### 2. Kubernetes Deployment

For production scaling with Kubernetes:

```yaml
# k8s/namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: vpn-system

---
# k8s/backend-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: vpn-backend
  namespace: vpn-system
spec:
  replicas: 3
  selector:
    matchLabels:
      app: vpn-backend
  template:
    metadata:
      labels:
        app: vpn-backend
    spec:
      containers:
      - name: backend
        image: vpn-backend:latest
        ports:
        - containerPort: 8080
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: vpn-secrets
              key: database-url
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: vpn-secrets
              key: jwt-secret
```

```bash
# Deploy to Kubernetes
kubectl apply -f k8s/
```

### 3. Environment Variables

Configure the following environment variables:

```bash
# Database Configuration
DATABASE_URL=postgres://vpn:password@postgres:5432/vpn?sslmode=disable
REDIS_URL=redis://:password@redis:6379

# Security
JWT_SECRET=your-super-secret-jwt-key-change-in-production
ENCRYPTION_KEY=your-32-character-encryption-key

# Application
ENVIRONMENT=production
DEBUG=false
PORT=8080

# VPN Configuration
WIREGUARD_SERVER_URL=vpn.example.com
DEFAULT_REGION=US_EAST
```

## VPN Server Configuration

### 1. WireGuard Server Setup

```bash
# Install WireGuard
sudo apt update
sudo apt install wireguard -y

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
# Example peer configuration
PublicKey = <client-public-key>
AllowedIPs = 10.0.0.2/32
EOF

# Enable IP forwarding
echo "net.ipv4.ip_forward=1" | sudo tee /etc/sysctl.d/99-forwarding.conf
sudo sysctl -p

# Start WireGuard
sudo systemctl enable wg-quick@wg0
sudo systemctl start wg-quick@wg0
```

### 2. OpenVPN Server Setup

```bash
# Install OpenVPN
sudo apt update
sudo apt install openvpn easy-rsa -y

# Set up Easy-RSA
make-cadir ~/openvpn-ca
cd ~/openvpn-ca

# Build CA
./easyrsa init-pki
./easyrsa build-ca nopass

# Generate server certificate
./easyrsa gen-req server nopass
./easyrsa sign-req server server

# Generate DH parameters
./easyrsa gen-dh

# Create server configuration
sudo tee /etc/openvpn/server.conf << EOF
port 1194
proto udp
dev tun
ca ca.crt
cert server.crt
key server.key
dh dh.pem
server 10.8.0.0 255.255.255.0
ifconfig-pool-persist ipp.txt
keepalive 10 120
cipher AES-256-CBC
persist-key
persist-tun
status openvpn-status.log
verb 3
EOF

# Start OpenVPN
sudo systemctl enable openvpn@server
sudo systemctl start openvpn@server
```

### 3. IKEv2 Server Setup (strongSwan)

```bash
# Install strongSwan
sudo apt update
sudo apt install strongswan -y

# Configure strongSwan
sudo tee /etc/ipsec.conf << EOF
config setup
    charondebug="ike 2, knl 2, cfg 2"

conn vpn-server
    auto=add
    dpdaction=clear
    dpddelay=300s
    dpdtimeout=1h
    keyexchange=ikev2
    left=%any
    leftid=@vpn.example.com
    leftauth=pubkey
    leftcert=vpn-server.crt
    leftsendcert=always
    leftsubnet=0.0.0.0/0
    right=%any
    rightid=%any
    rightauth=eap-mschapv2
    rightsourceip=10.10.0.0/24
    eap_identity=%identity
EOF

# Start strongSwan
sudo systemctl enable strongswan
sudo systemctl start strongswan
```

## Database Setup

### 1. PostgreSQL Configuration

```sql
-- Create database and user
CREATE DATABASE vpn;
CREATE USER vpn WITH PASSWORD 'securepassword';
GRANT ALL PRIVILEGES ON DATABASE vpn TO vpn;

-- Configure PostgreSQL settings
-- Edit /etc/postgresql/15/main/postgresql.conf
shared_buffers = 256MB
effective_cache_size = 1GB
maintenance_work_mem = 64MB
checkpoint_completion_target = 0.9
wal_buffers = 16MB
default_statistics_target = 100
random_page_cost = 1.1
effective_io_concurrency = 200
```

### 2. Redis Configuration

```bash
# Configure Redis for production
sudo tee /etc/redis/redis.conf << EOF
bind 127.0.0.1
port 6379
requirepass your-redis-password
maxmemory 512mb
maxmemory-policy allkeys-lru
save 900 1
save 300 10
save 60 10000
EOF

# Start Redis
sudo systemctl enable redis
sudo systemctl start redis
```

## Monitoring and Logging

### 1. Prometheus Configuration

```yaml
# prometheus.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'vpn-backend'
    static_configs:
      - targets: ['vpn-backend:8080']
    metrics_path: '/metrics'
    scrape_interval: 30s

  - job_name: 'node-exporter'
    static_configs:
      - targets: ['node-exporter:9100']
```

### 2. Grafana Dashboard

Import the provided Grafana dashboard configurations:

```bash
# Import dashboards
curl -X POST \
  http://admin:admin@localhost:3000/api/dashboards/db \
  -H 'Content-Type: application/json' \
  -d @grafana/dashboards/vpn-dashboard.json
```

### 3. Log Aggregation

Set up centralized logging with ELK stack or similar:

```yaml
# docker-compose.logging.yml
version: '3.8'
services:
  elasticsearch:
    image: docker.elastic.co/elasticsearch/elasticsearch:8.5.0
    environment:
      - discovery.type=single-node
      - xpack.security.enabled=false
    ports:
      - "9200:9200"

  logstash:
    image: docker.elastic.co/logstash/logstash:8.5.0
    ports:
      - "5044:5044"
    volumes:
      - ./logstash/pipeline:/usr/share/logstash/pipeline

  kibana:
    image: docker.elastic.co/kibana/kibana:8.5.0
    ports:
      - "5601:5601"
    environment:
      - ELASTICSEARCH_HOSTS=http://elasticsearch:9200
```

## Security Configuration

### 1. SSL/TLS Setup

```bash
# Install certbot
sudo apt install certbot python3-certbot-nginx -y

# Obtain SSL certificate
sudo certbot --nginx -d vpn.example.com -d api.vpn.example.com

# Set up auto-renewal
sudo crontab -e
# Add: 0 12 * * * /usr/bin/certbot renew --quiet
```

### 2. Firewall Configuration

```bash
# Configure UFW firewall
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow ssh
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw allow 51820/udp
sudo ufw enable
```

### 3. Security Headers

Configure Nginx with security headers:

```nginx
# nginx.conf
server {
    listen 443 ssl http2;
    server_name vpn.example.com;

    # SSL configuration
    ssl_certificate /etc/letsencrypt/live/vpn.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/vpn.example.com/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-RSA-AES256-GCM-SHA512:DHE-RSA-AES256-GCM-SHA512;

    # Security headers
    add_header X-Frame-Options DENY;
    add_header X-Content-Type-Options nosniff;
    add_header X-XSS-Protection "1; mode=block";
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
    add_header Content-Security-Policy "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'";

    location / {
        proxy_pass http://vpn-backend:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## Client Application Distribution

### 1. Android App Distribution

```bash
# Build release APK
cd android
./gradlew assembleRelease

# Sign APK (if not already signed in build process)
jarsigner -verbose -sigalg SHA1withRSA -digestalg SHA1 -keystore my-release-key.keystore app-release.apk alias_name

# Upload to Google Play Console
# or distribute via direct download
```

### 2. iOS App Distribution

```bash
# Build for App Store
cd ios
xcodebuild -workspace VPNClient.xcworkspace -scheme VPNClient -configuration Release archive

# Upload to App Store Connect
xcodebuild -exportArchive -archivePath VPNClient.xcarchive -exportPath ./build -exportOptionsPlist ExportOptions.plist
```

### 3. Desktop App Distribution

```bash
# Build for all platforms
cd desktop
npm run build

# Package for distribution
npm run package:win    # Windows
npm run package:mac    # macOS
npm run package:linux  # Linux

# Create installer
npm run dist
```

## Maintenance and Updates

### 1. Backup Strategy

```bash
# Database backup script
#!/bin/bash
BACKUP_DIR="/backups"
DATE=$(date +%Y%m%d_%H%M%S)

# PostgreSQL backup
pg_dump -h postgres -U vpn vpn > $BACKUP_DIR/vpn_db_$DATE.sql

# Redis backup
redis-cli --rdb $BACKUP_DIR/redis_$DATE.rdb

# Configuration backup
tar -czf $BACKUP_DIR/config_$DATE.tar.gz /etc/wireguard /etc/openvpn

# Clean old backups (keep 30 days)
find $BACKUP_DIR -name "*.sql" -mtime +30 -delete
find $BACKUP_DIR -name "*.rdb" -mtime +30 -delete
find $BACKUP_DIR -name "*.tar.gz" -mtime +30 -delete
```

### 2. Update Process

```bash
# Update backend services
cd infrastructure
docker-compose pull
docker-compose up -d

# Update VPN servers
sudo apt update && sudo apt upgrade -y
sudo systemctl restart wg-quick@wg0
```

### 3. Monitoring Alerts

Set up monitoring alerts for:

- High CPU/memory usage
- Disk space running low
- VPN connection failures
- Database connection issues
- SSL certificate expiration

## Troubleshooting

### Common Issues

1. **VPN Connection Fails**
   - Check firewall rules
   - Verify server configuration
   - Check client credentials

2. **High Latency**
   - Monitor server load
   - Check network congestion
   - Consider adding more servers

3. **Database Issues**
   - Check connection strings
   - Monitor database performance
   - Verify backup integrity

### Log Locations

- Backend logs: `/var/log/vpn-backend/`
- WireGuard logs: `journalctl -u wg-quick@wg0`
- OpenVPN logs: `/var/log/openvpn/`
- Nginx logs: `/var/log/nginx/`

## Performance Optimization

### Database Optimization

```sql
-- Add indexes for better performance
CREATE INDEX idx_connections_user_id ON connections(user_id);
CREATE INDEX idx_connections_created_at ON connections(created_at);
CREATE INDEX idx_vpn_configurations_user_id ON vpn_configurations(user_id);

-- Analyze query performance
EXPLAIN ANALYZE SELECT * FROM connections WHERE user_id = 1;
```

### Caching Strategy

```bash
# Redis caching configuration
# Cache user sessions for 30 minutes
SETEX session:user:123 1800 "session_data"

# Cache server list for 5 minutes
SETEX servers:list 300 "server_data"

# Cache VPN configurations for 1 hour
SETEX vpn:config:user:123 3600 "config_data"
```

This deployment guide provides a comprehensive foundation for deploying the VPN application in production. Adjust the configurations based on your specific requirements and infrastructure.
