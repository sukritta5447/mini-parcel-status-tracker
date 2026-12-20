import type { Parcel } from '../types'
import StatusChanger from './StatusChanger'
import StatusSteps from './StatusSteps'

type Props = {
  parcels: Parcel[]
  onStatusChanged: (parcel: Parcel) => void
  onError: (message: string) => void
}

// แสดงวันที่แบบสั้น เช่น "20 Dec, 14:05" (ปีไม่จำเป็นสำหรับงานประจำวัน)
function formatDate(value: string): string {
  return new Date(value).toLocaleString(undefined, {
    day: 'numeric',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  })
}

// data-label ของแต่ละ <td> ใช้ตอนจอมือถือ: CSS จะแสดงชื่อคอลัมน์ไว้หน้าค่า
// เพราะบนมือถือแต่ละแถวจะกลายเป็นการ์ด และไม่มีหัวตารางให้เห็น (ดู index.css)
function ParcelTable({ parcels, onStatusChanged, onError }: Props) {
  return (
    <table className="parcel-table">
      <caption className="visually-hidden">Parcels with their status and next steps</caption>
      <thead>
        <tr>
          <th scope="col">Tracking</th>
          <th scope="col">From → To</th>
          <th scope="col">Destination</th>
          <th scope="col">Status</th>
          <th scope="col">Updated</th>
          <th scope="col">Next step</th>
        </tr>
      </thead>
      <tbody>
        {parcels.map((parcel) => (
          <tr key={parcel.id}>
            <th scope="row" className="tracking">
              {parcel.tracking_number}
              <span className="parcel-id">#{parcel.id}</span>
            </th>
            {/* ผู้ส่งและผู้รับอยู่ช่องเดียวกัน 2 บรรทัด: ประหยัดความกว้างตาราง 1 คอลัมน์ */}
            <td data-label="From → To">
              <span className="people">
                <span>{parcel.sender_name}</span>
                <span className="receiver">→ {parcel.receiver_name}</span>
              </span>
            </td>
            <td data-label="Destination">{parcel.destination}</td>
            <td data-label="Status">
              <StatusSteps status={parcel.status} />
            </td>
            <td data-label="Updated" className="updated">
              {formatDate(parcel.updated_at)}
            </td>
            <td data-label="Next step">
              {/* key รวม status ด้วย: เมื่อสถานะเปลี่ยน React จะสร้าง component ใหม่
                  ทำให้ state ภายใน (เช่น saving) เริ่มใหม่เสมอ */}
              <StatusChanger
                key={`${parcel.id}-${parcel.status}`}
                parcel={parcel}
                onChanged={onStatusChanged}
                onError={onError}
              />
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

export default ParcelTable
