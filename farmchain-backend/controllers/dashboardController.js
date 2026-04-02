const Product = require('../models/Product');
const Farmer = require('../models/Farmer');
const Transaction = require('../models/Transaction');
const blockchainService = require('../services/blockchainService');

/**
 * Get farmer dashboard statistics
 */
exports.getFarmerDashboard = async (req, res) => {
  try {
    const farmerId = req.user.id;

    // Get farmer
    const farmer = await Farmer.findById(farmerId);
    
    // Get all products
    const products = await Product.find({ farmer: farmerId });

    // Calculate stats
    const totalProducts = products.length;
    const availableProducts = products.filter(p => p.status === 'available').length;
    const soldProducts = products.filter(p => p.status === 'sold').length;

    const totalEarnings = products.reduce((sum, p) => {
      return sum + (p.price * p.quantity);
    }, 0);

    const monthlyEarnings = products
      .filter(p => {
        const productDate = new Date(p.createdAt);
        const now = new Date();
        return productDate.getMonth() === now.getMonth() &&
               productDate.getFullYear() === now.getFullYear();
      })
      .reduce((sum, p) => sum + (p.price * p.quantity), 0);

    // Recent products
    const recentProducts = products
      .sort((a, b) => b.createdAt - a.createdAt)
      .slice(0, 5);

    res.json({
      success: true,
      dashboard: {
        farmer: {
          name: farmer.name,
          village: farmer.village,
          rating: farmer.rating,
          totalReviews: farmer.totalReviews,
          isOrganic: farmer.isOrganic
        },
        stats: {
          totalProducts,
          availableProducts,
          soldProducts,
          totalEarnings: Math.round(totalEarnings),
          monthlyEarnings: Math.round(monthlyEarnings),
          averagePrice: totalProducts > 0 ? Math.round(totalEarnings / totalProducts) : 0
        },
        recentProducts: recentProducts.map(p => ({
          batchId: p.batchId,
          productName: p.productName,
          quantity: p.quantity,
          price: p.price,
          status: p.status,
          createdAt: p.createdAt
        }))
      }
    });

  } catch (error) {
    res.status(500).json({
      success: false,
      error: error.message
    });
  }
};

/**
 * Get farmer earnings breakdown
 */
exports.getFarmerEarnings = async (req, res) => {
  try {
    const farmerId = req.user.id;
    const { period = '30' } = req.query; // days

    const products = await Product.find({
      farmer: farmerId,
      createdAt: {
        $gte: new Date(Date.now() - parseInt(period) * 24 * 60 * 60 * 1000)
      }
    }).sort({ createdAt: 1 });

    // Group by day
    const earningsByDay = {};
    
    products.forEach(product => {
      const date = new Date(product.createdAt).toISOString().split('T')[0];
      if (!earningsByDay[date]) {
        earningsByDay[date] = {
          date,
          earnings: 0,
          products: 0
        };
      }
      earningsByDay[date].earnings += product.price * product.quantity;
      earningsByDay[date].products += 1;
    });

    const earningsArray = Object.values(earningsByDay);

    res.json({
      success: true,
      period: `${period} days`,
      totalEarnings: earningsArray.reduce((sum, day) => sum + day.earnings, 0),
      earningsByDay: earningsArray
    });

  } catch (error) {
    res.status(500).json({
      success: false,
      error: error.message
    });
  }
};

/**
 * Get market prices (AI predictions - mock for now)
 */
exports.getMarketPrices = async (req, res) => {
  try {
    // Mock market prices - In production, this would call an ML API
    const marketPrices = {
      tomato: {
        current: 25,
        trend: 'up',
        change: 8,
        prediction: {
          nextWeek: 28,
          recommendation: 'Good time to sell'
        }
      },
      rice: {
        current: 45,
        trend: 'down',
        change: -3,
        prediction: {
          nextWeek: 52,
          recommendation: 'Wait 5 days - festival demand expected'
        }
      },
      onion: {
        current: 18,
        trend: 'stable',
        change: 0,
        prediction: {
          nextWeek: 18,
          recommendation: 'Stable prices - sell anytime'
        }
      },
      wheat: {
        current: 32,
        trend: 'up',
        change: 5,
        prediction: {
          nextWeek: 35,
          recommendation: 'Rising demand - good time to sell'
        }
      }
    };

    res.json({
      success: true,
      marketPrices,
      lastUpdated: new Date(),
      disclaimer: 'Prices are indicative and may vary by region'
    });

  } catch (error) {
    res.status(500).json({
      success: false,
      error: error.message
    });
  }
};

/**
 * Get platform statistics (Public)
 */
exports.getPlatformStats = async (req, res) => {
  try {
    const totalFarmers = await Farmer.countDocuments();
    const totalProducts = await Product.countDocuments();
    const totalTransactions = await Transaction.countDocuments();

    const products = await Product.find();
    const totalEarnings = products.reduce((sum, p) => sum + (p.price * p.quantity), 0);

    // Top farmers
    const topFarmers = await Farmer.find()
      .sort({ rating: -1, totalSales: -1 })
      .limit(10)
      .select('name village rating totalSales');

    // Blockchain stats
    const blockchainStats = blockchainService.getStats();

    res.json({
      success: true,
      stats: {
        totalFarmers,
        totalProducts,
        totalTransactions,
        totalEarnings: Math.round(totalEarnings),
        averageFarmerIncome: totalFarmers > 0 ? Math.round(totalEarnings / totalFarmers) : 0,
        blockchain: {
          totalBlocks: blockchainStats.totalBlocks,
          totalBlockchainTransactions: blockchainStats.totalTransactions,
          chainValid: blockchainStats.chainValid
        }
      },
      topFarmers,
      lastUpdated: new Date()
    });

  } catch (error) {
    res.status(500).json({
      success: false,
      error: error.message
    });
  }
};

/**
 * Get product analytics
 */
exports.getProductAnalytics = async (req, res) => {
  try {
    const { batchId } = req.params;

    const product = await Product.findOne({ batchId })
      .populate('farmer', 'name village');

    if (!product) {
      return res.status(404).json({
        success: false,
        error: 'Product not found'
      });
    }

    // Get blockchain history
    const blockchainHistory = await blockchainService.getProductHistory(batchId);

    // Calculate analytics
    const analytics = {
      totalViews: Math.floor(Math.random() * 50) + 10, // Mock data
      qrScans: Math.floor(Math.random() * 30) + 5,
      priceChanges: product.priceHistory.length,
      averageRating: product.reviews.length > 0
        ? product.reviews.reduce((sum, r) => sum + r.rating, 0) / product.reviews.length
        : 0,
      totalReviews: product.reviews.length,
      daysListed: Math.floor((Date.now() - product.createdAt) / (1000 * 60 * 60 * 24))
    };

    res.json({
      success: true,
      analytics,
      product: {
        batchId: product.batchId,
        productName: product.productName,
        status: product.status
      },
      blockchainHistory
    });

  } catch (error) {
    res.status(500).json({
      success: false,
      error: error.message
    });
  }
};
