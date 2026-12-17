---
id: 021
title: Activity Feed ของ Club (Check-in, ย้อนหลัง, แก้ข้อความ, ยกเลิก) และ E2E หลุดแล้วต่อใหม่
feature: live-activity
kind: story
covers: []
touches:
  [
    "US-9.1 AC1 ส่วน Check-in (รวมย้อนหลัง), AC2, AC3, AC8 ครบ · AC1 สมาชิก/แก้ Club/เป้าใหม่ อยู่ 022 และ Reaction อยู่ 023",
    "US-5.1 AC4 ส่วน Activity Feed (ข้อความใน Chat อยู่ F10)",
  ]
status: review
week: 5
estimate: 1d
risk: high # high = รอผู้ใช้โอเคแผนก่อนลงมือ
depends_on: [020, 013, 014]
branch: feat/activity-feed
prd: [US-9.1, US-6.1, US-6.2, US-6.3, US-5.1, E10, E13, E17, PRD-6.2, PRD-7.3]
---

## เป้าหมาย

หน้า Club มี Activity Feed ที่เห็นการ Check-in ของทุกคนแบบ Real-time (รวมป้าย "ย้อนหลัง" และข้อความที่แก้แล้ว) เลื่อนดูของเก่าได้ และพิสูจน์จุดตรวจสัปดาห์ 3 "ปิดเน็ตแล้วต่อใหม่ ได้เหตุการณ์ที่พลาดครบและไม่ซ้ำ" ด้วย E2E

## Scope

- [x] DB / Migration: ตาราง `activities` (club FK `ON DELETE CASCADE`, ผู้กระทำ, `type`, อ้างอิง Check-in, `created_at`) แยกจาก log ของ Stream (020) เพราะรายการใน Feed ถูกลบได้ · เพิ่มตารางนี้ใน Integration test การลบ Club ของ 026
- [x] สร้าง/ลบ Activity ใน transaction เดียวกับ Check-in: สร้าง → เพิ่ม · ยกเลิก → ลบรายการเดิมโดยไม่แสดงว่ายกเลิก (US-6.3 AC2) · แก้ข้อความ → ไม่สร้างใหม่ (US-6.1 AC1.4)
- [x] API `GET /api/clubs/:clubId/activities` เฉพาะสมาชิก (คนนอก 404) เรียงใหม่ไปเก่า หน้าละ 30 แบบ cursor (`before=<id>`) (US-9.1 AC2) พร้อม `.Doc(...)` ข้อมูล Check-in ในรายการมาจากตาราง Check-in ปัจจุบันเสมอ (ข้อความล่าสุด, ป้าย "แก้ไขแล้ว", Thumbnail ผ่าน route รูปที่ตรวจสิทธิ์ของ 013)
- [x] สมาชิกทุกคนเห็น Activity ทั้งหมดของ Club รวมช่วงก่อนตัวเองเข้าร่วม และคนที่กลับเข้ามาใหม่ก็เห็นทั้งหมด (E13)
- [x] ผู้กระทำที่ออกหรือถูกลบไปแล้ว แสดงชื่อและรูปปัจจุบันพร้อมป้าย "ออกจาก Club แล้ว" (US-5.1 AC4)
- [x] UI ส่วน Activity ในหน้า Club ตาม Look D (`docs/product/mockups/club.dc.html`) และแท็บ "Activity" บนมือถือ (`docs/product/mockups/mobile-club.dc.html`, PRD 6.1):
  - รายการ Check-in: ชื่อและรูปปัจจุบันของผู้ใช้, เวลาแบบสัมพัทธ์ ("เมื่อสักครู่", "5 นาทีที่แล้ว" เกิน 24 ชม. ใช้ "พ. 25 พ.ย. 2569") ตาม PRD 7.3, ข้อความพร้อมป้าย "แก้ไขแล้ว", Thumbnail กดแล้วเปิดรูปเต็มของ 013 (AC1.7), ป้าย "ย้อนหลัง" (US-6.2 AC3)
  - เลื่อนลงแล้วโหลดเก่ากว่า · Skeleton ตอนโหลด · Empty "ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!" พร้อมปุ่มคัดลอก Invite Link (PRD 6.2) · Error พร้อมปุ่มลองใหม่
- [x] รวมเหตุการณ์จาก Stream (020) เข้า Feed: `checkin.created` เพิ่มด้านบน, `checkin.updated` แก้ข้อความในที่เดิม, `checkin.deleted` เอารายการออก กันซ้ำด้วย id ของ Activity

