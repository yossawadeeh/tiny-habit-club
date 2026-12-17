---
id: 013
title: Check-in พร้อมรูป (ทั้งหมดหรือไม่มีเลย) และรูปเห็นเฉพาะสมาชิก
feature: check-in
kind: story
touches: ["US-6.1 ขาดป้ายเกินเป้า ✨ (AC3) ดู Task 035"]
status: done
week: 2
estimate: 1d
risk: high # high = รอผู้ใช้โอเคแผนก่อนลงมือ
depends_on: [012, 017]
branch: feat/checkin-photo
prd: [US-6.1, BR-L, E15, E18, E19, E20, E21, ADR-0001]
---

## เป้าหมาย

แนบรูป 1 รูปตอน Check-in ได้ โดย Check-in กับรูปสำเร็จพร้อมกันหรือไม่สำเร็จเลย (จุดเสี่ยงข้อ 2 ใน Handoff) และรูปเปิดได้เฉพาะสมาชิก

## Scope

- [x] ~~Multipart request เดียว~~ (เปลี่ยนตาม ADR 0004) `POST /api/files`: ตรวจรูป → Put object → บันทึกแถว `files` (ถ้า DB ล้มเหลวลบ object ทิ้ง) แล้วคืน `id` · Check-in ส่ง `fileId` แล้วผูกไฟล์ใน transaction เดียวกับการสร้าง Check-in
- [x] ตรวจชนิดจากเนื้อไฟล์ (JPG, PNG, WebP · HEIC ให้ Browser แปลงเป็น JPEG), ≤ 5 MB, ย่อด้านยาว ≤ 1,280 px, ลบ EXIF/GPS (AC1.2)
- [x] Rate limit 30 ครั้งต่อวันต่อคน รวมการลองใหม่ (BR-L)
- [x] วันที่ของ Check-in = เวลาที่ **เริ่ม** request (E19)
- [x] รูปเปิดผ่าน `GET /api/clubs/:clubId/check-ins/:checkInId/photo` ที่ตรวจสมาชิก active ทุกครั้ง แล้ว redirect ไป Presigned URL อายุ 60 วินาที (AC1.6, E20 · ผู้ใช้ตัดสินในคำถาม week 3 ข้อ 6)
- [x] ยกเลิก Check-in แล้วลบรูปถาวร (US-6.3 AC2)
- [x] UI: เลือกรูป/ถ่ายรูปใน bottom sheet, แสดงตัวอย่าง, ลบรูปก่อนส่ง, ข้อความ "📍 ระบบลบข้อมูลตำแหน่ง (GPS) ออกจากรูปก่อนแชร์", Thumbnail และดูรูปเต็ม (AC1.7, PRD 6.2)
- [x] อัปโหลดไม่สำเร็จ: ให้เลือก "ลองใหม่" หรือ "Check-in โดยไม่มีรูป" และการลองใหม่ไม่สร้างซ้ำ (AC1.5, E18)

## Acceptance Criteria

- [x] US-6.1 AC1 (รูป), AC1.2, AC1.5, AC1.6 · E15, E18, E19, E20
- [ ] US-6.1 AC1.7: ทำแล้วเฉพาะ Thumbnail + ดูรูปเต็มของ Check-in ตัวเอง · ส่วน "สถานะวันนี้" ย้ายไป 015 และ Activity Feed อยู่ใน 021 (จาก Review)
- [x] ไม่มีกรณีที่มี Check-in แต่รูปหาย หรือมีรูปค้างใน Storage โดยไม่มี Check-in (ยกเว้น orphan ที่ log ไว้)

## Test ที่ต้องมี

- [x] Unit (Storage ปลอม): DB ล้มเหลวหลัง Put → object ถูกลบ และไม่มีแถว Check-in
- [x] Unit: ไฟล์ .jpg ปลอม, 5 MB ผ่าน / เกินไม่ผ่าน, รูป 4000×3000 → ด้านยาว 1,280, EXIF ถูกลบ
- [x] Integration (MinIO ตาม Task 017): อัปโหลดครบวงจร และคนนอก Club / คนที่ออกไปแล้วขอ URL ไม่ได้
- [x] Rate limit ครั้งที่ 31 ของวันถูกปฏิเสธ

## นอก Scope

- หลายรูป (Could Have) · Cleanup job สำหรับ orphan (แยก Task ภายหลัง)

## Notes

- **ต้องตัดสินใจในแผน:** HEIC ถอดรหัสใน Go ต้องใช้ library ที่พึ่ง cgo/libheif (ทำให้ build ยากขึ้น) ทางเลือกคือให้ Browser แปลงเป็น JPEG ก่อนส่ง (iOS Safari แปลงให้เองเมื่อ `accept` ไม่ระบุ HEIC) แล้ว Server รับแค่ JPG/PNG/WebP
- ~~ตอนรันแอปใน Dev ยังต้องรอ Storage ตาม ADR 0002 (Test ใช้ `gofakes3` ได้)~~ ใช้ MinIO แล้ว (Task 017)

**แผน (ผู้ใช้โอเค อา. 13 ธ.ค. 2569):**

