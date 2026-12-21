// Package model เก็บ type และ error ที่ทุกชั้นใช้ร่วมกัน
// แยกออกมาเพื่อกัน import cycle ระหว่าง service กับ repository
package model

import (
	"errors"
	"time"
)

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusPacked    Status = "PACKED"
	StatusShipped   Status = "SHIPPED"
	StatusDelivered Status = "DELIVERED"
	StatusCancelled Status = "CANCELLED"
)

var AllStatuses = []Status{StatusPending, StatusPacked, StatusShipped, StatusDelivered, StatusCancelled}

// Parcel ใช้ JSON เดียวกันทั้งตอนตอบ API และตอนเก็บลง Redis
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

// handler เช็คด้วย errors.Is แล้วเลือก HTTP status (ดู respondError)
var (
	ErrValidation                = errors.New("validation failed")
	ErrNotFound                  = errors.New("parcel not found")
	ErrDuplicateTrackingNumber   = errors.New("tracking_number already exists")
	ErrInvalidStatusTransition   = errors.New("invalid status transition")
	ErrStatusChangedConcurrently = errors.New("parcel status was changed by another request, please reload and try again")
)
