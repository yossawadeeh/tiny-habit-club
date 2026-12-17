---
id: 029
title: รวม Query สรุป Club ของหน้า Home ให้ไม่ขึ้นกับจำนวน Club
feature: club
kind: perf
touches: [US-3.3]
status: todo
week: 5
estimate: 0.5d
risk: low
depends_on: [015]
branch: perf/club-batch-home-summaries
prd: [US-3.3]
---

## เป้าหมาย

`GET /api/clubs` (หน้า Home) ใช้จำนวน Query คงที่ไม่ว่าผู้ใช้จะมีกี่ Club ตอนนี้ `clubRepository.summarize` ยิง 4 Query ต่อ Club (นับสมาชิก, เป้าปัจจุบัน, เป้าที่รอเริ่ม, Check-in วันนี้ของฉัน) ซึ่ง 008 ตั้งใจไว้ว่ารับได้ใน MVP เพราะมีไม่เกิน 20 Club (สูงสุดราว 80 Query ต่อครั้ง)

## Scope

- [ ] Repository: `ListForUser` ดึงจำนวนสมาชิก เป้า และ Check-in วันนี้ของทุก Club ในชุดเดียว (`IN (...)`) แทนการเรียก `summarize` ทีละ Club
- [ ] คง `FindForMember` ไว้แบบเดิมได้ (Club เดียว)

## Acceptance Criteria

- [ ] ผลลัพธ์ของ `GET /api/clubs` เหมือนเดิมทุก Field
- [ ] จำนวน Query เท่ากันเมื่อมี 1 Club และ 3 Club

## Test ที่ต้องมี

- [ ] แก้ `TestHomeProgressQueriesDoNotGrowWithClubs` ให้ไม่ต้องมี `summaryQueriesPerClub` แล้ว (จำนวน Query ต้องเท่ากัน)

## นอก Scope

- เปลี่ยนรูปแบบ Response

## Notes

พบระหว่างทำ 015 (Integration test นับ Query): หน้า Club ใช้ 10 Query คงที่ทั้ง 2 และ 30 คน แต่หน้า Home ใช้ 10 Query สำหรับ 1 Club และ 18 สำหรับ 3 Club ส่วนที่ 015 เพิ่มเข้าไปไม่ทำ Query ต่อ Club

เพิ่มจากรีวิว 015: `ClubToday` และ Home โหลด Check-in ทั้งหมดตั้งแต่วันเข้าร่วมเพื่อคำนวณ Streak (Club รายวัน 30 คนครบปี ≈ 11,000 แถวต่อครั้ง และ refetch ทุกครั้งที่กลับมาที่แท็บ) ถ้าช้าให้จำกัดช่วงหรือเก็บ Streak ไว้ล่วงหน้า · `ClubToday` โหลดเป้าซ้ำกับ `FindForMember` 1 Query · `ClubUsecase.ListMine` ไม่มีผู้เรียกแล้ว
