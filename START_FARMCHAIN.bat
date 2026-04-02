@echo off
title KRISHI - One Click Launcher
color 0A

echo.
echo ==============================================================
echo              KRISHI - One Click Launcher
echo ==============================================================
echo.
echo Starting KRISHI Platform...
echo.

:: Check if backend is already running
netstat -ano | findstr ":5001" >nul
if %errorlevel% equ 0 (
    echo [!] Backend already running on port 5001
) else (
    echo [1/3] Starting Backend Server...
    cd /d "E:\BGS Hackathon\farmchain-go"
    start "KRISHI Backend" /MIN farmchain-server.exe
    timeout /t 2 /nobreak >nul
    echo      Backend started on http://localhost:5001
)

:: Check if frontend is already running
netstat -ano | findstr ":3000" >nul
if %errorlevel% equ 0 (
    echo [!] Frontend already running on port 3000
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
echo              KRISHI IS NOW RUNNING!
echo ==============================================================
echo.
echo Frontend:  http://localhost:3000
echo Backend:   http://localhost:5001/api
echo API Docs:  http://localhost:5001/api/docs
echo.
echo Press any key to open the menu...
pause >nul

:menu
cls
echo.
echo ==============================================================
echo                 KRISHI - Quick Menu
echo ==============================================================
echo.
echo  [1] Open Dashboard
echo  [2] Open Login/Register
echo  [3] Open Marketplace
echo  [4] Open Traceability
echo  [5] Open API Documentation
echo  [6] View Server Status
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
echo                   Server Status
echo ==============================================================
echo.
echo Checking ports...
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

:: Kill backend
for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":5001"') do (
    taskkill /F /PID %%a >nul 2>&1
    if %errorlevel% equ 0 echo Backend stopped.
)

:: Kill frontend
for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":3000"') do (
    taskkill /F /PID %%a >nul 2>&1
    if %errorlevel% equ 0 echo Frontend stopped.
)

echo.
echo All servers stopped!
echo.
pause
goto menu

:end
echo.
echo Note: Servers are still running in background.
echo Use option 7 from menu to stop them.
echo.
echo Thanks for using KRISHI!
timeout /t 2 /nobreak >nul
exit
