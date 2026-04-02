const QRCode = require('qrcode');

class QRService {
  
  /**
   * Generate QR code for product batch
   */
  async generateProductQR(batchId, productData) {
    try {
      // Create verification URL (will point to your frontend)
      const verificationUrl = `${process.env.FRONTEND_URL || 'http://localhost:3000'}/verify/${batchId}`;
      
      // Generate QR code as Data URL (base64)
      const qrDataUrl = await QRCode.toDataURL(verificationUrl, {
        errorCorrectionLevel: 'M',
        type: 'image/png',
        quality: 0.92,
        margin: 1,
        color: {
          dark: '#000000',
          light: '#FFFFFF'
        },
        width: 400
      });

      return {
        success: true,
        qrCode: qrDataUrl,
        verificationUrl: verificationUrl,
        batchId: batchId
      };
    } catch (error) {
      console.error('QR Generation Error:', error);
      return {
        success: false,
        error: error.message
      };
    }
  }

  /**
   * Generate QR code as buffer (for file download)
   */
  async generateQRBuffer(batchId) {
    try {
      const verificationUrl = `${process.env.FRONTEND_URL || 'http://localhost:3000'}/verify/${batchId}`;
      
      const qrBuffer = await QRCode.toBuffer(verificationUrl, {
        errorCorrectionLevel: 'M',
        type: 'png',
        width: 400
      });

      return qrBuffer;
    } catch (error) {
      console.error('QR Buffer Error:', error);
      throw error;
    }
  }

  /**
   * Generate batch display poster (for shop)
   */
  async generateShopPoster(products) {
    // For hackathon: Return array of QR codes
    // For production: Could generate actual PDF poster
    const qrCodes = [];

    for (const product of products) {
      const qr = await this.generateProductQR(product.batchId, product);
      qrCodes.push({
        batchId: product.batchId,
        productName: product.productName,
        qrCode: qr.qrCode,
        price: product.price
      });
    }

    return qrCodes;
  }
}

module.exports = new QRService();
