import { useState } from 'react'
import { toErrorMessage, updateParcelStatus } from '../api'
import { ACTION_LABEL, NEXT_STATUSES, type Parcel, type ParcelStatus } from '../types'

type Props = {
  parcel: Parcel
  onChanged: (parcel: Parcel) => void
  onError: (message: string) => void
}

// ปุ่มเปลี่ยนสถานะของพัสดุ 1 แถว: 1 ปุ่มต่อ 1 สถานะที่ไปต่อได้
// ทำไมใช้ปุ่มแทน dropdown: กดครั้งเดียวจบ และผู้ใช้เห็นทันทีว่าทำอะไรได้บ้าง
// (ค่าที่ส่งให้ backend ยังเหมือนเดิม: PATCH /parcels/:id/status {"status": "..."})
function StatusChanger({ parcel, onChanged, onError }: Props) {
  const nextStatuses = NEXT_STATUSES[parcel.status]
  const [saving, setSaving] = useState(false)

  // DELIVERED / CANCELLED เป็นสถานะสุดท้าย จึงไม่มีปุ่มให้กด
  if (nextStatuses.length === 0) {
    return <span className="final-note">No further steps</span>
  }

  async function handleSave(status: ParcelStatus) {
    setSaving(true)
    try {
      const updated = await updateParcelStatus(parcel.id, status)
      onChanged(updated)
    } catch (err: unknown) {
      // เช่น 409 มีคนเปลี่ยนสถานะไปก่อนแล้ว
      onError(toErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  return (
    <span className="status-actions">
      {nextStatuses.map((status) => (
        <button
          key={status}
          type="button"
          // ปุ่ม Cancel ใช้สีเบากว่า เพราะเป็นทางออกข้าง ไม่ใช่ขั้นถัดไปตามปกติ
          className={status === 'CANCELLED' ? 'button button-quiet' : 'button button-step'}
          onClick={() => handleSave(status)}
          disabled={saving}
          // บอก screen reader ว่าปุ่มนี้ของพัสดุไหน (ทุกแถวมีปุ่มชื่อซ้ำกัน)
          aria-label={`${ACTION_LABEL[status]}: ${parcel.tracking_number}`}
        >
          {ACTION_LABEL[status]}
        </button>
      ))}
    </span>
  )
}

export default StatusChanger
