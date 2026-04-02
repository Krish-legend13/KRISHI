@echo off
chcp 65001 >nul
title KRISHI - Simple Demo (No Blockchain Window)
color 0A

echo.
echo ==============================================================
echo           KRISHI - SIMPLE DEMO MODE
echo ==============================================================
echo.
echo This mode uses demo blockchain (no Ganache window)
echo Perfect if Ganache has issues or for quick demos!
echo.

:: Check if backend is already running
netstat -ano | findstr ":5001" >nul
if %errorlevel% equ 0 (
    echo [1/3] Backend already running on port 5001
) else (
    echo [1/3] Starting Go Backend Server...
    cd /d "E:\BGS Hackathon\farmchain-go"
    start "KRISHI Backend" /MIN farmchain-server.exe
    timeout /t 2 /nobreak >nul
    echo      Backend started on http://localhost:5001
)

:: Check if frontend is already running
netstat -ano | findstr ":3000" >nul
if %errorlevel% equ 0 (
    echo [2/3] Frontend already running on port 3000
) else (
    echo [2/3] Starting Frontend Server...
    cd /d "E:\BGS Hackathon\bc govt frontend\bc govt"
    start "KRISHI Frontend" /MIN python -m http.server 3000
    timeout /t 2 /nobreak >nul
    echo      Frontend started on http://localhost:3000
)

echo [3/3] Opening Browser...
timeout /t 1 /nobreak >nul
start http://localhost:3000/index.html

echo.
echo ==============================================================
echo           KRISHI IS NOW RUNNING (DEMO MODE)
echo ==============================================================
echo.
echo Frontend:  http://localhost:3000
echo Backend:   http://localhost:5001/api
echo Mode:      Demo Blockchain (in-memory, fast)
echo.
echo Press any key to open menu...
pause >nul

:menu
cls
echo.
echo ==============================================================
echo              KRISHI - QUICK MENU
echo ==============================================================
echo.
echo  [1] Open Dashboard
echo  [2] Open Login/Register
echo  [3] Open Marketplace
echo  [4] Open Traceability
echo  [5] Open API Documentation
echo  [6] Check Server Status
echo  [7] Stop All Servers
echo  [0] Exit
echo.
echo ==============================================================
echo.

set /p choice="Select option (0-7): "

if "%choice%"=="1" start http://localhost:3000/index.html
if "%choice%"=="2" start http://localhost:3000/auth.html
if "%choice%"=="3" start http://localhost:3000/marketplace.html
if "%choice%"=="4" start http://localhost:3000/traceability.html
if "%choice%"=="5" start http://localhost:5001/api/docs
if "%choice%"=="6" goto status
if "%choice%"=="7" goto stop
if "%choice%"=="0" goto end

goto menu

:status
cls
echo.
echo ==============================================================
echo                   SERVER STATUS
echo ==============================================================
echo.

netstat -ano | findstr ":5001" >nul
if %errorlevel% equ 0 (
    echo Backend [5001]:  RUNNING
) else (
    echo Backend [5001]:  STOPPED
)

netstat -ano | findstr ":3000" >nul
if %errorlevel% equ 0 (
    echo Frontend [3000]: RUNNING
) else (
    echo Frontend [3000]: STOPPED
)

echo.
echo ==============================================================
echo.
pause
goto menu

:stop
echo.
echo Stopping servers...
echo.

for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":5001"') do (
    taskkill /F /PID %%a >nul 2>&1
    if %errorlevel% equ 0 echo Backend stopped.
)

for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":3000"') do (
    taskkill /F /PID %%a >nul 2>&1
    if %errorlevel% equ 0 echo Frontend stopped.
)

taskkill /F /IM farmchain-server.exe >nul 2>&1

echo.
echo All servers stopped!
echo.
pause
goto menu

:end
echo.
echo Services still running in background.
echo Use option 7 to stop them.
echo.
echo Thanks for using KRISHI!
timeout /t 2 /nobreak >nul
exit
