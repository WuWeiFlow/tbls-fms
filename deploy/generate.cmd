@echo off
setlocal
chcp 65001 >nul
powershell.exe -NoProfile -File "%~dp0generate.ps1"
set "result=%errorlevel%"
pause
exit /b %result%
