---
id: 026
title: Owner ลบ Club (พิมพ์ชื่อยืนยัน) ลบข้อมูลและรูปทั้งหมดถาวร
feature: membership
kind: story
covers: [US-5.3]
status: done
week: 3
estimate: 0.5d
risk: high # high = รอผู้ใช้โอเคแผนก่อนลงมือ (ลบถาวร กู้คืนไม่ได้)
depends_on: [013]
branch: feat/club-delete
prd: [US-5.3, US-4.3, BR-M4, E6, E21, PRD-10]
---

## เป้าหมาย

Owner ลบ Club ได้หลังพิมพ์ชื่อ Club ให้ตรง แล้วข้อมูลทั้งหมดของ Club รวมรูป Check-in ใน Storage ถูกลบถาวร และ Invite Link เดิมใช้ไม่ได้

## Scope

- [x] API `DELETE /api/clubs/:clubId` (Owner เท่านั้น) รับชื่อที่พิมพ์มาเพื่อตรวจซ้ำฝั่ง Server (ตัดช่องว่างหัวท้าย) พร้อม `.Doc(...)` · Member 403 · คนนอก 404
- [x] ลบใน transaction เดียว: Club, สมาชิก, ประวัติเป้า, Check-in และ `files` ที่ผูกกับ Check-in ของ Club (ตรวจ FK `ON DELETE CASCADE` ของตารางที่เพิ่มในสัปดาห์ 2) โดยเก็บรายการ object key ไว้ก่อน
- [x] หลัง commit: ลบ object รูปทั้งหมดใน Storage (E21) ตัวที่ลบไม่สำเร็จให้ log ไว้เป็น orphan (ไม่ rollback ข้อมูลที่ลบแล้ว)
- [x] Invite Link เดิมได้ "ลิงก์นี้ใช้ไม่ได้ ขอลิงก์ใหม่จากเพื่อน" (US-4.3 AC6)
- [x] UI ส่วน "ลบ Club" ในหน้าตั้งค่าตาม `club-settings.dc.html`: ช่อง "พิมพ์ชื่อ Club เพื่อยืนยัน" ปุ่ม "ลบ Club ถาวร" กดได้เมื่อชื่อตรงเท่านั้น → Owner กลับ Home พร้อม Toast และ Club หายจากเมนูซ้ายและหน้า Home

## Acceptance Criteria

- [x] US-5.3 AC1, AC2 (Chat ต้องลบตามเมื่อทำ F10 · Reaction ตาม 023) · E21
- [x] ไม่มีแถวใดของ Club เหลือใน DB และไม่มีรูปของ Club เหลือใน Bucket (ยกเว้นที่ log เป็น orphan)
- [x] Member หรือคนนอกเรียก API ลบไม่ได้ ชื่อไม่ตรงลบไม่ได้แม้ Client ส่งมาตรง ๆ
- [x] หน้าที่เปิดค้างของสมาชิกคนอื่นไม่ได้ข้อมูลใหม่: request ถัดไปได้ 404 แล้วแสดงหน้า "ไม่พบ Club นี้" ที่มีอยู่ (แจ้งทันทีตาม US-5.3 AC3 / E6 มาใน 020)

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [x] ชื่อตรง / ไม่ตรง (ตัดช่องว่างหัวท้าย) · Member 403 · คนนอก 404
- [x] **Integration (Postgres + MinIO):** Club ที่มีสมาชิก, ประวัติเป้า และ Check-in พร้อมรูป → ลบ → ทุกตารางว่างสำหรับ Club นั้น และ object รูปหายจาก Bucket (E21) · Invite Link เดิมได้ `INVITE_INVALID`
- [x] Unit (Storage ปลอม): ลบ object ล้มเหลว → ข้อมูลใน DB ยังถูกลบ และมี log orphan
- [x] Web: ปุ่มลบกดไม่ได้จนพิมพ์ชื่อตรง · หลังลบไป Home และ Club หายจากรายการ

## นอก Scope

