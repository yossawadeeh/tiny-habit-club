---
id: 028
title: หน้า Landing สาธารณะที่ `/`
feature: ui-polish
kind: story
status: done
week: 5
estimate: 0.5d
risk: low
depends_on: []
branch: feat/client-landing-page
prd: [Q3, "C #23", "7.2 Responsive", F1]
---

## เป้าหมาย

ผู้ที่ยังไม่มีบัญชีเปิด `/` แล้วเห็นหน้าอธิบาย Product ตาม Mockup Look D (`docs/product/mockups/landing.dc.html`) พร้อมปุ่มไปสมัครหรือ Login ส่วนผู้ที่ Login อยู่แล้วถูกพาไปหน้า Home ทันที

## Scope

- [x] UI: หน้า Landing ที่ `/` แทนหน้า Placeholder ประกอบด้วย ส่วนหัว (โลโก้ + เข้าสู่ระบบ + สมัครฟรี), Hero + ภาพตัวอย่างแอป, การ์ด Feature 4 ใบ, 3 ขั้นตอน และ CTA ท้ายหน้า
- [x] ข้อความทั้งหมดคัดจาก Mockup (ภาษาไทยเท่านั้น)
- [x] Responsive ที่ 360 / 390 / 768 / 1280 px: ภาพตัวอย่างแอปย้ายไปอยู่ใต้ข้อความเมื่อจอแคบ (PRD Section 7.2)
- [x] ผู้ใช้ที่ Login แล้วเปิด `/` → ไป `/home` โดยใช้ `useSession` เดิม ไม่เพิ่ม API ใหม่
- API / DB: ไม่มี

## Acceptance Criteria

