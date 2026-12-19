# Mini Parcel & Status Tracker

เว็บแอปติดตามสถานะพัสดุ

- **Frontend:** React + TypeScript (Vite) เสิร์ฟด้วย nginx
- **Backend:** Go + Echo
- **Database:** PostgreSQL
- **Cache:** Redis

![หน้าจอรายการพัสดุ](docs/screenshot.png)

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

เช็คว่าทุกส่วนต่อกันได้: เปิด http://localhost:8080/health ต้องได้ `{"status":"ok","database":"ok","redis":"ok"}`

ตารางในฐานข้อมูลถูกสร้างให้อัตโนมัติตอน backend เริ่มทำงาน ไม่ต้องรัน migration เอง

หยุดระบบ: `Ctrl+C` หรือ `docker compose down` (เพิ่ม `-v` ถ้าต้องการล้างข้อมูลใน DB ด้วย)

## โครงสร้างโปรเจกต์

```
.
├── docker-compose.yml       # รวมทุก service ไว้ที่เดียว
├── .env.example             # ตัวอย่าง config (คัดลอกเป็น .env)
├── agent.md                 # กฎการเขียนโค้ดของโปรเจกต์
├── docs/screenshot.png      # รูปหน้าจอใน README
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

### Backend แบ่งงานกันยังไง

request หนึ่งตัววิ่งผ่าน 3 ชั้นตามลำดับ แต่ละชั้นทำแค่เรื่องของตัวเอง

```
HTTP request -> handler -> service -> repository -> PostgreSQL / Redis
```

- **handler** อ่าน JSON / query string แล้วแปลง error เป็น HTTP status (เช่น `ErrNotFound` -> 404)
- **service** เก็บกฎของระบบ เช่น ห้ามข้อมูลว่าง, กฎเปลี่ยนสถานะ, ใช้ cache ตอนไหน
- **repository** เขียน SQL และคุยกับ Redis

service คุยกับ repository ผ่าน interface ทำให้ unit test ใส่ของปลอมแทน DB / Redis จริงได้

### กฎการเปลี่ยนสถานะ

```
PENDING ──> PACKED ──> SHIPPED ──> DELIVERED
   │           │
   └───────────┴──> CANCELLED
```

- เดินหน้าได้ทีละขั้นเท่านั้น ห้ามข้าม ห้ามย้อน
- `CANCELLED` ได้เฉพาะจาก `PENDING` หรือ `PACKED`
- `DELIVERED` และ `CANCELLED` เป็นสถานะสุดท้าย เปลี่ยนต่อไม่ได้
- เปลี่ยนผิดกฎจะได้ `400` พร้อมข้อความบอกว่าไปสถานะไหนได้บ้าง

กฎทั้งหมดอยู่ใน map เดียวที่ `backend/internal/service/status_rules.go`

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

ทำไม cache แค่ `GET /parcels/:id` ไม่ cache หน้ารายการ: รายการมีหลายแบบ (หน้า, ขนาดหน้า, filter)
ถ้า cache ต้องตามลบหลาย key ทุกครั้งที่ข้อมูลเปลี่ยน ซับซ้อนเกินโจทย์นี้

ทำไมใช้ "ลบ" แทน "อัปเดต" cache: ลบแล้วให้ครั้งถัดไปอ่านจาก DB ใหม่ ง่ายกว่าและไม่เสี่ยงเก็บข้อมูลผิด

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

มี 9 test ครอบคลุม: กฎเปลี่ยนสถานะ (ที่ผ่าน/ไม่ผ่าน), สถานะที่ไม่มีจริง, ฟิลด์ว่าง, สร้างแล้วเป็น PENDING เสมอ,
pagination, cache hit และการลบ cache หลังเปลี่ยนสถานะ

## หมายเหตุ

## หมายเหตุและสมมติฐาน

- **ผู้ใช้กรอก tracking number เอง** โจทย์ไม่ได้บอกว่าต้องสร้างให้ จึงให้กรอกในฟอร์ม และตัดช่องว่างหน้า-หลังทุก field ก่อนบันทึก
- **tracking number ซ้ำได้ `409 Conflict`** ใช้ `UNIQUE` ใน database กันไว้ ไม่ใช่เช็คในโค้ด
  เพราะถ้า 2 request มาพร้อมกัน การเช็คในโค้ดอาจหลุดผ่านได้ทั้งคู่
- **เปลี่ยนสถานะผิดกฎได้ `400 Bad Request`** ถือว่าเป็นข้อมูลที่ client ส่งมาไม่ถูกต้อง
- **กันคนเปลี่ยนสถานะพร้อมกัน** SQL ใช้ `UPDATE ... WHERE id = ? AND status = <สถานะเดิม>`
  ถ้าระหว่างนั้นมีคนเปลี่ยนไปก่อน จะได้ `409` ให้โหลดใหม่ แทนที่จะข้ามกฎไปเงียบๆ
- **Pagination** ค่าเริ่มต้น `page=1`, `page_size=10`, สูงสุด 100 ต่อหน้า เรียงจากพัสดุใหม่สุดก่อน
- **สร้างตารางตอน start** ใช้ `CREATE TABLE IF NOT EXISTS` แทนเครื่องมือ migration เพื่อให้โปรเจกต์เล็กและรันง่าย
  ถ้าเป็นระบบจริงควรใช้เครื่องมือ migration (เช่น golang-migrate)
- **ไม่มีระบบ login** เพราะโจทย์ไม่ได้ขอ
- **Frontend เก็บกฎเปลี่ยนสถานะไว้อีกชุด** (`frontend/src/types.ts`) เพื่อแสดงเฉพาะตัวเลือกที่เลือกได้
  แต่ backend คือคนตัดสินจริงเสมอ ถ้าแก้กฎต้องแก้ทั้งสองที่

### ถ้ามีเวลามากกว่านี้

- เพิ่ม integration test ที่ใช้ Postgres / Redis จริง และ test ฝั่ง frontend
- ส่งกฎเปลี่ยนสถานะจาก backend ให้ frontend ผ่าน API จะได้ไม่ต้องเขียนซ้ำ
