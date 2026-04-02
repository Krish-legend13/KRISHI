const mongoose = require('mongoose');

const farmerSchema = new mongoose.Schema({
  name: {
    type: String,
    required: [true, 'Name is required'],
    trim: true
  },
  phone: {
    type: String,
    required: [true, 'Phone number is required'],
    unique: true,
    match: [/^[0-9]{10}$/, 'Please enter a valid 10-digit phone number']
  },
  email: {
    type: String,
    trim: true,
    lowercase: true,
    match: [/^\S+@\S+\.\S+$/, 'Please enter a valid email']
  },
  password: {
    type: String,
    required: [true, 'Password is required'],
    minlength: 6,
    select: false // Don't return password by default
  },
  village: {
    type: String,
    required: true
  },
  district: String,
  state: String,
  location: {
    lat: Number,
    lng: Number
  },
  isOrganic: {
    type: Boolean,
    default: false
  },
  certifications: [String],
  rating: {
    type: Number,
    default: 0,
    min: 0,
    max: 5
  },
  totalReviews: {
    type: Number,
    default: 0
  },
  totalSales: {
    type: Number,
    default: 0
  },
  totalEarnings: {
    type: Number,
    default: 0
  },
  bankAccount: {
    accountNumber: String,
    ifsc: String,
    accountHolder: String
  },
  role: {
    type: String,
    default: 'farmer'
  },
  isVerified: {
    type: Boolean,
    default: false
  },
  profileImage: String
}, {
  timestamps: true
});

// Index for faster queries
farmerSchema.index({ phone: 1 });
farmerSchema.index({ rating: -1 });

module.exports = mongoose.model('Farmer', farmerSchema);
