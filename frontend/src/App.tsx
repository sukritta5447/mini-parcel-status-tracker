import { useEffect, useState } from 'react'
import { listParcels, toErrorMessage } from './api'
import CreateParcelForm from './components/CreateParcelForm'
import Pagination from './components/Pagination'
import ParcelTable from './components/ParcelTable'
import StatusFilter from './components/StatusFilter'
import { STATUS_LABEL, type Parcel, type ParcelListResponse, type ParcelStatus } from './types'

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

  function handleFilterChange(value: ParcelStatus | '') {
    setLoading(true)
    setStatusFilter(value)
    setPage(1) // เปลี่ยน filter แล้วกลับไปหน้าแรก เพราะจำนวนหน้าอาจลดลง
  }

  function handleCreated(parcel: Parcel) {
    setNotice({ kind: 'success', text: `Created parcel ${parcel.tracking_number}` })
    reload()
  }

  function handleStatusChanged(parcel: Parcel) {
    setNotice({ kind: 'success', text: `Parcel ${parcel.tracking_number} is now ${STATUS_LABEL[parcel.status]}` })
    reload()
  }

  function handleError(message: string) {
    setNotice({ kind: 'error', text: message })
    // โหลดใหม่ด้วย เผื่อ error เกิดเพราะข้อมูลบนจอเก่า (เช่นมีคนเปลี่ยนสถานะไปแล้ว)
    reload()
  }

  // ข้อความตอนตารางว่าง: บอกให้ชัดว่าว่างเพราะ filter หรือยังไม่มีพัสดุเลย
  const emptyText = statusFilter
    ? `No ${STATUS_LABEL[statusFilter].toLowerCase()} parcels right now.`
    : 'No parcels yet. Create the first one with the form.'

  return (
    <>
      <header className="topbar">
        <a className="skip-link" href="#top">
          Skip to parcels
        </a>
        <div className="wrap topbar-inner">
          <p className="brand">Mini Parcel &amp; Status Tracker</p>
          {/* ลิงก์ไปที่ฟอร์ม ช่วยบนมือถือที่ฟอร์มอยู่ใต้ตาราง */}
          <a className="button button-primary" href="#create">
            New parcel
          </a>
        </div>
      </header>

      <main className="wrap layout" id="top">
        {/* ส่วนรายการพัสดุ: หัวข้อ + ตัวกรอง + ตาราง + เปลี่ยนหน้า */}
        <section className="ledger" data-signature aria-labelledby="parcels-title" aria-busy={loading}>
          <div className="ledger-head">
            <h1 id="parcels-title">Parcels</h1>
            <StatusFilter value={statusFilter} onChange={handleFilterChange} />
          </div>

          {/* role="status" ให้ screen reader อ่านข้อความแจ้งเตือนเมื่อมันเปลี่ยน */}
          <div role="status">
            {notice && (
              <p className={`notice notice-${notice.kind}`}>
                <span>{notice.text}</span>
                <button type="button" className="notice-close" onClick={() => setNotice(null)}>
                  Dismiss
                </button>
              </p>
            )}
          </div>

          {loadError && <p className="notice notice-error">Cannot load parcels: {loadError}</p>}

          {result && !loadError && (
            // ระหว่างโหลดหน้าใหม่ ยังแสดงข้อมูลเก่าไว้แต่ทำให้จางลง ตารางจะไม่กระพริบหาย
            <div className={loading ? 'ledger-body is-loading' : 'ledger-body'}>
              {result.data.length === 0 ? (
                <p className="empty">{emptyText}</p>
              ) : (
                <ParcelTable parcels={result.data} onStatusChanged={handleStatusChanged} onError={handleError} />
              )}
              <Pagination
                page={page}
                totalPages={result.total_pages}
                total={result.total}
                disabled={loading}
                onPageChange={handlePageChange}
              />
            </div>
          )}

          {loading && !result && <p className="loading">Loading parcels...</p>}
          {loading && result && <p className="loading loading-inline">Updating...</p>}
        </section>

        {/* ฟอร์มสร้างพัสดุ: บนจอใหญ่อยู่ด้านขวาและติดอยู่กับที่ตอนเลื่อน */}
        <aside className="create-panel" id="create" aria-labelledby="create-title">
          <h2 id="create-title">New parcel</h2>
          <CreateParcelForm onCreated={handleCreated} />
        </aside>
      </main>
    </>
  )
}

export default App
