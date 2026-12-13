# ADR 0002: Storage ที่ใช้ S3 API สำหรับ Dev และ Test

- **สถานะ:** Accepted
- **วันที่:** พ. 2 ธ.ค. 2569 (เสนอ) · อา. 13 ธ.ค. 2569 (ตัดสินใจ)
- **เกี่ยวข้องกับ:** [ADR 0001](0001-tech-stack.md) ข้อ "Dev และ Test ใช้ MinIO"

## บริบท

ตอนทำ Issue 001 พบว่า **image ของ MinIO pull ไม่ได้แล้ว** ทั้ง `minio/minio`, `minio/mc` (Docker Hub), `quay.io/minio/*` และ `bitnami/minio` ตรวจซ้ำเมื่อ อา. 13 ธ.ค. 2569 ก็ยังได้ผลเหมือนเดิม แต่ source code ของ MinIO ยังเปิดให้ใช้ (AGPL-3.0)

ระหว่างรอตัดสินใจ Integration test ใช้ `gofakes3` (S3 ปลอมที่รันในตัว test) แทน ซึ่งไม่ตรวจลายเซ็นและสิทธิ์ จึงพิสูจน์ BR-L ("รูปเห็นได้เฉพาะสมาชิก") ไม่ได้ และตอนรันแอปบนเครื่องไม่มี Storage เลย อัปโหลดรูปจึงได้ 500

## ตัวเลือกที่พิจารณา

| ตัวเลือก | ข้อดี | ข้อเสีย |
|---|---|---|
| **MinIO build จาก source** (เลือก) | ตรงกับ ADR 0001 · ตรวจลายเซ็นและสิทธิ์ · ใช้ได้ทั้ง Dev และ Test | Build ครั้งแรกใช้เวลาหลายนาที · ต้อง pin version เอง |
| SeaweedFS | Container เดียว pull ได้ | ต้องเขียนไฟล์ตั้งค่า credentials เอง · คนละตัวกับที่ ADR 0001 วางไว้ |
| Garage | เบา เน้น S3 | ต้อง init layout และสร้าง key ผ่าน CLI หลายขั้น |
| LocalStack | จำลองบริการ AWS ได้หลายตัว | หนัก และบางเวอร์ชันต้องมี account |
| AWS S3 จริง (Bucket สำหรับ Dev) | ได้ของจริงเลย | ต้องมีเน็ต และมีค่าใช้จ่ายเล็กน้อย |
| `gofakes3` ต่อไป | ไม่ต้องใช้ Container | ไม่ตรวจสิทธิ์ และใช้ตอนรันแอปไม่ได้ |

## การตัดสินใจ

ใช้ **MinIO ที่ build จาก source** ทั้งตอน Dev และ Integration test (ผู้ใช้เลือก อา. 13 ธ.ค. 2569)

- `infra/minio/Dockerfile` build `minio` และ `mc` จาก source ที่แท็ก release ซึ่ง pin ไว้ใน `ARG` (`MINIO_VERSION`, `MC_VERSION`)
- Service `minio` ใน `docker-compose.yml` สร้าง Bucket ตาม `STORAGE_BUCKET` ให้อัตโนมัติและตั้งเป็น Private (`mc anonymous set none`) Healthcheck จะผ่านเมื่อ Bucket พร้อมแล้ว
- Integration test (`-tags integration`) ต่อ MinIO จาก Compose เหมือนที่ต่อ Postgres และทดสอบ BR-L โดยตรง: GET ไม่มีลายเซ็นได้ 403 และ Presigned URL ที่หมดอายุได้ 403
- ลบ `gofakes3` ออกจากโปรเจกต์ ส่วน Unit test ยังใช้ Mock interface `Storage` เหมือนเดิม

กลยุทธ์การทดสอบ Storage ใน ADR 0001 จึงใช้ได้ตามเดิม ต่างแค่ MinIO มาจากการ build เองแทนการ pull

## ผลที่ตามมา

- `docker compose up` ครั้งแรกบนเครื่องที่ยังไม่มี image จะ build MinIO ก่อน ซึ่งใช้เวลาหลายนาที ครั้งต่อไปใช้ image เดิม
- อัปเดต MinIO: แก้ `ARG` ใน Dockerfile แล้ว `docker compose build minio`
- MinIO เป็น AGPL-3.0 ใช้เป็นเครื่องมือตอน Dev และ Test เท่านั้น ไม่ได้ link เข้ากับโค้ดของเราหรือแจกจ่ายไปกับแอป
- MinIO ไม่ได้ตรงกับ AWS S3 100% (IAM Policy, CORS, รายละเอียดของ Error) ยังต้องทำ Smoke test กับ S3 จริงก่อนเดโมหรือ Deploy ตาม ADR 0001
- โค้ดฝั่ง Go ไม่ต้องแก้ เปลี่ยนแค่ค่า `STORAGE_*` ใน `.env`
