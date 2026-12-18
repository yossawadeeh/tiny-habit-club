# ADR 0005: Real-time ในโปรเซสเดียว: SSE + WebSocket ของ Club

- **สถานะ:** Accepted
- **วันที่:** พ. 18 ธ.ค. 2569
- **เกี่ยวข้องกับ:** [ADR 0001](0001-tech-stack.md) ข้อ Real-time, [ADR 0003](0003-adopt-go-banana.md), Task 020, 049, 039 (ต่อด้วย 040–042), PRD Section 12, RT-S1–RT-S7, RT-W1–RT-W13, E5, E7, E12, E17

## บริบท

PRD Section 12 แยก Real-time เป็น 2 ช่อง: **SSE** สำหรับกระจายการเปลี่ยนแปลงของ Club (F9, Task 020) และ **WebSocket** สำหรับ Chat และ Presence (F10, F11) ทั้งสองต้องตรวจสิทธิ์เหมือนกัน และถูกตัดทันทีเมื่อสิทธิ์หาย Task 020 และ 049 ทำฝั่ง SSE ไปแล้ว Task 039 ต้องวางท่อ WebSocket ให้ 040–042 ใช้ต่อ

MVP รันบน Server เดียว (PRD Section 7 Scale) จึงยังไม่ต้องมี Broker ภายนอก

`banana list` (พ. 18 ธ.ค. 2569) ไม่มี template สำหรับ WebSocket หรือ event bus

## การตัดสินใจ

1. **ทุกอย่างอยู่ในโปรเซส API เดียว** มี Hub 2 ตัวใน [`apps/api/shared/events`](../../apps/api/shared/events):
   - `ClubStreamHub` (SSE, Task 020) กระจายเหตุการณ์ที่บันทึกใน `club_stream_events` และรองรับ Resume
   - `ClubSocketHub` (WebSocket, Task 039) เก็บ Connection ต่อ Club ต่อแท็บ (E17) Chat (040) และ Presence (042) ต่อยอดจาก Hub นี้

   ทั้งสองฟัง **event ชุดเดียวกัน** ที่ usecase publish หลัง commit:
   - `SessionRevocations` / `SessionsRevoked`: Logout, เปลี่ยนรหัส
   - `ClubAccess` / `MembershipRevoked` (`left` | `removed`): ออก, ถูกลบ (Task 049)
   - `ClubAccess` / `ClubDeleted`: Club ถูกลบ

   usecase จึงไม่ต้องรู้ว่ามีกี่ช่องทาง และเพิ่มช่องทางใหม่ได้โดยไม่แก้ usecase เดิม Subscription ของ Hub บอกเหตุผลที่ถูกปิดผ่าน `Cause()` ตาม type ของ event ข้างบน และ `CloseAll` ตอน Shutdown (WebSocket ใช้ `ServerStopping`)

2. **Library:** `github.com/coder/websocket` เพราะใช้ `context` ตรง ๆ, เขียนจากหลาย goroutine ได้ปลอดภัย และมี `Ping(ctx)` ที่รอ pong ให้

3. **เปิด Connection:** `GET /api/clubs/:clubId/ws` ตรวจทุกอย่าง **ก่อน Upgrade** และตอบเป็น JSON error ปกติ:

   | ตรวจ | ไม่ผ่าน |
   |---|---|
   | Session จาก cookie (middleware เดียวกับทุก route) | 401 · ต้องตั้งรหัสใหม่ 403 `PASSWORD_CHANGE_REQUIRED` |
   | `Origin` ต้องเป็น Host เดียวกัน หรืออยู่ใน `CORS_ORIGINS` (กัน Cross-Site WebSocket Hijacking เพราะ cookie ติดไปเอง) | 403 `ORIGIN_NOT_ALLOWED` |
   | สมาชิก active (E12, RT-W1) | 404 `CLUB_NOT_FOUND` แบบเดียวกับ Club ที่ไม่มีอยู่ |

   หลัง Subscribe เข้า Hub จะตรวจสมาชิกซ้ำอีกครั้ง (แบบเดียวกับ 049) เพราะการเสียสิทธิ์ที่เกิดระหว่างตรวจครั้งแรกกับ Subscribe จะไม่มีใครแจ้ง

   Browser อ่านไม่ได้ว่า Upgrade ถูกปฏิเสธเพราะอะไร ถ้าปิดก่อน `open` ตัวเชื่อมฝั่ง Web จึงส่ง **GET ธรรมดาไปที่ URL เดิม** ซึ่งผ่านการตรวจชุดเดียวกัน แล้วได้ 401 / 403 / 404 หรือ 426 (ผ่านทุกข้อ แต่ไม่ใช่ WebSocket)

