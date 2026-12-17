---
id: 025
title: รายชื่อสมาชิกในหน้าตั้งค่า และ Owner ลบสมาชิก (พร้อมตัวเลือกรีเซ็ตลิงก์)
feature: membership
kind: story
covers: [US-5.2]
status: done
week: 3
estimate: 0.5d
risk: medium
depends_on: [024]
branch: feat/membership-remove-member
prd: [US-5.2, US-4.2, BR-M6, PRD-10, PRD-Q1]
---

## เป้าหมาย

Owner เห็นรายชื่อสมาชิกทั้งหมดในหน้าตั้งค่า Club และลบสมาชิกคนใดก็ได้หลังกดยืนยัน โดยรีเซ็ต Invite Link ไปพร้อมกันได้ ผลลัพธ์ด้านข้อมูลและสิทธิ์เหมือนการออกเอง (024)

## Scope

- [x] API รายชื่อสมาชิก active (ชื่อ, รูป, role, วันที่เข้าร่วมครั้งล่าสุด) สำหรับหน้าตั้งค่า (Owner) พร้อม `.Doc(...)`
- [x] API `DELETE /api/clubs/:clubId/members/:userId` (Owner เท่านั้น) รับ `resetInvite`: ตั้ง `left_at` และรีเซ็ตลิงก์ใน transaction เดียวกัน · ลบตัวเองไม่ได้ (PRD 10) · Member ได้ 403 · คนนอก 404 · ลบคนที่ไม่ได้เป็นสมาชิกแล้ว 404
- [x] ใช้กฎหลังออกของ 024 ซ้ำ (404 ทุก API, ไม่ถูกนับใน Progress, ข้อมูลเดิมอยู่) ไม่เขียนแยก
- [x] UI ส่วน "สมาชิก X/30" ในหน้าตั้งค่าตาม `club-settings.dc.html`: รายชื่อพร้อม "เข้าร่วม จ. 2 พ.ย. 2569", Owner มีป้าย "👑 Owner" และไม่มีปุ่มลบ, ปุ่ม "ลบออก" → Dialog ยืนยันพร้อม Checkbox "รีเซ็ต Invite Link ด้วย" **ที่ติ๊กไว้เป็นค่าเริ่มต้น** และบรรทัดอธิบายว่าคนที่ถูกลบยังใช้ลิงก์เดิมกลับมาได้ถ้าไม่รีเซ็ต และลิงก์เดิมที่ส่งให้คนอื่นจะใช้ไม่ได้ด้วยถ้ารีเซ็ต (AC4, PRD Q1)
- [x] หลังลบ: รายชื่อ, จำนวนสมาชิก และการ์ด Invite Link (ถ้ารีเซ็ต) อัปเดต + Toast "ลบ {ชื่อ} ออกจาก Club แล้ว" (เดิมร่างไว้ "บันทึกแล้ว")

## Acceptance Criteria

- [x] US-5.2 AC1, AC2 (ส่วนข้อมูลและสิทธิ์; Real-time ใน 020), AC4 · BR-M6 · PRD 10 (ลบสมาชิก: Owner เท่านั้น ยกเว้นตัวเอง)
- [x] เลือกรีเซ็ตลิงก์ → ลิงก์เดิมใช้ไม่ได้ทันที (US-4.2 AC1) · ไม่เลือก → คนที่ถูกลบกลับเข้ามาด้วยลิงก์เดิมได้
- [x] หน้าที่เปิดค้างของคนที่ถูกลบไม่ได้ข้อมูลใหม่: request ถัดไปได้ 404 แล้วแสดงหน้า "ไม่พบ Club นี้" ที่มีอยู่

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [x] Owner ลบ Member ได้ · Owner ลบตัวเองไม่ได้ · Member ลบคนอื่นไม่ได้ (403) · คนนอก 404
- [x] ลบพร้อม `resetInvite` → token เปลี่ยนใน transaction เดียวกัน · ไม่เลือก → token เดิม
- [x] คนที่ถูกลบเรียก API ของ Club → 404
- [x] Web: Owner ไม่มีปุ่มลบตัวเอง, Dialog และ Checkbox ติ๊กไว้ตั้งต้น, รายชื่อหายหลังลบ

## นอก Scope

