// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

/**
 * @title FarmChain Product Registry (Hackathon Simplified Version)
 * @dev Minimal smart contract for agricultural supply chain
 */
contract FarmChain {
    
    // Simplified Product structure
    struct Product {
        string batchId;
        string farmerName;
        string productName;
        uint256 price;
        uint256 timestamp;
        bool exists;
    }
    
    // Storage
    mapping(string => Product) public products;
    string[] public productIds;
    uint256 public totalProducts;
    
    // Events
    event ProductRegistered(
        string batchId,
        string farmerName,
        string productName,
        uint256 price
    );
    
    event ProductVerified(
        string batchId,
        uint256 timestamp
    );
    
    /**
     * @dev Register a new product
     */
    function registerProduct(
        string memory _batchId,
        string memory _farmerName,
        string memory _productName,
        uint256 _price
    ) public returns (bool) {
        require(!products[_batchId].exists, "Product exists");
        require(_price > 0, "Invalid price");
        
        products[_batchId] = Product({
            batchId: _batchId,
            farmerName: _farmerName,
            productName: _productName,
            price: _price,
            timestamp: block.timestamp,
            exists: true
        });
        
        productIds.push(_batchId);
        totalProducts++;
        
        emit ProductRegistered(_batchId, _farmerName, _productName, _price);
        return true;
    }
    
    /**
     * @dev Get product details
     */
    function getProduct(string memory _batchId) 
        public view returns (
            string memory batchId,
            string memory farmerName,
            string memory productName,
            uint256 price,
            uint256 timestamp,
            bool exists
        ) 
    {
        Product memory p = products[_batchId];
        return (p.batchId, p.farmerName, p.productName, p.price, p.timestamp, p.exists);
    }
    
    /**
     * @dev Verify product exists
     */
    function verifyProduct(string memory _batchId) public returns (bool) {
        require(products[_batchId].exists, "Product not found");
        emit ProductVerified(_batchId, block.timestamp);
        return true;
    }
    
    /**
     * @dev Check if product exists
     */
    function productExists(string memory _batchId) public view returns (bool) {
        return products[_batchId].exists;
    }
    
    /**
     * @dev Get total products
     */
    function getTotalProducts() public view returns (uint256) {
        return totalProducts;
    }
}
