---
id: 015
title: การ์ด "วันนี้ของ Club", กล่องเป้าของรอบนี้ และตัวเลขบนหน้า Home
status: review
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

- [x] API สถานะวันนี้ของ Club: ทำแล้ว X/Y คน, รายชื่อแยก "ทำแล้ว"/"ยังไม่ทำ" (พร้อมเวลา), และแถวรายคนของรอบนี้ (ความคืบหน้า, Streak, ป้ายสถานะ) เรียงคนที่ห่างเป้าที่สุดก่อน
- [x] ข้อมูลหน้า Home ต่อ Club: Check-in วันนี้แล้วหรือยัง, ความคืบหน้าของฉันในรอบนี้, คนที่ทำแล้ววันนี้, Streak พร้อมหน่วย
- [x] เรียงการ์ด Home: Club ที่เสี่ยงไม่ถึงเป้าก่อน ตามด้วยที่วันนี้ยังไม่ Check-in (US-3.3 AC3)
- [x] UI การ์ด "วันนี้ของ Club" และกล่อง "🎯 เป้าของรอบนี้" (หัวข้อเปลี่ยนตามประเภท) ตาม Look D (`DailyClub`, `DailyClubMember`, `DailyMobileClub`) และการ์ด Home ตาม `DailyHome`
- [x] ใช้ได้ดีที่ 30 คน (เลื่อนในกล่อง) และบนมือถือ
- [x] Thumbnail รูป Check-in ของแต่ละคนในรายการ "ทำแล้ว" กดแล้วเปิดรูปเต็ม (US-6.1 AC1.7 ส่วนที่ค้างจาก 013) ใช้ `hasPhoto` + route รูปที่ตรวจสิทธิ์ของ 013 (ย้าย `CheckInPhotoImage`/`PhotoViewer` ไป `src/components` ถ้าต้องใช้ข้าม feature)

## Acceptance Criteria

- [x] US-6.1 AC1.7 (สถานะวันนี้) · US-7.1 AC1–AC3, AC5, AC6 (AC4 Real-time มาใน F9; ตอนนี้ refetch หลัง Check-in/ยกเลิกของตัวเอง)
- [x] US-3.3 AC1–AC4
- [x] API ใช้ query จำนวนคงที่ ไม่ทำ query ต่อสมาชิก (30 คน)

## Test ที่ต้องมี

- [x] Usecase: ลำดับคนที่ห่างเป้าที่สุดก่อน · ป้าย 🎉/⚠️/👀 ตรงกับ engine
- [x] Integration: Club 30 คน ตอบได้และนับ query
- [x] Web: การ์ดแสดงทั้ง 5 state (Loading, Empty, Error, Default, Success หลัง Check-in)

## นอก Scope

- จำนวนคนออนไลน์ (F11) · ปฏิทินและ Streak ยาวที่สุด (016)

## Notes

**API**

