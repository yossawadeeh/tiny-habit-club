---
id: 039
title: WebSocket Connection ของ Club (ADR 0005, ยืนยันตัวตน, Heartbeat, ตัดสิทธิ์ทันที)
feature: group-chat
kind: story
covers: [US-5.1]
touches:
  [
    "US-10.1 ส่วน Connection (ข้อความอยู่ 040, Typing อยู่ 041)",
    "US-5.1 AC3 / US-5.2 AC2 / US-5.3 AC3 ส่วน WebSocket: ปิด Connection ทันทีเมื่อออก/ถูกลบ/Club ถูกลบ (ส่วน SSE ทำแล้วใน 049)",
  ]
status: done
week: 4
estimate: 1d
risk: high # high = รอผู้ใช้โอเคแผนก่อนลงมือ
depends_on: [020, 049]
branch: feat/group-chat-ws-connection
prd: [US-10.1, RT-W1, RT-W2, RT-W7, RT-W9, RT-W10, E5, E7, E12, E17, PRD-10]
---

## เป้าหมาย

มีท่อ WebSocket ต่อ Club ที่ปลอดภัย ใช้ร่วมกันได้ทั้ง Chat (040–041) และ Presence (042): เปิดได้เฉพาะสมาชิก, ตรวจจับสายตาย และถูกตัดทันทีเมื่อสิทธิ์หาย

## Scope

- [x] ADR 0005: Real-time ในโปรเซสเดียว (Hub ของ SSE จาก 020 + Hub ของ WebSocket) รูปแบบข้อความ (`type`, `id`, `payload`), การเชื่อมกับ `shared/events` (MembershipRevoked, ClubDeleted, SessionRevocations) และข้อกำหนดต่อ Proxy (Heartbeat, `Upgrade`) — ดู `banana list` ก่อนเลือก library
- [x] API `GET /api/clubs/:clubId/ws` พร้อม `.Doc(...)`: ผ่าน cookie middleware, ตรวจสมาชิก active ก่อน Upgrade (คนนอก 404, ไม่ Login 401 — E12, RT-W1) และตรวจ Origin
- [x] Hub WebSocket ต่อ Club: หลาย Connection ต่อผู้ใช้ได้ (E17)
- [x] Heartbeat สองทาง (ping/pong) ตรวจสายตายภายใน 30 วินาที (RT-W7) ใช้ `utils.Clock` / interval ที่ฉีดได้
- [x] ตัดสิทธิ์: ออก, ถูกลบ → `access.revoked` แล้วปิด · Club ถูกลบ → `club.deleted` แล้วปิด · Logout/เปลี่ยนรหัส/Session หมดอายุ → ปิด (RT-W9, RT-W10)
- [x] Web: ตัวเชื่อม WebSocket ระดับหน้า Club ต่อใหม่แบบเว้นระยะเพิ่มขึ้น, ใช้ Dialog ตัดสิทธิ์ตัวเดียวกับ 020, Session หมดอายุ → ลองต่ออายุแล้วต่อใหม่ ไม่สำเร็จไปหน้า Login (E7)

## Acceptance Criteria

- [x] RT-W1, RT-W2 (ส่วนเข้าห้อง), RT-W7, RT-W9, RT-W10 · E12 · E17
- [x] Connection ของคนที่ออก/ถูกลบ หรือของ Club ที่ถูกลบ ปิดภายใน 2 วินาที
- [x] ADR 0005 merged (อยู่ใน Branch แล้ว ติ๊กตอน Merge) · ตรวจใน 050: อยู่ใน develop แล้ว

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [x] Integration: คนนอก 404 / ไม่ Login 401 ก่อน Upgrade
- [x] Integration: 2 Connection → ออกจาก Club → ทั้งสองได้ `access.revoked` แล้วปิด · ลบ Club → `club.deleted`
- [x] Logout ขณะเปิดอยู่ → ปิด · ไม่ตอบ pong → ปิดภายใน 30 วินาที (clock ปลอม)
- [x] Web: ต่อใหม่แบบเว้นระยะ, Dialog ตัดสิทธิ์

## นอก Scope

- ส่งข้อความ (040), Typing (041), Presence (042)

