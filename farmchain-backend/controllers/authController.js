const jwt = require('jsonwebtoken');
const bcrypt = require('bcryptjs');
const Farmer = require('../models/Farmer');
const Consumer = require('../models/Consumer');

/**
 * Generate JWT token
 */
const generateToken = (user) => {
  return jwt.sign(
    { 
      id: user._id, 
      role: user.role,
      phone: user.phone 
    },
    process.env.JWT_SECRET || 'fallback_secret_key',
    { expiresIn: '30d' }
  );
};

/**
 * Register new farmer
 */
exports.registerFarmer = async (req, res) => {
  try {
    const { name, phone, password, village, district, state, isOrganic } = req.body;

    // Check if farmer already exists
    let farmer = await Farmer.findOne({ phone });
    if (farmer) {
      return res.status(400).json({ 
        success: false,
        error: 'Farmer with this phone number already registered' 
      });
    }

    // Hash password
    const salt = await bcrypt.genSalt(10);
    const hashedPassword = await bcrypt.hash(password, salt);

    // Create farmer
    farmer = new Farmer({
      name,
      phone,
      password: hashedPassword,
      village,
      district,
      state,
      isOrganic: isOrganic || false,
      role: 'farmer'
    });

    await farmer.save();

    // Generate token
    const token = generateToken(farmer);

    res.status(201).json({
      success: true,
      message: 'Farmer registered successfully',
      token,
      farmer: {
        id: farmer._id,
        name: farmer.name,
        phone: farmer.phone,
        village: farmer.village,
        role: farmer.role
      }
    });

  } catch (error) {
    console.error('Register Farmer Error:', error);
    res.status(500).json({ 
      success: false,
      error: error.message 
    });
  }
};

/**
 * Register new consumer
 */
exports.registerConsumer = async (req, res) => {
  try {
    const { name, phone, password, email, address } = req.body;

    let consumer = await Consumer.findOne({ phone });
    if (consumer) {
      return res.status(400).json({ 
        success: false,
        error: 'Consumer with this phone number already registered' 
      });
    }

    const salt = await bcrypt.genSalt(10);
    const hashedPassword = await bcrypt.hash(password, salt);

    consumer = new Consumer({
      name,
      phone,
      password: hashedPassword,
      email,
      address,
      role: 'consumer'
    });

    await consumer.save();

    const token = generateToken(consumer);

    res.status(201).json({
      success: true,
      message: 'Consumer registered successfully',
      token,
      consumer: {
        id: consumer._id,
        name: consumer.name,
        phone: consumer.phone,
        role: consumer.role
      }
    });

  } catch (error) {
    console.error('Register Consumer Error:', error);
    res.status(500).json({ 
      success: false,
      error: error.message 
    });
  }
};

/**
 * Login (works for both farmer and consumer)
 */
exports.login = async (req, res) => {
  try {
    const { phone, password, role } = req.body;

    let user;
    if (role === 'farmer') {
      user = await Farmer.findOne({ phone }).select('+password');
    } else if (role === 'consumer') {
      user = await Consumer.findOne({ phone }).select('+password');
    } else {
      return res.status(400).json({ 
        success: false,
        error: 'Invalid role. Must be "farmer" or "consumer"' 
      });
    }

    if (!user) {
      return res.status(400).json({ 
        success: false,
        error: 'Invalid credentials' 
      });
    }

    // Check password
    const validPassword = await bcrypt.compare(password, user.password);
    if (!validPassword) {
      return res.status(400).json({ 
        success: false,
        error: 'Invalid credentials' 
      });
    }

    // Generate token
    const token = generateToken(user);

    res.json({
      success: true,
      message: 'Login successful',
      token,
      user: {
        id: user._id,
        name: user.name,
        phone: user.phone,
        role: user.role
      }
    });

  } catch (error) {
    console.error('Login Error:', error);
    res.status(500).json({ 
      success: false,
      error: error.message 
    });
  }
};

/**
 * Get current user profile
 */
exports.getMe = async (req, res) => {
  try {
    let user;
    
    if (req.user.role === 'farmer') {
      user = await Farmer.findById(req.user.id);
    } else if (req.user.role === 'consumer') {
      user = await Consumer.findById(req.user.id);
    }

    if (!user) {
      return res.status(404).json({ 
        success: false,
        error: 'User not found' 
      });
    }

    res.json({
      success: true,
      user
    });

  } catch (error) {
    res.status(500).json({ 
      success: false,
      error: error.message 
    });
  }
};
