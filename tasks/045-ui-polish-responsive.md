---
id: 045
title: Responsive ที่ 360 / 390 / 768 / 1280 px ทุกหน้า ตาม PRD 7.2
feature: ui-polish
kind: story
status: todo
week: 5
estimate: 1d
risk: medium
depends_on: [044]
branch: feat/ui-polish-responsive
prd: [PRD-7.2, PRD-6.1]
---

## เป้าหมาย

ใช้งานได้ดีทั้งมือถือ Tablet และ Desktop ตาม Breakpoint และตาราง "แต่ละหน้าเมื่อจอแคบ" ใน 7.2

## Scope

- [ ] ไล่ทุกหน้าที่ 4 ความกว้าง เทียบตาราง 7.2 (แท็บ วันนี้/Activity/Chat, ปุ่ม Check-in ตรึงล่าง, Bottom Sheet, เมนูซ้ายย่อที่ Tablet, ปฏิทินเลื่อนแนวนอน)
- [ ] กติกา: ปุ่ม ≥ 44×44px, ไม่มี scroll แนวนอนทั้งหน้า, ตัวหนังสือ ≥ 14px บนมือถือ
- [ ] จดผลเป็นตารางหน้า × ความกว้างใน Notes พร้อมภาพหน้าจอ

## Acceptance Criteria

- [ ] ทุกหน้าผ่านที่ 360, 390, 768, 1280 px ตามกติกา 7.2

## Test ที่ต้องมี

- [ ] Playwright: ตรวจไม่มี scroll แนวนอนทั้งหน้า และขนาดปุ่ม ≥ 44px ที่ 360 px ของหน้าหลัก (อนุโลมตาม E2E policy เพราะต้องใช้ layout จริง)

## นอก Scope

- Animation (046–047)

## Notes