- แจ้งสมาชิกที่เปิดอยู่ทันที `club.deleted`, ปิด Stream และ E2E ของ E6 (020)
- ตารางที่เพิ่มทีหลัง (`club_events` 020, `activities` 021, `reactions` 023) ต้องตั้ง FK cascade และเพิ่มเข้า Integration test ของ Task นี้ใน Task นั้น ๆ
- Cleanup job สำหรับไฟล์กำพร้า (ดู Notes) · ลบ Chat (F10 สัปดาห์ 4 ต้องตั้ง FK `ON DELETE CASCADE`) · กู้คืน Club

## Notes

- **ทำก่อน SSE ต่อจาก 016 (ผู้ใช้ตัดสิน อา. 13 ธ.ค. 2569)** · Real-time ของ Task นี้ (US-5.3 AC3, E6) ย้ายไป 020
- **พฤติกรรมชั่วคราวจนกว่าจะมี SSE (020):** สมาชิกที่เปิดหน้า Club ค้างไว้ตอนถูกลบจะรู้ตอน request ถัดไป (API 404 → หน้า "ไม่พบ Club นี้" ที่มีอยู่) และไม่มีข้อมูลรั่ว
- รูป Check-in เปิดผ่าน API route ที่ตรวจสมาชิกทุก request แล้ว redirect ไป Presigned URL อายุ ~60 วินาที ซึ่ง 013 ทำไว้ (ผู้ใช้ตัดสิน อา. 13 ธ.ค. 2569) หลังลบ Club route นี้จึงได้ 404 ทันที
- **ทางเทคนิค:** ลบข้อมูลใน DB ก่อนแล้วค่อยลบ object เพราะถ้าลบ object ก่อนแล้ว DB ล้มเหลว จะเกิด Check-in ที่รูปหาย ซึ่งแย่กว่ามี orphan ใน Bucket
- สมาชิกที่ไม่ได้เปิดหน้า Club ตอนถูกลบ จะเห็นหน้า "ไม่พบ Club นี้" (404 ของ 008/009) เมื่อกลับมาเปิด เพราะ Server ไม่เก็บร่องรอยของ Club ที่ถูกลบ
- **ภายหลัง (ไม่พอในสัปดาห์ 3):** Cleanup job สำหรับไฟล์กำพร้า คือไฟล์ที่อัปโหลดผ่าน `POST /api/files` แล้วไม่ถูกผูกกับ Check-in เกินเวลาที่กำหนด และ object ที่ลบไม่สำเร็จจาก Task นี้ ประเมิน 0.5d แนะนำแตกเป็น Task ใหม่ในสัปดาห์ 5–6 (ช่วงทดสอบรวมก่อน Deploy)

### แผนที่ผู้ใช้อนุมัติ อา. 13 ธ.ค. 2569

