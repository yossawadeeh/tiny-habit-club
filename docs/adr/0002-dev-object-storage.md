# ADR 0002: Storage ที่ใช้ S3 API สำหรับ Dev และ Test (แทน MinIO)

- **สถานะ:** Proposed (รอผู้ใช้ตัดสินใจ)
- **วันที่:** พ. 2 ธ.ค. 2569
- **แก้ไขบางส่วนของ:** [ADR 0001](0001-tech-stack.md) ข้อ "Dev และ Test ใช้ MinIO"

## บริบท

ตอนทำ Issue 001 พบว่า **image ของ MinIO pull ไม่ได้แล้ว** ทั้ง `minio/minio`, `minio/mc` (Docker Hub), `quay.io/minio/*` และ `bitnami/minio` ส่วนตัวแทนที่ pull ได้คือ `chrislusf/seaweedfs`, `dxflrs/garage` และ `localstack/localstack` แต่การรัน container ตัวแทนถูกระบบสิทธิ์ของ Claude Code ปฏิเสธ จึงต้องให้ผู้ใช้ตัดสินใจ

## สิ่งที่ทำไปแล้ว (ไม่ต้องรอการตัดสินใจ)

- **Unit test** ใช้ Storage ปลอม (in-memory) ผ่าน interface `Storage`
- **Integration test** ใช้ `gofakes3` ซึ่งเป็น S3 server ปลอมที่รันในตัว test (ไม่ใช่ container) ทดสอบ client `aws-sdk-go-v2` ตัวจริงผ่านโปรโตคอล S3 ได้ ทั้ง Put, Presign GET และ Delete รวมถึงอัปโหลดรูปโปรไฟล์ครบวงจรผ่าน HTTP
- ข้อจำกัด: `gofakes3` ไม่ตรวจลายเซ็นหรือสิทธิ์ จึงยืนยันเรื่อง "Bucket เป็น Private" ไม่ได้ ต้องใช้ Smoke test กับ AWS S3 จริง

## ตัวเลือกสำหรับรันแอปตอน Dev

| ตัวเลือก | ข้อดี | ข้อเสีย |
|---|---|---|
| **SeaweedFS** (แนะนำ) | Container เดียว เปิด S3 API ได้ ตั้งค่าง่าย | ต้องเขียนไฟล์ตั้งค่า S3 credentials เอง |
| Garage | เบา เน้น S3 | ต้อง init layout และสร้าง key ผ่าน CLI หลายขั้น |
| LocalStack | จำลองบริการ AWS ได้หลายตัว | หนัก และบางเวอร์ชันต้องมี account |
| ใช้ AWS S3 จริง (Bucket สำหรับ Dev) ตั้งแต่ตอนนี้ | ได้ของจริงเลย และตรงกับที่หัวหน้าต้องการ | ต้องมีเน็ต และมีค่าใช้จ่ายเล็กน้อย |

## ผลกระทบตอนนี้

- `docker compose up` มีแค่ Postgres อัปโหลดรูปตอนรันแอป Dev จะได้ 500 จนกว่าจะเลือกตัวเลือกด้านบน (โค้ดและ test ทำงานครบแล้ว)
- โค้ดฝั่ง Go ไม่ต้องแก้ไม่ว่าจะเลือกตัวไหน เปลี่ยนแค่ค่า `STORAGE_*` ใน `.env`
