---
id: 012
title: Check-in วันนี้ (ไม่มีรูป), แก้ข้อความ และยกเลิก
status: todo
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

- [ ] Migration `check_ins` (club, user, `check_date` DATE, ข้อความ, `is_backdated`, `edited_at`, รูป (ใช้ใน 013)) พร้อม **unique (club_id, user_id, check_date)** (BR-C1)
- [ ] API Check-in วันนี้: วันที่ตาม Server (BR-T), เฉพาะสมาชิก, **กดซ้ำได้ผลเดิม ไม่ error** (AC2, E1)
- [ ] API แก้ข้อความ (≤ 500 ตัวอักษร, แสดงป้าย "แก้ไขแล้ว") · API ยกเลิก (เฉพาะวันนี้ในงานนี้; เมื่อวานอยู่ใน 014)
- [ ] ปุ่ม Check-in บนการ์ด Home และหน้า Club ตาม Look D (`DailyCheckin`, `DailyHome`) และสถานะ "✅ ทำแล้ว เมื่อ HH:MM น." พร้อมปุ่ม "ยกเลิก" (PRD 6.2)
- [ ] Bottom sheet Check-in บนมือถือ (ข้อความ + นับตัวอักษร) โดยปุ่มหลักกดได้ทันทีไม่ต้องกรอก (AC1.3)
- [ ] เมื่อข้ามเที่ยงคืนขณะเปิดหน้าค้าง UI refresh "วันนี้" (E2)

## Acceptance Criteria

- [ ] US-6.1 AC1 (ส่วนไม่มีรูป), AC1.1, AC1.3, AC1.4, AC2, AC3, AC5
- [ ] US-6.3 AC1 (วันนี้), AC2 (ข้อความถูกลบ; Reaction/Activity ตามมาใน F8/F9), AC3
- [ ] คนนอก Club ได้ 404 และไม่รู้ว่ามี Club นี้

## Test ที่ต้องมี

- [ ] **Integration:** กด Check-in พร้อมกัน 5 request → มี 1 แถว และทุก request ได้ผลเดียวกัน (E1)
- [ ] 23:59:59 กับ 00:00:00 ตามเวลาไทย ได้คนละวัน (E3)
- [ ] ข้อความ 500 / 501 ตัวอักษร (นับ Emoji เป็น 1)
- [ ] ยกเลิกแล้ว Check-in ใหม่ได้
- [ ] Web: ปุ่ม Check-in คลิกเดียว, สถานะหลังทำ, ยกเลิก

## นอก Scope

- รูป (013) · ย้อนหลัง (014) · SSE/Activity (F9) · Reaction (F8)

## Notes
