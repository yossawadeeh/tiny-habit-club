---
id: 040
title: ห้อง Chat ของ Club: ส่ง/รับข้อความ, Ack กันซ้ำ, Resume ตามลำดับ และโหลดประวัติ
feature: group-chat
kind: story
covers: []
touches: ["US-10.1 ขาด AC10 Typing (041)"]
status: in-progress
week: 4
estimate: 1d
risk: high # high = รอผู้ใช้โอเคแผนก่อนลงมือ
depends_on: [039]
branch: feat/group-chat-messages
prd: [US-10.1, RT-W2, RT-W3, RT-W4, RT-W5, RT-W6, E5, E7, E8, E9, E11, E13, US-5.1]
---

## เป้าหมาย

สมาชิกคุยกันในแท็บ Chat ของหน้า Club ได้ ข้อความไม่หาย ไม่ซ้ำ และทุกคนเห็นลำดับเดียวกัน แม้เน็ตหลุดแล้วกดส่งใหม่

## Scope

- [ ] DB / Migration: `chat_messages` (`club_id` FK `ON DELETE CASCADE`, `seq` เรียงต่อ Club ตามลำดับที่ Server ได้รับ, `user_id`, `client_msg_id` unique ต่อ (club, user), `body`, `created_at`)
- [ ] WS `chat.send {clientMsgId, body}` → ตรวจสมาชิก (RT-W2) และความยาว 1–1,000 ตัวอักษร (AC2) → บันทึกก่อนกระจาย (RT-W5) → `chat.ack` ให้ผู้ส่ง (RT-W4) → `chat.message` ให้ทุก Connection ของ Club · `client_msg_id` ซ้ำ → ตอบ ack ของข้อความเดิม ไม่สร้างใหม่ (RT-W3, E9)
- [ ] Resume: Client ส่ง `seq` ล่าสุดตอนเชื่อมต่อ → ได้ข้อความที่พลาดตามลำดับก่อนข้อความสด (RT-W6, E8)
- [ ] API ประวัติ `GET /api/clubs/:clubId/messages?before=` ทีละ 50 (AC8) เห็นทั้งหมดรวมก่อนเข้าร่วม (E13) ชื่อและรูปปัจจุบันของผู้ส่ง (AC3, E11) รวมคนที่ออกไปแล้ว (AC11)
- [ ] UI แท็บ Chat ตาม Mockup: สถานะ "กำลังส่ง" / "ส่งไม่สำเร็จ – ลองใหม่" (AC6), ลองใหม่ใช้ `clientMsgId` เดิม, เลื่อนขึ้นโหลดเก่า, เวลาตาม 7.3, Empty state ตาม 6.2, URL เป็นข้อความธรรมดา
- [ ] Session หมดอายุ: ข้อความค้างแสดง "ส่งไม่สำเร็จ" ไม่หายเงียบ (E7) · ถูกลบขณะพิมพ์ → ส่งไม่สำเร็จและเห็นข้อความตาม E5

## Acceptance Criteria

- [ ] US-10.1 AC1–AC9, AC10.1, AC11 · E5, E7, E8, E9, E11, E13
- [ ] ข้อความหลัง Refresh ตรงกับที่เห็นสด

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [ ] Integration: ส่ง `clientMsgId` เดิม 2 ครั้ง → 1 แถว และ ack เดียวกัน (E9)
- [ ] Integration: หลุดระหว่างเพื่อนส่ง 20 ข้อความ → ต่อใหม่ได้ครบ 20 ตามลำดับ ไม่ซ้ำ (E8)
- [ ] Integration: ส่งพร้อมกัน 2 คน → `seq` ตรงลำดับ commit · คนนอก/คนที่ออกแล้วส่งไม่ได้
- [ ] ความยาว 0 และ 1,001 ตัวอักษรถูกปฏิเสธ
- [ ] Web: สถานะกำลังส่ง/ส่งไม่สำเร็จ/ลองใหม่, โหลดเก่า
- [ ] E2E (Playwright): 2 คนคุยกัน, ตัดเน็ต B แล้วต่อใหม่ได้ข้อความครบ

## นอก Scope

- Typing Indicator (041) · แก้/ลบข้อความ, Read Receipt, Unread (AC10.1)

## Notes

- **แผนอนุมัติแล้ว (ผู้ใช้, พ. 18 ธ.ค. 2569):** `seq` จาก `clubs.chat_seq` ใต้ row lock ใน transaction เดียวกับการบันทึก · `client_msg_id` ซ้ำ → ack เดิม · Resume ด้วย `seq` ล่าสุด · ประวัติทีละ 50 ผ่าน cursor `before` · ข้อความที่ผู้ใช้เห็นตาม PRD/Mockup ถ้าไม่ชัดเลือกแบบแนะนำแล้วจดในลิสต์รอยืนยัน
