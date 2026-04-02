const express = require('express');
const cors = require('cors');
const dotenv = require('dotenv');
const connectDB = require('./config/database');

// Load environment variables
dotenv.config();

const app = express();

// Connect to MongoDB
connectDB();

// Middleware
app.use(cors());
app.use(express.json());
app.use(express.urlencoded({ extended: true }));

// Basic route
app.get('/', (req, res) => {
  res.json({ 
    message: 'KRISHI API Server',
    status: 'Running',
    version: '1.0.0',
    endpoints: {
      auth: '/api/auth',
      products: '/api/products',
      dashboard: '/api/dashboard',
      twilio: '/api/twilio',
      docs: '/api/docs'
    }
  });
});

// Health check endpoint
app.get('/api/health', (req, res) => {
  res.json({ 
    status: 'OK', 
    timestamp: new Date().toISOString(),
    database: 'Connected',
    blockchain: 'Active'
  });
});

// API Routes
app.use('/api/auth', require('./routes/authRoutes'));
app.use('/api/products', require('./routes/productRoutes'));
app.use('/api/dashboard', require('./routes/dashboardRoutes'));
app.use('/api/twilio', require('./routes/twilioRoutes'));

// API Documentation (simple)
app.get('/api/docs', (req, res) => {
  res.json({
    title: 'FarmChain API Documentation',
    version: '1.0.0',
    baseUrl: `http://localhost:${process.env.PORT || 5000}/api`,
    endpoints: {
      authentication: {
        'POST /auth/register/farmer': 'Register new farmer',
        'POST /auth/register/consumer': 'Register new consumer',
        'POST /auth/login': 'Login (farmer or consumer)',
        'GET /auth/me': 'Get current user (requires auth)'
      },
      products: {
        'GET /products': 'Get all products (with filters)',
        'GET /products/:batchId': 'Get product by batch ID',
        'GET /products/verify/:batchId': 'Verify product on blockchain',
        'POST /products': 'Register new product (farmer only)',
        'GET /products/farmer/my-products': 'Get farmer\'s products',
        'POST /products/:batchId/review': 'Add review (consumer only)'
      },
      dashboard: {
        'GET /dashboard/farmer': 'Farmer dashboard stats',
        'GET /dashboard/farmer/earnings': 'Farmer earnings breakdown',
        'GET /dashboard/market-prices': 'Current market prices',
        'GET /dashboard/stats': 'Platform statistics (public)'
      },
      twilio: {
        'POST /twilio/sms/verify/:batchId': 'Send verification SMS',
        'POST /twilio/sms/webhook': 'SMS webhook (Twilio)',
        'POST /twilio/voice/farmer': 'Voice IVR for farmers'
      }
    },
    notes: {
      auth: 'Most endpoints require JWT token in Authorization header: Bearer <token>',
      blockchain: 'All products are automatically registered on blockchain',
      qr: 'QR codes are generated automatically for each product'
    }
  });
});

// Error handling middleware
app.use((err, req, res, next) => {
  console.error(err.stack);
  res.status(500).json({ 
    success: false,
    error: 'Something went wrong!',
    message: process.env.NODE_ENV === 'development' ? err.message : undefined
  });
});

// 404 handler
app.use((req, res) => {
  res.status(404).json({ 
    success: false,
    error: 'Route not found',
    availableRoutes: ['/api/auth', '/api/products', '/api/dashboard', '/api/twilio']
  });
});

const PORT = process.env.PORT || 5000;

app.listen(PORT, () => {
  console.log('');
  console.log('========================================');
  console.log('🚀 FarmChain Backend Server Started!');
  console.log('========================================');
  console.log(`📍 Server: http://localhost:${PORT}`);
  console.log(`📚 API Docs: http://localhost:${PORT}/api/docs`);
  console.log(`🌾 Environment: ${process.env.NODE_ENV || 'development'}`);
  console.log(`🔗 Blockchain: Active (Demo Mode)`);
  console.log('========================================');
  console.log('');
});
