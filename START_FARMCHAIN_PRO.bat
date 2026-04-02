@echo off
title KRISHI - Complete Platform with Blockchain
color 0A

echo.
echo ==============================================================
echo.
echo          KRISHI - COMPLETE PLATFORM LAUNCHER
echo                 With Blockchain Monitoring
echo.
echo ==============================================================
echo.

:: Start Ganache Blockchain (visible window for monitoring)
echo [1/4] Starting Ganache Blockchain Monitor...
cd /d "E:\BGS Hackathon"
start "🔗 KRISHI Blockchain - Ganache" GANACHE_MONITOR.bat

:: Wait for Ganache to start
timeout /t 5 /nobreak >nul

:: Check if backend is already running
netstat -ano | findstr ":5001" >nul
if %errorlevel% equ 0 (
    echo [2/4] Backend already running on port 5001
) else (
    echo [2/4] Starting Go Backend Server...
    cd /d "E:\BGS Hackathon\farmchain-go"
    start "KRISHI Backend" /MIN farmchain-server.exe
    timeout /t 2 /nobreak >nul
    echo      ✓ Backend started on http://localhost:5001
)

:: Check if frontend is already running
netstat -ano | findstr ":3000" >nul
if %errorlevel% equ 0 (
    echo [3/4] Frontend already running on port 3000
) else (
    echo [3/4] Starting Frontend Server...
    cd /d "E:\BGS Hackathon\bc govt frontend\bc govt"
    start "KRISHI Frontend" /MIN python -m http.server 3000
    timeout /t 2 /nobreak >nul
    echo      ✓ Frontend started on http://localhost:3000
)

echo [4/4] Opening Browser...
timeout /t 1 /nobreak >nul
start http://localhost:3000/index.html

echo.
echo ==============================================================
echo.
echo               KRISHI IS NOW FULLY RUNNING!
echo.
echo ==============================================================
echo.
echo  Blockchain Monitor: Check "KRISHI Blockchain" window
echo  Frontend:           http://localhost:3000
echo  Backend API:        http://localhost:5001/api
echo  API Docs:           http://localhost:5001/api/docs
echo.
echo  The Ganache blockchain window shows real-time transactions!
echo.
pause

:menu
cls
echo.
echo ==============================================================
echo              KRISHI - PROFESSIONAL DEMO MENU
echo ==============================================================
echo.
echo  [1] Open Dashboard
echo  [2] Open Login/Register
echo  [3] Open Marketplace  
echo  [4] Open Traceability
echo  [5] Open API Documentation
echo  [6] View Blockchain Monitor (Ganache)
echo  [7] Check System Status
echo  [8] Stop All Services
echo  [0] Exit
echo.
echo ==============================================================
echo.

set /p choice="Select option (0-8): "

if "%choice%"=="1" start http://localhost:3000/index.html
if "%choice%"=="2" start http://localhost:3000/auth.html
if "%choice%"=="3" start http://localhost:3000/marketplace.html
if "%choice%"=="4" start http://localhost:3000/traceability.html
if "%choice%"=="5" start http://localhost:5001/api/docs
if "%choice%"=="6" goto show_blockchain
if "%choice%"=="7" goto status
if "%choice%"=="8" goto stop
if "%choice%"=="0" goto end

goto menu

:show_blockchain
echo.
echo Opening Ganache Blockchain Monitor window...
echo Look for "KRISHI Blockchain - Ganache" in taskbar
echo.
pause
goto menu

:status
cls
echo.
echo ==============================================================
echo                    SYSTEM STATUS CHECK
echo ==============================================================
echo.

netstat -ano | findstr ":7545" >nul
if %errorlevel% equ 0 (
    echo  Ganache Blockchain [7545]:  [RUNNING]
) else (
    echo  Ganache Blockchain [7545]:  [STOPPED]
)

netstat -ano | findstr ":5001" >nul
if %errorlevel% equ 0 (
    echo  Backend Server [5001]:      [RUNNING]
) else (
    echo  Backend Server [5001]:      [STOPPED]
)

netstat -ano | findstr ":3000" >nul
if %errorlevel% equ 0 (
    echo  Frontend Server [3000]:     [RUNNING]
) else (
    echo  Frontend Server [3000]:     [STOPPED]
)

echo.
echo Testing Backend API...
curl -s http://localhost:5001/api/health >nul 2>&1
if %errorlevel% equ 0 (
    echo  Backend API:                [RESPONDING]
) else (
    echo  Backend API:                [NOT RESPONDING]
)

echo.
echo ══════════════════════════════════════════════════════════════
echo.
pause
goto menu

:stop
echo.
echo ==============================================================
echo                  STOPPING ALL SERVICES...
echo ==============================================================
echo.

:: Kill Ganache (port 7545)
for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":7545"') do (
    taskkill /F /PID %%a >nul 2>&1
    if %errorlevel% equ 0 echo [OK] Ganache blockchain stopped
)

:: Kill backend (port 5001)
for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":5001"') do (
    taskkill /F /PID %%a >nul 2>&1
    if %errorlevel% equ 0 echo [OK] Backend server stopped
)

:: Kill frontend (port 3000)
for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":3000"') do (
    taskkill /F /PID %%a >nul 2>&1
    if %errorlevel% equ 0 echo [OK] Frontend server stopped
)

:: Also kill processes by name
taskkill /F /IM farmchain-server.exe >nul 2>&1
taskkill /F /IM node.exe /FI "WINDOWTITLE eq *Ganache*" >nul 2>&1

echo.
echo All services stopped successfully!
echo.
pause
goto menu

:end
echo.
echo NOTE: Services are still running in background.
echo       Use option 8 from menu to stop all services.
echo.
echo Thanks for using KRISHI!
timeout /t 2 /nobreak >nul
exit
