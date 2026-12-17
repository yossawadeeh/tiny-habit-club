---
id: 032
title: ลบรูปใน Storage ให้ไม่ตกค้าง (Outbox ของการลบ + Job เก็บกวาด Object ที่ไม่มีแถว files)
feature: infrastructure
kind: fix
touches: [US-5.3, US-6.3]
status: review
week: 5
estimate: 1d
risk: medium
depends_on: [026, 013]
branch: feat/storage-orphan-cleanup
prd: [E21, US-5.3, US-6.3, BR-L]
---

## เป้าหมาย

รูปที่ระบบตั้งใจลบ (ลบ Club, ยกเลิก Check-in, เปลี่ยนรูปโปรไฟล์) ต้องหายจาก Bucket จริงเสมอ แม้ API ถูก Restart หรือ Storage ล่มกลางทาง และไม่มี Object ที่ไม่มีเจ้าของค้างใน Bucket ตลอดไป (E21)

## Scope

- [x] DB / Migration: ตาราง `storage_deletions` (Outbox) เช่น `id`, `storage_key`, `reason` (`club_deleted`, `checkin_cancelled`, `avatar_replaced`, `unused_upload`), `attempts`, `last_error`, `created_at`, `next_attempt_at`
- [x] API: ตอนลบข้อมูล ให้ insert แถว Outbox ใน **transaction เดียวกับ** การลบแถว `files` / `check_ins` / `clubs` (ตอนนี้ 026 คืน key แล้วลบใน goroutine หลัง commit ถ้า process ตายระหว่างนั้น รูปจะค้างโดยไม่มีแถว `files` ให้ตามหา)
- [x] Worker ใน process (fx lifecycle, หยุดอย่างสุภาพตอน shutdown) ดึงแถวที่ถึงเวลาด้วย `FOR UPDATE SKIP LOCKED` แล้วเรียก `storage.DeleteMany` (สูงสุด 1,000 key ต่อครั้ง ทำไว้แล้วใน 026) ลบแถวที่สำเร็จ และ backoff แถวที่ล้มเหลว
- [x] Job เป็นรอบ (เช่นวันละครั้ง): ไล่ Object ใน Bucket (prefix ของรูป Check-in และรูปโปรไฟล์) ที่ไม่มีแถว `files` / `users.avatar_key` อ้างถึงและอายุเกิน 1 วัน แล้วใส่เข้า Outbox รวมทั้งแถว `files` ที่ไม่มี Check-in อ้างถึงเกิน 1 วันตาม ADR 0004
- [x] ย้าย `deleteObjectQuietly` (ยกเลิก Check-in, รูปโปรไฟล์) และ `membershipUsecase.deletePhotos` (ลบ Club) มาใช้ Outbox

## Acceptance Criteria

- [x] E21: ลบ Club แล้ว Restart API ทันที รูปทั้งหมดของ Club ยังถูกลบจาก Bucket ภายในรอบถัดไปของ Worker
- [x] Storage ล่มระหว่างลบ → ข้อมูลใน DB ยังถูกลบ และ Worker ลองใหม่จนสำเร็จ (ไม่มี Object ค้างถาวร)
- [x] Object ที่ไม่มีแถว `files` อ้างถึงถูกเก็บกวาดโดย Job แต่ไฟล์ที่เพิ่งอัปโหลด (ยังไม่ครบ 1 วัน) ไม่ถูกลบ
- [x] ไม่มีข้อมูลส่วนตัวใน log (ใช้ public id ของ Club และ storage key เท่านั้น)

## Test ที่ต้องมี

- [x] Integration (Postgres + MinIO): ลบ Club → มีแถว Outbox ใน transaction เดียวกัน (rollback แล้วไม่มีแถว) → Worker รอบเดียวลบ Object และแถว Outbox
- [x] Integration: Storage ล้มเหลว (fake) → `attempts` เพิ่มและ `next_attempt_at` เลื่อน → รอบถัดไปสำเร็จ
- [x] Integration: Object ที่ไม่มีแถว `files` และเก่ากว่า 1 วันถูกลบ ส่วนที่ใหม่กว่าไม่ถูกแตะ
- [x] Worker สองตัวพร้อมกันไม่หยิบแถวเดียวกัน (`SKIP LOCKED`)

## นอก Scope

- กู้คืน Club หรือรูปที่ลบแล้ว
- Lifecycle rule ของ Bucket ฝั่ง AWS (พิจารณาแยกตอน Deploy)

## Notes

