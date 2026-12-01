@echo off
cd /d "%~dp0"
echo Starting SoNovel Go Beta WebUI at http://localhost:7765 ...
start "" cmd /c "timeout /t 1 /nobreak >nul && start http://localhost:7765"
sonovel.exe -mode web
if errorlevel 1 pause
