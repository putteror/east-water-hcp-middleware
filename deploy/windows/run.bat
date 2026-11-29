@echo off
REM รันโปรแกรมแบบหน้าต่าง Console ปกติสำหรับทดสอบหน้างาน
cd /d "%~dp0"
echo Starting East Water Backend Server...
eastwater-server.exe
pause

