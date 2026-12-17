---
id: 030
title: ขนาดปุ่ม md/lg ไม่มีผล เพราะ tailwind-merge ไม่รู้จัก spacing `touch`
feature: ui-polish
kind: fix
status: done
week: 5
estimate: 0.5d
risk: low
depends_on: []
branch: fix/client-button-size-tailwind-merge
prd: ["7.2 Responsive"]
---

## เป้าหมาย

ปุ่ม `size="md"` (`min-h-12`, 48px) และ `size="lg"` (`min-h-14`, 56px) ใน `src/components/button.tsx` สูงตามที่กำหนดจริง ตอนนี้ทุกปุ่มสูง 44px (`min-h-touch`) เท่ากันหมด

## Scope

- [x] UI: สอน `tailwind-merge` ให้รู้จัก spacing `touch` ใน `src/lib/utils.ts` ด้วย `extendTailwindMerge` (เช่น เพิ่ม `touch` ใน theme `spacing`) เพื่อให้ `min-h-12` / `min-h-14` ที่มาทีหลังลบ `min-h-touch` ออก
- [ ] ตรวจปุ่มทุกขนาดด้วยสายตา (ทุกหน้าที่ใช้ `Button` หรือ `buttonVariants` ขนาด md/lg)
- [x] ถ้าแก้แล้ว ลบ `!` ใน `src/features/landing/utils/cta.ts` (Task 028 ใช้ `min-h-[58px]!` เลี่ยงปัญหานี้ไว้)
- API / DB: ไม่มี

## Acceptance Criteria

- [x] `cn(buttonVariants({ size: "md" }))` ไม่มี `min-h-touch` และปุ่มสูง 48px · `size: "lg"` สูง 56px · `size: "sm"` ยังสูง 44px
- [x] ปุ่มทุกขนาดยังไม่เตี้ยกว่า 44px (PRD 7.2)
- [ ] หน้าตาของทุกหน้าที่มีปุ่ม md/lg ยังตาม Look D — **รอผู้ใช้ดูในเบราว์เซอร์** เพราะปุ่มจะสูงขึ้นทั้งแอป
- [x] `pnpm test:web`, `pnpm typecheck:web` และ `pnpm lint:web` ผ่าน

## Test ที่ต้องมี

- [x] Unit: `cn("min-h-touch", "min-h-12")` เหลือ `min-h-12` · `buttonVariants` ขนาด sm/md/lg ได้ class ความสูงที่ถูกต้องเพียงตัวเดียว

## นอก Scope

- เปลี่ยนขนาดหรือหน้าตาปุ่มนอกเหนือจากที่ `button.tsx` กำหนดไว้แล้ว

## Notes

**ที่มา (จ. 14 ธ.ค. 2569):** พบระหว่างรีวิว Task 028 (Landing) `buttonVariants` ใส่ `min-h-touch` ใน base และ `min-h-12` / `min-h-14` ใน size แต่ `tailwind-merge` ไม่รู้จักค่า `touch` (เป็น spacing ที่เราเพิ่มเองใน `main.css`) จึงไม่ถือว่าชนกันและเก็บไว้ทั้งสอง class ส่วนใน CSS ที่ Tailwind สร้าง `.min-h-touch` อยู่หลัง `.min-h-12` / `.min-h-14` จึงชนะ ผลคือปุ่ม md/lg สูง 44px ทุกที่ กระทบทุกปุ่มขนาด md/lg ในแอป จึงต้องดูหน้าตาหลังแก้

### ผลการทำ (พฤ. 18 ธ.ค. 2569)

- `src/lib/utils.ts`: `cn` ใช้ `extendTailwindMerge` เพิ่ม `touch` ใน theme `spacing` · `src/features/landing/utils/cta.ts`: ลบ `!` และคำอธิบาย workaround
- Test `src/lib/utils.test.ts` (Fail 4/5 ก่อนแก้): `cn("min-h-touch","min-h-12")` → `min-h-12`, ขนาด sm/md/lg มี class ความสูงตัวเดียว (`min-h-touch` / `min-h-12` / `min-h-14`), `min-h-[58px]` ของ Landing ชนะโดยไม่ต้องใช้ `!`
- ผลตรวจ: `pnpm test:web` 31 ไฟล์ 219 pass · `pnpm typecheck:web` และ `pnpm lint:web` ผ่าน
- frontend-review: ไม่มี 🔴 · พบว่า radius token ของเรา (`rounded-card` ฯลฯ) มีปัญหาแบบเดียวกัน แยกเป็น Task 051 (todo) เพราะนอก Scope และยังไม่กระทบหน้าจอ

**รอคุณยืนยัน**

- ปุ่ม `size="md"` (ค่าเริ่มต้น เกือบทุกปุ่มในแอป) สูงขึ้นจาก 44px เป็น 48px และ `lg` เป็น 56px ตามที่ `button.tsx` ตั้งไว้ตั้งแต่แรก ยังไม่ได้ดูในเบราว์เซอร์ · **ลองเอง:** `pnpm dev:web` แล้วดูหน้า Login/Signup, Home, หน้า Club (ปุ่ม Check-in) และ Landing (ปุ่ม CTA 58px) ว่ายังตาม Look D · ปุ่ม `sm` ใน Dialog และ Landing header ยัง 44px

- **ตรวจแบบอิสระ (Sonnet medium, ศ. 18 ธ.ค. 2569):** SHOULD-FIX แก้แล้ว: `buttonVariants` ผ่าน `cn` ในตัวเอง ที่ใช้ `className={buttonVariants(...)}` ตรง ๆ (join-club, club-card, app-layout ฯลฯ) จึงได้ขนาด md/lg ถูกต้องด้วย พร้อม Test ที่ไม่ห่อ `cn` · NIT ไม่ต้องแก้ (ทุกขนาด ≥ 44px, การ merge spacing อื่นถูกต้อง)
