@echo off
chcp 65001 >nul
title KRISHI - Ganache Blockchain Monitor
color 0B

echo.
echo ==============================================
echo     KRISHI BLOCKCHAIN - GANACHE MONITOR
echo ==============================================
echo.
echo [INFO] Starting Ganache blockchain on port 7545...
echo [INFO] Deterministic accounts enabled for consistency
echo [INFO] Gas limit: 6721975 (standard)
echo.

:: Start Ganache with visible transaction logging (fixed parameters)
ganache --port 7545 --networkId 5777 --chain.chainId 1337 --wallet.deterministic --wallet.totalAccounts 10 --wallet.defaultBalance 100 --miner.blockGasLimit 6721975 --miner.defaultGasPrice 20000000000 --miner.blockTime 0 --logging.verbose

pause
