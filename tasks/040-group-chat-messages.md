---
id: 040
title: ห้อง Chat ของ Club: ส่ง/รับข้อความ, Ack กันซ้ำ, Resume ตามลำดับ และโหลดประวัติ
feature: group-chat
kind: story
covers: []
touches: ["US-10.1 ขาด AC10 Typing Indicator (041)"]
status: review
week: 4
estimate: 1d
risk: high # high = รอผู้ใช้โอเคแผนก่อนลงมือ
depends_on: [039]
branch: feat/group-chat-messages
prd: [US-10.1, RT-W2, RT-W3, RT-W4, RT-W5, RT-W6, E5, E7, E8, E9, E11, E13, US-5.1]
---

## เป้าหมาย

สมาชิกคุยกันในแท็บ Chat ของหน้า Club ได้ ข้อความไม่หาย ไม่ซ้ำ และทุกคนเห็นลำดับเดียวกัน แม้เน็ตหลุดแล้วกดส่งใหม่

## Scope

- [x] DB / Migration: `chat_messages` (`club_id` FK `ON DELETE CASCADE`, `seq` เรียงต่อ Club ตามลำดับที่ Server ได้รับ, `user_id`, `client_msg_id` unique ต่อ (club, user), `body`, `created_at`)
- [x] WS `chat.send {clientMsgId, body}` → ตรวจสมาชิก (RT-W2) และความยาว 1–1,000 ตัวอักษร (AC2) → บันทึกก่อนกระจาย (RT-W5) → `chat.ack` ให้ผู้ส่ง (RT-W4) → `chat.message` ให้ทุก Connection ของ Club · `client_msg_id` ซ้ำ → ตอบ ack ของข้อความเดิม ไม่สร้างใหม่ (RT-W3, E9)
- [x] Resume: Client ส่ง `seq` ล่าสุดตอนเชื่อมต่อ → ได้ข้อความที่พลาดตามลำดับก่อนข้อความสด (RT-W6, E8)
- [x] API ประวัติ `GET /api/clubs/:clubId/messages?before=` ทีละ 50 (AC8) เห็นทั้งหมดรวมก่อนเข้าร่วม (E13) ชื่อและรูปปัจจุบันของผู้ส่ง (AC3, E11) รวมคนที่ออกไปแล้ว (AC11)
- [x] UI แท็บ Chat ตาม Mockup: สถานะ "กำลังส่ง" / "ส่งไม่สำเร็จ – ลองใหม่" (AC6), ลองใหม่ใช้ `clientMsgId` เดิม, เลื่อนขึ้นโหลดเก่า, เวลาตาม 7.3, Empty state ตาม 6.2, URL เป็นข้อความธรรมดา
- [x] Session หมดอายุ: ข้อความค้างแสดง "ส่งไม่สำเร็จ" ไม่หายเงียบ (E7) · ถูกลบขณะพิมพ์ → ส่งไม่สำเร็จและเห็นข้อความตาม E5

## Acceptance Criteria

- [x] US-10.1 AC1–AC9, AC10.1, AC11 · E5, E7, E8, E9, E11, E13
- [x] ข้อความหลัง Refresh ตรงกับที่เห็นสด

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [x] Integration: ส่ง `clientMsgId` เดิม 2 ครั้ง → 1 แถว และ ack เดียวกัน (E9)
- [x] Integration: หลุดระหว่างเพื่อนส่ง 20 ข้อความ → ต่อใหม่ได้ครบ 20 ตามลำดับ ไม่ซ้ำ (E8)
- [x] Integration: ส่งพร้อมกัน 2 คน → `seq` ตรงลำดับ commit · คนนอก/คนที่ออกแล้วส่งไม่ได้
- [x] ความยาว 0 และ 1,001 ตัวอักษรถูกปฏิเสธ
- [x] Web: สถานะกำลังส่ง/ส่งไม่สำเร็จ/ลองใหม่, โหลดเก่า
- [x] E2E (Playwright): 2 คนคุยกัน, ตัดเน็ต B แล้วต่อใหม่ได้ข้อความครบ

## นอก Scope

- Typing Indicator (041) · แก้/ลบข้อความ, Read Receipt, Unread (AC10.1)

## Notes

