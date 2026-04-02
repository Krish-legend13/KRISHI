@echo off
title KRISHI Complete System - AI Enabled
color 0B

echo.
echo ========================================
echo      KRISHI + AI - SYSTEM LAUNCHER
echo ========================================
echo.
echo This will start:
echo  [1] Ganache Blockchain (if not running)
echo  [2] Python AI Service (port 8000)
echo  [3] Go Backend (port 5001)
echo  [4] Frontend Server (port 3000)
echo.
pause

:: Check Ganache
echo.
echo [1/4] Checking Ganache Blockchain...
netstat -ano | findstr ":7545" >nul
if %errorlevel% equ 0 (
    echo      ✓ Ganache already running
) else (
    echo      ! Ganache not running
    echo      Please start Ganache manually with QUICKSTART workspace
    echo      Press any key after Ganache is running...
    pause >nul
)

:: Start AI Service
echo.
echo [2/4] Starting AI Prediction Service...
netstat -ano | findstr ":8000" >nul
if %errorlevel% equ 0 (
    echo      ✓ AI service already running
) else (
    cd /d "E:\BGS Hackathon\farmchain-ai"
    start "KRISHI AI Service" /MIN python main.py
    echo      Starting AI service (loading models...)
    timeout /t 8 /nobreak >nul
    echo      ✓ AI service started on http://localhost:8000
)

:: Start Go Backend
echo.
echo [3/4] Starting Go Backend Server...
netstat -ano | findstr ":5001" >nul
if %errorlevel% equ 0 (
    echo      ✓ Backend already running
) else (
    cd /d "E:\BGS Hackathon\farmchain-go"
    start "KRISHI Backend" /MIN farmchain-server.exe
    timeout /t 3 /nobreak >nul
    echo      ✓ Backend started on http://localhost:5001
)

:: Start Frontend
echo.
echo [4/4] Starting Frontend Server...
netstat -ano | findstr ":3000" >nul
if %errorlevel% equ 0 (
    echo      ✓ Frontend already running
) else (
    cd /d "E:\BGS Hackathon\bc govt frontend\bc govt"
    start "KRISHI Frontend" /MIN python -m http.server 3000
    timeout /t 2 /nobreak >nul
    echo      ✓ Frontend started on http://localhost:3000
)

:: Open browser
echo.
echo [5/4] Opening Dashboard...
timeout /t 2 /nobreak >nul
start http://localhost:3000/index.html

echo.
echo ========================================
echo      ✅ KRISHI AI IS NOW RUNNING!
echo ========================================
echo.
echo 📱 Service URLs:
echo    Frontend:    http://localhost:3000
echo    Go Backend:  http://localhost:5001/api
echo    AI Service:  http://localhost:8000
echo    Ganache:     http://localhost:7545
echo.
echo 🤖 AI Features:
echo    • Crop Price Prediction
echo    • 733K+ mandi records trained
echo    • Random Forest ML model
echo    • Blockchain-logged predictions
echo.
echo 📊 Test AI Prediction:
echo    http://localhost:5001/api/ai/test
echo.
echo Press any key to open control menu...
pause >nul

:menu
cls
echo.
echo ========================================
echo         KRISHI AI - Control Menu
echo ========================================
echo.
echo  [1] Open Dashboard
echo  [2] Open Price Prediction (Farmer)
echo  [3] Test AI Service
echo  [4] Check AI Health
echo  [5] View Supported Crops
echo  [6] View Service Status
echo  [7] Stop All Services
echo  [0] Exit
echo.
echo ========================================
echo.

set /p choice="Select option (0-7): "

if "%choice%"=="1" start http://localhost:3000/index.html
if "%choice%"=="2" start http://localhost:3000/marketplace.html
if "%choice%"=="3" start http://localhost:5001/api/ai/test
if "%choice%"=="4" start http://localhost:5001/api/ai/health
if "%choice%"=="5" start http://localhost:8000/supported-crops
if "%choice%"=="6" goto status
if "%choice%"=="7" goto stop
if "%choice%"=="0" goto end

goto menu

:status
cls
echo.
echo ========================================
echo       Service Status Check
echo ========================================
echo.

netstat -ano | findstr ":7545" >nul
if %errorlevel% equ 0 (
    echo Ganache [7545]:    ✓ RUNNING
) else (
    echo Ganache [7545]:    ✗ STOPPED
)

netstat -ano | findstr ":8000" >nul
if %errorlevel% equ 0 (
    echo AI Service [8000]: ✓ RUNNING
) else (
    echo AI Service [8000]: ✗ STOPPED
)

netstat -ano | findstr ":5001" >nul
if %errorlevel% equ 0 (
    echo Backend [5001]:    ✓ RUNNING
) else (
    echo Backend [5001]:    ✗ STOPPED
)

netstat -ano | findstr ":3000" >nul
if %errorlevel% equ 0 (
    echo Frontend [3000]:   ✓ RUNNING
) else (
    echo Frontend [3000]:   ✗ STOPPED
)

echo.
echo ========================================
echo.
pause
goto menu

:stop
echo.
echo Stopping all services...
echo.

:: Kill AI service (port 8000)
for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":8000"') do (
    taskkill /F /PID %%a >nul 2>&1
    if %errorlevel% equ 0 echo AI Service stopped.
)

:: Kill backend (port 5001)
for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":5001"') do (
    taskkill /F /PID %%a >nul 2>&1
    if %errorlevel% equ 0 echo Backend stopped.
)

:: Kill frontend (port 3000)
for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":3000"') do (
    taskkill /F /PID %%a >nul 2>&1
    if %errorlevel% equ 0 echo Frontend stopped.
)

echo.
echo Note: Ganache must be stopped manually.
echo.
echo All services stopped!
echo.
pause
goto menu

:end
echo.
echo Note: Services are still running in background.
echo Use option 7 from menu to stop them.
echo.
echo Thanks for using KRISHI AI!
timeout /t 2 /nobreak >nul
exit