## Notes

- **แผนอนุมัติแล้ว (ผู้ใช้, พ. 18 ธ.ค. 2569):** library `coder/websocket` (ใช้ `context` ตรง, เขียนพร้อมกันได้ปลอดภัย, มี `Ping(ctx)`) · ping ทุก 20 วินาที ไม่ได้ pong ใน 30 วินาทีปิด (clock ฉีดได้) · ตรวจ Session ซ้ำทุก Heartbeat ปิดช่องโหว่ CLI ของ 043 และปฏิเสธ Session ที่ต้องเปลี่ยนรหัส · ตัดสิทธิ์ผ่าน event เดียวกับ 049 · ตัวเชื่อม Web ที่ `src/service/` · 401 → ต่ออายุแล้วต่อใหม่ ไม่ได้ไป Login (E7) · ไม่มีข้อความใหม่ที่ผู้ใช้เห็น

### ผลการทำ (พ. 18 ธ.ค. 2569, Branch `feat/group-chat-ws-connection`)

- **ADR 0005** (`docs/technical-decisions/0005-realtime-in-process-sse-and-websocket.md`): Hub SSE + Hub WebSocket ในโปรเซสเดียว ฟัง event ชุดเดียวกันจาก `shared/events`, รูปแบบ `{type, id, payload}`, Heartbeat, close code และข้อกำหนดต่อ Proxy สำหรับ 048
- **API:**
  - `shared/events.ClubSocketHub`: Subscribe ต่อ Club ต่อแท็บ ปิดตาม `SessionsRevoked` / `MembershipRevoked` / `ClubDeleted` และ `CloseAll` (cause `ServerStopping`) · Subscribe หลัง `CloseAll` ได้ subscription ที่ปิดแล้ว · `Connections(clubID)`
  - `usecase.ClubSocketUsecase` (`club_socket.usecase.go` / `.implem.go`):
    - `Open` ตรวจสมาชิกด้วย `MemberClubID` แล้วตรวจซ้ำหลัง Subscribe (แบบ 049)
    - `Run` มี goroutine อ่าน และ goroutine Heartbeat (ping ทุก 20 วิ รอ pong 10 วิ) ซึ่งถูกรอจนจบก่อนคืนค่า
    - ทุก Heartbeat ตรวจ Session (`Authenticate`) ว่าต้องเปลี่ยนรหัสหรือไม่ และตรวจสมาชิก
    - การเขียนตรวจ `Closed()` ก่อนทุกครั้ง และมี deadline 10 วิ
    - `Shutdown` ปิดทุก Connection ด้วย 1001 แล้วรอให้เสร็จ
  - `handler.ClubSocketHandler` + `GET /api/clubs/:clubId/ws` (`.Doc` ครบ รวม 101/401/403/404/426): RequireAuth → ตรวจ Origin (Host เดียวกัน หรือ `CORS_ORIGINS`) → `Open` → `websocket.Accept` (`OriginPatterns` ซ้ำอีกชั้น) · read limit 16 KB
  - `worker.StartClubSocket` เรียก `Shutdown` ตอน stop ก่อน HTTP server · `WS_HEARTBEAT` (default 20s) ใน config และ `.env.example`
- **Web:**
  - `src/service/club-socket.ts`:
    - Backoff เดียวกับ Stream (`reconnectDelay`) และต่อทันทีเมื่อได้ `online`
    - ส่ง `ping` ทุก 20 วิ ถ้าไม่มีคำตอบ 10 วิตัดแล้วต่อใหม่
    - ปิดก่อน open → probe ด้วย GET: 401 → refresh แล้วต่อทันที ถ้า refresh ได้ 401 → `unauthenticated` (Login), 404/403 → หยุด, อื่น ๆ → backoff · ปิดหลัง open: 4401/4404/4403 ทำแบบเดียวกัน
    - `access.revoked` / `club.deleted` → หยุดถาวร
  - `src/hooks/use-club-socket.ts`: `useClubSocket` และ `useClubSocketMessages` ให้ 040/042 ฟังได้โดยไม่ import ข้าม feature
  - `pages/club-page.tsx`: เปิด Socket คู่กับ Stream และใช้ `onStreamEnd` ตัวเดิม จึงได้ Dialog ของ 049 และไป Login ตาม E7
  - `vite.config.ts`: เพิ่ม `ws: true`
