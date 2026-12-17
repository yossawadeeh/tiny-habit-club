---
id: 046
title: Animation M1–M3 (Check-in สำเร็จ, Activity ใหม่, สถานะวันนี้) และโหมดลดการเคลื่อนไหว
feature: ui-polish
kind: story
status: review
week: 6
estimate: 1d
risk: medium
depends_on: [021]
branch: feat/ui-polish-motion-must
prd: [PRD-7.1]
---

## เป้าหมาย

Animation ระดับ Must ตาม 7.1 และ Motion Prototype ใน Mockup โดยเคารพ `prefers-reduced-motion`

## Scope

- [x] M1: ปุ่มเด้งเป็น ✅, 🎉 ลอย, ตัวเลขนับขึ้น, แถบเติม (≤ 1.2 วินาที) เล่นหลังบันทึกสำเร็จเท่านั้น
- [x] M2: Activity ใหม่เลื่อนเข้าจากบนพร้อมไฮไลต์ ~1 วินาที
- [x] M3: รูปสมาชิกย้ายไปกลุ่ม "ทำแล้ว" และ X/Y นับขึ้น
- [x] ใช้แค่ `transform` / `opacity`, ease-out, 150–250ms · ลดการเคลื่อนไหว → เหลือแค่สี/จาง

## Acceptance Criteria

- [x] M1–M3 ตาม 7.1 · บันทึกไม่สำเร็จไม่เล่น M1 · เปิดโหมดลดการเคลื่อนไหวแล้วไม่มีการเคลื่อนที่

## Test ที่ต้องมี

- [x] Web unit: M1 ไม่เล่นเมื่อ mutation fail · reduced-motion ปิดคลาสเคลื่อนที่ (mock matchMedia)

## นอก Scope

- M4–M7 (047)

## Notes

**Story:** ไม่มี Story ใน PRD ที่ Task นี้ทำเสร็จ (เป็นงานตาม PRD 7.1) จึงไม่ใส่ `covers:` / `touches:`

**ที่ทำ (ไม่เพิ่ม dependency ใช้ CSS keyframes + Tailwind v4 `@theme` ใน `src/style/main.css`):**

- M1: `CheckInDialog` เรียก `onCreated` เฉพาะเมื่อบันทึกสำเร็จ (และไม่ใช่ย้อนหลัง) → `CheckInControl` เล่น `animate-pop` + `CelebrationBurst` (🎉✨🔥🎊✨ ลอยขึ้น) ตอนข้อมูล ✅ มาถึงจริง ไม่เกิน 1.2 วินาที เคลียร์ Timer ตอน unmount · เลขนับขึ้น (`Bump`) ใน TodayCard X/Y, GoalBox (จำนวนคนถึงเป้า, count, Streak ต่อแถว), StreakCard (Streak, count) · แถบเติมด้วย transition ความกว้าง 600ms
- M2: `useFreshKeys(ids, { leading: true })` ใน `ActivityFeed` ไฮไลต์เฉพาะรายการใหม่ด้านบน (ไม่เล่นกับรายการเก่าที่โหลดต่อด้านล่างหรือตอนเปิดหน้า) → `animate-slide-in` 1 วินาที
- M3: TodayCard ใช้ `useFreshKeys` ให้คนที่เพิ่งย้ายไป "ทำแล้ว" เด้ง (`animate-pop`) และเลข X/Y ใช้ `Bump`
- ลดการเคลื่อนไหว: `useReducedMotion` (matchMedia) ทำให้ Component ไม่ใส่คลาสเคลื่อนที่และไม่ render 🎉 ส่วน CSS เดิมใน `main.css` ตัด animation/transition ทั้งหมดอยู่แล้ว
- ของใหม่ที่ใช้ร่วม: `src/components/{bump,celebration-burst}.tsx`, `src/hooks/{use-reduced-motion,use-fresh-keys}.ts`, `src/lib/fresh-keys.ts`, `mockReducedMotion` ใน `test-utils.tsx` (และ `renderWithProviders` ใช้ `wrapper` เพื่อให้ `rerender` ยังมี Provider)

**ตัดสินใจเอง (เทคนิค):**

- แถบความคืบหน้าใช้ transition `width` ตาม Motion Prototype (ไม่ใช่ `transform`) เพราะ scaleX ทำให้ปลายแถบโค้งเพี้ยน และแถบสูงแค่ 8–12px ผลต่อประสิทธิภาพน้อยมาก ส่วนอื่นใช้ `transform` / `opacity` (ไฮไลต์ M2 ใช้ background-color ตามต้นแบบ)
- รายการ Activity ทุกรายการมี padding `px-2 py-1.5` และ gap ลดลงเป็น `gap-1` (ระยะรวมเท่าเดิม) เพื่อให้ไฮไลต์มีที่ว่างรอบข้อความ แต่เนื้อหาเยื้องเข้า 8px
- ตัวเลขเล่น `Bump` เฉพาะตอนเพิ่มขึ้น (ลดลงเช่นยกเลิก Check-in เปลี่ยนเงียบ ๆ) และไม่เล่นตอนเปิดหน้าครั้งแรก
- M3 ไม่ทำ FLIP ย้ายตำแหน่งจริงระหว่างสองกลุ่ม ใช้เด้งที่รูปใน "ทำแล้ว" ตามต้นแบบ

**แก้ตามรีวิว:** 🎉 ชิ้นสุดท้ายจบที่ 1180ms (ดีเลย์ 70ms x 4 + 900ms) ไม่เกิน 1.2 วินาที · Timer ผูกกับ "มี Check-in หรือไม่" ไม่ใช่ตัว object จึงไม่เริ่มใหม่เมื่อ refetch · M2 เล่นเฉพาะรายการที่มาจาก Stream (`liveArrivals` ใน `feed-sync.ts`) การ reload/resync/reset ไม่เลื่อนเข้า · `ClubPage` ใส่ `key={clubId}` ที่ `ClubLoader` เพราะหน้าถูกใช้ซ้ำข้าม Club ไม่ให้ state ของ Bump/รายการใหม่ติดไปด้วย · `onCreated` ไม่ถูกเรียกเมื่อบันทึกแล้วตกเป็นย้อนหลัง (มี Test)

**รอคุณยืนยัน:**

- Bump ของตัวเลขรายคนใน GoalBox (count และ Streak) เล่นเฉพาะแถวของฉัน ส่วนจำนวนคนถึงเป้ารวมและ X/Y ของ TodayCard เล่นกับทุกคนตาม M3 โอเคไหม

- แถบใช้ width transition แทน transform (ดูด้านบน) โอเคไหม
- เนื้อหา Activity เยื้องเข้า 8px จากการเพิ่ม padding เพื่อรองรับไฮไลต์ โอเคไหม
- 🎉 ลอยแสดงทั้งในหน้า Club (chip "✅ ทำแล้ว") และบนการ์ด Home
- ยังไม่ได้ลองดูด้วยตาจริงในเบราว์เซอร์ (ตรวจด้วย Test และ build ว่ามี keyframes ใน CSS) ควรลอง Check-in และเปิดโหมดลดการเคลื่อนไหวดู