- Activity "X ถูกลบออกจาก Club" (022) · ตัดสิทธิ์แบบ Real-time และ `member.removed` (020) · ส่วน Chat ของ E5 (F10)
- บล็อกคนที่ถูกลบไม่ให้กลับเข้ามา (PRD Q1 ปิดแล้ว: ใช้รีเซ็ตลิงก์แทน)
- รายชื่อสมาชิกสำหรับ Member ทั่วไป (เห็นในการ์ดวันนี้ของ 015 อยู่แล้ว)

## Notes

- **ทำก่อน SSE ต่อจาก 016 (ผู้ใช้ตัดสิน อา. 13 ธ.ค. 2569)** · Real-time ของ Task นี้ย้ายไป 020 และ Activity ย้ายไป 022
- **พฤติกรรมชั่วคราวจนกว่าจะมี SSE (020):** หน้าที่เปิดค้างของคนที่ถูกลบจะรู้ตอน request ถัดไป (API 404 → หน้า "ไม่พบ Club นี้" ที่มีอยู่) และไม่มีข้อมูลรั่ว
- **ตัดสินแล้ว (ผู้ใช้, อา. 13 ธ.ค. 2569):** Checkbox "รีเซ็ต Invite Link ด้วย" ติ๊กไว้เป็นค่าเริ่มต้น พร้อมบรรทัดอธิบายว่าลิงก์เดิมที่ส่งให้คนอื่นจะใช้ไม่ได้ด้วย

### แผน (ก่อนลงมือ, จ. 14 ธ.ค. 2569)

