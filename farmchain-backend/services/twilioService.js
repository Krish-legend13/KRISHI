/**
 * SMS/Voice Service using Twilio
 * 
 * For demo: Works in mock mode without Twilio credentials
 * For production: Add real Twilio credentials to .env
 */

let twilioClient = null;

// Try to initialize Twilio if credentials exist
try {
  if (process.env.TWILIO_ACCOUNT_SID && process.env.TWILIO_AUTH_TOKEN) {
    const twilio = require('twilio');
    twilioClient = twilio(
      process.env.TWILIO_ACCOUNT_SID,
      process.env.TWILIO_AUTH_TOKEN
    );
    console.log('📞 Twilio Service initialized');
  } else {
    console.log('📞 Twilio Service in MOCK mode (add credentials to .env for real SMS)');
  }
} catch (error) {
  console.log('📞 Twilio Service in MOCK mode');
}

class SMSService {
  
  /**
   * Send product verification SMS
   */
  async sendVerificationSMS(phoneNumber, productData) {
    const message = `FarmChain Verified ✓\n` +
      `Batch: ${productData.batchId}\n` +
      `Farmer: ${productData.farmerName}\n` +
      `Product: ${productData.productName}\n` +
      `Price: ₹${productData.price}/${productData.unit}\n` +
      `Harvest: ${new Date(productData.harvestDate).toLocaleDateString()}\n` +
      `Blockchain: Verified\n` +
      `Quality: Grade ${productData.quality}`;

    return this.sendSMS(phoneNumber, message);
  }

  /**
   * Send price alert to farmer
   */
  async sendPriceAlert(phoneNumber, productType, newPrice) {
    const message = `FarmChain Alert 📈\n` +
      `${productType} price increased to ₹${newPrice}/kg!\n` +
      `Good time to sell. Login to FarmChain to list your product.`;

    return this.sendSMS(phoneNumber, message);
  }

  /**
   * Send transaction confirmation
   */
  async sendTransactionConfirmation(phoneNumber, transactionData) {
    const message = `FarmChain Transaction ✓\n` +
      `Amount: ₹${transactionData.amount}\n` +
      `Product: ${transactionData.productName}\n` +
      `Quantity: ${transactionData.quantity}kg\n` +
      `TxID: ${transactionData.transactionId}\n` +
      `Check FarmChain app for details.`;

    return this.sendSMS(phoneNumber, message);
  }

  /**
   * Core SMS sending function
   */
  async sendSMS(phoneNumber, message) {
    // Ensure phone number has country code
    const formattedPhone = phoneNumber.startsWith('+') ? phoneNumber : `+91${phoneNumber}`;

    if (twilioClient) {
      try {
        const result = await twilioClient.messages.create({
          body: message,
          from: process.env.TWILIO_PHONE_NUMBER,
          to: formattedPhone
        });

        return {
          success: true,
          messageId: result.sid,
          status: result.status
        };
      } catch (error) {
        console.error('Twilio SMS Error:', error.message);
        return {
          success: false,
          error: error.message,
          mock: false
        };
      }
    } else {
      // Mock mode - just log the SMS
      console.log('📱 MOCK SMS:');
      console.log(`To: ${formattedPhone}`);
      console.log(`Message: ${message}`);
      console.log('---');

      return {
        success: true,
        messageId: `MOCK-${Date.now()}`,
        status: 'sent (mock)',
        mock: true,
        message: 'SMS sent in mock mode (add Twilio credentials for real SMS)'
      };
    }
  }

  /**
   * Handle incoming SMS (webhook from Twilio)
   */
  async handleIncomingSMS(from, body) {
    // Parse SMS commands like "CHECK RAM-TOM-280326"
    const checkMatch = body.match(/CHECK\s+([A-Z0-9-]+)/i);
    
    if (checkMatch) {
      const batchId = checkMatch[1];
      return {
        action: 'verify_product',
        batchId: batchId,
        from: from
      };
    }

    // Default response
    return {
      action: 'help',
      from: from
    };
  }
}

class VoiceService {
  
  /**
   * Generate IVR response for farmer product registration
   */
  generateFarmerIVR() {
    const VoiceResponse = require('twilio').twiml.VoiceResponse;
    const twiml = new VoiceResponse();

    const gather = twiml.gather({
      input: 'speech',
      language: 'hi-IN',
      timeout: 5,
      action: '/api/voice/process-product'
    });

    gather.say(
      { language: 'hi-IN' },
      'नमस्ते। फार्मचेन में आपका स्वागत है। कृपया अपनी फसल का नाम बताएं। टमाटर, प्याज, चावल या गेहूं।'
    );

    return twiml.toString();
  }

  /**
   * Generate IVR for product verification
   */
  generateVerificationIVR(productData) {
    const VoiceResponse = require('twilio').twiml.VoiceResponse;
    const twiml = new VoiceResponse();

    twiml.say(
      { language: 'hi-IN' },
      `यह उत्पाद ${productData.farmerName} के फार्म से है। ` +
      `फसल की तारीख ${new Date(productData.harvestDate).toLocaleDateString('hi-IN')}। ` +
      `कीमत ${productData.price} रुपये प्रति किलो। ` +
      `यह ब्लॉकचेन पर सत्यापित है।`
    );

    return twiml.toString();
  }
}

module.exports = {
  smsService: new SMSService(),
  voiceService: new VoiceService()
};
