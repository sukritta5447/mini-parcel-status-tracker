import { STATUS_FLOW, STATUS_LABEL, type ParcelStatus } from '../types'

type Props = {
  status: ParcelStatus
}

// แถบความคืบหน้า 4 จุด: Pending -> Packed -> Shipped -> Delivered
// จุดที่ผ่านมาแล้วจะเป็นสีทึบ ทำให้เห็นได้ทันทีว่าพัสดุอยู่ตรงไหนของเส้นทาง
// ถ้าถูกยกเลิก แถบจะเป็นสีเทาและป้ายเป็นสีแดง
function StatusSteps({ status }: Props) {
  // ตำแหน่งของสถานะปัจจุบันในเส้นทาง (CANCELLED ไม่อยู่ในเส้น จึงได้ -1)
  const currentIndex = STATUS_FLOW.indexOf(status)

  return (
    <span className={`status status-${status.toLowerCase()}`}>
      {/* จุดเป็นแค่ภาพประกอบ ข้อความด้านขวาบอกสถานะอยู่แล้ว จึงซ่อนจาก screen reader */}
      <span className="steps" aria-hidden="true">
        {STATUS_FLOW.map((step, index) => (
          <span key={step} className={index <= currentIndex ? 'step step-done' : 'step'} />
        ))}
      </span>
      <span className="status-label">{STATUS_LABEL[status]}</span>
    </span>
  )
}

export default StatusSteps
