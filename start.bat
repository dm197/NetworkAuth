@echo off
chcp 65001 >nul 2>&1
title NetworkAuth Server
cd /d "%~dp0"
echo ====================================
echo   NetworkAuth Server
echo ====================================
echo.
echo 正在启动服务...
echo 浏览器访问 http://localhost:8080
echo 按 Ctrl+C 停止服务
echo.
NetworkAuth.exe server
pause