- เกิดจากรีวิว Task 026 (จ. 14 ธ.ค. 2569): 026 ลบรูปหลัง commit ใน goroutine ที่แยกจาก request (`context.WithoutCancel` + timeout 2 นาที) จึงไม่หยุดเมื่อ Owner ปิดแท็บ แต่ยังหายได้ถ้า process ตายกลางทาง
- **Shutdown:** ตอนนี้ API ไม่รอการลบรูปที่ยังทำอยู่ตอนปิด process (goroutine ของ `membershipUsecase.deletePhotos` ถูกตัดกลางทาง) ทางชั่วคราวที่ช่วยได้ก่อนมี Outbox คือรอ `cleanup.Wait()` แบบมีเพดานเวลาใน fx `OnStop` ของ membership usecase · เมื่อมี Outbox แล้ว Worker ต้องหยุดรับงานใหม่ใน `OnStop` และงานที่ค้างจะถูกหยิบต่อหลัง Restart
- **ระหว่างที่ยังไม่มี Task นี้ (ก่อน merge 032):** ค้น log ระดับ warn ที่ข้อความ `orphan storage object` และ log ระดับ error `photo cleanup panicked` แล้วลบ Object เหล่านั้นด้วยมือ · **หลัง merge 032:** ไม่ต้องลบด้วยมือ ระบบลองใหม่เองจนสำเร็จ ดูแถวที่ค้างได้ที่ตาราง `storage_deletions` (`attempts`, `last_error`) และ log warn `storage delete failed, will retry` / info `orphan storage object queued`
- รวมงาน "Cleanup job สำหรับไฟล์กำพร้า" ที่ Notes ของ 026 และ ADR 0004 บอกว่าจะแยกเป็น Task ภายหลัง

### ผลการทำ (พฤ. 18 ธ.ค. 2569)

- **Outbox:** migration `20261218010000_create_storage_deletions` + `models.StorageDeletion` + `StorageDeletionRepository` · reason เพิ่ม `orphan_object` สำหรับ Object ที่ Job กวาดเจอ (ไม่มีใน Scope เดิม)
- **เขียนใน transaction เดียวกัน:** `membershipRepository.DeleteClub` (CTE เดียว: ลบ check_ins → files → insert outbox), `checkInRepository.Delete`, `fileRepository.DeleteUnused` (แทน `Delete`), `userRepository.SetAvatarKey` (lock แถว user แล้ว queue avatar เดิมเมื่อเปลี่ยนหรือลบ) · ลบ goroutine `deletePhotos` และ `deleteObjectQuietly` ในเส้นทางลบปกติออก
- **Worker:** `usecase.StorageCleanupUsecase` (`RunOnce`, `Sweep`, `Run`) + `infrastructure/worker.StartStorageCleanup` (fx lifecycle: `OnStop` ยกเลิก context แล้วรอ loop จบ งานที่ค้างอยู่ใน outbox ให้หยิบหลัง Restart) · poll ทุก 30 วินาที, batch 1,000, backoff 1 นาทีเพิ่มเท่าตัวสูงสุด 6 ชม., กวาดวันละครั้ง (และตอนเริ่ม process) · panic/error ถูก log ไม่ทำให้ API ล้ม
- **Job กวาด:** `SweepUnusedFiles` (แถว `files` ที่ไม่มี Check-in ใช้และเก่ากว่า 1 วัน ลบ + queue ใน statement เดียว) และไล่ Object ใต้ `checkins/`, `avatars/` ที่เก่ากว่า 1 วันและไม่มีแถว `files` / `users.avatar_key` / outbox อ้างถึง · เพิ่ม `Storage.List` (ListObjectsV2 แบ่งหน้า)
- **Log:** เฉพาะ storage key และ reason จาก Storage (`storage delete failed, will retry`, `orphan storage object queued`)
- **Test:** repository (rollback แล้วไม่มีแถว outbox, retry/backoff, `SKIP LOCKED` สองตัวพร้อมกัน, sweep เฉพาะของเก่าที่ไม่มีคนใช้, ทุกเส้นทางลบ queue ถูก reason), usecase + MinIO จริง (ลบจริง / Storage ล่มแล้วลองใหม่ / sweep ไม่แตะ Object ใหม่และที่มีแถวอ้างถึง), handler E2E เดิม 3 ตัวเปลี่ยนให้รัน worker 1 รอบก่อนตรวจว่ารูปหายแล้ว, unit (backoff, panic, retry)
- ผลตรวจ: `pnpm test:api` 206 pass · `pnpm test:api:integration` 243 pass · `pnpm lint:api` และ `go vet -tags integration ./...` ผ่าน

**การตัดสินใจทางเทคนิค**

