---
id: 029
title: รวม Query สรุป Club ของหน้า Home ให้ไม่ขึ้นกับจำนวน Club
feature: club
kind: perf
touches: [US-3.3]
status: done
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

- [x] Repository: `ListForUser` ดึงจำนวนสมาชิก เป้า และ Check-in วันนี้ของทุก Club ในชุดเดียว (`IN (...)`) แทนการเรียก `summarize` ทีละ Club
- [x] คง `FindForMember` ไว้แบบเดิมได้ (Club เดียว)

## Acceptance Criteria

- [x] ผลลัพธ์ของ `GET /api/clubs` เหมือนเดิมทุก Field
- [x] จำนวน Query เท่ากันเมื่อมี 1 Club และ 3 Club

## Test ที่ต้องมี

- [x] แก้ `TestHomeProgressQueriesDoNotGrowWithClubs` ให้ไม่ต้องมี `summaryQueriesPerClub` แล้ว (จำนวน Query ต้องเท่ากัน)

## นอก Scope

- เปลี่ยนรูปแบบ Response

## Notes

พบระหว่างทำ 015 (Integration test นับ Query): หน้า Club ใช้ 10 Query คงที่ทั้ง 2 และ 30 คน แต่หน้า Home ใช้ 10 Query สำหรับ 1 Club และ 18 สำหรับ 3 Club ส่วนที่ 015 เพิ่มเข้าไปไม่ทำ Query ต่อ Club

เพิ่มจากรีวิว 015: `ClubToday` และ Home โหลด Check-in ทั้งหมดตั้งแต่วันเข้าร่วมเพื่อคำนวณ Streak (Club รายวัน 30 คนครบปี ≈ 11,000 แถวต่อครั้ง และ refetch ทุกครั้งที่กลับมาที่แท็บ) ถ้าช้าให้จำกัดช่วงหรือเก็บ Streak ไว้ล่วงหน้า · `ClubToday` โหลดเป้าซ้ำกับ `FindForMember` 1 Query · `ClubUsecase.ListMine` ไม่มีผู้เรียกแล้ว

### ผลการทำ (พฤ. 18 ธ.ค. 2569)

- `clubRepository.ListForUser` ใช้ `summarizeAll`: 4 Query คงที่ (รายการ Club, นับสมาชิก `GROUP BY`, เป้าทั้งหมดของทุก Club, Check-in วันนี้ของฉัน) แล้วเลือกเป้าปัจจุบัน/เป้าที่รอเริ่มในโค้ดตามเงื่อนไขเดิม (`effective_from <= วันนี้` ล่าสุด / `> วันนี้` แรกสุด) · `FindForMember` ยังใช้ `summarize` เดิม
- `GET /api/clubs`: 10 Query ทั้ง 1 และ 3 Club (เดิม 10 / 18) · `TestHomeProgressQueriesDoNotGrowWithClubs` ตอนนี้ตรวจว่าเท่ากัน (Fail ก่อนแก้ด้วย 10 vs 18)
- Test ใหม่ `TestListForUserMatchesFindForMember`: 3 Club ที่ต่างกัน (มีเพื่อน + เป้ารอเริ่ม, มี Check-in วันนี้, เป้าเก่าถูกแทน) ทุก Field ตรงกับผลของ `FindForMember`
- ผลตรวจ: `pnpm test:api` 205 pass · `pnpm test:api:integration` 237 pass · `pnpm lint:api` และ `go vet -tags integration ./...` ผ่าน
- Test ใหม่เพิ่มสมาชิกด้วยการ insert แถว `club_members` ตรง ๆ (ไม่เรียก `Join`) เพื่อไม่ชนกับ signature ใหม่ของ 031
- ยังไม่ได้ทำเรื่อง Streak โหลด Check-in ทั้งหมด (ใน Notes ด้านบน) เพราะไม่อยู่ใน Scope/AC ของ Task นี้
- ไม่มีจุดที่ผู้ใช้เห็นเปลี่ยน จึงไม่มี "รอคุณยืนยัน"

- **ตรวจแบบอิสระ (Sonnet medium, ศ. 18 ธ.ค. 2569):** ไม่พบ BLOCKER/SHOULD-FIX · แก้ NIT 1 แล้ว: เพิ่มกรณีสมาชิกที่ออกไปแล้ว และ Check-in ของเพื่อนวันเดียวกัน ใน `TestListForUserMatchesFindForMember` · ไม่แก้ NIT 2 (ErrNotFound ไม่บอก Club — พฤติกรรมเดิม) และ NIT 3 (ดึงเป้าทั้งหมด — ผู้ใช้มีไม่เกิน 20 Club ยอมรับได้ใน MVP)
