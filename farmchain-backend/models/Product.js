const mongoose = require('mongoose');

const productSchema = new mongoose.Schema({
  batchId: {
    type: String,
    required: true,
    unique: true,
    index: true
  },
  farmer: {
    type: mongoose.Schema.Types.ObjectId,
    ref: 'Farmer',
    required: true
  },
  productType: {
    type: String,
    required: true,
    enum: ['tomato', 'rice', 'onion', 'wheat', 'potato', 'carrot', 'spinach', 'other']
  },
  productName: {
    type: String,
    required: true
  },
  quantity: {
    type: Number,
    required: true,
    min: 0
  },
  unit: {
    type: String,
    enum: ['kg', 'quintal', 'ton', 'piece'],
    default: 'kg'
  },
  quality: {
    type: String,
    enum: ['A', 'B', 'C'],
    default: 'B'
  },
  price: {
    type: Number,
    required: true,
    min: 0
  },
  harvestDate: {
    type: Date,
    default: Date.now
  },
  expiryDate: Date,
  isOrganic: {
    type: Boolean,
    default: false
  },
  organicCertifiedBy: [String],
  description: String,
  images: [String],
  status: {
    type: String,
    enum: ['available', 'partially_sold', 'sold', 'expired'],
    default: 'available'
  },
  location: {
    village: String,
    district: String,
    state: String,
    gps: {
      lat: Number,
      lng: Number
    }
  },
  blockchainTxId: {
    type: String,
    unique: true,
    sparse: true
  },
  blockchainData: {
    blockNumber: Number,
    timestamp: Date,
    hash: String
  },
  qrCode: String,
  currentOwner: {
    type: String,
    default: 'farmer'
  },
  priceHistory: [{
    owner: String,
    ownerType: {
      type: String,
      enum: ['farmer', 'middleman', 'shop', 'consumer']
    },
    price: Number,
    timestamp: {
      type: Date,
      default: Date.now
    }
  }],
  reviews: [{
    consumer: {
      type: mongoose.Schema.Types.ObjectId,
      ref: 'Consumer'
    },
    rating: {
      type: Number,
      min: 1,
      max: 5
    },
    comment: String,
    createdAt: {
      type: Date,
      default: Date.now
    }
  }],
  aiQualityScore: {
    type: Number,
    min: 0,
    max: 100
  }
}, {
  timestamps: true
});

// Indexes
productSchema.index({ batchId: 1 });
productSchema.index({ farmer: 1 });
productSchema.index({ status: 1 });
productSchema.index({ productType: 1 });
productSchema.index({ createdAt: -1 });

module.exports = mongoose.model('Product', productSchema);
