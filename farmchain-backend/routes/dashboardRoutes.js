const express = require('express');
const router = express.Router();
const {
  getFarmerDashboard,
  getFarmerEarnings,
  getMarketPrices,
  getPlatformStats,
  getProductAnalytics
} = require('../controllers/dashboardController');
const { authMiddleware, requireRole } = require('../middleware/auth');

// Farmer dashboard (protected)
router.get('/farmer', authMiddleware, requireRole('farmer'), getFarmerDashboard);
router.get('/farmer/earnings', authMiddleware, requireRole('farmer'), getFarmerEarnings);

// Market data (public)
router.get('/market-prices', getMarketPrices);

// Platform stats (public)
router.get('/stats', getPlatformStats);

// Product analytics (protected)
router.get('/analytics/:batchId', authMiddleware, getProductAnalytics);

module.exports = router;
