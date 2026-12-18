---
id: 022
title: Activity สมาชิกเข้า/ออก/ถูกลบ, แก้ข้อมูล Club และเป้าใหม่ที่รอมีผล (อัปเดตสด)
feature: live-activity
kind: story
covers: [US-9.1, US-3.2]
touches: []
status: done
week: 5
estimate: 0.5d
risk: medium
depends_on: [021, 024, 025]
branch: feat/activity-club-events
prd: [US-9.1, US-3.2, US-4.3, US-5.1, US-5.2, RT-S2, PRD-6.2]
---

## เป้าหมาย

สมาชิกเห็นใน Feed ว่าใครเข้าร่วม ออก หรือถูกลบออกจาก Club, Owner แก้ชื่อ คำอธิบาย หรือ Emoji และตั้งเป้าใหม่ที่รอมีผล และหัวหน้า Club กับแถบเป้าที่รอมีผลอัปเดตทันทีโดยไม่ต้อง Refresh (ส่วนที่ค้างจาก 009, 010, 024 และ 025)

## Scope

- [x] Join (010) → Activity "X เข้าร่วม Club" + เหตุการณ์ `member.joined` (รวมการกลับเข้ามาใหม่ E13)
- [x] ออก (024) → Activity "X ออกจาก Club" (US-5.1 AC6) · ถูกลบ (025) → Activity "X ถูกลบออกจาก Club" (US-5.2 AC3) เขียนใน transaction เดียวกับ usecase เดิม (เหตุการณ์ `member.left` / `member.removed` ทำไว้แล้วใน 020)
- [x] แก้ข้อมูล Club (009) → Activity 1 รายการต่อการบันทึก ระบุช่องที่เปลี่ยน เช่น "X แก้ข้อมูล Club: ชื่อ, Emoji" + เหตุการณ์ `club.updated`
- [x] ตั้งเป้าใหม่ (009) → Activity "ตั้งแต่ อา. 20 ธ.ค. 2569 เป้าของ Club จะเปลี่ยนเป็น ☀️ ทุกวัน" + `club.updated` (US-3.2 AC2)
- [x] เปลี่ยนเป้ากลับเป็นค่าเดิม (ยกเลิกเป้าที่รอมีผลตาม 009) → Activity "X ยกเลิกเป้าใหม่ เป้ายังเป็น … เหมือนเดิม" + `club.updated` และไม่ลบรายการ "จะเปลี่ยนเป็น…" เดิม
- [x] เขียน Activity และเหตุการณ์ใน transaction เดียวกับการเปลี่ยนแปลง (ตาม 020)
- [x] Web: แสดงรายการทุกแบบใน Feed · `club.updated` → refetch ข้อมูล Club (หัวหน้า Club, แถบ "มีเป้าใหม่ที่รอมีผล" PRD 6.2) · `member.joined` → refetch การ์ดวันนี้ (Y คนเปลี่ยน)

## Acceptance Criteria

- [x] US-9.1 AC1 (สมาชิกเข้าร่วม, สมาชิกออก/ถูกลบ, แก้ชื่อ คำอธิบาย หรือ Emoji, ตั้งเป้าใหม่ที่รอมีผล)
- [x] US-5.1 AC6 · US-5.2 AC3 · US-3.2 AC2 (มี Activity แจ้งสมาชิกว่ามีการเปลี่ยนเป้า) · RT-S2 (สมาชิกเข้า, Club ถูกแก้ไข)
- [x] กดเข้าร่วมซ้ำ (เป็นสมาชิกอยู่แล้ว) ไม่สร้าง Activity ซ้ำ · บันทึกโดยไม่มีอะไรเปลี่ยนไม่สร้าง Activity

## Test ที่ต้องมี

- [x] Usecase: join ใหม่ / join ซ้ำ / กลับเข้ามาใหม่ · ออก · ถูกลบ · แก้ 1 ช่อง / หลายช่อง (1 รายการ) / ค่าเดิม (ไม่มีรายการ) · ตั้งเป้าใหม่ทับเป้าที่รออยู่ · เปลี่ยนกลับเป็นค่าเดิม
- [x] Web: ข้อความของแต่ละ Activity และวันที่ตาม PRD 7.3 · `club.updated` แล้วหัวหน้า Club เปลี่ยน

## นอก Scope

- ลบ Club (026 ไม่มี Activity เพราะข้อมูลถูกลบทั้งหมด) · รีเซ็ต Invite Link ไม่สร้าง Activity (ไม่อยู่ในรายการ US-9.1 AC1)

## Notes

