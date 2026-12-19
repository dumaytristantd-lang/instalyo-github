@echo off
chcp 65001 >nul
title Instalyo - administration (sur ce PC)
cd /d "%~dp0"
echo Administration d'Instalyo sur votre PC
echo.
echo   AVANT : dans GitHub Desktop, cliquez "Fetch origin" puis "Pull origin"
echo           (le site en ligne met a jour les versions et logos chaque nuit)
echo.
echo   Apercu du site  : http://localhost:8090
echo   Administration  : http://localhost:8090/admin/
echo.
echo Quand vos modifications sont faites :
echo   1. fermez cette fenetre
echo   2. dans GitHub Desktop : Commit to main, puis Push origin
echo   3. le site en ligne est a jour 2 a 3 minutes plus tard
echo.
start "" cmd /c "timeout /t 2 >nul & start http://localhost:8090/admin/"
outils\instalyo-server-windows.exe -data data -addr 127.0.0.1:8090 -local-admin -github reglages.json
pause
