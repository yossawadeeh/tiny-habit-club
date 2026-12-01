---
id: 004
title: สมัครและ Login ด้วย Email + Password
status: todo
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

- [ ] Table `users` (Email เก็บเป็นตัวพิมพ์เล็ก และมี Unique Constraint)
- [ ] Hash Password ด้วย bcrypt หรือ argon2id (เลือกแล้วจดไว้ใน Notes)
- [ ] API สมัครและ Login ที่ออก JWT ตามรูปแบบ Session ที่ออกแบบไว้ใน Notes (ใช้ต่อใน 005)
- [ ] Middleware ตรวจ JWT
- [ ] หน้าสมัครและหน้า Login (Mobile-friendly) และ Route Guard พร้อมพากลับหน้าเดิม

## Acceptance Criteria

- [ ] US-1.1 AC1–AC5
- [ ] US-1.2 AC1, AC2 (ล็อก 15 นาทีหลังผิด 5 ครั้งตาม BR-L), AC5
- [ ] ข้อความ Error เป็นภาษาไทยตาม PRD

## Test ที่ต้องมี

- [ ] Email ซ้ำแบบต่างตัวพิมพ์ (`Mind@x.com` กับ `mind@x.com`)
- [ ] Password ยาว 7, 8, 72 และ 73 ตัวอักษร
- [ ] Login ผิดครั้งที่ 5 แล้วถูกล็อก และพ้น 15 นาทีแล้ว Login ได้ (ใช้ Clock ที่ควบคุมได้)
- [ ] Login ผิดไม่บอกว่าผิดช่องไหน

## นอก Scope

- Logout, อายุ Session 7 วัน และการ Revoke (อยู่ใน 005)
- US-1.1 AC6 พาเข้า Club หลังสมัคร (อยู่ใน 010)

## Notes

- ออกแบบ Session ให้รองรับ US-1.2 AC3–AC4 และ US-1.3 AC2 ตั้งแต่แรก (เช่น Access Token อายุสั้น + Refresh Token ที่เก็บใน DB และ Revoke ได้) แล้วแจ้งแผนก่อนลงมือ
