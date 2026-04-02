const mongoose = require('mongoose');

const consumerSchema = new mongoose.Schema({
  name: {
    type: String,
    required: true,
    trim: true
  },
  phone: {
    type: String,
    required: true,
    unique: true,
    match: [/^[0-9]{10}$/, 'Please enter a valid 10-digit phone number']
  },
  email: {
    type: String,
    trim: true,
    lowercase: true
  },
  password: {
    type: String,
    required: true,
    minlength: 6,
    select: false
  },
  address: {
    street: String,
    city: String,
    state: String,
    pincode: String
  },
  role: {
    type: String,
    default: 'consumer'
  },
  purchaseHistory: [{
    product: {
      type: mongoose.Schema.Types.ObjectId,
      ref: 'Product'
    },
    batchId: String,
    quantity: Number,
    price: Number,
    purchaseDate: {
      type: Date,
      default: Date.now
    }
  }],
  totalPurchases: {
    type: Number,
    default: 0
  },
  preferOrganic: {
    type: Boolean,
    default: false
  }
}, {
  timestamps: true
});

consumerSchema.index({ phone: 1 });

module.exports = mongoose.model('Consumer', consumerSchema);
