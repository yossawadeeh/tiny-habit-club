# ADR 0004: อัปโหลดรูปผ่าน `POST /api/files` ก่อน แล้วค่อยผูกกับ Check-in

- **สถานะ:** Accepted
- **วันที่:** อา. 13 ธ.ค. 2569
- **แทนที่:** [ADR 0001](0001-tech-stack.md) ข้อ "Check-in พร้อมรูปส่งเป็น Multipart Request เดียว" (ข้ออื่นของ ADR 0001 ยังใช้ตามเดิม)
- **เกี่ยวข้องกับ:** Issue 013, US-6.1 AC1.2 / AC1.5 / AC1.6, BR-L, E1, E18, E20, E21

## บริบท

ADR 0001 วางไว้ว่า Check-in พร้อมรูปเป็น Multipart Request เดียว ตอนวางแผน Issue 013 ผู้ใช้เสนอให้แยกเส้นอัปโหลดรูปออกมา เพราะ:

- ผู้ใช้เห็นตัวอย่างรูปและรู้ผลการอัปโหลดก่อนกด "✓ Check-in" ถ้าอัปโหลดไม่สำเร็จ เลือก "ลองใหม่" หรือ "Check-in โดยไม่มีรูป" ได้ทันที (AC1.5)
- Endpoint Check-in รับ JSON อย่างเดียวเหมือนเดิม ไม่ต้องรับทั้ง JSON และ Multipart
- ตาราง `files` ใช้ซ้ำได้กับรูปประเภทอื่นในอนาคต

## การตัดสินใจ

1. **`POST /api/files`** (multipart, field `file` และ `purpose=checkin`):
   - นับ Rate limit 30 ครั้งต่อวันต่อคนตามวันเวลาไทย และบันทึกก่อนตรวจไฟล์ ไฟล์ที่ไม่ผ่านจึงนับด้วย (BR-L "รวมการลองใหม่")
   - ตรวจและแปลงรูปตาม AC1.2
   - Put object ไปที่ `checkins/{publicId}.jpg` แล้วบันทึกแถว `files` **ถ้าบันทึกแถวไม่สำเร็จจะลบ object ทิ้ง**
   - คืน `id` (PublicID)
2. **`POST /api/clubs/:clubId/check-ins`** รับ `fileId` เพิ่ม Server ยอมรับเฉพาะไฟล์ที่ตรงทุกข้อต่อไปนี้ ไม่ตรงได้ `CHECKIN_FILE_INVALID`:
   - เป็นของคนที่ส่ง
   - `purpose = checkin`
   - ยังไม่มี Check-in ไหนใช้
   
   ไฟล์ผูกกับ Check-in ใน `INSERT` เดียวกัน ผ่าน `check_ins.file_id UNIQUE` จึงไม่มีทางเกิด Check-in ที่มีรูปค้างครึ่ง ๆ กลาง ๆ
3. **กดซ้ำวันเดิม** (BR-C1, E1, ผู้ใช้เลือกยึด PRD):
   - ได้ Check-in เดิมคืนมา ไม่ทับรูปเดิม
   - ไฟล์ใหม่ที่ไม่ได้ใช้ถูกลบทันที
   - ถ้าส่ง `fileId` เดิมซ้ำ (เช่นลองใหม่หลัง response หาย) จะได้ Check-in เดิมคืนมา ไม่ได้ Error
4. **ยกเลิก Check-in** ลบแถว `check_ins` และ `files` ใน Transaction เดียว แล้วจึงลบ object ถ้าลบ object ไม่สำเร็จ จะ log `orphan storage object` ไว้ให้ Cleanup Job (US-6.3 AC2)
5. **ดูรูป:** `GET /api/clubs/:clubId/check-ins/:checkInId/photo` ตรวจว่าเป็นสมาชิก active ทุกครั้ง แล้วตอบ `302` ไปยัง Presigned URL อายุ 60 วินาที พร้อม `Cache-Control: no-store` คนที่ออกจาก Club แล้วจึงเปิดรูปไม่ได้ตั้งแต่ request ถัดไป (AC1.6, E20) และ Bucket ยังเป็น Private ตาม ADR 0001
6. **HEIC:** Browser แปลงเป็น JPEG ก่อนส่ง (`accept` ไม่ระบุ HEIC) Server รับแค่ JPG, PNG และ WebP จึงไม่ต้องพึ่ง cgo/libheif เก็บรูปเดียว (ด้านยาวไม่เกิน 1,280 px) และใช้เป็น Thumbnail ด้วย

## ผลที่ตามมา

- **ไฟล์ที่อัปโหลดแล้วไม่ได้ใช้** (ผู้ใช้ปิด Modal) จะค้างเป็นแถว `files` ที่ไม่มี Check-in ไหนอ้างถึง และเป็น object ใน Storage จนกว่าจะมี Cleanup Job ซึ่งทำเป็น Issue แยกภายหลัง โดยเลือกได้จาก `files` ที่ไม่มี `check_ins.file_id` อ้างถึงและอายุเกิน 1 วัน
- `files.owner_id` cascade เมื่อลบผู้ใช้ แต่ `check_ins.file_id` ไม่ cascade การลบ Club (Issue 026) จึงต้องลบ `files` ของ Check-in ใน Club และ object ของไฟล์เหล่านั้นเอง
- Frontend สร้าง URL รูปจาก API base URL ไม่ได้ใช้ Presigned URL ใน JSON ตรง ๆ จึงไม่มีลิงก์อายุยาวหลุดไปอยู่ใน Cache ของ TanStack Query
