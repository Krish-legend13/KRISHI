# KRISHI - PowerShell One-Click Launcher
# More powerful version with progress and checks

param(
    [switch]$Demo,
    [switch]$Silent
)

$Host.UI.RawUI.WindowTitle = "KRISHI Launcher"

function Write-ColorOutput($ForegroundColor) {
    $fc = $host.UI.RawUI.ForegroundColor
    $host.UI.RawUI.ForegroundColor = $ForegroundColor
    if ($args) {
        Write-Output $args
    }
    $host.UI.RawUI.ForegroundColor = $fc
}

function Show-Banner {
    Clear-Host
    Write-ColorOutput Green @"

    ╔═══════════════════════════════════════╗
    ║                                       ║
    ║        🚜 KRISHI LAUNCHER 🌾         ║
    ║                                       ║
    ║   Blockchain-Based Supply Chain       ║
    ║   for Agricultural Transparency       ║
    ║                                       ║
    ╚═══════════════════════════════════════╝

"@
}

function Test-Port {
    param([int]$Port)
    $connections = Get-NetTCPConnection -LocalPort $Port -ErrorAction SilentlyContinue
    return $null -ne $connections
}

function Start-KRISHI {
    Show-Banner
    
    Write-ColorOutput Cyan "`n[1/4] Checking environment..."
    
    # Check Python
    try {
        python --version | Out-Null
        Write-ColorOutput Green "  ✓ Python found"
    } catch {
        Write-ColorOutput Red "  ✗ Python not found - Please install Python!"
        pause
        exit
    }
    
    # Check backend executable
    if (Test-Path "E:\BGS Hackathon\farmchain-go\farmchain-server.exe") {
        Write-ColorOutput Green "  ✓ Backend found"
    } else {
        Write-ColorOutput Red "  ✗ Backend executable not found!"
        pause
        exit
    }
    
    Write-ColorOutput Cyan "`n[2/4] Starting Backend Server..."
    if (Test-Port 5001) {
        Write-ColorOutput Yellow "  ! Backend already running"
    } else {
        Set-Location "E:\BGS Hackathon\farmchain-go"
        Start-Process -FilePath ".\farmchain-server.exe" -WindowStyle Minimized
        Start-Sleep -Seconds 2
        
        if (Test-Port 5001) {
            Write-ColorOutput Green "  ✓ Backend started on http://localhost:5001"
        } else {
            Write-ColorOutput Red "  ✗ Backend failed to start!"
        }
    }
    
    Write-ColorOutput Cyan "`n[3/4] Starting Frontend Server..."
    if (Test-Port 3000) {
        Write-ColorOutput Yellow "  ! Frontend already running"
    } else {
        Set-Location "E:\BGS Hackathon\bc govt frontend\bc govt"
        Start-Process python -ArgumentList "-m", "http.server", "3000" -WindowStyle Minimized
        Start-Sleep -Seconds 2
        
        if (Test-Port 3000) {
            Write-ColorOutput Green "  ✓ Frontend started on http://localhost:3000"
        } else {
            Write-ColorOutput Red "  ✗ Frontend failed to start!"
        }
    }
    
    Write-ColorOutput Cyan "`n[4/4] Opening Browser..."
    Start-Sleep -Seconds 1
    Start-Process "http://localhost:3000/index.html"
    
    if ($Demo) {
        Start-Sleep -Milliseconds 500
        Start-Process "http://localhost:3000/auth.html"
        Start-Sleep -Milliseconds 500
        Start-Process "http://localhost:5001/api/docs"
    }
    
    Write-ColorOutput Green @"

    ╔═══════════════════════════════════════╗
    ║                                       ║
    ║      ✅ KRISHI IS NOW RUNNING!       ║
    ║                                       ║
    ╚═══════════════════════════════════════╝

"@
    
    Write-ColorOutput Yellow @"
    📱 Access URLs:
       Frontend:  http://localhost:3000
       Backend:   http://localhost:5001/api
       API Docs:  http://localhost:5001/api/docs
       
"@
    
    if (-not $Silent) {
        Write-ColorOutput Cyan "    Press any key to exit launcher..."
        $null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
    }
}

# Run the launcher
Start-KRISHI
