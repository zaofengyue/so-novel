@echo off
cd /d "%~dp0"
echo Starting SoNovel WebUI at http://localhost:7765 ...
start "" cmd /c "timeout /t 2 /nobreak >nul && start http://localhost:7765"
sonovel.exe -Dmode=web
if errorlevel 1 pause
