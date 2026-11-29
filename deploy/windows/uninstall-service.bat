@echo off
REM ============================================================================
REM สคริปต์ถอนการติดตั้ง (Uninstall) EastWater Backend Windows Service
REM วิธีใช้: คลิกขวาที่ไฟล์นี้ เลือก "Run as administrator"
REM ============================================================================

SET SERVICE_NAME=EastWaterBackend
SET APP_DIR=%~dp0

IF EXIST "%APP_DIR%nssm.exe" (
    echo Stopping %SERVICE_NAME% service...
    "%APP_DIR%nssm.exe" stop %SERVICE_NAME%
    echo Removing %SERVICE_NAME% service...
    "%APP_DIR%nssm.exe" remove %SERVICE_NAME% confirm
) ELSE (
    echo Stopping and deleting %SERVICE_NAME% via sc...
    sc stop %SERVICE_NAME%
    sc delete %SERVICE_NAME%
)

echo Service %SERVICE_NAME% has been removed.
pause

