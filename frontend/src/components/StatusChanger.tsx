import { useState } from 'react'
import { toErrorMessage, updateParcelStatus } from '../api'
import { NEXT_STATUSES, type Parcel, type ParcelStatus } from '../types'

type Props = {
  parcel: Parcel
  onChanged: (parcel: Parcel) => void
  onError: (message: string) => void
}

// dropdown + ปุ่ม สำหรับเปลี่ยนสถานะพัสดุ 1 แถว
function StatusChanger({ parcel, onChanged, onError }: Props) {
  const nextStatuses = NEXT_STATUSES[parcel.status]
  // ค่าเริ่มต้น = ขั้นถัดไปตัวแรก (เช่น PENDING -> PACKED) เพราะเป็นตัวที่ใช้บ่อยที่สุด
  const [selected, setSelected] = useState<ParcelStatus | undefined>(nextStatuses[0])
  const [saving, setSaving] = useState(false)

  // DELIVERED / CANCELLED เป็นสถานะสุดท้าย จึงไม่ให้เลือกอะไรอีก
  if (nextStatuses.length === 0 || selected === undefined) {
    return <span className="muted">Final status</span>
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
    <span className="status-changer">
      <select
        value={selected}
        onChange={(event) => setSelected(event.target.value as ParcelStatus)}
        disabled={saving}
      >
        {nextStatuses.map((status) => (
          <option key={status} value={status}>
            {status}
          </option>
        ))}
      </select>
      <button type="button" onClick={() => handleSave(selected)} disabled={saving}>
        {saving ? 'Saving...' : 'Update'}
      </button>
    </span>
  )
}

export default StatusChanger
