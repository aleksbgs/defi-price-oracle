// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

/**
 * @title PriceOracle
 * @notice On-chain price oracle updated by a trusted off-chain aggregator service.
 *         Prices are stored with 8 decimal places (Chainlink convention).
 *         Example: BTC price of $60,000.00 is stored as 6_000_000_000_000.
 */
contract PriceOracle {
    // -------------------------------------------------------------------------
    // Events
    // -------------------------------------------------------------------------

    event PriceUpdated(
        string indexed pair,
        uint256 price,
        uint256 timestamp,
        address updatedBy
    );

    event OracleUpdated(address indexed oldOracle, address indexed newOracle);

    // -------------------------------------------------------------------------
    // State
    // -------------------------------------------------------------------------

    struct PriceData {
        uint256 price;
        uint256 updatedAt;
        address updatedBy;
    }

    address public owner;
    address public oracleAddress;

    mapping(bytes32 => PriceData) private _prices;
    string[] private _supportedPairs;
    mapping(bytes32 => bool) private _pairExists;

    // -------------------------------------------------------------------------
    // Modifiers
    // -------------------------------------------------------------------------

    modifier onlyOwner() {
        require(msg.sender == owner, "PriceOracle: caller is not owner");
        _;
    }

    modifier onlyOracle() {
        require(
            msg.sender == oracleAddress || msg.sender == owner,
            "PriceOracle: caller is not authorized oracle"
        );
        _;
    }

    // -------------------------------------------------------------------------
    // Constructor
    // -------------------------------------------------------------------------

    constructor(address _oracleAddress) {
        require(_oracleAddress != address(0), "PriceOracle: zero address");
        owner = msg.sender;
        oracleAddress = _oracleAddress;
    }

    // -------------------------------------------------------------------------
    // Write functions
    // -------------------------------------------------------------------------

    /**
     * @notice Update the price for a trading pair.
     * @param pair  The trading pair string, e.g. "BTC/USDT".
     * @param price The price multiplied by 1e8 (8 decimal places).
     */
    function updatePrice(string calldata pair, uint256 price) external onlyOracle {
        require(bytes(pair).length > 0, "PriceOracle: empty pair");
        require(price > 0, "PriceOracle: price must be positive");

        bytes32 key = keccak256(bytes(pair));

        if (!_pairExists[key]) {
            _pairExists[key] = true;
            _supportedPairs.push(pair);
        }

        _prices[key] = PriceData({
            price: price,
            updatedAt: block.timestamp,
            updatedBy: msg.sender
        });

        emit PriceUpdated(pair, price, block.timestamp, msg.sender);
    }

    /**
     * @notice Transfer oracle role to a new address.
     */
    function setOracle(address newOracle) external onlyOwner {
        require(newOracle != address(0), "PriceOracle: zero address");
        emit OracleUpdated(oracleAddress, newOracle);
        oracleAddress = newOracle;
    }

    /**
     * @notice Transfer contract ownership.
     */
    function transferOwnership(address newOwner) external onlyOwner {
        require(newOwner != address(0), "PriceOracle: zero address");
        owner = newOwner;
    }

    // -------------------------------------------------------------------------
    // Read functions
    // -------------------------------------------------------------------------

    /**
     * @notice Returns price and metadata for a trading pair.
     * @return price     Price with 8 decimal places.
     * @return updatedAt UNIX timestamp of last update.
     * @return updatedBy Address that submitted the price.
     */
    function getPrice(string calldata pair)
        external
        view
        returns (uint256 price, uint256 updatedAt, address updatedBy)
    {
        bytes32 key = keccak256(bytes(pair));
        require(_pairExists[key], "PriceOracle: pair not found");
        PriceData memory data = _prices[key];
        return (data.price, data.updatedAt, data.updatedBy);
    }

    /**
     * @notice Returns all supported trading pairs.
     */
    function getSupportedPairs() external view returns (string[] memory) {
        return _supportedPairs;
    }

    /**
     * @notice Check if a pair has been registered.
     */
    function pairExists(string calldata pair) external view returns (bool) {
        return _pairExists[keccak256(bytes(pair))];
    }
}
