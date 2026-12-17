---
id: 027
title: แก้สิ่งที่ Review ย้อนหลังพบใน 011–013 (Streak ข้ามรอบที่ยังไม่ตัดสิน, rate limit พร้อมกัน, คำทักทาย Home)
feature: progress
kind: fix
touches: [US-7.2]
status: done
week: 2
estimate: 0.5d
risk: medium
depends_on: [011, 012, 013]
branch: fix/progress-review-findings
prd: [BR-S, BR-G3, BR-T, BR-L, US-7.2 AC5]
---

## เป้าหมาย

แก้ bug ที่ agent review อิสระพบหลัง merge 011/012 และงานที่ review 013 ชี้ว่าใช้รูปแบบเดียวกันแต่อยู่นอก Scope ของ 013

## Scope

- [x] **Streak ข้ามรอบที่ยังไม่ถึงเป้าแต่ยังย้อนหลังได้** (`shared/utils/progress.go` `streaks`): ตอนนี้รอบนั้นถูกข้ามแล้วรอบถัดไปที่ถึงเป้าถูกนับต่อจาก run ก่อนหน้า เช่น daily ทำ 1–5 ธ.ค. ขาด 6, ทำ 7 → วันที่ 7 แสดง Current = Longest = 6 ทั้งที่ไม่เคยทำติดกัน 6 วัน (และ Longest ไหลไปที่ "Streak ยาวที่สุดใน Club" ของ 016) → ผู้ใช้ตัดสิน [C #41]: รอบที่จบแล้วแต่ไม่ถึงเป้าตัด Streak ทันทีแม้ยังย้อนหลังได้ (เช้าวันที่ 7 = 0, Check-in วันที่ 7 = 1, ย้อนหลังวันที่ 6 = 7)
- [x] **Rate limit แบบ count แล้วค่อย insert** ของรูปโปรไฟล์และการสร้าง Club → ใช้ `RateLimitRepository.Consume` (มาจาก 013)
- [x] **CreateOnce แข่งกับการยกเลิก** (`checkin.implem.go` repository): ON CONFLICT ไม่ insert แล้วแถวเดิมถูกลบก่อนอ่าน → 500 → ลอง insert ใหม่ 1 ครั้ง
- [x] **คำทักทาย Home ใช้นาฬิกาเครื่องผู้ใช้** (`apps/web/src/pages/home-page.tsx` `new Date()`) ผิดกฎ "ห้ามคำนวณวันนี้จาก Client" → ใช้ `today` จาก Server (`GET /api/today` + `useServerToday` เพราะคนที่ยังไม่มี Club ไม่มี `today` ในข้อมูล Club)
- [x] Engine รับวันที่จาก DB เป็น instant แล้ว `DateIn` อีกรอบ ถูกเฉพาะ timezone ที่อยู่ตะวันออกของ UTC (Bangkok ใช้ได้) → engine อ่าน `EffectiveFrom` และ `CheckIns` เป็นวันในปฏิทิน (`calendarDay`: ใช้ ปี/เดือน/วัน ของค่าเอง) ส่วน `MemberSince`/`Today` ยังเป็น instant ที่อ่านใน `Location` · เขียนสัญญานี้ไว้ที่ `ProgressInput` · test timezone New York

## Acceptance Criteria

- [x] ตัวอย่าง daily ข้างบน: วันที่ 7 Current = 5, Longest = 5 · ย้อนหลังวันที่ 6 แล้ว Current = 7 · วันที่ 8 ไม่ได้ย้อน → Current = 1 (หรือ 2 ถ้าวันที่ 8 ทำแล้ว)
- [x] ยิงสร้าง Club / อัปโหลดรูปโปรไฟล์พร้อมกันเกินเพดาน ผ่านไม่เกินเพดาน

## Test ที่ต้องมี

- [x] Engine: รอบที่ยังไม่ถึงเป้าที่ยังเปิดอยู่ตามด้วยรอบที่ถึงเป้า (daily และ weekly)
- [x] Integration: Consume ของ avatar และ club create

## นอก Scope

- Sheet ที่เปิดก่อนเที่ยงคืนแล้วกดหลังเที่ยงคืนได้ `CHECKIN_DATE_INVALID` ค้าง → แก้ใน 014 (รับเมื่อวานตาม BR-C3/E19) พร้อม test ที่ส่ง `date` จริงแบบ sheet

## Notes

- ที่มา: agent review ย้อนหลัง 011/012 และ review 013 (อา. 13 ธ.ค. 2569) ข้อแรกตีความจากการตัดสินใจของผู้ใช้ใน 011 ("รอบที่ยังย้อนหลังได้ไม่ตัด Streak จนกว่าจะตัดสิน") ว่าค้างไว้ ไม่ใช่บวกต่อ — ถ้าผู้ใช้อยากให้แสดงแบบอื่นแก้ได้ที่ฟังก์ชันเดียว

**ผลการทำ (อา. 13 ธ.ค. 2569):**

- Streak (รอบแรก): `streaks` มีสถานะ `held` เมื่อเจอรอบ closing ที่ยังไม่ถึงเป้า รอบหลังจากนั้นไม่บวกจนกว่าจะตัดสิน (test 4 กรณี เห็น fail ก่อน: daily 6→5, weekly 4→3) · เขียนลง PRD BR-S2 เป็น [P] รอผู้ใช้ยืนยัน
- Streak (หลังผู้ใช้ตัดสิน จ. 14 ธ.ค. 2569 [C #41]): เอา `held` ออก รอบ closing ที่ไม่ถึงเป้า `run = 0` เหมือนรอบ missed · test `TestProgressUnreachedClosingPeriodBreaksUntilBackdated` 6 กรณี (เห็น fail ก่อน 4 กรณี) ตามตัวอย่างของผู้ใช้ 1.1–1.3 + เช้าวันที่ 7 = 0 + คนเพิ่งเข้าร่วม = 1 + รายสัปดาห์ · แก้ test BR-G3 "still closing" จาก 5 เป็น 0 ตามกติกาใหม่ · PRD: BR-S2, BR-S3, ตาราง [C #41] และแก้ [C #29] ว่าส่วนท้ายถูกแทน
- ผู้ใช้ตอบคำถาม Q-B ด้วย [C #42]: ยกเลิก Check-in ปกติของเมื่อวานจากปฏิทินประวัติ → เพิ่มใน Scope ของ 016 และ PRD US-6.3 AC1
- Rate limit: `Consume` (นับทุกครั้งที่พยายาม — รูปโปรไฟล์) และ `ConsumeOnSuccess` (นับเฉพาะที่สำเร็จ — สร้าง Club ตามที่ตัดสินใน 008: count, สร้าง และบันทึกอยู่ใต้ advisory lock ใน transaction เดียว) · integration: สร้าง Club พร้อมกัน 15 → ได้ 10 และครั้งที่ล้มเหลวไม่ถูกนับ
- `CreateOnce` ลอง insert ใหม่ 1 ครั้งเมื่อแถวเดิมหายระหว่างทาง (race กับการยกเลิก: จังหวะยากจะทดสอบ จึงตรวจด้วยการอ่าน)
- `GET /api/today` (public, `.Doc`) + `CalendarUsecase` (test เวลาไทยข้ามเที่ยงคืน) · web `useServerToday` (`src/hooks`) + `TodayGreeting` (`src/components`) ระหว่างโหลดแสดง "สวัสดี {ชื่อ} 👋" โดยไม่เดาวันจากเครื่อง

**Review อิสระ (agent, อา. 13 ธ.ค. 2569):** ไม่มีข้อที่ทำให้ตัวเลขผิด (ลองทุกประเภทเป้า, เปลี่ยนเป้าระหว่างรอปิดรอบ, Longest) · รัน test ใหม่กับ engine เดิมแล้ว fail ตรงจุด = test พิสูจน์ได้จริง · ไม่มี deadlock ใน advisory lock

- ✅ ~~รอผู้ใช้: "Streak ค้าง"~~ → ผู้ใช้เลือก [C #41] แทน (คนเพิ่งเข้าร่วมที่ทำวันนี้ได้ 1 แล้ว)
- 🟢 แก้แล้ว: คำอธิบายสัญญาวันที่ของ engine (MemberSince ต้องเป็น joined_at ไม่ใช่ start_date) · test `getServerToday` · `serverTodayKey` · test คำทักทายตั้งนาฬิกาเครื่องเป็นวันเสาร์จริง
- 🟢 ยอมรับ: request ที่รอ lock ถือ connection ของ pool (เกิดเฉพาะคนเดียวยิงพร้อมกันจำนวนมาก, มีมาตั้งแต่ 013) · `CreateOnce` พลาดครั้งที่สองได้ 500 (หายากมาก)
- Review ของ fb1597c (agent อิสระ): logic ถูก ไม่มีข้อ blocking · แก้ตามที่แนะนำ: วันที่ 14 ธ.ค. เป็น "จ." (PRD + task), "อัปเดตล่าสุด" ของ PRD, ย้าย [C #41] ไปไว้ใต้ BR-S3 พร้อมตัวอย่างรายสัปดาห์ และแก้คำของ BR-S3 ไม่ให้ขัดกันเอง, หมายเหตุใน 011 ว่าส่วนท้ายถูกแทนด้วย [C #41], เพิ่ม test 3 กรณี (รายเดือนรอปิดรอบวันที่ 1, เปลี่ยนประเภทเป้าระหว่างรอปิดรอบ, วันที่ 8 ก่อนย้อนหลัง = 0)