- [x] Q3 / [C #23]: ผู้ที่ยังไม่ Login เปิด `/` แล้วเห็นหน้า Landing (หัวข้อ "มีคนเห็น ก็ไม่อยากเลิก 👀")
- [x] ปุ่ม "สมัครฟรี", "เริ่มสร้าง Club ฟรี" และ "สร้าง Club แรก" ไป `/register` · ปุ่ม "เข้าสู่ระบบ" และ "มีบัญชีแล้ว" ไป `/login`
- [x] ผู้ที่ Login แล้วเปิด `/` ถูกพาไป `/home` (replace ไม่ทิ้ง `/` ไว้ใน History)
- [x] ถ้าโหลดสถานะ Login ไม่สำเร็จ (เช่น Server error) ยังเห็นหน้า Landing ตามปกติ
- [x] 7.2: จอ < 768px ภาพตัวอย่างแอปอยู่ใต้ข้อความ ไม่มีการเลื่อนแนวนอนทั้งหน้า ตัวหนังสือเนื้อหาไม่เล็กกว่า 14px
- [x] Accessibility: มี h1 เดียว, มี landmark `header` / `main`, ปุ่มทุกปุ่มสูงอย่างน้อย 44px, Emoji ตกแต่งซ่อนจาก Screen reader, ตัวหนังสือผ่าน Contrast 4.5:1 (ยกเว้นปุ่มสีส้มที่รอผู้ใช้ตัดสินใจตาม Task 003)
- [ ] หน้าตาตาม Look D — **รอผู้ใช้ดูในเบราว์เซอร์**
- [x] `pnpm test:web`, `pnpm typecheck:web` และ `pnpm lint:web` ผ่าน และ `frontend-review` ไม่มี 🔴

## Test ที่ต้องมี

- [x] Page: Guest เห็นหัวข้อ h1 เดียวและปุ่มทั้ง 5 พร้อม href ที่ถูกต้อง
- [x] Page: Guest ยังอยู่ที่ Landing หลังโหลดสถานะ Login เสร็จ (401)
- [x] Page: โหลดสถานะ Login ไม่สำเร็จ (500) ยังเห็น Landing
- [x] Page: ผู้ที่ Login แล้วถูกพาไป `/home` แบบ replace
- [x] Page: แสดง Landing ระหว่างรอผลตรวจ Session
- [x] Page: มี landmark `banner` และ `main`

## นอก Scope

- Animation ของหน้า Landing (Mockup ไม่ได้กำหนด)
- SEO / meta tag / Open Graph
- รวมโลโก้ 🌱 ที่ซ้ำกันใน Login, สมัคร, App layout และ Landing เป็น Component เดียว

## Notes

**การตัดสินใจระหว่างทำ (Claude, จ. 14 ธ.ค. 2569):**

- **ผู้ที่ Login แล้วเปิด `/` → `/home` (replace)** ใช้ `useSession` เดิมแบบเดียวกับหน้า Login/สมัคร ไม่มี API ใหม่ ระหว่างรอผลตรวจ Session หรือถ้าตรวจไม่สำเร็จ จะแสดง Landing ไปก่อน (Guest ไม่ต้องรอ) ผู้ที่ Login แล้วจึงอาจเห็น Landing แวบหนึ่งก่อนถูกพาไป `/home` · PRD ไม่ได้กำหนดเรื่องนี้ จึงเลือกแบบที่แนะนำ — **รอผู้ใช้ยืนยัน**
- Route `/` แยกออกจาก `PublicShell` เพราะ Mockup ใช้กรอบกว้าง 1360px (หน้าอื่นใน `PublicShell` กว้าง 1100px) ส่วน `/login`, `/register`, `/join/:token` อยู่ใน `PublicShell` แบบ pathless เหมือนเดิม
- โครงสร้าง: `src/pages/landing-page.tsx` ประกอบ Section จาก feature ใหม่ `src/features/landing` (header, hero, ภาพตัวอย่างแอป, การ์ด Feature, 3 ขั้นตอน, CTA ท้ายหน้า)
- เพิ่ม Token ใน `main.css`: `ink-raised`, `apricot`, `shadow-cta`, `shadow-float`, `shadow-float-dark` (สีจาก Mockup ที่ยังไม่มี Token)
- ภาพตัวอย่างแอป (การ์ด Club, "วันนี้ใครทำแล้ว", ข้อความแชต, Reaction) และ Emoji ตกแต่งซ่อนจาก Screen reader (`aria-hidden`) เพราะเป็นข้อมูลตัวอย่าง ข้อความหลักอยู่ในหัวข้อและย่อหน้า
- จอ < 768px ภาพตัวอย่างแอปเรียงการ์ดลงด้านล่างข้อความแทนการวางซ้อนกัน (ข้อความแชตกว้างเกินจอ 360px ถ้าวางซ้อน)
- **ต่างจาก Mockup เล็กน้อยเพื่อผ่านเกณฑ์:** ตัวหนังสือ 12–13px ขยายเป็น 14px (PRD 7.2), ย่อหน้าในการ์ดสีเขียวใช้สีขาวแทน `#EAF2E4` (เดิมได้ ≈ 3.9:1 ต่ำกว่า 4.5:1), ย่อหน้า Hero ใช้ Token `warn-ink` แทน `#4A3E1A` และการ์ดสีพีชใช้ `brand-deep` แทน `#5A3A1A` (ทั้งสองผ่าน 4.5:1)
- หัวข้อ h1 ลดขนาดตามจอ: 42px (มือถือ) / 56px (≥ 640px) / 76px (≥ 1024px ตาม Mockup)

**ผลตรวจ (จ. 14 ธ.ค. 2569):**

- Test ใหม่ 6 ตัวใน `src/pages/landing-page.test.tsx` รันก่อนเขียนโค้ดแล้ว Fail ทั้ง 6 หลังเขียนผ่านทั้งหมด
- `pnpm test:web` ผ่าน 131/131 (22 files) · `pnpm typecheck:web` ผ่าน · `pnpm lint:web` ผ่าน
- `frontend-review`: 🔴 0 · 🟡 1 แก้แล้ว (ใช้ `cn()` แทน template string ใน `landing-final-cta.tsx`)
- ดูภาพจาก Headless Chrome ที่ 360 / 768 / 1280 px แล้ว ไม่มีส่วนล้นจอ ภาพตัวอย่างอยู่ใต้ข้อความบนจอแคบ ยังต้องให้ผู้ใช้ดูเทียบ Mockup เอง

**แก้ตามรีวิว (จ. 14 ธ.ค. 2569):**

- ปุ่ม CTA ใหญ่สูง 58px ตาม Mockup จริง: ใช้ `min-h-[58px]!` เพราะ `tailwind-merge` ไม่รู้จัก `min-h-touch` ของ `buttonVariants` และ `.min-h-touch` อยู่หลังใน CSS จึงชนะ ต้นเหตุจริงแยกไปเป็น Task 030 (กระทบปุ่ม md/lg ทั้งแอป) ไม่แก้ `button.tsx` / `lib/utils.ts` ใน Task นี้
- ปุ่ม "สร้าง Club แรก" บนพื้นเข้มมีกรอบ Focus สีขาว (`focus-visible:outline-white`) แทนสีเข้มที่มองไม่เห็น
- Emoji ใน 3 ขั้นตอน (🌱 🔗 ✅) แยกเป็น `aria-hidden` ไม่ให้ Screen reader อ่าน
- การ์ด Feature ใช้ `minmax(min(280px,100%),1fr)` กันล้นจอที่แคบมาก · ปุ่มในส่วนหัวชิดขวา (`ml-auto`) เมื่อขึ้นบรรทัดใหม่บนมือถือ
- **ไม่ได้ใส่ `role="list"`** ใน `ul`/`ol`: กฎ `jsx-a11y/no-redundant-roles` (strict) ห้ามไว้ ถ้าต้องการต้องตั้งค่า Rule ให้ยกเว้น `ul`/`ol` ซึ่งเป็นการเปลี่ยน Lint ของทั้งโปรเจกต์ (preflight ของ Tailwind ตั้ง `list-style: none` ให้ทุก list ในแอปอยู่แล้ว ปัญหา VoiceOver ของ Safari จึงเป็นเรื่องทั้งแอป)
- Test เพิ่ม: แสดง Landing ระหว่างรอผลตรวจ Session และการพาไป `/home` ใช้ replace (ลองเอา `replace` ออกแล้ว Test นี้ Fail)
- `pnpm test:web` ผ่าน 132/132 (22 files) · `pnpm typecheck:web` ผ่าน · `pnpm lint:web` ผ่าน

**ต้องให้ผู้ใช้ตัดสินใจ:**

- พฤติกรรมของผู้ที่ Login แล้วบน `/` (ข้างบน)
- Contrast ของปุ่มสีส้ม (ตัวอักษรขาวบน `#D9701F` ≈ 3.3:1) ยังเป็นเรื่องเดิมจาก Task 003 หน้านี้ใช้ปุ่มเดียวกัน
- คำว่า "ฟรี" ("สมัครฟรี", "เริ่มสร้าง Club ฟรี", "ฟรี · ไม่ต้องติดตั้งแอป …") มาจาก Mockup แต่ PRD ไม่ได้พูดถึงราคา

**จุดที่ควรรีวิว:** `pnpm dev:web` แล้วเปิด `/` (ยังไม่ Login) ที่ 360, 390, 768 และ 1280 px เทียบกับ `docs/product/mockups/landing.dc.html` จากนั้น Login แล้วเปิด `/` อีกครั้ง ต้องไป `/home`

## อัปเดต 20 ธ.ค. 2569

- ผู้ใช้สั่งเอาคำว่า "ฟรี" ออก: ปุ่ม "สมัคร", "เริ่มสร้าง Club", ท้ายหน้า "ไม่ต้องติดตั้งแอป · ใช้ได้ทั้งมือถือและคอม" และยืนยันให้คนที่ Login แล้วไป `/home` ([C #45] ✅)
