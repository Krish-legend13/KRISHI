@echo off
title KRISHI - Quick Demo Mode
color 0B

echo.
echo ==============================================================
echo             KRISHI - QUICK DEMO MODE
echo ==============================================================
echo.
echo This will:
echo  - Start Backend + Frontend
echo  - Open Dashboard
echo  - Open Login Page
echo  - Show API Docs
echo.
echo Perfect for hackathon demos!
echo.
pause

:: Start backend
cd /d "E:\BGS Hackathon\farmchain-go"
start "KRISHI Backend" /MIN farmchain-server.exe

:: Start frontend
cd /d "E:\BGS Hackathon\bc govt frontend\bc govt"
start "KRISHI Frontend" /MIN python -m http.server 3000

:: Wait for servers to start
echo.
echo Waiting for servers to start...
timeout /t 3 /nobreak >nul

:: Open all demo pages
start http://localhost:3000/index.html
timeout /t 1 /nobreak >nul
start http://localhost:3000/auth.html
timeout /t 1 /nobreak >nul
start http://localhost:5001/api/docs

echo.
echo ==============================================================
echo               DEMO MODE READY!
echo ==============================================================
echo.
echo All pages opened. Start your demo!
echo.
echo Close this window when done.
pause >nul
