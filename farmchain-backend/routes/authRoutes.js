const express = require('express');
const router = express.Router();
const {
  registerFarmer,
  registerConsumer,
  login,
  getMe
} = require('../controllers/authController');
const { authMiddleware } = require('../middleware/auth');

// Public routes
router.post('/register/farmer', registerFarmer);
router.post('/register/consumer', registerConsumer);
router.post('/login', login);

// Protected routes
router.get('/me', authMiddleware, getMe);

module.exports = router;
