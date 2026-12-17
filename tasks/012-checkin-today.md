---
id: 012
title: Check-in วันนี้ (ไม่มีรูป), แก้ข้อความ และยกเลิก
feature: check-in
kind: story
touches: [US-6.1, US-6.3]
status: done
week: 2
estimate: 1d
risk: medium
depends_on: []
branch: feat/checkin-today
prd: [US-6.1, US-6.3, BR-C1, BR-C2, BR-C4, E1, E2, E3, E10]
---

## เป้าหมาย

สมาชิกกด Check-in วันนี้ได้ในคลิกเดียว ใส่ข้อความได้ แก้ข้อความได้ และยกเลิกได้ จากทั้งหน้า Home และหน้า Club

## Scope

- [x] Migration `check_ins` (club, user, `check_date` DATE, ข้อความ, `is_backdated`, `edited_at`, รูป (ใช้ใน 013)) พร้อม **unique (club_id, user_id, check_date)** (BR-C1)
- [x] API Check-in วันนี้: วันที่ตาม Server (BR-T), เฉพาะสมาชิก, **กดซ้ำได้ผลเดิม ไม่ error** (AC2, E1)
- [x] API แก้ข้อความ (≤ 500 ตัวอักษร, แสดงป้าย "แก้ไขแล้ว") · API ยกเลิก (เฉพาะวันนี้ในงานนี้; เมื่อวานอยู่ใน 014)
- [x] ปุ่ม Check-in บนการ์ด Home และหน้า Club ตาม Look D (`check-in.dc.html`, `home.dc.html`) และสถานะ "✅ ทำแล้ว เมื่อ HH:MM น." พร้อมปุ่ม "ยกเลิก" (PRD 6.2)
- [x] Bottom sheet Check-in บนมือถือ (ข้อความ + นับตัวอักษร) โดยปุ่มหลักกดได้ทันทีไม่ต้องกรอก (AC1.3)
- [x] เมื่อข้ามเที่ยงคืนขณะเปิดหน้าค้าง UI refresh "วันนี้" (E2)

## Acceptance Criteria

- [x] US-6.1 AC1 (ส่วนไม่มีรูป), AC1.1, AC1.3, AC1.4, AC2, AC3, AC5
- [x] US-6.3 AC1 (วันนี้), AC2 (ข้อความถูกลบ; Reaction/Activity ตามมาใน F8/F9), AC3
- [x] คนนอก Club ได้ 404 และไม่รู้ว่ามี Club นี้

## Test ที่ต้องมี

- [x] **Integration:** กด Check-in พร้อมกัน 5 request → มี 1 แถว และทุก request ได้ผลเดียวกัน (E1)
- [x] 23:59:59 กับ 00:00:00 ตามเวลาไทย ได้คนละวัน (E3)
- [x] ข้อความ 500 / 501 ตัวอักษร (นับ Emoji เป็น 1)
- [x] ยกเลิกแล้ว Check-in ใหม่ได้
- [x] Web: ปุ่ม Check-in คลิกเดียว, สถานะหลังทำ, ยกเลิก

## นอก Scope

- รูป (013) · ย้อนหลัง (014) · SSE/Activity (F9) · Reaction (F8)

## Notes

**การตัดสินใจที่ผู้ใช้เลือก (อา. 13 ธ.ค. 2569):**

- ปุ่ม "✓ Check-in วันนี้" เปิด modal แล้วกด "✓ Check-in" ใน modal เพื่อบันทึก (ตาม Mockup `check-in.dc.html` แทน AC1.3 ที่ให้คลิกเดียว)
- กดซ้ำวันเดิมได้ Check-in เดิมกลับไป ไม่ทับ (ตาม PRD) แก้ได้แค่ข้อความ
- ยกเลิกต้องยืนยันก่อน เพราะลบรูป ข้อความ และ Reaction ถาวร
- E2: ไม่ตั้งเวลานับถอยหลังถึงเที่ยงคืน ใช้ refetch เมื่อกลับมาที่แท็บ (`useClub`/`useMyClubs`) และ modal ถาม "วันนี้" จาก Server ทุกครั้งที่เปิด แล้วส่ง `date` กลับมา (ใช้กับ E19 ใน 013 และย้อนหลังใน 014 ด้วย)

**API:** `GET /api/clubs/:clubId/check-ins/today` · `POST /api/clubs/:clubId/check-ins` (`{date, message}` → 201 ใหม่ / 200 มีอยู่แล้ว) · `PATCH` และ `DELETE /api/clubs/:clubId/check-ins/:checkInId` · `ClubResponse` มี `today` และ `myCheckIn`

**ผลตรวจ (อา. 13 ธ.ค. 2569):**

- เขียน test ก่อน: usecase 13 test และ web 11 test ได้ FAIL ก่อนเขียนโค้ด
- `pnpm test:api` 0 FAIL · `pnpm test:api:integration` 9 package ok · `pnpm lint:api` ผ่าน
- `pnpm test:web` 17 files / 102 passed · `typecheck:web` และ `lint:web` exit 0
- Integration: Check-in พร้อมกัน 5 ครั้งได้ 1 แถว (mutation ตัด `ON CONFLICT` แล้ว test fail) และวันที่เที่ยงคืนเวลาไทยเก็บเป็นวันเดียวกัน
- ยิง HTTP จริง: พร้อมกัน 5 request → 201 + 200×4 id เดียวกัน · `today` และ `myCheckIn` ใน Club · แก้ข้อความ → `editedAt` · คนนอก Club → 404 `CLUB_NOT_FOUND` · วันที่เก่า → 400 · ยกเลิก → Check-in ใหม่ได้ 201
- `frontend-review`: Needs Minor Fix → แก้แล้วทั้ง 2 ข้อ (แก้หรือยกเลิกแล้วได้ 404/409 ให้ refresh หน้า, test ปุ่มบนการ์ด Home)

**การตัดสินใจระหว่างทำ:**

- คอลัมน์รูปไม่ได้เพิ่มในงานนี้ 013 จะเพิ่ม `file_id` ที่ชี้ไปตาราง `files` ตามที่ตกลงเรื่อง `fileId`
- แก้ข้อความได้ตลอด (Mockup `error-and-special-states.dc.html`: "แก้ข้อความได้ตลอด") แก้เป็นค่าเดิมไม่ขึ้น "แก้ไขแล้ว"
- `Dialog` กลางที่ `src/components/dialog.tsx` (bottom sheet บนมือถือ) · ชนิด `CheckIn` อยู่ที่ `src/types` เพราะทั้ง `clubs` และ `checkins` ใช้ · หน้าเป็นคนต่อสอง feature เข้าด้วยกัน (`renderAction`)

**ยกไป 015:** ป้าย "เกินเป้า ✨" (US-6.1 AC3) ต้องใช้ข้อมูลรอบ · ปุ่ม Check-in ตรึงล่างจอบนมือถือ (PRD 6.1, `mobile-club.dc.html`) · ยังไม่ได้ดูหน้าตาด้วยตา
