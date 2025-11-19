# Omeagle VITAP Backend

A production-ready Go backend service for generating Agora tokens for video/audio communication and real-time messaging.

## Features

- 🎯 Agora RTC token generation for video/audio calls
- 💬 Agora RTM token generation for real-time messaging
- 🚀 RESTful API with Gin framework
- ✅ Request validation
- 🔒 CORS support
- 📝 Custom logging middleware
- ⚡ Environment-based configuration
- 🏗️ Production-ready architecture

## Project Structure

```
.
├── main.go                 # Application entry point
├── config/                 # Configuration management
│   └── config.go          # Environment config loader
├── handlers/              # HTTP request handlers
│   └── token.go          # Token generation handlers
├── services/              # Business logic layer
│   └── token_service.go  # Token generation service
├── models/                # Data models
│   └── token.go          # Request/response models
├── middleware/            # HTTP middleware
│   ├── cors.go           # CORS handler
│   ├── logger.go         # Custom logger
│   └── error_handler.go  # Error handling
├── routes/                # Route configuration
│   └── routes.go         # API routes setup
├── .env.example          # Environment variables template
├── .gitignore            # Git ignore rules
└── README.md             # This file
```

## Prerequisites

- Go 1.21 or higher
- Agora account with App ID and Certificate

## Setup

1. **Clone the repository:**
```bash
git clone <repository-url>
cd omeagle-vitap-backend
```

2. **Install dependencies:**
```bash
go mod download
```

3. **Create a `.env` file:**
```bash
cp .env.example .env
```

4. **Update `.env` with your Agora credentials:**
```env
PORT=8080
ENVIRONMENT=development
AGORA_APP_ID=your_actual_app_id
AGORA_APP_CERTIFICATE=your_actual_certificate
```

## Running the Server

**Development mode:**
```bash
go run main.go
```

**Production mode:**
```bash
ENVIRONMENT=production go run main.go
```

**Build and run:**
```bash
go build -o server
./server
```

The server will start on `http://localhost:8080` (or the port specified in `.env`).

## API Endpoints

### Health Check
```
GET /health
```

**Response:**
```json
{
  "status": "ok",
  "service": "omeagle-vitap-backend"
}
```

### Generate RTC Token
```
POST /api/v1/token/rtc
```

**Request Body:**
```json
{
  "channelName": "test-channel",
  "uid": 12345,
  "role": "publisher",
  "expiryTime": 3600
}
```

**Parameters:**
- `channelName` (required): The name of the channel
- `uid` (required): User ID (uint32)
- `role` (required): Either "publisher" or "subscriber"
- `expiryTime` (optional): Token expiry time in seconds (default: 3600)

**Response:**
```json
{
  "token": "007eJxT...",
  "expiresAt": 1700000000
}
```

### Generate RTM Token
```
POST /api/v1/token/rtm
```

**Request Body:**
```json
{
  "userId": "user123",
  "expiryTime": 3600
}
```

**Parameters:**
- `userId` (required): User identifier (string)
- `expiryTime` (optional): Token expiry time in seconds (default: 3600)

**Response:**
```json
{
  "token": "007eJxT...",
  "expiresAt": 1700000000
}
```

## Testing with cURL

**Generate RTC Token:**
```bash
curl -X POST http://localhost:8080/api/v1/token/rtc \
  -H "Content-Type: application/json" \
  -d '{
    "channelName": "test-channel",
    "uid": 12345,
    "role": "publisher",
    "expiryTime": 3600
  }'
```

**Generate RTM Token:**
```bash
curl -X POST http://localhost:8080/api/v1/token/rtm \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "user123",
    "expiryTime": 3600
  }'
```

## Error Handling

All errors return a JSON response in the following format:

```json
{
  "error": "Error type",
  "message": "Detailed error message"
}
```

Common HTTP status codes:
- `200 OK` - Success
- `400 Bad Request` - Invalid request parameters
- `500 Internal Server Error` - Server error

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `ENVIRONMENT` | Runtime environment | `development` |
| `AGORA_APP_ID` | Your Agora App ID | Required |
| `AGORA_APP_CERTIFICATE` | Your Agora App Certificate | Required |

## Dependencies

- [Gin](https://github.com/gin-gonic/gin) - HTTP web framework
- [godotenv](https://github.com/joho/godotenv) - Load environment variables
- [go-tokenbuilder](https://github.com/AgoraIO-Community/go-tokenbuilder) - Agora token generation

## License

MIT
