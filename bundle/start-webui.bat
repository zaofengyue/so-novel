@echo off
cd /d "%~dp0"
if exist "sonovel-webui.exe" (
    start "" sonovel-webui.exe
) else (
    set SONOVEL_MODE=web
    sonovel.exe
)
