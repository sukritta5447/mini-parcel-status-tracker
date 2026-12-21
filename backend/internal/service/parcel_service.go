package service

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/model"
)

// MaxPageSize กันไม่ให้ client ขอทีละมากๆ จน DB ทำงานหนัก
const MaxPageSize = 100

// ParcelStore และ ParcelCache เป็น interface เพื่อให้ unit test ใส่ fake แทน Postgres/Redis ได้
type ParcelStore interface {
	Create(ctx context.Context, p model.Parcel) (model.Parcel, error)
	GetByID(ctx context.Context, id int64) (model.Parcel, error)
	List(ctx context.Context, status model.Status, limit, offset int) ([]model.Parcel, int, error)
	UpdateStatus(ctx context.Context, id int64, fromStatus, toStatus model.Status) (model.Parcel, error)
}

type ParcelCache interface {
	Get(ctx context.Context, id int64) (model.Parcel, bool, error)
	Set(ctx context.Context, p model.Parcel) error
	Delete(ctx context.Context, id int64) error
}

type ParcelService struct {
	store ParcelStore
	cache ParcelCache
}

func NewParcelService(store ParcelStore, cache ParcelCache) *ParcelService {
	return &ParcelService{store: store, cache: cache}
}

// CreateParcelInput ไม่มี status เพราะพัสดุใหม่ต้องเป็น PENDING เสมอ
type CreateParcelInput struct {
	TrackingNumber string `json:"tracking_number" example:"TH123456789"`
	SenderName     string `json:"sender_name" example:"Somchai"`
	ReceiverName   string `json:"receiver_name" example:"Somsri"`
	Destination    string `json:"destination" example:"Bangkok"`
}

// normalize ตัดช่องว่าง เพื่อให้ "   " ถือว่าเป็นค่าว่าง
func (in CreateParcelInput) normalize() CreateParcelInput {
	return CreateParcelInput{
		TrackingNumber: strings.TrimSpace(in.TrackingNumber),
		SenderName:     strings.TrimSpace(in.SenderName),
		ReceiverName:   strings.TrimSpace(in.ReceiverName),
		Destination:    strings.TrimSpace(in.Destination),
	}
}

// validate บอกทุก field ที่ว่างในครั้งเดียว ผู้ใช้จะได้แก้ฟอร์มรอบเดียวจบ
func (in CreateParcelInput) validate() error {
	var missing []string
	if in.TrackingNumber == "" {
		missing = append(missing, "tracking_number")
	}
	if in.SenderName == "" {
		missing = append(missing, "sender_name")
	}
	if in.ReceiverName == "" {
		missing = append(missing, "receiver_name")
	}
	if in.Destination == "" {
		missing = append(missing, "destination")
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w: %s must not be empty", model.ErrValidation, strings.Join(missing, ", "))
	}
	return nil
}

func (s *ParcelService) Create(ctx context.Context, input CreateParcelInput) (model.Parcel, error) {
	input = input.normalize()
	if err := input.validate(); err != nil {
		return model.Parcel{}, err
	}

	return s.store.Create(ctx, model.Parcel{
		TrackingNumber: input.TrackingNumber,
		SenderName:     input.SenderName,
		ReceiverName:   input.ReceiverName,
		Destination:    input.Destination,
		Status:         model.StatusPending,
	})
}

type ListResult struct {
	Data       []model.Parcel `json:"data"`
	Page       int            `json:"page" example:"1"`
	PageSize   int            `json:"page_size" example:"10"`
	Total      int            `json:"total" example:"42"` // นับตาม filter
	TotalPages int            `json:"total_pages" example:"5"`
}

// List ดึงพัสดุทีละหน้า status ว่าง = ไม่ filter
func (s *ParcelService) List(ctx context.Context, status model.Status, page, pageSize int) (ListResult, error) {
	if page < 1 {
		return ListResult{}, fmt.Errorf("%w: page must be at least 1", model.ErrValidation)
	}
	if pageSize < 1 || pageSize > MaxPageSize {
		return ListResult{}, fmt.Errorf("%w: page_size must be between 1 and %d", model.ErrValidation, MaxPageSize)
	}

	offset := (page - 1) * pageSize
	parcels, total, err := s.store.List(ctx, status, pageSize, offset)
	if err != nil {
		return ListResult{}, err
	}

	return ListResult{
		Data:       parcels,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages(total, pageSize),
	}, nil
}

// ปัดเศษขึ้น เช่น 21 ชิ้น หน้าละ 10 = 3 หน้า
func totalPages(total, pageSize int) int {
	return (total + pageSize - 1) / pageSize
}

// GetByID ใช้ cache-aside: ดู Redis ก่อน ไม่เจอค่อยอ่าน Postgres แล้วเก็บลง Redis
// Redis error แค่ log แล้วอ่าน Postgres ต่อ เพราะ cache ไม่ควรทำให้ API ใช้งานไม่ได้
func (s *ParcelService) GetByID(ctx context.Context, id int64) (model.Parcel, error) {
	cached, found, err := s.cache.Get(ctx, id)
	if err != nil {
		log.Printf("cache get failed, falling back to database: %v", err)
	} else if found {
		return cached, nil
	}

	p, err := s.store.GetByID(ctx, id)
	if err != nil {
		return model.Parcel{}, err
	}

	if err := s.cache.Set(ctx, p); err != nil {
		log.Printf("cache set failed: %v", err)
	}
	return p, nil
}

func (s *ParcelService) UpdateStatus(ctx context.Context, id int64, newStatus model.Status) (model.Parcel, error) {
	// ไม่ผ่าน cache เพราะต้องใช้สถานะล่าสุดจริงๆ ในการเช็คกฎ
	current, err := s.store.GetByID(ctx, id)
	if err != nil {
		return model.Parcel{}, err
	}

	if err := CheckTransition(current.Status, newStatus); err != nil {
		return model.Parcel{}, err
	}

	updated, err := s.store.UpdateStatus(ctx, id, current.Status, newStatus)
	if err != nil {
		return model.Parcel{}, err
	}

	// ลบไม่สำเร็จไม่ตอบ error เพราะ DB เปลี่ยนสำเร็จแล้ว และ cache จะหมดอายุเองตาม TTL
	if err := s.cache.Delete(ctx, id); err != nil {
		log.Printf("cache delete failed, stale data may be served until TTL expires: %v", err)
	}
	return updated, nil
}
