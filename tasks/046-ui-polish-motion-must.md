---
id: 046
title: Animation M1–M3 (Check-in สำเร็จ, Activity ใหม่, สถานะวันนี้) และโหมดลดการเคลื่อนไหว
feature: ui-polish
kind: story
status: todo
week: 6
estimate: 1d
risk: medium
depends_on: [021]
branch: feat/ui-polish-motion-must
prd: [PRD-7.1]
---

## เป้าหมาย

Animation ระดับ Must ตาม 7.1 และ Motion Prototype ใน Mockup โดยเคารพ `prefers-reduced-motion`

## Scope

- [ ] M1: ปุ่มเด้งเป็น ✅, 🎉 ลอย, ตัวเลขนับขึ้น, แถบเติม (≤ 1.2 วินาที) เล่นหลังบันทึกสำเร็จเท่านั้น
- [ ] M2: Activity ใหม่เลื่อนเข้าจากบนพร้อมไฮไลต์ ~1 วินาที
- [ ] M3: รูปสมาชิกย้ายไปกลุ่ม "ทำแล้ว" และ X/Y นับขึ้น
- [ ] ใช้แค่ `transform` / `opacity`, ease-out, 150–250ms · ลดการเคลื่อนไหว → เหลือแค่สี/จาง

## Acceptance Criteria

- [ ] M1–M3 ตาม 7.1 · บันทึกไม่สำเร็จไม่เล่น M1 · เปิดโหมดลดการเคลื่อนไหวแล้วไม่มีการเคลื่อนที่

## Test ที่ต้องมี

- [ ] Web unit: M1 ไม่เล่นเมื่อ mutation fail · reduced-motion ปิดคลาสเคลื่อนที่ (mock matchMedia)

## นอก Scope

- M4–M7 (047)

## Notes