- แยกเส้นอัปโหลด `POST /api/files` (ผู้ใช้เสนอ) บันทึกตาราง `files` แล้ว Check-in ส่ง `fileId` (ไม่ใช่ `photoId`) · เขียน ADR 0004 แทน ADR 0001 ข้อ "Multipart request เดียว"
- Server ตรวจ `fileId`: ต้องเป็นไฟล์ของคนที่ส่ง, ใช้เพื่อ Check-in และยังไม่ถูกใช้
- Rate limit 30 ครั้งต่อวันตามวันเวลาไทย นับตั้งแต่ก่อนตรวจไฟล์ (รวมการลองใหม่)
- กดซ้ำวันเดิมได้ Check-in เดิม (ผู้ใช้เลือกยึด PRD ไม่ทับรูป) ไฟล์ใหม่ที่ไม่ได้ใช้ถูกลบทิ้ง
- HEIC: Browser แปลงเป็น JPEG ก่อนส่ง (`accept` ไม่ระบุ HEIC) Server รับ JPG, PNG, WebP
- เก็บรูปเดียว (ด้านยาวไม่เกิน 1,280 px) ใช้เป็น Thumbnail ด้วย
- ไฟล์ที่อัปโหลดแล้วไม่ได้ใช้ (ปิด modal) เป็น orphan รอ cleanup job ภายหลัง

**ผลการทำ (อา. 13 ธ.ค. 2569):**

- ADR 0004 แทน ADR 0001 ข้อ "Multipart request เดียว" · ตาราง `files` (migration `20261213020000`) และ `check_ins.file_id UNIQUE`
- `POST /api/files` (`purpose=checkin`) → `FileUsecase.Upload`: นับ rate limit ก่อน (ตามวันไทย, รวมไฟล์ที่ไม่ผ่าน) → `ProcessCheckInPhoto` (หมุนตาม EXIF orientation, ด้านยาว ≤ 1,280, JPEG q82 ไม่มี EXIF) → Put → แถว `files` (ล้มเหลว = ลบ object)
- Check-in รับ `fileId`: ต้องเป็นของตัวเอง, purpose checkin, ยังไม่ถูกใช้ ไม่งั้น `CHECKIN_FILE_INVALID` · กดซ้ำได้ Check-in เดิม และไฟล์ใหม่ถูกลบ · ส่ง `fileId` เดิมซ้ำ (response หาย) ได้ Check-in เดิมคืน ไม่ error
- ยกเลิก: ลบ `check_ins` + `files` ใน transaction เดียว แล้วลบ object (ล้มเหลว = log `orphan storage object`)
- `GET .../check-ins/:id/photo` → 302 ไป presigned 60 วินาที + `Cache-Control: no-store` · `hasPhoto` ใน `CheckInResponse` (รวม `myCheckIn` ของ Club)
- Web: `PhotoPicker` + `usePhotoAttachment` (อัปโหลดทันทีที่เลือก, ตรวจ 5 MB ฝั่ง client ก่อน, ปุ่ม Check-in ปิดระหว่างอัปโหลด/ล้มเหลว, คำตอบช้าของรูปที่ลบไปแล้วถูกทิ้ง, revoke object URL) · ล้มเหลวแบบเครือข่าย/5xx = "ลองใหม่", 4xx/429 = ข้อความจาก Server + "เลือกรูปอื่น" · ทั้งสองแบบมี "ไม่ใส่รูป" · Thumbnail ใน `CheckInControl` และ `PhotoViewer` (✕, Esc, กดพื้นหลัง → เพิ่ม `closeOnBackdrop` ใน `Dialog` ใช้เฉพาะ viewer)
- ตัดสินใจเองทางเทคนิค: ข้อความ error `PHOTO_TYPE` บอกแค่ JPG/PNG/WebP (HEIC ถูกแปลงก่อนถึง Server) · upload timeout 60 วินาที · URL รูปสร้างจาก API baseURL ไม่เก็บ presigned URL ไว้ใน cache ของ TanStack Query · รูปเดียวกันโหลดใหม่ทุกครั้งที่ render เพราะลายเซ็นเปลี่ยน (ยอมรับใน MVP)

**ผลตรวจ:**

- Test ที่เขียนก่อนและเห็น fail: usecase 9 test (upload, rate limit 30/วัน + ข้ามเที่ยงคืนไทย, DB ล้มเหลวหลัง Put, ไฟล์คนอื่น/ใช้แล้ว, กดซ้ำ, ยกเลิกลบรูป, สมาชิก/คนนอก/คนที่ออกแล้ว) · web 8 test
- Mutation check usecase 8 ตัว ถูกจับทั้งหมด
- Integration (Postgres + MinIO จริง, `TestCheckInPhotoEndToEnd`): ย่อ 2000×1500 → 1280×960, เพื่อนใช้ไฟล์เราไม่ได้, สมาชิกได้ 302 + 60 วินาที + no-store, GET ไม่มีลายเซ็น 403, คนนอก/คนที่ออกแล้ว 404, ยกเลิกแล้ว object 404 และแถว files หาย
- Smoke HTTP บน :8099 (binary จริง + fx wiring): files ไม่ login 401 → upload 3000×2000 ได้ 1280×853 → check-in 201 hasPhoto → photo 302 no-store Expires=60 → presigned 200 image/jpeg → club myCheckIn.hasPhoto → docs มีทั้งสอง path → cancel 200 → presigned 404
- `pnpm test:api` exit 0 · `pnpm lint:api` exit 0 · `pnpm test:api:integration` exit 0 (9 packages ok) · `pnpm test:web` 18 files / 110 passed · `pnpm typecheck:web` exit 0 · `pnpm lint:web` exit 0

