---
id: 017
title: MinIO (build จาก source) สำหรับ Dev และ Integration test แทน gofakes3
status: todo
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

- [ ] Dockerfile ที่ build `minio` และ `mc` จาก source แบบ pin version (image สำเร็จรูปของ MinIO pull ไม่ได้แล้ว ดู Notes ของ Issue 001)
- [ ] `docker-compose.yml`: Service `minio` (build จาก Dockerfile ข้างบน) พร้อม Volume และ Healthcheck
- [ ] Service สร้าง Bucket ให้อัตโนมัติด้วย `mc` จาก image เดียวกัน โดย**ไม่เปิด Public**
- [ ] `.env.example`: ตรวจค่า `STORAGE_*` และ `MINIO_*` ให้ตรงกับ Compose และแก้ Comment ที่ยังบอกว่า "pending"
- [ ] Integration test (`-tags integration`) ต่อ MinIO จาก Compose เหมือนที่ต่อ Postgres
  - `third-party/storage/storage_test.go` → เปลี่ยนเป็น Integration test ที่ต่อ MinIO
  - `internal/handler/profile.integration_test.go` → เลิกใช้ `gofakes3`
- [ ] ลบ `gofakes3` ออกจาก `go.mod` (`go mod tidy`)
- [ ] อัปเดต ADR 0002 เป็น Accepted: เลือก MinIO แบบ build จาก source
- [ ] อัปเดต `CLAUDE.md` (ตาราง Stack แถว Storage และ Comment ของ `docker compose up`) และ Notes ของ Issue 001

## Acceptance Criteria

- [ ] `docker compose up -d --wait` บนเครื่องที่ยังไม่มี image → build สำเร็จ และ `postgres` กับ `minio` ขึ้นสถานะ healthy
- [ ] มี Bucket ตามค่า `STORAGE_BUCKET` ทันทีหลัง `up` โดยไม่ต้องทำอะไรเพิ่ม
- [ ] (BR-L) GET Object โดยไม่ใส่ Credential ได้ 403
- [ ] (BR-L) Presigned URL ที่ยังไม่หมดอายุเปิดได้ ส่วน URL ที่หมดอายุแล้วได้ 403
- [ ] `pnpm dev:api` แล้วอัปโหลดรูปโปรไฟล์ได้ และเปิดรูปผ่าน Presigned URL ได้
- [ ] `docker compose down -v` แล้ว `up` ใหม่ ได้สภาพเริ่มต้น (Bucket ว่าง)
- [ ] ไม่มี `gofakes3` เหลือในโค้ดและ `go.mod`
- [ ] `pnpm test:api`, `pnpm test:api:integration` และ `pnpm lint:api` ผ่าน

## Test ที่ต้องมี

- [ ] Integration (Storage): Put, Presign GET และ Delete กับ MinIO จริง
- [ ] Integration (Storage): GET ไม่ใส่ Credential ได้ 403 และ Presigned URL ที่หมดอายุได้ 403 (**เขียนให้ Fail ก่อน**)
- [ ] Integration (Profile): อัปโหลดรูปโปรไฟล์ครบทั้งเส้นทางผ่าน HTTP กับ MinIO
- [ ] Unit test ยังใช้ Mock `Storage` เหมือนเดิม ไม่ต้องต่อ MinIO

## นอก Scope

- AWS S3 จริงและ Smoke test กับ S3 (ทำก่อนเดโมหรือก่อน Deploy ตาม ADR 0001)
- รูป Check-in (Issue 013)
- CI

## Notes

**ที่มา:** ผู้ใช้เลือกใช้ MinIO ต่อแทน SeaweedFS (ศ. 13 ธ.ค. 2569) จึงสร้าง image เองจาก source

**ตรวจ pull ซ้ำ (ศ. 13 ธ.ค. 2569):** `minio/minio:latest` และแท็ก `RELEASE.2025-04-22T22-12-26Z` ได้ access denied, `quay.io/minio/minio` ได้ unauthorized และ `bitnami/minio` ได้ manifest unknown

**สิ่งที่ต้องเช็กตอนลงมือ:**

- เลือกแท็ก release ของ `minio` และ `mc` ที่ build ผ่าน แล้ว pin ไว้ใน Dockerfile
- License ของ MinIO เป็น AGPL-3.0 ใช้เป็นเครื่องมือตอน Dev และ Test เท่านั้น ไม่ได้ link เข้ากับโค้ดของเราหรือแจกจ่ายไปกับแอป
- การรัน Container อาจถูกระบบสิทธิ์ของ Claude Code ปฏิเสธเหมือนตอนทำ Issue 001 ถ้าเป็นแบบนั้น ให้ผู้ใช้รัน `docker compose up` เอง แล้วแนบผลไว้ที่นี่