4. **รูปแบบข้อความ:** JSON text frame `{ "type", "id", "payload" }` ทั้งสองทาง
   - `type` บอกว่าเป็นข้อความอะไร
   - `id` คือ ID ที่ Client สร้างเองบนข้อความของตัวเอง (RT-W3) แล้ว Server ส่งกลับในคำตอบ หรือเป็น ID ของสิ่งที่บันทึกไว้ (040)
   - `payload` เป็นข้อมูลตาม `type`

   Task 039 มี `ping` → `pong` (id เดิม), `error` (`payload.code`), `access.revoked` (`payload.reason`) และ `club.deleted` ชื่อสองตัวหลังตรงกับ SSE ส่วน 040–042 เพิ่ม `type` ของตัวเอง

5. **Heartbeat สองทาง (RT-W7):**
   - **Server → Client:** WebSocket ping ทุก 20 วินาที ถ้าไม่ได้ pong ภายใน 10 วินาที (รวมไม่เกิน 30 วินาทีหลังสัญญาณสุดท้าย) จะตัดทิ้งโดยไม่ทำ close handshake ตั้งได้ด้วย `WS_HEARTBEAT` (Test ใช้ค่าสั้น และ unit test ใช้ ticker/timer ปลอม)
   - **Client → Server:** Browser มองไม่เห็น ping ของ Server ตัวเชื่อมจึงส่ง `{"type":"ping"}` ทุก 20 วินาที ถ้าไม่ได้รับอะไรจาก Server ภายใน 10 วินาทีหลังส่ง ping (รวมไม่เกิน 30 วินาทีหลังสัญญาณสุดท้าย) จะตัดแล้วต่อใหม่ ตัวจับเวลาเริ่มตอนส่ง ping ไม่ใช่นับจากข้อความล่าสุด เพราะแท็บที่ถูกซ่อนจะถูก Browser หน่วง timer จนอาจตัด Connection ที่ยังดีอยู่
   - **ทุก Heartbeat ตรวจ Session และสมาชิกซ้ำ** เพราะ CLI รีเซ็ตรหัสของ 043 รันคนละโปรเซส จึง publish `SessionsRevoked` ไม่ได้ และ access token หมดอายุใน 15 นาที

6. **Close code:** 44xx เลียนแบบ HTTP status ของการปฏิเสธแบบเดียวกันก่อน Upgrade

   | Code | ความหมาย | Client ทำอะไร |
   |---|---|---|
   | 4401 | Session ใช้ไม่ได้แล้ว (Logout, เปลี่ยนรหัส, รีเซ็ตโดยผู้ดูแล, token หมดอายุ) | ต่ออายุ Session แล้วต่อใหม่ทันที ถ้าต่ออายุไม่ได้ไปหน้า Login (RT-W10, E7) |
   | 4403 | ต้องตั้งรหัสใหม่ | หยุด |
   | 4404 | ไม่ได้เป็นสมาชิกแล้ว หรือ Club ถูกลบ (ถ้า Server รู้เหตุผล จะส่ง `access.revoked` / `club.deleted` มาก่อน) | หยุด และไม่ต่อใหม่ (RT-W9) |
   | 1001 | Server กำลังปิด | ต่อใหม่ตาม Backoff |
   | 1011 | ตรวจไม่สำเร็จ (DB) | ต่อใหม่ตาม Backoff |

