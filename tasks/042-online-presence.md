---
id: 042
title: Online Presence และ Last seen ในหน้า Club (หลายแท็บนับ 1 คน)
feature: online-presence
kind: story
covers: [US-11.1]
touches: []
status: done
week: 4
estimate: 1d
risk: high # high = รอผู้ใช้โอเคแผนก่อนลงมือ
depends_on: [039]
branch: feat/online-presence
prd: [US-11.1, RT-W7, RT-W8, RT-W9, RT-W13, E17]
---

## เป้าหมาย

ในหน้า Club เห็นว่าใครออนไลน์ (จุดเขียว + "ออนไลน์ X คน") และคนที่ออฟไลน์แสดง "ออนไลน์ล่าสุด …"

## Scope

- [x] Presence นับตามผู้ใช้ ไม่ใช่ Connection (RT-W8): ออนไลน์เมื่อมี Connection ของ Club อย่างน้อย 1 (AC1, AC4, E17)
- [x] ออฟไลน์เมื่อ Connection สุดท้ายปิด หรือ Heartbeat ขาดเกิน 30 วินาที (AC3, RT-W7) · ตัดสิทธิ์แล้วหายจากรายชื่อ (RT-W9)
- [x] DB / Migration: เก็บ `last_seen_at` ต่อ (club, user) เมื่อ Connection สุดท้ายปิด แล้วส่งพร้อมสถานะออฟไลน์ (RT-W13)
- [x] WS: snapshot ตอนเชื่อมต่อ + `presence.online` / `presence.offline {lastSeenAt}`
- [x] UI ตาม Mockup: จุดเขียวที่รูปสมาชิก, "ออนไลน์ X คน", Last seen แบบสัมพัทธ์ เกิน 7 วันเป็นวันที่ตาม 7.3 (AC5)

## Acceptance Criteria

- [x] US-11.1 AC1–AC6 · E17 · RT-W8, RT-W13 (AC6: ไม่มีตัวเลือกซ่อน ตามที่ PRD กำหนด)

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [x] Integration: 2 แท็บ ปิด 1 → ยังออนไลน์ · ปิดแท็บสุดท้าย → ออฟไลน์ + `last_seen_at`
- [x] Heartbeat ขาด → ออฟไลน์ภายใน 30 วินาที (clock ปลอม)
- [x] Web: ข้อความ Last seen (นาที/ชั่วโมง/วัน/เกิน 7 วัน) ใช้เวลา Asia/Bangkok
- [x] E2E: A เปิด 2 แท็บ ปิด 1 → B ยังเห็นจุดเขียว

## นอก Scope

- ซ่อนสถานะออนไลน์ (AC6) · Presence ในหน้า Home

## Notes

- Mockup Last seen ต้องเช็กข้อความ ถ้ารูปแบบเวลาสัมพัทธ์ไม่มีใน 7.3 ให้เลือกแบบที่แนะนำแล้วจดไว้ในลิสต์รอยืนยัน
- **แผนอนุมัติแล้ว (ผู้ใช้, พ. 18 ธ.ค. 2569):** นับ Connection ต่อ (club, user) ใน Hub · คอลัมน์ `last_seen_at` ในตารางสมาชิก Club (ไม่สร้างตารางใหม่) · snapshot ตอนต่อ + `presence.online/offline` · ข้อความ Last seen ที่เสนอ (รอยืนยัน): "เมื่อสักครู่" (<1 นาที), "N นาทีที่แล้ว", "N ชั่วโมงที่แล้ว", "N วันที่แล้ว", เกิน 7 วันเป็นวันที่ตาม 7.3

### ผลการทำ (พ. 18 ธ.ค. 2569, Branch `feat/online-presence`)

