/**
 * Quick API Test Script
 * 
 * This tests all major endpoints to verify the MVP is working
 * Run: node utils/testAPI.js
 */

const axios = require('axios');

const BASE_URL = 'http://localhost:5000/api';
let farmerToken = '';
let consumerToken = '';
let testBatchId = '';

// Test user data
const testFarmer = {
  name: 'Test Farmer',
  phone: '9111111111',
  password: 'test123',
  village: 'TestVillage',
  district: 'TestDistrict',
  state: 'TestState'
};

const testProduct = {
  productType: 'tomato',
  productName: 'Test Tomatoes',
  quantity: 50,
  price: 30,
  quality: 'A',
  isOrganic: true
};

async function test() {
  console.log('');
  console.log('========================================');
  console.log('🧪 Testing FarmChain API');
  console.log('========================================');
  console.log('');

  try {
    // Test 1: Health Check
    console.log('1️⃣  Testing Health Check...');
    const health = await axios.get(`${BASE_URL}/health`);
    console.log('   ✅ Server is running:', health.data.status);
    console.log('');

    // Test 2: Register Farmer
    console.log('2️⃣  Registering Test Farmer...');
    try {
      const registerRes = await axios.post(`${BASE_URL}/auth/register/farmer`, testFarmer);
      farmerToken = registerRes.data.token;
      console.log('   ✅ Farmer registered!');
      console.log('   📝 Token:', farmerToken.substring(0, 20) + '...');
    } catch (error) {
      if (error.response?.data?.error?.includes('already registered')) {
        console.log('   ⚠️  Farmer already exists, logging in...');
        const loginRes = await axios.post(`${BASE_URL}/auth/login`, {
          phone: testFarmer.phone,
          password: testFarmer.password,
          role: 'farmer'
        });
        farmerToken = loginRes.data.token;
        console.log('   ✅ Logged in!');
      } else {
        throw error;
      }
    }
    console.log('');

    // Test 3: Register Product
    console.log('3️⃣  Registering Product...');
    const productRes = await axios.post(`${BASE_URL}/products`, testProduct, {
      headers: { Authorization: `Bearer ${farmerToken}` }
    });
    testBatchId = productRes.data.product.batchId;
    console.log('   ✅ Product registered on blockchain!');
    console.log('   📦 Batch ID:', testBatchId);
    console.log('   🔗 Blockchain TX:', productRes.data.blockchain.transactionId);
    console.log('   📱 QR Code: Generated (', productRes.data.qrCode.length, 'chars)');
    console.log('');

    // Test 4: Verify Product
    console.log('4️⃣  Verifying Product on Blockchain...');
    const verifyRes = await axios.get(`${BASE_URL}/products/verify/${testBatchId}`);
    console.log('   ✅ Product verified!');
    console.log('   👨‍🌾 Farmer:', verifyRes.data.product.farmer.name);
    console.log('   💰 Price: ₹' + verifyRes.data.product.farmer, verifyRes.data.priceBreakdown.farmerPrice);
    console.log('   📊 Farmer Share:', verifyRes.data.priceBreakdown.farmerPercentage + '%');
    console.log('   🏆 Transparency Score:', verifyRes.data.transparencyScore);
    console.log('');

    // Test 5: Get All Products
    console.log('5️⃣  Getting All Products...');
    const allProducts = await axios.get(`${BASE_URL}/products`);
    console.log('   ✅ Found', allProducts.data.count, 'products');
    console.log('');

    // Test 6: Farmer Dashboard
    console.log('6️⃣  Fetching Farmer Dashboard...');
    const dashboard = await axios.get(`${BASE_URL}/dashboard/farmer`, {
      headers: { Authorization: `Bearer ${farmerToken}` }
    });
    console.log('   ✅ Dashboard loaded!');
    console.log('   📊 Total Products:', dashboard.data.dashboard.stats.totalProducts);
    console.log('   💰 Total Earnings: ₹' + dashboard.data.dashboard.stats.totalEarnings);
    console.log('   ⭐ Rating:', dashboard.data.dashboard.farmer.rating || 'No ratings yet');
    console.log('');

    // Test 7: Market Prices
    console.log('7️⃣  Getting Market Prices...');
    const prices = await axios.get(`${BASE_URL}/dashboard/market-prices`);
    console.log('   ✅ Market prices loaded!');
    console.log('   🍅 Tomato: ₹' + prices.data.marketPrices.tomato.current + '/kg', 
                '(' + prices.data.marketPrices.tomato.trend + ' ' + 
                prices.data.marketPrices.tomato.change + '%)');
    console.log('   🌾 Rice: ₹' + prices.data.marketPrices.rice.current + '/kg',
                '(' + prices.data.marketPrices.rice.trend + ' ' +
                prices.data.marketPrices.rice.change + '%)');
    console.log('');

    // Test 8: Platform Stats
    console.log('8️⃣  Getting Platform Statistics...');
    const stats = await axios.get(`${BASE_URL}/dashboard/stats`);
    console.log('   ✅ Platform stats loaded!');
    console.log('   👥 Total Farmers:', stats.data.stats.totalFarmers);
    console.log('   📦 Total Products:', stats.data.stats.totalProducts);
    console.log('   🔗 Blockchain Blocks:', stats.data.stats.blockchain.totalBlocks);
    console.log('   ✓  Chain Valid:', stats.data.stats.blockchain.chainValid);
    console.log('');

    // Test 9: SMS Verification (Mock)
    console.log('9️⃣  Sending Verification SMS...');
    const smsRes = await axios.post(`${BASE_URL}/twilio/sms/verify/${testBatchId}`, {
      phone: '9999999999'
    });
    console.log('   ✅ SMS sent!');
    console.log('   📱 Mode:', smsRes.data.message);
    console.log('   💡 Check console logs for mock SMS content');
    console.log('');

    // Test 10: API Documentation
    console.log('🔟 Checking API Documentation...');
    const docs = await axios.get(`${BASE_URL}/docs`);
    console.log('   ✅ API docs available!');
    console.log('   📚 Total endpoint groups:', Object.keys(docs.data.endpoints).length);
    console.log('');

    console.log('========================================');
    console.log('✨ ALL TESTS PASSED! ✨');
    console.log('========================================');
    console.log('');
    console.log('🎯 Your MVP is fully functional!');
    console.log('');
    console.log('Quick Links:');
    console.log('- API Docs: http://localhost:5000/api/docs');
    console.log('- Health: http://localhost:5000/api/health');
    console.log('- Platform Stats: http://localhost:5000/api/dashboard/stats');
    console.log('');
    console.log('Test Product:');
    console.log('- Batch ID:', testBatchId);
    console.log('- Verify: http://localhost:5000/api/products/verify/' + testBatchId);
    console.log('');
    console.log('Test Farmer Login:');
    console.log('- Phone:', testFarmer.phone);
    console.log('- Password:', testFarmer.password);
    console.log('- Token:', farmerToken.substring(0, 30) + '...');
    console.log('');

  } catch (error) {
    console.log('');
    console.log('❌ TEST FAILED!');
    console.log('');
    if (error.response) {
      console.log('Status:', error.response.status);
      console.log('Error:', error.response.data);
    } else {
      console.log('Error:', error.message);
    }
    console.log('');
    console.log('💡 Make sure the server is running: npm run dev');
    process.exit(1);
  }
}

// Run tests
test();
