---
id: 048
title: Deploy Production (Domain, HTTPS, Proxy รองรับ SSE และ WebSocket)
feature: infrastructure
kind: chore
status: todo
week: 6
estimate: 1d
risk: high # high = รอผู้ใช้โอเคแผนก่อนลงมือ
depends_on: [050]
branch: chore/infra-deploy
prd: [Q4, PRD-7, PRD-12]
---

## เป้าหมาย

แอปเปิดใช้จริงผ่าน HTTPS บน Domain โดย Real-time ทำงานผ่าน Proxy ได้

## Scope

- [ ] **ถามผู้ใช้ก่อน (PRD Q4):** Deploy ที่ไหน มี Domain หรือไม่ แล้วเขียน ADR ใหม่ และปิด Q4 ใน PRD
- [ ] Build: Web (static) + API (Go binary / image) + Postgres + S3 (AWS S3 ตาม ADR 0002)
- [ ] Proxy: HTTPS, ไม่ buffer SSE, timeout ยาวกว่า Heartbeat, ผ่าน `Upgrade` ของ WebSocket
- [ ] Migration ตอน Deploy, ตัวแปร env ของ prod, cookie `Secure`
- [ ] IAM user ของ prod ต้องมีสิทธิ์ `s3:ListBucket` บน Bucket (นอกจาก `s3:PutObject`, `s3:GetObject`, `s3:DeleteObject`) เพราะ Job เก็บกวาด Object กำพร้าของ Task 032 ไล่รายการ Object ใน Bucket
- [ ] Smoke test บน prod: สมัคร → สร้าง Club → เพื่อนเข้า → Check-in พร้อมรูป → อีกฝั่งเห็นสด → Chat

## Acceptance Criteria

- [ ] Smoke test ผ่านบน prod · SSE และ WebSocket ไม่หลุดเองเมื่อเปิดค้าง 5 นาที

## Notes

- **ผู้ใช้สั่ง (ศ. 18 ธ.ค. 2569):** ทำเป็น Task สุดท้าย หลัง 050 และยังไม่ต้องทำ Loop ห้ามเริ่มจนกว่าผู้ใช้สั่ง
