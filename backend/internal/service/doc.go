// Package service คือชั้น business logic เช่นกฎการเปลี่ยนสถานะพัสดุ
// (PENDING -> PACKED -> SHIPPED -> DELIVERED, CANCELLED ได้เฉพาะ PENDING/PACKED)
//
// ตอนนี้ยังว่างอยู่ จะเพิ่มในขั้น Backend (parcel feature)
// ลำดับการเรียก: handler -> service -> repository
package service
