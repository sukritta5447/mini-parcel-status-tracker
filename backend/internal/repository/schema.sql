-- สร้างตารางตอน backend เริ่มทำงาน
-- ใช้ IF NOT EXISTS เพื่อให้รันซ้ำได้ทุกครั้งที่ start โดยไม่ error (idempotent)

CREATE TABLE IF NOT EXISTS parcels (
    id              BIGSERIAL PRIMARY KEY,
    -- UNIQUE ให้ database กันเลขซ้ำให้เรา ปลอดภัยกว่าเช็คในโค้ดเอง
    -- (ถ้าเช็คในโค้ด 2 request ที่มาพร้อมกันอาจหลุดผ่านได้ทั้งคู่)
    tracking_number TEXT        NOT NULL UNIQUE,
    sender_name     TEXT        NOT NULL,
    receiver_name   TEXT        NOT NULL,
    destination     TEXT        NOT NULL,
    -- CHECK กันไม่ให้มีสถานะแปลกๆ หลุดลง DB แม้โค้ดจะมีบั๊ก
    status          TEXT        NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING', 'PACKED', 'SHIPPED', 'DELIVERED', 'CANCELLED')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- index ช่วยให้ filter ตาม status + เรียงตามเวลาสร้าง เร็วขึ้นเมื่อข้อมูลเยอะ
CREATE INDEX IF NOT EXISTS idx_parcels_status_created_at ON parcels (status, created_at DESC);
