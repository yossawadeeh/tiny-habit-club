---
id: 060
title: Animation หน้า Landing (ดอกไม้หมุน, การ์ดลอย, เลื่อนขึ้นตอนเลื่อนถึง, ปุ่มเต้น)
feature: ui-polish
kind: story
covers: []
touches: []
status: review
week: 6
estimate: 0.5d
risk: low
depends_on: [028, 046, 047]
branch: feat/landing-animation
prd: [PRD-7.1]
---

## เป้าหมาย

หน้า Landing (`/`) มี Animation สวย ๆ ตามที่ผู้ใช้สั่ง 20 ธ.ค. ([C #59]): ดอกไม้หมุน การ์ดขยับ และของที่ขยับเบา ๆ โดยยังเป็นสไตล์ Look D และเคารพ `prefers-reduced-motion`

## Scope

- [x] M8 ดอกไม้/ใบไม้ตกแต่ง (🌸 🌼 🌻 หมุนช้าและลอย, 🍃 โยก, ✨ กะพริบ, 🔥 ไหว) รอบ Hero และปุ่มท้ายหน้า · `aria-hidden`
- [x] M9 การ์ดตัวอย่างแอป เข้าฉากทีละใบแล้วลอยเบา ๆ ต่างจังหวะ
- [x] M10 การ์ดฟีเจอร์ 4 ใบ, 3 ขั้นตอน และส่วนท้ายหน้า เลื่อนขึ้นตอนเลื่อนถึง (`IntersectionObserver`) + ยกเมื่อเอาเมาส์ชี้
- [x] M11 ปุ่มหลักสีส้ม (Hero, ท้ายหน้า) มีวงแหวนเต้นด้านหลัง
- [x] M12 แถบและตัวเลขในการ์ดตัวอย่าง "วิ่งเช้า" นับขึ้นครั้งแรกที่เห็น
- [x] Hook ใหม่ใน `src/hooks`: `use-in-view`, `use-reveal`, `use-count-up`, `use-page-visible` · Token `animate-*` ใน `main.css` + ลงทะเบียนใน `cn()`
- [x] Docs: [C #59], PRD 7.1 (M8–M12), หมายเหตุใน Motion Mockup

## Acceptance Criteria

- [x] ใช้เฉพาะ `transform` / `opacity` ไม่ทำให้ Layout ขยับ, ไม่มีแถบเลื่อนแนวนอนที่ 360/390/1280, ตัวหนังสือบนมือถือไม่เล็กกว่า 14px, ความสูงปุ่มเท่าเดิม
- [x] เปิดลดการเคลื่อนไหว: ไม่มีหมุน/ลอย/วงแหวน/เลื่อนขึ้น, เนื้อหาโผล่ทันที, ตัวเลขขึ้นค่าสุดท้ายเลย
- [x] ถ้า `IntersectionObserver` ไม่มี เนื้อหาไม่ถูกซ่อน
- [x] แท็บที่ถูกซ่อนหยุด Animation ทั้งหน้า
- [x] ข้อความทั้งหมดของ Landing ยังอยู่ครบ (Test เดิมผ่าน)

## Test ที่ต้องมี

- [x] Web unit: ลดการเคลื่อนไหว (ไม่มีคลาส animation, เนื้อหาโผล่ทันที), Reveal เปลี่ยนสถานะเมื่อ intersect (mock `IntersectionObserver`), ของตกแต่ง `aria-hidden`, ไม่มี `IntersectionObserver` แล้วเนื้อหายังเห็น, count-up
- [x] E2E (`landing-motion.spec.ts`): ที่ 360 และ 1280 ไม่มีแถบเลื่อนแนวนอน · ลดการเคลื่อนไหว → ของตกแต่งไม่มี Animation ที่กำลังเล่น และเนื้อหาเห็นครบ · ปกติ → ดอกไม้มี Animation กำลังเล่น

## นอก Scope

- Animation หน้าอื่น, Parallax ตามการเลื่อน, Library ภายนอก

## Notes

**Story:** ไม่มี Story ใน PRD ที่ Task นี้ทำเสร็จ (งานตาม PRD 7.1 ใหม่ M8–M12, [C #59]) จึงไม่ใส่ `covers:` / `touches:` · ผู้ใช้สั่งด้วยเสียง 20 ธ.ค. 2569 · ไม่เพิ่ม dependency (CSS keyframes + Tailwind `@theme` ใน `main.css`)

**ที่ทำ:**

- **ดอกไม้/ใบไม้ (M8):** `Decor` (`features/landing/components/decor.tsx`) · 🌻 🌸 🌼 หมุนช้า 36 วินาที/รอบ + ลอยวน 14 วินาที (`animate-bloom` = `drift` ใช้ `transform` ร่วมกับ `spin-slow` ใช้ property `rotate` จึงอยู่บน element เดียวกันได้) · 🍃 🌱 โยก (`sway`) · ✨ กะพริบ (`twinkle`) · 🔥 ท้ายหน้าไหว (`flicker`) · 🌅 ในการ์ด Check-in ลอย · ทุกตัว `aria-hidden` + `pointer-events-none` + `data-decor` · เริ่มกลางวงต่างกัน (ดีเลย์ติดลบ) ไม่ขยับพร้อมกัน
- **การ์ดตัวอย่าง (M9, M12):** `AppPreview` ใช้ `useInView` เมื่อเห็นครั้งแรก การ์ด 4 ใบเข้าฉากทีละใบ (ห่าง 160ms, 700ms ต่อใบ `animate-card`) แล้วลอยขึ้นลง (6.4–7.9 วินาที ต่างจังหวะ) · แถบ "วิ่งเช้า" เติมด้วย `scaleX` 1.1 วินาที และเลขนับ 0/3 → 1/3 → 2/3 (`useCountUp`)
- **เลื่อนขึ้นตอนเลื่อนถึง (M10):** `useReveal` (ใน `src/hooks`) ใช้กับการ์ดฟีเจอร์ 4 ใบ (ห่าง 90ms), หัวข้อและ 3 ขั้นตอน (ห่าง 130ms), ข้อความและปุ่มของส่วนท้าย · ยกการ์ดขึ้น 4px และเอียงไอคอนเมื่อชี้ (`.hover-lift`, `.hover-tilt` เฉพาะ `(hover: hover)` และไม่ลดการเคลื่อนไหว)
- **ปุ่มส้ม (M11):** `PrimaryCta` วงแหวนสีส้มอยู่ด้านหลังปุ่ม (element พี่น้อง ไม่ใช่ลูกของ Link) ขยายและจางทุก 2.6 วินาที · ปุ่มไม่เปลี่ยนขนาด/สี/ชื่อที่ Screen Reader อ่าน (E2E วัดความสูง 58px และสีเดิม)
- **หยุดเมื่อแท็บถูกซ่อน:** `usePageVisible` → `data-motion-paused` ที่ราก `LandingPage` → กฎใน `main.css` ตั้ง `animation-play-state: paused`
- **Hook ใหม่ใน `src/hooks`:** `use-in-view`, `use-reveal`, `use-count-up`, `use-page-visible` · `test-utils`: `mockIntersectionObserver` · `lib/utils.ts` ลงทะเบียน `bloom, sway, twinkle, flicker, float, card, reveal, cta-ring, grow-x` ใน `extendTailwindMerge` (มี Test)
- **ไม่ให้เนื้อหาหาย:** ถ้าไม่มี `IntersectionObserver` หรือสร้างไม่ได้ `useInView` เป็น true ตั้งแต่ต้น (เนื้อหาไม่ถูกซ่อน) · ลดการเคลื่อนไหว: ไม่ใส่คลาส animation และไม่สร้าง Observer เลย, ตัวเลขขึ้น 2/3 ทันที, ไม่มีวงแหวน (ส่วน CSS global เดิมตัด animation อยู่แล้วอีกชั้น)
- **Docs:** [C #59], PRD 7.1 แถว M8–M12 + กติกา Landing + Scope, หมายเหตุและตัวอย่างเล็ก (ดอกไม้หมุน, วงแหวน) ท้าย `motion.dc.html`
- **ภาพตรวจ:** `docs/product/animation-060/` (1280 และ 390 ปกติ/ลดการเคลื่อนไหว ลำดับเฟรมตอนโหลดและตอนเลื่อน) · ดูแล้วไม่เจอ Layout เพี้ยนหรือเลื่อนแนวนอน

**ตัดสินใจเอง (เทคนิค):**

- การ์ดตัวอย่างใช้ `translate`/`scale` (property แยก) สำหรับเข้าฉาก และ `transform` สำหรับลอย เพราะ Tailwind v4 `rotate-*` ใช้ property `rotate` อยู่แล้ว จึงไม่ชนกับการเอียงเดิมของการ์ด
- ไม่ทำ shimmer วิ่งผ่านปุ่ม เพราะแถบสว่างทับตัวหนังสือสีขาวจะลด Contrast ชั่วขณะ ใช้วงแหวนด้านหลังแทน (ตรงกับ "ชีพจร" ที่ขอ)
- ตัวหนังสือ Hero ไม่มี Entrance (กัน LCP ช้าลง) ขยับเฉพาะการ์ดตัวอย่างและของตกแต่ง
- ขยับ 🌻 ลงต่ำและซ้ายอีกเล็กน้อย (`-bottom-14 -left-10`) เพราะตอนหมุนใบเอื้อมไปทับย่อหน้า · 🌼 ท้ายหน้าไม่ทับปุ่ม
- เพิ่มกฎ Landing ใน PRD ว่าได้ยกเว้นเรื่องระยะเวลา 150–250ms (วนซ้ำช้า ๆ, เข้าฉากไม่เกิน 800ms)
- E2E ใช้พอร์ตเฉพาะ (`E2E_API_PORT=18460 E2E_WEB_PORT=15460`) เพราะ Lane อื่นอาจใช้พอร์ตมาตรฐานอยู่ · `prettier --check` ฟ้อง `chat-panel.test.tsx` ที่ไม่ใช่ไฟล์ของ Task นี้ (มีอยู่ก่อน ไม่แตะ)
- Test ฝั่ง unit เขียนก่อนโค้ด (Hook Fail ตอนยังไม่มีไฟล์) ส่วน Test ระดับ Landing เขียนพร้อมโค้ด

**ผลตรวจ:** `pnpm test:web` 70 ไฟล์ 552 test ผ่าน · `typecheck:web` และ `lint:web` ผ่าน · `test:e2e:web` 32 ผ่าน (รวม `landing-motion.spec.ts` 6 ตัว) · `tasks:board:check` ดูท้ายงาน · ยังไม่ได้รัน `frontend-review` ด้วย Agent แยก (ให้ผู้ประสานงานรีวิวก่อน Merge)

**รอคุณยืนยัน:**

- เลือก Emoji: 🌻 🌸 🌼 (ดอกไม้หมุน), 🍃 🌱 (ใบไม้), ✨, 🔥, 🌅 · อยากเปลี่ยนเป็นรูป SVG วาดเองหรือเพิ่ม/ลดชนิดไหม
- ความเร็ว: ดอกไม้หมุนรอบละ 36 วินาที ลอยวนรอบละ 14 วินาที, การ์ดลอยรอบละ ~7 วินาที (ขยับ ±10px), วงแหวนทุก 2.6 วินาที · เร็ว/ช้ากว่านี้ปรับได้ที่ `main.css`
- เลื่อนขึ้นแล้วไม่เล่นซ้ำเมื่อเลื่อนกลับ (ครั้งเดียว)
- ยังไม่ได้ลองด้วยตาบนเครื่องจริง/เบราว์เซอร์อื่น (ตรวจด้วยภาพ Chromium และ E2E) ควรลองบนมือถือจริงว่าลื่นไหม
