---
id: 024
title: ออกจาก Club (ยืนยันก่อน) และเสียสิทธิ์เข้าถึงทันที
feature: membership
kind: story
covers: [US-5.4]
touches:
  ["US-5.1 ขาด AC3 ส่วน Real-time: แท็บอื่นของคนที่ออกต้องเห็น Dialog (รอ F9/F10)"]
status: done
week: 3
estimate: 0.5d
risk: medium
depends_on: [013]
branch: feat/membership-leave
prd: [US-5.1, US-5.4, BR-M4, BR-M6, E13, E20, PRD-6.2, PRD-10]
---

## เป้าหมาย

Member ออกจาก Club ได้เองหลังกดยืนยัน แล้วเข้าถึงข้อมูลใด ๆ ของ Club นั้นไม่ได้อีก ส่วนข้อมูลที่เคยสร้างยังอยู่ และกลับเข้ามาใหม่ด้วยลิงก์ได้โดย Streak เริ่มใหม่

## Scope

- [x] API `POST /api/clubs/:clubId/leave` พร้อม `.Doc(...)`: ตั้ง `left_at` ของแถวสมาชิก active (ไม่ลบข้อมูล — BR-M6) · Owner ได้ error ภาษาไทยจาก `AppError` (BR-M4, US-5.1 AC2) · คนนอก 404
- [x] หลังออก ทุก API ของ Club นั้นตอบ 404 รวมประวัติและ route รูป Check-in ที่ตรวจสิทธิ์ทุก request ของ 013 (US-5.1 AC3, E20)
- [ ] ~~คนที่ออกแล้วไม่ถูกนับในการ์ดวันนี้ เป้าของรอบนี้ และ "Streak ยาวที่สุดใน Club" (AC5) ตรวจ query ของ 015/016 ว่ากรอง `left_at IS NULL` แล้ว~~ **ย้ายไป 015/016 (สาย Progress)** — query และ test เขียนพร้อมกันที่นั่น
- [x] UI: เมนู "⋯" ในหัวหน้า Club ของสมาชิกที่ไม่ใช่ Owner มี "🚪 ออกจาก Club" (PRD 6.2, `club-member.dc.html`) → Dialog ยืนยัน → กลับหน้า Home พร้อม Toast และ Club หายจากเมนูซ้ายและหน้า Home
- [x] UI: Owner ไม่เห็นเมนูนี้ และหน้าตั้งค่าแสดง "ออกจาก Club ไม่ได้ ถ้าไม่อยากอยู่ต่อ ให้ลบ Club แทน" (`club-settings.dc.html`)

## Acceptance Criteria

- [x] US-5.1 AC1, AC2, AC3 (ส่วน API; Real-time ใน 020, Chat ใน F10), AC5 (เฉพาะจำนวนสมาชิก 👥 X/30 ส่วนการ์ดวันนี้/เป้า/Streak ย้ายไป 015/016) · BR-M4 · BR-M6
- [x] US-5.4 AC1–AC2 / E13: กลับเข้าด้วย Invite Link ได้, ประวัติเดิมอยู่ครบ, Streak เริ่มใหม่ และรอบแรกใช้เป้าตามสัดส่วน (ผ่าน engine ของ 011)
- [x] E20: คนที่ออกแล้วเปิด URL รูปที่เคยเห็น (route ของ 013) ได้ 404
- [x] หน้าที่เปิดค้างของคนที่ออก (แท็บอื่น) ไม่ได้ข้อมูลใหม่ของ Club: request ถัดไปได้ 404 แล้วแสดงหน้า "ไม่พบ Club นี้" ที่มีอยู่

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [x] Owner ออกไม่ได้ · Member ออกได้ · ออกซ้ำได้ 404 · คนนอก 404
- [x] หลังออก: GET Club / สถานะวันนี้ / ประวัติ / route รูป → 404 (ประวัติยังไม่มี route ใน develop: 016 ใช้ `FindForMember` ตัวเดียวกันจึงได้ 404 เหมือนกัน)
- [ ] AC5: ~~ไม่ถูกนับใน X/Y คน, เป้าของรอบ และ Streak ยาวที่สุดใน Club~~ ย้ายไป 015/016 (สาย Progress) · ที่นี่ทดสอบแค่ `memberCount` ลดลง
- [x] E13: ออกแล้วกลับเข้าใหม่ → Check-in เดิมยังอยู่, Streak = 0, เป้ารอบแรกตามสัดส่วน, Check-in ย้อนหลังวันก่อนกลับเข้าไม่ได้ (US-6.2 AC2)
- [x] Web: Dialog ยืนยัน, เมนูไม่แสดงสำหรับ Owner, หลังออกไป Home และ Club หายจากรายการ

## นอก Scope

