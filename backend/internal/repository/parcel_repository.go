package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/model"
)

// uniqueViolationCode คือรหัส error ของ PostgreSQL เมื่อ insert ค่าที่ซ้ำกับ UNIQUE
// ดูรายการรหัสทั้งหมดได้ที่ https://www.postgresql.org/docs/current/errcodes-appendix.html
const uniqueViolationCode = "23505"

// parcelColumns ใช้ซ้ำในทุก query เพื่อไม่ต้องพิมพ์ชื่อคอลัมน์ซ้ำหลายที่ (DRY)
// ลำดับต้องตรงกับ scanParcel ด้านล่าง
const parcelColumns = "id, tracking_number, sender_name, receiver_name, destination, status, created_at, updated_at"

// ParcelRepository อ่าน/เขียนข้อมูลพัสดุใน PostgreSQL
type ParcelRepository struct {
	db *sql.DB
}

func NewParcelRepository(db *sql.DB) *ParcelRepository {
	return &ParcelRepository{db: db}
}

// rowScanner คือสิ่งที่ *sql.Row และ *sql.Rows มีเหมือนกัน (method Scan)
// ทำให้ scanParcel ใช้ได้ทั้งตอนอ่าน 1 แถว และหลายแถว
type rowScanner interface {
	Scan(dest ...any) error
}

func scanParcel(row rowScanner) (model.Parcel, error) {
	var p model.Parcel
	err := row.Scan(&p.ID, &p.TrackingNumber, &p.SenderName, &p.ReceiverName,
		&p.Destination, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

// Create เพิ่มพัสดุใหม่ แล้วคืนข้อมูลที่ DB สร้างให้ (id, created_at, ...)
func (r *ParcelRepository) Create(ctx context.Context, p model.Parcel) (model.Parcel, error) {
	// ใช้ $1, $2 (placeholder) เสมอ ห้ามต่อ string เอง เพื่อกัน SQL injection
	query := `INSERT INTO parcels (tracking_number, sender_name, receiver_name, destination, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + parcelColumns

	created, err := scanParcel(r.db.QueryRowContext(ctx, query,
		p.TrackingNumber, p.SenderName, p.ReceiverName, p.Destination, p.Status))
	if err != nil {
		// แปลง error ของ Postgres เป็น error ของแอปเรา เพื่อให้ handler ตอบ 409 ได้
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
			return model.Parcel{}, model.ErrDuplicateTrackingNumber
		}
		return model.Parcel{}, fmt.Errorf("insert parcel: %w", err)
	}
	return created, nil
}

// GetByID หาพัสดุตาม id ถ้าไม่เจอคืน model.ErrNotFound
func (r *ParcelRepository) GetByID(ctx context.Context, id int64) (model.Parcel, error) {
	query := `SELECT ` + parcelColumns + ` FROM parcels WHERE id = $1`

	p, err := scanParcel(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return model.Parcel{}, model.ErrNotFound
	}
	if err != nil {
		return model.Parcel{}, fmt.Errorf("get parcel %d: %w", id, err)
	}
	return p, nil
}

// List คืนพัสดุ 1 หน้า และจำนวนทั้งหมด (ใช้คำนวณจำนวนหน้าฝั่ง frontend)
// status ว่าง ("") = ไม่ filter
func (r *ParcelRepository) List(ctx context.Context, status model.Status, limit, offset int) ([]model.Parcel, int, error) {
	// เทคนิค "($1 = '' OR status = $1)": ใช้ query เดียวได้ทั้งกรณีมี/ไม่มี filter
	// ไม่ต้องต่อ string SQL เองตามเงื่อนไข
	const where = ` WHERE ($1 = '' OR status = $1)`

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM parcels`+where, status).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count parcels: %w", err)
	}

	// เรียงจากใหม่ไปเก่า, ใช้ id เป็นตัวตัดสินกรณีเวลาเท่ากัน เพื่อให้ลำดับคงที่ทุกหน้า
	query := `SELECT ` + parcelColumns + ` FROM parcels` + where +
		` ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list parcels: %w", err)
	}
	// ต้องปิด rows เสมอ ไม่งั้น connection จะไม่ถูกคืนเข้า pool
	defer rows.Close()

	// เริ่มเป็น slice ว่าง (ไม่ใช่ nil) เพื่อให้ JSON ออกมาเป็น [] แทน null
	parcels := []model.Parcel{}
	for rows.Next() {
		p, err := scanParcel(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan parcel: %w", err)
		}
		parcels = append(parcels, p)
	}
	// rows.Err() บอก error ที่เกิดระหว่างวน loop (เช่น connection หลุดกลางทาง)
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate parcels: %w", err)
	}
	return parcels, total, nil
}

// UpdateStatus เปลี่ยนสถานะ "เฉพาะเมื่อสถานะปัจจุบันยังเป็น fromStatus"
//
// ทำไมต้องมี "AND status = fromStatus":
// service อ่านสถานะ -> เช็คกฎ -> สั่ง update มี 3 ขั้น ถ้ามี 2 request มาพร้อมกัน
// อาจเช็คผ่านทั้งคู่แล้วเขียนทับกัน (race condition)
// เงื่อนไขนี้ทำให้ถ้าสถานะถูกเปลี่ยนไปก่อนแล้ว จะไม่มีแถวไหนถูก update เลย
func (r *ParcelRepository) UpdateStatus(ctx context.Context, id int64, fromStatus, toStatus model.Status) (model.Parcel, error) {
	query := `UPDATE parcels SET status = $1, updated_at = now()
		WHERE id = $2 AND status = $3
		RETURNING ` + parcelColumns

	p, err := scanParcel(r.db.QueryRowContext(ctx, query, toStatus, id, fromStatus))
	if errors.Is(err, sql.ErrNoRows) {
		return model.Parcel{}, model.ErrStatusChangedConcurrently
	}
	if err != nil {
		return model.Parcel{}, fmt.Errorf("update parcel %d status: %w", id, err)
	}
	return p, nil
}
