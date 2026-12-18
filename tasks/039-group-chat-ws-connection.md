---
id: 039
title: WebSocket Connection ของ Club (ADR 0005, ยืนยันตัวตน, Heartbeat, ตัดสิทธิ์ทันที)
feature: group-chat
kind: story
covers: []
touches: ["US-10.1 ส่วน Connection (ข้อความอยู่ 040, Typing อยู่ 041)"]
status: in-progress
week: 4
estimate: 1d
risk: high # high = รอผู้ใช้โอเคแผนก่อนลงมือ
depends_on: [020, 049]
branch: feat/group-chat-ws-connection
prd: [US-10.1, RT-W1, RT-W2, RT-W7, RT-W9, RT-W10, E5, E7, E12, E17, PRD-10]
---

## เป้าหมาย

มีท่อ WebSocket ต่อ Club ที่ปลอดภัย ใช้ร่วมกันได้ทั้ง Chat (040–041) และ Presence (042): เปิดได้เฉพาะสมาชิก, ตรวจจับสายตาย และถูกตัดทันทีเมื่อสิทธิ์หาย

## Scope

- [ ] ADR 0005: Real-time ในโปรเซสเดียว (Hub ของ SSE จาก 020 + Hub ของ WebSocket) รูปแบบข้อความ (`type`, `id`, `payload`), การเชื่อมกับ `shared/events` (MembershipRevoked, ClubDeleted, SessionRevocations) และข้อกำหนดต่อ Proxy (Heartbeat, `Upgrade`) — ดู `banana list` ก่อนเลือก library
- [ ] API `GET /api/clubs/:clubId/ws` พร้อม `.Doc(...)`: ผ่าน cookie middleware, ตรวจสมาชิก active ก่อน Upgrade (คนนอก 404, ไม่ Login 401 — E12, RT-W1) และตรวจ Origin
- [ ] Hub WebSocket ต่อ Club: หลาย Connection ต่อผู้ใช้ได้ (E17)
- [ ] Heartbeat สองทาง (ping/pong) ตรวจสายตายภายใน 30 วินาที (RT-W7) ใช้ `utils.Clock` / interval ที่ฉีดได้
- [ ] ตัดสิทธิ์: ออก, ถูกลบ → `access.revoked` แล้วปิด · Club ถูกลบ → `club.deleted` แล้วปิด · Logout/เปลี่ยนรหัส/Session หมดอายุ → ปิด (RT-W9, RT-W10)
- [ ] Web: ตัวเชื่อม WebSocket ระดับหน้า Club ต่อใหม่แบบเว้นระยะเพิ่มขึ้น, ใช้ Dialog ตัดสิทธิ์ตัวเดียวกับ 020, Session หมดอายุ → ลองต่ออายุแล้วต่อใหม่ ไม่สำเร็จไปหน้า Login (E7)

## Acceptance Criteria

- [ ] RT-W1, RT-W2 (ส่วนเข้าห้อง), RT-W7, RT-W9, RT-W10 · E12 · E17
- [ ] Connection ของคนที่ออก/ถูกลบ หรือของ Club ที่ถูกลบ ปิดภายใน 2 วินาที
- [ ] ADR 0005 merged

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [ ] Integration: คนนอก 404 / ไม่ Login 401 ก่อน Upgrade
- [ ] Integration: 2 Connection → ออกจาก Club → ทั้งสองได้ `access.revoked` แล้วปิด · ลบ Club → `club.deleted`
- [ ] Logout ขณะเปิดอยู่ → ปิด · ไม่ตอบ pong → ปิดภายใน 30 วินาที (clock ปลอม)
- [ ] Web: ต่อใหม่แบบเว้นระยะ, Dialog ตัดสิทธิ์

## นอก Scope

- ส่งข้อความ (040), Typing (041), Presence (042)

## Notes

- **แผนอนุมัติแล้ว (ผู้ใช้, พ. 18 ธ.ค. 2569):** library `coder/websocket` (ใช้ `context` ตรง, เขียนพร้อมกันได้ปลอดภัย, มี `Ping(ctx)`) · ping ทุก 20 วินาที ไม่ได้ pong ใน 30 วินาทีปิด (clock ฉีดได้) · ตรวจ Session ซ้ำทุก Heartbeat ปิดช่องโหว่ CLI ของ 043 และปฏิเสธ Session ที่ต้องเปลี่ยนรหัส · ตัดสิทธิ์ผ่าน event เดียวกับ 049 · ตัวเชื่อม Web ที่ `src/service/` · 401 → ต่ออายุแล้วต่อใหม่ ไม่ได้ไป Login (E7) · ไม่มีข้อความใหม่ที่ผู้ใช้เห็น
