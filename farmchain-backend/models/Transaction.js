const mongoose = require('mongoose');

const transactionSchema = new mongoose.Schema({
  transactionId: {
    type: String,
    required: true,
    unique: true
  },
  product: {
    type: mongoose.Schema.Types.ObjectId,
    ref: 'Product',
    required: true
  },
  batchId: {
    type: String,
    required: true
  },
  from: {
    userId: mongoose.Schema.Types.ObjectId,
    userType: {
      type: String,
      enum: ['farmer', 'middleman', 'shop', 'consumer']
    },
    name: String
  },
  to: {
    userId: mongoose.Schema.Types.ObjectId,
    userType: {
      type: String,
      enum: ['farmer', 'middleman', 'shop', 'consumer']
    },
    name: String
  },
  quantity: {
    type: Number,
    required: true
  },
  price: {
    type: Number,
    required: true
  },
  totalAmount: {
    type: Number,
    required: true
  },
  transactionType: {
    type: String,
    enum: ['sale', 'transfer', 'purchase'],
    required: true
  },
  blockchainTxId: String,
  blockchainHash: String,
  status: {
    type: String,
    enum: ['pending', 'completed', 'failed'],
    default: 'pending'
  },
  paymentMethod: {
    type: String,
    enum: ['cash', 'upi', 'bank_transfer', 'escrow'],
    default: 'cash'
  },
  metadata: {
    location: String,
    transportCost: Number,
    notes: String
  }
}, {
  timestamps: true
});

transactionSchema.index({ transactionId: 1 });
transactionSchema.index({ batchId: 1 });
transactionSchema.index({ createdAt: -1 });

module.exports = mongoose.model('Transaction', transactionSchema);
