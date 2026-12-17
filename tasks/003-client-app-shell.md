---
id: 003
title: App Shell ฝั่ง Web และ Design Token ของ Look D
feature: infrastructure
kind: chore
status: done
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

- [x] ลบโค้ดตัวอย่าง (`features/cart`, `features/products` และหน้าที่เกี่ยวข้อง)
- [x] Design Token ของ Look D (สี, ตัวอักษร, ระยะ, มุมโค้ง) ใน Tailwind
- [x] Layout Desktop: เมนูซ้ายตามข้อ 6.1 (ยังไม่มีรายการ Club จริง)
- [x] Layout Mobile (< 768px): แถบเมนูล่าง 3 ปุ่ม
- [x] Route ว่างสำหรับทุกหน้าใน PRD Section 6 และ Route Guard ที่ยังไม่มี Logic (เตรียมไว้ให้ 004)
- [x] Component พื้นฐาน: Button, Input, Toast (ประมาณ 3 วินาที), Skeleton, Avatar (ตัวอักษรแรกในวงกลมสี ตาม F2 AC4)
- [x] Utility จัดรูปแบบวันที่และเวลาภาษาไทยตาม PRD Section 7.3

## Acceptance Criteria

- [ ] หน้าตาตรงกับ Tab Look D ในส่วนที่ทำ
- [ ] ที่ 360 / 390 / 768 / 1280 px Layout สลับถูกต้อง
- [x] Utility วันที่ให้ผล "พ. 25 พ.ย. 2569" และ "06:58 น." (ปี พ.ศ.)

## Test ที่ต้องมี

- [x] Unit test ของ Utility วันที่และเวลา (รวมปี พ.ศ. และชื่อวันย่อ)
- [x] Component test ของ Avatar ทั้งแบบมีรูปและไม่มีรูป

## นอก Scope

- Animation (สัปดาห์ 5–6) และ Landing Page

## Notes

- Mockup Look D ทั้ง 18 หน้าเก็บไว้ที่ `docs/product/mockups/` (ดาวน์โหลดจาก Canvas "Tiny Habit Club — MVP Mockups")

**แผน:** ลบโค้ดตัวอย่าง → Token จาก Mockup → Component พื้นฐาน → Layout + Route ทุกหน้า (ใส่ Placeholder) → Utility วันที่ไทย พร้อม Test

**ผลตรวจ (พ. 2 ธ.ค. 2569):**

- `pnpm test:web` → 4 files, **17 passed**, 0 failed
- `pnpm typecheck:web` ผ่าน · `pnpm lint:web` ผ่าน · `pnpm --filter web build` ผ่าน (JS 318 kB / gzip 100 kB)
- `frontend-review`: ครบ 7/9 ข้อ อีก 2 ข้อคือ "หน้าตาตรง Look D" และ "ทดสอบที่ 360/390/768/1280 px" **ยังไม่ได้ตรวจด้วยตา** เพราะคืนนี้ไม่มี Browser ให้เปิดดู ข้อ 🟡 (Toast ไม่มี Test) แก้แล้ว

**การตัดสินใจระหว่างทำ:**

- Route: หน้าสาธารณะ `/` (Landing), `/login`, `/register`, `/join/:token` ส่วนหน้าหลัง Login คือ `/home`, `/clubs/new`, `/clubs/:clubId`, `/clubs/:clubId/settings`, `/account`, `/account/profile`, `/account/password`
- ตัวอักษรใน Avatar ใช้พยัญชนะตัวแรกโดยตัดสระบนล่างและวรรณยุกต์ออก ("ต้น" → "ต") ตาม Mockup และใช้ Emoji ทั้งตัวถ้าชื่อขึ้นต้นด้วย Emoji
- สีของ Avatar เลือกจากชื่อแบบคงที่ (hash) คนเดิมจะได้สีเดิมทุกที่
- จัดวันที่ด้วย Timezone `Asia/Bangkok` เสมอ ไม่ใช้ Timezone ของเครื่องผู้ดู (BR-T)
- Toast อยู่ใน `src/components/toast.tsx` พร้อม Provider ระดับแอป เพราะทุก Feature ใช้

**ต้องให้ผู้ใช้ตัดสินใจ:**

- **Contrast ของปุ่มสีส้ม:** ตัวอักษรสีขาวบน `#D9701F` ได้ประมาณ 3.3:1 ซึ่งต่ำกว่าเกณฑ์ 4.5:1 สำหรับตัวอักษร 15px (ผ่านเกณฑ์ 3:1 เฉพาะตัวอักษรขนาดใหญ่) สีนี้มาจาก Mockup จะคงไว้ หรือเข้มขึ้น (เช่น `#B4561A`) ก็ได้

**จุดที่ควรรีวิว:** เปิด `pnpm dev:web` แล้วดู `/home` ที่ความกว้าง 390 และ 1280 px เทียบกับ `docs/product/mockups/home.dc.html` และไฟล์ `src/style/main.css`
