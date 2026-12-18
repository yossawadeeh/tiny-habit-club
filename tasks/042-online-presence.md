---
id: 042
title: Online Presence และ Last seen ในหน้า Club (หลายแท็บนับ 1 คน)
feature: online-presence
kind: story
covers: [US-11.1]
touches: []
status: in-progress
week: 4
estimate: 1d
risk: high # high = รอผู้ใช้โอเคแผนก่อนลงมือ
depends_on: [039]
branch: feat/online-presence
prd: [US-11.1, RT-W7, RT-W8, RT-W9, RT-W13, E17]
---

## เป้าหมาย

ในหน้า Club เห็นว่าใครออนไลน์ (จุดเขียว + "ออนไลน์ X คน") และคนที่ออฟไลน์แสดง "ออนไลน์ล่าสุด …"

## Scope

- [ ] Presence นับตามผู้ใช้ ไม่ใช่ Connection (RT-W8): ออนไลน์เมื่อมี Connection ของ Club อย่างน้อย 1 (AC1, AC4, E17)
- [ ] ออฟไลน์เมื่อ Connection สุดท้ายปิด หรือ Heartbeat ขาดเกิน 30 วินาที (AC3, RT-W7) · ตัดสิทธิ์แล้วหายจากรายชื่อ (RT-W9)
- [ ] DB / Migration: เก็บ `last_seen_at` ต่อ (club, user) เมื่อ Connection สุดท้ายปิด แล้วส่งพร้อมสถานะออฟไลน์ (RT-W13)
- [ ] WS: snapshot ตอนเชื่อมต่อ + `presence.online` / `presence.offline {lastSeenAt}`
- [ ] UI ตาม Mockup: จุดเขียวที่รูปสมาชิก, "ออนไลน์ X คน", Last seen แบบสัมพัทธ์ เกิน 7 วันเป็นวันที่ตาม 7.3 (AC5)

## Acceptance Criteria

- [ ] US-11.1 AC1–AC6 · E17 · RT-W8, RT-W13

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [ ] Integration: 2 แท็บ ปิด 1 → ยังออนไลน์ · ปิดแท็บสุดท้าย → ออฟไลน์ + `last_seen_at`
- [ ] Heartbeat ขาด → ออฟไลน์ภายใน 30 วินาที (clock ปลอม)
- [ ] Web: ข้อความ Last seen (นาที/ชั่วโมง/วัน/เกิน 7 วัน) ใช้เวลา Asia/Bangkok
- [ ] E2E: A เปิด 2 แท็บ ปิด 1 → B ยังเห็นจุดเขียว

## นอก Scope

- ซ่อนสถานะออนไลน์ (AC6) · Presence ในหน้า Home

## Notes

- Mockup Last seen ต้องเช็กข้อความ ถ้ารูปแบบเวลาสัมพัทธ์ไม่มีใน 7.3 ให้เลือกแบบที่แนะนำแล้วจดไว้ในลิสต์รอยืนยัน
- **แผนอนุมัติแล้ว (ผู้ใช้, พ. 18 ธ.ค. 2569):** นับ Connection ต่อ (club, user) ใน Hub · คอลัมน์ `last_seen_at` ในตารางสมาชิก Club (ไม่สร้างตารางใหม่) · snapshot ตอนต่อ + `presence.online/offline` · ข้อความ Last seen ที่เสนอ (รอยืนยัน): "เมื่อสักครู่" (<1 นาที), "N นาทีที่แล้ว", "N ชั่วโมงที่แล้ว", "N วันที่แล้ว", เกิน 7 วันเป็นวันที่ตาม 7.3
