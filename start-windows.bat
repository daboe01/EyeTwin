@echo off
rem Digitaler Augenzwilling – Copyright (c) 2026 Prof. Dr. Daniel Boehringer, Klinik fuer Augenheilkunde, Universitaetsklinikum Freiburg.
cd /d "%~dp0"
where go >nul 2>nul && (
  if not exist bin mkdir bin
  go build -o bin\augenzwilling-windows-amd64.exe .\cmd\server || (pause & exit /b 1)
)
if not exist bin\augenzwilling-windows-amd64.exe (echo Programm fehlt und Go ist nicht installiert. bin\ aus dem Zip-Paket kopieren oder Go installieren. & pause & exit /b 1)
bin\augenzwilling-windows-amd64.exe -open
pause
