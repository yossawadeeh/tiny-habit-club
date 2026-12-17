---
id: 019
title: ปุ่มลูกตาแสดง/ซ่อนรหัสผ่านในทุกช่อง Password
feature: auth
kind: story
touches: [US-1.1, US-1.2, US-1.3]
status: done
week: 2
estimate: 0.5d
risk: low
depends_on: []
branch: feat/client-password-visibility-toggle
prd: [US-1.1, US-1.2, US-1.3]
---

## เป้าหมาย

ผู้ใช้กดปุ่มลูกตาในช่อง Password เพื่อดูสิ่งที่พิมพ์ และกดอีกครั้งเพื่อซ่อน ช่วยให้พิมพ์รหัสผ่านถูกโดยเฉพาะบนมือถือ

## Scope

- [x] UI: เพิ่มปุ่มลูกตาในช่อง Password ทั้ง 6 ช่อง
  - Login: Password
  - สมัครสมาชิก: Password และยืนยัน Password
  - เปลี่ยนรหัสผ่าน: Password ปัจจุบัน, Password ใหม่ และยืนยัน Password ใหม่
- [x] ทำเป็นส่วนเสริมของ `TextField` ใน `src/components` (ใช้ร่วมกันได้ทุก feature) ไม่เขียนซ้ำในแต่ละฟอร์ม
- [x] ไอคอนเป็น SVG ในโค้ด ไม่เพิ่ม dependency

## Acceptance Criteria

- [x] ทุกช่อง Password เริ่มต้นแบบซ่อน
- [x] กดปุ่มแล้วแสดงข้อความ กดอีกครั้งแล้วซ่อน แต่ละช่องสลับแยกกัน
- [x] ปุ่มมีชื่อสำหรับ Screen reader เป็นภาษาไทย "แสดงรหัสผ่าน" และบอกสถานะเปิด/ปิดด้วย `aria-pressed`
- [x] ปุ่มเป็น `type="button"` กดแล้วไม่ submit ฟอร์ม
- [x] ใช้คีย์บอร์ดได้ (Tab ไปถึงและกด Enter/Space ได้) และพื้นที่กดไม่เล็กกว่า 44×44 px
- [ ] หน้าตาตาม Look D (สี, มุมโค้ง และขนาดช่องเดิมไม่เปลี่ยน) — **รอผู้ใช้ดูในเบราว์เซอร์**
- [x] การตรวจความถูกต้องและข้อความ error ของฟอร์มทำงานเหมือนเดิม
- [x] `pnpm test:web`, `pnpm typecheck:web` และ `pnpm lint:web` ผ่าน และ `frontend-review` ไม่มี 🔴

## Test ที่ต้องมี

- [x] Component: เริ่มต้นเป็น `type="password"` · กดแล้วเป็น `type="text"` และชื่อปุ่มเปลี่ยน · กดอีกครั้งกลับเป็น `password`
- [x] Component: กดปุ่มในฟอร์มแล้วฟอร์มไม่ถูก submit
- [x] Component: แต่ละช่องสลับแยกกัน · ใช้คีย์บอร์ดได้ · ช่องที่ไม่ใช่ Password ไม่มีปุ่ม
- [x] Component: ตอนแสดงรหัส ช่องมี `autocapitalize="none"`, `autocorrect="off"` และ `spellcheck="false"`
- [x] ฟอร์ม Login, สมัครสมาชิก และเปลี่ยนรหัสผ่าน: test เดิมยังผ่าน

## นอก Scope

- ตัววัดความแข็งแรงของรหัสผ่าน
- ซ่อนกลับอัตโนมัติหลัง submit หรือหลังเวลาผ่านไป

## Notes

**ที่มา (อา. 13 ธ.ค. 2569):** ผู้ใช้แจ้งระหว่างทดสอบ Task 001–010 ว่าช่องรหัสผ่านไม่มีปุ่มลูกตา ตรวจแล้วทั้ง PRD (F1) และ Mockup Look D (`login.dc.html`) ไม่ได้กำหนดไว้ จึงเป็น Requirement ใหม่ ไม่ใช่ Bug

**ค่าตั้งต้นที่เลือก (ผู้ใช้เปลี่ยนได้):** ทุกช่องมีปุ่มของตัวเอง และเริ่มต้นแบบซ่อน

**การตัดสินใจระหว่างทำ:**

- ใส่ปุ่มใน `TextField` (`src/components/text-field.tsx`) ให้อัตโนมัติเมื่อ `type="password"` ฟอร์มทั้ง 3 หน้าจึงไม่ต้องแก้ และช่อง Password ที่เพิ่มในอนาคตได้ปุ่มเอง
- **ชื่อปุ่มคงที่ "แสดงรหัสผ่าน" + `aria-pressed`** แทนการสลับชื่อ "แสดง/ซ่อน" ตาม AC เดิม เพราะ WAI-ARIA แนะนำว่าปุ่มแบบสลับไม่ควรเปลี่ยนชื่อพร้อมกับใช้ `aria-pressed` (Screen reader จะอ่านซ้ำซ้อน) ส่วนที่ตาเห็น ไอคอนจะมีขีดฆ่าเมื่อกำลังแสดงรหัส
- ปิด `autocapitalize`, `autocorrect` และ `spellcheck` ในช่อง Password เพราะตอนแสดงรหัส ช่องเป็น `type="text"` และคีย์บอร์ดมือถืออาจขึ้นต้นตัวพิมพ์ใหญ่หรือแก้คำให้ (พบจาก `frontend-review`)

**ผลตรวจ (อา. 13 ธ.ค. 2569):**

- Test ใหม่ 6 ตัวใน `text-field.test.tsx` รันก่อนเขียนโค้ดแล้ว Fail (4 ตัวแรก และตัว autocapitalize) หลังเขียนผ่าน
- `frontend-review`: Needs Minor Fix (🔴 0, 🟡 2) แก้ครบแล้ว — ปิด autocapitalize/autocorrect และแก้ AC ข้อชื่อปุ่ม
- `pnpm test:web` ผ่าน 89/89 (16 files) รวม test เดิมของฟอร์ม Login, สมัครสมาชิก และเปลี่ยนรหัสผ่าน · `pnpm typecheck:web` ผ่าน · `pnpm lint:web` ผ่าน
- ยังไม่ได้ดูหน้าตาจริงในเบราว์เซอร์ (AC ข้อ Look D)
- ผู้ใช้สั่ง Merge (อา. 13 ธ.ค. 2569) ก่อนดูหน้าตาในเบราว์เซอร์ AC ข้อ Look D จึงยังไม่ติ๊ก ถ้าพบปัญหาให้เปิด Task ใหม่
