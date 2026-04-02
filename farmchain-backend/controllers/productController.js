const Product = require('../models/Product');
const Farmer = require('../models/Farmer');
const Transaction = require('../models/Transaction');
const blockchainService = require('../services/blockchainService');
const qrService = require('../services/qrService');
const { generateBatchId, generateTransactionId } = require('../utils/helpers');

/**
 * Register new product (Farmer only)
 */
exports.registerProduct = async (req, res) => {
  try {
    const {
      productType,
      productName,
      quantity,
      unit,
      quality,
      price,
      harvestDate,
      isOrganic,
      description,
      location
    } = req.body;

    // Get farmer details
    const farmer = await Farmer.findById(req.user.id);
    if (!farmer) {
      return res.status(404).json({
        success: false,
        error: 'Farmer not found'
      });
    }

    // Generate batch ID
    const batchId = generateBatchId(farmer.name, productType);

    // Register on blockchain
    const blockchainResult = await blockchainService.registerProduct({
      batchId,
      farmerId: farmer._id.toString(),
      farmerName: farmer.name,
      productType,
      quantity,
      price,
      harvestDate: harvestDate || new Date(),
      location: location || {
        village: farmer.village,
        district: farmer.district,
        state: farmer.state
      },
      isOrganic: isOrganic || farmer.isOrganic
    });

    // Generate QR code
    const qrResult = await qrService.generateProductQR(batchId, {
      productName,
      farmerName: farmer.name
    });

    // Create product in database
    const product = new Product({
      batchId,
      farmer: farmer._id,
      productType,
      productName,
      quantity,
      unit: unit || 'kg',
      quality: quality || 'B',
      price,
      harvestDate: harvestDate || new Date(),
      isOrganic: isOrganic || farmer.isOrganic,
      description,
      location: location || {
        village: farmer.village,
        district: farmer.district,
        state: farmer.state
      },
      blockchainTxId: blockchainResult.transactionId,
      blockchainData: {
        blockNumber: blockchainResult.blockNumber,
        timestamp: blockchainResult.timestamp,
        hash: blockchainResult.blockHash
      },
      qrCode: qrResult.qrCode,
      currentOwner: 'farmer',
      priceHistory: [{
        owner: farmer.name,
        ownerType: 'farmer',
        price: price,
        timestamp: new Date()
      }]
    });

    await product.save();

    // Update farmer stats
    farmer.totalSales += 1;
    await farmer.save();

    res.status(201).json({
      success: true,
      message: 'Product registered successfully on blockchain',
      product: {
        batchId: product.batchId,
        productName: product.productName,
        quantity: product.quantity,
        price: product.price,
        qrCode: product.qrCode,
        blockchainTxId: product.blockchainTxId
      },
      blockchain: blockchainResult,
      qrCode: qrResult.qrCode
    });

  } catch (error) {
    console.error('Register Product Error:', error);
    res.status(500).json({
      success: false,
      error: error.message
    });
  }
};

/**
 * Get all products (with filters)
 */
exports.getAllProducts = async (req, res) => {
  try {
    const {
      productType,
      status,
      isOrganic,
      minPrice,
      maxPrice,
      quality,
      limit = 20,
      page = 1
    } = req.query;

    // Build filter
    const filter = {};
    if (productType) filter.productType = productType;
    if (status) filter.status = status;
    if (isOrganic !== undefined) filter.isOrganic = isOrganic === 'true';
    if (quality) filter.quality = quality;
    if (minPrice || maxPrice) {
      filter.price = {};
      if (minPrice) filter.price.$gte = parseFloat(minPrice);
      if (maxPrice) filter.price.$lte = parseFloat(maxPrice);
    }

    const products = await Product.find(filter)
      .populate('farmer', 'name village district state rating')
      .sort({ createdAt: -1 })
      .limit(parseInt(limit))
      .skip((parseInt(page) - 1) * parseInt(limit));

    const total = await Product.countDocuments(filter);

    res.json({
      success: true,
      count: products.length,
      total,
      page: parseInt(page),
      pages: Math.ceil(total / parseInt(limit)),
      products
    });

  } catch (error) {
    res.status(500).json({
      success: false,
      error: error.message
    });
  }
};

/**
 * Get product by batch ID
 */