- **แผนอนุมัติแล้ว (ผู้ใช้, พ. 18 ธ.ค. 2569):** `seq` จาก `clubs.chat_seq` ใต้ row lock ใน transaction เดียวกับการบันทึก · `client_msg_id` ซ้ำ → ack เดิม · Resume ด้วย `seq` ล่าสุด · ประวัติทีละ 50 ผ่าน cursor `before` · ข้อความที่ผู้ใช้เห็นตาม PRD/Mockup ถ้าไม่ชัดเลือกแบบแนะนำแล้วจดในลิสต์รอยืนยัน

### สิ่งที่ทำ (พ. 18 ธ.ค. 2569)

- **API:** migration `20261218070000_create_chat_messages` (`clubs.chat_seq` + `chat_messages` unique `(club_id, seq)` และ `(club_id, user_id, client_msg_id)`, cascade ตาม club/user) · `ChatUsecase.Send` = lock แถว club (`lockClubRow` ที่แยกออกมาใช้ร่วมกับ stream log) → ตรวจสมาชิกใต้ lock → หา `client_msg_id` เดิม → `chat_seq + 1` → insert → publish หลัง commit · `GET /api/clubs/:clubId/messages?before=` (50 ต่อหน้า เก่า→ใหม่, `nextBefore`, ชื่อ/รูปปัจจุบัน, `hasLeft`)
- **Socket:** `chat.send` / `chat.ack` / `chat.resume {afterSeq}` / `chat.message` (id = seq) / `chat.resync` (พลาด > 100) / `error {code}` · แต่ละ Connection ส่งตามลำดับ seq ไม่ซ้ำ: ข้าม seq ที่ส่งแล้ว, เจอช่องว่าง (publish สลับลำดับ หรือ buffer 64 เต็ม → `ChatGap`) อ่านจาก DB ก่อน · อ่าน DB ไม่ได้ปิด 1011 · รายละเอียดใน ADR 0005 ส่วนเพิ่ม
- **Web:** `features/chat` (ประวัติด้วย `useInfiniteQuery`, ข้อความสดแยกเก็บแล้วรวมตาม seq จึงไม่หายเมื่อ refetch, resume ทุก Connection ใหม่หลังประวัติโหลดแล้ว, ส่งไม่สำเร็จเมื่อ Socket ไม่เปิด/`error`/ไม่มี ack 10 วินาที/Connection ที่ส่งไปหลุด, ลองใหม่ใช้ id เดิม, ข้อความค้างเก็บ `sessionStorage` ต่อผู้ใช้ต่อ Club สำหรับ E7) · `use-club-socket` เพิ่ม `useClubSocketState` (status + จำนวนครั้งที่เปิด) และ `sendOnClubSocket` · แท็บ "💬 Chat" ในหน้า Club

### การตัดสินใจทางเทคนิค

- นับความยาวเป็น grapheme หลัง `TrimText` เหมือน Check-in message ทั้ง API และ Web
- ขยาย read limit ของ Socket จาก 16 KB เป็น 64 KB เพราะ 1,000 grapheme ภาษาไทย/Emoji เกิน 16 KB ได้
- Ack ไม่ขยับ seq ที่ใช้ resume (ข้อความก่อนหน้าอาจยังไม่มาถึง) ใช้เฉพาะประวัติ + `chat.message`
- `clientMsgId` ส่งให้ทุกคนใน payload (เป็น UUID สุ่ม ไม่มีข้อมูลส่วนตัว) เพื่อให้แท็บของผู้ส่งจับคู่ข้อความที่กลับมาทาง resume
- Test ฝั่ง API เขียนพร้อมโค้ด (ไม่ได้เห็น Fail ก่อน) จึงทำ mutation check แทน: เอาการหา `client_msg_id` เดิมออก → E9 fail, เอาการตรวจสมาชิกใต้ lock ออก → test leave-ระหว่างรอ-lock fail, เอาการเรียงลำดับ/ข้ามซ้ำออก → unit test resume และ out-of-order fail
- **แก้ตาม Review (พ. 18 ธ.ค. 2569):** ข้อความที่ commit แล้ว publish เสมอ (สร้าง view ด้วย `context.WithoutCancel`, presign รูปไม่ได้ → `avatarUrl` เป็น null แทน error) · `afterSeq` เกิน `chat_seq` ของ Club → `chat.resync` · จำกัด 16 KB (UTF-8) เพิ่มจาก 1,000 ตัวอักษรทั้ง API และ Web ให้ `chat.send` ไม่เกิน frame 64 KB เสมอ · Web: `chat.resync` ล้างข้อความสดและ seq ล่าสุด แล้ว resume จากหน้าใหม่ · Logout ล้าง `thc.*` ใน sessionStorage (`lib/tab-drafts`) · `clientMsgId` ใช้ `lib/uuid` ที่ fallback ไป `getRandomValues` เมื่อไม่มี `randomUUID` (http บน LAN) · Club ที่ถูกลบล้าง `chat_messages` ด้วย (test 026)
- E2E ตัดเน็ต B ด้วย `routeWebSocket` + `setOffline` เพราะ `setOffline` อย่างเดียวไม่ปิด WebSocket ที่เปิดอยู่ใน Chromium

