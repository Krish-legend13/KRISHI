/**
 * Blockchain Service
 * 
 * For Hackathon Demo: Simple in-memory blockchain simulator
 * For Production: Replace with actual Ganache/Hyperledger integration
 */

class BlockchainService {
  constructor() {
    // In-memory blockchain (for demo without Ganache)
    this.chain = [];
    this.currentTransactions = [];
    
    // Create genesis block
    this.createBlock(1, '0');
    
    console.log('🔗 Blockchain Service initialized (Demo Mode)');
    console.log('💡 To use real blockchain: Install Ganache and update this service');
  }

  /**
   * Create a new block
   */
  createBlock(proof, previousHash = null) {
    const block = {
      index: this.chain.length + 1,
      timestamp: new Date().toISOString(),
      transactions: this.currentTransactions,
      proof: proof,
      previousHash: previousHash || this.hash(this.chain[this.chain.length - 1])
    };

    this.currentTransactions = [];
    this.chain.push(block);
    
    return block;
  }

  /**
   * Register a product on blockchain
   */
  async registerProduct(productData) {
    const transaction = {
      type: 'REGISTER_PRODUCT',
      batchId: productData.batchId,
      farmerId: productData.farmerId,
      farmerName: productData.farmerName,
      productType: productData.productType,
      quantity: productData.quantity,
      price: productData.price,
      harvestDate: productData.harvestDate,
      location: productData.location,
      isOrganic: productData.isOrganic,
      timestamp: new Date().toISOString(),
      owner: productData.farmerId,
      ownerType: 'farmer'
    };

    this.currentTransactions.push(transaction);

    // Create new block (in real blockchain, this would be mining)
    const proof = this.proofOfWork(this.lastBlock().proof);
    const block = this.createBlock(proof);

    return {
      success: true,
      transactionId: `TX-${block.index}-${this.currentTransactions.length}`,
      blockNumber: block.index,
      blockHash: this.hash(block),
      timestamp: block.timestamp,
      message: 'Product registered on blockchain'
    };
  }

  /**
   * Transfer ownership on blockchain
   */
  async transferOwnership(transferData) {
    const transaction = {
      type: 'TRANSFER_OWNERSHIP',
      batchId: transferData.batchId,
      from: transferData.from,
      fromType: transferData.fromType,
      to: transferData.to,
      toType: transferData.toType,
      price: transferData.price,
      quantity: transferData.quantity,
      timestamp: new Date().toISOString()
    };

    this.currentTransactions.push(transaction);

    const proof = this.proofOfWork(this.lastBlock().proof);
    const block = this.createBlock(proof);

    return {
      success: true,
      transactionId: `TX-${block.index}-${this.currentTransactions.length}`,
      blockNumber: block.index,
      blockHash: this.hash(block),
      timestamp: block.timestamp
    };
  }

  /**
   * Get product history from blockchain
   */
  async getProductHistory(batchId) {
    const history = [];

    for (const block of this.chain) {
      for (const tx of block.transactions) {
        if (tx.batchId === batchId) {
          history.push({
            ...tx,
            blockNumber: block.index,
            blockHash: this.hash(block),
            blockTimestamp: block.timestamp
          });
        }
      }
    }

    return history;
  }

  /**
   * Verify product on blockchain
   */
  async verifyProduct(batchId) {
    const history = await this.getProductHistory(batchId);
    
    if (history.length === 0) {
      return {
        verified: false,
        message: 'Product not found on blockchain'
      };
    }

    return {
      verified: true,
      registrationDate: history[0].timestamp,
      currentOwner: history[history.length - 1].owner || history[history.length - 1].to,
      totalTransactions: history.length,
      history: history
    };
  }

  /**
   * Simple proof of work (for demo)
   */
  proofOfWork(lastProof) {
    let proof = 0;
    while (!this.validProof(lastProof, proof)) {
      proof++;
    }
    return proof;
  }

  validProof(lastProof, proof) {
    const guess = `${lastProof}${proof}`;
    const hash = this.hash({ data: guess });
    return hash.substring(0, 2) === '00'; // Simple difficulty
  }

  /**
   * Hash a block
   */
  hash(block) {
    const crypto = require('crypto');
    const blockString = JSON.stringify(block, Object.keys(block).sort());
    return crypto.createHash('sha256').update(blockString).digest('hex');
  }

  /**
   * Get last block
   */
  lastBlock() {
    return this.chain[this.chain.length - 1];
  }

  /**
   * Get blockchain stats
   */
  getStats() {
    return {
      totalBlocks: this.chain.length,
      totalTransactions: this.chain.reduce((sum, block) => sum + block.transactions.length, 0),
      lastBlock: this.lastBlock(),
      chainValid: this.isChainValid()
    };
  }

  /**
   * Validate blockchain integrity
   */
  isChainValid() {
    for (let i = 1; i < this.chain.length; i++) {
      const currentBlock = this.chain[i];
      const previousBlock = this.chain[i - 1];

      // Check hash linkage
      if (currentBlock.previousHash !== this.hash(previousBlock)) {
        return false;
      }
    }
    return true;
  }
}

// Singleton instance
const blockchainService = new BlockchainService();

module.exports = blockchainService;