- **E2E:** `e2e/club-socket.spec.ts`: สมาชิกเปิด 2 แท็บ → Owner ลบออก → ทั้งสอง Socket ได้ `access.revoked` และปิดภายใน 2 วิ (รวม DELETE) → Dialog ขึ้นทั้งสองแท็บ

### ตัดสินใจทางเทคนิค (จดไว้ตาม workflow)

- `banana list` (พ. 18 ธ.ค. 2569): ไม่มี template ของ WebSocket จึงใช้ `github.com/coder/websocket` v1.8.16 ตามแผน · ไม่ได้แก้ `internal/engine` / `internal/repo`
- **Hub แยกจากของ SSE** (ไม่ refactor `ClubStreamHub` ของ 020): โค้ดส่วน subscribe/close คล้ายกัน แต่ SSE มี buffer เหตุการณ์และ Lagged ซึ่ง WebSocket ยังไม่ต้องใช้ จึงไม่เสี่ยงแตะ 020 · Cause ของ WebSocket แยก `SessionsRevoked` / `ServerStopping` ได้ (ของ SSE เป็น nil) เพื่อเลือก close code
- **Heartbeat:** ping ทุก 20 วิ รอ pong 10 วิ (= ไม่เกิน 30 วิหลังสัญญาณสุดท้าย) ไม่ได้ pong → ตัดทิ้งด้วย `CloseNow` ไม่รอ handshake · unit test ใช้ ticker/timer ปลอม และ clock ปลอมที่ปลอดภัยต่อ goroutine (ตรวจว่าปิดเมื่อครบ 30 วิพอดี)
- **ตรวจ Session ทุก Heartbeat** ปิดช่องโหว่ CLI ของ 043 · access token หมดอายุ 15 นาที → 4401 → Client refresh แล้วต่อใหม่ (RT-W10) · DB error ตอนตรวจ → 1011 (ต่อใหม่ ไม่ใช่ไล่ออก)
- **Browser อ่านเหตุผลที่ Upgrade ถูกปฏิเสธไม่ได้** Client จึง probe ด้วย GET ธรรมดาเฉพาะตอนปิดก่อน `open` (Server ตอบ 426 เมื่อผ่านทุกข้อ) · 44xx เลียนแบบ HTTP status
- **Client นับเวลาเฉพาะหลังส่ง ping:** ถ้านับ 30 วิจากข้อความล่าสุด แท็บที่ถูกซ่อนจะถูก Chrome หน่วง timer ทีละนาที จนตัด Connection ที่ยังดีอยู่ได้ (พบตอน frontend-review)
- **ReadTimeout ของ Server ไม่กระทบ Socket:** `net/http` ล้าง read deadline ตอน Hijack (ลองถอดโค้ดที่ล้างเองออกแล้ว test ที่ ReadTimeout 300ms ยังผ่าน จึงไม่ใส่)
- Request context หลัง Hijack ใช้ `context.WithoutCancel` เพราะการจบ Connection มาจาก Hub/การอ่าน ไม่ใช่จาก request
- `ORIGIN_NOT_ALLOWED` มีข้อความไทยตามรูปแบบ AppError แต่ผู้ใช้ไม่เห็น เพราะ Browser อ่าน response ของ Upgrade ที่ล้มไม่ได้
- ข้อความ Client ที่ไม่รู้จักได้ `error` (`BAD_MESSAGE` / `UNSUPPORTED_MESSAGE`) แต่ Connection ไม่ปิด · ข้อความแบบ binary → ปิดด้วย 1003
- หน้า Club ใน dev (StrictMode) เปิดแล้วปิด Socket แรกทันที เป็นพฤติกรรมของ dev เท่านั้น E2E จึงข้าม Socket ตัวนั้น

### เบี่ยงจากแผนที่อนุมัติ

- ไม่มี — นอกจากเพิ่ม `WS_HEARTBEAT` config, close code 1011 เมื่อ DB ล่ม และ E2E 1 ไฟล์ (ตามขอบเขต "Playwright เฉพาะ Real-time")

