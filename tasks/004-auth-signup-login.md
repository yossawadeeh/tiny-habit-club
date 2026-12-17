---
id: 004
title: สมัครและ Login ด้วย Email + Password
feature: auth
kind: story
covers: [US-1.1]
touches: [US-1.2]
status: done
week: 1
estimate: 1d
risk: medium
depends_on: [002, 003]
branch: feat/auth-signup-login
prd: [US-1.1, US-1.2, BR-L]
---

## เป้าหมาย

ผู้ใช้ใหม่สมัครแล้ว Login อัตโนมัติ ผู้ใช้เดิม Login ได้ และหน้าที่ต้อง Login ถูกป้องกัน

## Scope

- [x] Table `users` (Email เก็บเป็นตัวพิมพ์เล็ก และมี Unique Constraint)
- [x] Hash Password ด้วย argon2id (เหตุผลใน Notes)
- [x] API สมัครและ Login ที่ออก JWT ตามรูปแบบ Session ที่ออกแบบไว้ใน Notes (ใช้ต่อใน 005)
- [x] Middleware ตรวจ JWT
- [x] หน้าสมัครและหน้า Login (Mobile-friendly) และ Route Guard พร้อมพากลับหน้าเดิม

## Acceptance Criteria

- [x] US-1.1 AC1–AC5
- [x] US-1.2 AC1, AC2 (ล็อก 15 นาทีหลังผิด 5 ครั้งตาม BR-L), AC5
- [x] ข้อความ Error เป็นภาษาไทยตาม PRD

## Test ที่ต้องมี

- [x] Email ซ้ำแบบต่างตัวพิมพ์ (`Mind@x.com` กับ `mind@x.com`)
- [x] Password ยาว 7, 8, 72 และ 73 ตัวอักษร
- [x] Login ผิดครั้งที่ 5 แล้วถูกล็อก และพ้น 15 นาทีแล้ว Login ได้ (ใช้ Clock ที่ควบคุมได้)
- [x] Login ผิดไม่บอกว่าผิดช่องไหน

## นอก Scope

- Logout, อายุ Session 7 วัน และการ Revoke (อยู่ใน 005)
- US-1.1 AC6 พาเข้า Club หลังสมัคร (อยู่ใน 010)

## Notes

- ออกแบบ Session ให้รองรับ US-1.2 AC3–AC4 และ US-1.3 AC2 ตั้งแต่แรก (เช่น Access Token อายุสั้น + Refresh Token ที่เก็บใน DB และ Revoke ได้) แล้วแจ้งแผนก่อนลงมือ

**แผน (ออกแบบ Session ร่วมกับ 005):**

- Vite SPA ใช้ **httpOnly cookie** ตาม `frontend-module` (fetching-decision) ไม่มี Token ใน JS หรือ localStorage
- `thc_access` = JWT HS512 จาก `engine.JWT` (`plugin-jwt`) อายุ 15 นาที โดย `sub` = session public ID (usecase เรียกผ่าน `TokenIssuer` จึงไม่ import gin) Path `/`
- `thc_refresh` = Token สุ่ม 256 bit เก็บใน DB เป็น SHA-256 (`sessions.refresh_token_hash`) Path `/api/auth`
- Cookie ทั้งสองเป็น `HttpOnly; SameSite=Lax` และ `Secure` เมื่อไม่ใช่ development
- Middleware ตรวจ JWT **แล้วตรวจแถว session ทุก Request** (ยังไม่ถูก revoke และใช้งานภายใน 7 วัน) ทำให้ Logout มีผลทันทีตาม US-1.2 AC4 ไม่ต้องรอ JWT หมดอายุ
- Lockout: ตาราง `login_failures` + `login_locks` ผิดครั้งที่ 5 ภายใน 15 นาที → ล็อก 15 นาทีนับจากครั้งที่ 5 และ Login สำเร็จแล้วล้างการนับ ("ติดกัน")

**ผลตรวจ (พ. 2 ธ.ค. 2569):**

- `pnpm test:api` และ `pnpm test:api:integration` (Postgres จริง) → handler, repository, usecase, utils ผ่านทั้งหมด
- `pnpm test:web` → 7 files, **32 passed** · `typecheck:web`, `lint:web`, `lint:api`, `build` ผ่าน
- ทดสอบผ่าน HTTP จริง: register → `201` พร้อม `Set-Cookie: thc_access ...; HttpOnly; SameSite=Lax` และ `thc_refresh ...; Path=/api/auth; HttpOnly` · `/me` ไม่มี cookie → `401 UNAUTHENTICATED` · Email ซ้ำตัวพิมพ์ใหญ่ → `409 "Email นี้ถูกใช้แล้ว"` · Login ผิด 4 ครั้ง → `401` และครั้งที่ 5 → `429 "ลองใหม่ได้ในอีก 15 นาที"` · Password ถูกระหว่างล็อก → `429`
- ทดสอบผ่าน Vite proxy (`/api` → `:8080`) register + `/me` ด้วย cookie ได้

**การตัดสินใจระหว่างทำ:**

- **argon2id แทน bcrypt:** bcrypt ตัดที่ 72 **byte** แต่ PRD นับ 72 **ตัวอักษร** และอักษรไทย 1 ตัว = 3 byte
- Password นับเป็น code point (8–72) ส่วนชื่อที่แสดงนับเป็นตัวอักษรที่ตาเห็น (grapheme) เพื่อให้ Emoji 1 ตัว = 1 ตัวอักษร ทั้งฝั่ง API และ Web นับแบบเดียวกัน
- Email ใช้ `CITEXT UNIQUE` และ normalize เป็นตัวพิมพ์เล็กก่อนบันทึก
- Login ด้วย Email ที่ไม่มีอยู่ยังรัน argon2 กับ hash หลอก เพื่อให้เวลาตอบกลับเท่ากัน (กันการเดาว่า Email ไหนมีบัญชี)
- ครั้งที่ 5 ตอบ `LOGIN_LOCKED` ทันที เพื่อให้ผู้ใช้รู้ว่าถูกล็อก (Mockup แสดง "⏳ ลองใหม่ได้ในอีก 15 นาที")
- `next=` หลัง Login รับเฉพาะ path ภายในแอป (กัน open redirect)
- API path ทั้งหมดอยู่ใต้ `/api` และ Vite dev proxy ส่งต่อไปที่ `:8080` เพื่อให้ cookie เป็น same-origin
- ตัวช่วย error ของ API อยู่ใน `src/service/api-error.ts` เพราะ lint อนุญาตให้ import axios ได้เฉพาะใน service layer
- `go.mod` ถูก dependency ยกเป็น **Go 1.26** (เครื่องนี้มี 1.25.1 และ Go โหลด toolchain 1.26 ให้อัตโนมัติ)
- ตั้ง `JWT_SECRET` ใน `.env` (ว่างได้เฉพาะ development/test ซึ่งจะใช้ค่า dev) และบังคับยาวอย่างน้อย 32 ตัวอักษร

**ข้อควรรู้:** Task นี้เขียนโค้ดก่อนแล้วจึงเขียน Test ไม่ได้เขียน Test ให้ fail ก่อนตาม workflow (Test ครอบคลุม AC ครบ แต่ไม่ได้เห็นช่วง red)

**จุดที่ควรรีวิว:** `apps/api/internal/usecase/auth.implem.go` (Login + lockout + Authenticate), `apps/api/internal/handler/auth.handler.go` (cookie), `apps/web/src/service/api.ts` (redirect เมื่อ session หมด)
