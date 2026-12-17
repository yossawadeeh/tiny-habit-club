---
id: 043
title: Script รีเซ็ตรหัสผ่านโดยผู้ดูแล และบังคับตั้งรหัสใหม่หลัง Login
feature: admin-password-reset
kind: story
covers: [US-12.1]
touches: []
status: review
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

- [x] CLI (cobra) เช่น `api admin reset-password --email <email>`: สุ่มรหัสชั่วคราว พิมพ์ออกจอครั้งเดียว, Hash เก็บ, ตั้ง `must_change_password`, revoke ทุก Session (AC2, AC3)
- [x] DB / Migration: คอลัมน์ `must_change_password`
- [x] API: ผู้ใช้ที่ต้องเปลี่ยนรหัสเรียก API อื่นไม่ได้ (error ภาษาไทยผ่าน `AppError`) ยกเว้นเปลี่ยนรหัส/Logout/me
- [x] UI: หลัง Login ถ้าต้องเปลี่ยนรหัส พาไปหน้า "ตั้งรหัสผ่านใหม่" (ใช้ฟอร์มเดียวกับ US-1.3) แล้วค่อยเข้า Home (AC4)
- [x] เพิ่มคำสั่งใน CLAUDE.md / README ของ api

## Acceptance Criteria

- [x] US-12.1 AC1–AC5

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [x] Integration: รัน reset → Session เดิมใช้ไม่ได้, Login ด้วยรหัสชั่วคราวได้, API อื่นถูกปฏิเสธจนกว่าจะเปลี่ยนรหัส
- [x] Email ที่ไม่มีในระบบ → CLI ออกด้วย error
- [x] Web: Login แล้วถูกพาไปหน้าตั้งรหัสใหม่ และเข้าหน้าอื่นไม่ได้

## นอก Scope

