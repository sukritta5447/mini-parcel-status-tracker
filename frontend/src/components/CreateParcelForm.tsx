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
// hint = ตัวอย่างค่าที่แสดงใต้ช่อง (ไม่ใช้ placeholder เพราะหายไปตอนเริ่มพิมพ์)
const FIELDS: { name: keyof CreateParcelInput; label: string; hint?: string }[] = [
  { name: 'tracking_number', label: 'Tracking number', hint: 'Must be unique, e.g. TH1013' },
  { name: 'sender_name', label: 'Sender name' },
  { name: 'receiver_name', label: 'Receiver name' },
  { name: 'destination', label: 'Destination', hint: 'City or full address' },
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
      {FIELDS.map((field) => {
        const id = `create-${field.name}`
        return (
          <div className="field" key={field.name}>
            <label htmlFor={id}>{field.label}</label>
            <input
              id={id}
              name={field.name}
              autoComplete="off"
              value={form[field.name]}
              onChange={(event) => handleChange(field.name, event.target.value)}
              disabled={submitting}
              aria-describedby={field.hint ? `${id}-hint` : undefined}
            />
            {field.hint && (
              <span className="field-hint" id={`${id}-hint`}>
                {field.hint}
              </span>
            )}
          </div>
        )
      })}
      <p className="form-note">New parcels always start as Pending.</p>
      <button type="submit" className="button button-primary" disabled={submitting}>
        {submitting ? 'Creating...' : 'Create parcel'}
      </button>
      {/* role="alert" ให้ screen reader อ่าน error ทันทีที่ปรากฏ */}
      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}
    </form>
  )
}

export default CreateParcelForm
