@echo off
echo ========================================
echo 🚀 FarmChain Go Backend Server
echo ========================================
echo.

cd /d "%~dp0"

echo 📁 Directory: %CD%
echo 🔗 Port: 5001
echo.

if not exist "C:\Program Files\Go\bin\go.exe" (
    echo ❌ Go not found at: C:\Program Files\Go\bin\
    echo.
    echo Please ensure Go is installed and try again.
    echo Or open a new PowerShell window and run: go run main.go
    pause
    exit /b 1
)

echo ✅ Starting server...
echo.

"C:\Program Files\Go\bin\go.exe" run main.go

pause
