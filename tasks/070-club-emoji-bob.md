---
id: 070
title: Emoji ของ Club ในการ์ด "วันนี้ของ Club" ขยับขึ้นลงเบา ๆ
feature: ui-polish
kind: story
covers: []
touches: []
status: review
week: 6
estimate: 0.25d
risk: low
depends_on: [060, 064, 065]
branch: feat/club-emoji-bob
prd: [PRD-7.1]
---

## เป้าหมาย

ในหน้า Club การ์ด "☀️ วันนี้ของ Club" มี Emoji ของ Club ตัวใหญ่ข้างตัวเลข "X/Y คน" ให้ตัวนั้นขยับขึ้นลงเบา ๆ ช้า ๆ ต่อเนื่อง ตามที่ผู้ใช้สั่งด้วยเสียง 20 ธ.ค. ([C #70], M16) ไม่แตะอย่างอื่นในการ์ดและไม่แตะ Layout หน้า Club

## Scope

- [x] UI: `today-card.tsx` ใส่ `animate-bob` ที่ Emoji (เฉพาะเมื่อไม่ลดการเคลื่อนไหวและมี Emoji) · หยุดเมื่อแท็บถูกซ่อนด้วย `data-motion-paused`
- [x] Token `animate-bob` + keyframe `bob` ใน `main.css` · ลงทะเบียนใน `cn()`
- [x] Docs: [C #70], PRD 7.1 (M16 + กติกา), หมายเหตุใน Mockup `motion.dc.html`

## Acceptance Criteria

- [x] ขยับเฉพาะ Emoji (`transform` อย่างเดียว) ตัวเลข หัวข้อ รูปสมาชิกนิ่ง กล่อง Emoji ขนาดเท่าเดิม ไม่ถูก `overflow` ของการ์ด (Layout D) ตัด ไม่ทับหัวข้อที่ 360px
- [x] `aria-hidden` เหมือนเดิม · Club ที่ไม่มี Emoji ไม่แสดงอะไร
- [x] เปิดลดการเคลื่อนไหว: ไม่มีคลาส animation, E2E ไม่มี Animation ที่กำลังเล่นที่ Emoji
- [x] แท็บที่ถูกซ่อนหยุด Animation
- [x] ไม่แก้ `club-page.tsx` และกฎ Grid/เลื่อน การ์ดคง Layout เดสก์ท็อป (≥ 1200px) และมือถือ

## Test ที่ต้องมี

- [x] Web unit: `cn()` รู้จัก `animate-bob` · การ์ด: มีคลาส (ปกติ), ไม่มี (ลดการเคลื่อนไหว), ไม่มี Emoji ไม่แสดง, `aria-hidden`, หยุดเมื่อแท็บซ่อน
- [x] E2E (`auth-home-motion.spec.ts`): หน้า Club Emoji กำลังเล่น Animation, ลดการเคลื่อนไหวไม่มี, ไม่ทับหัวข้อที่ 360px

## นอก Scope

- หน้าอื่น, Emoji ตัวอื่น (หัว Club, Sidebar), `club-page.tsx`

## Notes

ไม่มี Story ใน PRD ที่ Task นี้ทำเสร็จ (งานตาม PRD 7.1 ใหม่ M16, [C #70]) จึงไม่ใส่ `covers:` / `touches:`

**ที่ทำ:** Emoji ถูกห่อสองชั้น: ชั้นนอก (`aria-hidden`, ขนาดตัวอักษรเดิม, `data-motion-paused` เมื่อแท็บซ่อน) ชั้นในเป็น `block` ที่ใส่ `animate-bob` (ไม่ใส่เมื่อลดการเคลื่อนไหว) เพราะกฎหยุดใน `main.css` มีผลกับลูกของ element ที่ติดป้าย ไม่ใช่ตัวมันเอง · ใช้ `usePageVisible` ใน `TodayCard` เอง เพราะห้ามแก้ `club-page.tsx` · Keyframe `bob` ใหม่ (3s ease-in-out, ขึ้น 6px แล้วกลับ) เพราะ `float` ของ 060 (7s, 10px) ช้าและสูงเกินไปสำหรับ Emoji ข้างตัวเลข

**ตัดสินใจเอง (เทคนิค):** E2E เพิ่มใน `auth-home-motion.spec.ts` ใช้บัญชี `member` (เหตุผลเดียวกับ 064) · ภาพตรวจ `docs/product/emoji-070/` (360 และ 1280) ถ่ายเมื่อตั้ง `EMOJI_SHOTS=1` เท่านั้น · พอร์ต `E2E_API_PORT=18470 E2E_WEB_PORT=15470`

**ผลตรวจ:** ดูที่รายงานตอนส่งงาน (Commit ล่าสุดของ Branch)