- **API:**
  - `shared/events/club_presence.go`: `ClubSocketHub` นับ Connection ต่อ (club, user) ใต้ lock เดียวกับ Subscribe/ปิด · ทุกการเปลี่ยนมี `Version` ต่อ Club ส่งเข้าคิว 64 ช่องต่อ Connection (เต็ม → `PresenceGap` → snapshot ใหม่) · ช่วงผ่อน `PresenceGrace` 10 วิ ก่อนประกาศออฟไลน์ (ต่อกลับทันไม่มีอะไรเปลี่ยน) · ไม่ตอบ ping → ออฟไลน์ทันที (`CloseDead`) · ไม่ใช่สมาชิกแล้ว → หายทันที ไม่มี Last seen (`CloseGone`, `MembershipRevoked`, `ClubDeleted`) · `CloseAll` บันทึก Last seen ของคนที่ยังออนไลน์โดยไม่แจ้งใคร
  - `Subscribe` รับ `memberID` (public id) เพิ่ม · `NewClubSocketHub` รับ `utils.Clock`
  - Migration `20261218080000_add_club_members_last_seen_at` + `PresenceRepository` (`ActiveMembers`, `SetLastSeen` เฉพาะแถว active และไม่ถอยหลัง)
  - Socket: `presence.sync` → `presence.snapshot` แล้ว `presence.online` / `presence.offline {lastSeenAt}` (null = ไม่ใช่สมาชิกแล้ว) · Subscribe ก่อน snapshot และข้าม `Version` ≤ snapshot · อ่าน DB ไม่ได้ปิด 1011 · บันทึก Last seen ด้วย goroutine (ไม่มี DB call ใต้ lock ของ Hub) และ `Shutdown` รอจนเสร็จ
  - ADR 0005 ส่วนเพิ่ม "Presence บน WebSocket"
- **Web:**
  - `src/hooks/use-club-presence.ts`: `useClubPresenceSync` (หน้า Club ส่ง `presence.sync` ทุก Connection ใหม่, คงสถานะเดิมระหว่างต่อใหม่) · `useClubPresence` · `onlineCount`
  - `components/avatar.tsx`: `online` → จุดเขียว + ชื่อสำหรับ Screen reader "ชื่อ (ออนไลน์)"
  - การ์ด "วันนี้ของ Club": จุดเขียวทั้งกลุ่ม "ทำแล้ว" / "ยังไม่ทำ" และ "🟢 ออนไลน์ X คน" (นับเฉพาะสมาชิกในรายชื่อ) · กล่องเป้า: จุดเขียว + "🟢 ออนไลน์" หรือ "ออนไลน์ล่าสุด …" ข้างชื่อ (ขึ้นบรรทัดใหม่เมื่อจอแคบ)
  - `lib/thai-date.ts` `formatLastSeenThai`
- **Test:** hub (2 แท็บ, ช่วงผ่อน, ไม่ตอบ ping, ตัดสิทธิ์, Version, overflow, Shutdown, Club ถูกลบ) · usecase (snapshot จาก DB, 2 แท็บ + Last seen, ไม่ตอบ ping ออฟไลน์ใน 30 วิด้วย clock/timer ปลอม, 4401 แล้วต่อใหม่ในช่วงผ่อน, ถูกลบ, gap, DB ล่ม, Shutdown) · repository integration · handler integration WebSocket จริง (2 แท็บ ปิด 1 ยังออนไลน์ ปิดแท็บสุดท้าย → ออฟไลน์ + `last_seen_at` ใน DB · ถูกลบ → ไม่มี Last seen) · Web (ข้อความ Last seen รวมเกิน 7 วันตามเวลา Bangkok, hook, การ์ด/กล่องเป้า, Avatar) · E2E `e2e/presence.spec.ts`

### การตัดสินใจทางเทคนิค