- `GET /api/clubs/:clubId/progress` (สมาชิกเท่านั้น, คนนอกได้ 404 `CLUB_NOT_FOUND`) ส่ง `today`, `goal`, `periodEnd` (วันสุดท้ายของรอบ), `daysLeft` (นับรวมวันนี้ [C #33]), `memberCount`, `reachedCount`, `checkedIn` (เรียงตามเวลา Check-in พร้อม Check-in ของวันนี้), `notCheckedIn` (เรียงตามชื่อ) และ `members` (เรียงตามจำนวนครั้งที่ขาดมากไปน้อย แล้วตามชื่อด้วย collation ภาษาไทย [C #33])
- `GET /api/clubs` (Home) เพิ่ม `myProgress` (รอบนี้ของฉัน, Streak, ป้าย) และ `checkedInCount` แล้วเรียง: ป้าย ⚠️ เสี่ยงก่อน → วันนี้ยังไม่ Check-in → ที่เหลือ (ในกลุ่มเดียวกันคงลำดับเดิม คือเข้าร่วมล่าสุดก่อน)
- คำนวณด้วย engine ของ 011 (`utils.ComputeProgress`) โดย `MemberSince` = `joined_at` ของแถวสมาชิกที่ยัง Active (คนที่ออกแล้วกลับมาใหม่เริ่มนับใหม่ US-5.4) คนที่ออกไปแล้วไม่ถูกนับในทุกตัวเลข
- จำนวน Query (Integration test นับจริง): หน้า Club 10 Query ทั้ง 2 คนและ 30 คน · หน้า Home ส่วนของ 015 ไม่เพิ่ม Query ต่อ Club แต่ `ListForUser` เดิมของ 008 ยังใช้ 4 Query ต่อ Club (10 Query ที่ 1 Club, 18 ที่ 3 Club) แยกไปทำใน Issue 029
- ป้าย ❌ `failed` บนหน้า Home ไม่ได้ขึ้นก่อน เรียงตามว่าวันนี้ Check-in แล้วหรือยังเหมือน Club ปกติ (US-3.3 AC3 พูดถึงเฉพาะ "เสี่ยง")

**Web**

- Feature ใหม่ `features/progress` (`ClubToday` = การ์ด "☀️ วันนี้ของ Club" + กล่อง "🎯 เป้า{วันนี้/สัปดาห์นี้/เดือนนี้}") หน้า Club refresh `progressKeys` หลัง Check-in/ยกเลิก/ย้อนหลังของตัวเอง (ของคนอื่นมากับ F9 ใน 020)
- ย้าย `CheckInPhotoImage`, `PhotoViewer` ไป `src/components` และ `checkInPhotoUrl` ไป `src/lib/check-in-photo.ts` เพราะใช้ทั้ง checkins และ progress · ย้าย `GoalType` ไป `src/types/progress.ts` และคำ/ป้ายของรอบไป `src/lib/progress.ts`
- การ์ด Home ตาม `DailyHome`: "{รอบนี้}ของฉัน" + ชิปสถานะ, "X/Y ครั้ง" + แถบ, "🔥 Streak N {หน่วย}", "👥 วันนี้ทำแล้ว X/Y คน" การ์ดที่วันนี้ยังไม่ Check-in เป็นสีเหลือง ใต้คำทักทายมี "วันนี้เหลืออีก N Club ที่ยังไม่ได้ Check-in"
- ไม่มีจำนวนคนออนไลน์ / "ล่าสุด X นาทีที่แล้ว" (F11)

**รอผู้ใช้ยืนยัน (ข้อความ/การแสดงผลที่ Mockup หรือ PRD ไม่ได้กำหนด)**

- กลุ่ม "ทำแล้ว" ในการ์ดวันนี้เป็นรายการ: รูปโปรไฟล์ + ชื่อ + "ทำแล้ว เมื่อ 06:58 น." (+ " · ย้อนหลัง") + Thumbnail รูปที่กดดูรูปเต็มได้ แทนรูปโปรไฟล์ซ้อนกันใน Mockup เพราะ Issue ให้แสดงเวลาและ Thumbnail · กลุ่ม "ยังไม่ทำ" ยังเป็นรูปโปรไฟล์เรียงกันตาม Mockup
- ข้อความว่าง: "ยังไม่มีใครทำวันนี้ เป็นคนแรกเลย!" และ "ทุกคนทำแล้ว 🎉" · Home เมื่อครบทุก Club: "วันนี้ Check-in ครบทุก Club แล้ว 🎉"
- ชิปการ์ด Home: "⚠️ เสี่ยง · เหลือ X วัน" (มาก่อนแม้วันนี้ทำแล้ว), "❌ ไม่ถึงเป้ารอบนี้แล้ว", "✓ วันนี้ทำแล้ว", "🎉 ถึงเป้าแล้ว", "วันนี้ยังไม่ทำ"
- Club รายวัน: หัวกล่องแสดง "ทุกวัน" และชิป "🎯 ถึงเป้าวันนี้ X/Y คน" ไม่มี "เหลือ X วัน"
- ใช้ Emoji ของ Club แทน 👟 ตกแต่งการ์ดวันนี้
