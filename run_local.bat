@echo off
echo ==========================================
echo   Starting 4-in-a-Row Game (Lite Mode)
echo ==========================================

REM Check for Go
where go >nul 2>nul
if %errorlevel% neq 0 (
    echo [ERROR] Go is not installed or not in PATH.
    echo Please install Go from https://go.dev/dl/
    pause
    exit /b
)

echo.
echo [1/2] Starting Backend Server...
start "4Row Backend" cmd /k "go mod tidy && go run cmd/server/main.go"

echo.
echo [2/2] Starting Frontend Client...
cd web
start "4Row Frontend" cmd /k "npm install && npm run dev"

echo.
echo ==========================================
echo   Game is starting!
echo   Backend: http://localhost:8080
echo   Frontend: http://localhost:5173
echo ==========================================
pause
