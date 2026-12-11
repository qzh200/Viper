@echo off
chcp 65001 >nul
title Viper - Uninstall PredatorSense

net session >nul 2>&1
if %errorlevel% neq 0 (
    echo [Prompt] Requesting Administrator Privileges...
    powershell -Command "Start-Process '%~f0' -Verb RunAs"
    exit /b
)

cd /d "%~dp0"

powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0UninstallPredatorSense.ps1" %*

if errorlevel 1 (
    echo.
    echo [Error] The uninstall script reported a failure.
)

echo.
pause