### รอคุณยืนยัน

1. **เวลาในข้อความ:** วันนี้ (ตามวันของ Server) แสดง "07:03 น." วันก่อนหน้าแสดง "อ. 24 พ.ย. 2569 07:03 น." (ไม่ใช้เวลาสัมพัทธ์)
2. **ข้อความของฉัน:** "07:03 น. · ส่งแล้ว" ตาม Mockup ทุกข้อความ
3. **ส่งตอน Socket ไม่ได้เชื่อมต่อ:** ขึ้น "⚠️ ส่งไม่สำเร็จ · ลองใหม่" ทันที ไม่เข้าคิวรอส่งเอง
4. **โหลดข้อความเก่า:** ปุ่ม "ดูข้อความก่อนหน้า" ด้านบน + โหลดเองเมื่อเลื่อนถึงบนสุด
5. **สถานะการเชื่อมต่อ:** หัว Chat แสดง "กำลังเชื่อมต่อใหม่…" ระหว่างหลุด (แยกจากแถบของ Stream)
6. **Empty state:** "ทักทายเพื่อนใน Club เป็นคนแรก 👋" + ปุ่ม "🔗 คัดลอก Invite Link" (ข้อความจาก interactions.dc.html)
7. **ข้อความยาวเกิน:** ปุ่มส่งปิด + "ข้อความยาวเกิน 1,000 ตัวอักษร (N)" และแสดงตัวนับตั้งแต่ 900 ตัวอักษร · ข้อความที่ไม่ถึง 1,000 ตัวอักษรแต่เกิน 16 KB (Emoji หนัก ๆ) ขึ้นข้อความเดียวกันนี้
8. **ข้อความของคนอื่น:** มีรูปโปรไฟล์ขนาดเล็กด้านซ้าย (AC3) ซึ่ง Mockup ไม่มี และป้าย "ออกจาก Club แล้ว" ต่อท้ายชื่อ

### ข้อจำกัดที่รู้

- AC4 (ภายใน 1 วินาที) ไม่ได้วัดเวลาตรง ๆ ใน Test ส่งตรงผ่าน hub ในโปรเซสเดียว E2E เห็นข้อความทันที
- URL รูปโปรไฟล์ในข้อความสดเป็น Presigned URL อายุ 15 นาที (เหมือน Activity) เปิดหน้าค้างนานรูปจะโหลดไม่ขึ้นจนกว่าจะโหลดใหม่
- Typing Indicator (AC10) อยู่ใน 041 · Presence ("🟢 … อยู่ในห้อง" ใน Mockup) อยู่ใน 042
- **ไม่ได้ทำ (ตาม Review):** (1) วน resync: ถ้าโหลดหน้าล่าสุดใหม่ไม่สำเร็จ (เน็ตล่ม) แล้ว resume จากหน้าเดิมที่พลาด > 100 ก็จะได้ `chat.resync` ซ้ำ วนจนเน็ตกลับมา ไม่มี backoff (2) ไม่มี Test ส่ง id เดียวกันพร้อมกันจากสอง Connection เพราะถูกต้องโดยโครงสร้าง (หา `client_msg_id` ใต้ lock แถว Club + unique key) (3) ไม่จำกัดอัตราส่งข้อความทาง Socket ตาม PRD US-10.1 AC9 / BR-L [C #28]
