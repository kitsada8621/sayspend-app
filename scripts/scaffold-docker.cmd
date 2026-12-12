@echo off
rem Scaffold the Docker setup. Existing non-empty files are never overwritten.
setlocal
where node >nul 2>nul || (echo Node.js is required. & exit /b 1)
pushd "%~dp0.." || exit /b 1
node scripts\scaffold-docker.mjs
set "RESULT=%ERRORLEVEL%"
popd
exit /b %RESULT%
