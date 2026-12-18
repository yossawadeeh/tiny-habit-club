---
id: 047
title: Animation M4–M7 (ถึงเป้า, Reaction, Chat/Presence, เมนู/Dialog/Toast)
feature: ui-polish
kind: story
status: done
week: 6
estimate: 0.5d
risk: low
depends_on: [046, 023, 042]
branch: feat/ui-polish-motion-should
prd: [PRD-7.1]
---

## เป้าหมาย

Animation ระดับ Should ตาม 7.1 (ตัดได้ถ้า MVP ล่าช้า)

## Scope

- [x] M4 ถึงเป้า: แถบเป็นสีเขียว, ป้าย 🎉 ถึงเป้า เด้ง
- [x] M5 Reaction: Emoji scale และตัวเลขเพิ่ม
- [x] M6 Chat/Presence: ข้อความใหม่จางเข้า, จุดออนไลน์กะพริบเบา ๆ
- [x] M7 เมนู, Bottom Sheet, Dialog, Toast: เลื่อน/จางเข้าออก
- [x] ใช้กติกาเดียวกับ 046 รวมโหมดลดการเคลื่อนไหว

## Acceptance Criteria

- [x] M4–M7 ตาม 7.1 และไม่เคลื่อนที่เมื่อเปิดลดการเคลื่อนไหว

## Test ที่ต้องมี

- [x] Web unit: reduced-motion ของ component ที่เพิ่ม

## Notes

**Story:** ไม่มี Story ใน PRD ที่ Task นี้ทำเสร็จ (งานตาม PRD 7.1) จึงไม่ใส่ `covers:` / `touches:` · ไม่มี Agent รีวิวตามแผน จึงตั้ง `done` บน Branch เลย (ยังไม่ Merge)

**ที่ทำ (CSS keyframes ใน `main.css` `@theme` ไม่เพิ่ม library, ใช้ `useReducedMotion` / `Bump` / `useFreshKeys` ของ 046):**

- M4: `useJustBecame(flag)` (hook ใหม่) เล่น `animate-pop` ที่ 🎉 ใน `GoalBox` (ป้ายรายคน) และ chip ใน `ClubCard` เฉพาะตอนค่า `reached` เปลี่ยน false เป็น true ไม่เล่นตอนเปิดหน้าที่ถึงเป้าอยู่แล้ว · แถบเปลี่ยนสีเขียวด้วย transition สี (`GoalBox` มีอยู่แล้ว เพิ่มให้ `ClubCard`)
- M5: `ReactionChip` ใช้ `Bump` (เพิ่ม prop `animation="pop"`) ให้ Emoji เด้งและตัวเลขเพิ่มเมื่อ count เพิ่ม · chip ของ Emoji ที่ยังไม่มีใครกดเด้งทั้งอัน (`useFreshKeys`) · ไม่เล่นตอนเปิดหน้า ตอน count ลด
- M6: ข้อความใหม่ใน Chat จางเข้า (`animate-fade-in`) เฉพาะที่มาแบบ Live: `useFreshKeys` กับ seq เรียงใหม่สุดก่อน + `leading` และไม่เล่นจนกว่า History จะโหลด จึงไม่เล่นตอนโหลดครั้งแรกและตอนโหลดหน้าเก่า · จุดออนไลน์กะพริบเบา 2 ครั้ง (`animate-blink`) ผ่าน `useJustOnline` (ไม่นับจนกว่า presence snapshot แรกจะมา) ใน `GoalBox` และ `TodayCard`
- M7: `Dialog` (ใช้เป็น Bottom Sheet บนมือถือ): backdrop จาง, แผงเลื่อนขึ้น (`sheet-in`) บนมือถือ / ขยายเข้า (`dialog-in`) ตั้งแต่ md · Toast เลื่อนขึ้นจางเข้า และจางออก 200ms สุดท้ายของ 3 วินาที (เคลียร์ Timer ตอน unmount) · เมนูบัญชี, เมนูสมาชิก, ตัวเลือก Reaction: `animate-menu-in` · ลดการเคลื่อนไหว: เหลือแค่ `animate-fade` (Hook สำหรับ Dialog/Toast/Chat/จุด/เด้ง, Tailwind `motion-reduce:` สำหรับเมนู) และ CSS global ตัด animation อยู่แล้ว
- `lib/utils.ts`: ลงทะเบียน `animate-*` ทุกตัวใน `extendTailwindMerge` + Test ใน `utils.test.ts`

**ตัดสินใจเอง (เทคนิค):**

- Dialog/Sheet **ไม่มี Animation ตอนปิด** (มีแค่ตอนเปิด) เพราะผู้เรียกปิดด้วยการ unmount ทันที ถ้าหน่วงการปิดจะกระทบทุก Dialog และ Test เดิม ส่วน Toast มีทั้งเข้าและออก
- ข้อความของฉันใน Chat ไม่จางเข้า (เพราะขึ้นเป็น "กำลังส่ง…" ไปแล้ว การเปลี่ยนเป็น "ส่งแล้ว" ไม่ควรเล่นซ้ำ) จางเฉพาะของคนอื่น
- ข้อความที่มาจาก resume หลังต่อสัญญาณใหม่นับเป็น Live และจางเข้า

**รอคุณยืนยัน:**

- Dialog/Sheet ปิดแบบหายทันที (ไม่ Animation ตอนปิด) โอเคไหม ถ้าต้องการจะทำเป็น Task แยก
- จุดออนไลน์กะพริบ 2 ครั้ง (700ms x 2) และขยายถึง 1.5 เท่า ปรับได้
- ป้าย 🎉 ถึงเป้าใน Home (`ClubCard`) เด้งทั้ง chip
- ยังไม่ได้ลองดูด้วยตาจริงในเบราว์เซอร์ ควรลอง: กด Reaction, เปิด Dialog/เมนู, รอ Toast, เปิดโหมดลดการเคลื่อนไหว
- Test เขียนหลังโค้ดในรอบนี้ (ไม่ได้ Fail ก่อน) เพราะเป็น Animation ล้วน