7. **ความปลอดภัยของ Goroutine:**
   - เขียนผ่านจุดเดียว ซึ่งตรวจ `Closed()` ก่อนทุกครั้ง คนที่ถูกตัดสิทธิ์จึงได้แค่ข้อความสุดท้าย
   - **ข้อยกเว้นที่ตั้งใจ:** ข้อความสุดท้าย `access.revoked` / `club.deleted` ไม่ตรวจ `Closed()` เพราะส่งหลัง subscription ปิดเสมอ (เป็นเหตุผลของการปิด) เหมือน `ended()` ของ SSE
   - การตรวจ Session และสมาชิกในแต่ละ Heartbeat มี timeout 5 วินาที ถ้า DB ช้าจะปิดด้วย 1011 จึงไม่ค้าง loop ที่ต้องรับการตัดสิทธิ์ด้วย
   - ทุกการเขียนมี deadline 10 วินาที
   - goroutine อ่านและ Heartbeat ถูกรอให้จบก่อน `Run` คืนค่า
   - `Subscribe` หลัง `CloseAll` ได้ subscription ที่ปิดแล้วทันที
   - ตอน Shutdown worker ปิดทุก WebSocket (1001) และรอจนปิดเสร็จ **ก่อน** HTTP server หยุด เพราะ Connection ที่ถูก Hijack ไม่อยู่ใน graceful shutdown ของ `net/http`

## ข้อกำหนดต่อ Proxy ตอน Deploy (Task 048)

- ส่งต่อ `Upgrade` / `Connection: upgrade` ของ `/api/clubs/*/ws` (เช่น Nginx `proxy_http_version 1.1` และ `proxy_set_header Upgrade $http_upgrade` และ `Connection "upgrade"`)
- คง `Host` เดิมไว้ หรือใส่ Origin ของเว็บใน `CORS_ORIGINS` ไม่อย่างนั้นการตรวจ Origin จะปฏิเสธ
- Idle / read timeout ต้องมากกว่า 30 วินาที (Heartbeat ทุก 20 วินาที) และ SSE ต้องไม่ถูก buffer (`X-Accel-Buffering: no` ของ 020)
- ใช้ Server เดียว ถ้าในอนาคตมีหลาย instance ต้องเปลี่ยน bus ใน `shared/events` เป็น Broker กลาง (เช่น Postgres `LISTEN/NOTIFY` หรือ Redis) และเขียน ADR ใหม่
- Dev: Vite proxy เปิด `ws: true` และ `changeOrigin: false`

## ผลที่ตามมา

- Logout หรือถูกตัดสิทธิ์ปิดได้ทันที ส่วนการเปลี่ยนแปลงจากนอกโปรเซส (CLI ของ 043) จะมีผลภายใน 1 Heartbeat (20 วินาที)
- เมื่อ access token หมดอายุ (15 นาที) Connection จะปิดด้วย 4401 แล้ว Client ต่อใหม่หลัง Refresh เป็นเรื่องปกติ ไม่ใช่ Error Chat (040) ต้องรับข้อความที่พลาดช่วงนี้ตาม RT-W6
- หน้า Club เปิด 2 Connection (SSE + WebSocket) ต่อแท็บ

## ส่วนเพิ่ม: Chat บน WebSocket (Task 040, พ. 18 ธ.ค. 2569)

เพิ่มต่อท้ายตามข้อ 4 ("040–042 เพิ่ม `type` ของตัวเอง") ไม่ได้เปลี่ยนการตัดสินใจข้างบน

