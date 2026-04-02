# FarmChain Backend 🌾

Backend API for the FarmChain agricultural supply chain blockchain platform.

## 🚀 Quick Start (Windows)

### Prerequisites
- Node.js v18+ installed
- MongoDB (Atlas account or local installation)
- Code editor (VS Code recommended)

### Installation

1. **Install dependencies:**
```powershell
npm install express mongoose dotenv cors jsonwebtoken bcryptjs multer cloudinary twilio qrcode web3 joi axios moment
npm install --save-dev nodemon
```

2. **Configure environment variables:**
   - Edit `.env` file with your actual credentials
   - Get MongoDB URI from: https://mongodb.com/atlas
   - Get Twilio credentials from: https://twilio.com
   - Get Cloudinary credentials from: https://cloudinary.com

3. **Run development server:**
```powershell
npm run dev
```

Server will start at: http://localhost:5000

## 📁 Project Structure

```
farmchain-backend/
├── config/          # Configuration files (database, blockchain)
├── models/          # Database schemas (Farmer, Product, etc.)
├── controllers/     # Business logic
├── routes/          # API endpoints
├── services/        # External services (Twilio, blockchain, etc.)
├── middleware/      # Authentication, validation, etc.
├── utils/           # Helper functions
├── contracts/       # Smart contracts (Solidity)
├── server.js        # Entry point
└── .env             # Environment variables
```

## 🔗 API Endpoints (To be implemented)

### Authentication
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login
- `GET /api/auth/me` - Get current user

### Products
- `POST /api/products` - Register product (farmer)
- `GET /api/products` - List products
- `GET /api/products/:batchId` - Get product details
- `GET /api/verify/:batchId` - Verify product (blockchain)

### Farmer Dashboard
- `GET /api/farmer/dashboard` - Dashboard stats
- `GET /api/farmer/earnings` - Earnings history
- `GET /api/farmer/products` - Farmer's products

### Voice/SMS (Twilio)
- `POST /api/voice/ivr/farmer` - Farmer IVR
- `POST /api/sms/webhook` - SMS verification

## 🛠️ Technologies

- **Runtime:** Node.js
- **Framework:** Express.js
- **Database:** MongoDB
- **Blockchain:** Ganache (Ethereum local testnet)
- **Voice/SMS:** Twilio
- **File Storage:** Cloudinary
- **Authentication:** JWT

## 📝 Development

```powershell
# Start development server with auto-reload
npm run dev

# Start production server
npm start
```

## 🔧 Next Steps

1. Install dependencies (run npm install command above)
2. Set up MongoDB Atlas free cluster
3. Configure .env file with real credentials
4. Implement database models (Farmer, Product, etc.)
5. Create API routes and controllers
6. Integrate blockchain (Ganache + smart contracts)
7. Add Twilio voice/SMS features

## 📚 Resources

- MongoDB Atlas: https://mongodb.com/atlas
- Twilio Free Trial: https://twilio.com/try-twilio
- Cloudinary Free Tier: https://cloudinary.com/users/register/free
- Ganache: https://trufflesuite.com/ganache

---
Built for BGS Hackathon 2026 🚀
