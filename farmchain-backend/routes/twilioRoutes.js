const express = require('express');
const router = express.Router();
const { smsService, voiceService } = require('../services/twilioService');
const Product = require('../models/Product');

/**
 * SMS webhook - Handle incoming SMS
 */
router.post('/sms/webhook', async (req, res) => {
  try {
    const { From, Body } = req.body;

    const result = await smsService.handleIncomingSMS(From, Body);

    if (result.action === 'verify_product') {
      // Get product
      const product = await Product.findOne({ batchId: result.batchId })
        .populate('farmer', 'name village');

      if (product) {
        await smsService.sendVerificationSMS(From, {
          batchId: product.batchId,
          farmerName: product.farmer.name,
          productName: product.productName,
          price: product.price,
          unit: product.unit,
          harvestDate: product.harvestDate,
          quality: product.quality
        });
      } else {
        await smsService.sendSMS(From, `Product ${result.batchId} not found. Please check the batch code.`);
      }
    }

    res.status(200).send('OK');
  } catch (error) {
    console.error('SMS Webhook Error:', error);
    res.status(500).send('Error');
  }
});

/**
 * Voice IVR - Farmer registration
 */
router.post('/voice/farmer', (req, res) => {
  const twiml = voiceService.generateFarmerIVR();
  res.type('text/xml');
  res.send(twiml);
});

/**
 * Send verification SMS (API endpoint)
 */
router.post('/sms/verify/:batchId', async (req, res) => {
  try {
    const { batchId } = req.params;
    const { phone } = req.body;

    const product = await Product.findOne({ batchId })
      .populate('farmer', 'name village');

    if (!product) {
      return res.status(404).json({
        success: false,
        error: 'Product not found'
      });
    }

    const result = await smsService.sendVerificationSMS(phone, {
      batchId: product.batchId,
      farmerName: product.farmer.name,
      productName: product.productName,
      price: product.price,
      unit: product.unit,
      harvestDate: product.harvestDate,
      quality: product.quality
    });

    res.json({
      success: result.success,
      message: result.mock ? 'SMS sent in mock mode' : 'SMS sent successfully',
      messageId: result.messageId
    });

  } catch (error) {
    res.status(500).json({
      success: false,
      error: error.message
    });
  }
});

module.exports = router;
