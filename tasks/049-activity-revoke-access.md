---
id: 049
title: ตัดสิทธิ์ทันทีเมื่อออก/ถูกลบ/Club ถูกลบ (MembershipRevoked, ClubDeleted) และ E2E ของ E6
feature: live-activity
kind: story
covers: []
touches: ["US-5.1 AC3, US-5.2 AC2, US-5.3 AC3 ส่วน Real-time"]
status: todo
week: 5
estimate: 0.5d
risk: high # high = รอผู้ใช้โอเคแผนก่อนลงมือ
depends_on: [020]
branch: feat/activity-revoke-access
prd: [US-5.1, US-5.2, US-5.3, RT-S5, E5, E6, E17, PRD-10]
---

## เป้าหมาย

คนที่ออก ถูกลบ หรือ Club ที่ถูกลบ ถูกตัดออกจาก Stream ทันที (ภายใน 2 วินาที) และเห็นข้อความที่ถูกต้อง แยกจาก 020 เพื่อให้ 020 ไม่เกิน 1 วัน

## Scope

- [ ] `shared/events.MembershipRevoked{clubID, userID, reason: left|removed}` และ `ClubDeleted{clubID}` publish หลัง commit จาก usecase ของ 024 (ออก), 025 (ลบสมาชิก), 026 (ลบ Club) ออกแบบให้ WebSocket (039) subscribe ต่อได้
- [ ] ทุก Stream ของผู้ใช้นั้นใน Club นั้นได้ `access.revoked` แล้วปิด · สมาชิกที่เหลือได้ `member.left` / `member.removed` ผ่าน `club_stream_events` (refetch การ์ดวันนี้และเป้าของรอบ)
- [ ] Club ถูกลบ: ส่ง `club.deleted` ตรงผ่าน Hub (ไม่ผ่าน log) แล้วปิดทั้งหมด
- [ ] Web: `access.revoked` → Dialog "คุณไม่ได้เป็นสมาชิกของ Club นี้แล้ว" แล้วกลับ Home · `club.deleted` → "Club นี้ถูกลบแล้ว" แล้วกลับ Home และ Club หายจากเมนูซ้ายและหน้า Home (E6)
- [ ] E2E (Playwright, ใช้ config จาก 020): B เปิดหน้า Club → Owner ลบ Club → B เห็นข้อความและไป Home ภายใน 2 วินาที (E6)

## Acceptance Criteria

- [ ] US-5.1 AC3, US-5.2 AC2 (Real-time) · US-5.3 AC3 · E6 · E5
- [ ] Stream ปิดภายใน 2 วินาที และต่อใหม่ได้ 404

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [ ] Integration: เปิด Stream 2 แท็บ → ออก → ทั้งสองได้ `access.revoked` แล้วปิด · สมาชิกอื่นได้ `member.left` · ถูกลบ → แบบเดียวกันและได้ `member.removed`
- [ ] Integration: สมาชิก 2 คนเปิด Stream → ลบ Club → ได้ `club.deleted` แล้วปิด · ต่อใหม่ได้ 404
- [ ] Web: Dialog และการพากลับ Home
- [ ] E2E ของ E6

## นอก Scope

- Stream, Resume, เหตุการณ์ Check-in (020) · WebSocket (039)

## Notes

- แยกจาก 020 ตามแผนที่ผู้ใช้อนุมัติ (พ. 18 ธ.ค. 2569)
