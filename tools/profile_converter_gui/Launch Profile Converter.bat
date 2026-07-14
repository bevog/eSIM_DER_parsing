@echo off
setlocal
cd /d "%~dp0"

if exist "%~dp0dist\eSIM_Profile_Converter.exe" (
  start "" "%~dp0dist\eSIM_Profile_Converter.exe" %*
  exit /b 0
)
if exist "%~dp0dist\portable\eSIM_Profile_Converter.exe" (
  start "" "%~dp0dist\portable\eSIM_Profile_Converter.exe" %*
  exit /b 0
)

echo eSIM_Profile_Converter.exe not found.
echo Build it with:  powershell -ExecutionPolicy Bypass -File build_exe.ps1
pause
exit /b 1
