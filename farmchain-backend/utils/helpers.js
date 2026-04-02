/**
 * Utility: Generate unique batch IDs
 */

function generateBatchId(farmerName, productType) {
  // Format: FARMER-PRODUCT-DDMMYY-RAND
  // Example: RAM-TOM-010426-A3F
  
  const farmerCode = farmerName
    .substring(0, 3)
    .toUpperCase()
    .replace(/[^A-Z]/g, '');
  
  const productCode = productType
    .substring(0, 3)
    .toUpperCase()
    .replace(/[^A-Z]/g, '');
  
  const date = new Date();
  const dateCode = date.getDate().toString().padStart(2, '0') +
                   (date.getMonth() + 1).toString().padStart(2, '0') +
                   date.getFullYear().toString().substring(2);
  
  const random = Math.random().toString(36).substring(2, 5).toUpperCase();
  
  return `${farmerCode}-${productCode}-${dateCode}-${random}`;
}

/**
 * Generate transaction ID
 */
function generateTransactionId() {
  const timestamp = Date.now();
  const random = Math.random().toString(36).substring(2, 8).toUpperCase();
  return `TX-${timestamp}-${random}`;
}

/**
 * Calculate price breakdown
 */
function calculatePriceBreakdown(farmerPrice, sellingPrice) {
  const difference = sellingPrice - farmerPrice;
  const farmerPercentage = (farmerPrice / sellingPrice) * 100;
  
  return {
    farmerPrice: farmerPrice,
    sellingPrice: sellingPrice,
    difference: difference,
    farmerPercentage: Math.round(farmerPercentage),
    isFair: farmerPercentage >= 40, // Fair if farmer gets 40%+
    fairnessScore: Math.min(Math.round((farmerPercentage / 50) * 10), 10)
  };
}

/**
 * Calculate fairness index
 */
function calculateFairnessIndex(priceHistory) {
  if (!priceHistory || priceHistory.length === 0) return 0;
  
  const farmerPrice = priceHistory[0].price;
  const finalPrice = priceHistory[priceHistory.length - 1].price;
  
  const farmerShare = (farmerPrice / finalPrice) * 100;
  
  // Score: 10 if farmer gets 50%+, scales down from there
  if (farmerShare >= 50) return 10;
  if (farmerShare >= 40) return 8;
  if (farmerShare >= 30) return 6;
  if (farmerShare >= 20) return 4;
  return 2;
}

module.exports = {
  generateBatchId,
  generateTransactionId,
  calculatePriceBreakdown,
  calculateFairnessIndex
};
