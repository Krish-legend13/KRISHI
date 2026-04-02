@echo off
chcp 65001 >nul
title KRISHI Blockchain - Ganache Monitor
color 0B

mode con: cols=100 lines=40

echo.
echo    ====================================================================================
echo                       KRISHI BLOCKCHAIN - GANACHE MONITOR
echo                   Professional Blockchain Monitoring for Hackathon
echo    ====================================================================================
echo.
echo    BLOCKCHAIN CONFIGURATION:
echo    ------------------------------------------------------------------------------------
echo    Network ID:          5777
echo    RPC Server:          http://127.0.0.1:7545
echo    Gas Limit:           6,721,975  
echo    Gas Price:           20 Gwei
echo    Accounts:            10 deterministic accounts (100 ETH each)
echo    Mode:                Deterministic (repeatable accounts)
echo    ------------------------------------------------------------------------------------
echo.
echo    DEFAULT ACCOUNT (for KRISHI):
echo        Address:  0x90F8bf6A479f320ead074411a4B0e7944Ea8c9C1
echo        Balance:  100 ETH
echo    ------------------------------------------------------------------------------------
echo.
echo    Starting Ganache Blockchain...
echo    Transactions will appear below in real-time
echo    ------------------------------------------------------------------------------------
echo.

:: Start Ganache with deterministic mode (no mnemonic conflict)
ganache --port 7545 --networkId 5777 --chain.chainId 1337 --wallet.deterministic --wallet.totalAccounts 10 --wallet.defaultBalance 100 --miner.blockGasLimit 6721975 --miner.defaultGasPrice 20000000000 --miner.blockTime 0 --logging.verbose
