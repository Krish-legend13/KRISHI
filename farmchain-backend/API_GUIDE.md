# FarmChain API - Quick Start Guide

## 🚀 Setup

1. **Install dependencies** (if not done):
```bash
npm install
```

2. **Configure .env file**:
   - For quick start: Use default settings (MongoDB will connect to localhost or mock mode)
   - For production: Add MongoDB Atlas URI, Twilio credentials, etc.

3. **Seed demo data**:
```bash
node utils/seedData.js
```

4. **Start server**:
```bash
npm run dev
```

Server runs at: **http://localhost:5000**

---

## 📚 API Documentation

Base URL: `http://localhost:5000/api`

### Authentication

#### Register Farmer
```http
POST /auth/register/farmer
Content-Type: application/json

{
  "name": "Test Farmer",
  "phone": "9999999999",
  "password": "password123",
  "village": "Test Village",
  "district": "Test District",
  "state": "Maharashtra",
  "isOrganic": true
}
```

#### Login
```http
POST /auth/login
Content-Type: application/json

{
  "phone": "9876543210",
  "password": "password123",
  "role": "farmer"
}
```

Response includes `token` - use in all protected requests:
```
Authorization: Bearer <token>
```

---

### Products

#### Register Product (Farmer only)
```http
POST /products
Authorization: Bearer <farmer_token>
Content-Type: application/json

{
  "productType": "tomato",
  "productName": "Organic Tomatoes",
  "quantity": 100,
  "unit": "kg",
  "quality": "A",
  "price": 25,
  "isOrganic": true,
  "description": "Fresh organic tomatoes"
}
```

Response includes:
- `batchId` - Unique batch identifier
- `qrCode` - Base64 QR code image
- `blockchainTxId` - Blockchain transaction ID

#### Get All Products
```http
GET /products
GET /products?productType=tomato&isOrganic=true&minPrice=20
```

#### Verify Product (Blockchain)
```http
GET /products/verify/RAM-TOM-010426-A3F
```

Returns:
- Product details
- Farmer information
- Blockchain verification
- Price breakdown
- Transparency score

---

### Dashboard

#### Farmer Dashboard
```http
GET /dashboard/farmer
Authorization: Bearer <farmer_token>
```

Returns:
- Total products, earnings
- Monthly stats
- Recent products
- Rating & reviews

#### Market Prices
```http
GET /dashboard/market-prices
```

Returns AI-powered price predictions for different crops.

#### Platform Stats (Public)
```http
GET /dashboard/stats
```

Returns:
- Total farmers, products, transactions
- Top-rated farmers
- Blockchain statistics

---

### SMS/Voice

#### Send Verification SMS
```http
POST /twilio/sms/verify/RAM-TOM-010426-A3F
Content-Type: application/json

{
  "phone": "9123456789"
}
```

---

## 🧪 Testing Flow

### 1. Register & Login as Farmer
```bash
# Register
curl -X POST http://localhost:5000/api/auth/register/farmer \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Farmer",
    "phone": "9999999999",
    "password": "password123",
    "village": "TestVillage",
    "district": "TestDistrict",
    "state": "Maharashtra"
  }'

# Login (save the token!)
curl -X POST http://localhost:5000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "9999999999",
    "password": "password123",
    "role": "farmer"
  }'
```

### 2. Register Product
```bash
curl -X POST http://localhost:5000/api/products \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{
    "productType": "tomato",
    "productName": "Fresh Tomatoes",
    "quantity": 50,
    "price": 30,
    "quality": "A"
  }'
```

### 3. Verify Product (Copy batchId from response above)
```bash
curl http://localhost:5000/api/products/verify/BATCH_ID_HERE
```

### 4. Check Dashboard
```bash
curl http://localhost:5000/api/dashboard/farmer \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

---

## 📱 Demo Accounts (After running seedData.js)

### Farmers
- **Phone:** 9876543210 | **Password:** password123 | **Name:** Ram Kumar (Nashik)
- **Phone:** 9876543211 | **Password:** password123 | **Name:** Sita Devi (Pune)
- **Phone:** 9876543212 | **Password:** password123 | **Name:** Mohan Lal (Indore)

### Consumers
- **Phone:** 9123456780 | **Password:** password123 | **Name:** Priya Sharma
- **Phone:** 9123456781 | **Password:** password123 | **Name:** Raj Patel

---

## 🎯 Key Features Implemented

✅ **Authentication** - JWT-based auth for farmers & consumers
✅ **Product Registration** - Automatic batch ID & QR code generation
✅ **Blockchain** - In-memory blockchain with full transaction history
✅ **Verification** - Verify products via batch ID (blockchain-backed)
✅ **Price Transparency** - Shows farmer share % of final price
✅ **Dashboard** - Earnings, stats, market prices
✅ **SMS Integration** - Twilio SMS (works in mock mode without credentials)
✅ **QR Codes** - Auto-generated for each product
✅ **Reviews & Ratings** - Consumer reviews update farmer rating
✅ **Multi-language Support** - Voice IVR in Hindi

---

## 🔧 Troubleshooting

### MongoDB Connection Error
- **Option 1 (Easy):** App works without MongoDB (in-memory mode) - some features limited
- **Option 2:** Install MongoDB locally OR
- **Option 3:** Use MongoDB Atlas (free tier at mongodb.com/atlas)

### Twilio SMS Not Working
- **Expected!** App runs in mock mode without Twilio credentials
- Check console - you'll see "MOCK SMS" logs
- To enable real SMS: Add Twilio credentials to .env

---

## 🎬 Demo Script for Judges

1. **Show API Docs**: Open `http://localhost:5000/api/docs`

2. **Register Farmer**: Use Postman/Thunder Client to register

3. **Add Product**: Show blockchain transaction ID in response

4. **Verify Product**: Show price breakdown & blockchain verification

5. **Show Dashboard**: Farmer earnings, stats, market prices

6. **Show Platform Stats**: Total farmers, products, blockchain status

7. **Explain**: 
   - "Every product gets unique batch ID"
   - "Automatically registered on blockchain"
   - "QR code generated for shop display"
   - "Price transparency shows farmer share"
   - "SMS verification works via Twilio"

---

## 📖 Next Steps for Production

1. Replace in-memory blockchain with **Ganache/Hyperledger**
2. Add **MongoDB Atlas** for persistent storage
3. Enable **Twilio** with real credentials
4. Add **Cloudinary** for image uploads
5. Implement **AI quality verification** (TensorFlow.js)
6. Add **payment gateway** integration
7. Deploy to **Heroku/Render/AWS**

---

Built with ❤️ for BGS Hackathon 2026
