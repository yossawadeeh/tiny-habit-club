---
id: 043
title: Script รีเซ็ตรหัสผ่านโดยผู้ดูแล และบังคับตั้งรหัสใหม่หลัง Login
feature: admin-password-reset
kind: story
covers: [US-12.1]
touches: []
status: todo
week: 5
estimate: 0.5d
risk: medium
depends_on: []
branch: feat/admin-password-reset
prd: [US-12.1, US-1.3]
---

## เป้าหมาย

ผู้ดูแลรันคำสั่งบน Server เพื่อออกรหัสผ่านชั่วคราวให้ผู้ใช้ที่ลืม ผู้ใช้ Login ด้วยรหัสนั้นแล้วต้องตั้งรหัสใหม่ก่อนใช้งานต่อ

## Scope

- [ ] CLI (cobra) เช่น `api admin reset-password --email <email>`: สุ่มรหัสชั่วคราว พิมพ์ออกจอครั้งเดียว, Hash เก็บ, ตั้ง `must_change_password`, revoke ทุก Session (AC2, AC3)
- [ ] DB / Migration: คอลัมน์ `must_change_password`
- [ ] API: ผู้ใช้ที่ต้องเปลี่ยนรหัสเรียก API อื่นไม่ได้ (error ภาษาไทยผ่าน `AppError`) ยกเว้นเปลี่ยนรหัส/Logout/me
- [ ] UI: หลัง Login ถ้าต้องเปลี่ยนรหัส พาไปหน้า "ตั้งรหัสผ่านใหม่" (ใช้ฟอร์มเดียวกับ US-1.3) แล้วค่อยเข้า Home (AC4)
- [ ] เพิ่มคำสั่งใน CLAUDE.md / README ของ api

## Acceptance Criteria

- [ ] US-12.1 AC1–AC5

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [ ] Integration: รัน reset → Session เดิมใช้ไม่ได้, Login ด้วยรหัสชั่วคราวได้, API อื่นถูกปฏิเสธจนกว่าจะเปลี่ยนรหัส
- [ ] Email ที่ไม่มีในระบบ → CLI ออกด้วย error
- [ ] Web: Login แล้วถูกพาไปหน้าตั้งรหัสใหม่ และเข้าหน้าอื่นไม่ได้

## นอก Scope

- หน้า Admin UI, ส่ง Email (C #11)

## Notes
