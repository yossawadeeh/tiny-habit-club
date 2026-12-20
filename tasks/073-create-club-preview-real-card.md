---
id: 073
title: ตัวอย่างการ์ดในหน้าสร้าง Club ใช้การ์ด Club จริงของหน้า Home
feature: ui-polish
kind: chore
covers: []
touches: ["US-3.1"]
status: review
week: 6
estimate: 0.5d
risk: low
depends_on: [072]
branch: feat/create-club-preview-real-card
prd: [US-3.1, US-3.3]
---

## เป้าหมาย

กล่อง "👀 ตัวอย่างการ์ด" ในหน้าสร้าง Club เป็นกล่องเหลือง 3 บรรทัดที่วาดแยก ไม่เหมือนการ์ดจริงในหน้า Home ผู้ใช้สั่งให้แสดง**การ์ดจริง** (`ClubCard`) ด้วยข้อมูลตัวอย่างจากฟอร์ม ([C #73]) การ์ดสองที่จะได้ไม่เพี้ยนจากกันอีก

## Scope

- [x] Docs ก่อนโค้ด: [C #73] ใน `decision-history.md`, US-3.1 AC7 ใน PRD, Mockup `create-club.dc.html` (การ์ดแบบ Home)
- [x] `ClubCard` เพิ่ม prop `preview` (ไม่ส่ง = เหมือนเดิมทุกอย่าง): ชื่อ Club และปุ่ม "ดู Club" เป็นข้อความนิ่ง ไม่ใช่ลิงก์
- [x] `utils/preview-club.ts`: สร้างข้อมูล `Club` ตัวอย่างจากฟอร์ม (Owner, 1/30 คน, 0/เป้า, badge `not_started`, Streak 0)
- [x] `create-club-form.tsx`: ใช้ `ClubCard preview` ห่อด้วย `inert` ใส่ปุ่ม "✓ Check-in วันนี้" แบบนิ่งเหมือนที่ Home แสดง
- [x] Unit test และ E2E

## Acceptance Criteria

- [x] US-3.1 AC7: ตัวอย่างการ์ดคือการ์ดเดียวกับ Home พร้อมความคืบหน้าตัวอย่าง และเปลี่ยนตามชื่อ Emoji ประเภท/จำนวนครั้งทันที
- [x] ไม่กรอกชื่อ แสดง "ชื่อ Club"
- [x] กดไม่ได้: ไม่มีลิงก์/ปุ่มในตัวอย่าง และโฟกัสด้วย Tab ไม่ได้
- [x] ไม่มี Animation ตอนเข้า / hover-lift เหมือน Home
- [x] หน้า Home ไม่เปลี่ยน (test เดิมผ่านทั้งหมด)
- [x] Desktop 1280px และมือถือ 390px: ฟอร์มซ้าย ตัวอย่างขวา ซ้อนกันบนมือถือ ไม่เพี้ยน

## Test ที่ต้องมี

- [x] Unit: การ์ดตัวอย่างรายวัน / รายสัปดาห์ / รายเดือน (ข้อความ, หน่วย Streak), อัปเดตตามที่พิมพ์, "ชื่อ Club", ไม่มีลิงก์/ปุ่ม, `inert`
- [x] E2E: ตัวอย่างการ์ดแสดงชื่อและเป้าที่พิมพ์

## นอก Scope

- ปุ่ม Check-in จริง, Animation ของการ์ด, `apps/api`

## Notes

- ผู้ใช้สั่ง 20 ธ.ค. 2569 ("ตัวอย่างการ์ดนี่มันรีเลทกับการ์ดจริงไม่ได้")
- **การ์ดตัวอย่าง = `ClubCard preview` + ห่อด้วย `<div inert>`:** `preview` ทำให้ชื่อและ "ดู Club" เป็นข้อความนิ่ง (ไม่ใช่ลิงก์) ส่วน `inert` กันคลิก/โฟกัส/อ่านด้วย Screen Reader (aside ยังมี `aria-label="ตัวอย่างการ์ด"` และหัวข้อ "👀 ตัวอย่างการ์ด")
- **ปุ่ม "✓ Check-in วันนี้":** Home แสดงปุ่มนี้เสมอบนการ์ดเหลือง จึงใส่เป็น `<span>` หน้าตาเหมือนปุ่ม (ผ่าน `buttonVariants`) ไม่ใช่ปุ่มจริง (`features/clubs` ห้าม import `features/checkins`)
- ไม่ส่ง `enterDelayMs` จึงไม่มี Animation ตอนเข้าและไม่มี `hover-lift`
- Test เดิม "updates the preview card while typing" ใน `clubs.test.tsx` ยังผ่านโดยไม่ต้องแก้
- ภาพตรวจจริง `docs/product/preview-073/w1280.png` และ `w390.png`