- Activity "X ออกจาก Club" และป้าย "ออกจาก Club แล้ว" ใน Feed (022, 021)
- ตัดสิทธิ์แบบ Real-time: ปิด Stream, `access.revoked`, `member.left` (020) · ปิด WebSocket (F10/F11)
- ลบสมาชิกโดย Owner (025) · ลบ Club (026) · โอนความเป็นเจ้าของ (Could Have)

## Notes

- **ทำก่อน SSE ต่อจาก 016 (ผู้ใช้ตัดสิน อา. 13 ธ.ค. 2569)** · Real-time ของ Task นี้ย้ายไป 020 และ Activity ย้ายไป 022
- **พฤติกรรมชั่วคราวจนกว่าจะมี SSE (020):** หน้าที่เปิดค้างของคนที่ออกจะรู้ตอน request ถัดไป (API 404 → หน้า "ไม่พบ Club นี้" ที่มีอยู่) และไม่มีข้อมูลรั่ว เพราะ Server ตรวจสิทธิ์ทุก request
- **ตัดสินแล้ว (ผู้ใช้, อา. 13 ธ.ค. 2569):** URL รูปใน UI ชี้ไปที่ API route ที่ตรวจสมาชิกทุก request แล้ว redirect ไป Presigned URL อายุ ~60 วินาที ทำใน 013 ตั้งแต่แรก Task นี้แค่ทดสอบว่าคนที่ออกแล้วได้ 404
- ข้อความใน Dialog ยืนยัน Mockup ไม่มี ใช้ร่างนี้แล้วให้ผู้ใช้ดูตอนรีวิว: "ออกจาก Club นี้? คุณจะไม่เห็นข้อมูลของ Club อีก ส่วน Check-in ที่เคยทำยังอยู่ให้เพื่อนเห็น กลับเข้ามาได้ด้วย Invite Link"
- ลด risk จาก high เป็น medium เพราะส่วนตัดสิทธิ์ Real-time (Handoff จุดเสี่ยงข้อ 3) ย้ายไป 020 แล้ว

### บันทึกการทำ (feat/membership-leave)

**ตัดสินใจทางเทคนิค**

- แยกเป็นโมดูล `membership` (repository / usecase / handler / router) แทนการเพิ่มใน `club.*` เพื่อให้ 025/026 ต่อได้โดยไม่ชนไฟล์ club ที่สาย Progress แก้อยู่ ไฟล์ร่วมที่แตะมีแค่ `cmd/app/serve.go` (เพิ่ม 4 บรรทัด)
- `MembershipRepository.Leave` เป็น `UPDATE ... WHERE left_at IS NULL AND role = 'member'` คำสั่งเดียว: ออกซ้ำพร้อมกันสำเร็จได้ครั้งเดียว และแถว Owner ไม่ถูกแตะแม้ usecase ถูกข้าม ไม่ลบแถว (BR-M6) กลับเข้าใหม่ได้แถวใหม่ (`joined_at` ใหม่ → Streak/เป้าตามสัดส่วน/ย้อนหลังเริ่มจากวันกลับเข้า)
- Owner ได้ `403 CLUB_OWNER_CANNOT_LEAVE` "เจ้าของ Club ออกจาก Club ไม่ได้ ถ้าไม่อยากอยู่ต่อ ให้ลบ Club แทน" · คนนอก/ออกซ้ำ/Club ไม่มีจริง ได้ `404 CLUB_NOT_FOUND` เหมือนกัน (PRD 10)
- ไม่มี migration ใหม่ (`left_at` มีอยู่แล้วตั้งแต่ 008)
- Web: ปุ่ม "⋯" + Dialog อยู่ใน `features/clubs` (`club-member-menu.tsx`, `leave-club-dialog.tsx`) แสดงจาก `ClubHeader` จึงไม่ต้องแก้ `club-page.tsx` หลังออก: เอา Club ออกจาก cache รายการทันที, ลบ**ทุก** query ที่ key มี club id (รายละเอียด, `["check-ins","day",id]` และ `["progress","club",id]` ของ 015), refetch รายการ, ไป `/home` (replace) พร้อม Toast "ออกจาก Club แล้ว"
- เข้าร่วม (`useJoinClub`) ก็ลบ query ทั้งหมดของ Club นั้นก่อนใส่ข้อมูลใหม่ เพื่อให้การกลับเข้าเร็ว ๆ ไม่เห็นค่าของสมาชิกภาพเก่า (เช่น `canBackdate` ของเมื่อวาน)
- "⋯" เป็น disclosure (ปุ่ม `aria-expanded` + แผงที่มีปุ่มธรรมดา) ไม่ใช่ ARIA menu เพราะมีรายการเดียว: Escape ปิดแล้วคืน focus ที่ "⋯", ปิดเมื่อ focus ออกจากแผงหรือคลิกข้างนอก
- ระหว่างกำลังออก Dialog ปิดไม่ได้ ("ยกเลิก" และ ✕ ถูก disable, Escape/backdrop ไม่มีผล) เพื่อให้ Toast และการไป Home เกิดเสมอ: เพิ่ม prop `busy` (ไม่บังคับ) ใน `src/components/dialog.tsx`
- ถ้ากดออกแล้ว Server ตอบ `CLUB_NOT_FOUND` (ออกไปแล้วจากแท็บอื่น) ถือว่าผลเหมือนออกสำเร็จ: ไป Home เหมือนกัน
- หน้าตั้งค่า (Owner) แสดง "💡 Owner ออกจาก Club ไม่ได้ ถ้าไม่อยากอยู่ต่อ ให้ลบ Club แทน" เป็นแถบแยกท้ายหน้า เพราะส่วน "🗑️ ลบ Club" ยังไม่มี (026) ตอนทำ 026 ให้ย้ายเข้าไปในส่วนนั้นตาม Mockup
- "⋯" มีแค่ "🚪 ออกจาก Club" ตาม Scope/PRD 6.2 ไม่ใส่ "🔗 คัดลอก Invite Link" ของ Mockup เพราะการ์ด Invite Link มีอยู่ในหน้าแล้ว (ใช้ตัวเลือกที่แนะนำตามกติกาคืนวันที่ 14 ธ.ค.)
- **Race ออก/Check-in:** Check-in ที่ `FindForMember` ผ่านก่อนการออกที่เกิดพร้อมกัน อาจบันทึกได้โดย `created_at` > `left_at` ไม่เป็นปัญหา เพราะผลเหมือน Check-in ก่อนออกเพียงครู่เดียว และ Check-in ยังอยู่ตาม BR-M6 อยู่แล้ว
- **ออกแล้วกลับเข้าในวันเดียวกัน:** Check-in ที่ทำไว้ก่อนออกในวันนั้นติดมากับสมาชิกภาพใหม่ (Check-in ไม่ซ้ำต่อคน/Club/วัน — BR-C1) จึงขึ้นว่า "ทำแล้ว" ของวันนี้

