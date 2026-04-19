# VPN API Documentation

This document provides comprehensive API documentation for the VPN backend service.

## Base URL

```
Production: https://api.vpn.example.com
Development: http://localhost:8080
```

## Authentication

The API uses JWT (JSON Web Token) authentication. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## Response Format

All API responses follow this format:

```json
{
  "success": true,
  "data": {},
  "error": null,
  "message": "Operation completed successfully"
}
```

## Error Responses

Error responses include detailed error information:

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input parameters",
    "details": {}
  },
  "message": "Request failed"
}
```

## Authentication Endpoints

### Register User

Register a new user account.

**Endpoint:** `POST /api/v1/auth/register`

**Request Body:**

```json
{
  "email": "user@example.com",
  "username": "johndoe",
  "password": "securepassword123",
  "first_name": "John",
  "last_name": "Doe"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "refresh_token_here",
    "expires_at": "2023-12-01T12:00:00Z",
    "user": {
      "id": 1,
      "email": "user@example.com",
      "username": "johndoe",
      "first_name": "John",
      "last_name": "Doe",
      "is_premium": false,
      "created_at": "2023-11-01T10:00:00Z"
    }
  },
  "message": "User registered successfully"
}
```

### Login

Authenticate user and receive tokens.

**Endpoint:** `POST /api/v1/auth/login`

**Request Body:**

```json
{
  "email": "user@example.com",
  "password": "securepassword123"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "refresh_token_here",
    "expires_at": "2023-12-01T12:00:00Z",
    "user": {
      "id": 1,
      "email": "user@example.com",
      "username": "johndoe",
      "first_name": "John",
      "last_name": "Doe",
      "is_premium": false
    }
  },
  "message": "Login successful"
}
```

### Refresh Token

Refresh access token using refresh token.

**Endpoint:** `POST /api/v1/auth/refresh`

**Request Body:**

```json
{
  "refresh_token": "refresh_token_here"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "access_token": "new_access_token_here",
    "refresh_token": "new_refresh_token_here",
    "expires_at": "2023-12-01T12:00:00Z",
    "user": {
      "id": 1,
      "email": "user@example.com",
      "username": "johndoe"
    }
  },
  "message": "Token refreshed successfully"
}
```

### Logout

Invalidate refresh token and logout user.

**Endpoint:** `POST /api/v1/auth/logout`

**Request Body:**

```json
{
  "refresh_token": "refresh_token_here"
}
```

**Response:**

```json
{
  "success": true,
  "data": null,
  "message": "Logged out successfully"
}
```

## VPN Endpoints

### Connect to VPN

Establish a VPN connection.

**Endpoint:** `POST /api/v1/vpn/connect`

**Request Body:**

```json
{
  "protocol": "wireguard",
  "region_code": "US_EAST"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "configuration": "[Interface]\nPrivateKey = abc123...\nAddress = 10.0.0.2/24\nDNS = 1.1.1.1\n\n[Peer]\nPublicKey = def456...\nAllowedIPs = 0.0.0.0/0\nEndpoint = us-east.vpn.example.com:51820",
    "private_key": "abc123...",
    "public_key": "def456...",
    "local_ip": "10.0.0.2",
    "server_ip": "us-east.vpn.example.com",
    "port": 51820,
    "protocol": "wireguard",
    "dns_servers": ["1.1.1.1", "8.8.8.8"]
  },
  "message": "VPN connection established"
}
```

### Disconnect from VPN

Terminate VPN connection.

**Endpoint:** `POST /api/v1/vpn/disconnect/{config_id}`

**Response:**

```json
{
  "success": true,
  "data": null,
  "message": "Disconnected successfully"
}
```

### Get VPN Configurations

Retrieve user's VPN configurations.

**Endpoint:** `GET /api/v1/vpn/configurations`

**Response:**

```json
{
  "success": true,
  "data": {
    "configurations": [
      {
        "id": 1,
        "protocol": "wireguard",
        "region_code": "US_EAST",
        "local_ip": "10.0.0.2",
        "is_active": true,
        "created_at": "2023-11-01T10:00:00Z"
      }
    ]
  },
  "message": "Configurations retrieved successfully"
}
```

### Get Available Servers

Retrieve list of available VPN servers.

**Endpoint:** `GET /api/v1/vpn/servers`

**Response:**

```json
{
  "success": true,
  "data": {
    "servers": [
      {
        "id": 1,
        "code": "US_EAST",
        "name": "US East",
        "country": "United States",
        "city": "Virginia",
        "ip_address": "us-east.vpn.example.com",
        "port": 51820,
        "protocol": "wireguard",
        "latitude": 39.0438,
        "longitude": -77.4874,
        "load": 25,
        "max_load": 100,
        "is_active": true,
        "ping": 45
      }
    ]
  },
  "message": "Servers retrieved successfully"
}
```

### Get Optimal Region

Get the optimal server region based on client location.

**Endpoint:** `GET /api/v1/vpn/servers/optimal`

**Response:**

```json
{
  "success": true,
  "data": {
    "server": {
      "id": 1,
      "code": "US_EAST",
      "name": "US East",
      "country": "United States",
      "city": "Virginia",
      "ip_address": "us-east.vpn.example.com",
      "port": 51820,
      "load": 25,
      "ping": 45
    }
  },
  "message": "Optimal server found"
}
```

### Update Connection Stats

Update VPN connection statistics.

**Endpoint:** `POST /api/v1/vpn/stats`

**Request Body:**

```json
{
  "bytes_up": 1048576,
  "bytes_down": 2097152
}
```

**Response:**

```json
{
  "success": true,
  "data": null,
  "message": "Stats updated successfully"
}
```

## User Endpoints

### Get Profile

Retrieve user profile information.

**Endpoint:** `GET /api/v1/user/profile`

**Response:**

```json
{
  "success": true,
  "data": {
    "user": {
      "id": 1,
      "email": "user@example.com",
      "username": "johndoe",
      "first_name": "John",
      "last_name": "Doe",
      "is_premium": false,
      "data_limit": 107374182400,
      "data_used": 1073741824,
      "created_at": "2023-11-01T10:00:00Z"
    }
  },
  "message": "Profile retrieved successfully"
}
```

### Update Profile

Update user profile information.

**Endpoint:** `PUT /api/v1/user/profile`

**Request Body:**

```json
{
  "first_name": "John",
  "last_name": "Smith"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "user": {
      "id": 1,
      "email": "user@example.com",
      "username": "johndoe",
      "first_name": "John",
      "last_name": "Smith",
      "is_premium": false
    }
  },
  "message": "Profile updated successfully"
}
```

### Change Password

Change user password.

**Endpoint:** `POST /api/v1/user/change-password`

**Request Body:**

```json
{
  "old_password": "oldpassword123",
  "new_password": "newpassword456"
}
```

**Response:**

```json
{
  "success": true,
  "data": null,
  "message": "Password changed successfully"
}
```

### Get Usage Statistics

Retrieve user's data usage statistics.

**Endpoint:** `GET /api/v1/user/usage-stats`

**Response:**

```json
{
  "success": true,
  "data": {
    "data_limit": 107374182400,
    "data_used": 1073741824,
    "data_remaining": 106300441088,
    "usage_percentage": 1.0,
    "is_premium": false,
    "active_connections": 1,
    "total_connections": 25
  },
  "message": "Usage statistics retrieved successfully"
}
```

### Delete Account

Delete user account and all associated data.

**Endpoint:** `DELETE /api/v1/user/account`

**Response:**

```json
{
  "success": true,
  "data": null,
  "message": "Account deleted successfully"
}
```

## Admin Endpoints

### Get All Servers (Admin)

Retrieve all servers with detailed statistics.

**Endpoint:** `GET /api/v1/admin/servers`

**Response:**

```json
{
  "success": true,
  "data": {
    "servers": [
      {
        "id": 1,
        "code": "US_EAST",
        "name": "US East",
        "country": "United States",
        "city": "Virginia",
        "ip_address": "us-east.vpn.example.com",
        "port": 51820,
        "protocol": "wireguard",
        "load": 25,
        "max_load": 100,
        "is_active": true,
        "ping": 45,
        "wireguard_public_key": "abc123...",
        "created_at": "2023-11-01T10:00:00Z"
      }
    ]
  },
  "message": "Servers retrieved successfully"
}
```

### Get Server Statistics (Admin)

Get detailed statistics for a specific server.

**Endpoint:** `GET /api/v1/admin/servers/{server_id}/stats`

**Response:**

```json
{
  "success": true,
  "data": {
    "server": {
      "id": 1,
      "code": "US_EAST",
      "name": "US East",
      "load": 25,
      "max_load": 100
    },
    "active_connections": 50,
    "total_connections_today": 125,
    "bandwidth_usage": 1073741824,
    "load_percentage": 25.0,
    "status": "online"
  },
  "message": "Server statistics retrieved successfully"
}
```

### Get Global Statistics (Admin)

Get global system statistics.

**Endpoint:** `GET /api/v1/admin/stats/global`

**Response:**

```json
{
  "success": true,
  "data": {
    "total_servers": 10,
    "total_active_connections": 500,
    "total_connections_today": 2500,
    "total_users": 10000,
    "premium_users": 1500,
    "timestamp": "2023-11-01T12:00:00Z"
  },
  "message": "Global statistics retrieved successfully"
}
```

### Add Server (Admin)

Add a new VPN server.

**Endpoint:** `POST /api/v1/admin/servers`

**Request Body:**

```json
{
  "code": "EU_LONDON",
  "name": "EU London",
  "country": "United Kingdom",
  "city": "London",
  "ip_address": "eu-london.vpn.example.com",
  "port": 51820,
  "protocol": "wireguard",
  "latitude": 51.5074,
  "longitude": -0.1278,
  "max_load": 100,
  "wireguard_public_key": "abc123...",
  "is_active": true
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "server": {
      "id": 11,
      "code": "EU_LONDON",
      "name": "EU London",
      "country": "United Kingdom",
      "city": "London",
      "ip_address": "eu-london.vpn.example.com",
      "port": 51820,
      "protocol": "wireguard",
      "latitude": 51.5074,
      "longitude": -0.1278,
      "load": 0,
      "max_load": 100,
      "is_active": true,
      "wireguard_public_key": "abc123...",
      "created_at": "2023-11-01T12:00:00Z"
    }
  },
  "message": "Server added successfully"
}
```

### Update Server (Admin)

Update existing server configuration.

**Endpoint:** `PUT /api/v1/admin/servers/{server_id}`

**Request Body:**

```json
{
  "load": 30,
  "ping": 50,
  "is_active": true
}
```

**Response:**

```json
{
  "success": true,
  "data": null,
  "message": "Server updated successfully"
}
```

### Deactivate Server (Admin)

Deactivate a VPN server.

**Endpoint:** `DELETE /api/v1/admin/servers/{server_id}`

**Response:**

```json
{
  "success": true,
  "data": null,
  "message": "Server deactivated successfully"
}
```

## Health Check

### System Health

Check system health status.

**Endpoint:** `GET /health`

**Response:**

```json
{
  "status": "ok",
  "timestamp": "2023-11-01T12:00:00Z",
  "version": "1.0.0"
}
```

## Rate Limiting

API endpoints are rate-limited to prevent abuse:

- **Authentication endpoints**: 5 requests per minute
- **VPN endpoints**: 10 requests per minute
- **User endpoints**: 20 requests per minute
- **Admin endpoints**: 30 requests per minute

Rate limit headers are included in responses:

```
X-RateLimit-Limit: 10
X-RateLimit-Remaining: 9
X-RateLimit-Reset: 1698840000
```

## Error Codes

| Code | Description |
|------|-------------|
| AUTH_001 | Invalid credentials |
| AUTH_002 | Token expired |
| AUTH_003 | Invalid token |
| VPN_001 | Connection failed |
| VPN_002 | Server unavailable |
| VPN_003 | Configuration error |
| USER_001 | User not found |
| USER_002 | Email already exists |
| USER_003 | Invalid password |
| ADMIN_001 | Insufficient permissions |
| ADMIN_002 | Server not found |
| SYSTEM_001 | Internal server error |
| SYSTEM_002 | Database error |
| SYSTEM_003 | Network error |

## SDKs and Libraries

Official SDKs are available for:

- **JavaScript/TypeScript**: `npm install vpn-client-sdk`
- **Python**: `pip install vpn-client-sdk`
- **Java**: `implementation 'com.vpn:client-sdk:1.0.0'`
- **Swift**: `pod 'VPNClientSDK'`
- **Kotlin**: `implementation 'com.vpn:client-sdk:1.0.0'`

Example usage with JavaScript SDK:

```javascript
import { VPNClient } from 'vpn-client-sdk';

