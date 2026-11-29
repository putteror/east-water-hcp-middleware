#!/usr/bin/env bash
set -euo pipefail

# ============================================================================
# สคริปต์ Build และจัดชุดไฟล์พร้อมนำไปติดตั้งหน้างาน (Release Package)
# ผลลัพธ์จะอยู่ที่โฟลเดอร์ dist/windows และ dist/linux
# ============================================================================

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
DIST_DIR="${APP_DIR}/dist"

cd "${APP_DIR}"

echo "🧹 ล้างโฟลเดอร์ dist เดิม..."
rm -rf "${DIST_DIR}"
mkdir -p "${DIST_DIR}/windows" "${DIST_DIR}/linux"

echo "🔨 [1/2] กำลัง Build Binary สำหรับ Windows (amd64)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o "${DIST_DIR}/windows/eastwater-server.exe" cmd/app/main.go
cp -f deploy/windows/*.bat "${DIST_DIR}/windows/"
if [ -f .env ]; then
  cp -f .env "${DIST_DIR}/windows/.env"
else
  cp -f .env.example "${DIST_DIR}/windows/.env"
fi

echo "🔨 [2/2] กำลัง Build Binary สำหรับ Linux (amd64)..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o "${DIST_DIR}/linux/eastwater-server-linux" cmd/app/main.go
cp -f deploy/linux/eastwater.service "${DIST_DIR}/linux/"
cp -f deploy/linux/install.sh "${DIST_DIR}/linux/"
cp -f deploy/linux/uninstall.sh "${DIST_DIR}/linux/"
chmod +x "${DIST_DIR}/linux/eastwater-server-linux" "${DIST_DIR}/linux/install.sh" "${DIST_DIR}/linux/uninstall.sh"
if [ -f .env ]; then
  cp -f .env "${DIST_DIR}/linux/.env"
else
  cp -f .env.example "${DIST_DIR}/linux/.env"
fi

echo ""
echo "✅ สร้างชุดไฟล์ติดตั้ง (Release Packages) สำเร็จ!"
echo "📂 สำหรับ Windows Server: ${DIST_DIR}/windows/"
echo "📂 สำหรับ Linux Server:   ${DIST_DIR}/linux/"

