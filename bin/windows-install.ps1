$ErrorActionPreference = "Stop"

$repo = "zaofengyue/so-novel"
$tag = "beta-latest"
$url = "https://github.com/$repo/releases/download/$tag/sonovel-beta-windows-x64.zip"
$installDir = "$env:USERPROFILE\SoNovel-Go"
$tmpFile = "$env:TEMP\sonovel-beta-windows-x64.zip"

Write-Host "正在下载 SoNovel Go Beta..." -ForegroundColor Cyan
Invoke-WebRequest -Uri $url -OutFile $tmpFile -UseBasicParsing

$backupConfig = $null
if (Test-Path "$installDir\config.ini") {
    $backupConfig = "$env:TEMP\sonovel_go_config.ini"
    Copy-Item "$installDir\config.ini" $backupConfig -Force
}

if (Test-Path $installDir) {
    Remove-Item -Recurse -Force $installDir
}
New-Item -ItemType Directory -Force -Path $installDir | Out-Null
Expand-Archive -Path $tmpFile -DestinationPath $installDir -Force
Remove-Item $tmpFile -Force

if ($backupConfig -and (Test-Path $backupConfig)) {
    Copy-Item $backupConfig "$installDir\config.ini" -Force
    Remove-Item $backupConfig -Force
}

Write-Host "安装完成！目录: $installDir" -ForegroundColor Green
Write-Host "双击 start-webui.bat 启动网页版，或运行 sonovel.exe。" -ForegroundColor Yellow
Set-Location $installDir
Start-Process "sonovel.exe"