const client = new VPNClient({
  baseURL: 'https://api.vpn.example.com',
  timeout: 10000
});

// Login
const loginResponse = await client.auth.login({
  email: 'user@example.com',
  password: 'password123'
});

// Connect to VPN
const connectResponse = await client.vpn.connect({
  protocol: 'wireguard',
  region_code: 'US_EAST'
});
```

## Webhooks

Configure webhooks to receive real-time notifications:

### Connection Events

```json
{
  "event": "vpn.connected",
  "data": {
    "user_id": 1,
    "server_id": 1,
    "protocol": "wireguard",
    "timestamp": "2023-11-01T12:00:00Z"
  }
}
```

### Usage Alerts

```json
{
  "event": "usage.alert",
  "data": {
    "user_id": 1,
    "usage_percentage": 90.5,
    "data_used": 97108864,
    "data_limit": 107374182400,
    "timestamp": "2023-11-01T12:00:00Z"
  }
}
```

Configure webhooks in the admin panel or via API:

```bash
curl -X POST https://api.vpn.example.com/api/v1/admin/webhooks \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://your-app.com/webhooks",
    "events": ["vpn.connected", "vpn.disconnected", "usage.alert"],
    "secret": "webhook_secret"
  }'
```

This API documentation provides comprehensive coverage of all available endpoints and features. For additional support, contact the development team or refer to the SDK documentation.