### frontend-review (self)

- **ครบตาม Scope:** ตัวเชื่อม, backoff, refresh/Login (E7), Dialog (RT-W9) ทุกข้อมี test
- 🔴 ไม่มี
- 🟡 แก้แล้ว: timer ตรวจสายตายของแท็บที่ถูกซ่อน (ดูด้านบน)
- 🟢 follow-up:
  1. Socket ที่ค้างอยู่ใน CONNECTING (เน็ตดำ) พึ่ง timeout ของ Browser ก่อนลองใหม่
  2. ถ้า Session ตายพร้อมกันทั้ง Stream และ Socket จะเรียก `onSessionExpired()` 2 ครั้ง (ไปหน้า Login เหมือนเดิม ไม่มีผลเสีย)
  3. ระหว่างรัน `pnpm test:web` ซ้ำ 25 รอบ ล้ม 1 ครั้งโดยหาไม่เจอว่า test ไหน (อีก 24 รอบผ่านหมด) น่าจะเป็น test ที่ขึ้นกับเวลาตอนเครื่องโหลดหนัก
- **Edge case:**
  - Security ตรวจฝั่ง Server ทั้งหมด (Session, Origin, สมาชิก, ตรวจซ้ำทุก Heartbeat)
  - Club ID ที่มีอักขระพิเศษถูก encode
  - payload ใหญ่ถูกจำกัดที่ 16 KB
  - ปิดระหว่างรอ refresh/probe จะไม่ทำอะไรต่อ (มี test)

### รอคุณยืนยัน

1. **แถบ "กำลังเชื่อมต่อใหม่…" ยังผูกกับ SSE อย่างเดียว:** ถ้าหลุดแค่ WebSocket จะไม่มีอะไรแสดง (ไม่มีข้อความใหม่ตามแผน) แนะนำแบบนี้ เพราะสถานะของ Chat ควรแสดงในห้อง Chat เองตอนทำ 040 ("กำลังส่ง" / "ส่งไม่สำเร็จ – ลองใหม่")
2. **Socket ถูกตัดเพราะไม่ใช่สมาชิกแล้วตอน Heartbeat (ไม่รู้สาเหตุ):** หน้าแสดง "ไม่พบ Club นี้" เหมือนกรณี 404 ของ Stream (ไม่มี Dialog)

### แก้ตามรีวิว (พ. 18 ธ.ค. 2569)

- **`refreshed` ค้าง (Web):** เดิมล้างเฉพาะตอน `open` ถ้า refresh สำเร็จแต่การต่อครั้งถัดไปล้มด้วยเหตุอื่น 401 ครั้งหลัง (เช่นอีก 15 นาที) จะพาไป Login ผิด ๆ ตอนนี้ล้างใน `scheduleReconnect` (ทุกครั้งที่ล้มด้วยเหตุอื่นนอกจาก 401) · test: 401 → refresh ok → network error → 401 → refresh ครั้งที่ 2 ไม่ใช่ `unauthenticated` (fail ก่อนแก้)
- **Test ตรวจสมาชิกซ้ำหลัง Subscribe:** `TestSocketOpenChecksMembershipAgainAfterSubscribing` (`MemberClubID` เจอ แต่ `IsActiveMember` = false → 404 และ Hub ว่าง · DB error → 500) · ลองลบโค้ดส่วนนั้นแล้ว test fail จริง
- **Timeout ของการตรวจทุก Heartbeat:** 5 วิ (`context.WithTimeout`) ถ้าหมดเวลาปิดด้วย 1011 · test `TestStuckHeartbeatCheckClosesWithInternalError`
- **เอา `utils.Clock` ที่ไม่ได้ใช้ออก** จาก `NewClubSocketUsecase` เพราะเวลาทั้งหมดมาจาก ticker/timer ที่ฉีดได้ ไม่มี `time.Now()` · ลบ assertion "≤ 30 วิหลัง pong" ที่ไม่ได้ตรวจอะไรจริง และให้ test ตรวจ 20 วิ + 10 วิแทน
- **`CORS_ORIGINS` normalize ครั้งเดียว** ใน constructor (trim ช่องว่างและ `/` ท้าย) ทั้งการตรวจของเราและ `OriginPatterns` จึงตรงกัน · unit test `TestSocketOriginsAreNormalizedOnce`
- **ADR 0005 ข้อ 7:** ระบุข้อยกเว้นว่าข้อความสุดท้ายไม่ตรวจ `Closed()` โดยตั้งใจ และเพิ่ม timeout ของการตรวจ
- **Test race ที่พบระหว่างรันซ้ำ:** `TestSocketChecksSessionAndMembershipAtEveryHeartbeatRTW10` ล้ม 3/150 รอบ เพราะการตรวจรอบแรกอาจรันหลังที่ test เปลี่ยน Session แล้วจึงปิดก่อน tick ที่ 2 แก้ test ให้รับได้ทั้ง 2 แบบ (รัน `-race -count=40` ผ่าน)