1. `DELETE /api/clubs/:clubId` with body `{ name }`; name must match the club name after trimming both ends ([C #39]). member → 403, outsider → 404, wrong name → 400.
2. Before deleting, collect the storage keys of every check-in photo in the club.
3. One transaction: club, members, goal history, check-ins and their `files` rows (later tables — reactions, activity — must cascade too; check FK ON DELETE CASCADE in migrations and add a migration only if something doesn't cascade).
4. After commit, delete the photos from storage (E21); a failed photo delete is logged as an orphan, never rolls back the data deletion.
5. The old invite link then shows "ลิงก์นี้ใช้ไม่ได้".
6. Settings page: field "พิมพ์ชื่อ Club เพื่อยืนยัน"; "ลบ Club ถาวร" enabled only on match; after deleting go Home with toast "ลบ Club แล้ว". Move your 024 owner hint ("💡 Owner ออกจาก Club ไม่ได้ …") into this "🗑️ ลบ Club" section as in club-settings.dc.html.
7. Tests: integration with Postgres + MinIO (all data and photos gone); unit: 403 / 404 / wrong name; a failing photo delete does not roll back.

### รายละเอียดการลงมือ (ตามแผนข้างบน)

- ตรวจ FK แล้ว: `club_members`, `club_goals`, `check_ins` เป็น `ON DELETE CASCADE` จาก `clubs` อยู่แล้ว ส่วน `files` ไม่ได้ผูกกับ Club (มีแค่ `check_ins.file_id → files`) จึงลบแถว `files` ของรูป Check-in เองใน transaction เดียวกันหลังลบ Club · **ไม่ต้องเพิ่ม migration**
- ทำในโมดูล `membership` (PRD F5 รวม US-5.3) จึงไม่ต้องแก้ `serve.go` และไฟล์ `club.*`
- ใน transaction: `SELECT ... FROM clubs WHERE id = ? FOR UPDATE` ก่อน (Check-in ใหม่ที่ insert พร้อมกันต้องรอ เพราะ FK ถือ lock แบบ KEY SHARE บนแถว Club) → เก็บ `files.id` และ `storage_key` ของรูป Check-in ทั้งหมด → ลบ `clubs` (cascade) → ลบ `files` ตาม id → commit → ลบ object ทีละตัว ตัวที่ล้มเหลว log `orphan storage object` แบบเดียวกับการยกเลิก Check-in (**แก้ตามรีวิว ดูหัวข้อ "แก้ตามรีวิว" ด้านล่าง**)
- API: `DELETE /api/clubs/:clubId` body `{ "name": "..." }` ลำดับการตรวจ: ไม่ใช่สมาชิก → 404 `CLUB_NOT_FOUND` · สมาชิก → 403 `CLUB_OWNER_ONLY` · ชื่อไม่ตรง → 400 `CLUB_DELETE_NAME_MISMATCH` "ชื่อ Club ไม่ตรง พิมพ์ชื่อ Club ให้ตรงทุกตัวอักษรเพื่อยืนยัน" · สำเร็จ 200 `data: {}` · ลบซ้ำ (เช่นอีกแท็บ) → 404 · เทียบชื่อแบบตรงทุก code point หลัง `strings.TrimSpace` (ไม่ทำ Unicode normalization)
- `NewMembershipUsecase` รับ `*zap.Logger` เพิ่ม (fx มีให้อยู่แล้ว ไม่ต้องแก้ `serve.go`) · `MembershipRepository.DeleteClub` คืน storage key ของรูปที่ต้องลบ
- Web: `DeleteClubSection` (`features/clubs/components/delete-club-section.tsx`) อยู่ท้ายหน้าตั้งค่า แทนกล่อง 💡 เดิมของ 024 (ย้ายเข้ามาในส่วนนี้ตาม Mockup) · ปุ่มกดได้เมื่อ `typed.trim() === club.name` · ส่งชื่อที่ตัดช่องว่างแล้ว · ระหว่างส่ง ช่องและปุ่มถูกปิด ("กำลังลบ…") · ลบสำเร็จ → `/home` (replace) + Toast "ลบ Club แล้ว" · ได้ `CLUB_NOT_FOUND` (ลบไปแล้วจากอีกแท็บ) ถือว่าสำเร็จเหมือนการออกจาก Club · Error อื่นแสดงใต้ช่อง (role alert) และคืน focus ให้ปุ่ม · ช่องปิด autocapitalize/autocorrect เพื่อไม่ให้คีย์บอร์ดมือถือแก้ชื่อ
- Cache: `useDeleteClub` ใช้ `dropClub` ร่วมกับ `useLeaveClub` (เอา Club ออกจากรายการทันที → `forgetClub` ทุก query ที่มี id → refetch รายการ) · แท็บของสมาชิกคนอื่นได้ 404 ตอน request ถัดไปแล้วเห็นหน้า "ไม่พบ Club นี้" (Real-time ใน 020)
- **หมายเหตุ:** Object ที่ลบไม่สำเร็จมีแค่ log (`orphan storage object`, key) ยังไม่มี job เก็บกวาด (ดูข้อ "ภายหลัง" ข้างบน)

### รอผู้ใช้ยืนยัน (เลือกตามทางแนะนำคืน จ. 14 ธ.ค. 2569)

- ข้อความในส่วนลบใช้ตาม Mockup ทุกคำ: "ข้อมูลทั้งหมดจะถูกลบถาวร ทั้ง Check-in, รูป, Reaction และ Chat สมาชิกที่เปิดอยู่จะถูกพากลับหน้าแรกทันที" ทั้งที่ตอนนี้ยังไม่มี Reaction/Chat และการพากลับทันทีจะมาใน 020 (ก่อน 020 สมาชิกจะเห็นหน้า "ไม่พบ Club นี้" ตอน request ถัดไป)
- เทียบชื่อแบบตรงทุก code point หลังตัดช่องว่างหัวท้าย **ไม่ทำ Unicode normalisation** ([C #39]) เช่น สระที่พิมพ์ลำดับต่างกันแต่หน้าตาเหมือนกันจะถือว่าไม่ตรง
- ข้อความ Error ชื่อไม่ตรงจาก Server: "ชื่อ Club ไม่ตรง พิมพ์ชื่อ Club ให้ตรงทุกตัวอักษรเพื่อยืนยัน" (ผู้ใช้ปกติไม่เห็น เพราะปุ่มกดไม่ได้จนชื่อตรง จะเห็นเฉพาะเมื่อชื่อถูกแก้จากอีกแท็บ)
- Toast หลังลบ "ลบ Club แล้ว" และไม่มี Dialog ยืนยันซ้ำ (การพิมพ์ชื่อคือการยืนยัน)

### ผลการตรวจ (จ. 14 ธ.ค. 2569)

- `pnpm test:web` 26 files / 174 tests ผ่าน · `pnpm typecheck:web` ผ่าน · `pnpm lint:web` ผ่าน
- `pnpm test:api` ผ่าน · `pnpm lint:api` ผ่าน · `go -C apps/api vet -tags integration ./...` ผ่าน
- `pnpm test:api:integration` ผ่านทั้งหมด รวม `TestDeleteClubRemovesEveryRowOfTheClubOnlyUS53` (repository) และ `TestDeleteClubEndToEndUS53E21` (HTTP + MinIO: รูปที่ Presigned URL เคยได้ 200 กลายเป็น 404)
- Smoke test พอร์ต 8098: ชื่อผิด → `CLUB_DELETE_NAME_MISMATCH` · สมาชิก → `CLUB_OWNER_ONLY` · คนนอก → `CLUB_NOT_FOUND` · Owner (ชื่อมีช่องว่างหัวท้าย) → 200 · สมาชิกเปิด Club → `CLUB_NOT_FOUND` · ลิงก์เดิม → `INVITE_INVALID` "ลิงก์นี้ใช้ไม่ได้ ขอลิงก์ใหม่จากเพื่อน" · `/docs/openapi.json` มี `DELETE /api/clubs/{clubId}` พร้อม 200/400/403/404

### วิธีลอง

1. Login เป็น Owner ของ Club ที่มีเพื่อนและ Check-in พร้อมรูป → ⚙️ ตั้งค่า Club → เลื่อนลงล่างสุด "🗑️ ลบ Club"
2. พิมพ์ชื่อขาดจุดหรือเกินคำ → ปุ่มกดไม่ได้ · พิมพ์ชื่อตรง (มีช่องว่างหัวท้ายได้) → กด "ลบ Club ถาวร" → กลับ Home พร้อม Toast และ Club หายจากเมนูซ้าย
3. แท็บของเพื่อนที่เปิด Club ค้างไว้: กด Refresh หรือสลับแท็บกลับมา → หน้า "ไม่พบ Club นี้" · เปิด Invite Link เดิม → "ลิงก์นี้ใช้ไม่ได้"
4. ดูใน MinIO console (9001) ว่ารูปของ Club หายจาก Bucket

### แก้ตามรีวิว (จ. 14 ธ.ค. 2569)

- **ลบรูปไม่ผูกกับ request ของ Owner:** หลัง commit ลบรูปใน goroutine ด้วย `context.WithoutCancel` + timeout 2 นาที แล้วตอบกลับทันที Owner ปิดแท็บหรือ Client หมดเวลาก็ไม่หยุดการลบ · ลบเป็นชุดด้วย `Storage.DeleteMany` (S3 DeleteObjects ครั้งละไม่เกิน 1,000 key ทดสอบกับ MinIO แล้ว) · key ที่ลบไม่สำเร็จ log warn `orphan storage object` พร้อม field `club` (public id) และ `key` เท่านั้น · Outbox ที่รอด Restart และ Job เก็บกวาด Object ที่ไม่มีแถว `files` แยกเป็น Task 032
- **ลบใน DB ด้วยคำสั่งเดียว:** หลัง lock แถว Club ใช้ `WITH gone AS (DELETE FROM check_ins WHERE club_id = ? RETURNING file_id) DELETE FROM files WHERE id IN (...) RETURNING storage_key` แล้วจึงลบ `clubs` (cascade สมาชิกและเป้า) จึงไม่มี Check-in ที่ถูก cascade ไปก่อนเก็บ key
- **เขียนพร้อมกับการลบ:** Check-in หรือเป้าใหม่ที่รอ lock แถว Club แล้วชน FK `*_club_id_fkey` ได้ `repository.ErrClubGone` → `CLUB_NOT_FOUND` แทน 500 (แก้เฉพาะ `CheckInRepository.CreateOnce` และ `ClubRepository.ReplacePendingGoal` ไม่แตะ `mapErr` ที่ใช้ร่วมกัน · `Join` lock แถว Club ก่อนอยู่แล้วจึงได้ `INVITE_INVALID`)
- **ตัดช่องว่างชุดเดียวกันทั้งสองฝั่ง:** `utils.TrimText` (API) และ `trimText` ใน `src/lib/text.ts` (Web) ตัดตัวอักษรเดียวกับ `String.prototype.trim()` รวม U+FEFF บวก U+0085 · ใช้ตอนสร้าง/แก้ชื่อและคำอธิบาย Club และตอนเทียบชื่อเพื่อลบ · มี test ชุดเดียวกันทั้งสองฝั่ง
- **Focus:** ระหว่างส่ง ปุ่มใช้ `aria-disabled` แทน `disabled` (กดซ้ำไม่ส่งซ้ำ) จึงไม่หลุด focus ไปที่หน้า และหลัง Error focus ยังอยู่ที่ปุ่ม
- ผลตรวจหลังแก้: `pnpm test:web` 27 files / 182 tests ผ่าน · `typecheck:web` / `lint:web` ผ่าน · `test:api` / `lint:api` ผ่าน · `vet -tags integration` ผ่าน · `test:api:integration` ผ่านทุก package (รวม `TestDeleteManyAgainstMinIO` 1,003 object สองรอบ) · `go test -race` ของ usecase และ storage ผ่าน

### แก้ตามรีวิวรอบสอง (จ. 14 ธ.ค. 2569)

- ช่องชื่อเป็น `readOnly` + `aria-disabled` ระหว่างส่ง (ไม่ใช้ `disabled`) กด Enter แล้ว focus ไม่หลุด และพิมพ์ต่อได้หลัง Error · ตัด assertion เรื่อง focus ที่ jsdom พิสูจน์ไม่ได้ (jsdom ไม่ย้าย focus ออกจาก element ที่ถูก disable) เหลือการตรวจ `readOnly` / `aria-disabled` / ไม่ส่งซ้ำ
- goroutine ลบรูปมี `recover` แล้ว log error `photo cleanup panicked` พร้อม `club` (test ด้วย Storage ปลอมที่ panic)
- `DeleteMany` คืน `[]storage.DeleteFailure{Key, Reason}` โดย Reason คือ Code/Message จาก S3 หรือ Error ของทั้งคำขอ และ log orphan มี field `reason`
- ฟอร์มสร้าง/แก้ Club ใช้ `overwrite(trimText)` แทน `trim()` ของ zod จึงตัดชุดเดียวกับ API (ชื่อที่มีแค่ U+0085 ถูกปฏิเสธบนเว็บ)
- จุด Graceful shutdown (ยังไม่รอการลบที่ค้าง) จดไว้ใน Task 032
