# Tiny Habit Club

Web App ให้แฟนหรือเพื่อน (ไม่เกิน 30 คน) รวมกลุ่มเป็น Private Club เพื่อทำ Habit เดียวกันและ Check-in ทุกวัน

## เอกสารหลัก (อ่านก่อนลงมือ)

- [docs/README.md](docs/README.md): แผนที่เอกสาร บอกว่าอ่านอะไรเมื่อไร
- [docs/product/requirements.md](docs/product/requirements.md): PRD **แหล่งความจริงหลัก** ไฟล์ใหญ่ ให้ค้นด้วย heading หรือ ID (เช่น `US-6.1`, `BR-S`, `E16`) แทนการอ่านทั้งไฟล์ การตัดสินใจใหม่ `[C #n]` บันทึกที่ [docs/product/decision-history.md](docs/product/decision-history.md)
- [docs/product/mockups/](docs/product/mockups/): Mockup Look D
- [docs/how-we-work/definition-of-done.md](docs/how-we-work/definition-of-done.md): DoD ของ MVP จุดตรวจท้ายสัปดาห์ และจุดเสี่ยง
- [docs/technical-decisions/](docs/technical-decisions/): ADR การตัดสินใจทางเทคนิค ถ้าจะเปลี่ยนการตัดสินใจเดิม ให้เขียน ADR ใหม่ ไม่แก้ฉบับเก่า
- [tasks/](tasks/): งานที่ต้องทำ ไฟล์ละ 1 Task ดูความคืบหน้าราย Feature และ Story ที่ [docs/product/progress-board.md](docs/product/progress-board.md) (สร้างด้วย `pnpm tasks:board`) กติกาอยู่ที่ [tasks/README.md](tasks/README.md)

ถ้า Mockup กับ PRD ไม่ตรงกัน ให้ยึด PRD ถ้า PRD ไม่ชัด ให้ถามผู้ใช้ ห้ามเดาเอง

## Stack (ADR 0001)

| ส่วน      | ที่อยู่                            | เทคโนโลยี                                                                              |
| -------- | ------------------------------ | ------------------------------------------------------------------------------------- |
| Frontend | `apps/web`                     | React + Vite + TanStack Query + Tailwind (ตาม skill `frontend-module`)                |
| Backend  | `apps/api`                     | Go: cobra + fx + **go-banana** (`internal/engine`, `internal/repo`) + gorm — ADR 0003 |
| DB       | Docker Compose                 | PostgreSQL                                                                            |
| Storage  | `apps/api/third-party/storage` | S3 API: prod = AWS S3 · dev และ integration test = MinIO build จาก source (ADR 0002)  |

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

ทำตาม [docs/how-we-work/workflow.md](docs/how-we-work/workflow.md) ทุกครั้ง สรุปย่อ:

1. **วางแผน:** แจ้งแผน 5–10 บรรทัดก่อนลงมือ Task ที่มี `risk: high` ต้องรอผู้ใช้โอเคแผนก่อน และระบุว่าจะทำ Story ไหนเสร็จ (`covers:`) หรือบางส่วน (`touches:`)
2. **ลงมือ:** สร้าง Branch จาก `develop` ตั้งสถานะ `in-progress` Business Rule และ Edge Case (PRD Section 8–9) ให้**เขียน Test ที่ Fail ก่อน**
3. **ตรวจเอง:** รัน test, typecheck และ lint แล้วแนบผลจริง ติ๊ก AC ทีละข้อ · ใส่ `covers:` / `touches:` ใน Task · ฝั่ง frontend รัน `frontend-review` · จากนั้นตั้งสถานะ `review` แล้วบอกผู้ใช้ว่าลองอย่างไรและควรดูจุดไหน
4. **ผู้ใช้ตรวจ:** แก้ตาม Feedback ใน Branch เดิม
5. **Merge:** เมื่อผู้ใช้สั่งเท่านั้น `git merge --no-ff` เข้า `develop` ลบ Branch ตั้งสถานะ `done` แล้วรัน `pnpm tasks:board` เพื่ออัปเดตบอร์ด

กติกา: `in-progress` ได้ทีละ 1 Task · PRD ไม่ชัดและกระทบสิ่งที่ผู้ใช้เห็น → หยุดถาม · เป็นรายละเอียดทางเทคนิค → ตัดสินใจเองแล้วจดไว้ใน Notes · เจองานนอก Scope → สร้าง Task ใหม่ ห้ามทำแทรก

## go-banana (ADR 0003)

