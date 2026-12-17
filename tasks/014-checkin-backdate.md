---
id: 014
title: Check-in ย้อนหลังเมื่อวาน และยกเลิกภายในช่วงย้อนหลัง
feature: check-in
kind: story
covers: [US-6.2]
touches: [US-6.3]
status: done
week: 2
estimate: 0.5d
risk: medium
depends_on: [012, 011]
branch: feat/checkin-backdate
prd: [US-6.2, US-6.3, BR-C3, BR-C4, BR-G3, E3, E16.1]
---

## เป้าหมาย

คนที่ลืมกดเมื่อวาน Check-in ย้อนหลังได้จนสิ้นวันนี้ และรอบที่เพิ่งจบถูกตัดสินใหม่ทันที

## Scope

- [x] API Check-in ย้อนหลัง: เฉพาะเมื่อวาน (BR-C3), ไม่ก่อนวันสร้าง Club และไม่ก่อนวันเข้าร่วมครั้งล่าสุด (US-6.2 AC2), แนบข้อความได้ (รูปตามมาเมื่อ 013 เสร็จ ใช้ endpoint เดียวกัน)
- [x] ทำเครื่องหมาย "ย้อนหลัง" (AC3)
- [x] ยกเลิก Check-in ใด ๆ ของเมื่อวานได้จนสิ้นวันนี้ (BR-C4, [C #32])
- [x] UI: แถบ "เมื่อวานยังไม่ได้ Check-in" พร้อมปุ่ม "Check-in ย้อนหลัง" ในหน้า Club ที่หายไปเมื่อหมดช่วง (PRD 6.2)
- [x] UI: หลังย้อนหลัง แถบเป็น "↩️ เมื่อวาน (…) Check-in ย้อนหลังแล้ว" + "ยกเลิก" ที่ต้องยืนยัน ([C #32])
- [x] แผง Check-in ที่เปิดก่อนเที่ยงคืนแล้วกดหลังเที่ยงคืนไม่ติด `CHECKIN_DATE_INVALID` อีก (จาก 027)

## Acceptance Criteria

- [x] US-6.2 AC1–AC4 · US-6.3 AC1 (เมื่อวาน)
- [x] วันพุธย้อนวันจันทร์ไม่ได้ (ตัวอย่างใน AC1)
- [x] ย้อนหลังวันอาทิตย์/สิ้นเดือนได้ และ Streak เปลี่ยนตาม (E16.1) ผ่าน engine ของ 011

## Test ที่ต้องมี

- [x] ย้อนเมื่อวานได้ · ย้อน 2 วันก่อนไม่ได้ · ย้อนวันก่อนเข้าร่วมไม่ได้ · ย้อนวันก่อนสร้าง Club ไม่ได้
- [x] ย้อนหลังซ้ำวันเดิมได้ผลเดิม (BR-C1)
- [x] 00:00:01 วันใหม่ยังย้อนเมื่อวานได้ (E3)

## นอก Scope

- Activity "ย้อนหลัง" (F9)

## Notes

- API:
  - `POST check-ins` รับ `date` = วันนี้หรือเมื่อวาน (อย่างอื่น `CHECKIN_DATE_INVALID`)
  - เมื่อวานต้องไม่ก่อน `clubs.start_date` และไม่ก่อนวันของ `club_members.joined_at` แถวที่ active (= เข้าร่วมครั้งล่าสุด) ไม่งั้นได้ `CHECKIN_BACKDATE_TOO_EARLY` "ย้อนหลังไปก่อนวันที่เข้าร่วม Club ไม่ได้" ใช้ข้อความเดียวกันสำหรับก่อนวันสร้าง Club เพราะวันสร้าง ≤ วันเข้าร่วมเสมอ
  - เทียบวันเป็น string `2006-01-02` เพราะ `start_date` เป็น DATE (UTC midnight) ส่วน `joined_at` เป็นเวลาจริง
- `is_backdated` = วันที่ Check-in ก่อนวันนี้ของ server ดังนั้นแผงที่เปิดก่อนเที่ยงคืนแล้วกดหลังเที่ยงคืน (E19) จะถูกบันทึกเป็นของเมื่อวานแบบ "ย้อนหลัง" → ผู้ใช้ยืนยัน [C #43] (ติดป้ายเสมอ) และ toast บอก "Check-in ย้อนหลังสำเร็จ"
- ส่งเมื่อวานซ้ำทับ Check-in ปกติของเมื่อวาน → ได้อันเดิม (ไม่ถูกเปลี่ยนเป็นย้อนหลัง, BR-C1)
- `GET check-ins/today` เพิ่ม `yesterday: {date, canBackdate, checkIn}` ให้แถบใช้ (`ClubSummary.JoinedAt` มาจาก `FindForMember`)
- Web:
  - `BackdateBar` ใน feature checkins ใช้ query `checkInKeys.day` (refetch ทุก 5 นาที + ตอนกลับมาที่แท็บ) วางใต้ `ClubHeader` ในหน้า Club
  - หน้า Club refresh ทั้ง `clubKeys` และ `checkInKeys`
  - Check-in ปกติของเมื่อวานไม่มีแถบ (ยกเลิกจากปฏิทินใน 016 ตาม [C #42])
- แผงย้อนหลังผูกกับวันที่แถบแสดง: ถ้าเปิดแผงหลังเที่ยงคืน (เมื่อวานของ server เปลี่ยนไปแล้ว) แผงจะปิดแล้ว refresh ไม่ย้อนหลังวันใหม่แทน (test จับได้ตอนเขียน)
- ข้อความแถบ "เมื่อวาน (อ. 24 พ.ย. 2569) ยังไม่ได้ Check-in · ย้อนหลังได้ถึงเที่ยงคืนนี้" ตาม User Flow ใน PRD (Section 5)
- ข้อความ error เดิมแก้ให้ตรงกติกาใหม่:
  - `CHECKIN_DATE_INVALID` "Check-in ได้เฉพาะวันนี้ หรือย้อนหลังเมื่อวาน"
  - `CHECKIN_CANCEL_CLOSED` "ยกเลิกได้เฉพาะ Check-in ของวันนี้และเมื่อวาน"
- ผลตรวจ:
  - `test:api` 0, `lint:api` 0, integration 0 (9 ok)
  - `test:web` 123 passed, typecheck 0, `lint:web` 0
  - smoke 8099: Club ที่สร้างวันนี้ได้ `canBackdate: false` และ `CHECKIN_BACKDATE_TOO_EARLY` · docs มี field ใหม่
- Mockup: แถบทั้ง 2 สถานะอยู่ใน `error-and-special-states.dc.html` / `club-updates.dc.html` (branch `docs/design-mockup-sync`) ข้อความยืนยันยกเลิกของเมื่อวานใช้ตาม Mockup

### Review (agent อิสระ, จ. 14 ธ.ค. 2569)

- ไม่มีข้อ blocking: วันที่ฝั่ง server, ช่วงยกเลิก และสิทธิ์ถูกต้อง
- แก้ตามที่แนะนำ:
  1. E19 ติดป้ายย้อนหลังโดยไม่ได้ถาม → ถามผู้ใช้แล้ว ได้ [C #43] (ติดป้ายเสมอ) และลง PRD E19
  2. test วันเข้าร่วมตามเวลาไทย (เข้าร่วม 00:30 = 17:30 UTC ของวันก่อน)
  3. integration test เข้าร่วมใหม่ (แถวเก่าที่ออกแล้ว + แถวใหม่วันนี้ → ใช้ครั้งล่าสุด)
  4. แผงย้อนหลังที่ค้างข้ามเที่ยงคืนได้ `CHECKIN_DATE_INVALID` / `CHECKIN_BACKDATE_TOO_EARLY` → แจ้งข้อความ ปิดแผง และ refresh (มี web test)
- nit ที่แก้:
  - แถบ refetch ทุก 1 นาที (เดิม 5)
  - Dialog ของแถบเก็บ Check-in ที่เปิดไว้ใน state เลยไม่เด้งขึ้นเองหลัง refetch
  - test E3 ตรวจ `IsBackdated`
  - `canBackdate` คืน false ถ้าไม่มี `JoinedAt`
  - placeholder แผงย้อนหลัง "เมื่อวานเป็นยังไงบ้าง"
  - test ย้อนหลังพร้อมรูป (AC3.1)
- ไม่แก้:
  - คนที่เข้าร่วมใหม่วันนี้แล้วส่งเมื่อวานซ้ำ ได้ `TOO_EARLY` แทน Check-in ของการเป็นสมาชิกครั้งก่อน → ถูกต้องตาม BR-S4
  - E16.1 สิ้นเดือนทดสอบที่ engine แล้ว
- ผลตรวจหลังแก้:
  - `test:api` 0, `lint:api` 0, integration test ย้อนหลัง ok
  - `test:web` 125 passed, typecheck 0, `lint:web` 0