1. **บันทึกก่อนแล้วจึงกระจาย (RT-W5):** `chat_messages.seq` นับต่อ Club จาก `clubs.chat_seq` ซึ่งเพิ่มใต้ row lock ของ `clubs` (lock เดียวกับที่ทุกการเขียนของ Club ใช้) ใน transaction เดียวกับการ insert ลำดับ `seq` จึงเป็นลำดับ commit และสมาชิกทุกคนเห็นลำดับเดียวกัน (AC5) ตรวจสมาชิกซ้ำใต้ lock (RT-W2 แบบเดียวกับ Task 052) คนที่ออกแล้วได้ `CLUB_NOT_FOUND` และไม่มีอะไรถูกเขียน publish ไปที่ `ClubSocketHub.PublishChat` หลัง commit เท่านั้น
2. **กันซ้ำ (RT-W3, E9):** `client_msg_id` ที่ Client สร้าง unique ต่อ (club, user) ส่งซ้ำได้ ack ของข้อความเดิมและไม่ publish ใหม่
3. **ข้อความ** (`{type, id, payload}` ตามข้อ 4):

   | type | ทาง | id | payload |
   |---|---|---|---|
   | `chat.resume` | Client → Server | – | `{afterSeq}` seq ล่าสุดที่ Client มี (0 = ไม่มี) |
   | `chat.send` | Client → Server | id ของ Client (1–64 ตัว `A–Z a–z 0–9 - _`) | `{body}` 1–1,000 ตัวอักษร (grapheme) หลังตัดช่องว่าง และไม่เกิน 16 KB (UTF-8) |
   | `chat.ack` | Server → ผู้ส่ง | id เดิม | ข้อความที่บันทึกแล้ว |
   | `chat.message` | Server → ทุก Connection ของ Club รวมผู้ส่ง | `seq` | ข้อความ (รูปเดียวกับ API ประวัติ) |
   | `chat.resync` | Server → Client | – | `{}` พลาดเกิน 100 ข้อความ หรือ `afterSeq` เกิน seq ล่าสุดของ Club ให้ทิ้งข้อความสด โหลดประวัติหน้าล่าสุดแล้ว resume จากหน้านั้น |
   | `error` | Server → ผู้ส่ง | id เดิม | `{code}`: `CHAT_MESSAGE_LENGTH`, `CHAT_MESSAGE_ID_INVALID`, `CLUB_NOT_FOUND`, `INTERNAL`, `BAD_MESSAGE` |

4. **Resume (RT-W6, E8):** Connection ไม่ส่ง Chat จนกว่าจะได้ `chat.resume` แล้วส่งข้อความหลัง `afterSeq` จาก DB ตามลำดับ ต่อด้วยข้อความสด แต่ละ Connection จำ `lastSent` ข้อความสดที่ `seq` ≤ `lastSent` ถูกข้าม ถ้ามีช่องว่าง (publish ของคนละ commit มาสลับกัน หรือ buffer 64 ข้อความต่อ Connection เต็มแล้วได้สัญญาณ `ChatGap`) จะอ่านส่วนที่ขาดจาก DB ก่อน เพราะข้อความก่อนหน้าต้อง commit ก่อนเสมอ (lock) ผู้ส่งที่ช้าจึงไม่ทำให้คนส่งรอ อ่าน DB ไม่สำเร็จปิดด้วย 1011 แล้ว Client resume ใหม่
5. **Web:** โหลดประวัติก่อน แล้วทุกครั้งที่ Connection เปิดใหม่ส่ง `chat.resume` ด้วย seq ล่าสุดที่ได้รับตามลำดับ (ประวัติ + `chat.message`; ack ไม่นับ เพราะข้อความก่อนหน้าอาจยังมาไม่ถึง) ข้อความของฉันแสดง "กำลังส่ง…" จนได้ ack ถ้า Socket ไม่เปิด, ได้ `error`, ไม่มี ack ใน 10 วินาที หรือ Connection ที่ส่งไปหลุด จะเป็น "ส่งไม่สำเร็จ · ลองใหม่" ซึ่งส่งซ้ำด้วย id เดิม ข้อความที่ Server บันทึกไปแล้วจะกลับมาทาง resume และเลิกแสดงว่าไม่สำเร็จ ข้อความที่ยังไม่ได้ส่งเก็บใน `sessionStorage` เพื่อไม่ให้หายเมื่อ Session หมดแล้วต้องไปหน้า Login (E7)
6. **ขนาด:** อ่านข้อความจาก Client ได้ไม่เกิน 64 KB ต่อข้อความ (เดิม 16 KB) เพราะ 1,000 grapheme ที่เป็นภาษาไทยมีวรรณยุกต์หรือ Emoji หลายตัวรวมกันอาจเกิน 16 KB ข้อความที่ยาวกว่านั้นทำให้ Connection ปิด (1009) ตัวข้อความจึงจำกัด 16 KB (UTF-8) ทั้ง API และ Web ให้ `chat.send` ไม่ถึง 64 KB เสมอ

