// Package service เก็บ business logic (กฎของระบบ)
package service

import (
	"fmt"
	"slices"

	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/model"
)

// กฎทั้งหมดอยู่ใน map เดียว ถ้ากฎเปลี่ยนแก้แค่ตรงนี้ (frontend/src/types.ts มีสำเนาไว้แสดงปุ่ม)
//
//	PENDING -> PACKED -> SHIPPED -> DELIVERED   (ห้ามข้าม ห้ามย้อน)
//	PENDING, PACKED -> CANCELLED
//	DELIVERED, CANCELLED = สถานะสุดท้าย (ไม่มีทางไปต่อ)
var allowedNextStatuses = map[model.Status][]model.Status{
	model.StatusPending:   {model.StatusPacked, model.StatusCancelled},
	model.StatusPacked:    {model.StatusShipped, model.StatusCancelled},
	model.StatusShipped:   {model.StatusDelivered},
	model.StatusDelivered: {}, // final
	model.StatusCancelled: {}, // final
}

// ParseStatus คืน ErrValidation ถ้าไม่ใช่สถานะที่มีอยู่จริง
func ParseStatus(value string) (model.Status, error) {
	status := model.Status(value)
	if !slices.Contains(model.AllStatuses, status) {
		return "", fmt.Errorf("%w: unknown status %q, must be one of %v", model.ErrValidation, value, model.AllStatuses)
	}
	return status, nil
}

func CheckTransition(from, to model.Status) error {
	if from == to {
		return fmt.Errorf("%w: parcel is already %s", model.ErrInvalidStatusTransition, from)
	}

	next := allowedNextStatuses[from]
	if len(next) == 0 {
		return fmt.Errorf("%w: %s is a final status and cannot be changed", model.ErrInvalidStatusTransition, from)
	}
	if !slices.Contains(next, to) {
		return fmt.Errorf("%w: cannot change from %s to %s (allowed: %v)", model.ErrInvalidStatusTransition, from, to, next)
	}
	return nil
}
