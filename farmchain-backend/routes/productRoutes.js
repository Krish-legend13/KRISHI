const express = require('express');
const router = express.Router();
const {
  registerProduct,
  getAllProducts,
  getProductByBatchId,
  verifyProduct,
  getMyProducts,
  updateProductStatus,
  addReview
} = require('../controllers/productController');
const { authMiddleware, requireRole } = require('../middleware/auth');

// Public routes
router.get('/', getAllProducts);
router.get('/:batchId', getProductByBatchId);
router.get('/verify/:batchId', verifyProduct);

// Farmer routes (protected)
router.post('/', authMiddleware, requireRole('farmer'), registerProduct);
router.get('/farmer/my-products', authMiddleware, requireRole('farmer'), getMyProducts);
router.put('/:batchId/status', authMiddleware, requireRole('farmer'), updateProductStatus);

// Consumer routes (protected)
router.post('/:batchId/review', authMiddleware, requireRole('consumer'), addReview);

module.exports = router;