- **ช่วงผ่อน 10 วิ** ตามคำเตือนของ 039 (4401 ทุก ~15 นาที) · ปิดแท็บสุดท้ายจึงออฟไลน์ใน 10 วิ ส่วน Connection ที่ตายเงียบออฟไลน์ทันทีที่ Heartbeat ตัด (≤ 30 วิ) ไม่บวกช่วงผ่อนซ้ำ จึงยังอยู่ใน AC3
- **Last seen ของ Connection ที่ตายเงียบ** = เวลาที่ Heartbeat ตัด (ไม่ใช่ pong ล่าสุด) ช้ากว่าจริงไม่เกิน 30 วิ
- **Snapshot แบบขอ (`presence.sync`)** แทนส่งเองตอนเปิด: เหมือน `chat.resume` ไม่มีข้อความแทรกก่อน Client พร้อม และ Test ของ 039/040 ไม่ต้องแก้
- **Shutdown บันทึก Last seen = เวลาปิด Server โดยตั้งใจ** (ไม่ broadcast) ถ้าไม่บันทึก คนที่ปิดแท็บระหว่าง Server ล่มจะได้ Last seen เก่าเกินจริง
- **Last seen นับวันแบบ 24 ชั่วโมง** ("1 วันที่แล้ว" = ผ่านไป ≥ 24 ชม.) ไม่ใช่ตามวันในปฏิทิน · ใช้นาฬิกาเครื่องแค่คำนวณเวลาที่ผ่านไป วันที่ใช้ Asia/Bangkok
- Web คงสถานะเดิมระหว่าง Socket ต่อใหม่ (ไม่ล้างจุด) แล้วแทนด้วย snapshot ใหม่
- `banana list`: ไม่มี template ที่เกี่ยวข้อง · ไม่ได้แก้ `internal/engine` / `internal/repo`
- Test API ส่วน Hub เขียนพร้อมโค้ด จึงทำ mutation check แทน: ตัดการนับหลายแท็บ, ตัดช่วงผ่อน, ให้คนถูกตัดสิทธิ์ได้ Last seen, ตัด `CloseDead` → Test ที่เกี่ยวข้อง fail ทุกกรณี · Web: Test ข้อความ Last seen เขียนก่อนและ fail ก่อน implement

### เบี่ยงจากแผนที่อนุมัติ

- เพิ่มช่วงผ่อน 10 วิ และ `presence.sync` (snapshot แบบขอทันทีที่ต่อ) ตามข้อสังเกตของ 039 · นอกนั้นตามแผน

### frontend-review (self, Branch diff `apps/web`)

- **ครบตาม Scope:** จุดเขียว, "ออนไลน์ X คน", Last seen (นาที/ชั่วโมง/วัน/เกิน 7 วัน), หลายแท็บนับ 1, คนออกหายจากรายการ ทุกข้อมี Test · E2E 10 passed
- 🔴 ไม่มี
- 🟡 แก้แล้ว: ข้อความ "ออนไลน์ล่าสุด พ. 18 พ.ย. 2569" ยาวเกินแถวบนจอ 320px → ให้ขึ้นบรรทัดใหม่ใต้ชื่อและตัดด้วย … (`goal-box.tsx`, `presence-label.tsx`)
- 🟢 follow-up:
  1. ระหว่าง Socket หลุดนาน (เช่นพับจอ) จุดเขียวเก่ายังค้างจนต่อใหม่ได้ (เลือกแบบนี้เพื่อไม่ให้กะพริบทุก 4401)
  2. ข้อความ "N นาทีที่แล้ว" อัปเดตทุก 1 นาที (`useNow`) จึงช้าได้ไม่เกิน 1 นาที
  3. หัว Chat "🟢 แฟน, ต้น, มายด์ อยู่ในห้อง" (Mockup) ยังไม่ทำ เพราะ Chat ไม่มีรายชื่อสมาชิก ต้องส่งชื่อมากับ Presence หรือดึงรายชื่อเพิ่ม → ควรเป็น Task แยก
  4. M6 จุดออนไลน์กะพริบเบา ๆ ตอนมีคนเข้ามา (Should) ยังไม่ทำ
- **Edge case:** สิทธิ์ตรวจฝั่ง Server (เฉพาะสมาชิกเปิด Socket ได้, ตรวจซ้ำทุก Heartbeat, คนถูกตัดสิทธิ์หายทันที) · ข้อความผิดรูปถูกข้าม (Test) · ID ที่ไม่อยู่ในรายชื่อไม่ถูกนับ (Test)

### แก้ตามรีวิว (พ. 18 ธ.ค. 2569)

ทุกข้อมี Test ที่ fail เมื่อถอดตัวกันออก (ลองถอดจริงแล้วทุกข้อ)