- ไม่ "ปลุก" worker ทันทีหลังลบ ใช้ poll 30 วินาที (รูปอยู่ใน Bucket ได้นานสุดราว 30 วินาทีหลังลบ แต่ไม่มีใครขอ Presigned URL ได้แล้วเพราะแถวหายไปแล้ว) เพื่อไม่ต้องเพิ่ม dependency ให้ทุก usecase
- เส้นทางที่ Put สำเร็จแต่บันทึก DB ไม่สำเร็จ (อัปโหลดรูป Check-in / รูปโปรไฟล์) ยังลบตรงแบบ best-effort เหมือนเดิม เพราะไม่มีแถวใดอ้างถึง ถ้าลบไม่สำเร็จ Job กวาดจะเก็บภายหลัง
- Integration test ที่รัน worker ใช้ `pg_advisory_lock(32032)` (`lockOutbox`) และเวลาปลอมในอดีต (1990/2000) เพราะ outbox เป็นคิวเดียวที่ test หลาย package ใช้พร้อมกัน
- ข้อจำกัดที่ยอมรับ: ถ้าผู้ใช้เปิดหน้าอัปโหลดค้างไว้เกิน 1 วันแล้วกด Check-in ด้วยรูปนั้น แถว `files` อาจถูก Job กวาดไปก่อนแล้ว จะได้ error ตอนส่ง (ต้องอัปโหลดใหม่)
- ไม่ได้ทดสอบ "Restart API ทันทีหลังลบ Club" ด้วยมือ แต่ test ยืนยันว่าแถว outbox commit พร้อมการลบและ worker หยิบได้ในรอบถัดไป · **ลองเอง:** ลบ Club ที่มีรูป → ดูตาราง `storage_deletions` มีแถว → ภายใน 30 วินาทีแถวหายและ Object หายจาก MinIO console (:9001)
- ไม่มีจุดที่ผู้ใช้เห็นเปลี่ยน จึงไม่มี "รอคุณยืนยัน"

### แก้ตามรีวิว (ศ. 18 ธ.ค. 2569)

- ตรวจแบบอิสระ (Opus medium, ศ. 18 ธ.ค. 2569): ไม่พบ BLOCKER · แก้ SHOULD-FIX 1–4 และ NIT 5–6 แล้ว · AC1 (restart ทันทีหลังลบ Club) พิสูจน์ด้วยโครงสร้าง ไม่ได้ทดสอบด้วยการ restart จริง
- **Test ไม่นิ่ง:** `TestSweepQueuesOnlyOldUnusedFilesAndUnreferencedKeys` queue แถวที่ถึงกำหนดปี 2001 โดยไม่ถือ `lockOutbox` worker ของ test package อื่นจึงหยิบไปได้ → ถือ lock แล้ว (test อื่นที่ queue แถวไม่ถือ lock ใช้วันที่ 2026 ขึ้นไป ซึ่ง worker ของ test ไม่หยิบ)
- **Timeout:** `RunOnce` (ทั้ง transaction ที่เปิดค้างระหว่าง `DeleteMany`) และ `Storage.List` ต่อ prefix ห่อด้วย `context.WithTimeout` 2 นาที (`cleanupOpTimeout` ปรับใน test ได้) Storage ค้างจึงไม่ถือ row lock ตลอดไป
- **Sweep ล้มเหลว:** เดิม sweep ที่ล้มเหลวรันซ้ำทุก 30 วินาที และ prefix แรกที่ล้มทำให้ข้าม `avatars/` → ตอนนี้ล้มแล้วรอ 1 ชม. ค่อยลองใหม่ (สำเร็จรอ 24 ชม.) และแต่ละขั้น (แถว `files` ที่ไม่มีคนใช้, แต่ละ prefix) ทำแยกกัน รวม error ด้วย `errors.Join`
- **PRD:** E21 อธิบาย Outbox แล้ว · Task 048 เพิ่มสิทธิ์ `s3:ListBucket`
- **NIT:** test ว่ายกเลิก context แล้ว `Run` จบทันทีแม้ค้างอยู่ใน `DeleteMany` · `check_ins_file_id_fkey` (แถว `files` ถูก sweep ก่อน insert Check-in) map เป็น `repository.ErrFileGone` → `CHECKIN_FILE_INVALID` แทน 500
- **ข้อควรระวังตอนรัน test:** หยุด `pnpm dev:api` ก่อนรัน `pnpm test:api:integration` (shared outbox) เพราะ worker ของ dev server หยิบแถวใน outbox ที่ test ใช้ได้
- ผลตรวจหลังแก้: `pnpm test:api` 211 pass · `pnpm test:api:integration` 249 pass · test ของ storage/outbox รัน `-count=3` ผ่าน · `pnpm lint:api` และ `go vet -tags integration ./...` ผ่าน