## ส่วนเพิ่ม: Presence บน WebSocket (Task 042, พ. 18 ธ.ค. 2569)

เพิ่มต่อท้ายตามข้อ 4 เช่นเดียวกับ Chat ไม่ได้เปลี่ยนการตัดสินใจข้างบน

1. **นับตามผู้ใช้ (RT-W8, E17):** `ClubSocketHub` นับ Connection ต่อ (club, user) ใต้ lock เดียวกับที่ใช้ Subscribe/ปิด ออนไลน์เมื่อมีอย่างน้อย 1 · นับเฉพาะหลัง Upgrade สำเร็จ (`Present()` ตอนเริ่ม `Run`) GET ธรรมดาที่ Client ใช้ probe (426) หรือ `Open` ที่ถูกปฏิเสธจึงไม่ทำให้ใครออนไลน์และไม่เขียน Last seen · Connection เก่าของสมาชิกที่ถูกตัดออกแล้วเข้าร่วมใหม่ไม่กระทบ Presence ใหม่ (Subscription จำ Presence ที่ตัวเองถูกนับไว้) (`shared/events/club_presence.go`) ทุกการเปลี่ยนสถานะได้ `Version` เรียงต่อ Club แล้วส่งเข้าคิวของทุก Connection ของ Club แบบไม่รอ (buffer 64 ถ้าเต็มได้สัญญาณ `PresenceGap` แล้วส่ง snapshot ใหม่)
2. **ช่วงผ่อน 10 วินาที (`PresenceGrace`):** Connection สุดท้ายปิดแบบปกติ (ปิดแท็บ, Refresh, 4401 ทุก ~15 นาทีเพราะ access token หมดอายุ, Logout) ยังนับว่าออนไลน์อีก 10 วินาที ต่อกลับมาทันก็ไม่มีอะไรเปลี่ยน (ไม่มีจุดกะพริบ และ Last seen ไม่ขยับ) ถ้าไม่กลับมาจึงออฟไลน์ โดย Last seen = เวลาที่ Connection สุดท้ายปิด (RT-W13) · **Connection ที่ไม่ตอบ ping** (เงียบมาแล้ว ≤ 30 วินาที) หรือ**เขียนไม่ทันใน 10 วินาที** (ปลายทางไม่อ่านแล้ว) ออฟไลน์ทันทีไม่มีช่วงผ่อน จึงยังอยู่ใน 30 วินาทีตาม RT-W7 / AC3 · timer ฉีดได้ (`SetPresenceTiming`) และเวลาใช้ `utils.Clock`
3. **สิทธิ์หาย (RT-W9):** ออก, ถูกลบ, Club ถูกลบ หรือ Heartbeat พบว่าไม่ใช่สมาชิก → ลบออกจาก Presence ทันที (ยกเลิกช่วงผ่อนที่ค้างอยู่ด้วย) ส่ง `presence.offline` ที่ `lastSeenAt: null` และ**ไม่บันทึก Last seen** · การเขียนยังกรอง `left_at IS NULL` อีกชั้น
4. **บันทึก Last seen:** คอลัมน์ `club_members.last_seen_at` บนแถวสมาชิกที่ active (ไม่มีตารางใหม่ เข้าร่วมใหม่เริ่มจาก NULL) Hub เรียก callback ใต้ lock ซึ่งแค่เริ่ม goroutine เขียน DB (ไม่มี DB call ใต้ lock ของ Hub) · UPDATE มีเงื่อนไข `last_seen_at < ?` เขียนสลับลำดับได้โดยค่าไม่ถอยหลัง
5. **Shutdown (ตั้งใจ):** `CloseAll` บันทึก Last seen ของทุกคนที่ยังออนไลน์ = เวลาที่ปิด Server (คนที่อยู่ในช่วงผ่อน = เวลาที่ Connection สุดท้ายปิด) โดยไม่แจ้งใคร (ทุก Connection กำลังปิดด้วย 1001) แล้ว `Shutdown` รอการเขียนจนเสร็จ ถ้า Client ต่อกลับมาหลัง Restart ก็ออนไลน์ใหม่ตามปกติ timer ที่ยิงหลัง `CloseAll` ไม่ทำอะไร
6. **ข้อความ** (`{type, id, payload}` ตามข้อ 4):

   | type | ทาง | payload |
   |---|---|---|
   | `presence.sync` | Client → Server | – ส่งทุกครั้งที่ Connection เปิด (แบบเดียวกับ `chat.resume`: ไม่มีข้อความ Presence ก่อนขอ) |
   | `presence.snapshot` | Server → Client | `{members: [{memberId, online, lastSeenAt}]}` สมาชิก active ทั้งหมดจาก DB, ออนไลน์ตาม Hub, Last seen = ค่าที่ใหม่กว่าระหว่าง Hub กับ DB (การเขียนอาจยังไม่เสร็จ) |
   | `presence.online` | Server → Client | `{memberId}` |
   | `presence.offline` | Server → Client | `{memberId, lastSeenAt}` · `lastSeenAt: null` = ไม่ได้เป็นสมาชิกแล้ว ให้ตัดออก |

   **ลำดับ:** Connection Subscribe ก่อน (ตอน `Open`) แล้วจึงถ่าย snapshot ซึ่งบันทึก `Version` ไว้ การเปลี่ยนที่ `Version` ≤ ของ snapshot ถูกข้าม จึงไม่พลาดและไม่ซ้ำ (หลักเดียวกับ resume ของ Chat) · อ่าน DB ไม่ได้ปิดด้วย 1011
