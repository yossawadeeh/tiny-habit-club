# ADR 0003: ใช้ go-banana เป็นฐานของ Backend

- **สถานะ:** Accepted
- **วันที่:** พ. 2 ธ.ค. 2569
- **เกี่ยวข้องกับ:** [ADR 0001](0001-tech-stack.md) ข้อ Backend

## บริบท

ทีมกำหนดให้ใช้ **go-banana** (`banana` CLI, source: `gitlab.deeploytech.co/deeploy/deeploy-lab/be-tools/go-banana`) เป็นมาตรฐานของ Backend โดยใช้ **ทุก template ที่ทีมมี** banana คัดลอกโค้ดเข้าโปรเจกต์ (ไม่ใช่ import) แล้วบันทึกสิ่งที่ติดตั้งไว้ใน `banana.yaml`

## การตัดสินใจ

1. **ติดตั้งทุก template** ที่ path ตั้งต้นของ banana ใน `apps/api`:

| Template | ใช้ทำอะไรในโปรเจกต์นี้ |
|---|---|
| `repo/base` | `repo.DB`, `Repository[T]` และ transaction ผ่าน context (`InTx`) ส่วน query เฉพาะ (`FOR UPDATE`, `RETURNING`, join) ใช้ `Query(ctx)` / `Conn(ctx)` |
| `repo/plugin-postgres` | เปิด connection ด้วย `OpenPostgres` (migration ใช้ golang-migrate) |
| `repo/plugin-pagination` | ใช้กับ Activity Feed และ Chat (F9/F10) |
| `engine/base` | `*engine.Context`, envelope มาตรฐาน และ OpenAPI จากโค้ด (`route.Doc(...)`) |
| `engine/plugin-docs` | Scalar และ Swagger UI จาก spec ที่สร้างจากโค้ด |
| `engine/plugin-logger` | zap + request logging |
| `engine/plugin-graceful` | `Engine.Serve(ctx, ...)` ปิด server แบบนุ่มนวล โดย fx เป็นคนเรียกและส่ง context ให้ |
| `engine/plugin-jwt` | `engine.JWT` ออกและตรวจ token (HS512) |
| `engine/plugin-cors` | เปิดใช้เมื่อ Web กับ API อยู่คนละ origin (`CORS_ORIGINS`) |
| `engine/plugin-maintenance` | โหมดปิดปรับปรุง (`MODE=maintenance`) |

2. **Pin version ของ template** ด้วย `banana config set version <tag>` และ commit `banana.yaml` ทุกครั้ง ตอนนี้ทีมยังไม่มี tag จึงใช้ `main`
3. **ไม่แก้ไฟล์ของ template ถ้าไม่จำเป็น** เพราะ `banana update` จะดึงทับ ถ้าต้องเพิ่มพฤติกรรม ให้เขียนไฟล์ของเราเองข้าง ๆ (เช่น middleware อ่าน cookie) ถ้าจำเป็นต้องแก้ไฟล์ template ให้จดไว้ใน Notes ของ Issue และแจ้งทีม

## ข้อที่ปรับให้เข้ากับข้อบังคับของโปรเจกต์

