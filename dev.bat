@echo off

REM /d means change drive letter and directory. Without /d, if the current drive letter is different from the target drive letter, the command will fail. For example, if the current drive letter is C: and the target drive letter is D:, the command will fail without /d. If the current drive letter is D: and the target drive letter is C:, the command will succeed without /d.
cd /d %~dp0

call :check_env

set CMD = %1
if "%CMD%"=="" (
    set "CMD=up"
)

REM /i means ignore case
if /i "%CMD%"=="up" (
    goto up
)
if /i "%CMD%"=="down" (
    goto down
)

echo "Invalid command: %CMD%"
goto end

:up
docker compose -f docker-compose.yml -f docker-compose.override.yml up --build
exit /b %ERRORLEVEL%

:down
docker compose down
exit /b %ERRORLEVEL%

rem ======================================================
:check_env
if exist env exit /b 0
echo env not found. Creating it from env.example ...
copy /y env.example env >nul || exit /b 1
echo.
echo Edit env and set real values (users and passwords), then run dev again.
exit /b 1

:end
