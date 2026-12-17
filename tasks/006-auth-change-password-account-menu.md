---
id: 006
title: เปลี่ยน Password และเมนูบัญชี
feature: auth
kind: story
covers: [US-1.3]
status: done
week: 1
estimate: 0.5d
risk: low
depends_on: [005]
branch: feat/auth-change-password
prd: [US-1.3, 6.1]
---

## เป้าหมาย

ผู้ใช้เปลี่ยน Password ได้ โดยอุปกรณ์อื่นถูก Logout และมีเมนูบัญชีให้ไปหน้าโปรไฟล์, เปลี่ยนรหัสผ่าน และออกจากระบบ

## Scope

- [x] API เปลี่ยน Password ที่ Revoke Session อื่นทั้งหมด ยกเว้น Session ปัจจุบัน
- [x] หน้าเปลี่ยนรหัสผ่าน
- [x] เมนูบัญชีบน Desktop (เปิดขึ้นด้านบนจากปุ่มบัญชี) และบน Mobile (ปุ่ม 👤)

## Acceptance Criteria

- [x] US-1.3 AC1–AC2
- [x] Password ใหม่ใช้กฎเดียวกับตอนสมัคร (US-1.1 AC3)

## Test ที่ต้องมี

- [x] Password ปัจจุบันผิดแล้วเปลี่ยนไม่ได้
- [x] หลังเปลี่ยน Session อื่นใช้ไม่ได้ แต่ Session ปัจจุบันยังใช้ได้

## นอก Scope

- ลืมรหัสผ่าน (ไม่มี Email ใน MVP) และ F12 Admin Reset

## Notes

**แผน:** `PUT /api/auth/password` (ต้อง Login) ตรวจรหัสผ่านปัจจุบัน → ใช้กฎเดียวกับตอนสมัคร → บันทึก hash ใหม่ → revoke ทุก session ของผู้ใช้ยกเว้น session ปัจจุบัน และส่ง event ให้ Real-time ปิด connection · Web: หน้าเปลี่ยนรหัสผ่านตาม `change-password.dc.html`, เมนูบัญชีเปิดขึ้นด้านบนตาม `account-menu.dc.html`, Dialog ยืนยันออกจากระบบ และหน้า `/account` สำหรับมือถือ

**ผลตรวจ (พ. 2 ธ.ค. 2569):**

- **TDD:** เขียน Test 3 ตัวก่อน → stub → fail 3 ตัว → เขียนโค้ด → ผ่าน
- `pnpm test:api:integration` ผ่าน (เพิ่ม Test `RevokeAllExcept` กับ Postgres จริง เพราะใช้ `RETURNING`) · `pnpm lint:api` ผ่าน
- `pnpm test:web` → 9 files, **42 passed** · `typecheck:web`, `lint:web`, `build` ผ่าน
- ทดสอบผ่าน HTTP จริงด้วย 2 อุปกรณ์: รหัสปัจจุบันผิด → `400 "รหัสผ่านปัจจุบันไม่ถูกต้อง"` · เปลี่ยนบน A → `200` · A `/me` → `200` · B `/me` และ `/refresh` → `401` ทั้งคู่ · Login ด้วยรหัสใหม่ → `200` และรหัสเก่า → `401`

**การตัดสินใจระหว่างทำ:**

- ใช้ `PUT /api/auth/password` และ error code `CURRENT_PASSWORD_WRONG` แสดงใต้ช่องรหัสผ่านปัจจุบัน
- เปลี่ยนสำเร็จแล้วแสดง Toast "เปลี่ยนรหัสผ่านแล้ว" และล้างฟอร์ม ผู้ใช้ยังอยู่หน้าเดิม
- Dialog ออกจากระบบ: โฟกัสปุ่ม "ยกเลิก" ก่อน และปิดได้ด้วย Esc · ออกจากระบบแล้วล้าง cache ทั้งหมดและไปหน้า `/login`
- `Button` เปลี่ยนเป็น `forwardRef` เพื่อให้โฟกัสได้

**ข้อสังเกตระหว่างทดสอบ:** มีช่วงหนึ่งได้ 401 จาก `/password` ซึ่งตรวจแล้ว**เป็นปัญหาของสคริปต์ทดสอบ ไม่ใช่ของแอป** (zsh ไม่แยกคำในตัวแปร `$J` ทำให้ curl ส่ง header ที่ขึ้นต้นด้วยช่องว่าง ซึ่ง HTTP ต่อเข้ากับ header `Cookie` แล้ว JWT เสีย) ทดสอบใหม่ด้วยการ quote ที่ถูกต้องแล้วผ่าน

**จุดที่ควรรีวิว:** `apps/api/internal/usecase/auth.implem.go` (`ChangePassword`), `apps/web/src/features/auth/components/account-menu.tsx`
