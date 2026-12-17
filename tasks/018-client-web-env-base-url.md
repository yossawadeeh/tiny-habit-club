---
id: 018
title: VITE_API_BASE_URL ค่าว่างต้องใช้ /api (env และโค้ด)
feature: infrastructure
kind: fix
status: done
week: 2
estimate: 0.1d
risk: low
depends_on: []
branch: fix/client-web-env-base-url
prd: []
---

## เป้าหมาย

คัดลอก `apps/web/.env.example` ไปเป็น `.env` แล้วเว็บยังเรียก API ได้ตามปกติ และถ้า `VITE_API_BASE_URL` ว่าง เว็บก็ยังใช้ `/api`

## Scope

- [x] `apps/web/.env.example`: ตั้ง `VITE_API_BASE_URL=/api` และเขียนคำอธิบายว่าใช้ทำอะไร
- [x] `src/service/api.ts`: แยก `resolveBaseURL()` ที่นับค่าว่าง มีแต่ช่องว่าง หรือมีแต่ `/` เป็น "ไม่ได้ตั้งค่า" แล้วใช้ `/api`

## Acceptance Criteria

- [x] เมื่อใช้ `.env` ที่คัดลอกจาก `.env.example` คำขอทั้งหมดของเว็บยังขึ้นต้นด้วย `/api`
- [x] `VITE_API_BASE_URL` ว่าง มีแต่ช่องว่าง หรือมีแต่ `/` → base URL เป็น `/api`
- [x] `pnpm test:web`, `pnpm typecheck:web` และ `pnpm lint:web` ผ่าน

## Test ที่ต้องมี

- [x] Unit (`api.test.ts`): ไม่ได้ตั้ง, ค่าว่าง, มีแต่ช่องว่าง และมีแต่ `/` → `/api` · ค่าที่ตั้งไว้ใช้ตามนั้นและตัด `/` ท้ายออก (**เขียนให้ Fail ก่อน**)
- [x] Build เว็บด้วย `.env` ที่คัดลอกมา และด้วยค่าว่าง แล้วตรวจว่า base URL ใน bundle เป็น `/api`

## นอก Scope

- ตรวจ env ทั้งหมดด้วย zod ตอนแอปเริ่ม (ตอนนี้มี env แค่ตัวเดียว ยังไม่คุ้ม)

## Notes

**ที่มา (อา. 13 ธ.ค. 2569):** `.env.example` เดิมเขียนว่า `VITE_API_BASE_URL=` ซึ่งเป็นค่าว่าง แต่ `src/service/api.ts` ใช้ `?? "/api"` ซึ่งจะ fallback เฉพาะเมื่อไม่มีค่าเลย ถ้ามีคนคัดลอกไฟล์นี้ไปเป็น `.env` base URL จะกลายเป็นค่าว่าง ทำให้คำขอไปที่ `/auth/...` แทน `/api/auth/...` และ Vite ไม่ส่งต่อไปที่ API

**การตัดสินใจระหว่างทำ:**

- เริ่มแรกแก้ที่ env อย่างเดียว แล้วผู้ใช้ให้แก้ในโค้ดด้วย เพื่อไม่ต้องพึ่งให้คนอ่านคำอธิบายในไฟล์
- แยกเป็นฟังก์ชัน `resolveBaseURL()` เพื่อทดสอบได้โดยไม่ต้อง stub env และโหลด module ใหม่ (skill `frontend-testing`)
- ไม่ใช้ `||` เพราะ ESLint rule `@typescript-eslint/prefer-nullish-coalescing` ห้าม จึงเขียนเทียบค่าว่าง (`=== ""`) ให้ชัดแทนการปิด rule
- เพิ่ม `.trim()` ให้ค่าที่มีแต่ช่องว่างใช้ `/api` ด้วย

**ผลตรวจ (อา. 13 ธ.ค. 2569):**

- Test ใหม่ 2 ตัวรันก่อนแก้โค้ดได้ `resolveBaseURL is not a function` หลังแก้ผ่าน
- Build ด้วยค่าว่าง: ก่อนแก้ base URL เป็นค่าว่าง หลังแก้เป็น `/api`
- รัน `frontend-review` ได้ Needs Minor Fix (🔴 0, 🟡 2) และแก้ครบแล้ว:
  - 🟡 คำอธิบายใน `.env.example` ยังบอกว่าค่าว่างใช้ไม่ได้ ซึ่งไม่จริงแล้วหลังแก้โค้ด → แก้ข้อความแล้ว
  - 🟡 ค่าที่มีแต่ `/` ได้ค่าว่าง เพราะตัด `/` หลังเช็กค่าว่าง → เพิ่ม Test (Fail ก่อน: `expected '' to be '/api'`) แล้วสลับลำดับให้ตัด `/` ก่อนเช็ก
- `pnpm test:web` ผ่าน 83/83 (15 files), `pnpm typecheck:web` ผ่าน และ `pnpm lint:web` ผ่าน
