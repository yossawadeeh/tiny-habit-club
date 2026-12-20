---
id: 071
title: ขีดจำกัดขนาดไฟล์รูปที่อัปโหลดทุกที่เป็น 10 MB
feature: check-in
kind: story
covers: []
touches: ["US-6.1", "US-2.1"]
status: review
week: 6
estimate: 0.5d
risk: medium
depends_on: [007, 013]
branch: feat/upload-limit-10mb
prd: [US-2.1 AC5, US-6.1 AC1.2, E15]
---

## เป้าหมาย

ผู้ใช้ขอให้รูปโปรไฟล์ (เดิม 2 MB) และรูป Check-in (เดิม 5 MB) รับไฟล์ได้ถึง 10 MB เท่ากันทุกที่ ([C #71]) โดยต้องไม่ลดความปลอดภัย: ตรวจชนิดจากเนื้อหา, ตรวจจำนวนพิกเซลก่อนเปิดรูป, ลบ EXIF/GPS, Check-in พร้อมรูปสำเร็จทั้งหมดหรือไม่สำเร็จเลย

## Scope

- [x] Docs: [C #71], PRD F2 AC5 และ US-6.1 AC1.2, Mockup 2 ไฟล์
- [x] API: ค่าเดียว `utils.MaxImageBytes` (+ `ImageTooLargeMessage`) ใช้กับ `ProcessAvatar`, `ProcessCheckInPhoto`, `MaxBytesReader` ของทั้งสอง handler, ข้อความ `AVATAR_TOO_LARGE`/`PHOTO_TOO_LARGE` และคำอธิบาย `.Doc`
- [x] API: `ReadTimeout` 30 → 60 วินาที
- [x] Web: ค่าเดียวใน `src/lib/image-upload.ts` ใช้กับตัวตรวจรูปโปรไฟล์, ตัวเลือกรูป Check-in, คำใบ้ใต้ช่องรูปโปรไฟล์ และ timeout ของ request

## Acceptance Criteria

- [x] US-2.1 AC5: รูปโปรไฟล์ขนาดไม่เกิน 10 MB ผ่าน เกินแล้วขึ้น "ไฟล์ต้องมีขนาดไม่เกิน 10 MB" และไม่บันทึกอะไร
- [x] US-6.1 AC1.2: รูป Check-in ขนาดไม่เกิน 10 MB ผ่าน เกินแล้วขึ้นข้อความเดียวกัน ยังไม่ได้ Check-in
- [x] รูปที่ละเอียดเกิน 25 ล้านพิกเซลถูกปฏิเสธก่อนเปิดรูป แม้ไฟล์จะไม่ถึง 10 MB
- [x] ไม่มีตัวเลข MB เก่า (2 / 5) เหลือที่ไหนในโค้ดและเอกสารปัจจุบัน

## Test ที่ต้องมี

- [x] Go unit: รูปโปรไฟล์และรูป Check-in ขนาด 10 MB พอดีผ่าน, 10 MB + 1 ไบต์ไม่ผ่าน, ข้อความไทยมี "10 MB", 25 MP ผ่านแต่เกินไม่ผ่านและไม่เปิดรูป
- [x] Go integration (handler): ส่ง multipart ขนาด 10 MB ผ่าน และเกิน 10 MB ถูกปฏิเสธด้วย 400 + ข้อความใหม่ ทั้งรูปโปรไฟล์และรูป Check-in, ไม่มี Check-in/ไฟล์ค้าง
- [x] Go: คำอธิบาย `.Doc` ของทั้งสอง route ตรงกับค่าคงที่
- [x] Web unit: ตัวตรวจที่ 10 MB และ 10 MB + 1 ไบต์ (โปรไฟล์และ Check-in), คำใบ้
- [x] E2E: อัปโหลดรูป PNG สุ่มสัญญาณขนาด ~9 MB เป็นรูปโปรไฟล์และรูป Check-in สำเร็จ, ไฟล์เกิน 10 MB ขึ้นข้อความไทยและไม่บันทึก

## นอก Scope

- เปลี่ยนขนาดที่เก็บ (256 px / 1,280 px) หรือเพดาน 30 รูป/วัน, 10 ครั้ง/ชั่วโมง
- แปลง HEIC ใน Browser: ไม่มีโค้ดแปลง (ใช้ `accept` ให้ iOS ส่ง JPEG มาให้ ตาม Task 013)

## Notes

**รูปที่อัปโหลดได้ในระบบมีสองแห่งเท่านั้น:** รูปโปรไฟล์ (`PUT /api/profile/avatar`) และรูป Check-in (`POST /api/files`) ไม่มี Club photo, Chat รูป หรือ Emoji ที่อัปโหลดเป็นไฟล์ (ค้น `FormFile`, `FormData`, `type="file"` แล้ว)

**ที่แก้ (ค่าเดียวต่อฝั่ง):**

- API: `shared/utils/image.go` `MaxImageBytes = 10 << 20` (แทน `MaxAvatarBytes`, `MaxCheckInPhotoBytes`), `MaxImageMB`, `ImageTooLargeMessage` · ใช้ใน `ProcessAvatar`, `ProcessCheckInPhoto`, `profile.handler.go` และ `file.handler.go` (`MaxBytesReader` = ขีดจำกัด + `multipartOverhead` 64 KB, `LimitReader` = ขีดจำกัด + 1), `ErrAvatarTooLarge`, `ErrPhotoTooLarge` · `.Doc` ใน `profile.router.go`, `file.router.go` เป็น literal (ใส่ในแท็ก struct ไม่ได้) จึงมี test `routers/upload_docs_test.go` ตรวจว่าตรงกับค่าคงที่
- Web: `src/lib/image-upload.ts` (`IMAGE_MAX_MB`, `IMAGE_MAX_BYTES`, `IMAGE_TOO_LARGE_MESSAGE`, `IMAGE_UPLOAD_TIMEOUT_MS`, `isImageTooLarge`) ใน `src/lib` ตามกติกา Feature แยกกัน (auth กับ checkins ไม่ import กัน) · ใช้ใน `validateAvatarFile`, `usePhotoAttachment`, คำใบ้ใน `profile-form.tsx` และ timeout ของ `uploadAvatar` / `uploadCheckInPhoto` (เดิม 30 / 60 วินาที ตอนนี้ 90 วินาทีทั้งคู่) · ลบ `AVATAR_MAX_BYTES`, `MAX_PHOTO_BYTES`
- Docs: [C #71], PRD F2 AC5 และ US-6.1 AC1.2 (เพิ่มเพดาน 25 ล้านพิกเซลที่ใช้อยู่แล้วเข้า PRD), Mockup `profile.dc.html` และ `check-in-states.dc.html` · ไม่มี ADR ไหนระบุตัวเลข 2/5 MB จึงไม่แก้ ADR · Task เก่า (007, 013) และ `docs/archive` ยังมีเลขเก่าในฐานะประวัติ ไม่แก้

**ความปลอดภัย (ไฟล์ใหญ่ขึ้นเสี่ยงขึ้น):**

- เพดานพิกเซลมีอยู่แล้วตั้งแต่ Task 013: `decodeImage` อ่าน `image.DecodeConfig` ก่อน ปฏิเสธเกิน **25 ล้านพิกเซล** (`PHOTO_DIMENSIONS` / `AVATAR_DIMENSIONS`) ก่อนเปิดรูปจริงและก่อนรับ slot, decode พร้อมกันไม่เกิน 2 งาน ไฟล์ 10 MB จึงไม่เปิดช่องใหม่ (PNG 20000×20000 ที่ไฟล์ ~9 MB ถูกปฏิเสธโดยไม่เปิดรูป เพิ่ม test) เลยคงเพดานเดิม ไม่เพิ่มเงื่อนไขด้านต่อด้าน (25 MP ครอบคลุมแล้ว) หน่วยความจำสูงสุดเท่าเดิม (~100 MB ต่อรูป × 2) เพราะขึ้นกับพิกเซล ไม่ใช่ไบต์
- ที่ไม่เปลี่ยน: ตรวจชนิดจากเนื้อหา, ย่อ 256 / 1,280 px, ลบ EXIF/GPS จากการ encode ใหม่, Check-in พร้อมรูปสำเร็จทั้งหมดหรือไม่สำเร็จเลย (รูปที่ถูกปฏิเสธไม่มีแถว `files`, ไม่มี Check-in), Presigned URL · MinIO/S3 เก็บเฉพาะรูปที่ encode ใหม่ (เล็ก) ขนาด Object จึงไม่เปลี่ยน
- Memory: Body สูงสุดต่อ Request ~10 MB ถูกอ่านเข้าหน่วยความจำ (`FormFile` เก็บไม่เกิน 32 MB ในแรม) ผู้ใช้ที่ผ่าน Login แล้วเท่านั้น และเพดาน 30 รูป/วัน, 10 ครั้ง/ชั่วโมง นับก่อนตรวจไฟล์
- **ReadTimeout** ของ Server ตั้งไว้ 30 วินาที (ตั้งตอน Task 013 สำหรับ 5 MB = ~1.3 Mbps ขั้นต่ำ) ไฟล์ 10 MB ที่ 30 วินาทีต้องการ ~2.7 Mbps ซึ่งมือถือสัญญาณอ่อนอาจไม่ถึง จึงเพิ่มเป็น **60 วินาที** (ขั้นต่ำ ~1.4 Mbps เท่าเดิม) ใน `httpserver.go` ไม่มี WriteTimeout (SSE/WebSocket) ไม่เปลี่ยน
- Browser: ไม่มีโค้ดแปลง HEIC หรือย่อรูปด้วย canvas ฝั่ง Client (ใช้ `accept` ให้ iOS ส่ง JPEG มา ตาม Task 013) จึงไม่มีจุดที่ไฟล์ 10 MB ทำให้หน้าจอค้าง ไฟล์ถูกส่งเป็น `FormData` ตรง ๆ

**ข้อสังเกต:** ถ้าส่ง Body ใหญ่กว่าขีดจำกัด + 64 KB มาก (ไม่ผ่านหน้าเว็บ เพราะ Browser ตรวจก่อน) `MaxBytesReader` ตัดแล้วตอบ 400 พร้อมปิด Connection ซึ่ง Proxy ของ Vite อาจรายงานเป็น 502 ก่อนเห็นคำตอบ (เกิดตอนรัน E2E ครั้งแรก) E2E จึงใช้ไฟล์ 10 MB + 1 ไบต์ฝั่ง Server และไฟล์ ~10.8 MB ฝั่ง Browser · `chat-launcher.test.tsx` "shows 99+ past 99" หมดเวลา 5 วินาทีเมื่อรันทั้งชุด (เกิดบน `develop` เดิมด้วย ไม่เกี่ยวกับงานนี้) ผ่านเมื่อรันไฟล์เดียว

**ผลทดสอบ:** `pnpm test:api` ผ่าน · `pnpm test:api:integration` ผ่านทั้ง 12 package · `pnpm lint:api` และ `go vet -tags integration` ผ่าน · `pnpm test:web` 732/733 (เหลือ test 99+ ข้างต้น) · `typecheck:web`, `lint:web` ผ่าน · `pnpm test:e2e:web` เต็มชุด 94 ผ่าน (รวม `upload-limit.spec.ts` 2 test: PNG สุ่ม ~8.7 MB เป็นรูปโปรไฟล์และรูป Check-in สำเร็จ, ~10.8 MB ขึ้นข้อความไทยและไม่บันทึก)

**วิธีลองเอง:** โปรไฟล์ (`/account/profile`) เลือกรูป 6–9 MB ต้องสำเร็จ และเห็นคำใบ้ "JPG, PNG, WebP ไม่เกิน 10 MB" · เลือกรูปเกิน 10 MB ต้องขึ้น "ไฟล์ต้องมีขนาดไม่เกิน 10 MB" · ในแผง Check-in เพิ่มรูป 6–9 MB แล้วกด Check-in ต้องสำเร็จและเห็นรูปใน Activity · รูปเกิน 10 MB ต้องขึ้นข้อความเดียวกัน ปุ่ม "ไม่ใส่รูป" / "เลือกรูปอื่น" ใช้ได้ และยังไม่มี Check-in
