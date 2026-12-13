@echo off
rem Build the app and the standalone GoDownload setup wizard in dist\windows.
setlocal EnableExtensions
cd /d "%~dp0"
where giode >nul 2>nul
if errorlevel 1 (
  echo ERROR: Install the Giode v2 CLI first. See docs\INSTALL.md. 1>&2
  exit /b 1
)
go run ./cmd/package windows
exit /b %errorlevel%