- หน้า Admin UI, ส่ง Email (C #11)

## Notes

### ผลการทำ (พฤ. 18 ธ.ค. 2569)

- **CLI:** `go -C apps/api run ./cmd/app admin reset-password --email <email>` (`cmd/app/admin.go`) พิมพ์รหัสชั่วคราวครั้งเดียว (12 ตัว จากตัวอักษรที่ไม่สับสน 0/O/1/l/I, ไม่เก็บหรือ log) · Email ไม่มีในระบบ → `Error: no user with email ...` exit 1 · ไม่ใส่ `--email` → error ของ cobra
- **DB:** migration `20261218020000_add_users_must_change_password` · `UserRepository.ResetToTemporary` (ตั้ง hash + flag + revoke ทุก Session ใน transaction เดียว) และ `UpdatePassword` ล้าง flag
- **Usecase:** `AdminUsecase.ResetPassword` → `ResetToTemporary` (Server ที่รันอยู่ปฏิเสธ Session เดิมทันทีเพราะตรวจ Session ทุก Request) · ตอนต้องเปลี่ยนรหัส `ChangePassword` ไม่รับรหัสใหม่ที่ซ้ำรหัสชั่วคราว → 400 `PASSWORD_SAME_AS_TEMPORARY` "รหัสผ่านใหม่ต้องไม่ซ้ำกับรหัสผ่านชั่วคราว"
- **API:** `Principal.MustChangePassword` · `RequireAuth` ตอบ 403 `PASSWORD_CHANGE_REQUIRED` "กรุณาตั้งรหัสผ่านใหม่ก่อนใช้งานต่อ" ทุก Route ยกเว้น `GET /api/auth/me`, `PUT /api/auth/password` (Logout/Refresh ไม่ผ่าน RequireAuth อยู่แล้ว) · `UserResponse.mustChangePassword`
- **UI:** `RequireAuth` พาไป `/account/password` จนกว่าจะเปลี่ยนรหัส · หน้าเดียวกับ US-1.3 แต่หัวข้อ "🔑 ตั้งรหัสผ่านใหม่", ช่อง "รหัสผ่านชั่วคราว", กล่องแจ้งเหตุผล, ไม่มีปุ่มยกเลิก, ไม่มีกล่อง "อุปกรณ์อื่นจะถูกออกจากระบบ", ปุ่ม "ตั้งรหัสผ่านใหม่" สำเร็จแล้วไป Home (AC4) · หลัง Login และจากหน้า `/join/:token` ก็พาไปหน้าตั้งรหัสใหม่ไม่ว่า `next` เป็นอะไร (`signedInPath`) · ไม่แสดงรายการ Club ในเมนู (ไม่ยิง `GET /api/clubs`) ระหว่างนี้
- **Docs:** เพิ่มคำสั่งใน CLAUDE.md (api ไม่มี README)
- **Test:** middleware (403 ทุก Route ยกเว้น me/password), usecase (สุ่ม, Logout ทุก Session, รหัสเดิมใช้ไม่ได้, Login ด้วยรหัสชั่วคราวได้แต่ต้องเปลี่ยน, เปลี่ยนแล้วกลับเป็นปกติ, Email ไม่มี), CLI (`resetPassword` พิมพ์ครั้งเดียว / Email ไม่มีเป็น error), ไม่รับรหัสใหม่ที่ซ้ำรหัสชั่วคราว, integration HTTP + Postgres `TestAdminPasswordResetEndToEndUS121`, integration `TestResetToTemporaryIsOneTransaction` (ใช้ trigger ทำให้ revoke ล้ม → hash/flag/Session ไม่เปลี่ยน), web 4 ข้อใน `auth-flow.test.tsx` (หลัง Login, `next` เป็นหน้า Join, เปิดหน้า Join ตรง, ถูกพากลับ) และ 1 ข้อใน `app-layout.test.tsx` (ไม่ยิง `/clubs`)
- ผลตรวจ (หลังแก้ตาม Review, ศ. 18 ธ.ค. 2569): `pnpm test:api` 210 test (268 รวม subtest) pass · `pnpm test:api:integration` บน DB แยก `thc_lane_043` 244 test (304 รวม subtest) pass · `pnpm lint:api`, `go vet -tags integration ./...` ผ่าน · `pnpm test:web` 31 ไฟล์ 227 pass · `pnpm typecheck:web`, `pnpm lint:web` ผ่าน
- ตรวจแบบอิสระ (Opus medium, ศ. 18 ธ.ค. 2569): ไม่พบ BLOCKER · แก้ SHOULD-FIX (รีเซ็ตใน transaction เดียว, redirect จากหน้า Join) และ NIT 3–5 แล้ว · ข้อ 6 (Real-time ต้องตรวจ Session ซ้ำ) ส่งต่อให้ Task 020

**ข้อสังเกตทางเทคนิค**

- CLI รันเป็น process แยก จึงส่ง event `SessionsRevoked` ให้ Server ไม่ได้ ตอนนี้ยังไม่มี SSE/WebSocket (020+) ไม่กระทบ แต่เมื่อมี Real-time ต้องให้ connection ตรวจ Session ซ้ำเป็นระยะ หรือ Server ฟังการเปลี่ยนแปลงจาก DB ไม่เช่นนั้น connection เดิมของผู้ใช้จะค้างอยู่หลังรีเซ็ต (ควรใส่ใน Task ของ 020/041)
- gorm log SQL ตอนไม่พบแถว (`record not found` พร้อม email) ออก stdout ของ CLI เป็นพฤติกรรมเดิมของ logger ไม่ได้แก้

**รอคุณยืนยัน**

- ข้อความในหน้าตั้งรหัสใหม่: หัวข้อ "🔑 ตั้งรหัสผ่านใหม่", ช่อง "รหัสผ่านชั่วคราว", กล่อง "ผู้ดูแลตั้งรหัสผ่านชั่วคราวให้คุณ กรุณาตั้งรหัสผ่านใหม่ก่อนใช้งานต่อ", Toast "ตั้งรหัสผ่านใหม่แล้ว" และไม่มีปุ่มยกเลิก (ออกจากระบบได้จากเมนูบัญชี) · ไม่มี Mockup ของสถานะนี้
- error `PASSWORD_CHANGE_REQUIRED` (403) "กรุณาตั้งรหัสผ่านใหม่ก่อนใช้งานต่อ" ปกติผู้ใช้ไม่เห็นเพราะหน้าเว็บพาไปหน้าตั้งรหัสก่อน
- **ลองเอง:** สมัครบัญชีบนเว็บ → `go -C apps/api run ./cmd/app admin reset-password --email <email>` → แท็บเดิมถูกออกจากระบบเมื่อเรียก API ครั้งถัดไป → Login ด้วยรหัสชั่วคราว → ถูกพาไปหน้าตั้งรหัสใหม่ เปิด `/home` ก็ถูกพากลับ → ตั้งรหัสแล้วไป Home
