package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/model"
)

// รหัส error ของ PostgreSQL เมื่อชน UNIQUE
// https://www.postgresql.org/docs/current/errcodes-appendix.html
const uniqueViolationCode = "23505"

// ลำดับต้องตรงกับ scanParcel
const parcelColumns = "id, tracking_number, sender_name, receiver_name, destination, status, created_at, updated_at"

type ParcelRepository struct {
	db *sql.DB
}

func NewParcelRepository(db *sql.DB) *ParcelRepository {
	return &ParcelRepository{db: db}
}

// rowScanner ทำให้ scanParcel ใช้ได้ทั้งกับ *sql.Row และ *sql.Rows
type rowScanner interface {
	Scan(dest ...any) error
}

func scanParcel(row rowScanner) (model.Parcel, error) {
	var p model.Parcel
	err := row.Scan(&p.ID, &p.TrackingNumber, &p.SenderName, &p.ReceiverName,
		&p.Destination, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func (r *ParcelRepository) Create(ctx context.Context, p model.Parcel) (model.Parcel, error) {
	query := `INSERT INTO parcels (tracking_number, sender_name, receiver_name, destination, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + parcelColumns

	created, err := scanParcel(r.db.QueryRowContext(ctx, query,
		p.TrackingNumber, p.SenderName, p.ReceiverName, p.Destination, p.Status))
	if err != nil {
		// แปลงเป็น error ของแอป เพื่อให้ handler ตอบ 409
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
			return model.Parcel{}, model.ErrDuplicateTrackingNumber
		}
		return model.Parcel{}, fmt.Errorf("insert parcel: %w", err)
	}
	return created, nil
}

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

// List คืนพัสดุ 1 หน้า และจำนวนทั้งหมดตาม filter (status ว่าง = ไม่ filter)
func (r *ParcelRepository) List(ctx context.Context, status model.Status, limit, offset int) ([]model.Parcel, int, error) {
	// query เดียวใช้ได้ทั้งกรณีมี/ไม่มี filter ไม่ต้องต่อ string SQL ตามเงื่อนไข
	const where = ` WHERE ($1 = '' OR status = $1)`

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM parcels`+where, status).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count parcels: %w", err)
	}

	// id เป็นตัวตัดสินเมื่อเวลาเท่ากัน ลำดับจะคงที่ทุกหน้า
	query := `SELECT ` + parcelColumns + ` FROM parcels` + where +
		` ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list parcels: %w", err)
	}
	defer rows.Close()

	// slice ว่าง (ไม่ใช่ nil) เพื่อให้ JSON เป็น [] แทน null
	parcels := []model.Parcel{}
	for rows.Next() {
		p, err := scanParcel(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan parcel: %w", err)
		}
		parcels = append(parcels, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate parcels: %w", err)
	}
	return parcels, total, nil
}

// UpdateStatus เปลี่ยนสถานะเฉพาะเมื่อสถานะปัจจุบันยังเป็น fromStatus
// กัน 2 request ที่เช็คกฎผ่านพร้อมกันแล้วเขียนทับกัน: ถ้ามีคนเปลี่ยนไปก่อน จะไม่มีแถวถูก update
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