exports.getProductByBatchId = async (req, res) => {
  try {
    const { batchId } = req.params;

    const product = await Product.findOne({ batchId })
      .populate('farmer', 'name phone village district state rating totalSales isOrganic');

    if (!product) {
      return res.status(404).json({
        success: false,
        error: 'Product not found'
      });
    }

    res.json({
      success: true,
      product
    });

  } catch (error) {
    res.status(500).json({
      success: false,
      error: error.message
    });
  }
};

/**
 * Verify product on blockchain
 */
exports.verifyProduct = async (req, res) => {
  try {
    const { batchId } = req.params;

    // Get product from database
    const product = await Product.findOne({ batchId })
      .populate('farmer', 'name village district state rating isOrganic');

    if (!product) {
      return res.status(404).json({
        success: false,
        verified: false,
        error: 'Product not found in database'
      });
    }

    // Verify on blockchain
    const blockchainVerification = await blockchainService.verifyProduct(batchId);

    // Calculate price breakdown
    const priceBreakdown = {
      farmerPrice: product.priceHistory[0]?.price || product.price,
      currentPrice: product.priceHistory[product.priceHistory.length - 1]?.price || product.price,
      priceHistory: product.priceHistory,
      farmerPercentage: 100 // Default if only farmer
    };

    if (product.priceHistory.length > 1) {
      const farmerPrice = product.priceHistory[0].price;
      const finalPrice = product.priceHistory[product.priceHistory.length - 1].price;
      priceBreakdown.farmerPercentage = Math.round((farmerPrice / finalPrice) * 100);
    }

    res.json({
      success: true,
      verified: true,
      product: {
        batchId: product.batchId,
        productName: product.productName,
        productType: product.productType,
        quantity: product.quantity,
        quality: product.quality,
        harvestDate: product.harvestDate,
        isOrganic: product.isOrganic,
        status: product.status,
        farmer: product.farmer
      },
      blockchain: blockchainVerification,
      priceBreakdown,
      qrCode: product.qrCode,
      transparencyScore: priceBreakdown.farmerPercentage >= 40 ? 'High' : 'Medium'
    });

  } catch (error) {
    res.status(500).json({
      success: false,
      error: error.message
    });
  }
};

/**
 * Get farmer's products
 */
exports.getMyProducts = async (req, res) => {
  try {
    const products = await Product.find({ farmer: req.user.id })
      .sort({ createdAt: -1 });

    res.json({
      success: true,
      count: products.length,
      products
    });

  } catch (error) {
    res.status(500).json({
      success: false,
      error: error.message
    });
  }
};

/**
 * Update product status
 */
exports.updateProductStatus = async (req, res) => {
  try {
    const { batchId } = req.params;
    const { status } = req.body;

    const product = await Product.findOne({ batchId, farmer: req.user.id });

    if (!product) {
      return res.status(404).json({
        success: false,
        error: 'Product not found or unauthorized'
      });
    }

    product.status = status;
    await product.save();

    res.json({
      success: true,
      message: 'Product status updated',
      product
    });

  } catch (error) {
    res.status(500).json({
      success: false,
      error: error.message
    });
  }
};

/**
 * Add product review (Consumer only)
 */
exports.addReview = async (req, res) => {
  try {
    const { batchId } = req.params;
    const { rating, comment } = req.body;

    const product = await Product.findOne({ batchId });

    if (!product) {
      return res.status(404).json({
        success: false,
        error: 'Product not found'
      });
    }

    // Add review
    product.reviews.push({
      consumer: req.user.id,
      rating,
      comment,
      createdAt: new Date()
    });

    await product.save();

    // Update farmer rating
    const farmer = await Farmer.findById(product.farmer);
    const allProducts = await Product.find({ farmer: farmer._id });
    
    let totalRating = 0;
    let totalReviews = 0;
    
    allProducts.forEach(p => {
      p.reviews.forEach(r => {
        totalRating += r.rating;
        totalReviews += 1;
      });
    });

    if (totalReviews > 0) {
      farmer.rating = totalRating / totalReviews;
      farmer.totalReviews = totalReviews;
      await farmer.save();
    }

    res.json({
      success: true,
      message: 'Review added successfully',
      product
    });

  } catch (error) {
    res.status(500).json({
      success: false,
      error: error.message
    });
  }
};
