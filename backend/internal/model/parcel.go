// Package model เก็บ "รูปร่างข้อมูล" ที่ทุกชั้นใช้ร่วมกัน (handler, service, repository)
// เหตุผลที่แยกออกมา: ถ้าไปไว้ใน service แล้ว repository ต้อง import service
// และ service ก็ import repository กลับ จะเกิด import cycle ซึ่ง Go ไม่ยอมให้ compile
package model

import (
	"errors"
	"time"
)

// Status คือสถานะของพัสดุ
// ใช้ type แยก (ไม่ใช่ string ธรรมดา) เพื่อให้โค้ดอ่านง่ายว่าตัวแปรนี้คือ "สถานะ"
type Status string

const (
	StatusPending   Status = "PENDING"
	StatusPacked    Status = "PACKED"
	StatusShipped   Status = "SHIPPED"
	StatusDelivered Status = "DELIVERED"
	StatusCancelled Status = "CANCELLED"
)

// AllStatuses ใช้เช็คว่าค่าที่ client ส่งมาเป็นสถานะที่มีจริงไหม
var AllStatuses = []Status{StatusPending, StatusPacked, StatusShipped, StatusDelivered, StatusCancelled}

// Parcel คือข้อมูลพัสดุ 1 ชิ้น
// tag `json:"..."` บอกชื่อ field ตอนแปลงเป็น JSON (ทั้งตอนตอบ API และตอนเก็บลง Redis)
type Parcel struct {
	ID             int64     `json:"id" example:"1"`
	TrackingNumber string    `json:"tracking_number" example:"TH123456789"`
	SenderName     string    `json:"sender_name" example:"Somchai"`
	ReceiverName   string    `json:"receiver_name" example:"Somsri"`
	Destination    string    `json:"destination" example:"Bangkok"`
	Status         Status    `json:"status" example:"PENDING"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Error ที่ใช้ร่วมกันทุกชั้น (sentinel error)
// handler จะเช็คด้วย errors.Is(...) แล้วเลือก HTTP status code ให้ถูก
// เช่น ErrNotFound -> 404, ErrValidation -> 400
var (
	ErrValidation                = errors.New("validation failed")
	ErrNotFound                  = errors.New("parcel not found")
	ErrDuplicateTrackingNumber   = errors.New("tracking_number already exists")
	ErrInvalidStatusTransition   = errors.New("invalid status transition")
	ErrStatusChangedConcurrently = errors.New("parcel status was changed by another request, please reload and try again")
)