1. **ข้าม change ที่อยู่ใน snapshot แล้ว** (`c.Version <= s.presenceVersion`): `TestPresenceChangeBeforeTheSnapshotIsNotSentAgain` กั้นการเขียนของ Socket ไว้ให้ change กับ `presence.sync` รอพร้อมกัน แล้ววน 30 รอบ (select สุ่มลำดับ) ต้องได้ snapshot อย่างเดียว
2. **Timer ช่วงผ่อนเก่าที่ยิงช้า** (`p.gen != gen`): `TestPresenceStaleGraceTimerDoesNothing` ปิด → ต่อใหม่ → ปิดอีก แล้วให้ timer เก่าทำงาน ต้องยังออนไลน์จนช่วงผ่อนใหม่จบ
3. **`Shutdown` รอการเขียน Last seen**: `TestShutdownWaitsForLastSeenWrites` (การเขียนถูกกั้นไว้ `Shutdown` ต้องยังไม่คืน)
4. **Heartbeat พบว่าไม่ใช่สมาชิก** → หายทันที `lastSeenAt: null` ไม่มีช่วงผ่อน/Last seen: `TestHeartbeatFindingANonMemberDropsTheirPresence`
5. **`Open` ที่ตรวจซ้ำแล้วไม่ใช่สมาชิก** ไม่ทิ้งร่องรอย: `TestRefusedOpenLeavesNoPresence` (หลังข้อ 6 ตัวกันจริงคือการนับหลัง Upgrade ถ้าย้ายไปนับตอน `Open` Test นี้ fail)
6. **นับ Presence หลัง Upgrade เท่านั้น** (`Subscribe` ไม่นับแล้ว `Run` เรียก `Present()`) การตรวจสมาชิกยังอยู่ก่อน Upgrade เหมือนเดิม · `TestPresenceCountsOnlyUpgradedConnections` (hub) + integration `TestPlainGetProbeShowsNobodyOnline` (GET ธรรมดาได้ 426 ไม่มี `presence.online` และไม่เขียน `last_seen_at`)
7. **ถูกตัดออกแล้วเข้าร่วมใหม่เร็ว:** Subscription จำ `*memberPresence` ที่ตัวเองถูกนับ ถ้าไม่ใช่ตัวปัจจุบันจะไม่ไปลดของใหม่ และ `forget` เพิ่ม `gen` · `TestPresenceOldConnectionOfARejoinedMemberIsIgnored`
8. **เขียนไม่ทันใน 10 วิ (`context.DeadlineExceeded`)** → ออฟไลน์ทันทีแบบ Connection ที่ตายเงียบ (coder/websocket คืน `ctx.Err()` ที่ห่อด้วย `%w`) · `TestWriteTimeoutTurnsOfflineAtOnce`

**ไม่ทำ (ตามรีวิว):**

- จำกัดอัตรา `presence.sync`: แบบเดียวกับ `chat.resume` ที่ยังไม่จำกัด ควรทำพร้อม Rate Limit ของ Socket (RT-W11)
- จุดเขียวค้างระหว่าง Socket หลุดนาน: เป็น follow-up 1 ของ frontend-review ข้างบนอยู่แล้ว
- Integration test ใช้ sleep จริง (ช่วงผ่อน 300 ms): ยอมรับได้ใน layer ที่ต่อ WebSocket และ DB จริง ส่วน unit test ใช้ timer ปลอมทั้งหมด

**Task แยกที่เสนอ (ยังไม่ได้สร้าง):**

- หัว Chat "🟢 แฟน, ต้น, มายด์ อยู่ในห้อง" ตาม Mockup `club.dc.html` (ต้องมีชื่อสมาชิกใน Chat: ส่งชื่อมากับ Presence หรือใช้รายชื่อจาก progress ผ่าน shared hook)
- M6 (PRD 7.1, Should): จุดออนไลน์กะพริบเบา ๆ ตอนมีคนเข้ามา (เคารพ "ลดการเคลื่อนไหว")

### รอคุณยืนยัน

