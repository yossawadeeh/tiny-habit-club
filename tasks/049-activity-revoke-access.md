---
id: 049
title: ตัดสิทธิ์ทันทีเมื่อออก/ถูกลบ/Club ถูกลบ (MembershipRevoked, ClubDeleted) และ E2E ของ E6
feature: live-activity
kind: story
covers: []
touches:
  [
    "US-5.1 AC3 ส่วน SSE ครบ (ปิด WebSocket ของ Chat อยู่ 039) · AC6 Activity X ออกจาก Club อยู่ 022",
    "US-5.2 AC2 ส่วน Real-time: คนที่ถูกลบถูกตัด Stream ทันที (ส่วน WebSocket อยู่ 039)",
    "US-5.3 AC3 ส่วน Real-time: club.deleted แล้วปิดทุก Stream (ส่วน WebSocket อยู่ 039)",
  ]
status: review
week: 5
estimate: 0.5d
risk: high # high = รอผู้ใช้โอเคแผนก่อนลงมือ
depends_on: [020]
branch: feat/activity-revoke-access
prd: [US-5.1, US-5.2, US-5.3, RT-S5, E5, E6, E17, PRD-10]
---

## เป้าหมาย

คนที่ออก ถูกลบ หรือ Club ที่ถูกลบ ถูกตัดออกจาก Stream ทันที (ภายใน 2 วินาที) และเห็นข้อความที่ถูกต้อง แยกจาก 020 เพื่อให้ 020 ไม่เกิน 1 วัน

## Scope

- [x] `shared/events.MembershipRevoked{clubID, userID, reason: left|removed}` และ `ClubDeleted{clubID}` publish หลัง commit จาก usecase ของ 024 (ออก), 025 (ลบสมาชิก), 026 (ลบ Club) ออกแบบให้ WebSocket (039) subscribe ต่อได้
- [x] ทุก Stream ของผู้ใช้นั้นใน Club นั้นได้ `access.revoked` แล้วปิด · สมาชิกที่เหลือได้ `member.left` / `member.removed` ผ่าน `club_stream_events` (refetch การ์ดวันนี้และเป้าของรอบ)
- [x] Club ถูกลบ: ส่ง `club.deleted` ตรงผ่าน Hub (ไม่ผ่าน log) แล้วปิดทั้งหมด
- [x] Web: `access.revoked` → Dialog "คุณไม่ได้เป็นสมาชิกของ Club นี้แล้ว" แล้วกลับ Home · `club.deleted` → "Club นี้ถูกลบแล้ว" แล้วกลับ Home และ Club หายจากเมนูซ้ายและหน้า Home (E6)
- [x] E2E (Playwright, ใช้ config จาก 020): B เปิดหน้า Club → Owner ลบ Club → B เห็นข้อความและไป Home ภายใน 2 วินาที (E6)

## Acceptance Criteria

- [x] US-5.1 AC3, US-5.2 AC2 (Real-time ส่วน SSE) · US-5.3 AC3 · E6 · E5 (เฉพาะข้อความ "คุณไม่ได้เป็นสมาชิกของ Club นี้แล้ว" ส่วน Chat ส่งไม่สำเร็จ/ปิด WebSocket อยู่ 039)
- [x] Stream ปิดภายใน 2 วินาที และต่อใหม่ได้ 404

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [x] Integration: เปิด Stream 2 แท็บ → ออก → ทั้งสองได้ `access.revoked` แล้วปิด · สมาชิกอื่นได้ `member.left` · ถูกลบ → แบบเดียวกันและได้ `member.removed`
- [x] Integration: สมาชิก 2 คนเปิด Stream → ลบ Club → ได้ `club.deleted` แล้วปิด · ต่อใหม่ได้ 404
- [x] Web: Dialog และการพากลับ Home
- [x] E2E ของ E6

## นอก Scope

- Stream, Resume, เหตุการณ์ Check-in (020) · WebSocket (039)

## Notes

- แยกจาก 020 ตามแผนที่ผู้ใช้อนุมัติ (พ. 18 ธ.ค. 2569)

### ผลการทำ (พ. 18 ธ.ค. 2569, Branch `feat/activity-revoke-access`)

