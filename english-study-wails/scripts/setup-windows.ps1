$ErrorActionPreference = "Stop"
Write-Host "Installing Wails CLI..."
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
Write-Host "Downloading Go modules..."
go mod tidy
Write-Host "Installing frontend dependencies..."
Push-Location frontend
npm install
Pop-Location
Write-Host "Environment ready. Run .\scripts\build-windows.ps1"
