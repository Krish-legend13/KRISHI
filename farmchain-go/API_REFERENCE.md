# FarmChain Backend API Reference

**Base URL:** `http://localhost:5001`

## Authentication Endpoints

### Register Farmer
```
POST /api/auth/register/farmer
Content-Type: application/json

Body:
{
  "name": "Farmer Name",
  "phone": "9876543210",
  "village": "Village Name",
  "password": "password123"
}

Response:
{
  "success": true,
  "data": {
    "farmer": {...},
    "token": "eyJhbGciOiJIUzI1NiIs..."
  }
}
```

### Register Consumer
```
POST /api/auth/register/consumer
Content-Type: application/json

Body:
{
  "name": "Consumer Name",
  "phone": "9876543210",
  "email": "consumer@email.com",
  "password": "password123"
}

Response:
{
  "success": true,
  "data": {
    "consumer": {...},
    "token": "eyJhbGciOiJIUzI1NiIs..."
  }
}
```

### Login
```
POST /api/auth/login
Content-Type: application/json

Body:
{
  "phone": "9876543210",
  "password": "password123"
}

Response:
{
  "success": true,
  "data": {
    "user": {...},
    "token": "eyJhbGciOiJIUzI1NiIs..."
  }
}
```

## Product Endpoints

### Register Product (Requires Farmer Auth)
```
POST /api/products
Authorization: Bearer <token>
Content-Type: application/json

Body:
{
  "name": "Product Name",
  "category": "Vegetables",
  "basePrice": 100,
  "quantity": 50,
  "unit": "kg",
  "harvestDate": "2026-04-01T00:00:00Z",
  "isOrganic": true,
  "grade": "A"
}

Response:
{
  "success": true,
  "data": {
    "product": {
      "batchId": "FAR-PRO-020426-ABC",
      "name": "Product Name",
      "qrCode": "data:image/png;base64,...",
      ...
    },
    "blockchain": {
      "blockHash": "abc123...",
      "blockNumber": 1,
      "verified": true
    },
    "verification": {
      "qrCode": "data:image/png;base64,...",
      "url": "http://localhost:5001/api/products/verify/FAR-PRO-020426-ABC"
    }
  }
}
```

### Get All Products
```
GET /api/products

Response:
{
  "success": true,
  "data": {
    "products": [...],
    "total": 10
  }
}
```

### Get Product by Batch ID
```
GET /api/products/:batchId

Response:
{
  "success": true,
  "data": {
    "product": {...}
  }
}
```

### Verify Product from Blockchain
```
GET /api/products/verify/:batchId

Response:
{
  "success": true,
  "data": {
    "product": {...},
    "blockchain": {
      "verified": true,
      "blockHash": "abc123...",
      "timestamp": "2026-04-02T00:00:00Z"
    }
  }
}
```

### Add Review (Requires Consumer Auth)
```
POST /api/products/:batchId/review
Authorization: Bearer <token>
Content-Type: application/json

Body:
{
  "rating": 5,
  "comment": "Excellent quality!"
}

Response:
{
  "success": true,
  "message": "Review added successfully"
}
```

## Dashboard Endpoints

### Farmer Dashboard (Requires Farmer Auth)
```
GET /api/dashboard/farmer
Authorization: Bearer <token>

Response:
{
  "success": true,
  "data": {
    "stats": {
      "totalProducts": 5,
      "totalRevenue": 5000,
      "averageRating": 4.5
    },
    "recentProducts": [...]
  }
}
```

### Consumer Dashboard (Requires Consumer Auth)
```
GET /api/dashboard/consumer
Authorization: Bearer <token>

Response:
{
  "success": true,
  "data": {
    "stats": {
      "totalPurchases": 10,
      "totalSpent": 1000
    },
    "recentPurchases": [...]
  }
}
```

### Platform Statistics
```
GET /api/dashboard/stats

Response:
{
  "success": true,
  "data": {
    "stats": {
      "totalFarmers": 50,
      "totalConsumers": 200,
      "totalProducts": 150,
      "totalRevenue": 100000,
      "blockchainBlocks": 75
    }
  }
}
```

### Market Prices
```
GET /api/dashboard/market-prices

Response:
{
  "success": true,
  "data": {
    "prices": {
      "Vegetables": {...},
      "Fruits": {...},
      "Grains": {...}
    }
  }
}
```

## Important Notes

1. **Authentication**: Include `Authorization: Bearer <token>` header for protected routes
2. **Phone Format**: Must be 10-digit Indian number (e.g., 9876543210)
3. **Date Format**: ISO 8601 format (e.g., 2026-04-01T00:00:00Z)
4. **QR Codes**: Returned as Base64-encoded PNG images
5. **Blockchain**: All products are automatically registered on blockchain

## Error Responses

All errors follow this format:
```json
{
  "success": false,
  "error": "Error message",
  "message": "Detailed error description"
}
```

Common HTTP Status Codes:
- 200: Success
- 400: Bad Request (validation error)
- 401: Unauthorized (invalid/missing token)
- 403: Forbidden (insufficient permissions)
- 404: Not Found
- 500: Internal Server Error

## Frontend Integration Tips

1. Store JWT token in localStorage or httpOnly cookie
2. Add token to all authenticated requests
3. Display QR codes using the Base64 data URIs
4. Show blockchain verification status to build trust
5. Handle token expiration (refresh or re-login)
6. Validate phone numbers on frontend before submission
7. Show loading states during API calls
8. Handle errors gracefully with user-friendly messages

## Testing with cURL

```bash
# Register Farmer
curl -X POST http://localhost:5001/api/auth/register/farmer \
  -H "Content-Type: application/json" \
  -d '{"name":"Test Farmer","phone":"9876543210","village":"Test","password":"test123"}'

# Register Product
curl -X POST http://localhost:5001/api/products \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Tomatoes","category":"Vegetables","basePrice":50,"quantity":100,"unit":"kg","harvestDate":"2026-04-01T00:00:00Z","isOrganic":true,"grade":"A"}'

# Verify Product
curl http://localhost:5001/api/products/verify/BATCH_ID
```

## Blockchain Configuration

Current Setup:
- Mode: Ganache (Local Ethereum)
- RPC URL: http://127.0.0.1:7545
- Network ID: 5777
- Chain ID: 1337
- Contract: 0xd9145CCE52D386f254917e481eB44e9943F39138

To switch to demo mode, set `BLOCKCHAIN_MODE=demo` in `.env` file.
