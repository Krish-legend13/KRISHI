@echo off
title KRISHI - Stop All Servers
color 0C

echo.
echo ==============================================================
echo             Stopping KRISHI Servers...
echo ==============================================================
echo.

:: Stop backend (port 5001)
for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":5001"') do (
    taskkill /F /PID %%a >nul 2>&1
    if %errorlevel% equ 0 (
        echo [OK] Backend stopped (port 5001)
    )
)

:: Stop frontend (port 3000)
for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":3000"') do (
    taskkill /F /PID %%a >nul 2>&1
    if %errorlevel% equ 0 (
        echo [OK] Frontend stopped (port 3000)
    )
)

:: Also kill any Python HTTP servers
taskkill /F /IM python.exe /FI "WINDOWTITLE eq KRISHI Frontend" >nul 2>&1

:: Also kill the backend exe
taskkill /F /IM farmchain-server.exe >nul 2>&1

echo.
echo ==============================================================
echo               All servers stopped!
echo ==============================================================
echo.
timeout /t 2 /nobreak >nul
