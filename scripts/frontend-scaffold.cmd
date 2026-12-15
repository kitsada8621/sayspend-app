@echo off
rem Scaffold the frontend project. Safe to re-run: existing files are never overwritten.
rem pushd (not cd) so that UNC paths such as \\wsl.localhost\... also work.
setlocal
where node >nul 2>nul || (echo Node.js 24 or newer is required. & exit /b 1)
pushd "%~dp0.." || exit /b 1
node scripts\scaffold.mjs
set "RESULT=%ERRORLEVEL%"
popd
exit /b %RESULT%