1. ต่อโมดูล `membership` ของ 024: `MembershipRepository` เพิ่ม `ListActive` (join users), `FindActive` (หาแถว active จาก public id ของผู้ใช้) และ `Remove` (ตั้ง `left_at` + เปลี่ยน `invite_token` ถ้าขอ ใน `db.InTx` เดียว) ใช้เงื่อนไข `left_at IS NULL AND role = 'member'` แบบเดียวกับ `Leave`
2. `MembershipUsecase.ListMembers` (สมาชิก active ทุกคนเรียกได้, คนนอก 404) และ `Remove` (Owner เท่านั้น: Member 403 `CLUB_OWNER_ONLY`, คนนอก 404, ลบตัวเอง/Owner 403, คนที่ไม่ใช่สมาชิกแล้ว 404 `MEMBER_NOT_FOUND`) คืน Club ฉบับใหม่ให้หน้าตั้งค่าอัปเดตจำนวนสมาชิกและลิงก์
3. Route: `GET /api/clubs/:clubId/members` และ `DELETE /api/clubs/:clubId/members/:userId?resetInvite=true|false` พร้อม `.Doc(...)` · รูปโปรไฟล์ใช้ Presigned URL แบบเดียวกับโปรไฟล์ · วันที่เข้าร่วมส่งเป็น `joinedOn` "YYYY-MM-DD" ตามเวลาไทยจาก Server
4. การตัดสิทธิ์ใช้ของ 024 ทั้งหมด (`FindForMember` กรอง `left_at`) ไม่เขียนแยก ไม่แตะโค้ด Progress (015 กรอง `left_at IS NULL` เอง)
5. Web (`features/clubs`): ส่วน "👥 สมาชิก X/30" ในหน้าตั้งค่า, ปุ่ม "ลบออก" → Dialog ตาม `error-and-special-states.dc.html` (Checkbox "🔄 รีเซ็ต Invite Link ด้วย" ติ๊กตั้งต้น [C #38]) → อัปเดต cache ของ Club + รายชื่อ, Toast "บันทึกแล้ว"
6. Test ก่อนโค้ด: usecase (fake), repository + HTTP integration (transaction ของ resetInvite, คนที่ถูกลบได้ 404, กลับเข้าด้วยลิงก์เดิมได้ถ้าไม่รีเซ็ต), web (ไม่มีปุ่มลบตัวเอง, Checkbox ติ๊กตั้งต้น, รายชื่อหายหลังลบ)

### บันทึกการทำ (feat/membership-remove-member)

**ตัดสินใจทางเทคนิค**

- ต่อโมดูล `membership` ของ 024: `MembershipRepository` เพิ่ม `ListActive` (Owner ก่อน แล้วเรียงตามเวลาเข้าร่วมล่าสุด), `FindActive` และ `Remove` (`Leave` + เปลี่ยน `invite_token` ใน `db.InTx` เดียว ถ้าไม่มีแถวให้ลบ token ไม่เปลี่ยน) ไม่มี migration
- การตัดสิทธิ์และการไม่ถูกนับใช้ของ 024 ทั้งหมด (`FindForMember` และ `left_at IS NULL`) ไม่เขียนแยก และไม่แตะโค้ด Progress
- `GET /api/clubs/:clubId/members`: สมาชิก active **ทุกคน**เรียกได้ (ไม่จำกัดแค่ Owner) เพราะ PRD 10 ให้สมาชิกเห็นสถานะของ Club อยู่แล้ว คนนอก 404 · UI ใช้แค่ในหน้าตั้งค่าของ Owner · `joinedOn` เป็น "YYYY-MM-DD" ตามเวลาไทยจาก Server (BR-T) · `avatarUrl` เป็น Presigned URL อายุ 15 นาทีแบบเดียวกับโปรไฟล์ (membership usecase จึงรับ `storage.Storage` เพิ่ม)
- `DELETE /api/clubs/:clubId/members/:userId?resetInvite=true|false` ใช้ query แทน body (DELETE ไม่มี body) ค่าอื่นนอกจาก `true` = ไม่รีเซ็ต · ตอบ Club ฉบับใหม่ (จำนวนสมาชิกและลิงก์ใหม่)
- Error: Member → 403 `CLUB_OWNER_ONLY` · คนนอก → 404 `CLUB_NOT_FOUND` · ลบตัวเอง/Owner → 403 `CLUB_CANNOT_REMOVE_OWNER` "ลบเจ้าของ Club ออกไม่ได้" · คนที่ไม่ได้เป็นสมาชิก (หรือเพิ่งออกไป) → 404 `MEMBER_NOT_FOUND` "ไม่พบสมาชิกคนนี้ใน Club"
- Merge develop (015) และรีวิว: ใช้ `composeModel.Member` ของ 015 เป็นแบบเดียวของสมาชิก (ลบ `ClubMemberSummary`) · `ListActive` ใช้รูปแถวเดียวกับ `progressRepository.ActiveMembers` แต่เรียง Owner ก่อนในเมธอดของเราเอง (ไม่แตะลำดับของ Progress) · `ClubMemberResponse` ฝัง `responseForm.MemberResponse` ของ 015 (`id`, `displayName`, `avatarUrl`, `isMe`) แล้วเพิ่ม `role`, `joinedOn` JSON จึงใช้ `id` แทน `userId` · path ยังเป็น `:userId` · คีย์ Progress ของ 015 คือ `["progress","club",id]` จึงถูก invalidate หลังลบสมาชิกตามที่ตั้งใจ
- Web (`features/clubs`): `club-members.tsx` (ส่วน "👥 สมาชิก X/30" ในหน้าตั้งค่า ต่อจากการ์ด Invite Link) และ `remove-member-dialog.tsx` · หลังลบ: ใส่ Club ที่ได้กลับลง cache (การ์ด Invite Link และจำนวนสมาชิกอัปเดตทันที), เอาแถวออกจากรายชื่อ, invalidate ทุก query ที่ key มี club id (เช่น `["progress","club",id]` ของ 015) และรายการ Club · ถ้าได้ `MEMBER_NOT_FOUND` แสดงข้อความใน Dialog และโหลดรายชื่อใหม่ · Dialog ปิดไม่ได้ระหว่างกำลังลบ (`busy` ของ 024) · หลังลบสำเร็จ focus ไปที่หัวข้อ "👥 สมาชิก" เพราะปุ่มของแถวนั้นหายไปแล้ว
- ปุ่ม "ลบออก" มี accessible name "ลบออก {ชื่อ}" ซึ่งขึ้นต้นด้วยข้อความที่มองเห็น (WCAG 2.5.3) · ปิด Dialog แล้วถ้าแถวนั้นหายไป (ลบสำเร็จ หรือ `MEMBER_NOT_FOUND` แล้วรายชื่อโหลดใหม่) focus ไปที่หัวข้อ "👥 สมาชิก" แทนที่จะหลุดไปที่หน้า
- `Remove` อ่าน Club ใหม่หลัง commit: ถ้าตอนอ่านล้มจะได้ 500 ทั้งที่ลบสำเร็จแล้ว ลองใหม่จะได้ `MEMBER_NOT_FOUND` และรายชื่อโหลดใหม่ (มี comment ในโค้ด)
- Race ของ Join กับ Reset/Remove (Join ตรวจ token นอก transaction) แยกไปที่ Task 031 ไม่แก้ใน Branch นี้
- ปุ่ม "ลบออก" ใช้ Button `secondary` แต่งสีแดงอ่อนตาม Mockup แทนการเพิ่ม variant ใหม่ใน `src/components/button.tsx`
- คนที่ถูกลบซึ่งเปิดหน้าค้างไว้: request ถัดไปได้ 404 → หน้า "ไม่พบ Club นี้" เดิม (พฤติกรรมเดียวกับ 024 ทดสอบไว้แล้วใน 024)

**รอผู้ใช้ยืนยัน (ใช้ตัวเลือกที่แนะนำตามกติกาคืนวันที่ 14 ธ.ค.)**

- ข้อความ Dialog ตาม `error-and-special-states.dc.html` (develop): หัว "ลบ {ชื่อ} ออกจาก Club?" · "{ชื่อ}จะถูกตัดออกจาก Club ทันที ส่วน Check-in และข้อความเดิมยังอยู่ให้สมาชิกที่เหลือเห็น" · Checkbox "🔄 รีเซ็ต Invite Link ด้วย" (ติ๊กตั้งต้น [C #38]) · "ถ้าไม่รีเซ็ต {ชื่อ}ยังใช้ลิงก์เดิมกลับเข้ามาได้ · ถ้ารีเซ็ต ลิงก์เดิมที่ส่งให้คนอื่นไว้จะใช้ไม่ได้ด้วย" · ปุ่ม "ยกเลิก" / "ลบออก"
- Toast หลังลบ "ลบ {ชื่อ} ออกจาก Club แล้ว" (บอกชัดกว่า "บันทึกแล้ว" ในร่าง Task)
- รายชื่อเรียง Owner ก่อน แล้วตามวันที่เข้าร่วมล่าสุด (Mockup ไม่ได้เรียงชัดเจน) · ชื่อตัวเองมี "(คุณ)" ตาม Mockup
- รายชื่อยาวได้ถึง 30 แถวโดยหน้าตั้งค่าเลื่อนทั้งหน้า (Mockup มีกล่องเลื่อนในตัวคู่กับการ์ด Invite Link ในจอกว้าง) ยังไม่ได้ทำเลย์เอาต์สองคอลัมน์

**ผลตรวจ (worktree, จ. 14 ธ.ค. 2569)**

- `pnpm test:api` 8 package ok · `pnpm lint:api` exit 0
- `pnpm test:api:integration` 9 package ok (รวม `TestRemoveMemberEndToEnd`, `TestRemoveAndInviteResetHappenTogether`)
- `pnpm test:web` 23 files / 143 tests passed · `pnpm typecheck:web` exit 0 · `pnpm lint:web` exit 0
- Smoke `:8098`: รายชื่อ (Owner ก่อน, `joinedOn` ตามเวลาไทย) · Member ลบ → 403 `CLUB_OWNER_ONLY` · Owner ลบพร้อมรีเซ็ต → สมาชิกเหลือ 2 และ token ใหม่ · คนที่ถูกลบ GET Club → 404 · ลิงก์เดิม → `INVITE_INVALID` · `/docs/openapi.json` มีทั้งสอง route (`resetInvite` เป็น query)
- Self-check ตาม `frontend-review`: ไม่มีข้อ blocking · แก้เรื่อง focus หายหลังลบแล้ว

**วิธีลอง**

1. `pnpm dev:api` + `pnpm dev:web` · A สร้าง Club · B และ C เข้าร่วมด้วย Invite Link
2. A เปิด ⚙️ ตั้งค่า Club → ส่วน "👥 สมาชิก 3/30": A อยู่บนสุด "(คุณ)" "👑 Owner" ไม่มีปุ่มลบ · B, C มี "เข้าร่วม …" และปุ่ม "ลบออก"
3. กด "ลบออก" ที่ B → Dialog, Checkbox ติ๊กอยู่ → "ลบออก" → Toast "ลบ B ออกจาก Club แล้ว", B หายจากรายชื่อ, จำนวนเป็น 2/30, ลิงก์ในการ์ด Invite Link เปลี่ยน
4. B เปิด Club อีกครั้ง → "ไม่พบ Club นี้" · ลิงก์เดิมขึ้น "ลิงก์นี้ใช้ไม่ได้…" · ลิงก์ใหม่เข้าได้
5. ลบ C โดยเอาติ๊กออก → ลิงก์ไม่เปลี่ยน และ C กลับเข้าด้วยลิงก์เดิมได้
