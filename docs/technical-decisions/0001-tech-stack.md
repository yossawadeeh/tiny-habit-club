# ADR 0001: Tech Stack ของ Tiny Habit Club (MVP)

- **สถานะ:** Accepted
- **วันที่:** พ. 2 ธ.ค. 2569
- **อ้างอิง:** [PRD](../product/requirements.md) · [Handoff](../archive/dev-handoff-v1.md) Section 7 (Tech Stack, Database และที่เก็บรูป ให้ทีม Dev เสนอ)

## บริบท

PRD ไม่ได้กำหนด Tech Stack แต่มีข้อบังคับที่มีผลต่อการเลือก ดังนี้

- เป้าหมายการเรียนรู้คือ JWT, SSE และ WebSocket ที่ทำเองจริง ทั้ง Reconnect, Resume และการตรวจสิทธิ์บน Connection (Section 1)
- รูป Check-in ต้องให้เห็นเฉพาะสมาชิก Club (US-6.1 AC1.6) และ Check-in พร้อมรูปต้องสำเร็จทั้งหมดหรือไม่สำเร็จเลย (Handoff จุดเสี่ยงข้อ 2)
- Scale ของ MVP คือผู้ใช้พร้อมกัน 100 คน ใช้ Server เดียว (Section 7)
- Business Rule ต้องมี Automated Test (Section 7)
- หัวหน้ากำหนดให้มีการเชื่อมต่อบริการ Third-party อย่างน้อย 1 อย่าง

## การตัดสินใจ

| ส่วน | เลือก |
|---|---|
| Frontend | React + Vite (`templates/frontend-vite`) |
| Backend | Go: cobra + fx + **go-banana** (`engine`, `repo`) + gorm ตาม [ADR 0003](0003-adopt-go-banana.md) |
| Database | PostgreSQL |
| Storage รูป (Third-party) | **AWS S3** (Region ap-southeast-1) สำหรับ Prod และเดโม · **MinIO** สำหรับ Dev และ Test |
| Dev Environment | Docker Compose (Postgres + MinIO) |

## เหตุผล

**React + Vite แทน Next.js:** Auth และ Real-time อยู่ที่ Go Backend ทั้งหมด จุดแข็งของ Next (SSR, Server Components, API Routes) จึงแทบไม่ได้ใช้ หน้าแทบทั้งหมดต้อง Login จึงไม่ต้องการ SEO ส่วน `EventSource` และ `WebSocket` เป็น API ฝั่ง Browser ซึ่งเข้ากับ SPA ได้โดยตรง Build ออกมาเป็น Static File วางหลัง Proxy เดียวกับ API ได้ จึงไม่มีปัญหา CORS หรือ Cookie ข้ามโดเมน

**Go Backend:** ใช้ go-banana ซึ่งเป็นมาตรฐาน Backend ของทีม (รายละเอียดใน ADR 0003) และโครงชั้นตาม skill `backend-module` Go รองรับ Connection ค้างนานจำนวนมาก (SSE, WebSocket) ได้ดี และไม่ใช้ Firebase หรือ Supabase Realtime เพราะจะซ่อนส่วนที่เป็นเป้าหมายการเรียนรู้

**PostgreSQL:** ข้อมูลเป็นแบบ Relational (User, Club, Membership, Check-in, Reaction, Message) และต้องใช้ Transaction กับ Constraint เพื่อบังคับ Business Rule

**Storage แบบ S3 API:**
- Bucket เป็น Private ทั้งหมด (Block all public access) Backend ตรวจสิทธิ์สมาชิกก่อน แล้วออก Presigned URL อายุสั้น (5–15 นาที)
- Check-in พร้อมรูปส่งเป็น Multipart Request เดียว Backend Upload Object ก่อน แล้วสร้าง Check-in ใน DB Transaction ถ้า DB ล้มเหลวจะลบ Object ทิ้ง และมี Cleanup Job เก็บ Object กำพร้า
- Backend ย่อขนาดรูป ลบ EXIF และตรวจชนิดไฟล์จากเนื้อไฟล์จริงก่อนเก็บ
- ในโค้ดอยู่ที่ `third-party/storage/` (`storage.interface.go` + `storage.implem.go`) และ Config อยู่ที่ `infrastructure/config` S3 และ MinIO ใช้โค้ดชุดเดียวกัน (`aws-sdk-go-v2`) ต่างกันแค่ค่าใน `.env`
- เลือก S3 แทน Cloudflare R2 เพราะเป็นมาตรฐานของอุตสาหกรรมและได้ฝึกทักษะ AWS ที่ Scale ของ MVP ค่าใช้จ่ายต่างกันน้อยมาก และเปลี่ยนไปใช้ R2 ภายหลังได้โดยแก้แค่ Config

## กลยุทธ์การทดสอบ Storage

| ระดับ | ทดสอบกับ | เมื่อไร |
|---|---|---|
| Unit | Mock interface `Storage` | ทุกครั้งที่รัน Test |
| Integration | MinIO (Docker / Testcontainers) | บนเครื่อง Dev และใน CI |
| Smoke | S3 จริง ใน Bucket แยกสำหรับ Test | ก่อนเดโมหรือก่อน Deploy |

MinIO เข้ากันได้กับ S3 เกือบทั้งหมด แต่ไม่ 100% (เช่น IAM Policy, CORS, รายละเอียดของ Error) Smoke Test กับ S3 จริงจึงใช้ปิดช่องว่างนี้

## ผลที่ตามมา

- ต้องสมัคร AWS และตั้งค่าดังนี้ก่อนใช้งาน: Budget Alert ($1–$5), IAM User แยกที่มีสิทธิ์เฉพาะ Bucket นี้ (ห้ามใช้ Root Key), Bucket แบบ Block Public Access และ Lifecycle Rule ลบ Multipart Upload ที่ค้าง
- ค่าใช้จ่ายที่คาดไว้: อยู่ใน Free Tier หรือ Credit ของ AWS หลังจากนั้นประมาณไม่เกิน $1 ต่อเดือนที่ Scale ของ MVP
- ไม่ส่ง Email ใน MVP ตาม [C #11] Storage จึงเป็น Third-party หลักเพียงตัวเดียว

## ยังไม่ได้ตัดสินใจ

- **ที่ Deploy, Domain และ HTTPS (PRD Q4):** มีผลกับการตั้งค่า Proxy สำหรับ SSE และ WebSocket (ต้องปิด Buffering และตั้ง Timeout ให้ยาวพอ) จะตัดสินใจในช่วงงาน Deploy
