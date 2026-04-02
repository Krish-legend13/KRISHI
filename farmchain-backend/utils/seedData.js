/**
 * Seed database with test data for demo
 * Run: node utils/seedData.js
 */

const mongoose = require('mongoose');
const dotenv = require('dotenv');
const bcrypt = require('bcryptjs');
const Farmer = require('../models/Farmer');
const Product = require('../models/Product');
const Consumer = require('../models/Consumer');

dotenv.config();

const farmers = [
  {
    name: 'Ram Kumar',
    phone: '9876543210',
    password: 'password123',
    village: 'Shirdi',
    district: 'Nashik',
    state: 'Maharashtra',
    isOrganic: true,
    role: 'farmer'
  },
  {
    name: 'Sita Devi',
    phone: '9876543211',
    password: 'password123',
    village: 'Baramati',
    district: 'Pune',
    state: 'Maharashtra',
    isOrganic: false,
    role: 'farmer'
  },
  {
    name: 'Mohan Lal',
    phone: '9876543212',
    password: 'password123',
    village: 'Mhow',
    district: 'Indore',
    state: 'Madhya Pradesh',
    isOrganic: true,
    role: 'farmer'
  }
];

const consumers = [
  {
    name: 'Priya Sharma',
    phone: '9123456780',
    password: 'password123',
    email: 'priya@example.com',
    role: 'consumer',
    address: {
      city: 'Mumbai',
      state: 'Maharashtra'
    }
  },
  {
    name: 'Raj Patel',
    phone: '9123456781',
    password: 'password123',
    email: 'raj@example.com',
    role: 'consumer',
    address: {
      city: 'Pune',
      state: 'Maharashtra'
    }
  }
];

const seedData = async () => {
  try {
    // Connect to MongoDB
    await mongoose.connect(process.env.MONGODB_URI || 'mongodb://localhost:27017/farmchain');
    console.log('✅ Connected to MongoDB');

    // Clear existing data
    await Farmer.deleteMany();
    await Consumer.deleteMany();
    await Product.deleteMany();
    console.log('🗑️  Cleared existing data');

    // Hash passwords and create farmers
    const hashedFarmers = await Promise.all(
      farmers.map(async (farmer) => {
        const salt = await bcrypt.genSalt(10);
        farmer.password = await bcrypt.hash(farmer.password, salt);
        return farmer;
      })
    );

    const createdFarmers = await Farmer.insertMany(hashedFarmers);
    console.log(`✅ Created ${createdFarmers.length} farmers`);

    // Hash passwords and create consumers
    const hashedConsumers = await Promise.all(
      consumers.map(async (consumer) => {
        const salt = await bcrypt.genSalt(10);
        consumer.password = await bcrypt.hash(consumer.password, salt);
        return consumer;
      })
    );

    const createdConsumers = await Consumer.insertMany(hashedConsumers);
    console.log(`✅ Created ${createdConsumers.length} consumers`);

    console.log('');
    console.log('========================================');
    console.log('✨ DEMO ACCOUNTS CREATED');
    console.log('========================================');
    console.log('');
    console.log('FARMERS:');
    farmers.forEach(f => {
      console.log(`  📱 Phone: ${f.phone} | Password: password123`);
      console.log(`     Name: ${f.name}, ${f.village}`);
    });
    console.log('');
    console.log('CONSUMERS:');
    consumers.forEach(c => {
      console.log(`  📱 Phone: ${c.phone} | Password: password123`);
      console.log(`     Name: ${c.name}, ${c.address.city}`);
    });
    console.log('');
    console.log('========================================');
    console.log('💡 Use these accounts to test the API!');
    console.log('========================================');
    console.log('');

    process.exit(0);
  } catch (error) {
    console.error('❌ Error seeding data:', error);
    process.exit(1);
  }
};

seedData();
