---
id: 002
title: Scaffold Go API ตาม backend-module
status: todo
week: 1
estimate: 1d
risk: medium
depends_on: [001]
branch: chore/infra-scaffold-api
prd: [ADR-0001, BR-T]
---

## เป้าหมาย

`apps/api` รันได้ ต่อ DB ได้ มี Migration และ Pattern ของ Handler → Usecase → Repository ที่ Issue ต่อ ๆ ไปใช้ตามได้

## Scope

- [ ] `go mod init` และโครงสร้างตาม skill `backend-module` (cobra + fx + gin + gorm) รวม reference ทั้งหมดของ skill (ID, Migration, Response/Error, API Docs, DI)
- [ ] `infrastructure/config` อ่านค่าจาก `.env` และ `infrastructure/database` ต่อ Postgres
- [ ] ตั้ง Timezone ของแอปเป็น `Asia/Bangkok` จาก Config ไว้ที่เดียว พร้อม helper "วันนี้" (`shared/utils` หรือที่ skill กำหนด) ที่รับเวลาจาก Clock ที่ Inject ได้ เพื่อให้ Test ควบคุมเวลาได้
- [ ] `GET /health` ตรวจการเชื่อมต่อ DB
- [ ] รูปแบบ Response และ Error กลาง และ Swagger
- [ ] เพิ่ม `gofmt`/`go vet` ใน `lint-staged.config.js` และคำสั่ง `test:api`, `lint:api` ใน `package.json` ที่ root
- [ ] ลบ `apps/api/.gitkeep` (ถ้ามี) และอัปเดต `CLAUDE.md` ส่วน "คำสั่ง"

## Acceptance Criteria

- [ ] `go run ./cmd/app serve` แล้ว `GET /health` ได้ 200 เมื่อ DB ขึ้น และได้ Error ที่อ่านรู้เรื่องเมื่อ DB ไม่ขึ้น
- [ ] รัน Migration ขึ้นและลงได้
- [ ] `go test ./...` และ `go vet ./...` ผ่าน
- [ ] Commit ไฟล์ `.go` ที่ไม่ได้ gofmt แล้ว Hook จัดให้

## Test ที่ต้องมี

- [ ] Unit test ของ helper "วันนี้": เวลา 23:59 และ 00:00 ตามเวลาไทย และเวลา UTC ที่ข้ามวันเมื่อแปลงเป็นเวลาไทย
- [ ] Integration test ของ `/health`

## นอก Scope

- Auth และ Table ของ Feature ใด ๆ

## Notes