7. **Web:** `src/hooks/use-club-presence.ts` (`useClubPresenceSync` บนหน้า Club ส่ง `presence.sync` ทุก Connection ใหม่, `useClubPresence` ให้ Feature อ่าน) ระหว่างต่อใหม่คงสถานะเดิมไว้จน snapshot ใหม่มา

## ส่วนเพิ่ม: Typing บน WebSocket (Task 041, พ. 18 ธ.ค. 2569)

เพิ่มต่อท้ายตามข้อ 4 เช่นเดียวกับ Chat และ Presence ไม่ได้เปลี่ยนการตัดสินใจข้างบน

1. **ชั่วคราวล้วน (RT-W12):** ไม่เขียน DB, ไม่มี `seq`, ไม่ replay ตอน `chat.resume` และไม่อยู่ในประวัติ Connection ที่เปิดทีหลังไม่รู้ว่าใครกำลังพิมพ์ เพราะ Hub ไม่เก็บอะไรนอกจากเวลาที่ปล่อยครั้งล่าสุดของแต่ละคน (`shared/events/club_typing.go`)
2. **ข้อความ** (`{type, id, payload}` ตามข้อ 4):

   | type | ทาง | payload |
   |---|---|---|
   | `chat.typing` | Client → Server | ไม่มี (ไม่มี id ไม่มีคำตอบ) |
   | `chat.typing` | Server → Client | `{memberId}` ส่งให้ทุก Connection ของ Club **ยกเว้นของคนที่พิมพ์เอง** (รวมแท็บอื่นของเขา) `memberId` ใส่โดย Server ไม่เคยรับจาก Client |

