# Agent rules

กฎสำหรับคน (และ AI) ที่เขียนโค้ดใน repo นี้

1. **โครงสร้างเรียบง่าย** แยก `handler` / `service` / `repository` แค่พอดี ไม่ใส่ layer เกินจำเป็น
   - `handler` รับ HTTP request / ส่ง response
   - `service` business logic (เช่นกฎเปลี่ยนสถานะพัสดุ)
   - `repository` คุยกับ PostgreSQL และ Redis
2. **อย่า overengineering** โค้ดต้องอ่านแล้วเข้าใจ และเจ้าของ repo ต้องอธิบายต่อในการสัมภาษณ์ได้
3. **High cohesion, loose coupling และ DRY** โค้ดที่ทำเรื่องเดียวกันอยู่ด้วยกัน แต่ละส่วนพึ่งกันน้อยที่สุด ไม่เขียนซ้ำ
4. **ใช้ standard library ก่อน** เพิ่ม dependency เมื่อจำเป็นจริงๆ เท่านั้น
5. **ตั้งชื่อชัดเจน** ใส่คอมเมนต์อธิบาย "ทำไม" โดยเฉพาะส่วน Go / Redis / Docker ที่เจ้าของ repo ยังใหม่
6. **จัดการ error ทุกจุด** ห้ามกลืน error (ห้ามทิ้ง `err` เงียบๆ)
7. **ค่า config ทั้งหมดอยู่ใน env** ห้าม hardcode (ดู `.env.example`)
8. **Frontend ใช้ TypeScript แบบ strict** ห้ามใช้ `any`
9. **Commit แบบ conventional commit** เช่น `feat: implement landing page` ข้อความชัดเจน ครอบคลุม แต่ไม่ยาวเกินไป
