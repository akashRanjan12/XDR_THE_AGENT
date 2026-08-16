@echo off
echo ========================================
echo     XDR Agent Launcher
echo ========================================
echo.

:: Prompt for the Manager's IP address
set /p MANAGER_IP="Enter the XDR Manager IP (e.g. 192.168.1.15): "

echo.
echo Starting agent...
echo To stop the agent, close this window or press Ctrl+C.
echo.

:: Run the agent with the provided IP
xdr_agent.exe -manager %MANAGER_IP%

echo.
echo Agent has stopped.
pause
