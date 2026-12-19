// ชนิดข้อมูลที่ตรงกับ JSON ของ backend (ดู backend/internal/model/parcel.go)

// ใช้ union type แทน string ธรรมดา: TypeScript จะเตือนทันทีถ้าพิมพ์สถานะผิด
export type ParcelStatus = 'PENDING' | 'PACKED' | 'SHIPPED' | 'DELIVERED' | 'CANCELLED'

export const ALL_STATUSES: ParcelStatus[] = ['PENDING', 'PACKED', 'SHIPPED', 'DELIVERED', 'CANCELLED']

export type Parcel = {
  id: number
  tracking_number: string
  sender_name: string
  receiver_name: string
  destination: string
  status: ParcelStatus
  created_at: string // ISO date string จาก backend
  updated_at: string
}

// ข้อมูลที่ส่งไปตอนสร้างพัสดุ (ไม่มี id/status เพราะ backend เป็นคนกำหนด)
export type CreateParcelInput = {
  tracking_number: string
  sender_name: string
  receiver_name: string
  destination: string
}

// รูปแบบ response ของ GET /parcels
export type ParcelListResponse = {
  data: Parcel[]
  page: number
  page_size: number
  total: number
  total_pages: number
}

// กฎเปลี่ยนสถานะ (copy มาจาก backend/internal/service/status_rules.go)
// ทำไมต้องมีที่ frontend ด้วย: เพื่อให้ dropdown แสดงเฉพาะสถานะที่เลือกได้จริง
// ส่วน backend ยังเช็คซ้ำเสมอ ถ้ากฎตรงนี้ผิด API ก็จะปฏิเสธพร้อมข้อความ error
export const NEXT_STATUSES: Record<ParcelStatus, ParcelStatus[]> = {
  PENDING: ['PACKED', 'CANCELLED'],
  PACKED: ['SHIPPED', 'CANCELLED'],
  SHIPPED: ['DELIVERED'],
  DELIVERED: [], // สถานะสุดท้าย
  CANCELLED: [], // สถานะสุดท้าย
}
