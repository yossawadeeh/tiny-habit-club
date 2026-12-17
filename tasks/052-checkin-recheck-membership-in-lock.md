---
id: 052
title: Check-in ตรวจสมาชิกซ้ำใต้ล็อก Club (ไม่ให้ Check-in ลงหลังออกจาก Club)
feature: check-in
kind: fix
covers: []
touches: []
status: in-progress
week: 5
estimate: 0.5d
risk: medium
depends_on: [049]
branch: fix/checkin-recheck-membership
prd: [BR-M6, US-5.1, US-5.2, US-6.1]
---

## เป้าหมาย

คนที่ออกหรือถูกลบจาก Club แล้ว Check-in ไม่ได้อีกแม้กดพร้อมกันพอดี และสมาชิกที่เหลือไม่เห็นเหตุการณ์ Check-in ของคนนั้นหลัง `member.left` / `member.removed` (BR-M6)

## Scope

- [ ] API: `Create`, `EditMessage` และ `Cancel` ใน `checkin.implem.go` ตอนนี้ตรวจสมาชิกก่อน `LockClub` แล้วไม่ตรวจซ้ำใน `ClubEventLog.Record` จึงอาจ commit Check-in หลัง `member.left` ได้ (ผิด BR-M6) · แก้: ตรวจ `IsActiveMember` ซ้ำในฟังก์ชัน change ของ `Record` แต่ละตัว (หลังได้ล็อกแล้ว) ถ้าไม่เป็นสมาชิกให้คืน `repository.ErrNotFound` แล้วตอบ `CLUB_NOT_FOUND`

## Acceptance Criteria

- [ ] BR-M6: หลังออก/ถูกลบ commit แล้ว Check-in, แก้ข้อความ และยกเลิก ของคนนั้นได้ `CLUB_NOT_FOUND` เสมอ แม้ส่งพร้อมกัน
- [ ] ไม่มีเหตุการณ์ `checkin.*` ของคนนั้นใน log หลัง `member.left` / `member.removed` ของเขา

## Test ที่ต้องมี

- [ ] Unit: change func ของ `Record` เห็นว่าไม่เป็นสมาชิกแล้ว → `CLUB_NOT_FOUND` และไม่มีเหตุการณ์ลง log
- [ ] Integration: ทำให้ `club_delete_race.integration_test.go` เข้มขึ้น ตอนนี้ยอมรับ ออก 200 + Check-in 201 พร้อมกัน ให้ตรวจว่าถ้าทั้งคู่สำเร็จ เหตุการณ์ `checkin.created` ของคนนั้นต้องมาก่อน `member.left` ใน `club_stream_events` เสมอ (ไม่มี Check-in หลังออก)

## นอก Scope

- การตัด Stream ตอนเสียสิทธิ์ (049) · WebSocket (039)

## Notes

- พบจากรีวิวของ 049 (S1) เป็นช่องที่มีมาก่อน 049 จึงแยกเป็น Task ใหม่ตามกติกา "เจองานนอก Scope → สร้าง Task ใหม่"
