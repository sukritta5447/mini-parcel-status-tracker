import { useState, type FormEvent } from 'react'
import { createParcel, toErrorMessage } from '../api'
import type { CreateParcelInput, Parcel } from '../types'

type Props = {
  // แจ้ง App ว่าสร้างสำเร็จ เพื่อให้ App โหลดตารางใหม่และแสดงข้อความ success
  onCreated: (parcel: Parcel) => void
}

const EMPTY_FORM: CreateParcelInput = {
  tracking_number: '',
  sender_name: '',
  receiver_name: '',
  destination: '',
}

// label ของแต่ละช่อง ใช้ทั้งตอนวาดฟอร์มและตอนสร้างข้อความ error (DRY)
const FIELDS: { name: keyof CreateParcelInput; label: string }[] = [
  { name: 'tracking_number', label: 'Tracking number' },
  { name: 'sender_name', label: 'Sender name' },
  { name: 'receiver_name', label: 'Receiver name' },
  { name: 'destination', label: 'Destination' },
]

function CreateParcelForm({ onCreated }: Props) {
  const [form, setForm] = useState<CreateParcelInput>(EMPTY_FORM)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  function handleChange(name: keyof CreateParcelInput, value: string) {
    setForm({ ...form, [name]: value })
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault() // ไม่ให้ browser reload หน้า

    // เช็คค่าว่างก่อนส่ง เพื่อบอกผู้ใช้ได้เร็ว (backend ก็เช็คซ้ำอยู่แล้ว)
    const emptyFields = FIELDS.filter((field) => form[field.name].trim() === '')
    if (emptyFields.length > 0) {
      setError(`Please fill in: ${emptyFields.map((field) => field.label).join(', ')}`)
      return
    }

    setSubmitting(true)
    setError(null)
    try {
      const parcel = await createParcel(form)
      setForm(EMPTY_FORM)
      onCreated(parcel)
    } catch (err: unknown) {
      // เช่น "tracking_number already exists" จาก backend
      setError(toErrorMessage(err))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} className="create-form">
      {FIELDS.map((field) => (
        <label key={field.name}>
          {field.label}
          <input
            value={form[field.name]}
            onChange={(event) => handleChange(field.name, event.target.value)}
            disabled={submitting}
          />
        </label>
      ))}
      <button type="submit" disabled={submitting}>
        {submitting ? 'Creating...' : 'Create parcel'}
      </button>
      {error && <p className="error">{error}</p>}
    </form>
  )
}

export default CreateParcelForm
