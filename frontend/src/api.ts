// รวมการเรียก backend ไว้ที่ไฟล์เดียว: component ไม่ต้องรู้ URL หรือวิธีอ่าน error
import type { CreateParcelInput, Parcel, ParcelListResponse, ParcelStatus } from './types'

// เรียกผ่าน /api เสมอ: nginx (ใน Docker) หรือ Vite (ตอน dev) จะส่งต่อให้ backend
const API_BASE = '/api'

// request คือ fetch + จัดการ error ในที่เดียว (DRY)
// ถ้า HTTP status ไม่ใช่ 2xx จะ throw Error พร้อมข้อความจาก backend เช่น
// "tracking_number already exists" เพื่อเอาไปแสดงให้ผู้ใช้เห็นได้ทันที
async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(API_BASE + path, {
    ...options,
    headers: { 'Content-Type': 'application/json' },
  })

  // อ่าน body เป็น text ก่อน เพราะบางครั้ง (เช่น nginx 502) body ไม่ใช่ JSON
  const text = await res.text()
  let body: unknown = null
  if (text) {
    try {
      body = JSON.parse(text)
    } catch {
      body = null
    }
  }

  if (!res.ok) {
    throw new Error(readErrorMessage(body) ?? `Request failed (HTTP ${res.status})`)
  }
  return body as T
}

// backend ส่ง error มาเป็น {"error": "ข้อความ"}
// เช็ค type ทีละขั้นแทนการใช้ any เพื่อให้ปลอดภัยตาม TypeScript strict
function readErrorMessage(body: unknown): string | null {
  if (typeof body === 'object' && body !== null && 'error' in body && typeof body.error === 'string') {
    return body.error
  }
  return null
}

export function listParcels(page: number, pageSize: number, status: ParcelStatus | ''): Promise<ParcelListResponse> {
  // URLSearchParams ช่วย encode ค่าใน query string ให้ถูกต้อง
  const params = new URLSearchParams({ page: String(page), page_size: String(pageSize) })
  if (status) {
    params.set('status', status)
  }
  return request<ParcelListResponse>(`/parcels?${params.toString()}`)
}

export function createParcel(input: CreateParcelInput): Promise<Parcel> {
  return request<Parcel>('/parcels', { method: 'POST', body: JSON.stringify(input) })
}

export function updateParcelStatus(id: number, status: ParcelStatus): Promise<Parcel> {
  return request<Parcel>(`/parcels/${id}/status`, { method: 'PATCH', body: JSON.stringify({ status }) })
}

// แปลง error ที่ catch ได้ (type เป็น unknown) ให้เป็นข้อความที่แสดงได้
export function toErrorMessage(err: unknown): string {
  return err instanceof Error ? err.message : 'Something went wrong'
}