**ข้อความ (ใช้ตัวเลือกที่แนะนำตามกติกาคืนวันที่ 14 ธ.ค. รอผู้ใช้ดูตอนเช้า)**

- Dialog: หัว "ออกจาก {emoji} {ชื่อ Club}?" (เช่น "ออกจาก 🏃 วิ่งเช้า 3 กม.?" ตาม `error-and-special-states.dc.html`) · เนื้อความ "คุณจะดูข้อมูลของ Club นี้ไม่ได้อีก ส่วน Check-in ที่เคยทำจะยังอยู่ให้เพื่อนเห็น ถ้ากลับมาใหม่ด้วย Invite Link Streak จะเริ่มนับใหม่" (รวมร่างเดิมใน Task กับ Mockup) · ปุ่ม "ยกเลิก" / "ออกจาก Club"
- Toast หลังออก "ออกจาก Club แล้ว" (PRD ไม่ได้กำหนด)

**ผลตรวจ (worktree, จ. 14 ธ.ค. 2569)**

- `pnpm test:api` ok ทุก package · `pnpm lint:api` exit 0
- `pnpm test:api:integration` ok ทุก package (รวม `TestLeaveClubEndToEnd`, `TestLeaveSetsLeftAtAndRejoinAddsANewRow`)
- `pnpm test:web` 22 files / 136 tests passed (หลังแก้ตามรีวิว) · `pnpm typecheck:web` exit 0 · `pnpm lint:web` exit 0
- Smoke `:8098`: owner → 403 `CLUB_OWNER_CANNOT_LEAVE`, member → 200, ออกซ้ำ → 404, GET Club หลังออก → 404, รายการ Club ว่าง, ไม่ login → 401, `/docs/openapi.json` มี `/api/clubs/{clubId}/leave` (200/403/404)

**วิธีลอง**

1. `pnpm dev:api` + `pnpm dev:web` · ผู้ใช้ A สร้าง Club แล้วคัดลอก Invite Link · ผู้ใช้ B (อีก browser/incognito) เข้าร่วม
2. B เปิด Club → ปุ่ม "⋯" มุมขวาบน → "🚪 ออกจาก Club" → Dialog "ออกจาก {emoji} {ชื่อ}?" → "ยกเลิก" ไม่มีอะไรเกิด → เปิดใหม่แล้วกด "ออกจาก Club" → ไปหน้าแรก, Toast, Club หายจากเมนูซ้ายและหน้าแรก
3. เปิดแท็บที่สองของ B ไว้ที่หน้า Club ก่อนออก แล้วกลับไปที่แท็บนั้น → โหลดใหม่ได้หน้า "ไม่พบ Club นี้"
4. A เห็น 👥 ลดลง 1 · A ไม่เห็น "⋯" และหน้าตั้งค่ามีแถบ "Owner ออกจาก Club ไม่ได้…"
5. B ใช้ลิงก์เดิมเข้าใหม่ → Check-in เดิมยังอยู่ และไม่มีแถบย้อนหลังเมื่อวาน (วันก่อนกลับเข้า)