## Acceptance Criteria

- [x] US-9.1 AC1 (ส่วน Check-in รวมย้อนหลัง), AC2, AC3
- [x] US-6.1 AC1.4 (สมาชิกที่ดูอยู่เห็นข้อความใหม่โดยไม่มี Activity ใหม่), AC1.7, AC4
- [x] US-6.2 AC3 (ใน Activity Feed) · US-6.3 AC2 (Activity เดิมหายจาก Feed ของทุกคน) · US-5.1 AC4 (ป้าย "ออกจาก Club แล้ว")
- [x] Feed หลัง Refresh ตรงกับที่เห็นผ่าน Stream (ไม่มีรายการเกินหรือขาด)
- [x] วันที่และเวลาตาม PRD 7.3 · UI ภาษาไทยทั้งหมด

## Test ที่ต้องมี

- [x] Usecase: ยกเลิก Check-in → Activity ถูกลบ · แก้ข้อความ → จำนวน Activity เท่าเดิม · ย้อนหลัง → `isBackdated`
- [x] Integration: cursor หน้า 2 ไม่ซ้ำและไม่ข้ามแม้มี Activity ใหม่ระหว่างโหลด · คนนอก Club 404 · สมาชิกใหม่เห็น Activity ก่อนวันเข้าร่วม · ผู้กระทำที่ออกแล้วมี `hasLeft`
- [x] Web: รวมเหตุการณ์สดกับหน้าที่โหลดแล้วไม่ซ้ำ · `checkin.deleted` เอาออก · เวลาสัมพัทธ์ทุกช่วง (< 1 นาที, นาที, ชั่วโมง, > 24 ชม.) · ป้าย "ออกจาก Club แล้ว" · Empty / Skeleton / Error
- [x] **E2E (Playwright ที่ตั้งไว้ใน 020, 2 ผู้ใช้):** B เปิดหน้า Club → A Check-in → B เห็นใน Feed ภายใน 2 วินาที (US-6.1 AC4)
- [x] **E2E:** B หลุดการเชื่อมต่อ → เห็น "กำลังเชื่อมต่อใหม่…" → ระหว่างนั้น A Check-in, แก้ข้อความ, และ C Check-in แล้วยกเลิก → B ต่อใหม่ → Feed ของ B ตรงกับหลัง Refresh ทุกรายการ ไม่ซ้ำและไม่ขาด (จุดตรวจสัปดาห์ 3)

## นอก Scope

- Activity สมาชิกเข้าร่วม/ออก/ถูกลบ, แก้ข้อมูล Club, เป้าใหม่ (022) · Reaction และ Activity ของ Reaction (023)
- Animation M2 รายการใหม่เลื่อนเข้า (สัปดาห์ 5–6)

## Notes

