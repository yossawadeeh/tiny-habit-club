---
id: 032
title: ลบรูปใน Storage ให้ไม่ตกค้าง (Outbox ของการลบ + Job เก็บกวาด Object ที่ไม่มีแถว files)
feature: infrastructure
kind: fix
touches: [US-5.3, US-6.3]
status: todo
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

- [ ] DB / Migration: ตาราง `storage_deletions` (Outbox) เช่น `id`, `storage_key`, `reason` (`club_deleted`, `checkin_cancelled`, `avatar_replaced`, `unused_upload`), `attempts`, `last_error`, `created_at`, `next_attempt_at`
- [ ] API: ตอนลบข้อมูล ให้ insert แถว Outbox ใน **transaction เดียวกับ** การลบแถว `files` / `check_ins` / `clubs` (ตอนนี้ 026 คืน key แล้วลบใน goroutine หลัง commit ถ้า process ตายระหว่างนั้น รูปจะค้างโดยไม่มีแถว `files` ให้ตามหา)
- [ ] Worker ใน process (fx lifecycle, หยุดอย่างสุภาพตอน shutdown) ดึงแถวที่ถึงเวลาด้วย `FOR UPDATE SKIP LOCKED` แล้วเรียก `storage.DeleteMany` (สูงสุด 1,000 key ต่อครั้ง ทำไว้แล้วใน 026) ลบแถวที่สำเร็จ และ backoff แถวที่ล้มเหลว
- [ ] Job เป็นรอบ (เช่นวันละครั้ง): ไล่ Object ใน Bucket (prefix ของรูป Check-in และรูปโปรไฟล์) ที่ไม่มีแถว `files` / `users.avatar_key` อ้างถึงและอายุเกิน 1 วัน แล้วใส่เข้า Outbox รวมทั้งแถว `files` ที่ไม่มี Check-in อ้างถึงเกิน 1 วันตาม ADR 0004
- [ ] ย้าย `deleteObjectQuietly` (ยกเลิก Check-in, รูปโปรไฟล์) และ `membershipUsecase.deletePhotos` (ลบ Club) มาใช้ Outbox

## Acceptance Criteria

- [ ] E21: ลบ Club แล้ว Restart API ทันที รูปทั้งหมดของ Club ยังถูกลบจาก Bucket ภายในรอบถัดไปของ Worker
- [ ] Storage ล่มระหว่างลบ → ข้อมูลใน DB ยังถูกลบ และ Worker ลองใหม่จนสำเร็จ (ไม่มี Object ค้างถาวร)
- [ ] Object ที่ไม่มีแถว `files` อ้างถึงถูกเก็บกวาดโดย Job แต่ไฟล์ที่เพิ่งอัปโหลด (ยังไม่ครบ 1 วัน) ไม่ถูกลบ
- [ ] ไม่มีข้อมูลส่วนตัวใน log (ใช้ public id ของ Club และ storage key เท่านั้น)

## Test ที่ต้องมี

- [ ] Integration (Postgres + MinIO): ลบ Club → มีแถว Outbox ใน transaction เดียวกัน (rollback แล้วไม่มีแถว) → Worker รอบเดียวลบ Object และแถว Outbox
- [ ] Integration: Storage ล้มเหลว (fake) → `attempts` เพิ่มและ `next_attempt_at` เลื่อน → รอบถัดไปสำเร็จ
- [ ] Integration: Object ที่ไม่มีแถว `files` และเก่ากว่า 1 วันถูกลบ ส่วนที่ใหม่กว่าไม่ถูกแตะ
- [ ] Worker สองตัวพร้อมกันไม่หยิบแถวเดียวกัน (`SKIP LOCKED`)

## นอก Scope

- กู้คืน Club หรือรูปที่ลบแล้ว
- Lifecycle rule ของ Bucket ฝั่ง AWS (พิจารณาแยกตอน Deploy)

## Notes

- เกิดจากรีวิว Task 026 (จ. 14 ธ.ค. 2569): 026 ลบรูปหลัง commit ใน goroutine ที่แยกจาก request (`context.WithoutCancel` + timeout 2 นาที) จึงไม่หยุดเมื่อ Owner ปิดแท็บ แต่ยังหายได้ถ้า process ตายกลางทาง
- **Shutdown:** ตอนนี้ API ไม่รอการลบรูปที่ยังทำอยู่ตอนปิด process (goroutine ของ `membershipUsecase.deletePhotos` ถูกตัดกลางทาง) ทางชั่วคราวที่ช่วยได้ก่อนมี Outbox คือรอ `cleanup.Wait()` แบบมีเพดานเวลาใน fx `OnStop` ของ membership usecase · เมื่อมี Outbox แล้ว Worker ต้องหยุดรับงานใหม่ใน `OnStop` และงานที่ค้างจะถูกหยิบต่อหลัง Restart
- **ระหว่างที่ยังไม่มี Task นี้:** ค้น log ระดับ warn ที่ข้อความ `orphan storage object` (field `key` และสำหรับการลบ Club มี `club` เป็น public id กับ `reason` จาก Storage) และ log ระดับ error `photo cleanup panicked` แล้วลบ Object เหล่านั้นด้วยมือ เช่น `mc rm` หรือ `aws s3 rm`
- รวมงาน "Cleanup job สำหรับไฟล์กำพร้า" ที่ Notes ของ 026 และ ADR 0004 บอกว่าจะแยกเป็น Task ภายหลัง