- **Bus ใหม่ `shared/events.ClubAccess`** (`club_access.go`): `MembershipRevoked{ClubID, UserID, Reason: left|removed}` และ `ClubDeleted{ClubID}` · `OnMembershipRevoked` / `OnClubDeleted` รับผู้ฟังได้หลายตัว (Hub ของ SSE ตอนนี้ และ Hub ของ WebSocket ใน 039) · publish หลัง commit เสมอ · ID เป็น ID ภายใน
- **Hub:** `NewClubStreamHub(revocations, access)` · `Subscribe(clubID, userID, sessionID)` (เพิ่ม userID) · ได้ `MembershipRevoked` → ปิดทุก Stream ของผู้ใช้นั้นใน Club นั้น (ทุกแท็บ ทุกอุปกรณ์), `ClubDeleted` → ปิดทุก Stream ของ Club · `ClubSubscription.Cause()` บอกว่าปิดเพราะอะไร (nil = Logout/ปิด Server/Close ธรรมดา)
- **Stream (`club_stream.implem.go`):** ตอนปิดเพราะเสียสิทธิ์ ส่งเหตุการณ์สุดท้ายก่อนจบ: `access.revoked` data `{"reason":"left"|"removed"}` หรือ `club.deleted` data `{}` (id = ตำแหน่งล่าสุด ไม่เลื่อน และไม่ลง log) · ตรวจการปิดก่อนเหตุการณ์ที่ค้างใน buffer · **ตอนเปิด Stream ตรวจสมาชิกซ้ำหลัง subscribe** ปิดช่องที่ออก/ถูกลบระหว่างตรวจครั้งแรกกับ subscribe (ไม่ต้องรอ Heartbeat 25 วิ)
- **Membership usecase:** `Leave` / `Remove` ผ่าน `ClubEventLog.Record` (ล็อกแถว `clubs` ก่อน → แก้ `club_members` → `Append` `member.left` / `member.removed` data `{memberId}` ใน transaction เดียว) · `StreamChange.AfterCommit` ใหม่: publish `MembershipRevoked` หลัง commit **ก่อน** publish เหตุการณ์ของ log ทำให้ Stream ของคนที่ออกปิดก่อนจึงไม่ได้ `member.left` ของตัวเอง · `DeleteClub` publish `ClubDeleted` หลัง commit (ไม่ผ่าน log เพราะ log ถูกลบไปกับ Club)
- **Web:** `service/club-stream.ts` ได้ `access.revoked` / `club.deleted` → `onEnd("revoked" | "club-deleted")` หยุดอ่านและไม่ต่อใหม่ · `features/clubs/components/club-gone-dialog.tsx` (🚪 / 🗑️, คำอธิบาย "ระบบจะพาคุณกลับหน้าแรก", ปุ่ม "ตกลง" ตาม Mockup `membership-states` / `error-and-special-states`) · `pages/club-page.tsx` แสดง Dialog แทนเนื้อหาหน้า, เอา Club ออกจากรายการ (เมนูซ้ายและ Home) ทันที, ตกลง/✕/Esc → ล้าง cache ของ Club แล้วไป `/home` · `member.left` / `member.removed` ของคนอื่น → refetch progress และ club (การ์ดวันนี้ เป้าของรอบ จำนวนสมาชิก)
- **E2E:** `e2e/club-deleted.spec.ts` (E6)

### ตัดสินใจทางเทคนิค (จดไว้ตาม workflow)

- **ลำดับล็อก:** `Leave` / `Remove` ล็อกแถว `clubs` (`FOR NO KEY UPDATE`) ก่อนแตะ `club_members` เหมือน writer อื่นของ 020 · `DeleteClub` ล็อก `FOR UPDATE` ก่อนอยู่แล้ว · เพิ่ม "ออกจาก Club" เข้า Integration race test ของ 020 (ยกเลิก + Check-in + ออก + ลบ Club พร้อมกัน 8 รอบ ไม่มี 500 ไม่ค้าง)
- **ออกจาก Club ในแท็บนี้เอง:** Server ส่ง `access.revoked` มาถึงก่อน response ของ `POST /leave` หน้า Club จึงข้าม Dialog ถ้ามี mutation ออกจาก Club ของ Club นี้ค้างอยู่ (`clubKeys.leave(id)` เป็น `mutationKey` ของ `useLeaveClub`) ให้ Toast "ออกจาก Club แล้ว" และการไป Home ของ 024 ทำงานตามเดิม (มี test)
- `member.*` ที่ `memberId` เป็นตัวเองถูกข้ามฝั่ง Web (กันไว้อีกชั้น ถ้าอ่านจาก log ตอน catch-up)
- Stream ยังตรวจสมาชิกทุก Heartbeat (ของ 020) เป็นตัวกันสุดท้าย ถ้าหลุดอยู่ตอนเสียสิทธิ์ ต่อใหม่จะได้ 404 แล้วหน้าแสดง "ไม่พบ Club นี้" (แยกไม่ได้ว่าถูกลบหรือออก)
- `Cause()` เป็น `any` (type switch `MembershipRevoked` / `ClubDeleted`) ให้เพิ่มสาเหตุใหม่ได้โดยไม่แก้ API ของ Hub
- เอกสาร API: `.Doc` ของ `/stream`, `/leave`, `DELETE /members/:userId`, `DELETE /clubs/:id` และ `ClubStreamEventData` (เพิ่ม `reason`) อัปเดตแล้ว
- ไม่ได้แก้ `internal/engine` / `internal/repo` · `banana list` ไม่มี template ที่เกี่ยว (event bus ในโปรเซส)

### เบี่ยงจากแผน

