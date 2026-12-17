---
id: 017
title: MinIO (build จาก source) สำหรับ Dev และ Integration test แทน gofakes3
feature: infrastructure
kind: chore
status: done
week: 2
estimate: 0.5d
risk: medium
depends_on: []
branch: chore/infra-minio-storage
prd: [ADR-0001, ADR-0002, BR-L]
---

## เป้าหมาย

รัน `docker compose up` แล้วได้ MinIO พร้อม Bucket แบบ Private ทำให้อัปโหลดรูปตอนรันแอปบนเครื่องได้ (ตอนนี้ได้ 500) และ Integration test ทดสอบกับ MinIO จริงแทน `gofakes3` ซึ่งไม่ตรวจสิทธิ์

## Scope

- [x] Dockerfile ที่ build `minio` และ `mc` จาก source แบบ pin version (image สำเร็จรูปของ MinIO pull ไม่ได้แล้ว ดู Notes ของ Task 001)
- [x] `docker-compose.yml`: Service `minio` (build จาก Dockerfile ข้างบน) พร้อม Volume และ Healthcheck
- [x] Service สร้าง Bucket ให้อัตโนมัติด้วย `mc` จาก image เดียวกัน โดย**ไม่เปิด Public**
- [x] `.env.example`: ตรวจค่า `STORAGE_*` และ `MINIO_*` ให้ตรงกับ Compose และแก้ Comment ที่ยังบอกว่า "pending"
- [x] Integration test (`-tags integration`) ต่อ MinIO จาก Compose เหมือนที่ต่อ Postgres
  - `third-party/storage/storage_test.go` → เปลี่ยนเป็น Integration test ที่ต่อ MinIO
  - `internal/handler/profile.integration_test.go` → เลิกใช้ `gofakes3`
- [x] ลบ `gofakes3` ออกจาก `go.mod` (`go mod tidy`)
- [x] อัปเดต ADR 0002 เป็น Accepted: เลือก MinIO แบบ build จาก source
- [x] อัปเดต `CLAUDE.md` (ตาราง Stack แถว Storage และ Comment ของ `docker compose up`) และ Notes ของ Task 001

## Acceptance Criteria

- [x] `docker compose up -d --wait` บนเครื่องที่ยังไม่มี image → build สำเร็จ และ `postgres` กับ `minio` ขึ้นสถานะ healthy
- [x] มี Bucket ตามค่า `STORAGE_BUCKET` ทันทีหลัง `up` โดยไม่ต้องทำอะไรเพิ่ม
- [x] (BR-L) GET Object โดยไม่ใส่ Credential ได้ 403
- [x] (BR-L) Presigned URL ที่ยังไม่หมดอายุเปิดได้ ส่วน URL ที่หมดอายุแล้วได้ 403
- [x] `pnpm dev:api` แล้วอัปโหลดรูปโปรไฟล์ได้ และเปิดรูปผ่าน Presigned URL ได้
- [x] `docker compose down -v` แล้ว `up` ใหม่ ได้สภาพเริ่มต้น (Bucket ว่าง) — ตรวจด้วยการลบเฉพาะ volume ของ MinIO เพื่อไม่ลบข้อมูล Postgres ของผู้ใช้
- [x] ไม่มี `gofakes3` เหลือในโค้ดและ `go.mod`
- [x] `pnpm test:api`, `pnpm test:api:integration` และ `pnpm lint:api` ผ่าน

## Test ที่ต้องมี

- [x] Integration (Storage): Put, Presign GET และ Delete กับ MinIO จริง
- [x] Integration (Storage): GET ไม่ใส่ Credential ได้ 403 และ Presigned URL ที่หมดอายุได้ 403 (**เขียนให้ Fail ก่อน**)
- [x] Integration (Profile): อัปโหลดรูปโปรไฟล์ครบทั้งเส้นทางผ่าน HTTP กับ MinIO
- [x] Unit test ยังใช้ Mock `Storage` เหมือนเดิม ไม่ต้องต่อ MinIO

## นอก Scope

- AWS S3 จริงและ Smoke test กับ S3 (ทำก่อนเดโมหรือก่อน Deploy ตาม ADR 0001)
- รูป Check-in (Task 013)
- CI

## Notes

