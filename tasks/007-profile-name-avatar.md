---
id: 007
title: "Profile: Display Name และรูป (ต่อ Storage ครั้งแรก)"
feature: profile
kind: story
covers: [US-2.1]
status: done
week: 1
estimate: 1d
risk: medium
depends_on: [001, 006]
branch: feat/profile-name-avatar
prd: [US-2.1, BR-L, ADR-0001]
---

## เป้าหมาย

ผู้ใช้แก้ชื่อและอัปโหลดรูปโปรไฟล์ได้ และได้ `third-party/storage` ที่ F6 Check-in จะใช้ต่อ

## Scope

- [x] `third-party/storage` (interface + implem) ด้วย `aws-sdk-go-v2`: Upload, Delete และ Presign GET
- [x] ตรวจชนิดไฟล์จากเนื้อหาจริง ลบ EXIF และย่อเป็นสี่เหลี่ยมจัตุรัสไม่เกิน 256×256 px
- [x] API แก้ชื่อ, อัปโหลด, เปลี่ยน และลบรูป (ลบ Object เดิมทิ้ง)
- [x] Rate Limit อัปโหลดรูป Profile 10 ครั้งต่อชั่วโมงต่อคน (BR-L)
- [x] หน้าโปรไฟล์ และ Avatar ใช้รูปจริงเมื่อมี
- [ ] (ค้าง: ต้องใช้บัญชี AWS ของผู้ใช้) สมัคร AWS แล้วตั้งค่าตาม ADR 0001 (Budget Alert, IAM User, Bucket แบบ Private, Lifecycle Rule) และรัน Smoke Test กับ S3 จริง 1 รอบ

## Acceptance Criteria

- [x] US-2.1 AC1–AC7 (AC8 ได้มาเองเพราะชื่อและรูปอ่านจาก User ตอนแสดงผล)
- [x] URL ของรูปเป็น Presigned อายุสั้น และเปิดตรงจาก Bucket ไม่ได้

## Test ที่ต้องมี

- [x] Unit: ไฟล์ `.jpg` ที่เนื้อในไม่ใช่รูปถูกปฏิเสธ, ขนาด 2 MB ผ่าน แต่เกินจากนั้นไม่ผ่าน, ชื่อที่มีช่องว่างหัวท้ายถูกตัด และชื่อที่เป็น Emoji นับความยาวถูก
- [x] Unit (Mock Storage): เปลี่ยนรูปแล้ว Object เดิมถูกลบ
- [x] Integration กับ S3-compatible server (`gofakes3` แทน MinIO ดู ADR 0002): Upload, Presign และ Delete ทำงานจริง

## นอก Scope

- รูป Check-in (F6)

## Notes

- เป็น Third-party ตามที่หัวหน้ากำหนด ให้เก็บหลักฐาน Smoke Test กับ S3 จริงไว้ที่นี่

**แผน:** Test ก่อน → `utils.ProcessAvatar` (ตรวจชนิดจากเนื้อไฟล์, ≤ 2 MB, crop สี่เหลี่ยม ≤ 256 px, encode ใหม่เป็น JPEG เพื่อลบ EXIF) → `third-party/storage` ด้วย `aws-sdk-go-v2` → `ProfileUsecase` (ชื่อ, อัปโหลด/เปลี่ยน/ลบรูป, จำกัด 10 ครั้งต่อชั่วโมง) → endpoint `PATCH /api/profile`, `PUT`/`DELETE /api/profile/avatar` และใส่ `avatarUrl` ใน user ทุก response → หน้าโปรไฟล์ฝั่ง Web

**ผลตรวจ (พ. 2 ธ.ค. 2569):**

- **TDD:** image 6 test และ profile usecase 7 test เขียนก่อน → stub → fail ทั้งหมด → เขียนโค้ด → ผ่าน
- `pnpm test:api:integration` → handler, repository, usecase, utils, third-party/storage ผ่านทั้งหมด รวม Test ครบวงจรผ่าน HTTP: สมัคร → อัปโหลด PNG 500×300 → ได้ presigned URL อายุ 900 วินาที → ดึงรูปได้ JPEG 256×256 → `/me` มี `avatarUrl` → ไฟล์ `.jpg` ปลอมได้ `400 AVATAR_TYPE` → ลบรูปแล้ว URL เดิมได้ 404 · `/api/profile` ไม่ Login ได้ 401
- `pnpm lint:api` ผ่าน · `pnpm test:web` → 10 files, **50 passed** · `typecheck:web`, `lint:web`, `build` ผ่าน

**การตัดสินใจระหว่างทำ:**

- เก็บรูปเป็น JPEG เสมอ (quality 85) เพราะการ encode ใหม่จากพิกเซลตัด metadata ทั้งหมดรวมถึง GPS ส่วนรูปโปร่งใสจะถูกเติมพื้นขาว
- Object key: `avatars/<user public ID>/<ULID>.jpg` ทุกครั้งที่เปลี่ยนรูปจะได้ key ใหม่ ทำให้ cache ฝั่ง browser ไม่ค้าง
- ลำดับแบบ "ทั้งหมดหรือไม่มีเลย": Put รูปใหม่ → อัปเดต DB → ลบรูปเก่า ถ้า DB ล้มเหลวจะลบรูปใหม่ทิ้ง ถ้าลบรูปเก่าไม่สำเร็จจะ log เป็น orphan (ไว้ทำ cleanup job ทีหลัง)
- ตาราง `rate_limit_events` เป็นตารางกลาง ไว้ใช้ซ้ำกับการสร้าง Club (008) และอัปโหลดรูป Check-in การนับรวมทุกครั้งที่พยายามอัปโหลด รวมครั้งที่ไฟล์ไม่ผ่าน
- Presigned URL อายุ 15 นาที และสร้างใหม่ทุกครั้งที่ตอบ user (ADR 0001)
- หน้า Web ตรวจชนิดและขนาดไฟล์ก่อนส่ง เพื่อให้ผู้ใช้รู้เร็ว แต่ Server ยังตรวจจากเนื้อไฟล์จริงอีกรอบ

**ค้างอยู่ (ต้องให้ผู้ใช้ทำหรือตัดสินใจ):**

- **Storage สำหรับรันแอปตอน Dev:** ดู [ADR 0002](../docs/technical-decisions/0002-dev-object-storage.md) ตอนนี้อัปโหลดรูปผ่านแอปที่รันบนเครื่องจะได้ 500 แต่ test ผ่านครบ
- **Smoke test กับ AWS S3 จริง** (หลักฐาน Third-party ที่หัวหน้าต้องการ): ต้องใช้บัญชี AWS ของผู้ใช้ ตั้ง Budget Alert, IAM User, Bucket แบบ Private และ Lifecycle Rule แล้วใส่ค่าใน `.env` จากนั้นรัน upload 1 รอบ และลองเปิด URL ที่ไม่ได้ presign ว่าได้ 403

**จุดที่ควรรีวิว:** `apps/api/internal/usecase/profile.implem.go` (ลำดับ Put → DB → Delete), `apps/api/shared/utils/image.go`, `apps/api/third-party/storage/storage.implem.go`
