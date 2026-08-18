$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $Root
wails build -clean
if ($LASTEXITCODE -ne 0) { throw "Wails build failed with exit code $LASTEXITCODE" }
$Release = Join-Path $Root "release\EnglishStudy"
if (Test-Path $Release) { Remove-Item -Recurse -Force $Release }
New-Item -ItemType Directory -Force (Join-Path $Release "data\source") | Out-Null
New-Item -ItemType Directory -Force (Join-Path $Release "data\audio") | Out-Null
Copy-Item (Join-Path $Root "build\bin\EnglishStudy.exe") $Release
Copy-Item (Join-Path $Root "data\source\words.xlsx") (Join-Path $Release "data\source\words.xlsx")
Write-Host "Built: $Release"
