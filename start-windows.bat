@echo off
cd /d "%~dp0"
if not exist bin\augenzwilling-windows-amd64.exe (
  where go >nul 2>nul || (echo Programm fehlt und Go ist nicht installiert. bin\ aus dem Zip-Paket kopieren oder Go installieren. & pause & exit /b 1)
  echo Baue Programm aus dem Quelltext ...
  if not exist bin mkdir bin
  go build -o bin\augenzwilling-windows-amd64.exe .\cmd\server || (pause & exit /b 1)
)
bin\augenzwilling-windows-amd64.exe -open
pause
