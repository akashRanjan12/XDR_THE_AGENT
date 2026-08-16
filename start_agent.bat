@echo off
setlocal enableextensions enabledelayedexpansion

cd /d "%~dp0"

echo ===================================================
echo   XDR Agent Launcher (Remote or Local Manager)
echo ===================================================
echo.

set MANAGER_IP=%1

if "%MANAGER_IP%"=="" (
    if exist "agent\win-ring3-agent\agent_config.json" (
        for /f "tokens=2 delims=:," %%a in ('findstr /i "manager_ip" "agent\win-ring3-agent\agent_config.json"') do (
            set "SAVED_IP=%%~a"
            set "SAVED_IP=!SAVED_IP: =!"
            set "SAVED_IP=!SAVED_IP:"=!"
        )
    )
    
    if not "!SAVED_IP!"=="" (
        set /p MANAGER_IP="Enter XDR Manager IP Address [default !SAVED_IP!]: "
        if "!MANAGER_IP!"=="" set MANAGER_IP=!SAVED_IP!
    ) else (
        set /p MANAGER_IP="Enter XDR Manager IP Address [default 127.0.0.1]: "
        if "!MANAGER_IP!"=="" set MANAGER_IP=127.0.0.1
    )
)

echo.
echo Starting Genuine Telemetry XDR Agent pointing to Manager IP: %MANAGER_IP%
echo.

cd "%~dp0\agent\win-ring3-agent"
if exist "xdr_agent.exe" (
    echo.
    echo Running pre-built xdr_agent.exe...
    powershell -Command "Unblock-File -Path 'xdr_agent.exe' -ErrorAction SilentlyContinue"
    xdr_agent.exe -manager %MANAGER_IP%
) else (
    echo.
    echo Executable blocked or not found. Falling back to Go source...
    go run main.go -manager %MANAGER_IP%
)

pause