**Review อิสระ (agent, อา. 13 ธ.ค. 2569) และการแก้:**

- 🔴 **Blocking — แก้แล้ว:** PNG เล็ก ๆ ประกาศ 16000×16000 ทำให้ decode กินหน่วยความจำหลาย GB (agent วัดได้ 1.7 GB จากไฟล์ 1 MB) → `decodeImage` อ่าน `DecodeConfig` ก่อน ปฏิเสธเกิน 50 ล้านพิกเซล (`PHOTO_DIMENSIONS`, `AVATAR_DIMENSIONS`) และจำกัด decode พร้อมกัน 2 งาน · ใช้กับรูปโปรไฟล์ด้วยเพราะเป็นฟังก์ชันเดียวกัน · test: PNG ปลอม 256 MP ถูกปฏิเสธก่อน decode
- 🟡 **แก้แล้ว (จาก Review รอบสอง):** slot ถูกคืนทันทีหลัง decode แต่รูปใหญ่ยังอยู่ระหว่างหมุนและย่อ → ถือ slot ตลอด `Process*` (decode → หมุน → ย่อ → encode) และลดเพดานเป็น 25 ล้านพิกเซล (รูป iPhone 24 MP 5712×4284 ยังผ่าน) · agent วัดรอบสอง: PNG 16000×16000 ถูกปฏิเสธใน 34µs ใช้หน่วยความจำ 4 MB
- 🟡 **แก้แล้ว:** rate limit หลุดเมื่อยิงพร้อมกัน (count กับ insert แยกกัน) → `RateLimitRepository.Consume` นับ + บันทึกใน transaction ภายใต้ `pg_advisory_xact_lock` ต่อคนต่อ action · integration: ยิง 40 พร้อมกัน ผ่านพอดี 30 (ถอด lock ออกแล้วผ่าน 37 = test จับได้) · รูปโปรไฟล์และสร้าง Club ยังใช้แบบเดิม → Task 027
- 🟡 **แก้แล้ว:** AC1.7 ติ๊กเกินจริง → แยกส่วนที่เหลือไป 015 (สถานะวันนี้) และ 021 (Feed)
- 🟡 **แก้แล้ว:** รูปโหลดไม่ได้เห็นไอคอนรูปแตก → `CheckInPhotoImage` แสดง "🖼️" ใน Thumbnail และ "โหลดรูปไม่ได้ ลองปิดแล้วเปิดใหม่อีกครั้ง" ในหน้าดูรูป
- 🟡 **แก้แล้ว:** 429 แนะนำ "เลือกรูปอื่น" ทั้งที่รูปไหนก็ไม่ผ่านจนพรุ่งนี้ → เหลือแค่ "ไม่ใส่รูป" (ล้มเหลวแบบเครือข่าย/5xx = ลองใหม่, 4xx อื่น = เลือกรูปอื่น)
- 🟢 **แก้แล้ว:** ลบรูปหรือปิด sheet ระหว่างอัปโหลด → abort request (`AbortController`) · ลบ `useUploadCheckInPhoto` ที่ไม่ได้ใช้ · test "5 MB ผ่าน" ใช้รูปจริงขนาด 5 MB พอดีแทนไบต์ศูนย์
- 🟢 **ไม่แก้ (ยอมรับ):** body เกิน 5 MB + 64 KB ถูกตัดที่ handler ก่อนนับ rate limit → ไม่มีการ decode และ `MaxBytesReader` จำกัด bandwidth อยู่แล้ว
- นอก branch นี้: ยกเลิก Check-in เมื่อวาน (BR-C4) → ทำใน 014 ตามที่ผู้ใช้ตัดสิน

**ผลตรวจหลังแก้ Review (รอบแรก):** `pnpm test:api` exit 0 · `pnpm lint:api` exit 0 · `pnpm test:api:integration` exit 0 (9 packages ok) · `pnpm test:web` 18 files / 114 passed · `pnpm typecheck:web` exit 0 · `pnpm lint:web` exit 0

**ผลตรวจสุดท้าย (หลัง Review รอบสอง):** `pnpm test:api` exit 0 · `pnpm lint:api` exit 0 · `pnpm test:api:integration` exit 0 (9 packages ok) · `pnpm test:web` 114 passed · `pnpm typecheck:web` exit 0 · `pnpm lint:web` exit 0 · การตัดสินใจของ Task นี้บันทึกใน PRD [C #31] (branch `docs/prd-decisions`)
