-- รันทุกครั้งที่ backend เริ่ม จึงใช้ IF NOT EXISTS

CREATE TABLE IF NOT EXISTS parcels (
    id              BIGSERIAL PRIMARY KEY,
    -- ให้ DB กันเลขซ้ำ เพราะเช็คในโค้ด 2 request ที่มาพร้อมกันอาจหลุดผ่านได้ทั้งคู่
    tracking_number TEXT        NOT NULL UNIQUE,
    sender_name     TEXT        NOT NULL,
    receiver_name   TEXT        NOT NULL,
    destination     TEXT        NOT NULL,
    -- กันสถานะแปลกๆ หลุดลง DB แม้โค้ดจะมีบั๊ก
    status          TEXT        NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING', 'PACKED', 'SHIPPED', 'DELIVERED', 'CANCELLED')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- สำหรับ filter ตาม status + เรียงตามเวลาสร้าง
CREATE INDEX IF NOT EXISTS idx_parcels_status_created_at ON parcels (status, created_at DESC);
