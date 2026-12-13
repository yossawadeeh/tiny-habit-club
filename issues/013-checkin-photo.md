---
id: 013
title: Check-in พร้อมรูป (ทั้งหมดหรือไม่มีเลย) และรูปเห็นเฉพาะสมาชิก
status: todo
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

- [ ] Multipart request เดียว: ตรวจรูป → Put object → สร้าง Check-in ใน transaction → ถ้า DB ล้มเหลวลบ object ทิ้ง (ADR 0001)
- [ ] ตรวจชนิดจากเนื้อไฟล์ (JPG, PNG, WebP, HEIC), ≤ 5 MB, ย่อด้านยาว ≤ 1,280 px, ลบ EXIF/GPS (AC1.2)
- [ ] Rate limit 30 ครั้งต่อวันต่อคน รวมการลองใหม่ (BR-L)
- [ ] วันที่ของ Check-in = เวลาที่ **เริ่ม** request (E19)
- [ ] ส่ง Presigned URL อายุสั้นให้เฉพาะสมาชิกที่ยัง active (AC1.6, E20)
- [ ] ยกเลิก Check-in แล้วลบรูปถาวร (US-6.3 AC2)
- [ ] UI: เลือกรูป/ถ่ายรูปใน bottom sheet, แสดงตัวอย่าง, ลบรูปก่อนส่ง, ข้อความ "📍 ระบบลบข้อมูลตำแหน่ง (GPS) ออกจากรูปก่อนแชร์", Thumbnail และดูรูปเต็ม (AC1.7, PRD 6.2)
- [ ] อัปโหลดไม่สำเร็จ: ให้เลือก "ลองใหม่" หรือ "Check-in โดยไม่มีรูป" และการลองใหม่ไม่สร้างซ้ำ (AC1.5, E18)

## Acceptance Criteria

- [ ] US-6.1 AC1 (รูป), AC1.2, AC1.5, AC1.6, AC1.7 · E15, E18, E19, E20
- [ ] ไม่มีกรณีที่มี Check-in แต่รูปหาย หรือมีรูปค้างใน Storage โดยไม่มี Check-in (ยกเว้น orphan ที่ log ไว้)

## Test ที่ต้องมี

- [ ] Unit (Storage ปลอม): DB ล้มเหลวหลัง Put → object ถูกลบ และไม่มีแถว Check-in
- [ ] Unit: ไฟล์ .jpg ปลอม, 5 MB ผ่าน / เกินไม่ผ่าน, รูป 4000×3000 → ด้านยาว 1,280, EXIF ถูกลบ
- [ ] Integration (`gofakes3`): อัปโหลดครบวงจร และคนนอก Club / คนที่ออกไปแล้วขอ URL ไม่ได้
- [ ] Rate limit ครั้งที่ 31 ของวันถูกปฏิเสธ

## นอก Scope

- หลายรูป (Could Have) · Cleanup job สำหรับ orphan (แยก Issue ภายหลัง)

## Notes

- **ต้องตัดสินใจในแผน:** HEIC ถอดรหัสใน Go ต้องใช้ library ที่พึ่ง cgo/libheif (ทำให้ build ยากขึ้น) ทางเลือกคือให้ Browser แปลงเป็น JPEG ก่อนส่ง (iOS Safari แปลงให้เองเมื่อ `accept` ไม่ระบุ HEIC) แล้ว Server รับแค่ JPG/PNG/WebP
- ตอนรันแอปใน Dev ยังต้องรอ Storage ตาม ADR 0002 (Test ใช้ `gofakes3` ได้)