- ไม่มี — นอกจากเพิ่มการตรวจสมาชิกซ้ำหลัง subscribe ตอนเปิด Stream และ `StreamChange.AfterCommit`

### frontend-review (self)

- ไม่พบ 🔴 · ครบทุกข้อใน Scope · Edge case: แท็บที่กดออกเอง (มี test), หน้าเดิมใช้ซ้ำข้าม Club (`gone` ผูกกับ clubId), ✕/Esc ก็ไป Home (มี test), Security ตรวจฝั่ง Server
- 🟢 follow-up: ถ้าออฟไลน์อยู่ตอนเสียสิทธิ์ จะเห็น "ไม่พบ Club นี้" แทน Dialog (ดูข้อ 3 ด้านล่าง)

### รอคุณยืนยัน

1. **Dialog อยู่บนหน้า Club จนกว่าจะกด "ตกลง"** (หรือ ✕/Esc) แล้วจึงไป Home ไม่มีตัวจับเวลาพาไปเอง ตาม Mockup ที่มีปุ่ม "ตกลง" และคำว่า "ระบบจะพาคุณกลับหน้าแรก" · ระหว่างนั้นซ่อนเนื้อหาหน้า Club ไว้ (กดอะไรต่อไม่ได้) และ Club หายจากเมนูซ้ายทันที — E2E จึงวัด "เห็นข้อความภายใน 2 วินาที" แล้วกด ตกลง → Home
2. **ใช้ข้อความเดียวกันทั้งออกเองในแท็บอื่นและถูกลบ** ("คุณไม่ได้เป็นสมาชิกของ Club นี้แล้ว" ตาม [C #36]) ไอคอน 🚪 · Club ถูกลบ ไอคอน 🗑️
3. **ออฟไลน์อยู่ตอนถูกตัดสิทธิ์หรือ Club ถูกลบ** แล้วต่อกลับมา: เห็นหน้า "ไม่พบ Club นี้" เดิม (ไม่มี Dialog) เพราะ 404 แยกไม่ได้ว่าเกิดอะไร

### แก้ตามรีวิว (พ. 18 ธ.ค. 2569)

- **NIT 1:** Stream ตรวจว่าถูกปิดแล้วหรือยังก่อนเขียนทุกเหตุการณ์ (`emit`: reset, replay, ready, deliver, catch-up) ถ้าปิดเพราะเสียสิทธิ์ ส่งแค่ `access.revoked` / `club.deleted` คนที่ถูกตัดสิทธิ์จึงไม่ได้เหตุการณ์ที่ค้างอยู่หรือ `member.left` ของตัวเอง · test: `TestRevokedStreamSendsNoQueuedEventsOnlyAccessRevoked` (replay และ reset), `TestRevokedStreamWritesNothingAfterAccessRevoked`
- **NIT 2:** E2E จับเวลาก่อนเรียก DELETE (2 วินาทีรวม round trip)
- **NIT 3:** `ACCESS_LOST` เป็น `Map` ชื่อเหตุการณ์อย่าง `constructor` / `toString` / `__proto__` จึงไม่ปิด Stream (มี test)
- **NIT 5:** `touches:` เพิ่ม US-5.2 AC2 และ US-5.3 AC3 ส่วน Real-time · แก้หมายเหตุใน `touches:` ของ 024 ที่ล้าสมัย
- **S1 (นอก Scope):** สร้าง Task [052](052-checkin-recheck-membership-in-lock.md) แล้ว และเพิ่มใน `depends_on` ของ 050
- **ข้าม NIT 4 (Performance):** ตามที่ผู้ประสานงานสั่ง ไม่กระทบความถูกต้อง เก็บไว้ดูตอนทำงาน perf
- **ข้าม NIT 6 (Dialog กลางที่มีอยู่เดิม):** ตามที่ผู้ประสานงานสั่ง เป็นของเดิมที่ใช้ร่วมกันหลายจุด ไม่ใช่ส่วนที่ 049 แก้ จึงไม่แตะใน Task นี้

### ผลตรวจ (รันจริง พ. 18 ธ.ค. 2569 ใน worktree, DB `thc_lane_049`)

- (รันซ้ำหลังแก้ตามรีวิว) `pnpm test:api` ผ่านทุก package · `pnpm test:api:integration` ผ่านทุก package (handler 9.3s) · `pnpm lint:api` exit 0 · `go vet -tags integration ./...` ผ่าน · `go test -race` ของ `shared/events` และ `internal/usecase` ผ่าน
- `pnpm test:web` 34 files / 261 tests ผ่าน · `pnpm typecheck:web` exit 0 (รวม `e2e/`) · `pnpm lint:web` exit 0
- `pnpm test:e2e:web` (พอร์ต `E2E_API_PORT=18049 E2E_WEB_PORT=15049` เพื่อไม่ชน lane อื่น) 2 passed: E6 ใหม่ และ live check-in ของ 020
