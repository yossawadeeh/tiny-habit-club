---
id: 055
title: Dialog/Bottom Sheet ติด Focus trap + inert พื้นหลัง และ Toast ไม่ถูกบัง
feature: ui-polish
kind: fix
status: todo
week: 6
estimate: 0.5d
risk: low
depends_on: [045]
branch: fix/ui-dialog-focus-trap
prd: [PRD-7.2, PRD-6.2]
---

## เป้าหมาย

เก็บเรื่อง a11y ที่ผู้รีวิว 045 พบ: `Dialog` กลาง (และ Bottom Sheet บัญชีบนมือถือที่ใช้ตัวเดียวกัน) ไม่มี Focus trap ทำให้กด Tab ไปโดนปุ่มด้านหลัง (ปุ่ม Check-in ที่ตรึง, เมนูล่าง) และ Toast ที่ขึ้นขณะเปิด Dialog อยู่หลังฉากมืด

## Scope

- [ ] `apps/web/src/components/dialog.tsx`: Focus trap (Tab/Shift+Tab วนอยู่ใน Dialog), คืน Focus ให้ปุ่มที่เปิด (ทำอยู่แล้ว ให้คงไว้), ตั้งพื้นหลังเป็น `inert` (หรือ `aria-hidden`) ขณะเปิด, Esc และคลิกฉากหลังยังปิดได้เหมือนเดิม
- [ ] Toast แสดงเหนือ Dialog (ปรับ z-index หรือย้าย container) โดยไม่ขวางการใช้งาน Dialog
- [ ] ไม่เพิ่ม dependency ถ้าทำเองได้ไม่ซับซ้อน (ถ้าเพิ่ม ให้ระบุเหตุผลใน Notes)

## Acceptance Criteria

- [ ] เปิด Dialog แล้ว Tab ไม่หลุดออกไปหลัง Dialog · ปิดแล้วโฟกัสกลับที่เดิม
- [ ] Toast ขณะเปิด Dialog มองเห็นและไม่ถูกบัง

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [ ] Web unit: Focus trap (Tab/Shift+Tab วน), `inert` พื้นหลัง, คืนโฟกัสเมื่อปิด, Esc/ฉากหลัง ยังปิดได้
- [ ] Web unit: Toast render เหนือ Dialog

## นอก Scope

- เปลี่ยนหน้าตาหรือ Animation ของ Dialog

## Notes

- สร้างจากรายงานรีวิว 045 (18 ธ.ค. 2569)