- **ก่อนเขียนโค้ด infra ใหม่ ให้ดู `banana list` ก่อน** ถ้ามี template อยู่แล้วให้ใช้ของทีม ไม่เขียนเอง
- ติดตั้งหรืออัปเดต template แล้วต้อง commit `apps/api/banana.yaml` และ pin version (`banana config set version <tag>`) เมื่อทีมมี tag
- **ไม่แก้ไฟล์ใน `internal/engine` และ `internal/repo`** เพราะ `banana update` จะดึงทับ ถ้าต้องเพิ่มพฤติกรรมให้เขียนไฟล์ของเราข้าง ๆ ถ้าจำเป็นต้องแก้ ให้จดไว้ใน Notes ของ Task และแจ้งทีม
- เมื่อ banana ขัดกับ skill `backend-module` (เช่นเรื่อง swaggo หรือชื่อโฟลเดอร์) **ให้ยึด ADR 0003**
- Route ทุกตัวต้องมี `.Doc(...)` (summary, tags, `In`/`Out`) เพราะเอกสาร API สร้างจากโค้ด ไม่ใช้ swaggo
- Handler ตอบผ่าน `shared/response` (`OK`, `Created`, `List`, `Fail`) ซึ่งห่อ envelope ของ banana และใช้ error code ภาษาไทยจาก `AppError`
- Auth ใช้ middleware ของเรา (`shared/middlewares`) ที่อ่าน httpOnly cookie และตรวจ session ทุก request ไม่ใช้ `Middleware` แบบ Bearer ของ `plugin-jwt` ส่วน usecase ออก token ผ่าน `TokenIssuer` (`infrastructure/token`)
- Repository ใช้ `repo.New[T]` สำหรับ CRUD ทั่วไป ใช้ `Query(ctx)` / `Conn(ctx)` สำหรับ query เฉพาะ และใช้ `db.InTx(ctx, ...)` สำหรับ transaction

## Git (ตาม skill `git-conventions`)

- Branch: `<type>/<module>-<short-task>` เช่น `feat/auth-signup` แยกจาก `develop` และ Merge กลับเข้า `develop` ห้าม commit ลง `main` หรือ `develop` ตรง ๆ
- Commit: `<type> : <module> :: <task>` เช่น `feat : auth :: add signup endpoint` ซึ่ง commitlint ตรวจให้อัตโนมัติ
- Commit หรือ push เฉพาะเมื่อผู้ใช้สั่งเท่านั้น

## คำสั่ง

```bash
pnpm install          # ติดตั้ง dependency ทั้ง workspace และตั้ง git hook
pnpm dev:web          # รัน frontend
pnpm test:web         # test frontend
pnpm lint:web
pnpm typecheck:web
pnpm test:e2e:web     # Playwright เฉพาะ Flow Real-time: ต้อง docker compose up ก่อน แล้วมันเปิด API (:18080, migrate ให้) และ Web (:15173) เอง
                      # ครั้งแรกติดตั้ง Browser: pnpm --filter web exec playwright install chromium
                      # ใช้ DB ตาม .env (DB_NAME) และทิ้งบัญชี E2E คงที่ (e2e-*@tiny-habit.test) ไว้ใน DB · Club ที่สร้างจะถูกลบเอง
```

```bash
cp .env.example .env        # ครั้งแรกครั้งเดียว
docker compose up -d --wait # Postgres (port 5433) + MinIO (9000, console 9001) ครั้งแรก build MinIO หลายนาที
docker compose down -v      # ล้างข้อมูลทั้งหมด
```

```bash
pnpm migrate:api up         # รัน migration ทั้งหมด (down = ถอย 1 ขั้น)
pnpm dev:api                # รัน API ที่ :8080 (docs ที่ /docs/scalar และ /docs/swagger)
pnpm test:api               # unit test
pnpm test:api:integration   # รวม test ที่ต่อ Postgres จริง (ต้อง docker compose up)
pnpm lint:api               # go vet + gofmt

# ผู้ดูแลรีเซ็ตรหัสผ่านให้ผู้ใช้ที่ลืม (US-12.1): พิมพ์รหัสชั่วคราวครั้งเดียว, Logout ทุก Session, บังคับตั้งรหัสใหม่หลัง Login
go -C apps/api run ./cmd/app admin reset-password --email <email>

# ทำงานใน apps/api
banana list                 # template ที่มีและที่ติดตั้งแล้ว
banana install <template>   # ติดตั้งแล้ว go mod tidy และ commit banana.yaml
banana update               # ดึง template ที่ติดตั้งแล้วตาม version ที่ pin ไว้
```

ฝั่ง API ใช้ `utils.Clock` (Inject ผ่าน fx) แทน `time.Now()` เสมอ และใช้ `utils.Today` / `utils.DateIn` กับ `cfg.Location` เพื่อหา "วันนี้"
