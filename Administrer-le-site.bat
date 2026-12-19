@echo off
chcp 65001 >nul
title Instalyo - administration (sur ce PC)
cd /d "%~dp0"
echo Administration d'Instalyo sur votre PC
echo.
echo   Aperçu du site  : http://localhost:8080
echo   Administration  : http://localhost:8080/admin/
echo.
echo Quand vos modifications sont faites :
echo   1. fermez cette fenêtre
echo   2. dans GitHub Desktop : Commit to main, puis Push origin
echo   3. le site en ligne est à jour 2 minutes plus tard
echo.
start "" cmd /c "timeout /t 2 >nul & start http://localhost:8080/admin/"
outils\instalyo-server-windows.exe -data data -addr 127.0.0.1:8080 -local-admin
pause
