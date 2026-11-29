@echo off
REM ============================================================================
REM สคริปต์ Restart EastWater Backend Windows Service (ใช้หลังแก้ไขไฟล์ .env หรืออัปเดตไฟล์ .exe)
REM วิธีใช้: คลิกขวาที่ไฟล์นี้ เลือก "Run as administrator"
REM ============================================================================

SET SERVICE_NAME=EastWaterBackend
SET APP_DIR=%~dp0

IF EXIST "%APP_DIR%nssm.exe" (
    echo Restarting %SERVICE_NAME% service...
    "%APP_DIR%nssm.exe" restart %SERVICE_NAME%
) ELSE (
    net stop %SERVICE_NAME%
    net start %SERVICE_NAME%
)

echo Service %SERVICE_NAME% restarted successfully.
pause