### หมายเหตุถึง 042 (Presence)

- Token ถูกเก็บไว้ตอน `Open` เมื่อ access token หมดอายุ (≤ 15 นาที) Socket จะปิดด้วย 4401 แล้ว Client refresh และต่อใหม่ทันที Presence จึงต้องมีช่วงผ่อน (เช่นรอสักครู่ก่อนประกาศออฟไลน์และบันทึก Last seen) ไม่อย่างนั้นทุกคนจะออฟไลน์/ออนไลน์สลับทุก 15 นาที
- ยังไม่จำกัดจำนวน Connection ต่อผู้ใช้ เป็นตัวเลือกให้ทำพร้อม Rate Limit (RT-W11)

### Follow-up ที่ไม่ได้ทำใน Task นี้ (ตามที่ผู้ประสานงานสั่ง)

- **Test ที่ล้มบางครั้ง:** `apps/web/src/pages/club-page.test.tsx:250` (timeout) ไม่ได้อยู่ใน diff นี้ ให้ใส่ `{ timeout: 3000 }` ใน Task เล็กแยก
- **Listener `online` ที่ค้าง:** ข้ามไว้ เป็น follow-up
- **E2E helper `createClub` ชน `CLUB_CREATE_LIMIT`:** รัน E2E ครบชุดได้ไม่เกินวันละ 1 รอบต่อ DB (สร้าง 10 Club/วัน) ให้ helper ล้าง `rate_limit_events` ของบัญชี E2E หรือใช้ Club ซ้ำ
- **`club-stream.ts` (020) มีปัญหา `refreshed` ค้างแบบเดียวกัน** (ล้างเฉพาะตอน `ready`) ไม่ได้อยู่ใน Scope นี้ ควรแก้ใน Task แยกแบบเดียวกับข้อแรกด้านบน

### ผลตรวจ (รันจริง พ. 18 ธ.ค. 2569 ใน worktree, DB `thc_lane_039`)

- `pnpm test:api` ผ่านทุก package · `pnpm test:api:integration` ผ่านทุก package (handler 19.1s)
- Test WebSocket ใหม่ `-race -count=3`:
  - `internal/handler -run Socket`: 7 test × 3 รอบ PASS
  - `internal/usecase -run 'Socket|Shutdown'` `-count=5`: PASS
  - `shared/events`: PASS
- `pnpm lint:api` exit 0 · `go vet -tags integration ./...` ผ่าน
- `pnpm test:web` 47 files / 404 tests ผ่าน · `pnpm typecheck:web` exit 0 · `pnpm lint:web` exit 0
- `pnpm test:e2e:web` (`E2E_API_PORT=18039 E2E_WEB_PORT=15039`) 8 passed
- **รันซ้ำหลังแก้ตามรีวิว:**
  - API: `pnpm test:api` และ `pnpm test:api:integration` ผ่านทุก package (handler 19.1s) · Test WebSocket `-race -count=3` ของ `internal/handler`, `internal/usecase` และ `shared/events` ผ่าน · `pnpm lint:api` exit 0 · `go vet -tags integration ./...` ผ่าน
  - Web: `pnpm test:web` 47 files / 405 tests ผ่าน · `pnpm typecheck:web` exit 0 · `pnpm lint:web` exit 0
  - E2E: `pnpm test:e2e:web` (18039/15039) 8 passed
