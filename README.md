# Mini Parcel & Status Tracker

เว็บแอปติดตามสถานะพัสดุ

- **Frontend:** React + TypeScript (Vite) เสิร์ฟด้วย nginx
- **Backend:** Go + Echo
- **Database:** PostgreSQL
- **Cache:** Redis

> สถานะ: ตอนนี้เป็นโครง (skeleton) ที่รันได้ทั้งระบบ ฟีเจอร์พัสดุจะตามมา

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

หน้าเว็บจะแสดงสถานะ Backend / Database / Redis ถ้าขึ้น `ok` ทั้งหมดแปลว่าทุกส่วนต่อกันได้

หยุดระบบ: `Ctrl+C` หรือ `docker compose down` (เพิ่ม `-v` ถ้าต้องการล้างข้อมูลใน DB ด้วย)

## โครงสร้างโปรเจกต์

```
.
├── docker-compose.yml       # รวมทุก service ไว้ที่เดียว
├── .env.example             # ตัวอย่าง config (คัดลอกเป็น .env)
├── agent.md                 # กฎการเขียนโค้ดของโปรเจกต์
├── backend/
│   ├── main.go              # จุดเริ่ม: โหลด config, ต่อ DB/Redis, ผูก route
│   └── internal/
│       ├── config/          # อ่านค่าจาก env
│       ├── handler/         # รับ HTTP request / ส่ง response
│       ├── service/         # business logic
│       └── repository/      # คุยกับ PostgreSQL และ Redis
└── frontend/
    ├── src/                 # โค้ด React
    └── nginx.conf.template  # เสิร์ฟเว็บ + ส่ง /api/* ต่อให้ backend
```

## รันแบบ dev บนเครื่อง (ไม่ผ่าน Docker)

```bash
# 1) เปิดแค่ postgres กับ redis
docker compose up -d postgres redis

# 2) backend (ต้องมี Go 1.26+) ใช้ค่าเดียวกับใน .env
cd backend
APP_PORT=8080 DB_HOST=localhost DB_PORT=5432 DB_USER=parcel DB_PASSWORD=parcel_password \
DB_NAME=parcel_tracker REDIS_ADDR=localhost:6379 go run .

# 3) frontend (อีก terminal, ต้องมี Node 22+)
cd frontend
npm install
npm run dev
```

## วิธีรันเทสต์

_(จะเพิ่มในขั้น Backend)_

## หมายเหตุ

_(จะเพิ่มเหตุผลการออกแบบในขั้นสุดท้าย)_
