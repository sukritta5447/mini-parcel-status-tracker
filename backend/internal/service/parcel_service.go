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

// ParcelStore คือสิ่งที่ service ต้องการจาก "ที่เก็บข้อมูล"
//
// ทำไมใช้ interface แทนการเรียก *repository.ParcelRepository ตรงๆ (loose coupling):
//  1. service ไม่ต้องรู้ว่าข้างหลังคือ Postgres
//  2. ตอนเขียน unit test ใส่ของปลอม (fake) แทนได้ ไม่ต้องเปิด DB จริง
//
// ใน Go ไม่ต้องเขียน "implements" struct ไหนมี method ครบก็ใช้แทนกันได้เลย
type ParcelStore interface {
	Create(ctx context.Context, p model.Parcel) (model.Parcel, error)
	GetByID(ctx context.Context, id int64) (model.Parcel, error)
	List(ctx context.Context, status model.Status, limit, offset int) ([]model.Parcel, int, error)
	UpdateStatus(ctx context.Context, id int64, fromStatus, toStatus model.Status) (model.Parcel, error)
}

// ParcelCache คือสิ่งที่ service ต้องการจาก cache (Redis)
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

// CreateParcelInput คือข้อมูลที่ client ส่งมาตอนสร้างพัสดุ
// ไม่มี status เพราะพัสดุใหม่ต้องเป็น PENDING เสมอ (client เลือกเองไม่ได้)
type CreateParcelInput struct {
	TrackingNumber string `json:"tracking_number" example:"TH123456789"`
	SenderName     string `json:"sender_name" example:"Somchai"`
	ReceiverName   string `json:"receiver_name" example:"Somsri"`
	Destination    string `json:"destination" example:"Bangkok"`
}

// normalize ตัดช่องว่างหน้า/หลัง เพื่อให้ "   " ถือว่าเป็นค่าว่าง
func (in CreateParcelInput) normalize() CreateParcelInput {
	return CreateParcelInput{
		TrackingNumber: strings.TrimSpace(in.TrackingNumber),
		SenderName:     strings.TrimSpace(in.SenderName),
		ReceiverName:   strings.TrimSpace(in.ReceiverName),
		Destination:    strings.TrimSpace(in.Destination),
	}
}

// validate เช็คว่าทุก field ไม่ว่าง และบอกชื่อ field ที่ว่าง "ทั้งหมด" ในครั้งเดียว
// (ผู้ใช้จะได้แก้ฟอร์มครั้งเดียวจบ ไม่ต้องส่งใหม่หลายรอบ)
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

// Create สร้างพัสดุใหม่ สถานะเริ่มต้นเป็น PENDING เสมอ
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

// ListResult คือผลลัพธ์ของการดึงรายการ 1 หน้า
type ListResult struct {
	Data       []model.Parcel `json:"data"`
	Page       int            `json:"page" example:"1"`
	PageSize   int            `json:"page_size" example:"10"`
	Total      int            `json:"total" example:"42"`      // จำนวนพัสดุทั้งหมด (ตาม filter)
	TotalPages int            `json:"total_pages" example:"5"` // จำนวนหน้าทั้งหมด
}

// List ดึงพัสดุทีละหน้า status ว่าง ("") = ไม่ filter
func (s *ParcelService) List(ctx context.Context, status model.Status, page, pageSize int) (ListResult, error) {
	if page < 1 {
		return ListResult{}, fmt.Errorf("%w: page must be at least 1", model.ErrValidation)
	}
	if pageSize < 1 || pageSize > MaxPageSize {
		return ListResult{}, fmt.Errorf("%w: page_size must be between 1 and %d", model.ErrValidation, MaxPageSize)
	}

	// หน้า 1 เริ่มแถวที่ 0, หน้า 2 เริ่มแถวที่ pageSize, ...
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

// totalPages ปัดเศษขึ้น เช่น 21 ชิ้น หน้าละ 10 = 3 หน้า
func totalPages(total, pageSize int) int {
	return (total + pageSize - 1) / pageSize
}

// GetByID ใช้รูปแบบ "cache-aside":
//  1. ดูใน Redis ก่อน ถ้าเจอ (cache hit) ตอบเลย ไม่ต้องถาม Postgres
//  2. ถ้าไม่เจอ (cache miss) อ่านจาก Postgres แล้วเก็บลง Redis ไว้ใช้ครั้งหน้า
//
// ถ้า Redis มีปัญหา เราแค่ log แล้วไปอ่าน Postgres ต่อ
// เหตุผล: cache เป็นแค่ตัวช่วยให้เร็วขึ้น ไม่ควรทำให้ API ใช้งานไม่ได้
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

// UpdateStatus เปลี่ยนสถานะพัสดุตามกฎใน status_rules.go แล้วลบ cache ของพัสดุนั้น
func (s *ParcelService) UpdateStatus(ctx context.Context, id int64, newStatus model.Status) (model.Parcel, error) {
	// อ่านจาก Postgres ตรงๆ (ไม่ผ่าน cache) เพราะต้องใช้สถานะล่าสุดจริงๆ ในการตัดสินใจ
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

	// ลบ cache (invalidate) เพื่อให้ GET ครั้งถัดไปไปอ่านค่าใหม่จาก Postgres
	// ถ้าลบไม่สำเร็จ ไม่ตอบ error เพราะ DB เปลี่ยนสำเร็จแล้ว และ cache จะหมดอายุเองตาม TTL
	if err := s.cache.Delete(ctx, id); err != nil {
		log.Printf("cache delete failed, stale data may be served until TTL expires: %v", err)
	}
	return updated, nil
}