- **ตัดสินแล้ว (ผู้ใช้, อา. 13 ธ.ค. 2569):** Owner เปลี่ยนเป้ากลับเป็นค่าเดิม → เพิ่ม Activity "X ยกเลิกเป้าใหม่ เป้ายังเป็น … เหมือนเดิม" และไม่ลบรายการเดิม
- **ตัดสินแล้ว (ผู้ใช้, อา. 13 ธ.ค. 2569):** แก้หลายช่องในครั้งเดียว → 1 รายการต่อการบันทึก เช่น "X แก้ข้อมูล Club: ชื่อ, Emoji"
- Activity ออก/ถูกลบ ย้ายมาจาก 024/025 เพราะเป็นส่วนของ Feed (ผู้ใช้ตัดสินให้ 024–026 ทำก่อน SSE)
- กู้คืนเมื่อ พ. 18 ธ.ค. 2569 จากบันทึกของ Agent ที่เขียนร่างไว้ (ร่างเดิมใน worktree ที่ยังไม่ commit หายไปตอนจัดโครงสร้างเอกสาร 033) เนื้อหาเป็นของวันที่ 13 ธ.ค. ให้ตรวจกับ PRD ล่าสุด ([C #37]–[C #52]) ตอนวางแผน

### ผลการทำ (พ. 18 ธ.ค. 2569, Branch `feat/activity-club-events`)

- **API:** migration `20261218050000_add_activity_data` (`activities.data JSONB` เก็บ snapshot ของรายการ) · ชนิด Activity ใหม่ `member_joined` / `member_left` / `member_removed` / `club_updated` / `goal_pending` / `goal_canceled` · เหตุการณ์ Stream ใหม่ `member.joined` และ `club.updated` (data `{memberId, activityId}`) และ `member.left` / `member.removed` มี `activityId` เพิ่ม · ทุกรายการเขียนใน `ClubEventLog.Record` (ล็อกแถว Club ก่อน, transaction เดียวกับการเปลี่ยน, publish หลัง commit) ผ่าน helper `addActivity` (`usecase/club_activity.go`)
- `NewClubUsecase` รับ `*ClubEventLog` + `ActivityRepository` เพิ่ม · `NewMembershipUsecase` รับ `ActivityRepository` (หลัง `members`) · แก้ทุกที่ที่เรียก (fx ฉีดให้เอง)
- **Join (010):** `Join` ทำใน `Record` · กดเข้าร่วมซ้ำ (เป็นสมาชิกอยู่แล้ว / Owner เปิดลิงก์ตัวเอง) ได้ `ErrAlreadyMember` ก่อนเขียนอะไร จึงไม่มี Activity ซ้ำ · กลับเข้ามาใหม่ (E13) ได้ `member_joined` ใหม่ · Club ถูกลบระหว่างนั้น → `INVITE_INVALID`
- **ออก / ถูกลบ (024/025):** Activity ผู้กระทำ (`actor_id`) = คนที่ออก / คนที่ถูกลบ (ไม่ใช่ Owner) ข้อความ "X ออกจาก Club" / "X ถูกลบออกจาก Club"
- **แก้ข้อมูล Club (009):** เทียบกับค่าปัจจุบัน**ใต้ล็อก** (`FindForMember` ใน `Record`) ได้รายการเดียวต่อการบันทึก ระบุช่องตามลำดับ ชื่อ → คำอธิบาย → Emoji · ไม่มีอะไรเปลี่ยน (รวมที่ต่างกันแค่ช่องว่างที่ trim) = ไม่เขียนอะไร ไม่สร้างรายการและเหตุการณ์ (ไม่ update `updated_at` ด้วย)
- **เป้า:** `goal_pending` (snapshot ประเภท / จำนวน / วันที่เริ่ม) ทุกครั้งที่ตั้งเป้าใหม่ที่ต่างจากที่รออยู่ (ทับกันได้ รายการเดิมไม่ถูกลบ) · ตั้งซ้ำค่าเดียวกับที่รออยู่ = ไม่มีอะไร · เปลี่ยนกลับเป็นเป้าปัจจุบันขณะมีเป้ารออยู่ = `goal_canceled` (snapshot เป้าที่ยังอยู่) และไม่ลบ `goal_pending` เดิม · ตั้งเป็นเป้าปัจจุบันโดยไม่มีเป้ารอ = ไม่มีอะไร
- **Response:** `ActivityResponse` เพิ่ม `changedFields` (`name`/`description`/`emoji`) และ `goal {type, target, effectiveFrom|null}` · `type` enum ครบ
- **Web:** `features/activity` เพิ่ม `ActivityEventItem` (ไอคอน + ข้อความตาม Mockup `club-updates.dc.html`), `ActivityTime` (ใช้ร่วมกับรายการ Check-in), `utils/events.ts` · ชนิดที่ยังไม่รู้จัก (เช่น Reaction ของ 023) ไม่แสดง · `use-activities.ts`: `club.updated` ดึงรายการตาม `activityId` ใส่บนสุด (กันซ้ำด้วย id) · `member.joined` / `left` / `removed` โหลด Feed ใหม่ (ป้าย "ออกจาก Club แล้ว" ของรายการเก่าเปลี่ยนตาม → ของคนที่กลับเข้ามาหายทันทีโดยไม่ต้อง Reload) · `pages/club-page.tsx`: `club.updated` → refetch Club (หัวหน้า Club + แถบ "มีเป้าใหม่ที่รอมีผล") + progress · `member.joined` → refetch progress (Y คน) + Club (จำนวนสมาชิก) · ย้าย `goalLabel` / `goalLabelWithIcon` ไป `src/lib/goal-label.ts` (clubs ยัง re-export) เพื่อให้ activity ใช้ได้โดยไม่ import ข้าม feature
- **E2E:** `e2e/activity-club-events.spec.ts` (3 บัญชี: เข้าร่วม, Check-in แล้วออก → ป้ายขึ้น, กลับเข้ามา → ป้ายหายสด, แก้ Club → หัวหน้าเปลี่ยน, ตั้งเป้า → แถบ + รายการ, ยกเลิกเป้า → แถบหาย รายการเดิมอยู่, Feed สด = หลัง Refresh) · แยก helper Feed ไป `e2e/feed-helpers.ts` · `deleteE2EClubs` ลบ Club ที่ขึ้นต้นด้วยชื่อ E2E (เผื่อ test เปลี่ยนชื่อ) · แก้ `activity-feed.spec.ts` เพราะ Feed มีรายการ "เข้าร่วม" แล้ว (ไม่ว่างอีกต่อไป)

### ตัดสินใจทางเทคนิค (จดไว้ตาม workflow)

- **เก็บข้อมูลรายการเป็น snapshot JSONB** (`activities.data`) ไม่อ่านจาก Club ปัจจุบัน เพราะ "ตั้งแต่ … จะเปลี่ยนเป็น …" ต้องอ่านเหมือนเดิมแม้เป้าเปลี่ยนอีก
- **ตัดสินจากสถานะใต้ล็อกใน `Record`** (ไม่ใช้ค่าที่อ่านก่อนเริ่ม) เพื่อให้บันทึกสองครั้งพร้อมกันระบุช่องที่เปลี่ยนจริง และไม่เกิดรายการซ้ำ
- **Integration test เดิมที่นับ seq จาก 0:** `newStreamClub` ลบเหตุการณ์ `member.joined` ของเพื่อนที่เข้าร่วมตอน setup แล้วรีเซ็ต `event_seq` (รายการใน Feed ยังอยู่) เพื่อไม่ต้องแก้เลข seq ในทุก test ของ 020/049 · ส่วนการตรวจเหตุการณ์ใหม่ใช้ test ใหม่ `activity_club_events.integration_test.go` ที่ต่อ Stream จริง
- ไม่ได้แก้ `internal/engine` / `internal/repo` · `banana list` ไม่มี template ที่เกี่ยว
- **บทบาท Owner ตรวจนอกล็อก** ใน `UpdateInfo` และ `ChangeGoal` (`ownedClub` ก่อนเข้า `Record`) ปลอดภัยเฉพาะตราบที่โอนความเป็นเจ้าของไม่ได้ ถ้าเพิ่มการโอนในอนาคตต้องตรวจ `cur.Role` ซ้ำใต้ล็อก

### ผลตรวจ (รันจริง พ. 18 ธ.ค. 2569 ใน worktree, DB `thc_lane_022`)

- `pnpm test:api` ผ่านทุก package · `pnpm test:api:integration` ผ่านทุก package · `pnpm lint:api` ผ่าน · `go vet -tags integration ./...` ผ่าน · `go test ./internal/engine/... ./internal/repo/...` ผ่าน · `go test -race ./internal/usecase/` ผ่าน
- `pnpm test:web` 36 files / 310 tests ผ่าน · `pnpm typecheck:web` ผ่าน (รวม `e2e/`) · `pnpm lint:web` ผ่าน
- `pnpm test:e2e:web` (`E2E_API_PORT=18022 E2E_WEB_PORT=15022`) 5 passed · `activity-club-events.spec.ts --repeat-each=3` 3 passed
- frontend-review (self): ไม่พบ 🔴 · Scope 7/7, AC 3/3 · 🟢 follow-up: ไม่มี test ของหน้า Club เมื่อ `member.joined` เป็นของตัวเอง (เกิดไม่ได้เพราะ Stream ปิดตอนออก) · Reaction ใน AC1 ของ US-9.1 อยู่ 023

### วิธีลอง

1. `pnpm migrate:api up` แล้ว `pnpm dev:api` + `pnpm dev:web` · เปิดหน้า Club ด้วย 2 บัญชี (Owner กับสมาชิก) คนละ Browser
2. เพื่อนกด Invite Link → Owner เห็น "👋 X เข้าร่วม Club" ภายใน 2 วินาที และจำนวนคนในการ์ดวันนี้เพิ่ม · กดลิงก์ซ้ำ → ไม่มีรายการเพิ่ม
3. เพื่อน Check-in แล้วออกจาก Club → "🚪 X ออกจาก Club" และป้าย "ออกจาก Club แล้ว" ขึ้นที่ Check-in เดิม · เข้ามาใหม่ → รายการ "เข้าร่วม" ใหม่และป้ายหายทันที · Owner ลบสมาชิก → "🚫 X ถูกลบออกจาก Club"
4. Owner แก้ชื่อ + Emoji ในหน้าตั้งค่า → ทุกคนเห็นหัวหน้า Club เปลี่ยนและ "✏️ X แก้ข้อมูล Club: ชื่อ, Emoji" บันทึกซ้ำโดยไม่เปลี่ยน → ไม่มีรายการ
5. Owner ตั้งเป้าใหม่ → แถบเหลืองและ "🗓️ ตั้งแต่ … เป้าของ Club จะเปลี่ยนเป็น …" · เปลี่ยนกลับ → แถบหาย และ "↩️ X ยกเลิกเป้าใหม่ …" โดยรายการ 🗓️ เดิมยังอยู่
6. **โค้ดที่ควรอ่าน:** `apps/api/internal/usecase/club.implem.go` (`Join`, `UpdateInfo`, `ChangeGoal` ใน `Record`), `club_activity.go`, `membership.implem.go` (`endMembership`), `apps/web/src/features/activity/api/use-activities.ts`

### เบี่ยงจากแผน

- ไม่มี (ไม่มี `risk: high`) · `covers: [US-9.1]` ตามที่ Task กำหนดไว้ แต่ AC1 ส่วน Reaction ทำใน 023

### รอคุณยืนยัน

1. **ข้อความและไอคอนของรายการ** (PRD ให้ข้อความมาบางส่วน): "👋 X เข้าร่วม Club" · "🚪 X ออกจาก Club" · "🚫 X ถูกลบออกจาก Club" (ไอคอน 👋 🚪 🚫 เลือกเอง ส่วน ✏️ 🗓️ ↩️ ตาม Mockup)
2. **รายการ "เป้าใหม่ที่รอมีผล" ไม่ระบุชื่อ Owner** ตาม Mockup/PRD ("ตั้งแต่ … เป้าของ Club จะเปลี่ยนเป็น …") ส่วน "ยกเลิกเป้าใหม่" ระบุชื่อ
3. **"เป้ายังเป็น …" ใช้รูปแบบเป้าเดียวกับทั้งแอป** ("อย่างน้อย 3 ครั้ง/สัปดาห์", "ทุกวัน") ต่างจาก Mockup ที่เขียน "3 ครั้ง/สัปดาห์"
4. **Empty state "ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!" แสดงเฉพาะเมื่อ Feed ไม่มีรายการเลย** เมื่อมีคนเข้าร่วมแล้ว (มีรายการ "เข้าร่วม") จะไม่แสดงข้อความเชิญชวนอีก
5. **ป้าย "ออกจาก Club แล้ว"** ขึ้นที่รายการทุกแบบของคนที่ออกไปแล้ว ยกเว้นรายการ "ออกจาก Club" / "ถูกลบออกจาก Club" ของเขาเอง (ข้อความบอกอยู่แล้ว) รวมถึงรายการ "เข้าร่วม" เก่า
6. **ตั้งเป้าใหม่ซ้ำค่าเดิมที่รออยู่ ไม่สร้างรายการ** (ถือเป็น "ไม่มีอะไรเปลี่ยน") ส่วนตั้งค่าอื่นทับสร้างรายการใหม่และไม่ลบรายการเดิม
