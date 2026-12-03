@echo off
title Christmas Tree - Local Preview
cd /d "%~dp0"

python serve.py
if errorlevel 1 py -3 serve.py
if errorlevel 1 (
    echo.
    echo   Python not found.
    echo.
    echo   Option 1: install Python 3 from https://www.python.org/downloads/
    echo             remember to check "Add Python to PATH"
    echo   Option 2: use any static server you like, e.g.
    echo             npx serve .
    echo             and open the address it prints.
    echo.
    pause
)
