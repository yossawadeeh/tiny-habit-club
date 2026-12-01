---
id: 001
title: Docker Compose สำหรับ Postgres และ MinIO
status: todo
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

- [ ] `docker-compose.yml` ที่ root: Postgres 17 และ MinIO พร้อม Volume และ Healthcheck
- [ ] Service ที่สร้าง Bucket ให้อัตโนมัติ (เช่น `minio/mc`) แบบไม่เปิด Public
- [ ] `.env.example` ที่ root: ค่า DB, ค่า Storage (`STORAGE_ENDPOINT`, `STORAGE_BUCKET`, `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY`, `STORAGE_REGION`) และ `TZ=Asia/Bangkok`
- [ ] เพิ่มคำสั่งใน `CLAUDE.md` ส่วน "คำสั่ง"

## Acceptance Criteria

- [ ] `docker compose up -d` แล้วทั้งสอง Service ขึ้นสถานะ healthy
- [ ] ต่อ Postgres ด้วย `psql` ได้ และ `SHOW timezone` ไม่ขัดกับ Asia/Bangkok
- [ ] เข้า Bucket แบบไม่ใส่ Credential ไม่ได้ (ได้ 403)
- [ ] `docker compose down -v` แล้ว `up` ใหม่ ได้สภาพเริ่มต้นเหมือนเดิม

## Test ที่ต้องมี

- [ ] ตรวจด้วยมือตาม AC และแนบผลคำสั่งไว้ใน Notes

## นอก Scope

- AWS S3 จริง (ตั้งค่าตอนทำ 007)
- Deploy

## Notes
