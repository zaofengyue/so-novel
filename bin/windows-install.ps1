<#
.SYNOPSIS
  SoNovel Windows 一键安装脚本
.DESCRIPTION
  从 GitHub Releases 下载最新版 SoNovel 并安装到用户目录。
  用法:
    PowerShell: irm https://raw.githubusercontent.com/zaofengyue/so-novel/main/bin/windows-install.ps1 | iex
#>

$ErrorActionPreference = "Stop"

$repo = "zaofengyue/so-novel"
$apiUrl = "https://api.github.com/repos/$repo/releases/latest"
$installDir = "$env:USERPROFILE\SoNovel"

Write-Host "正在获取最新版本..." -ForegroundColor Cyan
try {
    $release = Invoke-RestMethod -Uri $apiUrl -UseBasicParsing
} catch {
    Write-Host "获取版本信息失败，请检查网络连接。" -ForegroundColor Red
    exit 1
}
$tag = $release.tag_name
Write-Host "最新版本: $tag" -ForegroundColor Green

$zipAsset = $release.assets | Where-Object { $_.name -eq "sonovel-windows.zip" }
$tarAsset = $release.assets | Where-Object { $_.name -eq "sonovel-windows.tar.gz" }
$asset = if ($zipAsset) { $zipAsset } else { $tarAsset }

if (-not $asset) {
    Write-Host "未找到 Windows 发布包 (sonovel-windows.zip / sonovel-windows.tar.gz)" -ForegroundColor Red
    exit 1
}

$isZip = $asset.name.EndsWith(".zip")
$tmpFile = Join-Path $env:TEMP $asset.name

Write-Host "正在下载 $($asset.name)..." -ForegroundColor Cyan
Invoke-WebRequest -Uri $asset.browser_download_url -OutFile $tmpFile -UseBasicParsing

$backupConfig = $null
if (Test-Path "$installDir\config.ini") {
    $backupConfig = "$env:TEMP\sonovel_config_backup.ini"
    Copy-Item "$installDir\config.ini" $backupConfig -Force
}

Write-Host "正在解压..." -ForegroundColor Cyan
if (Test-Path $installDir) {
    Remove-Item -Recurse -Force $installDir
}

if ($isZip) {
    Expand-Archive -Path $tmpFile -DestinationPath $env:USERPROFILE -Force
} else {
    tar -xzf $tmpFile -C $env:USERPROFILE
}
Remove-Item $tmpFile -Force

if ($backupConfig -and (Test-Path $backupConfig)) {
    Copy-Item $backupConfig "$installDir\config.ini" -Force
    Remove-Item $backupConfig -Force
}

Write-Host "安装完成！安装目录: $installDir" -ForegroundColor Green
Write-Host "双击 sonovel-webui.exe 可启动无黑窗网页版，或运行 sonovel.exe 启动终端版。" -ForegroundColor Yellow
Set-Location $installDir
Start-Process "sonovel.exe"
