#!/usr/bin/env bash
set -euo pipefail

# ============================================================================
# สคริปต์ติดตั้ง EastWater Backend เป็น systemd service บน Linux (Ubuntu/CentOS/RHEL)
# วิธีใช้: sudo ./install.sh
# ============================================================================

SERVICE_NAME="eastwater"
INSTALL_DIR="/opt/eastwater"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [ "$EUID" -ne 0 ]; then
  echo "❌ กรุณารันด้วยสิทธิ์ root: sudo ./install.sh"
  exit 1
fi

echo "🚀 กำลังติดตั้ง EastWater Backend ไปที่ ${INSTALL_DIR}..."
mkdir -p "${INSTALL_DIR}"

# คัดลอกไฟล์ Binary
if [ -f "${SCRIPT_DIR}/eastwater-server-linux" ]; then
  cp -f "${SCRIPT_DIR}/eastwater-server-linux" "${INSTALL_DIR}/eastwater-server-linux"
elif [ -f "${SCRIPT_DIR}/../../bin/eastwater-server-linux" ]; then
  cp -f "${SCRIPT_DIR}/../../bin/eastwater-server-linux" "${INSTALL_DIR}/eastwater-server-linux"
else
  echo "❌ ไม่พบไฟล์ eastwater-server-linux กรุณารัน make build-linux ก่อน"
  exit 1
fi

chmod +x "${INSTALL_DIR}/eastwater-server-linux"

# คัดลอกไฟล์ .env (ถ้ายังไม่มีใน /opt/eastwater)
if [ ! -f "${INSTALL_DIR}/.env" ]; then
  if [ -f "${SCRIPT_DIR}/.env" ]; then
    cp "${SCRIPT_DIR}/.env" "${INSTALL_DIR}/.env"
  elif [ -f "${SCRIPT_DIR}/../../.env" ]; then
    cp "${SCRIPT_DIR}/../../.env" "${INSTALL_DIR}/.env"
  elif [ -f "${SCRIPT_DIR}/../../.env.example" ]; then
    cp "${SCRIPT_DIR}/../../.env.example" "${INSTALL_DIR}/.env"
  fi
  echo "📝 สร้างไฟล์ config ที่ ${INSTALL_DIR}/.env"
else
  echo "ℹ️ พบไฟล์ ${INSTALL_DIR}/.env อยู่แล้ว (ข้ามการเขียนทับ)"
fi

# ติดตั้งไฟล์ systemd service
cp -f "${SCRIPT_DIR}/eastwater.service" "/etc/systemd/system/${SERVICE_NAME}.service"

systemctl daemon-reload
systemctl enable "${SERVICE_NAME}"
systemctl restart "${SERVICE_NAME}"

echo "✅ ติดตั้งและรัน ${SERVICE_NAME} service สำเร็จ!"
echo "--------------------------------------------------------"
echo "เช็กสถานะ:  sudo systemctl status ${SERVICE_NAME}"
echo "ดู Logs:    sudo journalctl -u ${SERVICE_NAME} -f"
echo "แก้ Config: sudo nano ${INSTALL_DIR}/.env && sudo systemctl restart ${SERVICE_NAME}"

