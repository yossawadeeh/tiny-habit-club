---
id: 015
title: การ์ด "วันนี้ของ Club", กล่องเป้าของรอบนี้ และตัวเลขบนหน้า Home
status: in-progress
week: 2
estimate: 1d
risk: medium
depends_on: [011, 012]
branch: feat/progress-today
prd: [US-7.1, US-3.3, BR-G4, E16]
---

## เป้าหมาย

เปิดหน้า Club แล้วรู้ทันทีว่าวันนี้ใครทำแล้ว รอบนี้ใครใกล้ถึงเป้าหรือเสี่ยง และหน้า Home แสดงความคืบหน้าของฉันในทุก Club (ส่วนที่ค้างจาก 008)

## Scope

- [ ] API สถานะวันนี้ของ Club: ทำแล้ว X/Y คน, รายชื่อแยก "ทำแล้ว"/"ยังไม่ทำ" (พร้อมเวลา), และแถวรายคนของรอบนี้ (ความคืบหน้า, Streak, ป้ายสถานะ) เรียงคนที่ห่างเป้าที่สุดก่อน
- [ ] ข้อมูลหน้า Home ต่อ Club: Check-in วันนี้แล้วหรือยัง, ความคืบหน้าของฉันในรอบนี้, คนที่ทำแล้ววันนี้, Streak พร้อมหน่วย
- [ ] เรียงการ์ด Home: Club ที่เสี่ยงไม่ถึงเป้าก่อน ตามด้วยที่วันนี้ยังไม่ Check-in (US-3.3 AC3)
- [ ] UI การ์ด "วันนี้ของ Club" และกล่อง "🎯 เป้าของรอบนี้" (หัวข้อเปลี่ยนตามประเภท) ตาม Look D (`DailyClub`, `DailyClubMember`, `DailyMobileClub`) และการ์ด Home ตาม `DailyHome`
- [ ] ใช้ได้ดีที่ 30 คน (เลื่อนในกล่อง) และบนมือถือ
- [ ] Thumbnail รูป Check-in ของแต่ละคนในรายการ "ทำแล้ว" กดแล้วเปิดรูปเต็ม (US-6.1 AC1.7 ส่วนที่ค้างจาก 013) ใช้ `hasPhoto` + route รูปที่ตรวจสิทธิ์ของ 013 (ย้าย `CheckInPhotoImage`/`PhotoViewer` ไป `src/components` ถ้าต้องใช้ข้าม feature)

## Acceptance Criteria

- [ ] US-6.1 AC1.7 (สถานะวันนี้) · US-7.1 AC1–AC3, AC5, AC6 (AC4 Real-time มาใน F9; ตอนนี้ refetch หลัง Check-in/ยกเลิกของตัวเอง)
- [ ] US-3.3 AC1–AC4
- [ ] API ใช้ query จำนวนคงที่ ไม่ทำ query ต่อสมาชิก (30 คน)

## Test ที่ต้องมี

- [ ] Usecase: ลำดับคนที่ห่างเป้าที่สุดก่อน · ป้าย 🎉/⚠️/👀 ตรงกับ engine
- [ ] Integration: Club 30 คน ตอบได้และนับ query
- [ ] Web: การ์ดแสดงทั้ง 5 state (Loading, Empty, Error, Default, Success หลัง Check-in)

## นอก Scope

- จำนวนคนออนไลน์ (F11) · ปฏิทินและ Streak ยาวที่สุด (016)

## Notes
