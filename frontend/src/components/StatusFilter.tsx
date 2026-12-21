import { ALL_STATUSES, STATUS_LABEL, type ParcelStatus } from '../types'

type Props = {
  value: ParcelStatus | '' // '' = ทุกสถานะ
  onChange: (value: ParcelStatus | '') => void
}

// ตัวกรองสถานะแบบปุ่มเรียงกัน แทน dropdown: เห็นทุกตัวเลือกในครั้งเดียว กดครั้งเดียวเปลี่ยน
// aria-pressed บอก screen reader ว่าปุ่มไหนถูกเลือกอยู่
function StatusFilter({ value, onChange }: Props) {
  const options: (ParcelStatus | '')[] = ['', ...ALL_STATUSES]

  return (
    <div className="filter" role="group" aria-label="Filter by status">
      {options.map((option) => (
        <button
          key={option || 'all'}
          type="button"
          className="filter-option"
          aria-pressed={value === option}
          onClick={() => onChange(option)}
        >
          {option === '' ? 'All' : STATUS_LABEL[option]}
        </button>
      ))}
    </div>
  )
}

export default StatusFilter
