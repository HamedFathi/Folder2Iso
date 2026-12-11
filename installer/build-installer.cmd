@echo off
rem Builds folder2iso.exe and the NSIS installer. Needs Go and NSIS (makensis) installed.
setlocal
cd /d "%~dp0"
set VERSION=%1
if "%VERSION%"=="" set VERSION=1.0.2
set CGO_ENABLED=0
pushd ..\folder2iso
go build -buildvcs=false -trimpath -ldflags="-s -w -X main.version=%VERSION%" -o folder2iso.exe . || exit /b 1
popd
set MAKENSIS=makensis
where makensis >nul 2>nul || set MAKENSIS="%ProgramFiles(x86)%\NSIS\makensis.exe"
%MAKENSIS% /V2 -DVERSION=%VERSION% folder2iso.nsi || exit /b 1
echo Built folder2iso-%VERSION%-setup.exe
