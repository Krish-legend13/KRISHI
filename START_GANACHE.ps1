# KRISHI - Professional Ganache Blockchain Monitor
# PowerShell version with enhanced logging and monitoring

param(
    [switch]$Quiet,
    [int]$Port = 7545
)

$Host.UI.RawUI.WindowTitle = "🔗 KRISHI Blockchain - Ganache Monitor"
$Host.UI.RawUI.BackgroundColor = "Black"
$Host.UI.RawUI.ForegroundColor = "Green"
Clear-Host

function Show-Header {
    Write-Host ""
    Write-Host "╔══════════════════════════════════════════════════════════════╗" -ForegroundColor Cyan
    Write-Host "║                                                              ║" -ForegroundColor Cyan
    Write-Host "║          🔗 KRISHI BLOCKCHAIN - GANACHE MONITOR 🔗          ║" -ForegroundColor Green
    Write-Host "║                                                              ║" -ForegroundColor Cyan
    Write-Host "╚══════════════════════════════════════════════════════════════╝" -ForegroundColor Cyan
    Write-Host ""
}

function Show-Info {
    Write-Host "📊 BLOCKCHAIN CONFIGURATION:" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "   Network ID:       5777" -ForegroundColor White
    Write-Host "   RPC Server:       http://127.0.0.1:$Port" -ForegroundColor White
    Write-Host "   Gas Limit:        6,721,975" -ForegroundColor White
    Write-Host "   Gas Price:        20 Gwei" -ForegroundColor White
    Write-Host "   Accounts:         10 (100 ETH each)" -ForegroundColor White
    Write-Host "   Mode:             Deterministic" -ForegroundColor White
    Write-Host ""
    Write-Host "🔐 DEFAULT ACCOUNTS (Deterministic):" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "   Account 0: 0x90F8bf6A479f320ead074411a4B0e7944Ea8c9C1" -ForegroundColor Cyan
    Write-Host "   Private:   0x4f3edf983ac636a65a842ce7c78d9aa706d3b113bce9c46f30d7d21715b23b1d" -ForegroundColor DarkGray
    Write-Host ""
    Write-Host "   Account 1: 0xFFcf8FDEE72ac11b5c542428B35EEF5769C409f0" -ForegroundColor Cyan
    Write-Host "   Private:   0x6cbed15c793ce57650b9877cf6fa156fbef513c4e6134f022a85b1ffdd59b2a1" -ForegroundColor DarkGray
    Write-Host ""
    Write-Host "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━" -ForegroundColor DarkGray
    Write-Host ""
    Write-Host "✅ Blockchain is READY for KRISHI backend" -ForegroundColor Green
    Write-Host "📡 Waiting for transactions..." -ForegroundColor Yellow
    Write-Host ""
    Write-Host "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━" -ForegroundColor DarkGray
    Write-Host ""
}

Show-Header
Show-Info

# Check if Ganache is installed
try {
    $ganacheVersion = ganache --version 2>&1
    Write-Host "🔧 Ganache Version: $ganacheVersion" -ForegroundColor Magenta
    Write-Host ""
} catch {
    Write-Host "❌ ERROR: Ganache not found!" -ForegroundColor Red
    Write-Host "   Install with: npm install -g ganache" -ForegroundColor Yellow
    pause
    exit 1
}

# Start Ganache with monitoring
Write-Host "🚀 STARTING GANACHE BLOCKCHAIN..." -ForegroundColor Green
Write-Host ""

$ganacheArgs = @(
    "--port", $Port,
    "--networkId", "5777",
    "--chain.chainId", "1337",
    "--wallet.deterministic",
    "--wallet.totalAccounts", "10",
    "--wallet.defaultBalance", "100",
    "--miner.blockGasLimit", "6721975",
    "--miner.defaultGasPrice", "20000000000",
    "--miner.blockTime", "0",
    "--logging.verbose"
)

# Start Ganache
& ganache $ganacheArgs
