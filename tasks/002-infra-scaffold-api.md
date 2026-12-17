---
id: 002
title: Scaffold Go API ตาม backend-module
feature: infrastructure
kind: chore
status: done
week: 1
estimate: 1d
risk: medium
depends_on: [001]
branch: chore/infra-scaffold-api
prd: [ADR-0001, BR-T]
---

## เป้าหมาย

`apps/api` รันได้ ต่อ DB ได้ มี Migration และ Pattern ของ Handler → Usecase → Repository ที่ Task ต่อ ๆ ไปใช้ตามได้

## Scope

- [x] `go mod init` และโครงสร้างตาม skill `backend-module` (cobra + fx + gorm) บนฐาน go-banana (`banana install` ทุก template ของ `engine/*` และ `repo/*`, ADR 0003) รวม reference ของ skill (ID, Migration, DI)
- [x] `infrastructure/config` อ่านค่าจาก `.env` และ `infrastructure/database` ต่อ Postgres
- [x] ตั้ง Timezone ของแอปเป็น `Asia/Bangkok` จาก Config ไว้ที่เดียว พร้อม helper "วันนี้" (`shared/utils` หรือที่ skill กำหนด) ที่รับเวลาจาก Clock ที่ Inject ได้ เพื่อให้ Test ควบคุมเวลาได้
- [x] `GET /health` ตรวจการเชื่อมต่อ DB
- [x] รูปแบบ Response ตาม envelope ของ banana (`shared/response`), Error กลาง (`shared/error`) และเอกสาร API จาก `.Doc(...)` (`plugin-docs`)
- [x] เพิ่ม `gofmt`/`go vet` ใน `lint-staged.config.js` และคำสั่ง `test:api`, `lint:api` ใน `package.json` ที่ root
- [x] ลบ `apps/api/.gitkeep` (ถ้ามี) และอัปเดต `CLAUDE.md` ส่วน "คำสั่ง"

## Acceptance Criteria

- [x] `go run ./cmd/app serve` แล้ว `GET /health` ได้ 200 เมื่อ DB ขึ้น และได้ Error ที่อ่านรู้เรื่องเมื่อ DB ไม่ขึ้น
- [x] รัน Migration ขึ้นและลงได้
- [x] `go test ./...` และ `go vet ./...` ผ่าน
- [x] Commit ไฟล์ `.go` ที่ไม่ได้ gofmt แล้ว Hook จัดให้

## Test ที่ต้องมี

- [x] Unit test ของ helper "วันนี้": เวลา 23:59 และ 00:00 ตามเวลาไทย และเวลา UTC ที่ข้ามวันเมื่อแปลงเป็นเวลาไทย
- [x] Integration test ของ `/health`

## นอก Scope

- Auth และ Table ของ Feature ใด ๆ

## Notes

**แผน:** ติดตั้ง template ของ go-banana แล้ววางโครงตาม `backend-module` ครบทุกชั้น, health เป็นตัวอย่าง vertical (router → handler → usecase → repository), migration แบบ embed ใน binary, คำสั่ง `serve` และ `migrate` ผ่าน cobra

**ผลตรวจ (พ. 2 ธ.ค. 2569):**

- `go build ./...`, `go vet ./...`, `pnpm lint:api` ผ่าน
- `pnpm test:api` → handler ok, utils ok
- `pnpm test:api:integration` (Postgres จริง) → handler ok, repository ok, utils ok
- `migrate up` → มี `citext` และ `schema_migrations` = `20261202000000` · `migrate down` → `citext` หายไป · `migrate up` อีกครั้งผ่าน
- `GET /health`: DB ขึ้น → `200 {"apiVersion":"1.0.0","data":{"item":{"status":"ok","database":"ok"}}}` · หยุด Postgres → `503 DB_UNAVAILABLE "เชื่อมต่อฐานข้อมูลไม่ได้"` (ไม่ส่งรายละเอียด error ภายในออกไป) · เปิด Postgres กลับ → `200` โดยไม่ต้อง restart API
- `GET /docs/scalar` → 200 และ `/docs/openapi.json` → spec · route ที่ไม่มีอยู่ → `404 ENDPOINT_NOT_FOUND`
- Hook: ทดลอง commit ไฟล์ `.go` ที่จัดรูปแบบผิดแล้ว gofmt จัดให้อัตโนมัติ

**การตัดสินใจระหว่างทำ:**

- Module path `tiny-habit-club/api` (ยังไม่มี remote) เปลี่ยนได้ทีหลังด้วยการแก้ `go.mod` และ import
- Public ID ใช้ ULID ผ่าน `github.com/oklog/ulid/v2` (ติดตั้งไว้แล้ว ใช้ครั้งแรกใน 004) ชื่อฟิลด์จะเป็น `PublicID` ตาม id-decision
- Migration ตั้งชื่อแบบ `YYYYMMDDHHMMSS` ตาม migration-decision และ embed เข้า binary
- Migration แรกเปิด extension `citext` ไว้ใช้กับ Email แบบไม่สนตัวพิมพ์ (US-1.1 AC2)
- ถ้า DB ล่มตอน start API ยังขึ้นได้ (`DisableAutomaticPing`) แล้วให้ `/health` เป็นตัวบอก แทนที่จะ crash วน
- Server ใช้ `Engine.Serve` ของ `plugin-graceful` ผ่าน fx lifecycle โดยตั้ง `WriteTimeout: -1` (ไม่มี timeout) เพราะ SSE และ WebSocket ต้องเปิดค้างนาน
- `repo/plugin-postgres` มี bug เข้ารหัส `TimeZone` เป็น `Asia%2FBangkok` จึงไม่ส่ง `TimeZone` (แอปไม่พึ่ง timezone ของ DB session) และควรแจ้งทีมผู้ดูแล go-banana
- Config หา `.env` จากโฟลเดอร์ปัจจุบันขึ้นไปจนเจอ (เพราะ test รันในโฟลเดอร์ของ package)
- Integration test แยกด้วย build tag `integration` เพื่อให้ `pnpm test:api` รันได้โดยไม่ต้องมี Docker

**จุดที่ควรรีวิว:** `cmd/app/serve.go` (การ wire ด้วย fx), `shared/utils/clock.go` (Clock ที่ทุก Business Rule จะใช้), `shared/response` กับ `shared/error` (ตัวช่วยบน envelope ของ banana ที่ทุก endpoint จะใช้) และ `infrastructure/httpserver`
