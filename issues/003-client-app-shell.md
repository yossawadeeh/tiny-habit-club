---
id: 003
title: App Shell ฝั่ง Web และ Design Token ของ Look D
status: todo
week: 1
estimate: 1d
risk: low
depends_on: []
branch: feat/client-app-shell
prd: [6.1, 6.2, 7.2, 7.3]
---

## เป้าหมาย

ล้างโค้ดตัวอย่างของ Template แล้วได้โครง Layout, Routing, Design Token และ Component พื้นฐานที่ทุกหน้าใช้ร่วมกัน

## Scope

- [ ] ลบโค้ดตัวอย่าง (`features/cart`, `features/products` และหน้าที่เกี่ยวข้อง)
- [ ] Design Token ของ Look D (สี, ตัวอักษร, ระยะ, มุมโค้ง) ใน Tailwind
- [ ] Layout Desktop: เมนูซ้ายตามข้อ 6.1 (ยังไม่มีรายการ Club จริง)
- [ ] Layout Mobile (< 768px): แถบเมนูล่าง 3 ปุ่ม
- [ ] Route ว่างสำหรับทุกหน้าใน PRD Section 6 และ Route Guard ที่ยังไม่มี Logic (เตรียมไว้ให้ 004)
- [ ] Component พื้นฐาน: Button, Input, Toast (ประมาณ 3 วินาที), Skeleton, Avatar (ตัวอักษรแรกในวงกลมสี ตาม F2 AC4)
- [ ] Utility จัดรูปแบบวันที่และเวลาภาษาไทยตาม PRD Section 7.3

## Acceptance Criteria

- [ ] หน้าตาตรงกับ Tab Look D ในส่วนที่ทำ
- [ ] ที่ 360 / 390 / 768 / 1280 px Layout สลับถูกต้อง
- [ ] Utility วันที่ให้ผล "พ. 25 พ.ย. 2569" และ "06:58 น." (ปี พ.ศ.)

## Test ที่ต้องมี

- [ ] Unit test ของ Utility วันที่และเวลา (รวมปี พ.ศ. และชื่อวันย่อ)
- [ ] Component test ของ Avatar ทั้งแบบมีรูปและไม่มีรูป

## นอก Scope

- Animation (สัปดาห์ 5–6) และ Landing Page

## Notes

- **ต้องเข้าถึง Mockup Look D ได้ก่อนเริ่ม** (Canvas "Tiny Habit Club — MVP Mockups") ถ้ายังเข้าไม่ได้ ให้ตั้งสถานะ `blocked`
