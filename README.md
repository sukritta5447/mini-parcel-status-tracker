# Mini Parcel & Status Tracker

เว็บแอปติดตามสถานะพัสดุ

- **Frontend:** React + TypeScript (Vite) เสิร์ฟด้วย nginx
- **Backend:** Go + Echo
- **Database:** PostgreSQL
- **Cache:** Redis

> สถานะ: Backend API และ Frontend เสร็จแล้ว

## วิธีรัน

ต้องมี [Docker](https://docs.docker.com/get-docker/) (มี Docker Compose มาด้วย)

```bash
cp .env.example .env
docker compose up --build
```

เมื่อทุก service ขึ้นครบ:

| ส่วน | URL |
| --- | --- |
| เว็บ (frontend) | http://localhost:3000 |
| Backend health check | http://localhost:8080/health |
| Swagger UI (เอกสาร API + ลองยิงได้) | http://localhost:8080/swagger/index.html |

หน้าเว็บจะแสดงสถานะ Backend / Database / Redis ถ้าขึ้น `ok` ทั้งหมดแปลว่าทุกส่วนต่อกันได้

หยุดระบบ: `Ctrl+C` หรือ `docker compose down` (เพิ่ม `-v` ถ้าต้องการล้างข้อมูลใน DB ด้วย)

## โครงสร้างโปรเจกต์

```
.
├── docker-compose.yml       # รวมทุก service ไว้ที่เดียว
├── .env.example             # ตัวอย่าง config (คัดลอกเป็น .env)
├── agent.md                 # กฎการเขียนโค้ดของโปรเจกต์
├── backend/
│   ├── main.go              # จุดเริ่ม: โหลด config, ต่อ DB/Redis, สร้างตาราง, ผูก route
│   ├── docs/                # ไฟล์ Swagger ที่ swag สร้างให้ (ห้ามแก้เอง)
│   └── internal/
│       ├── config/          # อ่านค่าจาก env
│       ├── model/           # struct Parcel, สถานะ, error ที่ใช้ร่วมกัน
│       ├── handler/         # รับ HTTP request / ส่ง response
│       ├── service/         # business logic
│       └── repository/      # คุยกับ PostgreSQL และ Redis
└── frontend/
    ├── src/
    │   ├── App.tsx          # หน้าหลัก: โหลดรายการ, filter, pagination, ข้อความแจ้งเตือน
    │   ├── api.ts           # ฟังก์ชันเรียก backend + อ่านข้อความ error
    │   ├── types.ts         # type ของ Parcel และกฎเปลี่ยนสถานะ (ตรงกับ backend)
    │   └── components/      # ฟอร์มสร้างพัสดุ, ตาราง, ปุ่มเปลี่ยนสถานะ, pagination
    └── nginx.conf.template  # เสิร์ฟเว็บ + ส่ง /api/* ต่อให้ backend
```

## API

| Method | Path | ทำอะไร |
| --- | --- | --- |
| `POST` | `/parcels` | สร้างพัสดุ (สถานะเริ่มต้น `PENDING` เสมอ, ทุก field ห้ามว่าง) |
| `GET` | `/parcels?page=1&page_size=10&status=PENDING` | รายการพัสดุ แบ่งหน้า + filter ตามสถานะ (ไม่ส่ง status = ทั้งหมด) |
| `GET` | `/parcels/:id` | รายละเอียดพัสดุ (มี Redis cache) |
| `PATCH` | `/parcels/:id/status` | เปลี่ยนสถานะ body: `{"status":"PACKED"}` |

**กฎการเปลี่ยนสถานะ:** `PENDING → PACKED → SHIPPED → DELIVERED` ห้ามข้าม ห้ามย้อน,
`CANCELLED` ได้เฉพาะจาก `PENDING` หรือ `PACKED`, `DELIVERED` และ `CANCELLED` เป็นสถานะสุดท้าย

**Error** ทุกตัวตอบรูปแบบเดียวกัน `{"error": "ข้อความ"}`

| HTTP | เมื่อไหร่ |
| --- | --- |
| 400 | ข้อมูลว่าง, JSON ผิด, status ไม่มีจริง, เปลี่ยนสถานะผิดกฎ |
| 404 | ไม่พบพัสดุ |
| 409 | `tracking_number` ซ้ำ หรือมีคนเปลี่ยนสถานะพัสดุเดียวกันพร้อมกัน |
| 500 | ปัญหาภายใน (log รายละเอียดไว้ที่ backend) |

### Redis cache ทำงานยังไง

`GET /parcels/:id` ใช้แบบ cache-aside: ดูใน Redis ก่อน (key `parcel:<id>`) ถ้าไม่มีค่อยอ่าน Postgres แล้วเก็บลง Redis
พร้อมอายุ `PARCEL_CACHE_TTL` (ค่าเริ่มต้น 5 นาที) เมื่อเปลี่ยนสถานะจะลบ key นั้นทิ้ง ครั้งถัดไปจึงได้ข้อมูลใหม่เสมอ
ถ้า Redis ล่ม API ยังทำงานได้ (แค่ไปอ่าน Postgres แทน)

### Swagger

เอกสารสร้างจากคอมเมนต์ `@Summary`, `@Param`, ... เหนือ handler แต่ละตัว ด้วย [swag](https://github.com/swaggo/swag)
ไฟล์ที่ได้อยู่ใน `backend/docs/` (commit ไว้แล้ว ไม่ต้องสร้างเองตอนรัน) ถ้าแก้ API ให้สร้างใหม่ด้วย:

```bash
cd backend
go install github.com/swaggo/swag/cmd/swag@v1.16.6
swag init --parseInternal
```

## รันแบบ dev บนเครื่อง (ไม่ผ่าน Docker)

```bash
# 1) เปิดแค่ postgres กับ redis
docker compose up -d postgres redis

# 2) backend (ต้องมี Go 1.26+) ใช้ค่าเดียวกับใน .env
cd backend
APP_PORT=8080 DB_HOST=localhost DB_PORT=5432 DB_USER=parcel DB_PASSWORD=parcel_password \
DB_NAME=parcel_tracker REDIS_ADDR=localhost:6379 PARCEL_CACHE_TTL=5m go run .

# 3) frontend (อีก terminal, ต้องมี Node 22+)
cd frontend
npm install
npm run dev
```

## วิธีรันเทสต์

Unit test ของ backend ไม่ต้องเปิด DB หรือ Redis (ใช้ของปลอมแทนผ่าน interface)

```bash
cd backend
go test ./...
# ดูชื่อเทสต์ทีละตัว
go test -v ./internal/service/
```

ครอบคลุม: กฎเปลี่ยนสถานะ (ที่ผ่าน/ไม่ผ่าน), สถานะที่ไม่มีจริง, ฟิลด์ว่าง, สร้างแล้วเป็น PENDING เสมอ,
pagination, cache hit และการลบ cache หลังเปลี่ยนสถานะ

## หมายเหตุ

_(จะเพิ่มเหตุผลการออกแบบในขั้นสุดท้าย)_
