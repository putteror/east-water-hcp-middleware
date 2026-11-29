# คู่มือการ Deploy แบบ Binary (Windows & Linux)

โฟลเดอร์ `deploy/` รวบรวมสคริปต์สำหรับคอมไพล์และนำระบบ **East Water - VMS to HikCentral Integration Gateway** ไปติดตั้งบนเครื่องเซิร์ฟเวอร์หน้างานโดยไม่ต้องใช้ Docker

---

## 📦 1. การสร้างชุดไฟล์พร้อมติดตั้ง (ทำที่เครื่องพัฒนา)

รันคำสั่งจากโฟลเดอร์ `App/`:

```bash
make package
# หรือรัน ./deploy/build-release.sh
```

ระบบจะสร้างโฟลเดอร์ `dist/` แยกตามระบบปฏิบัติการ พร้อมนำไปก๊อปปี้ลงเครื่องหน้างานได้ทันที:
- **`dist/windows/`** — มีไฟล์ `eastwater-server.exe`, `.env`, และไฟล์ `.bat` สำหรับรัน/ติดตั้งเป็น Windows Service
- **`dist/linux/`** — มีไฟล์ `eastwater-server-linux`, `.env`, `eastwater.service`, และ `install.sh` / `uninstall.sh`

---

## 🪟 2. วิธีติดตั้งบน Windows Server

1. ก๊อปปี้โฟลเดอร์ `dist/windows/` ไปวางที่เครื่องเซิร์ฟเวอร์ เช่น `C:\EastWater\`
2. แก้ไขค่าในไฟล์ `C:\EastWater\.env` ให้ตรงกับ IP/Key ของ HikCentral หน้างาน
3. **ทดสอบรันก่อน:** ดับเบิลคลิกไฟล์ `run.bat` แล้วลองเปิดเบราว์เซอร์เข้า `http://localhost:5555/health` (หรือตาม `PORT` ใน `.env`)
4. **ติดตั้งเป็น Windows Service (ให้รันอัตโนมัติเมื่อเปิดเครื่อง):**
   - ดาวน์โหลด `nssm.exe` (64-bit) จาก [nssm.cc](https://nssm.cc/download) มาวางไว้ใน `C:\EastWater\nssm.exe`
   - คลิกขวาที่ไฟล์ `install-service.bat` เลือก **Run as administrator**
   - เมื่อต้องการรีสตาร์ทหลังแก้ `.env` ให้คลิกขวา `restart-service.bat` -> **Run as administrator**
   - เมื่อต้องการถอนการติดตั้ง ให้คลิกขวา `uninstall-service.bat` -> **Run as administrator**

---

## 🐧 3. วิธีติดตั้งบน Linux Server (Ubuntu / Debian / CentOS / RHEL)

1. อัปโหลดโฟลเดอร์ `dist/linux/` ไปยังเครื่องเซิร์ฟเวอร์
2. เข้าไปยังโฟลเดอร์นั้นแล้วรันสคริปต์ติดตั้ง:
   ```bash
   cd linux
   sudo ./install.sh
   ```
   *(สคริปต์จะคัดลอกไฟล์ไปไว้ที่ `/opt/eastwater` และสร้าง `systemd` service ชื่อ `eastwater` พร้อมเปิดใช้งานอัตโนมัติ)*

3. **คำสั่งจัดการ Service บน Linux:**
   ```bash
   # เช็กสถานะการทำงาน
   sudo systemctl status eastwater

   # ดู Log แบบ Real-time
   sudo journalctl -u eastwater -f

   # แก้ไขไฟล์ .env แล้วรีสตาร์ท
   sudo nano /opt/eastwater/.env
   sudo systemctl restart eastwater

   # ถอนการติดตั้ง Service
   sudo ./uninstall.sh
   ```