3. **จำกัดความถี่ที่ Server:** ปล่อยต่อไปได้ไม่เกิน 1 ครั้งต่อ `TypingInterval` (3 วินาที) ต่อสมาชิกต่อ Club รวมทุกแท็บ นับจากครั้งที่ปล่อยออกไป ตัวที่ถี่เกินถูกทิ้งเงียบ ๆ **ก่อน**ตรวจสมาชิก จึงส่งถี่ไม่ทำให้อ่าน DB ถี่ตาม ส่วนการนับโควตาทำ**หลัง**ตรวจสมาชิกผ่าน (ใน `PublishTyping` แบบอะตอมมิก) คนที่ออกไปแล้วหรือ DB ล่มจึงไม่เผาโควตา เวลาใช้ `utils.Clock` ของ Hub ส่งข้อความ Chat สำเร็จแล้วล้างตัวนับของคนนั้น (พิมพ์ข้อความใหม่ต่อได้ทันที) ตัวนับถูกลบเมื่อ Club ไม่มี Connection, สมาชิกถูกตัดสิทธิ์ หรือ Club ถูกลบ และตัดรายการที่หมดช่วงแล้วทุกครั้งที่เพิ่ม จึงไม่เกินจำนวนสมาชิกที่พิมพ์อยู่
4. **ตรวจสิทธิ์ซ้ำทุกครั้ง:** ทุก `chat.typing` ที่ผ่านตัวจำกัดเรียก `IsActiveMember` (นอก lock ของ Hub) ไม่ใช่สมาชิกหรืออ่าน DB ไม่ได้ = ทิ้งและไม่แจ้งใคร (การปิด Connection เป็นหน้าที่ของ revocation และ Heartbeat) เขียนผ่านจุดเดียวที่ตรวจ `Closed()` ก่อนทุกครั้ง คนที่ถูกตัดสิทธิ์จึงไม่ได้ typing อีก ช่องรับของแต่ละ Connection มี buffer 16 เต็มแล้วทิ้ง ไม่มี gap เพราะไม่มีอะไรต้องตามให้ทัน และผู้ส่งไม่ถูกรอ
5. **Web:** `features/chat/hooks/use-chat-typing.ts` ผู้พิมพ์แสดง 5 วินาที (`TYPING_EXPIRE_MS`) หลัง `chat.typing` ล่าสุดของเขา หายทันทีเมื่อ `chat.message` ของเขามาถึง (และไม่รับ `chat.typing` จากเขาภายใน 1.5 วินาทีหลังข้อความ เพราะคนละช่องอาจมาสลับลำดับ), เมื่อ Presence ของเขาเปลี่ยนจากออนไลน์เป็นไม่ออนไลน์ หรือเมื่อ Socket ไม่ได้เปิดอยู่ ฝั่งส่งส่ง `chat.typing` ได้ไม่เกิน 1 ครั้งต่อ 3.2 วินาที (`TYPING_SEND_MS` เผื่อไว้เกิน 3 วินาทีของ Server เพื่อไม่ให้ครั้งที่สองถูกทิ้งเพราะเวลาเหลื่อม) เฉพาะเมื่อช่องพิมพ์ไม่ว่างและ Socket เปิดอยู่ ตัวจับเวลาล้างตอน unmount ชื่อมาจาก progress query ของหน้า Club (ส่งผ่าน `members`) ไม่รู้ชื่อให้แสดง "มีคนกำลังพิมพ์…" จุดสามจุดไม่มีแอนิเมชัน จึงไม่มีอะไรต้องปิดตาม `prefers-reduced-motion`