- **ตัดสินแล้ว (ผู้ใช้, อา. 13 ธ.ค. 2569):** สมาชิกใหม่และคนที่กลับเข้ามา (E13) เห็น Activity ทั้งหมดของ Club รวมช่วงก่อนเข้าร่วม เหมือน Chat ใน E13
- **ทางเทคนิค:** `repo/plugin-pagination` เป็นแบบ LIMIT/OFFSET ซึ่งจะซ้ำหรือข้ามเมื่อมีรายการใหม่เข้ามาระหว่างเลื่อน จึงใช้ cursor ผ่าน `Query(ctx)` แทน
- **ทางเทคนิค:** Playwright `context.setOffline(true)` อาจไม่ตัด Connection SSE ที่เปิดอยู่แล้ว ถ้าเป็นแบบนั้นให้จำลองหลุดด้วยวิธีอื่น (เช่น `page.route` ให้ abort แล้วสั่งปิด Stream) และจดวิธีที่ใช้ไว้ที่นี่
- กู้คืนเมื่อ พ. 18 ธ.ค. 2569 จากบันทึกของ Agent ที่เขียนร่างไว้ (ร่างเดิมใน worktree ที่ยังไม่ commit หายไปตอนจัดโครงสร้างเอกสาร 033) เนื้อหาเป็นของวันที่ 13 ธ.ค. ให้ตรวจกับ PRD ล่าสุด ([C #37]–[C #52]) ตอนวางแผน
- **แผนอนุมัติแล้ว (ผู้ใช้, พ. 18 ธ.ค. 2569):** ตาราง `activities` (ถาวร แยกจาก `club_stream_events` ของ 020) · cursor pagination ทีละ 30 · รายการใหม่จาก Stream ขึ้นบนสุดทันที · E2E หลุดแล้วต่อใหม่เป็นจุดตรวจสัปดาห์ 3

### ผลการทำ (พ. 18 ธ.ค. 2569, Branch `feat/activity-feed`)

- **API:** migration `20261218040000_create_activities` (`club_id` / `actor_id` / `check_in_id` FK `ON DELETE CASCADE`, unique 1 รายการต่อ Check-in เฉพาะ `type = 'checkin'`, index `(club_id, id DESC)`, **backfill** Check-in ที่มีอยู่แล้วเป็น Activity) · `models.Activity` · `repository.ActivityRepository` (`Create`, `CheckInActivityID`, `DeleteForCheckIn`, `List` แบบ cursor ผ่าน `Conn(ctx)` JOIN users + check_ins + สถานะสมาชิกปัจจุบัน, `Find`) · `usecase.ActivityUsecase` (`List` / `Get` ตรวจสมาชิกทุกครั้ง: คนนอก `CLUB_NOT_FOUND` 404, cursor ผิด `ACTIVITY_CURSOR_INVALID` 400, ไม่มีรายการ `ACTIVITY_NOT_FOUND` 404) · `GET /api/clubs/:clubId/activities?before=` และ `GET /api/clubs/:clubId/activities/:activityId` พร้อม `.Doc(...)`
- **Check-in usecase:** สร้าง → เพิ่ม Activity · แก้ข้อความ → ไม่สร้างใหม่ · ยกเลิก → ลบ Activity ก่อนลบ Check-in ทั้งหมดอยู่ใน `ClubEventLog.Record` (ล็อกแถว `clubs` ก่อน, transaction เดียวกับการเปลี่ยนแปลงและเหตุการณ์ Stream) · เหตุการณ์ `checkin.*` มี `activityId` เพิ่ม (อัปเดต `ClubStreamEventData`) · `NewCheckInUsecase` รับ `ActivityRepository` เพิ่ม (แก้ทุกที่ที่เรียก)
- **Web:** feature ใหม่ `features/activity` (`api/activity-api.ts`, `api/use-activities.ts` = `useActivityFeed` แบบ `useInfiniteQuery` + `useActivityLiveUpdates`, `utils/feed.ts` รวม/ลบ/กันซ้ำด้วย id, `components/activity-feed.tsx`, `components/activity-item.tsx`) · `lib/thai-date.ts` เพิ่ม `formatRelativeThai` (Chat ใช้ต่อได้) · `hooks/use-now.ts` (เวลาสัมพัทธ์ขยับทุกนาที) · `components/mobile-tabs.tsx` + แท็บ "☀️ วันนี้ / ⚡ Activity" ในหน้า Club บนจอ < md · `inviteUrl` export จาก barrel ของ clubs ให้หน้า Club ส่งลิงก์ให้ Empty state
- **E2E:** `e2e/activity-feed.spec.ts` 2 เคส (เห็นใน Feed ภายใน 2 วินาที + หลุดแล้วต่อใหม่) · `e2e/helpers.ts` เพิ่ม `editCheckIn` / `cancelCheckIn` และ `checkIn` คืน id

### ตัดสินใจทางเทคนิค (จดไว้ตาม workflow)

- **id ของ Activity = BIGSERIAL (ส่งเป็น string) และใช้เป็น cursor:** ทุกการเขียน Activity อยู่ใต้ล็อกแถว `clubs` ของ `ClubEventLog.Record` id ภายใน Club จึงเพิ่มตามลำดับ commit หน้า 2 (`id < before`) ไม่ซ้ำไม่ข้ามแม้มีรายการใหม่ระหว่างเลื่อน และ cursor ยังใช้ได้แม้รายการนั้นถูกลบ · **022/023 ต้องเขียน Activity ใน `Record` เช่นกัน** · ไม่ใช้ `repo/plugin-pagination` (LIMIT/OFFSET) · `banana list` ไม่มี template อื่นที่ตรง
- **รูปแบบ response:** `{ items, nextBefore }` ผ่าน `response.OK` (ไม่ใช่ `response.List`) เพราะต้องส่ง cursor · ดึง 31 แถวเพื่อรู้ว่ามีหน้าถัดไปไหม
- **ข้อมูล Check-in ในรายการมาจากตาราง `check_ins` ปัจจุบันเสมอ** (ข้อความล่าสุด, `editedAt`, `isBackdated`, `hasPhoto` → Thumbnail ผ่าน route รูปของ 013) ผู้กระทำแสดงชื่อและรูปปัจจุบัน + `hasLeft` เมื่อไม่มีแถว `club_members` ที่ยัง active
- **`check_in_id` FK `ON DELETE CASCADE` เป็นตัวกันอีกชั้น** นอกจากลบเองใน `Cancel` (ได้ `activityId` ไปใส่เหตุการณ์ `checkin.deleted`)
- **Web รับเหตุการณ์ทีละรายการตามลำดับ (queue):** `checkin.created` / `updated` → `GET /activities/:id` แล้วใส่บนสุดหรือแทนที่เดิม (กันซ้ำด้วย id, เรียงตาม id), `deleted` → เอาออก, 404 → ไม่แสดง · ระหว่างที่ Feed กำลังโหลด หรือไม่มี `activityId` → โหลด Feed ใหม่ · `resync` (reset / ต่อครั้งแรก) และ `member.left` / `member.removed` (ป้าย "ออกจาก Club แล้ว") → โหลด Feed ใหม่ · ข้อมูลมาจาก API เสมอ
- **พบระหว่าง E2E:** ถ้า Stream เปิดขณะ Feed กำลังโหลดครั้งแรก `invalidateQueries` จะไปรวมกับการโหลดเดิม (TanStack ไม่ยกเลิกเมื่อยังไม่มี data) ซึ่งอาจอ่าน DB ก่อน subscribe แล้วพลาดการเปลี่ยนแปลง จึง `cancelQueries` ก่อน `invalidateQueries` (มี test ที่ fail ถ้าไม่มีการแก้นี้) · ปัญหาเดียวกันมีกับ query ของหน้า Club ใน 020 → สร้าง Task [053](053-club-stream-resync-cancel-inflight.md) ไม่ทำแทรก
- **E2E หลุดแล้วต่อใหม่:** ยืนยันแล้วว่า `context.setOffline(true)` **ไม่ตัด** fetch stream ที่เปิดอยู่ (Chromium) จึงใช้ `page.addInitScript` ห่อ `window.fetch` เฉพาะ URL ที่ลงท้าย `/stream` ให้ test เรียก `window.__dropClubStream()` เพื่อ abort การเชื่อมต่อที่เปิดอยู่ แล้วใช้ `setOffline(true)` กันการต่อใหม่ระหว่างนั้น (โค้ดเฉพาะ test ไม่แตะโค้ดแอป) · test ยืนยันว่าแถบ "กำลังเชื่อมต่อใหม่…" ขึ้นแล้วหาย, รายการมาจากเหตุการณ์ (มี `GET /activities/:id`) และ Feed ตรงกับหลัง Refresh ทุกรายการ · `--repeat-each=3` ผ่านทั้งหมด
- E2E รันหลายรอบใน DB ส่วนตัวจนชนเพดานสร้าง Club 10 ครั้ง/วัน จึงลบแถว `rate_limit_events` ของบัญชี E2E ใน `thc_lane_021` (ไม่แตะ DB หลัก)
- ไม่ได้แก้ `internal/engine` / `internal/repo`

### frontend-review (self, พ. 18 ธ.ค. 2569)

- **สรุป:** Ready to Merge · Scope 7/7, AC 5/5 · Test coverage Good (feature 28 tests, หน้า Club +2, E2E 2 เคส) · ไม่พบ 🔴
- **แก้แล้วระหว่างรีวิว:** แผงของแท็บใส่ `role="tabpanel"` (เดิมมี `aria-labelledby` บน div ธรรมดา)
- **Edge case ที่ตรวจ:** รายการว่าง / 30 พอดี (Server ส่ง `nextBefore` null), ชื่อ/ข้อความไทยยาว (`break-words`), เหตุการณ์ซ้ำ / สลับลำดับ / ยกเลิกก่อนดึง (มี test), โหลดหน้าเก่าล้มเหลว (ปุ่มลองใหม่ ข้อมูลเดิมยังอยู่), Stream เปิดระหว่างโหลด (แก้แล้ว), คนนอก/ออกแล้ว 404 (Server), XSS (React escape ข้อความ)
- 🟢 follow-up: ยังไม่มี unit test ของการกด "✅ ทำแล้ว" แล้วสลับไปแท็บวันนี้ (การโหลดอัตโนมัติเมื่อเลื่อนมี test แล้วหลังรีวิว) · เวลาสัมพัทธ์ใช้นาฬิกาเครื่อง (แค่แสดงผล ถ้านาฬิกาเครื่องเพี้ยนมากจะเพี้ยนตาม)

### แก้ตามรีวิวอิสระ (พ. 18 ธ.ค. 2569)

- **รายการสดหายเมื่อโหลดหน้าเก่าพร้อมกัน:** `fetchNextPage` สร้างผลจากหน้าที่มีตอนเริ่มโหลด จึงทับรายการที่ใส่ระหว่างนั้น · แก้: ก่อนแก้ cache ทุกครั้ง (`set` ใน `use-activities.ts`) ถ้า Feed กำลังโหลดอยู่ ให้โหลดใหม่แทน · test "keeps a live item that arrives while an older page is loading" (fail ก่อนแก้)
- **โหลดหน้าเก่าเคยยกเลิกการโหลดใหม่ที่ค้าง:** ใช้ `fetchNextPage({ cancelRefetch: false })` ทั้งปุ่มและ observer และ `canAutoLoad` รอ `!isFetching` เพื่อให้ observer ตั้งใหม่หลังโหลดเสร็จ · test 2 ข้อ (ปุ่ม / observer ด้วย IntersectionObserver ปลอม) fail ก่อนแก้ทีละข้อ · เพิ่ม test โหลดอัตโนมัติเมื่อเลื่อนถึงท้าย
- **Integration:** สมาชิก Club X ขอ `GET /clubs/X/activities/<id ของ Club Y>` → 404 `ACTIVITY_NOT_FOUND` (และกลับกัน)
- **Migration:** เพิ่ม index ธรรมดา `activities (check_in_id)` และ `activities (actor_id)` สำหรับ cascade delete · ลอง down/up ใน `thc_lane_021` แล้ว
- **ตรวจสมาชิกแบบเบา:** เพิ่ม `ClubRepository.MemberClubID` (query เดียว คืน id ของ Club ถ้าเป็นสมาชิก active) ใน `internal/repository` (ไม่ใช่ `internal/repo`) แทน `FindForMember` + summarize · `NewActivityUsecase` ไม่รับ `cfg` / `clock` แล้ว
- **E2E:** `openClub` รอจนหน้าได้รับ `ready` จริง (นับจาก fetch ที่ห่อด้วย `tee()` ใน init script) และการโหลด Feed ทั้งหมดรวมที่ `ready` สั่งเสร็จและเงียบ 300ms ก่อนเริ่มตรวจ · เปลี่ยน `not.toContainText("กดผิด")` (ไม่มีทาง fail เพราะ Feed ไม่เคยแสดงข้อความนั้นหากไม่ได้รับเหตุการณ์) เป็นนับรายการผ่าน API ก่อน/หลังยกเลิก (ลด 1) และใน Feed เหลือ 1 รายการที่เป็นของเจ้าของ
- **แท็บมือถือ:** จาก md ขึ้นไป (แท็บซ่อน) แผงไม่มี `role="tabpanel"` / `aria-labelledby` (hook ใหม่ `hooks/use-media-query.ts`) · เพิ่มปุ่ม Home / End · มี test
- **ข้ามตามที่ตกลง:** ช่องว่างตอน rolling deploy (มี Server เดียว: migrate แล้ว restart), `rootMargin` ของ IntersectionObserver ในกล่องเลื่อนบน Desktop (ปุ่ม "ดูรายการเก่ากว่า" ยังใช้ได้), เวลาสัมพัทธ์ขยับช้าสุด 60 วินาที (เล็กน้อย)

### ผลตรวจ (รันจริง พ. 18 ธ.ค. 2569 ใน worktree, DB `thc_lane_021`, หลังแก้ตามรีวิว)

- `pnpm test:api` exit 0 · `pnpm test:api:integration` exit 0 ทุก package (handler 9.0s, repository 4.9s, usecase 9.2s) · `pnpm lint:api` exit 0 · `go vet -tags integration ./...` exit 0 · `go test -race ./internal/usecase/` ผ่าน · `go test ./internal/engine/... ./internal/repo/...` ผ่าน
- `pnpm test:web` 36 files / 300 tests ผ่าน · `pnpm typecheck:web` exit 0 (รวม `e2e/`) · `pnpm lint:web` exit 0
- `pnpm test:e2e:web` (`E2E_API_PORT=18021 E2E_WEB_PORT=15021`) 4 passed: Feed ภายใน 2 วินาที, หลุดแล้วต่อใหม่, E6 ของ 049, live check-in ของ 020 · `activity-feed.spec.ts --repeat-each=3` 6 passed

### วิธีลอง

1. `pnpm migrate:api up` แล้ว `pnpm dev:api` + `pnpm dev:web` · เปิดหน้า Club เดียวกันด้วย 2 บัญชี (คนละ browser)
2. A Check-in พร้อมข้อความ/รูป → B เห็นบนสุดของ "⚡ Activity" ภายใน 2 วินาที · A แก้ข้อความ (Popup ปฏิทิน) → B เห็นข้อความใหม่ + "แก้ไขแล้ว" ที่เดิม · A ยกเลิก → หายจาก Feed ของ B
3. Check-in ย้อนหลังเมื่อวาน → ป้าย "↩️ ย้อนหลัง …" · ให้สมาชิกออกจาก Club → รายการของเขามี "ออกจาก Club แล้ว"
4. จอแคบ (< 768px) → แท็บ "☀️ วันนี้ / ⚡ Activity" · Club ใหม่ → ข้อความเชิญชวน + ปุ่มคัดลอก Invite Link
5. **โค้ดที่ควรอ่าน (risk high):** `apps/api/internal/usecase/checkin.implem.go` (Activity ใน `Record`), `apps/api/internal/repository/activity.implem.go` (query + cursor), `apps/web/src/features/activity/api/use-activities.ts` (queue + reload) และ `apps/web/src/features/activity/utils/feed.ts`

### เบี่ยงจากแผนที่อนุมัติ

- ไม่มี — นอกจากเพิ่ม `GET /activities/:activityId` และ `activityId` ในเหตุการณ์ `checkin.*` เพื่อให้รายการใหม่ขึ้นบนสุดทันทีโดยข้อมูลยังมาจาก API และกันซ้ำด้วย id

### รอคุณยืนยัน

1. **ตำแหน่งบน Desktop:** การ์ด "⚡ Activity" เต็มความกว้างใต้การ์ดวันนี้/เป้า/ปฏิทิน/Streak (สูงไม่เกิน 560px เลื่อนในการ์ด) จนกว่า Chat (F10) จะจัดแถว "Activity · Chat · Streak" ตาม Mockup
2. **แท็บบนมือถือมีแค่ "☀️ วันนี้ / ⚡ Activity"** เริ่มที่วันนี้ (แท็บ Chat มากับ 040) · กดป้าย "✅ ทำแล้ว" จะสลับกลับแท็บวันนี้เพื่อเปิด Popup
3. **หน้าตารายการ:** "{ชื่อ} Check-in 📸 · 5 นาทีที่แล้ว" (ของฉัน "มายด์ (คุณ)") · ข้อความในเครื่องหมายคำพูดตามด้วย "· แก้ไขแล้ว" · รูปเป็นแถบสูง 110px ตาม Mockup กดแล้วเปิดตัวดูรูปเดียวกับการ์ดวันนี้
4. **ป้ายย้อนหลังระบุวันด้วย:** "↩️ ย้อนหลัง อ. 24 พ.ย. 2569" (เวลาของรายการคือเวลาที่กด ซึ่งเป็นวันนี้)
5. **เกิน 24 ชม. แสดงแค่วันที่** ("พ. 25 พ.ย. 2569" ไม่มีเวลา) ชี้เมาส์เห็นวันที่+เวลาเต็ม
6. **โหลดเก่ากว่า:** เลื่อนใกล้ท้ายแล้วโหลดเอง และมีปุ่ม "ดูรายการเก่ากว่า" (สำหรับคีย์บอร์ด) · ล้มเหลว: "โหลดรายการเก่ากว่าไม่สำเร็จ" + "ลองใหม่"
7. **Empty / Error:** "ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!" + ปุ่ม "🔗 คัดลอก Invite Link" (Toast "คัดลอกลิงก์แล้ว") · "โหลด Activity ไม่สำเร็จ: …" + "ลองใหม่"
8. **คนที่ออกแล้วกลับเข้ามา:** ป้าย "ออกจาก Club แล้ว" บนรายการเก่าของเขา**ไม่**หายเมื่อสลับกลับมาที่แท็บ (`refetchOnWindowFocus` ปิดอยู่) จะหายเมื่อ Refresh หน้า หรือ Stream `resync` เท่านั้น จนกว่า 022 จะเพิ่มเหตุการณ์ "เข้าร่วม"
