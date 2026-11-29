#!/usr/bin/env bash
set -euo pipefail

# ============================================================================
# สคริปต์ถอนการติดตั้ง (Uninstall) EastWater Backend systemd service บน Linux
# วิธีใช้: sudo ./uninstall.sh
# ============================================================================

SERVICE_NAME="eastwater"

if [ "$EUID" -ne 0 ]; then
  echo "❌ กรุณารันด้วยสิทธิ์ root: sudo ./uninstall.sh"
  exit 1
fi

echo "🛑 กำลังหยุดและถอนการติดตั้ง ${SERVICE_NAME} service..."
systemctl stop "${SERVICE_NAME}" || true
systemctl disable "${SERVICE_NAME}" || true
rm -f "/etc/systemd/system/${SERVICE_NAME}.service"
systemctl daemon-reload

echo "✅ ถอนการติดตั้ง ${SERVICE_NAME} service เรียบร้อยแล้ว (ไฟล์ใน /opt/eastwater ยังถูกเก็บไว้)"

