# API Documentation

## Base URL
```
http://localhost:8080
```

## Authentication

**No authentication required** - All endpoints are public.

---

## Endpoints

### 1. Health Check

**Endpoint:** `GET /health`

**Response:**
```json
{
  "status": "ok",
  "service": "omeagle-vitap-backend"
}
```

---

### 2. Generate RTC Token (Voice/Video)

Generate token for Agora voice and video calls.

**Endpoint:** `POST /api/v1/token/rtc`

**Request:**
```json
{
  "channelName": "string (required)",
  "uid": "number (required)"
}
```

**Response:**
```json
{
  "token": "007eJxTYBBbsMMnKq3xzKmXLo...",
  "expiresAt": 1732000000
}
```

**Example:**
```bash
curl -X POST http://localhost:8080/api/v1/token/rtc \
  -H "Content-Type: application/json" \
  -d '{
    "channelName": "room-123",
    "uid": 12345
  }'
```

---

## Default Settings

- **Role:** Publisher (can send/receive audio/video)
- **Token Expiry:** 480 seconds (8 minutes)

## Error Responses

**400 Bad Request:**
```json
{
  "error": "Invalid request",
  "message": "validation error details"
}
```

**500 Internal Server Error:**
```json
{
  "error": "Failed to generate token",
  "message": "error details"
}
```

---

## Integration Example (React)

```javascript
// Generate RTC token for video/voice call
const rtcResponse = await fetch('http://localhost:8080/api/v1/token/rtc', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    channelName: 'my-room',
    uid: 12345
  })
});

const { token: rtcToken } = await rtcResponse.json();
```