**ที่มา:** ผู้ใช้เลือกใช้ MinIO ต่อแทน SeaweedFS (อา. 13 ธ.ค. 2569) จึงสร้าง image เองจาก source

**ตรวจ pull ซ้ำ (อา. 13 ธ.ค. 2569):** `minio/minio:latest` และแท็ก `RELEASE.2025-04-22T22-12-26Z` ได้ access denied, `quay.io/minio/minio` ได้ unauthorized และ `bitnami/minio` ได้ manifest unknown

**สิ่งที่ต้องเช็กตอนลงมือ:**

- เลือกแท็ก release ของ `minio` และ `mc` ที่ build ผ่าน แล้ว pin ไว้ใน Dockerfile
- License ของ MinIO เป็น AGPL-3.0 ใช้เป็นเครื่องมือตอน Dev และ Test เท่านั้น ไม่ได้ link เข้ากับโค้ดของเราหรือแจกจ่ายไปกับแอป
- การรัน Container อาจถูกระบบสิทธิ์ของ Claude Code ปฏิเสธเหมือนตอนทำ Task 001 ถ้าเป็นแบบนั้น ให้ผู้ใช้รัน `docker compose up` เอง แล้วแนบผลไว้ที่นี่

**ผลตรวจ (อา. 13 ธ.ค. 2569):**

- `docker compose build minio` build จาก source ผ่าน และ `docker compose up -d --wait` ได้ `minio` กับ `postgres` สถานะ healthy โดย log แสดง Bucket `tiny-habit-club` เป็น `private`
- Test ใหม่ 3 ตัวใน `storage.integration_test.go` รันก่อนมี MinIO แล้ว Fail (connection refused) และหลังมี MinIO ผ่านทั้งหมด
- ตรวจว่า Test จับปัญหาได้จริง: ตั้ง Bucket เป็น `download` ชั่วคราวแล้ว `TestBucketIsPrivate` Fail (`unsigned GET = 200, want 403`) จากนั้นตั้งกลับเป็น `private`
- `pnpm dev:api` → สมัครสมาชิก → อัปโหลดรูปโปรไฟล์ → Presigned GET ได้ 200 (`image/jpeg`) ส่วน GET ที่ไม่มีลายเซ็นได้ 403
- ลบ volume `minio-data` แล้ว `up` ใหม่ → Bucket ว่าง (0 object) และเป็น `private`
- `pnpm test:api` ผ่าน 8 package, `pnpm test:api:integration` ผ่าน 9 package และ `pnpm lint:api` ผ่าน ทั้งบน Branch และบน `develop` หลัง Merge

**การตัดสินใจระหว่างทำ:**

- **วาง Dockerfile ไว้ที่ `infra/minio/`** ไม่ใช่ root: MinIO เป็นเครื่องมือ Dev ไม่ใช่ image ของแอป ส่วน `apps/` เป็นของ pnpm workspace และในอนาคต Dockerfile ของแอปจะอยู่ที่ `apps/*/Dockerfile` อีกทั้งถ้าวางที่ root จะต้องส่งทั้ง repo (รวม `node_modules`) เข้า build context ชื่อ `infra/` ตรงกับ module `infra` ของ commit และ branch (ผู้ใช้ยืนยันให้ใช้ตำแหน่งนี้)
- **ใช้ Entrypoint script ตัวเดียว** แทน Service แยกสำหรับสร้าง Bucket เพื่อให้ Healthcheck ผ่านเมื่อ Bucket พร้อมแล้ว และ `up --wait` ไม่ต้องรอ Service ที่จบการทำงานไปแล้ว
- **ใช้ `STORAGE_ACCESS_KEY` / `STORAGE_SECRET_KEY` เป็น root credentials ของ MinIO** เพราะเป็น Dev เท่านั้น จึงไม่ต้องสร้าง user แยก
- Log ของ MinIO แสดงเวอร์ชันเป็น `DEVELOPMENT.GOGET` เพราะไม่ได้ฝังเวอร์ชันตอน build เวอร์ชันจริงดูได้จาก `ARG` ใน Dockerfile
- อัปเดตสถานะของ Task นี้ในภายหลัง เพราะไฟล์ Task ยังไม่อยู่ใน `develop` ตอนแตก Branch

**Commit:** `de39db1` (งาน) · `5b80b98` (merge เข้า `develop`)
