---
id: 056
title: หัวห้อง Chat แสดง "🟢 … อยู่ในห้อง" ตาม Mockup
feature: online-presence
kind: story
touches: ["US-11.1 ส่วนหัวห้อง Chat"]
status: todo
week: 6
estimate: 0.5d
risk: low
depends_on: [042, 040]
branch: feat/chat-room-presence-header
prd: [US-11.1, US-10.1]
---

## เป้าหมาย

หัวห้อง Chat แสดงว่าใครออนไลน์อยู่ ตาม Mockup แท็บ Chat (ที่ 042 ยังไม่ได้ทำ เพราะ Chat ตอนนั้นยังไม่มีรายชื่อสมาชิก)

## Scope

- [ ] ดู Mockup แท็บ Chat และ PRD US-11.1 (ค้น `docs/product/requirements.md`) แล้วทำหัวห้อง "🟢 N คนอยู่ในห้อง" หรือรูปแบบที่ Mockup ระบุ โดยใช้ข้อมูลจาก `use-club-presence` (ไม่เรียก API เพิ่ม)
- [ ] ข้อที่ PRD/Mockup ไม่ระบุ (รูปแบบเมื่อมี 0/1/หลายคน, นับตัวเองไหม) ให้เลือกตามที่แนะนำและจดในลิสต์รอยืนยัน
- [ ] ใช้ Motion ที่มีอยู่แล้ว (047) ถ้า PRD ระบุ ไม่เพิ่ม Animation ใหม่

## Acceptance Criteria

- [ ] หัวห้อง Chat แสดงจำนวน/รายชื่อคนออนไลน์ตามจริง และเปลี่ยนตามสถานะสด (เปิด/ปิดแท็บของเพื่อน)

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [ ] Web unit: แสดงจำนวนถูกต้อง, เปลี่ยนเมื่อมี `presence.online/offline`, ไม่มีคนออนไลน์, ไม่เกิด import ข้าม feature (hook ใช้จาก `src/hooks`)

## นอก Scope

- ซ่อนสถานะออนไลน์ (US-11.1 AC6)

## Notes

- สร้างจากรายงาน 042 (18 ธ.ค. 2569) ส่วน M6 (จุดออนไลน์กะพริบ) ทำไปแล้วใน 047
