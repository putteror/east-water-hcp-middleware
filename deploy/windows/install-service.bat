@echo off
REM ============================================================================
REM สคริปต์ติดตั้ง EastWater Backend เป็น Windows Service ด้วย NSSM
REM วิธีใช้: คลิกขวาที่ไฟล์นี้ เลือก "Run as administrator"
REM (ต้องมีไฟล์ nssm.exe, eastwater-server.exe และ .env อยู่ในโฟลเดอร์เดียวกัน)
REM ============================================================================

SET SERVICE_NAME=EastWaterBackend
SET APP_DIR=%~dp0
SET EXE_PATH=%APP_DIR%eastwater-server.exe

IF NOT EXIST "%APP_DIR%nssm.exe" (
    echo [ERROR] nssm.exe not found in %APP_DIR%
    echo Please download NSSM from https://nssm.cc/download and place nssm.exe in this folder.
    pause
    exit /b 1
)

echo Installing %SERVICE_NAME% service...
"%APP_DIR%nssm.exe" install %SERVICE_NAME% "%EXE_PATH%"
"%APP_DIR%nssm.exe" set %SERVICE_NAME% AppDirectory "%APP_DIR%"
"%APP_DIR%nssm.exe" set %SERVICE_NAME% Description "East Water VMS to HikCentral Integration Gateway"
"%APP_DIR%nssm.exe" set %SERVICE_NAME% Start SERVICE_AUTO_START
"%APP_DIR%nssm.exe" set %SERVICE_NAME% AppStdout "%APP_DIR%logs\service-out.log"
"%APP_DIR%nssm.exe" set %SERVICE_NAME% AppStderr "%APP_DIR%logs\service-err.log"
"%APP_DIR%nssm.exe" set %SERVICE_NAME% AppRotateFiles 1
"%APP_DIR%nssm.exe" set %SERVICE_NAME% AppRotateBytes 10485760

if not exist "%APP_DIR%logs" mkdir "%APP_DIR%logs"

echo Starting %SERVICE_NAME% service...
"%APP_DIR%nssm.exe" start %SERVICE_NAME%

echo Done! Service %SERVICE_NAME% is installed and running.
pause