| เรื่อง | banana ตั้งต้น | โปรเจกต์นี้ | เหตุผล |
|---|---|---|---|
| ที่อยู่ของ token | `Authorization: Bearer` | **httpOnly cookie** | `frontend-module` บังคับ cookie สำหรับ Vite SPA และ token ห้ามอยู่ใน JS |
| การตรวจสิทธิ์ | ตรวจลายเซ็น + อายุของ JWT | **ตรวจ JWT แล้วตรวจแถว session ทุก Request** ด้วย middleware ของเราใน `shared/middlewares` | Logout และเปลี่ยนรหัสผ่านต้องมีผลทันที (US-1.2 AC4, US-1.3 AC2) |
| Claims ของ JWT | `sub` = user ID, มี `role` | **`sub` = session public ID** และ `role` = ค่าตั้งต้น | Claims ของ template ไม่มีช่อง session จึงใช้ `sub` แทน แล้วหา user ผ่าน session |
| Usecase ห้ามรู้จัก HTTP | `engine.JWT` อยู่ใน package ที่ import gin | Usecase เรียกผ่าน interface `TokenIssuer` และ adapter ใน `infrastructure/token` ใช้ `engine.JWT` | Layering ของ `backend-module` (usecase ไม่ import gin) |
| Error code | ชุดกลาง (`BAD_REQUEST`, `NOT_FOUND` ฯลฯ) | code เฉพาะ (`EMAIL_TAKEN`, `CLUB_FULL` ฯลฯ) ผ่าน `shared/response.Fail` → `c.Fail(status, code, message)` | Web แสดงข้อความตาม code และ PRD กำหนดข้อความเฉพาะ ส่วน code กลางใช้กับ 404/405 ของ route และ 503 ของ maintenance |
| ข้อความ error | ภาษาอังกฤษจาก `err.Error()` (`BadRequest`, `BindOrFail`) | ข้อความภาษาไทยจาก `AppError` | UI ภาษาไทยเท่านั้น |
| Write timeout | 10 วินาที | `WriteTimeout: -1` (ไม่มี) และ `ReadTimeout` 30 วินาที | SSE/WebSocket ต้องเปิดค้างนาน และการอัปโหลดรูปบนเน็ตมือถือ |

## รูปแบบ Response

```json
// สำเร็จ: ข้อมูลชิ้นเดียว
{ "apiVersion": "1.0.0", "data": { "item": { "id": "...", "name": "..." } } }
// สำเร็จ: รายการ
{ "apiVersion": "1.0.0", "data": { "items": [ ... ], "pagination": { ... } } }
// ผิดพลาด
{ "apiVersion": "1.0.0", "error": { "code": "CLUB_FULL", "message": "Club นี้เต็มแล้ว" } }
```

Handler ตอบผ่าน `shared/response` (`OK`, `Created`, `List`, `Fail`) ซึ่งเป็นตัวช่วยบาง ๆ บน envelope ของ banana ส่วนฝั่ง Web อ่านผ่าน `src/service/envelope.ts`

## ผลที่ตามมา

- เอกสาร API สร้างจาก `.Doc(...)` ของทุก route (ไม่ใช้ swaggo) และอยู่ที่ `/docs/scalar`, `/docs/swagger` และ `/docs/openapi.json` (ปิดได้ด้วย `API_DOCS=off`)
- Logger ทั้งระบบใช้ zap
- Test ของ usecase ใช้ `TokenIssuer` ปลอมที่อิงนาฬิกาของ test เพราะ `engine.JWT` อ่าน `time.Now` ตรง ๆ ส่วน adapter ตัวจริงมี Test แยกใน `infrastructure/token`
- Logout ระบุ session จาก access token ที่ยังใช้ได้ หรือจาก refresh cookie (ส่งไป `/api/auth/*` เสมอ) จึง logout ได้แม้ access token หมดอายุ
- skill `backend-module` ยังเขียนว่าใช้ swaggo ในโปรเจกต์นี้ **ยึด ADR นี้ก่อนเมื่อขัดกัน** และควรแจ้งทีมให้อัปเดต skill
- `internal/repo` (template ของ banana) **ไม่ได้มาแทน** `internal/repository` แต่เป็นฐานให้: `internal/repository` ยังเป็นชั้นของเราตาม skill `backend-module` (`{feature}.repository.go` + `{feature}.implem.go`) และข้างในเรียก `repo.New[T]`, `Query(ctx)` / `Conn(ctx)` และ `InTx` แทนการเรียก gorm ตรง ๆ (ชี้แจงเพิ่ม อา. 13 ธ.ค. 2569 การตัดสินใจไม่เปลี่ยน)
- **bug ที่พบใน `repo/plugin-postgres`:** `DSN()` เข้ารหัส `TimeZone` เป็น `Asia%2FBangkok` ซึ่ง Postgres ไม่รู้จัก จึงไม่ส่ง `TimeZone` (แอปไม่พึ่ง timezone ของ DB session เพราะ `timestamptz` เป็นเวลาสัมบูรณ์ และคอลัมน์ `DATE` เทียบกับวันที่ที่คำนวณด้วย `cfg.Location` เสมอ) และควรแจ้งทีมผู้ดูแล go-banana