1. **ข้อความ Last seen:** "ออนไลน์ล่าสุด เมื่อสักครู่" (< 1 นาที), "ออนไลน์ล่าสุด N นาทีที่แล้ว", "… N ชั่วโมงที่แล้ว", "… N วันที่แล้ว" (1–7 วัน), เกิน 7 วัน "ออนไลน์ล่าสุด พ. 18 พ.ย. 2569" · ใช้คำ "ออนไลน์ล่าสุด" และ "ชั่วโมง" ตาม PRD AC5 ไม่ใช่ "ล่าสุด 2 ชม.ที่แล้ว" ของ Mockup
2. **ตำแหน่ง:** "🟢 ออนไลน์ X คน" อยู่บรรทัดหัว "ยังไม่ทำ" ในการ์ด "วันนี้ของ Club" (Mockup วางไว้แถวเดียวกัน) · "🟢 ออนไลน์" / "ออนไลน์ล่าสุด …" อยู่ข้างชื่อในกล่องเป้า · จุดเขียวที่มุมขวาบนของรูปในการ์ดและกล่องเป้า
3. **นับตัวเองด้วย** ใน "ออนไลน์ X คน" และแถวของฉันแสดง "🟢 ออนไลน์" (ตาม Mockup)
4. **ไม่เคยเห็นเลย** (ยังไม่เคยเปิดหน้า Club หลังมีฟีเจอร์นี้ หรือเพิ่งเข้าร่วมใหม่) ไม่แสดงอะไรข้างชื่อ
5. **ปิดแท็บสุดท้ายแล้วรอ 10 วินาทีจึงออฟไลน์** (กันจุดกะพริบตอน Refresh / ต่อใหม่ทุก 15 นาที)

### ผลตรวจ (รันจริง พ. 18 ธ.ค. 2569 ใน worktree, DB `thc_lane_042`)

- `pnpm test:api` ผ่านทุก package · `pnpm test:api:integration` ผ่านทุก package (handler 24.7s)
- Race `-count=3`: `shared/events` PASS · `internal/usecase -run 'Presence|Socket|Shutdown|LastSeen'` PASS · `internal/repository` PASS · `internal/handler -run 'Presence|Socket|Removed|Chat'` PASS (53.7s)
- `pnpm lint:api` exit 0 · `go vet -tags integration ./...` ผ่าน
- `pnpm test:web` 53 files / 437 tests ผ่าน · `pnpm typecheck:web` exit 0 · `pnpm lint:web` exit 0
- `pnpm test:e2e:web` (`E2E_API_PORT=18042 E2E_WEB_PORT=15042`) 10 passed (presence 24.9s) · ต้องล้าง `rate_limit_events` ของบัญชี E2E ใน DB ของ lane ก่อนรอบที่ 2 (ชน 10 Club/วัน)

### ลองเองอย่างไร

1. `pnpm migrate:api up` แล้ว `pnpm dev:api` + `pnpm dev:web`
2. Login 2 บัญชี (คนละ Browser) เปิด Club เดียวกัน → เห็นจุดเขียวของอีกฝ่ายและ "🟢 ออนไลน์ 2 คน"
3. ฝั่ง A เปิด 2 แท็บ ปิด 1 → B ยังเห็นจุดเขียว · ปิดแท็บสุดท้าย → ราว 10 วินาที B เห็น "ออนไลน์ล่าสุด เมื่อสักครู่"
4. จุดที่ควรอ่านโค้ด: `apps/api/shared/events/club_presence.go` (นับ/ช่วงผ่อน/Version) และ `apps/api/internal/usecase/club_socket_presence.go` (snapshot + ลำดับ)

- **รันซ้ำหลังแก้ตามรีวิว:**
  - API: `pnpm test:api` และ `pnpm test:api:integration` ผ่านทุก package (handler 24.5s) · Race `-count=3`: `shared/events`, `internal/usecase -run 'Presence|Socket|Shutdown|LastSeen|NonMember|RefusedOpen|WriteTimeout'`, `internal/repository`, `internal/handler -run 'Presence|Socket|Removed|Chat|PlainGet'` (59.8s) PASS · `pnpm lint:api` exit 0 · `go vet -tags integration ./...` ผ่าน
  - Web: `pnpm test:web` 53 files / 437 tests ผ่าน · `pnpm typecheck:web` exit 0 · `pnpm lint:web` exit 0
  - E2E: `pnpm test:e2e:web` (18042/15042) 10 passed

## อัปเดต 20 ธ.ค. 2569

- ผู้ใช้สั่งเอาข้อความ "🟢 ออนไลน์" หลังชื่อในกล่องเป้าออก (จุดเขียวที่รูปบอกอยู่แล้ว) · ยังคง "ออนไลน์ล่าสุด …" ของคนที่ออฟไลน์ และ "🟢 ออนไลน์ X คน" ในการ์ดวันนี้ (`presence-label.tsx`)
