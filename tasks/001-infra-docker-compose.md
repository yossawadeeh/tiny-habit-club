---
id: 001
title: Docker Compose สำหรับ Postgres และ MinIO
feature: infrastructure
kind: chore
status: done
week: 1
estimate: 0.5d
risk: low
depends_on: []
branch: chore/infra-docker-compose
prd: [ADR-0001]
---

## เป้าหมาย

รัน `docker compose up` แล้วได้ Postgres และ MinIO (พร้อม Bucket แบบ Private) สำหรับ Dev ทันที

## Scope

- [x] `docker-compose.yml` ที่ root: Postgres 17 พร้อม Volume และ Healthcheck
- [ ] ~~MinIO~~ Storage ที่ใช้ S3 API ได้ (ค้างอยู่ ดู Notes)
- [ ] (ค้าง) Service ที่สร้าง Bucket ให้อัตโนมัติ (เช่น `minio/mc`) แบบไม่เปิด Public
- [x] `.env.example` ที่ root: ค่า DB, ค่า Storage (`STORAGE_ENDPOINT`, `STORAGE_BUCKET`, `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY`, `STORAGE_REGION`) และ `TZ=Asia/Bangkok`
- [x] เพิ่มคำสั่งใน `CLAUDE.md` ส่วน "คำสั่ง"

## Acceptance Criteria

- [x] (Postgres) `docker compose up -d` แล้วทั้งสอง Service ขึ้นสถานะ healthy
- [x] ต่อ Postgres ด้วย `psql` ได้ และ `SHOW timezone` ไม่ขัดกับ Asia/Bangkok
- [ ] (ค้าง) เข้า Bucket แบบไม่ใส่ Credential ไม่ได้ (ได้ 403)
- [x] `docker compose down -v` แล้ว `up` ใหม่ ได้สภาพเริ่มต้นเหมือนเดิม

## Test ที่ต้องมี

- [x] ตรวจด้วยมือตาม AC และแนบผลคำสั่งไว้ใน Notes

## นอก Scope

- AWS S3 จริง (ตั้งค่าตอนทำ 007)
- Deploy

## Notes

**แผน:** Compose ที่มี Postgres + Storage ที่ใช้ S3 API ได้ + Service สร้าง Bucket แบบ Private

**ผลตรวจ (พ. 2 ธ.ค. 2569):**

- `docker compose config -q` ผ่าน
- `docker compose up -d --wait` → postgres `Up (healthy)`
- `SHOW timezone` → `Asia/Bangkok` และ `SELECT now()` → `2026-12-02 03:45:55+07`
- `down -v` แล้ว `up` ใหม่ → Table ใน schema public = 0 (สภาพเริ่มต้น)

**การตัดสินใจระหว่างทำ:**

- **Port 5432 บนเครื่องถูกโปรแกรมอื่นใช้อยู่** (process `node` ฟังที่ 127.0.0.1:5432) จึงเปลี่ยน Port ของ Postgres เป็น **5433**
- **MinIO pull ไม่ได้แล้ว** ทั้ง `minio/minio`, `minio/mc` บน Docker Hub และ `quay.io/minio/*` (ได้ access denied/unauthorized) และ `bitnami/minio` ก็ไม่มีแล้ว
- ตัวแทนที่ pull ได้: `chrislusf/seaweedfs`, `dxflrs/garage`, `localstack/localstack` เสนอให้ใช้ **SeaweedFS** (Container เดียว เปิด S3 API ได้) แต่การรัน Container นี้ถูกระบบสิทธิ์ของ Claude Code ปฏิเสธ จึงต้องรอผู้ใช้อนุญาต

**อัปเดต (อา. 13 ธ.ค. 2569):** ผู้ใช้เลือก MinIO แบบ build จาก source ส่วน Storage ที่ค้างอยู่ย้ายไปทำใน Task 017 ดู ADR 0002

**ค้างอยู่ (เดิม):**

- อนุญาตให้ใช้ SeaweedFS (หรือเลือกตัวอื่น) แล้วเพิ่ม Service Storage + สร้าง Bucket แบบ Private และอัปเดต ADR 0001 ส่วน "Dev = MinIO" ด้วย ADR ใหม่
