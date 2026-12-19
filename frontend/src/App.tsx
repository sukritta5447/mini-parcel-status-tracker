import { useEffect, useState } from 'react'
import { listParcels, toErrorMessage } from './api'
import CreateParcelForm from './components/CreateParcelForm'
import Pagination from './components/Pagination'
import ParcelTable from './components/ParcelTable'
import { ALL_STATUSES, type Parcel, type ParcelListResponse, type ParcelStatus } from './types'

// จำนวนพัสดุต่อหน้า (backend รับได้สูงสุด 100)
const PAGE_SIZE = 10

// ข้อความแจ้งเตือนด้านบนของหน้า (สำเร็จ = เขียว, ผิดพลาด = แดง)
type Notice = { kind: 'success' | 'error'; text: string }

function App() {
  const [page, setPage] = useState(1)
  const [statusFilter, setStatusFilter] = useState<ParcelStatus | ''>('') // '' = ทุกสถานะ
  const [result, setResult] = useState<ParcelListResponse | null>(null)
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [notice, setNotice] = useState<Notice | null>(null)
  // เพิ่มค่านี้ทีละ 1 เมื่ออยากให้โหลดตารางใหม่ (หลังสร้าง/เปลี่ยนสถานะ)
  const [reloadKey, setReloadKey] = useState(0)

  // โหลดรายการพัสดุใหม่ทุกครั้งที่ page, filter หรือ reloadKey เปลี่ยน
  useEffect(() => {
    // ignore กันกรณีผู้ใช้กดเปลี่ยนหน้าเร็วๆ แล้ว response เก่ามาถึงทีหลัง
    // ถ้าไม่มี ตารางอาจแสดงข้อมูลของหน้าที่ไม่ได้เลือกแล้ว
    let ignore = false

    listParcels(page, PAGE_SIZE, statusFilter)
      .then((data) => {
        if (ignore) return
        setResult(data)
        setLoadError(null)
      })
      .catch((err: unknown) => {
        if (!ignore) setLoadError(toErrorMessage(err))
      })
      .finally(() => {
        if (!ignore) setLoading(false)
      })

    return () => {
      ignore = true
    }
  }, [page, statusFilter, reloadKey])

  // ทำไมตั้ง loading ใน event handler แทนใน useEffect:
  // React แนะนำไม่ให้เรียก setState ทันทีใน effect (ทำให้ render ซ้ำโดยไม่จำเป็น)
  // จึงตั้ง loading = true ตอนที่ผู้ใช้ทำสิ่งที่ทำให้ต้องโหลดใหม่
  function reload() {
    setLoading(true)
    setReloadKey((key) => key + 1)
  }

  function handlePageChange(newPage: number) {
    setLoading(true)
    setPage(newPage)
  }

  function handleFilterChange(value: string) {
    setLoading(true)
    setStatusFilter(value as ParcelStatus | '')
    setPage(1) // เปลี่ยน filter แล้วกลับไปหน้าแรก เพราะจำนวนหน้าอาจลดลง
  }

  function handleCreated(parcel: Parcel) {
    setNotice({ kind: 'success', text: `Created parcel ${parcel.tracking_number}` })
    reload()
  }

  function handleStatusChanged(parcel: Parcel) {
    setNotice({ kind: 'success', text: `Parcel ${parcel.tracking_number} is now ${parcel.status}` })
    reload()
  }

  function handleError(message: string) {
    setNotice({ kind: 'error', text: message })
    // โหลดใหม่ด้วย เผื่อ error เกิดเพราะข้อมูลบนจอเก่า (เช่นมีคนเปลี่ยนสถานะไปแล้ว)
    reload()
  }

  return (
    <main>
      <h1>Mini Parcel &amp; Status Tracker</h1>

      {notice && (
        <p className={`notice notice-${notice.kind}`}>
          {notice.text}{' '}
          <button type="button" onClick={() => setNotice(null)}>
            Dismiss
          </button>
        </p>
      )}

      <section>
        <h2>Create parcel</h2>
        <CreateParcelForm onCreated={handleCreated} />
      </section>

      <section>
        <h2>Parcels</h2>
        <label>
          Status{' '}
          <select value={statusFilter} onChange={(event) => handleFilterChange(event.target.value)}>
            <option value="">All</option>
            {ALL_STATUSES.map((status) => (
              <option key={status} value={status}>
                {status}
              </option>
            ))}
          </select>
        </label>

        {loading && <p className="muted">Loading...</p>}
        {loadError && <p className="error">Cannot load parcels: {loadError}</p>}
        {result && !loadError && (
          <>
            <ParcelTable parcels={result.data} onStatusChanged={handleStatusChanged} onError={handleError} />
            <Pagination
              page={page}
              totalPages={result.total_pages}
              total={result.total}
              disabled={loading}
              onPageChange={handlePageChange}
            />
          </>
        )}
      </section>
    </main>
  )
}

export default App
