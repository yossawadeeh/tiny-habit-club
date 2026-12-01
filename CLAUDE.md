# Tiny Habit Club

Web App ให้แฟนหรือเพื่อน (ไม่เกิน 30 คน) รวมกลุ่มเป็น Private Club เพื่อทำ Habit เดียวกันและ Check-in ทุกวัน

## เอกสารหลัก (อ่านก่อนลงมือ)

- [docs/tiny-habit-club-prd.md](docs/tiny-habit-club-prd.md): **แหล่งความจริงหลัก** ไฟล์ใหญ่ ให้ค้นด้วย heading หรือ ID (เช่น `US-6.1`, `BR-S`, `E16`) แทนการอ่านทั้งไฟล์
- [docs/tiny-habit-club-handoff.md](docs/tiny-habit-club-handoff.md): ลำดับงาน จุดเสี่ยง และ Definition of Done
- [docs/adr/](docs/adr/): การตัดสินใจทางเทคนิค ถ้าจะเปลี่ยนการตัดสินใจเดิม ให้เขียน ADR ใหม่ ไม่แก้ฉบับเก่า
- [issues/](issues/): งานที่ต้องทำ ดูวิธีใช้ที่ [issues/README.md](issues/README.md)

ถ้า Mockup กับ PRD ไม่ตรงกัน ให้ยึด PRD ถ้า PRD ไม่ชัด ให้ถามผู้ใช้ ห้ามเดาเอง

## Stack (ADR 0001)

| ส่วน      | ที่อยู่                            | เทคโนโลยี                                                               |
| -------- | ------------------------------ | ---------------------------------------------------------------------- |
| Frontend | `apps/web`                     | React + Vite + TanStack Query + Tailwind (ตาม skill `frontend-module`) |
| Backend  | `apps/api`                     | Go: cobra + fx + gin + gorm (ตาม skill `backend-module`)               |
| DB       | Docker Compose                 | PostgreSQL                                                             |
| Storage  | `apps/api/third-party/storage` | S3 API: dev/test ใช้ MinIO, prod ใช้ AWS S3                              |

## ข้อบังคับที่ห้ามพลาด

- **เวลา:** ใช้ Timezone `Asia/Bangkok` ทั้งระบบ (BR-T) ห้ามคำนวณ "วันนี้" จากเวลาของ Client
- **ห้ามตัด** F1 (Auth), F9 (SSE) และ F10 (WebSocket) ไม่ว่ากรณีใด
- **ตรวจสิทธิ์ฝั่ง Server ทุก Request และทุก Real-time Connection** ห้ามเชื่อ Club ID หรือ User ID ที่ Client ส่งมาโดยไม่ตรวจ
- **Real-time เป็นแค่ช่องทางแจ้งการเปลี่ยนแปลง** ข้อมูลหลัง Refresh ต้องตรงกับที่เห็นผ่าน Real-time เสมอ
- **Check-in พร้อมรูปต้องสำเร็จทั้งหมดหรือไม่สำเร็จเลย** (ดูวิธีใน ADR 0001)
- **รูปเห็นได้เฉพาะสมาชิก:** Bucket เป็น Private และใช้ Presigned URL อายุสั้นเท่านั้น
- **UI ภาษาไทยเท่านั้น** รูปแบบวันที่และเวลาตาม PRD Section 7.3 (เช่น "พ. 25 พ.ย. 2569", "ทำแล้ว เมื่อ 06:58 น.")
- ไม่ส่ง Email ใน MVP ([C #11])

## วิธีทำงาน

1. ทำทีละ Issue จาก `issues/` โดยแต่ละ Issue เป็น Vertical Slice (DB ถึง UI)
2. Business Rule (BR-G, BR-S, BR-C, Permission) และ Edge Case ใน PRD Section 9: **เขียน Test ก่อนเขียนโค้ด**
3. ก่อนบอกว่าเสร็จ ต้องรัน test, typecheck และ lint แล้วแสดงผลจริง
4. อัปเดตสถานะใน Issue ทุกครั้งที่เริ่มงานหรือทำเสร็จ

## Git (ตาม skill `git-conventions`)

- Branch: `<type>/<module>-<short-task>` เช่น `feat/auth-signup` แยกจาก `main` ห้าม commit ลง `main` ตรง ๆ (ยกเว้น commit แรกตอนตั้ง repo)
- Commit: `<type> : <module> :: <task>` เช่น `feat : auth :: add signup endpoint` ซึ่ง commitlint ตรวจให้อัตโนมัติ
- Commit หรือ push เฉพาะเมื่อผู้ใช้สั่งเท่านั้น

## คำสั่ง

```bash
pnpm install          # ติดตั้ง dependency ทั้ง workspace และตั้ง git hook
pnpm dev:web          # รัน frontend
pnpm test:web         # test frontend
pnpm lint:web
pnpm typecheck:web
```

คำสั่งของ `apps/api` และ Docker Compose จะเพิ่มเมื่อ scaffold เสร็จ
