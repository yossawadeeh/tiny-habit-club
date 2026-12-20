---
id: 069
title: กรอบแอปตรึงติดหน้าต่าง เลื่อนเฉพาะเนื้อหา
feature: ui-polish
kind: story
status: review
week: 6
estimate: 0.3d
risk: medium
depends_on: [067]
branch: feat/app-shell-fixed
prd: [PRD-6.1, PRD-7.2]
covers: []
touches: []
---

## เป้าหมาย

บน Tablet และ Desktop (≥ 768px) พื้นหลังสีเทากับกรอบมนและเงาอยู่กับที่ตอนเลื่อน เลื่อนได้เฉพาะพื้นที่เนื้อหา ([C #69]) แทนวิธี `sticky` ของ Task 067 โดยคงผลที่ผู้ใช้เห็นของ [C #67] ครบ

## Scope

- [x] `app-layout.tsx`: กรอบนอกสูงเท่าหน้าต่าง (`md:h-dvh md:overflow-hidden`), กรอบแอปสูง `100dvh - 72px` ตายตัว, เมนูซ้ายสูงเต็มกรอบ (เลิก `sticky` และ `top-[50px]` / `h-[calc(100dvh-100px)]` ของ 067), `<main>` เป็นที่เดียวที่เลื่อน (`md:overflow-y-auto md:min-h-0`) พร้อมแถบเลื่อนบางที่เข้ากับกรอบ
- [x] เปลี่ยนหน้า (pathname เปลี่ยน รวมสลับ Club ในเมนูซ้าย) เลื่อนเนื้อหากลับบนสุด
- [x] เมนูซ้ายเป็นชั้นเหนือเนื้อหา (`relative z-20`) เพื่อไม่ให้การ์ดที่ยกขึ้นตอน hover บังเมนูบัญชีที่เปิดขึ้นด้านบน (ผู้ใช้แจ้งเพิ่ม 20 ธ.ค. เสียง)
- [x] แป้นพิมพ์: PageUp/PageDown/Home/End/Space/ลูกศร เลื่อนเนื้อหาเมื่อไม่มีอะไรโฟกัสหรือโฟกัสอยู่ที่ลิงก์ในเมนูซ้าย (`hooks/use-keyboard-scroll.ts`)
- [x] Mobile (< 768px) ไม่เปลี่ยน
- [x] Decision [C #69], PRD 6.1 / 7.2

## Acceptance Criteria

- [x] 1280x720 หน้ายาว: เลื่อนเนื้อหาแล้วกรอบและเมนูไม่ขยับ (กรอบอยู่ห่างขอบบน 36px เสมอ), `window.scrollY` = 0, พื้นเทาและมุมมน/เงาเห็นครบ
- [x] เมาส์วงล้อบนเนื้อหาเลื่อนเนื้อหา, บนขอบเทาไม่เกิดอะไรแปลก
- [x] ปุ่ม "สร้าง Club ใหม่" และปุ่มบัญชีอยู่ในหน้าต่างและกดได้เสมอ ที่ 1280x720, 1024x720, 1280x500 (ผลของ [C #67] คงเดิม), เมนูบัญชียังเปิดขึ้นด้านบนไม่ถูกตัด
- [x] เปลี่ยนหน้าแล้วเนื้อหากลับบนสุด
- [x] Mobile (390px) ยังเลื่อนทั้งหน้า แถบเมนูล่างอยู่ที่เดิม
- [x] เมนูบัญชีที่เปิดอยู่ (1280 และ 1024) อยู่เหนือการ์ดที่ถูกยกตอน hover: ทุกรายการในเมนูและขอบขวาของเมนูที่ยื่นเข้าไปในเนื้อหาเป็นของเมนู (`elementFromPoint`)
- [x] หน้าต่างไม่เลื่อนเอง (`scrollHeight - innerHeight <= 0`) แม้มีข้อความ `sr-only` ในเนื้อหา

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [x] Web unit (`app-layout.test.tsx`): class ของกรอบนอก/กรอบแอป/main/เมนูจาก md ขึ้น, ไม่มี `sticky` ที่เมนู, class ของ phone ไม่เปลี่ยน, เปลี่ยน pathname แล้ว `main.scrollTop` กลับ 0 (ล้มก่อนแก้)
- [x] E2E (`e2e/app-shell.spec.ts` แทน `sidebar-sticky.spec.ts`): ตามเกณฑ์ข้างบน ที่ 1280x720, 1024x720, 1280x500 และ phone 390 + เมนูบัญชีเหนือการ์ด hover ที่ 1280 และ 1024 (ล้มก่อนแก้ทั้งสองขนาด)
- [x] Web unit `use-keyboard-scroll.test.tsx`: แป้นเลื่อนเนื้อหา, ไม่แย่ง Space/Enter ของปุ่ม, ไม่แตะช่องกรอก/เมนู/Dialog, ไม่ทำอะไรบน phone

## นอก Scope

- เปลี่ยนหน้าตาเมนู, Mobile, หน้า Landing / Login / สมัคร / เข้าร่วม (ไม่ได้อยู่ใน AppLayout)
- `pages/club-page.tsx` และ `features/chat` (Task 065 กำลังเขียน Layout ใหม่)

## Notes

- ผู้ใช้สั่ง 20 ธ.ค. 2569 (เสียง): "มีกรอบสีเทาอยู่ข้างหลังกรอบเมนูกับการ์ด เวลาเลื่อนมันขยับตามหน้า อยากให้อยู่กับที่" และเพิ่มระหว่างทำ: เปิดเมนูบัญชีที่ Home แล้ว hover การ์ดแรก การ์ดบังเมนู
- เลขตัดสินใจ: ใช้ **[C #69]** (ตรงเลข Task) ไม่ใช่ #68 เพราะ Task 068 ยังไม่ได้ Merge และน่าจะใช้ #68 กันชนกัน (#65 สงวนให้ Task 065)
- โครงสร้าง: กรอบนอก `md:h-dvh md:overflow-hidden` · กรอบแอป `md:h-[calc(100dvh-72px)] md:min-h-0` · เมนู `md:flex-1` (คอลัมน์เมนู `md:flex md:flex-col`) · `<main>` `md:overflow-y-auto md:min-h-0 md:relative` + แถบเลื่อนบาง (`scrollbar-width: thin`, สี `--color-line`) · ไม่มี transform/filter/will-change ในเปลือก (มี unit test ตรวจ) · phone ไม่เปลี่ยน
- แถบเลื่อนไม่ได้ `scrollbar-gutter: stable`: หน้าสั้นไม่เหลือช่องว่างข้างขวา หน้ายาวแถบจะกินความกว้างเนื้อหา ~8px ตอนปรากฏ (macOS ใช้แถบ overlay จึงไม่กิน)

### สิ่งที่ตรวจตาม WATCH OUT

1. **เปลี่ยนหน้า:** ก่อนหน้านี้แอปไม่มีการรีเซ็ตเลื่อนเลย (ไม่มี `ScrollRestoration` / `scrollTo` ใน `apps/web/src`) ตอนนี้ `useLayoutEffect` ตาม `pathname` ตั้ง `main.scrollTop = 0` (เปลี่ยน query หรือ hash อย่างเดียวไม่รีเซ็ต) รวมสลับ Club จากเมนูซ้าย (E2E ครอบคลุม) · phone: ไม่เปลี่ยน (ไม่มี reset ของ window เหมือนเดิม)
2. **อะไรที่พึ่ง window scroll / sticky:** grep แล้ว `window.scroll`, `scrollIntoView` (ไม่มี), `IntersectionObserver`, `sticky`, `100dvh`, `.focus()`
   - แชท: auto-scroll เป็น `scrollTop` ของรายการแชทเอง และ IO ใช้ `root: list` ไม่กระทบ
   - Activity feed / `useInView` (reveal): IO root = viewport (null) ซึ่งคิดการถูกตัดโดย `overflow` ของ `<main>` ให้เอง ใช้ได้
   - `reaction-bar`: ฟัง `scroll` แบบ capture (`true`) จึงได้ยินการเลื่อนของ `<main>` ด้วย, ตำแหน่ง popup เป็น `fixed` ตามหน้าต่าง
   - **`pages/club-page.tsx` แถบ Chat `min-[1200px]:sticky top-3.5 h-[min(100%,calc(100dvh-28px))]`** (ไม่ได้แก้ตามสั่ง เป็นงาน 065): ตอนนี้ sticky เทียบกับ `<main>` ซึ่งเตี้ยกว่าหน้าต่าง 72+28px ภาพตรวจ: แถบ Chat ใช้ได้ แต่ขอบล่างของแถบถูก `<main>` ตัดไปเล็กน้อยเมื่อเลื่อน → ให้ 065 ปรับสูตรความสูงเป็นเทียบกับ `<main>` (เช่น `h-full` หรือ `max-h-full`) เมื่อ Merge ต่อกัน
   - Dialog / Toast / FAB เป็น `fixed` หรืออยู่นอก `<main>` ใช้ได้ตามเดิม (ไม่มี transform ในเปลือก)
3. **`fixed` ใน main:** ไม่เพิ่ม transform / filter / will-change ที่ไหนในเปลือก (unit test ตรวจ class)
4. **แป้นพิมพ์ (Chromium):** Tab ไปองค์ประกอบที่อยู่นอกจอเลื่อน `<main>` ให้เอง (E2E ผ่าน) · PageDown หลังคลิกที่ว่างในเนื้อหาเลื่อนเอง · แต่ **ตอนยังไม่ได้โฟกัสอะไรเลย (เพิ่งเปิดหน้า) และหลังคลิกลิงก์ Club ในเมนูซ้าย PageDown/Space/Home/End ไม่เลื่อนอะไรเลย** (วัดแล้ว: เบราว์เซอร์ส่งให้ window ซึ่งถูกซ่อน) จึงเพิ่ม `useKeyboardScroll` ที่ส่งแป้นเหล่านี้ให้ `<main>` เฉพาะกรณีนั้น ไม่ใช้ `tabIndex=-1` + focus ตอน mount
5. **Task 065:** ไม่แตะ `club-page.tsx` และ `features/chat`
6. **sticky ของ 067:** เอา `md:sticky md:top-[50px] md:h-[calc(100dvh-100px)]` ออกจากเมนูและเลิกใช้ความสูงคงที่ของเมนู · unit test และ E2E ของ 067 ย้ายมาอยู่ใน `app-shell.spec.ts` ครบทุกข้อเดิม

### ของที่พบระหว่างทำ

- **`sr-only` ทำให้หน้าต่างเลื่อนได้เอง:** ข้อความ `sr-only` (`position: absolute`) ที่ไม่มีบรรพบุรุษแบบ positioned อ้างอิงกับ initial containing block `overflow-hidden` ของกรอบนอกจึงตัดไม่ได้ ทำให้ `document.scrollHeight` เกินหน้าต่าง 180px และเลื่อนทั้งหน้าได้ (กรอบเลื่อนหนี) แก้ด้วย `md:relative` บน `<main>` (E2E วัดแล้ว)
- **E2E 067 ใช้ขนาดหน้าต่างผิดมาตลอด:** `test.use({ viewport })` ไม่มีผลกับหน้าที่เปิดจาก context ที่สร้างใน `beforeAll` (ได้ 1280x720 เสมอ) ทำให้ที่ 1024 และ 1280x500 ไม่เคยถูกทดสอบจริง สเปกใหม่ตั้งขนาดด้วย `page.setViewportSize` และผ่านที่ทั้งสามขนาดจริง
- ภาพตรวจ: `docs/product/app-shell-069/` (desktop เลื่อนแล้ว, tablet พร้อมเมนูบัญชีเปิด, หน้าต่างเตี้ย, phone)
- Mockup ไม่แก้: ไม่มีธรรมเนียมหมายเหตุพฤติกรรมการเลื่อนในไฟล์ `.dc.html`
- hover-lift อื่นใกล้ popover: grep `hover-lift` พบเฉพาะการ์ด Club ที่ Home (Landing เป็นหน้าสาธารณะ ข้าม) ชั้น z-20 ของเมนูครอบคลุมทั้งหมด

### รอคุณยืนยัน

- แถบเลื่อนบางสีเส้น (`--color-line`) อยู่ที่ขอบขวาของพื้นที่เนื้อหา (14px จากขอบกรอบ) ถ้าอยากให้ซ่อนแถบหรือชิดขอบกรอบมากกว่านี้ บอกได้
- เนื้อหาถูกตัดตรงขอบบนของพื้นที่เนื้อหา (ใต้ขอบกรอบ 14px) ตอนเลื่อน ถ้าอยากให้จางหายแทนการตัดตรง ๆ ทำเพิ่มได้
- แถบ Chat ในหน้า Club (≥1200px) ต้องให้ Task 065 ปรับความสูง/ sticky ให้เข้ากับ `<main>` ที่เลื่อนเอง (ดูข้างบน)
