---
id: 055
title: Dialog/Bottom Sheet ติด Focus trap + inert พื้นหลัง และ Toast ไม่ถูกบัง
feature: ui-polish
kind: fix
status: review
week: 6
estimate: 0.5d
risk: low
depends_on: [045]
branch: fix/ui-dialog-focus-trap
prd: [PRD-7.2, PRD-6.2]
covers: []
touches: []
---

## เป้าหมาย

เก็บเรื่อง a11y ที่ผู้รีวิว 045 พบ: `Dialog` กลาง (และ Bottom Sheet บัญชีบนมือถือที่ใช้ตัวเดียวกัน) ไม่มี Focus trap ทำให้กด Tab ไปโดนปุ่มด้านหลัง (ปุ่ม Check-in ที่ตรึง, เมนูล่าง) และ Toast ที่ขึ้นขณะเปิด Dialog อยู่หลังฉากมืด

## Scope

- [x] `apps/web/src/components/dialog.tsx`: Focus trap (Tab/Shift+Tab วนอยู่ใน Dialog), คืน Focus ให้ปุ่มที่เปิด (ทำอยู่แล้ว ให้คงไว้), ตั้งพื้นหลังเป็น `inert` (หรือ `aria-hidden`) ขณะเปิด, Esc และคลิกฉากหลังยังปิดได้เหมือนเดิม
- [x] Toast แสดงเหนือ Dialog (ปรับ z-index หรือย้าย container) โดยไม่ขวางการใช้งาน Dialog
- [x] ไม่เพิ่ม dependency ถ้าทำเองได้ไม่ซับซ้อน (ถ้าเพิ่ม ให้ระบุเหตุผลใน Notes)

## Acceptance Criteria

- [x] เปิด Dialog แล้ว Tab ไม่หลุดออกไปหลัง Dialog · ปิดแล้วโฟกัสกลับที่เดิม
- [x] Toast ขณะเปิด Dialog มองเห็นและไม่ถูกบัง

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [x] Web unit: Focus trap (Tab/Shift+Tab วน), `inert` พื้นหลัง, คืนโฟกัสเมื่อปิด, Esc/ฉากหลัง ยังปิดได้
- [x] Web unit: Toast render เหนือ Dialog

## นอก Scope

- เปลี่ยนหน้าตาหรือ Animation ของ Dialog

## Notes

- สร้างจากรายงานรีวิว 045 (18 ธ.ค. 2569)
- ทำเอง ไม่เพิ่ม dependency: Focus trap ด้วย keydown Tab บน window (เฉพาะ Dialog บนสุด), `inert` ตั้งที่ลูกตรงของ `<body>` ทั้งหมดยกเว้น backdrop ของ Dialog เอง และ `[data-toast-region]` แล้วถอดคืนตอนปิด (Dialog ซ้อนกัน: ตัวล่างถูก inert)
- Toast container ย้ายเป็น `z-[70]` (Dialog = z-50) และไม่ถูก inert จึงเห็นและอ่านได้ขณะเปิด Dialog (ยังเป็น pointer-events-none)
- ผลตรวจ: test:web 517 ผ่าน (65 ไฟล์), typecheck ผ่าน, lint ผ่าน ไม่มี Story ที่ covers/touches (งาน a11y)
- `LogoutDialog` ใน features/auth ใช้ overlay ของตัวเอง ไม่ใช่ `Dialog` จึงยังไม่มี Focus trap (นอก Scope ตามที่เขียนไว้ ควรเปิด Task ใหม่ถ้าต้องการ)

### รอคุณยืนยัน

- ไม่มี
